package p142

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p132"
	"math"
	"unsafe"
)

func Fn97(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, H, I, J, K, L, o, N, O, P, d, g, w, Q, R, S int32
	var T, U, V, W, n, X, e, Y, Z, x, y, z, h, i, aa, p int32
	var A, ab, B, ac, ad, ae, C, af, b, ag, ah, f, j, k, ai, D int32
	var aj, ak, E, F, al, am, q, an, ao, ap, r, s, t, u, aq, ar int32
	var as, at, au, av, v, aw, ax, ay int32
	var G int64
	l = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	g = l
	w = l
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	n = l
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	e = base.B2i32(d == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	z = l
	h = g
	i = e
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(n == B) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	j = h
	k = i
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = j
	F = k
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	q = d
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = N
	g = P
	w = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W
	goto f
g:
	e = w
	goto h
i:
	if e != 0 {
		j = g
		k = e
		goto a
	}
	if d&3 != 0 {
		j = g
		k = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&31 != 12 {
		j = g
		k = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = x & -2
	z = y
	h = x
	i = y
	goto j
k:
	p = z
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 25588672 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto A
	}
	goto l
m:
	m.StepsLeft = c - 1
	Fn5076(m, i, 25588672)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = d
		s = h
		t = i
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = d + 20
	if h&1 == 0 {
		goto B
	}
	b = C
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+381)))
	if ag == 1 {
		E = h
		F = i
		goto u
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(ah)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 328
	m.StepsLeft = c
	return d
B:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	b = af
	goto C
r:
	m.StepsLeft = c - 1
	Fn5077(m, d, 25217170)
	a = m.M
	c = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		r = d
		s = j
		t = k
		u = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	q = am
	goto w
x:
	m.StepsLeft = c - 1
	Fn5036(m, q, 25168854, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		r = q
		s = E
		t = F
		u = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn576(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, e3, Z, aa, b1, d, e, b2, b3, b4, ab, ac, ad, b5, b6, b7 int32
	var b8, e4, ae, af, b9, f, g, ca, cb, cc, ag, ah, ai, cd, ce, cf int32
	var cg, aj, ak, ch, h, i, ci, cj, ck, al, am, an, cl, cm, cn, co int32
	var e5, ao, ap, cp, j, k, cq, cr, cs, aq, ar, as, ct, cu, cv, cw int32
	var cx, at, au, cy, l, n, cz, cA, cB, av, aw, ax, cC, cD, cE, cF int32
	var ay, az, cG, o, p, cH, cI, cJ, aA, aB, aC, cK, cL, cM, cN, cO int32
	var e6, aD, aE, cP, q, r, cQ, cR, cS, aF, aG, aH, cT, cU, cV, cW int32
	var e7, aI, aJ, cX, s, t, cY, cZ, c0, aK, aL, aM, c1, c2, c3, c4 int32
	var aN, aO, c5, u, v, c6, c7, c8, aP, aQ, aR, c9, da, db, dc, e8 int32
	var aS, aT, dd, w, x, de, df, dg, aU, aV, aW, dh, di, dj, dk, aX int32
	var aY, dl, y, z, dm, dn, do, aZ, a0, a1, dp, dq, dr, ds, e9, a2 int32
	var a3, dt, A, B, du, dv, dw, a4, a5, a6, dx, dy, dz, dA, a7, a8 int32
	var dB, C, D, dC, dD, dE, a9, ba, bb, dF, dG, dH, dI, fa, bc, bd int32
	var dJ, E, F, dK, dL, dM, be, bf, bg, dN, dO, dP, dQ, bh, bi, dR int32
	var G, H, dS, dT, dU, bj, bk, bl, dV, dW, dX, dY, fb, bm, bn, dZ int32
	var I, J, d0, d1, d2, bo, bp, bq, d3, d4, d5, d6, br, bs, d7, K int32
	var L, d8, d9, ea, bt, bu, bv, eb, ec, ed, ee, fc, bw, bx, ef, N int32
	var O, eg, eh, ei, by, bz, bA, ej, ek, el, em, bB, bC, en, P, Q int32
	var eo, ep, eq, bD, bE, bF, er, es, et, eu, fd, bG, bH, ev, R, S int32
	var ew, ex, ey, bI, bJ, bK, ez, eA, eB, eC, bL, bM, eD, T, U, eE int32
	var eF, eG, bN, bO, bP, eH, eI, eJ, eK, fe, bQ, bR, eL, V, W, eM int32
	var eN, eO, bS, bT, bU, eP, eQ, eR, eS, ff, eT, bV, bW, eU, X, Y int32
	var eV, eW, eX, bX, bY, bZ, eY, eZ, e0, e1, e2, b0 int32
	c = l0 + 16
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if e3&32 == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(c)))
	ae = 25609056
	af = e4
	b9 = 3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if g != 0 {
		goto e
	}
	ca = 0
f:
	if ca == 0 {
		goto g
	}
	if uint32((f-65)&255) < 26 {
		goto h
	}
	ag = f
i:
	if uint32((g-65)&255) < 26 {
		goto j
	}
	ah = g
k:
	if ag == ah&255 {
		goto l
	}
	if base.I32_extend8_s(ah) < base.I32_extend8_s(ag) {
		goto m
	}
	ce = -1
n:
	cf = ce
o:
	cg = cf
p:
	if cg != 0 {
		goto q
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return b0
b:
	bV = 25609100
	bW = eT
	eU = 3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if Y != 0 {
		goto s
	}
	eV = 0
t:
	if eV == 0 {
		goto u
	}
	if uint32((X-65)&255) < 26 {
		goto v
	}
	bX = X
w:
	if uint32((Y-65)&255) < 26 {
		goto x
	}
	bY = Y
y:
	if bX == bY&255 {
		goto z
	}
	if base.I32_extend8_s(bY) < base.I32_extend8_s(bX) {
		goto A
	}
	eZ = -1
B:
	e0 = eZ
C:
	e1 = e0
D:
	if e1 != 0 {
		goto E
	}
	e2 = 12
F:
	b0 = e2
	goto a
G:
	fe = *(*int32)(unsafe.Add(b, uint32(c)))
	bQ = 25609096
	bR = fe
	eL = 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(bR))))
	if W != 0 {
		goto I
	}
	eM = 0
J:
	if eM == 0 {
		goto K
	}
	if uint32((V-65)&255) < 26 {
		goto L
	}
	bS = V
M:
	if uint32((W-65)&255) < 26 {
		goto N
	}
	bT = W
O:
	if bS == bT&255 {
		goto P
	}
	if base.I32_extend8_s(bT) < base.I32_extend8_s(bS) {
		goto Q
	}
	eQ = -1
R:
	eR = eQ
S:
	eS = eR
T:
	if eS == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(b, uint32(c)))
	eT = ff
	goto b
V:
	bL = 25609096
	bM = c
	eD = 3
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	if U != 0 {
		goto X
	}
	eE = 0
Y:
	if eE == 0 {
		goto Z
	}
	if uint32((T-65)&255) < 26 {
		goto aa
	}
	bN = T
ab:
	if uint32((U-65)&255) < 26 {
		goto ac
	}
	bO = U
ad:
	if bN == bO&255 {
		goto ae
	}
	if base.I32_extend8_s(bO) < base.I32_extend8_s(bN) {
		goto af
	}
	eI = -1
ag:
	eJ = eI
ah:
	eK = eJ
ai:
	if eK != 0 {
		eT = c
		goto b
	}
	m.StepsLeft = a
	return 11
aj:
	fd = *(*int32)(unsafe.Add(b, uint32(c)))
	bG = 25609092
	bH = fd
	ev = 3
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if S != 0 {
		goto al
	}
	ew = 0
am:
	if ew == 0 {
		goto an
	}
	if uint32((R-65)&255) < 26 {
		goto ao
	}
	bI = R
ap:
	if uint32((S-65)&255) < 26 {
		goto aq
	}
	bJ = S
ar:
	if bI == bJ&255 {
		goto as
	}
	if base.I32_extend8_s(bJ) < base.I32_extend8_s(bI) {
		goto at
	}
	eA = -1
au:
	eB = eA
av:
	eC = eB
aw:
	if eC != 0 {
		goto G
	}
	m.StepsLeft = a
	return 10
ax:
	bB = 25609092
	bC = c
	en = 3
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	if Q != 0 {
		goto az
	}
	eo = 0
aA:
	if eo == 0 {
		goto aB
	}
	if uint32((P-65)&255) < 26 {
		goto aC
	}
	bD = P
aD:
	if uint32((Q-65)&255) < 26 {
		goto aE
	}
	bE = Q
aF:
	if bD == bE&255 {
		goto aG
	}
	if base.I32_extend8_s(bE) < base.I32_extend8_s(bD) {
		goto aH
	}
	es = -1
aI:
	et = es
aJ:
	eu = et
aK:
	if eu != 0 {
		goto V
	}
	m.StepsLeft = a
	return 10
aL:
	fc = *(*int32)(unsafe.Add(b, uint32(c)))
	bw = 25609088
	bx = fc
	ef = 3
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if O != 0 {
		goto aN
	}
	eg = 0
aO:
	if eg == 0 {
		goto aP
	}
	if uint32((N-65)&255) < 26 {
		goto aQ
	}
	by = N
aR:
	if uint32((O-65)&255) < 26 {
		goto aS
	}
	bz = O
aT:
	if by == bz&255 {
		goto aU
	}
	if base.I32_extend8_s(bz) < base.I32_extend8_s(by) {
		goto aV
	}
	ek = -1
aW:
	el = ek
aX:
	em = el
aY:
	if em != 0 {
		goto aj
	}
	m.StepsLeft = a
	return 9
aZ:
	br = 25609088
	bs = c
	d7 = 3
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if L != 0 {
		goto a1
	}
	d8 = 0
a2:
	if d8 == 0 {
		goto a3
	}
	if uint32((K-65)&255) < 26 {
		goto a4
	}
	bt = K
a5:
	if uint32((L-65)&255) < 26 {
		goto a6
	}
	bu = L
a7:
	if bt == bu&255 {
		goto a8
	}
	if base.I32_extend8_s(bu) < base.I32_extend8_s(bt) {
		goto a9
	}
	ec = -1
ba:
	ed = ec
bb:
	ee = ed
bc:
	if ee != 0 {
		goto ax
	}
	m.StepsLeft = a
	return 9
bd:
	fb = *(*int32)(unsafe.Add(b, uint32(c)))
	bm = 25609084
	bn = fb
	dZ = 3
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	if J != 0 {
		goto bf
	}
	d0 = 0
bg:
	if d0 == 0 {
		goto bh
	}
	if uint32((I-65)&255) < 26 {
		goto bi
	}
	bo = I
bj:
	if uint32((J-65)&255) < 26 {
		goto bk
	}
	bp = J
bl:
	if bo == bp&255 {
		goto bm
	}
	if base.I32_extend8_s(bp) < base.I32_extend8_s(bo) {
		goto bn
	}
	d4 = -1
bo:
	d5 = d4
bp:
	d6 = d5
bq:
	if d6 != 0 {
		goto aL
	}
	m.StepsLeft = a
	return 8
br:
	bh = 25609084
	bi = c
	dR = 3
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if H != 0 {
		goto bt
	}
	dS = 0
bu:
	if dS == 0 {
		goto bv
	}
	if uint32((G-65)&255) < 26 {
		goto bw
	}
	bj = G
bx:
	if uint32((H-65)&255) < 26 {
		goto by
	}
	bk = H
bz:
	if bj == bk&255 {
		goto bA
	}
	if base.I32_extend8_s(bk) < base.I32_extend8_s(bj) {
		goto bB
	}
	dW = -1
bC:
	dX = dW
bD:
	dY = dX
bE:
	if dY != 0 {
		goto aZ
	}
	m.StepsLeft = a
	return 8
bF:
	fa = *(*int32)(unsafe.Add(b, uint32(c)))
	bc = 25609080
	bd = fa
	dJ = 3
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if F != 0 {
		goto bH
	}
	dK = 0
bI:
	if dK == 0 {
		goto bJ
	}
	if uint32((E-65)&255) < 26 {
		goto bK
	}
	be = E
bL:
	if uint32((F-65)&255) < 26 {
		goto bM
	}
	bf = F
bN:
	if be == bf&255 {
		goto bO
	}
	if base.I32_extend8_s(bf) < base.I32_extend8_s(be) {
		goto bP
	}
	dO = -1
bQ:
	dP = dO
bR:
	dQ = dP
bS:
	if dQ != 0 {
		goto bd
	}
	m.StepsLeft = a
	return 7
bT:
	a7 = 25609080
	a8 = c
	dB = 3
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if D != 0 {
		goto bV
	}
	dC = 0
bW:
	if dC == 0 {
		goto bX
	}
	if uint32((C-65)&255) < 26 {
		goto bY
	}
	a9 = C
bZ:
	if uint32((D-65)&255) < 26 {
		goto b0
	}
	ba = D
b1:
	if a9 == ba&255 {
		goto b2
	}
	if base.I32_extend8_s(ba) < base.I32_extend8_s(a9) {
		goto b3
	}
	dG = -1
b4:
	dH = dG
b5:
	dI = dH
b6:
	if dI != 0 {
		goto br
	}
	m.StepsLeft = a
	return 7
b7:
	e9 = *(*int32)(unsafe.Add(b, uint32(c)))
	a2 = 25609076
	a3 = e9
	dt = 3
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if B != 0 {
		goto b9
	}
	du = 0
ca:
	if du == 0 {
		goto cb
	}
	if uint32((A-65)&255) < 26 {
		goto cc
	}
	a4 = A
cd:
	if uint32((B-65)&255) < 26 {
		goto ce
	}
	a5 = B
cf:
	if a4 == a5&255 {
		goto cg
	}
	if base.I32_extend8_s(a5) < base.I32_extend8_s(a4) {
		goto ch
	}
	dy = -1
ci:
	dz = dy
cj:
	dA = dz
ck:
	if dA != 0 {
		goto bF
	}
	m.StepsLeft = a
	return 6
cl:
	aX = 25609076
	aY = c
	dl = 3
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if z != 0 {
		goto cn
	}
	dm = 0
co:
	if dm == 0 {
		goto cp
	}
	if uint32((y-65)&255) < 26 {
		goto cq
	}
	aZ = y
cr:
	if uint32((z-65)&255) < 26 {
		goto cs
	}
	a0 = z
ct:
	if aZ == a0&255 {
		goto cu
	}
	if base.I32_extend8_s(a0) < base.I32_extend8_s(aZ) {
		goto cv
	}
	dq = -1
cw:
	dr = dq
cx:
	ds = dr
cy:
	if ds != 0 {
		goto bT
	}
	m.StepsLeft = a
	return 6
cz:
	e8 = *(*int32)(unsafe.Add(b, uint32(c)))
	aS = 25609072
	aT = e8
	dd = 3
cA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if x != 0 {
		goto cB
	}
	de = 0
cC:
	if de == 0 {
		goto cD
	}
	if uint32((w-65)&255) < 26 {
		goto cE
	}
	aU = w
cF:
	if uint32((x-65)&255) < 26 {
		goto cG
	}
	aV = x
cH:
	if aU == aV&255 {
		goto cI
	}
	if base.I32_extend8_s(aV) < base.I32_extend8_s(aU) {
		goto cJ
	}
	di = -1
cK:
	dj = di
cL:
	dk = dj
cM:
	if dk != 0 {
		goto b7
	}
	m.StepsLeft = a
	return 5
cN:
	aN = 25609072
	aO = c
	c5 = 3
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if v != 0 {
		goto cP
	}
	c6 = 0
cQ:
	if c6 == 0 {
		goto cR
	}
	if uint32((u-65)&255) < 26 {
		goto cS
	}
	aP = u
cT:
	if uint32((v-65)&255) < 26 {
		goto cU
	}
	aQ = v
cV:
	if aP == aQ&255 {
		goto cW
	}
	if base.I32_extend8_s(aQ) < base.I32_extend8_s(aP) {
		goto cX
	}
	da = -1
cY:
	db = da
cZ:
	dc = db
c0:
	if dc != 0 {
		goto cl
	}
	m.StepsLeft = a
	return 5
c1:
	cO = 3
	e6 = *(*int32)(unsafe.Add(b, uint32(c)))
	aD = 25609064
	aE = e6
	cP = cO
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if r != 0 {
		goto c3
	}
	cQ = 0
c4:
	if cQ == 0 {
		goto c5
	}
	if uint32((q-65)&255) < 26 {
		goto c6
	}
	aF = q
c7:
	if uint32((r-65)&255) < 26 {
		goto c8
	}
	aG = r
c9:
	if aF == aG&255 {
		goto da
	}
	if base.I32_extend8_s(aG) < base.I32_extend8_s(aF) {
		goto db
	}
	cU = -1
dc:
	cV = cU
dd:
	cW = cV
de:
	if cW == 0 {
		b0 = cO
		goto a
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(c)))
	aI = 25609068
	aJ = e7
	cX = 3
df:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if t != 0 {
		goto dg
	}
	cY = 0
dh:
	if cY == 0 {
		goto di
	}
	if uint32((s-65)&255) < 26 {
		goto dj
	}
	aK = s
dk:
	if uint32((t-65)&255) < 26 {
		goto dl
	}
	aL = t
dm:
	if aK == aL&255 {
		goto dn
	}
	if base.I32_extend8_s(aL) < base.I32_extend8_s(aK) {
		goto do
	}
	c2 = -1
dp:
	c3 = c2
dq:
	c4 = c3
dr:
	if c4 != 0 {
		goto cz
	}
	m.StepsLeft = a
	return 4
ds:
	cx = 3
	at = 25609064
	au = c
	cy = cx
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if n != 0 {
		goto du
	}
	cz = 0
dv:
	if cz == 0 {
		goto dw
	}
	if uint32((l-65)&255) < 26 {
		goto dx
	}
	av = l
dy:
	if uint32((n-65)&255) < 26 {
		goto dz
	}
	aw = n
dA:
	if av == aw&255 {
		goto dB
	}
	if base.I32_extend8_s(aw) < base.I32_extend8_s(av) {
		goto dC
	}
	cD = -1
dD:
	cE = cD
dE:
	cF = cE
dF:
	if cF == 0 {
		b0 = cx
		goto a
	}
	ay = 25609068
	az = c
	cG = 3
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if p != 0 {
		goto dH
	}
	cH = 0
dI:
	if cH == 0 {
		goto dJ
	}
	if uint32((o-65)&255) < 26 {
		goto dK
	}
	aA = o
dL:
	if uint32((p-65)&255) < 26 {
		goto dM
	}
	aB = p
dN:
	if aA == aB&255 {
		goto dO
	}
	if base.I32_extend8_s(aB) < base.I32_extend8_s(aA) {
		goto dP
	}
	cL = -1
dQ:
	cM = cL
dR:
	cN = cM
dS:
	if cN != 0 {
		goto cN
	}
	m.StepsLeft = a
	return 4
q:
	e5 = *(*int32)(unsafe.Add(b, uint32(c)))
	ao = 25609060
	ap = e5
	cp = 3
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if k != 0 {
		goto dU
	}
	cq = 0
dV:
	if cq == 0 {
		goto dW
	}
	if uint32((j-65)&255) < 26 {
		goto dX
	}
	aq = j
dY:
	if uint32((k-65)&255) < 26 {
		goto dZ
	}
	ar = k
d0:
	if aq == ar&255 {
		goto d1
	}
	if base.I32_extend8_s(ar) < base.I32_extend8_s(aq) {
		goto d2
	}
	cu = -1
d3:
	cv = cu
d4:
	cw = cv
d5:
	if cw != 0 {
		goto c1
	}
	m.StepsLeft = a
	return 2
d6:
	aj = 25609060
	ak = c
	ch = 3
d7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if i != 0 {
		goto d8
	}
	ci = 0
d9:
	if ci == 0 {
		goto ea
	}
	if uint32((h-65)&255) < 26 {
		goto eb
	}
	al = h
ec:
	if uint32((i-65)&255) < 26 {
		goto ed
	}
	am = i
ee:
	if al == am&255 {
		goto ef
	}
	if base.I32_extend8_s(am) < base.I32_extend8_s(al) {
		goto eg
	}
	cm = -1
eh:
	cn = cm
ei:
	co = cn
ej:
	if co != 0 {
		goto ds
	}
	m.StepsLeft = a
	return 2
c:
	Z = 25609056
	aa = c
	b1 = 3
ek:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if e != 0 {
		goto el
	}
	b2 = 0
em:
	if b2 == 0 {
		goto en
	}
	if uint32((d-65)&255) < 26 {
		goto eo
	}
	ab = d
ep:
	if uint32((e-65)&255) < 26 {
		goto eq
	}
	ac = e
er:
	if ab == ac&255 {
		goto es
	}
	if base.I32_extend8_s(ac) < base.I32_extend8_s(ab) {
		goto et
	}
	b6 = -1
eu:
	b7 = b6
ev:
	b8 = b7
ew:
	if b8 != 0 {
		goto d6
	}
	m.StepsLeft = a
	return 1
el:
	b2 = d
	goto em
en:
	if e&255 != 0 {
		goto ex
	}
	b3 = 0
ey:
	if d != 0 {
		goto ez
	}
	b4 = b3
eA:
	b8 = b4
	goto ew
ex:
	b3 = -1
	goto ey
ez:
	b4 = 1
	goto eA
eo:
	ab = d | 32
	goto ep
eq:
	ac = e | 32
	goto er
es:
	ad = 1
	b5 = b1 - ad
	if b5 == 0 {
		b7 = 0
		goto ev
	}
	Z = Z + ad
	aa = aa + ad
	b1 = b5
	goto ek
et:
	b6 = 1
	goto eu
e:
	ca = f
	goto f
g:
	if g&255 != 0 {
		goto eB
	}
	cb = 0
eC:
	if f != 0 {
		goto eD
	}
	cc = cb
eE:
	cg = cc
	goto p
eB:
	cb = -1
	goto eC
eD:
	cc = 1
	goto eE
h:
	ag = f | 32
	goto i
j:
	ah = g | 32
	goto k
l:
	ai = 1
	cd = b9 - ai
	if cd == 0 {
		cf = 0
		goto o
	}
	ae = ae + ai
	af = af + ai
	b9 = cd
	goto d
m:
	ce = 1
	goto n
d8:
	ci = h
	goto d9
ea:
	if i&255 != 0 {
		goto eF
	}
	cj = 0
eG:
	if h != 0 {
		goto eH
	}
	ck = cj
eI:
	co = ck
	goto ej
eF:
	cj = -1
	goto eG
eH:
	ck = 1
	goto eI
eb:
	al = h | 32
	goto ec
ed:
	am = i | 32
	goto ee
ef:
	an = 1
	cl = ch - an
	if cl == 0 {
		cn = 0
		goto ei
	}
	aj = aj + an
	ak = ak + an
	ch = cl
	goto d7
eg:
	cm = 1
	goto eh
dU:
	cq = j
	goto dV
dW:
	if k&255 != 0 {
		goto eJ
	}
	cr = 0
eK:
	if j != 0 {
		goto eL
	}
	cs = cr
eM:
	cw = cs
	goto d5
eJ:
	cr = -1
	goto eK
eL:
	cs = 1
	goto eM
dX:
	aq = j | 32
	goto dY
dZ:
	ar = k | 32
	goto d0
d1:
	as = 1
	ct = cp - as
	if ct == 0 {
		cv = 0
		goto d4
	}
	ao = ao + as
	ap = ap + as
	cp = ct
	goto dT
d2:
	cu = 1
	goto d3
du:
	cz = l
	goto dv
dw:
	if n&255 != 0 {
		goto eN
	}
	cA = 0
eO:
	if l != 0 {
		goto eP
	}
	cB = cA
eQ:
	cF = cB
	goto dF
eN:
	cA = -1
	goto eO
eP:
	cB = 1
	goto eQ
dx:
	av = l | 32
	goto dy
dz:
	aw = n | 32
	goto dA
dB:
	ax = 1
	cC = cy - ax
	if cC == 0 {
		cE = 0
		goto dE
	}
	at = at + ax
	au = au + ax
	cy = cC
	goto dt
dC:
	cD = 1
	goto dD
dH:
	cH = o
	goto dI
dJ:
	if p&255 != 0 {
		goto eR
	}
	cI = 0
eS:
	if o != 0 {
		goto eT
	}
	cJ = cI
eU:
	cN = cJ
	goto dS
eR:
	cI = -1
	goto eS
eT:
	cJ = 1
	goto eU
dK:
	aA = o | 32
	goto dL
dM:
	aB = p | 32
	goto dN
dO:
	aC = 1
	cK = cG - aC
	if cK == 0 {
		cM = 0
		goto dR
	}
	ay = ay + aC
	az = az + aC
	cG = cK
	goto dG
dP:
	cL = 1
	goto dQ
c3:
	cQ = q
	goto c4
c5:
	if r&255 != 0 {
		goto eV
	}
	cR = 0
eW:
	if q != 0 {
		goto eX
	}
	cS = cR
eY:
	cW = cS
	goto de
eV:
	cR = -1
	goto eW
eX:
	cS = 1
	goto eY
c6:
	aF = q | 32
	goto c7
c8:
	aG = r | 32
	goto c9
da:
	aH = 1
	cT = cP - aH
	if cT == 0 {
		cV = 0
		goto dd
	}
	aD = aD + aH
	aE = aE + aH
	cP = cT
	goto c2
db:
	cU = 1
	goto dc
dg:
	cY = s
	goto dh
di:
	if t&255 != 0 {
		goto eZ
	}
	cZ = 0
e0:
	if s != 0 {
		goto e1
	}
	c0 = cZ
e2:
	c4 = c0
	goto dr
eZ:
	cZ = -1
	goto e0
e1:
	c0 = 1
	goto e2
dj:
	aK = s | 32
	goto dk
dl:
	aL = t | 32
	goto dm
dn:
	aM = 1
	c1 = cX - aM
	if c1 == 0 {
		c3 = 0
		goto dq
	}
	aI = aI + aM
	aJ = aJ + aM
	cX = c1
	goto df
do:
	c2 = 1
	goto dp
cP:
	c6 = u
	goto cQ
cR:
	if v&255 != 0 {
		goto e3
	}
	c7 = 0
e4:
	if u != 0 {
		goto e5
	}
	c8 = c7
e6:
	dc = c8
	goto c0
e3:
	c7 = -1
	goto e4
e5:
	c8 = 1
	goto e6
cS:
	aP = u | 32
	goto cT
cU:
	aQ = v | 32
	goto cV
cW:
	aR = 1
	c9 = c5 - aR
	if c9 == 0 {
		db = 0
		goto cZ
	}
	aN = aN + aR
	aO = aO + aR
	c5 = c9
	goto cO
cX:
	da = 1
	goto cY
cB:
	de = w
	goto cC
cD:
	if x&255 != 0 {
		goto e7
	}
	df = 0
e8:
	if w != 0 {
		goto e9
	}
	dg = df
fa:
	dk = dg
	goto cM
e7:
	df = -1
	goto e8
e9:
	dg = 1
	goto fa
cE:
	aU = w | 32
	goto cF
cG:
	aV = x | 32
	goto cH
cI:
	aW = 1
	dh = dd - aW
	if dh == 0 {
		dj = 0
		goto cL
	}
	aS = aS + aW
	aT = aT + aW
	dd = dh
	goto cA
cJ:
	di = 1
	goto cK
cn:
	dm = y
	goto co
cp:
	if z&255 != 0 {
		goto fb
	}
	dn = 0
fc:
	if y != 0 {
		goto fd
	}
	do = dn
fe:
	ds = do
	goto cy
fb:
	dn = -1
	goto fc
fd:
	do = 1
	goto fe
cq:
	aZ = y | 32
	goto cr
cs:
	a0 = z | 32
	goto ct
cu:
	a1 = 1
	dp = dl - a1
	if dp == 0 {
		dr = 0
		goto cx
	}
	aX = aX + a1
	aY = aY + a1
	dl = dp
	goto cm
cv:
	dq = 1
	goto cw
b9:
	du = A
	goto ca
cb:
	if B&255 != 0 {
		goto ff
	}
	dv = 0
fg:
	if A != 0 {
		goto fh
	}
	dw = dv
fi:
	dA = dw
	goto ck
ff:
	dv = -1
	goto fg
fh:
	dw = 1
	goto fi
cc:
	a4 = A | 32
	goto cd
ce:
	a5 = B | 32
	goto cf
cg:
	a6 = 1
	dx = dt - a6
	if dx == 0 {
		dz = 0
		goto cj
	}
	a2 = a2 + a6
	a3 = a3 + a6
	dt = dx
	goto b8
ch:
	dy = 1
	goto ci
bV:
	dC = C
	goto bW
bX:
	if D&255 != 0 {
		goto fj
	}
	dD = 0
fk:
	if C != 0 {
		goto fl
	}
	dE = dD
fm:
	dI = dE
	goto b6
fj:
	dD = -1
	goto fk
fl:
	dE = 1
	goto fm
bY:
	a9 = C | 32
	goto bZ
b0:
	ba = D | 32
	goto b1
b2:
	bb = 1
	dF = dB - bb
	if dF == 0 {
		dH = 0
		goto b5
	}
	a7 = a7 + bb
	a8 = a8 + bb
	dB = dF
	goto bU
b3:
	dG = 1
	goto b4
bH:
	dK = E
	goto bI
bJ:
	if F&255 != 0 {
		goto fn
	}
	dL = 0
fo:
	if E != 0 {
		goto fp
	}
	dM = dL
fq:
	dQ = dM
	goto bS
fn:
	dL = -1
	goto fo
fp:
	dM = 1
	goto fq
bK:
	be = E | 32
	goto bL
bM:
	bf = F | 32
	goto bN
bO:
	bg = 1
	dN = dJ - bg
	if dN == 0 {
		dP = 0
		goto bR
	}
	bc = bc + bg
	bd = bd + bg
	dJ = dN
	goto bG
bP:
	dO = 1
	goto bQ
bt:
	dS = G
	goto bu
bv:
	if H&255 != 0 {
		goto fr
	}
	dT = 0
fs:
	if G != 0 {
		goto ft
	}
	dU = dT
fu:
	dY = dU
	goto bE
fr:
	dT = -1
	goto fs
ft:
	dU = 1
	goto fu
bw:
	bj = G | 32
	goto bx
by:
	bk = H | 32
	goto bz
bA:
	bl = 1
	dV = dR - bl
	if dV == 0 {
		dX = 0
		goto bD
	}
	bh = bh + bl
	bi = bi + bl
	dR = dV
	goto bs
bB:
	dW = 1
	goto bC
bf:
	d0 = I
	goto bg
bh:
	if J&255 != 0 {
		goto fv
	}
	d1 = 0
fw:
	if I != 0 {
		goto fx
	}
	d2 = d1
fy:
	d6 = d2
	goto bq
fv:
	d1 = -1
	goto fw
fx:
	d2 = 1
	goto fy
bi:
	bo = I | 32
	goto bj
bk:
	bp = J | 32
	goto bl
bm:
	bq = 1
	d3 = dZ - bq
	if d3 == 0 {
		d5 = 0
		goto bp
	}
	bm = bm + bq
	bn = bn + bq
	dZ = d3
	goto be
bn:
	d4 = 1
	goto bo
a1:
	d8 = K
	goto a2
a3:
	if L&255 != 0 {
		goto fz
	}
	d9 = 0
fA:
	if K != 0 {
		goto fB
	}
	ea = d9
fC:
	ee = ea
	goto bc
fz:
	d9 = -1
	goto fA
fB:
	ea = 1
	goto fC
a4:
	bt = K | 32
	goto a5
a6:
	bu = L | 32
	goto a7
a8:
	bv = 1
	eb = d7 - bv
	if eb == 0 {
		ed = 0
		goto bb
	}
	br = br + bv
	bs = bs + bv
	d7 = eb
	goto a0
a9:
	ec = 1
	goto ba
aN:
	eg = N
	goto aO
aP:
	if O&255 != 0 {
		goto fD
	}
	eh = 0
fE:
	if N != 0 {
		goto fF
	}
	ei = eh
fG:
	em = ei
	goto aY
fD:
	eh = -1
	goto fE
fF:
	ei = 1
	goto fG
aQ:
	by = N | 32
	goto aR
aS:
	bz = O | 32
	goto aT
aU:
	bA = 1
	ej = ef - bA
	if ej == 0 {
		el = 0
		goto aX
	}
	bw = bw + bA
	bx = bx + bA
	ef = ej
	goto aM
aV:
	ek = 1
	goto aW
az:
	eo = P
	goto aA
aB:
	if Q&255 != 0 {
		goto fH
	}
	ep = 0
fI:
	if P != 0 {
		goto fJ
	}
	eq = ep
fK:
	eu = eq
	goto aK
fH:
	ep = -1
	goto fI
fJ:
	eq = 1
	goto fK
aC:
	bD = P | 32
	goto aD
aE:
	bE = Q | 32
	goto aF
aG:
	bF = 1
	er = en - bF
	if er == 0 {
		et = 0
		goto aJ
	}
	bB = bB + bF
	bC = bC + bF
	en = er
	goto ay
aH:
	es = 1
	goto aI
al:
	ew = R
	goto am
an:
	if S&255 != 0 {
		goto fL
	}
	ex = 0
fM:
	if R != 0 {
		goto fN
	}
	ey = ex
fO:
	eC = ey
	goto aw
fL:
	ex = -1
	goto fM
fN:
	ey = 1
	goto fO
ao:
	bI = R | 32
	goto ap
aq:
	bJ = S | 32
	goto ar
as:
	bK = 1
	ez = ev - bK
	if ez == 0 {
		eB = 0
		goto av
	}
	bG = bG + bK
	bH = bH + bK
	ev = ez
	goto ak
at:
	eA = 1
	goto au
X:
	eE = T
	goto Y
Z:
	if U&255 != 0 {
		goto fP
	}
	eF = 0
fQ:
	if T != 0 {
		goto fR
	}
	eG = eF
fS:
	eK = eG
	goto ai
fP:
	eF = -1
	goto fQ
fR:
	eG = 1
	goto fS
aa:
	bN = T | 32
	goto ab
ac:
	bO = U | 32
	goto ad
ae:
	bP = 1
	eH = eD - bP
	if eH == 0 {
		eJ = 0
		goto ah
	}
	bL = bL + bP
	bM = bM + bP
	eD = eH
	goto W
af:
	eI = 1
	goto ag
I:
	eM = V
	goto J
K:
	if W&255 != 0 {
		goto fT
	}
	eN = 0
fU:
	if V != 0 {
		goto fV
	}
	eO = eN
fW:
	eS = eO
	goto T
fT:
	eN = -1
	goto fU
fV:
	eO = 1
	goto fW
L:
	bS = V | 32
	goto M
N:
	bT = W | 32
	goto O
P:
	bU = 1
	eP = eL - bU
	if eP == 0 {
		eR = 0
		goto S
	}
	bQ = bQ + bU
	bR = bR + bU
	eL = eP
	goto H
Q:
	eQ = 1
	goto R
U:
	m.StepsLeft = a
	return 11
s:
	eV = X
	goto t
u:
	if Y&255 != 0 {
		goto fX
	}
	eW = 0
fY:
	if X != 0 {
		goto fZ
	}
	eX = eW
f0:
	e1 = eX
	goto D
fX:
	eW = -1
	goto fY
fZ:
	eX = 1
	goto f0
v:
	bX = X | 32
	goto w
x:
	bY = Y | 32
	goto y
z:
	bZ = 1
	eY = eU - bZ
	if eY == 0 {
		e0 = 0
		goto C
	}
	bV = bV + bZ
	bW = bW + bZ
	eU = eY
	goto r
A:
	eZ = 1
	goto B
E:
	e2 = 13
	goto F
}
func Fn756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, z, ab, ac, A, B, C, D, ad, ae, E int64
	var F, i, G, d, H, I, n, J, o, p, af, K, j, L, k, q int32
	var N, O, ag, ah, r, s, ai, P, Q, e, f, c, R, g, S, T int32
	var U, l, t, V, W, X, Y, aj, u, v, ak, Z, aa, w, h int32
	x = 0
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if F < i {
		h = 0
		goto a
	}
	G = 1
	d = i - G
	H = d << 2
	I = l0 + H
	n = 20
	J = *(*int32)(unsafe.Add(b, uint32(I+n)))
	o = l1 + n
	p = o + H
	af = *(*int32)(unsafe.Add(b, uint32(p)))
	K = af + G
	j = base.I32_div_u_s(J, K)
	L = l0 + n
	if uint32(J) < uint32(K) {
		f = F
		c = d
		goto b
	}
	k = L
	q = o
	y = x
	z = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int64(*(*uint32)(unsafe.Add(b, uint32(k))))
	ac = int64(*(*uint32)(unsafe.Add(b, uint32(q))))
	A = ac*base.I64_extend_i32_u(j) + z
	B = ab - (y + A&4294967295)
	*(*uint32)(unsafe.Add(b, uint32(k))) = uint32(B)
	N = 4
	C = 32
	O = q + N
	if uint32(O) <= uint32(p) {
		k = k + N
		q = O
		y = int64(uint64(B)>>(uint(C)%64)) & 1
		z = int64(uint64(A) >> (uint(C) % 64))
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(I+20)))
	if ag != 0 {
		goto g
	}
	if i < 3 {
		goto h
	}
	r = d
	s = i<<2 + 16
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0+s-4)))
	if ai != 0 {
		e = r
		goto c
	}
	P = r - 1
	Q = s - 4
	if 24 < Q {
		r = P
		s = Q
		goto i
	}
	e = P
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	f = e
	c = e
b:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if R == f {
		goto j
	}
	if f < R {
		h = j
		goto a
	}
d:
	l = L
	D = 0
	t = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int64(*(*uint32)(unsafe.Add(b, uint32(l))))
	ae = int64(*(*uint32)(unsafe.Add(b, uint32(t))))
	E = ad - (D + ae)
	*(*uint32)(unsafe.Add(b, uint32(l))) = uint32(E)
	V = 4
	W = t + V
	if uint32(W) <= uint32(p) {
		l = l + V
		D = int64(uint64(E)>>32) & 1
		t = W
		goto k
	}
	X = j + 1
	Y = c << 2
	aj = *(*int32)(unsafe.Add(b, uint32(l0+Y+20)))
	if aj != 0 {
		h = X
		goto a
	}
	if c < 2 {
		w = c
		goto e
	}
	u = Y + 20
	v = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0+u-4)))
	if ak != 0 {
		w = v
		goto e
	}
	Z = v - 1
	aa = u - 4
	if 24 < aa {
		u = aa
		v = Z
		goto l
	}
	w = Z
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = w
	h = X
a:
	m.StepsLeft = a
	return h
g:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = ah
	c = d
	goto b
h:
	e = d
	goto c
j:
	g = f<<2 + 16
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	T = *(*int32)(unsafe.Add(b, uint32(l1+g)))
	if S != T {
		goto n
	}
	U = 4
	if 24 < g+U {
		g = g - U
		goto m
	}
	goto d
n:
	if uint32(T) <= uint32(S) {
		goto d
	}
	h = j
	goto a
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, y, z, A, B, C, c, D, E, F, G, H, I, J, K, L int32
	var N, O, f, g, n, o, p, q, h, i, j, k, s, P, Q, R int32
	var S, T, U, V, t, W, X, l, Y, u, Z, aa, b, ab, v, ac int32
	var w, ad, ae, af, ag, ah, ai, aj, ak, d, al, am, an int32
	var x, ao, ap, aq, ar, as, at, au, av int64
	r = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	f = l0
	g = l1
	n = l2
	o = l3
	p = l4
	q = l5
	h = l6
	i = l7
	j = l8
	k = l9
	s = r
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	t = r
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	l = s
f:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(t == u) != 0 {
		goto g
	}
	b = l
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 44
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f = D
	g = E
	n = F
	o = G
	p = H
	q = I
	h = J
	i = K
	j = L
	k = N
	s = O
	goto b
j:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 44
	m.StepsLeft = e
	return 0
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto d
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)+204))
	l = X
	goto f
g:
	m.StepsLeft = e - 1
	Z = Fn7366(m, l, 32, 92, 4)
	a = m.M
	e = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto j
	}
	b = Z
	goto h
i:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = x
	*(*int64)(unsafe.Add(a, uint32(b+12))) = x
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(base.B2i32(n == 150))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = v + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	w = ac & 32767
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w | ad<<15
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = av
	if g != 0 {
		goto k
	}
l:
	m.StepsLeft = e
	return b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae&-32768 | w
	goto l
}
func Fn1168(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, b, j, N int32
	var O, s, t, an, ao, ap, aq, ar, as, at, k, au, P, Q, u, h int32
	var av, R, aw, ax, d, ay, v, az, S, l, aA, T, aB, aC, w, aD int32
	var aE, aF, x, y, z, aG, n, A, i, o, aH, U, aI, aJ, aK, aL int32
	var aM, p, aN, aO, aP, aQ, q, B, C, V, aR, aS, aT, aU, aV, aW int32
	var aX, W, aY, aZ, D, a0, X, a1, a2, Y, a3, a4, a5, a6, a7, a8 int32
	var a9, r, ba, bb, bc, Z, aa, bd, E, be, bf, bg, F, G, bh, ab int32
	var bi, bj, bk, bl, bm, bn, H, I, J, K, L, bo, bp, bq, br, bs int32
	var bt, f, bu, bv, bw int32
	_ = bi
	g = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	b = l0
	j = l1
	N = g
	O = g
	s = g
	t = g
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	k = g
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	u = N
	h = O
j:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(k == R) != 0 {
		goto k
	}
	d = j
l:
	ay = m.G1
	if ay != 0 {
		goto m
	}
	v = base.B2i32(d == 0)
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	n = d
	A = v
	i = s
	o = t
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	E = n
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	F = E
	G = A
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
a:
	bn = m.G1
	if bn == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ah
	j = am
	N = ai
	O = aj
	s = ak
	t = al
	goto f
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = c
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto h
i:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	u = P
	h = Q
	goto j
k:
	m.StepsLeft = c - 1
	aw = Fn1298(m, b, j)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		H = j
		I = u
		J = s
		K = t
		L = 0
		goto b
	}
	d = aw
	goto l
m:
	v = u
	goto n
o:
	if v != 0 {
		goto a
	}
	S = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != aA {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(T != l)
	if T != l {
		x = aB
		y = S
		z = 0
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w + aF
	x = w
	y = aE
	z = aC
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	n = aG
	A = x
	i = y
	o = z
	goto p
z:
	x = l
	y = S
	z = 0
	goto c
q:
	U = 0
	aI = m.G1
	if aI == 2 {
		goto A
	}
	q = 25232937
	B = 21
	C = n
	V = U
B:
	aR = m.G1
	if aR == 2 {
		goto C
	}
	W = U
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	D = V
F:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(W == X) != 0 {
		goto G
	}
	Y = q
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = 1
	bd = m.G1
	if bd == aa {
		H = n
		I = A
		J = i
		K = o
		L = aa
		goto b
	}
	E = Z
	goto r
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aN
	B = aO
	C = aP
	V = aQ
	goto B
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	Z = 0
	goto d
C:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aZ
	goto F
G:
	m.StepsLeft = c - 1
	a1 = Fn9473(m, D, q, B, C)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto J
	}
	Y = a1
	goto H
I:
	Z = Y
	goto d
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	F = bg
	G = bf
	goto t
u:
	ab = 1
	m.StepsLeft = c - 1
	bi = Fn10834(m, G, F, ab, h)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == ab {
		H = F
		I = G
		J = i
		K = o
		L = 2
		goto b
	}
	goto v
w:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	bm = bl | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(bm)
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	goto a
x:
	m.G0 = h + 16
	goto y
}
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, as, at, au, av, aw, n, ax, ay, az, aA, aB, u, v, f, U int32
	var V, aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, J, g, w, aL, W int32
	var aM, aN, c, aO, aP, o, aQ, X, aR, h, aS, aT, aU, aV, aW, p int32
	var aX, aY, aZ, a0, a1, Y, Z, aa, K, x, a2, a3, a4, a5, a6, a7 int32
	var a8, y, a9, ba, ab, bb, bc, q, z, A, bd, ac, be, ad, bf, bg int32
	var L, bh, B, bi, ae, C, bj, bk, af, bl, r, bm, ag, ah, N, O int32
	var bn, bo, bp, ai, bq, aj, br, P, Q, R, S, bs, bt, bu, bv, bw int32
	var bx, s, by, bz, bA, ak, al, bB, e, bC, D, bD, bE, bF, E, bG int32
	var bH, am, an, F, bI, bJ, bK, ao, bL, G, bM, bN, bO, H, bP, ap int32
	var bQ, aq, ar, bR, bS, T, bT, bU, bV, i, j, k, l, bW, bX, bY int32
	var bZ, b0, b1, t, b2, b3, b4 int32
	I = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	u = l0
	v = l1
	f = l2
	U = I
	V = I
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	d = I
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = U
	w = V
i:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(d == W) != 0 {
		goto j
	}
	c = u
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	o = v
m:
	aQ = m.G1
	if o != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	aq = o
	ar = f
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	T = c
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 5) != 0 {
		goto t
	}
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = ax
	v = aB
	f = ay
	U = az
	V = aA
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = l
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	d = aI
	goto g
h:
	aK = m.G0
	J = aK - 16
	m.G0 = J
	g = J
	w = J + 4
	goto i
j:
	m.StepsLeft = b - 1
	aM = Fn1534(m, f, w, u, v)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = u
		j = v
		k = f
		l = 0
		goto a
	}
	c = aM
	goto k
l:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = base.B2i32(aP == 0)
	goto m
n:
	X = aQ
	goto o
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	e = f
x:
	bC = m.G1
	if bC != 0 {
		goto y
	}
	D = g + 4
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	E = D
B:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto C
	}
	am = base.B2i32(E == 2)
D:
	if am != 0 {
		goto E
	}
	an = 1
F:
	if an != 0 {
		goto G
	}
	ap = E
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	aq = ap
	ar = e
	goto q
w:
	h = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	Y = h
	Z = h
	aa = h
	K = h
	x = h
K:
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	y = h
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	q = Y
	z = Z
	A = aa
O:
	bd = m.G1
	if z != 0 {
		goto P
	}
	ac = 1
Q:
	if ac != 0 {
		goto R
	}
	B = q
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	C = z
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(y == 1) != 0 {
		goto V
	}
	r = B
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	N = C
	O = x
Y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(y == 2) != 0 {
		goto Z
	}
	ai = K
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
ac:
	aj = r
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bB = m.G1
	if bB == al {
		i = c
		j = o
		k = f
		l = al
		goto a
	}
	e = ak
	goto x
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Y = aX
	Z = a1
	aa = aY
	K = a0
	x = aZ
	goto K
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = S
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ak = 0
	goto c
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	y = a8
	goto M
N:
	ba = m.G0
	ab = ba - 16
	m.G0 = ab
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bc = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	q = bb
	z = base.B2i32(bc == 0)
	A = ab
	goto O
P:
	ac = bd
	goto Q
R:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(y == ad) != 0 {
		goto af
	}
	L = q
ag:
	bh = m.G1
	if bh == 0 {
		aj = L
		goto ad
	}
	B = L
	goto S
af:
	m.StepsLeft = b - 1
	bf = Fn5602(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = q
		Q = z
		R = x
		S = 0
		goto b
	}
	L = bf
	goto ag
T:
	m.StepsLeft = b - 1
	ae = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	C = ae
	goto U
V:
	m.StepsLeft = b - 1
	bk = Fn5601(m, C, B, 7, 24)
	a = m.M
	b = m.StepsLeft
	af = 1
	bl = m.G1
	if bl == af {
		P = B
		Q = C
		R = x
		S = af
		goto b
	}
	r = bk
	goto W
X:
	ag = r + 20
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = r + 12
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
	N = ag
	O = ah
	goto Y
Z:
	m.StepsLeft = b - 1
	bo = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = r
		Q = N
		R = O
		S = 2
		goto b
	}
	ai = bo
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	goto ac
ae:
	m.G0 = A + 16
	ak = aj
	goto c
y:
	D = o
	goto z
A:
	m.StepsLeft = b - 1
	bE = Fn1535(m, D, c)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = c
		j = D
		k = e
		l = 2
		goto a
	}
	E = bE
	goto B
C:
	am = w
	goto D
E:
	an = bG
	goto F
G:
	F = E
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
	ao = F
aj:
	bL = m.G1
	if bL != 0 {
		goto ak
	}
	G = g + 4
al:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	H = G
an:
	bP = m.G1
	if base.B2i32(bP == 0)&base.B2i32(H != 2) != 0 {
		F = H
		goto ah
	}
	ap = H
	goto H
ai:
	m.StepsLeft = b - 1
	bJ = Fn3984(m, e, F)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		i = c
		j = F
		k = e
		l = 3
		goto a
	}
	ao = bJ
	goto aj
ak:
	G = ao
	goto al
am:
	m.StepsLeft = b - 1
	bN = Fn1535(m, G, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = G
		k = e
		l = 4
		goto a
	}
	H = bN
	goto an
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
r:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bS
	goto s
t:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25197877, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = T
		j = aq
		k = ar
		l = 5
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1808(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, P, Q, R, S, u, T, U, V, c, i, A, W, X, Y int32
	var Z, aa, ab, ac, f, ad, g, ae, af, B, C, d, e, D, ag, v int32
	var E, ah, F, ai, aj, ak, G, al, j, H, s, am, I, an, ao, h int32
	var k, l, ap, aq, ar, J, w, x, as, at, t, au, av, aw, K, L int32
	var N, ax, ay, y, az, aA, aB, n, o, p, q, aC, aD, aE, aF, aG int32
	var aH, z, aI, aJ, aK int32
	r = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	i = r
	A = r
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	f = r
f:
	ad = m.G1
	if ad != 0 {
		goto g
	}
	g = base.B2i32(c == 0)
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	d = i
	e = g
	D = r
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(f == F) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	s = c
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	h = s
	k = d
	l = e
b:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	J = h
	w = k
	x = l
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	t = J
A:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aw = m.G1
	if aw == 0 {
		goto D
	}
	K = t
	L = w
	N = x
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	y = K
G:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	aB = m.G1
	if aB == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = T
	i = V
	A = U
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	f = ac
	goto f
g:
	g = A
	goto h
i:
	if g != 0 {
		h = c
		k = i
		l = g
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		h = c
		k = i
		l = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = B & -2
	d = B
	e = C
	D = C
	goto j
k:
	v = D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27705544 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if E != 0 {
		v = E
		goto K
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, e, 27705544)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		n = c
		o = d
		p = e
		q = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if d&1 == 0 {
		goto L
	}
	j = G
M:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H&1 == 0 {
		J = j
		w = d
		x = e
		goto y
	}
	if H&64 != 0 {
		K = j
		L = d
		N = e
		goto E
	}
	s = j
	goto r
L:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	j = al
	goto M
s:
	m.StepsLeft = b - 1
	Fn1882(m, s)
	a = m.M
	b = m.StepsLeft
	I = 1
	an = m.G1
	if an == I {
		n = s
		o = d
		p = e
		q = I
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn5077(m, h, 25238032)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		n = h
		o = k
		p = l
		q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	t = at
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, t, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		n = t
		o = w
		p = x
		q = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	y = ay
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, y, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		n = y
		o = L
		p = N
		q = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1871(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bs, bt, bu, bv, bw, G, bx, by, bz, bA, f, aC, H, af, bB int32
	var bC, bD, bE, bF, bG, bH, e, bI, bJ, aD, ag, aE, bK, bL, I, bM int32
	var s, bN, aF, J, bO, bP, bQ, bR, bS, ah, bT, bU, bV, c, t, aG int32
	var bW, bX, bY, bZ, b0, b1, b2, u, b3, g, b4, b5, aH, aI, aJ, h int32
	var i, b6, ai, aK, b7, aL, b8, b9, ca, aM, cb, v, aN, w, x, cc int32
	var aO, cd, ce, aP, aj, ak, cf, cg, K, ch, ci, cj, aQ, aR, aS, ck int32
	var cl, al, cm, cn, co, L, N, O, P, cp, cq, cr, cs, ct, cu, am int32
	var cv, cw, cx, aT, cy, Q, cz, an, cA, cB, R, cC, cD, aU, aV, S int32
	var cE, aW, aX, cF, cG, aY, cH, aZ, T, U, cI, cJ, cK, a0, cL, y int32
	var cM, V, cN, cO, cP, cQ, cR, ao, cS, cT, cU, d, z, a1, cV, cW int32
	var cX, cY, cZ, c0, c1, A, c2, j, c3, c4, a2, a3, a4, k, l, c5 int32
	var ap, a5, c6, a6, c7, c8, c9, a7, da, B, a8, C, D, db, a9, dc int32
	var dd, ba, aq, ar, de, df, W, dg, dh, di, bb, bc, bd, dj, dk, as int32
	var dl, dm, dn, X, Y, Z, aa, do, dp, dq, dr, ds, dt, at, du, dv int32
	var dw, be, dx, ab, dy, bf, dz, dA, ac, dB, au, bg, dC, bh, bi, dD int32
	var dE, av, bj, dF, bk, dG, dH, bl, dI, aw, dJ, E, dK, dL, dM, dN int32
	var dO, n, dP, dQ, dR, dS, dT, dU, ad, ax, ay, az, aA, bm, dV, dW int32
	var dX, dY, dZ, d0, d1, bn, d2, d3, aB, d4, bo, d5, d6, bp, d7, d8 int32
	var d9, ea, eb, ec, ed, o, ee, ef, eg, bq, eh, br, ei, p, q, r int32
	var ej, ek, el, em, en, eo, ae, ep, eq, er int32
	F = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	f = l0
	aC = F
	H = F
	af = F
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	e = F
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	I = aC
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	s = I
p:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(e == aF) != 0 {
		goto q
	}
	Q = H
r:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	R = Q
t:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto u
	}
	aU = base.B2i32(R == 2)
v:
	if base.B2i32(cC == 0)&aU == 0 {
		goto w
	}
	au = s
	bg = R
x:
	dC = m.G1
	if dC == 0 {
		goto y
	}
	bh = au
	bi = bg
z:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	aw = bh
B:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
	br = f
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	by = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = bx
	aC = bA
	H = bz
	af = by
	goto j
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = r
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = f
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto l
m:
	bJ = m.G0
	aD = 16
	ag = bJ - aD
	m.G0 = ag
	m.StepsLeft = b - 1
	aE = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aE
	bK = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bL = Fn10781(m, bK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aD
	I = base.B2i32(base.B2i32(bL != 0) == 0)
	goto n
o:
	if I != 0 {
		bh = I
		bi = H
		goto z
	}
	s = 2
	goto p
q:
	J = 0
	bO = m.G1
	if bO == 2 {
		goto F
	}
	c = f
	t = J
	aG = J
G:
	bW = m.G1
	if bW == 2 {
		goto H
	}
	u = J
I:
	b3 = m.G1
	if b3 != 0 {
		goto J
	}
	g = base.B2i32(c == 0)
K:
	b4 = m.G1
	if b4 == 0 {
		goto L
	}
	aJ = J
	h = t
	i = g
M:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
O:
	b7 = m.G1
	aL = 0
	if base.B2i32(b7 == aL)|base.B2i32(u == aL) != 0 {
		goto P
	}
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	w = h
	x = i
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(u == 1) != 0 {
		goto U
	}
V:
	ce = m.G1
	if ce == 0 {
		goto W
	}
	aP = c
	aj = w
	ak = x
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	K = aP
Z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 2) != 0 {
		goto aa
	}
ab:
	cj = m.G1
	if cj == 0 {
		goto ac
	}
	aQ = K
	aR = aj
	aS = ak
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	al = aQ
af:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(u == 3) != 0 {
		goto ag
	}
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		p = s
		q = H
		r = 0
		goto a
	}
	Q = aT
	goto r
F:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	bU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = bT
	t = bV
	aG = bU
	goto G
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = P
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = L
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = N
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aT = 0
	goto f
H:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	u = b2
	goto I
J:
	g = aG
	goto K
L:
	if g != 0 {
		w = t
		x = g
		goto d
	}
	if c&3 != 0 {
		w = t
		x = g
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&31 != 12 {
		w = t
		x = g
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = aH & -2
	aJ = aI
	h = aH
	i = aI
	goto M
N:
	ai = aJ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 27705632 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aK != 0 {
		ai = aK
		goto aj
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5076(m, i, 27705632)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		L = c
		N = h
		O = i
		P = 0
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aM = c + 20
	if h&1 == 0 {
		goto ak
	}
	v = aM
al:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN&1 == 0 {
		aP = v
		aj = h
		ak = i
		goto X
	}
	if aN&64 != 0 {
		aQ = v
		aR = h
		aS = i
		goto ad
	}
	aT = v
	goto f
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = cb
	goto al
U:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25269095)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cd = m.G1
	if cd == aO {
		L = c
		N = w
		O = x
		P = aO
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	K = cg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		L = K
		N = aj
		O = ak
		P = 2
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	al = cl
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		L = al
		N = aR
		O = aS
		P = 3
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = 1
	m.StepsLeft = b - 1
	cA = Fn1912(m, Q, an, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == an {
		p = s
		q = Q
		r = an
		goto a
	}
	R = cA
	goto t
u:
	aU = af
	goto v
w:
	aV = s
	S = R
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto an
	}
	T = aV
	U = S
ao:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 2) != 0 {
		goto ap
	}
	a0 = T
aq:
	cL = m.G1
	if cL != 0 {
		goto ar
	}
	y = 2
as:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	ab = U
au:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 4) != 0 {
		goto av
	}
	ac = ab
aw:
	dB = m.G1
	if base.B2i32(dB == 0)&base.B2i32(ac != 2) != 0 {
		aV = y
		S = ac
		goto am
	}
	au = y
	bg = ac
	goto x
an:
	aW = S + 16
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	cF = base.B2i32(aX&32 == 0)
	if aX&32 == 0 {
		goto ax
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = cG
ay:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = 1
	T = cH<<(uint(aZ)%32) | aZ
	U = cF
	goto ao
ax:
	aY = aW
	goto ay
ap:
	m.StepsLeft = b - 1
	cJ = Fn11033(m, T)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		p = T
		q = U
		r = 2
		goto a
	}
	a0 = cJ
	goto aq
ar:
	y = a0
	goto as
at:
	V = 0
	cN = m.G1
	if cN == 2 {
		goto az
	}
	d = f
	z = V
	a1 = V
aA:
	cV = m.G1
	if cV == 2 {
		goto aB
	}
	A = V
aC:
	c2 = m.G1
	if c2 != 0 {
		goto aD
	}
	j = base.B2i32(d == 0)
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	a4 = V
	k = z
	l = j
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
aI:
	c6 = m.G1
	a6 = 0
	if base.B2i32(c6 == a6)|base.B2i32(A == a6) != 0 {
		goto aJ
	}
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	C = k
	D = l
e:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(A == 1) != 0 {
		goto aO
	}
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
	ba = d
	aq = C
	ar = D
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	W = ba
aT:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(A == 2) != 0 {
		goto aU
	}
aV:
	di = m.G1
	if di == 0 {
		goto aW
	}
	bb = W
	bc = aq
	bd = ar
aX:
	dj = m.G1
	if dj == 0 {
		goto aY
	}
	as = bb
aZ:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(A == 3) != 0 {
		goto a0
	}
a1:
	dn = m.G1
	if dn == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		p = y
		q = U
		r = 3
		goto a
	}
	ab = be
	goto au
az:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = cS
	z = cU
	a1 = cT
	goto aA
c:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aa
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(at))) = X
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = Y
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	be = 0
	goto g
aB:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	A = c1
	goto aC
aD:
	j = a1
	goto aE
aF:
	if j != 0 {
		C = z
		D = j
		goto e
	}
	if d&3 != 0 {
		C = z
		D = j
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c4&31 != 12 {
		C = z
		D = j
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = a2 & -2
	a4 = a3
	k = a2
	l = a3
	goto aG
aH:
	ap = a4
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 27705632 {
		goto aM
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if a5 != 0 {
		ap = a5
		goto a3
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5076(m, l, 27705632)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		X = d
		Y = k
		Z = l
		aa = 0
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	a7 = d + 20
	if k&1 == 0 {
		goto a4
	}
	B = a7
a5:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a8&1 == 0 {
		ba = B
		aq = k
		ar = l
		goto aR
	}
	if a8&64 != 0 {
		bb = B
		bc = k
		bd = l
		goto aX
	}
	be = B
	goto g
a4:
	da = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = da
	goto a5
aO:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25269095)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dc = m.G1
	if dc == a9 {
		X = d
		Y = C
		Z = D
		aa = a9
		goto c
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	W = df
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5036(m, W, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		X = W
		Y = aq
		Z = ar
		aa = 2
		goto c
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	as = dk
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		X = as
		Y = bc
		Z = bd
		aa = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bf = 1
	m.StepsLeft = b - 1
	dz = Fn1912(m, ab, bf, 2)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bf {
		p = y
		q = ab
		r = 4
		goto a
	}
	ac = dz
	goto aw
y:
	m.StepsLeft = b
	return au
A:
	dE = m.G0
	av = dE - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dF = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	bk = Fn10805(m, dF)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto a6
	}
	bl = 0
a7:
	m.G0 = av + 16
	m.StepsLeft = b - 1
	dI = Fn9954(m, bl)
	a = m.M
	b = m.StepsLeft
	aw = dI
	goto B
a6:
	dG = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+32)))
	bl = dH
	goto a7
C:
	E = 0
	dK = m.G1
	if dK == 2 {
		goto a8
	}
	ad = f
	ax = aw
	ay = E
	az = E
	aA = E
	bm = E
a9:
	dV = m.G1
	if dV == 2 {
		goto ba
	}
	bn = E
bb:
	d2 = m.G1
	if d2 == 0 {
		goto bc
	}
	aB = bm
bd:
	d4 = m.G1
	bo = 0
	if base.B2i32(d4 == bo)|base.B2i32(bn == bo) != 0 {
		goto be
	}
	bp = ad
bf:
	d7 = m.G1
	if d7 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		p = aw
		q = bi
		r = 5
		goto a
	}
	br = bq
	goto D
a8:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ad = dP
	ax = dQ
	ay = dR
	az = dS
	aA = dT
	bm = dU
	goto a9
bh:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aB
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 24
	bq = 0
	goto h
ba:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bn = d1
	goto bb
bc:
	m.StepsLeft = b - 1
	d3 = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	aB = d3
	goto bd
be:
	m.StepsLeft = b - 1
	d5 = Fn4870(m, ad, ax, ay, az, aA, aB)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bh
	}
	bp = d5
	goto bf
bg:
	bq = bp
	goto h
E:
	m.StepsLeft = b
	return br
}
func Fn1904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, j, f, k, v int32
	var w, aL, aM, aN, aO, aP, aQ, aR, l, aS, W, x, aT, aU, aV, aW int32
	var aX, g, aY, aZ, a0, a1, a2, y, z, n, X, Y, a3, a4, a5, a6 int32
	var a7, a8, a9, Z, ba, bb, A, aa, bc, bd, be, B, C, bf, ab, bg int32
	var bh, ac, bi, bj, bk, bl, bm, bn, bo, h, bp, bq, br, ad, bs, d int32
	var bt, ae, bu, af, bv, o, b, D, bw, E, bx, by, bz, bA, bB, ag int32
	var bC, bD, ah, F, bE, bF, bG, bH, bI, bJ, bK, ai, bL, bM, G, bN int32
	var aj, bO, bP, p, bQ, ak, bR, bS, H, I, bT, bU, bV, bW, bX, bY int32
	var al, bZ, b0, b1, am, an, b2, J, b3, b4, ao, ap, b5, K, b6, b7 int32
	var b8, b9, ca, aq, cb, cc, ar, as, cd, ce, cf, cg, ch, ci, cj, at int32
	var ck, cl, q, cm, L, au, cn, co, N, O, r, cp, av, cq, cr, P int32
	var cs, aw, ct, cu, ax, s, cv, cw, cx, cy, cz, cA, cB, ay, cC, cD int32
	var cE, Q, cF, az, cG, R, S, T, U, V, cH, cI, cJ, cK, cL, cM int32
	var i, cN, cO, cP int32
	var aA, t int64
	u = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	j = l0
	f = l1
	k = l2
	v = u
	w = u
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	l = u
i:
	aS = m.G1
	W = 0
	if base.B2i32(aS == W)|base.B2i32(l == W) != 0 {
		goto j
	}
	d = v
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	b = j
	D = w
m:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	J = D
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	ap = f
q:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
	az = k
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aG
	f = aK
	k = aH
	v = aI
	w = aJ
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = V
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = c
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto i
j:
	x = 0
	aT = m.G1
	if aT == 2 {
		goto u
	}
	y = j
	z = 152
	n = 27705632
	X = x
	Y = x
v:
	a3 = m.G1
	if a3 == 2 {
		goto w
	}
	Z = x
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	B = X
	C = Y
z:
	bf = m.G1
	ab = 0
	if base.B2i32(bf == ab)|base.B2i32(Z == ab) != 0 {
		goto A
	}
	ac = n
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		R = j
		S = f
		T = v
		U = w
		V = 0
		goto a
	}
	d = ad
	goto k
u:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	y = aY
	z = aZ
	n = a0
	X = a2
	Y = a1
	goto v
D:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	ad = 0
	goto d
w:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Z = a9
	goto x
y:
	bb = m.G0
	A = bb - 16
	m.G0 = A
	m.StepsLeft = c - 1
	aa = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	bc = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+328)))
	B = be
	C = A
	goto z
A:
	m.StepsLeft = c - 1
	bg = Fn5613(m, B, y, z, n)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto D
	}
	ac = bg
	goto B
C:
	m.G0 = C + 16
	ad = ac
	goto d
l:
	ae = d + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	af = bu & 1
	if af == 0 {
		goto E
	}
	o = ae
F:
	aA = 8589934592
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	b = o
	D = af
	goto m
E:
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = bv
	goto F
n:
	E = 0
	bx = m.G1
	if bx == 2 {
		goto G
	}
	ah = E
	F = E
H:
	bE = m.G1
	if bE == 2 {
		goto I
	}
	ai = E
J:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	G = ah
L:
	bN = m.G1
	aj = 0
	if base.B2i32(bN == aj)|base.B2i32(ai == aj) != 0 {
		goto M
	}
	p = F
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b2 = m.G1
	if b2 == an {
		R = b
		S = f
		T = d
		U = D
		V = an
		goto a
	}
	J = am
	goto o
G:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bC
	F = bD
	goto H
P:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = F
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	am = 0
	goto e
I:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ai = bK
	goto J
K:
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	G = bM
	goto L
M:
	m.StepsLeft = c - 1
	bO = Fn5612(m, G, 24, 27865552)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto P
	}
	p = bO
	goto N
O:
	ak = p + 20
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if bR&1 == 0 {
		goto Q
	}
	H = ak
R:
	I = H + 16
	*(*int32)(unsafe.Add(a, uint32(H+20))) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = I
	am = p
	goto e
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(ak)))
	H = bS
	goto R
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1190
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1191
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4 | 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = ao
	goto q
r:
	K = 0
	b6 = m.G1
	if b6 == 2 {
		goto S
	}
	ar = K
	as = K
T:
	cd = m.G1
	if cd == 2 {
		goto U
	}
	at = K
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	q = as
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	O = ar
	r = q
Z:
	cp = m.G1
	av = 0
	if base.B2i32(cp == av)|base.B2i32(at == av) != 0 {
		goto aa
	}
	P = O
ab:
	cs = m.G1
	if cs == 0 {
		goto ac
	}
	ax = r
ad:
	s = ax
b:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = m.G1
	if cF == 1 {
		R = b
		S = ap
		T = d
		U = J
		V = 2
		goto a
	}
	az = Q
	goto s
S:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	cc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = cc
	as = cb
	goto T
af:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = r
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = O
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	Q = 0
	goto c
U:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	at = cj
	goto V
W:
	cl = *(*int32)(unsafe.Add(a, _consts[8]))
	q = cl
	goto X
Y:
	if q != 0 {
		s = q
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(0 <= L) {
		O = L
		r = 0
		goto Z
	}
	au = L & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[10]))
	if au < cn {
		goto ag
	}
	N = 0
ah:
	*(*int32)(unsafe.Add(a, _consts[8])) = N
	Q = N
	goto c
ag:
	co = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[11])))
	N = co
	goto ah
aa:
	m.StepsLeft = c - 1
	cq = Fn4615(m)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto af
	}
	P = cq
	goto ab
ac:
	if P < 0 {
		s = r
		goto b
	}
	aw = P & 16777215
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	if ct <= aw {
		s = 0
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[11])))
	ax = cu
	goto ad
ae:
	Q = s
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	m.StepsLeft = c
	return d
}
func Fn1911(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, aP, aQ, aR, aS, aT, T, aU, aV, aW, c, w, ap, aX, aY, aZ int32
	var a0, a1, a2, a3, g, a4, a5, aq, x, a6, ar, a7, a8, U, a9, y int32
	var ba, as, at, bb, bc, V, bd, be, bf, h, e, bg, W, bh, bi, bj int32
	var bk, bl, z, bm, bn, bo, bp, d, n, au, av, bq, br, bs, bt, bu int32
	var bv, bw, A, bx, X, by, B, f, bz, aw, bA, bB, Y, bC, i, bD int32
	var ax, Z, bE, ay, o, j, C, bF, az, bG, bH, aa, bI, bJ, D, bK int32
	var aA, bL, bM, E, k, aB, F, bN, aC, ab, bO, bP, bQ, aD, bR, ac int32
	var ad, ae, af, ag, bS, bT, bU, bV, bW, bX, G, bY, bZ, b0, aE, b1 int32
	var b2, b3, aF, b4, aG, ah, b5, b6, H, b7, b8, b9, ca, cb, cc, ai int32
	var cd, ce, cf, I, J, K, cg, ch, ci, cj, ck, cl, cm, p, cn, aH int32
	var co, cp, l, cq, aI, q, L, cr, cs, r, ct, cu, aJ, cv, N, cw int32
	var cx, cy, aK, aL, cz, cA, cB, O, P, Q, R, cC, cD, cE, cF, cG int32
	var cH, aj, cI, cJ, cK, cL, cM, ak, al, cN, cO, S, cP, cQ, cR, aM int32
	var aN, aO, cS, cT, am, cU, cV, cW, s, t, u, v, cX, cY, cZ, c0 int32
	var c1, c2, an, c3, c4, c5 int32
	_ = cx
	ao = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	c = l0
	w = l1
	ap = ao
f:
	aX = m.G1
	if aX == 2 {
		goto g
	}
	g = ao
h:
	a4 = m.G1
	if a4 == 0 {
		goto i
	}
	x = ap
j:
	a6 = m.G1
	ar = 0
	if base.B2i32(a6 == ar)|base.B2i32(g == ar) != 0 {
		goto k
	}
	U = w
l:
	a9 = m.G1
	if a9 != 0 {
		goto m
	}
	y = base.B2i32(U == 0)
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	h = y
	e = x
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	aG = h
	ah = e
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	H = aG
v:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	ak = H
	al = ah
z:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	S = c
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	aM = S
	aN = ak
	aO = al
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	am = aM
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cW = m.G1
	if cW == 0 {
		goto K
	}
	m.StepsLeft = b
	return
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	aV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c = aU
	w = aW
	ap = aV
	goto f
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = s
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = u
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g = a3
	goto h
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a5 | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	x = aq
	goto j
k:
	m.StepsLeft = b - 1
	a7 = Fn1939(m, c, 8, w)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		s = c
		t = w
		u = x
		v = 0
		goto b
	}
	U = a7
	goto l
m:
	y = U
	goto n
o:
	if y != 0 {
		aG = y
		ah = x
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = as + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if bb&32 != 0 {
		goto L
	}
	V = at
M:
	bd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf + 8
	h = be
	e = bd
	goto p
L:
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	V = bc
	goto M
q:
	W = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	d = c
	n = 8
	au = W
	av = W
O:
	bq = m.G1
	if bq == 2 {
		goto P
	}
	A = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	B = au
	f = av
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	o = n
	j = B
	C = f
U:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(A == az) != 0 {
		goto V
	}
	aa = C
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	D = d
Y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
aa:
	bM = m.G1
	if bM == 0 {
		goto a
	}
	E = D
	k = o
	aB = j
	F = aa
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	ab = aB
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(A == 2) != 0 {
		goto ae
	}
	aD = k
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
a:
	aE = 1
	b1 = m.G1
	if b1 == aE {
		s = c
		t = h
		u = e
		v = aE
		goto b
	}
	goto r
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = bm
	n = bp
	au = bn
	av = bo
	goto O
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ag
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = af
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	goto a
P:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	A = bw
	goto Q
R:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 2 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)+4))
	B = by
	f = X
	goto S
T:
	if B != 0 {
		E = d
		k = n
		aB = B
		F = f
		goto ab
	}
	aw = f + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bA&32 != 0 {
		goto ah
	}
	Y = aw
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = bC - n
	if 0 < i {
		goto aj
	}
	ax = f
ak:
	Z = 0
	bE = base.B2i32(Z < i)
	if Z < i {
		goto al
	}
	ay = Z
am:
	o = bE
	j = ay
	C = ax
	goto U
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	Y = bB
	goto ai
aj:
	if i != 0 {
		goto an
	}
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = bD
	goto ak
an:
	base.MemoryCopy(m, Y, n+Y, i)
	goto ao
al:
	ay = i
	goto am
V:
	m.StepsLeft = b - 1
	bG = Fn9476(m, C, j)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ac = d
		ad = o
		ae = j
		af = C
		ag = 0
		goto d
	}
	aa = bG
	goto W
X:
	if o != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		D = bJ
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	goto a
Z:
	m.StepsLeft = b - 1
	Fn9514(m, D, j)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bL = m.G1
	if bL == aA {
		ac = D
		ad = o
		ae = j
		af = aa
		ag = aA
		goto d
	}
	goto aa
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if !(aC <= k) {
		ab = aC - k
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 2
	goto a
ae:
	m.StepsLeft = b - 1
	bP = Fn9590(m, F, k, ab)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		ac = E
		ad = k
		ae = ab
		af = F
		ag = 2
		goto d
	}
	aD = bP
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aD
	goto a
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if b3 != h {
		ak = h
		al = e
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = base.B2i32(e != aF)
	if e != aF {
		aM = b4
		aN = h
		aO = e
		goto F
	}
	m.StepsLeft = b
	return
u:
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	H = b6
	goto v
w:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	I = c
	J = H
	K = 25282137
aq:
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	p = 0
as:
	cn = m.G1
	aH = 0
	if base.B2i32(cn == aH)|base.B2i32(p == aH) != 0 {
		goto at
	}
	l = K
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	q = I
	L = J
aw:
	cr = m.G1
	if cr == 0 {
		goto ax
	}
	r = L
ay:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 1) != 0 {
		goto az
	}
	N = q
aA:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(p == 2) != 0 {
		goto aB
	}
aC:
	aK = N
	aL = r
aD:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(p == 3) != 0 {
		goto aE
	}
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
aH:
	cL = m.G1
	if cL == 1 {
		s = c
		t = H
		u = ah
		v = 2
		goto b
	}
	goto x
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	I = cd
	J = ce
	K = cf
	goto aq
c:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = R
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = O
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = Q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	goto aH
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	p = cm
	goto as
at:
	m.StepsLeft = b - 1
	co = Fn5083(m, J, K)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		O = I
		P = J
		Q = K
		R = 0
		goto c
	}
	l = co
	goto au
av:
	aI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = aI
	L = base.B2i32(aI == 2)
	goto aw
ax:
	if L != 0 {
		aK = q
		aL = L
		goto aD
	}
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	r = cs
	goto ay
az:
	m.StepsLeft = b - 1
	cu = Fn9550(m, q)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cv = m.G1
	if cv == aJ {
		O = q
		P = r
		Q = l
		R = aJ
		goto c
	}
	N = cu
	goto aA
aB:
	m.StepsLeft = b - 1
	cx = Fn10661(m, l, r, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		O = N
		P = r
		Q = l
		R = 2
		goto c
	}
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn5210(m, l)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		O = aK
		P = aL
		Q = l
		R = 3
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	S = cO
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25213312, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		s = S
		t = ak
		u = al
		v = 3
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cT = *(*int32)(unsafe.Add(a, _consts[15]))
	am = cT
	goto H
I:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25213199, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		s = am
		t = aN
		u = aO
		v = 4
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, an, ao, ap, aq, ar, g, as, at, au, av, aw, c, e, x, N int32
	var O, ax, ay, az, aA, aB, aC, aD, h, aE, aF, P, y, i, aG, l int32
	var aH, z, Q, A, aI, R, S, aJ, aK, aL, aM, aN, B, aO, aP, aQ int32
	var n, C, D, aR, aS, aT, aU, aV, aW, aX, E, aY, T, aZ, a0, F int32
	var a1, U, a2, a3, V, W, a4, a5, a6, a7, a8, a9, G, ba, bb, bc int32
	var bd, be, H, bf, o, X, Y, Z, aa, I, j, bg, p, bh, ab, bi int32
	var bj, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, ac, bw int32
	var ad, bx, by, bz, ae, bA, bB, af, ag, bC, bD, bE, bF, bG, bH, ah int32
	var bI, bJ, bK, bL, bM, ai, aj, bN, q, bO, bP, ak, f, r, J, bQ int32
	var bR, al, bS, bT, bU, am, K, bV, bW, L, bX, bY, bZ, b0, s, t int32
	var u, v, b1, b2, b3, b4, b5, b6, k, b7, b8, b9 int32
	w = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	e = l1
	x = l2
	N = w
	O = w
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	h = w
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	y = N
	i = O
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	l = y
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	A = l
o:
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(h == R) != 0 {
		goto p
	}
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	H = A
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	Y = c
	Z = e
u:
	aa = Y
	I = Z
	j = H
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	p = aa
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	q = I
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	ak = q
B:
	f = p
	r = ak
	J = j
C:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto D
	}
	al = base.B2i32(f&1 == 0)
E:
	if bQ|al != 0 {
		goto F
	}
	K = f >> 1
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	L = K
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
a:
	b0 = m.G1
	if b0 == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = as
	e = aw
	x = at
	N = au
	O = av
	goto g
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = v
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	m.StepsLeft = b
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto i
j:
	aF = m.G0
	P = aF - 16
	m.G0 = P
	y = base.B2i32(c == 0)
	i = P
	goto k
l:
	if y != 0 {
		goto a
	}
	l = base.B2i32(c <= 0)
	goto m
n:
	if l != 0 {
		Q = l
		goto O
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	switch c - 1 {
	case 0:
		aa = c
		I = e
		j = z
		goto v
	case 1:
		H = z
		goto s
	default:
		Q = z
	}
O:
	A = Q
	goto o
p:
	S = 2
	aJ = m.G1
	if aJ == S {
		goto P
	}
	n = c
	C = 1
	D = S
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	E = 0
S:
	aY = m.G1
	T = 0
	if base.B2i32(aY == T)|base.B2i32(E == T) != 0 {
		goto T
	}
	F = n
U:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
Y:
	bd = m.G1
	if bd == 1 {
		s = c
		t = e
		u = A
		v = 0
		goto b
	}
	goto q
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = aO
	C = aP
	D = aQ
	goto Q
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto Y
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto S
T:
	m.StepsLeft = b - 1
	aZ = Fn10800(m, n, C, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		V = n
		W = 0
		goto c
	}
	F = aZ
	goto U
V:
	m.StepsLeft = b - 1
	Fn5210(m, F)
	a = m.M
	b = m.StepsLeft
	U = 1
	a2 = m.G1
	if a2 == U {
		V = F
		W = U
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = base.B2i32(o != 2)
	if o != 2 {
		f = o
		r = X
		J = H
		goto C
	}
	Y = o
	Z = X
	goto u
w:
	if j == 2 {
		goto a
	}
	p = j
	goto x
y:
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto Z
	}
	d = p
aa:
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	ac = ab
ac:
	bw = m.G1
	if bw != 0 {
		goto ad
	}
	ad = base.B2i32(d == 0)
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
ag:
	bz = m.G1
	ae = 0
	if base.B2i32(bz == ae)|base.B2i32(ac == ae) != 0 {
		goto ah
	}
	af = d
ai:
	ag = af
aj:
	bC = m.G1
	if bC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 1
	bN = m.G1
	if bN == aj {
		s = p
		t = I
		u = j
		v = aj
		goto b
	}
	q = ai
	goto z
Z:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	d = bo
	goto aa
al:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ah
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ah
	ai = 0
	goto d
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ac = bv
	goto ac
ad:
	ad = ab
	goto ae
af:
	if ad != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by&31 == 5 {
		ag = d
		goto aj
	}
e:
	goto ag
ah:
	m.StepsLeft = b - 1
	bA = Fn7625(m, d, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto al
	}
	af = bA
	goto ai
ak:
	ai = ag
	goto d
A:
	bP = base.B2i32(q != 2)
	if q != 2 {
		goto a
	}
	ak = bP
	goto B
D:
	al = r
	goto E
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	am = f
an:
	K = am
	goto G
am:
	m.StepsLeft = b - 1
	bT = Fn7407(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		s = f
		t = r
		u = J
		v = 2
		goto b
	}
	am = bT
	goto an
H:
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bW
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, L, 25202148, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		s = L
		t = r
		u = J
		v = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = i + 16
	goto N
}
func Fn1982(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, c, K, e, B int32
	var f, ao, ap, aq, ar, as, at, au, i, av, aw, p, ax, L, ay, az int32
	var aA, aB, aC, N, aD, aE, q, C, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var O, aN, aO, P, aP, aQ, aR, aS, aT, aU, aV, Q, aW, aX, aY, R int32
	var aZ, D, a0, S, r, d, a1, T, U, a2, V, W, j, E, k, a3 int32
	var s, F, G, a4, X, a5, a6, H, a7, Y, I, Z, a8, t, l, n int32
	var a9, ba, u, bb, bc, bd, aa, ab, ac, ad, be, bf, J, bg, bh, bi int32
	var v, w, x, y, z, A, bj, bk, bl, bm, bn, bo, o, bp, bq, br int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = l0
	K = g
	e = g
	B = g
	f = g
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	i = g
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	p = K
i:
	ax = m.G1
	L = 0
	if base.B2i32(ax == L)|base.B2i32(i == L) != 0 {
		goto j
	}
	D = p
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	r = D
	d = B
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	j = r
	E = e
	k = f
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	G = E
q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	H = G
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	t = j
	l = H
	n = k
b:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	u = t
x:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	aa = c
	ab = u
	ac = l
	ad = n
B:
	be = m.G1
	if be == 0 {
		goto C
	}
	J = aa
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bi = m.G1
	if bi == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aj
	K = an
	e = ak
	B = al
	f = am
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = A
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	i = au
	goto g
h:
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	p = aw
	goto i
j:
	ay = m.G1
	if ay == 2 {
		goto H
	}
	q = c
	C = p
I:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto J
	}
	O = 0
K:
	if base.B2i32(aF == 0)|base.B2i32(O == 0) != 0 {
		goto L
	}
	P = q
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = m.G1
	if aZ == 1 {
		v = c
		w = p
		x = e
		y = B
		z = f
		A = 0
		goto a
	}
	D = R
	goto k
H:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aD
	C = aE
	goto I
O:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = C
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	R = 0
	goto c
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = aM
	goto K
L:
	m.StepsLeft = b - 1
	aN = Fn10642(m, q, C, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto O
	}
	P = aN
	goto M
N:
	R = P
	goto c
l:
	if D&-3 != 0 {
		goto P
	}
	S = 27705828
Q:
	r = base.B2i32(c == 0)
	d = S
	goto m
P:
	S = 27705764
	goto Q
n:
	if r != 0 {
		t = r
		l = e
		n = f
		goto b
	}
	T = c & 3
	if T != 0 {
		t = T
		l = e
		n = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(U&31 != 12)
	if U&31 != 12 {
		t = a2
		l = e
		n = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = V & -2
	j = W
	E = W
	k = V
	goto o
p:
	s = E
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == d {
		H = s
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if F != 0 {
		s = F
		goto R
	}
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	Fn5076(m, j, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a5 = m.G1
	if a5 == X {
		v = c
		w = j
		x = G
		y = d
		z = k
		A = X
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = c + 20
	if k&1 == 0 {
		goto S
	}
	Z = Y
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	m.StepsLeft = b
	return a8
S:
	I = *(*int32)(unsafe.Add(a, uint32(Y)))
	if I == 0 {
		aa = I
		ab = j
		ac = H
		ad = k
		goto B
	}
	Z = I
	goto T
w:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	u = ba
	goto x
y:
	m.StepsLeft = b - 1
	Fn5077(m, c, u)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		v = c
		w = u
		x = l
		y = d
		z = n
		A = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bf
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25186681, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = J
		w = ab
		x = ac
		y = d
		z = ad
		A = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, c, g, G, h, ad int32
	var ae, af, ag, ah, ai, aj, i, ak, e, al, am, H, I, B, d, j int32
	var an, q, C, D, ao, J, ap, aq, K, ar, as, L, E, r, N, at int32
	var f, s, O, P, au, t, av, aw, ax, Q, u, ay, az, k, l, n int32
	var aA, aB, aC, R, S, T, aD, aE, F, aF, aG, aH, v, w, x, y int32
	var z, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	o = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	g = o
	G = o
	h = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = o
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = g
	d = e
	j = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	D = B
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(i == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = D
p:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto q
	}
	L = c + 20
	if j&1 == 0 {
		goto r
	}
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	s = N
	O = base.B2i32(N != at)
t:
	if O != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	u = s
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	k = f
	l = d
	n = u
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	R = k
	S = l
	T = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	F = c
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Z
	g = aa
	G = ac
	h = ab
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	i = aj
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	if c&3 != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		k = g
		l = e
		n = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	B = I
	d = I
	j = H
	goto j
k:
	q = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27705892 {
		K = q
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, d, 27705892)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = c
		w = D
		x = d
		y = j
		z = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = K
	s = j
	O = d
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(L)))
	if E == 0 {
		R = E
		S = d
		T = j
		goto C
	}
	r = E
	goto s
u:
	P = ar
	goto v
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	aw = m.G1
	if aw != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = ax
M:
	u = Q
	goto x
J:
	t = 1
	m.StepsLeft = b - 1
	Fn1962(m, f, 0, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == t {
		v = c
		w = f
		x = d
		y = s
		z = t
		goto a
	}
	goto K
L:
	Q = s
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
	az = 192
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25217716)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = F
		w = R
		x = S
		y = T
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2026(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, c, g, G, h, ad int32
	var ae, af, ag, ah, ai, aj, i, ak, e, al, am, H, I, B, d, j int32
	var an, q, C, D, ao, J, ap, aq, K, ar, as, L, E, r, N, at int32
	var f, s, O, P, au, t, av, aw, ax, Q, u, ay, az, k, l, n int32
	var aA, aB, aC, R, S, T, aD, aE, F, aF, aG, aH, v, w, x, y int32
	var z, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	o = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	g = o
	G = o
	h = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = o
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = g
	d = e
	j = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	D = B
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(i == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = D
p:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto q
	}
	L = c + 20
	if j&1 == 0 {
		goto r
	}
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	s = N
	O = base.B2i32(N != at)
t:
	if O != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	u = s
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	k = f
	l = d
	n = u
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	R = k
	S = l
	T = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	F = c
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Z
	g = aa
	G = ac
	h = ab
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	i = aj
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	if c&3 != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		k = g
		l = e
		n = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	B = I
	d = I
	j = H
	goto j
k:
	q = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27705892 {
		K = q
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, d, 27705892)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = c
		w = D
		x = d
		y = j
		z = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = K
	s = j
	O = d
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(L)))
	if E == 0 {
		R = E
		S = d
		T = j
		goto C
	}
	r = E
	goto s
u:
	P = ar
	goto v
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	aw = m.G1
	if aw != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = ax
M:
	u = Q
	goto x
J:
	t = 1
	m.StepsLeft = b - 1
	Fn1962(m, f, 0, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == t {
		v = c
		w = f
		x = d
		y = s
		z = t
		goto a
	}
	goto K
L:
	Q = s
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25217716)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = F
		w = R
		x = S
		y = T
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2027(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, c, g, G, h, ad int32
	var ae, af, ag, ah, ai, aj, i, ak, e, al, am, H, I, B, d, j int32
	var an, q, C, D, ao, J, ap, aq, K, ar, as, L, E, r, N, at int32
	var f, s, O, P, au, t, av, aw, ax, Q, u, ay, az, k, l, n int32
	var aA, aB, aC, R, S, T, aD, aE, F, aF, aG, aH, v, w, x, y int32
	var z, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	o = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	g = o
	G = o
	h = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = o
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = g
	d = e
	j = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	D = B
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(i == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = D
p:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto q
	}
	L = c + 20
	if j&1 == 0 {
		goto r
	}
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	s = N
	O = base.B2i32(N != at)
t:
	if O != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	u = s
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	k = f
	l = d
	n = u
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	R = k
	S = l
	T = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	F = c
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Z
	g = aa
	G = ac
	h = ab
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	i = aj
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	if c&3 != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		k = g
		l = e
		n = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	B = I
	d = I
	j = H
	goto j
k:
	q = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27705892 {
		K = q
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, d, 27705892)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = c
		w = D
		x = d
		y = j
		z = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = K
	s = j
	O = d
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(L)))
	if E == 0 {
		R = E
		S = d
		T = j
		goto C
	}
	r = E
	goto s
u:
	P = ar
	goto v
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	aw = m.G1
	if aw != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = ax
M:
	u = Q
	goto x
J:
	t = 1
	m.StepsLeft = b - 1
	Fn1962(m, f, 0, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == t {
		v = c
		w = f
		x = d
		y = s
		z = t
		goto a
	}
	goto K
L:
	Q = s
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
	az = 194
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25217716)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = F
		w = R
		x = S
		y = T
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2100(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, W, X, Y, Z, v, aa, ab, ac, ad, c, j, K, k, ae int32
	var af, ag, ah, ai, aj, ak, f, al, g, am, an, L, N, B, d, e int32
	var ao, w, C, D, ap, O, aq, ar, x, as, P, E, Q, h, at, au int32
	var R, av, y, aw, ax, i, l, n, o, ay, az, aA, S, F, G, H int32
	var aB, aC, z, aD, aE, aF, I, J, T, U, aG, aH, aI, p, q, r int32
	var s, t, aJ, aK, aL, aM, aN, aO, A, aP, aQ, aR int32
	u = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	j = u
	K = u
	k = u
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	f = u
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	g = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	B = j
	d = g
	e = k
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	D = B
l:
	ap = m.G1
	O = 0
	if base.B2i32(ap == O)|base.B2i32(f == O) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	x = D
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	h = c
r:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	y = x
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	i = h
	l = y
	n = d
	o = e
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	S = i
	F = l
	G = n
	H = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	z = S
A:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	I = z
	J = F
	T = G
	U = H
E:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aa
	j = ad
	K = ab
	k = ac
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	m.StepsLeft = b
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto f
g:
	g = K
	goto h
i:
	if g != 0 {
		i = c
		l = j
		n = g
		o = k
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = g
		o = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		i = c
		l = j
		n = g
		o = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = L & -2
	B = N
	d = N
	e = L
	goto j
k:
	w = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27706020 {
		x = w
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if C != 0 {
		w = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, d, 27706020)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		p = c
		q = D
		r = d
		s = e
		t = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = c + 20
	if e&1 == 0 {
		goto J
	}
	Q = P
K:
	h = Q
	goto r
J:
	E = *(*int32)(unsafe.Add(a, uint32(P)))
	if E == 0 {
		S = E
		F = x
		G = d
		H = e
		goto y
	}
	Q = E
	goto K
s:
	m.StepsLeft = b - 1
	au = Fn2081(m, h, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	av = m.G1
	if av == R {
		p = h
		q = x
		r = d
		s = e
		t = R
		goto a
	}
	y = au
	goto t
u:
	if y < 0 {
		I = h
		J = y
		T = d
		U = e
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+356))
	m.StepsLeft = b
	return ax
v:
	m.StepsLeft = b - 1
	Fn5077(m, i, 25217657)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = i
		q = l
		r = n
		s = o
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aC
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, z, 25186623, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		p = z
		q = F
		r = G
		s = H
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2112(m, I, J)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = I
		q = J
		r = T
		s = U
		t = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2162(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aw, ax, ay, az, aA, x, aB, aC, aD, c, n, S, aE, aF, aG int32
	var aH, aI, aJ, aK, h, aL, i, aM, aN, T, U, V, j, k, aO, D int32
	var W, aP, X, aQ, aR, aS, Y, aT, Z, E, aa, ab, F, aU, ac, aV int32
	var aW, aX, aY, aZ, G, a0, ad, a1, a2, a3, a4, a5, a6, a7, ae, a8 int32
	var af, a9, y, ba, ag, ah, bb, bc, d, bd, ai, aj, ak, be, al, bf int32
	var bg, bh, bi, bj, bk, bl, H, bm, bn, bo, I, am, bp, J, bq, l int32
	var o, p, br, bs, bt, K, L, N, bu, bv, bw, bx, by, bz, bA, bB int32
	var z, bC, bD, bE, bF, bG, bH, bI, O, bJ, an, bK, bL, A, bM, bN int32
	var ao, bO, ap, bP, aq, ar, bQ, bR, bS, bT, bU, as, bV, bW, bX, bY int32
	var bZ, at, b0, P, b1, b2, b3, q, r, s, t, b4, b5, b6, b7, b8 int32
	var b9, B, ca, cb, cc int32
	var cd, f, Q, C, ce, cf, g, au, av, e, u, R, v int64
	w = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	c = l0
	n = w
	S = w
	f = 0
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	h = w
i:
	aL = m.G1
	if aL != 0 {
		goto j
	}
	i = base.B2i32(c == 0)
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	V = w
	j = n
	k = i
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
o:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(h == X) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	F = c
	C = f
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	J = F
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	l = J
	o = j
	p = k
	u = C
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	K = l
	L = o
	N = p
	R = u
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	P = K
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int64)(unsafe.Add(a, uint32(x)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c = aB
	n = aD
	S = aC
	f = cd
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = t
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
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
	h = aK
	goto i
j:
	i = S
	goto k
l:
	if i != 0 {
		l = c
		o = n
		p = i
		u = f
		goto b
	}
	if c&3 != 0 {
		l = c
		o = n
		p = i
		u = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		l = c
		o = n
		p = i
		u = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	V = U
	j = T
	k = U
	goto m
n:
	D = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27706212 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if W != 0 {
		D = W
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, k, 27706212)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = c
		r = j
		s = k
		v = f
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = c + 20
	if j&1 != 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aT
J:
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if E == 0 {
		K = E
		L = j
		N = k
		R = f
		goto B
	}
	Q = *(*int64)(unsafe.Add(a, uint32(E)+40))
	aa = base.B2i32(2147483647 < uint64(Q+1073741824))
	if aa == 0 {
		goto K
	}
	F = aa
	C = Q
	goto u
I:
	Z = Y
	goto J
K:
	ab = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(Q)<<(uint(ab)%32) | ab
v:
	ac = 0
	aV = m.G1
	if aV == 2 {
		goto L
	}
	g = C
	ad = ac
	au = 0
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	ae = ac
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	y = ad
	e = au
Q:
	ba = m.G1
	ag = 0
	if base.B2i32(ba == ag)|base.B2i32(ae == ag) != 0 {
		goto R
	}
	d = y
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bp = m.G1
	if bp == am {
		q = F
		r = j
		s = k
		v = C
		t = am
		goto a
	}
	J = I
	goto w
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ce = *(*int64)(unsafe.Add(a, uint32(G)))
	cf = *(*int64)(unsafe.Add(a, uint32(G)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g = ce
	ad = a0
	au = cf
	goto M
U:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = e
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	I = 0
	goto c
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = a7
	goto O
P:
	if !(uint64(g+1073741824) <= 2147483647) {
		av = g >> 63
		a9 = *(*int32)(unsafe.Add(a, _consts[17]))
		y = a9
		e = av ^ g - av
		goto Q
	}
	af = 1
	I = base.I32_wrap_i64(g)<<(uint(af)%32) | af
	goto c
R:
	ah = 1
	m.StepsLeft = b - 1
	bb = Fn4174(m, y, 2, ah)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == ah {
		goto U
	}
	d = bb
	goto S
T:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&16384 != 0 {
		goto V
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(be))) = e
	if 4294967296 <= uint64(e) {
		goto W
	}
	al = base.B2i32(base.I32_wrap_i64(e) != 0)
X:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = al
Y:
	if g < 0 {
		goto Z
	}
aa:
	I = d
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto ab
	}
	aj = 0
ac:
	if 4294967296 <= uint64(e) {
		goto ad
	}
	ak = aj
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai&-16744449 | ak
	goto Y
ab:
	aj = 32768
	goto ac
ad:
	ak = 65536
	goto ae
W:
	al = 2
	goto X
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf & -8193
	goto aa
x:
	m.StepsLeft = b
	return J
y:
	m.StepsLeft = b - 1
	Fn5077(m, l, 25263587)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		q = l
		r = o
		s = p
		v = u
		t = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bv = m.G1
	if bv == 2 {
		goto af
	}
	z = 25228925
ag:
	bC = m.G1
	if bC == 2 {
		goto ah
	}
	O = 0
ai:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(O == an) != 0 {
		goto aj
	}
	A = z
ak:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(O == 1) != 0 {
		goto al
	}
	ap = A
am:
	bP = m.G1
	if bP == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b0 = m.G1
	if b0 == 1 {
		q = K
		r = L
		s = N
		v = R
		t = 3
		goto a
	}
	P = at
	goto D
af:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	z = bB
	goto ag
e:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + as
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aq
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + as
	at = 0
	goto d
ah:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	O = bI
	goto ai
aj:
	m.StepsLeft = b - 1
	bK = Fn9499(m, z)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aq = z
		ar = 0
		goto e
	}
	A = bK
	goto ak
al:
	m.StepsLeft = b - 1
	bN = Fn10566(m, A)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bO = m.G1
	if bO == ao {
		aq = A
		ar = ao
		goto e
	}
	ap = bN
	goto am
an:
	at = ap
	goto d
E:
	m.StepsLeft = b - 1
	Fn5036(m, P, 25263475, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = P
		r = L
		s = N
		v = R
		t = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2321(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, as, at, au, av, aw, g, ax, ay, az, aA, aB, d, f, W, X int32
	var x, aC, aD, aE, aF, aG, aH, aI, k, aJ, l, n, aK, h, aL, Y int32
	var Z, aa, ab, ac, o, y, z, aM, ad, aN, A, e, B, p, aO, ae int32
	var af, C, q, aP, aQ, aR, ag, D, E, F, aS, G, aT, aU, ah, H int32
	var r, aV, I, aW, aX, aY, s, t, aZ, J, a0, K, a1, L, a2, a3 int32
	var a4, a5, a6, ai, a7, a8, b, u, a9, ba, bb, bc, bd, be, bf, aj int32
	var bg, bh, v, ak, bi, bj, al, w, bk, am, bl, N, O, P, bm, an int32
	var bn, bo, ao, bp, bq, br, bs, bt, bu, bv, bw, ap, bx, by, bz, Q int32
	var bA, aq, ar, bB, bC, R, S, T, U, V, bD, bE, bF, bG, bH, bI int32
	var i, bJ, bK, bL int32
	j = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	d = l0
	f = l1
	W = j
	X = j
	x = j
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	k = j
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	l = W
	n = X
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	o = f
	y = n
	z = x
o:
	aM = m.G1
	ad = 0
	if base.B2i32(aM == ad)|base.B2i32(k == ad) != 0 {
		goto p
	}
q:
	A = o
	e = l
	B = y
	p = z
c:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	C = A
	q = B
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	E = C
	F = q
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	ah = E
w:
	H = F
	r = ah
d:
	aV = m.G1
	if aV != 0 {
		goto x
	}
	I = base.B2i32(d == 0)
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	s = I
	t = p
A:
	aZ = m.G1
	if aZ|t == 0 {
		goto B
	}
	K = H
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aq = K
E:
	ar = aq
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
e:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ax
	f = aB
	W = ay
	X = az
	x = aA
	goto i
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = V
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = c
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = aI
	goto k
l:
	l = 27711240
	n = base.B2i32(d == 0)
	goto m
n:
	if n != 0 {
		A = f
		e = l
		B = n
		p = x
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+120))
	aL = base.B2i32(h == 0)
	if h == 0 {
		ab = aL
		goto f
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	Z = base.B2i32(uint32(Y) <= uint32(f))
	if uint32(Y) <= uint32(f) {
		ab = Z
		goto f
	}
	aa = f * 40
	A = aa
	e = h + aa
	B = h
	p = Z
	goto c
f:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = 25
	o = ac
	y = h
	z = ab
	goto o
p:
	m.StepsLeft = c - 1
	Fn2319(m, o, 25)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		R = o
		S = l
		T = y
		U = z
		V = 0
		goto a
	}
	goto q
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	af = 514
	C = base.B2i32(ae&af != af)
	q = ae
	goto s
t:
	if C != 0 {
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aQ == 1 {
		aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
		H = q
		r = aR
		goto d
	}
I:
	ag = 0
	D = q & 1
	if D != 0 {
		H = D
		r = ag
		goto d
	}
	E = ag
	F = D
	goto u
v:
	G = 1
	m.StepsLeft = c - 1
	aT = Fn2260(m, e, G)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == G {
		R = E
		S = e
		T = F
		U = p
		V = G
		goto a
	}
	ah = aT
	goto w
x:
	I = e
	goto y
z:
	if I != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aY
	t = aX
	goto A
B:
	J = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+83)))
	if a0 == J {
		ar = J
		goto F
	}
	K = J
	goto C
D:
	L = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	b = s
	u = t
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	aj = L
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	v = L
	ak = L
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	P = u
Q:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(aj == an) != 0 {
		goto R
	}
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	ao = P
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		R = r
		S = s
		T = K
		U = t
		V = 2
		goto a
	}
	aq = Q
	goto E
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b = a7
	u = a8
	goto K
W:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = P
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	Q = 0
	goto b
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aj = bf
	goto M
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	v = bh
	ak = base.B2i32(u == 3082)
	goto O
P:
	if ak|v&255 == 0 {
		ao = u
		goto U
	}
	bj = base.B2i32(v&255 == 0)
	if v&255 == 0 {
		O = bj
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if al != 0 {
		O = al
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(w)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	am = bk - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = am
	if am == w {
		goto X
	}
	N = w
Y:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(N)
	O = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	P = O
	goto Q
X:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	N = bl
	goto Y
R:
	m.StepsLeft = c - 1
	Fn2319(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto W
	}
	goto S
T:
	Q = 7
	goto b
V:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = ao & bq
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ar
	goto e
H:
	m.StepsLeft = c
	return r
}
func Fn2689(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ae, af, ag, ah, ai, f, aj, ak, al, am, an, ao, c, A, s int32
	var t, u, B, ap, aq, ar, as, at, au, av, v, aw, w, l, x, ax int32
	var C, D, E, n, i, F, o, ay, az, G, aA, d, p, aB, j, aC int32
	var aD, H, aE, I, aF, aG, aH, J, K, y, k, aI, L, q, N, O int32
	var P, Q, z, R, S, T, U, aJ, aK, V, aL, g, W, aM, r, aN int32
	var aO, aP, X, aQ, aR, aS, Y, Z, aa, ab, ac, ad, aT, aU, aV, aW int32
	var aX, aY, h, aZ, a0, a1 int32
	e = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = l0
	A = e
	s = e
	t = e
	u = e
	B = e
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	v = e
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	l = A
	x = B
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	C = s
	D = t
k:
	E = l
	n = C
	i = D
	F = u
	o = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto m
	}
	d = E
	p = F
n:
	aB = m.G1
	if aB|p == 0 {
		goto o
	}
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(v == I) != 0 {
		goto p
	}
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	J = o
s:
	K = d
	y = p
	k = J
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	O = K
	P = n
	Q = i
v:
	z = O
	R = P
	S = Q
	T = y
	U = k
w:
	aJ = m.G1
	if aJ != 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	g = V
	W = base.B2i32(aL&32 == 0)
y:
	aM = m.G1
	if W|aM == 0 {
		goto z
	}
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(v == 1) != 0 {
		goto A
	}
a:
	aR = m.G1
	if aR == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = aj
	A = ak
	s = ao
	t = al
	u = am
	B = an
	goto e
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ad
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 24
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto g
h:
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+68)))
	if w < 0 {
		goto b
	}
	l = base.B2i32(w == 0)
	x = w
	goto i
j:
	if l != 0 {
		z = l
		R = s
		S = t
		T = u
		U = x
		goto w
	}
	C = 0
	D = c + 120
	goto k
m:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(az)+72))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+28)))
	d = G
	p = base.B2i32(aA&32 == 0)
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+144))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+128))
	H = aD - 1
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = H
	K = H
	y = j
	k = o
	goto t
p:
	m.StepsLeft = b - 1
	Fn2304(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Y = d
		Z = n
		aa = i
		ab = p
		ac = o
		ad = 0
		goto c
	}
	goto q
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	J = aH
	goto s
u:
	L = i + 4
	q = n + 1
	N = base.B2i32(q < base.I32_extend8_s(k))
	if q < base.I32_extend8_s(k) {
		E = N
		n = q
		i = L
		F = y
		o = k
		goto l
	}
	O = N
	P = q
	Q = L
	goto v
x:
	g = S
	W = z
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+144))
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+128))
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = aO - 1
	goto a
A:
	m.StepsLeft = b - 1
	Fn2304(m, g)
	a = m.M
	b = m.StepsLeft
	X = 1
	aQ = m.G1
	if aQ == X {
		Y = z
		Z = R
		aa = g
		ab = T
		ac = U
		ad = X
		goto c
	}
	goto a
B:
	aS = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aS)
	goto b
}
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, G, H, I, J, K, l, L, N, O, P, e, f, d, A, Q int32
	var R, S, T, U, V, W, i, X, w, Y, Z, aa, j, ab, ac, ad int32
	var g, ae, B, af, ag, n, ah, ai, C, aj, x, ak, al, am, b, an int32
	var ao, ap, D, o, p, k, y, aq, ar, as, E, F, at, q, r, s int32
	var t, u, au, av, aw, ax, ay, az, v, aA, aB, aC int32
	var h int64
	z = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	e = l0
	f = l1
	d = l2
	A = z
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	i = z
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	w = base.B2i32(f == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = w
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	g = j
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(i == B) != 0 {
		goto m
	}
	n = f
n:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	x = e
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	b = d
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	o = x
	p = n
	k = b
	y = g
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	E = k
u:
	F = E
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = L
	f = P
	d = N
	A = O
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	i = W
	goto f
g:
	w = A
	goto h
i:
	if w != 0 {
		F = d
		goto v
	}
	if d != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
		j = base.B2i32((Z|aa)&536870923 != 536870912)
		goto j
	}
	m.StepsLeft = c
	return f
k:
	if j != 0 {
		o = e
		p = f
		k = d
		y = j
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	if 1 < uint32(ac) {
		o = e
		p = f
		k = d
		y = j
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ad
	goto l
m:
	m.StepsLeft = c - 1
	af = Fn3099(m, e, 1482, f)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		q = e
		r = f
		s = d
		t = g
		u = 0
		goto a
	}
	n = af
	goto n
o:
	m.StepsLeft = c - 1
	ai = Fn3099(m, e, 1482, d)
	a = m.M
	c = m.StepsLeft
	C = 1
	aj = m.G1
	if aj == C {
		q = e
		r = n
		s = d
		t = g
		u = C
		goto a
	}
	x = ai
	goto p
q:
	m.StepsLeft = c - 1
	al = Fn2267(m, g, 52)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		q = x
		r = n
		s = d
		t = g
		u = 2
		goto a
	}
	b = al
	goto r
s:
	if b != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
		ao = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(ao)
		ap = 156
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
		D = 1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 545261568
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
		m.StepsLeft = c
		return b
	}
	m.StepsLeft = c
	return 0
t:
	m.StepsLeft = c - 1
	ar = Fn2957(m, o, 44, p, k)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		q = o
		r = p
		s = k
		t = y
		u = 3
		goto a
	}
	E = ar
	goto u
w:
	m.StepsLeft = c
	return F
}
func Fn3047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, d, S, T, U, V, W, X, e, f, g int32
	var x, q, r, Y, Z, aa, ab, ac, ad, ae, s, af, y, ag, t, ah int32
	var z, ai, aj, j, ak, al, h, u, am, an, A, B, C, ao, v, w int32
	var ap, D, k, n, o, E, F, aq, ar, G, as, at, au, av, c, p int32
	var H, I, J, K, L, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	_ = ar
	l = 0
	N = m.G1
	if N == 2 {
		goto f
	}
	e = l0
	f = l1
	g = l2
	x = l
	q = l
	r = l
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	s = l
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	t = x
k:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(s == z) != 0 {
		goto l
	}
	j = q
m:
	ak = m.G1
	al = m.G1
	if al != 0 {
		goto n
	}
	if g == j {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&532480 == 0 {
		goto c
	}
	if u&524288 != 0 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if an != 114 {
		goto c
	}
	A = h + 12
q:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		h = B
		goto o
	}
b:
	v = 82
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+112))
	D = *(*int32)(unsafe.Add(a, uint32(w)+108))
	k = w
	n = D
	o = v
	E = base.B2i32(D < ap)
r:
	if E != 0 {
		goto s
	}
	F = 1
t:
	if F != 0 {
		goto u
	}
v:
	au = m.G1
	if au == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = S
	f = X
	g = T
	x = U
	q = V
	r = W
	goto g
e:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = L
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 24
	m.StepsLeft = b
	return
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = ae
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = base.B2i32(y == 0)
	if y == 0 {
		goto a
	}
	t = ag
	goto k
l:
	m.StepsLeft = b - 1
	ai = Fn3216(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		H = f
		I = t
		J = q
		K = r
		L = 0
		goto e
	}
	j = ai
	goto m
n:
	k = f
	n = t
	o = r
	E = e
	goto r
c:
	C = 81
	if u&4194304 != 0 {
		v = C
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao == 176 {
		v = C
		goto d
	}
	goto b
p:
	am = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = am + 8
	goto q
s:
	F = ak
	goto t
u:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	goto v
x:
	m.StepsLeft = b - 1
	ar = Fn2482(m, k, o, j, g, 0)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		H = k
		I = n
		J = j
		K = o
		L = G
		goto e
	}
	goto y
z:
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = n + 1
	av = *(*int32)(unsafe.Add(a, uint32(k)+104))
	c = av + n*20
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(p)
	goto a
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, f, i, c int32
	var W, X, Y, aY, aZ, a0, a1, a2, a3, a4, G, a5, d, a6, u, a7 int32
	var v, a8, Z, w, a9, H, k, aa, ab, ac, ad, I, ae, af, ag, J int32
	var ah, ai, ba, p, aj, x, bb, g, bc, y, bd, z, be, ak, A, bf int32
	var K, l, al, am, an, ao, L, ap, aq, ar, N, as, at, bg, q, au int32
	var O, bh, B, bi, C, bj, av, D, bk, P, n, aw, ax, ay, az, Q int32
	var aA, aB, aC, R, aD, aE, bl, r, aF, S, s, T, E, bm, aG, bn int32
	var aH, bo, bp, U, bq, e, br, bs, bt, bu, bv, bw, aI, bx, aJ, V int32
	var by, F, bz, bA, bB, aK, aL, bC, bD, bE, bF, bG, bH, j, bI, bJ int32
	var bK int32
	var bL, aM, o, bM int64
	t = 0
	aN = m.G1
	if aN == 2 {
		goto k
	}
	f = l0
	i = l1
	c = l2
	W = t
	X = t
	aM = 0
	Y = t
l:
	aY = m.G1
	if aY == 2 {
		goto m
	}
	G = t
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	s = W
	T = X
	o = aM
	E = Y
p:
	bm = m.G1
	if s != 0 {
		goto q
	}
	aG = 1
r:
	if aG != 0 {
		goto s
	}
	e = s
t:
	br = m.G1
	if br == 0 {
		goto u
	}
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(G == 1) != 0 {
		goto w
	}
	aJ = e
x:
	V = aJ
y:
	by = m.G1
	if by|V == 0 {
		goto h
	}
	F = V
i:
	bz = m.G1
	if bz == 0 {
		goto z
	}
h:
	m.StepsLeft = b
	return
k:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aS
	i = aX
	c = aT
	W = aU
	X = aV
	aM = bL
	Y = aW
	goto l
j:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aL
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
	m.StepsLeft = b
	return
m:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	G = a4
	goto n
o:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto A
	}
	x = 1
B:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if bb&4 != 0 {
		goto C
	}
	O = x
D:
	if c != 0 {
		goto E
	}
	S = 1
F:
	s = d
	T = O
	o = base.I64_extend_i32_u(O) + base.I64_extend_i32_u(S)
	E = S
	goto p
A:
	if d&3 == 0 {
		k = d
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 == 0 {
		goto G
	}
	u = d + 1
	if u&3 == 0 {
		k = u
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a7 == 0 {
		p = u
		goto b
	}
	v = d + 2
	if v&3 == 0 {
		k = v
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a8 == 0 {
		p = v
		goto b
	}
	Z = 3
	w = d + Z
	if w&Z == 0 {
		k = w
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a9 == 0 {
		p = w
		goto b
	}
	H = d + 4
	if H&3 != 0 {
		p = H
		goto b
	}
	k = H
a:
	aa = k - 5
	ab = k - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	I = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = I
		goto H
	}
	ag = ad
	J = I
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ba != 0 {
		ag = ai
		J = J + ah
		goto I
	}
	p = ai
b:
	aj = p - d
J:
	x = aj&1073741823 + 1
	goto B
G:
	aj = 0
	goto J
C:
	g = d + x
	if g&3 == 0 {
		l = g
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bc == 0 {
		goto K
	}
	y = g + 1
	if y&3 == 0 {
		l = y
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bd == 0 {
		q = y
		goto d
	}
	z = g + 2
	if z&3 == 0 {
		l = z
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if be == 0 {
		q = z
		goto d
	}
	ak = 3
	A = g + ak
	if A&ak == 0 {
		l = A
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bf == 0 {
		q = A
		goto d
	}
	K = g + 4
	if K&3 != 0 {
		q = K
		goto d
	}
	l = K
c:
	al = l - 5
	am = l - 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	L = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = L
		goto L
	}
	ar = ao
	N = L
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bg != 0 {
		ar = at
		N = N + as
		goto M
	}
	q = at
d:
	au = q - g
N:
	O = x + au&1073741823 + 1
	goto D
K:
	au = 0
	goto N
E:
	if c&3 == 0 {
		n = c
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bh == 0 {
		goto O
	}
	B = c + 1
	if B&3 == 0 {
		n = B
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bi == 0 {
		r = B
		goto f
	}
	C = c + 2
	if C&3 == 0 {
		n = C
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bj == 0 {
		r = C
		goto f
	}
	av = 3
	D = c + av
	if D&av == 0 {
		n = D
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bk == 0 {
		r = D
		goto f
	}
	P = c + 4
	if P&3 != 0 {
		r = P
		goto f
	}
	n = P
e:
	aw = n - 5
	ax = n - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	az = aw + ay
	Q = ax + ay
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = -2139062144
	if (16843008-aA|aA)&aB == aB {
		aw = az
		ax = Q
		goto P
	}
	aC = az
	R = Q
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bl != 0 {
		aC = aE
		R = R + aD
		goto Q
	}
	r = aE
f:
	aF = r - c
R:
	S = aF&1073741823 + 1
	goto F
O:
	aF = 0
	goto R
q:
	aG = bm
	goto r
s:
	bn = m.G1
	aH = 0
	if base.B2i32(bn == aH)|base.B2i32(G == aH) != 0 {
		goto S
	}
	U = s
T:
	bq = m.G1
	if bq == 0 {
		V = U
		goto y
	}
	e = U
	goto t
S:
	m.StepsLeft = b - 1
	bo = Fn2267(m, f, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aK = s
		aL = 0
		goto j
	}
	U = bo
	goto T
u:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(bs) <= uint32(e) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(bt) <= uint32(e) {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(e) < uint32(bu) {
		goto g
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint64(o) <= uint64(bM) {
		F = e
		goto i
	}
g:
	goto v
U:
	if 129 <= uint64(o) {
		goto g
	}
	F = e
	goto i
w:
	m.StepsLeft = b - 1
	bw = Fn2268(m, f, e, o)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bx = m.G1
	if bx == aI {
		aK = e
		aL = aI
		goto j
	}
	aJ = bw
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if E != 0 {
		goto V
	}
W:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	bB = bA | 512
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(bB)
	goto h
V:
	base.MemoryCopy(m, F+T, c, E)
	goto W
}
func Fn3165(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, A, B, C, D, E, g, F, G, H, I, b, e, r, s, J int32
	var K, L, N, O, P, Q, h, R, t, S, c, u, l, T, U, V int32
	var W, X, Y, Z, aa, v, ab, ac, ad, ae, i, af, ag, j, ah, ai int32
	var w, aj, n, ak, al, am, an, ao, x, y, z, ap, aq, o, ar, as int32
	var at, au, av, p, q, aw, ax, ay, az, aA, aB, k, aC, aD, aE int32
	_, _ = al, an
	f = 0
	A = m.G1
	if A == 2 {
		goto d
	}
	b = l0
	e = l1
	r = f
	s = f
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	h = f
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	c = r
	u = f
	l = s
i:
	T = m.G1
	if T == 0 {
		goto j
	}
k:
	aa = m.G1
	v = 0
	if base.B2i32(aa == v)|base.B2i32(h == v) != 0 {
		goto l
	}
m:
	ac = m.G1
	if ac == 0 {
		goto a
	}
c:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	i = b
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	j = i
q:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	n = j
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	y = n
u:
	z = y
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	o = z
x:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
a:
	at = m.G1
	if at == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = F
	e = G
	r = H
	s = I
	goto e
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = d
	return 0
f:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	h = Q
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(e)+44))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	c = t
	u = base.B2i32(b == 0)
	l = S
	goto i
j:
	if u != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(U) <= uint32(c) {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(V) <= uint32(c) {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(c) < uint32(X)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
		goto a
	}
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Z == 0 {
		goto c
	}
	goto k
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c
	goto a
l:
	m.StepsLeft = d - 1
	Fn2242(m, b, c)
	a = m.M
	d = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		p = b
		q = 0
		goto b
	}
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	i = base.B2i32(ae == 0)
	goto o
p:
	if i != 0 {
		z = i
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	j = ag
	goto q
r:
	m.StepsLeft = d - 1
	ai = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	w = 1
	aj = m.G1
	if aj == w {
		p = j
		q = w
		goto b
	}
	n = ai
	goto s
t:
	al = 28480488
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = am - n
	an = 28480524
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	x = ao - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = x
	y = x
	goto u
w:
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	o = aq
	goto x
y:
	m.StepsLeft = d - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = o
		q = 2
		goto b
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	av = au & 65531
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(av)
	m.StepsLeft = d
	return l
}
func Fn3222(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, Q, R, S, T, U, g, V, W, X, Y, b, d, B, C, Z int32
	var aa, ab, ac, ad, ae, af, h, ag, D, ah, i, e, ai, E, aj, F int32
	var r, G, ak, al, s, am, j, an, ao, k, H, f, I, ap, aq, ar int32
	var l, as, at, au, J, n, av, K, aw, t, ax, ay, L, az, o, N int32
	var O, aA, u, aB, aC, P, aD, v, aE, aF, w, x, y, z, A, aG int32
	var aH, aI, aJ, aK, aL, p, aM, aN, aO int32
	q = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	b = l0
	d = l1
	B = q
	C = q
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = q
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	i = B
	e = C
h:
	ai = m.G1
	if e != 0 {
		goto i
	}
	E = 1
j:
	if E != 0 {
		goto k
	}
	j = i
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	H = e
n:
	f = j
	I = H
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	l = I
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	n = f
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	t = n
v:
	ax = m.G1
	ay = m.G1
	if ay != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = L
	N = base.B2i32(L < az)
x:
	if N != 0 {
		goto y
	}
	O = 1
z:
	if O != 0 {
		goto A
	}
	v = b
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = V
	d = Y
	B = W
	C = X
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = A
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	m.StepsLeft = c
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = af
	goto f
g:
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = D
	e = base.B2i32(D < ah)
	goto h
i:
	E = ai
	goto j
k:
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(h == F) != 0 {
		goto D
	}
	s = i
E:
	am = m.G1
	if am == 0 {
		f = s
		I = e
		goto o
	}
	j = s
	goto l
D:
	r = 0
	G = 1
	m.StepsLeft = c - 1
	ak = Fn2482(m, b, 118, r, G, r)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == G {
		x = d
		y = i
		z = e
		A = r
		goto a
	}
	s = ak
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = ao + j*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = 118
	H = k
	goto n
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+83)))
	l = ar
	goto q
r:
	if l != 0 {
		t = f
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f < 0 {
		goto F
	}
	J = f
G:
	n = at + J*20
	goto s
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = au - 1
	goto G
t:
	m.StepsLeft = c - 1
	Fn2470(m, b, n, d, 0)
	a = m.M
	c = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		x = d
		y = n
		z = l
		A = K
		goto a
	}
	goto u
w:
	o = d
	N = t
	goto x
y:
	O = ax
	goto z
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	P = b
I:
	aD = m.G1
	if aD == 0 {
		goto J
	}
	v = P
	goto B
H:
	u = 1
	m.StepsLeft = c - 1
	aB = Fn2482(m, b, 85, u, u, 0)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == u {
		x = o
		y = t
		z = l
		A = 2
		goto a
	}
	P = aB
	goto I
J:
	m.StepsLeft = c
	return
C:
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = o + 1
	aF = *(*int32)(unsafe.Add(a, uint32(v)+104))
	w = aF + o*20
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967381
	goto b
}
func Fn3240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, d, Q, R, S, T, U, V, W, X, Y int32
	var k, l, n, h, u, v, w, x, y, Z, aa, ab, ac, ad, ae, af int32
	var z, ag, ah, A, o, c, ai, B, p, q, r, e, C, aj, ak, i int32
	var al, j, D, am, an, E, F, ao, ap, G, s, aq, H, I, ar, t int32
	var as, J, at, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	g = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	k = l0
	l = l1
	n = l2
	h = l3
	u = g
	v = g
	w = g
	x = g
	y = g
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	z = g
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	o = u
	c = v
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	p = w
	q = x
	r = y
j:
	e = l
	C = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto l
	}
	i = C
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	s = i
o:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(z == H) != 0 {
		goto p
	}
q:
	t = s
a:
	as = m.G1
	if as == 0 {
		goto r
	}
b:
	at = m.G1
	if at == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 36
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = Q
	l = Y
	n = R
	h = S
	u = T
	v = U
	w = V
	x = W
	y = X
	goto d
u:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 36
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = af
	goto f
g:
	ah = m.G0
	A = ah - 32
	m.G0 = A
	o = base.B2i32(l == 0)
	c = A
	goto h
i:
	if o != 0 {
		goto b
	}
	if h != 0 {
		goto v
	}
	B = 3934208
w:
	p = B
	q = c + 16
	r = c + 20
	goto j
v:
	B = -1
	goto w
l:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = base.B2i32(ak == 0)
	goto m
n:
	if i != 0 {
		t = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&262144 != 0 {
		goto x
	}
	D = 1
y:
	if D == 0 {
		t = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if am == 0 {
		goto z
	}
	F = 25172596
A:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	*(*int32)(unsafe.Add(a, uint32(r))) = j&p ^ 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	G = *(*int32)(unsafe.Add(a, uint32(j&3<<2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	s = G
	goto o
x:
	D = h
	goto y
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an != 0 {
		goto B
	}
	E = 25209206
C:
	F = E
	goto A
B:
	E = 25300753
	goto C
p:
	I = 1
	m.StepsLeft = b - 1
	Fn3230(m, k, I, 25245469, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == I {
		goto u
	}
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		e = J
		C = t
		goto k
	}
	goto b
s:
	m.G0 = c + 32
	goto t
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, g, c int32
	var h, q, z, i, K, au, av, aw, ax, ay, az, aA, r, aB, L, aC int32
	var N, j, aD, aE, s, aF, O, aG, aH, A, aI, P, e, aJ, B, aK int32
	var Q, k, t, l, aL, R, aM, S, aN, T, aO, U, aP, u, aQ, aR int32
	var v, V, C, D, w, W, aS, aT, x, aU, aV, aW, aX, X, Y, aY int32
	var aZ, a0, Z, a1, a2, n, a3, aa, ab, E, o, ac, a4, a5, ad, a6 int32
	var ae, a7, a8, p, a9, af, ag, F, G, H, I, J, ba, bb, bc, bd int32
	var be, bf, f, bg, bh, bi int32
	var ah, bj, bk int64
	y = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	g = l0
	c = l1
	h = l2
	q = l3
	z = l4
	i = l5
	K = y
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	r = y
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	N = y
	j = K
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	s = q
k:
	aF = m.G1
	O = 0
	if base.B2i32(aF == O)|base.B2i32(r == O) != 0 {
		goto l
	}
	A = i
m:
	aI = m.G1
	if aI == 0 {
		x = A
		goto b
	}
	P = s
	e = A
n:
	aJ = m.G1
	if aJ == 0 {
		goto o
	}
	k = g
	t = P
	l = j
p:
	aL = m.G1
	if t != 0 {
		goto q
	}
	R = 1
r:
	if R != 0 {
		goto s
	}
	u = k
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	C = u
	D = t
	w = e
	W = l
v:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(r == 2) != 0 {
		goto w
	}
x:
	x = w
b:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = an
	c = ao
	h = ap
	q = aq
	z = ar
	i = as
	K = at
	goto e
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = J
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 28
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	r = aA
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = aC - 45
	j = L
	goto i
j:
	switch N {
	case 0, 9:
	default:
		C = g
		D = q
		w = i
		W = j
		goto v
	case 6:
		P = q
		e = i
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = aE
	goto k
l:
	m.StepsLeft = b - 1
	aG = Fn3216(m, g, s, i)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		F = g
		G = s
		H = i
		I = j
		J = 0
		goto c
	}
	A = aG
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+108))
	k = B
	t = base.B2i32(Q < aK)
	l = Q
	goto p
q:
	R = aL
	goto r
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
	U = k
A:
	aP = m.G1
	if aP == 0 {
		x = e
		goto b
	}
	u = U
	goto t
z:
	S = 0
	m.StepsLeft = b - 1
	aN = Fn2482(m, k, 76, S, e, S)
	a = m.M
	b = m.StepsLeft
	T = 1
	aO = m.G1
	if aO == T {
		F = k
		G = t
		H = e
		I = l
		J = T
		goto c
	}
	U = aN
	goto A
u:
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = l + 1
	aR = *(*int32)(unsafe.Add(a, uint32(u)+104))
	v = aR + l*20
	V = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(v))) = 76
	x = e
	goto b
w:
	m.StepsLeft = b - 1
	Fn3435(m, C, c, h, D, z, w)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = C
		G = D
		H = w
		I = W
		J = 2
		goto c
	}
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+42)))
	if aW&32 != 0 {
		goto B
	}
C:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if X&4 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y != 0 {
		goto D
	}
E:
	ah = *(*int64)(unsafe.Add(a, uint32(h)+96))
	bj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if ah&bj != 0 {
		goto a
	}
	a0 = X | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(a0)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z < 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	n = a2 + Z*48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	aa = a3 - 1
	*(*uint8)(unsafe.Add(a, uint32(n)+14)) = uint8(aa)
	if aa&255 != 0 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n)+10)))
	if ab&4 != 0 {
		goto a
	}
	E = ab
	o = n
	ac = n + 10
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y != 0 {
		goto G
	}
H:
	bk = *(*int64)(unsafe.Add(a, uint32(o)+40))
	if bk&ah != 0 {
		goto a
	}
	if E&1024 != 0 {
		goto I
	}
	ad = 4
J:
	a6 = ad | E
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(a6)
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ae < 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	p = a8 + ae*48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+14)))
	af = a9 - 1
	*(*uint8)(unsafe.Add(a, uint32(p)+14)) = uint8(af)
	if af&255 != 0 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(p)+10)))
	if ag&4 == 0 {
		E = ag
		o = p
		ac = p + 10
		goto F
	}
a:
	m.StepsLeft = b
	return x
B:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if aX&8 != 0 {
		goto a
	}
	goto C
D:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if aZ&1 == 0 {
		goto a
	}
	goto E
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if a5&1 == 0 {
		goto a
	}
	goto H
I:
	ad = 512
	goto J
}
func Fn3482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, V, W, X, Y, Z, e, aa, ab, ac, ad, ae, af, j, h, k int32
	var C, D, E, ag, ah, ai, aj, ak, al, am, l, an, ao, F, b, s int32
	var ap, t, G, H, aq, ar, f, n, I, J, as, at, au, av, K, L int32
	var aw, ax, N, i, ay, O, az, aA, o, aB, P, aC, aD, aE, aF, aG int32
	var p, aH, aI, aJ, aK, u, v, q, Q, aL, aM, aN, aO, aP, aQ, aR int32
	var R, aS, aT, w, x, aU, S, aV, aW, aX, aY, aZ, a0, a1, a2, r int32
	var a3, a4, a5, T, a6, a7, y, a8, U, a9, ba, z, A, B, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj int32
	d = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	j = l0
	h = l1
	k = l2
	C = d
	D = d
	E = d
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	l = d
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	b = C
	s = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	f = s
	n = E
	I = d
	J = d
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(l == K) != 0 {
		goto n
	}
	N = f
o:
	i = N
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	o = h
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 != 0 {
		goto u
	}
	y = b + 12
v:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
a:
	ba = m.G1
	if ba == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aa
	h = af
	k = ab
	C = ac
	D = ad
	E = ae
	goto e
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = B
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 24
	m.StepsLeft = c
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	l = am
	goto g
h:
	ao = m.G0
	F = ao - 48
	m.G0 = F
	b = F
	s = base.B2i32(h <= 0)
	goto i
j:
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	H = 514
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	f = t
	n = ar
	I = G
	J = base.B2i32(G&H != H)
	goto k
l:
	if J != 0 {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if at == 1 {
		au = *(*int32)(unsafe.Add(a, uint32(f)+8))
		i = au
		goto p
	}
z:
	if I&1 != 0 {
		goto a
	}
	goto m
n:
	L = 1
	m.StepsLeft = c - 1
	aw = Fn2260(m, f, L)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == L {
		z = h
		A = f
		B = 0
		goto b
	}
	N = aw
	goto o
q:
	if i == 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	az = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	aA = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	o = b + 12
	goto r
s:
	P = 0
	aC = m.G1
	if aC == 2 {
		goto A
	}
	u = o
	v = i
	q = b
	Q = P
B:
	aL = m.G1
	if aL == 2 {
		goto C
	}
	R = P
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	x = Q
F:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(R == S) != 0 {
		goto G
	}
H:
	aW = m.G1
	if aW == 0 {
		goto I
	}
c:
	T = 1
	a6 = m.G1
	if a6 == T {
		z = o
		A = i
		B = T
		goto b
	}
	goto t
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	u = aH
	v = aI
	q = aJ
	Q = aK
	goto B
J:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	goto c
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	R = aR
	goto D
E:
	aT = m.G0
	w = aT - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	x = w
	goto F
G:
	m.StepsLeft = c - 1
	Fn2256(m, u, v, q)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto J
	}
	goto H
I:
	m.G0 = x + 16
	goto c
u:
	y = o
	goto v
w:
	U = 1
	m.StepsLeft = c - 1
	Fn2414(m, j, y, U)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == U {
		z = y
		A = i
		B = 2
		goto b
	}
	goto a
x:
	m.G0 = b + 48
	goto y
}
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, h int32
	var d, u, l, v, D, E, w, ap, aq, ar, as, at, au, av, x, aw int32
	var ax, n, ay, o, az, F, p, aA, y, g, G, H, I, J, z, K int32
	var L, N, A, O, P, aB, i, Q, aC, q, j, aD, R, aE, S, aF int32
	var aG, r, aH, B, aI, T, s, aJ, aK, U, aL, c, aM, V, W, X int32
	var aN, Y, Z, aa, aO, aP, aQ, aR, aS, aT, f, aU, aV, aW int32
	var aX, C, t, aY, ab int64
	k = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	h = l0
	d = l1
	u = l2
	l = l3
	v = l4
	D = k
	E = k
	C = 0
	w = k
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	x = k
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	q = D
	j = E
j:
	aD = m.G1
	if j != 0 {
		goto k
	}
	R = 1
l:
	if R == 0 {
		B = j
		goto c
	}
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(x == S) != 0 {
		goto m
	}
	r = j
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	B = r
c:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	t = C
	s = w
q:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
	c = q
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 40
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int64)(unsafe.Add(a, uint32(e)+28))
	an = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ah
	d = ao
	u = ai
	l = aj
	v = ak
	D = al
	E = am
	C = aX
	w = an
	goto f
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 40
	m.StepsLeft = b
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	x = av
	goto h
i:
	if d&3 == 0 {
		g = d
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax == 0 {
		goto u
	}
	n = d + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ay == 0 {
		i = n
		goto b
	}
	o = d + 2
	if o&3 == 0 {
		g = o
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az == 0 {
		i = o
		goto b
	}
	F = 3
	p = d + F
	if p&F == 0 {
		g = p
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		i = p
		goto b
	}
	y = d + 4
	if y&3 != 0 {
		i = y
		goto b
	}
	g = y
a:
	G = g - 5
	H = g - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	z = H + I
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = z
		goto v
	}
	N = J
	A = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aB != 0 {
		N = P
		A = A + O
		goto w
	}
	i = P
b:
	Q = i - d
x:
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	q = Q
	j = aC
	goto j
u:
	Q = 0
	goto x
k:
	R = aD
	goto l
m:
	m.StepsLeft = b - 1
	aF = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Y = j
		ab = C
		Z = w
		aa = 0
		goto d
	}
	r = aF
	goto n
o:
	if r == 0 {
		B = r
		goto c
	}
	m.StepsLeft = b
	return 7
p:
	T = q + 1
	t = base.I64_extend_i32_u(T) + 48
	s = T
	goto q
r:
	m.StepsLeft = b - 1
	aK = Fn2251(m, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		Y = B
		ab = t
		Z = s
		aa = U
		goto d
	}
	c = aK
	goto s
t:
	if c == 0 {
		goto y
	}
	V = base.I32_wrap_i64(t)
	if V != 0 {
		goto z
	}
A:
	W = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if s != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	X = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	if X == 0 {
		goto D
	}
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	aY = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1543
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1541
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1542
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b
	return 7
z:
	base.MemoryFill(m, c, int32(0), V)
	goto A
B:
	base.MemoryCopy(m, W, d, s)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	goto E
}
func Fn3694(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, V, W, X, Y, Z, i, aa, ab, ac, d, z, A, ad, ae, af int32
	var ag, ah, ai, aj, j, ak, al, B, C, D, e, E, am, F, an, ao int32
	var G, o, H, I, p, ap, aq, ar, g, q, f, as, J, at, K, au int32
	var av, k, aw, L, ax, N, r, ay, s, c, az, O, aA, aB, aC, h int32
	var aD, aE, aF, aG, aH, t, aI, P, Q, R, S, aJ, T, u, aK, aL int32
	var aM, v, w, x, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	var aW, U, aX, y int64
	n = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	d = l0
	z = n
	A = n
	U = 0
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	j = n
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	g = d
	q = z
	f = A
	y = U
i:
	as = m.G1
	if g != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	L = g
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	s = L
	c = q
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	h = s
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	t = h
w:
	aI = m.G1
	if aI != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if P != 0 {
		goto y
	}
	Q = t
z:
	R = Q
A:
	S = R
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
D:
	u = S
b:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int64)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aa
	z = ac
	A = ab
	U = aW
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = y
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = aj
	goto g
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = *(*int32)(unsafe.Add(a, uint32(al)+52))
	C = 0
	D = base.B2i32(B == C)
	if D == C {
		goto F
	}
	I = D
G:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	aX = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = base.B2i32(ar == 0)
	q = I
	f = p
	y = aX
	goto i
F:
	e = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = base.B2i32(E != 1)
	if E != 1 {
		o = am
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	an = base.B2i32(F != d)
	if F != d {
		o = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+60))
	G = ao | 32
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = G
	o = G
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H != 0 {
		e = H
		goto H
	}
	I = o
	goto G
j:
	J = as
	goto k
l:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(j == K) != 0 {
		goto I
	}
	k = g
J:
	aw = m.G1
	if aw == 0 {
		goto K
	}
L:
	L = k
	goto m
I:
	m.StepsLeft = b - 1
	au = Fn3708(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = g
		w = q
		x = 0
		goto a
	}
	k = au
	goto J
K:
	if k != 0 {
		u = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto L
n:
	N = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if ay != 0 {
		u = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = 1
	s = N
	c = r
	goto o
p:
	m.StepsLeft = b - 1
	Fn3696(m, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aA = m.G1
	if aA == O {
		v = s
		w = c
		x = O
		goto a
	}
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = aC
	goto s
t:
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = aE
	goto B
v:
	m.StepsLeft = b - 1
	aG = Fn2489(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		v = h
		w = c
		x = 2
		goto a
	}
	t = aG
	goto w
x:
	R = t
	goto A
y:
	Q = P
	goto z
C:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	goto D
E:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = y
	m.StepsLeft = b
	return u
}
func Fn3802(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, I, J, K, L, d, N, O, P, Q, g, c, s, t, R int32
	var S, T, U, V, W, X, n, Y, Z, aa, u, v, w, ab, x, o int32
	var h, ac, p, y, ad, ae, e, i, af, z, ag, A, ah, ai, q, aj int32
	var B, C, ak, al, D, am, r, an, ao, ap, E, F, aq, ar, as, at int32
	var au, av, f, aw, ax, ay int32
	var az, G, j, k int64
	l = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	g = l0
	c = l1
	s = l
	t = l
	G = 0
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	n = l
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	o = s
	h = t
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	e = o
	i = h
	k = G
k:
	af = m.G1
	if e != 0 {
		goto l
	}
	z = 1
m:
	if z != 0 {
		goto n
	}
	C = e
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	r = i
q:
	an = m.G1
	if an == 0 {
		goto r
	}
b:
	ao = m.G1
	if ao == 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int64)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = N
	c = Q
	s = O
	t = P
	G = az
	goto e
c:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 24
	m.StepsLeft = b
	return
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if v == 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if w == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab == 0 {
		goto x
	}
	if v == 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(u)+16))
	o = base.B2i32(100 < x)
	h = x
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1569
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1570
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1571
	m.StepsLeft = b
	return
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1572
	m.StepsLeft = b
	return
j:
	if o != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1573
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(h) <= uint32(p) {
		goto a
	}
	if p != 0 {
		goto z
	}
	y = 64
A:
	j = base.I64_extend_i32_s(y)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(j) < uint64(base.I64_extend_i32_u(h)) {
		j = j << 1
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, _consts[24]))
	e = ae
	i = ad
	k = j
	goto k
z:
	y = p
	goto A
l:
	z = af
	goto m
n:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(n == A) != 0 {
		goto C
	}
	q = e
D:
	aj = m.G1
	if q != 0 {
		goto E
	}
	B = 1
F:
	if B == 0 {
		goto b
	}
	C = q
	goto o
C:
	m.StepsLeft = b - 1
	ah = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		E = e
		F = 0
		goto c
	}
	q = ah
	goto D
E:
	B = aj
	goto F
p:
	m.StepsLeft = b - 1
	al = Fn2254(m, i, k)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		E = C
		F = D
		goto c
	}
	r = al
	goto q
r:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(k)
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1574
	goto a
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	p := m.StepsLeft
	a := m.M
	var aU, k, aV, aW, aX, Q, R, b, S, aY, aZ, d, A, T, U, V int32
	var B, W, l, X, q, Y, C, Z, aa, D, r, ab, ac, ad, ae, af int32
	var ag, a0, ah, e, s, E, ai, F, aj, ak, al, f, g, G, am, an int32
	var ao, H, ap, n, aq, t, ar, I, as, at, J, u, au, av, aw, ax int32
	var ay, az, a1, aA, h, a2, v, c, a3, aB, K, aC, aD, aE, i, L int32
	var aF, aG, aH, N, aI, o, aJ, w, aK, O, aL, aM, P, x, aN, aO int32
	var aP, aQ, aR, aS, a4, aT, j, a5, y, z, a6 int32
	aU = m.G0
	k = aU - 16
	m.G0 = k
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	if aX != 2 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a3) <= uint32(c) {
		goto i
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	K = aB & 255
	if 0 <= aB {
		y = K
		z = 1
		goto d
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aD = aC & 255
	if 0 <= aC {
		goto j
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aE {
		goto k
	}
	i = k + 8
	L = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= L {
		goto l
	}
	aF = 255
	aG = L & aF
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	N = aH & aF
	if 0 <= aH {
		goto m
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (aI&127 | aG<<14) & 2080895
	if 0 <= aI {
		goto n
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	w = (N<<14 | aJ&127) & 2080895
	if 0 <= aJ {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	O = aK | o<<14
	aL = base.I32_extend8_s(aK)
	if 0 <= aL {
		goto p
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	P = aM&255 | w<<14
	x = w | o<<7
	if 0 <= aM {
		goto q
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aO = aN&255 | O<<14
	if 0 <= aN {
		goto r
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aR = aQ&255 | P<<14
	aS = aO & 2080895
	if 0 <= aQ {
		goto s
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aT = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aR<<8&532709120|(a4|aS<<(uint(aT)%32))) | base.I64_extend_i32_u(int32(uint32(aL)>>3)&aT|x<<4)<<32
	j = 9
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = a5 & 2147483647
	z = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + z
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + a6 - 2
e:
	m.G0 = k + 16
	m.StepsLeft = p
	return
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Q) < uint32(R) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
v:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = ai & 255
	if 0 <= ai {
		goto w
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	ak = aj & 255
	if 0 <= aj {
		goto x
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 0 <= al {
		goto y
	}
	f = b + 1
	g = k + 8
	G = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= G {
		goto z
	}
	am = 255
	an = G & am
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	H = ao & am
	if 0 <= ao {
		goto A
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	n = (ap&127 | an<<14) & 2080895
	if 0 <= ap {
		goto B
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	t = (H<<14 | aq&127) & 2080895
	if 0 <= aq {
		goto C
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	I = ar | n<<14
	as = base.I32_extend8_s(ar)
	if 0 <= as {
		goto D
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	J = at&255 | t<<14
	u = t | n<<7
	if 0 <= at {
		goto E
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	av = au&255 | I<<14
	if 0 <= au {
		goto F
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ay = ax&255 | J<<14
	az = av & 2080895
	if 0 <= ax {
		goto G
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aA = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay<<8&532709120|(a1|az<<(uint(aA)%32))) | base.I64_extend_i32_u(int32(uint32(as)>>3)&aA|u<<4)<<32
	h = 9
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2 & 2147483647
	v = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + v + 1
	goto e
t:
	b = Q
H:
	p--
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if S == 1 {
		goto v
	}
	if 0 <= S {
		s = 1
		goto g
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= aY {
		s = 2
		goto g
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= aZ {
		s = 3
		goto g
	}
	d = k + 8
	A = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= A {
		goto I
	}
	T = 255
	U = A & T
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	B = V & T
	if 0 <= V {
		goto J
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	l = (W&127 | U<<14) & 2080895
	if 0 <= W {
		goto K
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	q = (B<<14 | X&127) & 2080895
	if 0 <= X {
		goto L
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	C = Y | l<<14
	Z = base.I32_extend8_s(Y)
	if 0 <= Z {
		goto M
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	D = aa&255 | q<<14
	r = q | l<<7
	if 0 <= aa {
		goto N
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ac = ab&255 | C<<14
	if 0 <= ab {
		goto O
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	af = ae&255 | D<<14
	ag = ac & 2080895
	if 0 <= ae {
		goto P
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ah = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af<<8&532709120|(a0|ag<<(uint(ah)%32))) | base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|r<<4)<<32
	e = 9
c:
	s = e
g:
	E = s + b
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	if uint32(E) < uint32(R) {
		b = E
		goto H
	}
	goto u
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A) & 255
	e = 1
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U<<7&16256 | B)
	e = 2
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(l | B<<7&16256)
	e = 3
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(q | l<<7)
	e = 4
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C|q<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	e = 5
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(D|C<<7&266354560) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	e = 6
	goto c
O:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ac&-266354561|D<<(uint(ad)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(r)>>11))<<32
	e = ad
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af&-266354561|ag<<7) | base.I64_extend_i32_u(int32(uint32(r)>>4))<<32
	e = 8
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	v = 1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F<<7&16256 | ak
	v = 2
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak<<7&16256 | F<<14&2080768 | al
	v = 3
	goto f
z:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(G) & 255
	h = 1
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(an<<7&16256 | H)
	h = 2
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(n | H<<7&16256)
	h = 3
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(t | n<<7)
	h = 4
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|t<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	h = 5
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|I<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	h = 6
	goto b
F:
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av&-266354561|J<<(uint(aw)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	h = aw
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay&-266354561|az<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	h = 8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
j:
	y = K<<7&16256 | aD
	z = 2
	goto d
k:
	y = aD<<7&16256 | K<<14&2080768 | aE
	z = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(L) & 255
	j = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aG<<7&16256 | N)
	j = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(o | N<<7&16256)
	j = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(w | o<<7)
	j = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O|w<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	j = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(P|O<<7&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	j = 6
	goto a
r:
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aO&-266354561|P<<(uint(aP)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>11))<<32
	j = aP
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aR&-266354561|aS<<7) | base.I64_extend_i32_u(int32(uint32(x)>>4))<<32
	j = 8
	goto a
}
func Fn4071(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, i, Q, s int32
	var t, u, v, aG, aH, aI, aJ, aK, aL, aM, w, aN, aO, R, x, S int32
	var aP, aQ, j, aR, aS, y, T, aT, U, aU, aV, k, V, W, X, aW int32
	var Y, Z, z, l, aX, aa, n, aY, aZ, a0, a1, a2, f, a3, a4, a5 int32
	var a6, a7, a8, o, A, B, C, D, ab, a9, ba, bb, bc, bd, be, bf int32
	var ac, bg, bh, E, bi, ad, bj, bk, ae, bl, bm, bn, bo, bp, bq, br int32
	var g, bs, bt, bu, af, bv, F, bw, c, ag, ah, bx, G, by, H, I int32
	var ai, aj, bz, p, J, ak, K, L, bA, bB, al, am, bC, N, q, bD int32
	var bE, an, bF, bG, O, bH, r, P, bI, ao, ap, aq, ar, as, at, au int32
	var bJ, bK, bL, bM, bN, bO, h, bP, bQ, bR int32
	_ = bE
	d = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	i = l0
	Q = d
	s = d
	t = d
	u = d
	v = d
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	w = d
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	j = Q
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	z = j
	l = s
k:
	aX = m.G1
	aa = 0
	if base.B2i32(aX == aa)|base.B2i32(w == aa) != 0 {
		goto l
	}
	F = i
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	c = F
	ag = z
	ah = l
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	I = ag
	ai = ah
	aj = t
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	p = u
	J = v
s:
	ak = I
	K = ai
	L = aj
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto u
	}
	N = ak
	q = K
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(w == 1) != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
a:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aA
	Q = aF
	s = aB
	t = aC
	u = aD
	v = aE
	goto e
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = au
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = at
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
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
	w = aM
	goto g
h:
	aO = m.G0
	R = 16
	x = aO - R
	m.G0 = x
	m.StepsLeft = b - 1
	S = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	aP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aQ = Fn10781(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + R
	j = base.B2i32(aQ != 0)
	goto i
j:
	if j != 0 {
		c = i
		ag = j
		ah = s
		goto o
	}
	aS = m.G0
	y = aS - 16
	m.G0 = y
	m.StepsLeft = b - 1
	T = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	aT = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn10805(m, aT)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto A
	}
	k = 0
B:
	m.G0 = y + 16
	V = 0
	W = base.B2i32(k&1 == V)
	if W == V {
		goto C
	}
	m.StepsLeft = b - 1
	aW = Fn9954(m, k)
	a = m.M
	b = m.StepsLeft
	Y = W
	Z = aW
D:
	z = Y
	l = Z
	goto k
A:
	aU = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	k = aV
	goto B
C:
	X = k << 8
	Y = X
	Z = X | 14
	goto D
l:
	n = 0
	aY = m.G1
	if aY == 2 {
		goto E
	}
	o = i
	A = l
	B = n
	C = n
	D = 1908
	ab = n
F:
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	ac = n
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = ab
J:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(ac == ad) != 0 {
		goto K
	}
	ae = o
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		ao = i
		ap = z
		aq = l
		ar = t
		as = u
		at = v
		au = 0
		goto b
	}
	F = af
	goto m
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o = a3
	A = a4
	B = a5
	C = a6
	D = a7
	ab = a8
	goto F
N:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	af = 0
	goto c
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = bf
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	bj = Fn4870(m, o, A, B, C, D, E)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto N
	}
	ae = bj
	goto L
M:
	af = ae
	goto c
n:
	m.StepsLeft = b
	return F
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&8192 != 0 {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = by
P:
	I = base.B2i32(H == 0)
	ai = H
	aj = G
	goto q
O:
	H = int32(uint32(G)>>15) & 127
	goto P
r:
	if I != 0 {
		goto a
	}
	p = c + 12
	J = c + 20
	goto s
u:
	if L&8192 != 0 {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	al = bB
R:
	am = K - 1
	bC = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	N = bC
	q = am
	goto v
Q:
	al = p
	goto R
w:
	m.StepsLeft = b - 1
	bE = Fn11033(m, N)
	a = m.M
	b = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		ao = c
		ap = N
		aq = q
		ar = L
		as = p
		at = J
		au = an
		goto b
	}
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&8192 != 0 {
		goto S
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	r = bH
T:
	if r < q {
		goto U
	}
	P = q
V:
	if P != 0 {
		ak = r
		K = P
		L = O
		goto t
	}
	goto a
S:
	r = int32(uint32(O)>>15) & 127
	goto T
U:
	P = r
	goto V
z:
	m.StepsLeft = b
	return c
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, L, g int32
	var n, N, af, o, p, aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, q int32
	var r, d, a1, ag, O, a2, a3, a4, a5, a6, ah, a7, a8, s, ai, a9 int32
	var ba, bb, bc, bd, be, bf, aj, bg, ak, e, al, bh, bi, bj, am, bk int32
	var bl, P, bm, an, bn, bo, bp, bq, br, bs, bt, ao, bu, bv, bw, ap int32
	var bx, aq, by, bz, t, bA, Q, bB, bC, bD, bE, bF, R, bG, bH, bI int32
	var u, ar, S, bJ, bK, bL, bM, bN, bO, bP, v, bQ, bR, as, i, bS int32
	var at, bT, bU, j, bV, w, bW, x, bX, bY, bZ, y, b0, au, b1, b2 int32
	var z, b3, b4, b5, T, b6, b7, b8, U, V, W, b9, ca, cb, cc, cd int32
	var ce, X, cf, cg, ch, av, ci, cj, Y, aw, ck, cl, ax, ay, cm, A int32
	var B, C, cn, co, cp, k, cq, cr, az, D, Z, aa, cs, ct, E, cu int32
	var aA, cv, cw, cx, cy, cz, aB, cA, cB, ab, aC, cC, cD, cE, cF, cG int32
	var cH, cI, aD, cJ, cK, ac, cL, ad, ae, cM, aE, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aF, cV, cW, cX, cY, cZ, F, c0, G, H, I, J, K int32
	var c1, c2, c3, c4, c5, c6, f, c7, c8, c9 int32
	l = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	L = l0
	g = l1
	n = l2
	N = l3
	af = l
	o = l
	p = l
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	h = l
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	r = L
	d = af
m:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(h == ag) != 0 {
		goto n
	}
	aq = r
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	t = aq
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	A = t
	B = o
	C = p
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	k = A
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	D = k
	Z = g
	aa = B
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	E = D
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	F = E
b:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 28
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = aL
	g = aR
	n = aM
	N = aN
	af = aO
	o = aP
	p = aQ
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = K
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 28
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	h = aY
	goto k
l:
	a0 = m.G0
	q = a0 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	r = q + 12
	d = q
	goto m
n:
	O = 0
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	s = r
	ai = O
G:
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	aj = O
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	e = ai
	al = O
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
M:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(aj == am) != 0 {
		goto N
	}
	P = e
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
Q:
	an = P
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		G = r
		H = g
		I = o
		J = p
		K = 0
		goto a
	}
	aq = ap
	goto o
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s = a7
	ai = a8
	goto G
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	ap = 0
	goto d
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aj = bf
	goto I
J:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	e = ak
	al = base.B2i32(ak == 0)
	goto K
L:
	if al != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi&31 == 5 {
		an = e
		goto R
	}
e:
	goto M
N:
	m.StepsLeft = b - 1
	bk = Fn7622(m, e, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto T
	}
	P = bk
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	goto Q
S:
	ap = an
	goto d
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = bz
	goto q
r:
	Q = 0
	bB = m.G1
	if bB == 2 {
		goto U
	}
	u = t
	ar = Q
	S = Q
V:
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	v = Q
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	i = ar
Z:
	bS = m.G1
	at = 0
	if base.B2i32(bS == at)|base.B2i32(v == at) != 0 {
		goto aa
	}
	j = u
ab:
	bV = m.G1
	if bV != 0 {
		goto ac
	}
	w = base.B2i32(j == -1)
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	y = j
af:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	z = y
f:
	b3 = m.G1
	if b3 == 0 {
		goto aj
	}
	T = z
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
g:
	av = 1
	ci = m.G1
	if ci == av {
		G = t
		H = g
		I = o
		J = p
		K = av
		goto a
	}
	goto s
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = bG
	ar = bI
	S = bH
	goto V
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = W
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto g
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	v = bP
	goto X
Y:
	bR = m.G0
	as = bR - 16
	m.G0 = as
	i = as
	goto Z
aa:
	m.StepsLeft = b - 1
	bT = Fn4561(m, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		U = u
		V = S
		W = 0
		goto c
	}
	j = bT
	goto ab
ac:
	w = S
	goto ad
ae:
	if w != 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[25]))
		y = bZ
		goto af
	}
	if 3 <= uint32(j) {
		goto ao
	}
ap:
	m.G0 = i + 16
	goto g
ao:
	m.StepsLeft = b - 1
	x = Fn4568(m, j)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bX != 1 {
		z = x
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn4558(m, x)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		z = x
		goto f
	}
	goto ap
ag:
	m.StepsLeft = b - 1
	Fn5036(m, y, 25186911, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	b1 = m.G1
	if b1 == au {
		U = y
		V = w
		W = au
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[26]))
	T = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25205852, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		U = T
		V = w
		W = 2
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = Y + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if ck&32 != 0 {
		goto aq
	}
	ax = aw
ar:
	if n != 0 {
		goto as
	}
	ay = d + 8
at:
	cm = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	A = cm
	B = ax
	C = ay
	goto u
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = cl
	goto ar
as:
	ay = 0
	goto at
v:
	m.StepsLeft = b - 1
	co = Fn4208(m, B, A, C, 0, g, 7)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		G = A
		H = g
		I = B
		J = C
		K = 2
		goto a
	}
	k = co
	goto w
x:
	cr = base.B2i32(k != 2)
	if k != 2 {
		goto au
	}
	az = 1
av:
	D = az
	Z = base.B2i32(n == 0)
	aa = cr
	goto y
au:
	az = k
	goto av
z:
	if Z != 0 {
		F = D
		goto b
	}
	if aa != 0 {
		F = D
		goto b
	}
	if N == 0 {
		F = 2
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = ct
	goto A
B:
	aA = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	ab = E
	aC = aA
ax:
	cC = m.G1
	if cC == 2 {
		goto ay
	}
	aD = aA
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	ad = ab
	ae = aC
aB:
	cM = m.G1
	aE = 0
	if base.B2i32(cM == aE)|base.B2i32(aD == aE) != 0 {
		goto aC
	}
aD:
	cO = m.G1
	if cO == 0 {
		goto aE
	}
aF:
	cY = m.G1
	if cY == 1 {
		G = E
		H = Z
		I = aa
		J = C
		K = 3
		goto a
	}
	goto C
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aB)))
	cB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ab = cA
	aC = cB
	goto ax
aG:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ad
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ae
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	goto aF
ay:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aD = cI
	goto az
aA:
	cK = m.G0
	ac = cK - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cL
	ae = ac
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25384882, ae)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
}
func Fn4498(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aa, ab, ac, ad, ae, C, af, ag, b, D, ah, ai, aj, ak, al int32
	var am, an, o, ao, p, ap, q, aq, E, ar, as, g, at, au, F, f int32
	var G, r, H, I, av, s, t, h, aw, J, ax, ay, i, az, u, K int32
	var aA, L, v, j, aB, d, e, aC, aD, aE, k, w, aF, aG, aH, aI int32
	var aJ, aK, N, aL, aM, l, x, aN, aO, aP, aQ, aR, aS, aT, aU, O int32
	var y, P, aV, aW, Q, aX, aY, aZ, a0, a1, a2, a3, R, a4, a5, a6 int32
	var S, T, a7, U, V, a8, W, X, Y, a9, ba, bb, bc, bd, be, Z int32
	var bf, bg, bh int32
	var z, A float64
	var n int64
	B = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	b = l0
	D = B
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	o = B
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	p = D
	A = float64(0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	q = p
	n = 0
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	g = q
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	h = g
q:
	aw = m.G1
	J = 0
	if base.B2i32(aw == J)|base.B2i32(o == J) != 0 {
		goto r
	}
	i = b
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	u = i
	K = h
u:
	aA = m.G1
	if aA != 0 {
		goto v
	}
	L = int32(uint32(u) >> 31)
w:
	v = K
	j = L
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	d = j
	e = v
a:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	k = d
	w = e
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	U = k
C:
	V = U
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = af
	D = ag
	goto g
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	m.StepsLeft = c
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto i
j:
	z = *(*float64)(unsafe.Add(a, uint32(b+12)))
	p = base.F64_ne(z, z)
	A = z
	goto k
l:
	if p != 0 {
		V = b
		goto D
	}
	q = base.B2i32(b == 0)
	n = base.I64_reinterpret_f64(A)
	goto m
n:
	if q != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = base.B2i32(E&31 != 4)
	if E&31 != 4 {
		goto b
	}
	as = base.B2i32(n < 0)
	if n < 0 {
		d = as
		e = ar
		goto a
	}
	m.StepsLeft = c
	return 1
b:
	g = b & 1
	goto o
p:
	if g != 0 {
		u = b
		K = g
		goto u
	}
	au = base.B2i32(b == 0)
	if b == 0 {
		t = au
		goto d
	}
	F = b & 2
	if F != 0 {
		t = F
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f&31 - 4 {
	case 0:
		goto F
	default:
		t = f
	case 6:
		goto G
	case 11:
		goto H
	}
d:
	h = t
	goto q
H:
	r = base.I32_wrap_i64(n)
	H = 0
	I = base.B2i32(r&1 == H)
	if I == H {
		goto I
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	s = base.B2i32(av&32 == 0)
J:
	if s != 0 {
		d = s
		e = I
		goto a
	}
	m.StepsLeft = c
	return 1
F:
	G = base.F64_lt(A, float64(0))
	if G != 0 {
		d = G
		e = f
		goto a
	}
	m.StepsLeft = c
	return 1
G:
	v = f
	j = base.B2i32(f&8192 == 0)
	goto x
I:
	s = int32(uint32(r) >> 31)
	goto J
r:
	m.StepsLeft = c - 1
	ax = Fn7384(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		W = b
		X = h
		Y = 0
		goto c
	}
	i = ax
	goto s
t:
	if i != 0 {
		d = i
		e = h
		goto a
	}
	m.StepsLeft = c
	return 1
v:
	L = u
	goto w
y:
	if j != 0 {
		d = j
		e = v
		goto a
	}
	m.StepsLeft = c
	return 1
z:
	aD = *(*int32)(unsafe.Add(a, _consts[27]))
	aE = *(*int32)(unsafe.Add(a, _consts[28]))
	k = aE
	w = aD
	goto A
B:
	aG = m.G1
	if aG == 2 {
		goto K
	}
	l = k
	x = w
L:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto M
	}
	O = 0
N:
	if base.B2i32(aN == 0)|base.B2i32(O == 0) != 0 {
		goto O
	}
	Q = l
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = 1
	a7 = m.G1
	if a7 == T {
		W = k
		X = w
		Y = T
		goto c
	}
	U = S
	goto C
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	aM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = aL
	x = aM
	goto L
R:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = y
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	S = 0
	goto e
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	O = aU
	goto N
O:
	y = 0
	P = 1
	m.StepsLeft = c - 1
	aV = Fn10711(m, l, x, y, P, y)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == P {
		goto R
	}
	Q = aV
	goto P
Q:
	S = Q
	goto e
E:
	m.StepsLeft = c
	return V
}
func Fn4567(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, L, N, O, P, Q, q, R, S, T, b, g, w, U, V, W int32
	var X, Y, Z, aa, r, ab, k, ac, ad, x, y, ae, s, af, l, ag int32
	var d, ah, t, ai, aj, z, ak, al, j, h, A, B, am, C, an, ao int32
	var n, ap, D, E, aq, ar, as, e, f, at, o, au, av, F, aw, u int32
	var ax, G, ay, az, H, p, aA, I, J, K, aB, aC, aD, aE, aF, aG int32
	var v, aH, aI, aJ int32
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	b = l0
	g = i
	w = i
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	r = i
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	k = base.B2i32(b == 0)
i:
	ac = m.G1
	ad = m.G1
	if ad != 0 {
		goto j
	}
	if k != 0 {
		e = g
		f = k
		goto a
	}
	x = b & 3
	if x != 0 {
		e = g
		f = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = base.B2i32(y&31 != 12)
	if y&31 != 12 {
		e = g
		f = ae
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = base.B2i32(s&-2 != 27746912)
	if s&-2 != 27746912 {
		e = g
		f = af
		goto a
	}
	l = b + 20
	if s&1 == 0 {
		goto k
	}
	d = l
l:
	if d != 0 {
		goto m
	}
	t = 0
n:
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	if t < ai {
		goto o
	}
	z = i
p:
	if z != d {
		e = d
		f = l
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+68)))
	al = *(*int32)(unsafe.Add(a, uint32(ak&16777215<<4)+uint32(_consts[29])))
	j = d
	h = l
	A = al
q:
	if A != 0 {
		goto r
	}
	B = 1
s:
	if B != 0 {
		goto t
	}
	E = j
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	e = E
	f = h
a:
	at = m.G1
	if at != 0 {
		goto w
	}
	o = 0
x:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	u = b
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	H = o
B:
	p = H
b:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = R
	g = T
	w = S
	goto e
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	m.StepsLeft = c
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	r = aa
	goto g
h:
	k = w
	goto i
j:
	j = g
	h = k
	A = i
	goto q
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ag
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(d+68)))
	t = ah & 16777215
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[11])))
	z = aj
	goto p
r:
	B = ac
	goto s
t:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(r == C) != 0 {
		goto D
	}
	n = j
E:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)&base.B2i32(n < D) != 0 {
		e = n
		f = h
		goto a
	}
	E = n
	goto u
D:
	m.StepsLeft = c - 1
	an = Fn4560(m, j)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		I = j
		J = h
		K = 0
		goto c
	}
	n = an
	goto E
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if ar&1 != 0 {
		p = h
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c
	return as
w:
	o = f
	goto x
y:
	m.StepsLeft = c - 1
	av = Fn4566(m, b)
	a = m.M
	c = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		I = e
		J = o
		K = F
		goto c
	}
	u = av
	goto z
A:
	if u < 0 {
		p = o
		goto b
	}
	G = u & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	if ay <= G {
		p = 0
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[11])))
	H = az
	goto B
C:
	m.StepsLeft = c
	return p
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aC, aD, aE, aF, aG, p, aH, aI, aJ, aK, aL, c, D, E, d int32
	var e, aM, aN, aO, aP, aQ, aR, aS, f, aT, ak, aU, aV, g, aW, h int32
	var aX, aY, al, am, V, i, j, aZ, F, W, X, a0, an, a1, a2, G int32
	var a3, ao, a4, H, I, a5, Y, a6, a7, a8, a9, ba, J, bb, bc, bd int32
	var be, q, r, ap, aq, bf, bg, bh, bi, bj, bk, bl, K, bm, bn, ar int32
	var bo, bp, L, k, bq, N, l, br, bs, bt, n, O, P, bu, s, bv int32
	var as, Q, bw, bx, Z, by, at, aa, bz, R, bA, bB, au, bC, av, aw int32
	var ab, bD, ac, S, ad, bE, bF, bG, ae, af, ag, ah, bH, bI, bJ, bK int32
	var bL, bM, T, bN, bO, bP, ax, bQ, ai, bR, o, t, u, v, bS, bT int32
	var bU, ay, az, aA, aB, bV, bW, aj, bX, bY, bZ, w, x, y, z, A int32
	var B, b0, b1, b2, b3, b4, b5, C, b6, b7, b8 int32
	U = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	c = l0
	D = l1
	E = l2
	d = U
	e = U
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = U
i:
	aT = m.G1
	ak = 0
	if base.B2i32(aT == ak)|base.B2i32(f == ak) != 0 {
		goto j
	}
	g = D
k:
	aW = m.G1
	if aW != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	V = h
	i = d
	j = e
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	X = V
q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	G = X
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	I = c
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	ai = I
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	o = ai
	t = G
	u = i
	v = j
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	ay = o
	az = t
	aA = u
	aB = v
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	aj = ay
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aH
	D = aL
	E = aI
	d = aJ
	e = aK
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = B
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = w
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto i
j:
	m.StepsLeft = b - 1
	aU = Fn5237(m, D, E)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		w = c
		x = D
		y = E
		z = d
		A = e
		B = 0
		goto a
	}
	g = aU
	goto k
l:
	h = E
	goto m
n:
	if h != 0 {
		o = c
		t = h
		u = d
		v = e
		goto b
	}
	if c&3 != 0 {
		o = c
		t = h
		u = d
		v = e
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		o = c
		t = h
		u = d
		v = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = al & -2
	V = am
	i = al
	j = am
	goto o
p:
	F = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 27746980 {
		G = F
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if W != 0 {
		F = W
		goto J
	}
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27746980)
	a = m.M
	b = m.StepsLeft
	an = 1
	a1 = m.G1
	if a1 == an {
		w = c
		x = g
		y = X
		z = i
		A = j
		B = an
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = c + 20
	if i&1 == 0 {
		goto K
	}
	H = ao
L:
	if H == 0 {
		ay = H
		az = G
		aA = i
		aB = j
		goto D
	}
	I = H
	goto w
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = a4
	goto L
x:
	Y = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	q = I
	r = g
	ap = Y
	aq = Y
N:
	bf = m.G1
	if bf == 2 {
		goto O
	}
	K = Y
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	L = ap
	k = aq
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	n = q
	O = r
	P = L
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	s = O
V:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(K == as) != 0 {
		goto W
	}
	Z = P
X:
	by = m.G1
	if by == 0 {
		aw = s
		ab = Z
		goto Y
	}
	at = s
	aa = Z
Z:
	bz = m.G1
	if bz != 0 {
		goto aa
	}
	R = k + 12
ab:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
	av = aa
ad:
	aw = R
	ab = av
Y:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
	ac = n
	S = aw
	ad = ab
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(K == 2) != 0 {
		goto af
	}
ag:
	bG = m.G1
	if bG == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		w = I
		x = g
		y = G
		z = i
		A = j
		B = 2
		goto a
	}
	ai = ax
	goto y
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	be = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = bb
	r = be
	ap = bc
	aq = bd
	goto N
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ae
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = k
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	ax = 0
	goto e
O:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto P
Q:
	bn = m.G0
	ar = bn - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bo = Fn11091(m)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	L = base.B2i32(bp == q)
	k = ar
	goto R
S:
	if L != 0 {
		ac = q
		S = r
		ad = L
		goto d
	}
	N = q
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[31]))))
		n = N
		O = base.B2i32(bt&7 != 2)
		P = l
		goto T
	}
	m.StepsLeft = b - 1
	br = Fn11091(m)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(br+24)))
	if l != bs {
		N = l
		goto ai
	}
	ac = l
	S = r
	ad = l
	goto d
U:
	if O != 0 {
		at = O
		aa = P
		goto Z
	}
	s = k + 12
	goto V
W:
	Q = 0
	m.StepsLeft = b - 1
	bw = Fn4820(m, n, -1, s, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ae = n
		af = s
		ag = P
		ah = Q
		goto c
	}
	Z = bw
	goto X
aa:
	R = at
	goto ab
ac:
	m.StepsLeft = b - 1
	bB = Fn4834(m, n, -1, R, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		ae = n
		af = R
		ag = aa
		ah = au
		goto c
	}
	av = bB
	goto ad
ae:
	m.G0 = k + 16
	ax = ab
	goto e
af:
	m.StepsLeft = b - 1
	Fn5210(m, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ae = ac
		af = S
		ag = ad
		ah = 2
		goto c
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b
	return ai
A:
	m.StepsLeft = b - 1
	Fn5077(m, o, 25220169)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = o
		x = g
		y = t
		z = u
		A = v
		B = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[32]))
	aj = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25220078, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		w = aj
		x = g
		y = az
		z = aA
		A = aB
		B = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aj, ak, al, am, an, g, ao, ap, aq, ar, as, c, d, T, h int32
	var i, at, au, av, aw, ax, ay, az, o, aA, e, aB, aC, U, V, B int32
	var p, j, aD, q, C, D, aE, W, aF, aG, X, aH, Y, Z, aI, aa int32
	var ab, aJ, f, ac, aK, aL, E, F, G, aM, r, H, s, t, aN, ad int32
	var aO, aP, aQ, aR, aS, u, aT, aU, aV, aW, v, I, J, K, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, ae, af, a5, a6, ag, a7, a8, a9, ba, bb int32
	var bc, bd, w, be, bf, bg, ah, ai, bh, L, bi, k, x, y, z, A int32
	var bj, bk, bl, N, O, P, Q, R, S, bm, bn, bo, bp, bq, br, l int32
	var bs, bt, bu int32
	n = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	d = l1
	T = n
	h = n
	i = n
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	o = n
h:
	aA = m.G1
	if aA != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	B = e
	p = h
	j = i
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	D = B
n:
	aE = m.G1
	W = 0
	if base.B2i32(aE == W)|base.B2i32(o == W) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	X = D
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	r = c
	H = d
	s = X
	t = p
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	L = r
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	k = L
	x = H
	y = s
	z = t
	A = j
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ao
	d = as
	T = ap
	h = aq
	i = ar
	goto f
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = S
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	m.StepsLeft = b
	return 0
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	o = az
	goto h
i:
	e = T
	goto j
k:
	if e != 0 {
		k = c
		x = d
		y = e
		z = h
		A = i
		goto a
	}
	if c&3 != 0 {
		k = c
		x = d
		y = e
		z = h
		A = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = c
		x = d
		y = e
		z = h
		A = i
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	B = V
	p = V
	j = U
	goto l
m:
	q = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27747368 {
		X = q
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if C != 0 {
		q = C
		goto A
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, p, 27747368)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		N = c
		O = d
		P = D
		Q = p
		R = j
		S = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Y = c + 20
	Z = 1
	if j&Z == 0 {
		goto B
	}
	aa = Y
C:
	ab = d + 8
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if aJ&2 == 0 {
		E = d
		F = Z
		G = ab
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac&8192 != 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(f+20)))
	E = f
	F = aK
	G = aL
c:
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = aM
	H = E
	s = G
	t = F
	goto t
B:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = aI
	goto C
D:
	E = f
	F = int32(uint32(ac)>>15) & 127
	G = f + 12
	goto c
u:
	ad = 2
	aO = m.G1
	if aO == ad {
		goto E
	}
	v = r
	I = t
	J = s
	K = ad
F:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto G
	}
	ae = 0
H:
	if base.B2i32(aX == 0)|base.B2i32(ae == 0) != 0 {
		goto I
	}
	ag = v
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	bh = m.G1
	if bh == ai {
		N = r
		O = H
		P = s
		Q = t
		R = j
		S = ai
		goto b
	}
	L = ah
	goto v
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aT
	I = aU
	J = aV
	K = aW
	goto F
L:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = af
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ah = 0
	goto d
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ae = a4
	goto H
I:
	af = 0
	m.StepsLeft = b - 1
	a5 = Fn8058(m, v, I, J, K, af)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto L
	}
	ag = a5
	goto J
K:
	ah = ag
	goto d
w:
	m.StepsLeft = b
	return L
x:
	m.StepsLeft = b - 1
	Fn5077(m, k, 25166915)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		N = k
		O = x
		P = y
		Q = z
		R = A
		S = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, e, K, L, aa int32
	var ab, aE, aF, aG, aH, aI, aJ, aK, f, aL, aM, N, t, c, aN, i int32
	var aO, ac, ad, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, v, O, P int32
	var Q, aY, aZ, a0, a1, a2, a3, a4, a5, ae, af, a6, a7, ag, a8, a9 int32
	var ba, bb, bc, bd, be, w, bf, bg, bh, ah, bi, d, bj, bk, x, bl int32
	var bm, ai, bn, y, bo, aj, R, bp, bq, ak, S, al, br, z, A, bs int32
	var am, bt, bu, bv, bw, bx, j, by, bz, bA, bB, bC, g, B, k, T int32
	var an, bD, bE, bF, bG, bH, bI, bJ, C, bK, bL, l, D, E, bM, ao int32
	var bN, bO, F, bP, bQ, G, H, bR, ap, bS, bT, bU, bV, bW, bX, U int32
	var V, W, bY, bZ, b0, b1, b2, b3, n, b4, b5, b6, b7, b8, aq, X int32
	var Y, b9, ca, I, cb, cc, cd, ar, as, at, ce, cf, Z, cg, ch, ci int32
	var o, p, q, r, cj, ck, cl, cm, cn, co, s, cp, cq, cr int32
	J = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	e = l0
	K = l1
	L = l2
	aa = J
	ab = J
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	f = J
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	t = aa
	c = ab
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	i = t
k:
	aO = m.G1
	ac = 0
	if base.B2i32(aO == ac)|base.B2i32(f == ac) != 0 {
		goto l
	}
	d = e
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	x = i
o:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	y = x
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
s:
	aj = d
	R = y
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	z = aj
	A = c
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	aq = z
	X = R
	Y = A
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	I = aq
B:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	ar = I
	as = X
	at = Y
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	Z = ar
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	m.StepsLeft = b
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = az
	K = aD
	L = aA
	aa = aB
	ab = aC
	goto e
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto g
h:
	aM = m.G0
	N = aM - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e
	t = base.B2i32(e == 2)
	c = N
	goto i
j:
	if t != 0 {
		aj = e
		R = t
		goto t
	}
	i = c + 16
	goto k
l:
	ad = 0
	aP = m.G1
	if aP == 2 {
		goto L
	}
	v = e
	O = 3617
	P = ad
	Q = i
M:
	aY = m.G1
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	ae = ad
O:
	if base.B2i32(aY == 0)|base.B2i32(ae == 0) != 0 {
		goto P
	}
	ag = v
Q:
	a8 = m.G1
	if a8 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		o = e
		p = i
		q = c
		r = 0
		goto a
	}
	d = ah
	goto m
L:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aU
	O = aV
	P = aW
	Q = aX
	goto M
S:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = af
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ah = 0
	goto c
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ae = a5
	goto O
P:
	af = 0
	m.StepsLeft = b - 1
	a6 = Fn10849(m, v, O, P, Q, 10, af)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto S
	}
	ag = a6
	goto Q
R:
	ah = ag
	goto c
n:
	if d == 10 {
		aq = d
		X = i
		Y = c
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, _consts[33]))
	x = bk
	goto o
p:
	m.StepsLeft = b - 1
	bm = Fn7598(m, d, x)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		o = d
		p = x
		q = c
		r = ai
		goto a
	}
	y = bm
	goto q
r:
	if y == 0 {
		ar = d
		as = y
		at = c
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto s
u:
	bq = m.G0
	ak = 16
	S = bq - ak
	m.G0 = S
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	m.G0 = S + ak
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = al
	A = br
	goto v
w:
	am = 0
	bt = m.G1
	if bt == 2 {
		goto T
	}
	g = z
	B = K
	k = A
	T = L
	an = am
U:
	bD = m.G1
	if bD == 2 {
		goto V
	}
	C = am
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	D = T
	E = an
Y:
	bM = m.G1
	ao = 0
	if base.B2i32(bM == ao)|base.B2i32(C == ao) != 0 {
		goto Z
	}
	F = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	G = F
	H = D
ac:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(C == 1) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 2) != 0 {
		goto ah
	}
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
ak:
	b7 = m.G1
	if b7 == 1 {
		o = z
		p = R
		q = A
		r = 2
		goto a
	}
	goto x
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = by
	B = bC
	k = bz
	T = bA
	an = bB
	goto U
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = W
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = E
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	goto ak
V:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	C = bJ
	goto W
X:
	bL = m.G0
	l = bL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	D = l + 8
	E = l
	goto Y
Z:
	m.StepsLeft = b - 1
	bN = Fn5304(m, g, k, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		U = k
		V = D
		W = 0
		goto b
	}
	F = bN
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = bQ
	H = F
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5305(m, g, B, H, G)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bS = m.G1
	if bS == ap {
		U = G
		V = H
		W = ap
		goto b
	}
	goto ae
af:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(g+84))) = uint8(bU)
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5245(m, g, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		U = G
		V = H
		W = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	I = ca
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, I, 25287607, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = I
		p = X
		q = Y
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cf = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = cf
	goto H
I:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25287639, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		o = Z
		p = as
		q = at
		r = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a3, a4, a5, a6, a7, h, a8, a9, ba, bb, bc, r, s, t, K int32
	var u, bd, be, bf, bg, bh, bi, bj, v, bk, am, c, bl, bm, bn, bo int32
	var bp, i, bq, br, bs, bt, bu, an, ao, ap, L, w, bv, bw, bx, by int32
	var bz, bA, bB, x, bC, bD, aq, bE, bF, j, y, z, bG, ar, bH, as int32
	var bI, bJ, N, bK, A, bL, at, B, bM, bN, au, bO, k, bP, av, aw int32
	var O, P, bQ, bR, bS, ax, bT, ay, bU, Q, R, S, T, bV, bW, bX int32
	var bY, bZ, b0, l, b1, b2, b3, az, b4, n, b5, d, b6, b7, b8, b9 int32
	var ca, aA, cb, cc, aB, aC, cd, ce, cf, cg, ch, ci, cj, aD, ck, cl int32
	var U, C, cm, cn, aE, aF, aG, D, V, aH, aI, co, W, aJ, cp, aK int32
	var X, Y, cq, aL, aM, cr, cs, E, ct, cu, cv, cw, cx, cy, cz, aN int32
	var cA, cB, cC, aO, aP, cD, Z, cE, cF, aa, aQ, o, aR, aS, aT, cG int32
	var aU, aV, aW, aX, p, aY, e, ab, F, f, G, cH, H, aZ, ac, I int32
	var ad, cI, cJ, cK, a0, cL, cM, a1, J, ae, af, cN, a2, cO, ag, ah int32
	var ai, aj, ak, al, cP, cQ, cR, cS, cT, cU, q, cV, cW, cX int32
	g = 0
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	r = l0
	s = g
	t = g
	K = g
	u = g
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	v = g
m:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(v == am) != 0 {
		goto n
	}
	n = K
o:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(v == 1) != 0 {
		goto p
	}
	Z = r
q:
	cE = m.G1
	cF = m.G1
	if cF != 0 {
		goto r
	}
	aa = base.B2i32(Z == 0)
s:
	if aa != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ == 0 {
		goto e
	}
	o = Z
	aR = s
	aS = aa
	aT = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = m.G1
	if cG == 0 {
		goto w
	}
	ab = o
	F = aR
	f = aS
	G = aT
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	ac = ab
	I = F
	ad = f
z:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 2) != 0 {
		goto A
	}
	a0 = ac
B:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	a1 = a0
D:
	J = a1
	ae = I
	af = ad
f:
	cN = m.G1
	if J != 0 {
		goto E
	}
	a2 = 1
F:
	if a2 == 0 {
		o = J
		aR = ae
		aS = af
		aT = G
		goto v
	}
e:
	cO = m.G1
	if cO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = a8
	s = bc
	t = bb
	K = a9
	u = ba
	goto k
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = al
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ak
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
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
	v = bj
	goto m
n:
	c = 0
	bl = m.G1
	if bl == 2 {
		goto H
	}
	an = c
	ao = c
	ap = c
	L = c
	w = c
I:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	x = c
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	j = an
	y = ao
	z = ap
M:
	bG = m.G1
	if y != 0 {
		goto N
	}
	ar = 1
O:
	if ar != 0 {
		goto P
	}
	A = j
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	B = y
S:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	k = A
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	O = B
	P = w
W:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	ax = L
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
aa:
	ay = k
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G1
	if b4 == 1 {
		ag = r
		ah = s
		ai = t
		aj = K
		ak = u
		al = 0
		goto b
	}
	n = az
	goto o
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = bq
	ao = bu
	ap = br
	L = bt
	w = bs
	goto I
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = T
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	az = 0
	goto g
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	x = bB
	goto K
L:
	bD = m.G0
	aq = bD - 16
	m.G0 = aq
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bF = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	j = bE
	y = base.B2i32(bF == 0)
	z = aq
	goto M
N:
	ar = bG
	goto O
P:
	bH = m.G1
	as = 0
	if base.B2i32(bH == as)|base.B2i32(x == as) != 0 {
		goto ad
	}
	N = j
ae:
	bK = m.G1
	if bK == 0 {
		ay = N
		goto ab
	}
	A = N
	goto Q
ad:
	m.StepsLeft = b - 1
	bI = Fn5602(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Q = j
		R = y
		S = w
		T = 0
		goto c
	}
	N = bI
	goto ae
R:
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = at
	B = at
	goto S
T:
	m.StepsLeft = b - 1
	bN = Fn5601(m, B, A, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bO = m.G1
	if bO == au {
		Q = A
		R = B
		S = w
		T = au
		goto c
	}
	k = bN
	goto U
V:
	av = k + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = k + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	O = av
	P = aw
	goto W
X:
	m.StepsLeft = b - 1
	bR = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Q = k
		R = O
		S = P
		T = 2
		goto c
	}
	ax = bR
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	goto aa
ac:
	m.G0 = z + 16
	az = ay
	goto g
p:
	d = 0
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	aB = d
	aC = d
ag:
	cd = m.G1
	if cd == 2 {
		goto ah
	}
	aD = d
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	aG = d
	D = aB
	V = aC
	aH = d
	aI = d
ak:
	co = m.G1
	if co == 0 {
		goto al
	}
	Y = D
am:
	cq = m.G1
	aL = 0
	if base.B2i32(cq == aL)|base.B2i32(aD == aL) != 0 {
		goto an
	}
ao:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	E = Y
d:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = 1
	cD = m.G1
	if cD == aP {
		ag = r
		ah = s
		ai = t
		aj = n
		ak = u
		al = aP
		goto b
	}
	Z = aO
	goto q
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	cc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = cc
	aC = cb
	goto ag
ar:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = Y
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aO = 0
	goto h
ah:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aD = cj
	goto ai
aj:
	cl = m.G0
	U = cl - 16
	m.G0 = U
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = C
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	cn = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aE = cm + cn<<2
	aF = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aG = aF
	D = 0
	V = U
	aH = aE
	aI = base.B2i32(uint32(aE) <= uint32(aF))
	goto ak
al:
	if aI != 0 {
		E = D
		goto d
	}
	W = aG
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cp&128 == 0 {
		goto at
	}
	aK = W + 28
	if uint32(aK) < uint32(aH) {
		W = aK
		goto as
	}
	E = D
	goto d
at:
	m.StepsLeft = b - 1
	X = Fn10808(m, aJ)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		E = X
		goto d
	}
	Y = X
	goto am
an:
	aM = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25272373, aM)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.G0 = V + 16
	aO = E
	goto h
r:
	aa = t
	goto s
t:
	aQ = cE
	goto u
w:
	aU = o + 12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto e
	}
	aW = o + 8
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX&2097152 == 0 {
		e = aW
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	if p == 0 {
		goto i
	}
	if p&3 != 0 {
		goto i
	}
	e = p + 4
a:
	ab = base.B2i32(aX&524288 == 0)
	F = e
	f = aV
	G = aU
	goto x
i:
	switch p {
	case 0:
		e = 28506244
		goto a
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if p&1 != 0 {
		goto aw
	}
	aY = 28507740
ax:
	e = aY
	goto a
av:
	e = 28506240
	goto a
au:
	e = 28506236
	goto a
aw:
	aY = 28506172
	goto ax
y:
	if ab == 0 {
		goto ay
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = base.B2i32(H == 2)
	if H == 2 {
		J = f
		ae = H
		af = aZ
		goto f
	}
	ac = f
	I = H
	ad = aZ
	goto z
ay:
	J = f
	ae = F
	af = f
	goto f
A:
	m.StepsLeft = b - 1
	cJ = Fn3984(m, n, I)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ag = ac
		ah = I
		ai = ad
		aj = n
		ak = G
		al = 2
		goto b
	}
	a0 = cJ
	goto B
C:
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = cM
	goto D
E:
	a2 = cN
	goto F
G:
	m.StepsLeft = b
	return n
}
func Fn5522(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, al, am, an, ao, ap, s, aq, ar, as, c, l, K, at, au, av int32
	var aw, ax, ay, az, n, aA, h, aB, aC, L, N, O, i, j, aD, C int32
	var P, aE, Q, aF, aG, aH, R, aI, t, aJ, S, T, D, aK, U, aL int32
	var aM, aN, aO, aP, E, aQ, V, aR, aS, aT, aU, aV, aW, aX, W, aY int32
	var X, aZ, u, a0, Y, Z, a1, a2, d, a3, aa, ab, ac, a4, ad, a5 int32
	var a6, a7, a8, a9, ba, bb, F, bc, bd, be, G, ae, bf, H, bg, k int32
	var o, p, bh, bi, bj, af, ag, ah, bk, bl, I, bm, bn, bo, v, w int32
	var x, y, bp, bq, br, bs, bt, bu, z, bv, bw, bx int32
	var by, f, J, A, bz, bA, g, ai, aj, e, q, ak, B int64
	r = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	l = r
	K = r
	f = 0
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	n = r
g:
	aA = m.G1
	if aA != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	O = r
	i = l
	j = h
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(n == Q) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	D = c
	A = f
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = D
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	k = H
	o = i
	p = j
	q = A
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	af = k
	ag = o
	ah = p
	ak = q
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	I = af
B:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	by = *(*int64)(unsafe.Add(a, uint32(s)+8))
	as = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = aq
	l = as
	K = ar
	f = by
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	m.StepsLeft = b
	return 0
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	n = az
	goto g
h:
	h = K
	goto i
j:
	if h != 0 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	if c&3 != 0 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	i = L
	j = N
	goto k
l:
	C = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27748984 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if P != 0 {
		C = P
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27748984)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = j
		B = f
		y = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = c + 20
	if i&1 == 0 {
		goto G
	}
	t = R
H:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	if aJ == 0 {
		af = t
		ag = i
		ah = j
		ak = f
		goto z
	}
	J = *(*int64)(unsafe.Add(a, uint32(t+48)))
	S = base.B2i32(2147483647 < uint64(J+1073741824))
	if S == 0 {
		goto I
	}
	D = S
	A = J
	goto s
G:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	t = aI
	goto H
I:
	T = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(J)<<(uint(T)%32) | T
t:
	U = 0
	aL = m.G1
	if aL == 2 {
		goto J
	}
	g = A
	V = U
	ai = 0
K:
	aR = m.G1
	if aR == 2 {
		goto L
	}
	W = U
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	u = V
	e = ai
O:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(W == Y) != 0 {
		goto P
	}
	d = u
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bf = m.G1
	if bf == ae {
		v = D
		w = i
		x = j
		B = A
		y = ae
		goto a
	}
	H = G
	goto u
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	bz = *(*int64)(unsafe.Add(a, uint32(E)))
	bA = *(*int64)(unsafe.Add(a, uint32(E)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	g = bz
	V = aQ
	ai = bA
	goto K
S:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = e
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	G = 0
	goto c
L:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto M
N:
	if !(uint64(g+1073741824) <= 2147483647) {
		aj = g >> 63
		aZ = *(*int32)(unsafe.Add(a, _consts[17]))
		u = aZ
		e = aj ^ g - aj
		goto O
	}
	X = 1
	G = base.I32_wrap_i64(g)<<(uint(X)%32) | X
	goto c
P:
	Z = 1
	m.StepsLeft = b - 1
	a1 = Fn4174(m, u, 2, Z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == Z {
		goto S
	}
	d = a1
	goto Q
R:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa&16384 != 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = e
	if 4294967296 <= uint64(e) {
		goto U
	}
	ad = base.B2i32(base.I32_wrap_i64(e) != 0)
V:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ad
W:
	if g < 0 {
		goto X
	}
Y:
	G = d
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto Z
	}
	ab = 0
aa:
	if 4294967296 <= uint64(e) {
		goto ab
	}
	ac = ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa&-16744449 | ac
	goto W
Z:
	ab = 32768
	goto aa
ab:
	ac = 65536
	goto ac
U:
	ad = 2
	goto V
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 & -8193
	goto Y
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn5077(m, k, 25187558)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		v = k
		w = o
		x = p
		B = q
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bl = *(*int32)(unsafe.Add(a, _consts[25]))
	I = bl
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, I, 25187563, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = I
		w = ag
		x = ah
		B = ak
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5775(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ax, ay, az, aA, aB, i, aC, aD, aE, aF, c, x, Q, R, aG int32
	var aH, aI, aJ, aK, aL, aM, j, aN, aO, S, k, d, aP, y, T, l int32
	var z, aQ, e, U, aR, A, n, aS, aT, V, aU, aV, aW, aX, W, aY int32
	var X, aZ, Y, B, a0, a1, a2, a3, a4, Z, a5, a6, aa, ab, a7, a8 int32
	var a9, ba, bb, bc, bd, ac, be, bf, C, bg, D, E, bh, ad, bi, bj int32
	var bk, bl, bm, bn, bo, bp, ae, bq, br, bs, bt, bu, F, af, bv, bw int32
	var ag, ah, o, bx, ai, G, H, aj, ak, al, by, p, q, bz, bA, am int32
	var bB, r, bC, an, bD, ao, bE, bF, bG, bH, bI, bJ, bK, ap, bL, bM int32
	var bN, bO, bP, bQ, bR, f, bS, bT, s, bU, bV, g, bW, aq, bX, ar int32
	var as, bY, bZ, I, b0, at, b1, b2, t, b3, J, b4, b5, K, b6, au int32
	var b7, b8, av, b9, ca, cb, u, v, cc, cd, ce, cf, cg, aw, ch, ci int32
	var cj, ck, cl, cm, cn, L, N, O, P, co, cp, cq, cr, cs, ct, w int32
	var cu, cv, cw int32
	_ = b4
	h = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	c = l0
	x = h
	Q = h
	R = h
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	j = h
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	k = Q
	d = R
j:
	aP = m.G1
	if aP|k == 0 {
		goto k
	}
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(j == Y) != 0 {
		goto l
	}
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	F = x
	af = k
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F+328)))
	ag = bw
q:
	ah = F
	o = ag
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	q = ah
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	r = c
v:
	bC = m.G1
	if r != 0 {
		goto w
	}
	an = 1
x:
	if an == 0 {
		goto y
	}
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aC
	x = aF
	Q = aD
	R = aE
	goto f
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = P
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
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
	j = aM
	goto h
i:
	aO = m.G0
	S = aO - 16
	m.G0 = S
	k = base.B2i32(c < 0)
	d = S
	goto j
k:
	y = 0
	T = *(*int32)(unsafe.Add(a, _consts[35]))
	if T == y {
		goto C
	}
	e = T
D:
	if e != 0 {
		goto E
	}
F:
	A = e
	n = e
d:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if aS == 1 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
	W = n + 328
J:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aY
K:
	ah = A
	o = X
	goto r
C:
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l == 0 {
		A = l
		n = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if z == 0 {
		A = z
		n = y
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	e = aQ
	goto D
E:
	U = *(*int32)(unsafe.Add(a, _consts[38]))
	aR = base.B2i32(U == 0)
	if U == 0 {
		F = e
		af = aR
		goto o
	}
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	V = aT + 616
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if aU != 0 {
		W = V
		goto J
	}
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, _consts[37]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	X = aX
	goto K
l:
	B = 0
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	aa = B
	ab = B
M:
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	ac = B
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	D = aa
	E = ab
Q:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto R
	}
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 1 {
		L = c
		N = x
		O = k
		P = 0
		goto b
	}
	goto m
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = a6
	ab = a5
	goto M
V:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	goto U
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto O
P:
	bf = m.G0
	C = bf - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = 25254264
	bg = *(*int32)(unsafe.Add(a, _consts[39]))
	D = bg
	E = C
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5586(m, D, 25208578, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = af
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	if ai == 0 {
		goto W
	}
	al = ai
X:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al+320))))
	p = by ^ 1
c:
	q = p & 1
	goto t
W:
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	H = 1
	if G == 0 {
		p = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if aj == 0 {
		p = H
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if ak == 0 {
		p = H
		goto c
	}
	al = ak
	goto X
u:
	m.StepsLeft = b - 1
	bA = Fn5701(m, o, c, q)
	a = m.M
	b = m.StepsLeft
	am = 1
	bB = m.G1
	if bB == am {
		L = c
		N = q
		O = o
		P = am
		goto b
	}
	r = bA
	goto v
w:
	an = bC
	goto x
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
z:
	ao = 0
	bE = m.G1
	if bE == 2 {
		goto Y
	}
	ap = ao
Z:
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	f = ao
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	s = ap
ad:
	bU = m.G1
	if bU == 0 {
		goto ae
	}
	g = s
af:
	bW = m.G1
	if g != 0 {
		goto ag
	}
	aq = 1
ah:
	if aq != 0 {
		goto ai
	}
	at = g
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	t = at
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
an:
	K = t
ao:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto ap
	}
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	av = K
as:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto at
	}
au:
	cb = m.G1
	if cb == 0 {
		goto av
	}
aw:
	cm = m.G1
	if cm == 1 {
		L = r
		N = q
		O = o
		P = 2
		goto b
	}
	goto A
Y:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ap = bK
	goto Z
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = v
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aw
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = u
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aw
	goto aw
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	f = bR
	goto ab
ac:
	m.StepsLeft = b - 1
	bT = Fn10166(m)
	a = m.M
	b = m.StepsLeft
	s = bT
	goto ad
ae:
	if s != 0 {
		av = s
		goto as
	}
	m.StepsLeft = b - 1
	bV = Fn10274(m)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(bV == 0)
	goto af
ag:
	aq = bW
	goto ah
ai:
	bX = m.G1
	ar = 0
	if base.B2i32(bX == ar)|base.B2i32(f == ar) != 0 {
		goto ax
	}
	I = g
ay:
	b0 = m.G1
	if b0 == 0 {
		K = I
		goto ao
	}
	at = I
	goto aj
ax:
	as = 0
	m.StepsLeft = b - 1
	bY = Fn10165(m, 2810, as)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = g
		v = as
		goto a
	}
	I = bY
	goto ay
ak:
	b2 = *(*int32)(unsafe.Add(a, _consts[40]))
	t = b2
	goto al
am:
	J = 1
	m.StepsLeft = b - 1
	b4 = Fn12637(m, 25388562, 34, J, t)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == J {
		u = t
		v = J
		goto a
	}
	goto an
ap:
	au = 1
	m.StepsLeft = b - 1
	Fn12543(m, au)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == au {
		u = K
		v = 2
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = av
		v = 3
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, aF, G, l int32
	var H, t, U, V, W, aG, aH, aI, aJ, aK, aL, aM, n, aN, I, aO int32
	var J, d, X, i, aP, u, aQ, Y, aR, K, L, aS, Z, aT, aU, aV int32
	var aW, aX, aY, aZ, v, a0, a1, a2, a3, a4, a5, a6, a7, aa, N, a8 int32
	var a9, ab, ba, bb, bc, bd, be, bf, ac, bg, bh, bi, bj, bk, ad, bl int32
	var w, bm, bn, ae, o, bo, x, bp, bq, br, bs, bt, y, bu, bv, bw int32
	var bx, c, af, ag, ah, by, bz, bA, bB, bC, bD, bE, ai, bF, bG, aj int32
	var ak, z, p, g, bH, j, bI, bJ, al, bK, bL, bM, O, bN, bO, bP int32
	var bQ, bR, bS, P, bT, bU, am, Q, bV, bW, q, bX, an, e, bY, bZ int32
	var b0, b1, b2, b3, b4, A, b5, b6, b7, ao, ap, b8, R, b9, aq, r int32
	var k, ca, ar, cb, cc, cd, B, ce, cf, as, at, cg, ch, S, ci, cj int32
	var ck, C, cl, T, cm, cn, D, E, F, co, cp, cq, cr, cs, ct, h int32
	var cu, cv, cw int32
	_ = cj
	s = 0
	au = m.G1
	if au == 2 {
		goto i
	}
	G = l0
	l = l1
	H = l2
	t = l3
	U = s
	V = s
	W = s
j:
	aG = m.G1
	if aG == 2 {
		goto k
	}
	n = s
l:
	aN = m.G1
	if aN != 0 {
		goto m
	}
	I = base.B2i32(G == l)
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	J = V
p:
	d = G
	X = I
	i = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP != 0 {
		goto r
	}
	u = base.B2i32(d == 0)
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	L = u
u:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(n == Z) != 0 {
		goto v
	}
	w = L
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	ae = w
y:
	o = ae
d:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	R = o
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	r = R
	k = i
C:
	ca = m.G1
	ar = 0
	if k&base.B2i32(ca == ar) == ar {
		goto D
	}
	at = r
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	S = at
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	C = k
e:
	cl = m.G1
	if cl == 0 {
		goto J
	}
f:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = az
	l = aF
	H = aA
	t = aB
	U = aC
	V = aD
	W = aE
	goto j
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
	m.StepsLeft = b
	return 0
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = aM
	goto l
m:
	I = U
	goto n
o:
	if I != 0 {
		goto f
	}
	J = t + 4
	goto p
r:
	u = X
	goto s
t:
	if u != 0 {
		o = u
		goto d
	}
	Y = d & 3
	if Y != 0 {
		o = Y
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	K = aR & 1
	if K != 0 {
		o = K
		goto d
	}
	L = K
	goto u
v:
	aT = m.G1
	if aT == 2 {
		goto L
	}
	v = d
M:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	aa = 0
O:
	if base.B2i32(a0 == 0)|base.B2i32(aa == 0) != 0 {
		goto P
	}
	ab = v
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G1
	if bl == 1 {
		D = L
		E = i
		F = 0
		goto b
	}
	w = ad
	goto w
L:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	v = aZ
	goto M
S:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + ac
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ac
	ad = 0
	goto g
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	aa = a7
	goto O
P:
	N = 0
	m.StepsLeft = b - 1
	a8 = Fn8361(m, v, 3988, N, N)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto S
	}
	ab = a8
	goto Q
R:
	ad = base.B2i32(ab == 0)
	goto g
x:
	bn = base.B2i32(w == 0)
	if w == 0 {
		C = i
		goto e
	}
	ae = bn
	goto y
z:
	x = 0
	bp = m.G1
	if bp == 2 {
		goto T
	}
	c = d
	af = x
	ag = x
	ah = x
U:
	by = m.G1
	if by == 2 {
		goto V
	}
	ai = x
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	z = af
	p = ag
	g = ah
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	j = z
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
ac:
	bJ = m.G1
	al = 0
	if base.B2i32(bJ == al)|base.B2i32(ai == al) != 0 {
		goto ad
	}
ae:
	bL = m.G1
	if bL == 0 {
		goto af
	}
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	am = j
ak:
	Q = am
al:
	bV = m.G1
	if bV == 0 {
		goto am
	}
	q = Q
c:
	bX = m.G1
	if bX != 0 {
		goto an
	}
	an = 1
ao:
	e = an
a:
	bY = m.G1
	if bY == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = 1
	b8 = m.G1
	if b8 == ap {
		D = o
		E = i
		F = ap
		goto b
	}
	R = ao
	goto A
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c = bu
	af = bv
	ag = bx
	ah = bw
	goto U
aq:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	ao = 0
	goto h
V:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ai = bE
	goto W
X:
	bG = m.G0
	aj = bG - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	z = base.B2i32(ak == 0)
	p = ak
	g = aj
	goto Y
Z:
	if z != 0 {
		q = z
		goto c
	}
	j = p & 31
	goto aa
ab:
	switch j {
	case 0, 26, 28, 29, 30:
		q = j
		goto c
	case 1:
		goto ai
	case 2:
		goto ag
	default:
		Q = j
		goto al
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 27
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5066(m, 25170498, g)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aq
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	O = 1
	bN = *(*int32)(unsafe.Add(a, _consts[41]))
	if bN == c {
		e = O
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bO == 0 {
		q = O
		goto c
	}
	if p&8223 != 8194 {
		goto ar
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+68)))
	bQ = *(*int32)(unsafe.Add(a, _consts[42]))
	if bP == bQ {
		e = O
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn4383(m, c)
	a = m.M
	b = m.StepsLeft
	e = bR
	goto a
ar:
	e = 0
	goto a
aj:
	P = 1
	bT = *(*int32)(unsafe.Add(a, _consts[43]))
	if bT == c {
		e = P
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[42]))
	if bU == c {
		e = P
		goto a
	}
	am = P
	goto ak
am:
	bW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bW == 0 {
		q = Q
		goto c
	}
	e = 0
	goto a
an:
	an = q
	goto ao
ap:
	m.G0 = g + 16
	ao = e
	goto h
B:
	if R != 0 {
		C = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	r = aq
	k = base.B2i32(aq == 0)
	goto C
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto as
	}
	B = r
at:
	ce = m.G1
	if ce == 0 {
		goto au
	}
	as = B
av:
	at = as
	goto E
as:
	m.StepsLeft = b - 1
	cc = Fn7598(m, d, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		D = r
		E = k
		F = 2
		goto b
	}
	B = cc
	goto at
au:
	cf = base.B2i32(B == 0)
	if B == 0 {
		C = k
		goto e
	}
	as = cf
	goto av
F:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	S = ch
	goto G
H:
	m.StepsLeft = b - 1
	cj = Fn3984(m, S, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		D = S
		E = k
		F = 3
		goto b
	}
	goto I
J:
	T = d + H
	cm = base.B2i32(l != T)
	if l != T {
		d = T
		X = cm
		i = C
		goto q
	}
	goto f
K:
	m.StepsLeft = b
	return 0
}
func Fn5919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, c, h, w int32
	var x, y, z, ae, af, ag, ah, ai, aj, ak, o, al, am, A, p, B int32
	var C, an, q, D, r, E, ao, i, ap, j, aq, ar, F, as, at, au int32
	var av, G, aw, H, ax, s, k, l, t, u, ay, v, I, az, g, n int32
	var aA, J, aB, aC, aD, aE, K, L, aF, N, aG, aH, O, P, aI, aJ int32
	var Q, R, S, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	f = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	h = l1
	w = f
	x = f
	y = f
	z = f
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	o = f
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = w
	l = x
	t = y
	u = z
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	g = k
	n = l
k:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(o == J) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	K = g
	L = n
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
a:
	aH = m.G1
	if aH == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Y
	h = ad
	w = Z
	x = aa
	y = ab
	z = ac
	goto e
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = S
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	m.StepsLeft = b
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = ak
	goto g
h:
	am = m.G0
	A = 16
	p = am - A
	m.G0 = p
	B = c + A
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	an = C & 65471
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(an)
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	if D == q {
		goto s
	}
	i = D
t:
	if i != 0 {
		goto u
	}
v:
	j = i
c:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if aq == 1 {
		goto w
	}
x:
	if j == 0 {
		goto y
	}
	G = j + 328
z:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw
A:
	s = H
B:
	k = s
	l = base.B2i32(s == c)
	t = p
	u = C
	goto i
C:
	ax = *(*int32)(unsafe.Add(a, uint32(i+328)))
	s = ax
	goto B
s:
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	if r == 0 {
		j = q
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if E == 0 {
		j = q
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E+12)))
	i = ao
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	if ap == 0 {
		goto C
	}
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, _consts[37]))
	F = ar + 616
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if as != 0 {
		G = F
		goto z
	}
	goto x
y:
	at = *(*int32)(unsafe.Add(a, _consts[37]))
	au = *(*int32)(unsafe.Add(a, uint32(at+32)))
	av = *(*int32)(unsafe.Add(a, uint32(au+328)))
	H = av
	goto A
j:
	if l != 0 {
		K = k
		L = l
		goto o
	}
	v = k + 16
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	az = I & 65471
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(az)
	g = v
	n = I
	goto k
l:
	m.StepsLeft = b - 1
	Fn5920(m, c, h)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		Q = g
		R = n
		S = 0
		goto b
	}
	goto m
n:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aE = n&64 | aD&65471
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aE)
	goto a
p:
	m.StepsLeft = b - 1
	Fn5920(m, c, h)
	a = m.M
	b = m.StepsLeft
	N = 1
	aG = m.G1
	if aG == N {
		Q = K
		R = L
		S = N
		goto b
	}
	goto a
q:
	O = 16
	P = c + O
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aJ = aI&65471 | u&64
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aJ)
	m.G0 = t + O
	goto r
}
func Fn6058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, f, N, A, ar, as, at int32
	var au, av, aw, ax, g, ay, az, O, B, P, aA, aB, j, aC, aD, C int32
	var Q, aE, R, aF, aG, k, S, T, aH, U, l, D, aI, V, n, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, o, E, F, G, H int32
	var W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, I, a3, Y, a4, a5 int32
	var Z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, aa, bg, J, bh int32
	var c, ab, h, bi, i, bj, bk, p, q, ac, ad, bl, ae, bm, bn, bo int32
	var af, r, bp, bq, K, s, br, bs, bt, ag, bu, ah, ai, t, bv, bw int32
	var bx, u, v, w, x, by, bz, bA, bB, bC, bD, L, bE, bF, bG int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	N = y
	A = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	j = N
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = j
	D = A
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	J = f
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = J
	ab = l
	h = D
o:
	bi = m.G1
	if bi != 0 {
		goto p
	}
	i = base.B2i32(c == 0)
q:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto r
	}
	if i != 0 {
		t = i
		goto b
	}
	if c&3 != 0 {
		t = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		t = p
		goto b
	}
	q = p
	ac = base.B2i32(p&16415 != 16389)
s:
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	if ad != 0 {
		goto v
	}
	r = q
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	s = r
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = s
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = ao
	N = aq
	A = ap
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto g
h:
	az = m.G0
	O = 16
	B = az - O
	m.G0 = B
	m.StepsLeft = b - 1
	P = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aB = Fn10781(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + O
	j = base.B2i32(aB != 0)
	goto i
j:
	if j != 0 {
		c = f
		ab = j
		h = A
		goto o
	}
	aD = m.G0
	C = aD - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Q = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	R = Fn10805(m, aE)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto F
	}
	k = 0
G:
	m.G0 = C + 16
	S = 0
	T = base.B2i32(k&1 == S)
	if T == S {
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn9954(m, k)
	a = m.M
	b = m.StepsLeft
	U = aH
I:
	l = U
	D = T
	goto k
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	k = aG
	goto G
H:
	U = k<<8 | 14
	goto I
l:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	o = f
	E = l
	F = n
	G = n
	H = 2893
	W = n
K:
	aU = m.G1
	if aU == 2 {
		goto L
	}
	X = n
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = W
O:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	Z = o
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		u = f
		v = l
		w = D
		x = 0
		goto a
	}
	J = aa
	goto m
J:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	W = aT
	goto K
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	aa = 0
	goto c
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	I = a2
	goto O
P:
	m.StepsLeft = b - 1
	a4 = Fn4870(m, o, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	Z = a4
	goto Q
R:
	aa = Z
	goto c
n:
	m.StepsLeft = b
	return J
p:
	i = ab
	goto q
r:
	q = i
	ac = h
	goto s
t:
	ad = bj
	goto u
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn != 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bo
W:
	r = af
	goto w
T:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		u = c
		v = q
		w = h
		x = ae
		goto a
	}
	goto U
V:
	af = q
	goto W
x:
	if r&32768 != 0 {
		goto X
	}
	K = int32(uint32(r)>>16) & 15
Y:
	if K == 0 {
		goto Z
	}
	s = K
	goto y
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = bq
	goto Y
Z:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b - 1
	Fn5944(m, c, 3027, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = c
		v = s
		w = h
		x = 2
		goto a
	}
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bu
ab:
	if ah == s {
		goto ac
	}
	ai = c
ad:
	m.StepsLeft = b
	return ai
aa:
	ah = int32(uint32(ag)>>16) & 15
	goto ab
ac:
	ai = 2
	goto ad
C:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = c
		v = t
		w = h
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, f, N, A, ar, as, at int32
	var au, av, aw, ax, g, ay, az, O, B, P, aA, aB, j, aC, aD, C int32
	var Q, aE, R, aF, aG, k, S, T, aH, U, l, D, aI, V, n, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, o, E, F, G, H int32
	var W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, I, a3, Y, a4, a5 int32
	var Z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, aa, bg, J, bh int32
	var c, ab, h, bi, i, bj, bk, p, q, ac, ad, bl, ae, bm, bn, bo int32
	var af, r, bp, bq, K, s, br, bs, bt, ag, bu, ah, ai, t, bv, bw int32
	var bx, u, v, w, x, by, bz, bA, bB, bC, bD, L, bE, bF, bG int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	N = y
	A = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	j = N
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = j
	D = A
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	J = f
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = J
	ab = l
	h = D
o:
	bi = m.G1
	if bi != 0 {
		goto p
	}
	i = base.B2i32(c == 0)
q:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto r
	}
	if i != 0 {
		t = i
		goto b
	}
	if c&3 != 0 {
		t = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		t = p
		goto b
	}
	q = p
	ac = base.B2i32(p&16415 != 16389)
s:
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	if ad != 0 {
		goto v
	}
	r = q
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	s = r
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = s
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = ao
	N = aq
	A = ap
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto g
h:
	az = m.G0
	O = 16
	B = az - O
	m.G0 = B
	m.StepsLeft = b - 1
	P = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aB = Fn10781(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + O
	j = base.B2i32(aB != 0)
	goto i
j:
	if j != 0 {
		c = f
		ab = j
		h = A
		goto o
	}
	aD = m.G0
	C = aD - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Q = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	R = Fn10805(m, aE)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto F
	}
	k = 0
G:
	m.G0 = C + 16
	S = 0
	T = base.B2i32(k&1 == S)
	if T == S {
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn9954(m, k)
	a = m.M
	b = m.StepsLeft
	U = aH
I:
	l = U
	D = T
	goto k
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	k = aG
	goto G
H:
	U = k<<8 | 14
	goto I
l:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	o = f
	E = l
	F = n
	G = n
	H = 2893
	W = n
K:
	aU = m.G1
	if aU == 2 {
		goto L
	}
	X = n
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = W
O:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	Z = o
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		u = f
		v = l
		w = D
		x = 0
		goto a
	}
	J = aa
	goto m
J:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	W = aT
	goto K
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	aa = 0
	goto c
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	I = a2
	goto O
P:
	m.StepsLeft = b - 1
	a4 = Fn4870(m, o, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	Z = a4
	goto Q
R:
	aa = Z
	goto c
n:
	m.StepsLeft = b
	return J
p:
	i = ab
	goto q
r:
	q = i
	ac = h
	goto s
t:
	ad = bj
	goto u
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn != 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bo
W:
	r = af
	goto w
T:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		u = c
		v = q
		w = h
		x = ae
		goto a
	}
	goto U
V:
	af = q
	goto W
x:
	if r&32768 != 0 {
		goto X
	}
	K = int32(uint32(r)>>16) & 15
Y:
	if K == 0 {
		goto Z
	}
	s = K
	goto y
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = bq
	goto Y
Z:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b - 1
	Fn5944(m, c, 2894, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = c
		v = s
		w = h
		x = 2
		goto a
	}
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bu
ab:
	if ah == s {
		goto ac
	}
	ai = c
ad:
	m.StepsLeft = b
	return ai
aa:
	ah = int32(uint32(ag)>>16) & 15
	goto ab
ac:
	ai = 2
	goto ad
C:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = c
		v = t
		w = h
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bm, bn, bo, bp, bq, v, br, bs, bt, bu, ar, S, o, p, bv int32
	var bw, bx, by, bz, bA, bB, c, bC, bD, w, k, x, bE, as, T, bF int32
	var bG, bH, bI, bJ, at, bK, bL, y, au, bM, bN, bO, bP, bQ, bR, bS int32
	var av, bT, aw, e, ax, bU, bV, bW, ay, bX, bY, U, bZ, az, b0, b1 int32
	var b2, b3, b4, b5, b6, aA, b7, b8, b9, aB, ca, aC, cb, cc, z, cd int32
	var ce, aD, cf, l, cg, V, ch, ci, cj, ck, cl, aE, cm, cn, W, aF int32
	var co, X, cp, cq, cr, cs, ct, cu, cv, cw, aG, cx, cy, Y, cz, aH int32
	var cA, cB, Z, cC, cD, cE, cF, cG, cH, aI, cI, cJ, cK, aJ, cL, n int32
	var cM, cN, A, cO, B, cP, q, cQ, cR, cS, cT, cU, C, cV, cW, cX int32
	var cY, D, aK, aL, aM, cZ, c0, c1, c2, c3, c4, c5, aN, c6, c7, aa int32
	var aO, aP, aQ, aR, aS, c8, E, c9, aT, F, aU, G, da, aV, db, aW int32
	var aX, aY, aZ, a0, dc, ab, ac, dd, a1, ad, de, df, dg, dh, di, dj int32
	var dk, dl, H, dm, dn, do, dp, I, dq, r, dr, ds, dt, du, dv, dw int32
	var dx, f, dy, dz, dA, dB, dC, dD, dE, dF, a2, dG, dH, a3, ae, dI int32
	var af, a4, ag, ah, dJ, a5, dK, a6, s, dL, dM, dN, dO, dP, a7, dQ int32
	var dR, dS, dT, dU, ai, dV, t, dW, dX, J, dY, dZ, d0, d1, d2, K int32
	var d3, d4, d5, d6, L, aj, ak, al, d7, d8, d9, ea, eb, ec, ed, am int32
	var ee, ef, N, eg, a8, a9, eh, ei, u, ej, ek, el, em, an, ao, ap int32
	var en, eo, ba, ep, bb, eq, bc, bd, be, bf, bg, er, es, et, eu, ev int32
	var ew, O, ex, ey, ez, bh, eA, bi, P, eB, eC, d, eD, bj, eE, eF int32
	var aq, eG, bk, eH, eI, eJ, eK, bl, eL, g, h, i, j, eM, eN, eO int32
	var eP, eQ, eR, Q, eS, eT, eU int32
	R = 0
	bm = m.G1
	if bm == 2 {
		goto o
	}
	ar = l0
	S = l1
	o = R
	p = R
p:
	bv = m.G1
	if bv == 2 {
		goto q
	}
	c = R
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	k = ar
	x = S
t:
	bE = m.G1
	as = 0
	if base.B2i32(bE == as)|base.B2i32(c == as) != 0 {
		goto u
	}
	aC = x
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	z = aC
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
	l = z
z:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	n = p
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	A = o
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	B = A
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
H:
	I = B
I:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
	t = l
K:
	dW = m.G1
	if dW|t != 0 {
		goto L
	}
	P = 2
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
O:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
	bl = P
Q:
	eL = m.G1
	if eL == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = br
	S = bu
	o = bs
	p = bt
	goto p
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = j
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	m.StepsLeft = b
	return 0
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	c = bB
	goto r
s:
	bD = m.G0
	w = bD - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	k = w
	x = w + 8
	goto t
u:
	T = 0
	bF = m.G1
	if bF == 2 {
		goto S
	}
	y = x
	au = T
T:
	bM = m.G1
	if bM == 2 {
		goto U
	}
	av = T
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	e = au
	ax = T
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
Z:
	bW = m.G1
	ay = 0
	if base.B2i32(bW == ay)|base.B2i32(av == ay) != 0 {
		goto aa
	}
	U = e
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
ad:
	az = U
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		g = x
		h = o
		i = p
		j = 0
		goto a
	}
	aC = aB
	goto v
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	y = bK
	au = bL
	goto T
ag:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = y
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	aB = 0
	goto d
U:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	av = bS
	goto V
W:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	e = aw
	ax = base.B2i32(aw == 0)
	goto X
Y:
	if ax != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV&31 == 5 {
		az = e
		goto ae
	}
e:
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn7622(m, e, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ag
	}
	U = bX
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	goto ad
af:
	aB = az
	goto d
w:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	z = cc
	goto x
y:
	m.StepsLeft = b - 1
	ce = Fn6151(m, z, 25268613)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cf = m.G1
	if cf == aD {
		g = z
		h = o
		i = p
		j = aD
		goto a
	}
	l = ce
	goto z
A:
	V = 0
	ch = m.G1
	if ch == 2 {
		goto ah
	}
	W = V
	aF = V
ai:
	co = m.G1
	if co != 0 {
		goto aj
	}
	X = 0
ak:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto al
	}
	aG = V
am:
	if base.B2i32(cp == 0)|base.B2i32(aG == 0) != 0 {
		goto an
	}
	Y = W
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		g = l
		h = o
		i = p
		j = 2
		goto a
	}
	n = aJ
	goto B
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	W = cn
	aF = cm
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
	aI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = X
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = W
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aJ = 0
	goto f
aj:
	X = aF
	goto ak
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto am
an:
	m.StepsLeft = b - 1
	cx = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aq
	}
	Y = cx
	goto ao
ap:
	if Y < 0 {
		Z = X
		goto g
	}
	aH = Y & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[10]))
	if cA <= aH {
		Z = 0
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aH<<4)+uint32(_consts[11])))
	Z = cB
g:
	aJ = Z
	goto f
C:
	cN = *(*int32)(unsafe.Add(a, _consts[35]))
	A = cN
	goto D
E:
	if A != 0 {
		I = A
		goto I
	}
	B = k + 12
	goto F
G:
	q = 0
	cQ = m.G1
	if cQ == 2 {
		goto ar
	}
	D = B
	aK = q
	aL = q
	aM = q
as:
	cZ = m.G1
	if cZ == 2 {
		goto at
	}
	aN = q
au:
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	aT = q
	F = aK
	aU = aL
	G = aM
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	ac = aU
ay:
	dd = m.G1
	a1 = 0
	if base.B2i32(dd == a1)|base.B2i32(aN == a1) != 0 {
		goto az
	}
h:
	df = m.G1
	if df == 0 {
		goto aA
	}
i:
	dp = m.G1
	if dp == 1 {
		g = l
		h = B
		i = n
		j = 3
		goto a
	}
	goto H
ar:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	cW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = cV
	aK = cY
	aL = cW
	aM = cX
	goto as
aB:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ad
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	goto i
at:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aN = c5
	goto au
av:
	c7 = m.G0
	aa = c7 - 16
	m.G0 = aa
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	aP = *(*int32)(unsafe.Add(a, _consts[35]))
	if aP != 0 {
		E = aP
		goto j
	}
	m.StepsLeft = b - 1
	aQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if aS == aR {
		E = aR
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	E = c8
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aT = base.B2i32(E != c9)
	F = aa
	aU = E
	G = aO
	goto aw
ax:
	if aT == 0 {
		goto aC
	}
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
	if aX != 0 {
		ab = aX
		goto k
	}
	m.StepsLeft = b - 1
	aY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		ab = aZ
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	ab = dc
k:
	ac = ab
	goto ay
aC:
	aV = G + 48
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = db + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	goto h
az:
	ad = 0
	m.StepsLeft = b - 1
	Fn11437(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aB
	}
	goto h
aA:
	m.G0 = F + 16
	goto i
J:
	r = 0
	dr = m.G1
	if dr == 2 {
		goto aD
	}
	f = l
aE:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	a2 = r
aG:
	if base.B2i32(dy == 0)|base.B2i32(a2 == 0) != 0 {
		goto aH
	}
aI:
	dH = m.G1
	if dH == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dV = m.G1
	if dV == 1 {
		g = l
		h = I
		i = n
		j = 4
		goto a
	}
	t = ai
	goto K
aD:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	f = dx
	goto aE
aK:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + a7
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = f
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + a7
	ai = 0
	goto c
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a2 = dF
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	a3 = Fn12668(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == a3 {
		goto aL
	}
	ae = a3 - f
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ae+f))))
	if dI != 0 {
		s = r
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if af == 0 {
		s = r
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a4 == 0 {
		s = r
		goto b
	}
	ag = a4
	ah = af + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dJ = Fn12678(m, f, ag, ae)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto aN
	}
aO:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 != 0 {
		ag = a6
		ah = ah + 4
		goto aM
	}
	s = r
b:
	ai = s
	goto c
aL:
	ai = 0
	goto c
aP:
	s = a5 + 1
	goto b
aN:
	a5 = ag + ae
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if dK == 61 {
		goto aP
	}
	goto aO
L:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 5) != 0 {
		goto aQ
	}
	bi = t
aR:
	P = bi
	goto M
aQ:
	J = 0
	dY = m.G1
	if dY == 2 {
		goto aS
	}
	L = t
	aj = J
	ak = J
	al = J
aT:
	d7 = m.G1
	if d7 == 2 {
		goto aU
	}
	am = J
aV:
	ee = m.G1
	if ee == 0 {
		goto aW
	}
	N = L
aX:
	eg = m.G1
	a8 = 0
	if base.B2i32(eg == a8)|base.B2i32(am == a8) != 0 {
		goto aY
	}
aZ:
	ei = m.G1
	if ei == 0 {
		goto a0
	}
	u = N
a1:
	ej = m.G1
	if ej == 0 {
		goto a2
	}
	an = aj
	ao = ak
	ap = al
a3:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(am == 1) != 0 {
		goto a4
	}
	bb = u
a5:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eA = m.G1
	if eA == 1 {
		g = t
		h = I
		i = n
		j = 5
		goto a
	}
	bi = bh
	goto aR
aS:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(K)))
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = d3
	aj = d6
	ak = d4
	al = d5
	goto aT
m:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bg
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bd
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	bh = 0
	goto l
aU:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	am = ed
	goto aV
aW:
	if L != 0 {
		u = L
		goto a1
	}
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ef
	goto aX
aY:
	a9 = 0
	m.StepsLeft = b - 1
	Fn5036(m, N, 25235067, a9)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bc = N
		bd = aj
		be = ak
		bf = al
		bg = a9
		goto m
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	el = Fn12676(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	em = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	an = el
	ao = em
	ap = ek
	goto a3
a4:
	m.StepsLeft = b - 1
	eo = Fn9473(m, ap, u, an, ao)
	a = m.M
	b = m.StepsLeft
	ba = 1
	ep = m.G1
	if ep == ba {
		bc = u
		bd = an
		be = ao
		bf = ap
		bg = ba
		goto m
	}
	bb = eo
	goto a5
a6:
	bh = bb
	goto l
N:
	eC = *(*int32)(unsafe.Add(a, _consts[35]))
	if eC == 0 {
		goto a7
	}
a8:
	goto O
a7:
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	eD = *(*int32)(unsafe.Add(a, uint32(d+184)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if eD != bj {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d+188)))
	eF = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if eE != eF {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10052(m, d, bj)
	a = m.M
	b = m.StepsLeft
n:
	aq = d + 48
	eG = *(*int32)(unsafe.Add(a, uint32(aq)))
	bk = eG - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bk
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if eH == 0 {
		goto a9
	}
ba:
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto ba
P:
	m.StepsLeft = b - 1
	eJ = Fn6025(m, P, n)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		g = P
		h = I
		i = n
		j = 6
		goto a
	}
	bl = eJ
	goto Q
R:
	m.G0 = k + 16
	m.StepsLeft = b
	return bl
}
func Fn6087(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, i, A int32
	var W, l, n, o, p, aG, aH, aI, aJ, aK, aL, aM, q, aN, aO, X int32
	var B, Y, aP, aQ, r, aR, aS, C, Z, aT, aa, aU, aV, s, ab, ac int32
	var ad, aW, ae, af, t, D, aX, ag, u, aY, aZ, a0, a1, a2, f, a3 int32
	var a4, a5, a6, a7, a8, v, E, F, G, H, ah, a9, ba, bb, bc, bd int32
	var be, bf, ai, bg, bh, I, bi, aj, bj, bk, ak, bl, bm, bn, bo, bp int32
	var bq, br, g, bs, bt, bu, al, bv, J, bw, h, K, L, bx, by, am int32
	var bz, j, bA, an, ao, w, ap, N, k, aq, x, bB, ar, bC, bD, as int32
	var bE, y, bF, bG, bH, at, bI, z, bJ, O, P, Q, R, S, T, U int32
	var V, bK, bL, bM, bN, bO, bP, e, bQ, bR, bS int32
	c = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	i = l0
	A = c
	W = c
	l = c
	n = c
	o = c
	p = c
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	q = c
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	r = W
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	t = A
	D = r
k:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(q == ag) != 0 {
		goto l
	}
	J = i
m:
	bw = m.G1
	if bw == 0 {
		z = J
		goto a
	}
	h = J
	K = t
	L = D
n:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	j = n
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	ao = K
	w = L
	ap = o
	N = p
r:
	k = ao
	aq = l
	x = ap
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto t
	}
	y = aq
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	at = y
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	z = h
a:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = az
	A = aF
	W = aA
	l = aE
	n = aB
	o = aC
	p = aD
	goto e
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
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
	q = aM
	goto g
h:
	aO = m.G0
	X = 16
	B = aO - X
	m.G0 = B
	m.StepsLeft = b - 1
	Y = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	aP = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aQ = Fn10781(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + X
	r = base.B2i32(aQ != 0)
	goto i
j:
	if r != 0 {
		h = i
		K = A
		L = r
		goto n
	}
	aS = m.G0
	C = aS - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Z = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	aT = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aa = Fn10805(m, aT)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto z
	}
	s = 0
A:
	m.G0 = C + 16
	ab = 0
	ac = base.B2i32(s&1 == ab)
	if ac == ab {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn9954(m, s)
	a = m.M
	b = m.StepsLeft
	ae = ac
	af = aW
C:
	t = af
	D = ae
	goto k
z:
	aU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	s = aV
	goto A
B:
	ad = s << 8
	ae = ad
	af = ad | 14
	goto C
l:
	u = 0
	aY = m.G1
	if aY == 2 {
		goto D
	}
	v = i
	E = t
	F = u
	G = u
	H = 3041
	ah = u
E:
	a9 = m.G1
	if a9 == 2 {
		goto F
	}
	ai = u
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	I = ah
I:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ai == aj) != 0 {
		goto J
	}
	ak = v
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		O = i
		P = t
		Q = D
		R = l
		S = n
		T = o
		U = p
		V = 0
		goto b
	}
	J = al
	goto m
D:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = a3
	E = a4
	F = a5
	G = a6
	H = a7
	ah = a8
	goto E
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	al = 0
	goto c
F:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto G
H:
	m.StepsLeft = b - 1
	bh = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	I = bh
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn4870(m, v, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	ak = bj
	goto K
L:
	al = ak
	goto c
o:
	m.StepsLeft = b - 1
	by = Fn6154(m)
	a = m.M
	b = m.StepsLeft
	am = 1
	bz = m.G1
	if bz == am {
		O = h
		P = K
		Q = L
		R = l
		S = n
		T = o
		U = p
		V = am
		goto b
	}
	j = by
	goto p
q:
	an = 0
	ao = an
	w = j + 12
	ap = an
	N = j + 20
	goto r
t:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar&8192 == 0 {
		goto N
	}
	if uint32(int32(uint32(ar)>>15)&127) <= uint32(k) {
		z = h
		goto a
	}
	as = w
O:
	bE = *(*int32)(unsafe.Add(a, uint32(as+x)))
	y = bE
	goto u
N:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC <= k {
		z = h
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	as = bD
	goto O
v:
	m.StepsLeft = b - 1
	bG = Fn11033(m, y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		O = h
		P = k
		Q = w
		R = y
		S = j
		T = x
		U = N
		V = 2
		goto b
	}
	at = bG
	goto w
x:
	k = k + 1
	aq = at
	x = x + 4
	goto s
y:
	m.StepsLeft = b
	return z
}
func Fn6308(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ae, af, ag, ah, ai, w, aj, ak, al, am, d, K, k, L, an int32
	var ao, ap, aq, ar, as, at, g, au, N, x, e, av, O, h, P, aw int32
	var i, ax, D, ay, y, l, az, Q, R, aA, aB, z, S, T, U, n int32
	var o, f, c, aC, A, V, W, E, p, aD, aE, X, aF, F, aG, aH int32
	var q, Y, aI, aJ, aK, aL, aM, Z, G, B, H, I, aN, aa, ab, ac int32
	var ad, aO, aP, J, aQ, aR, aS, r, s, t, u, v, aT, aU, aV, aW int32
	var aX, aY, C, aZ, a0, a1 int32
	j = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	d = l0
	K = j
	k = j
	L = j
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	g = j
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	x = K
	e = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	h = x
	P = j
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	y = h
	l = k
m:
	az = m.G1
	Q = 0
	if base.B2i32(az == Q)|base.B2i32(g == Q) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	T = d
	U = e
q:
	n = T
	o = y
	f = l
	c = U
b:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	E = n
	p = o
s:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	F = E
u:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto v
	}
	q = base.B2i32(F == 0)
w:
	if q != 0 {
		goto x
	}
	Y = 1
y:
	if Y != 0 {
		goto z
	}
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM != 0 {
		goto D
	}
	Z = c
E:
	G = q
	B = Z
	H = f
	I = c
c:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	aa = G
	ab = B
	ac = H
	ad = I
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	J = aa
I:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	aS = m.G1
	if aS == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d = aj
	K = ak
	k = am
	L = al
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = v
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	g = at
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = base.B2i32(N == 0)
	e = N
	goto i
j:
	if x != 0 {
		aa = d
		ab = x
		ac = k
		ad = e
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	h = O
	P = base.B2i32(O == 0)
	goto k
l:
	if P != 0 {
		n = d
		o = h
		f = k
		c = e
		goto b
	}
	if d == h {
		n = d
		o = h
		f = k
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ax = base.B2i32(i == 0)
	if i == 0 {
		n = d
		o = ax
		f = i
		c = e
		goto b
	}
	D = 0
	ay = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ay < D {
		n = d
		o = D
		f = i
		c = e
		goto b
	}
	y = D
	l = i
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	Fn6304(m, l, R)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == R {
		r = d
		s = y
		t = l
		u = e
		v = 0
		goto a
	}
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	S = base.B2i32(z == 0)
	if z == 0 {
		G = S
		B = y
		H = l
		I = z
		goto c
	}
	T = S
	U = z
	goto q
r:
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = base.B2i32(V < A)
	if V < A {
		G = W
		B = A
		H = f
		I = c
		goto c
	}
	E = W
	p = A
	goto s
t:
	m.StepsLeft = b - 1
	aE = Fn10177(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aF = m.G1
	if aF == X {
		r = E
		s = p
		t = f
		u = c
		v = X
		goto a
	}
	F = aE
	goto u
v:
	q = F
	goto w
x:
	Y = aG
	goto y
z:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	goto A
M:
	m.StepsLeft = b - 1
	Fn6309(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = q
		s = p
		t = f
		u = c
		v = 2
		goto a
	}
	goto N
B:
	m.StepsLeft = b - 1
	Fn6304(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		r = q
		s = p
		t = f
		u = c
		v = 3
		goto a
	}
	goto C
D:
	Z = p
	goto E
F:
	m.StepsLeft = b
	return B
H:
	aP = *(*int32)(unsafe.Add(a, _consts[45]))
	J = aP
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = J
		s = ab
		t = ac
		u = ad
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6337(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bt, bu, bv, bw, bx, H, by, bz, bA, bB, I, w, aG, f, bC int32
	var bD, bE, bF, bG, bH, bI, h, bJ, bK, aH, i, bL, aI, ac, bM, bN int32
	var bO, bP, bQ, ad, bR, bS, bT, J, K, x, bU, bV, bW, bX, bY, bZ int32
	var b0, g, b1, aJ, ae, b2, b3, L, b4, b5, aK, b6, c, b7, b8, y int32
	var b9, aL, ca, cb, cc, aM, p, cd, ce, af, cf, aN, aO, N, cg, ch int32
	var ci, O, cj, z, ag, ck, cl, cm, A, cn, co, ah, cp, cq, cr, ai int32
	var cs, aP, aQ, aR, ct, cu, cv, aS, P, cw, j, k, l, n, cx, cy int32
	var cz, cA, cB, cC, aj, cD, cE, cF, aT, cG, Q, cH, ak, cI, cJ, cK int32
	var cL, cM, al, cN, cO, cP, e, aU, am, cQ, cR, cS, cT, cU, cV, cW int32
	var an, cX, cY, aV, aW, cZ, ao, ap, c0, aX, aq, c1, c2, o, c3, ar int32
	var c4, c5, c6, c7, aY, c8, aZ, a0, c9, a1, a2, a3, da, db, dc, dd int32
	var de, df, as, dg, dh, di, at, a4, dj, au, dk, a5, av, dl, R, dm int32
	var dn, do, dp, dq, aw, dr, ds, dt, a6, a7, a8, du, dv, dw, dx, dy int32
	var dz, dA, a9, dB, dC, ba, dD, S, ax, B, dE, bb, bc, dF, dG, dH int32
	var bd, be, dI, dJ, bf, ay, bg, T, az, dK, bh, dL, dM, bi, dN, U int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, aA, dW, dX, dY, bj, dZ, d, d0 int32
	var V, d1, bk, bl, d2, d3, d4, W, q, d5, bm, d6, d7, d8, d9, ea int32
	var aB, eb, ec, ed, C, aC, bn, ee, ef, eg, eh, ei, ej, ek, bo, el int32
	var D, em, bp, bq, en, eo, X, ep, br, eq, er, Y, es, et, eu, ev int32
	var ew, ex, aD, ey, ez, eA, aE, eB, Z, eC, eD, aa, eE, eF, eG, bs int32
	var eH, r, E, F, eI, aF, eJ, eK, eL, eM, s, t, u, v, eN, eO int32
	var eP, eQ, eR, eS, ab, eT, eU, eV int32
	_ = eK
	G = 0
	bt = m.G1
	if bt == 2 {
		goto o
	}
	I = l0
	w = G
	aG = G
	f = G
p:
	bC = m.G1
	if bC == 2 {
		goto q
	}
	h = G
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	i = aG
t:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(h == aI) != 0 {
		goto u
	}
	Q = I
v:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	au = Q
x:
	dk = m.G1
	if dk == 0 {
		goto y
	}
	av = au
z:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	d = av
B:
	d0 = m.G1
	if d0 != 0 {
		goto C
	}
	V = base.B2i32(d == 0)
D:
	d1 = m.G1
	if d1 == 0 {
		goto E
	}
	W = V
	q = f
F:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	Z = W
H:
	eC = m.G1
	if eC == 0 {
		goto I
	}
	aa = Z
J:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	bs = d
L:
	eH = m.G1
	if eH == 0 {
		goto j
	}
	r = bs
	E = aa
	F = q
c:
	eI = m.G1
	if eI != 0 {
		goto M
	}
	aF = i + 8
N:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
j:
	eM = m.G1
	if eM == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
o:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = by
	w = bB
	aG = bz
	f = bA
	goto p
b:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = u
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	m.StepsLeft = b
	return
q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto r
s:
	bK = m.G0
	aH = bK - 16
	m.G0 = aH
	i = aH
	goto t
u:
	ac = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	J = I
	K = ac
	x = ac
S:
	bU = m.G1
	if bU == 2 {
		goto T
	}
	g = ac
U:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(g == aJ) != 0 {
		goto V
	}
	L = J
W:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 1) != 0 {
		goto X
	}
	c = L
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	y = K
aa:
	b9 = m.G1
	if y != 0 {
		goto ab
	}
	aL = 1
ac:
	if aL != 0 {
		goto ad
	}
	p = y
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	af = x
ag:
	cf = m.G1
	if cf|af == 0 {
		goto ah
	}
	N = af
ai:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto aj
	}
	O = p
ak:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	z = O
	ag = N
am:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 4) != 0 {
		goto an
	}
	A = ag
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
	ah = z
aq:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 5) != 0 {
		goto ar
	}
	ai = ah
as:
	cs = m.G1
	if ai != 0 {
		goto at
	}
	aP = 1
au:
	if aP == 0 {
		P = c
		goto d
	}
	aQ = ai
	aR = A
av:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
	aS = c
ax:
	P = aS
d:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cG = m.G1
	if cG == 1 {
		s = I
		t = w
		u = f
		v = 0
		goto b
	}
	Q = aT
	goto v
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ad)))
	bS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	J = bR
	K = bT
	x = bS
	goto S
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = n
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aT = 0
	goto k
T:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	g = b0
	goto U
V:
	ae = 0
	m.StepsLeft = b - 1
	b2 = Fn10953(m, J, 2865, ae, ae)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		j = J
		k = K
		l = x
		n = ae
		goto a
	}
	L = b2
	goto W
X:
	m.StepsLeft = b - 1
	b5 = Fn9546(m, L)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b6 = m.G1
	if b6 == aK {
		j = L
		k = K
		l = x
		n = aK
		goto a
	}
	c = b5
	goto Y
Z:
	m.StepsLeft = b - 1
	b8 = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	y = b8
	goto aa
ab:
	aL = b9
	goto ac
ad:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto az
	}
	aM = y
aA:
	p = aM
	goto ae
az:
	m.StepsLeft = b - 1
	cb = Fn4619(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = c
		k = y
		l = x
		n = 2
		goto a
	}
	aM = cb
	goto aA
af:
	ce = *(*int32)(unsafe.Add(a, uint32(p+12)))
	af = base.B2i32(ce != 1)
	goto ag
ah:
	m.StepsLeft = b - 1
	aN = Fn4558(m, p)
	a = m.M
	b = m.StepsLeft
	aO = base.B2i32(aN == 0)
	if aN == 0 {
		z = p
		ag = aO
		goto am
	}
	N = aO
	goto ai
aj:
	m.StepsLeft = b - 1
	ch = Fn9494(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = c
		k = p
		l = N
		n = 3
		goto a
	}
	O = ch
	goto ak
al:
	if O == 0 {
		aQ = O
		aR = N
		goto av
	}
	P = c
	goto d
an:
	m.StepsLeft = b - 1
	cl = Fn4563(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		j = c
		k = z
		l = ag
		n = 4
		goto a
	}
	A = cl
	goto ao
ap:
	co = base.B2i32(z == A)
	if z == A {
		P = c
		goto d
	}
	ah = co
	goto aq
ar:
	m.StepsLeft = b - 1
	cq = Fn9494(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		j = c
		k = ah
		l = A
		n = 5
		goto a
	}
	ai = cq
	goto as
at:
	aP = cs
	goto au
aw:
	m.StepsLeft = b - 1
	cu = Fn9640(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = c
		k = aQ
		l = aR
		n = 6
		goto a
	}
	aS = cu
	goto ax
ay:
	aT = P
	goto k
w:
	ak = 0
	cI = m.G1
	if cI == 2 {
		goto aB
	}
	e = Q
	aU = ak
	am = ak
aC:
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	an = ak
aE:
	cX = m.G1
	if cX == 0 {
		goto aF
	}
	ap = aU
aG:
	c0 = m.G1
	aX = 0
	if base.B2i32(c0 == aX)|base.B2i32(an == aX) != 0 {
		goto aH
	}
	o = ap
aI:
	c3 = m.G1
	if c3 != 0 {
		goto aJ
	}
	ar = base.B2i32(o == 0)
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
aM:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
	aZ = o
aO:
	a0 = aZ
aP:
	c9 = m.G1
	if c9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	dj = m.G1
	if dj == a4 {
		s = Q
		t = w
		u = f
		v = a4
		goto b
	}
	au = at
	goto x
aB:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e = cN
	aU = cP
	am = cO
	goto aC
l:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = a3
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a2
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	at = 0
	goto e
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	an = cW
	goto aE
aF:
	cY = base.B2i32(e == 0)
	if e == 0 {
		ao = cY
		goto f
	}
	aV = e & 3
	if aV != 0 {
		ao = aV
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = base.B2i32(aW&31 != 5)
	if aW&31 != 5 {
		ao = cZ
		goto f
	}
	at = e
	goto e
f:
	ap = ao
	goto aG
aH:
	aq = 0
	m.StepsLeft = b - 1
	c1 = Fn10834(m, e, 3473, aq, aq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a1 = ap
		a2 = am
		a3 = aq
		goto l
	}
	o = c1
	goto aI
aJ:
	ar = am
	goto aK
aL:
	if ar != 0 {
		goto m
	}
	if o&3 != 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c5&31 == 5 {
		a0 = o
		goto aP
	}
m:
	goto aM
aN:
	m.StepsLeft = b - 1
	c7 = Fn7595(m, e)
	a = m.M
	b = m.StepsLeft
	aY = 1
	c8 = m.G1
	if c8 == aY {
		a1 = o
		a2 = ar
		a3 = aY
		goto l
	}
	aZ = c7
	goto aO
aQ:
	at = a0
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a5
	av = a5
	goto z
A:
	R = 0
	dm = m.G1
	if dm == 2 {
		goto aR
	}
	a6 = R
	a7 = R
	a8 = R
aS:
	du = m.G1
	if du == 2 {
		goto aT
	}
	a9 = R
aU:
	dB = m.G1
	if dB == 0 {
		goto aV
	}
	S = a6
	ax = a7
	B = a8
aW:
	dE = m.G1
	if dE == 0 {
		goto aX
	}
	T = S
	az = ax
aY:
	dK = m.G1
	bh = 0
	if base.B2i32(dK == bh)|base.B2i32(a9 == bh) != 0 {
		goto aZ
	}
	bi = az
a0:
	dN = m.G1
	if dN == 0 {
		goto a1
	}
a2:
	U = T
g:
	dO = m.G1
	if dO == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dZ = m.G1
	if dZ == 1 {
		s = av
		t = w
		u = f
		v = 2
		goto b
	}
	d = bj
	goto B
aR:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	a6 = dr
	a7 = dt
	a8 = ds
	goto aS
a4:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = T
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = B
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bj = 0
	goto n
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a9 = dA
	goto aU
aV:
	dC = m.G0
	ba = dC - 16
	m.G0 = ba
	dD = *(*int32)(unsafe.Add(a, _consts[35]))
	S = 28502784
	ax = dD
	B = ba
	goto aW
aX:
	if ax != 0 {
		U = S
		goto g
	}
	m.StepsLeft = b - 1
	bb = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	dF = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	dG = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+32)))
	if dF == dH {
		U = S
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	if bd != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	be = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = be
	dI = *(*int32)(unsafe.Add(a, uint32(be+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	bf = dJ
a6:
	ay = bf + 304
	bg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bg != 0 {
		U = ay
		goto g
	}
	T = ay
	az = bg
	goto aY
a5:
	bf = bd
	goto a6
aZ:
	m.StepsLeft = b - 1
	dL = Fn6350(m)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto a4
	}
	bi = dL
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	goto a2
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	m.G0 = B + 16
	bj = dP
	goto n
C:
	V = w
	goto D
E:
	if V != 0 {
		r = d
		E = V
		F = f
		goto c
	}
	bk = d & 3
	if bk != 0 {
		r = d
		E = bk
		F = f
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	d2 = base.B2i32(bl&31 != 11)
	if bl&31 != 11 {
		r = d
		E = d2
		F = f
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[47]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	W = d4
	q = d3
	goto F
G:
	bm = 0
	d6 = m.G1
	if d6 == 2 {
		goto a7
	}
	C = W
	aC = q
	bn = bm
a8:
	ee = m.G1
	if ee == 2 {
		goto a9
	}
	bo = bm
ba:
	el = m.G1
	if el == 0 {
		goto bb
	}
	D = bn
bc:
	em = m.G1
	bp = 0
	if base.B2i32(em == bp)|base.B2i32(bo == bp) != 0 {
		goto bd
	}
	X = C
be:
	ep = m.G1
	if ep == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eB = m.G1
	if eB == 1 {
		s = d
		t = W
		u = q
		v = 3
		goto b
	}
	Z = aE
	goto H
a7:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 12
	ea = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aB)))
	ec = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	C = eb
	aC = ec
	bn = ed
	goto a8
bg:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bq
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = D
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	aE = 0
	goto h
a9:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bo = ek
	goto ba
bb:
	if C != 0 {
		D = 0
		goto bc
	}
	aE = 1
	goto h
bd:
	bq = 0
	m.StepsLeft = b - 1
	en = Fn10825(m, C, aC, bq)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bg
	}
	X = en
	goto be
bf:
	if X == 0 {
		Y = D
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if br == 0 {
		Y = D
		goto i
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eq&15 == 7 {
		Y = D
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = int32(uint32(er)>>20) & 1
i:
	aE = Y
	goto h
I:
	eD = base.B2i32(Z == 0)
	if Z == 0 {
		r = d
		E = eD
		F = q
		goto c
	}
	aa = i + 8
	goto J
K:
	m.StepsLeft = b - 1
	eF = Fn6338(m, 2, aa, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		s = d
		t = aa
		u = q
		v = 4
		goto b
	}
	bs = eF
	goto L
M:
	aF = E
	goto N
O:
	m.StepsLeft = b - 1
	eK = Fn6336(m, r, 2, aF)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		s = r
		t = aF
		u = F
		v = 5
		goto b
	}
	goto j
P:
	m.G0 = i + 16
	goto Q
}
func Fn6410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, R, S, T, U, V, h, W, X, Y, Z, aa, ab, ac int32
	var d, ad, w, o, x, ae, af, y, c, z, i, A, B, p, ag, C int32
	var ah, ai, j, aj, ak, D, al, am, k, an, E, ao, ap, e, aq, ar int32
	var as, F, at, au, l, av, aw, ax, q, ay, r, az, aA, aB, aC, aD int32
	var G, aE, aF, H, I, aG, aH, aI, aJ, aK, aL, aM, J, aN, aO, s int32
	var K, t, u, aP, L, aQ, aR, aS, aT, aU, aV, aW, aX, N, aY, aZ int32
	var a0, a1, a2, a3, v, a4, a5, a6, f, g, a7, a8, a9, ba, bb, O int32
	var bc, bd, be, bf, bg int32
	n = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	h = l0
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	d = n
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	o = n
	x = n
i:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto j
	}
	if x != 0 {
		D = h
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o - -64)))
	if y != 0 {
		goto l
	}
	c = h
m:
	if c == 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		e = c
		goto b
	}
	i = c
	A = base.B2i32(z&16415 != 16389)
n:
	if A != 0 {
		goto o
	}
	B = 1
p:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(d == p) != 0 {
		goto q
	}
	C = p
r:
	if C != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	D = i
k:
	al = m.G1
	if al == 0 {
		goto v
	}
	k = D
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	e = k
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	as = m.G1
	if as == 0 {
		goto C
	}
	F = e
D:
	at = m.G1
	if at == 0 {
		goto E
	}
	l = F
F:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	ax = m.G1
	if ax == 0 {
		goto I
	}
	q = l
J:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	v = q
N:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = g
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + O
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + O
	m.StepsLeft = b
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = ac
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	o = w
	x = base.B2i32(w == 0)
	goto i
j:
	i = h
	A = o
	goto n
l:
	c = y
	goto m
o:
	B = ae
	goto p
q:
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn9517(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		f = i
		g = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if j == 0 {
		F = j
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aj < 0 {
		q = j
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+12)))
	m.StepsLeft = b
	return ak << 28 >> 31 & 6
v:
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	k = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn5036(m, k, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		f = k
		g = E
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5180(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = e
		g = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	l = au
	goto F
G:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = l
		g = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	r = 0
	az = m.G1
	if az == 2 {
		goto R
	}
	H = r
	I = r
S:
	aG = m.G1
	if aG == 2 {
		goto T
	}
	J = r
U:
	aN = m.G1
	if aN == 0 {
		goto V
	}
	t = H
	u = I
W:
	aP = m.G1
	L = 0
	if base.B2i32(aP == L)|base.B2i32(J == L) != 0 {
		goto X
	}
Y:
	aR = m.G1
	if aR == 0 {
		goto Z
	}
c:
	a1 = m.G1
	if a1 == 1 {
		f = q
		g = 4
		goto a
	}
	goto L
R:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aE
	goto S
aa:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	goto c
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	J = aM
	goto U
V:
	aO = m.G0
	s = aO - 16
	m.G0 = s
	m.StepsLeft = b - 1
	K = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	t = K
	u = s
	goto W
X:
	m.StepsLeft = b - 1
	Fn10145(m, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto aa
	}
	goto Y
Z:
	m.G0 = u + 16
	goto c
M:
	a3 = *(*int32)(unsafe.Add(a, _consts[45]))
	v = a3
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, v, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		f = v
		g = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, af, ag, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as int32
	var d, at, q, au, av, G, H, I, r, aw, J, ax, ay, i, az, j int32
	var aA, K, aB, aC, s, L, l, aD, t, aE, aF, aG, aH, aI, u, aJ int32
	var aK, aL, k, N, O, aM, aN, aO, aP, aQ, aR, aS, P, aT, Q, aU int32
	var n, o, aV, R, v, aW, aX, e, aY, w, S, aZ, T, U, a0, a1 int32
	var a2, a3, a4, a5, x, a6, a7, a8, V, a9, y, ba, h, bb, bc, bd int32
	var W, be, bf, p, bg, bh, bi, z, bj, A, bk, bl, bm, bn, bo, X int32
	var bp, bq, Y, Z, br, bs, bt, bu, bv, bw, bx, aa, by, bz, B, ab int32
	var C, D, bA, ac, bB, bC, bD, bE, bF, bG, bH, bI, ad, bJ, bK, bL int32
	var bM, bN, bO, E, bP, bQ, bR, f, g, bS, bT, bU, bV, bW, ae, bX int32
	var bY, bZ, b0, b1 int32
	F = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	d = F
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	q = base.B2i32(c == 0)
j:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto k
	}
	if q != 0 {
		h = c
		goto b
	}
	if c&3 != 0 {
		h = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		h = c
		goto b
	}
	H = base.B2i32(G&16415 != 16389)
l:
	if H != 0 {
		goto m
	}
	I = 1
n:
	r = 0
	aw = m.G1
	if base.B2i32(aw == r)|base.B2i32(d == r) != 0 {
		goto o
	}
	J = r
p:
	if J != 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	j = c
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	l = j
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	y = l
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	h = y
b:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	W = h
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	p = W
G:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
	z = p
K:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	E = z
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = al
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = g
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ae
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = f
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ae
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	d = as
	goto h
i:
	q = F
	goto j
k:
	H = q
	goto l
m:
	I = au
	goto n
o:
	J = I
	goto p
q:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		f = c
		g = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		W = i
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if az < 0 {
		z = i
		goto K
	}
	j = i
	goto t
u:
	m.StepsLeft = b - 1
	Fn6261(m, j)
	a = m.M
	b = m.StepsLeft
	K = 1
	aB = m.G1
	if aB == K {
		f = j
		g = K
		goto a
	}
	goto v
w:
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if !(0 <= s+1073741824) {
		l = s
		goto x
	}
	L = 1
	m.StepsLeft = b
	return s<<(uint(L)%32) | L
y:
	t = 0
	aE = m.G1
	if aE == 2 {
		goto S
	}
	k = l
	N = t
	O = t
T:
	aM = m.G1
	if aM == 2 {
		goto U
	}
	P = t
V:
	aT = m.G1
	if aT == 0 {
		goto W
	}
	n = N
	o = O
X:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(P == R) != 0 {
		goto Y
	}
	e = n
Z:
	aY = m.G1
	if aY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		f = l
		g = 2
		goto a
	}
	y = V
	goto z
S:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = aJ
	N = aK
	O = aL
	goto T
ab:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	V = 0
	goto c
U:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = aS
	goto V
W:
	Q = k >> 31
	aU = *(*int32)(unsafe.Add(a, _consts[17]))
	n = aU
	o = Q ^ k - Q
	goto X
Y:
	v = 1
	m.StepsLeft = b - 1
	aW = Fn4174(m, n, v, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == v {
		goto ab
	}
	e = aW
	goto Z
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w&16384 != 0 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = o
	T = w
	U = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = U
	if k < 0 {
		goto ae
	}
af:
	V = e
	goto c
ac:
	S = w&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	T = S
	U = o
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = T & -8193
	goto af
A:
	m.StepsLeft = b
	return y
B:
	m.StepsLeft = b - 1
	Fn5180(m, h)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		f = h
		g = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bf = *(*int32)(unsafe.Add(a, _consts[45]))
	p = bf
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		f = p
		g = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = 0
	bk = m.G1
	if bk == 2 {
		goto ag
	}
	Y = A
	Z = A
ah:
	br = m.G1
	if br == 2 {
		goto ai
	}
	aa = A
aj:
	by = m.G1
	if by == 0 {
		goto ak
	}
	C = Y
	D = Z
al:
	bA = m.G1
	ac = 0
	if base.B2i32(bA == ac)|base.B2i32(aa == ac) != 0 {
		goto am
	}
an:
	bC = m.G1
	if bC == 0 {
		goto ao
	}
d:
	bM = m.G1
	if bM == 1 {
		f = z
		g = 5
		goto a
	}
	goto M
ag:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bq
	Z = bp
	goto ah
ap:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = C
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	goto d
ai:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aa = bx
	goto aj
ak:
	bz = m.G0
	B = bz - 16
	m.G0 = B
	m.StepsLeft = b - 1
	ab = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = ab
	D = B
	goto al
am:
	m.StepsLeft = b - 1
	Fn10145(m, C)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ap
	}
	goto an
ao:
	m.G0 = D + 16
	goto d
N:
	bO = *(*int32)(unsafe.Add(a, _consts[45]))
	E = bO
	goto O
P:
	m.StepsLeft = b - 1
	Fn5036(m, E, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = E
		g = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6525(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ax, ay, az, aA, aB, j, aC, aD, aE, aF, aG, e, V, W, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, k, aO, aP, J, X, Y, aQ, aR int32
	var K, l, s, aS, aT, aU, aV, aW, t, g, h, aX, Z, aa, aY, aZ int32
	var a0, a1, a2, n, a3, a4, a5, a6, a7, L, N, u, o, ab, a8, a9 int32
	var ba, bb, bc, bd, be, O, bf, bg, ac, d, bh, ad, ae, bi, bj, v int32
	var bk, bl, bm, af, bn, ag, bo, ah, ai, bp, bq, br, bs, bt, bu, p int32
	var bv, bw, bx, aj, by, c, bz, ak, al, am, P, Q, bA, bB, bC, bD int32
	var bE, bF, bG, bH, w, bI, bJ, bK, bL, bM, bN, bO, bP, an, ao, bQ int32
	var bR, ap, bS, bT, bU, bV, bW, bX, aq, bY, bZ, b0, b1, b2, ar, as int32
	var b3, R, b4, f, S, T, x, y, b5, b6, b7, q, z, b8, at, b9 int32
	var ca, cb, U, cc, A, cd, au, ce, cf, av, cg, B, C, D, E, F int32
	var G, ch, ci, cj, ck, cl, cm, r, cn, co, cp int32
	var aw int64
	i = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	e = l0
	V = i
	W = i
	H = i
	I = i
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	k = i
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	l = V
	s = W
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	t = s
	g = H
	h = I
m:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(k == Z) != 0 {
		goto n
	}
	c = l
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	P = e
	Q = t
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	R = P
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	f = R
	S = c
	T = Q
	x = g
	y = h
b:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	q = S
	z = T
v:
	b8 = m.G1
	if z != 0 {
		goto w
	}
	at = 1
x:
	if at != 0 {
		goto y
	}
	A = f
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
	av = A
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aC
	V = aG
	W = aD
	H = aE
	I = aF
	goto g
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = G
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	m.StepsLeft = b
	return 0
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto i
j:
	aP = m.G0
	J = aP - 16
	m.G0 = J
	m.StepsLeft = b - 1
	X = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+248)))
	if aQ == 0 {
		goto D
	}
	K = 2
E:
	m.G0 = J + 16
	l = K
	s = base.B2i32(K == 2)
	goto k
D:
	aR = *(*int32)(unsafe.Add(a, uint32(Y+244)))
	K = aR
	goto E
l:
	if s != 0 {
		f = e
		S = l
		T = s
		x = H
		y = I
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aV = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = aW
	g = aT
	h = aU
	goto m
n:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	L = l
	N = t
	u = g
	o = h
	ab = aa
G:
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	O = aa
I:
	bf = m.G1
	if bf == 0 {
		goto J
	}
	d = ab
K:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(O == ad) != 0 {
		goto L
	}
	v = u
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(O == 1) != 0 {
		goto P
	}
	ag = o
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = m.G1
	if by == 1 {
		B = e
		C = l
		D = t
		E = g
		F = h
		G = 0
		goto a
	}
	c = aj
	goto o
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = a3
	N = a7
	u = a4
	o = a5
	ab = a6
	goto G
d:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ai
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	aj = 0
	goto c
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	O = be
	goto I
J:
	bg = m.G0
	ac = bg - 32
	m.G0 = ac
	d = ac
	goto K
L:
	ae = 0
	m.StepsLeft = b - 1
	bi = Fn6592(m, u, o, ae)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		ah = u
		ai = ae
		goto d
	}
	v = bi
	goto M
N:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn5254(m, 4315, d, 4316, v)
	a = m.M
	b = m.StepsLeft
	af = 1
	bn = m.G1
	if bn == af {
		ah = v
		ai = af
		goto d
	}
	ag = bm
	goto Q
R:
	m.G0 = d + 32
	aj = ag
	goto c
p:
	ak = base.B2i32(c == 10)
	if c == 10 {
		f = e
		S = c
		T = ak
		x = g
		y = h
		goto b
	}
	al = 0
	am = base.B2i32(c&1 == al)
	if am != al {
		P = am
		Q = ak
		goto q
	}
	if !(c < 0) {
		m.StepsLeft = b
		return int32(uint32(c) >> 1)
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 0 - c>>1
	m.StepsLeft = b
	return -1
r:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	w = c
T:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto U
	}
	an = 0
V:
	if base.B2i32(bI == 0)|base.B2i32(an == 0) != 0 {
		goto W
	}
	ap = w
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	b3 = m.G1
	if b3 == as {
		B = P
		C = c
		D = Q
		E = g
		F = h
		G = as
		goto a
	}
	R = ar
	goto s
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	w = bH
	goto T
Z:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ao
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aq
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aq
	ar = 0
	goto e
U:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	an = bP
	goto V
W:
	ao = 0
	m.StepsLeft = b - 1
	bQ = Fn7433(m, w, ao)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto Z
	}
	ap = bQ
	goto X
Y:
	ar = ap
	goto e
t:
	m.StepsLeft = b
	return R
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = b7
	z = base.B2i32(b6 == 0)
	goto v
w:
	at = b8
	goto x
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 2) != 0 {
		goto aa
	}
	U = f
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	A = U
	goto z
aa:
	m.StepsLeft = b - 1
	ca = Fn10161(m, q, 3094, f, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		B = f
		C = q
		D = z
		E = x
		F = y
		G = 2
		goto a
	}
	U = ca
	goto ab
ac:
	m.StepsLeft = b
	return U
A:
	au = 1
	m.StepsLeft = b - 1
	ce = Fn10161(m, q, 3094, A, au)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == au {
		B = A
		C = q
		D = z
		E = x
		F = y
		G = 3
		goto a
	}
	av = ce
	goto B
C:
	m.StepsLeft = b
	return av
}
func Fn6737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, aj, ak, al, am, c, an, ao, ap, aq, ar, as, at, l, h int32
	var K, L, N, O, P, au, av, aw, ax, ay, az, aA, v, aB, Q, w int32
	var R, x, y, n, z, j, k, d, aC, S, A, i, aD, o, B, p int32
	var T, q, U, C, V, r, s, D, aE, W, X, aF, aG, e, aH, t int32
	var Y, Z, u, aa, E, F, aI, ab, G, H, I, J, aJ, ac, aK, aL int32
	var ad, ae, af, ag, ah, aM, aN, aO, aP, aQ, aR, f, aS, aT, aU int32
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	l = l0
	h = l1
	K = g
	L = g
	N = g
	O = g
	P = g
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	v = g
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	n = K
	z = L
	j = N
	k = O
	d = P
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	A = n
	i = z
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	r = A
	s = i
	D = j
l:
	aE = m.G1
	W = 0
	if base.B2i32(aE == W)|base.B2i32(v == W) != 0 {
		goto m
	}
	e = r
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	Y = D
	Z = d
p:
	u = e
	aa = s
	E = Y
	F = Z
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	G = u
	H = aa
	I = E
	J = F
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = an
	h = at
	K = ao
	L = ap
	N = aq
	O = ar
	P = as
	goto d
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ah
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 28
	m.StepsLeft = b
	return 0
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	v = aA
	goto f
g:
	Q = 4
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(w+Q)))
	x = (R + w + 12) & 3
	if x != 0 {
		goto v
	}
	y = 0
w:
	n = base.B2i32(uint32(y^2147483647) <= uint32(h))
	z = x
	j = R
	k = w
	d = y
	goto h
v:
	y = Q - x
	goto w
i:
	if n != 0 {
		G = n
		H = z
		I = j
		J = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	A = base.B2i32(uint32(S) < uint32(d+(h+j)))
	i = S
	goto j
k:
	if A == 0 {
		goto x
	}
	o = h + 7
	B = base.B2i32(uint32(o) <= uint32(i))
	if B == 0 {
		goto y
	}
	C = i
	V = B
z:
	r = C + 12
	s = C
	D = V
	goto l
x:
	u = k
	aa = i
	E = j
	F = d
	goto q
y:
	p = i
	T = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1073741823 <= uint32(p) {
		G = o
		H = p
		I = T
		J = d
		goto a
	}
	q = p << 1
	U = base.B2i32(uint32(q) < uint32(o))
	if uint32(q) < uint32(o) {
		p = q
		T = U
		goto A
	}
	C = q
	V = U
	goto z
m:
	X = 1
	m.StepsLeft = b - 1
	aF = Fn5699(m, r, X)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == X {
		ad = r
		ae = s
		af = D
		ag = d
		ah = 0
		goto b
	}
	e = aF
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	Y = t
	Z = t
	goto p
r:
	ab = E + F
	*(*int32)(unsafe.Add(a, uint32(u+4))) = ab + h
	m.StepsLeft = b
	return u + ab + 12
s:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aK = m.G1
	if aK == ac {
		ad = G
		ae = H
		af = I
		ag = J
		ah = ac
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, g, h, c, y int32
	var z, an, ao, ap, aq, ar, as, at, A, au, av, B, C, D, E, d int32
	var aw, ax, ay, az, aA, aB, aC, o, F, G, H, I, J, K, p, q int32
	var L, r, s, i, N, O, P, aD, j, l, aE, aF, Q, R, t, S int32
	var T, u, v, w, aG, U, aH, aI, aJ, aK, aL, V, aM, aN, x, n int32
	var aO, aP, aQ, aR, aS, aT, aU, W, aV, aW, X, aX, Y, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, Z, a6, a7, a8, a9, ba, aa, ab, ac, bb, bc int32
	var bd, be, bf, bg, bh, bi, k, bj, bk, bl int32
	e = 0
	ad = m.G1
	if ad == 2 {
		goto b
	}
	g = l0
	h = l1
	c = l3
	y = e
	z = e
c:
	an = m.G1
	if an == 2 {
		goto d
	}
	A = e
e:
	au = m.G1
	if au == 0 {
		goto f
	}
	r = h
	s = c
	i = y
	N = z
	O = e
	P = e
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	u = r
	v = s
	w = N
i:
	aG = m.G1
	U = 0
	if base.B2i32(aG == U)|base.B2i32(A == U) != 0 {
		goto j
	}
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	aa = u
	ab = v
	ac = w
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ai
	h = aj
	c = ak
	y = am
	z = al
	goto c
p:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	A = at
	goto e
f:
	av = m.G0
	B = av - 16
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	if c <= 0 {
		goto q
	}
	C = c & 7
	if 8 <= uint32(c) {
		goto r
	}
	G = h
s:
	H = G
	I = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(H+16)))
	K = I - 1
	if K != 0 {
		H = J
		I = K
		goto t
	}
	p = J
	q = c
a:
	L = l2 & 2147483647
	r = p
	s = q
	i = B
	N = L
	O = l2 - 1
	P = L - 4
	goto g
q:
	p = h
	q = 0
	goto a
r:
	D = h
	E = c & 2147483640
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 16
	aw = *(*int32)(unsafe.Add(a, uint32(D+d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+d)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+d)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+d)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+d)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+d)))
	o = *(*int32)(unsafe.Add(a, uint32(aC+d)))
	F = E - 8
	if F != 0 {
		D = o
		E = F
		goto u
	}
	if C == 0 {
		p = o
		q = c
		goto a
	}
	G = o
	goto s
h:
	j = r
	l = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if l2 < 0 {
		goto w
	}
	Q = O
x:
	R = *(*int32)(unsafe.Add(a, uint32(aE+Q<<2)))
	if R != -1 {
		aa = j
		ab = l
		ac = R
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+16)))
	S = 0
	T = base.B2i32(t == S)
	if T == S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	u = t
	v = l
	w = T
	goto i
w:
	aF = *(*int32)(unsafe.Add(a, uint32(j+92)))
	Q = P + aF
	goto x
y:
	j = t
	l = l + 1
	goto v
j:
	aH = m.G1
	if aH == 2 {
		goto z
	}
	x = 25174909
	n = i
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	W = 0
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
E:
	aX = m.G1
	Y = 0
	if base.B2i32(aX == Y)|base.B2i32(W == Y) != 0 {
		goto F
	}
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
I:
	a9 = m.G1
	if a9 == 1 {
		goto p
	}
	goto k
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	aN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	x = aM
	n = aN
	goto A
J:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = n
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	goto I
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	W = aU
	goto C
D:
	aW = m.G0
	X = aW - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n
	goto E
F:
	m.StepsLeft = b - 1
	Fn5064(m, x, n)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	bc = *(*int32)(unsafe.Add(a, uint32(aa+80)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bc - ac
	m.G0 = i + 16
	goto o
}
func Fn6989(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, V, l, i int32
	var v, w, x, y, z, W, X, Y, Z, aa, ab, ac, o, ad, ae, d int32
	var A, b, p, B, C, D, j, k, e, q, af, ag, ah, n, r, s int32
	var t, u, ai, E, aj, ak, al, am, F, G, an, H, ao, ap, I, aq int32
	var ar, as, at, au, av, g, aw, ax, ay int32
	_ = aj
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	l = l0
	i = l1
	v = h
	w = h
	x = h
	y = h
	z = h
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = h
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = v
	r = w
	s = x
	t = y
	u = z
h:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(o == E) != 0 {
		goto i
	}
j:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto k
	}
	F = base.B2i32(n <= 0)
l:
	if F != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = P
	i = Q
	v = R
	w = S
	x = V
	y = T
	z = U
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 28
	m.StepsLeft = c
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto f
g:
	ae = m.G0
	d = ae - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A&32768 == 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if 128 <= uint32(b) {
		goto t
	}
	p = b
u:
	j = p
	k = p
	e = 0
a:
	q = 1
	af = (k<<(uint(q)%32) | q) << (uint(e) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-e+15))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = j
	r = ah
	s = d + (e ^ -1) + 16
	t = d
	u = e + q
	goto h
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(b)
	B = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		j = b
		k = B
		e = 1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(B)
	C = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		j = b
		k = C
		e = 2
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(C)
	D = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		j = b
		k = D
		e = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(D)
	j = b
	k = 0
	e = 4
	goto a
s:
	p = int32(uint32(A)>>16) & 15
	goto u
i:
	m.StepsLeft = c - 1
	aj = Fn9518(m, r, s, u)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		I = 0
		goto b
	}
	goto j
k:
	F = n
	goto l
m:
	G = al
	goto n
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	goto p
v:
	m.StepsLeft = c - 1
	Fn5944(m, i, 3399, l)
	a = m.M
	c = m.StepsLeft
	H = 1
	ao = m.G1
	if ao == H {
		I = H
		goto b
	}
	goto w
q:
	m.G0 = t + 16
	goto r
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, I, J, K, L, N, d, O, P, Q, R, S, T, U, V, W int32
	var f, p, i, q, r, j, x, y, z, X, Y, Z, aa, ab, ac, ad int32
	var k, ae, af, A, ag, ah, B, ai, aj, b, h, l, C, ak, al, am int32
	var D, n, an, E, ao, ap, o, aq, ar, F, as, s, at, G, t, au int32
	var av, aw, ax, ay, az, H, u, v, w, aA, aB, aC, aD, aE, aF, e int32
	var aG, aH, aI int32
	_, _ = ar, av
	g = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	p = l1
	i = l2
	q = l3
	r = l4
	j = l5
	x = g
	y = g
	z = g
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	k = g
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	b = x
	h = y
	l = z
	C = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	n = h
j:
	an = m.G1
	E = 0
	if base.B2i32(an == E)|base.B2i32(k == E) != 0 {
		goto k
	}
	o = n
l:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	s = o
b:
	at = m.G1
	if at == 0 {
		goto o
	}
	t = f
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 36
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = O
	p = W
	i = P
	q = Q
	r = R
	j = S
	x = T
	y = U
	z = V
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = w
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 36
	m.StepsLeft = c
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
	goto f
g:
	af = m.G0
	A = af - 48
	m.G0 = A
	ag = *(*int32)(unsafe.Add(a, uint32(f+40)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+380)))
	B = ah - 1
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+560)))
	b = A
	h = B
	l = aj
	C = base.B2i32(B < 0)
	goto h
i:
	if C != 0 {
		s = h
		goto b
	}
	if l&-3 == 0 {
		s = h
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	am = *(*int32)(unsafe.Add(a, uint32(al+572)))
	if am&8 != 0 {
		goto t
	}
	D = h
u:
	n = D
	goto j
t:
	D = 0
	goto u
k:
	m.StepsLeft = c - 1
	ao = Fn10287(m, n)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		u = f
		v = n
		w = 0
		goto a
	}
	o = ao
	goto l
m:
	m.StepsLeft = c - 1
	ar = Fn5990(m, l, i, o)
	a = m.M
	c = m.StepsLeft
	F = 1
	as = m.G1
	if as == F {
		u = f
		v = o
		w = F
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 28472352
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	t = b + 8
	goto p
q:
	m.StepsLeft = c - 1
	av = Fn5252(m, 3436, t, j)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		u = t
		v = s
		w = 2
		goto a
	}
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 48
	if ay != 0 {
		goto v
	}
	H = az
w:
	m.StepsLeft = c
	return H
v:
	H = 0
	goto w
}
func Fn7113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, a5, g, ad, ae, af int32
	var ag, a6, a7, a8, a9, ba, bb, bc, ah, bd, be, ai, bf, F, j, h int32
	var bg, bh, aj, G, ak, al, bi, am, bj, H, e, w, k, bk, an, I int32
	var ao, bl, x, ap, p, aq, J, c, K, L, ar, bm, as, at, au, N int32
	var av, aw, O, ax, ay, az, bn, aA, aB, bo, aC, aD, aE, P, aF, aG int32
	var Q, aH, aI, bp, bq, br, bs, q, f, aJ, aK, bt, y, R, z, bu int32
	var aL, aM, bv, bw, bx, by, bz, S, bA, bB, bC, A, i, aN, bD, bE int32
	var bF, bG, bH, bI, bJ, B, bK, bL, T, d, bM, aO, U, bN, aP, bO int32
	var bP, C, bQ, bR, bS, D, bT, bU, aQ, bV, V, bW, E, W, bX, bY int32
	var bZ, aR, b0, X, Y, Z, b1, b2, b3, b4, b5, b6, aa, b7, b8, b9 int32
	var aS, ca, ab, cb, r, s, t, cc, ac, cd, l, ce, aT, u, cf, cg int32
	var ch, aU, aV, ci, cj, ck, cl, cm, cn, co, v, cp, cq, cr int32
	n = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	g = l0
	ad = n
	ae = n
	af = n
	ag = n
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	ah = n
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	F = ae
	j = af
	h = ag
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	aj = F
o:
	G = g
	ak = ad
	al = aj
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto q
	}
	e = G
	w = ak
	k = al
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	y = e
	R = w
	z = k
t:
	bu = m.G1
	aL = 0
	if base.B2i32(bu == aL)|base.B2i32(ah == aL) != 0 {
		goto u
	}
	ab = y
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	r = ab
	s = R
	t = z
b:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	aT = r
y:
	u = aT
c:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	aU = u
A:
	aV = aU
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = a1
	ad = a5
	ae = a4
	af = a2
	ag = a3
	goto i
D:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	m.StepsLeft = b
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto k
l:
	be = m.G0
	ai = be - 16
	m.G0 = ai
	bf = *(*int32)(unsafe.Add(a, _consts[49]))
	F = base.B2i32(g == 0)
	j = ai
	h = bf
	goto m
n:
	if F != 0 {
		u = g
		goto c
	}
	bh = base.B2i32(g == h)
	if g == h {
		u = g
		goto c
	}
	aj = bh
	goto o
q:
	am = G + 4
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	H = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	e = H
	w = base.B2i32(H == 0)
	k = am
	goto r
s:
	if w != 0 {
		r = e
		s = w
		t = k
		goto b
	}
	an = e & 3
	if an != 0 {
		r = e
		s = an
		t = k
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I&31 != 5 {
		r = e
		s = I
		t = k
		goto b
	}
	ao = e + 16
	if I&8192 != 0 {
		goto E
	}
	x = ao
F:
	ap = 25377805
	p = 0
	aq = int32(*(*int8)(unsafe.Add(a, _consts[50])))
	J = aq & 255
	if J == p {
		goto G
	}
	m.StepsLeft = b - 1
	c = Fn12667(m, x, aq)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		q = p
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if K == 0 {
		goto H
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if L == 0 {
		q = p
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ar == 0 {
		goto I
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if az == 0 {
		q = p
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if bn == 0 {
		goto J
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bp == 0 {
		q = p
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bq == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bs = Fn12687(m, c, ap)
	a = m.M
	b = m.StepsLeft
	q = bs
d:
	f = q
a:
	if f == 0 {
		r = e
		s = f
		t = k
		goto b
	}
	aJ = f + 4
	aK = x - aJ
	bt = *(*int32)(unsafe.Add(a, uint32(e+12)))
	y = aK + bt
	R = aK
	z = aJ
	goto t
E:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	x = bl
	goto F
G:
	f = x
	goto a
H:
	f = c
	goto a
I:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = 8
	at = bm<<(uint(as)%32) | L
	au = J<<(uint(as)%32) | K
	if at == au {
		goto L
	}
	N = c
	av = at
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	if O == 0 {
		goto N
	}
	ax = av<<8&65280 | O
	if ax != au {
		N = aw
		av = ax
		goto M
	}
N:
	if O&255 != 0 {
		goto O
	}
	ay = 0
P:
	f = ay
	goto a
L:
	f = c
	goto a
O:
	ay = aw
	goto P
J:
	aA = 8
	aB = 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aC = 24
	aD = az<<(uint(aA)%32) | L<<(uint(aB)%32) | bo<<(uint(aC)%32)
	aE = K<<(uint(aB)%32) | J<<(uint(aC)%32) | ar<<(uint(aA)%32)
	if aD == aE {
		goto Q
	}
	P = c
	aF = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	if Q == 0 {
		goto S
	}
	aH = (aF | Q) << 8
	if aH != aE {
		P = aG
		aF = aH
		goto R
	}
S:
	if Q != 0 {
		goto T
	}
	aI = 0
U:
	f = aI
	goto a
Q:
	f = c
	goto a
T:
	aI = aG
	goto U
K:
	m.StepsLeft = b - 1
	br = Fn12686(m, c, ap)
	a = m.M
	b = m.StepsLeft
	f = br
	goto a
u:
	aM = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	A = z
	i = y
	aN = aM
W:
	bD = m.G1
	if bD == 2 {
		goto X
	}
	B = aM
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	d = aN
aa:
	bM = m.G1
	if bM == 0 {
		goto ab
	}
	U = A
ac:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(B == aP) != 0 {
		goto ad
	}
ae:
	bP = m.G1
	if bP == 0 {
		goto af
	}
	C = U
f:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	D = C
ah:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(B == 1) != 0 {
		goto ai
	}
	V = D
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	E = V
	W = i
al:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(B == 2) != 0 {
		goto am
	}
	aR = E
an:
	b0 = m.G1
	if b0 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G1
	if ca == 1 {
		goto D
	}
	ab = aS
	goto v
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	A = bA
	i = bC
	aN = bB
	goto W
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aS = 0
	goto g
X:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	B = bJ
	goto Y
Z:
	bL = m.G0
	T = bL - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 1610612736
	d = T
	goto aa
ab:
	if A != 0 {
		C = A
		goto f
	}
	aO = 25404065
	if i == 0 {
		C = aO
		goto f
	}
	U = aO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		X = U
		Y = i
		Z = 0
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(bS)
	D = d + 4
	goto ah
ai:
	m.StepsLeft = b - 1
	bU = Fn9477(m, D)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bV = m.G1
	if bV == aQ {
		X = D
		Y = i
		Z = aQ
		goto e
	}
	V = bU
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	E = d + 4
	W = d + 30
	goto al
am:
	m.StepsLeft = b - 1
	bY = Fn9451(m, 28507696, E, W)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		X = E
		Y = W
		Z = 2
		goto e
	}
	aR = bY
	goto an
ao:
	m.G0 = d + 32
	aS = aR
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	aV = ab
	goto B
x:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ac+86))))
	if cd&32 == 0 {
		u = ac
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(ac+104)))
	if l == 0 {
		u = l
		goto c
	}
	ce = base.B2i32(l != h)
	if l != h {
		G = l
		ak = s
		al = ce
		goto p
	}
	aT = l
	goto y
z:
	cg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+32)))
	aU = ch
	goto A
C:
	m.G0 = j + 16
	m.StepsLeft = b
	return aV
}
func Fn7222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, ai, g, aj, ak, al, am, an, d, I, h, J int32
	var i, ao, ap, aq, ar, as, at, au, e, av, aw, K, ax, u, v, ay int32
	var az, C, D, L, N, O, aA, P, Q, w, aB, R, S, aC, aD, j int32
	var aE, k, E, aF, T, c, aG, F, aH, aI, x, aJ, aK, aL, l, y int32
	var n, aM, aN, aO, z, aP, U, aQ, aR, aS, aT, aU, aV, aW, aX, G int32
	var aY, aZ, a0, a1, a2, a3, a4, V, a5, W, a6, H, a7, X, Y, a8 int32
	var a9, ba, bb, bc, bd, be, Z, bf, bg, bh, bi, bj, bk, bl, A, aa int32
	var ab, ac, bm, bn, bo, ad, B, bp, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	f = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	d = l0
	I = f
	h = f
	J = f
	i = f
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	e = f
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	u = I
	v = J
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	w = u
k:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(e == R) != 0 {
		goto l
	}
	j = d
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	k = j
	E = w
c:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	c = E
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	x = k
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	l = x
	y = h
	n = i
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	z = y
v:
	aP = m.G1
	if z != 0 {
		goto w
	}
	U = 1
x:
	if U == 0 {
		B = l
		goto b
	}
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	A = l
	aa = c
	ab = z
	ac = n
B:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	ad = A
D:
	B = ad
b:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aj
	I = an
	h = am
	J = ak
	i = al
	goto e
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	e = au
	goto g
h:
	aw = m.G0
	K = aw - 16
	m.G0 = K
	ax = *(*int32)(unsafe.Add(a, _consts[35]))
	u = ax
	v = K
	goto i
j:
	if u != 0 {
		k = d
		E = u
		goto c
	}
	az = m.G0
	C = 16
	D = az - C
	m.G0 = D
	m.StepsLeft = b - 1
	L = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L+28)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(N+C)))
	P = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	m.G0 = D + C
	Q = base.B2i32(P == O)
	if P == O {
		k = d
		E = Q
		goto c
	}
	w = Q
	goto k
l:
	S = 1
	m.StepsLeft = b - 1
	aC = Fn8404(m, d, S)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == S {
		o = d
		p = w
		q = h
		r = i
		s = 0
		goto a
	}
	j = aC
	goto m
n:
	if j&1 == 0 {
		A = j
		aa = w
		ab = h
		ac = i
		goto B
	}
	B = j >> 1
	goto b
o:
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	c = T
	goto p
q:
	F = 1
	m.StepsLeft = b - 1
	aH = Fn7216(m, c, k, F, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == F {
		o = k
		p = c
		q = h
		r = i
		s = F
		goto a
	}
	x = aH
	goto r
s:
	if x != 6 {
		B = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+76)))
	aL = *(*int32)(unsafe.Add(a, _consts[55]))
	l = 6
	y = aK
	n = aL
	goto t
u:
	m.StepsLeft = b - 1
	aN = Fn7598(m, y, n)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		o = l
		p = c
		q = y
		r = n
		s = 2
		goto a
	}
	z = aN
	goto v
w:
	U = aP
	goto x
y:
	aR = m.G1
	if aR == 2 {
		goto F
	}
	G = c
G:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	V = 0
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	H = G
K:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(V == X) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
O:
	bk = m.G1
	if bk == 1 {
		o = l
		p = c
		q = z
		r = n
		s = 3
		goto a
	}
	goto z
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	G = aX
	goto G
P:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + Z
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = H
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + Z
	goto O
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = a4
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(W+16))) = 6
	a6 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	H = a6
	goto K
L:
	Y = 1
	m.StepsLeft = b - 1
	Fn12361(m, H, Y)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	bn = Fn7407(m, A)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		o = A
		p = aa
		q = ab
		r = ac
		s = 4
		goto a
	}
	ad = bn
	goto D
E:
	m.G0 = v + 16
	m.StepsLeft = b
	return B
}
func Fn7279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, e, f, K, L int32
	var N, ak, al, am, an, ao, ap, aq, g, ar, as, y, at, au, O, j int32
	var d, u, av, P, aw, ax, ay, az, Q, h, aA, R, aB, aC, c, aD int32
	var aE, S, aF, aG, T, k, l, aH, aI, aJ, z, aK, aL, aM, aN, aO int32
	var v, aP, aQ, aR, aS, A, B, U, V, aT, aU, aV, aW, aX, aY, aZ int32
	var W, a0, a1, w, a2, C, D, E, a3, X, Y, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, x, bd, be, bf, bg, bh, bi, bj, Z, F, bk, G int32
	var H, I, bl, bm, J, bn, bo, bp, n, o, p, q, r, bq, br, bs int32
	var bt, bu, bv, s, bw, bx, by int32
	_, _ = aE, a4
	t = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = l0
	f = l1
	K = t
	L = t
	N = t
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	g = t
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	j = K
	d = L
	u = N
j:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(g == P) != 0 {
		goto k
	}
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	h = j
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	c = e
p:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	k = f
	l = d
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Z = c
z:
	F = Z
b:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	G = F
	H = k
	I = l
c:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	J = G
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = af
	f = aj
	K = ag
	L = ah
	N = ai
	goto f
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = u
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	m.StepsLeft = b
	return
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = aq
	goto h
i:
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	y = e + 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if at&32 != 0 {
		goto G
	}
	O = y
H:
	j = y
	d = as
	u = O
	goto j
G:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	O = au
	goto H
k:
	m.StepsLeft = b - 1
	Fn7273(m, d, f)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		n = e
		o = f
		p = j
		q = d
		r = 0
		goto a
	}
	goto l
m:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ay&32 != 0 {
		goto I
	}
	Q = j
J:
	h = base.B2i32(Q != u)
	goto n
I:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = az
	goto J
o:
	if h != 0 {
		G = e
		H = f
		I = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aB = base.B2i32(d != R)
	if d != R {
		G = aB
		H = f
		I = d
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	c = aC
	goto p
q:
	m.StepsLeft = b - 1
	aE = Fn9518(m, c, u, d)
	a = m.M
	b = m.StepsLeft
	S = 1
	aF = m.G1
	if aF == S {
		n = c
		o = f
		p = h
		q = d
		r = S
		goto a
	}
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	k = base.B2i32(T == 0)
	l = T
	goto t
u:
	if k != 0 {
		F = c
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aI < 1024 {
		F = c
		goto b
	}
	goto v
w:
	z = 0
	aK = m.G1
	if aK == 2 {
		goto K
	}
	A = l
	B = c
	U = z
	V = z
L:
	aT = m.G1
	if aT == 2 {
		goto M
	}
	W = z
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	C = B
	D = U
	E = V
P:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(W == X) != 0 {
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
d:
	bg = m.G1
	if bg == 1 {
		n = c
		o = k
		p = h
		q = l
		r = 2
		goto a
	}
	goto x
K:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	A = aP
	B = aQ
	U = aS
	V = aR
	goto L
T:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = D
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto d
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = aZ
	goto N
O:
	a1 = m.G0
	w = a1 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = B
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
	C = a2
	D = w + 12
	E = w
	goto P
Q:
	Y = 1
	m.StepsLeft = b - 1
	a4 = Fn10953(m, A, C, Y, D)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Y {
		goto T
	}
	goto R
S:
	m.G0 = E + 16
	goto d
y:
	m.StepsLeft = b - 1
	bi = Fn9476(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		n = c
		o = k
		p = h
		q = l
		r = 3
		goto a
	}
	Z = bi
	goto z
A:
	m.StepsLeft = b
	return
B:
	bm = *(*int32)(unsafe.Add(a, _consts[56]))
	J = bm
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25222465, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = J
		o = H
		p = h
		q = I
		r = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7384(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c, ah, ai, a1, a2, a3 int32
	var a4, a5, a6, a7, g, a8, a9, aj, p, d, ba, bb, q, bc, ak, al int32
	var bd, be, bf, bg, bh, L, bi, bj, bk, h, N, am, bl, bm, bn, bo int32
	var bp, bq, br, an, bs, i, bt, ao, ap, bu, bv, r, bw, aq, bx, by int32
	var s, bz, bA, bB, bC, bD, bE, O, bF, bG, bH, P, bI, t, bJ, ar int32
	var as, bK, bL, at, au, bM, bN, u, bO, av, bP, bQ, bR, bS, bT, Q int32
	var bU, bV, bW, j, R, aw, bX, bY, bZ, b0, b1, b2, b3, ax, b4, k int32
	var b5, ay, az, b6, b7, v, b8, aA, b9, ca, w, cb, cc, cd, ce, cf int32
	var cg, S, ch, ci, cj, T, aB, ck, x, cl, aC, cm, e, cn, y, co int32
	var cp, cq, cr, cs, ct, z, cu, cv, cw, cx, A, U, V, W, cy, cz int32
	var cA, cB, cC, cD, cE, cF, aD, aE, cG, cH, aF, cI, cJ, cK, cL, cM int32
	var cN, cO, B, cP, cQ, cR, aG, cS, l, cT, aH, X, C, cU, Y, aI int32
	var cV, cW, Z, cX, aa, cY, cZ, c0, c1, c2, n, c3, c4, c5, c6, c7 int32
	var D, E, ab, aJ, ac, c8, c9, da, db, dc, dd, de, ad, df, dg, aK int32
	var f, dh, aL, di, dj, ae, dk, dl, aM, aN, af, dm, aO, dn, do, aP int32
	var aQ, aR, aS, dp, dq, dr, ds, dt, du, o, dv, dw, dx, dy, dz, F int32
	var G, H, I, dA, dB, dC, dD, dE, dF, ag, dG, dH, dI int32
	J = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	c = l0
	ah = J
	ai = J
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	g = J
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	p = ah
	d = ai
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	q = p
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(g == ak) != 0 {
		goto r
	}
	t = q
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	as = t
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	u = as
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	x = u
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	e = x
a:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	y = e
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	l = y
D:
	cT = m.G1
	if cT != 0 {
		goto E
	}
	if l == 10 {
		Y = c
		aI = l
		goto F
	}
	aH = base.B2i32(l&-3 != 0)
G:
	X = l
	C = aH
g:
	cU = m.G1
	if cU == 0 {
		goto H
	}
	Y = C
	aI = X
F:
	cV = m.G1
	if cV == 0 {
		goto I
	}
	Z = d
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	ah = a0
	ai = aZ
	goto k
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = I
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = H
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto m
n:
	a9 = m.G0
	aj = a9 - 16
	m.G0 = aj
	p = base.B2i32(c&1 == 0)
	d = aj
	goto o
p:
	if p != 0 {
		as = p
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, _consts[17]))
	q = bb
	goto q
r:
	al = 0
	bd = m.G1
	if bd == 2 {
		goto N
	}
	h = q
	N = 60
	am = al
O:
	bl = m.G1
	if bl == 2 {
		goto P
	}
	an = al
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	i = am
S:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(an == ao) != 0 {
		goto T
	}
	r = h
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		F = c
		G = q
		H = d
		I = 0
		goto b
	}
	t = P
	goto s
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	h = bi
	N = bj
	am = bk
	goto O
W:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ap
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	P = 0
	goto c
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	an = br
	goto Q
R:
	if h != 0 {
		i = 0
		goto S
	}
	P = 1
	goto c
T:
	ap = 0
	m.StepsLeft = b - 1
	bu = Fn10825(m, h, N, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto W
	}
	r = bu
	goto U
V:
	if r == 0 {
		s = i
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aq == 0 {
		s = i
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bx&15 == 7 {
		s = i
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(uint32(by)>>20) & 1
d:
	P = s
	goto c
t:
	ar = base.B2i32(t == 0)
	if t == 0 {
		e = ar
		goto a
	}
	X = ar
	C = int32(uint32(c) >> 31)
	goto g
v:
	bL = base.B2i32(c == 0)
	if c == 0 {
		e = bL
		goto a
	}
	at = c & 2
	if at != 0 {
		e = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		e = bM
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	u = bN
	goto w
x:
	av = 0
	bP = m.G1
	if bP == 2 {
		goto X
	}
	j = u
	R = 60
	aw = av
Y:
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	ax = av
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	k = aw
ac:
	b5 = m.G1
	ay = 0
	if base.B2i32(b5 == ay)|base.B2i32(ax == ay) != 0 {
		goto ad
	}
	v = j
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	ck = m.G1
	if ck == aB {
		F = c
		G = u
		H = d
		I = aB
		goto b
	}
	x = T
	goto y
X:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j = bU
	R = bV
	aw = bW
	goto Y
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = az
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	T = 0
	goto e
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ax = b3
	goto aa
ab:
	if j != 0 {
		k = 0
		goto ac
	}
	T = 1
	goto e
ad:
	az = 0
	m.StepsLeft = b - 1
	b6 = Fn10825(m, j, R, az)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ag
	}
	v = b6
	goto ae
af:
	if v == 0 {
		w = k
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aA == 0 {
		w = k
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if b9&15 == 7 {
		w = k
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(uint32(ca)>>20) & 1
f:
	T = w
	goto e
z:
	aC = base.B2i32(x == 0)
	if x == 0 {
		e = aC
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = aC
	C = base.B2i32(cm&32 == 0)
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	y = d + 12
	goto B
C:
	cp = m.G1
	if cp == 2 {
		goto ah
	}
	A = c
	U = 60
	V = 1
	W = y
ai:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	aD = 0
ak:
	if base.B2i32(cy == 0)|base.B2i32(aD == 0) != 0 {
		goto al
	}
	aF = A
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cS = m.G1
	if cS == 1 {
		F = c
		G = y
		H = d
		I = 2
		goto b
	}
	l = aG
	goto D
ah:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cu
	U = cv
	V = cw
	W = cx
	goto ai
ao:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aE
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aG = 0
	goto h
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aD = cF
	goto ak
al:
	aE = 0
	m.StepsLeft = b - 1
	cG = Fn10849(m, A, U, V, W, 10, aE)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ao
	}
	aF = cG
	goto am
an:
	aG = aF
	goto h
E:
	aH = c
	goto G
H:
	m.G0 = d + 16
	m.StepsLeft = b
	return C
I:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = cW
	goto J
K:
	aa = 0
	cY = m.G1
	if cY == 2 {
		goto ap
	}
	D = Y
	E = Z
	ab = 25226087
	aJ = aa
	ac = aa
aq:
	c8 = m.G1
	if c8 == 2 {
		goto ar
	}
	ad = aa
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	f = aJ
au:
	dh = m.G1
	aL = 0
	if base.B2i32(dh == aL)|base.B2i32(ad == aL) != 0 {
		goto av
	}
	ae = E
aw:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
	aN = D
	af = ac
ay:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ad == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
aC:
	dy = m.G1
	if dy == 1 {
		F = Y
		G = aI
		H = Z
		I = 3
		goto b
	}
	goto L
ap:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = c3
	E = c7
	ab = c4
	aJ = c5
	ac = c6
	goto aq
i:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aS
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aR
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	goto aC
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
	aK = dg - 16
	m.G0 = aK
	f = aK
	goto au
av:
	m.StepsLeft = b - 1
	di = Fn4455(m, E)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aP = D
		aQ = E
		aR = ac
		aS = 0
		goto i
	}
	ae = di
	goto aw
ax:
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aM = Fn7579(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
	af = dl
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25207686, f)
	a = m.M
	b = m.StepsLeft
	aO = 1
	dn = m.G1
	if dn == aO {
		aP = aN
		aQ = ae
		aR = af
		aS = aO
		goto i
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ag, ah, ai, aj, ak, p, al, am, an, ao, g, c, L, N, ap int32
	var aq, ar, as, at, au, av, h, aw, ax, O, q, d, ay, P, az, Q int32
	var aA, aB, z, aC, e, aD, r, aE, R, S, T, A, aF, aG, U, aH int32
	var B, aI, f, s, aJ, t, aK, V, aL, aM, aN, aO, aP, i, aQ, aR int32
	var aS, aT, aU, u, C, v, D, E, aV, aW, aX, aY, aZ, a0, a1, F int32
	var a2, W, a3, a4, G, a5, a6, H, a7, a8, X, a9, Y, ba, Z, aa int32
	var ab, bb, bc, bd, be, bf, bg, j, bh, bi, bj, ac, bk, I, bl, w int32
	var bm, ad, bn, bo, J, bp, bq, ae, br, bs, af, K, bt, k, l, n int32
	var o, bu, bv, bw, bx, by, bz, x, bA, bB, bC int32
	y = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	g = l0
	c = l1
	L = y
	N = y
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	h = y
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	q = L
	d = N
k:
	ay = m.G1
	if q != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
	e = g
o:
	aD = m.G1
	if aD != 0 {
		goto p
	}
	r = base.B2i32(e == 0)
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	A = r
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	B = e
u:
	aI = m.G1
	if aI == 0 {
		K = B
		goto c
	}
	f = B
	s = A
b:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	t = s
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	I = t
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	w = I
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	J = c
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	af = f
G:
	K = af
c:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = al
	c = ao
	L = am
	N = an
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = o
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto i
j:
	ax = m.G0
	O = ax - 32
	m.G0 = O
	q = base.B2i32(g&1 == 0)
	d = O
	goto k
l:
	P = ay
	goto m
n:
	az = m.G1
	Q = 0
	if base.B2i32(az == Q)|base.B2i32(h == Q) != 0 {
		goto I
	}
	z = g
J:
	aC = m.G1
	if aC == 0 {
		K = z
		goto c
	}
	e = z
	goto o
I:
	m.StepsLeft = b - 1
	aA = Fn7424(m, g, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		k = g
		l = c
		n = q
		o = 0
		goto a
	}
	z = aA
	goto J
p:
	r = q
	goto q
r:
	if r != 0 {
		f = e
		s = r
		goto b
	}
	R = e & 2
	if R != 0 {
		f = e
		s = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = base.B2i32(S&31 != 10)
	if S&31 != 10 {
		f = e
		s = T
		goto b
	}
	A = T
	goto s
t:
	m.StepsLeft = b - 1
	aG = Fn4261(m, e, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		k = e
		l = c
		n = A
		o = U
		goto a
	}
	B = aG
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3697
	t = d + 24
	goto w
x:
	V = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	u = 3556
	C = c
	v = f
	D = t
	E = V
L:
	aV = m.G1
	if aV == 2 {
		goto M
	}
	F = V
N:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(F == W) != 0 {
		goto O
	}
	G = v
P:
	a5 = m.G1
	if a5 == 0 {
		goto Q
	}
	H = E
R:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(F == 1) != 0 {
		goto S
	}
	Y = u
T:
	ba = m.G1
	if ba == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G1
	if bk == 1 {
		k = f
		l = c
		n = t
		o = 2
		goto a
	}
	I = ac
	goto y
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = aQ
	C = aU
	v = aR
	D = aS
	E = aT
	goto L
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ac = 0
	goto d
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	F = a1
	goto N
O:
	m.StepsLeft = b - 1
	a3 = Fn5651(m, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Z = v
		aa = E
		ab = 0
		goto e
	}
	G = a3
	goto P
Q:
	m.StepsLeft = b - 1
	a6 = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	H = a6
	goto R
S:
	m.StepsLeft = b - 1
	a8 = Fn10206(m, u, C, G, D, 0, H)
	a = m.M
	b = m.StepsLeft
	X = 1
	a9 = m.G1
	if a9 == X {
		Z = G
		aa = H
		ab = X
		goto e
	}
	Y = a8
	goto T
U:
	ac = Y
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	w = d + 16
	goto A
B:
	ad = 1
	m.StepsLeft = b - 1
	bn = Fn10834(m, c, 42, ad, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ad {
		k = f
		l = c
		n = w
		o = 3
		goto a
	}
	J = bn
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	goto E
F:
	ae = 1
	m.StepsLeft = b - 1
	br = Fn10834(m, f, 45, ae, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == ae {
		k = f
		l = J
		n = w
		o = 4
		goto a
	}
	af = br
	goto G
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return K
}
func Fn7451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, d, c, ag, ah, aZ int32
	var a0, a1, a2, a3, a4, a5, f, a6, a7, ai, x, g, a8, a9, K, ba int32
	var bb, L, N, bc, aj, y, bd, be, bf, bg, bh, j, bi, bj, bk, bl int32
	var bm, h, z, ak, al, am, bn, bo, bp, bq, br, bs, bt, O, bu, bv int32
	var e, an, k, A, B, bw, ao, bx, by, l, bz, P, bA, Q, C, bB int32
	var bC, ap, D, aq, bD, R, bE, bF, S, bG, ar, as, at, bH, au, av int32
	var aw, bI, bJ, bK, bL, bM, bN, n, bO, bP, bQ, ax, bR, E, bS, ay int32
	var T, bT, i, bU, az, bV, bW, bX, bY, bZ, o, b0, b1, b2, b3, b4 int32
	var F, U, G, V, W, b5, b6, b7, b8, b9, ca, cb, X, cc, aA, cd int32
	var ce, Y, cf, cg, Z, ch, ci, aB, cj, aC, ck, aD, aE, aF, cl, cm int32
	var cn, co, cp, cq, p, cr, cs, ct, aG, aH, cu, q, cv, cw, r, cx int32
	var aI, cy, cz, cA, aa, cB, H, cC, aJ, cD, cE, ab, cF, ac, ad, ae int32
	var cG, aK, cH, cI, cJ, cK, cL, cM, cN, aL, cO, cP, cQ, cR, cS, cT int32
	var cU, aM, cV, cW, af, cX, aN, aO, cY, cZ, c0, c1, c2, c3, c4, aP int32
	var c5, c6, c7, c8, c9, da, db, s, t, u, v, dc, dd, de, df, dg int32
	var dh, I, di, dj, dk int32
	J = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	d = l0
	c = l1
	ag = J
	ah = J
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	f = J
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	x = ag
	g = ah
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	K = x
p:
	ba = m.G1
	if ba|K == 0 {
		goto q
	}
	N = K
r:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(f == aj) != 0 {
		goto s
	}
	E = N
t:
	bS = m.G1
	if E != 0 {
		goto u
	}
	ay = 1
v:
	if ay == 0 {
		ac = d
		ad = c
		ae = E
		goto c
	}
	T = E
d:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	i = T
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	q = d
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	r = c
B:
	cx = m.G1
	if r != 0 {
		goto C
	}
	aI = 1
D:
	if aI != 0 {
		goto E
	}
	H = r
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	ab = H
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	ac = q
	ad = ab
	ae = i
c:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	db = m.G1
	if db == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aV
	c = aY
	ag = aW
	ah = aX
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = v
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	m.StepsLeft = b
	return 0
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto l
m:
	a7 = m.G0
	ai = a7 - 16
	m.G0 = ai
	x = base.B2i32(c == 1)
	g = ai
	goto n
o:
	if x != 0 {
		ac = d
		ad = c
		ae = x
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	K = a9 & 32
	goto p
q:
	bb = base.B2i32(c == 0)
	if c == 0 {
		T = bb
		goto d
	}
	L = c & 3
	if L != 0 {
		T = L
		goto d
	}
	N = L
	goto r
s:
	y = 0
	bd = m.G1
	if bd == 2 {
		goto M
	}
	h = 1
	z = c
	ak = y
	al = y
	am = y
N:
	bn = m.G1
	if bn == 2 {
		goto O
	}
	O = y
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
	k = ak
	A = al
	B = am
R:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(O == ao) != 0 {
		goto S
	}
	l = A
T:
	bz = m.G1
	if bz != 0 {
		goto U
	}
	P = base.B2i32(l == 0)
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	aq = l
X:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(O == 1) != 0 {
		goto Y
	}
	S = h
Z:
	bG = m.G1
	if bG != 0 {
		goto aa
	}
	if S&-3 != 0 {
		goto ab
	}
	ar = 0
ac:
	as = ar
ad:
	at = as
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		s = d
		t = c
		u = N
		v = 0
		goto a
	}
	E = ax
	goto t
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = bi
	z = bm
	ak = bj
	al = bk
	am = bl
	goto N
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = av
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ax = 0
	goto e
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	O = bt
	goto P
Q:
	bv = m.G0
	e = bv - 32
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 303130
	k = e
	A = an
	B = e + 8
	goto R
S:
	m.StepsLeft = b - 1
	bx = Fn10833(m, A, h, 140, B)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		au = A
		av = B
		aw = 0
		goto f
	}
	l = bx
	goto T
U:
	P = B
	goto V
W:
	if P != 0 {
		D = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if Q == 0 {
		D = Q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB&15 != 1 {
		D = C
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if bC != 3678 {
		D = C
		goto b
	}
	if h == z {
		goto ag
	}
	ap = 0
ah:
	at = ap
	goto ae
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	aq = D
	goto X
ag:
	ap = 6
	goto ah
Y:
	R = 1
	m.StepsLeft = b - 1
	bE = Fn10834(m, h, 140, R, k)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == R {
		au = aq
		av = P
		aw = R
		goto f
	}
	S = bE
	goto Z
aa:
	as = S
	goto ad
ab:
	ar = 6
	goto ac
af:
	m.G0 = k + 32
	ax = at
	goto e
u:
	ay = bS
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 47
	i = g + 8
	goto x
y:
	az = 0
	bV = m.G1
	if bV == 2 {
		goto ai
	}
	F = 3556
	U = c
	G = d
	V = i
	W = az
aj:
	b5 = m.G1
	if b5 == 2 {
		goto ak
	}
	X = az
al:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(X == aA) != 0 {
		goto am
	}
	Y = G
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	Z = W
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
	aC = F
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = 1
	cu = m.G1
	if cu == aH {
		s = d
		t = c
		u = i
		v = aH
		goto a
	}
	q = aG
	goto z
ai:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = b0
	U = b4
	G = b1
	V = b2
	W = b3
	goto aj
h:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aF
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aE
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 20
	aG = 0
	goto g
ak:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	X = cb
	goto al
am:
	m.StepsLeft = b - 1
	cd = Fn5651(m, G)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aD = G
		aE = W
		aF = 0
		goto h
	}
	Y = cd
	goto an
ao:
	m.StepsLeft = b - 1
	cg = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	Z = cg
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn10206(m, F, U, Y, V, 0, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cj = m.G1
	if cj == aB {
		aD = Y
		aE = Z
		aF = aB
		goto h
	}
	aC = ci
	goto ar
as:
	aG = aC
	goto g
A:
	cw = *(*int32)(unsafe.Add(a, _consts[59]))
	r = cw
	goto B
C:
	aI = cx
	goto D
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 2) != 0 {
		goto at
	}
	aa = r
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
aw:
	H = aa
	goto F
at:
	m.StepsLeft = b - 1
	cz = Fn9946(m, 25214350, 5)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = q
		t = r
		u = i
		v = 2
		goto a
	}
	aa = cz
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[59])) = aa
	goto aw
G:
	aJ = 0
	m.StepsLeft = b - 1
	cD = Fn10834(m, q, H, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		s = q
		t = H
		u = i
		v = 3
		goto a
	}
	ab = cD
	goto H
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return ab
J:
	aK = 0
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	aL = aK
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	aM = aK
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	af = aL
aC:
	cX = m.G1
	aN = 0
	if base.B2i32(cX == aN)|base.B2i32(aM == aN) != 0 {
		goto aD
	}
aE:
	cZ = m.G1
	if cZ == 0 {
		goto aF
	}
aG:
	da = m.G1
	if da == 1 {
		s = ac
		t = ad
		u = ae
		v = 4
		goto a
	}
	goto K
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aL = cN
	goto ay
aH:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aO
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + aP
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = af
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + aP
	goto aG
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aA
aB:
	cW = *(*int32)(unsafe.Add(a, _consts[57]))
	af = cW
	goto aC
aD:
	aO = 0
	m.StepsLeft = b - 1
	Fn5036(m, af, 25341776, aO)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) < c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn4236(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J == -1 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	aB = aA
	aC = aA
	ad = ac
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	e = aB
	p = ad
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	aB = cs
	aC = ct
	ad = ba
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	e = U
	p = ae
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn12600(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn4232(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn4193(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn4236(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q == 3 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn7389(m, h, d, 62)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
aA:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = av
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 0
	m.StepsLeft = b - 1
	b5 = Fn4241(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aA
	}
	aw = b5
	goto ay
az:
	ay = aw
	goto g
K:
	m.StepsLeft = b
	return B
}
func Fn7464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) <= c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn4236(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J != 3 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	aB = aA
	aC = aA
	ad = ac
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	e = aB
	p = ad
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	aB = cs
	aC = ct
	ad = ba
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	e = U
	p = ae
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn12600(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn4232(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn4193(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn4236(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q&-3 == 1 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn7389(m, h, d, 139)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
aA:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 1
	m.StepsLeft = b - 1
	b5 = Fn4241(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == av {
		goto aA
	}
	aw = b5
	goto ay
az:
	ay = aw
	goto g
K:
	m.StepsLeft = b
	return B
}
func Fn7497(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aU, aV, aW, aX, aY, K, aZ, a0, a1, c, ah, ai, a2, a3, a4 int32
	var a5, a6, a7, a8, g, a9, ba, aj, p, d, bb, bc, q, bd, ak, al int32
	var be, bf, bg, bh, bi, L, bj, bk, bl, h, N, am, bm, bn, bo, bp int32
	var bq, br, bs, an, bt, i, bu, ao, ap, bv, bw, r, bx, aq, by, bz int32
	var s, bA, bB, bC, bD, bE, bF, O, bG, bH, bI, P, bJ, t, bK, ar int32
	var as, bL, bM, at, au, bN, bO, u, bP, av, bQ, bR, bS, bT, bU, Q int32
	var bV, bW, bX, j, R, aw, bY, bZ, b0, b1, b2, b3, b4, ax, b5, k int32
	var b6, ay, az, b7, b8, v, b9, aA, ca, cb, w, cc, cd, ce, cf, cg int32
	var ch, S, ci, cj, ck, T, aB, cl, x, cm, aC, cn, e, co, y, cp int32
	var cq, cr, cs, ct, cu, z, cv, cw, cx, cy, A, U, V, W, cz, cA int32
	var cB, cC, cD, cE, cF, cG, aD, aE, cH, cI, aF, cJ, cK, cL, cM, cN int32
	var cO, cP, B, cQ, cR, cS, aG, cT, l, cU, aH, X, C, cV, aI, Y int32
	var aJ, cW, cX, Z, cY, aa, cZ, c0, c1, c2, c3, n, c4, c5, c6, c7 int32
	var c8, D, E, ab, aK, ac, c9, da, db, dc, dd, de, df, ad, dg, dh int32
	var aL, f, di, aM, dj, dk, ae, dl, dm, aN, aO, af, dn, aP, do, dp int32
	var aQ, aR, aS, aT, dq, dr, ds, dt, du, dv, o, dw, dx, dy, dz, dA int32
	var F, G, H, I, dB, dC, dD, dE, dF, dG, ag, dH, dI, dJ int32
	J = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	c = l0
	ah = J
	ai = J
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	g = J
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	p = ah
	d = ai
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	q = p
q:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(g == ak) != 0 {
		goto r
	}
	t = q
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	as = t
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	u = as
w:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	x = u
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	e = x
a:
	co = m.G1
	if co == 0 {
		goto A
	}
	y = e
B:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	l = y
D:
	cU = m.G1
	if cU != 0 {
		goto E
	}
	if l == 10 {
		Y = c
		aJ = l
		goto F
	}
	aH = base.B2i32(l&-3 != 0)
G:
	X = l
	C = aH
g:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	Y = C
	aJ = X
F:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	Z = d
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	dA = m.G1
	if dA == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aZ
	ah = a1
	ai = a0
	goto k
b:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = I
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = H
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	m.StepsLeft = b
	return 0
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	g = a8
	goto m
n:
	ba = m.G0
	aj = ba - 16
	m.G0 = aj
	p = base.B2i32(c&1 == 0)
	d = aj
	goto o
p:
	if p != 0 {
		as = p
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	q = bc
	goto q
r:
	al = 0
	be = m.G1
	if be == 2 {
		goto N
	}
	h = q
	N = 60
	am = al
O:
	bm = m.G1
	if bm == 2 {
		goto P
	}
	an = al
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	i = am
S:
	bu = m.G1
	ao = 0
	if base.B2i32(bu == ao)|base.B2i32(an == ao) != 0 {
		goto T
	}
	r = h
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		F = c
		G = q
		H = d
		I = 0
		goto b
	}
	t = P
	goto s
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	h = bj
	N = bk
	am = bl
	goto O
W:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	P = 0
	goto c
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto Q
R:
	if h != 0 {
		i = 0
		goto S
	}
	P = 1
	goto c
T:
	ap = 0
	m.StepsLeft = b - 1
	bv = Fn10825(m, h, N, ap)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto W
	}
	r = bv
	goto U
V:
	if r == 0 {
		s = i
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aq == 0 {
		s = i
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if by&15 == 7 {
		s = i
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(uint32(bz)>>20) & 1
d:
	P = s
	goto c
t:
	ar = base.B2i32(t == 0)
	if t == 0 {
		e = ar
		goto a
	}
	X = ar
	C = int32(uint32(c) >> 31)
	goto g
v:
	bM = base.B2i32(c == 0)
	if c == 0 {
		e = bM
		goto a
	}
	at = c & 2
	if at != 0 {
		e = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		e = bN
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	u = bO
	goto w
x:
	av = 0
	bQ = m.G1
	if bQ == 2 {
		goto X
	}
	j = u
	R = 60
	aw = av
Y:
	bY = m.G1
	if bY == 2 {
		goto Z
	}
	ax = av
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	k = aw
ac:
	b6 = m.G1
	ay = 0
	if base.B2i32(b6 == ay)|base.B2i32(ax == ay) != 0 {
		goto ad
	}
	v = j
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	cl = m.G1
	if cl == aB {
		F = c
		G = u
		H = d
		I = aB
		goto b
	}
	x = T
	goto y
X:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j = bV
	R = bW
	aw = bX
	goto Y
ag:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = az
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	T = 0
	goto e
Z:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ax = b4
	goto aa
ab:
	if j != 0 {
		k = 0
		goto ac
	}
	T = 1
	goto e
ad:
	az = 0
	m.StepsLeft = b - 1
	b7 = Fn10825(m, j, R, az)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	v = b7
	goto ae
af:
	if v == 0 {
		w = k
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aA == 0 {
		w = k
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if ca&15 == 7 {
		w = k
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(uint32(cb)>>20) & 1
f:
	T = w
	goto e
z:
	aC = base.B2i32(x == 0)
	if x == 0 {
		e = aC
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = aC
	C = base.B2i32(cn&32 == 0)
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	y = d + 12
	goto B
C:
	cq = m.G1
	if cq == 2 {
		goto ah
	}
	A = c
	U = 60
	V = 1
	W = y
ai:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aj
	}
	aD = 0
ak:
	if base.B2i32(cz == 0)|base.B2i32(aD == 0) != 0 {
		goto al
	}
	aF = A
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		F = c
		G = y
		H = d
		I = 2
		goto b
	}
	l = aG
	goto D
ah:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cv
	U = cw
	V = cx
	W = cy
	goto ai
ao:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aE
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aG = 0
	goto h
aj:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aD = cG
	goto ak
al:
	aE = 0
	m.StepsLeft = b - 1
	cH = Fn10849(m, A, U, V, W, 10, aE)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto ao
	}
	aF = cH
	goto am
an:
	aG = aF
	goto h
E:
	aH = c
	goto G
H:
	m.G0 = d + 16
	if C != 0 {
		goto ap
	}
	aI = 0
aq:
	m.StepsLeft = b
	return aI
ap:
	aI = 6
	goto aq
I:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = cX
	goto J
K:
	aa = 0
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	D = Y
	E = Z
	ab = 25226087
	aK = aa
	ac = aa
as:
	c9 = m.G1
	if c9 == 2 {
		goto at
	}
	ad = aa
au:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	f = aK
aw:
	di = m.G1
	aM = 0
	if base.B2i32(di == aM)|base.B2i32(ad == aM) != 0 {
		goto ax
	}
	ae = E
ay:
	dl = m.G1
	if dl == 0 {
		goto az
	}
	aO = D
	af = ac
aA:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ad == 1) != 0 {
		goto aB
	}
aC:
	dp = m.G1
	if dp == 0 {
		goto aD
	}
aE:
	dz = m.G1
	if dz == 1 {
		F = Y
		G = aJ
		H = Z
		I = 3
		goto b
	}
	goto L
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = c4
	E = c8
	ab = c5
	aK = c6
	ac = c7
	goto as
i:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aT
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aS
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	goto aE
at:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ad = df
	goto au
av:
	dh = m.G0
	aL = dh - 16
	m.G0 = aL
	f = aL
	goto aw
ax:
	m.StepsLeft = b - 1
	dj = Fn4455(m, E)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		aQ = D
		aR = E
		aS = ac
		aT = 0
		goto i
	}
	ae = dj
	goto ay
az:
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aN = Fn7579(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	aO = aN
	af = dm
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25207686, f)
	a = m.M
	b = m.StepsLeft
	aP = 1
	do = m.G1
	if do == aP {
		aQ = aO
		aR = ae
		aS = af
		aT = aP
		goto i
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, c, d, W, k, aM int32
	var aN, aO, aP, aQ, aR, aS, l, aT, u, aU, X, Y, v, aV, Z, aW int32
	var f, aX, aY, aa, aZ, a0, J, a1, ab, w, a2, ac, a3, a4, a5, a6 int32
	var a7, n, a8, a9, ba, o, K, ad, bb, bc, bd, be, bf, bg, bh, x int32
	var bi, bj, ae, L, p, bk, af, ag, ah, ai, aj, ak, N, bl, al, bm int32
	var bn, y, bo, bp, am, bq, z, br, bs, bt, q, bu, an, ao, g, bv int32
	var O, P, bw, bx, by, bz, bA, bB, r, bC, bD, bE, ap, aq, bF, Q int32
	var bG, ar, h, s, bH, bI, bJ, R, bK, i, as, bL, j, S, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, at, bU, bV, A, T, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, au, b4, b5, av, b6, b7, b8, b9, ca, cb, cc, aw, cd int32
	var ce, cf, ax, cg, ay, B, ch, C, D, E, F, ci, cj, ck, cl, cm int32
	var cn, G, co, cp, cq int32
	var az, cr, cs, aA, aB, U, e, ct, aC, cu, V, H float64
	I = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	l = I
k:
	aT = m.G1
	if aT != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	v = u
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	f = v
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
s:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	w = J
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	i = R
	as = s
D:
	bL = m.G1
	if bL == 0 {
		goto E
	}
	j = as
	S = k
F:
	bM = m.G1
	if bM == 0 {
		goto G
	}
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	ay = j
J:
	B = ay
d:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aI
	d = aL
	W = aJ
	k = aK
	goto i
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = F
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = aS
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if c>>(uint(X)%32) < d>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aW&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	aZ = Fn4236(m, d, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = aZ
	goto u
v:
	if J == 3 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	az = float64(0)
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	o = w
	K = d
	aA = az
	aB = az
	ad = ac
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	x = ac
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	L = K
	e = aA
	p = ad
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	N = L
	V = e
	H = aB
W:
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bu = m.G1
	if bu == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bv = m.G1
	if bv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bF = m.G1
	if bF == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	cr = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a8
	K = ba
	aA = cr
	aB = cs
	ad = a9
	goto Q
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = P
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	ap = 0
	goto f
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	x = bh
	goto S
T:
	bj = m.G0
	ae = bj - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	e = U
	p = ae
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	ct = Fn12600(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cu = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cu
	H = ct
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aC = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aC, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aC) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bm = Fn4232(m, V)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		O = N
		P = 0
		goto e
	}
	y = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	bp = Fn4193(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bq = m.G1
	if bq == am {
		O = y
		P = am
		goto e
	}
	z = bp
	goto aa
ab:
	m.StepsLeft = b - 1
	bs = Fn4236(m, o, z)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		O = z
		P = 2
		goto e
	}
	q = bs
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q == -1 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bI = Fn7389(m, h, d, 60)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bI
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bP = m.G1
	if bP == 2 {
		goto at
	}
	A = i
	T = d
au:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bW == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	av = A
ay:
	b6 = m.G1
	if b6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	ay = ax
	goto J
at:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(at)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bU
	T = bV
	goto au
aA:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = A
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	ax = 0
	goto g
av:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	au = b3
	goto aw
ax:
	m.StepsLeft = b - 1
	b4 = Fn4241(m, A, T, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aA
	}
	av = b4
	goto ay
az:
	ax = av
	goto g
K:
	m.StepsLeft = b
	return B
}
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, be, bf, bg, bh, bi, o, bj, bk, bl, bm, e, c, aa, aP, bn int32
	var bo, bp, bq, br, bs, bt, i, bu, bv, aQ, p, d, bw, q, bx, ab int32
	var j, by, ac, aR, bz, bA, ad, aS, bB, bC, ae, aT, bD, bE, aU, r int32
	var af, ag, aV, bF, bG, f, h, bH, bI, bJ, ah, ai, bK, aW, aX, bL int32
	var bM, bN, bO, bP, s, bQ, bR, bS, bT, t, u, v, aY, bU, bV, bW int32
	var bX, bY, bZ, b0, w, b1, b2, aj, k, b3, aZ, b4, b5, ak, b6, b7 int32
	var b8, x, y, b9, ca, a0, cb, al, cc, cd, ce, am, an, ao, cf, cg int32
	var ch, ci, cj, ck, z, cl, cm, cn, co, cp, ap, cq, aq, cr, cs, ct int32
	var cu, cv, A, cw, cx, cy, cz, B, ar, as, at, cA, cB, cC, cD, cE int32
	var cF, cG, cH, a1, a2, cI, cJ, a3, cK, cL, cM, cN, cO, cP, cQ, C int32
	var cR, cS, cT, a4, a5, cU, au, cV, g, av, cW, cX, aw, D, ax, cY int32
	var a6, cZ, c0, c1, c2, c3, E, c4, c5, c6, c7, F, G, H, a7, c8 int32
	var c9, da, db, dc, dd, de, I, df, dg, ay, l, dh, a8, di, dj, az int32
	var dk, dl, dm, J, K, dn, do, a9, dp, aA, dq, dr, ds, aB, aC, aD int32
	var dt, du, dv, dw, dx, dy, L, dz, dA, dB, dC, dD, aE, aF, aG, dE int32
	var aH, dF, ba, dG, dH, dI, dJ, dK, N, dL, dM, dN, dO, O, P, Q int32
	var bb, dP, dQ, dR, dS, dT, dU, dV, R, dW, dX, aI, n, dY, bc, dZ int32
	var d0, aJ, d1, d2, d3, S, T, d4, d5, bd, d6, aK, d7, d8, d9, aL int32
	var aM, aN, ea, eb, ec, ed, ee, ef, U, eg, eh, ei, ej, ek, V, W int32
	var X, Y, el, em, en, eo, ep, eq, Z, er, es, et int32
	aO = 0
	be = m.G1
	if be == 2 {
		goto j
	}
	e = l0
	c = l1
	aa = l2
	aP = aO
k:
	bn = m.G1
	if bn == 2 {
		goto l
	}
	i = aO
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	p = aa
	d = aP
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	ai = p
q:
	bK = m.G1
	aW = 0
	if base.B2i32(bK == aW)|base.B2i32(i == aW) != 0 {
		goto r
	}
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ap = ai
u:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	au = c
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	g = au
	av = ap
f:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	D = e
	ax = av
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	aE = D
	aF = g
	aG = ax
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	aH = aE
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = bj
	c = bm
	aa = bk
	aP = bl
	goto k
b:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = Y
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	i = bt
	goto m
n:
	bv = m.G0
	aQ = bv - 48
	m.G0 = aQ
	p = base.B2i32(aa == 0)
	d = aQ
	goto o
p:
	if p != 0 {
		ap = p
		goto u
	}
	q = 0
	bx = m.G0
	ab = bx - 16
	if 174 < uint32(c) {
		goto J
	}
	j = c
K:
	if j == 0 {
		f = q
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(by) <= uint32(j) {
		f = q
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	aR = ac + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bz&1 == 0 {
		goto L
	}
	ad = aR
M:
	aS = int32(uint32(j) >> 9)
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bB) <= uint32(aS) {
		r = q
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bC+aS<<2)))
	if ae == 0 {
		r = q
		goto g
	}
	aT = ae + 20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bD&1 == 0 {
		goto N
	}
	aU = aT
O:
	r = aU + j&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	af = 0
	if r == af {
		f = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ag == 0 {
		f = af
		goto a
	}
	aV = ag + 16
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if bF&32 == 0 {
		f = aV
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	f = bG
a:
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4294967269 < uint32(h&-33-91) {
		g = c
		av = h
		goto f
	}
	if 4294967286 <= uint32(h-58) {
		g = c
		av = h
		goto f
	}
	if h == 0 {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bH != 64 {
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bI == 0 {
		aE = e
		aF = c
		aG = h
		goto D
	}
h:
	if c&1 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bJ = Fn9954(m, c)
	a = m.M
	b = m.StepsLeft
	ah = bJ
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = ah
	goto q
J:
	j = int32(uint32(c) >> 4)
	goto K
L:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	ad = bA
	goto M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bE
	goto O
P:
	ah = c<<8 | 14
	goto Q
r:
	aX = 0
	bL = m.G1
	if bL == 2 {
		goto R
	}
	t = c
	u = 25387883
	v = d
	aY = aX
S:
	bU = m.G1
	if bU == 2 {
		goto T
	}
	w = aX
U:
	b1 = m.G1
	if b1 == 0 {
		goto V
	}
	k = aY
W:
	b3 = m.G1
	aZ = 0
	if base.B2i32(b3 == aZ)|base.B2i32(w == aZ) != 0 {
		goto X
	}
	ak = u
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	x = t
	y = ak
aa:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(w == 1) != 0 {
		goto ab
	}
	al = x
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(w == 2) != 0 {
		goto ad
	}
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
ag:
	co = m.G1
	if co == 1 {
		V = e
		W = c
		X = ai
		Y = 0
		goto b
	}
	goto s
R:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bQ
	u = bT
	v = bR
	aY = bS
	goto S
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ao
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	goto ag
T:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	w = b0
	goto U
V:
	b2 = m.G0
	aj = b2 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = v
	k = aj
	goto W
X:
	m.StepsLeft = b - 1
	b4 = Fn9365(m, u, v)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		am = t
		an = u
		ao = 0
		goto c
	}
	ak = b4
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	m.StepsLeft = b - 1
	b7 = Fn5059(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b7
	b8 = *(*int32)(unsafe.Add(a, _consts[62]))
	x = k + 8
	y = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	ca = Fn7613(m, 2, x, y)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cb = m.G1
	if cb == a0 {
		am = x
		an = y
		ao = a0
		goto c
	}
	al = ca
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5210(m, al)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		am = al
		an = y
		ao = 2
		goto c
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aq = 0
	cr = m.G1
	if cr == 2 {
		goto ah
	}
	B = e
	ar = c
	as = aq
	at = aq
ai:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto aj
	}
	a1 = aq
ak:
	if base.B2i32(cA == 0)|base.B2i32(a1 == 0) != 0 {
		goto al
	}
	a3 = B
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = 1
	cU = m.G1
	if cU == a5 {
		V = e
		W = c
		X = ap
		Y = a5
		goto b
	}
	au = a4
	goto w
ah:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = cw
	ar = cx
	as = cy
	at = cz
	goto ai
ao:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	a4 = 0
	goto i
aj:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a1 = cH
	goto ak
al:
	a2 = 1
	m.StepsLeft = b - 1
	cI = Fn10867(m, B, ar, as, at, a2)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a2 {
		goto ao
	}
	a3 = cI
	goto am
an:
	a4 = a3
	goto i
x:
	m.G0 = d + 48
	m.StepsLeft = b
	return au
y:
	if g&1 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cX = Fn9954(m, g)
	a = m.M
	b = m.StepsLeft
	aw = cX
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	D = d + 32
	ax = aw
	goto z
ap:
	aw = g<<8 | 14
	goto aq
A:
	a6 = 0
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	F = g
	G = 25385023
	H = D
	a7 = a6
as:
	c8 = m.G1
	if c8 == 2 {
		goto at
	}
	I = a6
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	l = a7
aw:
	dh = m.G1
	a8 = 0
	if base.B2i32(dh == a8)|base.B2i32(I == a8) != 0 {
		goto ax
	}
	az = G
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	J = F
	K = az
aA:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
	aA = J
aC:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(I == 2) != 0 {
		goto aD
	}
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 1 {
		V = D
		W = g
		X = ax
		Y = 2
		goto b
	}
	goto B
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = c4
	G = c7
	H = c5
	a7 = c6
	goto as
d:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aD
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	goto aG
at:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	I = de
	goto au
av:
	dg = m.G0
	ay = dg - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = H
	l = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	di = Fn9365(m, G, H)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aB = F
		aC = G
		aD = 0
		goto d
	}
	az = di
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	m.StepsLeft = b - 1
	dl = Fn5059(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, _consts[62]))
	J = l + 8
	K = dm
	goto aA
aB:
	m.StepsLeft = b - 1
	do = Fn7613(m, 2, J, K)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dp = m.G1
	if dp == a9 {
		aB = J
		aC = K
		aD = a9
		goto d
	}
	aA = do
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5210(m, aA)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aB = aA
		aC = K
		aD = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	aH = d + 16
	goto F
G:
	ba = 0
	dG = m.G1
	if dG == 2 {
		goto aH
	}
	O = aF
	P = 25384931
	Q = aH
	bb = ba
aI:
	dP = m.G1
	if dP == 2 {
		goto aJ
	}
	R = ba
aK:
	dW = m.G1
	if dW == 0 {
		goto aL
	}
	n = bb
aM:
	dY = m.G1
	bc = 0
	if base.B2i32(dY == bc)|base.B2i32(R == bc) != 0 {
		goto aN
	}
	aJ = P
aO:
	d1 = m.G1
	if d1 == 0 {
		goto aP
	}
	S = O
	T = aJ
aQ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(R == 1) != 0 {
		goto aR
	}
	aK = S
aS:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(R == 2) != 0 {
		goto aT
	}
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
aW:
	ej = m.G1
	if ej == 1 {
		V = aH
		W = aF
		X = aG
		Y = 3
		goto b
	}
	goto H
aH:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(N)))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dL
	P = dO
	Q = dM
	bb = dN
	goto aI
e:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aN
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto aW
aJ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	R = dV
	goto aK
aL:
	dX = m.G0
	aI = dX - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Q
	n = aI
	goto aM
aN:
	m.StepsLeft = b - 1
	dZ = Fn9365(m, P, Q)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aL = O
		aM = P
		aN = 0
		goto e
	}
	aJ = dZ
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	m.StepsLeft = b - 1
	d2 = Fn5059(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, _consts[62]))
	S = n + 8
	T = d3
	goto aQ
aR:
	m.StepsLeft = b - 1
	d5 = Fn7613(m, 2, S, T)
	a = m.M
	b = m.StepsLeft
	bd = 1
	d6 = m.G1
	if d6 == bd {
		aL = S
		aM = T
		aN = bd
		goto e
	}
	aK = d5
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5210(m, aK)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aL = aK
		aM = T
		aN = 2
		goto e
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aO, aP, aQ, aR, aS, o, aT, aU, aV, aW, d, p, af, ag, aX int32
	var aY, aZ, a0, a1, a2, a3, h, a4, a5, q, ah, e, ai, H, a6, aj int32
	var a7, ak, I, al, a8, am, an, J, i, a9, ao, K, ba, bb, bc, bd int32
	var be, ap, bf, bg, g, aq, bh, bi, bj, bk, bl, bm, bn, L, bo, ar int32
	var r, as, bp, s, bq, at, br, bs, N, bt, j, au, bu, bv, O, bw int32
	var bx, av, by, aw, bz, ax, ay, az, bA, bB, bC, bD, bE, bF, aA, bG int32
	var bH, bI, P, bJ, c, bK, aB, Q, bL, t, u, bM, R, bN, bO, aC int32
	var bP, f, aD, aE, bQ, aF, k, v, bR, aG, S, bS, aH, aI, w, T int32
	var bT, bU, bV, x, U, V, bW, aJ, W, X, y, bX, l, z, A, bY int32
	var Y, bZ, b0, b1, b2, b3, Z, b4, b5, b6, B, aa, ab, b7, b8, b9 int32
	var ca, cb, cc, cd, ac, ce, aK, cf, cg, ad, ch, aL, ci, cj, aM, aN int32
	var ck, cl, cm, cn, co, cp, ae, cq, cr, cs, ct, cu, C, D, E, F int32
	var cv, cw, cx, cy, cz, cA, G, cB, cC, cD int32
	n = 0
	aO = m.G1
	if aO == 2 {
		goto i
	}
	d = l0
	p = l1
	af = n
	ag = n
j:
	aX = m.G1
	if aX == 2 {
		goto k
	}
	h = n
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	e = af
	ai = n
	H = ag
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	J = p
	i = H
p:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(h == ao) != 0 {
		goto q
	}
	c = J
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	t = d
	u = i
t:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	aC = t
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	w = aC
	T = u
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	x = w
	U = c
	V = T
B:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)&base.B2i32(x < aJ) != 0 {
		l = x
		z = U
		A = V
		goto c
	}
	W = x
	X = U
	y = V
e:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	l = W
	z = X
	A = y
c:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	cu = m.G1
	if cu == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aT
	p = aU
	af = aW
	ag = aV
	goto j
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = F
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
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
	h = a3
	goto l
m:
	a5 = m.G0
	q = a5 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 2849
	ah = 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ah
	e = q
	ai = base.B2i32(d <= 0)
	H = ah
	goto n
o:
	if ai != 0 {
		x = d
		U = p
		V = H
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d<<2+p-4)))
	a7 = m.G0
	ak = 16
	I = a7 - ak
	m.G0 = I
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = al
	a8 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	am = Fn10780(m, a8)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + ak
	an = base.B2i32(am == 0)
	if am == 0 {
		l = d
		z = an
		A = aj
		goto c
	}
	J = an
	i = aj
	goto p
q:
	K = 0
	ba = m.G1
	if ba == 2 {
		goto G
	}
	g = i
	aq = K
H:
	bh = m.G1
	if bh == 2 {
		goto I
	}
	L = K
J:
	bo = m.G1
	if bo == 0 {
		goto K
	}
	r = aq
	as = K
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	s = r
N:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(L == at) != 0 {
		goto O
	}
	N = g
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	j = N
	au = s
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	O = au
T:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(L == 1) != 0 {
		goto U
	}
	aw = j
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		C = d
		D = J
		E = i
		F = 0
		goto a
	}
	c = P
	goto r
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g = bf
	aq = bg
	goto H
f:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = az
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	P = 0
	goto d
I:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	L = bn
	goto J
K:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ar
	as = ar & 32768
	goto L
M:
	if as != 0 {
		j = g
		au = r
		goto R
	}
	s = int32(uint32(r)>>16) & 15
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn5956(m, g, s)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ax = g
		ay = s
		az = 0
		goto f
	}
	N = br
	goto P
Q:
	P = N
	goto d
S:
	bv = *(*int32)(unsafe.Add(a, uint32(j+28)))
	O = bv
	goto T
U:
	m.StepsLeft = b - 1
	bx = Fn5956(m, j, O)
	a = m.M
	b = m.StepsLeft
	av = 1
	by = m.G1
	if by == av {
		ax = j
		ay = O
		az = av
		goto f
	}
	aw = bx
	goto V
W:
	P = aw
	goto d
s:
	aB = d - 1
	if aB != 0 {
		l = aB
		z = c
		A = i
		goto c
	}
	Q = 2
	bL = base.B2i32(c == Q)
	if c == Q {
		W = bL
		X = c
		y = Q
		goto e
	}
	t = e + 12
	u = e + 8
	goto t
u:
	R = 1
	m.StepsLeft = b - 1
	bN = Fn4452(m, c, t, 0, R, u)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == R {
		C = t
		D = c
		E = u
		F = R
		goto a
	}
	aC = bN
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = base.I32_rotl(f, int32(31))
	if uint32(aD) <= 5 {
		goto X
	}
Y:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	k = f + 4
b:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		goto Z
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bR&8220 != 0 {
		goto aa
	}
	aH = v
ab:
	aI = aH
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	w = bQ
	T = f
	goto x
X:
	aE = int32(1) << (uint(aD) % 32) & 43
	if aE != 0 {
		W = aE
		X = c
		y = f
		goto e
	}
	goto Y
g:
	switch f {
	case 0:
		k = 28506244
		goto b
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if f&1 != 0 {
		goto af
	}
	aF = 28507740
ag:
	k = aF
	goto b
ae:
	k = 28506240
	goto b
ad:
	k = 28506236
	goto b
af:
	aF = 28506172
	goto ag
Z:
	aI = 0
	goto ac
aa:
	aG = v
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if bS&8220 != 0 {
		aG = S
		goto ah
	}
	aH = S
	goto ab
y:
	m.StepsLeft = b - 1
	Fn5036(m, w, 25387189, e)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		C = w
		D = c
		E = T
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
D:
	Y = 0
	bZ = m.G1
	if bZ == 2 {
		goto ai
	}
	B = l
	aa = Y
	ab = Y
aj:
	b7 = m.G1
	if b7 == 2 {
		goto ak
	}
	ac = Y
al:
	ce = m.G1
	aK = 0
	if base.B2i32(ce == aK)|base.B2i32(ac == aK) != 0 {
		goto am
	}
	ad = B
an:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ac == 1) != 0 {
		goto ao
	}
ap:
	cj = m.G1
	if cj == 0 {
		goto aq
	}
ar:
	ct = m.G1
	if ct == 1 {
		C = l
		D = z
		E = A
		F = 3
		goto a
	}
	goto E
ai:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	B = b4
	aa = b5
	ab = b6
	goto aj
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aN
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	goto ar
ak:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ac = cd
	goto al
am:
	m.StepsLeft = b - 1
	cf = Fn10800(m, B, aa, ab)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aM = B
		aN = 0
		goto h
	}
	ad = cf
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5210(m, ad)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ci = m.G1
	if ci == aL {
		aM = ad
		aN = aL
		goto h
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bF, bG, bH, bI, bJ, s, bK, bL, bM, bN, bO, e, ao, a5, ap int32
	var aq, bP, bQ, bR, bS, bT, bU, bV, g, bW, bX, D, E, t, bY, a6 int32
	var bZ, b0, d, b1, b2, f, h, b3, b4, F, b5, b6, b7, b8, b9, G int32
	var ca, cb, cc, cd, ar, a7, as, at, ce, cf, cg, ch, ci, cj, ck, H int32
	var cl, cm, I, J, k, cn, a8, co, cp, K, cq, a9, cr, L, N, cs int32
	var ct, ba, cu, O, cv, cw, cx, bb, cy, au, av, aw, ax, cz, cA, cB int32
	var cC, cD, cE, P, cF, cG, cH, bc, bd, cI, u, cJ, be, cK, Q, cL int32
	var cM, cN, cO, cP, R, cQ, cR, cS, cT, ay, bf, az, aA, cU, cV, cW int32
	var cX, cY, cZ, c0, S, c1, c2, T, U, l, c3, bg, c4, c5, V, c6 int32
	var bh, c7, W, X, c8, c9, bi, da, Y, db, dc, dd, bj, de, aB, aC int32
	var aD, aE, df, dg, dh, di, dj, dk, Z, dl, dm, dn, bk, do, aa, dp int32
	var bl, bm, aF, dq, dr, ab, ds, aG, dt, du, dv, dw, dx, aH, dy, dz int32
	var dA, aI, bn, aJ, dB, dC, dD, dE, dF, dG, dH, v, dI, dJ, w, ac int32
	var aK, dK, bo, bp, dL, dM, x, dN, y, dO, aL, aM, dP, bq, dQ, dR int32
	var i, dS, dT, dU, dV, dW, z, dX, dY, dZ, br, d0, ad, ae, af, d1 int32
	var d2, d3, d4, d5, d6, aN, d7, d8, d9, bs, ea, bt, aO, ag, eb, A int32
	var ah, ec, bu, ed, ee, ef, eg, eh, aP, ei, ej, ek, ai, j, bv, el int32
	var em, en, eo, ep, eq, er, aj, es, et, aQ, c, eu, bw, aR, ev, bx int32
	var ew, ex, ak, ey, ez, eA, al, eB, eC, by, eD, aS, eE, am, aT, eF int32
	var eG, eH, bz, eI, aU, aV, aW, eJ, eK, eL, eM, eN, eO, aX, eP, eQ int32
	var eR, bA, eS, aY, eT, eU, eV, eW, eX, eY, aZ, eZ, e0, e1, an, a0 int32
	var a1, e2, e3, e4, e5, e6, e7, e8, a2, e9, bB, fa, fb, a3, fc, bC int32
	var fd, fe, bD, bE, ff, fg, fh, fi, fj, fk, a4, fl, fm, fn, fo, fp int32
	var n, o, p, q, r, fq, fr, fs, ft, fu, fv, B, fw, fx, fy int32
	C = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	e = l0
	ao = l1
	a5 = C
	ap = C
	aq = C
q:
	bP = m.G1
	if bP == 2 {
		goto r
	}
	g = C
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	E = ao
	t = a5
u:
	bY = m.G1
	a6 = 0
	if base.B2i32(bY == a6)|base.B2i32(g == a6) != 0 {
		goto v
	}
	d = E
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	f = ap
	h = aq
y:
	b3 = m.G1
	if b3|h == 0 {
		goto z
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	u = d
B:
	cJ = m.G1
	if u != 0 {
		goto C
	}
	be = 1
D:
	if be != 0 {
		goto E
	}
	aF = u
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	ab = e
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	bt = aF
J:
	aO = ab
	ag = bt
f:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	A = aO
	ah = ag
g:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	aY = ah
M:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	fp = m.G1
	if fp == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bK
	ao = bO
	a5 = bL
	ap = bM
	aq = bN
	goto q
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = r
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = q
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	m.StepsLeft = b
	return 0
r:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	g = bV
	goto s
t:
	bX = m.G0
	D = bX - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ao
	E = D + 12
	t = D
	goto u
v:
	m.StepsLeft = b - 1
	bZ = Fn9969(m, E)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = e
		o = E
		p = ap
		q = aq
		r = 0
		goto a
	}
	d = bZ
	goto w
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = b2
	h = base.B2i32(d == 0)
	goto y
z:
	if base.B2i32(d&14 == 0)&base.B2i32(174 < uint32(d)) != 0 {
		aO = e
		ag = d
		goto f
	}
	if base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) != 0 {
		aO = e
		ag = d
		goto f
	}
	A = e
	ah = d
	goto g
A:
	F = 0
	b5 = m.G1
	if b5 == 2 {
		goto Q
	}
	ar = f
	a7 = F
	as = F
	at = F
R:
	ce = m.G1
	if ce == 2 {
		goto S
	}
	H = F
T:
	cl = m.G1
	if cl == 0 {
		goto U
	}
	J = ar
	k = a7
V:
	cn = m.G1
	a8 = 0
	if base.B2i32(cn == a8)|base.B2i32(H == a8) != 0 {
		goto W
	}
	K = at
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
	L = J
	N = as
Z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(H == 1) != 0 {
		goto aa
	}
	O = L
ab:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(H == 2) != 0 {
		goto ac
	}
	bb = O
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bd = 1
	cI = m.G1
	if cI == bd {
		n = e
		o = d
		p = f
		q = h
		r = bd
		goto a
	}
	u = bc
	goto B
Q:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ar = ca
	a7 = cd
	as = cb
	at = cc
	goto R
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ax
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	bc = 0
	goto h
S:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	H = ck
	goto T
U:
	cm = m.G0
	I = cm - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ar
	J = I + 12
	k = I
	goto V
W:
	m.StepsLeft = b - 1
	co = Fn9574(m, J)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		au = J
		av = as
		aw = at
		ax = 0
		goto c
	}
	K = co
	goto X
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	L = a9
	N = cr
	goto Z
aa:
	m.StepsLeft = b - 1
	ct = Fn4563(m, L)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cu = m.G1
	if cu == ba {
		au = L
		av = N
		aw = K
		ax = ba
		goto c
	}
	O = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	cw = Fn9939(m, K, N, O, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		au = O
		av = N
		aw = K
		ax = 2
		goto c
	}
	bb = cw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.G0 = k + 16
	bc = base.B2i32(bb == 0)
	goto h
C:
	be = cJ
	goto D
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	aa = u
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	bm = aa
ai:
	aF = bm
	goto F
af:
	Q = 0
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	ay = f
	bf = Q
	az = Q
	aA = Q
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	S = Q
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	U = ay
	l = bf
ao:
	c3 = m.G1
	bg = 0
	if base.B2i32(c3 == bg)|base.B2i32(S == bg) != 0 {
		goto ap
	}
	V = aA
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	W = U
	X = az
as:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(S == 1) != 0 {
		goto at
	}
	Y = W
au:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(S == 2) != 0 {
		goto av
	}
	bj = Y
aw:
	de = m.G1
	if de == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	do = m.G1
	if do == 1 {
		n = e
		o = u
		p = f
		q = h
		r = 2
		goto a
	}
	aa = bk
	goto ag
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	cR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ay = cQ
	bf = cT
	az = cR
	aA = cS
	goto ak
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bk = 0
	goto i
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	S = c0
	goto am
an:
	c2 = m.G0
	T = c2 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	U = T + 12
	l = T
	goto ao
ap:
	m.StepsLeft = b - 1
	c4 = Fn9574(m, U)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aB = U
		aC = az
		aD = aA
		aE = 0
		goto d
	}
	V = c4
	goto aq
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	W = bh
	X = c7
	goto as
at:
	m.StepsLeft = b - 1
	c9 = Fn4563(m, W)
	a = m.M
	b = m.StepsLeft
	bi = 1
	da = m.G1
	if da == bi {
		aB = W
		aC = X
		aD = V
		aE = bi
		goto d
	}
	Y = c9
	goto au
av:
	m.StepsLeft = b - 1
	dc = Fn9939(m, V, X, Y, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aB = Y
		aC = X
		aD = V
		aE = 2
		goto d
	}
	bj = dc
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	bk = base.B2i32(bj == 10)
	goto i
ah:
	bl = base.B2i32(aa == 0)
	if aa == 0 {
		A = e
		ah = bl
		goto g
	}
	bm = bl
	goto ai
G:
	dr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ab = dr
	goto H
I:
	aG = 0
	dt = m.G1
	if dt == 2 {
		goto ay
	}
	aI = ab
	bn = aG
	aJ = aG
az:
	dB = m.G1
	if dB == 2 {
		goto aA
	}
	v = aG
aB:
	dI = m.G1
	if dI == 0 {
		goto aC
	}
	ac = aI
	aK = bn
aD:
	dK = m.G1
	bo = 0
	if base.B2i32(dK == bo)|base.B2i32(v == bo) != 0 {
		goto aE
	}
	x = ac
aF:
	dN = m.G1
	if dN != 0 {
		goto aG
	}
	y = base.B2i32(x&1 == 0)
aH:
	dO = m.G1
	if dO == 0 {
		goto aI
	}
	aM = x
aJ:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(v == 1) != 0 {
		goto aK
	}
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	i = aM
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
aP:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(v == 2) != 0 {
		goto aQ
	}
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	z = i
j:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(v == 3) != 0 {
		goto aT
	}
	br = z
aU:
	d0 = m.G1
	if d0 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ea = m.G1
	if ea == 1 {
		n = ab
		o = aF
		p = f
		q = h
		r = 3
		goto a
	}
	bt = bs
	goto J
ay:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aH)))
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dy
	bn = dA
	aJ = dz
	goto az
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = af
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ad
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ae
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bs = 0
	goto k
aA:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	v = dH
	goto aB
aC:
	dJ = m.G0
	w = dJ - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	ac = w + 8 | 1
	aK = w
	goto aD
aE:
	bp = 0
	m.StepsLeft = b - 1
	dL = Fn9451(m, 28472744, ac, bp)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ad = ac
		ae = aJ
		af = bp
		goto b
	}
	x = dL
	goto aF
aG:
	y = aJ
	goto aH
aI:
	if y != 0 {
		i = x
		goto aN
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x&-2)))
	if aL&255 == 14 {
		z = aL
		goto j
	}
	aM = aL
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dQ = m.G1
	if dQ == bq {
		ad = aM
		ae = y
		af = bq
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if i == 0 {
		goto l
	}
	if i&2 != 0 {
		goto l
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if dT&31 == 20 {
		z = i
		goto j
	}
l:
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		ad = i
		ae = y
		af = 2
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	dY = Fn9936(m, z)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		ad = z
		ae = y
		af = 3
		goto b
	}
	br = dY
	goto aU
aV:
	m.G0 = aK + 16
	bs = br
	goto k
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return ag
L:
	bu = 0
	ed = m.G1
	if ed == 2 {
		goto aW
	}
	ai = 27758752
	j = 29
	bv = bu
aX:
	el = m.G1
	if el == 2 {
		goto aY
	}
	aj = bu
aZ:
	es = m.G1
	if es == 0 {
		goto a0
	}
	c = bv
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	aR = ai
a3:
	ev = m.G1
	bx = 0
	if base.B2i32(ev == bx)|base.B2i32(aj == bx) != 0 {
		goto a4
	}
a5:
	ex = m.G1
	if ex == 0 {
		goto a6
	}
	ak = aR
m:
	ey = m.G1
	if ey == 0 {
		goto a7
	}
	al = ak
a8:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aj == 1) != 0 {
		goto a9
	}
	aS = al
ba:
	eE = m.G1
	if eE == 0 {
		goto bb
	}
	am = aS
	aT = j
bc:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(aj == 2) != 0 {
		goto bd
	}
	bz = am
be:
	eI = m.G1
	if eI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eS = m.G1
	if eS == 1 {
		n = A
		o = ah
		p = f
		q = h
		r = 4
		goto a
	}
	aY = bA
	goto M
aW:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	ej = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ai = ei
	j = ek
	bv = ej
	goto aX
e:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aW
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	bA = 0
	goto n
aY:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aj = er
	goto aZ
a0:
	et = m.G0
	aQ = et - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 1610612736
	c = aQ
	goto a1
a2:
	if ai != 0 {
		ak = ai
		goto m
	}
	bw = 25404065
	if j == 0 {
		ak = bw
		goto m
	}
	aR = bw
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aU = aR
		aV = j
		aW = 0
		goto e
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	eA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(eA)
	al = c + 4
	goto a8
a9:
	m.StepsLeft = b - 1
	eC = Fn9477(m, al)
	a = m.M
	b = m.StepsLeft
	by = 1
	eD = m.G1
	if eD == by {
		aU = al
		aV = j
		aW = by
		goto e
	}
	aS = eC
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	am = c + 4
	aT = c + 30
	goto bc
bd:
	m.StepsLeft = b - 1
	eG = Fn9451(m, 28507696, am, aT)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aU = am
		aV = aT
		aW = 2
		goto e
	}
	bz = eG
	goto be
bf:
	m.G0 = c + 32
	bA = bz
	goto n
N:
	eU = m.G1
	if eU == 2 {
		goto bg
	}
	an = aY
	a0 = A
	a1 = f
bh:
	e2 = m.G1
	if e2 == 2 {
		goto bi
	}
	a2 = 0
bj:
	e9 = m.G1
	bB = 0
	if base.B2i32(e9 == bB)|base.B2i32(a2 == bB) != 0 {
		goto bk
	}
	a3 = an
bl:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(a2 == 1) != 0 {
		goto bm
	}
bn:
	fe = m.G1
	if fe == 0 {
		goto bo
	}
bp:
	fo = m.G1
	if fo == 1 {
		n = A
		o = aY
		p = f
		q = h
		r = 5
		goto a
	}
	goto O
bg:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	an = eZ
	a0 = e0
	a1 = e1
	goto bh
o:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bE
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bD
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	goto bp
bi:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a2 = e8
	goto bj
bk:
	m.StepsLeft = b - 1
	fa = Fn5094(m, an, a0, a1)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bD = an
		bE = 0
		goto o
	}
	a3 = fa
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5210(m, a3)
	a = m.M
	b = m.StepsLeft
	bC = 1
	fd = m.G1
	if fd == bC {
		bD = a3
		bE = bC
		goto o
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, c, d, K int32
	var am, L, N, bb, bc, bd, be, bf, bg, bh, g, bi, bj, w, an, bk int32
	var ao, ap, bl, bm, bn, bo, bp, O, bq, br, bs, x, P, Q, bt, bu int32
	var bv, bw, bx, by, bz, R, bA, aq, bB, bC, S, bD, ar, bE, bF, as int32
	var at, bG, bH, bI, bJ, bK, bL, T, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var au, U, av, bU, bV, y, h, i, bW, bX, V, bY, bZ, b0, b1, b2 int32
	var aw, b3, b4, j, ax, b5, b6, b7, b8, b9, ca, cb, W, cc, ay, z int32
	var az, cd, A, ce, aA, cf, cg, X, ch, l, aB, ci, cj, Y, ck, cl int32
	var aC, cm, aD, cn, aE, aF, aG, co, cp, cq, cr, cs, ct, aH, cu, cv int32
	var cw, Z, aI, cx, aJ, cy, aK, n, cz, cA, e, cB, cC, cD, o, cE int32
	var B, cF, cG, cH, C, cI, cJ, cK, cL, cM, D, cN, cO, cP, cQ, aa int32
	var aL, aM, aN, cR, cS, cT, cU, cV, cW, cX, ab, cY, cZ, ac, c0, E int32
	var aO, ad, F, c1, aP, c2, c3, G, c4, c5, aQ, aR, c6, c7, aS, c8 int32
	var c9, aT, aU, da, db, dc, dd, de, df, H, dg, dh, di, dj, dk, ae int32
	var af, I, dl, aV, dm, dn, do, dp, dq, ag, dr, ds, dt, J, ah, ai int32
	var du, dv, dw, dx, dy, dz, dA, aj, dB, aW, dC, dD, ak, dE, aX, dF int32
	var dG, aY, aZ, dH, dI, dJ, dK, dL, dM, al, dN, dO, dP, dQ, dR, p int32
	var q, r, s, t, u, dS, dT, dU, dV, dW, dX, k, dY, dZ, d0 int32
	_ = c7
	v = 0
	a0 = m.G1
	if a0 == 2 {
		goto l
	}
	c = l0
	d = l1
	K = l2
	am = v
	L = v
	N = v
m:
	bb = m.G1
	if bb == 2 {
		goto n
	}
	g = v
o:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto p
	}
	w = base.B2i32(0 < c)
q:
	if w != 0 {
		goto r
	}
	an = 1
s:
	if an != 0 {
		goto t
	}
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	y = w
	h = L
	i = N
w:
	bW = m.G1
	if i&base.B2i32(bW == 0) != 0 {
		n = y
		goto c
	}
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	aJ = y
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	n = aJ
c:
	cz = m.G1
	if cz == 0 {
		goto A
	}
	e = n
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	o = c
D:
	cE = m.G1
	if cE != 0 {
		goto E
	}
	B = base.B2i32(e == 0)
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
H:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
d:
	dk = m.G1
	if dk == 0 {
		goto J
	}
	ae = o
	af = B
	I = e
e:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a5
	d = ba
	K = a6
	am = a7
	L = a8
	N = a9
	goto m
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = u
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
n:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto o
p:
	w = am
	goto q
r:
	an = bi
	goto s
t:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(g == ao) != 0 {
		goto N
	}
O:
	bQ = m.G1
	if bQ == 0 {
		goto P
	}
	goto u
N:
	ap = 1
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	x = c
	P = ap
	Q = ap
R:
	bt = m.G1
	if bt == 2 {
		goto S
	}
	R = 0
T:
	bA = m.G1
	aq = 0
	if base.B2i32(bA == aq)|base.B2i32(R == aq) != 0 {
		goto U
	}
	S = x
V:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(R == 1) != 0 {
		goto W
	}
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
Z:
	bP = m.G1
	if bP == 1 {
		p = c
		q = d
		r = w
		s = L
		t = N
		u = 0
		goto a
	}
	goto O
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	br = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	x = bq
	P = br
	Q = bs
	goto R
f:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = at
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	goto Z
S:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	R = bz
	goto T
U:
	m.StepsLeft = b - 1
	bB = Fn10800(m, x, P, Q)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		as = x
		at = 0
		goto f
	}
	S = bB
	goto V
W:
	m.StepsLeft = b - 1
	Fn5210(m, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bE = m.G1
	if bE == ar {
		as = S
		at = ar
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bS = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	bT = m.G0
	au = 16
	U = bT - au
	m.G0 = U
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = av
	bU = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bV = Fn10780(m, bU)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + au
	y = c
	h = bS
	i = base.B2i32(bV == 0)
	goto w
x:
	V = 0
	bY = m.G1
	if bY == 2 {
		goto aa
	}
	j = h
	ax = V
ab:
	b5 = m.G1
	if b5 == 2 {
		goto ac
	}
	W = V
ad:
	cc = m.G1
	if cc == 0 {
		goto ae
	}
	z = ax
	az = V
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
	A = z
ah:
	ce = m.G1
	aA = 0
	if base.B2i32(ce == aA)|base.B2i32(W == aA) != 0 {
		goto ai
	}
	X = j
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	l = X
	aB = A
al:
	ci = m.G1
	if ci == 0 {
		goto am
	}
	Y = aB
an:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
	aD = l
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = 1
	cx = m.G1
	if cx == aI {
		p = c
		q = d
		r = y
		s = h
		t = i
		u = aI
		goto a
	}
	aJ = Z
	goto y
aa:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	j = b3
	ax = b4
	goto ab
g:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	Z = 0
	goto b
ac:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	W = cb
	goto ad
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	z = ay
	az = ay & 32768
	goto af
ag:
	if az != 0 {
		l = j
		aB = z
		goto al
	}
	A = int32(uint32(z)>>16) & 15
	goto ah
ai:
	m.StepsLeft = b - 1
	cf = Fn5956(m, j, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aE = j
		aF = A
		aG = 0
		goto g
	}
	X = cf
	goto aj
ak:
	Z = X
	goto b
am:
	cj = *(*int32)(unsafe.Add(a, uint32(l+28)))
	Y = cj
	goto an
ao:
	m.StepsLeft = b - 1
	cl = Fn5956(m, l, Y)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cm = m.G1
	if cm == aC {
		aE = l
		aF = Y
		aG = aC
		goto g
	}
	aD = cl
	goto ap
aq:
	Z = aD
	goto b
z:
	aK = c - 1
	if aK != 0 {
		n = aK
		goto c
	}
	ae = c
	af = d
	I = 0
	goto e
A:
	if n != 1 {
		ae = c
		af = d
		I = n
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	e = cA
	goto B
C:
	m.StepsLeft = b - 1
	cC = Fn7660(m, c, d, K)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = c
		q = d
		r = e
		s = h
		t = i
		u = 2
		goto a
	}
	o = cC
	goto D
E:
	B = d
	goto F
G:
	if B != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cG&8 == 0 {
		goto d
	}
h:
	goto H
I:
	C = 0
	cI = m.G1
	if cI == 2 {
		goto ar
	}
	aa = o
	aL = C
	aM = C
	aN = C
as:
	cR = m.G1
	if cR == 2 {
		goto at
	}
	ab = C
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	E = aa
	aO = aL
	ad = aM
	F = aN
aw:
	c1 = m.G1
	aP = 0
	if base.B2i32(c1 == aP)|base.B2i32(ab == aP) != 0 {
		goto ax
	}
	G = E
ay:
	c4 = m.G1
	c5 = m.G1
	if c5 != 0 {
		goto az
	}
	aQ = base.B2i32(G == 2)
aA:
	if aQ != 0 {
		goto aB
	}
	aR = 1
aC:
	if aR != 0 {
		goto aD
	}
aE:
	c9 = m.G1
	if c9 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dj = m.G1
	if dj == 1 {
		p = o
		q = B
		r = e
		s = h
		t = i
		u = 3
		goto a
	}
	goto d
ar:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(D)))
	cO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = cN
	aL = cP
	aM = cQ
	aN = cO
	goto as
j:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aU
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	goto i
at:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ab = cX
	goto au
av:
	cZ = m.G0
	ac = cZ - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	c0 = Fn7578(m, aa)
	a = m.M
	b = m.StepsLeft
	E = c0
	aO = 2
	ad = ac
	F = ac + 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c2 = Fn10559(m, E, F, 4920)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aT = E
		aU = 0
		goto j
	}
	G = c2
	goto ay
az:
	aQ = F
	goto aA
aB:
	aR = c4
	goto aC
aD:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(ab == 1) != 0 {
		goto aG
	}
aH:
	goto aE
aG:
	m.StepsLeft = b - 1
	c7 = Fn9513(m, G)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c8 = m.G1
	if c8 == aS {
		aT = G
		aU = aS
		goto j
	}
	goto aH
aF:
	m.G0 = ad + 16
	goto i
J:
	m.StepsLeft = b
	return o
K:
	aV = 1
	dm = m.G1
	if dm == 2 {
		goto aI
	}
	J = I
	ah = aV
	ai = aV
aJ:
	du = m.G1
	if du == 2 {
		goto aK
	}
	aj = 0
aL:
	dB = m.G1
	aW = 0
	if base.B2i32(dB == aW)|base.B2i32(aj == aW) != 0 {
		goto aM
	}
	ak = J
aN:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aj == 1) != 0 {
		goto aO
	}
aP:
	dG = m.G1
	if dG == 0 {
		goto aQ
	}
aR:
	dQ = m.G1
	if dQ == 1 {
		p = ae
		q = af
		r = I
		s = h
		t = i
		u = 4
		goto a
	}
	goto L
aI:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(ag)))
	ds = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	J = dr
	ah = ds
	ai = dt
	goto aJ
k:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aZ
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aY
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ai
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	goto aR
aK:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aj = dA
	goto aL
aM:
	m.StepsLeft = b - 1
	dC = Fn10800(m, J, ah, ai)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aY = J
		aZ = 0
		goto k
	}
	ak = dC
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5210(m, ak)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dF = m.G1
	if dF == aX {
		aY = ak
		aZ = aX
		goto k
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, j, k int32
	var l, o, p, q, K, ay, az, aA, aB, aC, aD, aE, x, aF, r, aG int32
	var L, N, y, aH, O, g, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, c, n, z, s, A, P, Q, R, B, aW, aX int32
	var aY, aZ, a0, a1, a2, C, a3, a4, S, a5, a6, a7, T, U, a8, a9 int32
	var t, u, D, E, ba, V, bb, bc, W, bd, X, be, bf, Y, bg, bh int32
	var bi, v, F, G, H, bj, bk, Z, bl, aa, bm, ab, ac, ad, ae, af int32
	var bn, bo, bp, bq, br, bs, f, bt, bu, bv, bw, I, bx, by, w, bz int32
	var bA, ag, bB, b, bC, ah, ai, bD, bE, aj, ak, bF, bG, bH, bI, bJ int32
	var bK, i, bL, bM, bN int32
	var al, bO, bP, bQ, bR, bS, bT, bU, bV int64
	J = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	j = l0
	k = l1
	l = l2
	o = l3
	p = l4
	q = l5
	K = J
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	x = J
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	r = base.B2i32(k == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	y = r
l:
	aH = m.G1
	O = 0
	if base.B2i32(aH == O)|base.B2i32(x == O) != 0 {
		goto m
	}
n:
	I = y
a:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	w = I
p:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(x == 1) != 0 {
		goto q
	}
	b = w
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	j = ar
	k = as
	l = at
	o = au
	p = av
	q = aw
	K = ax
	goto f
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ak
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = d
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto h
i:
	r = K
	goto j
k:
	if r != 0 {
		I = r
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = base.B2i32(L&32512 != 20224)
	if L&32512 != 20224 {
		I = N
		goto a
	}
	y = N
	goto l
m:
	g = 0
	aI = m.G1
	if aI == 2 {
		goto t
	}
	c = j
	n = g
	z = 25235335
	s = g
	A = g
	P = g
	Q = g
	R = g
	B = g
u:
	aW = m.G1
	if aW == 2 {
		goto v
	}
	C = g
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	t = n
	u = P
	D = Q
	E = R
y:
	ba = m.G1
	V = 0
	if base.B2i32(ba == V)|base.B2i32(C == V) != 0 {
		goto z
	}
	W = t
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	v = c
	F = W
	G = A
	H = B
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
	aa = v
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
c:
	bw = m.G1
	if bw == 1 {
		aj = y
		ak = 0
		goto b
	}
	goto n
t:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aN
	n = aV
	z = aO
	s = aP
	A = aQ
	P = aR
	Q = aS
	R = aT
	B = aU
	goto u
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 36
	goto c
v:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	C = a2
	goto w
x:
	a4 = m.G0
	S = a4 - 16
	m.G0 = S
	if n != 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	T = a6 - a7
	U = c + 144
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = a9
	u = S
	D = T
	E = a8
	goto y
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	T = a5
	U = n + 8
	goto H
z:
	m.StepsLeft = d - 1
	bb = Fn6278(m, t)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ab = c
		ac = t
		ad = A
		ae = B
		af = 0
		goto d
	}
	W = bb
	goto A
B:
	X = c + 240
	be = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bf = be | 4096
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	Y = c + 260
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+156)))
	v = bi
	F = Y
	G = bg
	H = bh
	goto C
D:
	m.StepsLeft = d - 1
	bk = Fn5035(m, G, H, E, D, v, z, s)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bl = m.G1
	if bl == Z {
		ab = v
		ac = F
		ad = G
		ae = H
		af = Z
		goto d
	}
	aa = bk
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	m.G0 = u + 16
	goto c
o:
	by = *(*int32)(unsafe.Add(a, uint32(j+204)))
	w = by
	goto p
q:
	m.StepsLeft = d - 1
	bA = Fn7366(m, w, 47, 76, 4)
	a = m.M
	d = m.StepsLeft
	ag = 1
	bB = m.G1
	if bB == ag {
		aj = w
		ak = ag
		goto b
	}
	b = bA
	goto r
s:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = al
	*(*int64)(unsafe.Add(a, uint32(b+12))) = al
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 12032
	bO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bP
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	ah = j + 208
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD&32767 | bE<<15
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = bV
	m.StepsLeft = d
	return b
}
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, C, D, E, F, G, d, H, I, J, K, L, N, O, P, g int32
	var o, h, f, i, j, k, p, Q, R, S, T, U, V, W, q, X int32
	var t, r, Y, Z, l, aa, ab, n, ac, ad, u, ae, b, af, v, w int32
	var x, ag, ah, y, z, A, ai, aj, ak, al, am, an, e, ao, ap, aq int32
	var B, ar, as, at, au, av, aw, ax, ay int64
	s = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	o = l1
	h = l2
	f = l3
	i = l4
	j = l5
	k = l6
	p = s
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	q = s
e:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(q == t) != 0 {
		goto f
	}
	l = p
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	n = h
i:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(q == 1) != 0 {
		goto j
	}
	b = n
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 32
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = H
	o = P
	h = I
	f = J
	i = K
	j = L
	k = N
	p = O
	goto c
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = c
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	q = W
	goto e
f:
	r = 0
	m.StepsLeft = c - 1
	Y = Fn7770(m, g, r, h, r, f)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		y = h
		z = p
		A = r
		goto a
	}
	l = Y
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(g+204)))
	n = ab
	goto i
j:
	m.StepsLeft = c - 1
	ad = Fn7366(m, n, 87, 80, 4)
	a = m.M
	c = m.StepsLeft
	u = 1
	ae = m.G1
	if ae == u {
		y = n
		z = l
		A = u
		goto a
	}
	b = ad
	goto k
l:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = B
	*(*int64)(unsafe.Add(a, uint32(b+12))) = B
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22272
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = as
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	v = 32
	*(*int32)(unsafe.Add(a, uint32(l+v))) = b
	w = g + 208
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag&32767 | ah<<15
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = at
	au = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+v))) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = ay
	m.StepsLeft = c
	return b
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var f, o, g, ae, d, af, h, b, y, z, A, B, p, C, D, E int32
	var F, G, H, ag, I, s, J, i int32
	var q, K, L, ah, ai, c, e, N, O, P, Q, t, u, j, r, R int64
	var S, k, v, T, U, V, w, W, X, Y, Z, l, x, aa, ab, ac int64
	var ad int64
	f = 0
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = q
	if g == f {
		i = f
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l1+144)))
		if ae != base.I32_wrap_i64(q) {
			i = f
		} else {
			if q < 0 {
				i = f
			} else {
				d = base.I32_wrap_i64(int64(uint64(q) >> 32))
				af = *(*int32)(unsafe.Add(a, uint32(l1+44)))
				if af-g < d {
					i = f
				} else {
					K = 0
					L = 1
					if o <= 0 {
						h = g
						c = K
						b = 0
						e = L
					} else {
						if d < o {
							h = g
							c = K
							b = 0
							e = L
						} else {
							ah = int64(*(*int32)(unsafe.Add(a, uint32(l1+60))))
							ai = int64(*(*int32)(unsafe.Add(a, uint32(l1+56))))
							h = g + o
							c = ah
							b = o
							e = ai
						}
					}
					if b < d {
						if (d-b)&1 != 0 {
							y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
							if y != 9 {
								if c != 0 {
									N = c
								} else {
									N = e
								}
								if y == 32 {
									O = c
								} else {
									O = N
								}
								P = O
								Q = e
							} else {
								P = c
								Q = (e-1)&-8 + 8
							}
							z = 1
							A = h + z
							t = P
							u = Q + 1
							B = b + z
						} else {
							A = h
							t = c
							u = e
							B = b
						}
						if d-1 != b {
							p = A
							j = t
							r = u
							C = d - B
							for {
								n--
								if n < 0 {
									n = base.StepsOut(m, n)
								}
								D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
								if D == 9 {
									k = j
									v = (r-1)&-8 + 8
								} else {
									if j != 0 {
										R = j
									} else {
										R = r
									}
									if D == 32 {
										S = j
									} else {
										S = R
									}
									k = S
									v = r
								}
								E = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
								if E != 9 {
									T = v + 1
									if k != 0 {
										U = k
									} else {
										U = T
									}
									if E == 32 {
										V = k
									} else {
										V = U
									}
									w = V
									W = T
								} else {
									w = k
									W = v&-8 + 8
								}
								F = 2
								X = W + 1
								G = C - F
								if G != 0 {
									p = p + F
									j = w
									r = X
									C = G
									continue
								}
								break
								break
							}
							Y = w
							Z = X
						} else {
							Y = t
							Z = u
						}
						l = Y
						H = d
						x = Z
					} else {
						l = c
						H = b
						x = e
					}
					*(*int32)(unsafe.Add(a, uint32(l1+52))) = H
					ag = base.B2i32(l != 0)
					*(*int32)(unsafe.Add(a, uint32(l0+16))) = ag
					aa = 2147483647
					if uint64(aa) <= uint64(l) {
						ab = aa
					} else {
						ab = l
					}
					I = base.I32_wrap_i64(ab)
					*(*int32)(unsafe.Add(a, uint32(l1+60))) = I
					ac = 2147483647
					if uint64(ac) <= uint64(x) {
						ad = ac
					} else {
						ad = x
					}
					s = base.I32_wrap_i64(ad)
					*(*int32)(unsafe.Add(a, uint32(l1+56))) = s
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
					if l != 0 {
						J = I
					} else {
						J = s
					}
					i = J
				}
			}
		}
	}
	m.StepsLeft = n
	return i
}
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, h, i, j int32
	var k, J, K, ak, al, am, an, ao, ap, aq, n, ar, as, L, l, c int32
	var at, o, au, d, av, aw, ax, ay, az, aA, N, aB, aC, t, aD, O int32
	var aE, u, aF, P, v, p, aG, Q, aH, aI, aJ, aK, aL, w, aM, aN int32
	var aO, x, y, z, aP, aQ, aR, aS, aT, aU, aV, R, aW, q, aX, S int32
	var aY, aZ, T, a0, a1, a2, a3, a4, a5, a6, A, a7, a8, a9, U, ba int32
	var f, bb, bc, B, bd, be, V, C, bf, bg, r, bh, W, bi, bj, X int32
	var Y, bk, bl, D, E, bm, bn, bo, F, G, H, I, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	k = l3
	J = s
	K = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	n = s
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	l = J
	c = K
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	p = l
k:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(n == Q) != 0 {
		goto l
	}
	f = p
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	C = f
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	r = h
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	X = r
	Y = C
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	D = X
	E = i
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ae
	i = aj
	j = af
	k = ag
	J = ah
	K = ai
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = I
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	n = aq
	goto g
h:
	as = m.G0
	L = as - 32
	m.G0 = L
	l = base.B2i32(uint32(j-65536) <= 4294901758)
	c = L
	goto i
j:
	if l != 0 {
		C = l
		goto o
	}
	if uint32(k-65536) <= 4294901758 {
		X = h
		Y = l
		goto u
	}
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	au = *(*int32)(unsafe.Add(a, uint32(o+8)))
	d = au
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay&2147418113 == 1717960705 {
		goto D
	}
	N = d + 28
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(N) < uint32(aB+aC<<2) {
		d = N
		goto A
	}
	v = 0
b:
	p = v
	goto k
E:
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aD&2 == 0 {
		goto F
	}
	P = t
G:
	v = P
	goto b
B:
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aw != 0 {
		goto E
	}
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+4)))
	v = aA
	goto b
F:
	O = t
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O-4)))
	u = aE & -4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF&2 == 0 {
		O = u
		goto H
	}
	P = u
	goto G
l:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	x = 4
	y = p
	z = 20
J:
	aP = m.G1
	if aP == 2 {
		goto K
	}
	R = 0
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	q = x
N:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(R == S) != 0 {
		goto O
	}
	T = q
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		F = h
		G = i
		H = p
		I = 0
		goto a
	}
	f = U
	goto m
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = aM
	y = aN
	z = aO
	goto J
R:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	U = 0
	goto c
K:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto L
M:
	q = x<<12 | 0 | 26
	goto N
O:
	m.StepsLeft = b - 1
	aY = Fn5602(m, y, q, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto R
	}
	T = aY
	goto P
Q:
	U = T
	goto c
n:
	bc = m.G0
	B = bc - 16
	m.G0 = B
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	if bd == 0 {
		goto S
	}
T:
	m.G0 = B + 16
	V = 16
	*(*int32)(unsafe.Add(a, uint32(f+V))) = j&65535 | k<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int32)(unsafe.Add(a, uint32(f+8))) = h
	m.G0 = c + 32
	m.StepsLeft = b
	return f
S:
	m.StepsLeft = b - 1
	be = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = be
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bg = *(*int32)(unsafe.Add(a, _consts[63]))
	r = bg
	goto q
r:
	m.StepsLeft = b - 1
	Fn5036(m, r, 25296945, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bi = m.G1
	if bi == W {
		F = r
		G = i
		H = C
		I = W
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	bl = *(*int32)(unsafe.Add(a, _consts[63]))
	D = bl
	E = c + 16
	goto w
x:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25296904, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		F = D
		G = E
		H = Y
		I = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, bc, bd, be, bf, l, bg, bh, bi, bj, bk, u, v, ax, T int32
	var w, bl, bm, bn, bo, bp, bq, br, x, bs, bt, ay, i, bu, az, aA int32
	var bv, bw, bx, by, bz, aB, bA, bB, c, aC, bC, bD, bE, bF, bG, bH int32
	var bI, n, bJ, y, bK, aD, aE, bL, bM, U, aF, bN, V, W, z, X int32
	var bO, aG, aH, bP, bQ, A, bR, aI, bS, bT, aJ, bU, B, bV, bW, C int32
	var bX, bY, bZ, D, b0, b1, b2, E, b3, F, G, H, b4, b5, b6, b7 int32
	var b8, b9, aK, ca, cb, cc, aL, cd, d, ce, I, f, cf, Y, aM, cg int32
	var ch, ci, cj, ck, J, cl, cm, cn, co, K, g, L, Z, cp, cq, cr int32
	var cs, ct, cu, cv, aa, cw, aN, cx, cy, e, cz, ab, cA, cB, aO, cC int32
	var cD, aP, cE, aQ, aR, aS, cF, cG, cH, cI, cJ, cK, N, cL, cM, cN int32
	var ac, aT, cO, ad, cP, cQ, aU, ae, aV, af, cR, aW, cS, o, p, cT int32
	var O, aX, ag, cU, P, cV, cW, cX, cY, cZ, j, c0, c1, c2, c3, c4 int32
	var c5, ah, Q, ai, q, aj, aY, c6, c7, c8, c9, da, db, dc, ak, dd int32
	var de, h, al, R, am, r, df, aZ, an, dg, a0, a1, dh, di, ao, dj int32
	var a2, ap, aq, dk, dl, a3, dm, a4, dn, a5, a6, a7, a8, do, dp, dq int32
	var dr, ds, dt, k, du, dv, dw, a9, dx, S, dy, ba, dz, dA, ar, dB int32
	var dC, as, at, au, av, aw, dD, dE, dF, dG, dH, dI, s, dJ, dK, dL int32
	t = 0
	bb = m.G1
	if bb == 2 {
		goto l
	}
	u = l0
	v = l1
	ax = t
	T = t
	w = t
m:
	bl = m.G1
	if bl == 2 {
		goto n
	}
	x = t
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	i = ax
q:
	bu = m.G1
	az = 0
	if base.B2i32(bu == az)|base.B2i32(x == az) != 0 {
		goto r
	}
	d = v
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	I = u
	f = T
u:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
	ad = w
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	O = I
	aX = d
	ag = f
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(x == 2) != 0 {
		goto z
	}
	S = O
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = bg
	v = bk
	ax = bh
	T = bi
	w = bj
	goto m
c:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aw
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = av
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	m.StepsLeft = b
	return 0
n:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	x = br
	goto o
p:
	bt = m.G0
	ay = bt - 16
	m.G0 = ay
	i = ay
	goto q
r:
	aA = 0
	bv = m.G1
	if bv == 2 {
		goto C
	}
	c = v
	aC = aA
D:
	bC = m.G1
	if bC == 2 {
		goto E
	}
	n = aA
F:
	bJ = m.G1
	if bJ != 0 {
		goto G
	}
	y = base.B2i32(c == 0)
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	X = y
J:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(n == aG) != 0 {
		goto K
	}
	A = X
L:
	bR = m.G1
	if A != 0 {
		goto M
	}
	aI = 1
N:
	if aI == 0 {
		E = c
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	B = c
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	C = A
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	D = B
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	E = D
d:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cd = m.G1
	if cd == 1 {
		as = u
		at = v
		au = T
		av = w
		aw = 0
		goto c
	}
	d = aL
	goto s
C:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	c = bA
	aC = bB
	goto D
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = H
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = G
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aL = 0
	goto h
E:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	n = bI
	goto F
G:
	y = aC
	goto H
I:
	if y != 0 {
		z = y
		goto e
	}
	aD = c & 3
	if aD != 0 {
		z = aD
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = base.B2i32(aE&31 != 12)
	if aE&31 != 12 {
		z = bL
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = bM & -2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27855536 {
		E = c
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aF != 0 {
		U = aF
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = bN & -2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27855664 {
		E = c
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if W != 0 {
		V = W
		goto Z
	}
	z = W
e:
	X = z
	goto J
K:
	aH = 1
	m.StepsLeft = b - 1
	bP = Fn10979(m, c, 3569, aH)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aH {
		F = c
		G = X
		H = 0
		goto a
	}
	A = bP
	goto L
M:
	aI = bR
	goto N
O:
	m.StepsLeft = b - 1
	bT = Fn9487(m, 25287709, 27)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bU = m.G1
	if bU == aJ {
		F = c
		G = A
		H = aJ
		goto a
	}
	B = bT
	goto P
Q:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	C = bW
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn5040(m, C, B)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		F = B
		G = C
		H = 2
		goto a
	}
	D = bY
	goto T
U:
	m.StepsLeft = b - 1
	Fn5210(m, D)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		F = D
		G = C
		H = 3
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aL = E
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	I = i + 8
	f = 512
	goto u
v:
	Y = 0
	aM = 2
	cg = m.G1
	if cg == aM {
		goto aa
	}
	K = Y
	g = aM
	L = I
	Z = Y
ab:
	cp = m.G1
	if cp == 2 {
		goto ac
	}
	aa = Y
ad:
	cw = m.G1
	aN = 0
	if base.B2i32(cw == aN)|base.B2i32(aa == aN) != 0 {
		goto ae
	}
	e = K
af:
	cz = m.G1
	if cz != 0 {
		goto ag
	}
	ab = base.B2i32(g <= 0)
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
aj:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aa == 1) != 0 {
		goto ak
	}
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
f:
	cE = m.G1
	if cE == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = 1
	cO = m.G1
	if cO == aT {
		as = I
		at = d
		au = f
		av = w
		aw = aT
		goto c
	}
	ad = ac
	goto w
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = cl
	g = co
	L = cm
	Z = cn
	goto ab
i:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aS
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	ac = 0
	goto g
ac:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aa = cv
	goto ad
ae:
	m.StepsLeft = b - 1
	cx = Fn3964(m, K, g)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aQ = K
		aR = Z
		aS = 0
		goto i
	}
	e = cx
	goto af
ag:
	ab = Z
	goto ah
ai:
	if ab != 0 {
		goto f
	}
	if L == 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3968(m, e, 0, g, L, e)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cC = m.G1
	if cC == aO {
		aQ = e
		aR = ab
		aS = aO
		goto i
	}
	goto al
am:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP&-4161537 | g<<15
	ac = e
	goto g
an:
	ac = e
	goto g
x:
	if d == 0 {
		o = d
		p = f
		goto b
	}
	if d&3 != 0 {
		o = d
		p = f
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ&31 != 12 {
		o = d
		p = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ae = aU & -2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 27855536 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aV != 0 {
		ae = aV
		goto ao
	}
	o = d
	p = f
b:
	cT = *(*int32)(unsafe.Add(a, _consts[41]))
	O = cT
	aX = o
	ag = p
	goto y
ap:
	af = d + 20
	if aU&1 != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	aW = cR
ar:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	o = af
	p = cS & 512
	goto b
aq:
	aW = af
	goto ar
z:
	P = 0
	cV = m.G1
	if cV == 2 {
		goto as
	}
	ah = O
	Q = 3185
	ai = P
	q = 3882
	aj = ad
	aY = P
at:
	c6 = m.G1
	if c6 == 2 {
		goto au
	}
	ak = P
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	R = ah
	am = ai
	r = aY
ax:
	df = m.G1
	if R != 0 {
		goto ay
	}
	aZ = 1
az:
	an = 0
	dg = m.G1
	if base.B2i32(dg == an)|base.B2i32(ak == an) != 0 {
		goto aA
	}
	a0 = an
aB:
	if a0 != 0 {
		goto aC
	}
	ao = am
aD:
	dj = m.G1
	if dj == 0 {
		goto aE
	}
	ap = R
	aq = Q
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ak == 1) != 0 {
		goto aG
	}
	a4 = q
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dx = m.G1
	if dx == 1 {
		as = O
		at = aX
		au = ag
		av = ad
		aw = 2
		goto c
	}
	S = a9
	goto A
as:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ah = c0
	Q = c1
	ai = c2
	q = c3
	aj = c4
	aY = c5
	goto at
k:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a8
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	a9 = 0
	goto j
au:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ak = dc
	goto av
aw:
	de = m.G0
	h = de - 32
	m.G0 = h
	al = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	R = base.B2i32(q == al)
	am = al
	r = h
	goto ax
ay:
	aZ = df
	goto az
aA:
	a0 = aZ
	goto aB
aC:
	a1 = 0
	m.StepsLeft = b - 1
	dh = Fn8050(m, q, aj, a1, -1)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a5 = R
		a6 = Q
		a7 = am
		a8 = a1
		goto k
	}
	ao = dh
	goto aD
aE:
	a2 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a2
	ap = r + 8
	aq = a2
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn11041(m, 5019, ap, ao, aq)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dm = m.G1
	if dm == a3 {
		a5 = ap
		a6 = aq
		a7 = ao
		a8 = a3
		goto k
	}
	a4 = dl
	goto aH
aI:
	m.G0 = r + 32
	a9 = a4
	goto j
B:
	ba = S + 20
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if dz&1 == 0 {
		goto aJ
	}
	ar = ba
aK:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	dC = ag | dB&65023
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dC)
	m.G0 = i + 16
	m.StepsLeft = b
	return S
aJ:
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	ar = dA
	goto aK
}
func Fn8451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, d, aw, ax, ay int32
	var az, by, bz, bA, bB, bC, bD, bE, h, bF, bG, L, aA, x, aB, N int32
	var O, y, aC, aD, aE, aF, aG, P, aH, aI, Q, aJ, aK, R, aL, aM int32
	var bH, S, z, k, T, l, bI, aN, bJ, aO, bK, bL, e, bM, bN, bO int32
	var aP, bP, aQ, n, A, bQ, U, bR, bS, bT, bU, bV, V, bW, bX, bY int32
	var c, aR, aS, bZ, b0, b1, b2, b3, b4, b5, B, b6, b7, aT, C, o int32
	var b8, D, b9, W, ca, aU, cb, X, Y, cc, aV, cd, ce, E, cf, F int32
	var cg, ch, aW, ci, aX, G, Z, cj, aa, aY, ck, cl, ab, cm, cn, co int32
	var ac, ad, ae, cp, cq, cr, cs, ct, cu, af, cv, cw, cx, aZ, a0, cy int32
	var H, cz, cA, cB, I, cC, a1, cD, p, J, cE, a2, cF, a3, ag, cG int32
	var cH, cI, cJ, cK, ah, cL, cM, cN, f, ai, aj, cO, cP, cQ, cR, cS int32
	var cT, cU, ak, cV, a4, cW, cX, g, cY, al, cZ, am, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, K, bd, c0, an, c1, c2, be, c3, c4, bf, bg, bh int32
	var bi, c5, c6, c7, c8, c9, da, ao, db, dc, dd, bj, de, ap, df, aq int32
	var dg, dh, di, dj, dk, dl, ar, dm, dn, do, as, q, at, dp, dq, dr int32
	var ds, dt, du, dv, bk, dw, bl, au, dx, bm, dy, dz, dA, dB, dC, dD int32
	var dE, dF, av, dG, dH, dI, dJ, dK, dL, r, s, t, u, v, dM, dN int32
	var dO, dP, dQ, dR, w, dS, dT, dU int32
	var bn int64
	i = 0
	bo = m.G1
	if bo == 2 {
		goto k
	}
	d = l0
	aw = i
	ax = i
	ay = i
	az = i
l:
	by = m.G1
	if by == 2 {
		goto m
	}
	h = i
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	z = aw
	k = ax
	T = ay
	l = az
p:
	bI = m.G1
	if z != 0 {
		goto q
	}
	aN = 1
r:
	if aN != 0 {
		goto s
	}
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bt
	aw = bx
	ax = bu
	ay = bv
	az = bw
	goto l
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 20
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
	h = bE
	goto n
o:
	bG = m.G0
	L = bG - 16
	m.G0 = L
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aB = L + 12
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O <= N {
		S = N
		goto d
	}
	if 174 < uint32(x) {
		goto v
	}
	y = x
w:
	aC = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	aD = 2
	aE = aC + O<<(uint(aD)%32)
	aF = 1
	aG = O - aF
	P = y & aG
	aH = *(*int32)(unsafe.Add(a, uint32(aE+P<<(uint(aD)%32))))
	if y != int32(uint32(aH)>>(uint(aF)%32)) {
		goto x
	}
	aM = P
y:
	bH = *(*int32)(unsafe.Add(a, uint32(aC+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	S = 1
d:
	z = S
	k = L
	T = x
	l = aB
	goto p
v:
	y = int32(uint32(x) >> 4)
	goto w
x:
	aI = P
	Q = 1
	aJ = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ&1 == 0 {
		S = N
		goto d
	}
	aK = 1
	R = (aI + Q) & aG
	aL = *(*int32)(unsafe.Add(a, uint32(aE+R<<2)))
	if y != int32(uint32(aL)>>(uint(aK)%32)) {
		aI = R
		Q = Q + aK
		aJ = aL
		goto z
	}
	aM = R
	goto y
q:
	aN = bI
	goto r
s:
	bJ = m.G1
	aO = 0
	if base.B2i32(bJ == aO)|base.B2i32(h == aO) != 0 {
		goto A
	}
	e = T
B:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	n = d
	A = z
D:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	H = A
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	I = H
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	p = n
	J = l
J:
	cE = m.G1
	if p != 0 {
		goto K
	}
	a2 = 1
L:
	if a2 != 0 {
		goto M
	}
	aq = p
N:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	goto t
A:
	m.StepsLeft = b - 1
	bK = Fn11033(m, 2)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = d
		s = z
		t = T
		u = l
		v = 0
		goto a
	}
	e = bK
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if aP != 0 {
		goto Q
	}
	aQ = 0
R:
	n = aQ
	A = bN
	goto D
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	aQ = bP
	goto R
E:
	U = 0
	bR = m.G1
	if bR == 2 {
		goto S
	}
	c = A
	aR = U
	aS = U
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	B = U
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	C = aR
	o = aS
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	D = C
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	Y = D
ab:
	cc = m.G1
	aV = 0
	if base.B2i32(cc == aV)|base.B2i32(B == aV) != 0 {
		goto ac
	}
	E = Y
ad:
	cf = m.G1
	if base.B2i32(cf == 0)&base.B2i32(E == 2) != 0 {
		aa = c
		aY = E
		goto ae
	}
	F = E
af:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(B == 1) != 0 {
		goto ag
	}
	aX = c
ah:
	G = aX
	Z = F
e:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	aa = G
	aY = Z
ae:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ab = aa
ak:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(B == 2) != 0 {
		goto al
	}
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cy = m.G1
	if cy == a0 {
		r = n
		s = A
		t = e
		u = l
		v = a0
		goto a
	}
	H = aZ
	goto F
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = bW
	aR = bY
	aS = bX
	goto T
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ae
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aZ = 0
	goto f
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	B = b5
	goto V
W:
	b7 = m.G0
	aT = b7 - 16
	m.G0 = aT
	C = base.B2i32(c&255 == 14)
	o = aT
	goto X
Y:
	if C != 0 {
		G = c
		Z = C
		goto e
	}
	D = base.B2i32(c == 0)
	goto Z
aa:
	if D != 0 {
		X = D
		goto c
	}
	W = c & 3
	if W != 0 {
		X = W
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 == 20 {
		G = c
		Z = W
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aU&31 != 5)
	if aU&31 != 5 {
		X = cb
		goto c
	}
	F = c
	goto af
c:
	Y = X
	goto ab
ac:
	m.StepsLeft = b - 1
	cd = Fn7625(m, c, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ac = c
		ad = Y
		ae = 0
		goto b
	}
	E = cd
	goto ad
ag:
	m.StepsLeft = b - 1
	ch = Fn9953(m, F)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ci = m.G1
	if ci == aW {
		ac = c
		ad = F
		ae = aW
		goto b
	}
	aX = ch
	goto ah
ai:
	m.G0 = o + 16
	aZ = G
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	cl = *(*int32)(unsafe.Add(a, _consts[25]))
	ab = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25250384, o)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ac = ab
		ad = aY
		ae = 2
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	cA = Fn9936(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		r = n
		s = H
		t = e
		u = l
		v = 2
		goto a
	}
	I = cA
	goto H
I:
	a1 = n + 292
	cD = *(*int32)(unsafe.Add(a, uint32(a1)))
	p = cD
	J = a1
	goto J
K:
	a2 = cE
	goto L
M:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 3) != 0 {
		goto ao
	}
	ap = p
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	aq = ap
	goto N
ao:
	a3 = 2
	ag = 0
	cG = m.G1
	if cG == a3 {
		goto as
	}
	f = a3
	ai = ag
	aj = ag
at:
	cO = m.G1
	if cO == 2 {
		goto au
	}
	ak = ag
av:
	cV = m.G1
	a4 = 0
	if base.B2i32(cV == a4)|base.B2i32(ak == a4) != 0 {
		goto aw
	}
	g = aj
ax:
	cY = m.G1
	if cY == 0 {
		goto ay
	}
	al = ai
az:
	cZ = m.G1
	if cZ == 0 {
		goto aA
	}
	K = f
	bd = al
aB:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ak == 1) != 0 {
		goto aC
	}
	be = K
aD:
	c3 = m.G1
	if c3 == 0 {
		goto aE
	}
g:
	c4 = m.G1
	if c4 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	de = m.G1
	if de == 1 {
		r = p
		s = I
		t = e
		u = J
		v = 3
		goto a
	}
	ap = bj
	goto ap
as:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = cL
	ai = cN
	aj = cM
	goto at
i:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bi
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bh
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bj = 0
	goto h
au:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ak = cU
	goto av
aw:
	m.StepsLeft = b - 1
	cW = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bf = f
		bg = ai
		bh = aj
		bi = 0
		goto i
	}
	g = cW
	goto ax
ay:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(g))) = bn
	al = base.B2i32(f <= 0)
	goto az
aA:
	if al != 0 {
		goto g
	}
	am = 2
	a5 = 3
	a6 = int32(uint32(f) >> (uint(a5) % 32))
	a7 = a6 | int32(uint32(int32(uint32(f)>>(uint(am)%32))|f|a6)>>(uint(am)%32))
	a8 = 4
	a9 = a7 | int32(uint32(a7)>>(uint(a8)%32))
	ba = a9 | int32(uint32(a9)>>8)
	bb = int32(uint32(ba) >> 16)
	bc = (ba|bb)<<(uint(am)%32) + a8
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	K = bc << (uint(a5) % 32)
	bd = bb
	goto aB
aC:
	an = 1
	m.StepsLeft = b - 1
	c1 = Fn5614(m, an, K)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == an {
		bf = K
		bg = bd
		bh = g
		bi = an
		goto i
	}
	be = c1
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = be
	goto g
aF:
	bj = g
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	goto ar
O:
	dh = m.G1
	if dh == 2 {
		goto aG
	}
	as = aq
	q = I
	at = e
aH:
	dp = m.G1
	if dp == 2 {
		goto aI
	}
	bk = 0
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
	au = q
aL:
	dx = m.G1
	bm = 0
	if base.B2i32(dx == bm)|base.B2i32(bk == bm) != 0 {
		goto aM
	}
aN:
	dz = m.G1
	if dz == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		r = aq
		s = I
		t = e
		u = J
		v = 4
		goto a
	}
	goto P
aG:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = dm
	q = dn
	at = do
	goto aH
aO:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	goto j
aI:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bk = dv
	goto aJ
aK:
	if 174 < uint32(q) {
		goto aP
	}
	bl = q
aQ:
	au = bl
	goto aL
aP:
	bl = int32(uint32(q) >> 4)
	goto aQ
aM:
	m.StepsLeft = b - 1
	Fn9990(m, as, au, at)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aO
	}
	goto aN
u:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.G0 = k + 16
	m.StepsLeft = b
	return dL
}
func Fn8501(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aI, aJ, aK, aL, aM, F, aN, aO, aP, j, S, T, aQ, aR, aS int32
	var aT, aU, aV, aW, e, aX, aY, U, aZ, q, d, a0, V, r, a1, a2 int32
	var a3, a4, a5, s, a6, a7, a8, a9, t, W, X, Y, ba, bb, bc, bd int32
	var be, bf, bg, Z, bh, bi, aa, bj, G, f, bk, ab, ac, bl, bm, bn int32
	var ad, ae, af, ag, bo, bp, ah, ai, u, H, bq, aj, br, bs, I, bt int32
	var bu, ak, al, J, bv, bw, bx, by, bz, bA, bB, v, bC, bD, bE, am int32
	var bF, k, bG, an, bH, K, bI, bJ, w, bK, bL, x, bM, y, bN, bO int32
	var bP, bQ, bR, l, bS, bT, bU, bV, bW, z, A, ao, ap, aq, bX, bY int32
	var bZ, b0, b1, b2, b3, L, b4, b5, N, ar, as, b6, b7, at, au, b8 int32
	var n, B, O, b9, av, ca, aw, cb, cc, P, cd, Q, ce, cf, ax, cg int32
	var ch, ci, ay, az, cj, ck, cl, aA, aB, cm, cn, co, cp, cq, cr, o int32
	var cs, ct, cu, cv, aC, c, cw, cx, C, cy, aD, cz, cA, cB, aE, cC int32
	var cD, aF, D, cE, aG, cF, cG, E, cH, cI, cJ, cK, aH, cL, cM, g int32
	var h, i, cN, cO, cP, cQ, cR, cS, R, cT, cU, cV int32
	_ = cf
	p = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	j = p
	S = p
	T = p
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	e = p
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	q = S
	d = T
k:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(e == V) != 0 {
		goto l
	}
	k = q
m:
	bG = m.G1
	if k != 0 {
		goto n
	}
	an = 1
o:
	if an != 0 {
		goto p
	}
	aC = j
	c = k
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	C = aC
s:
	cy = m.G1
	if C != 0 {
		goto t
	}
	aD = 1
u:
	if aD != 0 {
		goto v
	}
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	aO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = aN
	S = aP
	T = aO
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = i
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	m.StepsLeft = b
	return 0
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	e = aW
	goto i
j:
	aY = m.G0
	U = aY - 32
	m.G0 = U
	aZ = *(*int32)(unsafe.Add(a, _consts[64]))
	q = aZ
	d = U
	goto k
l:
	r = 0
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	t = q
	W = r
	X = r
	Y = r
z:
	ba = m.G1
	if ba == 2 {
		goto A
	}
	Z = r
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	G = W
	f = Y
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	u = G
	H = X
F:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(Z == aj) != 0 {
		goto G
	}
	I = u
H:
	bt = m.G1
	if bt == 0 {
		goto I
	}
	al = I
J:
	J = al
b:
	bv = m.G1
	if bv == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		g = j
		h = q
		i = 0
		goto a
	}
	k = am
	goto m
y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a6
	W = a7
	X = a9
	Y = a8
	goto z
L:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	am = 0
	goto c
A:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	Z = bg
	goto B
C:
	bi = m.G0
	aa = bi - 16
	m.G0 = aa
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	G = bj
	f = aa
	goto D
E:
	if G == 0 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ad == 10 {
		goto O
	}
	ae = ad
P:
	J = ae
	goto b
Q:
	af = *(*int32)(unsafe.Add(a, _consts[35]))
	if af != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	ag = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	ah = bp
S:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+288)))
	if ai == 0 {
		J = 0
		goto b
	}
	u = f + 4
	H = ai
	goto F
M:
	m.StepsLeft = b - 1
	ab = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+32)))
	if bl != bn {
		goto Q
	}
	goto N
O:
	ae = 0
	goto P
R:
	ah = af
	goto S
G:
	m.StepsLeft = b - 1
	br = Fn9383(m, H, t, u)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto L
	}
	I = br
	goto H
I:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I != 0 {
		goto T
	}
	ak = 0
U:
	al = ak
	goto J
T:
	ak = bu
	goto U
K:
	m.G0 = f + 16
	am = J
	goto c
n:
	an = bG
	goto o
p:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
	w = k
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	x = j
Y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
aa:
	aC = x
	c = w
	goto q
V:
	K = 1
	m.StepsLeft = b - 1
	bI = Fn5614(m, K, 2508)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == K {
		g = j
		h = k
		i = K
		goto a
	}
	w = bI
	goto W
X:
	bL = *(*int32)(unsafe.Add(a, _consts[64]))
	x = bL
	goto Y
Z:
	y = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	z = x
	A = w
	ao = y
	ap = y
	aq = y
ac:
	bX = m.G1
	if bX == 2 {
		goto ad
	}
	L = y
ae:
	b4 = m.G1
	if b4 == 0 {
		goto af
	}
	n = ao
	B = ap
	O = aq
ag:
	b9 = m.G1
	if n != 0 {
		goto ah
	}
	av = 1
ai:
	if av != 0 {
		goto aj
	}
	Q = n
ak:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(L == 1) != 0 {
		goto al
	}
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
d:
	cv = m.G1
	if cv == 1 {
		g = x
		h = w
		i = 2
		goto a
	}
	goto aa
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = bS
	A = bW
	ao = bT
	ap = bU
	aq = bV
	goto ac
e:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aB
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = O
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	goto d
ad:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	L = b3
	goto ae
af:
	b5 = m.G0
	N = b5 - 16
	m.G0 = N
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	if ar != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	as = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = as
	b6 = *(*int32)(unsafe.Add(a, uint32(as+28)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	at = b7
ap:
	au = at + 288
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	n = b8
	B = N
	O = au
	goto ag
ao:
	at = ar
	goto ap
ah:
	av = b9
	goto ai
aj:
	ca = m.G1
	aw = 0
	if base.B2i32(ca == aw)|base.B2i32(L == aw) != 0 {
		goto aq
	}
	P = n
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
at:
	Q = P
	goto ak
aq:
	m.StepsLeft = b - 1
	cb = Fn9372(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aA = n
		aB = 0
		goto e
	}
	P = cb
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	goto at
al:
	m.StepsLeft = b - 1
	cf = Fn9386(m, Q, z, A)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cg = m.G1
	if cg == ax {
		aA = Q
		aB = ax
		goto e
	}
	goto am
an:
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	if ci == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = A
aw:
	m.G0 = B + 16
	goto d
au:
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(az+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(az+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+32)))
	if cj != cl {
		goto aw
	}
	goto av
r:
	cx = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	C = cx
	goto s
t:
	aD = cy
	goto u
v:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 3) != 0 {
		goto ax
	}
	aE = C
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
	D = aE
aA:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 4) != 0 {
		goto aB
	}
	E = D
aC:
	cH = m.G1
	if cH == 0 {
		goto aD
	}
aE:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 5) != 0 {
		goto aF
	}
	aH = E
aG:
	cL = m.G1
	if cL == 0 {
		goto aH
	}
aI:
	goto w
ax:
	m.StepsLeft = b - 1
	cA = Fn8503(m, d, 16, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = C
		h = c
		i = 3
		goto a
	}
	aE = cA
	goto ay
az:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cD) <= 1 {
		goto aJ
	}
	aF = 4
aK:
	D = aF
	goto aA
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	aF = 5
	goto aK
aB:
	aG = 4
	m.StepsLeft = b - 1
	cF = Fn4200(m, d, D, aG, 0, 66)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = D
		h = c
		i = aG
		goto a
	}
	E = cF
	goto aC
aD:
	base.MemoryFill(m, d, int32(0), int32(16))
	goto aE
aF:
	m.StepsLeft = b - 1
	cJ = Fn8504(m, 27857140, c, E)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = E
		h = c
		i = 5
		goto a
	}
	aH = cJ
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	goto aI
x:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn8599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, o, W, X, Y, Z, d, F, j, G, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, A, aj, p, k, ak, H, al int32
	var am, q, an, I, ao, ap, J, aq, K, c, ar, r, as, at, au, av int32
	var aw, ax, s, ay, az, aA, aB, t, B, C, D, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, L, N, aK, aL, O, aM, aN, aO, aP, aQ, aR, aS, u int32
	var aT, aU, aV, P, aW, v, aX, aY, w, aZ, a0, a1, l, a2, x, a3 int32
	var a4, y, a5, a6, a7, Q, a8, a9, E, ba, bb, bc, f, g, h, i int32
	var bd, be, bf, bg, bh, bi, z, bj, bk, bl int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	F = n
	j = n
	G = n
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = n
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	p = F
	k = G
h:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(e == H) != 0 {
		goto i
	}
	q = p
j:
	an = m.G1
	if q != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
	c = d
n:
	ar = m.G1
	if ar != 0 {
		goto o
	}
	r = k + 12
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
	v = r
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = j
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
	l = v
v:
	a2 = m.G1
	if a2 != 0 {
		goto w
	}
	x = base.B2i32(l < 0)
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	y = c
z:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	Q = y
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	E = Q
F:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = W
	F = Z
	j = X
	G = Y
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = i
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	goto f
g:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[65]))
	p = aj
	k = A
	goto h
i:
	m.StepsLeft = b - 1
	al = Fn7598(m, d, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		f = d
		g = p
		h = j
		i = 0
		goto a
	}
	q = al
	goto j
k:
	I = an
	goto l
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	K = d
K:
	c = K
	goto n
J:
	m.StepsLeft = b - 1
	ap = Fn7627(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		f = d
		g = q
		h = j
		i = J
		goto a
	}
	K = ap
	goto K
o:
	r = q
	goto p
q:
	at = m.G1
	if at == 2 {
		goto L
	}
	t = c
	B = 135
	C = 1
	D = r
M:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto N
	}
	L = 0
O:
	if base.B2i32(aC == 0)|base.B2i32(L == 0) != 0 {
		goto P
	}
	O = t
Q:
	aM = m.G1
	if aM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		f = c
		g = r
		h = j
		i = 2
		goto a
	}
	v = P
	goto r
L:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = ay
	B = az
	C = aA
	D = aB
	goto M
S:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	P = 0
	goto b
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	L = aJ
	goto O
P:
	N = 1
	m.StepsLeft = b - 1
	aK = Fn10867(m, t, B, C, D, N)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == N {
		goto S
	}
	O = aK
	goto Q
R:
	P = O
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = aY
	goto t
u:
	m.StepsLeft = b - 1
	a0 = Fn4189(m, v, c, w)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		f = c
		g = v
		h = w
		i = 3
		goto a
	}
	l = a0
	goto v
w:
	x = w
	goto x
y:
	if x != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[0]))
		y = a4
		goto z
	}
	if l == 0 {
		Q = c
		goto D
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5036(m, y, 25256036, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = y
		g = l
		h = x
		i = 4
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = a9
	goto F
G:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25341903, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = E
		g = l
		h = x
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aw, ax, ay, az, aA, ab, aB, aC, c, ac, aD, aE, aF, aG, aH int32
	var aI, aJ, e, aK, r, aL, aM, ad, ae, P, af, aN, aO, s, aP, ag int32
	var aQ, aR, t, aS, Q, ah, R, aT, f, aU, aV, j, aW, aX, aY, aZ int32
	var a0, g, a1, a2, a3, a4, a5, a6, S, h, u, ai, v, w, a7, a8 int32
	var a9, ba, bb, bc, bd, k, be, bf, x, y, d, bg, aj, bh, bi, ak int32
	var bj, bk, z, bl, al, bm, bn, T, am, bo, bp, an, ao, bq, A, B int32
	var C, br, bs, bt, l, bu, U, bv, bw, D, bx, by, bz, E, bA, ap int32
	var F, G, H, I, J, bB, bC, bD, bE, bF, bG, i, bH, bI, bJ, aq int32
	var ar, bK, V, bL, K, bM, as, bN, bO, at, L, W, bP, n, X, bQ int32
	var bR, N, bS, bT, bU, au, Y, Z, bV, bW, aa, bX, bY, bZ, o, p int32
	var q, b0, b1, b2, b3, b4, b5, av, b6, b7, b8 int32
	O = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	ac = O
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	e = O
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	r = c & 1
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	P = r
	af = O
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	s = P
q:
	aP = m.G1
	ag = 0
	if base.B2i32(aP == ag)|base.B2i32(e == ag) != 0 {
		goto r
	}
	t = s
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	ah = t
u:
	R = ah
v:
	aT = m.G1
	if aT != 0 {
		goto w
	}
	f = R&31 - 5
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
z:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	V = c
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	K = V
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	at = K
F:
	L = at
	W = f
c:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	n = L
	X = W
d:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	N = X
I:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	au = n
K:
	Y = au
	Z = N
e:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	aa = Y
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = aB
	ac = aC
	goto i
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(av))) = o
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = p
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	e = aJ
	goto k
l:
	r = ac
	goto m
n:
	if r != 0 {
		L = c
		W = r
		goto c
	}
	aM = base.B2i32(c == 0)
	if c == 0 {
		n = c
		X = aM
		goto d
	}
	ad = c & 2
	if ad != 0 {
		n = c
		X = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	P = ae
	af = base.B2i32(ae&31 == 10)
	goto o
p:
	if af != 0 {
		R = P
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, _consts[65]))
	s = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = Fn7598(m, c, s)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = c
		p = s
		q = 0
		goto a
	}
	t = aQ
	goto s
t:
	if t == 0 {
		Y = c
		Z = t
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 10 {
		Y = c
		Z = Q
		goto e
	}
	ah = Q
	goto u
w:
	f = R
	goto x
y:
	switch f {
	case 0:
	default:
		K = c
		goto D
	case 5:
		L = c
		W = f
		goto c
	}
	goto z
A:
	j = 0
	aW = m.G1
	if aW == 2 {
		goto Q
	}
	S = c
	h = 10
	u = j
	ai = j
	v = j
	w = j
R:
	a7 = m.G1
	if a7 == 2 {
		goto S
	}
	k = j
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	y = S
	d = ai
V:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(k == aj) != 0 {
		goto W
	}
	ak = y
X:
	bj = m.G1
	if bj == 0 {
		goto Y
	}
	z = ak
Z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 1) != 0 {
		goto aa
	}
ab:
	bn = m.G1
	if bn == 0 {
		goto ac
	}
	A = z
	B = v
	C = w
ad:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto ae
	}
	l = A
af:
	bu = m.G1
	if bu != 0 {
		goto ag
	}
	U = base.B2i32(u == 0)
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
	D = l
aj:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 3) != 0 {
		goto ak
	}
al:
	bz = m.G1
	if bz == 0 {
		goto am
	}
	E = D
f:
	bA = m.G1
	if bA == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bK = m.G1
	if bK == ar {
		o = c
		p = f
		q = ar
		goto a
	}
	V = aq
	goto B
Q:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = a1
	h = a6
	u = a2
	ai = a3
	v = a4
	w = a5
	goto R
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = J
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	aq = 0
	goto g
S:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	k = bd
	goto T
U:
	bf = m.G0
	x = bf - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	y = x + 12
	d = x
	goto V
W:
	m.StepsLeft = b - 1
	bh = Fn9568(m, y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		F = y
		G = h
		H = v
		I = w
		J = 0
		goto b
	}
	ak = bh
	goto X
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = bk
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn9573(m, z)
	a = m.M
	b = m.StepsLeft
	al = 1
	bm = m.G1
	if bm == al {
		F = z
		G = h
		H = v
		I = w
		J = al
		goto b
	}
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = T + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if bo&32 != 0 {
		goto ao
	}
	an = am
ap:
	if u != 0 {
		goto aq
	}
	ao = d + 8
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(T+12)))
	A = bq
	B = an
	C = ao
	goto ad
ao:
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bp
	goto ap
aq:
	ao = 0
	goto ar
ae:
	m.StepsLeft = b - 1
	bs = Fn4208(m, B, A, C, 0, h, 7)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		F = A
		G = h
		H = B
		I = C
		J = 2
		goto b
	}
	l = bs
	goto af
ag:
	U = h
	goto ah
ai:
	if U != 0 {
		E = l
		goto f
	}
	if l != 2 {
		E = l
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = bw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4215(m, D)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		F = D
		G = U
		H = B
		I = C
		J = 3
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = d + 16
	if E == 2 {
		goto as
	}
	ap = E
at:
	aq = ap
	goto g
as:
	ap = 1
	goto at
C:
	m.StepsLeft = b
	return V
E:
	as = 0
	m.StepsLeft = b - 1
	bN = Fn10834(m, K, 3489, as, as)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = K
		p = f
		q = 2
		goto a
	}
	at = bN
	goto F
G:
	m.StepsLeft = b
	return L
H:
	bR = *(*int32)(unsafe.Add(a, _consts[65]))
	N = bR
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn7598(m, n, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = n
		p = N
		q = 3
		goto a
	}
	au = bT
	goto K
L:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, aa, 25218224, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = aa
		p = Z
		q = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8751(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ai, aj, ak, al, am, i, an, ao, ap, aq, b, G, H, e, ar int32
	var as, at, au, av, aw, ax, s, ay, I, f, d, az, aA, aB, t, aC int32
	var J, aD, u, v, K, L, aE, N, g, w, aF, aG, aH, O, P, aI int32
	var aJ, Q, j, x, k, l, aK, R, aL, aM, aN, aO, aP, y, aQ, aR int32
	var aS, n, z, o, aT, aU, aV, aW, aX, aY, aZ, A, a0, S, a1, a2 int32
	var p, a3, T, a4, a5, U, V, a6, a7, a8, a9, ba, bb, B, bc, bd int32
	var be, W, bf, X, C, q, D, E, bg, Y, Z, aa, ab, bh, bi, F int32
	var bj, ac, bk, bl, ad, ae, af, ag, ah, bm, bn, bo, bp, bq, br, r int32
	var bs, bt, bu int32
	h = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	b = l0
	G = h
	H = h
	e = h
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	s = h
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	f = G
	d = H
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	j = b
	x = f
	k = d
	l = e
l:
	aK = m.G1
	R = 0
	if base.B2i32(aK == R)|base.B2i32(s == R) != 0 {
		goto m
	}
	X = x
n:
	C = j
	q = X
	D = k
	E = l
a:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	Y = C
	Z = q
	aa = D
	ab = E
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	F = Y
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = an
	G = aq
	H = ao
	e = ap
	goto f
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	m.StepsLeft = c
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	s = ax
	goto h
i:
	I = 2
	f = I
	d = base.B2i32(b == I)
	goto j
k:
	if d != 0 {
		C = b
		q = f
		D = d
		E = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aA == 0 {
		Y = b
		Z = f
		aa = d
		ab = e
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aB & 8192
	if t != 0 {
		goto v
	}
	J = b + 36
w:
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if aD == -1 {
		C = b
		q = f
		D = d
		E = e
		goto a
	}
	u = b + 36
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	K = v << 2
	L = v
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t != 0 {
		goto y
	}
	N = u
z:
	g = K - 4
	w = L - 1
	if 0 < w {
		goto A
	}
B:
	if w <= 0 {
		goto C
	}
	if t != 0 {
		goto D
	}
	O = u
	P = u + v<<2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P+g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g+O)))
	j = aJ - Q
	x = g
	k = aI
	l = Q
	goto l
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b+44)))
	J = aC
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	N = aE
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(N+g)))
	if aF == -1 {
		K = g
		L = w
		goto x
	}
	goto B
C:
	m.StepsLeft = c
	return 2
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	O = aG
	P = aH
	goto E
m:
	aL = m.G1
	if aL == 2 {
		goto F
	}
	n = k
	z = l
	o = j
G:
	aT = m.G1
	if aT == 2 {
		goto H
	}
	A = 0
I:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(A == S) != 0 {
		goto J
	}
	p = o
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(A == 1) != 0 {
		goto L
	}
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		ad = j
		ae = x
		af = k
		ag = l
		ah = 0
		goto b
	}
	X = W
	goto n
F:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	n = aQ
	z = aR
	o = aS
	goto G
d:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	W = 0
	goto c
H:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	A = aZ
	goto I
J:
	m.StepsLeft = c - 1
	a1 = Fn9591(m, n, z, o)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		U = o
		V = 0
		goto d
	}
	p = a1
	goto K
L:
	m.StepsLeft = c - 1
	Fn9571(m, p, n)
	a = m.M
	c = m.StepsLeft
	T = 1
	a4 = m.G1
	if a4 == T {
		U = p
		V = T
		goto d
	}
	goto M
N:
	W = p
	goto c
o:
	m.StepsLeft = c
	return q
q:
	bi = *(*int32)(unsafe.Add(a, _consts[25]))
	F = bi
	goto r
s:
	m.StepsLeft = c - 1
	Fn5036(m, F, 25299985, 0)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bk = m.G1
	if bk == ac {
		ad = F
		ae = Z
		af = aa
		ag = ab
		ah = ac
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var e, h, i, z, N, O, A, P, B, a3, a4, a5, a6, a7, a8, a9 int32
	var j, ba, af, ag, bb, bc, bd, be, bf, ah, bg, bh, C, ai, bi, bj int32
	var bk, bl, bm, bn, bo, aj, bp, bq, Q, br, ak, bs, bt, al, bu, bv int32
	var bw, bx, by, bz, bA, am, bB, bC, bD, an, bE, f, bF, D, bG, ao int32
	var k, ap, l, aq, bH, ar, o, n, as, bI, bJ, R, bK, bL, bM, bN int32
	var bO, S, bP, bQ, bR, p, at, au, bS, bT, bU, bV, bW, bX, bY, av int32
	var bZ, aw, b0, E, F, b1, ax, T, b2, b3, g, b4, U, ay, b5, az int32
	var aA, b6, b7, b8, b9, ca, cb, V, cc, cd, ce, aB, aC, cf, aD, G int32
	var cg, ch, ci, aE, H, aF, aG, aH, aI, W, X, Y, Z, cj, I, ck int32
	var aa, cl, cm, cn, co, cp, J, cq, cr, cs, ct, K, ab, aJ, aK, cu int32
	var cv, cw, cx, cy, cz, cA, aL, cB, cC, cD, ac, ad, cE, aM, cF, cG int32
	var aN, cH, cI, cJ, cK, cL, cM, cN, L, cO, cP, cQ, aO, cR, ae, cS int32
	var cT, cU, cV, q, r, s, t, u, v, w, x, cW, cX, cY, cZ, c0 int32
	var c1, d, c2, c3, c4 int32
	_ = cT
	y = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	e = l0
	h = l1
	i = l2
	z = l3
	N = l4
	O = l5
	A = y
	P = y
	B = y
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	j = y
h:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(j == af) != 0 {
		goto i
	}
	f = P
j:
	bF = m.G1
	if bF != 0 {
		goto k
	}
	D = base.B2i32(i <= 0)
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	ao = A
n:
	k = z
	ap = D
	l = ao
	aq = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto p
	}
	o = ap
	n = aq
q:
	as = 1
	bI = m.G1
	if bI|n == 0 {
		G = o<<(uint(as)%32) | as
		goto r
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	aD = o
t:
	G = aD
r:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aG = k
	aH = G
	aI = l
x:
	W = aG
	X = aH
	Y = aI
	Z = n
y:
	cj = m.G1
	if cj != 0 {
		goto z
	}
	I = h - e
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	ae = e
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	cV = m.G1
	if cV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aU
	h = a2
	i = aV
	z = aW
	N = aX
	O = aY
	A = aZ
	P = a0
	B = a1
	goto f
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 36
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
	j = a9
	goto h
i:
	ag = 0
	bb = m.G1
	if bb == 2 {
		goto G
	}
	C = i
	ai = ag
H:
	bi = m.G1
	if bi == 2 {
		goto I
	}
	aj = ag
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	Q = ai
L:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(aj == ak) != 0 {
		goto M
	}
	al = C
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		q = e
		r = h
		s = z
		t = N
		u = A
		v = P
		w = B
		x = 0
		goto a
	}
	f = an
	goto j
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = bg
	ai = bh
	goto H
P:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	an = 0
	goto b
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	aj = bo
	goto J
K:
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = bq
	goto L
M:
	m.StepsLeft = b - 1
	bs = Fn3964(m, Q, C)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto P
	}
	al = bs
	goto N
O:
	an = al
	goto b
k:
	D = N
	goto l
m:
	if D != 0 {
		W = z
		X = D
		Y = A
		Z = B
		goto y
	}
	ao = 0
	goto n
p:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	o = ar
	n = base.B2i32(ar+1073741824 < 0)
	goto q
s:
	R = 0
	bK = m.G1
	if bK == 2 {
		goto Q
	}
	p = o
	at = R
	au = R
R:
	bS = m.G1
	if bS == 2 {
		goto S
	}
	av = R
T:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
	E = at
	F = au
V:
	b1 = m.G1
	ax = 0
	if base.B2i32(b1 == ax)|base.B2i32(av == ax) != 0 {
		goto W
	}
	g = E
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = 1
	cf = m.G1
	if cf == aC {
		q = e
		r = h
		s = k
		t = o
		u = l
		v = f
		w = n
		x = aC
		goto a
	}
	aD = aB
	goto t
Q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	p = bP
	at = bQ
	au = bR
	goto R
Z:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aB = 0
	goto c
S:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	av = bY
	goto T
U:
	aw = p >> 31
	b0 = *(*int32)(unsafe.Add(a, _consts[17]))
	E = b0
	F = aw ^ p - aw
	goto V
W:
	T = 1
	m.StepsLeft = b - 1
	b2 = Fn4174(m, E, T, T)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == T {
		goto Z
	}
	g = b2
	goto X
Y:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U&16384 != 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	az = U
	aA = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aA
	if p < 0 {
		goto ac
	}
ad:
	aB = g
	goto c
aa:
	ay = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	az = ay
	aA = F
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = az & -8193
	goto ad
u:
	m.StepsLeft = b - 1
	Fn3981(m, f, l, G)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = e
		r = h
		s = k
		t = G
		u = l
		v = f
		w = n
		x = 2
		goto a
	}
	goto v
w:
	aE = k + 4
	H = l + 1
	aF = base.B2i32(H != i)
	if H != i {
		k = aE
		ap = aF
		l = H
		aq = n
		goto o
	}
	aG = aE
	aH = aF
	aI = H
	goto x
z:
	I = h
	goto A
B:
	aa = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	K = e
	ab = I
	aJ = aa
	aK = aa
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	aL = aa
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	ac = aJ
	ad = aK
aj:
	cE = m.G1
	aM = 0
	if base.B2i32(cE == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = K
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		q = e
		r = I
		s = W
		t = X
		u = Y
		v = f
		w = Z
		x = 3
		goto a
	}
	ae = aO
	goto C
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cq
	ab = cr
	aJ = ct
	aK = cs
	goto af
an:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ac
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aO = 0
	goto d
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aL = cA
	goto ah
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cD = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	ac = cC
	ad = cD
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn9473(m, ac, K, ab, ad)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	aN = cF
	goto al
am:
	aO = aN
	goto d
D:
	m.StepsLeft = b - 1
	cT = Fn5990(m, O, ae, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		q = ae
		r = I
		s = W
		t = X
		u = Y
		v = f
		w = Z
		x = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 0
}
func Fn8868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ak, al, am, an, ao, i, ap, aq, ar, as, at, J, o, K, L int32
	var N, au, av, aw, ax, ay, az, aA, B, d, O, P, Q, aB, aC, f int32
	var c, g, aD, h, R, aE, aF, p, aG, S, aH, aI, j, aJ, C, T int32
	var aK, q, U, aL, D, aM, e, V, aN, W, r, E, aO, s, t, u int32
	var aP, F, aQ, aR, v, aS, X, Y, Z, G, w, H, I, aT, aa, x int32
	var ab, ac, aU, aV, ad, ae, y, z, A, k, aW, aX, af, ag, ah, ai int32
	var aj, aY, aZ, a0, a1, a2, a3, l, a4, a5, a6 int32
	n = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	J = l0
	o = l1
	K = n
	L = n
	N = n
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	B = n
g:
	d = J
	O = K
	P = L
	Q = N
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto i
	}
	f = O
	c = P
	g = Q
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
l:
	h = d
	R = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = m.G1
	if aE == 0 {
		goto n
	}
	p = R
o:
	aG = m.G1
	S = 0
	if base.B2i32(aG == S)|base.B2i32(B == S) != 0 {
		goto p
	}
	j = p
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	T = h
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	q = T
	U = j
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	e = q
	V = U
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	s = V
	t = c
	u = g
y:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(B == 1) != 0 {
		goto z
	}
	v = t
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	Y = s
	Z = v
C:
	G = e
	w = Y
	H = Z
	I = u
b:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	aa = G
	x = w
	ab = H
	ac = I
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	ae = ab
G:
	y = aa
	z = x
	A = ae
	k = ac
a:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = ap
	o = at
	K = aq
	L = ar
	N = as
	goto e
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aj
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ai
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto g
i:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 0
	c = aC - 5
	g = 8
	goto j
k:
	switch c {
	case 0:
		y = d
		z = f
		A = c
		k = g
		goto a
	case 1:
		e = d
		V = f
		goto w
	case 2:
		q = d
		U = f
		goto u
	case 3, 4:
	default:
		G = d
		w = f
		H = c
		I = g
		goto b
	}
	goto l
n:
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	p = aF
	goto o
p:
	m.StepsLeft = b - 1
	aH = Fn8868(m, p, o)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		af = h
		ag = p
		ah = c
		ai = g
		aj = 0
		goto c
	}
	j = aH
	goto q
r:
	if j != 0 {
		G = h
		w = j
		H = c
		I = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if C != 0 {
		h = C
		R = j
		goto m
	}
	T = C
	goto s
t:
	m.StepsLeft = b
	return 0
v:
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if base.I32_popcnt(D) != 1 {
		goto I
	}
	aM = base.B2i32(uint32(base.I32_ctz(D)-10) < 4)
	if uint32(base.I32_ctz(D)-10) < 4 {
		y = q
		z = aM
		A = c
		k = 8
		goto a
	}
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b
	return 0
x:
	W = 24
	r = e + 4
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E&128 == 0 {
		y = e
		z = r
		A = E
		k = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E | 8
	aO = *(*int32)(unsafe.Add(a, uint32(e+24)))
	s = r
	t = aO
	u = W
	goto y
z:
	F = 1
	m.StepsLeft = b - 1
	aQ = Fn8877(m, t, o, F)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == F {
		af = e
		ag = s
		ah = t
		ai = u
		aj = F
		goto c
	}
	v = aQ
	goto A
B:
	X = base.B2i32(v <= 0)
	if v <= 0 {
		aa = e
		x = s
		ab = X
		ac = u
		goto E
	}
	Y = -221
	Z = X
	goto C
D:
	m.StepsLeft = b
	return w
F:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = aV & -9
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	ae = ad
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(y+k)))
	d = aX
	O = z
	P = A
	Q = k
	goto h
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, au, l, h int32
	var c, E, F, G, v, av, aw, ax, ay, az, aA, aB, w, aC, aD, e int32
	var aE, aF, p, aG, q, aH, H, r, aI, x, i, I, J, K, L, y int32
	var N, O, P, z, Q, R, aJ, n, S, aK, aL, s, t, aM, T, aN int32
	var aO, j, aP, A, aQ, u, aR, U, aS, V, aT, B, aU, W, X, aV int32
	var Y, d, Z, aW, C, aX, aa, D, aY, aZ, a0, a1, a2, ab, ac, a3 int32
	var ad, ae, a4, af, ag, ah, ai, a5, a6, a7, a8, a9, ba, g, bb, bc int32
	var bd int32
	var o int64
	k = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	l = l0
	h = l1
	c = l2
	E = k
	F = k
	G = k
	v = k
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	w = k
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	e = E
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	s = F
	t = G
m:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(w == T) != 0 {
		goto n
	}
	j = s
o:
	aP = m.G1
	if aP != 0 {
		goto p
	}
	A = base.B2i32(0 <= j)
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	u = c
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	B = j
u:
	aU = m.G1
	if aU|B == 0 {
		ae = u
		goto v
	}
	W = u
	X = B
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	ab = W
	ac = X
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	ad = ab
B:
	ae = ad
v:
	a4 = m.G1
	if a4 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 28
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ao
	h = au
	c = ap
	E = aq
	F = ar
	G = as
	v = at
	goto g
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ai
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = aB
	goto i
j:
	m.StepsLeft = b - 1
	aD = Fn12690(m, 44)
	a = m.M
	b = m.StepsLeft
	e = aD
	goto k
l:
	if e == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = o
	*(*int64)(unsafe.Add(a, uint32(e+12))) = o
	*(*int64)(unsafe.Add(a, uint32(e+20))) = o
	*(*int64)(unsafe.Add(a, uint32(e+28))) = o
	*(*int64)(unsafe.Add(a, uint32(e+36))) = o
	if c&3 == 0 {
		i = c
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF == 0 {
		goto E
	}
	p = c + 1
	if p&3 == 0 {
		i = p
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aG == 0 {
		n = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		i = q
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH == 0 {
		n = q
		goto c
	}
	H = 3
	r = c + H
	if r&H == 0 {
		i = r
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI == 0 {
		n = r
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		n = x
		goto c
	}
	i = x
b:
	I = i - 5
	J = i - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	y = J + K
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = y
		goto F
	}
	P = L
	z = y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aJ != 0 {
		P = R
		z = z + Q
		goto G
	}
	n = R
c:
	S = n - c
H:
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	s = aL
	t = S + c
	goto m
D:
	ab = c
	ac = -5
	goto z
E:
	S = 0
	goto H
n:
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 27889888, c, t)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		af = c
		ag = s
		ah = v
		ai = 0
		goto d
	}
	j = aN
	goto o
p:
	A = v
	goto q
r:
	if A != 0 {
		u = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h+44))) = t
	*(*int32)(unsafe.Add(a, uint32(h+40))) = c
	W = c
	X = j
	goto w
t:
	U = 0
	m.StepsLeft = b - 1
	aS = Fn9020(m, e, j, U, U, h)
	a = m.M
	b = m.StepsLeft
	V = 1
	aT = m.G1
	if aT == V {
		af = u
		ag = j
		ah = A
		ai = V
		goto d
	}
	B = aS
	goto u
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y == 0 {
		goto e
	}
	d = Y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(Z-8) {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn8985(m, aX)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12692(m, d)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		d = aa
		goto I
	}
e:
	goto y
a:
	m.StepsLeft = b - 1
	Fn12692(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8985(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12692(m, a1)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8985(m, a0)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8985(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	D = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if D == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn12692(m, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, D)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	switch Z {
	case 0:
	case 1:
		goto O
	default:
		goto a
	case 4:
		goto L
	case 5:
		goto N
	case 6:
		goto M
	case 7:
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aW == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C == 0 {
		goto a
	}
	if C == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12692(m, C)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ad = ac
	goto B
C:
	m.StepsLeft = b
	return ae
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, k int32
	var l, n, o, K, x, p, q, aI, aJ, aK, aL, aM, aN, aO, y, aP int32
	var L, r, aQ, z, s, aR, N, aS, O, P, Q, R, S, T, f, g int32
	var t, U, V, aT, aU, W, aV, e, h, i, aW, X, aX, Y, Z, aY int32
	var aZ, u, a0, aa, ab, a1, ac, ad, ae, A, B, C, D, a2, v, E int32
	var F, G, H, I, a3, a4, af, ag, ah, ai, w, aj, ak, al, a5, J int32
	var a6, a7, am, an, a8, ao, ap, aq, ar, as, at, au, a9, ba, bb, bc int32
	var bd, be, d, bf, bg, bh int32
	j = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	k = l0
	l = l1
	n = l2
	o = l3
	K = j
	x = j
	p = j
	q = j
d:
	aI = m.G1
	if aI == 2 {
		goto e
	}
	y = j
f:
	aP = m.G1
	if aP == 0 {
		goto g
	}
	r = K
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	P = k
	Q = l
	R = r
	S = x
j:
	T = P
	f = Q
	g = R
	t = S
	U = p
	V = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = T
	h = U
	i = V
m:
	aW = m.G1
	X = 0
	if i&base.B2i32(aW == X) == X {
		goto n
	}
	ab = g
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	B = f
	C = ab
	D = t
q:
	a2 = m.G1
	if a2 == 0 {
		ah = e
		ai = B
		w = C
		aj = D
		ak = h
		al = i
		goto r
	}
	v = e
	E = B
	F = C
	G = D
	H = h
	I = i
a:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	ag = F
t:
	ah = v
	ai = E
	w = ag
	aj = G
	ak = H
	al = I
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(y == 1) != 0 {
		goto u
	}
	am = w
v:
	an = am
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aA
	l = aH
	n = aB
	o = aC
	K = aD
	x = aE
	p = aF
	q = aG
	goto d
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = au
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
	m.StepsLeft = b
	return 0
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	y = aO
	goto f
g:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	r = base.B2i32(l == L)
	goto h
i:
	if r != 0 {
		v = k
		E = l
		F = r
		G = x
		H = p
		I = q
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = base.B2i32(s <= 0)
	if s <= 0 {
		v = k
		E = z
		F = aR
		G = s
		H = p
		I = q
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aS = base.B2i32(1 < N)
	if 1 < N {
		goto y
	}
	O = 128
z:
	P = aS
	Q = z + 4
	R = O
	S = s
	goto j
y:
	O = 0
	goto z
l:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	W = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	e = aV
	h = W
	i = base.B2i32(uint32(W) < uint32(g))
	goto m
n:
	aX = m.G1
	Y = 0
	if base.B2i32(aX == Y)|base.B2i32(y == Y) != 0 {
		goto A
	}
	u = g
B:
	a0 = m.G1
	if u != 0 {
		goto C
	}
	aa = 1
D:
	if aa == 0 {
		an = u
		goto w
	}
	ab = u
	goto o
A:
	Z = 1
	m.StepsLeft = b - 1
	aY = Fn9022(m, n, o, g, h, Z)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == Z {
		ao = e
		ap = f
		aq = g
		ar = t
		as = h
		at = i
		au = 0
		goto b
	}
	u = aY
	goto B
C:
	aa = a0
	goto D
p:
	if e == -1 {
		goto E
	}
	ac = f + 8
	ad = 1
	ae = e + ad
	A = t - ad
	if A != 0 {
		T = e
		f = ac
		g = ae
		t = A
		U = h
		V = i
		goto k
	}
	B = ac
	C = ae
	D = A
	goto q
E:
	m.StepsLeft = b
	return 0
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if a4 <= 1 {
		goto F
	}
	af = 0
G:
	ag = af
	goto t
F:
	af = 128
	goto G
u:
	J = 1
	m.StepsLeft = b - 1
	a6 = Fn9022(m, n, o, w, -1, J)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == J {
		ao = ah
		ap = ai
		aq = w
		ar = aj
		as = ak
		at = al
		au = J
		goto b
	}
	am = a6
	goto v
x:
	m.StepsLeft = b
	return an
}
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, at, au, av, aw, ax, f, ay, az, aA, aB, aC, aD, g, d, c int32
	var o, U, p, aE, aF, aG, aH, aI, aJ, aK, k, aL, aM, V, aN, q int32
	var aO, r, aP, W, s, aQ, G, h, X, Y, Z, aa, H, ab, ac, ad int32
	var I, ae, af, aR, l, ag, ah, t, e, aS, ai, J, aT, aU, aV, aW int32
	var aX, u, aY, aZ, a0, a1, v, K, aj, ak, a2, a3, a4, a5, a6, a7 int32
	var a8, al, a9, ba, bb, L, N, bc, am, bd, be, an, bf, bg, bh, bi int32
	var bj, bk, bl, w, bm, bn, bo, ao, bp, i, bq, br, O, bs, bt, n int32
	var bu, ap, bv, bw, aq, bx, P, by, x, bz, bA, y, bB, ar, bC, bD int32
	var Q, bE, as, bF, R, S, bG, bH, bI, T, bJ, z, A, B, C, D int32
	var E, bK, bL, bM, bN, bO, bP, j, bQ, bR, bS int32
	F = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	g = l0
	d = l1
	c = l2
	o = l3
	U = F
	p = F
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	k = F
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	t = o
	e = U
k:
	aS = m.G1
	ai = 0
	if base.B2i32(aS == ai)|base.B2i32(k == ai) != 0 {
		goto l
	}
	i = t
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	O = c
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	n = O
q:
	bu = m.G1
	if n != 0 {
		goto r
	}
	ap = 1
s:
	if ap != 0 {
		goto t
	}
	x = n
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	y = p
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	Q = x
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	R = g
	S = d
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	bI = m.G1
	if bI == 0 {
		goto D
	}
	T = S
d:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ay
	d = aD
	c = az
	o = aA
	U = aB
	p = aC
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	m.StepsLeft = b
	return
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	k = aK
	goto i
j:
	aM = m.G0
	V = aM - 32
	m.G0 = V
	if o != 0 {
		goto G
	}
	if c&3 == 0 {
		h = c
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 0 {
		goto H
	}
	q = c + 1
	if q&3 == 0 {
		h = q
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO == 0 {
		l = q
		goto c
	}
	r = c + 2
	if r&3 == 0 {
		h = r
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		l = r
		goto c
	}
	W = 3
	s = c + W
	if s&W == 0 {
		h = s
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		l = s
		goto c
	}
	G = c + 4
	if G&3 != 0 {
		l = G
		goto c
	}
	h = G
b:
	X = h - 5
	Y = h - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	H = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = H
		goto I
	}
	ad = aa
	I = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aR != 0 {
		ad = af
		I = I + ae
		goto J
	}
	l = af
c:
	ag = l - c
K:
	ah = ag
L:
	t = ah
	e = V
	goto k
G:
	ah = o
	goto L
H:
	ag = 0
	goto K
l:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto M
	}
	v = c
	K = t
	aj = J
	ak = J
N:
	a2 = m.G1
	if a2 == 2 {
		goto O
	}
	al = J
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	L = aj
	N = ak
R:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(al == am) != 0 {
		goto S
	}
	an = v
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		z = g
		A = d
		B = c
		C = t
		D = p
		E = 0
		goto a
	}
	i = ao
	goto m
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aY
	K = aZ
	aj = a1
	ak = a0
	goto N
V:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ao = 0
	goto e
O:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	al = a8
	goto P
Q:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	bb = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	L = ba
	N = bb
	goto R
S:
	m.StepsLeft = b - 1
	bd = Fn9473(m, L, v, K, N)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto V
	}
	an = bd
	goto T
U:
	ao = an
	goto e
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.B2i32(br == 0)
	goto o
p:
	if O != 0 {
		T = d
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[66]))
	n = bt
	goto q
r:
	ap = bu
	goto s
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 1) != 0 {
		goto W
	}
	P = n
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	x = P
	goto u
W:
	m.StepsLeft = b - 1
	bw = Fn9946(m, 25222642, 7)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bx = m.G1
	if bx == aq {
		z = g
		A = d
		B = n
		C = i
		D = p
		E = aq
		goto a
	}
	P = bw
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[66])) = P
	goto Z
v:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bA
	y = e + 16
	goto w
x:
	ar = 1
	m.StepsLeft = b - 1
	bC = Fn10834(m, i, x, ar, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ar {
		z = g
		A = d
		B = x
		C = i
		D = y
		E = 2
		goto a
	}
	Q = bC
	goto y
z:
	if Q == 1 {
		T = d
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	bF = *(*int32)(unsafe.Add(a, _consts[56]))
	R = bF
	S = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25385944, e)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		z = R
		A = S
		B = Q
		C = i
		D = y
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	m.G0 = e + 32
	goto F
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, S, T, az, aA int32
	var aB, bt, bu, bv, bw, bx, by, bz, g, bA, bB, aC, aD, bC, h, bD int32
	var d, bE, bF, bG, bH, aE, bI, bJ, U, bK, aF, bL, V, bM, bN, aG int32
	var i, bO, bP, aH, bQ, bR, aI, aJ, W, bS, bT, D, c, X, n, bU int32
	var aK, bV, bW, o, p, Y, bX, aL, Z, bY, aM, E, bZ, b0, b1, b2 int32
	var b3, F, b4, b5, b6, b7, e, aN, aO, aP, b8, b9, ca, cb, cc, cd int32
	var ce, aQ, cf, cg, aa, aR, q, ch, ci, ab, G, ac, ad, cj, aS, ck int32
	var cl, H, cm, aT, cn, co, ae, cp, cq, cr, cs, ct, cu, I, cv, cw int32
	var cx, aU, cy, J, cz, cA, aV, cB, cC, r, s, aW, cD, cE, t, cF int32
	var aX, cG, cH, cI, af, cJ, K, cK, ag, cL, cM, cN, cO, cP, j, cQ int32
	var cR, cS, cT, cU, cV, ah, ai, aj, ak, aY, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, a0, c3, c4, a1, al, am, c5, u, a2, an, a3, c6, ao, a4 int32
	var a5, ap, c7, v, c8, a6, aq, ar, c9, a7, a8, da, db, a9, dc, dd int32
	var de, df, dg, dh, di, k, dj, dk, dl, ba, dm, L, dn, N, do, dp int32
	var dq, dr, ds, O, dt, du, dv, dw, as, bb, bc, bd, dx, dy, dz, dA int32
	var dB, dC, dD, be, dE, dF, at, w, dG, f, dH, dI, dJ, dK, dL, dM int32
	var bf, dN, dO, au, dP, bg, dQ, av, dR, P, aw, ax, ay, dS, bh, bi int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, d4, d5, x, y int32
	var z, A, B, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	R = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	S = l0
	T = l1
	az = l2
	aA = R
	aB = R
p:
	bt = m.G1
	if bt == 2 {
		goto q
	}
	g = R
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	c = az
	X = aA
	n = aB
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = S
	p = T
	Y = X
v:
	bX = m.G1
	if o != 0 {
		goto w
	}
	aL = 1
x:
	Z = 0
	bY = m.G1
	if base.B2i32(bY == Z)|base.B2i32(g == Z) != 0 {
		goto y
	}
	aM = Z
z:
	if aM != 0 {
		goto A
	}
	J = Y
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	r = o
	s = p
	aW = J
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	t = aW
J:
	cF = m.G1
	if t != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	K = t
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	L = c
P:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bo
	T = bs
	az = bp
	aA = bq
	aB = br
	goto p
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto r
s:
	bB = m.G0
	aC = 16
	aD = bB - aC
	m.G0 = aD
	bC = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(bC-aC)+12)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&2147418113 == 1717960705 {
		goto W
	}
	aE = d + 28
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aE) < uint32(bI+bJ<<2) {
		d = aE
		goto T
	}
d:
	aI = h + 68
X:
	aJ = 2
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == 0 {
		D = aJ
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if bS&126976 != 8192 {
		D = aJ
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	D = bT
g:
	c = D
	X = base.B2i32(D == 0)
	n = aD
	goto t
h:
	aI = i - 8
	goto X
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bO == i {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = 5
	if bP&aH != aH {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if bR&1 == 0 {
		goto h
	}
	goto d
W:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if aG == 0 {
		goto d
	}
	i = aG
	goto e
Y:
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bK&2 != 0 {
		i = U
		goto e
	}
	aF = U
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	V = bL & -4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM&2 == 0 {
		aF = V
		goto Z
	}
	i = V
	goto e
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF != 0 {
		goto Y
	}
	goto V
u:
	if X != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(aK&31 == 5)
	if aK&31 == 5 {
		r = S
		s = T
		aW = bV
		goto H
	}
i:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 25239912
	goto v
w:
	aL = bX
	goto x
y:
	aM = aL
	goto z
A:
	E = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	e = c
	aN = E
	aO = E
	aP = E
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	aQ = E
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	ab = e
	G = aN
	ac = aO
	ad = aP
af:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aQ == aS) != 0 {
		goto ag
	}
	H = G
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = o
		y = p
		z = c
		A = Y
		B = 0
		goto a
	}
	J = aU
	goto B
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e = b4
	aN = b5
	aO = b7
	aP = b6
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aU = 0
	goto j
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = ce
	goto ad
ae:
	cg = m.G0
	aa = cg - 16
	m.G0 = aa
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	q = e + 4
b:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	ci = Fn7578(m, ch)
	a = m.M
	b = m.StepsLeft
	ab = 0
	G = ci
	ac = aa + 15
	ad = aa
	goto af
k:
	switch e {
	case 0:
		q = 28506244
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if e&1 != 0 {
		goto am
	}
	aR = 28507740
an:
	q = aR
	goto b
al:
	q = 28506240
	goto b
ak:
	q = 28506236
	goto b
am:
	aR = 28506172
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn10559(m, G, ac, 4920)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aj
	}
	H = ck
	goto ah
ai:
	if H == 2 {
		ae = ab
		goto l
	}
	aT = H + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cn&32 == 0 {
		ae = aT
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = co
l:
	m.G0 = ad + 16
	aU = ae
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25355154, n)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		x = o
		y = p
		z = c
		A = J
		B = aV
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = *(*int32)(unsafe.Add(a, _consts[67]))
	t = cE
	goto J
K:
	aX = cF
	goto L
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	af = t
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	K = af
	goto N
ao:
	m.StepsLeft = b - 1
	cH = Fn9946(m, 25299344, 3)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = r
		y = s
		z = c
		A = t
		B = 2
		goto a
	}
	af = cH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[67])) = af
	goto ar
O:
	ag = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	ah = c
	ai = K
	aj = r
	ak = s
	aY = ag
	aZ = ag
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a0 = ag
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aq = aY
	ar = aZ
ax:
	c9 = m.G1
	a7 = 0
	if base.B2i32(c9 == a7)|base.B2i32(a0 == a7) != 0 {
		goto ay
	}
	a9 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dm = m.G1
	if dm == 1 {
		x = r
		y = s
		z = c
		A = K
		B = 3
		goto a
	}
	L = ba
	goto P
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = cQ
	ai = cV
	aj = cR
	ak = cS
	aY = cT
	aZ = cU
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	ba = 0
	goto m
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto av
aw:
	c4 = m.G0
	a1 = 16
	al = c4 - a1
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	c5 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c5+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = a2 & 2147418113
	if an == 858980353 {
		v = 0
		goto c
	}
	if an == 1145307137 {
		v = 0
		goto c
	}
	if a2&2 == 0 {
		goto aC
	}
	a5 = u
	ap = an
aD:
	if ap == 858980353 {
		v = 0
		goto c
	}
	if ap == 1145307137 {
		v = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	v = c7
c:
	*(*int32)(unsafe.Add(a, uint32(am+80))) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = c8 | 2048
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	aq = a6
	ar = al
	goto ax
aC:
	a3 = u
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = c6 & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&2 == 0 {
		a3 = ao
		goto aE
	}
	a5 = ao
	ap = a4 & 2147418113
	goto aD
ay:
	a8 = 0
	m.StepsLeft = b - 1
	da = Fn10867(m, ah, ai, aj, ak, a8)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	a9 = da
	goto az
aA:
	m.G0 = ar + 16
	ba = a9
	goto m
Q:
	N = 0
	do = m.G1
	if do == 2 {
		goto aF
	}
	as = L
	bb = N
	bc = N
	bd = N
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	be = N
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aw = bb
	ax = bc
	ay = bd
aK:
	dS = m.G1
	bh = 0
	if base.B2i32(dS == bh)|base.B2i32(be == bh) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
n:
	d4 = m.G1
	if d4 == 1 {
		x = r
		y = s
		z = L
		A = K
		B = 4
		goto a
	}
	goto R
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	as = dt
	bb = du
	bc = dw
	bd = dv
	goto aG
aO:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto n
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	be = dD
	goto aI
aJ:
	dF = m.G0
	at = dF - 16
	m.G0 = at
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH != 0 {
		goto aQ
	}
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK&2147418113 == 1717960705 {
		goto aS
	}
	bf = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(bf) < uint32(dN+dO<<2) {
		f = bf
		goto aP
	}
	P = 0
f:
	aw = P
	ax = w
	ay = at
	goto aK
aT:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dP&2 != 0 {
		P = au
		goto f
	}
	bg = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	av = dQ & -4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dR&2 == 0 {
		bg = av
		goto aU
	}
	P = av
	goto f
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dI != 0 {
		goto aT
	}
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	P = dM
	goto f
aL:
	bi = 0
	m.StepsLeft = b - 1
	Fn10875(m, ax, aw, bi, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = ay + 16
	goto n
S:
	m.G0 = n + 16
	m.StepsLeft = b
	return L
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, S, T, az, aA int32
	var aB, bt, bu, bv, bw, bx, by, bz, g, bA, bB, aC, aD, bC, h, bD int32
	var d, bE, bF, bG, bH, aE, bI, bJ, U, bK, aF, bL, V, bM, bN, aG int32
	var i, bO, bP, aH, bQ, bR, aI, aJ, W, bS, bT, D, c, X, n, bU int32
	var aK, bV, bW, o, p, Y, bX, aL, Z, bY, aM, E, bZ, b0, b1, b2 int32
	var b3, F, b4, b5, b6, b7, e, aN, aO, aP, b8, b9, ca, cb, cc, cd int32
	var ce, aQ, cf, cg, aa, aR, q, ch, ci, ab, G, ac, ad, cj, aS, ck int32
	var cl, H, cm, aT, cn, co, ae, cp, cq, cr, cs, ct, cu, I, cv, cw int32
	var cx, aU, cy, J, cz, cA, aV, cB, cC, r, s, aW, cD, cE, t, cF int32
	var aX, cG, cH, cI, af, cJ, K, cK, ag, cL, cM, cN, cO, cP, j, cQ int32
	var cR, cS, cT, cU, cV, ah, ai, aj, ak, aY, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, a0, c3, c4, a1, al, am, c5, u, a2, an, a3, c6, ao, a4 int32
	var a5, ap, c7, v, c8, a6, aq, ar, c9, a7, a8, da, db, a9, dc, dd int32
	var de, df, dg, dh, di, k, dj, dk, dl, ba, dm, L, dn, N, do, dp int32
	var dq, dr, ds, O, dt, du, dv, dw, as, bb, bc, bd, dx, dy, dz, dA int32
	var dB, dC, dD, be, dE, dF, at, w, dG, f, dH, dI, dJ, dK, dL, dM int32
	var bf, dN, dO, au, dP, bg, dQ, av, dR, P, aw, ax, ay, dS, bh, bi int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, d4, d5, x, y int32
	var z, A, B, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	R = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	S = l0
	T = l1
	az = l2
	aA = R
	aB = R
p:
	bt = m.G1
	if bt == 2 {
		goto q
	}
	g = R
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	c = az
	X = aA
	n = aB
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = S
	p = T
	Y = X
v:
	bX = m.G1
	if o != 0 {
		goto w
	}
	aL = 1
x:
	Z = 0
	bY = m.G1
	if base.B2i32(bY == Z)|base.B2i32(g == Z) != 0 {
		goto y
	}
	aM = Z
z:
	if aM != 0 {
		goto A
	}
	J = Y
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	r = o
	s = p
	aW = J
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	t = aW
J:
	cF = m.G1
	if t != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	K = t
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	L = c
P:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bo
	T = bs
	az = bp
	aA = bq
	aB = br
	goto p
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto r
s:
	bB = m.G0
	aC = 16
	aD = bB - aC
	m.G0 = aD
	bC = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(bC-aC)+12)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&2147418113 == 1717960705 {
		goto W
	}
	aE = d + 28
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aE) < uint32(bI+bJ<<2) {
		d = aE
		goto T
	}
d:
	aI = h + 68
X:
	aJ = 2
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == 0 {
		D = aJ
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if bS&126976 != 8192 {
		D = aJ
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	D = bT
g:
	c = D
	X = base.B2i32(D == 0)
	n = aD
	goto t
h:
	aI = i - 8
	goto X
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bO == i {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = 5
	if bP&aH != aH {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if bR&1 == 0 {
		goto h
	}
	goto d
W:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if aG == 0 {
		goto d
	}
	i = aG
	goto e
Y:
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bK&2 != 0 {
		i = U
		goto e
	}
	aF = U
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	V = bL & -4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM&2 == 0 {
		aF = V
		goto Z
	}
	i = V
	goto e
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF != 0 {
		goto Y
	}
	goto V
u:
	if X != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(aK&31 == 5)
	if aK&31 == 5 {
		r = S
		s = T
		aW = bV
		goto H
	}
i:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 25239912
	goto v
w:
	aL = bX
	goto x
y:
	aM = aL
	goto z
A:
	E = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	e = c
	aN = E
	aO = E
	aP = E
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	aQ = E
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	ab = e
	G = aN
	ac = aO
	ad = aP
af:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aQ == aS) != 0 {
		goto ag
	}
	H = G
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = o
		y = p
		z = c
		A = Y
		B = 0
		goto a
	}
	J = aU
	goto B
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e = b4
	aN = b5
	aO = b7
	aP = b6
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aU = 0
	goto j
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = ce
	goto ad
ae:
	cg = m.G0
	aa = cg - 16
	m.G0 = aa
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	q = e + 4
b:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	ci = Fn7578(m, ch)
	a = m.M
	b = m.StepsLeft
	ab = 0
	G = ci
	ac = aa + 15
	ad = aa
	goto af
k:
	switch e {
	case 0:
		q = 28506244
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if e&1 != 0 {
		goto am
	}
	aR = 28507740
an:
	q = aR
	goto b
al:
	q = 28506240
	goto b
ak:
	q = 28506236
	goto b
am:
	aR = 28506172
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn10559(m, G, ac, 4920)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aj
	}
	H = ck
	goto ah
ai:
	if H == 2 {
		ae = ab
		goto l
	}
	aT = H + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cn&32 == 0 {
		ae = aT
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = co
l:
	m.G0 = ad + 16
	aU = ae
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25355154, n)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		x = o
		y = p
		z = c
		A = J
		B = aV
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = *(*int32)(unsafe.Add(a, _consts[68]))
	t = cE
	goto J
K:
	aX = cF
	goto L
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	af = t
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	K = af
	goto N
ao:
	m.StepsLeft = b - 1
	cH = Fn9946(m, 25299343, 4)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = r
		y = s
		z = c
		A = t
		B = 2
		goto a
	}
	af = cH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[68])) = af
	goto ar
O:
	ag = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	ah = c
	ai = K
	aj = r
	ak = s
	aY = ag
	aZ = ag
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a0 = ag
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aq = aY
	ar = aZ
ax:
	c9 = m.G1
	a7 = 0
	if base.B2i32(c9 == a7)|base.B2i32(a0 == a7) != 0 {
		goto ay
	}
	a9 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dm = m.G1
	if dm == 1 {
		x = r
		y = s
		z = c
		A = K
		B = 3
		goto a
	}
	L = ba
	goto P
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = cQ
	ai = cV
	aj = cR
	ak = cS
	aY = cT
	aZ = cU
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	ba = 0
	goto m
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto av
aw:
	c4 = m.G0
	a1 = 16
	al = c4 - a1
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	c5 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c5+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = a2 & 2147418113
	if an == 858980353 {
		v = 0
		goto c
	}
	if an == 1145307137 {
		v = 0
		goto c
	}
	if a2&2 == 0 {
		goto aC
	}
	a5 = u
	ap = an
aD:
	if ap == 858980353 {
		v = 0
		goto c
	}
	if ap == 1145307137 {
		v = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	v = c7
c:
	*(*int32)(unsafe.Add(a, uint32(am+80))) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = c8 | 2048
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	aq = a6
	ar = al
	goto ax
aC:
	a3 = u
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = c6 & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&2 == 0 {
		a3 = ao
		goto aE
	}
	a5 = ao
	ap = a4 & 2147418113
	goto aD
ay:
	a8 = 0
	m.StepsLeft = b - 1
	da = Fn10867(m, ah, ai, aj, ak, a8)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	a9 = da
	goto az
aA:
	m.G0 = ar + 16
	ba = a9
	goto m
Q:
	N = 0
	do = m.G1
	if do == 2 {
		goto aF
	}
	as = L
	bb = N
	bc = N
	bd = N
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	be = N
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aw = bb
	ax = bc
	ay = bd
aK:
	dS = m.G1
	bh = 0
	if base.B2i32(dS == bh)|base.B2i32(be == bh) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
n:
	d4 = m.G1
	if d4 == 1 {
		x = r
		y = s
		z = L
		A = K
		B = 4
		goto a
	}
	goto R
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	as = dt
	bb = du
	bc = dw
	bd = dv
	goto aG
aO:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto n
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	be = dD
	goto aI
aJ:
	dF = m.G0
	at = dF - 16
	m.G0 = at
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH != 0 {
		goto aQ
	}
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK&2147418113 == 1717960705 {
		goto aS
	}
	bf = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(bf) < uint32(dN+dO<<2) {
		f = bf
		goto aP
	}
	P = 0
f:
	aw = P
	ax = w
	ay = at
	goto aK
aT:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dP&2 != 0 {
		P = au
		goto f
	}
	bg = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	av = dQ & -4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dR&2 == 0 {
		bg = av
		goto aU
	}
	P = av
	goto f
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dI != 0 {
		goto aT
	}
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	P = dM
	goto f
aL:
	bi = 0
	m.StepsLeft = b - 1
	Fn10875(m, ax, aw, bi, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = ay + 16
	goto n
S:
	m.G0 = n + 16
	m.StepsLeft = b
	return L
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, S, T, az, aA int32
	var aB, bt, bu, bv, bw, bx, by, bz, g, bA, bB, aC, aD, bC, h, bD int32
	var d, bE, bF, bG, bH, aE, bI, bJ, U, bK, aF, bL, V, bM, bN, aG int32
	var i, bO, bP, aH, bQ, bR, aI, aJ, W, bS, bT, D, c, X, n, bU int32
	var aK, bV, bW, o, p, Y, bX, aL, Z, bY, aM, E, bZ, b0, b1, b2 int32
	var b3, F, b4, b5, b6, b7, e, aN, aO, aP, b8, b9, ca, cb, cc, cd int32
	var ce, aQ, cf, cg, aa, aR, q, ch, ci, ab, G, ac, ad, cj, aS, ck int32
	var cl, H, cm, aT, cn, co, ae, cp, cq, cr, cs, ct, cu, I, cv, cw int32
	var cx, aU, cy, J, cz, cA, aV, cB, cC, r, s, aW, cD, cE, t, cF int32
	var aX, cG, cH, cI, af, cJ, K, cK, ag, cL, cM, cN, cO, cP, j, cQ int32
	var cR, cS, cT, cU, cV, ah, ai, aj, ak, aY, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, a0, c3, c4, a1, al, am, c5, u, a2, an, a3, c6, ao, a4 int32
	var a5, ap, c7, v, c8, a6, aq, ar, c9, a7, a8, da, db, a9, dc, dd int32
	var de, df, dg, dh, di, k, dj, dk, dl, ba, dm, L, dn, N, do, dp int32
	var dq, dr, ds, O, dt, du, dv, dw, as, bb, bc, bd, dx, dy, dz, dA int32
	var dB, dC, dD, be, dE, dF, at, w, dG, f, dH, dI, dJ, dK, dL, dM int32
	var bf, dN, dO, au, dP, bg, dQ, av, dR, P, aw, ax, ay, dS, bh, bi int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, d4, d5, x, y int32
	var z, A, B, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	R = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	S = l0
	T = l1
	az = l2
	aA = R
	aB = R
p:
	bt = m.G1
	if bt == 2 {
		goto q
	}
	g = R
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	c = az
	X = aA
	n = aB
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = S
	p = T
	Y = X
v:
	bX = m.G1
	if o != 0 {
		goto w
	}
	aL = 1
x:
	Z = 0
	bY = m.G1
	if base.B2i32(bY == Z)|base.B2i32(g == Z) != 0 {
		goto y
	}
	aM = Z
z:
	if aM != 0 {
		goto A
	}
	J = Y
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	r = o
	s = p
	aW = J
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	t = aW
J:
	cF = m.G1
	if t != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	K = t
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	L = c
P:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bo
	T = bs
	az = bp
	aA = bq
	aB = br
	goto p
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto r
s:
	bB = m.G0
	aC = 16
	aD = bB - aC
	m.G0 = aD
	bC = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(bC-aC)+12)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&2147418113 == 1717960705 {
		goto W
	}
	aE = d + 28
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aE) < uint32(bI+bJ<<2) {
		d = aE
		goto T
	}
d:
	aI = h + 68
X:
	aJ = 2
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == 0 {
		D = aJ
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if bS&126976 != 8192 {
		D = aJ
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	D = bT
g:
	c = D
	X = base.B2i32(D == 0)
	n = aD
	goto t
h:
	aI = i - 8
	goto X
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bO == i {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = 5
	if bP&aH != aH {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if bR&1 == 0 {
		goto h
	}
	goto d
W:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if aG == 0 {
		goto d
	}
	i = aG
	goto e
Y:
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bK&2 != 0 {
		i = U
		goto e
	}
	aF = U
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	V = bL & -4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM&2 == 0 {
		aF = V
		goto Z
	}
	i = V
	goto e
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF != 0 {
		goto Y
	}
	goto V
u:
	if X != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(aK&31 == 5)
	if aK&31 == 5 {
		r = S
		s = T
		aW = bV
		goto H
	}
i:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 25239912
	goto v
w:
	aL = bX
	goto x
y:
	aM = aL
	goto z
A:
	E = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	e = c
	aN = E
	aO = E
	aP = E
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	aQ = E
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	ab = e
	G = aN
	ac = aO
	ad = aP
af:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aQ == aS) != 0 {
		goto ag
	}
	H = G
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = o
		y = p
		z = c
		A = Y
		B = 0
		goto a
	}
	J = aU
	goto B
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e = b4
	aN = b5
	aO = b7
	aP = b6
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aU = 0
	goto j
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = ce
	goto ad
ae:
	cg = m.G0
	aa = cg - 16
	m.G0 = aa
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	q = e + 4
b:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	ci = Fn7578(m, ch)
	a = m.M
	b = m.StepsLeft
	ab = 0
	G = ci
	ac = aa + 15
	ad = aa
	goto af
k:
	switch e {
	case 0:
		q = 28506244
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if e&1 != 0 {
		goto am
	}
	aR = 28507740
an:
	q = aR
	goto b
al:
	q = 28506240
	goto b
ak:
	q = 28506236
	goto b
am:
	aR = 28506172
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn10559(m, G, ac, 4920)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aj
	}
	H = ck
	goto ah
ai:
	if H == 2 {
		ae = ab
		goto l
	}
	aT = H + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cn&32 == 0 {
		ae = aT
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = co
l:
	m.G0 = ad + 16
	aU = ae
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25355154, n)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		x = o
		y = p
		z = c
		A = J
		B = aV
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = *(*int32)(unsafe.Add(a, _consts[69]))
	t = cE
	goto J
K:
	aX = cF
	goto L
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	af = t
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	K = af
	goto N
ao:
	m.StepsLeft = b - 1
	cH = Fn9946(m, 25222608, 5)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = r
		y = s
		z = c
		A = t
		B = 2
		goto a
	}
	af = cH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[69])) = af
	goto ar
O:
	ag = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	ah = c
	ai = K
	aj = r
	ak = s
	aY = ag
	aZ = ag
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a0 = ag
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aq = aY
	ar = aZ
ax:
	c9 = m.G1
	a7 = 0
	if base.B2i32(c9 == a7)|base.B2i32(a0 == a7) != 0 {
		goto ay
	}
	a9 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dm = m.G1
	if dm == 1 {
		x = r
		y = s
		z = c
		A = K
		B = 3
		goto a
	}
	L = ba
	goto P
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = cQ
	ai = cV
	aj = cR
	ak = cS
	aY = cT
	aZ = cU
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	ba = 0
	goto m
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto av
aw:
	c4 = m.G0
	a1 = 16
	al = c4 - a1
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	c5 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c5+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = a2 & 2147418113
	if an == 858980353 {
		v = 0
		goto c
	}
	if an == 1145307137 {
		v = 0
		goto c
	}
	if a2&2 == 0 {
		goto aC
	}
	a5 = u
	ap = an
aD:
	if ap == 858980353 {
		v = 0
		goto c
	}
	if ap == 1145307137 {
		v = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	v = c7
c:
	*(*int32)(unsafe.Add(a, uint32(am+80))) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = c8 | 2048
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	aq = a6
	ar = al
	goto ax
aC:
	a3 = u
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = c6 & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&2 == 0 {
		a3 = ao
		goto aE
	}
	a5 = ao
	ap = a4 & 2147418113
	goto aD
ay:
	a8 = 0
	m.StepsLeft = b - 1
	da = Fn10867(m, ah, ai, aj, ak, a8)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	a9 = da
	goto az
aA:
	m.G0 = ar + 16
	ba = a9
	goto m
Q:
	N = 0
	do = m.G1
	if do == 2 {
		goto aF
	}
	as = L
	bb = N
	bc = N
	bd = N
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	be = N
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aw = bb
	ax = bc
	ay = bd
aK:
	dS = m.G1
	bh = 0
	if base.B2i32(dS == bh)|base.B2i32(be == bh) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
n:
	d4 = m.G1
	if d4 == 1 {
		x = r
		y = s
		z = L
		A = K
		B = 4
		goto a
	}
	goto R
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	as = dt
	bb = du
	bc = dw
	bd = dv
	goto aG
aO:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto n
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	be = dD
	goto aI
aJ:
	dF = m.G0
	at = dF - 16
	m.G0 = at
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH != 0 {
		goto aQ
	}
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK&2147418113 == 1717960705 {
		goto aS
	}
	bf = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(bf) < uint32(dN+dO<<2) {
		f = bf
		goto aP
	}
	P = 0
f:
	aw = P
	ax = w
	ay = at
	goto aK
aT:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dP&2 != 0 {
		P = au
		goto f
	}
	bg = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	av = dQ & -4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dR&2 == 0 {
		bg = av
		goto aU
	}
	P = av
	goto f
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dI != 0 {
		goto aT
	}
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	P = dM
	goto f
aL:
	bi = 0
	m.StepsLeft = b - 1
	Fn10875(m, ax, aw, bi, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = ay + 16
	goto n
S:
	m.G0 = n + 16
	m.StepsLeft = b
	return L
}
func Fn9235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, Y, Z, aa, ab, ac, o, ad, ae, af, ag, c, e, d, H, ah int32
	var ai, aj, ak, al, am, an, f, ao, ap, I, w, J, aq, ar, p, as int32
	var g, q, at, K, x, au, L, av, aw, ax, r, N, s, h, O, ay int32
	var az, i, aA, P, aB, aC, Q, y, R, S, T, U, V, aD, W, z int32
	var A, aE, aF, t, aG, aH, aI, X, B, C, aJ, aK, u, aL, aM, aN int32
	var D, E, F, aO, aP, aQ, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var v, aX, aY, aZ int32
	G = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	e = l1
	d = l2
	H = G
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	f = G
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	p = H
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	q = p
j:
	at = m.G1
	if q != 0 {
		goto k
	}
	K = 1
l:
	x = 0
	au = m.G1
	if base.B2i32(au == x)|base.B2i32(f == x) != 0 {
		goto m
	}
	L = x
n:
	if L != 0 {
		goto o
	}
p:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto q
	}
	r = base.B2i32(c <= 0)
r:
	if r != 0 {
		goto s
	}
	N = 1
t:
	if N != 0 {
		goto u
	}
	T = c
	U = e
	V = r
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	W = T
	z = U
	A = V
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	t = W
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	X = t
	B = z
	C = A
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	u = X
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	aN = m.G1
	if aN == 0 {
		goto I
	}
	D = u
	E = B
	F = C
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = ad
	e = ae
	d = af
	H = ag
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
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
	f = an
	goto f
g:
	ap = m.G0
	I = 16
	w = ap - I
	m.G0 = w
	m.StepsLeft = b - 1
	J = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	ar = Fn10780(m, aq)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + I
	p = ar
	goto h
i:
	if p != 0 {
		W = c
		z = e
		A = p
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33554432 <= uint32(g) {
		X = c
		B = e
		C = g
		goto D
	}
	if d == 0 {
		D = c
		E = e
		F = g
		goto b
	}
	if g&2048|d&3 != 0 {
		D = c
		E = e
		F = g
		goto b
	}
	q = base.B2i32(g&16415 != 16389)
	goto j
k:
	K = at
	goto l
m:
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		j = c
		k = e
		l = q
		n = 0
		goto a
	}
	goto p
q:
	r = q
	goto r
s:
	N = aw
	goto t
u:
	s = c
	h = e
	O = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto N
	}
	i = O
O:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
Q:
	aC = m.G1
	if aC == 0 {
		goto R
	}
	R = s
	S = h
S:
	T = R
	U = S
	V = i
	goto v
N:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	i = az
	goto O
P:
	m.StepsLeft = b - 1
	Fn9256(m, d, i)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		j = s
		k = h
		l = i
		n = P
		goto a
	}
	goto Q
R:
	Q = h + 4
	y = s - 1
	if y != 0 {
		s = y
		h = Q
		O = i
		goto M
	}
	R = y
	S = Q
	goto S
w:
	m.StepsLeft = b
	return d
y:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aF
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, t, 25287032, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		j = t
		k = z
		l = A
		n = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	u = aK
	goto F
G:
	m.StepsLeft = b - 1
	Fn5036(m, u, 25231235, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		j = u
		k = B
		l = C
		n = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = D
		k = E
		l = F
		n = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, c, X, Y int32
	var Z, q, I, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, J, aa, n int32
	var r, a8, ab, K, a9, ac, ad, ae, s, t, L, ba, af, N, bb, bc int32
	var bd, be, bf, i, bg, bh, bi, bj, bk, bl, O, u, v, w, ag, ah int32
	var bm, bn, bo, bp, bq, br, bs, P, bt, bu, Q, ai, bv, bw, bx, x int32
	var y, R, by, aj, ak, bz, bA, e, bB, bC, al, z, A, S, bD, am int32
	var an, ao, bE, ap, aq, ar, as, bF, at, bG, bH, au, av, aw, ax, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ, ay, bR, d, bS, az, T, bT int32
	var bU, aA, bV, o, bW, bX, bY, aB, aC, B, aD, aE, bZ, b0, b1, aF int32
	var U, b2, aG, b3, b4, b5, b6, b7, aH, b8, b9, f, C, ca, cb, cc int32
	var cd, ce, cf, cg, p, ch, V, ci, cj, aI, aJ, aK, W, ck, aL, cl int32
	var cm, cn, aM, co, cp, cq, cr, cs, ct, cu, D, cv, cw, cx, cy, cz int32
	var cA, aN, cB, cC, cD, cE, cF, cG, cH, E, F, G, H, cI, cJ, cK int32
	var cL, cM, cN, k, cO, cP, cQ int32
	_ = cn
	g = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	X = g
	Y = g
	Z = g
	q = g
	I = g
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	l = g
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	s = X
	t = Y
	L = Z
o:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(l == af) != 0 {
		goto p
	}
	d = s
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	T = t
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	o = q
u:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 127
	aC = int32(uint32(bY)>>22) & aB
	B = aC
	aD = base.B2i32(aC != aB)
w:
	if aD != 0 {
		goto x
	}
	aE = 1
y:
	if aE != 0 {
		goto z
	}
	U = B
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
	c = aT
	X = aY
	Y = aU
	Z = aV
	q = aW
	I = aX
	goto k
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = I
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	m.StepsLeft = b
	return 0
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto m
n:
	a7 = m.G0
	J = a7 - 16
	m.G0 = J
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	n = c + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto E
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if a8&8220 != 0 {
		goto F
	}
	ac = r
G:
	ad = ac
H:
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	s = ad
	t = ae
	L = J
	goto o
f:
	switch c {
	case 0:
		n = 28506244
		goto b
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if c&1 != 0 {
		goto K
	}
	aa = 28507740
L:
	n = aa
	goto b
J:
	n = 28506240
	goto b
I:
	n = 28506236
	goto b
K:
	aa = 28506172
	goto L
E:
	ad = 0
	goto H
F:
	ab = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a9&8220 != 0 {
		ab = K
		goto M
	}
	ac = K
	goto G
p:
	N = 0
	bb = m.G1
	if bb == 2 {
		goto N
	}
	O = t
	u = s
	v = 8197
	w = 24
	ag = N
	ah = N
O:
	bm = m.G1
	if bm == 2 {
		goto P
	}
	P = N
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	x = O
	y = ag
	R = ah
S:
	by = m.G1
	aj = 0
	if base.B2i32(by == aj)|base.B2i32(P == aj) != 0 {
		goto T
	}
	e = x
U:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if e&3 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z&31 != 26 {
		goto d
	}
	if z&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z & -131078
	an = z
	ao = al
W:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ap = an
	aq = ao
	ar = base.B2i32(bE&64 == 0)
X:
	if ar != 0 {
		goto Y
	}
	as = 1
Z:
	if as != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		E = s
		F = t
		G = q
		H = 0
		goto a
	}
	d = ay
	goto q
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = bg
	u = bl
	v = bh
	w = bi
	ag = bj
	ah = bk
	goto O
h:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ax
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	ay = 0
	goto g
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	P = bs
	goto Q
R:
	bu = m.G0
	Q = bu - 16
	m.G0 = Q
	ai = 12
	bv = *(*int32)(unsafe.Add(a, uint32(O+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+ai)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	x = bx
	y = Q
	R = Q + ai
	goto S
T:
	ak = 1
	m.StepsLeft = b - 1
	bz = Fn5599(m, x, u, v, ak, w, R)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ak {
		au = x
		av = v
		aw = w
		ax = 0
		goto h
	}
	e = bz
	goto U
V:
	ap = v
	aq = w
	ar = u
	goto X
d:
	A = int32(uint32(al-12) >> 2)
	S = 127
	bD = base.B2i32(uint32(A) < uint32(S))
	if uint32(A) < uint32(S) {
		goto ad
	}
	am = S
ae:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = am<<19 | 1610612736
	an = bD
	ao = A
	goto W
ad:
	am = A
	goto ae
Y:
	as = bB
	goto Z
aa:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
ag:
	goto ab
af:
	m.StepsLeft = b - 1
	Fn5600(m, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		au = e
		av = ap
		aw = aq
		ax = at
		goto h
	}
	goto ag
ac:
	m.G0 = y + 16
	ay = e
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	az = d + 12
	*(*int64)(unsafe.Add(a, uint32(az))) = 0
	T = az
	goto s
t:
	m.StepsLeft = b - 1
	bU = Fn9478(m, d, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bV = m.G1
	if bV == aA {
		E = d
		F = T
		G = q
		H = aA
		goto a
	}
	o = bU
	goto u
v:
	B = T
	aD = I
	goto w
x:
	aE = bW
	goto y
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 2) != 0 {
		goto ah
	}
	aF = B
ai:
	U = aF
	goto A
ah:
	m.StepsLeft = b - 1
	b0 = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		E = d
		F = B
		G = o
		H = 2
		goto a
	}
	aF = b0
	goto ai
B:
	aG = 0
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	f = o
	C = U
ak:
	ca = m.G1
	if ca == 2 {
		goto al
	}
	p = aG
am:
	ch = m.G1
	if ch != 0 {
		goto an
	}
	V = base.B2i32(f == 0)
ao:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto ap
	}
	if V != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI&2048 != 0 {
		goto e
	}
	aJ = base.B2i32(aI&16415 != 16389)
aq:
	if aJ != 0 {
		goto ar
	}
	aK = 1
as:
	W = 0
	ck = m.G1
	if base.B2i32(ck == W)|base.B2i32(p == W) != 0 {
		goto at
	}
	aL = W
au:
	if aL != 0 {
		goto av
	}
aw:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 1) != 0 {
		goto ax
	}
ay:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 2) != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto i
	}
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 3) != 0 {
		goto aB
	}
aC:
	cu = m.G1
	if cu == 0 {
		goto aD
	}
i:
	cE = m.G1
	if cE == 1 {
		E = d
		F = U
		G = o
		H = 3
		goto a
	}
	goto C
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = b8
	C = b9
	goto ak
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = D
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = f
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = C
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	goto i
al:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	p = cg
	goto am
an:
	V = aG
	goto ao
ap:
	aJ = V
	goto aq
ar:
	aK = ci
	goto as
at:
	aL = aK
	goto au
av:
	m.StepsLeft = b - 1
	Fn9517(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		D = 0
		goto c
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	cn = Fn4585(m, C)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		D = aM
		goto c
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4592(m, f, C)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		D = 2
		goto c
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5180(m, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		D = 3
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cG&3145728 | cH&-3145729
	m.G0 = L + 16
	m.StepsLeft = b
	return o
}
func Fn9534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, D, E, F, G, H, j, I, J, K, L, b, e, k, f, N int32
	var O, P, Q, R, S, T, p, U, q, r, s, c, g, t, V, W int32
	var X, Y, u, v, w, Z, x, aa, y, ab, ac, n, ad, ae, z, A int32
	var af, B, o, ag, ah, C, h, ai, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar int32
	i = 0
	D = m.G1
	if D == 2 {
		goto e
	}
	b = l0
	e = l1
	k = l3
	f = l4
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	p = i
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	c = i
	g = i
	t = i
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(p == y) != 0 {
		goto m
	}
	n = b
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	B = e
p:
	o = B
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	C = o
s:
	h = C
b:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = I
	e = J
	k = K
	f = L
	goto f
u:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = d
	return 0
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	p = T
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s
	g = q
	t = base.B2i32(s&2048 == r)
	goto j
k:
	if t != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if W != X {
		goto a
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	if c&31 != 26 {
		goto c
	}
	if c&127002 != 53274 {
		goto v
	}
c:
	if c&8192 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Y&67633150 == 0 {
		goto d
	}
a:
	if uint32(g) <= uint32(l2) {
		goto w
	}
	goto l
d:
	u = 12288
	if c&u == u {
		goto a
	}
	v = b + 16
	if c&8192 != 0 {
		o = v
		goto q
	}
	h = v
	goto b
v:
	if c&8192 == 0 {
		goto a
	}
	goto d
w:
	w = b + 16
	if c&8192 != 0 {
		goto x
	}
	x = w
y:
	if g == 0 {
		h = e
		goto b
	}
	if g == 0 {
		h = e
		goto b
	}
	base.MemoryCopy(m, e, x, g)
	m.StepsLeft = d
	return e
x:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z
	goto y
m:
	m.StepsLeft = d - 1
	ab = Fn9531(m, b)
	a = m.M
	d = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto u
	}
	n = ab
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	ae = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 16
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if af&32 == 0 {
		h = A
		goto b
	}
	B = A
	goto p
r:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ah
	goto s
t:
	m.StepsLeft = d
	return h
}
func Fn9644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, c, e int32
	var y, z, p, A, q, aj, ak, al, am, an, ao, ap, r, aq, ar, B int32
	var as, C, D, s, n, k, at, E, t, au, F, av, aw, o, ax, G int32
	var H, I, ay, az, u, aA, J, K, aB, L, aC, h, i, l, N, aD int32
	var aE, v, aF, aG, aH, w, x, aI, aJ, O, aK, P, aL, aM, aN, Q int32
	var j, aO, R, S, T, U, V, W, aP, aQ, aR, aS, aT, aU, f, aV int32
	var aW, aX int32
	g = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	c = l0
	e = l1
	y = g
	z = g
	p = g
	A = g
	q = g
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	r = g
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	s = y
	n = z
	k = A
k:
	at = m.G1
	if n != 0 {
		goto l
	}
	E = 1
m:
	t = 0
	au = m.G1
	if base.B2i32(au == t)|base.B2i32(r == t) != 0 {
		goto n
	}
	F = t
o:
	if F != 0 {
		goto p
	}
	o = s
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	h = c
	i = o
	l = n
	N = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	v = N
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	w = v
	x = q
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	P = i
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
b:
	aN = m.G1
	if aN != 0 {
		goto A
	}
	Q = 0
B:
	j = Q
a:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 28
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ac
	e = ai
	y = ad
	z = ae
	p = af
	A = ag
	q = ah
	goto g
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = W
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 28
	m.StepsLeft = b
	return 0
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto i
j:
	ar = m.G0
	B = ar - 16
	m.G0 = B
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	C = 127
	D = int32(uint32(as)>>22) & C
	s = D
	n = base.B2i32(D != C)
	k = B
	goto k
l:
	E = at
	goto m
n:
	F = E
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		R = c
		S = s
		T = n
		U = p
		V = q
		W = 0
		goto c
	}
	o = av
	goto q
r:
	G = c + 16
	H = 0
	if o < H {
		u = H
		goto d
	}
	I = o & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	if ay <= I {
		u = 0
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[11])))
	u = az
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = 0
	K = base.B2i32(aA&32 == J)
	if K == J {
		goto D
	}
	L = G
E:
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = aC
	i = u
	l = L
	N = K
	goto s
D:
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	L = aB
	goto E
t:
	if h != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(i+12)))
		v = base.B2i32(aE != 1)
		goto u
	}
	j = 3
	goto a
v:
	if v != 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	if aG&1 != 0 {
		goto e
	}
	if h != 1 {
		j = e
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aH == 32 {
		goto b
	}
	j = e
	goto a
e:
	w = h + l
	x = k + 12
	goto w
x:
	m.StepsLeft = b - 1
	aJ = Fn4606(m, l, w, x, i)
	a = m.M
	b = m.StepsLeft
	O = 1
	aK = m.G1
	if aK == O {
		R = h
		S = i
		T = l
		U = w
		V = x
		W = O
		goto c
	}
	P = aJ
	goto y
z:
	if P != 32 {
		j = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aM != h {
		j = e
		goto a
	}
	goto b
A:
	Q = e
	goto B
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
}
func Fn10548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, z, A, ag, ah, B, C, D, E, ai, aj, F int64
	var G, H, I, J, c, K, d, L, l, N, n, o, ak, O, i, j int32
	var p, P, Q, al, am, R, q, r, an, S, T, e, f, g, U, V int32
	var W, s, t, X, Y, k, u, Z, aa, ab, ac, ao, ad, v, w, ap int32
	var ae, af, x, h int32
	y = 0
	G = 16
	H = *(*int32)(unsafe.Add(b, uint32(l0+G)))
	I = *(*int32)(unsafe.Add(b, uint32(l1+G)))
	if H < I {
		h = 0
		goto a
	}
	J = 20
	c = l0 + J
	K = 1
	d = I - K
	L = d << 2
	l = c + L
	N = *(*int32)(unsafe.Add(b, uint32(l)))
	n = l1 + J
	o = n + L
	ak = *(*int32)(unsafe.Add(b, uint32(o)))
	O = ak + K
	i = base.I32_div_u_s(N, O)
	if uint32(N) < uint32(O) {
		f = H
		g = d
		goto b
	}
	j = c
	p = n
	z = y
	A = y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int64(*(*uint32)(unsafe.Add(b, uint32(j))))
	ah = int64(*(*uint32)(unsafe.Add(b, uint32(p))))
	B = ah*base.I64_extend_i32_u(i) + A
	C = ag - (z + B&4294967295)
	*(*uint32)(unsafe.Add(b, uint32(j))) = uint32(C)
	P = 4
	D = 32
	Q = p + P
	if uint32(Q) <= uint32(o) {
		j = j + P
		p = Q
		z = int64(uint64(C)>>(uint(D)%64)) & 1
		A = int64(uint64(B) >> (uint(D) % 64))
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(l)))
	if al != 0 {
		goto g
	}
	R = l - 4
	if uint32(R) <= uint32(c) {
		goto h
	}
	q = d
	r = R
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(r)))
	if an != 0 {
		e = q
		goto c
	}
	S = q - 1
	T = r - 4
	if uint32(c) < uint32(T) {
		q = S
		r = T
		goto i
	}
	e = S
c:
	*(*int32)(unsafe.Add(b, uint32(l0+16))) = e
	f = e
	g = e
b:
	U = *(*int32)(unsafe.Add(b, uint32(l1+16)))
	if U == f {
		goto j
	}
	if f-U < 0 {
		h = i
		goto a
	}
d:
	k = c
	E = 0
	u = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int64(*(*uint32)(unsafe.Add(b, uint32(k))))
	aj = int64(*(*uint32)(unsafe.Add(b, uint32(u))))
	F = ai - (E + aj)
	*(*uint32)(unsafe.Add(b, uint32(k))) = uint32(F)
	Z = 4
	aa = u + Z
	if uint32(aa) <= uint32(o) {
		k = k + Z
		E = int64(uint64(F)>>32) & 1
		u = aa
		goto k
	}
	ab = i + 1
	ac = c + g<<2
	ao = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ao != 0 {
		h = ab
		goto a
	}
	ad = ac - 4
	if uint32(ad) <= uint32(c) {
		x = g
		goto e
	}
	v = ad
	w = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(v)))
	if ap != 0 {
		x = w
		goto e
	}
	ae = w - 1
	af = v - 4
	if uint32(c) < uint32(af) {
		v = af
		w = ae
		goto l
	}
	x = ae
e:
	*(*int32)(unsafe.Add(b, uint32(l0+16))) = x
	h = ab
a:
	m.StepsLeft = a
	return h
g:
	am = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	f = am
	g = d
	goto b
h:
	e = d
	goto c
j:
	V = f << 2
	W = c + V
	s = l1 + V + 16
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = W - 4
	X = *(*int32)(unsafe.Add(b, uint32(t)))
	Y = *(*int32)(unsafe.Add(b, uint32(s)))
	if X != Y {
		goto n
	}
	if uint32(c) < uint32(t) {
		W = t
		s = s - 4
		goto m
	}
	goto d
n:
	if uint32(Y) <= uint32(X) {
		goto d
	}
	h = i
	goto a
}
func Fn10619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, v, g, T, w int32
	var U, aT, aU, aV, aW, aX, aY, aZ, x, a0, V, W, a1, X, a2, Y int32
	var a3, p, q, j, a4, Z, y, a5, a6, a7, a8, a9, z, ba, bb, bc int32
	var c, aa, ab, bd, be, bf, bg, bh, bi, bj, ac, bk, bl, ad, A, h int32
	var bm, bn, B, bo, C, ae, bp, bq, D, af, ag, br, bs, E, ah, bt int32
	var bu, ai, r, aj, F, bv, ak, bw, bx, G, by, k, bz, al, H, bA int32
	var bB, bC, bD, bE, bF, bG, I, bH, bI, bJ, am, bK, f, bL, bM, an int32
	var e, J, bN, bO, ao, ap, l, d, s, bP, aq, bQ, ar, bR, K, bS int32
	var as, at, au, av, bT, t, aw, bU, L, ax, ay, bV, az, N, aA, bW int32
	var bX, bY, bZ, b0, aB, b1, u, b2, O, b3, P, Q, b4, aC, b5, b6 int32
	var R, b7, aD, S, b8, aE, aF, aG, aH, aI, b9, ca, cb, cc, cd, ce int32
	var n, cf, cg, ch int32
	o = 0
	aJ = m.G1
	if aJ == 2 {
		goto m
	}
	v = l0
	g = l1
	T = o
	w = o
	U = o
n:
	aT = m.G1
	if aT == 2 {
		goto o
	}
	x = o
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	p = v
	q = T
	j = U
r:
	a4 = m.G1
	Z = 0
	if base.B2i32(a4 == Z)|base.B2i32(x == Z) != 0 {
		goto s
	}
	f = w
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	e = p
	J = q
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	d = e
	s = J
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	P = g
	Q = s
z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	R = Q
d:
	b7 = m.G1
	if b7 != 0 {
		goto D
	}
	aD = d
E:
	S = aD
e:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = aO
	g = aP
	T = aQ
	w = aS
	U = aR
	goto n
f:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aI
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return 0
o:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = aZ
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V != 0 {
		goto G
	}
	W = 0
H:
	a1 = *(*int32)(unsafe.Add(a, _consts[71]))
	X = a1 + v&524287*20
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	Y = (a2 - 1) & 255 << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	p = a3
	q = Y
	j = W + Y
	goto r
G:
	W = V + 12
	goto H
s:
	y = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	c = p
	aa = y
	ab = y
J:
	bd = m.G1
	if bd == 2 {
		goto K
	}
	ac = y
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	A = aa
	h = ab
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	B = A
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	F = B
R:
	bv = m.G1
	ak = 0
	if base.B2i32(bv == ak)|base.B2i32(ac == ak) != 0 {
		goto S
	}
	G = c
T:
	by = m.G1
	if by == 0 {
		H = G
		goto g
	}
	k = G
a:
	bz = m.G1
	if bz != 0 {
		goto U
	}
	al = k<<4 | 15
V:
	H = al
g:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bK = m.G1
	if bK == 1 {
		aE = p
		aF = g
		aG = q
		aH = w
		aI = 0
		goto f
	}
	f = am
	goto t
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = ba
	aa = bc
	ab = bb
	goto J
X:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	am = 0
	goto h
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ac = bj
	goto L
M:
	bl = m.G0
	ad = bl - 16
	m.G0 = ad
	A = base.B2i32(uint32(c) < 175)
	h = ad
	goto N
O:
	if A != 0 {
		H = c
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[60]))
	B = base.B2i32(uint32(bn) <= uint32(c))
	goto P
Q:
	if B != 0 {
		k = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	ae = C + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if bp&1 == 0 {
		goto Y
	}
	D = ae
Z:
	af = 0
	ag = int32(uint32(c) >> 9)
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(br) <= uint32(ag) {
		r = af
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = *(*int32)(unsafe.Add(a, uint32(bs+ag<<2)))
	if E == 0 {
		r = af
		goto i
	}
	ah = E + 20
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if bt&1 != 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bu
ab:
	r = ai + c&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	if r == 0 {
		k = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == 0 {
		k = c
		goto a
	}
	F = aj
	goto R
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	D = bq
	goto Z
aa:
	ai = ah
	goto ab
S:
	m.StepsLeft = b - 1
	bw = Fn9936(m, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto X
	}
	G = bw
	goto T
U:
	al = k
	goto V
W:
	m.G0 = h + 16
	am = H
	goto h
u:
	bM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	an = *(*int32)(unsafe.Add(a, uint32(q+bM)))
	e = an
	J = base.B2i32(an == 0)
	goto v
w:
	if J != 0 {
		l = e
		goto b
	}
	if e&3 != 0 {
		l = e
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bO&1 != 0 {
		l = e
		goto b
	}
	ao = 18
	if f == 0 {
		S = ao
		goto e
	}
	if base.B2i32(f&14 == 2)&base.B2i32(174 < uint32(f)) != 0 {
		S = ao
		goto e
	}
	if base.B2i32(f&14 == 12)&base.B2i32(174 < uint32(f)) != 0 {
		goto ac
	}
	ap = e
ad:
	l = ap
b:
	d = l
	s = base.B2i32(l == 0)
	goto x
ac:
	ap = 18
	goto ad
y:
	if s != 0 {
		R = s
		goto d
	}
	aq = d & 3
	if aq != 0 {
		R = aq
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ar = bQ & 1
	if ar != 0 {
		O = ar
		goto c
	}
	bR = m.G0
	K = bR - 16
	m.G0 = K
	bS = *(*int32)(unsafe.Add(a, _consts[37]))
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if as != 0 {
		t = as
		goto j
	}
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if av == au {
		t = au
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(av+12)))
	t = bT
j:
	aw = *(*int32)(unsafe.Add(a, uint32(bS+44)))
	m.G0 = K + 16
	bU = base.B2i32(base.B2i32(aw == t) == 0)
	if base.B2i32(aw == t) == 0 {
		O = bU
		goto c
	}
	L = 0
	ax = *(*int32)(unsafe.Add(a, _consts[37]))
	ay = ax + 584
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bV == L {
		u = L
		goto k
	}
	az = 0
	N = az
	aA = az
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if bW == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ax+580)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+N)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+36)))
	if bY == b0 {
		goto l
	}
	aB = aA + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(aB) < uint32(b1) {
		N = N + 12
		aA = aB
		goto ae
	}
	u = L
k:
	b2 = base.B2i32(u == 0)
	if u == 0 {
		O = b2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	m.StepsLeft = b
	return 0
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	P = b3
	Q = O
	goto z
af:
	u = 1
	goto k
l:
	goto af
A:
	m.StepsLeft = b - 1
	Fn5606(m, P, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b5 = m.G1
	if b5 == aC {
		aE = d
		aF = P
		aG = Q
		aH = f
		aI = aC
		goto f
	}
	goto B
C:
	m.StepsLeft = b
	return 0
D:
	aD = R
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	m.StepsLeft = b
	return 0
}
func Fn10813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aP, aQ, aR, aS, aT, h, aU, aV, aW, aX, aY, aZ, d, L, l int32
	var z, n, ai, a0, a1, a2, a3, a4, a5, a6, i, a7, N, a8, O, A int32
	var a9, aj, ba, ak, bb, P, bc, al, g, o, bd, am, be, bf, B, bg int32
	var an, bh, bi, e, p, q, C, bj, f, bk, bl, bm, bn, Q, R, ao int32
	var ap, aq, bo, ar, as, bp, S, at, au, bq, br, av, aw, r, T, bs int32
	var ax, ay, bt, bu, j, bv, az, bw, bx, by, bz, aA, bA, U, V, bB int32
	var aB, bC, bD, bE, bF, bG, aC, bH, bI, W, D, bJ, bK, bL, bM, bN int32
	var bO, bP, aD, bQ, bR, aE, bS, aF, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var aG, b1, b2, b3, b4, b5, E, F, b6, b7, b8, X, b9, Y, ca, cb int32
	var cc, cd, ce, s, cf, cg, ch, ci, cj, c, Z, aa, aH, aI, ck, cl int32
	var cm, cn, co, cp, cq, G, cr, cs, aJ, t, H, ct, ab, I, cu, aK int32
	var ac, cv, aL, cw, cx, J, cy, cz, aM, cA, aN, cB, u, K, cC, cD int32
	var cE, ad, ae, af, cF, cG, cH, cI, cJ, cK, v, cL, cM, cN, cO, w int32
	var x, y, cP, cQ, cR, cS, cT, cU, k, cV, cW, cX int32
	var cY, cZ, ag, aO int64
	ah = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	d = l0
	L = l1
	l = l2
	z = l3
	n = l4
	ai = ah
k:
	a0 = m.G1
	if a0 == 2 {
		goto l
	}
	i = ah
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	q = L
	C = ai
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	T = C
q:
	bs = m.G1
	ax = 0
	if base.B2i32(bs == ax)|base.B2i32(i == ax) != 0 {
		goto r
	}
	j = T
s:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	aA = d
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	U = aA
	V = j
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	E = U
	F = V
d:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	X = E
D:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aU
	L = aZ
	l = aV
	z = aW
	n = aX
	ai = aY
	goto k
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = y
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	m.StepsLeft = b
	return
l:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(L+16)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a8&2 == 0 {
		goto G
	}
	al = N
H:
	g = 0
	o = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if o == g {
		e = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	switch int32(uint32(bd)>>12)&31 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		e = g
	case 5:
		goto K
	}
a:
	p = e
e:
	q = p
	C = base.B2i32(p == 0)
	goto o
G:
	O = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(O-8)))
	if A == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	switch int32(uint32(a9)>>12)&31 - 1 {
	case 0:
		e = A
		goto a
	default:
	case 5:
		goto M
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(O-4)))
	P = bb & -4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bc&2 == 0 {
		O = P
		goto L
	}
	al = P
	goto H
M:
	aj = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ba&15 != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if ak != 0 {
		e = ak
		goto a
	}
	goto f
J:
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if B == 0 {
		e = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	switch int32(uint32(bg)>>12)&31 - 1 {
	case 0:
		goto N
	default:
		e = g
		goto a
	case 5:
		goto O
	}
I:
	p = o
	goto e
K:
	am = *(*int32)(unsafe.Add(a, uint32(o+8)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if be&15 != 0 {
		e = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(am+12)))
	p = bf
	goto e
N:
	e = B
	goto a
O:
	an = *(*int32)(unsafe.Add(a, uint32(B+8)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bh&15 != 0 {
		e = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	p = bi
	goto e
p:
	if C != 0 {
		U = d
		V = C
		goto y
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		r = f
		goto c
	}
	cY = *(*int64)(unsafe.Add(a, uint32(f+8)))
	cZ = *(*int64)(unsafe.Add(a, _consts[73]))
	if cY != cZ {
		r = f
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bk != q {
		r = f
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ag = *(*int64)(unsafe.Add(a, uint32(bl+80)))
	if ag == 0 {
		goto P
	}
	bp = m.G0
	S = bp - 16
	m.G0 = S
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	if at == 0 {
		goto Q
	}
	av = at
R:
	aO = *(*int64)(unsafe.Add(a, uint32(av+8)))
	m.G0 = S + 16
	aw = base.B2i32(ag == aO)
	if ag == aO {
		E = d
		F = aw
		goto d
	}
	r = aw
c:
	T = r
	goto q
P:
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	if bm != 0 {
		E = d
		F = f
		goto d
	}
	bn = m.G0
	Q = 16
	R = bn - Q
	m.G0 = R
	m.StepsLeft = b - 1
	ao = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(ap+Q)))
	ar = *(*int32)(unsafe.Add(a, uint32(bo+32)))
	m.G0 = R + Q
	as = base.B2i32(base.B2i32(ar == aq) == 0)
	if base.B2i32(ar == aq) == 0 {
		r = as
		goto c
	}
	E = d
	F = as
	goto d
Q:
	m.StepsLeft = b - 1
	au = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = au
	bq = *(*int32)(unsafe.Add(a, uint32(au+28)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	av = br
	goto R
r:
	ay = 1
	m.StepsLeft = b - 1
	bt = Fn10811(m, q, ay)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == ay {
		w = d
		x = T
		y = 0
		goto b
	}
	j = bt
	goto s
t:
	m.StepsLeft = b - 1
	Fn10743(m, j, l, z)
	a = m.M
	b = m.StepsLeft
	az = 1
	bw = m.G1
	if bw == az {
		w = d
		x = j
		y = az
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	by = Fn10812(m, d, j, l, q, n)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		w = d
		x = j
		y = 2
		goto b
	}
	aA = by
	goto w
x:
	m.StepsLeft = b
	return
z:
	aB = 0
	bC = m.G1
	if bC == 2 {
		goto S
	}
	W = 25272373
	D = aB
T:
	bJ = m.G1
	if bJ == 2 {
		goto U
	}
	aD = aB
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
X:
	bS = m.G1
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(aD == aF) != 0 {
		goto Y
	}
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
ab:
	b4 = m.G1
	if b4 == 1 {
		w = U
		x = V
		y = 3
		goto b
	}
	goto A
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	W = bH
	D = bI
	goto T
ac:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = D
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	goto ab
U:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aD = bP
	goto V
W:
	bR = m.G0
	aE = bR - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = D
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5064(m, W, D)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+20)))
	X = b8
	goto D
E:
	Y = 0
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	c = X
	Z = l
	aa = z
	aH = Y
	aI = Y
ae:
	ck = m.G1
	if ck == 2 {
		goto af
	}
	G = Y
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	t = aH
	H = aI
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	I = t
ak:
	cu = m.G1
	if I != 0 {
		goto al
	}
	aK = 1
am:
	ac = 0
	cv = m.G1
	if base.B2i32(cv == ac)|base.B2i32(G == ac) != 0 {
		goto an
	}
	aL = ac
ao:
	if aL != 0 {
		goto ap
	}
aq:
	cx = m.G1
	if cx != 0 {
		goto ar
	}
	J = H + 15
as:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(G == 1) != 0 {
		goto at
	}
	aN = c
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	u = aN
	K = J
g:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(G == 2) != 0 {
		goto aw
	}
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cO = m.G1
	if cO == 1 {
		w = X
		x = F
		y = 4
		goto b
	}
	goto F
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cf
	Z = cj
	aa = cg
	aH = ch
	aI = ci
	goto ae
h:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = af
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = H
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	goto i
af:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	G = cq
	goto ag
ah:
	cs = m.G0
	aJ = cs - 16
	m.G0 = aJ
	t = base.B2i32(c == 0)
	H = aJ
	goto ai
aj:
	if t != 0 {
		u = c
		K = t
		goto g
	}
	if c&3 != 0 {
		u = c
		K = t
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&2048 != 0 {
		u = c
		K = ab
		goto g
	}
	I = base.B2i32(ab&16415 != 16389)
	goto ak
al:
	aK = cu
	goto am
an:
	aL = aK
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		ad = c
		ae = I
		af = 0
		goto h
	}
	goto aq
ar:
	J = I
	goto as
at:
	m.StepsLeft = b - 1
	cz = Fn10663(m, c, Z, aa, J)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cA = m.G1
	if cA == aM {
		ad = c
		ae = J
		af = aM
		goto h
	}
	aN = cz
	goto au
av:
	m.G0 = H + 16
	goto i
aw:
	m.StepsLeft = b - 1
	Fn5180(m, u)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ad = u
		ae = K
		af = 2
		goto h
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, c, r, s int32
	var H, I, J, as, at, au, av, aw, ax, ay, y, az, K, L, N, O int32
	var f, d, g, aA, P, aB, z, Q, h, t, i, aC, aD, R, S, aE int32
	var q, u, v, w, aF, T, U, aG, aH, A, aI, j, k, l, n, aJ int32
	var V, W, aK, aL, aM, aN, aO, B, aP, aQ, aR, x, C, D, aS, aT int32
	var aU, aV, aW, aX, aY, E, aZ, X, a0, a1, F, a2, Y, a3, a4, Z int32
	var aa, a5, a6, a7, a8, a9, ba, G, bb, bc, bd, ab, be, bf, ac, ad int32
	var ae, af, ag, bg, bh, bi, bj, bk, bl, o, bm, bn, bo int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	r = l1
	s = l2
	H = p
	I = p
	J = p
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	y = p
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	O = p
	f = H
	d = I
	g = J
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	u = f
	v = d
	w = g
l:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(y == T) != 0 {
		goto m
	}
	A = c
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	j = A
	k = u
	l = v
	n = w
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(y == 1) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = am
	r = an
	s = ao
	H = ap
	I = ar
	J = aq
	goto f
c:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	y = ay
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(r+16)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L & 2147418113
	O = base.B2i32(N == 858980353)
	f = N
	d = L
	g = K
	goto j
k:
	if O != 0 {
		j = c
		k = f
		l = d
		n = g
		goto a
	}
	if f == 1145307137 {
		j = c
		k = f
		l = d
		n = g
		goto a
	}
	if d&2 == 0 {
		goto s
	}
	h = f
	t = g
t:
	if h == 858980353 {
		j = c
		k = h
		l = d
		n = t
		goto a
	}
	if h == 1145307137 {
		j = c
		k = h
		l = d
		n = t
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(t-4)))
	if i == 0 {
		j = c
		k = h
		l = d
		n = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	R = i & 3
	switch R - 1 {
	case 0:
		goto u
	default:
	case 2:
		q = 4982
		goto b
	}
	if i&255 != 14 {
		goto v
	}
w:
	q = 4985
b:
	u = q
	v = aD
	w = i
	goto l
s:
	P = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P-4)))
	z = aB & -4
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if Q&2 == 0 {
		P = z
		goto x
	}
	h = Q & 2147418113
	t = z
	goto t
u:
	q = 4983
	goto b
v:
	S = 4984
	if R != 0 {
		q = S
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if aE&31 != 20 {
		q = S
		goto b
	}
	goto w
m:
	U = 0
	m.StepsLeft = b - 1
	aG = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, r, s, v, U, w)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = c
		ad = u
		ae = v
		af = w
		ag = U
		goto c
	}
	A = aG
	goto n
o:
	m.StepsLeft = b
	return A
p:
	V = 2
	W = 0
	aK = m.G1
	if aK == V {
		goto y
	}
	x = 25358565
	C = V
	D = W
z:
	aS = m.G1
	if aS == 2 {
		goto A
	}
	E = W
B:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(E == X) != 0 {
		goto C
	}
	F = x
D:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(E == 1) != 0 {
		goto E
	}
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
H:
	ab = 1
	be = m.G1
	if be == ab {
		ac = j
		ad = k
		ae = l
		af = n
		ag = ab
		goto c
	}
	goto q
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	x = aP
	C = aQ
	D = aR
	goto z
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	goto H
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	E = aY
	goto B
C:
	m.StepsLeft = b - 1
	a0 = Fn11132(m, x, C, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		Z = x
		aa = 0
		goto d
	}
	F = a0
	goto D
E:
	m.StepsLeft = b - 1
	Fn5210(m, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a3 = m.G1
	if a3 == Y {
		Z = F
		aa = Y
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, c, j int32
	var J, K, r, s, t, aK, aL, aM, aN, aO, aP, aQ, u, aR, aS, L int32
	var aT, v, e, aU, N, w, aV, O, x, aW, aX, aY, aZ, a0, P, a1 int32
	var a2, Q, R, a3, a4, a5, a6, a7, a8, a9, S, ba, bb, T, bc, l int32
	var n, bd, be, U, o, bf, V, bg, bh, W, y, bi, bj, bk, bl, bm int32
	var bn, bo, X, bp, bq, br, Y, bs, h, bt, bu, bv, bw, Z, i, z int32
	var bx, aa, by, p, A, B, bz, bA, ab, bB, ac, bC, bD, ad, k, ae int32
	var bE, af, C, bF, ag, D, E, q, ah, ai, aj, ak, al, F, am, an int32
	var G, ao, ap, H, aq, ar, bG, I, bH, as, at, au, av, aw, ax, bI int32
	var bJ, bK, bL, bM, bN, f, bO, bP, bQ int32
	g = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	c = l0
	j = l1
	J = g
	K = g
	r = g
	s = g
	t = g
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	u = g
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	v = J
	e = K
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	w = v
o:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(u == O) != 0 {
		goto p
	}
	h = w
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	i = r
	z = s
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	p = h
	A = z
	B = t
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(u == 1) != 0 {
		goto v
	}
	ac = p
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	ad = i
y:
	k = ad
a:
	if k != 0 {
		goto z
	}
	ae = c + 16
A:
	bE = m.G1
	if bE != 0 {
		goto B
	}
	af = ae
C:
	C = af
b:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aD
	j = aJ
	J = aE
	K = aF
	r = aG
	s = aH
	t = aI
	goto i
c:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ax
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
	m.StepsLeft = b
	return 0
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	u = aQ
	goto k
l:
	aS = m.G0
	L = aS - 16
	m.G0 = L
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(aT&1 == 0)
	e = L
	goto m
n:
	if v == 0 {
		goto E
	}
F:
	C = c + 16
	goto b
G:
	w = N
	goto o
E:
	N = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if N != 0 {
		goto G
	}
	goto F
p:
	x = 0
	aW = m.G1
	if aW == 2 {
		goto H
	}
	Q = x
	R = x
I:
	a3 = m.G1
	if a3 == 2 {
		goto J
	}
	S = x
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	l = Q
	n = R
M:
	bd = m.G1
	if bd == 0 {
		goto N
	}
	o = l
O:
	bf = m.G1
	V = 0
	if base.B2i32(bf == V)|base.B2i32(S == V) != 0 {
		goto P
	}
	W = o
Q:
	y = W
d:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		at = w
		au = r
		av = s
		aw = t
		ax = 0
		goto c
	}
	h = Y
	goto q
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = a1
	R = a2
	goto I
S:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = n
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	Y = 0
	goto e
J:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = a9
	goto K
L:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	bc = *(*int32)(unsafe.Add(a, _consts[74]))
	l = bc
	n = T
	goto M
N:
	if l == 0 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, _consts[75]))
	if be == 0 {
		y = l
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	o = U
	goto O
T:
	y = 28490368
	goto d
P:
	m.StepsLeft = b - 1
	bg = Fn11147(m, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto S
	}
	W = bg
	goto Q
R:
	m.G0 = n + 16
	Y = y
	goto e
r:
	if h == 0 {
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if bu != 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bv == 0 {
		C = c + 16
		goto b
	}
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Z = 0
	i = Z
	z = base.B2i32(bw&1 == Z)
	goto s
t:
	if z != 0 {
		k = i
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aa == 0 {
		k = i
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	p = by
	A = aa
	B = e + 12
	goto u
v:
	m.StepsLeft = b - 1
	bA = Fn9383(m, A, p, B)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bB = m.G1
	if bB == ab {
		at = p
		au = i
		av = A
		aw = B
		ax = ab
		goto c
	}
	ac = bA
	goto w
x:
	if ac == 0 {
		k = i
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = bD
	goto y
z:
	ae = k
	goto A
B:
	af = c
	goto C
D:
	ag = *(*int32)(unsafe.Add(a, uint32(C+16)))
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if E <= D {
		I = D
		goto g
	}
	if 174 < uint32(j) {
		goto U
	}
	q = j
V:
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	ai = 2
	aj = ah + E<<(uint(ai)%32)
	ak = 1
	al = E - ak
	F = q & al
	am = *(*int32)(unsafe.Add(a, uint32(aj+F<<(uint(ai)%32))))
	if q != int32(uint32(am)>>(uint(ak)%32)) {
		goto W
	}
	ar = F
X:
	bG = *(*int32)(unsafe.Add(a, uint32(ah+ar<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bG
	I = 1
g:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 16
	if I != 0 {
		goto Y
	}
	as = 0
Z:
	m.StepsLeft = b
	return as
U:
	q = int32(uint32(j) >> 4)
	goto V
W:
	an = F
	G = 1
	ao = am
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao&1 == 0 {
		I = D
		goto g
	}
	ap = 1
	H = (an + G) & al
	aq = *(*int32)(unsafe.Add(a, uint32(aj+H<<2)))
	if q != int32(uint32(aq)>>(uint(ap)%32)) {
		an = H
		G = G + ap
		ao = aq
		goto aa
	}
	ar = H
	goto X
Y:
	as = bH
	goto Z
}
func Fn11105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, U, V, W, X, Y, f, Z, aa, ab, ac, ad, g, d, c, l int32
	var H, ae, af, ag, ah, ai, aj, ak, n, al, am, h, an, I, t, o int32
	var i, ao, u, v, ap, J, aq, w, ar, K, x, j, e, as, at, L int32
	var au, av, N, O, y, z, A, aw, P, p, Q, R, ax, S, q, T int32
	var r, B, C, ay, az, D, E, F, G, aA, aB, aC, aD, aE, aF, k int32
	var aG, aH, aI int32
	s = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	g = l0
	d = l1
	c = l2
	l = s
	H = s
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	n = s
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	h = H
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	o = l
	i = h
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	v = o
o:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(n == J) != 0 {
		goto p
	}
q:
	w = v
d:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	j = w
	e = i
s:
	as = m.G1
	if as == 0 {
		goto t
	}
u:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
b:
	av = m.G1
	if av == 0 {
		goto w
	}
	z = j
	A = e
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	Q = z
	R = A
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	T = c
B:
	r = T
	B = Q
	C = R
e:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
a:
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = Z
	d = aa
	c = ab
	l = ad
	H = ac
	goto g
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = G
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = ak
	goto i
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = am
	goto k
l:
	switch h {
	case 0, 1:
	case 2:
		z = l
		A = h
		goto x
	case 3:
		Q = l
		R = h
		goto z
	default:
		goto a
	}
	I = 4
	t = *(*int32)(unsafe.Add(a, uint32(c+I)))
	*(*int32)(unsafe.Add(a, uint32(d+I))) = t
	o = base.B2i32(t == 0)
	i = t
	goto m
n:
	if o != 0 {
		w = o
		goto d
	}
	u = i & 3
	if u != 0 {
		w = u
		goto d
	}
	v = u
	goto o
p:
	m.StepsLeft = b - 1
	Fn5606(m, g, i)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		D = c
		E = v
		F = i
		G = 0
		goto c
	}
	goto q
r:
	K = 12
	x = *(*int32)(unsafe.Add(a, uint32(c+K)))
	*(*int32)(unsafe.Add(a, uint32(d+K))) = x
	j = base.B2i32(x == 0)
	e = x
	goto s
t:
	if j != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5606(m, g, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		D = c
		E = j
		F = e
		G = L
		goto c
	}
	goto b
w:
	N = 8
	O = *(*int32)(unsafe.Add(a, uint32(c+N)))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = O
	y = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if y == 0 {
		goto a
	}
	if y&3 == 0 {
		r = y
		B = j
		C = e
		goto e
	}
	goto a
y:
	P = 4
	p = *(*int32)(unsafe.Add(a, uint32(c+P)))
	*(*int32)(unsafe.Add(a, uint32(d+P))) = p
	if p == 0 {
		goto a
	}
	if p&3 == 0 {
		r = p
		B = z
		C = A
		goto e
	}
	goto a
A:
	S = 4
	q = *(*int32)(unsafe.Add(a, uint32(c+S)))
	*(*int32)(unsafe.Add(a, uint32(d+S))) = q
	if q == 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	T = q
	goto B
C:
	m.StepsLeft = b - 1
	Fn5606(m, g, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		D = r
		E = B
		F = C
		G = 2
		goto c
	}
	goto a
	goto a
}
func Fn11211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, G, H, I, J, K, i, L, N, O, P, d, h, e, x, Q int32
	var R, S, T, U, V, W, j, X, Y, y, b, z, Z, A, aa, ab int32
	var ac, B, ad, C, p, ae, D, af, ag, q, ah, r, k, ai, l, s int32
	var aj, ak, al, am, E, an, t, ao, f, g, ap, aq, ar, as, at, F int32
	var au, u, v, w, av, aw, ax, ay, az, aA, n, aB, aC, aD int32
	o = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	h = l1
	e = l2
	x = o
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	j = o
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	b = x
	z = o
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	p = b
j:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(j == D) != 0 {
		goto k
	}
	q = d
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	r = q
	k = p
n:
	ai = m.G1
	if base.B2i32(ai == 0)&base.B2i32(k&14 != 2) != 0 {
		f = r
		g = k
		goto a
	}
	l = r
	s = k
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	t = l
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	f = t
	g = s
a:
	ap = m.G1
	if ap == 0 {
		goto u
	}
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = L
	h = N
	e = O
	x = P
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = w
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	j = W
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	b = y
	z = y & 1
	goto h
i:
	if z == 0 {
		goto z
	}
	if b&16 == 0 {
		f = d
		g = b
		goto a
	}
	if b&1024 == 0 {
		r = d
		k = b
		goto n
	}
	B = int32(uint32(b)>>1) & 7
A:
	if B != 2 {
		f = d
		g = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = ad + 12
	*(*int32)(unsafe.Add(a, uint32(C))) = 5073
	p = C
	goto j
z:
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A&8193 != 1 {
		f = d
		g = b
		goto a
	}
	if A&64 == 0 {
		goto B
	}
C:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if ab&64 == 0 {
		f = d
		g = b
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	B = ac
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa == 1 {
		l = d
		s = b
		goto o
	}
	goto C
k:
	m.StepsLeft = c - 1
	af = Fn11226(m, d, h, e)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		u = d
		v = p
		w = 0
		goto b
	}
	q = af
	goto l
m:
	m.StepsLeft = c
	return q
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 5074
	goto q
r:
	m.StepsLeft = c - 1
	am = Fn11227(m, l, h, e)
	a = m.M
	c = m.StepsLeft
	E = 1
	an = m.G1
	if an == E {
		u = l
		v = s
		w = E
		goto b
	}
	t = am
	goto s
t:
	m.StepsLeft = c
	return t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 5075
	goto v
w:
	m.StepsLeft = c - 1
	as = Fn11228(m, f, h, e)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		u = f
		v = g
		w = 2
		goto b
	}
	F = as
	goto x
y:
	m.StepsLeft = c
	return F
}
func Fn11265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, az, e, h, p, q, k, r, s, L, N, aA, O, P, aB, aC int32
	var aD, aE, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ int32
	var S, T, t, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, X, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = aw
	L = base.B2i32(uint32(az<<(uint(H)%32)+o+32) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = at
	goto h
i:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	Q = P
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	R = P
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = Q
u:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + W
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto s
t:
	aQ = m.G0
	S = aQ - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, V)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == V {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = h + v
	*(*int32)(unsafe.Add(a, uint32(X))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+u))) = a9
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = X
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Y))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, az, e, h, p, q, k, r, s, L, N, aA, O, P, aB, aC int32
	var aD, aE, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ int32
	var S, T, t, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, X, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = aw
	L = base.B2i32(uint32(az<<(uint(H)%32)+o+32) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = at
	goto h
i:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	Q = P
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	R = P
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = Q
u:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + W
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto s
t:
	aQ = m.G0
	S = aQ - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, V)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == V {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = h + v
	*(*int32)(unsafe.Add(a, uint32(X))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+u))) = a9
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = X
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Y))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, b, af, ag, ah, ai, aj, ak, al, am, l int32
	var n, g, w, x, y, z, A, an, ao, ap, aq, ar, as, at, B, au int32
	var av, i, aw, j, C, D, ax, E, F, G, ay, az, H, o, I, J int32
	var K, aA, e, h, p, q, k, r, s, L, N, aB, O, P, aC, aD int32
	var aE, aF, aG, aH, aI, Q, aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR int32
	var S, T, t, aS, U, V, aT, aU, aV, aW, aX, aY, aZ, W, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, u, v, a9, ba, X, Y, Z, bb, bc int32
	var bd, be, bf, bg, c, bh, bi, bj int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	an = m.G1
	if an == 2 {
		goto c
	}
	B = d
d:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto e
	}
	i = 4
	aw = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	ax = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ay - az<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	aA = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = ax
	L = base.B2i32(uint32(aA<<(uint(H)%32)+o+36) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = af
	n = ag
	g = ah
	w = am
	x = ai
	y = aj
	z = ak
	A = al
	goto b
l:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	m.StepsLeft = f
	return 0
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	B = at
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = au
	goto h
i:
	aB = m.G1
	O = 0
	if base.B2i32(aB == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aC = m.G1
	if aC == 2 {
		goto p
	}
	Q = P
q:
	aJ = m.G1
	if aJ == 2 {
		goto r
	}
	R = P
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	t = Q
u:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
y:
	a5 = m.G1
	if a5 == 1 {
		goto l
	}
	goto n
p:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Q = aI
	goto q
z:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + W
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + W
	goto y
r:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto s
t:
	aR = m.G0
	S = aR - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, V)
	a = m.M
	f = m.StepsLeft
	aT = m.G1
	if aT == V {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	ba = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = 16
	Y = h + X
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+v))) = ba
	*(*int32)(unsafe.Add(a, uint32(h+u))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	Z = 20
	*(*int32)(unsafe.Add(a, uint32(e-Z))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Z
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-X))) = a9
	m.StepsLeft = f
	return 10
}
func Fn11283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, az, e, h, p, q, k, r, s, L, N, aA, O, P, aB, aC int32
	var aD, aE, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ int32
	var S, T, t, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, X, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = aw
	L = base.B2i32(uint32(az<<(uint(H)%32)+o+32) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = at
	goto h
i:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	Q = P
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	R = P
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = Q
u:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + W
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto s
t:
	aQ = m.G0
	S = aQ - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, V)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == V {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = h + v
	*(*int32)(unsafe.Add(a, uint32(X))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+u))) = a9
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = X
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Y))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, b, af, ag, ah, ai, aj, ak, al, am, l int32
	var n, g, w, x, y, z, A, an, ao, ap, aq, ar, as, at, B, au int32
	var av, i, aw, j, C, D, ax, E, F, G, ay, az, H, o, I, J int32
	var K, aA, e, h, p, q, k, r, s, L, N, aB, O, P, aC, aD int32
	var aE, aF, aG, aH, aI, Q, aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR int32
	var S, T, t, aS, U, V, aT, aU, aV, aW, aX, aY, aZ, W, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, u, v, a9, ba, X, Y, Z, bb, bc int32
	var bd, be, bf, bg, c, bh, bi, bj int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	an = m.G1
	if an == 2 {
		goto c
	}
	B = d
d:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto e
	}
	i = 4
	aw = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	ax = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ay - az<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	aA = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = ax
	L = base.B2i32(uint32(aA<<(uint(H)%32)+o+36) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = af
	n = ag
	g = ah
	w = am
	x = ai
	y = aj
	z = ak
	A = al
	goto b
l:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	m.StepsLeft = f
	return 0
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	B = at
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = au
	goto h
i:
	aB = m.G1
	O = 0
	if base.B2i32(aB == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aC = m.G1
	if aC == 2 {
		goto p
	}
	Q = P
q:
	aJ = m.G1
	if aJ == 2 {
		goto r
	}
	R = P
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	t = Q
u:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
y:
	a5 = m.G1
	if a5 == 1 {
		goto l
	}
	goto n
p:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Q = aI
	goto q
z:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + W
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + W
	goto y
r:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto s
t:
	aR = m.G0
	S = aR - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, V)
	a = m.M
	f = m.StepsLeft
	aT = m.G1
	if aT == V {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	ba = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = 16
	Y = h + X
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+v))) = ba
	*(*int32)(unsafe.Add(a, uint32(h+u))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	Z = 20
	*(*int32)(unsafe.Add(a, uint32(e-Z))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Z
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-X))) = a9
	m.StepsLeft = f
	return 10
}
func Fn11286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, ab, ac, ad, ae, af, b, ag, ah, ai, aj, ak, al, am, an, l int32
	var n, g, v, w, x, y, z, ao, ap, aq, ar, as, at, au, A, av int32
	var aw, i, ax, j, B, C, ay, D, E, F, az, aA, G, o, H, I int32
	var J, aB, e, h, p, q, k, r, s, K, L, aC, N, O, aD, aE int32
	var aF, aG, aH, aI, aJ, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var R, S, t, aT, T, U, aU, aV, aW, aX, aY, aZ, a0, V, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, W, u, ba, bb, X, Y, Z, aa, bc int32
	var bd, be, bf, bg, bh, c, bi, bj, bk int32
	d = 0
	ab = m.G1
	if ab == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	v = d
	w = d
	x = d
	y = d
	z = d
b:
	ao = m.G1
	if ao == 2 {
		goto c
	}
	A = d
d:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto e
	}
	i = 4
	ax = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	B = *(*int32)(unsafe.Add(a, uint32(ax+j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+j)))
	ay = *(*int32)(unsafe.Add(a, uint32(C+j)))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(C+D)))
	F = n + i
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+D)))
	G = 2
	o = az - aA<<(uint(G)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = o - i
	H = l + j
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = I - 28
	aB = *(*int32)(unsafe.Add(a, uint32(E+i)))
	e = I
	h = o
	p = H
	q = E
	k = J
	r = B
	s = ay
	K = base.B2i32(uint32(aB<<(uint(G)%32)+o+40) < uint32(J))
f:
	if K != 0 {
		goto g
	}
	L = 1
h:
	if L != 0 {
		goto i
	}
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ag
	n = ah
	g = ai
	v = an
	w = aj
	x = ak
	y = al
	z = am
	goto b
l:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 32
	m.StepsLeft = f
	return 0
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto d
e:
	e = l
	h = n
	p = v
	q = w
	k = x
	r = y
	s = z
	K = d
	goto f
g:
	L = av
	goto h
i:
	aC = m.G1
	N = 0
	if base.B2i32(aC == N)|base.B2i32(A == N) != 0 {
		goto m
	}
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	goto j
m:
	O = 0
	aD = m.G1
	if aD == 2 {
		goto p
	}
	P = O
q:
	aK = m.G1
	if aK == 2 {
		goto r
	}
	Q = O
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	t = P
u:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(Q == T) != 0 {
		goto v
	}
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	a6 = m.G1
	if a6 == 1 {
		goto l
	}
	goto n
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = aJ
	goto q
z:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + V
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + V
	goto y
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto s
t:
	aS = m.G0
	R = aS - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	t = S
	goto u
v:
	U = 1
	m.StepsLeft = f - 1
	Fn10792(m, t, U)
	a = m.M
	f = m.StepsLeft
	aU = m.G1
	if aU == U {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	W = 8
	*(*int64)(unsafe.Add(a, uint32(e-W))) = 0
	u = 12
	ba = *(*int32)(unsafe.Add(a, uint32(g+u)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+W)))
	X = 20
	Y = h + X
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(h+Z))) = bb
	*(*int32)(unsafe.Add(a, uint32(h+u))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	*(*int32)(unsafe.Add(a, uint32(e-u))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-X))) = s
	aa = 24
	*(*int32)(unsafe.Add(a, uint32(e-aa))) = h + aa
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Z))) = ba
	m.StepsLeft = f
	return 10
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, K, L, N, O, P, b, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, g, h, d, i, w, x, y, z, A, B int32
	var C, D, E, F, G, af, ag, ah, ai, aj, ak, al, H, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, j, k, l, n, o, p int32
	var q, r, s, t, u, v, az, I, aA, aB, J, aC, aD, aE, aF, aG int32
	var aH, aI, c, aJ, aK, aL int32
	e = 0
	K = m.G1
	if K == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
b:
	af = m.G1
	if af == 2 {
		goto c
	}
	H = e
d:
	am = m.G1
	if am == 0 {
		goto e
	}
	j = d
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = C
	s = D
	t = E
	u = F
	v = G
f:
	az = m.G1
	I = 0
	if base.B2i32(az == I)|base.B2i32(H == I) != 0 {
		goto g
	}
	J = g
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 60
	P = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = Q
	h = R
	d = S
	i = T
	w = ae
	x = U
	y = V
	z = W
	A = X
	B = Y
	C = Z
	D = aa
	E = ab
	F = ac
	G = ad
	goto b
j:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 60
	m.StepsLeft = f
	return 0
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	H = al
	goto d
e:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = *(*int32)(unsafe.Add(a, uint32(d+20)))
	at = *(*int32)(unsafe.Add(a, uint32(d+24)))
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	av = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+44)))
	j = ay
	k = ax
	l = an
	n = ao
	o = ap
	p = aq
	q = ar
	r = as
	s = at
	t = au
	u = av
	v = aw
	goto f
g:
	m.StepsLeft = f - 1
	aA = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, k, j)
	a = m.M
	f = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto j
	}
	J = aA
	goto h
i:
	m.StepsLeft = f
	return J
}
func Fn11413(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, aJ, aK, aL, aM, A, aN, aO, aP, c, i, ab, aQ, aR, aS int32
	var aT, aU, aV, aW, p, aX, d, aY, aZ, ac, ad, ae, e, j, a0, B int32
	var af, a1, ag, a2, a3, a4, ah, a5, ai, C, aj, D, a6, a7, a8, f int32
	var ak, a9, al, ba, q, am, bb, bc, E, an, F, g, G, k, ao, H int32
	var ap, aq, r, s, ar, as, bd, be, bf, at, I, t, bg, J, l, bh int32
	var K, au, bi, bj, L, av, bk, bl, N, aw, bm, bn, ax, u, bo, O int32
	var P, ay, Q, bp, v, R, bq, S, br, bs, bt, bu, bv, az, bw, bx int32
	var h, aA, by, bz, bA, bB, bC, bD, bE, aB, bF, bG, T, bH, w, bI int32
	var bJ, U, aC, aD, bK, aE, bL, bM, aF, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, aG, bX, bY, bZ, x, aH, b0, V, b1, n, y, z, b2 int32
	var b3, b4, W, X, Y, Z, b5, b6, b7, b8, b9, ca, aa, cb, cc, cd int32
	o = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	c = l0
	i = o
	ab = o
l:
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	p = o
n:
	aX = m.G1
	if aX != 0 {
		goto o
	}
	d = base.B2i32(c == 0)
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	ae = o
	e = i
	j = d
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
t:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(p == ag) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
x:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	v = c
	R = e
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
	V = v
B:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	n = V
	y = R
	z = j
a:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aN
	i = aP
	ab = aO
	goto l
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = Z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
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
	p = aW
	goto n
o:
	d = ab
	goto p
q:
	if d != 0 {
		n = c
		y = i
		z = d
		goto a
	}
	if c&3 != 0 {
		n = c
		y = i
		z = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		n = c
		y = i
		z = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	ae = ad
	e = ac
	j = ad
	goto r
s:
	B = ae
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27872008 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if af != 0 {
		B = af
		goto G
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27872008)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		W = c
		X = e
		Y = j
		Z = 0
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ah = c + 20
	if e&1 != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a5
I:
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj == 0 {
		Q = e
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a6 & 15 {
	case 0:
		goto J
	case 1:
		at = D
		goto f
	default:
		Q = e
	}
e:
	bp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	v = bp
	R = Q
	goto z
H:
	ai = ah
	goto I
f:
	I = *(*int32)(unsafe.Add(a, uint32(at+32)))
	t = 0
	bg = m.G0
	J = bg - 16
	if 174 < uint32(I) {
		goto K
	}
	l = I
L:
	if l == 0 {
		O = t
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(bh) <= uint32(l) {
		O = t
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	au = K + 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if bi&1 == 0 {
		goto M
	}
	L = au
N:
	av = int32(uint32(l) >> 9)
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bk) <= uint32(av) {
		u = t
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = *(*int32)(unsafe.Add(a, uint32(bl+av<<2)))
	if N == 0 {
		u = t
		goto h
	}
	aw = N + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bm&1 == 0 {
		goto O
	}
	ax = aw
P:
	u = ax + l&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = J + 12
	if u == 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u+4)))
	O = bo
g:
	P = O
R:
	if P != 0 {
		goto S
	}
	ay = 2
T:
	m.StepsLeft = b
	return ay
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	f = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	if ak&31 == 5 {
		q = f
		goto U
	}
i:
	if ak&8192 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	al = a9
W:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	q = ba
U:
	am = q + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bb&32 != 0 {
		goto X
	}
	E = am
Y:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if an == 0 {
		goto Z
	}
	F = 27872137
	g = E
	G = 9
	k = an
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != ao {
		r = g
		s = k
		goto c
	}
	if ao == 0 {
		r = g
		s = k
		goto c
	}
	if G == 0 {
		r = g
		s = k
		goto c
	}
	H = 1
	ap = g + H
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aq != 0 {
		F = F + H
		g = ap
		G = G - H
		k = aq
		goto aa
	}
	r = ap
	s = 0
c:
	ar = r
	as = s
ab:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bd != 0 {
		Q = q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	at = bf
	goto f
V:
	al = f + 12
	goto W
X:
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bc
	goto Y
Z:
	ar = E
	as = 0
	goto ab
K:
	l = int32(uint32(I) >> 4)
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	L = bj
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bn
	goto P
Q:
	P = 0
	goto R
S:
	ay = P
	goto T
A:
	S = 0
	br = m.G1
	if br == 2 {
		goto ac
	}
	h = v
	aA = S
ad:
	by = m.G1
	if by == 2 {
		goto ae
	}
	aB = S
af:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto ag
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T+86))))
	if bH&32 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(T+108)))
	if w == 0 {
		goto j
	}
	if h != w {
		goto ah
	}
j:
	bI = *(*int32)(unsafe.Add(a, uint32(T+32)))
	x = bI
d:
	aH = 1
	b0 = m.G1
	if b0 == aH {
		W = v
		X = R
		Y = j
		Z = aH
		goto b
	}
	V = x
	goto B
ac:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	bx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	h = bw
	aA = bx
	goto ad
ai:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = h
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = U
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	x = 0
	goto d
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aB = bE
	goto af
ag:
	U = aA
	aC = S
aj:
	if aC != 0 {
		goto ak
	}
	aD = 1
al:
	if aD != 0 {
		goto am
	}
an:
	bO = m.G1
	if bO == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bJ = *(*int32)(unsafe.Add(a, _consts[49]))
	U = w
	aC = base.B2i32(bJ != w)
	goto aj
ak:
	aD = bF
	goto al
am:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(aB == aE) != 0 {
		goto ap
	}
	aF = h
aq:
	bN = m.G1
	if bN == 0 {
		goto ar
	}
	goto an
ap:
	m.StepsLeft = b - 1
	bL = Fn7113(m, h)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ai
	}
	aF = bL
	goto aq
ar:
	x = aF
	goto d
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+32)))
	x = bQ
	goto d
C:
	m.StepsLeft = b
	return V
D:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25226593)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		W = n
		X = y
		Y = z
		Z = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11539(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, c, i, ad, ae int32
	var j, aU, aV, aW, aX, aY, aZ, a0, k, a1, a2, af, e, d, a3, a4 int32
	var ag, ah, O, t, l, a5, u, P, Q, a6, ai, a7, a8, aj, a9, ak int32
	var ba, al, bb, bc, bd, n, o, be, v, bf, bg, bh, bi, bj, w, bk int32
	var bl, bm, bn, R, am, an, ao, bo, bp, bq, br, bs, bt, bu, S, bv int32
	var bw, T, bx, x, y, U, z, by, ap, bz, bA, A, bB, bC, aq, ar int32
	var bD, bE, as, bF, at, au, bG, av, aw, bH, bI, bJ, bK, bL, bM, B int32
	var bN, bO, bP, ax, ay, bQ, C, bR, bS, D, bT, bU, bV, bW, bX, p int32
	var bY, bZ, b0, b1, b2, V, E, az, W, aA, b3, b4, b5, b6, b7, b8 int32
	var b9, X, ca, aB, Y, Z, aa, cb, aC, cc, cd, f, ce, aD, cf, cg int32
	var aE, ab, ch, aF, ci, cj, aG, aH, aI, ck, cl, cm, cn, co, cp, q int32
	var cq, cr, cs, aJ, ct, ac, cu, r, F, G, H, cv, cw, cx, I, J int32
	var K, L, N, cy, cz, cA, cB, cC, cD, s, cE, cF, cG int32
	g = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	c = l0
	i = g
	ad = g
	ae = g
	j = g
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	k = g
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	e = ad
	d = ae
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	O = i
	t = e
	l = j
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	Q = O
p:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(k == ai) != 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	aj = Q
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	n = aj
	o = t
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	C = l
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ac = c
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	r = ac
	F = n
	G = o
	H = C
b:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aP
	i = aT
	ad = aQ
	ae = aR
	j = aS
	goto h
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = N
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	k = a0
	goto j
k:
	a2 = m.G0
	af = a2 - 16
	m.G0 = af
	e = base.B2i32(c == 0)
	d = af
	goto l
m:
	if e != 0 {
		r = c
		F = i
		G = e
		H = j
		goto b
	}
	if c&3 != 0 {
		r = c
		F = i
		G = e
		H = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 != 12 {
		r = c
		F = i
		G = e
		H = j
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	O = ah
	t = ah
	l = ag
	goto n
o:
	u = O
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27872716 {
		aj = u
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if P != 0 {
		u = P
		goto G
	}
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27872716)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		I = c
		J = Q
		K = t
		L = l
		N = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = c + 20
	if l&1 != 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ba
I:
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = bc
	o = bd
	goto v
H:
	al = ak
	goto I
w:
	v = 0
	bf = m.G1
	if bf == 2 {
		goto J
	}
	R = o
	am = v
	an = v
	ao = v
K:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	S = v
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	x = R
	y = am
	U = an
	z = ao
O:
	by = m.G1
	ap = 0
	if base.B2i32(by == ap)|base.B2i32(S == ap) != 0 {
		goto P
	}
	A = x
Q:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto R
	}
	aq = base.B2i32(A == 2)
S:
	if aq != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
	au = y
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = 1
	bQ = m.G1
	if bQ == ay {
		I = c
		J = n
		K = o
		L = l
		N = ay
		goto a
	}
	C = ax
	goto x
J:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	R = bk
	am = bm
	an = bn
	ao = bl
	goto K
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aw
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	ax = 0
	goto c
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = bu
	goto M
N:
	bw = m.G0
	T = bw - 16
	m.G0 = T
	m.StepsLeft = b - 1
	bx = Fn7578(m, R)
	a = m.M
	b = m.StepsLeft
	x = bx
	y = 2
	U = T
	z = T + 15
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn10559(m, x, z, 4920)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		av = x
		aw = 0
		goto d
	}
	A = bz
	goto Q
R:
	aq = z
	goto S
T:
	ar = bB
	goto U
V:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(S == 1) != 0 {
		goto Y
	}
	at = y
Z:
	au = at
	goto W
Y:
	m.StepsLeft = b - 1
	bE = Fn9513(m, A)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		av = A
		aw = as
		goto d
	}
	at = bE
	goto Z
X:
	m.G0 = U + 16
	ax = au
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	goto z
A:
	D = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	V = 25330923
	E = d
	az = D
	W = D
	aA = D
ab:
	b3 = m.G1
	if b3 == 2 {
		goto ac
	}
	X = D
ad:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	Z = az
	aa = aA
af:
	cb = m.G1
	aC = 0
	if base.B2i32(cb == aC)|base.B2i32(X == aC) != 0 {
		goto ag
	}
	f = Z
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	ab = W
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(X == 1) != 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		I = c
		J = n
		K = o
		L = C
		N = 2
		goto a
	}
	ac = aJ
	goto B
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = bY
	E = b2
	az = bZ
	W = b0
	aA = b1
	goto ab
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aI
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	aJ = 0
	goto e
ac:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	X = b9
	goto ad
ae:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = E
	Z = aB
	aa = Y
	goto af
ag:
	m.StepsLeft = b - 1
	cc = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aG = Z
		aH = W
		aI = 0
		goto f
	}
	f = cc
	goto ah
ai:
	aD = f + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cf&32 != 0 {
		goto an
	}
	aE = aD
ao:
	ab = aE
	goto aj
an:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cg
	goto ao
ak:
	m.StepsLeft = b - 1
	Fn9362(m, f, ab, V, E)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ci = m.G1
	if ci == aF {
		aG = f
		aH = ab
		aI = aF
		goto f
	}
	goto al
am:
	m.G0 = aa + 16
	aJ = f
	goto e
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return ac
D:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25223210)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		I = r
		J = F
		K = G
		L = H
		N = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, g, j, k, l, n, o, p, q, r, s, t, v, V int32
	var W, X, Y, Z, aa, ab, w, ac, x, e, y, ad, ae, u, z, A int32
	var h, af, B, ag, ah, C, b, ai, aj, ak, al, am, an, ao, ap, d int32
	var aq, ar, as int32
	var at, au, av, aw int64
	i = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	t = l10
	v = i
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	w = i
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	e = v
	y = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(w == B) != 0 {
		goto j
	}
	C = e
k:
	b = C
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 48
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I
	j = U
	k = J
	l = K
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	v = T
	goto c
n:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 48
	m.StepsLeft = f
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = ab
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	y = base.B2i32(x == 0)
	goto g
h:
	if y != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = ae - u
	A = e + u
	h = (-12 - A) & 3
	if uint32(z) < uint32(h) {
		goto a
	}
	if !(uint32(z-h) < 56) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + u + 56
		b = h + (A + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ag = Fn11565(m, g, 56, 4)
	a = m.M
	f = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto n
	}
	C = ag
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	aj = 18
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aj)
	at = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	m.StepsLeft = f
	return b
}
func Fn11699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, g, j, k, l, n, o, p, q, r, s, t, v, V int32
	var W, X, Y, Z, aa, ab, w, ac, x, e, y, ad, ae, u, z, A int32
	var h, af, B, ag, ah, C, b, ai, aj, ak, al, am, an, ao, ap, d int32
	var aq, ar, as int32
	var at, au, av, aw int64
	i = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	t = l10
	v = i
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	w = i
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	e = v
	y = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(w == B) != 0 {
		goto j
	}
	C = e
k:
	b = C
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 48
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I
	j = U
	k = J
	l = K
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	v = T
	goto c
n:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 48
	m.StepsLeft = f
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = ab
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	y = base.B2i32(x == 0)
	goto g
h:
	if y != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = ae - u
	A = e + u
	h = (-12 - A) & 3
	if uint32(z) < uint32(h) {
		goto a
	}
	if !(uint32(z-h) < 56) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + u + 56
		b = h + (A + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ag = Fn11565(m, g, 56, 4)
	a = m.M
	f = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto n
	}
	C = ag
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	aj = 21
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aj)
	at = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	m.StepsLeft = f
	return b
}
func Fn12109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, i, W, X, Y, Z, aa, n, c, C, D int32
	var E, ab, ac, ad, ae, af, ag, ah, F, ai, aj, G, e, j, s, ak int32
	var f, t, k, H, I, u, o, J, v, w, p, q, r, x, y, K int32
	var L, g, d, z, al, am, N, A, an, O, P, ao, ap, Q, B, aq int32
	var ar, as, at, au, av, aw, ax, l, ay, az, aA int32
	h = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	n = l0
	c = l1
	C = h
	D = h
	E = h
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	F = h
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	e = C
	j = E
	s = h
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	L = l2
	g = e
	d = D
	z = j
k:
	al = m.G1
	if al == 0 {
		goto l
	}
m:
	an = m.G1
	O = 0
	if base.B2i32(an == O)|base.B2i32(F == O) != 0 {
		goto n
	}
	Q = g
o:
	B = Q
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = W
	c = aa
	C = X
	D = Y
	E = Z
	goto e
u:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = ah
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = G
	j = aj
	s = base.B2i32(G != 0)
	goto i
j:
	if e == 0 {
		goto v
	}
	if l2 == 0 {
		goto w
	}
	f = e
	t = 0
	k = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 9 {
		goto y
	}
	I = t&-8 + 8
	if uint32(I) <= uint32(l2) {
		u = I
		goto b
	}
	x = f
	y = k
c:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = base.B2i32(K == 0)
	g = K
	d = x
	z = y
	goto k
a:
	if r == 0 {
		goto r
	}
	x = p
	y = q
	goto c
v:
	p = e
	q = j
	r = s
	goto a
w:
	p = e
	q = j
	r = s
	goto a
z:
	p = v
	q = w
	r = J
	goto a
b:
	o = 1
	J = base.B2i32(f != o)
	v = f - o
	w = k + o
	if f == o {
		p = v
		q = w
		r = J
		goto a
	}
	if uint32(u) < uint32(l2) {
		f = v
		t = u
		k = w
		goto x
	}
	goto z
A:
	u = t + 1
	goto b
y:
	if H == 32 {
		goto A
	}
	x = f
	y = k
	goto c
l:
	if L != 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = g + 8
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(uint32(am-A) < uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(N))) = d + A
		B = g + A + 12
		goto p
	}
B:
	goto m
n:
	P = 1
	m.StepsLeft = b - 1
	ao = Fn11565(m, n, d, P)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == P {
		goto u
	}
	Q = ao
	goto o
q:
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b
	return
C:
	base.MemoryCopy(m, B, z, d)
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 27887768
	goto t
}
func Fn12234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, ai, aj, r, ak, x, al, am, y, an, ao int32
	var s, ap, t, z, aq, A, B, c, ar, C, as, d, e, h, l, D int32
	var n, o, E, F, G, H, I, u, p, q, J, k, K, L, at, au int32
	var N, av, aw, ax, ay, O, az, aA, P, aB, aC, f, aD, Q, R, aE int32
	var aF, aG, aH, aI, aJ, aK, S, aL, aM, aN, aO, aP, aQ, aR, T, aS int32
	var aT, i, v, aU, U, aV, aW, aX, aY, aZ, a0, a1, a2, V, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, W, bb, bc, bd, be, bf, bg, bh, X, bi int32
	var bj, bk, bl, bm, bn, bo, Y, bp, bq, j, w, br, Z, bs, bt, bu int32
	var bv, bw, bx, by, bz, aa, bA, bB, bC, bD, bE, ab, bF, bG, ac, bH int32
	var bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	_, _ = aV, bs
	g = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	r = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	y = l2
j:
	an = m.G1
	if an == 0 {
		goto k
	}
l:
	aD = m.G1
	Q = 0
	if base.B2i32(aD == Q)|base.B2i32(r == Q) != 0 {
		goto m
	}
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
c:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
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
	r = aj
	goto h
i:
	x = 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x))))
	y = (al ^ am) & l2
	goto j
k:
	if y != 0 {
		f = g
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	s = base.I32_rotl(ao-126, int32(31))
	if 9 < uint32(s) {
		goto e
	}
	if int32(base.Ui32(int32(833))>>(uint(s)%32))&1 == 0 {
		goto e
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	t = base.I32_rotl(ap-126, int32(31))
	if 9 < uint32(t) {
		goto c
	}
	if int32(base.Ui32(int32(833))>>(uint(t)%32))&1 == 0 {
		goto c
	}
	z = 2
	aq = *(*int32)(unsafe.Add(a, uint32(s<<(uint(z)%32))+uint32(_consts[77])))
	A = aq + l0
	B = 4
	c = *(*int32)(unsafe.Add(a, uint32(A+B)))
	ar = *(*int32)(unsafe.Add(a, uint32(t<<(uint(z)%32))+uint32(_consts[77])))
	C = ar + l1
	as = *(*int32)(unsafe.Add(a, uint32(C+B)))
	if c != as {
		f = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if 17 <= uint32(c) {
		goto s
	}
	if 8 <= uint32(c) {
		goto t
	}
	if 4 <= uint32(c) {
		goto u
	}
	if 2 <= uint32(c) {
		goto v
	}
	P = 1
	if c != P {
		f = P
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = base.B2i32(aB == aC)
a:
	m.StepsLeft = b
	return f
e:
	goto l
s:
	h = 0
	if 32 <= uint32(c) {
		goto w
	}
	u = h
x:
	p = c - 8
	if uint32(p) <= uint32(u) {
		goto f
	}
	q = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e+q)))
	bV = *(*int64)(unsafe.Add(a, uint32(d+q)))
	if bU == bV {
		goto z
	}
	K = 0
A:
	m.StepsLeft = b
	return K
b:
	K = k
	goto A
w:
	l = h
	D = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = d + l
	bM = *(*int64)(unsafe.Add(a, uint32(n)))
	o = e + l
	bN = *(*int64)(unsafe.Add(a, uint32(o)))
	if bM != bN {
		k = h
		goto b
	}
	E = 8
	bO = *(*int64)(unsafe.Add(a, uint32(n+E)))
	bP = *(*int64)(unsafe.Add(a, uint32(o+E)))
	if bO != bP {
		k = h
		goto b
	}
	F = 16
	bQ = *(*int64)(unsafe.Add(a, uint32(n+F)))
	bR = *(*int64)(unsafe.Add(a, uint32(o+F)))
	if bQ != bR {
		k = h
		goto b
	}
	G = 24
	bS = *(*int64)(unsafe.Add(a, uint32(n+G)))
	bT = *(*int64)(unsafe.Add(a, uint32(o+G)))
	if bS != bT {
		k = h
		goto b
	}
	H = 32
	I = D - H
	if 31 < uint32(I) {
		l = l + H
		D = I
		goto B
	}
	u = c & -32
	goto x
f:
	bW = *(*int64)(unsafe.Add(a, uint32(e+p)))
	bX = *(*int64)(unsafe.Add(a, uint32(d+p)))
	k = base.B2i32(bW == bX)
	goto b
z:
	J = q + 8
	if uint32(J) < uint32(p) {
		q = J
		goto y
	}
	goto f
t:
	bY = *(*int64)(unsafe.Add(a, uint32(e)))
	bZ = *(*int64)(unsafe.Add(a, uint32(d)))
	if bY != bZ {
		f = g
		goto a
	}
	L = c - 8
	b0 = *(*int64)(unsafe.Add(a, uint32(e+L)))
	b1 = *(*int64)(unsafe.Add(a, uint32(L+d)))
	m.StepsLeft = b
	return base.B2i32(b0 == b1)
u:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != au {
		f = g
		goto a
	}
	N = c - 4
	av = *(*int32)(unsafe.Add(a, uint32(e+N)))
	aw = *(*int32)(unsafe.Add(a, uint32(N+d)))
	m.StepsLeft = b
	return base.B2i32(av == aw)
v:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ax != ay {
		f = g
		goto a
	}
	O = c - 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e+O))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(O+d))))
	m.StepsLeft = b
	return base.B2i32(az == aA)
m:
	R = 0
	aE = m.G1
	if aE == 2 {
		goto C
	}
	S = R
D:
	aL = m.G1
	if aL == 2 {
		goto E
	}
	T = R
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	v = S
H:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(T == U) != 0 {
		goto I
	}
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
L:
	a8 = m.G1
	if a8 == 1 {
		ac = 0
		goto d
	}
	goto n
C:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	S = aK
	goto D
M:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + V
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = v
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + V
	goto L
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	T = aR
	goto F
G:
	aT = m.G0
	i = aT - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 165
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25256918
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25298545
	*(*int32)(unsafe.Add(a, uint32(i))) = 25373191
	v = i
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn12631(m, 28475104, 25402088, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto M
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	W = 0
	bb = m.G1
	if bb == 2 {
		goto N
	}
	X = W
O:
	bi = m.G1
	if bi == 2 {
		goto P
	}
	Y = W
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	w = X
S:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(Y == Z) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
W:
	ab = 1
	bF = m.G1
	if bF == ab {
		ac = ab
		goto d
	}
	goto q
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	X = bh
	goto O
X:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + aa
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = w
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + aa
	goto W
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Y = bo
	goto Q
R:
	bq = m.G0
	j = bq - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 165
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 25256918
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25298545
	*(*int32)(unsafe.Add(a, uint32(j))) = 25373191
	w = j
	goto S
T:
	m.StepsLeft = b - 1
	bs = Fn12631(m, 28475104, 25402088, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5614(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12280(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4561(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[11])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12279(m, E, l, n, c, z, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5800(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5234(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5614(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12280(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4561(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[11])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12281(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5800(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5234(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5614(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12280(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4561(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[11])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12289(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5800(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5234(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, az, j, k int32
	var N, B, u, C, O, aA, aB, aC, aD, aE, aF, aG, h, aH, aI, D int32
	var e, E, aJ, P, Q, aK, aL, aM, aN, aO, aP, aQ, F, aR, aS, aT int32
	var aU, aV, aW, aX, aY, R, S, aZ, a0, v, a1, a2, a3, a4, a5, a6 int32
	var T, a7, a8, a9, ba, bb, U, bc, c, bd, w, be, bf, V, bg, d int32
	var bh, bi, bj, bk, l, x, n, bl, W, bm, bn, bo, bp, bq, X, br int32
	var bs, y, Y, bt, G, bu, bv, bw, bx, by, bz, bA, bB, Z, bC, bD int32
	var H, bE, aa, bF, bG, I, bH, bI, bJ, bK, bL, bM, ab, bN, bO, bP int32
	var ac, bQ, z, bR, ad, bS, bT, bU, bV, bW, bX, ae, af, bY, J, ag int32
	var bZ, ah, b0, b1, ai, aj, ak, b2, b3, b4, K, A, b5, al, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, L, ce, cf, cg, ch, ci, cj, ck, cl, am int32
	var cm, cn, co, cp, cq, cr, cs, an, ct, cu, cv, cw, cx, cy, cz, cA int32
	var o, p, q, r, s, t, cB, cC, cD, cE, cF, cG, g, cH, cI, cJ int32
	i = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	h = i
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	e = N
	E = O
k:
	aJ = m.G1
	P = 0
	if base.B2i32(aJ == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	w = e + 12
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	K = l
	A = c
y:
	b5 = m.G1
	if K != 0 {
		goto z
	}
	al = 1
A:
	if al != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 28
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+24))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = at
	k = az
	N = au
	B = av
	u = ax
	C = aw
	O = ay
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = t
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	h = aG
	goto i
j:
	aI = m.G0
	D = aI - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aK = m.G1
	if aK == 2 {
		goto E
	}
	F = Q
F:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aR == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	F = aQ
	goto F
L:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + T
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = F
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + T
	U = 0
	goto b
G:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	R = aY
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aZ = Fn5614(m, S, 52)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == S {
		goto L
	}
	v = aZ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn12280(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bg = m.G1
	if bg == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bf
	goto q
r:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bi
	x = bk
	n = bj
	goto s
t:
	W = 0
	bm = m.G1
	if bm == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bt = m.G1
	if bt != 0 {
		goto O
	}
	G = 0
P:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bu == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	ac = 0
	goto c
M:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	bs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = br
	Y = bs
	goto N
O:
	G = Y
	goto P
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = bB
	goto R
S:
	m.StepsLeft = b - 1
	bC = Fn4561(m, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto V
	}
	H = bC
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	if bF <= aa {
		I = 0
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[11])))
	I = bG
d:
	ac = I
	goto c
v:
	ad = 1
	m.StepsLeft = b - 1
	Fn12279(m, E, l, n, c, z, ad)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ad {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bU - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ae = 0
	af = c + 32
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY != 0 {
		goto Y
	}
	ak = 0
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, b2, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b4 == 0)
	A = b3
	goto y
X:
	bX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, bX)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ae
	ag = ae
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ah = bZ + J
	b0 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	Fn5800(m, b0, b1<<3)
	a = m.M
	b = m.StepsLeft
	ai = ag + 1
	aj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ai) < uint32(aj) {
		J = J + 12
		ag = ai
		goto aa
	}
	ak = aj * 12
	goto Z
z:
	al = b5
	goto A
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	goto C
ab:
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	L = A
af:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	am = 0
ah:
	if base.B2i32(ce == 0)|base.B2i32(am == 0) != 0 {
		goto ai
	}
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
al:
	cy = m.G1
	if cy == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	L = cd
	goto af
am:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + an
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = L
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + an
	goto al
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	am = cl
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5234(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, aP, aQ, o, p int32
	var ab, N, B, O, ac, aR, aS, aT, aU, aV, aW, aX, i, aY, aZ, P int32
	var e, Q, a0, ad, ae, a1, a2, a3, a4, a5, a6, a7, R, a8, a9, ba int32
	var bb, bc, bd, be, bf, af, ag, bg, bh, C, bi, bj, bk, bl, bm, bn int32
	var ah, bo, bp, bq, br, bs, ai, bt, c, bu, D, bv, bw, aj, bx, d int32
	var by, bz, bA, bB, q, E, r, bC, ak, bD, bE, bF, bG, bH, al, bI int32
	var bJ, F, am, bK, S, bL, bM, bN, bO, bP, bQ, bR, bS, an, bT, bU int32
	var T, bV, ao, bW, bX, U, bY, bZ, b0, b1, b2, b3, ap, b4, b5, b6 int32
	var aq, b7, G, b8, ar, b9, ca, cb, cc, cd, j, ce, cf, cg, ch, ci int32
	var cj, s, V, t, H, W, X, ck, cl, cm, cn, co, cp, cq, u, cr int32
	var as, cs, ct, k, cu, cv, at, cw, g, cx, cy, cz, cA, cB, cC, cD int32
	var cE, I, J, K, cF, cG, cH, cI, cJ, cK, l, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, au, av, cU, Y, aw, cV, ax, cW, cX, ay, az, aA int32
	var cY, cZ, c0, Z, L, c1, aB, c2, c3, c4, c5, c6, c7, c8, c9, aa int32
	var da, db, dc, dd, de, df, dg, dh, aC, di, dj, dk, dl, dm, dn, do int32
	var aD, dp, dq, dr, ds, dt, du, dv, dw, v, w, x, y, z, A, dx int32
	var dy, dz, dA, dB, dC, h, dD, dE, dF int32
	var aE int64
	_ = cy
	n = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	o = l0
	p = l1
	ab = l2
	N = n
	B = n
	O = n
	ac = n
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	i = n
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	e = ab
	Q = ac
m:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(i == ad) != 0 {
		goto n
	}
	c = N
o:
	bu = m.G1
	if bu != 0 {
		goto p
	}
	D = e + 12
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	d = p
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	q = o
	E = B
	r = D
u:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	G = E
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	Z = q
	L = c
A:
	c1 = m.G1
	if Z != 0 {
		goto B
	}
	aB = 1
C:
	if aB != 0 {
		goto D
	}
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aK
	p = aQ
	ab = aL
	N = aM
	B = aO
	O = aN
	ac = aP
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = A
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	i = aX
	goto k
l:
	aZ = m.G0
	P = aZ - 16
	m.G0 = P
	e = P
	Q = P + 4
	goto m
n:
	ae = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	R = ae
H:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	af = ae
J:
	if base.B2i32(a8 == 0)|base.B2i32(af == 0) != 0 {
		goto K
	}
	C = R
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		v = o
		w = p
		x = N
		y = B
		z = O
		A = 0
		goto a
	}
	c = ai
	goto o
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	R = a7
	goto H
N:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ah
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = R
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ah
	ai = 0
	goto c
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	af = bf
	goto J
K:
	ag = 1
	m.StepsLeft = b - 1
	bg = Fn5614(m, ag, 52)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == ag {
		goto N
	}
	C = bg
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	ai = C
	goto c
p:
	D = O
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn12280(m, o, p, c, D)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		v = o
		w = p
		x = c
		y = B
		z = D
		A = aj
		goto a
	}
	d = bw
	goto s
t:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = bz
	E = bB
	r = bA
	goto u
v:
	ak = 0
	bD = m.G1
	if bD == 2 {
		goto O
	}
	F = E
	am = ak
P:
	bK = m.G1
	if bK != 0 {
		goto Q
	}
	S = 0
R:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto S
	}
	an = ak
T:
	if base.B2i32(bL == 0)|base.B2i32(an == 0) != 0 {
		goto U
	}
	T = F
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		v = q
		w = d
		x = c
		y = E
		z = r
		A = 2
		goto a
	}
	G = aq
	goto w
X:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aq = 0
	goto d
O:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	F = bI
	am = bJ
	goto P
Q:
	S = am
	goto R
S:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	an = bS
	goto T
U:
	m.StepsLeft = b - 1
	bT = Fn4561(m, F)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto X
	}
	T = bT
	goto V
W:
	if T < 0 {
		U = S
		goto e
	}
	ao = T & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[10]))
	if bW <= ao {
		U = 0
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[11])))
	U = bX
e:
	aq = U
	goto d
x:
	ar = 0
	b9 = m.G1
	if b9 == 2 {
		goto Y
	}
	s = Q
	V = q
	t = r
	H = c
	W = G
	X = ar
Z:
	ck = m.G1
	if ck == 2 {
		goto aa
	}
	u = ar
ab:
	cr = m.G1
	as = 0
	if base.B2i32(cr == as)|base.B2i32(u == as) != 0 {
		goto ac
	}
	k = X
ad:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	g = t
af:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(u == 2) != 0 {
		goto ag
	}
ah:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(u == 3) != 0 {
		goto ai
	}
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
f:
	cO = m.G1
	if cO == 1 {
		v = q
		w = d
		x = c
		y = G
		z = r
		A = 3
		goto a
	}
	goto y
Y:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = ce
	V = cj
	t = cf
	H = cg
	W = ch
	X = ci
	goto Z
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = K
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	goto f
aa:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto ab
ac:
	m.StepsLeft = b - 1
	cs = Fn11566(m)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		I = t
		J = X
		K = 0
		goto b
	}
	k = cs
	goto ad
ae:
	m.StepsLeft = b - 1
	cv = Fn11933(m, k, V, t, H)
	a = m.M
	b = m.StepsLeft
	at = 1
	cw = m.G1
	if cw == at {
		I = t
		J = k
		K = at
		goto b
	}
	g = cv
	goto af
ag:
	m.StepsLeft = b - 1
	cy = Fn11935(m, g)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		I = g
		J = k
		K = 2
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn12282(m, s, g, H, W)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		I = g
		J = k
		K = 3
		goto b
	}
	goto aj
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if cD == 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn11934(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11568(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
al:
	m.StepsLeft = b - 1
	cE = Fn11888(m, g)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		goto an
	}
	aE = 25769803776
ao:
	*(*int64)(unsafe.Add(a, uint32(s))) = aE
	goto am
an:
	aE = 0
	goto ao
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch cQ - 2 {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
g:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	au = 0
	av = c + 32
	cU = *(*int32)(unsafe.Add(a, uint32(av)))
	if cU != 0 {
		goto ar
	}
	aA = 0
as:
	cY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, cY, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = base.B2i32(c0 == 0)
	L = cZ
	goto A
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, cT)
	a = m.M
	b = m.StepsLeft
	goto g
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, cR, cS)
	a = m.M
	b = m.StepsLeft
	goto g
ar:
	Y = au
	aw = au
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ax = cV + Y
	cW = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	Fn5800(m, cW, cX<<3)
	a = m.M
	b = m.StepsLeft
	ay = aw + 1
	az = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(ay) < uint32(az) {
		Y = Y + 12
		aw = ay
		goto at
	}
	aA = az * 12
	goto as
B:
	aB = c1
	goto C
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 4) != 0 {
		goto au
	}
av:
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	goto E
au:
	c3 = m.G1
	if c3 == 2 {
		goto ax
	}
	aa = L
ay:
	da = m.G1
	db = m.G1
	if db == 2 {
		goto az
	}
	aC = 0
aA:
	if base.B2i32(da == 0)|base.B2i32(aC == 0) != 0 {
		goto aB
	}
aC:
	dj = m.G1
	if dj == 0 {
		goto aD
	}
aE:
	du = m.G1
	if du == 1 {
		v = Z
		w = d
		x = L
		y = G
		z = r
		A = 4
		goto a
	}
	goto av
ax:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aa = c9
	goto ay
aF:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + aD
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + aD
	goto aE
az:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5234(m, aa, 6, 10)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
}
func Fn12273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5614(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12280(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4561(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[11])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12291(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5800(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5800(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11595(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5800(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5800(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5234(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, F, G, H, I, h, J, K, L, N, i, e, j, s, O int32
	var P, Q, R, S, T, U, q, V, W, t, d, u, X, k, Y, v int32
	var Z, aa, f, ab, l, w, ac, ad, n, ae, af, x, ag, g, ah, y int32
	var ai, r, aj, z, c, ak, A, B, al, am, an, ao, ap, aq, o, ar int32
	var as, at int32
	var C, D int64
	p = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	i = l0
	e = l1
	j = l2
	s = p
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	q = p
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	d = s
	u = p
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	k = e
k:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(q == v) != 0 {
		goto l
	}
	f = k
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	w = f
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	n = w
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	g = n
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	y = g
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
w:
	r = y
b:
	aj = m.G1
	if aj != 0 {
		goto x
	}
	z = -1
y:
	c = z
a:
	ak = m.G1
	if ak == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = J
	e = K
	j = L
	s = N
	goto e
c:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = b
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	q = U
	goto g
h:
	W = m.G0
	t = W - 32
	m.G0 = t
	d = t
	u = e - 1
	goto i
j:
	switch u {
	case 0:
		c = e
		goto a
	case 1:
		goto A
	case 2:
	case 3:
		w = e
		goto o
	default:
		y = e
		goto u
	}
	k = d + 8
	goto k
A:
	c = 0
	goto a
l:
	m.StepsLeft = b - 1
	Z = Fn12455(m, i, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = k
		B = 0
		goto c
	}
	f = Z
	goto m
n:
	if f != 0 {
		goto B
	}
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	D = C & 64
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if C&16386 != 0 {
		goto C
	}
	if D != 0 {
		goto D
	}
	c = l | 134217728
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[48])) = f
	r = f
	goto b
C:
	if D == 0 {
		c = l | 67108864
		goto a
	}
	c = l | 335544320
	goto a
D:
	c = l | 268435456
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j + 4
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	n = ad & 4095
	goto q
r:
	m.StepsLeft = b - 1
	af = Fn12456(m, i, n)
	a = m.M
	b = m.StepsLeft
	x = 1
	ag = m.G1
	if ag == x {
		A = n
		B = x
		goto c
	}
	g = af
	goto s
t:
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[48])) = g
		r = g
		goto b
	}
	c = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[48])) = 28
	goto w
x:
	z = r
	goto y
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn12427(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, z, A, B, C, D, i, E, F, G, h, b, o, H, I, J int32
	var K, L, N, O, p, P, Q, q, c, R, r, S, T, j, U, g int32
	var V, s, W, k, X, Y, Z, aa, ab, ac, l, ad, ae, af int32
	var d, ag, ah, ai, aj, t, f, u, v, w, x, y, ak, al, am int64
	n = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	b = l1
	o = n
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	p = n
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	c = o
g:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(p == r) != 0 {
		goto h
	}
	j = h
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h = E
	b = F
	o = G
	goto c
k:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 12
	m.StepsLeft = e
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = O
	goto e
f:
	Q = m.G0
	q = Q + -64
	m.G0 = q
	c = q
	goto g
h:
	m.StepsLeft = e - 1
	S = Fn12457(m, h, c)
	a = m.M
	e = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto k
	}
	j = S
	goto i
j:
	if j != 0 {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	t = *(*int64)(unsafe.Add(a, uint32(c)+56))
	f = 1000000000
	u = base.I64_div_u_s(t, f)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+48))
	w = base.I64_div_u_s(v, f)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	y = base.I64_div_u_s(x, f)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	ak = x - y*f
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(ak)
	al = v - w*f
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(al)
	am = t - u*f
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(am)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = (V - 2) & 255
	if 5 < uint32(s) {
		k = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = W
	k = g
a:
	m.G0 = c - -64
	m.StepsLeft = e
	return k
l:
	*(*int32)(unsafe.Add(a, _consts[48])) = j
	k = -1
	goto a
}
