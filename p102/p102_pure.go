package p102

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p92"
	"unsafe"
)

func Fn424(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var q, ay, X, az, I, aA, s, z, w, ba, bb, bc, bd, be, bf, bg int32
	var d, bh, aB, aC, bi, L, A, E, bj, aD, bk, aE, bl, bm, aj, bn int32
	var Y, bo, aF, bp, aG, bq, x, br, bs, N, bt, aH, bu, bv, bw, ak int32
	var bx, Z, by, aI, bz, bA, B, bB, bC, O, bD, aJ, bE, aK, bF, bG int32
	var al, bH, P, bI, aL, bJ, bK, C, bL, aa, Q, bM, bN, bO, bP, bQ int32
	var bR, ab, e, F, bS, am, bT, bU, bV, bW, bX, R, bY, bZ, b0, b1 int32
	var b2, an, ao, ac, aM, aN, b3, b4, b5, b6, b7, b8, b9, aO, ca, cb int32
	var ap, aP, cc, cd, ce, aq, ar, cf, aQ, cg, ch, aR, ci, cj, ck, cl int32
	var cm, cn, co, S, cp, cq, cr, aS, cs, c, ct, as, cu, cv, at, cw int32
	var cx, cy, G, T, t, D, J, cz, cA, cB, cC, aT, U, K, cD, cE int32
	var aU, aV, au, V, W, cF, ad, av, aw, cG, cH, cI, ax, cJ, cK, ae int32
	var cL, cM, cN, af, ag, ah, ai, cO, cP, cQ, f, g, h, i, j, k int32
	var l, n, o, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	var c0, y, c1, H, p float64
	v = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	q = l0
	ay = v
	X = v
	az = v
	I = v
	aA = v
	s = v
	z = v
	y = float64(0)
	w = v
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	d = v
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	L = ay
	A = az
	E = aA
k:
	bj = m.G1
	if L != 0 {
		goto l
	}
	aD = 1
m:
	if aD != 0 {
		goto n
	}
	Y = L
o:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	x = X
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	N = Y
s:
	bt = m.G1
	if N != 0 {
		goto t
	}
	aH = 1
u:
	if aH != 0 {
		goto v
	}
	Z = N
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	B = I
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	O = Z
A:
	bD = m.G1
	if O != 0 {
		goto B
	}
	aJ = 1
C:
	if aJ != 0 {
		goto D
	}
	P = O
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	C = z
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	aa = q
	Q = A
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 6) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	ab = aa
	e = P
	H = y
	F = w
M:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
	c = ab
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	T = e
	t = x
	D = Q
	J = s
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
S:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
c:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = T
	K = B
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	au = U
	V = t
	W = K
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	aw = au
Z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	cI = m.G1
	if cI == 0 {
		goto ac
	}
	ax = aw
ad:
	cJ = m.G1
	if cJ|V&1 == 0 {
		goto ae
	}
	ae = D
af:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
	af = ax
	ag = V
	ah = ae
	ai = W
d:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 11) != 0 {
		goto aj
	}
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 44
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	c0 = *(*float64)(unsafe.Add(a, uint32(r)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q = a1
	ay = a9
	X = a2
	az = a3
	I = a4
	aA = a5
	s = a6
	z = a7
	y = c0
	w = a8
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = o
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = n
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = b
	return 0
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto i
j:
	aB = m.G0
	aC = aB - 16
	m.G0 = aC
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bi
	A = aB
	E = aC
	goto k
l:
	aD = bj
	goto m
n:
	bk = m.G1
	aE = 0
	if base.B2i32(bk == aE)|base.B2i32(d == aE) != 0 {
		goto am
	}
	aj = L
an:
	bn = m.G1
	if bn == 0 {
		goto ao
	}
ap:
	Y = aj
	goto o
am:
	m.StepsLeft = b - 1
	bl = Fn9860(m, 16832037, 4)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = q
		g = L
		h = X
		i = A
		j = I
		k = s
		l = z
		p = y
		n = w
		o = 0
		goto a
	}
	aj = bl
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	goto ap
p:
	aF = 0
	m.StepsLeft = b - 1
	bp = Fn10737(m, q, Y, aF, aF)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bq = m.G1
	if bq == aG {
		f = q
		g = Y
		h = X
		i = A
		j = I
		k = s
		l = z
		p = y
		n = w
		o = aG
		goto a
	}
	x = bp
	goto q
r:
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bs
	goto s
t:
	aH = bt
	goto u
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	ak = N
ar:
	bx = m.G1
	if bx == 0 {
		goto as
	}
at:
	Z = ak
	goto w
aq:
	m.StepsLeft = b - 1
	bv = Fn9860(m, 16838711, 3)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		f = q
		g = N
		h = x
		i = A
		j = I
		k = s
		l = z
		p = y
		n = w
		o = 2
		goto a
	}
	ak = bv
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	goto at
x:
	aI = 0
	m.StepsLeft = b - 1
	bz = Fn10737(m, q, Z, aI, aI)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = q
		g = Z
		h = x
		i = A
		j = I
		k = s
		l = z
		p = y
		n = w
		o = 3
		goto a
	}
	B = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	O = bC
	goto A
B:
	aJ = bD
	goto C
D:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	al = O
av:
	bH = m.G1
	if bH == 0 {
		goto aw
	}
ax:
	P = al
	goto E
au:
	aK = 4
	m.StepsLeft = b - 1
	bF = Fn9860(m, 16781491, aK)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = q
		g = O
		h = x
		i = A
		j = B
		k = s
		l = z
		p = y
		n = w
		o = aK
		goto a
	}
	al = bF
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[2])) = al
	goto ax
F:
	aL = 0
	m.StepsLeft = b - 1
	bJ = Fn10737(m, q, P, aL, aL)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = q
		g = P
		h = x
		i = A
		j = B
		k = s
		l = z
		p = y
		n = w
		o = 5
		goto a
	}
	C = bJ
	goto G
H:
	aa = E + 8
	Q = E + 12
	goto I
J:
	m.StepsLeft = b - 1
	Fn433(m, x, float64(-1), Q, aa)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = aa
		g = P
		h = x
		i = Q
		j = B
		k = s
		l = C
		p = y
		n = w
		o = 6
		goto a
	}
	goto K
L:
	c1 = *(*float64)(unsafe.Add(a, _consts[3]))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = bR
	e = bQ
	H = c1
	F = bP
	goto M
N:
	am = 0
	bT = m.G1
	if bT == 2 {
		goto ay
	}
	an = ab
	ao = 36
	ac = 17210948
	aM = am
	aN = am
az:
	b3 = m.G1
	if b3 == 2 {
		goto aA
	}
	aO = am
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
	aq = aM
	ar = aN
aD:
	cf = m.G1
	aQ = 0
	if base.B2i32(cf == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aE
	}
	aR = ac
aF:
	ci = m.G1
	if ci == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = m.G1
	if cs == 1 {
		f = ab
		g = e
		h = x
		i = Q
		j = B
		k = s
		l = C
		p = H
		n = F
		o = 7
		goto a
	}
	c = aS
	goto O
ay:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	an = bY
	ao = bZ
	ac = b0
	aM = b2
	aN = b1
	goto az
aH:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aS = 0
	goto e
aA:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aO = b9
	goto aB
aC:
	cb = m.G0
	ap = cb - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	aP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aP
	cc = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	aq = ce
	ar = ap
	goto aD
aE:
	m.StepsLeft = b - 1
	cg = Fn5533(m, aq, an, ao, ac)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aH
	}
	aR = cg
	goto aF
aG:
	m.G0 = ar + 16
	aS = aR
	goto e
P:
	as = c + 20
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cu&1 == 0 {
		goto aI
	}
	at = as
aJ:
	if e == 0 {
		G = e
		goto b
	}
	if e&3 != 0 {
		G = e
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if cw&31 != 15 {
		G = e
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cx != 3 {
		G = e
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e+12)))
	G = cy
b:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	T = G
	t = at
	D = as
	J = base.B2i32(G == 0)
	goto Q
aI:
	cv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = cv
	goto aJ
R:
	if J != 0 {
		goto c
	}
	if T&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5526(m, c, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = c
		g = T
		h = t
		i = D
		j = B
		k = J
		l = C
		p = H
		n = F
		o = 8
		goto a
	}
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(t))) = 4
	*(*float32)(unsafe.Add(a, uint32(t)+12)) = base.F32_demote_f64(H)
	aT = C << 16 & -131072
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aT | B<<21&-4194304
	U = aT
	K = base.B2i32(c == 0)
	goto V
W:
	if K != 0 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	if c&3 != 0 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = aU & -2
	au = aV
	V = aU
	W = aV
	goto X
Y:
	ad = au
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17210948 {
		ax = ad
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if av != 0 {
		ad = av
		goto aK
	}
	aw = av
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4999(m, W, 17210948)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = aw
		h = V
		i = D
		j = W
		k = J
		l = C
		p = H
		n = F
		o = 9
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = cK
	goto af
ag:
	m.StepsLeft = b - 1
	Fn438(m, ae, float64(2.299161e+06))
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = c
		g = ax
		h = V
		i = ae
		j = W
		k = J
		l = C
		p = H
		n = F
		o = 10
		goto a
	}
	goto ah
ai:
	m.G0 = E + 16
	m.StepsLeft = b
	return c
aj:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16872165)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = af
		h = ag
		i = ah
		j = ai
		k = J
		l = C
		p = H
		n = F
		o = 11
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var d, f, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var a, g, e int32
	if uint32(l2) <= uint32(l1) {
		e = l1
		goto b
	}
	if uint32(l1) < uint32(l0) {
		e = l1
		goto b
	}
	d = l1
	f = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch f {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 21:
		goto z
	case 22:
		goto A
	default:
		a = f
	}
a:
	g = d - 1
	if uint32(l0) <= uint32(g) {
		d = g
		f = a
		goto d
	}
	switch a - 4 {
	case 0:
		goto B
	default:
		e = l1
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10:
		goto K
	case 12:
		goto L
	case 13:
		goto M
	case 16:
		goto N
	case 17:
		goto O
	}
b:
	m.StepsLeft = c
	return e
c:
	a = 21
	goto a
A:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[5]))))
	switch ac {
	case 0, 1, 2:
		e = l1
		goto b
	case 3:
		goto c
	default:
		a = 22
		goto a
	}
z:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[5]))))
	switch aa {
	case 0, 1, 2:
		goto P
	case 3:
		goto Q
	default:
		a = 21
		goto a
	}
y:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[5]))))
	switch Y {
	case 0, 1, 2:
		goto R
	case 3:
		goto S
	default:
		a = 20
		goto a
	}
x:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[5]))))
	switch W {
	case 0, 1, 2:
		e = l1
		goto b
	case 3:
		goto T
	default:
		a = 19
		goto a
	}
w:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[5]))))
	switch U {
	case 0, 1:
		e = l1
		goto b
	case 2:
		goto U
	case 3:
		goto c
	default:
		a = 18
		goto a
	}
v:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[5]))))
	switch S {
	case 0, 1, 2:
		goto V
	case 3:
		goto W
	default:
		a = 17
		goto a
	}
u:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[5]))))
	switch Q {
	case 0, 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	default:
		a = 16
		goto a
	}
t:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[5]))))
	switch O {
	case 0, 1, 2:
		e = l1
		goto b
	case 3:
		goto aa
	default:
		a = 15
		goto a
	}
s:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[5]))))
	switch L {
	case 0, 1, 2:
		goto ab
	case 3:
		goto ac
	default:
		a = 14
		goto a
	}
r:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[5]))))
	switch J {
	case 0, 1, 2:
		goto ad
	case 3:
		goto ae
	default:
		a = 13
		goto a
	}
q:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[5]))))
	switch H {
	case 0, 1, 2:
		goto af
	case 3:
		goto ag
	default:
		a = 12
		goto a
	}
p:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[5]))))
	switch F {
	case 0, 1, 2:
		goto ah
	case 3:
		goto ai
	default:
		a = 11
		goto a
	}
o:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[5]))))
	switch D {
	case 0, 1, 2:
		goto aj
	case 3:
		goto ak
	default:
		a = 10
		goto a
	}
n:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[5]))))
	switch B {
	case 0, 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	default:
		a = 9
		goto a
	}
m:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[5]))))
	switch z {
	case 0, 1, 2:
		goto ao
	case 3:
		goto ap
	default:
		a = 8
		goto a
	}
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[5]))))
	switch x {
	case 0, 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	default:
		a = 7
		goto a
	}
k:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[5]))))
	switch v {
	case 0, 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	default:
		a = 6
		goto a
	}
j:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[5]))))
	switch t {
	case 0, 1, 2:
		e = l1
		goto b
	case 3:
		goto aw
	default:
		a = 5
		goto a
	}
i:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[5]))))
	switch r {
	case 0, 1, 2:
		goto ax
	case 3:
		goto ay
	default:
		a = 4
		goto a
	}
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[5]))))
	switch p {
	case 0, 1:
		e = l1
		goto b
	case 2:
		goto az
	case 3:
		goto aA
	default:
		a = 3
		goto a
	}
g:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[5]))))
	switch n {
	case 0, 1, 2:
		e = l1
		goto b
	case 3:
		goto aB
	default:
		a = 2
		goto a
	}
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[5]))))
	switch k {
	case 0, 1, 2:
		e = l1
		goto b
	case 3:
		goto aC
	default:
		a = 1
		goto a
	}
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[5]))))
	switch i {
	case 0:
		e = l1
		goto b
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
	default:
		a = 0
		goto a
	}
	a = 3
	goto a
aE:
	a = 2
	goto a
aD:
	a = 1
	goto a
aC:
	a = 4
	goto a
aB:
	a = 6
	goto a
aA:
	a = 4
	goto a
az:
	a = 15
	goto a
ay:
	a = 5
	goto a
ax:
	m.StepsLeft = c
	return l1 - 1
aw:
	a = 4
	goto a
av:
	a = 5
	goto a
au:
	a = 8
	goto a
at:
	m.StepsLeft = c
	return l1 - 1
as:
	a = 11
	goto a
ar:
	a = 8
	goto a
aq:
	m.StepsLeft = c
	return l1 - 1
ap:
	a = 9
	goto a
ao:
	m.StepsLeft = c
	return l1 - 1
an:
	a = 13
	goto a
am:
	a = 10
	goto a
al:
	m.StepsLeft = c
	return l1 - 3
ak:
	a = 7
	goto a
aj:
	m.StepsLeft = c
	return l1 - 3
ai:
	a = 12
	goto a
ah:
	m.StepsLeft = c
	return l1 - 3
ag:
	a = 11
	goto a
af:
	m.StepsLeft = c
	return l1 - 1
ae:
	a = 14
	goto a
ad:
	m.StepsLeft = c
	return l1 - 1
ac:
	a = 13
	goto a
ab:
	m.StepsLeft = c
	return l1 - 3
aa:
	a = 16
	goto a
Z:
	a = 19
	goto a
Y:
	a = 17
	goto a
X:
	m.StepsLeft = c
	return l1 - 2
W:
	a = 18
	goto a
V:
	m.StepsLeft = c
	return l1 - 2
U:
	a = 15
	goto a
T:
	a = 20
	goto a
S:
	a = 19
	goto a
R:
	m.StepsLeft = c
	return l1 - 2
Q:
	a = 22
	goto a
P:
	m.StepsLeft = c
	return l1 - 2
O:
	e = l1 - 2
	goto b
N:
	m.StepsLeft = c
	return l1 - 2
M:
	m.StepsLeft = c
	return l1 - 2
L:
	m.StepsLeft = c
	return l1 - 2
K:
	m.StepsLeft = c
	return l1 - 3
J:
	m.StepsLeft = c
	return l1 - 1
I:
	m.StepsLeft = c
	return l1 - 1
H:
	m.StepsLeft = c
	return l1 - 3
G:
	m.StepsLeft = c
	return l1 - 3
F:
	m.StepsLeft = c
	return l1 - 3
E:
	m.StepsLeft = c
	return l1 - 1
D:
	m.StepsLeft = c
	return l1 - 1
C:
	m.StepsLeft = c
	return l1 - 1
B:
	m.StepsLeft = c
	return l1 - 1
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bZ, b0, b1, b2, b3, q, b4, b5, b6, b7, b8, b9, W, X, aK int32
	var z, aL, A, ca, cb, cc, cd, ce, cf, cg, e, ch, aM, ao, ap, l int32
	var ci, aN, aO, cj, ck, cl, cm, cn, aP, co, cp, n, r, cq, cr, cs int32
	var ct, cu, cv, cw, B, cx, aq, cy, aQ, cz, C, cA, aR, aS, aT, ar int32
	var cB, Y, as, cC, aU, aV, cD, cE, at, au, cF, cG, aW, cH, av, cI int32
	var o, aw, cJ, cK, ax, cL, aX, ay, aY, aZ, cM, cN, cO, Z, az, cP int32
	var a0, cQ, cR, aa, ab, ac, cS, cT, cU, cV, cW, cX, a1, cY, cZ, c0 int32
	var aA, c1, c, c2, c3, d, ad, c4, a2, c5, c6, c7, D, c8, a3, c9 int32
	var da, db, aB, dc, E, dd, de, a4, a5, F, G, s, a6, df, dg, a7 int32
	var dh, di, dj, dk, dl, a8, dm, dn, ae, a9, do, dp, dq, dr, ds, dt int32
	var du, ba, dv, dw, af, dx, bb, aC, dy, dz, t, dA, bc, dB, bd, dC int32
	var dD, dE, dF, dG, dH, be, dI, dJ, dK, bf, dL, bg, H, dM, dN, dO int32
	var bh, dP, dQ, I, dR, bi, dS, dT, dU, aD, dV, J, dW, dX, bj, bk int32
	var K, L, u, bl, dY, dZ, bm, d0, d1, d2, d3, d4, bn, d5, d6, ag int32
	var bo, d7, d8, d9, ea, eb, ec, ed, bp, ee, ef, ah, eg, bq, aE, eh int32
	var ei, v, ej, br, ek, bs, el, em, en, eo, ep, eq, bt, er, es, et int32
	var bu, eu, bv, N, ev, ew, ex, bw, ey, ez, O, eA, bx, eB, eC, eD int32
	var aF, eE, P, eF, eG, by, eH, bz, Q, R, p, bA, eI, eJ, bB, eK int32
	var eL, eM, eN, eO, bC, eP, eQ, ai, bD, eR, eS, eT, eU, eV, eW, eX int32
	var bE, eY, eZ, aj, e0, bF, aG, e1, e2, w, e3, bG, e4, bH, e5, e6 int32
	var e7, e8, e9, fa, bI, fb, fc, fd, bJ, fe, bK, S, ff, fg, fh, bL int32
	var fi, fj, T, fk, bM, fl, fm, fn, aH, fo, U, fp, fq, bN, ak, al int32
	var fr, fs, bO, ft, fu, fv, fw, fx, bP, fy, fz, am, bQ, fA, fB, fC int32
	var fD, fE, fF, fG, bR, fH, fI, an, fJ, bS, aI, fK, fL, x, fM, bT int32
	var fN, bU, fO, fP, fQ, fR, fS, fT, bV, fU, fV, fW, bW, fX, bX, bY int32
	var aJ, fY, fZ, f0, f1, f, g, h, i, j, k, f2, f3, f4, f5, f6 int32
	var f7, y, f8, f9, ga int32
	_ = fZ
	V = 0
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	W = l0
	X = l1
	aK = l2
	z = V
	aL = V
	A = V
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	e = V
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	ap = aK
	l = aL
o:
	ci = m.G1
	aN = 0
	if base.B2i32(ci == aN)|base.B2i32(e == aN) != 0 {
		goto p
	}
	c = X
q:
	c2 = m.G1
	if c2 == 0 {
		goto r
	}
	d = W
	ad = ap
s:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	c6 = m.G1
	if c6 == 0 {
		goto v
	}
	D = ad
w:
	c8 = m.G1
	if D != 0 {
		goto x
	}
	a3 = 1
y:
	if a3 != 0 {
		goto z
	}
	E = D
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	F = E
	G = z
	s = A
C:
	a6 = 1
	df = m.G1
	if df|s == 0 {
		H = G<<(uint(a6)%32) | a6
		goto D
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	bg = G
F:
	H = bg
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	bh = F
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	I = bh
J:
	dR = m.G1
	if I != 0 {
		goto K
	}
	bi = 1
L:
	if bi != 0 {
		goto M
	}
	J = I
N:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	K = J
	L = H
	u = s
P:
	bl = 1
	dY = m.G1
	if dY|u == 0 {
		N = L<<(uint(bl)%32) | bl
		goto Q
	}
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	bv = L
S:
	N = bv
Q:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	bw = K
U:
	ey = m.G1
	if ey == 0 {
		goto V
	}
	O = bw
W:
	eA = m.G1
	if O != 0 {
		goto X
	}
	bx = 1
Y:
	if bx != 0 {
		goto Z
	}
	P = O
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	Q = P
	R = N
	p = u
ac:
	bA = 1
	eI = m.G1
	if eI|p == 0 {
		S = R<<(uint(bA)%32) | bA
		goto ad
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
	bK = R
af:
	S = bK
ad:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
	bL = Q
ah:
	fi = m.G1
	if fi == 0 {
		goto ai
	}
	T = bL
aj:
	fk = m.G1
	if T != 0 {
		goto ak
	}
	bM = 1
al:
	if bM != 0 {
		goto am
	}
	U = T
an:
	fp = m.G1
	if fp == 0 {
		goto ao
	}
	ak = U
	al = S
ap:
	fr = m.G1
	if fr|al != 0 {
		goto aq
	}
	bY = 1
	aJ = d<<(uint(bY)%32) | bY
ar:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 13) != 0 {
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
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = b4
	X = b9
	aK = b5
	z = b6
	aL = b7
	A = b8
	goto k
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = k
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 24
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	e = cg
	goto m
n:
	aM = m.G0
	ao = aM - 16
	m.G0 = ao
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	ap = aM
	l = ao
	goto o
p:
	aO = 0
	cj = m.G1
	if cj == 2 {
		goto av
	}
	n = W
	r = X
aw:
	cq = m.G1
	if cq == 2 {
		goto ax
	}
	B = aO
ay:
	cx = m.G1
	if cx != 0 {
		goto az
	}
	aq = base.B2i32(n < 0)
aA:
	cy = m.G1
	if cy == 0 {
		goto aB
	}
	aQ = aq
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	Y = n
	as = r
aE:
	cC = m.G1
	aU = 0
	if base.B2i32(cC == aU)|base.B2i32(B == aU) != 0 {
		goto aF
	}
aG:
	cE = m.G1
	if cE == 0 {
		goto aH
	}
	at = Y
	au = as
aI:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(B == 1) != 0 {
		goto aJ
	}
	av = at
aK:
	cI = m.G1
	if cI == 0 {
		goto aL
	}
	o = av
	aw = au
aM:
	cJ = m.G1
	cK = m.G1
	if cK != 0 {
		goto aN
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&32768 == 0 {
		goto aO
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aX = cL
aP:
	ay = ax
	aY = base.B2i32(aX == 0)
aQ:
	if aY != 0 {
		goto aR
	}
	aZ = 1
aS:
	if aZ != 0 {
		goto aT
	}
aU:
	cO = m.G1
	if cO == 0 {
		goto aV
	}
	Z = o
	az = ay
d:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(B == 3) != 0 {
		goto aW
	}
aX:
	cR = m.G1
	if cR == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c1 = m.G1
	if c1 == 1 {
		f = W
		g = X
		h = ap
		i = z
		j = A
		k = 0
		goto a
	}
	c = aA
	goto q
av:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	n = co
	r = cp
	goto aw
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aa
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	aA = 0
	goto c
ax:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = cw
	goto ay
az:
	aq = aO
	goto aA
aB:
	if aq != 0 {
		Z = n
		az = r
		goto d
	}
	aQ = base.B2i32(n == 0)
	goto aC
aD:
	if aQ != 0 {
		at = n
		au = r
		goto aI
	}
	if n != 1 {
		Z = n
		az = r
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = base.B2i32(C == 0)
	if C == 0 {
		ar = cA
		goto e
	}
	aR = C & 3
	if aR != 0 {
		ar = aR
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = base.B2i32(aS&31 == 8)
	if aS&31 == 8 {
		o = C
		aw = aT
		goto aM
	}
	ar = aT
e:
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = cB
	as = ar
	goto aE
aF:
	aV = 0
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16846222, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aa = Y
		ab = as
		ac = aV
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	cG = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cH = m.G1
	if cH == aW {
		aa = at
		ab = au
		ac = aW
		goto b
	}
	av = cG
	goto aK
aL:
	aA = av
	goto c
aN:
	ay = aw
	aY = aw
	goto aQ
aO:
	aX = int32(uint32(ax)>>16) & 15
	goto aP
aR:
	aZ = cJ
	goto aS
aT:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(B == 2) != 0 {
		goto aZ
	}
a0:
	goto aU
aZ:
	m.StepsLeft = b - 1
	Fn5864(m, o, 682, o)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aa = o
		ab = ay
		ac = 2
		goto b
	}
	goto a0
aV:
	aA = o
	goto c
aW:
	a0 = 1
	m.StepsLeft = b - 1
	Fn10702(m, Z, 0, a0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a0 {
		aa = Z
		ab = az
		ac = 3
		goto b
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 676
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	d = c3 - 1
	ad = l + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn5646(m, 674, ad)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c5 = m.G1
	if c5 == a2 {
		f = d
		g = c
		h = ad
		i = z
		j = A
		k = a2
		goto a
	}
	goto u
v:
	c7 = *(*int32)(unsafe.Add(a, _consts[8]))
	D = c7
	goto w
x:
	a3 = c8
	goto y
z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 2) != 0 {
		goto a1
	}
	aB = D
a2:
	dc = m.G1
	if dc == 0 {
		goto a3
	}
a4:
	E = aB
	goto A
a1:
	m.StepsLeft = b - 1
	da = Fn9860(m, 16849619, 21)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = d
		g = c
		h = D
		i = z
		j = A
		k = 2
		goto a
	}
	aB = da
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[8])) = aB
	goto a4
B:
	if E&1 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	de = Fn9868(m, E)
	a = m.M
	b = m.StepsLeft
	a4 = de
a6:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	F = a4
	G = a5
	s = base.B2i32(1073741823 < uint32(a5))
	goto C
a5:
	a4 = E<<8 | 14
	goto a6
E:
	a7 = 0
	dh = m.G1
	if dh == 2 {
		goto a7
	}
	ae = G
	a9 = a7
a8:
	do = m.G1
	if do == 2 {
		goto a9
	}
	ba = a7
ba:
	dv = m.G1
	if dv == 0 {
		goto bb
	}
	af = a9
bc:
	dx = m.G1
	bb = 0
	if base.B2i32(dx == bb)|base.B2i32(ba == bb) != 0 {
		goto bd
	}
	t = af
be:
	dA = m.G1
	if dA == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		f = d
		g = c
		h = F
		i = G
		j = s
		k = 3
		goto a
	}
	bg = bf
	goto F
a7:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(a8)))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ae = dm
	a9 = dn
	goto a8
bg:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ae
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = af
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bf = 0
	goto f
a9:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = du
	goto ba
bb:
	dw = *(*int32)(unsafe.Add(a, _consts[9]))
	af = dw
	goto bc
bd:
	aC = 1
	m.StepsLeft = b - 1
	dy = Fn4097(m, af, aC, aC)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == aC {
		goto bg
	}
	t = dy
	goto be
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc&16384 != 0 {
		goto bh
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ae
	bd = 1
bi:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bd
	bf = t
	goto f
bh:
	*(*int32)(unsafe.Add(a, uint32(t))) = bc&-16744449 | 32768
	bd = ae
	goto bi
G:
	m.StepsLeft = b - 1
	dN = Fn5910(m, c, F, H)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = d
		g = c
		h = F
		i = H
		j = s
		k = 4
		goto a
	}
	bh = dN
	goto H
I:
	dQ = *(*int32)(unsafe.Add(a, _consts[10]))
	I = dQ
	goto J
K:
	bi = dR
	goto L
M:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 5) != 0 {
		goto bj
	}
	aD = I
bk:
	dV = m.G1
	if dV == 0 {
		goto bl
	}
bm:
	J = aD
	goto N
bj:
	m.StepsLeft = b - 1
	dT = Fn9860(m, 16849617, 23)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		f = d
		g = c
		h = I
		i = H
		j = s
		k = 5
		goto a
	}
	aD = dT
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[10])) = aD
	goto bm
O:
	if J&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	dX = Fn9868(m, J)
	a = m.M
	b = m.StepsLeft
	bj = dX
bo:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = bj
	L = bk
	u = base.B2i32(1073741823 < uint32(bk))
	goto P
bn:
	bj = J<<8 | 14
	goto bo
R:
	bm = 0
	d0 = m.G1
	if d0 == 2 {
		goto bp
	}
	ag = L
	bo = bm
bq:
	d7 = m.G1
	if d7 == 2 {
		goto br
	}
	bp = bm
bs:
	ee = m.G1
	if ee == 0 {
		goto bt
	}
	ah = bo
bu:
	eg = m.G1
	bq = 0
	if base.B2i32(eg == bq)|base.B2i32(bp == bq) != 0 {
		goto bv
	}
	v = ah
bw:
	ej = m.G1
	if ej == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eu = m.G1
	if eu == 1 {
		f = d
		g = c
		h = K
		i = L
		j = u
		k = 6
		goto a
	}
	bv = bu
	goto S
bp:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ag = d5
	bo = d6
	goto bq
by:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ah
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	bu = 0
	goto g
br:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bp = ed
	goto bs
bt:
	ef = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = ef
	goto bu
bv:
	aE = 1
	m.StepsLeft = b - 1
	eh = Fn4097(m, ah, aE, aE)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == aE {
		goto by
	}
	v = eh
	goto bw
bx:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br&16384 != 0 {
		goto bz
	}
	ek = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	bs = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bs
	bu = v
	goto g
bz:
	*(*int32)(unsafe.Add(a, uint32(v))) = br&-16744449 | 32768
	bs = ag
	goto bA
T:
	m.StepsLeft = b - 1
	ew = Fn5910(m, c, K, N)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		f = d
		g = c
		h = K
		i = N
		j = u
		k = 7
		goto a
	}
	bw = ew
	goto U
V:
	ez = *(*int32)(unsafe.Add(a, _consts[11]))
	O = ez
	goto W
X:
	bx = eA
	goto Y
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 8) != 0 {
		goto bB
	}
	aF = O
bC:
	eE = m.G1
	if eE == 0 {
		goto bD
	}
bE:
	P = aF
	goto aa
bB:
	m.StepsLeft = b - 1
	eC = Fn9860(m, 16849594, 22)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		f = d
		g = c
		h = O
		i = N
		j = u
		k = 8
		goto a
	}
	aF = eC
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[11])) = aF
	goto bE
ab:
	if P&1 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	eG = Fn9868(m, P)
	a = m.M
	b = m.StepsLeft
	by = eG
bG:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = d - eH
	Q = by
	R = bz
	p = base.B2i32(1073741823 < uint32(bz))
	goto ac
bF:
	by = P<<8 | 14
	goto bG
ae:
	bB = 0
	eK = m.G1
	if eK == 2 {
		goto bH
	}
	ai = R
	bD = bB
bI:
	eR = m.G1
	if eR == 2 {
		goto bJ
	}
	bE = bB
bK:
	eY = m.G1
	if eY == 0 {
		goto bL
	}
	aj = bD
bM:
	e0 = m.G1
	bF = 0
	if base.B2i32(e0 == bF)|base.B2i32(bE == bF) != 0 {
		goto bN
	}
	w = aj
bO:
	e3 = m.G1
	if e3 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		f = d
		g = c
		h = Q
		i = R
		j = p
		k = 9
		goto a
	}
	bK = bJ
	goto af
bH:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bC)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ai = eP
	bD = eQ
	goto bI
bQ:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aj
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	bJ = 0
	goto h
bJ:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bE = eX
	goto bK
bL:
	eZ = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = eZ
	goto bM
bN:
	aG = 1
	m.StepsLeft = b - 1
	e1 = Fn4097(m, aj, aG, aG)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == aG {
		goto bQ
	}
	w = e1
	goto bO
bP:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if bG&16384 != 0 {
		goto bR
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = ai
	bH = 1
bS:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bH
	bJ = w
	goto h
bR:
	*(*int32)(unsafe.Add(a, uint32(w))) = bG&-16744449 | 32768
	bH = ai
	goto bS
ag:
	m.StepsLeft = b - 1
	fg = Fn5910(m, c, Q, S)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = d
		g = c
		h = Q
		i = S
		j = p
		k = 10
		goto a
	}
	bL = fg
	goto ah
ai:
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	T = fj
	goto aj
ak:
	bM = fk
	goto al
am:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 11) != 0 {
		goto bT
	}
	aH = T
bU:
	fo = m.G1
	if fo == 0 {
		goto bV
	}
bW:
	U = aH
	goto an
bT:
	m.StepsLeft = b - 1
	fm = Fn9860(m, 16849550, 15)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		f = d
		g = c
		h = T
		i = S
		j = p
		k = 11
		goto a
	}
	aH = fm
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[12])) = aH
	goto bW
ao:
	if U&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	fq = Fn9868(m, U)
	a = m.M
	b = m.StepsLeft
	bN = fq
bY:
	ak = bN
	al = base.B2i32(1073741823 < uint32(d))
	goto ap
bX:
	bN = U<<8 | 14
	goto bY
aq:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 12) != 0 {
		goto bZ
	}
	bX = d
b0:
	aJ = bX
	goto ar
bZ:
	bO = 0
	ft = m.G1
	if ft == 2 {
		goto b1
	}
	am = d
	bQ = bO
b2:
	fA = m.G1
	if fA == 2 {
		goto b3
	}
	bR = bO
b4:
	fH = m.G1
	if fH == 0 {
		goto b5
	}
	an = bQ
b6:
	fJ = m.G1
	bS = 0
	if base.B2i32(fJ == bS)|base.B2i32(bR == bS) != 0 {
		goto b7
	}
	x = an
b8:
	fM = m.G1
	if fM == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fX = m.G1
	if fX == 1 {
		f = d
		g = c
		h = ak
		i = al
		j = p
		k = 12
		goto a
	}
	bX = bW
	goto b0
b1:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 8
	fx = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bP)))
	fz = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	am = fy
	bQ = fz
	goto b2
ca:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = am
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = an
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 8
	bW = 0
	goto i
b3:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bR = fG
	goto b4
b5:
	fI = *(*int32)(unsafe.Add(a, _consts[9]))
	an = fI
	goto b6
b7:
	aI = 1
	m.StepsLeft = b - 1
	fK = Fn4097(m, an, aI, aI)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == aI {
		goto ca
	}
	x = fK
	goto b8
b9:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if bT&16384 != 0 {
		goto cb
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = am
	bU = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = bU
	bW = x
	goto i
cb:
	*(*int32)(unsafe.Add(a, uint32(x))) = bT&-16744449 | 32768
	bU = am
	goto cc
as:
	m.StepsLeft = b - 1
	fZ = Fn5910(m, c, ak, aJ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = aJ
		g = c
		h = ak
		i = al
		j = p
		k = 13
		goto a
	}
	goto at
au:
	m.G0 = l + 16
	m.StepsLeft = b
	return c
}
func Fn938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, ay, az, aA, N, aB, aC, aD, p, q, ac, aE, aF, aG, aH int32
	var aI, aJ, aK, d, aL, aM, ad, j, aN, ae, af, aO, aP, aQ, aR, aS int32
	var ag, aT, aU, h, k, aV, aW, aX, aY, aZ, a0, a1, l, a2, O, a3 int32
	var ah, a4, n, a5, ai, aj, ak, P, a6, r, Q, a7, al, am, a8, a9 int32
	var R, S, ba, bb, an, bc, T, bd, i, U, be, bf, V, bg, ao, W int32
	var ap, aq, bh, bi, bj, s, X, bk, ar, bl, bm, t, u, v, bn, bo int32
	var bp, bq, br, bs, as, bt, bu, bv, Y, bw, c, bx, by, o, bz, at int32
	var bA, bB, au, bC, w, bD, bE, bF, bG, x, bH, bI, bJ, bK, y, bL int32
	var bM, bN, bO, z, bP, bQ, bR, bS, A, bT, bU, bV, bW, B, bX, bY int32
	var bZ, b0, C, b1, b2, b3, b4, D, b5, b6, b7, b8, E, b9, ca, cb int32
	var cc, F, cd, ce, cf, cg, G, ch, ci, cj, ck, H, cl, cm, cn, co int32
	var I, cp, cq, cr, cs, J, ct, cu, cv, cw, K, cx, cy, cz, cA, L int32
	var cB, cC, cD, cE, Z, cF, av, cG, aa, cH, cI, cJ, e, f, g, cK int32
	var cL, cM, cN, cO, cP, ab, cQ, cR, cS int32
	aw = m.G1
	if aw == 2 {
		goto f
	}
	p = l0
	q = l1
	ac = l2
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = 0
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	j = ac
k:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(d == ae) != 0 {
		goto l
	}
	c = q
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	o = p
o:
	bz = m.G1
	if o != 0 {
		goto p
	}
	at = 1
q:
	if at != 0 {
		goto r
	}
	av = o
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	aa = av
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 18) != 0 {
		goto v
	}
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	p = aB
	q = aC
	ac = aD
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = g
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = j
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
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
	d = aK
	goto i
j:
	aM = m.G0
	ad = aM - 16
	m.G0 = ad
	j = ad
	goto k
l:
	af = 0
	aO = m.G1
	if aO == 2 {
		goto y
	}
	h = p
	k = q
z:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	l = af
B:
	a2 = m.G1
	if a2 != 0 {
		goto C
	}
	O = base.B2i32(h < 0)
D:
	a3 = m.G1
	if a3 == 0 {
		goto E
	}
	ah = O
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	r = h
	Q = k
H:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(l == al) != 0 {
		goto I
	}
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	R = r
	S = Q
L:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	T = R
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	i = T
	U = S
P:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V&32768 == 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ao = bg
S:
	W = V
	ap = base.B2i32(ao == 0)
T:
	if ap != 0 {
		goto U
	}
	aq = 1
V:
	if aq != 0 {
		goto W
	}
X:
	bj = m.G1
	if bj == 0 {
		goto Y
	}
	s = i
	X = W
d:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		e = p
		f = q
		g = 0
		goto a
	}
	c = Y
	goto m
y:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = aT
	k = aU
	goto z
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = v
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = u
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	Y = 0
	goto c
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto B
C:
	O = af
	goto D
E:
	if O != 0 {
		s = h
		X = k
		goto d
	}
	ah = base.B2i32(h == 0)
	goto F
G:
	if ah != 0 {
		R = h
		S = k
		goto L
	}
	if h != 1 {
		s = h
		X = k
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = base.B2i32(n == 0)
	if n == 0 {
		P = a5
		goto e
	}
	ai = n & 3
	if ai != 0 {
		P = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(aj&31 == 8)
	if aj&31 == 8 {
		i = n
		U = ak
		goto P
	}
	P = ak
e:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	r = a6
	Q = P
	goto H
I:
	am = 0
	m.StepsLeft = b - 1
	Fn4959(m, r, 16846222, am)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = r
		u = Q
		v = am
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	bb = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	an = 1
	bc = m.G1
	if bc == an {
		t = R
		u = S
		v = an
		goto b
	}
	T = bb
	goto N
O:
	Y = T
	goto c
Q:
	W = U
	ap = U
	goto T
R:
	ao = int32(uint32(V)>>16) & 15
	goto S
U:
	aq = be
	goto V
W:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 2) != 0 {
		goto ac
	}
ad:
	goto X
ac:
	m.StepsLeft = b - 1
	Fn5864(m, i, 682, i)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = i
		u = W
		v = 2
		goto b
	}
	goto ad
Y:
	Y = i
	goto c
Z:
	ar = 1
	m.StepsLeft = b - 1
	Fn10702(m, s, 0, ar)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ar {
		t = s
		u = X
		v = 3
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	o = by
	goto o
p:
	at = bz
	goto q
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto ae
	}
	w = o
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
ah:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ai
	}
	x = w
aj:
	bH = m.G1
	if bH == 0 {
		goto ak
	}
al:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto am
	}
	y = x
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
ap:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 4) != 0 {
		goto aq
	}
	z = y
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
at:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 5) != 0 {
		goto au
	}
	A = z
av:
	bT = m.G1
	if bT == 0 {
		goto aw
	}
ax:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
	B = A
az:
	bX = m.G1
	if bX == 0 {
		goto aA
	}
aB:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
	C = B
aD:
	b1 = m.G1
	if b1 == 0 {
		goto aE
	}
aF:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 8) != 0 {
		goto aG
	}
	D = C
aH:
	b5 = m.G1
	if b5 == 0 {
		goto aI
	}
aJ:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(d == 9) != 0 {
		goto aK
	}
	E = D
aL:
	b9 = m.G1
	if b9 == 0 {
		goto aM
	}
aN:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 10) != 0 {
		goto aO
	}
	F = E
aP:
	cd = m.G1
	if cd == 0 {
		goto aQ
	}
aR:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(d == 11) != 0 {
		goto aS
	}
	G = F
aT:
	ch = m.G1
	if ch == 0 {
		goto aU
	}
aV:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	H = G
aX:
	cl = m.G1
	if cl == 0 {
		goto aY
	}
aZ:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 13) != 0 {
		goto a0
	}
	I = H
a1:
	cp = m.G1
	if cp == 0 {
		goto a2
	}
a3:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
	J = I
a5:
	ct = m.G1
	if ct == 0 {
		goto a6
	}
a7:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
	K = J
a9:
	cx = m.G1
	if cx == 0 {
		goto ba
	}
bb:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 16) != 0 {
		goto bc
	}
	L = K
bd:
	cB = m.G1
	if cB == 0 {
		goto be
	}
bf:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 17) != 0 {
		goto bg
	}
	Z = L
bh:
	cF = m.G1
	if cF == 0 {
		goto bi
	}
bj:
	av = Z
	goto s
ae:
	m.StepsLeft = b - 1
	bB = Fn9860(m, 16783915, 9)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		e = o
		f = c
		g = au
		goto a
	}
	w = bB
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[13])) = w
	goto ah
ai:
	m.StepsLeft = b - 1
	bF = Fn9860(m, 16864240, 10)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		e = w
		f = c
		g = 2
		goto a
	}
	x = bF
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[14])) = x
	goto al
am:
	m.StepsLeft = b - 1
	bJ = Fn9860(m, 16831326, 10)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		e = x
		f = c
		g = 3
		goto a
	}
	y = bJ
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[15])) = y
	goto ap
aq:
	m.StepsLeft = b - 1
	bN = Fn9860(m, 16910604, 16)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		e = y
		f = c
		g = 4
		goto a
	}
	z = bN
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[16])) = z
	goto at
au:
	m.StepsLeft = b - 1
	bR = Fn9860(m, 16908635, 11)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		e = z
		f = c
		g = 5
		goto a
	}
	A = bR
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[17])) = A
	goto ax
ay:
	m.StepsLeft = b - 1
	bV = Fn9860(m, 16837412, 10)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		e = A
		f = c
		g = 6
		goto a
	}
	B = bV
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[18])) = B
	goto aB
aC:
	m.StepsLeft = b - 1
	bZ = Fn9860(m, 16793299, 10)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		e = B
		f = c
		g = 7
		goto a
	}
	C = bZ
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[19])) = C
	goto aF
aG:
	m.StepsLeft = b - 1
	b3 = Fn9860(m, 16832133, 10)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = C
		f = c
		g = 8
		goto a
	}
	D = b3
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn9860(m, 16863725, 12)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		e = D
		f = c
		g = 9
		goto a
	}
	E = b7
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[21])) = E
	goto aN
aO:
	m.StepsLeft = b - 1
	cb = Fn9860(m, 16778279, 16)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		e = E
		f = c
		g = 10
		goto a
	}
	F = cb
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	goto aR
aS:
	m.StepsLeft = b - 1
	cf = Fn9860(m, 16837552, 14)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		e = F
		f = c
		g = 11
		goto a
	}
	G = cf
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[23])) = G
	goto aV
aW:
	m.StepsLeft = b - 1
	cj = Fn9860(m, 16883848, 15)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		e = G
		f = c
		g = 12
		goto a
	}
	H = cj
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[24])) = H
	goto aZ
a0:
	m.StepsLeft = b - 1
	cn = Fn9860(m, 16883831, 16)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = H
		f = c
		g = 13
		goto a
	}
	I = cn
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[25])) = I
	goto a3
a4:
	m.StepsLeft = b - 1
	cr = Fn9860(m, 16810969, 12)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		e = I
		f = c
		g = 14
		goto a
	}
	J = cr
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[26])) = J
	goto a7
a8:
	m.StepsLeft = b - 1
	cv = Fn9860(m, 16808847, 16)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = J
		f = c
		g = 15
		goto a
	}
	K = cv
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[27])) = K
	goto bb
bc:
	m.StepsLeft = b - 1
	cz = Fn9860(m, 16857758, 12)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		e = K
		f = c
		g = 16
		goto a
	}
	L = cz
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[28])) = L
	goto bf
bg:
	m.StepsLeft = b - 1
	cD = Fn9860(m, 16885416, 18)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		e = L
		f = c
		g = 17
		goto a
	}
	Z = cD
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[29])) = Z
	goto bj
t:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 678
	aa = j + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn5646(m, 674, aa)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = aa
		f = c
		g = 18
		goto a
	}
	goto w
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
}
func Fn966(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bp, bq, br, bs, bt, w, bu, bv, bw, bx, by, bz, bA, A, aG int32
	var aH, aI, aJ, aK, d, bB, bC, bD, bE, bF, bG, bH, e, bI, bJ, Y int32
	var bK, bL, bM, bN, n, Z, b, x, y, o, bO, aL, bP, bQ, bR, aq int32
	var bS, aM, aa, bT, aN, bU, bV, aO, bW, aP, aQ, ar, as, p, bX, aR int32
	var ab, I, bY, B, bZ, aS, b0, b1, J, b2, at, aT, aU, aV, b3, au int32
	var aW, av, ac, ad, K, L, b4, b5, b6, aw, b7, ax, ae, aX, N, ay int32
	var b8, C, af, aY, aZ, a0, a1, D, E, O, P, Q, b9, az, ca, a2 int32
	var a3, a4, F, R, r, s, t, cb, ag, cc, ah, cd, ce, a5, cf, ai int32
	var cg, ch, ci, a6, aj, G, cj, a7, ak, al, ck, q, cl, a8, cm, cn int32
	var u, co, S, am, a9, T, cp, aA, aB, aC, an, ao, cq, cr, cs, ba int32
	var H, U, V, W, ct, bb, ap, aD, aE, cu, cv, bc, X, bd, be, cw int32
	var cx, cy, bf, bg, cz, cA, bh, bi, bj, bk, bl, bm, bn, bo, cB, cC int32
	var aF, cD, cE, cF, f, g, h, i, j, k, l, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	v = 0
	bp = m.G1
	if bp == 2 {
		goto e
	}
	A = l0
	aG = v
	aH = v
	aI = v
	aJ = v
	aK = v
	d = v
f:
	bB = m.G1
	if bB == 2 {
		goto g
	}
	e = v
h:
	bI = m.G1
	if bI == 0 {
		goto i
	}
	n = A
	Z = aG
	b = aH
	x = aI
	y = aJ
	o = aK
j:
	bO = m.G1
	aL = 0
	if base.B2i32(bO == aL)|base.B2i32(e == aL) != 0 {
		goto k
	}
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	aq = Z
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	aa = aq
p:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ar = aa
	as = x
	p = y
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	ab = ar
	I = as
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	B = o
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	J = I
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	aU = J
	aV = B
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = ab
	ad = aU
	K = aV
	L = d
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aw = p
F:
	b7 = m.G1
	if b7 == 0 {
		D = ac
		E = ad
		O = aw
		P = K
		Q = L
		goto b
	}
	ax = ac
	ae = ad
	aX = aw
	N = K
	ay = L
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	aZ = ax
	a0 = ae
	a1 = aX
I:
	D = aZ
	E = a0
	O = a1
	P = N
	Q = ay
b:
	b9 = m.G1
	if b9 == 0 {
		goto J
	}
	a3 = D
	a4 = O
K:
	F = a3
	R = E
	r = a4
	s = P
	t = Q
d:
	cb = m.G1
	if cb != 0 {
		goto L
	}
	ag = base.B2i32(n&-3 == 0)
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	ah = ag
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	a5 = ah
R:
	cf = m.G1
	if cf != 0 {
		goto S
	}
	ai = b + 8
T:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	ci = m.G1
	if ci == 0 {
		goto W
	}
	aj = ai
	G = R
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	ak = aj
	al = F
Z:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
	q = al
ab:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	u = G
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	a9 = q
	T = u
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	aC = ak
	an = a9
	ao = r
ah:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	ba = an
aj:
	H = aC
	U = ba
	V = T
	W = ao
c:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
al:
	bb = H
	ap = U
	aD = V
	aE = W
am:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = bc
	bd = base.B2i32(bc == 0)
ao:
	if bd != 0 {
		goto ap
	}
	be = 1
aq:
	if be != 0 {
		goto ar
	}
	bg = X
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	bj = bg
	bk = ap
	bl = aD
	bm = aE
	bn = s
	bo = t
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	aF = bj
aw:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	cF = m.G1
	if cF == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+20))
	by = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	A = bu
	aG = bA
	aH = bv
	aI = bw
	aJ = bz
	aK = bx
	d = by
	goto f
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = l
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = k
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 28
	m.StepsLeft = c
	return 0
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto h
i:
	bJ = m.G0
	Y = bJ - 4160
	m.G0 = Y
	base.MemoryFill(m, Y+12, int32(0), int32(4148))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = bN
	Z = Y + 8
	b = Y
	x = bL
	y = bK
	o = bM
	goto j
k:
	m.StepsLeft = c - 1
	Fn969(m, Z, y, x, o, n)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = n
		g = Z
		h = x
		i = y
		j = o
		k = d
		l = 0
		goto a
	}
	goto l
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = base.B2i32(bR == 0)
	goto n
o:
	if aq == 0 {
		goto aA
	}
aB:
	aa = b + 8
	goto p
aA:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM != 0 {
		F = aM
		R = x
		r = y
		s = o
		t = d
		goto d
	}
	goto aB
q:
	m.StepsLeft = c - 1
	Fn5703(m, 692, aa)
	a = m.M
	c = m.StepsLeft
	aN = 1
	bU = m.G1
	if bU == aN {
		f = n
		g = aa
		h = x
		i = y
		j = o
		k = d
		l = aN
		goto a
	}
	goto r
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bW = base.B2i32(aO&1 == 0)
	if aO&1 == 0 {
		F = bW
		R = x
		r = y
		s = o
		t = d
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aQ = aP + 3
	ar = base.B2i32(4096 <= uint32(aQ))
	as = aQ
	p = aP
	goto t
u:
	if ar != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ab = base.B2i32(aR == 0)
		I = aR
		goto v
	}
	D = p
	E = as
	O = p
	P = o
	Q = d
	goto b
w:
	if ab != 0 {
		aU = I
		aV = o
		goto B
	}
	B = b - -64
	goto x
y:
	aS = 1
	m.StepsLeft = c - 1
	b0 = Fn12537(m, B, aS, p, I)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == aS {
		f = n
		g = ab
		h = I
		i = p
		j = B
		k = d
		l = 2
		goto a
	}
	J = b0
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aT = base.B2i32(uint32(J) < uint32(at))
	if uint32(J) < uint32(at) {
		ax = at
		ae = J
		aX = aT
		N = B
		ay = d
		goto G
	}
	D = 0
	E = 3
	O = aT
	P = B
	Q = d
	goto b
C:
	au = 0
	aW = 3
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if av == au {
		D = au
		E = aW
		O = p
		P = av
		Q = d
		goto b
	}
	ac = au
	ad = aW
	K = av
	L = b - -64
	goto D
E:
	m.StepsLeft = c - 1
	b5 = Fn9433(m, K, L, p)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		f = n
		g = ac
		h = ad
		i = p
		j = K
		k = L
		l = 3
		goto a
	}
	aw = b5
	goto F
H:
	C = ax - ae
	if C != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	af = C + 3
	aY = base.B2i32(4096 <= uint32(af))
	if 4096 <= uint32(af) {
		bj = n
		bk = C
		bl = af
		bm = aY
		bn = N
		bo = ay
		goto au
	}
	aZ = C
	a0 = af
	a1 = aY
	goto I
aC:
	base.MemoryCopy(m, N, ae+N, C)
	goto aD
J:
	az = b + 8 + D
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(az)+58)) = uint8(ca)
	a2 = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(az)+56)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	a3 = az
	a4 = a2
	goto K
L:
	ag = n
	goto M
N:
	if ag != 0 {
		a5 = ag
		goto R
	}
	ah = b + 8
	goto O
P:
	m.StepsLeft = c - 1
	Fn9207(m, 693, ah)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = ah
		g = F
		h = R
		i = r
		j = s
		k = t
		l = 4
		goto a
	}
	goto Q
S:
	ai = a5
	goto T
U:
	m.StepsLeft = c - 1
	Fn5646(m, 694, ai)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = ai
		g = F
		h = R
		i = r
		j = s
		k = t
		l = 5
		goto a
	}
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = base.B2i32(a6 == 0)
	G = a6
	goto X
Y:
	if aj != 0 {
		bb = aj
		ap = F
		aD = G
		aE = r
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = a7
	al = base.B2i32(a7 == 0)
	goto Z
aa:
	if al != 0 {
		a9 = al
		T = G
		goto af
	}
	q = b - -64
	goto ab
ac:
	a8 = 1
	m.StepsLeft = c - 1
	cm = Fn12537(m, q, a8, G, ak)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == a8 {
		f = ak
		g = q
		h = G
		i = r
		j = s
		k = t
		l = 6
		goto a
	}
	u = cm
	goto ad
ae:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(S) <= uint32(u) {
		H = 0
		U = q
		V = u
		W = S
		goto c
	}
	am = S - u
	if am == 0 {
		H = am
		U = q
		V = u
		W = S
		goto c
	}
	base.MemoryCopy(m, q, q+u, am)
	H = am
	U = q
	V = u
	W = S
	goto c
ag:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB == aA {
		H = aA
		U = aB
		V = T
		W = r
		goto c
	}
	aC = aA
	an = aB
	ao = b - -64
	goto ah
ai:
	m.StepsLeft = c - 1
	cr = Fn9433(m, an, ao, T)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = aC
		g = an
		h = T
		i = ao
		j = s
		k = t
		l = 7
		goto a
	}
	ba = cr
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto al
an:
	X = bb
	bd = ap
	goto ao
ap:
	be = cu
	goto aq
ar:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 8) != 0 {
		goto aE
	}
	bf = X
aF:
	bg = bf
	goto as
aE:
	m.StepsLeft = c - 1
	cx = Fn12527(m, X)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = X
		g = ap
		h = aD
		i = aE
		j = s
		k = t
		l = 8
		goto a
	}
	bf = cx
	goto aF
at:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 4160
	if bh != 0 {
		goto aG
	}
	bi = cA
aH:
	m.StepsLeft = c
	return bi
aG:
	bi = bh
	goto aH
av:
	cC = *(*int32)(unsafe.Add(a, _consts[32]))
	aF = cC
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn4959(m, aF, 16829898, 0)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		f = aF
		g = bk
		h = bl
		i = bm
		j = bn
		k = bo
		l = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dr, ds, dt, du, dv, A, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var c, k, d, f, e, bR, bS, bT, bU, dF, dG, dH, dI, dJ, dK, dL int32
	var i, dM, dN, ar, bV, dO, bW, x, y, h, N, dP, bX, bY, aY, dQ int32
	var bZ, b0, dR, dS, dT, dU, dV, aZ, dW, dX, dY, I, a0, a1, dZ, d0 int32
	var d1, d2, d3, d4, d5, a2, d6, d7, d8, b1, b2, a3, b3, b4, a4, d9 int32
	var b5, ea, eb, a5, ec, ed, a6, ee, ef, b6, eg, b7, eh, b8, b9, ei int32
	var ej, ek, el, em, en, a7, eo, ep, eq, ca, er, as, es, cb, cc, l int32
	var et, at, eu, ev, cd, ce, cf, a8, ew, cg, ex, ey, ez, eA, eB, a9 int32
	var eC, eD, eE, J, ba, bb, eF, eG, eH, eI, eJ, eK, eL, bc, eM, eN int32
	var eO, ch, ci, bd, cj, ck, be, eP, cl, eQ, eR, bf, eS, eT, bg, eU int32
	var eV, cm, eW, cn, eX, co, cp, eY, eZ, e0, e1, e2, e3, bh, e4, e5 int32
	var e6, cq, cr, e7, au, e8, cs, ct, j, e9, fa, cu, cv, fb, cw, cx int32
	var bi, av, aw, fc, ax, bj, bk, fd, fe, ff, cy, fg, cz, fh, cA, cB int32
	var z, ay, bl, fi, az, fj, aA, fk, fl, fm, fn, fo, bm, fp, fq, fr int32
	var O, cC, cD, fs, ft, fu, fv, fw, fx, fy, P, fz, fA, cE, cF, E int32
	var cG, Q, fB, fC, fD, cH, fE, fF, bn, fG, aB, fH, R, fI, fJ, cI int32
	var fK, aC, fL, cJ, fM, aD, fN, fO, fP, bo, fQ, bp, fR, fS, fT, aE int32
	var aF, aG, fU, fV, fW, fX, fY, fZ, bq, f0, f1, f2, cK, f3, cL, w int32
	var f4, aH, f5, aI, f6, f7, f8, f9, ga, br, gb, gc, gd, S, cM, cN int32
	var ge, gf, gg, gh, gi, gj, gk, T, gl, gm, cO, cP, F, cQ, U, gn int32
	var gp, gq, cR, gr, gs, bs, gt, aJ, gu, V, gv, gw, cS, gx, aK, gy int32
	var cT, gz, aL, gA, gB, gC, bt, gD, bu, gE, gF, gG, aM, aN, aO, gH int32
	var gI, gJ, gK, gL, gM, bv, gN, gO, gP, cU, gQ, cV, C, gR, cW, aP int32
	var D, gS, gT, gU, gV, cX, G, gW, g, gX, bw, gY, gZ, g0, g1, g2 int32
	var g3, g4, cY, g5, cZ, g6, g7, c0, aQ, g8, g9, c1, c2, ha, c3, hb int32
	var hc, hd, he, hf, hg, hh, bx, hi, aR, hj, aS, hk, hl, hm, aT, hn int32
	var K, W, X, Y, Z, aa, ab, ho, c4, hp, hq, hr, hs, ht, by, hu int32
	var hv, hw, ac, bz, c5, hx, hy, hz, hA, hB, hC, hD, bA, hE, hF, aU int32
	var c6, hG, c7, c8, hH, hI, hJ, hK, bB, hL, c9, hM, hN, da, db, hO int32
	var hP, hQ, hR, hS, hT, bC, hU, hV, hW, hX, hY, ad, L, ae, af, ag int32
	var ah, ai, hZ, dc, h0, h1, h2, h3, h4, bD, h5, h6, h7, aj, bE, dd int32
	var h8, h9, ia, ib, ic, id, ie, bF, ig, ih, aV, de, ii, df, dg, ij int32
	var ik, il, im, bG, in, dh, io, ip, di, dj, iq, ir, is, it, iu, iv int32
	var bH, iw, ix, iy, iz, iA, ak, al, am, an, ao, ap, aq, iB, iC, iD int32
	var bI, bJ, bK, bL, bM, bN, bO, iE, iF, aW, iG, iH, iI, dk, bP, dl int32
	var dm, dn, do, dp, dq, iJ, iK, iL, bQ, iM, iN, iO, n, o, p, q int32
	var r, s, t, u, v, iP, iQ, iR, iS, iT, iU, B, iV, iW, iX int32
	var aX int64
	H = 0
	dr = m.G1
	if dr == 2 {
		goto t
	}
	c = l0
	k = l1
	d = l2
	f = l3
	e = l4
	bR = H
	bS = H
	bT = H
	bU = H
u:
	dF = m.G1
	if dF == 2 {
		goto v
	}
	i = H
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	bW = H
	x = bR
	y = bS
	h = bT
	N = bU
y:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	aY = N
A:
	dQ = m.G1
	bZ = 0
	if base.B2i32(dQ == bZ)|base.B2i32(i == bZ) != 0 {
		goto B
	}
	as = k
C:
	es = m.G1
	if es == 0 {
		goto D
	}
	cb = aY
E:
	cc = as
	l = cb
F:
	et = m.G1
	if et != 0 {
		goto G
	}
	at = base.B2i32(d == 2)
H:
	eu = m.G1
	if eu == 0 {
		goto I
	}
	a8 = at
J:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 1) != 0 {
		goto K
	}
	au = a8
L:
	e8 = m.G1
	if e8 == 0 {
		goto M
	}
	cs = x
N:
	ct = au
	j = cs
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
	bi = ct
	av = d
	aw = h
Q:
	fc = m.G1
	if fc == 0 {
		goto R
	}
	bk = bi
S:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(i == 2) != 0 {
		goto T
	}
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	cy = bk
W:
	fg = m.G1
	if fg == 0 {
		goto X
	}
	z = cy
	ay = av
	bl = aw
Y:
	fi = m.G1
	if fi == 0 {
		goto Z
	}
	az = bl
aa:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
	cL = az
ac:
	w = cL
ad:
	f4 = m.G1
	if f4 == 0 {
		goto ae
	}
	aH = ay
af:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
	cV = aH
ah:
	C = cV
ai:
	gR = m.G1
	if gR == 0 {
		goto aj
	}
	aP = f
	D = l
ak:
	gS = m.G1
	if gS|aP != 0 {
		goto al
	}
	G = e >> 1
am:
	gW = m.G1
	if gW != 0 {
		goto an
	}
	g = y + 16
ao:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(i == 6) != 0 {
		goto ap
	}
	aR = C
aq:
	hj = m.G1
	if hj == 0 {
		goto ar
	}
	aS = aR
as:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(i == 7) != 0 {
		goto at
	}
	aT = aS
au:
	hn = m.G1
	if hn == 0 {
		goto av
	}
	K = z
	W = aT
	X = g
	Y = G
	Z = j
	aa = w
	ab = D
e:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
ax:
	hY = m.G1
	if hY == 0 {
		goto ay
	}
	ad = K
	L = W
	ae = X
	af = Y
	ag = Z
	ah = aa
	ai = ab
f:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(i == 9) != 0 {
		goto az
	}
aA:
	iA = m.G1
	if iA == 0 {
		goto aB
	}
	ak = ad
	al = L
	am = ae
	an = af
	ao = ag
	ap = ah
	aq = ai
g:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(i == 10) != 0 {
		goto aC
	}
aD:
	iD = m.G1
	if iD == 0 {
		goto aE
	}
	bI = ak
	bJ = al
	bK = am
	bL = an
	bM = ao
	bN = ap
	bO = aq
aF:
	iE = m.G1
	if iE == 0 {
		goto aG
	}
	aW = c
aH:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(i == 11) != 0 {
		goto aI
	}
aJ:
	iI = m.G1
	if iI == 0 {
		goto aK
	}
	dk = aW
	bP = bI
	dl = bJ
	dm = bK
	dn = bL
	do = bM
	dp = bN
	dq = bO
aL:
	iJ = m.G1
	if iJ == 0 {
		goto aM
	}
	bQ = dk
aN:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 12) != 0 {
		goto aO
	}
aP:
	iO = m.G1
	if iO == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 36
	dv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c = dw
	k = dx
	d = dy
	f = dz
	e = dA
	bR = dE
	bS = dB
	bT = dC
	bU = dD
	goto u
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = v
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = s
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 36
	m.StepsLeft = b
	return 0
v:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	i = dL
	goto w
x:
	dN = m.G0
	ar = dN - 80
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = k
	bV = 1
	dO = *(*int32)(unsafe.Add(a, _consts[33]))
	bW = base.B2i32(k == 2)
	x = bV
	y = ar
	h = dO
	N = bV
	goto y
z:
	if bW != 0 {
		cc = k
		l = N
		goto F
	}
	if k == 0 {
		K = k
		W = d
		X = f
		Y = e
		Z = x
		aa = h
		ab = N
		goto e
	}
	if k&3 != 0 {
		K = k
		W = d
		X = f
		Y = e
		Z = x
		aa = h
		ab = N
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	bY = base.B2i32(bX&31 != 5)
	if bX&31 != 5 {
		K = k
		W = d
		X = f
		Y = e
		Z = x
		aa = h
		ab = bY
		goto e
	}
	aY = bY
	goto A
B:
	b0 = 0
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	I = k
	a0 = h
	a1 = b0
aS:
	dZ = m.G1
	if dZ == 2 {
		goto aT
	}
	a2 = b0
aU:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto aV
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	b1 = 127
	b2 = int32(uint32(d8)>>22) & b1
	a3 = b2
	b3 = base.B2i32(b2 != b1)
aW:
	if b3 != 0 {
		goto aX
	}
	b4 = 1
aY:
	a4 = 0
	d9 = m.G1
	if base.B2i32(d9 == a4)|base.B2i32(a2 == a4) != 0 {
		goto aZ
	}
	b5 = a4
a0:
	if b5 != 0 {
		goto a1
	}
	a5 = a3
a2:
	ec = m.G1
	if ec == 0 {
		goto a3
	}
	a6 = a5
a4:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(a2 == 1) != 0 {
		goto a5
	}
	b7 = I
a6:
	eh = m.G1
	if eh == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	er = m.G1
	if er == 1 {
		n = c
		o = k
		p = d
		q = f
		r = e
		s = x
		t = h
		u = aY
		v = 0
		goto a
	}
	as = ca
	goto C
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dX = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	I = dW
	a0 = dY
	a1 = dX
	goto aS
j:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = b9
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = I
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = b8
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	ca = 0
	goto i
aT:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	a2 = d5
	goto aU
aV:
	a3 = a1
	b3 = a1
	goto aW
aX:
	b4 = d6
	goto aY
aZ:
	b5 = b4
	goto a0
a1:
	m.StepsLeft = b - 1
	ea = Fn4484(m, I)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		b8 = a3
		b9 = 0
		goto j
	}
	a5 = ea
	goto a2
a3:
	m.StepsLeft = b - 1
	ed = Fn4491(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = ed
	goto a4
a5:
	m.StepsLeft = b - 1
	ef = Fn9424(m, I, a6, a0, 0, 2)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eg = m.G1
	if eg == b6 {
		b8 = a6
		b9 = b6
		goto j
	}
	b7 = ef
	goto a6
a7:
	ca = b7
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = as
	cb = base.B2i32(as == 2)
	goto E
G:
	at = cc
	goto H
I:
	if at != 0 {
		ct = at
		j = x
		goto O
	}
	ev = base.B2i32(d == 0)
	if d == 0 {
		ad = ev
		L = d
		ae = f
		af = e
		ag = x
		ah = h
		ai = l
		goto f
	}
	cd = d & 3
	if cd != 0 {
		ad = cd
		L = d
		ae = f
		af = e
		ag = x
		ah = h
		ai = l
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	cf = base.B2i32(ce&31 != 5)
	if ce&31 != 5 {
		ad = cf
		L = d
		ae = f
		af = e
		ag = x
		ah = h
		ai = l
		goto f
	}
	a8 = cf
	goto J
K:
	cg = 0
	ex = m.G1
	if ex == 2 {
		goto a8
	}
	J = d
	ba = h
	bb = cg
a9:
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	bc = cg
bb:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto bc
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	ch = 127
	ci = int32(uint32(eO)>>22) & ch
	bd = ci
	cj = base.B2i32(ci != ch)
bd:
	if cj != 0 {
		goto be
	}
	ck = 1
bf:
	be = 0
	eP = m.G1
	if base.B2i32(eP == be)|base.B2i32(bc == be) != 0 {
		goto bg
	}
	cl = be
bh:
	if cl != 0 {
		goto bi
	}
	bf = bd
bj:
	eS = m.G1
	if eS == 0 {
		goto bk
	}
	bg = bf
bl:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(bc == 1) != 0 {
		goto bm
	}
	cn = J
bn:
	eX = m.G1
	if eX == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cr = 1
	e7 = m.G1
	if e7 == cr {
		n = c
		o = a8
		p = d
		q = f
		r = e
		s = x
		t = h
		u = l
		v = cr
		goto a
	}
	au = cq
	goto L
a8:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(a9)))
	eD = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	J = eC
	ba = eE
	bb = eD
	goto a9
l:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cp
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = co
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	cq = 0
	goto k
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bc = eL
	goto bb
bc:
	bd = bb
	cj = bb
	goto bd
be:
	ck = eM
	goto bf
bg:
	cl = ck
	goto bh
bi:
	m.StepsLeft = b - 1
	eQ = Fn4484(m, J)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		co = bd
		cp = 0
		goto l
	}
	bf = eQ
	goto bj
bk:
	m.StepsLeft = b - 1
	eT = Fn4491(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = eT
	goto bl
bm:
	m.StepsLeft = b - 1
	eV = Fn9424(m, J, bg, ba, 0, 2)
	a = m.M
	b = m.StepsLeft
	cm = 1
	eW = m.G1
	if eW == cm {
		co = bg
		cp = cm
		goto l
	}
	cn = eV
	goto bn
bo:
	cq = cn
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = au
	cs = base.B2i32(au == 2)
	goto N
P:
	fa = base.B2i32(c == 0)
	if c == 0 {
		ak = fa
		al = d
		am = f
		an = e
		ao = j
		ap = h
		aq = l
		goto g
	}
	cu = c & 3
	if cu != 0 {
		ak = cu
		al = d
		am = f
		an = e
		ao = j
		ap = h
		aq = l
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	fb = base.B2i32(cv&31 != 12)
	if cv&31 != 12 {
		ak = fb
		al = d
		am = f
		an = e
		ao = j
		ap = h
		aq = l
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = cw & -2
	bi = cx
	av = cw
	aw = cx
	goto Q
R:
	ax = bi
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 17254776 {
		cy = ax
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if bj != 0 {
		ax = bj
		goto bp
	}
	bk = bj
	goto S
T:
	m.StepsLeft = b - 1
	Fn4999(m, aw, 17254776)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		n = c
		o = bk
		p = av
		q = f
		r = e
		s = j
		t = aw
		u = l
		v = 2
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cz = c + 20
	if av&1 == 0 {
		goto bq
	}
	cA = cz
br:
	cB = 0
	z = cA
	ay = cB
	bl = cB
	goto Y
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = fh
	goto br
Z:
	if l != 0 {
		w = bl
		goto ad
	}
	az = y + 76
	goto aa
ab:
	aA = 0
	fk = m.G1
	if fk == 2 {
		goto bs
	}
	O = az
	cC = aA
	cD = aA
bt:
	fs = m.G1
	if fs == 2 {
		goto bu
	}
	P = aA
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	E = cC
	cG = aA
	Q = cD
bx:
	fB = m.G1
	if fB == 0 {
		goto by
	}
bz:
	fD = m.G1
	cH = 0
	if base.B2i32(fD == cH)|base.B2i32(P == cH) != 0 {
		goto bA
	}
	bn = E
bB:
	fG = m.G1
	if fG == 0 {
		goto bC
	}
bD:
	aB = bn
bE:
	fH = m.G1
	if fH != 0 {
		goto bF
	}
	R = Q + 12
bG:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(P == 1) != 0 {
		goto bH
	}
	aC = aB
bI:
	fL = m.G1
	if fL == 0 {
		goto bJ
	}
	aD = aC
bK:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(P == 2) != 0 {
		goto bL
	}
bM:
	fP = m.G1
	if fP == 0 {
		goto bN
	}
	bo = aD
bO:
	fQ = m.G1
	if fQ == 0 {
		goto bP
	}
	bp = bo
bQ:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(P == 3) != 0 {
		goto bR
	}
bS:
	fT = m.G1
	if fT == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f3 = m.G1
	if f3 == 1 {
		n = c
		o = z
		p = ay
		q = f
		r = e
		s = j
		t = az
		u = l
		v = 3
		goto a
	}
	cL = cK
	goto ac
bs:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 12
	fo = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bm)))
	fq = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	O = fp
	cC = fq
	cD = fr
	goto bt
b:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = aG
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aE
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = Q
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	cK = 0
	goto m
bu:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	P = fy
	goto bv
bw:
	fA = m.G0
	cE = fA - 16
	m.G0 = cE
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	E = cF
	cG = base.B2i32(cF == 0)
	Q = cE
	goto bx
by:
	if cG != 0 {
		goto n
	}
	if E&3 != 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(E)))
	if fC&31 == 5 {
		aB = E
		goto bE
	}
n:
	goto bz
bA:
	m.StepsLeft = b - 1
	fE = Fn7537(m, E, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		aE = O
		aF = E
		aG = 0
		goto b
	}
	bn = fE
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	goto bD
bF:
	R = O
	goto bG
bH:
	m.StepsLeft = b - 1
	fJ = Fn9492(m, aB, R)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fK = m.G1
	if fK == cI {
		aE = R
		aF = aB
		aG = cI
		goto b
	}
	aC = fJ
	goto bI
bJ:
	if aC != 0 {
		bo = aC
		goto bO
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[34]))
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if fM != 0 {
		bp = cJ
		goto bQ
	}
	aD = cJ
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4959(m, aD, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aE = R
		aF = aD
		aG = 2
		goto b
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.G0 = Q + 16
	cK = bo
	goto m
bR:
	m.StepsLeft = b - 1
	Fn4959(m, bp, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		aE = R
		aF = bp
		aG = 3
		goto b
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if j != 0 {
		C = ay
		goto ai
	}
	aH = y + 72
	goto af
ag:
	aI = 0
	f6 = m.G1
	if f6 == 2 {
		goto bU
	}
	S = aH
	cM = aI
	cN = aI
bV:
	ge = m.G1
	if ge == 2 {
		goto bW
	}
	T = aI
bX:
	gl = m.G1
	if gl == 0 {
		goto bY
	}
	F = cM
	cQ = aI
	U = cN
bZ:
	gn = m.G1
	if gn == 0 {
		goto b0
	}
b1:
	gq = m.G1
	cR = 0
	if base.B2i32(gq == cR)|base.B2i32(T == cR) != 0 {
		goto b2
	}
	bs = F
b3:
	gt = m.G1
	if gt == 0 {
		goto b4
	}
b5:
	aJ = bs
b6:
	gu = m.G1
	if gu != 0 {
		goto b7
	}
	V = U + 12
b8:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(T == 1) != 0 {
		goto b9
	}
	aK = aJ
ca:
	gy = m.G1
	if gy == 0 {
		goto cb
	}
	aL = aK
cc:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(T == 2) != 0 {
		goto cd
	}
ce:
	gC = m.G1
	if gC == 0 {
		goto cf
	}
	bt = aL
cg:
	gD = m.G1
	if gD == 0 {
		goto ch
	}
	bu = bt
ci:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(T == 3) != 0 {
		goto cj
	}
ck:
	gG = m.G1
	if gG == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gQ = m.G1
	if gQ == 1 {
		n = c
		o = z
		p = aH
		q = f
		r = e
		s = j
		t = w
		u = l
		v = 4
		goto a
	}
	cV = cU
	goto ah
bU:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(br)))
	gc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(br)+8))
	S = gb
	cM = gc
	cN = gd
	goto bV
c:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = aO
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aM
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = U
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	cU = 0
	goto o
bW:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	T = gk
	goto bX
bY:
	gm = m.G0
	cO = gm - 16
	m.G0 = cO
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	F = cP
	cQ = base.B2i32(cP == 0)
	U = cO
	goto bZ
b0:
	if cQ != 0 {
		goto p
	}
	if F&3 != 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(F)))
	if gp&31 == 5 {
		aJ = F
		goto b6
	}
p:
	goto b1
b2:
	m.StepsLeft = b - 1
	gr = Fn7537(m, F, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		aM = S
		aN = F
		aO = 0
		goto c
	}
	bs = gr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	goto b5
b7:
	V = S
	goto b8
b9:
	m.StepsLeft = b - 1
	gw = Fn9492(m, aJ, V)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gx = m.G1
	if gx == cS {
		aM = V
		aN = aJ
		aO = cS
		goto c
	}
	aK = gw
	goto ca
cb:
	if aK != 0 {
		bt = aK
		goto cg
	}
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	gz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if gz != 0 {
		bu = cT
		goto ci
	}
	aL = cT
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4959(m, aL, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		aM = V
		aN = aL
		aO = 2
		goto c
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.G0 = U + 16
	cU = bt
	goto o
cj:
	m.StepsLeft = b - 1
	Fn4959(m, bu, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		aM = V
		aN = bu
		aO = 3
		goto c
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cW = 0
	aP = base.B2i32(e&1 == cW)
	D = base.B2i32(f != cW)
	goto ak
al:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(i == 5) != 0 {
		goto cm
	}
	cX = e
cn:
	G = cX
	goto am
cm:
	m.StepsLeft = b - 1
	gU = Fn7322(m, e)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		n = c
		o = z
		p = C
		q = aP
		r = e
		s = j
		t = w
		u = D
		v = 5
		goto a
	}
	cX = gU
	goto cn
an:
	g = aP
	goto ao
ap:
	bw = 0
	gY = m.G1
	if gY == 2 {
		goto co
	}
	cY = bw
cp:
	g5 = m.G1
	if g != 0 {
		goto cq
	}
	cZ = 1
cr:
	if cZ == 0 {
		goto cs
	}
	ha = m.G1
	c3 = 0
	if base.B2i32(ha == c3)|base.B2i32(cY == c3) != 0 {
		goto ct
	}
cu:
	hc = m.G1
	if hc == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hi = m.G1
	if hi == 1 {
		n = c
		o = z
		p = C
		q = g
		r = G
		s = j
		t = w
		u = D
		v = 6
		goto a
	}
	aR = bx
	goto aq
cw:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	bx = 0
	goto h
co:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cY = g4
	goto cp
cq:
	cZ = g5
	goto cr
cs:
	if w != 0 {
		goto cx
	}
	aQ = 0
cy:
	if C != 0 {
		goto cz
	}
	c2 = bw
cA:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = aX
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ
	bx = 1
	goto h
d:
	bx = bw
	goto h
cx:
	m.StepsLeft = b - 1
	g6 = Fn12576(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g7 = Fn266(m, w, g6)
	a = m.M
	b = m.StepsLeft
	if g7 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c0 = Fn12573(m, w)
	a = m.M
	b = m.StepsLeft
	if c0 == 0 {
		goto d
	}
	aQ = c0
	goto cy
q:
	if aQ == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12592(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto d
cz:
	m.StepsLeft = b - 1
	g8 = Fn12576(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g9 = Fn266(m, C, g8)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	c1 = Fn12573(m, C)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto q
	}
	c2 = c1
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn12441(m, 16789877, 16909553, 883, 16865564)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto cw
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if aR == 0 {
		bI = z
		bJ = aR
		bK = g
		bL = G
		bM = j
		bN = w
		bO = D
		goto aF
	}
	aS = y + 16
	goto as
at:
	m.StepsLeft = b - 1
	hl = Fn724(m, z, aS)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		n = c
		o = z
		p = aS
		q = g
		r = G
		s = j
		t = w
		u = D
		v = 7
		goto a
	}
	aT = hl
	goto au
av:
	if aT == 0 {
		dk = c
		bP = z
		dl = aT
		dm = g
		dn = G
		do = j
		dp = w
		dq = D
		goto aL
	}
	m.G0 = y + 80
	m.StepsLeft = b
	return c
aw:
	c4 = 0
	hp = m.G1
	if hp == 2 {
		goto cB
	}
	ac = K
	bz = 5
	c5 = c4
cC:
	hx = m.G1
	if hx == 2 {
		goto cD
	}
	bA = c4
cE:
	hE = m.G1
	hF = m.G1
	if hF != 0 {
		goto cF
	}
	aU = base.B2i32(ac != 10)
cG:
	if aU != 0 {
		goto cH
	}
	c6 = 1
cI:
	if c6 != 0 {
		goto cJ
	}
cK:
	hJ = m.G1
	if hJ == 0 {
		goto cL
	}
	bB = aU
cM:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bA == 1) != 0 {
		goto cN
	}
cO:
	hN = m.G1
	if hN == 0 {
		goto cP
	}
cQ:
	hX = m.G1
	if hX == 1 {
		n = c
		o = K
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = ab
		v = 8
		goto a
	}
	goto ax
cB:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(by)))
	hv = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ac = hu
	bz = hv
	c5 = hw
	goto cC
r:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = db
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = da
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	goto cQ
cD:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bA = hD
	goto cE
cF:
	aU = c5
	goto cG
cH:
	c6 = hE
	goto cI
cJ:
	hG = m.G1
	c7 = 0
	if base.B2i32(hG == c7)|base.B2i32(bA == c7) != 0 {
		goto cR
	}
cS:
	hI = m.G1
	if hI == 0 {
		goto cT
	}
	goto cK
cR:
	c8 = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, c8)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		da = aU
		db = c8
		goto r
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.StepsLeft = b - 1
	hK = Fn5003(m, ac)
	a = m.M
	b = m.StepsLeft
	bB = hK
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5002(m, ac, bB, bz)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	hM = m.G1
	if hM == c9 {
		da = bB
		db = c9
		goto r
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dc = 0
	h0 = m.G1
	if h0 == 2 {
		goto cU
	}
	aj = L
	bE = 5
	dd = dc
cV:
	h8 = m.G1
	if h8 == 2 {
		goto cW
	}
	bF = dc
cX:
	ig = m.G1
	ih = m.G1
	if ih != 0 {
		goto cY
	}
	aV = base.B2i32(aj != 10)
cZ:
	if aV != 0 {
		goto c0
	}
	de = 1
c1:
	if de != 0 {
		goto c2
	}
c3:
	il = m.G1
	if il == 0 {
		goto c4
	}
	bG = aV
c5:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bF == 1) != 0 {
		goto c6
	}
c7:
	ip = m.G1
	if ip == 0 {
		goto c8
	}
c9:
	iz = m.G1
	if iz == 1 {
		n = c
		o = ad
		p = L
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		v = 9
		goto a
	}
	goto aA
cU:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aj = h5
	bE = h6
	dd = h7
	goto cV
s:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = dj
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aj
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = di
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	goto c9
cW:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	bF = ie
	goto cX
cY:
	aV = dd
	goto cZ
c0:
	de = ig
	goto c1
c2:
	ii = m.G1
	df = 0
	if base.B2i32(ii == df)|base.B2i32(bF == df) != 0 {
		goto da
	}
db:
	ik = m.G1
	if ik == 0 {
		goto dc
	}
	goto c3
da:
	dg = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, dg)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		di = aV
		dj = dg
		goto s
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	im = Fn5003(m, aj)
	a = m.M
	b = m.StepsLeft
	bG = im
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn5002(m, aj, bG, bE)
	a = m.M
	b = m.StepsLeft
	dh = 1
	io = m.G1
	if io == dh {
		di = bG
		dj = dh
		goto s
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16826126)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		n = c
		o = ak
		p = al
		q = am
		r = an
		s = ao
		t = ap
		u = aq
		v = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	iF = *(*int32)(unsafe.Add(a, _consts[35]))
	aW = iF
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4959(m, aW, 16789589, 0)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		n = aW
		o = bI
		p = bJ
		q = bK
		r = bL
		s = bM
		t = bN
		u = bO
		v = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	iK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	iL = *(*int32)(unsafe.Add(a, _consts[35]))
	bQ = iL
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4959(m, bQ, 16819720, y)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		n = bQ
		o = bP
		p = dl
		q = dm
		r = dn
		s = do
		t = dp
		u = dq
		v = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, am, an, ao, ap, aq, w, ar, as, at, au, av, f, z, g, l int32
	var N, aw, ax, ay, az, aA, aB, aC, j, aD, aE, A, aF, S, aG, aH int32
	var h, aI, T, U, aJ, aK, b, aL, aM, n, aN, V, aO, W, aP, aQ int32
	var B, C, aR, aS, X, aT, d, aU, Y, Z, aV, aW, aX, D, aa, aY int32
	var aZ, E, a0, a1, a2, F, a3, k, ab, ac, a4, a5, a6, G, o, a7 int32
	var a8, a9, e, ba, ad, ae, bb, bc, af, O, bd, be, bf, H, bg, bh int32
	var x, I, ag, bi, P, bj, J, bk, bl, bm, K, bn, u, v, Q, bo int32
	var bp, L, bq, br, bs, i, bt, ah, bu, bv, p, q, r, s, t, bw int32
	var bx, by, bz, bA, bB, y, bC, bD, bE int32
	var ai, bF, bG, aj, bH, bI, bJ, bK, ak, bL, bM, bN, bO, al, bP, bQ int64
	R = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	f = l0
	z = l1
	g = l2
	l = l3
	N = R
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	j = R
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	A = z
h:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(j == S) != 0 {
		goto i
	}
	h = A
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	b = h
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	n = N
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = l
	C = n
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = B
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	D = d
	aa = C
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	E = aa
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	k = F
	ab = D
	ac = E
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	G = ab
	o = ac
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = G
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	O = o
F:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	H = k
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	x = H
	I = e
	ag = O
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	J = ag
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	K = x
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	u = K
	v = I
	Q = J
b:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	L = Q
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = L
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = ar
	z = av
	g = as
	l = at
	N = au
	goto d
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = t
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = c
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aC
	goto f
g:
	if z != 0 {
		b = z
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+204))
	A = aE
	goto h
i:
	m.StepsLeft = c - 1
	aG = Fn7281(m, A, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = f
		q = A
		r = l
		s = N
		t = 0
		goto a
	}
	h = aG
	goto j
k:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(h+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 11008
	bF = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bG
	T = *(*int32)(unsafe.Add(a, uint32(f)+208))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = T + U
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ&32767 | aK<<15
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = U
	m.StepsLeft = c
	return h
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(uint32(aM)>>8)&127 - 43
	goto n
o:
	switch n {
	case 0:
	default:
		u = f
		v = l
		Q = n
		goto b
	case 33:
		x = f
		I = l
		ag = n
		goto J
	case 34:
		k = f
		ab = l
		ac = n
		goto z
	case 36:
		D = l
		aa = n
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		goto U
	}
	W = b
V:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+204))
	B = aQ
	C = W
	goto p
U:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+28))
	W = aO
	goto V
q:
	m.StepsLeft = c - 1
	aS = Fn7281(m, B, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		p = f
		q = b
		r = B
		s = C
		t = X
		goto a
	}
	d = aS
	goto r
s:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	bH = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	Y = *(*int32)(unsafe.Add(a, uint32(f)+208))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&32767 | aV<<15
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = d
	bJ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bJ
	m.StepsLeft = c
	return b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = aZ
	goto v
w:
	m.StepsLeft = c - 1
	a1 = Fn1130(m, f, E, g, D)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		p = f
		q = b
		r = D
		s = E
		t = 2
		goto a
	}
	F = a1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(F)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bK
	m.StepsLeft = c
	return b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	G = a6
	o = a5
	goto B
C:
	m.StepsLeft = c - 1
	a8 = Fn7281(m, G, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		p = k
		q = b
		r = G
		s = o
		t = 3
		goto a
	}
	e = a8
	goto D
E:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ak
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	bL = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bM
	ad = *(*int32)(unsafe.Add(a, uint32(k)+208))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = bb&32767 | bc<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	O = af
	goto F
G:
	m.StepsLeft = c - 1
	be = Fn1113(m, k, e, g)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = k
		q = b
		r = e
		s = O
		t = 4
		goto a
	}
	H = be
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	bN = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bN
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj&32512 != 11008 {
		u = x
		v = I
		Q = P
		goto b
	}
	J = P
	goto L
M:
	m.StepsLeft = c - 1
	bl = Fn1113(m, x, J, g)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = x
		q = b
		r = I
		s = J
		t = 5
		goto a
	}
	K = bl
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	bO = *(*int64)(unsafe.Add(a, uint32(K)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bO
	m.StepsLeft = c
	return b
P:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+204))
	L = bp
	goto Q
R:
	m.StepsLeft = c - 1
	br = Fn7281(m, L, 77, 32, 4)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		p = u
		q = b
		r = v
		s = L
		t = 6
		goto a
	}
	i = br
	goto S
T:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = al
	*(*int64)(unsafe.Add(a, uint32(i+12))) = al
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	bP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
	ah = *(*int32)(unsafe.Add(a, uint32(u)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = ah + 1
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu&32767 | bv<<15
	m.StepsLeft = c
	return i
}
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cN, cO, cP, cQ, cR, G, cS, cT, cU, cV, cW, cX, d, e, bA int32
	var aP, aQ, aR, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, aS, c, c7 int32
	var bB, bC, c8, c9, da, db, dc, bD, dd, de, g, bE, df, dg, dh, di int32
	var dj, dk, dl, H, dm, W, dn, aT, X, do, bF, aU, dp, bG, dq, dr int32
	var ds, bH, dt, x, du, dv, dw, bI, dx, Y, dy, dz, dA, aV, dB, dC int32
	var at, dD, dE, dF, aW, aX, dG, dH, aY, dI, dJ, dK, Z, aa, ab, dL int32
	var dM, dN, dO, dP, dQ, bJ, dR, dS, dT, bK, dU, t, dV, bL, v, au int32
	var dW, aZ, dX, bM, i, dY, bN, dZ, d0, d1, u, d2, bO, d3, d4, d5 int32
	var d6, d7, a0, d8, d9, ea, r, ac, ad, eb, ec, ed, ee, ef, eg, eh int32
	var I, ei, a1, ej, ek, bP, bQ, bR, a2, el, bS, em, en, eo, bT, ep int32
	var J, eq, er, av, es, et, bU, bV, eu, K, ev, ew, ex, bW, ey, ez int32
	var aw, eA, eB, eC, ax, eD, eE, a3, eF, eG, eH, ae, af, eI, eJ, eK int32
	var eL, eM, eN, a4, eO, eP, eQ, eR, eS, eT, a5, eU, eV, bX, bY, eW int32
	var ay, eX, bZ, eY, eZ, L, b0, e0, N, e1, e2, e3, e4, b1, a6, e5 int32
	var az, e6, a7, e7, e8, e9, fa, fb, aA, fc, fd, fe, ff, aB, a8, b2 int32
	var b3, fg, fh, fi, fj, fk, fl, fm, b4, fn, fo, fp, a9, ba, fq, b5 int32
	var fr, fs, b6, ft, fu, fv, fw, fx, fy, fz, aC, fA, fB, fC, b7, fD int32
	var aD, fE, aE, ag, fF, aF, fG, bb, fH, fI, fJ, fK, fL, b8, fM, fN int32
	var aG, b9, fO, fP, fQ, fR, fS, fT, fU, ca, fV, cb, y, cc, fW, fX int32
	var fY, cd, fZ, f0, bc, f1, ce, f2, f3, f4, f5, f6, f7, f8, cf, f9 int32
	var ga, gb, cg, gc, ch, bd, aH, gd, ci, ge, gf, gg, gh, gi, cj, gj int32
	var gk, h, ck, gl, gm, gn, gp, gq, gr, gs, O, gt, ah, gu, be, ai int32
	var gv, cl, bf, gw, cm, gx, gy, gz, cn, gA, z, gB, gC, gD, co, gE int32
	var aj, gF, gG, gH, bg, gI, gJ, aI, gK, gL, gM, bh, bi, gN, gO, bj int32
	var gP, gQ, gR, ak, al, am, gS, gT, gU, gV, gW, gX, cp, gY, gZ, g0 int32
	var cq, g1, j, g2, A, bk, cr, cs, P, Q, an, g3, g4, g5, g6, g7 int32
	var ct, g8, g9, ha, hb, hc, bl, hd, he, hf, s, ao, ap, hg, hh, hi int32
	var hj, hk, hl, hm, R, hn, bm, ho, hp, cu, cv, cw, bn, hq, cx, hr int32
	var hs, ht, cy, hu, S, hv, hw, aJ, hx, hy, cz, cA, hz, T, hA, hB int32
	var hC, cB, hD, hE, aK, hF, hG, hH, aL, hI, hJ, bo, hK, hL, hM, aq int32
	var ar, hN, hO, hP, hQ, hR, hS, bp, hT, hU, hV, hW, hX, as, w, bq int32
	var hY, cC, cD, cE, hZ, br, bs, bt, bu, aM, aN, h0, h1, h2, cF, h3 int32
	var cG, B, C, D, E, F, h4, cH, bv, bw, bx, by, h5, h6, aO, h7 int32
	var h8, h9, cI, cJ, cK, cL, cM, ia, ib, bz, ic, id, ie, k, l, n int32
	var o, p, q, ig, ih, ii, ij, ik, il, U, im, in, io int32
	var ip, iq int64
	V = 0
	cN = m.G1
	if cN == 2 {
		goto z
	}
	d = l0
	e = l1
	bA = V
	aP = V
	aQ = V
	aR = V
A:
	cY = m.G1
	if cY == 2 {
		goto B
	}
	f = V
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	c = bA
E:
	c7 = m.G1
	bB = 0
	if base.B2i32(c7 == bB)|base.B2i32(f == bB) != 0 {
		goto F
	}
	t = aP
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	v = aQ
	au = aR
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	i = au
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	u = v
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	eS = m.G1
	if eS == 0 {
		goto R
	}
	a5 = t
S:
	eU = m.G1
	if eU == 0 {
		goto T
	}
	ay = a5
U:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	L = e
W:
	b0 = 1
	e0 = m.G1
	if e0 != 0 {
		goto X
	}
	N = base.B2i32(L&b0 == 0)
Y:
	e1 = m.G1
	if N|e1 == 0 {
		a6 = L >> (uint(b0) % 32)
		goto Z
	}
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	b1 = L
ab:
	a6 = b1
Z:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	az = a6
ad:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	aD = az
af:
	fE = m.G1
	if fE == 0 {
		goto ag
	}
	aE = aD
	ag = N
g:
	fF = m.G1
	if fF != 0 {
		goto ah
	}
	aF = c + 44
ai:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	ch = aF
ak:
	bd = ch
	aH = ag
al:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	j = u
an:
	g2 = m.G1
	if g2 == 0 {
		goto ao
	}
	P = bd
	Q = aH
	an = i
ap:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	g5 = m.G1
	if g5 == 0 {
		goto as
	}
at:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	bt = d
	bu = P
	aM = Q
	aN = an
ax:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	h2 = m.G1
	if h2 == 0 {
		goto aA
	}
	cG = bt
aB:
	B = cG
	C = bu
	D = aM
	E = j
	F = aN
b:
	h4 = m.G1
	if h4 == 0 {
		goto aC
	}
	cH = B
	bv = C
	bw = D
	bx = E
	by = F
aD:
	h5 = m.G1
	if h5 == 0 {
		goto aE
	}
	aO = cH
aF:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
aH:
	h9 = m.G1
	if h9 == 0 {
		goto aI
	}
	cI = aO
	cJ = bv
	cK = bw
	cL = bx
	cM = by
aJ:
	ia = m.G1
	if ia == 0 {
		goto aK
	}
	bz = cI
aL:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	ie = m.G1
	if ie == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = cS
	e = cX
	bA = cT
	aP = cU
	aQ = cV
	aR = cW
	goto A
a:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = q
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = p
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 24
	m.StepsLeft = b
	return 0
B:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto C
D:
	c6 = m.G0
	aS = c6 + -64
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+44)) = e
	c = aS
	goto E
F:
	bC = 0
	c8 = m.G1
	if c8 == 2 {
		goto aP
	}
	g = d
	bE = bC
aQ:
	df = m.G1
	if df == 2 {
		goto aR
	}
	H = bC
aS:
	dm = m.G1
	if dm != 0 {
		goto aT
	}
	W = base.B2i32(g == 0)
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
	X = W
aW:
	do = m.G1
	if X != 0 {
		goto aX
	}
	bF = 1
aY:
	aU = 0
	dp = m.G1
	if base.B2i32(dp == aU)|base.B2i32(H == aU) != 0 {
		goto aZ
	}
	bG = aU
a0:
	if bG != 0 {
		goto a1
	}
a2:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(H == 1) != 0 {
		goto a3
	}
	x = X
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	Y = x
h:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(H == 2) != 0 {
		goto a6
	}
a7:
	dA = m.G1
	if dA == 0 {
		goto a8
	}
	aV = Y
a9:
	dB = m.G1
	if dB == 0 {
		goto ba
	}
	at = g
bb:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(H == 3) != 0 {
		goto bc
	}
bd:
	dF = m.G1
	if dF == 0 {
		goto be
	}
	aW = at
	aX = aV
n:
	dG = m.G1
	if dG == 0 {
		goto bf
	}
	aY = aW
bg:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(H == 4) != 0 {
		goto bh
	}
bi:
	dK = m.G1
	if dK == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = m.G1
	if dU == 1 {
		k = d
		l = e
		n = aP
		o = aQ
		p = aR
		q = 0
		goto a
	}
	t = bK
	goto G
aP:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	de = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	g = dd
	bE = de
	goto aQ
c:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ab
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Z
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aa
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bK = 0
	goto o
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	H = dl
	goto aS
aT:
	W = bE
	goto aU
aV:
	if W != 0 {
		Y = W
		goto h
	}
	if g&3 != 0 {
		Y = W
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT&2048 != 0 {
		Y = aT
		goto h
	}
	X = base.B2i32(aT&16415 != 16389)
	goto aW
aX:
	bF = do
	goto aY
aZ:
	bG = bF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn9432(m, g)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		Z = g
		aa = X
		ab = 0
		goto c
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	ds = Fn5004(m, g, 17353756)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dt = m.G1
	if dt == bH {
		Z = g
		aa = X
		ab = bH
		goto c
	}
	x = ds
	goto a4
a5:
	if x == 0 {
		aV = x
		goto a9
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dv&1 == 0 {
		aW = g
		aX = x
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+16)))
	dx = base.B2i32(bI&1 == 0)
	if bI&1 == 0 {
		aW = dx
		aX = x
		goto n
	}
	bK = x
	goto o
a6:
	m.StepsLeft = b - 1
	Fn5100(m, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		Z = g
		aa = Y
		ab = 2
		goto c
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dC = *(*int32)(unsafe.Add(a, _consts[32]))
	at = dC
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4959(m, at, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		Z = at
		aa = aV
		ab = 3
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dH = *(*int32)(unsafe.Add(a, _consts[32]))
	aY = dH
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4959(m, aY, 16862960, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		Z = aY
		aa = aX
		ab = 4
		goto c
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	v = bL
	au = base.B2i32(bL == 2)
	goto I
J:
	if au != 0 {
		B = d
		C = e
		D = t
		E = v
		F = au
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aZ&2048 != 0 {
		cH = d
		bv = e
		bw = t
		bx = v
		by = aZ
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	dX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dX
	bM = int32(uint32(aZ)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bM)
	i = bM
	goto K
L:
	m.StepsLeft = b - 1
	Fn9432(m, v)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dZ = m.G1
	if dZ == bN {
		k = d
		l = e
		n = t
		o = v
		p = i
		q = bN
		goto a
	}
	goto M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	ip = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ip
	u = c + 32
	goto O
P:
	bO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	r = d
	ac = t
	ad = u
bl:
	eb = m.G1
	if eb == 2 {
		goto bm
	}
	I = bO
bn:
	ei = m.G1
	if ei != 0 {
		goto bo
	}
	a1 = base.B2i32(r == 0)
bp:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bq
	}
	if a1 != 0 {
		K = r
		goto i
	}
	if r&3 != 0 {
		K = r
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if bP&2048 != 0 {
		K = r
		goto i
	}
	bQ = base.B2i32(bP&16415 != 16389)
br:
	if bQ != 0 {
		goto bs
	}
	bR = 1
bt:
	a2 = 0
	el = m.G1
	if base.B2i32(el == a2)|base.B2i32(I == a2) != 0 {
		goto bu
	}
	bS = a2
bv:
	if bS != 0 {
		goto bw
	}
bx:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(I == 1) != 0 {
		goto by
	}
	J = r
bz:
	eq = m.G1
	if eq == 0 {
		goto bA
	}
	K = J
i:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(I == 2) != 0 {
		goto bB
	}
bC:
	ex = m.G1
	if ex == 0 {
		goto bD
	}
	bW = K
bE:
	ey = m.G1
	if ey == 0 {
		goto bF
	}
	aw = bW
bG:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(I == 3) != 0 {
		goto bH
	}
bI:
	eC = m.G1
	if eC == 0 {
		goto bJ
	}
	ax = aw
j:
	eD = m.G1
	if eD == 0 {
		goto bK
	}
	a3 = ax
bL:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(I == 4) != 0 {
		goto bM
	}
bN:
	eH = m.G1
	if eH == 0 {
		goto bO
	}
p:
	eR = m.G1
	if eR == 1 {
		k = d
		l = e
		n = t
		o = u
		p = i
		q = 2
		goto a
	}
	goto Q
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	r = d8
	ac = d9
	ad = ea
	goto bl
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = af
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ae
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = ad
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto p
bm:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	I = eh
	goto bn
bo:
	a1 = bO
	goto bp
bq:
	bQ = a1
	goto br
bs:
	bR = ej
	goto bt
bu:
	bS = bR
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn9432(m, r)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		ae = r
		af = 0
		goto d
	}
	goto bx
by:
	m.StepsLeft = b - 1
	eo = Fn5004(m, r, 17353756)
	a = m.M
	b = m.StepsLeft
	bT = 1
	ep = m.G1
	if ep == bT {
		ae = r
		af = bT
		goto d
	}
	J = eo
	goto bz
bA:
	if J == 0 {
		bW = J
		goto bE
	}
	er = base.B2i32(J != ac)
	if J != ac {
		ax = er
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av == 2 {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if es != av {
		ax = av
		goto j
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if et != 1 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eu = base.B2i32(bU != bV)
	if bU != bV {
		ax = eu
		goto j
	}
q:
	goto p
bB:
	m.StepsLeft = b - 1
	Fn5100(m, K)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		ae = K
		af = 2
		goto d
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ez = *(*int32)(unsafe.Add(a, _consts[32]))
	aw = ez
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ae = aw
		af = 3
		goto d
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eE = *(*int32)(unsafe.Add(a, _consts[32]))
	a3 = eE
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4959(m, a3, 16902437, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ae = a3
		af = 4
		goto d
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if eT == 2 {
		B = d
		C = e
		D = t
		E = u
		F = i
		goto b
	}
	if e == 2 {
		B = d
		C = e
		D = t
		E = u
		F = i
		goto b
	}
	a5 = e & 1
	goto S
T:
	if a5 == 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 511
	ay = c + 16
	goto U
bP:
	eV = base.B2i32(e == 0)
	if e == 0 {
		aE = e
		ag = eV
		goto g
	}
	bX = e & 2
	if bX != 0 {
		aE = e
		ag = bX
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	eW = base.B2i32(bY&31 != 10)
	if bY&31 != 10 {
		aE = e
		ag = eW
		goto g
	}
	goto bQ
V:
	bZ = 1
	m.StepsLeft = b - 1
	eY = Fn10737(m, e, 38, bZ, ay)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bZ {
		k = d
		l = e
		n = ay
		o = u
		p = i
		q = 3
		goto a
	}
	L = eY
	goto W
X:
	N = ay
	goto Y
aa:
	m.StepsLeft = b - 1
	e3 = Fn7322(m, L)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = d
		l = L
		n = N
		o = u
		p = i
		q = 4
		goto a
	}
	b1 = e3
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a6)
	az = c + 48
	goto ad
ae:
	a7 = 0
	e7 = m.G1
	if e7 == 2 {
		goto bR
	}
	aB = az
	a8 = 1
	b2 = a7
	b3 = a7
bS:
	fg = m.G1
	if fg == 2 {
		goto bT
	}
	b4 = a7
bU:
	fn = m.G1
	if fn == 0 {
		goto bV
	}
	a9 = b2
	ba = b3
bW:
	fq = m.G1
	b5 = 0
	if base.B2i32(fq == b5)|base.B2i32(b4 == b5) != 0 {
		goto bX
	}
	b6 = aB
bY:
	ft = m.G1
	if ft == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		k = d
		l = az
		n = N
		o = u
		p = i
		q = 5
		goto a
	}
	aD = b7
	goto af
bR:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aA)))
	fd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = fc
	a8 = fd
	b2 = ff
	b3 = fe
	goto bS
b0:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a9
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	b7 = 0
	goto r
bT:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	b4 = fm
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	fp = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	a9 = fo
	ba = fp
	goto bW
bX:
	m.StepsLeft = b - 1
	fr = Fn9388(m, a9, aB, a8, ba)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto b0
	}
	b6 = fr
	goto bY
bZ:
	b7 = b6
	goto r
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aD
	bd = aD
	aH = N
	goto al
ah:
	aF = aE
	goto ai
aj:
	bb = 0
	fH = m.G1
	if fH == 2 {
		goto b1
	}
	aG = aF
	b9 = bb
b2:
	fO = m.G1
	if fO == 2 {
		goto b3
	}
	ca = bb
b4:
	fV = m.G1
	if fV == 0 {
		goto b5
	}
	y = b9
	cc = bb
b6:
	fW = m.G1
	if fW == 0 {
		goto b7
	}
b8:
	fY = m.G1
	cd = 0
	if base.B2i32(fY == cd)|base.B2i32(ca == cd) != 0 {
		goto b9
	}
	bc = y
ca:
	f1 = m.G1
	if f1 == 0 {
		goto cb
	}
cc:
	ce = bc
cd:
	f2 = m.G1
	if f2 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gc = m.G1
	if gc == 1 {
		k = d
		l = aF
		n = ag
		o = u
		p = i
		q = 6
		goto a
	}
	ch = cg
	goto ak
b1:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(b8)))
	fN = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aG = fM
	b9 = fN
	goto b2
cf:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = y
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	cg = 0
	goto s
b3:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto b4
b5:
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = cb
	cc = base.B2i32(cb == 0)
	goto b6
b7:
	if cc != 0 {
		goto t
	}
	if y&3 != 0 {
		goto t
	}
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	if fX&31 == 5 {
		ce = y
		goto cd
	}
t:
	goto b8
b9:
	m.StepsLeft = b - 1
	fZ = Fn7537(m, y, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto cf
	}
	bc = fZ
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bc
	goto cc
ce:
	cg = ce
	goto s
am:
	ci = 0
	ge = m.G1
	if ge == 2 {
		goto cg
	}
	h = d
	ck = ci
ch:
	gl = m.G1
	if gl == 2 {
		goto ci
	}
	O = ci
cj:
	gt = m.G1
	if gt != 0 {
		goto ck
	}
	ah = base.B2i32(h == 0)
cl:
	gu = m.G1
	if gu == 0 {
		goto cm
	}
	ai = ah
cn:
	gv = m.G1
	if ai != 0 {
		goto co
	}
	cl = 1
cp:
	bf = 0
	gw = m.G1
	if base.B2i32(gw == bf)|base.B2i32(O == bf) != 0 {
		goto cq
	}
	cm = bf
cr:
	if cm != 0 {
		goto cs
	}
ct:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(O == 1) != 0 {
		goto cu
	}
	z = ai
cv:
	gB = m.G1
	if gB == 0 {
		goto cw
	}
	aj = z
k:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(O == 2) != 0 {
		goto cx
	}
cy:
	gH = m.G1
	if gH == 0 {
		goto cz
	}
	bg = aj
cA:
	gI = m.G1
	if gI == 0 {
		goto cB
	}
	aI = h
cC:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(O == 3) != 0 {
		goto cD
	}
cE:
	gM = m.G1
	if gM == 0 {
		goto cF
	}
	bh = aI
	bi = bg
u:
	gN = m.G1
	if gN == 0 {
		goto cG
	}
	bj = bh
cH:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(O == 4) != 0 {
		goto cI
	}
cJ:
	gR = m.G1
	if gR == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g1 = m.G1
	if g1 == 1 {
		k = d
		l = bd
		n = aH
		o = u
		p = i
		q = 7
		goto a
	}
	j = cq
	goto an
cg:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cj)))
	gk = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	h = gj
	ck = gk
	goto ch
e:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = am
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ak
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = al
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 8
	cq = 0
	goto v
ci:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	O = gs
	goto cj
ck:
	ah = ck
	goto cl
cm:
	if ah != 0 {
		aj = ah
		goto k
	}
	if h&3 != 0 {
		aj = ah
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be&2048 != 0 {
		aj = be
		goto k
	}
	ai = base.B2i32(be&16415 != 16389)
	goto cn
co:
	cl = gv
	goto cp
cq:
	cm = cl
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn9432(m, h)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		ak = h
		al = ai
		am = 0
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	gz = Fn5004(m, h, 17353756)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gA = m.G1
	if gA == cn {
		ak = h
		al = ai
		am = cn
		goto e
	}
	z = gz
	goto cv
cw:
	if z == 0 {
		bg = z
		goto cA
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gC&1 == 0 {
		bh = h
		bi = z
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+16)))
	gE = base.B2i32(co&1 == 0)
	if co&1 == 0 {
		bh = gE
		bi = z
		goto u
	}
	cq = z
	goto v
cx:
	m.StepsLeft = b - 1
	Fn5100(m, h)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		ak = h
		al = aj
		am = 2
		goto e
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	gJ = *(*int32)(unsafe.Add(a, _consts[32]))
	aI = gJ
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4959(m, aI, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		ak = aI
		al = bg
		am = 3
		goto e
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	gO = *(*int32)(unsafe.Add(a, _consts[32]))
	bj = gO
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4959(m, bj, 16862960, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		ak = bj
		al = bi
		am = 4
		goto e
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 2 {
		B = d
		C = A
		D = aH
		E = j
		F = i
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk&2048 != 0 {
		cI = d
		cJ = A
		cK = bk
		cL = j
		cM = i
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	cr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cs = int32(uint32(bk)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(cs)
	P = A
	Q = cs
	an = cr
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn9432(m, P)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = d
		l = P
		n = Q
		o = j
		p = an
		q = 8
		goto a
	}
	goto ar
as:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g6
	iq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = iq
	goto at
au:
	ct = 0
	g8 = m.G1
	if g8 == 2 {
		goto cL
	}
	s = d
	ao = j
	ap = c
cM:
	hg = m.G1
	if hg == 2 {
		goto cN
	}
	R = ct
cO:
	hn = m.G1
	if hn != 0 {
		goto cP
	}
	bm = base.B2i32(s == 0)
cQ:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto cR
	}
	if bm != 0 {
		T = s
		goto l
	}
	if s&3 != 0 {
		T = s
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if cu&2048 != 0 {
		T = s
		goto l
	}
	cv = base.B2i32(cu&16415 != 16389)
cS:
	if cv != 0 {
		goto cT
	}
	cw = 1
cU:
	bn = 0
	hq = m.G1
	if base.B2i32(hq == bn)|base.B2i32(R == bn) != 0 {
		goto cV
	}
	cx = bn
cW:
	if cx != 0 {
		goto cX
	}
cY:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(R == 1) != 0 {
		goto cZ
	}
	S = s
c0:
	hv = m.G1
	if hv == 0 {
		goto c1
	}
	T = S
l:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(R == 2) != 0 {
		goto c2
	}
c3:
	hC = m.G1
	if hC == 0 {
		goto c4
	}
	cB = T
c5:
	hD = m.G1
	if hD == 0 {
		goto c6
	}
	aK = cB
c7:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(R == 3) != 0 {
		goto c8
	}
c9:
	hH = m.G1
	if hH == 0 {
		goto da
	}
	aL = aK
m:
	hI = m.G1
	if hI == 0 {
		goto db
	}
	bo = aL
dc:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(R == 4) != 0 {
		goto dd
	}
de:
	hM = m.G1
	if hM == 0 {
		goto df
	}
w:
	hW = m.G1
	if hW == 1 {
		k = d
		l = P
		n = Q
		o = j
		p = an
		q = 9
		goto a
	}
	goto av
cL:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 12
	hc = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bl)))
	he = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	s = hd
	ao = he
	ap = hf
	goto cM
f:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ar
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aq
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ap
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	goto w
cN:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	R = hm
	goto cO
cP:
	bm = ct
	goto cQ
cR:
	cv = bm
	goto cS
cT:
	cw = ho
	goto cU
cV:
	cx = cw
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn9432(m, s)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		aq = s
		ar = 0
		goto f
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	ht = Fn5004(m, s, 17353756)
	a = m.M
	b = m.StepsLeft
	cy = 1
	hu = m.G1
	if hu == cy {
		aq = s
		ar = cy
		goto f
	}
	S = ht
	goto c0
c1:
	if S == 0 {
		cB = S
		goto c5
	}
	hw = base.B2i32(S != ao)
	if S != ao {
		aL = hw
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aJ == 2 {
		goto x
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if hx != aJ {
		aL = aJ
		goto m
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hy != 1 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hz = base.B2i32(cz != cA)
	if cz != cA {
		aL = hz
		goto m
	}
x:
	goto w
c2:
	m.StepsLeft = b - 1
	Fn5100(m, T)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aq = T
		ar = 2
		goto f
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	hE = *(*int32)(unsafe.Add(a, _consts[32]))
	aK = hE
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn4959(m, aK, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aq = aK
		ar = 3
		goto f
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	hJ = *(*int32)(unsafe.Add(a, _consts[32]))
	bo = hJ
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn4959(m, bo, 16902437, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		aq = bo
		ar = 4
		goto f
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if as == 2 {
		B = as
		C = P
		D = Q
		E = j
		F = an
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bq <= 0 {
		B = as
		C = w
		D = Q
		E = j
		F = bq
		goto b
	}
	hY = base.B2i32(as == w)
	if as == w {
		br = hY
		bs = 0
		goto y
	}
	cC = w + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	cE = base.B2i32(cD&32 == 0)
	if cD&32 == 0 {
		br = cE
		bs = cC
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	br = cE
	bs = hZ
y:
	bt = br
	bu = w
	aM = bs
	aN = bq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1462(m, j, aM, aN)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		k = bt
		l = bu
		n = aM
		o = j
		p = aN
		q = 10
		goto a
	}
	goto az
aA:
	cF = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	h3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = h3
	goto aB
aC:
	m.G0 = c - -64
	m.StepsLeft = b
	return 2
aE:
	h6 = *(*int32)(unsafe.Add(a, _consts[32]))
	aO = h6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4959(m, aO, 16860941, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = aO
		l = bv
		n = bw
		o = bx
		p = by
		q = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	ib = *(*int32)(unsafe.Add(a, _consts[32]))
	bz = ib
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4959(m, bz, 16860941, 0)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		k = bz
		l = cJ
		n = cK
		o = cL
		p = cM
		q = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1678(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a4, E, a5, w, x, a6, F, G, a7, a8, o, a9, ba, j, H int32
	var bb, I, c, J, K, L, p, N, O, P, Q, R, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var bc, al, am, an, ao, q, ap, aq, ar, as, at, au, h, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, r, aM int32
	var d, s, aN, e, bd, y, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var aO, k, z, aP, bo, aQ, aR, aS, bp, aT, aU, aV, aW, A, l, bq int32
	var br, t, bs, bt, B, aX, bu, C, bv, bw, D, i, bx, by, n, aY int32
	var aZ, u, bz, a0, a1, a2, v, bA, bB, a3 int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	E = a4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = a5 - (E + w)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(f-262+a6) <= uint32(w) {
		goto f
	}
	r = x
	aM = w
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(s) < uint32(r) {
		goto h
	}
	e = r
i:
	if r != 0 {
		goto j
	}
	aO = aN
k:
	k = e + aO
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if uint32(z+k) < 3 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aQ = bo - z
	aR = aP + aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aS
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aR+1))))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aV = int32(int64(bp)^int64(aS<<(uint(aT)%32))) & aU
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aV
	aW = aV
	A = z
	l = aQ
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = 1
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l+(aP+2)))))
	B = int32(int64(bt)^int64(aW<<(uint(aT)%32))) & aU
	aX = bs + B<<(uint(t)%32)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(bq+br&l<<(uint(t)%32)))) = uint16(bu)
	C = A - t
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = B
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(l)
	if 2 < uint32(C+k) {
		aW = B
		A = C
		l = l + t
		goto l
	}
b:
	if 261 < uint32(k) {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw != 0 {
		E = k
		goto e
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if uint32(D) <= uint32(i) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = bx + by
	if uint32(i) < uint32(n) {
		goto m
	}
	a0 = n + 258
	if uint32(a0) <= uint32(i) {
		goto c
	}
	a1 = a0 - i
	a2 = D - i
	if uint32(a1) < uint32(a2) {
		goto n
	}
	v = a2
o:
	if v != 0 {
		goto p
	}
q:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	a3 = bB + v
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = a3
c:
	m.StepsLeft = b
	return
f:
	F = f - x
	if F != 0 {
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = a7 - f
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = a8 - f
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = o
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a9 - f
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if uint32(o) < uint32(ba) {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = bb + j<<(uint(H)%32)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = j & 3
	if J != 0 {
		goto w
	}
	R = I
	S = j
x:
	if 3 <= uint32(j-H) {
		goto y
	}
z:
	ak = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = bc + c<<(uint(ak)%32)
	am = c & 3
	if am == 0 {
		goto A
	}
	an = am
	ao = al
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ao - 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	aq = ap - c
	if uint32(aq) <= uint32(ap) {
		goto C
	}
	ar = 0
D:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ar)
	as = an - 1
	if as != 0 {
		an = as
		ao = q
		goto B
	}
	at = q
	au = c & -4
E:
	if 3 <= uint32(c-ak) {
		goto F
	}
G:
	r = x + f
	aM = o
	goto g
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, G, G+f, F)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = o
	goto v
w:
	K = J
	L = I
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = L - 2
	N = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	O = N - c
	if uint32(O) <= uint32(N) {
		goto I
	}
	P = 0
J:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(P)
	Q = K - 1
	if Q != 0 {
		K = Q
		L = p
		goto H
	}
	R = p
	S = j & -4
	goto x
I:
	P = O
	goto J
y:
	g = R - 8
	T = S
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	V = U - c
	if uint32(V) <= uint32(U) {
		goto L
	}
	W = 0
M:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(W)
	X = g + 6
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	Z = Y - c
	if uint32(Z) <= uint32(Y) {
		goto N
	}
	aa = 0
O:
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aa)
	ab = g + 4
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ad = ac - c
	if uint32(ad) <= uint32(ac) {
		goto P
	}
	ae = 0
Q:
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(ae)
	af = g + 2
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ah = ag - c
	if uint32(ah) <= uint32(ag) {
		goto R
	}
	ai = 0
S:
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ai)
	aj = T - 4
	if aj != 0 {
		g = g - 8
		T = aj
		goto K
	}
	goto z
L:
	W = V
	goto M
N:
	aa = Z
	goto O
P:
	ae = ad
	goto Q
R:
	ai = ah
	goto S
A:
	at = al
	au = c
	goto E
C:
	ar = aq
	goto D
F:
	h = at - 8
	av = au
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ax = aw - c
	if uint32(ax) <= uint32(aw) {
		goto U
	}
	ay = 0
V:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ay)
	az = h + 6
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aB = aA - c
	if uint32(aB) <= uint32(aA) {
		goto W
	}
	aC = 0
X:
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(aC)
	aD = h + 4
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	aF = aE - c
	if uint32(aF) <= uint32(aE) {
		goto Y
	}
	aG = 0
Z:
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(aG)
	aH = h + 2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	aJ = aI - c
	if uint32(aJ) <= uint32(aI) {
		goto aa
	}
	aK = 0
ab:
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(aK)
	aL = av - 4
	if aL != 0 {
		h = h - 8
		av = aL
		goto T
	}
	goto G
U:
	ay = ax
	goto V
W:
	aC = aB
	goto X
Y:
	aG = aF
	goto Z
aa:
	aK = aJ
	goto ab
h:
	e = s
	goto i
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = bd + aM + aN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s - e
	if e != 0 {
		goto ac
	}
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	switch bg - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
d:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + e
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bm + e
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aO = bn
	goto k
ac:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, y, be, e)
	goto ad
af:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	bk = Fn1669(m, bj, y, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bk
	goto d
ae:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	bi = Fn1665(m, bh, y, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	goto d
m:
	aY = 258
	aZ = D - n
	if uint32(aY) <= uint32(aZ) {
		goto ag
	}
	u = aZ
ah:
	if u != 0 {
		goto ai
	}
aj:
	a3 = n + u
	goto r
ag:
	u = aY
	goto ah
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, bz+n, int32(0), u)
	goto aj
n:
	v = a1
	goto o
p:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, bA+i, int32(0), v)
	goto q
}
func Fn1883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bk, bl, bm, bn, bo, l, bp, bq, br, bs, bt, bu, bv, e, h int32
	var au, av, A, aw, H, bw, bx, by, bz, bA, bB, bC, i, bD, bE, ax int32
	var ay, B, I, C, bF, bG, J, bH, az, aA, bI, bJ, aB, bK, aC, aD int32
	var bL, ab, K, L, bM, bN, bO, N, O, bP, ac, bQ, bR, aE, bS, j int32
	var ad, aF, bT, aG, bU, ae, x, bV, af, aH, bW, ag, P, ah, Q, bX int32
	var aI, bY, bZ, c, y, aJ, aK, R, z, b0, aL, ai, aj, b1, S, aM int32
	var aN, T, ak, b2, aO, b3, b4, b5, b6, b7, aP, b8, b9, D, aQ, ca int32
	var cb, cc, cd, ce, cf, cg, aR, ch, ci, al, cj, aS, ck, cl, aT, cm int32
	var cn, co, cp, cq, cr, cs, aU, ct, cu, cv, aV, cw, U, cx, cy, V int32
	var cz, aW, cA, cB, cC, cD, cE, aX, cF, cG, k, W, cH, cI, cJ, cK int32
	var cL, cM, cN, E, cO, am, cP, cQ, aY, aZ, a0, an, cR, a1, cS, cT int32
	var cU, a2, cV, cW, cX, cY, cZ, c0, c1, X, c2, c3, c4, c5, c6, c7 int32
	var a3, c8, c9, da, db, n, a4, a5, dc, a6, a7, ao, Y, d, dd, de int32
	var a8, F, Z, df, a9, dg, dh, di, ba, f, bb, dj, dk, ap, bc, dl int32
	var aq, bd, be, G, ar, bf, dm, dn, do, dp, dq, bg, g, dr, ds, dt int32
	var du, dv, bh, dw, dx, bi, dy, dz, aa, dA, bj, dB, dC, o, p, q int32
	var r, s, t, u, dD, dE, dF, dG, dH, dI, v, dJ, dK, dL int32
	var as, dM, dN, dO, at, dP, dQ, dR int64
	_ = cU
	w = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	e = l0
	h = l1
	au = w
	av = w
	A = w
	aw = w
	H = w
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	i = w
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	B = au
	I = av
	C = aw
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	J = I
o:
	bH = m.G1
	az = 0
	if base.B2i32(bH == az)|base.B2i32(i == az) != 0 {
		goto p
	}
	aB = J
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ab = B
	K = aB
	L = H
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	N = ab
	O = A
u:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aE = e
w:
	bS = m.G1
	if bS == 0 {
		goto b
	}
	j = aE
	ad = N
	aF = O
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	ag = h
	P = ad
	ah = K
	Q = aF
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	bZ = m.G1
	if bZ == 0 {
		goto b
	}
	c = j
	y = ag
	aJ = P
	aK = ah
	R = Q
	z = L
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	ai = aJ
	aj = aK
E:
	b1 = m.G1
	if b1|aj == 0 {
		goto F
	}
	T = ai
	ak = aj
G:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	U = y
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	V = ak
K:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	n = U
	a4 = T
	a5 = V
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	ao = a4
	Y = a5
	d = R
P:
	dd = m.G1
	if dd == 0 {
		goto Q
	}
	F = ao
	Z = Y
R:
	df = m.G1
	if df|Z == 0 {
		goto S
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	ba = F
U:
	f = ba
	bb = Z
V:
	dj = m.G1
	if dj == 0 {
		goto W
	}
	ap = f
	bc = bb
X:
	dl = m.G1
	if dl != 0 {
		goto Y
	}
	aq = ap
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if d != bd {
		aq = bd
		goto Z
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = be
	ar = aq
	bf = base.B2i32(be == 0)
aa:
	dm = m.G1
	if bf|dm == 0 {
		goto ab
	}
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
	bg = G
ad:
	g = bg
ae:
	dr = m.G1
	if dr == 0 {
		goto af
	}
ag:
	bh = g
ah:
	dw = m.G1
	if dw == 0 {
		goto ai
	}
e:
	dx = m.G1
	if dx == 0 {
		goto aj
	}
b:
	dC = m.G1
	if dC == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bp
	h = bv
	au = bq
	av = br
	A = bs
	aw = bt
	H = bu
	goto i
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = u
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	m.StepsLeft = b
	return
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
	bE = m.G0
	ax = bE - 16
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+52))
	B = ay
	I = base.B2i32(ay == 2)
	C = ax
	goto m
n:
	if I != 0 {
		c = e
		y = h
		aJ = B
		aK = I
		R = A
		z = H
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+60))
	J = bG
	goto o
p:
	aA = 1
	m.StepsLeft = b - 1
	bI = Fn1884(m, e, B, J, aA)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aA {
		o = e
		p = h
		q = B
		r = J
		s = A
		t = H
		u = 0
		goto a
	}
	aB = bI
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(uint32(aC)>>22) & 127
	bL = *(*int32)(unsafe.Add(a, _consts[39]))
	ab = aC
	K = base.B2i32(aD != bL)
	L = aD
	goto s
t:
	if K != 0 {
		j = e
		ad = ab
		aF = A
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	N = bN
	O = bO
	goto u
v:
	ac = 1
	m.StepsLeft = b - 1
	bQ = Fn10737(m, O, N, ac, C)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == ac {
		o = e
		p = h
		q = N
		r = K
		s = O
		t = L
		u = ac
		goto a
	}
	aE = bQ
	goto w
y:
	aG = h + 16
	if ad&8192 != 0 {
		goto am
	}
	ae = aG
an:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = base.B2i32(uint32(bV-af) < uint32(x))
	if aH == 0 {
		goto ao
	}
	ag = aH
	P = x
	ah = af
	Q = ae
	goto z
am:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	ae = bU
	goto an
ao:
	if x != 0 {
		goto ap
	}
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x + bW
	goto b
ap:
	base.MemoryCopy(m, af, ae, x)
	goto aq
A:
	aI = 1
	m.StepsLeft = b - 1
	Fn1885(m, j, Q, P, aI)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aI {
		o = j
		p = ag
		q = P
		r = ah
		s = Q
		t = L
		u = 2
		goto a
	}
	goto B
D:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = aL
	aj = base.B2i32(aL&2048 == 0)
	goto E
F:
	S = int32(uint32(ai)>>22) & 127
	aM = *(*int32)(unsafe.Add(a, _consts[39]))
	aN = base.B2i32(S == aM)
	if S == aM {
		n = y
		a4 = S
		a5 = aN
		goto N
	}
	T = S
	ak = aN
	goto G
H:
	aO = 0
	b3 = m.G1
	if b3 == 2 {
		goto ar
	}
	D = y
	aQ = aO
as:
	ca = m.G1
	if ca == 2 {
		goto at
	}
	aR = aO
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	al = aQ
aw:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aR == aS) != 0 {
		goto ax
	}
	aT = D
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		o = c
		p = y
		q = T
		r = ak
		s = R
		t = z
		u = 3
		goto a
	}
	U = aV
	goto I
ar:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	D = b8
	aQ = b9
	goto as
aA:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = D
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = al
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aV = 0
	goto f
at:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aR = cg
	goto au
av:
	m.StepsLeft = b - 1
	ci = Fn7494(m, D)
	a = m.M
	b = m.StepsLeft
	al = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn9425(m, al, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aA
	}
	aT = ck
	goto ay
az:
	aV = aT
	goto f
J:
	cy = *(*int32)(unsafe.Add(a, _consts[39]))
	V = cy
	goto K
L:
	aW = 0
	cA = m.G1
	if cA == 2 {
		goto aB
	}
	k = U
	W = V
aC:
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	E = aW
aE:
	cO = m.G1
	if cO != 0 {
		goto aF
	}
	am = base.B2i32(k == 0)
aG:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto aH
	}
	if am != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if aY&2048 != 0 {
		goto d
	}
	aZ = base.B2i32(aY&16415 != 16389)
aI:
	if aZ != 0 {
		goto aJ
	}
	a0 = 1
aK:
	an = 0
	cR = m.G1
	if base.B2i32(cR == an)|base.B2i32(E == an) != 0 {
		goto aL
	}
	a1 = an
aM:
	if a1 != 0 {
		goto aN
	}
aO:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(E == 1) != 0 {
		goto aP
	}
aQ:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(E == 2) != 0 {
		goto aR
	}
aS:
	cY = m.G1
	if cY == 0 {
		goto g
	}
d:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 3) != 0 {
		goto aT
	}
aU:
	c1 = m.G1
	if c1 == 0 {
		goto aV
	}
g:
	db = m.G1
	if db == 1 {
		o = c
		p = U
		q = T
		r = V
		s = R
		t = z
		u = 4
		goto a
	}
	goto M
aB:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aX)))
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	k = cF
	W = cG
	goto aC
c:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = X
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = k
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = W
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto g
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	E = cN
	goto aE
aF:
	am = aW
	goto aG
aH:
	aZ = am
	goto aI
aJ:
	a0 = cP
	goto aK
aL:
	a1 = a0
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn9432(m, k)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		X = 0
		goto c
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	cU = Fn4508(m, W)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cV = m.G1
	if cV == a2 {
		X = a2
		goto c
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4515(m, k, W)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		X = 2
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5100(m, k)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		X = 3
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = c + 8
	ao = a6
	Y = base.B2i32(a6 != a7)
	d = a7
	goto P
Q:
	if Y != 0 {
		ap = ao
		bc = Y
		goto X
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if de == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = a8
	Z = base.B2i32(a8 == 0)
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a9
	f = F
	bb = a9
	goto V
T:
	m.StepsLeft = b - 1
	dh = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		o = c
		p = n
		q = F
		r = Z
		s = d
		t = z
		u = 5
		goto a
	}
	ba = dh
	goto U
W:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(f))) = as
	dM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dO
	dk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dk == c+16 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bh = f
	goto ah
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + 8
	goto aX
Y:
	G = ap
	ar = bc
	bf = z
	goto aa
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dn
	g = G
	goto ae
ac:
	m.StepsLeft = b - 1
	dp = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		o = c
		p = n
		q = G
		r = ar
		s = d
		t = z
		u = 6
		goto a
	}
	bg = dp
	goto ad
af:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ds == dt {
		goto aY
	}
aZ:
	dP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dR
	dv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dv == c+16 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = g
	goto ag
aY:
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = du
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g + 8
	goto a1
ai:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d
	goto e
aj:
	bi = n + 16
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if dy&32 != 0 {
		goto a2
	}
	aa = bi
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bj = aa + dA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bj
	dB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d != dB {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	goto b
a2:
	dz = *(*int32)(unsafe.Add(a, uint32(bi)))
	aa = dz
	goto a3
ak:
	m.G0 = C + 16
	goto al
}
func Fn2437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cp, cq, cr, cs, ct, r, cu, cv, cw, cx, cy, cz, cA, s, ac int32
	var aS, aT, aU, aV, B, cB, cC, cD, cE, cF, cG, cH, ad, cI, aW, ae int32
	var d, cJ, cK, e, g, k, l, cL, aX, cM, aY, aZ, h, p, O, cN int32
	var cO, a0, cP, cQ, cR, C, D, cS, a1, a2, cT, cU, af, cV, ag, n int32
	var q, cW, v, a3, a4, a5, ah, E, ai, cX, F, a6, cY, cZ, a7, aj int32
	var a8, a9, j, c0, P, c1, Q, c2, ba, R, c3, ak, w, bb, bc, bd int32
	var be, al, bf, bg, bh, am, bi, bj, c4, G, S, x, T, c5, U, c6 int32
	var V, c7, W, c8, an, y, bk, bl, bm, bn, ao, bo, bp, bq, ap, br int32
	var bs, c9, H, bt, X, bu, aq, bv, bw, bx, by, bz, ar, I, da, bA int32
	var db, dc, bB, bC, as, bD, at, dd, bE, bF, bG, z, bH, de, df, J int32
	var au, av, aw, bI, bJ, dg, bK, bL, ax, bM, ay, az, aA, aB, bN, dh int32
	var aC, K, Y, di, bO, bP, Z, aD, dj, bQ, bR, bS, bT, aa, aE, dk int32
	var dl, bU, L, i, N, dm, bV, aF, dn, bW, c, A, do, bX, ab, bY int32
	var bZ, dp, b0, b1, aG, b2, b3, b4, aH, b5, b6, b7, aI, dq, b8, b9 int32
	var ca, cb, aJ, o, aK, aL, aM, aN, dr, aO, ds, dt, du, dv, aP, aQ int32
	var aR, cc, dw, dx, cd, dy, ce, cf, dz, cg, f, dA, ch, ci, cj, ck int32
	var cl, cm, cn, dB, dC, dD, dE, dF, dG, t, dH, dI, dJ, co int32
	u = 0
	cp = m.G1
	if cp == 2 {
		goto o
	}
	s = l0
	ac = l1
	aS = u
	aT = u
	aU = u
	aV = u
	B = u
p:
	cB = m.G1
	if cB == 2 {
		goto q
	}
	ad = u
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	ae = aT
	d = aV
t:
	cJ = m.G1
	if cJ == 0 {
		goto u
	}
	e = aU
v:
	g = ac
	k = aS
	l = ae
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto w
	}
	h = g
	p = k
	O = l
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	C = h
	D = O
z:
	cS = m.G1
	a1 = 0
	if base.B2i32(cS == a1)|base.B2i32(ad == a1) != 0 {
		goto A
	}
	af = p
B:
	cV = m.G1
	if cV == 0 {
		aJ = C
		o = af
		aK = D
		aL = e
		aM = d
		aN = B
		goto i
	}
	ag = C
	n = af
	q = D
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	a5 = ag
E:
	ah = a5
	E = n
	ai = q
j:
	cX = m.G1
	if cX == 0 {
		goto F
	}
	aC = ah
	K = E
	Y = ai
k:
	di = m.G1
	if di == 0 {
		goto G
	}
	bP = aC
	Z = K
	aD = Y
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	bS = bP
J:
	bT = bS
	aa = Z
	aE = aD
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	L = bT
	i = aa
	N = aE
c:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	b4 = L
	aH = i
	b5 = N
	b6 = e
	b7 = d
	aI = B
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	ca = b4
	cb = aH
P:
	aJ = ca
	o = cb
	aK = b5
	aL = b6
	aM = b7
	aN = aI
i:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	aP = aJ
	aQ = aK
	aR = aM
R:
	cc = 0
	dw = m.G1
	if base.B2i32(dw == cc)|base.B2i32(ad == 1) != 0 {
		goto S
	}
	ce = s
T:
	if ce != 0 {
		goto U
	}
	cf = cc
V:
	dz = m.G1
	if dz != 0 {
		goto W
	}
	cg = cf
X:
	f = cg
a:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = cu
	ac = cA
	aS = cv
	aT = cw
	aU = cx
	aV = cy
	B = cz
	goto p
l:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = cn
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cm
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 28
	m.StepsLeft = b
	return 0
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ad = cH
	goto r
s:
	aW = 0
	ae = base.B2i32(ac == aW)
	d = aW
	goto t
u:
	if ae != 0 {
		f = d
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	e = cK
	goto v
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aX == 176 {
		goto Z
	}
	aY = aX
aa:
	aZ = aY & 255
	h = aZ
	p = g
	O = base.B2i32(167 < uint32(aZ))
	goto x
Z:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aY = cM
	goto aa
y:
	if O != 0 {
		ag = h
		n = p
		q = O
		goto C
	}
	cO = base.B2i32(h == 36)
	if h == 36 {
		aC = h
		K = p
		Y = cO
		goto k
	}
	a0 = base.B2i32(h == 78)
	if h == 78 {
		ah = h
		E = p
		ai = a0
		goto j
	}
	cP = base.B2i32(h != 114)
	if h != 114 {
		L = cP
		i = p
		N = a0
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	C = cR
	D = cQ
	goto z
A:
	a2 = 0
	m.StepsLeft = b - 1
	cT = Fn2869(m, s, D, a2, C)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ch = C
		ci = p
		cj = D
		ck = e
		cl = d
		cm = B
		cn = a2
		goto l
	}
	af = cT
	goto B
D:
	v = ag - 168
	switch v {
	case 0:
		ah = v
		E = n
		ai = q
		goto j
	default:
		L = v
		i = n
		N = q
		goto c
	case 2:
	case 4:
		bP = v
		Z = n
		aD = q
		goto H
	case 5:
		aC = v
		K = n
		Y = q
		goto k
	case 9:
		bT = v
		aa = n
		aE = q
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		L = a4
		i = n
		N = q
		goto c
	}
	a5 = a4
	goto E
F:
	F = 0
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(E)+32)))
	if a6 < F {
		f = F
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	a7 = cZ + a6*12
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	a8 = 0
	a9 = base.B2i32(aj&512 == a8)
	if a9 != a8 {
		dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
		aJ = aj
		o = dh
		aK = a9
		aL = e
		aM = F
		aN = B
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	if j&3 == 0 {
		w = j
		goto d
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c0 == 0 {
		goto ab
	}
	P = j + 1
	if P&3 == 0 {
		w = P
		goto d
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c1 == 0 {
		G = P
		goto e
	}
	Q = j + 2
	if Q&3 == 0 {
		w = Q
		goto d
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c2 == 0 {
		G = Q
		goto e
	}
	ba = 3
	R = j + ba
	if R&ba == 0 {
		w = R
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c3 == 0 {
		G = R
		goto e
	}
	ak = j + 4
	if ak&3 != 0 {
		G = ak
		goto e
	}
	w = ak
d:
	bb = w - 5
	bc = w - 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 4
	be = bb + bd
	al = bc + bd
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	bg = -2139062144
	if (16843008-bf|bf)&bg == bg {
		bb = be
		bc = al
		goto ac
	}
	bh = be
	am = al
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	bj = bh + bi
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if c4 != 0 {
		bh = bj
		am = am + bi
		goto ad
	}
	G = bj
e:
	S = G - j
ae:
	x = j + S
	if aj&4 != 0 {
		goto af
	}
	X = x
ag:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bu == 0 {
		goto ah
	}
	aq = X + 2
	bv = bu
	bw = F
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = bw + bv&223
	by = bx * -1640531535
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bz != 0 {
		aq = aq + 1
		bv = bz
		bw = by
		goto ai
	}
	ar = bx
	I = by
aj:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+468))
	if bA != 0 {
		goto ak
	}
	bC = e + 460
	as = e + 464
al:
	bD = 20090996
	at = *(*int32)(unsafe.Add(a, uint32(bC)))
	dd = base.B2i32(at == 0)
	if at == 0 {
		ay = dd
		az = ar
		aA = bD
		aB = as
		goto h
	}
	bE = ar
	bF = as
	bG = at
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	de = base.B2i32(I != bH)
	if I != bH {
		bL = de
		ax = bE
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)+12))
	J = X + 1
	au = df
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av == aw {
		goto ao
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[40]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[40]))))
	dg = base.B2i32(bI != bJ)
	if bI != bJ {
		bL = J
		ax = dg
		goto m
	}
ap:
	bK = 1
	J = J + bK
	au = au + bK
	goto an
ab:
	S = 0
	goto ae
af:
	T = x + 1
	if T&3 == 0 {
		y = T
		goto f
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c5 == 0 {
		goto aq
	}
	U = x + 2
	if U&3 == 0 {
		y = U
		goto f
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c6 == 0 {
		H = U
		goto g
	}
	co = 3
	V = x + co
	if V&co == 0 {
		y = V
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if c7 == 0 {
		H = V
		goto g
	}
	W = x + 4
	if W&3 == 0 {
		y = W
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if c8 == 0 {
		H = W
		goto g
	}
	an = x + 5
	if an&3 != 0 {
		H = an
		goto g
	}
	y = an
f:
	bk = y - 5
	bl = y - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 4
	bn = bk + bm
	ao = bl + bm
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = ao
		goto ar
	}
	bq = bn
	ap = ao
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = bq + br
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if c9 != 0 {
		bq = bs
		ap = ap + br
		goto as
	}
	H = bs
g:
	bt = H - T
at:
	X = S + (bt + j) + 1
	goto ag
aq:
	bt = 0
	goto at
ah:
	ar = S
	I = F
	goto aj
ak:
	db = *(*int32)(unsafe.Add(a, uint32(e)+456))
	dc = base.I32_rem_u_s(I, db)
	bB = bA + dc<<3
	bC = bB
	as = bB + 4
	goto al
h:
	bN = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bN != 0 {
		b4 = ay
		aH = bN
		b5 = az
		b6 = aB
		b7 = I
		aI = da
		goto N
	}
	m.StepsLeft = b
	return 0
au:
	ay = bL
	az = ax
	aA = bD
	aB = z
	goto h
m:
	bM = bG - 1
	if bM != 0 {
		bE = ax
		bF = z
		bG = bM
		goto am
	}
	goto au
ao:
	if aw != 0 {
		goto ap
	}
	ay = J
	az = av
	aA = z
	aB = z
	goto h
G:
	bO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bO != 0 {
		g = bO
		k = K
		l = Y
		goto b
	}
	f = d
	goto a
I:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bR = base.B2i32(bQ != 88)
	if bQ != 88 {
		L = bR
		i = Z
		N = aD
		goto c
	}
	bS = bR
	goto J
L:
	dl = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if bU != 0 {
		g = bU
		k = aa
		l = aE
		goto b
	}
	f = d
	goto a
M:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bV&512 == 0 {
		f = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aF != 0 {
		goto av
	}
aw:
	c = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV&4096 != 0 {
		goto ax
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if A == 0 {
		goto ay
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if do != 0 {
		goto az
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if bX <= 0 {
		goto aA
	}
	ab = A + 8
	bY = bX
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	if dp&2 != 0 {
		aG = bZ
		b2 = ab
		b3 = c
		goto n
	}
	b0 = ab + 16
	b1 = bY - 1
	if b1 != 0 {
		ab = b0
		bY = b1
		goto aB
	}
	if c != 0 {
		g = c
		k = b0
		l = c
		goto b
	}
	f = d
	goto a
n:
	if aG != 0 {
		g = aG
		k = b2
		l = b3
		goto b
	}
	f = d
	goto a
av:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	bW = dn & 2
	if bW != 0 {
		aG = aF
		b2 = i
		b3 = bW
		goto n
	}
	goto aw
ax:
	if c != 0 {
		g = c
		k = i
		l = c
		goto b
	}
	f = d
	goto a
ay:
	if c != 0 {
		g = c
		k = A
		l = c
		goto b
	}
	f = d
	goto a
az:
	if c != 0 {
		g = c
		k = A
		l = c
		goto b
	}
	f = d
	goto a
aA:
	if c != 0 {
		g = c
		k = A
		l = c
		goto b
	}
	f = d
	goto a
O:
	b8 = 20
	b9 = aH + aI*b8
	ca = b9
	cb = b9 - b8
	goto P
Q:
	aO = 0
	if o == aO {
		f = aO
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ds == 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(s)))
		du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+80)))
		dv = *(*int32)(unsafe.Add(a, uint32(o)))
		aP = dv
		aQ = du
		aR = aO
		goto R
	}
	m.StepsLeft = b
	return o
S:
	m.StepsLeft = b - 1
	dx = Fn2869(m, s, aQ, o, aP)
	a = m.M
	b = m.StepsLeft
	cd = 1
	dy = m.G1
	if dy == cd {
		ch = aP
		ci = o
		cj = aQ
		ck = aL
		cl = aR
		cm = aN
		cn = cd
		goto l
	}
	ce = dx
	goto T
U:
	cf = o
	goto V
W:
	cg = aR
	goto X
Y:
	m.StepsLeft = b
	return f
}
func Fn2584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, c, d int32
	var A, al, Y, B, C, aT, aU, aV, aW, aX, aY, aZ, g, a0, a1, D int32
	var a2, am, a3, E, Z, a4, an, a5, a6, w, a7, aa, ab, ac, ao, ap int32
	var aq, ar, as, at, x, q, r, a8, a9, F, ba, bb, G, bc, bd, H int32
	var be, bf, au, bg, s, bh, bi, bj, I, bk, bl, bm, h, bn, bo, bp int32
	var J, bq, br, bs, ad, bt, bu, bv, ae, bw, bx, by, af, bz, av, bA int32
	var aw, ag, bB, bC, K, bD, bE, bF, t, bG, bH, ax, bI, ay, az, bJ int32
	var bK, aA, bL, bM, bN, L, N, O, P, bO, bP, bQ, Q, bR, R, aB int32
	var S, T, bS, bT, bU, aC, bV, u, bW, bX, bY, aD, U, bZ, b0, aE int32
	var e, b1, b2, b3, j, k, l, n, o, b4, b5, b6, b7, b8, b9, i int32
	var ca, cb, cc int32
	var cd, ah, V, y, ai, aF, z, aG, W, X, aj, ak, p int64
	_, _ = bu, bx
	v = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	c = l0
	d = l1
	A = l2
	al = v
	Y = v
	ah = 0
	B = v
	C = v
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	g = v
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	D = al
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	E = D
	Z = Y
	V = ah
l:
	a4 = m.G1
	an = 0
	if base.B2i32(a4 == an)|base.B2i32(g == an) != 0 {
		goto m
	}
	w = E
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	aq = Z
	ar = B
	as = C
p:
	at = w
	x = aq
	y = V
	q = ar
	r = as
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	F = at
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	G = F
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	H = G
w:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	s = H
y:
	bh = m.G1
	if bh == 0 {
		goto z
	}
	I = x
	X = y
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	h = I
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	J = s
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	ad = J
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	aw = ad
	ag = h
	aj = X
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	K = aw
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	t = ag
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	ay = K
	az = t
	ak = aj
O:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	L = ay
	N = az
	O = q
	P = r
Q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	Q = L
S:
	bR = m.G1
	if bR == 0 {
		goto T
	}
	S = Q
	T = N
U:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	aC = T
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	u = S
Y:
	bW = m.G1
	if bW == 0 {
		goto Z
	}
	U = u
c:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	aE = U
ab:
	e = aE
a:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cd = *(*int64)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aM
	d = aS
	A = aN
	al = aO
	Y = aP
	ah = cd
	B = aQ
	C = aR
	goto f
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = n
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 36
	m.StepsLeft = b
	return 0
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto h
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = base.B2i32(d < a1)
	goto j
k:
	if D != 0 {
		at = D
		x = Y
		y = ah
		q = B
		r = C
		goto q
	}
	am = d<<2 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	E = a3
	Z = am
	V = base.I64_extend_i32_u(am)
	goto l
m:
	m.StepsLeft = b - 1
	a5 = Fn2177(m, E, V)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = E
		k = Z
		p = V
		l = B
		n = C
		o = 0
		goto b
	}
	w = a5
	goto n
o:
	if w == 0 {
		goto ad
	}
	aa = d + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = (aa - ab) << 2
	if ac != 0 {
		goto ae
	}
	ap = ab
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	aq = aa
	ar = ap
	as = ac
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b
	return 7
ae:
	ao = ab<<2 + w
	base.MemoryFill(m, ao, int32(0), ac)
	ap = ao
	goto af
r:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	F = base.B2i32(a9 != 2)
	goto s
t:
	if F != 0 {
		ay = F
		az = x
		ak = y
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, _consts[41]))
	G = base.B2i32(bb == 0)
	goto u
v:
	if G != 0 {
		aw = G
		ag = x
		aj = y
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, _consts[42]))
	H = bd
	goto w
x:
	m.StepsLeft = b - 1
	bf = m.T0[H].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	b = m.StepsLeft
	au = 1
	bg = m.G1
	if bg == au {
		j = H
		k = x
		p = y
		l = q
		n = r
		o = au
		goto b
	}
	s = bf
	goto y
z:
	bi = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(bi) <= 32767 {
		goto ag
	}
ah:
	ai = *(*int64)(unsafe.Add(a, _consts[44]))
	if ai <= 0 {
		W = ai
		goto d
	}
	aF = base.I64_extend_i32_s(s)
	z = int64(*(*uint32)(unsafe.Add(a, _consts[45])))
	if ai-aF <= z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	W = z
d:
	bj = *(*int32)(unsafe.Add(a, _consts[47]))
	I = bj
	X = W
	goto A
ag:
	*(*int32)(unsafe.Add(a, _consts[43])) = 32768
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[48]))
	if aG == 0 {
		W = z
		goto d
	}
	if z < aG-aF {
		W = z
		goto d
	}
	U = s
	goto c
B:
	m.StepsLeft = b - 1
	bl = m.T0[I].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		j = s
		k = I
		p = X
		l = q
		n = r
		o = 2
		goto b
	}
	h = bl
	goto C
D:
	bo = base.B2i32(h == 0)
	if h == 0 {
		U = bo
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[49]))
	J = bp
	goto E
F:
	m.StepsLeft = b - 1
	br = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = J
		k = h
		p = X
		l = q
		n = r
		o = 3
		goto b
	}
	ad = br
	goto G
H:
	bu = 20090600
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	ae = bv + ad
	*(*int32)(unsafe.Add(a, _consts[45])) = ae
	bw = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(bw) < uint32(ae) {
		goto aj
	}
ak:
	bx = 20090636
	by = *(*int32)(unsafe.Add(a, _consts[51]))
	af = by + 1
	*(*int32)(unsafe.Add(a, _consts[51])) = af
	bz = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(bz) < uint32(af) {
		goto al
	}
am:
	av = 0
	base.MemoryFill(m, h, av, int32(32768))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bA+d<<2))) = h
	e = av
	goto a
aj:
	*(*int32)(unsafe.Add(a, _consts[50])) = ae
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[52])) = af
	goto am
J:
	bC = *(*int32)(unsafe.Add(a, _consts[47]))
	K = bC
	goto K
L:
	m.StepsLeft = b - 1
	bE = m.T0[K].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = K
		k = ag
		p = aj
		l = q
		n = r
		o = 4
		goto b
	}
	t = bE
	goto M
N:
	bH = base.B2i32(t == 0)
	if t == 0 {
		U = bH
		goto c
	}
	ax = 0
	base.MemoryFill(m, t, ax, int32(32768))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bI+d<<2))) = t
	e = ax
	goto a
P:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	L = aA
	N = bN
	O = bK + d<<2
	P = bM
	goto Q
R:
	m.StepsLeft = b - 1
	bP = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, d, 32768, N, O)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = L
		k = N
		p = ak
		l = O
		n = P
		o = 5
		goto b
	}
	Q = bP
	goto S
T:
	if Q != 0 {
		u = Q
		goto Y
	}
	R = 0
	if d == R {
		e = R
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[53]))
	if aB == 0 {
		e = R
		goto a
	}
	S = R
	T = aB
	goto U
V:
	m.StepsLeft = b - 1
	bT = m.T0[T].(func(*base.Module, int32) int32)(m, 600)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = S
		k = T
		p = ak
		l = O
		n = P
		o = 6
		goto b
	}
	aC = bT
	goto W
X:
	if aC == 0 {
		e = S
		goto a
	}
	e = 7
	goto a
Z:
	if u&255 != 8 {
		e = u
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	bY = bX | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(bY)
	if u != 8 {
		goto an
	}
	aD = 0
ao:
	e = aD
	goto a
an:
	aD = u
	goto ao
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b0+d<<2))) = 0
	aE = 7
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	m.StepsLeft = b
	return e
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bA, bB, bC, bD, bE, f, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, c, F, o, g, l, C, e, ax, aW, Q, aX, bQ, bR, bS int32
	var bT, bU, bV, bW, p, bX, bY, aY, bZ, k, R, b0, b1, aZ, b2, a0 int32
	var a1, a2, ay, aa, ab, b3, a3, b4, b5, G, H, b6, b7, a4, b8, h int32
	var b9, ac, ca, cb, cc, ad, d, cd, az, ce, a5, ae, af, cf, cg, ch int32
	var a6, aA, ag, ci, a7, n, ah, cj, a8, a9, D, S, T, ck, cl, cm int32
	var cn, i, co, ba, bb, ai, cp, U, aj, V, bc, aB, cq, bd, be, bf int32
	var cr, bg, bh, bi, bj, bk, bl, bm, aC, aD, ak, aE, aF, cs, bn, aG int32
	var aH, aI, aJ, ct, cu, al, bo, cv, cw, cx, am, cy, cz, bp, cA, cB int32
	var bq, br, an, cC, cD, cE, cF, cG, cH, bs, aK, aL, aM, aN, aO, aP int32
	var cI, bt, bu, E, bv, I, J, K, L, r, N, cJ, cK, bw, W, bx int32
	var by, cL, cM, cN, cO, aQ, ao, cP, cQ, ap, aq, ar, as, at, au, X int32
	var av, cR, aR, aS, cS, bz, cT, Y, cU, s, t, u, v, w, x, y int32
	var z, A, cV, cW, cX, cY, cZ, c0, j, c1, c2, c3 int32
	var c4, q, Z, aT, aU, aV, O, aw, B int64
	P = 0
	bA = m.G1
	if bA == 2 {
		goto h
	}
	c = l0
	F = l1
	o = l2
	g = l3
	l = l4
	C = l5
	e = l6
	ax = P
	aW = P
	Q = P
	aX = P
	q = 0
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	p = P
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	k = aW
	R = aX
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	aa = F
	ab = ax
o:
	b3 = m.G1
	a3 = 0
	if base.B2i32(b3 == a3)|base.B2i32(p == a3) != 0 {
		goto p
	}
q:
	b5 = m.G1
	if b5 == 0 {
		E = c
		bv = aa
		I = o
		J = g
		K = l
		L = ab
		r = k
		N = Q
		O = q
		goto r
	}
	G = aa
	H = ab
c:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	h = Q
t:
	b9 = m.G1
	if b9 != 0 {
		goto u
	}
	ac = base.B2i32(h == 0)
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	ad = ac
	d = H
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	ae = ad
	af = g
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	a6 = ae
B:
	aA = a6
	ag = af
f:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	n = aA
	ah = o
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	D = ah
	S = ag
	T = l
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	Z = q
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	i = T
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	bj = n
	bk = D
	bl = S
	bm = k
L:
	aC = bj
	aD = bk
	ak = bl
	aE = i
	aF = bm
	aT = Z
g:
	cs = m.G1
	if cs == 0 {
		goto M
	}
N:
	bn = aC
	aG = aD
	aH = ak
	aI = aE
	aJ = aF
	aU = aT
O:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto P
	}
	al = base.B2i32(C == 0)
Q:
	if al != 0 {
		goto R
	}
	bo = 1
S:
	if bo == 0 {
		an = c
		goto d
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(p == 4) != 0 {
		goto T
	}
	am = c
U:
	cy = m.G1
	if cy == 0 {
		goto V
	}
	br = am
W:
	an = br
d:
	cC = m.G1
	if cC == 0 {
		goto X
	}
	bs = an
	aK = al
	aL = aG
	aM = aH
	aN = aI
	aO = d
	aP = aJ
	aV = aU
Y:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	bu = bs
aa:
	E = bu
	bv = aK
	I = aL
	J = aM
	K = aN
	L = aO
	r = aP
	N = h
	O = aV
r:
	cJ = m.G1
	cK = m.G1
	if cK != 0 {
		goto ab
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	W = bw
	bx = base.B2i32(bw == 0)
ac:
	if bx != 0 {
		goto ad
	}
	by = 1
ae:
	if by != 0 {
		goto af
	}
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	ao = W
ai:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(p == 6) != 0 {
		goto aj
	}
ak:
	ap = E
	aq = ao
	ar = I
	as = J
	at = K
	au = L
	X = r
	av = N
	aw = O
e:
	cR = m.G1
	if cR == 0 {
		goto al
	}
	aS = av
am:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(p == 7) != 0 {
		goto an
	}
ao:
	Y = aS
b:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 52
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+40))
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bF
	F = bP
	o = bG
	g = bH
	l = bI
	C = bJ
	e = bK
	ax = bL
	aW = bM
	Q = bN
	aX = bO
	q = c4
	goto i
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = A
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = B
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 52
	m.StepsLeft = b
	return 0
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	p = bW
	goto k
l:
	bY = m.G0
	aY = bY - 16
	m.G0 = aY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	k = bZ
	R = aY
	goto m
n:
	if F != 0 {
		G = F
		H = ax
		goto c
	}
	b1 = base.B2i32(e == 0)
	if e == 0 {
		G = F
		H = b1
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = base.B2i32(aZ == 0)
	if aZ == 0 {
		goto aq
	}
	a2 = b2
	ay = 16925054
ar:
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	aa = ay
	ab = a2
	goto o
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = base.B2i32(a0 == 0)
	if a0 == 0 {
		G = F
		H = a1
		goto c
	}
	a2 = a1
	ay = 16928523
	goto ar
p:
	m.StepsLeft = b - 1
	Fn2234(m, c, 16814336, R)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		s = c
		t = aa
		u = o
		v = g
		w = l
		x = ab
		y = k
		z = Q
		B = q
		A = 0
		goto a
	}
	goto q
s:
	m.StepsLeft = b - 1
	b7 = Fn2905(m, c, G, o, g)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b8 = m.G1
	if b8 == a4 {
		s = c
		t = G
		u = o
		v = g
		w = l
		x = H
		y = k
		z = Q
		B = q
		A = a4
		goto a
	}
	h = b7
	goto t
u:
	ac = G
	goto v
w:
	if ac != 0 {
		bs = c
		aK = ac
		aL = o
		aM = g
		aN = l
		aO = H
		aP = k
		aV = q
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	ad = base.B2i32(uint32(cc) < 2)
	d = h + cb*48 - 40
	goto x
y:
	if ad != 0 {
		aA = ad
		ag = g
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		aA = az
		ag = g
		goto f
	}
	if g != 0 {
		goto as
	}
at:
	a5 = o
au:
	ae = az
	af = a5
	goto z
as:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if ce != 0 {
		a5 = g
		goto au
	}
	goto at
A:
	m.StepsLeft = b - 1
	cg = Fn2906(m, c, ae, af)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		s = c
		t = ae
		u = o
		v = af
		w = l
		x = d
		y = k
		z = h
		B = q
		A = 2
		goto a
	}
	a6 = cg
	goto B
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = a7
	ah = base.B2i32(a7 == 0)
	goto D
E:
	if ah != 0 {
		bn = n
		aG = ah
		aH = ag
		aI = l
		aJ = k
		aU = q
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = 0
	D = a8
	S = a9
	T = base.B2i32(a8 == a9)
	goto F
G:
	if T != 0 {
		aC = n
		aD = D
		ak = S
		aE = T
		aF = k
		aT = q
		goto g
	}
	Z = base.I64_extend_i32_u(n) + 1
	goto H
I:
	m.StepsLeft = b - 1
	cm = Fn2190(m, k, Z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		s = c
		t = n
		u = D
		v = S
		w = T
		x = d
		y = k
		z = h
		B = Z
		A = 3
		goto a
	}
	i = cm
	goto J
K:
	ba = base.B2i32(i == 0)
	if i == 0 {
		aC = n
		aD = D
		ak = S
		aE = i
		aF = ba
		aT = Z
		goto g
	}
	if n != 0 {
		goto av
	}
aw:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(n+i))) = uint8(bb)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[54]))))
	if cp < bb {
		goto ax
	}
	bg = ai
	bh = D
	bi = ba
ay:
	bj = bg
	bk = bh
	bl = i
	bm = bi
	goto L
av:
	base.MemoryCopy(m, i, D, n)
	goto aw
ax:
	if ai == 91 {
		goto az
	}
	U = ai
aA:
	aj = 1
	V = i
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aj+i))))
	if U == bc {
		goto aC
	}
	bd = aj
	be = bc
aD:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(be)
	bf = 1
	aj = bd + bf
	V = V + bf
	goto aB
az:
	U = 93
	goto aA
aE:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cr)
	bg = aB
	bh = U
	bi = V
	goto ay
aC:
	aB = aj + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i+aB))))
	if U != cq {
		goto aE
	}
	bd = aB
	be = U
	goto aD
M:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	goto N
P:
	al = bn
	goto Q
R:
	bo = ct
	goto S
T:
	m.StepsLeft = b - 1
	cw = Fn3035(m, c, d, C, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		s = c
		t = al
		u = aG
		v = aH
		w = aI
		x = d
		y = aJ
		z = h
		B = aU
		A = 4
		goto a
	}
	am = cw
	goto U
V:
	cz = base.B2i32(am == 0)
	if am == 0 {
		an = cz
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	cA = base.B2i32(bp&8 == 0)
	if bp&8 == 0 {
		an = cA
		goto d
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	bq = cB | 16384
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(bq)
	br = bq
	goto W
X:
	if e == 0 {
		goto aF
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cD != 0 {
		goto aG
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cH
	Y = h
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	Y = h
	goto b
aG:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	cF = cE | 2048
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cG
	Y = h
	goto b
Z:
	bt = base.B2i32(e == 0)
	if e == 0 {
		ap = bt
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		X = aP
		av = h
		aw = aV
		goto e
	}
	bu = bt
	goto aa
ab:
	W = bv
	bx = E
	goto ac
ad:
	by = cJ
	goto ae
af:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 5) != 0 {
		goto aH
	}
aI:
	cN = m.G1
	if cN == 0 {
		ap = E
		aq = W
		ar = I
		as = J
		at = K
		au = L
		X = r
		av = N
		aw = O
		goto e
	}
	goto ag
aH:
	m.StepsLeft = b - 1
	Fn2166(m, r, W)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		s = E
		t = W
		u = I
		v = J
		w = K
		x = L
		y = r
		z = N
		B = O
		A = 5
		goto a
	}
	goto aI
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aQ == 0 {
		ap = E
		aq = aQ
		ar = I
		as = J
		at = K
		au = L
		X = r
		av = N
		aw = O
		goto e
	}
	ao = aQ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2167(m, r, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		s = E
		t = ao
		u = I
		v = J
		w = K
		x = L
		y = r
		z = N
		B = O
		A = 6
		goto a
	}
	goto ak
al:
	aR = 0
	if C == aR {
		Y = aR
		goto b
	}
	aS = aR
	goto am
an:
	bz = 1
	m.StepsLeft = b - 1
	Fn2755(m, X, C, bz)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == bz {
		s = ap
		t = aq
		u = ar
		v = as
		w = at
		x = au
		y = X
		z = aS
		B = aw
		A = 7
		goto a
	}
	goto ao
ap:
	m.G0 = R + 16
	m.StepsLeft = b
	return Y
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b2, b3, b4, b5, b6, p, b7, b8, b9, ca, cb, cc, cd, ce, c int32
	var j, d, aY, Y, aZ, I, k, cf, cg, ch, ci, cj, ck, cl, q, cm int32
	var cn, Z, g, co, cp, aa, cq, a0, a1, u, J, a2, cr, cs, ab, ct int32
	var cu, ac, cv, a3, a4, cw, cx, ad, cy, a5, a6, a7, cz, a8, ae, a9 int32
	var ba, bb, bc, af, K, i, cA, cB, ag, ah, cC, bd, cD, be, cE, e int32
	var cF, cG, cH, bf, av, cI, bg, L, h, ai, cJ, bh, cK, aw, cL, cM int32
	var ax, cN, aj, cO, bi, N, cP, bj, bk, bl, O, bm, cQ, cR, bn, bo int32
	var cS, ay, P, ak, cT, bp, bq, br, bs, bt, bu, az, al, cU, cV, cW int32
	var cX, cY, bv, bw, aA, am, an, cZ, bx, aB, c0, c1, c2, c3, c4, c5 int32
	var c6, by, bz, bA, aC, bB, bC, bD, bE, c7, c8, Q, l, r, G, v int32
	var R, S, c9, da, ao, db, bF, dc, dd, de, df, dg, aD, dh, di, dj int32
	var ap, T, aE, dk, dl, dm, dn, do, dp, dq, aF, dr, bG, ds, dt, n int32
	var du, dv, bH, dw, dx, dy, dz, bI, bJ, dA, dB, dC, dD, dE, dF, aG int32
	var dG, dH, dI, aH, dJ, aI, dK, bK, w, dL, aJ, dM, dN, aK, aL, dO int32
	var aM, dP, dQ, dR, dS, dT, U, dU, dV, dW, dX, o, f, V, bL, dY int32
	var dZ, d0, d1, d2, d3, d4, aq, d5, bM, d6, s, bN, d7, d8, d9, ea int32
	var eb, bO, ec, ed, H, ee, bP, ef, bQ, eg, eh, ei, ar, bR, ej, ek int32
	var el, aN, aO, em, bS, W, en, bT, aP, aQ, aR, aS, eo, ep, eq, er int32
	var es, et, X, eu, ev, ew, aT, ex, bU, bV, as, ey, aU, at, ez, aV int32
	var au, eA, eB, bW, bX, eC, bY, eD, eE, bZ, aW, x, y, z, A, B int32
	var C, D, E, eF, eG, eH, eI, eJ, eK, t, eL, eM, eN int32
	var b0, eO, b1, aX int64
	F = 0
	b2 = m.G1
	if b2 == 2 {
		goto k
	}
	c = l0
	j = l1
	d = l2
	aY = F
	Y = F
	aZ = F
	I = F
	k = F
l:
	cf = m.G1
	if cf == 2 {
		goto m
	}
	q = F
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	Z = aY
	g = aZ
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	a0 = Z
	a1 = Y
r:
	u = a0
	J = a1
	a2 = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m.G1
	if cr == 0 {
		goto t
	}
	ab = a2
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	ac = ab
w:
	cv = m.G1
	a3 = 0
	if base.B2i32(cv == a3)|base.B2i32(q == a3) != 0 {
		goto x
	}
	ad = ac
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	a6 = ad
A:
	a7 = a6
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	ba = u
	bb = J
	bc = a7
D:
	af = ba
	K = bb
	i = bc
b:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	ag = af
	ah = K
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(q == 1) != 0 {
		goto G
	}
	e = ah
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	L = j
	h = ag
	ai = g
J:
	cJ = m.G1
	if L != 0 {
		goto K
	}
	bh = 1
L:
	if bh != 0 {
		goto M
	}
	aj = ai
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	bj = L
	bk = i
P:
	bl = bj
	O = aj
	bm = bk
Q:
	cQ = m.G1
	if cQ == 0 {
		goto R
	}
	ay = bl
	P = bm
	ak = k
S:
	cT = m.G1
	if cT == 0 {
		goto T
	}
	az = ay
	al = d
U:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(q == 3) != 0 {
		goto V
	}
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	bv = az
	bw = ak
Y:
	aA = bv
	am = al
	an = bw
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	aB = aA
ab:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(q == 4) != 0 {
		goto ac
	}
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	bz = aB
	bA = am
	aC = h
	bB = e
	bC = O
	bD = P
	bE = an
af:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	Q = bz
	l = bA
	r = aC
	G = bB
	v = bC
	R = bD
	S = bE
c:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	ao = Q
ai:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aI = v
ak:
	dK = m.G1
	if dK == 0 {
		bV = G
		as = aI
		goto al
	}
	bK = ao
	w = aI
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
	aK = bK
	aL = G
ao:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(q == 6) != 0 {
		goto ap
	}
	bU = w
aq:
	bV = aL
	as = bU
al:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	aU = bV
	at = as
as:
	ez = m.G1
	if ez == 0 {
		goto at
	}
au:
	au = at
av:
	eA = m.G1
	if eA == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 32
	b6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b7
	j = ce
	d = b8
	aY = b9
	Y = ca
	aZ = cb
	I = cc
	k = cd
	goto l
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = E
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = D
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
m:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	q = cl
	goto n
o:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Z = base.B2i32(0 <= d)
	g = cn
	goto p
q:
	if Z != 0 {
		af = Z
		K = Y
		i = I
		goto b
	}
	cp = base.B2i32(g == 0)
	if g == 0 {
		af = cp
		K = Y
		i = I
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = base.B2i32(aa <= 0)
	if aa <= 0 {
		af = cq
		K = aa
		i = I
		goto b
	}
	a0 = g + 20
	a1 = aa + 1
	goto r
t:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(u-3))))
	ab = base.B2i32(cs&8 == 0)
	goto u
v:
	if ab != 0 {
		a7 = ab
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u-12)))
	ac = cu
	goto w
x:
	a4 = 0
	m.StepsLeft = b - 1
	cw = Fn3206(m, a4, ac, j, -1)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		x = j
		y = d
		z = u
		A = J
		B = g
		C = ac
		D = k
		E = a4
		goto a
	}
	ad = cw
	goto y
z:
	a5 = base.B2i32(ad == 0)
	if ad == 0 {
		bz = j
		bA = d
		aC = u
		bB = J
		bC = g
		bD = a5
		bE = k
		goto af
	}
	a6 = a5
	goto A
C:
	a8 = u + 16
	ae = J - 1
	a9 = base.B2i32(2 <= ae)
	if 2 <= ae {
		u = a8
		J = ae
		a2 = a9
		goto s
	}
	ba = a8
	bb = ae
	bc = a9
	goto D
E:
	if j != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(c)))
		ag = 0
		ah = cB
		goto F
	}
	Q = j
	l = d
	r = 0
	G = K
	v = g
	R = i
	S = k
	goto c
G:
	bd = 0
	m.StepsLeft = b - 1
	cD = Fn2993(m, ah, j, bd, bd)
	a = m.M
	b = m.StepsLeft
	be = 1
	cE = m.G1
	if cE == be {
		x = j
		y = d
		z = ag
		A = ah
		B = g
		C = i
		D = k
		E = be
		goto a
	}
	e = cD
	goto H
I:
	cG = base.B2i32(e == 0)
	if e == 0 {
		Q = cG
		l = d
		r = ag
		G = e
		v = g
		R = i
		S = k
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bf = cH & 8
	if bf != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cI = *(*int32)(unsafe.Add(a, uint32(av)+112))
		bg = *(*int32)(unsafe.Add(a, uint32(av)+108))
		L = base.B2i32(bg < cI)
		h = av
		ai = bg
		goto J
	}
	Q = bf
	l = d
	r = e
	G = e
	v = g
	R = i
	S = k
	goto c
K:
	bh = cJ
	goto L
M:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 2) != 0 {
		goto ax
	}
	ax = ai
ay:
	cN = m.G1
	if cN == 0 {
		bl = L
		O = ax
		bm = i
		goto Q
	}
	aj = ax
	goto N
ax:
	aw = 0
	m.StepsLeft = b - 1
	cL = Fn2405(m, h, 15, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = L
		y = d
		z = h
		A = e
		B = ai
		C = i
		D = k
		E = 2
		goto a
	}
	ax = cL
	goto ay
O:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = aj + 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)+104))
	N = bi + aj*20
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+1)) = b0
	cP = 15
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cP)
	*(*int64)(unsafe.Add(a, uint32(N)+9)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	bj = N
	bk = bi
	goto P
R:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bn = cR & -129
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+83)))
	ay = bn
	P = cS
	ak = bo
	goto S
T:
	if P != 0 {
		aA = ay
		am = d
		an = ak
		goto Z
	}
	bp = 0
	bq = base.B2i32(bp <= d)
	if bq == bp {
		goto az
	}
	bt = bq
	bu = d
aA:
	az = bt
	al = bu
	goto U
az:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs
	bt = br
	bu = bs
	goto aA
V:
	m.StepsLeft = b - 1
	Fn2970(m, c, e, al)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		x = az
		y = al
		z = h
		A = e
		B = O
		C = P
		D = ak
		E = 3
		goto a
	}
	goto W
X:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bv = cY
	bw = cX
	goto Y
aa:
	bx = aA | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bx)
	aB = bx
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2166(m, an, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		x = aB
		y = am
		z = h
		A = e
		B = O
		C = P
		D = an
		E = 4
		goto a
	}
	goto ad
ae:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+83)))
	if c5 != 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	by = c6 + O*20
aC:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c3
	m.StepsLeft = b
	return am
aB:
	by = 20091016
	goto aC
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b
	return c8
ah:
	if v != 0 {
		bK = Q
		w = v
		goto am
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = da
	goto ai
aj:
	bF = 0
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	ap = ao
	T = r
	aE = bF
aE:
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	aF = bF
aG:
	dr = m.G1
	bG = 0
	if base.B2i32(dr == bG)|base.B2i32(aF == bG) != 0 {
		goto aH
	}
	n = aE
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
aK:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(aF == 1) != 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 0 {
		goto aN
	}
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
h:
	dz = m.G1
	if dz == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dJ = m.G1
	if dJ == 1 {
		x = ao
		y = l
		z = r
		A = G
		B = v
		C = R
		D = S
		E = 5
		goto a
	}
	aI = aH
	goto ak
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	di = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ap = dh
	T = dj
	aE = di
	goto aE
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bJ
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ap
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bI
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	aH = 0
	goto d
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aF = dq
	goto aG
aH:
	m.StepsLeft = b - 1
	ds = Fn2190(m, ap, 72)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		bI = aE
		bJ = 0
		goto i
	}
	n = ds
	goto aI
aJ:
	if n != 0 {
		goto aO
	}
	if T == 0 {
		goto h
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2166(m, ap, T)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dw = m.G1
	if dw == bH {
		bI = n
		bJ = bH
		goto i
	}
	goto aM
aN:
	aH = n
	goto d
aP:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	goto h
aQ:
	aH = n
	goto d
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aJ < dM {
		aU = aJ
		at = w
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = dN
	aL = aJ
	goto ao
ap:
	aM = 0
	dP = m.G1
	if dP == 2 {
		goto aR
	}
	o = aK
	f = w
	V = r
	bL = aM
	b1 = 0
aS:
	dY = m.G1
	if dY == 2 {
		goto aT
	}
	aq = aM
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	s = bL
	bN = aM
aW:
	d7 = m.G1
	if d7 == 0 {
		goto aX
	}
	aX = b1
aY:
	eb = m.G1
	bO = 0
	if base.B2i32(eb == bO)|base.B2i32(aq == bO) != 0 {
		goto aZ
	}
	H = s
a0:
	ee = m.G1
	if H != 0 {
		goto a1
	}
	bP = 1
a2:
	if bP == 0 {
		W = H
		goto a3
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aq == 1) != 0 {
		goto a4
	}
a5:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto a6
	}
	ar = base.B2i32(V == 0)
a7:
	if ar != 0 {
		goto a8
	}
	bR = 1
a9:
	if bR != 0 {
		goto ba
	}
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	aN = ar
	aO = H
j:
	em = m.G1
	if em != 0 {
		goto bd
	}
	bS = aN
be:
	W = bS
a3:
	en = m.G1
	if en == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ex = m.G1
	if ex == 1 {
		x = aK
		y = l
		z = r
		A = aL
		B = w
		C = R
		D = S
		E = 6
		goto a
	}
	bU = aT
	goto aq
aR:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eO = *(*int64)(unsafe.Add(a, uint32(U)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = dU
	f = dX
	V = dV
	bL = dW
	b1 = eO
	goto aS
f:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = aS
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aR
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = aX
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	aT = 0
	goto e
aT:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aq = d4
	goto aU
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bM << 1
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+380))
	s = bM<<5 | 8
	bN = base.B2i32(uint32(d6) <= uint32(f))
	goto aW
aX:
	if bN != 0 {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(d8) <= uint32(f) {
		goto bg
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+376))
	if uint32(f) < uint32(d9) {
		goto g
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	if uint32(s) <= uint32(ea) {
		aN = f
		aO = s
		goto j
	}
g:
	aX = base.I64_extend_i32_u(s)
	goto aY
bg:
	if 129 <= uint32(s) {
		goto g
	}
	aN = f
	aO = s
	goto j
aZ:
	m.StepsLeft = b - 1
	ec = Fn2191(m, o, f, aX)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aQ = f
		aR = s
		aS = 0
		goto f
	}
	H = ec
	goto a0
a1:
	bP = ee
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn2411(m, o, f)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eg = m.G1
	if eg == bQ {
		aQ = f
		aR = H
		aS = bQ
		goto f
	}
	goto a5
a6:
	ar = f
	goto a7
a8:
	bR = eh
	goto a9
ba:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aq == 2) != 0 {
		goto bh
	}
bi:
	goto bb
bh:
	m.StepsLeft = b - 1
	Fn2166(m, o, V)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		aQ = ar
		aR = H
		aS = 2
		goto f
	}
	goto bi
bc:
	aT = 0
	goto e
bd:
	bS = aO
	goto be
bf:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + 1
	aP = W + bT<<4
	*(*int32)(unsafe.Add(a, uint32(aP+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aP+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = V
	aT = W
	goto e
ar:
	if as != 0 {
		au = as
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	m.StepsLeft = b
	return l
at:
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
	aV = at + aU<<4
	*(*int32)(unsafe.Add(a, uint32(aV+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aV+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = r
	goto au
aw:
	eB = *(*int32)(unsafe.Add(a, uint32(au)))
	bW = au + eB<<4
	bX = bW + 1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = 8
	eD = eC&65527 | int32(uint32(l)>>28)&bY
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(eD)
	if l < 0 {
		goto bj
	}
	aW = l
bk:
	*(*int32)(unsafe.Add(a, uint32(bW-bY)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = au
	m.StepsLeft = b
	return aW
bj:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = eE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bZ
	aW = bZ
	goto bk
}
func Fn3262(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bw, bx, by, bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, T, au, U, aM, V, aN, W, aO, aP, X int32
	var Y, Z, aa, ab, ac, bQ, bR, bS, bT, bU, bV, bW, v, bX, aQ, aR int32
	var aS, av, aT, g, l, bY, bZ, b0, b1, ad, f, n, b2, b3, ae, b4 int32
	var aU, b5, b6, o, b7, aV, aw, b8, b9, aW, ca, i, cb, cc, aX, aY int32
	var aZ, a0, a1, af, ag, h, cd, ce, ax, cf, a2, j, p, a3, A, a4 int32
	var a5, a6, w, ah, x, a7, cg, a8, ch, B, q, r, s, ci, a9, cj int32
	var ck, cl, cm, ba, ay, cn, co, bb, az, cp, cq, cr, bc, cs, bd, aA int32
	var k, ct, aB, aC, cu, be, bf, bg, C, t, y, bh, bi, cv, bj, D int32
	var ai, cw, u, cx, cy, cz, aj, cA, bk, bl, aD, cB, bm, bn, aE, aF int32
	var cC, E, z, cD, ak, aG, bo, al, cE, aH, cF, aI, am, cG, aJ, bp int32
	var an, F, aK, bq, br, bs, bt, ao, ap, aq, ar, as, cH, aL, bu, cI int32
	var cJ, cK, cL, cM, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var cN, cO, cP, cQ, cR, cS, d, cT, cU, cV int32
	var at, bv int64
	e = 0
	bw = m.G1
	if bw == 2 {
		goto h
	}
	T = l0
	au = l1
	U = e
	aM = e
	V = e
	aN = e
	W = e
	aO = e
	aP = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	v = e
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	av = au
	aT = aM
	g = aN
	l = aP
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	ad = av
	f = aT
	n = aO
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	ae = ad
q:
	b4 = m.G1
	aU = 0
	if base.B2i32(b4 == aU)|base.B2i32(v == aU) != 0 {
		goto r
	}
	o = ae
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	aw = U
u:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	i = o
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	a0 = aw
	a1 = n
y:
	af = i
	ag = a0
	h = a1
c:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	ax = af
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	a2 = ax
	j = X
	p = Z
	a3 = aa
	A = ac
C:
	a4 = a2
	a5 = ag
	a6 = V
	w = W
	ah = Y
	x = a3
	a7 = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto E
	}
	B = a4
	q = a5
	r = a6
	s = a7
F:
	ci = m.G1
	if s != 0 {
		goto G
	}
	a9 = 1
H:
	if a9 != 0 {
		goto I
	}
	ay = B
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	az = ay
L:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(v == 3) != 0 {
		goto M
	}
	bc = az
N:
	cs = m.G1
	if cs == 0 {
		goto O
	}
	aA = bc
	k = ah
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	bf = aA
	bg = q
	C = s
R:
	t = bf
	y = bg
	bh = r
	bi = w
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto T
	}
	D = bh
	ai = bi
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	u = ai
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(v == 4) != 0 {
		goto X
	}
	aj = D
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	bl = aj
	aD = u
aa:
	cB = m.G1
	if cB == 0 {
		goto ab
	}
	bn = bl
ac:
	aE = bn
	aF = aD
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	E = aE
	z = aF
d:
	cD = m.G1
	if cD == 0 {
		goto af
	}
	bq = y
	br = E
	bs = z
	bt = k
ag:
	ao = bq
	ap = br
	aq = bs
	ar = bt
	as = C
e:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
g:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
a:
	cM = m.G1
	if cM == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
h:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 60
	bA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = bB
	au = bP
	U = bC
	aM = bD
	V = bE
	aN = bF
	W = bG
	aO = bH
	aP = bI
	X = bJ
	Y = bK
	Z = bL
	aa = bM
	ab = bN
	ac = bO
	goto i
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 60
	m.StepsLeft = b
	return
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	v = bW
	goto k
l:
	aQ = m.G0
	aR = aQ + -64
	m.G0 = aR
	aS = *(*int32)(unsafe.Add(a, uint32(au)+56))
	av = base.B2i32(aS == 0)
	aT = aQ
	g = aR
	l = aS
	goto m
n:
	if av != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	ad = b1 & 64
	f = bZ
	n = 0
	goto o
p:
	if ad != 0 {
		af = ad
		ag = U
		h = n
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = b3
	goto q
r:
	m.StepsLeft = b - 1
	b5 = Fn3224(m, ae, l)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		G = ae
		H = U
		I = V
		J = W
		K = n
		L = X
		N = Y
		O = Z
		P = aa
		Q = ab
		R = ac
		S = 0
		goto b
	}
	o = b5
	goto s
t:
	aV = base.B2i32(o == 0)
	if o == 0 {
		af = o
		ag = aV
		h = n
		goto c
	}
	aw = aV
	goto u
v:
	m.StepsLeft = b - 1
	b9 = Fn3022(m, f, 1420, o)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ca = m.G1
	if ca == aW {
		G = o
		H = aw
		I = V
		J = W
		K = n
		L = X
		N = Y
		O = Z
		P = aa
		Q = ab
		R = ac
		S = aW
		goto b
	}
	i = b9
	goto w
x:
	cc = base.B2i32(i == 0)
	if i == 0 {
		af = i
		ag = cc
		h = n
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if aX == 0 {
		goto al
	}
	aZ = aX
am:
	a0 = aZ
	a1 = i
	goto y
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+296))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = i
	aZ = aY
	goto am
z:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = base.B2i32(ce <= 0)
	goto A
B:
	if ax != 0 {
		goto g
	}
	a2 = g + 36
	j = g + 4
	p = g + 44
	a3 = 0
	A = l + 12
	goto C
E:
	a8 = A + x*24
	ch = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(j))) = at
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	B = f
	q = ch
	r = a8
	s = base.B2i32(h == 0)
	goto F
G:
	a9 = ci
	goto H
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(v == 2) != 0 {
		goto an
	}
ao:
	cl = m.G1
	if cl != 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = cm
aq:
	ay = ba
	goto J
an:
	m.StepsLeft = b - 1
	Fn3023(m, B, q, g)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = B
		H = q
		I = r
		J = w
		K = h
		L = j
		N = ah
		O = p
		P = x
		Q = s
		R = A
		S = 2
		goto b
	}
	goto ao
ap:
	ba = B
	goto aq
K:
	co = *(*int32)(unsafe.Add(a, uint32(ay)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	if bb != 0 {
		goto a
	}
	az = bb
	goto L
M:
	m.StepsLeft = b - 1
	cq = Fn2800(m, T, q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		G = az
		H = q
		I = r
		J = w
		K = h
		L = j
		N = ah
		O = p
		P = x
		Q = s
		R = A
		S = 3
		goto b
	}
	bc = cq
	goto N
O:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = base.B2i32(bd == 0)
	k = bd
	goto P
Q:
	if aA != 0 {
		ao = q
		ap = r
		aq = w
		ar = k
		as = s
		goto e
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aB
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(p))) = bv
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 1395
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	cu = base.B2i32(aC <= aB)
	if aC <= aB {
		ao = cu
		ap = r
		aq = w
		ar = k
		as = s
		goto e
	}
	be = k + 8
	bf = aC
	bg = be
	C = be
	goto R
T:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	D = bj
	ai = base.B2i32(bj == 0)
	goto U
V:
	if ai != 0 {
		bl = D
		aD = ai
		goto aa
	}
	u = g + 36
	goto W
X:
	m.StepsLeft = b - 1
	cy = Fn2389(m, u, D)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		G = t
		H = y
		I = D
		J = u
		K = h
		L = j
		N = k
		O = p
		P = x
		Q = C
		R = A
		S = 4
		goto b
	}
	aj = cy
	goto Y
Z:
	if aj != 0 {
		E = aj
		z = u
		goto d
	}
	bk = base.B2i32(1 < t)
	if 1 < t {
		aE = bk
		aF = u
		goto ad
	}
	E = bk
	z = u
	goto d
ab:
	bm = base.B2i32(t < 2)
	if t < 2 {
		E = bm
		z = aD
		goto d
	}
	bn = bm
	goto ac
ae:
	t = t - 1
	y = y + 16
	bh = aE
	bi = aF
	goto S
af:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak <= 0 {
		ao = y
		ap = E
		aq = z
		ar = ak
		as = C
		goto e
	}
	aG = 0
	bo = z
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = C + aG<<4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if cE&3 != 0 {
		an = al
		F = bo
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+300))
	cF = base.B2i32(aH == 0)
	if aH == 0 {
		an = al
		F = cF
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = aH
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	aJ = base.B2i32(cG != aI)
	if aJ == 0 {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bp != 0 {
		am = bp
		goto as
	}
	an = aI
	F = aJ
f:
	aK = aG + 1
	if ak != aK {
		aG = aK
		bo = F
		goto ar
	}
	bq = an
	br = aK
	bs = F
	bt = ak
	goto ag
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = aI
	F = aJ
	goto f
ah:
	aL = x + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	cI = base.B2i32(aL < bu)
	if aL < bu {
		a4 = cI
		a5 = ao
		a6 = ap
		w = aq
		ah = ar
		x = aL
		a7 = as
		goto D
	}
	goto g
ai:
	if h == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+296))
	if h != cK {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = cL
	goto a
aj:
	m.G0 = g - -64
	goto ak
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, g, w, F, V, W, al, am, an, ao, X, aQ, aR, aS, aT, aU int32
	var aV, aW, j, aX, aY, I, aZ, ap, a0, J, h, G, x, a1, aq, ar int32
	var a2, a3, k, a4, a5, l, a6, a7, as, a8, b, a9, u, ba, bb, bc int32
	var at, bd, K, be, bf, bg, d, bh, au, L, bi, N, bj, bk, bl, Y int32
	var bm, O, Z, bn, bo, bp, y, P, aa, bq, br, bs, bt, bu, z, ab int32
	var bv, bw, bx, e, by, bz, Q, bA, bB, bC, ac, av, aw, ad, ae, R int32
	var af, ag, bD, bE, bF, A, S, T, H, U, bG, bH, bI, ah, bJ, bK int32
	var ai, bL, ax, ay, aj, az, aA, bM, bN, ak, bO, bP, bQ, n, o, p int32
	var q, r, s, t, bR, bS, bT, bU, bV, bW, i, bX, bY, bZ int32
	var B, C, D, E int64
	v = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	g = l0
	w = l1
	F = l2
	V = l3
	W = l4
	al = v
	am = v
	an = v
	ao = v
	X = v
f:
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	j = v
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	J = al
	h = am
	G = an
	x = ao
j:
	a1 = m.G1
	aq = 0
	if base.B2i32(a1 == aq)|base.B2i32(j == aq) != 0 {
		goto k
	}
	k = X
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	l = J
n:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	b = F
p:
	a9 = m.G1
	if a9 != 0 {
		goto q
	}
	u = base.B2i32(k == 0)
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	K = w
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	d = l
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	O = g
	Z = K
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bp = m.G1
	if bp == 0 {
		goto b
	}
	y = O
	P = Z
	aa = d
c:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	z = P
	ab = aa
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	e = ab
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	av = b
	aw = u
F:
	ad = y
	ae = z
	R = av
	af = e
	ag = aw
G:
	bD = m.G1
	if bD == 0 {
		goto H
	}
I:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 5) != 0 {
		goto J
	}
K:
	A = ad
	S = ae
	T = R
	H = af
	U = ag
d:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 6) != 0 {
		goto L
	}
	ah = T
M:
	bJ = m.G1
	if bJ == 0 {
		goto N
	}
	ax = A
	ay = S
	aj = ah
	az = H
	aA = U
O:
	bM = m.G1
	if bM == 0 {
		goto P
	}
	ak = ax
Q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(j == 7) != 0 {
		goto R
	}
b:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
T:
	m.StepsLeft = c
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 40
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aG
	w = aP
	F = aH
	V = aI
	W = aJ
	al = aK
	am = aL
	an = aM
	ao = aN
	X = aO
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = t
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 40
	m.StepsLeft = c
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	j = aW
	goto h
i:
	aY = m.G0
	I = aY - 16
	m.G0 = I
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	J = I + 12
	h = ap
	G = a0
	x = I
	goto j
k:
	ar = 0
	m.StepsLeft = c - 1
	a2 = Fn3100(m, F, J, h, ar)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		n = g
		o = w
		p = F
		q = J
		r = G
		s = X
		t = ar
		goto a
	}
	k = a2
	goto l
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = a5
	goto n
o:
	m.StepsLeft = c - 1
	a7 = Fn2190(m, G, 52)
	a = m.M
	c = m.StepsLeft
	as = 1
	a8 = m.G1
	if a8 == as {
		n = g
		o = w
		p = F
		q = l
		r = G
		s = k
		t = as
		goto a
	}
	b = a7
	goto p
q:
	u = G
	goto r
s:
	if u != 0 {
		y = g
		P = w
		aa = l
		goto c
	}
	if l < 0 {
		y = g
		P = w
		aa = l
		goto c
	}
	if b == 0 {
		goto b
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	bb = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bb)
	bc = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
	if l != 0 {
		goto U
	}
	at = 545261568
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bd
	goto t
U:
	at = 276826112
	goto V
u:
	m.StepsLeft = c - 1
	bf = Fn2190(m, K, 52)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		n = g
		o = K
		p = b
		q = l
		r = u
		s = k
		t = 2
		goto a
	}
	d = bf
	goto v
w:
	au = 0
	L = base.B2i32(d == au)
	if L != au {
		bm = *(*int32)(unsafe.Add(a, uint32(h)))
		O = bm
		Z = L
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi & 4194824
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N + 1
	bj = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(bj)
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(bl)+140))
	if Y <= N {
		ad = g
		ae = L
		R = Y
		af = d
		ag = N
		goto G
	}
	A = g
	S = L
	T = Y
	H = d
	U = N
	goto d
y:
	m.StepsLeft = c - 1
	Fn2166(m, O, b)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = O
		o = Z
		p = b
		q = d
		r = u
		s = k
		t = 3
		goto a
	}
	goto z
A:
	br = base.B2i32(b == 0)
	if b == 0 {
		goto b
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	bs = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bs)
	bt = 176
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	z = bu
	ab = br
	goto B
C:
	m.StepsLeft = c - 1
	bw = Fn2190(m, z, 52)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = y
		o = z
		p = b
		q = ab
		r = u
		s = k
		t = 4
		goto a
	}
	e = bw
	goto D
E:
	if e == 0 {
		ax = y
		ay = z
		aj = b
		az = e
		aA = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz & 4194824
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q + 1
	bA = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bA)
	bB = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(bC)+140))
	if Q < ac {
		A = y
		S = z
		T = ac
		H = e
		U = Q
		goto d
	}
	av = ac
	aw = Q
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	goto I
J:
	m.StepsLeft = c - 1
	Fn2234(m, h, 16970736, x)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		n = ad
		o = ae
		p = R
		q = af
		r = ag
		s = k
		t = 5
		goto a
	}
	goto K
L:
	m.StepsLeft = c - 1
	bH = Fn3272(m, A, H, 3)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		n = A
		o = S
		p = T
		q = H
		r = U
		s = k
		t = 6
		goto a
	}
	ah = bH
	goto M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(A)+24))
	ai = bK + ah*48
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = V
	*(*uint8)(unsafe.Add(a, uint32(ai)+15)) = uint8(W)
	bL = 64
	*(*uint16)(unsafe.Add(a, uint32(ai)+12)) = uint16(bL)
	goto b
P:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bN
	goto Q
R:
	m.StepsLeft = c - 1
	Fn2166(m, ak, aj)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		n = ak
		o = ay
		p = aj
		q = az
		r = aA
		s = k
		t = 7
		goto a
	}
	goto b
S:
	m.G0 = x + 16
	goto T
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bQ, bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, V int32
	var C, h, a1, a2, av, aw, a3, b3, b4, b5, b6, b7, b8, b9, l, ca int32
	var ax, cb, a4, cc, af, ag, ah, cd, a5, a6, ay, az, a7, ce, ai, aA int32
	var a8, a9, ba, bb, bc, bd, aj, j, be, bf, cf, bg, cg, c, D, k int32
	var ch, aB, ci, W, cj, ck, bh, bi, cl, bj, cm, X, ak, cn, bk, co int32
	var bl, bm, cp, cq, cr, cs, n, al, ct, aC, cu, cv, bn, bo, am, cw int32
	var cx, cy, bp, bq, Y, E, cz, aD, cA, aE, aF, cB, cC, cD, br, an int32
	var bs, aG, cE, cF, cG, bt, bu, F, G, H, cH, aH, bv, cI, bw, ao int32
	var aI, aJ, aK, bx, cJ, I, Z, by, J, K, cK, cL, o, d, cM, cN int32
	var cO, bz, bA, cP, bB, cQ, cR, cS, cT, p, L, cU, bC, cV, cW, cX int32
	var cY, N, cZ, c0, bD, aa, ab, c1, aL, c2, aM, aN, c3, c4, c5, bE int32
	var ap, bF, c6, c7, bG, aO, ac, aP, aQ, aR, ad, c8, c9, bH, da, db int32
	var dc, bI, bJ, dd, q, r, s, t, u, v, w, de, df, dg, dh, di int32
	var dj, i, dk, dl, dm int32
	var bK, dn, do, dp, e, aq, aS, bL, ar, as, at, au, bM, x, aT, bN int64
	var f, O, y, bO, P, aU, aV, Q, aW, ae, R, S, T, bP, U, aX int64
	var aY, aZ, a0, z, A int64
	B = 0
	bK = 0
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	V = l0
	C = l1
	h = l2
	e = l3
	a1 = B
	a2 = B
	av = B
	aw = B
	aq = bK
	a3 = B
	aS = bK
j:
	b3 = m.G1
	if b3 == 2 {
		goto k
	}
	l = B
l:
	ca = m.G1
	if ca == 0 {
		goto m
	}
	af = a1
	ag = a2
	ah = a3
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	a8 = af
	a9 = ag
	ba = av
	bb = aw
	bM = aq
	bc = ah
	x = aS
p:
	bd = a8
	aj = a9
	j = ba
	be = bb
	aT = bM
	bf = bc
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto r
	}
	c = bd
	D = be
	k = bf
s:
	ch = m.G1
	if ch == 0 {
		goto t
	}
	aB = aj
	f = aT
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	X = aB
	ak = D
w:
	cn = m.G1
	if X != 0 {
		goto x
	}
	bk = 1
y:
	if bk != 0 {
		goto z
	}
A:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	n = X
C:
	al = ak
	O = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	bq = al
	bO = O
G:
	Y = n
	E = bq
	P = bO
b:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	aE = Y
	aF = E
	aU = P
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
	br = c
K:
	an = br
	bs = aE
	aG = aF
	aV = aU
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	bu = bs
N:
	F = an
	G = bu
	H = aG
	Q = aV
c:
	cH = m.G1
	if cH == 0 {
		goto O
	}
	bv = j
P:
	cI = m.G1
	if cI != 0 {
		goto Q
	}
	bw = 0
R:
	ao = bw
	aI = G
	aJ = bv
	aK = H
	aW = Q
S:
	bx = 0
	cJ = m.G1
	if cJ == bx {
		aO = h
		ac = ao
		aP = aJ
		aQ = aK
		aZ = aW
		aR = k
		a0 = x
		ad = base.B2i32(ao|aI != bx)
		goto f
	}
	I = ao
	Z = aI
	by = aJ
	J = aK
	ae = aW
	K = k
	R = x
T:
	cK = m.G1
	if cK == 0 {
		goto U
	}
	o = h
	d = by
V:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto W
	}
	if o != 0 {
		aM = I
		aN = Z
		aX = ae
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bz = cO
Y:
	if bz != 0 {
		goto Z
	}
	bA = 1
aa:
	if bA != 0 {
		goto ab
	}
ac:
	cS = m.G1
	if cS == 0 {
		goto ad
	}
	p = I
ae:
	L = Z
	S = ae
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
ag:
	cW = m.G1
	if cW == 0 {
		goto ah
	}
	bD = L
	bP = S
ai:
	aa = p
	ab = bD
	U = bP
d:
	c1 = m.G1
	if c1 == 0 {
		goto aj
	}
	aM = aa
	aN = ab
	aX = U
X:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	bE = aM
al:
	ap = bE
	bF = aN
	aY = aX
am:
	c6 = m.G1
	if c6 != 0 {
		goto an
	}
	if ap != 0 {
		aO = o
		ac = ap
		aP = d
		aQ = J
		aZ = aY
		aR = K
		a0 = R
		ad = 1
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bG = base.B2i32(c7 != 0)
ao:
	aO = o
	ac = ap
	aP = d
	aQ = J
	aZ = aY
	aR = K
	a0 = R
	ad = bG
f:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
aq:
	c9 = m.G1
	if ad != 0 {
		goto ar
	}
	bH = 1
as:
	if bH != 0 {
		goto at
	}
	bJ = ac
au:
	dd = m.G1
	if dd == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 56
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	do = *(*int64)(unsafe.Add(a, uint32(g)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dp = *(*int64)(unsafe.Add(a, uint32(g)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = bV
	C = b2
	h = bW
	e = dn
	a1 = bX
	a2 = bY
	av = bZ
	aw = b0
	aq = do
	a3 = b1
	aS = dp
	goto j
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = w
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = A
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 56
	m.StepsLeft = b
	return 0
k:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	l = b9
	goto l
m:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ax
	cb = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	af = a4
	ag = base.B2i32(cc == ax)
	ah = ax
	goto n
o:
	if ag != 0 {
		I = af
		Z = ag
		by = av
		J = aw
		ae = aq
		K = ah
		R = aS
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a6 = af + 20
	ay = a6
	bL = aq
	az = ah
	ar = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if ce != 0 {
		at = bL
		ai = az
		au = ar
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(a7)))
	if az != 0 {
		goto ax
	}
ay:
	at = as
	ai = 1
	au = as
h:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if aA != 0 {
		ay = aA
		bL = at
		az = ai
		ar = au
		goto aw
	}
	a8 = aA
	a9 = 1
	ba = a6
	bb = a5
	bM = at
	bc = ai
	x = au
	goto p
ax:
	if a5 == base.B2i32(as < ar) {
		at = as
		ai = 1
		au = ar
		goto h
	}
	goto ay
r:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	c = bg
	D = base.B2i32(cg == 0)
	k = aj
	goto s
t:
	if D == 0 {
		F = c
		G = aj
		H = D
		Q = aT
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	aB = base.B2i32(x == bN)
	f = bN
	goto u
v:
	if aB == 0 {
		goto az
	}
	cl = base.B2i32(h == 0)
	if h == 0 {
		aE = cl
		aF = D
		aU = f
		goto I
	}
	bj = D
aA:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	X = cm
	ak = bj
	goto w
az:
	W = 0
	cj = base.B2i32(h == W)
	if h == W {
		F = c
		G = W
		H = cj
		Q = f
		goto c
	}
	ck = base.B2i32(e == f)
	if e == f {
		F = c
		G = W
		H = ck
		Q = f
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bi = base.B2i32(bh == base.B2i32(e < f))
	if bh == base.B2i32(e < f) {
		bj = bi
		goto aA
	}
	F = c
	G = W
	H = bi
	Q = f
	goto c
x:
	bk = cn
	goto y
z:
	co = m.G1
	bl = 0
	if base.B2i32(co == bl)|base.B2i32(l == bl) != 0 {
		goto aB
	}
aC:
	cq = m.G1
	if cq == 0 {
		Y = X
		E = ak
		P = f
		goto b
	}
	goto A
aB:
	bm = 1
	m.StepsLeft = b - 1
	Fn3692(m, c, bm, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == bm {
		q = h
		r = c
		s = X
		t = j
		u = ak
		z = f
		v = k
		A = x
		w = 0
		goto a
	}
	goto aC
B:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = cs
	goto C
D:
	aC = 1
	m.StepsLeft = b - 1
	Fn3693(m, n, c, aC, e)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aC {
		q = h
		r = c
		s = n
		t = j
		u = al
		z = O
		v = k
		A = x
		w = aC
		goto a
	}
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if bn != 0 {
		Y = n
		E = bn
		P = O
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bo != 0 {
		Y = n
		E = bo
		P = O
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+4)))
	y = *(*int64)(unsafe.Add(a, uint32(cx*104+c)+168))
	if base.B2i32(am == 0)&base.B2i32(e <= y) != 0 {
		Y = n
		E = am
		P = y
		goto b
	}
	cy = base.B2i32(am == 0)
	if am == 0 {
		al = cy
		O = y
		goto e
	}
	bp = base.B2i32(e < y)
	if e < y {
		al = bp
		O = y
		goto e
	}
	bq = bp
	bO = y
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	*(*int32)(unsafe.Add(a, uint32(aD)+44)) = 0
	an = cA
	bs = aD
	aG = E
	aV = P
	goto L
J:
	m.StepsLeft = b - 1
	cC = Fn3694(m, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		q = h
		r = c
		s = aE
		t = j
		u = aF
		z = aU
		v = k
		A = x
		w = 2
		goto a
	}
	br = cC
	goto K
M:
	if an != 0 {
		goto aD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+16)))
	if cG != 0 {
		goto aE
	}
	bt = 0
aF:
	bu = bt
	goto N
aD:
	ao = an
	aI = k
	aJ = j
	aK = aG
	aW = aV
	goto S
aE:
	bt = k
	goto aF
O:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aH != 0 {
		bd = F
		aj = G
		j = aH
		be = H
		aT = Q
		bf = k
		goto q
	}
	bv = aH
	goto P
Q:
	bw = F
	goto R
U:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+36))
	o = base.B2i32(h == 0)
	d = cL
	goto V
W:
	bz = o
	goto Y
Z:
	bA = cM
	goto aa
ab:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 3) != 0 {
		goto aG
	}
aH:
	cR = m.G1
	if cR == 0 {
		aa = I
		ab = Z
		U = ae
		goto d
	}
	goto ac
aG:
	bB = 1
	m.StepsLeft = b - 1
	Fn3692(m, d, bB, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bB {
		q = o
		r = I
		s = Z
		t = d
		u = J
		z = ae
		v = K
		A = R
		w = 3
		goto a
	}
	goto aH
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = cT
	goto ae
af:
	bC = 1
	m.StepsLeft = b - 1
	Fn3693(m, p, d, bC, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == bC {
		q = o
		r = p
		s = L
		t = d
		u = J
		z = S
		v = K
		A = R
		w = 4
		goto a
	}
	goto ag
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if cX != 0 {
		aa = p
		ab = L
		U = S
		goto d
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cY != 0 {
		aa = p
		ab = L
		U = S
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+4)))
	T = *(*int64)(unsafe.Add(a, uint32(d+c0*104)+168))
	if base.B2i32(N == 0)&base.B2i32(e <= T) != 0 {
		aa = p
		ab = N
		U = T
		goto d
	}
	if N == 0 {
		L = N
		S = T
		goto g
	}
	if e < T {
		L = N
		S = T
		goto g
	}
	bD = N
	bP = T
	goto ai
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	*(*int32)(unsafe.Add(a, uint32(aL)+44)) = 0
	ap = c2
	bF = aL
	aY = U
	goto am
ak:
	m.StepsLeft = b - 1
	c4 = Fn3694(m, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		q = o
		r = aM
		s = aN
		t = d
		u = J
		z = aX
		v = K
		A = R
		w = 5
		goto a
	}
	bE = c4
	goto al
an:
	bG = bF
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	goto aq
ar:
	bH = c9
	goto as
at:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 6) != 0 {
		goto aI
	}
	bI = ac
aJ:
	bJ = bI
	goto au
aI:
	m.StepsLeft = b - 1
	db = Fn3695(m, V, C)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		q = aO
		r = ac
		s = ad
		t = aP
		u = aQ
		z = aZ
		v = aR
		A = a0
		w = 6
		goto a
	}
	bI = db
	goto aJ
av:
	m.StepsLeft = b
	return bJ
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bO, bP, bQ, bR, bS, i, bT, bU, bV, bW, bX, bY, bZ, b0, k int32
	var U, d, l, aP, aQ, aR, aS, b1, b2, b3, b4, b5, b6, b7, p, b8 int32
	var b9, V, ca, aT, aU, aV, aW, e, g, aw, q, cb, cc, W, n, cd int32
	var ce, cf, H, cg, aX, ch, aY, ci, cj, X, ck, cl, Y, cm, aZ, I int32
	var cn, co, a0, cp, c, cq, v, cr, cs, ct, Z, cu, aa, cv, ab, cw int32
	var ax, w, a1, a2, a3, a4, ay, a5, a6, a7, az, a8, a9, cx, J, ba int32
	var cy, bb, cz, aA, K, r, cA, cB, aB, L, s, cC, cD, N, cE, bc int32
	var cF, cG, cH, ac, cI, cJ, aC, cK, bd, aD, cL, cM, cN, f, cO, ad int32
	var aE, ae, cP, af, be, cQ, ag, cR, ah, cS, bf, ai, cT, aF, x, bg int32
	var bh, bi, bj, aG, bk, bl, bm, aH, bn, bo, cU, O, bp, bq, cV, t int32
	var P, u, aj, Q, cW, br, cX, cY, cZ, ak, c0, bs, al, c1, c2, c3 int32
	var c4, am, c5, bt, bu, aI, c6, an, bv, c7, bw, bx, by, h, bz, ao int32
	var c8, c9, da, db, ap, dc, aq, dd, bA, ar, de, aJ, y, bB, bC, bD int32
	var bE, aK, bF, bG, bH, aL, bI, bJ, df, R, bK, bL, dg, bM, o, dh int32
	var bN, di, z, A, B, C, D, E, dj, dk, dl, dm, dn, do, j, dp int32
	var dq, dr int32
	var ds, F, as, S, at, au, T, aM, aN, aO, G int64
	av = 0
	bO = m.G1
	if bO == 2 {
		goto n
	}
	k = l0
	U = l1
	d = l2
	l = l3
	aP = l4
	aQ = l5
	aR = av
	F = 0
	aS = av
o:
	b1 = m.G1
	if b1 == 2 {
		goto p
	}
	p = av
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	V = aR
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	e = aP
	g = aQ
	aw = V
	q = aS
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	W = U
	n = aw
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	H = W
y:
	cg = m.G1
	if H != 0 {
		goto z
	}
	aX = 1
A:
	if aX == 0 {
		Y = H
		goto i
	}
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(p == aY) != 0 {
		goto B
	}
	X = H
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	Y = X
i:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	I = l
	as = F
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
	c = n
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aA = Y
	K = I
	r = c
	S = as
j:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	aB = aA
	L = K
	s = r
	at = S
k:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	N = aB
L:
	cE = m.G1
	if N != 0 {
		goto M
	}
	bc = 1
N:
	if bc == 0 {
		aC = N
		goto l
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 2) != 0 {
		goto O
	}
	ac = N
P:
	cI = m.G1
	if cI == 0 {
		goto Q
	}
	aC = ac
l:
	cK = m.G1
	if cK == 0 {
		goto R
	}
	aD = aC
	au = at
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	f = aD
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
W:
	ad = f
	aE = L
	ae = s
	aM = au
X:
	cP = m.G1
	if cP == 0 {
		goto Y
	}
	t = ad
	P = aE
	u = e
	aj = ae
	Q = q
Z:
	cW = m.G1
	if P != 0 {
		goto aa
	}
	br = 1
ab:
	if br == 0 {
		al = P
		goto m
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 4) != 0 {
		goto ac
	}
	ak = P
ad:
	c0 = m.G1
	if c0 == 0 {
		goto ae
	}
	al = ak
m:
	c1 = m.G1
	if c1 != 0 {
		goto af
	}
	aO = base.I64_extend_i32_s(u) + 1
ag:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(p == 5) != 0 {
		goto ah
	}
	am = al
ai:
	c5 = m.G1
	if am != 0 {
		goto aj
	}
	bt = 1
ak:
	if bt == 0 {
		an = am
		bv = Q
		goto al
	}
	bu = am
	aI = Q
am:
	c6 = m.G1
	if c6 == 0 {
		goto an
	}
	an = bu
	bv = aI
al:
	c7 = m.G1
	if c7 != 0 {
		goto ao
	}
	if u != 0 {
		goto ap
	}
aq:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(an+u))) = uint8(bw)
	bx = 1
	by = bw
ar:
	h = an
	bz = bx
	ao = by
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
au:
	bL = ao
av:
	dg = m.G1
	if dg != 0 {
		goto aw
	}
	bM = 0
ax:
	o = bM
a:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
az:
	bN = o
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 40
	bS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ds = *(*int64)(unsafe.Add(a, uint32(i)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = bT
	U = b0
	d = bU
	l = bV
	aP = bW
	aQ = bX
	aR = bY
	F = ds
	aS = bZ
	goto o
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = E
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = D
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 40
	m.StepsLeft = b
	return 0
p:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = b7
	goto q
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = b9
	goto s
t:
	if V != 0 {
		bN = V
		goto aA
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = 32768
	if aV <= l {
		goto aC
	}
	aW = l
aD:
	e = aU
	g = aW
	aw = aT
	q = base.B2i32(aU == aT)
	goto u
aC:
	aW = aV
	goto aD
v:
	if q != 0 {
		aB = U
		L = l
		s = aw
		at = F
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = base.B2i32(U&1 == 0)
	n = cc
	goto w
x:
	if W != 0 {
		aA = W
		K = l
		r = n
		S = F
		goto j
	}
	ce = base.B2i32(n <= 0)
	if n <= 0 {
		aA = ce
		K = l
		r = n
		S = F
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, _consts[55]))
	H = cf
	goto y
z:
	aX = cg
	goto A
B:
	m.StepsLeft = b - 1
	ci = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		z = H
		A = l
		B = e
		C = n
		G = F
		D = q
		E = 0
		goto b
	}
	X = ci
	goto C
D:
	cl = base.B2i32(X == 0)
	if X == 0 {
		Y = cl
		goto i
	}
	o = 7
	goto a
E:
	aZ = g + 37
	I = aZ
	as = base.I64_extend_i32_u(aZ)
	goto F
G:
	m.StepsLeft = b - 1
	co = Fn2174(m, as)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cp = m.G1
	if cp == a0 {
		z = Y
		A = I
		B = e
		C = n
		G = as
		D = q
		E = a0
		goto b
	}
	c = co
	goto H
I:
	if c == 0 {
		goto aE
	}
	if I != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	v = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g != 0 {
		goto aH
	}
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+60))
	if cs != 0 {
		goto aJ
	}
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = e + cy*24 + 16
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cz
	*(*int32)(unsafe.Add(a, uint32(bb))) = c
	bL = c
	goto av
aE:
	o = 7
	goto a
aF:
	base.MemoryFill(m, c, int32(0), I)
	goto aG
aH:
	base.MemoryCopy(m, v, d, g)
	goto aI
aJ:
	if v&3 == 0 {
		w = v
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ct == 0 {
		goto aL
	}
	Z = c + 37
	if Z&3 == 0 {
		w = Z
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cu == 0 {
		J = Z
		goto d
	}
	aa = c + 38
	if aa&3 == 0 {
		w = aa
		goto c
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cv == 0 {
		J = aa
		goto d
	}
	ab = c + 39
	if ab&3 == 0 {
		w = ab
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cw == 0 {
		J = ab
		goto d
	}
	ax = c + 40
	if ax&3 != 0 {
		J = ax
		goto d
	}
	w = ax
c:
	a1 = w - 5
	a2 = w - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	a4 = a1 + a3
	ay = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = -2139062144
	if (16843008-a5|a5)&a6 == a6 {
		a1 = a4
		a2 = ay
		goto aM
	}
	a7 = a4
	az = ay
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	a9 = a7 + a8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cx != 0 {
		a7 = a9
		az = az + a8
		goto aN
	}
	J = a9
d:
	ba = J - v
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	goto aK
aL:
	ba = 0
	goto aO
J:
	cB = base.B2i32(r&7 == 0)
	if r&7 == 0 {
		aB = cB
		L = K
		s = r
		at = S
		goto k
	}
	ad = e
	aE = K
	ae = r
	aM = S
	goto X
K:
	cD = *(*int32)(unsafe.Add(a, _consts[55]))
	N = cD
	goto L
M:
	bc = cE
	goto N
O:
	m.StepsLeft = b - 1
	cG = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		z = N
		A = L
		B = e
		C = s
		G = at
		D = q
		E = 2
		goto b
	}
	ac = cG
	goto P
Q:
	cJ = base.B2i32(ac == 0)
	if ac == 0 {
		aC = cJ
		goto l
	}
	o = 7
	goto a
R:
	bd = s*24 + 236
	aD = bd
	au = base.I64_extend_i32_u(bd)
	goto S
T:
	m.StepsLeft = b - 1
	cM = Fn2177(m, e, au)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		z = aD
		A = L
		B = e
		C = s
		G = au
		D = q
		E = 3
		goto b
	}
	f = cM
	goto U
V:
	if f == 0 {
		goto aP
	}
	if e == 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto W
aP:
	o = 7
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	goto aR
Y:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ae + 1
	af = ae*24 + ad
	be = af + 20
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(be))) = aN
	*(*int64)(unsafe.Add(a, uint32(af+28))) = aN
	*(*int64)(unsafe.Add(a, uint32(af+36))) = aN
	if aE < 0 {
		goto aS
	}
	bq = g
aT:
	cV = *(*int32)(unsafe.Add(a, _consts[55]))
	t = be
	P = cV
	u = bq
	aj = af
	Q = 0
	goto Z
aS:
	if d&3 == 0 {
		x = d
		goto e
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cQ == 0 {
		goto aU
	}
	ag = d + 1
	if ag&3 == 0 {
		x = ag
		goto e
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cR == 0 {
		O = ag
		goto f
	}
	ah = d + 2
	if ah&3 == 0 {
		x = ah
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cS == 0 {
		O = ah
		goto f
	}
	bf = 3
	ai = d + bf
	if ai&bf == 0 {
		x = ai
		goto e
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cT == 0 {
		O = ai
		goto f
	}
	aF = d + 4
	if aF&3 != 0 {
		O = aF
		goto f
	}
	x = aF
e:
	bg = x - 5
	bh = x - 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 4
	bj = bg + bi
	aG = bh + bi
	bk = *(*int32)(unsafe.Add(a, uint32(aG)))
	bl = -2139062144
	if (16843008-bk|bk)&bl == bl {
		bg = bj
		bh = aG
		goto aV
	}
	bm = bj
	aH = aG
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	bo = bm + bn
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cU != 0 {
		bm = bo
		aH = aH + bn
		goto aW
	}
	O = bo
f:
	bp = O - d
aX:
	bq = bp
	goto aT
aU:
	bp = 0
	goto aX
aa:
	br = cW
	goto ab
ac:
	m.StepsLeft = b - 1
	cY = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		z = t
		A = P
		B = u
		C = aj
		G = aM
		D = Q
		E = 4
		goto b
	}
	ak = cY
	goto ad
ae:
	bs = base.B2i32(ak == 0)
	if ak == 0 {
		al = bs
		goto m
	}
	bu = bs
	aI = 0
	goto am
af:
	aO = aM
	goto ag
ah:
	m.StepsLeft = b - 1
	c3 = Fn2174(m, aO)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		z = t
		A = al
		B = u
		C = aj
		G = aO
		D = Q
		E = 5
		goto b
	}
	am = c3
	goto ai
aj:
	bt = c5
	goto ak
an:
	h = 0
	bz = aI
	ao = 7
	goto as
ao:
	bx = bv
	by = aj
	goto ar
ap:
	base.MemoryCopy(m, an, d, u)
	goto aq
at:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	if bz == 0 {
		o = ao
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+60))
	if da == 0 {
		o = ao
		goto a
	}
	if h&3 == 0 {
		y = h
		goto g
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if db == 0 {
		goto aY
	}
	ap = h + 1
	if ap&3 == 0 {
		y = ap
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dc == 0 {
		R = ap
		goto h
	}
	aq = h + 2
	if aq&3 == 0 {
		y = aq
		goto g
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dd == 0 {
		R = aq
		goto h
	}
	bA = 3
	ar = h + bA
	if ar&bA == 0 {
		y = ar
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if de == 0 {
		R = ar
		goto h
	}
	aJ = h + 4
	if aJ&3 != 0 {
		R = aJ
		goto h
	}
	y = aJ
g:
	bB = y - 5
	bC = y - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 4
	bE = bB + bD
	aK = bC + bD
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	bG = -2139062144
	if (16843008-bF|bF)&bG == bG {
		bB = bE
		bC = aK
		goto aZ
	}
	bH = bE
	aL = aK
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = bH + bI
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if df != 0 {
		bH = bJ
		aL = aL + bI
		goto a0
	}
	R = bJ
h:
	bK = R - h
a1:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bK
	goto au
aY:
	bK = 0
	goto a1
aw:
	bM = bL
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	goto az
aB:
	m.StepsLeft = b
	return bN
}
func Fn3709(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a1, a2, a3, a4, a5, r, a6, a7, a8, a9, ba, bb, bc, c, ar int32
	var as, aa, v, at, au, bd, be, bf, bg, bh, bi, bj, f, bk, bl, av int32
	var bm, ab, F, w, bn, bo, i, g, bp, bq, aw, br, bs, x, bt, G int32
	var bu, bv, bw, ax, bx, N, by, ac, ay, ad, ae, bz, az, aA, aB, aC int32
	var aD, af, y, z, bA, bB, aE, bC, bD, bE, O, P, Q, bF, bG, bH int32
	var aF, ag, R, A, B, bI, H, bJ, aG, aH, aI, ah, S, T, bK, bL int32
	var bM, aJ, aK, s, bN, bO, aL, U, aM, bP, bQ, ai, e, I, C, bR int32
	var aN, bS, bT, bU, aj, bV, aO, ak, bW, bX, bY, bZ, d, b0, aP, b1 int32
	var V, W, b2, b3, b4, D, b5, J, b6, b7, X, b8, b9, Y, ca, cb int32
	var cc, al, cd, ce, aQ, cf, cg, aR, aS, aT, aU, aV, ch, ci, Z, am int32
	var cj, ck, cl, an, cm, cn, ao, aW, ap, aq, co, aX, aY, K, L, cp int32
	var cq, aZ, cr, j, k, l, n, o, p, cs, ct, cu, cv, cw, cx, t int32
	var cy, cz, cA int32
	var cB, h, E, a0, q int64
	_, _ = ce, cf
	u = 0
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	c = l0
	h = l1
	ar = u
	as = u
	aa = u
	v = u
	at = u
	au = u
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	f = u
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	ab = ar
	F = as
	w = au
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	i = ab
	g = at
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
p:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(f == aw) != 0 {
		goto q
	}
	x = aa
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	G = F
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	N = i
x:
	by = m.G1
	if by == 0 {
		goto y
	}
	ay = G
z:
	ad = N
	ae = ay
c:
	bz = m.G1
	if bz != 0 {
		goto A
	}
	if x != 4 {
		goto B
	}
	az = 0
C:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = aA
	aC = az
	aD = base.B2i32(aA == 0)
D:
	af = aB
	y = aC
	z = aD
E:
	bA = m.G1
	if bA == 0 {
		goto F
	}
	O = z
	P = af
	Q = v
G:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aF = y
I:
	ag = O
	R = P
	A = aF
	B = Q
d:
	bI = m.G1
	if bI != 0 {
		goto J
	}
	H = 0
K:
	bJ = m.G1
	if bJ == 0 {
		goto L
	}
	ah = R
	S = A
	T = g
M:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	bM = m.G1
	if bM == 0 {
		K = H
		L = S
		goto b
	}
	aJ = ah
	aK = S
	s = T
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	e = H
	I = aJ
	C = aK
R:
	bR = m.G1
	if I != 0 {
		goto S
	}
	aN = 1
T:
	if aN != 0 {
		goto U
	}
	ak = I
V:
	bW = m.G1
	if bW != 0 {
		goto W
	}
	E = base.I64_extend_i32_s(e) + 36
X:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	d = ak
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	V = C
	W = B
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	D = V
ad:
	b5 = m.G1
	if b5 != 0 {
		goto ae
	}
	J = base.B2i32(D == 0)
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	X = e
ah:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
	Y = X
aj:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	al = Y
al:
	cd = m.G1
	if cd == 0 {
		goto am
	}
	aS = al
	aT = J
an:
	aU = aS
	aV = aT
ao:
	ch = m.G1
	if ch == 0 {
		goto ap
	}
	Z = aU
	am = aV
aq:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
as:
	cl = m.G1
	if cl == 0 {
		K = Z
		L = D
		goto b
	}
	an = Z
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	ap = an
	aq = D
e:
	co = m.G1
	if co == 0 {
		goto av
	}
	aX = ap
	aY = aq
aw:
	K = aX
	L = aY
b:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
ay:
	aZ = K
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 36
	a5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cB = *(*int64)(unsafe.Add(a, uint32(r)+4))
	c = a6
	h = cB
	ar = a7
	as = a8
	aa = a9
	v = ba
	at = bb
	au = bc
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = p
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = w
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 36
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
	f = bj
	goto j
k:
	bl = m.G0
	av = bl - 16
	m.G0 = av
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ab = 0
	F = bm
	w = av
	goto l
m:
	if F != 0 {
		aZ = ab
		goto az
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i = bo
	g = c + 56
	goto n
o:
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		goto p
	}
	af = F
	y = 0
	z = 1
	goto E
q:
	m.StepsLeft = b - 1
	br = Fn2420(m, i, h)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		q = h
		j = i
		k = F
		l = aa
		n = v
		o = g
		p = 0
		goto a
	}
	x = br
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	G = base.B2i32(x == 0)
	goto t
u:
	if G != 0 {
		ad = i
		ae = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto v
w:
	m.StepsLeft = b - 1
	bw = Fn2412(m, i)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bx = m.G1
	if bx == ax {
		q = h
		j = i
		k = G
		l = x
		n = v
		o = g
		p = ax
		goto a
	}
	N = bw
	goto x
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ac != 0 {
		ad = N
		ae = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	ay = ac
	goto z
A:
	aB = ae
	aC = x
	aD = ad
	goto D
B:
	az = x
	goto C
F:
	if y != 0 {
		ag = z
		R = af
		A = y
		B = v
		goto d
	}
	bB = base.B2i32(z == 0)
	if z == 0 {
		ag = z
		R = bB
		A = y
		B = v
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	O = bE
	P = bD
	Q = bC
	goto G
H:
	m.StepsLeft = b - 1
	bG = Fn2384(m, Q, O, P, 16855466, h, 0, g)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		q = h
		j = O
		k = P
		l = y
		n = Q
		o = g
		p = 2
		goto a
	}
	aF = bG
	goto I
J:
	H = ag
	goto K
L:
	switch A {
	case 0:
		aJ = R
		aK = A
		s = g
		goto P
	case 1:
	default:
		K = H
		L = A
		goto b
	}
	aG = 267
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w))) = h
	ah = aI
	S = aG
	T = aH
	goto M
N:
	m.StepsLeft = b - 1
	Fn3637(m, T, 16982746, w)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = h
		j = H
		k = ah
		l = S
		n = B
		o = T
		p = 3
		goto a
	}
	goto O
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
	aL = 0
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U == aL {
		ai = aL
		goto f
	}
	aM = 0
	bP = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if bP == aM {
		ai = aM
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	ai = bQ
f:
	e = ai
	I = bO
	C = U
	goto R
S:
	aN = bR
	goto T
U:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 4) != 0 {
		goto aB
	}
	aj = I
aC:
	bV = m.G1
	if aj != 0 {
		goto aD
	}
	aO = 1
aE:
	if aO == 0 {
		ap = e
		aq = C
		goto e
	}
	ak = aj
	goto V
aB:
	m.StepsLeft = b - 1
	bT = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = h
		j = e
		k = I
		l = C
		n = B
		o = s
		p = 4
		goto a
	}
	aj = bT
	goto aC
aD:
	aO = bV
	goto aE
W:
	E = h
	goto X
Y:
	m.StepsLeft = b - 1
	bY = Fn2174(m, E)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		q = E
		j = e
		k = ak
		l = C
		n = B
		o = s
		p = 5
		goto a
	}
	d = bY
	goto Z
aa:
	if d == 0 {
		ap = e
		aq = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	aP = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	V = aP
	W = b1
	goto ab
ac:
	m.StepsLeft = b - 1
	b3 = Fn2414(m, W, V, e, 0, 1485)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = E
		j = e
		k = d
		l = V
		n = W
		o = s
		p = 6
		goto a
	}
	D = b3
	goto ad
ae:
	J = W
	goto af
ag:
	if J != 0 {
		an = e
		goto at
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[41]))
	X = base.B2i32(b7 == 0)
	goto ah
ai:
	if X != 0 {
		aU = X
		aV = J
		goto ao
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[49]))
	Y = b9
	goto aj
ak:
	m.StepsLeft = b - 1
	cb = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = E
		j = Y
		k = d
		l = D
		n = J
		o = s
		p = 7
		goto a
	}
	al = cb
	goto al
am:
	ce = 20090600
	aQ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = aQ - al
	cf = 20090636
	cg = *(*int32)(unsafe.Add(a, _consts[51]))
	aR = cg - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = aR
	aS = aR
	aT = aQ
	goto an
ap:
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	Z = 0
	am = ci
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		q = E
		j = Z
		k = d
		l = D
		n = am
		o = s
		p = 8
		goto a
	}
	goto as
au:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = cn + an
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = aW
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(ao))) = a0
	K = d
	L = aW
	goto b
av:
	aX = 0
	aY = 7
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	cq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cq + 1
	goto ay
aA:
	m.G0 = w + 16
	m.StepsLeft = b
	return aZ
}
func Fn3780(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cF, cG, cH, cI, cJ, k, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var L, h, aE, bh, bi, bj, A, l, B, cT, cU, cV, cW, cX, cY, cZ int32
	var j, c0, c1, ac, c2, c3, ad, e, G, c4, bk, c5, c6, ae, c7, bl int32
	var aF, c, c8, N, c9, aG, da, db, aH, dc, dd, de, aI, df, af, dg int32
	var bm, aJ, ag, dh, aK, bn, bo, ah, aL, di, dj, dk, bp, ai, aM, dl int32
	var O, dm, dn, do, dp, dq, P, dr, ds, dt, du, dv, d, bq, br, aN int32
	var aj, dw, dx, dy, dz, dA, dB, dC, aO, dD, bs, C, ak, dE, dF, H int32
	var al, dG, aP, dH, bt, bu, bv, am, an, dI, bw, bx, dJ, dK, aQ, dL int32
	var by, dM, dN, dO, dP, bz, dQ, bA, bB, ao, ap, aR, aS, dR, dS, dT int32
	var aq, bC, bD, aT, dU, bE, dV, dW, dX, aU, dY, dZ, bF, bG, d0, bH int32
	var bI, bJ, bK, bL, d1, d2, d3, d4, d5, d6, Q, d7, d8, d9, I, ea int32
	var J, eb, ec, ed, R, D, ee, aV, ef, aW, eg, aX, eh, ei, ej, ek int32
	var el, bM, em, en, f, ar, eo, ep, eq, er, es, et, eu, bN, ev, ew int32
	var as, bO, ex, ey, bP, at, ez, bQ, eA, aY, aZ, a0, eB, bR, eC, eD int32
	var bS, eE, eF, eG, eH, eI, eJ, eK, eL, bT, eM, eN, eO, a1, eP, bU int32
	var au, eQ, av, eR, eS, eT, S, eU, T, E, a2, bV, i, bW, U, bX int32
	var bY, bZ, x, a3, b0, b1, b2, a4, b3, V, b4, aw, b5, a5, b6, b7 int32
	var a6, ax, b8, b9, ca, cb, cc, cd, eV, ce, y, eW, ay, cf, cg, a7 int32
	var a8, ch, ci, cj, ck, cl, cm, cn, co, a9, ba, K, W, X, Y, Z int32
	var eX, eY, az, F, eZ, cp, e0, e1, e2, aa, e3, e4, e5, aA, e6, cq int32
	var e7, e8, e9, fa, fb, bb, fc, fd, fe, ff, fg, cr, fh, fi, g, aB int32
	var fj, fk, fl, fm, fn, fo, fp, cs, fq, fr, aC, ct, fs, ft, cu, aD int32
	var fu, cv, fv, bc, bd, be, fw, cw, fx, fy, cx, fz, fA, fB, fC, fD int32
	var fE, fF, fG, cy, fH, fI, fJ, bf, fK, cz, ab, cA, cB, fL, cC, cD int32
	var fM, n, o, p, q, r, s, t, u, v, fN, fO, fP, fQ, fR, fS int32
	var w, fT, fU, fV int32
	var fW, bg, fX, cE int64
	z = 0
	cF = m.G1
	if cF == 2 {
		goto l
	}
	L = l0
	bg = l1
	h = l2
	aE = z
	bh = z
	bi = z
	bj = z
	A = z
	l = z
	B = z
m:
	cT = m.G1
	if cT == 2 {
		goto n
	}
	j = z
o:
	c0 = m.G1
	if c0 == 0 {
		goto p
	}
	ad = bh
	e = bi
	G = bj
q:
	c4 = m.G1
	bk = 0
	if base.B2i32(c4 == bk)|base.B2i32(j == bk) != 0 {
		goto r
	}
	ae = L
s:
	c7 = m.G1
	if c7 == 0 {
		goto t
	}
	aF = aE
	c = ad
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	N = aF
w:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	aH = ae
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aI = aH
A:
	df = m.G1
	if df != 0 {
		goto B
	}
	af = base.B2i32(aI != 100)
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	aJ = af
	ag = N
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	ah = aJ
	aL = ag
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	dk = m.G1
	if dk != 0 {
		goto J
	}
	bp = 19321496
K:
	ai = bp
	aM = aL
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	J = B
N:
	eb = m.G1
	if eb == 0 {
		goto O
	}
	R = ai
	D = A
P:
	ee = m.G1
	if ee|D == 0 {
		goto Q
	}
	aW = aM
R:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	bU = aW
T:
	au = bU
U:
	eQ = m.G1
	if eQ == 0 {
		goto V
	}
	av = R
W:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	S = l
Y:
	eU = m.G1
	if eU == 0 {
		goto Z
	}
	ck = av
	cl = h
	cm = au
	cn = e
	co = D
aa:
	a9 = ck
	ba = cl
	K = cm
	W = cn
	X = co
	Y = S
	Z = J
g:
	eX = m.G1
	if eX == 0 {
		goto ab
	}
	az = a9
	F = ba
ac:
	eZ = m.G1
	if az != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp != 0 {
		goto af
	}
ag:
	e2 = m.G1
	if e2 != 0 {
		goto ah
	}
	aa = 0
ai:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(j == 8) != 0 {
		goto aj
	}
	aA = W
ak:
	e6 = m.G1
	if e6 == 0 {
		goto al
	}
am:
	e9 = m.G1
	if e9|aA == 0 {
		goto an
	}
ao:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(j == 9) != 0 {
		goto ap
	}
	cz = aa
aq:
	ab = cz
ar:
	if ab != 0 {
		goto as
	}
	cA = 267
at:
	if K != 0 {
		goto au
	}
	cB = ab
av:
	fL = m.G1
	if fL != 0 {
		goto aw
	}
	cC = cB
ax:
	cD = cC
ay:
	fM = m.G1
	if fM == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 44
	cJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+40))
	fW = *(*int64)(unsafe.Add(a, uint32(k)+4))
	L = cK
	bg = fW
	h = cL
	aE = cM
	bh = cN
	bi = cP
	bj = cO
	A = cQ
	l = cR
	B = cS
	goto m
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = v
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = u
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 44
	m.StepsLeft = b
	return 0
n:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	j = cZ
	goto o
p:
	c1 = m.G0
	ac = c1 - 16
	m.G0 = ac
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	ad = ac + 4
	e = c3
	G = ac
	goto q
r:
	m.StepsLeft = b - 1
	c5 = Fn3601(m, L, 9, ad)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = L
		o = h
		p = aE
		q = ad
		r = e
		s = A
		t = l
		u = B
		v = 0
		goto a
	}
	ae = c5
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aF = base.B2i32(bl == 0)
	c = bl
	goto u
v:
	if aF != 0 {
		cD = ae
		goto ay
	}
	N = 1
	goto w
x:
	aG = 1
	m.StepsLeft = b - 1
	da = Fn2364(m, c, aG, bg)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aG {
		n = ae
		o = h
		p = N
		q = c
		r = e
		s = A
		t = l
		u = B
		v = aG
		goto a
	}
	aH = da
	goto y
z:
	m.StepsLeft = b - 1
	dd = Fn2222(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		n = aH
		o = h
		p = N
		q = c
		r = e
		s = A
		t = l
		u = B
		v = 2
		goto a
	}
	aI = dd
	goto A
B:
	af = aI
	goto C
D:
	if af != 0 {
		a9 = af
		ba = h
		K = N
		W = e
		X = A
		Y = l
		Z = B
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aJ = bm
	ag = base.B2i32(bm == 0)
	goto E
F:
	if ag == 0 {
		goto aA
	}
	bn = ag
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = 25
	ah = bo
	aL = bn
	goto G
aA:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if aK != 0 {
		ai = aJ
		aM = aK
		goto L
	}
	bn = aK
	goto aB
H:
	m.StepsLeft = b - 1
	Fn2242(m, ah, 25)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		n = ah
		o = h
		p = aL
		q = c
		r = e
		s = A
		t = l
		u = B
		v = 3
		goto a
	}
	goto I
J:
	bp = ah
	goto K
M:
	O = 0
	dm = m.G1
	if dm == 2 {
		goto aC
	}
	d = ai
	bq = O
	br = O
	aN = O
	aj = O
aD:
	dw = m.G1
	if dw == 2 {
		goto aE
	}
	aO = O
aF:
	dD = m.G1
	if dD == 0 {
		goto aG
	}
	C = bq
	ak = br
aH:
	dE = m.G1
	if dE == 0 {
		goto aI
	}
	H = ak
	al = aN
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	am = al
	an = aj
aL:
	dI = m.G1
	bw = 0
	if base.B2i32(dI == bw)|base.B2i32(aO == bw) != 0 {
		goto aM
	}
	aQ = C
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	bA = aQ
	bB = H
aP:
	ao = bA
	ap = bB
	aR = am
	aS = an
h:
	dR = m.G1
	if dR == 0 {
		goto aQ
	}
	aq = ao
	bC = ap
	bD = aR
	aT = aS
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
aT:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aO == 1) != 0 {
		goto aU
	}
	bF = aT
aV:
	bG = bF
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ea = m.G1
	if ea == 1 {
		n = ai
		o = h
		p = aM
		q = c
		r = e
		s = A
		t = l
		u = B
		v = 4
		goto a
	}
	J = I
	goto N
aC:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = dr
	bq = dv
	br = ds
	aN = dt
	aj = du
	goto aD
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bL
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bK
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	I = 0
	goto c
aE:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aO = dC
	goto aF
aG:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	C = bs
	ak = base.B2i32(bs&18 == 0)
	goto aH
aI:
	if ak != 0 {
		aq = C
		bC = ak
		bD = aN
		aT = aj
		goto aR
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = dF
	al = base.B2i32(C&1024 == 0)
	goto aJ
aK:
	if al != 0 {
		ao = C
		ap = H
		aR = al
		aS = aj
		goto h
	}
	aP = 0
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = dH + H
	if bt <= aP {
		goto aY
	}
	bv = bt
aZ:
	am = bv
	an = aP
	goto aL
aY:
	bu = 1
	if C&16 == 0 {
		ao = C
		ap = H
		aR = bu
		aS = aP
		goto h
	}
	bv = bu
	goto aZ
aM:
	bx = 1
	m.StepsLeft = b - 1
	dJ = Fn2235(m, d, am, bx)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bx {
		bH = C
		bI = H
		bJ = am
		bK = an
		bL = 0
		goto i
	}
	aQ = dJ
	goto aN
aO:
	if aQ != 0 {
		bG = an
		goto aW
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != 0 {
		goto a0
	}
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = dO + dP
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bz
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bA = dQ & -1537
	bB = bz
	goto aP
a0:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, dM+dN, int32(0), by)
	goto a1
aQ:
	dS = ao | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dS)
	if ap != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = dT
		goto c
	}
	I = 0
	goto c
aS:
	bE = 514
	if aq&bE != bE {
		goto a2
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if dV == 1 {
		dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = dW
		goto c
	}
a2:
	if aq&1 == 0 {
		goto aT
	}
	I = 0
	goto c
aU:
	aU = 1
	m.StepsLeft = b - 1
	dY = Fn2183(m, d, aU)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == aU {
		bH = aq
		bI = bC
		bJ = bD
		bK = aT
		bL = aU
		goto i
	}
	bF = dY
	goto aV
aX:
	I = bG
	goto c
O:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	R = ed
	D = ec
	goto P
Q:
	aV = 0
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R)+83)))
	if ef == aV {
		au = aV
		goto U
	}
	aW = aV
	goto R
S:
	aX = 0
	eh = m.G1
	if eh == 2 {
		goto a3
	}
	f = R
	ar = D
a4:
	eo = m.G1
	if eo == 2 {
		goto a5
	}
	bN = aX
a6:
	ev = m.G1
	if ev == 0 {
		goto a7
	}
	as = aX
	bO = aX
a8:
	ex = m.G1
	if ex == 0 {
		goto a9
	}
	a0 = ar
ba:
	eB = m.G1
	bR = 0
	if base.B2i32(eB == bR)|base.B2i32(bN == bR) != 0 {
		goto bb
	}
bc:
	eD = m.G1
	if eD == 0 {
		goto bd
	}
	bS = a0
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eP = m.G1
	if eP == 1 {
		n = R
		o = h
		p = aW
		q = c
		r = e
		s = D
		t = l
		u = J
		v = 5
		goto a
	}
	bU = a1
	goto T
a3:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bM)))
	en = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	f = em
	ar = en
	goto a4
bg:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = f
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = a0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	a1 = 0
	goto d
a5:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bN = eu
	goto a6
a7:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	as = ew
	bO = base.B2i32(ar == 3082)
	goto a8
a9:
	if bO|as&255 == 0 {
		bS = ar
		goto be
	}
	ey = base.B2i32(as&255 == 0)
	if as&255 == 0 {
		aZ = ey
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if bP != 0 {
		aZ = bP
		goto j
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = at
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(at)
	ez = *(*int32)(unsafe.Add(a, uint32(f)+328))
	bQ = ez - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bQ
	if bQ == at {
		goto bh
	}
	aY = at
bi:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(aY)
	aZ = aY
j:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a0 = aZ
	goto ba
bh:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	aY = eA
	goto bi
bb:
	m.StepsLeft = b - 1
	Fn2242(m, f, 7)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bg
	}
	goto bc
bd:
	a1 = 7
	goto d
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a1 = bS & eF
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au
	av = 0
	goto W
X:
	m.StepsLeft = b - 1
	eS = Fn2353(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		n = av
		o = h
		p = au
		q = c
		r = e
		s = D
		t = l
		u = J
		v = 6
		goto a
	}
	S = eS
	goto Y
Z:
	if 0 < e {
		goto bj
	}
	a8 = av
	ch = h
	ci = e
	cj = D
bk:
	ck = a8
	cl = ch
	cm = base.B2i32(a8 != S)
	cn = ci
	co = cj
	goto aa
bj:
	T = 0
	E = h
	a2 = e
	bV = D
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= T {
		goto bm
	}
	i = T + J
	bW = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	U = bW & 255
	if 0 <= bW {
		goto bn
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bY = bX & 255
	if 0 <= bX {
		goto bo
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= bZ {
		goto bp
	}
	x = G + 8
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= a3 {
		goto bq
	}
	b0 = 255
	b1 = a3 & b0
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	a4 = b2 & b0
	if 0 <= b2 {
		goto br
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	V = (b3&127 | b1<<14) & 2080895
	if 0 <= b3 {
		goto bs
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aw = (a4<<14 | b4&127) & 2080895
	if 0 <= b4 {
		goto bt
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	a5 = b5 | V<<14
	b6 = base.I32_extend8_s(b5)
	if 0 <= b6 {
		goto bu
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	a6 = b7&255 | aw<<14
	ax = aw | V<<7
	if 0 <= b7 {
		goto bv
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	b9 = b8&255 | a5<<14
	if 0 <= b8 {
		goto bw
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	cc = cb&255 | a6<<14
	cd = b9 & 2080895
	if 0 <= cb {
		goto bx
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ce = 15
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cc<<8&532709120|(eV|cd<<(uint(ce)%32))) | base.I64_extend_i32_u(int32(uint32(b6)>>3)&ce|ax<<4)<<32
	y = 9
b:
	eW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = eW & 2147483647
	ay = y
e:
	cf = E + 4
	cg = T + ay
	a7 = a2 - 1
	if a7 != 0 {
		T = cg
		E = cf
		a2 = a7
		bV = U
		goto bl
	}
	a8 = cg
	ch = cf
	ci = a7
	cj = U
	goto bk
bm:
	a9 = T
	ba = E
	K = 1
	W = a2
	X = bV
	Y = S
	Z = J
	goto g
bn:
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	ay = 1
	goto e
bo:
	*(*int32)(unsafe.Add(a, uint32(E))) = bY | U<<7&16256
	ay = 2
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(E))) = U<<14&2080768 | bY<<7&16256 | bZ
	ay = 3
	goto e
bq:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a3) & 255
	y = 1
	goto b
br:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(b1<<7&16256 | a4)
	y = 2
	goto b
bs:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(V | a4<<7&16256)
	y = 3
	goto b
bt:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(aw | V<<7)
	y = 4
	goto b
bu:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a5|aw<<7) | base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
	y = 5
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a6|a5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ax)>>18))<<32
	y = 6
	goto b
bw:
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(b9&-266354561|a6<<(uint(ca)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ax)>>11))<<32
	y = ca
	goto b
bx:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cc&-266354561|cd<<7) | base.I64_extend_i32_u(int32(uint32(ax)>>4))<<32
	y = 8
	goto b
ab:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	fX = *(*int64)(unsafe.Add(a, uint32(c)+136))
	az = base.B2i32(fX <= 0)
	F = eY
	goto ac
ad:
	cp = eZ
	goto ae
af:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 7) != 0 {
		goto by
	}
bz:
	goto ag
by:
	m.StepsLeft = b - 1
	Fn2231(m, F, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		n = az
		o = F
		p = K
		q = c
		r = W
		s = X
		t = Y
		u = Z
		v = 7
		goto a
	}
	goto bz
ah:
	aa = az
	goto ai
aj:
	m.StepsLeft = b - 1
	e4 = Fn2232(m, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = aa
		o = F
		p = K
		q = c
		r = W
		s = X
		t = Y
		u = Z
		v = 8
		goto a
	}
	aA = e4
	goto ak
al:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cq
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(e7)
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
	e8 = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	goto am
an:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(F)+83)))
	if fa == 0 {
		ab = aa
		goto ar
	}
	goto ao
ap:
	bb = 0
	fc = m.G1
	if fc == 2 {
		goto bA
	}
	g = F
	aB = aA
bB:
	fj = m.G1
	if fj == 2 {
		goto bC
	}
	cs = bb
bD:
	fq = m.G1
	if fq == 0 {
		goto bE
	}
	aC = bb
	ct = bb
bF:
	fs = m.G1
	if fs == 0 {
		goto bG
	}
	be = aB
bH:
	fw = m.G1
	cw = 0
	if base.B2i32(fw == cw)|base.B2i32(cs == cw) != 0 {
		goto bI
	}
bJ:
	fy = m.G1
	if fy == 0 {
		goto bK
	}
	cx = be
bL:
	fz = m.G1
	if fz == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fK = m.G1
	if fK == 1 {
		n = aa
		o = F
		p = K
		q = c
		r = aA
		s = X
		t = Y
		u = Z
		v = 9
		goto a
	}
	cz = bf
	goto aq
bA:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 8
	fg = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(cr)))
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	g = fh
	aB = fi
	goto bB
bN:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = g
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = be
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	bf = 0
	goto f
bC:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cs = fp
	goto bD
bE:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	aC = fr
	ct = base.B2i32(aB == 3082)
	goto bF
bG:
	if ct|aC&255 == 0 {
		cx = aB
		goto bL
	}
	ft = base.B2i32(aC&255 == 0)
	if aC&255 == 0 {
		bd = ft
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if cu != 0 {
		bd = cu
		goto k
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = aD
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(aD)
	fu = *(*int32)(unsafe.Add(a, uint32(g)+328))
	cv = fu - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = cv
	if cv == aD {
		goto bO
	}
	bc = aD
bP:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(bc)
	bd = bc
k:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 7
	be = bd
	goto bH
bO:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	bc = fv
	goto bP
bI:
	m.StepsLeft = b - 1
	Fn2242(m, g, 7)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bN
	}
	goto bJ
bK:
	bf = 7
	goto f
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+72))
	bf = cx & fA
	goto f
as:
	cA = ab
	goto at
au:
	cB = cA
	goto av
aw:
	cC = ab
	goto ax
az:
	m.G0 = G + 16
	m.StepsLeft = b
	return cD
}
func Fn3836(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh, bi, bj, bk, c int32
	var at, au, u, Z, p, q, av, bl, bm, bn, bo, bp, bq, br, e, bs int32
	var bt, bu, bv, aw, r, D, aa, bw, bx, by, s, y, bz, ax, bA, bB int32
	var ay, bC, bD, az, z, E, bE, bF, bG, bH, aA, aB, bI, aC, ab, aD int32
	var bJ, aE, F, d, bK, ac, ad, ae, bL, aF, G, af, ag, bM, aG, aH int32
	var v, A, ah, aI, aJ, bN, aK, w, x, bO, bP, H, bQ, bR, I, bS int32
	var bT, bU, ai, bV, bW, aL, bX, bY, aM, aN, aO, aP, aj, bZ, b0, J int32
	var b1, b2, b3, b4, aQ, B, ak, b5, aR, K, aS, aT, aU, aV, aW, L int32
	var N, O, P, b6, b7, Q, b8, b9, R, ca, cb, cc, al, cd, ce, aX int32
	var cf, cg, aY, aZ, a0, a1, am, ch, ci, S, cj, ck, an, ao, T, U int32
	var V, cl, a2, C, ap, cm, cn, W, co, cp, X, cq, cr, cs, aq, ct int32
	var cu, cv, cw, cx, a3, a4, a5, cy, cz, ar, cA, cB, cC, Y, as, a6 int32
	var cD, cE, f, g, h, i, j, k, l, cF, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN int32
	var a7 int64
	_, _, _, _, _, _ = bW, bX, ce, cf, cu, cw
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto d
	}
	c = l0
	at = n
	au = n
	u = n
	Z = n
	p = n
	q = n
	av = n
e:
	bl = m.G1
	if bl == 2 {
		goto f
	}
	e = n
g:
	bs = m.G1
	if bs == 0 {
		goto h
	}
	r = at
	D = au
	aa = av
i:
	bw = m.G1
	if bw == 0 {
		goto j
	}
	s = D
	y = Z
k:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(e == ax) != 0 {
		goto l
	}
m:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	z = r
	E = y
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	aA = z
u:
	aB = aA
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
x:
	aC = aB
	ab = s
	aD = E
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	F = aC
	d = aD
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	G = F
	af = ab
	ag = u
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	aG = G
	aH = af
E:
	v = aG
	A = aH
	ah = ag
	aI = p
	aJ = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto G
	}
	w = aI
	x = aJ
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	H = ah
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	I = H
L:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	ai = I
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	aN = ai
	aO = x
P:
	aP = aN
	aj = aO
Q:
	bZ = m.G1
	if bZ == 0 {
		goto R
	}
	J = aP
S:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
U:
	b3 = m.G1
	if b3 == 0 {
		goto V
	}
	aQ = J
W:
	B = aQ
	ak = aj
X:
	b5 = m.G1
	if b5 == 0 {
		goto Y
	}
	aT = v
	aU = A
	aV = w
Z:
	aW = aT
	L = aU
	N = B
	O = aV
	P = ak
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	Q = aW
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	R = Q
ae:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	al = R
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	aZ = al
	a0 = L
ai:
	a1 = aZ
	am = a0
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	S = a1
al:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
an:
	an = S
	ao = am
	T = N
	U = O
	V = P
b:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	C = an
	ap = ao
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	W = ap
ar:
	co = m.G1
	if co == 0 {
		goto as
	}
	X = W
at:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	aq = X
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
	a4 = aq
ax:
	a5 = a4
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	ar = a5
aA:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
c:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
aD:
	m.StepsLeft = b
	return
d:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bd
	at = bk
	au = be
	u = bf
	Z = bg
	p = bh
	q = bi
	av = bj
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 32
	m.StepsLeft = b
	return
f:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	e = br
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = aw
	D = base.B2i32(aw == 0)
	aa = bv
	goto i
j:
	if D != 0 {
		aC = r
		ab = D
		aD = Z
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	by = *(*int32)(unsafe.Add(a, uint32(r)+28))
	s = by
	y = bx
	goto k
l:
	m.StepsLeft = b - 1
	Fn3672(m, y)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = r
		g = s
		h = u
		i = y
		j = p
		k = q
		l = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn3673(m, r)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bC = m.G1
	if bC == ay {
		f = r
		g = s
		h = u
		i = y
		j = p
		k = q
		l = ay
		goto a
	}
	goto o
p:
	az = *(*int32)(unsafe.Add(a, uint32(s)+56))
	z = az
	E = base.B2i32(az == 0)
	goto q
r:
	if E != 0 {
		aB = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	goto s
t:
	m.StepsLeft = b - 1
	bG = Fn2412(m, z)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = z
		g = s
		h = u
		i = E
		j = p
		k = q
		l = 2
		goto a
	}
	aA = bG
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = 0
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = base.B2i32(aE == 0)
	d = aE
	goto A
B:
	if F != 0 {
		an = F
		ao = ab
		T = u
		U = p
		V = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = 1
	ae = ac - ad
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	bL = base.B2i32(ad < ac)
	if ad < ac {
		an = bL
		ao = ae
		T = u
		U = p
		V = q
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	G = base.B2i32(aF <= 0)
	af = ae
	ag = aF
	goto C
D:
	if G != 0 {
		aW = G
		L = af
		N = ag
		O = p
		P = q
		goto aa
	}
	aG = d + 40
	aH = 0
	goto E
G:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aK
	x = base.B2i32(aK == 0)
	goto H
I:
	if x != 0 {
		B = ah
		ak = x
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, _consts[41]))
	H = base.B2i32(bP == 0)
	goto J
K:
	if H != 0 {
		aP = H
		aj = x
		goto Q
	}
	bR = *(*int32)(unsafe.Add(a, _consts[49]))
	I = bR
	goto L
M:
	m.StepsLeft = b - 1
	bT = m.T0[I].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		f = v
		g = A
		h = I
		i = d
		j = w
		k = x
		l = 3
		goto a
	}
	ai = bT
	goto N
O:
	bW = 20090600
	aL = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = aL - ai
	bX = 20090636
	bY = *(*int32)(unsafe.Add(a, _consts[51]))
	aM = bY - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = aM
	aN = aM
	aO = aL
	goto P
R:
	b0 = *(*int32)(unsafe.Add(a, _consts[56]))
	J = b0
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = v
		g = A
		h = J
		i = d
		j = w
		k = aj
		l = 4
		goto a
	}
	goto U
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = b4
	goto W
Y:
	aR = v + 12
	K = A + 1
	aS = base.B2i32(K < B)
	if K < B {
		v = aR
		A = K
		ah = B
		aI = aS
		aJ = ak
		goto F
	}
	aT = aR
	aU = K
	aV = aS
	goto Z
ab:
	b7 = *(*int32)(unsafe.Add(a, _consts[41]))
	Q = base.B2i32(b7 == 0)
	goto ac
ad:
	if Q != 0 {
		a1 = Q
		am = L
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[49]))
	R = b9
	goto ae
af:
	m.StepsLeft = b - 1
	cb = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		f = R
		g = L
		h = N
		i = d
		j = O
		k = P
		l = 5
		goto a
	}
	al = cb
	goto ag
ah:
	ce = 20090600
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = aX - al
	cf = 20090636
	cg = *(*int32)(unsafe.Add(a, _consts[51]))
	aY = cg - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = aY
	aZ = aY
	a0 = aX
	goto ai
ak:
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	S = ci
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		f = S
		g = am
		h = N
		i = d
		j = O
		k = P
		l = 6
		goto a
	}
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = a2
	ap = base.B2i32(a2 == 0)
	goto ap
aq:
	if ap != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, _consts[41]))
	W = base.B2i32(cn == 0)
	goto ar
as:
	if W != 0 {
		a5 = W
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, _consts[49]))
	X = cp
	goto at
au:
	m.StepsLeft = b - 1
	cr = m.T0[X].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = C
		g = X
		h = T
		i = d
		j = U
		k = V
		l = 7
		goto a
	}
	aq = cr
	goto av
aw:
	cu = 20090600
	cv = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = cv - aq
	cw = 20090636
	cx = *(*int32)(unsafe.Add(a, _consts[51]))
	a3 = cx - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = a3
	a4 = a3
	goto ax
az:
	cz = *(*int32)(unsafe.Add(a, _consts[56]))
	ar = cz
	goto aA
aB:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = C
		g = ar
		h = T
		i = d
		j = U
		k = V
		l = 8
		goto a
	}
	goto c
aC:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Y
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a7
	as = aa << 3
	a6 = base.B2i32(as == Y)
	if a6 == Y {
		goto aE
	}
aF:
	if a6 == 0 {
		goto aG
	}
aH:
	goto aD
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	base.MemoryFill(m, cD, int32(0), as)
	goto aF
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryFill(m, cE, int32(0), as)
	goto aH
}
func Fn4494(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cf, cg, ch, ci, cj, d, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, c, B, bf, am, an, C, ao, ap, D, bg, aq, cv, cw, cx int32
	var cy, cz, cA, cB, l, cC, bh, bi, bj, i, cD, cE, n, cF, cG, E int32
	var cH, o, F, p, bk, q, ar, as, at, au, av, G, aw, ax, ay, H int32
	var cI, az, aA, bl, bm, bn, bo, aB, aC, aD, cJ, bp, cK, cL, cM, cN int32
	var cO, bq, cP, cQ, aE, I, cR, cS, cT, cU, cV, cW, cX, br, cY, cZ int32
	var bs, c0, bt, c1, c2, c3, c4, c5, c6, c7, c8, bu, c9, da, db, dc int32
	var dd, bv, bw, bx, by, bz, de, bA, bB, r, aF, J, s, K, t, u int32
	var df, bC, dg, aG, aH, L, dh, bD, di, dj, bE, bF, aI, v, N, O int32
	var aJ, bG, P, aK, w, dk, bH, dl, aL, aM, x, aN, y, bI, j, z int32
	var aO, bJ, aP, bK, bL, bM, g, bN, bO, bP, bQ, bR, dm, Q, dn, R int32
	var do, bS, S, dp, aQ, k, bT, bU, bV, bW, aR, bX, bY, bZ, aS, b0 int32
	var b1, dq, A, b2, aT, aU, aV, T, U, aW, h, V, W, aX, aY, dr int32
	var aZ, b3, X, b4, b5, a0, b6, Y, ds, b7, dt, a1, a2, a3, b8, a4 int32
	var a5, du, Z, a6, a7, dv, dw, a8, aa, a9, dx, ba, bb, b9, ca, dy int32
	var bc, bd, cb, cc, dz, be, cd, ce, dA, dB, dC, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, dD, dE, dF, dG, dH, dI, e, dJ, dK, dL int32
	f = 0
	cf = m.G1
	if cf == 2 {
		goto k
	}
	c = l0
	B = l1
	bf = f
	am = f
	an = f
	C = f
	ao = f
	ap = f
	D = f
	bg = f
	aq = f
l:
	cv = m.G1
	if cv == 2 {
		goto m
	}
	l = f
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	bj = bf
	i = bg
p:
	cD = m.G1
	if cD == 0 {
		goto q
	}
	aB = B
	aC = bj
	aD = aq
r:
	cJ = m.G1
	bp = 0
	if base.B2i32(cJ == bp)|base.B2i32(l == bp) != 0 {
		goto s
	}
t:
	dd = m.G1
	if dd == 0 {
		goto u
	}
	bv = aB
	bw = aC
	bx = ao
	by = ap
	bz = aD
v:
	de = m.G1
	if de != 0 {
		goto w
	}
	bA = c
	bB = 1
x:
	r = bA
	aF = am
	J = C
	s = bx
	K = by
	t = bz
	u = bB
e:
	df = m.G1
	if df == 0 {
		goto y
	}
	aG = aF
	aH = an
	L = D
z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	bE = u
	bF = J
D:
	aI = bE
	v = r
	N = aG
	O = aH
	aJ = bF
	bG = s
	P = K
	aK = L
	w = t
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	T = c
	U = aI
	aW = v
	h = N
	V = aJ
	W = bG
	aX = P
	aY = aK
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	Z = T
	a6 = U
	a7 = aW
I:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
K:
	a8 = Z
	aa = a6
	a9 = a7
f:
	dx = m.G1
	if dx == 0 {
		goto L
	}
	be = a8
	cd = aa
	ce = a9
M:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
a:
	dC = m.G1
	if dC == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
k:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 44
	cj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c = ck
	B = cl
	bf = cm
	am = cn
	an = cu
	C = co
	ao = cp
	ap = cq
	D = cr
	bg = cs
	aq = ct
	goto l
b:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = al
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = af
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 44
	m.StepsLeft = b
	return
m:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	l = cB
	goto n
o:
	bh = m.G0
	bi = bh - 16
	m.G0 = bi
	bj = bh
	i = bi
	goto p
q:
	if B == 0 {
		goto Q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B+68)))
	n = cE & 16777215
	cF = base.B2i32(255 < uint32(n))
	if 255 < uint32(n) {
		bn = cF
		bo = aq
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	E = Fn3917(m, cG, n)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(E == 2)
	if E == 2 {
		bn = cH
		bo = E
		goto g
	}
	o = E
R:
	F = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 4294967285 < uint32(F-58) {
		goto a
	}
	p = F - 65
	bk = base.B2i32(25 < uint32(p))
	if bk == 0 {
		goto S
	}
	H = 0
	cI = base.B2i32(F == H)
	if F == H {
		bv = cI
		bw = bk
		bx = p
		by = H
		bz = o
		goto v
	}
	az = 0
	aA = c
	bl = H
T:
	bm = base.B2i32(az != 0)
	aI = az
	v = aA
	N = aA - c
	O = 1
	aJ = base.B2i32(uint32(p) < 26) & bm
	bG = bm
	P = bl
	aK = D
	w = o
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	aB = n
	aC = bn
	aD = bo
	goto r
Q:
	o = 2
	goto R
S:
	q = 1
	ar = c + q
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == 0 {
		r = ar
		aF = as
		J = C
		s = p
		K = q
		t = o
		u = q
		goto e
	}
	at = 0
	au = ar
	av = as
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = base.I32_extend8_s(av)
	if av&255 == 95 {
		goto h
	}
	if uint32(G&-33-65) < 26 {
		goto h
	}
	if 9 < uint32(G-48) {
		az = at
		aA = au
		bl = q
		goto T
	}
h:
	if 4294967270 <= uint32(G-123) {
		goto V
	}
	aw = at
W:
	ax = au + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay != 0 {
		at = aw
		au = ax
		av = ay
		goto U
	}
	r = ax
	aF = ay
	J = G
	s = p
	K = q
	t = o
	u = base.B2i32(aw == 0)
	goto e
V:
	aw = 1
	goto W
s:
	cK = m.G1
	if cK == 2 {
		goto X
	}
	aE = 16795147
	I = i
Y:
	cR = m.G1
	if cR == 2 {
		goto Z
	}
	br = 0
aa:
	cY = m.G1
	if cY == 0 {
		goto ab
	}
ac:
	c0 = m.G1
	bt = 0
	if base.B2i32(c0 == bt)|base.B2i32(br == bt) != 0 {
		goto ad
	}
ae:
	c2 = m.G1
	if c2 == 0 {
		goto af
	}
ag:
	dc = m.G1
	if dc == 1 {
		ab = c
		ac = aB
		ad = aC
		ae = am
		af = an
		ag = C
		ah = ao
		ai = ap
		aj = D
		ak = aD
		al = 0
		goto b
	}
	goto t
X:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(bq)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aE = cP
	I = cQ
	goto Y
ah:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aE
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = I
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	goto ag
Z:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	br = cX
	goto aa
ab:
	cZ = m.G0
	bs = cZ - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = I
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4987(m, aE, I)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bA = bw
	bB = bv
	goto x
y:
	bC = r - c
	if 63 < bC {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	aG = bC
	aH = 0
	L = dg
	goto z
A:
	m.StepsLeft = b - 1
	Fn10639(m, L, c, t)
	a = m.M
	b = m.StepsLeft
	bD = 1
	di = m.G1
	if di == bD {
		ab = c
		ac = u
		ad = r
		ae = aG
		af = aH
		ag = J
		ah = s
		ai = K
		aj = L
		ak = t
		al = bD
		goto b
	}
	goto B
C:
	if u != 0 {
		goto a
	}
	bE = 1
	bF = base.B2i32(uint32(s) < 26)
	goto D
F:
	if 63 < uint32(N) {
		goto a
	}
	if aJ != 0 {
		goto ai
	}
	bH = v + 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aL = aI
	aM = dl
	x = bH
	aN = P
	y = bH - c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = base.I32_extend8_s(aM)
	if 4294967270 <= uint32(bI-91) {
		goto aj
	}
	j = aN
ak:
	if 4294967270 <= uint32(bI-123) {
		goto al
	}
	z = aL
am:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aO == 0 {
		bL = y
		goto an
	}
	bJ = 1
	aP = y + bJ
	bK = x + bJ
	if z == 0 {
		aL = z
		aM = aO
		x = bK
		aN = j
		y = aP
		goto i
	}
	if j == 0 {
		aL = z
		aM = aO
		x = bK
		aN = j
		y = aP
		goto i
	}
	bL = aP
an:
	bM = 0
	g = x
	bN = y
	bO = base.B2i32(z == bM)
	bP = j
	bQ = bL
	bR = base.B2i32(j == bM)
ao:
	if g&3 == 0 {
		k = g
		goto c
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dm == 0 {
		goto ap
	}
	Q = g + 1
	if Q&3 == 0 {
		k = Q
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dn == 0 {
		A = Q
		goto d
	}
	R = g + 2
	if R&3 == 0 {
		k = R
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if do == 0 {
		A = R
		goto d
	}
	bS = 3
	S = g + bS
	if S&bS == 0 {
		k = S
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dp == 0 {
		A = S
		goto d
	}
	aQ = g + 4
	if aQ&3 != 0 {
		A = aQ
		goto d
	}
	k = aQ
c:
	bT = k - 5
	bU = k - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 4
	bW = bT + bV
	aR = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aR
		goto aq
	}
	bZ = bW
	aS = aR
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 1
	b1 = bZ + b0
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dq != 0 {
		bZ = b1
		aS = aS + b0
		goto ar
	}
	A = b1
d:
	b2 = A - g
as:
	aT = b2 + bN
	if 63 < uint32(aT) {
		goto a
	}
	aU = i - (aT+16)&-16
	m.G0 = aU
	aV = aT + 1
	if aV != 0 {
		goto at
	}
au:
	T = base.B2i32(O == 0)
	U = aV
	aW = g
	h = aU
	V = bR
	W = bO
	aX = bP
	aY = bQ
	goto G
ai:
	g = v
	bN = N
	bO = 0
	bP = P
	bQ = aK
	bR = 0
	goto ao
aj:
	j = 1
	goto ak
al:
	z = 1
	goto am
ap:
	b2 = 0
	goto as
at:
	base.MemoryCopy(m, aU, c, aV)
	goto au
H:
	if T != 0 {
		a8 = T
		aa = U
		a9 = aW
		goto f
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 4294967270 <= uint32(aZ-123) {
		goto av
	}
	X = aZ
aw:
	b4 = 0
	b5 = base.B2i32(X&255 == b4)
	if b5 == b4 {
		goto ax
	}
	b8 = b5
	a4 = U
	a5 = X
ay:
	if V != 0 {
		a8 = b8
		aa = a4
		a9 = a5
		goto f
	}
	du = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = du
	a6 = a4
	a7 = a5
	goto I
av:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b3)
	X = b3
	goto aw
ax:
	a0 = h
	b6 = X
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = base.I32_extend8_s(b6)
	ds = base.B2i32(4294967269 < uint32(Y&-33-91))
	if 4294967269 < uint32(Y&-33-91) {
		a1 = ds
		goto j
	}
	b7 = base.B2i32(4294967285 < uint32(Y-58))
	if 4294967285 < uint32(Y-58) {
		a1 = b7
		goto j
	}
	dt = 95
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dt)
	a1 = b7
j:
	a2 = a0 + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if a3 != 0 {
		a0 = a2
		b6 = a3
		goto az
	}
	b8 = a1
	a4 = a2
	a5 = a3
	goto ay
J:
	m.StepsLeft = b - 1
	Fn10639(m, Z, h, w)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		ab = Z
		ac = a6
		ad = a7
		ae = h
		af = O
		ag = V
		ah = W
		ai = aX
		aj = aY
		ak = w
		al = 2
		goto b
	}
	goto K
L:
	if W != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ba != 0 {
		goto aA
	}
	cb = aa
	cc = ba
aB:
	dz = *(*int32)(unsafe.Add(a, _consts[58]))
	be = dz
	cd = cb
	ce = cc
	goto M
aA:
	bb = h
	b9 = ba
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = base.I32_extend8_s(b9)
	if 4294967270 <= uint32(ca-123) {
		goto aD
	}
aE:
	bc = bb + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd != 0 {
		bb = bc
		b9 = bd
		goto aC
	}
	cb = bc
	cc = bd
	goto aB
aD:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(dy)
	goto aE
N:
	m.StepsLeft = b - 1
	Fn10639(m, be, h, w)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		ab = be
		ac = cd
		ad = ce
		ae = h
		af = O
		ag = V
		ah = W
		ai = aX
		aj = aY
		ak = w
		al = 3
		goto b
	}
	goto a
O:
	m.G0 = i + 16
	goto P
}
func Fn5242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cy, cz, cA, cB, cC, A, cD, cE, cF, cG, cH, cI, cJ, c, bp int32
	var Y, u, bq, v, w, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, br int32
	var Z, d, cT, bs, aA, aB, I, aa, cU, bt, aC, cV, bu, cW, cX, ab int32
	var cY, cZ, c0, c1, c2, ac, c3, c4, c5, c6, x, F, J, bv, c7, c8 int32
	var c9, da, db, dc, dd, aD, de, G, df, dg, bw, bx, by, ad, ae, dh int32
	var aE, bz, di, bA, dj, dk, dl, bB, dm, bC, af, ag, dn, do, aF, dp int32
	var bD, dq, dr, bE, bF, bG, bH, ds, dt, du, dv, dw, dx, ah, dy, dz int32
	var dA, bI, bJ, dB, q, dC, bK, dD, dE, bL, aG, bM, dF, bN, aH, aI int32
	var aJ, g, h, aK, s, dG, dH, aL, ai, dI, dJ, dK, bO, dL, aM, bP int32
	var aN, bQ, aj, aO, ak, aP, dM, dN, dO, H, K, L, N, O, P, dP int32
	var dQ, dR, aQ, aR, aS, aT, aU, aV, dS, bR, dT, dU, dV, dW, dX, dY int32
	var dZ, bS, d0, d1, d2, d3, d4, d5, d6, bT, d7, d8, aW, d9, bU, bV int32
	var ea, eb, ec, ed, ee, ef, eg, bW, eh, ei, ej, ek, el, em, en, aX int32
	var al, Q, am, aY, aZ, eo, an, ep, a0, R, eq, a1, bX, er, es, a2 int32
	var bY, et, eu, a3, bZ, ev, ew, b0, ao, ex, a4, a5, ap, a6, ey, ez int32
	var eA, t, e, y, S, T, U, eB, b1, b2, eC, a7, b3, eD, b4, eE int32
	var eF, b5, eG, eH, eI, b6, a8, b7, eJ, b8, b9, V, eK, ca, aq, r int32
	var B, C, eL, ar, eM, a9, ba, eN, eO, W, eP, eQ, as, eR, cb, cc int32
	var eS, bb, eT, eU, eV, eW, eX, bc, eY, eZ, e0, X, cd, ce, e1, e2 int32
	var e3, e4, e5, e6, e7, cf, e8, cg, e9, at, au, fa, ch, bd, fb, fc int32
	var D, fd, be, ci, fe, cj, ck, ff, fg, fh, fi, fj, fk, bf, fl, fm int32
	var fn, cl, fo, cm, cn, bg, fp, bh, bi, bj, fq, fr, av, fs, ft, fu int32
	var bk, co, aw, fv, fw, ax, ay, fx, fy, fz, cp, cq, cr, fA, fB, bl int32
	var fC, fD, fE, fF, fG, fH, cs, fI, fJ, az, bm, fK, fL, fM, fN, fO int32
	var fP, fQ, bn, fR, ct, fS, fT, bo, fU, cu, fV, fW, cv, cw, fX, fY int32
	var fZ, f0, f1, f2, cx, f3, f4, f5, f6, f7, i, j, k, l, n, o int32
	var p, f8, f9, ga, gb, gc, gd, E, ge, gf, gg int32
	z = 0
	cy = m.G1
	if cy == 2 {
		goto l
	}
	c = l0
	bp = z
	Y = z
	u = z
	bq = z
	v = z
	w = z
m:
	cK = m.G1
	if cK == 2 {
		goto n
	}
	f = z
o:
	cR = m.G1
	if cR == 0 {
		goto p
	}
	Z = bp
	d = bq
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	I = Z
	aa = Y
s:
	cU = m.G1
	if I != 0 {
		goto t
	}
	bt = 1
u:
	aC = 0
	cV = m.G1
	if base.B2i32(cV == aC)|base.B2i32(f == aC) != 0 {
		goto v
	}
	bu = aC
w:
	if bu != 0 {
		goto x
	}
y:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	q = aa
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	g = I
	h = u
	aK = v
	s = w
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	ai = aK
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	dK = m.G1
	if dK == 0 {
		t = c
		e = g
		y = q
		S = h
		T = ai
		U = s
		goto b
	}
	bO = ai
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	aj = c
	aO = q
	ak = h
	aP = bO
J:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	dO = m.G1
	if dO == 0 {
		goto M
	}
	H = aj
	K = g
	L = aO
	N = ak
	O = aP
	P = s
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	aQ = H
	aR = K
	aS = L
	aT = N
	aU = O
	aV = P
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	aX = aQ
	al = aR
	Q = aS
	am = aT
	aY = aU
	aZ = aV
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	ap = aX
	a6 = Q
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	eA = m.G1
	if eA == 0 {
		goto Z
	}
	t = ap
	e = al
	y = a6
	S = am
	T = aY
	U = aZ
b:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aq = y
	r = S
	B = T
	C = U
ab:
	eL = m.G1
	if eL == 0 {
		goto ac
	}
	ar = aq
ad:
	eM = m.G1
	if eM == 0 {
		goto ae
	}
	ba = ar
af:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	W = ba
e:
	eP = m.G1
	if eP == 0 {
		goto ai
	}
	as = t
aj:
	eR = m.G1
	if eR|as == 0 {
		goto ak
	}
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	cm = e
am:
	cn = as
	bg = cm
an:
	fp = m.G1
	if fp == 0 {
		goto ao
	}
	bh = cn
	bi = bg
	bj = W
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	av = bh
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bk = av
	co = bi
	aw = bj
av:
	fv = m.G1
	if fv == 0 {
		goto aw
	}
	ax = bk
	ay = co
ax:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	fz = m.G1
	if fz == 0 {
		goto aA
	}
	cp = ax
	cq = ay
	cr = aw
aB:
	fA = m.G1
	if fA == 0 {
		goto aC
	}
	bl = cp
aD:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
aF:
	f7 = m.G1
	if f7 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 28
	cC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cD
	bp = cJ
	Y = cE
	u = cF
	bq = cG
	v = cH
	w = cI
	goto m
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = p
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 28
	m.StepsLeft = b
	return 0
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto o
p:
	cS = m.G0
	br = cS + -64
	m.G0 = br
	Z = base.B2i32(c == 0)
	d = br
	goto q
r:
	if Z != 0 {
		H = c
		K = Z
		L = Y
		N = u
		O = v
		P = w
		goto c
	}
	bs = c & 3
	if bs != 0 {
		H = c
		K = bs
		L = Y
		N = u
		O = v
		P = w
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = aA & 2048
	if aB != 0 {
		H = c
		K = aA
		L = aB
		N = u
		O = v
		P = w
		goto c
	}
	I = base.B2i32(aA&16415 != 16389)
	aa = aB
	goto s
t:
	bt = cU
	goto u
v:
	bu = bt
	goto w
x:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = c
		j = I
		k = aa
		l = u
		n = v
		o = w
		p = 0
		goto a
	}
	goto y
z:
	ab = 0
	cY = m.G1
	if cY == 2 {
		goto aH
	}
	x = c
	F = 19359152
	J = ab
	bv = ab
aI:
	c7 = m.G1
	if c7 == 2 {
		goto aJ
	}
	aD = ab
aK:
	de = m.G1
	if de != 0 {
		goto aL
	}
	G = base.B2i32(x == 0)
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	by = ab
	ad = J
	ae = G
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
aQ:
	di = m.G1
	bA = 0
	if base.B2i32(di == bA)|base.B2i32(aD == bA) != 0 {
		goto aR
	}
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto aV
	}
	af = ad
	ag = ae
d:
	dn = m.G1
	if dn == 0 {
		goto aW
	}
	aF = F
aX:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aD == 1) != 0 {
		goto aY
	}
aZ:
	dr = m.G1
	if dr == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = 1
	dB = m.G1
	if dB == bJ {
		i = c
		j = I
		k = aa
		l = u
		n = v
		o = w
		p = bJ
		goto a
	}
	q = bI
	goto A
aH:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = c3
	F = c4
	J = c6
	bv = c5
	goto aI
g:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bH
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bF
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bI = 0
	goto f
aJ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aD = dd
	goto aK
aL:
	G = bv
	goto aM
aN:
	if G != 0 {
		af = J
		ag = G
		goto d
	}
	if x&3 != 0 {
		af = J
		ag = G
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if dg&31 != 12 {
		af = J
		ag = G
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	by = bx
	ad = bw
	ae = bx
	goto aO
aP:
	aE = by
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == aE {
		goto aU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if bz != 0 {
		aE = bz
		goto a1
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4999(m, ae, F)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bE = F
		bF = ad
		bG = ae
		bH = 0
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bB = x + 20
	if ad&1 != 0 {
		goto a2
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dm
a3:
	bI = bC
	goto f
a2:
	bC = bB
	goto a3
aW:
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	aF = do
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5000(m, x, aF)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dq = m.G1
	if dq == bD {
		bE = aF
		bF = af
		bG = ag
		bH = bD
		goto g
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	dD = base.B2i32(bK == 0)
	if bK == 0 {
		aQ = c
		aR = dD
		aS = q
		aT = u
		aU = v
		aV = w
		goto Q
	}
	dE = m.G0
	bL = 16
	aG = dE - bL
	m.G0 = aG
	m.StepsLeft = b - 1
	bM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bM
	dF = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	m.G0 = aG + bL
	aH = q + 8
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		goto a4
	}
	aJ = bN
a5:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	g = aI
	h = bN
	aK = aH
	s = aJ
	goto C
a4:
	aJ = aI
	goto a5
D:
	if g != 0 {
		bO = aK
		goto H
	}
	dH = base.B2i32(h == 0)
	if h == 0 {
		t = c
		e = g
		y = q
		S = h
		T = dH
		U = s
		goto b
	}
	aL = h & 3
	if aL != 0 {
		t = c
		e = g
		y = q
		S = h
		T = aL
		U = s
		goto b
	}
	ai = aL
	goto E
F:
	m.StepsLeft = b - 1
	Fn5526(m, c, h)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = c
		j = g
		k = q
		l = h
		n = ai
		o = s
		p = 2
		goto a
	}
	goto G
I:
	aM = base.B2i32(g == h)
	if g == h {
		t = c
		e = g
		y = q
		S = h
		T = aM
		U = s
		goto b
	}
	bP = q + 16
	aN = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if aN != 0 {
		aX = c
		al = g
		Q = aN
		am = bQ
		aY = aM
		aZ = s
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aj = d + 32
	aO = aN
	ak = bQ
	aP = aM
	goto J
K:
	m.StepsLeft = b - 1
	Fn4959(m, ak, 16995760, aj)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aj
		j = g
		k = aO
		l = ak
		n = aP
		o = s
		p = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5100(m, H)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = K
		k = L
		l = N
		n = O
		o = P
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bR = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	bS = bR
a7:
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	bT = bR
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
	aW = bS
bb:
	d9 = m.G1
	bU = 0
	if base.B2i32(d9 == bU)|base.B2i32(bT == bU) != 0 {
		goto bc
	}
bd:
	eb = m.G1
	if eb == 0 {
		goto be
	}
bf:
	em = m.G1
	if em == 1 {
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = aV
		p = 5
		goto a
	}
	goto S
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bS = dZ
	goto a7
bg:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bV
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bW
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aW
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bW
	goto bf
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bT = d6
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = d8
	goto bb
bc:
	bV = 0
	m.StepsLeft = b - 1
	Fn4959(m, aW, 16778589, bV)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	an = 0
	ep = m.G0
	a0 = ep - 16
	if 174 < uint32(Q) {
		goto bh
	}
	R = Q
bi:
	if R == 0 {
		a4 = an
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(eq) <= uint32(R) {
		a4 = an
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	bX = a1 + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if er&1 == 0 {
		goto bj
	}
	a2 = bX
bk:
	bY = int32(uint32(R) >> 9)
	et = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(et) <= uint32(bY) {
		ao = an
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(eu+bY<<2)))
	if a3 == 0 {
		ao = an
		goto i
	}
	bZ = a3 + 20
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if ev&1 == 0 {
		goto bl
	}
	b0 = bZ
bm:
	ao = b0 + R&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a0 + 12
	if ao == 0 {
		goto bn
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	a4 = ex
h:
	a5 = a4
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	ap = d + 48
	a6 = a5
	goto W
bh:
	R = int32(uint32(Q) >> 4)
	goto bi
bj:
	es = *(*int32)(unsafe.Add(a, uint32(bX)))
	a2 = es
	goto bk
bl:
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = ew
	goto bm
bn:
	a5 = 0
	goto bo
X:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16995908, ap)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = ap
		j = al
		k = a6
		l = am
		n = aY
		o = aZ
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = 16
	b2 = y + b1
	eC = m.G0
	a7 = eC - b1
	m.G0 = a7
	m.StepsLeft = b - 1
	b3 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b3
	eD = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.StepsLeft = b - 1
	b4 = Fn10708(m, eD)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto bp
	}
	b5 = 0
bq:
	m.G0 = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(b2))) = b5
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G0
	b6 = 16
	a8 = eI - b6
	m.G0 = a8
	m.StepsLeft = b - 1
	b7 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b7
	eJ = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	m.G0 = a8 + b6
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b9 = y + 8
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	eK = base.B2i32(b8 == V)
	if b8 == V {
		goto br
	}
	ca = V
bs:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	aq = V
	r = eH
	B = base.B2i32(V == 0)
	C = eK
	goto ab
bp:
	eE = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+32)))
	b5 = eF
	goto bq
br:
	ca = e
	goto bs
ac:
	if B != 0 {
		bh = t
		bi = e
		bj = aq
		goto ap
	}
	if C == 0 {
		bk = t
		co = e
		aw = aq
		goto av
	}
	ar = base.B2i32(e == 0)
	goto ad
ae:
	if ar != 0 {
		W = ar
		goto e
	}
	a9 = e & 3
	if a9 != 0 {
		W = a9
		goto e
	}
	ba = a9
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5526(m, t, e)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = t
		j = e
		k = ba
		l = r
		n = B
		o = C
		p = 7
		goto a
	}
	goto ah
ai:
	eQ = base.B2i32(r == -1)
	if r == -1 {
		cp = eQ
		cq = e
		cr = W
		goto aB
	}
	as = base.B2i32(r+1073741824 < 0)
	goto aj
ak:
	cb = 1
	cc = r << (uint(cb) % 32)
	cn = cc
	bg = cc | cb
	goto an
al:
	bb = 0
	eT = m.G1
	if eT == 2 {
		goto bt
	}
	X = r
	cd = bb
	ce = bb
bu:
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	cf = bb
bw:
	e8 = m.G1
	if e8 == 0 {
		goto bx
	}
	at = cd
	au = ce
by:
	fa = m.G1
	ch = 0
	if base.B2i32(fa == ch)|base.B2i32(cf == ch) != 0 {
		goto bz
	}
	D = at
bA:
	fd = m.G1
	if fd == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fo = m.G1
	if fo == 1 {
		i = as
		j = e
		k = W
		l = r
		n = B
		o = C
		p = 8
		goto a
	}
	cm = cl
	goto am
bt:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bc)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	X = eY
	cd = eZ
	ce = e0
	goto bu
bC:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = au
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	cl = 0
	goto j
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	cf = e7
	goto bw
bx:
	cg = X >> 31
	e9 = *(*int32)(unsafe.Add(a, _consts[9]))
	at = e9
	au = cg ^ X - cg
	goto by
bz:
	bd = 1
	m.StepsLeft = b - 1
	fb = Fn4097(m, at, bd, bd)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == bd {
		goto bC
	}
	D = fb
	goto bA
bB:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if be&16384 != 0 {
		goto bD
	}
	fe = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = au
	cj = be
	ck = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ck
	if X < 0 {
		goto bF
	}
bG:
	cl = D
	goto j
bD:
	ci = be&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	cj = ci
	ck = au
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(D))) = cj & -8193
	goto bG
ao:
	m.G0 = d - -64
	m.StepsLeft = b
	return bg
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	fr = *(*int32)(unsafe.Add(a, _consts[32]))
	av = fr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16872916, d)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		i = av
		j = bi
		k = bj
		l = r
		n = B
		o = C
		p = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	fw = *(*int32)(unsafe.Add(a, _consts[32]))
	ax = fw
	ay = d + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4959(m, ax, 16995792, ay)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = ax
		j = ay
		k = aw
		l = r
		n = B
		o = C
		p = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fB = *(*int32)(unsafe.Add(a, _consts[61]))
	bl = fB
	goto aD
aE:
	fD = m.G1
	if fD == 2 {
		goto bH
	}
	az = bl
	bm = 16896288
bI:
	fK = m.G1
	if fK == 2 {
		goto bJ
	}
	bn = 0
bK:
	fR = m.G1
	ct = 0
	if base.B2i32(fR == ct)|base.B2i32(bn == ct) != 0 {
		goto bL
	}
	bo = az
bM:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(bn == 1) != 0 {
		goto bN
	}
bO:
	fW = m.G1
	if fW == 0 {
		goto bP
	}
bQ:
	f6 = m.G1
	if f6 == 1 {
		i = bl
		j = cq
		k = cr
		l = r
		n = B
		o = C
		p = 11
		goto a
	}
	goto aF
bH:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(cs)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	az = fI
	bm = fJ
	goto bI
k:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cw
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bm
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 8
	goto bQ
bJ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bn = fQ
	goto bK
bL:
	m.StepsLeft = b - 1
	fS = Fn5085(m, az, bm)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cv = az
		cw = 0
		goto k
	}
	bo = fS
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5130(m, bo)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fV = m.G1
	if fV == cu {
		cv = bo
		cw = cu
		goto k
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dI, dJ, dK, dL, dM, e, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, am, O, ba, bb, bc, bd, be, B, aD, H, w, x int32
	var y, d0, d1, d2, d3, d4, d5, d6, h, d7, b4, d8, b5, aE, d9, ea int32
	var eb, ec, ed, bf, ee, ef, eg, aF, bg, b6, eh, ei, ej, ek, el, em int32
	var en, b7, eo, ep, bh, eq, b8, b9, er, es, ca, et, eu, ev, ew, ex int32
	var ey, ez, bi, eA, eB, eC, cb, eD, bj, eE, d, eF, aG, bk, eG, U int32
	var P, V, bl, C, eH, cc, I, eI, cd, ce, cf, cg, bm, bn, an, aH int32
	var ao, bo, ap, eJ, aq, eK, eL, eM, eN, eO, ar, eP, eQ, eR, eS, eT int32
	var aI, ch, ci, cj, ck, eU, eV, eW, eX, eY, eZ, e0, aJ, e1, e2, cl int32
	var cm, cn, bp, e3, e4, as, at, au, aK, e5, co, aL, e6, cp, e7, e8 int32
	var av, e9, cq, W, cr, fa, cs, aM, fb, fc, ct, fd, X, fe, bq, ff int32
	var aN, fg, fh, br, fi, fj, cu, fk, bs, bt, bu, bv, fl, fm, fn, fo int32
	var fp, fq, aw, fr, fs, ft, cv, cw, fu, c, fv, fw, cx, fx, fy, cy int32
	var cz, fz, aO, aP, aQ, fA, fB, fC, cA, fD, cB, fE, fF, cC, aR, z int32
	var fG, cD, J, cE, K, cF, cG, cH, cI, L, D, cJ, fH, aS, cK, fI int32
	var fJ, cL, cM, fK, N, E, aT, A, F, fL, cN, fM, fN, Y, cO, fO int32
	var bw, fP, bx, by, ax, aU, fQ, fR, fS, Q, bz, fT, cP, cQ, cR, cS int32
	var cT, bA, fU, cU, fV, fW, cV, ay, bB, fX, fY, R, fZ, cW, f0, bC int32
	var f1, f2, f3, f4, f5, aV, f6, f7, f8, f9, Z, aW, bD, bE, ga, gb int32
	var gc, gd, ge, gf, gg, aX, gh, cX, gi, gj, az, gk, gl, aY, gm, cY int32
	var gn, gp, cZ, gq, aA, gr, gs, aZ, c0, gt, gu, gv, c1, c2, gw, gx int32
	var c3, c4, gy, bF, bG, bH, bI, gz, gA, gB, gC, gD, gE, a0, gF, gG int32
	var gH, c5, gI, aa, gJ, gK, gL, gM, gN, gO, c6, gP, gQ, aB, aC, gR int32
	var gS, gT, gU, gV, gW, gX, bJ, gY, c7, gZ, c8, c9, g0, g1, da, g2 int32
	var bK, g3, g4, bL, g5, g6, db, g7, g8, dc, dd, de, g9, ha, hb, hc int32
	var hd, he, df, hf, hg, hh, hi, hj, hk, dg, dh, a1, a2, hl, hm, hn int32
	var ho, a3, di, dj, dk, bM, bN, bO, bP, bQ, bR, bS, bT, bU, hp, bV int32
	var hq, hr, hs, ht, hu, dl, hv, hw, ab, dm, hx, hy, hz, hA, hB, hC int32
	var hD, bW, hE, dn, do, hF, dp, a4, dq, hG, dr, hH, hI, hJ, a5, hK int32
	var ds, dt, hL, hM, bX, hN, du, hO, hP, dv, dw, hQ, hR, hS, hT, hU int32
	var hV, dx, hW, hX, hY, hZ, h0, dy, S, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, h1, bY, h2, h3, h4, h5, h6, a6, h7, h8, h9, ia, T int32
	var a7, dz, bZ, ib, ic, id, ie, ig, ih, ii, b0, ij, ik, a8, il, dA int32
	var im, in, G, io, b1, ip, iq, dB, ir, is, dC, it, dD, dE, dF, iu int32
	var iv, iw, ix, iy, iz, a9, iA, iB, iC, b2, iD, b3, iE, iF, iG, dG int32
	var dH, iH, i, j, k, l, n, o, p, q, r, s, t, u, v, iI int32
	var iJ, iK, iL, iM, iN, f, iO, iP, iQ int32
	_, _ = g6, hm
	g = 0
	dI = m.G1
	if dI == 2 {
		goto s
	}
	am = l0
	O = l1
	ba = g
	bb = g
	bc = g
	bd = g
	be = g
	B = g
	aD = g
	H = g
	w = g
	x = g
	y = g
t:
	d0 = m.G1
	if d0 == 2 {
		goto u
	}
	h = g
v:
	d7 = m.G1
	if am != 0 {
		goto w
	}
	b4 = 1
x:
	if b4 != 0 {
		goto y
	}
	d = am
z:
	eF = m.G1
	if eF == 0 {
		goto A
	}
	aG = bc
	bk = be
B:
	eG = m.G1
	if eG|bk == 0 {
		goto C
	}
	bn = ba
	an = bb
	aH = aG
	ao = bd
	bo = bk
	ap = aD
D:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	c = bn
F:
	fv = m.G1
	if fv == 0 {
		goto G
	}
	aO = aH
	aP = bo
	aQ = H
H:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	cA = aO
J:
	fD = m.G1
	if fD == 0 {
		goto K
	}
	aR = cA
	z = B
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	J = ap
	cE = w
	K = x
N:
	cF = an
	cG = aR
	cH = ao
	cI = aP
	L = aQ
	D = cE
	cJ = y
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if fH == 0 {
		goto P
	}
	N = cF
	E = cG
	aT = cH
	A = cI
	F = cJ
Q:
	fL = m.G1
	if fL == 0 {
		goto R
	}
	ax = N
	aU = aT
S:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
U:
	fS = m.G1
	if fS == 0 {
		ay = ax
		bB = aU
		goto h
	}
	Q = ax
	bz = aU
i:
	fT = m.G1
	if fT == 0 {
		goto V
	}
	bA = bz
W:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
	cV = bA
Y:
	ay = Q
	bB = cV
h:
	fX = m.G1
	if fX == 0 {
		goto Z
	}
	R = bB
aa:
	fZ = m.G1
	if R != 0 {
		goto ab
	}
	cW = 1
ac:
	if cW != 0 {
		goto ad
	}
	a1 = ay
	a2 = L
ae:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	ho = m.G1
	if ho == 0 {
		goto ah
	}
	dj = E
	dk = D
ai:
	bM = a1
	bN = dj
	bO = R
	bP = A
	bQ = J
	bR = a2
	bS = dk
	bT = K
	bU = F
aj:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(h == 8) != 0 {
		goto ak
	}
al:
	h0 = m.G1
	if c != 0 {
		goto am
	}
	dy = 1
an:
	if dy == 0 {
		dH = c
		goto ao
	}
	S = c
	ac = bM
	ad = bN
	ae = bO
	af = bP
	ag = z
	ah = bQ
	ai = bR
	aj = bS
	ak = bT
	al = bU
b:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(h == 9) != 0 {
		goto ap
	}
	b3 = d
aq:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 10) != 0 {
		goto ar
	}
	dG = S
as:
	dH = dG
ao:
	iH = m.G1
	if iH == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 52
	dM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = dN
	O = dZ
	ba = dO
	bb = dQ
	bc = dP
	bd = dR
	be = dS
	B = dT
	aD = dU
	H = dV
	w = dW
	x = dX
	y = dY
	goto t
a:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = v
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 52
	m.StepsLeft = b
	return 0
u:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	h = d6
	goto v
w:
	b4 = d7
	goto x
y:
	d8 = m.G1
	b5 = 0
	if base.B2i32(d8 == b5)|base.B2i32(h == b5) != 0 {
		goto au
	}
	bj = am
av:
	eE = m.G1
	if eE == 0 {
		goto aw
	}
	d = bj
	goto z
au:
	aE = 0
	d9 = m.G1
	if d9 == 2 {
		goto ax
	}
	aF = aE
	bg = aE
	b6 = aE
ay:
	eh = m.G1
	if eh == 2 {
		goto az
	}
	b7 = aE
aA:
	eo = m.G1
	if eo == 0 {
		goto aB
	}
	bh = b6
aC:
	eq = m.G1
	b8 = 0
	if base.B2i32(eq == b8)|base.B2i32(b7 == b8) != 0 {
		goto aD
	}
	ca = aF
aE:
	et = m.G1
	if et == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		i = am
		j = ba
		k = bb
		l = bc
		n = bd
		o = be
		p = B
		q = aD
		r = H
		s = w
		t = x
		u = y
		v = 0
		goto a
	}
	bj = cb
	goto av
ax:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(bf)))
	ef = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aF = ee
	bg = ef
	b6 = eg
	goto ay
aG:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b9
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aF
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	cb = 0
	goto j
az:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b7 = en
	goto aA
aB:
	ep = *(*int32)(unsafe.Add(a, _consts[36]))
	bh = ep
	goto aC
aD:
	b9 = 0
	m.StepsLeft = b - 1
	er = Fn9419(m, bh, aF, bg, b9)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto aG
	}
	ca = er
	goto aE
aF:
	cb = ca
	goto j
aw:
	m.StepsLeft = b
	return bj
A:
	aG = d
	bk = base.B2i32(d <= 0)
	goto B
C:
	U = aG
	P = O
	V = aG
	bl = aD
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	eH = base.B2i32(C == 0)
	if C == 0 {
		S = eH
		ac = C
		ad = U
		ae = P
		af = V
		ag = B
		ah = bl
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	cc = C & 3
	if cc != 0 {
		S = cc
		ac = C
		ad = U
		ae = P
		af = V
		ag = B
		ah = bl
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	eI = base.B2i32(I&31 != 5)
	if I&31 != 5 {
		S = eI
		ac = C
		ad = U
		ae = P
		af = V
		ag = B
		ah = I
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	cd = base.B2i32(12582911 < uint32(I&532676608))
	if 12582911 < uint32(I&532676608) {
		S = cd
		ac = C
		ad = U
		ae = P
		af = V
		ag = B
		ah = I
		ai = H
		aj = w
		ak = x
		al = y
		goto b
	}
	ce = P + 4
	cf = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cg = cf + U
	bm = V - 1
	if bm != 0 {
		U = cg
		P = ce
		V = bm
		bl = I
		goto aH
	}
	bn = cd
	an = cf
	aH = cg
	ao = ce
	bo = bm
	ap = I
	goto D
E:
	aq = 0
	eK = m.G1
	if eK == 2 {
		goto aI
	}
	aI = aH
	ch = aq
	ci = aq
	cj = aq
	ck = aq
aJ:
	eU = m.G1
	if eU == 2 {
		goto aK
	}
	aJ = aq
aL:
	e1 = m.G1
	if e1 == 0 {
		goto aM
	}
	as = ch
	at = ci
	au = cj
	aK = ck
aN:
	e5 = m.G1
	if e5 == 0 {
		goto aO
	}
	aL = aI
aP:
	e6 = m.G1
	cp = 0
	if base.B2i32(e6 == cp)|base.B2i32(aJ == cp) != 0 {
		goto aQ
	}
	av = as
aR:
	e9 = m.G1
	if e9 == 0 {
		goto aS
	}
	W = aL
	cr = av
aT:
	fa = m.G1
	if fa == 0 {
		goto aU
	}
	aM = cr
aV:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(aJ == 1) != 0 {
		goto aW
	}
	X = aM
aX:
	fe = m.G1
	if fe == 0 {
		goto aY
	}
	bq = at
aZ:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aJ == 2) != 0 {
		goto a0
	}
	br = W
a1:
	fi = m.G1
	if fi == 0 {
		goto a2
	}
a3:
	cu = X
a4:
	fk = m.G1
	if fk == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cw = 1
	fu = m.G1
	if fu == cw {
		i = d
		j = bn
		k = an
		l = aH
		n = ao
		o = bo
		p = B
		q = ap
		r = H
		s = w
		t = x
		u = y
		v = cw
		goto a
	}
	c = cv
	goto F
aI:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aI = eP
	ch = eT
	ci = eQ
	cj = eR
	ck = eS
	goto aJ
c:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bv
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bs
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = aK
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	cv = 0
	goto k
aK:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aJ = e0
	goto aL
aM:
	e2 = m.G0
	cl = e2 - 16
	m.G0 = cl
	cm = aI + 17
	cn = 24
	if uint32(cn) < uint32(cm) {
		goto a6
	}
	bp = cn
a7:
	m.StepsLeft = b - 1
	e3 = Fn5675(m, bp)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, _consts[36]))
	as = base.B2i32(e3 == 0)
	at = bp
	au = cl
	aK = e4
	goto aN
a6:
	bp = cm
	goto a7
aO:
	if as != 0 {
		W = aI
		cr = as
		goto aT
	}
	m.StepsLeft = b - 1
	co = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = co
	aL = co
	goto aP
aQ:
	m.StepsLeft = b - 1
	e7 = Fn5521(m, aL, aK, 5, at)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		bs = aL
		bt = as
		bu = at
		bv = 0
		goto c
	}
	av = e7
	goto aR
aS:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(av+16))) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(av+12))) = cq
	cu = av
	goto a4
aU:
	m.StepsLeft = b - 1
	cs = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cs
	aM = cs
	goto aV
aW:
	m.StepsLeft = b - 1
	fc = Fn5521(m, aM, aK, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ct = 1
	fd = m.G1
	if fd == ct {
		bs = W
		bt = aM
		bu = at
		bv = ct
		goto c
	}
	X = fc
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(X+20))) = W
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 0
	bq = X + 16
	goto aZ
a0:
	aN = 1
	m.StepsLeft = b - 1
	fg = Fn5723(m, aN, W, aN, aN)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == aN {
		bs = W
		bt = X
		bu = bq
		bv = 2
		goto c
	}
	br = fg
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(fj)
	goto a3
a5:
	m.G0 = au + 16
	cv = cu
	goto k
G:
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = fw & -532676609
	fx = *(*int32)(unsafe.Add(a, uint32(O)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cy = 22
	cz = int32(uint32(fy)>>(uint(cy)%32)) & 127
	*(*int32)(unsafe.Add(a, uint32(c))) = cx | cz<<(uint(cy)%32)
	fz = *(*int32)(unsafe.Add(a, uint32(O)))
	aO = fz
	aP = cx
	aQ = cz
	goto H
I:
	m.StepsLeft = b - 1
	fB = Fn9521(m, c, aO)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		i = d
		j = c
		k = an
		l = aO
		n = ao
		o = aP
		p = B
		q = ap
		r = aQ
		s = w
		t = x
		u = y
		v = 2
		goto a
	}
	cA = fB
	goto J
K:
	cB = c + 16
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fE&32 != 0 {
		goto a8
	}
	cC = cB
a9:
	aR = base.B2i32(d < 2)
	z = cC
	goto L
a8:
	fF = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = fF
	goto a9
M:
	if aR != 0 {
		bM = an
		bN = aR
		bO = ao
		bP = aP
		bQ = ap
		bR = aQ
		bS = w
		bT = x
		bU = y
		goto aj
	}
	cD = 1
	J = z - cD
	cE = cD
	K = c + 12
	goto N
P:
	aS = *(*int32)(unsafe.Add(a, uint32(D<<2+O)))
	cK = aS + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if fI&32 != 0 {
		goto ba
	}
	cL = cK
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	N = fK
	E = aS
	aT = base.B2i32(cM <= 0)
	A = cL
	F = cM
	goto Q
ba:
	fJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = fJ
	goto bb
R:
	if aT != 0 {
		Q = N
		bz = aT
		goto i
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	fM = base.B2i32(cN != 47)
	if cN != 47 {
		Q = N
		bz = fM
		goto i
	}
	fN = base.B2i32(N <= 0)
	if N <= 0 {
		bx = N
		by = fN
		goto l
	}
	Y = N
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+J))))
	fO = base.B2i32(cO != 47)
	if cO != 47 {
		bx = Y
		by = fO
		goto l
	}
	bw = 1
	fP = base.B2i32(bw < Y)
	if bw < Y {
		Y = Y - bw
		goto bc
	}
	bx = 0
	by = fP
l:
	ax = bx
	aU = by
	goto S
T:
	m.StepsLeft = b - 1
	Fn9429(m, c, ax)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = d
		j = c
		k = ax
		l = E
		n = aU
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 3
		goto a
	}
	goto U
V:
	cP = 0
	cQ = base.B2i32(Q <= cP)
	if cQ == cP {
		goto bd
	}
	cT = cQ
be:
	bA = cT
	goto W
bd:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Q+z-1))))
	cS = base.B2i32(cR == 47)
	if cR == 47 {
		ay = Q
		bB = cS
		goto h
	}
	cT = cS
	goto be
X:
	cU = 1
	m.StepsLeft = b - 1
	fV = Fn9433(m, c, 16953678, cU)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cU {
		i = d
		j = c
		k = Q
		l = E
		n = bA
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 4
		goto a
	}
	cV = fV
	goto Y
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(E)))
	R = base.B2i32(L == int32(uint32(fY)>>22)&127)
	goto aa
ab:
	cW = fZ
	goto ac
ad:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 5) != 0 {
		goto bf
	}
	aa = ay
bg:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 6) != 0 {
		goto bh
	}
bi:
	hj = m.G1
	if hj != 0 {
		goto bj
	}
	if aa == 0 {
		goto bk
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	dg = hk & 16777215
bl:
	dh = dg
bm:
	a1 = aa
	a2 = dh
	goto ae
bf:
	bC = 0
	f1 = m.G1
	if f1 == 2 {
		goto bn
	}
	Z = c
	aW = E
	bD = bC
	bE = bC
bo:
	ga = m.G1
	if ga == 2 {
		goto bp
	}
	aX = bC
bq:
	gh = m.G1
	cX = 0
	if base.B2i32(gh == cX)|base.B2i32(aX == cX) != 0 {
		goto br
	}
	az = bD
bs:
	gk = m.G1
	if gk == 0 {
		goto bt
	}
	aY = bE
bu:
	gm = m.G1
	cY = 0
	if aY&base.B2i32(gm == cY) == cY {
		goto bv
	}
	c4 = az
bw:
	gy = m.G1
	if gy == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gI = m.G1
	if gI == 1 {
		i = d
		j = c
		k = ay
		l = E
		n = R
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 5
		goto a
	}
	aa = c5
	goto bg
bn:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 16
	f5 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	f7 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Z = f6
	aW = f9
	bD = f7
	bE = f8
	goto bo
d:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bI
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bF
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bH
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	c5 = 0
	goto m
bp:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	aX = gg
	goto bq
br:
	m.StepsLeft = b - 1
	gi = Fn4519(m, Z, aW)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bF = Z
		bG = bD
		bH = bE
		bI = 0
		goto d
	}
	az = gi
	goto bs
bt:
	m.StepsLeft = b - 1
	gl = Fn4480(m, az)
	a = m.M
	b = m.StepsLeft
	aY = base.B2i32(gl != 2)
	goto bu
bv:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aX == 1) != 0 {
		goto by
	}
	aA = Z
bz:
	gr = m.G1
	gs = m.G1
	if gs != 0 {
		goto bA
	}
	aZ = base.B2i32(aA != 2)
bB:
	if aZ != 0 {
		goto bC
	}
	c0 = 1
bD:
	if c0 != 0 {
		goto bE
	}
	c2 = aA
bF:
	gw = m.G1
	if gw != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	gx = Fn4491(m, c2)
	a = m.M
	b = m.StepsLeft
	c3 = gx
bH:
	c4 = c3
	goto bw
by:
	m.StepsLeft = b - 1
	gp = Fn4484(m, Z)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gq = m.G1
	if gq == cZ {
		bF = Z
		bG = az
		bH = aY
		bI = cZ
		goto d
	}
	aA = gp
	goto bz
bA:
	aZ = az
	goto bB
bC:
	c0 = gr
	goto bD
bE:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aX == 2) != 0 {
		goto bI
	}
	c1 = aA
bJ:
	c2 = c1
	goto bF
bI:
	m.StepsLeft = b - 1
	gu = Fn4484(m, aW)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		bF = aA
		bG = aZ
		bH = aY
		bI = 2
		goto d
	}
	c1 = gu
	goto bJ
bG:
	c3 = aZ
	goto bH
bx:
	c5 = c4
	goto m
bh:
	gK = m.G1
	if gK == 2 {
		goto bK
	}
	aB = c
	aC = aa
bL:
	gR = m.G1
	if gR == 2 {
		goto bM
	}
	bJ = 0
bN:
	gY = m.G1
	if aC != 0 {
		goto bO
	}
	c7 = 1
bP:
	if c7 != 0 {
		goto bQ
	}
	bK = aB
bR:
	g3 = m.G1
	if g3 == 0 {
		goto bS
	}
	bL = aC
bT:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bJ == 1) != 0 {
		goto bU
	}
bV:
	g8 = m.G1
	if g8 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hi = m.G1
	if hi == 1 {
		i = d
		j = c
		k = aa
		l = E
		n = R
		o = A
		p = z
		q = J
		r = L
		s = D
		t = K
		u = F
		v = 6
		goto a
	}
	goto bi
bK:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(c6)))
	gQ = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aB = gP
	aC = gQ
	goto bL
n:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = de
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	goto e
bM:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bJ = gX
	goto bN
bO:
	c7 = gY
	goto bP
bQ:
	gZ = m.G1
	c8 = 0
	if base.B2i32(gZ == c8)|base.B2i32(bJ == c8) != 0 {
		goto bW
	}
	da = aB
bX:
	g2 = m.G1
	if g2 == 0 {
		goto e
	}
	bK = da
	goto bR
bW:
	c9 = 0
	m.StepsLeft = b - 1
	g0 = Fn4516(m, aB, c9)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		dc = aB
		dd = aC
		de = c9
		goto n
	}
	da = g0
	goto bX
bS:
	g4 = *(*int32)(unsafe.Add(a, uint32(aC+68)))
	bL = g4 & 16777215
	goto bT
bU:
	m.StepsLeft = b - 1
	g6 = Fn4516(m, bK, bL)
	a = m.M
	b = m.StepsLeft
	db = 1
	g7 = m.G1
	if g7 == db {
		dc = bK
		dd = bL
		de = db
		goto n
	}
	goto bV
bj:
	dh = L
	goto bm
bk:
	dg = 0
	goto bl
af:
	m.StepsLeft = b - 1
	hm = Fn9433(m, c, A, F)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = d
		j = c
		k = a1
		l = E
		n = R
		o = A
		p = z
		q = J
		r = a2
		s = D
		t = K
		u = F
		v = 7
		goto a
	}
	goto ag
ah:
	a3 = D + 1
	di = base.B2i32(a3 != d)
	if a3 != d {
		cF = a1
		cG = di
		cH = R
		cI = A
		L = a2
		D = a3
		cJ = F
		goto O
	}
	dj = di
	dk = a3
	goto ai
ak:
	bV = 0
	hq = m.G1
	if hq == 2 {
		goto bY
	}
	ab = c
	dm = bV
bZ:
	hx = m.G1
	if hx == 2 {
		goto b0
	}
	bW = bV
b1:
	hE = m.G1
	if hE == 0 {
		goto b2
	}
	a4 = dm
	dq = bV
b3:
	hG = m.G1
	if hG == 0 {
		goto b4
	}
	a5 = ab
b5:
	hK = m.G1
	ds = 0
	if base.B2i32(hK == ds)|base.B2i32(bW == ds) != 0 {
		goto b6
	}
b7:
	hM = m.G1
	if hM == 0 {
		goto b8
	}
	bX = a5
b9:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(bW == 1) != 0 {
		goto ca
	}
o:
	hP = m.G1
	if hP == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hZ = m.G1
	if hZ == 1 {
		i = d
		j = c
		k = bM
		l = bN
		n = bO
		o = bP
		p = z
		q = bQ
		r = bR
		s = bS
		t = bT
		u = bU
		v = 8
		goto a
	}
	goto al
bY:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(dl)))
	hw = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ab = hv
	dm = hw
	goto bZ
q:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = dw
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dv
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = a4
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 8
	goto p
b0:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bW = hD
	goto b1
b2:
	dn = ab + 16
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if do&8192 != 0 {
		goto cb
	}
	dp = dn
cc:
	a4 = dp
	dq = base.B2i32(12582911 < uint32(do&532676608))
	goto b3
cb:
	hF = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = hF
	goto cc
b4:
	if dq != 0 {
		bX = ab
		goto b9
	}
	if a4 != 0 {
		goto cd
	}
ce:
	hJ = *(*int32)(unsafe.Add(a, _consts[34]))
	a5 = hJ
	goto b5
cd:
	dr = 0
	hH = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	m.StepsLeft = b - 1
	hI = Fn12558(m, a4, dr, hH)
	a = m.M
	b = m.StepsLeft
	if hI == dr {
		goto o
	}
	goto ce
b6:
	dt = 0
	m.StepsLeft = b - 1
	Fn4959(m, a5, 16868703, dt)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		dv = a5
		dw = dt
		goto q
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	Fn9491(m, bX)
	a = m.M
	b = m.StepsLeft
	du = 1
	hO = m.G1
	if hO == du {
		dv = bX
		dw = du
		goto q
	}
	goto o
am:
	dy = h0
	goto an
ap:
	bY = 0
	h2 = m.G1
	if h2 == 2 {
		goto cf
	}
	T = d
	a7 = O
	dz = bY
	bZ = bY
cg:
	ib = m.G1
	if ib == 2 {
		goto ch
	}
	b0 = bY
ci:
	ij = m.G1
	if ij == 0 {
		goto cj
	}
	a8 = dz
ck:
	il = m.G1
	dA = 0
	if base.B2i32(il == dA)|base.B2i32(b0 == dA) != 0 {
		goto cl
	}
	G = a8
cm:
	io = m.G1
	if io != 0 {
		goto cn
	}
	b1 = base.B2i32(T <= 0)
co:
	ip = m.G1
	if ip == 0 {
		goto cp
	}
cq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(b0 == 1) != 0 {
		goto cr
	}
cs:
	is = m.G1
	if is == 0 {
		goto ct
	}
f:
	it = m.G1
	if it == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iD = m.G1
	if iD == 1 {
		i = d
		j = S
		k = ac
		l = ad
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 9
		goto a
	}
	b3 = b2
	goto aq
cf:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	T = h7
	a7 = ia
	dz = h8
	bZ = h9
	goto cg
r:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = dF
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = T
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dE
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 16
	b2 = 0
	goto g
ch:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	b0 = ii
	goto ci
cj:
	ik = *(*int32)(unsafe.Add(a, _consts[62]))
	a8 = ik
	goto ck
cl:
	m.StepsLeft = b - 1
	im = Fn3887(m, a8, T)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		dD = a8
		dE = bZ
		dF = 0
		goto r
	}
	G = im
	goto cm
cn:
	b1 = bZ
	goto co
cp:
	if b1 != 0 {
		goto f
	}
	if a7 == 0 {
		goto f
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3891(m, G, 0, T, a7, G)
	a = m.M
	b = m.StepsLeft
	dB = 1
	ir = m.G1
	if ir == dB {
		dD = G
		dE = b1
		dF = dB
		goto r
	}
	goto cs
ct:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if dC&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(G+12))) = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dC&-4161537 | T<<15
	b2 = G
	goto g
cu:
	b2 = G
	goto g
ar:
	m.StepsLeft = b - 1
	iF = Fn5492(m, b3)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		i = b3
		j = S
		k = ac
		l = ad
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 10
		goto a
	}
	dG = iF
	goto as
at:
	m.StepsLeft = b
	return dH
}
func Fn5691(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ai, aj, ak, al, am, n, an, ao, ap, G, H, I, aq, ar, as int32
	var at, au, av, aw, c, ax, ay, x, y, J, z, K, az, r, aA, o int32
	var aB, aC, L, aD, aE, aF, aG, N, aH, O, P, aI, Q, R, A, s int32
	var B, aJ, S, T, aK, aL, C, aM, aN, U, aO, D, aP, aQ, aR, t int32
	var aS, aT, aU, aV, aW, k, aX, aY, aZ, a0, a1, a2, a3, V, a4, a5 int32
	var W, a6, a7, X, a8, a9, ba, bb, E, bc, Y, Z, aa, ab, F, bd int32
	var be, bf, ac, bg, ad, u, bh, bi, bj, bk, bl, v, bm, ae, bn, bo int32
	var bp, bq, br, bs, bt, d, e, bu, bv, bw, bx, by, bz, p, bA, bB int32
	var bC int32
	var af, bD, bE, l, j, bF, w, bG, bH, h, i, ag, ah, f, g float64
	_ = bp
	q = 0
	af = float64(0)
	ai = m.G1
	if ai == 2 {
		goto c
	}
	G = q
	H = q
	l = af
	I = q
	j = af
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = q
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	A = G
	s = H
	B = I
h:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(c == S) != 0 {
		goto i
	}
	C = A
j:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(c == 1) != 0 {
		goto k
	}
	D = C
l:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(c == 2) != 0 {
		goto m
	}
	t = D
n:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(c == 3) != 0 {
		goto o
	}
p:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 4) != 0 {
		goto q
	}
	k = t
r:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(c == 5) != 0 {
		goto s
	}
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	w = l
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(c == 6) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	h = w
	i = j
z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(c == 7) != 0 {
		goto A
	}
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(c == 8) != 0 {
		goto C
	}
D:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(c == 9) != 0 {
		goto E
	}
F:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(c == 10) != 0 {
		goto G
	}
	E = k
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	F = E
J:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(c == 11) != 0 {
		goto K
	}
	ac = F
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	u = ac
N:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(c == 12) != 0 {
		goto O
	}
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(c == 13) != 0 {
		goto Q
	}
	v = u
R:
	bm = m.G1
	if v != 0 {
		goto S
	}
	ae = 1
T:
	if ae == 0 {
		goto U
	}
V:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(c == 14) != 0 {
		goto W
	}
X:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(c == 15) != 0 {
		goto Y
	}
Z:
	bt = m.G1
	if bt == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bE = *(*float64)(unsafe.Add(a, uint32(n)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = an
	H = ap
	l = bD
	I = ao
	j = bE
	goto d
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = e
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*float64)(unsafe.Add(a, uint32(p)+20)) = g
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 28
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	c = aw
	goto f
g:
	ay = m.G0
	x = ay - 16
	m.G0 = x
	y = 0
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	if J == y {
		goto ac
	}
	r = J
ad:
	if r != 0 {
		goto ae
	}
af:
	o = r
b:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aB == 1 {
		goto ag
	}
ah:
	if o == 0 {
		goto ai
	}
	N = o + 328
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aH
ak:
	Q = o
	R = O
al:
	A = Q
	s = R
	B = x
	goto h
am:
	P = r + 328
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	R = aI
	goto al
ac:
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = z
	if z == 0 {
		o = y
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if K == 0 {
		o = y
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(K+12)))
	r = az
	goto ad
ae:
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	if aA == 0 {
		goto am
	}
	goto af
ag:
	aC = *(*int32)(unsafe.Add(a, _consts[66]))
	L = aC + 616
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if aD != 0 {
		N = L
		goto aj
	}
	goto ah
ai:
	aE = *(*int32)(unsafe.Add(a, _consts[66]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	O = aG
	goto ak
i:
	T = 0
	m.StepsLeft = b - 1
	aK = Fn5692(m, 16918823, 20082480, T)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		d = A
		f = l
		g = j
		e = T
		goto a
	}
	C = aK
	goto j
k:
	m.StepsLeft = b - 1
	aN = Fn5692(m, 16920246, 20082472, 511)
	a = m.M
	b = m.StepsLeft
	U = 1
	aO = m.G1
	if aO == U {
		d = C
		f = l
		g = j
		e = U
		goto a
	}
	D = aN
	goto l
m:
	m.StepsLeft = b - 1
	aQ = Fn5692(m, 16920215, 20082476, 511)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		d = D
		f = l
		g = j
		e = 2
		goto a
	}
	t = aQ
	goto n
o:
	m.StepsLeft = b - 1
	Fn5693(m, 16921369, 20082488, float64(1), float64(0), 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		d = t
		f = l
		g = j
		e = 3
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	aV = Fn5692(m, 16920185, 20082496, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = t
		f = l
		g = j
		e = 4
		goto a
	}
	k = aV
	goto r
s:
	m.StepsLeft = b - 1
	Fn5693(m, 16923834, 20082504, float64(0), float64(1), 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		d = k
		f = l
		g = j
		e = 5
		goto a
	}
	goto t
u:
	bF = *(*float64)(unsafe.Add(a, _consts[68]))
	w = bF
	goto v
w:
	m.StepsLeft = b - 1
	Fn5693(m, 16923741, 20082520, w, float64(1), 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		d = k
		f = w
		g = j
		e = 6
		goto a
	}
	goto x
y:
	bG = *(*float64)(unsafe.Add(a, _consts[68]))
	bH = *(*float64)(unsafe.Add(a, _consts[69]))
	h = bH
	i = bG
	goto z
A:
	V = 1
	m.StepsLeft = b - 1
	Fn5693(m, 16923868, 20082512, i, h, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == V {
		d = k
		f = h
		g = i
		e = 7
		goto a
	}
	goto B
C:
	ag = float64(0)
	W = 1
	m.StepsLeft = b - 1
	Fn5693(m, 16921260, 20082536, ag, ag, W)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == W {
		d = k
		f = h
		g = i
		e = 8
		goto a
	}
	goto D
E:
	ah = float64(0)
	X = 1
	m.StepsLeft = b - 1
	Fn5693(m, 16923775, 20082528, ah, ah, X)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == X {
		d = k
		f = h
		g = i
		e = 9
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	ba = Fn5692(m, 16917804, 20082544, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		d = k
		f = h
		g = i
		e = 10
		goto a
	}
	E = ba
	goto H
I:
	Y = 0
	Z = base.B2i32(E == Y)
	if Z == Y {
		goto an
	}
	ab = Z
ao:
	F = ab
	goto J
an:
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aa
	ab = aa
	goto ao
K:
	m.StepsLeft = b - 1
	be = Fn5692(m, 16915326, 20082548, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		d = F
		f = h
		g = i
		e = 11
		goto a
	}
	ac = be
	goto L
M:
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
	if ad == 0 {
		goto ap
	}
aq:
	u = ad
	goto N
ap:
	*(*int32)(unsafe.Add(a, _consts[71])) = -1
	goto aq
O:
	m.StepsLeft = b - 1
	Fn5693(m, 16921296, 20082552, float64(1), float64(0), 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		d = u
		f = h
		g = i
		e = 12
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	bk = Fn5692(m, 16917825, 20082560, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		d = u
		f = h
		g = i
		e = 13
		goto a
	}
	v = bk
	goto R
S:
	ae = bm
	goto T
U:
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(s+812))) = bn
	goto V
W:
	m.StepsLeft = b - 1
	bp = Fn5692(m, 16915351, 20082564, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		d = v
		f = h
		g = i
		e = 14
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5693(m, 16921331, 20082568, float64(1), float64(0), 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		d = v
		f = h
		g = i
		e = 15
		goto a
	}
	goto Z
aa:
	m.G0 = B + 16
	goto ab
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cU, cV, cW, cX, cY, d, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, I, ab, ac, bw, bx, aQ, ad, aR, aS, ae, af, da, db, dc int32
	var dd, de, df, dg, n, dh, di, by, J, c, dj, bz, K, dk, dl, dm int32
	var dn, do, dp, dq, o, dr, ds, dt, du, dv, dw, dx, dy, bA, dz, dA int32
	var bB, aT, dB, aU, bC, aV, aW, dC, bD, dD, bE, L, dE, dF, dG, dH int32
	var dI, bF, dJ, dK, dL, dM, dN, aX, dO, e, dP, aY, dQ, bG, dR, ag int32
	var aZ, ah, dS, a0, dT, dU, dV, dW, dX, N, dY, dZ, d0, d1, O, ai int32
	var a1, bH, d2, d3, d4, d5, d6, d7, d8, bI, d9, ea, s, p, eb, bJ int32
	var bK, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, P, en, eo, ep int32
	var bL, bM, eq, bN, er, Q, es, bO, bP, bQ, bR, aj, ak, al, bS, bT int32
	var bU, q, t, R, h, S, f, bV, r, bW, et, bX, l, am, eu, bY int32
	var an, u, ev, ew, bZ, b0, b1, b2, ex, a2, ey, b3, ez, ao, a3, ap int32
	var eA, b4, eB, eC, eD, eE, eF, aq, eG, eH, eI, eJ, a4, a5, T, b5 int32
	var eK, eL, eM, eN, eO, eP, eQ, b6, eR, eS, a6, a7, eT, b7, eU, eV int32
	var b8, eW, eX, eY, eZ, e0, e1, e2, ar, e3, e4, e5, b9, e6, ca, e7 int32
	var U, as, cb, e8, at, e9, cc, cd, au, V, av, fa, ce, cf, fb, cg int32
	var ch, ci, cj, fc, a8, fd, fe, aw, ax, ay, a9, ff, ck, fg, fh, fi int32
	var fj, fk, az, fl, fm, fn, fo, ba, bb, W, cl, fp, fq, fr, fs, ft int32
	var fu, fv, cm, fw, fx, bc, bd, fy, cn, fz, fA, co, fB, fC, fD, fE int32
	var fF, fG, fH, aA, fI, fJ, fK, cp, fL, cq, fM, cr, cs, ct, cu, fN int32
	var cv, v, w, cw, i, cx, aB, fO, fP, cy, cz, cA, cB, fQ, be, fR int32
	var X, aC, fS, cC, aD, bf, fT, fU, fV, aE, aF, fW, cD, fX, fY, fZ int32
	var f0, f1, aG, f2, f3, f4, f5, bg, bh, Y, cE, f6, f7, f8, f9, ga int32
	var gb, gc, cF, gd, ge, bi, bj, gf, cG, gg, gh, cH, gi, gj, gk, gl int32
	var gm, gn, gp, aH, gq, gr, gs, cI, gt, cJ, cK, cL, gu, aI, Z, aJ int32
	var gv, gw, gx, aK, aL, aM, gy, cM, gz, gA, gB, gC, gD, aN, gE, gF int32
	var gG, gH, bk, bl, aa, cN, gI, gJ, gK, gL, gM, gN, gO, cO, gP, gQ int32
	var bm, bn, gR, cP, gS, gT, cQ, gU, gV, gW, gX, gY, gZ, g0, aO, g1 int32
	var g2, g3, cR, g4, cS, g5, bo, bp, bq, aP, br, bs, bt, bu, g6, j int32
	var g7, x, y, z, A, B, C, D, E, F, G, H, g8, g9, ha, hb int32
	var hc, hd, g, he, hf, hg int32
	var hh, bv, hi, cT int64
	k = 0
	cU = m.G1
	if cU == 2 {
		goto p
	}
	I = l0
	ab = l1
	ac = l2
	bw = k
	bx = k
	aQ = k
	ad = k
	aR = k
	aS = k
	ae = k
	af = k
q:
	da = m.G1
	if da == 2 {
		goto r
	}
	n = k
s:
	dh = m.G1
	if dh == 0 {
		goto t
	}
	J = bw
	c = bx
u:
	dj = m.G1
	bz = 0
	if base.B2i32(dj == bz)|base.B2i32(n == bz) != 0 {
		goto v
	}
	e = aS
w:
	dP = m.G1
	if dP != 0 {
		goto x
	}
	aY = base.B2i32(e == 0)
y:
	dQ = m.G1
	if dQ == 0 {
		goto z
	}
	ag = J
	aZ = aY
	ah = aR
A:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	bN = aZ
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	bS = ag
	bT = ad
	bU = ah
	q = ae
E:
	t = I
	R = ab
	h = ac
	S = bS
	f = bN
	bV = bT
	r = bU
	bW = af
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto G
	}
	l = bV
	am = bW
H:
	eu = m.G1
	if eu == 0 {
		goto I
	}
	an = S
	u = am
J:
	ev = m.G1
	if ev == 0 {
		goto K
	}
	ao = t
	a3 = R
	ap = an
L:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
	ca = ao
N:
	e7 = m.G1
	if e7 == 0 {
		j = ap
		goto a
	}
	U = ca
	as = a3
	cb = ap
O:
	e8 = m.G1
	if e8 != 0 {
		goto P
	}
	at = base.B2i32(r == 0)
Q:
	e9 = m.G1
	if e9 == 0 {
		goto R
	}
	au = at
	V = l
	av = r
S:
	fa = m.G1
	if fa == 0 {
		goto T
	}
	aw = U
	ax = as
	ay = au
	a9 = V
U:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	cq = aw
W:
	fM = m.G1
	if fM == 0 {
		j = ay
		goto a
	}
	cr = cq
	cs = ax
	ct = ay
	cu = a9
X:
	fN = m.G1
	if fN != 0 {
		goto Y
	}
	cv = f * q
Z:
	v = cr
	w = cs
	cw = ct
	i = cv
	cx = cu
	aB = av
aa:
	fO = m.G1
	if fO == 0 {
		goto ab
	}
	X = cw
	aC = cx
ac:
	fS = m.G1
	if fS == 0 {
		goto ad
	}
	aD = h
	bf = aC
ae:
	fT = m.G1
	if fT == 0 {
		goto af
	}
	aE = v
	aF = aD
ag:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	cJ = aE
ai:
	cK = cJ
	cL = aF
aj:
	gu = m.G1
	if gu == 0 {
		goto ak
	}
	aI = cK
	Z = cL
	aJ = bf
f:
	gv = m.G1
	if gv == 0 {
		goto al
	}
	aK = aI
	aL = w
	aM = X
am:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(n == 5) != 0 {
		goto an
	}
	cS = aK
ao:
	g5 = m.G1
	if g5 == 0 {
		j = aM
		goto a
	}
	bo = cS
	bp = aL
	bq = Z
	aP = aM
	br = i
	bs = aJ
	bt = aB
	bu = u
g:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	j = aP
a:
	g7 = m.G1
	if g7 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 44
	cY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = cZ
	ab = c9
	ac = c0
	bw = c1
	bx = c2
	aQ = c3
	ad = c4
	aR = c5
	aS = c6
	ae = c7
	af = c8
	goto q
b:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = H
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 44
	m.StepsLeft = b
	return 0
r:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	n = dg
	goto s
t:
	di = m.G0
	by = di - 80
	m.G0 = by
	J = 0
	c = by
	goto u
v:
	K = 0
	dk = m.G1
	if dk == 2 {
		goto ar
	}
	o = I
as:
	dr = m.G1
	ds = m.G1
	if ds == 2 {
		goto at
	}
	bA = K
au:
	if base.B2i32(dr == 0)|base.B2i32(bA == 0) != 0 {
		goto av
	}
aw:
	dA = m.G1
	if dA == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dO = m.G1
	if dO == 1 {
		x = I
		y = ab
		z = ac
		A = J
		B = aQ
		C = ad
		D = aR
		E = aS
		F = ae
		G = af
		H = 0
		goto b
	}
	e = aX
	goto w
ar:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	o = dq
	goto as
ay:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bF
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bF
	aX = 0
	goto d
at:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bA = dy
	goto au
av:
	m.StepsLeft = b - 1
	Fn12405(m)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto ay
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	bB = Fn12568(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == bB {
		goto az
	}
	aT = bB - o
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aT+o))))
	if dB != 0 {
		L = K
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[73]))
	if aU == 0 {
		L = K
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bC == 0 {
		L = K
		goto c
	}
	aV = bC
	aW = aU + 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dC = Fn12578(m, o, aV, aT)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto aB
	}
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bE != 0 {
		aV = bE
		aW = aW + 4
		goto aA
	}
	L = K
c:
	aX = L
	goto d
az:
	aX = 0
	goto d
aD:
	L = bD + 1
	goto c
aB:
	bD = aV + aT
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dD == 61 {
		goto aD
	}
	goto aC
x:
	aY = aQ
	goto y
z:
	if aY != 0 {
		j = J
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dR = base.B2i32(bG == 0)
	if bG == 0 {
		j = J
		goto a
	}
	ag = c + 76
	aZ = dR
	ah = 0
	goto A
B:
	a0 = 0
	dT = m.G1
	if dT == 2 {
		goto aE
	}
	O = e
	ai = ag
	a1 = a0
	bH = a0
	bv = 0
aF:
	d2 = m.G1
	if d2 == 2 {
		goto aG
	}
	bI = a0
aH:
	d9 = m.G1
	if d9 == 0 {
		goto aI
	}
	p = bH
aJ:
	eb = m.G1
	bJ = 0
	if base.B2i32(eb == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aK
	}
	cT = bv
aL:
	ed = m.G1
	if ed == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bM = 1
	eq = m.G1
	if eq == bM {
		x = I
		y = ab
		z = ac
		A = ag
		B = aZ
		C = ad
		D = ah
		E = e
		F = ae
		G = af
		H = bM
		goto b
	}
	bN = bL
	goto C
aE:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hh = *(*int64)(unsafe.Add(a, uint32(N)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dY
	ai = d1
	a1 = dZ
	bH = d0
	bv = hh
	goto aF
aN:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = bv
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bL = 0
	goto h
aG:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bI = d8
	goto aH
aI:
	ea = m.G0
	s = ea - 112
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	m.StepsLeft = b - 1
	Fn12444(m, s, 0)
	a = m.M
	b = m.StepsLeft
	p = s
	goto aJ
aK:
	bK = 1
	m.StepsLeft = b - 1
	hi = Fn12554(m, p, a1, bK, 2147483648)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bK {
		goto aN
	}
	cT = hi
	goto aL
aM:
	if ai != 0 {
		goto aO
	}
aP:
	m.G0 = p + 112
	bL = base.I32_wrap_i64(cT)
	goto h
aO:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ee + (ef - eg + O)
	goto aP
D:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bO = es - 71
	switch bO {
	case 0, 32:
		goto aQ
	default:
		aj = Q
		ak = ah
		al = 0
	case 4, 36:
		goto aR
	case 6, 38:
		goto aS
	}
e:
	bS = aj
	bT = bO
	bU = ak
	q = al
	goto E
aQ:
	bR = 1
	aj = Q + bR
	ak = bR
	al = 1073741824
	goto e
aS:
	bQ = 1
	aj = Q + bQ
	ak = bQ
	al = 1048576
	goto e
aR:
	bP = 1
	aj = Q + bP
	ak = bP
	al = 1024
	goto e
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	l = bX
	am = base.B2i32(uint32(bX-9) < 5)
	goto H
I:
	if am != 0 {
		bo = t
		bp = R
		bq = h
		aP = S
		br = f
		bs = l
		bt = r
		bu = am
		goto g
	}
	bY = base.B2i32(l == 32)
	if l == 32 {
		bo = t
		bp = R
		bq = h
		aP = S
		br = f
		bs = l
		bt = r
		bu = bY
		goto g
	}
	an = base.B2i32(l == 0)
	u = bY
	goto J
K:
	if an != 0 {
		U = t
		as = R
		cb = an
		goto O
	}
	ew = m.G0
	bZ = *(*int32)(unsafe.Add(a, _consts[63]))
	if bZ != 0 {
		a2 = bZ
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ew-16)+12)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		a2 = b1
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a2 = ex
i:
	ey = *(*int32)(unsafe.Add(a, uint32(a2+312)))
	b3 = ey & -3
	if b3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = t
		ez = *(*int32)(unsafe.Add(a, _consts[74]))
		ao = ez
		a3 = b3
		ap = 0
		goto L
	}
	j = 0
	goto a
M:
	b4 = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	a4 = ao
	a5 = 17001309
	T = c
	b5 = b4
aU:
	eK = m.G1
	if eK == 2 {
		goto aV
	}
	b6 = b4
aW:
	eR = m.G1
	if eR == 0 {
		goto aX
	}
	a7 = b5
aY:
	eT = m.G1
	b7 = 0
	if base.B2i32(eT == b7)|base.B2i32(b6 == b7) != 0 {
		goto aZ
	}
	b8 = T
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e6 = m.G1
	if e6 == 1 {
		x = ao
		y = a3
		z = h
		A = ap
		B = f
		C = l
		D = r
		E = e
		F = q
		G = u
		H = 2
		goto b
	}
	ca = b9
	goto N
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aq)))
	eH = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	a4 = eG
	a5 = eH
	T = eI
	b5 = eJ
	goto aU
a2:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a7
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	b9 = 0
	goto j
aV:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	b6 = eQ
	goto aW
aX:
	eS = m.G0
	a6 = eS - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = T
	a7 = a6
	goto aY
aZ:
	m.StepsLeft = b - 1
	eU = Fn12297(m, a4, a5, T)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a2
	}
	b8 = eU
	goto a0
a1:
	m.G0 = a7 + 16
	b9 = b8
	goto j
P:
	at = cb
	goto Q
R:
	if at != 0 {
		v = U
		w = as
		cw = at
		i = f
		cx = l
		aB = r
		goto aa
	}
	cc = 0
	cd = int32(base.Ui32(int32(2147483647)) >> (uint(base.I32_ctz(q)) % 32))
	au = cc
	V = cd
	av = base.B2i32(f < cc-cd)
	goto S
T:
	if av == 0 {
		goto a3
	}
	cf = V
a4:
	fb = m.G0
	cg = *(*int32)(unsafe.Add(a, _consts[63]))
	if cg != 0 {
		a8 = cg
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(fb-16)+12)) = ch
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	if cj == ci {
		a8 = ci
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	a8 = fc
k:
	fd = *(*int32)(unsafe.Add(a, uint32(a8+312)))
	if fd&-3 == 0 {
		j = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	fe = *(*int32)(unsafe.Add(a, _consts[74]))
	aw = fe
	ax = c + 16
	ay = 0
	a9 = cf
	goto U
a3:
	ce = base.B2i32(f <= V)
	if f <= V {
		cr = U
		cs = as
		ct = au
		cu = ce
		goto X
	}
	cf = ce
	goto a4
V:
	ck = 0
	fg = m.G1
	if fg == 2 {
		goto a5
	}
	ba = aw
	bb = 17000243
	W = ax
	cl = ck
a6:
	fp = m.G1
	if fp == 2 {
		goto a7
	}
	cm = ck
a8:
	fw = m.G1
	if fw == 0 {
		goto a9
	}
	bd = cl
ba:
	fy = m.G1
	cn = 0
	if base.B2i32(fy == cn)|base.B2i32(cm == cn) != 0 {
		goto bb
	}
	co = W
bc:
	fB = m.G1
	if fB == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fL = m.G1
	if fL == 1 {
		x = aw
		y = ax
		z = h
		A = ay
		B = f
		C = a9
		D = av
		E = e
		F = q
		G = u
		H = 3
		goto b
	}
	cq = cp
	goto W
a5:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ba = fl
	bb = fm
	W = fn
	cl = fo
	goto a6
be:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	cp = 0
	goto l
a7:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cm = fv
	goto a8
a9:
	fx = m.G0
	bc = fx - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = W
	bd = bc
	goto ba
bb:
	m.StepsLeft = b - 1
	fz = Fn12297(m, ba, bb, W)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto be
	}
	co = fz
	goto bc
bd:
	m.G0 = bd + 16
	cp = co
	goto l
Y:
	cv = f
	goto Z
ab:
	fP = m.G0
	cy = *(*int32)(unsafe.Add(a, _consts[63]))
	if cy != 0 {
		be = cy
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(fP-16)+12)) = cz
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	if cB == cA {
		be = cA
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	be = fQ
m:
	fR = *(*int32)(unsafe.Add(a, uint32(be+312)))
	X = fR & -3
	aC = base.B2i32(i <= 0)
	goto ac
ad:
	if aC != 0 {
		aI = v
		Z = h
		aJ = aC
		goto f
	}
	cC = base.B2i32(uint32(i) <= uint32(h))
	if uint32(i) <= uint32(h) {
		aI = v
		Z = h
		aJ = cC
		goto f
	}
	aD = base.B2i32(X == 0)
	bf = cC
	goto ae
af:
	if aD != 0 {
		cK = v
		cL = aD
		goto aj
	}
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fU
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	fV = *(*int32)(unsafe.Add(a, _consts[74]))
	aE = fV
	aF = c + 32
	goto ag
ah:
	cD = 0
	fX = m.G1
	if fX == 2 {
		goto bf
	}
	bg = aE
	bh = 17011241
	Y = aF
	cE = cD
bg:
	f6 = m.G1
	if f6 == 2 {
		goto bh
	}
	cF = cD
bi:
	gd = m.G1
	if gd == 0 {
		goto bj
	}
	bj = cE
bk:
	gf = m.G1
	cG = 0
	if base.B2i32(gf == cG)|base.B2i32(cF == cG) != 0 {
		goto bl
	}
	cH = Y
bm:
	gi = m.G1
	if gi == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gt = m.G1
	if gt == 1 {
		x = aE
		y = w
		z = aF
		A = X
		B = i
		C = bf
		D = aB
		E = e
		F = q
		G = u
		H = 4
		goto b
	}
	cJ = cI
	goto ai
bf:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 16
	f1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bg = f2
	bh = f3
	Y = f4
	cE = f5
	goto bg
bo:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bj
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	cI = 0
	goto n
bh:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cF = gc
	goto bi
bj:
	ge = m.G0
	bi = ge - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = Y
	bj = bi
	goto bk
bl:
	m.StepsLeft = b - 1
	gg = Fn12297(m, bg, bh, Y)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bo
	}
	cH = gg
	goto bm
bn:
	m.G0 = bj + 16
	cI = cH
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = 1
	goto a
al:
	if X != 0 {
		gw = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = gw
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = aI
		gx = *(*int32)(unsafe.Add(a, _consts[74]))
		aK = gx
		aL = c + 48
		aM = 0
		goto am
	}
	j = 0
	goto a
an:
	cM = 0
	gz = m.G1
	if gz == 2 {
		goto bp
	}
	bk = aK
	bl = 17009639
	aa = aL
	cN = cM
bq:
	gI = m.G1
	if gI == 2 {
		goto br
	}
	cO = cM
bs:
	gP = m.G1
	if gP == 0 {
		goto bt
	}
	bn = cN
bu:
	gR = m.G1
	cP = 0
	if base.B2i32(gR == cP)|base.B2i32(cO == cP) != 0 {
		goto bv
	}
	cQ = aa
bw:
	gU = m.G1
	if gU == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g4 = m.G1
	if g4 == 1 {
		x = aK
		y = aL
		z = Z
		A = aM
		B = i
		C = aJ
		D = aB
		E = e
		F = q
		G = u
		H = 5
		goto b
	}
	cS = cR
	goto ao
bp:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aN)))
	gF = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bk = gE
	bl = gF
	aa = gG
	cN = gH
	goto bq
by:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bn
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	cR = 0
	goto o
br:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	cO = gO
	goto bs
bt:
	gQ = m.G0
	bm = gQ - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = aa
	bn = bm
	goto bu
bv:
	m.StepsLeft = b - 1
	gS = Fn12297(m, bk, bl, aa)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto by
	}
	cQ = gS
	goto bw
bx:
	m.G0 = bn + 16
	cR = cQ
	goto o
ap:
	t = bo
	R = bp
	h = bq
	S = aP + 1
	f = br
	bV = bs
	r = bt
	bW = bu
	goto F
aq:
	m.G0 = c + 80
	m.StepsLeft = b
	return j
}
func Fn5794(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bn, bo, bp, bq, br, u, bs, bt, bu, bv, c, ar, as, v, bw int32
	var bx, by, bz, bA, bB, bC, e, bD, bE, at, bF, q, d, bG, au, bH int32
	var av, bI, bJ, bK, J, bL, aw, K, L, bM, ax, bN, bO, ay, l, r int32
	var bP, bQ, bR, az, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, x, N int32
	var O, P, b1, b2, b3, b4, b5, b6, b7, b8, aA, aB, b9, ca, aC, cb int32
	var cc, cd, ce, cf, cg, ch, y, ci, cj, ck, aD, cl, z, cm, aE, Q int32
	var cn, aF, R, co, f, aG, aH, aI, cp, A, k, cq, aJ, cr, cs, ct int32
	var cu, cv, cw, cx, aK, cy, cz, cA, cB, cC, cD, cE, aL, cF, aM, S int32
	var cG, aN, aO, cH, cI, cJ, cK, cL, cM, aP, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, T, c1, aQ, c2, c3, aR, c4, aS int32
	var c5, c6, c7, c8, c9, da, db, dc, B, dd, de, df, dg, dh, di, C int32
	var dj, dk, dl, dm, D, U, V, W, dn, do, dp, dq, dr, ds, dt, du int32
	var aT, aU, dv, dw, aV, dx, dy, dz, dA, dB, dC, dD, E, dE, dF, dG int32
	var aW, dH, aX, dI, dJ, n, dK, dL, dM, dN, dO, dP, F, dQ, dR, dS int32
	var dT, X, Y, Z, aa, dU, dV, dW, dX, dY, dZ, d0, d1, aY, aZ, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, G, eb, ec, ed, ee, ef, eg, H int32
	var eh, ei, ej, ek, el, ab, em, en, eo, ac, a0, a1, ep, eq, er, es int32
	var et, eu, ev, a2, ew, ex, a3, a4, ad, o, a5, ey, ae, ez, a6, eA int32
	var eB, eC, eD, eE, eF, eG, eH, af, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var a7, eQ, eR, eS, eT, eU, ag, eV, eW, eX, ah, ai, a8, eY, eZ, e0 int32
	var e1, e2, e3, e4, a9, e5, ba, aj, e6, bb, e7, e8, e9, fa, fb, fc int32
	var fd, ak, fe, ff, fg, fh, fi, al, fj, bc, bd, be, bf, bg, fk, p int32
	var bh, fl, fm, bi, fn, bj, fo, fp, bk, fq, fr, bl, bm, fs, ft, am int32
	var fu, fv, fw, g, h, i, j, fx, fy, fz, fA, fB, fC, I, fD, fE int32
	var fF int32
	var an, ao, ap, aq, s int64
	_ = d2
	t = 0
	bn = m.G1
	if bn == 2 {
		goto n
	}
	c = l0
	ar = t
	as = t
	v = t
o:
	bw = m.G1
	if bw == 2 {
		goto p
	}
	e = t
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	q = ar
	d = as
s:
	bG = m.G1
	if q != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	K = q
	L = v
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	l = K
	r = L
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
E:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	z = l
G:
	cm = m.G1
	if z != 0 {
		goto H
	}
	aE = 1
I:
	if aE == 0 {
		bl = z
		bm = r
		goto J
	}
	Q = z
d:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	A = Q
	k = r
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	db = m.G1
	if db == 0 {
		goto Q
	}
	B = A
R:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	aX = B
T:
	dI = m.G1
	if dI == 0 {
		goto U
	}
	n = aX
V:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	ef = m.G1
	if ef == 0 {
		goto Y
	}
Z:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	eO = m.G1
	if eO == 0 {
		goto ae
	}
af:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
ah:
	fi = m.G1
	if fi == 0 {
		goto ai
	}
	bd = n
	be = k
aj:
	bf = bd
	bg = be
ak:
	fk = m.G1
	if fk == 0 {
		goto al
	}
	bl = bf
	bm = bg
J:
	fs = m.G1
	if fs == 0 {
		goto am
	}
	am = c
an:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
ap:
	fw = m.G1
	if fw == 0 {
		goto aq
	}
	m.StepsLeft = b
	return
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bs
	ar = bv
	as = bt
	v = bu
	goto o
a:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = j
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	m.StepsLeft = b
	return
p:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	e = bC
	goto q
r:
	bE = m.G0
	at = bE - 32
	m.G0 = at
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	q = base.B2i32(bF != 1)
	d = at
	goto s
t:
	au = bG
	goto u
v:
	bH = m.G1
	av = 0
	if base.B2i32(bH == av)|base.B2i32(e == av) != 0 {
		goto ar
	}
as:
	bJ = m.G1
	if bJ == 0 {
		bf = q
		bg = v
		goto ak
	}
	goto w
ar:
	m.StepsLeft = b - 1
	Fn5808(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = c
		h = q
		i = v
		j = 0
		goto a
	}
	goto as
x:
	J = c + 16
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	aw = bL | 1024
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aw)
	K = J
	L = aw
	goto y
z:
	m.StepsLeft = b - 1
	Fn5808(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bN = m.G1
	if bN == ax {
		g = c
		h = K
		i = L
		j = ax
		goto a
	}
	goto A
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c+556)))
	l = ay
	r = base.B2i32(ay == 0)
	goto C
D:
	if r != 0 {
		Q = l
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bQ == 0 {
		Q = l
		goto d
	}
	goto E
F:
	az = 0
	bS = m.G1
	if bS == 2 {
		goto at
	}
	x = l
	N = 2753
	O = 2754
	P = az
au:
	b1 = m.G1
	b2 = m.G1
	if b2 == 2 {
		goto av
	}
	aA = az
aw:
	if base.B2i32(b1 == 0)|base.B2i32(aA == 0) != 0 {
		goto ax
	}
	aC = x
ay:
	cb = m.G1
	if cb == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cl = m.G1
	if cl == 1 {
		g = c
		h = l
		i = r
		j = 2
		goto a
	}
	z = aD
	goto G
at:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bX
	N = bY
	O = bZ
	P = b0
	goto au
aA:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aD = 0
	goto e
av:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aA = b8
	goto aw
ax:
	aB = 1
	m.StepsLeft = b - 1
	b9 = Fn9318(m, x, N, O, P, aB)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aB {
		goto aA
	}
	aC = b9
	goto ay
az:
	aD = aC
	goto e
H:
	aE = cm
	goto I
K:
	aF = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	R = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if R != 0 {
		goto aB
	}
	f = 0
aC:
	if f == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5607(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, f+552)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, f+716)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(f+228)))
	if aG != 0 {
		goto aD
	}
aE:
	aH = *(*int32)(unsafe.Add(a, uint32(f+232)))
	if aH != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn5670(m, 65, f+260)
	a = m.M
	b = m.StepsLeft
	aI = f + 560
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cp == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5607(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, f+564)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, f+568)
	a = m.M
	b = m.StepsLeft
f:
	A = f
	k = R
	goto L
aB:
	co = *(*int32)(unsafe.Add(a, uint32(R+16)))
	f = co
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4227(m, aG)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4227(m, aH)
	a = m.M
	b = m.StepsLeft
	goto aG
M:
	aJ = 0
	cr = m.G1
	if cr == 2 {
		goto aH
	}
	aK = aJ
aI:
	cy = m.G1
	if cy == 2 {
		goto aJ
	}
	aL = aJ
aK:
	cF = m.G1
	if cF == 0 {
		goto aL
	}
	S = aK
aM:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(aL == aN) != 0 {
		goto aN
	}
b:
	cS = m.G1
	if cS == 1 {
		g = c
		h = A
		i = k
		j = 3
		goto a
	}
	goto N
aH:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aK = cx
	goto aI
aO:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aO
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aP
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aP
	goto b
aJ:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aL = cE
	goto aK
aL:
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	if aM == 0 {
		goto b
	}
	S = aM
	goto aM
aN:
	aO = 0
	m.StepsLeft = b - 1
	Fn9907(m, S, 4862, aO)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aO
	}
	goto b
O:
	cU = m.G1
	if cU == 2 {
		goto aP
	}
	T = 0
aQ:
	c1 = m.G1
	aQ = 0
	if base.B2i32(c1 == aQ)|base.B2i32(T == aQ) != 0 {
		goto aR
	}
aS:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(T == 1) != 0 {
		goto aT
	}
g:
	da = m.G1
	if da == 1 {
		g = c
		h = A
		i = k
		j = 4
		goto a
	}
	goto P
h:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aS
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	goto g
aP:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	T = c0
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5596(m, 20082984)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aS = 0
		goto h
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5596(m, 20082988)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c4 = m.G1
	if c4 == aR {
		aS = aR
		goto h
	}
	goto g
Q:
	dc = *(*int32)(unsafe.Add(a, _consts[66]))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2755
	*(*int32)(unsafe.Add(a, uint32(d))) = 2756
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	B = dc + 628
	goto R
S:
	de = m.G1
	if de == 2 {
		goto aU
	}
	D = B
	U = 2757
	V = 2758
	W = d
aV:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aW
	}
	aT = 0
aX:
	if base.B2i32(dn == 0)|base.B2i32(aT == 0) != 0 {
		goto aY
	}
	aV = D
aZ:
	dx = m.G1
	if dx == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		g = c
		h = B
		i = k
		j = 5
		goto a
	}
	aX = aW
	goto T
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = dj
	U = dk
	V = dl
	W = dm
	goto aV
a1:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	aW = 0
	goto i
aW:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aT = du
	goto aX
aY:
	aU = 1
	m.StepsLeft = b - 1
	dv = Fn9318(m, D, U, V, W, aU)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == aU {
		goto a1
	}
	aV = dv
	goto aZ
a0:
	aW = aV
	goto i
U:
	dJ = *(*int32)(unsafe.Add(a, _consts[66]))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2755
	*(*int32)(unsafe.Add(a, uint32(d))) = 2756
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	n = dJ + 668
	goto V
W:
	dL = m.G1
	if dL == 2 {
		goto a2
	}
	X = n
	Y = 2757
	Z = 2758
	aa = d
a3:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto a4
	}
	aY = 0
a5:
	if base.B2i32(dU == 0)|base.B2i32(aY == 0) != 0 {
		goto a6
	}
a7:
	d4 = m.G1
	if d4 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ee = m.G1
	if ee == 1 {
		g = c
		h = n
		i = k
		j = 6
		goto a
	}
	goto X
a2:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	X = dQ
	Y = dR
	Z = dS
	aa = dT
	goto a3
a8:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(G))) = X
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aa
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	goto j
a4:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aY = d1
	goto a5
a6:
	aZ = 1
	m.StepsLeft = b - 1
	d2 = Fn9318(m, X, Y, Z, aa, aZ)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == aZ {
		goto a8
	}
	goto a7
Y:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2755
	*(*int32)(unsafe.Add(a, uint32(d))) = 2756
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	goto Z
aa:
	H = 0
	eh = m.G1
	if eh == 2 {
		goto a9
	}
	ac = 2759
	a0 = H
	a1 = H
ba:
	ep = m.G1
	if ep == 2 {
		goto bb
	}
	a2 = H
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	ad = a0
	o = a1
	a5 = H
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	ae = ac
bg:
	ez = m.G1
	a6 = 0
	if base.B2i32(ez == a6)|base.B2i32(a2 == a6) != 0 {
		goto bh
	}
k:
	eB = m.G1
	if eB == 0 {
		goto bi
	}
l:
	eL = m.G1
	if eL == 1 {
		g = c
		h = n
		i = k
		j = 7
		goto a
	}
	goto ab
a9:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	en = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = em
	a0 = eo
	a1 = en
	goto ba
bj:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	goto l
bb:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	a2 = ev
	goto bc
bd:
	ex = m.G0
	a3 = ex - 16
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[77]))
	ad = a4
	o = a3
	a5 = base.B2i32(a4 == 0)
	goto be
bf:
	if a5 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	ae = o + 8
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn9369(m, ad, 4586, ae)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bj
	}
	goto k
bi:
	m.G0 = o + 16
	goto l
ac:
	m.StepsLeft = b - 1
	Fn5814(m, 3)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		g = c
		h = n
		i = k
		j = 8
		goto a
	}
	goto ad
ae:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2755
	*(*int32)(unsafe.Add(a, uint32(d))) = 2756
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	goto af
ag:
	a7 = 0
	eQ = m.G1
	if eQ == 2 {
		goto bk
	}
	ah = 2760
	ai = d
	a8 = a7
bl:
	eY = m.G1
	if eY == 2 {
		goto bm
	}
	a9 = a7
bn:
	e5 = m.G1
	if e5 == 0 {
		goto bo
	}
	aj = a8
bp:
	e6 = m.G1
	bb = 0
	if base.B2i32(e6 == bb)|base.B2i32(a9 == bb) != 0 {
		goto bq
	}
c:
	fh = m.G1
	if fh == 1 {
		g = c
		h = n
		i = k
		j = 9
		goto a
	}
	goto ah
bk:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(ag)))
	eW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = eV
	ai = eW
	a8 = eX
	goto bl
br:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto c
bm:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	a9 = e4
	goto bn
bo:
	ba = *(*int32)(unsafe.Add(a, _consts[78]))
	if ba == 0 {
		goto c
	}
	aj = ba
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn9369(m, aj, ah, ai)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto br
	}
	goto c
ai:
	al = c + 16
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bc = fj & 64511
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(bc)
	bd = al
	be = bc
	goto aj
al:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c+92))) = s
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+76))) = p
	*(*int64)(unsafe.Add(a, uint32(c+180))) = s
	*(*int32)(unsafe.Add(a, uint32(c+164))) = p
	*(*int64)(unsafe.Add(a, uint32(c+268))) = s
	*(*int32)(unsafe.Add(a, uint32(c+252))) = p
	*(*int64)(unsafe.Add(a, uint32(c+356))) = s
	*(*int32)(unsafe.Add(a, uint32(c+340))) = p
	*(*int64)(unsafe.Add(a, uint32(c+444))) = s
	*(*int32)(unsafe.Add(a, uint32(c+428))) = p
	bh = c + 632
	fl = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = fl + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c+560)))
	if fm == p {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+572)))
	if bi == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c+1312)))
	bj = bi + 100
	fo = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = fn - fo
m:
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if fp == 0 {
		goto bs
	}
bt:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bs:
	bk = c + 16
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	fr = fq & 65279
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(fr)
	goto bt
am:
	ft = *(*int32)(unsafe.Add(a, _consts[35]))
	am = ft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16842498, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		g = am
		h = bl
		i = bm
		j = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cq, cr, cs, ct, cu, t, cv, cw, cx, cy, cz, cA, cB, J, W int32
	var e, f, bf, X, p, cC, cD, cE, cF, cG, cH, cI, g, cJ, cK, Y int32
	var c, cL, bg, bh, cM, cN, cO, cP, cQ, cR, cS, s, cT, cU, cV, cW int32
	var cX, cY, cZ, bi, c0, bj, c1, c2, c3, bk, c4, c5, bl, bm, c6, c7 int32
	var c8, c9, da, db, bn, dc, dd, de, df, dg, bo, dh, q, di, Z, dj int32
	var av, dk, dl, bp, bq, aa, ab, ac, dm, K, dn, do, dp, dq, dr, D int32
	var ds, dt, du, dv, dw, dx, L, aw, ax, ay, az, aA, dy, dz, dA, dB int32
	var dC, dD, dE, ad, dF, br, bs, dG, dH, u, dI, bt, dJ, dK, bu, ae int32
	var dL, bv, dM, dN, dO, dP, aB, dQ, dR, dS, dT, aC, aD, aE, aF, dU int32
	var dV, dW, dX, dY, dZ, E, d0, d1, d2, bw, bx, d3, aG, d4, by, d5 int32
	var bz, aH, N, d6, af, d7, aI, d8, d9, ea, eb, ec, bA, ed, ee, ag int32
	var bB, ef, eg, eh, ei, ej, ek, el, bC, em, bD, v, bE, en, eo, ep int32
	var bF, eq, er, aJ, es, bG, et, eu, ev, ew, ex, ey, ez, bH, eA, eB int32
	var eC, bI, eD, bJ, eE, aK, eF, bK, bL, eG, eH, ah, bM, eI, bN, ai int32
	var aL, eJ, bO, aj, eK, eL, eM, eN, eO, F, eP, eQ, eR, eS, eT, eU int32
	var O, aM, aN, aO, aP, aQ, eV, eW, eX, eY, eZ, e0, e1, ak, e2, bP int32
	var bQ, e3, e4, w, e5, bR, e6, e7, bS, al, e8, bT, e9, fa, fb, fc int32
	var aR, fd, fe, ff, fg, aS, aT, aU, aV, fh, fi, fj, fk, fl, fm, G int32
	var fn, fo, fp, bU, fq, bV, d, bW, bX, fr, bY, am, an, fs, H, ft int32
	var bZ, fu, aW, fv, fw, fx, fy, fz, aX, fA, fB, fC, aY, I, b0, fD int32
	var fE, fF, fG, fH, fI, fJ, b1, fK, fL, b2, b3, fM, b4, x, b5, fN int32
	var aZ, fO, b6, fP, fQ, fR, fS, b7, b8, fT, fU, fV, fW, fX, fY, fZ int32
	var a0, f0, f1, f2, b9, f3, ca, ao, f4, cb, a1, f5, f6, P, a2, a3 int32
	var f7, Q, R, y, z, f8, f9, ga, S, r, T, a4, gb, a5, ap, cc int32
	var gc, aq, a6, gd, ge, gf, ar, a7, gg, cd, ce, gh, cf, cg, ch, ci int32
	var A, U, B, gi, gj, as, at, gk, gl, gm, a8, gn, cj, a9, ba, bb int32
	var bc, bd, gp, gq, au, gr, gs, gt, ck, cl, cm, cn, co, cp, gu, gv int32
	var be, gw, gx, gy, h, i, j, k, l, n, o, gz, gA, gB, gC, gD int32
	var gE, C, gF, gG, gH int32
	_ = fP
	V = 0
	cq = m.G1
	if cq == 2 {
		goto q
	}
	J = l0
	W = l1
	e = l2
	f = l3
	bf = V
	X = V
	p = V
r:
	cC = m.G1
	if cC == 2 {
		goto s
	}
	g = V
t:
	cJ = m.G1
	if cJ == 0 {
		goto u
	}
	c = bf
v:
	cL = m.G1
	bg = 0
	if base.B2i32(cL == bg)|base.B2i32(g == bg) != 0 {
		goto w
	}
	q = J
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	Z = W
z:
	dj = m.G1
	if dj == 0 {
		goto A
	}
	aa = q
	ab = Z
	ac = X
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aG = aa
D:
	d4 = m.G1
	if d4 == 0 {
		goto E
	}
	bz = aG
	aH = ab
	N = ac
F:
	d6 = m.G1
	if d6 != 0 {
		goto G
	}
	af = c + 44
H:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	bJ = af
J:
	eE = m.G1
	if eE == 0 {
		goto K
	}
	ai = bJ
	aL = aH
L:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	bV = ai
N:
	d = bV
	bW = aL
	bX = N
O:
	fr = m.G1
	if fr == 0 {
		goto P
	}
	am = bW
	an = bX
Q:
	fs = m.G1
	if fs == 0 {
		goto R
	}
	H = an
S:
	ft = m.G1
	if H != 0 {
		goto T
	}
	bZ = 1
U:
	if bZ != 0 {
		goto V
	}
	ao = am
W:
	f4 = m.G1
	if f4 == 0 {
		goto X
	}
	a1 = f
Y:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	P = ao
	a2 = a1
	a3 = H
e:
	f7 = m.G1
	if f7 == 0 {
		goto ab
	}
	Q = e
	R = a2
	y = a3
	z = p
ac:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
ae:
	ga = m.G1
	if ga == 0 {
		goto af
	}
	r = P
	T = Q
	a4 = R
ag:
	gb = m.G1
	if gb == 0 {
		goto ah
	}
	aq = d
	a6 = a4
ai:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	gf = m.G1
	if gf == 0 {
		goto al
	}
	ar = aq
	a7 = a6
f:
	gg = m.G1
	if gg == 0 {
		goto am
	}
	cd = ar
	ce = a7
an:
	gh = m.G1
	if gh == 0 {
		goto ao
	}
	ch = r
	ci = ce
ap:
	A = cd
	U = ch
	B = ci
b:
	gi = m.G1
	if gi == 0 {
		goto aq
	}
	as = U
	at = T
ar:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
	a8 = A
at:
	gn = m.G1
	if gn == 0 {
		goto au
	}
	cj = a8
	a9 = as
	ba = at
	bb = B
	bc = y
	bd = z
av:
	gp = m.G1
	if gp == 0 {
		goto aw
	}
	au = cj
ax:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 9) != 0 {
		goto ay
	}
az:
	gt = m.G1
	if gt == 0 {
		goto aA
	}
	ck = au
	cl = a9
	cm = ba
	cn = bb
	co = bc
	cp = bd
aB:
	gu = m.G1
	if gu == 0 {
		goto aC
	}
	be = ck
aD:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 10) != 0 {
		goto aE
	}
aF:
	gy = m.G1
	if gy == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = cv
	W = cB
	e = cw
	f = cx
	bf = cy
	X = cz
	p = cA
	goto r
a:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = o
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 28
	m.StepsLeft = b
	return 0
s:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	g = cI
	goto t
u:
	cK = m.G0
	Y = cK - 48
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = J
	c = Y
	goto v
w:
	bh = 0
	cM = m.G1
	if cM == 2 {
		goto aH
	}
	s = J
aI:
	cT = m.G1
	if cT == 2 {
		goto aJ
	}
	bi = bh
aK:
	c0 = m.G1
	if c0 != 0 {
		goto aL
	}
	bj = base.B2i32(s == 0)
aM:
	c1 = m.G1
	if c1 == 0 {
		goto aN
	}
aO:
	c3 = m.G1
	bk = 0
	if base.B2i32(c3 == bk)|base.B2i32(bi == bk) != 0 {
		goto aP
	}
	bl = s
aQ:
	bm = bl
aR:
	c6 = m.G1
	if c6 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		h = J
		i = W
		j = e
		k = f
		l = X
		n = p
		o = 0
		goto a
	}
	q = bo
	goto x
aH:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	s = cS
	goto aI
aT:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + bn
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = s
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + bn
	bo = 0
	goto g
aJ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = cZ
	goto aK
aL:
	bj = bh
	goto aM
aN:
	if bj != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c2&31 == 7 {
		bm = s
		goto aR
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	c4 = Fn7540(m, s, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aT
	}
	bl = c4
	goto aQ
aS:
	bo = bm
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	Z = base.B2i32(q == 2)
	goto z
A:
	if Z != 0 {
		bz = q
		aH = Z
		N = X
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av&8192 != 0 {
		goto aU
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q+20)))
	dl = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bp = dk
	bq = dl
aV:
	aa = bq
	ab = bp
	ac = av
	goto B
aU:
	bp = q + 12
	bq = int32(uint32(av)>>15) & 127
	goto aV
C:
	K = 0
	dn = m.G1
	if dn == 2 {
		goto aW
	}
	L = aa
	aw = ab
	ax = K
	ay = K
	az = K
	aA = K
aX:
	dy = m.G1
	if dy == 2 {
		goto aY
	}
	ad = K
aZ:
	dF = m.G1
	br = 0
	if base.B2i32(dF == br)|base.B2i32(ad == br) != 0 {
		goto a0
	}
	u = aA
a1:
	dI = m.G1
	if dI == 0 {
		goto a2
	}
	ae = az
a3:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ad == 1) != 0 {
		goto a4
	}
a5:
	dN = m.G1
	if dN == 0 {
		goto a6
	}
	aB = L
a7:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ad == 2) != 0 {
		goto a8
	}
a9:
	dS = m.G1
	if dS == 0 {
		goto ba
	}
i:
	dT = m.G1
	if dT == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = 1
	d3 = m.G1
	if d3 == bx {
		h = aa
		i = ab
		j = e
		k = f
		l = ac
		n = p
		o = bx
		goto a
	}
	aG = bw
	goto D
aW:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	dt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	du = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	L = ds
	aw = dx
	ax = dt
	ay = du
	az = dv
	aA = dw
	goto aX
c:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aF
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aE
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bw = 0
	goto j
aY:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ad = dE
	goto aZ
a0:
	bs = 0
	m.StepsLeft = b - 1
	dG = Fn5532(m, bs, 96, 19466188)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aC = L
		aD = az
		aE = aA
		aF = bs
		goto c
	}
	u = dG
	goto a1
a2:
	bt = u + 20
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if dJ&1 != 0 {
		goto bc
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dK
bd:
	ae = bu
	goto a3
bc:
	bu = bt
	goto bd
a4:
	m.StepsLeft = b - 1
	Fn8120(m, L, aw, ax, u)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dM = m.G1
	if dM == bv {
		aC = L
		aD = ae
		aE = u
		aF = bv
		goto c
	}
	goto a5
a6:
	if ay != 0 {
		goto i
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ae+33))))
	if dO&32 == 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, _consts[34]))
	aB = dP
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16897020, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aC = aB
		aD = ae
		aE = u
		aF = 2
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bw = u
	goto j
E:
	by = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	d = aG
	bW = d5
	bX = ac
	goto O
G:
	af = bz
	goto H
I:
	aI = 0
	d8 = m.G1
	if d8 == 2 {
		goto be
	}
	ag = af
	bB = aI
bf:
	ef = m.G1
	if ef == 2 {
		goto bg
	}
	bC = aI
bh:
	em = m.G1
	if em == 0 {
		goto bi
	}
	v = bB
	bE = aI
bj:
	en = m.G1
	if en == 0 {
		goto bk
	}
bl:
	ep = m.G1
	bF = 0
	if base.B2i32(ep == bF)|base.B2i32(bC == bF) != 0 {
		goto bm
	}
	aJ = v
bn:
	es = m.G1
	if es == 0 {
		goto bo
	}
bp:
	bG = aJ
bq:
	et = m.G1
	if et == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eD = m.G1
	if eD == 1 {
		h = af
		i = aH
		j = e
		k = f
		l = N
		n = p
		o = 2
		goto a
	}
	bJ = bI
	goto J
be:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bA)))
	ee = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ag = ed
	bB = ee
	goto bf
bs:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ag
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = v
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	bI = 0
	goto k
bg:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bC = el
	goto bh
bi:
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	v = bD
	bE = base.B2i32(bD == 0)
	goto bj
bk:
	if bE != 0 {
		goto l
	}
	if v&3 != 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(v)))
	if eo&31 == 5 {
		bG = v
		goto bq
	}
l:
	goto bl
bm:
	m.StepsLeft = b - 1
	eq = Fn7537(m, v, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto bs
	}
	aJ = eq
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ
	goto bp
br:
	bI = bG
	goto k
K:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eF = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	bK = base.B2i32(eF != 1)
	if bK == 0 {
		goto bt
	}
	bN = bK
bu:
	ai = c + 44
	aL = bN
	goto L
bt:
	bL = aK + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if eG&32 != 0 {
		goto bv
	}
	ah = bL
bw:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	eI = base.B2i32(bM == 45)
	if bM == 45 {
		cj = eI
		a9 = ah
		ba = e
		bb = f
		bc = N
		bd = p
		goto av
	}
	bN = ah
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(bL)))
	ah = eH
	goto bw
M:
	bO = 1
	aj = 0
	eK = m.G1
	if eK == 2 {
		goto bx
	}
	O = bO
	aM = ai
	aN = bO
	aO = aj
	aP = aj
	aQ = aj
by:
	eV = m.G1
	if eV == 2 {
		goto bz
	}
	ak = aj
bA:
	e2 = m.G1
	bP = 0
	if base.B2i32(e2 == bP)|base.B2i32(ak == bP) != 0 {
		goto bB
	}
	w = aQ
bC:
	e5 = m.G1
	if e5 == 0 {
		goto bD
	}
	al = aP
bE:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(ak == 1) != 0 {
		goto bF
	}
bG:
	fa = m.G1
	if fa == 0 {
		goto bH
	}
	aR = O
bI:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ak == 2) != 0 {
		goto bJ
	}
bK:
	ff = m.G1
	if ff == 0 {
		goto bL
	}
m:
	fg = m.G1
	if fg == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fq = m.G1
	if fq == 1 {
		h = ai
		i = aL
		j = e
		k = f
		l = N
		n = p
		o = 3
		goto a
	}
	bV = bU
	goto N
bx:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 24
	eO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(F)))
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	O = eP
	aM = eU
	aN = eQ
	aO = eR
	aP = eS
	aQ = eT
	goto by
d:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = aV
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aU
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 24
	bU = 0
	goto n
bz:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ak = e1
	goto bA
bB:
	bQ = 0
	m.StepsLeft = b - 1
	e3 = Fn5532(m, bQ, 96, 19466188)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aS = O
		aT = aP
		aU = aQ
		aV = bQ
		goto d
	}
	w = e3
	goto bC
bD:
	bR = w + 20
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if e6&1 != 0 {
		goto bN
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = e7
bO:
	al = bS
	goto bE
bN:
	bS = bR
	goto bO
bF:
	m.StepsLeft = b - 1
	Fn8120(m, O, aM, aN, w)
	a = m.M
	b = m.StepsLeft
	bT = 1
	e9 = m.G1
	if e9 == bT {
		aS = O
		aT = al
		aU = w
		aV = bT
		goto d
	}
	goto bG
bH:
	if aO != 0 {
		goto m
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(al+33))))
	if fb&32 == 0 {
		goto m
	}
	fc = *(*int32)(unsafe.Add(a, _consts[34]))
	aR = fc
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4959(m, aR, 16897020, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		aS = aR
		aT = al
		aU = w
		aV = 2
		goto d
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bU = w
	goto n
P:
	bY = 2
	am = bY
	an = base.B2i32(d != bY)
	goto Q
R:
	if an != 0 {
		H = base.B2i32(f == 2)
		goto S
	}
	P = f
	a2 = f
	a3 = an
	goto e
T:
	bZ = ft
	goto U
V:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 4) != 0 {
		goto bP
	}
	ca = am
bQ:
	ao = ca
	goto W
bP:
	aW = 0
	fv = m.G1
	if fv == 2 {
		goto bR
	}
	aY = d
	I = f
	b0 = aW
bS:
	fD = m.G1
	if fD == 2 {
		goto bT
	}
	b1 = aW
bU:
	fK = m.G1
	if fK == 0 {
		goto bV
	}
	x = b0
	b5 = aW
bW:
	fN = m.G1
	if fN == 0 {
		goto bX
	}
	aZ = aY
bY:
	fO = m.G1
	b6 = 0
	if base.B2i32(fO == b6)|base.B2i32(b1 == b6) != 0 {
		goto bZ
	}
b0:
	fR = m.G1
	if fR != 0 {
		goto b1
	}
	fS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b7 = fS
b2:
	b8 = b7
b3:
	fT = m.G1
	if fT == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f3 = m.G1
	if f3 == 1 {
		h = d
		i = am
		j = e
		k = f
		l = H
		n = p
		o = 4
		goto a
	}
	ca = b9
	goto bQ
bR:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	fB = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = fA
	I = fB
	b0 = fC
	goto bS
b5:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = x
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	b9 = 0
	goto o
bT:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	b1 = fJ
	goto bU
bV:
	fL = m.G0
	b2 = fL - 16
	m.G0 = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if b3&32768 == 0 {
		goto b6
	}
	fM = *(*int32)(unsafe.Add(a, uint32(I+28)))
	b4 = fM
b7:
	x = b2
	b5 = b4
	goto bW
b6:
	b4 = int32(uint32(b3)>>16) & 15
	goto b7
bX:
	if b5 == 0 {
		b8 = 2
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aY
	aZ = x + 8
	goto bY
bZ:
	m.StepsLeft = b - 1
	fP = Fn5862(m, I, 3838, aZ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto b5
	}
	goto b0
b1:
	b7 = I
	goto b2
b4:
	m.G0 = x + 16
	b9 = b8
	goto o
X:
	cb = base.B2i32(e == 2)
	if e == 2 {
		P = ao
		a2 = cb
		a3 = H
		goto e
	}
	a1 = cb
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8124(m, d, e)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		h = d
		i = ao
		j = e
		k = a1
		l = H
		n = p
		o = 5
		goto a
	}
	goto aa
ab:
	Q = c + 40
	R = c + 32
	y = c + 28
	z = c + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn6237(m, Q, 0, P, R, y, z)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		h = d
		i = P
		j = Q
		k = R
		l = y
		n = z
		o = 6
		goto a
	}
	goto ae
af:
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if S&16384 != 0 {
		ck = d
		cl = S
		cm = Q
		cn = R
		co = y
		cp = z
		goto aB
	}
	r = S
	T = int32(uint32(S)>>26) & 5
	a4 = base.B2i32(S&1 == 0)
	goto ag
ah:
	if a4 == 0 {
		goto b8
	}
	ap = 16783898
	switch T - 1 {
	case 0:
		ar = d
		a7 = ap
		goto f
	case 1, 2:
		goto p
	case 3:
		A = d
		U = r
		B = ap
		goto b
	case 4:
		cd = d
		ce = ap
		goto an
	default:
		cc = ap
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	gc = *(*int32)(unsafe.Add(a, _consts[34]))
	aq = gc
	a6 = cc
	goto ai
p:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	a5 = 16911512
	switch T - 1 {
	case 0:
		ar = d
		a7 = a5
		goto f
	case 1, 2:
		goto p
	case 3:
		A = d
		U = r
		B = a5
		goto b
	case 4:
	default:
		cc = a5
		goto b9
	}
	A = d
	U = r
	B = 16959424
	goto b
aj:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16783103, c)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = aq
		i = r
		j = T
		k = a6
		l = y
		n = z
		o = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	A = ar
	U = r
	B = 16832114
	goto b
ao:
	cf = r & 32768
	if cf != 0 {
		goto ca
	}
	cg = 16959409
cb:
	ch = cf
	ci = cg
	goto ap
ca:
	cg = 16959394
	goto cb
aq:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = gj
	at = c + 12
	goto ar
as:
	m.StepsLeft = b - 1
	gl = Fn6246(m, A, B, as, at)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = A
		i = as
		j = at
		k = B
		l = y
		n = z
		o = 8
		goto a
	}
	a8 = gl
	goto at
au:
	m.G0 = c + 48
	m.StepsLeft = b
	return a8
aw:
	gq = *(*int32)(unsafe.Add(a, _consts[79]))
	au = gq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16877487, 0)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = au
		i = a9
		j = ba
		k = bb
		l = bc
		n = bd
		o = 9
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gv = *(*int32)(unsafe.Add(a, _consts[34]))
	be = gv
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4959(m, be, 16897578, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = be
		i = cl
		j = cm
		k = cn
		l = co
		n = cp
		o = 10
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cp, cq, cr, cs, ct, v, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var C, u, K, bB, bC, ax, ay, g, h, cD, cE, cF, cG, cH, cI, cJ int32
	var e, cK, cL, bD, X, c, cM, Y, w, x, cN, bE, cO, cP, d, cQ int32
	var Z, cR, bF, cS, az, y, cT, cU, cV, cW, cX, cY, cZ, c0, D, c1 int32
	var c2, c3, c4, c5, c6, c7, bG, c8, bH, c9, aA, da, bI, bJ, db, dc int32
	var dd, de, df, dg, dh, bK, di, dj, dk, dl, dm, aB, bL, dn, aa, do int32
	var ab, dp, dq, dr, ds, dt, du, dv, dw, dx, ac, dy, dz, dA, dB, dC int32
	var dD, dE, dF, bM, bN, dG, dH, bO, dI, dJ, dK, dL, dM, dN, bP, dO int32
	var dP, dQ, dR, dS, bQ, dT, bR, A, dU, dV, bS, bT, bU, i, dW, dX int32
	var dY, f, t, ad, L, dZ, d0, d1, E, d2, N, d3, O, F, G, H int32
	var d4, d5, d6, aC, d7, ae, d8, aD, bV, bW, bX, af, P, ag, ah, d9 int32
	var Q, ea, eb, ec, ed, ee, R, ef, eg, eh, ei, ej, ai, bY, bZ, b0 int32
	var b1, ek, el, em, en, eo, ep, eq, aj, er, es, b2, b3, b4, aE, et int32
	var eu, S, T, U, ak, ev, b5, al, ew, b6, ex, ey, V, ez, b7, I int32
	var b8, eA, b9, am, eB, eC, ca, eD, J, eE, aF, eF, an, eG, eH, aG int32
	var eI, eJ, cb, eK, aH, aI, aJ, aK, eL, eM, eN, eO, eP, eQ, W, eR int32
	var eS, eT, cc, eU, ao, eV, cd, eW, eX, ce, aL, aM, ap, aN, eY, aq int32
	var aO, aP, aQ, aR, aS, aT, aU, eZ, cf, e0, e1, e2, e3, e4, aV, e5 int32
	var e6, e7, ar, aW, aX, e8, e9, fa, fb, fc, fd, fe, aY, ff, cg, fg int32
	var fh, aZ, fi, ch, fj, fk, ci, cj, fl, fm, fn, fo, fp, fq, a0, fr int32
	var fs, ft, fu, fv, ck, a1, a2, a3, a4, a5, a6, a7, fw, fx, as, fy int32
	var fz, fA, cl, a8, a9, ba, bb, bc, bd, be, fB, fC, at, fD, fE, fF int32
	var cm, cn, bf, bg, bh, bi, bj, bk, fG, fH, au, av, fI, fJ, fK, co int32
	var bl, bm, bn, bo, bp, bq, br, fL, fM, aw, fN, fO, fP, bs, bt, bu int32
	var bv, bw, bx, by, bz, fQ, fR, bA, fS, fT, fU, j, k, l, n, o int32
	var p, q, r, s, fV, fW, fX, fY, fZ, f0, z, f1, f2, f3 int32
	B = 0
	cp = m.G1
	if cp == 2 {
		goto j
	}
	C = l0
	u = l1
	K = l2
	bB = B
	bC = B
	ax = B
	ay = B
	g = B
	h = B
k:
	cD = m.G1
	if cD == 2 {
		goto l
	}
	e = B
m:
	cK = m.G1
	if cK == 0 {
		goto n
	}
	X = bB
	c = bC
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	Y = X
	w = ax
	x = ay
q:
	cN = m.G1
	bE = 0
	if base.B2i32(cN == bE)|base.B2i32(e == bE) != 0 {
		goto r
	}
	d = K
s:
	cQ = m.G1
	if cQ != 0 {
		goto t
	}
	Z = base.B2i32(C != 3)
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	az = Z
	y = Y
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	aa = az
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	ab = aa
A:
	dp = m.G1
	if dp|ab != 0 {
		goto B
	}
	A = y >> 1
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	bT = ab
E:
	bU = bT
	i = A
F:
	dW = m.G1
	if dW == 0 {
		goto G
	}
	f = bU
	t = u
	ad = w
	L = x
H:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	E = ad
J:
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	O = E
	F = L
	G = g
	H = h
L:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	aC = d
N:
	d7 = m.G1
	if d7 != 0 {
		goto O
	}
	ae = base.B2i32(aC == 0)
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
	af = f
	P = ae
	ag = O
	ah = G
R:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	ao = af
T:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	ce = ag
V:
	aL = ao
	aM = P
	ap = ce
	aN = ah
e:
	eY = m.G1
	if eY == 0 {
		goto W
	}
	aq = aL
	aO = t
	aP = aM
	aQ = i
	aR = ap
	aS = F
	aT = aN
	aU = H
X:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fv = m.G1
	if fv == 0 {
		goto aa
	}
	ck = aq
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
ab:
	fw = m.G1
	if fw == 0 {
		goto ac
	}
	as = ck
ad:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
af:
	fA = m.G1
	if fA == 0 {
		goto ag
	}
	cl = as
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	bd = a6
	be = a7
ah:
	fB = m.G1
	if fB == 0 {
		goto ai
	}
	at = cl
aj:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	fF = m.G1
	if fF == 0 {
		goto am
	}
	cm = at
	cn = a8
	bf = a9
	bg = ba
	bh = bb
	bi = bc
	bj = bd
	bk = be
an:
	fG = m.G1
	if fG == 0 {
		goto ao
	}
	au = cm
	av = cn
ap:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 10) != 0 {
		goto aq
	}
ar:
	fK = m.G1
	if fK == 0 {
		goto as
	}
	co = au
	bl = av
	bm = bf
	bn = bg
	bo = bh
	bp = bi
	bq = bj
	br = bk
at:
	fL = m.G1
	if fL == 0 {
		goto au
	}
	aw = co
av:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
ax:
	fP = m.G1
	if fP == 0 {
		goto ay
	}
	bs = aw
	bt = bl
	bu = bm
	bv = bn
	bw = bo
	bx = bp
	by = bq
	bz = br
f:
	fQ = m.G1
	if fQ == 0 {
		goto az
	}
	bA = bs
aA:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 12) != 0 {
		goto aB
	}
aC:
	fU = m.G1
	if fU == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 36
	ct = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = cu
	u = cC
	K = cv
	bB = cw
	bC = cx
	ax = cy
	ay = cz
	g = cA
	h = cB
	goto k
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = s
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 36
	m.StepsLeft = b
	return 0
l:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e = cJ
	goto m
n:
	cL = m.G0
	bD = cL - 48
	m.G0 = bD
	X = base.B2i32(4 <= uint32(C))
	c = bD
	goto o
p:
	if X != 0 {
		aq = C
		aO = u
		aP = K
		aQ = X
		aR = ax
		aS = ay
		aT = g
		aU = h
		goto X
	}
	Y = 16
	w = c + 36
	x = c + 32
	goto q
r:
	m.StepsLeft = b - 1
	cO = Fn6596(m, K, C, u, w, x)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = C
		k = u
		l = K
		n = Y
		o = w
		p = x
		q = g
		r = h
		s = 0
		goto a
	}
	d = cO
	goto s
t:
	Z = C
	goto u
v:
	if Z != 0 {
		bU = Z
		i = Y
		goto F
	}
	bF = u + 8
	cS = *(*int32)(unsafe.Add(a, uint32(bF)))
	az = bF
	y = cS
	goto w
x:
	cU = m.G1
	if cU == 2 {
		goto aE
	}
	D = y
aF:
	c1 = m.G1
	if c1 == 2 {
		goto aG
	}
	bG = 0
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
	aA = D
aJ:
	da = m.G1
	bI = 0
	if base.B2i32(da == bI)|base.B2i32(bG == bI) != 0 {
		goto aK
	}
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = 1
	dn = m.G1
	if dn == bL {
		j = az
		k = u
		l = d
		n = y
		o = w
		p = x
		q = g
		r = h
		s = bL
		goto a
	}
	aa = aB
	goto y
aE:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	D = c0
	goto aF
aN:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bJ
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bK
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aA
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bK
	aB = 0
	goto b
aG:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bG = c7
	goto aH
aI:
	if D&1 != 0 {
		goto aO
	}
	if D == 0 {
		goto c
	}
	if D&2 != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if bH&31 != 10 {
		goto c
	}
	aB = base.B2i32(bH&8192 == 0)
	goto b
aO:
	aB = int32(uint32(D) >> 31)
	goto b
c:
	c9 = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = c9
	goto aJ
aK:
	bJ = 0
	m.StepsLeft = b - 1
	Fn4959(m, aA, 16829728, bJ)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aN
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if aa != 0 {
		ck = aa
		a1 = u
		a2 = d
		a3 = y
		a4 = w
		a5 = x
		a6 = g
		a7 = h
		goto ab
	}
	ab = base.B2i32(y&1 == 0)
	goto A
B:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 2) != 0 {
		goto aP
	}
	bR = y
aQ:
	A = bR
	goto C
aP:
	dr = m.G1
	if dr == 2 {
		goto aR
	}
	ac = y
aS:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	bM = 0
aU:
	if base.B2i32(dy == 0)|base.B2i32(bM == 0) != 0 {
		goto aV
	}
	bO = ac
aW:
	dI = m.G1
	if dI == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dT = m.G1
	if dT == 1 {
		j = ab
		k = u
		l = d
		n = y
		o = w
		p = x
		q = g
		r = h
		s = 2
		goto a
	}
	bR = bQ
	goto aQ
aR:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ac = dx
	goto aS
aY:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bN
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bP
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ac
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + bP
	bQ = 0
	goto g
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bM = dF
	goto aU
aV:
	bN = 0
	m.StepsLeft = b - 1
	dG = Fn7348(m, ac, bN)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aY
	}
	bO = dG
	goto aW
aX:
	bQ = bO
	goto g
D:
	dV = base.B2i32(A == 0)
	if A == 0 {
		cl = dV
		a8 = u
		a9 = d
		ba = A
		bb = w
		bc = x
		bd = g
		be = h
		goto ah
	}
	bS = base.B2i32(1025 <= uint32(A))
	if 1025 <= uint32(A) {
		cm = bS
		cn = u
		bf = d
		bg = A
		bh = w
		bi = x
		bj = g
		bk = h
		goto an
	}
	bT = bS
	goto E
G:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = dY
	t = dX
	ad = c + 44
	L = c + 40
	goto H
I:
	m.StepsLeft = b - 1
	d0 = Fn6516(m, d, ad, L)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		j = f
		k = t
		l = d
		n = i
		o = ad
		p = L
		q = g
		r = h
		s = 3
		goto a
	}
	E = d0
	goto J
K:
	if E == 0 {
		co = f
		bl = t
		bm = d
		bn = i
		bo = E
		bp = L
		bq = g
		br = h
		goto at
	}
	N = f + t
	if uint32(N) < uint32(t) {
		bs = f
		bt = t
		bu = d
		bv = i
		bw = E
		bx = N
		by = g
		bz = h
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(d3) < uint32(N) {
		bs = f
		bt = t
		bu = d
		bv = i
		bw = E
		bx = N
		by = g
		bz = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	O = 2
	F = N
	G = c + 44
	H = c + 40
	goto L
M:
	m.StepsLeft = b - 1
	d5 = Fn6516(m, d, G, H)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		j = f
		k = t
		l = d
		n = i
		o = O
		p = F
		q = G
		r = H
		s = 4
		goto a
	}
	aC = d5
	goto N
O:
	ae = aC
	goto P
Q:
	if ae != 0 {
		aL = f
		aM = ae
		ap = O
		aN = G
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aD == 0 {
		aL = f
		aM = aD
		ap = O
		aN = G
		goto e
	}
	bV = base.I32_div_u_s(f, i)
	bW = base.B2i32(i*bV != f)
	bX = (bV + bW) * (i*3 + 13)
	af = bX + (f - base.B2i32(f != 0))
	P = aD
	ag = bX
	ah = bW
	goto R
S:
	Q = 0
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	ai = af
	bY = Q
	bZ = Q
	b0 = Q
	b1 = Q
a0:
	ek = m.G1
	if ek == 2 {
		goto a1
	}
	aj = Q
a2:
	er = m.G1
	if er == 0 {
		goto a3
	}
	S = bY
	T = bZ
	U = b0
	ak = b1
a4:
	ev = m.G1
	if ev == 0 {
		goto a5
	}
	al = ai
a6:
	ew = m.G1
	b6 = 0
	if base.B2i32(ew == b6)|base.B2i32(aj == b6) != 0 {
		goto a7
	}
	V = S
a8:
	ez = m.G1
	if ez == 0 {
		goto a9
	}
	I = al
	b8 = V
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	am = b8
bc:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aj == 1) != 0 {
		goto bd
	}
	J = am
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	aF = T
bg:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(aj == 2) != 0 {
		goto bh
	}
	aG = I
bi:
	eI = m.G1
	if eI == 0 {
		goto bj
	}
bk:
	cb = J
bl:
	eK = m.G1
	if eK == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eU = m.G1
	if eU == 1 {
		j = af
		k = t
		l = P
		n = i
		o = ag
		p = F
		q = ah
		r = H
		s = 5
		goto a
	}
	ao = cc
	goto T
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(R)))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ai = ef
	bY = ej
	bZ = eg
	b0 = eh
	b1 = ei
	goto a0
d:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aK
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ak
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	cc = 0
	goto h
a1:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aj = eq
	goto a2
a3:
	es = m.G0
	b2 = es - 16
	m.G0 = b2
	b3 = ai + 17
	b4 = 24
	if uint32(b4) < uint32(b3) {
		goto bn
	}
	aE = b4
bo:
	m.StepsLeft = b - 1
	et = Fn5675(m, aE)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, _consts[36]))
	S = base.B2i32(et == 0)
	T = aE
	U = b2
	ak = eu
	goto a4
bn:
	aE = b3
	goto bo
a5:
	if S != 0 {
		I = ai
		b8 = S
		goto ba
	}
	m.StepsLeft = b - 1
	b5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b5
	al = b5
	goto a6
a7:
	m.StepsLeft = b - 1
	ex = Fn5521(m, al, ak, 5, T)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aH = al
		aI = S
		aJ = T
		aK = 0
		goto d
	}
	V = ex
	goto a8
a9:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+16))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(V+12))) = b7
	cb = V
	goto bl
bb:
	m.StepsLeft = b - 1
	b9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = b9
	am = b9
	goto bc
bd:
	m.StepsLeft = b - 1
	eC = Fn5521(m, am, ak, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eD = m.G1
	if eD == ca {
		aH = I
		aI = am
		aJ = T
		aK = ca
		goto d
	}
	J = eC
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	aF = J + 16
	goto bg
bh:
	an = 1
	m.StepsLeft = b - 1
	eG = Fn5723(m, an, I, an, an)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == an {
		aH = I
		aI = J
		aJ = aF
		aK = 2
		goto d
	}
	aG = eG
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(eJ)
	goto bk
bm:
	m.G0 = U + 16
	cc = cb
	goto h
U:
	cd = 1
	m.StepsLeft = b - 1
	eW = Fn6521(m, ao, i, P, F, t, cd)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cd {
		j = ao
		k = t
		l = P
		n = i
		o = ag
		p = F
		q = ah
		r = H
		s = 6
		goto a
	}
	ce = eW
	goto V
W:
	m.G0 = c + 48
	m.StepsLeft = b
	return ap
Y:
	cf = 0
	e0 = m.G1
	if e0 == 2 {
		goto bp
	}
	ar = aq
	aW = cf
	aX = 3
bq:
	e8 = m.G1
	if e8 == 2 {
		goto br
	}
	aY = cf
bs:
	ff = m.G1
	cg = 0
	if base.B2i32(ff == cg)|base.B2i32(aY == cg) != 0 {
		goto bt
	}
	aZ = ar
bu:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aY == 1) != 0 {
		goto bv
	}
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
by:
	fu = m.G1
	if fu == 1 {
		j = aq
		k = aO
		l = aP
		n = aQ
		o = aR
		p = aS
		q = aT
		r = aU
		s = 7
		goto a
	}
	goto Z
bp:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ar = e5
	aW = e6
	aX = e7
	goto bq
i:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cj
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ci
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	goto by
br:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aY = fe
	goto bs
bt:
	m.StepsLeft = b - 1
	fg = Fn10703(m, ar, aW, aX)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		ci = ar
		cj = 0
		goto i
	}
	aZ = fg
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5130(m, aZ)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fj = m.G1
	if fj == ch {
		ci = aZ
		cj = ch
		goto i
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fx = *(*int32)(unsafe.Add(a, _consts[34]))
	as = fx
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4959(m, as, 16986644, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		j = as
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = a7
		s = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	fC = *(*int32)(unsafe.Add(a, _consts[34]))
	at = fC
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, at, 16985152, c)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		j = at
		k = a8
		l = a9
		n = ba
		o = bb
		p = bc
		q = bd
		r = be
		s = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1024
	fH = *(*int32)(unsafe.Add(a, _consts[34]))
	au = fH
	av = c + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16985125, av)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		j = au
		k = av
		l = bf
		n = bg
		o = bh
		p = bi
		q = bj
		r = bk
		s = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fM = *(*int32)(unsafe.Add(a, _consts[80]))
	aw = fM
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = aw
		k = bl
		l = bm
		n = bn
		o = bo
		p = bp
		q = bq
		r = br
		s = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fR = *(*int32)(unsafe.Add(a, _consts[34]))
	bA = fR
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, bA, 16986384, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		j = bA
		k = bt
		l = bu
		n = bv
		o = bw
		p = bx
		q = by
		r = bz
		s = 12
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ci, cj, ck, cl, cm, s, cn, co, cp, cq, cr, cs, c, e, h int32
	var av, bk, H, ct, cu, cv, cw, cx, cy, cz, g, cA, cB, bl, d, cC int32
	var bm, I, cD, cE, cF, cG, cH, J, cI, cJ, cK, cL, aw, bn, bo, bp int32
	var cM, cN, cO, cP, cQ, cR, cS, ax, cT, cU, ay, az, cV, bq, aA, br int32
	var bs, bt, cW, bu, v, aB, w, K, aC, L, cX, cY, bv, cZ, c0, c1 int32
	var bw, bx, aD, N, aE, c2, O, aF, aG, c3, by, c4, c5, bz, c6, bA int32
	var aH, c7, aI, bB, c8, bC, P, c9, bD, bE, bF, bG, da, db, dc, dd int32
	var de, df, Q, dg, dh, di, x, dj, R, dk, S, y, dl, dm, bH, dn int32
	var T, do, dp, U, V, dq, dr, ds, bI, dt, W, X, bJ, u, q, du int32
	var bK, dv, dw, aJ, dx, Y, dy, dz, dA, dB, dC, Z, dD, dE, dF, dG int32
	var aK, bL, bM, bN, dH, dI, dJ, dK, dL, dM, dN, aL, dO, dP, aM, aN int32
	var dQ, bO, aO, bP, bQ, bR, dR, bS, z, aP, A, aa, aQ, ab, dS, dT int32
	var bT, dU, dV, dW, bU, bV, aR, ac, aS, dX, ad, aT, aU, dY, bW, dZ int32
	var d0, bX, d1, bY, aV, d2, aW, bZ, d3, b0, ae, d4, b1, b2, b3, b4 int32
	var d5, d6, d7, d8, d9, ea, af, eb, ec, ed, B, ee, ag, ef, ah, C int32
	var eg, eh, ei, ai, ej, ek, aj, ak, el, em, en, b5, eo, aX, D, al int32
	var ep, eq, b6, aY, aZ, a0, er, es, am, et, eu, ev, b7, a1, a2, a3 int32
	var ew, ex, an, ey, ez, eA, a4, ao, E, F, eB, eC, ap, eD, eE, eF int32
	var b8, a5, a6, a7, eG, eH, aq, eI, eJ, eK, b9, a8, a9, ba, eL, eM int32
	var ar, eN, eO, eP, as, at, bb, bc, eQ, eR, bd, be, eS, eT, eU, i int32
	var j, k, l, n, o, eV, eW, eX, eY, eZ, e0, t, e1, e2, e3 int32
	var e4, r, e5, ca, f, cb, cc, cd, ce, cf, cg, ch, bf, bg, au, bh int64
	var bi, bj, p int64
	G = 0
	ci = m.G1
	if ci == 2 {
		goto j
	}
	c = l0
	e = l1
	h = l2
	av = G
	bk = G
	r = 0
	H = G
k:
	ct = m.G1
	if ct == 2 {
		goto l
	}
	g = G
m:
	cA = m.G1
	if cA == 0 {
		goto n
	}
	d = bk
o:
	cC = m.G1
	bm = 0
	if base.B2i32(cC == bm)|base.B2i32(g == bm) != 0 {
		goto p
	}
	R = av
q:
	dk = m.G1
	if dk == 0 {
		goto r
	}
	S = R
	y = H
s:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	T = S
u:
	do = m.G1
	if do == 0 {
		goto v
	}
	U = T
	V = y
w:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	bI = U
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	u = bI
	q = V
A:
	du = m.G1
	if du|u == 0 {
		goto B
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	ca = r
D:
	aJ = h
	f = ca
E:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ag = aJ
G:
	ef = m.G1
	if ef == 0 {
		goto H
	}
	ah = ag
	C = u
I:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ai = ah
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	aj = ai
	ak = C
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	b5 = c
O:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	b6 = b5
	aY = aj
	aZ = ak
	bf = f
	a0 = q
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
	am = b6
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	ev = m.G1
	if ev == 0 {
		goto V
	}
	b7 = am
	a1 = aY
	a2 = aZ
	bg = bf
	a3 = a0
W:
	ew = m.G1
	if ew == 0 {
		goto X
	}
	an = b7
Y:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	eA = m.G1
	if eA == 0 {
		goto ab
	}
	a4 = an
	ao = a1
	E = a2
	au = bg
	F = a3
f:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	ap = a4
ad:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	eF = m.G1
	if eF == 0 {
		goto ag
	}
	b8 = ap
	a5 = ao
	a6 = E
	bh = au
	a7 = F
ah:
	eG = m.G1
	if eG == 0 {
		goto ai
	}
	aq = b8
aj:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	eK = m.G1
	if eK == 0 {
		goto am
	}
	b9 = aq
	a8 = a5
	a9 = a6
	bi = bh
	ba = a7
an:
	eL = m.G1
	if eL == 0 {
		goto ao
	}
	ar = b9
ap:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	eP = m.G1
	if eP == 0 {
		goto as
	}
	as = ar
	at = a8
	bb = a9
	bj = bi
	bc = ba
g:
	eQ = m.G1
	if eQ == 0 {
		goto at
	}
	bd = as
	be = e
au:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	eU = m.G1
	if eU == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
j:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 32
	cm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	co = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e4 = *(*int64)(unsafe.Add(a, uint32(s)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cn
	e = cs
	h = co
	av = cp
	bk = cq
	r = e4
	H = cr
	goto k
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 32
	m.StepsLeft = b
	return
l:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	g = cz
	goto m
n:
	cB = m.G0
	bl = cB - 48
	m.G0 = bl
	d = bl
	goto o
p:
	I = 0
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	aw = c
	bn = I
	bo = I
	bp = I
az:
	cM = m.G1
	if cM == 2 {
		goto aA
	}
	ax = I
aB:
	cT = m.G1
	if cT == 0 {
		goto aC
	}
	ay = bn
	az = bp
aD:
	cV = m.G1
	if az != 0 {
		goto aE
	}
	bq = 1
aF:
	if bq == 0 {
		P = ay
		goto d
	}
	aA = aw
	br = ay
	bs = bo
	bt = az
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	w = aA
	K = br
	aC = bs
	L = bt
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
aK:
	cY = m.G1
	bv = 0
	if base.B2i32(cY == bv)|base.B2i32(ax == bv) != 0 {
		goto aL
	}
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
	aD = K
	N = aC
	aE = L
aQ:
	c2 = m.G1
	if c2 == 0 {
		goto aR
	}
	aG = aD
aS:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ax == 1) != 0 {
		goto aT
	}
aU:
	c5 = m.G1
	if c5 == 0 {
		goto aV
	}
	bz = aG
aW:
	c6 = m.G1
	if c6 == 0 {
		goto aX
	}
	bC = bz
aY:
	P = bC
d:
	c9 = m.G1
	if c9 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		i = c
		j = e
		k = h
		l = av
		p = r
		n = H
		o = 0
		goto a
	}
	R = x
	goto q
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = cI
	bn = cJ
	bo = cL
	bp = cK
	goto az
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bG
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bE
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	x = 0
	goto b
aA:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ax = cS
	goto aB
aC:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+8))))
	ay = 1
	az = cU & 128
	goto aD
aE:
	bq = cV
	goto aF
aH:
	bu = 0
	v = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if v == 2 {
		P = bu
		goto d
	}
	if v == 0 {
		goto a0
	}
	if v&3 != 0 {
		goto a1
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB&2048 != 0 {
		goto a2
	}
	w = v
	K = bu
	aC = aB
	L = aB&31 - 5
	goto aI
a0:
	x = 1
	goto b
a1:
	x = 1
	goto b
a2:
	x = 1
	goto b
aJ:
	switch L {
	case 0:
		P = K
		goto d
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5000(m, w, 16829921)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bD = K
		bE = aC
		bF = L
		bG = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bx = bw & -2
	aD = bx
	N = bw
	aE = bx
	goto aQ
aR:
	O = aD
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 19360848 {
		bz = O
		goto aW
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aF != 0 {
		O = aF
		goto a3
	}
	aG = aF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4999(m, aE, 19360848)
	a = m.M
	b = m.StepsLeft
	by = 1
	c4 = m.G1
	if c4 == by {
		bD = aG
		bE = N
		bF = aE
		bG = by
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bA = w + 20
	aH = 1
	if N&aH == 0 {
		goto a4
	}
	aI = bA
a5:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	c8 = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aA = aI
		br = aH
		bs = N
		bt = c8
		goto aG
	}
	bC = aH
	goto aY
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	aI = c7
	goto a5
aZ:
	x = P
	goto b
r:
	if R != 0 {
		b6 = c
		aY = h
		aZ = R
		bf = r
		a0 = H
		goto Q
	}
	S = d + 44
	y = d + 40
	goto s
t:
	m.StepsLeft = b - 1
	dm = Fn6516(m, c, S, y)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dn = m.G1
	if dn == bH {
		i = c
		j = e
		k = h
		l = S
		p = r
		n = y
		o = bH
		goto a
	}
	T = dm
	goto u
v:
	dp = base.B2i32(T == 0)
	if T == 0 {
		b7 = c
		a1 = h
		a2 = dp
		bg = r
		a3 = y
		goto W
	}
	U = d + 36
	V = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	dr = Fn6516(m, c, U, V)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = c
		j = e
		k = h
		l = U
		p = r
		n = V
		o = 2
		goto a
	}
	bI = dr
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = X + 8
	if uint32(bJ) < uint32(X) {
		a4 = c
		ao = h
		E = X
		au = r
		F = W
		goto f
	}
	if uint32(W) < uint32(bJ) {
		a4 = c
		ao = h
		E = X
		au = r
		F = W
		goto f
	}
	u = base.B2i32(h&1 == 0)
	q = W
	goto A
B:
	bK = h >> 1
	aJ = bK
	f = base.I64_extend_i32_s(bK)
	goto E
C:
	m.StepsLeft = b - 1
	e5 = Fn7351(m, h)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = c
		j = e
		k = h
		l = u
		p = r
		n = q
		o = 3
		goto a
	}
	ca = e5
	goto D
F:
	Y = 0
	dy = m.G1
	if dy == 2 {
		goto a6
	}
	aK = c
	bL = Y
	bM = Y
	bN = Y
a7:
	dH = m.G1
	if dH == 2 {
		goto a8
	}
	aL = Y
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	aM = bL
	aN = bN
bb:
	dQ = m.G1
	if aN != 0 {
		goto bc
	}
	bO = 1
bd:
	if bO == 0 {
		ae = aM
		goto e
	}
	aO = aK
	bP = aM
	bQ = bM
	bR = aN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	A = aO
	aa = bP
	aQ = bQ
	ab = bR
bg:
	dS = m.G1
	if dS == 0 {
		goto bh
	}
bi:
	dT = m.G1
	bT = 0
	if base.B2i32(dT == bT)|base.B2i32(aL == bT) != 0 {
		goto bj
	}
bk:
	dV = m.G1
	if dV == 0 {
		goto bl
	}
bm:
	dW = m.G1
	if dW == 0 {
		goto bn
	}
	aR = aa
	ac = aQ
	aS = ab
bo:
	dX = m.G1
	if dX == 0 {
		goto bp
	}
	aU = aR
bq:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aL == 1) != 0 {
		goto br
	}
bs:
	d0 = m.G1
	if d0 == 0 {
		goto bt
	}
	bX = aU
bu:
	d1 = m.G1
	if d1 == 0 {
		goto bv
	}
	b0 = bX
bw:
	ae = b0
e:
	d4 = m.G1
	if d4 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = c
		j = e
		k = aJ
		l = u
		p = f
		n = q
		o = 4
		goto a
	}
	ag = B
	goto G
a6:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = dD
	bL = dE
	bM = dG
	bN = dF
	goto a7
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = b4
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b2
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	B = 0
	goto c
a8:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aL = dN
	goto a9
ba:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	aM = 1
	aN = dP & 128
	goto bb
bc:
	bO = dQ
	goto bd
bf:
	bS = 0
	z = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	if z == 2 {
		ae = bS
		goto e
	}
	if z == 0 {
		goto by
	}
	if z&3 != 0 {
		goto bz
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP&2048 != 0 {
		goto bA
	}
	A = z
	aa = bS
	aQ = aP
	ab = aP&31 - 5
	goto bg
by:
	B = 1
	goto c
bz:
	B = 1
	goto c
bA:
	B = 1
	goto c
bh:
	switch ab {
	case 0:
		ae = aa
		goto e
	default:
	case 7:
		goto bm
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5000(m, A, 16829921)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		b1 = aa
		b2 = aQ
		b3 = ab
		b4 = 0
		goto i
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bU = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bV = bU & -2
	aR = bV
	ac = bU
	aS = bV
	goto bo
bp:
	ad = aR
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 19360848 {
		bX = ad
		goto bu
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aT != 0 {
		ad = aT
		goto bB
	}
	aU = aT
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4999(m, aS, 19360848)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dZ = m.G1
	if dZ == bW {
		b1 = aU
		b2 = ac
		b3 = aS
		b4 = bW
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bY = A + 20
	aV = 1
	if ac&aV == 0 {
		goto bC
	}
	aW = bY
bD:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	d3 = base.B2i32(bZ&128 == 0)
	if bZ&128 == 0 {
		aO = aW
		bP = aV
		bQ = ac
		bR = d3
		goto be
	}
	b0 = aV
	goto bw
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	aW = d2
	goto bD
bx:
	B = ae
	goto c
H:
	if ag != 0 {
		b8 = c
		a5 = ag
		a6 = u
		bh = f
		a7 = q
		goto ah
	}
	ah = d + 44
	C = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	eh = Fn6516(m, c, ah, C)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		i = c
		j = e
		k = ah
		l = C
		p = f
		n = q
		o = 5
		goto a
	}
	ai = eh
	goto K
L:
	ek = base.B2i32(ai == 0)
	if ai == 0 {
		b9 = c
		a8 = ek
		a9 = C
		bi = f
		ba = q
		goto an
	}
	aj = d + 36
	ak = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	em = Fn6516(m, c, aj, ak)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		i = c
		j = e
		k = aj
		l = ak
		p = f
		n = q
		o = 6
		goto a
	}
	b5 = em
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	al = D + 8
	if uint32(al) < uint32(D) {
		as = D
		at = aX
		bb = al
		bj = f
		bc = q
		goto g
	}
	if uint32(aX) < uint32(al) {
		as = D
		at = aX
		bb = al
		bj = f
		bc = q
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cb = 40
	cc = 65280
	cd = 56
	ce = 8
	cf = 4278190080
	cg = 24
	ch = 16711680
	*(*int64)(unsafe.Add(a, uint32(ep+D))) = int64(uint64(f)>>(uint(cb)%64))&cc | int64(uint64(f)>>(uint(cd)%64)) | (int64(uint64(f)>>(uint(ce)%64))&cf | int64(uint64(f)>>(uint(cg)%64))&ch) | (f&ch<<(uint(cg)%64) | f&cf<<(uint(ce)%64) | (f&cc<<(uint(cb)%64) | f<<(uint(cd)%64)))
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eq + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	es = *(*int32)(unsafe.Add(a, _consts[81]))
	am = es
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = am
		j = e
		k = aY
		l = aZ
		p = bf
		n = a0
		o = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ex = *(*int32)(unsafe.Add(a, _consts[80]))
	an = ex
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = an
		j = e
		k = a1
		l = a2
		p = bg
		n = a3
		o = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	eC = *(*int32)(unsafe.Add(a, _consts[34]))
	ap = eC
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16968778, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = ap
		j = e
		k = ao
		l = E
		p = au
		n = F
		o = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eH = *(*int32)(unsafe.Add(a, _consts[81]))
	aq = eH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = aq
		j = e
		k = a5
		l = a6
		p = bh
		n = a7
		o = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eM = *(*int32)(unsafe.Add(a, _consts[80]))
	ar = eM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = ar
		j = e
		k = a8
		l = a9
		p = bi
		n = ba
		o = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	eR = *(*int32)(unsafe.Add(a, _consts[34]))
	bd = eR
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, bd, 16968778, be)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = bd
		j = be
		k = at
		l = bb
		p = bj
		n = bc
		o = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ci, cj, ck, cl, cm, s, cn, co, cp, cq, cr, cs, c, e, h int32
	var av, bk, H, ct, cu, cv, cw, cx, cy, cz, g, cA, cB, bl, d, cC int32
	var bm, I, cD, cE, cF, cG, cH, J, cI, cJ, cK, cL, aw, bn, bo, bp int32
	var cM, cN, cO, cP, cQ, cR, cS, ax, cT, cU, ay, az, cV, bq, aA, br int32
	var bs, bt, cW, bu, v, aB, w, K, aC, L, cX, cY, bv, cZ, c0, c1 int32
	var bw, bx, aD, N, aE, c2, O, aF, aG, c3, by, c4, c5, bz, c6, bA int32
	var aH, c7, aI, bB, c8, bC, P, c9, bD, bE, bF, bG, da, db, dc, dd int32
	var de, df, Q, dg, dh, di, x, dj, R, dk, S, y, dl, dm, bH, dn int32
	var T, do, dp, U, V, dq, dr, ds, bI, dt, W, X, bJ, u, q, du int32
	var bK, dv, dw, aJ, dx, Y, dy, dz, dA, dB, dC, Z, dD, dE, dF, dG int32
	var aK, bL, bM, bN, dH, dI, dJ, dK, dL, dM, dN, aL, dO, dP, aM, aN int32
	var dQ, bO, aO, bP, bQ, bR, dR, bS, z, aP, A, aa, aQ, ab, dS, dT int32
	var bT, dU, dV, dW, bU, bV, aR, ac, aS, dX, ad, aT, aU, dY, bW, dZ int32
	var d0, bX, d1, bY, aV, d2, aW, bZ, d3, b0, ae, d4, b1, b2, b3, b4 int32
	var d5, d6, d7, d8, d9, ea, af, eb, ec, ed, B, ee, ag, ef, ah, C int32
	var eg, eh, ei, ai, ej, ek, aj, ak, el, em, en, b5, eo, aX, D, al int32
	var ep, eq, b6, aY, aZ, a0, er, es, am, et, eu, ev, b7, a1, a2, a3 int32
	var ew, ex, an, ey, ez, eA, a4, ao, E, F, eB, eC, ap, eD, eE, eF int32
	var b8, a5, a6, a7, eG, eH, aq, eI, eJ, eK, b9, a8, a9, ba, eL, eM int32
	var ar, eN, eO, eP, as, at, bb, bc, eQ, eR, bd, be, eS, eT, eU, i int32
	var j, k, l, n, o, eV, eW, eX, eY, eZ, e0, t, e1, e2, e3 int32
	var e4, r, e5, ca, f, cb, cc, cd, ce, cf, cg, ch, bf, bg, au, bh int64
	var bi, bj, p int64
	G = 0
	ci = m.G1
	if ci == 2 {
		goto j
	}
	c = l0
	e = l1
	h = l2
	av = G
	bk = G
	r = 0
	H = G
k:
	ct = m.G1
	if ct == 2 {
		goto l
	}
	g = G
m:
	cA = m.G1
	if cA == 0 {
		goto n
	}
	d = bk
o:
	cC = m.G1
	bm = 0
	if base.B2i32(cC == bm)|base.B2i32(g == bm) != 0 {
		goto p
	}
	R = av
q:
	dk = m.G1
	if dk == 0 {
		goto r
	}
	S = R
	y = H
s:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	T = S
u:
	do = m.G1
	if do == 0 {
		goto v
	}
	U = T
	V = y
w:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	bI = U
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	u = bI
	q = V
A:
	du = m.G1
	if du|u == 0 {
		goto B
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	ca = r
D:
	aJ = h
	f = ca
E:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ag = aJ
G:
	ef = m.G1
	if ef == 0 {
		goto H
	}
	ah = ag
	C = u
I:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ai = ah
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	aj = ai
	ak = C
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	b5 = c
O:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	b6 = b5
	aY = aj
	aZ = ak
	bf = f
	a0 = q
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
	am = b6
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	ev = m.G1
	if ev == 0 {
		goto V
	}
	b7 = am
	a1 = aY
	a2 = aZ
	bg = bf
	a3 = a0
W:
	ew = m.G1
	if ew == 0 {
		goto X
	}
	an = b7
Y:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	eA = m.G1
	if eA == 0 {
		goto ab
	}
	a4 = an
	ao = a1
	E = a2
	au = bg
	F = a3
f:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	ap = a4
ad:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	eF = m.G1
	if eF == 0 {
		goto ag
	}
	b8 = ap
	a5 = ao
	a6 = E
	bh = au
	a7 = F
ah:
	eG = m.G1
	if eG == 0 {
		goto ai
	}
	aq = b8
aj:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	eK = m.G1
	if eK == 0 {
		goto am
	}
	b9 = aq
	a8 = a5
	a9 = a6
	bi = bh
	ba = a7
an:
	eL = m.G1
	if eL == 0 {
		goto ao
	}
	ar = b9
ap:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	eP = m.G1
	if eP == 0 {
		goto as
	}
	as = ar
	at = a8
	bb = a9
	bj = bi
	bc = ba
g:
	eQ = m.G1
	if eQ == 0 {
		goto at
	}
	bd = as
	be = e
au:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	eU = m.G1
	if eU == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
j:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 32
	cm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	co = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e4 = *(*int64)(unsafe.Add(a, uint32(s)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cn
	e = cs
	h = co
	av = cp
	bk = cq
	r = e4
	H = cr
	goto k
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 32
	m.StepsLeft = b
	return
l:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	g = cz
	goto m
n:
	cB = m.G0
	bl = cB - 48
	m.G0 = bl
	d = bl
	goto o
p:
	I = 0
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	aw = c
	bn = I
	bo = I
	bp = I
az:
	cM = m.G1
	if cM == 2 {
		goto aA
	}
	ax = I
aB:
	cT = m.G1
	if cT == 0 {
		goto aC
	}
	ay = bn
	az = bp
aD:
	cV = m.G1
	if az != 0 {
		goto aE
	}
	bq = 1
aF:
	if bq == 0 {
		P = ay
		goto d
	}
	aA = aw
	br = ay
	bs = bo
	bt = az
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	w = aA
	K = br
	aC = bs
	L = bt
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
aK:
	cY = m.G1
	bv = 0
	if base.B2i32(cY == bv)|base.B2i32(ax == bv) != 0 {
		goto aL
	}
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
	aD = K
	N = aC
	aE = L
aQ:
	c2 = m.G1
	if c2 == 0 {
		goto aR
	}
	aG = aD
aS:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ax == 1) != 0 {
		goto aT
	}
aU:
	c5 = m.G1
	if c5 == 0 {
		goto aV
	}
	bz = aG
aW:
	c6 = m.G1
	if c6 == 0 {
		goto aX
	}
	bC = bz
aY:
	P = bC
d:
	c9 = m.G1
	if c9 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		i = c
		j = e
		k = h
		l = av
		p = r
		n = H
		o = 0
		goto a
	}
	R = x
	goto q
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = cI
	bn = cJ
	bo = cL
	bp = cK
	goto az
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bG
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bE
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	x = 0
	goto b
aA:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ax = cS
	goto aB
aC:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+8))))
	ay = 1
	az = cU & 128
	goto aD
aE:
	bq = cV
	goto aF
aH:
	bu = 0
	v = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if v == 2 {
		P = bu
		goto d
	}
	if v == 0 {
		goto a0
	}
	if v&3 != 0 {
		goto a1
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB&2048 != 0 {
		goto a2
	}
	w = v
	K = bu
	aC = aB
	L = aB&31 - 5
	goto aI
a0:
	x = 1
	goto b
a1:
	x = 1
	goto b
a2:
	x = 1
	goto b
aJ:
	switch L {
	case 0:
		P = K
		goto d
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5000(m, w, 16829921)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bD = K
		bE = aC
		bF = L
		bG = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bx = bw & -2
	aD = bx
	N = bw
	aE = bx
	goto aQ
aR:
	O = aD
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 19360848 {
		bz = O
		goto aW
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aF != 0 {
		O = aF
		goto a3
	}
	aG = aF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4999(m, aE, 19360848)
	a = m.M
	b = m.StepsLeft
	by = 1
	c4 = m.G1
	if c4 == by {
		bD = aG
		bE = N
		bF = aE
		bG = by
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bA = w + 20
	aH = 1
	if N&aH == 0 {
		goto a4
	}
	aI = bA
a5:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	c8 = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aA = aI
		br = aH
		bs = N
		bt = c8
		goto aG
	}
	bC = aH
	goto aY
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	aI = c7
	goto a5
aZ:
	x = P
	goto b
r:
	if R != 0 {
		b6 = c
		aY = h
		aZ = R
		bf = r
		a0 = H
		goto Q
	}
	S = d + 44
	y = d + 40
	goto s
t:
	m.StepsLeft = b - 1
	dm = Fn6516(m, c, S, y)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dn = m.G1
	if dn == bH {
		i = c
		j = e
		k = h
		l = S
		p = r
		n = y
		o = bH
		goto a
	}
	T = dm
	goto u
v:
	dp = base.B2i32(T == 0)
	if T == 0 {
		b7 = c
		a1 = h
		a2 = dp
		bg = r
		a3 = y
		goto W
	}
	U = d + 36
	V = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	dr = Fn6516(m, c, U, V)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = c
		j = e
		k = h
		l = U
		p = r
		n = V
		o = 2
		goto a
	}
	bI = dr
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = X + 8
	if uint32(bJ) < uint32(X) {
		a4 = c
		ao = h
		E = X
		au = r
		F = W
		goto f
	}
	if uint32(W) < uint32(bJ) {
		a4 = c
		ao = h
		E = X
		au = r
		F = W
		goto f
	}
	u = base.B2i32(h&1 == 0)
	q = W
	goto A
B:
	bK = h >> 1
	aJ = bK
	f = base.I64_extend_i32_s(bK)
	goto E
C:
	m.StepsLeft = b - 1
	e5 = Fn7350(m, h)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = c
		j = e
		k = h
		l = u
		p = r
		n = q
		o = 3
		goto a
	}
	ca = e5
	goto D
F:
	Y = 0
	dy = m.G1
	if dy == 2 {
		goto a6
	}
	aK = c
	bL = Y
	bM = Y
	bN = Y
a7:
	dH = m.G1
	if dH == 2 {
		goto a8
	}
	aL = Y
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	aM = bL
	aN = bN
bb:
	dQ = m.G1
	if aN != 0 {
		goto bc
	}
	bO = 1
bd:
	if bO == 0 {
		ae = aM
		goto e
	}
	aO = aK
	bP = aM
	bQ = bM
	bR = aN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	A = aO
	aa = bP
	aQ = bQ
	ab = bR
bg:
	dS = m.G1
	if dS == 0 {
		goto bh
	}
bi:
	dT = m.G1
	bT = 0
	if base.B2i32(dT == bT)|base.B2i32(aL == bT) != 0 {
		goto bj
	}
bk:
	dV = m.G1
	if dV == 0 {
		goto bl
	}
bm:
	dW = m.G1
	if dW == 0 {
		goto bn
	}
	aR = aa
	ac = aQ
	aS = ab
bo:
	dX = m.G1
	if dX == 0 {
		goto bp
	}
	aU = aR
bq:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aL == 1) != 0 {
		goto br
	}
bs:
	d0 = m.G1
	if d0 == 0 {
		goto bt
	}
	bX = aU
bu:
	d1 = m.G1
	if d1 == 0 {
		goto bv
	}
	b0 = bX
bw:
	ae = b0
e:
	d4 = m.G1
	if d4 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = c
		j = e
		k = aJ
		l = u
		p = f
		n = q
		o = 4
		goto a
	}
	ag = B
	goto G
a6:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = dD
	bL = dE
	bM = dG
	bN = dF
	goto a7
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = b4
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b2
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	B = 0
	goto c
a8:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aL = dN
	goto a9
ba:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	aM = 1
	aN = dP & 128
	goto bb
bc:
	bO = dQ
	goto bd
bf:
	bS = 0
	z = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	if z == 2 {
		ae = bS
		goto e
	}
	if z == 0 {
		goto by
	}
	if z&3 != 0 {
		goto bz
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP&2048 != 0 {
		goto bA
	}
	A = z
	aa = bS
	aQ = aP
	ab = aP&31 - 5
	goto bg
by:
	B = 1
	goto c
bz:
	B = 1
	goto c
bA:
	B = 1
	goto c
bh:
	switch ab {
	case 0:
		ae = aa
		goto e
	default:
	case 7:
		goto bm
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5000(m, A, 16829921)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		b1 = aa
		b2 = aQ
		b3 = ab
		b4 = 0
		goto i
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bU = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bV = bU & -2
	aR = bV
	ac = bU
	aS = bV
	goto bo
bp:
	ad = aR
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 19360848 {
		bX = ad
		goto bu
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aT != 0 {
		ad = aT
		goto bB
	}
	aU = aT
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4999(m, aS, 19360848)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dZ = m.G1
	if dZ == bW {
		b1 = aU
		b2 = ac
		b3 = aS
		b4 = bW
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bY = A + 20
	aV = 1
	if ac&aV == 0 {
		goto bC
	}
	aW = bY
bD:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	d3 = base.B2i32(bZ&128 == 0)
	if bZ&128 == 0 {
		aO = aW
		bP = aV
		bQ = ac
		bR = d3
		goto be
	}
	b0 = aV
	goto bw
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	aW = d2
	goto bD
bx:
	B = ae
	goto c
H:
	if ag != 0 {
		b8 = c
		a5 = ag
		a6 = u
		bh = f
		a7 = q
		goto ah
	}
	ah = d + 44
	C = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	eh = Fn6516(m, c, ah, C)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		i = c
		j = e
		k = ah
		l = C
		p = f
		n = q
		o = 5
		goto a
	}
	ai = eh
	goto K
L:
	ek = base.B2i32(ai == 0)
	if ai == 0 {
		b9 = c
		a8 = ek
		a9 = C
		bi = f
		ba = q
		goto an
	}
	aj = d + 36
	ak = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	em = Fn6516(m, c, aj, ak)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		i = c
		j = e
		k = aj
		l = ak
		p = f
		n = q
		o = 6
		goto a
	}
	b5 = em
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	al = D + 8
	if uint32(al) < uint32(D) {
		as = D
		at = aX
		bb = al
		bj = f
		bc = q
		goto g
	}
	if uint32(aX) < uint32(al) {
		as = D
		at = aX
		bb = al
		bj = f
		bc = q
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cb = 40
	cc = 65280
	cd = 56
	ce = 8
	cf = 4278190080
	cg = 24
	ch = 16711680
	*(*int64)(unsafe.Add(a, uint32(ep+D))) = int64(uint64(f)>>(uint(cb)%64))&cc | int64(uint64(f)>>(uint(cd)%64)) | (int64(uint64(f)>>(uint(ce)%64))&cf | int64(uint64(f)>>(uint(cg)%64))&ch) | (f&ch<<(uint(cg)%64) | f&cf<<(uint(ce)%64) | (f&cc<<(uint(cb)%64) | f<<(uint(cd)%64)))
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eq + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	es = *(*int32)(unsafe.Add(a, _consts[81]))
	am = es
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = am
		j = e
		k = aY
		l = aZ
		p = bf
		n = a0
		o = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ex = *(*int32)(unsafe.Add(a, _consts[80]))
	an = ex
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = an
		j = e
		k = a1
		l = a2
		p = bg
		n = a3
		o = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	eC = *(*int32)(unsafe.Add(a, _consts[34]))
	ap = eC
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16968778, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = ap
		j = e
		k = ao
		l = E
		p = au
		n = F
		o = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eH = *(*int32)(unsafe.Add(a, _consts[81]))
	aq = eH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = aq
		j = e
		k = a5
		l = a6
		p = bh
		n = a7
		o = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eM = *(*int32)(unsafe.Add(a, _consts[80]))
	ar = eM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = ar
		j = e
		k = a8
		l = a9
		p = bi
		n = ba
		o = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	eR = *(*int32)(unsafe.Add(a, _consts[34]))
	bd = eR
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, bd, 16968778, be)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = bd
		j = be
		k = at
		l = bb
		p = bj
		n = bc
		o = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var d, p, q, r, g, c, Z, aa, ab, bl, bm, bn, bo, bp, bq, br int32
	var s, bs, bt, t, ac, bu, bv, ad, ae, D, af, ag, ah, bw, bx, ai int32
	var by, bz, E, aj, u, h, bA, ak, al, am, an, bB, F, bC, G, H int32
	var ao, ap, I, v, J, w, bD, aq, bE, bF, i, bG, ar, as, at, au int32
	var av, bH, bI, aw, bJ, bK, x, ax, ay, bL, bM, K, az, aA, aB, bN int32
	var aC, aD, aE, aF, aG, aH, j, y, k, l, n, bO, bP, aI, bQ, bR int32
	var bS, bT, bU, aJ, bV, bW, L, z, bX, bY, bZ, b0, b1, b2, b3, aK int32
	var b4, b5, aL, b6, aM, b7, b8, b9, ca, cb, cc, cd, ce, aN, cf, cg int32
	var ch, aO, ci, cj, ck, aP, N, cl, aQ, aR, aS, O, cm, P, cn, Q int32
	var aT, aU, aV, co, cp, A, cq, cr, B, aW, aX, aY, aZ, cs, ct, a0 int32
	var a1, a2, R, cu, cv, cw, S, a3, a4, a5, cx, cy, cz, T, U, V int32
	var W, X, Y, cA, cB, cC, cD, cE, cF, f, cG, cH, cI int32
	var C, a6 int64
	o = 0
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	d = l0
	p = l1
	q = l2
	r = l3
	g = l4
	c = l5
	Z = o
	aa = o
	ab = o
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	s = o
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	v = Z
	J = aa
	w = ab
l:
	bD = m.G1
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(s == aq) != 0 {
		goto m
	}
	i = v
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	j = p
	y = q
	k = r
	l = i
	n = J
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
r:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
v:
	ck = m.G1
	if ck != 0 {
		goto w
	}
	aP = 2
x:
	N = aP
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	aR = j
A:
	aS = aR
	O = N
B:
	cm = m.G1
	if cm != 0 {
		goto C
	}
	P = base.B2i32(c <= 0)
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	S = P
	a3 = k
	a4 = l
	a5 = O
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
b:
	cz = m.G1
	if cz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 36
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bc
	p = bk
	q = bd
	r = be
	g = bf
	c = bg
	Z = bh
	aa = bi
	ab = bj
	goto h
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = Y
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 36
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
	s = br
	goto j
k:
	bt = m.G0
	t = bt - 16
	m.G0 = t
	if c == 0 {
		u = d
		goto c
	}
	if c&1 != 0 {
		goto J
	}
	ae = c
	D = d
K:
	if c == 1 {
		u = D
		goto c
	}
	af = ae
	ag = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	bw = *(*int32)(unsafe.Add(a, uint32(ag+ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+104)))
	ai = *(*int32)(unsafe.Add(a, uint32(bx+ah)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ai+86))))
	if by&32 != 0 {
		goto M
	}
	E = 0
N:
	aj = af - 2
	if aj != 0 {
		af = aj
		ag = E
		goto L
	}
	u = E
c:
	h = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if bA&32 != 0 {
		goto O
	}
P:
	C = *(*int64)(unsafe.Add(a, uint32(h+16)))
	al = base.I32_wrap_i64(C)
	a6 = C & 1
	if a6 == 0 {
		goto Q
	}
	am = h + 17
R:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bB = base.B2i32(an&64 == 0)
	if an&64 == 0 {
		H = bB
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a6 == 0 {
		goto S
	}
	if C&16384 == 0 {
		G = 0
		goto e
	}
	G = base.I32_wrap_i64(int64(uint64(C)>>40))&255 - 1
e:
	if F-G == g {
		ao = F
		ap = 31
		goto T
	}
	H = F
d:
	ao = H
	ap = 29
T:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c<<(uint(I)%32) | I
	*(*int32)(unsafe.Add(a, uint32(t))) = g<<(uint(I)%32) + 5
	v = ap
	J = ao
	w = t
	goto l
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ac+86))))
	if bu&32 != 0 {
		goto U
	}
	ad = 0
V:
	ae = c - 1
	D = ad
	goto K
U:
	bv = *(*int32)(unsafe.Add(a, uint32(ac+104)))
	ad = bv
	goto V
M:
	bz = *(*int32)(unsafe.Add(a, uint32(ai+104)))
	E = bz
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(h+108)))
	if u != ak {
		H = ak
		goto d
	}
	goto P
Q:
	am = al
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, uint32(al+20)))
	G = bC
	goto e
m:
	m.StepsLeft = b - 1
	bE = Fn6655(m, d, q, r, v, 2, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		T = p
		U = q
		V = r
		W = v
		X = J
		Y = 0
		goto a
	}
	i = bE
	goto n
o:
	ar = p + 12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = as
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	*(*int32)(unsafe.Add(a, uint32(as+4))) = i
	if c <= 0 {
		K = d
		goto f
	}
	if c != 1 {
		goto W
	}
	ay = d
X:
	bL = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+104)))
	K = bM
f:
	az = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aA = az - -64
	aB = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if 20 <= uint32(aB+3) {
		goto Y
	}
	aC = aA
Z:
	aD = 1
	aE = aB - g
	aF = aC + int32(uint32(aE)>>2)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = aE << (uint(aD) % 32) & 6
	j = int32(uint32(aG)>>(uint(aH)%32)) & 3
	y = aG
	k = aF
	l = aH
	n = aD
	goto p
W:
	at = c & 2147483646
	au = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	bH = *(*int32)(unsafe.Add(a, uint32(au+av)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+104)))
	aw = *(*int32)(unsafe.Add(a, uint32(bI+av)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+86))))
	if bJ&32 != 0 {
		goto ab
	}
	x = 0
ac:
	ax = at - 2
	if ax != 0 {
		at = ax
		au = x
		goto aa
	}
	if c&1 == 0 {
		K = x
		goto f
	}
	ay = x
	goto X
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(aw+104)))
	x = bK
	goto ac
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = bN
	goto Z
q:
	switch j - 1 {
	case 0:
		goto v
	case 1:
		aS = j
		O = n
		goto B
	case 2:
	default:
		N = n
		goto y
	}
	goto r
s:
	aI = 0
	bQ = m.G1
	if bQ == 2 {
		goto ad
	}
	L = 16883389
	z = aI
ae:
	bX = m.G1
	if bX == 2 {
		goto af
	}
	aK = aI
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
ai:
	b6 = m.G1
	aM = 0
	if base.B2i32(b6 == aM)|base.B2i32(aK == aM) != 0 {
		goto aj
	}
ak:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
am:
	aO = 1
	ci = m.G1
	if ci == aO {
		T = j
		U = y
		V = k
		W = l
		X = n
		Y = aO
		goto a
	}
	goto t
ad:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	L = bV
	z = bW
	goto ae
an:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = z
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	goto am
af:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aK = b3
	goto ag
ah:
	b5 = m.G0
	aL = b5 - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = z
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4987(m, L, z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto an
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aP = n
	goto x
z:
	aQ = int32(int64(int32(int64(int32(3)<<(uint(l)%32))^int64(int32(-1)))&y) | int64(N<<(uint(l)%32)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aQ)
	aR = aQ
	goto A
C:
	P = aS
	goto D
E:
	if P != 0 {
		goto b
	}
	if c != 1 {
		goto ao
	}
	aX = k
	aY = d
	aZ = O
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+104)))
	a0 = aX
	a1 = ct
	a2 = aZ
aq:
	R = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(R+24)))
	cv = *(*int32)(unsafe.Add(a, uint32(R+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(cu+(cv-g)<<2)))
	S = cw
	a3 = a0
	a4 = R
	a5 = a2
	goto F
ao:
	Q = c & 1
	aT = c & 2147483646
	aU = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 4
	co = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+104)))
	A = *(*int32)(unsafe.Add(a, uint32(cp+aV)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(A+86))))
	if cq&32 != 0 {
		goto as
	}
	B = 0
at:
	aW = aT - 2
	if aW != 0 {
		aT = aW
		aU = B
		goto ar
	}
	if Q == 0 {
		a0 = Q
		a1 = B
		a2 = A
		goto aq
	}
	aX = Q
	aY = B
	aZ = A
	goto ap
as:
	cr = *(*int32)(unsafe.Add(a, uint32(A+104)))
	B = cr
	goto at
G:
	m.StepsLeft = b - 1
	Fn6668(m, d, c, S)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		T = S
		U = y
		V = a3
		W = a4
		X = a5
		Y = 2
		goto a
	}
	goto b
H:
	m.G0 = w + 16
	goto I
}
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aS, aT, aU, aV, aW, j, aX, aY, aZ, a0, a1, a2, w, g, P int32
	var Q, x, y, a3, a4, a5, a6, a7, a8, a9, R, ba, z, S, T, A int32
	var U, p, bb, q, bc, V, bd, k, r, c, d, be, B, W, bf, C int32
	var D, bg, X, bh, s, Y, Z, aa, bi, t, ab, ac, bj, ad, bk, ae int32
	var E, af, bl, ag, bm, ah, bn, bo, bp, ai, aj, F, ak, bq, al, br int32
	var bs, bt, bu, bv, am, bw, bx, e, f, an, ao, ap, u, G, by, aq int32
	var ar, bz, bA, bB, bC, bD, as, bE, bF, H, at, bG, bH, bI, bJ, bK int32
	var bL, bM, au, bN, bO, v, bP, I, J, bQ, av, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aw, bZ, b0, b1, b2, b3, ax, ay, az, aA, b4, aB, aC int32
	var aD, aE, aF, b5, h, b6, aG, aH, b7, K, L, b8, b9, N, aI, ca int32
	var aJ, aK, aL, O, cb, aM, cc, aN, aO, aP, o, aQ, aR, l, cd, ce int32
	var cf, cg, ch, ci, cj, n, ck, cl, cm int32
	i = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	w = l0
	g = l2
	P = i
	Q = i
	x = i
	y = i
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	R = i
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	A = P
	U = Q
	p = i
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	u = A
	G = U
l:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(R == aq) != 0 {
		goto m
	}
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	ax = u
	ay = G
	az = x
	aA = y
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	aC = ay
	aD = aA
r:
	aE = aC
	aF = aD
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	aR = aF
u:
	l = aR
b:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 24
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = aX
	g = a2
	P = aY
	Q = aZ
	x = a0
	y = a1
	goto f
w:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	R = a9
	goto h
i:
	if g != 0 {
		z = l1 + 4
		S = *(*int32)(unsafe.Add(a, uint32(z)))
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(z))) = T
		A = T
		U = S
		p = z
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	if A == 0 {
		goto x
	}
y:
	k = 0
	r = g
	c = g
	d = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		l = k
		goto b
	default:
		e = c
		f = d
	}
a:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		r = e
		c = an
		d = f
		goto z
	}
	ao = e
	ap = f
C:
	if ap != 0 {
		l = k
		goto b
	}
	aE = ao
	aF = k
	goto s
D:
	u = q
	G = bc
	goto l
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = base.B2i32(1073741824 <= uint32(q))
	if 1073741824 <= uint32(q) {
		goto D
	}
	V = q << 2
	if V != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 1
	goto y
E:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	base.MemoryFill(m, bd, int32(0), V)
	goto F
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if F&8 != 0 {
		l = k
		goto b
	}
	ak = 12
	bq = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	al = bq << 2
	br = *(*int32)(unsafe.Add(a, uint32(l1+ak)))
	bs = *(*int32)(unsafe.Add(a, uint32(al+br)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs == bt {
		goto G
	}
	am = 0
H:
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bw <= am {
		goto I
	}
	if d != 0 {
		goto J
	}
	bx = base.B2i32(F&32 == 0)
	if F&32 == 0 {
		ax = r
		ay = bx
		az = c
		aA = k
		goto p
	}
	e = r
	f = c
	goto a
B:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B == 10 {
		goto K
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))))
	if W == 0 {
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[83]))))
	C = bf + 19365824
	D = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bg == 79 {
		goto N
	}
	X = D + 4
	if X != W<<2 {
		C = C + 1
		D = X
		goto M
	}
	e = c
	f = d
	goto a
K:
	ao = c
	ap = d
	goto C
L:
	e = c
	f = d
	goto a
N:
	bh = *(*int32)(unsafe.Add(a, uint32(c+24)))
	s = *(*int32)(unsafe.Add(a, uint32(D+bh)))
	if s == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = 12
	aa = s + Z
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = bi << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	ac = t + ab
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if Y == bj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(t+ae))) = 0
	E = ae
	af = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(t+E))) = af
	if s != d {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ag = 0
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	ah = bm << 2
	bn = *(*int32)(unsafe.Add(a, uint32(ab+ah)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == bo {
		goto S
	}
	ai = ag
T:
	if ai < bl {
		goto U
	}
	aj = ag
V:
	e = c
	f = aj
	goto a
O:
	e = c
	f = d
	goto a
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(t+ad)))
	E = ad
	af = bk + 1
	goto Q
R:
	e = c
	f = d
	goto a
S:
	bp = *(*int32)(unsafe.Add(a, uint32(ah+E)))
	ai = bp
	goto T
U:
	aj = d
	goto V
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(al+bu)))
	am = bv
	goto H
I:
	e = r
	f = d
	goto a
J:
	m.StepsLeft = b
	return 0
m:
	ar = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	H = 4
	at = ar
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	au = ar
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	I = H
	J = at
ab:
	bQ = m.G1
	av = 0
	if base.B2i32(bQ == av)|base.B2i32(au == av) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 1 {
		goto w
	}
	goto n
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	H = bE
	at = bF
	goto X
ag:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	goto af
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	au = bM
	goto Z
aa:
	bO = m.G0
	v = bO - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	I = bP
	J = v
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, I, 16960390, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aB = 0
	if g == az {
		l = aB
		goto b
	}
	aC = ax
	aD = aB
	goto r
t:
	h = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b6 != 2 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[82]))))
	if aH == 0 {
		goto d
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[83]))))
	K = b7 + 19365824
	L = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch b8 - 67 {
	case 0:
		goto aj
	default:
	case 12:
		goto ak
	}
c:
	aN = L + 4
	if aH<<2 != aN {
		K = K + 1
		L = aN
		goto ai
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = 4
	o = *(*int32)(unsafe.Add(a, uint32(h+aP)))
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = o
	if o != 0 {
		goto al
	}
am:
	aQ = 1
	if h == aE {
		l = aQ
		goto b
	}
	if o != 0 {
		h = o
		goto ah
	}
	aR = aQ
	goto u
aj:
	cb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aM = cb + 96
	cc = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc - 1
	goto c
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	N = *(*int32)(unsafe.Add(a, uint32(L+b9)))
	aI = N + 28
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aL = 4
	O = *(*int32)(unsafe.Add(a, uint32(N+aL)))
	*(*int32)(unsafe.Add(a, uint32(aK+aL))) = O
	if O == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aK
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aO
	goto am
v:
	m.StepsLeft = b
	return l
}
func Fn7159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, il, im, in, io, ip, e, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, aM, aN, q, dy, bM, bN, dz, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, iH, iI, iJ, iK, iL, iM, iN int32
	var u, iO, dA, bY, d, bZ, iP, dB, b0, iQ, iR, iS, iT, iU, b1, iV int32
	var iW, iX, aO, dC, dD, iY, iZ, i0, i1, i2, i3, i4, dE, i5, dF, aP int32
	var z, i6, dG, b2, b3, b4, i7, dH, i8, i9, aQ, ja, jb, dI, dJ, dK int32
	var jc, dL, jd, dM, je, jf, jg, jh, ji, jj, b5, jk, jl, jm, dN, jn int32
	var c, jo, jp, dO, ak, aR, dP, dQ, b6, jq, aS, dR, dS, b7, aT, b8 int32
	var b9, ca, aU, dT, aV, aW, al, dU, aX, dV, dW, dX, dY, o, r, p int32
	var s, t, k, g, l, dZ, h, i, am, an, ao, jr, aY, js, d0, jt int32
	var ju, A, Y, d1, v, d2, aZ, d3, d4, cb, cc, d5, a0, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, cd, jv, el, jw int32
	var em, jx, en, ap, ce, eo, cf, a1, a2, a3, ep, eq, er, es, et, cg int32
	var ch, ci, cj, a4, eu, ev, ew, ck, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, cl, Z, a5, B, cm, eL, jy, aq, jz, eM int32
	var jA, eN, jB, eO, cn, eP, aa, ar, a6, eQ, jC, eR, jD, eS, jE, eT int32
	var co, eU, eV, eW, eX, eY, jF, a7, n, as, C, jG, jH, eZ, jI, e0 int32
	var jJ, jK, ab, e1, w, e2, a8, e3, e4, cp, cq, e5, a9, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, cr, jL, fl, jM int32
	var fm, jN, fn, at, cs, fo, ct, ba, bb, bc, fp, fq, fr, fs, ft, cu int32
	var cv, cw, cx, bd, fu, fv, fw, cy, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, cz, ac, be, D, cA, fL, jO, au, jP, fM int32
	var jQ, fN, jR, fO, cB, fP, ad, av, bf, fQ, jS, fR, jT, fS, jU, fT int32
	var cC, fU, fV, fW, fX, fY, jV, fZ, bg, aw, ax, jW, jX, jY, cD, jZ int32
	var cE, ay, az, aA, j0, j1, ae, f0, x, f1, bh, f2, f3, cF, cG, f4 int32
	var bi, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var cH, j2, gk, j3, gl, j4, gm, aB, cI, gn, cJ, bj, bk, bl, gp, gq int32
	var gr, gs, gt, cK, cL, cM, cN, bm, gu, gv, gw, cO, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, cP, af, bn, E, cQ, gL int32
	var j5, aC, j6, gM, j7, gN, j8, gO, cR, gP, ag, aD, bo, gQ, j9, gR int32
	var ka, gS, kb, gT, cS, gU, gV, gW, gX, gY, gZ, kc, bp, aE, aF, aG int32
	var kd, ke, kf, g0, kg, bq, kh, F, ah, g1, y, g2, br, g3, g4, cT int32
	var cU, g5, bs, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, cV, ki, hl, kj, hm, kk, hn, aH, cW, ho, cX, bt, bu, bv int32
	var hp, hq, hr, hs, ht, cY, cZ, c0, c1, bw, hu, hv, hw, c2, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, c3, ai, bx, G int32
	var c4, hL, kl, aI, km, hM, kn, hN, ko, hO, c5, hP, aj, aJ, by, hQ int32
	var kp, hR, kq, hS, kr, hT, c6, hU, hV, hW, hX, hY, ks, hZ, bz, bA int32
	var bB, kt, ku, kv, h0, h1, h2, h3, kw, c7, c8, c9, da, db, dc, dd int32
	var de, kx, h4, ky, kz, kA, kB, kC, df, kD, kE, kF, aK, dg, h5, kG int32
	var kH, kI, kJ, kK, kL, kM, dh, kN, kO, bC, h6, kP, h7, h8, kQ, kR int32
	var kS, kT, di, kU, h9, kV, kW, ia, ib, kX, kY, kZ, k0, k1, k2, dj int32
	var k3, k4, k5, k6, k7, dk, dl, dm, dn, do, dp, dq, dr, k8, ic, k9 int32
	var la, lb, lc, ld, ds, le, lf, lg, aL, dt, id, lh, li, lj, lk, ll int32
	var lm, ln, du, lo, lp, bD, ie, lq, ig, ih, lr, ls, lt, lu, dv, lv int32
	var ii, lw, lx, ij, ik, ly, lz, lA, lB, lC, lD, dw, lE, lF, lG, lH int32
	var lI, bE, bF, bG, bH, bI, bJ, bK, bL, lJ, dx, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, lK, lL, lM, lN, lO int32
	var lP, f, lQ, lR, lS int32
	_, _, _, _ = jy, jO, j5, kl
	j = 0
	il = m.G1
	if il == 2 {
		goto R
	}
	aM = l0
	aN = l1
	q = l2
	dy = j
	bM = j
	bN = j
	dz = j
	bO = j
	bP = j
	bQ = j
	bR = j
	bS = j
	bT = j
	bU = j
	bV = j
	bW = j
	bX = j
S:
	iH = m.G1
	if iH == 2 {
		goto T
	}
	u = j
U:
	iO = m.G1
	if iO == 0 {
		goto V
	}
	d = dy
	bZ = dz
W:
	iP = m.G1
	dB = 0
	if base.B2i32(iP == dB)|base.B2i32(u == dB) != 0 {
		goto X
	}
	c = bO
Y:
	jo = m.G1
	if jo == 0 {
		goto Z
	}
	dW = aN
	dX = bN
	dY = bZ
	o = bP
	r = bR
	p = bT
	s = bU
	t = bV
	k = bX
aa:
	g = aM
	l = dW
	dZ = bM
	h = dX
	i = dY
	am = bQ
	an = bS
	ao = bW
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if jr != 0 {
		goto ac
	}
	aY = base.B2i32(uint32(l) < uint32(c))
ad:
	js = m.G1
	if js == 0 {
		goto ae
	}
	a7 = aY
	n = am
	as = an
	C = ao
af:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(u == 1) != 0 {
		goto ag
	}
	e0 = a7
ah:
	jJ = m.G1
	if jJ == 0 {
		goto ai
	}
	bg = e0
	aw = n
	ax = as
aj:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(u == 2) != 0 {
		goto ak
	}
	cD = bg
al:
	jZ = m.G1
	if jZ == 0 {
		bE = g
		bF = l
		bG = cD
		bH = h
		bI = i
		bJ = aw
		bK = ax
		bL = C
		goto b
	}
	cE = cD
	ay = aw
	az = ax
	aA = C
am:
	j0 = m.G1
	if j0 == 0 {
		goto an
	}
	bp = l
	aE = cE
	aF = h
	aG = i
ao:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(u == 3) != 0 {
		goto ap
	}
	g0 = bp
aq:
	kg = m.G1
	if kg != 0 {
		goto ar
	}
	bq = base.B2i32(o == 0)
as:
	kh = m.G1
	if kh == 0 {
		goto at
	}
	bz = g
	bA = bq
	bB = aF
au:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(u == 4) != 0 {
		goto av
	}
	h0 = bz
aw:
	h1 = h0
	h2 = bA
	h3 = bB
ax:
	kw = m.G1
	if kw == 0 {
		goto ay
	}
	c7 = h1
	c8 = h2
	c9 = aE
	da = h3
	db = aG
	dc = ay
	dd = az
	de = aA
az:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(u == 5) != 0 {
		goto aA
	}
aB:
	k7 = m.G1
	if k7 == 0 {
		goto aC
	}
	dk = c7
	dl = c8
	dm = c9
	dn = da
	do = db
	dp = dc
	dq = dd
	dr = de
aD:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(u == 6) != 0 {
		goto aE
	}
aF:
	lI = m.G1
	if lI == 0 {
		goto aG
	}
	bE = dk
	bF = dl
	bG = dm
	bH = dn
	bI = do
	bJ = dp
	bK = dq
	bL = dr
b:
	lJ = m.G1
	if lJ == 0 {
		goto aH
	}
	m.StepsLeft = b
	return
R:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 68
	ip = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	ir = *(*int32)(unsafe.Add(a, uint32(e)+8))
	is = *(*int32)(unsafe.Add(a, uint32(e)+12))
	it = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	iw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ix = *(*int32)(unsafe.Add(a, uint32(e)+32))
	iy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	iz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	iA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	iB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	iC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	iD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	iE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	iF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	iG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = iq
	aN = iG
	q = ir
	dy = is
	bM = it
	bN = iu
	dz = iv
	bO = iw
	bP = ix
	bQ = iy
	bR = iz
	bS = iA
	bT = iB
	bU = iC
	bV = iD
	bW = iE
	bX = iF
	goto S
a:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = X
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = W
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 68
	m.StepsLeft = b
	return
T:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	u = iN
	goto U
V:
	dA = m.G0
	bY = dA - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY))) = aN
	d = bY
	bZ = dA
	goto W
X:
	b0 = 0
	iQ = m.G1
	if iQ == 2 {
		goto aI
	}
	aO = d
	dC = b0
	dD = b0
aJ:
	iY = m.G1
	if iY == 2 {
		goto aK
	}
	dE = b0
aL:
	i5 = m.G1
	if i5 == 0 {
		goto aM
	}
	aP = dC
	z = dD
aN:
	i6 = m.G1
	if i6 == 0 {
		goto aO
	}
	b4 = aP
aP:
	i7 = m.G1
	dH = 0
	if base.B2i32(i7 == dH)|base.B2i32(dE == dH) != 0 {
		goto aQ
	}
	aQ = z
aR:
	ja = m.G1
	if ja == 0 {
		goto aS
	}
	dI = b4
aT:
	dJ = dI
	dK = aQ
aU:
	jc = m.G1
	if jc == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jn = m.G1
	if jn == 1 {
		H = aM
		I = aN
		J = bM
		K = bN
		L = bZ
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		T = bU
		U = bV
		V = bW
		W = bX
		X = 0
		goto a
	}
	c = dN
	goto Y
aI:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(b1)))
	iW = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aO = iV
	dC = iX
	dD = iW
	goto aJ
aW:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aO
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 12
	dN = 0
	goto h
aK:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dE = i4
	goto aL
aM:
	dF = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = base.B2i32(dF == 0)
	z = dF
	goto aN
aO:
	if aP != 0 {
		b3 = aP
		goto i
	}
	dG = z & 3
	if dG != 0 {
		b3 = dG
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b2&31 == 5 {
		dJ = b2
		dK = z
		goto aU
	}
	b3 = b2
i:
	b4 = b3
	goto aP
aQ:
	m.StepsLeft = b - 1
	i8 = Fn7537(m, z, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto aW
	}
	aQ = i8
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ
	jb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dI = jb
	goto aT
aV:
	dL = dK + 16
	if dJ&8192 != 0 {
		goto aX
	}
	dM = dL
aY:
	dN = dM
	goto h
aX:
	jd = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = jd
	goto aY
Z:
	jp = *(*int32)(unsafe.Add(a, uint32(d)))
	dO = *(*int32)(unsafe.Add(a, uint32(jp+12)))
	ak = dO + c
	if uint32(c) < uint32(ak) {
		goto aZ
	}
	b6 = ak
a0:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	aS = b6
	dR = jq
a1:
	dS = 0
	if dR&255 == 46 {
		goto a2
	}
	al = dS
	dU = dS
a3:
	if al != 0 {
		goto a4
	}
	aX = ak
a5:
	dV = 1
	dW = aX - dV
	dX = ak - aX
	dY = al - aX
	o = al
	r = dU
	p = q & dV
	s = d + 13
	t = aM + 48
	k = dO
	goto aa
aZ:
	aR = ak
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dP&254 == 46 {
		aS = aR
		dR = dP
		goto a1
	}
	dQ = aR - 1
	if uint32(c) < uint32(dQ) {
		aR = dQ
		goto a6
	}
	b6 = c
	goto a0
a2:
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aT == 0 {
		aV = b7
		aW = aT
		goto c
	}
	if b7 != aT {
		aV = b7
		aW = aT
		goto c
	}
	b8 = aS + 1
	b9 = 16910400
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if aU == 0 {
		aV = ca
		aW = aU
		goto c
	}
	dT = 1
	if ca == aU {
		b8 = b8 + dT
		b9 = b9 + dT
		goto a7
	}
	aV = ca
	aW = aU
c:
	al = aS
	dU = base.B2i32(aW-aV == 0)
	goto a3
a4:
	aX = al
	goto a5
ac:
	aY = dZ
	goto ad
ae:
	if aY != 0 {
		cE = aY
		ay = am
		az = an
		aA = ao
		goto am
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	jt = base.B2i32(d0 != 47)
	if d0 != 47 {
		bE = g
		bF = l
		bG = jt
		bH = h
		bI = i
		bJ = am
		bK = an
		bL = ao
		goto b
	}
	ju = base.B2i32(p == 0)
	if p == 0 {
		c7 = g
		c8 = l
		c9 = ju
		da = h
		db = i
		dc = am
		dd = an
		de = ao
		goto az
	}
	A = l + 1
	Y = -22609762
	d1 = 0
	if uint32(h) < 4 {
		goto a8
	}
	v = A & 3
	switch v - 1 {
	case 0:
		goto a9
	case 1:
		el = d1
		goto j
	case 2:
		em = d1
		goto k
	default:
	}
	d2 = 4
	aZ = h - d2
	if aZ&d2 != 0 {
		goto ba
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	d4 = int32(uint32(d3*-862048943)>>15) | d3*1520566272 ^ Y
	cb = l + 5
	cc = int32(uint32(d4*461845907)>>21) | d4*967612416
	d5 = aZ
bb:
	if uint32(aZ) < 4 {
		aa = cb
		ar = cc
		a6 = aZ
		goto d
	}
	a0 = cb
	d6 = cc
	d7 = d5
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	d9 = -862048943
	ea = 15
	eb = 1520566272
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	ed = int32(uint32(ec*d9)>>(uint(ea)%32)) | ec*eb ^ d6
	ee = 461845907
	ef = 21
	eg = 967612416
	eh = int32(uint32(d8*d9)>>(uint(ea)%32)) | d8*eb ^ (int32(uint32(ed*ee)>>(uint(ef)%32)) | ed*eg)
	ei = int32(uint32(eh*ee)>>(uint(ef)%32)) | eh*eg
	ej = 8
	ek = a0 + ej
	cd = d7 - ej
	if 3 < uint32(cd) {
		a0 = ek
		d6 = ei
		d7 = cd
		goto bc
	}
	aa = ek
	ar = ei
	a6 = cd
d:
	eQ = 0
	switch a6 - 1 {
	case 0:
		eS = eQ
		goto l
	case 1:
		eR = eQ
		goto m
	case 2:
		goto bd
	default:
		eU = ar
	}
be:
	eV = h ^ eU
	eW = 16
	eX = (int32(uint32(eV)>>(uint(eW)%32)) ^ eV) * -2048144789
	eY = (int32(uint32(eX)>>13) ^ eX) * -1028477387
	jF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	a7 = int32(uint32(eY)>>(uint(eW)%32)) ^ eY
	n = A
	as = jF
	C = d + 4
	goto af
n:
	eU = (eT ^ co - base.I32_rotl(co, int32(7))) * 461845907
	goto be
a8:
	aa = A
	ar = Y
	a6 = h
	goto d
k:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	en = 3
	ap = v << (uint(en) % 32)
	ce = (em | jx) << (uint(ap) % 32)
	eo = 4
	cf = eo - v
	a1 = cf << (uint(en) % 32)
	a2 = A + cf
	a3 = h - cf
	if uint32(a3) < uint32(eo) {
		Z = a2
		a5 = Y
		B = a3
		cm = ce
		goto o
	}
	ep = h + v
	if ep&4 == 0 {
		goto bf
	}
	cg = a2
	ch = Y
	ci = a3
	cj = ce
bg:
	if ep&-4 == 8 {
		Z = cg
		a5 = ch
		B = ci
		cm = cj
		goto o
	}
	a4 = cg
	eu = ch
	ev = ci
	ew = cj
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(a4)))
	ey = int32(int64(ck<<(uint(a1)%32)) | int64(int32(uint32(ex)>>(uint(ap)%32))))
	ez = -862048943
	eA = 15
	eB = 1520566272
	eC = int32(int64(int32(uint32(ew)>>(uint(ap)%32))) | int64(ex<<(uint(a1)%32)))
	eD = int32(uint32(eC*ez)>>(uint(eA)%32)) | eC*eB ^ eu
	eE = 461845907
	eF = 21
	eG = 967612416
	eH = int32(uint32(ey*ez)>>(uint(eA)%32)) | ey*eB ^ (int32(uint32(eD*eE)>>(uint(eF)%32)) | eD*eG)
	eI = int32(uint32(eH*eE)>>(uint(eF)%32)) | eH*eG
	eJ = 8
	eK = a4 + eJ
	cl = ev - eJ
	if 3 < uint32(cl) {
		a4 = eK
		eu = eI
		ev = cl
		ew = ck
		goto bh
	}
	Z = eK
	a5 = eI
	B = cl
	cm = ck
o:
	eL = 0
	jy = base.B2i32(uint32(B) < uint32(v))
	if uint32(B) < uint32(v) {
		goto bi
	}
	aq = v
bj:
	switch aq - 1 {
	case 0:
		eN = eL
		goto p
	case 1:
		eM = eL
		goto q
	case 2:
		goto bk
	default:
		eO = aq
	}
bl:
	cn = int32(int64(eO<<(uint(a1)%32)) | int64(int32(uint32(cm)>>(uint(ap)%32))))
	if uint32(B) < uint32(v) {
		eT = a5
		co = cn
		goto n
	}
	eP = cn*1520566272 | int32(uint32(cn*-862048943)>>15) ^ a5
	aa = Z + aq
	ar = int32(uint32(eP*461845907)>>21) | eP*967612416
	a6 = B - aq
	goto d
j:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	em = jw<<8 | el
	goto k
a9:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	el = jv << 16
	goto j
ba:
	cb = A
	cc = Y
	d5 = h
	goto bb
bf:
	eq = *(*int32)(unsafe.Add(a, uint32(a2)))
	er = int32(int64(int32(uint32(ce)>>(uint(ap)%32))) | int64(eq<<(uint(a1)%32)))
	es = int32(uint32(er*-862048943)>>15) | er*1520566272 ^ Y
	et = 4
	cg = a2 + et
	ch = int32(uint32(es*461845907)>>21) | es*967612416
	ci = a3 - et
	cj = eq
	goto bg
bi:
	aq = B
	goto bj
p:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	eO = eN | jB
	goto bl
q:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	eN = jA<<8 | eM
	goto p
bk:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	eM = jz << 16
	goto q
l:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eT = ar
	co = eS | jE
	goto n
m:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	eS = jD<<8 | eR
	goto l
bd:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	eR = jC << 16
	goto m
ag:
	m.StepsLeft = b - 1
	jH = Fn9315(m, as, a7, 3439, C)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	jI = m.G1
	if jI == eZ {
		H = g
		I = l
		J = a7
		K = h
		L = i
		N = c
		O = o
		P = n
		Q = r
		R = as
		S = p
		T = s
		U = t
		V = C
		W = k
		X = eZ
		goto a
	}
	e0 = jH
	goto ah
ai:
	jK = base.B2i32(o == 0)
	if o == 0 {
		bE = g
		bF = l
		bG = jK
		bH = h
		bI = i
		bJ = n
		bK = as
		bL = C
		goto b
	}
	ab = -22609762
	e1 = 0
	if uint32(i) < 4 {
		goto bm
	}
	w = n & 3
	switch w - 1 {
	case 0:
		goto bn
	case 1:
		fl = e1
		goto r
	case 2:
		fm = e1
		goto s
	default:
	}
	e2 = 4
	a8 = i - e2
	if a8&e2 != 0 {
		goto bo
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	e4 = int32(uint32(e3*-862048943)>>15) | e3*1520566272 ^ ab
	cp = n + 4
	cq = int32(uint32(e4*461845907)>>21) | e4*967612416
	e5 = a8
bp:
	if uint32(a8) < 4 {
		ad = cp
		av = cq
		bf = a8
		goto e
	}
	a9 = cp
	e6 = cq
	e7 = e5
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	e9 = -862048943
	fa = 15
	fb = 1520566272
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	fd = int32(uint32(fc*e9)>>(uint(fa)%32)) | fc*fb ^ e6
	fe = 461845907
	ff = 21
	fg = 967612416
	fh = int32(uint32(e8*e9)>>(uint(fa)%32)) | e8*fb ^ (int32(uint32(fd*fe)>>(uint(ff)%32)) | fd*fg)
	fi = int32(uint32(fh*fe)>>(uint(ff)%32)) | fh*fg
	fj = 8
	fk = a9 + fj
	cr = e7 - fj
	if 3 < uint32(cr) {
		a9 = fk
		e6 = fi
		e7 = cr
		goto bq
	}
	ad = fk
	av = fi
	bf = cr
e:
	fQ = 0
	switch bf - 1 {
	case 0:
		fS = fQ
		goto t
	case 1:
		fR = fQ
		goto u
	case 2:
		goto br
	default:
		fU = av
	}
bs:
	fV = i ^ fU
	fW = 16
	fX = (int32(uint32(fV)>>(uint(fW)%32)) ^ fV) * -2048144789
	fY = (int32(uint32(fX)>>13) ^ fX) * -1028477387
	jV = *(*int32)(unsafe.Add(a, uint32(t)))
	fZ = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fZ)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bg = int32(uint32(fY)>>(uint(fW)%32)) ^ fY
	aw = d + 4
	ax = jV
	goto aj
v:
	fU = (fT ^ cC - base.I32_rotl(cC, int32(7))) * 461845907
	goto bs
bm:
	ad = n
	av = ab
	bf = i
	goto e
s:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	fn = 3
	at = w << (uint(fn) % 32)
	cs = (fm | jN) << (uint(at) % 32)
	fo = 4
	ct = fo - w
	ba = ct << (uint(fn) % 32)
	bb = n + ct
	bc = i - ct
	if uint32(bc) < uint32(fo) {
		ac = bb
		be = ab
		D = bc
		cA = cs
		goto w
	}
	fp = i + w
	if fp&4 == 0 {
		goto bt
	}
	cu = bb
	cv = ab
	cw = bc
	cx = cs
bu:
	if fp&-4 == 8 {
		ac = cu
		be = cv
		D = cw
		cA = cx
		goto w
	}
	bd = cu
	fu = cv
	fv = cw
	fw = cx
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	fy = int32(int64(cy<<(uint(ba)%32)) | int64(int32(uint32(fx)>>(uint(at)%32))))
	fz = -862048943
	fA = 15
	fB = 1520566272
	fC = int32(int64(int32(uint32(fw)>>(uint(at)%32))) | int64(fx<<(uint(ba)%32)))
	fD = int32(uint32(fC*fz)>>(uint(fA)%32)) | fC*fB ^ fu
	fE = 461845907
	fF = 21
	fG = 967612416
	fH = int32(uint32(fy*fz)>>(uint(fA)%32)) | fy*fB ^ (int32(uint32(fD*fE)>>(uint(fF)%32)) | fD*fG)
	fI = int32(uint32(fH*fE)>>(uint(fF)%32)) | fH*fG
	fJ = 8
	fK = bd + fJ
	cz = fv - fJ
	if 3 < uint32(cz) {
		bd = fK
		fu = fI
		fv = cz
		fw = cy
		goto bv
	}
	ac = fK
	be = fI
	D = cz
	cA = cy
w:
	fL = 0
	jO = base.B2i32(uint32(D) < uint32(w))
	if uint32(D) < uint32(w) {
		goto bw
	}
	au = w
bx:
	switch au - 1 {
	case 0:
		fN = fL
		goto x
	case 1:
		fM = fL
		goto y
	case 2:
		goto by
	default:
		fO = au
	}
bz:
	cB = int32(int64(fO<<(uint(ba)%32)) | int64(int32(uint32(cA)>>(uint(at)%32))))
	if uint32(D) < uint32(w) {
		fT = be
		cC = cB
		goto v
	}
	fP = cB*1520566272 | int32(uint32(cB*-862048943)>>15) ^ be
	ad = ac + au
	av = int32(uint32(fP*461845907)>>21) | fP*967612416
	bf = D - au
	goto e
r:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	fm = jM<<8 | fl
	goto s
bn:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	fl = jL << 16
	goto r
bo:
	cp = n
	cq = ab
	e5 = i
	goto bp
bt:
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	fr = int32(int64(int32(uint32(cs)>>(uint(at)%32))) | int64(fq<<(uint(ba)%32)))
	fs = int32(uint32(fr*-862048943)>>15) | fr*1520566272 ^ ab
	ft = 4
	cu = bb + ft
	cv = int32(uint32(fs*461845907)>>21) | fs*967612416
	cw = bc - ft
	cx = fq
	goto bu
bw:
	au = D
	goto bx
x:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	fO = fN | jR
	goto bz
y:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	fN = jQ<<8 | fM
	goto x
by:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	fM = jP << 16
	goto y
t:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	fT = av
	cC = fS | jU
	goto v
u:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	fS = jT<<8 | fR
	goto t
br:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	fR = jS << 16
	goto u
ak:
	m.StepsLeft = b - 1
	jX = Fn9315(m, ax, bg, 3439, aw)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		H = g
		I = l
		J = bg
		K = h
		L = i
		N = c
		O = o
		P = aw
		Q = r
		R = ax
		S = p
		T = s
		U = t
		V = C
		W = k
		X = 2
		goto a
	}
	cD = jX
	goto al
an:
	j1 = base.B2i32(p == 0)
	if p == 0 {
		dk = g
		dl = j1
		dm = cE
		dn = h
		do = i
		dp = ay
		dq = az
		dr = aA
		goto aD
	}
	ae = -22609762
	f0 = 0
	if uint32(k) < 4 {
		goto bA
	}
	x = c & 3
	switch x - 1 {
	case 0:
		goto bB
	case 1:
		gk = f0
		goto z
	case 2:
		gl = f0
		goto A
	default:
	}
	f1 = 4
	bh = k - f1
	if bh&f1 != 0 {
		goto bC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	f3 = int32(uint32(f2*-862048943)>>15) | f2*1520566272 ^ ae
	cF = c + 4
	cG = int32(uint32(f3*461845907)>>21) | f3*967612416
	f4 = bh
bD:
	if uint32(bh) < 4 {
		ag = cF
		aD = cG
		bo = bh
		goto f
	}
	bi = cF
	f5 = cG
	f6 = f4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	f8 = -862048943
	f9 = 15
	ga = 1520566272
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	gc = int32(uint32(gb*f8)>>(uint(f9)%32)) | gb*ga ^ f5
	gd = 461845907
	ge = 21
	gf = 967612416
	gg = int32(uint32(f7*f8)>>(uint(f9)%32)) | f7*ga ^ (int32(uint32(gc*gd)>>(uint(ge)%32)) | gc*gf)
	gh = int32(uint32(gg*gd)>>(uint(ge)%32)) | gg*gf
	gi = 8
	gj = bi + gi
	cH = f6 - gi
	if 3 < uint32(cH) {
		bi = gj
		f5 = gh
		f6 = cH
		goto bE
	}
	ag = gj
	aD = gh
	bo = cH
f:
	gQ = 0
	switch bo - 1 {
	case 0:
		gS = gQ
		goto B
	case 1:
		gR = gQ
		goto C
	case 2:
		goto bF
	default:
		gU = aD
	}
bG:
	gV = k ^ gU
	gW = 16
	gX = (int32(uint32(gV)>>(uint(gW)%32)) ^ gV) * -2048144789
	gY = (int32(uint32(gX)>>13) ^ gX) * -1028477387
	gZ = g + 48
	kc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bp = int32(uint32(gY)>>(uint(gW)%32)) ^ gY
	aE = d + 4
	aF = kc
	aG = gZ
	goto ao
D:
	gU = (gT ^ cS - base.I32_rotl(cS, int32(7))) * 461845907
	goto bG
bA:
	ag = c
	aD = ae
	bo = k
	goto f
A:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gm = 3
	aB = x << (uint(gm) % 32)
	cI = (gl | j4) << (uint(aB) % 32)
	gn = 4
	cJ = gn - x
	bj = cJ << (uint(gm) % 32)
	bk = c + cJ
	bl = k - cJ
	if uint32(bl) < uint32(gn) {
		af = bk
		bn = ae
		E = bl
		cQ = cI
		goto E
	}
	gp = k + x
	if gp&4 == 0 {
		goto bH
	}
	cK = bk
	cL = ae
	cM = bl
	cN = cI
bI:
	if gp&-4 == 8 {
		af = cK
		bn = cL
		E = cM
		cQ = cN
		goto E
	}
	bm = cK
	gu = cL
	gv = cM
	gw = cN
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	gx = *(*int32)(unsafe.Add(a, uint32(bm)))
	gy = int32(int64(cO<<(uint(bj)%32)) | int64(int32(uint32(gx)>>(uint(aB)%32))))
	gz = -862048943
	gA = 15
	gB = 1520566272
	gC = int32(int64(int32(uint32(gw)>>(uint(aB)%32))) | int64(gx<<(uint(bj)%32)))
	gD = int32(uint32(gC*gz)>>(uint(gA)%32)) | gC*gB ^ gu
	gE = 461845907
	gF = 21
	gG = 967612416
	gH = int32(uint32(gy*gz)>>(uint(gA)%32)) | gy*gB ^ (int32(uint32(gD*gE)>>(uint(gF)%32)) | gD*gG)
	gI = int32(uint32(gH*gE)>>(uint(gF)%32)) | gH*gG
	gJ = 8
	gK = bm + gJ
	cP = gv - gJ
	if 3 < uint32(cP) {
		bm = gK
		gu = gI
		gv = cP
		gw = cO
		goto bJ
	}
	af = gK
	bn = gI
	E = cP
	cQ = cO
E:
	gL = 0
	j5 = base.B2i32(uint32(E) < uint32(x))
	if uint32(E) < uint32(x) {
		goto bK
	}
	aC = x
bL:
	switch aC - 1 {
	case 0:
		gN = gL
		goto F
	case 1:
		gM = gL
		goto G
	case 2:
		goto bM
	default:
		gO = aC
	}
bN:
	cR = int32(int64(gO<<(uint(bj)%32)) | int64(int32(uint32(cQ)>>(uint(aB)%32))))
	if uint32(E) < uint32(x) {
		gT = bn
		cS = cR
		goto D
	}
	gP = cR*1520566272 | int32(uint32(cR*-862048943)>>15) ^ bn
	ag = af + aC
	aD = int32(uint32(gP*461845907)>>21) | gP*967612416
	bo = E - aC
	goto f
z:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	gl = j3<<8 | gk
	goto A
bB:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	gk = j2 << 16
	goto z
bC:
	cF = c
	cG = ae
	f4 = k
	goto bD
bH:
	gq = *(*int32)(unsafe.Add(a, uint32(bk)))
	gr = int32(int64(int32(uint32(cI)>>(uint(aB)%32))) | int64(gq<<(uint(bj)%32)))
	gs = int32(uint32(gr*-862048943)>>15) | gr*1520566272 ^ ae
	gt = 4
	cK = bk + gt
	cL = int32(uint32(gs*461845907)>>21) | gs*967612416
	cM = bl - gt
	cN = gq
	goto bI
bK:
	aC = E
	goto bL
F:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	gO = gN | j8
	goto bN
G:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	gN = j7<<8 | gM
	goto F
bM:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	gM = j6 << 16
	goto G
B:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	gT = aD
	cS = gS | kb
	goto D
C:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	gS = ka<<8 | gR
	goto B
bF:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	gR = j9 << 16
	goto C
ap:
	m.StepsLeft = b - 1
	ke = Fn9315(m, aF, bp, 3439, aE)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		H = g
		I = bp
		J = aE
		K = aF
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 3
		goto a
	}
	g0 = ke
	goto aq
ar:
	bq = g0
	goto as
at:
	if bq != 0 {
		h1 = g
		h2 = bq
		h3 = aF
		goto ax
	}
	F = o - c
	ah = -22609762
	g1 = 0
	if uint32(F) < 4 {
		goto bO
	}
	y = c & 3
	switch y - 1 {
	case 0:
		goto bP
	case 1:
		hl = g1
		goto H
	case 2:
		hm = g1
		goto I
	default:
	}
	g2 = 4
	br = F - g2
	if br&g2 != 0 {
		goto bQ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	g4 = int32(uint32(g3*-862048943)>>15) | g3*1520566272 ^ ah
	cT = c + 4
	cU = int32(uint32(g4*461845907)>>21) | g4*967612416
	g5 = br
bR:
	if uint32(br) < 4 {
		aj = cT
		aJ = cU
		by = br
		goto g
	}
	bs = cT
	g6 = cU
	g7 = g5
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	g9 = -862048943
	ha = 15
	hb = 1520566272
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	hd = int32(uint32(hc*g9)>>(uint(ha)%32)) | hc*hb ^ g6
	he = 461845907
	hf = 21
	hg = 967612416
	hh = int32(uint32(g8*g9)>>(uint(ha)%32)) | g8*hb ^ (int32(uint32(hd*he)>>(uint(hf)%32)) | hd*hg)
	hi = int32(uint32(hh*he)>>(uint(hf)%32)) | hh*hg
	hj = 8
	hk = bs + hj
	cV = g7 - hj
	if 3 < uint32(cV) {
		bs = hk
		g6 = hi
		g7 = cV
		goto bS
	}
	aj = hk
	aJ = hi
	by = cV
g:
	hQ = 0
	switch by - 1 {
	case 0:
		hS = hQ
		goto J
	case 1:
		hR = hQ
		goto K
	case 2:
		goto bT
	default:
		hU = aJ
	}
bU:
	hV = F ^ hU
	hW = 16
	hX = (int32(uint32(hV)>>(uint(hW)%32)) ^ hV) * -2048144789
	hY = (int32(uint32(hX)>>13) ^ hX) * -1028477387
	ks = *(*int32)(unsafe.Add(a, uint32(aG)))
	hZ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(hZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(hZ)
	bz = d + 4
	bA = int32(uint32(hY)>>(uint(hW)%32)) ^ hY
	bB = ks
	goto au
L:
	hU = (hT ^ c6 - base.I32_rotl(c6, int32(7))) * 461845907
	goto bU
bO:
	aj = c
	aJ = ah
	by = F
	goto g
I:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hn = 3
	aH = y << (uint(hn) % 32)
	cW = (hm | kk) << (uint(aH) % 32)
	ho = 4
	cX = ho - y
	bt = cX << (uint(hn) % 32)
	bu = c + cX
	bv = F - cX
	if uint32(bv) < uint32(ho) {
		ai = bu
		bx = ah
		G = bv
		c4 = cW
		goto M
	}
	hp = F + y
	if hp&4 == 0 {
		goto bV
	}
	cY = bu
	cZ = ah
	c0 = bv
	c1 = cW
bW:
	if hp&-4 == 8 {
		ai = cY
		bx = cZ
		G = c0
		c4 = c1
		goto M
	}
	bw = cY
	hu = cZ
	hv = c0
	hw = c1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	hx = *(*int32)(unsafe.Add(a, uint32(bw)))
	hy = int32(int64(c2<<(uint(bt)%32)) | int64(int32(uint32(hx)>>(uint(aH)%32))))
	hz = -862048943
	hA = 15
	hB = 1520566272
	hC = int32(int64(int32(uint32(hw)>>(uint(aH)%32))) | int64(hx<<(uint(bt)%32)))
	hD = int32(uint32(hC*hz)>>(uint(hA)%32)) | hC*hB ^ hu
	hE = 461845907
	hF = 21
	hG = 967612416
	hH = int32(uint32(hy*hz)>>(uint(hA)%32)) | hy*hB ^ (int32(uint32(hD*hE)>>(uint(hF)%32)) | hD*hG)
	hI = int32(uint32(hH*hE)>>(uint(hF)%32)) | hH*hG
	hJ = 8
	hK = bw + hJ
	c3 = hv - hJ
	if 3 < uint32(c3) {
		bw = hK
		hu = hI
		hv = c3
		hw = c2
		goto bX
	}
	ai = hK
	bx = hI
	G = c3
	c4 = c2
M:
	hL = 0
	kl = base.B2i32(uint32(G) < uint32(y))
	if uint32(G) < uint32(y) {
		goto bY
	}
	aI = y
bZ:
	switch aI - 1 {
	case 0:
		hN = hL
		goto N
	case 1:
		hM = hL
		goto O
	case 2:
		goto b0
	default:
		hO = aI
	}
b1:
	c5 = int32(int64(hO<<(uint(bt)%32)) | int64(int32(uint32(c4)>>(uint(aH)%32))))
	if uint32(G) < uint32(y) {
		hT = bx
		c6 = c5
		goto L
	}
	hP = c5*1520566272 | int32(uint32(c5*-862048943)>>15) ^ bx
	aj = ai + aI
	aJ = int32(uint32(hP*461845907)>>21) | hP*967612416
	by = G - aI
	goto g
H:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	hm = kj<<8 | hl
	goto I
bP:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	hl = ki << 16
	goto H
bQ:
	cT = c
	cU = ah
	g5 = F
	goto bR
bV:
	hq = *(*int32)(unsafe.Add(a, uint32(bu)))
	hr = int32(int64(int32(uint32(cW)>>(uint(aH)%32))) | int64(hq<<(uint(bt)%32)))
	hs = int32(uint32(hr*-862048943)>>15) | hr*1520566272 ^ ah
	ht = 4
	cY = bu + ht
	cZ = int32(uint32(hs*461845907)>>21) | hs*967612416
	c0 = bv - ht
	c1 = hq
	goto bW
bY:
	aI = G
	goto bZ
N:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	hO = hN | ko
	goto b1
O:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	hN = kn<<8 | hM
	goto N
b0:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	hM = km << 16
	goto O
J:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	hT = aJ
	c6 = hS | kr
	goto L
K:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	hS = kq<<8 | hR
	goto J
bT:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	hR = kp << 16
	goto K
av:
	m.StepsLeft = b - 1
	ku = Fn9315(m, bB, bA, 3439, bz)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		H = bz
		I = bA
		J = aE
		K = bB
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 4
		goto a
	}
	h0 = ku
	goto aw
ay:
	m.G0 = d + 16
	m.StepsLeft = b
	return
aA:
	h4 = 0
	ky = m.G1
	if ky == 2 {
		goto b2
	}
	aK = q
	dg = 21
	h5 = h4
b3:
	kG = m.G1
	if kG == 2 {
		goto b4
	}
	dh = h4
b5:
	kN = m.G1
	kO = m.G1
	if kO != 0 {
		goto b6
	}
	bC = base.B2i32(aK != 10)
b7:
	if bC != 0 {
		goto b8
	}
	h6 = 1
b9:
	if h6 != 0 {
		goto ca
	}
cb:
	kS = m.G1
	if kS == 0 {
		goto cc
	}
	di = bC
cd:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(dh == 1) != 0 {
		goto ce
	}
cf:
	kW = m.G1
	if kW == 0 {
		goto cg
	}
ch:
	k6 = m.G1
	if k6 == 1 {
		H = c7
		I = c8
		J = c9
		K = da
		L = db
		N = c
		O = o
		P = dc
		Q = r
		R = dd
		S = p
		T = s
		U = t
		V = de
		W = k
		X = 5
		goto a
	}
	goto aB
b2:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(df)))
	kE = *(*int32)(unsafe.Add(a, uint32(df)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aK = kD
	dg = kE
	h5 = kF
	goto b3
P:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = ib
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aK
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = ia
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 12
	goto ch
b4:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	dh = kM
	goto b5
b6:
	bC = h5
	goto b7
b8:
	h6 = kN
	goto b9
ca:
	kP = m.G1
	h7 = 0
	if base.B2i32(kP == h7)|base.B2i32(dh == h7) != 0 {
		goto ci
	}
cj:
	kR = m.G1
	if kR == 0 {
		goto ck
	}
	goto cb
ci:
	h8 = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, h8)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		ia = bC
		ib = h8
		goto P
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	kT = Fn5003(m, aK)
	a = m.M
	b = m.StepsLeft
	di = kT
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn5002(m, aK, di, dg)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	kV = m.G1
	if kV == h9 {
		ia = di
		ib = h9
		goto P
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ic = 0
	k9 = m.G1
	if k9 == 2 {
		goto cl
	}
	aL = q
	dt = 21
	id = ic
cm:
	lh = m.G1
	if lh == 2 {
		goto cn
	}
	du = ic
co:
	lo = m.G1
	lp = m.G1
	if lp != 0 {
		goto cp
	}
	bD = base.B2i32(aL != 10)
cq:
	if bD != 0 {
		goto cr
	}
	ie = 1
cs:
	if ie != 0 {
		goto ct
	}
cu:
	lt = m.G1
	if lt == 0 {
		goto cv
	}
	dv = bD
cw:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(du == 1) != 0 {
		goto cx
	}
cy:
	lx = m.G1
	if lx == 0 {
		goto cz
	}
cA:
	lH = m.G1
	if lH == 1 {
		H = dk
		I = dl
		J = dm
		K = dn
		L = do
		N = c
		O = o
		P = dp
		Q = r
		R = dq
		S = p
		T = s
		U = t
		V = dr
		W = k
		X = 6
		goto a
	}
	goto aF
cl:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 12
	ld = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(ds)))
	lf = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	aL = le
	dt = lf
	id = lg
	goto cm
Q:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = ik
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aL
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = ij
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 12
	goto cA
cn:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	du = ln
	goto co
cp:
	bD = id
	goto cq
cr:
	ie = lo
	goto cs
ct:
	lq = m.G1
	ig = 0
	if base.B2i32(lq == ig)|base.B2i32(du == ig) != 0 {
		goto cB
	}
cC:
	ls = m.G1
	if ls == 0 {
		goto cD
	}
	goto cu
cB:
	ih = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, ih)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		ij = bD
		ik = ih
		goto Q
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	lu = Fn5003(m, aL)
	a = m.M
	b = m.StepsLeft
	dv = lu
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5002(m, aL, dv, dt)
	a = m.M
	b = m.StepsLeft
	ii = 1
	lw = m.G1
	if lw == ii {
		ij = dv
		ik = ii
		goto Q
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dx = 1
	g = bE
	l = bF - dx
	dZ = bG
	h = bH + dx
	i = bI + dx
	am = bJ
	an = bK
	ao = bL
	goto ab
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cJ, cK, cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, d, v, N, ay, bf, az, aA, aB, aC, bg, aD, cZ, c0, c1 int32
	var c2, c3, c4, c5, e, c6, c7, bh, aE, w, c8, bi, bj, c9, da, db int32
	var dc, dd, aF, de, df, dg, O, aG, bk, dh, di, dj, dk, dl, dm, dn int32
	var bl, do, dp, aH, dq, bm, bn, dr, ds, bo, dt, du, dv, dw, dx, dy int32
	var dz, aI, dA, dB, dC, bp, dD, c, dE, bq, br, bs, P, bt, bu, bv int32
	var bw, dF, bx, by, r, x, Q, C, bz, dG, y, dH, E, dI, bA, dJ int32
	var aJ, dK, dL, bB, aK, dM, bC, dN, dO, dP, dQ, dR, aL, dS, dT, dU int32
	var aM, F, aN, dV, dW, dX, dY, dZ, d0, d1, aO, d2, d3, R, d4, bD int32
	var bE, d5, d6, S, d7, d8, aP, d9, ea, bF, eb, bG, ec, bH, bI, bJ int32
	var ed, ee, ef, eg, eh, ei, aQ, ej, ek, el, bK, em, bL, en, bM, bN int32
	var bO, z, aR, eo, bP, bQ, bR, T, bS, U, V, W, X, ep, bT, aS int32
	var eq, er, es, bU, Y, Z, aa, ab, ac, s, et, bV, eu, ev, bW, ew int32
	var bX, bY, bZ, b0, b1, ad, b2, b3, b4, ex, b5, b6, ae, t, A, b7 int32
	var D, ey, B, ez, G, eA, b8, eB, b9, eC, eD, ca, aT, eE, cb, eF int32
	var eG, eH, eI, eJ, aU, eK, eL, eM, aV, H, aW, eN, eO, eP, eQ, eR int32
	var eS, eT, aX, eU, eV, af, eW, cc, cd, eX, eY, ag, eZ, e0, aY, e1 int32
	var e2, ce, e3, cf, e4, cg, ch, ci, e5, e6, e7, e8, e9, fa, aZ, fb int32
	var fc, fd, cj, fe, ck, ff, cl, cm, cn, I, fg, co, cp, cq, ah, cr int32
	var ai, aj, ak, al, fh, cs, a0, fi, fj, fk, ct, am, an, ao, J, K int32
	var fl, fm, cu, fn, fo, fp, fq, fr, ap, fs, ft, fu, fv, a1, a2, L int32
	var cv, fw, fx, fy, fz, fA, fB, fC, cw, fD, fE, a3, a4, fF, cx, fG int32
	var fH, cy, fI, fJ, fK, fL, fM, fN, fO, aq, fP, fQ, fR, cz, fS, cA int32
	var fT, fU, a5, ar, as, at, fV, cB, fW, au, fX, cC, fY, fZ, cD, a6 int32
	var f0, a7, f1, f2, f3, a8, f4, a9, f5, f6, f7, f8, f9, av, ga, gb int32
	var gc, gd, ba, bb, cE, cF, ge, gf, gg, gh, gi, gj, gk, cG, gl, gm int32
	var aw, gn, bc, bd, be, gp, cH, cI, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, ax, gz, gA, gB, gC, gD, g, h, i, j, k, l, n, o, p int32
	var gE, gF, gG, gH, gI, gJ, q, gK, gL, gM int32
	_ = gq
	u = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	d = l0
	v = l1
	N = l2
	ay = l3
	bf = u
	az = u
	aA = u
	aB = u
	aC = u
	bg = u
	aD = u
n:
	cZ = m.G1
	if cZ == 2 {
		goto o
	}
	e = u
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	aE = bf
	w = bg
r:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(e == bi) != 0 {
		goto s
	}
	c = aA
t:
	dE = m.G1
	if dE == 0 {
		goto u
	}
	br = az
	bs = aB
v:
	P = aE
	bt = br
	bu = bs
	bv = aC
	bw = aD
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bx = P
	by = bv
y:
	r = bx
	x = bt
	Q = bu
	C = by
	bz = bw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG != 0 {
		goto A
	}
	y = base.B2i32(v&x == 0)
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	E = Q
D:
	dI = m.G1
	if E != 0 {
		goto E
	}
	bA = 1
F:
	if bA != 0 {
		goto G
	}
	aK = E
H:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bL = C
J:
	en = m.G1
	if en == 0 {
		goto K
	}
	z = aK
	aR = bL
L:
	eo = m.G1
	if eo == 0 {
		goto M
	}
	U = r
	V = x
	W = aR
	X = y
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	aS = v
P:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	bU = aS
R:
	Y = bU
	Z = U
	aa = V
	ab = z
	ac = W
	s = X
c:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	bW = Y
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	bY = bW
	bZ = Z
	b0 = aa
V:
	b1 = bY
	ad = bZ
	b2 = b0
	b3 = ab
	b4 = ac
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto X
	}
	b5 = ad
	b6 = b4
Y:
	ae = b1
	t = b5
	A = b2
	b7 = b3
	D = b6
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey != 0 {
		goto aa
	}
	B = base.B2i32(N&A == 0)
ab:
	ez = m.G1
	if ez == 0 {
		goto ac
	}
	G = ae
ad:
	eA = m.G1
	if G != 0 {
		goto ae
	}
	b8 = 1
af:
	if b8 != 0 {
		goto ag
	}
	aT = G
ah:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	ck = aT
aj:
	ff = m.G1
	if ff == 0 {
		goto ak
	}
	I = ck
al:
	fg = m.G1
	if fg == 0 {
		goto am
	}
	ai = t
	aj = A
	ak = B
	al = D
an:
	fh = m.G1
	if fh == 0 {
		goto ao
	}
	a0 = I
ap:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	ct = a0
ar:
	am = ct
	an = ai
	ao = aj
	J = ak
	K = al
d:
	fl = m.G1
	if fl == 0 {
		goto as
	}
at:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	cA = am
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	ar = cA
	as = an
	at = ao
ax:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	au = ar
az:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	cD = au
aB:
	a6 = cD
e:
	f0 = m.G1
	if f0 != 0 {
		goto aC
	}
	a7 = base.B2i32(c == 2)
aD:
	f1 = m.G1
	if f1 == 0 {
		goto aE
	}
	a8 = d
aF:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
b:
	gD = m.G1
	if gD == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 44
	cN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cO
	v = cY
	N = cP
	ay = cQ
	bf = cR
	az = cS
	aA = cT
	aB = cU
	aC = cV
	bg = cW
	aD = cX
	goto n
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = p
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = o
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 44
	m.StepsLeft = b
	return 0
o:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	e = c5
	goto p
q:
	c7 = m.G0
	bh = c7 - 16
	m.G0 = bh
	aE = 0
	w = bh
	goto r
s:
	bj = 0
	c9 = m.G1
	if c9 == 2 {
		goto aI
	}
	O = 16994458
	aG = 11
	bk = bj
aJ:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	bl = bj
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	aH = bk
aN:
	dq = m.G1
	bm = 0
	if base.B2i32(dq == bm)|base.B2i32(bl == bm) != 0 {
		goto aO
	}
	bo = O
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		g = d
		h = v
		i = aE
		j = az
		k = aA
		l = aB
		n = aC
		o = aD
		p = 0
		goto a
	}
	c = bp
	goto t
aI:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	df = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	O = de
	aG = df
	bk = dg
	goto aJ
aR:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bn
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = O
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bp = 0
	goto f
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bl = dn
	goto aL
aM:
	dp = *(*int32)(unsafe.Add(a, _consts[36]))
	aH = dp
	goto aN
aO:
	bn = 0
	m.StepsLeft = b - 1
	dr = Fn9419(m, aH, O, aG, bn)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aR
	}
	bo = dr
	goto aP
aQ:
	bp = bo
	goto f
u:
	bq = 1
	br = bq
	bs = bq
	goto v
x:
	bx = P + 1
	by = P<<3 + 19464672
	goto y
A:
	y = bz
	goto B
C:
	if y != 0 {
		z = Q
		aR = C
		goto L
	}
	E = Q & 1
	goto D
E:
	bA = dI
	goto F
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 1) != 0 {
		goto aS
	}
	bB = E
aT:
	aK = bB
	goto H
aS:
	aJ = 1
	m.StepsLeft = b - 1
	dK = Fn9433(m, c, 16777336, aJ)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aJ {
		g = d
		h = v
		i = r
		j = x
		k = c
		l = E
		n = C
		o = y
		p = aJ
		goto a
	}
	bB = dK
	goto aT
I:
	bC = 0
	dN = m.G1
	if dN == 2 {
		goto aU
	}
	aM = c
	F = C
	aN = bC
aV:
	dV = m.G1
	if dV == 2 {
		goto aW
	}
	aO = bC
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
	R = aM
aZ:
	d4 = m.G1
	bD = 0
	if base.B2i32(d4 == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	S = R
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	aP = aN
a5:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aO == 1) != 0 {
		goto a6
	}
	bG = S
a7:
	ec = m.G1
	if ec == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		g = d
		h = v
		i = r
		j = x
		k = c
		l = aK
		n = C
		o = y
		p = 2
		goto a
	}
	bL = bK
	goto J
aU:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = dS
	F = dT
	aN = dU
	goto aV
h:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bJ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bK = 0
	goto g
aW:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aO = d1
	goto aX
aY:
	if F != 0 {
		S = aM
		goto a3
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	R = d3
	goto aZ
a0:
	bE = 0
	m.StepsLeft = b - 1
	Fn4959(m, R, 16846072, bE)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bH = R
		bI = aN
		bJ = bE
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	d8 = Fn12576(m, F)
	a = m.M
	b = m.StepsLeft
	aP = d8
	goto a5
a6:
	m.StepsLeft = b - 1
	ea = Fn9433(m, S, F, aP)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eb = m.G1
	if eb == bF {
		bH = S
		bI = aP
		bJ = bF
		goto h
	}
	bG = ea
	goto a7
a8:
	bK = bG
	goto g
K:
	bM = x << 1
	bN = 0
	bO = base.B2i32(r != 13)
	if r != 13 {
		P = r
		bt = bM
		bu = bN
		bv = bO
		bw = y
		goto w
	}
	Y = v
	Z = r
	aa = bM
	ab = bN
	ac = bO
	s = y
	goto c
M:
	bP = aR + 8
	bQ = 1
	bR = x << (uint(bQ) % 32)
	T = r + bQ
	bS = base.B2i32(T != 14)
	if T != 14 {
		r = T
		x = bR
		Q = z
		C = bP
		bz = bS
		goto z
	}
	U = T
	V = bR
	W = bP
	X = bS
	goto N
O:
	bT = base.B2i32(z&1 == 0)
	if z&1 == 0 {
		Y = bT
		Z = U
		aa = V
		ab = z
		ac = W
		s = X
		goto c
	}
	aS = bT
	goto P
Q:
	m.StepsLeft = b - 1
	er = Fn9433(m, c, 19464660, 4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = d
		h = aS
		i = U
		j = V
		k = c
		l = z
		n = W
		o = X
		p = 3
		goto a
	}
	bU = er
	goto R
S:
	bV = 4
	m.StepsLeft = b - 1
	eu = Fn9433(m, c, 16989403, bV)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = d
		h = Y
		i = Z
		j = aa
		k = c
		l = ab
		n = ac
		o = s
		p = bV
		goto a
	}
	bW = eu
	goto T
U:
	bX = 1
	bY = bX
	bZ = 0
	b0 = bX
	goto V
X:
	b5 = ad + 1
	b6 = ad<<3 + 19464672
	goto Y
aa:
	B = b7
	goto ab
ac:
	if B != 0 {
		I = ae
		goto al
	}
	G = ae & 1
	goto ad
ae:
	b8 = eA
	goto af
ag:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 5) != 0 {
		goto a9
	}
	ca = G
ba:
	aT = ca
	goto ah
a9:
	b9 = 1
	m.StepsLeft = b - 1
	eC = Fn9433(m, c, 16777336, b9)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == b9 {
		g = d
		h = G
		i = t
		j = A
		k = c
		l = B
		n = D
		o = s
		p = 5
		goto a
	}
	ca = eC
	goto ba
ai:
	cb = 0
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aV = c
	H = D
	aW = cb
bc:
	eN = m.G1
	if eN == 2 {
		goto bd
	}
	aX = cb
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
	af = aV
bg:
	eW = m.G1
	cc = 0
	if base.B2i32(eW == cc)|base.B2i32(aX == cc) != 0 {
		goto bh
	}
bi:
	eY = m.G1
	if eY == 0 {
		goto bj
	}
	ag = af
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	aY = aW
bm:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
	cf = ag
bo:
	e4 = m.G1
	if e4 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fe = m.G1
	if fe == 1 {
		g = d
		h = aT
		i = t
		j = A
		k = c
		l = B
		n = D
		o = s
		p = 6
		goto a
	}
	ck = cj
	goto aj
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aU)))
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = eK
	H = eL
	aW = eM
	goto bc
j:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ci
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cg
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ch
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	cj = 0
	goto i
bd:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aX = eT
	goto be
bf:
	if H != 0 {
		ag = aV
		goto bk
	}
	eV = *(*int32)(unsafe.Add(a, _consts[34]))
	af = eV
	goto bg
bh:
	cd = 0
	m.StepsLeft = b - 1
	Fn4959(m, af, 16846072, cd)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cg = af
		ch = aW
		ci = cd
		goto j
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	e0 = Fn12576(m, H)
	a = m.M
	b = m.StepsLeft
	aY = e0
	goto bm
bn:
	m.StepsLeft = b - 1
	e2 = Fn9433(m, ag, H, aY)
	a = m.M
	b = m.StepsLeft
	ce = 1
	e3 = m.G1
	if e3 == ce {
		cg = ag
		ch = aY
		ci = ce
		goto j
	}
	cf = e2
	goto bo
bp:
	cj = cf
	goto i
ak:
	cl = A << 1
	cm = 0
	cn = base.B2i32(t != 13)
	if t != 13 {
		b1 = cm
		ad = t
		b2 = cl
		b3 = B
		b4 = cn
		goto W
	}
	am = cm
	an = t
	ao = cl
	J = B
	K = cn
	goto d
am:
	co = D + 8
	cp = 1
	cq = A << (uint(cp) % 32)
	ah = t + cp
	cr = base.B2i32(ah != 14)
	if ah != 14 {
		ae = I
		t = ah
		A = cq
		b7 = cr
		D = co
		goto Z
	}
	ai = ah
	aj = cq
	ak = cr
	al = co
	goto an
ao:
	cs = base.B2i32(I&1 == 0)
	if I&1 == 0 {
		am = cs
		an = ai
		ao = aj
		J = ak
		K = al
		goto d
	}
	a0 = cs
	goto ap
aq:
	m.StepsLeft = b - 1
	fj = Fn9433(m, c, 19464660, 4)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		g = d
		h = a0
		i = ai
		j = aj
		k = c
		l = ak
		n = al
		o = s
		p = 7
		goto a
	}
	ct = fj
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	goto at
au:
	cu = 0
	fn = m.G1
	if fn == 2 {
		goto bq
	}
	a1 = c
	a2 = 17006984
	L = w
	cv = cu
br:
	fw = m.G1
	if fw == 2 {
		goto bs
	}
	cw = cu
bt:
	fD = m.G1
	if fD == 0 {
		goto bu
	}
	a4 = cv
bv:
	fF = m.G1
	cx = 0
	if base.B2i32(fF == cx)|base.B2i32(cw == cx) != 0 {
		goto bw
	}
	cy = L
bx:
	fI = m.G1
	if fI == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fS = m.G1
	if fS == 1 {
		g = d
		h = am
		i = an
		j = ao
		k = c
		l = J
		n = K
		o = s
		p = 8
		goto a
	}
	cA = cz
	goto av
bq:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	a1 = fs
	a2 = ft
	L = fu
	cv = fv
	goto br
bz:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	cz = 0
	goto k
bs:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cw = fC
	goto bt
bu:
	fE = m.G0
	a3 = fE - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = L
	a4 = a3
	goto bv
bw:
	m.StepsLeft = b - 1
	fG = Fn9272(m, a1, a2, L)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bz
	}
	cy = fG
	goto bx
by:
	m.G0 = a4 + 16
	cz = cy
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(d+180)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+176)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a5
	ar = base.B2i32(a5 == 2)
	as = fU
	at = a5
	goto ax
ay:
	if ar != 0 {
		a6 = ar
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at+12)))
	fW = base.B2i32(cB == 0)
	if cB == 0 {
		a6 = fW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+176))) = 2
	au = w + 12
	goto az
aA:
	cC = 1
	m.StepsLeft = b - 1
	fY = Fn6253(m, cC, au, as)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cC {
		g = d
		h = au
		i = as
		j = at
		k = c
		l = J
		n = K
		o = s
		p = 9
		goto a
	}
	cD = fY
	goto aB
aC:
	a7 = a6
	goto aD
aE:
	if a7 != 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f2 == 0 {
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	a8 = f3
	goto aF
aG:
	a9 = 0
	f5 = m.G1
	if f5 == 2 {
		goto bA
	}
	ba = a8
	bb = c
	cE = a9
	cF = a9
bB:
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	cG = a9
bD:
	gl = m.G1
	if gl == 0 {
		goto bE
	}
	bc = bb
	bd = cE
	be = cF
bF:
	gp = m.G1
	cH = 0
	if base.B2i32(gp == cH)|base.B2i32(cG == cH) != 0 {
		goto bG
	}
bH:
	gs = m.G1
	if gs == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gC = m.G1
	if gC == 1 {
		g = a8
		h = a7
		i = as
		j = at
		k = c
		l = J
		n = K
		o = s
		p = 10
		goto a
	}
	goto b
bA:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(av)))
	gb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ba = ga
	bb = gb
	cE = gd
	cF = gc
	goto bB
bJ:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ba
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bd
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	goto l
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cG = gk
	goto bD
bE:
	gm = m.G0
	aw = gm - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bb
	gn = *(*int32)(unsafe.Add(a, _consts[85]))
	bc = gn
	bd = aw + 12
	be = aw
	goto bF
bG:
	cI = 1
	m.StepsLeft = b - 1
	gq = Fn10856(m, ba, bc, cI, bd)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == cI {
		goto bJ
	}
	goto bH
bI:
	m.G0 = be + 16
	goto l
aH:
	m.G0 = w + 16
	m.StepsLeft = b
	return N
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bX, bY, bZ, b0, b1, i, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, f, c, e, x, V, l, A, a4, av, a5, aw, cd, ce, cf int32
	var cg, ch, ci, cj, n, ck, cl, a6, ax, E, cm, cn, W, co, cp, X int32
	var Y, Z, cq, a7, cr, cs, a8, ct, a9, cu, ba, ay, R, o, cv, az int32
	var cw, cx, aa, cy, bb, cz, cA, cB, cC, cD, cE, aA, cF, cG, cH, ab int32
	var aB, aC, cI, cJ, cK, cL, cM, cN, cO, cP, bc, bd, cQ, cR, be, cS int32
	var cT, cU, cV, cW, cX, cY, aD, cZ, c0, c1, bf, c2, h, c3, c4, c5 int32
	var c6, c7, c8, bg, y, c9, B, da, db, S, bh, aE, bi, aF, ac, aG int32
	var aH, aI, ad, bj, ae, af, bk, aJ, ag, dc, dd, de, bl, df, bm, aK int32
	var bn, bo, bp, aL, aM, ah, bq, br, dg, dh, ai, aj, bs, di, bt, aN int32
	var dj, bu, bv, dk, aO, bw, dl, bx, F, dm, G, H, I, J, aP, aQ int32
	var ak, aR, dn, do, dp, K, dq, al, dr, aS, T, ds, aT, by, dt, du int32
	var aU, bz, dv, dw, aV, bA, dx, dy, bB, am, dz, aW, bC, bD, dA, an int32
	var U, C, dB, bE, dC, dD, d, dE, aX, bF, dF, dG, D, L, dH, dI int32
	var dJ, N, dK, dL, ao, dM, dN, dO, dP, dQ, O, dR, dS, dT, dU, dV int32
	var dW, ap, g, aq, z, bG, bH, dX, dY, dZ, d0, d1, d2, d3, bI, d4 int32
	var aY, d5, bJ, bK, aZ, bL, a0, d6, bM, d7, a1, ar, d8, bN, d9, ea int32
	var bO, eb, ec, bP, ed, bQ, ee, ef, eg, eh, ei, ej, ek, el, em, P int32
	var en, eo, ep, bR, eq, as, er, es, at, et, eu, au, ev, ew, ex, j int32
	var ey, a2, ez, eA, bS, a3, bT, eB, eC, eD, bU, eE, eF, p, q, r int32
	var s, t, u, v, w, eG, eH, eI, eJ, eK, eL, k, eM, eN, eO int32
	var bV, eP, eQ, eR, eS, eT, eU, bW, eV, eW int64
	Q = 0
	bX = m.G1
	if bX == 2 {
		goto m
	}
	f = l0
	c = l1
	e = l2
	x = l3
	V = l4
	l = l5
	A = l6
	a4 = Q
	av = Q
	a5 = Q
	aw = Q
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	n = Q
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ax = a4
	E = a5
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	W = ax
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	X = W
	Y = av
	Z = aw
v:
	cq = m.G1
	a7 = 0
	if base.B2i32(cq == a7)|base.B2i32(n == a7) != 0 {
		goto w
	}
	a8 = X
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	ba = a8
z:
	ay = ba
	R = Y
	o = Z
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	aa = ay
C:
	cy = m.G1
	if aa != 0 {
		goto D
	}
	bb = 1
E:
	if bb == 0 {
		goto b
	}
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	h = x
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	aP = c
	aQ = e
	ak = aa
	aR = R
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	K = aP
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	an = aQ
	U = A
	C = aR
M:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	d = an
O:
	dE = m.G1
	if dE == 0 {
		goto P
	}
	D = h
	L = ak
Q:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(n == 5) != 0 {
		goto R
	}
	N = U
S:
	dK = m.G1
	if dK == 0 {
		goto T
	}
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(n == 6) != 0 {
		goto V
	}
	as = K
W:
	er = m.G1
	if er == 0 {
		goto X
	}
	at = d
Y:
	et = m.G1
	if et == 0 {
		goto Z
	}
	au = at
aa:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(n == 7) != 0 {
		goto ab
	}
	j = au
ac:
	ey = m.G1
	if ey == 0 {
		goto ad
	}
	bS = N
ae:
	a3 = j
	bT = bS
af:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(n == 8) != 0 {
		goto ag
	}
	bU = f
ah:
	eE = m.G1
	if eE == 0 {
		goto ai
	}
b:
	eF = m.G1
	if eF == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 44
	b1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = b2
	c = cc
	e = b3
	x = b4
	V = b5
	l = b6
	A = b7
	a4 = b8
	av = b9
	a5 = ca
	aw = cb
	goto n
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = w
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = v
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 44
	m.StepsLeft = b
	return 0
o:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	n = cj
	goto p
q:
	cl = m.G0
	a6 = cl - 16
	m.G0 = a6
	ax = base.B2i32(e == 0)
	E = a6
	goto r
s:
	if ax != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f+156)))
	W = base.B2i32(cn == x)
	goto t
u:
	if W != 0 {
		ay = W
		R = av
		o = aw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1048576
	cp = *(*int32)(unsafe.Add(a, _consts[86]))
	X = c + e
	Y = cp
	Z = E + 12
	goto v
w:
	m.StepsLeft = b - 1
	cr = Fn9405(m, c, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		p = c
		q = e
		r = x
		s = A
		t = X
		u = Y
		v = Z
		w = 0
		goto a
	}
	a8 = cr
	goto x
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cu = base.B2i32(a9 != 1048576)
	if a9 != 1048576 {
		goto b
	}
	ba = cu
	goto z
B:
	az = 1
	m.StepsLeft = b - 1
	cw = Fn9853(m, c, e, x, az)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == az {
		p = c
		q = e
		r = x
		s = A
		t = ay
		u = R
		v = o
		w = az
		goto a
	}
	aa = cw
	goto C
D:
	bb = cy
	goto E
F:
	cA = m.G1
	if cA == 2 {
		goto ak
	}
	ab = c
	aB = e
	aC = x
al:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto am
	}
	bc = 0
an:
	if base.B2i32(cI == 0)|base.B2i32(bc == 0) != 0 {
		goto ao
	}
	be = ab
ap:
	cS = m.G1
	if cS == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		p = c
		q = e
		r = x
		s = A
		t = aa
		u = R
		v = o
		w = 2
		goto a
	}
	h = bf
	goto G
ak:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	cG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ab = cF
	aB = cG
	aC = cH
	goto al
ar:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bd
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ab
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	bf = 0
	goto g
am:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bc = cP
	goto an
ao:
	bd = 0
	m.StepsLeft = b - 1
	cQ = Fn9859(m, ab, aB, aC, bd)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ar
	}
	be = cQ
	goto ap
aq:
	bf = be
	goto g
H:
	c4 = base.B2i32(10 < uint32(e-2))
	if 10 < uint32(e-2) {
		G = c
		H = e
		I = c4
		J = R
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+e-1))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[87]))))
	if 3 <= uint32(e) {
		goto as
	}
	bg = 2
at:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[87]))))
	B = c6 + (bg + c9)
	da = base.B2i32(50 < uint32(B))
	if 50 < uint32(B) {
		G = c
		H = B
		I = da
		J = y
		goto c
	}
	db = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(B))%64)&1407374883553024 == 0)
	if int64(1)<<(uint(base.I64_extend_i32_u(B))%64)&1407374883553024 == 0 {
		G = c
		H = B
		I = db
		J = y
		goto c
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[88]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[89]))))
	aE = base.B2i32(y != bh)
	if y != bh {
		G = c
		H = S + 19465192
		I = aE
		J = y
		goto c
	}
	bi = S + 19465193
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[90]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if ac == 0 {
		ae = aF
		af = ac
		goto e
	}
	if aF != ac {
		ae = aF
		af = ac
		goto e
	}
	aG = c + 2
	aH = S + 19465194
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if ad == 0 {
		ae = aI
		af = ad
		goto e
	}
	bj = 1
	if aI == ad {
		aG = aG + bj
		aH = aH + bj
		goto au
	}
	ae = aI
	af = ad
e:
	bk = af - ae
	if bk != 0 {
		G = bk
		H = bi
		I = aE
		J = y
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+128)))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if 2 <= uint32(ag) {
		goto av
	}
	bm = aJ
	aK = ag
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if aK == 0 {
		br = bn
		goto ax
	}
	bo = aK
	bp = bn
ay:
	aL = bo
	aM = bp
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if uint32(ah) < 2 {
		goto aA
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	if ah != 0 {
		aL = ah
		aM = bq
		goto az
	}
	br = bq
ax:
	ai = 0
	aj = br
aB:
	if uint32(aj) < 2 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bs <= 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	bt = bs
	aN = di
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if h == dj {
		goto aD
	}
	bu = bt - 1
	if bu != 0 {
		bt = bu
		aN = aN + 4
		goto aC
	}
h:
	if uint32(ai) < 2 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bv <= 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ai)))
	aO = dk
	bw = bv
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if h == dl {
		goto aF
	}
	bx = bw - 1
	if bx != 0 {
		aO = aO + 4
		bw = bx
		goto aE
	}
i:
	F = 0
d:
	dm = base.B2i32(F == 0)
	if F == 0 {
		goto b
	}
	G = dm
	H = bi
	I = aE
	J = y
c:
	aP = G
	aQ = H
	ak = I
	aR = J
	goto I
as:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[87]))))
	bg = c8 + e
	goto at
aA:
	if ah != 1 {
		ai = aL
		aj = aM
		goto aB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f+236)))
	m.StepsLeft = b - 1
	dh = Fn6676(m, h, dg)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(dh != 0)
	goto d
av:
	dc = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if dc == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	de = Fn7851(m, f, h, 0)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+128)))
	df = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = bl
	aK = df
	goto aw
aG:
	dd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bo = ag
	bp = dd
	goto ay
aH:
	F = 1
	goto d
aD:
	F = 1
	goto d
aF:
	F = 1
	goto d
J:
	m.StepsLeft = b - 1
	do = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 0, l)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		p = aP
		q = aQ
		r = h
		s = A
		t = ak
		u = aR
		v = o
		w = 3
		goto a
	}
	K = do
	goto K
L:
	al = 0
	dr = m.G0
	aS = dr - 16
	if 174 < uint32(h) {
		goto aI
	}
	T = h
aJ:
	if T == 0 {
		aW = al
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ds) <= uint32(T) {
		aW = al
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aT
	by = aT + 20
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if dt&1 == 0 {
		goto aK
	}
	aU = by
aL:
	bz = int32(uint32(T) >> 9)
	dv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(dv) <= uint32(bz) {
		am = al
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(dw+bz<<2)))
	if aV == 0 {
		am = al
		goto k
	}
	bA = aV + 20
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aV+16))))
	if dx&1 == 0 {
		goto aM
	}
	bB = bA
aN:
	am = bB + T&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aS + 12
	if am == 0 {
		goto aO
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aW = dz
j:
	bC = aW
aP:
	bD = f + 204
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	an = dA
	U = bC
	C = bD
	goto M
aI:
	T = int32(uint32(h) >> 4)
	goto aJ
aK:
	du = *(*int32)(unsafe.Add(a, uint32(by)))
	aU = du
	goto aL
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dy
	goto aN
aO:
	bC = 0
	goto aP
N:
	bE = 4
	m.StepsLeft = b - 1
	dC = Fn7281(m, an, 101, 28, bE)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		p = K
		q = an
		r = h
		s = U
		t = ak
		u = C
		v = o
		w = bE
		goto a
	}
	d = dC
	goto O
P:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bV
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bV
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	eP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = eQ
	aX = f + 208
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bF
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dF&32767 | dG<<15
	D = aX
	L = d + 24
	goto Q
R:
	m.StepsLeft = b - 1
	dI = Fn7666(m, d, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		p = K
		q = d
		r = D
		s = U
		t = L
		u = C
		v = o
		w = 5
		goto a
	}
	N = dI
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto U
V:
	ao = 0
	dM = m.G1
	if dM == 2 {
		goto aQ
	}
	ap = f
	g = K
	aq = d
	z = l
	bG = ao
	bH = ao
aR:
	dX = m.G1
	if dX == 2 {
		goto aS
	}
	bI = ao
aT:
	d4 = m.G1
	if d4 != 0 {
		goto aU
	}
	aY = base.B2i32(g == 0)
aV:
	d5 = m.G1
	if d5 == 0 {
		goto aW
	}
	aZ = bG
	bL = ao
	a0 = aY
aX:
	d6 = m.G1
	if d6 == 0 {
		goto aY
	}
	a1 = aZ
	ar = a0
aZ:
	d8 = m.G1
	bN = 0
	if base.B2i32(d8 == bN)|base.B2i32(bI == bN) != 0 {
		goto a0
	}
	bO = ap
a1:
	eb = m.G1
	if eb == 0 {
		goto a2
	}
	bP = ar
a3:
	ed = m.G1
	if ed == 0 {
		goto a4
	}
a5:
	bQ = bP
a6:
	ee = m.G1
	if ee == 0 {
		goto a7
	}
f:
	eg = m.G1
	if eg == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eq = m.G1
	if eq == 1 {
		p = K
		q = d
		r = D
		s = N
		t = L
		u = C
		v = o
		w = 6
		goto a
	}
	as = bR
	goto W
aQ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	dS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ap = dR
	g = dS
	aq = dT
	z = dU
	bG = dW
	bH = dV
	goto aR
a9:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = a1
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bR = 0
	goto l
aS:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bI = d3
	goto aT
aU:
	aY = bH
	goto aV
aW:
	if aY != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = int32(uint32(bJ)>>8) & 127
	aZ = bK
	bL = base.B2i32(uint32(bK-24) < 7)
	a0 = bJ
	goto aX
aY:
	if bL != 0 {
		bP = a0
		goto a3
	}
	if aZ != 103 {
		goto f
	}
	bM = g + 32
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	a1 = d7
	ar = bM
	goto aZ
a0:
	m.StepsLeft = b - 1
	d9 = Fn7755(m, ap, a1, aq, z)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a9
	}
	bO = d9
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bO
	eR = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = eS
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = ec
	goto a6
a4:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	eT = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = eU
	goto a5
a7:
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ&32767 | ef<<15
	goto f
a8:
	bR = g
	goto l
X:
	es = *(*int32)(unsafe.Add(a, uint32(V)))
	at = es
	goto Y
Z:
	if at != 0 {
		a3 = at
		bT = N
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(C)))
	au = eu
	goto aa
ab:
	m.StepsLeft = b - 1
	ew = Fn7281(m, au, 108, 24, 4)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		p = as
		q = au
		r = D
		s = N
		t = L
		u = C
		v = o
		w = 7
		goto a
	}
	j = ew
	goto ac
ad:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bW
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bW
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 27648
	eV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = eW
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = a2
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	eA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ez&32767 | eA<<15
	bS = a2
	goto ae
ag:
	m.StepsLeft = b - 1
	eC = Fn7684(m, f, a3, as)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		p = as
		q = a3
		r = D
		s = bT
		t = L
		u = C
		v = o
		w = 8
		goto a
	}
	bU = eC
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	goto b
aj:
	m.G0 = E + 16
	m.StepsLeft = b
	return 0
}
func Fn8300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cd, ce, cf, cg, ch, t, ci, cj, ck, cl, cm, cn, co, cp, e int32
	var p, af, aW, aX, O, A, q, cq, cr, cs, ct, cu, cv, cw, f, cx int32
	var cy, aY, c, B, cz, aZ, ag, cA, cB, cC, cD, cE, a0, cF, cG, ah int32
	var ai, cH, cI, cJ, cK, cL, cM, cN, aj, cO, a1, cP, cQ, ak, cR, cS int32
	var a2, cT, C, cU, a3, a4, cV, cW, cX, cY, cZ, c0, a5, c1, c2, c3 int32
	var a6, c4, al, c5, a7, c6, P, c7, c8, a8, c9, am, da, Q, db, an int32
	var dc, a9, F, R, dd, ba, de, bb, df, dg, d, dh, bc, di, r, x int32
	var G, dj, bd, dk, dl, dm, S, dn, do, be, dp, dq, ao, dr, T, ds int32
	var dt, H, bf, du, dv, dw, ap, dx, aq, dy, ar, dz, dA, dB, dC, dD int32
	var bg, dE, dF, as, at, dG, dH, dI, dJ, dK, dL, dM, au, dN, bh, dO int32
	var dP, av, dQ, dR, bi, dS, D, dT, bj, bk, dU, dV, dW, dX, dY, dZ int32
	var bl, d0, d1, d2, bm, d3, aw, d4, bn, d5, I, ax, bo, bp, bq, ay int32
	var d6, d7, br, d8, az, s, aA, E, U, V, d9, ea, eb, u, ec, ed int32
	var bs, ee, ef, eg, eh, ei, bt, ej, ek, W, bu, el, em, aB, en, eo int32
	var ep, eq, er, es, et, eu, bv, ev, ew, bw, ex, ey, ez, eA, eB, eC int32
	var eD, bx, eE, eF, eG, by, eH, y, eI, J, eJ, eK, X, eL, K, eM int32
	var eN, eO, eP, eQ, Y, eR, eS, eT, eU, L, bz, bA, bB, eV, eW, eX int32
	var eY, eZ, e0, e1, bC, e2, e3, bD, bE, bF, bG, e4, bH, bI, bJ, e5 int32
	var e6, e7, aC, bK, aD, aE, aF, bL, bM, aG, e8, bN, e9, fa, fb, fc int32
	var fd, fe, ff, fg, Z, fh, fi, fj, bO, fk, aH, fl, fm, aa, aI, fn int32
	var bP, ab, aJ, fo, fp, fq, aK, fr, fs, ft, bQ, bR, bS, bT, z, ac int32
	var aL, ad, fu, fv, aM, fw, bU, aN, aO, bV, fx, N, fy, fz, ae, fA int32
	var aP, fB, aQ, fC, bW, bX, bY, bZ, aR, b0, b1, b2, fD, b3, aS, b4 int32
	var b5, b6, b7, aT, fE, fF, fG, fH, fI, fJ, fK, fL, aU, fM, fN, fO int32
	var fP, fQ, fR, fS, b8, fT, b9, fU, aV, fV, ca, cb, fW, fX, fY, fZ int32
	var f0, f1, f2, cc, f3, f4, f5, f6, f7, f8, f9, g, h, i, j, k int32
	var l, n, o, ga, gb, gc, gd, ge, gf, v, gg, gh, gi int32
	w = 0
	cd = m.G1
	if cd == 2 {
		goto j
	}
	e = l0
	p = l1
	af = w
	aW = w
	aX = w
	O = w
	A = w
	q = w
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	f = w
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	c = aW
	B = aX
o:
	cz = m.G1
	aZ = 0
	if base.B2i32(cz == aZ)|base.B2i32(f == aZ) != 0 {
		goto p
	}
	al = af
q:
	c5 = m.G1
	if c5 == 0 {
		goto r
	}
	P = al
s:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	am = P
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	F = am
	R = O
w:
	dd = m.G1
	if F != 0 {
		goto x
	}
	ba = 1
y:
	if ba != 0 {
		goto z
	}
	bX = e
	bY = p
	bZ = F
	aR = B
	b0 = R
	b1 = A
	b2 = q
A:
	fD = m.G1
	if fD == 0 {
		goto B
	}
	b3 = bX
	aS = bY
	b4 = bZ
	b5 = aR
	b6 = b0
	b7 = b1
	aT = b2
C:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 11) != 0 {
		goto D
	}
E:
	f9 = m.G1
	if f9 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 32
	ch = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	co = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = ci
	p = cp
	af = ck
	aW = cj
	aX = cl
	O = cm
	A = cn
	q = co
	goto k
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = o
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = n
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 32
	m.StepsLeft = b
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	f = cw
	goto m
n:
	cy = m.G0
	aY = cy + -64
	m.G0 = aY
	c = aY
	B = 0
	goto o
p:
	ag = 0
	cA = m.G1
	if cA == 2 {
		goto G
	}
	ah = ag
	ai = ag
H:
	cH = m.G1
	if cH == 2 {
		goto I
	}
	aj = ag
J:
	cO = m.G1
	a1 = 0
	if base.B2i32(cO == a1)|base.B2i32(aj == a1) != 0 {
		goto K
	}
	ak = ai
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(aj == 1) != 0 {
		goto M
	}
	C = ah
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c4 = m.G1
	if c4 == 1 {
		g = e
		h = p
		i = af
		j = B
		k = O
		l = A
		n = q
		o = 0
		goto a
	}
	al = a6
	goto q
G:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	cG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ah = cF
	ai = cG
	goto H
e:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a4
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	a6 = 0
	goto d
I:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aj = cN
	goto J
K:
	m.StepsLeft = b - 1
	cP = Fn5695(m, 48)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a3 = ai
		a4 = 0
		goto e
	}
	ak = cP
	goto L
M:
	m.StepsLeft = b - 1
	cS = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cT = m.G1
	if cT == a2 {
		a3 = ak
		a4 = a2
		goto e
	}
	C = cS
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 19474032
	*(*int64)(unsafe.Add(a, uint32(C))) = 770
	a6 = C
	goto d
r:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+61)) = uint16(a7)
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(a7)
	P = c + 48
	goto s
t:
	m.StepsLeft = b - 1
	c8 = Fn8301(m, e, P)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c9 = m.G1
	if c9 == a8 {
		g = e
		h = p
		i = P
		j = B
		k = O
		l = A
		n = q
		o = a8
		goto a
	}
	am = c8
	goto u
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	db = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 5 <= uint32(an) {
		goto P
	}
	a9 = 0
Q:
	m.StepsLeft = b - 1
	Fn5720(m, db, int32(int64(a9)+int64(int32(12)<<(uint(an)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, Q, 24)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(am == 0)
	R = Q
	goto w
P:
	dc = *(*int32)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[91])))
	a9 = dc << 2
	goto Q
x:
	ba = dd
	goto y
z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
	d = B
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	r = F
	x = R
	G = A
U:
	dj = m.G1
	if G != 0 {
		goto V
	}
	bd = 1
W:
	if bd != 0 {
		goto X
	}
	T = G
Y:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto Z
	}
	H = base.B2i32(r == 0)
aa:
	if H != 0 {
		goto ab
	}
	bf = 1
ac:
	if bf != 0 {
		goto ad
	}
	aq = H
ae:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aw = r
ag:
	d4 = m.G1
	if d4 == 0 {
		goto ah
	}
	s = p
	aA = aw
	E = aq
	U = T
	V = q
ai:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	u = aA
ak:
	ec = m.G1
	if ec == 0 {
		goto al
	}
am:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	y = U
ao:
	eI = m.G1
	if eI != 0 {
		goto ap
	}
	J = base.B2i32(y == 0)
aq:
	eJ = m.G1
	if eJ == 0 {
		goto ar
	}
	X = e
as:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	aH = J
au:
	fl = m.G1
	if fl == 0 {
		goto av
	}
	aa = X
	aI = aH
aw:
	fn = m.G1
	if fn == 0 {
		goto ax
	}
	ab = u
	aJ = E
ay:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
	aK = aa
aA:
	fr = m.G1
	if fr != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aK
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = fs
	bR = ft
	bS = 0
	bT = s
aC:
	z = bQ
	ac = bR
	aL = bS
	ad = bT
aD:
	fu = m.G1
	if fu == 0 {
		goto aE
	}
aF:
	bX = ad
	bY = s
	bZ = z
	aR = d
	b0 = ac
	b1 = y
	b2 = aL
	goto A
R:
	bb = 1
	m.StepsLeft = b - 1
	df = Fn5534(m, bb, 36)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bb {
		g = e
		h = p
		i = F
		j = B
		k = R
		l = A
		n = q
		o = 2
		goto a
	}
	d = df
	goto S
T:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	r = di
	x = bc
	G = base.B2i32(bc == 0)
	goto U
V:
	bd = dj
	goto W
X:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 3) != 0 {
		goto aG
	}
	S = G
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
aJ:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 4) != 0 {
		goto aK
	}
	ao = S
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
aN:
	T = ao
	goto Y
aG:
	m.StepsLeft = b - 1
	dl = Fn5619(m, x, 56)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = e
		h = p
		i = r
		j = d
		k = x
		l = G
		n = q
		o = 3
		goto a
	}
	S = dl
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	goto aJ
aK:
	be = 4
	m.StepsLeft = b - 1
	dp = Fn5619(m, x, be)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		g = e
		h = p
		i = r
		j = d
		k = x
		l = S
		n = q
		o = be
		goto a
	}
	ao = dp
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	goto aN
Z:
	H = x
	goto aa
ab:
	bf = ds
	goto ac
ad:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 5) != 0 {
		goto aO
	}
	ap = H
aP:
	dx = m.G1
	if dx == 0 {
		goto aQ
	}
aR:
	aq = ap
	goto ae
aO:
	m.StepsLeft = b - 1
	dv = Fn5619(m, r, 4)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = e
		h = p
		i = r
		j = d
		k = H
		l = T
		n = q
		o = 5
		goto a
	}
	ap = dv
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	goto aR
af:
	ar = 0
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	as = ar
	at = ar
aT:
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	au = ar
aV:
	dN = m.G1
	bh = 0
	if base.B2i32(dN == bh)|base.B2i32(au == bh) != 0 {
		goto aW
	}
	av = at
aX:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(au == 1) != 0 {
		goto aY
	}
	D = as
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d3 = m.G1
	if d3 == 1 {
		g = e
		h = p
		i = r
		j = d
		k = aq
		l = T
		n = q
		o = 6
		goto a
	}
	aw = bm
	goto ag
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bg)))
	dF = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	as = dE
	at = dF
	goto aT
g:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bk
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = as
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	bm = 0
	goto f
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	au = dM
	goto aV
aW:
	m.StepsLeft = b - 1
	dO = Fn5695(m, 48)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bj = at
		bk = 0
		goto g
	}
	av = dO
	goto aX
aY:
	m.StepsLeft = b - 1
	dR = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dS = m.G1
	if dS == bi {
		bj = av
		bk = bi
		goto g
	}
	D = dR
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = av
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 19474032
	*(*int64)(unsafe.Add(a, uint32(D))) = 770
	bm = D
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+41)) = bn
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	I = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(I+bo)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay+44)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bq+bo)))
	br = base.B2i32(d6 != d7)
	if br == ax {
		goto a1
	}
	az = ax
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	s = I
	aA = az
	E = bp
	U = br
	V = ay
	goto ai
a1:
	d8 = *(*int32)(unsafe.Add(a, uint32(ay+48)))
	az = d8
	goto a2
aj:
	m.StepsLeft = b - 1
	ea = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		g = e
		h = s
		i = aA
		j = d
		k = E
		l = U
		n = V
		o = 7
		goto a
	}
	u = ea
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	goto am
an:
	bs = 0
	ee = m.G1
	if ee == 2 {
		goto a3
	}
	W = u
	bu = bs
a4:
	el = m.G0
	em = m.G1
	if em != 0 {
		goto a5
	}
	aB = el
a6:
	en = m.G1
	eo = m.G1
	if eo == 2 {
		goto a7
	}
	bv = bs
a8:
	if base.B2i32(en == 0)|base.B2i32(bv == 0) != 0 {
		goto a9
	}
	bw = W
ba:
	ex = m.G1
	if ex == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eH = m.G1
	if eH == 1 {
		g = e
		h = s
		i = u
		j = d
		k = E
		l = U
		n = V
		o = 8
		goto a
	}
	y = by
	goto ao
bc:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = W
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aB
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	by = 0
	goto h
a3:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	ek = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	W = ej
	bu = ek
	goto a4
a5:
	aB = bu
	goto a6
a7:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bv = eu
	goto a8
a9:
	m.StepsLeft = b - 1
	ev = Fn12260(m, W)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bc
	}
	bw = ev
	goto ba
bb:
	m.G0 = aB
	by = bw
	goto h
ap:
	J = V
	goto aq
ar:
	if J != 0 {
		aa = e
		aI = J
		goto aw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	X = eK
	goto as
at:
	K = 0
	eM = m.G1
	if eM == 2 {
		goto bd
	}
	L = X
	bz = K
	bA = K
	bB = K
be:
	eV = m.G1
	if eV == 2 {
		goto bf
	}
	bC = K
bg:
	e2 = m.G1
	e3 = m.G1
	if e3 != 0 {
		goto bh
	}
	bD = 12
	bE = *(*int32)(unsafe.Add(a, uint32(L+bD)))
	bF = 16
	bG = bE + bF
	e4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(L+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+bF)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ+44)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bI+bD)))
	if e5 == e6 {
		goto bi
	}
	aC = bH
bj:
	bK = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	aD = e4
	aE = bK
	aF = aC
	bL = base.B2i32(aC == bK)
bk:
	if bL != 0 {
		goto bl
	}
	bM = 1
bm:
	aG = 0
	e8 = m.G1
	if base.B2i32(e8 == aG)|base.B2i32(bC == aG) != 0 {
		goto bn
	}
	bN = aG
bo:
	if bN != 0 {
		goto bp
	}
bq:
	fa = m.G1
	if fa == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fk = m.G1
	if fk == 1 {
		g = X
		h = s
		i = u
		j = d
		k = E
		l = y
		n = J
		o = 9
		goto a
	}
	aH = bO
	goto au
bd:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	eS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	L = eR
	bz = eU
	bA = eS
	bB = eT
	goto be
bs:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aD
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	bO = 0
	goto i
bf:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bC = e1
	goto bg
bh:
	aD = bz
	aE = bA
	aF = bB
	bL = K
	goto bk
bi:
	e7 = *(*int32)(unsafe.Add(a, uint32(bJ+48)))
	aC = e7
	goto bj
bl:
	bM = e2
	goto bm
bn:
	bN = bM
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn11346(m, L, aE, aF)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bs
	}
	goto bq
br:
	bO = aD
	goto i
av:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = u
	ac = E
	aL = aH
	ad = fm
	goto aD
ax:
	bP = c + 8
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bP
	ab = c + 36
	aJ = bP
	goto ay
az:
	m.StepsLeft = b - 1
	fp = Fn8302(m, ab, aa)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		g = aa
		h = s
		i = ab
		j = d
		k = aJ
		l = y
		n = aI
		o = 10
		goto a
	}
	aK = fp
	goto aA
aB:
	bQ = ab
	bR = aJ
	bS = aI
	bT = aK
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = ac
	fv = m.G0
	aM = fv - 16
	m.G0 = aM
	if z == 0 {
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, _consts[66]))
	if fw != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn12592(m, z)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = aM + 16
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if 5 <= uint32(aQ) {
		goto bu
	}
	bW = 0
bv:
	m.StepsLeft = b - 1
	Fn5720(m, fB, int32(int64(bW)+int64(int32(12)<<(uint(aQ)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, aP, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	if y != 0 {
		b3 = ad
		aS = s
		b4 = z
		b5 = d
		b6 = ac
		b7 = y
		aT = aL
		goto C
	}
	goto aF
bt:
	bU = *(*int32)(unsafe.Add(a, _consts[63]))
	if bU == 0 {
		goto bw
	}
	N = bU
bx:
	if N == 0 {
		ae = N
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, _consts[67]))
	if fy != 0 {
		ae = N
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(N+328)))
	m.StepsLeft = b - 1
	Fn5620(m, fz, z)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	fA = Fn5502(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, fA, z)
	a = m.M
	b = m.StepsLeft
	goto c
bw:
	m.StepsLeft = b - 1
	aN = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	aO = 0
	if aN == aO {
		ae = aO
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if bV == 0 {
		ae = aO
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	N = fx
	goto bx
bu:
	fC = *(*int32)(unsafe.Add(a, uint32(aQ<<3)+uint32(_consts[91])))
	bW = fC << 2
	goto bv
B:
	m.G0 = c - -64
	m.StepsLeft = b
	return aR
D:
	fF = m.G1
	if fF == 2 {
		goto by
	}
	aU = aS
bz:
	fM = m.G1
	if fM == 2 {
		goto bA
	}
	b8 = 0
bB:
	fT = m.G1
	if fT == 0 {
		goto bC
	}
	aV = aU
bD:
	fV = m.G1
	ca = 0
	if base.B2i32(fV == ca)|base.B2i32(b8 == ca) != 0 {
		goto bE
	}
bF:
	fX = m.G1
	if fX == 0 {
		goto bG
	}
bH:
	f8 = m.G1
	if f8 == 1 {
		g = b3
		h = aS
		i = b4
		j = b5
		k = b6
		l = b7
		n = aT
		o = 11
		goto a
	}
	goto E
by:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	aU = fL
	goto bz
bI:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cc
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = aV
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + cc
	goto bH
bA:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	b8 = fS
	goto bB
bC:
	b9 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(b9+16))) = aT
	fU = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	aV = fU
	goto bD
bE:
	cb = 1
	m.StepsLeft = b - 1
	Fn12261(m, aV, cb)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cb {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cL, cM, cN, cO, cP, i, cQ, cR, cS, cT, cU, cV, cW, t, bc int32
	var bd, be, az, bf, w, cX, cY, cZ, c0, c1, c2, c3, g, c4, c5, aA int32
	var c6, bg, bh, bi, O, c7, P, aB, c8, e, Q, c, x, d, c9, da int32
	var R, db, dc, y, dd, bj, de, df, aC, dg, bk, bl, dh, bm, bn, S int32
	var T, U, di, dj, V, dk, dl, bo, dm, aD, dn, bp, bq, do, br, dp int32
	var bs, aE, W, bt, dq, bu, u, dr, ds, dt, f, du, bv, dv, bw, aF int32
	var bx, dw, dx, by, dy, aG, aH, bz, X, aI, Y, dz, bA, dA, Z, aa int32
	var dB, ab, dC, dD, dE, dF, dG, z, dH, dI, dJ, dK, dL, ac, ad, bB int32
	var bC, bD, dM, dN, dO, dP, dQ, dR, dS, A, dT, bE, dU, bF, bG, dV int32
	var dW, aJ, bH, dX, ae, v, aK, aL, dY, bI, bJ, dZ, d0, aM, d1, d2 int32
	var af, bK, aN, d3, d4, bL, d5, B, d6, d7, d8, d9, bM, ea, eb, ag int32
	var ec, ed, ee, ah, ef, bN, bO, eg, bP, bQ, eh, ai, aj, ei, ej, ek int32
	var el, em, en, C, eo, ep, eq, bR, er, aO, es, bS, bT, et, ak, bU int32
	var bV, eu, al, ev, bW, ew, ex, ey, ez, eA, D, eB, eC, am, bX, eD int32
	var eE, eF, eG, eH, eI, eJ, aP, eK, eL, j, bY, eM, aQ, E, eN, bZ int32
	var eO, eP, eQ, eR, b0, eS, eT, b1, eU, eV, eW, eX, eY, eZ, F, e0 int32
	var e1, e2, e3, e4, b2, b3, b4, e5, b5, b6, e6, b7, an, G, aR, b8 int32
	var b9, e7, H, ao, ap, aS, aT, e8, aU, aV, aq, ar, e9, fa, fb, aW int32
	var aX, fc, ca, cb, cc, aY, cd, fd, ce, fe, aZ, ff, fg, cf, fh, fi int32
	var fj, fk, fl, I, fm, fn, as, cg, fo, fp, fq, fr, fs, ft, fu, a0 int32
	var fv, fw, k, ch, fx, a1, J, fy, ci, fz, fA, fB, fC, cj, fD, fE int32
	var ck, fF, fG, fH, fI, fJ, fK, K, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var l, n, o, p, q, r, fT, fU, fV, fW, fX, fY, s, fZ, f0, f1 int32
	var cl, cm, a2, f2, f3, f4, cn, co, a3, f5, at, f6, f7, f8, L, au int64
	var f9, av, a4, cp, cq, a5, cr, ga, cs, gb, ct, a6, cu, cv, cw, cx int64
	var cy, cz, a7, gc, gd, ge, cA, cB, a8, gf, aw, gg, gh, gi, N, ax int64
	var gj, ay, a9, cC, cD, ba, cE, gk, cF, gl, cG, bb, cH, cI, cJ, cK int64
	_, _ = eR, fC
	h = 0
	cL = m.G1
	if cL == 2 {
		goto l
	}
	t = l0
	bc = h
	bd = h
	be = h
	az = h
	bf = h
	w = h
m:
	cX = m.G1
	if cX == 2 {
		goto n
	}
	g = h
o:
	c4 = m.G1
	if c4 == 0 {
		goto p
	}
	e = bc
	Q = bd
	c = be
	x = az
	d = bf
q:
	c9 = m.G1
	if c9 == 0 {
		goto r
	}
	R = Q
s:
	db = m.G1
	if db == 0 {
		goto t
	}
	y = R
u:
	dd = m.G1
	bj = 0
	if base.B2i32(dd == bj)|base.B2i32(g == bj) != 0 {
		goto v
	}
	aC = x
w:
	dg = m.G1
	if dg == 0 {
		aE = y
		W = aC
		bt = w
		goto x
	}
	bk = y
	bl = aC
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	S = bk
	T = bl
	U = w
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	V = S
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aD = T
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
G:
	bp = V
	bq = aD
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	bs = bp
J:
	aE = bs
	W = bq
	bt = U
x:
	dq = m.G1
	if dq == 0 {
		goto K
	}
	u = bt
L:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	f = e
N:
	du = m.G1
	if du == 0 {
		goto O
	}
	X = f
	aI = aE
	Y = W
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	Z = X
	aa = aI
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aO = aa
T:
	es = m.G1
	if es == 0 {
		goto U
	}
	ak = Z
	bU = aO
V:
	bV = bU
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G1
	if eu == 0 {
		goto X
	}
	al = bV
Y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	e4 = m.G1
	if e4 == 0 {
		goto ab
	}
	b4 = al
ac:
	e5 = m.G1
	if e5 == 0 {
		goto b
	}
	b5 = ak
	b6 = b4
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	H = b5
	ao = b6
	ap = Y
	aS = d
	aT = u
af:
	e8 = m.G1
	if e8 == 0 {
		goto ag
	}
	aq = aS
	ar = aT
ah:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	fb = m.G1
	if fb == 0 {
		goto ak
	}
al:
	aW = aq
	aX = ar
d:
	fc = m.G1
	if fc == 0 {
		goto am
	}
	ca = H
	cb = ao
	cc = ap
	aY = aW
	cd = aX
an:
	fd = m.G1
	if fd == 0 {
		goto ao
	}
	aZ = ca
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = m.G1
	if ff == 0 {
		goto ap
	}
aq:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
as:
	fP = m.G1
	if fP == 0 {
		goto at
	}
b:
	fR = m.G1
	if fR == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = cQ
	bc = cW
	bd = cR
	be = cS
	az = cV
	bf = cT
	w = cU
	goto m
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = r
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 28
	m.StepsLeft = b
	return 0
n:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	g = c3
	goto o
p:
	c5 = m.G0
	aA = c5 - 48
	m.G0 = aA
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, _consts[63]))
	if bg != 0 {
		P = bg
		aB = az
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = bh
	bi = 0
	O = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	if O == bi {
		P = bi
		aB = O
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = c7
	aB = O
f:
	c8 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	e = P
	Q = base.B2i32(c8 == 0)
	c = aA
	x = aB
	d = c6
	goto q
r:
	if Q != 0 {
		ca = e
		cb = Q
		cc = x
		aY = d
		cd = w
		goto an
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e+96))))
	R = base.B2i32(da != 1)
	goto s
t:
	if R != 0 {
		bk = R
		bl = x
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, _consts[93]))
	y = dc
	goto u
v:
	m.StepsLeft = b - 1
	de = Fn8230(m, y, e)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		l = e
		n = y
		o = x
		p = d
		q = w
		r = 0
		goto a
	}
	aC = de
	goto w
z:
	bm = e + 92
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	S = bn & -3
	T = bn
	U = bm
	goto A
B:
	if S != 0 {
		bp = S
		bq = T
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, _consts[93]))
	V = dj
	goto C
D:
	m.StepsLeft = b - 1
	dl = Fn8230(m, V, e)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dm = m.G1
	if dm == bo {
		l = e
		n = V
		o = T
		p = d
		q = U
		r = bo
		goto a
	}
	aD = dl
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	goto G
I:
	br = e + 96
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dp)
	bs = br
	goto J
K:
	bu = t + 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = W
	u = bu
	goto L
M:
	m.StepsLeft = b - 1
	ds = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		l = e
		n = aE
		o = W
		p = d
		q = u
		r = 2
		goto a
	}
	f = ds
	goto N
O:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	bw = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(d+40))) = f
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = aF + 20
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	if dw&bv != 0 {
		goto av
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dx
aw:
	dy = *(*int32)(unsafe.Add(a, uint32(by+4)))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = dy
	aG = d + 60
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		goto ax
	}
	bz = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	X = aH
	aI = aG
	Y = aF
	goto P
av:
	by = bx
	goto aw
ax:
	bz = aH
	goto ay
Q:
	if X != 0 {
		b5 = X
		b6 = aI
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	dA = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Z = bA
	aa = dA
	goto R
S:
	ab = 0
	dC = m.G1
	if dC == 2 {
		goto az
	}
	ac = Z
	ad = aa
	bB = ab
	bC = ab
	bD = ab
aA:
	dM = m.G1
	if dM == 2 {
		goto aB
	}
	A = ab
aC:
	dT = m.G1
	if dT == 0 {
		goto aD
	}
	ae = ad
	v = bB
	aK = bC
	aL = bD
aE:
	dY = m.G1
	bI = 0
	if base.B2i32(dY == bI)|base.B2i32(A == bI) != 0 {
		goto aF
	}
	aM = ae
aG:
	d1 = m.G1
	d2 = m.G1
	if d2 != 0 {
		goto aH
	}
	af = base.B2i32(aM == 0)
aI:
	if af != 0 {
		goto aJ
	}
	bK = 1
aK:
	if bK != 0 {
		goto aL
	}
	bO = af
aM:
	eg = m.G1
	if eg != 0 {
		goto aN
	}
	bP = 10
aO:
	bQ = bP
aP:
	eh = m.G1
	if eh == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	er = m.G1
	if er == 1 {
		l = Z
		n = aa
		o = Y
		p = d
		q = u
		r = 3
		goto a
	}
	aO = bR
	goto T
az:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 20
	dG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = dH
	ad = dL
	bB = dI
	bC = dJ
	bD = dK
	goto aA
c:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aj
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aL
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	bR = 0
	goto g
aB:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	A = dS
	goto aC
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if bE != 0 {
		goto aR
	}
	bF = 0
aS:
	bG = ad + 20
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if dV&1 == 0 {
		goto aT
	}
	aJ = bG
aU:
	bH = aJ + 4
	dX = *(*int32)(unsafe.Add(a, uint32(bH)))
	ae = dX
	v = bF
	aK = aJ
	aL = bH
	goto aE
aR:
	dU = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = dU
	goto aS
aT:
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	aJ = dW
	goto aU
aF:
	bJ = 0
	m.StepsLeft = b - 1
	dZ = Fn8400(m, v, ae, bJ)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		ai = ae
		aj = bJ
		goto c
	}
	aM = dZ
	goto aG
aH:
	af = aM
	goto aI
aJ:
	bK = d1
	goto aK
aL:
	aN = af
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(A == 1) != 0 {
		goto aW
	}
	B = aN
aX:
	d6 = m.G1
	if base.B2i32(d6 == 0)&base.B2i32(B != 10) != 0 {
		bQ = B
		goto aP
	}
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(A == 2) != 0 {
		goto aY
	}
	bM = B
aZ:
	ea = m.G1
	if ea == 0 {
		goto a0
	}
	ag = bM
a1:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(A == 3) != 0 {
		goto a2
	}
	ah = ag
a3:
	ef = m.G1
	if ah != 0 {
		goto a4
	}
	bN = 1
a5:
	if bN == 0 {
		aN = ah
		goto aV
	}
	bO = ah
	goto aM
aW:
	m.StepsLeft = b - 1
	d4 = Fn8240(m, v, aK)
	a = m.M
	b = m.StepsLeft
	bL = 1
	d5 = m.G1
	if d5 == bL {
		ai = aN
		aj = bL
		goto c
	}
	B = d4
	goto aX
aY:
	m.StepsLeft = b - 1
	d8 = Fn8241(m, ac, v, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		ai = B
		aj = 2
		goto c
	}
	bM = d8
	goto aZ
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = eb
	goto a1
a2:
	m.StepsLeft = b - 1
	ed = Fn8400(m, v, ag, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		ai = ag
		aj = 3
		goto c
	}
	ah = ed
	goto a3
a4:
	bN = ef
	goto a5
aN:
	bP = bO
	goto aO
aQ:
	bR = bQ
	goto g
U:
	if aO != 10 {
		goto b
	}
	bS = d + 60
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	et = base.B2i32(bT != 2)
	if bT != 2 {
		goto b
	}
	ak = bS
	bU = et
	goto V
X:
	cl = 100
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cm
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cl
	al = c + 16
	goto Y
Z:
	bW = 0
	a2 = 0
	ew = m.G1
	if ew == 2 {
		goto a6
	}
	am = al
	bX = bW
	cn = a2
	co = a2
	a3 = a2
a7:
	eD = m.G1
	if eD == 2 {
		goto a8
	}
	aP = bW
a9:
	eK = m.G1
	if eK == 0 {
		goto ba
	}
	aQ = am
	E = bX
	L = cn
	au = co
bb:
	eN = m.G1
	bZ = 0
	if base.B2i32(eN == bZ)|base.B2i32(aP == bZ) != 0 {
		goto bc
	}
	av = a3
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
	a6 = L
	cu = au
bf:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aP == 1) != 0 {
		goto bg
	}
bh:
	eT = m.G1
	if eT == 0 {
		goto bi
	}
h:
	e3 = m.G1
	if e3 == 1 {
		l = ak
		n = al
		o = Y
		p = d
		q = u
		r = 4
		goto a
	}
	goto aa
a6:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 32
	eA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	f2 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	f3 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	f4 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = eB
	bX = eC
	cn = f2
	co = f3
	a3 = f4
	goto a7
i:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = b1
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cx
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 32
	goto h
a8:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aP = eJ
	goto a9
ba:
	eL = m.G0
	j = eL - 48
	m.G0 = j
	m.StepsLeft = b - 1
	bY = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bY
	f5 = *(*int64)(unsafe.Add(a, uint32(am)))
	at = 0
	m.StepsLeft = b - 1
	Fn12614(m, j+16, f5, at, 1000000000, at)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	Fn12614(m, j, f6, at, 1000, at)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int64)(unsafe.Add(a, uint32(j)))
	f8 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	aQ = eM
	E = j
	L = f8
	au = f7
	goto bb
bc:
	m.StepsLeft = b - 1
	f9 = Fn10014(m)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		cv = L
		cw = au
		cx = a3
		b1 = 0
		goto i
	}
	av = f9
	goto bd
be:
	a4 = L + au
	if uint64(a4) < uint64(L) {
		goto bj
	}
	cp = a4
bk:
	cq = av + cp
	a5 = -1
	if uint64(cq) < uint64(av) {
		goto bl
	}
	cr = cq
bm:
	ga = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if ga != 0 {
		goto bn
	}
	cs = cr
bo:
	gb = *(*int64)(unsafe.Add(a, uint32(E)+24))
	if gb != 0 {
		goto bp
	}
	ct = cs
bq:
	a6 = ct
	cu = a4
	goto bf
bj:
	cp = -1
	goto bk
bl:
	cr = a5
	goto bm
bn:
	cs = a5
	goto bo
bp:
	ct = a5
	goto bq
bg:
	m.StepsLeft = b - 1
	eR = Fn10058(m, aQ, a6, 2)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eS = m.G1
	if eS == b0 {
		cv = a6
		cw = cu
		cx = av
		b1 = b0
		goto i
	}
	goto bh
bi:
	m.G0 = E + 48
	goto h
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b3 = base.B2i32(b2 == 2)
	if b2 == 2 {
		bV = b3
		goto W
	}
	b4 = b3
	goto ac
ae:
	b7 = d + 40
	an = *(*int32)(unsafe.Add(a, uint32(b7)))
	G = an + 12
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	b8 = an + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = b9
	*(*int32)(unsafe.Add(a, uint32(b9))) = aR
	*(*int32)(unsafe.Add(a, uint32(b8))) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = G
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(an+21))))
	H = an
	ao = base.B2i32(e7 != 1)
	ap = b7
	aS = G
	aT = aR
	goto af
ag:
	if ao != 0 {
		aW = aS
		aX = aT
		goto d
	}
	aU = H + 8
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		aW = aU
		aX = aV
		goto d
	}
	aq = aU
	ar = aV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8228(m, ar)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		l = H
		n = ao
		o = ap
		p = aq
		q = ar
		r = 5
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto al
am:
	m.StepsLeft = b - 1
	Fn5720(m, H, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto b
ao:
	ce = aY + 60
	fe = *(*int32)(unsafe.Add(a, uint32(ce)))
	if fe != 0 {
		goto b
	}
	aZ = ce
	goto e
ap:
	cy = 100
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cy
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(c))) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	goto aq
ar:
	cf = 0
	a7 = 0
	fh = m.G1
	if fh == 2 {
		goto br
	}
	as = c
	cg = cf
	cA = a7
	cB = a7
	a8 = a7
bs:
	fo = m.G1
	if fo == 2 {
		goto bt
	}
	a0 = cf
bu:
	fv = m.G1
	if fv == 0 {
		goto bv
	}
	a1 = as
	J = cg
	N = cA
	ax = cB
bw:
	fy = m.G1
	ci = 0
	if base.B2i32(fy == ci)|base.B2i32(a0 == ci) != 0 {
		goto bx
	}
	ay = a8
by:
	fA = m.G1
	if fA == 0 {
		goto bz
	}
	bb = N
	cH = ax
bA:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(a0 == 1) != 0 {
		goto bB
	}
bC:
	fE = m.G1
	if fE == 0 {
		goto bD
	}
j:
	fO = m.G1
	if fO == 1 {
		l = aZ
		n = cb
		o = cc
		p = aY
		q = cd
		r = 6
		goto a
	}
	goto as
br:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 32
	fl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(I)))
	gc = *(*int64)(unsafe.Add(a, uint32(I)+8))
	gd = *(*int64)(unsafe.Add(a, uint32(I)+16))
	ge = *(*int64)(unsafe.Add(a, uint32(I)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	as = fm
	cg = fn
	cA = gc
	cB = gd
	a8 = ge
	goto bs
k:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ck
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cK
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 32
	goto j
bt:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	a0 = fu
	goto bu
bv:
	fw = m.G0
	k = fw - 48
	m.G0 = k
	m.StepsLeft = b - 1
	ch = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = ch
	gf = *(*int64)(unsafe.Add(a, uint32(as)))
	aw = 0
	m.StepsLeft = b - 1
	Fn12614(m, k+16, gf, aw, 1000000000, aw)
	a = m.M
	b = m.StepsLeft
	gg = *(*int64)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn12614(m, k, gg, aw, 1000, aw)
	a = m.M
	b = m.StepsLeft
	gh = *(*int64)(unsafe.Add(a, uint32(k)))
	gi = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	a1 = fx
	J = k
	N = gi
	ax = gh
	goto bw
bx:
	m.StepsLeft = b - 1
	gj = Fn10014(m)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		cI = N
		cJ = ax
		cK = a8
		ck = 0
		goto k
	}
	ay = gj
	goto by
bz:
	a9 = N + ax
	if uint64(a9) < uint64(N) {
		goto bE
	}
	cC = a9
bF:
	cD = ay + cC
	ba = -1
	if uint64(cD) < uint64(ay) {
		goto bG
	}
	cE = cD
bH:
	gk = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if gk != 0 {
		goto bI
	}
	cF = cE
bJ:
	gl = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if gl != 0 {
		goto bK
	}
	cG = cF
bL:
	bb = cG
	cH = a9
	goto bA
bE:
	cC = -1
	goto bF
bG:
	cE = ba
	goto bH
bI:
	cF = ba
	goto bJ
bK:
	cG = ba
	goto bL
bB:
	m.StepsLeft = b - 1
	fC = Fn10058(m, a1, bb, 2)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fD = m.G1
	if fD == cj {
		cI = bb
		cJ = cH
		cK = ay
		ck = cj
		goto k
	}
	goto bC
bD:
	m.G0 = J + 48
	goto j
at:
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fQ == 0 {
		goto e
	}
	goto b
au:
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(t+8))) = uint8(fS)
	m.G0 = c + 48
	m.StepsLeft = b
	return 2
}
func Fn8498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ch, ci, cj, ck, cl, u, cm, cn, co, cp, cq, cr, cs, ct, c int32
	var C, ba, bb, aB, v, bc, bd, cu, cv, cw, cx, cy, cz, cA, g, cB int32
	var cC, aC, cD, cE, aD, be, bf, W, d, f, X, cF, bg, e, aE, cG int32
	var cH, bh, cI, Y, cJ, bi, cK, cL, Z, cM, cN, aa, cO, cP, bj, cQ int32
	var ab, cR, bk, bl, cS, bm, h, ac, cT, cU, cV, ad, cW, cX, cY, ae int32
	var cZ, c0, af, c1, c2, c3, ag, c4, bn, aF, c5, aG, c6, c7, c8, c9 int32
	var da, bo, db, dc, r, J, dd, de, df, dg, dh, di, dj, aH, dk, aI int32
	var dl, dm, bp, bq, br, dn, do, dp, bs, dq, dr, bt, ah, ds, bu, dt int32
	var bv, du, w, dv, aJ, dw, bw, bx, F, dx, by, bz, dy, dz, dA, dB int32
	var dC, dD, bA, dE, dF, dG, aK, dH, ai, dI, bB, aL, dJ, aM, dK, dL int32
	var dM, dN, dO, bC, dP, dQ, s, K, dR, dS, dT, dU, dV, dW, dX, aN int32
	var dY, aO, dZ, d0, bD, bE, bF, d1, d2, d3, bG, d4, d5, bH, aj, d6 int32
	var bI, d7, bJ, d8, x, d9, aP, ea, bK, bL, G, eb, bM, bN, ec, ed int32
	var ee, ef, eg, eh, bO, ei, ej, ek, aQ, el, ak, em, t, i, j, en int32
	var al, eo, am, ep, eq, er, an, es, et, bP, aR, bQ, eu, ao, ev, ap int32
	var ew, aS, bR, aT, aU, aV, aW, aq, L, aX, ex, ey, ez, ar, eA, eB int32
	var bS, bT, bU, bV, bW, eC, H, as, D, N, at, eD, eE, bX, bY, eF int32
	var bZ, b0, b1, O, aY, eG, eH, eI, aZ, eJ, P, Q, eK, eL, eM, eN int32
	var eO, eP, a0, eQ, eR, eS, a1, y, z, eT, eU, eV, eW, eX, eY, eZ int32
	var au, e0, av, e1, e2, R, e3, e4, E, aw, e5, b2, e6, e7, a2, e8 int32
	var e9, ax, fa, fb, b3, fc, ay, fd, b4, a3, fe, b5, b6, S, T, ff int32
	var fg, az, fh, fi, fj, I, fk, a4, a5, a6, fl, fm, fn, fo, fp, fq int32
	var a7, fr, fs, ft, b7, fu, b8, b9, U, fv, a8, fw, fx, fy, fz, fA int32
	var fB, ca, fC, fD, aA, a9, fE, fF, fG, fH, fI, fJ, fK, fL, cb, cc int32
	var fM, fN, cd, fO, fP, fQ, fR, fS, fT, fU, ce, fV, fW, fX, cf, fY int32
	var cg, V, fZ, k, l, n, o, p, q, f0, f1, f2, f3, f4, f5, A int32
	var f6, f7, f8 int32
	B = 0
	ch = m.G1
	if ch == 2 {
		goto s
	}
	c = l0
	C = l1
	ba = B
	bb = B
	aB = B
	v = B
	bc = B
	bd = B
t:
	cu = m.G1
	if cu == 2 {
		goto u
	}
	g = B
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	W = ba
	d = bb
	f = bc
	X = bd
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	e = W
	aE = aB
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	Y = aE
B:
	cJ = m.G1
	bi = 0
	if base.B2i32(cJ == bi)|base.B2i32(g == bi) != 0 {
		goto C
	}
	Z = Y
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	aa = Z
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	ab = aa
H:
	cR = m.G1
	if ab != 0 {
		goto I
	}
	bk = 1
J:
	if bk == 0 {
		t = e
		i = ab
		j = v
		goto b
	}
	bl = ab
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	h = bl
	ac = v
M:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	ad = ac
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	ae = ad
Q:
	cZ = m.G1
	if cZ == 0 {
		goto R
	}
	af = ae
S:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	ag = af
U:
	c4 = m.G1
	if ag != 0 {
		goto V
	}
	bn = 1
W:
	if bn == 0 {
		t = e
		i = h
		j = ag
		goto b
	}
	aF = ag
X:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	ai = aF
Z:
	dI = m.G1
	if dI == 0 {
		goto aa
	}
	aL = ai
ab:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
	ak = aL
ad:
	em = m.G1
	if base.B2i32(em == 0)&base.B2i32(ak == 2) != 0 {
		H = c
		as = e
		D = d
		N = h
		at = ak
		goto ae
	}
	t = e
	i = h
	j = ak
b:
	en = m.G1
	if en != 0 {
		goto af
	}
	al = base.B2i32(d == 2)
ag:
	eo = m.G1
	if eo == 0 {
		goto ah
	}
	am = al
ai:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	an = d
ak:
	es = m.G1
	if es == 0 {
		goto al
	}
	bP = an
am:
	aR = am
	bQ = bP
an:
	eu = m.G1
	if eu != 0 {
		goto ao
	}
	ao = base.B2i32(f == 2)
ap:
	ev = m.G1
	if ev == 0 {
		goto aq
	}
	aW = c
	aq = aR
	L = ao
	aX = i
ar:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	ar = aW
at:
	eA = m.G1
	if eA == 0 {
		goto au
	}
	bS = ar
av:
	bT = bS
	bU = aq
	bV = L
	bW = aX
aw:
	eC = m.G1
	if eC == 0 {
		goto ax
	}
	H = bT
	as = bU
	D = bV
	N = bW
	at = j
ae:
	eD = m.G1
	if eD == 0 {
		goto ay
	}
	O = H
	aY = as
az:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
	aZ = aY
aB:
	eJ = m.G1
	if eJ == 0 {
		b9 = O
		U = aZ
		goto aC
	}
	P = O
	Q = aZ
h:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 9) != 0 {
		goto aD
	}
	b8 = Q
aE:
	b9 = P
	U = b8
aC:
	fv = m.G1
	if fv == 0 {
		goto aF
	}
	a8 = b9
aG:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 10) != 0 {
		goto aH
	}
	cg = U
aI:
	V = cg
f:
	fZ = m.G1
	if fZ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 32
	cl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cm
	C = ct
	ba = co
	bb = cn
	aB = cp
	v = cq
	bc = cr
	bd = cs
	goto t
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = q
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = X
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 32
	m.StepsLeft = b
	return 0
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto v
w:
	cC = m.G0
	aC = cC - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = C
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if cD&4064 != 0 {
		goto aK
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aD = cE
aL:
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	bf = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	W = (be | bf) & 1
	d = be
	f = bf
	X = aC
	goto x
aK:
	aD = c + 16
	goto aL
y:
	if W != 0 {
		t = W
		i = aB
		j = v
		goto b
	}
	bg = int32(uint32(d&2) >> 1)
	e = bg | base.B2i32(d == 0)
	aE = bg
	goto z
A:
	if e != 0 {
		bl = aE
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = cH&31 - 4
	switch bh {
	case 0, 6:
		t = e
		i = bh
		j = v
		goto b
	default:
	}
	cI = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = cI
	goto B
C:
	m.StepsLeft = b - 1
	cK = Fn7513(m, d, Y)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = c
		l = e
		n = d
		o = Y
		p = v
		q = 0
		goto a
	}
	Z = cK
	goto D
E:
	if Z != 0 {
		t = e
		i = Z
		j = v
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, _consts[95]))
	aa = cN
	goto F
G:
	m.StepsLeft = b - 1
	cP = Fn7513(m, d, aa)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cQ = m.G1
	if cQ == bj {
		k = c
		l = e
		n = d
		o = aa
		p = v
		q = bj
		goto a
	}
	ab = cP
	goto H
I:
	bk = cR
	goto J
L:
	bm = int32(uint32(f&2) >> 1)
	h = bm | base.B2i32(f == 0)
	ac = bm
	goto M
N:
	if h != 0 {
		aF = ac
		goto X
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cU&31 - 4 {
	case 0, 6:
		t = e
		i = h
		j = ac
		goto b
	default:
	}
	cV = *(*int32)(unsafe.Add(a, _consts[94]))
	ad = cV
	goto O
P:
	m.StepsLeft = b - 1
	cX = Fn7513(m, f, ad)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = c
		l = e
		n = d
		o = h
		p = ad
		q = 2
		goto a
	}
	ae = cX
	goto Q
R:
	if ae != 0 {
		t = e
		i = h
		j = ae
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[95]))
	af = c0
	goto S
T:
	m.StepsLeft = b - 1
	c2 = Fn7513(m, f, af)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = c
		l = e
		n = d
		o = h
		p = af
		q = 3
		goto a
	}
	ag = c2
	goto U
V:
	bn = c4
	goto W
Y:
	aG = 0
	c6 = m.G1
	if c6 == 2 {
		goto aM
	}
	r = d
	J = 16789382
aN:
	dd = m.G1
	if dd == 2 {
		goto aO
	}
	aH = aG
aP:
	dk = m.G1
	if dk != 0 {
		goto aQ
	}
	aI = r & 1
aR:
	dl = m.G1
	if dl != 0 {
		goto aS
	}
	if aI != 0 {
		F = r
		goto c
	}
	if r == 0 {
		goto l
	}
	if r&2 != 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if dm&31 == 10 {
		F = r
		goto c
	}
l:
	m.StepsLeft = b - 1
	bp = Fn7536(m, J)
	a = m.M
	b = m.StepsLeft
	bq = bp
	br = base.B2i32(11 < uint32(bp))
aT:
	dn = m.G1
	if br|dn == 0 {
		goto aU
	}
	dp = m.G1
	bs = 0
	if base.B2i32(dp == bs)|base.B2i32(aH == bs) != 0 {
		goto aV
	}
	bt = J
aW:
	ah = bt
aX:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(aH == 1) != 0 {
		goto aY
	}
	w = ah
aZ:
	dv = m.G1
	if dv == 0 {
		goto a0
	}
	bx = r
a1:
	F = bx
c:
	dx = m.G1
	if dx == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		k = c
		l = e
		n = d
		o = h
		p = aF
		q = 4
		goto a
	}
	ai = aK
	goto Z
aM:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 8
	da = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(bo)))
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	r = db
	J = dc
	goto aN
m:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bz
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = r
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = by
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	aK = 0
	goto i
aO:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	aH = dj
	goto aP
aQ:
	aI = aG
	goto aR
aS:
	bq = aI
	br = aG
	goto aT
aU:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<3)+uint32(_consts[96]))))
	ah = do
	goto aX
aV:
	m.StepsLeft = b - 1
	dq = Fn9861(m, J)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		by = J
		bz = 0
		goto m
	}
	bt = dq
	goto aW
aY:
	bu = 0
	m.StepsLeft = b - 1
	dt = Fn10917(m, r, ah, bu, bu)
	a = m.M
	b = m.StepsLeft
	bv = 1
	du = m.G1
	if du == bv {
		by = ah
		bz = bv
		goto m
	}
	w = dt
	goto aZ
a0:
	aJ = 2
	if w == 10 {
		F = aJ
		goto c
	}
	if w&1 != 0 {
		goto a3
	}
	if w == 0 {
		F = aJ
		goto c
	}
	if w&2 != 0 {
		F = aJ
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if dw&31 != 10 {
		goto a4
	}
	bw = w
a5:
	bx = bw
	goto a1
a3:
	aK = w
	goto i
a4:
	bw = 2
	goto a5
a2:
	aK = F
	goto i
aa:
	bB = base.B2i32(ai != 2)
	if ai != 2 {
		t = e
		i = h
		j = bB
		goto b
	}
	aL = bB
	goto ab
ac:
	aM = 0
	dK = m.G1
	if dK == 2 {
		goto a6
	}
	s = f
	K = 16789382
a7:
	dR = m.G1
	if dR == 2 {
		goto a8
	}
	aN = aM
a9:
	dY = m.G1
	if dY != 0 {
		goto ba
	}
	aO = s & 1
bb:
	dZ = m.G1
	if dZ != 0 {
		goto bc
	}
	if aO != 0 {
		G = s
		goto d
	}
	if s == 0 {
		goto n
	}
	if s&2 != 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d0&31 == 10 {
		G = s
		goto d
	}
n:
	m.StepsLeft = b - 1
	bD = Fn7536(m, K)
	a = m.M
	b = m.StepsLeft
	bE = bD
	bF = base.B2i32(11 < uint32(bD))
bd:
	d1 = m.G1
	if bF|d1 == 0 {
		goto be
	}
	d3 = m.G1
	bG = 0
	if base.B2i32(d3 == bG)|base.B2i32(aN == bG) != 0 {
		goto bf
	}
	bH = K
bg:
	aj = bH
bh:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aN == 1) != 0 {
		goto bi
	}
	x = aj
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
	bL = s
bl:
	G = bL
d:
	eb = m.G1
	if eb == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = m.G1
	if el == 1 {
		k = c
		l = e
		n = d
		o = h
		p = aL
		q = 5
		goto a
	}
	ak = aQ
	goto ad
a6:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bC)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	s = dP
	K = dQ
	goto a7
o:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bN
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = s
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	aQ = 0
	goto j
a8:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aN = dX
	goto a9
ba:
	aO = aM
	goto bb
bc:
	bE = aO
	bF = aM
	goto bd
be:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<3)+uint32(_consts[96]))))
	aj = d2
	goto bh
bf:
	m.StepsLeft = b - 1
	d4 = Fn9861(m, K)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bM = K
		bN = 0
		goto o
	}
	bH = d4
	goto bg
bi:
	bI = 0
	m.StepsLeft = b - 1
	d7 = Fn10917(m, s, aj, bI, bI)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	d8 = m.G1
	if d8 == bJ {
		bM = aj
		bN = bJ
		goto o
	}
	x = d7
	goto bj
bk:
	aP = 2
	if x == 10 {
		G = aP
		goto d
	}
	if x&1 != 0 {
		goto bn
	}
	if x == 0 {
		G = aP
		goto d
	}
	if x&2 != 0 {
		G = aP
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if ea&31 != 10 {
		goto bo
	}
	bK = x
bp:
	bL = bK
	goto bl
bn:
	aQ = x
	goto j
bo:
	bK = 2
	goto bp
bm:
	aQ = G
	goto j
af:
	al = t
	goto ag
ah:
	if al != 0 {
		aR = al
		bQ = d
		goto an
	}
	am = 0
	goto ai
aj:
	m.StepsLeft = b - 1
	eq = Fn8505(m, d, C)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		k = c
		l = am
		n = d
		o = i
		p = j
		q = 6
		goto a
	}
	an = eq
	goto ak
al:
	et = base.B2i32(0 < an)
	if 0 < an {
		V = am
		goto f
	}
	bP = et
	goto am
ao:
	ao = bQ
	goto ap
aq:
	if ao != 0 {
		bT = c
		bU = aR
		bV = ao
		bW = i
		goto aw
	}
	ap = 0
	ew = base.B2i32(c == ap)
	if c == ap {
		aT = c
		aU = ew
		aV = ap
		goto p
	}
	aS = c & 3
	if aS != 0 {
		aT = c
		aU = aS
		aV = 0
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR
	aU = aS
	aV = bR >> 31
p:
	aW = aT
	aq = ap
	L = aV
	aX = aU
	goto ar
as:
	m.StepsLeft = b - 1
	ey = Fn8505(m, C, f)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		k = aW
		l = aq
		n = L
		o = aX
		p = j
		q = 7
		goto a
	}
	ar = ey
	goto at
au:
	eB = base.B2i32(L < ar)
	if L < ar {
		V = aq
		goto f
	}
	bS = eB
	goto av
ax:
	V = 6
	goto f
ay:
	if as != 0 {
		P = H
		Q = as
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = N | base.B2i32(eE&31 != 5)
	if bX != 0 {
		P = H
		Q = bX
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	eF = base.B2i32(bY&31 != 5)
	if bY&31 != 5 {
		P = H
		Q = eF
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = bZ >> 31 & 6
	if bZ&1073741824 != 0 {
		goto bq
	}
	b1 = 2
br:
	O = b1
	aY = b0
	goto az
bq:
	b1 = b0
	goto br
aA:
	m.StepsLeft = b - 1
	eH = Fn9542(m, D, f, C, O)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		k = O
		l = aY
		n = D
		o = N
		p = at
		q = 8
		goto a
	}
	aZ = eH
	goto aB
aD:
	eL = m.G1
	if eL == 2 {
		goto bs
	}
	a1 = D
	y = f
	z = C
bt:
	eT = m.G1
	if eT == 2 {
		goto bu
	}
	au = 0
bv:
	e0 = m.G1
	if e0 != 0 {
		goto bw
	}
	av = base.B2i32(a1 != 2)
bx:
	e1 = m.G1
	if e1 == 0 {
		goto by
	}
	E = av
	aw = y
bz:
	e5 = m.G1
	b2 = 0
	if base.B2i32(e5 == b2)|base.B2i32(au == b2) != 0 {
		goto bA
	}
	a2 = aw
bB:
	e8 = m.G1
	if e8 == 0 {
		goto bC
	}
	ax = a2
bD:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(au == 1) != 0 {
		goto bE
	}
	ay = ax
bF:
	fd = m.G1
	if fd == 0 {
		goto bG
	}
	b4 = E
	a3 = ay
bH:
	fe = m.G1
	if fe == 0 {
		goto bI
	}
	b6 = b4
bJ:
	S = b6
	T = a3
g:
	ff = m.G1
	if ff == 0 {
		goto bK
	}
	az = S
bL:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(au == 2) != 0 {
		goto bM
	}
bN:
	fj = m.G1
	if fj == 0 {
		goto bO
	}
	I = az
e:
	fk = m.G1
	if fk == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fu = m.G1
	if fu == 1 {
		k = P
		l = Q
		n = D
		o = N
		p = at
		q = 9
		goto a
	}
	b8 = b7
	goto aE
bs:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 12
	eP = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	eR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = eQ
	y = eR
	z = eS
	goto bt
k:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = a6
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = z
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	b7 = 0
	goto q
bu:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	au = eZ
	goto bv
bw:
	av = a1
	goto bx
by:
	if av != 0 {
		b4 = av
		a3 = y
		goto bH
	}
	e2 = base.B2i32(y != 2)
	if y != 2 {
		S = e2
		T = y
		goto g
	}
	R = 6
	if z&1 != 0 {
		I = R
		goto e
	}
	if z == 0 {
		S = R
		T = y
		goto g
	}
	if z&2 != 0 {
		S = R
		T = y
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	switch e3&31 - 4 {
	case 0, 6:
		I = R
		goto e
	default:
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[94]))
	E = R
	aw = e4
	goto bz
bA:
	m.StepsLeft = b - 1
	e6 = Fn7513(m, z, aw)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		a4 = E
		a5 = aw
		a6 = 0
		goto k
	}
	a2 = e6
	goto bB
bC:
	if a2 != 0 {
		I = E
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[95]))
	ax = e9
	goto bD
bE:
	m.StepsLeft = b - 1
	fb = Fn7513(m, z, ax)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	fc = m.G1
	if fc == b3 {
		a4 = E
		a5 = ax
		a6 = b3
		goto k
	}
	ay = fb
	goto bF
bG:
	if ay == 0 {
		S = E
		T = ay
		goto g
	}
	I = E
	goto e
bI:
	b5 = 10
	if a3 != 2 {
		I = b5
		goto e
	}
	b6 = b5
	goto bJ
bK:
	fg = *(*int32)(unsafe.Add(a, _consts[7]))
	az = fg
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4959(m, az, 16810060, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		a4 = az
		a5 = T
		a6 = 2
		goto k
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	b7 = I
	goto q
aF:
	if U != 10 {
		V = U
		goto f
	}
	a8 = X + 12
	goto aG
aH:
	fx = m.G1
	if fx == 2 {
		goto bQ
	}
	aA = 1
	a9 = a8
bR:
	fE = m.G1
	fF = m.G1
	if fF == 2 {
		goto bS
	}
	cb = 0
bT:
	if base.B2i32(fE == 0)|base.B2i32(cb == 0) != 0 {
		goto bU
	}
	cd = aA
bV:
	fO = m.G1
	if fO == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fY = m.G1
	if fY == 1 {
		k = a8
		l = U
		n = D
		o = N
		p = at
		q = 10
		goto a
	}
	cg = cf
	goto aI
bQ:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ca)))
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aA = fC
	a9 = fD
	goto bR
bX:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cc
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aA
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = a9
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	cf = 0
	goto r
bS:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cb = fL
	goto bT
bU:
	cc = 0
	m.StepsLeft = b - 1
	fM = Fn10839(m, aA, a9, cc)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bX
	}
	cd = fM
	goto bV
bW:
	cf = cd
	goto r
aJ:
	m.G0 = X + 16
	m.StepsLeft = b
	return V
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, bR, bS, bT, bU, bV, H, bW, bX, bY, bZ, b0, u, w, c, bd int32
	var Q, b1, b2, b3, b4, b5, b6, b7, k, b8, b9, I, ca, cb, x, R int32
	var cc, av, aw, be, bf, bg, S, T, D, cd, E, y, J, ax, z, ce int32
	var bh, ay, cf, az, cg, aA, bi, ch, bj, ci, U, V, aB, aC, W, cj int32
	var bk, ck, cl, cm, cn, co, aD, cp, cq, cr, X, aE, Y, cs, ct, cu int32
	var cv, cw, cx, cy, aF, cz, bl, cA, cB, Z, cC, bm, cD, cE, bn, bo int32
	var cF, cG, cH, cI, cJ, cK, aG, cL, cM, cN, bp, cO, aH, cP, aI, aJ int32
	var d, A, B, cQ, cR, bq, cS, f, cT, aa, cU, F, cV, K, cW, br int32
	var aK, cX, ab, bs, cY, bt, aL, bu, cZ, bv, c0, ac, aM, ad, aN, ae int32
	var c1, c2, c3, c4, c5, c6, aO, c7, c8, c9, af, aP, ag, da, db, dc int32
	var dd, de, df, dg, aQ, dh, bw, di, dj, ah, dk, bx, dl, dm, by, bz int32
	var dn, do, dp, dq, dr, ds, aR, dt, du, dv, bA, dw, aS, dx, aT, aU int32
	var ai, aj, aV, dy, dz, dA, aW, dB, C, bB, l, G, L, dC, ak, dD int32
	var dE, dF, dG, bC, v, dH, al, dI, dJ, dK, dL, bD, n, dM, aX, N int32
	var aY, aZ, a0, dN, bE, am, an, a1, dO, dP, dQ, bF, e, g, h, i int32
	var j, dR, bG, a2, a3, a4, a5, dS, dT, ao, dU, dV, dW, O, ap, aq int32
	var ar, as, dX, bH, dY, dZ, d0, d1, d2, a6, d3, d4, d5, at, a7, a8 int32
	var d6, d7, d8, d9, ea, eb, ec, a9, ed, bI, ee, ef, ba, eg, bJ, eh int32
	var ei, bK, bL, ej, ek, el, em, en, eo, bb, ep, eq, er, es, et, bM int32
	var bN, bO, bP, bQ, eu, ev, bc, ew, ex, ey, o, p, q, r, s, t int32
	var ez, eA, eB, eC, eD, eE, P, eF, eG, eH int32
	au = 0
	bR = m.G1
	if bR == 2 {
		goto i
	}
	u = l0
	w = l1
	c = l2
	bd = au
	Q = au
j:
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	k = au
l:
	b8 = m.G1
	if b8 == 0 {
		goto m
	}
	I = bd
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	x = I
	R = Q
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	S = u
	T = w
	D = R
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	U = S
	V = T
	aB = c
	aC = x
	W = D
t:
	cj = m.G1
	bk = 0
	if base.B2i32(cj == bk)|base.B2i32(k == bk) != 0 {
		goto u
	}
	aH = U
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	aI = aH
	aJ = V
	d = aB
	A = aC
	B = W
x:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	f = aJ
z:
	cT = m.G1
	if cT != 0 {
		goto A
	}
	aa = base.B2i32(f < 0)
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	ac = aa
	aM = f
	ad = d
	aN = A
	ae = B
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	aS = ac
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	aT = aS
	aU = aM
	ai = ad
	aj = aN
	aV = ae
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	aW = aT
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	C = aW
	bB = aU
	l = ai
	G = aj
	L = aV
L:
	dC = m.G1
	if dC != 0 {
		goto M
	}
	ak = base.B2i32(G&1 == 0)
N:
	dD = m.G1
	if ak|dD != 0 {
		goto O
	}
	v = G >> 1
P:
	dH = m.G1
	if dH != 0 {
		goto Q
	}
	al = base.B2i32(C&1 == 0)
R:
	dI = m.G1
	if al|dI != 0 {
		goto S
	}
	n = C >> 1
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	am = C
	an = v
	a1 = L
V:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(k == 6) != 0 {
		goto W
	}
	bF = am
X:
	e = bF
	g = n
	h = l
	i = an
	j = a1
a:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	bG = e
	a2 = g
	a3 = h
	a4 = i
	a5 = j
Z:
	dS = m.G1
	if dS == 0 {
		goto aa
	}
	ao = bG
ab:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(k == 7) != 0 {
		goto ac
	}
ad:
	dW = m.G1
	if dW == 0 {
		goto ae
	}
	O = ao
	ap = a2
	aq = a3
	ar = a4
	as = a5
c:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(k == 8) != 0 {
		goto af
	}
ag:
	et = m.G1
	if et == 0 {
		goto ah
	}
	bM = O
	bN = ap
	bO = aq
	bP = ar
	bQ = as
ai:
	eu = m.G1
	if eu == 0 {
		goto aj
	}
	bc = bM
ak:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(k == 9) != 0 {
		goto al
	}
am:
	ey = m.G1
	if ey == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	bX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	u = bW
	w = b0
	c = bX
	bd = bY
	Q = bZ
	goto j
b:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = t
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = s
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	m.StepsLeft = b
	return 0
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	k = b7
	goto l
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = base.B2i32(b9 == 0)
	goto n
o:
	if I != 0 {
		bG = u
		a2 = w
		a3 = c
		a4 = I
		a5 = Q
		goto Z
	}
	if u <= 0 {
		O = u
		ap = w
		aq = c
		ar = I
		as = Q
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	x = cb
	R = base.B2i32(u == 1)
	goto p
q:
	if R == 0 {
		goto ao
	}
	bf = w
	bg = R
ap:
	S = base.B2i32(x&1 == 0)
	T = bf
	D = bg
	goto r
ao:
	av = base.B2i32(u != 2)
	if u != 2 {
		O = u
		ap = w
		aq = c
		ar = x
		as = av
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	be = base.B2i32(aw != 2)
	if aw != 2 {
		C = aw
		bB = be
		l = c
		G = x
		L = av
		goto L
	}
	bf = be
	bg = av
	goto ap
s:
	if S != 0 {
		aI = S
		aJ = T
		d = c
		A = x
		B = D
		goto x
	}
	E = 2
	if c == E {
		e = E
		g = T
		h = c
		i = x
		j = D
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	J = x >> 1
	if y <= J {
		e = E
		g = y
		h = c
		i = J
		j = D
		goto a
	}
	if J < 0 {
		goto aq
	}
	z = J
ar:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ce&32 == 0 {
		goto as
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+44)))
	az = *(*int32)(unsafe.Add(a, uint32(cf+z<<2)))
	if az == -1 {
		e = E
		g = y
		h = c
		i = z
		j = az
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aA = az
	bi = cg
at:
	ch = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bj = z << 2
	ci = *(*int32)(unsafe.Add(a, uint32(bj+bi)))
	U = ci - aA
	V = ch
	aB = bj
	aC = z
	W = aA
	goto t
aq:
	ax = y + J
	if ax <= 0 {
		e = E
		g = y
		h = c
		i = ax
		j = D
		goto a
	}
	z = ax
	goto ar
as:
	bh = c + 36
	ay = *(*int32)(unsafe.Add(a, uint32(bh+z<<2)))
	if ay == -1 {
		e = E
		g = y
		h = c
		i = z
		j = ay
		goto a
	}
	aA = ay
	bi = bh + y<<2
	goto at
u:
	ck = m.G1
	if ck == 2 {
		goto au
	}
	X = V
	aE = W
	Y = U
av:
	cs = m.G1
	if cs == 2 {
		goto aw
	}
	aF = 0
ax:
	cz = m.G1
	bl = 0
	if base.B2i32(cz == bl)|base.B2i32(aF == bl) != 0 {
		goto ay
	}
	Z = Y
az:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(aF == 1) != 0 {
		goto aA
	}
aB:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		o = U
		p = V
		q = aB
		r = aC
		s = W
		t = 0
		goto b
	}
	aH = bp
	goto v
au:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	X = cp
	aE = cq
	Y = cr
	goto av
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bo
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = X
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bn
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	bp = 0
	goto d
aw:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aF = cy
	goto ax
ay:
	m.StepsLeft = b - 1
	cA = Fn9505(m, X, aE, Y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		bn = Y
		bo = 0
		goto e
	}
	Z = cA
	goto az
aA:
	m.StepsLeft = b - 1
	Fn9485(m, Z, X)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cD = m.G1
	if cD == bm {
		bn = Z
		bo = bm
		goto e
	}
	goto aB
aC:
	bp = Z
	goto d
w:
	m.StepsLeft = b
	return aH
y:
	m.StepsLeft = b - 1
	cR = Fn8758(m, d, A)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cS = m.G1
	if cS == bq {
		o = aI
		p = aJ
		q = d
		r = A
		s = B
		t = bq
		goto b
	}
	f = cR
	goto z
A:
	aa = aI
	goto B
C:
	if aa != 0 {
		aT = aa
		aU = f
		ai = d
		aj = A
		aV = B
		goto H
	}
	F = 2
	if d == F {
		e = F
		g = f
		h = d
		i = A
		j = B
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cV == 0 {
		bM = F
		bN = f
		bO = d
		bP = A
		bQ = B
		goto ai
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if K <= f {
		e = F
		g = f
		h = d
		i = K
		j = B
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cW&32 == 0 {
		goto aD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ab = *(*int32)(unsafe.Add(a, uint32(cX+f<<2)))
	bs = base.B2i32(ab == -1)
	if ab == -1 {
		e = F
		g = f
		h = d
		i = bs
		j = ab
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bt = bs
	aL = ab
	bu = cY
aE:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bv = f << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(bv+bu)))
	ac = c0 - aL
	aM = bv
	ad = cZ
	aN = bt
	ae = aL
	goto D
aD:
	br = d + 36
	aK = *(*int32)(unsafe.Add(a, uint32(br+f<<2)))
	if aK == -1 {
		e = F
		g = f
		h = d
		i = K
		j = aK
		goto a
	}
	bt = K
	aL = aK
	bu = br + K<<2
	goto aE
E:
	c2 = m.G1
	if c2 == 2 {
		goto aF
	}
	af = ad
	aP = ae
	ag = ac
aG:
	da = m.G1
	if da == 2 {
		goto aH
	}
	aQ = 0
aI:
	dh = m.G1
	bw = 0
	if base.B2i32(dh == bw)|base.B2i32(aQ == bw) != 0 {
		goto aJ
	}
	ah = ag
aK:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(aQ == 1) != 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dw = m.G1
	if dw == 1 {
		o = ac
		p = aM
		q = ad
		r = aN
		s = ae
		t = 2
		goto b
	}
	aS = bA
	goto F
aF:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	af = c7
	aP = c8
	ag = c9
	goto aG
g:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bz
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = af
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = by
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bA = 0
	goto f
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aQ = dg
	goto aI
aJ:
	m.StepsLeft = b - 1
	di = Fn9505(m, af, aP, ag)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		by = ag
		bz = 0
		goto g
	}
	ah = di
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn9485(m, ah, af)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dl = m.G1
	if dl == bx {
		by = ah
		bz = bx
		goto g
	}
	goto aM
aN:
	bA = ah
	goto f
G:
	m.StepsLeft = b
	return aS
I:
	m.StepsLeft = b - 1
	dz = Fn8759(m, ai, aj, 2)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = aT
		p = aU
		q = ai
		r = aj
		s = aV
		t = 3
		goto b
	}
	aW = dz
	goto J
K:
	m.StepsLeft = b
	return aW
M:
	ak = bB
	goto N
O:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto aO
	}
	bC = G
aP:
	v = bC
	goto P
aO:
	m.StepsLeft = b - 1
	dF = Fn7322(m, G)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		o = C
		p = ak
		q = l
		r = G
		s = L
		t = 4
		goto b
	}
	bC = dF
	goto aP
Q:
	al = ak
	goto R
S:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 5) != 0 {
		goto aQ
	}
	bD = al
aR:
	n = bD
	goto T
aQ:
	m.StepsLeft = b - 1
	dK = Fn7322(m, C)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = C
		p = al
		q = l
		r = v
		s = L
		t = 5
		goto b
	}
	bD = dK
	goto aR
U:
	aX = 2
	if n < 0 {
		e = aX
		g = n
		h = l
		i = v
		j = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if v < 0 {
		goto aS
	}
	if N < v {
		e = aX
		g = n
		h = l
		i = v
		j = N
		goto a
	}
	aZ = v
aT:
	a0 = N - aZ
	dN = base.B2i32(n < a0)
	if n < a0 {
		goto aU
	}
	bE = a0
aV:
	am = bE
	an = aZ
	a1 = dN
	goto V
aS:
	aY = v + N
	if 0 <= aY {
		aZ = aY
		goto aT
	}
	e = aX
	g = n
	h = l
	i = aY
	j = N
	goto a
aU:
	bE = n
	goto aV
W:
	m.StepsLeft = b - 1
	dP = Fn8760(m, l, an, am, 2)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = am
		p = n
		q = l
		r = an
		s = a1
		t = 6
		goto b
	}
	bF = dP
	goto X
Y:
	m.StepsLeft = b
	return e
aa:
	dT = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		o = ao
		p = a2
		q = a3
		r = a4
		s = a5
		t = 7
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bH = 2
	dY = m.G1
	if dY == bH {
		goto aW
	}
	at = O
	a7 = 1
	a8 = bH
aX:
	d6 = m.G1
	if d6 == 2 {
		goto aY
	}
	a9 = 0
aZ:
	ed = m.G1
	bI = 0
	if base.B2i32(ed == bI)|base.B2i32(a9 == bI) != 0 {
		goto a0
	}
	ba = at
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(a9 == 1) != 0 {
		goto a2
	}
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
a5:
	es = m.G1
	if es == 1 {
		o = O
		p = ap
		q = aq
		r = ar
		s = as
		t = 8
		goto b
	}
	goto ag
aW:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	at = d3
	a7 = d4
	a8 = d5
	goto aX
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bL
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bK
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto a5
aY:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	a9 = ec
	goto aZ
a0:
	m.StepsLeft = b - 1
	ee = Fn10703(m, at, a7, a8)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bK = at
		bL = 0
		goto h
	}
	ba = ee
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5130(m, ba)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eh = m.G1
	if eh == bJ {
		bK = ba
		bL = bJ
		goto h
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ev = *(*int32)(unsafe.Add(a, _consts[7]))
	bc = ev
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4959(m, bc, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		o = bc
		p = bN
		q = bO
		r = bP
		s = bQ
		t = 9
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, C, D, E, F, e, G, H, I, J, K, h, l, c, r int32
	var s, L, N, O, P, Q, R, S, t, T, n, o, U, u, d, v int32
	var i, V, W, j, X, w, Y, Z, f, aa, x, y, p, q, ab, z int32
	var A, ac, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	k = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	h = l0
	l = l1
	c = l2
	r = k
	s = k
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	t = k
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	n = r
	o = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	u = o
i:
	d = l
	v = n
	i = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto k
	}
	j = v
l:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(t == w) != 0 {
		goto m
	}
	f = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	z = i
p:
	A = z
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = G
	l = K
	c = H
	r = I
	s = J
	goto c
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = S
	goto e
f:
	n = base.B2i32(uint32(c) <= uint32(l))
	o = 0
	goto g
h:
	if n != 0 {
		A = o
		goto q
	}
	u = 0
	goto i
k:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	j = W
	goto l
m:
	m.StepsLeft = b - 1
	Y = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, d, c, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	f = Y
	goto n
o:
	x = i + 1
	if uint32(c) < uint32(d+f) {
		goto t
	}
	y = f
u:
	if 0 < f {
		p = y
		goto a
	}
	if -2 < f {
		p = 1
		goto a
	}
	p = c - d
a:
	q = p + d
	ab = base.B2i32(uint32(q) < uint32(c))
	if uint32(q) < uint32(c) {
		d = q
		v = ab
		i = x
		goto j
	}
	z = x
	goto p
t:
	y = c - d
	goto u
r:
	m.StepsLeft = b
	return A
}
func Fn8872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, l, v, aR, n, W, j, X, Y, w, Z, aa, ab, x, ac int32
	var ad, ae, y, aS, af, g, e, ag, d, ah, f, z, ai, A, aj, ak int32
	var B, C, D, al, am, an, aT, ao, ap, aq, aU, E, ar, F, as, G int32
	var aV, at, H, aW, au, av, aw, ax, s, aX, t, c, o, p, aY, ay int32
	var aZ, a0, k, I, q, J, K, L, az, N, a1, u, O, r, a2, P int32
	var h, a3, aA, a4, Q, aB, aC, aD, a5, aE, a6, aF, a7, aG, a8, a9 int32
	var aH, aI, aJ, R, S, ba, aK, aL, aM, T, aN, aO, bb, U int32
	var aP, aQ, bc, bd int64
	_ = a1
	i = l1
	V = 0
	l = i >> 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 4
	j = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	X = j - 1
	aP = base.I64_extend_i32_s(l) * -7046029254386353131
	Y = base.I32_wrap_i64(int64(uint64(aP)>>32) ^ aP)
	w = X & Y
	Z = n + w<<(uint(W)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa < 0 {
		ae = w
		goto c
	}
	if aa == l {
		t = Z
		goto d
	}
	ab = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = (ab + 1) & X
	ac = n + x<<4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad < 0 {
		ae = x
		goto c
	}
	if ad != l {
		ab = x
		goto i
	}
	t = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = t
	c = t
j:
	o = i & 65535
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == -1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if I < q {
		goto l
	}
	r = I
m:
	if r < q {
		goto n
	}
o:
	if q == p {
		goto p
	}
	aK = q
	aL = k
q:
	aM = 1
	T = aL + r<<(uint(aM)%32)
	aN = (aK - r) << (uint(aM) % 32)
	if aN != 0 {
		goto r
	}
s:
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(i)
	aO = c + 4
	bb = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bb + 1
a:
	U = 0
e:
	m.StepsLeft = b
	return U
g:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if aR == l {
		c = v
		goto j
	}
	goto h
c:
	y = l0 + 8
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < uint32(aS<<1+2) {
		goto t
	}
	av = ae
	aw = n
u:
	ax = 4
	s = aw + av<<(uint(ax)%32)
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+ax))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	t = s
	goto d
t:
	af = -5
	g = j << 1
	if 268435455 < uint32(g) {
		U = af
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn12590(m, j<<5)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		U = af
		goto e
	}
	if g == 0 {
		goto f
	}
	ag = g & 6
	if 8 <= uint32(g) {
		goto v
	}
	ai = V
w:
	A = e + ai<<4
	aj = ag
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	ak = aj - 1
	if ak != 0 {
		A = A + 16
		aj = ak
		goto x
	}
f:
	if j == 0 {
		goto y
	}
	B = g - 1
	C = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = n + C<<4
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 <= al {
		goto A
	}
B:
	ar = C + 1
	if ar != j {
		C = ar
		goto z
	}
	F = B
C:
	m.StepsLeft = b - 1
	Fn12593(m, n)
	a = m.M
	b = m.StepsLeft
	as = 4
	*(*int32)(unsafe.Add(a, uint32(l0+as))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	G = F & Y
	aV = *(*int32)(unsafe.Add(a, uint32(e+G<<(uint(as)%32))))
	if 0 <= aV {
		goto D
	}
	au = G
E:
	av = au
	aw = e
	goto u
v:
	d = e
	ah = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d+112))) = f
	*(*int32)(unsafe.Add(a, uint32(d+96))) = f
	*(*int32)(unsafe.Add(a, uint32(d+80))) = f
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(d+48))) = f
	*(*int32)(unsafe.Add(a, uint32(d+32))) = f
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	z = ah + 8
	if g&268435448 != z {
		d = d + 128
		ah = z
		goto F
	}
	if ag == 0 {
		goto f
	}
	ai = z
	goto w
y:
	F = -1
	goto C
A:
	aQ = base.I64_extend_i32_u(al) * -7046029254386353131
	am = B & base.I32_wrap_i64(int64(uint64(aQ)>>32)^aQ)
	an = e + am<<4
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 0 <= aT {
		goto G
	}
	E = an
H:
	bc = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = bd
	goto B
G:
	ao = am
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = (ao + 1) & B
	aq = e + ap<<4
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 <= aU {
		ao = ap
		goto I
	}
	E = aq
	goto H
D:
	at = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = (at + 1) & F
	aW = *(*int32)(unsafe.Add(a, uint32(e+H<<4)))
	if 0 <= aW {
		at = H
		goto J
	}
	au = H
	goto E
k:
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = aY + int32(uint32(o)>>3)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	a0 = int32(int64(aZ) | int64(int32(1)<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(a0)
	goto a
l:
	J = I
	K = q
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = base.I32_div_s(J+K, int32(2))
	az = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k+L<<(uint(az)%32)))))
	a1 = base.B2i32(uint32(N) < uint32(o))
	if uint32(N) < uint32(o) {
		goto L
	}
	u = J
M:
	if uint32(N) < uint32(o) {
		goto N
	}
	O = L
O:
	if u < O {
		J = u
		K = O
		goto K
	}
	r = u
	goto m
L:
	u = L + az
	goto M
N:
	O = K
	goto O
n:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(k+r<<1))))
	if a2 == i&65535 {
		goto a
	}
	goto o
p:
	if p == 512 {
		goto P
	}
	aH = 512
	aI = p << 1
	if aH <= aI {
		goto Q
	}
	aJ = aI
R:
	if p != 0 {
		goto S
	}
	R = 4
T:
	m.StepsLeft = b - 1
	S = Fn12595(m, k, R<<1)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	*(*int32)(unsafe.Add(a, uint32(c+12))) = S
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aK = ba
	aL = S
	goto q
P:
	P = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(8192)))
	m.StepsLeft = b - 1
	h = Fn12590(m, P)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if a3&3 == 0 {
		goto b
	}
	if P == 0 {
		goto b
	}
	base.MemoryFill(m, h, int32(0), P)
b:
	if h == 0 {
		goto V
	}
	aA = c + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 0 < a4 {
		goto W
	}
X:
	aG = h + int32(uint32(o)>>3)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	a9 = int32(int64(a8) | int64(int32(1)<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(a9)
	m.StepsLeft = b - 1
	Fn12593(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	goto a
V:
	m.StepsLeft = b
	return -5
W:
	Q = k
	aB = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aD = h + int32(uint32(aC)>>3)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = 1
	a6 = int32(int64(a5) | int64(aE<<(uint(aC&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(a6)
	aF = aB + aE
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aF < a7 {
		Q = Q + 2
		aB = aF
		goto Y
	}
	goto X
Q:
	aJ = aH
	goto R
S:
	R = aJ
	goto T
U:
	m.StepsLeft = b
	return -5
r:
	base.MemoryCopy(m, T+2, T, aN)
	goto s
}
func Fn9154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bD, bE, bF, bG, bH, x, bI, bJ, bK, bL, bM, c, n, aP, G int32
	var d, bN, bO, bP, bQ, bR, bS, bT, e, bU, q, bV, H, I, o, bW int32
	var aQ, af, bX, aR, bY, bZ, b0, J, b1, b2, aS, b3, ag, b4, b5, r int32
	var aT, b6, b7, b8, ah, b9, l, ca, cb, cc, K, cd, ai, ce, cf, cg int32
	var ch, ci, L, cj, ck, cl, cm, aj, N, aU, aV, cn, co, cp, cq, cr int32
	var cs, ct, aW, cu, cv, ak, aX, al, am, cw, aY, aZ, cx, cy, a0, cz int32
	var cA, cB, cC, cD, cE, cF, O, cG, cH, cI, a1, cJ, y, cK, a2, cL int32
	var an, cM, cN, cO, cP, cQ, P, cR, cS, cT, cU, ao, Q, a3, a4, cV int32
	var cW, cX, cY, cZ, c0, c1, a5, c2, c3, ap, a6, aq, ar, c4, a7, a8 int32
	var c5, c6, a9, c7, c8, c9, da, db, dc, dd, R, de, df, dg, ba, dh int32
	var S, di, bb, bc, as, dj, T, z, U, dk, bd, dl, dm, dn, do, be int32
	var V, dp, bf, bg, W, at, A, dq, X, au, av, dr, ds, dt, bh, du int32
	var bi, bj, dv, p, aw, dw, bk, dx, bl, bm, dy, dz, ax, ay, dA, dB int32
	var bn, bo, Y, Z, dC, bp, B, s, dD, bq, br, az, C, D, dE, aa int32
	var aA, aB, dF, dG, dH, bs, dI, bt, dJ, bu, ab, dK, dL, bv, bw, bx int32
	var dM, t, u, v, w, dN, dO, dP, aC, aD, aE, aF, dQ, dR, ac, dS int32
	var dT, dU, by, aG, aH, aI, aJ, dV, dW, ad, dX, dY, dZ, ae, aK, aL int32
	var aM, aN, d0, d1, d2, aO, bz, bA, bB, bC, d3, d4, d5, f, g, h int32
	var i, j, k, d6, d7, d8, d9, ea, eb, E, ec, ed, ee int32
	F = 0
	bD = m.G1
	if bD == 2 {
		goto f
	}
	c = l0
	n = l1
	aP = F
	G = F
	d = F
g:
	bN = m.G1
	if bN == 2 {
		goto h
	}
	e = F
i:
	bU = m.G1
	if bU != 0 {
		goto j
	}
	q = base.B2i32(c == 0)
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	I = q
	o = G
m:
	bW = m.G1
	if I != 0 {
		goto n
	}
	aQ = 1
o:
	af = 0
	bX = m.G1
	if base.B2i32(bX == af)|base.B2i32(e == af) != 0 {
		goto p
	}
	aR = af
q:
	if aR != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	J = I
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	ag = J
w:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto x
	}
	r = base.B2i32(ag == 0)
y:
	if r != 0 {
		goto z
	}
	aT = 1
A:
	if aT != 0 {
		goto B
	}
	l = n
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	K = r
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	y = K
G:
	cK = m.G1
	if y != 0 {
		goto H
	}
	a2 = 1
I:
	if a2 != 0 {
		goto J
	}
	as = y
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
	z = as
	U = o
M:
	dk = m.G1
	if z != 0 {
		goto N
	}
	bd = 1
O:
	if bd != 0 {
		goto P
	}
	V = U
Q:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	W = z
	at = V
	A = d
S:
	dq = m.G1
	if dq == 0 {
		goto T
	}
	av = at
U:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dt = m.G1
	if dt == 0 {
		goto X
	}
	bh = av
Y:
	du = m.G1
	if du == 0 {
		goto Z
	}
	ax = W
	ay = bh
aa:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	bn = l
	bo = ax
	Y = ay
	Z = A
ad:
	dC = m.G1
	if dC == 0 {
		goto ae
	}
	B = bn
	s = bo
af:
	dD = m.G1
	if dD == 0 {
		goto ag
	}
	az = B
	C = Y
	D = Z
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	aB = az
aj:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	dH = m.G1
	if dH == 0 {
		goto am
	}
	bs = aB
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	ab = bs
ap:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	bv = ab
	bw = C
	bx = D
as:
	dM = m.G1
	if dM == 0 {
		goto at
	}
	t = bv
	u = s
	v = bw
	w = bx
b:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 10) != 0 {
		goto au
	}
av:
	dP = m.G1
	if dP == 0 {
		goto aw
	}
	aC = t
	aD = u
	aE = v
	aF = w
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	ac = c
az:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	by = ac
	aG = aC
	aH = aD
	aI = aE
	aJ = aF
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	ad = by
aF:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 12) != 0 {
		goto aG
	}
aH:
	dZ = m.G1
	if dZ == 0 {
		goto aI
	}
	ae = ad
	aK = aG
	aL = aH
	aM = aI
	aN = aJ
aJ:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 13) != 0 {
		goto aK
	}
aL:
	d2 = m.G1
	if d2 == 0 {
		goto aM
	}
	aO = ae
	bz = aK
	bA = aL
	bB = aM
	bC = aN
aN:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bI
	n = bM
	aP = bJ
	G = bK
	d = bL
	goto g
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = k
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
h:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto i
j:
	q = aP
	goto k
l:
	if q != 0 {
		t = n
		u = q
		v = G
		w = d
		goto b
	}
	if c&3 != 0 {
		t = n
		u = q
		v = G
		w = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&2048 != 0 {
		t = n
		u = q
		v = H
		w = d
		goto b
	}
	I = base.B2i32(H&16415 != 16389)
	o = H
	goto m
n:
	aQ = bW
	goto o
p:
	aR = aQ
	goto q
r:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = c
		g = n
		h = I
		i = o
		j = d
		k = 0
		goto a
	}
	goto s
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[97]))
	J = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn7513(m, n, J)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b3 = m.G1
	if b3 == aS {
		f = c
		g = n
		h = J
		i = o
		j = d
		k = aS
		goto a
	}
	ag = b2
	goto w
x:
	r = ag
	goto y
z:
	aT = b4
	goto A
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 2) != 0 {
		goto aR
	}
	ah = n
aS:
	b9 = m.G1
	if b9 == 0 {
		bn = ah
		bo = r
		Y = o
		Z = d
		goto ad
	}
	l = ah
	goto C
aR:
	m.StepsLeft = b - 1
	b7 = Fn9124(m, c, n)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		f = c
		g = n
		h = r
		i = o
		j = d
		k = 2
		goto a
	}
	ah = b7
	goto aS
D:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554432 <= uint32(cb) {
		aC = l
		aD = r
		aE = o
		aF = d
		goto ax
	}
	cc = *(*int32)(unsafe.Add(a, _consts[98]))
	K = cc
	goto E
F:
	ai = 0
	ce = m.G1
	if ce == 2 {
		goto aT
	}
	aj = l
	N = K
	aU = ai
	aV = ai
aU:
	cn = m.G1
	if cn == 2 {
		goto aV
	}
	aW = ai
aW:
	cu = m.G1
	if cu == 0 {
		goto aX
	}
	al = aU
	am = aV
aY:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aW == aY) != 0 {
		goto aZ
	}
	a0 = N
a0:
	cz = m.G1
	if cz == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = l
		h = K
		i = o
		j = d
		k = 3
		goto a
	}
	y = a1
	goto G
aT:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aj = cj
	N = ck
	aU = cm
	aV = cl
	goto aU
a2:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a1 = 0
	goto d
aV:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aW = ct
	goto aW
aX:
	cv = m.G0
	ak = cv - 16
	m.G0 = ak
	aX = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aX
	al = aX
	am = ak
	goto aY
aZ:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn10750(m, al, aj, N, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto a2
	}
	a0 = cx
	goto a0
a1:
	m.G0 = am + 16
	a1 = a0
	goto d
H:
	a2 = cK
	goto I
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 4) != 0 {
		goto a3
	}
	S = y
a4:
	di = m.G1
	if di == 0 {
		goto a5
	}
	bc = S
a6:
	as = bc
	goto K
a3:
	an = 0
	cM = m.G1
	if cM == 2 {
		goto a7
	}
	ao = l
	Q = 3169
	a3 = an
	a4 = an
a8:
	cV = m.G1
	if cV == 2 {
		goto a9
	}
	a5 = an
ba:
	c2 = m.G1
	if c2 == 0 {
		goto bb
	}
	aq = a3
	ar = a4
bc:
	c4 = m.G1
	a7 = 0
	if base.B2i32(c4 == a7)|base.B2i32(a5 == a7) != 0 {
		goto bd
	}
	a9 = Q
be:
	c7 = m.G1
	if c7 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		f = c
		g = l
		h = y
		i = o
		j = d
		k = 4
		goto a
	}
	S = ba
	goto a4
a7:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ao = cR
	Q = cS
	a3 = cU
	a4 = cT
	goto a8
bg:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a8
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	ba = 0
	goto e
a9:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a5 = c1
	goto ba
bb:
	c3 = m.G0
	ap = c3 - 16
	m.G0 = ap
	a6 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a6
	aq = a6
	ar = ap
	goto bc
bd:
	a8 = 0
	m.StepsLeft = b - 1
	c5 = Fn10750(m, aq, ao, Q, a8)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto bg
	}
	a9 = c5
	goto be
bf:
	m.G0 = ar + 16
	ba = a9
	goto e
a5:
	bb = base.B2i32(S == 0)
	if S == 0 {
		by = c
		aG = l
		aH = bb
		aI = o
		aJ = d
		goto aD
	}
	bc = bb
	goto a6
L:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		t = l
		u = as
		v = T
		w = d
		goto b
	}
	z = base.B2i32(T&16415 != 16389)
	U = T
	goto M
N:
	bd = dk
	goto O
P:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto bh
	}
bi:
	dn = m.G1
	if dn != 0 {
		goto bj
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	be = do
bk:
	V = be
	goto Q
bh:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = c
		g = l
		h = z
		i = U
		j = d
		k = 5
		goto a
	}
	goto bi
bj:
	be = U
	goto bk
R:
	if V&31 != 12 {
		ae = c
		aK = l
		aL = z
		aM = V
		aN = d
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	W = bg
	at = bg
	A = bf
	goto S
T:
	X = at
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19472476 {
		bh = X
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if au != 0 {
		X = au
		goto bl
	}
	av = au
	goto U
V:
	m.StepsLeft = b - 1
	Fn4999(m, W, 19472476)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = c
		g = l
		h = W
		i = av
		j = A
		k = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bi = c + 20
	bj = A & 1
	if bj == 0 {
		goto bm
	}
	p = bi
bn:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(aw) < 5 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bk = int32(int64(dw) + int64(int32(8)<<(uint(aw)%32)))
	if bk == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw<<3)+uint32(_consts[91])))
	bl = dx << 2
	if bl == 0 {
		goto c
	}
	base.MemoryFill(m, bk, int32(0), bl)
c:
	bm = p + 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dz = dy + 1
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dz)
	ax = bj
	ay = p
	goto aa
bm:
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = dv
	goto bn
ab:
	m.StepsLeft = b - 1
	Fn9171(m, c, l)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = c
		g = l
		h = ax
		i = ay
		j = A
		k = 7
		goto a
	}
	goto ac
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bp
	s = base.B2i32(33554431 < uint32(bp))
	goto af
ag:
	if s != 0 {
		bv = B
		bw = Y
		bx = Z
		goto as
	}
	if B&31 != 12 {
		aO = c
		bz = B
		bA = s
		bB = Y
		bC = Z
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = bq & -2
	az = br
	C = bq
	D = br
	goto ah
ai:
	aa = az
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 19472476 {
		bs = aa
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aA != 0 {
		aa = aA
		goto bo
	}
	aB = aA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4999(m, D, 19472476)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		f = c
		g = aB
		h = s
		i = C
		j = D
		k = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bt = c + 20
	if C&1 != 0 {
		goto bp
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dJ
bq:
	ab = bu
	goto ap
bp:
	bu = bt
	goto bq
aq:
	m.StepsLeft = b - 1
	Fn9358(m, ab)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		f = c
		g = ab
		h = s
		i = C
		j = D
		k = 9
		goto a
	}
	goto ar
at:
	m.StepsLeft = b
	return c
au:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = c
		g = t
		h = u
		i = v
		j = w
		k = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dR = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = dR
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4959(m, ac, 16842275, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = ac
		g = aC
		h = aD
		i = aE
		j = aF
		k = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = dW
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4959(m, ad, 16881961, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = ad
		g = aG
		h = aH
		i = aI
		j = aJ
		k = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn5000(m, ae, 16796398)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		f = ae
		g = aK
		h = aL
		i = aM
		j = aN
		k = 13
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn5000(m, aO, 16796398)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = aO
		g = bz
		h = bA
		i = bB
		j = bC
		k = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, db, dc, dd, de, df, j, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, C, k, o, ad, bL, bM, I, bN, J, K, dq, dr, ds, dt, du int32
	var dv, dw, p, dx, dy, bO, bP, c, aU, g, dz, dA, bQ, dB, L, dC int32
	var aV, dD, dE, bR, ae, dF, aW, bS, dG, dH, aX, bT, dI, dJ, aY, bU int32
	var dK, dL, bV, af, dM, aZ, a0, bW, dN, a1, a2, dO, bX, bY, dP, dQ int32
	var dR, dS, dT, dU, dV, q, dW, dX, dY, dZ, d0, d1, d2, bZ, d3, b0 int32
	var d4, d5, d6, b1, d7, d8, b2, b3, d9, ea, eb, ec, ed, ee, b4, ef int32
	var eg, eh, ei, ej, b5, ek, N, el, b6, b7, a3, b8, em, e, ag, en int32
	var a4, eo, ep, eq, er, es, a5, et, eu, ev, ah, b9, a6, ew, ex, ey int32
	var ez, eA, eB, eC, ai, eD, eE, ca, O, eF, cb, eG, eH, P, eI, aj int32
	var eJ, ak, eK, eL, eM, al, eN, cc, eO, eP, am, eQ, eR, eS, a7, eT int32
	var eU, eV, a8, a9, ba, eW, eX, eY, eZ, e0, e1, bb, e2, e3, e4, cd int32
	var e5, e6, ce, an, e7, e8, f, cf, d, e9, cg, Q, ch, ci, R, fa int32
	var cj, S, ck, cl, T, fb, bc, U, cm, cn, V, fc, co, cp, h, i int32
	var r, fd, ao, bd, fe, cq, cr, cs, ct, be, bf, ap, F, G, aq, cu int32
	var ff, cv, cw, bg, bh, fg, fh, H, ar, as, cx, fi, cy, fj, cz, cA int32
	var D, W, fk, at, fl, X, bi, bj, cB, fm, fn, cC, bk, cD, cE, fo int32
	var au, fp, av, aw, ax, bl, cF, l, Y, ay, fq, Z, fr, cG, cH, cI int32
	var cJ, az, bm, aA, bn, fs, ft, fu, fv, fw, fx, bo, fy, fz, fA, aB int32
	var bp, aC, fB, fC, fD, fE, fF, fG, fH, bq, fI, cK, fJ, fK, aD, fL int32
	var cL, fM, fN, cM, cN, fO, fP, fQ, fR, fS, fT, br, fU, fV, fW, cO int32
	var fX, cP, cQ, cR, bs, aE, aF, fY, fZ, aG, aH, f0, f1, f2, cS, bt int32
	var aI, aa, aJ, aK, aL, aM, f3, f4, ab, f5, aN, f6, f7, f8, f9, ga int32
	var aO, gb, gc, gd, ge, E, cT, cU, cV, gf, gg, gh, gi, gj, gk, gl int32
	var cW, gm, gn, bu, cX, ac, gp, gq, bv, aP, bw, bx, gr, cY, gs, gt int32
	var aQ, gu, cZ, gv, gw, by, gx, gy, gz, gA, gB, gC, aR, gD, gE, gF int32
	var c0, gG, bz, gH, aS, gI, gJ, gK, c1, bA, bB, bC, bD, bE, bF, bG int32
	var gL, gM, aT, gN, gO, gP, c2, c3, c4, bH, bI, c5, c6, bJ, gQ, gR int32
	var bK, gS, gT, gU, c7, c8, gV, c9, da, s, t, u, v, w, x, y int32
	var z, A, gW, gX, gY, gZ, g0, g1, n, g2, g3, g4 int32
	_ = fr
	B = 0
	db = m.G1
	if db == 2 {
		goto y
	}
	C = l0
	k = l1
	o = l2
	ad = l3
	bL = B
	bM = B
	I = B
	bN = B
	J = B
	K = B
z:
	dq = m.G1
	if dq == 2 {
		goto A
	}
	p = B
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	c = bL
	aU = bM
	g = bN
D:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	a2 = aU
F:
	dO = m.G1
	bX = 0
	if base.B2i32(dO == bX)|base.B2i32(p == bX) != 0 {
		goto G
	}
	N = a2
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	b7 = K
J:
	a3 = N
	b8 = b7
K:
	em = m.G1
	if em == 0 {
		goto L
	}
M:
	e = a3
	ag = b8
N:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 1) != 0 {
		goto O
	}
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	ax = C
	bl = k
	cF = c
	l = I
	Y = J
	ay = ag
R:
	fq = m.G1
	if fq == 0 {
		goto S
	}
	az = ax
	bm = bl
	aA = o
	bn = cF
T:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
	cP = e
V:
	cQ = az
	cR = bm
	bs = aA
	aE = bn
	aF = cP
W:
	fY = m.G1
	if fY == 0 {
		goto X
	}
	aG = cQ
	aH = cR
Y:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(p == 3) != 0 {
		goto Z
	}
aa:
	f2 = m.G1
	if f2 == 0 {
		goto ab
	}
	cS = aG
	bt = aH
	aI = bs
	aa = aE
	aJ = aF
	aK = l
	aL = Y
	aM = ay
ac:
	f3 = m.G1
	if f3 == 0 {
		goto ad
	}
	ab = cS
ae:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	bz = bt
ag:
	gH = m.G1
	if gH == 0 {
		goto ah
	}
	aS = bz
ai:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(p == 5) != 0 {
		goto aj
	}
ak:
	gK = m.G1
	if gK == 0 {
		goto al
	}
	c1 = ab
	bA = aS
	bB = aI
	bC = aa
	bD = aJ
	bE = aK
	bF = aL
	bG = aM
am:
	gL = m.G1
	if gL == 0 {
		goto an
	}
	aT = c1
ao:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(p == 6) != 0 {
		goto ap
	}
aq:
	gP = m.G1
	if gP == 0 {
		goto ar
	}
	c2 = aT
	c3 = bA
	c4 = bB
	bH = bC
	bI = bD
	c5 = bE
	c6 = bF
	bJ = bG
as:
	gQ = m.G1
	if gQ == 0 {
		goto at
	}
	bK = c2
au:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(p == 7) != 0 {
		goto av
	}
aw:
	gU = m.G1
	if gU == 0 {
		goto ax
	}
	c7 = bH
	c8 = bJ
ay:
	gV = m.G1
	if gV == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 40
	df = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	do = *(*int32)(unsafe.Add(a, uint32(j)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = dg
	k = dp
	o = dh
	ad = di
	bL = dj
	bM = dk
	I = dl
	bN = dm
	J = dn
	K = do
	goto z
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = A
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = z
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 40
	m.StepsLeft = b
	return 0
A:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	p = dw
	goto B
C:
	dy = m.G0
	bO = dy - 48
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	c = bP
	aU = base.B2i32(bP&255 == 14)
	g = bO
	goto D
E:
	if aU == 0 {
		goto aA
	}
aB:
	L = 0
	dC = m.G0
	aV = dC - 16
	if c == L {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&31 != 20 {
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = dE
i:
	a3 = a0
	b8 = K
	goto K
f:
	a2 = a1
	goto F
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = base.B2i32(bW&31 != 5)
	if bW&31 != 5 {
		a1 = dN
		goto f
	}
	e = c
	ag = K
	goto N
aA:
	dA = base.B2i32(c == 0)
	if c == 0 {
		a1 = dA
		goto f
	}
	bQ = c & 3
	if bQ != 0 {
		a1 = bQ
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB&31 != 20 {
		goto aC
	}
	goto aB
e:
	if 44799 < uint32(c) {
		goto aD
	}
	bR = 8
aE:
	ae = int32(uint32(c) >> (uint(bR) % 32))
	if ae == 0 {
		aZ = L
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dF) <= uint32(ae) {
		aZ = L
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	bS = aW + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aW+16))))
	if dG&1 == 0 {
		goto aF
	}
	aX = bS
aG:
	bT = int32(uint32(ae) >> 9)
	dI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(dI) <= uint32(bT) {
		af = L
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(dJ+bT<<2)))
	if aY == 0 {
		af = L
		goto k
	}
	bU = aY + 20
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY+16))))
	if dK&1 == 0 {
		goto aH
	}
	bV = bU
aI:
	af = bV + ae&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aV + 12
	if af == 0 {
		goto aJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aZ = dM
j:
	a0 = aZ
	goto i
aD:
	bR = 12
	goto aE
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(bS)))
	aX = dH
	goto aG
aH:
	dL = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = dL
	goto aI
aJ:
	a0 = 0
	goto i
G:
	bY = 0
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	q = c
aL:
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	bZ = bY
aN:
	d3 = m.G1
	if d3 != 0 {
		goto aO
	}
	b0 = base.B2i32(q == 0)
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	b1 = 0
	if base.B2i32(d6 == b1)|base.B2i32(bZ == b1) != 0 {
		goto aS
	}
	b2 = q
aT:
	b3 = b2
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ek = m.G1
	if ek == 1 {
		s = C
		t = k
		u = o
		v = c
		w = a2
		x = I
		y = J
		z = K
		A = 0
		goto a
	}
	N = b5
	goto H
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	q = dV
	goto aL
aW:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + b4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = q
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + b4
	b5 = 0
	goto l
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bZ = d2
	goto aN
aO:
	b0 = bY
	goto aP
aQ:
	if b0 != 0 {
		goto m
	}
	if q&3 != 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if d5&31 == 5 {
		b3 = q
		goto aU
	}
m:
	goto aR
aS:
	m.StepsLeft = b - 1
	d7 = Fn7540(m, q, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aW
	}
	b2 = d7
	goto aT
aV:
	b5 = b3
	goto l
I:
	b6 = base.B2i32(N == 2)
	if N == 2 {
		cS = C
		bt = k
		aI = o
		aa = c
		aJ = N
		aK = I
		aL = J
		aM = b6
		goto ac
	}
	b7 = b6
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	goto M
O:
	a4 = 0
	eo = m.G1
	if eo == 2 {
		goto aX
	}
	ah = e
	b9 = a4
	a6 = a4
aY:
	ew = m.G1
	if ew == 2 {
		goto aZ
	}
	ai = a4
a0:
	eD = m.G1
	if eD == 0 {
		goto a1
	}
	O = b9
a2:
	eF = m.G1
	cb = 0
	if base.B2i32(eF == cb)|base.B2i32(ai == cb) != 0 {
		goto a3
	}
	P = ah
a4:
	eI = m.G1
	if eI != 0 {
		goto a5
	}
	aj = base.B2i32(P == -1)
a6:
	eJ = m.G1
	if eJ == 0 {
		goto a7
	}
	al = P
a8:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(ai == 1) != 0 {
		goto a9
	}
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	am = al
n:
	eQ = m.G1
	if eQ == 0 {
		goto bc
	}
	a7 = am
bd:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(ai == 2) != 0 {
		goto be
	}
bf:
	eV = m.G1
	if eV == 0 {
		goto bg
	}
o:
	cd = 1
	e5 = m.G1
	if e5 == cd {
		s = C
		t = k
		u = o
		v = c
		w = e
		x = I
		y = J
		z = ag
		A = cd
		goto a
	}
	goto P
aX:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	eu = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ah = et
	b9 = ev
	a6 = eu
	goto aY
g:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = ba
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a9
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	goto o
aZ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	ai = eC
	goto a0
a1:
	eE = m.G0
	ca = eE - 16
	m.G0 = ca
	O = ca
	goto a2
a3:
	m.StepsLeft = b - 1
	eG = Fn4484(m, ah)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		a8 = ah
		a9 = a6
		ba = 0
		goto g
	}
	P = eG
	goto a4
a5:
	aj = a6
	goto a6
a7:
	if aj != 0 {
		eM = *(*int32)(unsafe.Add(a, _consts[7]))
		al = eM
		goto a8
	}
	if 3 <= uint32(P) {
		goto bh
	}
bi:
	m.G0 = O + 16
	goto o
bh:
	m.StepsLeft = b - 1
	ak = Fn4491(m, P)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eK != 1 {
		am = ak
		goto n
	}
	m.StepsLeft = b - 1
	eL = Fn4481(m, ak)
	a = m.M
	b = m.StepsLeft
	if eL != 0 {
		am = ak
		goto n
	}
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16798099, 0)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eO = m.G1
	if eO == cc {
		a8 = al
		a9 = aj
		ba = cc
		goto g
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	eS = *(*int32)(unsafe.Add(a, _consts[99]))
	a7 = eS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4959(m, a7, 16816994, O)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		a8 = a7
		a9 = aj
		ba = 2
		goto g
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ce = e + 16
	an = 0
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if e7&32 != 0 {
		goto bj
	}
	f = ce
bk:
	cf = 0
	d = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if f&3 == cf {
		goto p
	}
	if d == 0 {
		goto p
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e9 == 0 {
		goto bl
	}
	cg = 1
	Q = d - cg
	ch = 0
	ci = base.B2i32(Q != ch)
	R = f + cg
	if R&3 == ch {
		h = R
		i = Q
		r = ci
		goto b
	}
	if Q == 0 {
		h = R
		i = Q
		r = ci
		goto b
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fa == 0 {
		F = R
		G = Q
		goto c
	}
	cj = 2
	S = d - cj
	ck = 0
	cl = base.B2i32(S != ck)
	T = f + cj
	if T&3 == ck {
		h = T
		i = S
		r = cl
		goto b
	}
	if S == 0 {
		h = T
		i = S
		r = cl
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fb == 0 {
		F = T
		G = S
		goto c
	}
	bc = 3
	U = d - bc
	cm = 0
	cn = base.B2i32(U != cm)
	V = f + bc
	if V&bc == cm {
		h = V
		i = U
		r = cn
		goto b
	}
	if U == 0 {
		h = V
		i = U
		r = cn
		goto b
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if fc == 0 {
		F = V
		G = U
		goto c
	}
	co = 4
	cp = d - co
	h = f + co
	i = cp
	r = base.B2i32(cp != 0)
b:
	if r == 0 {
		goto q
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fd == 0 {
		bf = h
		ap = i
		goto r
	}
	if uint32(i) < 4 {
		bf = h
		ap = i
		goto r
	}
	ao = h
	bd = i
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	cq = fe ^ 0
	cr = -2139062144
	if (16843008-cq|cq)&cr != cr {
		F = ao
		G = bd
		goto c
	}
	cs = 4
	ct = ao + cs
	be = bd - cs
	if 3 < uint32(be) {
		ao = ct
		bd = be
		goto bm
	}
	bf = ct
	ap = be
r:
	if ap == 0 {
		goto q
	}
	F = bf
	G = ap
c:
	aq = F
	cu = G
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 0 == ff {
		goto bo
	}
	cv = 1
	cw = cu - cv
	if cw != 0 {
		aq = aq + cv
		cu = cw
		goto bn
	}
q:
	bg = 0
bp:
	if bg != 0 {
		c1 = bg
		bA = k
		bB = o
		bC = c
		bD = e
		bE = an
		bF = d
		bG = ag
		goto am
	}
	bh = 1
	if d <= 0 {
		H = an
		ar = bh
		goto s
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fg != 45 {
		H = an
		ar = bh
		goto s
	}
	fh = base.B2i32(k == 0)
	if k == 0 {
		c2 = fh
		c3 = k
		c4 = o
		bH = c
		bI = e
		c5 = an
		c6 = d
		bJ = bh
		goto as
	}
	H = 1
	ar = 0
s:
	as = H + 3
	if as <= d {
		goto bq
	}
	cA = k
	D = H
br:
	if d <= D {
		av = cA
		aw = as
		goto h
	}
	if ad != 0 {
		goto bs
	}
bt:
	W = d - D
	fk = base.B2i32(7 < W)
	if 7 < W {
		av = fk
		aw = as
		goto h
	}
	at = (o^1)*12 + 19473296
	fl = base.B2i32(19473704 <= uint32(at))
	if 19473704 <= uint32(at) {
		av = fl
		aw = at
		goto h
	}
	X = at
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto bv
	}
bw:
	cE = 0
bx:
	if cE == 0 {
		goto by
	}
bz:
	au = X + 12
	fp = base.B2i32(uint32(au) < 19473704)
	if uint32(au) < 19473704 {
		X = au
		goto bu
	}
	av = fp
	aw = au
h:
	ax = base.B2i32(D != 3)
	bl = av
	cF = aw
	l = D
	Y = d
	ay = ar
	goto R
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = e8
	goto bk
p:
	h = f
	i = d
	r = base.B2i32(d != cf)
	goto b
bl:
	F = f
	G = d
	goto c
bo:
	bg = aq
	goto bp
bq:
	cx = f + H
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	cy = fi ^ 18771
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cx+2))))
	if (cy|(fj^71))&65535 != 0 {
		goto bA
	}
	cz = as
bB:
	cA = cy
	D = cz
	goto br
bA:
	cz = H
	goto bB
bs:
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	goto bt
bv:
	bi = X
	bj = f + D
	cB = W
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cC = fm - fn
	if cC != 0 {
		cE = cC
		goto bx
	}
	bk = 1
	cD = cB - bk
	if cD != 0 {
		bi = bi + bk
		bj = bj + bk
		cB = cD
		goto bC
	}
	goto bw
by:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	if fo == 0 {
		c7 = X
		c8 = ar
		goto ay
	}
	goto bz
S:
	if ax == 0 {
		goto bD
	}
	Z = 3
	fr = base.B2i32(Z < l)
	if Z < l {
		goto bE
	}
	cG = Z
bF:
	if Z < l {
		goto bG
	}
	cH = l
bH:
	cI = 0 - l
	if Z < l {
		goto bI
	}
	cJ = cI
bJ:
	az = Y + cJ
	bm = cI
	aA = cH
	bn = cG
	goto T
bD:
	cQ = ax
	cR = bl
	bs = o
	aE = 0
	aF = e
	goto W
bE:
	cG = 0
	goto bF
bG:
	cH = 1
	goto bH
bI:
	cJ = -1
	goto bJ
U:
	ft = m.G1
	if ft == 2 {
		goto bK
	}
	aB = e
	bp = aA
	aC = az
bL:
	fB = m.G1
	if fB == 2 {
		goto bM
	}
	bq = 0
bN:
	fI = m.G1
	cK = 0
	if base.B2i32(fI == cK)|base.B2i32(bq == cK) != 0 {
		goto bO
	}
	aD = aC
bP:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(bq == 1) != 0 {
		goto bQ
	}
bR:
	fN = m.G1
	if fN == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fX = m.G1
	if fX == 1 {
		s = az
		t = bm
		u = aA
		v = bn
		w = e
		x = l
		y = Y
		z = ay
		A = 2
		goto a
	}
	cP = cO
	goto V
bK:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	fz = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	aB = fy
	bp = fz
	aC = fA
	goto bL
u:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = cN
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aB
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cM
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cO = 0
	goto t
bM:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bq = fH
	goto bN
bO:
	m.StepsLeft = b - 1
	fJ = Fn9505(m, aB, bp, aC)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cM = aC
		cN = 0
		goto u
	}
	aD = fJ
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn9485(m, aD, aB)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fM = m.G1
	if fM == cL {
		cM = aD
		cN = cL
		goto u
	}
	goto bR
bS:
	cO = aD
	goto t
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 19473704
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF
	fZ = *(*int32)(unsafe.Add(a, _consts[34]))
	aG = g + 16
	aH = fZ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4959(m, aH, 16981110, aG)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		s = aG
		t = aH
		u = bs
		v = aE
		w = aF
		x = l
		y = Y
		z = ay
		A = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	f4 = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = f4
	goto ae
af:
	aN = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	E = aa
	cT = aN
	cU = aN
	cV = aN
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	cW = aN
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bv = E
	aP = cT
	bw = cU
	bx = cV
bY:
	gr = m.G1
	cY = 0
	if base.B2i32(gr == cY)|base.B2i32(cW == cY) != 0 {
		goto bZ
	}
	aQ = aP
b0:
	gu = m.G1
	if gu == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gG = m.G1
	if gG == 1 {
		s = ab
		t = bt
		u = aI
		v = aa
		w = aJ
		x = aK
		y = aL
		z = aM
		A = 4
		goto a
	}
	bz = c0
	goto ag
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aO)))
	gc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = gb
	cT = gc
	cU = ge
	cV = gd
	goto bU
b2:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bw
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	c0 = 0
	goto v
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cW = gl
	goto bW
bX:
	gn = m.G0
	bu = gn - 16
	m.G0 = bu
	if E == 0 {
		goto w
	}
	if E&3 != 0 {
		goto w
	}
	ac = E + 4
d:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	gq = Fn7493(m, gp)
	a = m.M
	b = m.StepsLeft
	bv = 0
	aP = gq
	bw = bu + 15
	bx = bu
	goto bY
w:
	switch E {
	case 0:
		ac = 20116356
		goto d
	default:
	case 2:
		goto b3
	case 6:
		goto b4
	}
	if E&1 != 0 {
		goto b5
	}
	cX = 20117852
b6:
	ac = cX
	goto d
b4:
	ac = 20116352
	goto d
b3:
	ac = 20116348
	goto d
b5:
	cX = 20116284
	goto b6
bZ:
	m.StepsLeft = b - 1
	gs = Fn10462(m, aP, bw, 4850)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto b2
	}
	aQ = gs
	goto b0
b1:
	if aQ == 2 {
		by = bv
		goto x
	}
	cZ = aQ + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	if gv&32 == 0 {
		by = cZ
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	by = gw
x:
	m.G0 = bx + 16
	c0 = by
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bz
	aS = g + 32
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16814389, aS)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = ab
		t = aS
		u = aI
		v = aa
		w = aJ
		x = aK
		y = aL
		z = aM
		A = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gM = *(*int32)(unsafe.Add(a, _consts[34]))
	aT = gM
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4959(m, aT, 16868806, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		s = aT
		t = bA
		u = bB
		v = bC
		w = bD
		x = bE
		y = bF
		z = bG
		A = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	gR = *(*int32)(unsafe.Add(a, _consts[34]))
	bK = gR
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, bK, 16998641, g)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		s = bK
		t = c3
		u = c4
		v = bH
		w = bI
		x = c5
		y = c6
		z = bJ
		A = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+8)))
	m.G0 = g + 48
	if c8 != 0 {
		goto b7
	}
	da = 0 - c9
b8:
	m.StepsLeft = b
	return da
b7:
	da = c9
	goto b8
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bJ, bK, bL, bM, bN, u, bO, bP, bQ, bR, bS, bT, G, x, d int32
	var aK, y, aL, bU, bV, bW, bX, bY, bZ, b0, i, b1, aM, aN, H, f int32
	var b2, aO, b3, b4, g, b5, b6, z, b7, b8, b9, ca, cb, A, cc, cd int32
	var ce, cf, cg, e, aP, aQ, am, an, ch, ci, cj, ck, cl, cm, cn, I int32
	var co, aR, J, K, cp, aS, cq, aT, cr, cs, j, ct, L, ao, N, O int32
	var cu, aU, aV, P, Q, cv, aW, cw, cx, aX, cy, aY, ap, cz, cA, aZ int32
	var cB, a0, a1, aq, ar, cC, cD, cE, cF, a2, n, cG, a3, as, at, au int32
	var av, aw, cH, cI, cJ, cK, cL, cM, B, cN, cO, cP, a4, cQ, cR, cS int32
	var a5, a6, R, C, cT, a7, cU, cV, cW, a8, S, cX, a9, ba, cY, cZ int32
	var T, c0, U, c, c1, c2, V, W, c3, X, c4, c5, bb, ax, k, c6 int32
	var c7, c8, bc, c9, bd, da, db, dc, o, dd, D, be, bf, de, h, Y int32
	var df, bg, bh, bi, Z, bj, ay, dg, az, bk, bl, bm, aA, aB, bn, bo int32
	var bp, l, bq, dh, br, bs, bt, di, bu, bv, bw, dj, bx, by, aC, dk int32
	var aD, aE, aa, ab, ac, ad, dl, dm, bz, bA, ae, v, dn, E, do, dp int32
	var dq, bB, dr, af, ds, dt, du, ag, dv, dw, ah, ai, aj, ak, dx, dy int32
	var bC, bD, bE, bF, aF, al, aG, aH, dz, bG, bH, bI, aI, dA, dB, dC int32
	var aJ, dD, dE, dF, p, q, r, s, t, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	F = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	G = l0
	x = l1
	d = l2
	aK = F
	y = F
	aL = F
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	i = F
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	H = aK
	f = aL
p:
	b2 = m.G1
	aO = 0
	if base.B2i32(b2 == aO)|base.B2i32(i == aO) != 0 {
		goto q
	}
	g = G
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
t:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	R = x
	C = H
x:
	cT = m.G1
	if C != 0 {
		goto y
	}
	a7 = 1
z:
	if a7 != 0 {
		goto A
	}
	S = R
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	U = S
	c = y
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	V = U
	W = C
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	ax = V
	k = W
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	ae = g
	v = ax
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	E = ae
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto M
	}
N:
	dq = m.G1
	if dq == 0 {
		ah = E
		ai = v
		aj = k
		ak = c
		goto c
	}
	bB = E
O:
	dr = m.G1
	if dr != 0 {
		goto P
	}
	af = f + 12
Q:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	ag = af
S:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	ah = ag
	ai = v
	aj = k
	ak = c
c:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	bE = ah
	bF = ai
W:
	aF = bE
	al = bF
	aG = aj
	aH = ak
f:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	bG = aF
	bH = al
	bI = aG
	aI = aH
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aJ = bG
aa:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
ac:
	dF = m.G1
	if dF == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = bO
	x = bT
	d = bP
	aK = bQ
	y = bR
	aL = bS
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = t
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = f
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	i = b0
	goto n
o:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	H = aM
	f = aN
	goto p
q:
	m.StepsLeft = b - 1
	b3 = Fn9731(m, G, x, 40960)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		p = G
		q = x
		r = H
		s = y
		t = 0
		goto a
	}
	g = b3
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	goto t
u:
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	e = d
	aP = z
	aQ = z
	am = z
	an = z
af:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	I = z
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	J = aP
	K = aQ
aj:
	cp = m.G1
	if K != 0 {
		goto ak
	}
	aS = 1
al:
	if aS == 0 {
		n = J
		goto b
	}
	cq = m.G1
	aT = 0
	if base.B2i32(cq == aT)|base.B2i32(I == aT) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
	L = J
	ao = K
	N = am
	O = an
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	P = L
	Q = ao
ar:
	cv = m.G1
	if Q != 0 {
		goto as
	}
	aW = 1
at:
	if aW != 0 {
		goto au
	}
	ap = P
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	a0 = ap
	a1 = Q
ax:
	aq = a0
	ar = a1
ay:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(I == 2) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	a2 = aq
aC:
	n = a2
b:
	cG = m.G1
	a3 = 3145728
	if base.B2i32(cG == 0)&base.B2i32(n&a3 == a3) != 0 {
		goto aD
	}
g:
	a4 = 1
	cQ = m.G1
	if cQ == a4 {
		p = g
		q = x
		r = H
		s = y
		t = a4
		goto a
	}
	goto v
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cc
	aP = cg
	aQ = cd
	am = ce
	an = cf
	goto af
d:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aw
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = av
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	goto g
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	I = cn
	goto ah
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aR
	K = base.B2i32(aR&1074288640 == 0)
	goto aj
ak:
	aS = cp
	goto al
am:
	m.StepsLeft = b - 1
	Fn9394(m, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		as = J
		at = K
		au = am
		av = an
		aw = 0
		goto d
	}
	goto an
ao:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j&8192 == 0 {
		n = j
		goto b
	}
	if e == 0 {
		n = j
		goto b
	}
	if e&3 != 0 {
		n = j
		goto b
	}
	if j&1073745920 == 0 {
		n = j
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = j
	ao = 1
	N = ct
	O = base.B2i32(uint32(j&532676608) < 12582912)
	goto ap
aq:
	if O != 0 {
		aq = L
		ar = ao
		goto ay
	}
	aU = 127
	aV = int32(uint32(L)>>22) & aU
	P = aV
	Q = base.B2i32(aV != aU)
	goto ar
as:
	aW = cv
	goto at
au:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(I == 1) != 0 {
		goto aE
	}
	aY = P
aF:
	ap = aY
	goto av
aE:
	m.StepsLeft = b - 1
	cx = Fn4484(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cy = m.G1
	if cy == aX {
		as = P
		at = Q
		au = N
		av = O
		aw = aX
		goto d
	}
	aY = cx
	goto aF
aw:
	m.StepsLeft = b - 1
	cA = Fn4491(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = cA + 12
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cB
	goto ax
az:
	m.StepsLeft = b - 1
	Fn9378(m, e, N, 0, ar)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		as = aq
		at = ar
		au = N
		av = O
		aw = 2
		goto d
	}
	goto aA
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -3145729
	goto g
w:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 127
	a6 = int32(uint32(cS)>>22) & a5
	R = a6
	C = base.B2i32(a6 != a5)
	goto x
y:
	a7 = cT
	goto z
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto aG
	}
	a8 = R
aH:
	S = a8
	goto B
aG:
	m.StepsLeft = b - 1
	cV = Fn4484(m, d)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = g
		q = R
		r = C
		s = y
		t = 2
		goto a
	}
	a8 = cV
	goto aH
C:
	a9 = 0
	if S < a9 {
		T = a9
		goto h
	}
	ba = S & 16777215
	cY = *(*int32)(unsafe.Add(a, _consts[100]))
	if cY <= ba {
		T = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[101])))
	T = cZ
h:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+71))))
	U = c0 & 1
	c = T
	goto D
E:
	if U != 0 {
		bG = g
		bH = U
		bI = C
		aI = c
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = 2
	W = base.B2i32(c2 == 0)
	goto F
G:
	if W != 0 {
		aF = g
		al = V
		aG = W
		aH = c
		goto f
	}
	X = d + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c4&32 != 0 {
		goto aI
	}
	bb = X
aJ:
	if bb == 0 {
		aF = g
		al = V
		aG = X
		aH = c
		goto f
	}
	ax = base.B2i32(uint32(g) < 4194304)
	k = X
	goto H
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(X)))
	bb = c5
	goto aJ
I:
	if ax == 0 {
		goto aK
	}
aL:
	bc = g & 1048576
	if bc != 0 {
		bA = bc
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c9&3145728 == 1048576 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[86]))
	da = base.B2i32(bd != c)
	if bd != c {
		bA = da
		goto i
	}
e:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if db&32 != 0 {
		goto aM
	}
	o = k
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = o + dd
	if uint32(D) <= uint32(o) {
		goto aO
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bf = (be - 97) & 255
	if uint32(bf) <= 25 {
		goto aP
	}
aQ:
	h = o + 1
	Y = base.B2i32(uint32(bf) < 26)
aR:
	df = base.B2i32(uint32(D) <= uint32(h))
	if uint32(D) <= uint32(h) {
		aa = Y
		ab = df
		ac = h
		ad = c
		goto j
	}
	bg = D - h
	bh = bg & 3
	if bh == 0 {
		goto aS
	}
	bi = Y
	Z = h
	bj = bh
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((ay-65)&255) <= 25 {
		goto aU
	}
	az = bi
aV:
	bk = 1
	bl = Z + bk
	bm = bj - bk
	if bm != 0 {
		bi = az
		Z = bl
		bj = bm
		goto aT
	}
	aA = az
	aB = bl
	bn = ay
aW:
	if 4294967292 < uint32(h-D) {
		aa = aA
		ab = aB
		ac = h
		ad = bn
		goto j
	}
	bo = h + bg
	bp = aA
	l = aB
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((bq-65)&255) <= 25 {
		goto aY
	}
	br = bp
aZ:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if uint32((bs-65)&255) <= 25 {
		goto a0
	}
	bu = br
a1:
	bv = l + 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if uint32((bw-65)&255) <= 25 {
		goto a2
	}
	bx = bu
a3:
	by = l + 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((aC-65)&255) <= 25 {
		goto a4
	}
	aD = bx
a5:
	aE = l + 4
	if bo != aE {
		bp = aD
		l = aE
		goto aX
	}
	aa = aD
	ab = aE
	ac = bo
	ad = aC
j:
	dl = base.B2i32(aa&1 == 0)
	if aa&1 == 0 {
		ah = dl
		ai = ab
		aj = ac
		ak = ad
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = dm | 262144
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	ah = bz
	ai = ab
	aj = ac
	ak = ad
	goto c
i:
	ae = base.B2i32(uint32(g) < 4194304)
	v = bA
	goto J
aK:
	c7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if c7 == c {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c8 == 1 {
		goto e
	}
	goto aL
aM:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	o = dc
	goto aN
aO:
	h = o
	Y = 0
	goto aR
aP:
	de = be - 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(de)
	goto aQ
aS:
	aA = Y
	aB = h
	bn = c
	goto aW
aU:
	dg = ay | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(dg)
	az = 1
	goto aV
aY:
	dh = bq | 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dh)
	br = 1
	goto aZ
a0:
	bt = 1
	di = bs | 32
	*(*uint8)(unsafe.Add(a, uint32(l+bt))) = uint8(di)
	bu = bt
	goto a1
a2:
	dj = bw | 32
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(dj)
	bx = 1
	goto a3
a4:
	dk = aC | 32
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(dk)
	aD = 1
	goto a5
K:
	if ae != 0 {
		bB = ae
		goto O
	}
	E = f + 12
	goto L
M:
	m.StepsLeft = b - 1
	Fn9732(m, d, d, E, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		p = E
		q = v
		r = k
		s = c
		t = 3
		goto a
	}
	goto N
P:
	af = bB
	goto Q
R:
	m.StepsLeft = b - 1
	dt = Fn9733(m, d, af, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		p = af
		q = v
		r = k
		s = c
		t = 4
		goto a
	}
	ag = dt
	goto S
T:
	m.StepsLeft = b - 1
	Fn9458(m, d, ag)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = ag
		q = v
		r = k
		s = c
		t = 5
		goto a
	}
	goto U
V:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	bC = dy & 4
	if bC != 0 {
		goto a6
	}
	bD = 2
a7:
	bE = bC
	bF = bD
	goto W
a6:
	bD = d
	goto a7
X:
	m.G0 = f + 16
	m.StepsLeft = b
	return al
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	dC = *(*int32)(unsafe.Add(a, _consts[99]))
	aJ = dC
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16816356, f)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		p = aJ
		q = bH
		r = bI
		s = aI
		t = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bW, bX, bY, bZ, b0, h, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, G, H, A, I, a8, at, Y, a9, J, Z, aa, cc, cd, ce int32
	var cf, cg, ch, ci, k, cj, ck, ba, c, K, cl, ab, ac, cm, bb, L int32
	var ad, cn, co, bc, cp, cq, bd, N, cr, au, cs, be, bf, bg, bh, av int32
	var d, ct, aw, cu, cv, ae, bi, bj, af, e, g, f, i, cw, bk, bl int32
	var bm, bn, O, x, P, bo, cx, B, cy, bp, ag, cz, ax, cA, cB, ah int32
	var cC, cD, cE, ay, cF, bq, cG, br, az, y, cH, cI, bs, ai, bt, z int32
	var aA, C, cJ, bu, bv, bw, aj, ak, cK, bx, cL, cM, aB, cN, by, al int32
	var aC, am, cO, bz, aD, bA, Q, aE, cP, bB, bC, aF, aG, bD, aH, cQ int32
	var aI, bE, bF, bG, R, bH, S, D, cR, T, cS, bI, an, cT, bJ, cU int32
	var cV, bK, bL, E, cW, bM, ao, cX, bN, cY, cZ, ap, c0, U, c1, bO int32
	var c2, c3, aJ, c4, aq, c5, bP, c6, c7, bQ, V, W, F, X, c8, ar int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, c9, bR, da, db, dc, dd, de, aS int32
	var df, dg, dh, as, aT, aU, di, dj, dk, dl, dm, dn, do, aV, dp, bS int32
	var dq, dr, aW, ds, bT, dt, du, bU, bV, dv, dw, dx, dy, dz, dA, aX int32
	var dB, dC, dD, dE, dF, aY, aZ, a0, a1, a2, a3, a4, a5, a6, dG, dH int32
	var a7, dI, dJ, dK, n, o, p, q, r, s, t, u, v, w, dL, dM int32
	var dN, dO, dP, dQ, j, dR, dS, dT int32
	l = 0
	bW = m.G1
	if bW == 2 {
		goto e
	}
	G = l0
	H = l1
	A = l2
	I = l
	a8 = l
	at = l
	Y = l
	a9 = l
	J = l
	Z = l
	aa = l
f:
	cc = m.G1
	if cc == 2 {
		goto g
	}
	k = l
h:
	cj = m.G1
	if cj == 0 {
		goto i
	}
	c = a8
	K = a9
j:
	cl = m.G1
	if cl == 0 {
		goto k
	}
	ab = G
	ac = at
l:
	cm = m.G1
	if cm == 0 {
		goto m
	}
	L = ab
	ad = H
n:
	cn = m.G1
	if cn|ad == 0 {
		N = L >> 1
		goto o
	}
	co = m.G1
	bc = 0
	if base.B2i32(co == bc)|base.B2i32(k == bc) != 0 {
		goto p
	}
	bd = L
q:
	N = bd
o:
	cr = m.G1
	if cr == 0 {
		goto r
	}
	bf = ad
	bg = ac
s:
	bh = N
	av = bf
	d = bg
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	af = bh
	e = Y
	g = K
	f = Z
	i = aa
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	bl = af
	bm = av
	bn = I
x:
	O = bl
	x = bm
	P = bn
	bo = J
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx != 0 {
		goto z
	}
	B = base.B2i32(uint32(O) < 1073741569)
A:
	cy = m.G1
	if cy == 0 {
		goto B
	}
	ag = O
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	ah = P
E:
	cC = m.G1
	if cC == 0 {
		goto F
	}
	br = ag
G:
	az = br
	y = ah
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
	z = az
	aA = x
	C = B
J:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	aj = z
	ak = aA
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	aB = y
N:
	cN = m.G1
	if cN == 0 {
		V = aj
		W = ak
		F = aB
		X = C
		goto b
	}
	by = aj
	al = ak
	aC = aB
	am = C
O:
	cO = m.G1
	if cO == 0 {
		goto P
	}
	aD = by
	bA = al
	Q = aC
	aE = am
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	bC = bA
S:
	aF = aD
	aG = bC
	bD = Q
	aH = aE
T:
	cQ = m.G1
	if cQ == 0 {
		goto U
	}
	R = aF
	bH = aG
	S = bD
	D = aH
V:
	cR = m.G1
	if cR != 0 {
		goto W
	}
	T = base.B2i32(R == 0)
X:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	an = R
Z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 3) != 0 {
		goto aa
	}
	bK = S
ab:
	bL = an
	E = bK
ac:
	cW = m.G1
	if cW == 0 {
		goto ad
	}
	ao = bL
ae:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 4) != 0 {
		goto af
	}
	ap = ao
ag:
	c0 = m.G1
	if c0 == 0 {
		goto ah
	}
	U = T
ai:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(k == 5) != 0 {
		goto aj
	}
	aJ = ap
ak:
	c4 = m.G1
	if c4 == 0 {
		goto al
	}
	aq = aJ
am:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 6) != 0 {
		goto an
	}
	bQ = E
ao:
	V = aq
	W = U
	F = bQ
	X = D
b:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	ar = V
	aK = W
	aL = F
	aM = d
	aN = e
	aO = g
	aP = X
	aQ = f
	aR = i
aq:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 7) != 0 {
		goto ar
	}
as:
	dF = m.G1
	if dF == 0 {
		goto at
	}
	aY = ar
	aZ = aK
	a0 = aL
	a1 = aM
	a2 = aN
	a3 = aO
	a4 = aP
	a5 = aQ
	a6 = aR
c:
	dG = m.G1
	if dG == 0 {
		goto au
	}
	a7 = aY
av:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(k == 8) != 0 {
		goto aw
	}
ax:
	dK = m.G1
	if dK == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 44
	b0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = b1
	H = cb
	A = b2
	I = b4
	a8 = b3
	at = b5
	Y = b6
	a9 = b7
	J = b8
	Z = b9
	aa = ca
	goto f
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 44
	m.StepsLeft = b
	return 0
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	k = ci
	goto h
i:
	ck = m.G0
	ba = ck - 96
	m.G0 = ba
	c = ba
	K = base.B2i32(2 <= uint32(G))
	goto j
k:
	if K != 0 {
		ar = G
		aK = H
		aL = I
		aM = at
		aN = Y
		aO = K
		aP = J
		aQ = Z
		aR = aa
		goto aq
	}
	ab = base.B2i32(G == 0)
	ac = 16
	goto l
m:
	if ab != 0 {
		bh = ab
		av = H
		d = ac
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	L = bb
	ad = base.B2i32(bb&1 == 0)
	goto n
p:
	m.StepsLeft = b - 1
	cp = Fn7322(m, L)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		n = L
		o = ad
		p = I
		q = ac
		r = Y
		s = K
		t = J
		u = Z
		v = aa
		w = 0
		goto a
	}
	bd = cp
	goto q
r:
	au = 0
	cs = base.B2i32(au < N)
	if au < N {
		goto az
	}
	be = au
aA:
	bf = cs
	bg = be
	goto s
az:
	be = N
	goto aA
u:
	aw = A + 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cu&32 != 0 {
		goto aB
	}
	ae = aw
aC:
	bi = A + 12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = base.B2i32(uint32(bj+ae) <= uint32(ae))
	e = ae
	g = aw
	f = bj
	i = bi
	goto v
aB:
	cv = *(*int32)(unsafe.Add(a, uint32(aw)))
	ae = cv
	goto aC
w:
	if af != 0 {
		by = af
		al = av
		aC = I
		am = J
		goto O
	}
	bk = 0
	bl = bk
	bm = bk
	bn = 1
	goto x
z:
	B = bo
	goto A
B:
	if B != 0 {
		az = O
		y = P
		goto H
	}
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O<<(uint(bp)%32) | bp
	ag = c + 80
	goto C
D:
	ax = 1
	m.StepsLeft = b - 1
	cA = Fn10737(m, P, 43, ax, ag)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == ax {
		n = ag
		o = x
		p = P
		q = d
		r = e
		s = g
		t = B
		u = f
		v = i
		w = ax
		goto a
	}
	ah = cA
	goto E
F:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cD&32 != 0 {
		goto aD
	}
	ay = g
aE:
	cF = base.B2i32(ay != e)
	if ay != e {
		aY = cF
		aZ = x
		a0 = ah
		a1 = d
		a2 = e
		a3 = g
		a4 = B
		a5 = f
		a6 = i
		goto c
	}
	bq = 0
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if f != cG {
		aY = bq
		aZ = x
		a0 = ah
		a1 = d
		a2 = e
		a3 = g
		a4 = B
		a5 = f
		a6 = i
		goto c
	}
	br = bq
	goto G
aD:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = cE
	goto aE
I:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(x+e))))
	bs = cI + az
	ai = x + 1
	bt = base.B2i32(f != ai)
	if f != ai {
		O = bs
		x = ai
		P = y
		bo = bt
		goto y
	}
	z = bs
	aA = ai
	C = bt
	goto J
K:
	if d != 0 {
		aD = z
		bA = aA
		Q = y
		aE = C
		goto Q
	}
	bu = base.B2i32(z == 0)
	if z == 0 {
		V = z
		W = bu
		F = y
		X = C
		goto b
	}
	bv = 1
	bw = z<<(uint(bv)%32) | bv
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	aj = bw
	ak = bu
	goto L
M:
	bx = 1
	m.StepsLeft = b - 1
	cL = Fn10737(m, y, 43, bx, c)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == bx {
		n = aj
		o = ak
		p = y
		q = d
		r = e
		s = g
		t = C
		u = f
		v = i
		w = 2
		goto a
	}
	aB = cL
	goto N
P:
	bz = 0
	if d != 0 {
		aF = bz
		aG = al
		bD = aC
		aH = am
		goto T
	}
	V = bz
	W = al
	F = 1
	X = am
	goto b
R:
	bB = base.B2i32(Q != 1)
	if Q != 1 {
		R = aD
		bH = bB
		S = Q
		D = aE
		goto V
	}
	bC = bB
	goto S
U:
	aI = -1
	if 32 <= uint32(d) {
		goto aF
	}
	bE = int32(int64(aI<<(uint(d)%32)) ^ int64(aI))
aG:
	bF = 1
	bG = bE & aF << (uint(bF) % 32)
	V = bG
	W = aG
	F = bG | bF
	X = aH
	goto b
aF:
	bE = aI
	goto aG
W:
	T = bH
	goto X
Y:
	if T != 0 {
		bL = R
		E = S
		goto ac
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R<<(uint(bI)%32) | bI
	an = c - -64
	goto Z
aa:
	bJ = 1
	m.StepsLeft = b - 1
	cU = Fn10737(m, S, 43, bJ, an)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == bJ {
		n = an
		o = T
		p = S
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 3
		goto a
	}
	bK = cU
	goto ab
ad:
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d<<(uint(bM)%32) | bM
	ao = c + 48
	goto ae
af:
	bN = 1
	m.StepsLeft = b - 1
	cY = Fn10737(m, 3, 136, bN, ao)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bN {
		n = ao
		o = T
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 4
		goto a
	}
	ap = cY
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	U = c + 32
	goto ai
aj:
	bO = 1
	m.StepsLeft = b - 1
	c2 = Fn10737(m, ap, 45, bO, U)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == bO {
		n = ap
		o = U
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 5
		goto a
	}
	aJ = c2
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	aq = c + 16
	goto am
an:
	bP = 1
	m.StepsLeft = b - 1
	c6 = Fn10737(m, E, 38, bP, aq)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bP {
		n = aq
		o = U
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 6
		goto a
	}
	bQ = c6
	goto ao
ap:
	m.G0 = c + 96
	m.StepsLeft = b
	return F
ar:
	bR = 0
	da = m.G1
	if da == 2 {
		goto aH
	}
	as = ar
	aT = bR
	aU = 1
aI:
	di = m.G1
	if di == 2 {
		goto aJ
	}
	aV = bR
aK:
	dp = m.G1
	bS = 0
	if base.B2i32(dp == bS)|base.B2i32(aV == bS) != 0 {
		goto aL
	}
	aW = as
aM:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(aV == 1) != 0 {
		goto aN
	}
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
aQ:
	dE = m.G1
	if dE == 1 {
		n = ar
		o = aK
		p = aL
		q = aM
		r = aN
		s = aO
		t = aP
		u = aQ
		v = aR
		w = 7
		goto a
	}
	goto as
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aS)))
	dg = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	as = df
	aT = dg
	aU = dh
	goto aI
d:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bV
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aU
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto aQ
aJ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aV = do
	goto aK
aL:
	m.StepsLeft = b - 1
	dq = Fn10703(m, as, aT, aU)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bU = as
		bV = 0
		goto d
	}
	aW = dq
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5130(m, aW)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dt = m.G1
	if dt == bT {
		bU = aW
		bV = bT
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dH = *(*int32)(unsafe.Add(a, _consts[35]))
	a7 = dH
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4959(m, a7, 16902392, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		n = a7
		o = aZ
		p = a0
		q = a1
		r = a2
		s = a3
		t = a4
		u = a5
		v = a6
		w = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9846(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cX, cY, cZ, c0, c1, G, c2, c3, c4, c5, d, bJ, bK, H, c6 int32
	var c7, c8, c9, da, db, dc, f, dd, de, bL, I, c, df, J, dg, aP int32
	var p, dh, aQ, bM, di, dj, aR, bN, dk, dl, aS, bO, dm, dn, bP, K int32
	var do, aT, bQ, L, dp, bR, bS, dq, dr, ds, dt, du, N, dv, dw, dx int32
	var dy, O, P, Q, bT, dz, dA, dB, dC, dD, dE, dF, R, dG, dH, aU int32
	var q, dI, bU, dJ, dK, aV, dL, dM, dN, S, T, dO, dP, bV, dQ, aW int32
	var dR, dS, dT, aX, aY, aZ, dU, dV, dW, dX, dY, dZ, U, d0, d1, d2 int32
	var d3, d4, bW, d5, bX, V, e, d6, W, d7, a0, r, d8, a1, bY, d9 int32
	var ea, a2, bZ, eb, ec, a3, b0, ed, ee, b1, X, ef, a4, Y, Z, a5 int32
	var eg, b2, b3, eh, ei, ej, ek, el, aa, em, en, eo, ep, ab, ac, ad int32
	var b4, eq, er, es, et, eu, ev, ew, ae, ex, ey, a6, s, ez, b5, eA int32
	var eB, a7, eC, eD, af, ag, eE, eF, b6, eG, a8, eH, eI, eJ, a9, ba int32
	var bb, eK, eL, eM, eN, eO, eP, ah, eQ, eR, eS, b7, eT, eU, l, bc int32
	var eV, b8, eW, bd, b9, eX, eY, ai, ca, cb, eZ, e0, t, cc, e1, e2 int32
	var cd, be, aj, bf, u, e3, ce, e4, e5, e6, e7, e8, cf, e9, fa, v int32
	var cg, fb, fc, fd, fe, ff, fg, fh, ch, fi, fj, bg, fk, ci, fl, fm int32
	var cj, fn, fo, fp, fq, fr, fs, ft, ck, fu, fv, fw, cl, fx, k, fy int32
	var cm, fz, fA, bh, fB, fC, fD, bi, fE, ak, fF, fG, al, fH, fI, fJ int32
	var fK, fL, fM, cn, fN, fO, w, x, fP, fQ, fR, fS, fT, fU, fV, bj int32
	var fW, co, fX, cp, cq, fY, fZ, bk, f0, am, f1, f2, bl, f3, f4, cr int32
	var f5, cs, f6, ct, cu, cv, f7, f8, f9, ga, gb, gc, cw, gd, ge, gf int32
	var bm, gg, cx, bn, gh, an, gi, gj, gk, y, gl, ao, gm, ap, cy, bo int32
	var bp, gn, cz, gp, gq, gr, gs, gt, cA, gu, gv, bq, aq, gw, gx, gy int32
	var gz, gA, gB, gC, cB, gD, gE, cC, gF, cD, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, cE, gO, gP, gQ, gR, gS, n, ar, gT, cF, cG, cH, as, br int32
	var gU, gV, gW, cI, bs, bt, at, gX, au, bu, bv, gY, av, gZ, cJ, g0 int32
	var g1, g2, g3, g4, aw, g5, g6, g7, g8, ax, ay, az, cK, g9, ha, hb int32
	var hc, hd, he, hf, aA, hg, hh, bw, z, hi, cL, hj, hk, bx, hl, hm int32
	var hn, aB, aC, ho, hp, cM, hq, by, hr, hs, ht, bz, bA, bB, hu, hv int32
	var hw, hx, hy, hz, aD, hA, hB, hC, hD, hE, A, B, C, hF, cN, hG int32
	var hH, hI, hJ, hK, cO, hL, hM, bC, aE, hN, hO, hP, hQ, hR, hS, hT int32
	var cP, hU, hV, cQ, hW, cR, hX, hY, hZ, h0, h1, h2, h3, h4, cS, h5 int32
	var h6, h7, h8, h9, o, aF, D, ia, ib, cT, ic, id, ie, ig, ih, aG int32
	var ii, ij, ik, il, aH, aI, aJ, cU, im, in, io, ip, iq, ir, is, aK int32
	var it, iu, bD, E, iv, cV, iw, ix, bE, iy, iz, iA, aL, aM, iB, iC int32
	var cW, iD, bF, iE, iF, iG, bG, bH, bI, iH, iI, iJ, iK, iL, iM, aN int32
	var iN, iO, iP, iQ, iR, g, h, i, j, iS, iT, iU, iV, iW, iX, aO int32
	var iY, iZ, i0 int32
	F = 0
	cX = m.G1
	if cX == 2 {
		goto q
	}
	d = l0
	bJ = F
	bK = F
	H = F
r:
	c6 = m.G1
	if c6 == 2 {
		goto s
	}
	f = F
t:
	dd = m.G1
	if dd == 0 {
		goto u
	}
	I = bJ
	c = bK
v:
	df = m.G1
	if df == 0 {
		goto w
	}
	L = I
x:
	dp = m.G1
	bR = 0
	if base.B2i32(dp == bR)|base.B2i32(f == bR) != 0 {
		goto y
	}
z:
	d4 = m.G1
	if d4 == 0 {
		goto A
	}
	bW = L
B:
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	V = bW
	e = H
D:
	d6 = m.G1
	if d6 == 0 {
		goto E
	}
	Z = d
	a5 = V
F:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
H:
	eU = m.G1
	if eU == 0 {
		goto I
	}
	l = Z
	bc = a5
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	u = bc
L:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	k = l
N:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	bh = u
P:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	bi = bh
R:
	fE = m.G1
	if fE != 0 {
		goto S
	}
	ak = base.B2i32(bi == 0)
T:
	fF = m.G1
	if fF == 0 {
		goto U
	}
	al = ak
V:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	cx = al
X:
	bn = cx
Y:
	gh = m.G1
	if gh == 0 {
		goto Z
	}
	an = k
aa:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	y = an
ac:
	gl = m.G1
	if gl != 0 {
		goto ad
	}
	ao = base.B2i32(y&1 == 0)
ae:
	gm = m.G1
	if gm == 0 {
		goto af
	}
	bo = y
	bp = ao
ag:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	gS = m.G1
	if gS == 0 {
		goto aj
	}
	n = bo
	ar = bp
ak:
	gT = m.G1
	if gT == 0 {
		goto al
	}
	cH = ar
am:
	as = n
	br = cH
an:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
	cI = br
ap:
	bs = as
	bt = e
	at = cI
i:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	au = bs
	bu = at
	bv = bt
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	av = bu
at:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	hE = m.G1
	if hE == 0 {
		goto aw
	}
	A = au
	B = av
	C = bv
b:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	h9 = m.G1
	if h9 == 0 {
		goto az
	}
	o = A
	aF = B
	D = C
c:
	ia = m.G1
	if ia == 0 {
		goto aA
	}
aB:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	iR = m.G1
	if iR == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = c2
	bJ = c5
	bK = c3
	H = c4
	goto r
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = j
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = g
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = i
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 16
	m.StepsLeft = b
	return 0
s:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	f = dc
	goto t
u:
	de = m.G0
	bL = de + -64
	m.G0 = bL
	I = base.B2i32(174 < uint32(d))
	c = bL
	goto v
w:
	if I != 0 {
		bW = I
		goto B
	}
	if uint32((d+111)&255) < 2 {
		bs = d
		bt = H
		at = 146
		goto i
	}
	J = 0
	dg = m.G0
	aP = dg - 16
	if 174 < uint32(d) {
		goto aF
	}
	p = d
aG:
	if p == 0 {
		aT = J
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dh) <= uint32(p) {
		aT = J
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	bM = aQ + 20
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if di&1 == 0 {
		goto aH
	}
	aR = bM
aI:
	bN = int32(uint32(p) >> 9)
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(dk) <= uint32(bN) {
		K = J
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(dl+bN<<2)))
	if aS == 0 {
		K = J
		goto k
	}
	bO = aS + 20
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if dm&1 == 0 {
		goto aJ
	}
	bP = bO
aK:
	K = bP + p&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aP + 12
	if K == 0 {
		goto aL
	}
	do = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aT = do
j:
	bQ = aT
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bQ
	L = c + 48
	goto x
aF:
	p = int32(uint32(d) >> 4)
	goto aG
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(bM)))
	aR = dj
	goto aI
aJ:
	dn = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dn
	goto aK
aL:
	bQ = 0
	goto aM
y:
	bS = 0
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	O = d
	P = 16795501
	Q = L
	bT = bS
aO:
	dz = m.G1
	if dz == 2 {
		goto aP
	}
	R = bS
aQ:
	dG = m.G1
	if dG == 0 {
		goto aR
	}
	q = bT
aS:
	dI = m.G1
	bU = 0
	if base.B2i32(dI == bU)|base.B2i32(R == bU) != 0 {
		goto aT
	}
	aV = P
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
	S = O
	T = aV
aW:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(R == 1) != 0 {
		goto aX
	}
	aW = S
aY:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(R == 2) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
a2:
	d3 = m.G1
	if d3 == 1 {
		g = d
		h = L
		i = H
		j = 0
		goto a
	}
	goto z
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dv
	P = dy
	Q = dw
	bT = dx
	goto aO
d:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aZ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aX
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = q
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	goto a2
aP:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	R = dF
	goto aQ
aR:
	dH = m.G0
	aU = dH - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = Q
	q = aU
	goto aS
aT:
	m.StepsLeft = b - 1
	dJ = Fn9280(m, P, Q)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aX = O
		aY = P
		aZ = 0
		goto d
	}
	aV = dJ
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aV
	m.StepsLeft = b - 1
	dM = Fn4982(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dM
	dN = *(*int32)(unsafe.Add(a, _consts[102]))
	S = q + 8
	T = dN
	goto aW
aX:
	m.StepsLeft = b - 1
	dP = Fn7528(m, 2, S, T)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dQ = m.G1
	if dQ == bV {
		aX = S
		aY = T
		aZ = bV
		goto d
	}
	aW = dP
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5130(m, aW)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		aX = aW
		aY = T
		aZ = 2
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bX = d & 14
	V = int32(1) << (uint(bX) % 32) & 21573
	e = bX
	goto D
E:
	if V != 0 {
		l = d
		bc = V
		goto J
	}
	if e == 8 {
		bs = d
		bt = e
		at = d
		goto i
	}
	W = 0
	d7 = m.G0
	a0 = d7 - 16
	if 174 < uint32(d) {
		goto a3
	}
	r = d
a4:
	if r == 0 {
		a4 = W
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(d8) <= uint32(r) {
		a4 = W
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	bY = a1 + 20
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if d9&1 == 0 {
		goto a5
	}
	a2 = bY
a6:
	bZ = int32(uint32(r) >> 9)
	eb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(eb) <= uint32(bZ) {
		X = W
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ec+bZ<<2)))
	if a3 == 0 {
		X = W
		goto m
	}
	b0 = a3 + 20
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if ed&1 == 0 {
		goto a7
	}
	b1 = b0
a8:
	X = b1 + r&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a0 + 12
	if X == 0 {
		goto a9
	}
	ef = *(*int32)(unsafe.Add(a, uint32(X+4)))
	a4 = ef
l:
	Y = a4
ba:
	if Y != 0 {
		au = d
		bu = Y
		bv = e
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	Z = c + 16
	a5 = Y
	goto F
a3:
	r = int32(uint32(d) >> 4)
	goto a4
a5:
	ea = *(*int32)(unsafe.Add(a, uint32(bY)))
	a2 = ea
	goto a6
a7:
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = ee
	goto a8
a9:
	Y = 0
	goto ba
G:
	b2 = 2
	b3 = 0
	eh = m.G1
	if eh == b2 {
		goto bb
	}
	ab = b2
	ac = 16795362
	ad = Z
	b4 = b3
bc:
	eq = m.G1
	if eq == 2 {
		goto bd
	}
	ae = b3
be:
	ex = m.G1
	if ex == 0 {
		goto bf
	}
	s = b4
bg:
	ez = m.G1
	b5 = 0
	if base.B2i32(ez == b5)|base.B2i32(ae == b5) != 0 {
		goto bh
	}
	a7 = ac
bi:
	eC = m.G1
	if eC == 0 {
		goto bj
	}
	af = ab
	ag = a7
bk:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ae == 1) != 0 {
		goto bl
	}
	a8 = af
bm:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(ae == 2) != 0 {
		goto bn
	}
bo:
	eJ = m.G1
	if eJ == 0 {
		goto bp
	}
bq:
	b7 = 1
	eT = m.G1
	if eT == b7 {
		g = Z
		h = a5
		i = e
		j = b7
		goto a
	}
	goto H
bb:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	en = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = em
	ac = ep
	ad = en
	b4 = eo
	goto bc
e:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bb
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = s
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	goto bq
bd:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ae = ew
	goto be
bf:
	ey = m.G0
	a6 = ey - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ad
	s = a6
	goto bg
bh:
	m.StepsLeft = b - 1
	eA = Fn9280(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		a9 = ab
		ba = ac
		bb = 0
		goto e
	}
	a7 = eA
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	eD = *(*int32)(unsafe.Add(a, _consts[102]))
	af = s + 8
	ag = eD
	goto bk
bl:
	m.StepsLeft = b - 1
	eF = Fn7528(m, 2, af, ag)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eG = m.G1
	if eG == b6 {
		a9 = af
		ba = ag
		bb = b6
		goto e
	}
	a8 = eF
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5130(m, a8)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		a9 = a8
		ba = ag
		bb = 2
		goto e
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b8 = int32(uint32(l) >> 4)
	eW = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(eW) <= uint32(b8) {
		o = l
		aF = bc
		D = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bd
	b9 = bd + 20
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if eX&1 == 0 {
		goto br
	}
	ai = b9
bs:
	ca = 0
	cb = int32(uint32(l) >> 13)
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eZ) <= uint32(cb) {
		be = ai
		aj = ca
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e0+cb<<2)))
	if t == 0 {
		be = t
		aj = ca
		goto n
	}
	cc = t + 20
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if e1&1 != 0 {
		goto bt
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = e2
bu:
	be = t
	aj = cd + b8&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 56
	if aj == 0 {
		o = l
		aF = be
		D = e
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bf == 0 {
		o = l
		aF = bf
		D = e
		goto c
	}
	u = bf
	goto L
br:
	eY = *(*int32)(unsafe.Add(a, uint32(b9)))
	ai = eY
	goto bs
bt:
	cd = cc
	goto bu
M:
	ce = 0
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	v = u
	cg = ce
bw:
	fb = m.G1
	if fb == 2 {
		goto bx
	}
	ch = ce
by:
	fi = m.G1
	if fi == 0 {
		goto bz
	}
	bg = cg
bA:
	fk = m.G1
	ci = 0
	if base.B2i32(fk == ci)|base.B2i32(ch == ci) != 0 {
		goto bB
	}
	cj = v
bC:
	fn = m.G1
	if fn == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fx = m.G1
	if fx == 1 {
		g = l
		h = u
		i = e
		j = 2
		goto a
	}
	k = cl
	goto N
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 8
	e8 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	fa = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	v = e9
	cg = fa
	goto bw
bE:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = v
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bg
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	cl = 0
	goto o
bx:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	ch = fh
	goto by
bz:
	m.StepsLeft = b - 1
	fj = Fn7494(m, v)
	a = m.M
	b = m.StepsLeft
	bg = fj
	goto bA
bB:
	m.StepsLeft = b - 1
	fl = Fn9425(m, bg, v)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bE
	}
	cj = fl
	goto bC
bD:
	cl = cj
	goto o
O:
	cm = 1
	m.StepsLeft = b - 1
	fz = Fn9433(m, k, 16943540, cm)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cm {
		g = k
		h = u
		i = e
		j = 3
		goto a
	}
	bh = fz
	goto P
Q:
	m.StepsLeft = b - 1
	fC = Fn9849(m, k, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		g = k
		h = bh
		i = e
		j = 4
		goto a
	}
	bi = fC
	goto R
S:
	ak = bi
	goto T
U:
	if ak != 0 {
		bn = ak
		goto Y
	}
	fG = *(*int32)(unsafe.Add(a, _consts[103]))
	al = fG
	goto V
W:
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	w = k
	x = al
bG:
	fP = m.G1
	if fP == 2 {
		goto bH
	}
	bj = 0
bI:
	fW = m.G1
	if x != 0 {
		goto bJ
	}
	co = 1
bK:
	if co != 0 {
		goto bL
	}
	am = w
bM:
	f1 = m.G1
	if f1 == 0 {
		goto bN
	}
	bl = x
bO:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(bj == 1) != 0 {
		goto bP
	}
	cs = am
bQ:
	f6 = m.G1
	if f6 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gg = m.G1
	if gg == 1 {
		g = k
		h = al
		i = e
		j = 5
		goto a
	}
	cx = bm
	goto X
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cn)))
	fO = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	w = fN
	x = fO
	goto bG
p:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = cv
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ct
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = cu
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	bm = 0
	goto f
bH:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bj = fV
	goto bI
bJ:
	co = fW
	goto bK
bL:
	fX = m.G1
	cp = 0
	if base.B2i32(fX == cp)|base.B2i32(bj == cp) != 0 {
		goto bS
	}
	bk = w
bT:
	f0 = m.G1
	if f0 == 0 {
		goto bU
	}
	am = bk
	goto bM
bS:
	cq = 0
	m.StepsLeft = b - 1
	fY = Fn4516(m, w, cq)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		ct = w
		cu = x
		cv = cq
		goto p
	}
	bk = fY
	goto bT
bU:
	bm = bk
	goto f
bN:
	f2 = *(*int32)(unsafe.Add(a, uint32(x+68)))
	bl = f2 & 16777215
	goto bO
bP:
	m.StepsLeft = b - 1
	f4 = Fn4516(m, am, bl)
	a = m.M
	b = m.StepsLeft
	cr = 1
	f5 = m.G1
	if f5 == cr {
		ct = am
		cu = bl
		cv = cr
		goto p
	}
	cs = f4
	goto bQ
bR:
	bm = cs
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	an = c + 56 | 1
	goto aa
ab:
	m.StepsLeft = b - 1
	gj = Fn9366(m, 20082984, an, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = an
		h = bn
		i = e
		j = 6
		goto a
	}
	y = gj
	goto ac
ad:
	ao = bn
	goto ae
af:
	if ao != 0 {
		n = y
		ar = ao
		goto ak
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y&-2)))
	cy = base.B2i32(ap&255 == 14)
	if ap&255 == 14 {
		as = ap
		br = cy
		goto an
	}
	bo = ap
	bp = cy
	goto ag
ah:
	cz = 0
	gp = m.G1
	if gp == 2 {
		goto bV
	}
	bq = 16847765
	aq = cz
bW:
	gw = m.G1
	if gw == 2 {
		goto bX
	}
	cB = cz
bY:
	gD = m.G1
	if gD == 0 {
		goto bZ
	}
b0:
	gF = m.G1
	cD = 0
	if base.B2i32(gF == cD)|base.B2i32(cB == cD) != 0 {
		goto b1
	}
b2:
	gH = m.G1
	if gH == 0 {
		goto b3
	}
b4:
	gR = m.G1
	if gR == 1 {
		g = bo
		h = bp
		i = e
		j = 7
		goto a
	}
	goto ai
bV:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cA)))
	gv = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	bq = gu
	aq = gv
	goto bW
b5:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bq
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = aq
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	goto b4
bX:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cB = gC
	goto bY
bZ:
	gE = m.G0
	cC = gE - 16
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = aq
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4987(m, bq, aq)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto b5
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if n == 0 {
		A = n
		B = ar
		C = e
		goto b
	}
	if n&2 != 0 {
		A = n
		B = ar
		C = e
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	cG = base.B2i32(cF&31 != 20)
	if cF&31 != 20 {
		A = n
		B = cG
		C = e
		goto b
	}
	cH = cG
	goto am
ao:
	m.StepsLeft = b - 1
	gV = Fn9850(m, as)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		g = as
		h = br
		i = e
		j = 8
		goto a
	}
	cI = gV
	goto ap
aq:
	m.G0 = c - -64
	m.StepsLeft = b
	return at
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4
	av = c + 32
	goto at
au:
	cJ = 0
	g0 = m.G1
	if g0 == 2 {
		goto b6
	}
	ax = au
	ay = 16795457
	az = av
	cK = cJ
b7:
	g9 = m.G1
	if g9 == 2 {
		goto b8
	}
	aA = cJ
b9:
	hg = m.G1
	if hg == 0 {
		goto ca
	}
	z = cK
cb:
	hi = m.G1
	cL = 0
	if base.B2i32(hi == cL)|base.B2i32(aA == cL) != 0 {
		goto cc
	}
	bx = ay
cd:
	hl = m.G1
	if hl == 0 {
		goto ce
	}
	aB = ax
	aC = bx
cf:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aA == 1) != 0 {
		goto cg
	}
	by = aB
ch:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aA == 2) != 0 {
		goto ci
	}
cj:
	ht = m.G1
	if ht == 0 {
		goto ck
	}
cl:
	hD = m.G1
	if hD == 1 {
		g = au
		h = av
		i = bv
		j = 9
		goto a
	}
	goto av
b6:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 16
	g4 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = g5
	ay = g8
	az = g6
	cK = g7
	goto b7
g:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bB
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = z
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 16
	goto cl
b8:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aA = hf
	goto b9
ca:
	hh = m.G0
	bw = hh - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = az
	z = bw
	goto cb
cc:
	m.StepsLeft = b - 1
	hj = Fn9280(m, ay, az)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		bz = ax
		bA = ay
		bB = 0
		goto g
	}
	bx = hj
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bx
	m.StepsLeft = b - 1
	hm = Fn4982(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = hm
	hn = *(*int32)(unsafe.Add(a, _consts[102]))
	aB = z + 8
	aC = hn
	goto cf
cg:
	m.StepsLeft = b - 1
	hp = Fn7528(m, 2, aB, aC)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hq = m.G1
	if hq == cM {
		bz = aB
		bA = aC
		bB = cM
		goto g
	}
	by = hp
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn5130(m, by)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		bz = by
		bA = aC
		bB = 2
		goto g
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cN = 0
	hG = m.G1
	if hG == 2 {
		goto cm
	}
	bC = 16847765
	aE = cN
cn:
	hN = m.G1
	if hN == 2 {
		goto co
	}
	cP = cN
cp:
	hU = m.G1
	if hU == 0 {
		goto cq
	}
cr:
	hW = m.G1
	cR = 0
	if base.B2i32(hW == cR)|base.B2i32(cP == cR) != 0 {
		goto cs
	}
ct:
	hY = m.G1
	if hY == 0 {
		goto cu
	}
cv:
	h8 = m.G1
	if h8 == 1 {
		g = A
		h = B
		i = C
		j = 10
		goto a
	}
	goto ay
cm:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 8
	hK = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(cO)))
	hM = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bC = hL
	aE = hM
	goto cn
cw:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = bC
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = aE
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 8
	goto cv
co:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	cP = hT
	goto cp
cq:
	hV = m.G0
	cQ = hV - 16
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = aE
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4987(m, bC, aE)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cw
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D<<3 + 19475296
	goto aB
aC:
	cT = 0
	ic = m.G1
	if ic == 2 {
		goto cx
	}
	aH = o
	aI = 16795415
	aJ = c
	cU = cT
cy:
	im = m.G1
	if im == 2 {
		goto cz
	}
	aK = cT
cA:
	it = m.G1
	if it == 0 {
		goto cB
	}
	E = cU
cC:
	iv = m.G1
	cV = 0
	if base.B2i32(iv == cV)|base.B2i32(aK == cV) != 0 {
		goto cD
	}
	bE = aI
cE:
	iy = m.G1
	if iy == 0 {
		goto cF
	}
	aL = aH
	aM = bE
cG:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(aK == 1) != 0 {
		goto cH
	}
	bF = aL
cI:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(aK == 2) != 0 {
		goto cJ
	}
cK:
	iG = m.G1
	if iG == 0 {
		goto cL
	}
cM:
	iQ = m.G1
	if iQ == 1 {
		g = o
		h = aF
		i = D
		j = 11
		goto a
	}
	goto aD
cx:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 16
	ih = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(aG)))
	ij = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	il = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = ii
	aI = il
	aJ = ij
	cU = ik
	goto cy
h:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = bI
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bG
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = E
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 16
	goto cM
cz:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	aK = is
	goto cA
cB:
	iu = m.G0
	bD = iu - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aJ
	E = bD
	goto cC
cD:
	m.StepsLeft = b - 1
	iw = Fn9280(m, aI, aJ)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		bG = aH
		bH = aI
		bI = 0
		goto h
	}
	bE = iw
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bE
	m.StepsLeft = b - 1
	iz = Fn4982(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = iz
	iA = *(*int32)(unsafe.Add(a, _consts[102]))
	aL = E + 8
	aM = iA
	goto cG
cH:
	m.StepsLeft = b - 1
	iC = Fn7528(m, 2, aL, aM)
	a = m.M
	b = m.StepsLeft
	cW = 1
	iD = m.G1
	if iD == cW {
		bG = aL
		bH = aM
		bI = cW
		goto h
	}
	bF = iC
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5130(m, bF)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bG = bF
		bH = aM
		bI = 2
		goto h
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b8, b9, ca, cb, cc, c, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, k, i, a4, at, au, av, aw, a5, a6, a7, a8, S, cp int32
	var cq, cr, cs, ct, cu, cv, j, cw, a9, ba, bb, ax, bc, cx, T, ay int32
	var az, aA, aB, cy, y, U, bd, be, bf, aC, cz, bg, aD, cA, aE, bh int32
	var cB, cC, aF, cD, bi, bj, bk, D, aG, z, A, f, cE, bl, bm, cF int32
	var cG, B, cH, bn, bo, cI, cJ, cK, V, W, cL, X, cM, cN, cO, cP int32
	var cQ, Y, cR, cS, cT, cU, Z, bp, bq, aH, cV, cW, cX, cY, cZ, c0 int32
	var c1, aI, c2, c3, br, c4, aa, E, c5, bs, aJ, c6, c7, ab, c8, aK int32
	var c9, da, ac, db, aL, dc, dd, bt, bu, de, bv, bw, bx, df, dg, dh int32
	var di, dj, dk, ad, dl, dm, dn, by, bz, do, bA, F, G, H, I, J int32
	var dp, l, n, o, aM, ae, af, ag, dq, dr, ah, ds, bB, bC, aN, dt int32
	var bD, K, L, N, O, du, dv, dw, aO, dx, dy, bE, dz, dA, aP, dB int32
	var bF, aQ, aR, aS, aT, dC, aU, dD, dE, bG, bH, bI, bJ, bK, dF, bL int32
	var bM, bN, aV, dG, bO, g, aW, ai, h, dH, dI, dJ, bP, bQ, dK, dL int32
	var aX, dM, bR, bS, bT, aY, C, dN, bU, dO, dP, P, dQ, dR, dS, bV int32
	var dT, dU, aj, ak, dV, al, dW, dX, dY, dZ, d0, am, d1, d2, d3, d4 int32
	var an, bW, bX, aZ, d5, d6, d7, d8, d9, ea, eb, a0, ec, ed, bY, ee int32
	var ao, Q, ef, bZ, a1, eg, eh, ap, ei, a2, ej, ek, aq, el, a3, em int32
	var en, b0, b1, eo, b2, b3, b4, ep, eq, er, es, et, eu, ar, ev, ew int32
	var ex, b5, ey, b6, as, p, R, ez, eA, eB, b7, eC, eD, q, r, s int32
	var t, u, v, w, x, eE, eF, eG, eH, eI, eJ, d, eK, eL, eM int32
	e = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	k = l0
	i = l1
	a4 = e
	at = e
	au = e
	av = e
	aw = e
	a5 = e
	a6 = e
	a7 = e
	a8 = e
	S = e
k:
	cp = m.G1
	if cp == 2 {
		goto l
	}
	j = e
m:
	cw = m.G1
	if cw == 0 {
		goto n
	}
	T = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	D = T
	aG = at
	z = au
	A = av
	f = aw
q:
	cE = m.G1
	bl = 0
	if base.B2i32(cE == bl)|base.B2i32(j == bl) != 0 {
		goto r
	}
	B = aG
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	W = D
u:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	bA = W
w:
	F = bA
	G = B
	H = z
	I = A
	J = f
b:
	dp = m.G1
	if dp == 0 {
		goto x
	}
	l = H
	n = J
	o = S
y:
	aM = i
	ae = F
	af = G
	ag = I
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto z
	}
	ah = aM
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	K = ah
	L = ae
	N = af
	O = ag
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	bE = L
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aQ = K
	aR = bE
	aS = N
	aT = O
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	bG = aQ
K:
	bH = bG
	bI = aR
	bJ = aS
	bK = aT
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	g = bH
	aW = bI
	ai = bJ
	h = bK
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aY = aW
	C = ai
P:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	P = aY
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	ak = g
T:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
	b6 = ak
V:
	as = b6
	p = P
	R = C
c:
	ez = m.G1
	if ez == 0 {
		goto W
	}
d:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 48
	cc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = cd
	i = co
	a4 = ce
	at = cf
	au = cg
	av = ch
	aw = ci
	a5 = cj
	a6 = ck
	a7 = cl
	a8 = cm
	S = cn
	goto k
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = x
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 48
	m.StepsLeft = b
	return
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	j = cv
	goto m
n:
	a9 = 1
	ba = i & a9
	bb = ba + a9
	ax = k + 160
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cx = bb | bc&252
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cx)
	T = base.B2i32(7 < uint32(i))
	ay = ax
	az = bc
	aA = ba
	aB = bb
	goto o
p:
	if T != 0 {
		F = T
		G = at
		H = au
		I = av
		J = aw
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+24)))
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(U+180)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = 0
	aC = base.B2i32(be&8192 == bf)
	if aC == bf {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	bg = cz
aa:
	if bg == 0 {
		goto ab
	}
	bh = U + 160
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cC = cB & 127
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cC)
	aF = y + 16
	cD = *(*int32)(unsafe.Add(a, uint32(aF)))
	bi = cD | 2
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi
	bj = aF
	bk = bi
ac:
	D = y
	aG = bj
	z = bk
	A = aC
	f = U
	goto q
Z:
	bg = int32(uint32(be)>>15) & 127
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aE = aD & (cA ^ -1)
	if aE != 0 {
		bj = aE
		bk = aD
		goto ac
	}
	F = y
	G = aE
	H = aD
	I = aC
	J = U
	goto b
r:
	bm = 1
	m.StepsLeft = b - 1
	cF = Fn9944(m, f, bm)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == bm {
		q = i
		r = D
		s = aG
		t = z
		u = A
		v = f
		w = S
		x = 0
		goto a
	}
	B = cF
	goto s
t:
	if B == 0 {
		goto ad
	}
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(f+248)))
	if cJ == 0 {
		goto af
	}
	V = 2
ag:
	if V == 2 {
		F = V
		G = B
		H = z
		I = A
		J = f
		goto b
	}
	W = V
	goto u
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(D+20)))
	cI = base.B2i32(bn&(bo^-1)&10 == 0)
	if bn&(bo^-1)&10 == 0 {
		F = cI
		G = B
		H = z
		I = A
		J = f
		goto b
	}
	goto ae
af:
	cK = *(*int32)(unsafe.Add(a, uint32(f+244)))
	V = cK
	goto ag
v:
	X = 0
	cM = m.G1
	if cM == 2 {
		goto ah
	}
	Z = W
	bp = X
	bq = X
	aH = X
ai:
	cV = m.G1
	if cV == 2 {
		goto aj
	}
	aI = X
ak:
	c2 = m.G1
	if c2 == 0 {
		goto al
	}
	aa = bp
	E = bq
am:
	c5 = m.G1
	bs = 0
	if base.B2i32(c5 == bs)|base.B2i32(aI == bs) != 0 {
		goto an
	}
	ab = aa
ao:
	c8 = m.G1
	if c8 != 0 {
		goto ap
	}
	aK = base.B2i32(ab != 10)
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	ac = ab
as:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aI == 1) != 0 {
		goto at
	}
	bt = ac
au:
	bu = bt
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = 1
	do = m.G1
	if do == bz {
		q = i
		r = W
		s = B
		t = z
		u = A
		v = f
		w = S
		x = bz
		goto a
	}
	bA = by
	goto w
ah:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = cR
	bp = cU
	bq = cS
	aH = cT
	goto ai
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bx
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bw
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	by = 0
	goto f
aj:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aI = c1
	goto ak
al:
	c3 = m.G0
	br = c3 - 16
	m.G0 = br
	c4 = *(*int32)(unsafe.Add(a, _consts[104]))
	aa = c4
	E = br
	goto am
an:
	aJ = 0
	m.StepsLeft = b - 1
	c6 = Fn10917(m, Z, aa, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bv = aa
		bw = aH
		bx = aJ
		goto g
	}
	ab = c6
	goto ao
ap:
	aK = aH
	goto aq
ar:
	if aK != 0 {
		bu = ab
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	da = *(*int32)(unsafe.Add(a, _consts[105]))
	ac = da
	goto as
at:
	aL = 1
	m.StepsLeft = b - 1
	dc = Fn10737(m, Z, ac, aL, E)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aL {
		bv = ac
		bw = aK
		bx = aL
		goto g
	}
	bt = dc
	goto au
aw:
	m.G0 = E + 16
	by = bu
	goto f
x:
	l = i & 4
	n = i & 2
	o = k + 24
	goto y
z:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aB != dr&3 {
		goto d
	}
	ah = base.B2i32(aA == 0)
	goto A
B:
	if ah != 0 {
		aQ = ah
		aR = ae
		aS = af
		aT = ag
		goto I
	}
	bB = k + 12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aN = bC + 176
	dt = *(*int32)(unsafe.Add(a, uint32(aN)))
	bD = dt + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD
	K = bB
	L = bC
	N = aN
	O = bD
	goto C
D:
	m.StepsLeft = b - 1
	Fn9982(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		q = K
		r = L
		s = N
		t = l
		u = O
		v = n
		w = o
		x = 2
		goto a
	}
	goto E
F:
	aO = 0
	m.StepsLeft = b - 1
	dx = Fn12332(m, 20056100, aO, aO, aO)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		q = K
		r = L
		s = N
		t = l
		u = O
		v = n
		w = o
		x = 3
		goto a
	}
	bE = dx
	goto G
H:
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	aP = dA + 176
	dB = *(*int32)(unsafe.Add(a, uint32(aP)))
	bF = dB - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF
	bH = aP
	bI = bF
	bJ = N
	bK = O
	goto L
J:
	aU = 0
	m.StepsLeft = b - 1
	dD = Fn12332(m, 20056100, aU, aU, aU)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		q = aQ
		r = aR
		s = aS
		t = l
		u = aT
		v = n
		w = o
		x = 4
		goto a
	}
	bG = dD
	goto K
M:
	if l != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+180)))
	aV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aV&8192 != 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bO = dG
ay:
	g = bL
	aW = bO
	ai = aV
	h = bM
	goto N
ax:
	bO = int32(uint32(aV)>>15) & 127
	goto ay
O:
	if aW == 0 {
		goto az
	}
	bQ = h + 160
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	dL = dK & 127
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dL)
	aX = g + 16
	dM = *(*int32)(unsafe.Add(a, uint32(aX)))
	bR = dM | 2
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR
	bS = aX
	bT = bR
aA:
	aY = bS
	C = bT
	goto P
az:
	dI = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bP = dI & (dJ ^ -1)
	if bP != 0 {
		bS = bP
		bT = ai
		goto aA
	}
	as = g
	p = 0
	R = ai
	goto c
Q:
	bU = 1
	m.StepsLeft = b - 1
	dO = Fn9944(m, h, bU)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bU {
		q = g
		r = aY
		s = C
		t = l
		u = h
		v = n
		w = o
		x = 5
		goto a
	}
	P = dO
	goto R
S:
	if P != 0 {
		goto aB
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dS = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bV = dR & (dS ^ -1) & 10
	if bV == 0 {
		as = bV
		p = 0
		R = C
		goto c
	}
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if dT == 0 {
		goto aC
	}
	aj = 2
aD:
	if aj == 2 {
		as = aj
		p = P
		R = C
		goto c
	}
	ak = aj
	goto T
aC:
	dU = *(*int32)(unsafe.Add(a, uint32(h+244)))
	aj = dU
	goto aD
U:
	al = 0
	dW = m.G1
	if dW == 2 {
		goto aE
	}
	an = ak
	bW = al
	bX = al
	aZ = al
aF:
	d5 = m.G1
	if d5 == 2 {
		goto aG
	}
	a0 = al
aH:
	ec = m.G1
	if ec == 0 {
		goto aI
	}
	ao = bW
	Q = bX
aJ:
	ef = m.G1
	bZ = 0
	if base.B2i32(ef == bZ)|base.B2i32(a0 == bZ) != 0 {
		goto aK
	}
	ap = ao
aL:
	ei = m.G1
	if ei != 0 {
		goto aM
	}
	a2 = base.B2i32(ap != 10)
aN:
	ej = m.G1
	if ej == 0 {
		goto aO
	}
	aq = ap
aP:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(a0 == 1) != 0 {
		goto aQ
	}
	b0 = aq
aR:
	b1 = b0
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		q = ak
		r = P
		s = C
		t = l
		u = h
		v = n
		w = o
		x = 6
		goto a
	}
	b6 = b5
	goto V
aE:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(am)))
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = d1
	bW = d4
	bX = d2
	aZ = d3
	goto aF
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b4
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b3
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	b5 = 0
	goto h
aG:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	a0 = eb
	goto aH
aI:
	ed = m.G0
	bY = ed - 16
	m.G0 = bY
	ee = *(*int32)(unsafe.Add(a, _consts[104]))
	ao = ee
	Q = bY
	goto aJ
aK:
	a1 = 0
	m.StepsLeft = b - 1
	eg = Fn10917(m, an, ao, a1, a1)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		b2 = ao
		b3 = aZ
		b4 = a1
		goto i
	}
	ap = eg
	goto aL
aM:
	a2 = aZ
	goto aN
aO:
	if a2 != 0 {
		b1 = ap
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	ek = *(*int32)(unsafe.Add(a, _consts[105]))
	aq = ek
	goto aP
aQ:
	a3 = 1
	m.StepsLeft = b - 1
	em = Fn10737(m, an, aq, a3, Q)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == a3 {
		b2 = aq
		b3 = a2
		b4 = a3
		goto i
	}
	b0 = em
	goto aR
aT:
	m.G0 = Q + 16
	b5 = b1
	goto h
W:
	if n != 0 {
		aM = as
		ae = p
		af = R
		ag = h
		goto e
	}
	eA = base.B2i32(p == 0)
	if p == 0 {
		aM = eA
		ae = p
		af = R
		ag = h
		goto e
	}
	goto d
X:
	b7 = k + 160
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	eD = eC&252 | az&3
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(eD)
	goto Y
}
func Fn10328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, cN, cO, cP, cQ, cR, F, cS, cT, cU, cV, cW, g, i, bA, bB int32
	var V, cX, cY, cZ, c0, c1, c2, c3, h, c4, c5, bc, ah, c, c6, bC int32
	var bD, c7, ai, c8, bE, aj, c9, da, db, dc, dd, G, de, df, dg, dh int32
	var di, dj, bd, H, ak, bF, al, am, dk, dl, dm, dn, do, dp, dq, W int32
	var dr, ds, an, ao, B, dt, bG, du, dv, bH, dw, dx, ap, dy, bI, dz int32
	var dA, be, bJ, dB, dC, bK, bL, dD, aq, ar, as, dE, dF, dG, X, dH int32
	var bf, dI, dJ, at, dK, dL, dM, au, dN, bM, av, aw, ax, ay, az, dO int32
	var dP, dQ, dR, dS, dT, I, dU, dV, dW, bN, dX, aA, dY, J, Y, dZ int32
	var d0, bO, d1, aB, d2, aC, j, d3, d4, d5, bP, k, bg, d6, d7, bQ int32
	var d8, d9, d, bR, bS, ea, bT, bU, bV, e, bh, eb, bi, ec, ed, ee int32
	var ef, eg, bj, eh, ei, ej, aD, K, bW, ek, el, em, en, eo, ep, eq int32
	var bX, er, es, bY, L, et, bZ, eu, ev, x, ew, b0, b1, ex, ey, bk int32
	var b2, aE, bl, Z, bm, b3, b4, ez, bn, eA, b5, bo, eB, eC, eD, eE int32
	var eF, eG, bp, eH, eI, eJ, b6, eK, aF, eL, eM, aG, eN, b7, eO, eP int32
	var N, eQ, b8, eR, b9, l, t, eS, aa, ab, eT, aH, O, eU, eV, eW int32
	var aI, eX, ca, cb, cc, aJ, eY, cd, eZ, e0, e1, e2, e3, bq, e4, ce int32
	var e5, e6, e7, e8, e9, fa, fb, cf, fc, cg, fd, aK, fe, ch, ci, ff int32
	var fg, u, fh, cj, ck, cl, fi, cm, fj, fk, fl, fm, fn, fo, fp, br int32
	var fq, fr, fs, bs, ft, bt, fu, cn, co, fv, cp, aL, C, P, fw, cq int32
	var v, aM, fx, cr, cs, ct, bu, fy, aN, fz, fA, fB, fC, fD, Q, fE int32
	var fF, fG, fH, fI, fJ, bv, R, aO, cu, aP, aQ, fK, fL, fM, fN, fO int32
	var fP, fQ, ac, fR, fS, aR, aS, D, fT, cv, fU, fV, cw, fW, fX, aT int32
	var fY, cx, fZ, f0, bw, cy, f1, f2, cz, cA, f3, aU, aV, aW, f4, f5 int32
	var f6, ad, f7, bx, f8, f9, aX, ga, gb, gc, aY, gd, cB, aZ, a0, a1 int32
	var a2, a3, ge, gf, gg, gh, gi, gj, S, gk, gl, gm, cC, gn, cD, y int32
	var a4, gp, a5, gq, gr, gs, gt, cE, a6, gu, by, gv, gw, a7, gx, gy int32
	var gz, cF, gA, n, o, p, q, r, gB, gC, gD, gE, gF, gG, T, gH int32
	var gI, gJ int32
	var gK, f, ae, a8, cG, a9, cH, w, cI, z, cJ, cK, ba, bb, af, gL int64
	var gM, E, cL, cM, A, bz, U, s int64
	ag = 0
	cN = m.G1
	if cN == 2 {
		goto q
	}
	g = l0
	i = l1
	bA = ag
	bB = ag
	f = 0
	V = ag
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	h = ag
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	ah = bA
	c = bB
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	ai = ah
x:
	c8 = m.G1
	bE = 0
	if base.B2i32(c8 == bE)|base.B2i32(h == bE) != 0 {
		goto y
	}
	aA = g
z:
	dY = m.G1
	if dY == 0 {
		goto A
	}
	J = aA
	Y = ai
f:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	aB = J
C:
	d2 = m.G1
	if d2 == 0 {
		goto D
	}
	aC = Y
	j = V
E:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	d5 = m.G1
	if d5 == 0 {
		goto H
	}
	k = aB
	bg = aC
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	e = k
	bh = bg
K:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	aF = bh
M:
	eL = m.G1
	if eL == 0 {
		goto N
	}
	aG = aF
	ae = f
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	N = aG
Q:
	eQ = m.G1
	if eQ == 0 {
		goto R
	}
	l = e
	t = N
	w = ae
b:
	eS = m.G1
	if eS != 0 {
		goto S
	}
	cI = base.I64_extend_i32_u(l)
T:
	aa = l
	ab = t
	z = cI
c:
	eT = m.G1
	if eT == 0 {
		goto U
	}
	aH = aa
	O = ab
V:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	eW = m.G1
	if eW == 0 {
		goto Y
	}
	aI = aH
	ba = z
Z:
	eX = m.G1
	if eX == 0 {
		goto aa
	}
	aJ = aI
	af = ba
ab:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
	bt = O
ad:
	fu = m.G1
	if fu == 0 {
		aL = aJ
		C = bt
		U = af
		P = j
		goto g
	}
	cn = aJ
	co = bt
	bz = af
ae:
	fv = m.G1
	if fv != 0 {
		goto af
	}
	cp = base.I32_wrap_i64(bz)
ag:
	aL = cn
	C = cp
	U = bz
	P = j
g:
	fw = m.G1
	if fw == 0 {
		goto ah
	}
	v = aL
	aM = i
ai:
	fx = m.G1
	if fx == 0 {
		goto aj
	}
	bu = aM
ak:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
	cD = v
am:
	y = cD
	a4 = bu
h:
	gp = m.G1
	if gp != 0 {
		goto an
	}
	a5 = base.B2i32(y&1 == 0)
ao:
	gq = m.G1
	if a5|gq != 0 {
		goto ap
	}
	a6 = y >> 1
aq:
	gu = m.G1
	if gu != 0 {
		goto ar
	}
	by = base.B2i32(uint32(a6) < 64)
as:
	gv = m.G1
	if gv == 0 {
		goto at
	}
	a7 = a6
au:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 9) != 0 {
		goto av
	}
aw:
	gz = m.G1
	if gz == 0 {
		goto ax
	}
	cF = a7
ay:
	gA = m.G1
	if gA == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 28
	cR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gK = *(*int64)(unsafe.Add(a, uint32(F)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(F)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = cS
	i = cW
	bA = cT
	bB = cU
	f = gK
	V = cV
	goto r
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = r
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = q
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 28
	m.StepsLeft = b
	return 0
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h = c3
	goto t
u:
	c5 = m.G0
	bc = c5 - 48
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+28)) = g
	ah = base.B2i32(g == 0)
	c = bc
	goto v
w:
	if ah != 0 {
		J = g
		Y = ah
		goto f
	}
	bC = g & 3
	if bC != 0 {
		J = g
		Y = bC
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	c7 = base.B2i32(bD&31 != 5)
	if bD&31 != 5 {
		J = g
		Y = c7
		goto f
	}
	ai = 1
	goto x
y:
	aj = 0
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	bd = g
	H = 10
	ak = 1
	bF = aj
	al = aj
	am = aj
aB:
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	W = aj
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	ao = bd
	B = bF
aF:
	dt = m.G1
	bG = 0
	if base.B2i32(dt == bG)|base.B2i32(W == bG) != 0 {
		goto aG
	}
	bH = ao
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	ap = bH
aJ:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(W == 1) != 0 {
		goto aK
	}
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	aq = ap
	ar = al
	as = am
aN:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(W == 2) != 0 {
		goto aO
	}
	X = aq
aP:
	dH = m.G1
	if dH != 0 {
		goto aQ
	}
	bf = base.B2i32(ak == 0)
aR:
	dI = m.G1
	if dI == 0 {
		goto aS
	}
	at = X
aT:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(W == 3) != 0 {
		goto aU
	}
aV:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
	au = at
k:
	dN = m.G1
	if dN == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dX = m.G1
	if dX == 1 {
		n = g
		o = i
		p = ai
		s = f
		q = V
		r = 0
		goto a
	}
	aA = bN
	goto z
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 24
	dd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	df = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	di = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bd = de
	H = dj
	ak = df
	bF = dg
	al = dh
	am = di
	goto aB
d:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = az
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ay
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	bN = 0
	goto l
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	W = dq
	goto aD
aE:
	ds = m.G0
	an = ds - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bd
	ao = an + 12
	B = an
	goto aF
aG:
	m.StepsLeft = b - 1
	du = Fn9482(m, ao)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		av = ao
		aw = H
		ax = al
		ay = am
		az = 0
		goto d
	}
	bH = du
	goto aH
aI:
	dx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ap = dx
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn9487(m, ap)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dz = m.G1
	if dz == bI {
		av = ap
		aw = H
		ax = al
		ay = am
		az = bI
		goto d
	}
	goto aL
aM:
	be = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bJ = be + 16
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(be)+1)))
	if dB&32 != 0 {
		goto aY
	}
	bK = bJ
aZ:
	if ak != 0 {
		goto a0
	}
	bL = B + 8
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(be+12)))
	aq = dD
	ar = bK
	as = bL
	goto aN
aY:
	dC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = dC
	goto aZ
a0:
	bL = 0
	goto a1
aO:
	m.StepsLeft = b - 1
	dF = Fn4131(m, ar, aq, as, 0, H, 7)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		av = aq
		aw = H
		ax = ar
		ay = as
		az = 2
		goto d
	}
	X = dF
	goto aP
aQ:
	bf = H
	goto aR
aS:
	if bf != 0 {
		au = X
		goto k
	}
	if X != 2 {
		au = X
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	at = dJ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4138(m, at)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		av = at
		aw = bf
		ax = ar
		ay = as
		az = 3
		goto d
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = B + 16
	if au == 2 {
		goto a2
	}
	bM = au
a3:
	bN = bM
	goto l
a2:
	bM = 1
	goto a3
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	aL = aA
	C = ai
	U = f
	P = V
	goto g
B:
	m.StepsLeft = b - 1
	d0 = Fn10236(m, J)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d1 = m.G1
	if d1 == bO {
		n = J
		o = i
		p = Y
		s = f
		q = V
		r = bO
		goto a
	}
	aB = d0
	goto C
D:
	aC = c + 28
	j = c + 24
	goto E
F:
	m.StepsLeft = b - 1
	Fn10313(m, aB, 3, aC, j)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		n = aB
		o = i
		p = aC
		s = f
		q = j
		r = 2
		goto a
	}
	goto G
H:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = bP
	bg = base.B2i32(bP == 0)
	goto I
J:
	if bg != 0 {
		d = k
		goto i
	}
	if k&3 != 0 {
		d = k
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d7&31 != 15 {
		d = k
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	d8 = base.B2i32(bQ != 3)
	if bQ != 3 {
		l = k
		t = d8
		w = f
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = d9
i:
	bR = 0
	bS = base.B2i32(d&1 == bR)
	if bS == bR {
		goto a4
	}
	ea = base.B2i32(d == 0)
	if d == 0 {
		l = d
		t = ea
		w = f
		goto b
	}
	bT = d & 2
	if bT != 0 {
		l = d
		t = bT
		w = f
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = base.B2i32(bU&31 != 10)
	if bU&31 != 10 {
		l = d
		t = bV
		w = f
		goto b
	}
	e = d
	bh = bV
	goto K
a4:
	aa = d
	ab = bS
	z = base.I64_extend_i32_s(d)
	goto c
L:
	bi = 0
	ec = m.G1
	if ec == 2 {
		goto a5
	}
	aD = e
	K = bi
	bW = bi
a6:
	ek = m.G1
	if ek == 2 {
		goto a7
	}
	bX = bi
a8:
	er = m.G1
	if er == 0 {
		goto a9
	}
	L = bW
ba:
	et = m.G1
	bZ = 0
	if base.B2i32(et == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bb
	}
	x = aD
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eK = m.G1
	if eK == 1 {
		n = e
		o = i
		p = bh
		s = f
		q = j
		r = 3
		goto a
	}
	aF = b6
	goto M
a5:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bj)))
	ei = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aD = eh
	K = ej
	bW = ei
	goto a6
be:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = L
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b6 = 0
	goto m
a7:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bX = eq
	goto a8
a9:
	es = m.G0
	bY = es - 16
	m.G0 = bY
	L = bY
	goto ba
bb:
	m.StepsLeft = b - 1
	eu = Fn7542(m, aD)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto be
	}
	x = eu
	goto bc
bd:
	if x&1 != 0 {
		goto bf
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b1&16384 == 0 {
		goto bg
	}
	bk = x + 12
	b2 = int32(uint32(b1)>>15) & 511
bh:
	aE = bk
	bl = b2<<2 + bk
bi:
	Z = bl
	bm = aE - bl
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) <= uint32(aE) {
		goto bk
	}
	b3 = 4
	b4 = Z - b3
	ez = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ez == 0 {
		Z = b4
		bm = bm + b3
		goto bj
	}
bk:
	if Z == aE {
		goto bl
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	b5 = base.I32_clz(eA)
	if K != 0 {
		goto bm
	}
bn:
	bo = 0 - (bm + int32(uint32(b5)>>3))
n:
	m.G0 = L + 16
	b6 = bo
	goto m
bf:
	b0 = x >> 31
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = x>>1 ^ b0 - b0
	aE = L + 12
	bl = L + 16
	goto bi
bg:
	ex = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ey = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bk = ex
	b2 = ey
	goto bh
bl:
	bn = 0
	if K == bn {
		bo = bn
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	bo = bn
	goto n
bm:
	*(*int32)(unsafe.Add(a, uint32(K))) = b5 & 7
	goto bn
N:
	eM = base.B2i32(8 < uint32(aF))
	if 8 < uint32(aF) {
		l = e
		t = eM
		w = f
		goto b
	}
	aG = c + 40
	ae = 1
	goto O
P:
	b7 = 1
	m.StepsLeft = b - 1
	eO = Fn4122(m, e, aG, b7, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == b7 {
		n = e
		o = i
		p = aG
		s = ae
		q = j
		r = 4
		goto a
	}
	N = eO
	goto Q
R:
	switch N + 1 {
	case 0:
		goto bo
	case 1:
		aa = e
		ab = N
		z = ae
		goto c
	default:
	}
	eR = base.B2i32(N != 1)
	if N != 1 {
		l = e
		t = eR
		w = ae
		goto b
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	b9 = base.B2i32(4611686018427387903 < uint64(a9))
	if 4611686018427387903 < uint64(a9) {
		l = e
		t = b9
		w = a9
		goto b
	}
	cH = 1
	aa = e
	ab = b9
	z = a9<<(uint(cH)%64) | cH
	goto c
bo:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	b8 = base.B2i32(4611686018427387904 < uint64(a8))
	if 4611686018427387904 < uint64(a8) {
		l = e
		t = b8
		w = a8
		goto b
	}
	cG = 1
	aa = e
	ab = b8
	z = cG - a8<<(uint(cG)%64)
	goto c
S:
	cI = w
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	cJ = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c))) = cJ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cJ
	aH = c + 16
	O = c + 8
	goto V
W:
	m.StepsLeft = b - 1
	Fn10221(m, aH, O, c)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		n = aH
		o = i
		p = O
		s = z
		q = j
		r = 5
		goto a
	}
	goto X
Y:
	cK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aI = base.B2i32(cK&1 == 0)
	ba = cK
	goto Z
aa:
	if aI != 0 {
		cn = aI
		co = O
		bz = ba
		goto ae
	}
	bb = ba >> 1
	ca = base.B2i32(2147483647 < uint64(bb+1073741824))
	if ca != 0 {
		aJ = ca
		af = bb
		goto ab
	}
	cb = 1
	cc = base.I32_wrap_i64(bb) << (uint(cb) % 32)
	aL = cc
	C = cc | cb
	U = bb
	P = j
	goto g
ac:
	cd = 0
	eZ = m.G1
	if eZ == 2 {
		goto bp
	}
	E = af
	ce = cd
	cL = 0
bq:
	e5 = m.G1
	if e5 == 2 {
		goto br
	}
	cf = cd
bs:
	fc = m.G1
	if fc == 0 {
		goto bt
	}
	aK = ce
	A = cL
bu:
	fe = m.G1
	ch = 0
	if base.B2i32(fe == ch)|base.B2i32(cf == ch) != 0 {
		goto bv
	}
	u = aK
bw:
	fh = m.G1
	if fh == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ft = m.G1
	if ft == 1 {
		n = aJ
		o = i
		p = O
		s = af
		q = j
		r = 6
		goto a
	}
	bt = bs
	goto ad
bp:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 20
	e3 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(e3)))
	gL = *(*int64)(unsafe.Add(a, uint32(bq)))
	gM = *(*int64)(unsafe.Add(a, uint32(bq)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	E = gL
	ce = e4
	cL = gM
	goto bq
by:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(br))) = E
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(br)+12)) = A
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	bs = 0
	goto j
br:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cf = fb
	goto bs
bt:
	if !(uint64(E+1073741824) <= 2147483647) {
		cM = E >> 63
		fd = *(*int32)(unsafe.Add(a, _consts[9]))
		aK = fd
		A = cM ^ E - cM
		goto bu
	}
	cg = 1
	bs = base.I32_wrap_i64(E)<<(uint(cg)%32) | cg
	goto j
bv:
	ci = 1
	m.StepsLeft = b - 1
	ff = Fn4097(m, aK, 2, ci)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == ci {
		goto by
	}
	u = ff
	goto bw
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if cj&16384 != 0 {
		goto bz
	}
	fi = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int64)(unsafe.Add(a, uint32(fi))) = A
	if 4294967296 <= uint64(A) {
		goto bA
	}
	cm = base.B2i32(base.I32_wrap_i64(A) != 0)
bB:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = cm
bC:
	if E < 0 {
		goto bD
	}
bE:
	bs = u
	goto j
bz:
	*(*int64)(unsafe.Add(a, uint32(u+12))) = A
	if base.I32_wrap_i64(A) != 0 {
		goto bF
	}
	ck = 0
bG:
	if 4294967296 <= uint64(A) {
		goto bH
	}
	cl = ck
bI:
	*(*int32)(unsafe.Add(a, uint32(u))) = cj&-16744449 | cl
	goto bC
bF:
	ck = 32768
	goto bG
bH:
	cl = 65536
	goto bI
bA:
	cm = 2
	goto bB
bD:
	fj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = fj & -8193
	goto bE
af:
	cp = co
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	cq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = cq
	aM = base.B2i32(cq == 0)
	goto ai
aj:
	if aM != 0 {
		y = v
		a4 = aM
		goto h
	}
	cr = v & 3
	if cr != 0 {
		y = v
		a4 = cr
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	ct = base.B2i32(cs&31 != 5)
	if cs&31 != 5 {
		y = v
		a4 = ct
		goto h
	}
	bu = ct
	goto ak
al:
	aN = 0
	fz = m.G1
	if fz == 2 {
		goto bJ
	}
	bv = v
	R = 10
	aO = 1
	cu = aN
	aP = aN
	aQ = aN
bK:
	fK = m.G1
	if fK == 2 {
		goto bL
	}
	ac = aN
bM:
	fR = m.G1
	if fR == 0 {
		goto bN
	}
	aS = bv
	D = cu
bO:
	fT = m.G1
	cv = 0
	if base.B2i32(fT == cv)|base.B2i32(ac == cv) != 0 {
		goto bP
	}
	cw = aS
bQ:
	fW = m.G1
	if fW == 0 {
		goto bR
	}
	aT = cw
bS:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(ac == 1) != 0 {
		goto bT
	}
bU:
	f0 = m.G1
	if f0 == 0 {
		goto bV
	}
	aU = aT
	aV = aP
	aW = aQ
bW:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(ac == 2) != 0 {
		goto bX
	}
	ad = aU
bY:
	f7 = m.G1
	if f7 != 0 {
		goto bZ
	}
	bx = base.B2i32(aO == 0)
b0:
	f8 = m.G1
	if f8 == 0 {
		goto b1
	}
	aX = ad
b2:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(ac == 3) != 0 {
		goto b3
	}
b4:
	gc = m.G1
	if gc == 0 {
		goto b5
	}
	aY = aX
o:
	gd = m.G1
	if gd == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gn = m.G1
	if gn == 1 {
		n = v
		o = bu
		p = C
		s = U
		q = P
		r = 7
		goto a
	}
	cD = cC
	goto am
bJ:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 24
	fD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bv = fE
	R = fJ
	aO = fF
	cu = fG
	aP = fH
	aQ = fI
	goto bK
e:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = a3
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = a2
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 24
	cC = 0
	goto p
bL:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	ac = fQ
	goto bM
bN:
	fS = m.G0
	aR = fS - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bv
	aS = aR + 12
	D = aR
	goto bO
bP:
	m.StepsLeft = b - 1
	fU = Fn9482(m, aS)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		aZ = aS
		a0 = R
		a1 = aP
		a2 = aQ
		a3 = 0
		goto e
	}
	cw = fU
	goto bQ
bR:
	fX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aT = fX
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn9487(m, aT)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fZ = m.G1
	if fZ == cx {
		aZ = aT
		a0 = R
		a1 = aP
		a2 = aQ
		a3 = cx
		goto e
	}
	goto bU
bV:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cy = bw + 16
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	if f1&32 != 0 {
		goto b7
	}
	cz = cy
b8:
	if aO != 0 {
		goto b9
	}
	cA = D + 8
ca:
	f3 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	aU = f3
	aV = cz
	aW = cA
	goto bW
b7:
	f2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = f2
	goto b8
b9:
	cA = 0
	goto ca
bX:
	m.StepsLeft = b - 1
	f5 = Fn4131(m, aV, aU, aW, 0, R, 7)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		aZ = aU
		a0 = R
		a1 = aV
		a2 = aW
		a3 = 2
		goto e
	}
	ad = f5
	goto bY
bZ:
	bx = R
	goto b0
b1:
	if bx != 0 {
		aY = ad
		goto o
	}
	if ad != 2 {
		aY = ad
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aX = f9
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4138(m, aX)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		aZ = aX
		a0 = bx
		a1 = aV
		a2 = aW
		a3 = 3
		goto e
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.G0 = D + 16
	if aY == 2 {
		goto cb
	}
	cB = aY
cc:
	cC = cB
	goto p
cb:
	cB = 1
	goto cc
an:
	a5 = a4
	goto ao
ap:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 8) != 0 {
		goto cd
	}
	cE = y
ce:
	a6 = cE
	goto aq
cd:
	m.StepsLeft = b - 1
	gs = Fn7322(m, y)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = y
		o = a5
		p = C
		s = U
		q = P
		r = 8
		goto a
	}
	cE = gs
	goto ce
ar:
	by = a5
	goto as
at:
	if by != 0 {
		cF = a6
		goto ay
	}
	gw = *(*int32)(unsafe.Add(a, _consts[34]))
	a7 = gw
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, a7, 16884734, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		n = a7
		o = by
		p = C
		s = U
		q = P
		r = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.G0 = c + 48
	m.StepsLeft = b
	return cF
}
func Fn10506(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dl, dm, dn, do, dp, r, dq, dr, ds, dt, du, dv, dw, s, E int32
	var bZ, b0, a5, b1, p, dx, dy, dz, dA, dB, dC, dD, e, dE, dF, b2 int32
	var c, ab, ac, dG, dH, a6, dI, a7, F, b3, ad, a8, d, G, x, dJ int32
	var b4, dK, dL, q, dM, b5, a9, dN, H, dO, dP, dQ, dR, dS, I, dT int32
	var dU, dV, dW, dX, ae, b6, ba, b7, bb, dY, dZ, d0, d1, d2, d3, d4 int32
	var bc, d5, d6, b8, d7, af, t, d8, ag, d9, b9, ea, ca, eb, ec, ed int32
	var ee, cb, cc, ah, bd, be, ef, eg, eh, ai, ei, cd, ej, ce, ek, el int32
	var em, cf, cg, ch, ci, en, eo, ep, eq, er, es, J, et, eu, ev, cj int32
	var ck, ew, u, ex, ey, K, bf, aj, ez, cl, cm, cn, L, N, O, co int32
	var ak, eA, eB, P, eC, cp, Q, cq, cr, cs, ct, cu, al, cv, cw, cx int32
	var cy, cz, cA, am, bg, bh, bi, eD, cB, eE, eF, bj, eG, bk, bl, bm int32
	var an, eH, bn, cC, eI, R, ao, ap, aq, ar, as, eJ, cD, eK, eL, eM int32
	var eN, eO, bo, eP, eQ, eR, at, bp, bq, eS, eT, eU, eV, eW, eX, eY int32
	var br, eZ, cE, e0, e1, bs, e2, cF, e3, e4, cG, cH, e5, e6, e7, e8 int32
	var e9, fa, bt, fb, fc, fd, fe, ff, cI, bu, au, av, aw, ax, fg, fh int32
	var y, fi, fj, fk, fl, fm, fn, fo, fp, ay, fq, fr, fs, ft, fu, fv int32
	var fw, fx, cJ, fy, fz, cK, fA, fB, fC, fD, fE, fF, cL, fG, fH, fI int32
	var fJ, fK, cM, fL, az, fM, fN, cN, fO, fP, fQ, fR, fS, aA, fT, fU int32
	var fV, fW, aB, aC, aD, cO, fX, fY, fZ, f0, f1, f2, f3, aE, f4, f5 int32
	var bv, S, f6, cP, f7, f8, bw, f9, ga, aF, aG, gb, gc, cQ, gd, bx int32
	var ge, gf, gg, by, bz, bA, gh, gi, gj, gk, gl, gm, aH, gn, gp, gq int32
	var gr, gs, z, bB, aI, aJ, aK, aL, gt, gu, gv, gw, gx, gy, gz, gA int32
	var aM, gB, gC, gD, gE, gF, gG, gH, gI, cR, gJ, gK, cS, gL, gM, gN int32
	var gO, gP, gQ, cT, gR, gS, gT, gU, gV, cU, gW, bC, gX, aN, gY, cV int32
	var gZ, g0, g1, g2, g3, aO, g4, g5, g6, g7, aP, aQ, aR, cW, g8, g9 int32
	var ha, hb, hc, hd, he, aS, hf, hg, bD, T, hh, cX, hi, hj, bE, hk int32
	var hl, hm, aT, aU, hn, ho, cY, hp, bF, hq, hr, hs, bG, bH, bI, ht int32
	var hu, hv, hw, hx, hy, aV, hz, hA, hB, hC, hD, aW, bJ, f, bK, aX int32
	var bL, bM, hE, A, hF, hG, hH, hI, hJ, U, hK, hL, hM, hN, hO, cZ int32
	var c0, c1, bN, aY, hP, hQ, hR, hS, hT, hU, hV, aZ, hW, hX, c2, hY int32
	var hZ, V, a0, a1, h0, c3, h1, c4, h2, h3, bO, h4, a2, h5, c5, a3 int32
	var h6, h7, c6, h8, W, h9, c7, c8, bP, bQ, ia, ib, ic, c9, id, da int32
	var ie, bR, bS, bT, bU, ig, ih, ii, ij, ik, il, X, im, in, io, db int32
	var ip, B, iq, ir, bV, dc, Y, dd, de, is, it, iu, Z, a4, iv, iw int32
	var ix, df, iy, iz, dg, iA, bW, bX, aa, dh, di, iB, iC, bY, dj, dk int32
	var iD, C, D, iE, g, h, i, j, k, l, n, o, iF, iG, iH, iI int32
	var iJ, iK, v, iL, iM, iN int32
	w = 0
	dl = m.G1
	if dl == 2 {
		goto o
	}
	s = l0
	E = l1
	bZ = w
	b0 = w
	a5 = w
	b1 = w
	p = w
p:
	dx = m.G1
	if dx == 2 {
		goto q
	}
	e = w
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
	c = bZ
	ab = b0
	ac = b1
t:
	dG = m.G1
	if dG == 0 {
		goto u
	}
	ad = s
	a8 = E
	d = ab
	G = a5
	x = ac
v:
	dJ = m.G1
	b4 = 0
	if base.B2i32(dJ == b4)|base.B2i32(e == b4) != 0 {
		goto w
	}
	q = ad
x:
	dM = m.G1
	if dM == 0 {
		goto y
	}
	a9 = a8
z:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	u = G
B:
	ex = m.G1
	if ex == 0 {
		goto C
	}
	cl = q
	cm = a9
	cn = x
	L = p
D:
	N = cl
	O = cm
	co = u
	ak = cn
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto F
	}
	P = co
G:
	eC = m.G1
	if eC == 0 {
		goto H
	}
	am = N
	bg = O
	bh = P
	bi = ak
I:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	bj = bi
K:
	eG = m.G1
	if eG == 0 {
		C = c
		D = bj
		goto b
	}
	bk = am
	bl = bg
	bm = bh
	an = bj
L:
	eH = m.G1
	if eH == 0 {
		goto M
	}
	cC = bl
N:
	eI = m.G1
	if eI == 0 {
		C = c
		D = an
		goto b
	}
	R = bk
	ao = cC
	ap = d
	aq = bm
	ar = an
	as = L
f:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	cI = R
	bu = ao
	au = ap
	av = aq
	aw = ar
	ax = as
R:
	fg = m.G1
	if fg == 0 {
		goto S
	}
	y = cI
T:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	az = bu
V:
	fM = m.G1
	if fM == 0 {
		goto W
	}
X:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	z = y
	bB = az
	aI = au
	aJ = av
	aK = aw
	aL = ax
ab:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	bC = bB
ad:
	gX = m.G1
	if gX == 0 {
		goto ae
	}
	aN = bC
af:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	hD = m.G1
	if hD == 0 {
		goto ai
	}
	aW = z
	bJ = aN
	f = c
	bK = aI
	aX = aJ
	bL = aK
	bM = aL
aj:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
	B = bL
al:
	iq = m.G1
	ir = m.G1
	if ir != 0 {
		goto am
	}
	bV = base.B2i32(aW == 0)
an:
	if bV != 0 {
		goto ao
	}
	dc = 1
ap:
	if dc != 0 {
		goto aq
	}
ar:
	iz = m.G1
	if iz == 0 {
		goto as
	}
at:
	C = f
	D = B
b:
	iE = m.G1
	if iE == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 28
	dp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	dr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	du = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = dq
	E = dw
	bZ = dr
	b0 = ds
	a5 = dt
	b1 = du
	p = dv
	goto p
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = o
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 28
	m.StepsLeft = b
	return 0
q:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	e = dD
	goto r
s:
	dF = m.G0
	b2 = dF + -64
	m.G0 = b2
	c = b2
	ab = base.B2i32(s <= 0)
	ac = 1
	goto t
u:
	if ab != 0 {
		R = s
		ao = E
		ap = ab
		aq = a5
		ar = ac
		as = p
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dH
	a6 = base.B2i32(s == 1)
	if a6 == 0 {
		goto av
	}
	a7 = 2
	F = ac
aw:
	b3 = base.B2i32(F == 0)
	if F == 0 {
		R = s
		ao = b3
		ap = a7
		aq = a6
		ar = F
		as = p
		goto f
	}
	ad = c + 44
	a8 = b3
	d = a7
	G = a6
	x = F
	goto v
av:
	dI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a7 = dI
	F = base.B2i32(s == 2)
	goto aw
w:
	m.StepsLeft = b - 1
	dK = Fn9883(m, ad)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = ad
		h = a8
		i = c
		j = d
		k = G
		l = x
		n = p
		o = 0
		goto a
	}
	q = dK
	goto x
y:
	b5 = base.B2i32(q == 0)
	if q == 0 {
		cI = q
		bu = b5
		au = d
		av = G
		aw = x
		ax = p
		goto R
	}
	a9 = b5
	goto z
A:
	H = 0
	dO = m.G1
	if dO == 2 {
		goto ax
	}
	ae = q
	b6 = H
	ba = H
	b7 = H
	bb = H
ay:
	dY = m.G1
	if dY == 2 {
		goto az
	}
	bc = H
aA:
	d5 = m.G1
	if d5 == 0 {
		goto aB
	}
	af = b6
	t = b7
aC:
	d8 = m.G1
	if d8 == 0 {
		goto aD
	}
	ag = af
aE:
	d9 = m.G1
	b9 = 0
	if base.B2i32(d9 == b9)|base.B2i32(bc == b9) != 0 {
		goto aF
	}
aG:
	ca = ag
aH:
	eb = m.G1
	if eb == 0 {
		goto aI
	}
	ah = ca
	bd = ba
	be = bb
aJ:
	ef = m.G1
	if ef == 0 {
		goto aK
	}
	cd = be
aL:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(bc == 1) != 0 {
		goto aM
	}
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
g:
	em = m.G1
	if em == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ck = 1
	ew = m.G1
	if ew == ck {
		g = q
		h = a9
		i = c
		j = d
		k = G
		l = x
		n = p
		o = ck
		goto a
	}
	u = cj
	goto B
ax:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 20
	dS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ae = dT
	b6 = dU
	ba = dX
	b7 = dV
	bb = dW
	goto ay
i:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ci
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cg
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
	cj = 0
	goto h
az:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bc = d4
	goto aA
aB:
	d6 = m.G0
	b8 = d6 - 16
	m.G0 = b8
	d7 = *(*int32)(unsafe.Add(a, _consts[63]))
	af = d7
	t = b8
	goto aC
aD:
	if af != 0 {
		ca = af
		goto aH
	}
	ag = t + 8
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn11338(m, ag)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		cf = ag
		cg = ba
		ch = bb
		ci = 0
		goto i
	}
	goto aG
aI:
	ec = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	ed = Fn9902(m, ec, ae, t+12)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[63]))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ed != 0 {
		goto aQ
	}
	cc = 0
aR:
	ah = cc
	bd = cb
	be = ee
	goto aJ
aQ:
	cc = cb
	goto aR
aK:
	if be != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	eg = Fn8244(m)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		ai = 0
		goto j
	}
	if ah == 0 {
		ai = 1
		goto j
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bd+8))))
	ai = eh ^ 1
j:
	ei = *(*int32)(unsafe.Add(a, _consts[63]))
	if ei == 0 {
		goto aS
	}
aT:
	if ai&1 == 0 {
		goto g
	}
	cd = ai
	goto aL
aS:
	m.StepsLeft = b - 1
	Fn11342(m, t+8)
	a = m.M
	b = m.StepsLeft
	goto aT
aM:
	m.StepsLeft = b - 1
	Fn10481(m, ae)
	a = m.M
	b = m.StepsLeft
	ce = 1
	ek = m.G1
	if ek == ce {
		cf = ah
		cg = bd
		ch = cd
		ci = ce
		goto i
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.G0 = t + 16
	cj = ah
	goto h
C:
	ey = base.B2i32(u == 0)
	if u == 0 {
		z = q
		bB = ey
		aI = d
		aJ = u
		aK = x
		aL = p
		goto ab
	}
	K = 2
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	ez = base.B2i32(d == K)
	if d == K {
		aW = aj
		bJ = ez
		f = c
		bK = d
		aX = u
		bL = K
		bM = bf
		goto aj
	}
	if aj == 0 {
		C = c
		D = K
		goto b
	}
	cl = aj
	cm = aj
	cn = K
	L = bf
	goto D
F:
	eB = *(*int32)(unsafe.Add(a, uint32(O+8)))
	P = base.B2i32(d != eB)
	goto G
H:
	if P != 0 {
		bk = N
		bl = O
		bm = P
		an = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	cp = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cp == 0 {
		goto aU
	}
	cy = cp
	cz = P
	cA = ak
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	am = c + 32
	bg = cy
	bh = cz
	bi = cA
	goto I
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	Q = N
	cq = c + 60
	cr = c + 48
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cs == 0 {
		goto aX
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ct
	m.StepsLeft = b - 1
	Fn5720(m, Q, 16)
	a = m.M
	b = m.StepsLeft
	cu = ct
	al = cr
aY:
	cv = al + 12
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cw != 0 {
		Q = cw
		cq = cv
		cr = al
		goto aW
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = cx
	cy = cx
	cz = cu
	cA = al
	goto aV
aX:
	cu = cs
	al = Q
	goto aY
J:
	cB = 1
	m.StepsLeft = b - 1
	eE = Fn3889(m, cB, am)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == cB {
		g = am
		h = bg
		i = c
		j = d
		k = bh
		l = bi
		n = L
		o = 2
		goto a
	}
	bj = eE
	goto K
M:
	bn = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	if bn != 0 {
		N = bk
		O = bn
		co = bm
		ak = an
		goto E
	}
	cC = bn
	goto N
O:
	cD = 2
	eK = m.G1
	if eK == cD {
		goto aZ
	}
	at = R
	bp = 1
	bq = cD
a0:
	eS = m.G1
	if eS == 2 {
		goto a1
	}
	br = 0
a2:
	eZ = m.G1
	cE = 0
	if base.B2i32(eZ == cE)|base.B2i32(br == cE) != 0 {
		goto a3
	}
	bs = at
a4:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(br == 1) != 0 {
		goto a5
	}
a6:
	e4 = m.G1
	if e4 == 0 {
		goto a7
	}
a8:
	fe = m.G1
	if fe == 1 {
		g = R
		h = ao
		i = c
		j = ap
		k = aq
		l = ar
		n = as
		o = 3
		goto a
	}
	goto P
aZ:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bo)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	at = eP
	bp = eQ
	bq = eR
	goto a0
k:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cH
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cG
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bq
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	goto a8
a1:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	br = eY
	goto a2
a3:
	m.StepsLeft = b - 1
	e0 = Fn10703(m, at, bp, bq)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		cG = at
		cH = 0
		goto k
	}
	bs = e0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5130(m, bs)
	a = m.M
	b = m.StepsLeft
	cF = 1
	e3 = m.G1
	if e3 == cF {
		cG = bs
		cH = cF
		goto k
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = fh
	goto T
U:
	fj = m.G1
	if fj == 2 {
		goto a9
	}
	ay = y
ba:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bb
	}
	cJ = 0
bc:
	if base.B2i32(fq == 0)|base.B2i32(cJ == 0) != 0 {
		goto bd
	}
	cK = ay
be:
	fA = m.G1
	if fA == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fL = m.G1
	if fL == 1 {
		g = y
		h = bu
		i = c
		j = au
		k = av
		l = aw
		n = ax
		o = 4
		goto a
	}
	az = cM
	goto V
a9:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ay = fp
	goto ba
bg:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cL
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = ay
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cL
	cM = 0
	goto l
bb:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cJ = fx
	goto bc
bd:
	m.StepsLeft = b - 1
	fy = Fn9570(m, ay)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bg
	}
	cK = fy
	goto be
bf:
	cM = cK
	goto l
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto X
Y:
	cN = 0
	fO = m.G1
	if fO == 2 {
		goto bh
	}
	aB = y
	aC = 16996737
	aD = c
	cO = cN
bi:
	fX = m.G1
	if fX == 2 {
		goto bj
	}
	aE = cN
bk:
	f4 = m.G1
	if f4 == 0 {
		goto bl
	}
	S = cO
bm:
	f6 = m.G1
	cP = 0
	if base.B2i32(f6 == cP)|base.B2i32(aE == cP) != 0 {
		goto bn
	}
	bw = aC
bo:
	f9 = m.G1
	if f9 == 0 {
		goto bp
	}
	aF = aB
	aG = bw
bq:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aE == 1) != 0 {
		goto br
	}
	bx = aF
bs:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aE == 2) != 0 {
		goto bt
	}
bu:
	gg = m.G1
	if gg == 0 {
		goto bv
	}
bw:
	gr = m.G1
	if gr == 1 {
		g = y
		h = az
		i = c
		j = au
		k = av
		l = aw
		n = ax
		o = 5
		goto a
	}
	goto Z
bh:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aA)))
	fU = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = fT
	aC = fW
	aD = fU
	cO = fV
	goto bi
c:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bA
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = by
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = S
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	goto bw
bj:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aE = f3
	goto bk
bl:
	f5 = m.G0
	bv = f5 - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aD
	S = bv
	goto bm
bn:
	m.StepsLeft = b - 1
	f7 = Fn9280(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		by = aB
		bz = aC
		bA = 0
		goto c
	}
	bw = f7
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aB
	ga = *(*int32)(unsafe.Add(a, _consts[102]))
	aF = S + 8
	aG = ga
	goto bq
br:
	m.StepsLeft = b - 1
	gc = Fn7528(m, 2, aF, aG)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	gd = m.G1
	if gd == cQ {
		by = aF
		bz = aG
		bA = cQ
		goto c
	}
	bx = gc
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5130(m, bx)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		by = bx
		bz = aG
		bA = 2
		goto c
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gu = m.G1
	if gu == 2 {
		goto bx
	}
	aM = z
by:
	gB = m.G1
	gC = m.G1
	if gC == 2 {
		goto bz
	}
	cR = 0
bA:
	if base.B2i32(gB == 0)|base.B2i32(cR == 0) != 0 {
		goto bB
	}
	cS = aM
bC:
	gL = m.G1
	if gL == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gW = m.G1
	if gW == 1 {
		g = z
		h = bB
		i = c
		j = aI
		k = aJ
		l = aK
		n = aL
		o = 6
		goto a
	}
	bC = cU
	goto ad
bx:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	aM = gA
	goto by
bE:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cT
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = aM
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cT
	cU = 0
	goto m
bz:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	cR = gI
	goto bA
bB:
	m.StepsLeft = b - 1
	gJ = Fn9571(m, aM)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bE
	}
	cS = gJ
	goto bC
bD:
	cU = cS
	goto m
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	aN = c + 16
	goto af
ag:
	cV = 0
	gZ = m.G1
	if gZ == 2 {
		goto bF
	}
	aP = z
	aQ = 16996737
	aR = aN
	cW = cV
bG:
	g8 = m.G1
	if g8 == 2 {
		goto bH
	}
	aS = cV
bI:
	hf = m.G1
	if hf == 0 {
		goto bJ
	}
	T = cW
bK:
	hh = m.G1
	cX = 0
	if base.B2i32(hh == cX)|base.B2i32(aS == cX) != 0 {
		goto bL
	}
	bE = aQ
bM:
	hk = m.G1
	if hk == 0 {
		goto bN
	}
	aT = aP
	aU = bE
bO:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(aS == 1) != 0 {
		goto bP
	}
	bF = aT
bQ:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(aS == 2) != 0 {
		goto bR
	}
bS:
	hs = m.G1
	if hs == 0 {
		goto bT
	}
bU:
	hC = m.G1
	if hC == 1 {
		g = z
		h = aN
		i = c
		j = aI
		k = aJ
		l = aK
		n = aL
		o = 7
		goto a
	}
	goto ah
bF:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 16
	g3 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = g4
	aQ = g7
	aR = g5
	cW = g6
	goto bG
d:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bI
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = T
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 16
	goto bU
bH:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	aS = he
	goto bI
bJ:
	hg = m.G0
	bD = hg - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aR
	T = bD
	goto bK
bL:
	m.StepsLeft = b - 1
	hi = Fn9280(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bG = aP
		bH = aQ
		bI = 0
		goto d
	}
	bE = hi
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bE
	m.StepsLeft = b - 1
	hl = Fn4982(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hl
	hm = *(*int32)(unsafe.Add(a, _consts[102]))
	aT = T + 8
	aU = hm
	goto bO
bP:
	m.StepsLeft = b - 1
	ho = Fn7528(m, 2, aT, aU)
	a = m.M
	b = m.StepsLeft
	cY = 1
	hp = m.G1
	if hp == cY {
		bG = aT
		bH = aU
		bI = cY
		goto d
	}
	bF = ho
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5130(m, bF)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		bG = bF
		bH = aU
		bI = 2
		goto d
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	A = 0
	hF = m.G1
	if hF == 2 {
		goto bV
	}
	cZ = A
	c0 = A
	c1 = A
	bN = A
	aY = A
bW:
	hP = m.G1
	if hP == 2 {
		goto bX
	}
	aZ = A
bY:
	hW = m.G1
	if hW == 0 {
		goto bZ
	}
	V = cZ
	a0 = c0
	a1 = c1
b0:
	h0 = m.G1
	if a0 != 0 {
		goto b1
	}
	c3 = 1
b2:
	if c3 != 0 {
		goto b3
	}
	a2 = V
b4:
	h5 = m.G1
	if h5 == 0 {
		goto b5
	}
	a3 = a0
b6:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aZ == 1) != 0 {
		goto b7
	}
	W = a2
b8:
	h9 = m.G1
	if h9 == 0 {
		goto b9
	}
	bP = a3
	bQ = aY
ca:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(aZ == 2) != 0 {
		goto cb
	}
	c9 = bN
cc:
	id = m.G1
	if id == 0 {
		goto cd
	}
ce:
	da = W
cf:
	ie = m.G1
	if ie == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ip = m.G1
	if ip == 1 {
		g = aW
		h = bJ
		i = f
		j = bK
		k = aX
		l = bL
		n = bM
		o = 8
		goto a
	}
	B = db
	goto al
bV:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 20
	hJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(U)))
	hL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cZ = hK
	c0 = hO
	c1 = hL
	bN = hN
	aY = hM
	goto bW
e:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = bU
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bN
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 20
	db = 0
	goto n
bX:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	aZ = hV
	goto bY
bZ:
	hX = m.G0
	c2 = hX - 16
	m.G0 = c2
	hY = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	hZ = Fn5675(m, 24)
	a = m.M
	b = m.StepsLeft
	V = hY
	a0 = base.B2i32(hZ == 0)
	a1 = c2
	goto b0
b1:
	c3 = h0
	goto b2
b3:
	h1 = m.G1
	c4 = 0
	if base.B2i32(h1 == c4)|base.B2i32(aZ == c4) != 0 {
		goto ch
	}
	bO = V
ci:
	h4 = m.G1
	if h4 == 0 {
		da = bO
		goto cf
	}
	a2 = bO
	goto b4
ch:
	m.StepsLeft = b - 1
	h2 = Fn5522(m, V, 8199, 24)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		bR = V
		bS = a0
		bT = aY
		bU = 0
		goto e
	}
	bO = h2
	goto ci
b5:
	m.StepsLeft = b - 1
	c5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = c5
	a3 = c5
	goto b6
b7:
	m.StepsLeft = b - 1
	h7 = Fn5521(m, a3, a2, 7, 24)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	h8 = m.G1
	if h8 == c6 {
		bR = a2
		bS = a3
		bT = aY
		bU = c6
		goto e
	}
	W = h7
	goto b8
b9:
	c7 = W + 20
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = W + 12
	*(*int64)(unsafe.Add(a, uint32(c8))) = 0
	bP = c7
	bQ = c8
	goto ca
cb:
	m.StepsLeft = b - 1
	ib = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		bR = W
		bS = bP
		bT = bQ
		bU = 2
		goto e
	}
	c9 = ib
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = c9
	goto ce
cg:
	m.G0 = a1 + 16
	db = da
	goto n
am:
	bV = bJ
	goto an
ao:
	dc = iq
	goto ap
aq:
	Y = aW
	dd = bV
	de = bK
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto ck
	}
	Z = dd
	a4 = de
cl:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(e == 9) != 0 {
		goto cm
	}
	df = a4
cn:
	iy = m.G1
	if iy == 0 {
		goto co
	}
cp:
	goto ar
ck:
	it = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	iu = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = iu
	a4 = it
	goto cl
cm:
	m.StepsLeft = b - 1
	iw = Fn3907(m, B, a4)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		g = Y
		h = Z
		i = f
		j = a4
		k = aX
		l = B
		n = bM
		o = 9
		goto a
	}
	df = iw
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if Z != 0 {
		Y = Z
		dd = Z
		de = df
		goto cj
	}
	goto cp
as:
	dg = *(*int32)(unsafe.Add(a, uint32(aX)))
	iA = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if iA != 0 {
		C = f
		D = B
		goto b
	}
	bW = dg + 28
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bX
	if bX == 0 {
		goto cq
	}
	aa = bX
	dh = f + 60
	di = f + 48
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if iB == 0 {
		goto cs
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = iC
	m.StepsLeft = b - 1
	Fn5720(m, aa, 16)
	a = m.M
	b = m.StepsLeft
	bY = di
ct:
	dj = bY + 12
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk != 0 {
		aa = dk
		dh = dj
		di = bY
		goto cr
	}
	iD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(bW))) = iD
	goto at
cq:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	C = f
	D = B
	goto b
cs:
	bY = aa
	goto ct
au:
	m.G0 = C - -64
	m.StepsLeft = b
	return D
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ, cK, cL, cM, e int32
	var y, d, be, bf, aG, bg, aH, cN, cO, cP, cQ, cR, cS, cT, g, cU int32
	var cV, bh, ab, s, ac, cW, cX, cY, P, aI, cZ, I, bi, c0, aJ, aK int32
	var ad, ae, aL, t, Q, c, c1, bj, aM, c2, c3, c4, c5, c6, bk, c7 int32
	var c8, af, bl, c9, da, db, dc, dd, de, df, bm, dg, bn, E, bo, dh int32
	var di, dj, bp, dk, dl, aN, dm, bq, dn, do, dp, dq, dr, ds, dt, br int32
	var du, dv, dw, bs, dx, bt, dy, ag, J, dz, ah, dA, aO, dB, dC, dD int32
	var dE, dF, bu, dG, dH, ai, bv, dI, dJ, dK, dL, dM, dN, dO, bw, dP int32
	var bx, F, by, dQ, dR, dS, bz, dT, dU, aP, dV, bA, dW, dX, dY, dZ int32
	var d0, d1, d2, bB, d3, d4, d5, bC, bD, d6, R, d7, d8, bE, aQ, aR int32
	var d9, ea, eb, bF, aj, ak, v, ec, bG, bH, ed, S, z, u, ee, bI int32
	var ef, eg, eh, aS, ei, bJ, ej, bK, h, ek, al, el, em, en, eo, ep int32
	var am, eq, er, es, et, A, K, T, bL, eu, ev, ew, ex, ey, ez, eA int32
	var aT, eB, L, eC, eD, bM, bN, bO, an, ao, eE, aU, bP, eF, bQ, eG int32
	var eH, eI, bR, eJ, bS, ap, aq, eK, eL, aV, eM, bT, eN, eO, bU, bV int32
	var bW, bX, eP, eQ, eR, eS, eT, eU, ar, eV, eW, eX, bY, eY, i, eZ int32
	var e0, e1, w, e2, bZ, aW, e3, e4, e5, e6, e7, as, e8, e9, at, B int32
	var fa, fb, fc, C, fd, aX, G, U, fe, ff, fg, fh, b0, b1, V, au int32
	var fi, fj, W, X, Y, Z, fk, av, fl, fm, fn, fo, fp, aw, fq, fr int32
	var fs, ft, N, b2, b3, b4, fu, fv, fw, fx, fy, fz, fA, aY, fB, fC int32
	var O, b5, b6, b7, fD, b8, b9, fE, fF, fG, aZ, f, a0, ax, fH, ca int32
	var fI, fJ, a1, fK, cb, cc, fL, a2, a3, fM, cd, fN, fO, fP, fQ, fR int32
	var ce, cf, cg, fS, fT, fU, fV, fW, fX, ay, fY, fZ, f0, ch, f1, ci int32
	var a4, cj, ck, cl, cm, cn, f2, aa, az, aA, aB, aC, aD, aE, f3, f4 int32
	var f5, f6, f7, f8, a5, f9, ga, gb, aF, a6, a7, gc, gd, ge, gf, gg int32
	var gh, gi, a8, gj, co, gk, gl, a9, gm, cp, gn, gp, cq, cr, gq, gr int32
	var gs, gt, gu, gv, ba, gw, gx, gy, gz, gA, bb, cs, ct, cu, cv, cw int32
	var cx, gB, gC, bc, gD, gE, gF, gG, gH, gI, gJ, gK, bd, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, cy, gT, gU, gV, gW, gX, gY, gZ, cz, g0, g1 int32
	var g2, g3, g4, g5, g6, j, k, l, n, o, p, q, r, g7, g8, g9 int32
	var ha, hb, hc, D, hd, he, hf int32
	H = 0
	cA = m.G1
	if cA == 2 {
		goto p
	}
	e = l0
	y = l1
	d = l2
	be = H
	bf = H
	aG = H
	bg = H
	aH = H
q:
	cN = m.G1
	if cN == 2 {
		goto r
	}
	g = H
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ab = be
	s = bf
	ac = bg
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	ae = y
	aL = ab
	t = aG
	Q = ac
	c = aH
w:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(g == bj) != 0 {
		goto x
	}
	bt = ae
y:
	dy = m.G1
	if dy == 0 {
		goto z
	}
	ag = bt
	J = aL
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	ah = ag
C:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	R = ah
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aR = e
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	bF = J
I:
	aj = aR
	ak = R
	v = bF
b:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	S = aj
	z = ak
	u = Q
K:
	ee = m.G1
	if S != 0 {
		goto L
	}
	bI = 1
M:
	if bI != 0 {
		goto N
	}
	bJ = S
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	h = bJ
Q:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	i = t
S:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	w = v
U:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	aW = z
W:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	e5 = m.G1
	if e5 == 0 {
		goto Z
	}
	as = aW
aa:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	at = as
	B = u
ac:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	C = at
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	G = d
	U = w
ag:
	fe = m.G1
	if fe == 0 {
		goto ah
	}
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
c:
	fh = m.G1
	if fh == 0 {
		goto ak
	}
	au = U
al:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
an:
	W = C
	X = G
	Y = au
	Z = B
d:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
	ci = h
ap:
	a4 = ci
	cj = W
	ck = X
	cl = Y
	cm = i
	cn = Z
aq:
	f2 = m.G1
	if f2 == 0 {
		goto ar
	}
	aa = a4
	az = cj
	aA = ck
	aB = cl
	aC = cm
	aD = cn
	aE = c
f:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 11) != 0 {
		goto as
	}
at:
	gA = m.G1
	if gA == 0 {
		goto au
	}
	bb = aa
	cs = az
	ct = aA
	cu = aB
	cv = aC
	cw = aD
	cx = aE
av:
	gB = m.G1
	if gB == 0 {
		goto aw
	}
	bc = bb
ax:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 12) != 0 {
		goto ay
	}
az:
	g6 = m.G1
	if g6 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = cF
	y = cM
	d = cG
	be = cH
	bf = cI
	aG = cK
	bg = cJ
	aH = cL
	goto q
a:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = r
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = q
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 32
	m.StepsLeft = b
	return 0
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	g = cT
	goto s
t:
	cV = m.G0
	bh = cV - 16
	m.G0 = bh
	ab = 1
	s = bh
	ac = base.B2i32(e <= 0)
	goto u
v:
	if ac != 0 {
		aa = e
		az = y
		aA = d
		aB = ab
		aC = aG
		aD = ac
		aE = aH
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cX
	if e != 1 {
		goto aB
	}
	P = ab
	aI = 2
aC:
	if uint32(e) <= uint32(P) {
		goto aD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(P<<2+y)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cZ
	I = P + 1
aE:
	if uint32(e) <= uint32(I) {
		goto aF
	}
	bi = I << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(bi+y)))
	aJ = bi
	aK = c0
	ad = I + 1
aG:
	if e != ad {
		aa = e
		az = y
		aA = d
		aB = aJ
		aC = aK
		aD = ad
		aE = aI
		goto f
	}
	ae = s + 8
	aL = aJ
	t = aK
	Q = ad
	c = aI
	goto w
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(y+4)))
	P = 2
	aI = cY
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 2
	I = P
	goto aE
aF:
	aJ = I
	aK = 2
	ad = I
	goto aG
x:
	aM = 0
	c2 = m.G1
	if c2 == 2 {
		goto aH
	}
	af = ae
	bl = aM
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bm = aM
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	E = bl
	bo = aM
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
aO:
	dj = m.G1
	bp = 0
	if base.B2i32(dj == bp)|base.B2i32(bm == bp) != 0 {
		goto aP
	}
	aN = E
aQ:
	dm = m.G1
	if dm == 0 {
		goto aR
	}
aS:
	bq = aN
aT:
	dn = m.G1
	if dn == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		j = e
		k = ae
		l = d
		n = aL
		o = t
		p = Q
		q = c
		r = 0
		goto a
	}
	bt = bs
	goto y
aH:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 8
	c6 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	af = c7
	bl = c8
	goto aI
aV:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(br))) = af
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = E
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	bs = 0
	goto g
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bm = df
	goto aK
aL:
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	E = bn
	bo = base.B2i32(bn == 0)
	goto aM
aN:
	if bo != 0 {
		goto h
	}
	if E&3 != 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if di&31 == 5 {
		bq = E
		goto aT
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	dk = Fn7537(m, E, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aV
	}
	aN = dk
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	goto aS
aU:
	bs = bq
	goto g
z:
	ag = base.B2i32(uint32(e) < 3)
	J = 1
	goto A
B:
	if ag != 0 {
		aj = e
		ak = ag
		v = J
		goto b
	}
	ah = s + 4
	goto C
D:
	aO = 0
	dB = m.G1
	if dB == 2 {
		goto aW
	}
	ai = ah
	bv = aO
aX:
	dI = m.G1
	if dI == 2 {
		goto aY
	}
	bw = aO
aZ:
	dP = m.G1
	if dP == 0 {
		goto a0
	}
	F = bv
	by = aO
a1:
	dQ = m.G1
	if dQ == 0 {
		goto a2
	}
a3:
	dS = m.G1
	bz = 0
	if base.B2i32(dS == bz)|base.B2i32(bw == bz) != 0 {
		goto a4
	}
	aP = F
a5:
	dV = m.G1
	if dV == 0 {
		goto a6
	}
a7:
	bA = aP
a8:
	dW = m.G1
	if dW == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = 1
	d6 = m.G1
	if d6 == bD {
		j = e
		k = ah
		l = d
		n = J
		o = t
		p = Q
		q = c
		r = bD
		goto a
	}
	R = bC
	goto E
aW:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bu)))
	dH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ai = dG
	bv = dH
	goto aX
ba:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ai
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = F
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bC = 0
	goto i
aY:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bw = dO
	goto aZ
a0:
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = bx
	by = base.B2i32(bx == 0)
	goto a1
a2:
	if by != 0 {
		goto j
	}
	if F&3 != 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if dR&31 == 5 {
		bA = F
		goto a8
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	dT = Fn7537(m, F, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto ba
	}
	aP = dT
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP
	goto a7
a9:
	bC = bA
	goto i
F:
	d8 = base.B2i32(e == 3)
	if e == 3 {
		aj = d8
		ak = R
		v = J
		goto b
	}
	bE = 0
	aQ = base.B2i32(t&1 == bE)
	if aQ != bE {
		aR = aQ
		goto G
	}
	aj = aQ
	ak = R
	v = t >> 1
	goto b
H:
	m.StepsLeft = b - 1
	ea = Fn7322(m, t)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aR
		k = R
		l = d
		n = J
		o = t
		p = Q
		q = c
		r = 2
		goto a
	}
	bF = ea
	goto I
J:
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bG == 2 {
		goto bb
	}
	bH = bG
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(s)+8))
	S = base.B2i32(c != 2)
	z = bH
	u = ed
	goto K
bb:
	bH = 10
	goto bc
L:
	bI = ee
	goto M
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 3) != 0 {
		goto bd
	}
	aS = S
be:
	ei = m.G1
	if ei == 0 {
		a4 = aS
		cj = z
		ck = d
		cl = v
		cm = t
		cn = u
		goto aq
	}
	bJ = aS
	goto O
bd:
	m.StepsLeft = b - 1
	eg = Fn10952(m, d, u, 0, z, v)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = S
		k = z
		l = d
		n = v
		o = t
		p = u
		q = c
		r = 3
		goto a
	}
	aS = eg
	goto be
P:
	bK = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bK
	h = bK
	goto Q
R:
	al = 0
	el = m.G1
	if el == 2 {
		goto bf
	}
	A = c
	K = 19465856
	T = al
	bL = al
bg:
	eu = m.G1
	if eu == 2 {
		goto bh
	}
	aT = al
bi:
	eB = m.G1
	if eB != 0 {
		goto bj
	}
	L = base.B2i32(A == 0)
bk:
	eC = m.G1
	if eC == 0 {
		goto bl
	}
	bO = al
	an = T
	ao = L
bm:
	eE = m.G1
	if eE == 0 {
		goto bn
	}
bo:
	eF = m.G1
	bQ = 0
	if base.B2i32(eF == bQ)|base.B2i32(aT == bQ) != 0 {
		goto bp
	}
bq:
	eH = m.G1
	if eH == 0 {
		goto br
	}
bs:
	eI = m.G1
	if eI == 0 {
		goto bt
	}
	ap = an
	aq = ao
e:
	eK = m.G1
	if eK == 0 {
		goto bu
	}
	aV = K
bv:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aT == 1) != 0 {
		goto bw
	}
bx:
	eO = m.G1
	if eO == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eY = m.G1
	if eY == 1 {
		j = h
		k = z
		l = d
		n = v
		o = t
		p = u
		q = c
		r = 4
		goto a
	}
	i = bY
	goto S
bf:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	er = *(*int32)(unsafe.Add(a, uint32(am)+4))
	es = *(*int32)(unsafe.Add(a, uint32(am)+8))
	et = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = eq
	K = er
	T = et
	bL = es
	goto bg
l:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bX
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = A
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bV
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	bY = 0
	goto k
bh:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aT = eA
	goto bi
bj:
	L = bL
	goto bk
bl:
	if L != 0 {
		ap = T
		aq = L
		goto e
	}
	if A&3 != 0 {
		ap = T
		aq = L
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if eD&31 != 12 {
		ap = T
		aq = L
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bN = bM & -2
	bO = bN
	an = bM
	ao = bN
	goto bm
bn:
	aU = bO
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == aU {
		goto bs
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aU+52)))
	if bP != 0 {
		aU = bP
		goto bz
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4999(m, ao, K)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bU = K
		bV = an
		bW = ao
		bX = 0
		goto l
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bR = A + 20
	if an&1 != 0 {
		goto bA
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eJ
bB:
	bY = bS
	goto k
bA:
	bS = bR
	goto bB
bu:
	eL = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = eL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5000(m, A, aV)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eN = m.G1
	if eN == bT {
		bU = aV
		bV = ap
		bW = aq
		bX = bT
		goto l
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	e0 = Fn10953(m, u, z, v, i)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		j = h
		k = z
		l = d
		n = v
		o = i
		p = u
		q = c
		r = 5
		goto a
	}
	w = e0
	goto U
V:
	bZ = base.B2i32(w == 0)
	if w == 0 {
		bb = h
		cs = bZ
		ct = d
		cu = w
		cv = i
		cw = u
		cx = c
		goto av
	}
	aW = bZ
	goto W
X:
	m.StepsLeft = b - 1
	Fn10954(m, h, w, 0, i)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = h
		k = aW
		l = d
		n = w
		o = i
		p = u
		q = c
		r = 6
		goto a
	}
	goto Y
Z:
	e6 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	as = base.B2i32(e7 == 0)
	goto aa
ab:
	if as != 0 {
		W = as
		X = d
		Y = w
		Z = u
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	at = e9
	B = i + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	fb = Fn10955(m, h, at, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		j = h
		k = at
		l = d
		n = w
		o = i
		p = B
		q = c
		r = 7
		goto a
	}
	C = fb
	goto ae
af:
	aX = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	G = base.B2i32(aX == 0)
	U = aX
	goto ag
ah:
	if G != 0 {
		goto c
	}
	if U&3 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5526(m, c, U)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = h
		k = C
		l = G
		n = U
		o = i
		p = B
		q = c
		r = 8
		goto a
	}
	goto c
ak:
	b0 = 8
	b1 = *(*int32)(unsafe.Add(a, uint32(C+b0)))
	*(*int32)(unsafe.Add(a, uint32(i+b0))) = b1
	V = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if V == 0 {
		W = C
		X = G
		Y = V
		Z = B
		goto d
	}
	if V&3 != 0 {
		W = C
		X = G
		Y = V
		Z = B
		goto d
	}
	au = V
	goto al
am:
	m.StepsLeft = b - 1
	Fn5526(m, c, au)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		j = h
		k = C
		l = G
		n = au
		o = i
		p = B
		q = c
		r = 9
		goto a
	}
	goto an
ao:
	av = 0
	fl = m.G1
	if fl == 2 {
		goto bC
	}
	N = h
	b2 = av
	b3 = av
	b4 = av
bD:
	fu = m.G1
	if fu == 2 {
		goto bE
	}
	aY = av
bF:
	fB = m.G1
	if fB == 0 {
		goto bG
	}
	f = b2
	a0 = b3
	ax = b4
bH:
	fH = m.G1
	ca = 0
	if base.B2i32(fH == ca)|base.B2i32(aY == ca) != 0 {
		goto bI
	}
	a1 = a0
bJ:
	fK = m.G1
	if fK == 0 {
		goto bK
	}
	a2 = N
	a3 = a1
bL:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aY == 1) != 0 {
		goto bM
	}
bN:
	fO = m.G1
	if fO == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f1 = m.G1
	if f1 == 1 {
		j = h
		k = W
		l = X
		n = Y
		o = i
		p = Z
		q = c
		r = 10
		goto a
	}
	ci = ch
	goto ap
bC:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(aw)))
	fr = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	N = fq
	b2 = ft
	b3 = fs
	b4 = fr
	goto bD
n:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cg
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 16
	ch = 0
	goto m
bE:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aY = fA
	goto bF
bG:
	fC = m.G0
	O = fC + -64
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 10
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = b5
	b6 = 12
	b7 = N + b6
	fD = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = fD
	b8 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	fE = *(*int32)(unsafe.Add(a, uint32(b9+44)))
	fF = *(*int32)(unsafe.Add(a, uint32(b8+b6)))
	if fE == fF {
		goto bP
	}
	aZ = b5
bQ:
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = aZ
	f = O
	a0 = aZ
	ax = b7
	goto bH
bP:
	fG = *(*int32)(unsafe.Add(a, uint32(b9+48)))
	aZ = fG
	goto bQ
bI:
	m.StepsLeft = b - 1
	fI = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ce = N
		cf = a0
		cg = 0
		goto n
	}
	a1 = fI
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	cb = f + 40
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cb
	*(*int32)(unsafe.Add(a, uint32(ax))) = cb
	cc = f + 8
	m.StepsLeft = b - 1
	Fn12262(m, cc, 4908, 4909, f+28)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a2 = cc
	a3 = fL
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn12263(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fN = m.G1
	if fN == cd {
		ce = a2
		cf = a3
		cg = cd
		goto n
	}
	goto bN
bO:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = b - 1
	Fn5623(m, fR)
	a = m.M
	b = m.StepsLeft
	m.G0 = f - -64
	ch = fQ
	goto m
ar:
	m.G0 = s + 16
	m.StepsLeft = b
	return a4
as:
	f4 = m.G1
	if f4 == 2 {
		goto bR
	}
	aF = aa
	a6 = 1
	a7 = 4
bS:
	gc = m.G1
	if gc == 2 {
		goto bT
	}
	a8 = 0
bU:
	gj = m.G1
	co = 0
	if base.B2i32(gj == co)|base.B2i32(a8 == co) != 0 {
		goto bV
	}
	a9 = aF
bW:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(a8 == 1) != 0 {
		goto bX
	}
bY:
	gp = m.G1
	if gp == 0 {
		goto bZ
	}
b0:
	gz = m.G1
	if gz == 1 {
		j = aa
		k = az
		l = aA
		n = aB
		o = aC
		p = aD
		q = aE
		r = 11
		goto a
	}
	goto at
bR:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ga = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	aF = f9
	a6 = ga
	a7 = gb
	goto bS
o:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cr
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cq
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	goto b0
bT:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	a8 = gi
	goto bU
bV:
	m.StepsLeft = b - 1
	gk = Fn10703(m, aF, a6, a7)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		cq = aF
		cr = 0
		goto o
	}
	a9 = gk
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5130(m, a9)
	a = m.M
	b = m.StepsLeft
	cp = 1
	gn = m.G1
	if gn == cp {
		cq = a9
		cr = cp
		goto o
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gC = *(*int32)(unsafe.Add(a, uint32(bb+76)))
	bc = gC
	goto ax
ay:
	gE = m.G1
	if gE == 2 {
		goto b1
	}
	bd = bc
b2:
	gL = m.G1
	gM = m.G1
	if gM == 2 {
		goto b3
	}
	cy = 0
b4:
	if base.B2i32(gL == 0)|base.B2i32(cy == 0) != 0 {
		goto b5
	}
b6:
	gU = m.G1
	if gU == 0 {
		goto b7
	}
b8:
	g5 = m.G1
	if g5 == 1 {
		j = bc
		k = cs
		l = ct
		n = cu
		o = cv
		p = cw
		q = cx
		r = 12
		goto a
	}
	goto az
b1:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	bd = gK
	goto b2
b9:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + cz
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = bd
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + cz
	goto b8
b3:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	cy = gS
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5154(m, bd, 6, 10)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto b9
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, cx, cy, cz, cA, cB, q, cC, cD, cE, cF, cG, cH, cI, cJ, av int32
	var V, aw, ax, H, r, bo, x, cK, cL, cM, cN, cO, cP, cQ, d, cR int32
	var cS, I, W, v, cT, bp, X, cU, cV, cW, cX, cY, J, cZ, c0, c1 int32
	var c2, c3, ay, Y, bq, az, br, c4, c5, c6, c7, c8, c9, da, aA, db int32
	var bs, aB, aC, aD, dc, bt, dd, de, C, df, bu, dg, dh, bv, aE, di int32
	var bw, dj, dk, bx, by, bz, dl, dm, dn, do, dp, dq, K, dr, ds, dt int32
	var bA, du, s, dv, Z, dw, L, dx, bB, dy, aF, dz, dA, aG, dB, aH int32
	var dC, dD, bC, dE, dF, dG, dH, dI, aa, dJ, dK, dL, dM, aI, aJ, N int32
	var bD, dN, dO, dP, dQ, dR, dS, dT, bE, dU, dV, aK, aL, dW, bF, dX int32
	var dY, bG, dZ, d0, d1, d2, d3, d4, d5, ab, d6, d7, d8, bH, d9, bI int32
	var ac, ea, bJ, eb, ec, bK, ed, ee, ad, ef, bL, eg, eh, ei, ej, ek int32
	var aM, el, em, en, aN, aO, bM, eo, ep, eq, er, es, et, eu, aP, ev int32
	var ew, O, ex, ae, af, ey, bN, ez, eA, bO, eB, ag, eC, aQ, eD, eE int32
	var bP, eF, bQ, bR, eG, eH, eI, eJ, eK, eL, aR, eM, eN, eO, bS, eP int32
	var o, eQ, aS, bT, eR, bU, eS, ah, D, e, E, eT, ai, eU, eV, eW int32
	var bV, bW, P, aT, aU, bX, F, y, aV, aW, eX, eY, eZ, e0, e1, e2 int32
	var bY, e3, e4, aj, aX, e5, e6, e7, e8, e9, fa, fb, fc, bZ, fd, fe int32
	var b0, ff, fg, fh, fi, fj, fk, fl, b1, fm, fn, fo, b2, fp, c, fq int32
	var fr, ak, fs, ft, fu, b3, fv, b4, al, fw, fx, fy, aY, fz, b5, fA int32
	var fB, b6, z, G, aZ, fC, b7, fD, fE, b8, fF, a0, am, fG, a1, Q int32
	var fH, a2, b9, fI, fJ, a3, ca, fK, fL, a4, cb, fM, fN, cc, an, fO int32
	var a5, cd, ao, fP, a6, fQ, fR, fS, fT, fU, a7, fV, fW, fX, a8, w int32
	var ce, fY, fZ, f0, f1, f2, f3, f4, a9, f5, f6, ba, cf, ap, f7, f8 int32
	var f9, cg, ga, gb, bb, gc, aq, gd, ge, ch, gf, ci, gg, cj, ck, gh int32
	var gi, gj, gk, gl, gm, bc, gn, gp, gq, cl, gr, bd, gs, cm, gt, gu int32
	var be, gv, cn, bf, co, cp, gw, bg, gx, gy, cq, gz, gA, cr, R, S int32
	var T, U, gB, gC, gD, gE, gF, gG, ar, gH, gI, gJ, gK, as, bh, bi int32
	var bj, gL, gM, gN, gO, gP, gQ, gR, bk, gS, cs, gT, gU, bl, gV, ct int32
	var gW, gX, cu, cv, gY, gZ, g0, g1, g2, g3, at, g4, g5, g6, g7, g8 int32
	var f, g, h, i, j, k, g9, ha, hb, hc, hd, he, t, hf, hg, hh int32
	var cw, hi, hj, A, B, bm, bn, p, u, l, n int64
	au = 0
	cw = 0
	cx = m.G1
	if cx == 2 {
		goto p
	}
	av = l0
	V = l1
	aw = l2
	ax = l3
	H = l4
	r = l5
	bo = au
	x = au
	A = cw
	B = cw
q:
	cK = m.G1
	if cK == 2 {
		goto r
	}
	d = au
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	W = ax
	v = bo
u:
	cT = m.G1
	bp = 0
	if base.B2i32(cT == bp)|base.B2i32(d == bp) != 0 {
		goto v
	}
	s = W
w:
	dv = m.G1
	if dv != 0 {
		goto x
	}
	Z = base.B2i32(H == r)
y:
	dw = m.G1
	if dw == 0 {
		goto z
	}
	L = Z
A:
	dx = m.G1
	if L != 0 {
		goto B
	}
	bB = 1
C:
	if bB != 0 {
		goto D
	}
	aH = L
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
G:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	bI = aH
I:
	ac = bI
c:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	bK = ac
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ad = bK
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	o = r
O:
	eQ = m.G1
	if eQ == 0 {
		goto P
	}
	ah = s
	D = ad
	e = v
	E = x
	p = A
	u = B
Q:
	eT = m.G1
	if eT == 0 {
		goto R
	}
	F = ah
	y = D
	aV = e
	aW = E
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	c = aV
U:
	fq = m.G1
	if fq == 0 {
		goto V
	}
	ak = aW
W:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	b3 = ak
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	al = b3
aa:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
	aY = al
ac:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
	b6 = aY
ae:
	z = F
	G = y
	aZ = b6
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
	b8 = aZ
ah:
	fF = m.G1
	if fF == 0 {
		goto ai
	}
	ao = b8
aj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
	bd = ao
al:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
	be = bd
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	co = z
	cp = G
ap:
	gw = m.G1
	if gw == 0 {
		goto aq
	}
	cr = co
ar:
	R = cr
	S = cp
	T = c
	U = be
b:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 12) != 0 {
		goto as
	}
at:
	g8 = m.G1
	if g8 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 48
	cB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+28))
	hi = *(*int64)(unsafe.Add(a, uint32(q)+32))
	hj = *(*int64)(unsafe.Add(a, uint32(q)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = cC
	V = cJ
	aw = cD
	ax = cE
	H = cF
	r = cG
	bo = cH
	x = cI
	A = hi
	B = hj
	goto q
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = k
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = n
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 48
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	d = cQ
	goto s
t:
	cS = m.G0
	I = cS - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = H
	W = I + 16
	v = I
	goto u
v:
	X = 0
	cU = m.G1
	if cU == 2 {
		goto av
	}
	ay = 16906713
	Y = W
	bq = X
	az = X
	br = X
aw:
	c4 = m.G1
	if c4 == 2 {
		goto ax
	}
	aA = X
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	aC = bq
	aD = br
aA:
	dc = m.G1
	bt = 0
	if base.B2i32(dc == bt)|base.B2i32(aA == bt) != 0 {
		goto aB
	}
	C = aC
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
	aE = az
aE:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(aA == 1) != 0 {
		goto aF
	}
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		f = W
		g = H
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 0
		goto a
	}
	s = bA
	goto w
av:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ay = cZ
	Y = c3
	bq = c0
	az = c1
	br = c2
	goto aw
e:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bz
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aD
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	bA = 0
	goto d
ax:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aA = da
	goto ay
az:
	bs = m.G0
	aB = bs - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = Y
	aC = bs
	aD = aB
	goto aA
aB:
	m.StepsLeft = b - 1
	dd = Fn9426(m, 120)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bx = aC
		by = az
		bz = 0
		goto e
	}
	C = dd
	goto aC
aD:
	bu = C + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if dg&32 != 0 {
		goto aI
	}
	bv = bu
aJ:
	aE = bv
	goto aE
aI:
	dh = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dh
	goto aJ
aF:
	m.StepsLeft = b - 1
	Fn9277(m, C, aE, ay, Y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dj = m.G1
	if dj == bw {
		bx = C
		by = aE
		bz = bw
		goto e
	}
	goto aG
aH:
	m.G0 = aD + 16
	bA = C
	goto d
x:
	Z = H
	goto y
z:
	if Z != 0 {
		ac = Z
		goto c
	}
	L = base.B2i32(r != -1)
	goto A
B:
	bB = dx
	goto C
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto aK
	}
	aG = L
aL:
	dB = m.G1
	if dB == 0 {
		ac = aG
		goto c
	}
	aH = aG
	goto E
aK:
	aF = 1
	m.StepsLeft = b - 1
	dz = Fn9433(m, s, 16959428, aF)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == aF {
		f = s
		g = L
		h = r
		i = v
		j = x
		l = A
		n = B
		k = aF
		goto a
	}
	aG = dz
	goto aL
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	goto G
H:
	bC = 0
	dE = m.G1
	if dE == 2 {
		goto aM
	}
	aI = s
	aJ = 16905509
	N = v
	bD = bC
aN:
	dN = m.G1
	if dN == 2 {
		goto aO
	}
	bE = bC
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aL = bD
aR:
	dW = m.G1
	bF = 0
	if base.B2i32(dW == bF)|base.B2i32(bE == bF) != 0 {
		goto aS
	}
	bG = N
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d9 = m.G1
	if d9 == 1 {
		f = s
		g = aH
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 2
		goto a
	}
	bI = bH
	goto I
aM:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aI = dJ
	aJ = dK
	N = dL
	bD = dM
	goto aN
aV:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bH = 0
	goto f
aO:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bE = dT
	goto aP
aQ:
	dV = m.G0
	aK = dV - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = N
	aL = aK
	goto aR
aS:
	m.StepsLeft = b - 1
	dX = Fn9272(m, aI, aJ, N)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aV
	}
	bG = dX
	goto aT
aU:
	m.G0 = aL + 16
	bH = bG
	goto f
J:
	bJ = 1
	m.StepsLeft = b - 1
	eb = Fn9433(m, s, 16977507, bJ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bJ {
		f = s
		g = ac
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 3
		goto a
	}
	bK = eb
	goto K
L:
	ee = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = ee
	goto M
N:
	bL = 0
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	aN = ad
	aO = s
	bM = bL
aX:
	eo = m.G1
	if eo == 2 {
		goto aY
	}
	aP = bL
aZ:
	ev = m.G1
	if ev == 0 {
		goto a0
	}
	ae = aO
	af = bM
a1:
	ey = m.G1
	bN = 0
	if base.B2i32(ey == bN)|base.B2i32(aP == bN) != 0 {
		goto a2
	}
	bO = ae
a3:
	eB = m.G1
	if eB != 0 {
		goto a4
	}
	ag = af + 8
a5:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aP == 1) != 0 {
		goto a6
	}
	bP = ag
a7:
	eF = m.G1
	if eF == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eP = m.G1
	if eP == 1 {
		f = s
		g = ad
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 4
		goto a
	}
	o = bS
	goto O
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	em = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	en = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = el
	aO = en
	bM = em
	goto aX
h:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bR
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = af
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	bS = 0
	goto g
aY:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aP = eu
	goto aZ
a0:
	ew = m.G0
	O = ew - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aO
	m.StepsLeft = b - 1
	ex = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ex
	ae = O + 8
	af = O
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn9482(m, ae)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bQ = ae
		bR = 0
		goto h
	}
	bO = ez
	goto a3
a4:
	ag = bO
	goto a5
a6:
	aQ = 1
	m.StepsLeft = b - 1
	eD = Fn7528(m, aQ, ag, aN)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == aQ {
		bQ = ag
		bR = aQ
		goto h
	}
	bP = eD
	goto a7
a8:
	m.G0 = af + 16
	bS = bP
	goto g
P:
	aS = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bm = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	bT = base.I32_wrap_i64(bm)
	bn = bm & 1
	eR = base.B2i32(bn == 0)
	if bn == 0 {
		goto a9
	}
	bU = aS + 17
ba:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	ah = aS
	D = base.B2i32(eS&16 == 0)
	e = bT
	E = eR
	p = bm
	u = bn
	goto Q
a9:
	bU = bT
	goto ba
R:
	if D != 0 {
		R = ah
		S = D
		T = e
		U = E
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if u == 0 {
		goto bb
	}
	bW = 2
	P = int32(uint32(e)>>1) & 127
	aT = E
	aU = int32(uint32(e)>>22)&1020 + ai + base.I32_wrap_i64(int64(uint64(p)>>56))<<(uint(bW)%32) + base.I32_wrap_i64(int64(uint64(p)>>32))&255<<(uint(bW)%32) + int32(uint32(e)>>8)&4
bc:
	bX = base.B2i32(P <= 0)
	if P <= 0 {
		R = aU
		S = P
		T = bX
		U = aT
		goto b
	}
	F = aU
	y = P
	aV = bX
	aW = aT
	goto S
bb:
	if e == -24 {
		R = ai
		S = D
		T = e
		U = E
		goto b
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eU&48 == 0 {
		R = ai
		S = D
		T = e
		U = E
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eW = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	P = eV
	aT = bV
	aU = (eW-bV)<<2 + ai
	goto bc
T:
	eY = m.G1
	if eY == 2 {
		goto bd
	}
	aj = o
	aX = 3601
be:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bf
	}
	bZ = 0
bg:
	if base.B2i32(e5 == 0)|base.B2i32(bZ == 0) != 0 {
		goto bh
	}
	b0 = aj
bi:
	ff = m.G1
	if ff == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fp = m.G1
	if fp == 1 {
		f = F
		g = y
		h = o
		i = aV
		j = aW
		l = p
		n = u
		k = 5
		goto a
	}
	c = b2
	goto U
bd:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aj = e3
	aX = e4
	goto be
bk:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aj
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aX
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	b2 = 0
	goto i
bf:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bZ = fc
	goto bg
bh:
	m.StepsLeft = b - 1
	fd = Fn10545(m, aj, aX, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bk
	}
	b0 = fd
	goto bi
bj:
	b2 = b0
	goto i
V:
	fr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ak = fr - 1
	goto W
X:
	m.StepsLeft = b - 1
	ft = Fn9391(m, c, ak)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = F
		g = y
		h = o
		i = c
		j = ak
		l = p
		n = u
		k = 6
		goto a
	}
	b3 = ft
	goto Y
Z:
	if y == 1 {
		goto bl
	}
	b4 = 19
bm:
	al = b4
	goto aa
bl:
	b4 = 18
	goto bm
ab:
	m.StepsLeft = b - 1
	fx = Fn9433(m, c, 19480736, al)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		f = F
		g = y
		h = o
		i = c
		j = al
		l = p
		n = u
		k = 7
		goto a
	}
	aY = fx
	goto ac
ad:
	b5 = 1
	m.StepsLeft = b - 1
	fA = Fn9433(m, c, 16946495, b5)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == b5 {
		f = F
		g = y
		h = o
		i = c
		j = aY
		l = p
		n = u
		k = 8
		goto a
	}
	b6 = fA
	goto ae
ag:
	b7 = 1
	m.StepsLeft = b - 1
	fD = Fn9433(m, c, 16994912, b7)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == b7 {
		f = z
		g = G
		h = o
		i = c
		j = aZ
		l = p
		n = u
		k = 9
		goto a
	}
	b8 = fD
	goto ah
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	am = 0
	fG = m.G0
	a1 = fG - 16
	if 174 < uint32(a0) {
		goto bn
	}
	Q = a0
bo:
	if Q == 0 {
		a5 = am
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fH) <= uint32(Q) {
		a5 = am
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a2
	b9 = a2 + 20
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a2+16))))
	if fI&1 == 0 {
		goto bp
	}
	a3 = b9
bq:
	ca = int32(uint32(Q) >> 9)
	fK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fK) <= uint32(ca) {
		an = am
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(fL+ca<<2)))
	if a4 == 0 {
		an = am
		goto k
	}
	cb = a4 + 20
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a4+16))))
	if fM&1 == 0 {
		goto br
	}
	cc = cb
bs:
	an = cc + Q&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a1 + 12
	if an == 0 {
		goto bt
	}
	fO = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a5 = fO
j:
	cd = a5
bu:
	ao = cd
	goto aj
bn:
	Q = int32(uint32(a0) >> 4)
	goto bo
bp:
	fJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	a3 = fJ
	goto bq
br:
	fN = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = fN
	goto bs
bt:
	cd = 0
	goto bu
ak:
	a6 = 0
	fQ = m.G1
	if fQ == 2 {
		goto bv
	}
	a8 = c
	w = ao
	ce = a6
bw:
	fY = m.G1
	if fY == 2 {
		goto bx
	}
	a9 = a6
by:
	f5 = m.G1
	if f5 == 0 {
		goto bz
	}
	cf = a6
	ap = ce
bA:
	f7 = m.G1
	if f7 == 0 {
		goto bB
	}
bC:
	f9 = m.G1
	cg = 0
	if base.B2i32(f9 == cg)|base.B2i32(a9 == cg) != 0 {
		goto bD
	}
	bb = w
bE:
	gc = m.G1
	if gc == 0 {
		goto bF
	}
bG:
	aq = bb
bH:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a9 == 1) != 0 {
		goto bI
	}
	ci = aq
bJ:
	gg = m.G1
	if gg == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gr = m.G1
	if gr == 1 {
		f = z
		g = G
		h = o
		i = c
		j = ao
		l = p
		n = u
		k = 10
		goto a
	}
	bd = cl
	goto al
bv:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a7)))
	fW = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = fV
	w = fW
	ce = fX
	goto bw
m:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ck
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ap
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 12
	cl = 0
	goto l
bx:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a9 = f4
	goto by
bz:
	f6 = m.G0
	ba = f6 - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = w
	cf = base.B2i32(w == 0)
	ap = ba
	goto bA
bB:
	if cf != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if f8&31 == 5 {
		aq = w
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	ga = Fn7537(m, w, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		cj = w
		ck = 0
		goto m
	}
	bb = ga
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bb
	goto bG
bI:
	m.StepsLeft = b - 1
	ge = Fn9521(m, a8, aq)
	a = m.M
	b = m.StepsLeft
	ch = 1
	gf = m.G1
	if gf == ch {
		cj = aq
		ck = ch
		goto m
	}
	ci = ge
	goto bJ
bK:
	m.G0 = ap + 16
	cl = ci
	goto l
am:
	cm = 1
	m.StepsLeft = b - 1
	gt = Fn9433(m, c, 16959392, cm)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cm {
		f = z
		g = G
		h = o
		i = c
		j = bd
		l = p
		n = u
		k = 11
		goto a
	}
	be = gt
	goto an
ao:
	cn = z + 4
	bf = G - 1
	if bf != 0 {
		z = cn
		G = bf
		aZ = be
		goto af
	}
	co = cn
	cp = bf
	goto ap
aq:
	bg = c + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gx&32 != 0 {
		goto bL
	}
	cq = bg
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gA = 41
	*(*uint8)(unsafe.Add(a, uint32(cq+gz-1))) = uint8(gA)
	cr = bg
	goto ar
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	cq = gy
	goto bM
as:
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	as = av
	bh = V
	bi = aw
	bj = o
bO:
	gL = m.G1
	if gL == 2 {
		goto bP
	}
	bk = 0
bQ:
	gS = m.G1
	cs = 0
	if base.B2i32(gS == cs)|base.B2i32(bk == cs) != 0 {
		goto bR
	}
	bl = as
bS:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bk == 1) != 0 {
		goto bT
	}
bU:
	gX = m.G1
	if gX == 0 {
		goto bV
	}
bW:
	g7 = m.G1
	if g7 == 1 {
		f = R
		g = S
		h = o
		i = T
		j = U
		l = p
		n = u
		k = 12
		goto a
	}
	goto at
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ar)))
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = gH
	bh = gI
	bi = gJ
	bj = gK
	goto bO
o:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cv
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 16
	goto bW
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bk = gR
	goto bQ
bR:
	m.StepsLeft = b - 1
	gT = Fn11165(m, as, bh, bi, bj)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		cu = as
		cv = 0
		goto o
	}
	bl = gT
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5130(m, bl)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gW = m.G1
	if gW == ct {
		cu = bl
		cv = ct
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12025(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, bK, bL, bM, bN, bO, e, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, c, x, aQ, aR, y, z, A, B, C, D, bZ, b0, b1, b2, b3 int32
	var b4, b5, k, b6, b7, aS, b8, b, l, b9, ca, aT, aj, cb, cc, ak int32
	var cd, al, ce, aU, cf, cg, aV, aW, ch, aX, aY, ci, aZ, a0, a1, cj int32
	var a2, ck, a3, a4, cl, N, O, P, H, Q, I, J, K, cm, a5, am int32
	var cn, co, cp, cq, cr, i, cs, ct, cu, cv, cw, cx, cy, cz, cA, R int32
	var an, ao, ap, aq, ar, as, at, a6, cB, cC, cD, cE, cF, cG, cH, a7 int32
	var cI, a8, n, a9, cJ, cK, au, ba, bb, S, cL, bc, cM, cN, bd, f int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, j, cW, cX, cY, be, cZ, E, c0 int32
	var c1, c2, T, F, U, c3, bf, c4, c5, c6, c7, c8, av, c9, da, db int32
	var V, L, W, dc, dd, de, df, dg, dh, di, bg, dj, dk, bh, dl, bi int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, aw, dv, dw, dx, dy, dz, bj int32
	var dA, bk, bl, bm, dB, ax, ay, bn, bo, bp, bq, br, az, bs, dC, dD int32
	var aA, aB, aC, aD, aE, aF, aG, aH, dE, X, dF, dG, dH, aI, dI, bt int32
	var bu, bv, bw, bx, aJ, aK, aL, dJ, by, bz, dK, dL, Y, Z, aa, ab int32
	var ac, dM, dN, dO, dP, dQ, ad, dR, ae, dS, dT, dU, dV, dW, aM, dX int32
	var dY, dZ, af, bA, bB, d0, d1, d2, d3, d4, d5, d6, bC, d7, d8, G int32
	var bD, d9, bE, ea, ag, aN, ah, eb, bF, aO, ec, ed, bG, ee, ef, eg int32
	var eh, ei, ej, ek, aP, el, em, en, bH, eo, bI, ai, ep, o, p, q int32
	var r, s, t, u, v, w, eq, er, es, et, eu, ev, g, ew, ex, ey int32
	var bJ, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	_ = cj
	h = 0
	bK = m.G1
	if bK == 2 {
		goto h
	}
	c = l0
	x = l1
	aQ = h
	aR = h
	y = h
	z = h
	A = h
	B = h
	C = h
	D = h
i:
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	k = h
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	b = aQ
	l = aR
m:
	b9 = m.G1
	if b9 == 0 {
		goto n
	}
o:
	ca = m.G1
	aT = 0
	if base.B2i32(ca == aT)|base.B2i32(k == aT) != 0 {
		goto p
	}
	ak = x
q:
	cd = m.G1
	if cd == 0 {
		ai = ak
		goto b
	}
	al = ak
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	N = al
	O = l
	P = y
	H = z
	Q = A
	I = B
	J = C
	K = D
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	E = N
x:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	T = O
	F = P
	U = Q
z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	aA = E
	aB = T
	aC = F
	aD = H
	aE = U
	aF = I
	aG = J
	aH = K
D:
	dE = m.G1
	if dE != 0 {
		goto E
	}
	X = (aA + 1) & 65535
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
	aI = X
H:
	dI = m.G1
	if dI == 0 {
		ai = aI
		goto b
	}
	bt = aI
	bu = aB
	bv = aC
	bw = aD
	bx = aE
	aJ = aF
	aK = aG
	aL = aH
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	Y = bt
	Z = bu
	aa = bv
	ab = bw
	ac = bx
K:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 5) != 0 {
		goto L
	}
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	ad = Y
O:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 6) != 0 {
		goto P
	}
	bI = ad
Q:
	ai = bI
b:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 40
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bP
	x = bY
	aQ = bQ
	aR = bR
	y = bS
	z = bT
	A = bU
	B = bV
	C = bW
	D = bX
	goto i
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = w
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 40
	m.StepsLeft = d
	return 0
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	k = b5
	goto k
l:
	b7 = m.G0
	aS = b7 - 80
	m.G0 = aS
	b8 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	b = aS
	l = b8 - 6
	goto m
n:
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 39, 63, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118:
		al = x
		goto r
	default:
		bt = x
		bu = l
		bv = y
		bw = z
		bx = A
		aJ = B
		aK = C
		aL = D
		goto I
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	case 150:
		aA = x
		aB = l
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		goto D
	}
	goto o
p:
	aj = 0
	m.StepsLeft = d - 1
	cb = Fn12034(m, c, aj, aj)
	a = m.M
	d = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = x
		p = l
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = aj
		goto a
	}
	ak = cb
	goto q
s:
	m.StepsLeft = d - 1
	Fn11836(m, c)
	a = m.M
	d = m.StepsLeft
	aU = 1
	cf = m.G1
	if cf == aU {
		o = al
		p = l
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = aU
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19498024
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	aW = c + 28
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	aY = c + 192
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = c + 188
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = ci - a0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	cj = base.B2i32(c == -184)
	if c == -184 {
		goto S
	}
	a2 = a1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ck = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a3 = a0 - ck
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if c == -184 {
		goto U
	}
	a4 = a3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	N = aX
	O = aY
	P = cl
	H = b + 32
	Q = aZ
	I = b + 24
	J = b + 16
	K = b + 8
	goto v
S:
	a2 = aV
	goto T
U:
	a4 = 0
	goto V
w:
	a5 = 2
	am = 0
	cn = m.G1
	if cn == a5 {
		goto W
	}
	R = P
	an = N
	ao = a5
	ap = H
	aq = I
	ar = J
	as = K
	at = b
	a6 = am
X:
	cB = m.G1
	if cB == 2 {
		goto Y
	}
	a7 = am
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	n = a6
	a9 = am
ab:
	cJ = m.G1
	if cJ == 0 {
		goto ac
	}
ad:
	cL = m.G1
	bc = 0
	if base.B2i32(cL == bc)|base.B2i32(a7 == bc) != 0 {
		goto ae
	}
	bd = n
af:
	f = bd
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		o = N
		p = O
		q = P
		r = H
		s = Q
		t = I
		u = J
		v = K
		w = 2
		goto a
	}
	E = be
	goto x
W:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = cs
	an = cA
	ao = ct
	ap = cu
	aq = cv
	ar = cw
	as = cx
	at = cy
	a6 = cz
	goto X
ai:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 36
	be = 0
	goto c
Y:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a7 = cH
	goto Z
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	n = a8
	a9 = base.B2i32(a8 == 0)
	goto ab
ac:
	if a9 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	au = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ba = cK - au
	bb = n + au
	S = (-12 - bb) & 3
	if uint32(ba) < uint32(S) {
		goto d
	}
	if !(uint32(ba-S) < 48) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = S + au + 48
		f = S + (bb + 12)
		goto ag
	}
d:
	goto ad
ae:
	m.StepsLeft = d - 1
	cM = Fn11465(m, R, 48, 4)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ai
	}
	bd = cM
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ao)
	cP = 144
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cP)
	eE = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eI
	be = f
	goto c
y:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	T = c2
	F = E + 40
	U = c1
	goto z
A:
	bf = 0
	c4 = m.G1
	if c4 == 2 {
		goto aj
	}
	V = F
	L = U
	W = T
ak:
	dc = m.G1
	if dc == 2 {
		goto al
	}
	bg = bf
am:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto an
	}
	bh = base.B2i32(uint32(L) <= uint32(W))
ao:
	if base.B2i32(dj == 0)&bh == 0 {
		goto ap
	}
aq:
	do = m.G1
	if do == 0 {
		goto ar
	}
e:
	dy = m.G1
	if dy == 1 {
		o = E
		p = T
		q = F
		r = H
		s = U
		t = I
		u = J
		v = K
		w = 3
		goto a
	}
	goto B
aj:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	da = *(*int32)(unsafe.Add(a, uint32(av)+4))
	db = *(*int32)(unsafe.Add(a, uint32(av)+8))
	V = c9
	L = da
	W = db
	goto ak
as:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = V
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = W
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	goto e
al:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bg = di
	goto am
an:
	bh = bf
	goto ao
ap:
	dl = m.G1
	bi = 0
	if base.B2i32(dl == bi)|base.B2i32(bg == bi) != 0 {
		goto at
	}
au:
	dn = m.G1
	if dn == 0 {
		goto av
	}
	goto aq
at:
	m.StepsLeft = d - 1
	Fn12441(m, 16893918, 16909234, 10, 16794263)
	a = m.M
	d = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto as
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(V))) = L
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W - L
	goto e
C:
	bj = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if bj != 0 {
		goto aw
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if bm == bl {
		goto ax
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	ax = dB
	ay = bm - 1
ay:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bo = 0
	if bn < bo {
		goto az
	}
	bp = 1
	if ay != 0 {
		ax = ax + bp
		ay = ay - bp
		goto ay
	}
az:
	bq = base.B2i32(bo <= bn)
aA:
	if bq != 0 {
		goto aB
	}
	br = bl
aC:
	az = br
f:
	bs = E + 2
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dD = az | dC
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(dD)
	ai = E
	goto b
aw:
	if bj == 19489840 {
		az = 4
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if dA == 19489852 {
		goto aD
	}
	bk = 0
aE:
	az = bk
	goto f
aD:
	bk = 8
	goto aE
ax:
	bq = 1
	goto aA
aB:
	br = 16
	goto aC
E:
	X = aA
	goto F
G:
	m.StepsLeft = d - 1
	dG = Fn11964(m, c, 0, X)
	a = m.M
	d = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = X
		p = aB
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		w = 4
		goto a
	}
	aI = dG
	goto H
J:
	by = *(*int32)(unsafe.Add(a, uint32(c+200)))
	bz = c + 172
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	dL = *(*int32)(unsafe.Add(a, uint32(c+204)))
	Y = dL - by
	Z = bz
	aa = c + 4
	ab = by - dK
	ac = c + 276
	goto K
L:
	m.StepsLeft = d - 1
	Fn11531(m, aa, ac, ab, Y, 283)
	a = m.M
	d = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = Y
		p = Z
		q = aa
		r = ab
		s = ac
		t = aJ
		u = aK
		v = aL
		w = 5
		goto a
	}
	goto M
N:
	dP = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	ad = dP - dQ
	goto O
P:
	ae = 0
	dS = m.G1
	if dS == 2 {
		goto aF
	}
	af = c
	bA = ae
	bB = ae
aG:
	d0 = m.G1
	if d0 == 2 {
		goto aH
	}
	bC = ae
aI:
	d7 = m.G1
	if d7 == 0 {
		goto aJ
	}
	ag = af
	aN = bA
	ah = bB
aK:
	eb = m.G1
	bF = 0
	if base.B2i32(eb == bF)|base.B2i32(bC == bF) != 0 {
		goto aL
	}
	bG = ag
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eo = m.G1
	if eo == 1 {
		o = ad
		p = Z
		q = aa
		r = ab
		s = ac
		t = aJ
		u = aK
		v = aL
		w = 6
		goto a
	}
	bI = bH
	goto Q
aF:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	dY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	af = dX
	bA = dZ
	bB = dY
	goto aG
aO:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aO
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ag
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aN
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bH = 0
	goto g
aH:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bC = d6
	goto aI
aJ:
	d8 = m.G0
	G = d8 - 16
	m.G0 = G
	bD = af + 28
	d9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ad
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	eJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = eJ
	ag = ea
	aN = bE
	ah = G
	goto aK
aL:
	aO = 0
	m.StepsLeft = d - 1
	ec = Fn11626(m, ag, aN, aO, ah, aO)
	a = m.M
	d = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aO
	}
	bG = ec
	goto aM
aN:
	m.G0 = ah + 16
	bH = bG
	goto g
R:
	m.G0 = b + 80
	m.StepsLeft = d
	return ai
}
func Fn12148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, c, Z, az, aA, aB, aa, a1, aC, a2, a3, O int32
	var aD, G, H, cD, cE, cF, cG, cH, cI, cJ, h, cK, cL, a4, a5, cM int32
	var A, u, B, cN, a6, a7, cO, cP, cQ, cR, cS, ab, cT, cU, cV, cW int32
	var ac, aE, aF, a8, cX, cY, cZ, c0, c1, c2, c3, a9, c4, c5, aG, c6 int32
	var ba, c7, c8, bb, c9, da, db, dc, dd, de, df, ad, dg, dh, di, bc int32
	var dj, f, dk, ae, g, dl, dm, af, dn, bd, do, dp, dq, dr, ds, be int32
	var dt, du, ag, bf, dv, dw, dx, dy, dz, dA, dB, bg, dC, dD, aH, dE int32
	var bh, dF, dG, bi, dH, dI, dJ, dK, dL, dM, dN, bj, dO, dP, dQ, bk int32
	var bl, dR, x, dS, dT, ah, dU, bm, bn, bo, P, I, bp, Q, bq, dV int32
	var dW, br, R, J, bs, dX, dY, bt, dZ, d0, d1, d2, d3, bu, d4, d5 int32
	var ai, bv, d6, d7, d8, d9, ea, eb, ec, bw, ed, ee, aj, ef, bx, aI int32
	var eg, eh, K, ei, by, ej, bz, ek, el, em, en, eo, ep, bA, eq, er int32
	var es, bB, et, bC, ak, eu, ev, ew, bD, ex, bE, al, bF, bG, bH, bI int32
	var bJ, aJ, am, an, ao, ap, ey, ez, eA, aK, eB, bK, bL, aL, aM, aN int32
	var aO, eC, eD, eE, aq, ar, eF, aP, eG, eH, eI, eJ, eK, as, eL, eM int32
	var eN, eO, at, aQ, bM, bN, eP, eQ, eR, eS, eT, eU, eV, bO, eW, eX int32
	var eY, aR, aS, eZ, bP, e0, e1, bQ, e2, e3, e4, e5, e6, e7, e8, au int32
	var e9, fa, fb, bR, fc, bS, bT, aT, bU, y, C, D, fd, fe, ff, S int32
	var z, fg, bV, fh, fi, fj, aU, fk, L, fl, bW, T, U, bX, fm, fn int32
	var aV, fo, fp, fq, fr, fs, aW, ft, fu, fv, V, bY, bZ, fw, fx, fy int32
	var fz, fA, fB, fC, b0, fD, b1, fE, av, aw, fF, b2, aX, fG, fH, E int32
	var fI, aY, b3, fJ, b4, b5, fK, fL, fM, fN, fO, fP, aZ, fQ, fR, fS int32
	var b6, fT, b7, N, fU, a0, ax, b8, b9, ca, cb, ay, fV, cc, cd, fW int32
	var fX, fY, ce, cf, W, fZ, cg, X, f0, f1, f2, Y, f3, f4, ch, ci int32
	var f5, f6, f7, f8, f9, ga, gb, i, j, k, l, n, o, p, q, r int32
	var s, gc, gd, ge, gf, gg, gh, e, gi, gj, gk int32
	var gl, v, cj, F, t int64
	_, _ = f6, f9
	w = 0
	ck = m.G1
	if ck == 2 {
		goto g
	}
	c = l0
	Z = l1
	az = l2
	aA = l3
	aB = l4
	aa = l5
	a1 = w
	aC = w
	a2 = w
	a3 = w
	O = w
	aD = w
	v = 0
	G = w
	H = w
h:
	cD = m.G1
	if cD == 2 {
		goto i
	}
	h = w
j:
	cK = m.G1
	if cK == 0 {
		goto k
	}
	A = a1
	u = a2
	B = a3
l:
	cN = m.G1
	a6 = 0
	if base.B2i32(cN == a6)|base.B2i32(h == a6) != 0 {
		goto m
	}
	f = aD
n:
	dk = m.G1
	if dk == 0 {
		goto o
	}
	ae = Z
	g = aC
p:
	dl = m.G1
	if dl == 0 {
		goto q
	}
	af = ae
r:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	x = O
t:
	dS = m.G1
	if dS == 0 {
		goto u
	}
	ah = af
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	bn = ah
	bo = B
	P = H
x:
	I = bn
	bp = A
	Q = bo
	bq = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = m.G1
	if dV == 0 {
		goto z
	}
	R = bp
	J = bq
A:
	bs = 1
	dX = m.G1
	if dX|J == 0 {
		ak = R<<(uint(bs)%32) | bs
		goto B
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	bC = R
D:
	ak = bC
B:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	bD = ak
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	bH = I
	bI = bD
	bJ = Q
H:
	aJ = bH
	am = bI
	an = bJ
	ao = J
	ap = P
I:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	aK = aJ
K:
	eB = m.G1
	if eB == 0 {
		bT = aK
		aT = am
		bU = an
		y = x
		C = ao
		D = ap
		goto L
	}
	bK = aK
	bL = am
	aL = an
	aM = x
	aN = ao
	aO = ap
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	aq = bK
	ar = bL
O:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	bS = aM
Q:
	bT = aq
	aT = ar
	bU = aL
	y = bS
	C = aN
	D = aO
L:
	fd = m.G1
	if fd == 0 {
		goto R
	}
	S = bT
	z = bU
S:
	fg = m.G1
	if S != 0 {
		goto T
	}
	bV = 1
U:
	if bV != 0 {
		goto V
	}
	L = S
W:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	T = aT
	U = g
Y:
	bX = 1
	fm = m.G1
	if fm|U == 0 {
		N = T<<(uint(bX)%32) | bX
		goto Z
	}
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
	b7 = T
ab:
	N = b7
Z:
	fU = m.G1
	if fU == 0 {
		goto ac
	}
	ay = c
	F = v
ad:
	fV = m.G1
	if fV|ay == 0 {
		goto ae
	}
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 8) != 0 {
		goto af
	}
	ce = U
ag:
	cf = ay
	W = ce
ah:
	fZ = m.G1
	if fZ == 0 {
		goto ai
	}
	X = cf
aj:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
	Y = L
al:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto am
	}
	ch = base.B2i32(aa == 0)
an:
	if ch != 0 {
		goto ao
	}
	ci = 1
ap:
	if ci != 0 {
		goto aq
	}
ar:
	gb = m.G1
	if gb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + -64
	co = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gl = *(*int64)(unsafe.Add(a, uint32(d)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cp
	Z = cC
	az = cq
	aA = cr
	aB = cs
	aa = ct
	a1 = cu
	aC = cv
	a2 = cw
	a3 = cx
	O = cy
	aD = cz
	v = gl
	G = cB
	H = cA
	goto h
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = s
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = q
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - -64
	m.StepsLeft = b
	return 0
i:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	h = cJ
	goto j
k:
	cL = m.G0
	a4 = cL - 32
	m.G0 = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	cM = *(*int32)(unsafe.Add(a, uint32(c+176)))
	A = cM - a5
	u = a4
	B = a5
	goto l
m:
	a7 = 0
	cO = m.G1
	if cO == 2 {
		goto at
	}
	ac = B
	aE = A
	aF = Z
	a8 = a7
au:
	cX = m.G1
	if cX == 2 {
		goto av
	}
	a9 = a7
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	aG = a8
ay:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(a9 == ba) != 0 {
		goto az
	}
	bb = ac
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		i = c
		j = Z
		k = A
		l = aC
		n = B
		o = O
		p = aD
		t = v
		q = G
		r = H
		s = 0
		goto a
	}
	f = bc
	goto n
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cT
	aE = cU
	aF = cV
	a8 = cW
	goto au
aC:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bc = 0
	goto b
av:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a9 = c3
	goto aw
ax:
	c5 = *(*int32)(unsafe.Add(a, _consts[36]))
	aG = c5
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn9388(m, aG, ac, aE, aF)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aC
	}
	bb = c7
	goto aA
aB:
	bc = bb
	goto b
o:
	ae = base.B2i32(aa == 0)
	g = c + 380
	goto p
q:
	if ae != 0 {
		bK = ae
		bL = A
		aL = B
		aM = O
		aN = G
		aO = H
		goto M
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	af = dm
	goto r
s:
	bd = 0
	do = m.G1
	if do == 2 {
		goto aD
	}
	ag = af
	bf = bd
aE:
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	bg = bd
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	aH = bf
aI:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(bg == bh) != 0 {
		goto aJ
	}
	bi = ag
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = 1
	dR = m.G1
	if dR == bl {
		i = c
		j = af
		k = A
		l = g
		n = B
		o = O
		p = f
		t = v
		q = G
		r = H
		s = bl
		goto a
	}
	x = bk
	goto t
aD:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(be)))
	du = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ag = dt
	bf = du
	goto aE
aM:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aH
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bk = 0
	goto c
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bg = dB
	goto aG
aH:
	dD = *(*int32)(unsafe.Add(a, _consts[62]))
	aH = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn3887(m, aH, ag)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aM
	}
	bi = dF
	goto aK
aL:
	bk = bi
	goto c
u:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = base.B2i32(dT == 0)
	goto v
w:
	if ah != 0 {
		aJ = ah
		am = A
		an = B
		ao = G
		ap = H
		goto I
	}
	bm = 0
	bn = bm
	bo = bm
	P = g + 8
	goto x
z:
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	br = *(*int32)(unsafe.Add(a, uint32(dW+I)))
	R = br
	J = base.B2i32(1073741823 < uint32(br))
	goto A
C:
	bt = 0
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	ai = R
	bv = bt
aO:
	d6 = m.G1
	if d6 == 2 {
		goto aP
	}
	bw = bt
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	aj = bv
aS:
	ef = m.G1
	bx = 0
	if base.B2i32(ef == bx)|base.B2i32(bw == bx) != 0 {
		goto aT
	}
	K = aj
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = m.G1
	if et == 1 {
		i = c
		j = I
		k = R
		l = g
		n = Q
		o = x
		p = f
		t = v
		q = J
		r = P
		s = 2
		goto a
	}
	bC = bB
	goto D
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ai = d4
	bv = d5
	goto aO
aW:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ai
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aj
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	bB = 0
	goto d
aP:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bw = ec
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = ee
	goto aS
aT:
	aI = 1
	m.StepsLeft = b - 1
	eg = Fn4097(m, aj, aI, aI)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == aI {
		goto aW
	}
	K = eg
	goto aU
aV:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by&16384 != 0 {
		goto aX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ai
	bz = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = bz
	bB = K
	goto d
aX:
	*(*int32)(unsafe.Add(a, uint32(K))) = by&-16744449 | 32768
	bz = ai
	goto aY
E:
	m.StepsLeft = b - 1
	ev = Fn3907(m, x, ak)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		i = c
		j = I
		k = ak
		l = g
		n = Q
		o = x
		p = f
		t = v
		q = J
		r = P
		s = 3
		goto a
	}
	bD = ev
	goto F
G:
	bE = I + 4
	al = Q + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = base.B2i32(uint32(al) < uint32(bF))
	if uint32(al) < uint32(bF) {
		I = bE
		bp = bG
		Q = al
		bq = J
		goto y
	}
	bH = bE
	bI = bG
	bJ = al
	goto H
J:
	m.StepsLeft = b - 1
	ez = Fn7517(m, x)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = c
		j = aJ
		k = am
		l = g
		n = an
		o = x
		p = f
		t = v
		q = ao
		r = ap
		s = 4
		goto a
	}
	aK = ez
	goto K
N:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = eE
	ar = eD << 2
	goto O
P:
	aP = 0
	eG = m.G1
	if eG == 2 {
		goto aZ
	}
	at = aq
	aQ = ar
	bM = aP
	bN = aP
a0:
	eP = m.G1
	if eP == 2 {
		goto a1
	}
	bO = aP
a2:
	eW = m.G1
	if eW == 0 {
		goto a3
	}
	aR = bM
	aS = bN
a4:
	eZ = m.G1
	bP = 0
	if base.B2i32(eZ == bP)|base.B2i32(bO == bP) != 0 {
		goto a5
	}
	bQ = at
a6:
	e2 = m.G1
	if e2 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		i = c
		j = aq
		k = ar
		l = g
		n = aL
		o = aM
		p = f
		t = v
		q = aN
		r = aO
		s = 5
		goto a
	}
	bS = bR
	goto Q
aZ:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(as)))
	eM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eL
	aQ = eM
	bM = eO
	bN = eN
	goto a0
a8:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aR
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bR = 0
	goto e
a1:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bO = eV
	goto a2
a3:
	eX = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	eY = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	aR = eX
	aS = eY
	goto a4
a5:
	m.StepsLeft = b - 1
	e0 = Fn9388(m, aR, at, aQ, aS)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a8
	}
	bQ = e0
	goto a6
a7:
	bR = bQ
	goto e
R:
	fe = *(*int32)(unsafe.Add(a, _consts[106]))
	ff = *(*int32)(unsafe.Add(a, _consts[107]))
	S = ff
	z = fe
	goto S
T:
	bV = fg
	goto U
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 6) != 0 {
		goto a9
	}
	aU = S
ba:
	fk = m.G1
	if fk == 0 {
		goto bb
	}
bc:
	L = aU
	goto W
a9:
	m.StepsLeft = b - 1
	fi = Fn9860(m, 16825666, 3)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = c
		j = S
		k = aT
		l = g
		n = z
		o = y
		p = f
		t = v
		q = C
		r = D
		s = 6
		goto a
	}
	aU = fi
	goto ba
bb:
	*(*int32)(unsafe.Add(a, _consts[107])) = aU
	goto bc
X:
	bW = *(*int32)(unsafe.Add(a, uint32(c+452)))
	T = bW
	U = base.B2i32(bW+1073741824 < 0)
	goto Y
aa:
	aV = 0
	fo = m.G1
	if fo == 2 {
		goto bd
	}
	V = T
	bY = aV
	bZ = aV
be:
	fw = m.G1
	if fw == 2 {
		goto bf
	}
	b0 = aV
bg:
	fD = m.G1
	if fD == 0 {
		goto bh
	}
	av = bY
	aw = bZ
bi:
	fF = m.G1
	b2 = 0
	if base.B2i32(fF == b2)|base.B2i32(b0 == b2) != 0 {
		goto bj
	}
	E = av
bk:
	fI = m.G1
	if fI == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fT = m.G1
	if fT == 1 {
		i = c
		j = L
		k = T
		l = U
		n = z
		o = y
		p = f
		t = v
		q = C
		r = D
		s = 7
		goto a
	}
	b7 = b6
	goto ab
bd:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aW)))
	fu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	V = ft
	bY = fu
	bZ = fv
	goto be
bm:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aw
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	b6 = 0
	goto f
bf:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	b0 = fC
	goto bg
bh:
	b1 = V >> 31
	fE = *(*int32)(unsafe.Add(a, _consts[9]))
	av = fE
	aw = b1 ^ V - b1
	goto bi
bj:
	aX = 1
	m.StepsLeft = b - 1
	fG = Fn4097(m, av, aX, aX)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == aX {
		goto bm
	}
	E = fG
	goto bk
bl:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if aY&16384 != 0 {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aw
	b4 = aY
	b5 = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = b5
	if V < 0 {
		goto bp
	}
bq:
	b6 = E
	goto f
bn:
	b3 = aY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	b4 = b3
	b5 = aw
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(E))) = b4 & -8193
	goto bq
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if a0 != ax {
		goto br
	}
	ca = ax
bs:
	cb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	m.StepsLeft = b - 1
	cj = Fn12146(m, cb, ca-cb)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(1073741823 < uint64(cj))
	F = cj
	goto ad
br:
	m.StepsLeft = b - 1
	b8 = Fn11754(m, a0, 10, ax-a0)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto bt
	}
	b9 = ax
bu:
	ca = b9
	goto bs
bt:
	b9 = b8 + 1
	goto bu
ae:
	cc = 1
	cd = base.I32_wrap_i64(F) << (uint(cc) % 32)
	cf = cd
	W = cd | cc
	goto ah
af:
	m.StepsLeft = b - 1
	fX = Fn4140(m, F)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		i = ay
		j = L
		k = N
		l = U
		n = z
		o = y
		p = f
		t = F
		q = C
		r = D
		s = 8
		goto a
	}
	ce = fX
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(u+24))) = W
	*(*int32)(unsafe.Add(a, uint32(u+20))) = aB
	cg = u + 16
	*(*int32)(unsafe.Add(a, uint32(cg))) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	X = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	f1 = Fn10737(m, z, L, 7, u)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = X
		j = L
		k = N
		l = W
		n = z
		o = y
		p = f
		t = F
		q = C
		r = D
		s = 9
		goto a
	}
	Y = f1
	goto al
am:
	ch = X
	goto an
ao:
	ci = f3
	goto ap
aq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 10) != 0 {
		goto bv
	}
bw:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 11) != 0 {
		goto bx
	}
by:
	goto ar
bv:
	m.StepsLeft = b - 1
	f6 = Fn7517(m, f)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = X
		j = Y
		k = N
		l = W
		n = z
		o = y
		p = f
		t = F
		q = C
		r = D
		s = 10
		goto a
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	f9 = Fn7517(m, Y)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		i = X
		j = Y
		k = N
		l = W
		n = z
		o = y
		p = f
		t = F
		q = C
		r = D
		s = 11
		goto a
	}
	goto by
as:
	m.G0 = u + 32
	m.StepsLeft = b
	return Y
}
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, de, df, dg, dh, di, E, dj, dk, dl, dm, dn, do, dp, p, q int32
	var g, bK, aU, bL, aV, dq, dr, ds, dt, du, dv, dw, i, dx, dy, bM int32
	var af, F, dz, dA, dB, bN, aW, bO, dC, dD, ag, X, r, dE, bP, dF int32
	var bQ, aX, dG, dH, dI, dJ, dK, bR, dL, dM, O, bS, dN, dO, dP, dQ int32
	var dR, dS, dT, aY, dU, bT, ah, bU, dV, ai, dW, bV, dX, dY, aZ, dZ int32
	var Y, bW, d0, d1, a0, d2, d3, bX, d4, bY, d5, bZ, b0, b1, d6, d7 int32
	var d8, d9, ea, eb, b2, ec, ed, ee, a1, ef, aj, eg, b3, P, h, eh int32
	var b4, b5, f, ak, a2, ei, b6, b7, ej, a3, b8, a4, ek, b9, Z, al int32
	var el, ca, a5, em, cb, a6, a7, a8, am, en, cc, eo, ep, e, j, c int32
	var cd, eq, er, G, es, ce, et, eu, cf, ev, cg, ew, a9, ba, d, ex int32
	var bb, ey, ez, eA, eB, eC, bc, eD, eE, eF, an, ch, ci, eG, eH, eI int32
	var eJ, eK, eL, eM, cj, eN, ck, ao, H, eO, cl, bd, be, bf, eP, cm int32
	var eQ, eR, ap, eS, eT, cn, co, cp, eU, cq, eV, cr, eW, eX, eY, eZ int32
	var e0, e1, bg, e2, e3, e4, cs, e5, I, e6, e7, bh, e8, Q, e9, R int32
	var fa, ct, fb, cu, bi, fc, aq, S, fd, fe, ff, cv, bj, bk, fg, cw int32
	var bl, fh, fi, ar, as, at, au, fj, bm, fk, fl, fm, fn, fo, av, fp int32
	var fq, fr, fs, bn, aa, cx, cy, ft, fu, fv, fw, fx, fy, fz, bo, fA int32
	var fB, cz, fC, ab, bp, fD, cA, fE, fF, bq, fG, aw, fH, br, fI, fJ int32
	var cB, fK, cC, cD, fL, fM, fN, fO, fP, fQ, ax, fR, fS, fT, cE, fU int32
	var ay, fV, fW, fX, fY, fZ, f0, f1, f2, bs, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, cF, gb, gc, gd, ge, gf, gg, gh, cG, gi, gj, gk, gl, gm int32
	var gn, gp, J, bt, K, bu, az, L, gq, cH, T, gr, cI, bv, gs, aA int32
	var U, gt, cJ, cK, cL, aB, aC, aD, aE, aF, aG, gu, cM, cN, cO, s int32
	var k, t, u, v, l, gv, w, bw, n, ac, aH, aI, gw, aJ, gx, cP int32
	var gy, gz, gA, gB, gC, cQ, gD, gE, aK, cR, gF, bx, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, cS, gO, gP, by, gQ, cT, gR, gS, bz, gT, gU, gV int32
	var gW, gX, gY, cU, gZ, g0, g1, cV, g2, bA, g3, o, g4, aL, g5, aM int32
	var g6, cW, aN, g7, bB, V, cX, cY, cZ, c0, bC, c1, c2, c3, bD, c4 int32
	var c5, g8, ad, c6, c7, g9, ha, c8, hb, ae, aO, aP, aQ, aR, aS, hc int32
	var c9, hd, he, hf, hg, hh, bE, hi, hj, hk, aT, bF, bG, hl, hm, hn int32
	var ho, hp, hq, hr, bH, hs, da, ht, hu, bI, hv, db, hw, hx, dc, dd int32
	var hy, hz, hA, hB, hC, hD, bJ, hE, hF, hG, hH, hI, x, y, z, A int32
	var B, C, D, hJ, hK, hL, hM, hN, hO, N, hP, hQ, hR int32
	W = 0
	de = m.G1
	if de == 2 {
		goto v
	}
	p = l0
	q = l1
	g = l2
	bK = W
	aU = W
	bL = W
	aV = W
w:
	dq = m.G1
	if dq == 2 {
		goto x
	}
	i = W
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	af = bK
	F = bL
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	ag = af
	X = aU
	r = aV
C:
	dE = m.G1
	if X != 0 {
		goto D
	}
	bP = 1
E:
	if bP == 0 {
		P = p
		h = ag
		goto j
	}
	dF = m.G1
	bQ = 0
	if base.B2i32(dF == bQ)|base.B2i32(i == bQ) != 0 {
		goto F
	}
	aj = ag
G:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	P = p
	h = aj
j:
	eh = m.G1
	if eh == 0 {
		goto I
	}
	f = P
	ak = q
	a2 = X
J:
	ei = m.G1
	if ei == 0 {
		goto K
	}
	a7 = f
	a8 = ak
	am = g
L:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 1) != 0 {
		goto M
	}
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	e = a7
	j = a8
	c = am
	cd = a2
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	G = cd
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
	cf = h
T:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	ba = cf
	d = r
V:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	I = ba
X:
	e6 = m.G1
	if e6 == 0 {
		goto Y
	}
	ar = e
	as = j
	at = I
	au = G
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	ay = ar
ab:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
ad:
	gp = m.G1
	if gp == 0 {
		goto ae
	}
	J = ay
	bt = as
	K = c
	bu = at
	az = au
	L = d
k:
	gq = m.G1
	if gq == 0 {
		goto af
	}
	cJ = bt
	cK = bu
	cL = az
ag:
	aB = J
	aC = cJ
	aD = K
	aE = cK
	aF = cL
	aG = L
f:
	gu = m.G1
	if gu == 0 {
		goto ah
	}
	cN = aC
	cO = aE
ai:
	s = aB
	k = cN
	t = aD
	u = cO
	v = aF
	l = aG
b:
	gv = m.G1
	if gv == 0 {
		goto aj
	}
ak:
	w = s
	bw = k
	n = t
	ac = u
	aH = v
	aI = l
l:
	gw = m.G1
	if gw == 0 {
		goto al
	}
	aJ = bw
am:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(i == 6) != 0 {
		goto an
	}
	bA = ac
ao:
	g3 = m.G1
	if g3 == 0 {
		goto ap
	}
	ae = w
	aO = aJ
	aP = n
	aQ = bA
	aR = aH
	aS = aI
g:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 7) != 0 {
		goto aq
	}
ar:
	hI = m.G1
	if hI == 0 {
		goto as
	}
	m.StepsLeft = b
	return
v:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 28
	di = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+20))
	do = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = dj
	q = dp
	g = dk
	bK = dl
	aU = dm
	bL = dn
	aV = do
	goto w
a:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = D
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = C
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 28
	m.StepsLeft = b
	return
x:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	i = dw
	goto y
z:
	dy = m.G0
	bM = dy - 16
	m.G0 = bM
	af = base.B2i32(p <= 0)
	F = bM
	goto A
B:
	if af != 0 {
		ae = p
		aO = q
		aP = g
		aQ = af
		aR = aU
		aS = aV
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p<<2+q-4)))
	dB = m.G0
	bN = 16
	aW = dB - bN
	m.G0 = aW
	m.StepsLeft = b - 1
	bO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bO
	dC = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.StepsLeft = b - 1
	dD = Fn10683(m, dC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + bN
	ag = 2
	X = base.B2i32(dD == 0)
	r = dA
	goto C
D:
	bP = dE
	goto E
F:
	aX = 0
	dG = m.G1
	if dG == 2 {
		goto at
	}
	O = r
	bS = aX
au:
	dN = m.G1
	if dN == 2 {
		goto av
	}
	aY = aX
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	ah = bS
	bU = aX
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	ai = ah
aA:
	dW = m.G1
	bV = 0
	if base.B2i32(dW == bV)|base.B2i32(aY == bV) != 0 {
		goto aB
	}
	aZ = O
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
	Y = aZ
	bW = ai
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	a0 = bW
aG:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aY == 1) != 0 {
		goto aH
	}
	bY = Y
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		x = p
		y = q
		z = g
		A = ag
		B = X
		C = r
		D = 0
		goto a
	}
	aj = a1
	goto G
at:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bR)))
	dM = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	O = dL
	bS = dM
	goto au
m:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = b1
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	a1 = 0
	goto h
av:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aY = dT
	goto aw
ax:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	ah = bT
	bU = bT & 32768
	goto ay
az:
	if bU != 0 {
		Y = O
		bW = ah
		goto aE
	}
	ai = int32(uint32(ah)>>16) & 15
	goto aA
aB:
	m.StepsLeft = b - 1
	dX = Fn5876(m, O, ai)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bZ = O
		b0 = ai
		b1 = 0
		goto m
	}
	aZ = dX
	goto aC
aD:
	a1 = aZ
	goto h
aF:
	d1 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	a0 = d1
	goto aG
aH:
	m.StepsLeft = b - 1
	d3 = Fn5876(m, Y, a0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	d4 = m.G1
	if d4 == bX {
		bZ = Y
		b0 = a0
		b1 = bX
		goto m
	}
	bY = d3
	goto aI
aJ:
	a1 = bY
	goto h
H:
	b3 = p - 1
	if b3 != 0 {
		P = b3
		h = aj
		goto j
	}
	ae = 0
	aO = q
	aP = g
	aQ = aj
	aR = X
	aS = r
	goto g
I:
	b4 = base.B2i32(P != 1)
	if P != 1 {
		ae = P
		aO = q
		aP = g
		aQ = h
		aR = b4
		aS = r
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	f = b5
	ak = base.B2i32(b5 == 0)
	a2 = b4
	goto J
K:
	if ak != 0 {
		a4 = ak
		goto i
	}
	b6 = f & 3
	if b6 != 0 {
		a4 = b6
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = base.B2i32(b7&31 != 5)
	if b7&31 != 5 {
		a4 = ej
		goto i
	}
	a3 = g + 24
	*(*int32)(unsafe.Add(a, uint32(a3))) = 10
	b8 = base.B2i32(h != 2)
	if h != 2 {
		e = f
		j = a3
		c = g
		cd = b8
		goto P
	}
	J = f
	bt = a3
	K = g
	bu = h
	az = b8
	L = g + 20
	goto k
i:
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == 0 {
		goto n
	}
	if f&3 != 0 {
		goto n
	}
	Z = f + 4
c:
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if al == 0 {
		goto aK
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if el&8220 != 0 {
		goto aL
	}
	cb = al
aM:
	a6 = cb
aN:
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	a7 = a6
	a8 = a4
	am = ek
	goto L
n:
	switch f {
	case 0:
		Z = 20116356
		goto c
	default:
	case 2:
		goto aO
	case 6:
		goto aP
	}
	if f&1 != 0 {
		goto aQ
	}
	b9 = 20117852
aR:
	Z = b9
	goto c
aP:
	Z = 20116352
	goto c
aO:
	Z = 20116348
	goto c
aQ:
	b9 = 20116284
	goto aR
aK:
	a6 = 0
	goto aN
aL:
	ca = al
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ca+20)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if em&8220 != 0 {
		ca = a5
		goto aS
	}
	cb = a5
	goto aM
M:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16966973, F)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eo = m.G1
	if eo == cc {
		x = a7
		y = a8
		z = am
		A = h
		B = a2
		C = r
		D = cc
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	er = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = er
	G = F + 12
	goto R
S:
	ce = 1
	m.StepsLeft = b - 1
	et = Fn4375(m, h, G, 0, ce, j)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == ce {
		x = e
		y = j
		z = c
		A = h
		B = G
		C = r
		D = 2
		goto a
	}
	cf = et
	goto T
U:
	cg = c + 20
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = ew - 2
	switch a9 {
	case 0, 8:
		J = e
		bt = j
		K = c
		bu = a9
		az = G
		L = cg
		goto k
	default:
	}
	ba = a9
	d = cg
	goto V
W:
	bb = 0
	ey = m.G1
	if ey == 2 {
		goto aT
	}
	an = j
	ch = bb
	ci = bb
aU:
	eG = m.G1
	if eG == 2 {
		goto aV
	}
	cj = bb
aW:
	eN = m.G1
	if eN == 0 {
		goto aX
	}
	ao = ch
	H = ci
aY:
	eO = m.G1
	if eO == 0 {
		goto aZ
	}
	bf = ao
a0:
	eP = m.G1
	cm = 0
	if base.B2i32(eP == cm)|base.B2i32(cj == cm) != 0 {
		goto a1
	}
	ap = H
a2:
	eS = m.G1
	if eS == 0 {
		goto a3
	}
	cn = bf
a4:
	co = cn
	cp = ap
a5:
	eU = m.G1
	if eU == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e5 = m.G1
	if e5 == 1 {
		x = e
		y = j
		z = c
		A = ba
		B = G
		C = d
		D = 3
		goto a
	}
	I = cs
	goto X
aT:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	eE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	an = eD
	ch = eF
	ci = eE
	goto aU
a7:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = an
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	cs = 0
	goto o
aV:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cj = eM
	goto aW
aX:
	ck = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(ck == 0)
	H = ck
	goto aY
aZ:
	if ao != 0 {
		be = ao
		goto p
	}
	cl = H & 3
	if cl != 0 {
		be = cl
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd&31 == 5 {
		co = bd
		cp = H
		goto a5
	}
	be = bd
p:
	bf = be
	goto a0
a1:
	m.StepsLeft = b - 1
	eQ = Fn7537(m, H, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto a7
	}
	ap = eQ
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	eT = *(*int32)(unsafe.Add(a, uint32(ap)))
	cn = eT
	goto a4
a6:
	cq = cp + 16
	if co&8192 != 0 {
		goto a8
	}
	cr = cq
a9:
	cs = cr
	goto o
a8:
	eV = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = eV
	goto a9
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	e8 = base.B2i32(bh != 7)
	if bh != 7 {
		w = e
		bw = e8
		n = c
		ac = I
		aH = G
		aI = d
		goto l
	}
	Q = 3
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	R = I + Q
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if e9^1918985582|(fa^1953719666) == 0 {
		goto ba
	}
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	ff = *(*int32)(unsafe.Add(a, uint32(R)))
	cv = fe ^ 1920103779 | (ff ^ 1953391986)
	if cv != 0 {
		w = e
		bw = cv
		n = c
		ac = I
		aH = R
		aI = d
		goto l
	}
	bj = 19480084
	bk = 3
	fg = m.G0
	cw = 16
	bl = fg - cw
	m.G0 = bl
	m.StepsLeft = b - 1
	fh = Fn11733(m, bj, bk, bl+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + cw
	if fh != 0 {
		s = e
		k = bk
		t = c
		u = bj
		v = R
		l = d
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, _consts[109]))
	ar = fi
	as = bk
	at = bj
	au = R
	goto Z
ba:
	ct = 19480084
	fb = m.G0
	cu = 16
	bi = fb - cu
	m.G0 = bi
	m.StepsLeft = b - 1
	fc = Fn11733(m, ct, 3, bi+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bi + cu
	if fc != 0 {
		s = e
		k = Q
		t = c
		u = ct
		v = R
		l = d
		goto b
	}
	aq = 16949274
	S = int32(*(*int8)(unsafe.Add(a, _consts[110])))
	if S < 51 {
		s = e
		k = Q
		t = c
		u = aq
		v = S
		l = d
		goto b
	}
	if S != 51 {
		aB = e
		aC = Q
		aD = c
		aE = aq
		aF = S
		aG = d
		goto f
	}
	fd = int32(*(*int8)(unsafe.Add(a, _consts[111])))
	if 51 <= fd {
		aB = e
		aC = Q
		aD = c
		aE = aq
		aF = S
		aG = d
		goto f
	}
	s = e
	k = Q
	t = c
	u = aq
	v = S
	l = d
	goto b
aa:
	bm = 0
	fk = m.G1
	if fk == 2 {
		goto bb
	}
	bn = ar
	aa = 19480084
	cx = bm
	cy = bm
bc:
	ft = m.G1
	if ft == 2 {
		goto bd
	}
	bo = bm
be:
	fA = m.G1
	if fA == 0 {
		goto bf
	}
	ab = cx
	bp = cy
bg:
	fD = m.G1
	cA = 0
	if base.B2i32(fD == cA)|base.B2i32(bo == cA) != 0 {
		goto bh
	}
	bq = aa
bi:
	fG = m.G1
	if fG == 0 {
		goto bj
	}
	aw = bq
bk:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(bo == 1) != 0 {
		goto bl
	}
	cB = aw
bm:
	fK = m.G1
	if fK == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fU = m.G1
	if fU == 1 {
		x = ar
		y = as
		z = c
		A = at
		B = au
		C = d
		D = 4
		goto a
	}
	ay = cE
	goto ab
bb:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(av)))
	fq = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bn = fp
	aa = fs
	cx = fq
	cy = fr
	goto bc
r:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cD
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bp
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	cE = 0
	goto q
bd:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bo = fz
	goto be
bf:
	fB = m.G0
	cz = fB - 16
	m.G0 = cz
	m.StepsLeft = b - 1
	fC = Fn12576(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = cz
	bp = fC
	goto bg
bh:
	m.StepsLeft = b - 1
	fE = Fn9410(m, aa, bp)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		cC = aa
		cD = 0
		goto r
	}
	bq = fE
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bq
	aw = ab + 12
	goto bk
bl:
	br = 1
	m.StepsLeft = b - 1
	fI = Fn7528(m, br, aw, bn)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == br {
		cC = aw
		cD = br
		goto r
	}
	cB = fI
	goto bm
bn:
	m.G0 = ab + 16
	cE = cB
	goto q
ac:
	fW = m.G1
	if fW == 2 {
		goto bo
	}
	bs = ay
bp:
	f3 = m.G1
	f4 = m.G1
	if f4 == 2 {
		goto bq
	}
	cF = 0
br:
	if base.B2i32(f3 == 0)|base.B2i32(cF == 0) != 0 {
		goto bs
	}
bt:
	gc = m.G1
	if gc == 0 {
		goto bu
	}
bv:
	gn = m.G1
	if gn == 1 {
		x = ay
		y = as
		z = c
		A = at
		B = au
		C = d
		D = 5
		goto a
	}
	goto ad
bo:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	bs = f2
	goto bp
bw:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	cG = 4
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + cG
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bs
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + cG
	goto bv
bq:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cF = ga
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5154(m, bs, 6, 10)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto bw
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cH = 19480084
	T = 3
	gr = m.G0
	cI = 16
	bv = gr - cI
	m.G0 = bv
	m.StepsLeft = b - 1
	gs = Fn11733(m, cH, T, bv+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bv + cI
	if gs != 0 {
		s = J
		k = T
		t = K
		u = cH
		v = az
		l = L
		goto b
	}
	aA = 16949274
	U = int32(*(*int8)(unsafe.Add(a, _consts[110])))
	if U < 51 {
		s = J
		k = T
		t = K
		u = aA
		v = U
		l = L
		goto b
	}
	if U != 51 {
		aB = J
		aC = T
		aD = K
		aE = aA
		aF = U
		aG = L
		goto f
	}
	gt = int32(*(*int8)(unsafe.Add(a, _consts[111])))
	if gt < 51 {
		s = J
		k = T
		t = K
		u = aA
		v = U
		l = L
		goto b
	}
	cJ = T
	cK = aA
	cL = U
	goto ag
ah:
	cM = 0
	cN = cM
	cO = cM
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = ac
	aJ = n + 8
	goto am
an:
	cP = 0
	gy = m.G1
	if gy == 2 {
		goto bx
	}
	aK = w
	cR = cP
by:
	gF = m.G1
	if gF != 0 {
		goto bz
	}
	bx = 0
bA:
	gG = m.G1
	gH = m.G1
	if gH == 2 {
		goto bB
	}
	cS = cP
bC:
	if base.B2i32(gG == 0)|base.B2i32(cS == 0) != 0 {
		goto bD
	}
	by = aK
bE:
	gQ = m.G1
	if gQ == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g2 = m.G1
	if g2 == 1 {
		x = w
		y = aJ
		z = n
		A = ac
		B = aH
		C = aI
		D = 6
		goto a
	}
	bA = cV
	goto ao
bG:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aK
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = bx
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 8
	cV = 0
	goto s
bx:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 8
	gC = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	gE = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aK = gD
	cR = gE
	goto by
bz:
	bx = cR
	goto bA
bB:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cS = gN
	goto bC
bD:
	m.StepsLeft = b - 1
	gO = Fn4484(m, aK)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto bG
	}
	by = gO
	goto bE
bF:
	if by < 0 {
		bz = bx
		goto t
	}
	cT = by & 16777215
	gR = *(*int32)(unsafe.Add(a, _consts[100]))
	if gR <= cT {
		bz = 0
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cT<<4)+uint32(_consts[101])))
	bz = gS
t:
	cV = bz
	goto s
ap:
	o = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o
	if o&3 == 0 {
		V = o
		goto d
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g4 == 0 {
		goto bH
	}
	aL = o + 1
	if aL&3 == 0 {
		V = aL
		goto d
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if g5 == 0 {
		ad = aL
		goto e
	}
	aM = o + 2
	if aM&3 == 0 {
		V = aM
		goto d
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if g6 == 0 {
		ad = aM
		goto e
	}
	cW = 3
	aN = o + cW
	if aN&cW == 0 {
		V = aN
		goto d
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if g7 == 0 {
		ad = aN
		goto e
	}
	bB = o + 4
	if bB&3 != 0 {
		ad = bB
		goto e
	}
	V = bB
d:
	cX = V - 5
	cY = V - 4
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 4
	c0 = cX + cZ
	bC = cY + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	c2 = -2139062144
	if (16843008-c1|c1)&c2 == c2 {
		cX = c0
		cY = bC
		goto bI
	}
	c3 = c0
	bD = bC
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = 1
	c5 = c3 + c4
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if g8 != 0 {
		c3 = c5
		bD = bD + c4
		goto bJ
	}
	ad = c5
e:
	c6 = ad - o
bK:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = c6
	c7 = w + 16
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if g9&32 != 0 {
		goto bL
	}
	c8 = c7
bM:
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	hb = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = hb
	m.G0 = F + 16
	m.StepsLeft = b
	return
bH:
	c6 = 0
	goto bK
bL:
	ha = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = ha
	goto bM
aq:
	c9 = 1
	hd = m.G1
	if hd == 2 {
		goto bN
	}
	aT = ae
	bF = c9
	bG = c9
bO:
	hl = m.G1
	if hl == 2 {
		goto bP
	}
	bH = 0
bQ:
	hs = m.G1
	da = 0
	if base.B2i32(hs == da)|base.B2i32(bH == da) != 0 {
		goto bR
	}
	bI = aT
bS:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(bH == 1) != 0 {
		goto bT
	}
bU:
	hx = m.G1
	if hx == 0 {
		goto bV
	}
bW:
	hH = m.G1
	if hH == 1 {
		x = ae
		y = aO
		z = aP
		A = aQ
		B = aR
		C = aS
		D = 7
		goto a
	}
	goto ar
bN:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bE)))
	hj = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aT = hi
	bF = hj
	bG = hk
	goto bO
u:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dd
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dc
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bG
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	goto bW
bP:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bH = hr
	goto bQ
bR:
	m.StepsLeft = b - 1
	ht = Fn10703(m, aT, bF, bG)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		dc = aT
		dd = 0
		goto u
	}
	bI = ht
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5130(m, bI)
	a = m.M
	b = m.StepsLeft
	db = 1
	hw = m.G1
	if hw == db {
		dc = bI
		dd = db
		goto u
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
