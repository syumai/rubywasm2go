package p102

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p92"
	"math"
	"unsafe"
)

func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bI, bJ, bK, bL, bM, d, bN, bO, bP, bQ, bR, bS, bT, c, w int32
	var aK, aL, j, U, aM, bU, bV, bW, bX, bY, bZ, b0, x, b1, V, b2 int32
	var y, k, b3, aN, aO, aP, aQ, l, aR, aS, b4, b5, b6, b7, z, W int32
	var aT, X, aU, aV, aW, Y, aX, aY, b8, aZ, a0, a1, a2, Z, aa, ab int32
	var A, n, ac, b9, a3, ca, cb, ad, cc, ae, cd, a4, e, o, af, h int32
	var a5, s, ag, t, a6, ah, ai, a7, ce, cf, a8, aj, a9, ba, bb, cg int32
	var bc, ak, ch, al, am, ci, B, bd, p, be, bf, C, bg, cj, ck, an int32
	var D, f, bh, bi, cl, cm, ao, cn, co, cp, cq, cr, cs, bj, bk, ct int32
	var bl, bm, bn, cu, cv, cw, E, ap, aq, q, F, cx, G, cy, cz, cA int32
	var cB, cC, u, cD, cE, cF, cG, ar, as, bo, bp, cH, cI, cJ, cK, cL int32
	var cM, cN, bq, cO, cP, at, H, au, I, cQ, br, cR, cS, J, cT, bs int32
	var cU, cV, cW, cX, cY, cZ, v, c0, c1, c2, bt, c3, c4, av, c5, c6 int32
	var K, c7, bu, c8, c9, da, db, dc, L, dd, de, df, dg, aw, ax, ay int32
	var bv, dh, di, dj, dk, dl, dm, dn, bw, do, dp, r, az, N, O, dq int32
	var bx, by, dr, ds, P, dt, bz, du, bA, dv, dw, dx, dy, dz, dA, Q int32
	var dB, dC, dD, bB, dE, bC, dF, bD, dG, dH, bE, dI, dJ, R, dK, bF int32
	var S, dL, aA, aB, aC, aD, aE, aF, dM, dN, dO, dP, dQ, dR, g, dS int32
	var dT, dU int32
	var dV, aG, T, dW, aH, dX, bG, bH, aI, aJ int64
	i = 0
	bI = m.G1
	if bI == 2 {
		goto h
	}
	c = l0
	w = l1
	aK = i
	aL = i
	j = i
	U = i
	aM = i
	aG = 0
i:
	bU = m.G1
	if bU == 2 {
		goto j
	}
	x = i
k:
	b1 = m.G1
	if b1 != 0 {
		goto l
	}
	V = base.B2i32(c == 0)
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	ab = w
	A = aK
	n = aL
	ac = V
o:
	b9 = m.G1
	a3 = 0
	if base.B2i32(b9 == a3)|base.B2i32(x == a3) != 0 {
		goto p
	}
	ad = ab
q:
	cc = m.G1
	if cc != 0 {
		goto r
	}
	ae = base.B2i32(ad == 0)
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	E = ae
	ap = A
	aq = n
	q = j
	F = U
	T = aG
u:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
	aI = T
w:
	c4 = m.G1
	if c4 != 0 {
		goto x
	}
	av = base.B2i32(aI < 0)
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	K = av
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(x == 2) != 0 {
		goto B
	}
	bC = K
C:
	dF = m.G1
	bD = 0
	if base.B2i32(dF == bD)&base.B2i32(bD <= bC) != 0 {
		S = q
		goto a
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	bE = q
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
H:
	R = bE
b:
	dK = m.G1
	if dK != 0 {
		goto I
	}
	bF = -1
J:
	S = bF
a:
	dL = m.G1
	if dL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dV = *(*int64)(unsafe.Add(a, uint32(d)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bN
	w = bT
	aK = bO
	aL = bP
	j = bQ
	U = bR
	aM = bS
	aG = dV
	goto i
c:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aF
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aJ
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	m.StepsLeft = b
	return 0
j:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	x = b0
	goto k
l:
	V = aM
	goto m
n:
	if V != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 0 <= k {
		goto L
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	R = j
	goto b
L:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aN = 0
	aO = base.B2i32(b3&1 == aN)
	if aO == aN {
		goto M
	}
	if k == 0 {
		goto N
	}
	aP = k & 3
	aQ = 0
	if 4 <= uint32(k) {
		goto O
	}
	aV = y
	aW = aQ
P:
	Y = aV
	aX = aP
	aY = aW
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aZ = b8 + aY*65587
	a0 = 1
	a1 = Y + a0
	a2 = aX - a0
	if a2 != 0 {
		Y = a1
		aX = a2
		aY = aZ
		goto Q
	}
	Z = a1
	aa = aZ
e:
	ab = Z
	A = aa
	n = k
	ac = y
	goto o
M:
	*(*int32)(unsafe.Add(a, _consts[0])) = 63
	R = j
	goto b
N:
	Z = aO
	aa = 0
	goto e
O:
	l = y
	aR = aQ
	aS = k & 2147483644
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = 65587
	W = b4 + (b5+(b6+(b7+aR*z)*z)*z)*z
	aT = 4
	X = l + aT
	aU = aS - aT
	if aU != 0 {
		l = X
		aR = W
		aS = aU
		goto R
	}
	if aP == 0 {
		Z = X
		aa = W
		goto e
	}
	aV = X
	aW = W
	goto P
p:
	m.StepsLeft = b - 1
	ca = Fn257(m, c, A)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aA = ab
		aB = A
		aC = n
		aD = j
		aE = U
		aJ = aG
		aF = 0
		goto c
	}
	ad = ca
	goto q
r:
	ae = ad
	goto s
t:
	if ae != 0 {
		bE = j
		goto F
	}
	a4 = -1
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+44)))
	if e < 2 {
		S = a4
		goto a
	}
	o = c + 44
	af = 0
	h = af
	a5 = 1024
	s = af
	ag = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = c + s
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(t+46))))
	if a5-a6 == n {
		goto T
	}
U:
	bb = 2
	cg = int32(*(*int16)(unsafe.Add(a, uint32(t+48))))
	if h+3 < e {
		h = h + bb
		a5 = cg
		s = s + 4
		ag = ag + bb
		goto S
	}
	S = a4
	goto a
V:
	bc = 1
	ak = h + bc
	if ak < e-bc {
		goto W
	}
	bl = s
	bm = ak
	bn = e
X:
	cu = bn - 2
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = cw
	ap = bl
	aq = bm
	q = 0
	F = o
	T = base.I64_extend_i32_s(cv << 10)
	goto u
T:
	if n != 0 {
		goto Y
	}
Z:
	ba = 0
aa:
	if ba == 0 {
		goto V
	}
	goto U
Y:
	ah = ac
	ai = a6 + o
	a7 = n
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a8 = ce - cf
	if a8 != 0 {
		ba = a8
		goto aa
	}
	aj = 1
	a9 = a7 - aj
	if a9 != 0 {
		ah = ah + aj
		ai = ai + aj
		a7 = a9
		goto ab
	}
	goto Z
W:
	if s != 0 {
		goto ac
	}
	al = 1024
ad:
	am = int32(*(*int16)(unsafe.Add(a, uint32(t+48))))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(o+e<<1))))
	B = am - ci
	if B != 0 {
		goto ae
	}
af:
	bd = 3
	p = al - am
	be = e ^ 2
	if (be-h)&bd != 0 {
		goto ag
	}
	D = ak
ah:
	if 3 <= uint32(e-h-bd) {
		goto ai
	}
	bk = D
aj:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	bl = p
	bm = bk
	bn = ct
	goto X
ac:
	ch = int32(*(*int16)(unsafe.Add(a, uint32(t+44))))
	al = ch
	goto ad
ae:
	base.MemoryCopy(m, al+o-B, am+o-B, B)
	goto af
ag:
	bf = 0
	C = t + 46
	bg = bf
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	ck = p + cj
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ck)
	an = bg - 1
	if bf-(ag+be)&3 != an {
		C = C + 2
		bg = an
		goto ak
	}
	D = h - an + 1
	goto ah
ai:
	f = D<<1 + c
	bh = e + (D ^ -1)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = f + 48
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	cm = cl + p
	*(*uint16)(unsafe.Add(a, uint32(f+44))) = uint16(cm)
	ao = f + 50
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(f+54))))
	cp = p + co
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cp)
	cq = p + cn
	*(*uint16)(unsafe.Add(a, uint32(f+46))) = uint16(cq)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f+52))))
	cs = p + cr
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(cs)
	bj = bh - 4
	if bj != 0 {
		f = f + 8
		bh = bj
		goto al
	}
	bk = ao
	goto aj
v:
	G = 0
	cy = m.G1
	if cy == 2 {
		goto am
	}
	ar = E
	aH = T
	as = G
	bo = G
	bp = G
an:
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	bq = G
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	H = as
	au = bo
	I = bp
ar:
	cQ = m.G1
	br = 0
	if base.B2i32(cQ == br)|base.B2i32(bq == br) != 0 {
		goto as
	}
	J = H
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	c3 = m.G1
	if c3 == bt {
		aA = E
		aB = ap
		aC = aq
		aD = q
		aE = F
		aJ = T
		aF = bt
		goto c
	}
	aI = bH
	goto w
am:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	dW = *(*int64)(unsafe.Add(a, uint32(u)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ar = cD
	aH = dW
	as = cE
	bo = cG
	bp = cF
	goto an
av:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = au
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	bH = 0
	goto f
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	bq = cN
	goto ap
aq:
	cP = m.G0
	at = cP - 16
	m.G0 = at
	H = as & 255
	au = at + 8
	I = at
	goto ar
as:
	m.StepsLeft = b - 1
	cR = Fn12535(m, ar, aH, H, au)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto av
	}
	J = cR
	goto at
au:
	if J != 0 {
		goto aw
	}
	dX = *(*int64)(unsafe.Add(a, uint32(I)+8))
	bG = dX
ax:
	m.G0 = I + 16
	bH = bG
	goto f
aw:
	if J == 76 {
		goto ay
	}
	bs = J
az:
	*(*int32)(unsafe.Add(a, _consts[0])) = bs
	bG = -1
	goto ax
ay:
	bs = 70
	goto az
x:
	av = E
	goto y
z:
	if av != 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c6
	goto A
B:
	bu = 0
	c8 = m.G1
	if c8 == 2 {
		goto aA
	}
	aw = K
	ax = F
	ay = 1024
	bv = bu
aB:
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	bw = bu
aD:
	do = m.G1
	if do == 0 {
		goto aE
	}
	az = ax
	N = ay
	O = bv
aF:
	dq = m.G1
	bx = 0
	if base.B2i32(dq == bx)|base.B2i32(bw == bx) != 0 {
		goto aG
	}
	P = N
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		aA = K
		aB = ap
		aC = aq
		aD = q
		aE = F
		aJ = aI
		aF = 2
		goto c
	}
	bC = bB
	goto C
aA:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	de = *(*int32)(unsafe.Add(a, uint32(L)+4))
	df = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aw = dd
	ax = de
	ay = df
	bv = dg
	goto aB
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bB = 0
	goto g
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bw = dn
	goto aD
aE:
	dp = m.G0
	r = dp - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ax
	az = r + 8
	N = r + 4
	O = r
	goto aF
aG:
	by = 1
	m.StepsLeft = b - 1
	dr = Fn12538(m, aw, az, by, N)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == by {
		goto aJ
	}
	P = dr
	goto aH
aI:
	if P != 0 {
		goto aK
	}
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bA = du
aL:
	m.G0 = O + 16
	bB = bA
	goto g
aK:
	if P == 76 {
		goto aM
	}
	bz = P
aN:
	*(*int32)(unsafe.Add(a, _consts[0])) = bz
	bA = -1
	goto aL
aM:
	bz = 8
	goto aN
E:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dH | 2
	R = q
	goto b
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ | 2
	goto H
I:
	bF = R
	goto J
K:
	m.StepsLeft = b
	return S
}
func Fn437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bX, bY, bZ, b0, b1, z, b2, b3, b4, b5, b6, b7, b8, c, A int32
	var w, aV, x, y, aW, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aX int32
	var ci, Y, J, cj, aY, ck, cl, B, cm, aZ, cn, co, a0, cp, av, cq int32
	var d, cr, a1, a2, a3, a4, C, a5, aw, D, cs, K, a6, ax, ay, az int32
	var ct, cu, cv, L, a7, cw, a8, cx, N, cy, a9, ba, aA, Z, e, O int32
	var cz, aa, aB, aC, cA, cB, cC, bb, cD, bc, bd, cE, be, f, ab, cF int32
	var cG, cH, r, cI, cJ, cK, aD, cL, cM, s, bf, cN, cO, cP, aE, cQ int32
	var H, cR, cS, cT, cU, cV, cW, ac, cX, bg, cY, ad, cZ, c0, c1, c2 int32
	var c3, ae, c4, c5, c6, h, bh, bi, c7, c8, c9, da, db, dc, dd, bj int32
	var de, df, bk, bl, af, bm, t, dg, dh, di, aF, bn, bo, P, bp, bq int32
	var aG, br, bs, dj, bt, bu, aH, dk, bv, dl, dm, bw, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, ag, dz, dA, dB, dC, dD, dE, dF int32
	var ah, u, dG, bx, dH, ai, dI, dJ, dK, dL, dM, aj, dN, dO, dP, i int32
	var by, bz, dQ, dR, dS, dT, dU, dV, dW, bA, dX, dY, bB, bC, ak, bD int32
	var v, dZ, d0, d1, aI, bE, bF, Q, bG, bH, aJ, bI, bJ, d2, bK, bL int32
	var aK, d3, bM, d4, d5, bN, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, al, ei, ej, ek, el, em, en, E, eo, ep, eq, R, er, es int32
	var et, am, eu, an, ev, bO, ew, ao, ex, bP, ey, ez, aL, eA, bQ, bR int32
	var aM, eB, aN, bS, bT, bU, aO, ap, aP, aQ, aR, aS, eC, I, S, T int32
	var U, V, W, eD, eE, eF, aq, X, ar, as, at, au, eG, eH, eI, j int32
	var k, l, n, o, p, q, eJ, eK, eL, eM, eN, eO, F, eP, eQ, eR int32
	var eS, aT, eT, bV, eU, aU, eV, bW float64
	G = 0
	bX = m.G1
	if bX == 2 {
		goto i
	}
	c = l0
	A = l1
	w = G
	aV = G
	x = G
	y = G
	aW = G
j:
	b9 = m.G1
	if b9 == 2 {
		goto k
	}
	g = G
l:
	cg = m.G1
	if cg == 0 {
		goto m
	}
	Y = aV
	J = aW
n:
	cj = m.G1
	aY = 0
	if base.B2i32(cj == aY)|base.B2i32(g == aY) != 0 {
		goto o
	}
	B = Y
p:
	cm = m.G1
	if B != 0 {
		goto q
	}
	aZ = 1
r:
	if aZ != 0 {
		goto s
	}
	d = A
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	C = w
	a5 = B
	aw = x
	D = y
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	ay = a5
	az = aw
x:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	L = ay
	a7 = az
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	aA = C
	Z = L
	e = a7
	O = D
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	aC = aA
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	bb = aC
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	f = bb
	ab = Z
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	r = O
N:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	aD = ab
P:
	cL = m.G1
	cM = m.G1
	if cM != 0 {
		goto Q
	}
	s = base.B2i32(aD == r)
R:
	if s != 0 {
		goto S
	}
	bf = 1
T:
	if bf != 0 {
		goto U
	}
	H = d
V:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 8) != 0 {
		goto Y
	}
Z:
	cV = m.G1
	if cV == 0 {
		goto aa
	}
	ac = c
ab:
	cX = m.G1
	if ac != 0 {
		goto ac
	}
	bg = 1
ad:
	if bg != 0 {
		goto ae
	}
af:
	dD = m.G1
	if dD == 0 {
		goto ag
	}
	ah = ac
	u = H
ah:
	dG = m.G1
	if ah != 0 {
		goto ai
	}
	bx = 1
aj:
	if bx != 0 {
		goto ak
	}
al:
	em = m.G1
	if em == 0 {
		goto am
	}
	E = ah
an:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 11) != 0 {
		goto ao
	}
	R = e
ap:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
	am = f
ar:
	eu = m.G1
	if eu != 0 {
		goto as
	}
	an = base.B2i32(E&u&1 == 0)
at:
	ev = m.G1
	if ev == 0 {
		goto au
	}
	ao = E
av:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 13) != 0 {
		goto aw
	}
	aL = ao
ax:
	eA = m.G1
	if eA != 0 {
		goto ay
	}
	bQ = base.B2i32(aL != 0)
az:
	bR = aL
	aM = bQ
aA:
	eB = m.G1
	if eB == 0 {
		goto aB
	}
	bT = bR
	bU = aM
aC:
	aO = bT
	ap = bU
	aP = am
	aQ = an
	aR = R
	aS = r
d:
	eC = m.G1
	if eC == 0 {
		goto aD
	}
	I = aO
	S = ap
	T = aP
	U = aQ
	V = aR
	W = aS
b:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 14) != 0 {
		goto aE
	}
aF:
	eF = m.G1
	if eF == 0 {
		goto aG
	}
	aq = I
	X = S
	ar = T
	as = U
	at = V
	au = W
c:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 15) != 0 {
		goto aH
	}
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = b2
	A = b8
	w = b3
	aV = b4
	x = b5
	y = b6
	aW = b7
	goto j
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = q
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = J
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 28
	m.StepsLeft = b
	return 0
k:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto l
m:
	ch = m.G0
	aX = ch - 16
	m.G0 = aX
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = ci
	J = aX
	goto n
o:
	m.StepsLeft = b - 1
	ck = Fn7665(m, A, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		j = c
		k = A
		l = w
		n = Y
		o = x
		p = y
		q = 0
		goto a
	}
	B = ck
	goto p
q:
	aZ = cm
	goto r
s:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 1) != 0 {
		goto aK
	}
	av = A
aL:
	cq = m.G1
	if cq == 0 {
		aO = c
		ap = av
		aP = w
		aQ = B
		aR = x
		aS = y
		goto d
	}
	d = av
	goto t
aK:
	m.StepsLeft = b - 1
	co = Fn519(m, c, A)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cp = m.G1
	if cp == a0 {
		j = c
		k = A
		l = w
		n = B
		o = x
		p = y
		q = a0
		goto a
	}
	av = co
	goto aL
u:
	if c == 0 {
		I = c
		S = d
		T = w
		U = B
		V = x
		W = y
		goto b
	}
	if c&3 != 0 {
		I = c
		S = d
		T = w
		U = B
		V = x
		W = y
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(a1&31 != 12)
	if a1&31 != 12 {
		I = c
		S = d
		T = w
		U = a2
		V = x
		W = y
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = a3 & -2
	C = a3
	a5 = a2
	aw = a4
	D = a4
	goto v
w:
	K = aw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = base.B2i32(K == 25603540)
	if K == 25603540 {
		L = a6
		a7 = K
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if ax != 0 {
		K = ax
		goto aM
	}
	ay = a6
	az = ax
	goto x
y:
	m.StepsLeft = b - 1
	Fn5129(m, D, 25603540)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = c
		k = d
		l = C
		n = ay
		o = az
		p = D
		q = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a8 = c + 20
	if C&1 == 0 {
		goto aN
	}
	N = a8
aO:
	if d == 0 {
		aq = c
		X = d
		ar = C
		as = L
		at = N
		au = D
		goto c
	}
	if d&3 != 0 {
		aq = c
		X = d
		ar = C
		as = L
		at = N
		au = D
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy&31 != 12 {
		aq = c
		X = d
		ar = C
		as = L
		at = N
		au = D
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = a9 & -2
	aA = ba
	Z = ba
	e = N
	O = a9
	goto D
aN:
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	N = cx
	goto aO
E:
	aa = aA
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 25603540 {
		bb = aa
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aB != 0 {
		aa = aB
		goto aP
	}
	aC = aB
	goto F
G:
	m.StepsLeft = b - 1
	Fn5129(m, Z, 25603540)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = c
		k = d
		l = aC
		n = Z
		o = e
		p = O
		q = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bc = d + 20
	bd = O & 1
	if bd != 0 {
		goto aQ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = cE
aR:
	f = be
	ab = bd
	goto L
aQ:
	be = bc
	goto aR
M:
	m.StepsLeft = b - 1
	cG = Fn512(m, e)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = c
		k = d
		l = f
		n = ab
		o = e
		p = O
		q = 4
		goto a
	}
	r = cG
	goto N
O:
	m.StepsLeft = b - 1
	cJ = Fn512(m, f)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = d
		l = f
		n = ab
		o = e
		p = r
		q = 5
		goto a
	}
	aD = cJ
	goto P
Q:
	s = aD
	goto R
S:
	bf = cL
	goto T
U:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 6) != 0 {
		goto aS
	}
	aE = d
aT:
	cQ = m.G1
	if cQ == 0 {
		aO = c
		ap = aE
		aP = f
		aQ = s
		aR = e
		aS = r
		goto d
	}
	H = aE
	goto V
aS:
	m.StepsLeft = b - 1
	cO = Fn519(m, c, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = d
		l = f
		n = s
		o = e
		p = r
		q = 6
		goto a
	}
	aE = cO
	goto aT
W:
	m.StepsLeft = b - 1
	Fn518(m, c, e)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = c
		k = H
		l = f
		n = s
		o = e
		p = r
		q = 7
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn518(m, H, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = H
		l = f
		n = s
		o = e
		p = r
		q = 8
		goto a
	}
	goto Z
aa:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = base.B2i32(cW&128 == 0)
	goto ab
ac:
	bg = cX
	goto ad
ae:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 9) != 0 {
		goto aU
	}
aV:
	goto af
aU:
	ad = 0
	cZ = m.G1
	if cZ == 2 {
		goto aW
	}
	h = e
	bh = ad
	bi = ad
	aT = float64(0)
aX:
	c7 = m.G1
	if c7 == 2 {
		goto aY
	}
	bj = ad
aZ:
	de = m.G1
	if de == 0 {
		goto a0
	}
	af = bh
	bm = ad
	t = bi
a1:
	dg = m.G1
	if dg == 0 {
		goto a2
	}
	aH = af
a3:
	dk = m.G1
	bv = 0
	if base.B2i32(dk == bv)|base.B2i32(bj == bv) != 0 {
		goto a4
	}
	bV = aT
a5:
	dm = m.G1
	if dm == 0 {
		goto a6
	}
e:
	ds = m.G1
	if ds == 0 {
		goto a7
	}
f:
	dC = m.G1
	if dC == 1 {
		j = ac
		k = H
		l = f
		n = s
		o = e
		p = r
		q = 9
		goto a
	}
	goto aV
aW:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(ae)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = c4
	bh = c6
	bi = c5
	aT = eS
	goto aX
a8:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(ag)+12)) = aT
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	goto f
aY:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bj = dd
	goto aZ
a0:
	df = m.G0
	bk = df - 16
	m.G0 = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bl
	bm = bl & 4
	t = bk
	goto a1
a2:
	if bm != 0 {
		goto e
	}
	if af&2 != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af | 2
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = 63
	bo = *(*int32)(unsafe.Add(a, uint32(h)+28))
	P = aF&bn - bo + int32(uint32(aF)>>12)&31*3600 + int32(uint32(aF)>>6)&bn*60
	bp = 86400
	if 86399 < uint32(P) {
		goto ba
	}
	bq = P
bb:
	if P < 0 {
		goto bc
	}
	aG = bq
bd:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	br = aG
	bs = bo
be:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = br + bs
	if bt < 0 {
		goto bf
	}
	bu = base.B2i32(86399 < uint32(bt))
bg:
	aH = dj + bu
	goto a3
a9:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	di = *(*int32)(unsafe.Add(a, uint32(h)+24))
	br = di
	bs = dh
	goto be
ba:
	bq = P - bp
	goto bb
bc:
	aG = P + bp
	goto bd
bf:
	bu = -1
	goto bg
a4:
	m.StepsLeft = b - 1
	eT = Fn510(m, h)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto a8
	}
	bV = eT
	goto a5
a6:
	bw = 4
	m.StepsLeft = b - 1
	Fn508(m, aH, bV, t+12, t+8, t+bw)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = do | bw
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dp&131071 | dq<<22 | dr<<17
	goto e
a7:
	m.G0 = t + 16
	goto f
ag:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ah = base.B2i32(dF&128 == 0)
	u = dE
	goto ah
ai:
	bx = dG
	goto aj
ak:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
bi:
	goto al
bh:
	ai = 0
	dI = m.G1
	if dI == 2 {
		goto bj
	}
	i = f
	by = ai
	bz = ai
	aU = float64(0)
bk:
	dQ = m.G1
	if dQ == 2 {
		goto bl
	}
	bA = ai
bm:
	dX = m.G1
	if dX == 0 {
		goto bn
	}
	ak = by
	bD = ai
	v = bz
bo:
	dZ = m.G1
	if dZ == 0 {
		goto bp
	}
	aK = ak
bq:
	d3 = m.G1
	bM = 0
	if base.B2i32(d3 == bM)|base.B2i32(bA == bM) != 0 {
		goto br
	}
	bW = aU
bs:
	d5 = m.G1
	if d5 == 0 {
		goto bt
	}
g:
	eb = m.G1
	if eb == 0 {
		goto bu
	}
h:
	el = m.G1
	if el == 1 {
		j = ah
		k = u
		l = f
		n = s
		o = e
		p = r
		q = 10
		goto a
	}
	goto bi
bj:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eU = *(*float64)(unsafe.Add(a, uint32(aj)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i = dN
	by = dP
	bz = dO
	aU = eU
	goto bk
bv:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(al))) = i
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(al)+12)) = aU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	goto h
bl:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bA = dW
	goto bm
bn:
	dY = m.G0
	bB = dY - 16
	m.G0 = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = bC
	bD = bC & 4
	v = bB
	goto bo
bp:
	if bD != 0 {
		goto g
	}
	if ak&2 != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak | 2
	aI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bE = 63
	bF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Q = aI&bE - bF + int32(uint32(aI)>>12)&31*3600 + int32(uint32(aI)>>6)&bE*60
	bG = 86400
	if 86399 < uint32(Q) {
		goto bx
	}
	bH = Q
by:
	if Q < 0 {
		goto bz
	}
	aJ = bH
bA:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aJ
	bI = aJ
	bJ = bF
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = bI + bJ
	if bK < 0 {
		goto bC
	}
	bL = base.B2i32(86399 < uint32(bK))
bD:
	aK = d2 + bL
	goto bq
bw:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bI = d1
	bJ = d0
	goto bB
bx:
	bH = Q - bG
	goto by
bz:
	aJ = Q + bG
	goto bA
bC:
	bL = -1
	goto bD
br:
	m.StepsLeft = b - 1
	eV = Fn510(m, i)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto bv
	}
	bW = eV
	goto bs
bt:
	bN = 4
	m.StepsLeft = b - 1
	Fn508(m, aK, bW, v+12, v+8, v+bN)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d7 | bN
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d8&131071 | d9<<22 | ea<<17
	goto g
bu:
	m.G0 = v + 16
	goto h
am:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = en
	goto an
ao:
	m.StepsLeft = b - 1
	ep = Fn503(m, e)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = E
		k = u
		l = f
		n = s
		o = e
		p = r
		q = 11
		goto a
	}
	R = ep
	goto ap
aq:
	m.StepsLeft = b - 1
	es = Fn503(m, f)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = E
		k = u
		l = f
		n = s
		o = R
		p = r
		q = 12
		goto a
	}
	am = es
	goto ar
as:
	an = s
	goto at
au:
	if an != 0 {
		*(*int32)(unsafe.Add(a, uint32(J))) = E
		ew = *(*int32)(unsafe.Add(a, _consts[2]))
		ao = ew
		goto av
	}
	bO = E ^ u
	bR = bO
	aM = base.B2i32(uint32(bO) < 2)
	goto aA
aw:
	bP = 1
	m.StepsLeft = b - 1
	ey = Fn10905(m, u, ao, bP, J)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bP {
		j = ao
		k = u
		l = am
		n = an
		o = R
		p = r
		q = 13
		goto a
	}
	aL = ey
	goto ax
ay:
	bQ = u
	goto az
aB:
	if am == R {
		goto bE
	}
	aN = 0
bF:
	if aM != 0 {
		goto bG
	}
	bS = 0
bH:
	bT = aN
	bU = bS
	goto aC
bE:
	aN = 6
	goto bF
bG:
	bS = aN
	goto bH
aD:
	m.G0 = J + 16
	m.StepsLeft = b
	return ap
aE:
	m.StepsLeft = b - 1
	Fn5130(m, I, 25261833)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = I
		k = S
		l = T
		n = U
		o = V
		p = W
		q = 14
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5130(m, X, 25261833)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = aq
		k = X
		l = ar
		n = as
		o = at
		p = au
		q = 15
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cw, cx, cy, cz, cA, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, y, U, V, bm, bn, W, z, A, B, G, cL, cM, cN, cO, cP int32
	var cQ, cR, h, cS, cT, bo, L, e, cU, cV, bp, bq, aF, ag, ah, cW int32
	var X, br, aG, aH, aI, cX, bs, cY, cZ, bt, N, c0, bu, c1, aJ, bv int32
	var c, ai, aj, c2, bw, c3, ak, c4, c5, c6, c7, c8, al, c9, da, db int32
	var d, bx, by, dc, dd, de, df, dg, dh, di, bz, dj, dk, bA, bB, am int32
	var bC, C, dl, dm, dn, aK, bD, bE, Y, bF, bG, aL, bH, bI, do, bJ int32
	var bK, aM, dp, bL, dq, dr, bM, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, an, dE, dF, dG, bN, dH, dI, dJ, bO, O, dK, dL, ao int32
	var k, dM, bP, aN, dN, bQ, aO, aP, H, P, f, dO, dP, dQ, aQ, bR int32
	var dR, l, bS, dS, bT, bU, bV, bW, dT, dU, aR, aS, dV, bX, bY, bZ int32
	var b0, dW, dX, aT, b1, b2, b3, b4, b5, dY, b6, b7, aU, aV, aW, aX int32
	var aY, dZ, d0, d1, d2, b8, D, aZ, a0, a1, a2, a3, d3, b9, ca, d4 int32
	var a4, Z, a5, ap, E, d5, d6, a6, cb, d7, Q, cc, a7, a8, cd, ce int32
	var cf, d8, aa, ab, a9, ac, d9, ea, eb, ec, cg, ch, ci, cj, ba, bb int32
	var ed, ee, R, I, bc, J, K, ef, S, eg, aq, eh, ei, ej, ek, el int32
	var ar, em, en, eo, ck, cl, cm, ep, eq, er, es, et, eu, ev, bd, ew int32
	var ex, be, cn, ey, as, at, bf, ez, co, eA, eB, F, eC, bg, eD, eE int32
	var eF, cp, eG, eH, cq, cr, cs, eI, eJ, eK, eL, eM, eN, au, eO, eP int32
	var eQ, ct, eR, bh, eS, cu, av, bi, eT, eU, eV, ad, eW, eX, eY, aw int32
	var ax, ay, az, aA, aB, aC, aD, eZ, e0, e1, n, o, p, q, r, s int32
	var t, u, v, e2, e3, e4, e5, e6, e7, i, e8, e9, fa int32
	var fb, w, fc, bj, fd, cv, fe, ae, bk, af, T, ff, bl, aE, x float64
	var fg float32
	j = 0
	cw = m.G1
	if cw == 2 {
		goto j
	}
	y = l0
	U = j
	V = j
	bm = j
	bn = j
	W = j
	z = j
	A = j
	w = float64(0)
	B = j
	G = j
k:
	cL = m.G1
	if cL == 2 {
		goto l
	}
	h = j
m:
	cS = m.G1
	if cS == 0 {
		goto n
	}
	L = bm
	e = bn
o:
	cU = m.G1
	if cU == 0 {
		goto p
	}
	aF = U
	ag = V
	ah = L
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	aH = aF
	aI = W
s:
	cX = m.G1
	bs = 0
	if base.B2i32(cX == bs)|base.B2i32(h == bs) != 0 {
		goto t
	}
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	bt = aH
	N = aI
w:
	c0 = m.G1
	if c0 == 0 {
		goto x
	}
	c = bt
	ai = ag
	aj = ah
y:
	c2 = m.G1
	if aj != 0 {
		goto z
	}
	bw = 1
A:
	if bw != 0 {
		goto B
	}
	O = ai
C:
	dK = m.G1
	if dK == 0 {
		goto D
	}
	ao = aj
	k = G
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	aO = O
	aP = ao
	H = z
	P = A
	f = B
G:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	ae = w
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = aO
	aV = aP
	aW = H
	aX = P
	bk = ae
	aY = f
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	b8 = aU
O:
	D = b8
	aZ = aV
	a0 = N
	a1 = aW
	a2 = aX
	af = bk
	a3 = aY
d:
	d3 = m.G1
	if d3 == 0 {
		goto P
	}
	a4 = aZ
	Z = a0
	a5 = a1
	ap = a2
	E = a3
Q:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
	aa = D
	ab = a4
	a9 = Z
	ac = a5
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	ba = a9
	bb = ap
W:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	R = aa
	I = ab
	bc = ba
	J = ac
	K = bb
e:
	ef = m.G1
	if ef == 0 {
		goto Z
	}
	S = bc
	T = af
aa:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
	bh = c
ac:
	eS = m.G1
	if eS == 0 {
		goto ad
	}
	bi = bh
ae:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	ad = bi
ag:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	eY = m.G1
	if eY == 0 {
		goto aj
	}
	aw = ad
	ax = R
	ay = I
	az = S
	aA = J
	aB = K
	aE = T
	aC = E
	aD = k
c:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 48
	cA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fb = *(*float64)(unsafe.Add(a, uint32(g)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = cB
	U = cK
	V = cC
	bm = cD
	bn = cE
	W = cF
	z = cG
	A = cH
	w = fb
	B = cI
	G = cJ
	goto k
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = v
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 48
	m.StepsLeft = b
	return 0
l:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h = cR
	goto m
n:
	cT = m.G0
	bo = cT - 32
	m.G0 = bo
	L = base.B2i32(y == 0)
	e = bo
	goto o
p:
	if L != 0 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aE = w
		aC = B
		aD = G
		goto c
	}
	if y&3 != 0 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aE = w
		aC = B
		aD = G
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if cV&31 != 12 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aE = w
		aC = B
		aD = G
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bq = bp & -2
	aF = bq
	ag = bp
	ah = bq
	goto q
r:
	X = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = base.B2i32(X == 25603540)
	if X == 25603540 {
		bt = X
		N = br
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if aG != 0 {
		X = aG
		goto an
	}
	aH = aG
	aI = br
	goto s
t:
	m.StepsLeft = b - 1
	Fn5129(m, ah, 25603540)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		n = aH
		o = ag
		p = ah
		q = aI
		r = z
		s = A
		x = w
		t = B
		u = G
		v = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = y + 20
	if ag&1 == 0 {
		goto ao
	}
	aJ = bu
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = aJ
	ai = bv
	aj = base.B2i32(bv&128 == 0)
	goto y
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aJ = c1
	goto ap
z:
	bw = c2
	goto A
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto aq
	}
ar:
	dI = m.G1
	if dI != 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = dJ
at:
	O = bO
	goto C
aq:
	ak = 0
	c4 = m.G1
	if c4 == 2 {
		goto au
	}
	d = c
	bx = ak
	by = ak
	bj = float64(0)
av:
	dc = m.G1
	if dc == 2 {
		goto aw
	}
	bz = ak
ax:
	dj = m.G1
	if dj == 0 {
		goto ay
	}
	am = bx
	bC = ak
	C = by
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	aM = am
aB:
	dp = m.G1
	bL = 0
	if base.B2i32(dp == bL)|base.B2i32(bz == bL) != 0 {
		goto aC
	}
	cv = bj
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
f:
	dx = m.G1
	if dx == 0 {
		goto aF
	}
g:
	bN = 1
	dH = m.G1
	if dH == bN {
		n = c
		o = ai
		p = aj
		q = N
		r = z
		s = A
		x = w
		t = B
		u = G
		v = bN
		goto a
	}
	goto ar
au:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)))
	da = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(al)+12))
	db = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = c9
	bx = db
	by = da
	bj = fc
	goto av
aG:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bj
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	goto g
aw:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bz = di
	goto ax
ay:
	dk = m.G0
	bA = dk - 16
	m.G0 = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bB
	bC = bB & 4
	C = bA
	goto az
aA:
	if bC != 0 {
		goto f
	}
	if am&2 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am | 2
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = 63
	bE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Y = aK&bD - bE + int32(uint32(aK)>>12)&31*3600 + int32(uint32(aK)>>6)&bD*60
	bF = 86400
	if 86399 < uint32(Y) {
		goto aI
	}
	bG = Y
aJ:
	if Y < 0 {
		goto aK
	}
	aL = bG
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	bH = aL
	bI = bE
aM:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = bH + bI
	if bJ < 0 {
		goto aN
	}
	bK = base.B2i32(86399 < uint32(bJ))
aO:
	aM = do + bK
	goto aB
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bH = dn
	bI = dm
	goto aM
aI:
	bG = Y - bF
	goto aJ
aK:
	aL = Y + bF
	goto aL
aN:
	bK = -1
	goto aO
aC:
	m.StepsLeft = b - 1
	fd = Fn510(m, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aG
	}
	cv = fd
	goto aD
aE:
	bM = 4
	m.StepsLeft = b - 1
	Fn508(m, aM, cv, C+12, C+8, C+bM)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dt | bM
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = du&131071 | dv<<22 | dw<<17
	goto f
aF:
	m.G0 = C + 16
	goto g
as:
	bO = ai
	goto at
D:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = O & 128
	k = dL
	goto E
F:
	if ao != 0 {
		aU = O
		aV = ao
		aW = z
		aX = A
		bk = w
		aY = B
		goto K
	}
	bP = O & 1
	if bP != 0 {
		D = O
		aZ = bP
		a0 = N
		a1 = z
		a2 = A
		af = w
		a3 = B
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = int32(uint32(aN) >> 17)
	aO = aN
	aP = bQ
	H = bQ & 31
	P = dN
	f = int32(uint32(aN)>>22) & 15
	goto G
H:
	m.StepsLeft = b - 1
	fe = Fn507(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		n = c
		o = aO
		p = aP
		q = N
		r = H
		s = P
		x = w
		t = f
		u = k
		v = 2
		goto a
	}
	ae = fe
	goto I
J:
	aQ = e + 28
	bR = e + 24
	dR = base.B2i32(f < 3)
	l = P - dR
	if base.F64_eq(ae, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aP
	}
	if f < 3 {
		goto aQ
	}
	aS = f
aR:
	dV = base.I32_div_s(aS*979-2919, int32(32))
	bX = l * 1461
	bY = 2
	if l < 0 {
		goto aS
	}
	bZ = int32(uint32(bX) >> (uint(bY) % 32))
aT:
	if l < 0 {
		goto aU
	}
	dX = base.I32_div_u_s(l, int32(100))
	aT = dX
aV:
	b1 = H + dV + bZ - aT + aT>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(b1), ae) != 0 {
		goto aW
	}
	b4 = b1
	b5 = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(bR))) = b5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b4
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dY
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6 | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	D = b7
	aZ = b6
	a0 = aQ
	a1 = H
	a2 = P
	af = ae
	a3 = f
	goto d
aP:
	if f < 3 {
		goto aZ
	}
	bS = f
a0:
	dS = base.I32_div_s(bS*979-2919, int32(32))
	bT = l * 1461
	bU = 2
	if l < 0 {
		goto a1
	}
	bV = int32(uint32(bT) >> (uint(bU) % 32))
a2:
	if l < 0 {
		goto a3
	}
	dU = base.I32_div_u_s(l, int32(100))
	aR = dU
a4:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H + dS + bV - aR + aR>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	goto aY
aZ:
	bS = f + 12
	goto a0
a1:
	bV = bT >> (uint(bU) % 32)
	goto a2
a3:
	bW = -1
	dT = base.I32_div_u_s(l^bW, int32(100))
	aR = dT ^ bW
	goto a4
aQ:
	aS = f + 12
	goto aR
aS:
	bZ = bX >> (uint(bY) % 32)
	goto aT
aU:
	b0 = -1
	dW = base.I32_div_u_s(l^b0, int32(100))
	aT = dW ^ b0
	goto aV
aW:
	b2 = 0
	if f < 3 {
		goto a5
	}
	b3 = b2
a6:
	b4 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(P+b3+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aS+1), float64(30.6001)))), base.F64_convert_i32_s(H)), float64(-1524)))
	b5 = b2
	goto aX
a5:
	b3 = -1
	goto a6
L:
	m.StepsLeft = b - 1
	Fn513(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		n = c
		o = aU
		p = aV
		q = N
		r = aW
		s = aX
		x = bk
		t = aY
		u = k
		v = 3
		goto a
	}
	goto M
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = d2
	goto O
P:
	b9 = 1
	ca = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = ca
	Z = base.B2i32(D&128 == ca)
	a5 = b9
	ap = b9
	E = d4
	goto Q
R:
	if Z != 0 {
		R = D
		I = a4
		bc = Z
		J = a5
		K = ap
		goto e
	}
	if D&2 != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D | 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cb = 63
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = a6&cb - d7 + int32(uint32(a6)>>12)&31*3600 + int32(uint32(a6)>>6)&cb*60
	cc = 86400
	if 86399 < uint32(Q) {
		goto a8
	}
	a7 = Q
a9:
	if Q < 0 {
		goto ba
	}
	a8 = a7
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	cd = Q
	ce = a8
	cf = a7
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = cd
	ab = ce
	a9 = cf
	ac = d8
	goto S
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = D
	ce = d6
	cf = Z
	goto bc
a8:
	a7 = Q - cc
	goto a9
ba:
	a8 = Q + cc
	goto bb
T:
	m.StepsLeft = b - 1
	Fn513(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = c
		o = aa
		p = ab
		q = a9
		r = ac
		s = ap
		x = af
		t = E
		u = k
		v = 4
		goto a
	}
	goto U
V:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = 1
	ch = ec<<(uint(cg)%32) | cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cj = base.B2i32(ci&128 == 0)
	if ci&128 == 0 {
		R = aa
		I = ab
		bc = cj
		J = ac
		K = ch
		goto e
	}
	ba = cj
	bb = ch
	goto W
X:
	m.StepsLeft = b - 1
	Fn513(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		n = c
		o = aa
		p = ab
		q = ba
		r = ac
		s = bb
		x = af
		t = E
		u = k
		v = 5
		goto a
	}
	goto Y
Z:
	fg = *(*float32)(unsafe.Add(a, uint32(c)+12))
	S = e + 20
	T = base.F64_promote_f32(fg)
	goto aa
ab:
	aq = 0
	eh = m.G1
	if eh == 2 {
		goto bd
	}
	bl = T
	ck = aq
	cl = aq
	cm = aq
be:
	ep = m.G1
	if ep == 2 {
		goto bf
	}
	bd = aq
bg:
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	as = ck
	at = cl
	bf = cm
bi:
	ez = m.G1
	co = 0
	if base.B2i32(ez == co)|base.B2i32(bd == co) != 0 {
		goto bj
	}
	F = as
bk:
	eC = m.G1
	if eC == 0 {
		goto bl
	}
	bg = at
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
bo:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bd == 1) != 0 {
		goto bp
	}
b:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eR = m.G1
	if eR == 1 {
		n = c
		o = R
		p = I
		q = S
		r = J
		s = K
		x = T
		t = E
		u = k
		v = 6
		goto a
	}
	bh = ct
	goto ac
bd:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(el)))
	ff = *(*float64)(unsafe.Add(a, uint32(ar)))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bl = ff
	ck = eo
	cl = em
	cm = en
	goto be
i:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cs
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*float64)(unsafe.Add(a, uint32(au))) = bl
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bf
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	ct = 0
	goto h
bf:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bd = ev
	goto bg
bh:
	ex = m.G0
	be = ex - 16
	m.G0 = be
	m.StepsLeft = b - 1
	cn = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cn
	ey = *(*int32)(unsafe.Add(a, _consts[3]))
	as = cn
	at = ey
	bf = be
	goto bi
bj:
	m.StepsLeft = b - 1
	eA = Fn5654(m, as, at, 4, 20)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		cq = as
		cr = at
		cs = 0
		goto i
	}
	F = eA
	goto bk
bl:
	*(*float64)(unsafe.Add(a, uint32(F+12))) = bl
	bg = base.B2i32(F == 0)
	goto bm
bn:
	if bg != 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if eE&8 != 0 {
		goto b
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn10631(m, F)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eG = m.G1
	if eG == cp {
		cq = F
		cr = bg
		cs = cp
		goto i
	}
	goto b
bq:
	m.G0 = bf + 16
	ct = F
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	cu = e + 16
	*(*int32)(unsafe.Add(a, uint32(cu))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	av = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I<<(uint(av)%32) | av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E<<(uint(av)%32) | av
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bi = cu
	goto ae
af:
	m.StepsLeft = b - 1
	eU = Fn4018(m, 6, e)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		n = bi
		o = R
		p = I
		q = S
		r = J
		s = K
		x = T
		t = E
		u = k
		v = 7
		goto a
	}
	ad = eU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn10746(m, ad, y)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		n = ad
		o = R
		p = I
		q = S
		r = J
		s = K
		x = T
		t = E
		u = k
		v = 8
		goto a
	}
	goto ai
aj:
	m.G0 = e + 32
	m.StepsLeft = b
	return ad
ak:
	m.StepsLeft = b - 1
	Fn5130(m, y, 25261833)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		x = aE
		t = aC
		u = aD
		v = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, f, aP, E int32
	var F, G, r, bp, bq, br, bs, bt, bu, bv, g, bw, x, bx, by, aQ int32
	var aR, ad, ar, H, bz, I, aS, as, at, au, bA, aT, bB, bC, aU, av int32
	var bD, aV, bE, aw, bF, bG, ae, af, d, bH, ax, bI, bJ, bK, bL, bM int32
	var J, bN, bO, bP, bQ, bR, ay, az, ag, aW, aX, bS, bT, bU, bV, bW int32
	var bX, bY, aY, bZ, b0, aA, aZ, b1, b2, b3, aB, aC, b4, a0, b5, b6 int32
	var a1, b7, b8, b9, ca, cb, cc, cd, K, ce, cf, cg, a2, a3, ch, c int32
	var ci, a4, h, ah, y, s, cj, ck, t, cl, a5, a6, aD, L, N, cm int32
	var ai, aE, aF, cn, co, cp, a7, cq, a8, cr, O, aj, aG, cs, ct, cu int32
	var aH, cv, i, a9, P, z, cw, cx, u, cy, ba, bb, aI, ak, A, cz int32
	var al, aJ, aK, cA, cB, cC, bc, cD, cE, aL, aM, e, Q, R, cF, cG int32
	var cH, cI, cJ, cK, cL, bd, aN, cM, cN, cO, aO, cP, cQ, B, S, T int32
	var U, V, W, cR, cS, cT, X, Y, Z, C, aa, ab, cU, cV, cW, am int32
	var an, ao, ac, ap, aq, cX, cY, cZ, j, k, l, n, o, p, q, c0 int32
	var c1, c2, c3, c4, c5, D, c6, c7, c8 int32
	var c9, da, db int64
	var dc float32
	v = 0
	be = m.G1
	if be == 2 {
		goto g
	}
	f = l0
	aP = v
	E = v
	F = v
	G = v
	r = v
h:
	bp = m.G1
	if bp == 2 {
		goto i
	}
	g = v
j:
	bw = m.G1
	if bw != 0 {
		goto k
	}
	x = base.B2i32(f == 0)
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	ad = x
	ar = E
	H = F
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	at = ar
	au = G
p:
	bA = m.G1
	aT = 0
	if base.B2i32(bA == aT)|base.B2i32(g == aT) != 0 {
		goto q
	}
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aU = at
	av = au
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	ae = f
	af = ad
	d = aU
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	c = H
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	h = ae
	ah = af
	y = av
	s = r
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	aD = ah
	L = y
	N = s
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	aF = aD
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	a7 = aF
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aj = h
	aG = a7
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aH = aG
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	i = aj
	a9 = aH
	P = L
	z = N
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	aI = a9
	ak = P
	A = z
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	aK = aI
R:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	bc = aK
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	e = i
	Q = bc
	R = ak
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
Z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
b:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	aN = Q
ac:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	aO = aN
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	B = e
	S = aO
	T = d
	U = c
	V = R
	W = A
c:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	X = B
	Y = S
	Z = T
	C = U
	aa = V
	ab = W
d:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	am = X
	an = Y
	ao = Z
	ac = C
	ap = aa
	aq = ab
e:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
an:
	cZ = m.G1
	if cZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bj
	aP = bo
	E = bk
	F = bl
	G = bm
	r = bn
	goto h
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = q
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	m.StepsLeft = b
	return 0
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	g = bv
	goto j
k:
	x = aP
	goto l
m:
	if x != 0 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	if f&3 != 0 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if by&31 != 12 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = aQ & -2
	ad = aR
	ar = aR
	H = aQ
	goto n
o:
	I = ar
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = base.B2i32(I == 25603540)
	if I == 25603540 {
		aU = I
		av = aS
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if as != 0 {
		I = as
		goto ap
	}
	at = as
	au = aS
	goto p
q:
	m.StepsLeft = b - 1
	Fn5129(m, ad, 25603540)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = f
		k = ad
		l = at
		n = H
		o = au
		p = r
		q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aV = f + 20
	if H&1 == 0 {
		goto aq
	}
	aw = aV
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bG
	af = bF
	d = aw
	goto v
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aV)))
	aw = bE
	goto ar
w:
	ax = 0
	bI = m.G1
	if bI == 2 {
		goto as
	}
	ay = ae
	az = 36
	ag = 25603540
	aW = ax
	aX = ax
at:
	bS = m.G1
	if bS == 2 {
		goto au
	}
	aY = ax
av:
	bZ = m.G1
	if bZ == 0 {
		goto aw
	}
	aB = aW
	aC = aX
ax:
	b4 = m.G1
	a0 = 0
	if base.B2i32(b4 == a0)|base.B2i32(aY == a0) != 0 {
		goto ay
	}
	a1 = ag
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	ch = m.G1
	if ch == a3 {
		j = ae
		k = af
		l = d
		n = H
		o = av
		p = r
		q = a3
		goto a
	}
	c = a2
	goto x
as:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ay = bN
	az = bO
	ag = bP
	aW = bR
	aX = bQ
	goto at
aB:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aB
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	a2 = 0
	goto f
au:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aY = bY
	goto av
aw:
	b0 = m.G0
	aA = b0 - 16
	m.G0 = aA
	m.StepsLeft = b - 1
	aZ = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+328)))
	aB = b3
	aC = aA
	goto ax
ay:
	m.StepsLeft = b - 1
	b5 = Fn5666(m, aB, ay, az, ag)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aB
	}
	a1 = b5
	goto az
aA:
	m.G0 = aC + 16
	a2 = a1
	goto f
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = c + 20
	ah = af & 128
	y = a4
	s = a4 & 1
	goto z
A:
	if ah != 0 {
		i = h
		a9 = ah
		P = y
		z = s
		goto N
	}
	if s == 0 {
		goto aC
	}
	t = h
aD:
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	if c == 0 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	if c&3 != 0 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&31 != 12 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = a5 & -2
	aD = a6
	L = a6
	N = a5
	goto B
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ck
	goto aD
C:
	ai = aD
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 25603540 {
		a7 = ai
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aE != 0 {
		ai = aE
		goto aE
	}
	aF = aE
	goto D
E:
	m.StepsLeft = b - 1
	Fn5129(m, L, 25603540)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = h
		k = aF
		l = d
		n = c
		o = L
		p = N
		q = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a8 = N & 1
	if a8 == 0 {
		goto aF
	}
	O = h
aG:
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(O))) = db
	aj = O
	aG = a8
	goto J
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	O = cr
	goto aG
K:
	m.StepsLeft = b - 1
	ct = Fn503(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = aj
		k = aG
		l = d
		n = c
		o = L
		p = N
		q = 3
		goto a
	}
	aH = ct
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aH
	m.StepsLeft = b
	return c
O:
	if z == 0 {
		goto aH
	}
	u = i
aI:
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	if c == 0 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	if c&3 != 0 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&31 != 12 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = ba & -2
	aI = bb
	ak = bb
	A = ba
	goto P
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	u = cx
	goto aI
Q:
	al = aI
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 25603540 {
		bc = al
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aJ != 0 {
		al = aJ
		goto aJ
	}
	aK = aJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn5129(m, ak, 25603540)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = i
		k = aK
		l = d
		n = c
		o = ak
		p = A
		q = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if A&1 == 0 {
		goto aK
	}
	aL = i
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aM
	e = aL
	Q = aM
	R = base.B2i32(aM == 0)
	goto X
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = cE
	goto aL
Y:
	if R != 0 {
		goto b
	}
	if Q&3 != 0 {
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5659(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = e
		k = Q
		l = d
		n = c
		o = R
		p = A
		q = 5
		goto a
	}
	goto b
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cJ
	dc = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*float32)(unsafe.Add(a, uint32(e)+12)) = dc
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cL & 66977792
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	aN = bd
	goto ac
ad:
	m.StepsLeft = b - 1
	cN = Fn503(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = e
		k = aN
		l = d
		n = c
		o = R
		p = A
		q = 6
		goto a
	}
	aO = cN
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ & -139
	m.StepsLeft = b
	return c
ag:
	m.StepsLeft = b - 1
	Fn5130(m, B, 25261833)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = B
		k = S
		l = T
		n = U
		o = V
		p = W
		q = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn5130(m, C, 25261833)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = X
		k = Y
		l = Z
		n = C
		o = aa
		p = ab
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn5130(m, ac, 25261833)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		j = am
		k = an
		l = ao
		n = ac
		o = ap
		p = aq
		q = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	r = a6
	Q = P
	goto H
I:
	am = 0
	m.StepsLeft = b - 1
	Fn5089(m, r, 25235748, am)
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
	bb = Fn6020(m)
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
	Fn6011(m, i, 767, i)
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
	Fn10870(m, s, 0, ar)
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
	by = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bB = Fn10017(m, 25172688, 9)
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
	*(*int32)(unsafe.Add(a, _consts[4])) = w
	goto ah
ai:
	m.StepsLeft = b - 1
	bF = Fn10017(m, 25253908, 10)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = x
	goto al
am:
	m.StepsLeft = b - 1
	bJ = Fn10017(m, 25220618, 10)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = y
	goto ap
aq:
	m.StepsLeft = b - 1
	bN = Fn10017(m, 25300568, 16)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = z
	goto at
au:
	m.StepsLeft = b - 1
	bR = Fn10017(m, 25298599, 11)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = A
	goto ax
ay:
	m.StepsLeft = b - 1
	bV = Fn10017(m, 25226927, 10)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = B
	goto aB
aC:
	m.StepsLeft = b - 1
	bZ = Fn10017(m, 25182202, 10)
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
	*(*int32)(unsafe.Add(a, _consts[11])) = C
	goto aF
aG:
	m.StepsLeft = b - 1
	b3 = Fn10017(m, 25221460, 10)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = D
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn10017(m, 25253393, 12)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = E
	goto aN
aO:
	m.StepsLeft = b - 1
	cb = Fn10017(m, 25166962, 16)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = F
	goto aR
aS:
	m.StepsLeft = b - 1
	cf = Fn10017(m, 25227067, 14)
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
	*(*int32)(unsafe.Add(a, _consts[15])) = G
	goto aV
aW:
	m.StepsLeft = b - 1
	cj = Fn10017(m, 25273581, 15)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = H
	goto aZ
a0:
	m.StepsLeft = b - 1
	cn = Fn10017(m, 25273564, 16)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = I
	goto a3
a4:
	m.StepsLeft = b - 1
	cr = Fn10017(m, 25200138, 12)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = J
	goto a7
a8:
	m.StepsLeft = b - 1
	cv = Fn10017(m, 25197993, 16)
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
	*(*int32)(unsafe.Add(a, _consts[19])) = K
	goto bb
bc:
	m.StepsLeft = b - 1
	cz = Fn10017(m, 25247345, 12)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = L
	goto bf
bg:
	m.StepsLeft = b - 1
	cD = Fn10017(m, 25275166, 18)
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
	*(*int32)(unsafe.Add(a, _consts[21])) = Z
	goto bj
t:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 763
	aa = j + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn5779(m, 759, aa)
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
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dO = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ea = Fn4613(m, I)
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
	ed = Fn4620(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = ed
	goto a4
a5:
	m.StepsLeft = b - 1
	ef = Fn9580(m, I, a6, a0, 0, 2)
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
	eQ = Fn4613(m, J)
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
	eT = Fn4620(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = eT
	goto bl
bm:
	m.StepsLeft = b - 1
	eV = Fn9580(m, J, bg, ba, 0, 2)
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
	if ax == 25647432 {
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
	Fn5129(m, aw, 25647432)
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
	fE = Fn7689(m, E, 5, 25251004, 3377)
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
	fJ = Fn9649(m, aB, R)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[23]))
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if fM != 0 {
		bp = cJ
		goto bQ
	}
	aD = cJ
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5089(m, aD, 25258371, 0)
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
	Fn5089(m, bp, 25221297, 0)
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
	gr = Fn7689(m, F, 5, 25251004, 3377)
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
	gw = Fn9649(m, aJ, V)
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
	cT = *(*int32)(unsafe.Add(a, _consts[23]))
	gz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if gz != 0 {
		bu = cT
		goto ci
	}
	aL = cT
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5089(m, aL, 25258371, 0)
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
	Fn5089(m, bu, 25221297, 0)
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
	gU = Fn7474(m, e)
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
	g6 = Fn12748(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g7 = Fn289(m, w, g6)
	a = m.M
	b = m.StepsLeft
	if g7 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c0 = Fn12745(m, w)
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
	Fn12764(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto d
cz:
	m.StepsLeft = b - 1
	g8 = Fn12748(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g9 = Fn289(m, C, g8)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	c1 = Fn12745(m, C)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto q
	}
	c2 = c1
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn12610(m, 25178673, 25299517, 883, 25255232)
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
	hl = Fn819(m, z, aS)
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
	Fn5119(m, 25281253, c8)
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
	hK = Fn5133(m, ac)
	a = m.M
	b = m.StepsLeft
	bB = hK
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5132(m, ac, bB, bz)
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
	Fn5119(m, 25281253, dg)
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
	im = Fn5133(m, aj)
	a = m.M
	b = m.StepsLeft
	bG = im
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn5132(m, aj, bG, bE)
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
	Fn5130(m, c, 25215418)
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
	iF = *(*int32)(unsafe.Add(a, _consts[24]))
	aW = iF
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5089(m, aW, 25178385, 0)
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
	iL = *(*int32)(unsafe.Add(a, _consts[24]))
	bQ = iL
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5089(m, bQ, 25208998, y)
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
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dC, dD, dE, dF, dG, A, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, c, g, d, h, e, b3, b4, O, P, Q, dR, dS, dT, dU, dV int32
	var dW, dX, j, dY, dZ, aD, aE, y, d0, b5, b6, d1, b7, b8, a9, aF int32
	var aG, d2, R, b9, ba, bb, bc, d3, ca, d4, d5, cb, cc, d6, cd, ce int32
	var d7, cf, d8, f, S, w, E, d9, cg, ch, bd, ea, ci, eb, ec, ed int32
	var ee, ef, be, eg, eh, ei, J, bf, bg, ej, ek, el, em, en, eo, ep int32
	var bh, eq, er, es, cj, ck, bi, cl, cm, bj, et, cn, eu, ev, bk, ew int32
	var ex, bl, ey, ez, co, eA, cp, eB, cq, cr, eC, eD, eE, eF, eG, eH int32
	var bm, eI, eJ, eK, cs, ct, eL, aH, eM, cu, cv, C, eN, T, k, eO int32
	var cw, cx, bn, eP, cy, eQ, eR, eS, eT, eU, bo, eV, eW, eX, K, bp int32
	var bq, eY, eZ, e0, e1, e2, e3, e4, br, e5, e6, e7, cz, cA, bs, cB int32
	var cC, bt, e8, cD, e9, fa, bu, fb, fc, bv, fd, fe, cE, ff, cF, fg int32
	var cG, cH, fh, fi, fj, fk, fl, fm, bw, fn, fo, fp, cI, fq, aI, fr int32
	var cJ, U, fs, cK, V, aJ, ft, aK, fu, aL, fv, fw, fx, fy, fz, bx int32
	var fA, fB, fC, W, cL, cM, fD, fE, fF, fG, fH, fI, fJ, X, fK, fL int32
	var cN, cO, F, cP, Y, fM, fN, fO, cQ, fP, fQ, by, fR, aM, fS, Z int32
	var fT, fU, cR, fV, aN, fW, cS, fX, aO, fY, fZ, f0, bz, f1, bA, f2 int32
	var f3, f4, aP, aQ, aR, f5, f6, f7, f8, f9, ga, bB, gb, gc, gd, cT int32
	var ge, cU, D, x, gf, aS, gg, aT, gh, gi, gj, gk, gl, bC, gm, gn int32
	var gp, aa, cV, cW, gq, gr, gs, gt, gu, gv, gw, ab, gx, gy, cX, cY int32
	var G, cZ, ac, gz, gA, gB, c0, gC, gD, bD, gE, aU, gF, ad, gG, gH int32
	var c1, gI, aV, gJ, c2, gK, aW, gL, gM, gN, bE, gO, bF, gP, gQ, gR int32
	var aX, aY, aZ, gS, gT, gU, gV, gW, gX, bG, gY, gZ, g0, c3, g1, c4 int32
	var c5, z, g2, c6, ae, a0, g3, g4, g5, g6, c7, H, g7, i, g8, bH int32
	var g9, ha, hb, hc, hd, he, hf, c8, hg, c9, hh, hi, da, a1, hj, hk int32
	var db, dc, hl, dd, hm, hn, ho, hp, hq, hr, hs, bI, ht, a2, hu, a3 int32
	var hv, hw, hx, a4, hy, af, ag, ah, ai, aj, ak, al, am, hz, hA, hB int32
	var L, an, ao, ap, aq, ar, as, at, hC, de, hD, hE, hF, hG, hH, bJ int32
	var hI, hJ, hK, au, bK, df, hL, hM, hN, hO, hP, hQ, hR, bL, hS, hT int32
	var a5, dg, hU, dh, di, hV, hW, hX, hY, bM, hZ, dj, h0, h1, dk, dl int32
	var h2, h3, h4, h5, h6, h7, bN, h8, h9, ia, ib, ic, av, N, aw, ax int32
	var ay, az, aA, aB, id, dm, ie, ig, ih, ii, ij, bO, ik, il, im, aC int32
	var bP, dn, in, io, ip, iq, ir, is, it, bQ, iu, iv, a6, do, iw, dp int32
	var dq, ix, iy, iz, iA, bR, iB, dr, iC, iD, ds, dt, iE, iF, iG, iH int32
	var iI, iJ, bS, iK, iL, iM, iN, iO, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var iP, iQ, a7, iR, iS, iT, du, dv, dw, dx, dy, b1, dz, dA, dB, iU int32
	var iV, iW, b2, iX, iY, iZ, l, n, o, p, q, r, s, t, u, v int32
	var i0, i1, i2, i3, i4, i5, B, i6, i7, i8 int32
	var a8 int64
	I = 0
	dC = m.G1
	if dC == 2 {
		goto t
	}
	c = l0
	g = l1
	d = l2
	h = l3
	e = l4
	b3 = I
	b4 = I
	O = I
	P = I
	Q = I
u:
	dR = m.G1
	if dR == 2 {
		goto v
	}
	j = I
w:
	dY = m.G1
	if dY == 0 {
		goto x
	}
	aE = b3
	y = b4
y:
	d0 = m.G1
	if d0 == 0 {
		goto z
	}
	a9 = aE
	aF = O
	aG = P
A:
	d2 = m.G1
	if d2 == 0 {
		goto B
	}
	bb = a9
	bc = Q
C:
	d3 = m.G1
	ca = 0
	if base.B2i32(d3 == ca)|base.B2i32(j == ca) != 0 {
		goto D
	}
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	cb = bb
	cc = bc
G:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	f = cb
	S = aF
	w = aG
	E = cc
I:
	d9 = m.G1
	if d9 == 0 {
		goto J
	}
	bd = S
K:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	aH = g
M:
	eM = m.G1
	if eM == 0 {
		goto N
	}
	cu = bd
O:
	cv = aH
	C = cu
P:
	eN = m.G1
	if eN == 0 {
		goto Q
	}
	T = cv
	k = E
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	bn = T
T:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
	aI = bn
V:
	fr = m.G1
	if fr == 0 {
		goto W
	}
	cJ = aI
X:
	U = cJ
Y:
	fs = m.G1
	if fs == 0 {
		goto Z
	}
	V = d
	aJ = w
aa:
	ft = m.G1
	if ft == 0 {
		goto ab
	}
	aK = C
ac:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 3) != 0 {
		goto ad
	}
	cU = aJ
ae:
	D = aK
	x = cU
af:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
	aS = U
ah:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(j == 4) != 0 {
		goto ai
	}
	c4 = V
aj:
	c5 = aS
	z = c4
ak:
	g2 = m.G1
	if g2 == 0 {
		goto al
	}
	ae = c5
	a0 = h
am:
	g3 = m.G1
	if g3|a0 != 0 {
		goto an
	}
	H = e >> 1
ao:
	g7 = m.G1
	if g7 != 0 {
		goto ap
	}
	i = y + 16
aq:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 6) != 0 {
		goto ar
	}
	a2 = ae
as:
	hu = m.G1
	if hu == 0 {
		goto at
	}
	a3 = a2
au:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(j == 7) != 0 {
		goto av
	}
	a4 = a3
aw:
	hy = m.G1
	if hy == 0 {
		goto ax
	}
	af = a4
	ag = z
	ah = i
	ai = H
	aj = f
	ak = D
	al = x
	am = k
e:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 8) != 0 {
		goto ay
	}
az:
	hB = m.G1
	if hB == 0 {
		goto aA
	}
	L = af
	an = ag
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = am
f:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 9) != 0 {
		goto aB
	}
aC:
	ic = m.G1
	if ic == 0 {
		goto aD
	}
	av = L
	N = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
	aB = at
g:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(j == 10) != 0 {
		goto aE
	}
aF:
	iO = m.G1
	if iO == 0 {
		goto aG
	}
	bT = av
	bU = N
	bV = aw
	bW = ax
	bX = ay
	bY = az
	bZ = aA
	b0 = aB
aH:
	iP = m.G1
	if iP == 0 {
		goto aI
	}
	a7 = c
aJ:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(j == 11) != 0 {
		goto aK
	}
aL:
	iT = m.G1
	if iT == 0 {
		goto aM
	}
	du = a7
	dv = bT
	dw = bU
	dx = bV
	dy = bW
	b1 = bX
	dz = bY
	dA = bZ
	dB = b0
aN:
	iU = m.G1
	if iU == 0 {
		goto aO
	}
	b2 = du
aP:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(j == 12) != 0 {
		goto aQ
	}
aR:
	iZ = m.G1
	if iZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 40
	dG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dH
	g = dQ
	d = dI
	h = dJ
	e = dK
	b3 = dL
	b4 = dM
	O = dN
	P = dO
	Q = dP
	goto u
a:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = v
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = u
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 40
	m.StepsLeft = b
	return 0
v:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	j = dX
	goto w
x:
	dZ = m.G0
	aD = dZ - 80
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = g
	aE = base.B2i32(c == 0)
	y = aD
	goto y
z:
	if aE != 0 {
		af = g
		ag = d
		ah = h
		ai = e
		aj = aE
		ak = O
		al = P
		am = Q
		goto e
	}
	b5 = c & 3
	if b5 != 0 {
		af = g
		ag = d
		ah = h
		ai = e
		aj = b5
		ak = O
		al = P
		am = Q
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = base.B2i32(b6&31 != 12)
	if b6&31 != 12 {
		af = g
		ag = d
		ah = h
		ai = e
		aj = d1
		ak = O
		al = P
		am = Q
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = b7 & -2
	a9 = b8
	aF = b8
	aG = b7
	goto A
B:
	R = a9
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = base.B2i32(R == 25647432)
	if R == 25647432 {
		cb = R
		cc = b9
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if ba != 0 {
		R = ba
		goto aT
	}
	bb = ba
	bc = b9
	goto C
D:
	m.StepsLeft = b - 1
	Fn5129(m, aF, 25647432)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = c
		n = g
		o = d
		p = h
		q = e
		r = bb
		s = aF
		t = aG
		u = bc
		v = 0
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cd = c + 20
	ce = 1
	if aG&ce == 0 {
		goto aU
	}
	cf = cd
aV:
	d8 = *(*int32)(unsafe.Add(a, _consts[22]))
	f = cf
	S = ce
	w = d8
	E = base.B2i32(g == 2)
	goto I
aU:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = d7
	goto aV
J:
	if E != 0 {
		cv = g
		C = S
		goto P
	}
	if g == 0 {
		L = g
		an = d
		ao = h
		ap = e
		aq = f
		ar = S
		as = w
		at = E
		goto f
	}
	if g&3 != 0 {
		L = g
		an = d
		ao = h
		ap = e
		aq = f
		ar = S
		as = w
		at = E
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = base.B2i32(cg&31 != 5)
	if cg&31 != 5 {
		L = g
		an = d
		ao = h
		ap = e
		aq = f
		ar = ch
		as = w
		at = E
		goto f
	}
	bd = ch
	goto K
L:
	ci = 0
	eb = m.G1
	if eb == 2 {
		goto aW
	}
	J = g
	bf = w
	bg = ci
aX:
	ej = m.G1
	if ej == 2 {
		goto aY
	}
	bh = ci
aZ:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto a0
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	cj = 127
	ck = int32(uint32(es)>>22) & cj
	bi = ck
	cl = base.B2i32(ck != cj)
a1:
	if cl != 0 {
		goto a2
	}
	cm = 1
a3:
	bj = 0
	et = m.G1
	if base.B2i32(et == bj)|base.B2i32(bh == bj) != 0 {
		goto a4
	}
	cn = bj
a5:
	if cn != 0 {
		goto a6
	}
	bk = bi
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	bl = bk
a9:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(bh == 1) != 0 {
		goto ba
	}
	cp = J
bb:
	eB = m.G1
	if eB == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ct = 1
	eL = m.G1
	if eL == ct {
		l = c
		n = g
		o = d
		p = h
		q = e
		r = f
		s = bd
		t = w
		u = E
		v = ct
		goto a
	}
	aH = cs
	goto M
aW:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	eh = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(be)+4))
	J = eg
	bf = ei
	bg = eh
	goto aX
j:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cr
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = J
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cq
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	cs = 0
	goto i
aY:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bh = ep
	goto aZ
a0:
	bi = bg
	cl = bg
	goto a1
a2:
	cm = eq
	goto a3
a4:
	cn = cm
	goto a5
a6:
	m.StepsLeft = b - 1
	eu = Fn4613(m, J)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cq = bi
		cr = 0
		goto j
	}
	bk = eu
	goto a7
a8:
	m.StepsLeft = b - 1
	ex = Fn4620(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = ex
	goto a9
ba:
	m.StepsLeft = b - 1
	ez = Fn9580(m, J, bl, bf, 0, 2)
	a = m.M
	b = m.StepsLeft
	co = 1
	eA = m.G1
	if eA == co {
		cq = bl
		cr = co
		goto j
	}
	cp = ez
	goto bb
bc:
	cs = cp
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = aH
	cu = base.B2i32(aH == 2)
	goto O
Q:
	T = 1
	k = base.B2i32(d == 2)
	goto R
S:
	if k != 0 {
		U = T
		goto Y
	}
	if d == 0 {
		av = T
		N = d
		aw = h
		ax = e
		ay = f
		az = C
		aA = w
		aB = k
		goto g
	}
	if d&3 != 0 {
		av = T
		N = d
		aw = h
		ax = e
		ay = f
		az = C
		aA = w
		aB = k
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = base.B2i32(cw&31 != 5)
	if cw&31 != 5 {
		av = cx
		N = d
		aw = h
		ax = e
		ay = f
		az = C
		aA = w
		aB = k
		goto g
	}
	bn = cx
	goto T
U:
	cy = 0
	eQ = m.G1
	if eQ == 2 {
		goto bd
	}
	K = d
	bp = w
	bq = cy
be:
	eY = m.G1
	if eY == 2 {
		goto bf
	}
	br = cy
bg:
	e5 = m.G1
	e6 = m.G1
	if e6 != 0 {
		goto bh
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = 127
	cA = int32(uint32(e7)>>22) & cz
	bs = cA
	cB = base.B2i32(cA != cz)
bi:
	if cB != 0 {
		goto bj
	}
	cC = 1
bk:
	bt = 0
	e8 = m.G1
	if base.B2i32(e8 == bt)|base.B2i32(br == bt) != 0 {
		goto bl
	}
	cD = bt
bm:
	if cD != 0 {
		goto bn
	}
	bu = bs
bo:
	fb = m.G1
	if fb == 0 {
		goto bp
	}
	bv = bu
bq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(br == 1) != 0 {
		goto br
	}
	cF = K
bs:
	fg = m.G1
	if fg == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fq = m.G1
	if fq == 1 {
		l = c
		n = bn
		o = d
		p = h
		q = e
		r = f
		s = C
		t = w
		u = k
		v = 2
		goto a
	}
	aI = cI
	goto V
bd:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bo)))
	eW = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	K = eV
	bp = eX
	bq = eW
	goto be
l:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = cH
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = K
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = cG
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	cI = 0
	goto k
bf:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	br = e4
	goto bg
bh:
	bs = bq
	cB = bq
	goto bi
bj:
	cC = e5
	goto bk
bl:
	cD = cC
	goto bm
bn:
	m.StepsLeft = b - 1
	e9 = Fn4613(m, K)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cG = bs
		cH = 0
		goto l
	}
	bu = e9
	goto bo
bp:
	m.StepsLeft = b - 1
	fc = Fn4620(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = fc
	goto bq
br:
	m.StepsLeft = b - 1
	fe = Fn9580(m, K, bv, bp, 0, 2)
	a = m.M
	b = m.StepsLeft
	cE = 1
	ff = m.G1
	if ff == cE {
		cG = bv
		cH = cE
		goto l
	}
	cF = fe
	goto bs
bt:
	cI = cF
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = aI
	cJ = base.B2i32(aI == 2)
	goto X
Z:
	cK = 0
	V = cK
	aJ = cK
	goto aa
ab:
	if C != 0 {
		D = C
		x = aJ
		goto af
	}
	aK = y + 76
	goto ac
ad:
	aL = 0
	fv = m.G1
	if fv == 2 {
		goto bu
	}
	W = aK
	cL = aL
	cM = aL
bv:
	fD = m.G1
	if fD == 2 {
		goto bw
	}
	X = aL
bx:
	fK = m.G1
	if fK == 0 {
		goto by
	}
	F = cL
	cP = aL
	Y = cM
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
bB:
	fO = m.G1
	cQ = 0
	if base.B2i32(fO == cQ)|base.B2i32(X == cQ) != 0 {
		goto bC
	}
	by = F
bD:
	fR = m.G1
	if fR == 0 {
		goto bE
	}
bF:
	aM = by
bG:
	fS = m.G1
	if fS != 0 {
		goto bH
	}
	Z = Y + 12
bI:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(X == 1) != 0 {
		goto bJ
	}
	aN = aM
bK:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	aO = aN
bM:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(X == 2) != 0 {
		goto bN
	}
bO:
	f0 = m.G1
	if f0 == 0 {
		goto bP
	}
	bz = aO
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	bA = bz
bS:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(X == 3) != 0 {
		goto bT
	}
bU:
	f4 = m.G1
	if f4 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ge = m.G1
	if ge == 1 {
		l = c
		n = U
		o = V
		p = h
		q = e
		r = f
		s = aK
		t = aJ
		u = k
		v = 3
		goto a
	}
	cU = cT
	goto ae
bu:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(bx)))
	fB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	W = fA
	cL = fB
	cM = fC
	goto bv
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aR
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aP
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = Y
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 12
	cT = 0
	goto m
bw:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	X = fJ
	goto bx
by:
	fL = m.G0
	cN = fL - 16
	m.G0 = cN
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	F = cO
	cP = base.B2i32(cO == 0)
	Y = cN
	goto bz
bA:
	if cP != 0 {
		goto n
	}
	if F&3 != 0 {
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(F)))
	if fN&31 == 5 {
		aM = F
		goto bG
	}
n:
	goto bB
bC:
	m.StepsLeft = b - 1
	fP = Fn7689(m, F, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		aP = W
		aQ = F
		aR = 0
		goto b
	}
	by = fP
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	goto bF
bH:
	Z = W
	goto bI
bJ:
	m.StepsLeft = b - 1
	fU = Fn9649(m, aM, Z)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fV = m.G1
	if fV == cR {
		aP = Z
		aQ = aM
		aR = cR
		goto b
	}
	aN = fU
	goto bK
bL:
	if aN != 0 {
		bz = aN
		goto bQ
	}
	cS = *(*int32)(unsafe.Add(a, _consts[23]))
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fX != 0 {
		bA = cS
		goto bS
	}
	aO = cS
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5089(m, aO, 25258371, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		aP = Z
		aQ = aO
		aR = 2
		goto b
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = Y + 16
	cT = bz
	goto m
bT:
	m.StepsLeft = b - 1
	Fn5089(m, bA, 25221297, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		aP = Z
		aQ = bA
		aR = 3
		goto b
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if U != 0 {
		c5 = U
		z = V
		goto ak
	}
	aS = y + 72
	goto ah
ai:
	aT = 0
	gh = m.G1
	if gh == 2 {
		goto bW
	}
	aa = aS
	cV = aT
	cW = aT
bX:
	gq = m.G1
	if gq == 2 {
		goto bY
	}
	ab = aT
bZ:
	gx = m.G1
	if gx == 0 {
		goto b0
	}
	G = cV
	cZ = aT
	ac = cW
b1:
	gz = m.G1
	if gz == 0 {
		goto b2
	}
b3:
	gB = m.G1
	c0 = 0
	if base.B2i32(gB == c0)|base.B2i32(ab == c0) != 0 {
		goto b4
	}
	bD = G
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
b7:
	aU = bD
b8:
	gF = m.G1
	if gF != 0 {
		goto b9
	}
	ad = ac + 12
ca:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ab == 1) != 0 {
		goto cb
	}
	aV = aU
cc:
	gJ = m.G1
	if gJ == 0 {
		goto cd
	}
	aW = aV
ce:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(ab == 2) != 0 {
		goto cf
	}
cg:
	gN = m.G1
	if gN == 0 {
		goto ch
	}
	bE = aW
ci:
	gO = m.G1
	if gO == 0 {
		goto cj
	}
	bF = bE
ck:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(ab == 3) != 0 {
		goto cl
	}
cm:
	gR = m.G1
	if gR == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = m.G1
	if g1 == 1 {
		l = c
		n = aS
		o = V
		p = h
		q = e
		r = f
		s = D
		t = x
		u = k
		v = 4
		goto a
	}
	c4 = c3
	goto aj
bW:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(bC)))
	gn = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aa = gm
	cV = gn
	cW = gp
	goto bX
c:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aZ
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aX
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = ac
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	c3 = 0
	goto o
bY:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	ab = gw
	goto bZ
b0:
	gy = m.G0
	cX = gy - 16
	m.G0 = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	G = cY
	cZ = base.B2i32(cY == 0)
	ac = cX
	goto b1
b2:
	if cZ != 0 {
		goto p
	}
	if G&3 != 0 {
		goto p
	}
	gA = *(*int32)(unsafe.Add(a, uint32(G)))
	if gA&31 == 5 {
		aU = G
		goto b8
	}
p:
	goto b3
b4:
	m.StepsLeft = b - 1
	gC = Fn7689(m, G, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		aX = aa
		aY = G
		aZ = 0
		goto c
	}
	bD = gC
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	goto b7
b9:
	ad = aa
	goto ca
cb:
	m.StepsLeft = b - 1
	gH = Fn9649(m, aU, ad)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gI = m.G1
	if gI == c1 {
		aX = ad
		aY = aU
		aZ = c1
		goto c
	}
	aV = gH
	goto cc
cd:
	if aV != 0 {
		bE = aV
		goto ci
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[23]))
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if gK != 0 {
		bF = c2
		goto ck
	}
	aW = c2
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5089(m, aW, 25258371, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		aX = ad
		aY = aW
		aZ = 2
		goto c
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.G0 = ac + 16
	c3 = bE
	goto o
cl:
	m.StepsLeft = b - 1
	Fn5089(m, bF, 25221297, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aX = ad
		aY = bF
		aZ = 3
		goto c
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	c6 = 0
	ae = base.B2i32(h != c6)
	a0 = base.B2i32(e&1 == c6)
	goto am
an:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 5) != 0 {
		goto co
	}
	c7 = e
cp:
	H = c7
	goto ao
co:
	m.StepsLeft = b - 1
	g5 = Fn7474(m, e)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		l = c
		n = ae
		o = z
		p = a0
		q = e
		r = f
		s = D
		t = x
		u = k
		v = 5
		goto a
	}
	c7 = g5
	goto cp
ap:
	i = a0
	goto aq
ar:
	bH = 0
	g9 = m.G1
	if g9 == 2 {
		goto cq
	}
	c8 = bH
cr:
	hg = m.G1
	if i != 0 {
		goto cs
	}
	c9 = 1
ct:
	if c9 == 0 {
		goto cu
	}
	hl = m.G1
	dd = 0
	if base.B2i32(hl == dd)|base.B2i32(c8 == dd) != 0 {
		goto cv
	}
cw:
	hn = m.G1
	if hn == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ht = m.G1
	if ht == 1 {
		l = c
		n = ae
		o = z
		p = i
		q = H
		r = f
		s = D
		t = x
		u = k
		v = 6
		goto a
	}
	a2 = bI
	goto as
cy:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	bI = 0
	goto h
cq:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c8 = hf
	goto cr
cs:
	c9 = hg
	goto ct
cu:
	if x != 0 {
		goto cz
	}
	a1 = 0
cA:
	if z != 0 {
		goto cB
	}
	dc = bH
cC:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = a8
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(i))) = 9
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	bI = 1
	goto h
d:
	bI = bH
	goto h
cz:
	m.StepsLeft = b - 1
	hh = Fn12748(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hi = Fn289(m, x, hh)
	a = m.M
	b = m.StepsLeft
	if hi == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	da = Fn12745(m, x)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto d
	}
	a1 = da
	goto cA
q:
	if a1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12764(m, a1)
	a = m.M
	b = m.StepsLeft
	goto d
cB:
	m.StepsLeft = b - 1
	hj = Fn12748(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hk = Fn289(m, z, hj)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	db = Fn12745(m, z)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto q
	}
	dc = db
	goto cC
cv:
	m.StepsLeft = b - 1
	Fn12610(m, 25178673, 25299517, 938, 25255196)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		goto cy
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if a2 == 0 {
		bT = a2
		bU = z
		bV = i
		bW = H
		bX = f
		bY = D
		bZ = x
		b0 = k
		goto aH
	}
	a3 = y + 16
	goto au
av:
	m.StepsLeft = b - 1
	hw = Fn819(m, f, a3)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		l = c
		n = a3
		o = z
		p = i
		q = H
		r = f
		s = D
		t = x
		u = k
		v = 7
		goto a
	}
	a4 = hw
	goto aw
ax:
	if a4 == 0 {
		du = c
		dv = a4
		dw = z
		dx = i
		dy = H
		b1 = f
		dz = D
		dA = x
		dB = k
		goto aN
	}
	m.G0 = y + 80
	m.StepsLeft = b
	return c
ay:
	m.StepsLeft = b - 1
	Fn5130(m, c, 25215418)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		l = c
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = ak
		t = al
		u = am
		v = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	de = 0
	hD = m.G1
	if hD == 2 {
		goto cD
	}
	au = L
	bK = 5
	df = de
cE:
	hL = m.G1
	if hL == 2 {
		goto cF
	}
	bL = de
cG:
	hS = m.G1
	hT = m.G1
	if hT != 0 {
		goto cH
	}
	a5 = base.B2i32(au != 10)
cI:
	if a5 != 0 {
		goto cJ
	}
	dg = 1
cK:
	if dg != 0 {
		goto cL
	}
cM:
	hX = m.G1
	if hX == 0 {
		goto cN
	}
	bM = a5
cO:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(bL == 1) != 0 {
		goto cP
	}
cQ:
	h1 = m.G1
	if h1 == 0 {
		goto cR
	}
cS:
	ib = m.G1
	if ib == 1 {
		l = c
		n = L
		o = an
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = 9
		goto a
	}
	goto aC
cD:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 12
	hH = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	au = hI
	bK = hJ
	df = hK
	goto cE
r:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = dl
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = au
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dk
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 12
	goto cS
cF:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bL = hR
	goto cG
cH:
	a5 = df
	goto cI
cJ:
	dg = hS
	goto cK
cL:
	hU = m.G1
	dh = 0
	if base.B2i32(hU == dh)|base.B2i32(bL == dh) != 0 {
		goto cT
	}
cU:
	hW = m.G1
	if hW == 0 {
		goto cV
	}
	goto cM
cT:
	di = 0
	m.StepsLeft = b - 1
	Fn5119(m, 25281253, di)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		dk = a5
		dl = di
		goto r
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	hY = Fn5133(m, au)
	a = m.M
	b = m.StepsLeft
	bM = hY
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn5132(m, au, bM, bK)
	a = m.M
	b = m.StepsLeft
	dj = 1
	h0 = m.G1
	if h0 == dj {
		dk = bM
		dl = dj
		goto r
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dm = 0
	ie = m.G1
	if ie == 2 {
		goto cW
	}
	aC = N
	bP = 5
	dn = dm
cX:
	in = m.G1
	if in == 2 {
		goto cY
	}
	bQ = dm
cZ:
	iu = m.G1
	iv = m.G1
	if iv != 0 {
		goto c0
	}
	a6 = base.B2i32(aC != 10)
c1:
	if a6 != 0 {
		goto c2
	}
	do = 1
c3:
	if do != 0 {
		goto c4
	}
c5:
	iz = m.G1
	if iz == 0 {
		goto c6
	}
	bR = a6
c7:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
c9:
	iD = m.G1
	if iD == 0 {
		goto da
	}
db:
	iN = m.G1
	if iN == 1 {
		l = c
		n = av
		o = N
		p = aw
		q = ax
		r = ay
		s = az
		t = aA
		u = aB
		v = 10
		goto a
	}
	goto aF
cW:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(bO)))
	il = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	im = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	aC = ik
	bP = il
	dn = im
	goto cX
s:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = dt
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = ds
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 12
	goto db
cY:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	bQ = it
	goto cZ
c0:
	a6 = dn
	goto c1
c2:
	do = iu
	goto c3
c4:
	iw = m.G1
	dp = 0
	if base.B2i32(iw == dp)|base.B2i32(bQ == dp) != 0 {
		goto dc
	}
dd:
	iy = m.G1
	if iy == 0 {
		goto de
	}
	goto c5
dc:
	dq = 0
	m.StepsLeft = b - 1
	Fn5119(m, 25281253, dq)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		ds = a6
		dt = dq
		goto s
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.StepsLeft = b - 1
	iA = Fn5133(m, aC)
	a = m.M
	b = m.StepsLeft
	bR = iA
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn5132(m, aC, bR, bP)
	a = m.M
	b = m.StepsLeft
	dr = 1
	iC = m.G1
	if iC == dr {
		ds = bR
		dt = dr
		goto s
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	iQ = *(*int32)(unsafe.Add(a, _consts[24]))
	a7 = iQ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5089(m, a7, 25178344, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		l = a7
		n = bT
		o = bU
		p = bV
		q = bW
		r = bX
		s = bY
		t = bZ
		u = b0
		v = 11
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iV = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = iV
	iW = *(*int32)(unsafe.Add(a, _consts[24]))
	b2 = iW
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5089(m, b2, 25208998, y)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		l = b2
		n = dv
		o = dw
		p = dx
		q = dy
		r = b1
		s = dz
		t = dA
		u = dB
		v = 12
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, B, n int32
	var r, aB, aC, aD, s, bv, bw, bx, by, bz, bA, bB, f, bC, bD, aE int32
	var aF, N, C, u, bE, D, o, ag, aG, ah, y, aH, aI, bF, bG, E int32
	var F, O, bH, aJ, P, bI, bJ, bK, bL, bM, Q, bN, bO, bP, bQ, v int32
	var aK, aL, aM, bR, bS, bT, bU, bV, bW, bX, aN, bY, bZ, ai, aO, G int32
	var b0, b1, aj, R, ak, al, b2, aP, b3, b4, S, b5, aQ, b6, b7, am int32
	var b8, b9, ca, cb, cc, cd, T, ce, cf, cg, aR, ch, an, ci, U, cj int32
	var aS, ck, cl, ao, ap, aq, ar, cm, cn, V, co, cp, cq, H, aT, aU int32
	var aV, cr, cs, W, ct, aW, aX, aY, aZ, a0, w, p, c, d, cu, X int32
	var cv, a1, a2, cw, a3, a4, as, Y, q, cx, Z, at, au, cy, cz, cA int32
	var a5, cB, a6, a7, aa, a8, av, a9, e, aw, cC, cD, cE, ab, cF, cG int32
	var ac, cH, cI, cJ, z, cK, cL, cM, cN, ad, cO, cP, cQ, ax, cR, cS int32
	var ba, cT, cU, ae, cV, cW, cX, ay, cY, cZ, bb, c0, c1, af, c2, c3 int32
	var c4, az, c5, c6, bc, c7, bd, be, c8, I, J, K, L, c9, da, db int32
	var bf, bg, bh, bi, dc, dd, aA, de, df, dg, g, h, i, j, k, l int32
	var dh, di, dj, dk, dl, dm, x, dn, do, dp int32
	_ = ct
	A = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	B = l0
	n = l1
	r = l2
	aB = A
	aC = A
	aD = A
	s = A
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	f = A
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	N = aB
	C = aC
	u = aD
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	E = B
	F = N
	O = C
p:
	bH = m.G1
	aJ = 0
	if base.B2i32(bH == aJ)|base.B2i32(f == aJ) != 0 {
		goto q
	}
	an = n
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	U = an
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	ao = E
	ap = U
	aq = F
	ar = O
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	V = ao
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	H = V
	aT = ap
	aU = aq
	aV = ar
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	aY = aT
	aZ = aU
	a0 = aV
F:
	w = H
	p = aY
	c = aZ
	d = a0
b:
	cu = m.G1
	if cu != 0 {
		goto G
	}
	X = base.B2i32(r == 0)
H:
	cv = m.G1
	if cv == 0 {
		goto I
	}
	as = X
	Y = p
	q = s
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	au = as
L:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	a5 = au
P:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	e = a5
	aw = Y
R:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	cE = m.G1
	if cE != 0 {
		goto U
	}
	ab = base.B2i32(c == 2)
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	ac = ab
X:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	z = d
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	ad = ac
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	ax = ad
ad:
	cR = m.G1
	if cR == 0 {
		goto ae
	}
	ae = ax
af:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	ay = ae
ah:
	cY = m.G1
	if cY == 0 {
		goto ai
	}
	af = ay
aj:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	az = af
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
an:
	bd = az
	be = z
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	I = e
	J = bd
	K = be
	L = q
d:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
	bf = I
	bg = J
	bh = K
	bi = L
at:
	dc = m.G1
	if dc == 0 {
		goto au
	}
	aA = bf
av:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = bo
	n = bu
	r = bp
	aB = bq
	aC = br
	aD = bs
	s = bt
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto l
m:
	bD = m.G0
	aE = bD - 32
	m.G0 = aE
	aF = 2
	N = aF
	C = aF
	u = aE
	goto n
o:
	switch B {
	case 0:
		w = B
		p = n
		c = N
		d = C
		goto b
	case 1:
		goto az
	case 2:
	default:
		ao = B
		ap = n
		aq = N
		ar = C
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = base.B2i32(y != 2)
	if aH == 0 {
		goto aA
	}
	if y == 0 {
		goto e
	}
	if y&3 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	bF = base.B2i32(aI&31 == 8)
	if aI&31 == 8 {
		w = bF
		p = n
		c = y
		d = ah
		goto b
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[23]))
	E = bG
	F = y
	O = ah
	goto p
az:
	D = 2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(o != D)
	if ag == 0 {
		goto aB
	}
	if o == 0 {
		goto aC
	}
	aG = base.B2i32(o&3 == 0)
	if o&3 == 0 {
		H = o
		aT = aG
		aU = D
		aV = C
		goto D
	}
	w = o
	p = aG
	c = D
	d = o
	goto b
aB:
	w = o
	p = ag
	c = D
	d = 2
	goto b
aC:
	w = o
	p = ag
	c = D
	d = o
	goto b
aA:
	w = aH
	p = n
	c = 2
	d = ah
	goto b
q:
	P = 0
	bI = m.G1
	if bI == 2 {
		goto aD
	}
	v = F
	aK = P
	aL = P
	aM = P
aE:
	bR = m.G1
	if bR == 2 {
		goto aF
	}
	aN = P
aG:
	bY = m.G1
	if bY == 0 {
		goto aH
	}
	aj = v
	R = aK
	ak = aL
	al = aM
aI:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(aN == aP) != 0 {
		goto aJ
	}
	S = R
aK:
	b5 = m.G1
	if b5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		g = E
		h = n
		i = F
		j = O
		k = s
		l = 0
		goto a
	}
	an = aR
	goto r
aD:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = bN
	aK = bO
	aL = bQ
	aM = bP
	goto aE
aM:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aj
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	aR = 0
	goto f
aF:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aN = bX
	goto aG
aH:
	bZ = m.G0
	ai = bZ - 16
	m.G0 = ai
	if v == 0 {
		goto g
	}
	if v&3 != 0 {
		goto g
	}
	G = v + 4
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	b1 = Fn7645(m, b0)
	a = m.M
	b = m.StepsLeft
	aj = 0
	R = b1
	ak = ai + 15
	al = ai
	goto aI
g:
	switch v {
	case 0:
		G = 28518292
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if v&1 != 0 {
		goto aP
	}
	aO = 28519772
aQ:
	G = aO
	goto c
aO:
	G = 28518288
	goto c
aN:
	G = 28518284
	goto c
aP:
	aO = 28518220
	goto aQ
aJ:
	m.StepsLeft = b - 1
	b3 = Fn10630(m, R, ak, 4971)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aM
	}
	S = b3
	goto aK
aL:
	if S == 2 {
		am = aj
		goto h
	}
	aQ = S + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if b6&32 == 0 {
		am = aQ
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	am = b7
h:
	m.G0 = al + 16
	aR = am
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = an
	U = u + 16
	goto t
u:
	m.StepsLeft = b - 1
	Fn5089(m, E, 25345347, U)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		g = E
		h = U
		i = F
		j = O
		k = s
		l = aS
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	V = cn
	goto z
A:
	m.StepsLeft = b - 1
	Fn5089(m, V, 25362812, u)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		g = V
		h = ap
		i = aq
		j = ar
		k = s
		l = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	W = cs & 31
	ct = base.B2i32(W == 8)
	if W == 8 {
		goto aR
	}
	aW = H
aS:
	if W == 8 {
		goto aT
	}
	aX = 2
aU:
	aY = W
	aZ = aX
	a0 = aW
	goto F
aR:
	aW = 2
	goto aS
aT:
	aX = H
	goto aU
G:
	X = w
	goto H
I:
	if X != 0 {
		I = X
		J = p
		K = d
		L = s
		goto d
	}
	a1 = r & 3
	if a1 != 0 {
		I = a1
		J = p
		K = d
		L = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = base.B2i32(a2&31 != 12)
	if a2&31 != 12 {
		I = cw
		J = p
		K = d
		L = s
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = a3 & -2
	as = a4
	Y = a3
	q = a4
	goto J
K:
	Z = as
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27717972 {
		a5 = Z
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if at != 0 {
		Z = at
		goto aV
	}
	au = at
	goto L
M:
	m.StepsLeft = b - 1
	Fn5129(m, q, 27717972)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = au
		h = Y
		i = c
		j = d
		k = q
		l = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a6 = r + 20
	a7 = Y & 1
	if a7 == 0 {
		goto aW
	}
	av = a6
	a9 = a7
aX:
	*(*int32)(unsafe.Add(a, uint32(av)+368)) = 2
	e = av
	aw = a9
	goto R
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = base.B2i32(aa == 0)
	if aa == 0 {
		bf = aa
		bg = a8
		bh = d
		bi = q
		goto at
	}
	av = aa
	a9 = a8
	goto aX
S:
	m.StepsLeft = b - 1
	Fn2006(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = e
		h = aw
		i = c
		j = d
		k = q
		l = 4
		goto a
	}
	goto T
U:
	ab = aw
	goto V
W:
	if ab != 0 {
		bd = ab
		be = d
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = cG
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn6041(m, c, ac)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = e
		h = ac
		i = c
		j = d
		k = q
		l = 5
		goto a
	}
	z = cI
	goto Z
aa:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	cM = cL&254 | base.B2i32(z&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = cN
	goto ab
ac:
	m.StepsLeft = b - 1
	cP = Fn6041(m, c, ad)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = e
		h = ad
		i = c
		j = z
		k = q
		l = 6
		goto a
	}
	ax = cP
	goto ad
ae:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if ax&-3 != 0 {
		goto aY
	}
	ba = 0
aZ:
	cT = cS&253 | ba
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = cU
	goto af
aY:
	ba = 2
	goto aZ
ag:
	m.StepsLeft = b - 1
	cW = Fn6041(m, c, ae)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = e
		h = ae
		i = c
		j = z
		k = q
		l = 7
		goto a
	}
	ay = cW
	goto ah
ai:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if ay&-3 != 0 {
		goto a0
	}
	bb = 0
a1:
	c0 = cZ&251 | bb
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, _consts[28]))
	af = c1
	goto aj
a0:
	bb = 4
	goto a1
ak:
	m.StepsLeft = b - 1
	c3 = Fn6041(m, c, af)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = e
		h = af
		i = c
		j = z
		k = q
		l = 8
		goto a
	}
	az = c3
	goto al
am:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if az&-3 != 0 {
		goto a2
	}
	bc = 0
a3:
	c7 = c6&247 | bc
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(c7)
	goto an
a2:
	bc = 8
	goto a3
ap:
	m.G0 = u + 32
	m.StepsLeft = b
	return r
aq:
	m.StepsLeft = b - 1
	Fn5130(m, r, 25218077)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = I
		h = J
		i = c
		j = K
		k = L
		l = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dd = *(*int32)(unsafe.Add(a, _consts[23]))
	aA = dd
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5089(m, aA, 25186825, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aA
		h = bg
		i = c
		j = bh
		k = bi
		l = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2555(m *base.Module, l0 int32, l1 int32) int32 {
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
	cT = Fn2987(m, s, D, a2, C)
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
	bD = 28492804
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
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[29]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[29]))))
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
	dx = Fn2987(m, s, aQ, o, aP)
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
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = Fn2295(m, E, V)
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
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	G = base.B2i32(bb == 0)
	goto u
v:
	if G != 0 {
		aw = G
		ag = x
		aj = y
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bi) <= 32767 {
		goto ag
	}
ah:
	ai = *(*int64)(unsafe.Add(a, _consts[33]))
	if ai <= 0 {
		W = ai
		goto d
	}
	aF = base.I64_extend_i32_s(s)
	z = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	if ai-aF <= z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	W = z
d:
	bj = *(*int32)(unsafe.Add(a, _consts[36]))
	I = bj
	X = W
	goto A
ag:
	*(*int32)(unsafe.Add(a, _consts[32])) = 32768
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[37]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bu = 28492408
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = bv + ad
	*(*int32)(unsafe.Add(a, _consts[34])) = ae
	bw = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(bw) < uint32(ae) {
		goto aj
	}
ak:
	bx = 28492444
	by = *(*int32)(unsafe.Add(a, _consts[40]))
	af = by + 1
	*(*int32)(unsafe.Add(a, _consts[40])) = af
	bz = *(*int32)(unsafe.Add(a, _consts[41]))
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
	*(*int32)(unsafe.Add(a, _consts[39])) = ae
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[41])) = af
	goto am
J:
	bC = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[42]))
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
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var T, a3, a4, a5, a6, a7, o, a8, a9, ba, bb, b, U, g, ao, bc int32
	var bd, be, bf, bg, bh, bi, k, bj, ap, c, aq, bk, l, bl, H, bm int32
	var ar, bn, as, bo, bp, I, bq, br, bs, V, bt, W, bu, bv, bw, bx int32
	var by, X, bz, bA, bB, e, Y, at, bC, bD, bE, bF, bG, bH, bI, au int32
	var bJ, bK, bL, av, aw, J, y, ax, ay, bM, az, bN, bO, Z, bP, bQ int32
	var bR, bS, bT, aA, aa, bU, aB, aC, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var ab, b3, b4, b5, aD, b6, b7, aE, b8, b9, ca, aF, z, cb, cc, cd int32
	var ce, cf, h, cg, aG, ch, K, ci, aH, aI, ac, ad, cj, ck, cl, cm int32
	var aJ, L, p, cn, co, aK, A, cp, aL, ae, cq, cr, cs, aM, aN, ct int32
	var N, B, cu, aO, aP, af, cv, cw, cx, O, cy, cz, aQ, ag, i, cA int32
	var cB, ah, cC, aR, ai, aj, cD, cE, C, cF, cG, P, cH, cI, cJ, aS int32
	var cK, cL, ak, cM, cN, cO, aT, D, cP, aU, cQ, Q, cR, cS, cT, aV int32
	var al, cU, cV, cW, f, cX, aW, aX, cY, q, r, s, cZ, c0, c1, c2 int32
	var c3, c4, t, c5, c6, c7 int32
	var c8, j, c9, u, am, da, aY, db, n, aZ, R, E, a0, a1, v int64
	var dc, w, F, an, dd, de, a2, G, S, x float64
	_ = ce
	T = 0
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	b = l0
	U = l1
	g = l2
	ao = T
	j = 0
	w = float64(0)
m:
	bc = m.G1
	if bc == 2 {
		goto n
	}
	k = T
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	c = ao
	aq = T
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	l = U
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	H = l
u:
	bm = m.G1
	if H != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	V = H
A:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
C:
	b7 = m.G1
	if b7 == 0 {
		f = c
		goto a
	}
	aE = V
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aG = aE
F:
	ch = m.G1
	if ch != 0 {
		goto G
	}
	K = base.B2i32(c&8 == 0)
H:
	ci = m.G1
	if ci == 0 {
		goto I
	}
	ad = K
J:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
	a2 = w
L:
	cl = m.G1
	if cl == 0 {
		goto M
	}
	aJ = c
N:
	L = ad
	p = aJ
	R = j
	G = a2
d:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aK = L
	A = p
	E = R
	S = G
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
	ae = aK
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	N = ae
	B = A
V:
	cu = m.G1
	if cu == 0 {
		goto W
	}
	af = N
X:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 4) != 0 {
		goto Y
	}
	O = B
Z:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
	aQ = O
ab:
	ag = af
	i = aQ
e:
	cA = m.G1
	if cA == 0 {
		goto ac
	}
	ah = ag
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	ai = ah
	aj = i
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	C = aj
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	P = ai
aj:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 5) != 0 {
		goto ak
	}
	aS = P
al:
	cK = m.G1
	if cK != 0 {
		goto am
	}
	a0 = base.I64_extend_i32_s(aS)
an:
	a1 = a0
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	aT = C
aq:
	D = aT
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
	aU = D
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	aV = aU
av:
	al = aV
f:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
ax:
	f = al
a:
	cX = m.G1
	if cX != 0 {
		goto ay
	}
	aW = 0
az:
	aX = aW
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 32
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c8 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	dc = *(*float64)(unsafe.Add(a, uint32(o)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = a8
	U = bb
	g = a9
	ao = ba
	j = c8
	w = dc
	goto m
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = x
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 32
	m.StepsLeft = d
	return 0
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = bi
	goto o
p:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = ap
	aq = ap & 1
	goto q
r:
	if aq != 0 {
		f = c
		goto a
	}
	l = U - 65
	goto s
t:
	switch l {
	case 0:
	default:
		aK = l
		A = c
		E = j
		S = w
		goto P
	case 2:
		V = l
		goto A
	case 3:
		aE = l
		goto D
	case 4:
		aG = l
		goto F
	}
	H = c & 16
	goto u
v:
	ar = bm
	goto w
x:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(k == as) != 0 {
		goto aC
	}
aD:
	bp = m.G1
	if bp == 0 {
		goto aE
	}
	goto y
aC:
	m.StepsLeft = d - 1
	Fn2771(m, b, 66, g)
	a = m.M
	d = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = H
		r = c
		v = j
		x = w
		s = 0
		goto b
	}
	goto aD
aE:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if I&2 == 0 {
		f = I
		goto a
	}
	bq = I&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bq)
	f = I
	goto a
z:
	bs = c & 62032
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bs)
	f = c
	goto a
B:
	W = 0
	bu = m.G1
	if bu == 2 {
		goto aF
	}
	e = b
	Y = W
	at = W
aG:
	bC = m.G1
	if bC == 2 {
		goto aH
	}
	au = W
aI:
	bJ = m.G1
	bK = m.G1
	if bK != 0 {
		goto aJ
	}
	bL = m.G0
	av = bL - 16
	m.G0 = av
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	J = aw
	y = av
	ax = aw & 45
aK:
	if ax != 0 {
		goto aL
	}
	ay = 1
aM:
	if ay != 0 {
		goto aN
	}
	aC = J
aO:
	bV = m.G1
	if bV == 0 {
		goto aP
	}
g:
	aD = 1
	b6 = m.G1
	if b6 == aD {
		q = V
		r = c
		v = j
		x = w
		s = aD
		goto b
	}
	goto C
aF:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(X)))
	bA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e = bz
	Y = bA
	at = bB
	goto aG
aQ:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	goto g
aH:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto aI
aJ:
	J = Y
	y = at
	ax = Y
	goto aK
aL:
	ay = bJ
	goto aM
aN:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(au == az) != 0 {
		goto aR
	}
	Z = J
aS:
	bP = m.G1
	if bP != 0 {
		goto aT
	}
	if Z&2 != 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = d - 1
	bT = Fn2501(m, bQ, y+8, bR, bS)
	a = m.M
	d = m.StepsLeft
	if 1 < bT {
		goto h
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	am = c9
i:
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	aa = 4
j:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	aB = bU&-3520 | aa
aU:
	aC = aB
	goto aO
aR:
	m.StepsLeft = d - 1
	bN = Fn2500(m, e, e)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto aQ
	}
	Z = bN
	goto aS
aT:
	aB = Z
	goto aU
h:
	F = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(F, float64(-9.223372036854775e+18)) != 0 {
		u = int64(-9223372036854775807 - 1)
		goto k
	}
	if base.F64_gt(F, float64(9.223372036854775e+18)) != 0 {
		u = 9223372036854775807
		goto k
	}
	u = base.I64_trunc_sat_f64_s(F)
k:
	if base.F64_eq(F, float64(0)) != 0 {
		am = u
		goto i
	}
	aA = 8
	if uint64(u-2251799813685248) < 18442240474082181120 {
		aa = aA
		goto j
	}
	if base.I64_reinterpret_f64(F) != base.I64_reinterpret_f64(base.F64_convert_i64_s(u)) {
		aa = aA
		goto j
	}
	am = u
	goto i
aP:
	bW = aC & 64493
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bW)
	m.G0 = y + 16
	goto g
E:
	if c&36 != 0 {
		goto aV
	}
	if c&8 != 0 {
		goto aW
	}
	aY = 0
	if c&18 == 0 {
		h = c
		n = aY
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b9 == 0 {
		h = c
		n = aY
		goto c
	}
	ca = m.G0
	aF = 16
	z = ca - aF
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = d - 1
	ce = Fn2501(m, cb, z+8, cc, cd)
	a = m.M
	d = m.StepsLeft
	db = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + aF
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	h = cf
	n = db
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	cg = h&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cg)
	f = h
	goto a
aV:
	da = *(*int64)(unsafe.Add(a, uint32(b)))
	h = c
	n = da
	goto c
aW:
	an = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(an, float64(-9.223372036854775e+18)) != 0 {
		goto aX
	}
	if base.F64_gt(an, float64(9.223372036854775e+18)) != 0 {
		goto aY
	}
	h = c
	n = base.I64_trunc_sat_f64_s(an)
	goto c
aX:
	h = c
	n = int64(-9223372036854775807 - 1)
	goto c
aY:
	h = c
	n = 9223372036854775807
	goto c
G:
	K = aG
	goto H
I:
	if K == 0 {
		goto aZ
	}
	aH = 0
	aI = base.B2i32(c&36 == aH)
	if aI == aH {
		goto a0
	}
	ac = c & 18
	if ac == 0 {
		goto a1
	}
	ad = ac
	goto J
aZ:
	dd = *(*float64)(unsafe.Add(a, uint32(b)))
	L = K
	p = c
	R = j
	G = dd
	goto d
a0:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	L = aI
	p = c
	R = aZ
	G = base.F64_convert_i64_s(aZ)
	goto d
a1:
	L = ac
	p = c
	R = j
	G = float64(0)
	goto d
K:
	m.StepsLeft = d - 1
	de = Fn2300(m, b)
	a = m.M
	d = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		q = ad
		r = c
		v = j
		x = w
		s = 2
		goto b
	}
	a2 = de
	goto L
M:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aJ = cm
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(b))) = G
	co = p&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(co)
	f = p
	goto a
Q:
	aL = A | int32(uint32(A)>>3)&2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	ae = aL
	goto R
S:
	m.StepsLeft = d - 1
	Fn2771(m, b, 66, g)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = ae
		r = A
		v = E
		x = S
		s = 3
		goto b
	}
	goto T
U:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aN = aM & -1085
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aN)
	if g != 1 {
		goto a2
	}
a3:
	N = aM & 2
	B = aN
	goto V
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct & -2
	goto a3
W:
	if N == 0 {
		goto a4
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aP = base.B2i32(g == aO)
	if g == aO {
		ag = aP
		i = B
		goto e
	}
	af = aP
	goto X
a4:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	ag = N
	i = B
	goto e
Y:
	m.StepsLeft = d - 1
	cw = Fn2444(m, b, g)
	a = m.M
	d = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		q = af
		r = B
		v = E
		x = S
		s = 4
		goto b
	}
	O = cw
	goto Z
aa:
	if O != 0 {
		aX = O
		goto aA
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aQ = cz
	goto ab
ac:
	if i&25090 != 2 {
		f = i
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cB != 1 {
		f = i
		goto a
	}
	ah = base.B2i32(i&4096 == 0)
	goto ad
ae:
	if ah != 0 {
		aU = i
		goto at
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = base.B2i32(aR != 1447)
	aj = aR
	goto af
ag:
	if ai != 0 {
		D = aj
		goto ar
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = cE
	goto ah
ai:
	if C == 0 {
		a1 = 0
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, _consts[38]))
	P = cG
	goto aj
ak:
	m.StepsLeft = d - 1
	cI = m.T0[P].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	d = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = P
		r = C
		v = E
		x = S
		s = 5
		goto b
	}
	aS = cI
	goto al
am:
	a0 = E
	goto an
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint64(base.I64_extend_i32_s(ak+1)) <= uint64(a1)) {
		cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
		aT = cO
		goto aq
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+cM))) = uint8(cN)
	al = ak
	goto f
as:
	if D == 1448 {
		al = D
		goto f
	}
	f = D
	goto a
au:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cR <= Q {
		f = Q
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+cS))) = uint8(cT)
	aV = Q
	goto av
aw:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	cW = cV | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cW)
	goto ax
ay:
	aW = f
	goto az
aB:
	m.StepsLeft = d
	return aX
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, cD, cE, cF, cG, cH, h, cI, cJ, cK, cL, cM, cN, cO, cP, c int32
	var G, aZ, a0, a1, a2, a3, ag, cQ, cR, cS, cT, cU, cV, cW, a4, cX int32
	var cY, a5, cZ, ah, e, c0, a6, ai, z, c1, a7, c2, aj, c3, f, A int32
	var ak, a8, a9, ba, bb, al, bc, p, bd, H, am, j, an, ao, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, I, ap, aq, bq, q, br int32
	var J, ar, k, as, at, bs, bt, bu, bv, c4, K, bw, bx, by, au, L int32
	var N, av, c5, r, s, bz, bA, O, aw, bB, ax, t, ay, c6, u, P int32
	var bC, bD, B, c7, c8, c9, Q, bE, bF, bG, bH, da, R, o, az, aA int32
	var aB, bI, db, bJ, dc, bK, v, bL, S, aC, l, aD, bM, aE, bN, aF int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, dd, T, bX, w, C, aG, de int32
	var d, df, dg, dh, bY, aH, di, aI, dj, dk, bZ, b0, b1, U, dl, aJ int32
	var V, aK, dm, b2, aL, dn, do, dp, dq, dr, W, ds, dt, du, g, aM int32
	var aN, dv, dw, dx, dy, dz, dA, dB, aO, dC, b3, dD, dE, X, dF, dG int32
	var dH, dI, dJ, b4, dK, b5, aP, dL, b6, dM, dN, b7, b8, D, dO, b9 int32
	var dP, ca, cb, cc, dQ, dR, dS, dT, dU, dV, Y, dW, dX, dY, cd, dZ int32
	var Z, d0, ce, cf, cg, d1, aa, aQ, d2, d3, E, d4, d5, d6, ch, ci int32
	var ab, d7, cj, ck, x, aR, ac, aS, cl, aT, d8, y, ad, cm, cn, F int32
	var d9, ea, eb, ae, co, cp, ec, ed, ee, ef, eg, aU, cq, aV, cr, aW int32
	var cs, ct, cu, aX, eh, ei, ej, ek, el, em, i, en, eo, ep int32
	var eq, af, cv, cw, cx, cy, cz, cA, er, aY, cB, cC int64
	n = 0
	cD = m.G1
	if cD == 2 {
		goto m
	}
	c = l0
	G = l1
	af = l2
	aZ = n
	a0 = n
	a1 = n
	a2 = n
	a3 = n
	ag = n
n:
	cQ = m.G1
	if cQ == 2 {
		goto o
	}
	a4 = n
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	ah = a1
	e = a2
r:
	c0 = m.G1
	if c0 == 0 {
		goto s
	}
	ai = aZ
	z = ah
t:
	c1 = m.G1
	if c1 == 0 {
		goto u
	}
	au = ai
	L = a0
	N = z
	av = a3
v:
	c5 = m.G1
	if c5 == 0 {
		goto w
	}
	T = au
	bX = L
	w = N
	C = av
	aG = ag
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	V = T
	aK = bX
z:
	dm = m.G1
	b2 = 0
	if base.B2i32(dm == b2)|base.B2i32(a4 == b2) != 0 {
		goto A
	}
	Z = aK
B:
	d0 = m.G1
	if Z != 0 {
		goto C
	}
	ce = 1
D:
	if ce == 0 {
		E = Z
		goto E
	}
	cf = V
	cg = Z
F:
	d1 = m.G1
	if d1 == 0 {
		goto G
	}
	aa = cf
	aQ = cg
f:
	d2 = m.G1
	if d2 == 0 {
		goto H
	}
I:
	E = aQ
E:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	ci = aG
K:
	ab = ci
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
b:
	ec = m.G1
	if ec == 0 {
		goto N
	}
g:
	ef = m.G1
	if ef == 0 {
		goto O
	}
h:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 40
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	eq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cI
	G = cP
	af = eq
	aZ = cJ
	a0 = cK
	a1 = cL
	a2 = cM
	a3 = cN
	ag = cO
	goto n
Q:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aG
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 40
	m.StepsLeft = b
	return 0
o:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a4 = cW
	goto p
q:
	cY = m.G0
	a5 = cY - 32
	m.G0 = a5
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = base.B2i32(cZ == G)
	e = a5
	goto r
s:
	if ah != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = base.B2i32(a6 == 0)
	z = a6
	goto t
u:
	if ai != 0 {
		goto g
	}
	a7 = c + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if c2&1 == 0 {
		goto R
	}
	bx = z
S:
	by = *(*int32)(unsafe.Add(a, uint32(a7)))
	au = by
	L = base.B2i32(by == 0)
	N = bx
	av = a7
	goto v
R:
	aj = 0
	c3 = m.G0
	f = c3 - 176
	m.G0 = f
	base.MemoryFill(m, f, aj, int32(160))
	if z != 0 {
		goto T
	}
	bp = aj
U:
	I = bp
	ap = 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+ap<<2)))
	if aq == 0 {
		K = I
		goto i
	}
	if I == 0 {
		goto W
	}
	bq = aq
	q = I
	br = f + 160
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int64)(unsafe.Add(a, uint32(q)))
	ar = br
	as = bq
	J = ar
	k = as
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int64)(unsafe.Add(a, uint32(k)))
	if cx <= cy {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bt != 0 {
		ar = k
		as = bt
		J = ar
		k = as
		goto Y
	}
	bu = q
	bv = k
aa:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	K = c4
i:
	bw = ap + 1
	if bw != 40 {
		I = K
		ap = bw
		goto V
	}
	m.G0 = f + 176
	bx = K
	goto S
T:
	A = z
	ak = aj
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a9
	if ak == a9 {
		goto ac
	}
	ba = A
	bb = ak
	al = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = ba
	p = bb
	bd = f + 160
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int64)(unsafe.Add(a, uint32(p)))
	am = bd
	an = bc
	H = am
	j = an
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int64)(unsafe.Add(a, uint32(j)))
	if cv <= cw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bf != 0 {
		am = j
		an = bf
		H = am
		j = an
		goto af
	}
	bg = p
	bh = j
ah:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	bi = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(f+al<<2))) = 0
	bj = al + 1
	bk = f + bj<<2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		ba = bi
		bb = bl
		al = bj
		goto ad
	}
	bm = bi
	bn = bk
ai:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 != 0 {
		A = a8
		ak = bo
		goto ab
	}
	bp = bo
	goto U
ac:
	bm = A
	bn = f
	goto ai
ag:
	if cv < cw {
		goto aj
	}
	ao = H
ak:
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if be != 0 {
		bc = j
		p = be
		bd = ao
		goto ae
	}
	bg = j
	bh = ao
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = p
	ao = p
	goto ak
W:
	K = aq
	goto i
Z:
	if cx < cy {
		goto al
	}
	at = J
am:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bs != 0 {
		bq = k
		q = bs
		br = at
		goto X
	}
	bu = k
	bv = at
	goto aa
al:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = q
	at = q
	goto am
w:
	if L == 0 {
		goto an
	}
	bT = L
	bU = N
	bV = av
	bW = ag
ao:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	T = dd
	bX = bT
	w = bU
	C = bV
	aG = bW
	goto x
an:
	r = au
	s = N
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bz == 0 {
		goto aq
	}
	bF = 8
	bG = r + bF
	bH = e + bF
	da = m.G0
	R = da - 16
	m.G0 = R
	az = bz
	aB = e + 12
	o = az
	aA = aB
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bI != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = o
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bJ != 0 {
		az = bJ
		aB = o + 8
		o = az
		aA = aB
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = o
	m.G0 = R + 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = e + 16
	v = dc
	bL = s
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int64)(unsafe.Add(a, uint32(v)))
	aC = bK
	aD = bL
	S = aC
	l = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l)))
	if cz <= cA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aF != 0 {
		aC = l
		aD = aF
		S = aC
		l = aD
		goto av
	}
	bO = l
	bP = aF
	bQ = v
ax:
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bS != 0 {
		r = bS
		s = bR
		goto ap
	}
	bT = bP
	bU = bR
	bV = bG
	bW = bH
	goto ao
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	if bA == 0 {
		goto ay
	}
	aw = 1
	ax = s
	ay = bA
	O = aw
	bB = ax
	t = ay
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bB
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c6
	u = e + 16
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto aA
	}
	if 2 <= O {
		goto aB
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	Q = P
c:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Q
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bE != 0 {
		aw = O + 1
		ax = t
		ay = bE
		O = aw
		bB = ax
		t = ay
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	goto b
aA:
	Q = 0
	goto c
aB:
	bC = O - 1
	m.StepsLeft = b - 1
	bD = Fn2865(m, u, bC)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = bD
		c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
		*(*int32)(unsafe.Add(a, uint32(u))) = c7
		m.StepsLeft = b - 1
		c8 = Fn2865(m, u, bC)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = c8
		Q = B
		goto c
	}
	Q = bD
	goto c
as:
	m.StepsLeft = b - 1
	Fn2866(m, bI, aA, R+12)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = o
	goto at
aw:
	bM = base.B2i32(cA <= cz)
	if bM == 0 {
		goto aC
	}
	aE = S
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bN != 0 {
		bK = aE
		v = bN
		bL = l
		goto au
	}
	bO = aE
	bP = bM
	bQ = l
	goto ax
aC:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = v
	aE = v
	goto aD
y:
	if T == 0 {
		goto aE
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U + 16
	dl = T - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	if U == 0 {
		goto b
	}
	ab = U
	goto L
d:
	V = d
	aK = aJ
	goto z
aE:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+332)))
	if uint32(df) <= 1015 {
		goto aF
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if aH != 0 {
		goto aG
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if aI != 0 {
		goto aH
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+352))
	bZ = dk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = bZ
	aJ = bZ
	goto d
aI:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		aJ = b1
		goto d
	}
	cf = d
	cg = b1
	goto F
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if dg != 0 {
		goto aI
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+348))
	bY = dh + 1
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = bY
	aJ = bY
	goto d
aG:
	di = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = di
	aa = d
	aQ = aH
	goto f
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = dj
	aa = d
	aQ = aI
	goto f
A:
	aL = 0
	dn = m.G1
	if dn == 2 {
		goto aJ
	}
	g = V
	aY = 1016
	aM = aL
	aN = aL
aK:
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	aO = aL
aM:
	dC = m.G1
	b3 = 0
	if base.B2i32(dC == b3)|base.B2i32(aO == b3) != 0 {
		goto aN
	}
	X = aM
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
	aP = aN
aQ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aO == 1) != 0 {
		goto aR
	}
aS:
	dN = m.G1
	if dN == 0 {
		goto aT
	}
a:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		goto Q
	}
	Z = cd
	goto B
aJ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(W)))
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	du = *(*int32)(unsafe.Add(a, uint32(W)+16))
	er = *(*int64)(unsafe.Add(a, uint32(W)+4))
	g = ds
	aY = er
	aM = dt
	aN = du
	goto aK
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = cc
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cb
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	cd = 0
	goto j
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aO = dB
	goto aM
aN:
	m.StepsLeft = b - 1
	dD = Fn2292(m, aY)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ca = aM
		cb = aN
		cc = 0
		goto k
	}
	X = dD
	goto aO
aP:
	if X != 0 {
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if dH != 0 {
		goto a
	}
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < dJ {
		goto aV
	}
aW:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(b4)
	dK = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = dK + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if b5 == b4 {
		goto a
	}
	aP = b5
	goto aQ
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto aW
aR:
	m.StepsLeft = b - 1
	Fn2352(m, aP, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dM = m.G1
	if dM == b6 {
		ca = X
		cb = aP
		cc = b6
		goto k
	}
	goto aS
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = 7
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+164))
	if b8 == 0 {
		goto a
	}
	D = b8
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	dO = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = dO + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if b9 != 0 {
		D = b9
		goto aX
	}
	goto a
aU:
	cd = X
	goto j
C:
	ce = d0
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto b
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)+344))
	*(*int32)(unsafe.Add(a, uint32(aa)+344)) = d3 + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 24
	d5 = 62
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	ch = E + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = ch
	ci = ch
	goto K
M:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cj
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = cB
	ck = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cB
	if ck == cj {
		goto aY
	}
	aR = ck
	aS = 1
	aT = w
	x = aR
	ac = aS
	cl = aT
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cl
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d8
	y = e + 16
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad == 0 {
		goto a0
	}
	if 2 <= ac {
		goto a1
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = eb
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	ae = ad
e:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ae
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if co != 0 {
		aR = co
		aS = ac + 1
		aT = x
		x = aR
		ac = aS
		cl = aT
		goto aZ
	}
	cp = x
a2:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cp
	goto b
aY:
	cp = w
	goto a2
a0:
	ae = 0
	goto e
a1:
	cm = ac - 1
	m.StepsLeft = b - 1
	cn = Fn2865(m, y, cm)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = cn
		d9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
		*(*int32)(unsafe.Add(a, uint32(y))) = d9
		m.StepsLeft = b - 1
		ea = Fn2865(m, y, cm)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = ea
		ae = F
		goto e
	}
	ae = cn
	goto e
N:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	ee = ed | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(ee)
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	goto h
P:
	aU = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cq == aU {
		aX = aU
		goto l
	}
	aV = cq
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cr != 0 {
		goto a4
	}
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cu != 0 {
		aV = cu
		goto a3
	}
	aX = aU
l:
	m.G0 = e + 32
	m.StepsLeft = b
	return aX
a4:
	aW = cr
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int64)(unsafe.Add(a, uint32(aW)))
	if cC < af {
		goto a7
	}
	if cC <= af {
		goto a8
	}
	cs = 12
a9:
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aW)))
	if ct != 0 {
		aW = ct
		goto a6
	}
	goto a5
a7:
	cs = 8
	goto a9
a8:
	aX = 1
	goto l
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cw = Fn3324(m, a4, ac, j, -1)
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
	cD = Fn3111(m, ah, j, bd, bd)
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
	cL = Fn2523(m, h, 15, aw, aw, aw)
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
	Fn3088(m, c, e, al)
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
	Fn2281(m, an, e)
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
	by = 28492824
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
	ds = Fn2308(m, ap, 72)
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
	Fn2281(m, ap, T)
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
	ec = Fn2309(m, o, f, aX)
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
	Fn2529(m, o, f)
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
	Fn2281(m, o, V)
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
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, F int32
	var d, U, aV, aW, aX, aY, aZ, ca, cb, cc, cd, ce, cf, cg, n, ch int32
	var as, V, a0, a1, a2, at, a3, au, s, ci, cj, ck, h, i, G, H int32
	var I, o, cl, a4, cm, a5, cn, co, W, cp, a6, av, cq, cr, cs, a7 int32
	var ct, X, cu, a8, a9, cv, aw, cw, J, cx, ba, bb, ax, e, cy, bc int32
	var bd, be, bf, ay, az, cz, Y, Z, aa, aA, cA, bg, bh, bi, aB, t int32
	var aC, cB, c, bj, cC, aD, aE, bk, cD, bl, cE, cF, ab, ac, cG, cH int32
	var bm, bn, cI, ad, bo, bp, bq, K, br, bs, cJ, aF, cK, aG, aH, ae int32
	var bt, bu, cL, bv, aI, cM, af, bw, L, p, aJ, aK, bx, aL, aM, ag int32
	var cN, N, O, f, q, ah, cO, by, cP, cQ, cR, ai, cS, bz, aN, cT int32
	var cU, cV, cW, aj, cX, bA, bB, cY, ak, bC, cZ, u, c0, bD, aO, bE int32
	var bF, bG, bH, bI, c1, bJ, al, v, P, Q, k, c2, c3, am, c4, c5 int32
	var an, c6, c7, c8, aP, c9, da, bK, db, dc, bL, bM, bN, bO, aQ, dd int32
	var de, aR, df, dg, dh, bP, bQ, bR, di, bS, ao, ap, aq, dj, bT, bU int32
	var dk, w, x, y, z, A, B, C, D, dl, dm, dn, do, dp, dq, j int32
	var dr, ds, dt int32
	var du, ar, R, aS, aT, l, S, aU, bV, bW, T, E int64
	_, _ = da, db
	r = 0
	bX = m.G1
	if bX == 2 {
		goto o
	}
	F = l0
	d = l1
	U = l2
	aV = r
	aW = r
	aX = r
	aY = r
	aZ = r
	ar = 0
p:
	ca = m.G1
	if ca == 2 {
		goto q
	}
	n = r
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	h = F
	i = aV
	G = aW
	H = aX
	I = aY
	o = aZ
t:
	cl = m.G1
	if H != 0 {
		goto u
	}
	a4 = 1
v:
	if a4 != 0 {
		goto w
	}
	av = H
x:
	cq = m.G1
	if cq != 0 {
		goto y
	}
	R = base.I64_extend_i32_s(h)
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	X = av
B:
	cu = m.G1
	if X != 0 {
		goto C
	}
	a8 = 1
D:
	if a8 == 0 {
		J = X
		aT = R
		goto E
	}
	a9 = X
	aS = R
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	J = a9
	aT = aS
E:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	bb = h
I:
	ax = bb
	e = J
	l = aT
g:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	Y = ax
	Z = i
	aa = G
	aA = I
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	N = Y
	O = Z
	f = aa
	q = aA
	ah = o
M:
	cO = m.G1
	if O != 0 {
		goto N
	}
	by = 1
O:
	if by != 0 {
		goto P
	}
	aN = O
Q:
	cT = m.G1
	if cT != 0 {
		goto R
	}
	S = base.I64_extend_i32_s(f)
S:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(n == 3) != 0 {
		goto T
	}
	aj = aN
U:
	cX = m.G1
	if aj != 0 {
		goto V
	}
	bA = 1
W:
	if bA == 0 {
		u = aj
		bV = S
		goto X
	}
	bB = aj
	aU = S
Y:
	cY = m.G1
	if cY == 0 {
		goto Z
	}
	u = bB
	bV = aU
X:
	c0 = m.G1
	if c0 == 0 {
		goto aa
	}
	bE = N
	bF = u
	bG = f
	bH = q
	bI = ah
	bW = bV
ab:
	c1 = m.G1
	if c1 != 0 {
		goto ac
	}
	bJ = 1
ad:
	al = bE
	v = bF
	P = bG
	Q = bH
	k = bJ
	T = bW
c:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	am = al
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	an = am
ah:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(n == 4) != 0 {
		goto ai
	}
	aP = an
aj:
	c9 = m.G1
	if c9 == 0 {
		goto ak
	}
	bM = aP
	bN = d
al:
	bO = bM
	aQ = bN
am:
	dd = m.G1
	if dd == 0 {
		goto an
	}
	aR = bO
ao:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 5) != 0 {
		goto ap
	}
aq:
	dh = m.G1
	if dh == 0 {
		goto ar
	}
	bP = aQ
	bQ = v
	bR = k
as:
	di = m.G1
	if di != 0 {
		goto at
	}
	bS = 0
au:
	ao = bP
	ap = bS
	aq = bR
d:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	bT = aq
aw:
	bU = bT
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 40
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	du = *(*int64)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = b2
	d = b9
	U = b3
	aV = b4
	aW = b5
	aX = b7
	aY = b6
	aZ = b8
	ar = du
	goto p
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = D
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
	m.StepsLeft = b
	return 0
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	n = cg
	goto r
s:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int32)(unsafe.Add(a, uint32(U))) = as
	if F == as {
		goto az
	}
	V = F - 2
	a0 = F - 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 1
	a2 = a0 + a1
	at = V + a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if a3 == 32 {
		V = at
		a0 = a2
		goto aA
	}
	au = a3
	s = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= base.I32_extend8_s(au) {
		goto aC
	}
aD:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(s+at+2))))
	au = cj
	s = s + 1
	goto aB
az:
	m.StepsLeft = b
	return 1
aE:
	if s == 0 {
		goto aF
	}
	ck = *(*int32)(unsafe.Add(a, _consts[43]))
	h = s + 1
	i = s
	G = a2
	H = ck
	I = at
	o = V + 2
	goto t
aC:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[44]))))
	if ci == 0 {
		goto aE
	}
	goto aD
aF:
	m.StepsLeft = b
	return 1
u:
	a4 = cl
	goto v
w:
	cm = m.G1
	a5 = 0
	if base.B2i32(cm == a5)|base.B2i32(n == a5) != 0 {
		goto aG
	}
	W = H
aH:
	cp = m.G1
	if W != 0 {
		goto aI
	}
	a6 = 1
aJ:
	if a6 == 0 {
		a9 = W
		aS = ar
		goto F
	}
	av = W
	goto x
aG:
	m.StepsLeft = b - 1
	cn = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		w = h
		x = d
		y = i
		z = G
		A = H
		B = I
		C = o
		E = ar
		D = 0
		goto a
	}
	W = cn
	goto aH
aI:
	a6 = cp
	goto aJ
y:
	R = ar
	goto z
A:
	m.StepsLeft = b - 1
	cs = Fn2292(m, R)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	ct = m.G1
	if ct == a7 {
		w = h
		x = d
		y = i
		z = G
		A = av
		B = I
		C = o
		E = R
		D = a7
		goto a
	}
	X = cs
	goto B
C:
	a8 = cu
	goto D
G:
	aw = 0
	cw = base.B2i32(h <= aw)
	if h <= aw {
		ax = cw
		e = aw
		l = aS
		goto g
	}
	m.StepsLeft = b
	return 7
H:
	if h != 0 {
		goto aK
	}
aL:
	ba = base.B2i32(i == 0)
	if i == 0 {
		ax = ba
		e = J
		l = aT
		goto g
	}
	base.MemoryCopy(m, J, o, i)
	bb = ba
	goto I
aK:
	base.MemoryFill(m, J, int32(0), h)
	goto aL
J:
	bc = i + I
	bd = i + G
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	ay = bc + be
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cz = base.B2i32(az == 32)
	if az == 32 {
		bc = ay
		bd = bf
		goto aM
	}
	Y = ay
	Z = base.B2i32(az != 40)
	aa = bf
	aA = cz
	goto K
L:
	if Z != 0 {
		bE = Y
		bF = Z
		bG = aa
		bH = aA
		bI = o
		bW = l
		goto ab
	}
	bg = Y
	bh = aa
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	aB = bh + bi
	t = bg + bi
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 32 {
		bg = t
		bh = aB
		goto aN
	}
	cB = base.B2i32(aC == 41)
	if aC == 41 {
		bP = d
		bQ = cB
		bR = o
		goto as
	}
	c = t
	bj = aB
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cC == 32 {
		c = c + 1
		goto h
	}
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aE - 39 {
	case 0:
		goto aO
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		aG = c
		goto i
	case 4, 6:
		goto aP
	case 39:
		goto j
	case 49:
		goto k
	default:
	}
	switch aE - 110 {
	case 0:
		goto j
	default:
		aG = c
	case 10:
		goto k
	}
i:
	aH = aG
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = aH + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if 245 < uint32((bt-58)&255) {
		aH = ae
		goto aQ
	}
	bu = ae - 1
	if bt&255 != 46 {
		af = bu
		goto l
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32((cL-58)&255) < 246 {
		af = bu
		goto l
	}
	bv = ae
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bv + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if 245 < uint32((cM-58)&255) {
		bv = aI
		goto aR
	}
	af = aI
l:
	if c != af {
		goto aS
	}
	bw = 0
aT:
	L = bw
b:
	p = L
e:
	if p == 0 {
		al = t
		v = p
		P = bj
		Q = c
		k = aD
		T = l
		goto c
	}
	aJ = p
	aK = p + (0 - aB)
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	aL = aK + bx
	aM = aJ + bx
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ag == 32 {
		aJ = aM
		aK = aL
		goto aU
	}
	switch ag - 41 {
	case 0:
	default:
		al = t
		v = aM
		P = ag
		Q = aL
		k = aD
		T = l
		goto c
	case 3:
		c = aM
		bj = ag
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, _consts[43]))
	N = t
	O = cN
	f = aK + 2
	q = aL
	ah = aD
	goto M
m:
	p = 0
	goto e
aP:
	aG = c + 1
	goto i
aO:
	K = c + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if br != 39 {
		goto aW
	}
	bs = K + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if cJ != 39 {
		L = bs
		goto b
	}
	aF = bs
aX:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if cK != 0 {
		K = aF + 1
		goto aV
	}
	L = 0
	goto b
k:
	bn = 0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI != 39 {
		L = bn
		goto b
	}
	ad = bn
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = c + ad
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+2))))
	if uint32((bp-48)&255) < 10 {
		goto n
	}
	switch bp&255 - 39 {
	case 0:
		goto aZ
	default:
		goto m
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto n
	}
j:
	bk = c + 4
	if aE&223 != 78 {
		goto a0
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cD&223 != 85 {
		goto a1
	}
	bl = 108
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cE&223 != 76 {
		goto a2
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cF&223 == 76 {
		L = bk
		goto b
	}
	ab = c + 3
	ac = bl
f:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[29]))))
	if ac == cH {
		goto a3
	}
	bm = 0
a4:
	p = bm
	goto e
a0:
	ab = c
	ac = 110
	goto f
a1:
	ab = c + 1
	ac = 117
	goto f
a2:
	ab = c + 2
	ac = bl
	goto f
a3:
	bm = bk
	goto a4
aZ:
	if (ad+2)&1 != 0 {
		goto a5
	}
	bq = bo + 3
a6:
	p = bq
	goto e
n:
	ad = ad + 1
	goto aY
a5:
	bq = 0
	goto a6
aW:
	if br != 0 {
		aF = K
		goto aX
	}
	goto m
aS:
	bw = af
	goto aT
N:
	by = cO
	goto O
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 2) != 0 {
		goto a7
	}
	ai = O
a8:
	cS = m.G1
	if ai != 0 {
		goto a9
	}
	bz = 1
ba:
	if bz == 0 {
		bB = ai
		aU = l
		goto Y
	}
	aN = ai
	goto Q
a7:
	m.StepsLeft = b - 1
	cQ = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		w = N
		x = d
		y = O
		z = f
		A = e
		B = q
		C = ah
		E = l
		D = 2
		goto a
	}
	ai = cQ
	goto a8
a9:
	bz = cS
	goto ba
R:
	S = l
	goto S
T:
	m.StepsLeft = b - 1
	cV = Fn2292(m, S)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		w = N
		x = d
		y = aN
		z = f
		A = e
		B = q
		C = ah
		E = S
		D = 3
		goto a
	}
	aj = cV
	goto U
V:
	bA = cX
	goto W
Z:
	ak = 0
	bC = 7
	cZ = base.B2i32(ak < f)
	if ak < f {
		al = cZ
		v = ak
		P = f
		Q = q
		k = bC
		T = aU
		goto c
	}
	ao = d
	ap = ak
	aq = bC
	goto d
aa:
	bD = 0
	aO = base.B2i32(f == bD)
	if aO == bD {
		goto bb
	}
bc:
	if q == 0 {
		ao = d
		ap = u
		aq = aO
		goto d
	}
	base.MemoryCopy(m, u, N, q)
	ao = d
	ap = u
	aq = aO
	goto d
bb:
	base.MemoryFill(m, u, int32(0), f)
	goto bc
ac:
	bJ = bI
	goto ad
ae:
	if e == 0 {
		bU = k
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[30]))
	am = base.B2i32(c3 == 0)
	goto af
ag:
	if am != 0 {
		bO = am
		aQ = d
		goto am
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[38]))
	an = c5
	goto ah
ai:
	m.StepsLeft = b - 1
	c7 = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		w = an
		x = d
		y = v
		z = P
		A = e
		B = Q
		C = k
		E = T
		D = 4
		goto a
	}
	aP = c7
	goto aj
ak:
	da = 28492408
	bK = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bK - aP
	db = 28492444
	dc = *(*int32)(unsafe.Add(a, _consts[40]))
	bL = dc - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = bL
	bM = bL
	bN = bK
	goto al
an:
	de = *(*int32)(unsafe.Add(a, _consts[45]))
	aR = de
	goto ao
ap:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		w = aR
		x = aQ
		y = v
		z = P
		A = e
		B = Q
		C = k
		E = T
		D = 5
		goto a
	}
	goto aq
ar:
	m.StepsLeft = b
	return k
at:
	bS = bQ
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	*(*int32)(unsafe.Add(a, uint32(U))) = ap
	bT = 0
	goto aw
ay:
	m.StepsLeft = b
	return bU
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dQ, dR, dS, dT, dU, j, dV, dW, dX, dY, dZ, d0, d1, d2, G int32
	var c, bK, H, bL, bM, ae, af, d3, d4, d5, d6, d7, d8, d9, Q, ea int32
	var eb, bN, ec, ed, bO, aM, I, f, ee, bP, ef, R, eg, bQ, eh, bR int32
	var ei, ej, aN, ek, bS, aO, el, em, bT, en, aP, eo, bU, aQ, K, ag int32
	var ep, eq, er, k, l, aR, bV, bW, bX, aS, bY, S, bZ, ah, b0, aT int32
	var b1, b2, aU, ai, b3, b4, b5, b6, b7, b8, es, b9, n, aj, et, o int32
	var p, aV, ca, cb, cc, aW, cd, T, ce, ak, cf, aX, cg, ch, aY, al int32
	var ci, cj, ck, cl, cm, cn, eu, co, q, cp, cq, r, am, J, U, d int32
	var cr, ev, ew, ex, V, W, aZ, an, ey, a0, a1, ez, eA, cs, ct, L int32
	var a2, ao, cu, eB, cv, cw, eC, eD, eE, cx, ap, cy, cz, a3, a4, cA int32
	var eF, a5, cB, a6, D, eG, eH, eI, eJ, eK, eL, eM, eN, cC, a7, eO int32
	var eP, s, t, a8, cD, cE, cF, a9, cG, X, cH, aq, cI, ba, cJ, cK int32
	var bb, ar, cL, cM, cN, cO, cP, cQ, eQ, cR, u, e, cS, eR, eS, eT int32
	var Y, Z, bc, as, eU, bd, be, eV, eW, cT, cU, N, bf, at, cV, eX int32
	var cW, cX, eY, eZ, e0, cY, au, cZ, c0, bg, bh, c1, e1, bi, c2, bj int32
	var E, e2, e3, e4, e5, e6, e7, e8, e9, c3, bk, fa, fb, v, w, bl int32
	var c4, c5, c6, bm, c7, aa, c8, av, c9, bn, da, db, bo, aw, dc, dd int32
	var de, df, dg, dh, fc, di, x, bp, fd, fe, y, z, bq, dj, dk, dl int32
	var br, dm, ab, dn, ax, do, bs, dp, dq, bt, ay, dr, ds, dt, du, dv int32
	var dw, ff, dx, A, dy, dz, ac, dA, ad, bu, bv, dB, dC, dD, dE, fg int32
	var O, az, bw, aA, fh, fi, aB, fj, fk, fl, bx, fm, fn, fo, fp, fq int32
	var dF, dG, dH, dI, fr, fs, by, ft, fu, fv, bz, fw, fx, aC, aD, aE int32
	var aF, aG, aH, aI, fy, fz, fA, fB, fC, fD, B, fE, fF, fG int32
	var bA, fH, bB, aJ, P, bC, fI, dJ, fJ, dK, C, i, aK, g, bD, dL int64
	var fK, h, bE, dM, fL, bF, fM, dN, dO, bG, bH, bI, dP, bJ, aL int64
	_, _ = fn, fp
	F = 0
	bA = 0
	dQ = m.G1
	if dQ == 2 {
		goto n
	}
	G = l0
	c = l1
	bK = l2
	H = l3
	bL = F
	bB = bA
	bM = F
	ae = F
	af = F
o:
	d3 = m.G1
	if d3 == 2 {
		goto p
	}
	Q = F
q:
	ea = m.G1
	if ea == 0 {
		goto r
	}
	aM = bK
	I = bL
	f = bM
s:
	ee = m.G1
	if ee == 0 {
		goto t
	}
	R = aM
	P = bB
u:
	eg = m.G1
	if R != 0 {
		goto v
	}
	bQ = 1
w:
	if bQ != 0 {
		goto x
	}
	aO = R
y:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(Q == 1) != 0 {
		goto z
	}
	aP = ae
A:
	eo = m.G1
	if eo != 0 {
		goto B
	}
	if aP == 0 {
		bz = G
		goto h
	}
	bU = base.I32_wrap_i64(P)
C:
	aQ = aO
	bC = P
	K = aP
	ag = bU
D:
	ep = m.G1
	if ep == 0 {
		goto E
	}
	O = G
	az = c
	bw = aQ
	aA = I
	bJ = bC
F:
	fh = m.G1
	if fh == 0 {
		goto G
	}
	aB = az
H:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(Q == 2) != 0 {
		goto I
	}
	bx = aA
J:
	fm = m.G1
	if fm == 0 {
		goto K
	}
	dG = aB
L:
	dH = dG
	dI = bx
M:
	fr = m.G1
	if fr == 0 {
		goto N
	}
	by = dH
O:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(Q == 3) != 0 {
		goto P
	}
Q:
	fv = m.G1
	if fv == 0 {
		goto f
	}
	bz = O
h:
	fw = m.G1
	if fw == 0 {
		goto R
	}
f:
	fx = m.G1
	if fx == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
n:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 40
	dU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fH = *(*int64)(unsafe.Add(a, uint32(j)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = dV
	c = d2
	bK = dW
	H = dX
	bL = dY
	bB = fH
	bM = dZ
	ae = d0
	af = d1
	goto o
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aH
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 40
	m.StepsLeft = b
	return
p:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	Q = d9
	goto q
r:
	eb = m.G0
	bN = eb - 16
	m.G0 = bN
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bO = ec + ed
	aM = bO
	I = bO + 9
	f = bN
	goto s
t:
	if I == 0 {
		goto U
	}
	aJ = 64
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aJ) < uint64(base.I64_extend_i32_u(I)) {
		aJ = aJ << 1
		goto V
	}
	ef = *(*int32)(unsafe.Add(a, _consts[43]))
	R = ef
	P = aJ
	goto u
U:
	bP = 0
	aQ = aM
	bC = bB
	K = bP
	ag = bP
	goto D
v:
	bQ = eg
	goto w
x:
	eh = m.G1
	bR = 0
	if base.B2i32(eh == bR)|base.B2i32(Q == bR) != 0 {
		goto W
	}
	aN = R
X:
	ek = m.G1
	if aN != 0 {
		goto Y
	}
	bS = 1
Z:
	if bS == 0 {
		bz = G
		goto h
	}
	aO = aN
	goto y
W:
	m.StepsLeft = b - 1
	ei = Fn2286(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		aC = G
		aD = c
		aE = R
		aF = I
		aL = P
		aG = ae
		aH = af
		aI = 0
		goto g
	}
	aN = ei
	goto X
Y:
	bS = ek
	goto Z
z:
	m.StepsLeft = b - 1
	em = Fn2295(m, 0, P)
	a = m.M
	b = m.StepsLeft
	bT = 1
	en = m.G1
	if en == bT {
		aC = G
		aD = c
		aE = aO
		aF = I
		aL = P
		aG = ae
		aH = af
		aI = bT
		goto g
	}
	aP = em
	goto A
B:
	bU = af
	goto C
E:
	eq = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if eq != 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if er <= 0 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	aR = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= aR {
		goto ab
	}
	bV = 255
	bW = aR & bV
	bX = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	aS = bX & bV
	if 0 <= bX {
		goto ac
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	S = (bY&127 | bW<<14) & 2080895
	if 0 <= bY {
		goto ad
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	ah = (aS<<14 | bZ&127) & 2080895
	if 0 <= bZ {
		goto ae
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aT = b0 | S<<14
	b1 = base.I32_extend8_s(b0)
	if 0 <= b1 {
		goto af
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	aU = b2&255 | ah<<14
	ai = ah | S<<7
	if 0 <= b2 {
		goto ag
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	b4 = b3&255 | aT<<14
	if 0 <= b3 {
		goto ah
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	b7 = b6&255 | aU<<14
	b8 = b4 & 2080895
	if 0 <= b6 {
		goto ai
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	b9 = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7<<8&532709120|(es|b8<<(uint(b9)%32))) | base.I64_extend_i32_u(int32(uint32(b1)>>3)&b9|ai<<4)<<32
	n = 9
a:
	fI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aj = n
	dJ = fI
aj:
	et = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if 0 < et {
		goto ak
	}
	if aj < 0 {
		dB = aQ
		dC = I
		dP = bC
		dD = F
		goto al
	}
	cp = -1
	dK = bA
	cq = 1
am:
	r = aj
	am = cq
	C = dJ
	J = cp
	U = F
	i = dK
	aK = bA
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am&1 == 0 {
		goto j
	}
	if base.B2i32(0 <= J)&base.B2i32(i <= C) != 0 {
		goto j
	}
	d = K + U
	g = C - aK
	if uint64(g) <= 127 {
		goto an
	}
	if uint64(g) <= 16383 {
		goto ao
	}
	if uint64(g) <= 72057594037927935 {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	a6 = base.I32_wrap_i64(g)
	D = 128
	eG = int32(uint32(a6)>>8) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(eG)
	eH = int32(uint32(a6)>>15) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(eH)
	eI = int32(uint32(a6)>>22) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(eI)
	eJ = base.I32_wrap_i64(int64(uint64(g)>>29)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(eJ)
	eK = base.I32_wrap_i64(int64(uint64(g)>>36)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eK)
	eL = base.I32_wrap_i64(int64(uint64(g)>>43)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(eL)
	eM = base.I32_wrap_i64(int64(uint64(g)>>50)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(eM)
	eN = base.I32_wrap_i64(int64(uint64(g)>>57)) | D
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eN)
	cC = 9
aq:
	a7 = cC
k:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eO <= r {
		goto ar
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	s = eP + r
	t = f + 8
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= a8 {
		goto as
	}
	cD = 255
	cE = a8 & cD
	cF = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	a9 = cF & cD
	if 0 <= cF {
		goto at
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	X = (cG&127 | cE<<14) & 2080895
	if 0 <= cG {
		goto au
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	aq = (a9<<14 | cH&127) & 2080895
	if 0 <= cH {
		goto av
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	ba = cI | X<<14
	cJ = base.I32_extend8_s(cI)
	if 0 <= cJ {
		goto aw
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	bb = cK&255 | aq<<14
	ar = aq | X<<7
	if 0 <= cK {
		goto ax
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	cM = cL&255 | ba<<14
	if 0 <= cL {
		goto ay
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	cP = cO&255 | bb<<14
	cQ = cM & 2080895
	if 0 <= cO {
		goto az
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	cR = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cP<<8&532709120|(eQ|cQ<<(uint(cR)%32))) | base.I64_extend_i32_u(int32(uint32(cJ)>>3)&cR|ar<<4)<<32
	u = 9
b:
	fK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dz = u + r
	dO = C + fK
aA:
	ac = dz
	dA = a7
	bG = dO
	ad = J
	bH = i
	bI = C
aB:
	bu = dA + U
	bv = base.B2i32(0 <= ac)
	if 0 <= ac {
		r = ac
		am = bv
		C = bG
		J = ad
		U = bu
		i = bH
		aK = bI
		goto i
	}
	if 0 <= ad {
		r = ac
		am = bv
		C = bG
		J = ad
		U = bu
		i = bH
		aK = bI
		goto i
	}
	dB = bv
	dC = ad
	dP = i
	dD = bu
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if dE == 0 {
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, _consts[30]))
	O = dE
	az = base.B2i32(fg == 0)
	bw = dB
	aA = dC
	bJ = dP
	goto F
aa:
	aj = -1
	dJ = 0
	goto aj
ab:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aR) & 255
	n = 1
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bW<<7&16256 | aS)
	n = 2
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(S | aS<<7&16256)
	n = 3
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ah | S<<7)
	n = 4
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aT|ah<<7) | base.I64_extend_i32_u(int32(uint32(S)>>18))<<32
	n = 5
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aU|aT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	n = 6
	goto a
ah:
	b5 = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b4&-266354561|aU<<(uint(b5)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>11))<<32
	n = b5
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7&-266354561|b8<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>4))<<32
	n = 8
	goto a
ak:
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	p = f + 8
	aV = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= aV {
		goto aC
	}
	ca = 255
	cb = aV & ca
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	aW = cc & ca
	if 0 <= cc {
		goto aD
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	T = (cd&127 | cb<<14) & 2080895
	if 0 <= cd {
		goto aE
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	ak = (aW<<14 | ce&127) & 2080895
	if 0 <= ce {
		goto aF
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aX = cf | T<<14
	cg = base.I32_extend8_s(cf)
	if 0 <= cg {
		goto aG
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	aY = ch&255 | ak<<14
	al = ak | T<<7
	if 0 <= ch {
		goto aH
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	cj = ci&255 | aX<<14
	if 0 <= ci {
		goto aI
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cm = cl&255 | aY<<14
	cn = cj & 2080895
	if 0 <= cl {
		goto aJ
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	co = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm<<8&532709120|(eu|cn<<(uint(co)%32))) | base.I64_extend_i32_u(int32(uint32(cg)>>3)&co|al<<4)<<32
	q = 9
c:
	fJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cp = q
	dK = fJ
	cq = base.B2i32(0 <= aj)
	goto am
aC:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aV) & 255
	q = 1
	goto c
aD:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cb<<7&16256 | aW)
	q = 2
	goto c
aE:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(T | aW<<7&16256)
	q = 3
	goto c
aF:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ak | T<<7)
	q = 4
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aX|ak<<7) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	q = 5
	goto c
aH:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aY|aX<<7&266354560) | base.I64_extend_i32_u(int32(uint32(al)>>18))<<32
	q = 6
	goto c
aI:
	ck = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cj&-266354561|aY<<(uint(ck)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(al)>>11))<<32
	q = ck
	goto c
aJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm&-266354561|cn<<7) | base.I64_extend_i32_u(int32(uint32(al)>>4))<<32
	q = 8
	goto c
j:
	e = K + U
	h = i - aK
	if uint64(h) <= 127 {
		goto aK
	}
	if uint64(h) <= 16383 {
		goto aL
	}
	if uint64(h) <= 72057594037927935 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(h)
	bj = base.I32_wrap_i64(h)
	E = 128
	e2 = int32(uint32(bj)>>8) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(e2)
	e3 = int32(uint32(bj)>>15) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(e3)
	e4 = int32(uint32(bj)>>22) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(e4)
	e5 = base.I32_wrap_i64(int64(uint64(h)>>29)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(e5)
	e6 = base.I32_wrap_i64(int64(uint64(h)>>36)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(e6)
	e7 = base.I32_wrap_i64(int64(uint64(h)>>43)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(e7)
	e8 = base.I32_wrap_i64(int64(uint64(h)>>50)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(e8)
	e9 = base.I32_wrap_i64(int64(uint64(h)>>57)) | E
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(e9)
	c3 = 9
aN:
	bk = c3
l:
	if am&base.B2i32(i == C) == 0 {
		goto aO
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fa <= r {
		bp = -1
		bF = i
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	v = fb + r
	w = f + 8
	bl = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= bl {
		goto aP
	}
	c4 = 255
	c5 = bl & c4
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	bm = c6 & c4
	if 0 <= c6 {
		goto aQ
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	aa = (c7&127 | c5<<14) & 2080895
	if 0 <= c7 {
		goto aR
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	av = (bm<<14 | c8&127) & 2080895
	if 0 <= c8 {
		goto aS
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	bn = c9 | aa<<14
	da = base.I32_extend8_s(c9)
	if 0 <= da {
		goto aT
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(v)+5)))
	bo = db&255 | av<<14
	aw = av | aa<<7
	if 0 <= db {
		goto aU
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(v)+6)))
	dd = dc&255 | bn<<14
	if 0 <= dc {
		goto aV
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(v)+7)))
	dg = df&255 | bo<<14
	dh = dd & 2080895
	if 0 <= df {
		goto aW
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	di = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg<<8&532709120|(fc|dh<<(uint(di)%32))) | base.I64_extend_i32_u(int32(uint32(da)>>3)&di|aw<<4)<<32
	x = 9
d:
	fL = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bp = x + r
	bF = fL + i
m:
	fd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fd <= J {
		goto aX
	}
	fe = *(*int32)(unsafe.Add(a, uint32(H)))
	y = J + fe
	z = f + 8
	bq = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= bq {
		goto aY
	}
	dj = 255
	dk = bq & dj
	dl = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	br = dl & dj
	if 0 <= dl {
		goto aZ
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	ab = (dm&127 | dk<<14) & 2080895
	if 0 <= dm {
		goto a0
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	ax = (br<<14 | dn&127) & 2080895
	if 0 <= dn {
		goto a1
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	bs = do | ab<<14
	dp = base.I32_extend8_s(do)
	if 0 <= dp {
		goto a2
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(y)+5)))
	bt = dq&255 | ax<<14
	ay = ax | ab<<7
	if 0 <= dq {
		goto a3
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(y)+6)))
	ds = dr&255 | bs<<14
	if 0 <= dr {
		goto a4
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(y)+7)))
	dv = du&255 | bt<<14
	dw = ds & 2080895
	if 0 <= du {
		goto a5
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	dx = 15
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dv<<8&532709120|(ff|dw<<(uint(dx)%32))) | base.I64_extend_i32_u(int32(uint32(dp)>>3)&dx|ay<<4)<<32
	A = 9
e:
	fM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dy = A + J
	dN = i + fM
a6:
	ac = bp
	dA = bk
	bG = bF
	ad = dy
	bH = dN
	bI = i
	goto aB
an:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	a7 = 1
	goto k
ao:
	cr = base.I32_wrap_i64(g)
	ev = cr & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ev)
	ew = int32(uint32(cr)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ew)
	a7 = 2
	goto k
ap:
	ex = m.G0
	V = ex - 16
	bD = g
	W = 1
	aZ = V + 3
	an = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = base.I32_wrap_i64(bD) | 128
	*(*uint8)(unsafe.Add(a, uint32(an+(V+6)))) = uint8(ey)
	a0 = 1
	a1 = an + a0
	dL = int64(uint64(bD) >> 7)
	if dL != 0 {
		bD = dL
		W = W + a0
		aZ = aZ + a0
		an = a1
		goto a7
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	eA = ez & 127
	*(*uint8)(unsafe.Add(a, uint32(V)+6)) = uint8(eA)
	cs = W & 3
	ct = 0
	if 4 <= uint32(W) {
		goto a8
	}
	cy = an
	cz = ct
a9:
	a3 = d + cz
	a4 = V + 6 + cy
	cA = cs
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(eF)
	a5 = 1
	cB = cA - a5
	if cB != 0 {
		a3 = a3 + a5
		a4 = a4 - a5
		cA = cB
		goto ba
	}
bb:
	cC = a1
	goto aq
a8:
	L = aZ
	a2 = ct
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = d + a2
	cu = 3
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(L+cu))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(eB)
	cv = 1
	cw = 2
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(L+cw))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cv))) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(L+cv))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cw))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cu))) = uint8(eE)
	cx = 4
	ap = a2 + cx
	if W&-4 != ap {
		L = L - cx
		a2 = ap
		goto bc
	}
	if cs == 0 {
		goto bb
	}
	cy = ap ^ -1 + a1
	cz = ap
	goto a9
ar:
	dz = -1
	dO = C
	goto aA
as:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(a8) & 255
	u = 1
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cE<<7&16256 | a9)
	u = 2
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(X | a9<<7&16256)
	u = 3
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aq | X<<7)
	u = 4
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ba|aq<<7) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	u = 5
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bb|ba<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
	u = 6
	goto b
ay:
	cN = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cM&-266354561|bb<<(uint(cN)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>11))<<32
	u = cN
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cP&-266354561|cQ<<7) | base.I64_extend_i32_u(int32(uint32(ar)>>4))<<32
	u = 8
	goto b
aK:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	bk = 1
	goto l
aL:
	cS = base.I32_wrap_i64(h)
	eR = cS & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(eR)
	eS = int32(uint32(cS)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eS)
	bk = 2
	goto l
aM:
	eT = m.G0
	Y = eT - 16
	bE = h
	Z = 1
	bc = Y + 3
	as = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = base.I32_wrap_i64(bE) | 128
	*(*uint8)(unsafe.Add(a, uint32(as+(Y+6)))) = uint8(eU)
	bd = 1
	be = as + bd
	dM = int64(uint64(bE) >> 7)
	if dM != 0 {
		bE = dM
		Z = Z + bd
		bc = bc + bd
		as = be
		goto bd
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	eW = eV & 127
	*(*uint8)(unsafe.Add(a, uint32(Y)+6)) = uint8(eW)
	cT = Z & 3
	cU = 0
	if 4 <= uint32(Z) {
		goto be
	}
	cZ = as
	c0 = cU
bf:
	bg = e + c0
	bh = Y + 6 + cZ
	c1 = cT
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(e1)
	bi = 1
	c2 = c1 - bi
	if c2 != 0 {
		bg = bg + bi
		bh = bh - bi
		c1 = c2
		goto bg
	}
bh:
	c3 = be
	goto aN
be:
	N = bc
	bf = cU
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = e + bf
	cV = 3
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(N+cV))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eX)
	cW = 1
	cX = 2
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(N+cX))))
	*(*uint8)(unsafe.Add(a, uint32(at+cW))) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(N+cW))))
	*(*uint8)(unsafe.Add(a, uint32(at+cX))) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(at+cV))) = uint8(e0)
	cY = 4
	au = bf + cY
	if Z&-4 != au {
		N = N - cY
		bf = au
		goto bi
	}
	if cT == 0 {
		goto bh
	}
	cZ = au ^ -1 + be
	c0 = au
	goto bf
aO:
	bp = r
	bF = C
	goto m
aP:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bl) & 255
	x = 1
	goto d
aQ:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(c5<<7&16256 | bm)
	x = 2
	goto d
aR:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aa | bm<<7&16256)
	x = 3
	goto d
aS:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(av | aa<<7)
	x = 4
	goto d
aT:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bn|av<<7) | base.I64_extend_i32_u(int32(uint32(aa)>>18))<<32
	x = 5
	goto d
aU:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bo|bn<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aw)>>18))<<32
	x = 6
	goto d
aV:
	de = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dd&-266354561|bo<<(uint(de)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aw)>>11))<<32
	x = de
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg&-266354561|dh<<7) | base.I64_extend_i32_u(int32(uint32(aw)>>4))<<32
	x = 8
	goto d
aX:
	dy = -1
	dN = i
	goto a6
aY:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bq) & 255
	A = 1
	goto e
aZ:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dk<<7&16256 | br)
	A = 2
	goto e
a0:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ab | br<<7&16256)
	A = 3
	goto e
a1:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ax | ab<<7)
	A = 4
	goto e
a2:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bs|ax<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	A = 5
	goto e
a3:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bt|bs<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	A = 6
	goto e
a4:
	dt = 7
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ds&-266354561|bt<<(uint(dt)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>11))<<32
	A = dt
	goto e
a5:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dv&-266354561|dw<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>4))<<32
	A = 8
	goto e
G:
	if az != 0 {
		dH = az
		dI = aA
		goto M
	}
	fi = *(*int32)(unsafe.Add(a, _consts[38]))
	aB = fi
	goto H
I:
	m.StepsLeft = b - 1
	fk = m.T0[aB].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		aC = O
		aD = aB
		aE = bw
		aF = aA
		aL = bJ
		aG = K
		aH = ag
		aI = 2
		goto g
	}
	bx = fk
	goto J
K:
	fn = 28492408
	fo = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = fo - bx
	fp = 28492444
	fq = *(*int32)(unsafe.Add(a, _consts[40]))
	dF = fq - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = dF
	dG = dF
	goto L
N:
	fs = *(*int32)(unsafe.Add(a, _consts[45]))
	by = fs
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		aC = O
		aD = by
		aE = bw
		aF = dI
		aL = bJ
		aG = K
		aH = ag
		aI = 3
		goto g
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(bz)+44)) = 7
	goto f
S:
	m.G0 = f + 16
	goto T
}
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bZ, b0, b1, b2, b3, g, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, aI, d, c, f, T, aJ, aK, aL, aM, aN, ce, cf, cg, ch, ci int32
	var cj, ck, aO, cl, cm, aP, U, j, cn, aQ, co, aR, V, aS, aT, aU int32
	var k, W, aV, aW, aX, X, aY, w, aZ, D, a0, Y, a1, a2, Z, E int32
	var a3, a4, a5, a6, a7, a8, cp, a9, l, cq, F, x, aa, ab, ac, ba int32
	var cr, bb, ad, ae, bc, cs, ct, af, cu, bd, be, bf, ag, ah, ai, bg int32
	var bh, bi, bj, n, G, bk, y, s, bl, cv, bm, z, bn, bo, A, B int32
	var cw, aj, ak, H, al, am, h, I, t, cx, cy, an, bp, cz, cA, bq int32
	var cB, br, ao, J, e, bs, ap, bt, bu, bv, o, aq, bw, bx, by, ar int32
	var bz, C, bA, K, bB, as, bC, bD, at, L, bE, bF, bG, bH, bI, bJ int32
	var cC, bK, p, cD, au, av, u, q, cE, aw, ax, cF, ay, bL, cG, bM int32
	var bN, bO, bP, N, bQ, cH, cI, bR, cJ, bS, bT, bU, bV, bW, az, O int32
	var aA, aB, aC, cK, bX, cL, cM, aD, aE, aF, aG, aH, cN, bY, P, Q int32
	var v, R, S, cO, cP, cQ, cR, cS, cT, cU, cV, cW, i, cX, cY, cZ int32
	r = 0
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	aI = l0
	d = l1
	c = l2
	f = l3
	T = r
	aJ = r
	aK = r
	aL = r
	aM = r
	aN = r
m:
	ce = m.G1
	if ce == 2 {
		goto n
	}
	aO = r
o:
	cl = m.G1
	if cl == 0 {
		goto p
	}
	U = aJ
	j = aN
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	bg = T
	bh = U
	bi = aK
	bj = aL
s:
	n = aI
	G = bg
	bk = bh
	y = bi
	s = bj
	bl = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto u
	}
	am = G
	h = bk
	I = y
	t = bl
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	az = n
	O = am
	aA = I
	aB = s
	aC = t
x:
	cK = m.G1
	bX = 0
	if base.B2i32(cK == bX)|base.B2i32(aO == bX) != 0 {
		goto y
	}
z:
	cM = m.G1
	if cM == 0 {
		goto c
	}
	aD = az
	aE = O
	aF = aA
	aG = aB
	aH = aC
f:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	bY = aG
B:
	P = aD
	Q = aE
	v = aF
	R = bY
	S = aH
d:
	cO = m.G1
	if cO == 0 {
		goto C
	}
c:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 40
	b3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = b4
	d = cd
	c = b5
	f = b6
	T = b7
	aJ = b8
	aK = b9
	aL = ca
	aM = cb
	aN = cc
	goto m
F:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = j
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 40
	m.StepsLeft = b
	return
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aO = ck
	goto o
p:
	cm = m.G0
	aP = cm - 16
	m.G0 = aP
	U = base.B2i32(f <= 0)
	j = aP
	goto q
r:
	if U != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	co = base.B2i32(aQ != 2)
	if aQ != 2 {
		ag = T
		ah = co
		ai = 0
		goto g
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	V = aR & 255
	if 0 <= aR {
		goto G
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aT = aS & 255
	if 0 <= aS {
		goto H
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aU {
		goto I
	}
	k = j + 8
	W = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= W {
		goto J
	}
	aV = 255
	aW = W & aV
	aX = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	X = aX & aV
	if 0 <= aX {
		goto K
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	w = (aY&127 | aW<<14) & 2080895
	if 0 <= aY {
		goto L
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	D = (X<<14 | aZ&127) & 2080895
	if 0 <= aZ {
		goto M
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Y = a0 | w<<14
	a1 = base.I32_extend8_s(a0)
	if 0 <= a1 {
		goto N
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	Z = a2&255 | D<<14
	E = D | w<<7
	if 0 <= a2 {
		goto O
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	a4 = a3&255 | Y<<14
	if 0 <= a3 {
		goto P
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	a7 = a6&255 | Z<<14
	a8 = a4 & 2080895
	if 0 <= a6 {
		goto Q
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a9 = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a7<<8&532709120|(cp|a8<<(uint(a9)%32))) | base.I64_extend_i32_u(int32(uint32(a1)>>3)&a9|E<<4)<<32
	l = 9
a:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = cq & 2147483647
	x = l
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab <= 0 {
		be = aa
		bf = ab
		goto h
	}
	ac = aa + 4
	ba = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cr != F {
		goto S
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	ct = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*uint8)(unsafe.Add(a, uint32(cs+ct))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bd = cu + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bd
	ag = af
	ah = bd
	ai = x
g:
	bg = ag
	bh = ah
	bi = ai
	bj = 0
	goto s
G:
	F = V
	x = 1
	goto e
H:
	F = aT | V<<7&16256
	x = 2
	goto e
I:
	F = V<<14&2080768 | aT<<7&16256 | aU
	x = 3
	goto e
J:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(W) & 255
	l = 1
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aW<<7&16256 | X)
	l = 2
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(w | X<<7&16256)
	l = 3
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(D | w<<7)
	l = 4
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Y|D<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	l = 5
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Z|Y<<7&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 6
	goto a
P:
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a4&-266354561|Z<<(uint(a5)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
	l = a5
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a7&-266354561|a8<<7) | base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
	l = 8
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ag = be
	ah = bf
	ai = x
	goto g
S:
	bb = ac + 4
	ad = ba - 1
	if ad != 0 {
		ac = bb
		ba = ad
		goto R
	}
	be = bb
	bf = ad
	goto h
u:
	if f <= y {
		goto T
	}
	bm = G
	z = y
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
	bo = base.B2i32(bn == 1)
	if bn == 1 {
		ak = bm
		H = z
		al = bo
		goto i
	}
	A = z
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + 1
	cw = int32(*(*int8)(unsafe.Add(a, uint32(c+A))))
	if 0 <= cw {
		aj = A
		goto W
	}
	if A < z+8 {
		A = B
		goto V
	}
	aj = B
W:
	if B < f {
		bm = aj
		z = B
		goto U
	}
	ak = aj
	H = B
	al = bo
i:
	am = ak
	h = H
	I = base.B2i32(f < H)
	t = al
	goto v
T:
	ak = G
	H = y
	al = 0
	goto i
w:
	if I != 0 {
		bS = I
		bT = s
		bU = t
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cy != 0 {
		goto X
	}
	ao = am
Y:
	if t == 0 {
		goto Z
	}
	J = h + 1
	if f <= J {
		goto aa
	}
	e = c + J
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ap = bs & 255
	if 0 <= bs {
		goto ab
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bu = bt & 255
	if 0 <= bt {
		goto ac
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= bv {
		goto ad
	}
	o = j + 8
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aq {
		goto ae
	}
	bw = 255
	bx = aq & bw
	by = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ar = by & bw
	if 0 <= by {
		goto af
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	C = (bz&127 | bx<<14) & 2080895
	if 0 <= bz {
		goto ag
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	K = (ar<<14 | bA&127) & 2080895
	if 0 <= bA {
		goto ah
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = bB | C<<14
	bC = base.I32_extend8_s(bB)
	if 0 <= bC {
		goto ai
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	at = bD&255 | K<<14
	L = K | C<<7
	if 0 <= bD {
		goto aj
	}
	bE = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bF = bE&255 | as<<14
	if 0 <= bE {
		goto ak
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bI = bH&255 | at<<14
	bJ = bF & 2080895
	if 0 <= bH {
		goto al
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bK = 15
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bI<<8&532709120|(cC|bJ<<(uint(bK)%32))) | base.I64_extend_i32_u(int32(uint32(bC)>>3)&bK|L<<4)<<32
	p = 9
b:
	cD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = p
	av = cD & 2147483647
k:
	u = av
	q = au + J
am:
	cE = base.B2i32(f < q)
	if f < q {
		bS = q
		bT = cE
		bU = u
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	cF = base.B2i32(ax <= 0)
	if ax <= 0 {
		aD = n
		aE = aw
		aF = q
		aG = cF
		aH = u
		goto f
	}
	ay = aw + 4
	bL = ax
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cG != u {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	N = q - h
	if N != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = cJ + N
	P = n
	Q = N
	v = q
	R = q
	S = u
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 267
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	az = bW
	O = bV
	aA = bS
	aB = bT
	aC = bU
	goto x
X:
	an = h - s
	if an != 0 {
		goto ar
	}
as:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = cB + an
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = br
	ao = br
	goto Y
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = *(*int32)(unsafe.Add(a, uint32(bp)))
	cA = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	base.MemoryCopy(m, cz+cA, c+s, an)
	goto as
Z:
	P = n
	Q = ao
	v = h
	R = s
	S = t
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	P = n
	Q = ao
	v = J
	R = h
	S = t
	goto d
ab:
	u = ap
	q = h + 2
	goto am
ac:
	au = 2
	av = bu | ap<<7&16256
	goto k
ad:
	au = 3
	av = bu<<7&16256 | ap<<14&2080768 | bv
	goto k
ae:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aq) & 255
	p = 1
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bx<<7&16256 | ar)
	p = 2
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(C | ar<<7&16256)
	p = 3
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(K | C<<7)
	p = 4
	goto b
ai:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(as|K<<7) | base.I64_extend_i32_u(int32(uint32(C)>>18))<<32
	p = 5
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(at|as<<7&266354560) | base.I64_extend_i32_u(int32(uint32(L)>>18))<<32
	p = 6
	goto b
ak:
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bF&-266354561|at<<(uint(bG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(L)>>11))<<32
	p = bG
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bI&-266354561|bJ<<7) | base.I64_extend_i32_u(int32(uint32(L)>>4))<<32
	p = 8
	goto b
ao:
	bM = ay + 4
	bN = bL - 1
	bO = 0
	bP = base.B2i32(bN == bO)
	if bP == bO {
		ay = bM
		bL = bN
		goto an
	}
	aD = n
	aE = bM
	aF = q
	aG = bP
	aH = u
	goto f
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	cI = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	base.MemoryCopy(m, cH+cI, c+h, N)
	goto aq
y:
	m.StepsLeft = b - 1
	Fn3755(m, O, 25372954, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto F
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bY = h
	goto B
C:
	cP = base.B2i32(v < f)
	if v < f {
		n = P
		G = Q
		bk = cP
		y = v
		s = R
		bl = S
		goto t
	}
	goto c
D:
	m.G0 = j + 16
	goto E
}
func Fn3898(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	bp = 27723192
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
	c5 = Fn3719(m, L, 9, ad)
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
	da = Fn2482(m, c, aG, bg)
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
	dd = Fn2340(m, c)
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
	Fn2360(m, ah, 25)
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
	dJ = Fn2353(m, d, am, bx)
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
	dY = Fn2301(m, d, aU)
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
	Fn2360(m, f, 7)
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
	eS = Fn2471(m, c, 0)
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
	Fn2349(m, F, c)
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
	e4 = Fn2350(m, c)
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
	Fn2360(m, g, 7)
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
func Fn3954(m *base.Module, l0 int32) {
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
	Fn3790(m, y)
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
	Fn3791(m, r)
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
	bG = Fn2530(m, z)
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
	bP = *(*int32)(unsafe.Add(a, _consts[30]))
	H = base.B2i32(bP == 0)
	goto J
K:
	if H != 0 {
		aP = H
		aj = x
		goto Q
	}
	bR = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bW = 28492408
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = aL - ai
	bX = 28492444
	bY = *(*int32)(unsafe.Add(a, _consts[40]))
	aM = bY - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = aM
	aN = aM
	aO = aL
	goto P
R:
	b0 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = base.B2i32(b7 == 0)
	goto ac
ad:
	if Q != 0 {
		a1 = Q
		am = L
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	ce = 28492408
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = aX - al
	cf = 28492444
	cg = *(*int32)(unsafe.Add(a, _consts[40]))
	aY = cg - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = aY
	aZ = aY
	a0 = aX
	goto ai
ak:
	ci = *(*int32)(unsafe.Add(a, _consts[45]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	W = base.B2i32(cn == 0)
	goto ar
as:
	if W != 0 {
		a5 = W
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cu = 28492408
	cv = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = cv - aq
	cw = 28492444
	cx = *(*int32)(unsafe.Add(a, _consts[40]))
	a3 = cx - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = a3
	a4 = a3
	goto ax
az:
	cz = *(*int32)(unsafe.Add(a, _consts[45]))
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
func Fn4041(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bt, bu, bv, bw, bx, k, by, bz, bA, bB, bC, bD, b, d, z int32
	var aw, ax, g, bE, bF, bG, bH, bI, bJ, bK, f, bL, bM, ay, e, I int32
	var bN, l, bO, J, K, L, bP, az, bQ, aA, bR, bS, bT, aB, n, bU int32
	var o, bV, aC, bW, bX, bY, aD, aE, ad, aF, aG, aH, ae, af, aI, p int32
	var aJ, aK, aL, aM, ag, aN, aO, aP, N, O, P, bZ, b0, aQ, b1, b2 int32
	var j, q, aR, b3, h, b4, b5, b6, ah, aS, ai, aT, aU, aV, aj, ak int32
	var aW, r, aX, aY, aZ, a0, al, a1, a2, a3, a4, a5, a6, s, t, i int32
	var b7, a7, b8, am, Q, an, b9, a8, A, B, C, ca, cb, cc, ao, a9 int32
	var ba, cd, bb, bc, R, u, ap, ce, aq, bd, S, ar, cf, be, bf, bg int32
	var v, D, E, w, F, G, H, cg, bh, bi, as, bj, bk, bl, bm, ch int32
	var bn, ci, cj, ck, cl, cm, bo, cn, co, at, bp, cp, cq, cr, cs, ct int32
	var cu, cv, bq, cw, cx, T, cy, au, av, cz, br, cA, cB, cC, cD, cE int32
	var cF, cG, cH, bs, cI, cJ, cK, cL, cM, U, V, W, X, Y, Z, aa int32
	var cN, cO, cP, cQ, cR, cS, x, cT, cU, cV int32
	var ab, ac int64
	_ = b0
	y = 0
	bt = m.G1
	if bt == 2 {
		goto e
	}
	b = l0
	d = l1
	z = y
	aw = y
	ax = y
	g = y
f:
	bE = m.G1
	if bE == 2 {
		goto g
	}
	f = y
h:
	bL = m.G1
	if bL == 0 {
		goto i
	}
	e = aw
	I = ax
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	l = I
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	K = z
	L = l
n:
	bP = m.G1
	if L != 0 {
		goto o
	}
	az = 1
p:
	if az != 0 {
		goto q
	}
	n = K
r:
	bU = m.G1
	if bU != 0 {
		goto s
	}
	o = n & 4096
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	N = n
	O = o
	P = g
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	b2 = m.G1
	if b2 == 0 {
		s = N
		t = O
		i = P
		goto a
	}
	j = N
	q = O
	aR = P
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	a4 = j
	a5 = q
	a6 = aR
A:
	s = a4
	t = a5
	i = a6
a:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	A = s
	B = t
	C = i
d:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ao = A
	a9 = B
	ba = C
F:
	cd = m.G1
	if cd != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	bb = b + 12
	bc = int32(uint32(ao)>>15) & 127
H:
	R = a9
	u = bb
	ap = bc
I:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	bf = d
	bg = ap
K:
	v = b
	D = bf
	E = bg
	w = e
	F = R
	G = u
	H = f
b:
	cg = m.G1
	if cg == 0 {
		goto L
	}
	bh = v
	bi = D
	as = E
	bj = w
	bk = F
	bl = G
	bm = H
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(bm == 3) != 0 {
		goto N
	}
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b = by
	d = bz
	z = bA
	aw = bD
	ax = bB
	g = bC
	goto f
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aa
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = X
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = c
	return 0
g:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto h
i:
	bM = m.G0
	ay = bM - 16
	m.G0 = ay
	e = ay
	I = base.B2i32(d <= 0)
	goto j
k:
	if I != 0 {
		v = b
		D = d
		E = z
		w = e
		F = I
		G = g
		H = f
		goto b
	}
	l = base.B2i32(b == 0)
	goto l
m:
	if l != 0 {
		A = z
		B = l
		C = g
		goto d
	}
	if b&3 != 0 {
		A = z
		B = l
		C = g
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&2048 != 0 {
		A = J
		B = l
		C = g
		goto d
	}
	K = J
	L = base.B2i32(J&16415 != 16389)
	goto n
o:
	az = bP
	goto p
q:
	bQ = m.G1
	aA = 0
	if base.B2i32(bQ == aA)|base.B2i32(f == aA) != 0 {
		goto Q
	}
R:
	bS = m.G1
	if bS != 0 {
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = bT
T:
	n = aB
	goto r
Q:
	m.StepsLeft = c - 1
	Fn9588(m, b)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		U = b
		V = d
		W = K
		X = e
		Y = L
		Z = g
		aa = 0
		goto c
	}
	goto R
S:
	aB = K
	goto T
s:
	o = L
	goto t
u:
	if o != 0 {
		j = n
		q = o
		aR = g
		goto y
	}
	if n&8192 != 0 {
		ao = n
		a9 = o
		ba = g
		goto F
	}
	aC = b + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bW < 16 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aE = d & 7
	if aE == 0 {
		goto V
	}
	ad = aD
	aF = aE
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aG = ad + 4
	aH = aF - 1
	if aH != 0 {
		ad = aG
		aF = aH
		goto W
	}
	ae = aG
	af = d & -8
X:
	aI = base.B2i32(uint32(d) < 8)
	if aI == 0 {
		goto Y
	}
	aN = ae
	aO = af
	aP = aI
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	N = aN
	O = aO
	P = aP
	goto v
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	bX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	R = o
	u = bX
	ap = bY
	goto I
V:
	ae = aD
	af = d
	goto X
Y:
	p = ae
	aJ = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = ab
	*(*int64)(unsafe.Add(a, uint32(p+24))) = ab
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ab
	aK = 8
	aL = p + aK
	*(*int64)(unsafe.Add(a, uint32(aL))) = ab
	aM = p + 32
	ag = aJ - aK
	if ag != 0 {
		p = aM
		aJ = ag
		goto aa
	}
	aN = aM
	aO = ag
	aP = aL
	goto Z
w:
	m.StepsLeft = c - 1
	b0 = Fn4042(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	b1 = m.G1
	if b1 == aQ {
		U = b
		V = d
		W = N
		X = e
		Y = O
		Z = P
		aa = aQ
		goto c
	}
	goto x
z:
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h == 0 {
		s = j
		t = q
		i = h
		goto a
	}
	if h&3 != 0 {
		s = j
		t = q
		i = h
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b4&8 != 0 {
		s = j
		t = q
		i = h
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if b5 != 1 {
		s = j
		t = q
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if j&8192 != 0 {
		goto ab
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ah = b6
ac:
	aS = d & 7
	if aS == 0 {
		goto ad
	}
	ai = ah
	aT = aS
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 2
	aU = ai + 4
	aV = aT - 1
	if aV != 0 {
		ai = aU
		aT = aV
		goto ae
	}
	aj = aU
	ak = d & -8
af:
	aW = base.B2i32(uint32(d) < 8)
	if aW == 0 {
		goto ag
	}
	a1 = aj
	a2 = ak
	a3 = aW
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	a4 = a1
	a5 = a2
	a6 = a3
	goto A
ab:
	ah = b + 12
	goto ac
ad:
	aj = ah
	ak = d
	goto af
ag:
	r = aj
	aX = ak
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 8589934594
	*(*int64)(unsafe.Add(a, uint32(r))) = ac
	*(*int64)(unsafe.Add(a, uint32(r+24))) = ac
	*(*int64)(unsafe.Add(a, uint32(r+16))) = ac
	aY = 8
	aZ = r + aY
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ac
	a0 = r + 32
	al = aX - aY
	if al != 0 {
		r = a0
		aX = al
		goto ai
	}
	a1 = a0
	a2 = al
	a3 = aZ
	goto ah
B:
	a7 = b + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	am = b8 + d<<2
	*(*int32)(unsafe.Add(a, uint32(a7))) = am
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q&8192 == 0 {
		an = b + 12
		b9 = *(*int32)(unsafe.Add(a, uint32(an)))
		a8 = b9 - d
		*(*int32)(unsafe.Add(a, uint32(an))) = a8
		v = b
		D = a8
		E = an
		w = e
		F = am
		G = i
		H = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&4161536 - d<<15 | Q&-4161537
	v = b
	D = d
	E = Q
	w = e
	F = am
	G = i
	H = f
	goto b
C:
	m.StepsLeft = c - 1
	Fn5233(m, b)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		U = b
		V = d
		W = A
		X = e
		Y = B
		Z = C
		aa = 2
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bb = ba
	bc = ao
	goto H
J:
	aq = ap - d
	if 1073741824 <= uint32(aq) {
		bh = b
		bi = d
		as = aq
		bj = e
		bk = R
		bl = u
		bm = f
		goto M
	}
	bd = aq << 2
	if bd != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S&8192 != 0 {
		goto al
	}
	ar = b + 12
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	be = cf - d
	*(*int32)(unsafe.Add(a, uint32(ar))) = be
	bf = be
	bg = ar
	goto K
aj:
	base.MemoryCopy(m, u, u+d<<2, bd)
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = S&4161536 - d<<15 | S&-4161537
	v = b
	D = d
	E = S
	w = e
	F = R
	G = u
	H = f
	goto b
L:
	m.G0 = w + 16
	m.StepsLeft = c
	return v
N:
	bn = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	at = 4
	bp = bn
an:
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	bq = bn
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	au = at
	av = bp
ar:
	cz = m.G1
	br = 0
	if base.B2i32(cz == br)|base.B2i32(bq == br) != 0 {
		goto as
	}
at:
	cB = m.G1
	if cB == 0 {
		goto au
	}
av:
	cL = m.G1
	if cL == 1 {
		U = bh
		V = bi
		W = as
		X = bj
		Y = bk
		Z = bl
		aa = 3
		goto c
	}
	goto O
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(bo)))
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	at = cn
	bp = co
	goto an
aw:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = au
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = av
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto av
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	bq = cv
	goto ap
aq:
	cx = m.G0
	T = cx - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = as
	cy = *(*int32)(unsafe.Add(a, _consts[23]))
	au = cy
	av = T
	goto ar
as:
	m.StepsLeft = c - 1
	Fn5089(m, au, 25350614, av)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4042(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, b, ax, ay, az, W, aA, aB, aC, X, Y, bK, bL, bM, bN, bO int32
	var bP, bQ, t, bR, bS, aD, aE, Z, h, l, bT, bU, aF, aG, bV, aa int32
	var aH, aI, bW, bX, bY, aJ, aK, bZ, y, aL, aM, b0, aN, aO, z, ab int32
	var ac, i, j, b1, aP, A, b2, b3, b4, b5, b6, o, b7, b8, b9, ca int32
	var cb, cc, ad, B, C, D, aQ, aR, cd, ce, cf, cg, ch, ci, cj, ae int32
	var ck, cl, af, aS, cm, cn, co, E, F, ag, cp, aT, aU, cq, cr, k int32
	var cs, ct, aV, G, H, ah, cu, aW, aX, aY, cv, aZ, a0, a1, a2, cw int32
	var a3, cx, cy, a4, a5, a6, a7, cz, cA, cB, cC, cD, cE, p, cF, cG int32
	var cH, a8, cI, c, cJ, ai, a9, ba, bb, bc, cK, cL, u, q, aj, v int32
	var w, cM, I, cN, cO, bd, cP, r, cQ, cR, cS, be, x, cT, cU, cV int32
	var cW, bf, bg, cX, bh, cY, bi, bj, cZ, ak, bk, al, J, c0, am, bl int32
	var K, an, bm, bn, ao, ap, aq, ar, s, bo, bp, bq, as, L, N, at int32
	var c1, au, c2, br, av, aw, c3, bs, bt, bu, c4, c5, n, c6, O, P int32
	var Q, R, S, T, U, c7, c8, c9, da, db, dc, g, dd, de, df int32
	var V int64
	e = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	b = l0
	ax = e
	ay = e
	az = e
	W = e
	aA = e
	aB = e
	aC = e
	X = e
	Y = e
i:
	bK = m.G1
	if bK == 2 {
		goto j
	}
	t = e
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	Z = ax
	h = ay
	l = aA
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	z = Z
	ab = h
	ac = az
	i = aB
	j = aC
o:
	b1 = m.G1
	aP = 0
	if base.B2i32(b1 == aP)|base.B2i32(t == aP) != 0 {
		goto p
	}
	c = z
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	u = ab
	q = ac
	aj = W
	v = X
	w = Y
s:
	cM = m.G1
	if cM == 0 {
		goto t
	}
	I = aj
u:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	r = u
w:
	cQ = m.G1
	if cQ == 0 {
		goto x
	}
	x = I
y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	bf = r
	bg = x
C:
	cX = m.G1
	if cX == 0 {
		goto D
	}
E:
	bi = bf
	bj = bg
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	bs = bi
	bt = q
	bu = bj
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(t == 3) != 0 {
		goto I
	}
J:
	n = c
a:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 40
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bA
	ax = bJ
	ay = bB
	az = bC
	W = bD
	aA = bE
	aB = bF
	aC = bG
	X = bH
	Y = bI
	goto i
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = U
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 40
	m.StepsLeft = d
	return 0
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	t = bQ
	goto k
l:
	bS = m.G0
	aD = bS - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = base.B2i32(aE&4096 == 0)
	h = aE
	l = aD
	goto m
n:
	if Z == 0 {
		goto L
	}
	if h&16777216 != 0 {
		goto M
	}
	if b == 0 {
		goto N
	}
	aF = b & 3
	if aF|h&2048 != 0 {
		goto O
	}
	if h&8192 != 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = h
	aL = aF
	aM = bZ
Q:
	if y&8192 != 0 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aN = b0
S:
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	z = aO
	ab = y
	ac = aL
	i = aM
	j = aN
	goto o
L:
	bU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n = bU
	goto a
M:
	n = b
	goto a
N:
	n = b
	goto a
O:
	n = b
	goto a
P:
	if h&31 == 26 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aa = bV
U:
	aH = 66584576
	aI = base.B2i32(aa&aH == aH)
	if aI == 0 {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+16))))
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = bX - 12
	aK = bY
W:
	y = aK
	aL = aI
	aM = int32(uint32(aJ) >> 2)
	goto Q
T:
	if h&131072 != 0 {
		goto X
	}
	aG = 1610612736
Y:
	aa = aG
	goto U
X:
	aG = 1879048193
	goto Y
V:
	aJ = int32(uint32(aa)>>17) & 508
	aK = h
	goto W
R:
	aN = int32(uint32(y)>>15) & 127
	goto S
p:
	A = 0
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	ad = z
	B = A
	C = 7
	D = 24
	aQ = A
	aR = A
aa:
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	ae = A
ac:
	ck = m.G1
	if ck == 0 {
		goto ad
	}
	E = ad
	F = aQ
	ag = aR
ae:
	cp = m.G1
	aT = 0
	if base.B2i32(cp == aT)|base.B2i32(ae == aT) != 0 {
		goto af
	}
	k = E
ag:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if k&3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G&31 != 26 {
		goto c
	}
	if G&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G & -131078
	aX = G
	aY = aV
ai:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	aZ = aX
	a0 = aY
	a1 = base.B2i32(cv&64 == 0)
aj:
	if a1 != 0 {
		goto ak
	}
	a2 = 1
al:
	if a2 != 0 {
		goto am
	}
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		O = z
		P = ab
		Q = ac
		R = W
		S = X
		T = Y
		U = 0
		goto b
	}
	c = a8
	goto q
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = b7
	B = cc
	C = b8
	D = b9
	aQ = ca
	aR = cb
	goto aa
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a7
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ag
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	a8 = 0
	goto d
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ae = cj
	goto ac
ad:
	cl = m.G0
	af = cl - 16
	m.G0 = af
	aS = 12
	cm = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+aS)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+328)))
	E = co
	F = af
	ag = af + aS
	goto ae
af:
	aU = 1
	m.StepsLeft = d - 1
	cq = Fn5652(m, E, B, C, aU, D, ag)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == aU {
		a4 = E
		a5 = C
		a6 = D
		a7 = 0
		goto e
	}
	k = cq
	goto ag
ah:
	aZ = C
	a0 = D
	a1 = B
	goto aj
c:
	H = int32(uint32(aV-12) >> 2)
	ah = 127
	cu = base.B2i32(uint32(H) < uint32(ah))
	if uint32(H) < uint32(ah) {
		goto ap
	}
	aW = ah
aq:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aW<<19 | 1610612736
	aX = cu
	aY = H
	goto ai
ap:
	aW = H
	goto aq
ak:
	a2 = cs
	goto al
am:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = d - 1
	Fn5653(m, k)
	a = m.M
	d = m.StepsLeft
	a3 = 1
	cx = m.G1
	if cx == a3 {
		a4 = k
		a5 = aZ
		a6 = a0
		a7 = a3
		goto e
	}
	goto as
ao:
	m.G0 = F + 16
	a8 = k
	goto d
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ai
	a9 = c + 12
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	ba = c & 3
	bb = base.B2i32(ba == ai)
	bc = bb & base.B2i32(c != ai)
	if bc != 0 {
		goto at
	}
au:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = base.B2i32(cL&32 == 0)
	q = a9
	aj = bb
	v = ba
	w = bc
	goto s
at:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cK | 16777216
	goto au
t:
	if u != 0 {
		bf = u
		bg = aj
		goto C
	}
	I = c + 20
	goto u
v:
	m.StepsLeft = d - 1
	cO = Fn5752(m, i, 4)
	a = m.M
	d = m.StepsLeft
	bd = 1
	cP = m.G1
	if cP == bd {
		O = c
		P = u
		Q = q
		R = I
		S = v
		T = w
		U = bd
		goto b
	}
	r = cO
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cR&32 != 0 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	be = cS
aw:
	x = be
	goto y
av:
	be = b + 12
	goto aw
z:
	m.StepsLeft = d - 1
	Fn4020(m, c, 0, j, x, c)
	a = m.M
	d = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		O = c
		P = r
		Q = q
		R = x
		S = v
		T = w
		U = 2
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW & -4169729
	bi = r
	bj = x
	goto F
D:
	bh = 20
	cY = *(*int32)(unsafe.Add(a, uint32(b+bh)))
	*(*int32)(unsafe.Add(a, uint32(c+bh))) = cY
	goto E
G:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&8192 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	al = ak
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	J = i - j
	if al&8192 == 0 {
		goto az
	}
	am = q
aA:
	if J == 0 {
		L = al
		N = am
		at = J
		goto f
	}
	bl = am + j<<2
	K = J & 7
	if K != 0 {
		goto aB
	}
	ap = bl
	aq = K
	ar = J
aC:
	if 4294967288 < uint32(j-i) {
		L = ap
		N = aq
		at = ar
		goto f
	}
	s = ap
	bo = ar
aD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	*(*int64)(unsafe.Add(a, uint32(s+24))) = V
	*(*int64)(unsafe.Add(a, uint32(s+16))) = V
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(s+bp))) = V
	bq = s + 32
	as = bo - bp
	if as != 0 {
		s = bq
		bo = as
		goto aD
	}
	L = bq
	N = aq
	at = as
f:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	if w == 0 {
		av = L
		aw = N
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c1&8 != 0 {
		av = L
		aw = N
		goto g
	}
	au = c + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	br = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	av = au
	aw = br
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3 | 4096
	if c == 0 {
		n = c
		goto a
	}
	if v != 0 {
		n = c
		goto a
	}
	bs = av
	bt = aw
	bu = at
	goto H
ax:
	bk = ak&-4161537 | i<<15
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = bk
	goto ay
az:
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	am = c0
	goto aA
aB:
	an = bl
	bm = K
aE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	bn = an + 4
	ao = bm - 1
	if ao != 0 {
		an = bn
		bm = ao
		goto aE
	}
	ap = bn
	aq = ao
	ar = i - j - K
	goto aC
I:
	m.StepsLeft = d - 1
	Fn5659(m, b, c)
	a = m.M
	d = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		O = c
		P = bs
		Q = bt
		R = bu
		S = v
		T = w
		U = 3
		goto b
	}
	goto J
K:
	m.G0 = l + 16
	m.StepsLeft = d
	return n
}
func Fn4812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, b3, d, e int32
	var n, as, f, a9, ba, b4, b5, b6, b7, b8, b9, ca, o, cb, bb, at int32
	var c, cc, F, cd, ce, bc, O, cf, bd, cg, G, ch, x, ci, cj, be int32
	var ck, cl, au, P, cm, bf, cn, co, av, cp, bg, k, cq, cr, bh, bi int32
	var cs, ct, aw, Q, cu, ax, cv, cw, cx, cy, cz, R, cA, cB, cC, cD int32
	var H, S, ay, az, cE, cF, cG, cH, cI, cJ, cK, T, cL, bj, cM, cN int32
	var y, cO, U, cP, bk, bl, aA, cQ, cR, bm, cS, aB, cT, aC, cU, cV int32
	var cW, aD, aE, aF, aG, cX, cY, cZ, c0, c1, c2, V, c3, c4, c5, aH int32
	var bn, c6, aI, c7, g, h, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var dh, X, aJ, aK, aL, di, dj, dk, dl, dm, dn, do, dp, bo, bp, dq int32
	var dr, bq, ds, dt, du, dv, dw, dx, dy, Y, dz, dA, dB, br, dC, Z int32
	var dD, dE, aa, dF, dG, dH, bs, I, B, dI, bt, bu, aM, C, D, dJ int32
	var aN, dK, ab, dL, dM, aO, dN, aP, ac, E, dO, bv, dP, J, dQ, q int32
	var bw, dR, l, dS, bx, dT, dU, aQ, ad, ae, dV, dW, dX, aR, dY, by int32
	var bz, dZ, p, d0, bA, bB, d1, d2, aS, af, ag, d3, aT, d4, d5, d6 int32
	var d7, d8, ah, d9, ea, eb, ec, K, ai, aU, aV, ed, ee, ef, eg, eh int32
	var ei, ej, aj, ek, bC, el, em, z, en, ak, eo, bD, bE, aW, ep, eq int32
	var bF, er, aX, es, aY, et, eu, ev, aZ, a0, a1, a2, ew, ex, ey, ez int32
	var eA, eB, al, eC, eD, eE, a3, eF, a4, eG, j, i, eH, L, eI, eJ int32
	var eK, eL, eM, eN, am, eO, eP, eQ, eR, an, a5, a6, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, bG, bH, e0, e1, bI, e2, e3, e4, e5, e6, e7 int32
	var e8, ao, e9, fa, fb, bJ, fc, ap, fd, fe, aq, ff, fg, fh, bK, N int32
	var a8, fi, fj, bL, bM, bN, fk, bO, bP, bQ, bR, fl, r, s, t, u int32
	var v, fm, fn, fo, fp, fq, fr, A, fs, ft, fu int32
	ar = 0
	bS = m.G1
	if bS == 2 {
		goto p
	}
	d = l0
	e = l1
	n = l2
	as = l3
	f = l4
	a9 = ar
	ba = ar
q:
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	o = ar
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	at = a9
	c = ba
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	F = at
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	O = F
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	G = O
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	P = G
C:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(o == bf) != 0 {
		goto D
	}
	av = c
E:
	cp = m.G1
	if cp == 0 {
		I = P
		B = av
		goto d
	}
	bg = P
	k = av
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	Q = bg
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	aI = k
J:
	c7 = m.G1
	if c7 == 0 {
		I = Q
		B = aI
		goto d
	}
	g = Q
	h = aI
a:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	Z = h
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	aa = g
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
	bs = Z
P:
	I = aa
	B = bs
d:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	bu = d
R:
	aM = bu
	C = I
	D = B
k:
	dJ = m.G1
	if dJ != 0 {
		goto S
	}
	aN = base.B2i32(e&1 == 0)
T:
	dK = m.G1
	if dK == 0 {
		goto U
	}
	ac = aN
	E = n
V:
	dO = m.G1
	if dO == 0 {
		goto W
	}
	J = ac
X:
	dQ = m.G1
	if dQ == 0 {
		goto Y
	}
	ad = J
	ae = E
Z:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	aR = ad
ab:
	dY = m.G1
	if dY == 0 {
		N = aR
		a8 = ae
		goto l
	}
	by = aR
	bz = ae
ac:
	dZ = m.G1
	if dZ == 0 {
		goto ad
	}
	af = by
	ag = bz
ae:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	a4 = af
ag:
	eG = m.G1
	if eG == 0 {
		N = a4
		a8 = ag
		goto l
	}
	j = a4
	i = ag
b:
	eH = m.G1
	if eH != 0 {
		goto ah
	}
	L = f + 4
ai:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(o == 6) != 0 {
		goto aj
	}
	ap = i
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aq = L
am:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bK = aq
ao:
	N = bK
	a8 = ap
l:
	fi = m.G1
	if fi == 0 {
		goto ap
	}
	bL = N
aq:
	bM = bL
	bN = a8
ar:
	fk = m.G1
	if fk != 0 {
		goto as
	}
	bO = e
	bP = 4
at:
	bQ = bO
	bR = bP
au:
	fl = m.G1
	if fl == 0 {
		goto av
	}
e:
	m.StepsLeft = b
	return
p:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bX
	e = b3
	n = bY
	as = bZ
	f = b0
	a9 = b1
	ba = b2
	goto q
c:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = v
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 28
	m.StepsLeft = b
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	o = ca
	goto s
t:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	at = base.B2i32(bb != 10)
	c = bb
	goto u
v:
	if at != 0 {
		F = base.B2i32(d&c&1 == 0)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = e
	bQ = n
	bR = 8
	goto au
x:
	if F != 0 {
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ce&1 != 0 {
		goto m
	}
	if c < d {
		aM = d
		C = F
		D = c
		goto k
	}
	if d < c {
		goto aw
	}
	bc = 0
ax:
	I = F
	B = bc
	goto d
m:
	O = base.B2i32(d == 0)
	goto y
aw:
	bc = -1
	goto ax
z:
	if O != 0 {
		g = O
		h = c
		goto a
	}
	bd = d & 3
	if bd != 0 {
		g = bd
		h = c
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	G = cg&31 - 4
	goto A
B:
	switch G {
	case 0:
		bg = G
		k = c
		goto F
	case 1:
	default:
		g = G
		h = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[49]))
	if x != ci {
		g = x
		h = c
		goto a
	}
	if c == 0 {
		g = x
		h = c
		goto a
	}
	if c&3 != 0 {
		g = x
		h = c
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&31 != 5 {
		g = x
		h = c
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ck = base.B2i32(be != x)
	if be != x {
		g = ck
		h = c
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	au = cl & 4
	if au != 0 {
		g = au
		h = c
		goto a
	}
	P = au
	goto C
D:
	m.StepsLeft = b - 1
	cn = Fn9688(m, d, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = d
		s = n
		t = P
		u = c
		v = 0
		goto c
	}
	av = cn
	goto E
G:
	cr = base.B2i32(k == 0)
	if k == 0 {
		g = cr
		h = k
		goto a
	}
	bh = k & 3
	if bh != 0 {
		g = bh
		h = k
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = base.B2i32(bi&31 != 4)
	if bi&31 != 4 {
		g = cs
		h = k
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aw = ct & 2
	if aw != 0 {
		g = aw
		h = k
		goto a
	}
	Q = aw
	goto H
I:
	ax = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	H = d
	S = k
	ay = ax
	az = ax
az:
	cE = m.G1
	if cE == 2 {
		goto aA
	}
	T = ax
aB:
	cL = m.G1
	bj = 0
	if base.B2i32(cL == bj)|base.B2i32(T == bj) != 0 {
		goto aC
	}
	y = ay
aD:
	cO = m.G1
	if cO != 0 {
		goto aE
	}
	U = base.B2i32(y == 2)
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	aA = H
aH:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	aB = aA
aJ:
	cT = m.G1
	if cT == 0 {
		goto aK
	}
	aC = aB
aL:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
aN:
	cW = m.G1
	if cW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = 1
	c6 = m.G1
	if c6 == bn {
		r = d
		s = n
		t = Q
		u = k
		v = bn
		goto c
	}
	aI = aH
	goto J
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	H = cA
	S = cD
	ay = cB
	az = cC
	goto az
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aG
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aH = 0
	goto f
aA:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	T = cK
	goto aB
aC:
	m.StepsLeft = b - 1
	cM = Fn7473(m, H, S)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aD = H
		aE = ay
		aF = az
		aG = 0
		goto g
	}
	y = cM
	goto aD
aE:
	U = az
	goto aF
aG:
	if U != 0 {
		aC = H
		goto aL
	}
	bk = 0
	bl = base.B2i32(y&1 == bk)
	if bl != bk {
		aA = bl
		goto aH
	}
	aH = y >> 1
	goto f
aI:
	m.StepsLeft = b - 1
	cR = Fn7474(m, y)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cS = m.G1
	if cS == bm {
		aD = aA
		aE = y
		aF = U
		aG = bm
		goto g
	}
	aB = cR
	goto aJ
aK:
	aH = aB
	goto f
aM:
	m.StepsLeft = b - 1
	Fn4508(m, aC, S, 25240455)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aD = aC
		aE = y
		aF = U
		aG = 2
		goto g
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c9 = m.G1
	if c9 == 2 {
		goto aP
	}
	X = d
	aJ = 135
	aK = 1
	aL = f
aQ:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aR
	}
	bo = 0
aS:
	if base.B2i32(di == 0)|base.B2i32(bo == 0) != 0 {
		goto aT
	}
	bq = X
aU:
	ds = m.G1
	if ds == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dC = m.G1
	if dC == 1 {
		r = d
		s = n
		t = g
		u = h
		v = 2
		goto c
	}
	Z = br
	goto L
aP:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	df = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = de
	aJ = df
	aK = dg
	aL = dh
	goto aQ
aW:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	br = 0
	goto n
aR:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bo = dp
	goto aS
aT:
	bp = 1
	m.StepsLeft = b - 1
	dq = Fn10938(m, X, aJ, aK, aL, bp)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bp {
		goto aW
	}
	bq = dq
	goto aU
aV:
	br = bq
	goto n
M:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = dE
	goto N
O:
	m.StepsLeft = b - 1
	dG = Fn4241(m, Z, d, aa)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		r = d
		s = n
		t = aa
		u = Z
		v = 3
		goto c
	}
	bs = dG
	goto P
Q:
	if 0 <= B {
		aM = d
		C = I
		D = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	bt = f + 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = n
	bu = bt
	goto R
S:
	aN = aM
	goto T
U:
	if aN != 0 {
		aP = n
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		aP = dL
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aO = dM & 1
	if aO != 0 {
		aP = aO
		goto h
	}
	dN = base.B2i32(ab < e)
	if ab < e {
		bM = dN
		bN = aO
		goto ar
	}
	goto e
h:
	ac = base.B2i32(e == 0)
	E = aP
	goto V
W:
	if ac != 0 {
		j = ac
		i = E
		goto b
	}
	bv = e & 3
	if bv != 0 {
		j = bv
		i = E
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dP&31 - 4
	goto X
Y:
	switch J {
	case 0:
		by = J
		bz = E
		goto ac
	case 1:
	default:
		j = J
		i = E
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bw = *(*int32)(unsafe.Add(a, _consts[49]))
	dR = base.B2i32(q != bw)
	if q != bw {
		j = dR
		i = q
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 0 {
		j = l
		i = q
		goto b
	}
	if l&3 != 0 {
		j = l
		i = q
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if dS&31 != 5 {
		j = l
		i = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dT = base.B2i32(bx != q)
	if bx != q {
		j = l
		i = dT
		goto b
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aQ = dU & 4
	if aQ != 0 {
		j = l
		i = aQ
		goto b
	}
	ad = l
	ae = aQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dW = Fn9688(m, e, ad)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		r = ad
		s = ae
		t = C
		u = D
		v = 4
		goto c
	}
	aR = dW
	goto ab
ad:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d0 = base.B2i32(p == 0)
	if p == 0 {
		j = p
		i = d0
		goto b
	}
	bA = p & 3
	if bA != 0 {
		j = p
		i = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	d1 = base.B2i32(bB&31 != 4)
	if bB&31 != 4 {
		j = p
		i = d1
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aS = d2 & 2
	if aS != 0 {
		j = p
		i = aS
		goto b
	}
	af = p
	ag = aS
	goto ae
af:
	aT = 0
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	K = e
	ai = af
	aU = aT
	aV = aT
aY:
	ed = m.G1
	if ed == 2 {
		goto aZ
	}
	aj = aT
a0:
	ek = m.G1
	bC = 0
	if base.B2i32(ek == bC)|base.B2i32(aj == bC) != 0 {
		goto a1
	}
	z = aU
a2:
	en = m.G1
	if en != 0 {
		goto a3
	}
	ak = base.B2i32(z == 2)
a4:
	eo = m.G1
	if eo == 0 {
		goto a5
	}
	aW = K
a6:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	aX = aW
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	aY = aX
ba:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aj == 2) != 0 {
		goto bb
	}
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		r = af
		s = ag
		t = C
		u = D
		v = 5
		goto c
	}
	a4 = a3
	goto ag
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ea = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	K = d9
	ai = ec
	aU = ea
	aV = eb
	goto aY
j:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a2
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a1
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	a3 = 0
	goto i
aZ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aj = ej
	goto a0
a1:
	m.StepsLeft = b - 1
	el = Fn7473(m, K, ai)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		aZ = K
		a0 = aU
		a1 = aV
		a2 = 0
		goto j
	}
	z = el
	goto a2
a3:
	ak = aV
	goto a4
a5:
	if ak != 0 {
		aY = K
		goto ba
	}
	bD = 0
	bE = base.B2i32(z&1 == bD)
	if bE != bD {
		aW = bE
		goto a6
	}
	a3 = z >> 1
	goto i
a7:
	m.StepsLeft = b - 1
	eq = Fn7474(m, z)
	a = m.M
	b = m.StepsLeft
	bF = 1
	er = m.G1
	if er == bF {
		aZ = aW
		a0 = z
		a1 = ak
		a2 = bF
		goto j
	}
	aX = eq
	goto a8
a9:
	a3 = aX
	goto i
bb:
	m.StepsLeft = b - 1
	Fn4508(m, aY, ai, 25240455)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aZ = aY
		a0 = z
		a1 = ak
		a2 = 2
		goto j
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	L = j
	goto ai
aj:
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	an = e
	a5 = 135
	a6 = 1
	a7 = L
bf:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bg
	}
	bG = 0
bh:
	if base.B2i32(eS == 0)|base.B2i32(bG == 0) != 0 {
		goto bi
	}
	bI = an
bj:
	e2 = m.G1
	if e2 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fc = m.G1
	if fc == 1 {
		r = L
		s = i
		t = C
		u = D
		v = 6
		goto c
	}
	ap = bJ
	goto ak
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eO
	a5 = eP
	a6 = eQ
	a7 = eR
	goto bf
bl:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a7
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bJ = 0
	goto o
bg:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bG = eZ
	goto bh
bi:
	bH = 1
	m.StepsLeft = b - 1
	e0 = Fn10938(m, an, a5, a6, a7, bH)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bH {
		goto bl
	}
	bI = e0
	goto bj
bk:
	bJ = bI
	goto o
al:
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = fe
	goto am
an:
	m.StepsLeft = b - 1
	fg = Fn4241(m, ap, e, aq)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		r = aq
		s = ap
		t = C
		u = D
		v = 7
		goto c
	}
	bK = fg
	goto ao
ap:
	fj = base.B2i32(N <= 0)
	if N <= 0 {
		goto e
	}
	bL = fj
	goto aq
as:
	bO = bN
	bP = bM
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(bR+f))) = bQ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = as
	goto e
}
func Fn4936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bg, bh, bi, bj, bk, y, bl, bm, bn, bo, bp, bq, c, d, aH int32
	var u, v, w, br, bs, bt, bu, bv, bw, bx, e, by, bz, D, aI, bA int32
	var aJ, bB, bC, E, bD, bE, aK, aL, aM, aN, F, ai, q, bF, G, bG int32
	var aO, aj, ak, al, bH, aP, bI, bJ, t, aQ, bK, aR, bL, p, x, bM int32
	var bN, aS, aT, am, H, r, f, s, bO, W, an, ao, bP, bQ, bR, aU int32
	var bS, aV, bT, I, g, X, bU, ap, aq, bV, bW, ar, bX, aW, bY, aX int32
	var as, Y, J, bZ, at, au, b0, b1, av, b2, aY, aZ, aw, Z, K, b3 int32
	var ax, ay, b4, b5, az, b6, a0, aA, aa, L, b7, b8, b9, ca, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, cb, z, N, O, P, Q, cc, cd, ce, ab int32
	var ac, ad, ae, af, cf, cg, ag, ch, ci, cj, a9, aB, aC, aD, aE, aF int32
	var ck, cl, ah, cm, cn, co, A, R, S, T, U, V, cp, cq, cr, ba int32
	var bb, bc, bd, be, bf, cs, ct, aG, cu, cv, cw, h, i, j, k, l int32
	var n, o, cx, cy, cz, cA, cB, cC, B, cD, cE, cF int32
	var cG int64
	C = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	c = l0
	d = l1
	aH = C
	u = C
	v = C
	w = C
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	e = C
l:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto m
	}
	D = base.B2i32(c == d)
n:
	if D != 0 {
		goto o
	}
	aI = 1
p:
	if aI != 0 {
		goto q
	}
	a4 = d
	a5 = D
	a6 = u
	a7 = v
	a8 = w
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	z = a4
	N = a5
	O = a6
	P = a7
	Q = a8
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 7) != 0 {
		goto t
	}
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	ab = z
	ac = N
	ad = O
	ae = P
	af = Q
e:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	ag = c
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 8) != 0 {
		goto y
	}
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	a9 = ag
	aB = ab
	aC = ac
	aD = ad
	aE = ae
	aF = af
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ah = a9
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 9) != 0 {
		goto E
	}
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	A = ah
	R = aB
	S = aC
	T = aD
	U = aE
	V = aF
c:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 10) != 0 {
		goto H
	}
I:
	cr = m.G1
	if cr == 0 {
		goto J
	}
	ba = A
	bb = R
	bc = S
	bd = T
	be = U
	bf = V
K:
	cs = m.G1
	if cs == 0 {
		goto L
	}
	aG = ba
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 11) != 0 {
		goto N
	}
O:
	cw = m.G1
	if cw == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bl
	d = bq
	aH = bm
	u = bn
	v = bo
	w = bp
	goto j
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = o
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	m.StepsLeft = b
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	e = bx
	goto l
m:
	D = aH
	goto n
o:
	aI = by
	goto p
q:
	bA = m.G1
	aJ = 0
	if base.B2i32(bA == aJ)|base.B2i32(e == aJ) != 0 {
		goto Q
	}
	E = D
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	aN = E
	F = u
	ai = v
	q = w
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	ak = aN
	al = ai
V:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	t = ak
	aQ = al
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	am = d
	H = t
	r = F
	f = aQ
	s = q
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	ao = am
ad:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto ae
	}
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	aU = ao
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	g = aU
	X = H
aj:
	bU = m.G1
	if bU == 0 {
		goto ak
	}
	aq = X
al:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	ar = aq
f:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
	Y = ar
	J = r
ap:
	bZ = m.G1
	if bZ == 0 {
		goto aq
	}
	au = Y
ar:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	av = au
g:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	Z = av
	K = J
av:
	b3 = m.G1
	if b3 == 0 {
		goto aw
	}
	ay = Z
ax:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 5) != 0 {
		goto ay
	}
az:
	az = ay
h:
	b6 = m.G1
	if b6 == 0 {
		goto aA
	}
	aa = az
	L = K
aB:
	b7 = m.G1
	if b7 == 0 {
		goto aC
	}
aD:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 6) != 0 {
		goto aE
	}
d:
	ca = m.G1
	if ca == 0 {
		goto aF
	}
	a3 = g
aG:
	a4 = a3
	a5 = aa
	a6 = L
	a7 = f
	a8 = s
	goto r
Q:
	m.StepsLeft = b - 1
	bB = Fn7660(m, c, d)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = c
		i = d
		j = D
		k = u
		l = v
		n = w
		o = 0
		goto a
	}
	E = bB
	goto R
S:
	if d == 0 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	if d&3 != 0 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 12 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	aK = d + 16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = aL & -2
	aN = aK
	F = aL
	ai = aM
	q = aM
	goto T
U:
	G = ai
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = base.B2i32(G == 27759024)
	if G == 27759024 {
		t = bG
		aQ = G
		goto Z
	}
	aO = G + 52
	aj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aj != 0 {
		G = aj
		goto aH
	}
	ak = aO
	al = aj
	goto V
W:
	m.StepsLeft = b - 1
	Fn5129(m, q, 27759024)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bI = m.G1
	if bI == aP {
		h = c
		i = d
		j = ak
		k = F
		l = al
		n = q
		o = aP
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aR = d + 20
	if F&1 == 0 {
		goto aI
	}
	p = aR
aJ:
	if p == 0 {
		ab = d
		ac = t
		ad = F
		ae = p
		af = q
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x == 10 {
		ab = d
		ac = t
		ad = x
		ae = p
		af = q
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bM != 0 {
		a9 = c
		aB = d
		aC = t
		aD = x
		aE = p
		aF = q
		goto B
	}
	if c == 0 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	if c&3 != 0 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&31 != 12 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aT = aS & -2
	am = aT
	H = aT
	r = x
	f = p
	s = aS
	goto ab
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	p = bL
	goto aJ
ac:
	W = am
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27759024 {
		aU = W
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if an != 0 {
		W = an
		goto aK
	}
	ao = an
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5129(m, H, 27759024)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = c
		i = ao
		j = H
		k = r
		l = f
		n = s
		o = 2
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aV = c + 20
	if s&1 == 0 {
		goto aL
	}
	I = aV
aM:
	if I == 0 {
		ba = c
		bb = I
		bc = H
		bd = r
		be = f
		bf = s
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	g = I
	X = base.B2i32(r == 0)
	goto aj
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	I = bT
	goto aM
ak:
	if X != 0 {
		ar = X
		goto f
	}
	ap = r & 3
	if ap != 0 {
		ar = ap
		goto f
	}
	aq = ap
	goto al
am:
	m.StepsLeft = b - 1
	Fn5659(m, c, r)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = c
		i = g
		j = aq
		k = r
		l = f
		n = s
		o = 3
		goto a
	}
	goto an
ao:
	aW = 4
	bY = *(*int32)(unsafe.Add(a, uint32(f+aW)))
	*(*int32)(unsafe.Add(a, uint32(g+aW))) = bY
	aX = 8
	as = *(*int32)(unsafe.Add(a, uint32(f+aX)))
	*(*int32)(unsafe.Add(a, uint32(g+aX))) = as
	Y = base.B2i32(as == 0)
	J = as
	goto ap
aq:
	if Y != 0 {
		av = Y
		goto g
	}
	at = J & 3
	if at != 0 {
		av = at
		goto g
	}
	au = at
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5659(m, c, J)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = g
		j = au
		k = J
		l = f
		n = s
		o = 4
		goto a
	}
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 42949672970
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aY
	aZ = 32
	aw = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	*(*int32)(unsafe.Add(a, uint32(g+aZ))) = aw
	Z = base.B2i32(aw == aY)
	K = aw
	goto av
aw:
	if Z != 0 {
		az = Z
		goto h
	}
	ax = K & 3
	if ax != 0 {
		az = ax
		goto h
	}
	ay = ax
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5659(m, c, K)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = g
		j = ay
		k = K
		l = f
		n = s
		o = 5
		goto a
	}
	goto az
aA:
	a0 = 36
	aA = *(*int32)(unsafe.Add(a, uint32(f+a0)))
	*(*int32)(unsafe.Add(a, uint32(g+a0))) = aA
	aa = base.B2i32(aA == 0)
	L = aA
	goto aB
aC:
	if aa != 0 {
		goto d
	}
	if L&3 != 0 {
		goto d
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5659(m, c, L)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = c
		i = g
		j = aa
		k = L
		l = f
		n = s
		o = 6
		goto a
	}
	goto d
aF:
	a1 = 40
	a2 = f + a1
	cG = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(g+a1))) = cG
	a3 = a2
	goto aG
s:
	m.StepsLeft = b
	return c
t:
	m.StepsLeft = b - 1
	Fn5130(m, z, 25212937)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = c
		i = z
		j = N
		k = O
		l = P
		n = Q
		o = 7
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cg = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = cg
	goto x
y:
	m.StepsLeft = b - 1
	Fn5089(m, ag, 25212900, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = ag
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = 8
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = cl
	goto D
E:
	m.StepsLeft = b - 1
	Fn5089(m, ah, 25174121, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = ah
		i = aB
		j = aC
		k = aD
		l = aE
		n = aF
		o = 9
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn5130(m, A, 25212937)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = A
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 10
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = ct
	goto M
N:
	m.StepsLeft = b - 1
	Fn5089(m, aG, 25212925, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = aG
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = 11
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c5, c6, c7, c8, c9, v, da, db, dc, dd, de, df, dg, dh, di int32
	var ah, ai, S, x, aj, bv, bw, aQ, bx, dj, dk, dl, dm, dn, do, dp int32
	var g, dq, dr, ak, by, bz, al, c, am, ds, an, dt, bA, D, du, dv int32
	var dw, dx, dy, T, dz, dA, dB, dC, dD, E, bB, bC, bD, bE, dE, dF int32
	var dG, dH, dI, dJ, dK, bF, dL, dM, aR, ao, dN, dO, bG, bH, aS, aT int32
	var U, aU, bI, dP, ap, dQ, dR, bJ, bK, aq, ar, dS, bL, dT, bM, dU int32
	var dV, bN, dW, dX, dY, aV, bO, dZ, d0, bP, V, d1, d2, d3, d4, d5 int32
	var d6, d7, W, d8, d9, ea, bQ, eb, bR, bS, h, ec, bT, ed, aW, bU int32
	var z, as, ee, aX, bV, bW, at, bX, bY, au, ef, av, eg, aY, eh, ei int32
	var ej, ek, el, aZ, em, en, eo, a0, aw, bZ, ep, a1, eq, er, es, et int32
	var eu, ev, ew, ex, b0, b1, ey, ez, a2, eA, b2, eB, eC, eD, eE, eF int32
	var eG, a3, eH, eI, eJ, b3, b4, eK, ax, eL, a4, a5, eM, t, a6, a7 int32
	var eN, eO, ay, az, eP, eQ, eR, d, eS, b5, a8, eT, b6, eU, eV, b7 int32
	var eW, y, eX, a9, eY, eZ, e0, e1, e2, F, e3, e4, e5, e6, e7, e8 int32
	var A, aA, ba, bb, b8, b9, e9, fa, fb, fc, fd, fe, ff, ca, fg, fh int32
	var cb, aB, u, fi, cc, cd, fj, ce, bc, bd, be, fk, cf, fl, fm, bf int32
	var fn, fo, fp, bg, fq, fr, fs, ft, fu, fv, fw, G, fx, fy, fz, cg int32
	var fA, ch, fB, aC, fC, ci, fD, fE, fF, fG, fH, bh, fI, fJ, fK, X int32
	var bi, cj, fL, fM, fN, fO, fP, fQ, fR, ck, fS, fT, aD, fU, cl, cm int32
	var fV, fW, cn, fX, co, fY, fZ, f0, f1, f2, f3, bj, f4, f5, f6, cp int32
	var f7, cq, f8, f9, aE, ga, bk, gb, gc, gd, ge, gf, H, gg, gh, gi int32
	var gj, gk, gl, B, aF, bl, aG, cr, cs, gm, gn, gp, gq, gr, gs, gt int32
	var ct, gu, gv, cu, aH, i, gw, cv, cw, gx, cx, bm, bn, bo, gy, cy int32
	var gz, gA, bp, gB, gC, gD, bq, gE, gF, gG, gH, gI, gJ, gK, I, gL int32
	var gM, gN, cz, gO, cA, gP, aI, gQ, cB, gR, gS, gT, gU, gV, br, gW int32
	var gX, gY, Y, bs, cC, gZ, g0, g1, g2, g3, g4, g5, cD, g6, g7, aJ int32
	var g8, cE, cF, g9, ha, cG, hb, cH, hc, hd, he, hf, hg, hh, bt, hi int32
	var hj, hk, cI, hl, aK, hm, hn, ho, cJ, hp, hq, aL, hr, cK, cL, cM int32
	var cN, J, aM, hs, ht, hu, aN, Z, hv, hw, hx, cO, aO, cP, cQ, cR int32
	var cS, cT, cU, aa, ab, ac, hy, cV, hz, cW, cX, bu, hA, hB, hC, cY int32
	var C, K, L, N, O, hD, hE, cZ, c0, hF, hG, hH, hI, hJ, hK, hL int32
	var hM, hN, hO, aP, hP, hQ, hR, hS, hT, hU, hV, c1, hW, hX, hY, c2 int32
	var hZ, h0, h1, h2, h3, h4, h5, c3, h6, h7, h8, h9, ia, ib, ic, id int32
	var j, k, l, n, o, p, q, ie, ig, ih, ii, ij, ik, w, il, im int32
	var in int32
	var c4, io, ip, ad, ae, iq, ir, af, ag, e, f, P, Q, r, s int64
	_, _, _, _ = ed, hX, hZ, id
	R = 0
	c4 = 0
	c5 = m.G1
	if c5 == 2 {
		goto n
	}
	ah = l0
	ai = l1
	S = l2
	x = l3
	aj = l4
	bv = R
	bw = R
	aQ = R
	bx = R
	ad = c4
	ae = c4
o:
	dj = m.G1
	if dj == 2 {
		goto p
	}
	g = R
q:
	dq = m.G1
	if dq == 0 {
		goto r
	}
	al = bv
	c = bw
	am = bx
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	an = al
u:
	dt = m.G1
	bA = 0
	if base.B2i32(dt == bA)|base.B2i32(g == bA) != 0 {
		goto v
	}
	bR = am
w:
	bS = an
	h = bR
x:
	ec = m.G1
	if ec == 0 {
		goto y
	}
	z = bS
	as = aQ
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	at = z
	bX = as
	af = ad
	ag = ae
B:
	bY = S
	au = bX
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto D
	}
	av = bY
E:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	ax = av
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	a5 = au
I:
	eM = m.G1
	if eM == 0 {
		C = ax
		K = x
		L = at
		N = c
		O = a5
		P = af
		Q = ag
		goto b
	}
	t = ax
	a6 = at
	a7 = a5
	e = af
	f = ag
d:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	ay = a6
	az = a7
K:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	d = ay
M:
	eS = m.G1
	if eS == 0 {
		goto N
	}
	a8 = az
O:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	b7 = a8
Q:
	eW = m.G1
	if eW != 0 {
		goto R
	}
	y = c + 16
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	ch = x
U:
	fB = m.G1
	if fB != 0 {
		goto V
	}
	aC = c + 16
W:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	cq = aC
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	aE = cq
aa:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	cA = aE
ac:
	gP = m.G1
	if gP != 0 {
		goto ad
	}
	aI = c + 16
ae:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	aK = aI
ag:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
	cJ = t
ai:
	hp = m.G1
	if hp == 0 {
		goto aj
	}
	aL = cJ
ak:
	hr = m.G1
	if hr == 0 {
		goto al
	}
	cK = c
	cL = y
am:
	cM = aL
	cN = aK
	J = cK
	aM = cL
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs == 0 {
		goto ao
	}
	aN = cM
	Z = cN
ap:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
ar:
	hx = m.G1
	if hx == 0 {
		goto as
	}
	cR = aN
	cS = J
	cT = aM
at:
	cU = cR
	aa = Z
	ab = cS
	ac = cT
au:
	hy = m.G1
	if hy == 0 {
		goto av
	}
	bu = cU
aw:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 10) != 0 {
		goto ax
	}
	cY = bu
ay:
	C = cY
	K = aa
	L = d
	N = ab
	O = ac
	P = e
	Q = f
b:
	hD = m.G1
	hE = m.G1
	if hE != 0 {
		goto az
	}
	cZ = base.B2i32(ah == 0)
aA:
	if cZ != 0 {
		goto aB
	}
	c0 = 1
aC:
	if c0 != 0 {
		goto aD
	}
aE:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 12) != 0 {
		goto aF
	}
aG:
	ic = m.G1
	if ic == 0 {
		goto aH
	}
	m.StepsLeft = b
	return
n:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 52
	c9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	db = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	de = *(*int32)(unsafe.Add(a, uint32(v)+20))
	df = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+32))
	io = *(*int64)(unsafe.Add(a, uint32(v)+36))
	ip = *(*int64)(unsafe.Add(a, uint32(v)+44))
	di = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = da
	ai = di
	S = db
	x = dc
	aj = dd
	bv = de
	bw = df
	aQ = dg
	bx = dh
	ad = io
	ae = ip
	goto o
a:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = q
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(w)+44)) = s
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 52
	m.StepsLeft = b
	return
p:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	g = dp
	goto q
r:
	dr = m.G0
	ak = dr - 272
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 0
	by = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = by
	bz = 0
	al = base.B2i32(by == bz)
	c = ak
	am = bz
	goto s
t:
	if al != 0 {
		bS = al
		h = am
		goto x
	}
	an = c + 12
	goto u
v:
	D = 0
	du = m.G1
	if du == 2 {
		goto aI
	}
	E = an
	bB = D
	bC = D
	bD = D
	bE = D
aJ:
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	bF = D
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
	aS = bB
	aT = bC
	U = bD
	aU = bE
	bI = D
aN:
	dP = m.G1
	if dP == 0 {
		goto aO
	}
	aq = aS
	ar = aT
aP:
	dS = m.G1
	if ar != 0 {
		goto aQ
	}
	bL = 1
aR:
	if bL != 0 {
		goto aS
	}
aT:
	dX = m.G1
	if dX == 0 {
		goto aU
	}
	bP = U
aV:
	V = bP
c:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eb = m.G1
	if eb == 1 {
		j = S
		k = x
		l = an
		n = c
		o = aQ
		p = am
		r = ad
		s = ae
		q = 0
		goto a
	}
	bR = bQ
	goto w
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	E = dz
	bB = dD
	bC = dC
	bD = dA
	bE = dB
	goto aJ
aX:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = E
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aU
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bQ = 0
	goto e
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bF = dK
	goto aL
aM:
	dM = m.G0
	aR = dM - 16
	m.G0 = aR
	ao = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ao
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	dO = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	bG = dN + dO<<2
	bH = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	aS = bH
	aT = bG
	U = 0
	aU = aR
	bI = base.B2i32(uint32(bG) <= uint32(bH))
	goto aN
aO:
	if bI == 0 {
		goto aY
	}
aZ:
	if E == 0 {
		V = U
		goto c
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	V = bK
	goto c
a0:
	aq = ap
	ar = base.B2i32(E == 0)
	goto aP
aY:
	ap = aS
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if dR&128 == 0 {
		goto a0
	}
	bJ = ap + 28
	if uint32(bJ) < uint32(aT) {
		ap = bJ
		goto a1
	}
	goto aZ
aQ:
	bL = dS
	goto aR
aS:
	dT = m.G1
	bM = 0
	if base.B2i32(dT == bM)|base.B2i32(bF == bM) != 0 {
		goto a2
	}
	bN = ar
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
a5:
	goto aT
a2:
	m.StepsLeft = b - 1
	dU = Fn11447(m, aq)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aX
	}
	bN = dU
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	goto a5
aU:
	dY = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	aV = Fn7176(m, dY)
	a = m.M
	b = m.StepsLeft
	if aV == 2 {
		V = U
		goto c
	}
	bO = aV + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if dZ&32 == 0 {
		V = bO
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = d0
	goto aV
aW:
	m.G0 = aU + 16
	bQ = V
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
	ed = 28513388
	aW = *(*int32)(unsafe.Add(a, _consts[50]))
	if aW != 0 {
		goto a6
	}
	bU = 1
a7:
	*(*int32)(unsafe.Add(a, _consts[50])) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bT
	z = bT
	as = aW
	goto z
a6:
	bU = aW
	goto a7
A:
	if as == 0 {
		goto a8
	}
	if z != 0 {
		goto a9
	}
	bW = z
ba:
	iq = *(*int64)(unsafe.Add(a, _consts[51]))
	ir = *(*int64)(unsafe.Add(a, _consts[52]))
	at = bW
	bX = 100
	af = iq
	ag = ir
	goto B
a8:
	*(*int32)(unsafe.Add(a, _consts[53])) = z
	t = S
	a6 = z
	a7 = as
	e = ad
	f = ae
	goto d
a9:
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	bV = base.B2i32(aX == z)
	if aX == z {
		t = S
		a6 = bV
		a7 = aX
		e = ad
		f = ae
		goto d
	}
	bW = bV
	goto ba
D:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	av = c + 16
	goto E
F:
	aY = 0
	eh = m.G1
	if eh == 2 {
		goto bb
	}
	a0 = av
	aw = aY
	bZ = aY
bc:
	ep = m.G1
	if ep != 0 {
		goto bd
	}
	a1 = 0
be:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto bf
	}
	b0 = aY
bg:
	if base.B2i32(eq == 0)|base.B2i32(b0 == 0) != 0 {
		goto bh
	}
	a2 = aw
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b4 = 1
	eK = m.G1
	if eK == b4 {
		j = av
		k = x
		l = at
		n = c
		o = au
		p = h
		r = af
		s = ag
		q = b4
		goto a
	}
	ax = b3
	goto G
bk:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = b1
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a1
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b3 = 0
	goto f
bb:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aZ)))
	en = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a0 = em
	aw = en
	bZ = eo
	goto bc
bd:
	a1 = bZ
	goto be
bf:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	b0 = ex
	goto bg
bh:
	b1 = 0
	m.StepsLeft = b - 1
	ey = Fn12501(m, 28457796, b1, a0, aw)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bk
	}
	a2 = ey
	goto bi
bj:
	if a2 != 0 {
		goto bl
	}
	b2 = a1
bm:
	b3 = b2
	goto f
bl:
	*(*int32)(unsafe.Add(a, _consts[0])) = a2
	b2 = -1
	goto bm
H:
	a4 = au - 1
	if a4 != 0 {
		bY = ax
		au = a4
		goto C
	}
	a5 = a4
	goto I
J:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = eO
	az = c + 8
	goto K
L:
	m.StepsLeft = b - 1
	eQ = Fn5118(m, h, ay, az)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = t
		k = x
		l = ay
		n = c
		o = az
		p = h
		r = e
		s = f
		q = 2
		goto a
	}
	d = eQ
	goto M
N:
	b5 = base.B2i32(d == 0)
	if d == 0 {
		C = t
		K = x
		L = d
		N = c
		O = b5
		P = e
		Q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	a8 = b5
	goto O
P:
	b6 = 1
	m.StepsLeft = b - 1
	eU = Fn12706(m, 25379141, 6, b6, d)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == b6 {
		j = t
		k = x
		l = d
		n = c
		o = a8
		p = h
		r = e
		s = f
		q = 3
		goto a
	}
	b7 = eU
	goto Q
R:
	y = b7
	goto S
T:
	a9 = 0
	eY = m.G1
	if eY == 2 {
		goto bn
	}
	A = y
	aA = 256
	ba = x
	bb = aj
	b8 = a9
	b9 = a9
bo:
	e9 = m.G1
	if e9 == 2 {
		goto bp
	}
	ca = a9
bq:
	fg = m.G1
	if fg == 0 {
		goto br
	}
	aB = b8
	u = b9
bs:
	fi = m.G1
	if fi == 0 {
		goto bt
	}
	bd = aA
	be = aB
bu:
	fk = m.G1
	cf = 0
	if base.B2i32(fk == cf)|base.B2i32(ca == cf) != 0 {
		goto bv
	}
	bf = be
bw:
	fn = m.G1
	if fn == 0 {
		goto bx
	}
by:
	bg = bf
g:
	fq = m.G1
	if fq == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fA = m.G1
	if fA == 1 {
		j = t
		k = x
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 4
		goto a
	}
	ch = cg
	goto U
bn:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	A = e3
	aA = e4
	ba = e5
	bb = e6
	b8 = e8
	b9 = e7
	goto bo
bA:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = be
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 24
	cg = 0
	goto h
bp:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	ca = ff
	goto bq
br:
	fh = m.G0
	cb = fh - 32
	m.G0 = cb
	aB = base.B2i32(A == 0)
	u = cb
	goto bs
bt:
	if aB == 0 {
		goto bB
	}
	cd = aB
bC:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = A
	fj = 520
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4478
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = ce
	if A != 0 {
		goto bD
	}
	bc = ce
bE:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bc
	bd = u + 4
	be = cd
	goto bu
bB:
	cc = -1
	if aA <= 0 {
		bg = cc
		goto g
	}
	cd = cc
	goto bC
bD:
	bc = aA - 1
	goto bE
bv:
	m.StepsLeft = b - 1
	fl = Fn9431(m, bd, ba, bb)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bA
	}
	bf = fl
	goto bw
bx:
	if A == 0 {
		bg = bf
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(fp)
	goto by
bz:
	m.G0 = u + 32
	cg = bg
	goto h
V:
	aC = ch
	goto W
X:
	ci = 0
	fD = m.G1
	if fD == 2 {
		goto bF
	}
	X = aC
	bi = d
	cj = ci
bG:
	fL = m.G1
	if fL == 2 {
		goto bH
	}
	ck = ci
bI:
	fS = m.G1
	if fS == 0 {
		goto bJ
	}
	aD = cj
bK:
	fU = m.G1
	cl = 0
	if base.B2i32(fU == cl)|base.B2i32(ck == cl) != 0 {
		goto bL
	}
	cn = X
bM:
	fX = m.G1
	if fX == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f7 = m.G1
	if f7 == 1 {
		j = t
		k = aC
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 5
		goto a
	}
	cq = cp
	goto Y
bF:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 12
	fH = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(bh)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	X = fI
	bi = fJ
	cj = fK
	goto bG
bO:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = X
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aD
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	cp = 0
	goto i
bH:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ck = fR
	goto bI
bJ:
	m.StepsLeft = b - 1
	fT = Fn12748(m, X)
	a = m.M
	b = m.StepsLeft
	aD = fT
	goto bK
bL:
	cm = 1
	m.StepsLeft = b - 1
	fV = Fn12706(m, X, cm, aD, bi)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cm {
		goto bO
	}
	cn = fV
	goto bM
bN:
	if cn != aD {
		goto bP
	}
	co = 0
bQ:
	cp = co
	goto i
bP:
	co = -1
	goto bQ
Z:
	f9 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c))) = f9
	aE = c + 16
	goto aa
ab:
	bk = 0
	gb = m.G1
	if gb == 2 {
		goto bR
	}
	B = aE
	aF = 256
	bl = 25404493
	aG = c
	cr = bk
	cs = bk
bS:
	gm = m.G1
	if gm == 2 {
		goto bT
	}
	ct = bk
bU:
	gu = m.G1
	if gu == 0 {
		goto bV
	}
	aH = cr
	i = cs
bW:
	gw = m.G1
	if gw == 0 {
		goto bX
	}
	bn = aF
	bo = aH
bY:
	gy = m.G1
	cy = 0
	if base.B2i32(gy == cy)|base.B2i32(ct == cy) != 0 {
		goto bZ
	}
	bp = bo
b0:
	gB = m.G1
	if gB == 0 {
		goto b1
	}
b2:
	bq = bp
j:
	gE = m.G1
	if gE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gO = m.G1
	if gO == 1 {
		j = t
		k = aE
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 6
		goto a
	}
	cA = cz
	goto ac
bR:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 24
	gf = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+20))
	B = gg
	aF = gh
	bl = gi
	aG = gj
	cr = gl
	cs = gk
	goto bS
b4:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(I))) = B
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bo
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 24
	cz = 0
	goto k
bT:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ct = gt
	goto bU
bV:
	gv = m.G0
	cu = gv - 32
	m.G0 = cu
	aH = base.B2i32(B == 0)
	i = cu
	goto bW
bX:
	if aH == 0 {
		goto b5
	}
	cw = aH
b6:
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	gx = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(gx)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4478
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cx
	if B != 0 {
		goto b7
	}
	bm = cx
b8:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bm
	bn = i + 4
	bo = cw
	goto bY
b5:
	cv = -1
	if aF <= 0 {
		bq = cv
		goto j
	}
	cw = cv
	goto b6
b7:
	bm = aF - 1
	goto b8
bZ:
	m.StepsLeft = b - 1
	gz = Fn9431(m, bn, bl, aG)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto b4
	}
	bp = gz
	goto b0
b1:
	if B == 0 {
		bq = bp
		goto j
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(gC))) = uint8(gD)
	goto b2
b3:
	m.G0 = i + 32
	cz = bq
	goto k
ad:
	aI = cA
	goto ae
af:
	cB = 0
	gR = m.G1
	if gR == 2 {
		goto b9
	}
	Y = aI
	bs = d
	cC = cB
ca:
	gZ = m.G1
	if gZ == 2 {
		goto cb
	}
	cD = cB
cc:
	g6 = m.G1
	if g6 == 0 {
		goto cd
	}
	aJ = cC
ce:
	g8 = m.G1
	cE = 0
	if base.B2i32(g8 == cE)|base.B2i32(cD == cE) != 0 {
		goto cf
	}
	cG = Y
cg:
	hb = m.G1
	if hb == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hl = m.G1
	if hl == 1 {
		j = t
		k = aI
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 7
		goto a
	}
	aK = cI
	goto ag
b9:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	gX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(br)+8))
	Y = gW
	bs = gX
	cC = gY
	goto ca
ci:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Y
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aJ
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	cI = 0
	goto l
cb:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cD = g5
	goto cc
cd:
	m.StepsLeft = b - 1
	g7 = Fn12748(m, Y)
	a = m.M
	b = m.StepsLeft
	aJ = g7
	goto ce
cf:
	cF = 1
	m.StepsLeft = b - 1
	g9 = Fn12706(m, Y, cF, aJ, bs)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cF {
		goto ci
	}
	cG = g9
	goto cg
ch:
	if cG != aJ {
		goto cj
	}
	cH = 0
ck:
	cI = cH
	goto l
cj:
	cH = -1
	goto ck
ah:
	m.StepsLeft = b - 1
	hn = Fn11504(m, t, d)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		j = t
		k = aK
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 8
		goto a
	}
	cJ = hn
	goto ai
aj:
	hq = *(*int32)(unsafe.Add(a, _consts[55]))
	aL = base.B2i32(hq <= 0)
	goto ak
al:
	if aL != 0 {
		cU = aL
		aa = aK
		ab = c
		ac = y
		goto au
	}
	cK = 28511104
	cL = 0
	goto am
ao:
	ht = *(*int32)(unsafe.Add(a, uint32(J)))
	hu = *(*int32)(unsafe.Add(a, uint32(J+4)))
	aN = hu
	Z = ht
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, d, aN)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		j = aN
		k = Z
		l = d
		n = J
		o = aM
		p = h
		r = e
		s = f
		q = 9
		goto a
	}
	goto ar
as:
	cO = J + 8
	aO = aM + 1
	cP = *(*int32)(unsafe.Add(a, _consts[55]))
	cQ = base.B2i32(aO < cP)
	if aO < cP {
		cM = cQ
		cN = Z
		J = cO
		aM = aO
		goto an
	}
	cR = cQ
	cS = cO
	cT = aO
	goto at
av:
	cV = *(*int32)(unsafe.Add(a, _consts[56]))
	hz = base.B2i32(d == cV)
	if d == cV {
		C = hz
		K = aa
		L = d
		N = ab
		O = ac
		P = e
		Q = f
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, _consts[57]))
	cX = base.B2i32(d == cW)
	if d == cW {
		C = cX
		K = aa
		L = d
		N = ab
		O = ac
		P = e
		Q = f
		goto b
	}
	bu = cX
	goto aw
ax:
	m.StepsLeft = b - 1
	hB = Fn12695(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = bu
		k = aa
		l = d
		n = ab
		o = ac
		p = h
		r = e
		s = f
		q = 10
		goto a
	}
	cY = hB
	goto ay
az:
	cZ = C
	goto aA
aB:
	c0 = hD
	goto aC
aD:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(g == 11) != 0 {
		goto cl
	}
cm:
	goto aE
cl:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		j = C
		k = K
		l = L
		n = N
		o = O
		p = h
		r = P
		s = Q
		q = 11
		goto a
	}
	goto cm
aF:
	hI = m.G1
	if hI == 2 {
		goto cn
	}
	aP = ai
co:
	hP = m.G1
	if hP == 2 {
		goto cp
	}
	c1 = 0
cq:
	hW = m.G1
	if hW == 0 {
		goto cr
	}
cs:
	hY = m.G1
	c2 = 0
	if base.B2i32(hY == c2)|base.B2i32(c1 == c2) != 0 {
		goto ct
	}
m:
	ib = m.G1
	if ib == 1 {
		j = C
		k = K
		l = L
		n = N
		o = O
		p = h
		r = P
		s = Q
		q = 12
		goto a
	}
	goto aG
cn:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	aP = hO
	goto co
cu:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + c3
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = aP
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + c3
	goto m
cp:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	c1 = hV
	goto cq
cr:
	m.StepsLeft = b - 1
	hX = Fn12455(m, aP, 0)
	a = m.M
	b = m.StepsLeft
	goto cs
ct:
	m.StepsLeft = b - 1
	hZ = Fn12454(m, aP)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto cu
	}
	goto m
aH:
	m.StepsLeft = b - 1
	id = Fn12455(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12553(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, D, p, aA, aB int32
	var aC, bF, bG, bH, bI, bJ, bK, bL, f, bM, bN, v, aD, s, c, d int32
	var bO, aE, bP, bQ, E, bR, aF, bS, bT, F, bU, G, bV, bW, bX, bY int32
	var bZ, H, b0, b1, b2, b3, ab, I, J, aG, b4, b5, b6, b7, b8, b9 int32
	var ca, ac, cb, cc, aH, w, cd, aI, ce, cf, ad, cg, ae, ch, af, ci int32
	var cj, aJ, ck, aK, aL, cl, cm, cn, co, cp, cq, K, cr, cs, ct, aM int32
	var aN, cu, ag, cv, L, cw, cx, cy, aO, e, cz, aP, N, t, cA, aQ int32
	var cB, cC, aR, O, ah, cD, cE, aS, cF, cG, ai, P, cH, aT, x, aU int32
	var aV, o, cI, aW, aX, cJ, cK, Q, cL, cM, cN, R, cO, aj, y, aY int32
	var aZ, g, ak, cP, al, cQ, a0, cR, cS, S, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, c0, T, am, c1, c2, c3, c4, c5, c6, c7, c8, a2, c9, da int32
	var a3, db, dc, dd, de, df, dg, dh, a4, di, dj, dk, a5, dl, z, dm int32
	var a6, a7, a8, a9, dn, do, ba, q, U, dp, bb, bc, bd, A, r, dq int32
	var V, dr, be, bf, bg, an, ao, ds, dt, du, bh, W, bi, dv, dw, X int32
	var dx, dy, dz, dA, dB, dC, ap, dD, dE, dF, Y, aq, ar, dG, dH, dI int32
	var dJ, dK, dL, dM, as, dN, bj, dO, dP, dQ, bk, dR, dS, bl, dT, dU int32
	var dV, dW, dX, dY, at, dZ, d0, d1, d2, au, bm, bn, d3, bo, av, aw int32
	var d4, d5, Z, d6, d7, d8, bp, ax, ay, d9, ea, aa, eb, ec, ed, bq int32
	var br, bs, bt, bu, ee, ef, az, eg, eh, ei, h, i, j, k, l, n int32
	var ej, ek, el, em, en, eo, B, ep, eq, er int32
	_ = dQ
	C = 0
	bv = m.G1
	if bv == 2 {
		goto n
	}
	D = l0
	p = l1
	aA = C
	aB = C
	aC = C
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	f = C
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	s = aA
	c = aB
	d = aC
s:
	bO = m.G1
	aE = 0
	if base.B2i32(bO == aE)|base.B2i32(f == aE) != 0 {
		goto t
	}
	E = D
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	F = E
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	ag = F
y:
	cv = m.G1
	if cv == 0 {
		e = ag
		goto z
	}
	L = ag
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aO = L
C:
	e = aO
z:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	N = p
	t = s
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	Q = N
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	R = Q
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	aY = R
	aZ = t
K:
	g = aY
	ak = aZ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto M
	}
	al = ak
N:
	cQ = m.G1
	if cQ == 0 {
		goto O
	}
	S = al
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	z = g
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	a7 = S
T:
	a8 = z
	a9 = a7
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	ba = a8
W:
	q = ba
	U = a9
c:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	bc = q
	bd = U
Y:
	A = bc
	r = bd
b:
	dq = m.G1
	if dq != 0 {
		goto Z
	}
	V = base.B2i32(e == 0)
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
	ao = V
ac:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	bh = e
ae:
	W = bh
	bi = ao
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	X = bi
ah:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	au = W
	bm = X
	bn = r
ak:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	bo = au
	av = bm
	aw = bn
am:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	Z = bo
ao:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	bp = Z
	ax = av
	ay = aw
as:
	d9 = m.G1
	if d9 == 0 {
		goto at
	}
	aa = bp
au:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	bq = aa
	br = ax
	bs = ay
	bt = c
	bu = d
ay:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	az = bq
aA:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	D = bA
	p = bE
	aA = bB
	aB = bC
	aC = bD
	goto o
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = n
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	m.StepsLeft = b
	return 0
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto q
r:
	bN = m.G0
	v = bN - 16
	m.G0 = v
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 10
	s = v + 8
	c = v
	d = aD
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn5291(m, D, p, s)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = D
		i = p
		j = s
		k = c
		l = d
		n = 0
		goto a
	}
	E = bP
	goto u
v:
	if E != 0 {
		L = E
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = base.B2i32(aF != 10)
	if aF != 10 {
		bo = bS
		av = p
		aw = s
		goto am
	}
	bT = *(*int32)(unsafe.Add(a, _consts[24]))
	F = bT
	goto w
x:
	G = 0
	bV = m.G1
	if bV == 2 {
		goto aE
	}
	ab = F
	I = G
	J = G
	aG = G
aF:
	b4 = m.G1
	if b4 == 2 {
		goto aG
	}
	ac = G
aH:
	cb = m.G1
	if cb == 0 {
		goto aI
	}
	w = aG
aJ:
	cd = m.G1
	aI = 0
	if base.B2i32(cd == aI)|base.B2i32(ac == aI) != 0 {
		goto aK
	}
	ad = I
aL:
	cg = m.G1
	if cg == 0 {
		goto aM
	}
	ae = ad
aN:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ac == 1) != 0 {
		goto aO
	}
	aJ = J
aP:
	ck = m.G1
	if ck == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cu = m.G1
	if cu == aN {
		h = F
		i = p
		j = s
		k = c
		l = d
		n = aN
		goto a
	}
	ag = aM
	goto y
aE:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ab = b0
	I = b3
	J = b1
	aG = b2
	goto aF
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = w
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aM = 0
	goto f
aG:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ac = ca
	goto aH
aI:
	cc = m.G0
	aH = cc - 16
	m.G0 = aH
	w = aH
	goto aJ
aK:
	m.StepsLeft = b - 1
	ce = Fn9566(m, I, J)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aK = I
		aL = 0
		goto g
	}
	ad = ce
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	ae = w + 12
	goto aN
aO:
	af = 1
	m.StepsLeft = b - 1
	ci = Fn7680(m, af, ae, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == af {
		aK = ae
		aL = af
		goto g
	}
	aJ = ci
	goto aP
aQ:
	m.G0 = w + 16
	aM = aJ
	goto f
B:
	m.StepsLeft = b - 1
	cx = Fn5292(m, L, p)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = L
		i = p
		j = s
		k = c
		l = d
		n = 2
		goto a
	}
	aO = cx
	goto C
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = aP - 2
	t = aP
	goto E
F:
	switch N {
	case 0:
		A = N
		r = t
		goto b
	default:
	case 8:
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, _consts[58]))
	Q = cK
	goto G
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aR = cB + cC<<2
	if uint32(aQ) < uint32(aR) {
		goto aS
	}
aT:
	x = 0
d:
	if x != 0 {
		goto aU
	}
	aU = d + 76
aV:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == e {
		goto aW
	}
	o = aV
aX:
	cI = base.B2i32(o == 0)
	if o == 0 {
		q = o
		U = cI
		goto c
	}
	aW = o & 3
	if aW != 0 {
		q = o
		U = aW
		goto c
	}
	aX = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cJ&31 != 26 {
		q = o
		U = aX
		goto c
	}
	A = o
	r = aX
	goto b
aS:
	O = aQ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cD&128 != 0 {
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aS = 4
	cF = *(*int32)(unsafe.Add(a, uint32(cE+aS)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+84))))
	switch cG&31 - aS {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
e:
	aT = O + 28
	if uint32(aT) < uint32(aR) {
		O = aT
		goto aY
	}
	goto aT
a0:
	ai = ah - 12
	P = *(*int32)(unsafe.Add(a, uint32(ai)))
	if P == 0 {
		goto h
	}
	if P&3 != 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if cH&31 == 26 {
		goto e
	}
	x = ai
	goto d
aZ:
	x = ah - 12
	goto d
h:
	if P&1 == 0 {
		x = ai
		goto d
	}
	goto e
aU:
	aU = x
	goto aV
aW:
	o = 2
	goto aX
H:
	m.StepsLeft = b - 1
	cM = Fn7665(m, t, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = e
		i = Q
		j = t
		k = c
		l = d
		n = 3
		goto a
	}
	R = cM
	goto I
J:
	if R == 0 {
		bp = e
		ax = R
		ay = t
		goto as
	}
	aj = 2
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == e {
		A = y
		r = aj
		goto b
	}
	if y == 2 {
		A = y
		r = aj
		goto b
	}
	aY = y
	aZ = aj
	goto K
M:
	if e == g {
		bq = e
		br = g
		bs = ak
		bt = c
		bu = d
		goto ay
	}
	al = base.B2i32(g == 0)
	goto N
O:
	if al != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	cR = base.B2i32(a0&31 == 26)
	if a0&31 == 26 {
		a8 = g
		a9 = cR
		goto U
	}
i:
	cS = *(*int32)(unsafe.Add(a, _consts[59]))
	S = cS
	goto P
Q:
	cU = m.G1
	if cU == 2 {
		goto a1
	}
	T = g
	am = S
a2:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto a3
	}
	a2 = 0
a4:
	if base.B2i32(c1 == 0)|base.B2i32(a2 == 0) != 0 {
		goto a5
	}
	a3 = T
a6:
	db = m.G1
	if db == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		h = e
		i = g
		j = S
		k = c
		l = d
		n = 4
		goto a
	}
	z = a5
	goto R
a1:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	T = cZ
	am = c0
	goto a2
a8:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	a5 = 0
	goto j
a3:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a2 = c8
	goto a4
a5:
	m.StepsLeft = b - 1
	c9 = Fn10713(m, T, am, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto a8
	}
	a3 = c9
	goto a6
a7:
	a5 = a3
	goto j
S:
	a6 = base.B2i32(z != 2)
	if z != 2 {
		g = z
		ak = a6
		goto L
	}
	a7 = a6
	goto T
V:
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = do
	goto W
X:
	bb = base.B2i32(q == 10)
	if q == 10 {
		au = e
		bm = bb
		bn = q
		goto ak
	}
	bc = bb
	bd = q
	goto Y
Z:
	V = A
	goto aa
ab:
	if V != 0 {
		an = V
		goto k
	}
	be = e & 3
	if be != 0 {
		an = be
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bg = base.B2i32(bf&8 == 0)
	if bf&8 == 0 {
		W = e
		bi = bg
		goto af
	}
	an = bg
k:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dt = Fn7657(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = e
		i = ao
		j = r
		k = c
		l = d
		n = 5
		goto a
	}
	bh = dt
	goto ae
ag:
	dw = *(*int32)(unsafe.Add(a, _consts[59]))
	X = dw
	goto ah
ai:
	dy = m.G1
	if dy == 2 {
		goto a9
	}
	Y = W
	aq = X
	ar = r
ba:
	dG = m.G1
	if dG == 2 {
		goto bb
	}
	as = 0
bc:
	dN = m.G1
	bj = 0
	if base.B2i32(dN == bj)|base.B2i32(as == bj) != 0 {
		goto bd
	}
be:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(as == 1) != 0 {
		goto bf
	}
bg:
	dS = m.G1
	if dS == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d2 = m.G1
	if d2 == 1 {
		h = W
		i = X
		j = r
		k = c
		l = d
		n = 6
		goto a
	}
	goto aj
a9:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Y = dD
	aq = dE
	ar = dF
	goto ba
m:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bl
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ar
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	goto l
bb:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	as = dM
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn10729(m, Y)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bl = 0
		goto m
	}
	goto be
bf:
	m.StepsLeft = b - 1
	dQ = Fn10733(m, Y, aq, ar)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dR = m.G1
	if dR == bk {
		bl = bk
		goto m
	}
	goto bg
al:
	m.G0 = c + 16
	m.StepsLeft = b
	return au
an:
	d5 = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5089(m, Z, 25189784, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = Z
		i = av
		j = aw
		k = c
		l = d
		n = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = ea
	goto au
av:
	m.StepsLeft = b - 1
	Fn5089(m, aa, 25288340, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		h = aa
		i = ax
		j = ay
		k = c
		l = d
		n = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ef = *(*int32)(unsafe.Add(a, _consts[23]))
	az = ef
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5089(m, az, 25197941, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		h = az
		i = br
		j = bs
		k = bt
		l = bu
		n = 9
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5480(m *base.Module, l0 int32, l1 int32) int32 {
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
	ep = *(*int32)(unsafe.Add(a, _consts[49]))
	bh = ep
	goto aC
aD:
	b9 = 0
	m.StepsLeft = b - 1
	er = Fn9575(m, bh, aF, bg, b9)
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
	e3 = Fn5808(m, bp)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	co = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = co
	aL = co
	goto aP
aQ:
	m.StepsLeft = b - 1
	e7 = Fn5654(m, aL, aK, 5, at)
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
	cs = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cs
	aM = cs
	goto aV
aW:
	m.StepsLeft = b - 1
	fc = Fn5654(m, aM, aK, 8197, 24)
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
	fg = Fn5856(m, aN, W, aN, aN)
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
	fB = Fn9678(m, c, aO)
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
	Fn9585(m, c, ax)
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
	fV = Fn9589(m, c, 25343902, cU)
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
	gi = Fn4649(m, Z, aW)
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
	gl = Fn4609(m, az)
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
	gx = Fn4620(m, c2)
	a = m.M
	b = m.StepsLeft
	c3 = gx
bH:
	c4 = c3
	goto bw
by:
	m.StepsLeft = b - 1
	gp = Fn4613(m, Z)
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
	gu = Fn4613(m, aW)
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
	g0 = Fn4646(m, aB, c9)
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
	g6 = Fn4646(m, bK, bL)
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
	hm = Fn9589(m, c, A, F)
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
	hJ = *(*int32)(unsafe.Add(a, _consts[23]))
	a5 = hJ
	goto b5
cd:
	dr = 0
	hH = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	m.StepsLeft = b - 1
	hI = Fn12730(m, a4, dr, hH)
	a = m.M
	b = m.StepsLeft
	if hI == dr {
		goto o
	}
	goto ce
b6:
	dt = 0
	m.StepsLeft = b - 1
	Fn5089(m, a5, 25258371, dt)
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
	Fn9648(m, bX)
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
	ik = *(*int32)(unsafe.Add(a, _consts[60]))
	a8 = ik
	goto ck
cl:
	m.StepsLeft = b - 1
	im = Fn4016(m, a8, T)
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
	Fn4020(m, G, 0, T, a7, G)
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
	iF = Fn5625(m, b3)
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
func Fn5485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dJ, dK, dL, dM, dN, h, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, e, c, ck, aF, cl, E, F, G, H, y, dY, dZ, d0, d1, d2 int32
	var d3, d4, i, d5, d6, bs, aG, f, d7, aH, d8, cm, cn, co, bt, d9 int32
	var ab, ac, ea, cp, eb, cq, ec, ed, bu, ee, ad, ef, bv, eg, eh, ei int32
	var ej, ek, ae, el, em, en, eo, ep, aI, bw, bx, by, bz, eq, er, es int32
	var et, eu, ev, ew, ex, cr, cs, ey, ez, ct, eA, eB, eC, eD, eE, eF int32
	var eG, af, eH, eI, eJ, cu, cv, eK, bA, eL, aJ, eM, bB, eN, eO, eP int32
	var eQ, eR, cw, eS, eT, aK, cx, eU, eV, eW, eX, eY, eZ, e0, cy, e1 int32
	var cz, I, cA, e2, e3, e4, cB, e5, e6, bC, e7, cC, e8, e9, fa, fb int32
	var fc, fd, fe, cD, ff, fg, fh, cE, fi, cF, fj, fk, cG, aL, bD, bE int32
	var fl, aM, fm, fn, fo, fp, fq, aN, fr, fs, ft, fu, d, cH, cI, ag int32
	var fv, fw, fx, fy, fz, fA, fB, R, fC, fD, cJ, cK, aO, bF, fE, cL int32
	var bG, fF, cM, fG, fH, j, fI, aP, fJ, aQ, cN, cO, ah, bH, fK, fL int32
	var cP, fM, ai, fN, fO, fP, aR, aS, fQ, fR, fS, cQ, J, S, T, U int32
	var fT, fU, fV, aT, fW, fX, fY, cR, fZ, aj, ak, al, am, an, f0, f1 int32
	var f2, f3, f4, f5, aU, f6, f7, f8, cS, f9, ao, ga, cT, gb, gc, bI int32
	var cU, bJ, cV, cW, cX, cY, aV, z, ap, k, aW, aX, V, gd, cZ, ge int32
	var gf, gg, c0, W, gh, c1, c2, gi, gj, aq, aY, bK, gk, c3, bL, A int32
	var ar, c4, aZ, gl, g, c5, B, C, K, L, X, bM, bN, a0, gm, as int32
	var at, c6, c7, a1, au, c8, av, c9, a2, da, a3, bO, gn, gp, a4, gq int32
	var gr, gs, gt, gu, N, gv, gw, gx, gy, gz, gA, gB, bP, O, bQ, bR int32
	var db, dc, dd, gC, gD, gE, gF, gG, gH, gI, de, gJ, bS, bT, gK, df int32
	var D, dg, a5, dh, gL, gM, bU, gN, a6, di, dj, gO, bV, a7, gP, dk int32
	var bW, gQ, dl, gR, gS, dm, gT, dn, bX, do, a8, gU, gV, bY, gW, gX int32
	var gY, gZ, g0, g1, g2, P, g3, g4, g5, dp, g6, dq, a9, bZ, b0, b1 int32
	var g7, ba, bb, bc, bd, g8, b2, b3, g9, dr, be, b4, b5, b6, b7, b8 int32
	var b9, ca, ha, hb, bf, hc, hd, he, Y, aw, ax, ay, az, aA, aB, aC int32
	var aD, hf, ds, cb, bg, Z, bh, bi, bj, aa, bk, Q, hg, hh, aE, dt int32
	var hi, du, hj, hk, hl, hm, hn, bl, ho, hp, hq, hr, bm, cc, cd, dv int32
	var hs, ht, hu, hv, hw, hx, hy, dw, hz, hA, hB, ce, cf, hC, dx, hD int32
	var hE, dy, hF, hG, hH, hI, hJ, hK, hL, bn, hM, hN, hO, dz, hP, cg int32
	var hQ, dA, hR, bo, hS, dB, hT, hU, hV, hW, hX, bp, hY, hZ, h0, h1 int32
	var bq, ch, ci, dC, h2, h3, h4, h5, h6, h7, h8, dD, h9, ia, cj, ib int32
	var dE, ic, id, dF, ie, ig, ih, ii, ij, ik, il, br, im, in, io, dG int32
	var ip, dH, dI, iq, o, p, q, r, s, t, u, v, w, x, ir, is int32
	var it, iu, iv, iw, l, ix, iy, iz int32
	n = 0
	dJ = m.G1
	if dJ == 2 {
		goto q
	}
	e = l0
	c = l1
	ck = n
	aF = n
	cl = n
	E = n
	F = n
	G = n
	H = n
	y = n
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	i = n
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	aG = ck
	f = cl
v:
	d7 = m.G1
	if d7 == 0 {
		goto w
	}
	aH = aG
x:
	d8 = m.G1
	if d8 == 0 {
		goto y
	}
	ab = aH
	ac = aF
z:
	ea = m.G1
	if ac != 0 {
		goto A
	}
	cp = 1
B:
	if cp != 0 {
		goto C
	}
	ad = ac
D:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	bA = e
F:
	eL = m.G1
	if eL == 0 {
		goto G
	}
	aJ = bA
H:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cF = aJ
J:
	fj = m.G1
	if fj == 0 {
		goto K
	}
	cG = cF
L:
	aL = cG
	bD = ab
	bE = ad
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ao = aL
O:
	ga = m.G1
	if ga == 0 {
		goto P
	}
	aV = ao
	z = bD
	ap = bE
	k = E
	aW = F
	aX = G
	V = H
Q:
	gd = m.G1
	if aX != 0 {
		goto R
	}
	cZ = 1
S:
	if cZ != 0 {
		goto T
	}
	W = aW
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	g = aV
	c5 = ap
	B = aX
	C = V
	K = y
W:
	L = c
	X = z
	bM = c5
	bN = k
	a0 = W
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm|C == 0 {
		goto Y
	}
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 5) != 0 {
		goto Z
	}
	dq = X
aa:
	a9 = dq
	bZ = bM
	b0 = bN
	b1 = a0
ab:
	g7 = m.G1
	if g7|a9 == 0 {
		Y = g
		aw = L
		ax = a9
		ay = bZ
		az = b0
		aA = b1
		aB = B
		aC = C
		aD = K
		goto c
	}
	ba = a9
	bb = bZ
	bc = b0
	bd = b1
ac:
	g8 = m.G1
	if g8 == 0 {
		goto ad
	}
	b3 = L
ae:
	g9 = m.G1
	if g9 == 0 {
		cb = g
		bg = b3
		Z = ba
		bh = bb
		bi = bc
		bj = bd
		aa = B
		bk = C
		Q = K
		goto e
	}
	dr = g
	be = b3
	b4 = ba
	b5 = bb
	b6 = bc
	b7 = bd
	b8 = B
	b9 = C
	ca = K
af:
	ha = m.G1
	if ha == 0 {
		goto ag
	}
	bf = dr
ah:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
aj:
	he = m.G1
	if he == 0 {
		goto ak
	}
	Y = bf
	aw = be
	ax = b4
	ay = b5
	az = b6
	aA = b7
	aB = b8
	aC = b9
	aD = ca
c:
	hf = m.G1
	if hf != 0 {
		goto al
	}
	ds = Y
am:
	cb = Y
	bg = aw
	Z = ds
	bh = ay
	bi = az
	bj = aA
	aa = aB
	bk = aC
	Q = aD
e:
	hg = m.G1
	hh = m.G1
	if hh != 0 {
		goto an
	}
	aE = base.B2i32(Z != Q)
ao:
	if aE != 0 {
		goto ap
	}
	dt = 1
aq:
	if dt != 0 {
		goto ar
	}
	dA = aE
as:
	hR = m.G1
	if hR != 0 {
		goto at
	}
	bo = Z - Q
au:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 8) != 0 {
		goto av
	}
	dH = bo
aw:
	dI = dH
ax:
	iq = m.G1
	if iq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 40
	dN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dO
	c = dX
	ck = dP
	aF = dQ
	cl = dR
	E = dS
	F = dV
	G = dT
	H = dU
	y = dW
	goto r
a:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = x
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = w
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 40
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	i = d4
	goto t
u:
	d6 = m.G0
	bs = d6 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = e
	aG = base.B2i32(c < 0)
	f = bs
	goto v
w:
	if aG != 0 {
		dr = e
		be = c
		b4 = aG
		b5 = aF
		b6 = E
		b7 = F
		b8 = G
		b9 = H
		ca = y
		goto af
	}
	aH = base.B2i32(e == 0)
	goto x
y:
	if aH != 0 {
		bt = aH
		goto f
	}
	cm = e & 3
	if cm != 0 {
		bt = cm
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	co = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		aL = e
		bD = co
		bE = aF
		goto M
	}
	bt = co
f:
	d9 = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = bt
	ac = d9
	goto z
A:
	cp = ea
	goto B
C:
	eb = m.G1
	cq = 0
	if base.B2i32(eb == cq)|base.B2i32(i == cq) != 0 {
		goto az
	}
	bu = ac
aA:
	ee = m.G1
	if ee == 0 {
		goto aB
	}
aC:
	ad = bu
	goto D
az:
	m.StepsLeft = b - 1
	ec = Fn10017(m, 25246870, 7)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = e
		p = c
		q = ab
		r = ac
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 0
		goto a
	}
	bu = ec
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[61])) = bu
	goto aC
E:
	bv = 0
	eg = m.G1
	if eg == 2 {
		goto aD
	}
	aI = e
	bw = ad
	bx = bv
	by = bv
	bz = e
aE:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto aF
	}
	cr = bv
aG:
	if base.B2i32(eq == 0)|base.B2i32(cr == 0) != 0 {
		goto aH
	}
	ct = aI
aI:
	eA = m.G1
	if eA == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = 1
	eK = m.G1
	if eK == cv {
		o = e
		p = c
		q = ab
		r = ad
		s = E
		t = F
		u = G
		v = H
		w = y
		x = cv
		goto a
	}
	bA = cu
	goto F
aD:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 20
	ek = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ae)))
	em = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aI = el
	bw = em
	bx = en
	by = eo
	bz = ep
	goto aE
aK:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cs
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bz
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 20
	cu = 0
	goto g
aF:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cr = ex
	goto aG
aH:
	cs = 0
	m.StepsLeft = b - 1
	ey = Fn10920(m, aI, bw, bx, by, bz, cs)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aK
	}
	ct = ey
	goto aI
aJ:
	cu = ct
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	aJ = f + 12
	goto H
I:
	bB = 0
	eN = m.G1
	if eN == 2 {
		goto aL
	}
	aK = aJ
	cx = bB
aM:
	eU = m.G1
	if eU == 2 {
		goto aN
	}
	cy = bB
aO:
	e1 = m.G1
	if e1 == 0 {
		goto aP
	}
	I = cx
	cA = bB
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
aS:
	e4 = m.G1
	cB = 0
	if base.B2i32(e4 == cB)|base.B2i32(cy == cB) != 0 {
		goto aT
	}
	bC = I
aU:
	e7 = m.G1
	if e7 == 0 {
		goto aV
	}
aW:
	cC = bC
aX:
	e8 = m.G1
	if e8 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fi = m.G1
	if fi == 1 {
		o = aJ
		p = c
		q = ab
		r = ad
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 2
		goto a
	}
	cF = cE
	goto J
aL:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cw)))
	eT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aK = eS
	cx = eT
	goto aM
aZ:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aK
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = I
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cE = 0
	goto h
aN:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cy = e0
	goto aO
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	I = cz
	cA = base.B2i32(cz == 0)
	goto aQ
aR:
	if cA != 0 {
		goto i
	}
	if I&3 != 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e3&31 == 5 {
		cC = I
		goto aX
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	e5 = Fn7689(m, I, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto aZ
	}
	bC = e5
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bC
	goto aW
aY:
	cE = cC
	goto h
K:
	fk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = fk
	goto L
N:
	aM = 0
	fm = m.G1
	if fm == 2 {
		goto a0
	}
	d = aL
	cH = aM
	cI = aM
	ag = aM
a1:
	fv = m.G1
	if fv == 2 {
		goto a2
	}
	R = aM
a3:
	fC = m.G1
	if fC == 0 {
		goto a4
	}
	aO = cH
	bF = cI
a5:
	fE = m.G1
	if aO != 0 {
		goto a6
	}
	cL = 1
a7:
	bG = 0
	fF = m.G1
	if base.B2i32(fF == bG)|base.B2i32(R == bG) != 0 {
		goto a8
	}
	cM = bG
a9:
	if cM != 0 {
		goto ba
	}
	j = bF
bb:
	fI = m.G1
	if fI != 0 {
		goto bc
	}
	aP = base.B2i32(j&-3 == 0)
bd:
	fJ = m.G1
	if fJ == 0 {
		goto be
	}
	ah = aP
	bH = ag
bf:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(R == 1) != 0 {
		goto bg
	}
	ai = bH
bh:
	fN = m.G1
	if fN == 0 {
		goto bi
	}
	aR = ah
	aS = j
bj:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(R == 2) != 0 {
		goto bk
	}
	cQ = d
bl:
	J = cQ
	S = aR
	T = aS
	U = ai
d:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(R == 3) != 0 {
		goto bm
	}
	aT = J
bn:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(R == 4) != 0 {
		goto bo
	}
	cR = aT
bp:
	fZ = m.G1
	if fZ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f9 = m.G1
	if f9 == 1 {
		o = aL
		p = c
		q = bD
		r = bE
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 3
		goto a
	}
	ao = cS
	goto O
a0:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aN)))
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d = fr
	cH = fu
	cI = ft
	ag = fs
	goto a1
b:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = an
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = am
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	cS = 0
	goto j
a2:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	R = fB
	goto a3
a4:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = 127
	cK = int32(uint32(fD)>>22) & cJ
	aO = base.B2i32(cK != cJ)
	bF = cK
	goto a5
a6:
	cL = fE
	goto a7
a8:
	cM = cL
	goto a9
ba:
	m.StepsLeft = b - 1
	fG = Fn4613(m, d)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		aj = d
		ak = aO
		al = bF
		am = ag
		an = 0
		goto b
	}
	j = fG
	goto bb
bc:
	aP = aO
	goto bd
be:
	if aP != 0 {
		J = d
		S = aP
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	if aQ == j {
		J = d
		S = aQ
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		J = d
		S = aQ
		T = j
		U = cO
		goto d
	}
	ah = aQ
	bH = cO
	goto bf
bg:
	m.StepsLeft = b - 1
	fL = Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fM = m.G1
	if fM == cP {
		aj = d
		ak = ah
		al = j
		am = bH
		an = cP
		goto b
	}
	ai = fL
	goto bh
bi:
	if ai != 0 {
		J = d
		S = ah
		T = j
		U = ai
		goto d
	}
	m.StepsLeft = b - 1
	fO = Fn4620(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn4620(m, ah)
	a = m.M
	b = m.StepsLeft
	aR = fP
	aS = fO
	goto bj
bk:
	m.StepsLeft = b - 1
	fR = Fn9590(m, d, aS, aR)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		aj = d
		ak = aR
		al = aS
		am = ai
		an = 2
		goto b
	}
	cQ = fR
	goto bl
bm:
	m.StepsLeft = b - 1
	fU = Fn5451(m, J)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		aj = J
		ak = S
		al = T
		am = U
		an = 3
		goto b
	}
	aT = fU
	goto bn
bo:
	m.StepsLeft = b - 1
	fX = Fn9598(m, aT)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aj = aT
		ak = S
		al = T
		am = U
		an = 4
		goto b
	}
	cR = fX
	goto bp
bq:
	cS = cR
	goto j
P:
	cT = ao + 16
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if gb&32 != 0 {
		goto br
	}
	bI = cT
bs:
	cU = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(cU))) = ao
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cX = 127
	cY = int32(uint32(cW)>>22) & cX
	aV = bJ
	z = cV + bI
	ap = cV
	k = bI
	aW = cY
	aX = base.B2i32(cY != cX)
	V = cW
	goto Q
br:
	gc = *(*int32)(unsafe.Add(a, uint32(cT)))
	bI = gc
	goto bs
R:
	cZ = gd
	goto S
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(i == 4) != 0 {
		goto bt
	}
	c0 = aW
bu:
	W = c0
	goto U
bt:
	m.StepsLeft = b - 1
	gf = Fn4613(m, aV)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = aV
		p = c
		q = z
		r = ap
		s = k
		t = aW
		u = aX
		v = V
		w = y
		x = 4
		goto a
	}
	c0 = gf
	goto bu
V:
	c1 = 0
	if W < c1 {
		aq = c1
		goto k
	}
	c2 = W & 16777215
	gi = *(*int32)(unsafe.Add(a, _consts[62]))
	if gi <= c2 {
		aq = 0
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[63])))
	aq = gj
k:
	if uint32(z) <= uint32(k) {
		A = k
		ar = ap
		goto l
	}
	aY = k
	bK = ap
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gk != 47 {
		A = aY
		ar = bK
		goto l
	}
	c3 = 1
	bL = bK - c3
	if bL != 0 {
		aY = aY + c3
		bK = bL
		goto bv
	}
	A = z
	ar = bL
l:
	c4 = 1
	if uint32(k+c4) < uint32(A) {
		goto bw
	}
	aZ = k
bx:
	gl = base.I32_div_s(z-A+1, int32(2))
	if gl < c {
		Y = A
		aw = c
		ax = z
		ay = ar
		az = k
		aA = W
		aB = aq
		aC = V
		aD = aZ
		goto c
	}
	if c == 0 {
		cb = A
		bg = c
		Z = z
		bh = ar
		bi = k
		bj = W
		aa = aq
		bk = V
		Q = aZ
		goto e
	}
	g = A
	c5 = ar
	B = aq
	C = base.B2i32(12582911 < uint32(V&532676608))
	K = aZ
	goto W
bw:
	aZ = A - c4
	goto bx
Y:
	as = X - 1
	at = X - 2
	c6 = a0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) < uint32(g) {
		Y = g
		aw = L
		ax = at
		ay = as
		az = at
		aA = c6
		aB = B
		aC = C
		aD = K
		goto c
	}
	c7 = 1
	a1 = at - c7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	c8 = as - c7
	if au == 47 {
		as = c8
		at = a1
		c6 = au
		goto by
	}
	av = at
	c9 = c8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) < uint32(g) {
		Y = g
		aw = L
		ax = av
		ay = c9
		az = a1
		aA = au
		aB = B
		aC = C
		aD = K
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	da = av - 1
	if a2 != 47 {
		av = da
		c9 = a2
		goto bz
	}
	a3 = da + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3) <= uint32(g) {
		a9 = a3
		bZ = a2
		b0 = a1
		b1 = au
		goto ab
	}
	bO = a3 - 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if gn == 47 {
		a3 = bO
		goto bA
	}
	ba = bO + 1
	bb = a2
	bc = a1
	bd = au
	goto ac
Z:
	a4 = 0
	gq = m.G1
	if gq == 2 {
		goto bB
	}
	bP = g
	O = X
	bQ = 1
	bR = B
	db = a4
	dc = a4
	dd = a4
bC:
	gC = m.G1
	if gC == 2 {
		goto bD
	}
	de = a4
bE:
	gJ = m.G1
	if gJ == 0 {
		goto bF
	}
	bS = db
	bT = dc
bG:
	gK = m.G1
	if gK == 0 {
		goto bH
	}
	df = bT
bI:
	D = bP
	dg = bS
	a5 = df
	dh = dd
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	if gL == 0 {
		goto bK
	}
	bU = dg
bL:
	gN = m.G1
	if gN == 0 {
		goto bM
	}
	bV = bU
	a7 = dh
bN:
	gP = m.G1
	if a7 != 0 {
		goto bO
	}
	dk = 1
bP:
	bW = 0
	gQ = m.G1
	if base.B2i32(gQ == bW)|base.B2i32(de == bW) != 0 {
		goto bQ
	}
	dl = bW
bR:
	if dl != 0 {
		goto bS
	}
	dm = bV
bT:
	gT = m.G1
	if gT != 0 {
		goto bU
	}
	dn = dm + D
bV:
	bX = a5
	do = a7
	a8 = dn
bW:
	gU = m.G1
	if gU == 0 {
		goto bX
	}
bY:
	bY = bX
m:
	gW = m.G1
	if gW == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		o = g
		p = L
		q = X
		r = bM
		s = bN
		t = a0
		u = B
		v = C
		w = K
		x = 5
		goto a
	}
	dq = dp
	goto aa
bB:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 28
	gu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(N)+24))
	gB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bP = gv
	O = gB
	bQ = gw
	bR = gx
	db = gy
	dc = gz
	dd = gA
	goto bC
b0:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = a7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 28
	dp = 0
	goto n
bD:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	de = gI
	goto bE
bF:
	bS = base.B2i32(uint32(O) <= uint32(bP))
	bT = 0
	goto bG
bH:
	if bS != 0 {
		bY = bT
		goto m
	}
	df = 0
	goto bI
bK:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bU = base.B2i32(gM != 47)
	goto bL
bM:
	if bU != 0 {
		bV = 1
		a7 = base.B2i32(bQ == 0)
		goto bN
	}
	a6 = D + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O) <= uint32(a6) {
		bY = a5
		goto m
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dj = a6 + 1
	gO = base.B2i32(di == 47)
	if di == 47 {
		a6 = dj
		goto b1
	}
	bX = D
	do = gO
	a8 = dj - 1
	goto bW
bO:
	dk = gP
	goto bP
bQ:
	dl = dk
	goto bR
bS:
	m.StepsLeft = b - 1
	gR = Fn4657(m, D, O, bR)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto b0
	}
	dm = gR
	goto bT
bU:
	dn = D
	goto bV
bX:
	gV = base.B2i32(uint32(a8) < uint32(O))
	if uint32(a8) < uint32(O) {
		D = a8
		dg = gV
		a5 = bX
		dh = do
		goto bJ
	}
	goto bY
bZ:
	dp = bY
	goto n
ad:
	b2 = L - 1
	if b2 != 0 {
		L = b2
		X = ba
		bM = bb
		bN = bc
		a0 = bd
		goto X
	}
	b3 = b2
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	hb = *(*int32)(unsafe.Add(a, _consts[23]))
	bf = hb
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5089(m, bf, 25297131, f)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		o = bf
		p = be
		q = b4
		r = b5
		s = b6
		t = b7
		u = b8
		v = b9
		w = ca
		x = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ds = ax
	goto am
an:
	aE = cb
	goto ao
ap:
	dt = hg
	goto aq
ar:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(i == 7) != 0 {
		goto b2
	}
	cg = aE
b3:
	hQ = m.G1
	if hQ == 0 {
		dI = cg
		goto ax
	}
	dA = cg
	goto as
b2:
	du = 0
	hj = m.G1
	if hj == 2 {
		goto b4
	}
	bm = 25349467
	cc = 1
	cd = aa
	dv = du
b5:
	hs = m.G1
	if hs == 2 {
		goto b6
	}
	dw = du
b7:
	hz = m.G1
	if hz == 0 {
		goto b8
	}
	ce = cd
	cf = dv
b9:
	hC = m.G1
	dx = 0
	if base.B2i32(hC == dx)|base.B2i32(dw == dx) != 0 {
		goto ca
	}
	dy = bm
cb:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hP = m.G1
	if hP == 1 {
		o = aE
		p = bg
		q = Z
		r = bh
		s = bi
		t = bj
		u = aa
		v = bk
		w = Q
		x = 7
		goto a
	}
	cg = dz
	goto b3
b4:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 16
	hn = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bl)))
	hp = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ho
	cc = hp
	cd = hq
	dv = hr
	goto b5
cd:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cf
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	dz = 0
	goto o
b6:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dw = hy
	goto b7
b8:
	hA = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	hB = Fn4609(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = hB
	cf = hA
	goto b9
ca:
	m.StepsLeft = b - 1
	hD = Fn9575(m, cf, bm, cc, ce)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cd
	}
	dy = hD
	goto cb
cc:
	dz = dy
	goto o
at:
	bo = dA
	goto au
av:
	dB = 0
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	bq = Q
	ch = bo
	ci = aa
	dC = dB
cf:
	h2 = m.G1
	if h2 == 2 {
		goto cg
	}
	dD = dB
ch:
	h9 = m.G1
	if h9 == 0 {
		goto ci
	}
	cj = dC
cj:
	ib = m.G1
	dE = 0
	if base.B2i32(ib == dE)|base.B2i32(dD == dE) != 0 {
		goto ck
	}
	dF = bq
cl:
	ie = m.G1
	if ie == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ip = m.G1
	if ip == 1 {
		o = bo
		p = bg
		q = Z
		r = bh
		s = bi
		t = bj
		u = aa
		v = bk
		w = Q
		x = 8
		goto a
	}
	dH = dG
	goto aw
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bp)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = hY
	ch = hZ
	ci = h0
	dC = h1
	goto cf
cn:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cj
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	dG = 0
	goto p
cg:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dD = h8
	goto ch
ci:
	ia = *(*int32)(unsafe.Add(a, _consts[49]))
	cj = ia
	goto cj
ck:
	m.StepsLeft = b - 1
	ic = Fn9544(m, cj, bq, ch, ci)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cn
	}
	dF = ic
	goto cl
cm:
	dG = dF
	goto p
ay:
	m.G0 = f + 16
	m.StepsLeft = b
	return dI
}
func Fn5824(m *base.Module) {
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
	J = *(*int32)(unsafe.Add(a, _consts[64]))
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
	z = *(*int32)(unsafe.Add(a, _consts[46]))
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
	aK = Fn5825(m, 25308835, 28484192, T)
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
	aN = Fn5825(m, 25310258, 28484184, 511)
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
	aQ = Fn5825(m, 25310227, 28484188, 511)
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
	Fn5826(m, 25311383, 28484200, float64(1), float64(0), 0)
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
	aV = Fn5825(m, 25310197, 28484208, 0)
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
	Fn5826(m, 25313862, 28484216, float64(0), float64(1), 0)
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
	Fn5826(m, 25313769, 28484232, w, float64(1), 0)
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
	Fn5826(m, 25313896, 28484224, i, h, V)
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
	Fn5826(m, 25311274, 28484248, ag, ag, W)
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
	Fn5826(m, 25313803, 28484240, ah, ah, X)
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
	ba = Fn5825(m, 25307806, 28484256, 0)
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
	be = Fn5825(m, 25305328, 28484260, 0)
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
	Fn5826(m, 25311310, 28484264, float64(1), float64(0), 0)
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
	bk = Fn5825(m, 25307827, 28484272, 0)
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
	bp = Fn5825(m, 25305353, 28484276, 0)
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
	Fn5826(m, 25311345, 28484280, float64(1), float64(0), 0)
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
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[73]))))
	if W == 0 {
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[74]))))
	C = bf + 27767520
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
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	I = bP
	J = v
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5089(m, I, 25350614, J)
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
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[73]))))
	if aH == 0 {
		goto d
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[74]))))
	K = b7 + 27767520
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
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, d, h, c, F, v, aa, ao, ap, aq, ar, as, bk, bl, bm int32
	var bn, bo, bp, bq, i, br, bs, at, au, bt, ab, w, f, bu, bv, bw int32
	var G, H, I, bx, av, ac, by, bz, y, bA, ad, aw, bB, J, j, bC int32
	var bD, ax, ay, bE, az, bF, aA, aB, ae, K, bG, aC, bH, aD, bI, x int32
	var bJ, aE, af, aF, L, N, bK, bL, bM, O, bN, bO, aG, aH, aI, aJ int32
	var bP, bQ, aK, bR, P, z, A, B, bS, Q, bT, aL, bU, bV, C, bW int32
	var ag, aM, bX, bY, R, S, s, T, bZ, aN, b0, b1, t, b2, ah, D int32
	var U, b3, b4, b5, aO, V, W, ai, b6, X, b7, aP, b8, b9, E, ca int32
	var aj, ak, aQ, aR, aS, aT, aU, aV, aW, aX, cb, aY, cc, Y, al, aZ int32
	var am, cd, a0, ce, cf, Z, cg, a1, a2, a3, ch, an, ci, k, l, n int32
	var o, p, q, r, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto c
	}
	d = l0
	h = l1
	c = l2
	F = l3
	v = l4
	aa = l5
	ao = u
	ap = u
	aq = u
	ar = u
	as = u
d:
	bk = m.G1
	if bk == 2 {
		goto e
	}
	i = u
f:
	br = m.G1
	if br == 0 {
		goto g
	}
	ab = ao
	w = aq
	f = ar
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	G = ab
	H = ap
	I = as
j:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(i == av) != 0 {
		goto k
	}
	y = G
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	J = y
	j = I
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	ae = J
	K = H
p:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	x = K
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	L = ae
	N = x
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	O = L
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	aG = O
x:
	aH = aG
	aI = N
	aJ = w
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	P = v
	z = aH
	A = aI
	B = aJ
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	Q = P
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	C = z
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	R = Q
	S = C
	s = A
	T = B
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	t = S
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	D = R
	U = T
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	b5 = m.G1
	if b5 == 0 {
		aU = D
		aV = t
		aW = s
		aX = U
		goto N
	}
	aO = D
	V = t
	W = s
	ai = U
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	X = aO
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 6) != 0 {
		goto R
	}
	E = W
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	aR = X
	aS = V
	aT = ai
U:
	aU = aR
	aV = aS
	aW = E
	aX = aT
N:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	Y = c
	al = aU
	aZ = aV
	am = aW
W:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 7) != 0 {
		goto X
	}
	Z = Y
Y:
	cg = m.G1
	if cg == 0 {
		goto Z
	}
aa:
	an = am
b:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a9
	h = bj
	c = ba
	F = bb
	v = bc
	aa = bd
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	goto d
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 44
	m.StepsLeft = b
	return 0
e:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto f
g:
	bs = m.G0
	at = bs + -64
	m.G0 = at
	au = c + 24
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	ab = bt
	w = au
	f = at
	goto h
i:
	if ab != 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(c+20)))
		bw = *(*int32)(unsafe.Add(a, uint32(c)))
		G = bw >> 15
		H = 0
		I = bv
		goto j
	}
	an = 1
	goto b
k:
	ac = 0
	m.StepsLeft = b - 1
	by = Fn6800(m, d, G, I, 18, ac, ac)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = c
		l = v
		n = G
		o = H
		p = w
		q = I
		r = ac
		goto a
	}
	y = by
	goto l
m:
	ad = h + 12
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = y
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bB
	j = ad
	goto n
o:
	if J != 0 {
		L = J
		N = H
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ax = bD - -64
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		goto ac
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = bE + 36
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	aB = bF
ad:
	ae = aA
	K = aB
	goto p
ac:
	aA = ax
	aB = ay
	goto ad
q:
	aC = 0
	m.StepsLeft = b - 1
	bH = Fn6800(m, d, K, -1, 14, aC, aC)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bI = m.G1
	if bI == aD {
		k = c
		l = v
		n = ae
		o = K
		p = w
		q = j
		r = aD
		goto a
	}
	x = bH
	goto r
s:
	aE = h + 12
	af = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = af
	*(*int32)(unsafe.Add(a, uint32(aE))) = x
	aF = af + 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aH = aF
	aI = x
	aJ = af
	goto y
u:
	m.StepsLeft = b - 1
	bL = Fn6810(m, d, h, L, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = c
		l = v
		n = L
		o = N
		p = w
		q = j
		r = 2
		goto a
	}
	O = bL
	goto v
w:
	bO = base.B2i32(O == 0)
	if O == 0 {
		an = N
		goto b
	}
	aG = bO
	goto x
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = c + 20
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = base.B2i32(v == 0)
	z = bR
	A = bQ >> 15
	B = aK
	goto A
B:
	if P != 0 {
		aO = P
		V = z
		W = A
		ai = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 5
	Q = f + 32
	goto C
D:
	aL = 1
	m.StepsLeft = b - 1
	bU = Fn6803(m, d, A, z, 56, aL, Q)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aL {
		k = c
		l = Q
		n = z
		o = A
		p = B
		q = j
		r = 3
		goto a
	}
	C = bU
	goto E
F:
	ag = h + 12
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = C
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 5
	R = bY >> 15
	S = bX
	s = ag
	T = f + 16
	goto G
H:
	aN = 1
	m.StepsLeft = b - 1
	b0 = Fn6803(m, d, R, S, 64, aN, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aN {
		k = c
		l = R
		n = S
		o = s
		p = T
		q = j
		r = 4
		goto a
	}
	t = b0
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = t
	D = aa + 3
	U = ah
	goto K
L:
	m.StepsLeft = b - 1
	Fn7033(m, d, h, c, D)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = c
		l = D
		n = t
		o = s
		p = U
		q = j
		r = 5
		goto a
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 5
	X = f + 48
	goto Q
R:
	aP = 1
	m.StepsLeft = b - 1
	b8 = Fn6803(m, d, W, V, 64, aP, X)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aP {
		k = c
		l = X
		n = V
		o = W
		p = ai
		q = j
		r = 6
		goto a
	}
	E = b8
	goto S
T:
	aj = h + 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	aQ = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = E
	aR = aQ
	aS = aj
	aT = ak
	goto U
V:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	Y = cc
	al = aY >> 15
	aZ = aY
	am = 1
	goto W
X:
	a0 = 1
	m.StepsLeft = b - 1
	ce = Fn6803(m, d, al, Y, 15, a0, f)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == a0 {
		k = Y
		l = al
		n = aZ
		o = am
		p = aX
		q = j
		r = 7
		goto a
	}
	Z = ce
	goto Y
Z:
	a1 = h + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = Z
	a3 = F + 28
	ch = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ch + 1
	goto aa
ab:
	m.G0 = f - -64
	m.StepsLeft = b
	return an
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cy, cz, cA, cB, cC, i, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var d, e, l, be, bf, bg, H, C, x, cM, cN, cO, cP, cQ, cR, cS int32
	var j, cT, bh, bi, bj, bk, I, y, J, ay, bl, cU, K, W, cV, az int32
	var cW, bm, bn, X, aA, aB, bo, bp, bq, cX, br, bs, aC, bt, bu, bv int32
	var bw, bx, aD, aE, aF, aG, aH, cY, L, N, c, O, P, cZ, by, c0 int32
	var bz, c1, c2, c3, c4, c5, c6, c7, Y, c8, c9, da, db, dc, dd, de int32
	var df, bA, bB, dg, dh, bC, di, dj, dk, dl, dm, dn, bD, do, dp, dq int32
	var dr, ds, bE, dt, aI, du, aJ, dv, bF, dw, dx, dy, dz, dA, bG, dB int32
	var dC, Z, bH, dD, dE, dF, dG, dH, dI, dJ, bI, dK, dL, aK, dM, bJ int32
	var dN, dO, bK, dP, dQ, dR, dS, dT, dU, dV, bL, dW, dX, dY, bM, bN int32
	var dZ, bO, g, d0, aa, d1, bP, z, A, bQ, B, bR, d2, Q, bS, bT int32
	var R, S, ab, d3, ac, bU, bV, bW, bX, bY, aL, aM, bZ, b0, b1, b2 int32
	var b3, aN, b4, b5, d4, b6, b7, b8, b9, ca, cb, cc, D, T, aO, d5 int32
	var d6, d7, ad, d8, d9, ea, eb, ae, cd, ce, cf, af, ag, ah, ai, aj int32
	var ec, ed, U, ee, cg, ef, E, eg, eh, ei, ej, ek, F, el, em, en int32
	var eo, ep, eq, f, ch, ci, ak, aP, al, er, es, et, eu, ev, ew, ex int32
	var aQ, ey, aR, ez, cj, ck, am, aS, eA, aT, aU, aV, cl, eB, V, an int32
	var ao, ap, aq, eC, cm, eD, eE, aW, eF, aX, aY, aZ, a0, a1, eG, eH int32
	var cn, eI, co, ar, eJ, cp, cq, cr, cs, ct, cu, eK, eL, eM, eN, eO int32
	var eP, G, eQ, eR, eS, cv, eT, a2, eU, eV, eW, cw, cx, eX, a3, as int32
	var at, au, av, aw, eY, eZ, ax, e0, e1, e2, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, e3, e4, bd, e5, e6, e7, n, o, p, q, r, s, t int32
	var u, v, w, e8, e9, fa, fb, fc, fd, k, fe, ff, fg int32
	_ = d9
	h = 0
	cy = m.G1
	if cy == 2 {
		goto k
	}
	d = l0
	e = l1
	l = l2
	be = h
	bf = h
	bg = h
	H = h
	C = h
	x = h
l:
	cM = m.G1
	if cM == 2 {
		goto m
	}
	j = h
n:
	cT = m.G1
	if cT == 0 {
		goto o
	}
	I = h
	y = be
	J = bf
	ay = bg
	bl = h
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	L = l
	N = y
	c = J
	O = ay
	P = H
r:
	cZ = m.G1
	if L != 0 {
		goto s
	}
	by = 1
t:
	if by != 0 {
		goto u
	}
	aJ = C
v:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	bO = aJ
x:
	g = bO
y:
	d0 = m.G1
	if d0 != 0 {
		goto z
	}
	aa = base.B2i32(c <= 0)
A:
	d1 = m.G1
	if d1 == 0 {
		goto B
	}
	bP = aa
	z = x
C:
	A = bP
	bQ = N
	B = O
	bR = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	D = bQ
	T = B
	aO = bR
F:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	ad = aO
H:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	ce = A
	cf = ad
L:
	af = ce
	ag = D
	ah = T
	ai = cf
	aj = z
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	U = d
O:
	ee = m.G1
	if U != 0 {
		goto P
	}
	cg = 1
Q:
	if cg != 0 {
		goto R
	}
	cx = U
S:
	eX = m.G1
	if eX == 0 {
		goto T
	}
	a3 = cx
	as = af
	at = ag
	au = ah
	av = ai
	aw = aj
c:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	ax = a3
V:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	e2 = m.G1
	if e2 == 0 {
		goto Y
	}
	a4 = ax
	a5 = e
	a6 = as
	a7 = at
	a8 = c
	a9 = au
	ba = av
	bb = g
	bc = aw
d:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	bd = a4
aa:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 7) != 0 {
		goto ab
	}
ac:
	e7 = m.G1
	if e7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 36
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = cD
	e = cL
	l = cE
	be = cF
	bf = cG
	bg = cH
	H = cI
	C = cJ
	x = cK
	goto l
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = w
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 36
	m.StepsLeft = b
	return 0
m:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	j = cS
	goto n
o:
	bh = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = bi + l
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	I = bk
	y = bh
	J = bj
	ay = bk & 1
	bl = bi
	goto p
q:
	if ay == 0 {
		goto ae
	}
	az = l + 1
	cW = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(cW) < uint32(az) {
		a4 = d
		a5 = e
		a6 = l
		a7 = y
		a8 = J
		a9 = az
		ba = H
		bb = C
		bc = x
		goto d
	}
	aE = y
	aF = int32(uint32(I) >> 1)
	aG = az
	aH = H
e:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	L = base.B2i32(0 <= cY)
	N = aE
	c = aF
	O = aG
	P = aH
	goto r
af:
	bm = K - 1
	bn = 3
	X = bm & bn
	if uint32(K-2) < uint32(bn) {
		goto ag
	}
	aA = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA + 4
	if bm&-4 != aB {
		aA = aB
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aB+J-3)))
	bp = 16711935
	bq = base.I32_rotr(bo&bp, int32(8)) | base.I32_rotr(bo, int32(24))&bp
	cX = base.B2i32(X == 0)
	if X == 0 {
		aE = X
		aF = bq
		aG = W
		aH = cX
		goto e
	}
	br = bq
	bs = aA + 5
ai:
	aC = bl + (bs + l)
	bt = X
	bu = br
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bw = bv | bu<<8
	bx = 1
	aD = bt - bx
	if aD != 0 {
		aC = aC + bx
		bt = aD
		bu = bw
		goto aj
	}
	aE = aD
	aF = bw
	aG = W
	aH = bv
	goto e
ae:
	if I != 0 {
		goto ak
	}
	K = 9
al:
	W = K + l
	cV = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(W) <= uint32(cV) {
		goto af
	}
	a4 = d
	a5 = e
	a6 = l
	a7 = y
	a8 = J
	a9 = W
	ba = H
	bb = C
	bc = x
	goto d
ak:
	K = base.I32_ctz(I) + 1
	goto al
ag:
	br = int32(uint32(I) >> (uint(K) % 32))
	bs = 1
	goto ai
s:
	by = cZ
	goto t
u:
	c0 = m.G1
	bz = 0
	if base.B2i32(c0 == bz)|base.B2i32(j == bz) != 0 {
		goto am
	}
	aI = C
an:
	du = m.G1
	if du == 0 {
		g = aI
		goto y
	}
	aJ = aI
	goto v
am:
	c1 = m.G1
	if c1 == 2 {
		goto ao
	}
	Y = c
ap:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aq
	}
	bA = 0
ar:
	if base.B2i32(c8 == 0)|base.B2i32(bA == 0) != 0 {
		goto as
	}
	bC = Y
at:
	di = m.G1
	if di == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		n = d
		o = e
		p = L
		q = N
		r = c
		s = O
		t = P
		u = C
		v = x
		w = 0
		goto a
	}
	aI = bE
	goto an
ao:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	Y = c7
	goto ap
av:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bB
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bD
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = Y
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bD
	bE = 0
	goto f
aq:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bA = df
	goto ar
as:
	bB = 0
	m.StepsLeft = b - 1
	dg = Fn4016(m, bB, Y)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto av
	}
	bC = dg
	goto at
au:
	bE = bC
	goto f
w:
	bF = 0
	dw = m.G1
	if dw == 2 {
		goto aw
	}
	Z = c
	bH = bF
ax:
	dD = m.G1
	if dD == 2 {
		goto ay
	}
	bI = bF
az:
	dK = m.G1
	if dK == 0 {
		goto aA
	}
	aK = bH
aB:
	dM = m.G1
	bJ = 0
	if base.B2i32(dM == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aC
	}
	bK = Z
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bN = 1
	dZ = m.G1
	if dZ == bN {
		n = d
		o = e
		p = L
		q = N
		r = c
		s = O
		t = P
		u = aJ
		v = x
		w = bN
		goto a
	}
	bO = bM
	goto x
aw:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Z = dB
	bH = dC
	goto ax
aF:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Z
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aK
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bM = 0
	goto g
ay:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bI = dJ
	goto az
aA:
	dL = *(*int32)(unsafe.Add(a, _consts[60]))
	aK = dL
	goto aB
aC:
	m.StepsLeft = b - 1
	dN = Fn4016(m, aK, Z)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aF
	}
	bK = dN
	goto aD
aE:
	bM = bK
	goto g
z:
	aa = L
	goto A
B:
	if aa != 0 {
		af = aa
		ag = N
		ah = O
		ai = P
		aj = x
		goto M
	}
	bP = 0
	z = d - -64
	goto C
E:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = bS + B
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if R&1 == 0 {
		goto aG
	}
	ac = B + 1
	bU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bV = base.B2i32(uint32(bU) < uint32(ac))
	if uint32(bU) < uint32(ac) {
		a3 = d
		as = A
		at = Q
		au = ac
		av = bV
		aw = z
		goto c
	}
	ca = int32(uint32(R) >> 1)
	cb = ac
	cc = bV
aH:
	D = ca
	T = cb
	aO = cc
	goto F
aI:
	bW = S - 1
	bX = 3
	bY = bW & bX
	if uint32(S-2) < uint32(bX) {
		goto aJ
	}
	aL = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aL + 4
	if aM != bW&-4 {
		aL = aM
		goto aK
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM+bT-3)))
	b0 = 16711935
	b1 = base.I32_rotr(bZ&b0, int32(8)) | base.I32_rotr(bZ, int32(24))&b0
	if bY == 0 {
		b9 = b1
		goto aL
	}
	b2 = b1
	b3 = aL + 5
aM:
	aN = bS + (b3 + B)
	b4 = b2
	b5 = bY
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	b6 = d4 | b4<<8
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		aN = aN + b7
		b4 = b6
		b5 = b8
		goto aN
	}
	b9 = b6
aL:
	ca = b9
	cb = ab
	cc = ab
	goto aH
aG:
	if R != 0 {
		goto aO
	}
	S = 9
aP:
	ab = S + B
	d3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(ab) <= uint32(d3) {
		goto aI
	}
	a3 = d
	as = A
	at = Q
	au = B
	av = ab
	aw = z
	goto c
aO:
	S = base.I32_ctz(R) + 1
	goto aP
aJ:
	b2 = int32(uint32(R) >> (uint(S) % 32))
	b3 = 1
	goto aM
G:
	m.StepsLeft = b - 1
	d6 = Fn6830(m, d, D)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		n = d
		o = e
		p = A
		q = D
		r = c
		s = T
		t = aO
		u = g
		v = z
		w = 2
		goto a
	}
	ad = d6
	goto H
I:
	m.StepsLeft = b - 1
	d9 = Fn4036(m, g, ad)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = d
		o = e
		p = A
		q = D
		r = c
		s = T
		t = ad
		u = g
		v = z
		w = 3
		goto a
	}
	goto J
K:
	ae = A + 1
	cd = base.B2i32(c != ae)
	if c != ae {
		A = ae
		bQ = D
		B = T
		bR = cd
		goto D
	}
	ce = ae
	cf = cd
	goto L
N:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = base.B2i32(ed&64 == 0)
	goto O
P:
	cg = ee
	goto Q
R:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 4) != 0 {
		goto aQ
	}
	a2 = U
aR:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 5) != 0 {
		goto aS
	}
	cw = a2
aT:
	cx = cw
	goto S
aQ:
	E = 0
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	f = g
	ch = E
	ci = E
	ak = E
	aP = E
	al = E
aV:
	er = m.G1
	if er == 2 {
		goto aW
	}
	aQ = E
aX:
	ey = m.G1
	if ey != 0 {
		goto aY
	}
	aR = base.B2i32(f == 0)
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	am = aR
	aS = ci
a1:
	eA = m.G1
	if eA == 0 {
		goto a2
	}
	V = am
	an = aS
	ao = ak
	ap = aP
	aq = al
a3:
	eC = m.G1
	cm = 0
	if base.B2i32(eC == cm)|base.B2i32(aQ == cm) != 0 {
		goto a4
	}
	aW = an
a5:
	eF = m.G1
	if eF == 0 {
		goto a6
	}
a7:
	aX = V
	aY = aW
	aZ = ao
	a0 = ap
	a1 = aq
h:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aQ == 1) != 0 {
		goto a8
	}
	co = f
a9:
	ar = co
b:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		n = U
		o = e
		p = af
		q = ag
		r = c
		s = ah
		t = ai
		u = g
		v = aj
		w = 4
		goto a
	}
	a2 = cv
	goto aR
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 24
	ek = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	em = *(*int32)(unsafe.Add(a, uint32(F)+12))
	en = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = el
	ch = eq
	ci = ep
	ak = em
	aP = en
	al = eo
	goto aV
j:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = cu
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ct
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	cv = 0
	goto i
aW:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aQ = ex
	goto aX
aY:
	aR = ch
	goto aZ
a0:
	if aR != 0 {
		ar = f
		goto b
	}
	if f&3 != 0 {
		ar = f
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = cj & 2048
	if ck != 0 {
		ar = f
		goto b
	}
	am = cj & 16789504
	aS = ck
	goto a1
a2:
	if am != 0 {
		aX = am
		aY = aS
		aZ = ak
		a0 = aP
		a1 = al
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = f + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= aT {
		aX = aT
		aY = aV
		aZ = ak
		a0 = aU
		a1 = al
		goto h
	}
	cl = f + 20
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	V = aT
	an = aV
	ao = eB
	ap = aU
	aq = cl
	goto a3
a4:
	m.StepsLeft = b - 1
	eD = Fn5851(m, ao, V, 4, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		cp = V
		cq = an
		cr = ao
		cs = ap
		ct = aq
		cu = 0
		goto j
	}
	aW = eD
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ap))) = V
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn7669(m, f)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eI = m.G1
	if eI == cn {
		cp = aX
		cq = aY
		cr = aZ
		cs = a0
		ct = a1
		cu = cn
		goto j
	}
	co = eH
	goto a9
ba:
	cv = ar
	goto i
aS:
	m.StepsLeft = b - 1
	eV = Fn8430(m, g)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		n = a2
		o = e
		p = af
		q = ag
		r = c
		s = ah
		t = ai
		u = g
		v = aj
		w = 5
		goto a
	}
	cw = eV
	goto aT
T:
	m.StepsLeft = b
	return g
U:
	eZ = *(*int32)(unsafe.Add(a, _consts[24]))
	ax = eZ
	goto V
W:
	m.StepsLeft = b - 1
	Fn5089(m, ax, 25279742, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		n = ax
		o = e
		p = as
		q = at
		r = c
		s = au
		t = av
		u = g
		v = aw
		w = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	e4 = *(*int32)(unsafe.Add(a, _consts[24]))
	bd = e4
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5089(m, bd, 25279742, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		n = bd
		o = a5
		p = a6
		q = a7
		r = a8
		s = a9
		t = ba
		u = bb
		v = bc
		w = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i8 = Fn7689(m, z, 5, 25251004, 3377)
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
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	b9 = 25300364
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
	jH = Fn9471(m, as, a7, 3555, C)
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
	jX = Fn9471(m, ax, bg, 3555, aw)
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
	ke = Fn9471(m, aF, bp, 3555, aE)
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
	ku = Fn9471(m, bB, bA, 3555, bz)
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
	Fn5119(m, 25281253, h8)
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
	kT = Fn5133(m, aK)
	a = m.M
	b = m.StepsLeft
	di = kT
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn5132(m, aK, di, dg)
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
	Fn5119(m, 25281253, ih)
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
	lu = Fn5133(m, aL)
	a = m.M
	b = m.StepsLeft
	dv = lu
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5132(m, aL, dv, dt)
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
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = 25384697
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
	dp = *(*int32)(unsafe.Add(a, _consts[49]))
	aH = dp
	goto aN
aO:
	bn = 0
	m.StepsLeft = b - 1
	dr = Fn9575(m, aH, O, aG, bn)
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
	by = P<<3 + 27866368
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
	dK = Fn9589(m, c, 25165944, aJ)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[23]))
	R = d3
	goto aZ
a0:
	bE = 0
	m.StepsLeft = b - 1
	Fn5089(m, R, 25235598, bE)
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
	d8 = Fn12748(m, F)
	a = m.M
	b = m.StepsLeft
	aP = d8
	goto a5
a6:
	m.StepsLeft = b - 1
	ea = Fn9589(m, S, F, aP)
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
	er = Fn9589(m, c, 27866356, 4)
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
	eu = Fn9589(m, c, 25379642, bV)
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
	b6 = ad<<3 + 27866368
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
	eC = Fn9589(m, c, 25165944, b9)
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
	eV = *(*int32)(unsafe.Add(a, _consts[23]))
	af = eV
	goto bg
bh:
	cd = 0
	m.StepsLeft = b - 1
	Fn5089(m, af, 25235598, cd)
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
	e0 = Fn12748(m, H)
	a = m.M
	b = m.StepsLeft
	aY = e0
	goto bm
bn:
	m.StepsLeft = b - 1
	e2 = Fn9589(m, ag, H, aY)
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
	fj = Fn9589(m, c, 27866356, 4)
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
	a2 = 25397223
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
	fG = Fn9428(m, a1, a2, L)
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
	fY = Fn6401(m, cC, au, as)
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
	gn = *(*int32)(unsafe.Add(a, _consts[76]))
	bc = gn
	bd = aw + 12
	be = aw
	goto bF
bG:
	cI = 1
	m.StepsLeft = b - 1
	gq = Fn11024(m, ba, bc, cI, bd)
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
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aQ, aR, aS, aT, aU, q, aV, aW, aX, aY, aZ, a0, g, b, h int32
	var i, V, o, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, r, ba, bb int32
	var W, x, X, Y, bc, Z, bd, be, P, bf, aa, bg, bh, B, bi, bj int32
	var ab, bk, e, bl, ac, ad, ae, bm, af, bn, ag, ah, ai, aj, ak, Q int32
	var bo, s, j, al, bp, am, bq, br, an, bs, t, C, D, bt, bu, bv int32
	var d, bw, ao, ap, aq, ar, as, at, R, au, av, bx, by, aw, ax, ay int32
	var bz, az, bA, aA, aB, aC, bB, E, k, F, aD, G, bC, aE, bD, l int32
	var bE, aF, bF, aG, S, aH, bG, bH, T, bI, aI, bJ, aJ, U, aK, p int32
	var u, n, y, z, bK, bL, H, bM, bN, bO, f, bP, aL, aM, bQ, bR int32
	var I, J, K, L, N, O, bS, bT, bU, bV, bW, bX, v, bY, bZ, b0 int32
	var aN, b1, b2, aO, b3, b4, b5, b6, b7, b8, aP, b9, ca int64
	A = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	g = l0
	b = l1
	h = l2
	i = l3
	V = A
	o = A
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	w = A
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	r = V
k:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto l
	}
	switch r {
	case 0:
		E = g
		k = h
		F = i
		aD = r
		G = o
		goto c
	case 1:
		s = g
		j = h
		al = r
		goto d
	default:
		p = g
		u = h
		n = i
		y = r
		z = o
	case 3:
		goto m
	}
a:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	H = y
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(w == 3) != 0 {
		goto p
	}
	f = H
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = aV
	b = a0
	h = aW
	i = aX
	V = aY
	o = aZ
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = c
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	w = a7
	goto i
j:
	if h != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(b)))
		r = int32(uint32(a9)>>8)&127 - 76
		goto k
	}
	m.StepsLeft = c
	return b
c:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	p = E
	u = k
	n = F
	y = aD
	z = G
	goto a
d:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	t = i
	C = al
	D = o
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	d = C
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	E = s
	k = j
	F = t
	aD = d
	G = D
	goto c
e:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	s = aj
	j = ak
	al = Q
	goto d
l:
	x = r
	X = A
z:
	if X != 0 {
		goto A
	}
	Y = 1
B:
	if Y != 0 {
		goto C
	}
	aa = x
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	B = aa
F:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
	e = B
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	ah = g
	ai = h
J:
	aj = ah
	ak = ai
	Q = e
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = W
	X = base.B2i32(W == 0)
	goto z
A:
	Y = ba
	goto B
C:
	bc = m.G1
	Z = 0
	if base.B2i32(bc == Z)|base.B2i32(w == Z) != 0 {
		goto K
	}
	P = x
L:
	bf = m.G1
	if bf == 0 {
		aj = g
		ak = h
		Q = P
		goto e
	}
	aa = P
	goto D
K:
	m.StepsLeft = c - 1
	bd = Fn8008(m, g, x, h, i)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		I = g
		J = h
		K = i
		L = x
		N = o
		O = 0
		goto b
	}
	P = bd
	goto L
E:
	bh = *(*int32)(unsafe.Add(a, uint32(g+204)))
	B = bh
	goto F
G:
	m.StepsLeft = c - 1
	bj = Fn7433(m, B, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	ab = 1
	bk = m.G1
	if bk == ab {
		I = g
		J = h
		K = i
		L = B
		N = o
		O = ab
		goto b
	}
	e = bj
	goto H
I:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aN
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b2
	ac = g + 208
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ad
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bm << 15
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | bn&32767
	ag = e + 28
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	ah = ag
	ai = af
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Q
	m.StepsLeft = c
	return b
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = base.B2i32(am&32512 != 11008)
	if am&32512 != 11008 {
		p = s
		u = j
		n = i
		y = bq
		z = o
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(s+204)))
	an = b + 28
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	t = bs
	C = br
	D = an
	goto u
v:
	m.StepsLeft = c - 1
	bu = Fn7433(m, C, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		I = s
		J = j
		K = t
		L = C
		N = D
		O = 2
		goto b
	}
	d = bu
	goto w
x:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aO
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	ao = 12
	ap = d + ao
	b3 = *(*int64)(unsafe.Add(a, uint32(t+ao)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b3
	aq = 4
	ar = t + aq
	b4 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = b4
	as = s + 208
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at + R
	au = 32
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = t
	*(*int32)(unsafe.Add(a, uint32(d+20))) = at
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&32767 | by<<15
	aw = 28
	ax = d + aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	ay = j + aw
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + R
	az = *(*int32)(unsafe.Add(a, uint32(j+au)))
	if az != 0 {
		goto M
	}
	aA = j
N:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	aB = 12
	aC = j + aB
	b5 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b5
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	b6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b+aB))) = b6
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB&-32513 | 19456
	m.StepsLeft = c
	return b
M:
	bA = *(*int32)(unsafe.Add(a, uint32(az+28)))
	aA = bA
	goto N
s:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = base.B2i32(aE&32512 != 11008)
	if aE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = bD
		z = G
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = l
		z = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if aF != 0 {
		goto O
	}
	aG = l
P:
	S = 28
	aH = l + S
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	bH = *(*int32)(unsafe.Add(a, uint32(k+S)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + bH
	T = 32
	*(*int32)(unsafe.Add(a, uint32(aG+T))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l+T)))
	aI = *(*int32)(unsafe.Add(a, uint32(k+T)))
	if aI != 0 {
		goto Q
	}
	aJ = k
R:
	*(*int32)(unsafe.Add(a, uint32(bI+S))) = aJ
	U = 12
	aK = k + U
	b7 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l+U))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	b8 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(b+U))) = b8
	m.StepsLeft = c
	return b
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = bF
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	aJ = bJ
	goto R
n:
	bL = *(*int32)(unsafe.Add(a, uint32(p+204)))
	H = bL
	goto o
p:
	m.StepsLeft = c - 1
	bN = Fn7433(m, H, 76, 32, 4)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		I = p
		J = u
		K = n
		L = H
		N = z
		O = 3
		goto b
	}
	f = bN
	goto q
r:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aP
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aP
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 19456
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ca
	*(*int32)(unsafe.Add(a, uint32(f+28))) = u
	*(*int32)(unsafe.Add(a, uint32(f+24))) = b
	aL = p + 208
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ&32767 | bR<<15
	m.StepsLeft = c
	return f
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cp = *(*int32)(unsafe.Add(a, _consts[77]))
	X = c + e
	Y = cp
	Z = E + 12
	goto v
w:
	m.StepsLeft = b - 1
	cr = Fn9561(m, c, X, Y, Z)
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
	cw = Fn10010(m, c, e, x, az)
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
	cQ = Fn10016(m, ab, aB, aC, bd)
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
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[78]))))
	if 3 <= uint32(e) {
		goto as
	}
	bg = 2
at:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[78]))))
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
	S = int32(*(*int16)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[79]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[80]))))
	aE = base.B2i32(y != bh)
	if y != bh {
		G = c
		H = S + 27866888
		I = aE
		J = y
		goto c
	}
	bi = S + 27866889
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[81]))))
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
	aH = S + 27866890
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
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[78]))))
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
	dh = Fn6824(m, h, dg)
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
	de = Fn8003(m, f, h, 0)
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
	ds = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(ds) <= uint32(T) {
		aW = al
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[83]))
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
	dC = Fn7433(m, an, 101, 28, bE)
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
	dI = Fn7818(m, d, U)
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
	d9 = Fn7907(m, ap, a1, aq, z)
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
	ew = Fn7433(m, au, 108, 24, 4)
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
	eC = Fn7836(m, f, a3, as)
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
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, b, e, s, O, aS, ag, ah, aT, ai, aj, ak, cg, ch, ci int32
	var cj, ck, cl, cm, o, cn, co, aU, cp, P, i, cq, aV, al, aW, aX int32
	var cr, am, aY, aZ, an, ao, ap, aq, ar, as, at, cs, a0, ct, a1, a2 int32
	var au, a3, Q, av, t, cu, aw, cv, a4, a5, p, R, q, cw, a6, a7 int32
	var cx, cy, a8, cz, ax, a9, ba, bb, cA, bc, bd, be, bf, ay, u, G int32
	var H, cB, bg, bh, az, cC, bi, cD, cE, S, bj, bk, bl, T, bm, cF int32
	var bn, cG, U, I, aA, J, K, cH, V, cI, bo, cJ, cK, h, cL, aB int32
	var cM, cN, W, cO, bp, bq, cP, cQ, cR, br, cS, bs, bt, bu, v, bv int32
	var r, bw, aC, aD, cT, bx, w, X, cU, by, cV, n, cW, cX, cY, cZ int32
	var c0, j, c1, c2, c3, c4, c5, c6, c7, c8, c9, f, L, aE, Y, aF int32
	var bz, bA, bB, aG, da, db, dc, dd, de, df, dg, aH, dh, di, bC, dj int32
	var dk, dl, bD, bE, dm, dn, Z, aa, aI, aJ, do, bF, dp, dq, bG, dr int32
	var bH, ds, dt, bI, du, dv, dw, ab, aK, aL, aM, dx, dy, bJ, dz, bK int32
	var dA, bL, bM, bN, bO, bP, dB, dC, dD, dE, dF, dG, k, dH, dI, dJ int32
	var dK, dL, dM, bQ, bR, dN, N, x, ac, ad, dO, dP, dQ, dR, dS, dT int32
	var aN, dU, dV, dW, ae, aO, aP, dX, dY, dZ, d0, d1, d2, d3, d4, bS int32
	var bT, d5, d6, bU, d7, d8, d9, ea, eb, ec, ed, aQ, ee, ef, eg, bV int32
	var eh, af, ei, bW, bX, bY, aR, bZ, ej, ek, el, em, en, eo, y, z int32
	var A, B, C, D, E, F, ep, eq, er, es, et, eu, g, ev, ew, ex int32
	l = 0
	b0 = m.G1
	if b0 == 2 {
		goto h
	}
	b = l0
	e = l1
	s = l2
	O = l3
	aS = l
	ag = l
	ah = l
	aT = l
	ai = l
	aj = l
	ak = l
i:
	cg = m.G1
	if cg == 2 {
		goto j
	}
	o = l
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	P = aS
	i = aT
m:
	cq = m.G1
	if cq == 0 {
		goto n
	}
	an = O
	ao = P
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
o:
	cs = m.G1
	a0 = 0
	if base.B2i32(cs == a0)|base.B2i32(o == a0) != 0 {
		goto p
	}
q:
	a1 = an
	a2 = ao
	au = ap
	a3 = aq
	Q = ar
	av = as
	t = at
r:
	cu = m.G1
	if cu != 0 {
		goto s
	}
	aw = base.B2i32(uint32(s) <= uint32(e))
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	p = aw
	R = a2
	q = a3
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	ay = R
	u = au
	G = Q
	H = av
x:
	cB = m.G1
	if cB|ay == 0 {
		goto y
	}
	az = ay
z:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	bk = p
	bl = az
D:
	T = bk
	bm = bl
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	U = T
	I = bm
	aA = u
	J = G
	K = H
b:
	cH = m.G1
	if cH != 0 {
		goto G
	}
	V = 0
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	h = U
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
	W = I
L:
	cO = m.G1
	if cO == 0 {
		goto M
	}
	bt = W
	bu = q
N:
	v = h
	bv = bt
	r = V
	bw = bu
	aC = J
	aD = K
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	w = bv
	X = bw
Q:
	cU = m.G1
	if X != 0 {
		goto R
	}
	by = 1
S:
	if by != 0 {
		goto T
	}
U:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	N = X
	x = aC
	ac = aD
	ad = t
W:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
	af = ad
Y:
	ei = m.G1
	if ei == 0 {
		goto Z
	}
c:
	el = m.G1
	if el == 0 {
		goto aa
	}
d:
	eo = m.G1
	if eo == 0 {
		goto ab
	}
ac:
	m.StepsLeft = c
	return
h:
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
	b = b5
	e = cf
	s = b6
	O = b7
	aS = b8
	ag = b9
	ah = ca
	aT = cb
	ai = cc
	aj = cd
	ak = ce
	goto i
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = F
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 44
	m.StepsLeft = c
	return
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	o = cm
	goto k
l:
	co = m.G0
	aU = co - 32
	m.G0 = aU
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	P = base.B2i32(cp&1 == 0)
	i = aU
	goto m
n:
	if P != 0 {
		a1 = O
		a2 = P
		au = ag
		a3 = ah
		Q = ai
		av = aj
		t = ak
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	al = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+144)))
	aX = i + 16
	cr = *(*int32)(unsafe.Add(a, uint32(b+44)))
	am = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aY = cr - am
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am - al
	aZ = al - aV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	an = aZ
	ao = aV
	ap = al
	aq = aW
	ar = aX
	as = am
	at = aY
	goto o
p:
	m.StepsLeft = c - 1
	Fn7822(m, b, 25402728, i)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		D = as
		E = at
		F = 0
		goto a
	}
	goto q
s:
	aw = a1
	goto t
u:
	if aw != 0 {
		goto d
	}
	a4 = b + 184
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	p = a5
	R = base.B2i32(a5 == 0)
	q = a4
	goto v
w:
	if R != 0 {
		U = p
		I = R
		aA = au
		J = Q
		K = av
		goto b
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a7 <= a6 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+a7-1))))
	cz = base.B2i32(a8 == 10)
	ax = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a9 = cz + ax
	if a8 == 10 {
		bc = a9
		bd = a6
		be = ax
		goto ae
	}
	ba = a9
	bb = ax
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bc = ba
	bd = cA
	be = bb
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(b+144)))
	ay = base.B2i32(bf != bc)
	u = bd
	G = be
	H = bf
	goto x
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ba = cx
	bb = Q
	goto af
y:
	bg = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bh = base.B2i32(u == e-bg)
	if u == e-bg {
		T = p
		bm = bh
		goto E
	}
	az = bh
	goto z
A:
	m.StepsLeft = c - 1
	Fn7826(m, b, 321, 7944)
	a = m.M
	c = m.StepsLeft
	bi = 1
	cD = m.G1
	if cD == bi {
		y = p
		z = az
		A = u
		B = q
		C = G
		D = H
		E = t
		F = bi
		goto a
	}
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bj = base.B2i32(S == 0)
	if S == 0 {
		U = S
		I = bj
		aA = u
		J = G
		K = H
		goto b
	}
	bk = S
	bl = bj
	goto D
F:
	bn = T + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = T
	bv = bn
	r = cG
	bw = q
	aC = G
	aD = H
	goto O
G:
	V = aA
	goto H
I:
	bo = 1
	m.StepsLeft = c - 1
	cJ = Fn5667(m, bo, 16)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == bo {
		y = U
		z = I
		A = V
		B = q
		C = J
		D = K
		E = t
		F = 2
		goto a
	}
	h = cJ
	goto J
K:
	aB = 1
	m.StepsLeft = c - 1
	cM = Fn5667(m, aB, aB)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == aB {
		y = h
		z = I
		A = V
		B = q
		C = J
		D = K
		E = t
		F = 3
		goto a
	}
	W = cM
	goto L
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	bq = *(*int32)(unsafe.Add(a, uint32(b+156)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bq != cP {
		goto ag
	}
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = cR
	br = b + 192
	cS = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bs = e - cS
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = br
	bu = bs
	goto N
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ != 1 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto aj
P:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	bx = s - e
	w = bx
	X = base.B2i32(r <= bx^2147483647)
	goto Q
R:
	by = cU
	goto S
T:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(o == 4) != 0 {
		goto ak
	}
al:
	dL = m.G1
	if dL == 0 {
		goto c
	}
	goto U
ak:
	n = 0
	cW = m.G1
	if cW == 2 {
		goto am
	}
	f = b
	L = n
	aE = 25252839
	Y = n
	aF = n
	bz = n
	bA = n
	bB = n
	aG = n
an:
	da = m.G1
	if da == 2 {
		goto ao
	}
	aH = n
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Z = L
	aa = bz
	aI = bA
	aJ = bB
ar:
	do = m.G1
	bF = 0
	if base.B2i32(do == bF)|base.B2i32(aH == bF) != 0 {
		goto as
	}
	bG = Z
at:
	dr = m.G1
	if dr == 0 {
		goto au
	}
	ab = f
	aK = bG
	aL = aF
	aM = aG
av:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aH == 1) != 0 {
		goto aw
	}
	bK = ab
ax:
	dA = m.G1
	if dA == 0 {
		goto ay
	}
e:
	dK = m.G1
	if dK == 1 {
		y = v
		z = w
		A = r
		B = X
		C = aC
		D = aD
		E = t
		F = 4
		goto a
	}
	goto al
am:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 36
	c0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = c1
	L = c9
	aE = c2
	Y = c3
	aF = c4
	bz = c5
	bA = c6
	bB = c7
	aG = c8
	goto an
f:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bP
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bO
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 36
	goto e
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aH = dg
	goto ap
aq:
	di = m.G0
	bC = di - 16
	m.G0 = bC
	if L != 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+40)))
	dl = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bD = dk - dl
	bE = f + 144
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	dn = *(*int32)(unsafe.Add(a, uint32(f+180)))
	Z = dn
	aa = bC
	aI = bD
	aJ = dm
	goto ar
az:
	dj = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bD = dj
	bE = L + 8
	goto aA
as:
	m.StepsLeft = c - 1
	dp = Fn6345(m, Z)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bL = f
		bM = Z
		bN = aF
		bO = aG
		bP = 0
		goto f
	}
	bG = dp
	goto at
au:
	bH = f + 240
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	dt = ds | 4096
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	bI = f + 260
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	dv = *(*int32)(unsafe.Add(a, uint32(f+152)))
	dw = *(*int32)(unsafe.Add(a, uint32(f+156)))
	ab = dw
	aK = bI
	aL = du
	aM = dv
	goto av
aw:
	m.StepsLeft = c - 1
	dy = Fn5088(m, aL, aM, aJ, aI, ab, aE, Y)
	a = m.M
	c = m.StepsLeft
	bJ = 1
	dz = m.G1
	if dz == bJ {
		bL = ab
		bM = aK
		bN = aL
		bO = aM
		bP = bJ
		goto f
	}
	bK = dy
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bK
	m.G0 = aa + 16
	goto e
V:
	bQ = w + r
	bR = v + 12
	dN = *(*int32)(unsafe.Add(a, uint32(bR)))
	N = bQ
	x = dN
	ac = bR
	ad = bQ + 1
	goto W
X:
	dP = m.G1
	if dP == 2 {
		goto aB
	}
	ae = x
	aO = ad
	aP = 1
aC:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto aD
	}
	bS = 0
aE:
	if base.B2i32(dX == 0)|base.B2i32(bS == 0) != 0 {
		goto aF
	}
	bU = ae
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eh = m.G1
	if eh == 1 {
		y = v
		z = w
		A = r
		B = N
		C = x
		D = ac
		E = ad
		F = 5
		goto a
	}
	af = bV
	goto Y
aB:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	dV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ae = dU
	aO = dV
	aP = dW
	goto aC
aI:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bT
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bV = 0
	goto g
aD:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bS = d4
	goto aE
aF:
	bT = 0
	m.StepsLeft = c - 1
	d5 = Fn5851(m, ae, aO, aP, bT)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aI
	}
	bU = d5
	goto aG
aH:
	bV = bU
	goto g
Z:
	bW = v + 8
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	*(*int32)(unsafe.Add(a, uint32(ac))) = af
	if w != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(N+ej))) = uint8(ek)
	goto c
aJ:
	bX = -1
	if uint32(r+x) < uint32(e) {
		goto aL
	}
	bY = e - x
aM:
	if uint32(e) < uint32(x) {
		goto aN
	}
	aR = bY
aO:
	if aR == -1 {
		goto aP
	}
	bZ = af + aR
aQ:
	base.MemoryCopy(m, r+af, bZ, w)
	goto aK
aL:
	bY = bX
	goto aM
aN:
	aR = bX
	goto aO
aP:
	bZ = e
	goto aQ
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	em = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+196))) = em
	en = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(b+200))) = s - en
	goto d
ab:
	m.G0 = i + 32
	goto ac
}
func Fn8074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, dr, ds, dt, du, dv, w, dw, dx, dy, dz, dA, dB, dC, h, c int32
	var d, bC, bD, bE, al, dD, dE, dF, dG, dH, dI, dJ, n, dK, dL, bF int32
	var dM, O, e, B, dN, x, aM, bG, dO, bH, P, bI, bJ, Q, dP, bK int32
	var R, bL, bM, S, dQ, aN, T, bN, bO, U, dR, bP, bQ, i, j, o int32
	var dS, am, aO, dT, bR, bS, bT, bU, aP, aQ, an, C, D, ao, bV, dU int32
	var bW, bX, aR, aS, aT, V, W, bY, bZ, b0, b1, aU, aV, b2, ap, b3 int32
	var dV, b4, X, b5, b6, Y, dW, b7, Z, b8, b9, aa, dX, aW, ab, ca int32
	var cb, ac, dY, cc, cd, k, l, p, dZ, aq, aX, d0, ce, cf, cg, ch int32
	var aY, aZ, ar, E, F, as, ci, d1, cj, ck, at, cl, cm, cn, a0, a1 int32
	var au, d2, co, d3, d4, ad, d5, cp, cq, a2, a3, cr, d6, a4, av, cs int32
	var d7, ct, cu, d8, d9, f, ea, eb, ec, a5, aw, cv, cw, cx, ax, a6 int32
	var cy, ed, ee, cz, a7, cA, ef, eg, a8, cB, ay, eh, ei, G, y, z int32
	var g, ej, az, ek, aA, el, em, en, eo, ep, ae, eq, er, es, et, eu int32
	var a9, aB, cC, ba, cD, ev, ew, ex, ey, ez, eA, eB, bb, eC, cE, bc int32
	var bd, be, eD, cF, eE, eF, H, eG, cG, eH, eI, cH, bf, eJ, cI, eK int32
	var eL, cJ, cK, cL, eM, eN, eO, eP, eQ, eR, af, eS, eT, eU, cM, cN int32
	var eV, bg, eW, cO, bh, eX, bi, eY, eZ, e0, e1, e2, cP, e3, e4, cQ int32
	var cR, e5, e6, e7, e8, e9, fa, fb, bj, fc, fd, bk, cS, aC, bl, fe int32
	var cT, ag, ff, fg, aD, fh, fi, cU, fj, cV, fk, cW, cX, fl, fm, fn int32
	var fo, fp, fq, cY, fr, fs, ft, cZ, fu, I, fv, c0, c1, c2, bm, J int32
	var ah, fw, aE, fx, fy, fz, fA, fB, ai, fC, fD, fE, fF, fG, bn, aF int32
	var c3, bo, c4, fH, fI, fJ, fK, fL, fM, fN, bp, fO, c5, bq, br, bs int32
	var fP, c6, fQ, fR, K, fS, c7, fT, fU, c8, bt, fV, c9, fW, fX, da int32
	var db, dc, fY, fZ, f0, f1, f2, f3, aj, f4, f5, f6, dd, f7, ak, f8 int32
	var de, f9, ga, gb, gc, gd, bu, ge, gf, gg, bv, bw, df, gh, gi, gj int32
	var gk, gl, gm, gn, dg, gp, gq, aG, aH, bx, gr, dh, di, gs, gt, dj int32
	var gu, gv, gw, gx, gy, gz, gA, by, gB, gC, gD, dk, gE, dl, gF, aI int32
	var gG, gH, gI, L, gJ, bz, gK, dm, gL, gM, aJ, aK, aL, gN, gO, gP int32
	var bA, dn, do, gQ, gR, gS, gT, gU, gV, gW, gX, bB, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, dp, g6, g7, g8, g9, ha, hb, hc, dq, hd, he, hf int32
	var hg, hh, hi, hj, q, r, s, t, u, v, hk, hl, hm, hn, ho, hp int32
	var A, hq, hr, hs int32
	N = 0
	dr = m.G1
	if dr == 2 {
		goto w
	}
	h = l0
	c = l1
	d = l2
	bC = N
	bD = N
	bE = N
	al = N
x:
	dD = m.G1
	if dD == 2 {
		goto y
	}
	n = N
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	O = bC
	e = bD
	B = bE
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	a0 = d
	a1 = O
	au = al
D:
	d2 = m.G1
	co = 0
	if base.B2i32(d2 == co)|base.B2i32(n == co) != 0 {
		goto E
	}
	ad = a1
F:
	d5 = m.G1
	if d5 == 0 {
		goto G
	}
	cq = a0
H:
	a2 = cq
	a3 = ad
	cr = au
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	a4 = a2
	av = a3
	cs = cr
K:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	G = c
	y = a4
	z = av
	g = cs
f:
	ej = m.G1
	if ej == 0 {
		goto M
	}
	az = G
N:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	bg = az
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	bh = bg
R:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	I = bh
T:
	fv = m.G1
	if fv == 0 {
		goto U
	}
	bm = y
	J = z
	ah = B
V:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	ak = bm
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
	dl = I
Z:
	gF = m.G1
	if gF != 0 {
		goto aa
	}
	aI = e + 36
ab:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(n == 5) != 0 {
		goto ac
	}
	L = aI
ad:
	gJ = m.G1
	if gJ == 0 {
		goto ae
	}
	aJ = ak
	aK = J
	aL = ah
af:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
ah:
	gP = m.G1
	if gP == 0 {
		goto ai
	}
	do = aK
aj:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
al:
	hj = m.G1
	if hj == 0 {
		goto am
	}
	m.StepsLeft = b
	return
w:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 28
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = dw
	c = dC
	d = dx
	bC = dy
	bD = dz
	bE = dA
	al = dB
	goto x
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = v
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 28
	m.StepsLeft = b
	return
y:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	n = dJ
	goto z
A:
	dL = m.G0
	bF = dL - 48
	m.G0 = bF
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = 25241810
	e = bF
	B = dM - 69
	goto B
C:
	switch B {
	case 0, 32:
		x = O
		goto g
	case 1, 33:
		goto an
	default:
	case 4, 36:
		goto ao
	case 7, 39:
		goto ap
	}
	b3 = 0
	if c&3 == b3 {
		goto i
	}
	if d == 0 {
		goto i
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dV == 0 {
		goto aq
	}
	b4 = 1
	X = d - b4
	b5 = 0
	b6 = base.B2i32(X != b5)
	Y = c + b4
	if Y&3 == b5 {
		k = Y
		l = X
		p = b6
		goto b
	}
	if X == 0 {
		k = Y
		l = X
		p = b6
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dW == 0 {
		E = Y
		F = X
		goto d
	}
	b7 = 2
	Z = d - b7
	b8 = 0
	b9 = base.B2i32(Z != b8)
	aa = c + b7
	if aa&3 == b8 {
		k = aa
		l = Z
		p = b9
		goto b
	}
	if Z == 0 {
		k = aa
		l = Z
		p = b9
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dX == 0 {
		E = aa
		F = Z
		goto d
	}
	aW = 3
	ab = d - aW
	ca = 0
	cb = base.B2i32(ab != ca)
	ac = c + aW
	if ac&aW == ca {
		k = ac
		l = ab
		p = cb
		goto b
	}
	if ab == 0 {
		k = ac
		l = ab
		p = cb
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dY == 0 {
		E = ac
		F = ab
		goto d
	}
	cc = 4
	cd = d - cc
	k = c + cc
	l = cd
	p = base.B2i32(cd != 0)
b:
	if p == 0 {
		goto j
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dZ == 0 {
		aZ = k
		ar = l
		goto k
	}
	if uint32(l) < 4 {
		aZ = k
		ar = l
		goto k
	}
	aq = k
	aX = l
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ce = d0 ^ 0
	cf = -2139062144
	if (16843008-ce|ce)&cf != cf {
		E = aq
		F = aX
		goto d
	}
	cg = 4
	ch = aq + cg
	aY = aX - cg
	if 3 < uint32(aY) {
		aq = ch
		aX = aY
		goto ar
	}
	aZ = ch
	ar = aY
k:
	if ar == 0 {
		goto j
	}
	E = aZ
	F = ar
d:
	as = E
	ci = F
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 == d1 {
		goto at
	}
	cj = 1
	ck = ci - cj
	if ck != 0 {
		as = as + cj
		ci = ck
		goto as
	}
j:
	at = 0
au:
	if at != 0 {
		a2 = at
		a3 = O
		cr = al
		goto I
	}
	cl = at
	cm = O
	cn = al
av:
	a0 = cl
	a1 = cm
	au = cn
	goto D
g:
	aM = 25206784
	bG = 0
	if c&3 == bG {
		goto l
	}
	if d == 0 {
		goto l
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dO == 0 {
		goto aw
	}
	bH = 1
	P = d - bH
	bI = 0
	bJ = base.B2i32(P != bI)
	Q = c + bH
	if Q&3 == bI {
		i = Q
		j = P
		o = bJ
		goto c
	}
	if P == 0 {
		i = Q
		j = P
		o = bJ
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dP == 0 {
		C = Q
		D = P
		goto e
	}
	bK = 2
	R = d - bK
	bL = 0
	bM = base.B2i32(R != bL)
	S = c + bK
	if S&3 == bL {
		i = S
		j = R
		o = bM
		goto c
	}
	if R == 0 {
		i = S
		j = R
		o = bM
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dQ == 0 {
		C = S
		D = R
		goto e
	}
	aN = 3
	T = d - aN
	bN = 0
	bO = base.B2i32(T != bN)
	U = c + aN
	if U&aN == bN {
		i = U
		j = T
		o = bO
		goto c
	}
	if T == 0 {
		i = U
		j = T
		o = bO
		goto c
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dR == 0 {
		C = U
		D = T
		goto e
	}
	bP = 4
	bQ = d - bP
	i = c + bP
	j = bQ
	o = base.B2i32(bQ != 0)
c:
	if o == 0 {
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dS == 0 {
		aQ = i
		an = j
		goto n
	}
	if uint32(j) < 4 {
		aQ = i
		an = j
		goto n
	}
	am = i
	aO = j
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	bR = dT ^ 0
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		C = am
		D = aO
		goto e
	}
	bT = 4
	bU = am + bT
	aP = aO - bT
	if 3 < uint32(aP) {
		am = bU
		aO = aP
		goto ax
	}
	aQ = bU
	an = aP
n:
	if an == 0 {
		goto m
	}
	C = aQ
	D = an
e:
	ao = C
	bV = D
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 == dU {
		goto az
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		ao = ao + bW
		bV = bX
		goto ay
	}
m:
	aR = 0
aA:
	if aR != 0 {
		G = c
		y = aR
		z = x
		g = aM
		goto f
	}
	aS = c
	aT = x
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if W != 0 {
		goto aC
	}
	bY = 0
aD:
	if bY == 0 {
		goto aE
	}
	b1 = 1
	if uint32((V-65)&255) < 26 {
		goto aF
	}
	aU = V
aG:
	if uint32((W-65)&255) < 26 {
		goto aH
	}
	aV = W
aI:
	if aU == aV&255 {
		aS = aS + b1
		aT = aT + b1
		goto aB
	}
	if base.I32_extend8_s(aV) < base.I32_extend8_s(aU) {
		goto aJ
	}
	b2 = -1
aK:
	ap = b2
aL:
	if ap != 0 {
		cl = ap
		cm = x
		cn = aM
		goto av
	}
	G = c
	y = ap
	z = x
	g = aM
	goto f
ap:
	x = 25273451
	goto g
an:
	x = 25238242
	goto g
ao:
	x = 25241986
	goto g
l:
	i = c
	j = d
	o = base.B2i32(d != bG)
	goto c
aw:
	C = c
	D = d
	goto e
az:
	aR = ao
	goto aA
aC:
	bY = V
	goto aD
aE:
	if W&255 != 0 {
		goto aM
	}
	bZ = 0
aN:
	if V != 0 {
		goto aO
	}
	b0 = bZ
aP:
	ap = b0
	goto aL
aM:
	bZ = -1
	goto aN
aO:
	b0 = 1
	goto aP
aF:
	aU = V | 32
	goto aG
aH:
	aV = W | 32
	goto aI
aJ:
	b2 = 1
	goto aK
i:
	k = c
	l = d
	p = base.B2i32(d != b3)
	goto b
aq:
	E = c
	F = d
	goto d
at:
	at = as
	goto au
E:
	m.StepsLeft = b - 1
	d3 = Fn4614(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		q = c
		r = a0
		s = a1
		t = B
		u = au
		v = 0
		goto a
	}
	ad = d3
	goto F
G:
	cp = base.B2i32(0 <= ad)
	if 0 <= ad {
		a4 = cp
		av = ad
		cs = au
		goto K
	}
	cq = cp
	goto H
J:
	G = c
	y = a2
	z = a3
	g = 25206784
	goto f
L:
	ct = 0
	if av < ct {
		f = ct
		goto o
	}
	cu = av & 16777215
	d8 = *(*int32)(unsafe.Add(a, _consts[62]))
	if d8 <= cu {
		f = 0
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cu<<4)+uint32(_consts[63])))
	f = d9
o:
	ea = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ea == 1 {
		goto aQ
	}
aR:
	ec = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = ec
	y = a4
	z = f
	g = 25270521
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(h+156))) = f
	a5 = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if a5 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if aw <= 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	cw = 0
	if aw != 1 {
		goto aT
	}
	cB = cw
aU:
	ay = *(*int32)(unsafe.Add(a, uint32(cv+cB<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if f == eh {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ei != 1 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = f
h:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aQ:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if eb&1 == 0 {
		goto aS
	}
	goto aR
aT:
	cx = cw
	ax = cv
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	cy = a6 + 4
	ed = *(*int32)(unsafe.Add(a, uint32(cy)))
	if f != ed {
		goto aY
	}
aZ:
	cz = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ax+cz)))
	cA = a7 + cz
	ef = *(*int32)(unsafe.Add(a, uint32(cA)))
	if f != ef {
		goto a0
	}
a1:
	a8 = cx + 2
	if aw&2147483646 != a8 {
		cx = a8
		ax = ax + 8
		goto aX
	}
	if aw&1 == 0 {
		goto h
	}
	cB = a8
	goto aU
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ee != 1 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(cy))) = f
	goto aZ
a2:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	goto a3
a0:
	eg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eg != 1 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(cA))) = f
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	goto a5
aV:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	goto aW
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	az = e + 16
	goto N
O:
	aA = 0
	el = m.G1
	if el == 2 {
		goto a6
	}
	a9 = g
	aB = az
	cC = aA
	ba = aA
	cD = aA
a7:
	ev = m.G1
	if ev == 2 {
		goto a8
	}
	bb = aA
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	bd = cC
	be = cD
bb:
	eD = m.G1
	cF = 0
	if base.B2i32(eD == cF)|base.B2i32(bb == cF) != 0 {
		goto bc
	}
	H = bd
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	bf = ba
bf:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bb == 1) != 0 {
		goto bg
	}
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = 1
	eV = m.G1
	if eV == cN {
		q = az
		r = y
		s = z
		t = B
		u = g
		v = cN
		goto a
	}
	bg = cM
	goto P
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	er = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a9 = eq
	aB = eu
	cC = er
	ba = es
	cD = et
	goto a7
q:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cL
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a9
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = be
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 20
	cM = 0
	goto p
a8:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bb = eB
	goto a9
ba:
	cE = m.G0
	bc = cE - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = aB
	bd = cE
	be = bc
	goto bb
bc:
	m.StepsLeft = b - 1
	eE = Fn9582(m, 120)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		cJ = bd
		cK = ba
		cL = 0
		goto q
	}
	H = eE
	goto bd
be:
	cG = H + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if eH&32 != 0 {
		goto bj
	}
	cH = cG
bk:
	bf = cH
	goto bf
bj:
	eI = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = eI
	goto bk
bg:
	m.StepsLeft = b - 1
	Fn9433(m, H, bf, a9, aB)
	a = m.M
	b = m.StepsLeft
	cI = 1
	eK = m.G1
	if eK == cI {
		cJ = H
		cK = bf
		cL = cI
		goto q
	}
	goto bh
bi:
	m.G0 = be + 16
	cM = H
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bg
	cO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cO
	bh = cO
	goto R
S:
	bi = 0
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	cQ = bi
	cR = bi
bm:
	e5 = m.G1
	if e5 == 2 {
		goto bn
	}
	bj = bi
bo:
	fc = m.G1
	if fc == 0 {
		goto bp
	}
	aC = cQ
	bl = cR
bq:
	fe = m.G1
	cT = 0
	if base.B2i32(fe == cT)|base.B2i32(bj == cT) != 0 {
		goto br
	}
	aD = aC
bs:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bj == 1) != 0 {
		goto bt
	}
	cV = aD
bu:
	fk = m.G1
	if fk == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fu = m.G1
	if fu == 1 {
		q = bh
		r = y
		s = z
		t = B
		u = g
		v = 2
		goto a
	}
	I = cZ
	goto T
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = e3
	cR = e4
	goto bm
s:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cX
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cW
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bl
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	cZ = 0
	goto r
bn:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bj = fb
	goto bo
bp:
	fd = m.G0
	bk = fd - 16
	m.G0 = bk
	m.StepsLeft = b - 1
	cS = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cS
	aC = cS
	bl = bk
	goto bq
br:
	ag = 0
	m.StepsLeft = b - 1
	ff = Fn11458(m, aC, ag, -1, ag, ag, ag)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		cW = aC
		cX = ag
		goto s
	}
	aD = ff
	goto bs
bt:
	m.StepsLeft = b - 1
	fi = Fn11459(m, aD)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fj = m.G1
	if fj == cU {
		cW = aD
		cX = cU
		goto s
	}
	cV = fi
	goto bu
bv:
	m.G0 = bl + 16
	cZ = cV
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = I
	c0 = h + 144
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h+152)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	bm = c1
	J = c0
	ah = c2
	goto V
W:
	aE = 0
	fx = m.G1
	if fx == 2 {
		goto bw
	}
	bn = 25295397
	aF = e
	c3 = aE
	bo = aE
	c4 = aE
bx:
	fH = m.G1
	if fH == 2 {
		goto by
	}
	bp = aE
bz:
	fO = m.G1
	if fO == 0 {
		goto bA
	}
	br = c3
	bs = c4
bB:
	fP = m.G1
	c6 = 0
	if base.B2i32(fP == c6)|base.B2i32(bp == c6) != 0 {
		goto bC
	}
	K = br
bD:
	fS = m.G1
	if fS == 0 {
		goto bE
	}
	bt = bo
bF:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(bp == 1) != 0 {
		goto bG
	}
bH:
	fX = m.G1
	if fX == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G1
	if f7 == 1 {
		q = I
		r = bm
		s = J
		t = ah
		u = g
		v = 3
		goto a
	}
	ak = dd
	goto X
bw:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 20
	fB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bn = fC
	aF = fG
	c3 = fD
	bo = fE
	c4 = fF
	goto bx
u:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = dc
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bs
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	dd = 0
	goto t
by:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bp = fN
	goto bz
bA:
	c5 = m.G0
	bq = c5 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aF
	br = c5
	bs = bq
	goto bB
bC:
	m.StepsLeft = b - 1
	fQ = Fn9582(m, 120)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		da = br
		db = bo
		dc = 0
		goto u
	}
	K = fQ
	goto bD
bE:
	c7 = K + 16
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fT&32 != 0 {
		goto bJ
	}
	c8 = c7
bK:
	bt = c8
	goto bF
bJ:
	fU = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = fU
	goto bK
bG:
	m.StepsLeft = b - 1
	Fn9433(m, K, bt, bn, aF)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fW = m.G1
	if fW == c9 {
		da = K
		db = bt
		dc = c9
		goto u
	}
	goto bH
bI:
	m.G0 = bs + 16
	dd = K
	goto t
Y:
	de = 0
	f9 = m.G1
	if f9 == 2 {
		goto bL
	}
	bv = I
	bw = ak
	df = de
bM:
	gh = m.G1
	if gh == 2 {
		goto bN
	}
	dg = de
bO:
	gp = m.G1
	if gp == 0 {
		goto bP
	}
	aH = bw
	bx = df
bQ:
	gr = m.G1
	dh = 0
	if base.B2i32(gr == dh)|base.B2i32(dg == dh) != 0 {
		goto bR
	}
	dj = aH
bS:
	gu = m.G1
	if gu == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gE = m.G1
	if gE == 1 {
		q = I
		r = ak
		s = J
		t = ah
		u = g
		v = 4
		goto a
	}
	dl = dk
	goto Z
bL:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bu)))
	gf = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = ge
	bw = gf
	df = gg
	goto bM
bU:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bv
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bx
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	dk = 0
	goto v
bN:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	dg = gn
	goto bO
bP:
	gq = m.G0
	aG = gq - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bw
	aH = aG + 12
	bx = aG
	goto bQ
bR:
	di = 1
	m.StepsLeft = b - 1
	gs = Fn4043(m, di, aH, bv)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == di {
		goto bU
	}
	dj = gs
	goto bS
bT:
	m.G0 = bx + 16
	dk = dj
	goto v
aa:
	aI = dl
	goto ab
ac:
	m.StepsLeft = b - 1
	gH = Fn5292(m, 3, aI)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		q = aI
		r = ak
		s = J
		t = ah
		u = g
		v = 5
		goto a
	}
	L = gH
	goto ad
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(h+48)))
	dm = *(*int32)(unsafe.Add(a, uint32(h+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gK - dm
	gL = *(*int32)(unsafe.Add(a, uint32(h+40)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = gL - dm
	gM = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aJ = e + 20
	aK = bz
	aL = gM
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7998(m, L, L, aJ, aK, aL)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		q = L
		r = aJ
		s = aK
		t = aL
		u = g
		v = 6
		goto a
	}
	goto ah
ai:
	bA = h + 204
	dn = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	Fn7439(m, dn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5756(m, dn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	do = bA
	goto aj
ak:
	gR = m.G1
	if gR == 2 {
		goto bV
	}
	bB = L
bW:
	gY = m.G1
	gZ = m.G1
	if gZ == 2 {
		goto bX
	}
	dp = 0
bY:
	if base.B2i32(gY == 0)|base.B2i32(dp == 0) != 0 {
		goto bZ
	}
b0:
	g7 = m.G1
	if g7 == 0 {
		goto b1
	}
b2:
	hi = m.G1
	if hi == 1 {
		q = L
		r = aJ
		s = do
		t = aL
		u = g
		v = 7
		goto a
	}
	goto al
bV:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bB = gX
	goto bW
b3:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	dq = 4
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + dq
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = bB
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dq
	goto b2
bX:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dp = g5
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5287(m, bB, 6, 10)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto b3
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cA = Fn9662(m, X, aE, Y)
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
	Fn9642(m, Z, X)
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
	cR = Fn8914(m, d, A)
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
	di = Fn9662(m, af, aP, ag)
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
	Fn9642(m, ah, af)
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
	dz = Fn8915(m, ai, aj, 2)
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
	dF = Fn7474(m, G)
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
	dK = Fn7474(m, C)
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
	dP = Fn8916(m, l, an, am, 2)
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
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5089(m, ao, 25300714, 0)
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
	ee = Fn10871(m, at, a7, a8)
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
	Fn5263(m, ba)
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
	ev = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = ev
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5089(m, bc, 25300714, 0)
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
func Fn9803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, s, af, P, J, aE, Q, R, K, S, L, bG, bH, bI, bJ, bK int32
	var bL, bM, r, bN, bO, T, bP, bQ, U, bR, aF, bS, bT, ag, bU, c int32
	var aG, bV, bW, aH, aI, V, W, bX, aJ, bY, bZ, aK, b0, aL, N, b1 int32
	var aM, aN, b2, b3, ah, aO, b4, b5, O, X, Y, Z, g, b6, b7, b8 int32
	var h, b9, aP, ca, aQ, aR, aS, cb, cc, aT, ai, l, aj, t, n, u int32
	var cd, aU, v, ak, d, ce, cf, cg, al, ch, aV, aW, aX, aY, am, aZ int32
	var an, ao, ci, a0, a1, a2, a3, i, j, a4, cj, a5, a6, ck, a7, a8 int32
	var cl, a9, ba, cm, cn, co, cp, cq, bb, bc, bd, ap, aq, aa, cr, be int32
	var ab, ac, w, ar, cs, ct, cu, cv, cw, cx, as, cy, cz, cA, ad, at int32
	var au, cB, cC, cD, cE, cF, cG, cH, cI, bf, cJ, cK, bg, cL, cM, cN int32
	var cO, cP, cQ, cR, av, cS, cT, cU, bh, cV, o, cW, aw, ax, bi, bj int32
	var cX, bk, ay, bl, az, cY, cZ, c0, bm, aA, bn, aB, x, aC, ae, c1 int32
	var c2, c3, p, c4, c5, aD, bo, bp, bq, q, c6, c7, c8, y, z, A int32
	var B, C, D, E, F, G, H, I, c9, da, db, dc, dd, de, k, df int32
	var dg, dh int32
	e = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	s = l0
	af = e
	P = e
	J = e
	aE = e
	Q = e
	R = e
	K = e
	S = e
	L = e
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	r = e
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	T = aE
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	U = T
n:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(r == aF) != 0 {
		goto o
	}
	ag = s
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	c = ag
	aG = U
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	V = af
	W = aG
t:
	bX = m.G1
	if W != 0 {
		goto u
	}
	aJ = 1
v:
	if aJ != 0 {
		goto w
	}
	N = V
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	O = P
	X = W
	Y = Q
	Z = R
	g = S
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	h = K
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ai = N
	l = O
	aj = J
	t = X
	n = Z
	u = L
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	v = ai
	ak = aj
	d = Y
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
	al = ak
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	ap = al
	aq = t
	aa = n
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ab = aq
L:
	ac = v
	w = l
	ar = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(r == 4) != 0 {
		goto N
	}
	o = ar
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bi = ac
	bj = w
Q:
	cX = m.G1
	if cX == 0 {
		q = ab
		goto a
	}
	bk = bi
	ay = bj
	bl = o
	az = ab
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	bn = az
T:
	aB = bk
	x = ay
	aC = bl
	ae = bn
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 5) != 0 {
		goto V
	}
	p = aC
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	bq = ae
Y:
	q = bq
a:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = bw
	af = bx
	P = bF
	J = by
	aE = bE
	Q = bz
	R = bA
	K = bB
	S = bC
	L = bD
	goto h
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = H
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 40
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
	r = bM
	goto j
k:
	bO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	T = base.B2i32(1 < bO)
	goto l
m:
	if T != 0 {
		c = s
		aG = T
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[49]))
	U = bQ
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn9581(m, U, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = s
		z = af
		A = P
		B = J
		C = U
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = 0
		goto b
	}
	ag = bS
	goto p
q:
	m.StepsLeft = b
	return ag
s:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(bW)>>22) & aH
	V = aI
	W = base.B2i32(aI != aH)
	goto t
u:
	aJ = bX
	goto v
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 1) != 0 {
		goto aa
	}
	aL = V
ab:
	N = aL
	goto x
aa:
	m.StepsLeft = b - 1
	bZ = Fn4613(m, c)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b0 = m.G1
	if b0 == aK {
		y = c
		z = V
		A = P
		B = J
		C = W
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = aK
		goto b
	}
	aL = bZ
	goto ab
y:
	aM = 0
	if N < aM {
		ah = aM
		goto c
	}
	aN = N & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[62]))
	if b2 <= aN {
		ah = 0
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[63])))
	ah = b3
c:
	aO = c + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, _consts[49]))
	O = c + 16
	X = b5
	Y = aO
	Z = b4
	g = ah
	goto z
A:
	m.StepsLeft = b - 1
	b7 = Fn9544(m, X, 0, Z, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		y = c
		z = N
		A = O
		B = J
		C = X
		D = Y
		E = Z
		F = K
		G = g
		H = L
		I = 2
		goto b
	}
	h = b7
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&8192 != 0 {
		goto ac
	}
	aQ = O
ad:
	aR = h + 16
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cb&32 != 0 {
		goto ae
	}
	aT = aR
af:
	ai = aT
	l = aQ
	aj = base.B2i32(2 <= aS)
	t = aS
	n = aP & 3145728
	u = h + 12
	goto D
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = ca
	goto ad
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = cc
	goto af
E:
	if aj != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		v = ai + aU
		ak = aU
		d = l + t
		goto F
	}
	q = n
	goto a
G:
	m.StepsLeft = b - 1
	cf = Fn9635(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = c
		z = v
		A = l
		B = ak
		C = t
		D = d
		E = n
		F = h
		G = g
		H = u
		I = 3
		goto b
	}
	al = cf
	goto H
I:
	aV = 0
	aW = base.B2i32(al == aV)
	if aW != aV {
		bd = 2097152
		ap = aW
		aq = bd
		aa = base.B2i32(n != bd)
		goto J
	}
	if uint32(d) <= uint32(l) {
		goto ag
	}
	aX = t & 7
	if aX != 0 {
		goto ah
	}
	a2 = v
	a3 = l
ai:
	if uint32(t) < 8 {
		goto aj
	}
	i = a2 - 8
	j = a3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 7
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i+a4))) = uint8(cj)
	a5 = 6
	a6 = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+a6))))
	*(*uint8)(unsafe.Add(a, uint32(i+a5))) = uint8(ck)
	a7 = 5
	a8 = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+a8))))
	*(*uint8)(unsafe.Add(a, uint32(i+a7))) = uint8(cl)
	a9 = 4
	ba = 3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j+ba))))
	*(*uint8)(unsafe.Add(a, uint32(i+a9))) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j+a9))))
	*(*uint8)(unsafe.Add(a, uint32(i+ba))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j+a7))))
	*(*uint8)(unsafe.Add(a, uint32(i+a8))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j+a5))))
	*(*uint8)(unsafe.Add(a, uint32(i+a6))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cq)
	bb = 8
	bc = j + bb
	if d != bc {
		i = i - bb
		j = bc
		goto ak
	}
	q = n
	goto a
ag:
	q = n
	goto a
ah:
	aY = v
	am = l
	aZ = aX
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = aY - an
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ci)
	a0 = am + an
	a1 = aZ - an
	if a1 != 0 {
		aY = ao
		am = a0
		aZ = a1
		goto al
	}
	a2 = ao
	a3 = a0
	goto ai
aj:
	q = n
	goto a
K:
	if aa != 0 {
		bk = v
		ay = l
		bl = ap
		az = aq
		goto R
	}
	be = 2097152
	if uint32(d) <= uint32(l) {
		q = be
		goto a
	}
	ab = be
	goto L
N:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	ad = w
	at = d
	au = g
an:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto ao
	}
	bf = 0
ap:
	if base.B2i32(cB == 0)|base.B2i32(bf == 0) != 0 {
		goto aq
	}
	bg = ad
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		y = c
		z = ac
		A = w
		B = ar
		C = ab
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 4
		goto b
	}
	o = bh
	goto O
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ad = cy
	at = cz
	au = cA
	goto an
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ad
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto d
ao:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bf = cI
	goto ap
aq:
	m.StepsLeft = b - 1
	cJ = Fn8978(m, ad, at, au)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	bg = cJ
	goto ar
as:
	bh = bg
	goto d
P:
	aw = ac - o
	if o == 0 {
		goto e
	}
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, aw, w, o)
e:
	ax = w + o
	if uint32(ax) < uint32(d) {
		ac = aw
		w = ax
		ar = o
		goto M
	}
	bi = aw
	bj = ax
	goto Q
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cZ == 1 {
		goto au
	}
	aA = az
av:
	if uint32(d) <= uint32(ay) {
		q = aA
		goto a
	}
	bn = aA
	goto T
au:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if c0&1 != 0 {
		goto aw
	}
	bm = 1048576
ax:
	aA = bm
	goto av
aw:
	bm = 2097152
	goto ax
V:
	m.StepsLeft = b - 1
	c2 = Fn4657(m, x, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		y = c
		z = aB
		A = x
		B = aC
		C = ae
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 5
		goto b
	}
	p = c2
	goto W
X:
	if p <= 1 {
		goto ay
	}
az:
	aD = 0
aA:
	bo = aB - p
	if p == 0 {
		goto f
	}
	if p == 0 {
		goto f
	}
	base.MemoryCopy(m, bo, x, p)
f:
	bp = x + p
	if uint32(bp) < uint32(d) {
		aB = bo
		x = bp
		aC = p
		ae = aD
		goto U
	}
	bq = aD
	goto Y
ay:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= c5 {
		aD = ae
		goto aA
	}
	goto az
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q | c8&-3145729
	m.StepsLeft = b
	return h
}
func Fn9847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = Fn7474(m, L)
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
	cA = Fn10905(m, P, 43, ax, ag)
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
	cL = Fn10905(m, y, 43, bx, c)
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
	cU = Fn10905(m, S, 43, bJ, an)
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
	cY = Fn10905(m, 3, 136, bN, ao)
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
	c2 = Fn10905(m, ap, 45, bO, U)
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
	c6 = Fn10905(m, E, 38, bP, aq)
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
	dq = Fn10871(m, as, aT, aU)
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
	Fn5263(m, aW)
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
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	a7 = dH
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5089(m, a7, 25292345, 0)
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
func Fn9875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bD, bE, bF, bG, bH, p, bI, bJ, bK, bL, bM, bN, c, d, aK int32
	var ag, t, aL, bO, bP, bQ, bR, bS, bT, bU, g, bV, bW, ah, aM, ai int32
	var u, bX, aN, aj, bY, bZ, b0, b1, b2, z, b3, b4, b5, b6, v, A int32
	var ak, B, b7, b8, b9, ca, cb, cc, cd, C, ce, aO, cf, cg, D, ch int32
	var ci, aP, cj, al, ck, cl, cm, aQ, cn, am, an, ao, co, cp, cq, cr int32
	var cs, ct, E, cu, cv, cw, aR, cx, ap, cy, aS, F, G, cz, aT, aU int32
	var H, I, cA, aV, cB, cC, aW, cD, aX, J, cE, aY, aZ, a0, cF, cG int32
	var aq, cH, cI, cJ, a1, K, L, N, cK, cL, cM, ar, cN, cO, a2, a3 int32
	var as, O, at, cP, P, cQ, a4, Q, w, cR, a5, a6, R, S, cS, a7 int32
	var cT, cU, cV, a8, T, cW, a9, ba, bb, cX, cY, au, cZ, c0, c1, bc int32
	var U, V, W, c2, c3, c4, av, c5, c6, bd, be, bf, bg, X, aw, Y int32
	var c7, c8, bh, bi, ax, c9, bj, da, db, Z, bk, dc, bl, ay, az, bm int32
	var aa, ab, bn, bo, aA, bp, aB, aC, x, dd, ac, y, de, bq, df, dg int32
	var h, dh, ad, di, br, dj, dk, f, dl, q, dm, bs, aD, bt, dn, ae int32
	var af, aE, do, dp, dq, bu, dr, bv, ds, dt, aF, bw, du, dv, aG, aH int32
	var aI, bx, dw, dx, by, aJ, bz, bA, bB, bC, e, dy, i, j, k, l int32
	var n, o, dz, dA, dB, dC, dD, dE, r, dF, dG, dH int32
	s = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	c = l0
	d = l1
	aK = s
	ag = s
	t = s
	aL = s
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	g = s
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	ai = aK
	u = aL
m:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(g == aN) != 0 {
		goto n
	}
	ap = ai
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	F = ap
	G = ag
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	H = F
	I = G
s:
	cA = m.G1
	if H != 0 {
		goto t
	}
	aV = 1
u:
	if aV != 0 {
		goto v
	}
	J = I
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	K = H
	L = J
	N = t
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ar = K
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	a3 = L
C:
	as = ar
	O = a3
	at = N
D:
	cP = m.G1
	if cP != 0 {
		goto E
	}
	P = base.B2i32(as != 1048576)
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	Q = P
	w = at
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	R = Q
	S = O
J:
	cS = m.G1
	if R != 0 {
		goto K
	}
	a7 = 1
L:
	if a7 != 0 {
		goto M
	}
	T = S
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	U = R
	V = T
	W = w
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	av = U
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	bf = V
	bg = W
T:
	X = av
	aw = bf
	Y = bg
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	aB = X
	aC = aw
	x = Y
d:
	dd = m.G1
	if dd == 0 {
		goto W
	}
	ac = aB
	y = aC
X:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	h = ac
Z:
	dh = m.G1
	if dh != 0 {
		goto aa
	}
	ad = u + 12
ab:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	f = ad
ad:
	dl = m.G1
	if dl == 0 {
		goto ae
	}
	ae = d
	af = y
	aE = x
af:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	bu = aE
ah:
	dr = m.G1
	if dr == 0 {
		goto ai
	}
	bC = af
aj:
	e = bC
a:
	dy = m.G1
	if dy == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bI
	d = bN
	aK = bJ
	ag = bK
	t = bL
	aL = bM
	goto i
b:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = o
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = u
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto k
l:
	bW = m.G0
	ah = bW - 16
	m.G0 = ah
	aM = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aM
	ai = aM
	u = ah
	goto m
n:
	aj = 0
	bY = m.G1
	if bY == 2 {
		goto al
	}
	v = c
	A = d
	ak = aj
	B = aj
am:
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	C = aj
ao:
	ce = m.G1
	aO = 0
	if base.B2i32(ce == aO)|base.B2i32(C == aO) != 0 {
		goto ap
	}
	D = ak
aq:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 1) != 0 {
		goto ar
	}
	al = B
as:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(C == 2) != 0 {
		goto at
	}
	aQ = v
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		i = c
		j = d
		k = ai
		l = ag
		n = t
		o = 0
		goto b
	}
	ap = aR
	goto o
al:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = b3
	A = b6
	ak = b4
	B = b5
	goto am
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aR = 0
	goto e
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	C = cd
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4613(m, v)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		am = ak
		an = B
		ao = 0
		goto c
	}
	D = cf
	goto aq
ar:
	m.StepsLeft = b - 1
	ci = Fn4613(m, A)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cj = m.G1
	if cj == aP {
		am = D
		an = B
		ao = aP
		goto c
	}
	al = ci
	goto as
at:
	m.StepsLeft = b - 1
	cl = Fn4650(m, v, A, D, al)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		am = D
		an = al
		ao = 2
		goto c
	}
	aQ = cl
	goto au
av:
	aR = aQ
	goto e
p:
	if ap != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(c)))
		F = aS & 3145728
		G = aS
		goto q
	}
	e = 2
	goto a
r:
	if F != 0 {
		as = F
		O = G
		at = t
		goto D
	}
	aT = 127
	aU = int32(uint32(G)>>22) & aT
	H = base.B2i32(aU != aT)
	I = aU
	goto s
t:
	aV = cA
	goto u
v:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 1) != 0 {
		goto aw
	}
	aX = I
ax:
	J = aX
	goto w
aw:
	m.StepsLeft = b - 1
	cC = Fn4613(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cD = m.G1
	if cD == aW {
		i = c
		j = d
		k = H
		l = I
		n = t
		o = aW
		goto b
	}
	aX = cC
	goto ax
x:
	aY = c + 16
	aZ = 0
	if J < aZ {
		aq = aZ
		goto f
	}
	a0 = J & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[62]))
	if cF <= a0 {
		aq = 0
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[63])))
	aq = cG
f:
	cH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto ay
	}
	a1 = aY
az:
	K = a1
	L = aq
	N = cH
	goto y
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = cJ
	goto az
z:
	m.StepsLeft = b - 1
	cL = Fn9563(m, K, N, L)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = c
		j = d
		k = K
		l = L
		n = N
		o = 2
		goto b
	}
	ar = cL
	goto A
B:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cO&-3145729 | ar
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a3 = a2
	goto C
E:
	P = as
	goto F
G:
	if P != 0 {
		aB = P
		aC = O
		x = at
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = a4 & 3145728
	w = a4
	goto H
I:
	if Q != 0 {
		X = Q
		aw = O
		Y = w
		goto U
	}
	a5 = 127
	a6 = int32(uint32(w)>>22) & a5
	R = base.B2i32(a6 != a5)
	S = a6
	goto J
K:
	a7 = cS
	goto L
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto aA
	}
	a8 = S
aB:
	T = a8
	goto N
aA:
	m.StepsLeft = b - 1
	cU = Fn4613(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = d
		k = R
		l = S
		n = w
		o = 3
		goto b
	}
	a8 = cU
	goto aB
O:
	a9 = d + 16
	ba = 0
	if T < ba {
		au = ba
		goto g
	}
	bb = T & 16777215
	cX = *(*int32)(unsafe.Add(a, _consts[62]))
	if cX <= bb {
		au = 0
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[63])))
	au = cY
g:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c0&32 != 0 {
		goto aC
	}
	bc = a9
aD:
	U = bc
	V = au
	W = cZ
	goto P
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = c1
	goto aD
Q:
	m.StepsLeft = b - 1
	c3 = Fn9563(m, U, W, V)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = c
		j = d
		k = U
		l = V
		n = W
		o = 4
		goto b
	}
	av = c3
	goto R
S:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = c6 & -3145729
	be = bd | av
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	bf = bd
	bg = be
	goto T
V:
	c8 = base.B2i32(X != 1048576)
	if X != 1048576 {
		aB = c8
		aC = aw
		x = Y
		goto d
	}
	bh = 0
	bi = 12
	ax = *(*int32)(unsafe.Add(a, uint32(c+bi)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	if ax != c9 {
		e = bh
		goto a
	}
	bj = c + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aE
	}
	Z = bj
aF:
	bk = d + 16
	if Y&8192 != 0 {
		goto aG
	}
	bl = bk
aH:
	if uint32(Z+ax) <= uint32(Z) {
		goto aI
	}
	ay = bl
	az = Z
	bm = ax
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aa != ab {
		goto aK
	}
aL:
	aA = 1
	bp = bm - aA
	if bp != 0 {
		ay = ay + aA
		az = az + aA
		bm = bp
		goto aJ
	}
	e = 6
	goto a
aE:
	db = *(*int32)(unsafe.Add(a, uint32(bj)))
	Z = db
	goto aF
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dc
	goto aH
aI:
	e = 6
	goto a
aK:
	if uint32((aa-91)&255) < 230 {
		goto aM
	}
	bn = aa | 32
aN:
	if uint32((ab-91)&255) < 230 {
		goto aO
	}
	bo = ab | 32
aP:
	if bn != bo {
		e = bh
		goto a
	}
	goto aL
aM:
	bn = aa
	goto aN
aO:
	bo = ab
	goto aP
W:
	ac = u + 12
	y = 6
	goto X
Y:
	bq = 1
	m.StepsLeft = b - 1
	df = Fn9789(m, bq, ac, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bq {
		i = c
		j = d
		k = ac
		l = y
		n = x
		o = 5
		goto b
	}
	h = df
	goto Z
aa:
	ad = c
	goto ab
ac:
	br = 1
	m.StepsLeft = b - 1
	dj = Fn9789(m, br, ad, d)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == br {
		i = ad
		j = d
		k = h
		l = y
		n = x
		o = 6
		goto b
	}
	f = dj
	goto ad
ae:
	if f == h {
		e = y
		goto a
	}
	q = 0
	if f == q {
		e = q
		goto a
	}
	if f&3 != 0 {
		e = q
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm&31 != 5 {
		e = q
		goto a
	}
	bs = 12
	aD = *(*int32)(unsafe.Add(a, uint32(h+bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f+bs)))
	dn = base.B2i32(aD != bt)
	if aD != bt {
		e = q
		goto a
	}
	ae = aD
	af = q
	aE = dn
	goto af
ag:
	m.StepsLeft = b - 1
	dp = Fn9687(m, h, f)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = f
		j = ae
		k = h
		l = af
		n = aE
		o = 7
		goto b
	}
	bu = dp
	goto ah
ai:
	if bu == 0 {
		e = af
		goto a
	}
	bv = h + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ds&32 != 0 {
		goto aQ
	}
	aF = bv
aR:
	bw = f + 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if du&32 != 0 {
		goto aS
	}
	aG = bw
aT:
	if aG == aF {
		e = 6
		goto a
	}
	if ae != 0 {
		goto aU
	}
aV:
	bA = 0
aW:
	if bA != 0 {
		goto aX
	}
	bB = 6
aY:
	bC = bB
	goto aj
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(bv)))
	aF = dt
	goto aR
aS:
	dv = *(*int32)(unsafe.Add(a, uint32(bw)))
	aG = dv
	goto aT
aU:
	aH = aF
	aI = aG
	bx = ae
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	by = dw - dx
	if by != 0 {
		bA = by
		goto aW
	}
	aJ = 1
	bz = bx - aJ
	if bz != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bx = bz
		goto aZ
	}
	goto aV
aX:
	bB = 0
	goto aY
ak:
	m.G0 = u + 16
	m.StepsLeft = b
	return e
}
func Fn10003(m *base.Module, l0 int32) int32 {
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
	dh = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(dh) <= uint32(p) {
		aT = J
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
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
	P = 25184498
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
	dJ = Fn9436(m, P, Q)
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
	dM = Fn5112(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dM
	dN = *(*int32)(unsafe.Add(a, _consts[85]))
	S = q + 8
	T = dN
	goto aW
aX:
	m.StepsLeft = b - 1
	dP = Fn7680(m, 2, S, T)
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
	Fn5263(m, aW)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(d8) <= uint32(r) {
		a4 = W
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[83]))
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
	ac = 25184359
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
	eA = Fn9436(m, ac, ad)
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
	eD = *(*int32)(unsafe.Add(a, _consts[85]))
	af = s + 8
	ag = eD
	goto bk
bl:
	m.StepsLeft = b - 1
	eF = Fn7680(m, 2, af, ag)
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
	Fn5263(m, a8)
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
	eW = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(eW) <= uint32(b8) {
		o = l
		aF = bc
		D = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, _consts[83]))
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
	fj = Fn7646(m, v)
	a = m.M
	b = m.StepsLeft
	bg = fj
	goto bA
bB:
	m.StepsLeft = b - 1
	fl = Fn9581(m, bg, v)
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
	fz = Fn9589(m, k, 25333731, cm)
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
	fC = Fn10006(m, k, 0)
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
	fG = *(*int32)(unsafe.Add(a, _consts[86]))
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
	fY = Fn4646(m, w, cq)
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
	f4 = Fn4646(m, am, bl)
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
	gj = Fn9522(m, 28484696, an, 0)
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
	bq = 25237291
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
	Fn5117(m, bq, aq)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto b5
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5120(m)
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
	gV = Fn10007(m, as)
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
	ay = 25184454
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
	hj = Fn9436(m, ay, az)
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
	hm = Fn5112(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = hm
	hn = *(*int32)(unsafe.Add(a, _consts[85]))
	aB = z + 8
	aC = hn
	goto cf
cg:
	m.StepsLeft = b - 1
	hp = Fn7680(m, 2, aB, aC)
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
	Fn5263(m, by)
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
	bC = 25237291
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
	Fn5117(m, bC, aE)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cw
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5120(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D<<3 + 27876992
	goto aB
aC:
	cT = 0
	ic = m.G1
	if ic == 2 {
		goto cx
	}
	aH = o
	aI = 25184412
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
	iw = Fn9436(m, aI, aJ)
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
	iz = Fn5112(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = iz
	iA = *(*int32)(unsafe.Add(a, _consts[85]))
	aL = E + 8
	aM = iA
	goto cG
cH:
	m.StepsLeft = b - 1
	iC = Fn7680(m, 2, aL, aM)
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
	Fn5263(m, bF)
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
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, dN, dO, dP, dQ, dR, d, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, i, g, j, I, h, bV, bW, aB, w, l, n, o, d4 int32
	var d5, d6, d7, d8, d9, ea, C, eb, ec, bX, ed, c, p, ee, aC, ef int32
	var bY, eg, a1, bZ, a2, aD, eh, b0, aE, ei, ej, ek, el, em, ah, en int32
	var eo, ep, eq, er, J, aF, b1, b2, b3, es, et, eu, ev, ew, ex, ey int32
	var a3, ez, eA, D, b4, ai, aG, aH, eB, b5, eC, eD, aj, eE, a4, eF int32
	var a5, aI, eG, eH, b6, aJ, b7, eI, a6, eJ, eK, a7, eL, b8, b9, ca int32
	var eM, cb, cc, cd, eN, eO, eP, eQ, eR, eS, ak, eT, eU, eV, ce, eW int32
	var a8, eX, a9, cf, aK, E, eY, aL, eZ, aM, e0, aN, cg, ba, e1, ch int32
	var e2, e3, e4, e5, e6, bb, e7, e8, e, ci, e9, fa, fb, fc, fd, fe int32
	var ff, K, fg, bc, fh, fi, cj, ck, bd, fj, cl, fk, fl, cm, fm, fn int32
	var L, fo, fp, cn, fq, fr, fs, ft, fu, fv, fw, fx, fy, co, fz, fA int32
	var cp, fB, al, am, fC, fD, fE, fF, fG, fH, be, fI, fJ, fK, cq, fL int32
	var fM, cr, cs, aO, aP, fN, bf, fO, fP, fQ, fR, fS, ct, fT, fU, cu int32
	var cv, fV, fW, fX, fY, fZ, f0, f1, bg, f2, f3, bh, aQ, q, f4, cw int32
	var f5, f6, bi, f7, bj, f8, bk, f9, cx, ga, gb, cy, cz, gc, gd, ge int32
	var gf, gg, gh, cA, gi, gj, gk, gl, gm, gn, cB, cC, bl, gp, cD, gq int32
	var aR, x, gr, cE, y, r, F, z, A, B, bm, gs, gt, gu, cF, gv int32
	var cG, cH, gw, cI, gx, bn, bo, gy, bp, gz, gA, gB, gC, gD, N, gE int32
	var gF, gG, gH, gI, gJ, bq, br, bs, aS, cJ, cK, gK, gL, gM, gN, gO int32
	var gP, gQ, cL, gR, gS, bt, cM, bu, bv, gT, cN, gU, gV, cO, gW, gX int32
	var gY, gZ, g0, g1, g2, O, g3, g4, g5, cP, g6, aT, g7, cQ, g8, bw int32
	var g9, ha, hb, hc, hd, cR, he, hf, cS, cT, hg, hh, hi, hj, hk, hl int32
	var hm, bx, hn, ho, by, aU, s, hp, cU, hq, hr, bz, hs, bA, ht, bB int32
	var hu, cV, hv, hw, cW, cX, hx, hy, hz, hA, hB, hC, cY, hD, hE, hF int32
	var hG, hH, cZ, c0, c1, hI, bC, c2, hJ, aV, c3, c4, c5, bD, aW, bE int32
	var bF, bG, bH, bI, hK, hL, bJ, bK, c6, hM, bL, c7, hN, hO, c8, c9 int32
	var da, db, dc, dd, de, an, ao, ap, aq, P, ar, as, at, au, hP, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, hQ, hR, bM, hS, hT, hU, Q, R int32
	var S, T, U, V, W, X, Y, Z, hV, hW, hX, hY, hZ, h0, f, h1 int32
	var h2, h3 int32
	var do, h4, h5, aa, t, aX, dp, dq, dr, G, h6, ds, h7, dt, h8, du int64
	var dv, dw, dx, dy, bN, aY, dz, dA, dB, u, bO, ab, h9, dC, ia, dD int64
	var ib, dE, dF, dG, dH, dI, av, aZ, bP, bQ, aw, ax, dJ, dK, ac, ad int64
	var ic, k, id, H, ie, ig, bR, bS, ih, bT, bU, dL, ii, ay, ae, az float64
	var a0, af, aA, dM, ag float64
	v = 0
	do = 0
	dN = m.G1
	if dN == 2 {
		goto r
	}
	i = l0
	g = l1
	j = l2
	I = l3
	h = l4
	bV = v
	bW = v
	aa = do
	t = do
	k = float64(0)
	aB = v
	w = v
	l = v
	n = v
	o = v
s:
	d4 = m.G1
	if d4 == 2 {
		goto t
	}
	C = v
u:
	eb = m.G1
	if eb == 0 {
		goto v
	}
	c = bV
	p = bW
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	a2 = I
	aD = aB
y:
	eh = m.G1
	b0 = 0
	if base.B2i32(eh == b0)|base.B2i32(C == b0) != 0 {
		goto z
	}
	a8 = a2
A:
	eX = m.G1
	if eX == 0 {
		goto B
	}
	cf = a8
C:
	aK = cf
	E = aD
f:
	eY = m.G1
	if eY == 0 {
		goto D
	}
	aL = aK
	aX = aa
E:
	eZ = m.G1
	if eZ == 0 {
		goto F
	}
	aM = aL
G:
	e0 = m.G1
	if e0|aM == 0 {
		goto H
	}
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(C == 1) != 0 {
		goto I
	}
	az = k
J:
	fM = m.G1
	if fM != 0 {
		goto K
	}
	if base.F64_le(az, float64(0)) != 0 {
		goto L
	}
	dp = base.I64_trunc_sat_f64_u(base.F64_mul(az, float64(1e+09)))
M:
	cr = base.F64_ge(az, float64(9.223372036854776e+18))
	if cr != 0 {
		goto N
	}
	dq = dp
O:
	cs = cr
	dr = dq
P:
	aO = cs
	aP = p
	a0 = az
	G = dr
g:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(C == 2) != 0 {
		goto Q
	}
	bN = t
R:
	gm = m.G1
	if gm == 0 {
		goto S
	}
	cB = aO
	dA = G
	dB = bN
T:
	cC = cB
	bl = aP
	u = dA
	bO = dB
	af = a0
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aR = cC
	x = w
W:
	gr = m.G1
	if gr == 0 {
		goto X
	}
	y = i
	r = bl
	F = E
	z = l
	A = n
	B = o
Y:
	bm = aR
	ab = bO
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bo = bm
ab:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 3) != 0 {
		goto ac
	}
	aT = bo
ad:
	g7 = m.G1
	cQ = 0
	if base.B2i32(g7 == cQ)&B == cQ {
		goto ae
	}
	c1 = aT
	aZ = ab
af:
	hI = m.G1
	if hI == 0 {
		goto ag
	}
	c2 = c1
	bP = aZ
ah:
	hJ = m.G1
	if hJ == 0 {
		goto ai
	}
	c4 = y
	c5 = c2
aj:
	bD = c4
	aW = c5
	bE = r
	bQ = bP
	bF = F
	bG = z
	bH = A
	bI = B
h:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	da = bD
	db = g
	dc = aW
	dd = bE
	de = bF
al:
	an = da
	ao = db
	ap = dc
	aq = dd
	aw = u
	ax = bQ
	aA = af
	P = de
	ar = x
	as = bG
	at = bH
	au = bI
d:
	hP = m.G1
	if hP == 0 {
		goto am
	}
	df = an
	dg = ao
	dh = ap
	di = aq
	dJ = aw
	dK = ax
	dM = aA
	dj = P
	dk = ar
	dl = as
	dm = at
	dn = au
an:
	hQ = m.G1
	if hQ == 0 {
		goto ao
	}
	bM = df
ap:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(C == 5) != 0 {
		goto aq
	}
ar:
	hU = m.G1
	if hU == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 72
	dR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h4 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	h5 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ic = *(*float64)(unsafe.Add(a, uint32(d)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = dS
	g = d3
	j = dT
	I = dU
	h = dV
	bV = dW
	bW = dX
	aa = h4
	t = h5
	k = ic
	aB = dY
	w = dZ
	l = d0
	n = d1
	o = d2
	goto s
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = Z
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = Y
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 72
	m.StepsLeft = b
	return 0
t:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	C = ea
	goto u
v:
	ec = m.G0
	bX = ec - 48
	m.G0 = bX
	ed = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c = bX
	p = ed
	goto w
x:
	if p != 0 {
		aK = I
		E = aB
		goto f
	}
	if I&-3 != 0 {
		df = i
		dg = g
		dh = I
		di = p
		dJ = aa
		dK = t
		dM = k
		dj = aB
		dk = w
		dl = l
		dm = n
		dn = o
		goto an
	}
	aC = 2
	if h == 1 {
		an = i
		ao = g
		ap = I
		aq = p
		aw = aa
		ax = t
		aA = k
		P = aC
		ar = w
		as = l
		at = n
		au = o
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	bY = ef & 32
	if bY == 0 {
		goto at
	}
	bZ = bY
au:
	a2 = bZ
	aD = aC
	goto y
at:
	eg = base.B2i32(h == 0)
	if h == 0 {
		aK = eg
		E = aC
		goto f
	}
	a1 = h & 3
	if a1 != 0 {
		aK = a1
		E = aC
		goto f
	}
	bZ = a1
	goto au
z:
	aE = 0
	ei = m.G1
	if ei == 2 {
		goto av
	}
	J = 1
	aF = h
	b1 = aE
	b2 = aE
	b3 = aE
aw:
	es = m.G1
	if es == 2 {
		goto ax
	}
	a3 = aE
ay:
	ez = m.G1
	if ez == 0 {
		goto az
	}
	ai = b1
	aG = b2
	aH = b3
aA:
	eB = m.G1
	b5 = 0
	if base.B2i32(eB == b5)|base.B2i32(a3 == b5) != 0 {
		goto aB
	}
	aj = aG
aC:
	eE = m.G1
	if eE != 0 {
		goto aD
	}
	a4 = base.B2i32(aj == 0)
aE:
	eF = m.G1
	if eF == 0 {
		goto aF
	}
	b7 = aj
aG:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(a3 == 1) != 0 {
		goto aH
	}
	a7 = J
aI:
	eL = m.G1
	if eL != 0 {
		goto aJ
	}
	if a7&-3 != 0 {
		goto aK
	}
	b8 = 0
aL:
	b9 = b8
aM:
	ca = b9
aN:
	eM = m.G1
	if eM == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		Q = i
		R = g
		S = a2
		T = p
		ac = aa
		ad = t
		ag = k
		U = aD
		V = w
		W = l
		X = n
		Y = o
		Z = 0
		goto a
	}
	a8 = ce
	goto A
av:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 20
	em = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	er = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = en
	aF = er
	b1 = eo
	b2 = ep
	b3 = eq
	goto aw
j:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cd
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cc
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	ce = 0
	goto i
ax:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	a3 = ey
	goto ay
az:
	eA = m.G0
	D = eA - 32
	m.G0 = D
	b4 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 303130
	ai = D
	aG = b4
	aH = D + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	eC = Fn10904(m, aG, J, 140, aH)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cb = aG
		cc = aH
		cd = 0
		goto j
	}
	aj = eC
	goto aC
aD:
	a4 = aH
	goto aE
aF:
	if a4 != 0 {
		aJ = aj
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if a5 == 0 {
		aJ = a5
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eG&15 != 1 {
		aJ = aI
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if eH != 3728 {
		aJ = aI
		goto e
	}
	if J == aF {
		goto aP
	}
	b6 = 0
aQ:
	ca = b6
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF
	b7 = aJ
	goto aG
aP:
	b6 = 6
	goto aQ
aH:
	a6 = 1
	m.StepsLeft = b - 1
	eJ = Fn10905(m, J, 140, a6, ai)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == a6 {
		cb = b7
		cc = a4
		cd = a6
		goto j
	}
	a7 = eJ
	goto aI
aJ:
	b9 = a7
	goto aM
aK:
	b8 = 6
	goto aL
aO:
	m.G0 = ai + 32
	ce = ca
	goto i
B:
	a9 = a8 & -3
	if a9 != 0 {
		an = i
		ao = g
		ap = a9
		aq = p
		aw = aa
		ax = t
		aA = k
		P = aD
		ar = w
		as = l
		at = n
		au = o
		goto d
	}
	cf = a9
	goto C
D:
	aL = base.B2i32(h == 2)
	aX = 0
	goto E
F:
	if aL != 0 {
		cC = aL
		bl = p
		u = aX
		bO = t
		af = k
		goto U
	}
	aM = base.B2i32(h&1 == 0)
	goto G
H:
	aN = h >> 1
	cg = 0
	ba = base.B2i32(cg < aN)
	if ba == cg {
		aO = aN
		aP = ba
		a0 = k
		G = 0
		goto g
	}
	aO = aN
	aP = ba
	a0 = k
	G = base.I64_extend_i32_u(aN) * 1000000000
	goto g
I:
	ch = 0
	e2 = m.G1
	if e2 == 2 {
		goto aR
	}
	e = h
	ci = ch
	H = float64(0)
aS:
	e9 = m.G1
	if e9 == 2 {
		goto aT
	}
	K = ch
aU:
	fg = m.G1
	if fg != 0 {
		goto aV
	}
	bc = base.B2i32(e == 0)
aW:
	fh = m.G1
	if fh == 0 {
		goto aX
	}
	bd = bc
aY:
	fj = m.G1
	cl = 0
	if base.B2i32(fj == cl)|base.B2i32(K == cl) != 0 {
		goto aZ
	}
a0:
	fl = m.G1
	if fl == 0 {
		goto a1
	}
	cm = bd
a2:
	fm = m.G1
	if fm == 0 {
		goto a3
	}
	L = cm
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
a6:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(K == 1) != 0 {
		goto a7
	}
	bR = H
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	bS = bR
ba:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(K == 2) != 0 {
		goto bb
	}
	bT = bS
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	bU = bT
be:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(K == 3) != 0 {
		goto bf
	}
bg:
	fx = m.G1
	if fx == 0 {
		goto bh
	}
	dL = bU
bi:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(K == 4) != 0 {
		goto bj
	}
	cp = e
bk:
	fB = m.G1
	if fB == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = 1
	fL = m.G1
	if fL == cq {
		Q = i
		R = g
		S = aM
		T = p
		ac = aX
		ad = t
		ag = k
		U = E
		V = w
		W = l
		X = n
		Y = o
		Z = cq
		goto a
	}
	az = ae
	goto J
aR:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	id = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	e = e7
	ci = e8
	H = id
	goto aS
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = am
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(be))) = e
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = al
	*(*float64)(unsafe.Add(a, uint32(be)+8)) = ay
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ae = float64(0)
	goto b
aT:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	K = ff
	goto aU
aV:
	bc = ci
	goto aW
aX:
	if bc == 0 {
		goto bm
	}
bn:
	cj = 0
	ck = base.B2i32(e&1 == cj)
	if ck == cj {
		goto bo
	}
	bd = ck
	goto aY
bm:
	fi = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cm = fi
		goto a2
	}
	goto bn
bo:
	ae = base.F64_convert_i32_s(e >> 1)
	goto b
aZ:
	m.StepsLeft = b - 1
	Fn5151(m, e, 25187903)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		al = bd
		ay = H
		am = 0
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	L = fn&31 - 4
	goto a4
a5:
	switch L {
	case 0:
		goto bp
	case 1:
		bU = H
		goto be
	default:
		dL = H
		goto bi
	case 6:
	case 11:
		bS = H
		goto ba
	}
	goto a6
bp:
	ie = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ae = ie
	goto b
a7:
	m.StepsLeft = b - 1
	ig = Fn4285(m, e)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fq = m.G1
	if fq == cn {
		al = L
		ay = H
		am = cn
		goto c
	}
	bR = ig
	goto a8
a9:
	ae = bR
	goto b
bb:
	m.StepsLeft = b - 1
	ih = Fn7712(m, e)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		al = L
		ay = bS
		am = 2
		goto c
	}
	bT = ih
	goto bc
bd:
	ae = bT
	goto b
bf:
	m.StepsLeft = b - 1
	Fn5151(m, e, 25187903)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		al = L
		ay = bU
		am = 3
		goto c
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	co = 4
	m.StepsLeft = b - 1
	fz = Fn7689(m, e, co, 25187903, 3505)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		al = L
		ay = dL
		am = co
		goto c
	}
	cp = fz
	goto bk
bl:
	ii = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	ae = ii
	goto b
K:
	cs = aM
	dr = aX
	goto P
L:
	dp = 0
	goto M
N:
	dq = -1
	goto O
Q:
	bf = 0
	fO = m.G1
	if fO == 2 {
		goto bq
	}
	cu = bf
	cv = bf
br:
	fV = m.G1
	if fV == 2 {
		goto bs
	}
	bg = bf
bt:
	f2 = m.G1
	if f2 == 0 {
		goto bu
	}
	aQ = cu
	q = cv
bv:
	f4 = m.G1
	cw = 0
	if base.B2i32(f4 == cw)|base.B2i32(bg == cw) != 0 {
		goto bw
	}
	bi = aQ
bx:
	f7 = m.G1
	if f7 != 0 {
		goto by
	}
	bj = base.B2i32(bi == 0)
bz:
	f8 = m.G1
	if f8 == 0 {
		goto bA
	}
	bk = bj
bB:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(bg == 1) != 0 {
		goto bC
	}
k:
	gb = m.G1
	if gb == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gl = m.G1
	if gl == 1 {
		Q = i
		R = g
		S = aO
		T = aP
		ac = G
		ad = t
		ag = a0
		U = E
		V = w
		W = l
		X = n
		Y = o
		Z = 2
		goto a
	}
	bN = dy
	goto R
bq:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(ct)))
	fU = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = fU
	cv = fT
	goto br
m:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cz
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = q
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 8
	dy = 0
	goto l
bs:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	bg = f1
	goto bt
bu:
	f3 = m.G0
	bh = f3 - 32
	m.G0 = bh
	aQ = bh + 16
	q = bh
	goto bv
bw:
	m.StepsLeft = b - 1
	f5 = Fn12500(m, 28457792, aQ)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		cy = aQ
		cz = 0
		goto m
	}
	bi = f5
	goto bx
by:
	bj = bi
	goto bz
bA:
	if bj != 0 {
		goto k
	}
	bk = q + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10387(m, bk)
	a = m.M
	b = m.StepsLeft
	cx = 1
	ga = m.G1
	if ga == cx {
		cy = bk
		cz = cx
		goto m
	}
	goto k
bD:
	h6 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	ds = 0
	m.StepsLeft = b - 1
	Fn12786(m, q, h6, ds, 1000000000, ds)
	a = m.M
	b = m.StepsLeft
	h7 = int64(*(*int32)(unsafe.Add(a, uint32(q)+24)))
	dt = *(*int64)(unsafe.Add(a, uint32(q)))
	h8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 32
	du = h7 + dt
	dv = -1
	if uint64(du) < uint64(dt) {
		goto bE
	}
	dw = du
bF:
	if h8 != 0 {
		goto bG
	}
	dx = dw
bH:
	dy = dx
	goto l
bE:
	dw = dv
	goto bF
bG:
	dx = dv
	goto bH
S:
	aY = G + bN
	gn = base.B2i32(uint64(aY) < uint64(G))
	if uint64(aY) < uint64(G) {
		goto bI
	}
	dz = aY
bJ:
	cB = gn
	dA = dz
	dB = aY
	goto T
bI:
	dz = -1
	goto bJ
V:
	cD = j + 20
	gq = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = gq
	x = cD
	goto W
X:
	if aR != 0 {
		bD = i
		aW = aR
		bE = bl
		bQ = bO
		bF = E
		bG = l
		bH = n
		bI = o
		goto h
	}
	cE = 2
	y = j + 4
	r = c + 12
	F = cE
	z = i + 28
	A = i + 24
	B = base.B2i32(h == cE)
	goto Y
aa:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if gt&2 != 0 {
		an = y
		ao = g
		ap = bm
		aq = r
		aw = u
		ax = ab
		aA = af
		P = F
		ar = x
		as = z
		at = A
		au = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	gu = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gu
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[88]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(cG))) = r
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	gw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = gw + 32
	gx = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = gx + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cG
	if int32(uint32(gv)>>3)&1 != 0 {
		goto bK
	}
	bn = cF
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bo = bn
	goto ab
bK:
	bn = cH
	goto bL
ac:
	bp = 0
	gz = m.G1
	if gz == 2 {
		goto bM
	}
	bq = 4732
	br = c
	bs = 4733
	aS = c
	cJ = bp
	cK = bp
bN:
	gK = m.G1
	if gK == 2 {
		goto bO
	}
	cL = bp
bP:
	gR = m.G1
	if gR == 0 {
		goto bQ
	}
	bu = cJ
	bv = cK
bR:
	gT = m.G1
	cN = 0
	if base.B2i32(gT == cN)|base.B2i32(cL == cN) != 0 {
		goto bS
	}
	cO = aS
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		Q = y
		R = g
		S = bo
		T = r
		ac = u
		ad = ab
		ag = af
		U = F
		V = x
		W = z
		X = A
		Y = B
		Z = 3
		goto a
	}
	aT = cP
	goto ad
bM:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 24
	gD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(N)))
	gF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bq = gE
	br = gF
	bs = gG
	aS = gH
	cJ = gJ
	cK = gI
	goto bN
bV:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bu
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cP = 0
	goto n
bO:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cL = gQ
	goto bP
bQ:
	gS = m.G0
	bt = gS - 16
	m.G0 = bt
	m.StepsLeft = b - 1
	cM = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cM
	bu = cM
	bv = bt
	goto bR
bS:
	m.StepsLeft = b - 1
	gU = Fn5306(m, bu, bq, br, bs, aS)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto bV
	}
	cO = gU
	goto bT
bU:
	m.G0 = bv + 16
	cP = cO
	goto n
ae:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(C == 4) != 0 {
		goto bW
	}
	av = ab
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	c0 = aT
bZ:
	c1 = c0
	aZ = av
	goto af
bW:
	bw = 0
	g9 = m.G1
	if g9 == 2 {
		goto b0
	}
	cS = bw
	cT = bw
b1:
	hg = m.G1
	if hg == 2 {
		goto b2
	}
	bx = bw
b3:
	hn = m.G1
	if hn == 0 {
		goto b4
	}
	aU = cS
	s = cT
b5:
	hp = m.G1
	cU = 0
	if base.B2i32(hp == cU)|base.B2i32(bx == cU) != 0 {
		goto b6
	}
	bz = aU
b7:
	hs = m.G1
	if hs != 0 {
		goto b8
	}
	bA = base.B2i32(bz == 0)
b9:
	ht = m.G1
	if ht == 0 {
		goto ca
	}
	bB = bA
cb:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bx == 1) != 0 {
		goto cc
	}
o:
	hw = m.G1
	if hw == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hG = m.G1
	if hG == 1 {
		Q = y
		R = g
		S = aT
		T = r
		ac = u
		ad = ab
		ag = af
		U = F
		V = x
		W = z
		X = A
		Y = B
		Z = 4
		goto a
	}
	av = dI
	goto bX
b0:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cR)))
	hf = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = hf
	cT = he
	goto b1
q:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cX
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = s
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cW
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	dI = 0
	goto p
b2:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bx = hm
	goto b3
b4:
	ho = m.G0
	by = ho - 32
	m.G0 = by
	aU = by + 16
	s = by
	goto b5
b6:
	m.StepsLeft = b - 1
	hq = Fn12500(m, 28457792, aU)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		cW = aU
		cX = 0
		goto q
	}
	bz = hq
	goto b7
b8:
	bA = bz
	goto b9
ca:
	if bA != 0 {
		goto o
	}
	bB = s + 16
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10387(m, bB)
	a = m.M
	b = m.StepsLeft
	cV = 1
	hv = m.G1
	if hv == cV {
		cW = bB
		cX = cV
		goto q
	}
	goto o
cd:
	h9 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	dC = 0
	m.StepsLeft = b - 1
	Fn12786(m, s, h9, dC, 1000000000, dC)
	a = m.M
	b = m.StepsLeft
	ia = int64(*(*int32)(unsafe.Add(a, uint32(s)+24)))
	dD = *(*int64)(unsafe.Add(a, uint32(s)))
	ib = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + 32
	dE = ia + dD
	dF = -1
	if uint64(dE) < uint64(dD) {
		goto ce
	}
	dG = dE
cf:
	if ib != 0 {
		goto cg
	}
	dH = dG
ch:
	dI = dH
	goto p
ce:
	dG = dF
	goto cf
cg:
	dH = dF
	goto ch
bY:
	cZ = base.B2i32(uint64(u) <= uint64(av))
	if uint64(u) <= uint64(av) {
		c2 = cZ
		bP = av
		goto ah
	}
	c0 = cZ
	goto bZ
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if bC == 0 {
		bm = bC
		ab = aZ
		goto Z
	}
	bD = y
	aW = bC
	bE = r
	bQ = aZ
	bF = F
	bG = z
	bH = A
	bI = B
	goto h
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c3 = base.B2i32(aV == 0)
	if aV == 0 {
		an = c3
		ao = g
		ap = aV
		aq = r
		aw = u
		ax = bP
		aA = af
		P = F
		ar = x
		as = z
		at = A
		au = B
		goto d
	}
	c4 = c3
	c5 = aV
	goto aj
ak:
	hL = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bJ = j + 24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	c6 = hL + bK<<2
	hM = *(*int32)(unsafe.Add(a, uint32(c6)))
	bL = aW - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto ci
	}
	c8 = c6
	c9 = 0
cj:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c9
	da = c8
	db = bJ
	dc = bL
	dd = bK
	de = hM
	goto al
ci:
	c7 = bK + 1
	hN = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hO = base.I32_rem_s(c7, hN)
	c8 = c7
	c9 = hO
	goto cj
am:
	m.G0 = c + 48
	m.StepsLeft = b
	return P
ao:
	hR = *(*int32)(unsafe.Add(a, _consts[89]))
	bM = hR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5089(m, bM, 25166263, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		Q = bM
		R = dg
		S = dh
		T = di
		ac = dJ
		ad = dK
		ag = dM
		U = dj
		V = dk
		W = dl
		X = dm
		Y = dn
		Z = 5
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10213(m *base.Module, l0 int32, l1 int32) {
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
	cF = Fn10101(m, f, bm)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[90]))
	aa = c4
	E = br
	goto am
an:
	aJ = 0
	m.StepsLeft = b - 1
	c6 = Fn11085(m, Z, aa, aJ, aJ)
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
	da = *(*int32)(unsafe.Add(a, _consts[91]))
	ac = da
	goto as
at:
	aL = 1
	m.StepsLeft = b - 1
	dc = Fn10905(m, Z, ac, aL, E)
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
	Fn10139(m, L)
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
	dx = Fn12501(m, 28457796, aO, aO, aO)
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
	dD = Fn12501(m, 28457796, aU, aU, aU)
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
	dO = Fn10101(m, h, bU)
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
	ee = *(*int32)(unsafe.Add(a, _consts[90]))
	ao = ee
	Q = bY
	goto aJ
aK:
	a1 = 0
	m.StepsLeft = b - 1
	eg = Fn11085(m, an, ao, a1, a1)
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
	ek = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = ek
	goto aP
aQ:
	a3 = 1
	m.StepsLeft = b - 1
	em = Fn10905(m, an, aq, a3, Q)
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
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, d, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, g, h, j, C, e, aM, aN, aO, aP, ae, af, bV, bW, bX int32
	var bY, bZ, b0, b1, n, b2, b3, ag, ah, b4, c, ai, i, k, b5, aQ int32
	var aj, aR, aS, b6, aT, aU, aV, aW, J, K, ak, b7, b8, al, aX, aY int32
	var b9, ca, L, N, D, cb, aZ, cc, cd, O, ce, cf, cg, ch, P, Q int32
	var ci, a0, cj, a1, a2, R, E, S, p, o, ck, cl, a3, cm, am, cn int32
	var a4, an, T, q, U, co, a5, cp, cq, cr, cs, ct, a6, cu, cv, V int32
	var a7, cw, cx, ao, cy, cz, cA, cB, cC, cD, cE, cF, a8, cG, cH, a9 int32
	var cI, cJ, cK, cL, cM, cN, cO, ba, cP, cQ, cR, bb, cS, bc, cT, cU int32
	var bd, cV, ap, cW, cX, cY, aq, cZ, be, bf, W, bg, c0, c1, c2, bh int32
	var c3, c4, bi, c5, X, F, c6, c7, bj, bk, bl, bm, bn, bo, ar, Y int32
	var G, as, at, H, c8, au, c9, av, bp, aw, da, bq, db, br, bs, bt int32
	var dc, dd, ax, de, bu, bv, bw, ay, r, az, aA, df, bx, dg, dh, aB int32
	var di, dj, dk, dl, dm, aC, aD, dn, Z, do, dp, dq, dr, ds, aa, dt int32
	var du, dv, dw, ab, by, bz, aE, dx, dy, dz, dA, dB, dC, dD, aF, dE int32
	var dF, bA, dG, ac, I, dH, bB, aG, dI, dJ, aH, dK, aI, dL, dM, aJ int32
	var dN, aK, dO, dP, dQ, bC, bD, bE, dR, dS, dT, dU, dV, dW, ad, dX int32
	var dY, dZ, d0, d1, aL, d2, s, t, u, v, w, x, y, z, A, B int32
	var d3, d4, d5, d6, d7, d8, f, d9, ea, eb int32
	_ = dO
	l = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	g = l0
	h = l1
	j = l2
	C = l3
	e = l4
	aM = l
	aN = l
	aO = l
	aP = l
	ae = l
	af = l
l:
	bV = m.G1
	if bV == 2 {
		goto m
	}
	n = l
n:
	b2 = m.G1
	if b2 == 0 {
		goto o
	}
	c = aM
	ai = aN
	i = aO
	k = aP
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	J = ai
	K = ae
	ak = af
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	N = J
	D = K
t:
	cb = m.G1
	aZ = 0
	if base.B2i32(cb == aZ)|base.B2i32(n == aZ) != 0 {
		goto u
	}
	O = N
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	P = O
	Q = D
c:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	R = j
	E = C
	S = P
	p = Q
	o = ak
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	am = R
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	T = am
	q = E
	U = S
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	bc = T
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	ap = bc
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	aq = U
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	bk = g
	bl = h
	bm = ap
	bn = q
	bo = c
K:
	ar = bk
	Y = bl
	G = bm
	as = bn
	at = bo
	H = aq
d:
	c8 = m.G1
	if c8 != 0 {
		goto L
	}
	au = e & 1
M:
	c9 = m.G1
	if c9 == 0 {
		goto N
	}
	ay = au
	r = as
	az = e
	aA = at
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
	aB = ay
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	aD = aA
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(n == 5) != 0 {
		goto T
	}
b:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
V:
	aL = H
e:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 44
	bJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bK
	h = bU
	j = bL
	C = bM
	e = bN
	aM = bO
	aN = bP
	aO = bQ
	aP = bR
	ae = bS
	af = bT
	goto l
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = B
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 44
	m.StepsLeft = b
	return 0
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto n
o:
	b3 = m.G0
	ag = b3 - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	c = b4
	ai = base.B2i32(e&8 == 0)
	i = ag
	k = ah
	goto p
q:
	if ai != 0 {
		aV = ae
		aW = af
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+180)))
	aj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 0
	aS = base.B2i32(aj&8192 == aR)
	if aS == aR {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aT = b6
Y:
	if aT == 0 {
		aV = aj
		aW = aS
		goto f
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = aU
	aL = aU
	goto e
f:
	J = base.B2i32(e&4 == 0)
	K = aV
	ak = aW
	goto r
X:
	aT = int32(uint32(aj)>>15) & 127
	goto Y
s:
	if J != 0 {
		P = J
		Q = K
		goto c
	}
	b8 = m.G0
	al = b8 - 16
	m.G0 = al
	m.StepsLeft = b - 1
	aX = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aY+248)))
	if b9 == 0 {
		goto Z
	}
	L = 2
aa:
	m.G0 = al + 16
	if L == 2 {
		P = L
		Q = K
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	N = L
	D = i + 8
	goto t
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(aY+244)))
	L = ca
	goto aa
u:
	m.StepsLeft = b - 1
	cc = Fn9248(m, N, g, h, j, C, e, D)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		s = g
		t = h
		u = j
		v = C
		w = e
		x = c
		y = N
		z = D
		A = ak
		B = 0
		goto a
	}
	O = cc
	goto v
w:
	cf = base.B2i32(O == 10)
	if O == 10 {
		P = cf
		Q = D
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = ch
	goto e
x:
	a0 = 0
	cj = base.B2i32(j == -1)
	if j == -1 {
		goto ab
	}
	a1 = j
ac:
	if j == -1 {
		goto ad
	}
	a2 = C
ae:
	R = a1
	E = a2
	S = a0
	p = cj
	o = i + 8
	goto y
ab:
	a1 = a0
	goto ac
ad:
	a2 = c
	goto ae
z:
	m.StepsLeft = b - 1
	cl = Fn10223(m, c, o, R, E, e)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cm = m.G1
	if cm == a3 {
		s = g
		t = h
		u = R
		v = E
		w = e
		x = c
		y = S
		z = p
		A = o
		B = a3
		goto a
	}
	am = cl
	goto A
B:
	if am != 0 {
		a4 = c + 24
		an = *(*int32)(unsafe.Add(a, uint32(a4)))
		*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92]))) = 0
		T = an + 112
		q = a4
		U = an
		goto C
	}
	ar = g
	Y = h
	G = 0
	as = E
	at = c
	H = S
	goto d
D:
	a5 = 0
	cp = m.G1
	if cp == 2 {
		goto af
	}
	V = T
	a7 = a5
ag:
	cw = m.G0
	cx = m.G1
	if cx != 0 {
		goto ah
	}
	ao = cw
ai:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	a8 = a5
ak:
	if base.B2i32(cy == 0)|base.B2i32(a8 == 0) != 0 {
		goto al
	}
	a9 = V
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		s = g
		t = h
		u = T
		v = q
		w = e
		x = c
		y = U
		z = p
		A = o
		B = 2
		goto a
	}
	bc = bb
	goto E
ao:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = V
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ao
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	bb = 0
	goto g
af:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	V = cu
	a7 = cv
	goto ag
ah:
	ao = a7
	goto ai
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a8 = cF
	goto ak
al:
	m.StepsLeft = b - 1
	cG = Fn12429(m, V)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ao
	}
	a9 = cG
	goto am
an:
	m.G0 = ao
	bb = a9
	goto g
F:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = cU + 104
	cV = m.G0
	*(*int32)(unsafe.Add(a, uint32(bd))) = cV - 4
	ap = bd
	goto G
H:
	m.StepsLeft = b - 1
	cX = m.T0[g].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		s = g
		t = h
		u = ap
		v = q
		w = e
		x = c
		y = U
		z = p
		A = o
		B = 3
		goto a
	}
	aq = cX
	goto I
J:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c+192))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bg = W + 228
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bf != c0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	c1 = *(*int32)(unsafe.Add(a, uint32(W+244)))
	if c1 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bi = c4 + 172
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = c5 - 1
	X = c + 160
	F = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c6 = base.B2i32(F&3 != 1)
	if F&3 != 1 {
		ar = c6
		Y = W
		G = be
		as = F
		at = X
		H = aq
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	bj = c7&3 | F&252
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bj)
	bk = bj
	bl = W
	bm = be
	bn = F
	bo = X
	goto K
ap:
	*(*int32)(unsafe.Add(a, uint32(c+164))) = 0
	goto aq
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bh = c2 + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c3 | 4
	goto as
L:
	au = ar
	goto M
N:
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(av+180)))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if aw&8192 != 0 {
		goto at
	}
	da = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = da
au:
	if bq == 0 {
		goto av
	}
	bt = av + 160
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dd = dc & 127
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(dd)
	ax = k + 16
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = de | 2
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu
	bv = bu
	bw = ax
aw:
	ay = bv
	r = av
	az = aw
	aA = bw
	goto O
at:
	bq = int32(uint32(aw)>>15) & 127
	goto au
av:
	db = *(*int32)(unsafe.Add(a, uint32(k+16)))
	br = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bs = db & (br ^ -1)
	if bs != 0 {
		bv = bs
		bw = br
		goto aw
	}
	goto b
P:
	bx = 1
	m.StepsLeft = b - 1
	dg = Fn10101(m, r, bx)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bx {
		s = ay
		t = Y
		u = G
		v = r
		w = az
		x = aA
		y = H
		z = p
		A = o
		B = 4
		goto a
	}
	aB = dg
	goto Q
R:
	if aB == 0 {
		goto ax
	}
ay:
	dl = *(*int32)(unsafe.Add(a, uint32(r+248)))
	if dl == 0 {
		goto az
	}
	aC = 2
aA:
	if aC == 2 {
		goto b
	}
	aD = aC
	goto S
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if dj&(dk^-1)&10 == 0 {
		goto b
	}
	goto ay
az:
	dm = *(*int32)(unsafe.Add(a, uint32(r+244)))
	aC = dm
	goto aA
T:
	Z = 0
	do = m.G1
	if do == 2 {
		goto aB
	}
	ab = aD
	by = Z
	bz = Z
	aE = Z
aC:
	dx = m.G1
	if dx == 2 {
		goto aD
	}
	aF = Z
aE:
	dE = m.G1
	if dE == 0 {
		goto aF
	}
	ac = by
	I = bz
aG:
	dH = m.G1
	bB = 0
	if base.B2i32(dH == bB)|base.B2i32(aF == bB) != 0 {
		goto aH
	}
	aH = ac
aI:
	dK = m.G1
	if dK != 0 {
		goto aJ
	}
	aI = base.B2i32(aH != 10)
aK:
	dL = m.G1
	if dL == 0 {
		goto aL
	}
	aJ = aH
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aF == 1) != 0 {
		goto aN
	}
h:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		s = aB
		t = Y
		u = G
		v = r
		w = az
		x = aD
		y = H
		z = p
		A = o
		B = 5
		goto a
	}
	goto b
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	du = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = dt
	by = dw
	bz = du
	aE = dv
	goto aC
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bE
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bD
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	goto i
aD:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aF = dD
	goto aE
aF:
	dF = m.G0
	bA = dF - 16
	m.G0 = bA
	dG = *(*int32)(unsafe.Add(a, _consts[90]))
	ac = dG
	I = bA
	goto aG
aH:
	aG = 0
	m.StepsLeft = b - 1
	dI = Fn11085(m, ab, ac, aG, aG)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bC = ac
		bD = aE
		bE = aG
		goto j
	}
	aH = dI
	goto aI
aJ:
	aI = aE
	goto aK
aL:
	if aI != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	dM = *(*int32)(unsafe.Add(a, _consts[91]))
	aJ = dM
	goto aM
aN:
	aK = 1
	m.StepsLeft = b - 1
	dO = Fn10905(m, ab, aJ, aK, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == aK {
		bC = aJ
		bD = aI
		bE = aK
		goto j
	}
	goto h
aO:
	m.G0 = I + 16
	goto i
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	goto V
W:
	m.G0 = i + 16
	m.StepsLeft = b
	return aL
}
func Fn10496(m *base.Module, l0 int32, l1 int32) int32 {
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
	du = Fn9639(m, ao)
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
	Fn9644(m, ap)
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
	dF = Fn4260(m, ar, aq, as, 0, H, 7)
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
	Fn4267(m, at)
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
	d0 = Fn10404(m, J)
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
	Fn10481(m, aB, 3, aC, j)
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
	eu = Fn7694(m, aD)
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
	eO = Fn4251(m, e, aG, b7, 8, 0, 64)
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
	Fn10389(m, aH, O, c)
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
		fd = *(*int32)(unsafe.Add(a, _consts[93]))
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
	ff = Fn4226(m, aK, 2, ci)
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
	fU = Fn9639(m, aS)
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
	Fn9644(m, aT)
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
	f5 = Fn4260(m, aV, aU, aW, 0, R, 7)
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
	Fn4267(m, aX)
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
	gs = Fn7474(m, y)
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
	gw = *(*int32)(unsafe.Add(a, _consts[23]))
	a7 = gw
	goto au
av:
	m.StepsLeft = b - 1
	Fn5089(m, a7, 25274484, 0)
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
func Fn10508(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, y, aZ, a0, a1, a2, c, aj, ak, al, a3 int32
	var a4, a5, a6, a7, a8, a9, d, ba, bb, am, an, k, q, o, bc, p int32
	var ao, ap, bd, aq, ar, e, R, be, as, z, bf, at, au, av, A, bg int32
	var aw, ax, bh, bi, S, bj, l, B, bk, C, bl, T, bm, bn, D, bo int32
	var ay, bp, bq, az, U, E, br, bs, aA, f, aB, bt, r, bu, aC, F int32
	var bv, aD, aE, aF, G, bw, bx, by, V, bz, n, s, bA, bB, aG, bC int32
	var bD, H, bE, bF, bG, aH, W, I, bH, aI, aJ, aK, X, bI, aL, t int32
	var J, bJ, aM, bK, bL, bM, aN, aO, bN, aP, Y, Z, bO, bP, K, bQ int32
	var bR, bS, aQ, aa, ab, bT, bU, L, bV, bW, bX, aR, ac, ad, bY, bZ int32
	var N, b0, b1, b2, aS, ae, af, b3, b4, O, b5, b6, b7, aT, ag, ah int32
	var b8, b9, P, ca, cb, cc, u, v, w, cd, ce, ai, cf, cg, ch, g int32
	var h, i, j, ci, cj, ck, cl, cm, cn, Q, co, cp, cq int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto e
	}
	c = l0
	aj = x
	ak = x
	al = x
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	d = x
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	k = aj
	q = ak
	o = al
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	e = k
	R = q
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	z = R
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	A = z
p:
	bg = m.G1
	aw = 0
	if base.B2i32(bg == aw)|base.B2i32(d == aw) != 0 {
		goto q
	}
	S = e
r:
	bj = m.G1
	if bj == 0 {
		U = A
		E = S >> 1
		goto s
	}
	l = S
	B = A
c:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = B
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	D = C
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	az = l
y:
	U = D
	E = az
s:
	br = m.G1
	if br == 0 {
		goto z
	}
	aA = E
A:
	f = aA
	aB = U
B:
	bt = m.G1
	if bt != 0 {
		goto C
	}
	r = base.B2i32(f&1 == 0)
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	F = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	G = F
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	V = f
J:
	bz = m.G1
	if bz == 0 {
		W = G
		I = V >> 1
		goto K
	}
	n = V
	s = G
d:
	bA = m.G1
	if bA == 0 {
		goto L
	}
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	H = s
O:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	aH = n
Q:
	W = H
	I = aH
K:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aJ = I
S:
	aK = aJ
	X = W
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	t = c
	J = aK
V:
	bJ = m.G1
	if t != 0 {
		goto W
	}
	aM = 1
X:
	if aM != 0 {
		goto Y
	}
	aO = t
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	aP = aO
	Y = J
	Z = X
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	K = aP
ad:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	aQ = K
	aa = Y
	ab = Z
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	L = aQ
aj:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	aR = L
	ac = aa
	ad = ab
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	N = aR
ap:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	aS = N
	ae = ac
	af = ad
at:
	b3 = m.G1
	if b3 == 0 {
		goto au
	}
	O = aS
av:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	aT = O
	ag = ae
	ah = af
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
	P = aT
aB:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
aD:
	cc = m.G1
	if cc == 0 {
		goto aE
	}
	u = P
	v = ag
	w = ah
b:
	cd = m.G1
	if cd == 0 {
		goto aF
	}
	ai = u
aG:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 12) != 0 {
		goto aH
	}
aI:
	ch = m.G1
	if ch == 0 {
		goto aJ
	}
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aZ
	aj = a2
	ak = a0
	al = a1
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d = a9
	goto h
i:
	bb = m.G0
	am = bb - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = an
	q = base.B2i32(uint32(int32(uint32(an)>>9)&15-13) <= 4294967283)
	o = am
	goto j
k:
	if q != 0 {
		aP = c
		Y = k
		Z = q
		goto ab
	}
	if k&253952 == 0 {
		aQ = c
		aa = k
		ab = q
		goto ah
	}
	p = int32(uint32(k)>>18) & 31
	if 25 <= uint32(p) {
		aR = c
		ac = k
		ad = p
		goto an
	}
	ao = base.B2i32(p == 24)
	if p == 24 {
		goto aK
	}
	ap = 59
aL:
	if uint32(ap) < uint32(int32(uint32(k)>>23)&63) {
		aS = c
		ae = ao
		af = p
		goto at
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if p == 24 {
		goto aM
	}
	aq = 60
aN:
	if uint32(aq) < uint32(bd&63) {
		aT = c
		ag = ao
		ah = p
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = ar
	R = base.B2i32(ar&1 == 0)
	goto l
aK:
	ap = 0
	goto aL
aM:
	aq = 0
	goto aN
m:
	if R != 0 {
		z = base.B2i32(e == 0)
		goto n
	}
	as = base.B2i32(0 < e)
	if 0 < e {
		f = e
		aB = as
		goto B
	}
	u = c
	v = e
	w = as
	goto b
o:
	if z != 0 {
		l = e
		B = z
		goto c
	}
	at = e & 2
	if at != 0 {
		l = e
		B = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		l = e
		B = av
		goto c
	}
	A = av
	goto p
q:
	ax = 1
	m.StepsLeft = b - 1
	bh = Fn4288(m, e, ax)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == ax {
		g = c
		h = e
		i = A
		j = 0
		goto a
	}
	S = bh
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	C = o + 16
	goto u
v:
	T = 1
	m.StepsLeft = b - 1
	bm = Fn10905(m, l, 135, T, C)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == T {
		g = c
		h = l
		i = C
		j = T
		goto a
	}
	D = bm
	goto w
x:
	ay = 1
	m.StepsLeft = b - 1
	bp = Fn4241(m, D, l, ay)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ay {
		g = c
		h = l
		i = D
		j = 2
		goto a
	}
	az = bp
	goto y
z:
	if E < 0 {
		u = c
		v = E
		w = U
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = bs
	goto A
C:
	r = aB
	goto D
E:
	if r != 0 {
		F = base.B2i32(f == 0)
		goto F
	}
	aC = base.B2i32(2000000001 <= f)
	if 2000000001 <= f {
		u = c
		v = aC
		w = r
		goto b
	}
	aK = aC
	X = r
	goto T
G:
	if F != 0 {
		n = f
		s = F
		goto d
	}
	aD = f & 2
	if aD != 0 {
		n = f
		s = aD
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		n = f
		s = aF
		goto d
	}
	G = aF
	goto H
I:
	m.StepsLeft = b - 1
	bx = Fn4288(m, f, 2000000001)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = c
		h = f
		i = G
		j = 3
		goto a
	}
	V = bx
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2000000001
	goto M
N:
	aG = 1
	m.StepsLeft = b - 1
	bC = Fn10905(m, n, 135, aG, o)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aG {
		g = c
		h = n
		i = s
		j = 4
		goto a
	}
	H = bC
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn4241(m, H, n, 2000000001)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = c
		h = n
		i = H
		j = 5
		goto a
	}
	aH = bF
	goto Q
R:
	aI = base.B2i32(0 <= I)
	if 0 <= I {
		u = c
		v = aI
		w = W
		goto b
	}
	aJ = aI
	goto S
U:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = base.B2i32(aL == 2)
	J = aL
	goto V
W:
	aM = bJ
	goto X
Y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
	aN = t
aP:
	aO = aN
	goto Z
aO:
	m.StepsLeft = b - 1
	bL = Fn10397(m, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = t
		h = J
		i = X
		j = 6
		goto a
	}
	aN = bL
	goto aP
aa:
	m.G0 = o + 32
	m.StepsLeft = b
	return
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	K = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5089(m, K, 25274623, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = K
		h = Y
		i = Z
		j = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	L = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5089(m, L, 25274390, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = L
		h = aa
		i = ab
		j = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bZ = *(*int32)(unsafe.Add(a, _consts[23]))
	N = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5089(m, N, 25274605, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = ac
		i = ad
		j = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
	O = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5089(m, O, 25274640, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = O
		h = ae
		i = af
		j = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b9 = *(*int32)(unsafe.Add(a, _consts[23]))
	P = b9
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5089(m, P, 25274703, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = P
		h = ag
		i = ah
		j = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ce = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = ce
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5089(m, ai, 25274463, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = ai
		h = v
		i = w
		j = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10746(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cH, cI, cJ, cK, cL, E, cM, cN, cO, cP, cQ, cR, e, c, bs int32
	var ac, F, d, cS, cT, cU, cV, cW, cX, cY, h, cZ, N, c0, aN, aO int32
	var ad, aP, c1, bt, aQ, c2, bu, c3, c4, bv, bw, bx, by, bz, r, c5 int32
	var c6, bA, bB, bC, bD, O, aR, s, bE, c7, bF, bG, aS, c8, aT, bH int32
	var aU, P, c9, bI, bJ, ae, da, aV, bK, aW, bL, aX, aY, af, ag, db int32
	var dc, bM, dd, f, de, df, dg, g, dh, bN, aZ, di, dj, dk, Q, dl int32
	var dm, dn, bO, a0, do, dp, dq, ah, dr, a1, ds, dt, du, dv, dw, ai int32
	var dx, dy, dz, dA, q, u, bP, bQ, dB, dC, dD, dE, dF, dG, dH, bR int32
	var dI, a2, dJ, bS, a3, dK, bT, bU, bV, aj, a4, dL, bW, dM, dN, a5 int32
	var dO, dP, dQ, bX, dR, bY, bZ, dS, dT, dU, dV, dW, dX, dY, ak, dZ int32
	var d0, d1, R, d2, i, d3, d4, S, b0, d5, a6, d6, d7, d8, d9, ea int32
	var al, eb, ec, ed, ee, v, w, b1, b2, ef, eg, eh, ei, ej, ek, el int32
	var a7, em, b3, en, a8, b4, eo, b5, ep, b6, b7, b8, am, a9, ba, eq int32
	var b9, er, es, an, et, bb, eu, ev, ca, cb, ew, ex, ey, ez, eA, eB int32
	var ao, eC, eD, eE, cc, eF, ap, eG, aq, eH, eI, eJ, eK, eL, ar, eM int32
	var eN, eO, eP, x, as, cd, ce, eQ, eR, eS, eT, eU, eV, eW, G, eX int32
	var eY, cf, eZ, cg, bc, ch, T, e0, ci, e1, at, e2, au, e3, cj, e4 int32
	var bd, e5, e6, ck, e7, av, e8, e9, fa, fb, be, fc, fd, fe, bf, ff int32
	var fg, fh, U, V, fi, fj, fk, fl, fm, fn, aw, fo, fp, fq, fr, fs int32
	var cl, ft, W, fu, cm, cn, fv, ax, bg, fw, ay, fx, fy, fz, fA, fB int32
	var H, fC, fD, fE, fF, fG, fH, bh, az, bi, co, cp, cq, fI, fJ, fK int32
	var fL, fM, fN, fO, cr, fP, fQ, bj, fR, fS, cs, ct, aA, bk, bl, bm int32
	var bn, fT, cu, cv, fU, fV, cw, fW, fX, fY, fZ, f0, f1, f2, I, f3 int32
	var f4, f5, cx, f6, t, f7, cy, X, Y, f8, f9, ga, aB, gb, gc, gd int32
	var ge, gf, aC, gg, gh, gi, gj, y, aD, cz, cA, gk, gl, gm, gn, gp int32
	var gq, gr, J, gs, gt, cB, gu, cC, bo, cD, Z, gv, cE, gw, aE, gx int32
	var aF, gy, cF, gz, bp, gA, gB, cG, gC, aG, gD, gE, gF, gG, bq, gH int32
	var gI, gJ, br, gK, gL, gM, aa, ab, gN, gO, gP, gQ, gR, gS, aH, gT int32
	var gU, gV, gW, z, A, B, C, D, gX, aI, aJ, aK, aL, aM, gY, gZ int32
	var g0, j, k, l, n, o, p, g1, g2, g3, g4, g5, g6, K, g7, g8 int32
	var g9 int32
	L = 0
	cH = m.G1
	if cH == 2 {
		goto t
	}
	e = l0
	c = l1
	bs = L
	ac = L
	F = L
	d = L
u:
	cS = m.G1
	if cS == 2 {
		goto v
	}
	h = L
w:
	cZ = m.G1
	if cZ != 0 {
		goto x
	}
	N = base.B2i32(e == 0)
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	ad = N
	aP = ac
A:
	c1 = m.G1
	if ad != 0 {
		goto B
	}
	bt = 1
C:
	aQ = 0
	c2 = m.G1
	if base.B2i32(c2 == aQ)|base.B2i32(h == aQ) != 0 {
		goto D
	}
	bu = aQ
E:
	if bu != 0 {
		goto F
	}
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	by = ad
	bz = aP
	r = F
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	af = by
	ag = bz
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	f = r
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	g = af
O:
	dh = m.G1
	if dh == 0 {
		goto P
	}
	aZ = ag
Q:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	Q = aZ
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	a0 = Q
W:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	ah = a0
Y:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	i = ah
aa:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto ab
	}
	S = base.B2i32(i&67108864 == 0)
ac:
	if S != 0 {
		goto ad
	}
	b0 = 1
ae:
	if b0 != 0 {
		goto af
	}
	cl = c
ag:
	ft = m.G1
	if ft == 0 {
		goto ah
	}
	ax = cl
	bg = S
ai:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 9) != 0 {
		goto aj
	}
	t = ax
ak:
	f7 = m.G1
	if f7 == 0 {
		goto al
	}
	X = g
	Y = bg
am:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 10) != 0 {
		goto an
	}
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(h == 11) != 0 {
		goto ap
	}
aq:
	z = t
	A = X
	B = i
	C = f
	D = Y
b:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
	aI = z
	aJ = A
	aK = B
	aL = C
	aM = D
g:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 12) != 0 {
		goto as
	}
at:
	g0 = m.G1
	if g0 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
t:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = cM
	c = cR
	bs = cN
	ac = cO
	F = cP
	d = cQ
	goto u
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = p
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	m.StepsLeft = b
	return
v:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto w
x:
	N = bs
	goto y
z:
	if N != 0 {
		aI = c
		aJ = N
		aK = ac
		aL = F
		aM = d
		goto g
	}
	if e&3 != 0 {
		aI = c
		aJ = N
		aK = ac
		aL = F
		aM = d
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = aN & 2048
	if aO != 0 {
		aI = c
		aJ = aN
		aK = aO
		aL = F
		aM = d
		goto g
	}
	ad = base.B2i32(aN&16415 != 16389)
	aP = aO
	goto A
B:
	bt = c1
	goto C
D:
	bu = bt
	goto E
F:
	m.StepsLeft = b - 1
	Fn9588(m, e)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = ad
		l = aP
		n = F
		o = d
		p = 0
		goto a
	}
	goto G
H:
	bv = 0
	bw = base.B2i32(c == bv)
	bx = base.B2i32(c&3 != bv)
	by = bw
	bz = bx
	r = bw | bx
	goto I
J:
	if r == 0 {
		goto av
	}
	bA = base.I32_rotl(c, int32(31))
	bB = base.B2i32(5 < uint32(bA))
	bC = 1
	if bC<<(uint(bA)%32)&43 != 0 {
		goto aw
	}
	bD = bC
ax:
	if bD == 0 {
		ae = bB
		goto f
	}
	O = c&1 | 20
ay:
	aR = base.B2i32(uint32(O) < 4)
	if uint32(O) < 4 {
		z = c
		A = O
		B = aR
		C = r
		D = d
		goto b
	}
	if O == 26 {
		goto az
	}
	if r != 0 {
		ae = aR
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = base.B2i32(P&31 != 26)
	if P&31 != 26 {
		ae = c9
		goto f
	}
	bI = base.B2i32(P&127002 == 53274)
	if P&127002 == 53274 {
		ae = bI
		goto f
	}
	if P&131072 != 0 {
		goto aA
	}
	bJ = 1610612736
aB:
	aV = bI
	bK = bJ
aC:
	aW = bK & 67633151
	if aW != 0 {
		aX = aW
		aY = aV
		goto h
	}
	z = c
	A = aW
	B = aV
	C = r
	D = d
	goto b
h:
	af = aX
	ag = aY
	goto K
aD:
	bL = base.B2i32(s&131072 == 0)
	if s&131072 == 0 {
		z = c
		A = bL
		B = bE
		C = r
		D = d
		goto b
	}
	aX = bL
	aY = bE
	goto h
f:
	da = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aV = ae
	bK = da
	goto aC
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	O = c6 & 31
	goto ay
aw:
	bD = bB
	goto ax
az:
	if r != 0 {
		aS = aR
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.B2i32(s&127007 == 53274)
	if s&127007 == 53274 {
		goto aD
	}
	c7 = base.B2i32(s&31 != 26)
	if s&31 != 26 {
		aS = c7
		goto i
	}
	bF = base.B2i32(s&127002 == 53274)
	if s&127002 == 53274 {
		aS = bF
		goto i
	}
	if s&131072 != 0 {
		goto aE
	}
	bG = 1610612736
aF:
	aT = bF
	bH = bG
aG:
	aU = bH & 67633151
	if aU != 0 {
		aX = aU
		aY = aT
		goto h
	}
	z = c
	A = aU
	B = aT
	C = r
	D = d
	goto b
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aT = aS
	bH = c8
	goto aG
aE:
	bG = 1879048193
	goto aF
aA:
	bJ = 1879048193
	goto aB
L:
	m.StepsLeft = b - 1
	dc = Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dd = m.G1
	if dd == bM {
		j = c
		k = af
		l = ag
		n = r
		o = d
		p = bM
		goto a
	}
	f = dc
	goto M
N:
	m.StepsLeft = b - 1
	df = Fn10700(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		j = c
		k = af
		l = ag
		n = f
		o = d
		p = 2
		goto a
	}
	g = df
	goto O
P:
	bN = base.B2i32(g == 0)
	if g == 0 {
		z = c
		A = g
		B = bN
		C = f
		D = d
		goto b
	}
	aZ = bN
	goto Q
R:
	m.StepsLeft = b - 1
	dj = Fn10747(m, g)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = c
		k = g
		l = aZ
		n = f
		o = d
		p = 3
		goto a
	}
	Q = dj
	goto S
T:
	m.StepsLeft = b - 1
	Fn10702(m, e)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		j = c
		k = g
		l = Q
		n = f
		o = d
		p = 4
		goto a
	}
	goto U
V:
	bO = base.B2i32(Q == 0)
	if Q == 0 {
		z = c
		A = g
		B = bO
		C = f
		D = d
		goto b
	}
	a0 = bO
	goto W
X:
	m.StepsLeft = b - 1
	dp = Fn9364(m, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = c
		k = g
		l = a0
		n = f
		o = d
		p = 5
		goto a
	}
	ah = dp
	goto Y
Z:
	a1 = 0
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	q = ah
	u = f
	bP = a1
	bQ = a1
aI:
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	bR = a1
aK:
	dI = m.G1
	if dI != 0 {
		goto aL
	}
	a2 = q & 67108864
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	a3 = a2
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	aj = a3
	a4 = bQ
aQ:
	dL = m.G1
	bW = 0
	if base.B2i32(dL == bW)|base.B2i32(bR == bW) != 0 {
		goto aR
	}
	a5 = aj
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	bY = q
aW:
	bZ = bY
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d2 = m.G1
	if d2 == 1 {
		j = c
		k = g
		l = ah
		n = f
		o = d
		p = 6
		goto a
	}
	i = R
	goto aa
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	q = dx
	u = dy
	bP = dz
	bQ = dA
	goto aI
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a4
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	R = 0
	goto c
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bR = dH
	goto aK
aL:
	a2 = bP
	goto aM
aN:
	if a2 != 0 {
		bZ = q
		goto aX
	}
	if u&67108864 == 0 {
		a3 = base.B2i32(u&268435456 == 0)
		goto aO
	}
	if q&268435456 != 0 {
		goto a0
	}
	bS = 67108864
a1:
	R = q&1677197312 | bS
	goto c
a0:
	bS = 335544321
	goto a1
aP:
	if a3 != 0 {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, _consts[94]))
	bU = 524287
	bV = 20
	aj = u&bU*bV + bT
	a4 = bT + q&bU*bV
	goto aQ
aR:
	m.StepsLeft = b - 1
	dM = Fn9379(m, a4, aj)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	a5 = dM
	goto aS
aT:
	if a5 != 0 {
		goto a2
	}
	if q&268435456 != 0 {
		goto a3
	}
	bX = 67108864
a4:
	R = (q|u)&1677197312 | bX
	goto c
a2:
	dP = *(*int32)(unsafe.Add(a, _consts[94]))
	dQ = base.I32_div_s(a5-dP, int32(20))
	R = dQ | q&1677197312
	goto c
a3:
	bX = 335544321
	goto a4
aV:
	bY = q&2079850496 | u&524287
	goto aW
aY:
	R = bZ
	goto c
ab:
	S = d
	goto ac
ad:
	b0 = d3
	goto ae
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
		goto a5
	}
	ap = c
a6:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 8) != 0 {
		goto a7
	}
a8:
	fs = m.G1
	if fs == 0 {
		goto a9
	}
	cl = ap
	goto ag
a5:
	a6 = 0
	d6 = m.G1
	if d6 == 2 {
		goto ba
	}
	v = e
	w = c
	b1 = a6
	b2 = a6
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	a7 = a6
bd:
	em = m.G1
	if em == 0 {
		goto be
	}
	a9 = b1
	ba = b2
bf:
	eq = m.G1
	b9 = 0
	if base.B2i32(eq == b9)|base.B2i32(a7 == b9) != 0 {
		goto bg
	}
	an = v
bh:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(a7 == 1) != 0 {
		goto bi
	}
bj:
	ev = m.G1
	if ev == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eF = m.G1
	if eF == 1 {
		j = c
		k = g
		l = i
		n = f
		o = S
		p = 7
		goto a
	}
	ap = cc
	goto a6
ba:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(al)))
	ec = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(al)+4))
	v = eb
	w = ee
	b1 = ec
	b2 = ed
	goto bb
o:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cb
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cc = 0
	goto n
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	a7 = el
	goto bd
be:
	b3 = 0
	if w != 0 {
		goto bl
	}
	b6 = b3
bm:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b7&256 == 0 {
		am = b3
		goto j
	}
	b8 = 1
	if v == 0 {
		am = b8
		goto j
	}
	if v&3 != 0 {
		am = b8
		goto j
	}
	am = base.B2i32(b7&30 != 2)
j:
	a9 = b6
	ba = am
	goto bf
bl:
	en = *(*int32)(unsafe.Add(a, _consts[94]))
	if w&3 != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a8&31 != 26 {
		goto k
	}
	if a8&127002 == 53274 {
		goto k
	}
	if a8&131072 != 0 {
		goto bn
	}
	b4 = 1610612736
bo:
	b5 = b4
bp:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(en+b5&524287*20+16))))
	b6 = ep
	goto bm
k:
	eo = *(*int32)(unsafe.Add(a, uint32(w+8)))
	b5 = eo
	goto bp
bn:
	b4 = 1879048193
	goto bo
bg:
	m.StepsLeft = b - 1
	er = Fn6253(m, v, 67108864, a9, ba)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ca = v
		cb = 0
		goto o
	}
	an = er
	goto bh
bi:
	bb = 1
	m.StepsLeft = b - 1
	Fn10724(m, w, 4995, an, bb)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bb {
		ca = an
		cb = bb
		goto o
	}
	goto bj
bk:
	cc = an
	goto n
a7:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto bq
	}
	x = e
	as = ap
	cd = aq
	ce = aq
br:
	eQ = m.G1
	if eQ == 2 {
		goto bs
	}
	G = aq
bt:
	eX = m.G1
	if eX == 0 {
		goto bu
	}
	bc = cd
	ch = aq
	T = ce
bv:
	e0 = m.G1
	if e0 == 0 {
		goto bw
	}
	at = bc
bx:
	e2 = m.G1
	if e2 == 0 {
		goto by
	}
	au = at
bz:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(G == cj) != 0 {
		goto bA
	}
bB:
	bd = au
bC:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(G == 1) != 0 {
		goto bD
	}
	av = bd
bE:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(G == 2) != 0 {
		goto bF
	}
bG:
	fa = m.G1
	if fa == 0 {
		goto bH
	}
	be = av
bI:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(G == 3) != 0 {
		goto bJ
	}
	bf = be
bK:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(G == 4) != 0 {
		goto bL
	}
l:
	fh = m.G1
	if fh == 0 {
		goto bM
	}
p:
	fr = m.G1
	if fr == 1 {
		j = ap
		k = g
		l = i
		n = f
		o = S
		p = 8
		goto a
	}
	goto a8
bq:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = eM
	as = eN
	cd = eO
	ce = eP
	goto br
d:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = V
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = T
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	goto p
bs:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	G = eW
	goto bt
bu:
	eY = m.G0
	cf = eY - 16
	m.G0 = cf
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = eZ & 31
	bc = cg
	ch = base.B2i32(12 < uint32(cg))
	T = cf
	goto bv
bw:
	if ch == 0 {
		goto bN
	}
bO:
	e1 = *(*int32)(unsafe.Add(a, _consts[64]))
	at = e1
	goto bx
bN:
	ci = int32(1) << (uint(bc) % 32) & 4622
	if ci != 0 {
		be = ci
		goto bI
	}
	goto bO
by:
	if at != 0 {
		bd = at
		goto bC
	}
	au = T + 12
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn11507(m, au)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		U = au
		V = 0
		goto d
	}
	goto bB
bD:
	m.StepsLeft = b - 1
	e6 = Fn10700(m, x)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e7 = m.G1
	if e7 == ck {
		U = bd
		V = ck
		goto d
	}
	av = e6
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn10710(m, x, as, av)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		U = av
		V = 2
		goto d
	}
	goto bG
bH:
	fb = *(*int32)(unsafe.Add(a, _consts[64]))
	if fb != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11511(m, T+12)
	a = m.M
	b = m.StepsLeft
	goto l
bJ:
	m.StepsLeft = b - 1
	fd = Fn10700(m, x)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		U = be
		V = 3
		goto d
	}
	bf = fd
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10710(m, x, as, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		U = bf
		V = 4
		goto d
	}
	goto l
bM:
	m.G0 = T + 16
	goto p
a9:
	m.StepsLeft = b
	return
ah:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	fu = *(*int32)(unsafe.Add(a, _consts[94]))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(fu+i&524287*20+16))))
	if cm != 0 {
		ax = int32(uint32(W&256) >> 8)
		bg = cm
		goto ai
	}
	if W&31 != 26 {
		goto q
	}
	if W&127002 == 53274 {
		goto q
	}
	if i&268435456 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W & -131078
	m.StepsLeft = b
	return
q:
	cn = e + 8
	fv = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fv&1677197312 | i&-1744306177
	m.StepsLeft = b
	return
bP:
	*(*int32)(unsafe.Add(a, uint32(e))) = W | 131072
	m.StepsLeft = b
	return
aj:
	ay = 0
	fx = m.G1
	if fx == 2 {
		goto bQ
	}
	bh = e
	az = i
	bi = ax
	co = ay
	cp = ay
	cq = ay
bR:
	fI = m.G1
	if fI == 2 {
		goto bS
	}
	cr = ay
bT:
	fP = m.G1
	if fP == 0 {
		goto bU
	}
	aA = az
	bk = bi
	bl = co
	bm = cp
	bn = cq
bV:
	fT = m.G1
	cu = 0
	if base.B2i32(fT == cu)|base.B2i32(cr == cu) != 0 {
		goto bW
	}
	cw = aA
bX:
	fW = m.G1
	if fW == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f6 = m.G1
	if f6 == 1 {
		j = ax
		k = g
		l = i
		n = f
		o = bg
		p = 9
		goto a
	}
	t = cx
	goto ak
bQ:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 24
	fB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bh = fC
	az = fD
	bi = fE
	co = fH
	cp = fF
	cq = fG
	goto bR
bZ:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bl
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 24
	cx = 0
	goto r
bS:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cr = fO
	goto bT
bU:
	fQ = m.G0
	bj = fQ - 16
	m.G0 = bj
	fR = *(*int32)(unsafe.Add(a, _consts[94]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+az&524287*20+17))))
	m.StepsLeft = b - 1
	cs = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cs
	if bi != 0 {
		goto b0
	}
	ct = 53274
b1:
	aA = az & -1610612737
	bk = ct
	bl = cs
	bm = bj
	bn = fS<<2 + 12
	goto bV
b0:
	ct = 53530
	goto b1
bW:
	cv = 1
	m.StepsLeft = b - 1
	fU = Fn5651(m, bl, bh, bk, aA, cv, bn)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == cv {
		goto bZ
	}
	cw = fU
	goto bX
bY:
	m.G0 = bm + 16
	cx = cw
	goto r
al:
	if t != 0 {
		goto b2
	}
	cy = 0
b3:
	X = g + 12
	Y = cy
	goto am
b2:
	cy = t + 12
	goto b3
an:
	m.StepsLeft = b - 1
	Fn9380(m, t, Y, i, X, f)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		j = t
		k = X
		l = i
		n = f
		o = Y
		p = 10
		goto a
	}
	goto ao
ap:
	aB = 0
	gb = m.G1
	if gb == 2 {
		goto b4
	}
	y = e
	aD = t
	cz = aB
	cA = aB
b5:
	gk = m.G1
	if gk == 2 {
		goto b6
	}
	J = aB
b7:
	gs = m.G1
	if gs == 0 {
		goto b8
	}
	bo = cz
	cD = aB
	Z = cA
b9:
	gv = m.G1
	if gv == 0 {
		goto ca
	}
	aE = bo
cb:
	gx = m.G1
	if gx == 0 {
		goto cc
	}
	aF = aE
cd:
	gy = m.G1
	cF = 0
	if base.B2i32(gy == cF)|base.B2i32(J == cF) != 0 {
		goto ce
	}
cf:
	bp = aF
cg:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(J == 1) != 0 {
		goto ch
	}
	aG = bp
ci:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(J == 2) != 0 {
		goto cj
	}
ck:
	gF = m.G1
	if gF == 0 {
		goto cl
	}
	bq = aG
cm:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(J == 3) != 0 {
		goto cn
	}
	br = bq
co:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(J == 4) != 0 {
		goto cp
	}
m:
	gM = m.G1
	if gM == 0 {
		goto cq
	}
s:
	gW = m.G1
	if gW == 1 {
		j = t
		k = X
		l = i
		n = f
		o = Y
		p = 11
		goto a
	}
	goto aq
b4:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aC)))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	y = gg
	aD = gh
	cz = gi
	cA = gj
	goto b5
e:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = ab
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Z
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	goto s
b6:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	J = gr
	goto b7
b8:
	gt = m.G0
	cB = gt - 16
	m.G0 = cB
	gu = *(*int32)(unsafe.Add(a, uint32(y)))
	cC = gu & 31
	bo = cC
	cD = base.B2i32(12 < uint32(cC))
	Z = cB
	goto b9
ca:
	if cD == 0 {
		goto cr
	}
cs:
	gw = *(*int32)(unsafe.Add(a, _consts[64]))
	aE = gw
	goto cb
cr:
	cE = int32(1) << (uint(bo) % 32) & 4622
	if cE != 0 {
		bq = cE
		goto cm
	}
	goto cs
cc:
	if aE != 0 {
		bp = aE
		goto cg
	}
	aF = Z + 12
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn11507(m, aF)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aa = aF
		ab = 0
		goto e
	}
	goto cf
ch:
	m.StepsLeft = b - 1
	gB = Fn10700(m, y)
	a = m.M
	b = m.StepsLeft
	cG = 1
	gC = m.G1
	if gC == cG {
		aa = bp
		ab = cG
		goto e
	}
	aG = gB
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn10710(m, y, aD, aG)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		aa = aG
		ab = 2
		goto e
	}
	goto ck
cl:
	gG = *(*int32)(unsafe.Add(a, _consts[64]))
	if gG != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11511(m, Z+12)
	a = m.M
	b = m.StepsLeft
	goto m
cn:
	m.StepsLeft = b - 1
	gI = Fn10700(m, y)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		aa = bq
		ab = 3
		goto e
	}
	br = gI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn10710(m, y, aD, br)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aa = br
		ab = 4
		goto e
	}
	goto m
cq:
	m.G0 = Z + 16
	goto s
ar:
	m.StepsLeft = b
	return
as:
	m.StepsLeft = b - 1
	Fn5233(m, e)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = aI
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 12
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, de, df, dg, dh, di, r, dj, dk, dl, dm, dn, do, dp, I, J int32
	var c, bG, s, t, bH, dq, dr, ds, dt, du, dv, dw, e, dx, dy, bI int32
	var x, K, dz, aL, dA, bJ, dB, dC, ad, u, dD, y, dE, ae, bK, bL int32
	var aM, aN, dF, bM, aO, dG, dH, dI, dJ, dK, bN, dL, dM, aP, aQ, dN int32
	var dO, dP, dQ, dR, dS, dT, aR, dU, bO, dV, dW, aS, dX, dY, bP, dZ int32
	var z, d0, bQ, bR, d1, d2, d3, d4, d5, d6, bS, d7, d8, d9, bT, ea int32
	var L, eb, ec, bU, bV, bW, ed, af, ag, N, ah, ee, aT, ef, eg, eh int32
	var ei, bX, O, P, Q, R, aU, S, d, aV, A, v, ej, bY, ek, aW int32
	var el, em, en, eo, ep, bZ, eq, er, aX, aY, es, et, eu, ev, ew, ex int32
	var ey, aZ, ez, b0, eA, eB, a0, eC, eD, b1, eE, B, eF, b2, b3, eG int32
	var eH, eI, eJ, eK, eL, b4, eM, eN, eO, b5, eP, b6, q, eQ, eR, b7 int32
	var b8, b9, eS, ai, aj, ak, al, eT, ca, eU, eV, eW, am, eX, a1, a2 int32
	var cb, cc, a3, C, eY, a4, eZ, e0, e1, e2, e3, cd, e4, e5, ce, cf int32
	var e6, e7, e8, e9, fa, fb, fc, cg, fd, fe, ch, ff, an, ao, fg, fh int32
	var ci, ap, fi, cj, fj, fk, ck, a5, fl, fm, fn, fo, fp, fq, fr, cl int32
	var fs, ft, fu, cm, fv, p, fw, fx, cn, fy, co, D, aq, fz, ar, fA int32
	var fB, as, T, U, fC, fD, fE, at, fF, cp, fG, cq, cr, E, au, av int32
	var aw, cs, fH, ct, a6, V, W, X, ax, fI, a7, a8, a9, ba, fJ, bb int32
	var bc, n, ay, az, aA, fK, bd, fL, fM, fN, fO, fP, cu, fQ, fR, be int32
	var bf, fS, fT, fU, fV, fW, fX, fY, bg, fZ, cv, f0, f1, bh, f2, f3 int32
	var cw, f4, F, f5, cx, cy, f6, f7, f8, f9, ga, gb, cz, gc, gd, ge int32
	var cA, gf, aB, gg, gh, cB, cC, gi, cD, gj, aC, aD, bi, aE, gk, cE int32
	var gl, aF, o, aG, Y, Z, aa, gm, cF, gn, bj, gp, gq, gr, gs, gt int32
	var cG, gu, gv, aH, cH, gw, gx, gy, gz, gA, gB, gC, cI, gD, gE, bk int32
	var gF, cJ, gG, gH, cK, gI, gJ, gK, gL, gM, gN, gO, cL, gP, gQ, gR int32
	var cM, gS, bl, gT, bm, gU, gV, ab, gW, cN, gX, gY, gZ, g0, g1, cO int32
	var g2, g3, aI, cP, g4, g5, g6, g7, g8, g9, ha, cQ, hb, hc, bn, hd int32
	var cR, he, hf, cS, hg, hh, hi, hj, hk, hl, hm, cT, hn, ho, hp, cU int32
	var hq, aJ, hr, cV, hs, ht, hu, hv, hw, bo, hx, hy, hz, ac, bp, cW int32
	var hA, hB, hC, hD, hE, hF, hG, bq, hH, hI, G, br, bs, hJ, cX, cY int32
	var hK, hL, bt, hM, bu, hN, hO, bv, hP, cZ, hQ, hR, hS, c0, c1, hT int32
	var hU, hV, hW, hX, hY, bw, hZ, h0, h1, h2, h3, h4, bx, h5, c2, c3 int32
	var by, h6, bz, c4, c5, c6, c7, c8, h7, c9, h8, h9, ia, ib, ic, bA int32
	var id, ie, ig, aK, bB, bC, ih, ii, ij, ik, il, im, in, bD, io, da int32
	var ip, iq, bE, ir, db, is, it, dc, dd, iu, iv, iw, ix, iy, iz, bF int32
	var iA, iB, iC, iD, iE, f, g, h, i, j, k, l, iF, iG, iH, iI int32
	var iJ, iK, w, iL, iM, iN int32
	H = 0
	de = m.G1
	if de == 2 {
		goto v
	}
	I = l0
	J = l1
	c = l2
	bG = H
	s = H
	t = H
	bH = H
w:
	dq = m.G1
	if dq == 2 {
		goto x
	}
	e = H
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	x = bG
	K = bH
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	aL = I
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	ad = aL
	u = J
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	aM = ad
	aN = x
G:
	dF = m.G1
	bM = 0
	if base.B2i32(dF == bM)|base.B2i32(e == bM) != 0 {
		goto H
	}
	L = u
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	N = aM
	ah = aN
K:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
M:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	bX = c
O:
	O = N
	P = L
	Q = bX
	R = ah
b:
	aU = O
	S = P
	d = Q
	aV = R
	A = s
	v = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = m.G1
	if S != 0 {
		goto Q
	}
	bY = 1
R:
	if bY != 0 {
		goto S
	}
	q = S
T:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	ak = aU
	al = aV
V:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	am = ak
Z:
	eX = m.G1
	if eX == 0 {
		goto aa
	}
	a3 = am
	C = al
ab:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	p = A
ad:
	fw = m.G1
	if fw == 0 {
		goto ae
	}
	D = a3
	aq = v
af:
	fz = m.G1
	if fz == 0 {
		goto ag
	}
	as = C
	T = p
	U = aq
ah:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	at = as
aj:
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	cq = D
	cr = at
al:
	E = cq
	au = cr
	av = T
	aw = U
c:
	if E != 0 {
		goto am
	}
	cs = d + 16
an:
	fH = m.G1
	if fH != 0 {
		goto ao
	}
	ct = cs
ap:
	a6 = E
	V = au
	W = av
	X = aw
	ax = ct
g:
	fI = m.G1
	if fI == 0 {
		goto aq
	}
	a9 = a6
	ba = ax
ar:
	fJ = m.G1
	if fJ == 0 {
		aF = a9
		o = q
		aG = ba
		Y = V
		Z = W
		aa = X
		goto as
	}
	bb = a9
	bc = q
	n = ba
	ay = V
	az = W
	aA = X
at:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	aB = bc
av:
	gg = m.G1
	if gg == 0 {
		goto aw
	}
	bi = bb
	aE = n
ax:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	aF = bi
	o = aB
	aG = aE
	Y = ay
	Z = az
	aa = aA
as:
	gm = m.G1
	if o != 0 {
		goto aA
	}
	cF = 1
aB:
	if cF != 0 {
		goto aC
	}
	bm = aG
aD:
	gU = m.G1
	if gU == 0 {
		goto aE
	}
	ab = aF
aF:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
	aJ = bm
aH:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
aJ:
	h3 = m.G1
	if h3 == 0 {
		goto aK
	}
aL:
	c3 = ab
	by = aJ
aM:
	h6 = m.G1
	if h6 == 0 {
		goto aN
	}
	bz = c3
	c4 = o
	c5 = by
	c6 = Y
	c7 = Z
	c8 = aa
aO:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 12) != 0 {
		goto aP
	}
aQ:
	iE = m.G1
	if iE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 28
	di = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	dk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	do = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = dj
	J = dp
	c = dk
	bG = dl
	s = dm
	t = dn
	bH = do
	goto w
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = l
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = K
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 28
	m.StepsLeft = b
	return 0
x:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	e = dw
	goto y
z:
	dy = m.G0
	bI = dy - 16
	m.G0 = bI
	x = base.B2i32(2 <= uint32(I))
	K = bI
	goto A
B:
	if x != 0 {
		bz = I
		c4 = J
		c5 = c
		c6 = x
		c7 = s
		c8 = t
		goto aO
	}
	aL = base.B2i32(I == 0)
	goto C
D:
	if aL == 0 {
		goto aS
	}
aT:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(dC&8223 != 8194)
	u = 0
	goto E
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	dB = base.B2i32(bJ&-3 == 0)
	if bJ&-3 == 0 {
		bb = dB
		bc = J
		n = c
		ay = x
		az = s
		aA = t
		goto at
	}
	goto aT
F:
	if ad != 0 {
		O = ad
		P = u
		Q = c
		R = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+68)))
	dE = base.B2i32(y == 0)
	if y == 0 {
		O = y
		P = u
		Q = c
		R = dE
		goto b
	}
	ae = y & 3
	if ae != 0 {
		O = y
		P = u
		Q = c
		R = ae
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	bL = base.B2i32(bK&30 != 2)
	if bK&30 != 2 {
		O = bL
		P = u
		Q = c
		R = ae
		goto b
	}
	aM = bL
	aN = ae
	goto G
H:
	aO = 0
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aP = aO
	aQ = aO
aV:
	dN = m.G1
	if dN == 2 {
		goto aW
	}
	aR = aO
aX:
	dU = m.G1
	bO = 0
	if base.B2i32(dU == bO)|base.B2i32(aR == bO) != 0 {
		goto aY
	}
	aS = aQ
aZ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aR == 1) != 0 {
		goto a0
	}
	z = aP
a1:
	d0 = m.G1
	if d0 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		f = aM
		g = u
		h = c
		i = aN
		j = s
		k = t
		l = 0
		goto a
	}
	L = bT
	goto I
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bN)))
	dM = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aP = dL
	aQ = dM
	goto aV
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bR
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aP
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bT = 0
	goto h
aW:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aR = dT
	goto aX
aY:
	m.StepsLeft = b - 1
	dV = Fn5828(m, 48)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bQ = aQ
		bR = 0
		goto i
	}
	aS = dV
	goto aZ
a0:
	m.StepsLeft = b - 1
	dY = Fn5828(m, 24)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dZ = m.G1
	if dZ == bP {
		bQ = aS
		bR = bP
		goto i
	}
	z = dY
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aS
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 27875728
	*(*int64)(unsafe.Add(a, uint32(z))) = 770
	bT = z
	goto h
J:
	ec = base.B2i32(c == 0)
	if c == 0 {
		af = c
		ag = ec
		goto d
	}
	bU = c & 3
	if bU != 0 {
		af = c
		ag = bU
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = base.B2i32(bV&31 != 28)
	if bV&31 != 28 {
		af = c
		ag = bW
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = ed
	ag = bW
d:
	N = af
	ah = ag
	goto K
L:
	aT = 1
	m.StepsLeft = b - 1
	Fn10724(m, N, 5009, L, aT)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == aT {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = aT
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	eh = Fn10816(m, c)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = 2
		goto a
	}
	bX = eh
	goto O
Q:
	bY = ej
	goto R
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 3) != 0 {
		goto a3
	}
	b6 = S
a4:
	q = b6
	goto T
a3:
	aW = 0
	el = m.G1
	if el == 2 {
		goto a5
	}
	aX = aW
	aY = aW
a6:
	es = m.G1
	if es == 2 {
		goto a7
	}
	aZ = aW
a8:
	ez = m.G1
	b0 = 0
	if base.B2i32(ez == b0)|base.B2i32(aZ == b0) != 0 {
		goto a9
	}
	a0 = aY
ba:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aZ == 1) != 0 {
		goto bb
	}
	B = aX
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		f = aU
		g = S
		h = d
		i = aV
		j = A
		k = v
		l = 3
		goto a
	}
	b6 = b5
	goto a4
a5:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aX = eq
	aY = er
	goto a6
k:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = b3
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aX
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	b5 = 0
	goto j
a7:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aZ = ey
	goto a8
a9:
	m.StepsLeft = b - 1
	eA = Fn5828(m, 48)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		b2 = aY
		b3 = 0
		goto k
	}
	a0 = eA
	goto ba
bb:
	m.StepsLeft = b - 1
	eD = Fn5828(m, 24)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eE = m.G1
	if eE == b1 {
		b2 = a0
		b3 = b1
		goto k
	}
	B = eD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 27875728
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	b5 = B
	goto j
U:
	eR = base.B2i32(d == 0)
	if d == 0 {
		ai = d
		aj = eR
		goto e
	}
	b7 = d & 3
	if b7 != 0 {
		ai = d
		aj = b7
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = base.B2i32(b8&31 != 28)
	if b8&31 != 28 {
		ai = d
		aj = b9
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = eS
	aj = b9
e:
	ak = ai
	al = aj
	goto V
W:
	ca = 1
	m.StepsLeft = b - 1
	Fn10724(m, ak, 5009, q, ca)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == ca {
		f = ak
		g = q
		h = d
		i = al
		j = A
		k = v
		l = 4
		goto a
	}
	goto X
Y:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	am = base.B2i32(eW&1 == 0)
	goto Z
aa:
	if am == 0 {
		goto be
	}
	cb = am
	cc = al
bf:
	a6 = cb
	V = cc
	W = A
	X = v
	ax = d + 16
	goto g
bg:
	a3 = a2
	C = a1
	goto ab
be:
	a1 = d + 96
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		goto bg
	}
	cb = a2
	cc = a1
	goto bf
ac:
	a4 = 0
	eZ = m.G1
	if eZ == 2 {
		goto bh
	}
	ce = a4
	cf = a4
bi:
	e6 = m.G1
	if e6 == 2 {
		goto bj
	}
	cg = a4
bk:
	fd = m.G1
	if fd == 0 {
		goto bl
	}
	an = ce
	ao = cf
bm:
	fg = m.G1
	if fg == 0 {
		goto bn
	}
	ap = an
bo:
	fi = m.G1
	cj = 0
	if base.B2i32(fi == cj)|base.B2i32(cg == cj) != 0 {
		goto bp
	}
	ck = ap
bq:
	a5 = ck
l:
	fl = m.G1
	if fl == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fv = m.G1
	if fv == 1 {
		f = a3
		g = q
		h = d
		i = C
		j = A
		k = v
		l = 5
		goto a
	}
	p = cm
	goto ad
bh:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 8
	e3 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = e4
	cf = e5
	goto bi
bs:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ap
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ao
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cm = 0
	goto m
bj:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cg = fc
	goto bk
bl:
	fe = m.G0
	ch = fe - 16
	m.G0 = ch
	ff = *(*int32)(unsafe.Add(a, _consts[95]))
	an = ff
	ao = ch
	goto bm
bn:
	if an == 0 {
		goto bt
	}
	fh = *(*int32)(unsafe.Add(a, _consts[96]))
	if fh == 0 {
		a5 = an
		goto l
	}
	m.StepsLeft = b - 1
	ci = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ci
	ap = ci
	goto bo
bt:
	a5 = 28502384
	goto l
bp:
	m.StepsLeft = b - 1
	fj = Fn11218(m, ap)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bs
	}
	ck = fj
	goto bq
br:
	m.G0 = ao + 16
	cm = a5
	goto m
ae:
	if p == 0 {
		goto n
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fx != 0 {
		goto n
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if cn == 0 {
		a6 = cn
		V = C
		W = p
		X = v
		ax = d + 16
		goto g
	}
n:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	co = 0
	D = co
	aq = base.B2i32(fy&1 == co)
	goto af
ag:
	if aq != 0 {
		E = D
		au = C
		av = p
		aw = aq
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	fA = base.B2i32(ar == 0)
	if ar == 0 {
		E = D
		au = ar
		av = p
		aw = fA
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(p)))
	as = ar
	T = fB
	U = K + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	fD = Fn9454(m, as, T, U)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = D
		g = q
		h = d
		i = as
		j = T
		k = U
		l = 6
		goto a
	}
	at = fD
	goto aj
ak:
	cp = base.B2i32(at == 0)
	if at == 0 {
		E = D
		au = cp
		av = T
		aw = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cq = fG
	cr = cp
	goto al
am:
	cs = E
	goto an
ao:
	ct = d
	goto ap
aq:
	a7 = ax + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		aU = a7
		S = q
		d = a8
		aV = V
		A = W
		v = X
		goto P
	}
	a9 = a7
	ba = a8
	goto ar
au:
	bd = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	be = bd
	bf = bd
bv:
	fS = m.G1
	if fS == 2 {
		goto bw
	}
	bg = bd
bx:
	fZ = m.G1
	cv = 0
	if base.B2i32(fZ == cv)|base.B2i32(bg == cv) != 0 {
		goto by
	}
	bh = bf
bz:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bg == 1) != 0 {
		goto bA
	}
	F = be
bB:
	f5 = m.G1
	if f5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gf = m.G1
	if gf == 1 {
		f = bb
		g = bc
		h = n
		i = ay
		j = az
		k = aA
		l = 7
		goto a
	}
	aB = cA
	goto av
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	fR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	be = fQ
	bf = fR
	goto bv
p:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = cy
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = be
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 8
	cA = 0
	goto o
bw:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bg = fY
	goto bx
by:
	m.StepsLeft = b - 1
	f0 = Fn5828(m, 48)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		cx = bf
		cy = 0
		goto p
	}
	bh = f0
	goto bz
bA:
	m.StepsLeft = b - 1
	f3 = Fn5828(m, 24)
	a = m.M
	b = m.StepsLeft
	cw = 1
	f4 = m.G1
	if f4 == cw {
		cx = bh
		cy = cw
		goto p
	}
	F = f3
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 27875728
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	cA = F
	goto o
aw:
	gh = base.B2i32(n == 0)
	if n == 0 {
		aC = gh
		aD = n
		goto f
	}
	cB = n & 3
	if cB != 0 {
		aC = cB
		aD = n
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	gi = base.B2i32(cC&31 != 28)
	if cC&31 != 28 {
		aC = gi
		aD = n
		goto f
	}
	cD = n + 4
	gj = *(*int32)(unsafe.Add(a, uint32(cD)))
	aC = cD
	aD = gj
f:
	bi = aC
	aE = aD
	goto ax
ay:
	cE = 1
	m.StepsLeft = b - 1
	Fn10724(m, aE, 5009, aB, cE)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cE {
		f = bi
		g = aB
		h = aE
		i = ay
		j = az
		k = aA
		l = 8
		goto a
	}
	goto az
aA:
	cF = gm
	goto aB
aC:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 9) != 0 {
		goto bD
	}
	bl = aG
bE:
	gT = m.G1
	if gT == 0 {
		c3 = aF
		by = bl
		goto aM
	}
	bm = bl
	goto aD
bD:
	bj = 0
	gp = m.G1
	if gp == 2 {
		goto bF
	}
	aH = bj
	cH = bj
bG:
	gw = m.G1
	if gw == 2 {
		goto bH
	}
	cI = bj
bI:
	gD = m.G1
	if gD == 0 {
		goto bJ
	}
	bk = cH
bK:
	gF = m.G1
	cJ = 0
	if base.B2i32(gF == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bL
	}
	cK = aH
bM:
	gI = m.G1
	if gI == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gS = m.G1
	if gS == 1 {
		f = aF
		g = o
		h = aG
		i = Y
		j = Z
		k = aa
		l = 9
		goto a
	}
	bl = cM
	goto bE
bF:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	gv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aH = gu
	cH = gv
	goto bG
bO:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bk
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cM = 0
	goto q
bH:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cI = gC
	goto bI
bJ:
	gE = *(*int32)(unsafe.Add(a, _consts[60]))
	bk = gE
	goto bK
bL:
	m.StepsLeft = b - 1
	gG = Fn4016(m, bk, aH)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bO
	}
	cK = gG
	goto bM
bN:
	cM = cK
	goto q
aE:
	gV = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ab = gV
	goto aF
aG:
	cN = 0
	gX = m.G1
	if gX == 2 {
		goto bP
	}
	aI = ab
	cP = cN
bQ:
	g4 = m.G1
	if g4 == 2 {
		goto bR
	}
	cQ = cN
bS:
	hb = m.G1
	if hb == 0 {
		goto bT
	}
	bn = cP
bU:
	hd = m.G1
	cR = 0
	if base.B2i32(hd == cR)|base.B2i32(cQ == cR) != 0 {
		goto bV
	}
	cS = aI
bW:
	hg = m.G1
	if hg == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hq = m.G1
	if hq == 1 {
		f = ab
		g = o
		h = bm
		i = Y
		j = Z
		k = aa
		l = 10
		goto a
	}
	aJ = cU
	goto aH
bP:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aI = g2
	cP = g3
	goto bQ
bY:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aI
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bn
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	cU = 0
	goto r
bR:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cQ = ha
	goto bS
bT:
	hc = *(*int32)(unsafe.Add(a, _consts[60]))
	bn = hc
	goto bU
bV:
	m.StepsLeft = b - 1
	he = Fn4016(m, bn, aI)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto bY
	}
	cS = he
	goto bW
bX:
	cU = cS
	goto r
aI:
	cV = 0
	hs = m.G1
	if hs == 2 {
		goto bZ
	}
	ac = o
	bp = 5010
	cW = cV
b0:
	hA = m.G1
	if hA == 2 {
		goto b1
	}
	bq = cV
b2:
	hH = m.G1
	if hH == 0 {
		goto b3
	}
	br = bp
	bs = cW
b4:
	hJ = m.G1
	cX = 0
	if base.B2i32(hJ == cX)|base.B2i32(bq == cX) != 0 {
		goto b5
	}
	bt = ac
b6:
	hM = m.G1
	if hM != 0 {
		goto b7
	}
	bu = base.B2i32(bt == 0)
b8:
	hN = m.G1
	if hN == 0 {
		goto b9
	}
	bv = bu
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bq == 1) != 0 {
		goto cb
	}
cc:
	hR = m.G1
	if hR == 0 {
		goto cd
	}
ce:
	hS = m.G1
	if hS == 0 {
		goto cf
	}
s:
	h2 = m.G1
	if h2 == 1 {
		f = ab
		g = o
		h = aJ
		i = Y
		j = Z
		k = aa
		l = 11
		goto a
	}
	goto aJ
bZ:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 12
	hw = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(bo)))
	hy = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ac = hx
	bp = hy
	cW = hz
	goto b0
t:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = c1
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bs
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	goto s
b1:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bq = hG
	goto b2
b3:
	hI = m.G0
	G = hI - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	br = G + 4
	bs = G
	goto b4
b5:
	cY = 0
	m.StepsLeft = b - 1
	hK = Fn9477(m, ac, 2937, br, cY)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		c0 = ac
		c1 = cY
		goto t
	}
	bt = hK
	goto b6
b7:
	bu = bt
	goto b8
b9:
	if bu != 0 {
		goto ce
	}
	hO = *(*int32)(unsafe.Add(a, _consts[24]))
	bv = hO
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5089(m, bv, 25232024, 0)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hQ = m.G1
	if hQ == cZ {
		c0 = bv
		c1 = cZ
		goto t
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = bs + 16
	goto s
aK:
	h4 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(bx) {
		goto cg
	}
	c2 = 0
ch:
	m.StepsLeft = b - 1
	Fn5853(m, h4, int32(int64(c2)+int64(int32(12)<<(uint(bx)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5853(m, o, 24)
	a = m.M
	b = m.StepsLeft
	goto aL
cg:
	h5 = *(*int32)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[97])))
	c2 = h5 << 2
	goto ch
aN:
	m.G0 = K + 16
	m.StepsLeft = b
	return by
aP:
	c9 = 0
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	aK = bz
	bB = c9
	bC = 1
cj:
	ih = m.G1
	if ih == 2 {
		goto ck
	}
	bD = c9
cl:
	io = m.G1
	da = 0
	if base.B2i32(io == da)|base.B2i32(bD == da) != 0 {
		goto cm
	}
	bE = aK
cn:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bD == 1) != 0 {
		goto co
	}
cp:
	it = m.G1
	if it == 0 {
		goto cq
	}
cr:
	iD = m.G1
	if iD == 1 {
		f = bz
		g = c4
		h = c5
		i = c6
		j = c7
		k = c8
		l = 12
		goto a
	}
	goto aQ
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bA)))
	ie = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aK = id
	bB = ie
	bC = ig
	goto cj
u:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = dd
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dc
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 12
	goto cr
ck:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	bD = in
	goto cl
cm:
	m.StepsLeft = b - 1
	ip = Fn10871(m, aK, bB, bC)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		dc = aK
		dd = 0
		goto u
	}
	bE = ip
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5263(m, bE)
	a = m.M
	b = m.StepsLeft
	db = 1
	is = m.G1
	if is == db {
		dc = bE
		dd = db
		goto u
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, bD, bE, e int32
	var c, I, ay, P, az, k, g, bF, bG, bH, bI, bJ, bK, bL, p, bM int32
	var bN, aA, Q, l, bO, aB, R, aC, aj, S, bP, aD, ak, bQ, aE, al int32
	var bR, bS, bT, bU, bV, aF, bW, bX, aG, aH, bY, bZ, b0, b1, b2, b3 int32
	var b4, aI, b5, b6, aJ, b7, T, U, b8, b9, aK, V, ca, aL, cb, cc int32
	var aM, am, cd, ce, cf, cg, ch, ci, cj, aN, ck, cl, cm, aO, cn, i int32
	var co, cp, cq, cr, aP, u, W, cs, an, ct, X, J, K, cu, cv, aQ int32
	var cw, Y, cx, aR, cy, aS, aT, v, Z, aa, ab, cz, aU, aV, aW, aX int32
	var ac, w, x, ad, cA, aY, cB, n, cC, aZ, a0, cD, a1, a2, a3, a4 int32
	var d, q, r, s, h, cE, a5, a6, cF, L, ao, a7, cG, cH, cI, cJ int32
	var y, z, cK, cL, cM, ap, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, f, a8, a9, cZ, c0, ba, c1, aq, N, c2, c3, ae, c4, c5 int32
	var O, c6, bb, c7, c8, c9, da, db, dc, dd, de, af, df, dg, dh, di int32
	var dj, dk, dl, dm, bc, bd, dn, do, be, dp, dq, dr, ds, dt, du, bf int32
	var dv, dw, dx, dy, dz, bg, dA, ar, dB, ag, dC, dD, dE, bh, dF, as int32
	var bi, dG, at, dH, dI, dJ, dK, dL, au, dM, dN, dO, ah, bj, bk, dP int32
	var dQ, dR, dS, dT, dU, dV, av, dW, dX, bl, bm, dY, ai, A, dZ, bn int32
	var d0, d1, aw, d2, d3, d4, d5, bo, d6, d7, bp, bq, d8, d9, ea, eb int32
	var ec, ed, ax, ee, ef, eg, eh, ei, ej, br, ek, el, em, B, C, D int32
	var E, F, G, H, en, eo, ep, eq, er, es, o, et, eu, ev int32
	t = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	e = l0
	c = l1
	I = l2
	ay = t
	P = t
	az = t
	k = t
	g = t
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	p = t
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	Q = ay
	l = az
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aj = Q
	S = P
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	ak = aj
w:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(p == aE) != 0 {
		goto x
	}
	i = S
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	u = ak
	W = k
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	X = i
	J = W
	K = g
C:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
	Y = X
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	aS = u
	aT = Y
G:
	v = aS
	Z = aT
	aa = J
	ab = K
f:
	cz = m.G1
	if cz != 0 {
		goto H
	}
	aU = c + 16
	if v != 0 {
		goto I
	}
	aV = aU
J:
	aW = aU
	aX = aV
K:
	ac = aW
	w = aa
	x = ab
	ad = aX
g:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	a2 = c
	a3 = ad
	a4 = ac
M:
	d = a2
	q = a3
	r = a4
	s = w
	h = x
b:
	cE = m.G1
	if cE == 0 {
		goto N
	}
	L = q
	ao = r
	a7 = s
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	y = ao
	z = a7
Q:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
	ap = L
S:
	cN = m.G1
	if cN == 0 {
		goto T
	}
	aq = d
	N = ap
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	ae = aq
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	O = ae
Y:
	c6 = m.G1
	if O != 0 {
		goto Z
	}
	bb = 1
aa:
	if bb != 0 {
		goto ab
	}
	ag = O
ac:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(p == 4) != 0 {
		goto ad
	}
	bh = e
ae:
	dF = m.G1
	if dF == 0 {
		goto e
	}
	as = bh
	bi = ag
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(p == 5) != 0 {
		goto ag
	}
e:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
d:
	em = m.G1
	if em == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bx
	c = bE
	I = by
	ay = bz
	P = bA
	az = bB
	k = bC
	g = bD
	goto o
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = H
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = G
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 32
	m.StepsLeft = b
	return
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	p = bL
	goto q
r:
	bN = m.G0
	aA = bN - 16
	m.G0 = aA
	Q = base.B2i32(c == 0)
	l = aA
	goto s
t:
	if Q != 0 {
		d = c
		q = Q
		r = P
		s = k
		h = g
		goto b
	}
	aB = c & 3
	if aB != 0 {
		d = c
		q = aB
		r = P
		s = k
		h = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = base.B2i32(R&31 != 28)
	if R&31 != 28 {
		d = c
		q = R
		r = aC
		s = k
		h = g
		goto b
	}
	aj = base.B2i32(R&65536 == 0)
	S = aC
	goto u
v:
	if aj == 0 {
		goto ak
	}
al:
	ac = S
	w = k
	x = g
	ad = c + 16
	goto g
am:
	ak = aD
	goto w
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aD != 0 {
		goto am
	}
	goto al
x:
	al = 0
	bR = m.G1
	if bR == 2 {
		goto an
	}
	aG = al
	aH = al
ao:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	aI = al
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
	T = aG
	U = aH
as:
	b8 = m.G1
	if b8 == 0 {
		goto at
	}
	V = T
au:
	ca = m.G1
	aL = 0
	if base.B2i32(ca == aL)|base.B2i32(aI == aL) != 0 {
		goto av
	}
	aM = V
aw:
	am = aM
h:
	cd = m.G1
	if cd == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cn = m.G1
	if cn == 1 {
		B = e
		C = c
		D = ak
		E = S
		F = k
		G = g
		H = 0
		goto c
	}
	i = aO
	goto y
an:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aF)))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = bW
	aH = bX
	goto ao
ay:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aO = 0
	goto i
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto aq
ar:
	b6 = m.G0
	aJ = b6 - 16
	m.G0 = aJ
	b7 = *(*int32)(unsafe.Add(a, _consts[95]))
	T = b7
	U = aJ
	goto as
at:
	if T == 0 {
		goto az
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[96]))
	if b9 == 0 {
		am = T
		goto h
	}
	m.StepsLeft = b - 1
	aK = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	V = aK
	goto au
az:
	am = 28502384
	goto h
av:
	m.StepsLeft = b - 1
	cb = Fn11218(m, V)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ay
	}
	aM = cb
	goto aw
ax:
	m.G0 = U + 16
	aO = am
	goto i
z:
	if i == 0 {
		goto j
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if cp != 0 {
		goto j
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cq == 0 {
		ac = i
		w = k
		x = g
		ad = c + 16
		goto g
	}
j:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aP = 0
	u = aP
	W = base.B2i32(cr&1 == aP)
	goto A
B:
	if W != 0 {
		v = u
		Z = i
		aa = W
		ab = g
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if an == 0 {
		v = u
		Z = i
		aa = an
		ab = g
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	X = ct
	J = an
	K = l + 8
	goto C
D:
	m.StepsLeft = b - 1
	cv = Fn9454(m, J, X, K)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		B = e
		C = c
		D = u
		E = X
		F = J
		G = K
		H = aQ
		goto c
	}
	Y = cv
	goto E
F:
	aR = base.B2i32(Y == 0)
	if Y == 0 {
		v = u
		Z = aR
		aa = J
		ab = K
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = cy
	aT = aR
	goto G
H:
	aW = Z
	aX = v
	goto K
I:
	aV = v
	goto J
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+78))))
	cB = base.B2i32(aY&4 == 0)
	if aY&4 == 0 {
		d = c
		q = cB
		r = ac
		s = w
		h = x
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		d = c
		q = n
		r = cC
		s = w
		h = x
		goto b
	}
	aZ = n & 3
	if aZ != 0 {
		d = c
		q = n
		r = aZ
		s = w
		h = x
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = base.B2i32(a0&31 == 2)
	if a0&31 == 2 {
		goto aA
	}
	a1 = c
aB:
	a2 = a1
	a3 = n
	a4 = cD
	goto M
aA:
	a1 = n
	goto aB
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	cF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = a5
	ao = base.B2i32(a6 != cF)
	a7 = a6
	goto O
P:
	if ao != 0 {
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cH&16 == 0 {
		goto aC
	}
aD:
	cJ = *(*int32)(unsafe.Add(a, _consts[98]))
	y = cJ
	z = l + 4
	goto Q
aC:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if (cI&15-1)&-9 != 0 {
		goto d
	}
	goto aD
R:
	m.StepsLeft = b - 1
	cL = Fn9454(m, y, L, z)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		B = e
		C = d
		D = L
		E = y
		F = z
		G = h
		H = 2
		goto c
	}
	ap = cL
	goto S
T:
	if ap == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, _consts[93]))
	if d == cO {
		f = 8193
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	if d == cP {
		f = 8194
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if d == cQ {
		f = 8196
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == cR {
		f = 8200
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[99]))
	if d == cS {
		f = 8208
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[100]))
	if d == cT {
		f = 8256
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[101]))
	if d == cU {
		f = 8448
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[102]))
	if d == cV {
		f = 8704
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[103]))
	if d == cW {
		f = 9216
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, _consts[104]))
	if d == cX {
		f = 10240
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[105]))
	if cY != d {
		goto d
	}
	f = 12288
a:
	a8 = *(*int32)(unsafe.Add(a, _consts[64]))
	if a8 != 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	cZ = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	ba = c0
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(ba+312)))
	aq = base.B2i32(c1 == 2)
	N = f
	goto U
aE:
	ba = a8
	goto aF
V:
	if aq != 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[106]))
	if base.B2i32(int32(uint32(c3)>>3)&1 == 0) == 0 {
		goto e
	}
	ae = base.B2i32(I == 0)
	goto W
X:
	if ae != 0 {
		as = e
		bi = ae
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	O = c5
	goto Y
Z:
	bb = c6
	goto aa
ab:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(p == 3) != 0 {
		goto aG
	}
	ar = O
aH:
	dB = m.G1
	if dB == 0 {
		goto aI
	}
aJ:
	ag = ar
	goto ac
aG:
	c8 = m.G1
	if c8 == 2 {
		goto aK
	}
	af = 1
aL:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	bc = 0
aN:
	if base.B2i32(df == 0)|base.B2i32(bc == 0) != 0 {
		goto aO
	}
	be = af
aP:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = m.G1
	if dA == 1 {
		B = e
		C = O
		D = N
		E = y
		F = z
		G = h
		H = 3
		goto c
	}
	ar = bg
	goto aH
aK:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	af = de
	goto aL
aR:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bd
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bf
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = af
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bf
	bg = 0
	goto k
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bc = dm
	goto aN
aO:
	bd = 0
	m.StepsLeft = b - 1
	dn = Fn4016(m, bd, af)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aR
	}
	be = dn
	goto aP
aQ:
	bg = be
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	goto aJ
ad:
	m.StepsLeft = b - 1
	dD = Fn4036(m, ag, e)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		B = e
		C = ag
		D = N
		E = y
		F = z
		G = h
		H = 4
		goto c
	}
	bh = dD
	goto ae
ag:
	at = 0
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	ah = as
	bj = at
	bk = at
aT:
	dP = m.G1
	if dP == 2 {
		goto aU
	}
	av = at
aV:
	dW = m.G1
	if dW == 0 {
		goto aW
	}
	ai = bj
	A = bk
aX:
	dZ = m.G1
	bn = 0
	if base.B2i32(dZ == bn)|base.B2i32(av == bn) != 0 {
		goto aY
	}
	aw = ai
aZ:
	d2 = m.G1
	if d2 == 0 {
		goto a0
	}
a1:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(av == 1) != 0 {
		goto a2
	}
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
l:
	eh = m.G1
	if eh == 1 {
		B = as
		C = bi
		D = N
		E = y
		F = z
		G = h
		H = 5
		goto c
	}
	goto e
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ah = dM
	bj = dO
	bk = dN
	goto aT
m:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ah
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bp
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto l
aU:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	av = dV
	goto aV
aW:
	dX = m.G0
	bl = 16
	bm = dX - bl
	m.G0 = bm
	dY = *(*int32)(unsafe.Add(a, uint32(ah+bl)))
	ai = dY
	A = bm
	goto aX
aY:
	m.StepsLeft = b - 1
	d0 = Fn10642(m, ai)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bp = ai
		bq = 0
		goto m
	}
	aw = d0
	goto aZ
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	m.StepsLeft = b - 1
	d4 = Fn10027(m, d3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5105(m, 3, 25195211, A)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d6 = m.G1
	if d6 == bo {
		bp = aw
		bq = bo
		goto m
	}
	goto a3
a4:
	m.G0 = A + 16
	goto l
ah:
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = ej << 1
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[107]))))
	el = N | ek
	*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[107]))) = uint16(el)
	goto d
ai:
	m.G0 = l + 16
	goto aj
}
func Fn11026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dl, dm, dn, do, dp, w, dq, dr, ds, dt, du, dv, dw, dx, c int32
	var p, q, H, bw, bx, ag, by, dy, dz, dA, dB, dC, dD, dE, e, dF int32
	var dG, bz, bA, aG, x, Q, dH, dI, dJ, ah, dK, dL, bB, aH, dM, dN int32
	var dO, dP, dQ, bC, dR, dS, bD, bE, dT, dU, dV, dW, dX, dY, dZ, bF int32
	var d0, d1, bG, d2, ai, aj, d3, d4, bH, ak, d5, bI, d6, d7, bJ, aI int32
	var d8, d9, ea, eb, ec, ed, ee, bK, ef, eg, eh, bL, ei, y, ej, ek int32
	var bM, aJ, aK, aL, el, em, bN, en, bO, aM, al, eo, bP, d, f, ep int32
	var aN, bQ, eq, er, aO, aP, am, bR, bS, bT, bU, bV, aQ, bW, bX, bY int32
	var aR, bZ, aS, b0, b1, es, aT, et, eu, z, ev, ew, ex, s, ey, R int32
	var ez, eA, eB, eC, eD, an, eE, eF, eG, eH, A, aU, aV, aW, eI, eJ int32
	var eK, eL, eM, eN, eO, ao, eP, b2, b3, eQ, eR, D, eS, b4, eT, b5 int32
	var eU, b6, aX, E, eV, eW, b7, eX, b8, eY, aY, eZ, aZ, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ap, ch, a0, e0, ci, e1, e2, cj, e3, e4, a1 int32
	var a2, a3, a4, a5, e5, e6, e7, e8, e9, fa, aq, fb, fc, fd, ck, fe int32
	var t, ff, a6, fg, fh, fi, fj, fk, S, fl, fm, fn, fo, fp, I, T int32
	var J, cl, cm, fq, fr, fs, ft, fu, fv, fw, a7, fx, fy, cn, a8, co int32
	var fz, fA, cp, cq, ar, a9, U, fB, cr, fC, fD, ba, fE, fF, cs, fG int32
	var fH, ct, cu, fI, fJ, fK, fL, fM, fN, V, fO, fP, fQ, cv, fR, cw int32
	var fS, fT, as, fU, fV, bb, fW, fX, fY, fZ, f0, cx, f1, f2, cy, cz int32
	var f3, f4, f5, f6, f7, f8, f9, cA, ga, gb, cB, gc, at, au, gd, ge int32
	var cC, av, gf, cD, gg, gh, cE, bc, gi, gj, gk, gl, gm, gn, gp, cF int32
	var gq, gr, gs, cG, gt, B, gu, gv, cH, bd, be, bf, gw, gx, gy, cI int32
	var aw, ax, gz, cJ, bg, gA, gB, gC, F, W, bh, ay, gD, gE, v, gF int32
	var gG, gH, o, gI, gJ, X, gK, cK, gL, gM, gN, u, gO, bi, gP, gQ int32
	var gR, gS, gT, Y, gU, gV, gW, gX, gY, K, Z, L, cL, cM, gZ, g0 int32
	var g1, g2, g3, g4, g5, bj, g6, g7, cN, bk, cO, g8, g9, cP, cQ, az int32
	var bl, aa, ha, cR, hb, hc, bm, hd, he, cS, hf, hg, cT, cU, hh, hi int32
	var hj, hk, hl, hm, ab, hn, ho, hp, cV, hq, cW, hr, hs, aA, ht, hu int32
	var bn, hv, hw, hx, hy, hz, cX, hA, hB, cY, cZ, hC, hD, hE, hF, hG int32
	var hH, hI, c0, hJ, hK, c1, hL, aB, aC, hM, hN, c2, aD, hO, c3, hP int32
	var hQ, c4, bo, hR, hS, hT, hU, hV, hW, hX, c5, hY, hZ, h0, c6, h1 int32
	var G, h2, h3, h4, h5, h6, h7, c7, aE, h8, c8, bp, h9, ia, ib, bq int32
	var c9, ic, br, id, ie, ig, ih, ii, ac, ij, ik, il, im, in, N, ad int32
	var O, da, db, io, ip, iq, ir, is, it, iu, bs, iv, iw, dc, bt, dd int32
	var ix, iy, de, df, aF, bu, ae, iz, dg, iA, iB, bv, iC, iD, dh, iE int32
	var iF, di, dj, iG, iH, iI, iJ, iK, iL, af, iM, iN, iO, iP, r, iQ int32
	var g, h, i, j, k, l, n, iR, iS, iT, iU, iV, iW, C, iX, iY int32
	var iZ int32
	var dk int64
	P = 0
	dl = m.G1
	if dl == 2 {
		goto B
	}
	c = l0
	p = l1
	q = l2
	H = l3
	bw = P
	bx = P
	ag = P
	by = P
C:
	dy = m.G1
	if dy == 2 {
		goto D
	}
	e = P
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	aG = bw
	x = bx
	Q = by
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	ah = aG
I:
	dK = m.G1
	if dK|ah == 0 {
		aM = ag
		al = c + 16
		goto i
	}
	dL = m.G1
	bB = 0
	if base.B2i32(dL == bB)|base.B2i32(e == bB) != 0 {
		goto J
	}
	y = ah
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	aL = ag
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	bO = y
O:
	aM = aL
	al = bO
i:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	d = al
	f = aM
Q:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	z = H
S:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	s = x
U:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	t = q
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	cw = p
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	as = cw
aa:
	fU = m.G1
	if fU|as == 0 {
		aw = z
		ax = c + 16
		goto j
	}
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	B = as
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	bf = z
ae:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	cI = B
ag:
	aw = bf
	ax = cI
j:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	bg = ax
ai:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	gC = m.G1
	if gC == 0 {
		r = s
		goto b
	}
	F = bg
	W = t
	bh = aw
	ay = s
al:
	gD = m.G1
	if gD == 0 {
		goto am
	}
	v = bh
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	o = ay
ap:
	gI = m.G1
	if gI == 0 {
		goto aq
	}
	X = W
ar:
	gK = m.G1
	if X != 0 {
		goto as
	}
	cK = 1
at:
	if cK != 0 {
		goto au
	}
	bq = F
	c9 = X
av:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 14) != 0 {
		goto aw
	}
ax:
	r = o
b:
	iQ = m.G1
	if iQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 32
	dp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+16))
	du = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dq
	p = dx
	q = dr
	H = ds
	bw = dt
	bx = du
	ag = dv
	by = dw
	goto C
a:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = n
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = Q
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 32
	m.StepsLeft = b
	return 0
D:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	e = dE
	goto E
F:
	dG = m.G0
	bz = dG - 16
	m.G0 = bz
	bA = 0
	aG = base.B2i32(q == bA)
	x = bA
	Q = bz
	goto G
H:
	if aG != 0 {
		r = x
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dI == 0 {
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		ah = base.B2i32(dJ&64 == 0)
		goto I
	}
	r = q
	goto b
J:
	aH = 0
	dM = m.G1
	if dM == 2 {
		goto az
	}
	bD = aH
	bE = aH
aA:
	dT = m.G1
	if dT == 2 {
		goto aB
	}
	bF = aH
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	ai = bD
	aj = bE
aE:
	d3 = m.G1
	if d3 == 0 {
		goto aF
	}
	ak = ai
aG:
	d5 = m.G1
	bI = 0
	if base.B2i32(d5 == bI)|base.B2i32(bF == bI) != 0 {
		goto aH
	}
	bJ = ak
aI:
	aI = bJ
k:
	d8 = m.G1
	if d8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ei = m.G1
	if ei == 1 {
		g = p
		h = q
		i = H
		j = ah
		k = x
		l = ag
		n = 0
		goto a
	}
	y = bL
	goto K
az:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = dR
	bE = dS
	goto aA
aK:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aj
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	bL = 0
	goto l
aB:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bF = dZ
	goto aC
aD:
	d1 = m.G0
	bG = d1 - 16
	m.G0 = bG
	d2 = *(*int32)(unsafe.Add(a, _consts[95]))
	ai = d2
	aj = bG
	goto aE
aF:
	if ai == 0 {
		goto aL
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[96]))
	if d4 == 0 {
		aI = ai
		goto k
	}
	m.StepsLeft = b - 1
	bH = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bH
	ak = bH
	goto aG
aL:
	aI = 28502384
	goto k
aH:
	m.StepsLeft = b - 1
	d6 = Fn11218(m, ak)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aK
	}
	bJ = d6
	goto aI
aJ:
	m.G0 = aj + 16
	bL = aI
	goto l
L:
	ek = base.B2i32(y == 0)
	if y == 0 {
		aK = ek
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if bM != 0 {
		aK = bM
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if aJ != 0 {
		aK = aJ
		goto c
	}
	aM = aJ
	al = c + 16
	goto i
c:
	aL = aK
	goto M
N:
	m.StepsLeft = b - 1
	em = Fn10890(m, c, y)
	a = m.M
	b = m.StepsLeft
	bN = 1
	en = m.G1
	if en == bN {
		g = p
		h = q
		i = H
		j = y
		k = x
		l = aL
		n = bN
		goto a
	}
	bO = em
	goto O
P:
	bP = *(*int32)(unsafe.Add(a, uint32(al+24)))
	d = bP
	f = base.B2i32(bP == 0)
	goto Q
R:
	if f == 0 {
		goto aM
	}
	if H == 0 {
		r = x
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = eu
	goto S
aM:
	aN = 0
	bQ = d + 20
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if eq&1 == aN {
		goto aN
	}
	aO = bQ
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP <= 0 {
		aT = aN
		goto m
	}
	if 174 < uint32(p) {
		goto aP
	}
	am = p
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	bS = 2
	bT = bR + aP<<(uint(bS)%32)
	bU = 1
	bV = aP - bU
	aQ = am & bV
	bW = *(*int32)(unsafe.Add(a, uint32(bT+aQ<<(uint(bS)%32))))
	if am != int32(uint32(bW)>>(uint(bU)%32)) {
		goto aR
	}
	b1 = aQ
aS:
	es = *(*int32)(unsafe.Add(a, uint32(bR+b1<<2)))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = es
	aT = 1
m:
	if aT == 0 {
		F = p
		W = q
		bh = H
		ay = x
		goto al
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = et
	goto b
aN:
	er = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aO = er
	goto aO
aP:
	am = int32(uint32(p) >> 4)
	goto aQ
aR:
	bX = aQ
	bY = bW
	aR = 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY&1 == 0 {
		aT = aN
		goto m
	}
	bZ = 1
	aS = (bX + aR) & bV
	b0 = *(*int32)(unsafe.Add(a, uint32(bT+aS<<2)))
	if am != int32(uint32(b0)>>(uint(bZ)%32)) {
		bX = aS
		bY = b0
		aR = aR + bZ
		goto aT
	}
	b1 = aS
	goto aS
T:
	m.StepsLeft = b - 1
	ew = Fn10909(m, q, z, c)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = p
		h = q
		i = z
		j = d
		k = x
		l = f
		n = 2
		goto a
	}
	s = ew
	goto U
V:
	R = 0
	ez = m.G1
	if ez == 2 {
		goto aU
	}
	A = R
	aU = R
	aV = R
	aW = R
aV:
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	ao = R
aX:
	eP = m.G1
	b2 = 0
	if base.B2i32(eP == b2)|base.B2i32(ao == b2) != 0 {
		goto aY
	}
	D = aW
aZ:
	eS = m.G1
	if eS == 0 {
		goto a0
	}
	aX = aU
	E = aV
a1:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ao == 1) != 0 {
		goto a2
	}
	b8 = aX
a3:
	eY = m.G1
	if eY == 0 {
		goto a4
	}
	aY = b8
a5:
	eZ = m.G1
	if eZ == 0 {
		goto a6
	}
	ap = A
	ch = aY
	a0 = E
a7:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(ao == 2) != 0 {
		goto a8
	}
	cj = ap
a9:
	e3 = m.G1
	if e3 == 0 {
		goto ba
	}
n:
	e4 = m.G1
	if e4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fe = m.G1
	if fe == 1 {
		g = p
		h = q
		i = z
		j = d
		k = s
		l = f
		n = 3
		goto a
	}
	t = ck
	goto W
aU:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	eF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = eE
	aU = eH
	aV = eF
	aW = eG
	goto aV
d:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a5
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	ck = 0
	goto o
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ao = eO
	goto aX
aY:
	b3 = 0
	m.StepsLeft = b - 1
	eQ = Fn5665(m, b3, 16, 27877120)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a1 = A
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = b3
		goto d
	}
	D = eQ
	goto aZ
a0:
	b4 = D + 20
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	b5 = eT & 1
	if b5 != 0 {
		goto bc
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = eU
bd:
	aX = b5
	E = b6
	goto a1
bc:
	b6 = b4
	goto bd
a2:
	m.StepsLeft = b - 1
	eW = Fn8386(m, D)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eX = m.G1
	if eX == b7 {
		a1 = A
		a2 = aX
		a3 = E
		a4 = D
		a5 = b7
		goto d
	}
	b8 = eW
	goto a3
a4:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(E))) = dk
	aY = base.B2i32(A <= 0)
	goto a5
a6:
	if aY != 0 {
		goto n
	}
	aZ = 2
	b9 = 3
	ca = int32(uint32(A) >> (uint(b9) % 32))
	cb = ca | int32(uint32(int32(uint32(A)>>(uint(aZ)%32))|A|ca)>>(uint(aZ)%32))
	cc = 4
	cd = cb | int32(uint32(cb)>>(uint(cc)%32))
	ce = cd | int32(uint32(cd)>>8)
	cf = int32(uint32(ce) >> 16)
	cg = (ce|cf)<<(uint(aZ)%32) + cc
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	ap = cg << (uint(b9) % 32)
	ch = cf
	a0 = E + 12
	goto a7
a8:
	ci = 1
	m.StepsLeft = b - 1
	e1 = Fn5667(m, ci, ap)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == ci {
		a1 = ap
		a2 = ch
		a3 = a0
		a4 = D
		a5 = 2
		goto d
	}
	cj = e1
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cj
	goto n
bb:
	ck = D
	goto o
X:
	a6 = 0
	fg = m.G1
	if fg == 2 {
		goto be
	}
	I = t
	T = p
	J = s
	cl = a6
	cm = a6
bf:
	fq = m.G1
	if fq == 2 {
		goto bg
	}
	a7 = a6
bh:
	fx = m.G1
	if fx == 0 {
		goto bi
	}
	ar = T
	a9 = cl
	U = cm
bj:
	fB = m.G1
	cr = 0
	if base.B2i32(fB == cr)|base.B2i32(a7 == cr) != 0 {
		goto bk
	}
bl:
	fD = m.G1
	if fD == 0 {
		goto bm
	}
	ba = ar
bn:
	fE = m.G1
	if fE == 0 {
		goto bo
	}
bp:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(a7 == 1) != 0 {
		goto bq
	}
e:
	fH = m.G1
	if fH == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fR = m.G1
	if fR == 1 {
		g = p
		h = t
		i = z
		j = d
		k = s
		l = f
		n = 4
		goto a
	}
	cw = cv
	goto Y
be:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	fm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(S)+16))
	I = fl
	T = fm
	J = fn
	cl = fp
	cm = fo
	goto bf
q:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cu
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = I
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a9
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	cv = 0
	goto p
bg:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a7 = fw
	goto bh
bi:
	fy = m.G0
	cn = 16
	a8 = fy - cn
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = I
	co = I + 20
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(I+cn))))
	if fz&1 == 0 {
		goto bs
	}
	cp = co
bt:
	if 174 < uint32(T) {
		goto bu
	}
	cq = T
bv:
	ar = cq
	a9 = cp
	U = a8
	goto bj
bs:
	fA = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fA
	goto bt
bu:
	cq = int32(uint32(T) >> 4)
	goto bv
bk:
	m.StepsLeft = b - 1
	Fn10061(m, a9, ar, J)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ct = ar
		cu = 0
		goto q
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
	ba = base.B2i32(J == 0)
	goto bn
bo:
	if ba != 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5659(m, I, J)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fG = m.G1
	if fG == cs {
		ct = ba
		cu = cs
		goto q
	}
	goto e
br:
	m.G0 = U + 16
	cv = 1
	goto p
Z:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = base.B2i32(fT&64 == 0)
	goto aa
ab:
	bb = 0
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	cy = bb
	cz = bb
bx:
	f3 = m.G1
	if f3 == 2 {
		goto by
	}
	cA = bb
bz:
	ga = m.G1
	if ga == 0 {
		goto bA
	}
	at = cy
	au = cz
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
	av = at
bD:
	gf = m.G1
	cD = 0
	if base.B2i32(gf == cD)|base.B2i32(cA == cD) != 0 {
		goto bE
	}
	cE = av
bF:
	bc = cE
r:
	gi = m.G1
	if gi == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gt = m.G1
	if gt == 1 {
		g = as
		h = t
		i = z
		j = d
		k = s
		l = f
		n = 5
		goto a
	}
	B = cG
	goto ac
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = f1
	cz = f2
	goto bx
bH:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = av
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = au
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cG = 0
	goto s
by:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	cA = f9
	goto bz
bA:
	gb = m.G0
	cB = gb - 16
	m.G0 = cB
	gc = *(*int32)(unsafe.Add(a, _consts[95]))
	at = gc
	au = cB
	goto bB
bC:
	if at == 0 {
		goto bI
	}
	ge = *(*int32)(unsafe.Add(a, _consts[96]))
	if ge == 0 {
		bc = at
		goto r
	}
	m.StepsLeft = b - 1
	cC = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cC
	av = cC
	goto bD
bI:
	bc = 28502384
	goto r
bE:
	m.StepsLeft = b - 1
	gg = Fn11218(m, av)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bH
	}
	cE = gg
	goto bF
bG:
	m.G0 = au + 16
	cG = bc
	goto s
ad:
	gv = base.B2i32(B == 0)
	if B == 0 {
		be = gv
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if cH != 0 {
		be = cH
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if bd != 0 {
		be = bd
		goto f
	}
	aw = bd
	ax = c + 16
	goto j
f:
	bf = be
	goto ae
af:
	m.StepsLeft = b - 1
	gx = Fn10890(m, c, B)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = B
		h = t
		i = bf
		j = d
		k = s
		l = f
		n = 6
		goto a
	}
	cI = gx
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ax+24))) = t
	if t == 0 {
		r = s
		goto b
	}
	cJ = t & 3
	if cJ != 0 {
		r = s
		goto b
	}
	bg = cJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5659(m, c, t)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = bg
		h = t
		i = aw
		j = d
		k = s
		l = f
		n = 7
		goto a
	}
	goto ak
am:
	if bh == 0 {
		r = ay
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	v = gE
	goto an
ao:
	m.StepsLeft = b - 1
	gG = Fn10909(m, W, v, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = F
		h = W
		i = v
		j = d
		k = ay
		l = f
		n = 8
		goto a
	}
	o = gG
	goto ap
aq:
	gJ = *(*int32)(unsafe.Add(a, _consts[64]))
	X = gJ
	goto ar
as:
	cK = gK
	goto at
au:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 9) != 0 {
		goto bJ
	}
	u = X
bK:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 10) != 0 {
		goto bL
	}
	cW = F
bM:
	hr = m.G1
	if hr == 0 {
		goto bN
	}
	aA = cW
bO:
	ht = m.G1
	if ht|aA == 0 {
		aE = c + 16
		goto t
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 11) != 0 {
		goto bP
	}
	G = aA
bQ:
	h2 = m.G1
	if h2 == 0 {
		goto bR
	}
bS:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 12) != 0 {
		goto bT
	}
	c7 = G
bU:
	aE = c7
t:
	h8 = m.G1
	if h8 == 0 {
		goto bV
	}
	bp = aE
bW:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 13) != 0 {
		goto bX
	}
bY:
	ib = m.G1
	if ib == 0 {
		r = o
		goto b
	}
	bq = bp
	c9 = u
	goto av
bJ:
	m.StepsLeft = b - 1
	gM = Fn10084(m, d)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		g = F
		h = X
		i = v
		j = d
		k = o
		l = f
		n = 9
		goto a
	}
	u = gM
	goto bK
bL:
	bi = 0
	gP = m.G1
	if gP == 2 {
		goto bZ
	}
	K = u
	Z = F
	L = o
	cL = bi
	cM = bi
b0:
	gZ = m.G1
	if gZ == 2 {
		goto b1
	}
	bj = bi
b2:
	g6 = m.G1
	if g6 == 0 {
		goto b3
	}
	az = Z
	bl = cL
	aa = cM
b4:
	ha = m.G1
	cR = 0
	if base.B2i32(ha == cR)|base.B2i32(bj == cR) != 0 {
		goto b5
	}
b6:
	hc = m.G1
	if hc == 0 {
		goto b7
	}
	bm = az
b8:
	hd = m.G1
	if hd == 0 {
		goto b9
	}
ca:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(bj == 1) != 0 {
		goto cb
	}
g:
	hg = m.G1
	if hg == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hq = m.G1
	if hq == 1 {
		g = F
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 10
		goto a
	}
	cW = cV
	goto bM
bZ:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 20
	gT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(Y)))
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	K = gU
	Z = gV
	L = gW
	cL = gY
	cM = gX
	goto b0
v:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cU
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = K
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bl
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 20
	cV = 0
	goto u
b1:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bj = g5
	goto b2
b3:
	g7 = m.G0
	cN = 16
	bk = g7 - cN
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = K
	cO = K + 20
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(K+cN))))
	if g8&1 == 0 {
		goto cd
	}
	cP = cO
ce:
	if 174 < uint32(Z) {
		goto cf
	}
	cQ = Z
cg:
	az = cQ
	bl = cP
	aa = bk
	goto b4
cd:
	g9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = g9
	goto ce
cf:
	cQ = int32(uint32(Z) >> 4)
	goto cg
b5:
	m.StepsLeft = b - 1
	Fn10061(m, bl, az, L)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		cT = az
		cU = 0
		goto v
	}
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	bm = base.B2i32(L == 0)
	goto b8
b9:
	if bm != 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5659(m, K, L)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hf = m.G1
	if hf == cS {
		cT = bm
		cU = cS
		goto v
	}
	goto g
cc:
	m.G0 = aa + 16
	cV = 1
	goto u
bN:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aA = base.B2i32(hs&64 == 0)
	goto bO
bP:
	bn = 0
	hv = m.G1
	if hv == 2 {
		goto ch
	}
	cY = bn
	cZ = bn
ci:
	hC = m.G1
	if hC == 2 {
		goto cj
	}
	c0 = bn
ck:
	hJ = m.G1
	if hJ == 0 {
		goto cl
	}
	aB = cY
	aC = cZ
cm:
	hM = m.G1
	if hM == 0 {
		goto cn
	}
	aD = aB
co:
	hO = m.G1
	c3 = 0
	if base.B2i32(hO == c3)|base.B2i32(c0 == c3) != 0 {
		goto cp
	}
	c4 = aD
cq:
	bo = c4
w:
	hR = m.G1
	if hR == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h1 = m.G1
	if h1 == 1 {
		g = aA
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 11
		goto a
	}
	G = c6
	goto bQ
ch:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(cX)))
	hB = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = hA
	cZ = hB
	goto ci
cs:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aD
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aC
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	c6 = 0
	goto x
cj:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	c0 = hI
	goto ck
cl:
	hK = m.G0
	c1 = hK - 16
	m.G0 = c1
	hL = *(*int32)(unsafe.Add(a, _consts[95]))
	aB = hL
	aC = c1
	goto cm
cn:
	if aB == 0 {
		goto ct
	}
	hN = *(*int32)(unsafe.Add(a, _consts[96]))
	if hN == 0 {
		bo = aB
		goto w
	}
	m.StepsLeft = b - 1
	c2 = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = c2
	aD = c2
	goto co
ct:
	bo = 28502384
	goto w
cp:
	m.StepsLeft = b - 1
	hP = Fn11218(m, aD)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cs
	}
	c4 = hP
	goto cq
cr:
	m.G0 = aC + 16
	c6 = bo
	goto x
bR:
	if G == 0 {
		goto y
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if h3 != 0 {
		goto y
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if h4 == 0 {
		aE = c + 16
		goto t
	}
y:
	goto bS
bT:
	m.StepsLeft = b - 1
	h6 = Fn10890(m, c, G)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = G
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 12
		goto a
	}
	c7 = h6
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(aE+24))) = u
	if u == 0 {
		r = o
		goto b
	}
	c8 = u & 3
	if c8 != 0 {
		r = o
		goto b
	}
	bp = c8
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5659(m, c, u)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = bp
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 13
		goto a
	}
	goto bY
aw:
	br = 0
	id = m.G1
	if id == 2 {
		goto cu
	}
	N = d
	ad = bq
	O = o
	da = br
	db = br
cv:
	io = m.G1
	if io == 2 {
		goto cw
	}
	bs = br
cx:
	iv = m.G1
	if iv == 0 {
		goto cy
	}
	aF = ad
	bu = da
	ae = db
cz:
	iz = m.G1
	dg = 0
	if base.B2i32(iz == dg)|base.B2i32(bs == dg) != 0 {
		goto cA
	}
cB:
	iB = m.G1
	if iB == 0 {
		goto cC
	}
	bv = aF
cD:
	iC = m.G1
	if iC == 0 {
		goto cE
	}
cF:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bs == 1) != 0 {
		goto cG
	}
h:
	iF = m.G1
	if iF == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iP = m.G1
	if iP == 1 {
		g = bq
		h = c9
		i = v
		j = d
		k = o
		l = f
		n = 14
		goto a
	}
	goto ax
cu:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 20
	ii = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(ac)))
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	in = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	N = ij
	ad = ik
	O = il
	da = in
	db = im
	goto cv
A:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dj
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = N
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bu
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 20
	goto z
cw:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bs = iu
	goto cx
cy:
	iw = m.G0
	dc = 16
	bt = iw - dc
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = N
	dd = N + 20
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(N+dc))))
	if ix&1 == 0 {
		goto cI
	}
	de = dd
cJ:
	if 174 < uint32(ad) {
		goto cK
	}
	df = ad
cL:
	aF = df
	bu = de
	ae = bt
	goto cz
cI:
	iy = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = iy
	goto cJ
cK:
	df = int32(uint32(ad) >> 4)
	goto cL
cA:
	m.StepsLeft = b - 1
	Fn10061(m, bu, aF, O)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		di = aF
		dj = 0
		goto A
	}
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ae + 12
	bv = base.B2i32(O == 0)
	goto cD
cE:
	if bv != 0 {
		goto h
	}
	if O&3 != 0 {
		goto h
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5659(m, N, O)
	a = m.M
	b = m.StepsLeft
	dh = 1
	iE = m.G1
	if iE == dh {
		di = bv
		dj = dh
		goto A
	}
	goto h
cH:
	m.G0 = ae + 16
	goto z
ay:
	m.G0 = Q + 16
	m.StepsLeft = b
	return r
}
func Fn11265(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ew, ex, ey, ez, eA, aj, eB, eC, eD, bI, bJ, ak, eE, eF, eG int32
	var eH, eI, eJ, eK, c, eL, bK, bL, eM, eN, eO, bM, O, v, eP, bN int32
	var w, eQ, eR, eS, eT, eU, eV, eW, k, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, bO, e5, e6, bP, al, e7, am, bQ, an, ao, e8, bR, e9, bS, x int32
	var fa, fb, fc, fd, fe, bT, ff, fg, fh, fi, fj, ap, fk, y, fl, P int32
	var z, aq, bU, bV, bW, fm, bX, bY, bZ, b0, b1, ar, b2, b3, b4, b5 int32
	var fn, b6, as, Q, at, fo, b7, fp, au, b8, av, A, fq, B, fr, fs int32
	var ft, fu, fv, fw, fx, l, fy, fz, fA, fB, fC, fD, fE, fF, b9, fG int32
	var fH, ca, aw, fI, ax, cb, ay, az, fJ, cc, fK, cd, C, fL, fM, fN int32
	var fO, fP, ce, fQ, fR, fS, fT, fU, aA, cf, fV, D, fW, R, E, aB int32
	var cg, ch, ci, fX, cj, ck, cl, cm, cn, aC, co, cp, cq, cr, fY, cs int32
	var aD, aE, ct, cu, cv, cw, aF, aG, r, fZ, F, f0, f1, f2, f3, f4 int32
	var f5, f6, n, f7, f8, f9, ga, gb, gc, gd, ge, cx, gf, gg, cy, aH int32
	var gh, aI, cz, aJ, aK, gi, cA, gj, cB, G, gk, gl, gm, gn, gp, cC int32
	var gq, gr, gs, gt, gu, aL, gv, S, gw, T, H, aM, cD, cE, cF, gx int32
	var cG, cH, cI, cJ, cK, aN, cL, cM, cN, cO, gy, cP, aO, U, aP, gz int32
	var cQ, gA, cR, aQ, aR, V, gB, I, gC, gD, gE, gF, gG, gH, gI, o int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, cS, gR, gS, cT, aS, gT, aT, cU int32
	var aU, aV, gU, cV, gV, cW, J, gW, gX, gY, gZ, g0, cX, g1, g2, g3 int32
	var g4, g5, aW, g6, W, g7, X, K, aX, cY, cZ, c0, g8, c1, c2, c3 int32
	var c4, c5, aY, c6, c7, c8, c9, g9, da, aZ, Y, a0, ha, db, hb, dc int32
	var a1, a2, a3, i, hc, a4, hd, he, hf, hg, hh, dd, hi, hj, de, df int32
	var hk, hl, hm, hn, ho, hp, hq, dg, hr, dh, hs, ht, di, dj, dk, hu int32
	var dl, Z, dm, hv, aa, a5, hw, dn, hx, hy, hz, a6, do, dp, dq, dr int32
	var hA, hB, hC, hD, hE, hF, ds, hG, hH, hI, hJ, hK, hL, a7, hM, hN int32
	var dt, hO, du, a8, j, hP, dv, hQ, hR, hS, hT, hU, a9, hV, hW, hX int32
	var p, s, dw, hY, hZ, h0, h1, h2, h3, h4, dx, h5, ba, h6, bb, dy int32
	var dz, dA, dB, dC, dD, dE, ab, bc, h7, dF, dG, h8, h9, dH, ia, ib int32
	var ic, id, ie, ig, ih, ii, bd, ij, ik, il, dI, im, be, in, dJ, io int32
	var ip, iq, ir, is, dK, it, iu, ac, bf, iv, iw, ix, iy, iz, iA, iB int32
	var iC, dL, iD, iE, dM, iF, iG, iH, iI, iJ, iK, iL, dN, iM, iN, iO int32
	var dO, iP, bg, iQ, dP, iR, iS, iT, iU, iV, dQ, iW, iX, ad, bh, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, dR, i6, i7, dS, i8, i9, ja, jb, jc int32
	var jd, je, dT, jf, jg, jh, dU, ji, bi, jj, bj, jk, jl, jm, jn, jo int32
	var bk, jp, jq, jr, h, q, dV, js, jt, ju, jv, jw, jx, jy, bl, jz int32
	var ae, jA, dW, dX, af, dY, jB, dZ, jC, jD, d0, d1, d2, bm, ag, jE int32
	var d3, jF, jG, ah, jH, bn, d4, jI, d5, jJ, d6, d7, jK, jL, bo, jM int32
	var d8, jN, jO, d9, ea, eb, ec, jP, jQ, jR, jS, jT, jU, bp, jV, jW int32
	var jX, ed, jY, bq, jZ, j0, ee, j1, j2, br, j3, ef, bs, j4, bt, j5 int32
	var j6, j7, j8, bu, j9, ka, kb, kc, bv, bw, kd, bx, ke, kf, kg, kh int32
	var ki, eg, kj, kk, by, bz, kl, km, kn, ko, kp, kq, kr, bA, ks, eh int32
	var kt, ku, bB, kv, kw, ei, kx, t, ky, ej, ek, kz, kA, kB, kC, kD int32
	var kE, el, kF, kG, kH, em, kI, ai, kJ, kK, bC, kL, kM, kN, kO, kP int32
	var en, kQ, kR, bD, bE, kS, kT, kU, kV, kW, kX, kY, bF, kZ, eo, k0 int32
	var k1, bG, k2, k3, ep, k4, u, k5, eq, er, k6, k7, k8, k9, la, lb int32
	var es, lc, ld, le, et, lf, eu, lg, d, e, f, g, lh, li, lj, lk int32
	var ll, lm, bH, ln, lo, lp int32
	var L, ev int64
	_, _ = eM, j8
	N = 0
	ew = m.G1
	if ew == 2 {
		goto D
	}
	bI = N
	bJ = N
	ak = N
E:
	eE = m.G1
	if eE == 2 {
		goto F
	}
	c = N
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	O = bI
	v = bJ
I:
	eP = m.G1
	bN = 0
	if base.B2i32(eP == bN)|base.B2i32(c == bN) != 0 {
		goto J
	}
	y = ak
K:
	fl = m.G1
	if fl == 0 {
		goto L
	}
	av = O
	A = y
M:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 1) != 0 {
		goto N
	}
	D = av
O:
	fW = m.G1
	if fW == 0 {
		goto P
	}
	aG = D
	r = v
Q:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	S = aG
S:
	gw = m.G1
	if gw == 0 {
		goto T
	}
	aR = S
	V = A
U:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(c == 3) != 0 {
		goto V
	}
	W = aR
W:
	g7 = m.G1
	if g7 == 0 {
		goto X
	}
	a3 = W
	i = V
Y:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
aa:
	hK = m.G1
	if hK == 0 {
		goto ab
	}
	a8 = a3
	j = r
ac:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(c == 5) != 0 {
		goto ad
	}
	be = a8
ae:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 6) != 0 {
		goto af
	}
	bg = be
ag:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
	bi = bg
ai:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 8) != 0 {
		goto aj
	}
	bq = bi
ak:
	jZ = m.G1
	if jZ == 0 {
		goto al
	}
am:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
	br = bq
ao:
	j3 = m.G1
	if j3 == 0 {
		goto ap
	}
	bt = br
aq:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	j7 = m.G1
	if j7 == 0 {
		goto at
	}
	bv = bt
	bw = j
au:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
	ai = bv
aw:
	kJ = m.G1
	if kJ == 0 {
		goto ax
	}
ay:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(c == 12) != 0 {
		goto az
	}
	eu = ai
aA:
	lg = m.G1
	if lg == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b
	return
D:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)))
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bI = eB
	bJ = eD
	ak = eC
	goto E
a:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = g
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = f
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	m.StepsLeft = b
	return
F:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	c = eK
	goto G
H:
	bK = 28521472
	*(*int32)(unsafe.Add(a, _consts[108])) = bK
	bL = 28521464
	*(*int32)(unsafe.Add(a, _consts[109])) = bL
	*(*int32)(unsafe.Add(a, _consts[110])) = bL
	*(*int32)(unsafe.Add(a, _consts[111])) = bK
	*(*int32)(unsafe.Add(a, _consts[112])) = -1
	eM = 28521656
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	eO = eN | 4
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(eO)
	bM = 524288
	O = bM
	v = bM
	goto I
J:
	w = 0
	eQ = m.G1
	if eQ == 2 {
		goto aD
	}
	k = 25319801
aE:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto aF
	}
	bO = w
aG:
	if base.B2i32(eX == 0)|base.B2i32(bO == 0) != 0 {
		goto aH
	}
aI:
	e6 = m.G1
	if e6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fk = m.G1
	if fk == 1 {
		d = O
		e = v
		f = ak
		g = 0
		goto a
	}
	y = ap
	goto K
aD:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	k = eW
	goto aE
aK:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + bT
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = k
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + bT
	ap = 0
	goto f
aF:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bO = e4
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn12574(m)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	bP = Fn12740(m, k, 61)
	a = m.M
	b = m.StepsLeft
	if k == bP {
		goto aL
	}
	al = bP - k
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+k))))
	if e7 != 0 {
		x = w
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[114]))
	if am == 0 {
		x = w
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if bQ == 0 {
		x = w
		goto b
	}
	an = bQ
	ao = am + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e8 = Fn12750(m, k, an, al)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		goto aN
	}
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bS != 0 {
		an = bS
		ao = ao + 4
		goto aM
	}
	x = w
b:
	ap = x
	goto f
aL:
	ap = 0
	goto f
aP:
	x = bR + 1
	goto b
aN:
	bR = an + al
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if e9 == 61 {
		goto aP
	}
	goto aO
L:
	if y != 0 {
		goto aQ
	}
	au = O
	b8 = y
aR:
	*(*int32)(unsafe.Add(a, _consts[115])) = au
	av = au
	A = b8
	goto M
aQ:
	P = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = P + 1
	aq = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	bU = aq & 255
	if bU == 32 {
		P = z
		goto k
	}
	if 4294967290 < uint32(aq-14) {
		P = z
		goto k
	}
	bV = 1
	switch bU - 43 {
	case 0:
		bW = bV
		goto l
	default:
	case 2:
		goto aS
	}
	bX = z - 1
	bY = aq
	bZ = bV
aT:
	b0 = 0
	b1 = bY - 48
	if uint32(b1) <= 9 {
		goto aU
	}
	as = b0
aV:
	if bZ != 0 {
		goto aW
	}
	Q = as
aX:
	at = 8192
	fo = base.B2i32(at < Q)
	if at < Q {
		goto aY
	}
	b7 = at
aZ:
	fp = base.I32_div_s(b7+4095, int32(4096))
	au = fp << 12
	b8 = fo
	goto aR
l:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bX = z
	bY = fm
	bZ = bW
	goto aT
aS:
	bW = 0
	goto l
aU:
	ar = bX + 1
	b2 = b1
	b3 = b0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 10
	b5 = b3*b4 - b2
	fn = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	b6 = fn - 48
	if uint32(b6) < uint32(b4) {
		ar = ar + 1
		b2 = b6
		b3 = b5
		goto a0
	}
	as = b5
	goto aV
aW:
	Q = 0 - as
	goto aX
aY:
	b7 = Q
	goto aZ
N:
	B = 0
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	l = 25319857
a2:
	fy = m.G1
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	b9 = B
a4:
	if base.B2i32(fy == 0)|base.B2i32(b9 == 0) != 0 {
		goto a5
	}
a6:
	fH = m.G1
	if fH == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = 1
	fV = m.G1
	if fV == cf {
		d = av
		e = v
		f = A
		g = cf
		goto a
	}
	D = aA
	goto O
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	l = fx
	goto a2
a8:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + ce
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = l
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + ce
	aA = 0
	goto g
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b9 = fF
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn12574(m)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto a8
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	ca = Fn12740(m, l, 61)
	a = m.M
	b = m.StepsLeft
	if l == ca {
		goto a9
	}
	aw = ca - l
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aw+l))))
	if fI != 0 {
		C = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[114]))
	if ax == 0 {
		C = B
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cb == 0 {
		C = B
		goto c
	}
	ay = cb
	az = ax + 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fJ = Fn12750(m, l, ay, aw)
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		goto bb
	}
bc:
	cd = *(*int32)(unsafe.Add(a, uint32(az)))
	if cd != 0 {
		ay = cd
		az = az + 4
		goto ba
	}
	C = B
c:
	aA = C
	goto g
a9:
	aA = 0
	goto g
bd:
	C = cc + 1
	goto c
bb:
	cc = ay + aw
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fK == 61 {
		goto bd
	}
	goto bc
P:
	if D != 0 {
		goto be
	}
	cw = D
	aF = v
bf:
	*(*int32)(unsafe.Add(a, _consts[116])) = aF
	aG = cw
	r = aF
	goto Q
be:
	R = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = R + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cg = aB & 255
	if cg == 32 {
		R = E
		goto m
	}
	if 4294967290 < uint32(aB-14) {
		R = E
		goto m
	}
	ch = 1
	switch cg - 43 {
	case 0:
		ci = ch
		goto n
	default:
	case 2:
		goto bg
	}
	cj = E - 1
	ck = aB
	cl = ch
bh:
	cm = 0
	cn = ck - 48
	if uint32(cn) <= 9 {
		goto bi
	}
	aD = cm
bj:
	if cl != 0 {
		goto bk
	}
	aE = aD
bl:
	ct = 65536
	if ct < aE {
		goto bm
	}
	cu = ct
bn:
	cv = base.I32_div_s(cu+4095, int32(4096))
	cw = cv
	aF = cv << 12
	goto bf
n:
	fX = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	cj = E
	ck = fX
	cl = ci
	goto bh
bg:
	ci = 0
	goto n
bi:
	aC = cj + 1
	co = cn
	cp = cm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 10
	cr = cp*cq - co
	fY = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	cs = fY - 48
	if uint32(cs) < uint32(cq) {
		aC = aC + 1
		co = cs
		cp = cr
		goto bo
	}
	aD = cr
	goto bj
bk:
	aE = 0 - aD
	goto bl
bm:
	cu = aE
	goto bn
R:
	F = 0
	f0 = m.G1
	if f0 == 2 {
		goto bp
	}
	n = 25319776
bq:
	f7 = m.G1
	f8 = m.G1
	if f8 == 2 {
		goto br
	}
	cx = F
bs:
	if base.B2i32(f7 == 0)|base.B2i32(cx == 0) != 0 {
		goto bt
	}
bu:
	gg = m.G1
	if gg == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gv = m.G1
	if gv == 1 {
		d = aG
		e = r
		f = A
		g = 2
		goto a
	}
	S = aL
	goto S
bp:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	n = f6
	goto bq
bw:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cC
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = n
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cC
	aL = 0
	goto h
br:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cx = ge
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn12574(m)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bw
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	cy = Fn12740(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == cy {
		goto bx
	}
	aH = cy - n
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aH+n))))
	if gh != 0 {
		G = F
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[114]))
	if aI == 0 {
		G = F
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cz == 0 {
		G = F
		goto d
	}
	aJ = cz
	aK = aI + 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gi = Fn12750(m, n, aJ, aH)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto bz
	}
bA:
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cB != 0 {
		aJ = cB
		aK = aK + 4
		goto by
	}
	G = F
d:
	aL = G
	goto h
bx:
	aL = 0
	goto h
bB:
	G = cA + 1
	goto d
bz:
	cA = aJ + aH
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if gj == 61 {
		goto bB
	}
	goto bA
T:
	if S != 0 {
		goto bC
	}
	cR = A
	aQ = 65536
bD:
	*(*int32)(unsafe.Add(a, _consts[117])) = aQ
	aR = aQ
	V = cR
	goto U
bC:
	T = S
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = T + 1
	aM = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cD = aM & 255
	if cD == 32 {
		T = H
		goto o
	}
	if 4294967290 < uint32(aM-14) {
		T = H
		goto o
	}
	cE = 1
	switch cD - 43 {
	case 0:
		cF = cE
		goto p
	default:
	case 2:
		goto bE
	}
	cG = H - 1
	cH = aM
	cI = cE
bF:
	cJ = 0
	cK = cH - 48
	if uint32(cK) <= 9 {
		goto bG
	}
	aO = cJ
bH:
	if cI != 0 {
		goto bI
	}
	U = aO
bJ:
	aP = 8192
	gz = base.B2i32(aP < U)
	if aP < U {
		goto bK
	}
	cQ = aP
bL:
	gA = base.I32_div_s(cQ+4095, int32(4096))
	cR = gz
	aQ = gA << 12
	goto bD
p:
	gx = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	cG = H
	cH = gx
	cI = cF
	goto bF
bE:
	cF = 0
	goto p
bG:
	aN = cG + 1
	cL = cK
	cM = cJ
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 10
	cO = cM*cN - cL
	gy = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cP = gy - 48
	if uint32(cP) < uint32(cN) {
		aN = aN + 1
		cL = cP
		cM = cO
		goto bM
	}
	aO = cO
	goto bH
bI:
	U = 0 - aO
	goto bJ
bK:
	cQ = U
	goto bL
V:
	I = 0
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	o = 25319827
bO:
	gJ = m.G1
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	cS = I
bQ:
	if base.B2i32(gJ == 0)|base.B2i32(cS == 0) != 0 {
		goto bR
	}
bS:
	gS = m.G1
	if gS == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g6 = m.G1
	if g6 == 1 {
		d = aR
		e = r
		f = V
		g = 3
		goto a
	}
	W = aW
	goto W
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	o = gI
	goto bO
bU:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cX
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = o
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cX
	aW = 0
	goto i
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cS = gQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn12574(m)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bU
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	cT = Fn12740(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == cT {
		goto bV
	}
	aS = cT - o
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+o))))
	if gT != 0 {
		J = I
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[114]))
	if aT == 0 {
		J = I
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cU == 0 {
		J = I
		goto e
	}
	aU = cU
	aV = aT + 4
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gU = Fn12750(m, o, aU, aS)
	a = m.M
	b = m.StepsLeft
	if gU == 0 {
		goto bX
	}
bY:
	cW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cW != 0 {
		aU = cW
		aV = aV + 4
		goto bW
	}
	J = I
e:
	aW = J
	goto i
bV:
	aW = 0
	goto i
bZ:
	J = cV + 1
	goto e
bX:
	cV = aU + aS
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if gV == 61 {
		goto bZ
	}
	goto bY
X:
	if W != 0 {
		goto b0
	}
	dc = V
	a1 = 262144
b1:
	*(*int32)(unsafe.Add(a, _consts[118])) = a1
	if r == 0 {
		goto b2
	}
b3:
	if a1 == 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, _consts[66])) = 28521456
	m.StepsLeft = b - 1
	Fn10106(m, 28518920)
	a = m.M
	b = m.StepsLeft
	a2 = 28484328
	*(*int32)(unsafe.Add(a, _consts[64])) = a2
	*(*int32)(unsafe.Add(a, _consts[119])) = a2
	a3 = a2
	i = dc
	goto Y
b0:
	X = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = X + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	cY = aX & 255
	if cY == 32 {
		X = K
		goto q
	}
	if 4294967290 < uint32(aX-14) {
		X = K
		goto q
	}
	cZ = 1
	switch cY - 43 {
	case 0:
		c0 = cZ
		goto r
	default:
	case 2:
		goto b6
	}
	c1 = K - 1
	c2 = aX
	c3 = cZ
b7:
	c4 = 0
	c5 = c2 - 48
	if uint32(c5) <= 9 {
		goto b8
	}
	aZ = c4
b9:
	if c3 != 0 {
		goto ca
	}
	Y = aZ
cb:
	a0 = 65536
	ha = base.B2i32(a0 < Y)
	if a0 < Y {
		goto cc
	}
	db = a0
cd:
	hb = base.I32_div_s(db+4095, int32(4096))
	dc = ha
	a1 = hb << 12
	goto b1
r:
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	c1 = K
	c2 = g8
	c3 = c0
	goto b7
b6:
	c0 = 0
	goto r
b8:
	aY = c1 + 1
	c6 = c5
	c7 = c4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 10
	c9 = c7*c8 - c6
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	da = g9 - 48
	if uint32(da) < uint32(c8) {
		aY = aY + 1
		c6 = da
		c7 = c9
		goto ce
	}
	aZ = c9
	goto b9
ca:
	Y = 0 - aZ
	goto cb
cc:
	db = Y
	goto cd
b2:
	*(*int32)(unsafe.Add(a, _consts[116])) = 4096
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[118])) = 4096
	goto b5
Z:
	a4 = 0
	hd = m.G1
	if hd == 2 {
		goto cf
	}
	de = a4
	df = a4
cg:
	hk = m.G1
	if hk == 2 {
		goto ch
	}
	dg = a4
ci:
	hr = m.G1
	if hr == 0 {
		goto cj
	}
	aa = de
	a5 = df
ck:
	hw = m.G1
	dn = 0
	if base.B2i32(hw == dn)|base.B2i32(dg == dn) != 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 0 {
		goto cn
	}
s:
	hJ = m.G1
	if hJ == 1 {
		d = a3
		e = r
		f = i
		g = 4
		goto a
	}
	goto aa
cf:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	hj = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = hi
	df = hj
	goto cg
co:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aa
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a5
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	goto s
ch:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	dg = hq
	goto ci
cj:
	dh = 0
	hs = *(*int32)(unsafe.Add(a, _consts[66]))
	ht = *(*int32)(unsafe.Add(a, _consts[120]))
	if ht == dh {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Z = Fn12766(m, 1, 1408)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto cr
	}
cs:
	dm = hs + 32
	hv = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(hv+328))) = Z
	aa = Z
	a5 = dm
	goto ck
cp:
	m.StepsLeft = b - 1
	Fn10106(m, 28513680)
	a = m.M
	b = m.StepsLeft
	L = 0
	*(*int64)(unsafe.Add(a, _consts[121])) = L
	di = 28513688
	*(*int32)(unsafe.Add(a, _consts[122])) = di
	*(*int32)(unsafe.Add(a, _consts[123])) = di
	*(*int64)(unsafe.Add(a, _consts[124])) = L
	*(*int64)(unsafe.Add(a, _consts[125])) = L
	*(*int64)(unsafe.Add(a, _consts[126])) = L
	*(*int32)(unsafe.Add(a, _consts[127])) = -1
	*(*int64)(unsafe.Add(a, _consts[128])) = L
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = dj
	m.StepsLeft = b - 1
	dk = Fn12627(m, 30)
	a = m.M
	b = m.StepsLeft
	if dj < dk {
		goto ct
	}
	dl = dh
cu:
	*(*int32)(unsafe.Add(a, _consts[120])) = 28513680
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(dl)
	goto cq
ct:
	hu = base.I32_rem_u_s(int32(65536), dk)
	dl = base.B2i32(hu == 0)
	goto cu
cr:
	m.StepsLeft = b - 1
	Fn10106(m, Z+1352)
	a = m.M
	b = m.StepsLeft
	goto cs
cl:
	m.StepsLeft = b - 1
	Fn5643(m, aa)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto co
	}
	goto cm
cn:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(aa+1404))) = hz
	a6 = *(*int32)(unsafe.Add(a, _consts[131]))
	do = a6 & -3
	dp = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(base.B2i32(do != dp))
	if do != 0 {
		goto cv
	}
	dq = dp
cw:
	if a6&1 != 0 {
		goto cx
	}
	dr = dq
cy:
	*(*int32)(unsafe.Add(a, _consts[133])) = dr
	goto s
cv:
	dq = 6
	goto cw
cx:
	dr = a6
	goto cy
ab:
	hL = m.G0
	a7 = hL - 16
	m.G0 = a7
	hM = *(*int32)(unsafe.Add(a, _consts[64]))
	if hM == 0 {
		goto cz
	}
cA:
	m.G0 = a7 + 16
	dt = 0
	hO = *(*int32)(unsafe.Add(a, _consts[119]))
	du = hO + 324
	*(*int32)(unsafe.Add(a, uint32(du))) = dt
	a8 = du
	j = dt
	goto ac
cz:
	m.StepsLeft = b - 1
	hN = Fn11164(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = hN
	goto cA
ad:
	dv = 0
	hQ = m.G1
	if hQ == 2 {
		goto cB
	}
	p = 28522108
	s = 16
	dw = dv
cC:
	hY = m.G1
	if hY == 2 {
		goto cD
	}
	dx = dv
cE:
	h5 = m.G1
	if h5 == 0 {
		goto cF
	}
	ba = dw
cG:
	h6 = m.G1
	if h6 == 0 {
		goto cH
	}
	ab = s
	bc = ba
cI:
	h7 = m.G1
	dF = 0
	if base.B2i32(h7 == dF)|base.B2i32(dx == dF) != 0 {
		goto cJ
	}
	dH = ab
cK:
	ia = m.G1
	if ia == 0 {
		goto cL
	}
t:
	ib = m.G1
	if ib == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	im = m.G1
	if im == 1 {
		d = a8
		e = j
		f = i
		g = 5
		goto a
	}
	be = dI
	goto ae
cB:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 12
	hU = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a9)))
	hW = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	p = hV
	s = hW
	dw = hX
	goto cC
cN:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 12
	dI = 0
	goto u
cD:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dx = h4
	goto cE
cF:
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(p))) = ev
	ba = base.B2i32(s <= 0)
	goto cG
cH:
	if ba != 0 {
		goto t
	}
	bb = 2
	dy = 3
	dz = int32(uint32(s) >> (uint(dy) % 32))
	dA = dz | int32(uint32(int32(uint32(s)>>(uint(bb)%32))|s|dz)>>(uint(bb)%32))
	dB = 4
	dC = dA | int32(uint32(dA)>>(uint(dB)%32))
	dD = dC | int32(uint32(dC)>>8)
	dE = (dD|int32(uint32(dD)>>16))<<(uint(bb)%32) + dB
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	ab = dE << (uint(dy) % 32)
	bc = p + 12
	goto cI
cJ:
	dG = 1
	m.StepsLeft = b - 1
	h8 = Fn5667(m, dG, ab)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == dG {
		goto cN
	}
	dH = h8
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dH
	goto t
cM:
	dI = p
	goto u
af:
	dJ = 0
	io = m.G1
	if io == 2 {
		goto cO
	}
	ac = 28522124
	bf = dJ
cP:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cQ
	}
	dL = dJ
cR:
	if base.B2i32(iv == 0)|base.B2i32(dL == 0) != 0 {
		goto cS
	}
	dM = ac
cT:
	iF = m.G1
	if iF == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iP = m.G1
	if iP == 1 {
		d = be
		e = j
		f = i
		g = 6
		goto a
	}
	bg = dO
	goto ag
cO:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(dK)))
	iu = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ac = it
	bf = iu
	goto cP
cV:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ac
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bf
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dO = 0
	goto v
cQ:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	dL = iC
	goto cR
cS:
	m.StepsLeft = b - 1
	iD = Fn9438(m, ac, 27875728, bf)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cV
	}
	dM = iD
	goto cT
cU:
	dO = dM
	goto v
ah:
	dP = 0
	iR = m.G1
	if iR == 2 {
		goto cW
	}
	ad = 28521692
	bh = dP
cX:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto cY
	}
	dR = dP
cZ:
	if base.B2i32(iY == 0)|base.B2i32(dR == 0) != 0 {
		goto c0
	}
	dS = ad
c1:
	i8 = m.G1
	if i8 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ji = m.G1
	if ji == 1 {
		d = bg
		e = j
		f = i
		g = 7
		goto a
	}
	bi = dU
	goto ai
cW:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 8
	iV = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iX = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	ad = iW
	bh = iX
	goto cX
c3:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ad
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bh
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	dU = 0
	goto w
cY:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	dR = i5
	goto cZ
c0:
	m.StepsLeft = b - 1
	i6 = Fn9438(m, ad, 27875736, bh)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto c3
	}
	dS = i6
	goto c1
c2:
	dU = dS
	goto w
aj:
	bj = 0
	jk = m.G1
	if jk == 2 {
		goto c4
	}
	h = 28522148
	q = bj
	dV = bj
c5:
	js = m.G1
	if js == 2 {
		goto c6
	}
	bl = bj
c7:
	jz = m.G1
	if jz != 0 {
		goto c8
	}
	ae = base.B2i32(134217728 <= uint32(q))
c9:
	jA = m.G1
	if jA == 0 {
		goto da
	}
	bm = q
	ag = ae
db:
	jE = m.G1
	d3 = 0
	if base.B2i32(jE == d3)|base.B2i32(bl == d3) != 0 {
		goto dc
	}
	ah = bm
dd:
	jH = m.G1
	if jH == 0 {
		goto de
	}
	d6 = ah
	d7 = ag
df:
	jK = m.G1
	if jK == 0 {
		goto dg
	}
	bo = h
dh:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(bl == 1) != 0 {
		goto di
	}
dj:
	jO = m.G1
	if jO == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jY = m.G1
	if jY == 1 {
		d = bi
		e = j
		f = i
		g = 8
		goto a
	}
	bq = ed
	goto ak
c4:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bk)))
	jq = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	h = jp
	q = jr
	dV = jq
	goto c5
y:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = ec
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = d9
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = eb
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	ed = 0
	goto x
c6:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bl = jy
	goto c7
c8:
	ae = dV
	goto c9
da:
	if ae != 0 {
		d6 = q
		d7 = ae
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 27875728
	dW = 32 - base.I32_clz(q)
	dX = 2
	if uint32(dX) < uint32(dW) {
		goto dl
	}
	af = dX
dm:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	dY = af << 3
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(h+1))) = uint16(jB)
	dZ = int32(8) << (uint(af) % 32)
	jC = base.B2i32(uint32(q) < 16)
	if uint32(q) < 16 {
		goto dn
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[97])))
	d0 = jD << 2
	d1 = d0
	d2 = int32(int64(dZ) + int64(d0))
do:
	bm = d1
	ag = d2
	goto db
dl:
	af = dW
	goto dm
dn:
	d1 = jC
	d2 = dZ
	goto do
dc:
	m.StepsLeft = b - 1
	jF = Fn5828(m, ag)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		d9 = h
		ea = bm
		eb = ag
		ec = 0
		goto y
	}
	ah = jF
	goto dd
de:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(bn) < 5 {
		goto j
	}
	d4 = int32(int64(int32(8)<<(uint(bn)%32)) + int64(ah))
	if d4 == 0 {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bn<<3)+uint32(_consts[97])))
	d5 = jI << 2
	if d5 == 0 {
		goto j
	}
	base.MemoryFill(m, d4, int32(0), d5)
j:
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(jJ)
	ed = h
	goto x
dg:
	jL = *(*int32)(unsafe.Add(a, _consts[24]))
	bo = jL
	goto dh
di:
	m.StepsLeft = b - 1
	Fn5089(m, bo, 25252999, 0)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	jN = m.G1
	if jN == d8 {
		d9 = bo
		ea = d6
		eb = d7
		ec = d8
		goto y
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[135])) = 3
	goto am
an:
	ee = 1
	m.StepsLeft = b - 1
	j1 = Fn5667(m, ee, 64)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == ee {
		d = bq
		e = j
		f = i
		g = 9
		goto a
	}
	br = j1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[136])) = br
	ef = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ef
	bs = *(*int32)(unsafe.Add(a, _consts[138]))
	if bs == 0 {
		goto dp
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	Fn11163(m, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j4+228))) = bs
dp:
	*(*int32)(unsafe.Add(a, _consts[139])) = 28484728
	m.StepsLeft = b - 1
	Fn10106(m, 28510952)
	a = m.M
	b = m.StepsLeft
	bt = ef
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn11242(m, 28484728, 0, 28521456)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		d = bt
		e = j
		f = i
		g = 10
		goto a
	}
	goto as
at:
	j8 = 28484752
	bu = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[46])) = bu
	j9 = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(j9+228))) = bu
	ka = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	kb = Fn12427(m)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(kc+100))) = kb
	*(*int32)(unsafe.Add(a, _consts[141])) = -1
	bv = ka
	bw = bu
	goto au
av:
	bx = 0
	ke = m.G1
	if ke == 2 {
		goto dq
	}
	by = bx
	bz = bx
dr:
	kl = m.G1
	if kl == 2 {
		goto ds
	}
	bA = bx
dt:
	ks = m.G1
	eh = 0
	if base.B2i32(ks == eh)|base.B2i32(bA == eh) != 0 {
		goto du
	}
	bB = bz
dv:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(bA == 1) != 0 {
		goto dw
	}
	t = by
dx:
	ky = m.G1
	if ky == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kI = m.G1
	if kI == 1 {
		d = bv
		e = bw
		f = i
		g = 11
		goto a
	}
	ai = em
	goto aw
dq:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 8
	ki = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(eg)))
	kk = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	by = kj
	bz = kk
	goto dr
A:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = ek
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(el))) = by
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ej
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 8
	em = 0
	goto z
ds:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bA = kr
	goto dt
du:
	m.StepsLeft = b - 1
	kt = Fn5828(m, 48)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		ej = bz
		ek = 0
		goto A
	}
	bB = kt
	goto dv
dw:
	m.StepsLeft = b - 1
	kw = Fn5828(m, 24)
	a = m.M
	b = m.StepsLeft
	ei = 1
	kx = m.G1
	if kx == ei {
		ej = bB
		ek = ei
		goto A
	}
	t = kw
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bB
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 27875728
	*(*int64)(unsafe.Add(a, uint32(t))) = 770
	em = t
	goto z
ax:
	*(*int32)(unsafe.Add(a, _consts[98])) = ai
	goto ay
az:
	bC = 0
	kL = m.G1
	if kL == 2 {
		goto dz
	}
	bD = bC
	bE = bC
dA:
	kS = m.G1
	if kS == 2 {
		goto dB
	}
	bF = bC
dC:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(bF == eo) != 0 {
		goto dD
	}
	bG = bE
dE:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(bF == 1) != 0 {
		goto dF
	}
	u = bD
dG:
	k5 = m.G1
	if k5 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lf = m.G1
	if lf == 1 {
		d = ai
		e = bw
		f = i
		g = 12
		goto a
	}
	eu = et
	goto aA
dz:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 8
	kP = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(en)))
	kR = *(*int32)(unsafe.Add(a, uint32(en)+4))
	bD = kQ
	bE = kR
	goto dA
C:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = er
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bD
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = eq
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 8
	et = 0
	goto B
dB:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	bF = kY
	goto dC
dD:
	m.StepsLeft = b - 1
	k0 = Fn5828(m, 48)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		eq = bE
		er = 0
		goto C
	}
	bG = k0
	goto dE
dF:
	m.StepsLeft = b - 1
	k3 = Fn5828(m, 24)
	a = m.M
	b = m.StepsLeft
	ep = 1
	k4 = m.G1
	if k4 == ep {
		eq = bG
		er = ep
		goto C
	}
	u = k3
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 27875728
	*(*int64)(unsafe.Add(a, uint32(u))) = 770
	et = u
	goto B
aB:
	*(*int32)(unsafe.Add(a, _consts[142])) = eu
	goto aC
}
func Fn11834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, z, A, B, C, D, c, E, F, G, H, I, J, K, L, g int32
	var j, k, l, n, o, p, r, N, O, P, Q, R, S, T, s, U int32
	var t, e, u, V, W, q, v, w, h, X, x, Y, Z, y, b, aa int32
	var ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak int32
	var al, am, an int64
	i = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	r = i
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	s = i
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = r
	u = i
g:
	V = m.G1
	if V == 0 {
		goto h
	}
i:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(s == x) != 0 {
		goto j
	}
	y = e
k:
	b = y
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 32
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = E
	j = L
	k = F
	l = G
	n = H
	o = I
	p = J
	r = K
	goto c
n:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 32
	m.StepsLeft = f
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	e = t
	u = base.B2i32(t == 0)
	goto g
h:
	if u != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = W - q
	w = e + q
	h = (-12 - w) & 3
	if uint32(v) < uint32(h) {
		goto a
	}
	if !(uint32(v-h) < 36) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + q + 36
		b = h + (w + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	Y = Fn11636(m, g, 36, 4)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	y = Y
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ab = 92
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	m.StepsLeft = f
	return b
}
func Fn12053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cj, ck, cl, cm, cn, e, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, c, aB, a9, ba, bb, bc, K, q, bd, L, r, cz, cA, cB int32
	var cC, cD, cE, cF, s, cG, cH, be, bf, bg, o, t, N, O, d, cI int32
	var bh, cJ, bi, cK, bj, bk, aC, cL, u, P, bl, cM, aD, bm, v, bn int32
	var bo, bp, cN, bq, br, Q, bs, cO, bt, bu, bv, R, w, x, y, S int32
	var T, cP, cQ, bw, U, V, W, X, cR, bx, by, cS, bz, bA, bB, bC int32
	var cT, cU, bD, cV, bE, bF, bG, h, i, aE, k, aF, z, aG, A, cW int32
	var cX, bH, aH, Y, l, cY, bI, aI, bJ, aJ, bK, bL, cZ, aK, bM, Z int32
	var aL, aM, aN, aO, c0, aP, c1, B, aa, c2, aQ, bN, C, bO, bP, bQ int32
	var c3, bR, bS, ab, bT, c4, bU, bV, bW, D, ac, E, p, ad, c5, bX int32
	var c6, ae, af, ag, ah, c7, aR, c8, bY, bZ, b0, b1, c9, da, n, b2 int32
	var b3, b4, b5, aS, aT, db, aU, dc, dd, ai, aV, aj, ak, F, de, df int32
	var dg, j, aW, aX, al, am, aY, aZ, dh, a0, di, G, an, dj, a1, b6 int32
	var H, b7, b8, b9, dk, ca, cb, ao, cc, dl, cd, ce, cf, ap, a2, aq int32
	var I, a3, dm, cg, dn, a4, a5, a6, a7, do, ch, dp, dq, dr, a8, ds int32
	var dt, ci, J, du, ar, as, at, au, av, aw, ax, ay, az, aA, dv, dw int32
	var dx, dy, dz, dA, f, dB, dC, dD int32
	g = 0
	cj = m.G1
	if cj == 2 {
		goto j
	}
	c = l0
	aB = l1
	a9 = g
	ba = g
	bb = g
	bc = g
	K = g
	q = g
	bd = g
	L = g
	r = g
k:
	cz = m.G1
	if cz == 2 {
		goto l
	}
	s = g
m:
	cG = m.G1
	if cG == 0 {
		goto n
	}
	o = a9
	t = ba
	N = bb
	O = bc
	d = bd
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	R = o
	w = t
	x = N
	y = O
	S = K
	T = L
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
	U = R
	V = q
	W = T
	X = r
s:
	cR = m.G1
	bx = 0
	if base.B2i32(cR == bx)|base.B2i32(s == bx) != 0 {
		goto t
	}
u:
	bz = U
	bA = V
	bB = W
	bC = X
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	bE = bz
	bF = w
	bG = y
x:
	h = bE
	i = bF
	aE = x
	k = bG
	aF = S
	z = bA
	aG = bB
	A = bC
c:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	aH = aE
	Y = aF
	l = aG
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	Z = h
	aL = i
	aM = aH
	aN = k
	aO = Y
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	D = Z
	ac = aL
	E = aM
	p = aN
	ad = aO
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	ae = c
	af = ac
	ag = ad
	ah = l
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
	n = bY
	b2 = D
	b3 = bZ
	b4 = E
	b5 = p
	aS = b0
	aT = b1
K:
	db = m.G1
	if db == 0 {
		goto L
	}
	ai = n
	aV = b2
	aj = b3
	ak = b4
	F = b5
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(s == 2) != 0 {
		goto N
	}
O:
	dg = m.G1
	if dg == 0 {
		a8 = F
		goto d
	}
	j = ai
	aW = aV
	aX = aj
	al = ak
	am = F
	aY = aS
	aZ = aT
e:
	dh = m.G1
	if dh == 0 {
		goto P
	}
	ap = aW
	a2 = aX
	aq = al
	I = am
	a3 = aY
Q:
	dm = m.G1
	if dm == 0 {
		goto R
	}
	a4 = j
	a5 = a2
	a6 = a3
	a7 = aZ
S:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(s == 3) != 0 {
		goto T
	}
f:
	dq = m.G1
	if dq == 0 {
		goto U
	}
V:
	a8 = I
d:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	ci = a8
X:
	J = ci
a:
	du = m.G1
	if du == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 44
	cn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = co
	aB = cp
	a9 = cq
	ba = cr
	bb = cs
	bc = ct
	K = cu
	q = cy
	bd = cv
	L = cw
	r = cx
	goto k
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aA
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ax
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 44
	m.StepsLeft = b
	return 0
l:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	s = cF
	goto m
n:
	cH = m.G0
	be = cH - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+176)))
	o = bf
	t = bg
	N = base.B2i32(uint32(bg) <= uint32(bf))
	O = 72
	d = be
	goto o
p:
	if N != 0 {
		h = o
		i = t
		aE = N
		k = O
		aF = K
		z = q
		aG = L
		A = r
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cJ = base.B2i32(bh != 46)
	if bh != 46 {
		h = o
		i = t
		aE = cJ
		k = O
		aF = K
		z = q
		aG = L
		A = r
		goto c
	}
	bi = o + 1
	if uint32(bi) < uint32(t) {
		goto Z
	}
	bj = 0
aa:
	bk = 255
	if base.B2i32(uint32((bj&bk-48)&bk) < 10) == 0 {
		J = 72
		goto a
	}
	aC = c + 204
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = cL + 2
	*(*int32)(unsafe.Add(a, uint32(aC))) = u
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	bl = c + 176
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	aD = cM - u
	bm = d + 4
	if P < aD {
		goto ab
	}
ac:
	bt = 0
ad:
	bu = bt
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = u
	w = aC
	x = bv
	y = bu
	S = bl
	T = base.B2i32(bv == 0)
	goto q
Z:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = cK
	goto aa
g:
	bs = u + Q - 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if cO != 95 {
		bt = Q
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bs
	bu = Q
	goto ae
ab:
	v = P
	bn = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = u + v
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[143]))))
	if cN&32 == 0 {
		goto ag
	}
	bq = base.B2i32(bp == 95)
	if bq&bn != 0 {
		goto ah
	}
ai:
	br = v + 1
	if aD != br {
		v = br
		bn = bq
		goto af
	}
	Q = aD
	goto g
ag:
	if v != 0 {
		Q = v
		goto g
	}
	goto ac
ah:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	goto ai
r:
	if T != 0 {
		bz = R
		bA = q
		bB = T
		bC = r
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if x == R+y-1 {
		goto aj
	}
	bw = 161
ak:
	U = bw
	V = x - cQ
	W = c + 4
	X = c + 276
	goto s
aj:
	bw = 162
	goto ak
t:
	by = 1
	m.StepsLeft = b - 1
	Fn11702(m, W, X, V, by, U)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == by {
		ar = c
		as = U
		at = w
		au = x
		av = y
		aw = S
		ax = V
		ay = W
		az = X
		aA = 0
		goto b
	}
	goto u
w:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	bD = y + cU
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = bD
	bF = cV
	bG = 59
	goto x
y:
	if uint32(i) <= uint32(h) {
		J = k
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cX|32 != 101 {
		J = k
		goto a
	}
	bH = h + 1
	aH = 0
	Y = bH
	l = base.B2i32(uint32(i) <= uint32(bH))
	goto z
A:
	if l != 0 {
		j = c
		aW = h
		aX = i
		al = aH
		am = k
		aY = Y
		aZ = l
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aI = bI - 43
	switch aI {
	case 0, 2:
	default:
		j = c
		aW = h
		aX = i
		al = bI
		am = k
		aY = aI
		aZ = l
		goto e
	}
	bJ = c + 204
	aJ = h + 2
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aJ
	bK = 0
	bL = base.B2i32(uint32(i) <= uint32(aJ))
	if bL == bK {
		goto al
	}
	aK = bK
am:
	bM = 255
	Z = base.B2i32(base.B2i32(uint32((aK&bM-48)&bM) < 10) == 0)
	aL = bL
	aM = bJ
	aN = aK
	aO = aI
	goto B
al:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = cZ
	goto am
C:
	if Z != 0 {
		n = c
		b2 = Z
		b3 = aL
		b4 = aM
		b5 = aN
		aS = aO
		aT = l
		goto K
	}
	aP = c + 204
	c1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = B
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	aQ = c2 - B
	bN = d + 8
	if aa < aQ {
		goto an
	}
ao:
	bU = 0
ap:
	bV = bU
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aP
	ac = B
	E = bW
	p = bV
	ad = base.B2i32(bW == 0)
	goto D
h:
	bT = B + ab - 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if c4 != 95 {
		bU = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = bT
	bV = ab
	goto aq
an:
	C = aa
	bO = aa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = B + C
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[143]))))
	if c3&32 == 0 {
		goto as
	}
	bR = base.B2i32(bQ == 95)
	if bR&bO != 0 {
		goto at
	}
au:
	bS = C + 1
	if aQ != bS {
		C = bS
		bO = bR
		goto ar
	}
	ab = aQ
	goto h
as:
	if C != 0 {
		ab = C
		goto h
	}
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	goto au
E:
	if ad != 0 {
		bY = c
		bZ = ac
		b0 = ad
		b1 = l
		goto I
	}
	if ac+p-1 == E {
		goto av
	}
	bX = 161
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ae = E - c6
	af = bX
	ag = c + 4
	ah = c + 276
	goto F
av:
	bX = 162
	goto aw
G:
	aR = 1
	m.StepsLeft = b - 1
	Fn11702(m, ag, ah, ae, aR, af)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aR {
		ar = ae
		as = D
		at = af
		au = E
		av = p
		aw = ag
		ax = z
		ay = ah
		az = A
		aA = aR
		goto b
	}
	goto H
J:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p + da
	a8 = p
	goto d
L:
	aU = *(*int32)(unsafe.Add(a, uint32(n+200)))
	dc = *(*int32)(unsafe.Add(a, uint32(n+172)))
	dd = *(*int32)(unsafe.Add(a, uint32(n+204)))
	ai = dd - aU
	aV = aU
	aj = n + 4
	ak = n + 276
	F = aU - dc
	goto M
N:
	m.StepsLeft = b - 1
	Fn11702(m, aj, ak, F, ai, 149)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		ar = ai
		as = aV
		at = aj
		au = ak
		av = F
		aw = aS
		ax = z
		ay = aT
		az = A
		aA = 2
		goto b
	}
	goto O
P:
	if base.B2i32(uint32((al-48)&255) < 10) == 0 {
		J = am
		goto a
	}
	a0 = j + 204
	di = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = di + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dj = *(*int32)(unsafe.Add(a, uint32(j+176)))
	a1 = dj - G
	b6 = d + 12
	if an < a1 {
		goto ax
	}
ay:
	cd = 0
az:
	ce = cd
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = a0
	a2 = G
	aq = cf
	I = ce
	a3 = base.B2i32(cf == 0)
	goto Q
i:
	cc = G + ao - 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if dl != 95 {
		cd = ao
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = cc
	ce = ao
	goto aA
ax:
	H = an
	b7 = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = G + H
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[143]))))
	if dk&32 == 0 {
		goto aC
	}
	ca = base.B2i32(b9 == 95)
	if ca&b7 != 0 {
		goto aD
	}
aE:
	cb = H + 1
	if a1 != cb {
		H = cb
		b7 = ca
		goto aB
	}
	ao = a1
	goto i
aC:
	if H != 0 {
		ao = H
		goto i
	}
	goto ay
aD:
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	goto aE
R:
	if a3 != 0 {
		goto f
	}
	if a2+I-1 == aq {
		goto aF
	}
	cg = 161
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(j+172)))
	a4 = aq - dn
	a5 = cg
	a6 = j + 4
	a7 = j + 276
	goto S
aF:
	cg = 162
	goto aG
T:
	ch = 1
	m.StepsLeft = b - 1
	Fn11702(m, a6, a7, a4, ch, a5)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == ch {
		ar = a4
		as = ap
		at = a5
		au = aq
		av = I
		aw = a6
		ax = z
		ay = a7
		az = A
		aA = 3
		goto b
	}
	goto f
U:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I + dr
	goto V
W:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(dt)
	ci = 59
	goto X
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn12319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c5 = *(*int32)(unsafe.Add(a, _consts[49]))
	aG = c5
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn9544(m, aG, ac, aE, aF)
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
	dD = *(*int32)(unsafe.Add(a, _consts[60]))
	aH = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn4016(m, aH, ag)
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
	ee = *(*int32)(unsafe.Add(a, _consts[93]))
	aj = ee
	goto aS
aT:
	aI = 1
	m.StepsLeft = b - 1
	eg = Fn4226(m, aj, aI, aI)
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
	ev = Fn4036(m, x, ak)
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
	ez = Fn7669(m, x)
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
	eX = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	eY = Fn4631(m)
	a = m.M
	b = m.StepsLeft
	aR = eX
	aS = eY
	goto a4
a5:
	m.StepsLeft = b - 1
	e0 = Fn9544(m, aR, at, aQ, aS)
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
	fe = *(*int32)(unsafe.Add(a, _consts[144]))
	ff = *(*int32)(unsafe.Add(a, _consts[145]))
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
	fi = Fn10017(m, 25214953, 3)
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
	*(*int32)(unsafe.Add(a, _consts[145])) = aU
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
	fE = *(*int32)(unsafe.Add(a, _consts[93]))
	av = fE
	aw = b1 ^ V - b1
	goto bi
bj:
	aX = 1
	m.StepsLeft = b - 1
	fG = Fn4226(m, av, aX, aX)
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
	cj = Fn12317(m, cb, ca-cb)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(1073741823 < uint64(cj))
	F = cj
	goto ad
br:
	m.StepsLeft = b - 1
	b8 = Fn11925(m, a0, 10, ax-a0)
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
	fX = Fn4269(m, F)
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
	f1 = Fn10905(m, z, L, 7, u)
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
	f6 = Fn7669(m, f)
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
	f9 = Fn7669(m, Y)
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
