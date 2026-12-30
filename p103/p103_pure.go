package p103

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p93"
	"unsafe"
)

func Fn467(m *base.Module, l0 int32) int32 {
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
	bl = Fn9960(m, 25220939, 4)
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
	bp = Fn10848(m, q, Y, aF, aF)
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
	bv = Fn9960(m, 25227753, 3)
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
	bz = Fn10848(m, q, Z, aI, aI)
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
	bF = Fn9960(m, 25170189, aK)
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
	bJ = Fn10848(m, q, P, aL, aL)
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
	Fn476(m, x, float64(-1), Q, aa)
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
	ac = 25600836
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
	aP = Fn11107(m)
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
	cg = Fn5627(m, aq, an, ao, ac)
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
	Fn5620(m, c, T)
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
	if ad == 25600836 {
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
	Fn5090(m, W, 25600836)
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
	Fn481(m, ae, float64(2.299161e+06))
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
	Fn5091(m, c, 25261317)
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
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ci, cj, ck, cl, cm, u, cn, co, cp, cq, cr, cs, ct, cu, W int32
	var I, d, bA, bB, aN, aO, z, cv, cw, cx, cy, cz, cA, cB, g, cC int32
	var cD, aP, c, X, cE, bC, bD, bE, cF, cG, aQ, cH, cI, Y, aR, cJ int32
	var bF, Z, A, aS, e, cK, aT, cL, cM, aU, cN, bG, cO, bH, cP, aa int32
	var aV, h, cQ, cR, cS, r, cT, J, cU, cV, bI, bJ, aW, ab, s, cW int32
	var ac, aX, aY, cX, cY, cZ, bK, c0, bL, bM, c1, C, c2, f, ad, c3 int32
	var c4, c5, ae, c6, c7, bN, aZ, bO, c8, c9, da, af, ag, db, bP, dc int32
	var dd, de, df, dg, a0, dh, di, dj, ah, ai, bQ, dk, dl, dm, dn, do int32
	var dp, dq, bR, dr, ds, bS, K, dt, bT, du, dv, a1, dw, dx, dy, dz int32
	var bU, dA, dB, bV, a2, dC, dD, dE, dF, dG, dH, a3, dI, dJ, dK, bW int32
	var dL, aj, dM, ak, dN, dO, bX, a4, bY, dP, dQ, dR, al, L, dS, a5 int32
	var dT, dU, dV, dW, dX, N, dY, dZ, d0, d1, d2, t, O, v, bZ, D int32
	var d3, d4, d5, d6, d7, d8, d9, P, ea, Q, eb, ec, a6, a7, ed, b0 int32
	var ee, ef, E, eg, b1, eh, w, R, ei, ej, ek, b2, el, em, b3, en int32
	var a8, eo, ep, am, eq, er, es, b4, b5, et, S, an, ao, eu, ev, ew int32
	var ap, aq, ar, as, ex, ey, ez, eA, eB, eC, T, eD, eE, eF, at, eG int32
	var a9, eH, au, ba, eI, bb, eJ, eK, eL, eM, eN, bc, eO, eP, eQ, av int32
	var b6, b7, eR, eS, eT, eU, eV, eW, eX, aw, eY, eZ, bd, x, ax, e0 int32
	var b8, e1, e2, F, e3, e4, ay, e5, e6, az, aA, e7, b9, e8, e9, U int32
	var G, fa, fb, aB, fc, fd, fe, be, bf, ff, bg, bh, bi, bj, fg, fh int32
	var fi, fj, fk, fl, bk, fm, fn, fo, ca, fp, cb, cc, V, H, fq, aC int32
	var fr, cd, aD, ce, cf, fs, ft, bl, cg, aE, aF, aG, fu, fv, fw, bm int32
	var fx, bn, bo, bp, bq, br, fy, fz, fA, ch, bs, aH, aI, aJ, aK, fB int32
	var aL, fC, fD, fE, bt, fF, aM, bu, bv, bw, bx, by, bz, fG, fH, fI int32
	var i, j, k, l, n, o, p, q, fJ, fK, fL, fM, fN, fO, y, fP int32
	var fQ, fR int32
	var fS int64
	_ = ej
	B = 0
	ci = m.G1
	if ci == 2 {
		goto l
	}
	W = l0
	I = l1
	d = l2
	bA = B
	bB = B
	aN = B
	aO = B
	z = B
m:
	cv = m.G1
	if cv == 2 {
		goto n
	}
	g = B
o:
	cC = m.G1
	if cC == 0 {
		goto p
	}
	c = bA
	X = bB
q:
	cE = m.G1
	bC = 0
	if base.B2i32(cE == bC)|base.B2i32(g == bC) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	Z = W
	A = X
	aS = aN
	e = aO
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	aa = Z
	aV = I
	h = aS
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	r = aa
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	J = r & 3
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	aW = J
	ab = A
	s = z
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	aY = aW
G:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	bK = aY
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	f = bK
	ad = ab
M:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	c5 = m.G1
	if c5 != 0 {
		goto P
	}
	ae = base.B2i32(d == 0)
Q:
	c6 = m.G1
	if c6 == 0 {
		goto R
	}
	af = ae
	ag = ad
S:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	aj = af
U:
	dM = m.G1
	if dM != 0 {
		goto V
	}
	ak = base.B2i32(aj != 2)
W:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	al = aj
	L = ak
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	a9 = al
aa:
	eH = m.G1
	if eH == 0 {
		cc = a9
		V = L
		H = 3
		goto ab
	}
	au = a9
	ba = L
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	cb = h
ae:
	cc = au
	V = ba
	H = cb
ab:
	fq = m.G1
	if fq == 0 {
		goto af
	}
	aE = cc
	aF = d
	aG = e
ag:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
	bm = aE
ai:
	fx = m.G1
	if fx == 0 {
		bs = bm
		aH = aF
		aI = V
		aJ = H
		aK = aG
		goto f
	}
	bn = bm
	bo = aF
	bp = V
	bq = H
	br = aG
aj:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 9) != 0 {
		goto ak
	}
	ch = bn
al:
	bs = ch
	aH = bo
	aI = bp
	aJ = bq
	aK = br
f:
	fB = m.G1
	if fB == 0 {
		goto am
	}
	aL = bs
an:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
	bt = aL
ap:
	fF = m.G1
	if fF == 0 {
		goto aq
	}
	aM = bt
	bu = f
	bv = aH
	bw = aI
	bx = aJ
	by = aK
	bz = s
g:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
as:
	fI = m.G1
	if fI == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 32
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	W = cn
	I = cu
	d = co
	bA = cp
	bB = cq
	aN = cr
	aO = cs
	z = ct
	goto m
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = q
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 32
	m.StepsLeft = b
	return 0
n:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	g = cB
	goto o
p:
	cD = m.G0
	aP = cD - 48
	m.G0 = aP
	c = aP
	X = aP + 40
	goto q
r:
	bD = 0
	bE = 1
	m.StepsLeft = b - 1
	Fn635(m, X, W, bD, bE)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bE {
		i = W
		j = I
		k = d
		l = X
		n = aN
		o = aO
		p = z
		q = bD
		goto a
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	if d == 0 {
		goto au
	}
	Y = d
av:
	aR = 32
	cJ = base.B2i32(uint32(aR) < uint32(Y))
	if uint32(aR) < uint32(Y) {
		goto aw
	}
	bF = aR
ax:
	Z = bF
	A = c + 40
	aS = cJ
	e = aQ
	goto u
au:
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Y = cI * 9
	goto av
aw:
	bF = Y
	goto ax
v:
	aT = 1
	m.StepsLeft = b - 1
	Fn635(m, A, I, Z, aT)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aT {
		i = Z
		j = I
		k = d
		l = A
		n = aS
		o = e
		p = z
		q = aT
		goto a
	}
	goto w
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aU
	cN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cN
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	bH = 9
	cP = base.I32_div_u_s((bG+cO)*bH+8, bH)
	aa = cP
	aV = bG
	h = aU
	goto y
z:
	m.StepsLeft = b - 1
	cR = Fn636(m, aa)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = aa
		j = aV
		k = d
		l = A
		n = h
		o = e
		p = z
		q = 2
		goto a
	}
	r = cR
	goto A
B:
	J = aV
	goto C
D:
	if J != 0 {
		aM = r
		bu = J
		bv = d
		bw = A
		bx = h
		by = e
		bz = z
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if cV&31 != 12 {
		aM = r
		bu = J
		bv = d
		bw = A
		bx = h
		by = e
		bz = z
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bJ = bI & -2
	aW = bJ
	ab = bJ
	s = bI
	goto E
F:
	ac = aW
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 25612608 {
		bK = ac
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if aX != 0 {
		ac = aX
		goto ay
	}
	aY = aX
	goto G
H:
	m.StepsLeft = b - 1
	Fn5090(m, ab, 25612608)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = r
		j = aY
		k = d
		l = ab
		n = h
		o = e
		p = s
		q = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bL = r + 20
	bM = s & 1
	if bM == 0 {
		goto az
	}
	C = bL
aA:
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(c2)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	f = C
	ad = bM
	goto M
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	C = c1
	goto aA
N:
	m.StepsLeft = b - 1
	Fn654(m, f, e, h)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = r
		j = f
		k = d
		l = ad
		n = h
		o = e
		p = s
		q = 4
		goto a
	}
	goto O
P:
	ae = r
	goto Q
R:
	if ae != 0 {
		bn = ae
		bo = d
		bp = ad
		bq = h
		br = e
		goto aj
	}
	c7 = m.G0
	bN = 16
	aZ = c7 - bN
	m.G0 = aZ
	m.StepsLeft = b - 1
	bO = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bO
	c8 = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	m.G0 = aZ + bN
	da = *(*int32)(unsafe.Add(a, _consts[5]))
	af = c9
	ag = da
	goto S
T:
	bP = 0
	dc = m.G1
	if dc == 2 {
		goto aB
	}
	ah = af
	ai = ag
	bQ = bP
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	bR = bP
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	K = bQ
aG:
	dt = m.G1
	bT = 0
	if base.B2i32(dt == bT)|base.B2i32(bR == bT) != 0 {
		goto aH
	}
	a1 = ah
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = m.G1
	if dL == 1 {
		i = af
		j = f
		k = d
		l = ag
		n = h
		o = e
		p = s
		q = 5
		goto a
	}
	aj = bW
	goto U
aB:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	di = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ah = dh
	ai = di
	bQ = dj
	goto aC
aK:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ah
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = K
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bW = 0
	goto h
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bR = dq
	goto aE
aF:
	ds = m.G0
	bS = ds - 16
	m.G0 = bS
	K = bS
	goto aG
aH:
	m.StepsLeft = b - 1
	du = Fn5095(m, ah, 27870608)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aK
	}
	a1 = du
	goto aI
aJ:
	if ai == 3249 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	bU = *(*int32)(unsafe.Add(a, uint32(dz+48)))
	if bU == 0 {
		a2 = 2
		goto i
	}
	m.StepsLeft = b - 1
	dA = Fn10002(m, bU, ai, K+12)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dA != 0 {
		goto aM
	}
	bV = 2
aN:
	a2 = bV
i:
	m.G0 = K + 16
	bW = a2
	goto h
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+52)))
	a2 = dy
	goto i
aM:
	bV = dB
	goto aN
V:
	ak = ag
	goto W
X:
	if ak != 0 {
		au = aj
		ba = ak
		goto ac
	}
	dO = m.G0
	bX = 16
	a4 = dO - bX
	m.G0 = a4
	m.StepsLeft = b - 1
	bY = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bY
	dP = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+8)))
	m.G0 = a4 + bX
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	al = dQ
	L = dR
	goto Y
Z:
	a5 = 0
	dT = m.G1
	if dT == 2 {
		goto aO
	}
	t = al
	O = L
	v = 7
	bZ = a5
	D = a5
aP:
	d3 = m.G1
	if d3 == 2 {
		goto aQ
	}
	P = a5
aR:
	ea = m.G1
	if ea != 0 {
		goto aS
	}
	Q = base.B2i32(t == 0)
aT:
	eb = m.G1
	if eb == 0 {
		goto aU
	}
	a7 = Q
aV:
	ed = m.G1
	b0 = 0
	if base.B2i32(ed == b0)|base.B2i32(P == b0) != 0 {
		goto aW
	}
	E = a7
aX:
	eg = m.G1
	if eg == 0 {
		goto aY
	}
	w = t
	R = D
aZ:
	ei = m.G1
	if ei|R == 0 {
		goto a0
	}
	ek = m.G1
	if w != 0 {
		goto a1
	}
	b2 = 1
a2:
	if b2 != 0 {
		goto a3
	}
	am = w
a4:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(P == 2) != 0 {
		goto a5
	}
	b4 = am
a6:
	b5 = b4
a7:
	et = m.G1
	if et == 0 {
		goto a8
	}
	S = b5
	an = E
	ao = R
d:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(P == 3) != 0 {
		goto a9
	}
ba:
	ew = m.G1
	if ew == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eG = m.G1
	if eG == 1 {
		i = al
		j = f
		k = d
		l = L
		n = h
		o = e
		p = s
		q = 6
		goto a
	}
	a9 = at
	goto aa
aO:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 20
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	t = dY
	O = d2
	v = dZ
	bZ = d0
	D = d1
	goto aP
c:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = as
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = ar
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	at = 0
	goto b
aQ:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	P = d9
	goto aR
aS:
	Q = bZ
	goto aT
aU:
	if Q != 0 {
		S = t
		an = Q
		ao = D
		goto d
	}
	if t&3 != 0 {
		S = t
		an = Q
		ao = D
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	a6 = ec & 8
	if a6 != 0 {
		S = t
		an = a6
		ao = D
		goto d
	}
	a7 = a6
	goto aV
aW:
	m.StepsLeft = b - 1
	ee = Fn5095(m, t, 27870608)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		ap = t
		aq = a7
		ar = D
		as = 0
		goto c
	}
	E = ee
	goto aX
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if O != 3249 {
		eh = *(*int32)(unsafe.Add(a, uint32(b1+48)))
		w = eh
		R = base.B2i32(v != 2)
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b1+52))) = v
	at = v
	goto b
a0:
	if w == 0 {
		b5 = w
		goto a7
	}
	m.StepsLeft = b - 1
	ej = Fn10005(m, w, O)
	a = m.M
	b = m.StepsLeft
	at = v
	goto b
a1:
	b2 = ek
	goto a2
a3:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(P == 1) != 0 {
		goto bc
	}
	a8 = w
bd:
	eo = m.G1
	if eo == 0 {
		goto be
	}
bf:
	am = a8
	goto a4
bc:
	m.StepsLeft = b - 1
	em = Fn9997(m, 0)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	en = m.G1
	if en == b3 {
		ap = w
		aq = E
		ar = R
		as = b3
		goto c
	}
	a8 = em
	goto bd
be:
	ep = *(*int32)(unsafe.Add(a, uint32(E+24)))
	*(*int32)(unsafe.Add(a, uint32(ep+48))) = a8
	goto bf
a5:
	m.StepsLeft = b - 1
	er = Fn10003(m, am, O, v)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ap = am
		aq = E
		ar = R
		as = 2
		goto c
	}
	b4 = er
	goto a6
a8:
	at = v
	goto b
a9:
	m.StepsLeft = b - 1
	Fn5193(m, S, 25196362, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ap = S
		aq = an
		ar = ao
		as = 3
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bb = 0
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	av = au
	b6 = bb
	b7 = bb
bh:
	eR = m.G1
	if eR == 2 {
		goto bi
	}
	aw = bb
bj:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
	x = b6
	ax = b7
bl:
	e0 = m.G1
	b8 = 0
	if base.B2i32(e0 == b8)|base.B2i32(aw == b8) != 0 {
		goto bm
	}
	F = av
bn:
	e3 = m.G1
	if e3 == 0 {
		goto bo
	}
	ay = ax
bp:
	e5 = m.G1
	if e5 == 0 {
		goto bq
	}
	az = F
	aA = x
br:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aw == 1) != 0 {
		goto bs
	}
bt:
	e9 = m.G1
	if e9 == 0 {
		goto bu
	}
	U = az
	G = aA
bv:
	fa = m.G1
	if fa == 0 {
		goto bw
	}
	aB = U
bx:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aw == 2) != 0 {
		goto by
	}
bz:
	fe = m.G1
	if fe == 0 {
		goto bA
	}
	be = aB
	bf = G
j:
	ff = m.G1
	if ff == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fp = m.G1
	if fp == 1 {
		i = au
		j = f
		k = d
		l = ba
		n = h
		o = e
		p = s
		q = 7
		goto a
	}
	cb = ca
	goto ae
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bc)))
	eP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	av = eO
	b6 = eQ
	b7 = eP
	goto bh
e:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bj
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	ca = 0
	goto k
bi:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aw = eX
	goto bj
bk:
	eZ = m.G0
	bd = eZ - 32
	m.G0 = bd
	x = bd
	ax = bd + 28
	goto bl
bm:
	m.StepsLeft = b - 1
	e1 = Fn7447(m, av, ax)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bg = av
		bh = x
		bi = ax
		bj = 0
		goto e
	}
	F = e1
	goto bn
bo:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ay = base.B2i32(e4 == 0)
	goto bp
bq:
	if ay != 0 {
		U = F
		G = x
		goto bv
	}
	if 4294934527 < uint32(F) {
		be = F
		bf = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = F
	e6 = *(*int32)(unsafe.Add(a, _consts[6]))
	az = e6
	aA = x + 16
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5050(m, az, 25367583, aA)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	e8 = m.G1
	if e8 == b9 {
		bg = az
		bh = aA
		bi = ay
		bj = b9
		goto e
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if uint32(U) < 65536 {
		be = U
		bf = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = fb
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5050(m, aB, 25367636, G)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bg = aB
		bh = G
		bi = ay
		bj = 2
		goto e
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.G0 = bf + 32
	ca = be & 65535
	goto k
af:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aC == 0 {
		bs = aC
		aH = d
		aI = V
		aJ = H
		aK = e
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cd = fr*-9 + d
	if 10 <= uint32(aC) {
		goto bC
	}
	bl = cd
	cg = e
bD:
	aE = bl + 8
	aF = bl
	aG = cg
	goto ag
bC:
	aD = aC
	ce = cd
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = ce - 1
	fs = base.B2i32(99 < uint32(aD))
	ft = base.I32_div_u_s(aD, int32(10))
	if 99 < uint32(aD) {
		aD = ft
		ce = cf
		goto bE
	}
	bl = cf
	cg = fs
	goto bD
ah:
	m.StepsLeft = b - 1
	fv = Fn734(m, f, H, aE)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		i = aE
		j = f
		k = aF
		l = V
		n = H
		o = aG
		p = s
		q = 8
		goto a
	}
	bm = fv
	goto ai
ak:
	m.StepsLeft = b - 1
	fz = Fn752(m, f, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = bn
		j = f
		k = bo
		l = bp
		n = bq
		o = br
		p = s
		q = 9
		goto a
	}
	ch = fz
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	fS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fS
	aL = c + 8
	goto an
ao:
	m.StepsLeft = b - 1
	fD = Fn726(m, aL)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		i = aL
		j = f
		k = aH
		l = aI
		n = aJ
		o = aK
		p = s
		q = 10
		goto a
	}
	bt = fD
	goto ap
aq:
	m.G0 = c + 48
	m.StepsLeft = b
	return bt
ar:
	m.StepsLeft = b - 1
	Fn5091(m, aM, 25241863)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		i = aM
		j = bu
		k = bv
		l = bw
		n = bx
		o = by
		p = bz
		q = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[7]))))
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
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[7]))))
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
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[7]))))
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
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[7]))))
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
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[7]))))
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
	S = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[7]))))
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
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[7]))))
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
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[7]))))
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
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[7]))))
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
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[7]))))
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
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[7]))))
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
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[7]))))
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[7]))))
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
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[7]))))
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
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[7]))))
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
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[7]))))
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
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[7]))))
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
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[7]))))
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[7]))))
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
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[7]))))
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[7]))))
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[7]))))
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
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[7]))))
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
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cB = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = cB
	as = ar
	goto aE
aF:
	aV = 0
	m.StepsLeft = b - 1
	Fn5050(m, Y, 25235264, aV)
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
	cG = Fn5967(m)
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
	Fn5958(m, o, 755, o)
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
	Fn10813(m, Z, 0, a0)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 749
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	d = c3 - 1
	ad = l + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn5740(m, 747, ad)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	da = Fn9960(m, 25238671, 21)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = aB
	goto a4
B:
	if E&1 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	de = Fn9968(m, E)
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
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	af = dw
	goto bc
bd:
	aC = 1
	m.StepsLeft = b - 1
	dy = Fn4188(m, af, aC, aC)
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
	dN = Fn6004(m, c, F, H)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[12]))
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
	dT = Fn9960(m, 25238669, 23)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = aD
	goto bm
O:
	if J&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	dX = Fn9968(m, J)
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
	ef = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = ef
	goto bu
bv:
	aE = 1
	m.StepsLeft = b - 1
	eh = Fn4188(m, ah, aE, aE)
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
	ew = Fn6004(m, c, K, N)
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
	ez = *(*int32)(unsafe.Add(a, _consts[13]))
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
	eC = Fn9960(m, 25238646, 22)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = aF
	goto bE
ab:
	if P&1 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	eG = Fn9968(m, P)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = eZ
	goto bM
bN:
	aG = 1
	m.StepsLeft = b - 1
	e1 = Fn4188(m, aj, aG, aG)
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
	fg = Fn6004(m, c, Q, S)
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
	fj = *(*int32)(unsafe.Add(a, _consts[14]))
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
	fm = Fn9960(m, 25238602, 15)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = aH
	goto bW
ao:
	if U&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	fq = Fn9968(m, U)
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
	fI = *(*int32)(unsafe.Add(a, _consts[11]))
	an = fI
	goto b6
b7:
	aI = 1
	m.StepsLeft = b - 1
	fK = Fn4188(m, an, aI, aI)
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
	fZ = Fn6004(m, c, ak, aJ)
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
func Fn1446(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, b, A, ap, bh, B, aq, ar, bi, g, s, h, C, S, D, t int32
	var bj, T, as, U, bk, bl, i, bm, bn, bo, bp, bq, br, bs, bt, j int32
	var E, V, W, at, bu, bv, bw, au, av, aw, bx, ax, by, ay, az, aA int32
	var bz, X, bA, bB, aB, aC, aD, aE, bC, bD, bE, aF, u, bF, bG, bH int32
	var bI, bJ, aG, bK, aH, bL, F, bM, aI, aJ, aK, bN, aL, aM, bO, G int32
	var aN, Y, aO, bP, Z, aP, aa, aQ, ab, bQ, bR, z, bS, bT, aR, bU int32
	var bV, ac, bW, bX, ad, aS, bY, aT, bZ, k, v, l, H, ae, I, w int32
	var b0, af, aU, ag, b1, b2, n, b3, b4, b5, b6, b7, b8, b9, ca, o int32
	var J, ah, ai, aV, cb, cc, cd, aW, aX, aY, ce, aZ, cf, d, cg, ch int32
	var K, ci, L, a0, cj, a1, a2, N, a3, O, ck, cl, e, a4, cm, p int32
	var x, P, aj, Q, y, cn, ak, a5, al, co, cp, q, cq, cr, cs, ct int32
	var cu, cv, cw, cx, r, R, am, an, a6, cy, cz, cA, a7, a8, a9, cB int32
	var ba, cC, f, cD, ao int32
	var bb, bc, cE, cF, cG, cH, cI, bd, cJ, be, cK, cL, cM, cN, cO, cP int64
	var bf, cQ, cR, cS, cT, cU, cV int64
	bg = m.G0
	b = bg - 80
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ap = A - 24
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bh != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bL != 0 {
		K = 0
		goto b
	}
	F = l0 + 112
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if bM == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	cJ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aK <= aL {
		K = 1
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aM == bO {
		goto l
	}
	ad = aM
	aS = aL
m:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ad + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aK
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	cK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cK
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aT == bZ {
		goto n
	}
	d = aT
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cg
	cL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cO
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = base.B2i32(ch == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ci + L
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = a0 + L
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cj - L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = l0 + 112
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if 0 <= base.I32_extend8_s(N) {
		O = L
		goto c
	}
	if N&224 == 192 {
		O = 2
		goto c
	}
	if N&240 == 224 {
		O = 3
		goto c
	}
	if N&248 == 240 {
		goto p
	}
	a3 = 0
q:
	O = a3
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = O + a2
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	cQ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cl
	cR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cR
	e = l0 + 148
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a4 == cm {
		goto r
	}
	f = a4
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	cS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cV
	cD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cD
	ao = 1
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return ao
a:
	ao = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	B = A - 12
	bc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bc
	aq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ar == bi {
		goto u
	}
	ay = ar
v:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aA = 40
	bz = base.I32_div_s(ay-az, aA)
	X = A - 16
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aB = bA - bB
	aC = (bz - aB) * aA
	if aC != 0 {
		goto w
	}
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aF = 40
	u = bC + (bD-bE)*aF
	cE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = cH
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(u))) = 16
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bG + aF
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	bI = *(*int32)(unsafe.Add(a, uint32(A-4)))
	cI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	aG = 8
	m.StepsLeft = c - 1
	bK = Fn1455(m, l0, bI, bH, aG, b+aG)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH
	K = aH
	goto b
u:
	g = l0 + 136
	s = l0 + 144
	h = l0 + 148
	C = l0 + 140
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != bj {
		j = S
		E = t
		V = D
		goto f
	}
	if S != D {
		j = S
		E = t
		V = D
		goto f
	}
	T = 1
	as = (D - t) << (uint(T) % 32)
	if uint32(as) <= uint32(T) {
		goto y
	}
	U = as
z:
	if t != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	bl = Fn12704(m, U)
	a = m.M
	c = m.StepsLeft
	i = bl
B:
	if i == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i + (bm - bn)
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + (bo - bp)
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i + (bq-br)<<1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	j = bs
	E = i
	V = bt
f:
	if j == V {
		goto D
	}
E:
	ax = 1
F:
	if ax == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = by
	goto v
y:
	U = T
	goto z
A:
	m.StepsLeft = c - 1
	bk = Fn12710(m, t, U)
	a = m.M
	c = m.StepsLeft
	i = bk
	goto B
C:
	ax = 0
	goto F
D:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == W {
		goto G
	}
	at = j - W
	if at != 0 {
		goto H
	}
I:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	au = bv
	av = bu
	aw = bw
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = aw - au + av
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	goto E
G:
	au = j
	av = E
	aw = j
	goto J
H:
	base.MemoryCopy(m, E, W, at)
	goto I
w:
	aD = 40
	aE = az + aB*aD
	base.MemoryCopy(m, aE+aD, aE, aC)
	goto x
k:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25173910
	bd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aJ
	ao = aI
	goto d
l:
	G = l0 + 160
	aN = l0 + 168
	Y = l0 + 164
	aO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = bP - Z
	if 1073741822 < aP {
		ac = aO
		goto g
	}
	aa = 1
	aQ = aP << (uint(aa) % 32)
	if uint32(aQ) <= uint32(aa) {
		goto K
	}
	ab = aQ
L:
	if Z != 0 {
		goto M
	}
	m.StepsLeft = c - 1
	bR = Fn12704(m, ab)
	a = m.M
	c = m.StepsLeft
	z = bR
N:
	if z == 0 {
		ac = aO
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aN)))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z + (bS - bT)
	aR = 1
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z + (bU-bV)<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = z
	ac = aR
g:
	if ac == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ad = bX
	aS = bW
	goto m
K:
	ab = aa
	goto L
M:
	m.StepsLeft = c - 1
	bQ = Fn12710(m, Z, ab)
	a = m.M
	c = m.StepsLeft
	z = bQ
	goto N
n:
	k = l0 + 136
	v = l0 + 144
	l = l0 + 148
	H = l0 + 140
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != b0 {
		o = ae
		J = w
		ah = I
		goto h
	}
	if ae != I {
		o = ae
		J = w
		ah = I
		goto h
	}
	af = 1
	aU = (I - w) << (uint(af) % 32)
	if uint32(aU) <= uint32(af) {
		goto O
	}
	ag = aU
P:
	if w != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	b2 = Fn12704(m, ag)
	a = m.M
	c = m.StepsLeft
	n = b2
R:
	if n == 0 {
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n + (b3 - b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + (b5 - b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n + (b7-b8)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	o = b9
	J = n
	ah = ca
h:
	if o == ah {
		goto T
	}
U:
	aZ = 1
V:
	if aZ == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	d = cf
	goto o
O:
	ag = af
	goto P
Q:
	m.StepsLeft = c - 1
	b1 = Fn12710(m, w, ag)
	a = m.M
	c = m.StepsLeft
	n = b1
	goto R
S:
	aZ = 0
	goto V
T:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if o == ai {
		goto W
	}
	aV = o - ai
	if aV != 0 {
		goto X
	}
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = cc
	aX = cb
	aY = cd
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aY - aW + aX
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	goto U
W:
	aW = o
	aX = J
	aY = o
	goto Z
X:
	base.MemoryCopy(m, J, ai, aV)
	goto Y
p:
	a3 = 4
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
r:
	p = l0 + 136
	x = l0 + 144
	P = l0 + 140
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != cn {
		r = aj
		R = y
		am = Q
		goto i
	}
	if aj != Q {
		r = aj
		R = y
		am = Q
		goto i
	}
	ak = 1
	a5 = (Q - y) << (uint(ak) % 32)
	if uint32(a5) <= uint32(ak) {
		goto ab
	}
	al = a5
ac:
	if y != 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	cp = Fn12704(m, al)
	a = m.M
	c = m.StepsLeft
	q = cp
ae:
	if q == 0 {
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q + (cq - cr)
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + (cs - ct)
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q + (cu-cv)<<1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	r = cw
	R = q
	am = cx
i:
	if r == am {
		goto ag
	}
ah:
	ba = 1
ai:
	if ba == 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	f = cC
	goto s
ab:
	al = ak
	goto ac
ad:
	m.StepsLeft = c - 1
	co = Fn12710(m, y, al)
	a = m.M
	c = m.StepsLeft
	q = co
	goto ae
af:
	ba = 0
	goto ai
ag:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if r == an {
		goto aj
	}
	a6 = r - an
	if a6 != 0 {
		goto ak
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = cz
	a8 = cy
	a9 = cA
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 - a7 + a8
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	goto ah
aj:
	a7 = r
	a8 = R
	a9 = r
	goto am
ak:
	base.MemoryCopy(m, R, an, a6)
	goto al
}
func Fn1522(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9531(m, g)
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
	ds = Fn5095(m, g, 25743740)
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
	Fn5194(m, g)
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
	dC = *(*int32)(unsafe.Add(a, _consts[15]))
	at = dC
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5050(m, at, 25238196, 0)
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
	dH = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = dH
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5050(m, aY, 25252107, 0)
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
	Fn9531(m, v)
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
	Fn9531(m, r)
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
	eo = Fn5095(m, r, 25743740)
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
	Fn5194(m, K)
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
	ez = *(*int32)(unsafe.Add(a, _consts[15]))
	aw = ez
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn5050(m, aw, 25238196, 0)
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
	eE = *(*int32)(unsafe.Add(a, _consts[15]))
	a3 = eE
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5050(m, a3, 25291818, 0)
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
	eY = Fn10848(m, e, 38, bZ, ay)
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
	e3 = Fn7421(m, L)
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
	fo = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	fp = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	a9 = fo
	ba = fp
	goto bW
bX:
	m.StepsLeft = b - 1
	fr = Fn9487(m, a9, aB, a8, ba)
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
	fZ = Fn7636(m, y, 5, 25250488, 3377)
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
	Fn9531(m, h)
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
	gz = Fn5095(m, h, 25743740)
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
	Fn5194(m, h)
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
	gJ = *(*int32)(unsafe.Add(a, _consts[15]))
	aI = gJ
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn5050(m, aI, 25238196, 0)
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
	gO = *(*int32)(unsafe.Add(a, _consts[15]))
	bj = gO
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5050(m, bj, 25252107, 0)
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
	Fn9531(m, P)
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
	Fn9531(m, s)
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
	ht = Fn5095(m, s, 25743740)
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
	Fn5194(m, T)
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
	hE = *(*int32)(unsafe.Add(a, _consts[15]))
	aK = hE
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn5050(m, aK, 25238196, 0)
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
	hJ = *(*int32)(unsafe.Add(a, _consts[15]))
	bo = hJ
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5050(m, bo, 25291818, 0)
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
	Fn1553(m, j, aM, aN)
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
	h6 = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = h6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5050(m, aO, 25250012, 0)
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
	ib = *(*int32)(unsafe.Add(a, _consts[15]))
	bz = ib
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5050(m, bz, 25250012, 0)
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
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cd, ce, cf, cg, ch, t, ci, cj, ck, cl, cm, cn, co, cp, f int32
	var g, r, C, D, bd, be, E, cq, cr, cs, ct, cu, cv, cw, e, cx int32
	var cy, bf, w, s, cz, cA, bg, bh, aB, F, G, cB, H, bi, aC, aD int32
	var aE, cC, bj, cD, cE, bk, aF, cF, bl, cG, aG, cH, cI, bm, aH, bn int32
	var cJ, cK, c, V, I, h, cL, bo, cM, aI, cN, cO, cP, cQ, cR, bp int32
	var cS, cT, x, bq, cU, cV, cW, cX, cY, cZ, c0, aJ, c1, br, W, bs int32
	var c2, X, c3, bt, c4, c5, aK, c6, J, bu, c7, c8, aL, c9, da, bv int32
	var db, bw, dc, bx, by, bz, dd, de, df, dg, dh, di, bA, dj, dk, dl int32
	var aM, bB, dm, Y, dn, bC, y, d, do, bD, dp, q, Z, z, dq, dr int32
	var ds, aa, dt, du, bE, aN, dv, dw, dx, ab, dy, ac, ad, dz, dA, dB int32
	var bF, bG, ae, dC, dD, af, dE, ag, dF, dG, dH, dI, dJ, dK, bH, dL int32
	var dM, ah, aO, dN, dO, dP, dQ, dR, dS, dT, dU, bI, bJ, dV, dW, bK int32
	var dX, dY, dZ, d0, d1, d2, d3, bL, d4, d5, d6, bM, d7, K, d8, d9 int32
	var ea, eb, ec, ed, ai, aj, ak, ee, ef, eg, aP, eh, bN, bO, bP, al int32
	var am, an, ei, ej, L, ek, aQ, el, em, en, eo, ep, ao, eq, er, es int32
	var et, aR, ap, bQ, bR, eu, ev, ew, ex, ey, ez, eA, bS, eB, eC, aS int32
	var bT, aT, aU, eD, bU, bV, eE, eF, bW, eG, eH, eI, eJ, eK, eL, eM int32
	var aq, eN, eO, eP, bX, eQ, aV, eR, ar, eS, bY, aW, eT, aX, bZ, eU int32
	var eV, eW, eX, eY, A, eZ, e0, e1, e2, e3, e4, aY, aZ, a0, a1, N int32
	var b0, e5, e6, e7, e8, e9, fa, fb, b1, fc, fd, a2, a3, fe, b2, ff int32
	var fg, b3, fh, fi, fj, fk, fl, fm, fn, B, fo, fp, fq, b4, fr, b5 int32
	var b6, fs, O, P, Q, R, S, T, ft, fu, fv, b7, as, at, a4, a5 int32
	var a6, fw, fx, au, fy, fz, fA, U, av, aw, ax, ay, az, fB, b8, fC int32
	var fD, fE, fF, fG, a7, fH, fI, fJ, aA, a8, a9, fK, fL, fM, fN, fO int32
	var fP, fQ, ba, fR, b9, fS, fT, bb, fU, ca, fV, fW, cb, cc, fX, fY int32
	var fZ, f0, f1, f2, bc, f3, f4, f5, f6, f7, i, j, k, l, n, o int32
	var p, f8, f9, ga, gb, gc, gd, u, ge, gf, gg int32
	v = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	f = l0
	g = l1
	r = l2
	C = v
	D = v
	bd = v
	be = v
	E = v
l:
	cq = m.G1
	if cq == 2 {
		goto m
	}
	e = v
n:
	cx = m.G1
	if cx == 0 {
		goto o
	}
	w = bd
	s = be
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	aB = C
	F = D
	G = w
r:
	cB = m.G1
	if cB == 0 {
		goto s
	}
	aD = aB
	aE = E
t:
	cC = m.G1
	bj = 0
	if base.B2i32(cC == bj)|base.B2i32(e == bj) != 0 {
		goto u
	}
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	bk = aD
	aF = aE
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	c = bk
	V = F
	I = G
	h = aF
z:
	cL = m.G1
	if h != 0 {
		goto A
	}
	bo = 1
B:
	if bo == 0 {
		y = f
		d = V
		goto e
	}
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	Y = V
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	y = f
	d = Y
e:
	do = m.G1
	if do == 0 {
		goto F
	}
	q = y
	Z = g
	z = I
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	aa = Z
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	aN = aa
K:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	ab = aN
O:
	dy = m.G1
	if dy == 0 {
		goto P
	}
	ac = ab
	ad = z
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	bF = ac
S:
	bG = bF
	ae = ad
T:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	af = bG
V:
	dE = m.G1
	if dE == 0 {
		goto W
	}
	ag = af
X:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	K = d
Z:
	d8 = m.G1
	if d8 == 0 {
		goto aa
	}
	ai = ag
	aj = ae
	ak = h
ab:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	aP = ai
ad:
	eh = m.G1
	if eh == 0 {
		goto ae
	}
	bO = aP
af:
	bP = bO
	al = K
	am = aj
	an = ak
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	L = bP
ai:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	aV = q
ak:
	eR = m.G1
	if eR != 0 {
		goto al
	}
	ar = base.B2i32(aV == 0)
am:
	eS = m.G1
	if eS == 0 {
		goto an
	}
	aW = ar
ao:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	b5 = aW
aq:
	b6 = b5
ar:
	fs = m.G1
	if fs == 0 {
		goto as
	}
	O = b6
	P = L
	Q = c
	R = al
	S = am
	T = an
b:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	fv = m.G1
	if fv == 0 {
		goto av
	}
	b7 = O
	as = P
	at = Q
	a4 = R
	a5 = S
	a6 = T
aw:
	fw = m.G1
	if fw == 0 {
		goto ax
	}
	au = b7
ay:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
aA:
	fA = m.G1
	if fA == 0 {
		goto aB
	}
	U = au
	av = as
	aw = at
	ax = a4
	ay = a5
	az = a6
c:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 11) != 0 {
		goto aC
	}
aD:
	f7 = m.G1
	if f7 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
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
	f = ci
	g = cp
	r = cj
	C = ck
	D = cm
	bd = cl
	be = cn
	E = co
	goto l
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = p
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 32
	m.StepsLeft = b
	return 0
m:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	e = cw
	goto n
o:
	cy = m.G0
	bf = cy - 16
	m.G0 = bf
	w = base.B2i32(r == 0)
	s = bf
	goto p
q:
	if w != 0 {
		O = f
		P = g
		Q = C
		R = D
		S = w
		T = E
		goto b
	}
	if r&3 != 0 {
		O = f
		P = g
		Q = C
		R = D
		S = w
		T = E
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if cA&31 != 12 {
		O = f
		P = g
		Q = C
		R = D
		S = w
		T = E
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bh = bg & -2
	aB = bh
	F = bg
	G = bh
	goto r
s:
	H = aB
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = base.B2i32(H == 27705872)
	if H == 27705872 {
		bk = H
		aF = bi
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if aC != 0 {
		H = aC
		goto aF
	}
	aD = aC
	aE = bi
	goto t
u:
	m.StepsLeft = b - 1
	Fn5090(m, G, 27705872)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = f
		j = g
		k = aD
		l = F
		n = G
		o = aE
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bl = r + 20
	if F&1 == 0 {
		goto aG
	}
	aG = bl
aH:
	if f <= 0 {
		U = f
		av = g
		aw = aG
		ax = F
		ay = G
		az = aF
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f<<2+g-4)))
	cI = m.G0
	bm = 16
	aH = cI - bm
	m.G0 = aH
	m.StepsLeft = b - 1
	bn = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bn
	cJ = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	cK = Fn10794(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bm
	c = aG
	V = 2
	I = cH
	h = base.B2i32(cK == 0)
	goto z
aG:
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	aG = cG
	goto aH
A:
	bo = cL
	goto B
C:
	aI = 0
	cN = m.G1
	if cN == 2 {
		goto aI
	}
	x = I
	bq = aI
aJ:
	cU = m.G1
	if cU == 2 {
		goto aK
	}
	aJ = aI
aL:
	c1 = m.G1
	if c1 == 0 {
		goto aM
	}
	W = bq
	bs = aI
aN:
	c2 = m.G1
	if c2 == 0 {
		goto aO
	}
	X = W
aP:
	c3 = m.G1
	bt = 0
	if base.B2i32(c3 == bt)|base.B2i32(aJ == bt) != 0 {
		goto aQ
	}
	aK = x
aR:
	c6 = m.G1
	if c6 == 0 {
		goto aS
	}
	J = aK
	bu = X
aT:
	c7 = m.G1
	if c7 == 0 {
		goto aU
	}
	aL = bu
aV:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aJ == 1) != 0 {
		goto aW
	}
	bw = J
aX:
	dc = m.G1
	if dc == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	dm = m.G1
	if dm == bB {
		i = f
		j = g
		k = c
		l = V
		n = I
		o = h
		p = bB
		goto a
	}
	Y = aM
	goto D
aI:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bp)))
	cT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	x = cS
	bq = cT
	goto aJ
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bz
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = by
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aM = 0
	goto d
aK:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aJ = c0
	goto aL
aM:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	W = br
	bs = br & 32768
	goto aN
aO:
	if bs != 0 {
		J = x
		bu = W
		goto aT
	}
	X = int32(uint32(W)>>16) & 15
	goto aP
aQ:
	m.StepsLeft = b - 1
	c4 = Fn5970(m, x, X)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bx = x
		by = X
		bz = 0
		goto f
	}
	aK = c4
	goto aR
aS:
	aM = aK
	goto d
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aL = c8
	goto aV
aW:
	m.StepsLeft = b - 1
	da = Fn5970(m, J, aL)
	a = m.M
	b = m.StepsLeft
	bv = 1
	db = m.G1
	if db == bv {
		bx = J
		by = aL
		bz = bv
		goto f
	}
	bw = da
	goto aX
aY:
	aM = bw
	goto d
E:
	bC = f - 1
	if bC != 0 {
		y = bC
		d = Y
		goto e
	}
	U = 0
	av = g
	aw = c
	ax = Y
	ay = I
	az = h
	goto c
F:
	bD = base.B2i32(y != 1)
	if y != 1 {
		U = y
		av = g
		aw = c
		ax = d
		ay = bD
		az = h
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	q = dp
	Z = c + 20
	z = bD
	goto G
H:
	m.StepsLeft = b - 1
	dr = Fn1784(m, Z, -15, 25340173, 56)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = q
		j = Z
		k = c
		l = d
		n = z
		o = h
		p = 2
		goto a
	}
	aa = dr
	goto I
J:
	if aa != 0 {
		b7 = q
		as = aa
		at = c
		a4 = d
		a5 = z
		a6 = h
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = du | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	aN = bE
	goto K
L:
	m.StepsLeft = b - 1
	Fn1924(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = q
		j = aN
		k = c
		l = d
		n = z
		o = h
		p = 3
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	ab = base.B2i32(d == 2)
	goto O
P:
	if ab != 0 {
		bG = ab
		ae = z
		goto T
	}
	ac = c + 136
	ad = c + 132
	goto Q
R:
	m.StepsLeft = b - 1
	dA = Fn6330(m, d, ad, ac, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = q
		j = ac
		k = c
		l = d
		n = ad
		o = h
		p = 4
		goto a
	}
	bF = dA
	goto S
U:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	af = base.B2i32(dD == 0)
	goto V
W:
	if af != 0 {
		bP = af
		al = d
		am = ae
		an = h
		goto ag
	}
	ag = s + 12
	goto X
Y:
	dG = m.G1
	if dG == 2 {
		goto aZ
	}
	ah = d
	aO = ag
a0:
	dN = m.G1
	dO = m.G1
	if dO == 2 {
		goto a1
	}
	bI = 0
a2:
	if base.B2i32(dN == 0)|base.B2i32(bI == 0) != 0 {
		goto a3
	}
	bK = ah
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d7 = m.G1
	if d7 == 1 {
		i = q
		j = ag
		k = c
		l = d
		n = ae
		o = h
		p = 5
		goto a
	}
	K = bM
	goto Z
aZ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bH)))
	dM = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ah = dL
	aO = dM
	goto a0
a6:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aO
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bM = 0
	goto g
a1:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bI = dU
	goto a2
a3:
	bJ = 0
	m.StepsLeft = b - 1
	dV = Fn10492(m, ah, aO, bJ)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a6
	}
	bK = dV
	goto a4
a5:
	bM = bK
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = K
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ai = ed
	aj = ec
	ak = ea
	goto ab
ac:
	m.StepsLeft = b - 1
	ef = Fn10494(m, ak, aj, K, ai)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		i = q
		j = ai
		k = c
		l = K
		n = aj
		o = ak
		p = 6
		goto a
	}
	aP = ef
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aP
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bN
	bO = bN
	goto af
ah:
	ej = *(*int32)(unsafe.Add(a, _consts[17]))
	L = ej
	goto ai
aj:
	aQ = 0
	el = m.G1
	if el == 2 {
		goto a7
	}
	aR = q
	ap = L
	bQ = aQ
	bR = aQ
a8:
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	bS = aQ
ba:
	eB = m.G1
	if eB == 0 {
		goto bb
	}
	aT = bQ
	aU = bR
bc:
	eD = m.G1
	bU = 0
	if base.B2i32(eD == bU)|base.B2i32(bS == bU) != 0 {
		goto bd
	}
	bW = ap
be:
	eG = m.G1
	if eG == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eQ = m.G1
	if eQ == 1 {
		i = q
		j = L
		k = c
		l = al
		n = am
		o = an
		p = 7
		goto a
	}
	aV = bX
	goto ak
a7:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ao)))
	er = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aR = eq
	ap = er
	bQ = et
	bR = es
	goto a8
bg:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bV
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aT
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bX = 0
	goto h
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bS = eA
	goto ba
bb:
	eC = m.G0
	aS = eC - 16
	m.G0 = aS
	bT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bT
	aT = bT
	aU = aS
	goto bc
bd:
	bV = 0
	m.StepsLeft = b - 1
	eE = Fn10861(m, aT, aR, ap, bV)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bg
	}
	bW = eE
	goto be
bf:
	m.G0 = aU + 16
	bX = bW
	goto h
al:
	ar = aV
	goto am
an:
	if ar != 0 {
		b6 = ar
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	aW = bY
	goto ao
ap:
	aX = 0
	bZ = 2
	eU = m.G1
	if eU == bZ {
		goto bh
	}
	aY = 1210
	aZ = r
	a0 = aX
	a1 = bZ
	N = s
	b0 = aX
bi:
	e5 = m.G1
	if e5 == 2 {
		goto bj
	}
	b1 = aX
bk:
	fc = m.G1
	if fc == 0 {
		goto bl
	}
	a3 = b0
bm:
	fe = m.G1
	b2 = 0
	if base.B2i32(fe == b2)|base.B2i32(b1 == b2) != 0 {
		goto bn
	}
	b3 = N
bo:
	fh = m.G1
	if fh == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		i = aW
		j = L
		k = c
		l = al
		n = am
		o = an
		p = 8
		goto a
	}
	b5 = b4
	goto aq
bh:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 24
	eY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aY = eZ
	aZ = e0
	a0 = e1
	a1 = e2
	N = e3
	b0 = e4
	goto bi
bq:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	b4 = 0
	goto i
bj:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	b1 = fb
	goto bk
bl:
	fd = m.G0
	a2 = fd - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = N
	a3 = a2
	goto bm
bn:
	m.StepsLeft = b - 1
	ff = Fn5264(m, aY, aZ, a0, a1, N)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bq
	}
	b3 = ff
	goto bo
bp:
	m.G0 = a3 + 16
	b4 = b3
	goto i
as:
	m.G0 = s + 16
	m.StepsLeft = b
	return r
at:
	m.StepsLeft = b - 1
	Fn5091(m, r, 25269142)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		i = O
		j = P
		k = Q
		l = R
		n = S
		o = T
		p = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fx = *(*int32)(unsafe.Add(a, uint32(at)+44))
	au = fx
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1897(m, as, au)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		i = au
		j = as
		k = at
		l = a4
		n = a5
		o = a6
		p = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	b8 = 1
	fC = m.G1
	if fC == 2 {
		goto br
	}
	aA = U
	a8 = b8
	a9 = b8
bs:
	fK = m.G1
	if fK == 2 {
		goto bt
	}
	ba = 0
bu:
	fR = m.G1
	b9 = 0
	if base.B2i32(fR == b9)|base.B2i32(ba == b9) != 0 {
		goto bv
	}
	bb = aA
bw:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ba == 1) != 0 {
		goto bx
	}
by:
	fW = m.G1
	if fW == 0 {
		goto bz
	}
bA:
	f6 = m.G1
	if f6 == 1 {
		i = U
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		p = 11
		goto a
	}
	goto aD
br:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 12
	fG = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(a7)))
	fI = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	aA = fH
	a8 = fI
	a9 = fJ
	goto bs
j:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cc
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = a9
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	goto bA
bt:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	ba = fQ
	goto bu
bv:
	m.StepsLeft = b - 1
	fS = Fn10814(m, aA, a8, a9)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cb = aA
		cc = 0
		goto j
	}
	bb = fS
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5224(m, bb)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fV = m.G1
	if fV == ca {
		cb = bb
		cc = ca
		goto j
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2216(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cv, cw, cx, cy, cz, av, cA, cB, cC, bq, aw, o, cD, cE, cF int32
	var cG, cH, cI, cJ, c, cK, cL, p, cM, br, cN, cO, q, cP, cQ, bs int32
	var cR, k, cS, cT, cU, cV, i, cW, cX, h, cY, cZ, c0, c1, c2, c3 int32
	var ax, c4, c5, c6, ay, az, C, c7, c8, c9, da, db, dc, dd, aA, de int32
	var bt, df, dg, D, dh, bu, di, dj, bv, bw, dk, dl, dm, dn, do, dp int32
	var aB, dq, dr, ds, bx, dt, E, du, dv, aC, dw, dx, dy, dz, dA, dB int32
	var dC, by, dD, dE, dF, dG, dH, dI, dJ, bz, dK, dL, dM, aD, bA, bB int32
	var aE, dN, bC, dO, dP, bD, dQ, dR, dS, dT, dU, dV, bE, dW, dX, dY int32
	var dZ, d0, bF, d1, j, d2, bG, d3, d4, d5, d6, d7, d8, d9, bH, ea int32
	var eb, ec, ed, ee, ef, eg, aF, eh, ei, r, ej, bI, ek, bJ, el, em int32
	var aG, en, aH, eo, ep, s, eq, bK, er, es, bL, et, aI, eu, bM, ev int32
	var bN, bO, ew, ex, ey, ez, eA, bP, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, F, eR, bQ, eS, eT, eU, eV, eW int32
	var G, eX, eY, eZ, e0, H, t, aJ, aK, e1, e2, e3, e4, e5, e6, e7 int32
	var I, e8, bR, bS, e9, fa, J, fb, fc, bT, fd, aL, fe, bU, ff, aM int32
	var aN, aO, fg, fh, fi, fj, fk, fl, K, fm, fn, fo, fp, fq, fr, L int32
	var fs, bV, ft, fu, fv, fw, fx, N, fy, fz, fA, fB, O, u, aP, aQ int32
	var fC, fD, fE, fF, fG, fH, fI, P, fJ, bW, bX, fK, fL, Q, fM, fN int32
	var bY, fO, aR, fP, bZ, fQ, aS, aT, aU, fR, fS, fT, fU, fV, fW, R int32
	var fX, fY, fZ, f0, f1, f2, S, f3, b0, f4, f5, f6, f7, f8, T, f9 int32
	var ga, gb, gc, U, v, aV, aW, gd, ge, gf, gg, gh, gi, gj, V, gk int32
	var b1, b2, gl, gm, W, gn, gp, b3, gq, aX, gr, b4, gs, aY, aZ, a0 int32
	var gt, gu, gv, gw, gx, gy, X, gz, gA, gB, gC, gD, gE, Y, gF, b5 int32
	var gG, gH, gI, gJ, gK, Z, gL, gM, gN, gO, aa, w, a1, a2, gP, gQ int32
	var gR, gS, gT, gU, gV, ab, gW, b6, b7, gX, gY, ac, gZ, g0, b8, g1 int32
	var a3, g2, b9, g3, a4, a5, a6, g4, g5, g6, g7, g8, g9, ad, ha, hb int32
	var hc, hd, he, hf, ae, hg, hh, hi, hj, hk, hl, af, hm, hn, ho, hp int32
	var ag, x, a7, a8, hq, hr, hs, ht, hu, hv, hw, ah, hx, ca, cb, hy int32
	var hz, ai, hA, hB, cc, hC, a9, hD, cd, hE, ba, bb, bc, hF, hG, hH int32
	var hI, hJ, hK, aj, hL, hM, hN, hO, hP, hQ, l, hR, ce, hS, hT, hU int32
	var hV, hW, bd, hX, hY, hZ, ak, be, cf, h0, h1, h2, h3, h4, h5, h6 int32
	var cg, h7, h8, bf, h9, ch, ci, ia, ib, cj, ic, id, ie, ig, ih, ii int32
	var ij, bg, ik, il, im, ck, in, al, io, ip, iq, y, ir, is, it, iu int32
	var am, iv, iw, ix, iy, n, an, iz, ao, iA, iB, iC, iD, iE, ap, iF int32
	var iG, iH, iI, aq, bh, bi, bj, iJ, iK, iL, iM, iN, iO, iP, bk, iQ int32
	var iR, ar, iS, cl, cm, iT, iU, z, iV, iW, iX, iY, bl, bm, bn, iZ int32
	var i0, cn, i1, co, i2, cp, cq, cr, cs, ct, i3, i4, i5, i6, i7, i8 int32
	var as, i9, ja, jb, cu, jc, at, jd, je, jf, A, jg, jh, ji, jj, au int32
	var jk, jl, jm, jn, bo, jo, jp, d, e, f, g, jq, jr, js, jt, ju int32
	var jv, bp, jw, jx, jy int32
	B = 0
	cv = m.G1
	if cv == 2 {
		goto u
	}
	bq = B
	aw = B
	o = B
v:
	cD = m.G1
	if cD == 2 {
		goto w
	}
	c = B
x:
	cK = m.G1
	if cK == 0 {
		goto y
	}
	p = bq
z:
	cM = m.G1
	br = 0
	if base.B2i32(cM == br)|base.B2i32(c == br) != 0 {
		goto A
	}
	q = aw
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 1) != 0 {
		goto C
	}
	k = p
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
F:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 2) != 0 {
		goto G
	}
	i = q
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	h = o
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 3) != 0 {
		goto K
	}
	E = k
L:
	du = m.G1
	if du == 0 {
		goto M
	}
N:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
	j = E
P:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 5) != 0 {
		goto Q
	}
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 6) != 0 {
		goto S
	}
T:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(c == 7) != 0 {
		goto U
	}
V:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(c == 8) != 0 {
		goto W
	}
X:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 9) != 0 {
		goto Y
	}
Z:
	eP = m.G1
	if eP == 0 {
		goto aa
	}
	F = j
ab:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 10) != 0 {
		goto ac
	}
ad:
	fq = m.G1
	if fq == 0 {
		goto ae
	}
	L = F
af:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 11) != 0 {
		goto ag
	}
ah:
	f1 = m.G1
	if f1 == 0 {
		goto ai
	}
	S = L
aj:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(c == 12) != 0 {
		goto ak
	}
al:
	gD = m.G1
	if gD == 0 {
		goto am
	}
	Y = S
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 13) != 0 {
		goto ao
	}
ap:
	he = m.G1
	if he == 0 {
		goto aq
	}
	ae = Y
ar:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 14) != 0 {
		goto as
	}
at:
	hP = m.G1
	if hP == 0 {
		goto au
	}
	l = ae
av:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(c == 15) != 0 {
		goto aw
	}
	al = i
ax:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c == 16) != 0 {
		goto ay
	}
	y = al
az:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(c == 17) != 0 {
		goto aA
	}
aB:
	it = m.G1
	if it == 0 {
		goto aC
	}
	am = l
aD:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 18) != 0 {
		goto aE
	}
aF:
	ix = m.G1
	if ix == 0 {
		goto aG
	}
	n = am
	an = y
aH:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 19) != 0 {
		goto aI
	}
	at = an
aJ:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(c == 20) != 0 {
		goto aK
	}
	A = at
aL:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(c == 21) != 0 {
		goto aM
	}
aN:
	ji = m.G1
	if ji == 0 {
		goto aO
	}
	au = n
aP:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c == 22) != 0 {
		goto aQ
	}
aR:
	jm = m.G1
	if jm == 0 {
		goto aS
	}
	bo = au
aT:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(c == 23) != 0 {
		goto aU
	}
g:
	m.StepsLeft = b
	return
u:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(av)))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bq = cA
	aw = cC
	o = cB
	goto v
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = g
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = d
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = f
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 12
	m.StepsLeft = b
	return
w:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	c = cJ
	goto x
y:
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	p = cL
	goto z
A:
	m.StepsLeft = b - 1
	cN = Fn9960(m, 25338487, 7)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		d = p
		e = aw
		f = o
		g = 0
		goto a
	}
	q = cN
	goto B
C:
	m.StepsLeft = b - 1
	cQ = Fn4410(m, p, q)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cR = m.G1
	if cR == bs {
		d = p
		e = q
		f = o
		g = bs
		goto a
	}
	k = cQ
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[20])) = k
	goto F
G:
	m.StepsLeft = b - 1
	cU = Fn9960(m, 25299836, 4)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = k
		e = q
		f = o
		g = 2
		goto a
	}
	i = cU
	goto H
I:
	cX = *(*int32)(unsafe.Add(a, _consts[16]))
	h = cX
	goto J
K:
	cZ = m.G1
	if cZ == 2 {
		goto aV
	}
	ay = k
	az = i
	C = h
aW:
	c7 = m.G1
	if c7 == 2 {
		goto aX
	}
	aA = 0
aY:
	de = m.G1
	bt = 0
	if base.B2i32(de == bt)|base.B2i32(aA == bt) != 0 {
		goto aZ
	}
	D = C
a0:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aA == 1) != 0 {
		goto a1
	}
a2:
	dj = m.G1
	if dj == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		d = k
		e = i
		f = h
		g = 3
		goto a
	}
	E = bx
	goto L
aV:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = c4
	az = c5
	C = c6
	goto aW
i:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bw
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bv
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bx = 0
	goto h
aX:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aA = dd
	goto aY
aZ:
	m.StepsLeft = b - 1
	df = Fn4405(m, ay, az, C)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bv = C
		bw = 0
		goto i
	}
	D = df
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn11085(m, D)
	a = m.M
	b = m.StepsLeft
	bu = 1
	di = m.G1
	if di == bu {
		bv = D
		bw = bu
		goto i
	}
	goto a2
a3:
	bx = D
	goto h
M:
	*(*int32)(unsafe.Add(a, _consts[21])) = E
	goto N
O:
	aC = 0
	dw = m.G1
	if dw == 2 {
		goto a4
	}
	by = aC
a5:
	dD = m.G1
	if dD == 2 {
		goto a6
	}
	bz = aC
a7:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto a8
	}
	dM = *(*int32)(unsafe.Add(a, _consts[22]))
	aD = 0
	bA = dM
a9:
	if bA != 0 {
		goto ba
	}
	bB = 1
bb:
	aE = 0
	dN = m.G1
	if base.B2i32(dN == aE)|base.B2i32(bz == aE) != 0 {
		goto bc
	}
	bC = aE
bd:
	if bC != 0 {
		goto be
	}
	bD = aD
bf:
	dQ = m.G1
	if dQ == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		d = E
		e = i
		f = h
		g = 4
		goto a
	}
	j = bF
	goto P
a4:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	by = dC
	goto a5
bh:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bE
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aD
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + bE
	bF = 0
	goto j
a6:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bz = dJ
	goto a7
a8:
	aD = by
	bA = aC
	goto a9
ba:
	bB = dK
	goto bb
bc:
	bC = bB
	goto bd
be:
	m.StepsLeft = b - 1
	dO = Fn2261(m)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bh
	}
	bD = dO
	goto bf
bg:
	bF = bD
	goto j
Q:
	bG = 0
	d3 = m.G1
	if d3 == 2 {
		goto bi
	}
	bH = bG
bj:
	ea = m.G1
	if ea == 2 {
		goto bk
	}
	aF = bG
bl:
	eh = m.G1
	if eh == 0 {
		goto bm
	}
	r = bH
bn:
	ej = m.G1
	if r != 0 {
		goto bo
	}
	bI = 1
bp:
	if bI != 0 {
		goto bq
	}
	aH = r
br:
	eo = m.G1
	if eo == 0 {
		goto bs
	}
	s = aH
bt:
	eq = m.G1
	if s != 0 {
		goto bu
	}
	bK = 1
bv:
	if bK != 0 {
		goto bw
	}
	bM = s
bx:
	ev = m.G1
	if ev == 0 {
		goto by
	}
k:
	eG = m.G1
	if eG == 1 {
		d = j
		e = i
		f = h
		g = 5
		goto a
	}
	goto R
bi:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bH = d9
	goto bj
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bO
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bP
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bN
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bP
	goto k
bk:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aF = eg
	goto bl
bm:
	ei = *(*int32)(unsafe.Add(a, _consts[23]))
	r = ei
	goto bn
bo:
	bI = ej
	goto bp
bq:
	ek = m.G1
	bJ = 0
	if base.B2i32(ek == bJ)|base.B2i32(aF == bJ) != 0 {
		goto bz
	}
	aG = r
bA:
	en = m.G1
	if en == 0 {
		goto bB
	}
bC:
	aH = aG
	goto br
bz:
	m.StepsLeft = b - 1
	el = Fn9960(m, 25302646, 27)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bN = r
		bO = 0
		goto l
	}
	aG = el
	goto bA
bB:
	*(*int32)(unsafe.Add(a, _consts[23])) = aG
	goto bC
bs:
	*(*int32)(unsafe.Add(a, _consts[24])) = aH
	ep = *(*int32)(unsafe.Add(a, _consts[25]))
	s = ep
	goto bt
bu:
	bK = eq
	goto bv
bw:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aF == 1) != 0 {
		goto bD
	}
	aI = s
bE:
	eu = m.G1
	if eu == 0 {
		goto bF
	}
bG:
	bM = aI
	goto bx
bD:
	m.StepsLeft = b - 1
	es = Fn9960(m, 25302731, 32)
	a = m.M
	b = m.StepsLeft
	bL = 1
	et = m.G1
	if et == bL {
		bN = s
		bO = bL
		goto l
	}
	aI = es
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[25])) = aI
	goto bG
by:
	*(*int32)(unsafe.Add(a, _consts[26])) = bM
	goto k
S:
	m.StepsLeft = b - 1
	Fn2214(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = j
		e = i
		f = h
		g = 6
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn2166(m)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		d = j
		e = i
		f = h
		g = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2221(m)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = j
		e = i
		f = h
		g = 8
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2150(m)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		d = j
		e = i
		f = h
		g = 9
		goto a
	}
	goto Z
aa:
	eQ = *(*int32)(unsafe.Add(a, _consts[20]))
	F = eQ
	goto ab
ac:
	bQ = 0
	eS = m.G1
	if eS == 2 {
		goto bH
	}
	H = F
	t = 25329097
	aJ = 1399
	aK = bQ
bI:
	e1 = m.G1
	if e1 == 2 {
		goto bJ
	}
	I = bQ
bK:
	e8 = m.G1
	bR = 0
	if base.B2i32(e8 == bR)|base.B2i32(I == bR) != 0 {
		goto bL
	}
	J = H
bM:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(I == 1) != 0 {
		goto bN
	}
	aL = t
bO:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(I == 2) != 0 {
		goto bP
	}
m:
	fp = m.G1
	if fp == 1 {
		d = F
		e = i
		f = h
		g = 10
		goto a
	}
	goto ad
bH:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = eX
	t = eY
	aJ = eZ
	aK = e0
	goto bI
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aO
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aK
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto m
bJ:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	I = e7
	goto bK
bL:
	bS = 0
	m.StepsLeft = b - 1
	e9 = Fn4416(m, H, bS, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aM = H
		aN = t
		aO = bS
		goto b
	}
	J = e9
	goto bM
bN:
	m.StepsLeft = b - 1
	fc = Fn9961(m, t)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fd = m.G1
	if fd == bT {
		aM = J
		aN = t
		aO = bT
		goto b
	}
	aL = fc
	goto bO
bP:
	bU = 1
	m.StepsLeft = b - 1
	Fn10928(m, J, aL, aJ, aK, bU)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bU {
		aM = J
		aN = aL
		aO = 2
		goto b
	}
	goto m
ae:
	fr = *(*int32)(unsafe.Add(a, _consts[20]))
	L = fr
	goto af
ag:
	bV = 0
	ft = m.G1
	if ft == 2 {
		goto bQ
	}
	O = L
	u = 25233350
	aP = 1400
	aQ = bV
bR:
	fC = m.G1
	if fC == 2 {
		goto bS
	}
	P = bV
bT:
	fJ = m.G1
	bW = 0
	if base.B2i32(fJ == bW)|base.B2i32(P == bW) != 0 {
		goto bU
	}
	Q = O
bV:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(P == 1) != 0 {
		goto bW
	}
	aR = u
bX:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(P == 2) != 0 {
		goto bY
	}
n:
	f0 = m.G1
	if f0 == 1 {
		d = L
		e = i
		f = h
		g = 11
		goto a
	}
	goto ah
bQ:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	fz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = fy
	u = fz
	aP = fA
	aQ = fB
	goto bR
c:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aU
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	goto n
bS:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	P = fI
	goto bT
bU:
	bX = 0
	m.StepsLeft = b - 1
	fK = Fn4416(m, O, bX, 10)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aS = O
		aT = u
		aU = bX
		goto c
	}
	Q = fK
	goto bV
bW:
	m.StepsLeft = b - 1
	fN = Fn9961(m, u)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fO = m.G1
	if fO == bY {
		aS = Q
		aT = u
		aU = bY
		goto c
	}
	aR = fN
	goto bX
bY:
	bZ = 1
	m.StepsLeft = b - 1
	Fn10928(m, Q, aR, aP, aQ, bZ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == bZ {
		aS = Q
		aT = aR
		aU = 2
		goto c
	}
	goto n
ai:
	f2 = *(*int32)(unsafe.Add(a, _consts[20]))
	S = f2
	goto aj
ak:
	b0 = 0
	f4 = m.G1
	if f4 == 2 {
		goto bZ
	}
	U = S
	v = 25274819
	aV = 1401
	aW = b0
b0:
	gd = m.G1
	if gd == 2 {
		goto b1
	}
	V = b0
b2:
	gk = m.G1
	b1 = 0
	if base.B2i32(gk == b1)|base.B2i32(V == b1) != 0 {
		goto b3
	}
	W = U
b4:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(V == 1) != 0 {
		goto b5
	}
	aX = v
b6:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(V == 2) != 0 {
		goto b7
	}
o:
	gC = m.G1
	if gC == 1 {
		d = S
		e = i
		f = h
		g = 12
		goto a
	}
	goto al
bZ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 16
	f8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	ga = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = f9
	v = ga
	aV = gb
	aW = gc
	goto b0
d:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = a0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aW
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	goto o
b1:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	V = gj
	goto b2
b3:
	b2 = 0
	m.StepsLeft = b - 1
	gl = Fn4416(m, U, b2, 10)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		aY = U
		aZ = v
		a0 = b2
		goto d
	}
	W = gl
	goto b4
b5:
	m.StepsLeft = b - 1
	gp = Fn9961(m, v)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	gq = m.G1
	if gq == b3 {
		aY = W
		aZ = v
		a0 = b3
		goto d
	}
	aX = gp
	goto b6
b7:
	b4 = 1
	m.StepsLeft = b - 1
	Fn10928(m, W, aX, aV, aW, b4)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == b4 {
		aY = W
		aZ = aX
		a0 = 2
		goto d
	}
	goto o
am:
	gE = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = gE
	goto an
ao:
	b5 = 0
	gG = m.G1
	if gG == 2 {
		goto b8
	}
	aa = Y
	w = 25330202
	a1 = 1402
	a2 = b5
b9:
	gP = m.G1
	if gP == 2 {
		goto ca
	}
	ab = b5
cb:
	gW = m.G1
	b6 = 0
	if base.B2i32(gW == b6)|base.B2i32(ab == b6) != 0 {
		goto cc
	}
	ac = aa
cd:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ab == 1) != 0 {
		goto ce
	}
	a3 = w
cf:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ab == 2) != 0 {
		goto cg
	}
p:
	hd = m.G1
	if hd == 1 {
		d = Y
		e = i
		f = h
		g = 13
		goto a
	}
	goto ap
b8:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 16
	gK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(Z)))
	gM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = gL
	w = gM
	a1 = gN
	a2 = gO
	goto b9
e:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = a6
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a2
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 16
	goto p
ca:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	ab = gV
	goto cb
cc:
	b7 = 0
	m.StepsLeft = b - 1
	gX = Fn4416(m, aa, b7, 10)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		a4 = aa
		a5 = w
		a6 = b7
		goto e
	}
	ac = gX
	goto cd
ce:
	m.StepsLeft = b - 1
	g0 = Fn9961(m, w)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	g1 = m.G1
	if g1 == b8 {
		a4 = ac
		a5 = w
		a6 = b8
		goto e
	}
	a3 = g0
	goto cf
cg:
	b9 = 1
	m.StepsLeft = b - 1
	Fn10928(m, ac, a3, a1, a2, b9)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == b9 {
		a4 = ac
		a5 = a3
		a6 = 2
		goto e
	}
	goto p
aq:
	hf = *(*int32)(unsafe.Add(a, _consts[20]))
	ae = hf
	goto ar
as:
	hh = m.G1
	if hh == 2 {
		goto ch
	}
	ag = ae
	x = 25188828
	a7 = 1403
	a8 = -1
ci:
	hq = m.G1
	if hq == 2 {
		goto cj
	}
	ah = 0
ck:
	hx = m.G1
	ca = 0
	if base.B2i32(hx == ca)|base.B2i32(ah == ca) != 0 {
		goto cl
	}
	ai = ag
cm:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(ah == 1) != 0 {
		goto cn
	}
	a9 = x
co:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(ah == 2) != 0 {
		goto cp
	}
q:
	hO = m.G1
	if hO == 1 {
		d = ae
		e = i
		f = h
		g = 14
		goto a
	}
	goto at
ch:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(af)))
	hn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = hm
	x = hn
	a7 = ho
	a8 = hp
	goto ci
f:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bc
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a8
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 16
	goto q
cj:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	ah = hw
	goto ck
cl:
	cb = 0
	m.StepsLeft = b - 1
	hy = Fn4416(m, ag, cb, 10)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		ba = ag
		bb = x
		bc = cb
		goto f
	}
	ai = hy
	goto cm
cn:
	m.StepsLeft = b - 1
	hB = Fn9961(m, x)
	a = m.M
	b = m.StepsLeft
	cc = 1
	hC = m.G1
	if hC == cc {
		ba = ai
		bb = x
		bc = cc
		goto f
	}
	a9 = hB
	goto co
cp:
	cd = 1
	m.StepsLeft = b - 1
	Fn10928(m, ai, a9, a7, a8, cd)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == cd {
		ba = ai
		bb = a9
		bc = 2
		goto f
	}
	goto q
au:
	hQ = *(*int32)(unsafe.Add(a, _consts[20]))
	l = hQ
	goto av
aw:
	ce = 0
	hS = m.G1
	if hS == 2 {
		goto cq
	}
	ak = 25341788
	be = 6
	cf = ce
cr:
	h0 = m.G1
	if h0 == 2 {
		goto cs
	}
	cg = ce
ct:
	h7 = m.G1
	if h7 == 0 {
		goto cu
	}
	bf = cf
cv:
	h9 = m.G1
	ch = 0
	if base.B2i32(h9 == ch)|base.B2i32(cg == ch) != 0 {
		goto cw
	}
	cj = ak
cx:
	ic = m.G1
	if ic == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	in = m.G1
	if in == 1 {
		d = l
		e = i
		f = h
		g = 15
		goto a
	}
	al = ck
	goto ax
cq:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bd)))
	hY = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ak = hX
	be = hY
	cf = hZ
	goto cr
cz:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ci
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 12
	ck = 0
	goto r
cs:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cg = h6
	goto ct
cu:
	h8 = *(*int32)(unsafe.Add(a, _consts[16]))
	bf = h8
	goto cv
cw:
	ci = 0
	m.StepsLeft = b - 1
	ia = Fn9518(m, bf, ak, be, ci)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto cz
	}
	cj = ia
	goto cx
cy:
	ck = cj
	goto r
ay:
	m.StepsLeft = b - 1
	ip = Fn7616(m, al)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		d = l
		e = al
		f = h
		g = 16
		goto a
	}
	y = ip
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10750(m, l, 25314311, y)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		d = l
		e = y
		f = h
		g = 17
		goto a
	}
	goto aB
aC:
	iu = *(*int32)(unsafe.Add(a, _consts[20]))
	am = iu
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn10750(m, am, 25311802, 6110001)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		d = am
		e = y
		f = h
		g = 18
		goto a
	}
	goto aF
aG:
	iy = *(*int32)(unsafe.Add(a, _consts[20]))
	n = iy
	an = 27706584
	goto aH
aI:
	ao = 0
	iA = m.G1
	if iA == 2 {
		goto cA
	}
	aq = an
	bh = ao
	bi = ao
	bj = ao
cB:
	iJ = m.G1
	if iJ == 2 {
		goto cC
	}
	bk = ao
cD:
	iQ = m.G1
	if iQ == 0 {
		goto cE
	}
	ar = aq
cF:
	iS = m.G1
	cl = 0
	if base.B2i32(iS == cl)|base.B2i32(bk == cl) != 0 {
		goto cG
	}
cH:
	iU = m.G1
	if iU == 0 {
		goto cI
	}
	z = ar
cJ:
	iV = m.G1
	if iV == 0 {
		goto cK
	}
	bl = bh
	bm = bi
	bn = bj
cL:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(bk == 1) != 0 {
		goto cM
	}
	co = z
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jc = m.G1
	if jc == 1 {
		d = n
		e = an
		f = h
		g = 19
		goto a
	}
	at = cu
	goto aJ
cA:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(ap)))
	iG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = iF
	bh = iI
	bi = iG
	bj = iH
	goto cB
t:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = ct
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cp
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cq
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 16
	cu = 0
	goto s
cC:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	bk = iP
	goto cD
cE:
	if aq != 0 {
		z = aq
		goto cJ
	}
	iR = *(*int32)(unsafe.Add(a, _consts[27]))
	ar = iR
	goto cF
cG:
	cm = 0
	m.StepsLeft = b - 1
	Fn5050(m, ar, 25235114, cm)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		cp = ar
		cq = bh
		cr = bi
		cs = bj
		ct = cm
		goto t
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	iW = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	iX = Fn12691(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iY = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	bl = iX
	bm = iY
	bn = iW
	goto cL
cM:
	m.StepsLeft = b - 1
	i0 = Fn9487(m, bn, z, bl, bm)
	a = m.M
	b = m.StepsLeft
	cn = 1
	i1 = m.G1
	if i1 == cn {
		cp = z
		cq = bl
		cr = bm
		cs = bn
		ct = cn
		goto t
	}
	co = i0
	goto cN
cO:
	cu = co
	goto s
aK:
	m.StepsLeft = b - 1
	je = Fn7616(m, at)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		d = n
		e = at
		f = h
		g = 20
		goto a
	}
	A = je
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10750(m, n, 25314362, A)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		d = n
		e = A
		f = h
		g = 21
		goto a
	}
	goto aN
aO:
	jj = *(*int32)(unsafe.Add(a, _consts[20]))
	au = jj
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10750(m, au, 25309857, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		d = au
		e = A
		f = h
		g = 22
		goto a
	}
	goto aR
aS:
	jn = *(*int32)(unsafe.Add(a, _consts[20]))
	bo = jn
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn10750(m, bo, 25309828, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		d = bo
		e = A
		f = h
		g = 23
		goto a
	}
	goto g
	goto g
}
func Fn2255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aJ, aK, aL, aM, aN, k, aO, aP, aQ, aR, aS, c, s, X, Y int32
	var Z, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1, aa, l, ab, ac, ad int32
	var a2, a3, ae, t, u, v, d, a4, af, Q, a5, ag, a6, a7, ah, w int32
	var x, a8, ai, a9, aj, ba, bb, ak, y, n, bc, al, bd, am, be, bf int32
	var bg, z, bh, bi, bj, an, A, o, bk, ao, bl, bm, bn, bo, B, bp int32
	var bq, br, ap, e, C, bs, D, bt, bu, bv, aq, bw, ar, as, at, E int32
	var bx, by, bz, R, bA, bB, F, bC, bD, G, bE, bF, bG, S, bH, bI int32
	var bJ, bK, bL, au, av, aw, bM, bN, H, bO, bP, T, bQ, ax, ay, I int32
	var j, bR, bS, bT, az, bU, aA, aB, aC, J, bV, bW, bX, U, p, bY int32
	var bZ, K, b0, b1, L, b2, b3, b4, V, b5, b6, aD, b7, b8, aE, aF int32
	var aG, aH, W, b9, ca, N, cb, cc, O, P, cd, aI, g, h, i, ce int32
	var cf, cg, ch, ci, cj, q, ck, cl, cm int32
	_, _, _, _ = bI, bK, b6, b7
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	c = l0
	s = l1
	X = r
	Y = r
	Z = r
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	f = r
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	aa = Z
k:
	l = s
	ab = X
	ac = Y
	ad = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	t = l
	u = ab
	v = ac
	d = ad
n:
	a4 = m.G1
	if v != 0 {
		goto o
	}
	af = 1
p:
	Q = 0
	a5 = m.G1
	if base.B2i32(a5 == Q)|base.B2i32(f == Q) != 0 {
		goto q
	}
	ag = Q
r:
	if ag != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	w = u
	x = v
v:
	a8 = m.G1
	if x != 0 {
		goto w
	}
	ai = 1
x:
	if ai != 0 {
		goto y
	}
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	y = w
	n = x
B:
	bc = m.G1
	if n != 0 {
		goto C
	}
	al = 1
D:
	if al != 0 {
		goto E
	}
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	z = y
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	A = z
	o = n
L:
	bk = m.G1
	if o != 0 {
		goto M
	}
	ao = 1
N:
	if ao != 0 {
		goto O
	}
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	B = A
R:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	e = B
	C = o
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	D = C
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	E = D
Z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	bz = m.G1
	if bz == 0 {
		I = e
		j = E
		goto b
	}
	R = E
d:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	F = R
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	G = F
af:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	S = G
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	av = S
aj:
	aw = av
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	H = aw
am:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	T = H
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
	ay = e
ar:
	I = ay
	j = T
b:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	J = I
at:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	bX = m.G1
	if bX == 0 {
		O = J
		P = j
		goto c
	}
	U = J
	p = j
e:
	bY = m.G1
	if bY == 0 {
		goto aw
	}
	K = U
ax:
	b0 = m.G1
	if b0 == 0 {
		goto ay
	}
	L = K
az:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
	V = L
aB:
	b5 = m.G1
	if b5 == 0 {
		goto aC
	}
	aF = V
	aG = p
aD:
	aH = aF
	W = aG
aE:
	b9 = m.G1
	if b9 == 0 {
		goto aF
	}
	N = aH
aG:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
aI:
	O = N
	P = W
c:
	cd = m.G1
	if t != 0 {
		goto aJ
	}
	aI = 1
aK:
	if aI == 0 {
		l = t
		ab = O
		ac = P
		ad = d
		goto l
	}
aL:
	m.StepsLeft = b
	return
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aO
	s = aS
	X = aP
	Y = aQ
	Z = aR
	goto g
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = i
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto i
j:
	a1 = base.B2i32(s == 0)
	if s == 0 {
		goto aL
	}
	aa = a1
	goto k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = a3
	u = ae
	v = base.B2i32(ae == 0)
	d = l
	goto n
o:
	af = a4
	goto p
q:
	ag = af
	goto r
s:
	m.StepsLeft = b - 1
	Fn2257(m, c, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = u
		h = v
		i = 0
		goto a
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = ah
	x = base.B2i32(ah == 0)
	goto v
w:
	ai = a8
	goto x
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto aM
	}
aN:
	goto z
aM:
	m.StepsLeft = b - 1
	Fn2502(m, c, w)
	a = m.M
	b = m.StepsLeft
	aj = 1
	ba = m.G1
	if ba == aj {
		g = w
		h = x
		i = aj
		goto a
	}
	goto aN
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = ak
	n = base.B2i32(ak == 0)
	goto B
C:
	al = bc
	goto D
E:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
aP:
	goto F
aO:
	am = 1
	m.StepsLeft = b - 1
	Fn2846(m, c, y, am)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == am {
		g = y
		h = n
		i = 2
		goto a
	}
	goto aP
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	z = bg
	goto H
I:
	m.StepsLeft = b - 1
	Fn2258(m, c, z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = z
		h = n
		i = 3
		goto a
	}
	goto J
K:
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	A = an
	o = base.B2i32(an == 0)
	goto L
M:
	ao = bk
	goto N
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 4) != 0 {
		goto aQ
	}
aR:
	goto P
aQ:
	m.StepsLeft = b - 1
	Fn2959(m, c, A)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = A
		h = o
		i = 4
		goto a
	}
	goto aR
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = bo
	goto R
S:
	m.StepsLeft = b - 1
	Fn2845(m, c, B)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = B
		h = o
		i = 5
		goto a
	}
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = ap
	C = base.B2i32(ap == 0)
	goto V
W:
	if C != 0 {
		T = C
		goto ap
	}
	D = base.B2i32(c == 0)
	goto X
Y:
	if D != 0 {
		R = D
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bu) <= uint32(e) {
		goto aS
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bv) <= uint32(e) {
		goto aT
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bw)) {
		ar = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		I = e
		j = ar
		goto b
	}
aS:
	as = *(*int32)(unsafe.Add(a, uint32(c)+552))
	at = base.B2i32(as == 0)
	if as == 0 {
		R = at
		goto d
	}
	E = at
	goto Z
aT:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	I = e
	j = aq
	goto b
aa:
	m.StepsLeft = b - 1
	Fn2256(m, c, e)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = e
		h = E
		i = 6
		goto a
	}
	goto ab
ac:
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	F = base.B2i32(bB == 0)
	goto ad
ae:
	if F != 0 {
		aw = F
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, _consts[29]))
	G = bD
	goto af
ag:
	m.StepsLeft = b - 1
	bF = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = e
		h = G
		i = 7
		goto a
	}
	S = bF
	goto ah
ai:
	bI = 28480744
	bJ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bJ - S
	bK = 28480780
	bL = *(*int32)(unsafe.Add(a, _consts[31]))
	au = bL - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = au
	av = au
	goto aj
al:
	bN = *(*int32)(unsafe.Add(a, _consts[32]))
	H = bN
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = e
		h = H
		i = 8
		goto a
	}
	goto ao
aq:
	ax = base.B2i32(c == 0)
	if c == 0 {
		U = ax
		p = T
		goto e
	}
	ay = ax
	goto ar
as:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bS) <= uint32(d) {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bT) <= uint32(d) {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bU)) {
		aA = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aA
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		O = aA
		P = j
		goto c
	}
aU:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aC = base.B2i32(aB == 0)
	if aB == 0 {
		U = aC
		p = j
		goto e
	}
	J = aC
	goto at
aV:
	az = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	O = az
	P = j
	goto c
au:
	m.StepsLeft = b - 1
	Fn2256(m, c, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = J
		h = j
		i = 9
		goto a
	}
	goto av
aw:
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	K = base.B2i32(bZ == 0)
	goto ax
ay:
	if K != 0 {
		aH = K
		W = p
		goto aE
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[29]))
	L = b1
	goto az
aA:
	m.StepsLeft = b - 1
	b3 = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = L
		h = p
		i = 10
		goto a
	}
	V = b3
	goto aB
aC:
	b6 = 28480744
	aD = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aD - V
	b7 = 28480780
	b8 = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = b8 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aE
	aF = aE
	aG = aD
	goto aD
aF:
	ca = *(*int32)(unsafe.Add(a, _consts[32]))
	N = ca
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = N
		h = W
		i = 11
		goto a
	}
	goto aI
aJ:
	aI = cd
	goto aK
}
func Fn2366(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, a0, a1, b, Q int32
	var ad, R, S, ae, T, a2, a3, a4, a5, a6, a7, a8, k, a9, af, ba int32
	var D, U, bb, ag, ah, ai, l, aj, ak, n, g, bc, al, am, bd, E int32
	var V, e, be, an, d, F, bf, bg, bh, ao, bi, ap, bj, z, bk, aq int32
	var bl, ar, bm, bn, bo, bp, G, bq, br, H, bs, bt, as, bu, W, bv int32
	var bw, bx, by, bz, at, au, av, bA, bB, I, bC, bD, X, bE, aw, Y int32
	var bF, ax, Z, ay, az, aA, A, q, h, bG, aB, J, aC, aD, aE, aF int32
	var aG, bH, bI, aH, aI, aJ, K, B, aK, L, bJ, o, r, bK, aa, f int32
	var C, bL, bM, bN, bO, bP, bQ, N, bR, aL, bS, bT, bU, bV, bW, O int32
	var bX, bY, P, bZ, b0, b1, ab, b2, b3, b4, b5, b6, aM, aN, aO, aP int32
	var b7, b8, ac, b9, ca, cb, s, t, u, v, w, x, y, cc, cd, ce int32
	var cf, cg, ch, p, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq int64
	_, _, _, _ = bw, by, b3, b5
	i = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	b = l0
	Q = i
	ad = i
	R = i
	S = i
	ae = i
	T = i
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	k = i
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	D = ad
	U = ae
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	ag = D
	ah = T
l:
	ai = Q
	l = ag
	aj = R
	ak = S
	n = U
	g = ah
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	E = ai
	V = aj
	e = ak
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	d = E
	F = V
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	z = F
s:
	bk = m.G1
	if z != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	G = z
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	H = G
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	W = H
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	au = W
E:
	av = au
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	I = av
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
J:
	X = I
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	aw = d
	Y = X
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = aw
	aA = g
O:
	A = az
	q = Y
	h = aA
b:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	aE = A
	aF = l
	aG = n
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aH = aF
S:
	aI = aE
	aJ = aH
	K = q
	B = e
	aK = aG
	L = h
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aa = aI
	f = aJ
	C = aK
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	N = aa
X:
	bR = m.G1
	if N != 0 {
		goto Y
	}
	aL = 1
Z:
	if aL != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	O = N
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	P = O
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	ab = B
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	aN = P
aj:
	aO = aN
	aP = ab
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	ac = aO
am:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
c:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
d:
	m.StepsLeft = c
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = aV
	Q = a1
	ad = aW
	R = a0
	S = aY
	ae = aX
	T = aZ
	goto f
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = y
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = c
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto h
i:
	af = 2
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = base.B2i32(af < ba)
	U = af
	goto j
k:
	if D != 0 {
		ag = 36
		ah = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	aI = Q
	aJ = D
	K = R
	B = S
	aK = U
	L = T
	goto T
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = l + al
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bd
	V = al
	e = am - 4
	goto o
p:
	if E != 0 {
		aw = E
		Y = V
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	d = an
	F = base.B2i32(an == 0)
	goto q
r:
	if F != 0 {
		X = F
		goto K
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bg) <= uint32(d) {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bh) <= uint32(d) {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bi)) {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		A = d
		q = ap
		h = g
		goto b
	}
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = base.B2i32(bj == 0)
	goto s
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = ao
	h = g
	goto b
t:
	aq = bk
	goto u
v:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(k == ar) != 0 {
		goto ar
	}
as:
	bn = m.G1
	if bn == 0 {
		goto at
	}
	goto w
ar:
	m.StepsLeft = c - 1
	Fn2256(m, b, d)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = d
		t = l
		u = z
		v = e
		w = n
		x = g
		y = 0
		goto a
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = z
	h = g
	goto b
x:
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	G = base.B2i32(bp == 0)
	goto y
z:
	if G != 0 {
		av = G
		goto F
	}
	br = *(*int32)(unsafe.Add(a, _consts[29]))
	H = br
	goto A
B:
	m.StepsLeft = c - 1
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	as = 1
	bu = m.G1
	if bu == as {
		s = d
		t = l
		u = H
		v = e
		w = n
		x = g
		y = as
		goto a
	}
	W = bt
	goto C
D:
	bw = 28480744
	bx = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bx - W
	by = 28480780
	bz = *(*int32)(unsafe.Add(a, _consts[31]))
	at = bz - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = at
	au = at
	goto E
G:
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	I = bB
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = d
		t = l
		u = I
		v = e
		w = n
		x = g
		y = 2
		goto a
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = X
	h = g
	goto b
N:
	ax = base.B2i32(n <= g)
	if ax == 0 {
		goto au
	}
	ay = ax
av:
	az = ay
	aA = g + 1
	goto O
au:
	Z = Y + g<<4
	cl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = cm
	ay = Z
	goto av
P:
	aB = l + 16
	J = n + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = base.B2i32(J < aC)
	if J < aC {
		ai = aD
		l = aB
		aj = q
		ak = e
		n = J
		g = h
		goto m
	}
	aE = aD
	aF = aB
	aG = J
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	bI = base.B2i32(2 < h)
	if 2 < h {
		goto d
	}
	aH = bI
	goto S
U:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = b + 484
	if o == r {
		goto d
	}
	cn = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cq
	bK = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aa = base.B2i32(uint32(bK) <= uint32(o))
	f = o
	C = r
	goto V
W:
	if aa != 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bM) <= uint32(f) {
		goto ax
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bO)) {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto c
	}
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	N = base.B2i32(bQ == 0)
	goto X
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto c
Y:
	aL = bR
	goto Z
aa:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 3) != 0 {
		goto ay
	}
az:
	bU = m.G1
	if bU == 0 {
		goto c
	}
	goto ab
ay:
	m.StepsLeft = c - 1
	Fn2256(m, b, f)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		s = N
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 3
		goto a
	}
	goto az
ac:
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	O = base.B2i32(bW == 0)
	goto ad
ae:
	if O != 0 {
		aO = O
		aP = B
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, _consts[29]))
	P = bY
	goto af
ag:
	m.StepsLeft = c - 1
	b0 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		s = P
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 4
		goto a
	}
	ab = b0
	goto ah
ai:
	b3 = 28480744
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = b4 - ab
	b5 = 28480780
	b6 = *(*int32)(unsafe.Add(a, _consts[31]))
	aM = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aM
	aN = aM
	goto aj
al:
	b8 = *(*int32)(unsafe.Add(a, _consts[32]))
	ac = b8
	goto am
an:
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = ac
		t = f
		u = K
		v = aP
		w = C
		x = L
		y = 5
		goto a
	}
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto d
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, r, s, f, aI int32
	var aJ, bu, bv, bw, bx, by, bz, bA, e, bB, aK, bC, w, p, bD, bE int32
	var aL, bF, bG, al, bH, J, bI, aM, aN, K, S, bJ, bK, aO, bL, L int32
	var bM, bN, aP, bO, x, T, bP, aQ, bQ, bR, bS, bT, bU, bV, bW, c int32
	var U, N, am, bX, V, bY, bZ, y, D, b0, b1, b2, W, b3, b4, aR int32
	var b5, q, an, b6, aS, aT, ao, b7, b8, aU, b9, aV, aW, ca, cb, cc int32
	var cd, ce, ap, O, aX, aq, cf, cg, P, E, ch, ci, cj, X, ck, aY int32
	var cl, ar, F, z, cm, cn, co, t, cp, as, cq, Q, cr, cs, ct, cu int32
	var Y, cv, at, cw, cx, cy, cz, cA, aZ, cB, cC, d, Z, cD, cE, cF int32
	var cG, cH, cI, cJ, a0, cK, cL, aa, a1, cM, cN, a2, ab, cO, a3, cP int32
	var au, av, aw, cQ, a4, cR, cS, a5, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var a6, c1, c2, c3, ax, c4, ay, c5, ac, ad, R, a7, a8, c6, c7, az int32
	var a9, ba, ae, af, aA, c8, c9, da, aB, db, aC, aD, aE, bb, bc, dc int32
	var aF, dd, de, df, bd, G, dg, g, h, i, j, k, l, dh, di, dj int32
	var dk, dl, dm, A, dn, do, dp int32
	var dq, H, dr, ag, aG, be, bf, ah, ai, ds, B, bg, dt, aj, bh, n int64
	var du, I, dv, bi, C, u, aH, bj, o float64
	ak = 0
	bk = m.G1
	if bk == 2 {
		goto f
	}
	r = l0
	s = l1
	f = l2
	aI = ak
	aJ = ak
	H = 0
	I = float64(0)
g:
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = ak
i:
	bB = m.G1
	if bB == 0 {
		goto j
	}
	w = aI
	p = aJ
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	ag = H
m:
	bE = m.G1
	aL = 0
	if base.B2i32(bE == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	al = r
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	J = al
	aG = ag
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	K = s
	S = w
	ah = aG
	C = I
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	L = f
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	x = J
	T = K
w:
	bP = m.G1
	if T != 0 {
		goto x
	}
	aQ = 1
y:
	if aQ != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
d:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	c = x
	U = T
	N = L
	am = S
	ai = ah
	u = C
D:
	bX = m.G1
	if bX != 0 {
		goto E
	}
	V = base.B2i32(am&1024 == 0)
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	y = U
	D = V
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	W = N
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	q = W
	an = p
L:
	b6 = m.G1
	if b6|an == 0 {
		goto M
	}
	ao = an
N:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	aU = ao
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	ap = y
	O = q
	aX = D
	aq = aU
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	P = ap
	E = aX
	B = ai
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	X = O
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	ar = P
	F = X
	z = aq
Y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	t = ar
aa:
	cp = m.G1
	if cp == 0 {
		goto ab
	}
	Q = E
ac:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	Y = c
ag:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	ay = Y
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	ac = ay
	ad = t
	R = F
	a7 = Q
	a8 = z
	bg = B
	aH = u
ak:
	c6 = m.G1
	if c6 == 0 {
		goto al
	}
	ae = R
	af = a7
	aA = a8
	aj = bg
am:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
	aB = ac
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	aC = aB
	aD = ad
	aE = ae
	bb = af
	bc = aA
	bh = aj
	bj = aH
aq:
	dc = m.G1
	if dc != 0 {
		goto ar
	}
	aF = aD - 1
as:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	bd = aE
au:
	G = bd
b:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 36
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(v)+20))
	du = *(*float64)(unsafe.Add(a, uint32(v)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	r = bp
	s = bt
	f = bq
	aI = br
	aJ = bs
	H = dq
	I = du
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = n
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto i
j:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aK&63)+uint32(_consts[33]))))
	w = aK
	p = bC - 1
	goto k
l:
	switch p {
	case 0:
	case 1:
		J = r
		aG = H
		goto q
	case 2:
		ac = r
		ad = s
		R = f
		a7 = w
		a8 = p
		bg = H
		aH = I
		goto ak
	case 3:
		c = r
		U = s
		N = f
		am = w
		ai = H
		u = I
		goto D
	default:
		aC = r
		aD = s
		aE = f
		bb = w
		bc = p
		bh = H
		bj = I
		goto aq
	}
	dr = *(*int64)(unsafe.Add(a, uint32(f)))
	ag = dr
	goto m
n:
	m.StepsLeft = b - 1
	bF = Fn2455(m, r, s, ag)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = r
		h = s
		i = f
		j = w
		k = p
		n = ag
		o = I
		l = 0
		goto a
	}
	al = bF
	goto o
p:
	m.StepsLeft = b
	return al
r:
	aM = 0
	aN = base.B2i32(w&8 == aM)
	if aN == aM {
		goto aw
	}
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	bf = be
	bi = base.F64_convert_i64_s(be)
ax:
	K = s - 1
	S = aN
	ah = bf
	C = bi
	goto s
aw:
	dv = *(*float64)(unsafe.Add(a, uint32(f)))
	bf = aG
	bi = dv
	goto ax
t:
	m.StepsLeft = b - 1
	bK = Fn2452(m, J, K)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bL = m.G1
	if bL == aO {
		g = J
		h = K
		i = f
		j = S
		k = p
		n = ah
		o = C
		l = aO
		goto a
	}
	L = bK
	goto u
v:
	if L != 0 {
		G = L
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+100))
	aP = bN + K*40
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+17)))
	x = aP
	T = base.B2i32(bO&144 == 0)
	goto w
x:
	aQ = bP
	goto y
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto ay
	}
az:
	bS = m.G1
	if bS == 0 {
		goto d
	}
	goto A
ay:
	m.StepsLeft = b - 1
	Fn2330(m, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = x
		h = T
		i = L
		j = S
		k = p
		n = ah
		o = C
		l = 2
		goto a
	}
	goto az
B:
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bU)
	goto d
C:
	if base.F64_ne(C, C) != 0 {
		G = 0
		goto b
	}
	bW = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bW)
	*(*float64)(unsafe.Add(a, uint32(x))) = C
	m.StepsLeft = b
	return 0
E:
	V = am
	goto F
G:
	if V != 0 {
		ap = U
		O = N
		aX = V
		aq = p
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	y = U - 1
	D = bZ
	goto H
I:
	m.StepsLeft = b - 1
	b1 = Fn2452(m, c, y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = y
		i = N
		j = D
		k = p
		n = ai
		o = u
		l = 3
		goto a
	}
	W = b1
	goto J
K:
	if W != 0 {
		G = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = b4 + y*40
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	q = aR
	an = b5 & 144
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aT = base.B2i32(aS == 0)
	if aS == 0 {
		aU = aT
		goto Q
	}
	ao = aT
	goto N
O:
	m.StepsLeft = b - 1
	Fn2398(m, q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = y
		i = q
		j = D
		k = ao
		n = ai
		o = u
		l = 4
		goto a
	}
	goto P
R:
	aV = 0
	if aV < D {
		goto aA
	}
	aW = aV
aB:
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(ca)
	cb = 1040
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+80)))
	*(*uint8)(unsafe.Add(a, uint32(cc+y*40)+18)) = uint8(ce)
	m.StepsLeft = b
	return 0
aA:
	aW = D
	goto aB
T:
	ds = int64(*(*int32)(unsafe.Add(a, uint32(O)+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ap - 1
	E = cg
	B = ds
	goto U
V:
	m.StepsLeft = b - 1
	ci = Fn2452(m, c, P)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = c
		h = P
		i = O
		j = E
		k = aq
		n = B
		o = u
		l = 5
		goto a
	}
	X = ci
	goto W
X:
	if X != 0 {
		G = X
		goto b
	}
	if E != 0 {
		aY = P * 40
		cl = *(*int32)(unsafe.Add(a, uint32(c)+100))
		ar = aY
		F = 0
		z = aY + cl
		goto Y
	}
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	cn = Fn2329(m, z, E, B, 0, -1)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = c
		h = ar
		i = F
		j = E
		k = z
		n = B
		o = u
		l = 6
		goto a
	}
	t = cn
	goto aa
ab:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+80)))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(cq)
	if t == 0 {
		G = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = t
	Q = as
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2333(m, Q, t)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = c
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 7
		goto a
	}
	goto ae
af:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = cu
	goto ag
ah:
	at = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	d = Y
	Z = t
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	a0 = at
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	aa = at
	a1 = at
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
	aw = Z
aJ:
	cQ = m.G1
	a4 = 0
	if base.B2i32(cQ == a4)|base.B2i32(a0 == a4) != 0 {
		goto aK
	}
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	a5 = aw
aN:
	cT = m.G1
	if cT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		g = Y
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 8
		goto a
	}
	ay = ax
	goto ai
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	d = cB
	Z = cC
	goto aD
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	ax = 0
	goto c
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cJ
	goto aF
aG:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aa = cL
	a1 = base.B2i32(Z == 3082)
	goto aH
aI:
	if a1|aa&255 == 0 {
		a5 = Z
		goto aN
	}
	cN = base.B2i32(aa&255 == 0)
	if aa&255 == 0 {
		av = cN
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if a2 != 0 {
		av = a2
		goto e
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ab
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(ab)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+328))
	a3 = cO - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a3
	if a3 == ab {
		goto aQ
	}
	au = ab
aR:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(au)
	av = au
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	aw = av
	goto aJ
aQ:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	au = cP
	goto aR
aK:
	m.StepsLeft = b - 1
	Fn2333(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aP
	}
	goto aL
aM:
	ax = 7
	goto c
aO:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ax = a5 & cU
	goto c
aj:
	m.StepsLeft = b
	return ay
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dt = int64(*(*int32)(unsafe.Add(a, uint32(R)+12)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	a9 = az | 128
	if uint32(az) < 2 {
		goto aS
	}
	ba = a9
aT:
	ae = ba
	af = c7
	aA = a9
	aj = dt
	goto am
aS:
	ba = az
	goto aT
an:
	m.StepsLeft = b - 1
	c9 = Fn2453(m, ac, ad, af, aj, -1, ae)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = ac
		h = ad
		i = ae
		j = af
		k = aA
		n = aj
		o = aH
		l = 9
		goto a
	}
	aB = c9
	goto ao
ap:
	m.StepsLeft = b
	return aB
ar:
	aF = aD
	goto as
at:
	m.StepsLeft = b - 1
	de = Fn2452(m, aC, aF)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aC
		h = aF
		i = aE
		j = bb
		k = bc
		n = bh
		o = bj
		l = 10
		goto a
	}
	bd = de
	goto au
av:
	m.StepsLeft = b
	return G
}
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, b, af int32
	var u, ag, aq, ar, as, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, at int32
	var y, d, z, br, au, bs, bt, av, bu, bv, A, B, C, bw, aw, bx int32
	var by, D, bz, ax, bA, ay, az, aA, aB, aC, bB, aD, bC, bD, E, F int32
	var j, bE, bF, aE, bG, G, bH, aF, aG, aH, bI, bJ, H, I, J, bK int32
	var bL, bM, K, bN, aI, aJ, aK, bO, bP, L, N, O, bQ, bR, bS, P int32
	var bT, ah, aL, aM, ai, aj, ak, bU, bV, bW, Q, bX, bY, bZ, v, b0 int32
	var b1, R, S, b2, b3, b4, T, b5, aN, aO, U, w, V, W, al, am int32
	var b6, b7, b8, aP, b9, aQ, aR, ca, e, cb, k, l, n, o, p, cc int32
	var cd, ce, cf, cg, ch, g, ci, cj, ck int32
	var aS, cl, cm, cn, X, aT, aU, aV, aW, co, aX, an, cp, Y, aY, aZ int64
	var h, s, Z, a0, ao, ap, a1, a2, aa, ab, ac, a3, t, ad, ae, cq int64
	var a4, a5, q, r int64
	x = 0
	aS = 0
	a6 = m.G1
	if a6 == 2 {
		goto c
	}
	b = l0
	af = l1
	X = l2
	u = l3
	ag = l4
	aq = x
	ar = x
	aT = aS
	aU = aS
	as = x
d:
	bi = m.G1
	if bi == 2 {
		goto e
	}
	i = x
f:
	bp = m.G1
	if bp == 0 {
		goto g
	}
	y = aq
	d = ar
	h = aT
	s = aU
	z = as
h:
	br = m.G1
	if z != 0 {
		goto i
	}
	au = 1
j:
	if au == 0 {
		e = y
		goto a
	}
	bs = m.G1
	if bs == 0 {
		goto k
	}
	A = af
	ao = X
	B = y
	C = z
l:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(i == aw) != 0 {
		goto m
	}
	D = B
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	ay = A
	a1 = ao
	az = D
p:
	aA = ay
	a2 = a1
	aB = az
	aC = C
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	E = aA
	aa = a2
	F = aB
	j = aC
s:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	G = F
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	H = E
	ab = aa
	I = u
	J = G
w:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	K = J
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	L = H
	ac = ab
	N = I
	O = K
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	P = O
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	ai = L
	aj = N
	ak = P
	t = s
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	Q = ai
	ad = ac
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	v = ak
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	R = Q
	ae = ad
	S = aj
K:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
	T = v
M:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	W = R
	al = S
	am = T
O:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 6) != 0 {
		goto P
	}
	aP = am
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	a4 = t
S:
	aQ = W
	aR = aP
	a5 = a4
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
V:
	e = aR
a:
	cb = m.G1
	if cb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 52
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	be = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cm = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cn = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bb
	af = bh
	X = cl
	u = bc
	ag = bd
	aq = be
	ar = bf
	aT = cm
	aU = cn
	as = bg
	goto d
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 52
	m.StepsLeft = c
	return 0
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	i = bo
	goto f
g:
	bq = m.G0
	at = bq - 16
	m.G0 = at
	aV = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aW == aV {
		goto X
	}
	aX = 1
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	cp = base.I64_div_s(aW-aX, an)
	Y = (cp + aX) * an
	aY = an
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	aZ = Y + aY
	y = 101
	d = at
	h = Y
	s = aZ
	z = base.B2i32(X < aZ)
	goto h
X:
	co = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	Y = aV
	aY = co
	goto Y
i:
	au = br
	goto j
k:
	if af == 0 {
		goto Z
	}
	a0 = X
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	A = d + 4
	ao = a0
	B = av
	C = bv
	goto l
Z:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bt = base.B2i32(h == Z)
	if h == Z {
		aA = bt
		a2 = Z
		aB = y
		aC = z
		goto q
	}
	a0 = Z
	goto aa
m:
	m.StepsLeft = c - 1
	bx = m.T0[C].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, A, 8, h)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = A
		q = ao
		l = u
		n = B
		r = s
		o = C
		p = 0
		goto b
	}
	D = bx
	goto n
o:
	if D != 0 {
		e = D
		goto a
	}
	ax = 101
	ap = *(*int64)(unsafe.Add(a, uint32(d)+4))
	bA = base.B2i32(ap != -2926318169871755815)
	if ap != -2926318169871755815 {
		e = ax
		goto a
	}
	ay = bA
	a1 = ap
	az = ax
	goto p
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	E = d + 12
	aa = h + 8
	F = aD
	j = bD
	goto s
t:
	m.StepsLeft = c - 1
	bF = m.T0[j].(func(*base.Module, int32, int32, int32, int64) int32)(m, F, E, 4, aa)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bG = m.G1
	if bG == aE {
		k = E
		q = aa
		l = u
		n = F
		r = s
		o = j
		p = aE
		goto b
	}
	G = bF
	goto u
v:
	if G != 0 {
		e = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = 16711935
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	H = d + 12
	ab = h + 12
	I = bJ
	J = aH
	goto w
x:
	m.StepsLeft = c - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32, int64) int32)(m, J, H, 4, ab)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = H
		q = ab
		l = I
		n = J
		r = s
		o = j
		p = 2
		goto b
	}
	K = bL
	goto y
z:
	if K != 0 {
		e = K
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = 16711935
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_rotr(aI&aJ, int32(8)) | base.I32_rotr(aI, int32(24))&aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	L = d + 12
	ac = h + 16
	N = bP
	O = aK
	goto A
B:
	m.StepsLeft = c - 1
	bR = m.T0[N].(func(*base.Module, int32, int32, int32, int64) int32)(m, O, L, 4, ac)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = L
		q = ac
		l = N
		n = O
		r = s
		o = j
		p = 3
		goto b
	}
	P = bR
	goto C
D:
	if P != 0 {
		e = P
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = 16711935
	aM = base.I32_rotr(ah, int32(24)) & aL
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_rotr(ah&aL, int32(8)) | aM
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ai = base.B2i32(a3 == 0)
	aj = aM
	ak = ah
	t = a3
	goto E
F:
	if ai != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Q = bW
		ad = h + 20
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aQ = bV
	aR = 0
	a5 = t
	goto T
H:
	m.StepsLeft = c - 1
	bY = Fn2660(m, Q, ad, d)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = Q
		q = ad
		l = aj
		n = ak
		r = t
		o = j
		p = 4
		goto b
	}
	v = bY
	goto I
J:
	if v != 0 {
		e = v
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = b1
	ae = h + 24
	S = d + 12
	goto K
L:
	m.StepsLeft = c - 1
	b3 = Fn2660(m, R, ae, S)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = R
		q = ae
		l = S
		n = v
		r = t
		o = j
		p = 5
		goto b
	}
	T = b3
	goto M
N:
	if T != 0 {
		e = T
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aN == 0 {
		goto ab
	}
	U = aN
ac:
	w = 101
	if uint32(U-65537) < 4294902271 {
		e = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(V-65537) < 4294901791 {
		e = w
		goto a
	}
	if (U+131071)&U != 0 {
		e = w
		goto a
	}
	if (V+131071)&V != 0 {
		e = w
		goto a
	}
	W = V
	al = d + 12
	am = w
	goto O
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	U = aO
	goto ac
P:
	m.StepsLeft = c - 1
	b7 = Fn2585(m, b, al, -1)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = W
		q = ae
		l = al
		n = am
		r = t
		o = j
		p = 6
		goto b
	}
	aP = b7
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	cq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a4 = cq
	goto S
U:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5 + base.I64_extend_i32_u(aQ)
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ay = 25314504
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
	ay = 25317997
	goto ar
p:
	m.StepsLeft = b - 1
	Fn2325(m, c, 25203224, R)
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
	b7 = Fn2996(m, c, G, o, g)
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
	cg = Fn2997(m, c, ae, af)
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
	cm = Fn2281(m, k, Z)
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
	cp = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[34]))))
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
	cw = Fn3126(m, c, d, C, 0)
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
	Fn2257(m, r, W)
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
	Fn2258(m, r, ao)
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
	Fn2846(m, X, C, bz)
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
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aB, aC, aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var c, d, u, v, w, x, e, ak, G, aP, aQ, aR, aS, aT, aU, aV int32
	var g, aW, y, aX, al, z, q, aY, am, aZ, an, a0, a1, Y, a2, ao int32
	var a3, a4, H, a5, a6, I, a7, a8, ap, a9, t, ba, bb, bc, A, bd int32
	var be, bf, r, bg, bh, J, bi, bj, bk, Z, bl, bm, bn, aa, bo, bp int32
	var bq, B, br, aq, ab, bs, bt, K, bu, bv, bw, ar, L, ac, bx, f int32
	var ad, by, as, at, ae, bz, bA, au, av, af, ag, N, O, bB, bC, bD int32
	var P, bE, bF, bG, bH, ah, bI, C, Q, R, S, T, bJ, bK, s, U int32
	var D, E, F, bL, V, bM, bN, W, bO, bP, aw, bQ, ai, bR, bS, aj int32
	var bT, bU, bV, h, i, j, k, l, n, bW, bX, bY, bZ, b0, b1, p int32
	var b2, b3, b4 int32
	var ax, ay, az, aA int64
	_, _ = bm, bp
	X = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	d = l1
	u = l2
	v = l3
	w = l4
	x = l5
	e = l6
	ak = X
	G = X
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	g = X
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	y = base.B2i32(u != 86)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	z = y
	q = G
n:
	aY = m.G1
	if q != 0 {
		goto o
	}
	am = 1
p:
	if am != 0 {
		goto q
	}
	ao = z
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	H = ao
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	I = H
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	t = I
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	A = q
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	r = t
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	J = A
D:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	Z = J
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	aq = r
	ab = Z
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	K = aq
J:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	ar = K
L:
	L = ar
	ac = ab
M:
	bx = m.G1
	if bx|L == 0 {
		s = c
		U = d
		D = e
		E = L
		F = ac
		goto b
	}
	f = L
	ad = ac
d:
	by = m.G1
	if by == 0 {
		goto N
	}
	ag = d
	N = e
	O = ad
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	P = ag
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
S:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	ah = c
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	C = ah
	Q = P
	R = N
	S = f
	T = O
e:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	s = C
	U = Q
	D = R
	E = S
	F = T
b:
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	V = base.B2i32(x == 0)
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	W = V
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 8) != 0 {
		goto ac
	}
ad:
	aw = W
ae:
	bQ = m.G1
	if bQ != 0 {
		goto af
	}
	ai = base.B2i32(v == 0)
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	aj = s
ai:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
f:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aG
	d = aO
	u = aH
	v = aI
	w = aJ
	x = aK
	e = aL
	ak = aM
	G = aN
	goto h
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = n
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto j
k:
	y = ak
	goto l
m:
	if base.B2i32(y == 0)&base.B2i32(w == 89) != 0 {
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	}
	if u != 87 {
		goto al
	}
	switch w - 86 {
	case 0, 3:
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	default:
	}
al:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = al
	q = base.B2i32(al == 0)
	goto n
o:
	am = aY
	goto p
q:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(g == an) != 0 {
		goto am
	}
	Y = z
an:
	a2 = m.G1
	if a2 == 0 {
		L = Y
		ac = q
		goto M
	}
	ao = Y
	goto r
am:
	m.StepsLeft = b - 1
	a0 = Fn2281(m, z, 100)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = c
		i = d
		j = e
		k = z
		l = q
		n = 0
		goto a
	}
	Y = a0
	goto an
s:
	a4 = *(*int32)(unsafe.Add(a, _consts[28]))
	H = base.B2i32(a4 == 0)
	goto t
u:
	if H != 0 {
		aq = H
		ab = q
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[35]))
	I = a6
	goto v
w:
	m.StepsLeft = b - 1
	a8 = m.T0[I].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a9 = m.G1
	if a9 == ap {
		h = c
		i = d
		j = e
		k = I
		l = q
		n = ap
		goto a
	}
	t = a8
	goto x
y:
	bb = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bb) <= 99 {
		goto ao
	}
ap:
	ax = *(*int64)(unsafe.Add(a, _consts[37]))
	if ax <= 0 {
		goto c
	}
	ay = base.I64_extend_i32_s(t)
	az = int64(*(*uint32)(unsafe.Add(a, _consts[30])))
	if ax-ay <= az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
c:
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	A = bc
	goto z
ao:
	*(*int32)(unsafe.Add(a, _consts[36])) = 100
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	aA = *(*int64)(unsafe.Add(a, _consts[40]))
	if aA == 0 {
		goto c
	}
	if az < aA-ay {
		goto c
	}
	s = c
	U = d
	D = e
	E = t
	F = q
	goto b
A:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = c
		i = d
		j = e
		k = t
		l = A
		n = 2
		goto a
	}
	r = be
	goto B
C:
	if r == 0 {
		s = c
		U = d
		D = e
		E = r
		F = A
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	J = bh
	goto D
E:
	m.StepsLeft = b - 1
	bj = m.T0[J].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = c
		i = d
		j = e
		k = r
		l = J
		n = 3
		goto a
	}
	Z = bj
	goto F
G:
	bm = 28480744
	bn = *(*int32)(unsafe.Add(a, _consts[30]))
	aa = bn + Z
	*(*int32)(unsafe.Add(a, _consts[30])) = aa
	bo = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(bo) < uint32(aa) {
		goto ar
	}
as:
	bp = 28480780
	bq = *(*int32)(unsafe.Add(a, _consts[31]))
	B = bq + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = B
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(B) <= uint32(br) {
		f = r
		ad = B
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = B
	f = r
	ad = B
	goto d
ar:
	*(*int32)(unsafe.Add(a, _consts[41])) = aa
	goto as
I:
	bt = *(*int32)(unsafe.Add(a, _consts[39]))
	K = bt
	goto J
K:
	m.StepsLeft = b - 1
	bv = m.T0[K].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = c
		i = d
		j = e
		k = K
		l = ab
		n = 4
		goto a
	}
	ar = bv
	goto L
N:
	as = 0
	at = base.B2i32(d == as)
	base.MemoryFill(m, f, as, int32(100))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(u)
	if d != 0 {
		goto at
	}
	ae = 90
au:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	if e == 0 {
		goto av
	}
	av = ae
	af = e
aw:
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(af)
	ag = av
	N = af
	O = at
	goto O
at:
	ae = d
	goto au
av:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+120)))
	au = bA << 30 >> 31
	av = au
	af = au & 67
	goto aw
P:
	m.StepsLeft = b - 1
	bC = Fn3274(m, c, x)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = c
		i = ag
		j = N
		k = f
		l = O
		n = 5
		goto a
	}
	P = bC
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	goto S
T:
	m.StepsLeft = b - 1
	bG = Fn3274(m, c, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = P
		j = N
		k = f
		l = O
		n = 6
		goto a
	}
	ah = bG
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	m.StepsLeft = b
	return f
W:
	m.StepsLeft = b - 1
	Fn2325(m, C, 25232207, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = C
		i = Q
		j = R
		k = S
		l = T
		n = 7
		goto a
	}
	goto X
Y:
	V = U
	goto Z
aa:
	if V != 0 {
		aw = V
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	W = bN
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2257(m, W, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = s
		i = W
		j = D
		k = E
		l = F
		n = 8
		goto a
	}
	goto ad
af:
	ai = aw
	goto ag
ah:
	if ai != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = bS
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2257(m, aj, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = aj
		i = ai
		j = D
		k = E
		l = F
		n = 9
		goto a
	}
	goto f
ak:
	m.StepsLeft = b
	return 0
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	a2 = Fn3191(m, F, J, h, ar)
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
	a7 = Fn2281(m, G, 52)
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
	bf = Fn2281(m, K, 52)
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
	Fn2257(m, O, b)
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
	bw = Fn2281(m, z, 52)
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
	Fn2325(m, h, 25360356, x)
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
	bH = Fn3363(m, A, H, 3)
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
	Fn2257(m, ak, aj)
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
func Fn3441(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, q, aC, aD, aE, aF, aG, u, e, aa, ab int32
	var K, aH, aI, aJ, aK, aL, aM, aN, g, aO, L, v, w, aP, x, ac int32
	var ad, y, p, r, z, aQ, aR, A, aS, aT, B, aU, ae, aV, aW, N int32
	var aX, aY, af, aZ, a0, ag, ah, ai, aj, O, a1, a2, C, a3, ak, a4 int32
	var a5, a6, al, am, P, a7, a8, b, D, Q, R, a9, S, an, T, d int32
	var h, ba, E, bb, bc, bd, be, bf, bg, bh, bi, ao, ap, U, bj, bk int32
	var bl, bm, V, bn, bo, F, bp, bq, G, br, bs, bt, W, bu, bv, bw int32
	var bx, by, aq, ar, as, bz, bA, H, bB, bC, bD, bE, at, X, bF, f int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, o, bQ, bR, I, bS, bT int32
	var J, bU, bV, bW, Y, bX, bY, bZ, b0, b1, au, av, aw, b2, b3, Z int32
	var b4, b5, b6, i, j, k, l, n, b7, b8, b9, ca, cb, cc, s, cd int32
	var ce, cf int32
	_, _, _, _, _, _ = aY, aZ, bv, bx, bY, b0
	t = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	u = l0
	e = l1
	aa = t
	ab = t
	K = t
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	g = t
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	v = aa
	w = ab
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = u
	p = v
	r = w
	z = K
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	A = y
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	B = A
s:
	aU = m.G1
	ae = 0
	if base.B2i32(aU == ae)|base.B2i32(g == ae) != 0 {
		goto t
	}
	N = B
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	ah = N
	ai = r
w:
	aj = ah
	O = ai
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	C = aj
z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	al = O
D:
	am = C
	P = al
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	b = am
	D = p
	Q = P
	R = z
e:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
	T = D
	d = Q
	h = R
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	E = T
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	U = E
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	V = U
f:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	F = V
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	G = F
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	W = G
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	ar = W
W:
	as = ar
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	H = as
Z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	at = H
ad:
	X = at
ae:
	bF = m.G1
	if bF|b == 0 {
		o = X
		goto g
	}
	f = X
d:
	bG = m.G1
	if bG == 0 {
		goto af
	}
ag:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
ai:
	bP = m.G1
	if bP == 0 {
		goto b
	}
	o = f
g:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	I = b
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	J = I
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	Y = J
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	av = Y
aq:
	aw = av
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	Z = aw
at:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
b:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
c:
	m.StepsLeft = c
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u = aC
	e = aG
	aa = aD
	ab = aE
	K = aF
	goto i
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	m.StepsLeft = c
	return
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if L&17408 == 0 {
		goto c
	}
	v = L
	w = base.B2i32(L&1024 == 0)
	goto m
n:
	if w != 0 {
		b = u
		D = v
		Q = w
		R = K
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	ac = base.B2i32(x&1 == 0)
	if x&1 == 0 {
		b = u
		D = v
		Q = x
		R = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	y = base.B2i32(ad == 0)
	p = ad
	r = x
	z = ac
	goto o
p:
	if y != 0 {
		am = y
		P = r
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	A = base.B2i32(aR == 0)
	goto q
r:
	if A != 0 {
		aj = A
		O = r
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, _consts[29]))
	B = aT
	goto s
t:
	m.StepsLeft = c - 1
	aV = m.T0[B].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = B
		j = p
		k = r
		l = z
		n = 0
		goto a
	}
	N = aV
	goto u
v:
	aY = 28480744
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = af - N
	aZ = 28480780
	a0 = *(*int32)(unsafe.Add(a, _consts[31]))
	ag = a0 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ag
	ah = ag
	ai = af
	goto w
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	C = a2
	goto z
A:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	ak = 1
	a4 = m.G1
	if a4 == ak {
		i = C
		j = p
		k = O
		l = z
		n = ak
		goto a
	}
	goto B
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	al = a6
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	a8 = P & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a8)
	m.StepsLeft = c
	return
G:
	if D&16384 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if S == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(S)+16))
	T = S
	d = an
	h = base.B2i32(an == 0)
	goto H
I:
	if h != 0 {
		X = T
		goto ae
	}
	E = base.B2i32(b == 0)
	goto J
K:
	if E != 0 {
		V = E
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bc) <= uint32(d) {
		goto aw
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bd) <= uint32(d) {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bg)) {
		bh = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bh
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
		f = bi
		goto d
	}
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		V = ap
		goto f
	}
	U = ap
	goto L
ax:
	be = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = bf
	goto d
M:
	m.StepsLeft = c - 1
	Fn2256(m, b, d)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = b
		j = U
		k = d
		l = h
		n = 2
		goto a
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = bm
	goto d
P:
	bo = *(*int32)(unsafe.Add(a, _consts[28]))
	F = base.B2i32(bo == 0)
	goto Q
R:
	if F != 0 {
		as = F
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, _consts[29]))
	G = bq
	goto S
T:
	m.StepsLeft = c - 1
	bs = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = b
		j = G
		k = d
		l = h
		n = 3
		goto a
	}
	W = bs
	goto U
V:
	bv = 28480744
	bw = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bw - W
	bx = 28480780
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = by - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aq
	ar = aq
	goto W
Y:
	bA = *(*int32)(unsafe.Add(a, _consts[32]))
	H = bA
	goto Z
aa:
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = b
		j = H
		k = d
		l = h
		n = 4
		goto a
	}
	goto ab
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	at = bE
	goto ad
af:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bH) <= uint32(f) {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bI) <= uint32(f) {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bK)) {
		bL = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bL
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto b
	}
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bM == 0 {
		o = f
		goto g
	}
	goto ag
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto b
ah:
	m.StepsLeft = c - 1
	Fn2256(m, b, f)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = b
		j = f
		k = d
		l = h
		n = 5
		goto a
	}
	goto ai
aj:
	if o == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[28]))
	I = base.B2i32(bR == 0)
	goto ak
al:
	if I != 0 {
		aw = I
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, _consts[29]))
	J = bT
	goto am
an:
	m.StepsLeft = c - 1
	bV = m.T0[J].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = J
		j = o
		k = d
		l = h
		n = 6
		goto a
	}
	Y = bV
	goto ao
ap:
	bY = 28480744
	bZ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bZ - Y
	b0 = 28480780
	b1 = *(*int32)(unsafe.Add(a, _consts[31]))
	au = b1 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = au
	av = au
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, _consts[32]))
	Z = b3
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[Z].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = Z
		j = o
		k = d
		l = h
		n = 7
		goto a
	}
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto c
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	Fn3783(m, c, bm, e)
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
	Fn3784(m, n, c, aC, e)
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
	cC = Fn3785(m, c)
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
	Fn3783(m, d, bB, e)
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
	Fn3784(m, p, d, bC, e)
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
	c4 = Fn3785(m, d)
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
	db = Fn3786(m, V, C)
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
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, _consts[22]))
	H = cf
	goto y
z:
	aX = cg
	goto A
B:
	m.StepsLeft = b - 1
	ci = Fn2261(m)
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
	co = Fn2265(m, as)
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
	cD = *(*int32)(unsafe.Add(a, _consts[22]))
	N = cD
	goto L
M:
	bc = cE
	goto N
O:
	m.StepsLeft = b - 1
	cG = Fn2261(m)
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
	cM = Fn2268(m, e, au)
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
	cV = *(*int32)(unsafe.Add(a, _consts[22]))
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
	cY = Fn2261(m)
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
	c3 = Fn2265(m, aO)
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
func Fn3791(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, j int32
	var b, al, am, an, C, ao, H, bm, bn, bo, bp, bq, br, bs, n, bt int32
	var bu, ap, bv, aq, q, I, o, k, bw, bx, J, by, bz, K, bA, ar int32
	var bB, bC, W, bD, bE, as, bF, bG, at, au, av, aw, X, bH, bI, L int32
	var bJ, ax, bK, ay, az, bL, aA, aB, aC, D, r, E, s, bM, bN, aD int32
	var bO, Y, bP, bQ, bR, d, bS, Z, bT, N, bU, aE, bV, aF, bW, aG int32
	var aa, aH, aI, aJ, ab, F, t, O, bX, bY, bZ, b0, P, b1, b2, Q int32
	var b3, b4, b5, ac, b6, b7, b8, b9, ca, aK, aL, aM, aN, cb, cc, ad int32
	var cd, ce, aO, cf, aP, cg, ae, af, ch, R, ci, e, aQ, ag, aR, aS int32
	var aT, g, ah, aU, aV, aW, ai, aX, G, aY, S, aZ, aj, a0, a1, ak int32
	var T, a2, a3, a4, a5, a6, a7, cj, a8, h, ck, U, cl, cm, u, v int32
	var w, x, y, z, A, cn, co, cp, cq, cr, cs, i, ct, cu, cv int32
	var cw, V, cx, p, B int64
	_, _, _, _ = bE, bF, b7, b9
	l = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	j = l0
	b = l1
	al = l
	am = l
	an = l
	C = l
	ao = l
	V = 0
	H = l
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	n = l
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	q = al
	I = am
	o = an
	k = ao
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	J = I
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	K = J
n:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(n == ar) != 0 {
		goto o
	}
	W = K
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	au = W
	av = C
r:
	aw = au
	X = av
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	L = aw
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	ay = L
	az = X
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	D = q
	r = ay
	E = az
	s = H
z:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Y = D
	p = V
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	d = Y
D:
	bS = m.G1
	if bS != 0 {
		goto E
	}
	Z = base.B2i32(d == 0)
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	ab = j
	F = r
	t = Z
	O = E
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	bZ = m.G1
	if bZ == 0 {
		goto K
	}
	P = ab
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	Q = P
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
	ac = t
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
	aL = Q
R:
	aM = aL
	aN = ac
S:
	cb = m.G1
	if cb == 0 {
		goto T
	}
	ad = aM
U:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	aO = F
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	aP = aO
Z:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
ab:
	ae = d
	af = aP
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
c:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = be
	b = bl
	al = bf
	am = bg
	an = bh
	C = bi
	ao = bj
	V = cw
	H = bk
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = A
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = c
	return
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	n = bs
	goto h
i:
	bu = m.G0
	ap = bu - 32
	m.G0 = ap
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = aq
	I = base.B2i32(aq == 0)
	o = bv
	k = ap
	goto j
k:
	if I != 0 {
		ay = I
		az = C
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, _consts[28]))
	J = base.B2i32(bx == 0)
	goto l
m:
	if J != 0 {
		aw = J
		X = C
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, _consts[29]))
	K = bz
	goto n
o:
	m.StepsLeft = c - 1
	bB = m.T0[K].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		u = j
		v = q
		w = K
		x = o
		y = C
		B = V
		z = H
		A = 0
		goto b
	}
	W = bB
	goto p
q:
	bE = 28480744
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = as - W
	bF = 28480780
	bG = *(*int32)(unsafe.Add(a, _consts[31]))
	at = bG - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = at
	au = at
	av = as
	goto r
t:
	bI = *(*int32)(unsafe.Add(a, _consts[32]))
	L = bI
	goto u
v:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, q)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bK = m.G1
	if bK == ax {
		u = j
		v = q
		w = L
		x = o
		y = X
		B = V
		z = H
		A = ax
		goto b
	}
	goto w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = aC
	r = aA
	E = aB
	s = base.B2i32(aC == 0)
	goto z
A:
	if s == 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = base.B2i32(aD <= r)
	if aD <= r {
		goto ae
	}
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	Y = bO
	p = base.I64_extend_i32_s(E) + cx<<37
	goto B
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ae = D
	af = bN
	goto ac
C:
	m.StepsLeft = c - 1
	bQ = Fn3800(m, j, p)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = j
		v = Y
		w = r
		x = o
		y = E
		B = p
		z = s
		A = 2
		goto b
	}
	d = bQ
	goto D
E:
	Z = o
	goto F
G:
	if Z != 0 {
		aO = r
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N <= 3 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	aF = bV << 8
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	aG = aF | bW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	aa = aG
	aH = aF
ak:
	if base.B2i32(4 <= aa)&base.B2i32(aa <= N) != 0 {
		aP = N
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 267
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(k))) = p
	ab = aJ
	F = N
	t = aI
	O = aH
	goto H
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = bU
	aH = E
	goto ak
I:
	m.StepsLeft = c - 1
	Fn3728(m, t, 25372366, k)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		u = ab
		v = d
		w = F
		x = t
		y = O
		B = p
		z = s
		A = 3
		goto b
	}
	goto J
K:
	b0 = *(*int32)(unsafe.Add(a, _consts[28]))
	P = base.B2i32(b0 == 0)
	goto L
M:
	if P != 0 {
		aM = P
		aN = t
		goto S
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = b2
	goto N
O:
	m.StepsLeft = c - 1
	b4 = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = Q
		v = d
		w = F
		x = t
		y = O
		B = p
		z = s
		A = 4
		goto b
	}
	ac = b4
	goto P
Q:
	b7 = 28480744
	b8 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = b8 - ac
	b9 = 28480780
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	aK = ca - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aK
	aL = aK
	goto R
T:
	cc = *(*int32)(unsafe.Add(a, _consts[32]))
	ad = cc
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ad
		v = d
		w = F
		x = aN
		y = O
		B = p
		z = s
		A = 5
		goto b
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	goto ab
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	if af <= R {
		goto al
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = R + ci
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ag = aQ & 255
	if 0 <= aQ {
		goto am
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aS = aR & 255
	if 0 <= aR {
		goto an
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aT {
		goto ao
	}
	g = k + 24
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ah {
		goto ap
	}
	aU = 255
	aV = ah & aU
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ai = aW & aU
	if 0 <= aW {
		goto aq
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	G = (aX&127 | aV<<14) & 2080895
	if 0 <= aX {
		goto ar
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	S = (ai<<14 | aY&127) & 2080895
	if 0 <= aY {
		goto as
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aj = aZ | G<<14
	a0 = base.I32_extend8_s(aZ)
	if 0 <= a0 {
		goto at
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ak = a1&255 | S<<14
	T = S | G<<7
	if 0 <= a1 {
		goto au
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	a3 = a2&255 | aj<<14
	if 0 <= a2 {
		goto av
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	a6 = a5&255 | ak<<14
	a7 = a3 & 2080895
	if 0 <= a5 {
		goto aw
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a8 = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a6<<8&532709120|(cj|a7<<(uint(a8)%32))) | base.I64_extend_i32_u(int32(uint32(a0)>>3)&a8|T<<4)<<32
	h = 9
a:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck & 2147483647
	U = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + R
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 1
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	U = 1
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS | ag<<7&16256
	U = 2
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT | (aS<<7&16256 | ag<<14&2080768)
	U = 3
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ah) & 255
	h = 1
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aV<<7&16256 | ai)
	h = 2
	goto a
ar:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(G | ai<<7&16256)
	h = 3
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(S | G<<7)
	h = 4
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aj|S<<7) | base.I64_extend_i32_u(int32(uint32(G)>>18))<<32
	h = 5
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ak|aj<<7&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	h = 6
	goto a
av:
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a3&-266354561|ak<<(uint(a4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
	h = a4
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a6&-266354561|a7<<7) | base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
	h = 8
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
ag:
	m.G0 = k + 32
	goto ah
}
func Fn3800(m *base.Module, l0 int32, l1 int64) int32 {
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
	br = Fn2511(m, i, h)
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
	bw = Fn2503(m, i)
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
	bG = Fn2475(m, Q, O, P, 25244537, h, 0, g)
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
	Fn3728(m, T, 25372366, w)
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
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bT = Fn2261(m)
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
	bY = Fn2265(m, E)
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
	b3 = Fn2505(m, W, V, e, 0, 1561)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[28]))
	X = base.B2i32(b7 == 0)
	goto ah
ai:
	if X != 0 {
		aU = X
		aV = J
		goto ao
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ce = 28480744
	aQ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aQ - al
	cf = 28480780
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	aR = cg - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aR
	aS = aR
	aT = aQ
	goto an
ap:
	ci = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn3840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, c int32
	var n, ar, as, at, D, au, av, bE, bF, bG, bH, bI, bJ, bK, E, bL int32
	var bM, aw, bN, ax, ay, F, G, w, o, x, bO, az, bP, bQ, bR, p int32
	var H, y, bS, aA, aB, I, J, aC, bT, bU, aD, bV, bW, z, r, bX int32
	var aE, bY, aF, bZ, b0, K, b1, aG, S, b2, b3, aH, b4, s, b5, aI int32
	var aJ, aK, T, b6, aL, aM, aN, aO, aP, b7, U, V, aQ, t, k, q int32
	var u, W, v, aR, L, aS, aT, A, b8, aU, N, d, X, b9, Y, ca int32
	var cb, cc, aV, aW, Z, f, aX, aY, aZ, h, aa, a0, a1, a2, ab, a3 int32
	var B, a4, O, a5, ac, a6, a7, ad, P, a8, a9, ba, bb, bc, bd, cd int32
	var be, i, ce, bf, cf, Q, ae, af, cg, ag, bg, bh, bi, ch, ci, ah int32
	var ai, cj, ck, cl, cm, aj, ak, al, am, an, cn, co, cp, cq, cr, cs int32
	var g, ct, cu, cv int32
	var bj, cw, cx, bk, bl, cy, bm, bn, cz, C, ao, R, l, bo, bp, cA int64
	var cB, ap, bq, cC, aq int64
	j = 0
	bj = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	c = l0
	n = l1
	ar = j
	as = j
	at = j
	D = j
	au = j
	bk = bj
	av = j
	bl = bj
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	E = j
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	F = ar
	G = as
	w = at
	o = au
	C = bk
	x = av
	ao = bl
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	p = n
	H = F
	y = G
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	I = H
	J = D
	aC = j
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	z = I
	r = J
	l = C
r:
	bX = m.G1
	if z != 0 {
		goto s
	}
	aE = 1
t:
	if aE != 0 {
		goto u
	}
	S = z
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(E == 1) != 0 {
		goto w
	}
	s = r
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	aJ = S
z:
	aK = aJ
	T = s
	bo = l
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	aM = p
C:
	aN = aM
	aO = aK
	aP = T
	bp = bo
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	Q = aN
	ae = aO
	af = aP
	ap = bp
e:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	ag = Q
	bg = ae
	bh = y
	bi = af
	bq = ap
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	ah = bg
	ai = bh
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(E == 2) != 0 {
		goto J
	}
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
b:
	cm = m.G1
	if cm == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 48
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bw
	n = bD
	ar = bx
	as = by
	at = bz
	D = bA
	au = bB
	bk = cw
	av = bC
	bl = cx
	goto h
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = an
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ao
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 48
	m.StepsLeft = b
	return
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	E = bK
	goto j
k:
	bM = m.G0
	aw = bM - 16
	m.G0 = aw
	cy = *(*int64)(unsafe.Add(a, uint32(n)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+96))
	bn = bm + base.I64_extend_i32_s(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = int64(*(*int32)(unsafe.Add(a, uint32(ay)+8)))
	F = base.B2i32(cz < bn)
	G = ay
	w = ax
	o = bN
	C = bn
	x = aw
	ao = bm
	goto l
m:
	if F != 0 {
		ag = n
		bg = F
		bh = G
		bi = D
		bq = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(az)+44))
	if bP != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	p = az
	H = base.B2i32(bR < 2)
	y = bQ
	goto n
o:
	if H != 0 {
		aN = p
		aO = H
		aP = D
		bp = C
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = w + 8
	I = base.B2i32(uint32(aA) < uint32(aB))
	J = aA
	aC = aB
	goto p
q:
	if I == 0 {
		goto O
	}
	if J != 0 {
		goto P
	}
	aD = 64
Q:
	R = base.I64_extend_i32_s(aD)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(R) < uint64(base.I64_extend_i32_u(aC)) {
		R = R << 1
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, _consts[22]))
	z = bW
	r = bV
	l = R
	goto r
O:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = I
	T = bU
	bo = C
	goto A
P:
	aD = J
	goto Q
s:
	aE = bX
	goto t
u:
	bY = m.G1
	aF = 0
	if base.B2i32(bY == aF)|base.B2i32(E == aF) != 0 {
		goto S
	}
	K = z
T:
	b1 = m.G1
	if K != 0 {
		goto U
	}
	aG = 1
V:
	if aG == 0 {
		Q = p
		ae = K
		af = r
		ap = l
		goto e
	}
	S = K
	goto v
S:
	m.StepsLeft = b - 1
	bZ = Fn2261(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aj = p
		ak = z
		al = y
		am = r
		aq = l
		an = 0
		goto d
	}
	K = bZ
	goto T
U:
	aG = b1
	goto V
w:
	m.StepsLeft = b - 1
	b3 = Fn2268(m, r, l)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b4 = m.G1
	if b4 == aH {
		aj = p
		ak = S
		al = y
		am = r
		aq = l
		an = aH
		goto d
	}
	s = b3
	goto x
y:
	aI = base.B2i32(s == 0)
	if s == 0 {
		Q = p
		ae = aI
		af = s
		ap = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(l)
	aJ = aI
	goto z
B:
	aL = w + T
	*(*int64)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto C
E:
	U = y + base.I32_wrap_i64(ao)
	V = w + U
	aQ = 0
	t = aQ
	k = U
	q = U
	u = aQ
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = o + 4 + u<<2
	v = u
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if t <= aR {
		goto X
	}
	bf = v + 1
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf != cf {
		W = W + 4
		v = bf
		goto W
	}
	cB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	goto b
X:
	if uint32(V) <= uint32(q) {
		d = q
		X = 0
		goto f
	}
	L = q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aT = base.B2i32(aS == 1)
	if aS == 1 {
		d = L
		X = aT
		goto f
	}
	A = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(A) {
		goto aa
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aU = A + 1
	if b8 < 0 {
		A = aU
		goto Z
	}
	N = aU
ab:
	if uint32(N) < uint32(V) {
		L = N
		goto Y
	}
	d = N
	X = aT
f:
	if t == aR {
		goto ac
	}
ad:
	if X == 0 {
		goto ae
	}
	aV = d + 2
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Z = aW & 255
	if 0 <= aW {
		t = Z
		k = d
		q = aV
		u = v
		goto c
	}
	f = d + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	aY = aX & 255
	if 0 <= aX {
		goto af
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if 0 <= aZ {
		goto ag
	}
	h = x + 8
	aa = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aa {
		goto ah
	}
	a0 = 255
	a1 = aa & a0
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	ab = a2 & a0
	if 0 <= a2 {
		goto ai
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	B = (a3&127 | a1<<14) & 2080895
	if 0 <= a3 {
		goto aj
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	O = (ab<<14 | a4&127) & 2080895
	if 0 <= a4 {
		goto ak
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = a5 | B<<14
	a6 = base.I32_extend8_s(a5)
	if 0 <= a6 {
		goto al
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	ad = a7&255 | O<<14
	P = O | B<<7
	if 0 <= a7 {
		goto am
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	a9 = a8&255 | ac<<14
	if 0 <= a8 {
		goto an
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	bc = bb&255 | ad<<14
	bd = a9 & 2080895
	if 0 <= bb {
		goto ao
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	be = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(bc<<8&532709120|(cd|bd<<(uint(be)%32))) | base.I64_extend_i32_u(int32(uint32(a6)>>3)&be|P<<4)<<32
	i = 9
a:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	t = ce & 2147483647
	k = d
	q = f + i
	u = v
	goto c
aa:
	N = A
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b9 == 1 {
		goto ap
	}
	Y = d - k
	if Y != 0 {
		goto aq
	}
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cc + Y
	goto ad
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - k
	goto b
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	base.MemoryCopy(m, ca+cb, k, Y)
	goto ar
ae:
	cA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cA
	goto b
af:
	t = aY | Z<<7&16256
	k = d
	q = d + 3
	u = v
	goto c
ag:
	t = aZ | (aY<<7&16256 | Z<<14&2080768)
	k = d
	q = d + 4
	u = v
	goto c
ah:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aa) & 255
	i = 1
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a1<<7&16256 | ab)
	i = 2
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(B | ab<<7&16256)
	i = 3
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(O | B<<7)
	i = 4
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ac|O<<7) | base.I64_extend_i32_u(int32(uint32(B)>>18))<<32
	i = 5
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ad|ac<<7&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	i = 6
	goto a
an:
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a9&-266354561|ad<<(uint(ba)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>11))<<32
	i = ba
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(bc&-266354561|bd<<7) | base.I64_extend_i32_u(int32(uint32(P)>>4))<<32
	i = 8
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = 7
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = c + 32
	ai = ci
	goto I
J:
	m.StepsLeft = b - 1
	Fn3854(m, ai, ag, o, ah)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aj = ag
		ak = ah
		al = ai
		am = bi
		aq = bq
		an = 2
		goto d
	}
	goto K
L:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cC
	goto b
M:
	m.G0 = x + 16
	goto N
}
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, cV, cW, cX, cY, cZ, h, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c, v, bA, aM, w, bB, aN, bC, bD, c9, da, db, dc, dd, de, df int32
	var i, dg, dh, aO, bE, di, bF, aP, ap, C, aQ, dj, bG, dk, dl, bH int32
	var bI, bJ, aq, aR, bK, bL, aS, bM, aT, dm, bN, bO, bP, bQ, ar, aU int32
	var D, E, k, d, dn, as, at, do, ae, dp, dq, dr, ds, dt, F, du int32
	var dv, dw, dx, dy, dz, e, G, bR, bS, bT, aV, dA, dB, dC, dD, dE int32
	var dF, dG, aW, dH, aX, bU, bV, H, aY, au, dI, dJ, dK, bW, aZ, a0 int32
	var a1, dL, bX, bY, dM, dN, bZ, dO, dP, b0, I, J, a2, dQ, dR, dS int32
	var a3, av, dT, b1, dU, dV, a4, dW, dX, b2, a5, dY, b3, b4, b5, b6 int32
	var dZ, d0, d1, d2, d3, d4, K, d5, d6, d7, af, b7, d8, a6, d9, a7 int32
	var a8, ea, b8, aw, eb, ag, ec, ed, ee, ef, eg, L, eh, ei, ej, ek int32
	var el, em, f, N, b9, ca, cb, a9, en, eo, ep, eq, er, es, et, ba int32
	var eu, bb, cc, cd, O, bc, ax, ev, ew, ex, ce, bd, be, bf, ey, cf int32
	var cg, ez, eA, ch, eB, eC, ci, P, Q, bg, eD, eE, eF, bh, ay, eG int32
	var cj, eH, eI, bi, eJ, eK, ck, bj, eL, cl, cm, cn, co, eM, eN, eO int32
	var eP, eQ, eR, R, eS, eT, eU, ah, eV, cp, cq, x, eW, cr, cs, S int32
	var bk, y, eX, ai, eY, eZ, e0, e1, e2, T, e3, e4, e5, e6, e7, e8 int32
	var g, U, ct, cu, cv, bl, e9, fa, fb, fc, fd, fe, ff, bm, fg, bn int32
	var cw, cx, V, bo, az, fh, fi, fj, cy, bp, bq, br, fk, cz, cA, fl int32
	var fm, cB, fn, fo, cC, W, X, bs, fp, fq, fr, bt, aA, fs, cD, ft int32
	var fu, bu, fv, fw, cE, bv, fx, cF, cG, cH, cI, fy, fz, fA, fB, fC int32
	var fD, Y, fE, fF, fG, aj, fH, z, fI, fJ, ak, fK, cJ, fL, fM, fN int32
	var aB, fO, fP, aC, fQ, fR, fS, fT, Z, fU, fV, aD, bw, cK, cL, aa int32
	var A, aE, aF, aG, fW, fX, fY, fZ, ab, al, am, f0, f1, f2, aH, f3 int32
	var bx, f4, an, f5, cM, f6, f7, f8, aI, f9, by, ga, gb, gc, gd, cN int32
	var ge, cO, gf, aJ, gg, gh, gi, cP, u, gj, l, n, o, p, q, r int32
	var s, gk, gl, gm, gn, gp, gq, j, gr, gs, gt int32
	var gu, aK, gv, cQ, cR, gw, cS, cT, gx, bz, cU, B, gy, aL, ao, ac int64
	var t int64
	ad = 0
	cV = m.G1
	if cV == 2 {
		goto r
	}
	c = l0
	v = l1
	bA = l2
	aM = l3
	w = l4
	bB = ad
	aK = 0
	aN = ad
	bC = ad
	bD = ad
s:
	c9 = m.G1
	if c9 == 2 {
		goto t
	}
	i = ad
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = bA
	ap = bB
	C = bC
	aQ = bD
w:
	dj = m.G1
	bG = 0
	if base.B2i32(dj == bG)|base.B2i32(i == bG) != 0 {
		goto x
	}
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	ar = v
	aU = aP
	D = aM
	E = w
	k = ap
	B = aK
	d = aN
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	as = ar
	at = aU
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	a6 = at
E:
	d9 = m.G1
	if d9 == 0 {
		aa = as
		A = a6
		aE = D
		aF = E
		aG = k
		ac = B
		goto f
	}
	a7 = as
	a8 = a6
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	aw = a7
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cp = a8
J:
	cq = aw
	x = cp
K:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	S = cq
	bk = D
	y = E
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	z = k
O:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	ak = bk
	aL = B
Q:
	fK = m.G1
	if ak != 0 {
		goto R
	}
	cJ = 1
S:
	if cJ == 0 {
		aC = ak
		goto g
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	aB = ak
U:
	fO = m.G1
	if fO == 0 {
		goto V
	}
	aC = aB
g:
	fQ = m.G1
	if fQ != 0 {
		goto W
	}
	ao = aL + 1
X:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
	Z = aC
Z:
	fU = m.G1
	if fU == 0 {
		goto aa
	}
	cK = y
	cL = z
ab:
	aa = S
	A = x
	aE = Z
	aF = cK
	aG = cL
	ac = ao
f:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	ab = aE
	al = aF
	am = aG
ad:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aH = aa
af:
	f3 = m.G1
	if f3 == 0 {
		goto ag
	}
	an = aH
ah:
	f5 = m.G1
	if an != 0 {
		goto ai
	}
	cM = 1
aj:
	if cM != 0 {
		goto ak
	}
	cN = an
al:
	ge = m.G1
	if ge == 0 {
		goto am
	}
	aJ = cN
h:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
	cP = aJ
ao:
	u = cP
b:
	gj = m.G1
	if gj == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 44
	cZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = c0
	v = c8
	bA = c1
	aM = c2
	w = c3
	bB = c4
	aK = gu
	aN = c5
	bC = c6
	bD = c7
	goto s
a:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = s
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aQ
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 44
	m.StepsLeft = b
	return 0
t:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	i = df
	goto u
v:
	dh = m.G0
	aO = dh - 16
	m.G0 = aO
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bE
	ap = bF
	C = aO
	aQ = di
	goto w
x:
	m.StepsLeft = b - 1
	Fn3927(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		l = v
		n = aP
		o = aM
		p = w
		q = ap
		t = aK
		r = aN
		s = 0
		goto a
	}
	goto y
z:
	bH = 0
	if v&256 != 0 {
		goto aq
	}
	aq = bH
	aR = bH
	cR = aK
ar:
	if v&512 != 0 {
		goto as
	}
	aS = aq
	bM = ap
	cT = cR
at:
	if v&1024 != 0 {
		goto au
	}
	bO = aS
	bP = w
	cU = cT
	bQ = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v & 255
	ar = base.B2i32(aR == 0)
	aU = bO
	D = aR
	E = bP
	k = bM
	B = cU
	d = bQ
	goto A
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	gv = int64(*(*uint16)(unsafe.Add(a, uint32(bI)+16)))
	cQ = int64(1) << (uint(gv) % 64) & 1125899907104772
	if cQ == 0 {
		goto aw
	}
	bJ = bI
ax:
	aq = 1
	aR = bJ
	cR = cQ
	goto ar
aw:
	bJ = 0
	goto ax
as:
	bK = *(*int32)(unsafe.Add(a, uint32(aq<<2+w)))
	gw = int64(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	cS = int64(1) << (uint(gw) % 64) & 1125899907104772
	if cS == 0 {
		goto ay
	}
	bL = bK
az:
	aS = aq + 1
	bM = bL
	cT = cS
	goto at
ay:
	bL = 0
	goto az
au:
	aT = *(*int32)(unsafe.Add(a, uint32(w+aS<<2)))
	gx = int64(*(*uint16)(unsafe.Add(a, uint32(aT)+16)))
	bz = int64(1) << (uint(gx) % 64) & 1125899907104772
	dm = base.B2i32(bz == 0)
	if bz == 0 {
		goto aA
	}
	bN = aT
aB:
	bO = aT
	bP = dm
	cU = bz
	bQ = bN
	goto av
aA:
	bN = 0
	goto aB
B:
	if ar != 0 {
		a7 = ar
		a8 = aU
		goto F
	}
	as = 128
	at = C + 12
	goto C
D:
	ae = 0
	dp = m.G1
	if dp == 2 {
		goto aC
	}
	e = D
	G = at
	bR = ae
	bS = ae
	bT = ae
	aV = ae
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	aW = ae
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	H = bR
	aY = bS
	au = bT
aH:
	dI = m.G1
	if dI == 0 {
		goto aI
	}
	a0 = aY
	a1 = aV
aJ:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(aW == bX) != 0 {
		goto aK
	}
	bZ = a0
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	b0 = H
aN:
	I = b0
	J = bZ
	a2 = a1
i:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	a3 = I
	av = a2
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
aR:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aW == 1) != 0 {
		goto aS
	}
	b2 = au
aT:
	a5 = b2
j:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = 1
	d8 = m.G1
	if d8 == b7 {
		l = as
		n = at
		o = D
		p = E
		q = k
		t = B
		r = d
		s = b7
		goto a
	}
	a6 = af
	goto E
aC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = du
	G = dz
	bR = dv
	bS = dw
	bT = dx
	aV = dy
	goto aD
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b6
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = b5
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	af = 0
	goto c
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aW = dG
	goto aF
aG:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(aX))%64)&1125899907104772 != 0 {
		bV = 514
		H = aX
		aY = base.B2i32(aX&bV != bV)
		au = 0
		goto aH
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	af = bU
	goto c
aI:
	if aY != 0 {
		goto aV
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dJ == 1 {
		dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
		I = H
		J = dK
		a2 = aV
		goto i
	}
aV:
	bW = 0
	aZ = H & 1
	if aZ != 0 {
		I = H
		J = bW
		a2 = aZ
		goto i
	}
	a0 = bW
	a1 = aZ
	goto aJ
aK:
	bY = 1
	m.StepsLeft = b - 1
	dM = Fn2274(m, e, bY)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bY {
		b3 = H
		b4 = a0
		b5 = a1
		b6 = 0
		goto k
	}
	bZ = dM
	goto aL
aM:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	b0 = dP
	goto aN
aO:
	if I&2 == 0 {
		goto aW
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dR == 1 {
		dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(G))) = dS
		af = J
		goto c
	}
aW:
	a3 = base.B2i32(I&16 == 0)
	av = I
	goto aP
aQ:
	if a3 == 0 {
		goto aX
	}
	if av&1 != 0 {
		a5 = au
		goto j
	}
	goto aR
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av&1024 == 0 {
		a5 = b1
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + dU
	af = J
	goto c
aS:
	a4 = 1
	m.StepsLeft = b - 1
	dW = Fn2403(m, e, a4)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == a4 {
		b3 = a3
		b4 = J
		b5 = av
		b6 = a4
		goto k
	}
	b2 = dW
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	af = J
	goto c
G:
	b8 = 0
	if k == b8 {
		cq = a7
		x = b8
		goto K
	}
	aw = C + 12
	goto H
I:
	ag = 0
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	f = k
	N = aw
	b9 = ag
	ca = ag
	cb = ag
	a9 = ag
aZ:
	en = m.G1
	if en == 2 {
		goto a0
	}
	ba = ag
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	O = b9
	bc = ca
	ax = cb
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	be = bc
	bf = a9
a5:
	ey = m.G1
	cf = 0
	if base.B2i32(ey == cf)|base.B2i32(ba == cf) != 0 {
		goto a6
	}
	ch = be
a7:
	eB = m.G1
	if eB == 0 {
		goto a8
	}
	ci = O
a9:
	P = ci
	Q = ch
	bg = bf
l:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	bh = P
	ay = bg
bb:
	eG = m.G1
	if eG == 0 {
		goto bc
	}
bd:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ba == 1) != 0 {
		goto be
	}
	ck = ax
bf:
	bj = ck
m:
	eL = m.G1
	if eL == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eV = m.G1
	if eV == 1 {
		l = aw
		n = a8
		o = D
		p = E
		q = k
		t = B
		r = d
		s = 2
		goto a
	}
	cp = ah
	goto J
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+16))
	el = *(*int32)(unsafe.Add(a, uint32(L)+20))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = eh
	N = em
	b9 = ei
	ca = ej
	cb = ek
	a9 = el
	goto aZ
n:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = co
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cn
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	ah = 0
	goto d
a0:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ba = et
	goto a1
a2:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bb))%64)&1125899907104772 != 0 {
		cd = 514
		O = bb
		bc = base.B2i32(bb&cd != cd)
		ax = 0
		goto a3
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	ah = cc
	goto d
a4:
	if bc != 0 {
		goto bh
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if ew == 1 {
		ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
		P = O
		Q = ex
		bg = a9
		goto l
	}
bh:
	ce = 0
	bd = O & 1
	if bd != 0 {
		P = O
		Q = ce
		bg = bd
		goto l
	}
	be = ce
	bf = bd
	goto a5
a6:
	cg = 1
	m.StepsLeft = b - 1
	ez = Fn2274(m, f, cg)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cg {
		cl = O
		cm = be
		cn = bf
		co = 0
		goto n
	}
	ch = ez
	goto a7
a8:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ci = eC
	goto a9
ba:
	if P&2 == 0 {
		goto bi
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if eE == 1 {
		eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(N))) = eF
		ah = Q
		goto d
	}
bi:
	bh = base.B2i32(P&16 == 0)
	ay = P
	goto bb
bc:
	if bh == 0 {
		goto bj
	}
	if ay&1 != 0 {
		bj = ax
		goto m
	}
	goto bd
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay&1024 == 0 {
		bj = cj
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cj + eH
	ah = Q
	goto d
be:
	bi = 1
	m.StepsLeft = b - 1
	eJ = Fn2403(m, f, bi)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bi {
		cl = bh
		cm = Q
		cn = ay
		co = bi
		goto n
	}
	ck = eJ
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	ah = Q
	goto d
L:
	cr = 8
	cs = base.B2i32(d == 0)
	if d == 0 {
		aa = cr
		A = x
		aE = cs
		aF = E
		aG = k
		ac = B
		goto f
	}
	S = cr
	bk = cs
	y = c + 24
	goto M
N:
	ai = 0
	eY = m.G1
	if eY == 2 {
		goto bk
	}
	g = d
	U = y
	ct = ai
	cu = ai
	cv = ai
	bl = ai
bl:
	e9 = m.G1
	if e9 == 2 {
		goto bm
	}
	bm = ai
bn:
	fg = m.G1
	if fg == 0 {
		goto bo
	}
	V = ct
	bo = cu
	az = cv
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	bq = bo
	br = bl
br:
	fk = m.G1
	cz = 0
	if base.B2i32(fk == cz)|base.B2i32(bm == cz) != 0 {
		goto bs
	}
	cB = bq
bt:
	fn = m.G1
	if fn == 0 {
		goto bu
	}
	cC = V
bv:
	W = cC
	X = cB
	bs = br
o:
	fp = m.G1
	if fp == 0 {
		goto bw
	}
	bt = W
	aA = bs
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
bz:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bm == 1) != 0 {
		goto bA
	}
	cE = az
bB:
	bv = cE
p:
	fx = m.G1
	if fx == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fH = m.G1
	if fH == 1 {
		l = S
		n = x
		o = bk
		p = y
		q = k
		t = B
		r = d
		s = 3
		goto a
	}
	z = aj
	goto O
bk:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = e3
	U = e8
	ct = e4
	cu = e5
	cv = e6
	bl = e7
	goto bl
q:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cH
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	aj = 0
	goto e
bm:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bm = ff
	goto bn
bo:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bn))%64)&1125899907104772 != 0 {
		cx = 514
		V = bn
		bo = base.B2i32(bn&cx != cx)
		az = 0
		goto bp
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	aj = cw
	goto e
bq:
	if bo != 0 {
		goto bD
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fi == 1 {
		fj = *(*int32)(unsafe.Add(a, uint32(g)+8))
		W = V
		X = fj
		bs = bl
		goto o
	}
bD:
	cy = 0
	bp = V & 1
	if bp != 0 {
		W = V
		X = cy
		bs = bp
		goto o
	}
	bq = cy
	br = bp
	goto br
bs:
	cA = 1
	m.StepsLeft = b - 1
	fl = Fn2274(m, g, cA)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cA {
		cF = V
		cG = bq
		cH = br
		cI = 0
		goto q
	}
	cB = fl
	goto bt
bu:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	cC = fo
	goto bv
bw:
	if W&2 == 0 {
		goto bE
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fq == 1 {
		fr = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(U))) = fr
		aj = X
		goto e
	}
bE:
	bt = base.B2i32(W&16 == 0)
	aA = W
	goto bx
by:
	if bt == 0 {
		goto bF
	}
	if aA&1 != 0 {
		bv = az
		goto p
	}
	goto bz
bF:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA&1024 == 0 {
		bv = cD
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + ft
	aj = X
	goto e
bA:
	bu = 1
	m.StepsLeft = b - 1
	fv = Fn2403(m, g, bu)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bu {
		cF = bt
		cG = X
		cH = aA
		cI = bu
		goto q
	}
	cE = fv
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	aj = X
	goto e
P:
	gy = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	fJ = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = fJ
	aL = gy
	goto Q
R:
	cJ = fK
	goto S
T:
	m.StepsLeft = b - 1
	fM = Fn2261(m)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		l = S
		n = x
		o = ak
		p = y
		q = z
		t = aL
		r = d
		s = 4
		goto a
	}
	aB = fM
	goto U
V:
	fP = base.B2i32(aB == 0)
	if aB == 0 {
		aC = fP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	u = 7
	goto b
W:
	ao = aL
	goto X
Y:
	m.StepsLeft = b - 1
	fS = Fn2265(m, ao)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		l = S
		n = x
		o = aC
		p = y
		q = z
		t = ao
		r = d
		s = 5
		goto a
	}
	Z = fS
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	if Z == 0 {
		goto bG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = fV + 1
	if aD == 0 {
		aa = S
		A = x
		aE = Z
		aF = aD
		aG = z
		ac = ao
		goto f
	}
	if z != 0 {
		goto bH
	}
	bw = 25404223
bI:
	base.MemoryCopy(m, Z, bw, aD)
	cK = aD
	cL = bw
	goto ab
bG:
	u = 7
	goto b
bH:
	bw = z
	goto bI
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	ab = fZ
	al = fX
	am = c + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	f1 = Fn3808(m, ab, A, al, aa, 0, am)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		l = aa
		n = A
		o = ab
		p = al
		q = am
		t = ac
		r = d
		s = 6
		goto a
	}
	aH = f1
	goto af
ag:
	if aH != 0 {
		u = aH
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4 + 1
	an = base.B2i32(aQ != 2)
	goto ah
ai:
	cM = f5
	goto aj
ak:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 7) != 0 {
		goto bJ
	}
	aI = an
bK:
	f9 = m.G1
	if f9 == 0 {
		goto bL
	}
	cN = aI
	goto al
bJ:
	m.StepsLeft = b - 1
	f7 = Fn3930(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		l = an
		n = A
		o = ab
		p = al
		q = am
		t = ac
		r = d
		s = 7
		goto a
	}
	aI = f7
	goto bK
bL:
	if aI != 0 {
		u = aI
		goto b
	}
	by = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ga != 0 {
		u = by
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+68))
	if gd == 1 {
		u = by
		goto b
	}
	aJ = by
	goto h
am:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gf = base.B2i32(cO == 0)
	if cO == 0 {
		aJ = gf
		goto h
	}
	u = 0
	goto b
an:
	m.StepsLeft = b - 1
	gh = Fn3931(m, c)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		l = aJ
		n = A
		o = ab
		p = al
		q = am
		t = ac
		r = d
		s = 8
		goto a
	}
	cP = gh
	goto ao
ap:
	m.G0 = C + 16
	m.StepsLeft = b
	return u
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dS, dT, dU, dV, dW, f, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d, aA, b6, br, bs, C, t, y, b7, u, d7, d8, d9, ea, eb int32
	var ec, ed, e, ee, b8, b9, bt, aB, ef, ca, eg, eh, c, ei, cb, ej int32
	var cc, cd, ek, bu, ce, bv, aC, H, el, em, ab, ac, en, cf, eo, aD int32
	var ep, eq, er, es, et, I, eu, ev, ew, ex, ey, ez, J, aE, aF, cg int32
	var ch, ci, eA, eB, eC, eD, eE, eF, eG, bw, eH, eI, aG, cj, ck, eJ int32
	var eK, eL, aH, ad, bx, eM, cl, cm, eN, eO, z, eP, eQ, cn, K, by int32
	var aI, bz, eR, co, cp, cq, cr, eS, cs, ct, cu, cv, cw, eT, cx, eU int32
	var eV, cy, cz, cA, cB, cC, eW, eX, eY, eZ, e0, e1, L, e2, e3, e4 int32
	var cD, cE, e5, bA, e6, aJ, e7, cF, ae, e8, bB, e9, fa, fb, fc, fd int32
	var N, fe, ff, fg, fh, fi, fj, bC, aK, aL, aM, cG, cH, fk, fl, fm int32
	var fn, fo, fp, fq, bD, fr, fs, bE, cI, ft, fu, fv, aN, aO, bF, fw int32
	var cJ, cK, fx, fy, A, fz, fA, cL, aP, aQ, bG, fB, cM, cN, cO, fC int32
	var cP, cQ, cR, cS, fD, cT, fE, fF, cU, cV, cW, cX, fG, fH, fI, fJ int32
	var fK, fL, O, fM, fN, fO, cY, fP, af, fQ, cZ, c0, aR, aS, fR, fS int32
	var fT, bH, fU, D, aT, aU, aV, fV, fW, fX, fY, fZ, aW, bI, c1, bJ int32
	var f0, bK, bL, f1, bM, f2, f3, f4, f5, f6, bN, f7, f8, f9, bO, c2 int32
	var bP, ga, gb, gc, gd, ge, gf, gg, bQ, gh, gi, aX, gj, c3, gk, gl int32
	var ag, gm, c4, gn, gp, c5, bR, gq, gr, c6, gs, gt, c7, c8, c9, gu int32
	var gv, gw, gx, gy, gz, bS, gA, gB, gC, da, gD, P, gE, db, E, ah int32
	var ai, B, dc, aY, dd, F, gF, de, bT, Q, gG, df, gH, gI, dg, dh int32
	var di, dj, G, dk, dl, dm, dn, aj, v, do, R, dp, gJ, dq, bU, S int32
	var gK, dr, gL, gM, ds, dt, du, bV, bW, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, aZ, gV, gW, gX, gY, gZ, g0, g1, g2, dv, g3, g4, dw, g5, g6 int32
	var g7, g8, g9, ha, dx, hb, hc, hd, he, hf, dy, hg, bX, hh, ak, a0 int32
	var al, hi, hj, a1, hk, a2, hl, hm, hn, ho, hp, am, hq, hr, hs, ht int32
	var hu, w, T, an, dz, ao, hv, hw, hx, hy, hz, hA, hB, ap, hC, U int32
	var hD, hE, dA, dB, bY, V, W, hF, a3, bZ, b0, hG, dC, hH, hI, dD int32
	var hJ, dE, hK, dF, a4, hL, hM, dG, hN, aq, hO, hP, hQ, hR, a5, a6 int32
	var a7, hS, hT, hU, a8, a9, ba, bb, hV, hW, hX, hY, hZ, h0, ar, h1 int32
	var h2, h3, dH, h4, b1, h5, bc, as, bd, at, be, bf, h6, h7, bg, h8 int32
	var bh, h9, ia, ib, ic, id, au, ie, ig, ih, ii, ij, x, X, av, dI int32
	var aw, ik, il, im, in, io, ip, iq, ax, ir, Y, is, it, dJ, dK, b2 int32
	var Z, aa, iu, bi, b3, b4, iv, dL, iw, ix, dM, iy, dN, iz, dO, bj int32
	var iA, iB, dP, iC, ay, iD, iE, iF, iG, bk, bl, bm, iH, iI, iJ, bn int32
	var bo, bp, bq, iK, iL, iM, iN, iO, iP, az, iQ, iR, iS, dQ, iT, dR int32
	var iU, b5, iV, g, h, i, j, k, l, n, o, p, q, iW, iX, iY int32
	var iZ, i0, i1, r, i2, i3, i4 int32
	_ = gr
	s = 0
	dS = m.G1
	if dS == 2 {
		goto w
	}
	d = l0
	aA = l1
	b6 = s
	br = s
	bs = s
	C = s
	t = s
	y = s
	b7 = s
	u = s
x:
	d7 = m.G1
	if d7 == 2 {
		goto y
	}
	e = s
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	bt = b6
	aB = b7
B:
	ef = m.G1
	ca = 0
	if base.B2i32(ef == ca)|base.B2i32(e == ca) != 0 {
		goto C
	}
	c = bs
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	bv = aA
	aC = bt
	H = br
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	ab = bv
	ac = aC
H:
	en = m.G1
	if ac != 0 {
		goto I
	}
	cf = 1
J:
	if cf != 0 {
		goto K
	}
	aJ = ab
L:
	e7 = m.G1
	if e7 == 0 {
		goto M
	}
	ae = ac
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	af = aJ
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	aR = H
	aS = C
R:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bH = ae
T:
	fU = m.G1
	if fU == 0 {
		goto U
	}
V:
	D = af
	aT = bH
	aU = aR
	aV = aS
W:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	fZ = m.G1
	if fZ == 0 {
		b5 = D
		goto j
	}
	aW = D
	bI = aT
	c1 = aU
	bJ = aV
ab:
	f0 = m.G1
	if f0 == 0 {
		goto ac
	}
	bK = c1
	bL = y
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	P = aW
af:
	gE = m.G1
	if gE == 0 {
		goto ag
	}
	db = P
	E = bJ
	ah = u
ah:
	ai = d
	B = db
	dc = bI
	aY = bK
	dd = t
	F = bL
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	bT = dc
	Q = dd
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	G = ai
	dk = B
	dl = bT
	dm = aY
	dn = Q
	aj = F
am:
	v = dk
	do = dl
	R = dm
	dp = dn
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ao
	}
	bU = do
	S = dp
ap:
	gK = m.G1
	if gK == 0 {
		goto aq
	}
	bV = bU
	bW = S
ar:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	bX = v
at:
	hh = m.G1
	if hh == 0 {
		b5 = bX
		goto j
	}
	ak = bX
	a0 = bV
	al = bW
k:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	a1 = a0
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b1 = a1
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	bc = G
	as = ak
	bd = b1
	at = R
	be = al
	bf = aj
l:
	h6 = m.G1
	if h6 == 0 {
		goto az
	}
	bg = bd
aA:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	dR = bg
aC:
	iU = m.G1
	if iU == 0 {
		goto aD
	}
	b5 = as
j:
	iV = m.G1
	if iV == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 40
	dW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = dX
	aA = d6
	b6 = dY
	br = dZ
	bs = d0
	C = d1
	t = d3
	y = d2
	b7 = d4
	u = d5
	goto x
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = q
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = p
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 40
	m.StepsLeft = b
	return 0
y:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	e = ed
	goto z
A:
	b8 = m.G0
	b9 = b8 - 16
	m.G0 = b9
	bt = b8
	aB = b9
	goto B
C:
	m.StepsLeft = b - 1
	eg = Fn7636(m, aA, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = d
		h = aA
		i = bt
		j = br
		k = bs
		l = C
		n = t
		o = y
		p = u
		q = 0
		goto a
	}
	c = eg
	goto D
E:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&8192 != 0 {
		goto aF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = ej
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = ek
aI:
	ce = cc + bu
	bv = ce
	aC = base.B2i32(16 < ce)
	H = bu
	goto F
aF:
	cc = int32(uint32(cb)>>15) & 127
	goto aG
aH:
	bu = int32(uint32(cd)>>15) & 127
	goto aI
G:
	if aC != 0 {
		aW = bv
		bI = aC
		c1 = H
		bJ = C
		goto ab
	}
	em = *(*int32)(unsafe.Add(a, _consts[43]))
	ab = em
	ac = 0
	goto H
I:
	cf = en
	goto J
K:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto aJ
	}
	bA = ab
aK:
	e6 = m.G1
	if e6 == 0 {
		D = bA
		aT = ac
		aU = H
		aV = C
		goto W
	}
	aJ = bA
	goto L
aJ:
	aD = 0
	ep = m.G1
	if ep == 2 {
		goto aL
	}
	J = ab
	aE = 8199
	aF = 24
	cg = aD
	ch = aD
	ci = aD
aM:
	eA = m.G1
	if eA == 2 {
		goto aN
	}
	bw = aD
aO:
	eH = m.G1
	if eH == 0 {
		goto aP
	}
	aH = cg
	ad = ch
	bx = ci
aQ:
	eM = m.G1
	cl = 0
	if base.B2i32(eM == cl)|base.B2i32(bw == cl) != 0 {
		goto aR
	}
	z = aF
aS:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if z&3 != 0 {
		by = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K&31 != 26 {
		by = K
		goto f
	}
	if K&127002 == 53274 {
		by = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K & -131078
	cp = K
	cq = cn
	cr = ad
aU:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	cs = cp
	ct = cq
	cu = cr
	cv = base.B2i32(eS&64 == 0)
aV:
	if cv != 0 {
		goto aW
	}
	cw = 1
aX:
	if cw != 0 {
		goto aY
	}
aZ:
	eV = m.G1
	if eV == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = 1
	e5 = m.G1
	if e5 == cE {
		g = d
		h = ab
		i = ac
		j = H
		k = c
		l = C
		n = t
		o = y
		p = u
		q = cE
		goto a
	}
	bA = cD
	goto aK
aL:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = eu
	aE = ez
	aF = ev
	cg = ew
	ch = ex
	ci = ey
	goto aM
n:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cC
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bx
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	cD = 0
	goto m
aN:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bw = eG
	goto aO
aP:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	cj = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cj
	ck = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+ck)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+328)))
	aH = aG
	ad = eL
	bx = aG + ck
	goto aQ
aR:
	cm = 1
	m.StepsLeft = b - 1
	eN = Fn5613(m, ad, J, aE, cm, aF, bx)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cm {
		cy = J
		cz = aE
		cA = aF
		cB = ad
		cC = 0
		goto n
	}
	z = eN
	goto aS
aT:
	cs = J
	ct = aE
	cu = ad
	cv = J
	goto aV
f:
	aI = int32(uint32(cn-12) >> 2)
	bz = 127
	eR = base.B2i32(uint32(aI) < uint32(bz))
	if uint32(aI) < uint32(bz) {
		goto a1
	}
	co = bz
a2:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = co<<19 | 1610612736
	cp = by
	cq = aI
	cr = eR
	goto aU
a1:
	co = aI
	goto a2
aW:
	cw = eP
	goto aX
aY:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bw == 1) != 0 {
		goto a3
	}
a4:
	goto aZ
a3:
	m.StepsLeft = b - 1
	Fn5614(m, z)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eU = m.G1
	if eU == cx {
		cy = cs
		cz = ct
		cA = z
		cB = cu
		cC = cx
		goto n
	}
	goto a4
a0:
	m.G0 = aH + 16
	cD = z
	goto m
M:
	cF = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cF
	ae = cF
	goto N
O:
	bB = 0
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	bC = ae
	aK = aJ
	aL = 7
	aM = 24
	cG = bB
	cH = bB
a6:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	bD = bB
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	aN = bC
	aO = cG
	bF = cH
ba:
	fw = m.G1
	cJ = 0
	if base.B2i32(fw == cJ)|base.B2i32(bD == cJ) != 0 {
		goto bb
	}
	A = aN
bc:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if A&3 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if aP&31 != 26 {
		goto g
	}
	if aP&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP & -131078
	cN = aP
	cO = cL
be:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	cP = cN
	cQ = cO
	cR = base.B2i32(fC&64 == 0)
bf:
	if cR != 0 {
		goto bg
	}
	cS = 1
bh:
	if cS != 0 {
		goto bi
	}
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fP = m.G1
	if fP == 1 {
		g = d
		h = aJ
		i = ae
		j = H
		k = c
		l = C
		n = t
		o = y
		p = u
		q = 2
		goto a
	}
	af = cY
	goto P
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(N)))
	ff = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bC = fe
	aK = fj
	aL = ff
	aM = fg
	cG = fh
	cH = fi
	goto a6
p:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cX
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cY = 0
	goto o
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bD = fq
	goto a8
a9:
	fs = m.G0
	bE = fs - 16
	m.G0 = bE
	cI = 12
	ft = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+cI)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+328)))
	aN = fv
	aO = bE
	bF = bE + cI
	goto ba
bb:
	cK = 1
	m.StepsLeft = b - 1
	fx = Fn5613(m, aN, aK, aL, cK, aM, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cK {
		cU = aN
		cV = aL
		cW = aM
		cX = 0
		goto p
	}
	A = fx
	goto bc
bd:
	cP = aL
	cQ = aM
	cR = aK
	goto bf
g:
	aQ = int32(uint32(cL-12) >> 2)
	bG = 127
	fB = base.B2i32(uint32(aQ) < uint32(bG))
	if uint32(aQ) < uint32(bG) {
		goto bl
	}
	cM = bG
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cM<<19 | 1610612736
	cN = fB
	cO = aQ
	goto be
bl:
	cM = aQ
	goto bm
bg:
	cS = fz
	goto bh
bi:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bD == 1) != 0 {
		goto bn
	}
bo:
	goto bj
bn:
	m.StepsLeft = b - 1
	Fn5614(m, A)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fE = m.G1
	if fE == cT {
		cU = A
		cV = cP
		cW = cQ
		cX = cT
		goto p
	}
	goto bo
bk:
	m.G0 = aO + 16
	cY = A
	goto o
Q:
	cZ = af + 20
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = af + 12
	*(*int64)(unsafe.Add(a, uint32(c0))) = 0
	aR = cZ
	aS = c0
	goto R
S:
	m.StepsLeft = b - 1
	fS = Fn5713(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = d
		h = af
		i = ae
		j = aR
		k = c
		l = aS
		n = t
		o = y
		p = u
		q = 3
		goto a
	}
	bH = fS
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = bH
	goto V
X:
	m.StepsLeft = b - 1
	Fn4146(m, D, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = t
		o = y
		p = u
		q = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4146(m, D, c)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = t
		o = y
		p = u
		q = 5
		goto a
	}
	goto aa
ac:
	bK = 0
	bL = d + 12
	goto ad
ae:
	bM = 0
	f2 = m.G1
	if f2 == 2 {
		goto bp
	}
	bO = aW
	c2 = bM
	bP = bM
bq:
	ga = m.G1
	if ga == 2 {
		goto br
	}
	bQ = bM
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	aX = c2
bu:
	gj = m.G1
	c3 = 0
	if base.B2i32(gj == c3)|base.B2i32(bQ == c3) != 0 {
		goto bv
	}
	ag = aX
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	bR = bP
by:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bQ == 1) != 0 {
		goto bz
	}
bA:
	gt = m.G1
	if gt == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gD = m.G1
	if gD == 1 {
		g = d
		h = aW
		i = bI
		j = bK
		k = c
		l = bJ
		n = t
		o = bL
		p = u
		q = 6
		goto a
	}
	P = da
	goto af
bp:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = f7
	c2 = f9
	bP = f8
	goto bq
r:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = c9
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c8
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	da = 0
	goto q
br:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bQ = gg
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, _consts[45]))
	aX = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn5626(m, aX, 24, 27862460)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		c7 = aX
		c8 = bP
		c9 = 0
		goto r
	}
	ag = gk
	goto bw
bx:
	c4 = ag + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if gn&1 != 0 {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gp
bD:
	bR = c5
	goto by
bC:
	c5 = c4
	goto bD
bz:
	m.StepsLeft = b - 1
	gr = Fn9436(m, bR, 27862532, bO)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gs = m.G1
	if gs == c6 {
		c7 = ag
		c8 = bR
		c9 = c6
		goto r
	}
	goto bA
bB:
	da = ag
	goto q
ag:
	if P == 0 {
		goto s
	}
	if P&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
s:
	db = 0
	E = P
	ah = d + 20
	goto ah
aj:
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = de & 8192
	Q = de
	goto ak
al:
	if bT == 0 {
		goto bE
	}
	dg = base.B2i32(uint32(B) < uint32(int32(uint32(Q)>>15)&127))
	if uint32(B) < uint32(int32(uint32(Q)>>15)&127) {
		bc = ai
		as = B
		bd = F
		at = aY
		be = dg
		bf = F
		goto l
	}
	dh = F
	di = dg
bF:
	dj = 0
	G = c + 12
	dk = dj
	dl = dh
	dm = dj
	dn = di
	aj = c + 20
	goto am
bE:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = base.B2i32(df <= B)
	if df <= B {
		dh = gH
		di = Q
		goto bF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = ai
	as = B
	bd = gI
	at = aY
	be = Q
	bf = F
	goto l
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = dq & 8192
	S = dq
	goto ap
aq:
	if bU == 0 {
		goto bG
	}
	ds = base.B2i32(uint32(v) < uint32(int32(uint32(S)>>15)&127))
	if uint32(v) < uint32(int32(uint32(S)>>15)&127) {
		ak = v
		a0 = G
		al = ds
		goto k
	}
	dt = G
	du = ds
bH:
	bV = dt
	bW = du
	goto ar
bG:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = base.B2i32(dr <= v)
	if dr <= v {
		dt = gL
		du = S
		goto bH
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = v
	a0 = gM
	al = S
	goto k
as:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aZ = E
bJ:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bK
	}
	dv = 0
bL:
	if base.B2i32(gV == 0)|base.B2i32(dv == 0) != 0 {
		goto bM
	}
	dw = aZ
bN:
	g5 = m.G1
	if g5 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = m.G1
	if hg == 1 {
		g = G
		h = v
		i = bV
		j = R
		k = c
		l = E
		n = bW
		o = aj
		p = ah
		q = 7
		goto a
	}
	bX = dy
	goto at
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aZ = gU
	goto bJ
bP:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + dx
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + dx
	dy = 0
	goto t
bK:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	dv = g2
	goto bL
bM:
	m.StepsLeft = b - 1
	g3 = Fn9201(m, aZ)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bP
	}
	dw = g3
	goto bN
bO:
	dy = dw
	goto t
au:
	hj = *(*int32)(unsafe.Add(a, uint32(a0+R)))
	a1 = hj
	goto av
aw:
	a2 = 0
	hl = m.G1
	if hl == 2 {
		goto bQ
	}
	w = E
	T = a1
	an = a2
	dz = a2
	ao = a2
bR:
	hv = m.G1
	if hv == 2 {
		goto bS
	}
	ap = a2
bT:
	hC = m.G1
	if hC != 0 {
		goto bU
	}
	U = base.B2i32(w == 0)
bV:
	hD = m.G1
	if hD == 0 {
		goto bW
	}
	bY = an
	V = U
	W = ao
bX:
	hF = m.G1
	if hF == 0 {
		goto bY
	}
	b0 = bY
bZ:
	hG = m.G1
	dC = 0
	if base.B2i32(hG == dC)|base.B2i32(ap == dC) != 0 {
		goto b0
	}
b1:
	hI = m.G1
	if hI == 0 {
		goto b2
	}
	dD = b0
b3:
	hJ = m.G1
	if hJ == 0 {
		goto b4
	}
	a4 = dD
b5:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ap == 1) != 0 {
		goto b6
	}
	aq = a4
b7:
	hO = m.G1
	if hO == 0 {
		goto b8
	}
b9:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ap == 2) != 0 {
		goto ca
	}
b:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
	a5 = aq
	a6 = V
	a7 = W
h:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ap == 3) != 0 {
		goto cc
	}
cd:
	hU = m.G1
	if hU == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		g = G
		h = ak
		i = a1
		j = R
		k = c
		l = E
		n = al
		o = aj
		p = ah
		q = 8
		goto a
	}
	b1 = dH
	goto ax
bQ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 20
	hp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(am)))
	hr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = hq
	T = hu
	an = hr
	dz = hs
	ao = ht
	goto bR
c:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bb
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ba
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	dH = 0
	goto u
bS:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ap = hB
	goto bT
bU:
	U = dz
	goto bV
bW:
	if U != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	if w&3 != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if hE&31 != 12 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dB = dA & -2
	bY = dB
	V = dB
	W = dA
	goto bX
bY:
	a3 = bY
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 27862460 {
		dD = a3
		goto b3
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if bZ != 0 {
		a3 = bZ
		goto cf
	}
	b0 = bZ
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5090(m, V, 27862460)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		a8 = b0
		a9 = V
		ba = W
		bb = 0
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	dE = w + 20
	if W&1 != 0 {
		goto cg
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hK
ch:
	a4 = dF
	goto b5
cg:
	dF = dE
	goto ch
b6:
	m.StepsLeft = b - 1
	hM = Fn9446(m, a4, T)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hN = m.G1
	if hN == dG {
		a8 = a4
		a9 = V
		ba = W
		bb = dG
		goto c
	}
	aq = hM
	goto b7
b8:
	if aq != 0 {
		goto b
	}
	if T == 0 {
		goto b
	}
	if T&3 != 0 {
		goto b
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn5620(m, w, T)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		a8 = aq
		a9 = V
		ba = W
		bb = 2
		goto c
	}
	goto b
cb:
	dH = base.B2i32(aq == 0)
	goto u
cc:
	m.StepsLeft = b - 1
	Fn5091(m, w, 25185224)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		a8 = a5
		a9 = a6
		ba = a7
		bb = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	v = ak + 1
	do = b1
	R = R + 4
	dp = al
	goto an
az:
	h7 = *(*int32)(unsafe.Add(a, uint32(bd+at)))
	bg = h7
	goto aA
aB:
	bh = 0
	h9 = m.G1
	if h9 == 2 {
		goto ci
	}
	x = E
	X = bg
	av = bh
	dI = bh
	aw = bh
cj:
	ik = m.G1
	if ik == 2 {
		goto ck
	}
	ax = bh
cl:
	ir = m.G1
	if ir != 0 {
		goto cm
	}
	Y = base.B2i32(x == 0)
cn:
	is = m.G1
	if is == 0 {
		goto co
	}
	b2 = av
	Z = Y
	aa = aw
cp:
	iu = m.G1
	if iu == 0 {
		goto cq
	}
	b4 = b2
cr:
	iv = m.G1
	dL = 0
	if base.B2i32(iv == dL)|base.B2i32(ax == dL) != 0 {
		goto cs
	}
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	dM = b4
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	bj = dM
cx:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ax == 1) != 0 {
		goto cy
	}
	ay = bj
cz:
	iD = m.G1
	if iD == 0 {
		goto cA
	}
cB:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ax == 2) != 0 {
		goto cC
	}
d:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	bk = ay
	bl = Z
	bm = aa
i:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(ax == 3) != 0 {
		goto cE
	}
cF:
	iJ = m.G1
	if iJ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		g = bc
		h = as
		i = bg
		j = at
		k = c
		l = E
		n = be
		o = bf
		p = ah
		q = 9
		goto a
	}
	dR = dQ
	goto aC
ci:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(au)))
	ig = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = ie
	X = ij
	av = ig
	dI = ih
	aw = ii
	goto cj
e:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bq
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bp
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	dQ = 0
	goto v
ck:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ax = iq
	goto cl
cm:
	Y = dI
	goto cn
co:
	if Y != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	if x&3 != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if it&31 != 12 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dK = dJ & -2
	b2 = dK
	Z = dK
	aa = dJ
	goto cp
cq:
	bi = b2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 27862460 {
		dM = bi
		goto cv
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bi+52)))
	if b3 != 0 {
		bi = b3
		goto cH
	}
	b4 = b3
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5090(m, Z, 27862460)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		bn = b4
		bo = Z
		bp = aa
		bq = 0
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	dN = x + 20
	if aa&1 != 0 {
		goto cI
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = iz
cJ:
	bj = dO
	goto cx
cI:
	dO = dN
	goto cJ
cy:
	m.StepsLeft = b - 1
	iB = Fn9446(m, bj, X)
	a = m.M
	b = m.StepsLeft
	dP = 1
	iC = m.G1
	if iC == dP {
		bn = bj
		bo = Z
		bp = aa
		bq = dP
		goto e
	}
	ay = iB
	goto cz
cA:
	if ay != 0 {
		goto d
	}
	if X == 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5620(m, x, X)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bn = ay
		bo = Z
		bp = aa
		bq = 2
		goto e
	}
	goto d
cD:
	dQ = base.B2i32(ay == 0)
	goto v
cE:
	m.StepsLeft = b - 1
	Fn5091(m, x, 25185224)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bn = bk
		bo = bl
		bp = bm
		bq = 3
		goto e
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = bc
	B = as + 1
	dc = dR
	aY = at + 4
	dd = be
	F = bf
	goto ai
aE:
	m.G0 = aB + 16
	m.StepsLeft = b
	return b5
}
func Fn4584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cI, cJ, cK, cL, cM, t, cN, cO, cP, cQ, cR, cS, cT, cU, B int32
	var u, K, f, bg, bh, bi, bj, cV, cW, cX, cY, cZ, c0, c1, e, c2 int32
	var c3, bk, bl, bm, bn, ap, n, L, C, c4, bo, aq, c5, c6, c7, c8 int32
	var c9, ar, da, db, dc, R, as, bp, dd, de, df, dg, dh, di, dj, bq int32
	var dk, dl, D, dm, br, dn, do, at, dp, dq, dr, ds, dt, du, dv, au int32
	var dw, dx, dy, bs, dz, v, dA, dB, av, dC, dD, g, dE, bt, dF, S int32
	var w, dG, dH, dI, T, dJ, bu, A, U, dK, bv, bw, aw, dL, ax, dM int32
	var dN, dO, dP, dQ, ay, dR, dS, dT, x, bx, by, dU, dV, dW, dX, dY int32
	var dZ, d0, az, d1, bz, d2, bA, d3, V, E, d4, bB, d5, d6, r, d7 int32
	var d8, d9, bC, aA, ea, bD, eb, ec, bE, bF, bG, bH, ed, ee, ef, eg int32
	var eh, ei, aB, ej, ek, el, aC, em, d, en, eo, W, ep, X, eq, er int32
	var es, et, eu, N, ev, ew, ex, ey, ez, aD, aE, O, bI, bJ, eA, eB int32
	var eC, eD, eE, eF, eG, aF, eH, eI, aG, bK, eJ, aH, bL, Y, eK, eL int32
	var Z, eM, bM, bN, eN, eO, aI, eP, eQ, eR, eS, aJ, eT, eU, bO, eV int32
	var bP, eW, bQ, bR, bS, eX, eY, eZ, e0, e1, e2, P, e3, e4, e5, bT int32
	var e6, c, e7, e8, e9, aa, o, fa, aK, fb, fc, fd, fe, ff, aL, fg int32
	var fh, fi, ab, bU, bV, fj, fk, fl, fm, fn, fo, fp, aM, fq, fr, p int32
	var aN, fs, ft, ac, F, aO, fu, bW, fv, fw, aP, fx, ad, aQ, fy, fz int32
	var bX, fA, bY, fB, bZ, b0, b1, fC, fD, fE, fF, fG, fH, aR, fI, fJ int32
	var fK, b2, fL, ae, fM, fN, fO, fP, fQ, fR, aS, fS, fT, fU, af, aT int32
	var ag, fV, fW, fX, fY, fZ, f0, f1, aU, f2, b3, f3, f4, f5, b4, f6 int32
	var f7, b5, f8, f9, ga, gb, gc, gd, aV, ge, gf, gg, b6, gh, b7, gi int32
	var y, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, aW, gw, gx int32
	var gy, gz, gA, gB, gC, gD, b8, gE, gF, gG, gH, gI, gJ, gK, b9, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, G, gU, gV, gW, gX, gY, H, gZ int32
	var g0, g1, g2, g3, g4, s, ca, cb, ah, aX, ai, g5, g6, g7, g8, g9 int32
	var ha, hb, aY, hc, aZ, hd, cc, cd, aj, a0, he, a1, a2, a3, ce, hf int32
	var Q, ak, al, am, an, hg, cf, hh, hi, a4, hj, a5, a6, a7, a8, a9 int32
	var hk, hl, cg, hm, hn, ch, ci, cj, ck, cl, cm, ho, hp, hq, hr, hs int32
	var ht, I, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, ba, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, cn, hO, hP, hQ, hR, hS, hT, hU, co int32
	var hV, hW, hX, hY, hZ, h0, h1, bb, bc, bd, be, h2, h3, h4, cp, q int32
	var h5, h6, cq, h7, h8, cr, cs, ct, cu, h9, cv, ia, ib, ic, id, ie int32
	var cw, ig, ih, bf, ao, ii, ij, ik, il, im, in, io, cx, ip, iq, cy int32
	var ir, cz, is, it, iu, iv, iw, ix, iy, iz, cA, iA, iB, iC, iD, iE int32
	var h, i, j, k, l, iF, iG, iH, iI, iJ, iK, z, iL, iM, iN int32
	var cB, cC, cD, cE, cF, cG, cH int64
	_, _ = f5, hl
	J = 0
	cI = m.G1
	if cI == 2 {
		goto u
	}
	B = l0
	u = l1
	K = l2
	f = l3
	bg = J
	bh = J
	bi = J
	bj = J
v:
	cV = m.G1
	if cV == 2 {
		goto w
	}
	e = J
x:
	c2 = m.G1
	if c2 == 0 {
		goto y
	}
	ap = bg
	n = bh
	L = bi
	C = bj
z:
	c4 = m.G1
	bo = 0
	if base.B2i32(c4 == bo)|base.B2i32(e == bo) != 0 {
		goto A
	}
	v = ap
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
D:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	g = K
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	S = B
	w = L
H:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	T = S
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	A = T
	U = v
L:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	aw = U
N:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	d = aw
P:
	en = m.G1
	if en == 0 {
		goto Q
	}
	W = A
R:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	c = W
T:
	e7 = m.G1
	if e7 == 0 {
		goto U
	}
	aa = g
	o = w
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	ae = aa
X:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	b7 = ae
Z:
	gi = m.G1
	if gi != 0 {
		goto aa
	}
	y = base.B2i32(c == 0)
ab:
	gj = m.G1
	if gj == 0 {
		goto ac
	}
ad:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
b:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 10) != 0 {
		goto aj
	}
ak:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(e == 11) != 0 {
		goto al
	}
am:
	h1 = m.G1
	if h1 == 0 {
		goto an
	}
ao:
	bb = c
	bc = y
	bd = d
	be = o
e:
	h2 = m.G1
	if h2 == 0 {
		goto ap
	}
	cr = bb
	cs = bc
	ct = bd
	cu = be
aq:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 12) != 0 {
		goto ar
	}
as:
	iE = m.G1
	if iE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 32
	cM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = cN
	u = cU
	K = cO
	f = cP
	bg = cQ
	bh = cR
	bi = cS
	bj = cT
	goto v
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = l
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = C
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 32
	m.StepsLeft = b
	return 0
w:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	e = c1
	goto x
y:
	c3 = m.G0
	bk = c3 + -64
	m.G0 = bk
	bl = 4
	bm = u << (uint(bl) % 32)
	bn = bm + B
	ap = bm
	n = bk
	L = bn + bl
	C = bn
	goto z
A:
	aq = 0
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	R = K
	as = aq
	bp = aq
av:
	dd = m.G1
	if dd == 2 {
		goto aw
	}
	bq = aq
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
	D = bp
az:
	dm = m.G1
	br = 0
	if base.B2i32(dm == br)|base.B2i32(bq == br) != 0 {
		goto aA
	}
	at = as
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dz = m.G1
	if dz == 1 {
		h = B
		i = K
		j = ap
		k = L
		l = 0
		goto a
	}
	v = bs
	goto B
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	db = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	R = da
	as = dc
	bp = db
	goto av
aD:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(au))) = R
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bs = 0
	goto f
aw:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bq = dj
	goto ax
ay:
	m.StepsLeft = b - 1
	dl = Fn12691(m, R)
	a = m.M
	b = m.StepsLeft
	D = dl + 1
	goto az
aA:
	m.StepsLeft = b - 1
	dn = Fn5789(m, D)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aD
	}
	at = dn
	goto aB
aC:
	if D == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	base.MemoryCopy(m, at, R, D)
g:
	bs = at
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	goto D
E:
	av = 1
	m.StepsLeft = b - 1
	dC = Fn5628(m, av, 76)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == av {
		h = B
		i = K
		j = v
		k = L
		l = av
		goto a
	}
	g = dC
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	bt = C + 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = g
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	S = dF
	w = bt
	goto H
I:
	m.StepsLeft = b - 1
	dH = Fn9400(m, S, v, u)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = S
		i = g
		j = v
		k = w
		l = 2
		goto a
	}
	T = dH
	goto J
K:
	if T != 0 {
		cr = T
		cs = g
		ct = v
		cu = w
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, _consts[47]))
	A = bu
	U = base.B2i32(bu == 0)
	goto L
M:
	if U != 0 {
		bb = A
		bc = g
		bd = U
		be = w
		goto e
	}
	m.StepsLeft = b - 1
	bv = Fn4008(m, A, u)
	a = m.M
	b = m.StepsLeft
	bw = base.B2i32(bv != 2)
	if bv != 2 {
		bb = A
		bc = g
		bd = bw
		be = w
		goto e
	}
	aw = bw
	goto N
O:
	ax = 0
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	x = A
	bx = ax
	by = ax
aF:
	dU = m.G1
	if dU == 2 {
		goto aG
	}
	az = ax
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	V = bx
	E = by
aJ:
	d4 = m.G1
	bB = 0
	if base.B2i32(d4 == bB)|base.B2i32(az == bB) != 0 {
		goto aK
	}
	r = V
aL:
	d7 = m.G1
	if d7 == 0 {
		goto aM
	}
	aA = x
aN:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(az == 1) != 0 {
		goto aO
	}
aP:
	ec = m.G1
	if ec == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		h = A
		i = g
		j = aw
		k = w
		l = 3
		goto a
	}
	d = aC
	goto P
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(ay)))
	dS = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	x = dR
	bx = dT
	by = dS
	goto aF
h:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bH
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = E
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	aC = 0
	goto d
aG:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	az = d0
	goto aH
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if bz&8192 != 0 {
		goto aR
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bA = d2
aS:
	d3 = *(*int32)(unsafe.Add(a, _consts[43]))
	V = d3
	E = bA
	goto aJ
aR:
	bA = int32(uint32(bz)>>15) & 127
	goto aS
aK:
	m.StepsLeft = b - 1
	d5 = Fn3978(m, V, E)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bF = x
		bG = V
		bH = 0
		goto h
	}
	r = d5
	goto aL
aM:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if d8&32 != 0 {
		goto aT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bC = d9
aU:
	aA = bC
	goto aN
aT:
	bC = x + 12
	goto aU
aO:
	m.StepsLeft = b - 1
	Fn3982(m, r, 0, E, aA, r)
	a = m.M
	b = m.StepsLeft
	bD = 1
	eb = m.G1
	if eb == bD {
		bF = aA
		bG = r
		bH = bD
		goto h
	}
	goto aP
aQ:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(r+12))) = E
		aC = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bE&-4161537 | E<<15
	aC = r
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	eo = *(*int32)(unsafe.Add(a, _consts[48]))
	W = eo
	goto R
S:
	X = 0
	eq = m.G1
	if eq == 2 {
		goto aV
	}
	aD = W
	aE = g
	O = 27747152
	bI = X
	bJ = X
aW:
	eA = m.G1
	if eA == 2 {
		goto aX
	}
	aF = X
aY:
	eH = m.G1
	if eH == 0 {
		goto aZ
	}
	aH = bI
	bL = X
	Y = bJ
a0:
	eK = m.G1
	if eK == 0 {
		goto a1
	}
	Z = aD
a2:
	eM = m.G1
	bM = 0
	if base.B2i32(eM == bM)|base.B2i32(aF == bM) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
	aI = Z
a6:
	eP = m.G1
	if eP == 0 {
		goto a7
	}
	aJ = Y
a8:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aF == 1) != 0 {
		goto a9
	}
	bP = O
ba:
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e6 = m.G1
	if e6 == 1 {
		h = W
		i = g
		j = d
		k = w
		l = 4
		goto a
	}
	c = bT
	goto T
aV:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 20
	eu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(N)))
	ew = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aD = ev
	aE = ew
	O = ex
	bI = ez
	bJ = ey
	goto aW
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bS
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 20
	bT = 0
	goto i
aX:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	aF = eG
	goto aY
aZ:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bK = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bK
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+60))))
	aH = aG
	bL = base.B2i32(eJ&2 == 0)
	Y = bK
	goto a0
a1:
	if bL != 0 {
		aI = aD
		goto a6
	}
	eL = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = eL
	goto a2
a3:
	bN = 0
	m.StepsLeft = b - 1
	Fn5050(m, Z, 25300160, bN)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bQ = Z
		bR = Y
		bS = bN
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eQ = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+328)))
	aJ = eS
	goto a8
a9:
	m.StepsLeft = b - 1
	eU = Fn5624(m, aJ, aI, 0, aE, O, 24)
	a = m.M
	b = m.StepsLeft
	bO = 1
	eV = m.G1
	if eV == bO {
		bQ = aI
		bR = aJ
		bS = bO
		goto j
	}
	bP = eU
	goto ba
bb:
	m.G0 = aH + 16
	bT = bP
	goto i
U:
	e8 = *(*int32)(unsafe.Add(a, _consts[49]))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = e9
	o = e8
	goto V
W:
	aK = 0
	fb = m.G1
	if fb == 2 {
		goto bc
	}
	ab = aa
	bU = aK
	bV = aK
bd:
	fj = m.G1
	if fj == 2 {
		goto be
	}
	aM = aK
bf:
	fq = m.G1
	if fq == 0 {
		goto bg
	}
	ac = ab
	F = bU
	aO = bV
bh:
	fu = m.G1
	bW = 0
	if base.B2i32(fu == bW)|base.B2i32(aM == bW) != 0 {
		goto bi
	}
	aP = ac
bj:
	fx = m.G1
	if fx == 0 {
		goto bk
	}
	ad = aP
	aQ = aO
bl:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aM == 1) != 0 {
		goto bm
	}
	bY = ad
bn:
	fB = m.G1
	if fB == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fL = m.G1
	if fL == 1 {
		h = c
		i = aa
		j = d
		k = o
		l = 5
		goto a
	}
	ae = b2
	goto X
bc:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(aL)))
	fh = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ab = fg
	bU = fi
	bV = fh
	goto bd
l:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = b1
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = b0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	b2 = 0
	goto k
be:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aM = fp
	goto bf
bg:
	fr = m.G0
	p = fr - 32
	m.G0 = p
	m.StepsLeft = b - 1
	aN = Fn12691(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aN
	fs = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fs
	ft = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(ft)
	ac = p + 4
	F = p
	aO = aN
	goto bh
bi:
	m.StepsLeft = b - 1
	fv = Fn9491(m, ac)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		bZ = ac
		b0 = aO
		b1 = 0
		goto l
	}
	aP = fv
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aP
	ad = F + 4
	aQ = F + 30
	goto bl
bm:
	m.StepsLeft = b - 1
	fz = Fn9465(m, 28507952, ad, aQ)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fA = m.G1
	if fA == bX {
		bZ = ad
		b0 = aQ
		b1 = bX
		goto l
	}
	bY = fz
	goto bn
bo:
	m.G0 = F + 32
	b2 = bY
	goto k
Y:
	fN = m.G1
	if fN == 2 {
		goto bp
	}
	af = c
	aT = o
	ag = ae
bq:
	fV = m.G1
	if fV == 2 {
		goto br
	}
	aU = 0
bs:
	f2 = m.G1
	b3 = 0
	if base.B2i32(f2 == b3)|base.B2i32(aU == b3) != 0 {
		goto bt
	}
bu:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(aU == 1) != 0 {
		goto bv
	}
bw:
	f7 = m.G1
	if f7 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gh = m.G1
	if gh == 1 {
		h = c
		i = ae
		j = d
		k = o
		l = 6
		goto a
	}
	b7 = b6
	goto Z
bp:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	af = fS
	aT = fT
	ag = fU
	goto bq
n:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = b5
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = af
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ag
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	b6 = 0
	goto m
br:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	aU = f1
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10672(m, af)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		b5 = 0
		goto n
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	f5 = Fn10676(m, af, aT, ag)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	f6 = m.G1
	if f6 == b4 {
		b5 = b4
		goto n
	}
	goto bw
bx:
	b6 = ag
	goto m
aa:
	y = b7
	goto ab
ac:
	if y != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gk&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10574(m, c)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 7
		goto a
	}
	goto b
af:
	gp = m.G1
	if gp == 2 {
		goto by
	}
	aW = c
bz:
	gw = m.G1
	gx = m.G1
	if gx == 2 {
		goto bA
	}
	b8 = 0
bB:
	if base.B2i32(gw == 0)|base.B2i32(b8 == 0) != 0 {
		goto bC
	}
bD:
	gF = m.G1
	if gF == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gQ = m.G1
	if gQ == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 8
		goto a
	}
	goto ag
by:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	aW = gv
	goto bz
bE:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + b9
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = aW
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + b9
	goto o
bA:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	b8 = gD
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn8330(m, aW)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bE
	}
	goto bD
ah:
	m.StepsLeft = b - 1
	Fn3995(m, d, u, c)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 9
		goto a
	}
	goto ai
aj:
	G = 0
	gU = m.G1
	if gU == 2 {
		goto bF
	}
	s = d
	ca = G
	cb = G
	ah = G
	aX = G
	ai = G
bG:
	g5 = m.G1
	if g5 == 2 {
		goto bH
	}
	aY = G
bI:
	hc = m.G1
	if hc != 0 {
		goto bJ
	}
	aZ = base.B2i32(s == 0)
bK:
	hd = m.G1
	if hd == 0 {
		goto bL
	}
	aj = aZ
	a0 = cb
bM:
	he = m.G1
	if he == 0 {
		goto bN
	}
	Q = aj
	ak = a0
	al = ah
	am = aX
	an = ai
bO:
	hg = m.G1
	cf = 0
	if base.B2i32(hg == cf)|base.B2i32(aY == cf) != 0 {
		goto bP
	}
	a4 = ak
bQ:
	hj = m.G1
	if hj == 0 {
		goto bR
	}
bS:
	a5 = Q
	a6 = a4
	a7 = al
	a8 = am
	a9 = an
p:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aY == 1) != 0 {
		goto bT
	}
c:
	hn = m.G1
	if hn == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hx = m.G1
	if hx == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 10
		goto a
	}
	goto ak
bF:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 24
	gY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(H)))
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = gZ
	ca = g4
	cb = g3
	ah = g0
	aX = g1
	ai = g2
	goto bG
r:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = cm
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cl
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 24
	goto q
bH:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	aY = hb
	goto bI
bJ:
	aZ = ca
	goto bK
bL:
	if aZ != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = cc & 2048
	if cd != 0 {
		goto c
	}
	aj = cc & 16789504
	a0 = cd
	goto bM
bN:
	if aj != 0 {
		a5 = aj
		a6 = a0
		a7 = ah
		a8 = aX
		a9 = ai
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	a2 = s + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 <= a1 {
		a5 = a1
		a6 = a3
		a7 = ah
		a8 = a2
		a9 = ai
		goto p
	}
	ce = s + 20
	hf = *(*int32)(unsafe.Add(a, uint32(ce)))
	Q = a1
	ak = a3
	al = hf
	am = a2
	an = ce
	goto bO
bP:
	m.StepsLeft = b - 1
	hh = Fn5812(m, al, Q, 4, ak)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		ch = Q
		ci = ak
		cj = al
		ck = am
		cl = an
		cm = 0
		goto r
	}
	a4 = hh
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(am))) = Q
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	goto bS
bT:
	m.StepsLeft = b - 1
	hl = Fn7616(m, s)
	a = m.M
	b = m.StepsLeft
	cg = 1
	hm = m.G1
	if hm == cg {
		ch = a5
		ci = a6
		cj = a7
		ck = a8
		cl = a9
		cm = cg
		goto r
	}
	goto c
al:
	hz = m.G1
	if hz == 2 {
		goto bU
	}
	ba = d
bV:
	hG = m.G1
	hH = m.G1
	if hH == 2 {
		goto bW
	}
	cn = 0
bX:
	if base.B2i32(hG == 0)|base.B2i32(cn == 0) != 0 {
		goto bY
	}
bZ:
	hP = m.G1
	if hP == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h0 = m.G1
	if h0 == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 11
		goto a
	}
	goto am
bU:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ba = hF
	goto bV
b0:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = 0
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + co
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ba
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + co
	goto s
bW:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cn = hN
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn8330(m, ba)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		goto b0
	}
	goto bZ
an:
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	goto ao
ap:
	if f == 0 {
		goto t
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h3 != 0 {
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cF = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cG = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cH = *(*int64)(unsafe.Add(a, uint32(f)+56))
	cp = 8
	q = *(*int32)(unsafe.Add(a, uint32(C+cp)))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(q+56))) = cH
	*(*int64)(unsafe.Add(a, uint32(q+48))) = cG
	*(*int64)(unsafe.Add(a, uint32(q+40))) = cF
	*(*int64)(unsafe.Add(a, uint32(q+32))) = cE
	*(*int64)(unsafe.Add(a, uint32(q+24))) = cD
	*(*int64)(unsafe.Add(a, uint32(q+16))) = cC
	cq = q + cp
	*(*int64)(unsafe.Add(a, uint32(cq))) = cB
	*(*int64)(unsafe.Add(a, uint32(n))) = cB
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cD
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cE
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cG
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cH
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = h4
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(q - -64))) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h8
t:
	m.G0 = n - -64
	m.StepsLeft = b
	return u
ar:
	cv = 0
	ia = m.G1
	if ia == 2 {
		goto b1
	}
	bf = 25280091
	ao = cv
b2:
	ii = m.G1
	if ii == 2 {
		goto b3
	}
	cx = cv
b4:
	ip = m.G1
	if ip == 0 {
		goto b5
	}
b6:
	ir = m.G1
	cz = 0
	if base.B2i32(ir == cz)|base.B2i32(cx == cz) != 0 {
		goto b7
	}
b8:
	it = m.G1
	if it == 0 {
		goto b9
	}
ca:
	iD = m.G1
	if iD == 1 {
		h = cr
		i = cs
		j = ct
		k = cu
		l = 12
		goto a
	}
	goto as
b1:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(cw)))
	ih = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	bf = ig
	ao = ih
	goto b2
cb:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = bf
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ao
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 8
	goto ca
b3:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	cx = io
	goto b4
b5:
	iq = m.G0
	cy = iq - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = ao
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5078(m, bf, ao)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cb
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4585(m *base.Module, l0 int32, l1 int32) {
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
	cG = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	E = Fn4008(m, cG, n)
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
	aE = 25183973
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
	Fn5078(m, aE, I)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5081(m)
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
	dg = *(*int32)(unsafe.Add(a, _consts[48]))
	aG = bC
	aH = 0
	L = dg
	goto z
A:
	m.StepsLeft = b - 1
	Fn10750(m, L, c, t)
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
	du = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = du
	a6 = a4
	a7 = a5
	goto I
av:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[50]))))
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
	Fn10750(m, Z, h, w)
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
	dz = *(*int32)(unsafe.Add(a, _consts[48]))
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
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(dy)
	goto aE
N:
	m.StepsLeft = b - 1
	Fn10750(m, be, h, w)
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
func Fn5336(m *base.Module, l0 int32) int32 {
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
	Fn9531(m, c)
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
	F = 27749136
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
	Fn5090(m, ae, F)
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
	Fn5091(m, x, aF)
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
	bM = Fn11107(m)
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
	Fn5620(m, c, h)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn5050(m, ak, 25385380, aj)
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
	Fn5194(m, H)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[15]))
	aW = d8
	goto bb
bc:
	bV = 0
	m.StepsLeft = b - 1
	Fn5050(m, aW, 25167197, bV)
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
	eq = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(eq) <= uint32(R) {
		a4 = an
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn5050(m, am, 25385528, ap)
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
	b3 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b3
	eD = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.StepsLeft = b - 1
	b4 = Fn10819(m, eD)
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
	b7 = Fn11107(m)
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
	Fn5620(m, t, e)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[11]))
	at = e9
	au = cg ^ X - cg
	goto by
bz:
	bd = 1
	m.StepsLeft = b - 1
	fb = Fn4188(m, at, bd, bd)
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
	fr = *(*int32)(unsafe.Add(a, _consts[15]))
	av = fr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5050(m, av, 25262068, d)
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
	fw = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = fw
	ay = d + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5050(m, ax, 25385412, ay)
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
	fB = *(*int32)(unsafe.Add(a, _consts[52]))
	bl = fB
	goto aD
aE:
	fD = m.G1
	if fD == 2 {
		goto bH
	}
	az = bl
	bm = 25285571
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
	fS = Fn5176(m, az, bm)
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
	Fn5224(m, bo)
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
func Fn5786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12517(m)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto ay
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	bB = Fn12683(m, o, 61)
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
	aU = *(*int32)(unsafe.Add(a, _consts[53]))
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
	dC = Fn12693(m, o, aV, aT)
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
	Fn12556(m, s, 0)
	a = m.M
	b = m.StepsLeft
	p = s
	goto aJ
aK:
	bK = 1
	m.StepsLeft = b - 1
	hi = Fn12669(m, p, a1, bK, 2147483648)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if bZ != 0 {
		a2 = bZ
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[18]))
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
		ez = *(*int32)(unsafe.Add(a, _consts[55]))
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
	a5 = 25390929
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
	eU = Fn12409(m, a4, a5, T)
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
	cg = *(*int32)(unsafe.Add(a, _consts[54]))
	if cg != 0 {
		a8 = cg
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, _consts[18]))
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
	fe = *(*int32)(unsafe.Add(a, _consts[55]))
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
	bb = 25389863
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
	fz = Fn12409(m, ba, bb, W)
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
	cy = *(*int32)(unsafe.Add(a, _consts[54]))
	if cy != 0 {
		be = cy
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, _consts[18]))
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
	fV = *(*int32)(unsafe.Add(a, _consts[55]))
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
	bh = 25400906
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
	gg = Fn12409(m, bg, bh, Y)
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
		gx = *(*int32)(unsafe.Add(a, _consts[55]))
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
	bl = 25399259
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
	gS = Fn12409(m, bk, bl, aa)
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
func Fn5808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, c, d, ah int32
	var f, k, ai, bd, be, bf, bg, bh, bi, bj, l, bk, bl, aj, bm, ak int32
	var g, bn, al, K, u, am, an, L, ao, N, v, ap, aq, w, O, ar int32
	var bo, n, as, bp, at, au, P, x, av, aw, Q, ax, R, y, ay, az int32
	var z, aA, A, B, S, aB, aC, bq, T, br, aD, bs, U, C, aE, aF int32
	var V, aG, W, D, aH, aI, E, X, aJ, bt, o, p, q, r, aK, aL int32
	var aM, aN, h, bu, aO, aP, aQ, bv, aR, Y, Z, aa, aS, bw, bx, by int32
	var bz, bA, ab, aT, bB, ac, F, bC, aU, aV, ad, bD, aW, bE, bF, aX int32
	var aY, bG, ae, bH, bI, bJ, bK, bL, af, aZ, bM, ag, s, bN, G, bO int32
	var bP, a0, bQ, a1, bR, t, bS, bT, bU, bV, bW, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	_ = bm
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	d = l1
	ah = j
	f = j
	k = j
	ai = j
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	l = j
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	aK = d
	aL = ah
	aM = f
	aN = k
	h = ai
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	aR = aK
	Y = aL
	Z = aM
	aa = aN
o:
	aS = aR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto q
	}
	F = aS
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ad = F
t:
	bD = m.G1
	aW = 0
	if base.B2i32(bD == aW)|base.B2i32(l == aW) != 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	ae = ad
d:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	s = ae
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	G = c
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	a1 = G
C:
	bR = m.G1
	if bR == 0 {
		goto a
	}
	t = a1
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
a:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	d = bc
	ah = a8
	f = a9
	k = ba
	ai = bb
	goto i
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = b
	return
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = bj
	goto k
l:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	if uint32(d|l2) <= 8191 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	if n == 0 {
		A = f
		B = k
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = as
	if as < n {
		goto K
	}
	P = 0 - n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	av = x - P
	if uint32(x) < uint32(av) {
		goto M
	}
	aw = av
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == Q {
		goto O
	}
	ax = Q
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if x != Q {
		goto L
	}
	R = c + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = y - P
	if uint32(ay) <= uint32(y) {
		goto R
	}
	az = 0
S:
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	if y == z {
		goto T
	}
	aA = z
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if y != z {
		goto Q
	}
	A = z
	B = P
e:
	if uint32(d) <= uint32(l2) {
		goto V
	}
	S = d - l2
	aB = A
	aC = B
W:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + bq
	T = c + 4
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = S + br
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	o = aD
	p = T
	q = aB
	r = aC
c:
	aK = o
	aL = p
	aM = q
	aN = r
	h = aj
	goto m
V:
	bs = base.B2i32(d == l2)
	if d == l2 {
		o = d
		p = bs
		q = A
		r = B
		goto c
	}
	U = l2 - d
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = C - U
	if uint32(C) < uint32(aE) {
		goto Y
	}
	aF = aE
Z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == V {
		goto aa
	}
	aG = V
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if C != V {
		goto X
	}
	W = c + 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	aH = D - U
	if uint32(aH) <= uint32(D) {
		goto ad
	}
	aI = 0
ae:
	E = *(*int32)(unsafe.Add(a, uint32(W)))
	X = base.B2i32(E == D)
	if E == D {
		goto af
	}
	aJ = E
ag:
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	bt = base.B2i32(X == 0)
	if X == 0 {
		goto ac
	}
	o = bt
	p = X
	q = U
	r = E
	goto c
J:
	bm = 28502596
	ak = *(*int32)(unsafe.Add(a, _consts[56]))
	g = ak + (d - l2)
	*(*int32)(unsafe.Add(a, _consts[56])) = g
	bn = base.B2i32(4294950912 < uint32(g+-8192))
	if 4294950912 < uint32(g+-8192) {
		o = bn
		p = ak
		q = f
		r = k
		goto c
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = al
	if al < g {
		S = g
		aB = f
		aC = k
		goto W
	}
	K = 0 - g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	am = u - K
	if uint32(u) < uint32(am) {
		goto ai
	}
	an = am
aj:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == L {
		goto ak
	}
	ao = L
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if u != L {
		goto ah
	}
	N = c + 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = v - K
	if uint32(ap) <= uint32(v) {
		goto an
	}
	aq = 0
ao:
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	O = base.B2i32(w == v)
	if w == v {
		goto ap
	}
	ar = w
aq:
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	bo = base.B2i32(O == 0)
	if O == 0 {
		goto am
	}
	o = bo
	p = O
	q = K
	r = w
	goto c
ai:
	an = 0
	goto aj
ak:
	ao = an
	goto al
an:
	aq = ap
	goto ao
ap:
	ar = aq
	goto aq
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + bp
	at = c + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + n
	A = f
	B = au
	goto e
M:
	aw = 0
	goto N
O:
	ax = aw
	goto P
R:
	az = ay
	goto S
T:
	aA = az
	goto U
Y:
	aF = 0
	goto Z
aa:
	aG = aF
	goto ab
ad:
	aI = aH
	goto ae
af:
	aJ = aI
	goto ag
n:
	if l3 != 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = c + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bv = base.B2i32(uint32(aO) <= uint32(aQ))
	if uint32(aO) <= uint32(aQ) {
		goto a
	}
	aR = bv
	Y = aP
	Z = c + 16
	aa = c + 1340
	goto o
q:
	bx = *(*int32)(unsafe.Add(a, _consts[57]))
	if base.B2i32(bx != 0) == 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if by&8 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[58]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+608)))
	if bA != 0 {
		goto a
	}
	ab = 0
	aT = *(*int32)(unsafe.Add(a, _consts[57]))
	if aT == ab {
		ac = ab
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aT+168)))
	if bB != 0 {
		ac = ab
		goto f
	}
	ac = 1
f:
	F = base.B2i32(ac == 0)
	goto r
s:
	if F != 0 {
		ae = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		ae = aV
		goto d
	}
	ad = aV
	goto t
u:
	m.StepsLeft = b - 1
	Fn5662(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		H = c
		I = ad
		J = 0
		goto b
	}
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bG = base.B2i32(uint32(aY) < uint32(aX))
	if uint32(aY) < uint32(aX) {
		aS = bG
		goto p
	}
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, _consts[58]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+608)))
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&8 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[57]))
	if base.B2i32(bL != 0) == 0 {
		goto a
	}
	af = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[57]))
	if aZ == af {
		ag = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aZ+168)))
	if bM != 0 {
		ag = af
		goto g
	}
	ag = 1
g:
	s = ag
	goto y
z:
	if s != 0 {
		t = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	G = h + 8
	goto A
B:
	m.StepsLeft = b - 1
	bP = Fn10179(m, 2841, G)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		H = G
		I = s
		J = a0
		goto b
	}
	a1 = bP
	goto C
E:
	m.StepsLeft = b - 1
	Fn5662(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		H = t
		I = s
		J = 2
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5741(m, t, 512)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = t
		I = s
		J = 3
		goto b
	}
	goto a
H:
	m.G0 = h + 16
	goto I
}
func Fn5888(m *base.Module, l0 int32) {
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
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	Fn5902(m, c)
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
	Fn5902(m, c)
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
	N = 2829
	O = 2830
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
	b9 = Fn9417(m, x, N, O, P, aB)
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
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn5701(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5701(m, f+552)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5701(m, f+716)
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
	Fn5764(m, 65, f+260)
	a = m.M
	b = m.StepsLeft
	aI = f + 560
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cp == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5701(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5701(m, f+564)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5701(m, f+568)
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
	Fn4318(m, aG)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4318(m, aH)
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
	aM = *(*int32)(unsafe.Add(a, _consts[61]))
	if aM == 0 {
		goto b
	}
	S = aM
	goto aM
aN:
	aO = 0
	m.StepsLeft = b - 1
	Fn10007(m, S, 4943, aO)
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
	Fn5690(m, 28472984)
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
	Fn5690(m, 28472988)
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
	dc = *(*int32)(unsafe.Add(a, _consts[58]))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2831
	*(*int32)(unsafe.Add(a, uint32(d))) = 2832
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
	U = 2833
	V = 2834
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
	dv = Fn9417(m, D, U, V, W, aU)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[58]))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2831
	*(*int32)(unsafe.Add(a, uint32(d))) = 2832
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
	Y = 2833
	Z = 2834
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
	d2 = Fn9417(m, X, Y, Z, aa, aZ)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2831
	*(*int32)(unsafe.Add(a, uint32(d))) = 2832
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	goto Z
aa:
	H = 0
	eh = m.G1
	if eh == 2 {
		goto a9
	}
	ac = 2835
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
	a4 = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn9468(m, ad, 4663, ae)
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
	Fn5908(m, 3)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2831
	*(*int32)(unsafe.Add(a, uint32(d))) = 2832
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	goto af
ag:
	a7 = 0
	eQ = m.G1
	if eQ == 2 {
		goto bk
	}
	ah = 2836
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
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	if ba == 0 {
		goto c
	}
	aj = ba
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn9468(m, aj, ah, ai)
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
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	ft = *(*int32)(unsafe.Add(a, _consts[60]))
	am = ft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5050(m, am, 25231540, 0)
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
func Fn6440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bP, bQ, bR, bS, bT, z, bU, bV, bW, bX, c, a0, a1, n, bY int32
	var bZ, b0, b1, b2, b3, b4, d, b5, a2, A, B, b6, a3, j, C, b7 int32
	var b8, a4, ai, aj, D, E, b9, a5, ak, ca, a6, cb, cc, o, cd, F int32
	var ce, s, G, H, cf, al, cg, ch, l, ci, a7, a8, am, t, k, cj int32
	var ck, a9, an, ao, I, J, cl, ba, cm, cn, co, p, cp, K, bb, L int32
	var N, ap, cq, bc, cr, cs, q, ct, bd, be, bf, bg, bh, bi, aq, bj int32
	var bk, cu, bl, ar, as, at, cv, cw, O, cx, cy, cz, P, u, Q, R int32
	var cA, cB, cC, bm, au, av, aw, cD, cE, S, cF, cG, cH, ax, T, U int32
	var V, cI, ay, cJ, cK, cL, cM, cN, bn, cO, cP, bo, bp, cQ, cR, cS int32
	var cT, cU, cV, cW, bq, cX, cY, az, br, aA, aB, cZ, bs, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, bt, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var bu, bv, X, aC, dh, di, dj, Y, Z, dk, dl, dm, dn, do, dp, aD int32
	var dq, dr, ds, aa, aE, aF, dt, du, dv, dw, dx, dy, dz, aG, dA, bw int32
	var dB, dC, aH, dD, bx, dE, dF, by, bz, dG, dH, dI, dJ, dK, dL, aI int32
	var dM, dN, dO, dP, dQ, r, v, w, x, dR, dS, dT, bA, aJ, aK, aL int32
	var dU, dV, ab, dW, dX, dY, aM, ac, ad, ae, dZ, aN, d0, d1, d2, d3 int32
	var d4, bB, d5, d6, bC, bD, d7, d8, d9, ea, eb, ec, ed, bE, ee, ef int32
	var aO, bF, aP, aQ, eg, bG, eh, ei, ej, ek, el, em, en, eo, bH, ep int32
	var eq, er, es, et, eu, af, ev, ew, ex, aR, bI, bJ, bK, ey, ez, eA int32
	var aS, aT, eB, eC, eD, eE, eF, eG, aU, eH, eI, eJ, ag, aV, aW, eK int32
	var eL, eM, eN, eO, eP, eQ, aX, eR, bL, eS, eT, aY, eU, bM, eV, eW int32
	var bN, bO, eX, eY, eZ, e0, e1, e2, aZ, e3, e4, e5, e6, e7, e, f int32
	var g, h, i, e8, e9, fa, fb, fc, fd, ah, fe, ff, fg int32
	y = 0
	bP = m.G1
	if bP == 2 {
		goto i
	}
	c = l0
	a0 = y
	a1 = y
	n = y
j:
	bY = m.G1
	if bY == 2 {
		goto k
	}
	d = y
l:
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	A = a0
	B = a1
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	j = A
	C = B
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	D = C
	E = n
r:
	b9 = m.G1
	if D != 0 {
		goto s
	}
	a5 = 1
t:
	ak = 0
	ca = m.G1
	if base.B2i32(ca == ak)|base.B2i32(d == ak) != 0 {
		goto u
	}
	a6 = ak
v:
	if a6 != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	s = j
	G = D
	H = E
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = H
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	a8 = G
D:
	am = s
	t = a8
	k = l
c:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	I = am
	J = t
F:
	cl = m.G1
	if I != 0 {
		goto G
	}
	ba = 1
H:
	if ba != 0 {
		goto I
	}
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	L = c
	N = I
	ap = J
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	q = N
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	bf = L
	bg = q
	bh = ap
P:
	bi = bf
	aq = bg
	bj = bh
	bk = k
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
	bl = bi
	ar = aq
	as = bj
	at = bk
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	O = bl
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	cz = m.G1
	if cz == 0 {
		goto X
	}
	P = O
	u = ar
	Q = as
	R = at
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	bm = P
	au = u
	av = Q
	aw = R
ab:
	cD = m.G1
	if cD == 0 {
		goto ac
	}
	S = bm
ad:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	ax = S
	T = au
	U = av
	V = aw
ah:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	W = ax
al:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	dg = m.G1
	if dg == 0 {
		goto ao
	}
	bu = W
	bv = T
	X = U
	aC = V
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Y = bu
	Z = bv
ar:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	dQ = m.G1
	if dQ == 0 {
		goto au
	}
	r = Y
	v = Z
	w = X
	x = aC
b:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
aw:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = r
	aJ = v
	aK = w
	aL = x
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ab = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	aM = ab
	ac = aJ
	ad = aK
	ae = aL
aE:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 12) != 0 {
		goto aF
	}
aG:
	et = m.G1
	if et == 0 {
		goto aH
	}
	af = aM
aI:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 13) != 0 {
		goto aJ
	}
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	aR = af
	bI = ac
	bJ = ad
	bK = ae
aM:
	ey = m.G1
	if ey == 0 {
		goto aN
	}
	aS = aR
	aT = bI
aO:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 14) != 0 {
		goto aP
	}
aQ:
	e7 = m.G1
	if e7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bU
	a0 = bX
	a1 = bV
	n = bW
	goto j
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = i
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = h
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	m.StepsLeft = b
	return 0
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	d = b4
	goto l
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = a2
	B = base.B2i32(a2 == 0)
	goto n
o:
	if B != 0 {
		bl = c
		ar = A
		as = B
		at = n
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A - -64)))
	j = a3
	C = base.B2i32(a3 == 0)
	goto p
q:
	if C != 0 {
		am = j
		t = C
		k = n
		goto c
	}
	b8 = base.B2i32(c == j)
	if c == j {
		am = j
		t = b8
		k = n
		goto c
	}
	a4 = j & 3
	if a4 != 0 {
		P = c
		u = j
		Q = a4
		R = n
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = ai & 2048
	if aj != 0 {
		P = c
		u = j
		Q = ai
		R = aj
		goto d
	}
	D = base.B2i32(ai&16415 != 16389)
	E = aj
	goto r
s:
	a5 = b9
	goto t
u:
	a6 = a5
	goto v
w:
	m.StepsLeft = b - 1
	Fn9531(m, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		e = c
		f = j
		g = D
		h = E
		i = 0
		goto a
	}
	goto x
y:
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cd = base.B2i32(o == 0)
	if o == 0 {
		bm = c
		au = cd
		av = o
		aw = E
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ce = base.B2i32(F < 0)
	if F < 0 {
		ax = c
		T = ce
		U = o
		V = F
		goto ah
	}
	s = 0
	G = o
	H = F
	goto z
A:
	al = 1
	m.StepsLeft = b - 1
	cg = Fn12430(m, H, al, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == al {
		e = c
		f = s
		g = G
		h = H
		i = al
		goto a
	}
	l = cg
	goto B
C:
	if l == -1 {
		bu = c
		bv = s
		X = G
		aC = l
		goto ap
	}
	a7 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		bi = c
		aq = s
		bj = a7
		bk = l
		goto Q
	}
	a8 = a7
	goto D
E:
	ck = base.B2i32(c == 0)
	if c == 0 {
		r = c
		v = ck
		w = t
		x = k
		goto b
	}
	a9 = c & 3
	if a9 != 0 {
		r = c
		v = a9
		w = t
		x = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = an & 2048
	if ao != 0 {
		r = c
		v = an
		w = ao
		x = k
		goto b
	}
	I = base.B2i32(an&16415 != 16389)
	J = ao
	goto F
G:
	ba = cl
	goto H
I:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 2) != 0 {
		goto aS
	}
aT:
	goto J
aS:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		e = c
		f = I
		g = J
		h = k
		i = 2
		goto a
	}
	goto aT
K:
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = base.B2i32(p == 0)
	if p == 0 {
		bA = p
		aJ = cp
		aK = J
		aL = k
		goto ay
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bb = base.B2i32(K < 0)
	if K < 0 {
		aM = p
		ac = K
		ad = bb
		ae = k
		goto aE
	}
	L = p
	N = K
	ap = bb
	goto L
M:
	bc = 1
	m.StepsLeft = b - 1
	cr = Fn12430(m, N, bc, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bc {
		e = L
		f = N
		g = ap
		h = k
		i = 3
		goto a
	}
	q = cr
	goto N
O:
	bd = base.B2i32(q == -1)
	if q == -1 {
		aR = L
		bI = q
		bJ = bd
		bK = k
		goto aM
	}
	be = 0 - q&1
	bf = be
	bg = be & 6
	bh = bd
	goto P
R:
	m.StepsLeft = b
	return aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[15]))
	O = cw
	goto U
V:
	m.StepsLeft = b - 1
	Fn5050(m, O, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		e = O
		f = ar
		g = as
		h = at
		i = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn5194(m, u)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = P
		f = u
		g = Q
		h = R
		i = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	S = cE
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5050(m, S, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = S
		f = au
		g = av
		h = aw
		i = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto aU
	}
	bo = ay
	bp = ay
aV:
	cQ = m.G1
	if cQ == 2 {
		goto aW
	}
	bq = ay
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	aA = bo
	aB = bp
aZ:
	cZ = m.G1
	bs = 0
	if base.B2i32(cZ == bs)|base.B2i32(bq == bs) != 0 {
		goto a0
	}
a1:
	c1 = m.G1
	if c1 == 0 {
		goto a2
	}
e:
	db = m.G1
	if db == 1 {
		e = ax
		f = T
		g = U
		h = V
		i = 7
		goto a
	}
	goto aj
aU:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	cP = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = cP
	bp = cO
	goto aV
a3:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aB
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aA
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto e
aW:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bq = cW
	goto aX
aY:
	cY = m.G0
	az = cY - 16
	m.G0 = az
	m.StepsLeft = b - 1
	br = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	aA = br
	aB = az
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn10159(m, aA)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aB + 16
	goto e
ak:
	dd = *(*int32)(unsafe.Add(a, _consts[15]))
	W = dd
	goto al
am:
	m.StepsLeft = b - 1
	Fn5050(m, W, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		e = W
		f = T
		g = U
		h = V
		i = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	di = *(*int32)(unsafe.Add(a, _consts[52]))
	dj = *(*int32)(unsafe.Add(a, uint32(X+24)))
	Y = di
	Z = dj
	goto ar
as:
	dl = m.G1
	if dl == 2 {
		goto a4
	}
	aa = 25223741
	aE = Y
	aF = Z
a5:
	dt = m.G1
	if dt == 2 {
		goto a6
	}
	aG = 0
a7:
	dA = m.G1
	bw = 0
	if base.B2i32(dA == bw)|base.B2i32(aG == bw) != 0 {
		goto a8
	}
	aH = aa
a9:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aG == 1) != 0 {
		goto ba
	}
bb:
	dF = m.G1
	if dF == 0 {
		goto bc
	}
bd:
	dP = m.G1
	if dP == 1 {
		e = Y
		f = Z
		g = X
		h = aC
		i = 9
		goto a
	}
	goto at
a4:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aD)))
	dr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aa = dq
	aE = dr
	aF = ds
	goto a5
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bz
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = by
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto bd
a6:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aG = dz
	goto a7
a8:
	m.StepsLeft = b - 1
	dB = Fn5186(m, aa, aE, aF)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		by = aa
		bz = 0
		goto f
	}
	aH = dB
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5224(m, aH)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dE = m.G1
	if dE == bx {
		by = aH
		bz = bx
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn5194(m, r)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = r
		f = v
		g = w
		h = x
		i = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5050(m, ab, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		e = ab
		f = aJ
		g = aK
		h = aL
		i = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aN = 0
	d0 = m.G1
	if d0 == 2 {
		goto be
	}
	bC = aN
	bD = aN
bf:
	d7 = m.G1
	if d7 == 2 {
		goto bg
	}
	bE = aN
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	aP = bC
	aQ = bD
bj:
	eg = m.G1
	bG = 0
	if base.B2i32(eg == bG)|base.B2i32(bE == bG) != 0 {
		goto bk
	}
bl:
	ei = m.G1
	if ei == 0 {
		goto bm
	}
g:
	es = m.G1
	if es == 1 {
		e = aM
		f = ac
		g = ad
		h = ae
		i = 12
		goto a
	}
	goto aG
be:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = d6
	bD = d5
	goto bf
bn:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto g
bg:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bE = ed
	goto bh
bi:
	ef = m.G0
	aO = ef - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	bF = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bF
	aQ = aO
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn10159(m, aP)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bn
	}
	goto bl
bm:
	m.G0 = aQ + 16
	goto g
aH:
	eu = *(*int32)(unsafe.Add(a, _consts[15]))
	af = eu
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5050(m, af, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = af
		f = ac
		g = ad
		h = ae
		i = 13
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ez = *(*int32)(unsafe.Add(a, _consts[52]))
	eA = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	aS = eA
	aT = ez
	goto aO
aP:
	eC = m.G1
	if eC == 2 {
		goto bo
	}
	ag = 25223741
	aV = aT
	aW = aS
bp:
	eK = m.G1
	if eK == 2 {
		goto bq
	}
	aX = 0
br:
	eR = m.G1
	bL = 0
	if base.B2i32(eR == bL)|base.B2i32(aX == bL) != 0 {
		goto bs
	}
	aY = ag
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aX == 1) != 0 {
		goto bu
	}
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 1 {
		e = aS
		f = aT
		g = bJ
		h = bK
		i = 14
		goto a
	}
	goto aQ
bo:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ag = eH
	aV = eI
	aW = eJ
	goto bp
h:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bO
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bx
bq:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aX = eQ
	goto br
bs:
	m.StepsLeft = b - 1
	eS = Fn5186(m, ag, aV, aW)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bN = ag
		bO = 0
		goto h
	}
	aY = eS
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5224(m, aY)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eV = m.G1
	if eV == bM {
		bN = aY
		bO = bM
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cO = Fn6691(m, K, C, u, w, x)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = c9
	goto aJ
aK:
	bJ = 0
	m.StepsLeft = b - 1
	Fn5050(m, aA, 25218630, bJ)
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
	dG = Fn7447(m, ac, bN)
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
	d0 = Fn6611(m, d, ad, L)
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
	d5 = Fn6611(m, d, G, H)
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
	et = Fn5769(m, aE)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, _consts[16]))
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
	b5 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b5
	al = b5
	goto a6
a7:
	m.StepsLeft = b - 1
	ex = Fn5615(m, al, ak, 5, T)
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
	b9 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = b9
	am = b9
	goto bc
bd:
	m.StepsLeft = b - 1
	eC = Fn5615(m, am, ak, 8197, 24)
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
	eG = Fn5817(m, an, I, an, an)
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
	eW = Fn6616(m, ao, i, P, F, t, cd)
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
	fg = Fn10814(m, ar, aW, aX)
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
	Fn5224(m, aZ)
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
	fx = *(*int32)(unsafe.Add(a, _consts[27]))
	as = fx
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5050(m, as, 25376264, 0)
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
	fC = *(*int32)(unsafe.Add(a, _consts[27]))
	at = fC
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5050(m, at, 25374772, c)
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
	fH = *(*int32)(unsafe.Add(a, _consts[27]))
	au = fH
	av = c + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5050(m, au, 25374745, av)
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
	fM = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = fM
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5050(m, aw, 25376921, 0)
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
	fR = *(*int32)(unsafe.Add(a, _consts[27]))
	bA = fR
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5050(m, bA, 25376004, 0)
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
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5091(m, w, 25218823)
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
	if O == 27750832 {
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
	Fn5090(m, aE, 27750832)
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
	dm = Fn6611(m, c, S, y)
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
	dr = Fn6611(m, c, U, V)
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
	e5 = Fn7450(m, h)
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
	Fn5091(m, A, 25218823)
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
	if ad == 27750832 {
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
	Fn5090(m, aS, 27750832)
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
	eh = Fn6611(m, c, ah, C)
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
	em = Fn6611(m, c, aj, ak)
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
	es = *(*int32)(unsafe.Add(a, _consts[65]))
	am = es
	goto S
T:
	m.StepsLeft = b - 1
	Fn5050(m, am, 25376530, 0)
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
	ex = *(*int32)(unsafe.Add(a, _consts[64]))
	an = ex
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5050(m, an, 25376826, 0)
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
	eC = *(*int32)(unsafe.Add(a, _consts[27]))
	ap = eC
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5050(m, ap, 25358398, d)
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
	eH = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5050(m, aq, 25376530, 0)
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
	eM = *(*int32)(unsafe.Add(a, _consts[64]))
	ar = eM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5050(m, ar, 25376826, 0)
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
	eR = *(*int32)(unsafe.Add(a, _consts[27]))
	bd = eR
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5050(m, bd, 25358398, be)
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
func Fn6733(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5091(m, w, 25218823)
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
	if O == 27750832 {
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
	Fn5090(m, aE, 27750832)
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
	dm = Fn6611(m, c, S, y)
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
	dr = Fn6611(m, c, U, V)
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
	e5 = Fn7449(m, h)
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
	Fn5091(m, A, 25218823)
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
	if ad == 27750832 {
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
	Fn5090(m, aS, 27750832)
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
	eh = Fn6611(m, c, ah, C)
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
	em = Fn6611(m, c, aj, ak)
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
	es = *(*int32)(unsafe.Add(a, _consts[65]))
	am = es
	goto S
T:
	m.StepsLeft = b - 1
	Fn5050(m, am, 25376530, 0)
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
	ex = *(*int32)(unsafe.Add(a, _consts[64]))
	an = ex
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5050(m, an, 25376826, 0)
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
	eC = *(*int32)(unsafe.Add(a, _consts[27]))
	ap = eC
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5050(m, ap, 25358398, d)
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
	eH = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5050(m, aq, 25376530, 0)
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
	eM = *(*int32)(unsafe.Add(a, _consts[64]))
	ar = eM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5050(m, ar, 25376826, 0)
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
	eR = *(*int32)(unsafe.Add(a, _consts[27]))
	bd = eR
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5050(m, bd, 25358398, be)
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
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cG, cH, cI, cJ, cK, u, cL, cM, cN, cO, cP, cQ, c, e, p int32
	var aE, bA, S, cR, cS, cT, cU, cV, cW, cX, g, cY, cZ, bB, d, c0 int32
	var bC, T, c1, c2, c3, c4, c5, U, c6, c7, c8, c9, aF, bD, bE, bF int32
	var da, db, dc, dd, de, df, dg, aG, dh, di, aH, aI, dj, bG, aJ, bH int32
	var bI, bJ, dk, bK, A, aK, B, V, aL, W, dl, dm, bL, dn, do, dp int32
	var bM, bN, aM, X, aN, dq, Y, aO, aP, dr, bO, ds, dt, bP, du, bQ int32
	var aQ, dv, aR, bR, dw, bS, Z, dx, bT, bU, bV, bW, dy, dz, dA, dB int32
	var dC, dD, aa, dE, dF, dG, C, dH, ab, dI, ac, D, dJ, dK, bX, dL int32
	var ad, dM, dN, ae, af, dO, dP, dQ, bY, dR, ag, E, bZ, F, q, dS int32
	var b0, dT, dU, dV, dW, dX, aS, dY, dZ, f, b1, d0, d1, d2, d3, d4 int32
	var d5, d6, x, d7, aT, d8, d9, b2, b3, aU, ea, b4, eb, ec, b5, ed int32
	var ee, y, ef, eg, b6, eh, ei, ej, ek, el, em, en, eo, ep, b7, eq int32
	var er, b8, es, G, H, et, eu, ev, ew, ex, ey, aV, ez, eA, eB, eC int32
	var eD, ah, eE, eF, eG, eH, eI, ai, eJ, eK, eL, eM, aW, b9, ca, cb int32
	var eN, eO, eP, eQ, eR, eS, eT, aX, eU, eV, aY, aZ, eW, cc, a0, cd int32
	var ce, cf, eX, cg, I, a1, J, aj, a2, ak, eY, eZ, ch, e0, e1, e2 int32
	var ci, cj, a3, al, a4, e3, am, a5, a6, e4, ck, e5, e6, cl, e7, cm int32
	var a7, e8, a8, cn, e9, co, an, fa, cp, cq, cr, cs, fb, fc, fd, fe int32
	var ff, fg, ao, fh, fi, fj, K, fk, ap, fl, aq, L, fm, fn, fo, ar int32
	var fp, fq, as, at, fr, fs, ft, ct, fu, a9, N, au, fv, fw, cu, ba int32
	var bb, bc, fx, fy, av, fz, fA, fB, cv, bd, be, bf, fC, fD, aw, fE int32
	var fF, fG, bg, ax, O, P, fH, fI, ay, fJ, fK, fL, cw, bh, bi, bj int32
	var fM, fN, az, fO, fP, fQ, cx, bk, bl, bm, fR, fS, aA, fT, fU, fV int32
	var aB, aC, bn, bo, fW, fX, bp, bq, fY, fZ, f0, h, i, j, k, l int32
	var n, f1, f2, f3, f4, f5, f6, v, f7, f8, f9 int32
	var ga, r, gb, w, gc, gd, br, bs, ge, bt, bu, cy, gf, Q, z, s float64
	var bv, bw, aD, bx, by, bz, o float64
	var t, cz, cA, cB, cC, cD, cE, cF int64
	R = 0
	cG = m.G1
	if cG == 2 {
		goto l
	}
	c = l0
	e = l1
	p = l2
	aE = R
	bA = R
	S = R
	r = float64(0)
m:
	cR = m.G1
	if cR == 2 {
		goto n
	}
	g = R
o:
	cY = m.G1
	if cY == 0 {
		goto p
	}
	d = bA
q:
	c0 = m.G1
	bC = 0
	if base.B2i32(c0 == bC)|base.B2i32(g == bC) != 0 {
		goto r
	}
	ab = aE
s:
	dI = m.G1
	if dI == 0 {
		goto t
	}
	ac = ab
	D = S
u:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ad = ac
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	ae = ad
	af = D
y:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	bY = ae
A:
	dR = m.G1
	if dR == 0 {
		goto B
	}
	F = bY
	q = af
C:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	s = r
E:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ap = p
G:
	fl = m.G1
	if fl == 0 {
		goto H
	}
	aq = ap
	L = F
I:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ar = aq
K:
	fp = m.G1
	if fp == 0 {
		goto L
	}
	as = ar
	at = L
M:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	ct = c
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
	cu = ct
	ba = as
	bb = at
	bc = q
	bv = s
Q:
	fx = m.G1
	if fx == 0 {
		goto R
	}
	av = cu
S:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	fB = m.G1
	if fB == 0 {
		goto V
	}
	cv = av
	bd = ba
	be = bb
	bf = bc
	bw = bv
W:
	fC = m.G1
	if fC == 0 {
		goto X
	}
	aw = cv
Y:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	fG = m.G1
	if fG == 0 {
		goto ab
	}
	bg = aw
	ax = bd
	O = be
	P = bf
	aD = bw
h:
	fH = m.G1
	if fH == 0 {
		goto ac
	}
	ay = bg
ad:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	fL = m.G1
	if fL == 0 {
		goto ag
	}
	cw = ay
	bh = ax
	bi = O
	bj = P
	bx = aD
ah:
	fM = m.G1
	if fM == 0 {
		goto ai
	}
	az = cw
aj:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	fQ = m.G1
	if fQ == 0 {
		goto am
	}
	cx = az
	bk = bh
	bl = bi
	bm = bj
	by = bx
an:
	fR = m.G1
	if fR == 0 {
		goto ao
	}
	aA = cx
ap:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	fV = m.G1
	if fV == 0 {
		goto as
	}
	aB = aA
	aC = bk
	bn = bl
	bo = bm
	bz = by
i:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	bp = aB
	bq = e
au:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	f0 = m.G1
	if f0 == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
l:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ga = *(*float64)(unsafe.Add(a, uint32(u)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cL
	e = cQ
	p = cM
	aE = cN
	bA = cO
	S = cP
	r = ga
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = n
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = o
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
	m.StepsLeft = b
	return
n:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	g = cX
	goto o
p:
	cZ = m.G0
	bB = cZ - 48
	m.G0 = bB
	d = bB
	goto q
r:
	T = 0
	c1 = m.G1
	if c1 == 2 {
		goto ay
	}
	aF = c
	bD = T
	bE = T
	bF = T
az:
	da = m.G1
	if da == 2 {
		goto aA
	}
	aG = T
aB:
	dh = m.G1
	if dh == 0 {
		goto aC
	}
	aH = bD
	aI = bF
aD:
	dj = m.G1
	if aI != 0 {
		goto aE
	}
	bG = 1
aF:
	if bG == 0 {
		Z = aH
		goto f
	}
	aJ = aF
	bH = aH
	bI = bE
	bJ = aI
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	B = aJ
	V = bH
	aL = bI
	W = bJ
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
aK:
	dm = m.G1
	bL = 0
	if base.B2i32(dm == bL)|base.B2i32(aG == bL) != 0 {
		goto aL
	}
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
aO:
	dp = m.G1
	if dp == 0 {
		goto aP
	}
	aM = V
	X = aL
	aN = W
aQ:
	dq = m.G1
	if dq == 0 {
		goto aR
	}
	aP = aM
aS:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aG == 1) != 0 {
		goto aT
	}
aU:
	dt = m.G1
	if dt == 0 {
		goto aV
	}
	bP = aP
aW:
	du = m.G1
	if du == 0 {
		goto aX
	}
	bS = bP
aY:
	Z = bS
f:
	dx = m.G1
	if dx == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dH = m.G1
	if dH == 1 {
		h = c
		i = e
		j = p
		k = aE
		l = S
		o = r
		n = 0
		goto a
	}
	ab = C
	goto s
ay:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aF = c6
	bD = c7
	bE = c9
	bF = c8
	goto az
j:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bW
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bU
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	C = 0
	goto c
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aG = dg
	goto aB
aC:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	aH = 1
	aI = di & 128
	goto aD
aE:
	bG = dj
	goto aF
aH:
	bK = 0
	A = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if A == 2 {
		Z = bK
		goto f
	}
	if A == 0 {
		goto a0
	}
	if A&3 != 0 {
		goto a1
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK&2048 != 0 {
		goto a2
	}
	B = A
	V = bK
	aL = aK
	W = aK&31 - 5
	goto aI
a0:
	C = 1
	goto c
a1:
	C = 1
	goto c
a2:
	C = 1
	goto c
aJ:
	switch W {
	case 0:
		Z = V
		goto f
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5091(m, B, 25218823)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bT = V
		bU = aL
		bV = W
		bW = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(B+16)))
	bN = bM & -2
	aM = bN
	X = bM
	aN = bN
	goto aQ
aR:
	Y = aM
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 27750832 {
		bP = Y
		goto aW
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aO != 0 {
		Y = aO
		goto a3
	}
	aP = aO
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5090(m, aN, 27750832)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ds = m.G1
	if ds == bO {
		bT = aP
		bU = X
		bV = aN
		bW = bO
		goto j
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bQ = B + 20
	aQ = 1
	if X&aQ == 0 {
		goto a4
	}
	aR = bQ
a5:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aR+8))))
	dw = base.B2i32(bR&128 == 0)
	if bR&128 == 0 {
		aJ = aR
		bH = aQ
		bI = X
		bJ = dw
		goto aG
	}
	bS = aQ
	goto aY
a4:
	dv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aR = dv
	goto a5
aZ:
	C = Z
	goto c
t:
	if ab != 0 {
		cu = c
		ba = p
		bb = ab
		bc = S
		bv = r
		goto Q
	}
	ac = d + 44
	D = d + 40
	goto u
v:
	m.StepsLeft = b - 1
	dK = Fn6611(m, c, ac, D)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dL = m.G1
	if dL == bX {
		h = c
		i = e
		j = p
		k = ac
		l = D
		o = r
		n = bX
		goto a
	}
	ad = dK
	goto w
x:
	dN = base.B2i32(ad == 0)
	if ad == 0 {
		cv = c
		bd = p
		be = dN
		bf = D
		bw = r
		goto W
	}
	ae = d + 36
	af = d + 32
	goto y
z:
	m.StepsLeft = b - 1
	dP = Fn6611(m, c, ae, af)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = e
		j = p
		k = ae
		l = af
		o = r
		n = 2
		goto a
	}
	bY = dP
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = E + 8
	if uint32(bZ) < uint32(E) {
		bg = c
		ax = p
		O = E
		P = ag
		aD = r
		goto h
	}
	if uint32(ag) < uint32(bZ) {
		bg = c
		ax = p
		O = E
		P = ag
		aD = r
		goto h
	}
	F = E
	q = ag
	goto C
D:
	b0 = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	f = p
	b1 = b0
	w = float64(0)
a7:
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	x = b0
a9:
	d7 = m.G1
	if d7 != 0 {
		goto ba
	}
	aT = base.B2i32(f == 0)
bb:
	d8 = m.G1
	if d8 == 0 {
		goto bc
	}
	aU = aT
bd:
	ea = m.G1
	b4 = 0
	if base.B2i32(ea == b4)|base.B2i32(x == b4) != 0 {
		goto be
	}
bf:
	ec = m.G1
	if ec == 0 {
		goto bg
	}
	b5 = aU
bh:
	ed = m.G1
	if ed == 0 {
		goto bi
	}
	y = b5
bj:
	ef = m.G1
	if ef == 0 {
		goto bk
	}
bl:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(x == 1) != 0 {
		goto bm
	}
	br = w
bn:
	ei = m.G1
	if ei == 0 {
		goto bo
	}
	bs = br
bp:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(x == 2) != 0 {
		goto bq
	}
	bt = bs
br:
	el = m.G1
	if el == 0 {
		goto bs
	}
	bu = bt
bt:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(x == 3) != 0 {
		goto bu
	}
bv:
	eo = m.G1
	if eo == 0 {
		goto bw
	}
	cy = bu
bx:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(x == 4) != 0 {
		goto by
	}
	b8 = f
bz:
	es = m.G1
	if es == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eC = m.G1
	if eC == 1 {
		h = c
		i = e
		j = p
		k = F
		l = q
		o = r
		n = 3
		goto a
	}
	s = z
	goto E
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 16
	dX = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	gb = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	f = dY
	b1 = dZ
	w = gb
	goto a7
d:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = H
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = f
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = G
	*(*float64)(unsafe.Add(a, uint32(aV)+8)) = Q
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	z = float64(0)
	goto b
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	x = d6
	goto a9
ba:
	aT = b1
	goto bb
bc:
	if aT == 0 {
		goto bB
	}
bC:
	b2 = 0
	b3 = base.B2i32(f&1 == b2)
	if b3 == b2 {
		goto bD
	}
	aU = b3
	goto bd
bB:
	d9 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		b5 = d9
		goto bh
	}
	goto bC
bD:
	z = base.F64_convert_i32_s(f >> 1)
	goto b
be:
	m.StepsLeft = b - 1
	Fn5112(m, f, 25187715)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		G = aU
		Q = w
		H = 0
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ee&31 - 4
	goto bj
bk:
	switch y {
	case 0:
		goto bE
	case 1:
		bu = w
		goto bt
	default:
		cy = w
		goto bx
	case 6:
	case 11:
		bs = w
		goto bp
	}
	goto bl
bE:
	gc = *(*float64)(unsafe.Add(a, uint32(f+12)))
	z = gc
	goto b
bm:
	m.StepsLeft = b - 1
	gd = Fn4247(m, f)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eh = m.G1
	if eh == b6 {
		G = y
		Q = w
		H = b6
		goto d
	}
	br = gd
	goto bn
bo:
	z = br
	goto b
bq:
	m.StepsLeft = b - 1
	ge = Fn7659(m, f)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		G = y
		Q = bs
		H = 2
		goto d
	}
	bt = ge
	goto br
bs:
	z = bt
	goto b
bu:
	m.StepsLeft = b - 1
	Fn5112(m, f, 25187715)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		G = y
		Q = bu
		H = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b7 = 4
	m.StepsLeft = b - 1
	eq = Fn7636(m, f, b7, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		G = y
		Q = cy
		H = b7
		goto d
	}
	b8 = eq
	goto bz
bA:
	gf = *(*float64)(unsafe.Add(a, uint32(b8+12)))
	z = gf
	goto b
F:
	ah = 0
	eE = m.G1
	if eE == 2 {
		goto bF
	}
	aW = c
	b9 = ah
	ca = ah
	cb = ah
bG:
	eN = m.G1
	if eN == 2 {
		goto bH
	}
	aX = ah
bI:
	eU = m.G1
	if eU == 0 {
		goto bJ
	}
	aY = b9
	aZ = cb
bK:
	eW = m.G1
	if aZ != 0 {
		goto bL
	}
	cc = 1
bM:
	if cc == 0 {
		an = aY
		goto g
	}
	a0 = aW
	cd = aY
	ce = ca
	cf = aZ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto bO
	}
	J = a0
	aj = cd
	a2 = ce
	ak = cf
bP:
	eY = m.G1
	if eY == 0 {
		goto bQ
	}
bR:
	eZ = m.G1
	ch = 0
	if base.B2i32(eZ == ch)|base.B2i32(aX == ch) != 0 {
		goto bS
	}
bT:
	e1 = m.G1
	if e1 == 0 {
		goto bU
	}
bV:
	e2 = m.G1
	if e2 == 0 {
		goto bW
	}
	a3 = aj
	al = a2
	a4 = ak
bX:
	e3 = m.G1
	if e3 == 0 {
		goto bY
	}
	a6 = a3
bZ:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aX == 1) != 0 {
		goto b0
	}
b1:
	e6 = m.G1
	if e6 == 0 {
		goto b2
	}
	cl = a6
b3:
	e7 = m.G1
	if e7 == 0 {
		goto b4
	}
	co = cl
b5:
	an = co
g:
	fa = m.G1
	if fa == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fk = m.G1
	if fk == 1 {
		h = c
		i = e
		j = p
		k = F
		l = q
		o = s
		n = 4
		goto a
	}
	ap = K
	goto G
bF:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aW = eJ
	b9 = eK
	ca = eM
	cb = eL
	goto bG
k:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cs
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cq
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	K = 0
	goto e
bH:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aX = eT
	goto bI
bJ:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	aY = 1
	aZ = eV & 128
	goto bK
bL:
	cc = eW
	goto bM
bO:
	cg = 0
	I = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if I == 2 {
		an = cg
		goto g
	}
	if I == 0 {
		goto b7
	}
	if I&3 != 0 {
		goto b8
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1&2048 != 0 {
		goto b9
	}
	J = I
	aj = cg
	a2 = a1
	ak = a1&31 - 5
	goto bP
b7:
	K = 1
	goto e
b8:
	K = 1
	goto e
b9:
	K = 1
	goto e
bQ:
	switch ak {
	case 0:
		an = aj
		goto g
	default:
	case 7:
		goto bV
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5091(m, J, 25218823)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		cp = aj
		cq = a2
		cr = ak
		cs = 0
		goto k
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ci = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cj = ci & -2
	a3 = cj
	al = ci
	a4 = cj
	goto bX
bY:
	am = a3
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 27750832 {
		cl = am
		goto b3
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if a5 != 0 {
		am = a5
		goto ca
	}
	a6 = a5
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5090(m, a4, 27750832)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e5 = m.G1
	if e5 == ck {
		cp = a6
		cq = al
		cr = a4
		cs = ck
		goto k
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cm = J + 20
	a7 = 1
	if al&a7 == 0 {
		goto cb
	}
	a8 = cm
cc:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	e9 = base.B2i32(cn&128 == 0)
	if cn&128 == 0 {
		a0 = a8
		cd = a7
		ce = al
		cf = e9
		goto bN
	}
	co = a7
	goto b5
cb:
	e8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	a8 = e8
	goto cc
b6:
	K = an
	goto e
H:
	if ap != 0 {
		cw = c
		bh = ap
		bi = F
		bj = q
		bx = s
		goto ah
	}
	aq = d + 44
	L = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	fn = Fn6611(m, c, aq, L)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = c
		i = e
		j = aq
		k = L
		l = q
		o = s
		n = 5
		goto a
	}
	ar = fn
	goto K
L:
	fq = base.B2i32(ar == 0)
	if ar == 0 {
		cx = c
		bk = fq
		bl = L
		bm = q
		by = s
		goto an
	}
	as = d + 36
	at = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	fs = Fn6611(m, c, as, at)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = c
		i = e
		j = as
		k = at
		l = q
		o = s
		n = 6
		goto a
	}
	ct = fs
	goto O
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	au = N + 8
	if uint32(au) < uint32(N) {
		aB = N
		aC = a9
		bn = au
		bo = q
		bz = s
		goto i
	}
	if uint32(a9) < uint32(au) {
		aB = N
		aC = a9
		bn = au
		bo = q
		bz = s
		goto i
	}
	t = base.I64_reinterpret_f64(s)
	cz = 56
	fv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cA = 40
	cB = 65280
	cC = 8
	cD = 4278190080
	cE = 24
	cF = 16711680
	*(*int64)(unsafe.Add(a, uint32(fv+N))) = int64(uint64(t)>>(uint(cA)%64))&cB | int64(uint64(t)>>(uint(cz)%64)) | (int64(uint64(t)>>(uint(cC)%64))&cD | int64(uint64(t)>>(uint(cE)%64))&cF) | (t&cF<<(uint(cE)%64) | t&cD<<(uint(cC)%64) | (t<<(uint(cz)%64) | t&cB<<(uint(cA)%64)))
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fw + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	fy = *(*int32)(unsafe.Add(a, _consts[65]))
	av = fy
	goto S
T:
	m.StepsLeft = b - 1
	Fn5050(m, av, 25376530, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		h = av
		i = e
		j = ba
		k = bb
		l = bc
		o = bv
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fD = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = fD
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5050(m, aw, 25376826, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = aw
		i = e
		j = bd
		k = be
		l = bf
		o = bw
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	fI = *(*int32)(unsafe.Add(a, _consts[27]))
	ay = fI
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5050(m, ay, 25358398, d)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = ay
		i = e
		j = ax
		k = O
		l = P
		o = aD
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fN = *(*int32)(unsafe.Add(a, _consts[65]))
	az = fN
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5050(m, az, 25376530, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = az
		i = e
		j = bh
		k = bi
		l = bj
		o = bx
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fS = *(*int32)(unsafe.Add(a, _consts[64]))
	aA = fS
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5050(m, aA, 25376826, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = aA
		i = e
		j = bk
		k = bl
		l = bm
		o = by
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aC
	fX = *(*int32)(unsafe.Add(a, _consts[27]))
	bp = fX
	bq = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5050(m, bp, 25358398, bq)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = bp
		i = bq
		j = aC
		k = bn
		l = bo
		o = bz
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, g int32
	var o, X, p, h, aq, ar, as, a0, a1, a2, a3, a4, a5, a6, j, a7 int32
	var a8, H, k, c, I, Y, e, at, a9, Z, J, ba, au, z, aa, q int32
	var ab, av, ac, ad, bb, aw, ae, af, K, bc, L, ax, bd, ag, N, be int32
	var ay, O, ah, P, Q, bf, R, ai, az, bg, aA, aB, A, B, C, bh int32
	var l, aC, aj, r, d, bi, ak, bj, bk, al, bl, D, bm, aD, bn, bo int32
	var am, bp, S, bq, an, br, bs, ao, bt, T, bu, aE, bv, bw, E, bx int32
	var aF, aG, s, U, by, aH, bz, bA, t, bB, ap, aI, V, n, bC, aJ int32
	var bD, bE, F, bF, aK, bG, aL, bH, bI, W, bJ, aM, bK, u, v, w int32
	var x, y, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	_ = bf
	G = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	g = l0
	o = l1
	X = l2
	p = l3
	h = l4
	aq = G
	ar = G
	as = G
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	j = G
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	l = X
	aC = l5
	aj = aq
	r = ar
	d = as
k:
	bi = m.G1
	if bi == 0 {
		goto l
	}
	D = aj
m:
	bm = m.G1
	aD = 0
	if base.B2i32(bm == aD)|base.B2i32(j == aD) != 0 {
		goto n
	}
	am = o
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	S = am
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	ao = S
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	T = ao
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	E = D
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	s = T
	U = E
d:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	t = r
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	V = h
	n = U
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	F = t
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 5) != 0 {
		goto G
	}
	W = l
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
e:
	bK = m.G1
	if bK == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = aS
	o = aT
	X = aU
	p = aV
	h = aW
	aq = aX
	ar = aY
	as = aZ
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return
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
	H = a8 - 48
	m.G0 = H
	k = *(*int32)(unsafe.Add(a, uint32(l5 - -64)))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	I = *(*int32)(unsafe.Add(a, uint32(l5+60)))
	Y = *(*int32)(unsafe.Add(a, uint32(I+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l5+112)))
	at = Y + e<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(a9) <= uint32(c) {
		goto L
	}
	aw = e - 8
	if uint32(e) < uint32(aw) {
		goto M
	}
	ae = aw
N:
	af = at - 4
	K = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.B2i32(uint32(K) <= uint32(ae))
	if uint32(K) <= uint32(ae) {
		ag = bc
		goto c
	}
	L = K - 1
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = base.B2i32(uint32(c) < uint32(ax))
	if uint32(c) < uint32(ax) {
		af = af - 4
		K = L
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = L
	A = L + k
	B = L
	C = bd
b:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	l = A
	aC = base.B2i32(bh&16 == 0)
	aj = B
	r = C
	d = H
	goto k
c:
	N = H + 40
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(I+8)))
	O = 0
	ah = be - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(uint32(ah-O)>>1) + O
	Q = *(*int32)(unsafe.Add(a, uint32(ay+P<<2)))
	if c == Q {
		goto Q
	}
	bf = base.B2i32(uint32(Q) < uint32(c))
	if uint32(Q) < uint32(c) {
		goto R
	}
	R = O
S:
	if uint32(Q) < uint32(c) {
		goto T
	}
	ai = P - 1
U:
	if uint32(R) <= uint32(ai) {
		O = R
		ah = ai
		goto P
	}
	az = R - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = az + k
	bg = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c - bg
V:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+40))
	aB = aA - k
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = aB
	A = aA
	B = aB
	C = ag
	goto b
L:
	Z = e + 1
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(Z) < uint32(J) {
		goto W
	}
X:
	A = e + k
	B = e
	C = J
	goto b
Y:
	au = e + 9
	if uint32(au) < uint32(J) {
		goto Z
	}
	z = J
aa:
	if uint32(z) <= uint32(Z) {
		ag = z
		goto c
	}
	aa = Y + e<<2 + 4
	q = e
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c) < uint32(ab) {
		goto ac
	}
	av = base.B2i32(ab != c)
	if av == 0 {
		goto ad
	}
	ad = q + 1
	bb = base.B2i32(z-1 != ad)
	if z-1 != ad {
		aa = aa + 4
		q = ad
		goto ab
	}
	ag = bb
	goto c
W:
	ba = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	if uint32(ba) <= uint32(c) {
		goto Y
	}
	goto X
Z:
	z = au
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = q
	A = q + k
	B = q
	C = ab
	goto b
ad:
	ac = q + 1
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = ac
	A = ac + k
	B = ac
	C = av
	goto b
M:
	ae = 0
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = k + P
	goto V
R:
	R = P + 1
	goto S
T:
	ai = ah
	goto U
l:
	if aC != 0 {
		s = o
		U = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak+100)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk&1 == 0 {
		s = o
		U = ak
		goto d
	}
	al = ak + 84
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bl + 1
	D = al
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn9950(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		u = o
		v = h
		w = D
		x = r
		y = 0
		goto a
	}
	am = bn
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = d + 40
	goto q
r:
	an = 1
	m.StepsLeft = b - 1
	br = Fn5206(m, 0, S, an)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == an {
		u = S
		v = h
		w = D
		x = r
		y = an
		goto a
	}
	ao = br
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	T = d + 32
	goto u
v:
	aE = 1
	m.StepsLeft = b - 1
	bv = Fn6750(m, g, l, p, 11, aE, T)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == aE {
		u = T
		v = h
		w = D
		x = r
		y = 2
		goto a
	}
	E = bv
	goto w
x:
	aF = h + 12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = E
	goto e
y:
	aH = 0
	m.StepsLeft = b - 1
	bz = Fn6747(m, g, l, p, 14, aH, aH)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		u = s
		v = h
		w = U
		x = r
		y = 3
		goto a
	}
	t = bz
	goto z
A:
	ap = h + 12
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	V = d + 16
	n = ap
	goto B
C:
	aJ = 1
	m.StepsLeft = b - 1
	bD = Fn6750(m, g, l, p, 7, aJ, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aJ {
		u = s
		v = V
		w = n
		x = t
		y = 4
		goto a
	}
	F = bD
	goto D
E:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto F
G:
	aL = 1
	m.StepsLeft = b - 1
	bH = Fn6750(m, g, l, p, 37, aL, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aL {
		u = s
		v = V
		w = n
		x = F
		y = 5
		goto a
	}
	W = bH
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = W
	goto e
J:
	m.G0 = d + 48
	goto K
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, f, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, e, i, l, H, I, J, ar, as, z, K, bh, bi, bj, bk, bl int32
	var bm, bn, j, bo, bp, at, bq, A, c, br, au, bs, av, L, bt, bu int32
	var bv, bw, bx, ab, by, bz, bA, B, aw, ax, bB, bC, bD, bE, bF, bG int32
	var bH, ac, bI, bJ, ay, az, aA, ad, C, bK, bL, aB, bM, bN, bO, N int32
	var bP, bQ, aC, bR, aD, bS, aE, aF, bT, bU, bV, bW, bX, bY, ae, bZ int32
	var b0, b1, aG, b2, O, b3, aH, b4, b5, P, af, Q, b6, ag, b7, b8 int32
	var D, b9, aI, aJ, d, E, F, aK, ca, cb, cc, cd, ah, ai, R, k int32
	var ce, cf, cg, g, ch, ci, aL, aM, aN, cj, ck, aO, cl, S, y, cm int32
	var cn, co, cp, aj, cq, cr, aP, cs, ct, T, U, V, cu, aQ, cv, cw int32
	var n, cx, aR, aS, ak, cy, aT, cz, cA, W, X, al, cB, aU, cC, cD int32
	var o, cE, Y, aV, Z, cF, cG, aa, am, an, cH, aW, cI, cJ, G, cK int32
	var aX, aY, aZ, ao, a0, ap, cL, aq, cM, p, q, r, s, t, u, v int32
	var w, cN, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	var a1 int64
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	e = l0
	i = l1
	l = l2
	H = l3
	I = l4
	J = x
	ar = x
	as = x
	z = x
	K = x
f:
	bh = m.G1
	if bh == 2 {
		goto g
	}
	j = x
h:
	bo = m.G1
	if bo == 0 {
		goto i
	}
	A = ar
	c = as
j:
	br = m.G1
	if A != 0 {
		goto k
	}
	au = 1
l:
	if au != 0 {
		goto m
	}
	d = l
	E = H
	F = I
	aK = J
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ai = aK
	R = A
	k = K
p:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	g = ai
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	S = R
	y = z
t:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	aj = E
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	T = aj
	U = F
	V = S
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
	n = g
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	W = T
	X = U
	al = V
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 5) != 0 {
		goto E
	}
	o = n
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	aa = d
	am = W
	an = X
H:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 6) != 0 {
		goto I
	}
	G = e
J:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	a0 = aa
L:
	ap = a0
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
b:
	cM = m.G1
	if cM == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	be = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a7
	i = bg
	l = a8
	H = a9
	I = ba
	J = bb
	ar = bc
	as = bd
	z = be
	K = bf
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = w
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 40
	m.StepsLeft = b
	return
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto h
i:
	bp = m.G0
	at = bp - 16
	m.G0 = at
	bq = *(*int32)(unsafe.Add(a, uint32(l+24)))
	A = bq
	c = at
	goto j
k:
	au = br
	goto l
m:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(j == av) != 0 {
		goto Q
	}
	O = J
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	P = l
	af = H
	Q = I
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	D = P
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	d = D
	E = af
	F = Q
	aK = O
	goto n
Q:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	B = 1
	aw = L
	ax = L
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	ac = L
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aA = L
	ad = aw
	C = ax
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
ae:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ac == aB) != 0 {
		goto af
	}
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
	N = B
ak:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ac == 1) != 0 {
		goto al
	}
	aD = N
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		p = l
		q = H
		r = I
		s = J
		t = A
		u = z
		v = K
		w = 0
		goto a
	}
	O = aG
	goto R
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	B = by
	aw = bA
	ax = bz
	goto Y
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	aG = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto aa
ab:
	bJ = m.G0
	ay = bJ - 16
	m.G0 = ay
	az = B - 1
	aA = base.B2i32(uint32(az) < 14)
	ad = az
	C = ay
	goto ac
ad:
	if aA != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5080(m, 25295762, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aE = B
		aF = 0
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	N = ad*18 + 27756784
	goto ak
al:
	m.StepsLeft = b - 1
	bQ = Fn9503(m, N)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bR = m.G1
	if bR == aC {
		aE = N
		aF = aC
		goto d
	}
	aD = bQ
	goto am
an:
	m.G0 = C + 16
	aG = aD
	goto c
S:
	aH = l + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = b5 >> 15
	af = aH
	Q = b4
	goto T
U:
	ag = 1
	m.StepsLeft = b - 1
	b7 = Fn6750(m, e, P, Q, 7, ag, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ag {
		p = P
		q = af
		r = Q
		s = O
		t = A
		u = z
		v = K
		w = ag
		goto a
	}
	D = b7
	goto V
W:
	aI = i + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = D
	goto b
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cc&16 != 0 {
		goto ao
	}
	ah = 0
ap:
	ai = ah
	R = ah + 44
	k = cb
	goto p
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = cd
	goto ap
q:
	m.StepsLeft = b - 1
	cf = Fn6751(m, R, 36)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = d
		q = E
		r = F
		s = ai
		t = R
		u = z
		v = k
		w = 2
		goto a
	}
	g = cf
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aL = ci + 68
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	aN = g + 32
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ck = cj & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ck)
	aO = 24
	a1 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+aO))) = a1
	*(*int64)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(d+aO)))
	S = cl
	y = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn6958(m, e, i, S, y, E, F)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		p = d
		q = E
		r = F
		s = g
		t = S
		u = y
		v = k
		w = 3
		goto a
	}
	goto v
w:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = cp
	goto x
y:
	if aj != 0 {
		aP = d + 20
		cs = *(*int32)(unsafe.Add(a, uint32(aP)))
		ct = *(*int32)(unsafe.Add(a, uint32(d)))
		T = ct >> 15
		U = aP
		V = cs
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ap = cr
	goto M
A:
	aQ = 0
	m.StepsLeft = b - 1
	cv = Fn6747(m, e, T, V, 14, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = d
		q = T
		r = U
		s = g
		t = V
		u = y
		v = k
		w = 4
		goto a
	}
	n = cv
	goto B
C:
	aR = 4
	aS = n + aR
	ak = k + aR
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cy
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(n+8))) = k
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		goto aq
	}
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	W = cA >> 15
	X = cz
	al = ak
	goto D
aq:
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = n
	goto ar
E:
	aU = 0
	m.StepsLeft = b - 1
	cC = Fn6747(m, e, W, X, 57, aU, aU)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = d
		q = W
		r = X
		s = n
		t = al
		u = y
		v = k
		w = 5
		goto a
	}
	o = cC
	goto F
G:
	Y = i + 12
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto as
	}
at:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aa = cG
	am = cF >> 15
	an = Y
	goto H
as:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = o
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	goto at
I:
	aW = 0
	m.StepsLeft = b - 1
	cI = Fn6747(m, e, am, aa, 9, aW, aW)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		p = aa
		q = am
		r = an
		s = o
		t = al
		u = y
		v = k
		w = 6
		goto a
	}
	G = cI
	goto J
K:
	aX = 8
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(G+aX))) = aY
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = G
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+aX))) = G
	*(*int32)(unsafe.Add(a, uint32(G+aZ))) = ao
	a0 = ao
	goto L
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aq
	goto b
O:
	m.G0 = c + 16
	goto P
}
func Fn7103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bP, bQ, bR, bS, bT, c, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, L, an, ao, ap, aq, r, ar, as int32
	var s, n, at, aX, au, aY, av, aw, R, cb, cc, cd, ce, cf, cg, ch int32
	var o, ci, cj, ax, S, i, ck, aZ, T, cl, cm, cn, co, cp, U, cq int32
	var cr, cs, ct, g, a0, F, a1, cu, cv, cw, cx, cy, cz, cA, ay, cB int32
	var G, D, cC, cD, a2, a3, az, N, O, cE, V, aA, aB, cF, a4, cG int32
	var cH, a5, cI, a6, aC, cJ, a7, a8, aD, W, aE, aF, cK, P, X, Y int32
	var Z, cL, a9, cM, cN, ba, bb, bc, bd, be, cO, cP, cQ, cR, cS, cT int32
	var aa, cU, cV, cW, bf, cX, f, cY, aG, bg, aH, bh, bi, cZ, bj, aI int32
	var ab, e, aJ, j, c0, bk, c1, c2, c3, c4, c5, aK, c6, c7, c8, aL int32
	var aM, aN, c9, da, db, dc, dd, de, df, bl, dg, ac, dh, bm, di, dj int32
	var bn, dk, dl, dm, dn, do, dp, dq, aO, dr, ds, dt, bo, bp, du, h int32
	var dv, bq, br, ad, p, dw, bs, dx, dy, E, dz, aP, dA, aQ, dB, bt int32
	var dC, bu, ae, af, dD, dE, bv, bw, bx, dF, ag, dG, aR, aS, ah, ai int32
	var aj, ak, dH, dI, dJ, aT, dK, by, Q, aU, aV, dL, bz, bA, bB, bC int32
	var al, aW, dM, bD, dN, dO, am, bE, bF, dP, bG, bH, bI, H, k, l int32
	var I, dQ, bJ, dR, bK, bL, dS, bM, J, K, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, bN, d7, t, u, v, w, x, y int32
	var z, A, B, C, d8, d9, ea, eb, ec, ed, d, ee, ef, eg int32
	var bO, eh int64
	_ = dZ
	q = 0
	bP = m.G1
	if bP == 2 {
		goto i
	}
	L = l0
	an = l1
	ao = l2
	ap = l3
	aq = l4
	r = l5
	ar = l6
	as = l7
	s = l8
	n = l9
	at = q
	aX = q
	au = q
	aY = q
	av = q
	aw = q
	R = q
j:
	cb = m.G1
	if cb == 2 {
		goto k
	}
	o = q
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	S = aX
	i = aY
n:
	ck = m.G1
	aZ = 0
	if base.B2i32(ck == aZ)|base.B2i32(o == aZ) != 0 {
		goto o
	}
	f = av
p:
	cY = m.G1
	if cY == 0 {
		goto q
	}
	aI = L
	ab = at
	e = S
	aJ = au
	j = aw
r:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	h = aI
t:
	dv = m.G1
	if dv == 0 {
		goto u
	}
	ad = aJ
	p = R
v:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	E = ab
x:
	dz = m.G1
	if dz == 0 {
		goto y
	}
	ae = E
	af = ad
z:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	ah = s
	ai = n
	aj = ae
	ak = af
B:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
	aT = ai
D:
	dK = m.G1
	if dK == 0 {
		H = ah
		k = aT
		l = aj
		I = ak
		goto b
	}
	by = ah
	Q = aT
	aU = aj
	aV = ak
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	bA = by
G:
	bB = bA
	bC = Q
	al = aU
	aW = aV
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	bG = bB
	bH = bC
	bI = aW
J:
	H = bG
	k = bH
	l = al
	I = bI
b:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
	J = H
	K = I
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(o == 5) != 0 {
		goto Q
	}
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(o == 6) != 0 {
		goto S
	}
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
V:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(o == 7) != 0 {
		goto W
	}
	bN = e
X:
	d7 = m.G1
	if d7 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 68
	bT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = bU
	an = ca
	ao = bV
	ap = bW
	aq = bX
	r = bY
	ar = bZ
	as = b0
	s = b1
	n = b2
	at = b3
	aX = b4
	au = b5
	aY = b6
	av = b7
	aw = b8
	R = b9
	goto j
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = C
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = B
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 68
	m.StepsLeft = b
	return 0
k:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto l
m:
	cj = m.G0
	ax = cj - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = L
	S = 0
	i = ax
	goto n
o:
	T = 0
	cl = m.G1
	if cl == 2 {
		goto Z
	}
	g = L
	a0 = T
	F = T
	a1 = T
aa:
	cu = m.G1
	if cu == 2 {
		goto ab
	}
	ay = T
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	G = a0
	D = a1
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	az = G
	N = F
	O = D
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	aB = az
ai:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ay == a4) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	a5 = aB
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	a7 = g
	a8 = a5
ao:
	aD = a7
	W = a8
	aE = N
	aF = O
d:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	P = aD
	X = W
	Y = aE
	Z = aF
c:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ay == 1) != 0 {
		goto aq
	}
ar:
	cN = m.G1
	if cN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		t = L
		u = s
		v = n
		w = at
		x = S
		y = au
		z = av
		A = aw
		B = R
		C = 0
		goto a
	}
	f = bf
	goto p
Z:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g = cq
	a0 = cr
	F = ct
	a1 = cs
	goto aa
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = be
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bc
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	bf = 0
	goto e
ab:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ay = cA
	goto ac
ad:
	G = 0
	D = base.B2i32(g == 2)
	goto ae
af:
	if D != 0 {
		aD = g
		W = G
		aE = F
		aF = D
		goto d
	}
	if g == 0 {
		P = g
		X = G
		Y = F
		Z = D
		goto c
	}
	if g&3 != 0 {
		P = g
		X = G
		Y = F
		Z = D
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD&31 != 12 {
		P = g
		X = G
		Y = F
		Z = D
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a3 = a2 & -2
	az = a3
	N = a2
	O = a3
	goto ag
ah:
	V = az
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27862268 {
		a5 = V
		goto am
	}
	aA = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if aA != 0 {
		V = aA
		goto at
	}
	aB = aA
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5090(m, O, 27862268)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ba = g
		bb = aB
		bc = N
		bd = O
		be = 0
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	a6 = g + 20
	aC = N & 1
	if aC != 0 {
		aD = aC
		W = a6
		aE = N
		aF = O
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = aC
	a8 = cJ
	goto ao
ap:
	bf = W
	goto e
aq:
	m.StepsLeft = b - 1
	Fn5091(m, P, 25306359)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cM = m.G1
	if cM == a9 {
		ba = P
		bb = X
		bc = Y
		bd = Z
		be = a9
		goto f
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aG = 0
	bg = base.B2i32(f == aG)
	aH = f + 8
	bh = base.B2i32(aH == aG)
	bi = bg | bh
	if bi == aG {
		goto au
	}
	bj = S
av:
	aI = aH
	ab = bh
	e = bj
	aJ = bg
	j = bi
	goto r
au:
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bj = cZ
	goto av
s:
	bk = 0
	c1 = m.G1
	if c1 == 2 {
		goto aw
	}
	aL = 7
	aM = bk
	aN = 16
ax:
	c9 = m.G1
	if c9 == 2 {
		goto ay
	}
	bl = bk
az:
	dg = m.G1
	if dg == 0 {
		goto aA
	}
	ac = aL
aB:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(bl == bm) != 0 {
		goto aC
	}
	bn = ac
aD:
	dk = m.G1
	if dk == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = 1
	du = m.G1
	if du == bp {
		t = aI
		u = s
		v = n
		w = ab
		x = e
		y = aJ
		z = f
		A = j
		B = R
		C = bp
		goto a
	}
	h = bo
	goto t
aw:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = c6
	aM = c7
	aN = c8
	goto ax
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ac
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bo = 0
	goto g
ay:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bl = df
	goto az
aA:
	ac = aL<<12 | 256 | 26
	goto aB
aC:
	m.StepsLeft = b - 1
	di = Fn5616(m, aM, ac, aN)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	bn = di
	goto aD
aE:
	bo = bn
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	bq = h + 4
	*(*int64)(unsafe.Add(a, uint32(bq))) = 0
	if r != 0 {
		goto aG
	}
	br = 104
aH:
	ad = br
	p = bq
	goto v
aG:
	br = 112
	goto aH
w:
	bs = 1
	m.StepsLeft = b - 1
	dx = Fn5628(m, bs, ad)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bs {
		t = h
		u = s
		v = n
		w = ab
		x = e
		y = ad
		z = f
		A = j
		B = p
		C = 2
		goto a
	}
	E = dx
	goto x
y:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(E+17))) = aP
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(E+20))) = aP
	aQ = E + 86
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if r != 0 {
		goto aI
	}
	bt = aP
aJ:
	dC = dB&65503 | bt
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if s != 0 {
		goto aK
	}
	bu = 28472592
aL:
	ae = bu
	af = aQ
	goto z
aI:
	bt = 32
	goto aJ
aK:
	bu = s
	goto aL
A:
	if j != 0 {
		by = s
		Q = n
		aU = ae
		aV = af
		goto E
	}
	bO = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bO
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f+20))))
	bv = 30
	bw = dE << (uint(bv) % 32) >> (uint(bv) % 32)
	if 0 <= bw {
		goto aM
	}
	ag = af
aN:
	dG = base.B2i32(n != 2)
	if n != 2 {
		H = dG
		k = n
		l = i + 16
		I = ag
		goto b
	}
	aR = f + 12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto aO
	}
	ah = aR
	ai = aS
	aj = i + 16
	ak = ag
	goto B
aM:
	bx = bw << 6
	dF = bx | base.I32_wrap_i64(bO)&65343
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dF)
	ag = bx
	goto aN
aO:
	bB = aR
	bC = aS
	al = i + 16
	aW = ag
	goto H
C:
	m.StepsLeft = b - 1
	dI = Fn9120(m, ai)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		t = h
		u = ah
		v = ai
		w = aj
		x = e
		y = ak
		z = f
		A = j
		B = p
		C = 3
		goto a
	}
	aT = dI
	goto D
F:
	bz = base.B2i32(Q != 2)
	if Q != 2 {
		H = bz
		k = Q
		l = aU
		I = aV
		goto b
	}
	bA = bz
	goto G
I:
	bD = 2
	dN = base.B2i32(r == 0)
	if r == 0 {
		H = dN
		k = bD
		l = al
		I = aW
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	am = *(*int32)(unsafe.Add(a, uint32(dO+80)))
	bE = base.B2i32(am == 0)
	if am == 0 {
		H = am
		k = bD
		l = al
		I = bE
		goto b
	}
	bF = am + 4
	dP = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = bF
	bH = dP
	bI = bE
	goto J
K:
	if e != 0 {
		goto aP
	}
	bJ = 0
aQ:
	if e != 0 {
		goto aR
	}
	bM = -1
aS:
	J = bJ
	K = bM
	goto L
aP:
	bJ = e + 4
	goto aQ
aR:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dR&127 == 0 {
		goto aT
	}
aU:
	bL = e
aV:
	dS = *(*int32)(unsafe.Add(a, uint32(bL+20)))
	bM = dS
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if bK != 0 {
		bL = bK
		goto aV
	}
	goto aU
M:
	m.StepsLeft = b - 1
	Fn7104(m, h, an, ao, ap, aq, J, K, r, ar, as, k, l)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 4
		goto a
	}
	goto N
O:
	if j != 0 {
		goto h
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(f+20))))
	if dW&16 == 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	eh = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(dX+96))) = eh
h:
	goto P
Q:
	m.StepsLeft = b - 1
	dZ = Fn6754(m, h, e)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 5
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn7105(m, h)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 6
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i + 28
	goto V
W:
	m.StepsLeft = b - 1
	d5 = Fn7106(m, h)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 7
		goto a
	}
	bN = d5
	goto X
Y:
	m.G0 = i + 32
	m.StepsLeft = b
	return bN
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw, cx, cy, n, d int32
	var f, o, aO, aP, aa, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, aQ int32
	var as, c, cI, cJ, cK, aR, aS, aT, aU, aV, aW, aX, at, au, cL, aY int32
	var aZ, cM, cN, cO, cP, cQ, av, cR, a0, cS, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, a2, c0, ab, c1, a3, a4, c2, c3, h, c4, a5, a6, a7, c5 int32
	var a8, c6, c7, c8, c9, da, db, dc, aw, dd, de, df, ax, dg, ay, dh int32
	var R, az, di, dj, a9, ac, ad, dk, ba, dl, dm, dn, do, dp, aA, dq int32
	var bb, dr, ds, dt, du, dv, dw, dx, bc, dy, bd, dz, ae, dA, be, bf int32
	var dB, dC, i, dD, bg, bh, bi, dE, bj, dF, dG, dH, dI, dJ, dK, dL int32
	var aB, dM, dN, dO, aC, bk, dP, bl, af, ag, dQ, p, dR, bm, dS, dT int32
	var D, dU, dV, bn, ah, dW, bo, dX, dY, E, dZ, J, d0, d1, ai, d2 int32
	var bp, bq, d3, br, d4, d5, d6, d7, d8, aD, d9, bs, ea, eb, ec, ed int32
	var ee, ef, eg, bt, eh, bu, ei, aj, ej, bv, bw, ek, el, j, em, bx int32
	var by, bz, en, bA, eo, ep, eq, er, es, et, eu, aE, ev, ew, ex, aF int32
	var ey, bB, bC, ak, ez, al, eA, bD, eB, eC, bE, K, S, am, eD, bF int32
	var eE, bG, eF, bH, eG, eH, eI, eJ, eK, aG, eL, bI, eM, eN, eO, eP int32
	var eQ, eR, eS, bJ, eT, bK, eU, an, eV, bL, bM, eW, eX, k, eY, bN int32
	var bO, bP, eZ, bQ, e0, e1, e2, e3, e4, e5, e6, aH, e7, e8, e9, aI int32
	var fa, bR, aJ, fb, fc, bS, fd, fe, bT, aK, ff, q, r, s, t, u int32
	var v, fg, fh, fi, fj, fk, fl, w, fm, fn, fo int32
	var fp, bU, L, T, bV, bW, N, aL, bX, aM, bY, fq, fr, fs, bZ, e int64
	var b0, b1, ft, b2, O, U, b3, P, b4, b5, ao, b6, b7, b8, b9, ca int64
	var cb, cc, ap, cd, fu, fv, fw, fx, aq, ar, fy, fz, F, ce, cf, x int64
	var y, V, fA, fB, G, cg, ch, z, W, X, Q, fC, fD, H, ci, cj int64
	var A, aN, ck, Y, fE, fF, I, cl, cm, B, C int64
	Z = 0
	cn = m.G1
	if cn == 2 {
		goto k
	}
	n = l0
	d = l1
	f = l2
	o = l3
	bU = 0
	aO = Z
	aP = Z
	aa = Z
l:
	cz = m.G1
	if cz == 2 {
		goto m
	}
	g = Z
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	e = bU
	as = aO
	c = aP
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	at = n
	ar = e
	au = as
r:
	cL = m.G1
	aY = 0
	if base.B2i32(cL == aY)|base.B2i32(g == aY) != 0 {
		goto s
	}
	ay = at
t:
	dh = m.G1
	if dh == 0 {
		aK = ay
		goto g
	}
	R = ay
	y = ar
	az = au
h:
	di = m.G1
	if di == 0 {
		goto u
	}
	ac = R
	V = y
	ad = az
i:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	bl = ad
w:
	af = ac
	W = V
	ag = bl
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	p = aa
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	D = ag
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	ah = af
D:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	E = ah
F:
	dZ = m.G1
	if dZ != 0 {
		goto G
	}
	J = base.B2i32(f == 0)
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	ai = d
	Q = W
J:
	d2 = m.G1
	if d2|ai == 0 {
		goto K
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bB = J
M:
	bC = ai
	ak = bB
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	al = bC
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	bE = E
R:
	K = bE
	S = al
	am = ak
	aN = Q
j:
	eD = m.G1
	if eD != 0 {
		goto S
	}
	ck = *(*int64)(unsafe.Add(a, uint32(o)))
	Y = ck
	bF = base.B2i32(2147483647 < uint64(ck+1073741824))
T:
	eE = m.G1
	if bF|eE == 0 {
		goto U
	}
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bR = am
W:
	aJ = bR
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	bT = K
ab:
	aK = bT
g:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = cs
	d = cy
	f = ct
	o = cu
	bU = fp
	aO = cw
	aP = cv
	aa = cx
	goto l
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = v
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 36
	m.StepsLeft = b
	return 0
m:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	g = cF
	goto n
o:
	cH = m.G0
	aQ = cH - 80
	m.G0 = aQ
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	if L == 1 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(o)))
	if T == 1 {
		goto b
	}
	if L < T {
		goto ad
	}
	bV = T
ae:
	if T < L {
		goto af
	}
	bW = T
ag:
	aL = bV
	aM = bW
	N = aL
	bX = aM
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.I64_rem_s(bX, N)
	if bY != 0 {
		aL = bY
		aM = N
		N = aL
		bX = aM
		goto ah
	}
	if N == 1 {
		goto b
	}
	fq = base.I64_div_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(d))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(o)))
	fs = base.I64_div_s(fr, N)
	*(*int64)(unsafe.Add(a, uint32(o))) = fs
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	e = bZ
	as = base.B2i32(bZ <= 0)
	c = aQ
	goto p
ad:
	bV = L
	goto ae
af:
	bW = L
	goto ag
q:
	if as == 0 {
		goto ai
	}
	cK = base.B2i32(e < -9223372036)
	if e < -9223372036 {
		ac = n
		V = e
		ad = cK
		goto i
	}
	ft = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b2 = ft
aj:
	O = e*1000000000 + b2
	aR = 0
	aS = base.B2i32(f == aR)
	if aS == aR {
		goto ak
	}
	ap = O
	aV = aS
al:
	if ap < 0 {
		goto am
	}
	fw = *(*int64)(unsafe.Add(a, uint32(o)))
	fx = base.I64_div_s(ap, fw)
	aq = fx
an:
	aW = base.B2i32(2147483647 < uint64(aq+1073741824))
	if aW == 0 {
		goto ao
	}
	at = aW
	ar = aq
	au = aV
	goto r
ai:
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b1 = base.I64_div_s(b0^9223372036854775807, int64(1000000000))
	cJ = base.B2i32(e <= b1)
	if e <= b1 {
		b2 = b0
		goto aj
	}
	R = n
	y = e
	az = cJ
	goto h
ak:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	b3 = 63
	aT = c - -64
	P = 32
	b4 = int64(uint64(O) >> (uint(P) % 64))
	b5 = int64(uint64(U) >> (uint(P) % 64))
	ao = 4294967295
	b6 = O & ao
	b7 = U & ao
	b8 = b6 * b7
	b9 = int64(uint64(b8)>>(uint(P)%64)) + b6*b5
	ca = b7*b4 + b9&ao
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = U*(O>>(uint(b3)%64)) + U>>(uint(b3)%64)*O + b4*b5 + int64(uint64(b9)>>(uint(P)%64)) + int64(uint64(ca)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(aT))) = b8&ao | ca<<(uint(P)%64)
	cb = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aU = base.B2i32(cb != cc>>63)
	if cb != cc>>63 {
		R = n
		y = e
		az = aU
		goto h
	}
	ap = O * U
	aV = aU
	goto al
am:
	cd = -1
	fu = *(*int64)(unsafe.Add(a, uint32(o)))
	fv = base.I64_div_s(ap^cd, fu)
	aq = fv ^ cd
	goto an
ao:
	aX = 1
	aK = base.I32_wrap_i64(aq)<<(uint(aX)%32) | aX
	goto g
s:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	F = ar
	a0 = aZ
	ce = 0
aq:
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	a1 = aZ
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	ab = a0
	x = ce
au:
	c1 = m.G1
	a3 = 0
	if base.B2i32(c1 == a3)|base.B2i32(a1 == a3) != 0 {
		goto av
	}
	h = ab
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		q = at
		r = d
		s = f
		C = ar
		t = au
		u = aa
		v = 0
		goto a
	}
	ay = ax
	goto t
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fy = *(*int64)(unsafe.Add(a, uint32(av)))
	fz = *(*int64)(unsafe.Add(a, uint32(av)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	F = fy
	a0 = cR
	ce = fz
	goto aq
ay:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = F
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = x
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	ax = 0
	goto c
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a1 = cY
	goto as
at:
	if !(uint64(F+1073741824) <= 2147483647) {
		cf = F >> 63
		c0 = *(*int32)(unsafe.Add(a, _consts[11]))
		ab = c0
		x = cf ^ F - cf
		goto au
	}
	a2 = 1
	ax = base.I32_wrap_i64(F)<<(uint(a2)%32) | a2
	goto c
av:
	a4 = 1
	m.StepsLeft = b - 1
	c2 = Fn4188(m, ab, 2, a4)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a4 {
		goto ay
	}
	h = c2
	goto aw
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5&16384 != 0 {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = x
	if 4294967296 <= uint64(x) {
		goto aA
	}
	a8 = base.B2i32(base.I32_wrap_i64(x) != 0)
aB:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
aC:
	if F < 0 {
		goto aD
	}
aE:
	ax = h
	goto c
az:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto aF
	}
	a6 = 0
aG:
	if 4294967296 <= uint64(x) {
		goto aH
	}
	a7 = a6
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = a5&-16744449 | a7
	goto aC
aF:
	a6 = 32768
	goto aG
aH:
	a7 = 65536
	goto aI
aA:
	a8 = 2
	goto aB
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c6 & -8193
	goto aE
u:
	dj = base.B2i32(2147483647 < uint64(y+1073741824))
	if 2147483647 < uint64(y+1073741824) {
		ac = R
		V = y
		ad = dj
		goto i
	}
	a9 = 1
	af = R
	W = y
	ag = base.I32_wrap_i64(y)<<(uint(a9)%32) | a9
	goto x
v:
	ba = 0
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	G = V
	bb = ba
	cg = 0
aK:
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	bc = ba
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	ae = bb
	z = cg
aO:
	dA = m.G1
	be = 0
	if base.B2i32(dA == be)|base.B2i32(bc == be) != 0 {
		goto aP
	}
	i = ae
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = 1
	dP = m.G1
	if dP == bk {
		q = ac
		r = d
		s = f
		C = V
		t = ad
		u = aa
		v = bk
		goto a
	}
	bl = aC
	goto w
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	fA = *(*int64)(unsafe.Add(a, uint32(aA)))
	fB = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	G = fA
	bb = dq
	cg = fB
	goto aK
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = G
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	aC = 0
	goto d
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aM
aN:
	if !(uint64(G+1073741824) <= 2147483647) {
		ch = G >> 63
		dz = *(*int32)(unsafe.Add(a, _consts[11]))
		ae = dz
		z = ch ^ G - ch
		goto aO
	}
	bd = 1
	aC = base.I32_wrap_i64(G)<<(uint(bd)%32) | bd
	goto d
aP:
	bf = 1
	m.StepsLeft = b - 1
	dB = Fn4188(m, ae, 2, bf)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bf {
		goto aS
	}
	i = dB
	goto aQ
aR:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&16384 != 0 {
		goto aT
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dE))) = z
	if 4294967296 <= uint64(z) {
		goto aU
	}
	bj = base.B2i32(base.I32_wrap_i64(z) != 0)
aV:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bj
aW:
	if G < 0 {
		goto aX
	}
aY:
	aC = i
	goto d
aT:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = z
	if base.I32_wrap_i64(z) != 0 {
		goto aZ
	}
	bh = 0
a0:
	if 4294967296 <= uint64(z) {
		goto a1
	}
	bi = bh
a2:
	*(*int32)(unsafe.Add(a, uint32(i))) = bg&-16744449 | bi
	goto aW
aZ:
	bh = 32768
	goto a0
a1:
	bi = 65536
	goto a2
aU:
	bj = 2
	goto aV
aX:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dF & -8193
	goto aY
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2000000001
	p = c + 48
	goto z
A:
	bm = 1
	m.StepsLeft = b - 1
	dS = Fn10848(m, ag, 42, bm, p)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bm {
		q = af
		r = d
		s = f
		C = W
		t = ag
		u = p
		v = 2
		goto a
	}
	D = dS
	goto B
C:
	dV = *(*int32)(unsafe.Add(a, uint32(af+8)))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dV<<(uint(bn)%32) | bn
	ah = c + 32
	goto D
E:
	bo = 1
	m.StepsLeft = b - 1
	dX = Fn10848(m, D, 43, bo, ah)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bo {
		q = ah
		r = d
		s = f
		C = W
		t = D
		u = p
		v = 3
		goto a
	}
	E = dX
	goto F
G:
	J = f
	goto H
I:
	if J != 0 {
		K = E
		S = d
		am = J
		aN = W
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	d1 = base.B2i32(X == 1)
	if X == 1 {
		K = E
		S = d1
		am = J
		aN = X
		goto j
	}
	ai = base.B2i32(2147483647 < uint64(X+1073741824))
	Q = X
	goto J
K:
	bp = 1
	bq = base.I32_wrap_i64(Q) << (uint(bp) % 32)
	bC = bq
	ak = bq | bp
	goto N
L:
	br = 0
	d4 = m.G1
	if d4 == 2 {
		goto a3
	}
	H = Q
	bs = br
	ci = 0
a4:
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	bt = br
a6:
	eh = m.G1
	if eh == 0 {
		goto a7
	}
	aj = bs
	A = ci
a8:
	ej = m.G1
	bv = 0
	if base.B2i32(ej == bv)|base.B2i32(bt == bv) != 0 {
		goto a9
	}
	j = aj
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		q = E
		r = ai
		s = J
		C = Q
		t = D
		u = p
		v = 4
		goto a
	}
	bB = aF
	goto M
a3:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d8)))
	fC = *(*int64)(unsafe.Add(a, uint32(aD)))
	fD = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	H = fC
	bs = d9
	ci = fD
	goto a4
bc:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = H
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	aF = 0
	goto e
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bt = eg
	goto a6
a7:
	if !(uint64(H+1073741824) <= 2147483647) {
		cj = H >> 63
		ei = *(*int32)(unsafe.Add(a, _consts[11]))
		aj = ei
		A = cj ^ H - cj
		goto a8
	}
	bu = 1
	aF = base.I32_wrap_i64(H)<<(uint(bu)%32) | bu
	goto e
a9:
	bw = 1
	m.StepsLeft = b - 1
	ek = Fn4188(m, aj, 2, bw)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bw {
		goto bc
	}
	j = ek
	goto ba
bb:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx&16384 != 0 {
		goto bd
	}
	en = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(en))) = A
	if 4294967296 <= uint64(A) {
		goto be
	}
	bA = base.B2i32(base.I32_wrap_i64(A) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bA
bg:
	if H < 0 {
		goto bh
	}
bi:
	aF = j
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = A
	if base.I32_wrap_i64(A) != 0 {
		goto bj
	}
	by = 0
bk:
	if 4294967296 <= uint64(A) {
		goto bl
	}
	bz = by
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = bx&-16744449 | bz
	goto bg
bj:
	by = 32768
	goto bk
bl:
	bz = 65536
	goto bm
be:
	bA = 2
	goto bf
bh:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eo & -8193
	goto bi
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	al = c + 16
	goto P
Q:
	bD = 1
	m.StepsLeft = b - 1
	eB = Fn10848(m, E, 42, bD, al)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bD {
		q = E
		r = al
		s = ak
		C = Q
		t = D
		u = p
		v = 5
		goto a
	}
	bE = eB
	goto R
S:
	Y = aN
	bF = S
	goto T
U:
	bG = 1
	aJ = base.I32_wrap_i64(Y)<<(uint(bG)%32) | bG
	goto X
V:
	bH = 0
	eG = m.G1
	if eG == 2 {
		goto bn
	}
	I = Y
	bI = bH
	cl = 0
bo:
	eM = m.G1
	if eM == 2 {
		goto bp
	}
	bJ = bH
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	an = bI
	B = cl
bs:
	eV = m.G1
	bL = 0
	if base.B2i32(eV == bL)|base.B2i32(bJ == bL) != 0 {
		goto bt
	}
	k = an
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fa = m.G1
	if fa == 1 {
		q = K
		r = S
		s = am
		C = Y
		t = D
		u = p
		v = 6
		goto a
	}
	bR = aI
	goto W
bn:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eK)))
	fE = *(*int64)(unsafe.Add(a, uint32(aG)))
	fF = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	I = fE
	bI = eL
	cl = fF
	goto bo
bw:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = I
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aI = 0
	goto f
bp:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bJ = eS
	goto bq
br:
	if !(uint64(I+1073741824) <= 2147483647) {
		cm = I >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[11]))
		an = eU
		B = cm ^ I - cm
		goto bs
	}
	bK = 1
	aI = base.I32_wrap_i64(I)<<(uint(bK)%32) | bK
	goto f
bt:
	bM = 1
	m.StepsLeft = b - 1
	eW = Fn4188(m, an, 2, bM)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bM {
		goto bw
	}
	k = eW
	goto bu
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if bN&16384 != 0 {
		goto bx
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = B
	if 4294967296 <= uint64(B) {
		goto by
	}
	bQ = base.B2i32(base.I32_wrap_i64(B) != 0)
bz:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bQ
bA:
	if I < 0 {
		goto bB
	}
bC:
	aI = k
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = B
	if base.I32_wrap_i64(B) != 0 {
		goto bD
	}
	bO = 0
bE:
	if 4294967296 <= uint64(B) {
		goto bF
	}
	bP = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(k))) = bN&-16744449 | bP
	goto bA
bD:
	bO = 32768
	goto bE
bF:
	bP = 65536
	goto bG
by:
	bQ = 2
	goto bz
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bC
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto Z
aa:
	bS = 1
	m.StepsLeft = b - 1
	fd = Fn10848(m, K, 47, bS, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bS {
		q = K
		r = S
		s = aJ
		C = Y
		t = D
		u = p
		v = 7
		goto a
	}
	bT = fd
	goto ab
ac:
	m.G0 = c + 80
	m.StepsLeft = b
	return aK
}
func Fn8399(m *base.Module, l0 int32, l1 int32) int32 {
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
	cP = Fn5789(m, 48)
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
	cS = Fn5789(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 27864016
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
	c8 = Fn8400(m, e, P)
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
	Fn5814(m, db, int32(int64(a9)+int64(int32(12)<<(uint(an)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, Q, 24)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(am == 0)
	R = Q
	goto w
P:
	dc = *(*int32)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[66])))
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
	df = Fn5628(m, bb, 36)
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
	dl = Fn5713(m, x, 56)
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
	dp = Fn5713(m, x, be)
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
	dv = Fn5713(m, r, 4)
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
	dO = Fn5789(m, 48)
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
	dR = Fn5789(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 27864016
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
	I = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ea = Fn5789(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = 0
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
	ev = Fn12372(m, W)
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
	Fn11458(m, L, aE, aF)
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
	fp = Fn8401(m, ab, aa)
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
	fw = *(*int32)(unsafe.Add(a, _consts[58]))
	if fw != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn12707(m, z)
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
	Fn5814(m, fB, int32(int64(bW)+int64(int32(12)<<(uint(aQ)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, aP, 24)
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
	bU = *(*int32)(unsafe.Add(a, _consts[54]))
	if bU == 0 {
		goto bw
	}
	N = bU
bx:
	if N == 0 {
		ae = N
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, _consts[68]))
	if fy != 0 {
		ae = N
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(N+328)))
	m.StepsLeft = b - 1
	Fn5714(m, fz, z)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	fA = Fn5596(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5714(m, fA, z)
	a = m.M
	b = m.StepsLeft
	goto c
bw:
	m.StepsLeft = b - 1
	aN = Fn11107(m)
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
	fC = *(*int32)(unsafe.Add(a, uint32(aQ<<3)+uint32(_consts[66])))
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
	Fn12373(m, aV, cb)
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
func Fn8436(m *base.Module, l0 int32) int32 {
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
	bg = *(*int32)(unsafe.Add(a, _consts[54]))
	if bg != 0 {
		P = bg
		aB = az
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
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
	dc = *(*int32)(unsafe.Add(a, _consts[69]))
	y = dc
	goto u
v:
	m.StepsLeft = b - 1
	de = Fn8329(m, y, e)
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
	dj = *(*int32)(unsafe.Add(a, _consts[69]))
	V = dj
	goto C
D:
	m.StepsLeft = b - 1
	dl = Fn8329(m, V, e)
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
	ds = Fn5789(m, 24)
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
	bA = *(*int32)(unsafe.Add(a, _consts[18]))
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
	dZ = Fn8499(m, v, ae, bJ)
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
	d4 = Fn8339(m, v, aK)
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
	d8 = Fn8340(m, ac, v, 0)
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
	ed = Fn8499(m, v, ag, 0)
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
	bY = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bY
	f5 = *(*int64)(unsafe.Add(a, uint32(am)))
	at = 0
	m.StepsLeft = b - 1
	Fn12729(m, j+16, f5, at, 1000000000, at)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	Fn12729(m, j, f6, at, 1000, at)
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
	f9 = Fn10114(m)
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
	eR = Fn10158(m, aQ, a6, 2)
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
	Fn8327(m, ar)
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
	Fn5814(m, H, 24)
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
	ch = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = ch
	gf = *(*int64)(unsafe.Add(a, uint32(as)))
	aw = 0
	m.StepsLeft = b - 1
	Fn12729(m, k+16, gf, aw, 1000000000, aw)
	a = m.M
	b = m.StepsLeft
	gg = *(*int64)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn12729(m, k, gg, aw, 1000, aw)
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
	gj = Fn10114(m)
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
	fC = Fn10158(m, a1, bb, 2)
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
func Fn8597(m *base.Module, l0 int32, l1 int32) int32 {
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
	cI = *(*int32)(unsafe.Add(a, _consts[70]))
	Y = cI
	goto B
C:
	m.StepsLeft = b - 1
	cK = Fn7612(m, d, Y)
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
	cN = *(*int32)(unsafe.Add(a, _consts[71]))
	aa = cN
	goto F
G:
	m.StepsLeft = b - 1
	cP = Fn7612(m, d, aa)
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
	cV = *(*int32)(unsafe.Add(a, _consts[70]))
	ad = cV
	goto O
P:
	m.StepsLeft = b - 1
	cX = Fn7612(m, f, ad)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[71]))
	af = c0
	goto S
T:
	m.StepsLeft = b - 1
	c2 = Fn7612(m, f, af)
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
	J = 25178080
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
	bp = Fn7635(m, J)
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
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<3)+uint32(_consts[72]))))
	ah = do
	goto aX
aV:
	m.StepsLeft = b - 1
	dq = Fn9961(m, J)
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
	dt = Fn11028(m, r, ah, bu, bu)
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
	K = 25178080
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
	bD = Fn7635(m, K)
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
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<3)+uint32(_consts[72]))))
	aj = d2
	goto bh
bf:
	m.StepsLeft = b - 1
	d4 = Fn9961(m, K)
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
	d7 = Fn11028(m, s, aj, bI, bI)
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
	eq = Fn8604(m, d, C)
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
	ey = Fn8604(m, C, f)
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
	eH = Fn9642(m, D, f, C, O)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[70]))
	E = R
	aw = e4
	goto bz
bA:
	m.StepsLeft = b - 1
	e6 = Fn7612(m, z, aw)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[71]))
	ax = e9
	goto bD
bE:
	m.StepsLeft = b - 1
	fb = Fn7612(m, z, ax)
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
	fg = *(*int32)(unsafe.Add(a, _consts[9]))
	az = fg
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5050(m, az, 25198909, 0)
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
	fM = Fn10950(m, aA, a9, cc)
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
func Fn8711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, e, s, aq, aQ int32
	var o, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, G, ck, aR, cl, cm int32
	var cn, co, cp, aS, cq, cr, H, ar, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aT, cA, cB, aU, cC, cD, cE, cF, cG, cH, cI, aV, cJ, cK, cL, aW int32
	var cM, d, cN, cO, I, cP, cQ, cR, cS, cT, cU, aX, cV, cW, J, as int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, aY, c5, c6, aZ, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, a1, a2, dh, c, di, K, dj, dk, a3 int32
	var a4, dl, dm, L, dn, do, dp, N, dq, dr, a5, a6, a7, at, ds, O int32
	var dt, du, a8, a9, au, q, dv, dw, P, dx, dy, dz, Q, dA, dB, av int32
	var ba, aw, dC, ax, bb, v, dD, dE, bc, bd, R, dF, ay, az, be, dG int32
	var aA, bf, bg, dH, bh, bi, bj, aB, aC, bk, dI, bl, w, t, S, T int32
	var dJ, dK, U, dL, dM, dN, bm, aD, V, W, dO, dP, X, dQ, dR, dS int32
	var aE, Y, Z, dT, dU, aa, dV, dW, dX, bn, aF, ab, ac, dY, dZ, ad int32
	var d0, d1, d2, ae, af, ag, d3, bo, d4, d5, d6, d7, d8, d9, ea, bp int32
	var eb, ec, ed, ee, ef, eg, eh, bq, ei, ej, aG, ek, br, bs, el, em int32
	var en, eo, ep, eq, er, bt, es, et, eu, ev, ew, ex, ey, x, y, z int32
	var ez, bu, eA, eB, eC, eD, eE, bv, eF, eG, A, bw, eH, eI, eJ, eK int32
	var eL, eM, eN, aH, eO, ah, eP, bx, by, bz, bA, bB, aI, ai, eQ, bC int32
	var eR, eS, aJ, eT, aj, bD, eU, eV, bE, eW, bF, eX, bG, bH, bI, eY int32
	var eZ, e0, e1, e2, e3, bJ, e4, e5, e6, ak, e7, aK, e8, bK, e9, fa int32
	var fb, fc, fd, bL, fe, ff, B, bM, fg, fh, fi, fj, fk, fl, fm, aL int32
	var fn, al, fo, bN, bO, bP, bQ, bR, aM, am, fp, bS, fq, fr, aN, fs int32
	var an, bT, ft, fu, bU, fv, bV, fw, bW, bX, bY, fx, fy, fz, fA, fB int32
	var fC, bZ, fD, fE, fF, ao, fG, b0, g, p, aO, r, C, fH, D, fI int32
	var fJ, fK, fL, ap, fM, fN, fO, fP, aP, fQ, fR, fS, fT, fU, h, i int32
	var j, k, l, n, fV, fW, fX, fY, fZ, f0, E, f1, f2, f3 int32
	F = 0
	b1 = m.G1
	if b1 == 2 {
		goto w
	}
	e = l0
	s = l1
	aq = F
	aQ = F
	o = F
x:
	cb = m.G1
	if cb == 2 {
		goto y
	}
	f = F
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	G = aQ
B:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(f == aR) != 0 {
		goto C
	}
	d = G
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	I = aq
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	c = s
H:
	di = m.G1
	if di != 0 {
		goto I
	}
	K = d & 1
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	L = K
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	N = L
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	a7 = N
P:
	at = a7
i:
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	O = c & 1
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	au = O
	q = o
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	P = au
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	Q = P
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	ba = Q
Z:
	aw = ba
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
	bb = aw
	v = q
ac:
	dD = m.G1
	if dD == 0 {
		goto ad
	}
	bd = bb
	R = v
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	S = bd
	T = R
j:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	U = e
ah:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	bm = U
aj:
	aD = bm
	V = S
	W = T
k:
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	X = aD
al:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto am
	}
an:
	dS = m.G1
	if dS == 0 {
		goto ao
	}
	aE = X
	Y = V
	Z = W
l:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	aa = aE
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
	bn = aa
as:
	aF = bn
	ab = Y
	ac = Z
m:
	dY = m.G1
	if dY == 0 {
		goto at
	}
	ad = aF
au:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	d2 = m.G1
	if d2 == 0 {
		goto ax
	}
	ae = ad
	af = ab
	ag = ac
n:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
az:
	ey = m.G1
	if ey == 0 {
		goto aA
	}
	x = ae
	y = af
	z = ag
o:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	aK = d
aC:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
	b0 = c
aE:
	g = x
	p = b0
	aO = y
	r = aK
	C = z
p:
	fH = m.G1
	if fH == 0 {
		goto aF
	}
	D = aO
aG:
	fI = m.G1
	if fI == 0 {
		goto aH
	}
aI:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
f:
	fL = m.G1
	if fL == 0 {
		goto aK
	}
	ap = r
aL:
	fM = m.G1
	if fM == 0 {
		goto aM
	}
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
g:
	fP = m.G1
	if fP != 0 {
		goto aP
	}
	aP = base.B2i32(g == 0)
aQ:
	fQ = m.G1
	if fQ == 0 {
		goto aR
	}
aS:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
c:
	fU = m.G1
	if fU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = b6
	s = ca
	aq = b7
	aQ = b8
	o = b9
	goto x
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto z
A:
	cj = *(*int32)(unsafe.Add(a, _consts[73]))
	G = cj
	goto B
C:
	cl = m.G1
	if cl == 2 {
		goto aV
	}
	H = s
	ar = G
aW:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aX
	}
	aT = 0
aY:
	if base.B2i32(cs == 0)|base.B2i32(aT == 0) != 0 {
		goto aZ
	}
	aU = H
a0:
	cC = m.G1
	if cC == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G1
	if cM == 1 {
		h = e
		i = s
		j = aq
		k = G
		l = o
		n = 0
		goto a
	}
	d = aW
	goto D
aV:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	H = cq
	ar = cr
	goto aW
a2:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = H
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ar
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto q
aX:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto aY
aZ:
	m.StepsLeft = b - 1
	cA = Fn10656(m, H, ar, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto a2
	}
	aU = cA
	goto a0
a1:
	aW = aU
	goto q
E:
	cO = *(*int32)(unsafe.Add(a, _consts[74]))
	I = cO
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto a3
	}
	J = s
	as = I
a4:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto a5
	}
	aY = 0
a6:
	if base.B2i32(cX == 0)|base.B2i32(aY == 0) != 0 {
		goto a7
	}
	aZ = J
a8:
	c7 = m.G1
	if c7 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		h = e
		i = s
		j = I
		k = d
		l = o
		n = a2
		goto a
	}
	c = a1
	goto H
a3:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	J = cV
	as = cW
	goto a4
ba:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = as
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	a1 = 0
	goto r
a5:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aY = c4
	goto a6
a7:
	m.StepsLeft = b - 1
	c5 = Fn10656(m, J, as, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ba
	}
	aZ = c5
	goto a8
a9:
	a1 = aZ
	goto r
I:
	K = I
	goto J
K:
	if K != 0 {
		at = K
		goto i
	}
	dk = base.B2i32(d == 0)
	if d == 0 {
		S = dk
		T = o
		goto j
	}
	a3 = d & 2
	if a3 != 0 {
		S = a3
		T = o
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(a4&31 == 10)
	if a4&31 == 10 {
		at = dl
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, _consts[70]))
	L = dm
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn7612(m, d, L)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = e
		i = c
		j = L
		k = d
		l = o
		n = 2
		goto a
	}
	N = do
	goto N
O:
	dr = base.B2i32(N == 0)
	if N == 0 {
		aD = e
		V = dr
		W = o
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = base.B2i32(a5&31 != 10)
	if a5&31 != 10 {
		aD = e
		V = a6
		W = o
		goto k
	}
	a7 = a6
	goto P
Q:
	O = at
	goto R
S:
	if O != 0 {
		bb = O
		v = o
		goto ac
	}
	du = base.B2i32(c == 0)
	if c == 0 {
		aE = e
		Y = du
		Z = o
		goto l
	}
	a8 = c & 2
	if a8 != 0 {
		aE = e
		Y = a8
		Z = o
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a9
	q = base.B2i32(a9&31 == 10)
	goto T
U:
	if q != 0 {
		aw = au
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, _consts[70]))
	P = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn7612(m, c, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = c
		j = P
		k = d
		l = q
		n = 3
		goto a
	}
	Q = dy
	goto X
Y:
	dB = base.B2i32(Q == 0)
	if Q == 0 {
		aF = e
		ab = dB
		ac = q
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 10 {
		aF = e
		ab = av
		ac = q
		goto m
	}
	ba = av
	goto Z
ab:
	ax = aw & 8192
	if ax != 0 {
		bd = ax
		R = q
		goto ae
	}
	x = e
	y = ax
	z = q
	goto o
ad:
	dE = base.B2i32(c < 0)
	if c < 0 {
		x = e
		y = dE
		z = v
		goto o
	}
	bc = base.B2i32(c != 1)
	if c != 1 {
		g = e
		p = c
		aO = bc
		r = d
		C = v
		goto p
	}
	ae = e
	af = bc
	ag = v
	goto n
af:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&16384 == 0 {
		goto bb
	}
	aA = 1
	bf = ay & 16744448
	if bf == 0 {
		w = aA
		goto b
	}
	bg = c + 12
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dH == 0 {
		goto bc
	}
	t = 0
h:
	if t != 0 {
		ae = e
		af = t
		ag = R
		goto n
	}
	g = e
	p = c
	aO = t
	r = d
	C = R
	goto p
b:
	t = w
	goto h
s:
	w = 1
	goto b
t:
	aC = aB<<2 + bj - 4
	bk = aB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dI != 0 {
		goto be
	}
	bl = bk - 1
	if bl != 0 {
		aC = aC - 4
		bk = bl
		goto bd
	}
	goto s
bc:
	if bf == 32768 {
		w = aA
		goto b
	}
	bi = int32(uint32(ay)>>15) & 511
	if bi == 0 {
		w = aA
		goto b
	}
	bj = bg
	aB = bi
	goto t
bf:
	bh = 1
	if az != bh {
		bj = be
		aB = az
		goto t
	}
	w = bh
	goto b
bb:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if az == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	if dG == 0 {
		goto bf
	}
	t = 0
	goto h
be:
	t = 0
	goto h
ag:
	dK = *(*int32)(unsafe.Add(a, _consts[70]))
	U = dK
	goto ah
ai:
	m.StepsLeft = b - 1
	dM = Fn7612(m, d, U)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		h = U
		i = c
		j = S
		k = d
		l = T
		n = 4
		goto a
	}
	bm = dM
	goto aj
ak:
	dP = *(*int32)(unsafe.Add(a, _consts[9]))
	X = dP
	goto al
am:
	m.StepsLeft = b - 1
	Fn5050(m, X, 25218254, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = X
		i = c
		j = V
		k = d
		l = W
		n = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dU = *(*int32)(unsafe.Add(a, _consts[70]))
	aa = dU
	goto aq
ar:
	m.StepsLeft = b - 1
	dW = Fn7612(m, c, aa)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aa
		i = c
		j = Y
		k = d
		l = Z
		n = 6
		goto a
	}
	bn = dW
	goto as
at:
	dZ = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = dZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn5050(m, ad, 25218254, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = ad
		i = c
		j = ab
		k = d
		l = ac
		n = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bo = 0
	d4 = m.G1
	if d4 == 2 {
		goto bg
	}
	bp = bo
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bq = bo
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	aG = bp
bl:
	ek = m.G1
	br = 0
	if base.B2i32(ek == br)|base.B2i32(bq == br) != 0 {
		goto bm
	}
bn:
	em = m.G1
	if em == 0 {
		goto bo
	}
bp:
	ex = m.G1
	if ex == 1 {
		h = ae
		i = c
		j = af
		k = d
		l = ag
		n = 8
		goto a
	}
	goto az
bg:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bp = ea
	goto bh
bq:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bs
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bt
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bt
	goto bp
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bq = eh
	goto bj
bk:
	ej = *(*int32)(unsafe.Add(a, _consts[75]))
	aG = ej
	goto bl
bm:
	bs = 0
	m.StepsLeft = b - 1
	Fn5050(m, aG, 25341934, bs)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bu = 0
	eA = m.G1
	if eA == 2 {
		goto br
	}
	A = d
	bw = bu
bs:
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	aH = bu
bu:
	eO = m.G1
	if eO != 0 {
		goto bv
	}
	ah = base.B2i32(A&1 == 0)
bw:
	eP = m.G1
	if eP == 0 {
		goto bx
	}
	aI = A
	ai = ah
by:
	eQ = m.G1
	bC = 0
	if base.B2i32(eQ == bC)|base.B2i32(aH == bC) != 0 {
		goto bz
	}
	aJ = aI
bA:
	eT = m.G1
	if eT == 0 {
		goto bB
	}
	aj = aJ
	bD = ai
bC:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto bD
	}
	bF = aj
bE:
	eX = m.G1
	if eX == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e7 = m.G1
	if e7 == 1 {
		h = x
		i = c
		j = y
		k = d
		l = z
		n = 9
		goto a
	}
	aK = ak
	goto aC
br:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	eG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	A = eF
	bw = eG
	goto bs
u:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	ak = 0
	goto d
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aH = eN
	goto bu
bv:
	ah = bw
	goto bw
bx:
	if ah != 0 {
		aj = A
		bD = ah
		goto bC
	}
	bx = 0
	by = A >> 1
	bz = bx - by
	bA = base.B2i32(by == -1073741824)
	if bA != bx {
		aI = bA
		ai = bz
		goto by
	}
	bB = 1
	ak = bz<<(uint(bB)%32) | bB
	goto d
bz:
	m.StepsLeft = b - 1
	eR = Fn4209(m, ai)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bG = aI
		bH = ai
		bI = 0
		goto u
	}
	aJ = eR
	goto bA
bB:
	ak = aJ
	goto d
bD:
	m.StepsLeft = b - 1
	eV = Fn4260(m, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eW = m.G1
	if eW == bE {
		bG = aj
		bH = bD
		bI = bE
		goto u
	}
	bF = eV
	goto bE
bF:
	ak = bF
	goto d
aD:
	bK = 0
	e9 = m.G1
	if e9 == 2 {
		goto bG
	}
	B = c
	bM = bK
bH:
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aL = bK
bJ:
	fn = m.G1
	if fn != 0 {
		goto bK
	}
	al = base.B2i32(B&1 == 0)
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	aM = B
	am = al
bN:
	fp = m.G1
	bS = 0
	if base.B2i32(fp == bS)|base.B2i32(aL == bS) != 0 {
		goto bO
	}
	aN = aM
bP:
	fs = m.G1
	if fs == 0 {
		goto bQ
	}
	an = aN
	bT = am
bR:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aL == 1) != 0 {
		goto bS
	}
	bV = an
bT:
	fw = m.G1
	if fw == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fG = m.G1
	if fG == 1 {
		h = x
		i = c
		j = y
		k = aK
		l = z
		n = 10
		goto a
	}
	b0 = ao
	goto aE
bG:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bL)))
	ff = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	B = fe
	bM = ff
	goto bH
v:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	ao = 0
	goto e
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aL = fm
	goto bJ
bK:
	al = bM
	goto bL
bM:
	if al != 0 {
		an = B
		bT = al
		goto bR
	}
	bN = 0
	bO = B >> 1
	bP = bN - bO
	bQ = base.B2i32(bO == -1073741824)
	if bQ != bN {
		aM = bQ
		am = bP
		goto bN
	}
	bR = 1
	ao = bP<<(uint(bR)%32) | bR
	goto e
bO:
	m.StepsLeft = b - 1
	fq = Fn4209(m, am)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bW = aM
		bX = am
		bY = 0
		goto v
	}
	aN = fq
	goto bP
bQ:
	ao = aN
	goto e
bS:
	m.StepsLeft = b - 1
	fu = Fn4260(m, an)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fv = m.G1
	if fv == bU {
		bW = an
		bX = bT
		bY = bU
		goto v
	}
	bV = fu
	goto bT
bU:
	ao = bV
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	D = base.B2i32(r == 0)
	goto aG
aH:
	if D != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5620(m, g, r)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = g
		i = p
		j = D
		k = r
		l = C
		n = 11
		goto a
	}
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = p
	ap = base.B2i32(p == 0)
	goto aL
aM:
	if ap != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5620(m, g, p)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = g
		i = p
		j = D
		k = ap
		l = C
		n = 12
		goto a
	}
	goto g
aP:
	aP = p
	goto aQ
aR:
	if aP != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fR&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10574(m, g)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = g
		i = aP
		j = D
		k = ap
		l = C
		n = 13
		goto a
	}
	goto c
aU:
	m.StepsLeft = b
	return g
}
func Fn8971(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12705(m, j<<5)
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
	Fn12708(m, n)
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
	S = Fn12710(m, k, R<<1)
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
	h = Fn12705(m, P)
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
	Fn12708(m, k)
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
func Fn9338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dF = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dF) <= uint32(ae) {
		aZ = L
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, _consts[51]))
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
	d7 = Fn7639(m, q, 5, 25250488, 3377)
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
	eG = Fn4575(m, ah)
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
		eM = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ak = Fn4582(m, P)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eK != 1 {
		am = ak
		goto n
	}
	m.StepsLeft = b - 1
	eL = Fn4572(m, ak)
	a = m.M
	b = m.StepsLeft
	if eL != 0 {
		am = ak
		goto n
	}
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn5050(m, al, 25186925, 0)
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
	eS = *(*int32)(unsafe.Add(a, _consts[76]))
	a7 = eS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5050(m, a7, 25205882, O)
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
	at = (o^1)*12 + 27863280
	fl = base.B2i32(27863688 <= uint32(at))
	if 27863688 <= uint32(at) {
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
	fp = base.B2i32(uint32(au) < 27863688)
	if uint32(au) < 27863688 {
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
	fJ = Fn9605(m, aB, bp, aC)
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
	Fn9585(m, aD, aB)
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
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 27863688
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF
	fZ = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = g + 16
	aH = fZ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5050(m, aH, 25370730, aG)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	gq = Fn7592(m, gp)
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
		ac = 28506500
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
	cX = 28507996
b6:
	ac = cX
	goto d
b4:
	ac = 28506496
	goto d
b3:
	ac = 28506492
	goto d
b5:
	cX = 28506428
	goto b6
bZ:
	m.StepsLeft = b - 1
	gs = Fn10573(m, aP, bw, 4931)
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
	Fn5050(m, ab, 25203277, aS)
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
	gM = *(*int32)(unsafe.Add(a, _consts[27]))
	aT = gM
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5050(m, aT, 25257958, 0)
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
	gR = *(*int32)(unsafe.Add(a, _consts[27]))
	bK = gR
	goto au
av:
	m.StepsLeft = b - 1
	Fn5050(m, bK, 25388261, g)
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
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b3 = Fn9831(m, G, x, 40960)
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
	Fn9493(m, e)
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
	cx = Fn4575(m, e)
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
	cA = Fn4582(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = cA + 12
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cB
	goto ax
az:
	m.StepsLeft = b - 1
	Fn9477(m, e, N, 0, ar)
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
	cV = Fn4575(m, d)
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
	cY = *(*int32)(unsafe.Add(a, _consts[77]))
	if cY <= ba {
		T = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[78])))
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
	bd = *(*int32)(unsafe.Add(a, _consts[79]))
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
	c7 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn9832(m, d, d, E, c)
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
	dt = Fn9833(m, d, af, c)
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
	Fn9558(m, d, ag)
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
	dC = *(*int32)(unsafe.Add(a, _consts[76]))
	aJ = dC
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5050(m, aJ, 25205244, f)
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
func Fn9772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dg, dh, di, dj, dk, e, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, K, R, c, a0, bO, bP, ah, ai, S, T, U, V, dx int32
	var dy, dz, dA, dB, dC, dD, j, dE, bQ, bR, a1, d, dF, bS, W, dG int32
	var dH, dI, dJ, dK, X, dL, dM, dN, dO, dP, f, bT, bU, a2, a3, dQ int32
	var dR, dS, dT, dU, dV, dW, aj, dX, bV, ak, al, dY, bW, dZ, bX, d0 int32
	var d1, y, d2, am, a4, an, ao, d3, bY, bZ, ap, aq, d4, b0, d5, d6 int32
	var b1, d7, b2, a5, d8, d9, b3, ea, b4, b5, a6, a7, eb, ec, ed, ee int32
	var b6, D, ef, b7, a8, a9, ba, bb, bc, eg, eh, ei, ej, ek, el, Y int32
	var em, en, eo, ep, eq, er, b8, b9, ar, as, es, ca, et, eu, cb, ev int32
	var cc, at, ew, cd, ce, ex, ey, bd, be, ez, eA, cf, bf, k, au, bg int32
	var eB, bh, cg, E, ch, ci, F, bi, bj, bk, bl, eC, bm, G, av, eD int32
	var cj, ck, cl, bn, bo, eE, eF, eG, bp, eH, L, bq, eI, z, A, l int32
	var n, eJ, eK, eL, H, eM, eN, eO, cm, aw, cn, br, bs, ax, eP, Z int32
	var eQ, eR, eS, eT, eU, aa, eV, eW, eX, eY, eZ, g, co, cp, bt, bu int32
	var e0, e1, e2, e3, e4, e5, e6, ay, e7, cq, az, aA, e8, cr, e9, cs int32
	var fa, fb, B, fc, aB, bv, aC, aD, fd, ct, cu, aE, aF, fe, cv, ff int32
	var fg, cw, fh, cx, bw, fi, fj, cy, fk, cz, cA, bx, by, fl, fm, fn int32
	var fo, cB, I, fp, cC, bz, bA, bB, bC, bD, fq, fr, fs, ft, fu, fv int32
	var ab, fw, fx, fy, fz, fA, fB, cD, cE, aG, aH, fC, cF, fD, fE, fF int32
	var cG, aI, fG, cH, cI, fH, fI, bE, fJ, fK, bF, cJ, fL, fM, aJ, ac int32
	var aK, aL, ad, aM, aN, fN, fO, fP, bG, fQ, cK, ae, cL, cM, aO, cN int32
	var cO, cP, cQ, fR, cR, aP, bH, fS, aQ, fT, fU, fV, fW, fX, N, fY int32
	var fZ, f0, f1, f2, f3, aR, J, C, bI, cS, cT, f4, f5, f6, f7, f8 int32
	var f9, ga, bJ, gb, gc, cU, cV, O, cW, af, gd, ge, cX, gf, gg, bK int32
	var gh, cY, cZ, P, gi, aS, gj, gk, c0, gl, aT, gm, gn, aU, gp, bL int32
	var gq, c1, gr, aV, c2, gs, c3, c4, ag, gt, c5, bM, gu, c6, c7, c8 int32
	var gv, gw, gx, gy, gz, gA, Q, gB, gC, gD, c9, gE, da, aW, aX, db int32
	var dc, gF, aY, dd, bN, de, gG, df, aZ, o, p, q, r, s, t, u int32
	var v, w, x, gH, gI, gJ, gK, gL, gM, h, gN, gO, gP int32
	i = 0
	dg = m.G1
	if dg == 2 {
		goto r
	}
	K = l0
	R = l1
	c = l2
	a0 = i
	bO = i
	bP = i
	ah = i
	ai = i
	S = i
	T = i
	U = i
	V = i
s:
	dx = m.G1
	if dx == 2 {
		goto t
	}
	j = i
u:
	dE = m.G1
	if dE == 0 {
		goto v
	}
	a1 = bO
	d = bP
w:
	dF = m.G1
	bS = 0
	if base.B2i32(dF == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
y:
	eq = m.G1
	if eq == 0 {
		goto z
	}
	ar = a0
	as = a1
A:
	es = m.G1
	if as != 0 {
		goto B
	}
	ca = 1
C:
	if ca != 0 {
		goto D
	}
	at = ar
E:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	bf = at
	k = as
	au = ah
	bg = ai
G:
	eB = m.G1
	if eB == 0 {
		goto H
	}
	cg = bg
I:
	E = R
	ch = bf
	ci = au
	F = cg
	bi = S
	bj = T
	bk = U
	bl = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto K
	}
	G = ch
	av = ci
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	bo = av
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	bp = G
P:
	eH = m.G1
	if eH == 0 {
		goto Q
	}
R:
	L = bp
	bq = bo
S:
	eI = m.G1
	if eI == 0 {
		goto T
	}
	z = bi
	A = bj
	l = bk
	n = bl
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
	H = bq
W:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
Y:
	eO = m.G1
	if eO == 0 {
		goto Z
	}
	br = E
	bs = L
	ax = F
aa:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
ac:
	fA = m.G1
	if fA == 0 {
		goto ad
	}
	aG = br
	aH = bs
ae:
	fC = m.G1
	if aG != 0 {
		goto af
	}
	cF = 1
ag:
	if cF != 0 {
		goto ah
	}
	aI = aH
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aJ = aG
	ac = aI
	aK = k
	aL = H
	ad = ax
	aM = z
	aN = A
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(j == 7) != 0 {
		goto al
	}
	bG = aJ
am:
	fQ = m.G1
	if fQ == 0 {
		aW = bG
		aX = ac
		db = aK
		dc = ad
		goto an
	}
	cK = bG
	ae = ac
	cL = aK
	cM = aL
	aO = ad
	cN = aM
	cO = aN
	cP = l
	cQ = n
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	aP = cK
	bH = cL
aq:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(j == 8) != 0 {
		goto ar
	}
	da = aP
as:
	aW = da
	aX = ae
	db = bH
	dc = aO
an:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 48
	dk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	du = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = dl
	R = dw
	c = dm
	a0 = dn
	bO = do
	bP = dp
	ah = dq
	ai = dr
	S = ds
	T = dt
	U = du
	V = dv
	goto s
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = x
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 48
	m.StepsLeft = b
	return 0
t:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	j = dD
	goto u
v:
	bQ = m.G0
	bR = bQ - 288
	m.G0 = bR
	a1 = bQ
	d = bR
	goto w
x:
	W = 0
	dG = m.G1
	if dG == 2 {
		goto au
	}
	f = c
	bT = W
	bU = W
	a2 = W
	a3 = W
av:
	dQ = m.G1
	if dQ == 2 {
		goto aw
	}
	aj = W
ax:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	ak = bT
	al = bU
az:
	dY = m.G1
	if al != 0 {
		goto aA
	}
	bW = 1
aB:
	if bW == 0 {
		D = ak
		goto b
	}
	dZ = m.G1
	bX = 0
	if base.B2i32(dZ == bX)|base.B2i32(aj == bX) != 0 {
		goto aC
	}
aD:
	d1 = m.G1
	if d1 == 0 {
		goto aE
	}
	am = ak
	a4 = al
	an = a2
	ao = a3
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ap = am
	aq = a4
aH:
	d4 = m.G1
	if aq != 0 {
		goto aI
	}
	b0 = 1
aJ:
	if b0 != 0 {
		goto aK
	}
	a5 = ap
aL:
	d8 = m.G1
	if d8 == 0 {
		goto aM
	}
	b4 = a5
	b5 = aq
aN:
	a6 = b4
	a7 = b5
aO:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aj == 2) != 0 {
		goto aP
	}
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	b6 = a6
aS:
	D = b6
b:
	ef = m.G1
	b7 = 3145728
	if base.B2i32(ef == 0)&base.B2i32(D&b7 == b7) != 0 {
		goto aT
	}
h:
	ep = m.G1
	if ep == 1 {
		o = R
		p = a0
		q = a1
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = 0
		goto a
	}
	goto y
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = dL
	bT = dP
	bU = dM
	a2 = dN
	a3 = dO
	goto av
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bc
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bb
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	goto h
aw:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aj = dW
	goto ax
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = bV
	al = base.B2i32(bV&1074288640 == 0)
	goto az
aA:
	bW = dY
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9493(m, f)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a8 = ak
		a9 = al
		ba = a2
		bb = a3
		bc = 0
		goto d
	}
	goto aD
aE:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if f == 0 {
		D = y
		goto b
	}
	if f&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	am = y
	a4 = 1
	an = d2
	ao = base.B2i32(uint32(y&532676608) < 12582912)
	goto aF
aG:
	if ao != 0 {
		a6 = am
		a7 = a4
		goto aO
	}
	bY = 127
	bZ = int32(uint32(am)>>22) & bY
	ap = bZ
	aq = base.B2i32(bZ != bY)
	goto aH
aI:
	b0 = d4
	goto aJ
aK:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aj == 1) != 0 {
		goto aU
	}
	b2 = ap
aV:
	a5 = b2
	goto aL
aU:
	m.StepsLeft = b - 1
	d6 = Fn4575(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	d7 = m.G1
	if d7 == b1 {
		a8 = ap
		a9 = aq
		ba = an
		bb = ao
		bc = b1
		goto d
	}
	b2 = d6
	goto aV
aM:
	m.StepsLeft = b - 1
	d9 = Fn4582(m, a5)
	a = m.M
	b = m.StepsLeft
	b3 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = b3
	b5 = ea
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn9477(m, f, an, 0, a7)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a8 = a6
		a9 = a7
		ba = an
		bb = ao
		bc = 2
		goto d
	}
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = ee
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(f))) = D & -3145729
	goto h
z:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = 127
	b9 = int32(uint32(er)>>22) & b8
	ar = b9
	as = base.B2i32(b9 != b8)
	goto A
B:
	ca = es
	goto C
D:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(j == 1) != 0 {
		goto aW
	}
	cc = ar
aX:
	at = cc
	goto E
aW:
	m.StepsLeft = b - 1
	eu = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ev = m.G1
	if ev == cb {
		o = R
		p = ar
		q = as
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = cb
		goto a
	}
	cc = eu
	goto aX
F:
	cd = 0
	if at < cd {
		bd = cd
		goto i
	}
	ce = at & 16777215
	ex = *(*int32)(unsafe.Add(a, _consts[77]))
	if ex <= ce {
		bd = 0
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[78])))
	bd = ey
i:
	be = c + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ez&32 != 0 {
		goto aY
	}
	cf = be
aZ:
	bf = cf
	k = be
	au = base.B2i32(K <= 0)
	bg = bd
	goto G
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = eA
	goto aZ
H:
	if au != 0 {
		cK = R
		ae = bf
		cL = k
		cM = au
		aO = bg
		cN = S
		cO = T
		cP = U
		cQ = V
		goto ao
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	cg = bh
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bm
	G = bm
	av = base.B2i32(bm == 0)
	goto L
M:
	if av != 0 {
		bn = av
		goto j
	}
	cj = G & 3
	if cj != 0 {
		bn = cj
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = base.B2i32(ck&31 == 5)
	if ck&31 == 5 {
		L = G
		bq = cl
		goto S
	}
	bn = cl
j:
	bo = bn
	goto N
O:
	m.StepsLeft = b - 1
	eF = Fn7636(m, G, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = E
		p = G
		q = k
		r = bo
		s = F
		t = bi
		u = bj
		v = bk
		w = bl
		x = 2
		goto a
	}
	bp = eF
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bp
	goto R
T:
	z = d + 12
	A = d + 8
	l = base.B2i32(F == 0)
	n = d + 16
	goto U
V:
	m.StepsLeft = b - 1
	eK = Fn4612(m, c, L)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		o = E
		p = L
		q = k
		r = bq
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	H = eK
	goto W
X:
	m.StepsLeft = b - 1
	Fn9845(m, L, n, l, z, A, H)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = E
		p = L
		q = k
		r = H
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto Y
Z:
	cm = E + 4
	aw = F + 1
	cn = base.B2i32(aw != K)
	if aw != K {
		E = cm
		ch = cn
		ci = H
		F = aw
		bi = z
		bj = A
		bk = l
		bl = n
		goto J
	}
	br = cm
	bs = cn
	ax = aw
	goto aa
ab:
	Z = 0
	eQ = m.G1
	if eQ == 2 {
		goto a0
	}
	g = c
	co = Z
	cp = Z
	bt = Z
	bu = Z
a1:
	e0 = m.G1
	if e0 == 2 {
		goto a2
	}
	ay = Z
a3:
	e7 = m.G1
	if e7 == 0 {
		goto a4
	}
	az = co
	aA = cp
a5:
	e8 = m.G1
	if aA != 0 {
		goto a6
	}
	cr = 1
a7:
	if cr == 0 {
		I = az
		goto c
	}
	e9 = m.G1
	cs = 0
	if base.B2i32(e9 == cs)|base.B2i32(ay == cs) != 0 {
		goto a8
	}
a9:
	fb = m.G1
	if fb == 0 {
		goto ba
	}
	aB = az
	bv = aA
	aC = bt
	aD = bu
bb:
	fd = m.G1
	if fd == 0 {
		goto bc
	}
	aE = aB
	aF = bv
bd:
	fe = m.G1
	if aF != 0 {
		goto be
	}
	cv = 1
bf:
	if cv != 0 {
		goto bg
	}
	bw = aE
bh:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	cz = bw
	cA = aF
bj:
	bx = cz
	by = cA
bk:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(ay == 2) != 0 {
		goto bl
	}
bm:
	fn = m.G1
	if fn == 0 {
		goto bn
	}
	cB = bx
bo:
	I = cB
c:
	fp = m.G1
	cC = 3145728
	if base.B2i32(fp == 0)&base.B2i32(I&cC == cC) != 0 {
		goto bp
	}
k:
	fz = m.G1
	if fz == 1 {
		o = br
		p = bs
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto ac
a0:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = eV
	co = eZ
	cp = eW
	bt = eX
	bu = eY
	goto a1
e:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bD
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bC
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto k
a2:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ay = e6
	goto a3
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	az = cq
	aA = base.B2i32(cq&1074288640 == 0)
	goto a5
a6:
	cr = e8
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn9493(m, g)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bz = az
		bA = aA
		bB = bt
		bC = bu
		bD = 0
		goto e
	}
	goto a9
ba:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if g == 0 {
		I = B
		goto c
	}
	if g&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aB = B
	bv = 1
	aC = fc
	aD = base.B2i32(uint32(B&532676608) < 12582912)
	goto bb
bc:
	if aD != 0 {
		bx = aB
		by = bv
		goto bk
	}
	ct = 127
	cu = int32(uint32(aB)>>22) & ct
	aE = cu
	aF = base.B2i32(cu != ct)
	goto bd
be:
	cv = fe
	goto bf
bg:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ay == 1) != 0 {
		goto bq
	}
	cx = aE
br:
	bw = cx
	goto bh
bq:
	m.StepsLeft = b - 1
	fg = Fn4575(m, g)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fh = m.G1
	if fh == cw {
		bz = aE
		bA = aF
		bB = aC
		bC = aD
		bD = cw
		goto e
	}
	cx = fg
	goto br
bi:
	m.StepsLeft = b - 1
	fj = Fn4582(m, bw)
	a = m.M
	b = m.StepsLeft
	cy = fj + 12
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = fk
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn9477(m, g, aC, 0, by)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bz = bx
		bA = by
		bB = aC
		bC = aD
		bD = 2
		goto e
	}
	goto bm
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = fo
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(g))) = I & -3145729
	goto k
ad:
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = 127
	cE = int32(uint32(fB)>>22) & cD
	aG = base.B2i32(cE != cD)
	aH = cE
	goto ae
af:
	cF = fC
	goto ag
ah:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 6) != 0 {
		goto bs
	}
	cG = aH
bt:
	aI = cG
	goto ai
bs:
	m.StepsLeft = b - 1
	fE = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = aG
		p = aH
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cG = fE
	goto bt
aj:
	cH = 0
	if aI < cH {
		bE = cH
		goto l
	}
	cI = aI & 16777215
	fH = *(*int32)(unsafe.Add(a, _consts[77]))
	if fH <= cI {
		bE = 0
		goto l
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[78])))
	bE = fI
l:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fJ&32 != 0 {
		goto bu
	}
	bF = k
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = fM
	ac = bF
	aK = cJ
	aL = fL
	ad = bE
	aM = bF + cJ
	aN = d + 16
	goto ak
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = fK
	goto bv
al:
	m.StepsLeft = b - 1
	fO = Fn9846(m, ac, aM, ad, aN, aL, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		o = aJ
		p = ac
		q = aK
		r = aL
		s = ad
		t = aM
		u = aN
		v = l
		w = n
		x = 7
		goto a
	}
	bG = fO
	goto am
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = cR + ae
	bH = cR
	goto aq
ar:
	aQ = 0
	fT = m.G1
	if fT == 2 {
		goto bw
	}
	aR = c
	J = ae
	C = aP
	bI = aO
	cS = aQ
	cT = aQ
bx:
	f4 = m.G1
	if f4 == 2 {
		goto by
	}
	bJ = aQ
bz:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
	O = cS
	cW = aQ
	af = cT
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
bD:
	ge = m.G1
	cX = 0
	if base.B2i32(ge == cX)|base.B2i32(bJ == cX) != 0 {
		goto bE
	}
	bK = aR
bF:
	gh = m.G1
	if gh == 0 {
		goto bG
	}
	cY = O
bH:
	cZ = bK
	P = cY
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi != 0 {
		goto bJ
	}
	aS = af + 12
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bJ == 1) != 0 {
		goto bL
	}
	aT = aS
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bL = P
bO:
	gq = m.G1
	if gq == 0 {
		ag = bL
		goto f
	}
	c1 = bL
bP:
	gr = m.G1
	if gr == 0 {
		goto bQ
	}
	c4 = c1
bR:
	ag = c4
f:
	gt = m.G1
	if gt != 0 {
		goto bS
	}
	c5 = ag - J
bT:
	bM = c5
m:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gE = m.G1
	if gE == 1 {
		o = aP
		p = ae
		q = bH
		r = cM
		s = aO
		t = cN
		u = cO
		v = cP
		w = cQ
		x = 8
		goto a
	}
	da = c9
	goto as
bw:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 24
	fX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aR = fY
	J = fZ
	C = f0
	bI = f1
	cS = f2
	cT = f3
	goto bx
o:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = af
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 24
	c9 = 0
	goto n
by:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bJ = ga
	goto bz
bA:
	gc = m.G0
	cU = gc - 16
	m.G0 = cU
	cV = 0
	O = cV
	cW = base.B2i32(J == cV)
	af = cU
	goto bB
bC:
	if cW != 0 {
		bM = O
		goto m
	}
	if uint32(C) <= uint32(J) {
		bM = O
		goto m
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	gf = Fn9578(m, aR)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		c6 = aR
		c7 = O
		c8 = 0
		goto o
	}
	bK = gf
	goto bF
bG:
	if bK != 0 {
		c1 = O
		goto bP
	}
	cY = J
	goto bH
bJ:
	aS = cZ
	goto bK
bL:
	m.StepsLeft = b - 1
	gk = Fn4621(m, P, C, aS, bI)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gl = m.G1
	if gl == c0 {
		c6 = aS
		c7 = P
		c8 = c0
		goto o
	}
	aT = gk
	goto bM
bN:
	if uint32(aT-9) < 5 {
		goto p
	}
	if aT == 0 {
		goto p
	}
	if aT != 32 {
		ag = P
		goto f
	}
p:
	gn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = P + gn
	gp = base.B2i32(uint32(aU) < uint32(C))
	if uint32(aU) < uint32(C) {
		cZ = gp
		P = aU
		goto bI
	}
	bL = aU
	goto bO
bQ:
	aV = J
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if c2 != 0 {
		goto bW
	}
bX:
	c3 = aV + 1
	if c3 != C {
		aV = c3
		goto bV
	}
	c4 = C
	goto bR
bW:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[81]))))
	if gs == 0 {
		ag = aV
		goto f
	}
	goto bX
bS:
	c5 = ag
	goto bT
bU:
	m.G0 = af + 16
	c9 = bM
	goto n
at:
	if aW <= 0 {
		goto bY
	}
	aY = db - aW
	if aY != 0 {
		goto bZ
	}
b0:
	dd = 12
	*(*int32)(unsafe.Add(a, uint32(c+dd))) = aY
	bN = *(*int32)(unsafe.Add(a, uint32(dc+dd)))
	de = aX + aY
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(gG)
	if bN < 2 {
		goto q
	}
	if bN == 0 {
		goto q
	}
	base.MemoryFill(m, de, int32(0), bN)
q:
	if K <= 0 {
		aZ = c
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if df&3145728 == 1048576 {
		aZ = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = df & -3145729
	aZ = c
g:
	m.G0 = d + 288
	m.StepsLeft = b
	return aZ
bY:
	aZ = 2
	goto g
bZ:
	base.MemoryCopy(m, aX, aW+aX, aY)
	goto b0
}
func Fn10521(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cu, cv, cw, cx, cy, z, cz, cA, cB, cC, cD, cE, p, F, a7 int32
	var G, H, e, cF, cG, cH, cI, cJ, cK, cL, f, cM, A, cN, cO, a8 int32
	var a9, B, ay, C, cP, I, ba, az, aA, aB, cQ, bb, cR, cS, bc, q int32
	var cT, bd, cU, J, be, d, aC, cV, bf, cW, cX, cY, cZ, c0, bg, c1 int32
	var c2, Z, bh, c3, c4, c5, c6, c7, c8, c9, bi, da, db, aD, dc, bj int32
	var dd, de, bk, df, dg, dh, di, dj, dk, dl, bl, dm, dn, do, bm, bn int32
	var dp, c, dq, bo, dr, s, t, ds, dt, du, dv, dw, dx, dy, dz, bp int32
	var bq, br, bs, aE, dA, aF, dB, dC, dD, dE, dF, aG, dG, dH, dI, K int32
	var bt, bu, dJ, dK, dL, dM, dN, dO, dP, bv, dQ, bw, dR, aa, ab, dS int32
	var bx, aH, dT, dU, u, dV, aI, by, dW, bz, bA, dX, dY, dZ, d0, d1 int32
	var d2, aJ, d3, d4, d5, bB, d6, bC, r, o, d7, d8, d9, bD, ea, eb int32
	var bE, L, N, ec, bF, ed, ac, ee, ef, eg, eh, ei, ad, ej, ek, el int32
	var em, ae, aK, aL, aM, en, eo, ep, eq, er, es, et, aN, eu, ev, af int32
	var ew, bG, bH, ex, ey, O, ez, eA, eB, eC, aO, aP, aQ, eD, eE, bI int32
	var eF, bJ, eG, bK, bL, bM, bN, bO, eH, eI, eJ, eK, eL, eM, ag, eN int32
	var eO, eP, bP, eQ, ah, eR, bQ, eS, bR, eT, bS, P, Q, eU, bT, eV int32
	var ai, eW, eX, eY, eZ, e0, aj, e1, e2, e3, e4, ak, aR, aS, aT, e5 int32
	var e6, e7, e8, e9, fa, fb, aU, fc, fd, al, fe, bU, bV, ff, fg, R int32
	var fh, fi, fj, fk, aV, aW, aX, fl, fm, bW, fn, bX, fo, bY, bZ, b0 int32
	var b1, b2, fp, fq, fr, fs, ft, fu, am, fv, fw, fx, b3, fy, an, fz int32
	var fA, b4, fB, b5, b6, S, v, ao, fC, b7, fD, w, x, fE, aY, fF int32
	var fG, fH, fI, fJ, ap, fK, fL, fM, fN, aq, aZ, b8, b9, fO, fP, fQ int32
	var fR, fS, fT, fU, ca, fV, fW, fX, a0, a1, fY, cb, fZ, f0, cc, f1 int32
	var f2, f3, f4, f5, f6, f7, ar, f8, f9, ga, cd, gb, as, gc, gd, ge int32
	var gf, gg, gh, at, T, gi, a2, gj, gk, gl, gm, gn, au, gp, gq, gr int32
	var gs, av, a3, ce, cf, gt, gu, gv, gw, gx, gy, gz, cg, gA, gB, gC int32
	var a4, a5, gD, ch, gE, gF, ci, gG, gH, gI, gJ, gK, gL, gM, aw, gN int32
	var gO, gP, cj, gQ, ax, gR, gS, ck, cl, cm, cn, gT, D, U, V, W int32
	var X, Y, gU, gV, gW, co, cp, cq, cr, cs, ct, gX, gY, a6, gZ, g0 int32
	var g1, g, h, i, j, k, l, n, g2, g3, g4, g5, g6, g7, E, g8 int32
	var g9, ha int32
	y = 0
	cu = m.G1
	if cu == 2 {
		goto l
	}
	p = l0
	F = y
	a7 = y
	G = y
	H = y
	e = y
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	f = y
o:
	cM = m.G1
	if cM != 0 {
		goto p
	}
	A = base.B2i32(p == 0)
q:
	cN = m.G1
	if cN == 0 {
		goto r
	}
	B = F
	ay = A
	C = G
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	aA = ay
	aB = H
u:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(f == bb) != 0 {
		goto v
	}
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	bc = aA
	q = aB
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	d = p
	aC = bc
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = aC
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	s = B
	t = C
E:
	ds = m.G1
	if ds == 0 {
		goto F
	}
	aE = s
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bC = t
I:
	r = aE
	o = bC
b:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	L = r
	N = o
O:
	ec = m.G1
	if L != 0 {
		goto P
	}
	bF = 1
Q:
	if bF != 0 {
		goto R
	}
	bR = L
S:
	eT = m.G1
	if eT == 0 {
		goto T
	}
	P = bR
	Q = N
U:
	eU = m.G1
	if P != 0 {
		goto V
	}
	bT = 1
W:
	if bT != 0 {
		goto X
	}
	b4 = P
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	S = b4
	v = Q
	ao = q
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	w = ao
	x = e
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
	as = S
ae:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
ag:
	ge = m.G1
	if ge == 0 {
		goto ah
	}
	at = d
	T = as
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	ax = at
ak:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 12) != 0 {
		goto al
	}
am:
	ck = ax
	cl = T
	cm = w
	cn = x
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	D = ck
	U = cl
	V = c
	W = v
	X = cm
	Y = cn
c:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	co = D
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
as:
	gX = m.G1
	if gX == 0 {
		goto at
	}
	a6 = co
au:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
aw:
	g1 = m.G1
	if g1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = cz
	F = cE
	a7 = cB
	G = cA
	H = cC
	e = cD
	goto m
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = n
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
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
	f = cL
	goto o
p:
	A = a7
	goto q
r:
	if A != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	if p&3 != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&31 != 12 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	a9 = a8 & -2
	B = a9
	ay = a9
	C = a8
	goto s
t:
	I = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = base.B2i32(I == 27869232)
	if I == 27869232 {
		bc = I
		q = ba
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if az != 0 {
		I = az
		goto ay
	}
	aA = az
	aB = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn5090(m, B, 27869232)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = p
		h = B
		i = aA
		j = C
		k = aB
		l = e
		n = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bd = p + 20
	if C&1 == 0 {
		goto az
	}
	J = bd
aA:
	be = base.B2i32(J == 0)
	if J == 0 {
		co = J
		cp = B
		cq = be
		cr = C
		cs = q
		ct = e
		goto as
	}
	d = J
	aC = be
	goto A
az:
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = cU
	goto aA
B:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	Z = 5
	bh = bf
aC:
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	bi = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	aD = bh
aG:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(bi == bj) != 0 {
		goto aH
	}
	bk = Z
aI:
	df = m.G1
	if df == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = 1
	dp = m.G1
	if dp == bn {
		g = d
		h = B
		i = aC
		j = C
		k = q
		l = e
		n = bn
		goto a
	}
	c = bm
	goto C
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = c1
	bh = c2
	goto aC
aK:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aD
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bm = 0
	goto d
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bi = c9
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, _consts[43]))
	aD = db
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn3978(m, aD, Z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aK
	}
	bk = dd
	goto aI
aJ:
	bm = bk
	goto d
D:
	bo = d + 72
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	s = bo
	t = dr
	goto E
F:
	switch t {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	default:
	}
	bp = 0
	bq = base.B2i32(t+1073741824 < bp)
	if bq == bp {
		goto aS
	}
	aE = bq
	goto G
aQ:
	dz = *(*int32)(unsafe.Add(a, _consts[82]))
	r = s
	o = dz
	goto b
aP:
	dy = *(*int32)(unsafe.Add(a, _consts[83]))
	r = s
	o = dy
	goto b
aO:
	dx = *(*int32)(unsafe.Add(a, _consts[84]))
	r = s
	o = dx
	goto b
aN:
	dw = *(*int32)(unsafe.Add(a, _consts[85]))
	r = s
	o = dw
	goto b
aM:
	dv = *(*int32)(unsafe.Add(a, _consts[86]))
	r = s
	o = dv
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, _consts[87]))
	r = s
	o = du
	goto b
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[88]))
	r = s
	o = dt
	goto b
aS:
	br = 1
	bs = t << (uint(br) % 32)
	r = bs
	o = bs | br
	goto b
H:
	aF = 0
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	K = t
	bt = aF
	bu = aF
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	bv = aF
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	aa = bt
	ab = bu
aY:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(bv == bx) != 0 {
		goto aZ
	}
	u = aa
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = aE
		i = c
		j = t
		k = q
		l = e
		n = 2
		goto a
	}
	bC = bB
	goto I
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dG
	bt = dH
	bu = dI
	goto aU
a2:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ab
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bB = 0
	goto e
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bv = dP
	goto aW
aX:
	bw = K >> 31
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = dR
	ab = bw ^ K - bw
	goto aY
aZ:
	aH = 1
	m.StepsLeft = b - 1
	dT = Fn4188(m, aa, aH, aH)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == aH {
		goto a2
	}
	u = dT
	goto a0
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI&16384 != 0 {
		goto a3
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ab
	bz = aI
	bA = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bA
	if K < 0 {
		goto a5
	}
a6:
	bB = u
	goto e
a3:
	by = aI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	bz = by
	bA = ab
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(u))) = bz & -8193
	goto a6
J:
	m.StepsLeft = b - 1
	Fn3995(m, c, 0, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = 3
		goto a
	}
	goto K
L:
	bD = 4
	m.StepsLeft = b - 1
	Fn3995(m, c, bD, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = bD
		goto a
	}
	goto M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(d+80)))
	L = base.B2i32(bE == 0)
	N = bE
	goto O
P:
	bF = ec
	goto Q
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 5) != 0 {
		goto a7
	}
	ah = L
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
ba:
	bR = ah
	goto S
a7:
	ac = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	ae = N
	aK = ac
	aL = ac
	aM = ac
bc:
	en = m.G1
	if en == 2 {
		goto bd
	}
	aN = ac
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	af = ae
bg:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aN == bG) != 0 {
		goto bh
	}
bi:
	ey = m.G1
	if ey == 0 {
		goto bj
	}
	O = af
bk:
	ez = m.G1
	if ez == 0 {
		goto bl
	}
	aO = aK
	aP = aL
	aQ = aM
bm:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aN == 1) != 0 {
		goto bn
	}
	bJ = O
bo:
	eG = m.G1
	if eG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		g = d
		h = L
		i = c
		j = N
		k = q
		l = e
		n = 5
		goto a
	}
	ah = bP
	goto a8
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ej
	aK = em
	aL = ek
	aM = el
	goto bc
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bO
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bP = 0
	goto f
bd:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aN = et
	goto be
bf:
	if ae != 0 {
		O = ae
		goto bk
	}
	ev = *(*int32)(unsafe.Add(a, _consts[27]))
	af = ev
	goto bg
bh:
	bH = 0
	m.StepsLeft = b - 1
	Fn5050(m, af, 25235114, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = af
		bL = aK
		bM = aL
		bN = aM
		bO = bH
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eA = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	eB = Fn12691(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eC = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	aO = eB
	aP = eC
	aQ = eA
	goto bm
bn:
	m.StepsLeft = b - 1
	eE = Fn9487(m, aQ, O, aO, aP)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eF = m.G1
	if eF == bI {
		bK = O
		bL = aO
		bM = aP
		bN = aQ
		bO = bI
		goto g
	}
	bJ = eE
	goto bo
bp:
	bP = bJ
	goto f
a9:
	bQ = 1
	m.StepsLeft = b - 1
	Fn3995(m, c, bQ, ah)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bQ {
		g = d
		h = ah
		i = c
		j = N
		k = q
		l = e
		n = 6
		goto a
	}
	goto ba
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d+84)))
	P = base.B2i32(bS == 0)
	Q = bS
	goto U
V:
	bT = eU
	goto W
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 7) != 0 {
		goto bq
	}
	an = P
br:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 8) != 0 {
		goto bs
	}
bt:
	b4 = an
	goto Y
bq:
	ai = 0
	eW = m.G1
	if eW == 2 {
		goto bu
	}
	ak = Q
	aR = ai
	aS = ai
	aT = ai
bv:
	e5 = m.G1
	if e5 == 2 {
		goto bw
	}
	aU = ai
bx:
	fc = m.G1
	if fc == 0 {
		goto by
	}
	al = ak
bz:
	fe = m.G1
	bU = 0
	if base.B2i32(fe == bU)|base.B2i32(aU == bU) != 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	R = al
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
	aV = aR
	aW = aS
	aX = aT
bF:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aU == 1) != 0 {
		goto bG
	}
	bX = R
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fy = m.G1
	if fy == 1 {
		g = d
		h = P
		i = c
		j = Q
		k = q
		l = e
		n = 7
		goto a
	}
	an = b3
	goto br
bu:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = e1
	aR = e4
	aS = e2
	aT = e3
	goto bv
i:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bZ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	b3 = 0
	goto h
bw:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aU = fb
	goto bx
by:
	if ak != 0 {
		R = ak
		goto bD
	}
	fd = *(*int32)(unsafe.Add(a, _consts[27]))
	al = fd
	goto bz
bA:
	bV = 0
	m.StepsLeft = b - 1
	Fn5050(m, al, 25235114, bV)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bY = al
		bZ = aR
		b0 = aS
		b1 = aT
		b2 = bV
		goto i
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fi = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	fj = Fn12691(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fk = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	aV = fj
	aW = fk
	aX = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	fm = Fn9487(m, aX, R, aV, aW)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fn = m.G1
	if fn == bW {
		bY = R
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = bW
		goto i
	}
	bX = fm
	goto bH
bI:
	b3 = bX
	goto h
bs:
	m.StepsLeft = b - 1
	Fn3995(m, c, 2, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = d
		h = an
		i = c
		j = Q
		k = q
		l = e
		n = 8
		goto a
	}
	goto bt
Z:
	b5 = d + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	v = b5
	ao = base.B2i32(b6 == 0)
	goto aa
ab:
	if ao != 0 {
		ck = d
		cl = S
		cm = ao
		cn = e
		goto an
	}
	b7 = d + 92
	fD = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = b7
	x = fD
	goto ac
ad:
	aY = 0
	fF = m.G1
	if fF == 2 {
		goto bJ
	}
	aq = S
	aZ = x
	b8 = aY
	b9 = aY
bK:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	ca = aY
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	a0 = b8
	a1 = b9
bO:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(ca == cb) != 0 {
		goto bP
	}
	cc = aq
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
		g = d
		h = S
		i = c
		j = v
		k = w
		l = x
		n = 9
		goto a
	}
	as = cd
	goto ae
bJ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	fL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fK
	aZ = fL
	b8 = fN
	b9 = fM
	goto bK
bS:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	cd = 0
	goto j
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	fX = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	a0 = fW
	a1 = fX
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn9487(m, a0, aq, aZ, a1)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bS
	}
	cc = fZ
	goto bQ
bR:
	cd = cc
	goto j
af:
	m.StepsLeft = b - 1
	Fn3995(m, c, 3, as)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = d
		h = as
		i = c
		j = v
		k = w
		l = x
		n = 10
		goto a
	}
	goto ag
ah:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+96)))
	at = gh
	T = gf + gg
	goto ai
aj:
	a2 = 0
	gj = m.G1
	if gj == 2 {
		goto bT
	}
	av = T
	a3 = at
	ce = a2
	cf = a2
bU:
	gt = m.G1
	if gt == 2 {
		goto bV
	}
	cg = a2
bW:
	gA = m.G1
	if gA == 0 {
		goto bX
	}
	a4 = ce
	a5 = cf
bY:
	gD = m.G1
	ch = 0
	if base.B2i32(gD == ch)|base.B2i32(cg == ch) != 0 {
		goto bZ
	}
	ci = av
b0:
	gG = m.G1
	if gG == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gQ = m.G1
	if gQ == 1 {
		g = at
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 11
		goto a
	}
	ax = cj
	goto ak
bT:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	gq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gp
	a3 = gq
	ce = gs
	cf = gr
	goto bU
b2:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a4
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 16
	cj = 0
	goto k
bV:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cg = gz
	goto bW
bX:
	gB = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	gC = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	a4 = gB
	a5 = gC
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn9487(m, a4, av, a3, a5)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b2
	}
	ci = gE
	goto b0
b1:
	cj = ci
	goto k
al:
	m.StepsLeft = b - 1
	Fn3995(m, c, 4, ax)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		g = ax
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 12
		goto a
	}
	goto am
ao:
	m.StepsLeft = b
	return c
ap:
	m.StepsLeft = b - 1
	Fn5091(m, D, 25172602)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		g = D
		h = U
		i = V
		j = W
		k = X
		l = Y
		n = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = gY
	goto au
av:
	m.StepsLeft = b - 1
	Fn5050(m, a6, 25215199, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		g = a6
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = 14
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10617(m *base.Module, l0 int32, l1 int32) int32 {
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
	dK = Fn9983(m, ad)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn11450(m, ag)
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
	ec = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	ed = Fn10002(m, ec, ae, t+12)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[54]))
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
	eg = Fn8343(m)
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
	ei = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn11454(m, t+8)
	a = m.M
	b = m.StepsLeft
	goto aT
aM:
	m.StepsLeft = b - 1
	Fn10592(m, ae)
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
	Fn5814(m, Q, 16)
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
	eE = Fn3980(m, cB, am)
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
	e0 = Fn10814(m, at, bp, bq)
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
	Fn5224(m, bs)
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
	fy = Fn9670(m, ay)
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
	aC = 25386357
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
	f7 = Fn9379(m, aC, aD)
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
	ga = *(*int32)(unsafe.Add(a, _consts[89]))
	aF = S + 8
	aG = ga
	goto bq
br:
	m.StepsLeft = b - 1
	gc = Fn7627(m, 2, aF, aG)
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
	Fn5224(m, bx)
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
	gJ = Fn9671(m, aM)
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
	aQ = 25386357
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
	hi = Fn9379(m, aQ, aR)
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
	hl = Fn5073(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hl
	hm = *(*int32)(unsafe.Add(a, _consts[89]))
	aT = T + 8
	aU = hm
	goto bO
bP:
	m.StepsLeft = b - 1
	ho = Fn7627(m, 2, aT, aU)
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
	Fn5224(m, bF)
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
	hY = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	hZ = Fn5769(m, 24)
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
	h2 = Fn5616(m, V, 8199, 24)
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
	c5 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = c5
	a3 = c5
	goto b6
b7:
	m.StepsLeft = b - 1
	h7 = Fn5615(m, a3, a2, 7, 24)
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
	ib = Fn5713(m, 0, 4)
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
	iw = Fn3998(m, B, a4)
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
	Fn5814(m, aa, 16)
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
func Fn10763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cQ, cR, cS, cT, cU, g, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, e, c, z, ae, af, bK, L, bL, N, O, c5, c6, c7, c8, c9 int32
	var da, db, i, dc, dd, ag, ah, A, de, bM, df, dg, aY, dh, aZ, a0 int32
	var a1, a2, ai, di, dj, bN, dk, aj, dl, dm, ak, bO, d, bP, al, P int32
	var am, F, dn, an, do, dp, dq, a3, dr, ds, a4, dt, ao, Q, du, a5 int32
	var a6, bQ, bR, a7, G, dv, a8, dw, dx, dy, dz, dA, bS, dB, dC, bT int32
	var bU, dD, dE, dF, dG, dH, dI, dJ, bV, dK, dL, bW, dM, ap, aq, dN int32
	var dO, bX, ar, dP, bY, dQ, dR, bZ, a9, dS, dT, dU, dV, dW, dX, dY int32
	var b0, dZ, d0, d1, b1, d2, l, d3, d4, b2, d5, b3, H, as, d6, at int32
	var d7, d8, R, au, S, d9, ea, eb, av, ec, b4, ed, b5, b6, I, aw int32
	var ax, ay, b7, ee, b8, az, aA, aB, aC, aD, ef, ba, b9, ca, bb, f int32
	var T, U, V, eg, W, eh, ei, ej, aE, B, ek, aF, el, em, en, eo int32
	var ep, X, eq, er, es, et, eu, j, k, cb, cc, cd, ev, ew, ex, ey int32
	var ez, eA, eB, aG, eC, eD, ce, C, bc, eE, eF, eG, bd, eH, eI, be int32
	var eJ, eK, eL, aH, bf, bg, eM, cf, eN, eO, aI, eP, eQ, aJ, eR, eS int32
	var cg, eT, bh, eU, eV, eW, eX, eY, bi, bj, bk, eZ, e0, e1, e2, e3 int32
	var e4, Y, e5, e6, e7, e8, e9, fa, fb, D, fc, ch, fd, bl, bm, ci int32
	var cj, ck, fe, cl, cm, aK, bn, ff, fg, cn, aL, fh, fi, fj, fk, fl int32
	var fm, bo, fn, fo, fp, aM, bp, bq, fq, fr, fs, ft, fu, fv, fw, br int32
	var fx, co, fy, fz, bs, fA, cp, fB, fC, cq, cr, fD, fE, fF, fG, fH int32
	var fI, bt, fJ, fK, fL, fM, fN, cs, bu, bv, bw, fO, fP, bx, ct, cu int32
	var fQ, fR, cv, cw, cx, by, aN, aO, aP, fS, bz, fT, fU, fV, fW, fX int32
	var Z, fY, fZ, f0, f1, f2, aQ, aR, aS, cy, cz, f3, f4, f5, f6, f7 int32
	var f8, f9, bA, ga, gb, aT, E, aU, gc, cA, gd, ge, bB, gf, gg, gh int32
	var cB, cC, bC, bD, gi, cD, gj, gk, gl, cE, cF, cG, cH, gm, gn, gp int32
	var gq, gr, gs, aa, gt, gu, gv, gw, aV, ab, aW, ac, gx, cI, bE, J int32
	var gy, gz, gA, gB, bF, bG, cJ, cK, gC, gD, gE, gF, bH, cL, cM, gG int32
	var gH, cN, gI, gJ, gK, gL, n, o, p, q, r, s, t, u, v, gM int32
	var gN, gO, gP, gQ, gR, h, gS, gT, gU int32
	var gV, w, K, ad, cO, bI, aX, bJ, gW, cP, x int64
	_ = gJ
	y = 0
	cQ = m.G1
	if cQ == 2 {
		goto u
	}
	e = l0
	c = l1
	z = l2
	ae = y
	af = y
	bK = y
	L = y
	bL = y
	N = y
	O = y
	w = 0
v:
	c5 = m.G1
	if c5 == 2 {
		goto w
	}
	i = y
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	ah = bK
	A = bL
z:
	de = m.G1
	bM = 0
	if base.B2i32(de == bM)|base.B2i32(i == bM) != 0 {
		goto A
	}
	aY = ah
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	a2 = ae
	ai = aY
D:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	aj = a2
F:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto G
	}
	ak = base.B2i32(aj == 0)
H:
	if ak != 0 {
		goto I
	}
	bO = 1
J:
	if bO != 0 {
		goto K
	}
	ca = aj
	bb = ak
	f = ai
	T = L
	U = N
	V = O
L:
	eg = m.G1
	if eg != 0 {
		goto M
	}
	W = base.B2i32(f == 0)
N:
	eh = m.G1
	if eh == 0 {
		goto O
	}
	aE = e
	B = bb
P:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
	aK = aE
	bn = B
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	aL = c
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	fN = m.G1
	if fN == 0 {
		goto Y
	}
	cs = aK
	bu = aL
	bv = W
	bw = bn
	ad = w
Z:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	cx = cs
ab:
	by = cx
	aN = bu
	aO = bv
	aP = bw
	bI = ad
ac:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(i == 7) != 0 {
		goto ad
	}
ae:
	aV = by
	ab = aN
	aW = aO
	ac = aP
	aX = bI
c:
	gx = m.G1
	if gx == 0 {
		goto af
	}
	bE = aV
	J = aW
ag:
	gy = m.G1
	if gy == 0 {
		goto ah
	}
	cP = aX
ai:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(i == 8) != 0 {
		goto aj
	}
b:
	gL = m.G1
	if gL == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 48
	cU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	gV = *(*int64)(unsafe.Add(a, uint32(g)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = cV
	c = c4
	z = cW
	ae = cX
	af = cY
	bK = cZ
	L = c1
	bL = c0
	N = c2
	O = c3
	w = gV
	goto v
a:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = v
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = x
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 48
	m.StepsLeft = b
	return 0
w:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	i = db
	goto x
y:
	dd = m.G0
	ag = dd - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 10
	ah = ag + 8
	A = ag
	goto z
A:
	m.StepsLeft = b - 1
	df = Fn10758(m, e, c, ah)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		n = e
		o = c
		p = ae
		q = af
		r = ah
		s = L
		t = N
		u = O
		x = w
		v = 0
		goto a
	}
	aY = df
	goto B
C:
	if aY == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aZ != 0 {
		a0 = aZ
		a1 = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	a0 = aZ
	a1 = e
g:
	a2 = a0
	ai = a1
	goto D
al:
	a0 = ae
	a1 = 0
	goto g
E:
	m.StepsLeft = b - 1
	dj = Fn10759(m, e)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dk = m.G1
	if dk == bN {
		n = e
		o = c
		p = a2
		q = af
		r = ai
		s = L
		t = N
		u = O
		x = w
		v = bN
		goto a
	}
	aj = dj
	goto F
G:
	ak = af
	goto H
I:
	bO = dl
	goto J
K:
	d = aj
	bP = ak
	al = ai
	P = L
	am = N
	F = O
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn != 0 {
		goto an
	}
	an = A + 8
ao:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto ap
	}
	a3 = an
aq:
	dr = m.G1
	if dr == 0 {
		goto ar
	}
	ao = a3
	Q = al
as:
	du = m.G1
	if du == 0 {
		goto at
	}
	a7 = ao
	G = am
au:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
	l = P
aw:
	d3 = m.G1
	if d3 == 0 {
		goto ax
	}
	H = a7
	as = F
ay:
	d6 = m.G1
	if d6 == 0 {
		goto az
	}
	R = l
	au = G
	S = as
aA:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 4) != 0 {
		goto aB
	}
	av = au
aC:
	ec = m.G1
	if ec == 0 {
		goto aD
	}
	b5 = H
	b6 = av
aE:
	I = b5
	aw = R
	ax = b6
	ay = S
d:
	if I != 0 {
		goto aF
	}
	b7 = d + 16
aG:
	ee = m.G1
	if ee != 0 {
		goto aH
	}
	b8 = b7
aI:
	az = I
	aA = aw
	aB = ax
	aC = ay
	aD = b8
h:
	ef = m.G1
	if ef == 0 {
		goto aJ
	}
	b9 = aD
aK:
	ca = b9
	bb = az
	f = Q
	T = aA
	U = aB
	V = aC
	goto L
an:
	an = bP
	goto ao
ap:
	m.StepsLeft = b - 1
	dp = Fn10758(m, d, c, an)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		n = e
		o = c
		p = d
		q = an
		r = al
		s = P
		t = am
		u = F
		x = w
		v = 2
		goto a
	}
	a3 = dp
	goto aq
ar:
	if a3 == 0 {
		a4 = al
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if ds != 0 {
		a4 = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	a4 = d
i:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = base.B2i32(dt&1 == 0)
	Q = a4
	goto as
at:
	if ao == 0 {
		goto aL
	}
	bQ = ao
	bR = am
aM:
	az = bQ
	aA = P
	aB = bR
	aC = F
	aD = d + 16
	goto h
aN:
	a7 = a6
	G = a5
	goto au
aL:
	a5 = d + 96
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 0 {
		goto aN
	}
	bQ = a6
	bR = a5
	goto aM
av:
	a8 = 0
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	bT = a8
	bU = a8
aP:
	dD = m.G1
	if dD == 2 {
		goto aQ
	}
	bV = a8
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	ap = bT
	aq = bU
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	ar = ap
aV:
	dP = m.G1
	bY = 0
	if base.B2i32(dP == bY)|base.B2i32(bV == bY) != 0 {
		goto aW
	}
	bZ = ar
aX:
	a9 = bZ
j:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		n = e
		o = c
		p = d
		q = a7
		r = Q
		s = P
		t = G
		u = F
		x = w
		v = 3
		goto a
	}
	l = b1
	goto aw
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bS)))
	dC = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = dB
	bU = dC
	goto aP
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aq
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	b1 = 0
	goto k
aQ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bV = dJ
	goto aR
aS:
	dL = m.G0
	bW = dL - 16
	m.G0 = bW
	dM = *(*int32)(unsafe.Add(a, _consts[90]))
	ap = dM
	aq = bW
	goto aT
aU:
	if ap == 0 {
		goto a0
	}
	dO = *(*int32)(unsafe.Add(a, _consts[91]))
	if dO == 0 {
		a9 = ap
		goto j
	}
	m.StepsLeft = b - 1
	bX = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bX
	ar = bX
	goto aV
a0:
	a9 = 28490624
	goto j
aW:
	m.StepsLeft = b - 1
	dQ = Fn11161(m, ar)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aZ
	}
	bZ = dQ
	goto aX
aY:
	m.G0 = aq + 16
	b1 = a9
	goto k
ax:
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if d4 != 0 {
		goto l
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if b2 == 0 {
		az = b2
		aA = l
		aB = G
		aC = F
		aD = d + 16
		goto h
	}
l:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b3 = 0
	H = b3
	as = base.B2i32(d5&1 == b3)
	goto ay
az:
	if as != 0 {
		I = H
		aw = l
		ax = G
		ay = as
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	d7 = base.B2i32(at == 0)
	if at == 0 {
		I = H
		aw = l
		ax = at
		ay = d7
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	R = d8
	au = at
	S = A + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	ea = Fn9397(m, au, R, S)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = e
		o = c
		p = d
		q = H
		r = Q
		s = R
		t = au
		u = S
		x = w
		v = 4
		goto a
	}
	av = ea
	goto aC
aD:
	b4 = base.B2i32(av == 0)
	if av == 0 {
		I = H
		aw = R
		ax = b4
		ay = S
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b5 = ed
	b6 = b4
	goto aE
aF:
	b7 = I
	goto aG
aH:
	b8 = d
	goto aI
aJ:
	ba = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if ba != 0 {
		d = ba
		bP = az
		al = Q
		P = aA
		am = aB
		F = aC
		goto am
	}
	b9 = ba
	goto aK
M:
	W = ca
	goto N
O:
	if W != 0 {
		aK = e
		bn = bb
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = ej
	B = ei
	goto P
Q:
	aF = 0
	el = m.G1
	if el == 2 {
		goto a1
	}
	j = aE
	k = f
	cb = aF
	cc = aF
	cd = aF
a2:
	ev = m.G1
	if ev == 2 {
		goto a3
	}
	aG = aF
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	C = cc
	bc = cd
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	aH = j
	bf = cb
	bg = bc
a8:
	eM = m.G1
	cf = 0
	if base.B2i32(eM == cf)|base.B2i32(aG == cf) != 0 {
		goto a9
	}
	aI = aH
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	aJ = k
bc:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(aG == 1) != 0 {
		goto bd
	}
	bh = aJ
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
bg:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aG == 2) != 0 {
		goto bh
	}
bi:
	eX = m.G1
	if eX == 0 {
		goto bj
	}
e:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
m:
	e8 = m.G1
	if e8 == 1 {
		n = aE
		o = c
		p = W
		q = B
		r = f
		s = T
		t = U
		u = V
		x = w
		v = 5
		goto a
	}
	goto R
a1:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(X)))
	er = *(*int32)(unsafe.Add(a, uint32(X)+4))
	es = *(*int32)(unsafe.Add(a, uint32(X)+8))
	et = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(X)+16))
	j = eq
	k = er
	cb = eu
	cc = es
	cd = et
	goto a2
f:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bk
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bf
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	goto m
a3:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aG = eB
	goto a4
a5:
	eD = m.G0
	ce = eD - 16
	m.G0 = ce
	C = ce
	bc = base.B2i32(j == 0)
	goto a6
a7:
	if bc != 0 {
		goto e
	}
	if j == k {
		goto e
	}
	if j&3 != 0 {
		bd = j
		goto n
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if eF&31 != 28 {
		bd = j
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bd = eG
n:
	if k&3 != 0 {
		be = k
		goto o
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if eH&31 != 28 {
		be = k
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	be = eI
o:
	if bd == be {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	eK = Fn10623(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn10761(m, j)
	a = m.M
	b = m.StepsLeft
	aH = eL
	bf = eK
	bg = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	eN = Fn10584(m, aH)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bi = aH
		bj = k
		bk = 0
		goto f
	}
	aI = eN
	goto ba
bb:
	m.StepsLeft = b - 1
	eQ = Fn10761(m, k)
	a = m.M
	b = m.StepsLeft
	aJ = eQ
	goto bc
bd:
	m.StepsLeft = b - 1
	eS = Fn10584(m, aJ)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eT = m.G1
	if eT == cg {
		bi = aI
		bj = aJ
		bk = cg
		goto f
	}
	bh = eS
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5050(m, bg, 25385330, C)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bi = aI
		bj = bh
		bk = 2
		goto f
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = C + 16
	goto m
S:
	if f&3 != 0 {
		D = f
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if fa&31 != 28 {
		D = f
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = fb
p:
	K = *(*int64)(unsafe.Add(a, uint32(D+80)))
	fc = base.B2i32(K != 0)
	if K != 0 {
		cs = fc
		bu = c
		bv = D
		bw = B
		ad = K
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	if ch != 0 {
		aV = ch
		ab = c
		aW = D
		ac = B
		aX = K
		goto c
	}
	fd = m.G0
	bl = 16
	bm = fd - bl
	m.G0 = bm
	m.StepsLeft = b - 1
	ci = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	fe = *(*int32)(unsafe.Add(a, uint32(cj+bl)))
	cl = *(*int32)(unsafe.Add(a, uint32(fe+32)))
	m.G0 = bm + bl
	cm = base.B2i32(cl == ck)
	if cl == ck {
		aV = cm
		ab = c
		aW = D
		ac = B
		aX = K
		goto c
	}
	by = cm
	aN = c
	aO = D
	aP = B
	bI = K
	goto ac
U:
	if c&1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	fg = Fn9968(m, c)
	a = m.M
	b = m.StepsLeft
	cn = fg
bm:
	aL = cn
	goto V
bl:
	cn = c<<8 | 14
	goto bm
W:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	aM = 25209044
	bp = aK
	bq = aL
bo:
	fq = m.G1
	if fq == 2 {
		goto bp
	}
	br = 0
bq:
	fx = m.G1
	co = 0
	if base.B2i32(fx == co)|base.B2i32(br == co) != 0 {
		goto br
	}
	bs = aM
bs:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(br == 1) != 0 {
		goto bt
	}
bu:
	fC = m.G1
	if fC == 0 {
		goto bv
	}
bw:
	fM = m.G1
	if fM == 1 {
		n = aK
		o = aL
		p = W
		q = bn
		r = f
		s = T
		t = U
		u = V
		x = w
		v = 6
		goto a
	}
	goto X
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bo)))
	fo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	aM = fn
	bp = fo
	bq = fp
	goto bo
q:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = cr
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cq
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bq
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	goto bw
bp:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	br = fw
	goto bq
br:
	m.StepsLeft = b - 1
	fy = Fn9503(m, aM)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		cq = aM
		cr = 0
		goto q
	}
	bs = fy
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10702(m, bs, bp, bq)
	a = m.M
	b = m.StepsLeft
	cp = 1
	fB = m.G1
	if fB == cp {
		cq = bs
		cr = cp
		goto q
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fP = m.G0
	bx = fP - 16
	m.G0 = bx
	ct = *(*int32)(unsafe.Add(a, _consts[54]))
	if ct == 0 {
		goto bx
	}
	cv = ct
by:
	cO = *(*int64)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = bx + 16
	cw = base.B2i32(ad == cO)
	if ad == cO {
		aV = cw
		ab = bu
		aW = bv
		ac = bw
		aX = ad
		goto c
	}
	cx = cw
	goto ab
bx:
	m.StepsLeft = b - 1
	cu = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cu
	fQ = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+12)))
	cv = fR
	goto by
ad:
	bz = 0
	fT = m.G1
	if fT == 2 {
		goto bz
	}
	aQ = aO
	aR = aN
	aS = aP
	cy = bz
	cz = bz
bA:
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	bA = bz
bC:
	ga = m.G1
	if ga == 0 {
		goto bD
	}
	E = cy
	aU = cz
bE:
	gc = m.G1
	cA = 0
	if base.B2i32(gc == cA)|base.B2i32(bA == cA) != 0 {
		goto bF
	}
	bB = aS
bG:
	gf = m.G1
	if gf == 0 {
		goto bH
	}
	cC = aR
	bC = bB
	bD = aU
bI:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bA == 1) != 0 {
		goto bJ
	}
bK:
	gk = m.G1
	if gk == 0 {
		goto bL
	}
bM:
	gl = m.G1
	if gl == 0 {
		goto bN
	}
r:
	gw = m.G1
	if gw == 1 {
		n = by
		o = aN
		p = aO
		q = aP
		r = f
		s = T
		t = U
		u = V
		x = bI
		v = 7
		goto a
	}
	goto ae
bz:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 20
	fX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(Z)))
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aQ = fY
	aR = f2
	aS = fZ
	cy = f0
	cz = f1
	goto bA
s:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = cH
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cG
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 20
	goto r
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bA = f9
	goto bC
bD:
	gb = m.G0
	aT = gb - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 2
	E = aT
	aU = aT + 12
	goto bE
bF:
	m.StepsLeft = b - 1
	gd = Fn8431(m, aQ, aS, aU)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		cE = aR
		cF = aS
		cG = aU
		cH = 0
		goto s
	}
	bB = gd
	goto bG
bH:
	if bB != 0 {
		goto bM
	}
	gg = *(*int32)(unsafe.Add(a, _consts[92]))
	gh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	cB = Fn9947(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	cC = cB
	bC = gg
	bD = gh
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn8396(m, bC, bD, 25210010, E)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gj = m.G1
	if gj == cD {
		cE = cC
		cF = bC
		cG = bD
		cH = cD
		goto s
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.G0 = E + 16
	goto r
af:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = base.B2i32(cI == 0)
	J = cI
	goto ag
ah:
	if bE != 0 {
		goto b
	}
	if J == f {
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(J)))
	if gz&31 != 2 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(J+80)))
	if bJ == 0 {
		goto bO
	}
	gF = m.G0
	bH = gF - 16
	m.G0 = bH
	cL = *(*int32)(unsafe.Add(a, _consts[54]))
	if cL == 0 {
		goto bP
	}
	cN = cL
bQ:
	gW = *(*int64)(unsafe.Add(a, uint32(cN+8)))
	m.G0 = bH + 16
	if base.B2i32(bJ == gW) == 0 {
		goto b
	}
t:
	cP = bJ
	goto ai
bO:
	gA = *(*int32)(unsafe.Add(a, _consts[54]))
	if gA != 0 {
		goto t
	}
	gB = m.G0
	bF = 16
	bG = gB - bF
	m.G0 = bG
	m.StepsLeft = b - 1
	cJ = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	gC = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(cK+bF)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+32)))
	m.G0 = bG + bF
	if base.B2i32(gE == gC) == 0 {
		goto b
	}
	goto t
bP:
	m.StepsLeft = b - 1
	cM = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cM
	gG = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+12)))
	cN = gH
	goto bQ
aj:
	m.StepsLeft = b - 1
	gJ = Fn10662(m, J, ab, 10)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		n = bE
		o = ab
		p = J
		q = ac
		r = f
		s = T
		t = U
		u = V
		x = cP
		v = 8
		goto a
	}
	goto b
ak:
	m.G0 = A + 16
	m.StepsLeft = b
	return ac
}
func Fn11062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dk = Fn7636(m, E, 5, 25250488, 3377)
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
	dT = Fn7636(m, F, 5, 25250488, 3377)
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
	ea = Fn7421(m, t)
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
	eg = Fn11063(m, d, u, 0, z, v)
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
	bK = *(*int32)(unsafe.Add(a, _consts[18]))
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
	K = 27855840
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
	Fn5090(m, ao, K)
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
	Fn5091(m, A, aV)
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
	e0 = Fn11064(m, u, z, v, i)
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
	Fn11065(m, h, w, 0, i)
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
	fb = Fn11066(m, h, at, 0)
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
	Fn5620(m, c, U)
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
	Fn5620(m, c, au)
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
	fI = Fn5789(m, 98328)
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
	Fn12374(m, cc, 4989, 4990, f+28)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a2 = cc
	a3 = fL
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn12375(m, a2, a3)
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
	Fn5717(m, fR)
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
	gk = Fn10814(m, aF, a6, a7)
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
	Fn5224(m, a9)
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
	Fn5248(m, bd, 6, 10)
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
func Fn11263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	ay = 25296105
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
	dd = Fn9525(m, 120)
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
	Fn9376(m, C, aE, ay, Y)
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
	dz = Fn9532(m, s, 25349033, aF)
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
	aJ = 25294901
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
	dX = Fn9371(m, aI, aJ, N)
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
	eb = Fn9532(m, s, 25367127, bJ)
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
	ee = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ex = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ex
	ae = O + 8
	af = O
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn9582(m, ae)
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
	eD = Fn7627(m, aQ, ag, aN)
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
	fd = Fn10656(m, aj, aX, 2)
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
	ft = Fn9490(m, c, ak)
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
	fx = Fn9532(m, c, 27870720, al)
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
	fA = Fn9532(m, c, 25336054, b5)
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
	fD = Fn9532(m, c, 25384532, b7)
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
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fH) <= uint32(Q) {
		a5 = am
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ga = Fn7636(m, w, 5, 25250488, 3377)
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
	ge = Fn9621(m, a8, aq)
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
	gt = Fn9532(m, c, 25348997, cm)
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
	gT = Fn11277(m, as, bh, bi, bj)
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
	Fn5224(m, bl)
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
func Fn11910(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bi, bj, bk, bl, bm, s, bn, bo, bp, A, V, i, bq, br, bs int32
	var bt, bu, bv, bw, B, bx, W, c, X, by, t, d, u, Y, C, Z int32
	var e, aa, ab, ac, ad, ae, af, v, D, E, j, k, ag, w, l, ah int32
	var ai, aj, F, ak, al, am, an, ao, x, G, ap, aq, ar, H, as, at int32
	var au, bz, av, I, bA, aw, ax, bB, bC, bD, bE, bF, bG, bH, ay, bI int32
	var bJ, bK, bL, bM, bN, bO, az, bP, bQ, f, J, bR, aA, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, aB, b0, b1, b2, b3, b4, b5, b6, n, b7, aC int32
	var b8, b9, ca, cb, cc, cd, ce, aD, cf, cg, ch, ci, cj, ck, cl, aE int32
	var cm, cn, g, K, co, aF, cp, cq, cr, cs, ct, cu, cv, cw, aG, cx int32
	var cy, cz, cA, cB, aH, cC, cD, L, cE, aI, N, cF, aJ, cG, aK, aL int32
	var cH, cI, cJ, cK, cL, cM, y, cN, cO, cP int32
	var cQ, o, cR, O, z, cS, cT, aM, aN, P, p, cU, aO, aP, h, aQ int64
	var aR, aS, aT, cV, cW, aU, aV, aW, cX, aX, cY, aY, aZ, a0, Q, R int64
	var a1, a2, cZ, c0, a3, a4, a5, a6, c1, a7, a8, c2, c3, a9, c4, ba int64
	var c5, bb, S, bc, c6, c7, bd, be, bf, bg, T, q, U, bh int64
	_, _ = bS, cp
	r = 0
	bi = m.G1
	if bi == 2 {
		goto e
	}
	A = l2
	V = r
	i = r
	o = 0
f:
	bq = m.G1
	if bq == 2 {
		goto g
	}
	B = r
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	c = V
	X = r
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	I = i
	T = o
l:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(B == aw) != 0 {
		goto m
	}
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	n = I
	q = T
a:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	L = n
	U = q
b:
	cE = m.G1
	if cE == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = bn
	V = bp
	i = bo
	o = cQ
	goto f
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = bh
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = b
	return 0
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	B = bw
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = W
	X = base.B2i32(uint32(W) < 2)
	goto j
k:
	if X != 0 {
		n = i
		q = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(t) < uint32(c) {
		n = i
		q = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = c - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d+u<<2)))
	if 0 <= Y {
		n = i
		q = o
		goto a
	}
	C = 2
	Z = c - C
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(d+Z<<(uint(C)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e+t<<(uint(C)%32)))) = aa
	ab = t - c + 1
	if ab == aa {
		goto t
	}
	O = base.I64_extend_i32_u(Y)
	ac = 2
	ad = c << (uint(ac) % 32)
	ae = c & 1
	af = 0 - c&-2
	z = 0
	v = e + (t<<(uint(ac)%32) - ad)
	D = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 2
	j = e + D<<(uint(E)%32) - 4
	k = ad + j
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(j+u<<(uint(E)%32)))))
	aM = cS<<32 | cT
	aN = base.I64_div_u_s(aM, O)
	P = aM - O*aN
	p = aN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(p) <= 4294967295 {
		goto w
	}
x:
	aO = p - 1
	aP = P + O
	if uint64(aP) < 4294967296 {
		P = aP
		p = aO
		goto v
	}
	h = aO
y:
	if u == 0 {
		goto z
	}
	aR = 0
	ag = 0
	w = d
	aS = aR
	l = v
	aT = aR
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aU = aT + h*cW
	aV = 4294967295
	aW = aS + cV - aU&aV
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aW)
	ah = 4
	ai = l + ah
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aX = 63
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(w+ah))))
	aY = 32
	aZ = h*cY + int64(uint64(aU)>>(uint(aY)%64))
	a0 = cX + aW>>(uint(aX)%64) - aZ&aV
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(a0)
	Q = a0 >> (uint(aX) % 64)
	R = int64(uint64(aZ) >> (uint(aY) % 64))
	aj = 8
	F = ag - 2
	if af != F {
		ag = F
		w = w + aj
		aS = Q
		l = l + aj
		aT = R
		goto A
	}
	if ae == 0 {
		a5 = Q
		a6 = R
		goto B
	}
	a1 = Q
	a2 = R
	ak = 0 - F
C:
	al = ak << 2
	am = j + al
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(al+d))))
	a3 = a2 + h*c0
	a4 = cZ + a1 - a3&4294967295
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a4)
	a5 = a4 >> 63
	a6 = int64(uint64(a3) >> 32)
B:
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	a7 = c1 + (a5 - a6)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(a7)
	if a7 < 0 {
		goto D
	}
	bf = h
E:
	if uint64(z) < 4294967296 {
		goto F
	}
	I = e
	T = z
	goto l
t:
	L = e
	U = 0
	goto b
w:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j+Z<<(uint(E)%32)))))
	if uint64(p*cR) <= uint64(cU|P<<32) {
		h = p
		goto y
	}
	goto x
z:
	aQ = 0
	a1 = aQ
	a2 = aQ
	ak = 0
	goto C
D:
	if u == 0 {
		goto G
	}
	an = 0
	ao = an
	a8 = 0
	x = an
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = x + v
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ap = x + d
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	a9 = a8 + c2 + c3
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a9)
	aq = 4
	ar = G + aq
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	ba = 32
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(ap+aq))))
	bb = c4 + int64(uint64(a9)>>(uint(ba)%64)) + c5
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(bb)
	S = int64(uint64(bb) >> (uint(ba) % 64))
	H = ao - 2
	if af != H {
		ao = H
		a8 = S
		x = x + 8
		goto H
	}
	if ae == 0 {
		be = S
		goto I
	}
	bc = S
	as = 0 - H
J:
	at = as << 2
	au = j + at
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(at+d))))
	bd = c6 + bc + c7
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(bd)
	be = int64(uint64(bd) >> 32)
I:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + base.I32_wrap_i64(be)
	bf = h - 1
	goto E
G:
	bc = 0
	as = 0
	goto J
F:
	bg = bf | z<<32
	av = D - 1
	if av == 0 {
		L = e
		U = bg
		goto b
	}
	z = bg
	v = v - 4
	D = av
	goto u
m:
	ax = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	ay = ax
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	az = ax
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	J = ay
P:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
T:
	b5 = m.G1
	if b5 == 1 {
		aK = I
		bh = T
		aL = 0
		goto c
	}
	goto n
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ay = bH
	goto L
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aB
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = J
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aB
	goto T
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	az = bO
	goto N
O:
	bQ = m.G0
	f = bQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 162
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25278536
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25298995
	*(*int32)(unsafe.Add(a, uint32(f))) = 25342790
	J = f
	goto P
Q:
	m.StepsLeft = b - 1
	bS = Fn12643(m, 28475344, 25402246, J)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	aD = aC
W:
	cf = m.G1
	if cf == 2 {
		goto X
	}
	aE = aC
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	K = aD
aa:
	co = m.G1
	aF = 0
	if base.B2i32(co == aF)|base.B2i32(aE == aF) != 0 {
		goto ab
	}
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
ae:
	aH = 1
	cC = m.G1
	if cC == aH {
		aK = n
		bh = q
		aL = aH
		goto c
	}
	goto q
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto W
af:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aG
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aG
	goto ae
X:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto Y
Z:
	cn = m.G0
	g = cn - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 114
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25278536
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25298995
	*(*int32)(unsafe.Add(a, uint32(g))) = 25340493
	K = g
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = Fn12643(m, 28475344, 25402246, K)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = c
	N = L
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if cF == 0 {
		goto ah
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cG)
d:
	m.StepsLeft = b
	return U
ah:
	aJ = aI - 1
	if aJ != 0 {
		aI = aJ
		N = N + 4
		goto ag
	}
	goto d
	goto d
}
func Fn12139(m *base.Module, l0 int32, l1 int32) int32 {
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
	cb = Fn12148(m, c, aj, aj)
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
	Fn11950(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 27888008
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
	cM = Fn11579(m, R, 48, 4)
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
	Fn12553(m, 25283165, 25298626, 10, 25183050)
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
	if bj == 27879824 {
		az = 4
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if dA == 27879836 {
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
	dG = Fn12078(m, c, 0, X)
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
	Fn11645(m, aa, ac, ab, Y, 283)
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
	ec = Fn11740(m, ag, aN, aO, ah, aO)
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
func Fn12306(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bO = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bO
	dC = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.StepsLeft = b - 1
	dD = Fn10794(m, dC)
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
	dX = Fn5970(m, O, ai)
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
	d3 = Fn5970(m, Y, a0)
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
	ek = *(*int32)(unsafe.Add(a, _consts[9]))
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
		Z = 28506500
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
	b9 = 28507996
aR:
	Z = b9
	goto c
aP:
	Z = 28506496
	goto c
aO:
	Z = 28506492
	goto c
aQ:
	b9 = 28506428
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
	Fn5050(m, am, 25356593, F)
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
	er = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = er
	G = F + 12
	goto R
S:
	ce = 1
	m.StepsLeft = b - 1
	et = Fn4466(m, h, G, 0, ce, j)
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
	eQ = Fn7636(m, H, 5, 25250488, 3377)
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
	bj = 27870068
	bk = 3
	fg = m.G0
	cw = 16
	bl = fg - cw
	m.G0 = bl
	m.StepsLeft = b - 1
	fh = Fn11847(m, bj, bk, bl+12)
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
	fi = *(*int32)(unsafe.Add(a, _consts[94]))
	ar = fi
	as = bk
	at = bj
	au = R
	goto Z
ba:
	ct = 27870068
	fb = m.G0
	cu = 16
	bi = fb - cu
	m.G0 = bi
	m.StepsLeft = b - 1
	fc = Fn11847(m, ct, 3, bi+12)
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
	aq = 25338833
	S = int32(*(*int8)(unsafe.Add(a, _consts[95])))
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
	fd = int32(*(*int8)(unsafe.Add(a, _consts[96])))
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
	aa = 27870068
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
	fC = Fn12691(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = cz
	bp = fC
	goto bg
bh:
	m.StepsLeft = b - 1
	fE = Fn9509(m, aa, bp)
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
	fI = Fn7627(m, br, aw, bn)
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
	Fn5248(m, bs, 6, 10)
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
	cH = 27870068
	T = 3
	gr = m.G0
	cI = 16
	bv = gr - cI
	m.G0 = bv
	m.StepsLeft = b - 1
	gs = Fn11847(m, cH, T, bv+12)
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
	aA = 25338833
	U = int32(*(*int8)(unsafe.Add(a, _consts[95])))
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
	gt = int32(*(*int8)(unsafe.Add(a, _consts[96])))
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
	gO = Fn4575(m, aK)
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
	gR = *(*int32)(unsafe.Add(a, _consts[77]))
	if gR <= cT {
		bz = 0
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cT<<4)+uint32(_consts[78])))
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
	ht = Fn10814(m, aT, bF, bG)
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
	Fn5224(m, bI)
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
func Fn12381(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ev, ew, ex, ey, ez, y, eA, eB, eC, eD, eE, eF, eG, T, s int32
	var cx, cy, cz, U, ap, eH, eI, eJ, eK, eL, eM, eN, c, eO, eP, V int32
	var aq, d, ar, eQ, cA, eR, eS, w, eT, W, eU, eV, eW, as, e, eX int32
	var eY, eZ, t, at, au, e0, G, e1, e2, e3, e4, e5, H, e6, e7, e8 int32
	var e9, fa, fb, I, bl, cB, cC, av, aw, fc, fd, fe, ff, fg, fh, fi int32
	var ax, fj, fk, cD, cE, ay, X, fl, cF, fm, fn, az, fo, Y, fp, fq int32
	var cG, fr, aA, fs, cH, bm, bn, ft, fu, fv, fw, fx, cI, cJ, fy, fz int32
	var fA, bo, bp, bq, br, bs, fB, fC, fD, fE, fF, fG, J, fH, fI, fJ int32
	var cK, fK, fL, cL, Z, x, fM, fN, fO, aB, fP, cM, aC, z, aa, fQ int32
	var cN, K, fR, fS, fT, fU, fV, bt, fW, fX, fY, bu, aD, cO, fZ, f0 int32
	var f1, f2, f3, f4, f5, cP, f6, f7, p, bv, aE, f8, cQ, f9, ga, gb int32
	var gc, gd, cR, ge, gf, gg, gh, gi, gj, bw, gk, gl, gm, cS, gn, ab int32
	var gp, aF, gq, bx, gr, gs, gt, gu, gv, by, gw, gx, gy, f, cT, cU int32
	var gz, gA, gB, gC, gD, gE, gF, bz, gG, gH, gI, gJ, gK, gL, gM, cV int32
	var gN, cW, gO, cX, aG, aH, gP, gQ, aI, gR, cY, gS, cZ, gT, c0, bA int32
	var bB, gU, gV, bC, gW, c1, gX, c2, c3, c4, c5, gY, gZ, g0, g1, g2 int32
	var g3, bD, g4, g5, g6, g7, g8, aJ, c6, bE, aK, g9, bF, ha, hb, hc int32
	var hd, he, c7, hf, hg, ac, c8, hh, hi, hj, hk, hl, hm, hn, bG, ho int32
	var hp, c9, ad, da, hq, hr, db, hs, ht, hu, hv, bH, hw, dc, hx, hy int32
	var dd, de, hz, hA, hB, hC, hD, hE, df, hF, hG, hH, hI, hJ, dg, u int32
	var dh, ae, bI, hK, hL, hM, A, L, hN, bJ, hO, hP, hQ, hR, hS, di int32
	var hT, hU, bK, bL, hV, hW, hX, hY, hZ, h0, h1, bM, h2, dj, h3, h4 int32
	var bN, h5, h6, dk, h7, aL, h8, dl, h9, ia, dm, dn, do, ib, ic, id int32
	var ie, ig, ih, dp, ii, ij, ik, dq, il, af, im, in, io, v, ip, aM int32
	var iq, ir, is, it, iu, aN, iv, iw, ix, iy, q, dr, N, ds, iz, iA int32
	var iB, iC, iD, iE, iF, bO, iG, O, B, iH, iI, dt, du, bP, ag, ah int32
	var iJ, aO, bQ, bR, iK, dv, iL, iM, dw, iN, dx, bS, iO, dy, dz, bT int32
	var aP, bU, bV, iP, ai, aQ, aR, aS, iQ, dA, iR, iS, dB, dC, dD, dE int32
	var dF, iT, iU, iV, iW, iX, iY, aT, iZ, i0, i1, dG, i2, C, i3, P int32
	var i4, i5, i6, dH, bW, dI, i7, aU, i8, i9, ja, jb, jc, jd, je, jf int32
	var bX, jg, jh, ji, jj, jk, jl, jm, jn, dJ, jo, jp, jq, jr, js, jt int32
	var ju, dK, jv, jw, jx, jy, jz, jA, jB, Q, jC, aV, jD, jE, jF, jG int32
	var jH, aW, jI, jJ, jK, jL, r, dL, R, dM, jM, jN, jO, jP, jQ, jR int32
	var jS, bY, jT, S, D, jU, jV, dN, dO, bZ, aj, ak, jW, aX, b0, b1 int32
	var jX, dP, jY, jZ, dQ, j0, dR, b2, j1, dS, dT, b3, aY, b4, b5, j2 int32
	var al, aZ, a0, a1, j3, dU, j4, j5, dV, dW, dX, dY, dZ, j6, j7, j8 int32
	var j9, ka, kb, a2, kc, kd, ke, d0, kf, a3, kg, d1, a4, kh, d2, a5 int32
	var ki, kj, d3, kk, a6, d4, b6, b7, b8, b9, kl, d5, d6, a7, km, kn int32
	var ko, d7, kp, a8, ca, cb, cc, cd, ce, kq, kr, cf, ks, kt, ku, kv int32
	var kw, cg, kx, ky, kz, a9, ch, d8, kA, kB, kC, kD, kE, kF, kG, am int32
	var kH, kI, d9, kJ, ea, ci, kK, kL, an, kM, eb, ec, kN, kO, ed, kP int32
	var ba, ao, kQ, kR, kS, ee, kT, bb, kU, kV, bc, kW, kX, kY, cj, kZ int32
	var k0, k1, bd, be, bf, k2, k3, k4, k5, k6, k7, ck, k8, k9, la, lb int32
	var lc, ef, cl, cm, bg, cn, co, ld, bh, le, cp, lf, lg, lh, li, lj int32
	var cq, lk, ll, lm, g, eg, eh, ln, lo, lp, lq, lr, ls, lt, cr, lu int32
	var lv, lw, lx, ly, lz, lA, ei, lB, ej, lC, ek, bi, bj, lD, lE, bk int32
	var lF, el, lG, em, lH, en, cs, ct, lI, lJ, cu, lK, eo, lL, ep, eq int32
	var er, es, lM, lN, lO, lP, lQ, lR, cv, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, l3, l4, l5, cw, l6, l7, l8, l9, ma, mb, mc, md, et, me int32
	var mf, mg, mh, mi, mj, mk, eu, ml, mm, mn, mo, mp, mq, mr, h, i int32
	var j, k, l, n, o, ms, mt, mu, mv, mw, mx, E, my, mz, mA int32
	_ = f9
	F = 0
	ev = m.G1
	if ev == 2 {
		goto x
	}
	T = l0
	s = l1
	cx = F
	cy = F
	cz = F
	U = F
	ap = F
y:
	eH = m.G1
	if eH == 2 {
		goto z
	}
	c = F
A:
	eO = m.G1
	if eO == 0 {
		goto B
	}
	aq = cx
	d = cy
	ar = cz
C:
	eQ = m.G1
	cA = 0
	if base.B2i32(eQ == cA)|base.B2i32(c == cA) != 0 {
		goto D
	}
	w = ar
E:
	eT = m.G1
	if eT != 0 {
		goto F
	}
	W = base.B2i32(w == 2)
G:
	eU = m.G1
	if eU == 0 {
		goto H
	}
	as = T
	e = ap
I:
	eX = m.G1
	if eX == 0 {
		goto J
	}
	t = as
	at = W
	au = U
K:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
M:
	fL = m.G1
	if fL == 0 {
		goto N
	}
	Z = at
	x = au
O:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 2) != 0 {
		goto P
	}
	aB = w
Q:
	fP = m.G1
	if fP == 0 {
		goto R
	}
	aC = s
	z = Z
	aa = aB
S:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
	ab = t
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aF = aC
W:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 4) != 0 {
		goto X
	}
Y:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	bE = aF
	aK = aa
aa:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 5) != 0 {
		goto ab
	}
ac:
	hJ = m.G1
	if hJ == 0 {
		goto ad
	}
	dg = ab
	u = bE
	dh = z
	ae = aK
	bI = x
ae:
	hK = m.G1
	if hK == 0 {
		goto af
	}
	A = dg
	L = dh
ag:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	af = bI
ai:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	v = ae
ak:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	C = L
am:
	i3 = m.G1
	if i3 != 0 {
		goto an
	}
	P = base.B2i32(C == 0)
ao:
	i4 = m.G1
	if i4 == 0 {
		goto ap
	}
	aU = A
aq:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
as:
	jB = m.G1
	if jB == 0 {
		goto at
	}
	Q = aU
au:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 10) != 0 {
		goto av
	}
	a3 = C
aw:
	kg = m.G1
	if kg == 0 {
		goto ax
	}
	a4 = e
ay:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 11) != 0 {
		goto az
	}
	d3 = Q
aA:
	kk = m.G1
	if kk == 0 {
		goto aB
	}
aC:
	a6 = d3
	d4 = u
	b6 = a3
	b7 = v
	b8 = P
	b9 = a4
aD:
	kl = m.G1
	if kl == 0 {
		goto aE
	}
	a7 = d4
aF:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 12) != 0 {
		goto aG
	}
	d7 = a6
aH:
	kp = m.G1
	if kp == 0 {
		goto aI
	}
	a8 = d7
	ca = a7
	cb = b6
	cc = b7
	cd = b8
	ce = b9
aJ:
	kq = m.G1
	if kq == 0 {
		goto aK
	}
aL:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 13) != 0 {
		goto aM
	}
aN:
	lc = m.G1
	if lc == 0 {
		goto aO
	}
	ef = a8
	cl = ca
	cm = cb
	bg = cc
	cn = cd
	co = ce
aP:
	ld = m.G1
	if ld != 0 {
		goto aQ
	}
	bh = d + 8
aR:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c == 14) != 0 {
		goto aS
	}
aT:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(c == 15) != 0 {
		goto aU
	}
aV:
	mr = m.G1
	if mr == 0 {
		goto aW
	}
	m.StepsLeft = b
	return
x:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 28
	ez = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = eA
	s = eG
	cx = eB
	cy = eC
	cz = eD
	U = eE
	ap = eF
	goto y
a:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = o
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 28
	m.StepsLeft = b
	return
z:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	c = eN
	goto A
B:
	eP = m.G0
	V = eP - 176
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+172)) = 0
	aq = V + 168
	d = V
	ar = V + 172
	goto C
D:
	m.StepsLeft = b - 1
	eR = Fn12380(m, T, ar, aq)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = T
		i = s
		j = aq
		k = ar
		l = U
		n = ap
		o = 0
		goto a
	}
	w = eR
	goto E
F:
	W = aq
	goto G
H:
	if W != 0 {
		a8 = T
		ca = s
		cb = W
		cc = w
		cd = U
		ce = ap
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[58]))
	eW = *(*int32)(unsafe.Add(a, _consts[97]))
	as = base.B2i32(eW != 1)
	e = eV
	goto I
J:
	if as != 0 {
		dg = as
		u = s
		dh = W
		ae = w
		bI = U
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+168))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	t = eZ
	at = eY
	au = d + 8
	goto K
L:
	G = 0
	e1 = m.G1
	if e1 == 2 {
		goto aX
	}
	I = au
	bl = G
	cB = G
	cC = G
	av = G
	aw = G
aY:
	fc = m.G1
	if fc == 2 {
		goto aZ
	}
	ax = G
a0:
	fj = m.G1
	if fj == 0 {
		goto a1
	}
	ay = cB
	X = cC
a2:
	fl = m.G1
	cF = 0
	if base.B2i32(fl == cF)|base.B2i32(ax == cF) != 0 {
		goto a3
	}
	az = bl
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
	Y = I
a6:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(ax == 1) != 0 {
		goto a7
	}
	aA = az
a8:
	fs = m.G1
	if fs == 0 {
		goto a9
	}
	bm = av
	bn = aw
ba:
	ft = m.G1
	if ft == 0 {
		goto bb
	}
bc:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(ax == 2) != 0 {
		goto bd
	}
be:
	fw = m.G1
	if fw == 0 {
		goto bf
	}
bg:
	fx = m.G1
	if fx != 0 {
		goto bh
	}
	cI = 1
bi:
	cJ = cI
bj:
	fy = m.G1
	if fy == 0 {
		goto bk
	}
h:
	fz = m.G1
	if fz == 0 {
		goto bl
	}
i:
	cK = 1
	fK = m.G1
	if fK == cK {
		h = t
		i = s
		j = at
		k = w
		l = au
		n = e
		o = cK
		goto a
	}
	goto M
aX:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = e6
	bl = fb
	cB = e7
	cC = e8
	av = e9
	aw = fa
	goto aY
c:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bs
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = br
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 24
	goto i
aZ:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	ax = fi
	goto a0
a1:
	fk = m.G0
	cD = fk - 16
	m.G0 = cD
	cE = 0
	base.MemoryFill(m, I, cE, int32(160))
	ay = cE
	X = cD
	goto a2
a3:
	m.StepsLeft = b - 1
	fm = Fn11580(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		bo = I
		bp = bl
		bq = av
		br = aw
		bs = 0
		goto c
	}
	az = fm
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	Y = I + 8
	goto a6
a7:
	m.StepsLeft = b - 1
	fq = Fn11837(m)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fr = m.G1
	if fr == cG {
		bo = Y
		bp = az
		bq = av
		br = aw
		bs = cG
		goto c
	}
	aA = fq
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	m.StepsLeft = b - 1
	cH = Fn7101(m)
	a = m.M
	b = m.StepsLeft
	bm = cH + 1
	bn = cH
	goto ba
bb:
	switch bm {
	case 0:
		goto h
	case 1:
		cJ = ay
		goto bj
	case 2:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5080(m, 25294477, X)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bo = Y
		bp = aA
		bq = bm
		br = bn
		bs = 2
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	cI = ay
	goto bi
bk:
	m.StepsLeft = b - 1
	Fn11845(m, aA, cJ)
	a = m.M
	b = m.StepsLeft
	goto h
bl:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn11844(m, fA, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	goto i
N:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cL+16))) = at
	Z = d + 8
	x = cL
	goto O
P:
	m.StepsLeft = b - 1
	fN = Fn6869(m, Z, w, t, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = t
		i = s
		j = Z
		k = w
		l = x
		n = e
		o = 2
		goto a
	}
	aB = fN
	goto Q
R:
	if aB != 2 {
		ef = t
		cl = s
		cm = Z
		bg = aB
		cn = x
		co = e
		goto aP
	}
	cM = e + 624
	*(*int32)(unsafe.Add(a, uint32(cM))) = s
	aC = d + 40
	z = d + 4
	aa = cM
	goto S
T:
	cN = 2
	K = 0
	fR = m.G1
	if fR == cN {
		goto bm
	}
	bu = aC
	aD = z
	cO = K
bn:
	fZ = m.G1
	if fZ == 2 {
		goto bo
	}
	cP = K
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	bv = bu
	aE = cO
br:
	f8 = m.G1
	cQ = 0
	if base.B2i32(f8 == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bs
	}
bt:
	gb = m.G1
	if gb == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gn = m.G1
	if gn == 1 {
		h = t
		i = aC
		j = z
		k = aa
		l = x
		n = e
		o = 3
		goto a
	}
	ab = cS
	goto U
bm:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	fX = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = fW
	aD = fX
	cO = fY
	goto bn
bv:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aE
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cS = 0
	goto j
bo:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cP = f5
	goto bp
bq:
	f7 = m.G0
	p = f7 - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 28444360
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cN
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	bv = p + 8
	aE = p
	goto br
bs:
	m.StepsLeft = b - 1
	f9 = Fn5266(m, 3447, bv, aD)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bv
	}
	goto bt
bu:
	gc = *(*int32)(unsafe.Add(a, uint32(aD)))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.G0 = aE + 48
	if gc != 0 {
		goto bw
	}
	cR = gd
bx:
	cS = cR
	goto j
bw:
	cR = 0
	goto bx
V:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	aF = d + 8
	goto W
X:
	bx = 0
	gr = m.G1
	if gr == 2 {
		goto by
	}
	f = aF
	cT = bx
	cU = bx
bz:
	gz = m.G1
	if gz == 2 {
		goto bA
	}
	bz = bx
bB:
	gG = m.G1
	if gG == 0 {
		goto bC
	}
	aG = cT
	aH = cU
bD:
	gP = m.G1
	if gP == 0 {
		goto bE
	}
	aI = aH
bF:
	gR = m.G1
	cY = 0
	if base.B2i32(gR == cY)|base.B2i32(bz == cY) != 0 {
		goto bG
	}
bH:
	cZ = aI
bI:
	gT = m.G1
	if gT == 0 {
		goto bJ
	}
	bA = aG
	bB = cZ
bK:
	gU = m.G1
	if gU == 0 {
		goto bL
	}
	bC = f
bM:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bz == 1) != 0 {
		goto bN
	}
d:
	g7 = m.G1
	if g7 == 1 {
		h = ab
		i = aF
		j = z
		k = aa
		l = x
		n = e
		o = 4
		goto a
	}
	goto Y
by:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	gx = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(by)+8))
	f = gw
	cT = gy
	cU = gx
	goto bz
k:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c5
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c2
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = c3
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto d
bA:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	bz = gF
	goto bB
bC:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f+152))))
	if gH != 1 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f+116)))
	gJ = *(*int32)(unsafe.Add(a, uint32(f+72)))
	m.StepsLeft = b - 1
	gK = Fn11906(m, gJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, gI, gK<<2)
	a = m.M
	b = m.StepsLeft
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if gL != 1 {
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn5717(m, gM)
	a = m.M
	b = m.StepsLeft
l:
	cV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cV != 0 {
		goto bO
	}
bP:
	gN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn11582(m, gN)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cW != 0 {
		goto bQ
	}
bR:
	gO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn11838(m, gO)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aG = cX
	aH = base.B2i32(cX == 0)
	goto bD
bO:
	m.StepsLeft = b - 1
	Fn11948(m, cV)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn12240(m, cW)
	a = m.M
	b = m.StepsLeft
	goto bR
bE:
	if aH != 0 {
		cZ = aH
		goto bI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aI = gQ
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn9547(m, aI, aG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		c2 = f
		c3 = aG
		c4 = aI
		c5 = 0
		goto k
	}
	goto bH
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bA = c0
	bB = base.B2i32(c0 == 0)
	goto bK
bL:
	if bB != 0 {
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bC = gV
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn9547(m, bC, bA)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gX = m.G1
	if gX == c1 {
		c2 = bC
		c3 = bA
		c4 = bB
		c5 = c1
		goto k
	}
	goto d
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = base.B2i32(aJ == 0)
	if aJ == 0 {
		a6 = ab
		d4 = c6
		b6 = z
		b7 = aJ
		b8 = x
		b9 = e
		goto aD
	}
	bE = c6
	aK = aJ
	goto aa
ab:
	bF = 0
	ha = m.G1
	if ha == 2 {
		goto bS
	}
	ac = aK
	c8 = bF
bT:
	hh = m.G1
	if hh == 2 {
		goto bU
	}
	bG = bF
bV:
	ho = m.G1
	if ho == 0 {
		goto bW
	}
	ad = c8
	da = bF
bX:
	hq = m.G1
	if hq == 0 {
		goto bY
	}
bZ:
	hr = m.G1
	db = 0
	if base.B2i32(hr == db)|base.B2i32(bG == db) != 0 {
		goto b0
	}
b1:
	ht = m.G1
	if ht == 0 {
		goto b2
	}
b3:
	hu = m.G1
	if hu == 0 {
		goto b4
	}
	bH = ad
b5:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bG == 1) != 0 {
		goto b6
	}
b7:
	hy = m.G1
	if hy == 0 {
		goto b8
	}
b9:
	hI = m.G1
	if hI == 1 {
		h = ab
		i = bE
		j = z
		k = aK
		l = x
		n = e
		o = 5
		goto a
	}
	goto ac
bS:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 8
	he = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(c7)))
	hg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ac = hf
	c8 = hg
	goto bT
m:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = de
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ac
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	goto b9
bU:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	bG = hn
	goto bV
bW:
	hp = m.G0
	c9 = hp - 16
	m.G0 = c9
	ad = c9
	da = base.B2i32(4294967287 < uint32(ac-9))
	goto bX
bY:
	if da != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5080(m, 25295435, ad)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		dd = ad
		de = 0
		goto m
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	hv = Fn5234(m)
	a = m.M
	b = m.StepsLeft
	bH = hv
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5259(m, bH, ac)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hx = m.G1
	if hx == dc {
		dd = bH
		de = dc
		goto m
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+168))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	A = hM
	L = hL
	goto ag
ah:
	bJ = 0
	hO = m.G1
	if hO == 2 {
		goto ca
	}
	bK = bJ
	bL = bJ
cb:
	hV = m.G1
	if hV == 2 {
		goto cc
	}
	bM = bJ
cd:
	h2 = m.G1
	dj = 0
	if base.B2i32(h2 == dj)|base.B2i32(bM == dj) != 0 {
		goto ce
	}
	bN = bL
cf:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(bM == 1) != 0 {
		goto cg
	}
	aL = bK
ch:
	h8 = m.G1
	if h8 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	il = m.G1
	if il == 1 {
		h = A
		i = u
		j = L
		k = ae
		l = bI
		n = e
		o = 6
		goto a
	}
	af = dq
	goto ai
ca:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 8
	hS = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(di)))
	hU = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bK = hT
	bL = hU
	goto cb
o:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = do
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bK
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	dq = 0
	goto n
cc:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bM = h1
	goto cd
ce:
	m.StepsLeft = b - 1
	h3 = Fn7989(m)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		dn = bL
		do = 0
		goto o
	}
	bN = h3
	goto cf
cg:
	m.StepsLeft = b - 1
	h6 = Fn5626(m, 0, 16, 27862204)
	a = m.M
	b = m.StepsLeft
	dk = 1
	h7 = m.G1
	if h7 == dk {
		dn = bN
		do = dk
		goto o
	}
	aL = h6
	goto ch
ci:
	dl = aL + 20
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+16))))
	if h9&1 != 0 {
		goto cj
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = ia
ck:
	*(*int32)(unsafe.Add(a, uint32(dm))) = bN
	dq = aL
	goto n
cj:
	dm = dl
	goto ck
aj:
	m.StepsLeft = b - 1
	in = Fn9115(m, af, A, ae, L)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		h = A
		i = u
		j = L
		k = ae
		l = af
		n = e
		o = 7
		goto a
	}
	v = in
	goto ak
al:
	aM = 0
	iq = m.G1
	if iq == 2 {
		goto cl
	}
	q = v
	dr = aM
	N = aM
	ds = aM
cm:
	iz = m.G1
	if iz == 2 {
		goto cn
	}
	bO = aM
co:
	iG = m.G1
	if iG == 0 {
		goto cp
	}
	O = dr
	B = ds
cq:
	iH = m.G1
	if iH == 0 {
		goto cr
	}
	bP = O
	ag = N
	ah = B
cs:
	iJ = m.G1
	if iJ == 0 {
		goto ct
	}
	bR = bP
cu:
	iK = m.G1
	dv = 0
	if base.B2i32(iK == dv)|base.B2i32(bO == dv) != 0 {
		goto cv
	}
cw:
	iM = m.G1
	if iM == 0 {
		goto cx
	}
	dw = bR
cy:
	iN = m.G1
	if iN == 0 {
		goto cz
	}
	dy = q
	dz = dw
cA:
	bT = dy
	aP = dz
	bU = ag
	bV = ah
p:
	iP = m.G1
	if iP == 0 {
		goto cB
	}
	ai = bT
	aQ = aP
	aR = bU
	aS = bV
e:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bO == 1) != 0 {
		goto cC
	}
cD:
	iS = m.G1
	if iS == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i2 = m.G1
	if i2 == 1 {
		h = A
		i = u
		j = L
		k = v
		l = af
		n = e
		o = 8
		goto a
	}
	C = dG
	goto am
cl:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(aN)))
	iw = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	q = iv
	dr = iw
	N = iy
	ds = ix
	goto cm
r:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dF
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dB
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dD
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 16
	dG = 0
	goto q
cn:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	bO = iF
	goto co
cp:
	O = 0
	B = base.B2i32(q == 2)
	goto cq
cr:
	if B != 0 {
		bT = q
		aP = O
		bU = N
		bV = B
		goto p
	}
	if q == 0 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	if q&3 != 0 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if iI&31 != 12 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q+16)))
	du = dt & -2
	bP = du
	ag = dt
	ah = du
	goto cs
ct:
	aO = bP
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 27862268 {
		dw = aO
		goto cy
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if bQ != 0 {
		aO = bQ
		goto cF
	}
	bR = bQ
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5090(m, ah, 27862268)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		dB = q
		dC = bR
		dD = ag
		dE = ah
		dF = 0
		goto r
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	dx = q + 20
	bS = ag & 1
	if bS != 0 {
		bT = bS
		aP = dx
		bU = ag
		bV = ah
		goto p
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = bS
	dz = iO
	goto cA
cB:
	dG = aP
	goto q
cC:
	m.StepsLeft = b - 1
	Fn5091(m, ai, 25306359)
	a = m.M
	b = m.StepsLeft
	dA = 1
	iR = m.G1
	if iR == dA {
		dB = ai
		dC = aQ
		dD = aR
		dE = aS
		dF = dA
		goto r
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	P = af
	goto ao
ap:
	if P == 0 {
		goto cG
	}
cH:
	i6 = m.G0
	dH = 16
	bW = i6 - dH
	m.G0 = bW
	m.StepsLeft = b - 1
	dI = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dI
	i7 = *(*int32)(unsafe.Add(a, uint32(dI+76)))
	m.G0 = bW + dH
	aU = i7
	goto aq
cG:
	i5 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if i5 != 0 {
		Q = A
		goto au
	}
	m.StepsLeft = b - 1
	Fn7386(m, C)
	a = m.M
	b = m.StepsLeft
	goto cH
ar:
	i9 = m.G1
	if i9 == 2 {
		goto cI
	}
	bX = aU
cJ:
	jg = m.G1
	jh = m.G1
	if jh == 2 {
		goto cK
	}
	dJ = 0
cL:
	if base.B2i32(jg == 0)|base.B2i32(dJ == 0) != 0 {
		goto cM
	}
cN:
	jp = m.G1
	if jp == 0 {
		goto cO
	}
cP:
	jA = m.G1
	if jA == 1 {
		h = aU
		i = u
		j = C
		k = v
		l = P
		n = e
		o = 9
		goto a
	}
	goto as
cI:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	bX = jf
	goto cJ
cQ:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = 0
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	dK = 4
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + dK
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = bX
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + dK
	goto cP
cK:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dJ = jn
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5248(m, bX, 6, 10)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		goto cQ
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aV = 0
	jD = m.G1
	if jD == 2 {
		goto cR
	}
	r = v
	dL = aV
	R = aV
	dM = aV
cS:
	jM = m.G1
	if jM == 2 {
		goto cT
	}
	bY = aV
cU:
	jT = m.G1
	if jT == 0 {
		goto cV
	}
	S = dL
	D = dM
cW:
	jU = m.G1
	if jU == 0 {
		goto cX
	}
	bZ = S
	aj = R
	ak = D
cY:
	jW = m.G1
	if jW == 0 {
		goto cZ
	}
	b1 = bZ
c0:
	jX = m.G1
	dP = 0
	if base.B2i32(jX == dP)|base.B2i32(bY == dP) != 0 {
		goto c1
	}
c2:
	jZ = m.G1
	if jZ == 0 {
		goto c3
	}
	dQ = b1
c4:
	j0 = m.G1
	if j0 == 0 {
		goto c5
	}
	dS = r
	dT = dQ
c6:
	b3 = dS
	aY = dT
	b4 = aj
	b5 = ak
s:
	j2 = m.G1
	if j2 == 0 {
		goto c7
	}
	al = b3
	aZ = aY
	a0 = b4
	a1 = b5
f:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(bY == 1) != 0 {
		goto c8
	}
c9:
	j5 = m.G1
	if j5 == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kf = m.G1
	if kf == 1 {
		h = Q
		i = u
		j = C
		k = v
		l = P
		n = e
		o = 10
		goto a
	}
	a3 = d0
	goto aw
cR:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 16
	jH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(aW)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	r = jI
	dL = jJ
	R = jL
	dM = jK
	goto cS
u:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dZ
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dX
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 16
	d0 = 0
	goto t
cT:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	bY = jS
	goto cU
cV:
	S = 0
	D = base.B2i32(r == 2)
	goto cW
cX:
	if D != 0 {
		b3 = r
		aY = S
		b4 = R
		b5 = D
		goto s
	}
	if r == 0 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	if r&3 != 0 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(r)))
	if jV&31 != 12 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r+16)))
	dO = dN & -2
	bZ = dO
	aj = dN
	ak = dO
	goto cY
cZ:
	aX = bZ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 27862268 {
		dQ = aX
		goto c4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if b0 != 0 {
		aX = b0
		goto db
	}
	b1 = b0
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5090(m, ak, 27862268)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		dV = r
		dW = b1
		dX = aj
		dY = ak
		dZ = 0
		goto u
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	dR = r + 20
	b2 = aj & 1
	if b2 != 0 {
		b3 = b2
		aY = dR
		b4 = aj
		b5 = ak
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = b2
	dT = j1
	goto c6
c7:
	d0 = aY
	goto t
c8:
	m.StepsLeft = b - 1
	Fn5091(m, al, 25306359)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j4 = m.G1
	if j4 == dU {
		dV = al
		dW = aZ
		dX = a0
		dY = a1
		dZ = dU
		goto u
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	d1 = e + 624
	*(*int32)(unsafe.Add(a, uint32(d1))) = u
	a4 = d1
	goto ay
az:
	d2 = 2
	a5 = 0
	m.StepsLeft = b - 1
	ki = Fn7103(m, v, Q, Q, d2, a5, a5, a5, a5, 28444360, d2)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		h = Q
		i = u
		j = a3
		k = v
		l = P
		n = a4
		o = 11
		goto a
	}
	d3 = ki
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	m.StepsLeft = b - 1
	Fn7386(m, a3)
	a = m.M
	b = m.StepsLeft
	goto aC
aE:
	d5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if d5 != 0 {
		goto dc
	}
	d6 = 28490624
dd:
	a7 = d6
	goto aF
dc:
	d6 = d5
	goto dd
aG:
	m.StepsLeft = b - 1
	kn = Fn11156(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		h = a6
		i = a7
		j = b6
		k = b7
		l = b8
		n = b9
		o = 12
		goto a
	}
	d7 = kn
	goto aH
aI:
	m.G0 = d + 176
	m.StepsLeft = b
	return
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	goto aL
aM:
	cf = 0
	ks = m.G1
	if ks == 2 {
		goto de
	}
	a9 = 25260939
	ch = d
	d8 = cf
df:
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	am = cf
dh:
	kH = m.G1
	if kH == 0 {
		goto di
	}
	ea = cf
	ci = d8
dj:
	kK = m.G1
	if kK == 0 {
		goto dk
	}
	an = ch
dl:
	kM = m.G1
	eb = 0
	if base.B2i32(kM == eb)|base.B2i32(am == eb) != 0 {
		goto dm
	}
	ed = a9
dn:
	kP = m.G1
	if kP == 0 {
		goto do
	}
	ba = ed
	ao = an
dp:
	kQ = m.G1
	if kQ == 0 {
		goto dq
	}
dr:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(am == 1) != 0 {
		goto ds
	}
	bb = ao
dt:
	kU = m.G1
	if kU == 0 {
		goto du
	}
	bc = ba
dv:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(am == 2) != 0 {
		goto dw
	}
	cj = bc
dx:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(am == 3) != 0 {
		goto dy
	}
dz:
	k1 = m.G1
	if k1 == 0 {
		goto dA
	}
dB:
	lb = m.G1
	if lb == 1 {
		h = a8
		i = ca
		j = cb
		k = cc
		l = cd
		n = ce
		o = 13
		goto a
	}
	goto aN
de:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(cg)))
	ky = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	a9 = kx
	ch = ky
	d8 = kz
	goto df
b:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bf
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bd
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ci
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 12
	goto dB
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	am = kG
	goto dh
di:
	kI = m.G0
	d9 = kI - 16
	m.G0 = d9
	m.StepsLeft = b - 1
	kJ = Fn10180(m)
	a = m.M
	b = m.StepsLeft
	ea = kJ
	ci = d9
	goto dj
dk:
	if ea != 0 {
		ba = a9
		ao = ch
		goto dp
	}
	kL = *(*int32)(unsafe.Add(a, _consts[55]))
	an = kL
	goto dl
dm:
	ec = 1
	m.StepsLeft = b - 1
	kN = Fn12649(m, 25398672, 34, ec, an)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == ec {
		bd = a9
		be = an
		bf = 0
		goto b
	}
	ed = kN
	goto dn
do:
	m.StepsLeft = b - 1
	Fn11446(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = ao
	goto dr
ds:
	m.StepsLeft = b - 1
	kS = Fn9379(m, ba, ao)
	a = m.M
	b = m.StepsLeft
	ee = 1
	kT = m.G1
	if kT == ee {
		bd = ba
		be = ao
		bf = ee
		goto b
	}
	bb = kS
	goto dt
du:
	kV = *(*int32)(unsafe.Add(a, _consts[98]))
	bc = kV
	goto dv
dw:
	m.StepsLeft = b - 1
	kX = Fn5054(m, bc, bb)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		bd = bc
		be = bb
		bf = 2
		goto b
	}
	cj = kX
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn5250(m, cj)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		bd = cj
		be = bb
		bf = 3
		goto b
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bh = ef
	goto aR
aS:
	cp = 0
	lf = m.G1
	if lf == 2 {
		goto dC
	}
	g = bh
	eg = cp
	eh = cp
dD:
	ln = m.G1
	if ln == 2 {
		goto dE
	}
	cr = cp
dF:
	lu = m.G1
	if lu == 0 {
		goto dG
	}
	bi = eg
	bj = eh
dH:
	lD = m.G1
	if lD == 0 {
		goto dI
	}
	bk = bj
dJ:
	lF = m.G1
	el = 0
	if base.B2i32(lF == el)|base.B2i32(cr == el) != 0 {
		goto dK
	}
dL:
	em = bk
dM:
	lH = m.G1
	if lH == 0 {
		goto dN
	}
	cs = bi
	ct = em
dO:
	lI = m.G1
	if lI == 0 {
		goto dP
	}
	cu = g
dQ:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(cr == 1) != 0 {
		goto dR
	}
g:
	lV = m.G1
	if lV == 1 {
		h = bh
		i = cl
		j = cm
		k = bg
		l = cn
		n = co
		o = 14
		goto a
	}
	goto aT
dC:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 12
	lj = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(cq)))
	ll = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	g = lk
	eg = lm
	eh = ll
	goto dD
v:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = es
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ep
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = eq
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	goto g
dE:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	cr = lt
	goto dF
dG:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(g+152))))
	if lv != 1 {
		goto w
	}
	lw = *(*int32)(unsafe.Add(a, uint32(g+116)))
	lx = *(*int32)(unsafe.Add(a, uint32(g+72)))
	m.StepsLeft = b - 1
	ly = Fn11906(m, lx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, lw, ly<<2)
	a = m.M
	b = m.StepsLeft
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(g+128))))
	if lz != 1 {
		goto w
	}
	lA = *(*int32)(unsafe.Add(a, uint32(g+120)))
	m.StepsLeft = b - 1
	Fn5717(m, lA)
	a = m.M
	b = m.StepsLeft
w:
	ei = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ei != 0 {
		goto dS
	}
dT:
	lB = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11582(m, lB)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ej != 0 {
		goto dU
	}
dV:
	lC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn11838(m, lC)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bi = ek
	bj = base.B2i32(ek == 0)
	goto dH
dS:
	m.StepsLeft = b - 1
	Fn11948(m, ei)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn12240(m, ej)
	a = m.M
	b = m.StepsLeft
	goto dV
dI:
	if bj != 0 {
		em = bj
		goto dM
	}
	lE = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bk = lE
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn9547(m, bk, bi)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		ep = g
		eq = bi
		er = bk
		es = 0
		goto v
	}
	goto dL
dN:
	en = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cs = en
	ct = base.B2i32(en == 0)
	goto dO
dP:
	if ct != 0 {
		goto g
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cu = lJ
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn9547(m, cu, cs)
	a = m.M
	b = m.StepsLeft
	eo = 1
	lL = m.G1
	if lL == eo {
		ep = cu
		eq = cs
		er = ct
		es = eo
		goto v
	}
	goto g
aU:
	lX = m.G1
	if lX == 2 {
		goto dW
	}
	cw = bg
dX:
	l6 = m.G1
	l7 = m.G1
	if l7 == 2 {
		goto dY
	}
	et = 0
dZ:
	if base.B2i32(l6 == 0)|base.B2i32(et == 0) != 0 {
		goto d0
	}
d1:
	mf = m.G1
	if mf == 0 {
		goto d2
	}
d3:
	mq = m.G1
	if mq == 1 {
		h = bh
		i = cl
		j = cm
		k = bg
		l = cn
		n = co
		o = 15
		goto a
	}
	goto aV
dW:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cw = l5
	goto dX
d4:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + eu
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = cw
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + eu
	goto d3
dY:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	et = md
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5248(m, cw, 6, 10)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto d4
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, D, e, r, f, s, t, g, u, d, j, v, k, w, x int32
	var y, l, n, z, o, A, i, B, c, h, E, C int32
	p = l1 & 255
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn12691(m, l0)
	b = m.M
	a = m.StepsLeft
	h = D + l0
c:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == l1&255 {
		goto f
	}
	C = 0
g:
	m.StepsLeft = a
	return C
a:
	h = c
	goto c
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	v = -2139062144
	if (16843008-j|j)&v != v {
		o = d
		goto d
	}
	k = d
	w = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w ^ p*16843009
	y = -2139062144
	if (16843008-x|x)&y != y {
		o = k
		goto d
	}
	l = k + 4
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	z = -2139062144
	if (16843008-n|n)&z == z {
		k = l
		w = n
		goto h
	}
	o = l
d:
	A = o - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = A + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B == 0 {
		c = i
		goto a
	}
	if B != l1&255 {
		A = i
		goto i
	}
	c = i
	goto a
j:
	e = l0 + 1
	if e&3 == 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r == 0 {
		c = e
		goto a
	}
	if r == l1&255 {
		c = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 0 {
		c = f
		goto a
	}
	if s == l1&255 {
		c = f
		goto a
	}
	t = 3
	g = l0 + t
	if g&t == 0 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u == 0 {
		c = g
		goto a
	}
	if u == l1&255 {
		c = g
		goto a
	}
	d = l0 + 4
	goto b
e:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto n
	}
	if q != l1&255 {
		goto j
	}
	h = l0
	goto c
n:
	h = l0
	goto c
k:
	d = e
	goto b
l:
	d = f
	goto b
m:
	d = g
	goto b
f:
	C = h
	goto g
}
