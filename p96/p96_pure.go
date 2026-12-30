package p96

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p86"
	"math"
	"unsafe"
)

func Fn990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, bd, be, bf, bg, bh, i, bi, bj, bk, bl, bm, bn, b, c, J int32
	var aw, u, ax, bo, bp, bq, br, bs, bt, bu, o, bv, bw, ay, bx, j int32
	var p, f, by, az, bz, aA, bA, aB, bB, bC, q, bD, K, bE, bF, aC int32
	var aD, v, bG, aE, bH, w, L, N, aF, bI, O, aG, P, aH, Q, bJ int32
	var bK, r, bL, bM, aI, bN, bO, R, bP, x, aJ, bQ, aK, aL, bR, aM int32
	var S, y, bS, aN, T, z, A, bT, bU, aO, bV, B, bW, U, V, W int32
	var bX, X, Y, bY, h, C, Z, bZ, aP, aa, b0, aQ, ab, g, ac, b1 int32
	var b2, b3, ad, b4, aR, aS, ae, af, b5, aT, aU, b6, ag, ah, b7, D int32
	var E, ai, aV, b8, aj, aW, ak, aX, al, b9, ca, s, cb, cc, aY, cd int32
	var ce, am, cf, an, aZ, ao, cg, ap, ch, ci, aq, cj, a0, ar, ck, a1 int32
	var as, cl, at, a2, a3, k, a4, cm, cn, a5, co, cp, a6, cq, cr, a7 int32
	var a8, cs, ct, au, a9, cu, cv, av, cw, ba, e, cx, F, G, H, I int32
	var cy, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, bb, bc, n, cJ, cK, cL, cM int64
	t = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	b = l0
	c = l1
	J = l2
	aw = t
	u = t
	ax = t
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	o = t
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	j = J
	p = aw
	f = ax
l:
	by = m.G1
	if j != 0 {
		goto m
	}
	az = 1
n:
	if az != 0 {
		goto o
	}
	S = j
	y = p
p:
	bS = m.G1
	if y != 0 {
		goto q
	}
	aN = 1
r:
	if aN == 0 {
		U = S
		V = y
		W = u
		goto c
	}
	T = S
	z = y
	A = u
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = T
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	U = B
	V = z
	W = A
c:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	h = U
	C = V
	Z = W
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	ab = h
	g = C
	ac = Z
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ad = ab
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	ae = ad
	af = ac
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	ag = ae
	ah = af
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	ao = ag
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aq = g
J:
	cj = m.G1
	if cj == 0 {
		e = aq
		goto a
	}
	a0 = ao
	ar = aq
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	a1 = a0
	as = ar
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	k = a1
	a4 = as
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	au = k
	a9 = a4
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	e = a9
a:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bi
	c = bn
	J = bj
	aw = bk
	u = bl
	ax = bm
	goto h
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = I
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = d
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	o = bu
	goto j
k:
	bw = m.G0
	ay = bw - 48
	m.G0 = ay
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = base.B2i32(J == 0)
	p = bx
	f = ay
	goto l
m:
	az = by
	goto n
o:
	bz = m.G1
	if p != 0 {
		goto U
	}
	aA = 1
V:
	if aA == 0 {
		K = j
		goto d
	}
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(o == aB) != 0 {
		goto W
	}
	q = j
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	K = q
d:
	bE = m.G1
	if bE != 0 {
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = bF
aa:
	aD = K
	v = aC
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	S = aD
	y = v
	goto p
U:
	aA = bz
	goto V
W:
	m.StepsLeft = d - 1
	bB = Fn1348(m, b)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		F = j
		G = p
		H = u
		I = 0
		goto b
	}
	q = bB
	goto X
Y:
	if q != 0 {
		K = q
		goto d
	}
	aD = q
	v = 0
	goto ab
Z:
	aC = p
	goto aa
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aE == bH {
		goto ad
	}
	x = aE
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aJ
	cH = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aL = aK + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = base.B2i32(bR == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	T = aM
	z = aL
	A = aJ
	goto s
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ad:
	w = b + 208
	L = b + 216
	N = b + 212
	aF = 0
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = bI - O
	if 1073741822 < aG {
		R = aF
		goto e
	}
	P = 1
	aH = aG << (uint(P) % 32)
	if uint32(aH) <= uint32(P) {
		goto ag
	}
	Q = aH
ah:
	if O != 0 {
		goto ai
	}
	m.StepsLeft = d - 1
	bK = Fn12589(m, Q)
	a = m.M
	d = m.StepsLeft
	r = bK
aj:
	if r == 0 {
		R = aF
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(L))) = r + (bL - bM)
	aI = 1
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r + (bN-bO)<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	R = aI
e:
	if R == 0 {
		goto af
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	x = bP
	goto ae
ag:
	Q = P
	goto ah
ai:
	m.StepsLeft = d - 1
	bJ = Fn12595(m, O, Q)
	a = m.M
	d = m.StepsLeft
	r = bJ
	goto aj
q:
	aN = bS
	goto r
t:
	m.StepsLeft = d - 1
	bU = Fn1348(m, b)
	a = m.M
	d = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		F = T
		G = z
		H = A
		I = aO
		goto b
	}
	B = bU
	goto u
v:
	if B != 0 {
		U = B
		V = z
		W = A
		goto c
	}
	e = 0
	goto a
w:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Y == X {
		e = X
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = Y
	C = X
	Z = bY - 9
	goto x
y:
	switch Z {
	case 0:
		k = h
		a4 = C
		goto O
	default:
		au = h
		a9 = C
		goto Q
	case 7:
	}
	cI = *(*int64)(unsafe.Add(a, uint32(h)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	ab = aQ
	g = aa
	ac = aP
	goto z
A:
	m.StepsLeft = d - 1
	b2 = Fn1348(m, b)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		F = ab
		G = g
		H = ac
		I = 2
		goto b
	}
	ad = b2
	goto B
C:
	if ad == 0 {
		e = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aR == 0 {
		e = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = aS
	af = base.B2i32(17 < uint32(aS))
	goto D
E:
	if af == 0 {
		goto ak
	}
al:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ag = aU
	ah = base.B2i32(aU != b6)
	goto F
ak:
	aT = int32(1) << (uint(ae) % 32) & 197120
	if aT != 0 {
		a1 = aT
		as = g
		goto M
	}
	goto al
G:
	if ah == 0 {
		goto am
	}
	an = ag
an:
	*(*int32)(unsafe.Add(a, uint32(an))) = 13
	aZ = an + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	ao = aZ
	goto H
am:
	D = b + 192
	E = b + 200
	ai = b + 196
	aV = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = b8 - aj
	if 1073741822 < aW {
		am = aV
		goto f
	}
	ak = 1
	aX = aW << (uint(ak) % 32)
	if uint32(aX) <= uint32(ak) {
		goto ao
	}
	al = aX
ap:
	if aj != 0 {
		goto aq
	}
	m.StepsLeft = d - 1
	ca = Fn12589(m, al)
	a = m.M
	d = m.StepsLeft
	s = ca
ar:
	if s == 0 {
		am = aV
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s + (cb - cc)
	aY = 1
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s + (cd-ce)<<(uint(aY)%32)
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	am = aY
f:
	if am == 0 {
		a0 = E
		ar = g
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	an = cf
	goto an
ao:
	al = ak
	goto ap
aq:
	m.StepsLeft = d - 1
	b9 = Fn12595(m, aj, al)
	a = m.M
	d = m.StepsLeft
	s = b9
	goto ar
I:
	ap = 1
	m.StepsLeft = d - 1
	ch = Fn988(m, b, c, ap, ap)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == ap {
		F = ao
		G = g
		H = ah
		I = 3
		goto b
	}
	aq = ch
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = ar
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 13
	m.StepsLeft = d - 1
	at = Fn12589(m, 1)
	a = m.M
	d = m.StepsLeft
	if at != 0 {
		a2 = 0
		*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(a2)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		bb = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bb
		a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a3
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = bb
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
		bc = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = as
	goto a
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a5 = cn - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = co - 12
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	cq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cJ
	cr = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7 + 40
	a8 = 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs + a8
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(ct == 2)
	e = a8
	goto a
R:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	av = cv - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = av
	cw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+24))
	cL = *(*int64)(unsafe.Add(a, uint32(au)+16))
	cM = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16861553
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16780611
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	goto S
T:
	m.G0 = f + 48
	m.StepsLeft = d
	return e
}
func Fn1816(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dU, dV, dW, dX, dY, I, dZ, d0, d1, d2, d3, c, bU, bV, v int32
	var bW, d4, d5, d6, d7, d8, d9, ea, d, eb, ec, bX, bY, al, am, w int32
	var ed, bZ, ee, b0, J, ef, eg, eh, ei, ej, K, ek, el, em, en, eo int32
	var an, b1, b2, b3, b4, ep, eq, er, es, et, eu, ev, ao, ew, ex, b5 int32
	var b6, b7, aY, ey, ez, L, N, O, ap, eA, b8, aq, eB, b9, eC, eD int32
	var P, eE, ca, x, cb, eF, cc, ar, eG, eH, cd, eI, y, eJ, aZ, eK int32
	var as, eL, eM, a0, eN, eO, ce, eP, a1, a2, a3, a4, eQ, eR, eS, eT int32
	var eU, eV, Q, eW, eX, eY, cf, eZ, o, e0, cg, e1, e2, ch, a5, e3 int32
	var e4, at, e5, e6, ci, a6, cj, e7, ck, a7, e8, au, p, e9, fa, fb int32
	var a8, cl, fc, av, l, fd, fe, aw, ff, cm, fg, fh, fi, fj, fk, cn int32
	var fl, fm, r, z, fn, fo, fp, fq, fr, fs, ft, co, fu, cp, fv, fw int32
	var cq, fx, fy, fz, fA, fB, fC, fD, fE, cr, fF, fG, fH, cs, ct, fI int32
	var cu, fJ, fK, cv, cw, ax, fL, s, fM, fN, fO, cx, fP, fQ, ay, fR int32
	var fS, az, fT, fU, fV, fW, aA, fX, fY, fZ, aB, cy, cz, cA, a9, ba int32
	var f0, R, f1, f2, f3, f4, f5, S, f6, f7, f8, f9, ga, aC, cB, cC int32
	var cD, cE, gb, gc, gd, ge, gf, gg, gh, aD, gi, gj, cF, cG, cH, bb int32
	var gk, gl, T, U, V, aE, gm, cI, aF, gn, cJ, gp, gq, W, gr, cK int32
	var A, cL, gs, cM, aG, gt, gu, cN, gv, B, gw, bc, gx, aH, gy, gz int32
	var bd, gA, gB, cO, gC, be, bf, bg, bh, gD, gE, gF, gG, gH, gI, X int32
	var gJ, gK, gL, cP, gM, k, gN, cQ, gO, cR, cS, gP, bi, cT, Y, gQ int32
	var cU, cV, bj, gR, gS, gT, bk, cW, gU, cX, cY, gV, bl, gW, cZ, c0 int32
	var c1, c2, bm, aI, bn, aJ, gX, bo, gY, aK, bp, gZ, bq, g0, g1, g2 int32
	var g3, g4, c3, g5, g6, Z, c4, g7, g8, g9, ha, hb, hc, hd, br, he int32
	var hf, c5, aa, c6, hg, hh, c7, hi, hj, hk, hl, bs, hm, c8, hn, ho int32
	var c9, da, hp, hq, hr, hs, ht, hu, db, hv, hw, hx, hy, hz, C, bt int32
	var bu, bv, hA, ab, hB, hC, hD, hE, hF, ac, hG, hH, hI, hJ, hK, aL int32
	var dc, dd, de, df, hL, hM, hN, hO, hP, hQ, hR, aM, hS, hT, dg, dh int32
	var di, bw, hU, hV, ad, ae, af, aN, hW, dj, aO, hX, dk, hY, hZ, ag int32
	var h0, dl, D, dm, h1, dn, aP, h2, h3, do, h4, E, h5, bx, h6, aQ int32
	var h7, h8, by, h9, ia, dp, ib, bz, bA, bB, bC, ic, id, ie, ig, ih int32
	var ii, ah, ij, ik, il, dq, im, q, in, dr, io, ip, ds, t, bD, aR int32
	var dt, iq, bE, du, ir, ai, bF, is, it, iu, bG, dv, iv, iw, dw, ix int32
	var u, aS, n, aT, iy, aU, iz, iA, iB, iC, iD, bH, iE, iF, iG, j int32
	var dx, dy, iH, iI, iJ, iK, iL, iM, iN, dz, iO, dA, aV, bI, dB, iP int32
	var dC, dD, bJ, aW, iQ, dE, bK, iR, dF, iS, iT, bL, iU, iV, iW, iX int32
	var dG, dH, F, bM, iY, dI, iZ, bN, dJ, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, bO, i9, ja, jb, aj, jc, bP, jd, dK, bQ, bR, je, bS, bT int32
	var jf, dL, G, dM, jg, jh, ji, jj, dN, dO, dP, dQ, aX, dR, jk, dS int32
	var jl, jm, dT, jn, jo, e, f, g, h, i, jp, jq, jr, js, jt, ju int32
	var ak, jv, jw, jx int32
	H = 0
	dU = m.G1
	if dU == 2 {
		goto s
	}
	c = l0
	bU = H
	bV = H
	v = H
	bW = H
t:
	d4 = m.G1
	if d4 == 2 {
		goto u
	}
	d = H
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	al = bU
	am = bV
	w = bW
x:
	ed = m.G1
	if al != 0 {
		goto y
	}
	bZ = 1
z:
	if bZ != 0 {
		goto A
	}
	a5 = am
B:
	e3 = m.G1
	if e3 == 0 {
		goto C
	}
	at = al
D:
	e5 = m.G1
	if e5 == 0 {
		goto E
	}
	au = at
	p = a5
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	av = au
	l = v
H:
	fd = m.G1
	if fd == 0 {
		goto I
	}
	aw = av
J:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	cu = p
L:
	fJ = m.G1
	if fJ == 0 {
		goto M
	}
	cv = cu
N:
	cw = aw
	ax = cv
O:
	fL = m.G1
	if fL != 0 {
		goto P
	}
	s = w + 12
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	cx = ax
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	ay = cx
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
	az = ay
W:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	aA = az
aa:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	cz = s
	cA = aA
ae:
	a9 = cz
	ba = cA
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	k = ba
ah:
	gN = m.G1
	if gN == 0 {
		goto ai
	}
	cT = a9
	Y = k
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	bj = cT
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	c0 = bj
	c1 = Y
	c2 = l
ap:
	bm = c
	aI = c0
	bn = c1
	aJ = c2
i:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	aK = bm
	bp = bn
ar:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
at:
	hz = m.G1
	if hz == 0 {
		goto au
	}
	C = aK
	bt = aI
	bu = bp
	bv = aJ
av:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
	q = bu
ax:
	in = m.G1
	if in == 0 {
		goto ay
	}
	t = C
	bD = bt
	aR = q
	dt = bv
az:
	iq = m.G1
	if iq == 0 {
		goto aA
	}
	ai = bD
	bF = dt
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	u = t
	aS = ai
	n = aR
	aT = bF
j:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	bP = aT
aG:
	jd = m.G1
	if jd == 0 {
		goto aH
	}
	bQ = aS
	bR = bP
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	G = bQ
	dM = bR
aK:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	ji = m.G1
	if ji != 0 {
		goto aN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = 16384
	if dN <= G {
		goto aO
	}
	dO = G
aP:
	dP = jj
	dQ = dO
aQ:
	aX = dP
	dR = dQ
aR:
	jk = m.G1
	if jk == 0 {
		goto aS
	}
b:
	jo = m.G1
	if jo == 0 {
		goto aT
	}
aU:
	m.StepsLeft = b
	return
s:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = dZ
	bU = d3
	bV = d2
	v = d0
	bW = d1
	goto t
a:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = i
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = w
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	m.StepsLeft = b
	return
u:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	d = ea
	goto v
w:
	ec = m.G0
	bX = ec - 16
	m.G0 = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = base.B2i32(bY != 2)
	am = bY
	w = bX
	goto x
y:
	bZ = ed
	goto z
A:
	ee = m.G1
	b0 = 0
	if base.B2i32(ee == b0)|base.B2i32(d == b0) != 0 {
		goto aV
	}
	o = am
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	a5 = o
	goto B
aV:
	J = 0
	ef = m.G1
	if ef == 2 {
		goto aY
	}
	an = 1024
	b1 = J
	b2 = J
	b3 = J
	b4 = J
aZ:
	ep = m.G1
	if ep == 2 {
		goto a0
	}
	ao = J
a1:
	ew = m.G1
	if ew == 0 {
		goto a2
	}
	L = b1
	N = b2
	O = b3
	ap = b4
a3:
	eA = m.G1
	if eA == 0 {
		goto a4
	}
	aq = an
a5:
	eB = m.G1
	b9 = 0
	if base.B2i32(eB == b9)|base.B2i32(ao == b9) != 0 {
		goto a6
	}
	P = L
a7:
	eE = m.G1
	if eE == 0 {
		goto a8
	}
	x = aq
	cb = P
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	ar = cb
bb:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ao == 1) != 0 {
		goto bc
	}
	y = ar
bd:
	eJ = m.G1
	if eJ == 0 {
		goto be
	}
	aZ = N
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ao == 2) != 0 {
		goto bg
	}
	a0 = x
bh:
	eN = m.G1
	if eN == 0 {
		goto bi
	}
bj:
	ce = y
bk:
	eP = m.G1
	if eP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = m.G1
	if eZ == 1 {
		e = c
		f = al
		g = am
		h = v
		i = 0
		goto a
	}
	o = cf
	goto aW
aY:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	el = *(*int32)(unsafe.Add(a, uint32(K)+8))
	em = *(*int32)(unsafe.Add(a, uint32(K)+12))
	en = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = ek
	b1 = eo
	b2 = el
	b3 = em
	b4 = en
	goto aZ
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a4
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ap
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	cf = 0
	goto k
a0:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ao = ev
	goto a1
a2:
	ex = m.G0
	b5 = ex - 16
	m.G0 = b5
	b6 = an + 17
	b7 = 24
	if uint32(b7) < uint32(b6) {
		goto bm
	}
	aY = b7
bn:
	m.StepsLeft = b - 1
	ey = Fn5675(m, aY)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.B2i32(ey == 0)
	N = aY
	O = b5
	ap = ez
	goto a3
bm:
	aY = b6
	goto bn
a4:
	if L != 0 {
		x = an
		cb = L
		goto a9
	}
	m.StepsLeft = b - 1
	b8 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b8
	aq = b8
	goto a5
a6:
	m.StepsLeft = b - 1
	eC = Fn5521(m, aq, ap, 5, N)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a1 = aq
		a2 = L
		a3 = N
		a4 = 0
		goto f
	}
	P = eC
	goto a7
a8:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(P+16))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = ca
	ce = P
	goto bk
ba:
	m.StepsLeft = b - 1
	cc = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cc
	ar = cc
	goto bb
bc:
	m.StepsLeft = b - 1
	eH = Fn5521(m, ar, ap, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eI = m.G1
	if eI == cd {
		a1 = x
		a2 = ar
		a3 = N
		a4 = cd
		goto f
	}
	y = eH
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aZ = y + 16
	goto bf
bg:
	as = 1
	m.StepsLeft = b - 1
	eL = Fn5723(m, as, x, as, as)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == as {
		a1 = x
		a2 = y
		a3 = aZ
		a4 = 2
		goto f
	}
	a0 = eL
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(eO)
	goto bj
bl:
	m.G0 = O + 16
	cf = ce
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	cg = o + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if e1&32 != 0 {
		goto bo
	}
	ch = cg
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
l:
	goto b
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = e2
	goto bp
C:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = e4 & 16
	goto D
E:
	if at != 0 {
		u = c
		aS = at
		n = a5
		aT = v
		goto j
	}
	e6 = m.G0
	ci = 16
	a6 = e6 - ci
	m.G0 = a6
	m.StepsLeft = b - 1
	cj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cj
	e7 = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.StepsLeft = b - 1
	ck = Fn10684(m, e7)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + ci
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = base.B2i32(base.B2i32(ck != 0) == 0)
	if base.B2i32(ck != 0) == 0 {
		u = c
		aS = e8
		n = a7
		aT = v
		goto j
	}
	au = base.B2i32(a7 == 2)
	p = a7
	goto F
G:
	if au != 0 {
		C = c
		bt = au
		bu = p
		bv = v
		goto av
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = fa - fb
	cl = base.B2i32(a8 < 16384)
	if a8 < 16384 {
		t = c
		bD = a8
		aR = p
		dt = cl
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = fc & 32
	l = cl
	goto H
I:
	if av != 0 {
		cw = av
		ax = p
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = fe
	goto J
K:
	cm = 0
	fg = m.G1
	if fg == 2 {
		goto bq
	}
	r = p
	z = aw
br:
	fn = m.G1
	if fn == 2 {
		goto bs
	}
	co = cm
bt:
	fu = m.G1
	if fu != 0 {
		goto bu
	}
	cp = base.B2i32(r == 0)
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
bx:
	fw = m.G1
	cq = 0
	if base.B2i32(fw == cq)|base.B2i32(co == cq) != 0 {
		goto by
	}
c:
	fy = m.G1
	if fy == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ct = 1
	fI = m.G1
	if fI == ct {
		e = c
		f = aw
		g = p
		h = l
		i = ct
		goto a
	}
	cu = cs
	goto L
bq:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(cn)))
	fm = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	r = fl
	z = fm
	goto br
bA:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = r
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = z
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	cs = 0
	goto m
bs:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	co = ft
	goto bt
bu:
	cp = cm
	goto bv
bw:
	if cp != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = z
	if z == 0 {
		goto c
	}
	if z&3 != 0 {
		goto c
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5526(m, r, z)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bA
	}
	goto c
bz:
	cs = r
	goto m
M:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = fK
	goto N
P:
	s = cw
	goto Q
R:
	m.StepsLeft = b - 1
	fN = Fn5172(m, 462, ax, s)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = s
		g = ax
		h = l
		i = 2
		goto a
	}
	cx = fN
	goto S
T:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ay = fQ & 32
	goto U
V:
	if ay != 0 {
		fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
		az = fS
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	a9 = s
	ba = ay
	goto af
X:
	m.StepsLeft = b - 1
	Fn9432(m, az)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = c
		f = s
		g = az
		h = l
		i = 3
		goto a
	}
	goto Y
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = fW
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9429(m, aA, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = s
		g = aA
		h = l
		i = 4
		goto a
	}
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = base.B2i32(aB != 2)
	if aB != 2 {
		cT = cy
		Y = aB
		goto aj
	}
	cz = cy
	cA = aB
	goto ae
ag:
	R = 0
	f1 = m.G1
	if f1 == 2 {
		goto bB
	}
	aC = 16384
	cB = R
	cC = R
	cD = R
	cE = R
bC:
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aD = R
bE:
	gi = m.G1
	if gi == 0 {
		goto bF
	}
	T = cB
	U = cC
	V = cD
	aE = cE
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	aF = aC
bI:
	gn = m.G1
	cJ = 0
	if base.B2i32(gn == cJ)|base.B2i32(aD == cJ) != 0 {
		goto bJ
	}
	W = T
bK:
	gr = m.G1
	if gr == 0 {
		goto bL
	}
	A = aF
	cL = W
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aG = cL
bO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aD == 1) != 0 {
		goto bP
	}
	B = aG
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	bc = U
bS:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aD == 2) != 0 {
		goto bT
	}
	bd = A
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cO = B
bX:
	gC = m.G1
	if gC == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		e = c
		f = a9
		g = ba
		h = l
		i = 5
		goto a
	}
	k = cP
	goto ah
bB:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 20
	f5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aC = f6
	cB = ga
	cC = f7
	cD = f8
	cE = f9
	goto bC
g:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = bh
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aE
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	cP = 0
	goto n
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aD = gh
	goto bE
bF:
	gj = m.G0
	cF = gj - 16
	m.G0 = cF
	cG = aC + 17
	cH = 24
	if uint32(cH) < uint32(cG) {
		goto bZ
	}
	bb = cH
b0:
	m.StepsLeft = b - 1
	gk = Fn5675(m, bb)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	T = base.B2i32(gk == 0)
	U = bb
	V = cF
	aE = gl
	goto bG
bZ:
	bb = cG
	goto b0
bH:
	if T != 0 {
		A = aC
		cL = T
		goto bM
	}
	m.StepsLeft = b - 1
	cI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cI
	aF = cI
	goto bI
bJ:
	m.StepsLeft = b - 1
	gp = Fn5521(m, aF, aE, 5, U)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		be = aF
		bf = T
		bg = U
		bh = 0
		goto g
	}
	W = gp
	goto bK
bL:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(W+16))) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cK
	cO = W
	goto bX
bN:
	m.StepsLeft = b - 1
	cM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cM
	aG = cM
	goto bO
bP:
	m.StepsLeft = b - 1
	gu = Fn5521(m, aG, aE, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gv = m.G1
	if gv == cN {
		be = A
		bf = aG
		bg = U
		bh = cN
		goto g
	}
	B = gu
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = A
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	bc = B + 16
	goto bS
bT:
	aH = 1
	m.StepsLeft = b - 1
	gy = Fn5723(m, aH, A, aH, aH)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == aH {
		be = A
		bf = B
		bg = bc
		bh = 2
		goto g
	}
	bd = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(gB)
	goto bW
bY:
	m.G0 = V + 16
	cP = cO
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	cQ = k + 16
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cR = 0
	cS = base.B2i32(gO&32 == cR)
	if cS == cR {
		goto b1
	}
	bi = cQ
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi
	if k == 0 {
		goto o
	}
	if k&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
o:
	bm = k
	aI = bi
	bn = k
	aJ = cS
	goto i
b1:
	gP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bi = gP
	goto b2
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cV = base.B2i32(cU == 16384)
	if cU == 16384 {
		bm = c
		aI = cV
		bn = Y
		aJ = l
		goto i
	}
	bj = cV
	goto al
am:
	m.StepsLeft = b - 1
	Fn9486(m, Y, 16384)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = c
		f = bj
		g = Y
		h = l
		i = 6
		goto a
	}
	goto an
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = bk + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	cX = 0
	cY = base.B2i32(gU&32 == cX)
	if cY == cX {
		goto b3
	}
	bl = cW
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	gW = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cZ = bl + gW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cZ
	c0 = bl
	c1 = cZ
	c2 = cY
	goto ap
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(cW)))
	bl = gV
	goto b4
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gY = base.B2i32(bo == 0)
	if bo == 0 {
		goto b
	}
	aK = bo
	bp = gY
	goto ar
as:
	bq = 0
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	Z = aK
	c4 = bq
b6:
	g7 = m.G1
	if g7 == 2 {
		goto b7
	}
	br = bq
b8:
	he = m.G1
	if he == 0 {
		goto b9
	}
	aa = c4
	c6 = bq
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
cc:
	hh = m.G1
	c7 = 0
	if base.B2i32(hh == c7)|base.B2i32(br == c7) != 0 {
		goto cd
	}
ce:
	hj = m.G1
	if hj == 0 {
		goto cf
	}
cg:
	hk = m.G1
	if hk == 0 {
		goto ch
	}
	bs = aa
ci:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(br == 1) != 0 {
		goto cj
	}
ck:
	ho = m.G1
	if ho == 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 1 {
		e = aK
		f = aI
		g = bp
		h = aJ
		i = 7
		goto a
	}
	goto at
b5:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g6 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	Z = g5
	c4 = g6
	goto b6
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = da
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(db))) = Z
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c9
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	goto cm
b7:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	br = hd
	goto b8
b9:
	hf = m.G0
	c5 = hf - 16
	m.G0 = c5
	aa = c5
	c6 = base.B2i32(4294967287 < uint32(Z-9))
	goto ca
cb:
	if c6 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4989(m, 16906043, aa)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		c9 = aa
		da = 0
		goto p
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	hl = Fn5140(m)
	a = m.M
	b = m.StepsLeft
	bs = hl
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5165(m, bs, Z)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hn = m.G1
	if hn == c8 {
		c9 = bs
		da = c8
		goto p
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ab = 0
	hB = m.G1
	if hB == 2 {
		goto cn
	}
	aL = 16384
	dc = ab
	dd = ab
	de = ab
	df = ab
co:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	aM = ab
cq:
	hS = m.G1
	if hS == 0 {
		goto cr
	}
	ad = dc
	ae = dd
	af = de
	aN = df
cs:
	hW = m.G1
	if hW == 0 {
		goto ct
	}
	aO = aL
cu:
	hX = m.G1
	dk = 0
	if base.B2i32(hX == dk)|base.B2i32(aM == dk) != 0 {
		goto cv
	}
	ag = ad
cw:
	h0 = m.G1
	if h0 == 0 {
		goto cx
	}
	D = aO
	dm = ag
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
	aP = dm
cA:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aM == 1) != 0 {
		goto cB
	}
	E = aP
cC:
	h5 = m.G1
	if h5 == 0 {
		goto cD
	}
	bx = ae
cE:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aM == 2) != 0 {
		goto cF
	}
	by = D
cG:
	h9 = m.G1
	if h9 == 0 {
		goto cH
	}
cI:
	dp = E
cJ:
	ib = m.G1
	if ib == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	im = m.G1
	if im == 1 {
		e = C
		f = bt
		g = bu
		h = bv
		i = 8
		goto a
	}
	q = dq
	goto ax
cn:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 20
	hF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ac)))
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aL = hG
	dc = hK
	dd = hH
	de = hI
	df = hJ
	goto co
h:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bC
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aN
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	dq = 0
	goto q
cp:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aM = hR
	goto cq
cr:
	hT = m.G0
	dg = hT - 16
	m.G0 = dg
	dh = aL + 17
	di = 24
	if uint32(di) < uint32(dh) {
		goto cL
	}
	bw = di
cM:
	m.StepsLeft = b - 1
	hU = Fn5675(m, bw)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = base.B2i32(hU == 0)
	ae = bw
	af = dg
	aN = hV
	goto cs
cL:
	bw = dh
	goto cM
ct:
	if ad != 0 {
		D = aL
		dm = ad
		goto cy
	}
	m.StepsLeft = b - 1
	dj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dj
	aO = dj
	goto cu
cv:
	m.StepsLeft = b - 1
	hY = Fn5521(m, aO, aN, 5, ae)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		bz = aO
		bA = ad
		bB = ae
		bC = 0
		goto h
	}
	ag = hY
	goto cw
cx:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = dl
	dp = ag
	goto cJ
cz:
	m.StepsLeft = b - 1
	dn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dn
	aP = dn
	goto cA
cB:
	m.StepsLeft = b - 1
	h3 = Fn5521(m, aP, aN, 8197, 24)
	a = m.M
	b = m.StepsLeft
	do = 1
	h4 = m.G1
	if h4 == do {
		bz = D
		bA = aP
		bB = ae
		bC = do
		goto h
	}
	E = h3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = D
	*(*int64)(unsafe.Add(a, uint32(E+12))) = 0
	bx = E + 16
	goto cE
cF:
	aQ = 1
	m.StepsLeft = b - 1
	h7 = Fn5723(m, aQ, D, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == aQ {
		bz = D
		bA = E
		bB = bx
		bC = 2
		goto h
	}
	by = h7
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ia)
	goto cI
cK:
	m.G0 = af + 16
	dq = dp
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	dr = q + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if io&32 != 0 {
		goto cN
	}
	ds = dr
cO:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = ds
	if q == 0 {
		goto r
	}
	if q&3 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
r:
	goto b
cN:
	ip = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = ip
	goto cO
aA:
	bE = 16384 - bD
	du = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ir = base.B2i32(bE == du)
	if bE == du {
		goto b
	}
	ai = bE
	bF = ir
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9486(m, aR, ai)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = t
		f = ai
		g = aR
		h = bF
		i = 9
		goto a
	}
	goto aD
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = bG + 16
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if iv&32 != 0 {
		goto cP
	}
	dw = dv
cQ:
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ai
	ix = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dw + ix
	goto b
cP:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = iw
	goto cQ
aF:
	aU = 0
	iz = m.G1
	if iz == 2 {
		goto cR
	}
	j = n
	dx = aU
	dy = aU
cS:
	iH = m.G1
	if iH == 2 {
		goto cT
	}
	dz = aU
cU:
	iO = m.G1
	if iO == 0 {
		goto cV
	}
	aV = dx
	bI = dy
	dB = aU
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	bJ = aV
	aW = bI
cY:
	iQ = m.G1
	if aW != 0 {
		goto cZ
	}
	dE = 1
c0:
	bK = 0
	iR = m.G1
	if base.B2i32(iR == bK)|base.B2i32(dz == bK) != 0 {
		goto c1
	}
	dF = bK
c2:
	if dF != 0 {
		goto c3
	}
	bL = bJ
c4:
	iU = m.G1
	if iU == 0 {
		goto c5
	}
	dG = bL
	dH = aW
c6:
	F = dG
	bM = dH
c7:
	iY = m.G1
	if iY == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jc = m.G1
	if jc == 1 {
		e = u
		f = aS
		g = n
		h = aT
		i = 10
		goto a
	}
	bP = aj
	goto aG
cR:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bH)))
	iF = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	j = iE
	dx = iF
	dy = iG
	goto cS
c9:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = j
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = aW
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 12
	aj = 0
	goto d
cT:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dz = iN
	goto cU
cV:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = dA
	bI = -17
	dB = base.B2i32(uint32(dA&532676608) < 12582912)
	goto cW
cX:
	if dB != 0 {
		F = aV
		bM = bI
		goto c7
	}
	dC = 127
	dD = int32(uint32(aV)>>22) & dC
	bJ = dD
	aW = base.B2i32(dD != dC)
	goto cY
cZ:
	dE = iQ
	goto c0
c1:
	dF = dE
	goto c2
c3:
	m.StepsLeft = b - 1
	iS = Fn4484(m, j)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto c9
	}
	bL = iS
	goto c4
c5:
	m.StepsLeft = b - 1
	iV = Fn4491(m, bL)
	a = m.M
	b = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = iX
	dH = -16 - iW
	goto c6
c8:
	if F&8192 == 0 {
		goto da
	}
	if F&1073745920 != 0 {
		goto db
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aj = i2
	goto d
da:
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	if F&31 != 26 {
		goto e
	}
	if F&118810 == 53274 {
		goto e
	}
	if F&131072 != 0 {
		goto dc
	}
	dI = 1610612736
dd:
	bN = dI
de:
	dJ = 66584576
	if bN&dJ != dJ {
		goto df
	}
	m.StepsLeft = b - 1
	i0 = Fn5517(m, j)
	a = m.M
	b = m.StepsLeft
	aj = i0 + bM
	goto d
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bN = iZ
	goto de
dc:
	dI = 1879048193
	goto dd
df:
	aj = bM + (int32(uint32(bN)>>17)&508 + 12)
	goto d
db:
	i1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aj = i1
	goto d
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bQ = dK
	bR = base.B2i32(uint32(bP-dK) <= 16383)
	goto aI
aJ:
	if bR == 0 {
		aX = n
		dR = 16384
		goto aR
	}
	bS = base.I32_div_s(bQ, int32(2))
	bT = 2048
	jf = base.B2i32(bT < bS)
	if bT < bS {
		goto dg
	}
	dL = bT
dh:
	G = dL
	dM = jf
	goto aK
dg:
	dL = bS
	goto dh
aL:
	m.StepsLeft = b - 1
	Fn9486(m, n, G)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = u
		f = G
		g = n
		h = dM
		i = 11
		goto a
	}
	goto aM
aN:
	dP = n
	dQ = G
	goto aQ
aO:
	dO = dN
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = dR
	dS = aX + 16
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if jl&32 != 0 {
		goto di
	}
	dT = dS
dj:
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = dT + jn
	goto b
di:
	jm = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = jm
	goto dj
aT:
	m.G0 = w + 16
	goto aU
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d2, d3, d4, d5, d6, v, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, c, e, ba, d, z, ce, cf, E, u, t, eh, ei, ej, ek, el int32
	var em, en, f, eo, cg, X, ao, F, O, ep, ch, bb, eq, er, es, et int32
	var eu, ci, ev, ew, ap, cj, ex, ey, ez, eA, eB, eC, eD, ck, eE, cl int32
	var G, cm, eF, eG, eH, cn, eI, eJ, bc, eK, co, eL, eM, eN, eO, eP int32
	var eQ, eR, cp, eS, eT, eU, cq, eV, cr, eW, aq, eX, bd, eY, eZ, e0 int32
	var e1, e2, cs, e3, e4, ar, ct, e5, e6, e7, e8, e9, fa, fb, cu, fc int32
	var cv, H, cw, fd, fe, ff, cx, fg, fh, be, fi, cy, fj, fk, fl, fm int32
	var fn, fo, fp, cz, fq, fr, fs, cA, cB, ft, cC, fu, P, fv, fw, cD int32
	var cE, as, bf, I, fx, Y, cF, bg, bh, bi, fy, fz, fA, cG, Q, fB int32
	var cH, fC, at, bj, bk, g, fD, au, fE, fF, fG, fH, fI, bl, fJ, fK int32
	var fL, A, Z, cI, fM, fN, fO, fP, fQ, fR, fS, bm, fT, R, fU, fV int32
	var cJ, cK, cL, av, aw, fW, bn, cM, fX, cN, fY, fZ, f0, cO, f1, cP int32
	var ax, ay, f2, cQ, f3, f4, cR, cS, cT, f5, f6, f7, f8, f9, ga, bo int32
	var gb, gc, gd, cU, ge, h, gf, az, gg, gh, gi, gj, gk, bp, gl, gm int32
	var gn, B, aa, cV, gp, gq, gr, gs, gt, gu, gv, bq, gw, S, gx, gy int32
	var cW, cX, cY, aA, aB, gz, br, cZ, gA, c0, gB, gC, gD, c1, gE, c2 int32
	var aC, aD, gF, c3, gG, gH, c4, c5, c6, gI, gJ, gK, gL, gM, gN, bs int32
	var gO, gP, gQ, c7, gR, C, gS, gT, aE, gU, T, aF, gV, bt, gW, gX int32
	var gY, gZ, g0, bu, g1, g2, g3, aG, c8, c9, g4, g5, g6, g7, g8, g9 int32
	var ha, da, hb, db, aH, J, hc, dc, bv, bw, bx, hd, dd, he, hf, aI int32
	var hg, hh, de, df, dg, hi, dh, hj, di, hk, hl, hm, hn, ho, hp, by int32
	var hq, hr, hs, dj, ht, x, hu, hv, ab, aJ, hw, bz, hx, hy, hz, hA int32
	var hB, bA, hC, hD, hE, aK, dk, dl, hF, hG, hH, hI, hJ, hK, hL, dm int32
	var hM, dn, aL, K, hN, do, bB, bC, bD, hO, dp, hP, hQ, aM, hR, hS int32
	var dq, dr, ds, hT, dt, hU, du, hV, hW, hX, hY, hZ, h0, bE, h1, h2 int32
	var h3, dv, h4, D, h5, h6, h7, ac, h8, L, h9, U, ia, ib, ic, id int32
	var aN, ie, bF, bG, ig, ih, aO, ii, dw, bH, aP, ij, ik, V, il, ad int32
	var im, in, io, ip, iq, bI, ir, is, it, W, dx, dy, iu, iv, iw, ix int32
	var iy, iz, iA, bJ, iB, iC, dz, ae, y, bK, iD, dA, dB, dC, iE, aQ int32
	var aR, iF, dD, iG, iH, iI, dE, iJ, iK, af, aS, iL, iM, iN, iO, dF int32
	var aT, iP, dG, iQ, iR, iS, iT, iU, iV, bL, iW, iX, iY, dH, iZ, aU int32
	var i0, i1, dI, dJ, dK, dL, i2, ag, ah, ai, aj, ak, al, am, an, i3 int32
	var i4, i5, aV, aW, aX, aY, aZ, a0, a1, a2, i6, i7, i8, i9, ja, jb int32
	var jc, jd, a3, je, jf, jg, jh, ji, jj, jk, bM, jl, dM, jm, jn, a4 int32
	var jo, jp, dN, jq, dO, jr, dP, dQ, js, jt, ju, jv, jw, dR, jx, jy int32
	var jz, jA, jB, dS, jC, a5, jD, jE, jF, dT, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, jG, jH, a6, jI, jJ, jK, dU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, jL, jM, a7, jN, jO, jP, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, a8, jY, jZ, j0, j1, j2, j3, j4 int32
	var cc, j5, dV, j6, j7, a9, j8, j9, dW, ka, dX, kb, dY, dZ, kc, kd int32
	var ke, kf, kg, d0, kh, ki, kj, kk, kl, d1, km, cd, kn, ko, kp, i int32
	var j, k, l, n, o, p, q, r, s, kq, kr, ks, kt, ku, kv, w int32
	var kw, kx, ky int32
	N = 0
	d2 = m.G1
	if d2 == 2 {
		goto A
	}
	c = l0
	e = l1
	ba = l2
	d = l3
	z = l4
	ce = N
	cf = N
	E = N
	u = N
	t = N
B:
	eh = m.G1
	if eh == 2 {
		goto C
	}
	f = N
D:
	eo = m.G1
	if eo == 0 {
		goto E
	}
	ao = ba
	F = ce
	O = cf
F:
	ep = m.G1
	ch = 0
	if base.B2i32(ep == ch)|base.B2i32(f == ch) != 0 {
		goto G
	}
	cr = ao
H:
	eW = m.G1
	if eW != 0 {
		goto I
	}
	aq = O + 8
J:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	cC = aq
L:
	fu = m.G1
	if fu != 0 {
		goto M
	}
	P = base.B2i32(c == 0)
N:
	fv = m.G1
	if fv == 0 {
		goto O
	}
	as = P
	bf = z
	I = F
P:
	fx = m.G1
	if fx == 0 {
		goto Q
	}
	bh = bf
	bi = E
R:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
T:
	fA = m.G1
	if fA == 0 {
		goto U
	}
	cG = bh
	Q = bi
V:
	fB = m.G1
	if fB == 0 {
		goto W
	}
	bk = as
	g = cG
X:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	h = bk
Z:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	C = I
ab:
	gS = m.G1
	if gS == 0 {
		goto ac
	}
	T = Q
	aF = u
ad:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	x = aF
af:
	hu = m.G1
	if hu == 0 {
		goto ag
	}
	ab = C
	aJ = t
ah:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	D = aJ
aj:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	ac = ab
al:
	h8 = m.G1
	if h8 != 0 {
		goto am
	}
	L = base.B2i32(ac == 0)
an:
	h9 = m.G1
	if h9 == 0 {
		goto ao
	}
	U = ac
ap:
	ia = m.G1
	if ia == 0 {
		goto aq
	}
ar:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
b:
	id = m.G1
	if id == 0 {
		goto at
	}
	aN = e
au:
	ie = m.G1
	if ie == 0 {
		goto av
	}
	bG = aN
aw:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
ay:
	aO = bG
g:
	ii = m.G1
	if ii == 0 {
		goto az
	}
	bH = aO
	aP = U
aA:
	ij = m.G1
	if ij == 0 {
		goto aB
	}
	V = g
aC:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
	aU = bH
aE:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
aG:
	dI = aU
	dJ = d
	dK = V
	dL = aP
aH:
	i2 = m.G1
	if i2 == 0 {
		goto aI
	}
	ag = dI
	ah = h
	ai = dJ
	aj = dK
	ak = dL
	al = L
	am = x
	an = D
c:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 12) != 0 {
		goto aJ
	}
aK:
	i5 = m.G1
	if i5 == 0 {
		goto aL
	}
	aV = ag
	aW = ah
	aX = ai
	aY = aj
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
aM:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(f == 13) != 0 {
		goto aN
	}
	a5 = c
aO:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 14) != 0 {
		goto aP
	}
aQ:
	jF = m.G1
	if jF == 0 {
		goto aR
	}
	dT = a5
	bN = aV
	bO = aW
	bP = aX
	bQ = aY
	bR = aZ
	bS = a0
	bT = a1
	bU = a2
aS:
	jG = m.G1
	if jG == 0 {
		goto aT
	}
	a6 = dT
aU:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(f == 15) != 0 {
		goto aV
	}
aW:
	jK = m.G1
	if jK == 0 {
		goto aX
	}
	dU = a6
	bV = bN
	bW = bO
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bU
aY:
	jL = m.G1
	if jL == 0 {
		goto aZ
	}
	a7 = dU
a0:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 16) != 0 {
		goto a1
	}
a2:
	jP = m.G1
	if jP == 0 {
		goto a3
	}
	b3 = a7
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	b8 = bZ
	b9 = b0
	ca = b1
	cb = b2
a4:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(f == 17) != 0 {
		goto a5
	}
	cd = b3
a6:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(f == 18) != 0 {
		goto a7
	}
a8:
	kp = m.G1
	if kp == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 40
	d6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(v)))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = d7
	e = eg
	ba = d8
	d = d9
	z = ea
	ce = eb
	cf = ec
	E = ed
	u = ee
	t = ef
	goto B
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = s
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 40
	m.StepsLeft = b
	return 0
C:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	f = en
	goto D
E:
	cg = m.G0
	X = cg - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ba
	ao = X + 12
	F = cg
	O = X
	goto F
G:
	bb = 0
	eq = m.G1
	if eq == 2 {
		goto ba
	}
	ap = ao
	cj = bb
bb:
	ex = m.G1
	if ex == 2 {
		goto bc
	}
	ck = bb
bd:
	eE = m.G1
	if eE == 0 {
		goto be
	}
	G = cj
	cm = bb
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
bh:
	eH = m.G1
	cn = 0
	if base.B2i32(eH == cn)|base.B2i32(ck == cn) != 0 {
		goto bi
	}
	bc = G
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
bl:
	co = bc
bm:
	eL = m.G1
	if eL == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eV = m.G1
	if eV == 1 {
		i = c
		j = e
		k = ao
		l = d
		n = z
		o = F
		p = E
		q = u
		r = t
		s = 0
		goto a
	}
	cr = cq
	goto H
ba:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(ci)))
	ew = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ap = ev
	cj = ew
	goto bb
bo:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ap
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = G
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	cq = 0
	goto h
bc:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ck = eD
	goto bd
be:
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = cl
	cm = base.B2i32(cl == 0)
	goto bf
bg:
	if cm != 0 {
		goto i
	}
	if G&3 != 0 {
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(G)))
	if eG&31 == 5 {
		co = G
		goto bm
	}
i:
	goto bh
bi:
	m.StepsLeft = b - 1
	eI = Fn7537(m, G, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bo
	}
	bc = eI
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc
	goto bl
bn:
	cq = co
	goto h
I:
	aq = cr
	goto J
K:
	bd = 0
	eY = m.G1
	if eY == 2 {
		goto bp
	}
	ar = aq
	ct = bd
bq:
	e5 = m.G1
	if e5 == 2 {
		goto br
	}
	cu = bd
bs:
	fc = m.G1
	if fc == 0 {
		goto bt
	}
	H = ct
	cw = bd
bu:
	fd = m.G1
	if fd == 0 {
		goto bv
	}
bw:
	ff = m.G1
	cx = 0
	if base.B2i32(ff == cx)|base.B2i32(cu == cx) != 0 {
		goto bx
	}
	be = H
by:
	fi = m.G1
	if fi == 0 {
		goto bz
	}
bA:
	cy = be
bB:
	fj = m.G1
	if fj == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cB = 1
	ft = m.G1
	if ft == cB {
		i = c
		j = e
		k = aq
		l = d
		n = z
		o = F
		p = E
		q = u
		r = t
		s = cB
		goto a
	}
	cC = cA
	goto L
bp:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ar = e3
	ct = e4
	goto bq
bD:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ar
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = H
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	cA = 0
	goto j
br:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cu = fb
	goto bs
bt:
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	H = cv
	cw = base.B2i32(cv == 0)
	goto bu
bv:
	if cw != 0 {
		goto k
	}
	if H&3 != 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(H)))
	if fe&31 == 5 {
		cy = H
		goto bB
	}
k:
	goto bw
bx:
	m.StepsLeft = b - 1
	fg = Fn7537(m, H, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bD
	}
	be = fg
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(ar))) = be
	goto bA
bC:
	cA = cy
	goto j
M:
	P = cC
	goto N
O:
	if P != 0 {
		ag = e
		ah = P
		ai = d
		aj = z
		ak = F
		al = E
		am = u
		an = t
		goto c
	}
	if c&3 != 0 {
		ag = e
		ah = P
		ai = d
		aj = z
		ak = F
		al = E
		am = u
		an = t
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	if fw&31 != 12 {
		ag = e
		ah = P
		ai = d
		aj = z
		ak = F
		al = E
		am = u
		an = t
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cE = cD & -2
	as = cD
	bf = cE
	I = cE
	goto P
Q:
	Y = bf
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = base.B2i32(Y == 19316404)
	if Y == 19316404 {
		cG = Y
		Q = cF
		goto V
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if bg != 0 {
		Y = bg
		goto bE
	}
	bh = bg
	bi = cF
	goto R
S:
	m.StepsLeft = b - 1
	Fn4999(m, I, 19316404)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		i = c
		j = e
		k = as
		l = d
		n = bh
		o = I
		p = bi
		q = u
		r = t
		s = 2
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cH = c + 20
	if as&1 == 0 {
		goto bF
	}
	at = cH
bG:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if bj != 0 {
		aV = e
		aW = bj
		aX = d
		aY = at
		aZ = I
		a0 = Q
		a1 = u
		a2 = t
		goto aM
	}
	bk = bj
	g = at
	goto X
bF:
	fC = *(*int32)(unsafe.Add(a, uint32(cH)))
	at = fC
	goto bG
Y:
	au = 0
	fE = m.G1
	if fE == 2 {
		goto bH
	}
	A = e
	Z = au
	cI = au
bI:
	fM = m.G1
	if fM == 2 {
		goto bJ
	}
	bm = au
bK:
	fT = m.G1
	if fT != 0 {
		goto bL
	}
	R = base.B2i32(A == 0)
bM:
	fU = m.G1
	if fU == 0 {
		goto bN
	}
	cL = au
	av = Z
	aw = R
bO:
	fW = m.G1
	if fW == 0 {
		goto bP
	}
bQ:
	fX = m.G1
	cN = 0
	if base.B2i32(fX == cN)|base.B2i32(bm == cN) != 0 {
		goto bR
	}
bS:
	fZ = m.G1
	if fZ == 0 {
		goto bT
	}
bU:
	f0 = m.G1
	if f0 == 0 {
		goto bV
	}
	ax = av
	ay = aw
d:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bm == 1) != 0 {
		goto bW
	}
bX:
	f4 = m.G1
	if f4 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ge = m.G1
	if ge == 1 {
		i = c
		j = e
		k = bk
		l = d
		n = g
		o = I
		p = Q
		q = u
		r = t
		s = 3
		goto a
	}
	h = cU
	goto Z
bH:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 12
	fI = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	fK = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	A = fJ
	Z = fL
	cI = fK
	goto bI
m:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = cT
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = A
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cR
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 12
	cU = 0
	goto l
bJ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bm = fS
	goto bK
bL:
	R = cI
	goto bM
bN:
	if R != 0 {
		ax = Z
		ay = R
		goto d
	}
	if A&3 != 0 {
		ax = Z
		ay = R
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(A)))
	if fV&31 != 12 {
		ax = Z
		ay = R
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cK = cJ & -2
	cL = cK
	av = cJ
	aw = cK
	goto bO
bP:
	bn = cL
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 19316468 {
		goto bU
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if cM != 0 {
		bn = cM
		goto bZ
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4999(m, aw, 19316468)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		cR = av
		cS = aw
		cT = 0
		goto m
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	cO = A + 20
	if av&1 != 0 {
		goto b0
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = f1
b1:
	cU = cP
	goto l
b0:
	cP = cO
	goto b1
bW:
	m.StepsLeft = b - 1
	Fn5000(m, A, 16874482)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	f3 = m.G1
	if f3 == cQ {
		cR = ax
		cS = ay
		cT = cQ
		goto m
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	az = 0
	gg = m.G1
	if gg == 2 {
		goto b2
	}
	B = d
	aa = az
	cV = az
b3:
	gp = m.G1
	if gp == 2 {
		goto b4
	}
	bq = az
b5:
	gw = m.G1
	if gw != 0 {
		goto b6
	}
	S = base.B2i32(B == 0)
b7:
	gx = m.G1
	if gx == 0 {
		goto b8
	}
	cY = az
	aA = aa
	aB = S
b9:
	gz = m.G1
	if gz == 0 {
		goto ca
	}
cb:
	gA = m.G1
	c0 = 0
	if base.B2i32(gA == c0)|base.B2i32(bq == c0) != 0 {
		goto cc
	}
cd:
	gC = m.G1
	if gC == 0 {
		goto ce
	}
cf:
	gD = m.G1
	if gD == 0 {
		goto cg
	}
	aC = aA
	aD = aB
e:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bq == 1) != 0 {
		goto ch
	}
ci:
	gH = m.G1
	if gH == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gR = m.G1
	if gR == 1 {
		i = c
		j = e
		k = h
		l = d
		n = g
		o = I
		p = Q
		q = u
		r = t
		s = 4
		goto a
	}
	C = c7
	goto ab
b2:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bp)))
	gm = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	B = gl
	aa = gn
	cV = gm
	goto b3
o:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = c6
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = B
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = c4
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 12
	c7 = 0
	goto n
b4:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	bq = gv
	goto b5
b6:
	S = cV
	goto b7
b8:
	if S != 0 {
		aC = aa
		aD = S
		goto e
	}
	if B&3 != 0 {
		aC = aa
		aD = S
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(B)))
	if gy&31 != 12 {
		aC = aa
		aD = S
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cX = cW & -2
	cY = cX
	aA = cW
	aB = cX
	goto b9
ca:
	br = cY
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 19316468 {
		goto cf
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(br)+52))
	if cZ != 0 {
		br = cZ
		goto ck
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4999(m, aB, 19316468)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		c4 = aA
		c5 = aB
		c6 = 0
		goto o
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	c1 = B + 20
	if aA&1 != 0 {
		goto cl
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = gE
cm:
	c7 = c2
	goto n
cl:
	c2 = c1
	goto cm
ch:
	m.StepsLeft = b - 1
	Fn5000(m, B, 16874482)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gG = m.G1
	if gG == c3 {
		c4 = aC
		c5 = aD
		c6 = c3
		goto o
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gT = *(*int32)(unsafe.Add(a, uint32(C)))
	if gT == 0 {
		dT = c
		bN = e
		bO = h
		bP = d
		bQ = g
		bR = C
		bS = Q
		bT = u
		bU = t
		goto aS
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		dU = c
		bV = e
		bW = h
		bX = d
		bY = g
		bZ = C
		b0 = aE
		b1 = u
		b2 = t
		goto aY
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if gU != 0 {
		b3 = c
		b4 = e
		b5 = h
		b6 = d
		b7 = g
		b8 = C
		b9 = aE
		ca = u
		cb = t
		goto a4
	}
	T = aE
	aF = O + 12
	goto ad
ae:
	bt = 0
	gW = m.G1
	if gW == 2 {
		goto cn
	}
	aG = aF
	c8 = bt
	c9 = bt
co:
	g4 = m.G1
	if g4 == 2 {
		goto cp
	}
	da = bt
cq:
	hb = m.G1
	if hb == 0 {
		goto cr
	}
	aH = c8
	J = c9
cs:
	hc = m.G1
	if hc == 0 {
		goto ct
	}
	bx = aH
cu:
	hd = m.G1
	dd = 0
	if base.B2i32(hd == dd)|base.B2i32(da == dd) != 0 {
		goto cv
	}
	aI = J
cw:
	hg = m.G1
	if hg == 0 {
		goto cx
	}
	de = bx
cy:
	df = de
	dg = aI
cz:
	hi = m.G1
	if hi == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ht = m.G1
	if ht == 1 {
		i = c
		j = e
		k = h
		l = d
		n = g
		o = C
		p = T
		q = aF
		r = t
		s = 5
		goto a
	}
	x = dj
	goto af
cn:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 12
	g0 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aG = g1
	c8 = g3
	c9 = g2
	goto co
cB:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aG
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bx
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	dj = 0
	goto p
cp:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	da = ha
	goto cq
cr:
	db = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = base.B2i32(db == 0)
	J = db
	goto cs
ct:
	if aH != 0 {
		bw = aH
		goto q
	}
	dc = J & 3
	if dc != 0 {
		bw = dc
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if bv&31 == 5 {
		df = bv
		dg = J
		goto cz
	}
	bw = bv
q:
	bx = bw
	goto cu
cv:
	m.StepsLeft = b - 1
	he = Fn7537(m, J, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto cB
	}
	aI = he
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI
	hh = *(*int32)(unsafe.Add(a, uint32(aI)))
	de = hh
	goto cy
cA:
	dh = dg + 16
	if df&8192 != 0 {
		goto cC
	}
	di = dh
cD:
	dj = di
	goto p
cC:
	hj = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = hj
	goto cD
ag:
	hv = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = hv
	aJ = O + 8
	goto ah
ai:
	bz = 0
	hx = m.G1
	if hx == 2 {
		goto cE
	}
	aK = aJ
	dk = bz
	dl = bz
cF:
	hF = m.G1
	if hF == 2 {
		goto cG
	}
	dm = bz
cH:
	hM = m.G1
	if hM == 0 {
		goto cI
	}
	aL = dk
	K = dl
cJ:
	hN = m.G1
	if hN == 0 {
		goto cK
	}
	bD = aL
cL:
	hO = m.G1
	dp = 0
	if base.B2i32(hO == dp)|base.B2i32(dm == dp) != 0 {
		goto cM
	}
	aM = K
cN:
	hR = m.G1
	if hR == 0 {
		goto cO
	}
	dq = bD
cP:
	dr = dq
	ds = aM
cQ:
	hT = m.G1
	if hT == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h4 = m.G1
	if h4 == 1 {
		i = c
		j = e
		k = h
		l = d
		n = g
		o = ab
		p = T
		q = x
		r = aJ
		s = 6
		goto a
	}
	D = dv
	goto aj
cE:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 12
	hB = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(bA)))
	hD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aK = hC
	dk = hE
	dl = hD
	goto cF
cS:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aK
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bD
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 12
	dv = 0
	goto r
cG:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	dm = hL
	goto cH
cI:
	dn = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = base.B2i32(dn == 0)
	K = dn
	goto cJ
cK:
	if aL != 0 {
		bC = aL
		goto s
	}
	do = K & 3
	if do != 0 {
		bC = do
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if bB&31 == 5 {
		dr = bB
		ds = K
		goto cQ
	}
	bC = bB
s:
	bD = bC
	goto cL
cM:
	m.StepsLeft = b - 1
	hP = Fn7537(m, K, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cS
	}
	aM = hP
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM
	hS = *(*int32)(unsafe.Add(a, uint32(aM)))
	dq = hS
	goto cP
cR:
	dt = ds + 16
	if dr&8192 != 0 {
		goto cT
	}
	du = dt
cU:
	dv = du
	goto r
cT:
	hU = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = hU
	goto cU
ak:
	m.StepsLeft = b - 1
	h6 = Fn2248(m, T, x, ab, D)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = c
		j = e
		k = h
		l = d
		n = g
		o = ab
		p = T
		q = x
		r = D
		s = 7
		goto a
	}
	ac = h6
	goto al
am:
	L = T
	goto an
ao:
	if L != 0 {
		bH = e
		aP = ac
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	U = base.B2i32(e == 0)
	goto ap
aq:
	if U != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5526(m, c, e)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		i = c
		j = e
		k = h
		l = d
		n = g
		o = U
		p = L
		q = x
		r = D
		s = 8
		goto a
	}
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	aN = base.B2i32(d == 0)
	goto au
av:
	if aN != 0 {
		aO = aN
		goto g
	}
	bF = d & 3
	if bF != 0 {
		aO = bF
		goto g
	}
	bG = bF
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5526(m, c, d)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		i = c
		j = bG
		k = h
		l = d
		n = g
		o = U
		p = L
		q = x
		r = D
		s = 9
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	dw = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dw
	dI = aO
	dJ = dw
	dK = g
	dL = U
	goto aH
aB:
	ik = *(*int32)(unsafe.Add(a, uint32(h)))
	V = ik
	goto aC
aD:
	ad = 0
	im = m.G1
	if im == 2 {
		goto cV
	}
	W = V
	dx = ad
	dy = ad
cW:
	iu = m.G1
	if iu == 2 {
		goto cX
	}
	bJ = ad
cY:
	iB = m.G1
	if iB == 0 {
		goto cZ
	}
	ae = dx
	y = dy
	bK = ad
c0:
	iD = m.G1
	if iD == 0 {
		goto c1
	}
	dB = bK
	dC = ad
c2:
	iE = m.G1
	if iE == 0 {
		goto c3
	}
	aQ = W
	aR = ae
c4:
	iF = m.G1
	dD = 0
	if base.B2i32(iF == dD)|base.B2i32(bJ == dD) != 0 {
		goto c5
	}
c6:
	iH = m.G1
	if iH == 0 {
		goto c7
	}
c8:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(bJ == 1) != 0 {
		goto c9
	}
da:
	iK = m.G1
	if iK == 0 {
		aT = aR
		goto f
	}
	af = aQ
	aS = aR
t:
	iL = m.G1
	if iL == 0 {
		goto db
	}
	dF = aS
dc:
	aT = dF
f:
	iP = m.G1
	if iP == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iZ = m.G1
	if iZ == 1 {
		i = c
		j = bH
		k = h
		l = d
		n = V
		o = aP
		p = L
		q = x
		r = D
		s = 10
		goto a
	}
	aU = dH
	goto aE
cV:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bI)))
	is = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	W = ir
	dx = it
	dy = is
	goto cW
v:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = dG
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aR
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	dH = 0
	goto u
cX:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	bJ = iA
	goto cY
cZ:
	iC = m.G0
	dz = iC - 32
	m.G0 = dz
	ae = 7
	y = dz
	bK = base.B2i32(W == 0)
	goto c0
c1:
	if bK != 0 {
		aT = ae
		goto f
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(W)+93)))
	dB = dA
	dC = dA - 109
	goto c2
c3:
	switch dC {
	case 0, 9:
		af = W
		aS = ae
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto de
	default:
	}
	if dB == 186 {
		af = W
		aS = ae
		goto t
	}
de:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 16895850
	aQ = y + 16
	aR = 21
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16826359, aQ)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		dG = 0
		goto v
	}
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(y))) = 16872197
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, y)
	a = m.M
	b = m.StepsLeft
	dE = 1
	iJ = m.G1
	if iJ == dE {
		dG = dE
		goto v
	}
	goto da
db:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	if iM != 0 {
		aT = aS
		goto f
	}
	iN = *(*int32)(unsafe.Add(a, uint32(af)+64))
	iO = *(*int32)(unsafe.Add(a, uint32(af)+72))
	dF = iN & iO
	goto dc
dd:
	m.G0 = y + 32
	dH = aT
	goto u
aF:
	m.StepsLeft = b - 1
	Fn2041(m, V, aU)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		i = c
		j = aU
		k = h
		l = d
		n = V
		o = aP
		p = L
		q = x
		r = D
		s = 11
		goto a
	}
	goto aG
aI:
	m.G0 = O + 16
	m.StepsLeft = b
	return c
aJ:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16832847)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		i = c
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = al
		q = am
		r = an
		s = 12
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i7 = m.G1
	if i7 == 2 {
		goto df
	}
	a3 = 16839930
dg:
	je = m.G1
	if je == 2 {
		goto dh
	}
	bM = 0
di:
	jl = m.G1
	dM = 0
	if base.B2i32(jl == dM)|base.B2i32(bM == dM) != 0 {
		goto dj
	}
	a4 = a3
dk:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(bM == 1) != 0 {
		goto dl
	}
	dO = a4
dm:
	jr = m.G1
	if jr == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jC = m.G1
	if jC == 1 {
		i = c
		j = aV
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = 13
		goto a
	}
	a5 = dS
	goto aO
df:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	a3 = jd
	goto dg
x:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = dQ
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	dR = 4
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + dR
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = dP
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + dR
	dS = 0
	goto w
dh:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	bM = jk
	goto di
dj:
	m.StepsLeft = b - 1
	jm = Fn9414(m, a3)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		dP = a3
		dQ = 0
		goto x
	}
	a4 = jm
	goto dk
dl:
	m.StepsLeft = b - 1
	jp = Fn10469(m, a4)
	a = m.M
	b = m.StepsLeft
	dN = 1
	jq = m.G1
	if jq == dN {
		dP = a4
		dQ = dN
		goto x
	}
	dO = jp
	goto dm
dn:
	dS = dO
	goto w
aP:
	m.StepsLeft = b - 1
	Fn4959(m, a5, 16896557, 0)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = a5
		j = aV
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = 14
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = jH
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4959(m, a6, 16874333, 0)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		i = a6
		j = bN
		k = bO
		l = bP
		n = bQ
		o = bR
		p = bS
		q = bT
		r = bU
		s = 15
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jM = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = jM
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4959(m, a7, 16874298, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		i = a7
		j = bV
		k = bW
		l = bX
		n = bY
		o = bZ
		p = b0
		q = b1
		r = b2
		s = 16
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	jR = m.G1
	if jR == 2 {
		goto do
	}
	a8 = 16839253
dp:
	jY = m.G1
	if jY == 2 {
		goto dq
	}
	cc = 0
dr:
	j5 = m.G1
	dV = 0
	if base.B2i32(j5 == dV)|base.B2i32(cc == dV) != 0 {
		goto ds
	}
	a9 = a8
dt:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(cc == 1) != 0 {
		goto du
	}
	dX = a9
dv:
	kb = m.G1
	if kb == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	km = m.G1
	if km == 1 {
		i = b3
		j = b4
		k = b5
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		s = 17
		goto a
	}
	cd = d1
	goto a6
do:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	a8 = jX
	goto dp
z:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = dZ
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	d0 = 4
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + d0
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = dY
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + d0
	d1 = 0
	goto y
dq:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	cc = j4
	goto dr
ds:
	m.StepsLeft = b - 1
	j6 = Fn9414(m, a8)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		dY = a8
		dZ = 0
		goto z
	}
	a9 = j6
	goto dt
du:
	m.StepsLeft = b - 1
	j9 = Fn10469(m, a9)
	a = m.M
	b = m.StepsLeft
	dW = 1
	ka = m.G1
	if ka == dW {
		dY = a9
		dZ = dW
		goto z
	}
	dX = j9
	goto dv
dw:
	d1 = dX
	goto y
a7:
	m.StepsLeft = b - 1
	Fn4959(m, cd, 16865876, 0)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		i = cd
		j = b4
		k = b5
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		s = 18
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var O, W, H, P, aK, w, e, B, x, bB, bC, bD, bE, bF, bG, bH int32
	var i, bI, bJ, c, bK, Q, bL, aL, bM, aM, bN, bO, av, bP, X, bQ int32
	var bR, Y, bS, bT, Z, bU, bV, aN, bW, R, bX, bY, bZ, aa, ab, b0 int32
	var b1, b2, k, b3, b4, b5, ac, aw, b6, b7, b8, ad, b9, ca, cb, ax int32
	var cc, cd, ce, ae, cf, aO, ay, az, cg, ch, af, ci, cj, ck, aP, aA int32
	var ag, aB, cl, d, aQ, C, cm, ah, y, aR, cn, co, cp, aS, cq, aT int32
	var cr, ai, aC, S, aj, cs, ct, cu, I, cv, aU, cw, cx, cy, cz, aV int32
	var aD, aW, aX, aY, cA, aZ, T, f, J, D, l, cB, U, cC, aE, a0 int32
	var E, K, cD, cE, cF, g, cG, a1, ak, cH, L, al, am, a2, aF, cI int32
	var a3, a4, a5, an, ao, ap, cJ, a6, aG, a7, a8, a9, cK, cL, ba, bb int32
	var bc, aq, bd, cM, be, cN, cO, cP, cQ, ar, cR, n, o, p, q, r int32
	var s, t, u, cS, cT, cU, cV, cW, cX, j, cY, cZ, c0 int32
	var c1, z, bf, bg, bh, bi, aH, bj, as, V, aI, aJ, at, N, bk, F int64
	var G, au, bl, bm, v int64
	_, _, _ = ca, cd, cP
	A = 0
	bn = m.G1
	if bn == 2 {
		goto g
	}
	O = l0
	W = l1
	H = l2
	P = A
	aK = A
	w = A
	e = A
	z = 0
	B = A
	x = A
h:
	bB = m.G1
	if bB == 2 {
		goto i
	}
	i = A
j:
	bI = m.G1
	if bI == 0 {
		goto k
	}
	c = aK
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	Q = W
n:
	bL = m.G1
	if Q != 0 {
		goto o
	}
	aL = 1
p:
	if aL != 0 {
		goto q
	}
	X = P
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	Y = Q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	Z = Y
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	R = Z
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	aa = X
	V = z
	ab = B
z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	k = R
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = aa
	aw = ab
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	ad = aw
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	aO = k
	ay = ac
	aI = V
	az = ad
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	af = aO
J:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aP = ay
L:
	aA = af
	ag = aP
	aJ = aI
	aB = az
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	d = aA
	aQ = ag
	at = aJ
	C = aB
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	aC = aQ
	S = w
	N = at
	aj = x
Q:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	I = aC
S:
	cv = m.G1
	if I != 0 {
		goto T
	}
	aU = 1
U:
	if aU == 0 {
		goto V
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
	aV = d
	aD = I
	aW = S
	bk = N
	aX = C
	aY = aj
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	aZ = aY
ab:
	T = aV
	f = aD
	J = aW
	F = bk
	D = aX
	l = aZ
b:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
	U = T
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	E = U
	K = J
	G = F
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 7) != 0 {
		goto ag
	}
	g = e
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
	an = E
	ao = K
	ap = g
	au = G
d:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	a6 = an
	aG = c
	a7 = ao
	a8 = ap
	bl = au
	a9 = D
ak:
	cK = m.G1
	if cK == 0 {
		goto al
	}
am:
	ba = a6
	bb = aG
	bc = a7
	aq = a8
	bm = bl
	bd = a9
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
ap:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
ar:
	ar = f
e:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	by = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = bs
	W = bA
	H = bt
	P = bu
	aK = bv
	w = bw
	e = bx
	z = c1
	B = by
	x = bz
	goto h
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 44
	m.StepsLeft = b
	return 0
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto j
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	c = bJ
	goto l
m:
	if W != 0 {
		d = W
		aQ = P
		at = z
		C = B
		goto O
	}
	Q = base.B2i32(c == 0)
	goto n
o:
	aL = bL
	goto p
q:
	bM = m.G1
	aM = 0
	if base.B2i32(bM == aM)|base.B2i32(i == aM) != 0 {
		goto at
	}
	av = P
au:
	bP = m.G1
	if bP == 0 {
		aA = Q
		ag = av
		aJ = z
		aB = B
		goto M
	}
	X = av
	goto r
at:
	m.StepsLeft = b - 1
	bN = Fn2190(m, c, 8)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = Q
		o = P
		p = c
		q = w
		r = e
		v = z
		s = B
		t = x
		u = 0
		goto a
	}
	av = bN
	goto au
s:
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = base.B2i32(bR == 0)
	goto t
u:
	if Y != 0 {
		aO = Y
		ay = X
		aI = z
		az = B
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = bT
	goto v
w:
	m.StepsLeft = b - 1
	bV = m.T0[Z].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bW = m.G1
	if bW == aN {
		n = Z
		o = X
		p = c
		q = w
		r = e
		v = z
		s = B
		t = x
		u = aN
		goto a
	}
	R = bV
	goto x
y:
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(bY) <= 7 {
		goto av
	}
aw:
	bf = *(*int64)(unsafe.Add(a, _consts[5]))
	if bf <= 0 {
		as = z
		goto f
	}
	bg = base.I64_extend_i32_s(R)
	bh = bf - bg
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[6])))
	if bh <= bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	as = bh
f:
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = 0
	V = as
	ab = bZ
	goto z
av:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	aH = *(*int64)(unsafe.Add(a, _consts[9]))
	if aH == 0 {
		as = aH
		goto f
	}
	bj = aH - bg
	if bi < bj {
		as = bj
		goto f
	}
	ar = 0
	goto e
A:
	m.StepsLeft = b - 1
	b1 = m.T0[ab].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		n = R
		o = aa
		p = c
		q = w
		r = e
		v = V
		s = ab
		t = x
		u = 2
		goto a
	}
	k = b1
	goto B
C:
	b4 = base.B2i32(k == 0)
	if k == 0 {
		ar = aa
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = b5
	aw = b4
	goto D
E:
	m.StepsLeft = b - 1
	b7 = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		n = k
		o = ac
		p = c
		q = w
		r = e
		v = V
		s = aw
		t = x
		u = 3
		goto a
	}
	ad = b7
	goto F
G:
	ca = 20090600
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = ad + cb
	*(*int32)(unsafe.Add(a, _consts[6])) = ax
	cc = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(cc) < uint32(ax) {
		goto ay
	}
az:
	cd = 20090636
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = ce + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ae
	cf = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(cf) < uint32(ae) {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	T = k
	f = k
	J = ae
	F = V
	D = ad
	l = 0
	goto b
ay:
	*(*int32)(unsafe.Add(a, _consts[11])) = ax
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[13])) = ae
	goto aB
I:
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	af = ch
	goto J
K:
	m.StepsLeft = b - 1
	cj = m.T0[af].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = af
		o = ay
		p = c
		q = w
		r = e
		v = aI
		s = az
		t = x
		u = 4
		goto a
	}
	aP = cj
	goto L
N:
	if ag != 0 {
		aV = aA
		aD = ag
		aW = w
		bk = aJ
		aX = aB
		aY = x
		goto Z
	}
	m.StepsLeft = b
	return 0
P:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ah<<2 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	cn = base.B2i32(uint32(aR) <= uint32(d))
	if uint32(aR) <= uint32(d) {
		ai = cn
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(co) <= uint32(d) {
		goto aC
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cq = base.B2i32(uint32(d) < uint32(aS))
	if uint32(d) < uint32(aS) {
		ai = cq
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	cr = base.B2i32(uint32(aT) < uint32(y))
	if uint32(aT) < uint32(y) {
		ai = cr
		goto c
	}
	T = d
	f = d
	J = y
	F = at
	D = C
	l = ah
	goto b
c:
	aC = ai
	S = y
	N = base.I64_extend_i32_u(y)
	aj = ah
	goto Q
aC:
	cp = base.B2i32(129 <= uint32(y))
	if 129 <= uint32(y) {
		ai = cp
		goto c
	}
	T = d
	f = d
	J = y
	F = at
	D = C
	l = ah
	goto b
R:
	m.StepsLeft = b - 1
	ct = Fn2191(m, c, d, N)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		n = d
		o = aC
		p = c
		q = S
		r = e
		v = N
		s = C
		t = aj
		u = 5
		goto a
	}
	I = ct
	goto S
T:
	aU = cv
	goto U
V:
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	T = d
	f = I
	J = S
	F = N
	D = C
	l = cw
	goto b
W:
	m.StepsLeft = b - 1
	Fn2167(m, c, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = d
		o = I
		p = c
		q = S
		r = e
		v = N
		s = C
		t = aj
		u = 6
		goto a
	}
	goto X
Y:
	m.StepsLeft = b
	return 0
aa:
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	aZ = 0
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	U = base.B2i32(H == 0)
	goto ad
ae:
	if U != 0 {
		an = U
		ao = J
		ap = e
		au = F
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if aE == 0 {
		an = U
		ao = aE
		ap = e
		au = F
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	E = a0
	K = aE
	G = base.I64_extend_i32_u(a0) + 1
	goto af
ag:
	m.StepsLeft = b - 1
	cE = Fn2190(m, c, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = E
		o = f
		p = c
		q = K
		r = e
		v = G
		s = D
		t = l
		u = 7
		goto a
	}
	g = cE
	goto ah
ai:
	if g == 0 {
		an = E
		ao = K
		ap = g
		au = G
		goto d
	}
	if E != 0 {
		goto aD
	}
aE:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(E+g))) = uint8(a1)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(ak)+uint32(_consts[14]))))
	if a1 <= cH {
		ba = ak
		bb = c
		bc = K
		aq = g
		bm = G
		bd = D
		goto an
	}
	if ak == 91 {
		goto aF
	}
	L = ak
aG:
	al = 1
	am = g
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(al+g))))
	if L == a2 {
		goto aI
	}
	a3 = al
	a4 = a2
aJ:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a4)
	a5 = 1
	al = a3 + a5
	am = am + a5
	goto aH
aD:
	base.MemoryCopy(m, g, K, E)
	goto aE
aF:
	L = 93
	goto aG
aI:
	aF = al + 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g+aF))))
	if L != cI {
		a6 = aF
		aG = am
		a7 = L
		a8 = g
		bl = G
		a9 = L
		goto ak
	}
	a3 = aF
	a4 = L
	goto aJ
aj:
	*(*int32)(unsafe.Add(a, uint32(f+l<<2+4))) = 0
	m.StepsLeft = b
	return f
al:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cL)
	goto am
ao:
	be = 2
	*(*int32)(unsafe.Add(a, uint32(f+l<<(uint(be)%32)+4))) = aq
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+242)))
	if uint32(cN) < uint32(be) {
		ar = f
		goto e
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cP = Fn2906(m, O, aq, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = ba
		o = f
		p = bb
		q = bc
		r = aq
		v = bm
		s = bd
		t = l
		u = 8
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return ar
}
func Fn2989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, da, db, dc, dd, de, i, df, dg, dh, di, dj, dk, e, v, bd int32
	var an, ao, be, dl, dm, dn, do, dp, dq, dr, ap, ds, dt, bf, w, bg int32
	var bh, H, du, aq, bi, dv, ar, as, at, bj, bk, dw, au, av, bl, bm int32
	var bn, bo, bp, dx, bq, br, bs, d, n, o, bt, bu, dy, bv, I, p int32
	var dz, dA, bw, dB, dC, f, dD, dE, dF, dG, dH, aw, dI, ax, dJ, ay int32
	var J, dK, bx, dL, dM, by, bz, x, dN, bA, bB, bC, bD, dO, az, bE int32
	var aA, dP, q, c, dQ, dR, r, bF, y, aB, K, L, bG, bH, dS, bI int32
	var bJ, bK, bL, aC, bM, dT, dU, bN, dV, aD, aE, bO, aF, N, bP, bQ int32
	var dW, dX, aG, bR, bS, O, dY, aH, dZ, bT, d0, aI, d1, aJ, d2, P int32
	var bU, bV, z, A, aK, Q, R, bW, bX, d3, bY, bZ, b0, b1, aL, b2 int32
	var d4, d5, b3, d6, aM, aN, b4, aO, S, b5, b6, d7, d8, aP, b7, b8 int32
	var T, d9, aQ, ea, eb, g, ec, U, ed, V, ee, b9, W, ef, aR, s int32
	var ca, cb, cc, cd, aS, ce, cf, cg, aT, ch, ci, eg, B, cj, X, ck int32
	var cl, eh, cm, Y, cn, Z, aU, co, C, D, aV, aa, ab, cp, cq, ei int32
	var cr, cs, ct, cu, aW, cv, ej, ek, cw, el, aX, aY, cx, aZ, ac, cy int32
	var cz, em, en, a0, cA, cB, ad, eo, a1, ep, eq, h, er, ae, es, af int32
	var et, cC, ag, eu, a2, t, cD, cE, cF, cG, a3, cH, cI, cJ, a4, cK int32
	var cL, ev, E, cM, ah, cN, a5, cO, ew, a6, a7, cP, l, ex, cQ, cR int32
	var cS, cT, ey, ez, eA, eB, eC, eD, j, eE, eF, eG int32
	var a8, eH, eI, eJ, cU, cV, cW, cX, ai, aj, a9, cY, cZ, c0, ak, c1 int64
	var c2, c3, c4, c5, ba, F, G, c6, al, am, bb, c7, c8, bc, c9, k int64
	var eK, eL int64
	_, _ = dR, d2
	u = 0
	a8 = 0
	da = m.G1
	if da == 2 {
		goto m
	}
	e = l0
	v = l1
	bd = u
	an = u
	ao = u
	cU = a8
	cV = a8
	be = u
	cW = a8
n:
	dl = m.G1
	if dl == 2 {
		goto o
	}
	ap = u
p:
	ds = m.G1
	if ds == 0 {
		goto q
	}
	bq = bd
	br = an
	bs = ao
	c4 = cU
	c5 = cV
	d = be
	ba = cW
r:
	n = v
	o = bq
	bt = br
	bu = bs
	F = c4
	G = c5
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto t
	}
	I = bt
	p = bu
u:
	dz = m.G1
	if dz == 0 {
		goto v
	}
	al = F
	am = G
w:
	dA = m.G1
	bw = 0
	if base.B2i32(dA == bw)|base.B2i32(ap == bw) != 0 {
		goto x
	}
	f = p
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	ay = n
	J = o
A:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ap == 1) != 0 {
		goto B
	}
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	bB = ay
	bC = J
	bD = f
	bb = al
	c7 = am
E:
	dO = m.G1
	if dO != 0 {
		goto F
	}
	c8 = bb + 1
G:
	az = bB
	bE = bC
	aA = bD
	bc = c8
	c9 = c7
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	q = az
	c = aA
	k = bc
J:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
L:
	l = c
a:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 48
	de = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	di = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eH = *(*int64)(unsafe.Add(a, uint32(i)+20))
	eI = *(*int64)(unsafe.Add(a, uint32(i)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = df
	v = dk
	bd = dg
	an = dh
	ao = di
	cU = eH
	cV = eI
	be = dj
	cW = eJ
	goto n
i:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cT
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ba
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
	m.StepsLeft = b
	return 0
o:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ap = dr
	goto p
q:
	dt = m.G0
	bf = dt - 16
	m.G0 = bf
	w = int32(*(*int16)(unsafe.Add(a, uint32(v)+34)))
	if w <= 0 {
		goto N
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 1 {
		goto O
	}
	bh = 0
	H = bg
	cX = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = du
	ai = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bi != 34 {
		goto R
	}
	cZ = ai + 1
S:
	aq = aq + 1
	ai = cZ + 1
	goto Q
N:
	bo = an
	bp = ao
	c3 = 2
T:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = dx
	br = bo
	bs = bp
	c4 = 0
	c5 = base.I64_extend_i32_s(w)
	d = bf
	ba = c3
	goto r
j:
	bo = bm
	bp = bn
	c3 = c2 + 2
	goto T
k:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	au = dw
	ak = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bl = base.B2i32(av == 34)
	if bl == 0 {
		goto V
	}
	c1 = ak + 1
W:
	au = au + 1
	ak = c1 + 1
	goto U
O:
	bk = bg
	c0 = 0
	goto k
R:
	if bi != 0 {
		cZ = ai
		goto S
	}
	dv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ar = dv
	aj = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 34 {
		goto Y
	}
	cY = aj + 1
Z:
	ar = ar + 1
	aj = cY + 1
	goto X
Y:
	if as != 0 {
		cY = aj
		goto Z
	}
	at = H + 24
	a9 = aj + (ai + cX + 7) + 7
	bj = bh + 2
	if w&32766 != bj {
		bh = bj
		H = at
		cX = a9
		goto P
	}
	if w&1 == 0 {
		bm = as
		bn = at
		c2 = a9
		goto j
	}
	bk = at
	c0 = a9
	goto k
V:
	if av != 0 {
		c1 = ak
		goto W
	}
	bm = av
	bn = bl
	c2 = c0 + ak + 7
	goto j
t:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = bv
	p = base.B2i32(bv == 34)
	goto u
v:
	if p != 0 {
		bB = n
		bC = o
		bD = p
		bb = F
		c7 = G
		goto E
	}
	if I != 0 {
		az = n
		bE = o
		aA = p
		bc = F
		c9 = G
		goto H
	}
	c6 = F + ba
	al = c6
	am = c6 + G*6 + 35
	goto w
x:
	m.StepsLeft = b - 1
	dB = Fn2174(m, am)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		cQ = n
		cR = o
		cS = p
		cT = 0
		goto i
	}
	f = dB
	goto y
z:
	if f != 0 {
		q = n
		c = f
		k = al
		goto J
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if dE != 0 {
		l = f
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if dF != 0 {
		l = f
		goto a
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < dH {
		goto aa
	}
ab:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(aw)
	dI = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = dI + 1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+288))
	dJ = base.B2i32(ax == aw)
	if ax == aw {
		l = f
		goto a
	}
	ay = dJ
	J = ax
	goto A
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto ab
B:
	m.StepsLeft = b - 1
	Fn2234(m, J, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dL = m.G1
	if dL == bx {
		cQ = ay
		cR = J
		cS = f
		cT = bx
		goto i
	}
	goto C
D:
	by = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 7
	bz = *(*int32)(unsafe.Add(a, uint32(by)+164))
	if bz == 0 {
		l = f
		goto a
	}
	x = bz
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 7
	dN = *(*int32)(unsafe.Add(a, uint32(x)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = dN + 1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+164))
	if bA != 0 {
		x = bA
		goto ac
	}
	l = f
	goto a
F:
	c8 = bb
	goto G
I:
	n = az
	o = bE + 1
	bt = I
	bu = aA
	F = bc + 1
	G = c9
	goto s
K:
	dR = base.B2i32(k < 50)
	r = 0
	eK = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+5)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c))) = eL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 13
	bF = d + 12
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K == r {
		goto ad
	}
	L = r
	bG = K
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = bG & 255
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[14]))))
	bI = base.B2i32(bH != 95) & base.B2i32(dS&6 == 0)
	if bI != 0 {
		goto af
	}
	bJ = L + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(L+(y+1)))))
	if bK != 0 {
		L = bJ
		bG = bK
		goto ae
	}
	bL = bJ
ag:
	if 245 < uint32((K-58)&255) {
		goto f
	}
	aC = bL
	bM = bI
ah:
	m.StepsLeft = b - 1
	dT = Fn2440(m, y, aC)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		goto f
	}
	if aC == 0 {
		goto f
	}
	if dT == 60 {
		aD = aB
		aE = K
		bO = r
		goto ai
	}
f:
	dU = 34
	*(*uint8)(unsafe.Add(a, uint32(c+aB))) = uint8(dU)
	bN = 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aD = aB + bN
	aE = dV
	bO = bN
ai:
	if aE&255 != 0 {
		goto aj
	}
	O = aD
ak:
	if bO != 0 {
		goto al
	}
	aH = O
am:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aH))) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(bF))) = aH
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d0 = 40
	*(*uint8)(unsafe.Add(a, uint32(c+bT))) = uint8(d0)
	aI = bT + 1
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if d1 <= 0 {
		a6 = aI
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d2 = base.B2i32(k < 50)
	if k < 50 {
		goto an
	}
	P = 3
ao:
	if P != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P + aI
	bV = d + 12
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	A = 0
	aK = *(*int32)(unsafe.Add(a, uint32(bV)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Q == A {
		goto ar
	}
	R = A
	bW = Q
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = bW & 255
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[14]))))
	bY = base.B2i32(bX != 95) & base.B2i32(d3&6 == 0)
	if bY != 0 {
		goto at
	}
	bZ = R + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+(z+1)))))
	if b0 != 0 {
		R = bZ
		bW = b0
		goto as
	}
	b1 = bZ
au:
	if 245 < uint32((Q-58)&255) {
		goto g
	}
	aL = b1
	b2 = bY
av:
	m.StepsLeft = b - 1
	d4 = Fn2440(m, z, aL)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto g
	}
	if aL == 0 {
		goto g
	}
	if d4 == 60 {
		aM = aK
		aN = Q
		b4 = A
		goto aw
	}
g:
	d5 = 34
	*(*uint8)(unsafe.Add(a, uint32(c+aK))) = uint8(d5)
	b3 = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aM = aK + b3
	aN = d6
	b4 = b3
aw:
	if aN&255 != 0 {
		goto ax
	}
	T = aM
ay:
	if b4 != 0 {
		goto az
	}
	aQ = T
aA:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aQ))) = uint8(ea)
	*(*int32)(unsafe.Add(a, uint32(bV))) = aQ
	eb = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+5)))
	g = *(*int32)(unsafe.Add(a, uint32(eb<<2)+uint32(_consts[17])))
	if g != 0 {
		goto aB
	}
	X = r
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != 0 {
		goto aD
	}
aE:
	cl = X + ck
	eh = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if eh < 2 {
		a6 = cl
		goto l
	}
	if k < 50 {
		goto aF
	}
	cm = 16994909
aG:
	if k < 50 {
		goto aH
	}
	Y = 4
aI:
	cn = 1
	Z = aJ + 17
	aU = cl
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y + aU
	co = d + 12
	C = *(*int32)(unsafe.Add(a, uint32(Z-5)))
	D = 0
	aV = *(*int32)(unsafe.Add(a, uint32(co)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa == D {
		goto aM
	}
	ab = D
	cp = aa
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = cp & 255
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[14]))))
	cr = base.B2i32(cq != 95) & base.B2i32(ei&6 == 0)
	if cr != 0 {
		goto aO
	}
	cs = ab + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(C+1)))))
	if ct != 0 {
		ab = cs
		cp = ct
		goto aN
	}
	cu = cs
aP:
	if 245 < uint32((aa-58)&255) {
		goto h
	}
	aW = cu
	cv = cr
aQ:
	m.StepsLeft = b - 1
	ej = Fn2440(m, C, aW)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto h
	}
	if aW == 0 {
		goto h
	}
	if ej == 60 {
		aX = aV
		aY = aa
		cx = D
		goto aR
	}
h:
	ek = 34
	*(*uint8)(unsafe.Add(a, uint32(c+aV))) = uint8(ek)
	cw = 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aX = aV + cw
	aY = el
	cx = cw
aR:
	if aY&255 != 0 {
		goto aS
	}
	ad = aX
aT:
	if cx != 0 {
		goto aU
	}
	a1 = ad
aV:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c+a1))) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(co))) = a1
	eq = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	h = *(*int32)(unsafe.Add(a, uint32(eq<<2)+uint32(_consts[17])))
	if h != 0 {
		goto aW
	}
	ah = 0
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah != 0 {
		goto aY
	}
aZ:
	a5 = ah + cN
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	cO = cn + 1
	ew = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if cO < ew {
		cn = cO
		Z = Z + 12
		aU = a5
		goto aJ
	}
	a6 = a5
l:
	if k < 50 {
		goto a0
	}
	a7 = 3
a1:
	if a7 == 0 {
		l = c
		goto a
	}
	if k < 50 {
		goto a2
	}
	cP = 16977506
a3:
	base.MemoryCopy(m, a6+c, cP, a7)
	goto L
ad:
	aC = r
	bM = r
	goto ah
af:
	bL = L
	goto ag
aj:
	aF = y
	N = aD
	bP = aE
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(bP)
	bQ = N + 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dW != 34 {
		goto a5
	}
	dX = 34
	*(*uint8)(unsafe.Add(a, uint32(c+bQ))) = uint8(dX)
	aG = N + 2
a6:
	bR = aF + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS != 0 {
		aF = bR
		N = aG
		bP = bS
		goto a4
	}
	O = aG
	goto ak
a5:
	aG = bQ
	goto a6
al:
	dY = 34
	*(*uint8)(unsafe.Add(a, uint32(c+O))) = uint8(dY)
	aH = O + 1
	goto am
an:
	P = 0
	goto ao
ap:
	if k < 50 {
		goto a7
	}
	bU = 16994910
a8:
	base.MemoryCopy(m, aI+c, bU, P)
	goto aq
a7:
	bU = 17014558
	goto a8
ar:
	aL = A
	b2 = A
	goto av
at:
	b1 = R
	goto au
ax:
	aO = z
	S = aM
	b5 = aN
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(b5)
	b6 = S + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if d7 != 34 {
		goto ba
	}
	d8 = 34
	*(*uint8)(unsafe.Add(a, uint32(c+b6))) = uint8(d8)
	aP = S + 2
bb:
	b7 = aO + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8 != 0 {
		aO = b7
		S = aP
		b5 = b8
		goto a9
	}
	T = aP
	goto ay
ba:
	aP = b6
	goto bb
az:
	d9 = 34
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(d9)
	aQ = T + 1
	goto aA
aB:
	if g&3 == 0 {
		s = g
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ec == 0 {
		goto bc
	}
	U = g + 1
	if U&3 == 0 {
		s = U
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ed == 0 {
		B = U
		goto c
	}
	V = g + 2
	if V&3 == 0 {
		s = V
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ee == 0 {
		B = V
		goto c
	}
	b9 = 3
	W = g + b9
	if W&b9 == 0 {
		s = W
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ef == 0 {
		B = W
		goto c
	}
	aR = g + 4
	if aR&3 != 0 {
		B = aR
		goto c
	}
	s = aR
b:
	ca = s - 5
	cb = s - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 4
	cd = ca + cc
	aS = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(aS)))
	cf = -2139062144
	if (16843008-ce|ce)&cf == cf {
		ca = cd
		cb = aS
		goto bd
	}
	cg = cd
	aT = aS
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = cg + ch
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eg != 0 {
		cg = ci
		aT = aT + ch
		goto be
	}
	B = ci
c:
	cj = B - g
bf:
	X = cj & 1073741823
	goto aC
bc:
	cj = 0
	goto bf
aD:
	base.MemoryCopy(m, ck+c, g, X)
	goto aE
aF:
	cm = 16959392
	goto aG
aH:
	Y = 1
	goto aI
aK:
	base.MemoryCopy(m, aU+c, cm, Y)
	goto aL
aM:
	aW = D
	cv = D
	goto aQ
aO:
	cu = ab
	goto aP
aS:
	aZ = C
	ac = aX
	cy = aY
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+ac))) = uint8(cy)
	cz = ac + 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if em != 34 {
		goto bh
	}
	en = 34
	*(*uint8)(unsafe.Add(a, uint32(c+cz))) = uint8(en)
	a0 = ac + 2
bi:
	cA = aZ + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if cB != 0 {
		aZ = cA
		ac = a0
		cy = cB
		goto bg
	}
	ad = a0
	goto aT
bh:
	a0 = cz
	goto bi
aU:
	eo = 34
	*(*uint8)(unsafe.Add(a, uint32(c+ad))) = uint8(eo)
	a1 = ad + 1
	goto aV
aW:
	if h&3 == 0 {
		t = h
		goto d
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if er == 0 {
		goto bj
	}
	ae = h + 1
	if ae&3 == 0 {
		t = ae
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if es == 0 {
		E = ae
		goto e
	}
	af = h + 2
	if af&3 == 0 {
		t = af
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if et == 0 {
		E = af
		goto e
	}
	cC = 3
	ag = h + cC
	if ag&cC == 0 {
		t = ag
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eu == 0 {
		E = ag
		goto e
	}
	a2 = h + 4
	if a2&3 != 0 {
		E = a2
		goto e
	}
	t = a2
d:
	cD = t - 5
	cE = t - 4
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 4
	cG = cD + cF
	a3 = cE + cF
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	cI = -2139062144
	if (16843008-cH|cH)&cI == cI {
		cD = cG
		cE = a3
		goto bk
	}
	cJ = cG
	a4 = a3
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 1
	cL = cJ + cK
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if ev != 0 {
		cJ = cL
		a4 = a4 + cK
		goto bl
	}
	E = cL
e:
	cM = E - h
bm:
	ah = cM & 1073741823
	goto aX
bj:
	cM = 0
	goto bm
aY:
	base.MemoryCopy(m, c+cN, h, ah)
	goto aZ
a0:
	a7 = 2
	goto a1
a2:
	cP = 16977507
	goto a3
M:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
}
func Fn3014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, bp, bq, c int32
	var u, r, am, R, S, an, ao, br, bs, bt, bu, bv, bw, bx, f, by int32
	var ap, bz, aq, bA, T, C, D, bB, ar, bC, as, at, U, bD, au, bE int32
	var bF, av, aw, d, bG, v, V, ax, W, ay, az, aA, aB, X, aC, bH int32
	var bI, aD, aE, aF, aG, aH, aI, aJ, aK, I, bJ, bK, Y, Z, J, aL int32
	var aM, aN, bL, aO, aa, aP, ab, ac, bM, K, ad, w, bN, bO, aQ, ae int32
	var bP, bQ, aR, bR, aS, aT, bS, x, y, aU, aV, bT, af, bU, bV, bW int32
	var bX, bY, E, aW, aX, z, e, bZ, b0, b1, b2, b3, b4, L, b5, b6 int32
	var b7, b8, b9, ca, s, cb, cc, ag, cd, A, B, aY, aZ, ce, a0, cf int32
	var cg, ch, ci, cj, F, a1, a2, a3, ck, cl, G, cm, cn, co, cp, cq int32
	var cr, cs, a4, t, ct, a5, N, cu, a6, ah, ai, cv, a7, cw, cx, a8 int32
	var cy, H, cz, cA, a9, cB, ba, bb, O, aj, ak, cC, cD, al, cE, cF int32
	var P, Q, bc, bd, cG, cH, cI, cJ, cK, cL, i, j, k, l, n, o int32
	var p, cM, cN, cO, cP, cQ, cR, q, cS, cT, cU int32
	_, _ = bU, cf
	g = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	c = l0
	u = l1
	r = l2
	am = g
	R = g
	S = g
	an = g
	ao = g
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	f = g
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	T = am
	C = an
	D = ao
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	U = T
o:
	bD = m.G1
	au = 0
	if base.B2i32(bD == au)|base.B2i32(f == au) != 0 {
		goto p
	}
	av = C
q:
	aw = U
	d = av
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	K = aw
	ad = R
	w = S
t:
	bN = m.G1
	bO = m.G1
	if bO != 0 {
		goto u
	}
	if K != 0 {
		z = K
		e = ad
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if aQ == 0 {
		goto b
	}
	ae = aQ
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+24)))
	if bP != 0 {
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+34)))
	if bQ&8 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aR != 0 {
		ae = aR
		goto v
	}
b:
	m.StepsLeft = b
	return
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bj
	u = bq
	r = bk
	am = bl
	R = bm
	S = bn
	an = bo
	ao = bp
	goto i
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = D
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = b
	return
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	f = bx
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+33)))
	if bz&64 == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+43)))
	if aq != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = aq
	C = bA
	D = ap
	goto m
n:
	if C != 0 {
		aw = T
		d = C
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ar == 0 {
		goto w
	}
	at = ar
x:
	U = at
	goto o
w:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	as = bC | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(as)
	at = as
	goto x
p:
	m.StepsLeft = b - 1
	bE = Fn2390(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = c
		j = u
		k = U
		l = R
		n = S
		o = C
		p = 0
		goto a
	}
	av = bE
	goto q
s:
	v = *(*int32)(unsafe.Add(a, uint32(r)+60))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ax == 0 {
		goto y
	}
	W = V + 1
	ay = ax
	az = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aB != 0 {
		W = W + 1
		ay = aB
		az = aA
		goto z
	}
	X = aA
A:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if aC != 0 {
		goto B
	}
	aE = v + 60
	aF = v - -64
C:
	aG = 20090996
	aH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aH == 0 {
		ab = aG
		ac = v
		goto d
	}
	aI = v
	aJ = aF
	aK = aH
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if X != bJ {
		aa = aI
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Y = V
	Z = bK
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if J == aL {
		goto F
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[18]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[18]))))
	bL = base.B2i32(aM != aN)
	if aM != aN {
		aa = bL
		goto f
	}
G:
	aO = 1
	Y = Y + aO
	Z = Z + aO
	goto E
y:
	X = g
	goto A
B:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+56))
	bI = base.I32_rem_u_s(X, bH)
	aD = aC + bI<<3
	aE = aD
	aF = aD + 4
	goto C
d:
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	K = bM
	ad = 0
	w = ac
	goto t
H:
	ab = aG
	ac = aa
	goto d
f:
	aP = aK - 1
	if aP != 0 {
		aI = aa
		aJ = I
		aK = aP
		goto D
	}
	goto H
F:
	if J != 0 {
		goto G
	}
	ab = I
	ac = J
	goto d
c:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	L = u
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	s = L
P:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto Q
	}
	if s != 0 {
		O = c
		aj = z
		ak = w
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	A = ag
	B = ag + 2
	aY = base.B2i32(ag < cd)
R:
	if aY != 0 {
		goto S
	}
	aZ = 1
T:
	if aZ != 0 {
		goto U
	}
V:
	ci = m.G1
	if ci == 0 {
		goto W
	}
	a2 = A
X:
	a3 = a2
Y:
	ck = m.G1
	if ck == 0 {
		goto Z
	}
	G = a3
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
ac:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	a4 = G
ae:
	t = a4
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
	ah = c
	ai = B
ah:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	a8 = ah
aj:
	cy = m.G1
	if cy == 0 {
		goto ak
	}
	ba = a8
	bb = ai
al:
	O = ba
	aj = t
	ak = bb
g:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto am
	}
	if e == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(al)+64))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+68))
	P = e ^ -1
	Q = al
	bc = base.B2i32(0 <= cE+cF)
an:
	if bc != 0 {
		goto ao
	}
	bd = 1
ap:
	if bd != 0 {
		goto aq
	}
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
at:
	goto b
u:
	x = K
	y = ad
	aU = r
au:
	if aU != 0 {
		goto av
	}
	aV = 1
aw:
	if aV != 0 {
		goto ax
	}
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
	aX = x
aA:
	z = aX
	e = y
	goto c
aB:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	x = aT
	y = aS
	aU = base.B2i32(aT < bS)
	goto au
e:
	goto aB
av:
	aV = bN
	goto aw
ax:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto aC
	}
aD:
	bW = m.G1
	if bW == 0 {
		z = x
		e = y
		goto c
	}
	goto ay
aC:
	af = 1
	m.StepsLeft = b - 1
	bU = Fn2405(m, d, 50, af, y, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == af {
		i = c
		j = u
		k = x
		l = y
		n = w
		o = d
		p = af
		goto a
	}
	goto aD
az:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = x + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+104))
	E = bY + x*20
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967346
	aX = E
	goto aA
I:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	b1 = b0 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(b1)
	goto J
K:
	m.StepsLeft = b - 1
	b3 = Fn3166(m, D, u, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = u
		k = z
		l = e
		n = w
		o = d
		p = 2
		goto a
	}
	L = b3
	goto L
M:
	m.StepsLeft = b - 1
	Fn2910(m, c, L, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = c
		j = L
		k = z
		l = e
		n = w
		o = d
		p = 3
		goto a
	}
	goto N
O:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	b9 = b8 & 65534
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(D)+34)))
	s = ca & 8
	goto P
Q:
	A = z
	B = w
	aY = s
	goto R
S:
	aZ = cb
	goto T
U:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
aF:
	ch = m.G1
	if ch == 0 {
		a3 = A
		goto Y
	}
	goto V
aE:
	a0 = 0
	m.StepsLeft = b - 1
	cf = Fn2405(m, d, 50, a0, B, a0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = s
		k = A
		l = e
		n = B
		o = d
		p = 4
		goto a
	}
	goto aF
W:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = A + 1
	cj = *(*int32)(unsafe.Add(a, uint32(d)+104))
	F = cj + A*20
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(F))) = 50
	a2 = F
	goto X
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = cl
	goto aa
ab:
	if G != 0 {
		t = G
		goto af
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cn == 0 {
		goto aG
	}
aH:
	goto ac
aG:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	cp = co | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(cp)
	goto aH
ad:
	m.StepsLeft = b - 1
	cr = Fn2390(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = c
		j = s
		k = G
		l = e
		n = B
		o = d
		p = 5
		goto a
	}
	a4 = cr
	goto ae
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 != 0 {
		goto aI
	}
	N = c
aJ:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(N)+27)))
	a6 = cu | 2
	*(*uint16)(unsafe.Add(a, uint32(N)+27)) = uint16(a6)
	ah = a6
	ai = N
	goto ah
aI:
	N = a5
	goto aJ
ai:
	a7 = 0
	m.StepsLeft = b - 1
	cw = Fn2968(m, t, 71, 787, 2, a7, a7, -1)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = ah
		j = s
		k = t
		l = e
		n = ai
		o = d
		p = 6
		goto a
	}
	a8 = cw
	goto aj
ak:
	H = *(*int32)(unsafe.Add(a, uint32(t)+108))
	cz = base.B2i32(H <= 0)
	if H <= 0 {
		O = cz
		aj = t
		ak = H
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)+104))
	a9 = cA + H*20 - 18
	cB = 4
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(cB)
	ba = a9
	bb = H
	goto al
am:
	P = aj
	Q = e
	bc = O
	goto an
ao:
	bd = cC
	goto ap
aq:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
aL:
	cI = m.G1
	if cI == 0 {
		goto aM
	}
	goto ar
aK:
	m.StepsLeft = b - 1
	Fn3158(m, Q, d, P)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = O
		j = s
		k = P
		l = Q
		n = ak
		o = d
		p = 7
		goto a
	}
	goto aL
aM:
	m.StepsLeft = b
	return
as:
	cK = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(cK+P<<2))) = cL
	goto at
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aE, aF, aG, aH, aI, i, aJ, aK, aL, aM, aN, aO, aP, aQ, d int32
	var v, c, e, n, ao, T, ap, aR, aS, aT, aU, aV, aW, aX, w, aY int32
	var aZ, aq, U, a0, a1, C, f, a2, ar, V, a3, as, at, a4, a5, a6 int32
	var j, x, a7, W, X, Y, Z, aa, y, a8, o, p, a9, k, h, ba int32
	var au, bb, D, E, ab, bc, av, bd, be, g, ac, q, bf, aw, ad, bg int32
	var ax, s, ae, ay, F, af, z, az, bh, bi, aA, aB, G, H, I, bj int32
	var bk, ag, bl, t, r, u, bm, bn, ah, ai, aj, bo, bp, bq, ak, br int32
	var bs, aC, J, bt, al, bu, bv, bw, am, bx, by, A, bz, bA, an, bB int32
	var K, L, N, O, P, bC, bD, bE, bF, bG, bH, l, bI, bJ, bK int32
	var bL, Q, aD, R, S int64
	B = 0
	aE = m.G1
	if aE == 2 {
		goto j
	}
	d = l0
	v = l1
	c = l2
	e = l3
	n = l4
	ao = B
	T = B
	ap = B
	Q = 0
k:
	aR = m.G1
	if aR == 2 {
		goto l
	}
	w = B
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	C = ao
	f = ap
o:
	a2 = m.G1
	if C != 0 {
		goto p
	}
	ar = 1
q:
	V = 0
	a3 = m.G1
	if base.B2i32(a3 == V)|base.B2i32(w == V) != 0 {
		goto r
	}
	as = V
s:
	if as != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = C
	x = T
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	D = d
	E = j
	ab = x
y:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(w == 1) != 0 {
		goto z
	}
A:
	be = m.G1
	if be == 0 {
		an = E
		goto f
	}
	g = D
	ac = E
	q = ab
g:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	ah = n
	ai = ac
	aj = q
	R = Q
C:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
	ak = ai
E:
	br = m.G1
	if br == 0 {
		goto F
	}
	J = ak
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	am = J
I:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(w == 3) != 0 {
		goto J
	}
K:
	A = am
d:
	bz = m.G1
	if bz == 0 {
		goto L
	}
M:
	an = A
f:
	bB = m.G1
	if bB == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 40
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bL = *(*int64)(unsafe.Add(a, uint32(i)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aJ
	v = aQ
	c = aK
	e = aL
	n = aM
	ao = aN
	T = aO
	ap = aP
	Q = bL
	goto k
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = S
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 40
	m.StepsLeft = b
	return 0
l:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = aX
	goto m
n:
	aZ = m.G0
	aq = aZ - 32
	m.G0 = aq
	U = 0
	base.MemoryFill(m, d+4, U, int32(128))
	base.MemoryFill(m, d+204, U, int32(100))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = d
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	C = base.B2i32(a1 == U)
	f = aq
	goto o
p:
	ar = a2
	goto q
r:
	as = ar
	goto s
t:
	at = 0
	m.StepsLeft = b - 1
	Fn2234(m, d, 16779118, at)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		K = d
		L = n
		N = C
		O = T
		S = Q
		P = at
		goto e
	}
	goto u
v:
	if e != 0 {
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		j = 0
		x = a6
		goto w
	}
	an = 7
	goto f
x:
	if x == 0 {
		goto O
	}
	if x&223 != 67 {
		goto P
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if W == 0 {
		goto Q
	}
	if W&223 != 82 {
		goto R
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if X == 0 {
		goto S
	}
	if X&223 != 69 {
		goto T
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if Y == 0 {
		goto U
	}
	if Y&223 != 65 {
		goto V
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z == 0 {
		goto W
	}
	if Z&223 != 84 {
		goto X
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aa == 0 {
		goto Y
	}
	if aa&223 != 69 {
		goto Z
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if y == 0 {
		goto aa
	}
	a8 = base.B2i32(y == 32)
	if y == 32 {
		g = d
		ac = a8
		q = y
		goto g
	}
	o = y + 19316848
	p = 16989331
b:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	k = a9
	h = p
a:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[18]))))
	bb = base.B2i32(au == k)
	if au == k {
		g = d
		ac = bb
		q = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 124453
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16838833
	D = f + 16
	E = 11
	ab = h
	goto y
O:
	k = j
	h = 16989325
	goto a
P:
	o = x + 19316848
	p = 16989325
	goto b
Q:
	k = j
	h = 16989326
	goto a
R:
	o = W + 19316848
	p = 16989326
	goto b
S:
	k = j
	h = 16989327
	goto a
T:
	o = X + 19316848
	p = 16989327
	goto b
U:
	k = j
	h = 16989328
	goto a
V:
	o = Y + 19316848
	p = 16989328
	goto b
W:
	k = j
	h = 16989329
	goto a
X:
	o = Z + 19316848
	p = 16989329
	goto b
Y:
	k = j
	h = 16989330
	goto a
Z:
	o = aa + 19316848
	p = 16989330
	goto b
aa:
	k = j
	h = 16989331
	goto a
z:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, D)
	a = m.M
	b = m.StepsLeft
	av = 1
	bd = m.G1
	if bd == av {
		K = D
		L = n
		N = E
		O = ab
		S = Q
		P = av
		goto e
	}
	goto A
B:
	if n != 0 {
		t = n
		r = 1
		u = q
		goto c
	}
	if v == 0 {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = aw - 1
	if aw <= 0 {
		goto ac
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = q
	s = ad
	ae = bg + ad<<4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ay == 0 {
		aB = ax
		goto h
	}
	F = v
	af = ay
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if z == az {
		goto af
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[18]))))
	if bh != bi {
		aB = z
		goto h
	}
ag:
	aA = 1
	F = F + aA
	af = af + aA
	goto ae
c:
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+242)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(r)
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aD | 274877906944
	ah = t
	ai = r
	aj = u
	R = aD
	goto C
ab:
	t = n
	r = -1
	u = q
	goto c
ac:
	t = n
	r = ad
	u = q
	goto c
ah:
	t = bl
	r = -1
	u = ag
	goto c
h:
	if s != 0 {
		ag = aB
		goto i
	}
	G = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[19]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v+G))))
	if H == I {
		goto aj
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))))
	if bj != bk {
		ag = I
		goto i
	}
ak:
	G = G + 1
	goto ai
af:
	if z != 0 {
		goto ag
	}
	t = F
	r = s
	u = z
	goto c
i:
	bl = base.B2i32(0 < s)
	if 0 < s {
		ax = ag
		s = s - 1
		ae = ae - 16
		goto ad
	}
	goto ah
aj:
	if H != 0 {
		goto ak
	}
	t = H
	r = 0
	u = I
	goto c
D:
	m.StepsLeft = b - 1
	bp = Fn2429(m, g, e)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		K = g
		L = ah
		N = ai
		O = aj
		S = R
		P = 2
		goto e
	}
	ak = bp
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bs != 0 {
		goto al
	}
	aC = ak
am:
	J = aC
	goto G
al:
	aC = 7
	goto am
H:
	if J != 0 {
		A = J
		goto d
	}
	al = 0
	bu = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if bu != 0 {
		A = al
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if bv != 0 {
		A = al
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+276))
	if bw != 0 {
		A = al
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 124474
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838833
	am = 11
	goto I
J:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, f)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		K = g
		L = ah
		N = am
		O = aj
		S = R
		P = 3
		goto e
	}
	goto K
L:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(bA)
	goto M
N:
	m.G0 = f + 32
	m.StepsLeft = b
	return an
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, cN, cO, cP, cQ, cR, g, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var C, s, D, bf, bg, bh, bi, bj, bk, c1, c2, c3, c4, c5, c6, c7 int32
	var y, c8, c9, ab, av, bl, d, bm, aw, bn, bo, bp, bq, k, ax, br int32
	var bs, bt, ay, bu, E, bv, ac, bw, az, bx, by, aA, ad, bz, bA, bB int32
	var bC, bD, bE, da, bF, l, db, F, ae, af, G, aB, e, aC, t, dc int32
	var dd, bG, bH, aD, bI, de, bJ, bK, bL, ag, aE, aF, aG, aH, df, bM int32
	var dg, dh, j, b, H, bN, u, di, bO, bP, ah, x, z, dj, dk, bQ int32
	var dl, dm, A, I, dn, bR, do, dp, bS, dq, ai, dr, bT, aj, ds, dt int32
	var du, B, dv, dw, dx, bU, aI, aJ, ak, dy, dz, bV, aK, aL, aM, dA int32
	var bW, aN, bX, dB, dC, aO, aP, aQ, f, aR, aS, bY, J, bZ, n, aT int32
	var b0, b1, b2, aU, b3, K, b4, al, b5, aV, b6, b7, aW, am, b8, b9 int32
	var ca, cb, cc, cd, dD, ce, o, dE, L, N, an, dF, cf, cg, ch, ci int32
	var ao, aX, aY, aZ, a0, a1, dG, cj, a2, dH, dI, dJ, O, dK, ck, dL int32
	var a3, dM, dN, p, q, a4, cl, cm, cn, a5, co, P, cp, ap, cq, a6 int32
	var cr, cs, a7, aq, ct, cu, cv, cw, cx, cy, dO, cz, r, cA, dP, dQ int32
	var cB, dR, dS, cC, dT, a8, a9, cD, dU, dV, dW, Q, R, S, T, U int32
	var V, W, X, Y, dX, dY, dZ, d0, d1, d2, h, d3, d4, d5 int32
	var ba, d6, d7, d8, cE, cF, cG, cH, ar, cI, cJ, cK, i, as, bb, at int64
	var v, bc, bd, be, d9, cL, au, cM, Z, aa int64
	w = 0
	ba = 0
	cN = m.G1
	if cN == 2 {
		goto j
	}
	C = l0
	s = l1
	D = l2
	bf = w
	bg = w
	bh = w
	bi = w
	bj = w
	cE = ba
	bk = w
	cF = ba
	cG = ba
k:
	c1 = m.G1
	if c1 == 2 {
		goto l
	}
	y = w
m:
	c8 = m.G1
	if c8 == 0 {
		goto n
	}
	af = bf
	G = bg
	aB = bh
	e = bi
	aC = bj
	i = cE
	t = bk
	as = cF
	bb = cG
o:
	dc = m.G1
	if dc == 0 {
		goto p
	}
	ag = C
	aE = s
	aF = D
	aG = af
	aH = G
q:
	df = m.G1
	bM = 0
	if base.B2i32(df == bM)|base.B2i32(y == bM) != 0 {
		goto r
	}
s:
	dh = m.G1
	if dh == 0 {
		goto e
	}
	j = ag
	b = aE
	H = aF
	bN = aG
	u = aH
t:
	di = m.G1
	if di == 0 {
		goto u
	}
	ah = bN
	x = aB
	z = aC
v:
	dj = m.G1
	if dj == 0 {
		goto w
	}
	A = H
	I = ah
	v = as
x:
	dn = m.G1
	if I != 0 {
		goto y
	}
	bR = 1
z:
	if bR != 0 {
		goto A
	}
	aj = I
B:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	B = x
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	bU = A
F:
	aI = bU
	aJ = aj
	ak = B
	bc = v
G:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	aK = aI
	aL = aJ
	aM = ak
	bd = bc
h:
	dA = m.G1
	if dA == 0 {
		goto I
	}
J:
	bW = aK
	aN = aL
	bX = aM
	be = bd
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
	ao = bW
	aX = aN
	aY = u
	aZ = bX
	a0 = z
	a1 = t
M:
	dG = m.G1
	if ao != 0 {
		goto N
	}
	cj = 1
O:
	if cj != 0 {
		goto P
	}
	a3 = aY
	au = i
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	cA = a3
	cM = au
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	a8 = j
	a9 = b
	cD = cA
U:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(y == 4) != 0 {
		goto V
	}
e:
	dW = m.G1
	if dW == 0 {
		goto W
	}
X:
	m.StepsLeft = c
	return
j:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 60
	cR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d6 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	d7 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	d8 = *(*int64)(unsafe.Add(a, uint32(g)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = cS
	s = c0
	D = cT
	bf = cU
	bg = cV
	bh = cW
	bi = cX
	bj = cY
	cE = d6
	bk = cZ
	cF = d7
	cG = d8
	goto k
d:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = Y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = bb
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 60
	m.StepsLeft = c
	return
l:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	y = c7
	goto m
n:
	c9 = m.G0
	ab = c9 - 48
	m.G0 = ab
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	cH = *(*int64)(unsafe.Add(a, uint32(s)+24))
	d = bl + base.I32_wrap_i64(cH)
	bm = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aw = bm & 255
	if 0 <= bm {
		F = aw
		ae = d
		ar = 1
		goto f
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bo = bn & 255
	if 0 <= bn {
		goto Y
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= bp {
		goto Z
	}
	k = ab + 40
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ax {
		goto aa
	}
	br = 255
	bs = ax & br
	bt = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ay = bt & br
	if 0 <= bt {
		goto ab
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	E = (bu&127 | bs<<14) & 2080895
	if 0 <= bu {
		goto ac
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	ac = (ay<<14 | bv&127) & 2080895
	if 0 <= bv {
		goto ad
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	az = bw | E<<14
	bx = base.I32_extend8_s(bw)
	if 0 <= bx {
		goto ae
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aA = by&255 | ac<<14
	ad = ac | E<<7
	if 0 <= by {
		goto af
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	bA = bz&255 | az<<14
	if 0 <= bz {
		goto ag
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	bD = bC&255 | aA<<14
	bE = bA & 2080895
	if 0 <= bC {
		goto ah
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bF = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bD<<8&532709120|(da|bE<<(uint(bF)%32))) | base.I64_extend_i32_u(int32(uint32(bx)>>3)&bF|ad<<4)<<32
	l = 9
a:
	db = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	F = db & 2147483647
	ae = d
	ar = base.I64_extend_i32_u(l)
f:
	cI = ar + cH
	cJ = cI + base.I64_extend_i32_u(F)
	cK = int64(*(*int32)(unsafe.Add(a, uint32(av)+8)))
	af = base.B2i32(cK < cJ)
	G = F
	aB = av
	e = ab
	aC = ae
	i = cJ
	t = bl
	as = cK
	bb = cI
	goto o
Y:
	F = bo | aw<<7&16256
	ae = d
	ar = 2
	goto f
Z:
	bq = bo << 7 & 16256
	F = bq | aw<<14&2080768 | bp
	ae = bq
	ar = 3
	goto f
aa:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ax) & 255
	l = 1
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bs<<7&16256 | ay)
	l = 2
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(E | ay<<7&16256)
	l = 3
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ac | E<<7)
	l = 4
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(az|ac<<7) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 5
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aA|az<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	l = 6
	goto a
ag:
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bA&-266354561|aA<<(uint(bB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
	l = bB
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bD&-266354561|bE<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
	l = 8
	goto a
p:
	if af != 0 {
		aD = af
		goto i
	}
	dd = base.B2i32(G == 0)
	if G == 0 {
		aD = dd
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+76))
	bH = base.B2i32(D <= bG)
	if D <= bG {
		j = C
		b = s
		H = D
		bN = bH
		u = G
		goto t
	}
	aD = bH
i:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = 267
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(de)))
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	ag = bK
	aE = bJ
	aF = bL
	aG = aD
	aH = bI
	goto q
r:
	m.StepsLeft = c - 1
	Fn3637(m, ag, 16982932, e)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		Q = ag
		R = aE
		S = aF
		T = aG
		U = aH
		V = aB
		W = aC
		Z = i
		X = t
		aa = as
		Y = 0
		goto d
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bO = H + u
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = bO
	x = bP
	z = base.B2i32(uint32(bP) < uint32(bO))
	goto v
w:
	if z == 0 {
		goto ai
	}
	if x != 0 {
		goto aj
	}
	bQ = 64
ak:
	at = base.I64_extend_i32_s(bQ)
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(at) < uint64(base.I64_extend_i32_u(ah)) {
		at = at << 1
		goto al
	}
	dl = *(*int32)(unsafe.Add(a, _consts[20]))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = dm
	I = dl
	v = at
	goto x
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aI = H
	aJ = ah
	ak = dk
	bc = as
	goto G
aj:
	bQ = x
	goto ak
y:
	bR = dn
	goto z
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(y == 1) != 0 {
		goto am
	}
	ai = I
an:
	dr = m.G1
	if ai != 0 {
		goto ao
	}
	bT = 1
ap:
	if bT == 0 {
		aK = A
		aL = ai
		aM = x
		bd = v
		goto h
	}
	aj = ai
	goto B
am:
	m.StepsLeft = c - 1
	dp = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	bS = 1
	dq = m.G1
	if dq == bS {
		Q = j
		R = b
		S = A
		T = I
		U = u
		V = x
		W = z
		Z = i
		X = t
		aa = v
		Y = bS
		goto d
	}
	ai = dp
	goto an
ao:
	bT = dr
	goto ap
C:
	m.StepsLeft = c - 1
	dt = Fn2177(m, A, v)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		Q = j
		R = b
		S = A
		T = aj
		U = u
		V = x
		W = z
		Z = i
		X = t
		aa = v
		Y = 2
		goto d
	}
	B = dt
	goto D
E:
	dw = base.B2i32(B == 0)
	if B == 0 {
		aK = dw
		aL = aj
		aM = B
		bd = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(v)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = dx
	goto F
H:
	if u != 0 {
		goto aq
	}
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = u + dz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = bV
	aN = aJ
	bX = ak
	be = bc
	goto K
aq:
	base.MemoryCopy(m, aI+ak, t+base.I32_wrap_i64(bb), u)
	goto ar
I:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 7
	goto J
L:
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(i)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dC
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ <= aO {
		goto as
	}
	f = aO + t
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aS = aR & 255
	if 0 <= aR {
		L = 1
		N = aS
		an = aR
		goto g
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	J = bY & 255
	if 0 <= bY {
		goto at
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= bZ {
		goto au
	}
	n = e + 40
	aT = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aT {
		goto av
	}
	b0 = 255
	b1 = aT & b0
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aU = b2 & b0
	if 0 <= b2 {
		goto aw
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	K = (b3&127 | b1<<14) & 2080895
	if 0 <= b3 {
		goto ax
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	al = (aU<<14 | b4&127) & 2080895
	if 0 <= b4 {
		goto ay
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aV = b5 | K<<14
	b6 = base.I32_extend8_s(b5)
	if 0 <= b6 {
		goto az
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aW = b7&255 | al<<14
	am = al | K<<7
	if 0 <= b7 {
		goto aA
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	b9 = b8&255 | aV<<14
	if 0 <= b8 {
		goto aB
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	cc = cb&255 | aW<<14
	cd = b9 & 2080895
	if 0 <= cb {
		goto aC
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ce = 15
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cc<<8&532709120|(dD|cd<<(uint(ce)%32))) | base.I64_extend_i32_u(int32(uint32(b6)>>3)&ce|am<<4)<<32
	o = 9
b:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	L = o
	N = dE & 2147483647
	an = J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + L
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + dF
	cf = L
	cg = N
	ch = an
	ci = f
aD:
	d9 = int64(*(*int32)(unsafe.Add(a, uint32(aP)+8)))
	ao = base.B2i32(i < d9)
	aX = cf
	aY = aP
	aZ = cg
	a0 = ch
	a1 = ci
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 1
	cf = aN
	cg = aQ
	ch = z
	ci = t
	goto aD
at:
	L = 2
	N = J | aS<<7&16256
	an = J
	goto g
au:
	L = 3
	N = aS<<14&2080768 | J<<7&16256 | bZ
	an = J
	goto g
av:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aT) & 255
	o = 1
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(b1<<7&16256 | aU)
	o = 2
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(K | aU<<7&16256)
	o = 3
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(al | K<<7)
	o = 4
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aV|al<<7) | base.I64_extend_i32_u(int32(uint32(K)>>18))<<32
	o = 5
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aW|aV<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	o = 6
	goto b
aB:
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(b9&-266354561|aW<<(uint(ca)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
	o = ca
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cc&-266354561|cd<<7) | base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
	o = 8
	goto b
N:
	cj = dG
	goto O
P:
	a2 = aY
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(y == 3) != 0 {
		goto aF
	}
aG:
	dJ = m.G1
	if dJ == 0 {
		goto aH
	}
	ck = a2
aI:
	dL = m.G1
	if dL != 0 {
		goto aJ
	}
	cL = 4
aK:
	a3 = ck
	au = cL
	goto Q
aF:
	m.StepsLeft = c - 1
	Fn3700(m, j, b)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		Q = j
		R = b
		S = ao
		T = aX
		U = a2
		V = aZ
		W = a0
		Z = i
		X = a1
		aa = be
		Y = 3
		goto d
	}
	goto aG
aH:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		cA = O
		cM = i
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dK <= 4 {
		a2 = O
		goto aE
	}
	ck = O
	goto aI
aJ:
	cL = i
	goto aK
R:
	dN = *(*int32)(unsafe.Add(a, uint32(a3)))
	p = dN + base.I32_wrap_i64(au)
	q = b + 88
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= a4 {
		goto aL
	}
	cl = 255
	cm = a4 & cl
	cn = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	a5 = cn & cl
	if 0 <= cn {
		goto aM
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	P = (co&127 | cm<<14) & 2080895
	if 0 <= co {
		goto aN
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	ap = (a5<<14 | cp&127) & 2080895
	if 0 <= cp {
		goto aO
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	a6 = cq | P<<14
	cr = base.I32_extend8_s(cq)
	if 0 <= cr {
		goto aP
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	a7 = cs&255 | ap<<14
	aq = ap | P<<7
	if 0 <= cs {
		goto aQ
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	cu = ct&255 | a6<<14
	if 0 <= ct {
		goto aR
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	cx = cw&255 | a7<<14
	cy = cu & 2080895
	if 0 <= cw {
		goto aS
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	cz = 15
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cx<<8&532709120|(dO|cy<<(uint(cz)%32))) | base.I64_extend_i32_u(int32(uint32(cr)>>3)&cz|aq<<4)<<32
	r = 9
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au + base.I64_extend_i32_u(r)
	goto e
aL:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a4) & 255
	r = 1
	goto c
aM:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cm<<7&16256 | a5)
	r = 2
	goto c
aN:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(P | a5<<7&16256)
	r = 3
	goto c
aO:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(ap | P<<7)
	r = 4
	goto c
aP:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a6|ap<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	r = 5
	goto c
aQ:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a7|a6<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aq)>>18))<<32
	r = 6
	goto c
aR:
	cv = 7
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cu&-266354561|a7<<(uint(cv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aq)>>11))<<32
	r = cv
	goto c
aS:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cx&-266354561|cy<<7) | base.I64_extend_i32_u(int32(uint32(aq)>>4))<<32
	r = 8
	goto c
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if dQ != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 267
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	dT = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	a8 = cC
	a9 = e + 16
	cD = cB
	goto U
V:
	m.StepsLeft = c - 1
	Fn3637(m, a8, 16982932, a9)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		Q = a8
		R = a9
		S = ao
		T = aX
		U = cD
		V = aZ
		W = a0
		Z = cM
		X = a1
		aa = be
		Y = 4
		goto d
	}
	goto e
W:
	m.G0 = e + 48
	goto X
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, t, f int32
	var u, ao, ap, aq, ar, bc, bd, be, bf, bg, bh, bi, h, bj, bk, as int32
	var K, bl, at, g, i, e, A, bm, L, bn, B, N, bo, au, bp, bq int32
	var O, P, br, av, b, d, bs, x, bt, aw, bu, ax, bv, bw, bx, by int32
	var k, ay, bz, Q, az, bA, bB, bC, aA, aB, bD, bE, R, S, l, C int32
	var bF, aC, bG, T, aD, bH, bI, aE, bJ, bK, U, aF, aG, V, W, bL int32
	var aH, D, X, bM, bN, bO, bP, aI, E, Y, bQ, aJ, y, bR, aK, aL int32
	var aM, Z, aN, aO, aP, aQ, aR, aS, aT, aa, v, aU, aV, ab, ac, bS int32
	var z, aW, aX, ad, bT, aY, F, ae, bU, af, ag, bV, bW, ah, bX, aZ int32
	var ai, aj, ak, bY, bZ, G, H, b0, b1, b2, I, al, am, an, b3, b4 int32
	var b5, n, o, p, q, r, b6, b7, b8, b9, ca, cb, s, cc, cd, ce int32
	var J int64
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	t = l0
	f = l1
	u = l2
	ao = w
	ap = w
	aq = w
	ar = w
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = w
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	g = ao
	i = ap
	e = aq
	A = ar
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	B = t
	N = A
o:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(h == au) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	O = B
	P = N
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	av = P
u:
	b = O
	d = av
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	x = f
x:
	bt = m.G1
	if x != 0 {
		goto y
	}
	aw = 1
z:
	if aw != 0 {
		goto A
	}
B:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	l = x
	C = g
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	D = l
	X = C
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	aI = D
L:
	E = aI
	Y = X
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	F = E
	ae = Y
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ag = F
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	ah = ag
b:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	aZ = b
	ai = ah
	aj = ae
	ak = d
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	G = aZ
	H = ai
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	I = G
	al = H
	am = aj
	an = ak
c:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	m.StepsLeft = c
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	t = a5
	f = a6
	u = a7
	ao = a8
	ap = bb
	aq = a9
	ar = ba
	goto i
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = r
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = i
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = c
	return
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	bk = m.G0
	as = bk - 32
	m.G0 = as
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K&8192 != 0 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	at = bl
ae:
	g = K
	i = at
	e = as
	A = base.B2i32(0 <= f)
	goto m
ad:
	at = int32(uint32(K)>>15) & 127
	goto ae
n:
	if A != 0 {
		O = t
		P = A
		goto s
	}
	L = f + i
	if 0 <= L {
		b = t
		d = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0 - i
	bn = *(*int32)(unsafe.Add(a, _consts[21]))
	B = bn
	N = L
	goto o
p:
	m.StepsLeft = c - 1
	Fn4959(m, B, 16895307, e)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = B
		o = f
		p = g
		q = N
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 536870911 <= uint32(f) {
		aZ = O
		ai = f
		aj = g
		ak = P
		goto U
	}
	av = f
	goto u
w:
	if b == 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	if g&2048|b&3 != 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	x = base.B2i32(g&16415 != 16389)
	goto x
y:
	aw = bt
	goto z
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
ag:
	goto B
af:
	m.StepsLeft = c - 1
	Fn9432(m, b)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		n = b
		o = x
		p = g
		q = d
		r = ax
		goto a
	}
	goto ag
C:
	m.StepsLeft = c - 1
	Fn3880(m, b)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = b
		o = x
		p = g
		q = d
		r = 2
		goto a
	}
	goto D
E:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto ah
	}
	if k&16777216 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = k
	S = bE
d:
	l = R
	C = base.B2i32(d < S)
	goto F
ah:
	if k&31 == 26 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bz
ak:
	az = 66584576
	if Q&az != az {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+16))))
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = bC
	aB = bB - 12
am:
	R = aA
	S = int32(uint32(aB) >> 2)
	goto d
aj:
	if k&131072 != 0 {
		goto an
	}
	ay = 1610612736
ao:
	Q = ay
	goto ak
an:
	ay = 1879048193
	goto ao
al:
	aA = k
	aB = int32(uint32(Q)>>17) & 508
	goto am
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	R = k
	S = bD
	goto d
G:
	if C != 0 {
		E = l
		Y = C
		goto M
	}
	if l&8192 != 0 {
		goto ap
	}
	if l&16777216 != 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = bK
e:
	aF = base.I32_div_s(U, int32(2))
	aG = 16
	if aG < aF {
		goto ar
	}
	V = aG
as:
	W = 536870911 - d
	bL = base.I32_div_s(W, int32(2))
	if V < W {
		goto at
	}
	aH = bL
au:
	D = d + aH
	X = W
	goto H
ap:
	if l&31 == 26 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	T = bG
aw:
	aD = 66584576
	if T&aD != aD {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+16))))
	aE = bI - 12
ay:
	U = int32(uint32(aE) >> 2)
	goto e
av:
	if l&131072 != 0 {
		goto az
	}
	aC = 1610612736
aA:
	T = aC
	goto aw
az:
	aC = 1879048193
	goto aA
ax:
	aE = int32(uint32(T)>>17) & 508
	goto ay
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = bJ
	goto e
ar:
	V = aF
	goto as
at:
	aH = V
	goto au
I:
	m.StepsLeft = c - 1
	Fn3905(m, b, D)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = b
		o = D
		p = X
		q = d
		r = 3
		goto a
	}
	goto J
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = bP
	goto L
N:
	if i < d {
		goto aB
	}
	z = E
	aW = Y
aC:
	if d < i {
		ad = z
		goto f
	}
	if z&8192 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d + 1
	ad = z
f:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	if ad&8192 != 0 {
		goto aE
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aY = bT
aF:
	*(*int32)(unsafe.Add(a, uint32(aY+d<<2))) = u
	F = base.B2i32(u == 0)
	ae = aW
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	aJ = d - i
	y = aJ + 1
	if E&8192 != 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aK = bR
aH:
	if y == 0 {
		ac = y
		goto g
	}
	aL = i<<2 + aK
	aM = y & 7
	if aM != 0 {
		goto aI
	}
	aT = aL
	aa = y
aJ:
	if uint32(aJ) < 7 {
		ac = aa
		goto g
	}
	v = aT
	aU = aa
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = J
	*(*int64)(unsafe.Add(a, uint32(v+24))) = J
	*(*int64)(unsafe.Add(a, uint32(v+16))) = J
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(v+aV))) = J
	ab = aU - aV
	if ab != 0 {
		v = v + 32
		aU = ab
		goto aK
	}
	ac = ab
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	z = bS
	aW = ac
	goto aC
aG:
	aK = b + 12
	goto aH
aI:
	Z = aL
	aN = y
	aO = aM
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aP = Z + 4
	aQ = 1
	aR = aN - aQ
	aS = aO - aQ
	if aS != 0 {
		Z = aP
		aN = aR
		aO = aS
		goto aL
	}
	aT = aP
	aa = aR
	goto aJ
aD:
	aX = d<<15 + 32768 | z&-4161537
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	ad = aX
	goto f
aE:
	aY = b + 12
	goto aF
P:
	if F != 0 {
		ah = F
		goto b
	}
	af = u & 3
	if af != 0 {
		ah = af
		goto b
	}
	ag = af
	goto Q
R:
	m.StepsLeft = c - 1
	Fn5526(m, b, u)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		n = b
		o = ag
		p = ae
		q = d
		r = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	m.G0 = e + 32
	m.StepsLeft = c
	return
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	bZ = *(*int32)(unsafe.Add(a, _consts[21]))
	G = bZ
	H = e + 16
	goto W
X:
	m.StepsLeft = c - 1
	Fn4959(m, G, 16863379, H)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		n = G
		o = H
		p = aj
		q = ak
		r = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = c - 1
	Fn5100(m, I)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = I
		o = al
		p = am
		q = an
		r = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, df, dg, dh, di, dj, n, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, c, E, as, p, q, bk, bl, bm, bn, bo, bp, bq, dw int32
	var dx, dy, dz, dA, dB, dC, e, dD, br, bs, bt, k, bu, S, at, F int32
	var bv, bw, l, T, dE, au, dF, bx, U, G, dG, V, dH, by, av, dI int32
	var bz, dJ, dK, bA, dL, dM, bB, aw, W, dN, dO, bC, bD, X, d, dP int32
	var bE, dQ, H, dR, dS, dT, bF, dU, bG, dV, bH, bI, Y, dW, dX, dY int32
	var dZ, d0, d1, bJ, d2, d3, ax, Z, d4, d5, d6, d7, d8, d9, ea, ay int32
	var eb, bK, ec, ed, az, ee, ef, bL, eg, bM, bN, eh, ei, ej, ek, el int32
	var em, bO, en, eo, ep, eq, er, bP, es, bQ, aA, et, bR, eu, ev, ew int32
	var ex, ey, aa, ez, eA, eB, eC, ab, aB, aC, bS, eD, eE, eF, eG, eH int32
	var eI, eJ, bT, eK, eL, aD, eM, bU, aE, eN, eO, bV, eP, eQ, eR, eS int32
	var eT, eU, eV, ac, eW, eX, eY, bW, eZ, aF, e0, ad, e1, bX, e2, e3 int32
	var e4, e5, e6, e7, e8, v, e9, fa, fb, fc, fd, fe, ff, bY, fg, bZ int32
	var fh, fi, fj, b0, fk, fl, b1, b2, fm, fn, fo, fp, fq, fr, b3, fs int32
	var ft, fu, fv, fw, b4, fx, I, fy, b5, aG, fz, b6, fA, fB, fC, fD int32
	var fE, fF, fG, w, fH, fI, fJ, fK, fL, fM, fN, b7, fO, b8, fP, fQ int32
	var fR, b9, fS, fT, ca, cb, fU, fV, fW, fX, fY, fZ, cc, f0, f1, f2 int32
	var f3, f4, cd, f5, P, f6, ce, cf, x, J, f7, f8, f9, cg, ga, ch int32
	var ci, ae, gb, gc, gd, ge, gf, gg, cj, gh, gi, aH, af, gj, gk, gl int32
	var gm, gn, gp, gq, aI, gr, ck, gs, gt, aJ, gu, gv, cl, gw, cm, cn int32
	var gx, gy, gz, gA, gB, gC, co, gD, gE, gF, gG, gH, cp, K, cq, gI int32
	var cr, cs, ct, cu, aK, ag, aL, gJ, aM, gK, gL, gM, gN, gO, L, gP int32
	var gQ, gR, gS, gT, gU, ah, ai, aN, aj, aO, cv, gV, Q, gW, gX, gY int32
	var gZ, g0, g1, g2, aP, g3, cw, aQ, g4, g5, r, g6, g7, cx, R, g8 int32
	var aR, aS, cy, g9, aT, cz, ha, cA, hb, hc, cB, cC, cD, cE, hd, he int32
	var hf, hg, hh, hi, N, hj, hk, hl, cF, hm, cG, s, y, cH, hn, ak int32
	var ho, cI, al, hp, cJ, hq, hr, hs, ht, hu, am, hv, hw, hx, hy, an int32
	var aU, aV, cK, hz, hA, hB, hC, hD, hE, hF, cL, hG, hH, aW, hI, cM int32
	var aX, hJ, hK, cN, hL, hM, hN, hO, hP, hQ, hR, ao, hS, hT, hU, cO int32
	var hV, aY, hW, ap, O, hX, aZ, hY, hZ, h0, h1, h2, a0, h3, h4, h5 int32
	var t, cP, a1, h6, h7, h8, h9, ia, ib, ic, a2, id, ie, cQ, cR, ig int32
	var a3, a4, ih, cS, a5, ii, ij, z, ik, a6, il, im, in, io, cT, ip int32
	var cU, cV, iq, cW, cX, cY, ir, is, it, iu, iv, iw, a7, ix, iy, iz int32
	var a8, iA, A, iB, iC, iD, cZ, iE, c0, c1, a9, iF, iG, iH, iI, iJ int32
	var iK, c2, iL, iM, ba, aq, iN, iO, iP, iQ, iR, iS, iT, bb, iU, c3 int32
	var iV, iW, bc, iX, iY, c4, iZ, c5, c6, i0, i1, i2, i3, i4, i5, c7 int32
	var i6, i7, i8, i9, bd, be, bf, ja, B, C, D, jb, c8, c9, da, jc int32
	var bg, bh, bi, jd, je, ar, jf, jg, jh, db, dc, dd, de, ji, jj, bj int32
	var jk, jl, jm, f, g, h, i, j, jn, jo, jp, jq, jr, js, o, jt int32
	var ju, jv int32
	_, _, _ = ef, gv, iY
	u = 0
	df = m.G1
	if df == 2 {
		goto z
	}
	c = l0
	E = l1
	as = l2
	p = l3
	q = l4
	bk = u
	bl = u
	bm = u
	bn = u
	bo = u
	bp = u
	bq = u
A:
	dw = m.G1
	if dw == 2 {
		goto B
	}
	e = u
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	bt = bk
	k = bm
	bu = bo
	S = bp
	at = bq
E:
	F = as
	bv = bt
	bw = bl
	l = bn
	T = bu
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto G
	}
	U = bv
	G = bw
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	V = U
J:
	dH = m.G1
	if dH == 0 {
		goto K
	}
	av = V
L:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(e == bz) != 0 {
		goto M
	}
	bA = av
N:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	bB = G
P:
	aw = bA
	W = bB
e:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	X = aw
	d = W
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	H = X
T:
	dR = m.G1
	if dR == 0 {
		goto U
	}
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	bG = H
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	Y = bG
Z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
ab:
	er = m.G1
	if er == 0 {
		bd = Y
		be = d
		bf = l
		goto f
	}
	bP = Y
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	aA = bP
ae:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 3) != 0 {
		goto af
	}
	aF = aA
ag:
	e0 = m.G1
	if e0 == 0 {
		B = aF
		C = d
		D = l
		goto b
	}
	ad = aF
g:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	I = ad
ai:
	fy = m.G1
	if fy == 0 {
		goto aj
	}
	aG = I
ak:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	P = aG
am:
	f6 = m.G1
	if f6 == 0 {
		goto an
	}
	cf = l
ao:
	x = P
	J = cf
ap:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	cg = d
ar:
	ga = m.G1
	if ga == 0 {
		goto as
	}
	ae = cg
at:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
av:
	gH = m.G1
	if gH == 0 {
		bd = x
		be = ae
		bf = J
		goto f
	}
	cp = x
	K = ae
	cq = J
aw:
	gI = m.G1
	if gI == 0 {
		goto ax
	}
	ct = cp
	cu = cq
ay:
	aK = ct
	ag = K
	aL = cu
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 8) != 0 {
		goto aA
	}
	cG = aK
aB:
	s = cG
	y = ag
	cH = aL
aC:
	hn = m.G1
	if hn != 0 {
		goto aD
	}
	ak = base.B2i32(s == 2)
aE:
	ho = m.G1
	if ho == 0 {
		goto aF
	}
	al = ak
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	aY = s
aI:
	hW = m.G1
	if hW == 0 {
		B = aY
		C = y
		D = al
		goto b
	}
	ap = aY
	O = al
aJ:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto aK
	}
	A = y
aL:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
	cZ = ap
aN:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	a9 = cZ
aP:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	bd = a9
	be = A
	bf = O
f:
	ja = m.G1
	if ja == 0 {
		goto aS
	}
aT:
	B = bd
	C = be
	D = bf
b:
	jb = m.G1
	if jb == 0 {
		goto aU
	}
	c8 = B
	c9 = C
	da = D
aV:
	jc = m.G1
	if jc == 0 {
		goto aW
	}
	bg = c8
	bh = c9
	bi = da
aX:
	jd = m.G1
	if jd == 0 {
		goto aY
	}
	ar = c
aZ:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
a1:
	jh = m.G1
	if jh == 0 {
		goto a2
	}
	db = ar
	dc = bg
	dd = bh
	de = bi
a3:
	ji = m.G1
	if ji == 0 {
		goto a4
	}
	bj = db
a5:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 14) != 0 {
		goto a6
	}
a7:
	jm = m.G1
	if jm == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 48
	dj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	do = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+40))
	du = *(*int32)(unsafe.Add(a, uint32(n)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = dk
	E = dv
	as = dl
	p = dm
	q = dn
	bk = do
	bl = dp
	bm = dq
	bn = dr
	bo = ds
	bp = dt
	bq = du
	goto A
a:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = j
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = at
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 48
	m.StepsLeft = b
	return
B:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	e = dC
	goto C
D:
	br = m.G0
	bs = br - 16
	m.G0 = bs
	bt = br
	k = bs
	bu = as << 2
	S = c + 12
	at = c + 20
	goto E
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 != 0 {
		goto a9
	}
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = dF
ba:
	U = base.B2i32(bx <= F)
	G = au
	goto H
a9:
	bx = int32(uint32(au)>>15) & 127
	goto ba
I:
	if U != 0 {
		c8 = U
		c9 = G
		da = l
		goto aV
	}
	V = base.B2i32(E == 2)
	goto J
K:
	if V != 0 {
		aw = V
		W = G
		goto e
	}
	by = base.B2i32(F <= 0)
	if F <= 0 {
		aw = by
		W = G
		goto e
	}
	av = by
	goto L
M:
	m.StepsLeft = b - 1
	dJ = Fn9521(m, p, E)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = c
		g = av
		h = G
		i = l
		j = 0
		goto a
	}
	bA = dJ
	goto N
O:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = dM
	goto P
Q:
	if W&8192 != 0 {
		goto bb
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	bC = dO
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+T)))
	X = base.B2i32(bD == 0)
	d = bD
	goto R
bb:
	bC = S
	goto bc
S:
	if X != 0 {
		ad = X
		goto g
	}
	bE = d & 3
	if bE != 0 {
		ad = bE
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	H = dQ&31 - 5
	goto T
U:
	switch H {
	case 0:
	default:
		aG = H
		goto ak
	case 2:
		bP = H
		goto ac
	}
	goto V
W:
	m.StepsLeft = b - 1
	dT = Fn9521(m, p, d)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dU = m.G1
	if dU == bF {
		f = c
		g = H
		h = d
		i = l
		j = bF
		goto a
	}
	bG = dT
	goto X
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		B = bI
		C = d
		D = l
		goto b
	}
	Y = bI
	goto Z
aa:
	dX = m.G1
	if dX == 2 {
		goto bd
	}
	ax = p
	Z = d
be:
	d4 = m.G1
	if d4 == 2 {
		goto bf
	}
	ay = 0
bg:
	eb = m.G1
	bK = 0
	if base.B2i32(eb == bK)|base.B2i32(ay == bK) != 0 {
		goto bh
	}
	az = Z
bi:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ay == 1) != 0 {
		goto bj
	}
h:
	eq = m.G1
	if eq == 1 {
		f = c
		g = Y
		h = d
		i = l
		j = 2
		goto a
	}
	goto ab
bd:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ax = d2
	Z = d3
	goto be
i:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	goto h
bf:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto bg
bh:
	m.StepsLeft = b - 1
	ec = Fn4484(m, Z)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bM = Z
		bN = 0
		goto i
	}
	az = ec
	goto bi
bj:
	m.StepsLeft = b - 1
	ef = Fn4516(m, ax, az)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eg = m.G1
	if eg == bL {
		bM = az
		bN = bL
		goto i
	}
	goto h
ad:
	bQ = base.B2i32(c == d)
	if c == d {
		bg = bQ
		bh = d
		bi = l
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aA = bQ
	goto ae
af:
	bR = 0
	eu = m.G1
	if eu == 2 {
		goto bk
	}
	ab = 1844
	aB = d
	aC = k
	bS = bR
bl:
	eD = m.G1
	if eD == 2 {
		goto bm
	}
	bT = bR
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	aD = bS
bp:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bq
	}
	bV = ab
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = aA
		h = d
		i = l
		j = 3
		goto a
	}
	aF = bW
	goto ag
bk:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ez
	aB = eA
	aC = eB
	bS = eC
	goto bl
bt:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aE
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bW = 0
	goto j
bm:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bn
bo:
	m.StepsLeft = b - 1
	eL = Fn5177(m)
	a = m.M
	b = m.StepsLeft
	aD = eL
	goto bp
bq:
	aE = 0
	m.StepsLeft = b - 1
	eN = Fn10118(m, ab, aB, aE, aC, aE, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bt
	}
	bV = eN
	goto br
bs:
	bW = bV
	goto j
ah:
	bX = 0
	e2 = m.G1
	if e2 == 2 {
		goto bu
	}
	v = d
bv:
	e9 = m.G1
	if e9 == 2 {
		goto bw
	}
	bY = bX
bx:
	fg = m.G1
	if fg != 0 {
		goto by
	}
	bZ = base.B2i32(v == 0)
bz:
	fh = m.G1
	if fh == 0 {
		goto bA
	}
bB:
	fj = m.G1
	b0 = 0
	if base.B2i32(fj == b0)|base.B2i32(bY == b0) != 0 {
		goto bC
	}
	b1 = v
bD:
	b2 = b1
bE:
	fm = m.G1
	if fm == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		f = c
		g = ad
		h = d
		i = l
		j = 4
		goto a
	}
	I = b4
	goto ai
bu:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	v = e8
	goto bv
bG:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + b3
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = v
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + b3
	b4 = 0
	goto k
bw:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bY = ff
	goto bx
by:
	bZ = bX
	goto bz
bA:
	if bZ != 0 {
		goto l
	}
	if v&3 != 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if fi&31 == 5 {
		b2 = v
		goto bE
	}
l:
	goto bB
bC:
	m.StepsLeft = b - 1
	fk = Fn7540(m, v, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bG
	}
	b1 = fk
	goto bD
bF:
	b4 = b2
	goto k
aj:
	b5 = base.B2i32(I != 2)
	if I != 2 {
		x = I
		J = b5
		goto ap
	}
	aK = I
	ag = d
	aL = b5
	goto az
al:
	b6 = 0
	fA = m.G1
	if fA == 2 {
		goto bH
	}
	w = d
bI:
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	b7 = b6
bK:
	fO = m.G1
	if fO != 0 {
		goto bL
	}
	b8 = base.B2i32(w == 0)
bM:
	fP = m.G1
	if fP == 0 {
		goto bN
	}
bO:
	fR = m.G1
	b9 = 0
	if base.B2i32(fR == b9)|base.B2i32(b7 == b9) != 0 {
		goto bP
	}
	ca = w
bQ:
	cb = ca
bR:
	fU = m.G1
	if fU == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		f = c
		g = aG
		h = d
		i = l
		j = 5
		goto a
	}
	P = cd
	goto am
bH:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	w = fG
	goto bI
bT:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + cc
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = w
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + cc
	cd = 0
	goto m
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b7 = fN
	goto bK
bL:
	b8 = b6
	goto bM
bN:
	if b8 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if fQ&31 == 5 {
		cb = w
		goto bR
	}
n:
	goto bO
bP:
	m.StepsLeft = b - 1
	fS = Fn7540(m, w, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bT
	}
	ca = fS
	goto bQ
bS:
	cd = cb
	goto m
an:
	ce = base.B2i32(P == 2)
	if P == 2 {
		cp = P
		K = d
		cq = ce
		goto aw
	}
	cf = ce
	goto ao
aq:
	m.StepsLeft = b - 1
	f8 = Fn9521(m, p, x)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = c
		g = x
		h = d
		i = J
		j = 6
		goto a
	}
	cg = f8
	goto ar
as:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		B = x
		C = ci
		D = J
		goto b
	}
	ae = ci
	goto at
au:
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	aH = p
	af = x
bV:
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aI = 0
bX:
	gr = m.G1
	ck = 0
	if base.B2i32(gr == ck)|base.B2i32(aI == ck) != 0 {
		goto bY
	}
	aJ = af
bZ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aI == 1) != 0 {
		goto b0
	}
o:
	gG = m.G1
	if gG == 1 {
		f = c
		g = x
		h = ae
		i = J
		j = 7
		goto a
	}
	goto av
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aH = gh
	af = gi
	goto bV
p:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cn
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	goto o
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aI = gq
	goto bX
bY:
	m.StepsLeft = b - 1
	gs = Fn4484(m, af)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		cm = af
		cn = 0
		goto p
	}
	aJ = gs
	goto bZ
b0:
	m.StepsLeft = b - 1
	gv = Fn4516(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gw = m.G1
	if gw == cl {
		cm = aJ
		cn = cl
		goto p
	}
	goto o
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = base.B2i32(cr&31 == 7)
	if cr&31 == 7 {
		s = K
		y = K
		cH = cs
		goto aC
	}
	ct = K
	cu = cs
	goto ay
aA:
	aM = 0
	gK = m.G1
	if gK == 2 {
		goto b1
	}
	ah = ag
	ai = 7
	aN = 16781400
	aj = 3361
	aO = aM
	cv = aM
b2:
	gV = m.G1
	if gV != 0 {
		goto b3
	}
	Q = 2
b4:
	gW = m.G1
	if gW == 2 {
		goto b5
	}
	aP = aM
b6:
	g3 = m.G1
	cw = 0
	if base.B2i32(g3 == cw)|base.B2i32(aP == cw) != 0 {
		goto b7
	}
	r = aO
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aT = ai
	cz = Q
ca:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aP == 1) != 0 {
		goto cb
	}
cc:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		f = c
		g = aK
		h = ag
		i = aL
		j = 8
		goto a
	}
	cG = cF
	goto aB
r:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cE
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cC
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	cF = 0
	goto q
b1:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(L)))
	gQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ah = gP
	ai = gQ
	aN = gR
	aj = gS
	aO = gT
	cv = gU
	goto b2
b3:
	Q = cv
	goto b4
b5:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	aP = g2
	goto b6
b7:
	aQ = 0
	m.StepsLeft = b - 1
	g4 = Fn10917(m, ah, aj, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cB = ai
		cC = Q
		cD = aO
		cE = aQ
		goto r
	}
	r = g4
	goto b8
b9:
	switch r - 2 {
	case 0, 8:
		cy = Q
		goto ce
	default:
	}
	if r == 0 {
		goto s
	}
	if r&3 != 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = Q
	aS = g7 & 31
t:
	if aS != ai {
		goto cf
	}
	cy = r
ce:
	cF = cy
	goto q
cf:
	m.StepsLeft = b - 1
	g9 = Fn9870(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = g9
	cz = aR
	goto ca
s:
	cx = 1
	R = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(R) <= 5)&(int32(base.Ui32(int32(43))>>(uint(R)%32))&cx) == 0 {
		aR = R
		aS = r&cx | 20
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[22])))
	aR = R
	aS = g8
	goto t
cb:
	m.StepsLeft = b - 1
	Fn5025(m, ah, aN, aT, r)
	a = m.M
	b = m.StepsLeft
	cA = 1
	hb = m.G1
	if hb == cA {
		cB = aT
		cC = cz
		cD = r
		cE = cA
		goto r
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ak = cH
	goto aE
aF:
	if ak != 0 {
		ap = s
		O = ak
		goto aJ
	}
	cI = base.B2i32(c == s)
	if c == s {
		db = c
		dc = s
		dd = y
		de = cI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	al = cI
	goto aG
aH:
	cJ = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	an = 1844
	aU = y
	aV = k
	cK = cJ
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	cL = cJ
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	aW = cK
cl:
	hI = m.G1
	cM = 0
	if base.B2i32(hI == cM)|base.B2i32(cL == cM) != 0 {
		goto cm
	}
	cN = an
cn:
	hL = m.G1
	if hL == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hV = m.G1
	if hV == 1 {
		f = c
		g = s
		h = y
		i = al
		j = 9
		goto a
	}
	aY = cO
	goto aI
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(am)))
	hw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = hv
	aU = hw
	aV = hx
	cK = hy
	goto ch
cp:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aX
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aW
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	cO = 0
	goto u
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cL = hF
	goto cj
ck:
	m.StepsLeft = b - 1
	hH = Fn5177(m)
	a = m.M
	b = m.StepsLeft
	aW = hH
	goto cl
cm:
	aX = 0
	m.StepsLeft = b - 1
	hJ = Fn10118(m, an, aU, aX, aV, aX, aW)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cp
	}
	cN = hJ
	goto cn
co:
	cO = cN
	goto u
aK:
	aZ = 0
	hY = m.G1
	if hY == 2 {
		goto cq
	}
	t = y
	cP = aZ
	a1 = aZ
cr:
	h6 = m.G1
	if h6 == 2 {
		goto cs
	}
	a2 = aZ
ct:
	id = m.G1
	if id == 0 {
		goto cu
	}
	a4 = cP
cv:
	ih = m.G1
	cS = 0
	if base.B2i32(ih == cS)|base.B2i32(a2 == cS) != 0 {
		goto cw
	}
	z = a4
cx:
	ik = m.G1
	if ik != 0 {
		goto cy
	}
	a6 = base.B2i32(z == 0)
cz:
	il = m.G1
	if il == 0 {
		goto cA
	}
cB:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(a2 == 1) != 0 {
		goto cC
	}
	cU = z
cD:
	cV = cU
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iA = m.G1
	if iA == 1 {
		f = c
		g = ap
		h = y
		i = O
		j = 10
		goto a
	}
	A = a8
	goto aL
cq:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t = h3
	cP = h5
	a1 = h4
	goto cr
v:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = cY
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = t
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cX
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	a8 = 0
	goto c
cs:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	a2 = ic
	goto ct
cu:
	ie = base.B2i32(t == 0)
	if t == 0 {
		a3 = ie
		goto d
	}
	cQ = t & 3
	if cQ != 0 {
		a3 = cQ
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	ig = base.B2i32(cR&31 != 5)
	if cR&31 != 5 {
		a3 = ig
		goto d
	}
	a8 = t
	goto c
d:
	a4 = a3
	goto cv
cw:
	a5 = 0
	m.StepsLeft = b - 1
	ii = Fn10737(m, t, 3473, a5, a5)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cW = a4
		cX = a1
		cY = a5
		goto v
	}
	z = ii
	goto cx
cy:
	a6 = a1
	goto cz
cA:
	if a6 != 0 {
		goto w
	}
	if z&3 != 0 {
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	if im&31 == 5 {
		cV = z
		goto cE
	}
w:
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn7510(m, t)
	a = m.M
	b = m.StepsLeft
	cT = 1
	ip = m.G1
	if ip == cT {
		cW = z
		cX = a6
		cY = cT
		goto v
	}
	cU = io
	goto cD
cF:
	a8 = cV
	goto c
aM:
	m.StepsLeft = b - 1
	iC = Fn9521(m, p, A)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = c
		g = ap
		h = A
		i = O
		j = 11
		goto a
	}
	cZ = iC
	goto aN
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = base.B2i32(c0 == 0)
	if c0 == 0 {
		B = c1
		C = A
		D = O
		goto b
	}
	a9 = c1
	goto aP
aQ:
	iG = m.G1
	if iG == 2 {
		goto cG
	}
	ba = p
	aq = A
cH:
	iN = m.G1
	if iN == 2 {
		goto cI
	}
	bb = 0
cJ:
	iU = m.G1
	c3 = 0
	if base.B2i32(iU == c3)|base.B2i32(bb == c3) != 0 {
		goto cK
	}
	bc = aq
cL:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(bb == 1) != 0 {
		goto cM
	}
x:
	i9 = m.G1
	if i9 == 1 {
		f = c
		g = a9
		h = A
		i = O
		j = 12
		goto a
	}
	goto aR
cG:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(c2)))
	iM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ba = iL
	aq = iM
	goto cH
y:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = c6
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ba
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c5
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	goto x
cI:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	bb = iT
	goto cJ
cK:
	m.StepsLeft = b - 1
	iV = Fn4484(m, aq)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		c5 = aq
		c6 = 0
		goto y
	}
	bc = iV
	goto cL
cM:
	m.StepsLeft = b - 1
	iY = Fn4516(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iZ = m.G1
	if iZ == c4 {
		c5 = bc
		c6 = c4
		goto y
	}
	goto x
aS:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aT
aU:
	F = F + 1
	bv = B
	bw = C
	l = D
	T = T + 4
	goto F
aW:
	m.G0 = k + 16
	m.StepsLeft = b
	return
aY:
	je = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = je
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16845253, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		f = ar
		g = bg
		h = bh
		i = bi
		j = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	jj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = jj
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4959(m, bj, 16845253, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = bj
		g = dc
		h = dd
		i = de
		j = 14
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eU, eV, eW, eX, eY, c, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, d, w, f, cI, cJ, bW, bX, bY, bZ, cK, x, y, fb int32
	var fc, fd, fe, ff, fg, fh, g, fi, fj, cL, cM, fk, cN, aM, b0, aN int32
	var fl, cO, cP, N, aO, b1, cQ, aP, b2, fm, fn, aQ, fo, cR, fp, fq int32
	var ak, fr, cS, cT, cU, b3, cV, cW, fs, b4, aR, cX, b5, cY, cZ, c0 int32
	var c1, c2, c3, c4, aS, O, I, J, C, ft, aT, fu, fv, al, am, fw int32
	var c5, fx, aU, fy, fz, fA, fB, fC, P, fD, fE, fF, fG, fH, fI, Q int32
	var aV, aW, c6, c7, c8, fJ, fK, fL, fM, fN, fO, fP, b6, fQ, fR, aX int32
	var c9, da, fS, fT, fU, aY, an, b7, fV, db, dc, fW, fX, D, fY, fZ int32
	var dd, R, b8, aZ, b9, f0, de, df, dg, dh, f1, di, dj, dk, dl, dm int32
	var f2, dn, f3, f4, do, dp, dq, dr, ds, f5, f6, f7, f8, f9, ga, S int32
	var gb, gc, gd, dt, du, ge, ca, gf, a0, gg, dv, a1, gh, cb, gi, gj int32
	var gk, gl, gm, T, gn, gp, gq, gr, gs, gt, cc, a2, a3, a4, dw, dx int32
	var gu, gv, gw, gx, gy, gz, gA, cd, gB, gC, ce, dy, gD, gE, gF, a5 int32
	var a6, cf, gG, dz, dA, gH, gI, E, gJ, gK, dB, a7, a8, cg, gL, dC int32
	var dD, dE, gM, dF, dG, dH, dI, gN, dJ, gO, gP, dK, dL, dM, dN, gQ int32
	var gR, gS, gT, gU, gV, U, gW, gX, gY, dO, gZ, ao, g0, dP, dQ, a9 int32
	var ba, g1, g2, g3, ch, g4, F, bb, bc, bd, g5, g6, g7, g8, dR, be int32
	var ap, dS, g9, ha, aq, hb, hc, hd, dT, ci, dU, dV, he, G, V, ar int32
	var cj, bf, dW, ck, hf, cl, cm, hg, cn, hh, hi, hj, hk, hl, co, hm int32
	var hn, ho, cp, dX, cq, hp, hq, hr, hs, ht, hu, hv, cr, hw, hx, bg int32
	var hy, dY, hz, hA, as, hB, dZ, hC, hD, d0, cs, hE, hF, d1, hG, hH int32
	var d2, d3, d4, hI, hJ, hK, hL, hM, hN, ct, hO, hP, hQ, d5, hR, W int32
	var hS, d6, K, d7, at, z, d8, au, H, d9, av, X, hT, ea, cu, Y int32
	var hU, eb, hV, hW, ec, ed, ee, bh, cv, cw, hX, ef, eg, eh, ei, ej int32
	var ek, el, aw, em, hY, cx, en, Z, eo, ep, aa, ab, i, eq, L, er int32
	var hZ, ax, es, h0, h1, et, cy, cz, bi, eu, ev, ew, h2, bj, bk, h3 int32
	var bl, h4, h5, h6, h7, h8, ay, h9, ia, ib, ic, id, A, ac, az, ex int32
	var aA, ie, ig, ih, ii, ij, ik, il, aB, im, ad, in, io, ey, ez, cA int32
	var ae, af, ip, bm, cB, cC, iq, eA, ir, is, eB, it, eC, iu, eD, bn int32
	var iv, iw, eE, ix, aC, iy, iz, iA, iB, bo, bp, bq, iC, iD, iE, br int32
	var bs, bt, bu, iF, iG, iH, iI, iJ, iK, aD, iL, iM, iN, eF, iO, cD int32
	var iP, bv, bw, bx, by, bz, bA, bB, bC, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, bD, iY, iZ, i0, i1, i2, i3, i4, i5, eG, i6, i7, eH, i8, i9 int32
	var ja, jb, jc, jd, eI, je, jf, jg, jh, ji, eJ, jj, cE, jk, bE, aE int32
	var bF, aF, bG, bH, bI, bJ, jl, jm, bK, jn, bL, jo, jp, jq, jr, js int32
	var aG, jt, ju, jv, jw, jx, B, ag, aH, eK, aI, jy, jz, jA, jB, jC int32
	var jD, jE, aJ, jF, ah, jG, jH, eL, eM, cF, ai, aj, jI, bM, cG, cH int32
	var jJ, eN, jK, jL, eO, jM, eP, jN, eQ, bN, jO, jP, eR, jQ, aK, jR int32
	var jS, jT, jU, bO, bP, bQ, jV, jW, jX, bR, bS, bT, bU, jY, jZ, j0 int32
	var j1, j2, j3, aL, j4, j5, j6, eS, j7, eT, j8, bV, j9, j, k, l int32
	var n, o, p, q, r, s, t, u, v, ka, kb, kc, kd, ke, kf, e int32
	var kg, kh, ki int32
	_ = hF
	h = 0
	eU = m.G1
	if eU == 2 {
		goto x
	}
	d = l0
	w = l1
	f = l2
	cI = h
	cJ = h
	bW = h
	bX = h
	bY = h
	bZ = h
	cK = h
	x = h
	y = h
y:
	fb = m.G1
	if fb == 2 {
		goto z
	}
	g = h
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	aM = cI
	b0 = cJ
	aN = cK
C:
	fl = m.G1
	if fl == 0 {
		goto D
	}
	cO = aM
	cP = bY
E:
	N = cO
	aO = b0
	b1 = bW
	cQ = bX
	aP = cP
	b2 = bZ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = m.G1
	if fm == 0 {
		goto G
	}
	aQ = cQ
H:
	fo = m.G1
	cR = 0
	if base.B2i32(fo == cR)|base.B2i32(g == cR) != 0 {
		goto I
	}
	ak = b1
J:
	fr = m.G1
	if fr == 0 {
		goto K
	}
	cY = N
	cZ = aO
	c0 = ak
	c1 = aQ
	c2 = aP
	c3 = b2
L:
	c4 = cY
	aS = cZ
	O = c0
	I = c1
	J = c2
	C = c3
M:
	ft = m.G1
	if ft != 0 {
		goto N
	}
	aT = base.B2i32(17 <= aS)
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
	al = aT
	am = aS
Q:
	fw = m.G1
	if am != 0 {
		goto R
	}
	c5 = 1
S:
	if c5 != 0 {
		goto T
	}
	a0 = al
U:
	gg = m.G1
	if gg == 0 {
		goto V
	}
	a1 = am
W:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 2) != 0 {
		goto X
	}
	ao = a0
Y:
	g0 = m.G1
	if g0 == 0 {
		goto Z
	}
	a9 = a1
	ba = O
aa:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 3) != 0 {
		goto ab
	}
	ch = J
ac:
	g4 = m.G1
	if g4 == 0 {
		goto ad
	}
ae:
	F = ao
	bb = a9
	bc = ba
	bd = ch
af:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(g == 4) != 0 {
		goto ag
	}
ah:
	g7 = m.G1
	if g7 == 0 {
		goto ai
	}
	dR = f
aj:
	be = d
	ap = w
	dS = dR
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = m.G1
	if g9 == 0 {
		goto al
	}
	aq = dS
am:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
ao:
	hd = m.G1
	if hd == 0 {
		goto ap
	}
	dU = be
	dV = ap
aq:
	he = m.G1
	if he == 0 {
		bV = F
		goto f
	}
	G = dU
	V = dV
	ar = aq
	cj = F
	bf = bb
	dW = bc
	ck = bd
ar:
	hf = m.G1
	if hf == 0 {
		goto as
	}
	cl = dW
	cm = I
at:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(g == 6) != 0 {
		goto au
	}
	W = bf
av:
	hS = m.G1
	if hS == 0 {
		goto aw
	}
	d6 = cj
	K = x
	d7 = y
ax:
	at = ar
	z = d6
	d8 = W
	au = cl
	H = cm
	d9 = ck
	av = C
	X = d7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = m.G1
	if hT == 0 {
		goto az
	}
	cu = d8
	Y = d9
aA:
	hU = m.G1
	if hU == 0 {
		goto aB
	}
	bh = at
	cv = cu
	cw = Y
aC:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	ef = av
aE:
	eg = bh
	eh = z
	ei = cv
	ej = au
	ek = H
	el = cw
	aw = ef
	em = X
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = m.G1
	if hY == 0 {
		goto aG
	}
	Z = eg
	eo = eh
	ep = ej
	aa = ek
	ab = em
aH:
	i = eo
	eq = ei
	L = ep
	er = el
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = m.G1
	if hZ == 0 {
		goto aJ
	}
	bj = eq
	bk = er
aK:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 7) != 0 {
		goto aL
	}
	cD = bj
aM:
	iP = m.G1
	if iP == 0 {
		goto aN
	}
	bv = Z
	bw = i
	bx = cD
	by = L
	bz = aa
	bA = bk
	bB = aw
	bC = ab
k:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(g == 8) != 0 {
		goto aO
	}
	cE = bw
aP:
	jk = m.G1
	if jk == 0 {
		bV = cE
		goto f
	}
	bE = bv
	aE = cE
	bF = bx
	aF = by
	bG = bz
	bH = bA
	bI = bB
	bJ = bC
l:
	jl = m.G1
	if jl == 0 {
		goto aQ
	}
	bK = bF
aR:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(g == 9) != 0 {
		goto aS
	}
	eT = bK
aT:
	j8 = m.G1
	if j8 == 0 {
		goto aU
	}
	bV = aE
f:
	j9 = m.G1
	if j9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 48
	eY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = eZ
	w = fa
	f = e0
	cI = e1
	cJ = e2
	bW = e3
	bX = e4
	bY = e5
	bZ = e6
	cK = e7
	x = e8
	y = e9
	goto y
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = v
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 48
	m.StepsLeft = b
	return 0
z:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	g = fh
	goto A
B:
	fj = m.G0
	cL = fj - 16
	m.G0 = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM&8192 != 0 {
		goto aW
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cN = fk
aX:
	aM = base.B2i32(d <= 0)
	b0 = cN
	aN = cL
	goto C
aW:
	cN = int32(uint32(cM)>>15) & 127
	goto aX
D:
	if aM != 0 {
		c4 = aM
		aS = b0
		O = bW
		I = bX
		J = bY
		C = bZ
		goto M
	}
	cO = w
	cP = d
	goto E
G:
	fn = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = fn
	goto H
I:
	m.StepsLeft = b - 1
	fp = Fn7537(m, aQ, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		j = d
		k = w
		l = f
		n = N
		o = aO
		p = b1
		q = aQ
		r = aP
		s = b2
		t = x
		u = y
		v = 0
		goto a
	}
	ak = fp
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	cS = N + 4
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	cU = 0
	b3 = base.B2i32(cT&8192 == cU)
	if b3 == cU {
		goto aY
	}
	cW = ak + 12
	fs = *(*int32)(unsafe.Add(a, uint32(cW)))
	b4 = cW
	aR = fs
aZ:
	cX = aR + aO
	b5 = aP - 1
	if b5 != 0 {
		N = cS
		aO = cX
		b1 = aR
		cQ = b4
		aP = b5
		b2 = b3
		goto F
	}
	cY = cS
	cZ = cX
	c0 = aR
	c1 = b4
	c2 = b5
	c3 = b3
	goto L
aY:
	cV = int32(uint32(cT) >> 15)
	b4 = cV
	aR = cV & 127
	goto aZ
N:
	aT = c4
	goto O
P:
	if aT != 0 {
		G = d
		V = w
		ar = f
		cj = aT
		bf = aS
		dW = O
		ck = J
		goto ar
	}
	fv = *(*int32)(unsafe.Add(a, _consts[23]))
	al = fv
	am = 0
	goto Q
R:
	c5 = fw
	goto S
T:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 1) != 0 {
		goto a0
	}
	ca = al
a1:
	gf = m.G1
	if gf == 0 {
		F = ca
		bb = am
		bc = O
		bd = J
		goto af
	}
	a0 = ca
	goto U
a0:
	aU = 0
	fy = m.G1
	if fy == 2 {
		goto a2
	}
	Q = al
	aV = 8199
	aW = 24
	c6 = aU
	c7 = aU
	c8 = aU
a3:
	fJ = m.G1
	if fJ == 2 {
		goto a4
	}
	b6 = aU
a5:
	fQ = m.G1
	if fQ == 0 {
		goto a6
	}
	aY = c6
	an = c7
	b7 = c8
a7:
	fV = m.G1
	db = 0
	if base.B2i32(fV == db)|base.B2i32(b6 == db) != 0 {
		goto a8
	}
	D = aW
a9:
	fY = m.G1
	fZ = m.G1
	if fZ != 0 {
		goto ba
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if D&3 != 0 {
		b8 = Q
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if R&31 != 26 {
		b8 = R
		goto g
	}
	if R&127002 == 53274 {
		b8 = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R & -131078
	df = R
	dg = dd
	dh = an
bb:
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	di = df
	dj = dg
	dk = dh
	dl = base.B2i32(f1&64 == 0)
bc:
	if dl != 0 {
		goto bd
	}
	dm = 1
be:
	if dm != 0 {
		goto bf
	}
bg:
	f4 = m.G1
	if f4 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	du = 1
	ge = m.G1
	if ge == du {
		j = d
		k = w
		l = f
		n = al
		o = am
		p = O
		q = I
		r = J
		s = C
		t = x
		u = y
		v = du
		goto a
	}
	ca = dt
	goto a1
a2:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 24
	fC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = fD
	aV = fI
	aW = fE
	c6 = fF
	c7 = fG
	c8 = fH
	goto a3
n:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = ds
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = b7
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	dt = 0
	goto m
a4:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b6 = fP
	goto a5
a6:
	fR = m.G0
	aX = fR - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	c9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c9
	da = 12
	fS = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+da)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+328)))
	aY = aX
	an = fU
	b7 = aX + da
	goto a7
a8:
	dc = 1
	m.StepsLeft = b - 1
	fW = Fn5519(m, an, Q, aV, dc, aW, b7)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == dc {
		do = Q
		dp = aV
		dq = aW
		dr = an
		ds = 0
		goto n
	}
	D = fW
	goto a9
ba:
	di = Q
	dj = aV
	dk = an
	dl = Q
	goto bc
g:
	aZ = int32(uint32(dd-12) >> 2)
	b9 = 127
	f0 = base.B2i32(uint32(aZ) < uint32(b9))
	if uint32(aZ) < uint32(b9) {
		goto bi
	}
	de = b9
bj:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = de<<19 | 1610612736
	df = b8
	dg = aZ
	dh = f0
	goto bb
bi:
	de = aZ
	goto bj
bd:
	dm = fY
	goto be
bf:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(b6 == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn5520(m, D)
	a = m.M
	b = m.StepsLeft
	dn = 1
	f3 = m.G1
	if f3 == dn {
		do = di
		dp = dj
		dq = D
		dr = dk
		ds = dn
		goto n
	}
	goto bl
bh:
	m.G0 = aY + 16
	dt = D
	goto m
V:
	dv = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dv
	a1 = dv
	goto W
X:
	cb = 0
	gi = m.G1
	if gi == 2 {
		goto bm
	}
	cc = a1
	a2 = a0
	a3 = 7
	a4 = 24
	dw = cb
	dx = cb
bn:
	gu = m.G1
	if gu == 2 {
		goto bo
	}
	cd = cb
bp:
	gB = m.G1
	if gB == 0 {
		goto bq
	}
	a5 = cc
	a6 = dw
	cf = dx
br:
	gG = m.G1
	dz = 0
	if base.B2i32(gG == dz)|base.B2i32(cd == dz) != 0 {
		goto bs
	}
	E = a5
bt:
	gJ = m.G1
	gK = m.G1
	if gK != 0 {
		goto bu
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if E&3 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7&31 != 26 {
		goto h
	}
	if a7&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 & -131078
	dD = a7
	dE = dB
bv:
	gM = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	dF = dD
	dG = dE
	dH = base.B2i32(gM&64 == 0)
bw:
	if dH != 0 {
		goto bx
	}
	dI = 1
by:
	if dI != 0 {
		goto bz
	}
bA:
	gP = m.G1
	if gP == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gZ = m.G1
	if gZ == 1 {
		j = d
		k = w
		l = f
		n = a0
		o = a1
		p = O
		q = I
		r = J
		s = C
		t = x
		u = y
		v = 2
		goto a
	}
	ao = dO
	goto Y
bm:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 24
	gm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(T)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cc = gn
	a2 = gt
	a3 = gp
	a4 = gq
	dw = gr
	dx = gs
	goto bn
p:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = dN
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cf
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 24
	dO = 0
	goto o
bo:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cd = gA
	goto bp
bq:
	gC = m.G0
	ce = gC - 16
	m.G0 = ce
	dy = 12
	gD = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+dy)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+328)))
	a5 = gF
	a6 = ce
	cf = ce + dy
	goto br
bs:
	dA = 1
	m.StepsLeft = b - 1
	gH = Fn5519(m, a5, a2, a3, dA, a4, cf)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == dA {
		dK = a5
		dL = a3
		dM = a4
		dN = 0
		goto p
	}
	E = gH
	goto bt
bu:
	dF = a3
	dG = a4
	dH = a2
	goto bw
h:
	a8 = int32(uint32(dB-12) >> 2)
	cg = 127
	gL = base.B2i32(uint32(a8) < uint32(cg))
	if uint32(a8) < uint32(cg) {
		goto bC
	}
	dC = cg
bD:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = dC<<19 | 1610612736
	dD = gL
	dE = a8
	goto bv
bC:
	dC = a8
	goto bD
bx:
	dI = gJ
	goto by
bz:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(cd == 1) != 0 {
		goto bE
	}
bF:
	goto bA
bE:
	m.StepsLeft = b - 1
	Fn5520(m, E)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	gO = m.G1
	if gO == dJ {
		dK = E
		dL = dF
		dM = dG
		dN = dJ
		goto p
	}
	goto bF
bB:
	m.G0 = a6 + 16
	dO = E
	goto o
Z:
	dP = ao + 20
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = ao + 12
	*(*int64)(unsafe.Add(a, uint32(dQ))) = 0
	a9 = dQ
	ba = dP
	goto aa
ab:
	m.StepsLeft = b - 1
	g2 = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		j = d
		k = w
		l = f
		n = ao
		o = a9
		p = ba
		q = I
		r = J
		s = C
		t = x
		u = y
		v = 3
		goto a
	}
	ch = g2
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ch
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn4055(m, F, f)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		j = d
		k = w
		l = f
		n = F
		o = bb
		p = bc
		q = I
		r = bd
		s = C
		t = x
		u = y
		v = 4
		goto a
	}
	goto ah
ai:
	g8 = base.B2i32(d <= 0)
	if d <= 0 {
		bV = F
		goto f
	}
	dR = g8
	goto aj
al:
	ha = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ha
	goto am
an:
	m.StepsLeft = b - 1
	Fn4055(m, F, aq)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = be
		k = ap
		l = aq
		n = F
		o = bb
		p = bc
		q = I
		r = bd
		s = C
		t = x
		u = y
		v = 5
		goto a
	}
	goto ao
ap:
	dT = ap + 4
	ci = be - 1
	if ci != 0 {
		be = ci
		ap = dT
		dS = aq
		goto ak
	}
	dU = ci
	dV = dT
	goto aq
as:
	cl = 0
	cm = ar + 12
	goto at
au:
	cn = 0
	hh = m.G1
	if hh == 2 {
		goto bG
	}
	cp = bf
	dX = cn
	cq = cn
bH:
	hp = m.G1
	if hp == 2 {
		goto bI
	}
	cr = cn
bJ:
	hw = m.G1
	if hw == 0 {
		goto bK
	}
	bg = dX
bL:
	hy = m.G1
	dY = 0
	if base.B2i32(hy == dY)|base.B2i32(cr == dY) != 0 {
		goto bM
	}
	as = bg
bN:
	hB = m.G1
	if hB == 0 {
		goto bO
	}
	cs = cq
bP:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(cr == 1) != 0 {
		goto bQ
	}
bR:
	hH = m.G1
	if hH == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hR = m.G1
	if hR == 1 {
		j = G
		k = V
		l = ar
		n = cj
		o = bf
		p = cl
		q = cm
		r = ck
		s = C
		t = x
		u = y
		v = 6
		goto a
	}
	W = d5
	goto av
bG:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(co)))
	hn = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cp = hm
	dX = ho
	cq = hn
	goto bH
r:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = d4
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cp
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = d3
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	d5 = 0
	goto q
bI:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cr = hv
	goto bJ
bK:
	hx = *(*int32)(unsafe.Add(a, _consts[26]))
	bg = hx
	goto bL
bM:
	m.StepsLeft = b - 1
	hz = Fn5532(m, bg, 24, 19472476)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		d2 = bg
		d3 = cq
		d4 = 0
		goto r
	}
	as = hz
	goto bN
bO:
	dZ = as + 20
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if hC&1 != 0 {
		goto bT
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = hD
bU:
	cs = d0
	goto bP
bT:
	d0 = dZ
	goto bU
bQ:
	m.StepsLeft = b - 1
	hF = Fn9337(m, cs, 19472548, cp)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	hG = m.G1
	if hG == d1 {
		d2 = as
		d3 = cs
		d4 = d1
		goto r
	}
	goto bR
bS:
	d5 = as
	goto q
aw:
	if W == 0 {
		goto s
	}
	if W&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 0
s:
	d6 = 0
	K = W
	d7 = ar + 20
	goto ax
az:
	ea = *(*int32)(unsafe.Add(a, uint32(at)))
	cu = ea & 8192
	Y = ea
	goto aA
aB:
	if cu == 0 {
		goto bV
	}
	ec = base.B2i32(uint32(z) < uint32(int32(uint32(Y)>>15)&127))
	if uint32(z) < uint32(int32(uint32(Y)>>15)&127) {
		bE = at
		aE = z
		bF = H
		aF = au
		bG = H
		bH = ec
		bI = av
		bJ = X
		goto l
	}
	ed = H
	ee = ec
bW:
	bh = base.B2i32(G <= 0)
	cv = ed
	cw = ee
	goto aC
bV:
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	hV = base.B2i32(eb <= z)
	if eb <= z {
		ed = hV
		ee = Y
		goto bW
	}
	hW = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = at
	aE = z
	bF = hW
	aF = au
	bG = H
	bH = Y
	bI = av
	bJ = X
	goto l
aD:
	if bh != 0 {
		bv = bh
		bw = z
		bx = cv
		by = au
		bz = H
		bA = cw
		bB = av
		bC = X
		goto k
	}
	ef = 0
	goto aE
aG:
	cx = *(*int32)(unsafe.Add(a, uint32(aw<<2+V)))
	en = 0
	Z = cx + 12
	eo = en
	ep = en
	aa = cx
	ab = cx + 20
	goto aH
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax&8192 == 0 {
		goto bX
	}
	et = base.B2i32(uint32(i) < uint32(int32(uint32(ax)>>15)&127))
	if uint32(i) < uint32(int32(uint32(ax)>>15)&127) {
		ev = Z
		ew = et
		goto t
	}
	cy = Z
	cz = et
bY:
	bi = aw + 1
	eu = base.B2i32(bi != G)
	if bi != G {
		eg = eu
		eh = i
		ei = cy
		ej = L
		ek = aa
		el = cz
		aw = bi
		em = ab
		goto aF
	}
	bv = eu
	bw = i
	bx = cy
	by = L
	bz = aa
	bA = cz
	bB = bi
	bC = ab
	goto k
t:
	h2 = *(*int32)(unsafe.Add(a, uint32(ev+L)))
	bj = h2
	bk = ew
	goto aK
bX:
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	h0 = base.B2i32(es <= i)
	if es <= i {
		cy = h0
		cz = ax
		goto bY
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ev = h1
	ew = ax
	goto t
aL:
	bl = 0
	h4 = m.G1
	if h4 == 2 {
		goto bZ
	}
	A = K
	ac = bj
	az = bl
	ex = bl
	aA = bl
b0:
	ie = m.G1
	if ie == 2 {
		goto b1
	}
	aB = bl
b2:
	im = m.G1
	if im != 0 {
		goto b3
	}
	ad = base.B2i32(A == 0)
b4:
	in = m.G1
	if in == 0 {
		goto b5
	}
	cA = az
	ae = ad
	af = aA
b6:
	ip = m.G1
	if ip == 0 {
		goto b7
	}
	cC = cA
b8:
	iq = m.G1
	eA = 0
	if base.B2i32(iq == eA)|base.B2i32(aB == eA) != 0 {
		goto b9
	}
ca:
	is = m.G1
	if is == 0 {
		goto cb
	}
	eB = cC
cc:
	it = m.G1
	if it == 0 {
		goto cd
	}
	bn = eB
ce:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(aB == 1) != 0 {
		goto cf
	}
	aC = bn
cg:
	iy = m.G1
	if iy == 0 {
		goto ch
	}
ci:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(aB == 2) != 0 {
		goto cj
	}
b:
	iB = m.G1
	if iB == 0 {
		goto ck
	}
	bo = aC
	bp = ae
	bq = af
i:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(aB == 3) != 0 {
		goto cl
	}
cm:
	iE = m.G1
	if iE == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iO = m.G1
	if iO == 1 {
		j = G
		k = V
		l = Z
		n = i
		o = bj
		p = L
		q = aa
		r = bk
		s = aw
		t = K
		u = ab
		v = 7
		goto a
	}
	cD = eF
	goto aM
bZ:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 20
	h8 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	ia = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	id = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A = h9
	ac = id
	az = ia
	ex = ib
	aA = ic
	goto b0
c:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bu
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = bt
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 20
	eF = 0
	goto u
b1:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	aB = il
	goto b2
b3:
	ad = ex
	goto b4
b5:
	if ad != 0 {
		bo = az
		bp = ad
		bq = aA
		goto i
	}
	if A&3 != 0 {
		bo = az
		bp = ad
		bq = aA
		goto i
	}
	io = *(*int32)(unsafe.Add(a, uint32(A)))
	if io&31 != 12 {
		bo = az
		bp = ad
		bq = aA
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ez = ey & -2
	cA = ez
	ae = ez
	af = ey
	goto b6
b7:
	bm = cA
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 19472476 {
		eB = bm
		goto cc
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cB != 0 {
		bm = cB
		goto co
	}
	cC = cB
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4999(m, ae, 19472476)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		br = cC
		bs = ae
		bt = af
		bu = 0
		goto c
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	eC = A + 20
	if af&1 != 0 {
		goto cp
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = iu
cq:
	bn = eD
	goto ce
cp:
	eD = eC
	goto cq
cf:
	m.StepsLeft = b - 1
	iw = Fn9347(m, bn, ac)
	a = m.M
	b = m.StepsLeft
	eE = 1
	ix = m.G1
	if ix == eE {
		br = bn
		bs = ae
		bt = af
		bu = eE
		goto c
	}
	aC = iw
	goto cg
ch:
	if aC != 0 {
		goto b
	}
	if ac == 0 {
		goto b
	}
	if ac&3 != 0 {
		goto b
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5526(m, A, ac)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		br = aC
		bs = ae
		bt = af
		bu = 2
		goto c
	}
	goto b
ck:
	eF = base.B2i32(aC == 0)
	goto u
cl:
	m.StepsLeft = b - 1
	Fn5000(m, A, 16796398)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		br = bo
		bs = bp
		bt = bq
		bu = 3
		goto c
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i = i + 1
	eq = cD
	L = L + 4
	er = bk
	goto aI
aO:
	iR = m.G1
	if iR == 2 {
		goto cr
	}
	bD = K
cs:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto ct
	}
	eG = 0
cu:
	if base.B2i32(iY == 0)|base.B2i32(eG == 0) != 0 {
		goto cv
	}
	eH = bD
cw:
	i8 = m.G1
	if i8 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jj = m.G1
	if jj == 1 {
		j = G
		k = V
		l = bv
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = bB
		t = K
		u = bC
		v = 8
		goto a
	}
	cE = eJ
	goto aP
cr:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	bD = iX
	goto cs
cy:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	eI = 4
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + eI
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bD
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + eI
	eJ = 0
	goto v
ct:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	eG = i5
	goto cu
cv:
	m.StepsLeft = b - 1
	i6 = Fn9102(m, bD)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto cy
	}
	eH = i6
	goto cw
cx:
	eJ = eH
	goto v
aQ:
	jm = *(*int32)(unsafe.Add(a, uint32(bF+aF)))
	bK = jm
	goto aR
aS:
	bL = 0
	jo = m.G1
	if jo == 2 {
		goto cz
	}
	B = K
	ag = bK
	aH = bL
	eK = bL
	aI = bL
cA:
	jy = m.G1
	if jy == 2 {
		goto cB
	}
	aJ = bL
cC:
	jF = m.G1
	if jF != 0 {
		goto cD
	}
	ah = base.B2i32(B == 0)
cE:
	jG = m.G1
	if jG == 0 {
		goto cF
	}
	cF = aH
	ai = ah
	aj = aI
cG:
	jI = m.G1
	if jI == 0 {
		goto cH
	}
	cH = cF
cI:
	jJ = m.G1
	eN = 0
	if base.B2i32(jJ == eN)|base.B2i32(aJ == eN) != 0 {
		goto cJ
	}
cK:
	jL = m.G1
	if jL == 0 {
		goto cL
	}
	eO = cH
cM:
	jM = m.G1
	if jM == 0 {
		goto cN
	}
	bN = eO
cO:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(aJ == 1) != 0 {
		goto cP
	}
	aK = bN
cQ:
	jR = m.G1
	if jR == 0 {
		goto cR
	}
cS:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(aJ == 2) != 0 {
		goto cT
	}
d:
	jU = m.G1
	if jU == 0 {
		goto cU
	}
	bO = aK
	bP = ai
	bQ = aj
j:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(aJ == 3) != 0 {
		goto cV
	}
cW:
	jX = m.G1
	if jX == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j7 = m.G1
	if j7 == 1 {
		j = G
		k = V
		l = bE
		n = aE
		o = bK
		p = aF
		q = bG
		r = bH
		s = bI
		t = K
		u = bJ
		v = 9
		goto a
	}
	eT = eS
	goto aT
cz:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 20
	js = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aG)))
	ju = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	B = jt
	ag = jx
	aH = ju
	eK = jv
	aI = jw
	goto cA
e:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bU
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bT
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 20
	eS = 0
	goto w
cB:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	aJ = jE
	goto cC
cD:
	ah = eK
	goto cE
cF:
	if ah != 0 {
		bO = aH
		bP = ah
		bQ = aI
		goto j
	}
	if B&3 != 0 {
		bO = aH
		bP = ah
		bQ = aI
		goto j
	}
	jH = *(*int32)(unsafe.Add(a, uint32(B)))
	if jH&31 != 12 {
		bO = aH
		bP = ah
		bQ = aI
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B+16)))
	eM = eL & -2
	cF = eM
	ai = eM
	aj = eL
	goto cG
cH:
	bM = cF
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 19472476 {
		eO = bM
		goto cM
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bM+52)))
	if cG != 0 {
		bM = cG
		goto cY
	}
	cH = cG
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4999(m, ai, 19472476)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bR = cH
		bS = ai
		bT = aj
		bU = 0
		goto e
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	eP = B + 20
	if aj&1 != 0 {
		goto cZ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = jN
c0:
	bN = eQ
	goto cO
cZ:
	eQ = eP
	goto c0
cP:
	m.StepsLeft = b - 1
	jP = Fn9347(m, bN, ag)
	a = m.M
	b = m.StepsLeft
	eR = 1
	jQ = m.G1
	if jQ == eR {
		bR = bN
		bS = ai
		bT = aj
		bU = eR
		goto e
	}
	aK = jP
	goto cQ
cR:
	if aK != 0 {
		goto d
	}
	if ag == 0 {
		goto d
	}
	if ag&3 != 0 {
		goto d
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn5526(m, B, ag)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		bR = aK
		bS = ai
		bT = aj
		bU = 2
		goto e
	}
	goto d
cU:
	eS = base.B2i32(aK == 0)
	goto w
cV:
	m.StepsLeft = b - 1
	Fn5000(m, B, 16796398)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		bR = bO
		bS = bP
		bT = bQ
		bU = 3
		goto e
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	at = bE
	z = aE + 1
	d8 = eT
	au = aF + 4
	H = bG
	d9 = bH
	av = bI
	X = bJ
	goto ay
aV:
	m.G0 = aN + 16
	m.StepsLeft = b
	return bV
}
func Fn4127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var C, c, D, aJ, aK, U, V, W, aL, bN, bO, bP, bQ, bR, bS, bT int32
	var E, bU, bV, aM, b, F, v, bW, aN, bX, aO, bY, bZ, g, b0, aP int32
	var aQ, b1, b2, X, aR, n, Y, o, Z, b3, aS, aT, aU, b4, aV, aa int32
	var ab, aW, aX, ac, b5, aY, b6, aZ, a0, a1, G, a2, a3, a4, a5, ad int32
	var a6, H, I, p, j, b7, h, a7, a8, a9, ae, ba, k, q, w, r int32
	var af, bb, ag, bc, bd, ah, ai, be, bf, bg, J, bh, bi, aj, bj, ak int32
	var bk, al, x, s, t, y, bl, b8, bm, b9, bn, ca, K, L, N, O int32
	var P, am, an, ao, cb, z, cc, cd, bo, ce, bp, bq, br, ap, aq, ar int32
	var as, Q, cf, R, at, cg, au, ch, ci, av, cj, ck, bs, bt, aw, cl int32
	var bu, bv, S, cm, ax, ay, az, aA, aB, aC, aD, cn, co, cp, cq, cr int32
	var cs, f, ct, cu, cv int32
	var cw, aE, bw, A, l, B, cx, cy, cz, aF, bx, by, u, T, aG, aH int64
	var aI int64
	i = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	C = l0
	c = l1
	D = l2
	aJ = i
	aK = i
	U = i
	V = i
	W = i
	aE = 0
	aL = i
h:
	bN = m.G1
	if bN == 2 {
		goto i
	}
	E = i
j:
	bU = m.G1
	if bU == 0 {
		goto k
	}
	b = aJ
	F = aK
	v = aL
l:
	bW = m.G1
	if F != 0 {
		goto m
	}
	aN = 1
n:
	if aN == 0 {
		S = v
		goto a
	}
	bX = m.G1
	aO = 0
	if base.B2i32(bX == aO)|base.B2i32(E == aO) != 0 {
		goto o
	}
	g = C
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	aa = g
	ab = F
	aW = U
	aX = V
	ac = W
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	H = aa
	I = ab
	p = aW
	j = aX
	A = aE
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	O = H
	P = I
	am = p
	an = j
	ao = ac
	aG = A
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(E == 1) != 0 {
		goto w
	}
	bo = O
x:
	ce = m.G1
	if ce != 0 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = bp
	br = c - bp
z:
	ap = bq
	aq = P
	ar = an
	as = ao
	aH = aG
	Q = br
e:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	R = ap
	at = c
B:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(E == 2) != 0 {
		goto C
	}
	av = R
D:
	cj = m.G1
	if cj != 0 {
		goto E
	}
	if av == 2 {
		S = v
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = ck
F:
	bt = Q
	aw = bs
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	bv = v
I:
	S = bv
a:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 44
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = bE
	c = bM
	D = bF
	aJ = bG
	aK = bH
	U = bI
	V = bJ
	W = bK
	aE = cw
	aL = bL
	goto h
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = d
	return 0
i:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto j
k:
	bV = m.G0
	aM = bV - 48
	m.G0 = aM
	b = aM
	F = base.B2i32(c == 0)
	v = -1
	goto l
m:
	aN = bW
	goto n
o:
	m.StepsLeft = d - 1
	bY = Fn7542(m, C)
	a = m.M
	d = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ax = C
		ay = c
		az = F
		aA = U
		aB = V
		aC = W
		aI = aE
		aD = 0
		goto b
	}
	g = bY
	goto p
q:
	if g&1 != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ&16384 == 0 {
		goto L
	}
	X = g + 12
	aR = int32(uint32(aQ)>>15) & 511
M:
	n = X
	Y = aR<<2 + X
N:
	o = Y
	Z = n - Y
O:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b3 = base.B2i32(uint32(o) <= uint32(n))
	if uint32(o) <= uint32(n) {
		aV = b3
		goto P
	}
	aS = 4
	aT = Z + aS
	aU = o - aS
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b4 == 0 {
		o = aU
		Z = aT
		goto O
	}
	aV = aT
P:
	aa = base.B2i32(o != n)
	ab = o
	aW = aV
	aX = n
	ac = Z
	goto r
K:
	aP = g >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g>>1 ^ aP - aP
	n = b + 24
	Y = b + 28
	goto N
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	X = b1
	aR = b2
	goto M
s:
	if aa == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	aZ = base.I32_clz(b6)
	a0 = aZ & 7
	a1 = 0
	G = a1 - (ac + int32(uint32(aZ)>>3))
	if 536870911 < uint32(G) {
		goto R
	}
	a2 = a0
	a3 = G
S:
	a4 = a3<<3 - a2
	a5 = base.I32_div_u_s(a4, c)
	ad = a4 - a5*c
	if ad != 0 {
		goto T
	}
	a6 = 0
U:
	bt = a6
	aw = a5 + base.B2i32(ad != 0)
	goto G
R:
	bw = base.I64_extend_i32_u(G) << 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	H = a0
	I = G
	p = a1
	j = b + 32
	A = bw
	goto t
Q:
	aY = 0
	a2 = aY
	a3 = aY
	goto S
T:
	a6 = c - ad
	goto U
u:
	if H == 0 {
		goto V
	}
	l = A&4294967288 - base.I64_extend_i32_u(H)
	h = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if uint64(l) < 4294967296 {
		k = p
		q = j
		w = h
		B = l
		r = 2
		goto c
	}
	a7 = int32(uint32(I)>>29) - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	a8 = 0
	a9 = base.B2i32(a7 == a8)
	if a9 == a8 {
		k = p
		q = j
		w = h
		B = l
		r = 2
		goto c
	}
	if h == 0 {
		goto W
	}
	if uint32(h) < uint32(c) {
		goto X
	}
	ba = 1
	k = ba
	q = b + 28
	w = h
	B = l
	r = ba
c:
	af = r << 2
	if af != 0 {
		goto Y
	}
Z:
	bb = af ^ 12
	if bb != 0 {
		goto aa
	}
ab:
	if (c-1)&c == 0 {
		goto ac
	}
	J = r << 2
	bh = J - 4
	bi = *(*int32)(unsafe.Add(a, uint32(b+40+bh)))
	aj = base.I32_div_u_s(bi, c)
	*(*int32)(unsafe.Add(a, uint32(bh+(b+24)))) = aj
	bj = bi - c*aj
	if k != 0 {
		al = aj
		x = k
		s = q
		t = J
		u = B
		y = bj
		goto f
	}
	ak = J - 8
	bk = b + 24
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(ak+(b+40)))))
	aF = cz | base.I64_extend_i32_u(bj)<<32
	bx = base.I64_extend_i32_u(c)
	by = base.I64_div_u_s(aF, bx)
	*(*uint32)(unsafe.Add(a, uint32(ak+bk))) = uint32(by)
	al = ak
	x = bk
	s = q
	t = J
	u = aF
	y = base.I32_wrap_i64(aF - bx*by)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	bl = 0
	if y == bl {
		ap = y
		aq = al
		ar = s
		as = t
		aH = u
		Q = bl
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	if bm != 0 {
		K = x
		L = s
		N = t
		T = u
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if bn != 0 {
		K = x
		L = s
		N = t
		T = u
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca + 1
	K = x
	L = s
	N = t
	T = u
d:
	O = b + 20
	P = b + 16
	am = K
	an = L
	ao = N
	aG = T
	goto v
X:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = p
	L = j
	N = h
	T = l
	goto d
V:
	k = p
	q = j
	w = base.I32_wrap_i64(A)
	B = A
	r = 2
	goto c
W:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	ap = a9
	aq = I
	ar = j
	as = h
	aH = l
	Q = ae
	goto e
Y:
	base.MemoryCopy(m, b+24, b+40, af)
	goto Z
aa:
	base.MemoryFill(m, q, int32(0), bb)
	goto ab
ac:
	ag = r << 2
	bc = ag - 4
	bd = *(*int32)(unsafe.Add(a, uint32(b+40+bc)))
	ah = base.I32_clz(c) ^ 31
	*(*int32)(unsafe.Add(a, uint32(bc+(b+24)))) = int32(uint32(bd) >> (uint(ah) % 32))
	if k == 0 {
		goto ad
	}
	bf = ag
	bg = k
ae:
	al = bf
	x = bg
	s = ah
	t = w
	u = B
	y = w & (c - 1)
	goto f
ad:
	ai = ag - 8
	be = ai + (b + 24)
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(ai+(b+40)))))
	cy = int64(uint64(cx|base.I64_extend_i32_u(bd)<<32) >> (uint(base.I64_extend_i32_u(ah)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(be))) = uint32(cy)
	bf = ai
	bg = be
	goto ae
w:
	z = 1
	m.StepsLeft = d - 1
	cc = Fn4121(m, z, O, z, P, z, 4, 0, 64)
	a = m.M
	d = m.StepsLeft
	cd = m.G1
	if cd == z {
		ax = O
		ay = c
		az = P
		aA = am
		aB = an
		aC = ao
		aI = aG
		aD = z
		goto b
	}
	bo = cc
	goto x
y:
	bq = bo
	br = am
	goto z
A:
	R = b + 24
	at = b + 12
	goto B
C:
	au = 1
	m.StepsLeft = d - 1
	ch = Fn4121(m, au, R, 3, at, au, 4, 0, 64)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == au {
		ax = R
		ay = at
		az = aq
		aA = Q
		aB = ar
		aC = as
		aI = aH
		aD = 2
		goto b
	}
	av = ch
	goto D
E:
	bs = av
	goto F
H:
	bu = -1
	if aw == bu {
		S = bu
		goto a
	}
	if D != 0 {
		goto af
	}
ag:
	bv = aw
	goto I
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	goto ag
J:
	m.G0 = b + 48
	m.StepsLeft = d
	return S
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cY, cZ, c0, c1, c2, l, c3, c4, c5, c6, c7, c8, c9, da, e int32
	var x, bx, ab, O, B, by, C, db, dc, dd, de, df, dg, dh, g, di int32
	var dj, bz, dk, ac, f, dl, a1, bA, a2, dm, bB, a3, dn, do, dp, dq int32
	var dr, bC, ds, dt, bD, bE, du, dv, dw, dx, dy, dz, dA, bF, dB, dC int32
	var bG, dD, ad, ae, dE, dF, bH, af, dG, bI, dH, dI, bJ, a4, dJ, dK int32
	var dL, dM, dN, dO, dP, bK, dQ, dR, dS, bL, dT, h, dU, dV, bM, bN int32
	var dW, ag, D, dX, ah, dY, dZ, ai, P, Q, d0, d1, bO, d2, aj, d3 int32
	var bP, d4, bQ, bR, ak, al, E, am, bS, d5, bT, a5, R, an, y, ao int32
	var d6, bU, d7, d, ap, d8, a6, bV, a7, d9, a8, ea, eb, ec, ed, ee int32
	var bW, ef, eg, bX, bY, eh, ei, ej, ek, el, em, en, bZ, eo, ep, b0 int32
	var eq, aq, ar, er, es, b1, as, et, b2, eu, ev, b3, a9, ew, ex, ey int32
	var ez, eA, eB, eC, b4, eD, eE, eF, b5, eG, i, eH, eI, b6, b7, eJ int32
	var at, F, eK, au, eL, eM, av, S, T, eN, eO, eP, aw, eQ, b8, eR int32
	var b9, ca, ax, ay, G, az, eS, cb, cc, cd, ce, ba, bb, bc, bd, aA int32
	var eT, cf, aB, be, eU, bf, eV, cg, z, ch, c, aC, bg, U, A, eW int32
	var eX, bh, eY, bi, ci, cj, bj, H, eZ, bk, e0, e1, e2, e3, e4, ck int32
	var e5, e6, cl, cm, e7, e8, e9, fa, fb, fc, fd, cn, fe, ff, co, fg int32
	var aD, aE, fh, fi, cp, aF, fj, cq, fk, fl, cr, bl, fm, fn, fo, fp int32
	var fq, fr, fs, cs, ft, fu, fv, ct, fw, j, fx, fy, fz, fA, cu, I int32
	var aG, fB, aH, fC, fD, aI, V, W, fE, fF, fG, aJ, fH, cv, fI, cw int32
	var cx, J, aK, aL, aM, fJ, cy, cz, cA, cB, bm, X, aN, aO, fK, cC int32
	var cD, fL, Y, aP, fM, bn, bo, cE, cF, bp, K, fN, bq, fO, fP, fQ int32
	var fR, fS, cG, fT, fU, cH, cI, fV, fW, fX, fY, fZ, f0, f1, cJ, f2 int32
	var f3, cK, f4, aQ, aR, f5, f6, cL, aS, f7, cM, f8, f9, cN, br, ga int32
	var gb, gc, gd, ge, gf, gg, cO, gh, gi, gj, cP, gk, k, gl, gm, cQ int32
	var gn, cR, L, aT, gp, aU, gq, gr, aV, Z, aa, gs, gt, gu, aW, gv int32
	var cS, gw, cT, cU, N, aX, aY, aZ, cV, gx, cW, bs, bt, bu, bv, bw int32
	var gy, cX, a0, gz, n, o, p, q, r, s, t, u, gA, gB, gC, gD int32
	var gE, gF, v, gG, gH, gI int32
	w = 0
	cY = m.G1
	if cY == 2 {
		goto w
	}
	e = l0
	x = l1
	bx = w
	ab = w
	O = w
	B = w
	by = w
	C = w
x:
	db = m.G1
	if db == 2 {
		goto y
	}
	g = w
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ac = bx
	f = by
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	a2 = ac
D:
	dm = m.G1
	bB = 0
	if base.B2i32(dm == bB)|base.B2i32(g == bB) != 0 {
		goto E
	}
	h = a2
F:
	dU = m.G1
	if dU == 0 {
		goto G
	}
	ag = ab
	D = O
H:
	dX = m.G1
	if dX == 0 {
		goto I
	}
	ai = h
	P = ag
	Q = B
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	aj = ai
L:
	d3 = m.G1
	if d3 == 0 {
		goto M
	}
	bQ = aj
	bR = D
N:
	ak = bQ
	al = P
	E = bR
	am = Q
b:
	if E != 0 {
		goto O
	}
	bS = e + 16
P:
	d5 = m.G1
	if d5 != 0 {
		goto Q
	}
	bT = bS
R:
	a5 = ak
	R = al
	an = E
	y = am
	ao = bT
g:
	d6 = m.G1
	if d6 == 0 {
		goto S
	}
	d = ao
	ap = a5
T:
	d8 = m.G1
	if d8 == 0 {
		goto U
	}
	a7 = ap
V:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	i = a7
X:
	eH = m.G1
	if eH == 0 {
		goto Y
	}
	at = R
	F = an
Z:
	eK = m.G1
	if eK == 0 {
		goto aa
	}
	av = i
	S = at
	T = y
ab:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	aw = av
ad:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	b9 = aw
	ca = F
af:
	ax = b9
	ay = S
	G = ca
	az = T
c:
	eS = m.G1
	if eS != 0 {
		goto ag
	}
	cb = d + 16
	if G != 0 {
		goto ah
	}
	cc = cb
ai:
	cd = cb
	ce = cc
aj:
	ba = cd
	bb = ax
	bc = ay
	bd = az
	aA = ce
h:
	eT = m.G1
	if eT == 0 {
		goto ak
	}
	aB = ba
	be = bb
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	cg = be
	z = aA
an:
	ch = aB
	c = x
	aC = cg
	bg = bc
	U = bd
	A = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	bh = ch
aq:
	eY = m.G1
	if eY == 0 {
		goto ar
	}
	bj = bh
	H = bg
as:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	j = aC
au:
	fx = m.G1
	if fx == 0 {
		goto av
	}
	I = bj
	aG = U
aw:
	fB = m.G1
	if fB == 0 {
		goto ax
	}
	aI = j
	V = H
	W = aG
ay:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto az
	}
	aJ = aI
aA:
	fH = m.G1
	if fH == 0 {
		goto aB
	}
	cw = I
	cx = aJ
aC:
	J = cw
	aK = cx
	aL = V
	aM = W
d:
	fJ = m.G1
	if fJ != 0 {
		goto aD
	}
	cy = c + 16
	if J != 0 {
		goto aE
	}
	cz = cy
aF:
	cA = cy
	cB = cz
aG:
	bm = cA
	X = aL
	aN = aM
	aO = cB
i:
	fK = m.G1
	if fK == 0 {
		goto aH
	}
	Y = aO
	aP = bm
aI:
	fM = m.G1
	if fM == 0 {
		goto aJ
	}
	bp = aP
	K = aN
aK:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto aL
	}
	k = X
aM:
	gl = m.G1
	if gl == 0 {
		goto aN
	}
	L = bp
	aT = A
aO:
	gp = m.G1
	if gp == 0 {
		goto aP
	}
	aV = k
	Z = K
	aa = aT
aQ:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 7) != 0 {
		goto aR
	}
	aW = aV
aS:
	gv = m.G1
	if gv == 0 {
		goto aT
	}
	cT = L
	cU = aW
aU:
	N = cT
	aX = cU
	aY = Z
	aZ = aa
e:
	if N != 0 {
		goto aV
	}
	cV = c + 16
aW:
	gx = m.G1
	if gx != 0 {
		goto aX
	}
	cW = cV
aY:
	bs = N
	bt = aX
	bu = aY
	bv = aZ
	bw = cW
j:
	gy = m.G1
	if gy == 0 {
		goto aZ
	}
a0:
	a0 = Y
f:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 32
	c2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	da = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = c3
	x = da
	bx = c4
	ab = c5
	O = c6
	B = c7
	by = c8
	C = c9
	goto x
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = u
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = t
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 32
	m.StepsLeft = b
	return 0
y:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	g = dh
	goto z
A:
	dj = m.G0
	bz = dj - 16
	m.G0 = bz
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ac = base.B2i32(dk&1 == 0)
	f = bz
	goto B
C:
	if ac == 0 {
		goto a2
	}
	bA = ac
a3:
	a5 = bA
	R = ab
	an = O
	y = B
	ao = e + 16
	goto g
a4:
	a2 = a1
	goto D
a2:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if a1 != 0 {
		goto a4
	}
	bA = a1
	goto a3
E:
	a3 = 0
	dn = m.G1
	if dn == 2 {
		goto a5
	}
	bD = a3
	bE = a3
a6:
	du = m.G1
	if du == 2 {
		goto a7
	}
	bF = a3
a8:
	dB = m.G1
	if dB == 0 {
		goto a9
	}
	ad = bD
	ae = bE
ba:
	dE = m.G1
	if dE == 0 {
		goto bb
	}
	af = ad
bc:
	dG = m.G1
	bI = 0
	if base.B2i32(dG == bI)|base.B2i32(bF == bI) != 0 {
		goto bd
	}
	bJ = af
be:
	a4 = bJ
k:
	dJ = m.G1
	if dJ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dT = m.G1
	if dT == 1 {
		n = e
		o = x
		p = a2
		q = ab
		r = O
		s = B
		t = C
		u = 0
		goto a
	}
	h = bL
	goto F
a5:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = ds
	bE = dt
	goto a6
bg:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = af
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ae
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bL = 0
	goto l
a7:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bF = dA
	goto a8
a9:
	dC = m.G0
	bG = dC - 16
	m.G0 = bG
	dD = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = dD
	ae = bG
	goto ba
bb:
	if ad == 0 {
		goto bh
	}
	dF = *(*int32)(unsafe.Add(a, _consts[28]))
	if dF == 0 {
		a4 = ad
		goto k
	}
	m.StepsLeft = b - 1
	bH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bH
	af = bH
	goto bc
bh:
	a4 = 20100480
	goto k
bd:
	m.StepsLeft = b - 1
	dH = Fn11049(m, af)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto bg
	}
	bJ = dH
	goto be
bf:
	m.G0 = ae + 16
	bL = a4
	goto l
G:
	if h == 0 {
		goto m
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dV != 0 {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bM == 0 {
		a5 = h
		R = bM
		an = O
		y = B
		ao = e + 16
		goto g
	}
m:
	bN = 0
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ag = base.B2i32(dW&1 == bN)
	D = bN
	goto H
I:
	if ag != 0 {
		ak = h
		al = ag
		E = D
		am = B
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+96)))
	dY = base.B2i32(ah == 0)
	if ah == 0 {
		ak = h
		al = ah
		E = D
		am = dY
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = dZ
	P = ah
	Q = f + 12
	goto J
K:
	m.StepsLeft = b - 1
	d1 = Fn9298(m, P, ai, Q)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d2 = m.G1
	if d2 == bO {
		n = e
		o = x
		p = ai
		q = P
		r = D
		s = Q
		t = C
		u = bO
		goto a
	}
	aj = d1
	goto L
M:
	bP = base.B2i32(aj == 0)
	if aj == 0 {
		ak = bP
		al = P
		E = D
		am = Q
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = bP
	bR = d4
	goto N
O:
	bS = E
	goto P
Q:
	bT = e
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	d = bU
	ap = base.B2i32(d7&1 == 0)
	goto T
U:
	if ap == 0 {
		goto bi
	}
	bV = ap
bj:
	ba = d
	bb = bV
	bc = R
	bd = y
	aA = d + 16
	goto h
bk:
	a7 = a6
	goto V
bi:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a6 != 0 {
		goto bk
	}
	bV = a6
	goto bj
W:
	a8 = 0
	ea = m.G1
	if ea == 2 {
		goto bl
	}
	bX = a8
	bY = a8
bm:
	eh = m.G1
	if eh == 2 {
		goto bn
	}
	bZ = a8
bo:
	eo = m.G1
	if eo == 0 {
		goto bp
	}
	aq = bX
	ar = bY
bq:
	er = m.G1
	if er == 0 {
		goto br
	}
	as = aq
bs:
	et = m.G1
	b2 = 0
	if base.B2i32(et == b2)|base.B2i32(bZ == b2) != 0 {
		goto bt
	}
	b3 = as
bu:
	a9 = b3
n:
	ew = m.G1
	if ew == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eG = m.G1
	if eG == 1 {
		n = d
		o = x
		p = a7
		q = R
		r = an
		s = y
		t = C
		u = 2
		goto a
	}
	i = b5
	goto X
bl:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 8
	ee = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bW)))
	eg = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = ef
	bY = eg
	goto bm
bw:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = as
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ar
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	b5 = 0
	goto o
bn:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bZ = en
	goto bo
bp:
	ep = m.G0
	b0 = ep - 16
	m.G0 = b0
	eq = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = eq
	ar = b0
	goto bq
br:
	if aq == 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, _consts[28]))
	if es == 0 {
		a9 = aq
		goto n
	}
	m.StepsLeft = b - 1
	b1 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b1
	as = b1
	goto bs
bx:
	a9 = 20100480
	goto n
bt:
	m.StepsLeft = b - 1
	eu = Fn11049(m, as)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bw
	}
	b3 = eu
	goto bu
bv:
	m.G0 = ar + 16
	b5 = a9
	goto o
Y:
	if i == 0 {
		goto p
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if eI != 0 {
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if b6 == 0 {
		ba = d
		bb = i
		bc = b6
		bd = y
		aA = d + 16
		goto h
	}
p:
	b7 = 0
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = base.B2i32(eJ&1 == b7)
	F = b7
	goto Z
aa:
	if at != 0 {
		ax = i
		ay = at
		G = F
		az = y
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+96)))
	eL = base.B2i32(au == 0)
	if au == 0 {
		ax = i
		ay = au
		G = F
		az = eL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	av = eM
	S = au
	T = f + 12
	goto ab
ac:
	m.StepsLeft = b - 1
	eO = Fn9298(m, S, av, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		n = d
		o = x
		p = av
		q = S
		r = F
		s = T
		t = C
		u = 3
		goto a
	}
	aw = eO
	goto ad
ae:
	b8 = base.B2i32(aw == 0)
	if aw == 0 {
		ax = b8
		ay = S
		G = F
		az = T
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = b8
	ca = eR
	goto af
ag:
	cd = d
	ce = G
	goto aj
ah:
	cc = G
	goto ai
ak:
	cf = 0
	aB = cf
	be = base.B2i32(x == cf)
	goto al
am:
	if be != 0 {
		a0 = aB
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	eV = base.B2i32(bf == 0)
	if bf == 0 {
		a0 = aB
		goto f
	}
	cg = eV
	z = bf
	goto an
ap:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bh = base.B2i32(eX&1 == 0)
	goto aq
ar:
	if bh == 0 {
		goto by
	}
	cj = bg
bz:
	bm = aC
	X = cj
	aN = U
	aO = c + 16
	goto i
bA:
	bj = ci
	H = bi
	goto as
by:
	bi = c + 96
	ci = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ci != 0 {
		goto bA
	}
	cj = bi
	goto bz
at:
	bk = 0
	e0 = m.G1
	if e0 == 2 {
		goto bB
	}
	cl = bk
	cm = bk
bC:
	e7 = m.G1
	if e7 == 2 {
		goto bD
	}
	cn = bk
bE:
	fe = m.G1
	if fe == 0 {
		goto bF
	}
	aD = cl
	aE = cm
bG:
	fh = m.G1
	if fh == 0 {
		goto bH
	}
	aF = aD
bI:
	fj = m.G1
	cq = 0
	if base.B2i32(fj == cq)|base.B2i32(cn == cq) != 0 {
		goto bJ
	}
	cr = aF
bK:
	bl = cr
q:
	fm = m.G1
	if fm == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fw = m.G1
	if fw == 1 {
		n = bj
		o = c
		p = aC
		q = H
		r = z
		s = U
		t = A
		u = 4
		goto a
	}
	j = ct
	goto au
bB:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = e5
	cm = e6
	goto bC
bM:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aE
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	ct = 0
	goto r
bD:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cn = fd
	goto bE
bF:
	ff = m.G0
	co = ff - 16
	m.G0 = co
	fg = *(*int32)(unsafe.Add(a, _consts[27]))
	aD = fg
	aE = co
	goto bG
bH:
	if aD == 0 {
		goto bN
	}
	fi = *(*int32)(unsafe.Add(a, _consts[28]))
	if fi == 0 {
		bl = aD
		goto q
	}
	m.StepsLeft = b - 1
	cp = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bI
bN:
	bl = 20100480
	goto q
bJ:
	m.StepsLeft = b - 1
	fk = Fn11049(m, aF)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bM
	}
	cr = fk
	goto bK
bL:
	m.G0 = aE + 16
	ct = bl
	goto r
av:
	if j == 0 {
		goto s
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if fy != 0 {
		goto s
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if fz == 0 {
		bm = j
		X = H
		aN = U
		aO = c + 16
		goto i
	}
s:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cu = 0
	I = cu
	aG = base.B2i32(fA&1 == cu)
	goto aw
ax:
	if aG != 0 {
		J = I
		aK = j
		aL = H
		aM = aG
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	fC = base.B2i32(aH == 0)
	if aH == 0 {
		J = I
		aK = j
		aL = aH
		aM = fC
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = fD
	V = aH
	W = f + 12
	goto ay
az:
	m.StepsLeft = b - 1
	fF = Fn9298(m, V, aI, W)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		n = I
		o = c
		p = aI
		q = V
		r = z
		s = W
		t = A
		u = 5
		goto a
	}
	aJ = fF
	goto aA
aB:
	cv = base.B2i32(aJ == 0)
	if aJ == 0 {
		J = I
		aK = cv
		aL = V
		aM = W
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cw = fI
	cx = cv
	goto aC
aD:
	cA = aK
	cB = J
	goto aG
aE:
	cz = J
	goto aF
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	cD = base.B2i32(z == cC)
	if z == cC {
		a0 = cD
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Y = cD
	aP = base.B2i32(fL&1 == 0)
	goto aI
aJ:
	if aP == 0 {
		goto bO
	}
	cE = aP
	cF = aN
bP:
	bs = cE
	bt = X
	bu = cF
	bv = A
	bw = c + 16
	goto j
bQ:
	bp = bo
	K = bn
	goto aK
bO:
	bn = c + 96
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		goto bQ
	}
	cE = bo
	cF = bn
	goto bP
aL:
	bq = 0
	fO = m.G1
	if fO == 2 {
		goto bR
	}
	cH = bq
	cI = bq
bS:
	fV = m.G1
	if fV == 2 {
		goto bT
	}
	cJ = bq
bU:
	f2 = m.G1
	if f2 == 0 {
		goto bV
	}
	aQ = cH
	aR = cI
bW:
	f5 = m.G1
	if f5 == 0 {
		goto bX
	}
	aS = aQ
bY:
	f7 = m.G1
	cM = 0
	if base.B2i32(f7 == cM)|base.B2i32(cJ == cM) != 0 {
		goto bZ
	}
	cN = aS
b0:
	br = cN
t:
	ga = m.G1
	if ga == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gk = m.G1
	if gk == 1 {
		n = Y
		o = c
		p = bp
		q = X
		r = z
		s = K
		t = A
		u = 6
		goto a
	}
	k = cP
	goto aM
bR:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cG)))
	fU = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = fT
	cI = fU
	goto bS
b2:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aS
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aR
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	cP = 0
	goto u
bT:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cJ = f1
	goto bU
bV:
	f3 = m.G0
	cK = f3 - 16
	m.G0 = cK
	f4 = *(*int32)(unsafe.Add(a, _consts[27]))
	aQ = f4
	aR = cK
	goto bW
bX:
	if aQ == 0 {
		goto b3
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if f6 == 0 {
		br = aQ
		goto t
	}
	m.StepsLeft = b - 1
	cL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cL
	aS = cL
	goto bY
b3:
	br = 20100480
	goto t
bZ:
	m.StepsLeft = b - 1
	f8 = Fn11049(m, aS)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto b2
	}
	cN = f8
	goto b0
b1:
	m.G0 = aR + 16
	cP = br
	goto u
aN:
	if k == 0 {
		goto v
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if gm != 0 {
		goto v
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if cQ == 0 {
		bs = cQ
		bt = k
		bu = K
		bv = A
		bw = c + 16
		goto j
	}
v:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cR = 0
	L = cR
	aT = base.B2i32(gn&1 == cR)
	goto aO
aP:
	if aT != 0 {
		N = L
		aX = k
		aY = K
		aZ = aT
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	gq = base.B2i32(aU == 0)
	if aU == 0 {
		N = L
		aX = k
		aY = aU
		aZ = gq
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = gr
	Z = aU
	aa = f + 12
	goto aQ
aR:
	m.StepsLeft = b - 1
	gt = Fn9298(m, Z, aV, aa)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		n = Y
		o = c
		p = L
		q = aV
		r = z
		s = Z
		t = aa
		u = 7
		goto a
	}
	aW = gt
	goto aS
aT:
	cS = base.B2i32(aW == 0)
	if aW == 0 {
		N = L
		aX = cS
		aY = Z
		aZ = aa
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = gw
	cU = cS
	goto aU
aV:
	cV = N
	goto aW
aX:
	cW = c
	goto aY
aZ:
	cX = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if cX != 0 {
		ch = Y
		c = cX
		aC = bs
		bg = bt
		U = bu
		A = bv
		goto ao
	}
	goto a0
a1:
	m.G0 = f + 16
	m.StepsLeft = b
	return a0
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c8, c9, da, db, dc, e, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, U, V, j, I, d, bA, aN, aO, bB, aP, bC, bD int32
	var k, dq, dr, ds, dt, du, dv, dw, l, dx, dy, bE, bF, dz, bG, ah int32
	var aQ, c, aR, D, dA, bH, bI, bJ, bK, r, bL, bM, n, o, E, dB int32
	var aS, dC, bN, ai, g, dD, aj, dE, ak, dF, bO, dG, dH, W, dI, aT int32
	var dJ, bP, dK, dL, dM, dN, dO, aU, dP, dQ, dR, al, aV, aW, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, bQ, d0, d1, bR, d2, d3, d4, d5, d6, d7 int32
	var d8, aX, d9, ea, eb, bS, bT, ec, am, ed, bU, aY, ee, ef, X, bV int32
	var eg, eh, ei, ej, ek, el, em, en, an, eo, ep, eq, er, es, et, eu int32
	var ev, bW, bX, ew, ex, bY, ey, ez, eA, eB, eC, eD, bZ, eE, eF, eG int32
	var eH, eI, b0, eJ, b1, ao, eK, eL, eM, b2, ap, F, eN, b3, b4, b5 int32
	var aZ, b6, a0, a1, eO, b7, b8, b9, ca, aq, ar, as, cb, at, eP, au int32
	var p, eQ, eR, cc, cd, ce, cf, J, G, cg, H, Y, ch, eS, a2, eT int32
	var a3, a4, K, eU, av, eV, eW, eX, aw, eY, ci, ax, eZ, cj, e0, e1 int32
	var e2, e3, e4, a5, e5, e6, e7, ay, a6, a7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, ck, fg, fh, cl, fi, fj, fk, fl, fm, fn, fo, a8, fp, fq int32
	var fr, cm, fs, az, ft, cn, co, fu, Z, aa, fv, cp, cq, cr, a9, cs int32
	var ct, cu, ba, L, q, s, aA, aB, fw, ab, fx, bb, fy, cv, aC, aD int32
	var bc, fz, bd, fA, fB, fC, fD, fE, ac, fF, fG, fH, fI, fJ, N, be int32
	var aE, cw, cx, fK, fL, fM, fN, fO, fP, fQ, aF, fR, fS, cy, aG, aH int32
	var fT, cz, ad, aI, cA, fU, bf, fV, cB, aJ, fW, cC, cD, fX, fY, bg int32
	var fZ, cE, bh, cF, cG, bi, bj, bk, f0, f1, cH, f2, bl, f3, f4, f5 int32
	var bm, bn, bo, bp, bq, f6, f7, f8, f9, ga, gb, ae, gc, gd, ge, gf int32
	var gg, af, h, gh, ag, cI, br, cJ, bs, O, cK, cL, cM, aK, cN, bt int32
	var bu, cO, cP, bv, cQ, cR, cS, cT, P, Q, R, S, T, gi, cU, cV int32
	var cW, cX, cY, cZ, bw, c0, c1, gj, gk, gl, gm, gn, gp, c2, gq, gr int32
	var aL, bx, gs, gt, gu, gv, gw, gx, gy, by, gz, c3, gA, gB, bz, gC int32
	var c4, gD, gE, c5, c6, gF, gG, gH, gI, gJ, gK, c7, gL, gM, gN, gO int32
	var gP, t, u, v, w, x, y, z, A, B, C, gQ, gR, gS, gT, gU int32
	var gV, f, gW, gX, gY int32
	var aM int64
	i = 0
	c8 = m.G1
	if c8 == 2 {
		goto m
	}
	U = l0
	V = l1
	j = l2
	I = l3
	d = l4
	bA = i
	aN = i
	aO = i
	bB = i
	aP = i
	bC = i
	bD = i
	k = i
n:
	dq = m.G1
	if dq == 2 {
		goto o
	}
	l = i
p:
	dx = m.G1
	if dx == 0 {
		goto q
	}
	ah = U
	aQ = bA
	c = bB
	aR = bC
	D = bD
r:
	dA = m.G1
	if dA == 0 {
		goto s
	}
	bH = ah
	bI = aO
	bJ = aP
	bK = aR
t:
	r = bH
	bL = aQ
	bM = aN
	n = bI
	o = bJ
	E = bK
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto v
	}
	ai = bL
	g = bM
w:
	dD = m.G1
	if dD == 0 {
		goto x
	}
	aj = ai
y:
	dE = m.G1
	if dE == 0 {
		goto z
	}
	ak = aj
A:
	dF = m.G1
	bO = 0
	if base.B2i32(dF == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	W = ak
C:
	dI = m.G1
	if dI == 0 {
		goto D
	}
	aT = W
E:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
	am = aT
G:
	ed = m.G1
	if am != 0 {
		goto H
	}
	bU = 1
I:
	if bU == 0 {
		ap = am
		F = o
		goto e
	}
	aY = am
f:
	ee = m.G1
	ef = m.G1
	if ef != 0 {
		goto J
	}
	X = base.B2i32(o != 2)
K:
	if X != 0 {
		goto L
	}
	bV = 1
M:
	if bV != 0 {
		goto N
	}
	ao = o
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
	b2 = X
Q:
	ap = b2
	F = ao
e:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	b6 = r
	a0 = n
	a1 = E
S:
	eO = m.G1
	if eO == 0 {
		goto T
	}
	b8 = b6
	b9 = ap
U:
	ca = b8
	aq = b9
	ar = g
	as = a0
	cb = F
	at = a1
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	au = ca
	p = cb
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	cd = au
	ce = as
	cf = at
Z:
	J = cd
	G = aq
	cg = ar
	H = ce
	Y = cf
	ch = k
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	a4 = cg
	K = ch
ac:
	eU = m.G1
	if eU == 0 {
		goto ad
	}
	av = a4
ae:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
	aw = av
ag:
	eY = m.G1
	if eY == 0 {
		goto ah
	}
	ax = aw
ai:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(l == 5) != 0 {
		goto aj
	}
	az = ax
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	co = az
am:
	fu = m.G1
	if fu == 0 {
		goto an
	}
ao:
	Z = G
	aa = co
c:
	fv = m.G1
	if fv == 0 {
		goto ap
	}
	cs = J
	ct = H
	cu = Y
aq:
	ba = cs
	L = Z
	q = aa
	s = ct
	aA = cu
	aB = K
g:
	fw = m.G1
	if fw != 0 {
		goto ar
	}
	ab = base.B2i32(c == 0)
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	aD = ab
	bc = d
au:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(l == 6) != 0 {
		goto av
	}
aw:
	gg = m.G1
	if gg == 0 {
		goto ax
	}
	af = aD
	h = bc
h:
	gh = m.G1
	if gh == 0 {
		goto ay
	}
	cQ = af
	cR = q
	cS = s
	cT = c
az:
	P = cQ
	Q = h
	R = cR
	S = cS
	T = cT
b:
	gi = m.G1
	if gi == 0 {
		goto aA
	}
	cU = P
	cV = Q
	cW = L
	cX = R
	cY = S
	cZ = T
	bw = p
	c0 = aA
	c1 = aB
aB:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(l == 7) != 0 {
		goto aC
	}
aD:
	gP = m.G1
	if gP == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 52
	dc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+44))
	do = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = dd
	V = dp
	j = de
	I = df
	d = dg
	bA = dh
	aN = di
	aO = dj
	bB = dk
	aP = dl
	bC = dm
	bD = dn
	k = do
	goto n
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = C
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 52
	m.StepsLeft = b
	return 0
o:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	l = dw
	goto p
q:
	dy = m.G0
	bE = dy - 16
	m.G0 = bE
	bF = 0
	dz = base.B2i32(U == 2)
	if U == 2 {
		goto aF
	}
	bG = U
aG:
	ah = base.B2i32(j <= 0)
	aQ = bF
	c = bG
	aR = dz
	D = bE
	goto r
aF:
	bG = bF
	goto aG
s:
	if ah != 0 {
		ca = ah
		aq = aQ
		ar = aN
		as = aO
		cb = aP
		at = aR
		goto V
	}
	bH = V
	bI = d
	bJ = 2
	bK = j
	goto t
v:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if aS&1 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	dC = Fn9868(m, aS)
	a = m.M
	b = m.StepsLeft
	bN = dC
aI:
	ai = base.B2i32(c == 0)
	g = bN
	goto w
aH:
	bN = aS<<8 | 14
	goto aI
x:
	if ai != 0 {
		aY = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	aj = base.B2i32(d == 0)
	goto y
z:
	if aj != 0 {
		aT = aj
		goto E
	}
	ak = D + 12
	goto A
B:
	m.StepsLeft = b - 1
	dG = Fn5901(m, c, ak, n)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		t = r
		u = d
		v = ak
		w = g
		x = n
		y = c
		z = o
		A = E
		B = k
		C = 0
		goto a
	}
	W = dG
	goto C
D:
	if W != 0 {
		ap = W
		F = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 10
	aY = W
	goto f
F:
	bP = 0
	dK = m.G1
	if dK == 2 {
		goto aJ
	}
	al = c
	aV = g
	aW = bP
aK:
	dS = m.G1
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	bQ = bP
aM:
	if base.B2i32(dS == 0)|base.B2i32(bQ == 0) != 0 {
		goto aN
	}
	bR = al
aO:
	d2 = m.G1
	if d2 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = 1
	ec = m.G1
	if ec == bT {
		t = r
		u = d
		v = aT
		w = g
		x = n
		y = c
		z = o
		A = E
		B = k
		C = bT
		goto a
	}
	am = bS
	goto G
aJ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aU)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	al = dP
	aV = dQ
	aW = dR
	goto aK
aQ:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = al
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	bS = 0
	goto i
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bQ = dZ
	goto aM
aN:
	m.StepsLeft = b - 1
	d0 = Fn5893(m, al, aV, aW)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aQ
	}
	bR = d0
	goto aO
aP:
	bS = bR
	goto i
H:
	bU = ed
	goto I
J:
	X = aY
	goto K
L:
	bV = ee
	goto M
N:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(l == 2) != 0 {
		goto aR
	}
	b1 = o
aS:
	ao = b1
	goto O
aR:
	eh = m.G1
	if eh == 2 {
		goto aT
	}
	an = 1
aU:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto aV
	}
	bW = 0
aW:
	if base.B2i32(eo == 0)|base.B2i32(bW == 0) != 0 {
		goto aX
	}
	bY = an
aY:
	ey = m.G1
	if ey == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		t = r
		u = d
		v = X
		w = g
		x = n
		y = c
		z = o
		A = E
		B = k
		C = 2
		goto a
	}
	b1 = b0
	goto aS
aT:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	an = en
	goto aU
a0:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bX
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bZ
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = an
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bZ
	b0 = 0
	goto j
aV:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bW = ev
	goto aW
aX:
	bX = 0
	m.StepsLeft = b - 1
	ew = Fn3887(m, bX, an)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto a0
	}
	bY = ew
	goto aY
aZ:
	b0 = bY
	goto j
P:
	m.StepsLeft = b - 1
	eL = Fn3907(m, ao, g)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		t = r
		u = d
		v = X
		w = g
		x = n
		y = c
		z = ao
		A = E
		B = k
		C = 3
		goto a
	}
	b2 = eL
	goto Q
R:
	b3 = 4
	b4 = r + b3
	b5 = n + b3
	aZ = E - 1
	if aZ != 0 {
		r = b4
		bL = ap
		bM = g
		n = b5
		o = F
		E = aZ
		goto u
	}
	b6 = b4
	a0 = b5
	a1 = aZ
	goto S
T:
	b7 = base.B2i32(F != 2)
	if F != 2 {
		cU = b7
		cV = d
		cW = j
		cX = g
		cY = a0
		cZ = c
		bw = F
		c0 = a1
		c1 = k
		goto aB
	}
	b8 = b7
	b9 = j
	goto U
W:
	au = base.B2i32(c == 0)
	p = I ^ I>>31
	goto X
Y:
	if au != 0 {
		ba = au
		L = aq
		q = ar
		s = as
		aA = at
		aB = k
		goto g
	}
	eR = base.B2i32(p <= 0)
	if p <= 0 {
		ba = eR
		L = aq
		q = ar
		s = as
		aA = at
		aB = k
		goto g
	}
	cc = j << 2
	cd = cc + V
	ce = d + cc
	cf = p
	goto Z
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2&1 != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	eT = Fn9868(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = eT
a2:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a3
	a4 = a3
	K = base.B2i32(d == 0)
	goto ac
a1:
	a3 = a2<<8 | 14
	goto a2
ad:
	if K != 0 {
		ax = a4
		goto ai
	}
	av = D + 12
	goto ae
af:
	m.StepsLeft = b - 1
	eW = Fn5901(m, c, av, H)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		t = J
		u = d
		v = G
		w = av
		x = H
		y = c
		z = p
		A = Y
		B = K
		C = 4
		goto a
	}
	aw = eW
	goto ag
ah:
	ci = base.B2i32(aw == 0)
	if aw == 0 {
		co = ci
		goto am
	}
	Z = G + 1
	aa = ci
	goto c
aj:
	cj = 0
	e0 = m.G1
	if e0 == 2 {
		goto a3
	}
	ay = c
	a6 = ax
	a7 = cj
a4:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	ck = cj
a6:
	if base.B2i32(e8 == 0)|base.B2i32(ck == 0) != 0 {
		goto a7
	}
	cl = ay
a8:
	fi = m.G1
	if fi == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fs = m.G1
	if fs == 1 {
		t = J
		u = d
		v = G
		w = ax
		x = H
		y = c
		z = p
		A = Y
		B = K
		C = 5
		goto a
	}
	az = cm
	goto ak
a3:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ay = e5
	a6 = e6
	a7 = e7
	goto a4
ba:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ay
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a7
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	cm = 0
	goto k
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	ck = ff
	goto a6
a7:
	m.StepsLeft = b - 1
	fg = Fn5893(m, ay, a6, a7)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto ba
	}
	cl = fg
	goto a8
a9:
	cm = cl
	goto k
al:
	cn = base.B2i32(az == 0)
	if az == 0 {
		Z = G
		aa = cn
		goto c
	}
	Z = G + 1
	aa = cn
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(H))) = 10
	goto ao
ap:
	cp = 4
	cq = J + cp
	cr = H + cp
	a9 = Y - 1
	if a9 != 0 {
		J = cq
		G = Z
		cg = aa
		H = cr
		Y = a9
		ch = K
		goto aa
	}
	cs = cq
	ct = cr
	cu = a9
	goto aq
ar:
	ab = ba
	goto as
at:
	if ab != 0 {
		af = ab
		h = d
		goto h
	}
	if I < 0 {
		af = ab
		h = d
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&32768 == 0 {
		goto bb
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cv = fy
bc:
	if d != 0 {
		goto bd
	}
	aC = L
be:
	if uint32(cv) <= uint32(aC) {
		P = bb
		Q = aC
		R = q
		S = s
		T = c
		goto b
	}
	aD = j + I
	bc = aC
	goto au
bb:
	cv = int32(uint32(bb)>>16) & 15
	goto bc
bd:
	aC = 0
	goto be
av:
	bd = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	N = c
	be = V
	aE = aD
	cw = bd
	cx = bd
bg:
	fK = m.G1
	if fK == 2 {
		goto bh
	}
	aF = bd
bi:
	fR = m.G1
	if fR == 0 {
		goto bj
	}
	aG = cw
	aH = cx
bk:
	fT = m.G1
	if aG != 0 {
		goto bl
	}
	cz = 1
bm:
	if cz != 0 {
		goto bn
	}
	bi = be
	bj = aE
	bk = aG
bo:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(aF == 1) != 0 {
		goto bp
	}
	bl = N
bq:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aF == 2) != 0 {
		goto br
	}
bs:
	f5 = m.G1
	if f5 == 0 {
		goto bt
	}
bu:
	gf = m.G1
	if gf == 1 {
		t = aD
		u = bc
		v = L
		w = q
		x = s
		y = c
		z = p
		A = aA
		B = aB
		C = 6
		goto a
	}
	goto aw
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 20
	fE = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)))
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	N = fF
	be = fJ
	aE = fG
	cw = fH
	cx = fI
	goto bg
d:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = bq
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aH
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 20
	goto bu
bh:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	aF = fQ
	goto bi
bj:
	fS = m.G0
	cy = fS - 16
	m.G0 = cy
	aG = base.B2i32(aE <= 0)
	aH = cy
	goto bk
bl:
	cz = fT
	goto bm
bn:
	ad = be
	aI = aE
	cA = aG
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = m.G1
	if fU == 0 {
		goto bw
	}
	aJ = cA
bx:
	fW = m.G1
	cC = 0
	if base.B2i32(fW == cC)|base.B2i32(aF == cC) != 0 {
		goto by
	}
	bg = aJ
bz:
	fZ = m.G1
	if fZ == 0 {
		goto bA
	}
	cF = ad
	cG = aI
bB:
	bi = cF
	bj = cG
	bk = bg
	goto bo
bw:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bf&1 != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	fV = Fn9868(m, bf)
	a = m.M
	b = m.StepsLeft
	cB = fV
bD:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cB
	aJ = aH + 12
	goto bx
bC:
	cB = bf<<8 | 14
	goto bD
by:
	cD = 0
	m.StepsLeft = b - 1
	fX = Fn5901(m, N, aJ, cD)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		bm = N
		bn = ad
		bo = aI
		bp = aJ
		bq = cD
		goto d
	}
	bg = fX
	goto bz
bA:
	cE = ad + 4
	bh = aI - 1
	if bh != 0 {
		ad = cE
		aI = bh
		cA = bg
		goto bv
	}
	cF = cE
	cG = bh
	goto bB
bp:
	m.StepsLeft = b - 1
	f1 = Fn5921(m, N)
	a = m.M
	b = m.StepsLeft
	cH = 1
	f2 = m.G1
	if f2 == cH {
		bm = N
		bn = bi
		bo = bj
		bp = bk
		bq = cH
		goto d
	}
	bl = f1
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4377(m, 16837796, bl)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		bm = bl
		bn = bi
		bo = bj
		bp = bk
		bq = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if c != 0 {
		P = af
		Q = h
		R = q
		S = s
		T = c
		goto b
	}
	if h == 0 {
		P = af
		Q = h
		R = q
		S = s
		T = c
		goto b
	}
	ag = j + p
	if ag <= 0 {
		P = ag
		Q = h
		R = q
		S = s
		T = c
		goto b
	}
	cI = 7
	br = ag & cI
	cJ = 0
	if uint32(cI) <= uint32(ag-1) {
		goto bE
	}
	cN = q
	bt = cJ
bF:
	bu = h + bt<<2
	cO = br
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = 10
	cP = bu + 4
	bv = cO - 1
	if bv != 0 {
		bu = cP
		cO = bv
		goto bG
	}
	cQ = cP
	cR = cN
	cS = bt
	cT = bv
	goto az
bE:
	bs = ag & 2147483640
	O = h
	cK = cJ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 42949672970
	*(*int64)(unsafe.Add(a, uint32(O))) = aM
	*(*int64)(unsafe.Add(a, uint32(O+24))) = aM
	*(*int64)(unsafe.Add(a, uint32(O+16))) = aM
	cL = 8
	*(*int64)(unsafe.Add(a, uint32(O+cL))) = aM
	cM = O + 32
	aK = cK + cL
	if aK != bs {
		O = cM
		cK = aK
		goto bH
	}
	if br == 0 {
		P = cM
		Q = h
		R = bs
		S = aK
		T = br
		goto b
	}
	cN = bs
	bt = aK
	goto bF
aA:
	m.G0 = D + 16
	m.StepsLeft = b
	return L
aC:
	gk = m.G1
	if gk == 2 {
		goto bI
	}
	aL = 16859977
	bx = bw
bJ:
	gs = m.G1
	if gs == 2 {
		goto bK
	}
	by = 0
bL:
	gz = m.G1
	c3 = 0
	if base.B2i32(gz == c3)|base.B2i32(by == c3) != 0 {
		goto bM
	}
	bz = aL
bN:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(by == 1) != 0 {
		goto bO
	}
bP:
	gE = m.G1
	if gE == 0 {
		goto bQ
	}
bR:
	gO = m.G1
	if gO == 1 {
		t = cU
		u = cV
		v = cW
		w = cX
		x = cY
		y = cZ
		z = bw
		A = c0
		B = c1
		C = 7
		goto a
	}
	goto aD
bI:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(c2)))
	gr = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aL = gq
	bx = gr
	goto bJ
l:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = c6
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c5
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bx
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	goto bR
bK:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	by = gy
	goto bL
bM:
	m.StepsLeft = b - 1
	gA = Fn4374(m, aL, bx)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		c5 = aL
		c6 = 0
		goto l
	}
	bz = gA
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5130(m, bz)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gD = m.G1
	if gD == c4 {
		c5 = bz
		c6 = c4
		goto l
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cA, cB, cC, cD, cE, r, cF, cG, cH, cI, cJ, cK, cL, c, e int32
	var a9, V, ba, s, n, cM, cN, cO, cP, cQ, cR, cS, o, cT, cU, bb int32
	var cV, W, d, cW, X, cX, bc, F, cY, cZ, c0, c1, c2, Y, c3, c4 int32
	var c5, c6, Z, bd, be, bf, c7, c8, c9, da, db, dc, dd, bg, de, df int32
	var az, bh, bi, bj, bk, bl, dg, aa, dh, bm, ab, bn, ac, di, bo, dj int32
	var bp, bq, br, bs, bt, dk, aA, aB, dl, bu, aC, dm, dn, do, dp, dq int32
	var dr, ds, dt, ad, du, dv, dw, dx, bv, dy, bw, ae, dz, bx, G, af int32
	var dA, H, dB, dC, by, dD, ag, dE, dF, ah, I, dG, bz, bA, dH, aD int32
	var dI, aE, aF, J, K, bB, bC, bD, bE, aG, aH, bF, bG, aI, L, aJ int32
	var k, dJ, dK, ai, dL, aj, dM, bH, ak, dN, aK, C, bI, bJ, bK, bL int32
	var aL, bM, bN, bO, aM, bP, bQ, dO, N, bR, bS, bT, D, bU, aN, al int32
	var am, dP, dQ, dR, aO, dS, O, an, ao, dT, dU, dV, dW, bV, ap, bW int32
	var dX, bX, p, dY, h, dZ, d0, bY, d1, bZ, aq, P, Q, R, d2, d3 int32
	var ar, d4, as, d5, b0, at, d6, aP, E, b1, b2, b3, b4, aQ, b5, b6 int32
	var b7, aR, b8, b9, d7, S, aS, ca, cb, cc, aT, cd, aU, d8, ce, cf int32
	var cg, ch, d9, aV, aW, aX, ci, T, aY, au, aZ, a0, ea, eb, ec, cj int32
	var l, f, i, g, j, ed, ee, q, ef, ck, eg, eh, a1, ei, cl, ej int32
	var U, ek, av, el, a2, em, a3, en, cm, eo, a4, a5, a6, aw, ep, eq int32
	var cn, co, er, cp, a7, es, et, ax, ay, eu, ev, ew, cq, cr, cs, ex int32
	var ey, a8, ez, eA, eB, t, u, v, w, x, y, z, eC, eD, eE, eF int32
	var eG, eH, A, eI, eJ, eK int32
	var ct, cu, cv, cw, cx, cy, cz int64
	B = 0
	cA = m.G1
	if cA == 2 {
		goto n
	}
	c = l0
	e = l1
	a9 = B
	V = B
	ba = B
	s = B
	n = B
o:
	cM = m.G1
	if cM == 2 {
		goto p
	}
	o = B
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	W = a9
	d = ba
s:
	cW = m.G1
	if cW == 0 {
		goto t
	}
	X = W
u:
	cX = m.G1
	bc = 0
	if base.B2i32(cX == bc)|base.B2i32(o == bc) != 0 {
		goto v
	}
w:
	bv = X
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	ae = bv
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	G = ae
	af = V
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
	H = af
D:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
	ag = G
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	aI = ag
	L = H
	aJ = s
	k = n
H:
	dJ = m.G1
	if dJ == 0 {
		goto I
	}
	aN = aI
	al = L
	am = aJ
J:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	aO = aN
L:
	dS = m.G1
	if dS == 0 {
		l = e
		f = aO
		i = al
		g = am
		j = k
		goto a
	}
	O = aO
	an = al
	ao = am
M:
	dT = m.G1
	if dT == 0 {
		goto N
	}
	aq = O
	P = an
	Q = ao
	R = k
g:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	cb = aq
P:
	cc = cb
	aT = P
	cd = Q
	aU = R
Q:
	d8 = m.G1
	if d8 == 0 {
		goto R
	}
	ce = cc
	cf = aT
	cg = cd
	ch = aU
S:
	d9 = m.G1
	if d9 == 0 {
		goto T
	}
	aY = ce
	au = cf
	aZ = cg
	a0 = ch
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(o == 3) != 0 {
		goto V
	}
	cj = aY
W:
	l = e
	f = cj
	i = au
	g = aZ
	j = a0
a:
	ed = m.G1
	if ed == 0 {
		goto X
	}
	U = l
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	av = U
aa:
	el = m.G1
	if el == 0 {
		goto ab
	}
	a6 = av
	aw = g
ac:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(o == 4) != 0 {
		goto ad
	}
ae:
	cn = a6
	co = aw
af:
	er = m.G1
	if er == 0 {
		goto ag
	}
	cp = cn
	a7 = co
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	ax = c
	ay = cp
aj:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(o == 5) != 0 {
		goto ak
	}
al:
	ew = m.G1
	if ew == 0 {
		goto am
	}
	cq = ax
	cr = ay
	cs = a7
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	a8 = cq
ap:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(o == 6) != 0 {
		goto aq
	}
ar:
	eB = m.G1
	if eB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 28
	cE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = cF
	e = cL
	a9 = cG
	V = cH
	ba = cI
	s = cJ
	n = cK
	goto o
b:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = z
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = y
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	m.StepsLeft = b
	return 0
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	o = cS
	goto q
r:
	cU = m.G0
	bb = cU - 96
	m.G0 = bb
	cV = *(*int32)(unsafe.Add(a, _consts[29]))
	W = cV
	d = bb
	goto s
t:
	if W != 0 {
		bv = W
		goto x
	}
	X = d + 28
	goto u
v:
	F = 0
	cY = m.G1
	if cY == 2 {
		goto at
	}
	Z = X
	bd = F
	be = F
	bf = F
au:
	c7 = m.G1
	if c7 == 2 {
		goto av
	}
	bg = F
aw:
	de = m.G1
	if de == 0 {
		goto ax
	}
	bm = F
	ab = bd
	bn = be
	ac = bf
ay:
	di = m.G1
	if di == 0 {
		goto az
	}
	aB = bn
aA:
	dl = m.G1
	bu = 0
	if base.B2i32(dl == bu)|base.B2i32(bg == bu) != 0 {
		goto aB
	}
h:
	dn = m.G1
	if dn == 0 {
		goto aC
	}
i:
	dx = m.G1
	if dx == 1 {
		t = c
		u = e
		v = X
		w = V
		x = s
		y = n
		z = 0
		goto b
	}
	goto w
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = c3
	bd = c6
	be = c4
	bf = c5
	goto au
aD:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aC
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	goto i
av:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bg = dd
	goto aw
ax:
	df = m.G0
	az = df - 16
	m.G0 = az
	bh = *(*int32)(unsafe.Add(a, _consts[30]))
	bi = *(*int32)(unsafe.Add(a, _consts[29]))
	if bi != 0 {
		aa = bi
		goto j
	}
	m.StepsLeft = b - 1
	bj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if bl == bk {
		aa = bk
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	aa = dg
j:
	dh = *(*int32)(unsafe.Add(a, uint32(bh+44)))
	bm = base.B2i32(aa != dh)
	ab = az
	bn = aa
	ac = bh
	goto ay
az:
	if bm == 0 {
		goto aE
	}
	bq = *(*int32)(unsafe.Add(a, _consts[29]))
	if bq != 0 {
		aA = bq
		goto k
	}
	m.StepsLeft = b - 1
	br = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = br
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(br+28)))
	if bt == bs {
		aA = bs
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	aA = dk
k:
	aB = aA
	goto aA
aE:
	bo = ac + 48
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dj + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp
	goto h
aB:
	aC = 0
	m.StepsLeft = b - 1
	Fn11339(m, aB, ac, aC, aC, Z)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aD
	}
	goto h
aC:
	m.G0 = ab + 16
	goto i
y:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bw
	ae = base.B2i32(c == bw)
	goto z
A:
	if ae != 0 {
		cc = ae
		aT = V
		cd = s
		aU = n
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	G = bx
	af = base.B2i32(bx == 0)
	goto B
C:
	if af != 0 {
		aq = G
		P = af
		Q = s
		R = n
		goto g
	}
	H = d + 32
	goto D
E:
	m.StepsLeft = b - 1
	dC = Fn9298(m, G, c, H)
	a = m.M
	b = m.StepsLeft
	by = 1
	dD = m.G1
	if dD == by {
		t = c
		u = e
		v = G
		w = H
		x = s
		y = n
		z = by
		goto b
	}
	ag = dC
	goto F
G:
	dF = base.B2i32(ag == 0)
	if ag == 0 {
		aq = dF
		P = H
		Q = s
		R = n
		goto g
	}
	ah = 0
	I = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dG = base.B2i32(I < ah)
	if I < ah {
		aq = I
		P = dG
		Q = ah
		R = n
		goto g
	}
	bz = I & 16777215
	bA = *(*int32)(unsafe.Add(a, _consts[32]))
	if bz < bA {
		goto aF
	}
	aD = ah
aG:
	dI = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = c
	aF = dI
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if K != 0 {
		goto aI
	}
	bB = 0
aJ:
	if bB == 0 {
		goto aK
	}
	bE = 1
	if uint32((J-65)&255) < 26 {
		goto aL
	}
	aG = J
aM:
	if uint32((K-65)&255) < 26 {
		goto aN
	}
	aH = K
aO:
	if aG == aH&255 {
		aE = aE + bE
		aF = aF + bE
		goto aH
	}
	if base.I32_extend8_s(aH) < base.I32_extend8_s(aG) {
		goto aP
	}
	bF = -1
aQ:
	bG = bF
aR:
	aI = I
	L = base.B2i32(bG == 0)
	aJ = aD
	k = bA
	goto H
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[33])))
	aD = dH
	goto aG
aI:
	bB = J
	goto aJ
aK:
	if K&255 != 0 {
		goto aS
	}
	bC = 0
aT:
	if J != 0 {
		goto aU
	}
	bD = bC
aV:
	bG = bD
	goto aR
aS:
	bC = -1
	goto aT
aU:
	bD = 1
	goto aV
aL:
	aG = J | 32
	goto aM
aN:
	aH = K | 32
	goto aO
aP:
	bF = 1
	goto aQ
I:
	if L != 0 {
		O = aI
		an = L
		ao = aJ
		goto M
	}
	if c&3 == 0 {
		C = c
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dK == 0 {
		goto aW
	}
	ai = c + 1
	if ai&3 == 0 {
		C = ai
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dL == 0 {
		N = ai
		goto d
	}
	aj = c + 2
	if aj&3 == 0 {
		C = aj
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dM == 0 {
		N = aj
		goto d
	}
	bH = 3
	ak = c + bH
	if ak&bH == 0 {
		C = ak
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dN == 0 {
		N = ak
		goto d
	}
	aK = c + 4
	if aK&3 != 0 {
		N = aK
		goto d
	}
	C = aK
c:
	bI = C - 5
	bJ = C - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aL = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aL)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aL
		goto aX
	}
	bO = bL
	aM = aL
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if dO != 0 {
		bO = bQ
		aM = aM + bP
		goto aY
	}
	N = bQ
d:
	bR = N - c
aZ:
	if 63 < uint32(bR) {
		goto a0
	}
	bS = 0
	bT = k + 1
	if 256 < bT {
		goto a1
	}
	D = bT
a2:
	bU = base.B2i32(D < 0)
	if D < 0 {
		l = e
		f = D
		i = bU
		g = bS
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	aN = D
	al = bU
	am = bS
	goto J
aW:
	bR = 0
	goto aZ
a0:
	l = e
	f = -1
	i = L
	g = 0
	j = k
	goto a
a1:
	D = -2
	goto a2
K:
	m.StepsLeft = b - 1
	dQ = Fn4493(m, 20104764, k, c, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		t = c
		u = e
		v = aN
		w = al
		x = am
		y = k
		z = 2
		goto b
	}
	aO = dQ
	goto L
N:
	dU = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU&16777215<<4)+uint32(_consts[34])))
	if dV == 0 {
		goto a3
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	if dW&1 != 0 {
		l = e
		f = -3
		i = an
		g = 0
		j = k
		goto a
	}
a3:
	bV = 0
	ap = O << 4
	bW = ap + 20104764
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34])))
	if dX != 0 {
		l = e
		f = O
		i = an
		g = bV
		j = bW
		goto a
	}
	bX = 8
	p = e + bX
	dY = *(*int32)(unsafe.Add(a, uint32(p)+56))
	ct = *(*int64)(unsafe.Add(a, uint32(p)))
	cu = *(*int64)(unsafe.Add(a, uint32(p)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(p)+16))
	cw = *(*int64)(unsafe.Add(a, uint32(p)+24))
	cx = *(*int64)(unsafe.Add(a, uint32(p)+32))
	cy = *(*int64)(unsafe.Add(a, uint32(p)+40))
	cz = *(*int64)(unsafe.Add(a, uint32(p)+48))
	h = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(h+56))) = cz
	*(*int64)(unsafe.Add(a, uint32(h+48))) = cy
	*(*int64)(unsafe.Add(a, uint32(h+40))) = cx
	*(*int64)(unsafe.Add(a, uint32(h+32))) = cw
	*(*int64)(unsafe.Add(a, uint32(h+24))) = cv
	*(*int64)(unsafe.Add(a, uint32(h+16))) = cu
	bY = h + bX
	*(*int64)(unsafe.Add(a, uint32(bY))) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cx
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cz
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dY
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = d1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34]))) = bZ
	l = bZ
	f = O
	i = h
	g = bV
	j = bW
	goto a
O:
	if c&3 == 0 {
		E = c
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d3 == 0 {
		goto a4
	}
	ar = c + 1
	if ar&3 == 0 {
		E = ar
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d4 == 0 {
		S = ar
		goto f
	}
	as = c + 2
	if as&3 == 0 {
		E = as
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if d5 == 0 {
		S = as
		goto f
	}
	b0 = 3
	at = c + b0
	if at&b0 == 0 {
		E = at
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if d6 == 0 {
		S = at
		goto f
	}
	aP = c + 4
	if aP&3 != 0 {
		S = aP
		goto f
	}
	E = aP
e:
	b1 = E - 5
	b2 = E - 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 4
	b4 = b1 + b3
	aQ = b2 + b3
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b6 = -2139062144
	if (16843008-b5|b5)&b6 == b6 {
		b1 = b4
		b2 = aQ
		goto a5
	}
	b7 = b4
	aR = aQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = 1
	b9 = b7 + b8
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if d7 != 0 {
		b7 = b9
		aR = aR + b8
		goto a6
	}
	S = b9
f:
	aS = S - c
a7:
	ca = base.B2i32(uint32(aS) <= 63)
	if uint32(aS) <= 63 {
		ce = ca
		cf = P
		cg = Q
		ch = R
		goto S
	}
	cb = ca
	goto P
a4:
	aS = 0
	goto a7
R:
	l = e
	f = -1
	i = aT
	g = 1
	j = aU
	goto a
T:
	aV = 1
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	aX = aW + aV
	ci = base.B2i32(256 < aX)
	if 256 < aX {
		goto a8
	}
	T = aX
a9:
	if T < 0 {
		l = e
		f = T
		i = aW
		g = aV
		j = ci
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = T
	aY = T
	au = aW
	aZ = aV
	a0 = ci
	goto U
a8:
	T = -2
	goto a9
V:
	m.StepsLeft = b - 1
	eb = Fn4493(m, 20104764, au, c, e)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		t = c
		u = e
		v = aY
		w = au
		x = aZ
		y = a0
		z = 3
		goto b
	}
	cj = eb
	goto W
X:
	ee = *(*int32)(unsafe.Add(a, _consts[29]))
	if ee == 0 {
		goto ba
	}
bb:
	U = f + 3
	goto Y
ba:
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	ef = *(*int32)(unsafe.Add(a, uint32(q+184)))
	ck = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if ef != ck {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q+188)))
	eh = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if eg != eh {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9966(m, q, ck)
	a = m.M
	b = m.StepsLeft
l:
	a1 = q + 48
	ei = *(*int32)(unsafe.Add(a, uint32(a1)))
	cl = ei - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cl
	ej = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ej == 0 {
		goto bc
	}
bd:
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto bd
Z:
	switch U {
	case 0:
		cp = U
		a7 = g
		goto ah
	case 1:
		cq = c
		cr = U
		cs = g
		goto an
	default:
	}
	av = base.B2i32(g == 0)
	goto aa
ab:
	if av != 0 {
		cn = av
		co = g
		goto af
	}
	a2 = 0
	em = base.B2i32(f < a2)
	if f < a2 {
		a4 = em
		a5 = a2
		goto m
	}
	a3 = f & 16777215
	en = *(*int32)(unsafe.Add(a, _consts[32]))
	if en <= a3 {
		a4 = a3
		a5 = 0
		goto m
	}
	cm = a3 << 4
	eo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[33])))
	a4 = cm + 20104772
	a5 = eo
m:
	a6 = a4
	aw = a5
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4494(m, c, aw)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		t = c
		u = a6
		v = f
		w = i
		x = aw
		y = j
		z = 4
		goto b
	}
	goto ae
ag:
	m.G0 = d + 96
	m.StepsLeft = b
	return f
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = et
	ay = d + 16
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, ax, 16900352, ay)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		t = ax
		u = ay
		v = f
		w = i
		x = a7
		y = j
		z = 5
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	ey = *(*int32)(unsafe.Add(a, _consts[35]))
	a8 = ey
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4959(m, a8, 16970829, d)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		t = a8
		u = cr
		v = f
		w = i
		x = cs
		y = j
		z = 6
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4746(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[25]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn4748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, c, n, o, y, ak, al, am, an, ao, ap, bx, by, bz, bA, bB int32
	var bC, bD, aq, bE, ar, as, at, g, bF, Q, bG, au, av, z, aw, ax int32
	var bH, R, ay, az, aA, aB, aC, aD, d, j, k, p, aE, S, bI, A int32
	var bJ, aF, aG, bK, bL, q, bM, T, U, bN, V, bO, aH, bP, aI, aJ int32
	var aK, bQ, B, bR, aL, bS, bT, W, i, X, Y, aM, t, bU, C, bV int32
	var aN, aO, D, aP, aQ, aR, bW, E, bX, Z, aS, aT, aa, ab, aU, bY int32
	var F, bZ, ac, b0, b1, r, ad, G, l, aV, ae, H, u, aW, aX, aY int32
	var aZ, a0, a1, b2, I, b3, af, ag, J, a2, K, a3, a4, ah, a5, b4 int32
	var L, b5, a6, ai, a7, b6, N, b7, aj, b8, O, P, s, v, w, b9 int32
	var ca, a8, a9, ba, bb, bc, bd, cb, be, cc, bf, bg, cd, bh, x, ce int32
	var cf, cg, ch, ci, cj, ck, f, cl, cm, cn int32
	h = 0
	bi = m.G1
	if bi == 2 {
		goto d
	}
	c = l0
	n = l1
	o = l2
	y = l3
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
e:
	bx = m.G1
	if bx == 2 {
		goto f
	}
	aq = h
g:
	bE = m.G1
	if bE == 0 {
		goto h
	}
	at = ak
	g = an
i:
	bF = m.G1
	if bF == 0 {
		goto j
	}
	aB = n
	aC = at
	aD = al
	d = am
	j = ao
	k = ap
k:
	p = aB
	aE = aC
	S = aD
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto m
	}
	A = aE
n:
	bJ = m.G1
	aF = 0
	if base.B2i32(bJ == aF)|base.B2i32(aq == aF) != 0 {
		goto o
	}
	q = S
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	U = p
r:
	bN = m.G1
	if bN == 0 {
		aH = U
		goto s
	}
	V = U
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
v:
	aH = V
s:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	B = aH
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	bh = q
z:
	x = bh
a:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bn
	n = bw
	o = bo
	y = bp
	ak = bq
	al = br
	am = bs
	an = bt
	ao = bu
	ap = bv
	goto e
B:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aG
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 40
	m.StepsLeft = b
	return 0
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = bD
	goto g
h:
	ar = m.G0
	as = ar - 16
	m.G0 = as
	at = ar
	g = as
	goto i
j:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn12589(m, 24)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto D
	}
	if o == 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	if bG == 0 {
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z != 0 {
		goto F
	}
	az = n
	aA = z
G:
	aB = az
	aC = av
	aD = aA
	d = Q
	j = au
	k = av + au
	goto k
C:
	*(*int32)(unsafe.Add(a, _consts[37])) = 6
	x = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[37])) = 48
	x = 0
	goto a
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(z) <= uint32(aw) {
		goto H
	}
	R = z - aw
	if uint32(n) < uint32(R) {
		goto I
	}
	ay = R
J:
	az = ay
	aA = R
	goto G
H:
	ax = 0
	if o == ax {
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, _consts[29]))
	if bH == 0 {
	}
K:
	m.StepsLeft = b - 1
	Fn12592(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = 6
	x = ax
	goto a
I:
	ay = n
	goto J
m:
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	A = p * k
	goto n
o:
	aG = 0
	m.StepsLeft = b - 1
	bK = Fn12281(m, aG, A, 3, 131106, -1, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto B
	}
	q = bK
	goto p
q:
	if q != -1 {
		V = p
		goto t
	}
	T = int32(uint32(p) >> 1)
	if T != 0 {
		p = T
		aE = A
		S = q
		goto l
	}
	U = T
	goto r
u:
	if q != 0 {
		B = V
		goto x
	}
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	if aI != 0 {
		goto L
	}
	aJ = 48
M:
	aK = 0
	if o == aK {
		goto N
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if bQ == 0 {
	}
N:
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[37])) = aJ
	x = aK
	goto a
L:
	aJ = aI
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(d+aL))) = j
	bS = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	bT = *(*int32)(unsafe.Add(a, _consts[38]))
	W = bT
	i = 0
	X = bS
	Y = h
	aM = B
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		goto P
	}
	D = W
Q:
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	aQ = 0
	if D <= aQ {
		goto R
	}
	aR = aQ
S:
	r = D
	ad = D
	G = aP
	l = aR
c:
	aV = 0
	if ad <= aV {
		goto T
	}
	ae = aV
U:
	H = ae + l + t
	u = H + i
	*(*int32)(unsafe.Add(a, uint32(u))) = t + l + i
	aW = u + 8
	*(*int32)(unsafe.Add(a, uint32(aW))) = j
	if r != 0 {
		goto V
	}
	a1 = 12
	b2 = m.G0
	I = b2 - 16
	m.G0 = I
	m.StepsLeft = b - 1
	Fn10064(m, I+a1)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(g+a1) < uint32(b3) {
		goto W
	}
	af = -1
X:
	*(*int32)(unsafe.Add(a, _consts[38])) = af
	m.G0 = I + 16
	ag = *(*int32)(unsafe.Add(a, _consts[36]))
	J = u + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	K = u + 4
	a3 = 0
	if af <= a3 {
		goto Y
	}
	a4 = a3
Z:
	*(*int32)(unsafe.Add(a, uint32(K))) = i + (t + (l + a4))
	ah = *(*int32)(unsafe.Add(a, _consts[38]))
	if ah != 0 {
		goto aa
	}
	a5 = 12
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	Fn10064(m, L+a5)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(g+a5) < uint32(b5) {
		goto ab
	}
	a6 = -1
ac:
	*(*int32)(unsafe.Add(a, _consts[38])) = a6
	m.G0 = L + 16
	ai = *(*int32)(unsafe.Add(a, _consts[38]))
	if ai != 0 {
		goto ad
	}
	a7 = 12
	b6 = m.G0
	N = b6 - 16
	m.G0 = N
	m.StepsLeft = b - 1
	Fn10064(m, N+a7)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(g+a7) < uint32(b7) {
		goto ae
	}
	aj = -1
af:
	*(*int32)(unsafe.Add(a, _consts[38])) = aj
	m.G0 = N + 16
	b8 = *(*int32)(unsafe.Add(a, _consts[38]))
	O = aj
	P = b8
	s = ag
	v = K
	w = J
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b9 - s
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = 0
	if a8 < O {
		goto ag
	}
	a9 = a8 - s
ah:
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + a9
	ba = i + H
	*(*int32)(unsafe.Add(a, uint32(ba+24))) = X
	*(*int32)(unsafe.Add(a, uint32(ba+16))) = c
	bb = i + k
	bc = 1
	bd = aM - bc
	if bd != 0 {
		W = P
		i = bb
		X = u
		Y = Y + bc
		aM = bd
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = cb
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	be = c + 12
	cc = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cc + B
	bf = c + 4
	bg = bb + (H - k)
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if y != 0 {
		goto ai
	}
aj:
	if o == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, _consts[29]))
	if cd == 0 {
	}
ak:
	bh = d
	goto z
al:
	bW = m.G0
	E = bW - 16
	m.G0 = E
	m.StepsLeft = b - 1
	Fn10064(m, E+12)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g+8) < uint32(bX) {
		goto am
	}
	Z = -1
an:
	*(*int32)(unsafe.Add(a, _consts[38])) = Z
	m.G0 = E + 16
	aS = *(*int32)(unsafe.Add(a, _consts[36]))
	aT = 0
	if Z <= aT {
		goto ao
	}
	aa = aT
ap:
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	if ab != 0 {
		goto aq
	}
	aU = 12
	bY = m.G0
	F = bY - 16
	m.G0 = F
	m.StepsLeft = b - 1
	Fn10064(m, F+aU)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(g+aU) < uint32(bZ) {
		goto ar
	}
	ac = -1
as:
	*(*int32)(unsafe.Add(a, _consts[38])) = ac
	m.G0 = F + 16
	b0 = *(*int32)(unsafe.Add(a, _consts[36]))
	b1 = *(*int32)(unsafe.Add(a, _consts[38]))
	r = b1
	ad = ac
	G = b0
	l = aa
	goto c
P:
	bU = m.G0
	C = bU - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Fn10064(m, C+12)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(g+8) < uint32(bV) {
		goto at
	}
	aN = -1
au:
	*(*int32)(unsafe.Add(a, _consts[38])) = aN
	m.G0 = C + 16
	aO = *(*int32)(unsafe.Add(a, _consts[38]))
	if aO == 0 {
		goto al
	}
	D = aO
	goto Q
at:
	aN = 1
	goto au
R:
	aR = aP
	goto S
am:
	Z = 1
	goto an
ao:
	aa = aS
	goto ap
aq:
	r = ab
	ad = ab
	G = aS
	l = aa
	goto c
ar:
	ac = 1
	goto as
T:
	ae = j - G
	goto U
V:
	aX = i + H
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = j
	aY = 0
	if r <= aY {
		goto av
	}
	aZ = aY
aw:
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = l + aZ + t + i
	a0 = ae + (l + (k*Y + t))
	O = r
	P = r
	s = G
	v = a0 + 4
	w = a0 + 12
	goto b
av:
	aZ = j
	goto aw
W:
	af = 1
	goto X
Y:
	a4 = a2
	goto Z
aa:
	O = ah
	P = ah
	s = ag
	v = K
	w = J
	goto b
ab:
	a6 = 1
	goto ac
ad:
	O = ai
	P = ai
	s = ag
	v = K
	w = J
	goto b
ae:
	aj = 1
	goto af
ag:
	a9 = s
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	goto aj
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn5646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c2, c3, c4, c5, c6, e, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, r, s, bw, bx, aC, aD, t, Z, aE, aF, T, k int32
	var l, dk, dl, dm, dn, do, dp, dq, n, dr, ds, by, dt, c, aa, du int32
	var bz, aG, dv, bA, U, dw, dx, dy, dz, dA, ab, dB, dC, dD, dE, ac int32
	var bB, bC, bD, dF, dG, dH, dI, dJ, dK, dL, bE, dM, dN, aH, bF, bG int32
	var bH, bI, bJ, dO, ad, dP, bK, ae, bL, af, dQ, bM, dR, bN, bO, bP int32
	var bQ, bR, dS, aI, aJ, dT, bS, aK, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var ag, d2, d3, d4, d5, d6, d7, aL, d8, bT, aM, bU, aN, aO, bV, d9 int32
	var V, ea, eb, W, ec, ed, bW, ee, ef, eg, eh, bX, ei, bY, ah, bZ int32
	var ej, X, ai, d, h, i, ek, b0, el, em, en, b1, b2, b3, aj, ak int32
	var aP, eo, aQ, ep, eq, er, es, et, u, eu, ev, ew, ex, ey, ez, aR int32
	var aS, aT, al, b4, b5, eA, eB, eC, eD, eE, eF, eG, b6, eH, eI, aU int32
	var b7, aV, aW, eJ, b8, eK, eL, b9, eM, eN, eO, eP, eQ, eR, eS, v int32
	var eT, eU, eV, ca, eW, cb, eX, cc, aX, cd, aY, am, w, x, eY, ce int32
	var o, cf, cg, eZ, ch, p, an, e0, e1, e2, ci, ao, ap, e3, aZ, e4 int32
	var e5, e6, e7, e8, y, e9, fa, fb, fc, fd, fe, a0, a1, a2, aq, cj int32
	var ck, ff, fg, fh, fi, fj, fk, fl, cl, fm, fn, a3, cm, a4, a5, fo int32
	var cn, fp, fq, co, fr, fs, ft, fu, fv, fw, fx, z, fy, fz, fA, cp int32
	var fB, cq, a6, a7, fC, cr, q, ar, fD, fE, fF, cs, as, at, fG, a8 int32
	var fH, fI, fJ, fK, fL, A, fM, fN, fO, fP, fQ, fR, a9, ba, bb, au int32
	var ct, cu, fS, fT, fU, fV, fW, fX, fY, cv, fZ, f0, bc, cw, bd, be int32
	var f1, cx, f2, f3, cy, f4, f5, f6, f7, f8, f9, ga, B, gb, gc, gd int32
	var cz, ge, cA, bf, av, gf, aw, cB, cC, cD, cE, cF, cG, gg, cH, cI int32
	var bg, bh, cJ, gh, cK, cL, cM, bi, ax, bj, bk, cN, cO, gi, gj, cP int32
	var bl, ay, gk, gl, cQ, az, bm, gm, bn, gn, gp, gq, gr, gs, C, gt int32
	var gu, gv, gw, gx, gy, bo, bp, bq, aA, cR, cS, gz, gA, gB, gC, gD int32
	var gE, gF, cT, gG, gH, br, cU, bs, bt, gI, cV, gJ, gK, cW, gL, gM int32
	var gN, gO, gP, gQ, gR, D, gS, gT, gU, cX, gV, cY, gW, gX, cZ, aB int32
	var gY, bu, gZ, g0, g1, j, g2, c0, g3, g4, bv, g5, c1, g6, E, F int32
	var G, H, I, J, K, L, N, O, P, g7, g8, g9, ha, hb, hc, f int32
	var hd, he, hf int32
	var Y, Q, R, S int64
	g = 0
	c2 = m.G1
	if c2 == 2 {
		goto p
	}
	r = l0
	s = l1
	bw = g
	bx = g
	aC = g
	aD = g
	t = g
	Z = g
	aE = g
	aF = g
	T = g
	k = g
	l = g
q:
	dk = m.G1
	if dk == 2 {
		goto r
	}
	n = g
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	c = bw
	aa = bx
u:
	du = m.G1
	if aa != 0 {
		goto v
	}
	bz = 1
w:
	aG = 0
	dv = m.G1
	if base.B2i32(dv == aG)|base.B2i32(n == aG) != 0 {
		goto x
	}
	bA = aG
y:
	if bA != 0 {
		goto z
	}
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	X = aa
	ai = aC
	d = aD
	h = aE
	i = aF
C:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
E:
	em = m.G1
	if em == 0 {
		goto F
	}
	aj = X
	ak = ai
	aP = Z
G:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	cb = aj
I:
	eX = m.G1
	if eX == 0 {
		goto J
	}
	aY = cb
	am = ak
	w = aP
	x = T
K:
	eY = m.G1
	if am != 0 {
		goto L
	}
	ce = 1
M:
	if ce != 0 {
		goto N
	}
	cE = aY
	cF = am
	cG = t
O:
	gg = m.G1
	if gg == 0 {
		goto P
	}
	bg = cE
	bh = cG
	cJ = w
Q:
	gh = m.G1
	if gh == 0 {
		goto R
	}
	cL = bg
	cM = cF
	bi = l
S:
	ax = cL
	bj = cM
	bk = cJ
	cN = x
	cO = k
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi == 0 {
		goto U
	}
	bl = cN
	ay = cO
V:
	gk = m.G1
	if gk == 0 {
		goto W
	}
	az = bk
	bm = bl
X:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(n == 5) != 0 {
		goto Y
	}
	cY = az
Z:
	gW = m.G1
	if gW == 0 {
		goto aa
	}
	cZ = cY
ab:
	aB = cZ
ac:
	gY = m.G1
	if gY == 0 {
		goto ad
	}
c:
	g0 = m.G1
	if g0 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
p:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 52
	c6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	di = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = c7
	s = dj
	bw = c8
	bx = c9
	aC = da
	aD = db
	t = dc
	Z = dd
	aE = de
	aF = df
	T = dg
	k = dh
	l = di
	goto q
a:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = P
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = O
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 52
	m.StepsLeft = b
	return
r:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	n = dq
	goto s
t:
	ds = m.G0
	by = ds + -64
	m.G0 = by
	dt = *(*int32)(unsafe.Add(a, _consts[29]))
	c = by
	aa = dt
	goto u
v:
	bz = du
	goto w
x:
	bA = bz
	goto y
z:
	U = 0
	dw = m.G1
	if dw == 2 {
		goto ag
	}
	ac = c
	bB = U
	bC = U
	bD = U
ah:
	dF = m.G1
	if dF == 2 {
		goto ai
	}
	bE = U
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
	bK = U
	ae = bB
	bL = bC
	af = bD
al:
	dQ = m.G1
	if dQ == 0 {
		goto am
	}
	aJ = bL
an:
	dT = m.G1
	bS = 0
	if base.B2i32(dT == bS)|base.B2i32(bE == bS) != 0 {
		goto ao
	}
d:
	dV = m.G1
	if dV == 0 {
		goto ap
	}
e:
	d5 = m.G1
	if d5 == 1 {
		E = aa
		F = aC
		G = aD
		H = t
		I = Z
		J = aE
		K = aF
		L = T
		N = k
		O = l
		P = 0
		goto a
	}
	goto A
ag:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = dB
	bB = dE
	bC = dC
	bD = dD
	goto ah
aq:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aK
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	goto e
ai:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bE = dL
	goto aj
ak:
	dN = m.G0
	aH = dN - 16
	m.G0 = aH
	bF = *(*int32)(unsafe.Add(a, _consts[30]))
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	if bG != 0 {
		ad = bG
		goto f
	}
	m.StepsLeft = b - 1
	bH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	if bJ == bI {
		ad = bI
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	ad = dO
f:
	dP = *(*int32)(unsafe.Add(a, uint32(bF+44)))
	bK = base.B2i32(ad != dP)
	ae = aH
	bL = ad
	af = bF
	goto al
am:
	if bK == 0 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, _consts[29]))
	if bO != 0 {
		aI = bO
		goto g
	}
	m.StepsLeft = b - 1
	bP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bP
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if bR == bQ {
		aI = bQ
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	aI = dS
g:
	aJ = aI
	goto an
ar:
	bM = af + 48
	dR = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dR + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	*(*int32)(unsafe.Add(a, uint32(ac))) = bN
	goto d
ao:
	aK = 0
	m.StepsLeft = b - 1
	Fn11339(m, aJ, af, aK, aK, ac)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aq
	}
	goto d
ap:
	m.G0 = ae + 16
	goto e
B:
	d7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if d7 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL+184)))
	bT = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	if d8 == bT {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9964(m, aL, bT)
	a = m.M
	b = m.StepsLeft
h:
	aM = c + 8
	bU = *(*int32)(unsafe.Add(a, _consts[29]))
	if bU == 0 {
		goto as
	}
	V = bU
at:
	if V == 0 {
		W = V
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, _consts[39]))
	if ea != 0 {
		W = V
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(V+328)))
	ah = eb
au:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	bZ = ah + 16
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	X = bZ
	ai = ej
	d = c + 24
	h = ah
	i = aM
	goto C
b:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ec == 1 {
		goto av
	}
aw:
	if W == 0 {
		goto ax
	}
	bX = W + 328
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = ei
az:
	ah = bY
	goto au
as:
	aN = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	aO = 0
	if aN == aO {
		W = aO
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if bV == 0 {
		W = aO
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	V = d9
	goto at
av:
	ed = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = ed + 616
	ee = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ee != 0 {
		bX = bW
		goto ay
	}
	goto aw
ax:
	ef = *(*int32)(unsafe.Add(a, _consts[30]))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+32)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+328)))
	bY = eh
	goto az
D:
	m.StepsLeft = b - 1
	Fn5568(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	el = m.G1
	if el == b0 {
		E = X
		F = ai
		G = d
		H = t
		I = Z
		J = h
		K = i
		L = T
		N = k
		O = l
		P = b0
		goto a
	}
	goto E
F:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	b1 = 32
	b2 = en | b1
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(b2)
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(ai&b1 == 0))
	b3 = c + 4
	aj = b3
	ak = b3
	aP = b2
	goto G
H:
	aQ = 0
	ep = m.G1
	if ep == 2 {
		goto aA
	}
	aR = 2736
	aS = aj
	aT = 2737
	al = ak
	b4 = aQ
	b5 = aQ
aB:
	eA = m.G1
	if eA == 2 {
		goto aC
	}
	b6 = aQ
aD:
	eH = m.G1
	if eH == 0 {
		goto aE
	}
	aV = b4
	aW = b5
aF:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(b6 == b8) != 0 {
		goto aG
	}
	b9 = al
aH:
	eM = m.G1
	if eM == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		E = aj
		F = ak
		G = d
		H = t
		I = aP
		J = h
		K = i
		L = T
		N = k
		O = l
		P = 2
		goto a
	}
	cb = ca
	goto I
aA:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aR = eu
	aS = ev
	aT = ew
	al = ex
	b4 = ez
	b5 = ey
	goto aB
aJ:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aV
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	ca = 0
	goto i
aC:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b6 = eG
	goto aD
aE:
	eI = m.G0
	aU = eI - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	b7 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b7
	aV = b7
	aW = aU
	goto aF
aG:
	m.StepsLeft = b - 1
	eK = Fn5173(m, aV, aR, aS, aT, al)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto aJ
	}
	b9 = eK
	goto aH
aI:
	m.G0 = aW + 16
	ca = b9
	goto i
J:
	cc = *(*int32)(unsafe.Add(a, _consts[30]))
	aX = cc + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cd
	am = base.B2i32(cd == aX)
	w = aX
	x = cc
	goto K
L:
	ce = eY
	goto M
N:
	o = aY
	cf = am
	cg = t
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = m.G1
	if eZ == 0 {
		goto aL
	}
	p = cf
	an = cg
aM:
	e0 = m.G1
	if e0 == 0 {
		goto aN
	}
	ao = p
	ap = an
aO:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(n == 3) != 0 {
		goto aP
	}
	cq = ao
aQ:
	a6 = cq
	a7 = ap
j:
	fC = m.G1
	if fC == 0 {
		goto aR
	}
	q = a6
	ar = a7
aS:
	fD = m.G1
	if fD == 0 {
		goto aT
	}
	as = q
	at = ar
aU:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(n == 4) != 0 {
		goto aV
	}
	cA = as
aW:
	bf = cA
	av = at
k:
	gf = m.G1
	if gf == 0 {
		goto aX
	}
	cC = o
	cD = bf
aY:
	cE = cC
	cF = cD
	cG = av
	goto O
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(o+60)))
	p = ch
	an = base.B2i32(ch == 0)
	goto aM
aN:
	if an != 0 {
		a6 = p
		a7 = an
		goto j
	}
	e1 = base.B2i32(p == h)
	if p == h {
		a6 = p
		a7 = e1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(e2)
	ci = c + 4
	ao = ci
	ap = ci
	goto aO
aP:
	aZ = 0
	e4 = m.G1
	if e4 == 2 {
		goto aZ
	}
	a0 = 2736
	a1 = ao
	a2 = 2737
	aq = ap
	cj = aZ
	ck = aZ
a0:
	ff = m.G1
	if ff == 2 {
		goto a1
	}
	cl = aZ
a2:
	fm = m.G1
	if fm == 0 {
		goto a3
	}
	a4 = cj
	a5 = ck
a4:
	fo = m.G1
	cn = 0
	if base.B2i32(fo == cn)|base.B2i32(cl == cn) != 0 {
		goto a5
	}
	co = aq
a6:
	fr = m.G1
	if fr == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fB = m.G1
	if fB == 1 {
		E = o
		F = ao
		G = d
		H = ap
		I = w
		J = h
		K = i
		L = x
		N = k
		O = l
		P = 3
		goto a
	}
	cq = cp
	goto aQ
aZ:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(y)))
	fa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a0 = e9
	a1 = fa
	a2 = fb
	aq = fc
	cj = fe
	ck = fd
	goto a0
a8:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = a4
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	cp = 0
	goto l
a1:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cl = fl
	goto a2
a3:
	fn = m.G0
	a3 = fn - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	cm = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cm
	a4 = cm
	a5 = a3
	goto a4
a5:
	m.StepsLeft = b - 1
	fp = Fn5173(m, a4, a0, a1, a2, aq)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto a8
	}
	co = fp
	goto a6
a7:
	m.G0 = a5 + 16
	cp = co
	goto l
aR:
	cr = *(*int32)(unsafe.Add(a, uint32(o - -64)))
	q = cr
	ar = base.B2i32(cr == 0)
	goto aS
aT:
	if ar != 0 {
		bf = q
		av = ar
		goto k
	}
	fE = base.B2i32(q == h)
	if q == h {
		bf = q
		av = fE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(fF)
	cs = c + 4
	as = cs
	at = cs
	goto aU
aV:
	a8 = 0
	fH = m.G1
	if fH == 2 {
		goto a9
	}
	a9 = 2736
	ba = as
	bb = 2737
	au = at
	ct = a8
	cu = a8
ba:
	fS = m.G1
	if fS == 2 {
		goto bb
	}
	cv = a8
bc:
	fZ = m.G1
	if fZ == 0 {
		goto bd
	}
	bd = ct
	be = cu
be:
	f1 = m.G1
	cx = 0
	if base.B2i32(f1 == cx)|base.B2i32(cv == cx) != 0 {
		goto bf
	}
	cy = au
bg:
	f4 = m.G1
	if f4 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ge = m.G1
	if ge == 1 {
		E = o
		F = as
		G = d
		H = at
		I = w
		J = h
		K = i
		L = x
		N = k
		O = l
		P = 4
		goto a
	}
	cA = cz
	goto aW
a9:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	a9 = fM
	ba = fN
	bb = fO
	au = fP
	ct = fR
	cu = fQ
	goto ba
bi:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bd
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	cz = 0
	goto m
bb:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cv = fY
	goto bc
bd:
	f0 = m.G0
	bc = f0 - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	cw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cw
	bd = cw
	be = bc
	goto be
bf:
	m.StepsLeft = b - 1
	f2 = Fn5173(m, bd, a9, ba, bb, au)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto bi
	}
	cy = f2
	goto bg
bh:
	m.G0 = be + 16
	cz = cy
	goto m
aX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	cB = base.B2i32(w != aw)
	if w != aw {
		o = aw
		cf = cB
		cg = av
		goto aK
	}
	cC = aw
	cD = cB
	goto aY
P:
	cH = x + 584
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bg = base.B2i32(cI == 0)
	bh = cH
	cJ = cI
	goto Q
R:
	if bg != 0 {
		goto c
	}
	cK = 0
	cL = cK
	cM = cK
	bi = x + 580
	goto S
U:
	gj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cP = *(*int32)(unsafe.Add(a, uint32(gj+ax)))
	bl = cP
	ay = base.B2i32(cP == h)
	goto V
W:
	if ay != 0 {
		aB = bk
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(gl)
	cQ = c + 4
	az = cQ
	bm = cQ
	goto X
Y:
	bn = 0
	gn = m.G1
	if gn == 2 {
		goto bj
	}
	bo = 2736
	bp = az
	bq = 2737
	aA = bm
	cR = bn
	cS = bn
bk:
	gz = m.G1
	if gz == 2 {
		goto bl
	}
	cT = bn
bm:
	gG = m.G1
	if gG == 0 {
		goto bn
	}
	bs = cR
	bt = cS
bo:
	gI = m.G1
	cV = 0
	if base.B2i32(gI == cV)|base.B2i32(cT == cV) != 0 {
		goto bp
	}
	cW = aA
bq:
	gL = m.G1
	if gL == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		E = ax
		F = bj
		G = d
		H = bh
		I = az
		J = h
		K = i
		L = bm
		N = ay
		O = bi
		P = 5
		goto a
	}
	cY = cX
	goto Z
bj:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 24
	gs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bo = gt
	bp = gu
	bq = gv
	aA = gw
	cR = gy
	cS = gx
	goto bk
bs:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bs
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 24
	cX = 0
	goto n
bl:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cT = gF
	goto bm
bn:
	gH = m.G0
	br = gH - 16
	m.G0 = br
	m.StepsLeft = b - 1
	cU = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cU
	bs = cU
	bt = br
	goto bo
bp:
	m.StepsLeft = b - 1
	gJ = Fn5173(m, bs, bo, bp, bq, aA)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bs
	}
	cW = gJ
	goto bq
br:
	m.G0 = bt + 16
	cX = cW
	goto n
aa:
	gX = *(*int32)(unsafe.Add(a, uint32(bh)))
	cZ = gX
	goto ab
ad:
	bu = bj + 1
	gZ = base.B2i32(uint32(bu) < uint32(aB))
	if uint32(bu) < uint32(aB) {
		ax = ax + 12
		bj = bu
		bk = aB
		cN = gZ
		cO = ay
		goto T
	}
	goto c
ae:
	g1 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g1 == 0 {
		goto bt
	}
bu:
	m.G0 = c - -64
	goto af
bt:
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	g2 = *(*int32)(unsafe.Add(a, uint32(j+184)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if g2 != c0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j+188)))
	g4 = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if g3 != g4 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9966(m, j, c0)
	a = m.M
	b = m.StepsLeft
o:
	bv = j + 48
	g5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = c1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	g6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if g6 == 0 {
		goto bv
	}
bw:
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bw
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var R, dV, dW, dX, dY, dZ, x, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var S, L, g, cl, az, cm, N, O, ab, d9, ea, eb, ec, ed, ee, ef int32
	var w, eg, eh, cn, be, h, ei, ej, ek, bf, co, el, cp, cq, em, cr int32
	var b, aA, en, cs, bg, eo, ep, eq, er, es, ac, et, eu, ev, ew, ex int32
	var ey, T, aB, bh, aC, ct, cu, ez, eA, eB, eC, eD, eE, eF, cv, eG int32
	var eH, cw, aD, j, eI, cx, cy, eJ, cz, bi, bj, bk, eK, cA, eL, eM int32
	var bl, eN, eO, eP, bm, eQ, eR, eS, eT, eU, eV, eW, ad, eX, eY, eZ int32
	var cB, e0, i, e1, aE, e2, aF, aG, aH, e3, bn, e4, e5, e6, e7, e8 int32
	var ae, e9, fa, fb, fc, fd, fe, U, aI, bo, aJ, cC, cD, ff, fg, fh int32
	var fi, fj, fk, fl, cE, fm, fn, cF, aK, k, fo, cG, cH, fp, cI, bp int32
	var bq, br, fq, cJ, fr, fs, bs, ft, fu, fv, bt, fw, fx, fy, fz, fA int32
	var fB, fC, af, fD, fE, fF, cK, cL, fG, bu, fH, aL, as, ag, fI, fJ int32
	var aM, fK, fL, fM, at, fN, aN, fO, bv, au, fP, bw, cM, fQ, fR, bx int32
	var cN, fS, fT, by, cO, fU, fV, cP, aO, bz, bA, cQ, fW, fX, ah, aP int32
	var aQ, fY, bB, fZ, f0, f1, f2, f3, ai, f4, f5, f6, f7, f8, f9, V int32
	var aR, bC, aS, cR, cS, ga, gb, gc, gd, ge, gf, gg, cT, gh, gi, cU int32
	var aT, l, gj, cV, cW, gk, cX, bD, bE, bF, gl, cY, gm, gn, bG, gp int32
	var gq, gr, bH, gs, gt, gu, gv, gw, gx, gy, aj, gz, gA, gB, cZ, gC int32
	var bI, gD, y, r, e, c0, c1, gE, bJ, c2, bK, c3, gF, aU, gG, aV int32
	var gH, gI, c4, gJ, gK, gL, gM, c5, gN, c6, gO, bL, gP, ak, aW, W int32
	var gQ, gR, aX, c7, gS, c8, bM, s, al, X, gT, c9, gU, gV, av, gW int32
	var z, P, A, gX, gY, gZ, da, db, g0, bN, dc, g1, dd, de, g2, df int32
	var c, aY, bO, bP, g3, bQ, g4, g5, g6, g7, g8, am, g9, ha, hb, hc int32
	var hd, he, Y, aZ, bR, a0, dg, dh, hf, hg, hh, hi, hj, hk, hl, di int32
	var hm, hn, dj, a1, n, ho, dk, dl, hp, dm, bS, bT, bU, hq, dn, hr int32
	var hs, bV, ht, hu, hv, bW, hw, hx, hy, hz, hA, hB, hC, an, hD, hE int32
	var hF, do, hG, aw, hH, hI, dp, t, f, p, q, hJ, a2, hK, hL, hM int32
	var hN, hO, a3, hP, hQ, hR, hS, u, dq, dr, ds, hT, hU, hV, hW, hX int32
	var hY, hZ, dt, h0, h1, du, dv, a4, ax, Z, h2, ao, h3, h4, dw, h5 int32
	var h6, h7, bX, h8, h9, ia, ib, ic, id, bY, ie, ig, dx, bZ, ih, ii int32
	var ay, ij, dy, Q, ik, il, im, in, io, ip, iq, a5, ir, is, it, dz int32
	var iu, a6, iv, b0, b1, a7, iw, b2, ix, iy, iz, iA, iB, b3, iC, iD int32
	var iE, a8, dA, dB, iF, iG, iH, iI, iJ, iK, iL, dC, iM, iN, b4, b5 int32
	var b6, iO, dD, iP, iQ, dE, iR, iS, iT, iU, iV, iW, iX, b7, iY, iZ int32
	var i0, dF, i1, ap, i2, b8, b9, i3, ca, cb, i4, i5, dG, a9, cc, cd int32
	var dH, dI, dJ, i6, ce, i7, i8, i9, ja, jb, aq, jc, jd, je, jf, jg int32
	var jh, aa, ba, cf, bb, dK, dL, ji, jj, jk, jl, jm, jn, jo, dM, jp int32
	var jq, dN, bc, o, jr, dO, dP, js, dQ, cg, ch, ci, jt, dR, ju, jv int32
	var cj, jw, jx, jy, ck, jz, jA, jB, jC, jD, jE, jF, ar, jG, jH, jI int32
	var dS, jJ, dT, jK, dU, v, jL, B, C, D, E, F, G, H, I, J int32
	var jM, jN, jO, jP, jQ, jR, K, jS, jT, jU int32
	var bd, jV, jW, jX int64
	R = 0
	dV = m.G1
	if dV == 2 {
		goto A
	}
	S = l0
	L = l1
	g = l2
	cl = R
	az = R
	cm = R
	N = R
	O = R
	ab = R
B:
	d9 = m.G1
	if d9 == 2 {
		goto C
	}
	w = R
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	be = cl
	h = cm
F:
	ei = m.G1
	if ei == 0 {
		goto G
	}
	aA = be
H:
	en = m.G1
	cs = 0
	if base.B2i32(en == cs)|base.B2i32(w == cs) != 0 {
		goto I
	}
	i = az
J:
	e1 = m.G1
	if e1 == 0 {
		goto K
	}
	aE = aA
L:
	e2 = m.G1
	if e2 == 0 {
		goto M
	}
	aF = S
	aG = L
	aH = g
N:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	bu = aF
P:
	fH = m.G1
	if fH == 0 {
		goto Q
	}
	aL = bu
	as = aG
	ag = aH
R:
	fI = m.G1
	if fI == 0 {
		goto S
	}
	aM = aE
T:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(w == 2) != 0 {
		goto U
	}
	at = ag
V:
	fN = m.G1
	if fN == 0 {
		goto W
	}
	aP = aL
	aQ = at
X:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(w == 3) != 0 {
		goto Y
	}
	bI = aP
Z:
	gD = m.G1
	if gD == 0 {
		goto aa
	}
	y = bI
	r = as
	e = aQ
	c0 = aM
	c1 = i
ab:
	gE = m.G1
	if gE == 0 {
		goto ac
	}
	ak = c0
	aW = c1
	W = ab
ad:
	gQ = m.G1
	if gQ == 0 {
		goto ae
	}
	bM = ak
	s = aW
	al = N
	X = O
af:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(w == 4) != 0 {
		goto ag
	}
	av = bM
ah:
	gW = m.G1
	if gW == 0 {
		goto ai
	}
	aY = av
	bO = al
	bP = X
aj:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(w == 5) != 0 {
		goto ak
	}
	aw = s
al:
	hH = m.G1
	if hH == 0 {
		goto am
	}
	dp = aY
an:
	t = dp
	f = aw
	p = bO
	q = bP
d:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(w == 6) != 0 {
		goto ao
	}
	a6 = t
ap:
	iv = m.G1
	if iv == 0 {
		goto aq
	}
	a7 = e
ar:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(w == 7) != 0 {
		goto as
	}
	ap = a7
at:
	i2 = m.G1
	if i2 == 0 {
		goto au
	}
	a9 = y
	cc = r
	cd = ap
	dH = a6
	dI = p
	dJ = W
av:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(w == 8) != 0 {
		goto aw
	}
	dT = a9
ax:
	jK = m.G1
	if jK != 0 {
		goto ay
	}
	dU = dT + f
az:
	v = dU
c:
	jL = m.G1
	if jL == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 36
	dZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	S = d0
	L = d8
	g = d1
	cl = d2
	az = d3
	cm = d4
	N = d5
	O = d6
	ab = d7
	goto B
e:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = J
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(K))) = B
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = I
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 36
	m.StepsLeft = d
	return 0
C:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	w = ef
	goto D
E:
	eh = m.G0
	cn = eh - 80
	m.G0 = cn
	be = base.B2i32(g == 0)
	h = cn
	goto F
G:
	if be == 0 {
		goto aB
	}
aC:
	if g == 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	co = ek & 31
aD:
	switch co {
	case 0:
		cr = 16930731
		goto j
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		goto aH
	case 5:
		goto aI
	case 6:
		goto aJ
	case 7:
		goto aK
	case 8:
		goto aL
	case 9:
		goto aM
	case 10:
		goto aN
	case 11:
		goto aO
	case 12:
		goto aP
	case 13:
		goto aQ
	case 14:
		goto aR
	case 15:
		goto aS
	default:
	case 17:
		goto aT
	case 18:
		goto aU
	case 19:
		goto aV
	case 20:
		goto aW
	case 21:
		goto aX
	case 22:
		goto aY
	case 26:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	}
	b = 16837796
a:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b
	aA = h + 32
	goto H
aB:
	ej = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		y = S
		r = L
		e = g
		c0 = ej
		c1 = az
		goto ab
	}
	goto aC
j:
	b = cr
	goto a
a3:
	em = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[41])))
	cr = em
	goto j
i:
	bf = base.I32_rotl(g, int32(31))
	if base.B2i32(uint32(bf) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bf)%32))&1) != 0 {
		goto a3
	}
	co = g&1 | 20
	goto aD
aP:
	if g == 0 {
		goto a4
	}
	el = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(el&-2)))
	if cp != 0 {
		goto a5
	}
	cq = 16938631
a6:
	b = cq
	goto a
a1:
	b = 16931577
	goto a
a2:
	b = 16937203
	goto a
a0:
	b = 16919156
	goto a
aZ:
	b = 16923628
	goto a
aY:
	b = 16929445
	goto a
aX:
	b = 16926142
	goto a
aW:
	b = 16926368
	goto a
aV:
	b = 16930335
	goto a
aU:
	b = 16929966
	goto a
aT:
	b = 16926732
	goto a
aS:
	b = 16927440
	goto a
aR:
	b = 16915153
	goto a
aQ:
	b = 16928200
	goto a
aO:
	b = 16931285
	goto a
aN:
	b = 16926151
	goto a
aM:
	b = 16918129
	goto a
aL:
	b = 16928168
	goto a
aK:
	b = 16914863
	goto a
aJ:
	b = 16923311
	goto a
aI:
	b = 16928580
	goto a
aH:
	b = 16918269
	goto a
aG:
	b = 16931208
	goto a
aF:
	b = 16919100
	goto a
aE:
	b = 16918253
	goto a
a4:
	b = 16938631
	goto a
a5:
	cq = cp
	goto a6
I:
	bg = 0
	eo = m.G1
	if eo == 2 {
		goto a7
	}
	T = S
	aB = L
	bh = 16819720
	aC = aA
	ct = bg
	cu = bg
a8:
	ez = m.G1
	if ez == 2 {
		goto a9
	}
	cv = bg
ba:
	eG = m.G1
	if eG == 0 {
		goto bb
	}
	aD = ct
	j = cu
bc:
	eI = m.G1
	if eI == 0 {
		goto bd
	}
	bj = aB
	bk = aD
be:
	eK = m.G1
	cA = 0
	if base.B2i32(eK == cA)|base.B2i32(cv == cA) != 0 {
		goto bf
	}
	bl = bk
bg:
	eN = m.G1
	if eN == 0 {
		goto bh
	}
bi:
	bm = bl
k:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e0 = m.G1
	if e0 == 1 {
		B = S
		C = L
		D = g
		E = aA
		F = az
		G = N
		H = O
		I = ab
		J = 0
		goto e
	}
	i = cB
	goto J
a7:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 24
	es = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	T = et
	aB = eu
	bh = ev
	aC = ew
	ct = ey
	cu = ex
	goto a8
bk:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = T
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bk
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	cB = 0
	goto l
a9:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	cv = eF
	goto ba
bb:
	eH = m.G0
	cw = eH - 32
	m.G0 = cw
	aD = base.B2i32(T == 0)
	j = cw
	goto bc
bd:
	if aD == 0 {
		goto bl
	}
	cy = aD
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	eJ = 520
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(eJ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 4361
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cz
	if T != 0 {
		goto bn
	}
	bi = cz
bo:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bi
	bj = j + 4
	bk = cy
	goto be
bl:
	cx = -1
	if aB <= 0 {
		bm = cx
		goto k
	}
	cy = cx
	goto bm
bn:
	bi = aB - 1
	goto bo
bf:
	m.StepsLeft = d - 1
	eL = Fn9275(m, bj, bh, aC)
	a = m.M
	d = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto bk
	}
	bl = eL
	goto bg
bh:
	if T == 0 {
		bm = bl
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(eP)
	goto bi
bj:
	m.G0 = j + 32
	cB = bm
	goto l
K:
	if uint32(L) <= uint32(i) {
		v = i
		goto c
	}
	aE = base.B2i32(g&1 == 0)
	goto L
M:
	if aE != 0 {
		aL = S
		as = L
		ag = g
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g >> 1
	aF = h + 16
	aG = L - i
	aH = S + i
	goto N
O:
	bn = 0
	e4 = m.G1
	if e4 == 2 {
		goto bp
	}
	U = aH
	aI = aG
	bo = 16895421
	aJ = aF
	cC = bn
	cD = bn
bq:
	ff = m.G1
	if ff == 2 {
		goto br
	}
	cE = bn
bs:
	fm = m.G1
	if fm == 0 {
		goto bt
	}
	aK = cC
	k = cD
bu:
	fo = m.G1
	if fo == 0 {
		goto bv
	}
	bq = aI
	br = aK
bw:
	fq = m.G1
	cJ = 0
	if base.B2i32(fq == cJ)|base.B2i32(cE == cJ) != 0 {
		goto bx
	}
	bs = br
by:
	ft = m.G1
	if ft == 0 {
		goto bz
	}
bA:
	bt = bs
m:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = 1
	fG = m.G1
	if fG == cL {
		B = aF
		C = aG
		D = aH
		E = aE
		F = i
		G = N
		H = O
		I = ab
		J = cL
		goto e
	}
	bu = cK
	goto P
bp:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	U = e9
	aI = fa
	bo = fb
	aJ = fc
	cC = fe
	cD = fd
	goto bq
bC:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(af))) = U
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = br
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 24
	cK = 0
	goto n
br:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cE = fl
	goto bs
bt:
	fn = m.G0
	cF = fn - 32
	m.G0 = cF
	aK = base.B2i32(U == 0)
	k = cF
	goto bu
bv:
	if aK == 0 {
		goto bD
	}
	cH = aK
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	fp = 520
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 4361
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cI
	if U != 0 {
		goto bF
	}
	bp = cI
bG:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bp
	bq = k + 4
	br = cH
	goto bw
bD:
	cG = -1
	if aI <= 0 {
		bt = cG
		goto m
	}
	cH = cG
	goto bE
bF:
	bp = aI - 1
	goto bG
bx:
	m.StepsLeft = d - 1
	fr = Fn9275(m, bq, bo, aJ)
	a = m.M
	d = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bC
	}
	bs = fr
	goto by
bz:
	if U == 0 {
		bt = bs
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(fv)
	goto bA
bB:
	m.G0 = k + 32
	cK = bt
	goto n
Q:
	v = bu + i
	goto c
S:
	fJ = base.B2i32(ag&254 != 14)
	if ag&254 != 14 {
		v = i
		goto c
	}
	aM = fJ
	goto T
U:
	m.StepsLeft = d - 1
	fL = Fn9850(m, ag)
	a = m.M
	d = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		B = aL
		C = as
		D = ag
		E = aM
		F = i
		G = N
		H = O
		I = ab
		J = 2
		goto e
	}
	at = fL
	goto V
W:
	aN = 0
	fO = m.G0
	bv = fO - 16
	if 174 < uint32(at) {
		goto bH
	}
	au = at
bI:
	if au == 0 {
		ah = aN
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(fP) <= uint32(au) {
		ah = aN
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bw
	cM = bw + 20
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if fQ&1 == 0 {
		goto bJ
	}
	bx = cM
bK:
	cN = int32(uint32(au) >> 9)
	fS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(fS) <= uint32(cN) {
		aO = aN
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = *(*int32)(unsafe.Add(a, uint32(fT+cN<<2)))
	if by == 0 {
		aO = aN
		goto o
	}
	cO = by + 20
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(by+16))))
	if fU&1 == 0 {
		goto bL
	}
	cP = cO
bM:
	aO = cP + au&511<<3 + 8
o:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bv + 12
	bz = 0
	if aO == bz {
		ah = bz
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if bA == 0 {
		ah = bz
		goto g
	}
	cQ = bA + 16
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	if fW&32 == 0 {
		ah = cQ
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ah = fX
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	aP = as - i
	aQ = aL + i
	goto X
bH:
	au = int32(uint32(at) >> 4)
	goto bI
bJ:
	fR = *(*int32)(unsafe.Add(a, uint32(cM)))
	bx = fR
	goto bK
bL:
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = fV
	goto bM
Y:
	bB = 0
	fZ = m.G1
	if fZ == 2 {
		goto bN
	}
	V = aQ
	aR = aP
	bC = 16819674
	aS = h
	cR = bB
	cS = bB
bO:
	ga = m.G1
	if ga == 2 {
		goto bP
	}
	cT = bB
bQ:
	gh = m.G1
	if gh == 0 {
		goto bR
	}
	aT = cR
	l = cS
bS:
	gj = m.G1
	if gj == 0 {
		goto bT
	}
	bE = aR
	bF = aT
bU:
	gl = m.G1
	cY = 0
	if base.B2i32(gl == cY)|base.B2i32(cT == cY) != 0 {
		goto bV
	}
	bG = bF
bW:
	gp = m.G1
	if gp == 0 {
		goto bX
	}
bY:
	bH = bG
p:
	gs = m.G1
	if gs == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gC = m.G1
	if gC == 1 {
		B = aP
		C = as
		D = aQ
		E = aM
		F = i
		G = N
		H = O
		I = ab
		J = 3
		goto e
	}
	bI = cZ
	goto Z
bN:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 24
	f3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	V = f4
	aR = f5
	bC = f6
	aS = f7
	cR = f9
	cS = f8
	goto bO
b0:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = V
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = bF
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 24
	cZ = 0
	goto q
bP:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cT = gg
	goto bQ
bR:
	gi = m.G0
	cU = gi - 32
	m.G0 = cU
	aT = base.B2i32(V == 0)
	l = cU
	goto bS
bT:
	if aT == 0 {
		goto b1
	}
	cW = aT
b2:
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	gk = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(gk)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4361
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cX
	if V != 0 {
		goto b3
	}
	bD = cX
b4:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bD
	bE = l + 4
	bF = cW
	goto bU
b1:
	cV = -1
	if aR <= 0 {
		bH = cV
		goto p
	}
	cW = cV
	goto b2
b3:
	bD = aR - 1
	goto b4
bV:
	m.StepsLeft = d - 1
	gm = Fn9275(m, bE, bC, aS)
	a = m.M
	d = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto b0
	}
	bG = gm
	goto bW
bX:
	if V == 0 {
		bH = bG
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(gr)
	goto bY
bZ:
	m.G0 = l + 32
	cZ = bH
	goto q
aa:
	v = bI + i
	goto c
ac:
	bJ = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[29]))
	if c2 == bJ {
		goto b5
	}
	aU = c2
b6:
	if aU != 0 {
		goto b7
	}
b8:
	aV = aU
r:
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if gH == 1 {
		goto b9
	}
ca:
	if aV == 0 {
		goto cb
	}
	c5 = aV + 328
cc:
	gN = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gN
cd:
	bL = c6
ce:
	gP = *(*int32)(unsafe.Add(a, uint32(bL+536)))
	ak = bL
	aW = 0
	W = base.B2i32(uint32(e) < uint32(gP))
	goto ad
cf:
	gO = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	bL = gO
	goto ce
b5:
	bK = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = bK
	if bK == 0 {
		aV = bJ
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	if c3 == 0 {
		aV = bJ
		goto r
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	aU = gF
	goto b6
b7:
	gG = *(*int32)(unsafe.Add(a, _consts[39]))
	if gG == 0 {
		goto cf
	}
	goto b8
b9:
	gI = *(*int32)(unsafe.Add(a, _consts[30]))
	c4 = gI + 616
	gJ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if gJ != 0 {
		c5 = c4
		goto cc
	}
	goto ca
cb:
	gK = *(*int32)(unsafe.Add(a, _consts[30]))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+32)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+328)))
	c6 = gM
	goto cd
ae:
	if W != 0 {
		t = ak
		f = aW
		p = N
		q = O
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak+540)))
	if uint32(gR) < uint32(e) {
		t = ak
		f = aW
		p = N
		q = O
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ak+524)))
	c7 = 0
	if aX != 0 {
		goto cg
	}
	c8 = c7
ch:
	bM = aX
	s = c7
	al = c8
	X = aX + 8
	goto af
cg:
	gS = *(*int32)(unsafe.Add(a, uint32(aX)))
	c8 = gS
	goto ch
ag:
	c9 = 4
	m.StepsLeft = d - 1
	gU = Fn12548(m, e, X, al, c9, 2734)
	a = m.M
	d = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		B = y
		C = r
		D = e
		E = bM
		F = s
		G = al
		H = X
		I = W
		J = c9
		goto e
	}
	av = gU
	goto ah
ai:
	if av == 0 {
		t = av
		f = s
		p = al
		q = X
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(av)))
	if z == 0 {
		t = z
		f = s
		p = al
		q = X
		goto d
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(z+18))))
	if P == 0 {
		t = z
		f = s
		p = P
		q = X
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(e) < uint32(A) {
		t = z
		f = s
		p = P
		q = A
		goto d
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(z+16))))
	if uint32(A+P*gX) <= uint32(e) {
		t = z
		f = s
		p = P
		q = A
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(z+8)))
	gY = base.B2i32(uint64(bd) <= uint64(bd*base.I64_extend_i32_u(e-A)&281474976710655))
	if uint64(bd) <= uint64(bd*base.I64_extend_i32_u(e-A)&281474976710655) {
		t = gY
		f = s
		p = P
		q = A
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(e)))
	da = gZ & 31
	if uint32(da) <= 30 {
		goto ci
	}
cj:
	if e == 0 {
		goto s
	}
	if e&3 != 0 {
		goto s
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = g0 & 31
ck:
	switch dc {
	case 0:
		df = 16930731
		goto t
	case 1:
		goto cl
	case 2:
		goto cm
	case 3:
		goto cn
	case 4:
		goto co
	case 5:
		goto cp
	case 6:
		goto cq
	case 7:
		goto cr
	case 8:
		goto cs
	case 9:
		goto ct
	case 10:
		goto cu
	case 11:
		goto cv
	case 12:
		goto cw
	case 13:
		goto cx
	case 14:
		goto cy
	case 15:
		goto cz
	default:
	case 17:
		goto cA
	case 18:
		goto cB
	case 19:
		goto cC
	case 20:
		goto cD
	case 21:
		goto cE
	case 22:
		goto cF
	case 26:
		goto cG
	case 28:
		goto cH
	case 29:
		goto cI
	case 30:
		goto cJ
	}
	c = 16837796
b:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = e
	aY = h - -64
	bO = P
	bP = A
	goto aj
ci:
	db = int32(1) << (uint(da) % 32) & 1610612737
	if db != 0 {
		t = db
		f = s
		p = P
		q = A
		goto d
	}
	goto cj
t:
	c = df
	goto b
cK:
	g2 = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[41])))
	df = g2
	goto t
s:
	bN = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(bN) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bN)%32))&1) != 0 {
		goto cK
	}
	dc = e&1 | 20
	goto ck
cw:
	if e == 0 {
		goto cL
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dd = *(*int32)(unsafe.Add(a, uint32(g1&-2)))
	if dd != 0 {
		goto cM
	}
	de = 16938631
cN:
	c = de
	goto b
cI:
	c = 16931577
	goto b
cJ:
	c = 16937203
	goto b
cH:
	c = 16919156
	goto b
cG:
	c = 16923628
	goto b
cF:
	c = 16929445
	goto b
cE:
	c = 16926142
	goto b
cD:
	c = 16926368
	goto b
cC:
	c = 16930335
	goto b
cB:
	c = 16929966
	goto b
cA:
	c = 16926732
	goto b
cz:
	c = 16927440
	goto b
cy:
	c = 16915153
	goto b
cx:
	c = 16928200
	goto b
cv:
	c = 16931285
	goto b
cu:
	c = 16926151
	goto b
ct:
	c = 16918129
	goto b
cs:
	c = 16928168
	goto b
cr:
	c = 16914863
	goto b
cq:
	c = 16923311
	goto b
cp:
	c = 16928580
	goto b
co:
	c = 16918269
	goto b
cn:
	c = 16931208
	goto b
cm:
	c = 16919100
	goto b
cl:
	c = 16918253
	goto b
cL:
	c = 16938631
	goto b
cM:
	de = dd
	goto cN
ak:
	bQ = 0
	g4 = m.G1
	if g4 == 2 {
		goto cO
	}
	Y = y
	aZ = r
	bR = 16953371
	a0 = aY
	dg = bQ
	dh = bQ
cP:
	hf = m.G1
	if hf == 2 {
		goto cQ
	}
	di = bQ
cR:
	hm = m.G1
	if hm == 0 {
		goto cS
	}
	a1 = dg
	n = dh
cT:
	ho = m.G1
	if ho == 0 {
		goto cU
	}
	bT = aZ
	bU = a1
cV:
	hq = m.G1
	dn = 0
	if base.B2i32(hq == dn)|base.B2i32(di == dn) != 0 {
		goto cW
	}
	bV = bU
cX:
	ht = m.G1
	if ht == 0 {
		goto cY
	}
cZ:
	bW = bV
u:
	hw = m.G1
	if hw == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hG = m.G1
	if hG == 1 {
		B = y
		C = r
		D = e
		E = aY
		F = s
		G = bO
		H = bP
		I = W
		J = 5
		goto e
	}
	aw = do
	goto al
cO:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 24
	g8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	ha = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(am)+16))
	he = *(*int32)(unsafe.Add(a, uint32(am)+20))
	Y = g9
	aZ = ha
	bR = hb
	a0 = hc
	dg = he
	dh = hd
	goto cP
c1:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(an))) = Y
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = bU
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 24
	do = 0
	goto v
cQ:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	di = hl
	goto cR
cS:
	hn = m.G0
	dj = hn - 32
	m.G0 = dj
	a1 = base.B2i32(Y == 0)
	n = dj
	goto cT
cU:
	if a1 == 0 {
		goto c2
	}
	dl = a1
c3:
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	hp = 520
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(hp)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4361
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = dm
	if Y != 0 {
		goto c4
	}
	bS = dm
c5:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bS
	bT = n + 4
	bU = dl
	goto cV
c2:
	dk = -1
	if aZ <= 0 {
		bW = dk
		goto u
	}
	dl = dk
	goto c3
c4:
	bS = aZ - 1
	goto c5
cW:
	m.StepsLeft = d - 1
	hr = Fn9275(m, bT, bR, a0)
	a = m.M
	d = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto c1
	}
	bV = hr
	goto cX
cY:
	if Y == 0 {
		bW = bV
		goto u
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(hv)
	goto cZ
c0:
	m.G0 = n + 32
	do = bW
	goto v
am:
	hI = base.B2i32(uint32(r) <= uint32(aw))
	if uint32(r) <= uint32(aw) {
		v = aw
		goto c
	}
	dp = hI
	goto an
ao:
	a2 = 0
	hK = m.G1
	if hK == 2 {
		goto c6
	}
	u = e
	dq = a2
	dr = a2
	ds = a2
c7:
	hT = m.G1
	if hT == 2 {
		goto c8
	}
	dt = a2
c9:
	h0 = m.G1
	if h0 == 0 {
		goto da
	}
	a4 = dq
	ax = dr
	Z = ds
db:
	h2 = m.G1
	if h2 == 0 {
		goto dc
	}
	ao = a4
dd:
	h3 = m.G1
	if h3 == 0 {
		goto de
	}
df:
	h4 = m.G1
	dw = 0
	if base.B2i32(h4 == dw)|base.B2i32(dt == dw) != 0 {
		goto dg
	}
dh:
	h6 = m.G1
	if h6 == 0 {
		goto di
	}
dj:
	h7 = m.G1
	if h7 == 0 {
		goto dk
	}
dl:
	id = m.G1
	if id == 0 {
		goto dm
	}
	dx = ao
dn:
	bZ = dx
do:
	ih = m.G1
	if ih == 0 {
		goto dp
	}
	ay = bZ
h:
	ij = m.G1
	if ij != 0 {
		goto dq
	}
	dy = 1
dr:
	Q = dy
f:
	ik = m.G1
	if ik == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iu = m.G1
	if iu == 1 {
		B = y
		C = r
		D = e
		E = t
		F = f
		G = p
		H = q
		I = W
		J = 6
		goto e
	}
	a6 = dz
	goto ap
c6:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(a3)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	u = hP
	dq = hQ
	dr = hS
	ds = hR
	goto c7
dt:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = u
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ax
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 16
	dz = 0
	goto w
c8:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dt = hZ
	goto c9
da:
	h1 = m.G0
	du = h1 - 16
	m.G0 = du
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = base.B2i32(dv == 0)
	ax = dv
	Z = du
	goto db
dc:
	if a4 != 0 {
		ay = a4
		goto h
	}
	ao = ax & 31
	goto dd
de:
	switch ao {
	case 0, 26, 28, 29, 30:
		ay = ao
		goto h
	case 1:
		goto dl
	case 2:
		goto dj
	default:
		bZ = ao
		goto do
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Z))) = 27
	goto df
dg:
	m.StepsLeft = d - 1
	Fn4989(m, 16781800, Z)
	a = m.M
	d = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto dt
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	bX = 1
	h8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if h8 == u {
		Q = bX
		goto f
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if h9 == 0 {
		ay = bX
		goto h
	}
	if ax&8223 != 8194 {
		goto du
	}
	ia = *(*int32)(unsafe.Add(a, uint32(u+68)))
	ib = *(*int32)(unsafe.Add(a, _consts[45]))
	if ia == ib {
		Q = bX
		goto f
	}
	m.StepsLeft = d - 1
	ic = Fn4306(m, u)
	a = m.M
	d = m.StepsLeft
	Q = ic
	goto f
du:
	Q = 0
	goto f
dm:
	bY = 1
	ie = *(*int32)(unsafe.Add(a, _consts[46]))
	if ie == u {
		Q = bY
		goto f
	}
	ig = *(*int32)(unsafe.Add(a, _consts[45]))
	if ig == u {
		Q = bY
		goto f
	}
	dx = bY
	goto dn
dp:
	ii = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ii == 0 {
		ay = bZ
		goto h
	}
	Q = 0
	goto f
dq:
	dy = ay
	goto dr
ds:
	m.G0 = Z + 16
	dz = Q
	goto w
aq:
	if a6 != 0 {
		v = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b0 == 0 {
		goto dv
	}
	if b0&-3 == 0 {
		v = f
		goto c
	}
	a7 = b0
	goto ar
dv:
	if uint32(r) <= uint32(f+20) {
		v = f
		goto c
	}
	b1 = y + f
	jV = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b1)+13)) = jV
	jW = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = jW
	jX = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b1))) = jX
	v = f
	goto c
as:
	b2 = 0
	ix = m.G1
	if ix == 2 {
		goto dw
	}
	a8 = a7
	dA = b2
	dB = b2
dx:
	iF = m.G1
	if iF == 2 {
		goto dy
	}
	dC = b2
dz:
	iM = m.G1
	if iM == 0 {
		goto dA
	}
	b5 = dA
	b6 = dB
dB:
	iO = m.G1
	dD = 0
	if base.B2i32(iO == dD)|base.B2i32(dC == dD) != 0 {
		goto dC
	}
	dE = a8
dD:
	iR = m.G1
	if iR == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	i1 = m.G1
	if i1 == 1 {
		B = y
		C = r
		D = a7
		E = a6
		F = f
		G = p
		H = q
		I = W
		J = 7
		goto e
	}
	ap = dF
	goto at
dw:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(b3)))
	iD = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	a8 = iC
	dA = iE
	dB = iD
	goto dx
dF:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = 0
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = a8
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b5
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	dF = 0
	goto x
dy:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	dC = iL
	goto dz
dA:
	iN = m.G0
	b4 = iN - 16
	m.G0 = b4
	b5 = b4 + 15
	b6 = b4
	goto dB
dC:
	m.StepsLeft = d - 1
	iP = Fn10456(m, a8, b5)
	a = m.M
	d = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dF
	}
	dE = iP
	goto dD
dE:
	m.G0 = b6 + 16
	dF = dE
	goto x
au:
	if ap == 2 {
		v = f
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	b9 = 0
	i3 = base.B2i32(b9 < b8)
	if b9 < b8 {
		goto dG
	}
	ca = b9
dH:
	cb = ap + 16
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if i4&32 != 0 {
		goto dI
	}
	dG = cb
dJ:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dG
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ca
	a9 = y + f
	cc = r - f
	cd = h + 48
	dH = cb
	dI = ca
	dJ = i3
	goto av
dG:
	ca = b8
	goto dH
dI:
	i5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	dG = i5
	goto dJ
aw:
	ce = 0
	i7 = m.G1
	if i7 == 2 {
		goto dK
	}
	aa = a9
	ba = cc
	cf = 16988169
	bb = cd
	dK = ce
	dL = ce
dL:
	ji = m.G1
	if ji == 2 {
		goto dM
	}
	dM = ce
dN:
	jp = m.G1
	if jp == 0 {
		goto dO
	}
	bc = dK
	o = dL
dP:
	jr = m.G1
	if jr == 0 {
		goto dQ
	}
	ch = ba
	ci = bc
dR:
	jt = m.G1
	dR = 0
	if base.B2i32(jt == dR)|base.B2i32(dM == dR) != 0 {
		goto dS
	}
	cj = ci
dT:
	jw = m.G1
	if jw == 0 {
		goto dU
	}
dV:
	ck = cj
y:
	jz = m.G1
	if jz == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jJ = m.G1
	if jJ == 1 {
		B = a9
		C = cc
		D = cd
		E = dH
		F = f
		G = dI
		H = q
		I = dJ
		J = 8
		goto e
	}
	dT = dS
	goto ax
dK:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 24
	jb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(aq)))
	jd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	je = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	aa = jc
	ba = jd
	cf = je
	bb = jf
	dK = jh
	dL = jg
	goto dL
dX:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aa
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ci
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 24
	dS = 0
	goto z
dM:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	dM = jo
	goto dN
dO:
	jq = m.G0
	dN = jq - 32
	m.G0 = dN
	bc = base.B2i32(aa == 0)
	o = dN
	goto dP
dQ:
	if bc == 0 {
		goto dY
	}
	dP = bc
dZ:
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	js = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(js)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4361
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dQ
	if aa != 0 {
		goto d0
	}
	cg = dQ
d1:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cg
	ch = o + 4
	ci = dP
	goto dR
dY:
	dO = -1
	if ba <= 0 {
		ck = dO
		goto y
	}
	dP = dO
	goto dZ
d0:
	cg = ba - 1
	goto d1
dS:
	m.StepsLeft = d - 1
	ju = Fn9275(m, ch, cf, bb)
	a = m.M
	d = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		goto dX
	}
	cj = ju
	goto dT
dU:
	if aa == 0 {
		ck = cj
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(jx))) = uint8(jy)
	goto dV
dW:
	m.G0 = o + 32
	dS = ck
	goto z
ay:
	dU = f
	goto az
aA:
	m.G0 = h + 80
	m.StepsLeft = d
	return v
}
func Fn5733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, bp, d, aS int32
	var aT, aL, J, ah, K, bq, br, bs, bt, bu, bv, bw, e, bx, by, aU int32
	var x, ai, c, bz, aV, aW, bA, aj, y, bB, bC, V, bD, aX, bE, bF int32
	var L, bG, bH, bI, ak, al, bJ, aY, bK, bL, W, o, z, p, bM, bN int32
	var am, bO, an, aZ, ao, aM, bP, bQ, aN, aO, bR, a0, A, ap, bS, a1 int32
	var a2, bT, aq, B, bU, bV, X, bW, bX, bY, N, bZ, b0, b1, ar, as int32
	var b2, b3, b4, at, q, O, r, b5, a3, C, au, b6, a4, a5, b7, av int32
	var D, b8, b9, Y, ca, cb, cc, P, cd, ce, cf, aw, ax, cg, ch, ci int32
	var ay, s, Q, t, cj, a6, E, az, ck, a7, a8, cl, aA, F, cm, cn int32
	var Z, co, cp, cq, R, cr, cs, ct, aB, aC, cu, cv, cw, aD, u, S int32
	var v, cx, a9, G, aE, cy, ba, bb, cz, aF, H, cA, cB, aa, cC, cD int32
	var cE, T, cF, cG, cH, aG, aH, cI, cJ, cK, aI, ab, ac, ad, cL, bc int32
	var U, aP, cM, bd, cN, aJ, ae, cO, cP, aK, cQ, cR, cS, af, cT, cU int32
	var cV, aQ, aR, cW, cX, cY, f, g, h, i, j, k, l, n, cZ, c0 int32
	var c1, c2, c3, c4, I, c5, c6, c7 int32
	ag = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	d = l0
	aS = l1
	aT = l2
	aL = l3
	J = ag
	ah = ag
	K = ag
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	e = ag
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	x = aS
	ai = aT
	c = aL
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	aj = ai
	y = ah
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	V = aj
r:
	bD = m.G1
	aX = 0
	if base.B2i32(bD == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF == 0 {
		W = V
		o = J
		z = y
		p = K
		goto b
	}
	L = V
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	ak = J
	al = K
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
A:
	W = L
	o = ak
	z = y
	p = al
b:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	am = x
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	ao = am
	aM = W
E:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	aN = ao
	aO = aM
h:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	A = aN
	ap = aO
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	aq = ap
	B = z
K:
	bU = m.G1
	if bU == 0 {
		goto L
	}
	X = aq
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		at = X
		q = o
		O = B
		r = p
		goto c
	}
	N = X
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	ar = o
	as = p
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	at = N
	q = ar
	O = B
	r = as
c:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	C = A
	au = at
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	av = au
	D = O
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	Y = av
ab:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	cc = m.G1
	if cc == 0 {
		ay = Y
		s = q
		Q = D
		t = r
		goto d
	}
	P = Y
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	aw = q
	ax = r
ag:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
ak:
	ay = P
	s = aw
	Q = D
	t = ax
d:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	E = C
	az = ay
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	aA = az
	F = Q
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	Z = aA
aq:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
as:
	cq = m.G1
	if cq == 0 {
		aD = Z
		u = s
		S = F
		v = t
		goto e
	}
	R = Z
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	aB = s
	aC = t
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
az:
	aD = R
	u = aB
	S = F
	v = aC
e:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	G = E
	aE = aD
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	aF = aE
	H = S
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aa = aF
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		aI = aa
		ab = u
		ac = H
		ad = v
		goto f
	}
	T = aa
aI:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	aG = u
	aH = v
aK:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
aO:
	aI = T
	ab = aG
	ac = H
	ad = aH
f:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
	U = d
	aP = G
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
	aJ = aP
	ae = aI
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	aK = aJ
aU:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 11) != 0 {
		goto aV
	}
aW:
	cS = m.G1
	if cS == 0 {
		goto aX
	}
	af = aK
aY:
	cT = m.G1
	if cT == 0 {
		goto aZ
	}
	aQ = c
	aR = ac
a0:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
a2:
	cY = m.G1
	if cY == 0 {
		goto a3
	}
g:
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d = bj
	aS = bk
	aT = bl
	aL = bm
	J = bp
	ah = bn
	K = bo
	goto j
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = n
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 28
	m.StepsLeft = b
	return
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	e = bw
	goto l
m:
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = aU
	ai = base.B2i32(aU == 0)
	c = by
	goto n
o:
	if ai != 0 {
		W = ai
		o = J
		z = ah
		p = K
		goto b
	}
	aV = x & 3
	if aV != 0 {
		W = aV
		o = J
		z = ah
		p = K
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	aj = bA
	y = aW
	goto p
q:
	if aj != 0 {
		L = aj
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bC
	goto r
s:
	m.StepsLeft = b - 1
	Fn5586(m, V, x)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = d
		g = x
		h = V
		i = c
		j = J
		k = y
		l = K
		n = 0
		goto a
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = bI
	al = bH
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, x, ak)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bK = m.G1
	if bK == aY {
		f = d
		g = x
		h = L
		i = c
		j = ak
		k = y
		l = al
		n = aY
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	goto A
B:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	am = base.B2i32(bN&12 != 4)
	goto C
D:
	if am != 0 {
		aN = am
		aO = W
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = base.B2i32(an == 0)
	if an == 0 {
		aN = an
		aO = aZ
		goto h
	}
	ao = an
	aM = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn9907(m, ao, 2767, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = d
		g = ao
		h = aM
		i = c
		j = o
		k = z
		l = p
		n = 2
		goto a
	}
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	A = a0
	ap = base.B2i32(a0 == 0)
	goto I
J:
	if ap != 0 {
		at = ap
		q = o
		O = z
		r = p
		goto c
	}
	a1 = A & 3
	if a1 != 0 {
		at = a1
		q = o
		O = z
		r = p
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	aq = bT
	B = a2
	goto K
L:
	if aq != 0 {
		N = aq
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	X = bV
	goto M
N:
	m.StepsLeft = b - 1
	Fn5586(m, X, A)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = d
		g = A
		h = X
		i = c
		j = o
		k = B
		l = p
		n = 3
		goto a
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = b1
	as = b0
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, A, ar)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = d
		g = A
		h = N
		i = c
		j = ar
		k = B
		l = as
		n = 4
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	goto V
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	C = a3
	au = base.B2i32(a3 == 0)
	goto X
Y:
	if au != 0 {
		ay = au
		s = q
		Q = O
		t = r
		goto d
	}
	a4 = C & 3
	if a4 != 0 {
		ay = a4
		s = q
		Q = O
		t = r
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	av = b7
	D = a5
	goto Z
aa:
	if av != 0 {
		P = av
		goto ae
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b9
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5586(m, Y, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		f = d
		g = C
		h = Y
		i = c
		j = q
		k = D
		l = r
		n = 5
		goto a
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = cf
	ax = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, C, aw)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = d
		g = C
		h = P
		i = c
		j = aw
		k = D
		l = ax
		n = 6
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	E = a6
	az = base.B2i32(a6 == 0)
	goto am
an:
	if az != 0 {
		aD = az
		u = s
		S = Q
		v = t
		goto e
	}
	a7 = E & 3
	if a7 != 0 {
		aD = a7
		u = s
		S = Q
		v = t
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	aA = cl
	F = a8
	goto ao
ap:
	if aA != 0 {
		R = aA
		goto at
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = cn
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5586(m, Z, E)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = d
		g = E
		h = Z
		i = c
		j = s
		k = F
		l = t
		n = 7
		goto a
	}
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = ct
	aC = cs
	goto av
aw:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, E, aB)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = d
		g = E
		h = R
		i = c
		j = aB
		k = F
		l = aC
		n = 8
		goto a
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	goto az
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	G = a9
	aE = base.B2i32(a9 == 0)
	goto aB
aC:
	if aE != 0 {
		aI = aE
		ab = u
		ac = S
		ad = v
		goto f
	}
	ba = G & 3
	if ba != 0 {
		aI = ba
		ab = u
		ac = S
		ad = v
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	aF = cz
	H = bb
	goto aD
aE:
	if aF != 0 {
		T = aF
		goto aI
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5586(m, aa, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = d
		g = G
		h = aa
		i = c
		j = u
		k = H
		l = v
		n = 9
		goto a
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = cH
	aH = cG
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, G, aG)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = d
		g = G
		h = T
		i = c
		j = aG
		k = H
		l = aH
		n = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = T
	goto aO
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(d+40)))
	U = bc
	aP = base.B2i32(bc == 0)
	goto aQ
aR:
	if aP != 0 {
		goto g
	}
	if U&3 != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	aJ = cN
	ae = bd
	goto aS
aT:
	if aJ != 0 {
		af = aJ
		goto aY
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = cP
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5586(m, aK, U)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = U
		g = aK
		h = ae
		i = c
		j = ab
		k = ac
		l = ad
		n = 11
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b
	return
aZ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(af+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	aQ = cV
	aR = cU
	goto a0
a1:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32, int32))(m, U, aQ)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = U
		g = af
		h = ae
		i = aQ
		j = ab
		k = aR
		l = ad
		n = 12
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto g
}
func Fn5948(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, dz, dA, dB, dC, dD, v, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, bx, N, Y, aO, O, u, q, by, aP, r, dO, dP, dQ, dR, dS int32
	var dT, dU, e, dV, bz, bA, aQ, P, dW, bB, aR, dX, dY, dZ, d0, d1 int32
	var bC, d2, d3, aS, bD, d4, aT, d5, d6, d7, d8, d9, ea, eb, ec, bE int32
	var ed, ee, aU, ef, bF, eg, eh, aV, ei, ej, ek, el, em, en, bG, eo int32
	var ep, eq, bH, er, d, es, et, Z, aa, eu, ab, ev, Q, ew, ex, ey int32
	var ez, eA, ac, eB, eC, eD, eE, ad, bI, bJ, bK, eF, eG, eH, eI, eJ int32
	var eK, eL, bL, eM, eN, aW, bM, bN, bO, bP, bQ, eO, ae, eP, bR, af int32
	var bS, ag, eQ, bT, eR, bU, bV, bW, bX, bY, eS, aX, aY, eT, bZ, aZ int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, ah, e2, e3, e4, b0, e5, b1, e6 int32
	var a0, e7, b2, b3, a1, b4, b5, b6, b7, b8, b9, ca, G, a2, a3, R int32
	var a4, e8, cb, e9, fa, fb, fc, fd, cc, fe, ff, ai, cd, fg, fh, fi int32
	var fj, fk, fl, fm, ce, fn, fo, a5, fp, cf, fq, fr, cg, fs, ft, fu int32
	var fv, fw, fx, fy, ch, fz, fA, fB, ci, fC, c, fD, cj, a6, aj, fE int32
	var ck, cl, x, cm, z, fF, cn, co, fG, a7, D, ak, fH, al, fI, a8 int32
	var fJ, fK, fL, fM, fN, am, fO, fP, fQ, fR, an, a9, cp, cq, fS, fT int32
	var fU, fV, fW, fX, fY, cr, fZ, f0, f1, ba, bb, f2, cs, f3, f4, ct int32
	var f5, f6, f7, f8, f9, ga, gb, ao, gc, gd, ge, cu, gf, ap, gg, gh int32
	var gi, aq, gj, ar, gk, as, gl, gm, gn, gp, gq, at, gr, gs, gt, gu int32
	var au, bc, bd, be, gv, gw, gx, gy, gz, gA, gB, bf, gC, gD, av, gE int32
	var cv, cw, gF, gG, S, gH, gI, gJ, gK, bg, bh, bi, gL, gM, cx, gN int32
	var cy, gO, cz, cA, cB, cC, cD, gP, gQ, gR, gS, gT, gU, aw, gV, gW int32
	var gX, cE, gY, ax, gZ, g0, g1, cF, bj, bk, g2, bl, cG, cH, cI, cJ int32
	var cK, T, bm, g3, g4, A, g5, cL, g6, g7, bn, g8, cM, g9, cN, ay int32
	var bo, ha, U, cO, hb, hc, az, bp, bq, hd, he, hf, cP, br, cQ, hg int32
	var cR, cS, cT, cU, y, cV, hh, hi, cW, aA, V, hj, aB, hk, hl, hm int32
	var hn, ho, H, hp, hq, hr, hs, ht, hu, I, aC, aD, cX, cY, cZ, hv int32
	var hw, hx, hy, hz, hA, hB, bs, hC, hD, aE, c0, c1, hE, hF, hG, aF int32
	var W, bt, hH, c2, c3, hI, hJ, B, hK, hL, c4, J, bu, aG, bv, hM int32
	var c5, c6, c7, c8, hN, c9, da, db, dc, dd, hO, de, hP, hQ, df, dg int32
	var dh, di, dj, hR, hS, hT, hU, hV, hW, K, hX, hY, hZ, dk, h0, s int32
	var h1, aH, h2, h3, dl, aI, aJ, h4, h5, h6, dm, h7, h8, dn, do, dp int32
	var dq, h9, dr, E, ds, L, dt, F, C, du, ia, aK, ib, ic, id, dv int32
	var dw, ie, aL, bw, ig, ih, ii, X, ij, ik, il, dx, im, aM, in, io int32
	var ip, aN, iq, ir, is, dy, it, f, g, h, i, j, k, l, n, o int32
	var p, iu, iv, iw, ix, iy, iz, w, iA, iB, iC int32
	t = 0
	dz = m.G1
	if dz == 2 {
		goto r
	}
	bx = t
	N = t
	Y = t
	aO = t
	O = t
	u = t
	q = t
	by = t
	aP = t
	r = t
s:
	dO = m.G1
	if dO == 2 {
		goto t
	}
	e = t
u:
	dV = m.G1
	if dV == 0 {
		goto v
	}
	aQ = bx
	P = by
w:
	dW = m.G1
	bB = 0
	if base.B2i32(dW == bB)|base.B2i32(e == bB) != 0 {
		goto x
	}
	d = aP
y:
	es = m.G1
	if es == 0 {
		goto z
	}
	Z = aQ
	aa = aO
A:
	eu = m.G1
	if eu == 0 {
		goto B
	}
	ab = Z
C:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
E:
	b1 = ab
F:
	e6 = m.G1
	if e6 == 0 {
		goto G
	}
	G = b1
	a2 = N
	a3 = Y
	R = aa
	a4 = O
H:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	c = a4
J:
	fD = m.G1
	if fD == 0 {
		goto K
	}
	a6 = a2
	aj = a3
L:
	fE = m.G1
	if fE == 0 {
		goto M
	}
	ck = R
N:
	cl = G
	x = a6
	cm = aj
	z = ck
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = m.G1
	if fF == 0 {
		goto P
	}
	D = cl
	ak = cm
Q:
	fH = m.G1
	if fH == 0 {
		goto R
	}
	al = ak
S:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	ap = al
U:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	aq = ap
W:
	gj = m.G1
	if gj != 0 {
		goto X
	}
	ar = D + 1
Y:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	ax = ar
aa:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	cF = ax
ac:
	bj = cF
	bk = aq
ad:
	g2 = m.G1
	if g2 == 0 {
		goto ae
	}
	cH = x
	cI = z
af:
	cJ = bj
	cK = cH
	T = bk
	bm = cI
ag:
	g3 = m.G1
	if g3 == 0 {
		goto ah
	}
	ay = cJ
	bo = cK
ai:
	ha = m.G1
	if ha == 0 {
		goto aj
	}
	az = ay
	bp = bo
	bq = bm
ak:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
am:
	hf = m.G1
	if hf == 0 {
		goto an
	}
	cP = az
	br = bp
	cQ = bq
ao:
	hg = m.G1
	if hg == 0 {
		goto ap
	}
	cS = cP
	cT = br
aq:
	cU = cS
	y = cT
	cV = cQ
ar:
	hh = m.G1
	if hh == 0 {
		goto as
	}
	aA = cU
	V = cV
at:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	s = u
av:
	h1 = m.G1
	if h1 == 0 {
		goto aw
	}
	aH = aA
ax:
	h2 = m.G1
	if h2 == 0 {
		goto ay
	}
	aI = aH
	aJ = T
az:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	dm = aI
aB:
	h7 = m.G1
	if h7 == 0 {
		goto aC
	}
	do = dm
aD:
	dp = do
	dq = aJ
aE:
	h9 = m.G1
	if h9 == 0 {
		goto aF
	}
	dr = y
	E = dq
	ds = V
	L = r
aG:
	dt = dp
	F = dr
	C = ds
	du = q
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia == 0 {
		goto aI
	}
	aL = dt
	bw = du
aJ:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 10) != 0 {
		goto aK
	}
	X = bw
aL:
	ij = m.G1
	if ij == 0 {
		goto aM
	}
	aM = aL
aN:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 11) != 0 {
		goto aO
	}
	aN = aM
aP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
	dy = aN
aR:
	it = m.G1
	if it == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 40
	dD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bx = dE
	N = dN
	Y = dM
	aO = dF
	O = dG
	u = dH
	q = dI
	by = dJ
	aP = dK
	r = dL
	goto s
a:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = p
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 40
	m.StepsLeft = b
	return 0
t:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	e = dU
	goto u
v:
	bz = m.G0
	bA = bz - 16
	m.G0 = bA
	aQ = bz
	P = bA
	goto w
x:
	aR = 0
	dX = m.G1
	if dX == 2 {
		goto aT
	}
	aS = aR
	bD = aR
aU:
	d4 = m.G1
	if d4 != 0 {
		goto aV
	}
	aT = 0
aW:
	d5 = m.G1
	d6 = m.G1
	if d6 == 2 {
		goto aX
	}
	bE = aR
aY:
	if base.B2i32(d5 == 0)|base.B2i32(bE == 0) != 0 {
		goto aZ
	}
	aU = aS
a0:
	ef = m.G1
	if ef == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	er = m.G1
	if er == 1 {
		f = aQ
		g = N
		h = Y
		i = aO
		j = O
		k = u
		l = q
		n = aP
		o = r
		p = 0
		goto a
	}
	d = bH
	goto y
aT:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aS = d3
	bD = d2
	goto aU
a2:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aT
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aS
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	bH = 0
	goto c
aV:
	aT = bD
	goto aW
aX:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bE = ec
	goto aY
aZ:
	m.StepsLeft = b - 1
	ed = Fn4538(m)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto a2
	}
	aU = ed
	goto a0
a1:
	if aU < 0 {
		aV = aT
		goto d
	}
	bF = aU & 16777215
	eg = *(*int32)(unsafe.Add(a, _consts[32]))
	if eg <= bF {
		aV = 0
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bF<<4)+uint32(_consts[33])))
	aV = eh
d:
	bH = aV
	goto c
z:
	et = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = et
	aa = 0
	goto A
B:
	if Z != 0 {
		b1 = Z
		goto F
	}
	ab = P + 12
	goto C
D:
	Q = 0
	ew = m.G1
	if ew == 2 {
		goto a3
	}
	ad = ab
	bI = Q
	bJ = Q
	bK = Q
a4:
	eF = m.G1
	if eF == 2 {
		goto a5
	}
	bL = Q
a6:
	eM = m.G1
	if eM == 0 {
		goto a7
	}
	bR = Q
	af = bI
	bS = bJ
	ag = bK
a8:
	eQ = m.G1
	if eQ == 0 {
		goto a9
	}
	aY = bS
ba:
	eT = m.G1
	bZ = 0
	if base.B2i32(eT == bZ)|base.B2i32(bL == bZ) != 0 {
		goto bb
	}
e:
	eV = m.G1
	if eV == 0 {
		goto bc
	}
f:
	b0 = 1
	e5 = m.G1
	if e5 == b0 {
		f = ab
		g = N
		h = Y
		i = aa
		j = O
		k = u
		l = q
		n = d
		o = r
		p = b0
		goto a
	}
	goto E
a3:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ac)))
	eC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = eB
	bI = eE
	bJ = eC
	bK = eD
	goto a4
bd:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aZ
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	goto f
a5:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bL = eL
	goto a6
a7:
	eN = m.G0
	aW = eN - 16
	m.G0 = aW
	bM = *(*int32)(unsafe.Add(a, _consts[30]))
	bN = *(*int32)(unsafe.Add(a, _consts[29]))
	if bN != 0 {
		ae = bN
		goto g
	}
	m.StepsLeft = b - 1
	bO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bO
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if bQ == bP {
		ae = bP
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	ae = eO
g:
	eP = *(*int32)(unsafe.Add(a, uint32(bM+44)))
	bR = base.B2i32(ae != eP)
	af = aW
	bS = ae
	ag = bM
	goto a8
a9:
	if bR == 0 {
		goto be
	}
	bV = *(*int32)(unsafe.Add(a, _consts[29]))
	if bV != 0 {
		aX = bV
		goto h
	}
	m.StepsLeft = b - 1
	bW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bW
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	if bY == bX {
		aX = bX
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	aX = eS
h:
	aY = aX
	goto ba
be:
	bT = ag + 48
	eR = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = eR + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	goto e
bb:
	aZ = 0
	m.StepsLeft = b - 1
	Fn11339(m, aY, ag, aZ, aZ, ad)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bd
	}
	goto e
bc:
	m.G0 = af + 16
	goto f
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
	e7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b2 = 0
	b3 = base.B2i32(e7 == b2)
	if b3 == b2 {
		goto bf
	}
	b8 = N
	b9 = aa
	ca = O
bg:
	G = a0
	a2 = b8
	a3 = b3
	R = b9
	a4 = ca
	goto H
bf:
	a1 = a0 + 4
	b4 = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = b4 + 2
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b7 = a1 + 4
	if b6 != 0 {
		a1 = b7
		b4 = b5
		goto bh
	}
	b8 = b7
	b9 = b5
	ca = b6
	goto bg
I:
	cb = 0
	e9 = m.G1
	if e9 == 2 {
		goto bi
	}
	ai = R
	cd = cb
bj:
	fg = m.G1
	if fg == 2 {
		goto bk
	}
	ce = cb
bl:
	fn = m.G1
	if fn == 0 {
		goto bm
	}
	a5 = cd
bn:
	fp = m.G1
	cf = 0
	if base.B2i32(fp == cf)|base.B2i32(ce == cf) != 0 {
		goto bo
	}
	cg = ai
bp:
	fs = m.G1
	if fs == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fC = m.G1
	if fC == 1 {
		f = G
		g = a2
		h = a3
		i = R
		j = a4
		k = u
		l = q
		n = d
		o = r
		p = 2
		goto a
	}
	c = ci
	goto J
bi:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(cc)))
	ff = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ai = fe
	cd = ff
	goto bj
br:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ai
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = a5
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 8
	ci = 0
	goto i
bk:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	ce = fm
	goto bl
bm:
	fo = *(*int32)(unsafe.Add(a, _consts[23]))
	a5 = fo
	goto bn
bo:
	m.StepsLeft = b - 1
	fq = Fn3887(m, a5, ai)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto br
	}
	cg = fq
	goto bp
bq:
	ci = cg
	goto i
K:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	a6 = cj
	aj = base.B2i32(cj == 0)
	goto L
M:
	if aj != 0 {
		cJ = G
		cK = a6
		T = aj
		bm = R
		goto ag
	}
	ck = G + 4
	goto N
P:
	cn = 61
	m.StepsLeft = b - 1
	co = Fn12568(m, x, cn)
	a = m.M
	b = m.StepsLeft
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fG == cn {
		goto bs
	}
	a7 = 0
bt:
	D = a7
	ak = base.B2i32(a7 == 0)
	goto Q
bs:
	a7 = co
	goto bt
R:
	if ak != 0 {
		bj = D
		bk = ak
		goto ad
	}
	al = D - x
	goto S
T:
	a8 = 0
	fJ = m.G1
	if fJ == 2 {
		goto bu
	}
	an = x
	a9 = al
	cp = a8
	cq = a8
bv:
	fS = m.G1
	if fS == 2 {
		goto bw
	}
	cr = a8
bx:
	fZ = m.G1
	if fZ == 0 {
		goto by
	}
	ba = cp
	bb = cq
bz:
	f2 = m.G1
	cs = 0
	if base.B2i32(f2 == cs)|base.B2i32(cr == cs) != 0 {
		goto bA
	}
	ct = an
bB:
	f5 = m.G1
	if f5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gf = m.G1
	if gf == 1 {
		f = D
		g = x
		h = al
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 3
		goto a
	}
	ap = cu
	goto U
bu:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(am)))
	fP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = fO
	a9 = fP
	cp = fR
	cq = fQ
	goto bv
bD:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 16
	cu = 0
	goto j
bw:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cr = fY
	goto bx
by:
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	f1 = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	ba = f0
	bb = f1
	goto bz
bA:
	m.StepsLeft = b - 1
	f3 = Fn9388(m, ba, an, a9, bb)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bD
	}
	ct = f3
	goto bB
bC:
	cu = ct
	goto j
V:
	m.StepsLeft = b - 1
	gh = Fn3907(m, c, ap)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		f = D
		g = x
		h = ap
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 4
		goto a
	}
	aq = gh
	goto W
X:
	ar = D
	goto Y
Z:
	as = 0
	gl = m.G1
	if gl == 2 {
		goto bE
	}
	au = ar
	bc = as
	bd = as
	be = as
bF:
	gv = m.G1
	if gv == 2 {
		goto bG
	}
	bf = as
bH:
	gC = m.G1
	if gC == 0 {
		goto bI
	}
	av = au
bJ:
	gE = m.G1
	cv = 0
	if base.B2i32(gE == cv)|base.B2i32(bf == cv) != 0 {
		goto bK
	}
bL:
	gG = m.G1
	if gG == 0 {
		goto bM
	}
	S = av
bN:
	gH = m.G1
	if gH == 0 {
		goto bO
	}
	bg = bc
	bh = bd
	bi = be
bP:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(bf == 1) != 0 {
		goto bQ
	}
	cy = S
bR:
	gO = m.G1
	if gO == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gY = m.G1
	if gY == 1 {
		f = ar
		g = x
		h = aq
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 5
		goto a
	}
	ax = cE
	goto aa
bE:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(at)))
	gs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = gr
	bc = gu
	bd = gs
	be = gt
	goto bF
l:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cD
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cA
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	cE = 0
	goto k
bG:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	bf = gB
	goto bH
bI:
	if au != 0 {
		S = au
		goto bN
	}
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	av = gD
	goto bJ
bK:
	cw = 0
	m.StepsLeft = b - 1
	Fn4959(m, av, 16846072, cw)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cz = av
		cA = bc
		cB = bd
		cC = be
		cD = cw
		goto l
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	gJ = Fn12576(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gK = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	bg = gJ
	bh = gK
	bi = gI
	goto bP
bQ:
	m.StepsLeft = b - 1
	gM = Fn9388(m, bi, S, bg, bh)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gN = m.G1
	if gN == cx {
		cz = S
		cA = bg
		cB = bh
		cC = bi
		cD = cx
		goto l
	}
	cy = gM
	goto bR
bS:
	cE = cy
	goto k
ab:
	m.StepsLeft = b - 1
	g0 = Fn3907(m, c, ax)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		f = ax
		g = x
		h = aq
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 6
		goto a
	}
	cF = g0
	goto ac
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	cG = z + 4
	if bl != 0 {
		cl = bj
		x = bl
		cm = bk
		z = cG
		goto O
	}
	cH = bl
	cI = cG
	goto af
ah:
	g4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g4 == 0 {
		goto bT
	}
bU:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = cN & 8192
	bo = cN
	goto ai
bT:
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	g5 = *(*int32)(unsafe.Add(a, uint32(A+184)))
	cL = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if g5 != cL {
		goto m
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(A+188)))
	g7 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if g6 != g7 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9966(m, A, cL)
	a = m.M
	b = m.StepsLeft
m:
	bn = A + 48
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	cM = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cM
	*(*int32)(unsafe.Add(a, uint32(P+12))) = cM
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if g9 == 0 {
		goto bV
	}
bW:
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(A+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, A+40)
	a = m.M
	b = m.StepsLeft
	goto bW
aj:
	if ay != 0 {
		cP = ay
		br = bo
		cQ = bm
		goto ao
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cO = base.I32_div_s(U, int32(2))
	hb = base.B2i32(-2 < U)
	if -2 < U {
		cU = hb
		y = cO
		cV = U
		goto ar
	}
	hc = *(*int32)(unsafe.Add(a, _consts[1]))
	az = hc
	bp = cO
	bq = U
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4959(m, az, 16967241, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		f = az
		g = bp
		h = T
		i = bq
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cR = int32(uint32(br) >> 16)
	cS = cR
	cT = cR & 63
	goto aq
as:
	hi = *(*int32)(unsafe.Add(a, _consts[51]))
	if 4 < uint32(y) {
		goto n
	}
	if uint32(y) <= 2 {
		goto n
	}
	cW = y<<3 + 20
bX:
	aA = cW
	V = hi
	goto at
n:
	cW = 40
	goto bX
au:
	aB = 0
	hk = m.G1
	if hk == 2 {
		goto bY
	}
	I = V
	aC = 8
	aD = aA
	cX = aB
	cY = aB
	cZ = aB
bZ:
	hv = m.G1
	if hv == 2 {
		goto b0
	}
	bs = aB
b1:
	hC = m.G1
	if hC == 0 {
		goto b2
	}
	aF = cX
	W = cY
	bt = cZ
b3:
	hH = m.G1
	c2 = 0
	if base.B2i32(hH == c2)|base.B2i32(bs == c2) != 0 {
		goto b4
	}
	B = aD
b5:
	hK = m.G1
	hL = m.G1
	if hL != 0 {
		goto b6
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if B&3 != 0 {
		bu = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if J&31 != 26 {
		bu = J
		goto b
	}
	if J&127002 == 53274 {
		bu = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J & -131078
	c6 = J
	c7 = c4
	c8 = W
b7:
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	c9 = c6
	da = c7
	db = c8
	dc = base.B2i32(hN&64 == 0)
b8:
	if dc != 0 {
		goto b9
	}
	dd = 1
ca:
	if dd != 0 {
		goto cb
	}
cc:
	hQ = m.G1
	if hQ == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h0 = m.G1
	if h0 == 1 {
		f = aA
		g = y
		h = T
		i = V
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 8
		goto a
	}
	s = dk
	goto av
bY:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 24
	ho = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(H)))
	hq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(H)+20))
	hu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = hp
	aC = hu
	aD = hq
	cX = hr
	cY = hs
	cZ = ht
	goto bZ
p:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = dj
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(K))) = df
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bt
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 24
	dk = 0
	goto o
b0:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bs = hB
	goto b1
b2:
	hD = m.G0
	aE = hD - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	c0 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = c0
	c1 = 12
	hE = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+c1)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+328)))
	aF = aE
	W = hG
	bt = aE + c1
	goto b3
b4:
	c3 = 1
	m.StepsLeft = b - 1
	hI = Fn5519(m, W, I, aC, c3, aD, bt)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == c3 {
		df = I
		dg = aC
		dh = aD
		di = W
		dj = 0
		goto p
	}
	B = hI
	goto b5
b6:
	c9 = I
	da = aC
	db = W
	dc = I
	goto b8
b:
	aG = int32(uint32(c4-12) >> 2)
	bv = 127
	hM = base.B2i32(uint32(aG) < uint32(bv))
	if uint32(aG) < uint32(bv) {
		goto ce
	}
	c5 = bv
cf:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = c5<<19 | 1610612736
	c6 = bu
	c7 = aG
	c8 = hM
	goto b7
ce:
	c5 = aG
	goto cf
b9:
	dd = hK
	goto ca
cb:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(bs == 1) != 0 {
		goto cg
	}
ch:
	goto cc
cg:
	m.StepsLeft = b - 1
	Fn5520(m, B)
	a = m.M
	b = m.StepsLeft
	de = 1
	hP = m.G1
	if hP == de {
		df = c9
		dg = da
		dh = B
		di = db
		dj = de
		goto p
	}
	goto ch
cd:
	m.G0 = aF + 16
	dk = B
	goto o
aw:
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 2
	aH = base.B2i32(uint32(y) < 5)
	goto ax
ay:
	if aH != 0 {
		dp = aH
		dq = T
		goto aE
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if h3&16777216 != 0 {
		goto ci
	}
	dl = 19360000
cj:
	aI = s + 16
	aJ = dl
	goto az
ci:
	dl = 19359888
	goto cj
aA:
	m.StepsLeft = b - 1
	h5 = Fn9282(m, aI, aJ, y)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		f = aI
		g = y
		h = aJ
		i = V
		j = c
		k = s
		l = q
		n = d
		o = r
		p = 9
		goto a
	}
	dm = h5
	goto aB
aC:
	h8 = *(*int32)(unsafe.Add(a, uint32(s)))
	dn = h8 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = dn
	do = dn
	goto aD
aF:
	dr = 4
	E = c + 12
	ds = 0
	L = c + 20
	goto aG
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&8192 == 0 {
		goto ck
	}
	id = base.B2i32(C < int32(uint32(aK)>>15)&127)
	if C < int32(uint32(aK)>>15)&127 {
		dv = E
		dw = id
		goto q
	}
cl:
	m.G0 = P + 16
	m.StepsLeft = b
	return s
q:
	ie = *(*int32)(unsafe.Add(a, uint32(dv+F-4)))
	aL = ie
	bw = dw
	goto aJ
ck:
	ib = *(*int32)(unsafe.Add(a, uint32(E)))
	if ib <= C {
		goto cl
	}
	ic = *(*int32)(unsafe.Add(a, uint32(L)))
	dv = ic
	dw = aK
	goto q
aK:
	m.StepsLeft = b - 1
	ih = Fn5945(m, aL, d)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		f = aL
		g = F
		h = E
		i = C
		j = c
		k = s
		l = bw
		n = d
		o = L
		p = 10
		goto a
	}
	X = ih
	goto aL
aM:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ik&32 != 0 {
		goto cm
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)))
	dx = il
cn:
	im = *(*int32)(unsafe.Add(a, uint32(dx+F)))
	aM = im
	goto aN
cm:
	dx = E
	goto cn
aO:
	m.StepsLeft = b - 1
	io = Fn5945(m, aM, d)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		f = aM
		g = F
		h = E
		i = C
		j = c
		k = s
		l = X
		n = d
		o = L
		p = 11
		goto a
	}
	aN = io
	goto aP
aQ:
	m.StepsLeft = b - 1
	ir = Fn5910(m, s, X, aN)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		f = aN
		g = F
		h = E
		i = C
		j = c
		k = s
		l = X
		n = d
		o = L
		p = 12
		goto a
	}
	dy = ir
	goto aR
aS:
	dt = dy
	F = F + 8
	C = C + 2
	du = X
	goto aH
}
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, dW, dX, dY, dZ, d0, v, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, b5, az, o, V, W, X, b6, p, w, q, eb, ec, ed, ee, ef int32
	var eg, eh, c, ei, ej, b7, ek, el, bj, b8, b9, aA, G, em, en, eo int32
	var bk, ca, cb, aB, ep, cc, H, aC, eq, er, aD, D, cd, ce, es, cf int32
	var et, eu, Y, ev, cg, ch, ci, aE, cj, ew, ck, cl, ex, aF, bl, E int32
	var ey, aG, ez, eA, eB, eC, eD, bm, eE, eF, eG, z, Z, cm, eH, eI int32
	var eJ, eK, eL, eM, eN, bn, eO, I, eP, eQ, cn, co, cp, aH, aI, eR int32
	var bo, cq, eS, cr, eT, eU, eV, cs, eW, ct, eX, eY, aJ, aK, eZ, cu int32
	var e0, e1, cv, cw, cx, e2, e3, e4, e5, e6, e7, bp, e8, e9, fa, cy int32
	var cz, fb, F, fc, fd, fe, bq, ff, fg, fh, cA, aa, J, br, d, fi int32
	var fj, cB, fk, bs, cC, fl, K, cD, fm, cE, fn, ab, fo, cF, fp, fq int32
	var cG, fr, cH, ac, A, e, f, fs, cI, ft, L, cJ, fu, cK, fv, bt int32
	var bu, fw, aL, bv, fx, fy, fz, aM, bw, fA, cL, fB, fC, fD, fE, fF int32
	var fG, fH, B, fI, fJ, fK, fL, fM, fN, fO, cM, fP, cN, fQ, fR, fS int32
	var cO, fT, fU, cP, cQ, fV, fW, fX, fY, fZ, f0, cR, f1, f2, f3, f4 int32
	var f5, cS, f6, r, f7, bx, f8, f9, ga, gb, gc, cT, gd, ge, by, bz int32
	var gf, gg, gh, gi, gj, gk, gl, bA, gm, cU, gn, gp, bB, gq, gr, cV int32
	var gs, aN, gt, cW, gu, gv, cX, cY, cZ, gw, gx, gy, gz, gA, gB, c0 int32
	var gC, gD, gE, c1, gF, aO, gG, N, gH, gI, gJ, gK, gL, ad, gM, gN int32
	var gO, gP, gQ, y, bC, bD, ae, c2, gR, gS, gT, gU, gV, gW, gX, bE int32
	var gY, O, gZ, g0, c3, c4, c5, aP, aQ, g1, bF, c6, g2, c7, g3, g4 int32
	var g5, c8, g6, c9, g7, g8, aR, aS, g9, da, ha, hb, db, dc, dd, hc int32
	var hd, he, hf, hg, hh, af, hi, hj, hk, de, hl, s, hm, hn, aT, df int32
	var ho, aU, hp, hq, hr, hs, ht, bG, hu, hv, hw, t, ag, dg, hx, hy int32
	var hz, hA, hB, hC, hD, aV, hE, P, hF, hG, dh, di, ah, ai, dj, hH int32
	var bH, dk, hI, dl, hJ, hK, hL, dm, hM, dn, hN, aW, hO, do, hP, hQ int32
	var aj, aX, aY, hR, hS, hT, bI, bJ, bK, bL, hU, hV, hW, hX, hY, hZ int32
	var bM, h0, h1, h2, h3, h4, h5, aZ, dp, h6, a0, h7, h8, h9, ia, ib int32
	var bN, ic, id, ie, C, ak, dq, ig, ih, ii, ij, ik, il, im, bO, in int32
	var Q, io, ip, dr, ds, dt, a1, a2, iq, bP, du, ir, dv, is, it, iu int32
	var dw, iv, dx, iw, a3, a4, ix, dy, iy, iz, dz, dA, dB, iA, iB, iC int32
	var iD, iE, iF, bQ, iG, iH, iI, iJ, iK, iL, al, dC, iM, a5, iN, iO int32
	var iP, iQ, iR, bR, iS, iT, iU, u, am, dD, iV, iW, iX, iY, iZ, i0 int32
	var i1, a6, i2, R, i3, i4, dE, dF, an, ao, dG, i5, bS, dH, i6, dI int32
	var i7, i8, i9, dJ, ja, dK, jb, a7, jc, dL, jd, je, ap, a8, a9, jf int32
	var jg, jh, bT, bU, bV, bW, ji, jj, jk, jl, jm, jn, bX, jo, jp, jq int32
	var jr, js, dM, jt, ju, aq, jv, jw, jx, bY, jy, bZ, ar, ba, jz, bb int32
	var jA, jB, as, jC, jD, jE, b0, jF, b1, b2, jG, jH, jI, dN, b3, at int32
	var S, jJ, bc, jK, jL, jM, dO, jN, jO, bd, be, bf, bg, bh, bi, jP int32
	var dP, T, au, av, aw, ax, ay, jQ, dQ, dR, dS, dT, dU, dV, jR, jS int32
	var b4, jT, jU, jV, g, h, i, j, k, l, n, jW, jX, jY, jZ, j0 int32
	var j1, x, j2, j3, j4 int32
	_ = g8
	U = 0
	dW = m.G1
	if dW == 2 {
		goto C
	}
	b5 = l0
	az = l1
	o = l2
	V = l3
	W = l4
	X = l5
	b6 = U
	p = U
	w = U
	q = U
D:
	eb = m.G1
	if eb == 2 {
		goto E
	}
	c = U
F:
	ei = m.G1
	if ei == 0 {
		goto G
	}
	aA = b5
	G = b6
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	aB = aA
J:
	ep = m.G1
	if ep|aB == 0 {
		goto K
	}
	es = m.G1
	cf = 0
	if base.B2i32(es == cf)|base.B2i32(c == cf) != 0 {
		goto L
	}
	Y = az
M:
	ev = m.G1
	if ev == 0 {
		goto N
	}
	ch = aB
O:
	ci = ch
	aE = Y
	cj = o
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	aF = ci
	bl = aE
	E = cj
R:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 1) != 0 {
		goto S
	}
	F = bl
T:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 2) != 0 {
		goto U
	}
	bq = w
V:
	ff = m.G1
	if ff == 0 {
		goto W
	}
	cA = aF
X:
	aa = cA
	J = F
	br = E
	d = bq
Y:
	fi = m.G1
	if fi == 0 {
		goto Z
	}
	ac = aa
	A = br
	e = p
	f = q
aa:
	fs = m.G1
	if fs == 0 {
		goto ab
	}
	aL = ac
	bv = J
ac:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 3) != 0 {
		goto ad
	}
ae:
	fz = m.G1
	if fz == 0 {
		goto af
	}
	aM = aL
	bw = bv
ag:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(c == 4) != 0 {
		goto ah
	}
	r = bw
ai:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 5) != 0 {
		goto aj
	}
	aO = aM
ak:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	s = A
am:
	hm = m.G1
	hn = m.G1
	if hn != 0 {
		goto an
	}
	aT = base.B2i32(V&-3 == 0)
ao:
	if aT != 0 {
		goto ap
	}
	df = 1
aq:
	if df != 0 {
		goto ar
	}
as:
	h4 = m.G1
	h5 = m.G1
	if h5 != 0 {
		goto at
	}
	aZ = base.B2i32(W&-3 == 0)
au:
	if aZ != 0 {
		goto av
	}
	dp = 1
aw:
	if dp != 0 {
		goto ax
	}
ay:
	iK = m.G1
	iL = m.G1
	if iL != 0 {
		goto az
	}
	al = base.B2i32(X&-3 == 0)
aA:
	if al != 0 {
		goto aB
	}
	dC = 1
aC:
	if dC != 0 {
		goto aD
	}
aE:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(c == 10) != 0 {
		goto aF
	}
	aq = al
aG:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(c == 11) != 0 {
		goto aH
	}
	bY = s
aI:
	jy = m.G1
	if jy == 0 {
		b3 = aq
		at = r
		S = bY
		goto m
	}
	bZ = aq
	ar = r
	ba = bY
aJ:
	jz = m.G1
	if jz != 0 {
		goto aK
	}
	bb = base.B2i32(bZ == 0)
aL:
	jA = m.G1
	if jA == 0 {
		goto aM
	}
	as = bb
aN:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 12) != 0 {
		goto aO
	}
	b0 = ba
aP:
	jF = m.G1
	if jF == 0 {
		b3 = as
		at = ar
		S = b0
		goto m
	}
	b1 = as
	b2 = b0
aQ:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(c == 13) != 0 {
		goto aR
	}
	dN = b2
aS:
	b3 = b1
	at = ar
	S = dN
m:
	jJ = m.G1
	if jJ == 0 {
		goto aT
	}
	bc = b3
aU:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(c == 14) != 0 {
		goto aV
	}
	dO = bc
aW:
	jN = m.G1
	if jN == 0 {
		goto aX
	}
	bd = dO
	be = at
	bf = S
	bg = e
	bh = d
	bi = f
c:
	jP = m.G1
	if jP != 0 {
		goto aY
	}
	dP = 2
aZ:
	T = dP
	au = be
	av = bf
	aw = bg
	ax = bh
	ay = bi
b:
	jQ = m.G1
	if jQ == 0 {
		goto a0
	}
	dQ = T
	dR = au
	dS = av
	dT = aw
	dU = ax
	dV = ay
a1:
	jR = m.G1
	if jR == 0 {
		goto a2
	}
	b4 = dQ
a3:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(c == 15) != 0 {
		goto a4
	}
a5:
	jV = m.G1
	if jV == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 40
	d0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = d1
	az = ea
	o = d2
	V = d3
	W = d4
	X = d5
	b6 = d6
	p = d7
	w = d8
	q = d9
	goto D
a:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = n
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = l
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 40
	m.StepsLeft = b
	return 0
E:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	c = eh
	goto F
G:
	ej = m.G0
	b7 = ej - 16
	m.G0 = b7
	if o == 0 {
		goto d
	}
	if o&3 != 0 {
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if ek&31 != 12 {
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bj = el & -2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 19482264 {
		b9 = 1
		goto a8
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bj+52)))
	if b8 != 0 {
		bj = b8
		goto a7
	}
d:
	b9 = 0
a8:
	aA = b9
	G = b7
	goto H
I:
	if aA != 0 {
		aF = aA
		bl = az
		E = o
		goto R
	}
	if o == 0 {
		goto e
	}
	if o&3 != 0 {
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if en&31 != 12 {
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bk = eo & -2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 19465792 {
		cb = 6
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bk+52)))
	if ca != 0 {
		bk = ca
		goto a9
	}
e:
	cb = 0
ba:
	aB = base.B2i32(cb == 0)
	goto J
K:
	cc = o
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(cc+20)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	eq = base.B2i32(aC == 3)
	if aC == 3 {
		goto bc
	}
	switch aC - 1 {
	case 0, 1:
		bd = eq
		be = aC
		bf = H
		bg = p
		bh = w
		bi = q
		goto c
	default:
	}
	aD = 2
	D = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if D == 0 {
		T = aD
		au = D
		av = H
		aw = p
		ax = w
		ay = q
		goto b
	}
	if D&3 != 0 {
		T = aD
		au = D
		av = H
		aw = p
		ax = w
		ay = q
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	ce = base.B2i32(cd&127007 == 28698)
	if cd&127007 == 28698 {
		ci = aD
		aE = D
		cj = ce
		goto P
	}
	T = aD
	au = D
	av = ce
	aw = p
	ax = w
	ay = q
	goto b
bc:
	er = *(*int32)(unsafe.Add(a, uint32(H+4)))
	cc = er
	goto bb
L:
	m.StepsLeft = b - 1
	et = Fn7984(m, o)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = aB
		h = az
		i = o
		j = p
		k = w
		l = q
		n = 0
		goto a
	}
	Y = et
	goto M
N:
	cg = base.B2i32(Y == 0)
	if Y == 0 {
		bd = cg
		be = Y
		bf = o
		bg = p
		bh = w
		bi = q
		goto c
	}
	ch = cg
	goto O
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	cl = ck + 40
	ex = *(*int32)(unsafe.Add(a, uint32(cl)))
	aa = ck
	J = aE
	br = cl
	d = ex
	goto Y
S:
	aG = 0
	ez = m.G1
	if ez == 2 {
		goto bd
	}
	z = E
	Z = aG
	cm = aG
be:
	eH = m.G1
	if eH == 2 {
		goto bf
	}
	bn = aG
bg:
	eO = m.G1
	if eO != 0 {
		goto bh
	}
	I = base.B2i32(z == 0)
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	cp = aG
	aH = Z
	aI = I
bk:
	eR = m.G1
	if eR == 0 {
		goto bl
	}
bm:
	eS = m.G1
	cr = 0
	if base.B2i32(eS == cr)|base.B2i32(bn == cr) != 0 {
		goto bn
	}
bo:
	eU = m.G1
	if eU == 0 {
		goto bp
	}
bq:
	eV = m.G1
	if eV == 0 {
		goto br
	}
	aJ = aH
	aK = aI
f:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(bn == 1) != 0 {
		goto bs
	}
bt:
	e1 = m.G1
	if e1 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = 1
	fb = m.G1
	if fb == cz {
		g = aF
		h = bl
		i = E
		j = p
		k = w
		l = q
		n = cz
		goto a
	}
	F = cy
	goto T
bd:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 12
	eD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bm)))
	eF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	z = eE
	Z = eG
	cm = eF
	goto be
o:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = cx
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = z
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = cv
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	cy = 0
	goto n
bf:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bn = eN
	goto bg
bh:
	I = cm
	goto bi
bj:
	if I != 0 {
		aJ = Z
		aK = I
		goto f
	}
	if z&3 != 0 {
		aJ = Z
		aK = I
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if eQ&31 != 12 {
		aJ = Z
		aK = I
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z+16)))
	co = cn & -2
	cp = co
	aH = cn
	aI = co
	goto bk
bl:
	bo = cp
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 19482264 {
		goto bq
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bo+52)))
	if cq != 0 {
		bo = cq
		goto bv
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4999(m, aI, 19482264)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		cv = aH
		cw = aI
		cx = 0
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	cs = z + 20
	if aH&1 != 0 {
		goto bw
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = eW
bx:
	eX = *(*int32)(unsafe.Add(a, uint32(ct)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+4)))
	cy = eY
	goto n
bw:
	ct = cs
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn5000(m, z, 16837598)
	a = m.M
	b = m.StepsLeft
	cu = 1
	e0 = m.G1
	if e0 == cu {
		cv = aJ
		cw = aK
		cx = cu
		goto o
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	fd = Fn11281(m, E)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = aF
		h = F
		i = E
		j = p
		k = w
		l = q
		n = 2
		goto a
	}
	bq = fd
	goto V
W:
	fg = base.B2i32(F == 0)
	if F == 0 {
		bd = fg
		be = F
		bf = E
		bg = p
		bh = bq
		bi = q
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cA = fh
	goto X
Z:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aa+84))))
	if fj&32 != 0 {
		dQ = aa
		dR = J
		dS = br
		dT = p
		dU = d
		dV = q
		goto a1
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa+80)))
	if cB != 0 {
		goto by
	}
	bs = 2
bz:
	cC = 0
	fl = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = *(*int32)(unsafe.Add(a, uint32(fl+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	if K == cC {
		goto p
	}
	if K&3 != 0 {
		goto p
	}
	if cD&31 == 5 {
		ab = K
		goto bA
	}
p:
	if cD&8192 != 0 {
		goto bB
	}
	fm = *(*int32)(unsafe.Add(a, uint32(K+20)))
	cE = fm
bC:
	fn = *(*int32)(unsafe.Add(a, uint32(cE)))
	ab = fn
bA:
	fo = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if fo == 2 {
		goto bD
	}
	cH = cC
bE:
	ac = cH
	A = bs
	e = ab
	f = base.B2i32(bs != 2)
	goto aa
by:
	fk = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	bs = fk
	goto bz
bB:
	cE = K + 12
	goto bC
bD:
	cF = ab + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if fp&32 != 0 {
		goto bF
	}
	cG = cF
bG:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	cH = base.B2i32(fr == 25901)
	goto bE
bF:
	fq = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fq
	goto bG
ab:
	if f != 0 {
		aM = ac
		bw = J
		goto ag
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cI+84))))
	if ft&64 != 0 {
		bt = 2
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(cI+28)))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if L == 0 {
		goto r
	}
	if L&3 != 0 {
		goto r
	}
	if cJ&31 == 5 {
		bt = L
		goto q
	}
r:
	if cJ&8192 != 0 {
		goto bH
	}
	fu = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cK = fu
bI:
	fv = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	bt = fv
q:
	bu = (base.B2i32(base.B2i32(bt == 2) == 0) | ac) & 1
	if bu != 0 {
		bZ = ac
		ar = bu
		ba = A
		goto aJ
	}
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = fw
	bv = bu
	goto ac
bH:
	cK = L + 12
	goto bI
ad:
	m.StepsLeft = b - 1
	Fn4959(m, aL, 16851517, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		g = aL
		h = bv
		i = A
		j = e
		k = d
		l = f
		n = 3
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cL = 0
	fB = m.G1
	if fB == 2 {
		goto bJ
	}
	B = A
bK:
	fI = m.G1
	if fI == 2 {
		goto bL
	}
	cM = cL
bM:
	fP = m.G1
	if fP != 0 {
		goto bN
	}
	cN = base.B2i32(B == 0)
bO:
	fQ = m.G1
	if fQ == 0 {
		goto bP
	}
bQ:
	fS = m.G1
	cO = 0
	if base.B2i32(fS == cO)|base.B2i32(cM == cO) != 0 {
		goto bR
	}
	cP = B
bS:
	cQ = cP
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f6 = m.G1
	if f6 == 1 {
		g = aM
		h = bw
		i = A
		j = e
		k = d
		l = f
		n = 4
		goto a
	}
	r = cS
	goto ai
bJ:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	B = fH
	goto bK
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cR
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = B
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + cR
	cS = 0
	goto s
bL:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cM = fO
	goto bM
bN:
	cN = cL
	goto bO
bP:
	if cN != 0 {
		goto t
	}
	if B&3 != 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(B)))
	if fR&31 == 7 {
		cQ = B
		goto bT
	}
t:
	goto bQ
bR:
	m.StepsLeft = b - 1
	fT = Fn7540(m, B, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bV
	}
	cP = fT
	goto bS
bU:
	cS = cQ
	goto s
aj:
	bx = 0
	f8 = m.G1
	if f8 == 2 {
		goto bW
	}
	by = bx
	bz = bx
bX:
	gf = m.G1
	if gf == 2 {
		goto bY
	}
	bA = bx
bZ:
	gm = m.G1
	cU = 0
	if base.B2i32(gm == cU)|base.B2i32(bA == cU) != 0 {
		goto b0
	}
	bB = bz
b1:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bA == 1) != 0 {
		goto b2
	}
	aN = by
b3:
	gt = m.G1
	if gt == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gF = m.G1
	if gF == 1 {
		g = aM
		h = r
		i = A
		j = e
		k = d
		l = f
		n = 5
		goto a
	}
	aO = c1
	goto ak
bW:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cT)))
	ge = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	by = gd
	bz = ge
	goto bX
v:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cZ
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = by
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cY
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	c1 = 0
	goto u
bY:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bA = gl
	goto bZ
b0:
	m.StepsLeft = b - 1
	gn = Fn7890(m)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		cY = bz
		cZ = 0
		goto v
	}
	bB = gn
	goto b1
b2:
	m.StepsLeft = b - 1
	gr = Fn5532(m, 0, 16, 19472220)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gs = m.G1
	if gs == cV {
		cY = bB
		cZ = cV
		goto v
	}
	aN = gr
	goto b3
b4:
	cW = aN + 20
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if gu&1 != 0 {
		goto b5
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = gv
b6:
	*(*int32)(unsafe.Add(a, uint32(cX))) = bB
	c1 = aN
	goto u
b5:
	cX = cW
	goto b6
al:
	N = 0
	gH = m.G1
	if gH == 2 {
		goto b7
	}
	y = aO
	bC = N
	bD = N
	ae = N
	c2 = N
b8:
	gR = m.G1
	if gR == 2 {
		goto b9
	}
	bE = N
ca:
	gY = m.G1
	if gY != 0 {
		goto cb
	}
	O = base.B2i32(y == 0)
cc:
	gZ = m.G1
	if gZ == 0 {
		goto cd
	}
	c5 = N
	aP = ae
	aQ = O
ce:
	g1 = m.G1
	if g1 == 0 {
		goto cf
	}
cg:
	g2 = m.G1
	c7 = 0
	if base.B2i32(g2 == c7)|base.B2i32(bE == c7) != 0 {
		goto ch
	}
ci:
	g4 = m.G1
	if g4 == 0 {
		goto cj
	}
ck:
	g5 = m.G1
	if g5 == 0 {
		goto cl
	}
	aR = aP
	aS = aQ
g:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bE == 1) != 0 {
		goto cm
	}
cn:
	hb = m.G1
	if hb == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hl = m.G1
	if hl == 1 {
		g = aO
		h = r
		i = A
		j = e
		k = d
		l = f
		n = 6
		goto a
	}
	s = de
	goto am
b7:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 20
	gL = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	y = gM
	bC = gN
	bD = gO
	ae = gQ
	c2 = gP
	goto b8
x:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = dd
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = db
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 20
	de = 0
	goto w
b9:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bE = gX
	goto ca
cb:
	O = c2
	goto cc
cd:
	if O != 0 {
		aR = ae
		aS = O
		goto g
	}
	if y&3 != 0 {
		aR = ae
		aS = O
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if g0&31 != 12 {
		aR = ae
		aS = O
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	c4 = c3 & -2
	c5 = c4
	aP = c3
	aQ = c4
	goto ce
cf:
	bF = c5
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 19472220 {
		goto ck
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bF+52)))
	if c6 != 0 {
		bF = c6
		goto cp
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn4999(m, aQ, 19472220)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		db = aP
		dc = aQ
		dd = 0
		goto x
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	c8 = y + 20
	if aP&1 != 0 {
		goto cq
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = g6
cr:
	g7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.StepsLeft = b - 1
	g8 = Fn7891(m, g7, bC, bD)
	a = m.M
	b = m.StepsLeft
	de = y
	goto w
cq:
	c9 = c8
	goto cr
cm:
	m.StepsLeft = b - 1
	Fn5000(m, y, 16828291)
	a = m.M
	b = m.StepsLeft
	da = 1
	ha = m.G1
	if ha == da {
		db = aR
		dc = aS
		dd = da
		goto x
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aT = aO
	goto ao
ap:
	df = hm
	goto aq
ar:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(c == 7) != 0 {
		goto cs
	}
ct:
	goto as
cs:
	aU = 0
	hp = m.G1
	if hp == 2 {
		goto cu
	}
	t = s
	ag = aU
	dg = aU
cv:
	hx = m.G1
	if hx == 2 {
		goto cw
	}
	aV = aU
cx:
	hE = m.G1
	if hE != 0 {
		goto cy
	}
	P = base.B2i32(t == 0)
cz:
	hF = m.G1
	if hF == 0 {
		goto cA
	}
	ah = ag
	ai = P
	dj = aU
cB:
	hH = m.G1
	if hH == 0 {
		goto cC
	}
cD:
	hI = m.G1
	dl = 0
	if base.B2i32(hI == dl)|base.B2i32(aV == dl) != 0 {
		goto cE
	}
cF:
	hK = m.G1
	if hK == 0 {
		goto cG
	}
cH:
	hL = m.G1
	if hL == 0 {
		goto cI
	}
	aW = t
cJ:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(aV == 1) != 0 {
		goto cK
	}
cL:
	hQ = m.G1
	if hQ == 0 {
		goto y
	}
	aj = aW
	aX = ah
	aY = ai
h:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(aV == 2) != 0 {
		goto cM
	}
cN:
	hT = m.G1
	if hT == 0 {
		goto cO
	}
y:
	h3 = m.G1
	if h3 == 1 {
		g = aT
		h = r
		i = s
		j = e
		k = d
		l = f
		n = 7
		goto a
	}
	goto ct
cu:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bG)))
	hv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	t = hu
	ag = hw
	dg = hv
	goto cv
i:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = bL
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bI
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bJ
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	goto y
cw:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	aV = hD
	goto cx
cy:
	P = dg
	goto cz
cA:
	if P != 0 {
		aj = t
		aX = ag
		aY = P
		goto h
	}
	if t&3 != 0 {
		aj = t
		aX = ag
		aY = P
		goto h
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t)))
	if hG&31 != 12 {
		aj = t
		aX = ag
		aY = P
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(t+16)))
	di = dh & -2
	ah = dh
	ai = di
	dj = di
	goto cB
cC:
	bH = dj
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 19472220 {
		goto cH
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if dk != 0 {
		bH = dk
		goto cP
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn4999(m, ai, 19472220)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		bI = t
		bJ = ah
		bK = ai
		bL = 0
		goto i
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	dm = t + 20
	if ah&1 != 0 {
		goto cQ
	}
	hM = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = hM
cR:
	hN = *(*int32)(unsafe.Add(a, uint32(dn)))
	aW = hN
	goto cJ
cQ:
	dn = dm
	goto cR
cK:
	m.StepsLeft = b - 1
	Fn7892(m, aW)
	a = m.M
	b = m.StepsLeft
	do = 1
	hP = m.G1
	if hP == do {
		bI = aW
		bJ = ah
		bK = ai
		bL = do
		goto i
	}
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5000(m, aj, 16828291)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bI = aj
		bJ = aX
		bK = aY
		bL = 2
		goto i
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aZ = aT
	goto au
av:
	dp = h4
	goto aw
ax:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(c == 8) != 0 {
		goto cS
	}
cT:
	goto ay
cS:
	a0 = 0
	h7 = m.G1
	if h7 == 2 {
		goto cU
	}
	C = s
	ak = a0
	dq = a0
cV:
	ig = m.G1
	if ig == 2 {
		goto cW
	}
	bO = a0
cX:
	in = m.G1
	if in != 0 {
		goto cY
	}
	Q = base.B2i32(C == 0)
cZ:
	io = m.G1
	if io == 0 {
		goto c0
	}
	dt = a0
	a1 = ak
	a2 = Q
c1:
	iq = m.G1
	if iq == 0 {
		goto c2
	}
c3:
	ir = m.G1
	dv = 0
	if base.B2i32(ir == dv)|base.B2i32(bO == dv) != 0 {
		goto c4
	}
c5:
	it = m.G1
	if it == 0 {
		goto c6
	}
c7:
	iu = m.G1
	if iu == 0 {
		goto c8
	}
	a3 = a1
	a4 = a2
j:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(bO == 1) != 0 {
		goto c9
	}
da:
	iz = m.G1
	if iz == 0 {
		goto db
	}
z:
	iJ = m.G1
	if iJ == 1 {
		g = aZ
		h = r
		i = s
		j = e
		k = d
		l = f
		n = 8
		goto a
	}
	goto cT
cU:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bN)))
	id = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	C = ic
	ak = ie
	dq = id
	goto cV
A:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = dB
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = C
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = dz
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	goto z
cW:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	bO = im
	goto cX
cY:
	Q = dq
	goto cZ
c0:
	if Q != 0 {
		a3 = ak
		a4 = Q
		goto j
	}
	if C&3 != 0 {
		a3 = ak
		a4 = Q
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(C)))
	if ip&31 != 12 {
		a3 = ak
		a4 = Q
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ds = dr & -2
	dt = ds
	a1 = dr
	a2 = ds
	goto c1
c2:
	bP = dt
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 19472220 {
		goto c7
	}
	du = *(*int32)(unsafe.Add(a, uint32(bP+52)))
	if du != 0 {
		bP = du
		goto dc
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4999(m, a2, 19472220)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		dz = a1
		dA = a2
		dB = 0
		goto A
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	dw = C + 20
	if a1&1 != 0 {
		goto dd
	}
	iv = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = iv
de:
	iw = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.StepsLeft = b - 1
	Fn7893(m, iw)
	a = m.M
	b = m.StepsLeft
	goto z
dd:
	dx = dw
	goto de
c9:
	m.StepsLeft = b - 1
	Fn5000(m, C, 16828291)
	a = m.M
	b = m.StepsLeft
	dy = 1
	iy = m.G1
	if iy == dy {
		dz = a3
		dA = a4
		dB = dy
		goto A
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	al = aZ
	goto aA
aB:
	dC = iK
	goto aC
aD:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(c == 9) != 0 {
		goto df
	}
dg:
	goto aE
df:
	a5 = 0
	iN = m.G1
	if iN == 2 {
		goto dh
	}
	u = s
	am = a5
	dD = a5
di:
	iV = m.G1
	if iV == 2 {
		goto dj
	}
	a6 = a5
dk:
	i2 = m.G1
	if i2 != 0 {
		goto dl
	}
	R = base.B2i32(u == 0)
dm:
	i3 = m.G1
	if i3 == 0 {
		goto dn
	}
	an = am
	ao = R
	dG = a5
do:
	i5 = m.G1
	if i5 == 0 {
		goto dp
	}
dq:
	i6 = m.G1
	dI = 0
	if base.B2i32(i6 == dI)|base.B2i32(a6 == dI) != 0 {
		goto dr
	}
ds:
	i8 = m.G1
	if i8 == 0 {
		goto dt
	}
du:
	i9 = m.G1
	if i9 == 0 {
		goto dv
	}
	a7 = u
dw:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(a6 == 1) != 0 {
		goto dx
	}
dy:
	je = m.G1
	if je == 0 {
		goto B
	}
	ap = a7
	a8 = an
	a9 = ao
k:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(a6 == 2) != 0 {
		goto dz
	}
dA:
	jh = m.G1
	if jh == 0 {
		goto dB
	}
B:
	jr = m.G1
	if jr == 1 {
		g = al
		h = r
		i = s
		j = e
		k = d
		l = f
		n = 9
		goto a
	}
	goto dg
dh:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 12
	iR = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(bR)))
	iT = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	u = iS
	am = iU
	dD = iT
	goto di
l:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = bW
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bT
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bU
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 12
	goto B
dj:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	a6 = i1
	goto dk
dl:
	R = dD
	goto dm
dn:
	if R != 0 {
		ap = u
		a8 = am
		a9 = R
		goto k
	}
	if u&3 != 0 {
		ap = u
		a8 = am
		a9 = R
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if i4&31 != 12 {
		ap = u
		a8 = am
		a9 = R
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u+16)))
	dF = dE & -2
	an = dE
	ao = dF
	dG = dF
	goto do
dp:
	bS = dG
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 19472220 {
		goto du
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bS+52)))
	if dH != 0 {
		bS = dH
		goto dC
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn4999(m, ao, 19472220)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		bT = u
		bU = an
		bV = ao
		bW = 0
		goto l
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	dJ = u + 20
	if an&1 != 0 {
		goto dD
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = ja
dE:
	jb = *(*int32)(unsafe.Add(a, uint32(dK)))
	a7 = jb
	goto dw
dD:
	dK = dJ
	goto dE
dx:
	m.StepsLeft = b - 1
	Fn7894(m, a7)
	a = m.M
	b = m.StepsLeft
	dL = 1
	jd = m.G1
	if jd == dL {
		bT = a7
		bU = an
		bV = ao
		bW = dL
		goto l
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn5000(m, ap, 16828291)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		bT = ap
		bU = a8
		bV = a9
		bW = 2
		goto l
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dM = 1
	m.StepsLeft = b - 1
	jt = Fn9012(m, s, 2, r, dM)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == dM {
		g = al
		h = r
		i = s
		j = e
		k = d
		l = f
		n = 10
		goto a
	}
	aq = jt
	goto aG
aH:
	m.StepsLeft = b - 1
	jw = Fn6117(m, aq)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		g = aq
		h = r
		i = s
		j = e
		k = d
		l = f
		n = 11
		goto a
	}
	bY = jw
	goto aI
aK:
	bb = bZ
	goto aL
aM:
	if bb != 0 {
		b1 = bb
		b2 = ba
		goto aQ
	}
	jB = *(*int32)(unsafe.Add(a, _consts[52]))
	as = jB
	goto aN
aO:
	m.StepsLeft = b - 1
	jD = Fn6123(m, as, V, W, X)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		g = as
		h = ar
		i = ba
		j = e
		k = d
		l = f
		n = 12
		goto a
	}
	b0 = jD
	goto aP
aR:
	m.StepsLeft = b - 1
	jH = Fn6125(m, e, V, W, X)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		g = b1
		h = ar
		i = b2
		j = e
		k = d
		l = f
		n = 13
		goto a
	}
	dN = jH
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 8589934594
	bc = G + 8
	goto aU
aV:
	m.StepsLeft = b - 1
	jL = Fn6118(m, S, 2, d, bc)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		g = bc
		h = at
		i = S
		j = e
		k = d
		l = f
		n = 14
		goto a
	}
	dO = jL
	goto aW
aX:
	jO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	T = jO
	au = at
	av = S
	aw = e
	ax = d
	ay = f
	goto b
aY:
	dP = bd
	goto aZ
a0:
	m.G0 = G + 16
	m.StepsLeft = b
	return T
a2:
	jS = *(*int32)(unsafe.Add(a, _consts[53]))
	b4 = jS
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4959(m, b4, 16847962, 0)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		g = b4
		h = dR
		i = dS
		j = dT
		k = dU
		l = dV
		n = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, b3, b4, b5, b6, b7, C, b8, b9, ca, cb, l, i, aM, aN, cc int32
	var cd, ce, cf, cg, ch, ci, d, cj, ck, ae, u, k, cl, af, v, cm int32
	var aO, ag, cn, aP, co, cp, w, aQ, aR, c, ah, cq, aS, cr, cs, D int32
	var ct, cu, x, p, cv, aT, cw, ai, cx, cy, cz, cA, cB, aU, cC, cD int32
	var aV, aW, cE, cF, cG, cH, cI, cJ, cK, aX, cL, cM, E, cN, aj, aY int32
	var cO, cP, ak, al, F, cQ, aZ, cR, cS, am, cT, a0, cU, cV, a1, G int32
	var cW, cX, cY, cZ, c0, c1, c2, a2, c3, c4, c5, an, c6, a3, H, c7 int32
	var c8, c9, I, da, n, a4, db, J, dc, a5, a6, a7, ao, dd, de, df int32
	var dg, dh, di, dj, dk, K, dl, dm, dn, do, dp, dq, dr, ds, a8, a9 int32
	var dt, du, ba, dv, dw, dx, dy, dz, dA, bb, dB, dC, dD, dE, dF, bc int32
	var dG, q, dH, dI, y, dJ, bd, dK, ap, dL, dM, dN, dO, dP, be, dQ int32
	var dR, bf, bg, dS, dT, dU, dV, dW, dX, dY, bh, dZ, d0, L, d1, aq int32
	var bi, d2, d3, ar, as, N, d4, bj, d5, d6, at, d7, bk, d8, d9, bl int32
	var O, ea, eb, ec, ed, ee, ef, eg, bm, eh, ei, ej, au, ek, bn, P int32
	var el, em, en, Q, eo, R, z, ep, S, eq, av, er, es, et, eu, ev int32
	var bo, ew, ex, T, bp, ey, ez, eA, eB, eC, eD, eE, bq, eF, br, o int32
	var bs, eG, eH, eI, bt, eJ, eK, aw, eL, bu, eM, eN, eO, eP, eQ, eR int32
	var eS, bv, eT, eU, eV, bw, eW, bx, ax, U, eX, eY, ay, eZ, e0, by int32
	var bz, bA, bB, bC, e1, j, az, e2, e3, e4, bD, r, bE, aA, bF, e5 int32
	var bG, bH, bI, bJ, bK, bL, e6, e7, V, e8, bM, s, bN, e9, bO, fa int32
	var fb, bP, fc, W, X, fd, fe, ff, bQ, fg, bR, aB, aC, aD, fh, t int32
	var A, B, fi, fj, fk, bS, aE, aF, fl, fm, Y, fn, fo, fp, aG, Z int32
	var aa, fq, aH, fr, fs, ft, fu, fv, bT, fw, fx, bU, bV, fy, fz, fA int32
	var fB, fC, fD, fE, bW, fF, fG, aI, bX, aJ, aK, fH, bY, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, bZ, fQ, fR, fS, fT, fU, fV, ab, fW, fX, fY int32
	var b0, b1, b2, fZ, f0, aL, f1, f2, f3, e, f, g, h, f4, f5, f6 int32
	var f7, f8, f9, ac, ga, gb, gc int32
	ad = 0
	b3 = m.G1
	if b3 == 2 {
		goto n
	}
	l = l0
	i = l1
	aM = ad
	aN = ad
o:
	cc = m.G1
	if cc == 2 {
		goto p
	}
	d = ad
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	u = aM
	k = aN
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	v = u
u:
	cm = m.G1
	if v != 0 {
		goto v
	}
	aO = 1
w:
	ag = 0
	cn = m.G1
	if base.B2i32(cn == ag)|base.B2i32(d == ag) != 0 {
		goto x
	}
	aP = ag
y:
	if aP != 0 {
		goto z
	}
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	c = l
	ah = v
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	cs = m.G1
	if cs != 0 {
		goto F
	}
	D = base.B2i32(i&1 == 0)
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	x = i
	p = D
I:
	cv = m.G1
	if x != 0 {
		goto J
	}
	aT = 1
K:
	if aT != 0 {
		goto L
	}
	H = x
M:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	I = H
O:
	da = m.G1
	if da == 0 {
		goto P
	}
	n = I
	a4 = p
Q:
	db = m.G1
	if db != 0 {
		goto R
	}
	J = base.B2i32(n == 0)
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	ao = J
U:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	q = ao
W:
	dH = m.G1
	if dH == 0 {
		goto X
	}
	y = n
Y:
	dJ = m.G1
	if y != 0 {
		goto Z
	}
	bd = 1
aa:
	if bd != 0 {
		goto ab
	}
	P = y
ac:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	Q = P
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	R = Q
	z = q
b:
	ep = m.G1
	if ep != 0 {
		goto ag
	}
	S = k + 4
ah:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	bx = S
aj:
	ax = bx
	U = z
h:
	eX = m.G1
	if eX == 0 {
		goto ak
	}
	ay = ax
al:
	eZ = m.G1
	if eZ == 0 {
		goto am
	}
	j = ay
	az = U
an:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 8) != 0 {
		goto ao
	}
ap:
	e4 = m.G1
	if e4 == 0 {
		goto aq
	}
	s = j
	bN = az
ar:
	e9 = m.G1
	if e9 == 0 {
		goto as
	}
	W = s
	X = bN
at:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
av:
	ff = m.G1
	if ff == 0 {
		goto aw
	}
	bR = c
ax:
	aB = bR
	aC = W
	aD = X
i:
	fh = m.G1
	if fh == 0 {
		goto ay
	}
	t = aB
	A = aC
	B = aD
c:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 10) != 0 {
		goto az
	}
aA:
	fk = m.G1
	if fk == 0 {
		goto aB
	}
	bS = t
	aE = A
	aF = B
aC:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	Y = bS
aE:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
aG:
	fp = m.G1
	if fp == 0 {
		goto aH
	}
	aG = Y
	Z = aE
	aa = aF
aI:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 12) != 0 {
		goto aJ
	}
aK:
	fU = m.G1
	if fU == 0 {
		goto aL
	}
	ab = aG
aM:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 13) != 0 {
		goto aN
	}
aO:
	fY = m.G1
	if fY == 0 {
		goto aP
	}
	b0 = ab
	b1 = Z
	b2 = aa
aQ:
	fZ = m.G1
	if fZ == 0 {
		goto aR
	}
	aL = b0
aS:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 14) != 0 {
		goto aT
	}
aU:
	f3 = m.G1
	if f3 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = b8
	i = cb
	aM = b9
	aN = ca
	goto o
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = h
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = k
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	m.StepsLeft = b
	return 0
p:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	d = ci
	goto q
r:
	ck = m.G0
	ae = ck - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = i
	u = base.B2i32(l == 0)
	k = ae
	goto s
t:
	if u != 0 {
		t = l
		A = i
		B = u
		goto c
	}
	if l&3 != 0 {
		t = l
		A = i
		B = u
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if af&2048 != 0 {
		t = l
		A = i
		B = af
		goto c
	}
	v = base.B2i32(af&16415 != 16389)
	goto u
v:
	aO = cm
	goto w
x:
	aP = aO
	goto y
z:
	m.StepsLeft = b - 1
	Fn9432(m, l)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = l
		f = i
		g = v
		h = 0
		goto a
	}
	goto A
B:
	w = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if w == 0 {
		bS = w
		aE = i
		aF = v
		goto aC
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aR = base.B2i32(aQ < 0)
	if aQ < 0 {
		aG = w
		Z = i
		aa = aR
		goto aI
	}
	c = w
	ah = aR
	goto C
D:
	m.StepsLeft = b - 1
	Fn6181(m, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cr = m.G1
	if cr == aS {
		e = c
		f = i
		g = ah
		h = aS
		goto a
	}
	goto E
F:
	D = ah
	goto G
H:
	if D != 0 {
		n = i
		a4 = D
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+68)))
	x = cu
	p = i >> 1
	goto I
J:
	aT = cv
	goto K
L:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto aW
	}
	a3 = x
aX:
	H = a3
	goto M
aW:
	ai = 0
	cx = m.G1
	if cx == 2 {
		goto aY
	}
	aV = ai
	aW = ai
aZ:
	cE = m.G1
	if cE == 2 {
		goto a0
	}
	aX = ai
a1:
	cL = m.G1
	if cL == 0 {
		goto a2
	}
	E = aW
a3:
	cN = m.G1
	if cN == 0 {
		goto a4
	}
	al = aV
	F = E
a5:
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(aX == aZ) != 0 {
		goto a6
	}
	am = al
a7:
	cT = m.G1
	if cT == 0 {
		goto a8
	}
	a1 = F
a9:
	G = a1
d:
	cW = m.G1
	if cW == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		e = c
		f = x
		g = p
		h = 2
		goto a
	}
	a3 = an
	goto aX
aY:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	cD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = cD
	aW = cC
	goto aZ
bb:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = F
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 8
	an = 0
	goto e
a0:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aX = cK
	goto a1
a2:
	cM = *(*int32)(unsafe.Add(a, _consts[55]))
	E = cM
	goto a3
a4:
	if E != 0 {
		G = E
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[56]))
	if !(0 <= aj) {
		al = aj
		F = 0
		goto a5
	}
	aY = aj & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[32]))
	if aY < cO {
		goto bc
	}
	ak = 0
bd:
	*(*int32)(unsafe.Add(a, _consts[55])) = ak
	an = ak
	goto e
bc:
	cP = *(*int32)(unsafe.Add(a, uint32(aY<<4)+uint32(_consts[33])))
	ak = cP
	goto bd
a6:
	m.StepsLeft = b - 1
	cR = Fn4538(m)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto bb
	}
	am = cR
	goto a7
a8:
	if am < 0 {
		G = F
		goto d
	}
	a0 = am & 16777215
	cU = *(*int32)(unsafe.Add(a, _consts[32]))
	if cU <= a0 {
		G = 0
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[33])))
	a1 = cV
	goto a9
ba:
	an = G
	goto e
N:
	m.StepsLeft = b - 1
	c8 = Fn7358(m, p, H)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		e = c
		f = H
		g = p
		h = 3
		goto a
	}
	I = c8
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	ax = I
	U = p
	goto h
R:
	J = a4
	goto S
T:
	if J != 0 {
		R = n
		z = J
		goto b
	}
	a5 = n & 2
	if a5 != 0 {
		R = n
		z = a5
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = base.B2i32(a6&31 != 10)
	if a6&31 != 10 {
		R = n
		z = a7
		goto b
	}
	ao = a7
	goto U
V:
	de = m.G1
	if de == 2 {
		goto be
	}
	K = n
bf:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto bg
	}
	a8 = 0
bh:
	if base.B2i32(dl == 0)|base.B2i32(a8 == 0) != 0 {
		goto bi
	}
	ba = K
bj:
	dv = m.G1
	if dv == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dG = m.G1
	if dG == 1 {
		e = c
		f = n
		g = ao
		h = 4
		goto a
	}
	q = bc
	goto W
be:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	K = dk
	goto bf
bl:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a9
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bb
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = K
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + bb
	bc = 0
	goto j
bg:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a8 = ds
	goto bh
bi:
	a9 = 0
	m.StepsLeft = b - 1
	dt = Fn7348(m, K, a9)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto bl
	}
	ba = dt
	goto bj
bk:
	bc = ba
	goto j
X:
	dI = *(*int32)(unsafe.Add(a, uint32(c+68)))
	y = dI
	goto Y
Z:
	bd = dJ
	goto aa
ab:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(d == 5) != 0 {
		goto bm
	}
	bn = y
bn:
	P = bn
	goto ac
bm:
	ap = 0
	dL = m.G1
	if dL == 2 {
		goto bo
	}
	bf = ap
	bg = ap
bp:
	dS = m.G1
	if dS == 2 {
		goto bq
	}
	bh = ap
br:
	dZ = m.G1
	if dZ == 0 {
		goto bs
	}
	L = bg
bt:
	d1 = m.G1
	if d1 == 0 {
		goto bu
	}
	as = bf
	N = L
bv:
	d4 = m.G1
	bj = 0
	if base.B2i32(d4 == bj)|base.B2i32(bh == bj) != 0 {
		goto bw
	}
	at = as
bx:
	d7 = m.G1
	if d7 == 0 {
		goto by
	}
	bl = N
bz:
	O = bl
f:
	ea = m.G1
	if ea == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ek = m.G1
	if ek == 1 {
		e = c
		f = y
		g = q
		h = 5
		goto a
	}
	bn = au
	goto bn
bo:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(be)))
	dR = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = dR
	bg = dQ
	goto bp
bB:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = N
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = as
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	au = 0
	goto g
bq:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bh = dY
	goto br
bs:
	d0 = *(*int32)(unsafe.Add(a, _consts[55]))
	L = d0
	goto bt
bu:
	if L != 0 {
		O = L
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	if !(0 <= aq) {
		as = aq
		N = 0
		goto bv
	}
	bi = aq & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if bi < d2 {
		goto bC
	}
	ar = 0
bD:
	*(*int32)(unsafe.Add(a, _consts[55])) = ar
	au = ar
	goto g
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[33])))
	ar = d3
	goto bD
bw:
	m.StepsLeft = b - 1
	d5 = Fn4538(m)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bB
	}
	at = d5
	goto bx
by:
	if at < 0 {
		O = N
		goto f
	}
	bk = at & 16777215
	d8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if d8 <= bk {
		O = 0
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[33])))
	bl = d9
	goto bz
bA:
	au = O
	goto g
ad:
	m.StepsLeft = b - 1
	em = Fn7358(m, q, P)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		e = c
		f = P
		g = q
		h = 6
		goto a
	}
	Q = em
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	ax = Q
	U = q
	goto h
ag:
	S = R
	goto ah
ai:
	av = 0
	er = m.G1
	if er == 2 {
		goto bE
	}
	T = S
	bp = av
bF:
	ey = m.G1
	if ey == 2 {
		goto bG
	}
	bq = av
bH:
	eF = m.G1
	if eF == 0 {
		goto bI
	}
	o = bp
	bs = av
bJ:
	eG = m.G1
	if eG == 0 {
		goto bK
	}
bL:
	eI = m.G1
	bt = 0
	if base.B2i32(eI == bt)|base.B2i32(bq == bt) != 0 {
		goto bM
	}
	aw = o
bN:
	eL = m.G1
	if eL == 0 {
		goto bO
	}
bP:
	bu = aw
bQ:
	eM = m.G1
	if eM == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		e = c
		f = S
		g = z
		h = 7
		goto a
	}
	bx = bw
	goto aj
bE:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bo)))
	ex = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	T = ew
	bp = ex
	goto bF
bS:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = T
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = o
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	bw = 0
	goto k
bG:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bq = eE
	goto bH
bI:
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	o = br
	bs = base.B2i32(br == 0)
	goto bJ
bK:
	if bs != 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if eH&31 == 5 {
		bu = o
		goto bQ
	}
l:
	goto bL
bM:
	m.StepsLeft = b - 1
	eJ = Fn7537(m, o, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bS
	}
	aw = eJ
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(T))) = aw
	goto bP
bR:
	bw = bu
	goto k
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(c+72)))
	ay = base.B2i32(eY == 0)
	goto al
am:
	if ay == 0 {
		goto bT
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	bA = base.B2i32(bz&16 == 0)
	if bz&16 == 0 {
		s = by
		bN = bA
		goto ar
	}
	bB = by
	bC = bA
bU:
	e1 = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	j = e1
	az = bC
	goto an
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bB = e0
	bC = U
	goto bU
ao:
	m.StepsLeft = b - 1
	Fn6213(m, c, j)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = c
		f = j
		g = az
		h = 8
		goto a
	}
	goto ap
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(c+100)))
	r = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bD-r < j {
		b0 = c
		b1 = j
		b2 = r
		goto aQ
	}
	bE = c + 92
	aA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if aA < j {
		goto bV
	}
	bH = r
	bI = aA
bW:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = j + bH
	bJ = bI - j
	*(*int32)(unsafe.Add(a, uint32(bE))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = bK + 16
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if e6&32 != 0 {
		goto bX
	}
	V = bL
bY:
	if j == 0 {
		aB = c
		aC = j
		aD = V
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	bM = bJ + e8
	base.MemoryCopy(m, bM, V, j)
	aB = bM
	aC = j
	aD = V
	goto i
bV:
	if r != 0 {
		goto bZ
	}
b0:
	e5 = *(*int32)(unsafe.Add(a, uint32(c+100)))
	bG = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bH = bG
	bI = e5 - bG
	goto bW
bZ:
	bF = *(*int32)(unsafe.Add(a, uint32(c+88)))
	base.MemoryCopy(m, bD+bF-r, bF+aA, r)
	goto b0
bX:
	e7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	V = e7
	goto bY
as:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	bO = s + 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fa&32 != 0 {
		goto b1
	}
	bP = bO
b2:
	fc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	W = fc
	X = bP
	goto at
b1:
	fb = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = fb
	goto b2
au:
	m.StepsLeft = b - 1
	Fn6219(m, X, W, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		e = c
		f = W
		g = X
		h = 9
		goto a
	}
	goto av
aw:
	bQ = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bQ
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = fg
	goto ax
ay:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
az:
	m.StepsLeft = b - 1
	Fn5100(m, t)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = t
		f = A
		g = B
		h = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fm = *(*int32)(unsafe.Add(a, _consts[54]))
	Y = fm
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = Y
		f = aE
		g = aF
		h = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aH = 0
	fr = m.G1
	if fr == 2 {
		goto b3
	}
	bU = aH
	bV = aH
b4:
	fy = m.G1
	if fy == 2 {
		goto b5
	}
	bW = aH
b6:
	fF = m.G1
	if fF == 0 {
		goto b7
	}
	aJ = bU
	aK = bV
b8:
	fH = m.G1
	bY = 0
	if base.B2i32(fH == bY)|base.B2i32(bW == bY) != 0 {
		goto b9
	}
ca:
	fJ = m.G1
	if fJ == 0 {
		goto cb
	}
m:
	fT = m.G1
	if fT == 1 {
		e = aG
		f = Z
		g = aa
		h = 12
		goto a
	}
	goto aK
b3:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bT)))
	fx = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = fx
	bV = fw
	goto b4
cc:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aK
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aJ
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	goto m
b5:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bW = fE
	goto b6
b7:
	fG = m.G0
	aI = fG - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bX = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bX
	aJ = bX
	aK = aI
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn10059(m, aJ)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto cc
	}
	goto ca
cb:
	m.G0 = aK + 16
	goto m
aL:
	fV = *(*int32)(unsafe.Add(a, _consts[54]))
	ab = fV
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = ab
		f = Z
		g = aa
		h = 13
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	f0 = *(*int32)(unsafe.Add(a, _consts[54]))
	aL = f0
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4959(m, aL, 16901886, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = aL
		f = b1
		g = b2
		h = 14
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6348(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cC, cD, cE, cF, cG, D, cH, cI, cJ, cK, cL, cM, d, bB, z int32
	var ah, v, bC, cN, cO, cP, cQ, cR, cS, cT, e, cU, cV, bD, E, A int32
	var cW, ai, P, aT, cX, bE, aU, cY, bF, cZ, c0, aj, bG, ak, p, w int32
	var c1, bH, c2, aV, n, c3, c4, bI, c5, al, c6, c7, am, c8, bJ, an int32
	var aW, Q, B, c9, da, db, R, dc, ao, dd, de, bK, aX, bL, df, dg int32
	var S, ap, dh, T, di, dj, dk, dl, dm, F, dn, do, dp, dq, dr, ds int32
	var aq, ar, as, bM, aY, bN, dt, du, dv, dw, dx, dy, dz, aZ, dA, dB int32
	var bO, at, au, dC, bP, dD, dE, U, dF, dG, bQ, bR, dH, dI, bS, dJ int32
	var av, dK, bT, dL, bU, dM, dN, bV, dO, bW, a0, dP, bX, bY, dQ, dR int32
	var dS, dT, dU, dV, G, dW, dX, dY, bZ, dZ, a1, d0, l, a2, c, d1 int32
	var a3, b0, aw, o, d2, a4, ax, V, a5, d3, b1, d4, d5, d6, a6, W int32
	var b2, b3, d7, b4, d8, H, X, I, d9, b5, ea, eb, ec, ed, ee, a7 int32
	var ef, eg, eh, ay, a8, az, ei, ej, ek, el, em, en, eo, a9, ep, b6 int32
	var eq, er, es, b7, et, eu, b8, ev, ew, ex, ey, ez, eA, ba, eB, eC int32
	var eD, b9, eE, aA, eF, eG, eH, eI, J, bb, x, y, eJ, ca, cb, Y int32
	var eK, eL, eM, Z, eN, aB, eO, eP, cc, bc, cd, eQ, eR, aC, aD, eS int32
	var aa, eT, eU, eV, eW, eX, K, eY, eZ, e0, e1, e2, e3, aE, aF, aG int32
	var ce, bd, cf, e4, e5, e6, e7, e8, e9, fa, be, fb, fc, cg, ch, aH int32
	var fd, ci, fe, ff, ab, fg, fh, cj, ck, fi, fj, cl, fk, aI, fl, fm int32
	var fn, fo, fp, cm, fq, fr, cn, co, fs, ft, fu, fv, fw, fx, L, fy int32
	var fz, fA, fB, fC, q, r, s, t, u, fD, N, ac, ad, ae, af, fE int32
	var fF, fG, cp, bf, bg, bh, bi, fH, fI, aJ, fJ, fK, fL, cq, bj, bk int32
	var bl, aK, fM, fN, aL, fO, fP, fQ, fR, fS, fT, bm, fU, fV, fW, aM int32
	var bn, bo, fX, fY, fZ, f0, f1, f2, f3, bp, f4, cr, f5, f6, bq, f7 int32
	var cs, f8, f9, ct, cu, ga, gb, gc, gd, ge, gf, br, gg, gh, gi, gj int32
	var gk, cv, bs, bt, bu, bv, gl, gm, aN, gn, gp, gq, aO, aP, ag, aQ int32
	var aR, gr, gs, gt, cw, bw, bx, by, bz, gu, gv, aS, gw, gx, gy, cx int32
	var cy, cz, cA, cB, gz, gA, bA, gB, gC, gD, f, g, h, i, j, k int32
	var gE, gF, gG, gH, gI, gJ, O, gK, gL, gM int32
	_ = es
	C = 0
	cC = m.G1
	if cC == 2 {
		goto o
	}
	d = l0
	bB = C
	z = C
	ah = C
	v = C
	bC = C
p:
	cN = m.G1
	if cN == 2 {
		goto q
	}
	e = C
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	E = bB
	A = bC
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	P = E
	aT = ah
v:
	cX = m.G1
	if P != 0 {
		goto w
	}
	bE = 1
x:
	aU = 0
	cY = m.G1
	if base.B2i32(cY == aU)|base.B2i32(e == aU) != 0 {
		goto y
	}
	bF = aU
z:
	if bF != 0 {
		goto A
	}
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	ak = P
	p = z
	w = aT
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	aV = ak
	n = v
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	al = aV
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	am = al
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	Q = am
	B = w
L:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	R = d
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	S = R
	ap = Q
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	a1 = ap
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	l = S
	a2 = a1
	c = B
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	aw = a2
	o = p
V:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	V = aw
	a5 = n
X:
	d3 = m.G1
	if V != 0 {
		goto Y
	}
	b1 = 1
Z:
	if b1 != 0 {
		goto aa
	}
ab:
	d6 = m.G1
	if d6 == 0 {
		goto ac
	}
	H = V
	X = o
	I = a5
ad:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	aA = l
af:
	eF = m.G1
	if eF == 0 {
		goto ag
	}
ah:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	eI = m.G1
	if eI == 0 {
		q = aA
		r = H
		s = X
		t = c
		u = I
		goto b
	}
	J = aA
	bb = H
	x = X
	y = I
e:
	eJ = m.G1
	if eJ == 0 {
		goto ak
	}
	Y = bb
al:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	Z = J
an:
	eN = m.G1
	if eN == 0 {
		goto ao
	}
	aC = Z
	aD = Y
ap:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	fC = m.G1
	if fC == 0 {
		goto as
	}
at:
	q = aC
	r = aD
	s = x
	t = c
	u = y
b:
	fD = m.G1
	if fD == 0 {
		goto au
	}
	N = q
	ac = r
	ad = s
	ae = t
	af = u
c:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	fG = m.G1
	if fG == 0 {
		goto ax
	}
	cp = N
	bf = ac
	bg = ad
	bh = ae
	bi = af
ay:
	fH = m.G1
	if fH == 0 {
		goto az
	}
	aJ = cp
aA:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	fL = m.G1
	if fL == 0 {
		goto aD
	}
	cq = aJ
	bj = bf
	bk = bg
	bl = bh
	aK = bi
aE:
	fM = m.G1
	if fM == 0 {
		goto aF
	}
	aL = cq
aG:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	gk = m.G1
	if gk == 0 {
		goto aJ
	}
	cv = aL
	bs = bj
	bt = bk
	bu = bl
	bv = aK
aK:
	gl = m.G1
	if gl == 0 {
		goto aL
	}
	aN = cv
aM:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
aO:
	gq = m.G1
	if gq == 0 {
		goto aP
	}
	aO = aN
	aP = bs
	ag = bt
	aQ = bu
	aR = bv
f:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gt = m.G1
	if gt == 0 {
		goto aS
	}
	cw = aO
	bw = aP
	bx = ag
	by = aQ
	bz = aR
aT:
	gu = m.G1
	if gu == 0 {
		goto aU
	}
	aS = cw
aV:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
aX:
	gy = m.G1
	if gy == 0 {
		goto aY
	}
	cx = aS
	cy = bw
	cz = bx
	cA = by
	cB = bz
aZ:
	gz = m.G1
	if gz == 0 {
		goto a0
	}
	bA = cx
a1:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	gD = m.G1
	if gD == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cH
	bB = cM
	z = cI
	ah = cJ
	v = cK
	bC = cL
	goto p
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = k
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 24
	m.StepsLeft = b
	return 0
q:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	e = cT
	goto r
s:
	cV = m.G0
	bD = cV - 144
	m.G0 = bD
	E = base.B2i32(d == 0)
	A = bD
	goto t
u:
	if E != 0 {
		N = d
		ac = E
		ad = z
		ae = ah
		af = v
		goto c
	}
	if d&3 != 0 {
		N = d
		ac = E
		ad = z
		ae = ah
		af = v
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&2048 != 0 {
		N = d
		ac = E
		ad = z
		ae = ai
		af = v
		goto c
	}
	P = base.B2i32(ai&16415 != 16389)
	aT = ai
	goto v
w:
	bE = cX
	goto x
y:
	bF = bE
	goto z
A:
	m.StepsLeft = b - 1
	Fn9432(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = d
		g = P
		h = z
		i = aT
		j = v
		k = 0
		goto a
	}
	goto B
C:
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		cp = d
		bf = P
		bg = z
		bh = aj
		bi = v
		goto ay
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	ak = base.B2i32(bG < 0)
	p = bG
	w = aj
	goto D
E:
	if ak != 0 {
		q = d
		r = ak
		s = p
		t = w
		u = v
		goto b
	}
	bH = w + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	aV = bH
	n = c2
	goto F
G:
	m.StepsLeft = b - 1
	c4 = Fn12327(m, p, A)
	a = m.M
	b = m.StepsLeft
	bI = 1
	c5 = m.G1
	if c5 == bI {
		f = d
		g = aV
		h = p
		i = w
		j = n
		k = bI
		goto a
	}
	al = c4
	goto H
I:
	if al < 0 {
		cq = d
		bj = al
		bk = p
		bl = w
		aK = n
		goto aE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	am = base.B2i32(c7&61440 != 49152)
	goto J
K:
	if am != 0 {
		l = d
		a2 = am
		c = w
		goto T
	}
	bJ = w + 12
	an = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an & -2
	aW = an & 2
	if aW != 0 {
		q = d
		r = aW
		s = p
		t = an
		u = n
		goto b
	}
	Q = aW
	B = an
	goto L
M:
	m.StepsLeft = b - 1
	da = Fn6227(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = d
		g = Q
		h = p
		i = B
		j = n
		k = 2
		goto a
	}
	R = da
	goto N
O:
	if R == 0 {
		q = R
		r = Q
		s = p
		t = B
		u = n
		goto b
	}
	ao = R + 16
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dd == 0 {
		q = ao
		r = Q
		s = p
		t = B
		u = n
		goto b
	}
	de = m.G0
	bK = 16
	aX = de - bK
	m.G0 = aX
	m.StepsLeft = b - 1
	bL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bL
	df = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	*(*int32)(unsafe.Add(a, uint32(df+144))) = 2
	m.G0 = aX + bK
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	S = ao
	ap = dg
	goto P
Q:
	T = 0
	di = m.G1
	if di == 2 {
		goto a5
	}
	aq = ap
	ar = A
	as = T
	bM = T
	aY = T
	bN = T
a6:
	dt = m.G1
	if dt == 2 {
		goto a7
	}
	aZ = T
a8:
	dA = m.G1
	if dA == 0 {
		goto a9
	}
	at = bM
	au = bN
ba:
	dC = m.G1
	bP = 0
	if base.B2i32(dC == bP)|base.B2i32(aZ == bP) != 0 {
		goto bb
	}
	U = as
bc:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto bd
	}
	bQ = base.B2i32(U == 2)
be:
	if bQ != 0 {
		goto bf
	}
	bR = 1
bg:
	if bR == 0 {
		a0 = at
		goto g
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aZ == 1) != 0 {
		goto bh
	}
	av = aY
bi:
	dK = m.G1
	if dK == 0 {
		goto bj
	}
	bW = at
bk:
	a0 = bW
g:
	dP = m.G1
	if dP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		f = S
		g = ap
		h = p
		i = B
		j = n
		k = 3
		goto a
	}
	a1 = bZ
	goto R
a5:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 24
	dm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	do = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aq = dn
	ar = ds
	as = do
	bM = dp
	aY = dr
	bN = dq
	goto a6
i:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bY
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aY
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	bZ = 0
	goto h
a7:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aZ = dz
	goto a8
a9:
	dB = m.G0
	bO = dB - 16
	m.G0 = bO
	at = 0
	au = bO
	goto ba
bb:
	m.StepsLeft = b - 1
	dD = Fn8104(m, aq, as)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bX = as
		bY = 0
		goto i
	}
	U = dD
	goto bc
bd:
	bQ = aq
	goto be
bf:
	bR = dF
	goto bg
bh:
	m.StepsLeft = b - 1
	dI = Fn5004(m, U, 19466124)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dJ = m.G1
	if dJ == bS {
		bX = U
		bY = bS
		goto i
	}
	av = dI
	goto bi
bj:
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if ar != 0 {
		goto bm
	}
bn:
	bU = -1
	if bT == bU {
		goto bo
	}
	m.StepsLeft = b - 1
	bV = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bV
	dO = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	*(*int32)(unsafe.Add(a, uint32(dO+144))) = U
	bW = bT
	goto bk
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	goto bn
bo:
	dM = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	dN = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM
	a0 = bU
	goto g
bl:
	m.G0 = au + 16
	bZ = a0
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	q = S
	r = a1
	s = p
	t = B
	u = n
	goto b
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a3 == 0 {
		cv = l
		bs = a2
		bt = a3
		bu = c
		bv = n
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a3 - -64)))
	aw = base.B2i32(b0 == 0)
	o = b0
	goto V
W:
	if aw != 0 {
		J = l
		bb = aw
		x = o
		y = n
		goto e
	}
	a4 = base.B2i32(l == o)
	if l == o {
		J = l
		bb = a4
		x = o
		y = n
		goto e
	}
	if o&3 != 0 {
		aO = l
		aP = a4
		ag = o
		aQ = c
		aR = n
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&2048 != 0 {
		aO = l
		aP = a4
		ag = o
		aQ = c
		aR = ax
		goto f
	}
	V = base.B2i32(ax&16415 != 16389)
	a5 = ax
	goto X
Y:
	b1 = d3
	goto Z
aa:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 4) != 0 {
		goto bp
	}
bq:
	goto ab
bp:
	m.StepsLeft = b - 1
	Fn9432(m, o)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		f = l
		g = V
		h = o
		i = c
		j = a5
		k = 4
		goto a
	}
	goto bq
ac:
	a6 = o + 12
	W = *(*int32)(unsafe.Add(a, uint32(a6)))
	if W == 0 {
		cw = l
		bw = V
		bx = W
		by = c
		bz = a6
		goto aT
	}
	b2 = 16
	b3 = c + b2
	d7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(W+b2))) = d7
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = b4
	*(*int32)(unsafe.Add(a, uint32(l+12))) = W
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	d8 = *(*int32)(unsafe.Add(a, _consts[57]))
	H = d8
	X = W
	I = a6
	goto ad
ae:
	b5 = 2
	ea = m.G1
	if ea == b5 {
		goto br
	}
	ay = l
	a8 = H
	az = b5
bs:
	ei = m.G1
	if ei == 2 {
		goto bt
	}
	a9 = 0
bu:
	ep = m.G1
	b6 = 0
	if base.B2i32(ep == b6)|base.B2i32(a9 == b6) != 0 {
		goto bv
	}
bw:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(a9 == 1) != 0 {
		goto bx
	}
by:
	eu = m.G1
	if eu == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		f = l
		g = H
		h = X
		i = c
		j = I
		k = 5
		goto a
	}
	aA = b9
	goto af
br:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ay = ef
	a8 = eg
	az = eh
	goto bs
k:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b8
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = az
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	b9 = 0
	goto j
bt:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	a9 = eo
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn10561(m, ay)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		b8 = 0
		goto k
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	es = Fn10565(m, ay, a8, az)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	et = m.G1
	if et == b7 {
		b8 = b7
		goto k
	}
	goto by
bz:
	b9 = az
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6223(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aA
		g = H
		h = X
		i = c
		j = I
		k = 6
		goto a
	}
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cb = base.B2i32(ca&34 == 2)
	if ca&34 == 2 {
		cx = J
		cy = cb
		cz = x
		cA = c
		cB = y
		goto aZ
	}
	Y = cb
	goto al
am:
	m.StepsLeft = b - 1
	eL = Fn6227(m, J)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = J
		g = Y
		h = x
		i = c
		j = y
		k = 7
		goto a
	}
	Z = eL
	goto an
ao:
	if Z == 0 {
		q = Z
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	aB = Z + 16
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eO == 0 {
		q = aB
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	eP = m.G0
	cc = 16
	bc = eP - cc
	m.G0 = bc
	m.StepsLeft = b - 1
	cd = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cd
	eQ = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	*(*int32)(unsafe.Add(a, uint32(eQ+144))) = 2
	m.G0 = bc + cc
	eR = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = aB
	aD = eR
	goto ap
aq:
	aa = 0
	eT = m.G1
	if eT == 2 {
		goto bA
	}
	aE = aD
	aF = A
	aG = aa
	ce = aa
	bd = aa
	cf = aa
bB:
	e4 = m.G1
	if e4 == 2 {
		goto bC
	}
	be = aa
bD:
	fb = m.G1
	if fb == 0 {
		goto bE
	}
	ch = ce
	aH = cf
bF:
	fd = m.G1
	ci = 0
	if base.B2i32(fd == ci)|base.B2i32(be == ci) != 0 {
		goto bG
	}
	ab = aG
bH:
	fg = m.G1
	fh = m.G1
	if fh != 0 {
		goto bI
	}
	cj = base.B2i32(ab == 2)
bJ:
	if cj != 0 {
		goto bK
	}
	ck = 1
bL:
	if ck == 0 {
		goto d
	}
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(be == 1) != 0 {
		goto bM
	}
	aI = bd
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
d:
	fr = m.G1
	if fr == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fB = m.G1
	if fB == 1 {
		f = aC
		g = aD
		h = x
		i = c
		j = y
		k = 8
		goto a
	}
	goto ar
bA:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 24
	eX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aE = eY
	aF = e3
	aG = eZ
	ce = e0
	bd = e2
	cf = e1
	goto bB
m:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = co
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bd
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	goto l
bC:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	be = fa
	goto bD
bE:
	fc = m.G0
	cg = fc - 16
	m.G0 = cg
	ch = 0
	aH = cg
	goto bF
bG:
	m.StepsLeft = b - 1
	fe = Fn8104(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		cn = aG
		co = 0
		goto m
	}
	ab = fe
	goto bH
bI:
	cj = aE
	goto bJ
bK:
	ck = fg
	goto bL
bM:
	m.StepsLeft = b - 1
	fj = Fn5004(m, ab, 19466124)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fk = m.G1
	if fk == cl {
		cn = ab
		co = cl
		goto m
	}
	aI = fj
	goto bN
bO:
	fm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aF != 0 {
		goto bQ
	}
bR:
	if fm == -1 {
		goto bS
	}
	m.StepsLeft = b - 1
	cm = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cm
	fq = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	*(*int32)(unsafe.Add(a, uint32(fq+144))) = ab
	goto d
bQ:
	fn = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fn
	goto bR
bS:
	fo = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	fp = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fp))) = fo
	goto d
bP:
	m.G0 = aH + 16
	goto l
as:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto at
au:
	m.G0 = A + 144
	m.StepsLeft = b
	return 2
av:
	m.StepsLeft = b - 1
	Fn5100(m, N)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		f = N
		g = ac
		h = ad
		i = ae
		j = af
		k = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fI = *(*int32)(unsafe.Add(a, _consts[54]))
	aJ = fI
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = aJ
		g = bf
		h = bg
		i = bh
		j = bi
		k = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fN = *(*int32)(unsafe.Add(a, _consts[37]))
	aL = fN
	goto aG
aH:
	fP = m.G1
	if fP == 2 {
		goto bT
	}
	aM = 16796410
	bn = aL
	bo = aK
bU:
	fX = m.G1
	if fX == 2 {
		goto bV
	}
	bp = 0
bW:
	f4 = m.G1
	cr = 0
	if base.B2i32(f4 == cr)|base.B2i32(bp == cr) != 0 {
		goto bX
	}
	bq = aM
bY:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(bp == 1) != 0 {
		goto bZ
	}
b0:
	f9 = m.G1
	if f9 == 0 {
		goto b1
	}
b2:
	gj = m.G1
	if gj == 1 {
		f = aL
		g = bj
		h = bk
		i = bl
		j = aK
		k = 11
		goto a
	}
	goto aI
bT:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(bm)))
	fV = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aM = fU
	bn = fV
	bo = fW
	goto bU
n:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = cu
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ct
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bo
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 12
	goto b2
bV:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bp = f3
	goto bW
bX:
	m.StepsLeft = b - 1
	f5 = Fn5093(m, aM, bn, bo)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		ct = aM
		cu = 0
		goto n
	}
	bq = f5
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5130(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f8 = m.G1
	if f8 == cs {
		ct = bq
		cu = cs
		goto n
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gm = *(*int32)(unsafe.Add(a, _consts[54]))
	aN = gm
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, aN, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		f = aN
		g = bs
		h = bt
		i = bu
		j = bv
		k = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn5100(m, ag)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = aO
		g = aP
		h = ag
		i = aQ
		j = aR
		k = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gv = *(*int32)(unsafe.Add(a, _consts[54]))
	aS = gv
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, aS, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = aS
		g = bw
		h = bx
		i = by
		j = bz
		k = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	gA = *(*int32)(unsafe.Add(a, _consts[54]))
	bA = gA
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4959(m, bA, 16862983, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bA
		g = cy
		h = cz
		i = cA
		j = cB
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dn, do, dp, dq, dr, z, ds, dt, du, dv, dw, dx, dy, A, F int32
	var c, b0, b1, aS, b2, dz, dA, dB, dC, dD, dE, dF, f, dG, dH, b3 int32
	var ag, ah, t, dI, dJ, aT, L, b4, b5, N, ai, d, aU, O, dK, dL int32
	var b6, dM, dN, b7, g, dO, aV, dP, aW, aj, b8, aX, P, aY, dQ, b9 int32
	var dR, dS, dT, dU, dV, dW, dX, w, dY, dZ, d0, d1, d2, d3, d4, ca int32
	var d5, cb, d6, d7, d8, cc, d9, ea, cd, ce, eb, ec, ed, ee, ef, eg int32
	var cf, eh, ei, ej, ek, el, cg, ch, em, h, en, eo, Q, ci, ep, eq int32
	var er, aZ, es, cj, et, ak, eu, ev, ck, x, a0, a1, ew, ex, ey, cl int32
	var y, a2, ez, R, eA, eB, eC, eD, cm, eE, eF, cn, al, co, cp, cq int32
	var am, an, S, eG, ao, eH, eI, eJ, eK, eL, ap, eM, eN, eO, eP, B int32
	var cr, cs, ct, eQ, eR, eS, eT, eU, eV, eW, aq, eX, a3, ar, T, a4 int32
	var eY, cu, cv, a5, as, eZ, cw, a6, e0, cx, e1, e2, a7, e3, e4, cy int32
	var e5, cz, cA, cB, at, e6, e7, U, e8, e9, cC, fa, a8, fb, a9, fc int32
	var fd, ba, bb, bc, bd, fe, ff, fg, fh, fi, fj, au, fk, fl, fm, fn int32
	var fo, cD, fp, fq, be, cE, fr, cF, cG, e, C, i, s, fs, bf, V int32
	var ft, cH, fu, fv, fw, G, av, bg, D, aw, fx, cI, fy, W, fz, fA int32
	var fB, bh, fC, cJ, bi, fD, ax, fE, bj, fF, fG, fH, fI, fJ, ay, fK int32
	var fL, fM, fN, j, bk, bl, cK, fO, fP, fQ, fR, fS, fT, fU, X, fV int32
	var Y, fW, fX, az, aA, cL, cM, fY, cN, fZ, f0, f1, cO, H, f2, f3 int32
	var f4, cP, f5, bm, f6, I, Z, f7, f8, f9, cQ, cR, ga, gb, bn, gc int32
	var gd, ge, aB, aC, aD, gf, gg, gh, gi, gj, gk, aE, gl, gm, gn, cS int32
	var gp, cT, bo, aF, gq, cU, gr, gs, gt, gu, gv, bp, gw, gx, gy, u int32
	var v, bq, gz, gA, gB, gC, gD, gE, gF, aG, gG, cV, gH, gI, cW, br int32
	var cX, gJ, cY, gK, bs, cZ, c0, gL, aH, c1, c2, bt, bu, gM, c3, gN int32
	var gO, bv, gP, c4, c5, aI, gQ, gR, gS, gT, aJ, aK, gU, c6, gV, gW int32
	var c7, c8, c9, gX, gY, bw, gZ, g0, g1, bx, by, bz, bA, g2, g3, g4 int32
	var g5, g6, g7, bB, g8, g9, ha, bC, hb, bD, hc, aa, aL, aM, aN, aO int32
	var aP, hd, da, he, hf, hg, hh, hi, bE, hj, hk, hl, aQ, bF, bG, hm int32
	var hn, ho, hp, hq, hr, hs, bH, ht, db, hu, hv, bI, hw, dc, hx, hy int32
	var dd, de, hz, hA, hB, hC, hD, hE, bJ, hF, hG, hH, hI, hJ, ab, ac int32
	var J, ad, ae, af, hK, hL, hM, df, bK, bL, bM, bN, bO, hN, hO, aR int32
	var hP, hQ, hR, bP, bQ, bR, bS, bT, bU, hS, bV, hT, hU, hV, hW, hX int32
	var dg, hY, hZ, dh, di, h0, h1, h2, h3, h4, h5, h6, dj, h7, h8, bW int32
	var dk, bX, bY, h9, dl, ia, ib, ic, id, ie, ig, ih, ii, dm, ij, ik int32
	var il, im, in, io, bZ, ip, iq, ir, k, l, n, o, p, q, r, is int32
	var it, iu, iv, iw, ix, E, iy, iz, iA int32
	_ = eB
	K = 0
	dn = m.G1
	if dn == 2 {
		goto s
	}
	A = l0
	F = l1
	c = l2
	b0 = K
	b1 = K
	aS = K
	b2 = K
t:
	dz = m.G1
	if dz == 2 {
		goto u
	}
	f = K
v:
	dG = m.G1
	if dG == 0 {
		goto w
	}
	ag = b0
	ah = b1
	t = b2
x:
	dI = m.G1
	if dI == 0 {
		goto y
	}
	N = A
	ai = F
	d = ag
	aU = ah
	O = aS
z:
	dK = m.G1
	if dK|ai == 0 {
		g = N >> 1
		goto A
	}
	dL = m.G1
	b6 = 0
	if base.B2i32(dL == b6)|base.B2i32(f == b6) != 0 {
		goto B
	}
	b7 = ai
C:
	g = b7
A:
	dO = m.G1
	if dO != 0 {
		goto D
	}
	aV = d & -3
E:
	dP = m.G1
	if dP == 0 {
		goto F
	}
	aX = aV
	P = aU
	aY = O
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	h = aX
I:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto J
	}
	Q = base.B2i32(h != 2)
K:
	if Q != 0 {
		goto L
	}
	ci = 1
M:
	if ci != 0 {
		goto N
	}
	cj = P
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	x = d
	a0 = cj
	a1 = Q
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
S:
	ey = m.G1
	if ey == 0 {
		goto T
	}
	y = a0
	a2 = a1
U:
	ez = m.G1
	if ez == 0 {
		goto V
	}
	R = a2
W:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	cp = x
	cq = y
aa:
	am = cp
	an = cq
	S = R
k:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	fo = m.G1
	if fo == 0 {
		goto ad
	}
	cF = am
	cG = an
ae:
	e = h
	C = cF
	i = cG
	s = S
b:
	fs = m.G1
	if fs == 0 {
		goto af
	}
	V = C
ag:
	ft = m.G1
	if V != 0 {
		goto ah
	}
	cH = 1
ai:
	if cH != 0 {
		goto aj
	}
ak:
	fw = m.G1
	if fw == 0 {
		goto al
	}
	bg = g
	D = c
	aw = V
am:
	fx = m.G1
	if fx == 0 {
		goto an
	}
	W = bg
ao:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
	bh = aw
aq:
	fC = m.G1
	if fC == 0 {
		bo = W
		aF = bh
		goto ar
	}
	cJ = W
	bi = bh
as:
	fD = m.G1
	if fD != 0 {
		goto at
	}
	ax = t + 20
au:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
	cT = bi
aw:
	bo = ax
	aF = cT
ar:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	bD = e
ay:
	hc = m.G1
	if hc == 0 {
		goto az
	}
	aa = bD
	aL = bo
	aM = D
	aN = aF
	aO = i
	aP = s
l:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	hJ = m.G1
	if hJ == 0 {
		goto aC
	}
	ab = aa
	ac = aL
	J = aM
	ad = aN
	ae = aO
	af = aP
d:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	hM = m.G1
	if hM == 0 {
		goto aF
	}
	df = ab
	bK = ac
	bL = J
	bM = ad
	bN = ae
	bO = af
aG:
	hN = m.G1
	if hN == 0 {
		goto aH
	}
	aR = df
aI:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 12) != 0 {
		goto aJ
	}
aK:
	hR = m.G1
	if hR == 0 {
		goto aL
	}
	bP = aR
	bQ = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
aM:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(f == 13) != 0 {
		goto aN
	}
aO:
	in = m.G1
	if in == 0 {
		goto aP
	}
	bZ = bP
aQ:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
aS:
	ir = m.G1
	if ir == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 28
	dr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	du = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = ds
	F = dy
	c = dt
	b0 = du
	b1 = dv
	aS = dw
	b2 = dx
	goto t
a:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = r
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 28
	m.StepsLeft = b
	return 0
u:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	f = dF
	goto v
w:
	dH = m.G0
	b3 = dH - 32
	m.G0 = b3
	ag = base.B2i32(A <= 0)
	ah = 1
	t = b3
	goto x
y:
	if ag != 0 {
		aa = A
		aL = F
		aM = c
		aN = ag
		aO = ah
		aP = aS
		goto l
	}
	if A != 1 {
		goto aU
	}
	aT = 2
	L = ah
aV:
	b4 = base.B2i32(L == 0)
	if L == 0 {
		aa = A
		aL = F
		aM = c
		aN = aT
		aO = L
		aP = b4
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	N = b5
	ai = base.B2i32(b5&1 == 0)
	d = aT
	aU = L
	O = b4
	goto z
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aT = dJ
	L = base.B2i32(A == 2)
	goto aV
B:
	m.StepsLeft = b - 1
	dM = Fn7322(m, N)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = N
		l = ai
		n = c
		o = d
		p = aU
		q = O
		r = 0
		goto a
	}
	b7 = dM
	goto C
D:
	aV = N
	goto E
F:
	if aV == 0 {
		goto aW
	}
	aW = 1
	if d&aW != 0 {
		goto aX
	}
	aj = 6
	b8 = base.B2i32(d == aj)
	if d == aj {
		e = aj
		C = d
		i = aW
		s = b8
		goto b
	}
	aX = aj
	P = aW
	aY = b8
	goto G
aW:
	e = d
	C = d
	i = 0
	s = O
	goto b
aX:
	e = d
	C = d
	i = d >> 1
	s = O
	goto b
H:
	b9 = 0
	dR = m.G1
	if dR == 2 {
		goto aY
	}
	w = d
aZ:
	dY = m.G1
	if dY == 2 {
		goto a0
	}
	ca = b9
a1:
	d5 = m.G1
	if d5 != 0 {
		goto a2
	}
	cb = base.B2i32(w == 0)
a3:
	d6 = m.G1
	if d6 == 0 {
		goto a4
	}
a5:
	d8 = m.G1
	cc = 0
	if base.B2i32(d8 == cc)|base.B2i32(ca == cc) != 0 {
		goto a6
	}
	cd = w
a7:
	ce = cd
a8:
	eb = m.G1
	if eb == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ch = 1
	em = m.G1
	if em == ch {
		k = aX
		l = g
		n = c
		o = d
		p = P
		q = aY
		r = ch
		goto a
	}
	h = cg
	goto I
aY:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	w = dX
	goto aZ
ba:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + cf
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = w
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + cf
	cg = 0
	goto m
a0:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ca = d4
	goto a1
a2:
	cb = b9
	goto a3
a4:
	if cb != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d7&31 == 5 {
		ce = w
		goto a8
	}
n:
	goto a5
a6:
	m.StepsLeft = b - 1
	d9 = Fn7540(m, w, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto ba
	}
	cd = d9
	goto a7
a9:
	cg = ce
	goto m
J:
	Q = aY
	goto K
L:
	ci = en
	goto M
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 2) != 0 {
		goto bb
	}
	aZ = P
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	cj = aZ
	goto O
bb:
	m.StepsLeft = b - 1
	eq = Fn7322(m, d)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		k = h
		l = g
		n = c
		o = d
		p = P
		q = Q
		r = 2
		goto a
	}
	aZ = eq
	goto bc
bd:
	e = d
	C = d
	i = aZ
	s = Q
	goto b
P:
	ak = g - 1
	eu = base.B2i32(3 < uint32(ak))
	if 3 < uint32(ak) {
		goto be
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[58])))
	ck = ev
bf:
	x = ck
	a0 = ak
	a1 = eu
	goto Q
be:
	ck = 256
	goto bf
R:
	m.StepsLeft = b - 1
	Fn9432(m, h)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		k = h
		l = g
		n = c
		o = x
		p = a0
		q = a1
		r = 3
		goto a
	}
	goto S
T:
	cl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = cl
	a2 = base.B2i32(cl <= x)
	goto U
V:
	if a2 != 0 {
		R = x + 1
		goto W
	}
	am = x
	an = y
	S = y
	goto k
X:
	m.StepsLeft = b - 1
	eB = Fn9391(m, h, R)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		k = h
		l = g
		n = c
		o = x
		p = y
		q = R
		r = 4
		goto a
	}
	goto Y
Z:
	cm = h + 16
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if eE&32 != 0 {
		goto bg
	}
	cn = cm
bh:
	al = x - y
	if al == 0 {
		am = al
		an = y
		S = R
		goto k
	}
	co = cn + y
	base.MemoryFill(m, co, int32(0), al)
	cp = al
	cq = co
	goto aa
bg:
	eF = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = eF
	goto bh
ab:
	ao = 0
	eH = m.G1
	if eH == 2 {
		goto bi
	}
	B = h
	cr = ao
	cs = ao
	ct = ao
bj:
	eQ = m.G1
	if eQ == 2 {
		goto bk
	}
	aq = ao
bl:
	eX = m.G1
	if eX == 0 {
		goto bm
	}
	ar = cr
	T = cs
	a4 = ct
bn:
	eY = m.G1
	if eY == 0 {
		goto bo
	}
	a5 = ar
	as = a4
bp:
	eZ = m.G1
	if as != 0 {
		goto bq
	}
	cw = 1
br:
	a6 = 0
	e0 = m.G1
	if base.B2i32(e0 == a6)|base.B2i32(aq == a6) != 0 {
		goto bs
	}
	cx = a6
bt:
	if cx != 0 {
		goto bu
	}
	a7 = a5
bv:
	e3 = m.G1
	if e3 == 0 {
		goto bw
	}
	cz = a7
	cA = as
bx:
	cB = cz
	at = cA
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	U = cB
bA:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aq == 1) != 0 {
		goto bB
	}
	a8 = T
bC:
	fb = m.G1
	if fb != 0 {
		goto bD
	}
	a9 = a8 - U
bE:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aq == 2) != 0 {
		goto bF
	}
e:
	fn = m.G1
	if fn == 1 {
		k = h
		l = g
		n = c
		o = am
		p = an
		q = S
		r = 5
		goto a
	}
	goto ac
bi:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ap)))
	eN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	B = eM
	cr = eP
	cs = eN
	ct = eO
	goto bj
f:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bd
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bc
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	goto e
bk:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	aq = eW
	goto bl
bm:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a3&8192 != 0 {
		goto e
	}
	ar = a3
	T = base.B2i32(uint32(a3&532676608) < 12582912)
	a4 = 1
	goto bn
bo:
	if T != 0 {
		cB = ar
		at = a4
		goto by
	}
	cu = 127
	cv = int32(uint32(ar)>>22) & cu
	a5 = cv
	as = base.B2i32(cv != cu)
	goto bp
bq:
	cw = eZ
	goto br
bs:
	cx = cw
	goto bt
bu:
	m.StepsLeft = b - 1
	e1 = Fn4484(m, B)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		ba = a5
		bb = T
		bc = as
		bd = 0
		goto f
	}
	a7 = e1
	goto bv
bw:
	m.StepsLeft = b - 1
	e4 = Fn4491(m, a7)
	a = m.M
	b = m.StepsLeft
	cy = e4 + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = e5
	goto bx
bz:
	e7 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = e7
	goto bA
bB:
	m.StepsLeft = b - 1
	e9 = Fn9383(m, B)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fa = m.G1
	if fa == cC {
		ba = U
		bb = T
		bc = at
		bd = cC
		goto f
	}
	a8 = e9
	goto bC
bD:
	a9 = a8
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn9378(m, B, U, a9, at)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		ba = U
		bb = a9
		bc = at
		bd = 2
		goto f
	}
	goto e
ad:
	cD = h + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fp&32 != 0 {
		goto bG
	}
	be = cD
bH:
	cE = be + S - 1
	fr = 17
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(fr)
	cF = cE
	cG = be
	goto ae
bG:
	fq = *(*int32)(unsafe.Add(a, uint32(cD)))
	be = fq
	goto bH
af:
	if c == 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	if c&3 != 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&2048 != 0 {
		ab = e
		ac = g
		J = c
		ad = bf
		ae = i
		af = s
		goto d
	}
	V = base.B2i32(bf&16415 != 16389)
	goto ag
ah:
	cH = ft
	goto ai
aj:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 6) != 0 {
		goto bI
	}
bJ:
	goto ak
bI:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		k = e
		l = g
		n = c
		o = V
		p = i
		q = s
		r = 6
		goto a
	}
	goto bJ
al:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G == 0 {
		df = e
		bK = g
		bL = G
		bM = V
		bN = i
		bO = s
		goto aG
	}
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 0 {
		bP = e
		bQ = g
		bR = G
		bS = av
		bT = i
		bU = s
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 3216
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 8
	bg = base.B2i32(e == 0)
	D = G
	aw = av
	goto am
an:
	if bg != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	fy = base.B2i32(cI&31 == 5)
	if cI&31 == 5 {
		cJ = fy
		bi = aw
		goto as
	}
o:
	W = t + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	fA = Fn10075(m, D, 3216, W, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		k = e
		l = W
		n = D
		o = aw
		p = i
		q = s
		r = 7
		goto a
	}
	bh = fA
	goto aq
at:
	ax = cJ
	goto au
av:
	bj = 0
	fF = m.G1
	if fF == 2 {
		goto bK
	}
	j = e
	bk = 3215
	bl = ax
	cK = bj
bL:
	fO = m.G1
	if fO == 2 {
		goto bM
	}
	X = bj
bN:
	fV = m.G1
	if fV != 0 {
		goto bO
	}
	Y = base.B2i32(j == 0)
bP:
	fW = m.G1
	fX = m.G1
	if fX != 0 {
		goto bQ
	}
	if Y != 0 {
		I = j
		Z = Y
		goto g
	}
	if j&3 != 0 {
		I = j
		Z = Y
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az&2048 != 0 {
		I = j
		Z = az
		goto g
	}
	aA = az
	cL = base.B2i32(az&16415 != 16389)
bR:
	if cL != 0 {
		goto bS
	}
	cM = 1
bT:
	if cM != 0 {
		goto bU
	}
	H = aA
bV:
	f2 = m.G1
	if f2 == 0 {
		goto bW
	}
bX:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(X == 1) != 0 {
		goto bY
	}
	bm = j
bZ:
	f6 = m.G1
	if f6 == 0 {
		goto b0
	}
	I = bm
	Z = H
g:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(X == 2) != 0 {
		goto b1
	}
b2:
	f9 = m.G1
	if f9 == 0 {
		goto b3
	}
	cQ = I
	cR = Z
b4:
	ga = m.G1
	if ga == 0 {
		goto b5
	}
	bn = cQ
b6:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(X == 3) != 0 {
		goto b7
	}
b8:
	ge = m.G1
	if ge == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gp = m.G1
	if gp == 1 {
		k = e
		l = ax
		n = D
		o = bi
		p = i
		q = s
		r = 8
		goto a
	}
	cT = cS
	goto aw
bK:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ay)))
	fL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	j = fK
	bk = fL
	bl = fM
	cK = fN
	goto bL
c:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aD
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	cS = 0
	goto p
bM:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	X = fU
	goto bN
bO:
	Y = cK
	goto bP
bQ:
	aA = Y
	cL = bj
	goto bR
bS:
	cM = fW
	goto bT
bU:
	fY = m.G1
	cN = 0
	if base.B2i32(fY == cN)|base.B2i32(X == cN) != 0 {
		goto ca
	}
cb:
	f0 = m.G1
	if f0 != 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	cO = f1
cd:
	H = cO
	goto bV
ca:
	m.StepsLeft = b - 1
	Fn9432(m, j)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		aB = j
		aC = aA
		aD = 0
		goto c
	}
	goto cb
cc:
	cO = aA
	goto cd
bW:
	if H&524288 != 0 {
		cQ = j
		cR = H
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H | 524288
	goto bX
bY:
	m.StepsLeft = b - 1
	f4 = Fn5174(m, bk, bl, 3209, j)
	a = m.M
	b = m.StepsLeft
	cP = 1
	f5 = m.G1
	if f5 == cP {
		aB = j
		aC = H
		aD = cP
		goto c
	}
	bm = f4
	goto bZ
b0:
	cS = bm
	goto p
b1:
	m.StepsLeft = b - 1
	Fn5100(m, I)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		aB = I
		aC = Z
		aD = 2
		goto c
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	gb = *(*int32)(unsafe.Add(a, _consts[53]))
	bn = gb
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4959(m, bn, 16861321, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		aB = bn
		aC = cR
		aD = 3
		goto c
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cU = 0
	gr = m.G1
	if gr == 2 {
		goto ce
	}
	u = aF
	v = e
	bq = D
cf:
	gz = m.G1
	if gz == 2 {
		goto cg
	}
	aG = cU
ch:
	gG = m.G1
	if gG != 0 {
		goto ci
	}
	cV = base.B2i32(u < 0)
cj:
	gH = m.G1
	if gH == 0 {
		goto ck
	}
	bt = v
	bu = bq
cl:
	gM = m.G1
	c3 = 0
	if base.B2i32(gM == c3)|base.B2i32(aG == c3) != 0 {
		goto cm
	}
	bv = u
cn:
	gP = m.G1
	if gP == 0 {
		goto co
	}
	c4 = bv
	c5 = bt
	aI = bu
cp:
	gQ = m.G1
	if gQ == 0 {
		goto cq
	}
	aJ = c4
	aK = c5
cr:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(aG == 1) != 0 {
		goto cs
	}
ct:
	gW = m.G1
	if gW == 0 {
		goto cu
	}
	c7 = aJ
	c8 = aK
	c9 = aI
cv:
	gX = m.G1
	if gX == 0 {
		goto cw
	}
	bw = c7
cx:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aG == 2) != 0 {
		goto cy
	}
cz:
	g1 = m.G1
	if g1 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hb = m.G1
	if hb == 1 {
		k = e
		l = bo
		n = D
		o = aF
		p = i
		q = s
		r = 9
		goto a
	}
	bD = bC
	goto ay
ce:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bp)))
	gx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	u = gw
	v = gx
	bq = gy
	goto cf
i:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = bA
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bz
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	bC = 0
	goto h
cg:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	aG = gF
	goto ch
ci:
	cV = cU
	goto cj
ck:
	if cV != 0 {
		c4 = u
		c5 = v
		aI = bq
		goto cp
	}
	gI = base.B2i32(v == 0)
	if v == 0 {
		aH = gI
		goto j
	}
	cW = v & 3
	if cW != 0 {
		aH = cW
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br&31 != 5 {
		aH = br
		goto j
	}
	cX = v + 16
	if br&8192 != 0 {
		goto cB
	}
	cY = cX
cC:
	gK = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bs = cY + gK - 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	c0 = base.B2i32(cZ != 17)
	if cZ != 17 {
		c7 = u
		c8 = bs
		c9 = c0
		goto cv
	}
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(gL)
	aH = c0
j:
	c1 = base.B2i32(1073741823 < uint32(u))
	if c1 == 0 {
		goto cD
	}
	bt = c1
	bu = aH
	goto cl
cB:
	gJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = gJ
	goto cC
cD:
	c2 = 1
	bC = u<<(uint(c2)%32) | c2
	goto h
cm:
	m.StepsLeft = b - 1
	gN = Fn4118(m, u)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		bx = u
		by = bt
		bz = bu
		bA = 0
		goto i
	}
	bv = gN
	goto cn
co:
	bC = bv
	goto h
cq:
	m.StepsLeft = b - 1
	gR = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	aJ = gS
	aK = gT
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5092(m, 16859075, aJ, aK)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gV = m.G1
	if gV == c6 {
		bx = aJ
		by = aK
		bz = aI
		bA = c6
		goto i
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = gY
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4959(m, bw, 16861033, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		bx = bw
		by = c8
		bz = c9
		bA = 2
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.G0 = t + 32
	m.StepsLeft = b
	return bD
aA:
	da = 2
	he = m.G1
	if he == da {
		goto cE
	}
	aQ = aa
	bF = 1
	bG = da
cF:
	hm = m.G1
	if hm == 2 {
		goto cG
	}
	bH = 0
cH:
	ht = m.G1
	db = 0
	if base.B2i32(ht == db)|base.B2i32(bH == db) != 0 {
		goto cI
	}
	bI = aQ
cJ:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bH == 1) != 0 {
		goto cK
	}
cL:
	hy = m.G1
	if hy == 0 {
		goto cM
	}
cN:
	hI = m.G1
	if hI == 1 {
		k = aa
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	goto aB
cE:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bE)))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aQ = hj
	bF = hk
	bG = hl
	goto cF
q:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = de
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dd
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bG
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	goto cN
cG:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bH = hs
	goto cH
cI:
	m.StepsLeft = b - 1
	hu = Fn10703(m, aQ, bF, bG)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		dd = aQ
		de = 0
		goto q
	}
	bI = hu
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5130(m, bI)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hx = m.G1
	if hx == dc {
		dd = bI
		de = dc
		goto q
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5100(m, J)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		k = ab
		l = ac
		n = J
		o = ad
		p = ae
		q = af
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hO = *(*int32)(unsafe.Add(a, _consts[54]))
	aR = hO
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4959(m, aR, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		k = aR
		l = bK
		n = bL
		o = bM
		p = bN
		q = bO
		r = 12
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bV = 0
	hT = m.G1
	if hT == 2 {
		goto cO
	}
	dh = bV
	di = bV
cP:
	h0 = m.G1
	if h0 == 2 {
		goto cQ
	}
	dj = bV
cR:
	h7 = m.G1
	if h7 == 0 {
		goto cS
	}
	bX = dh
	bY = di
cT:
	h9 = m.G1
	dl = 0
	if base.B2i32(h9 == dl)|base.B2i32(dj == dl) != 0 {
		goto cU
	}
cV:
	ib = m.G1
	if ib == 0 {
		goto cW
	}
r:
	im = m.G1
	if im == 1 {
		k = bP
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 13
		goto a
	}
	goto aO
cO:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 8
	hX = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)))
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = hZ
	di = hY
	goto cP
cX:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bY
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bX
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	goto r
cQ:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dj = h6
	goto cR
cS:
	h8 = m.G0
	bW = h8 - 16
	m.G0 = bW
	m.StepsLeft = b - 1
	dk = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dk
	bX = dk
	bY = bW
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn10059(m, bX)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		goto cX
	}
	goto cV
cW:
	m.G0 = bY + 16
	goto r
aP:
	io = *(*int32)(unsafe.Add(a, _consts[54]))
	bZ = io
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4959(m, bZ, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		k = bZ
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 14
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 19360848)
	if R == 19360848 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, F, 19360848)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 19360848)
	if W == 19360848 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn4999(m, am, 19360848)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn6516(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn6516(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn6510(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 19360848 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4999(m, as, 19360848)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR & cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK & cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN & cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn5000(m, L, 16829921)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5000(m, N, 16829921)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[60]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[61]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4959(m, ax, 16986086, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5000(m, ay, 16829921)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 19360848)
	if R == 19360848 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, F, 19360848)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 19360848)
	if W == 19360848 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn4999(m, am, 19360848)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn6516(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn6516(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn6510(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 19360848 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4999(m, as, 19360848)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR | cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK | cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN | cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn5000(m, L, 16829921)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5000(m, N, 16829921)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[60]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[61]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4959(m, ax, 16986086, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5000(m, ay, 16829921)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 19360848)
	if R == 19360848 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, F, 19360848)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 19360848)
	if W == 19360848 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn4999(m, am, 19360848)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn6516(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn6516(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn6510(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 19360848 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4999(m, as, 19360848)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR ^ cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK ^ cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN ^ cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn5000(m, L, 16829921)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5000(m, N, 16829921)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[60]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[61]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4959(m, ax, 16986086, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5000(m, ay, 16829921)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var t, e, c, bl, bm, bn, aE, bo, aF, cP, cQ, cR, cS, cT, cU, cV int32
	var f, cW, cX, bp, cY, bq, aG, g, x, G, cZ, br, bs, c0, y, s int32
	var c1, bt, c2, c3, c4, c5, c6, c7, c8, H, c9, da, db, dc, dd, de int32
	var df, bu, dg, bv, dh, aH, di, bw, bx, dj, dk, dl, dm, dn, do, dp int32
	var by, dq, dr, ds, dt, du, aI, dv, Z, dw, aa, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, ab, dG, dH, dI, dJ, dK, dL, dM, dN, bz, bA, dO int32
	var dP, bB, dQ, dR, dS, dT, dU, dV, bC, dW, dX, dY, dZ, d0, bD, bE int32
	var d1, bF, r, d2, ac, d3, d4, z, d5, d6, d7, d8, d9, ea, eb, ec int32
	var I, ed, ee, ef, eg, eh, ei, ej, bG, ek, bH, el, aJ, em, bI, bJ int32
	var en, eo, ep, eq, er, es, et, bK, eu, ev, ew, ex, ey, aK, ez, ad int32
	var eA, ae, eB, eC, eD, eE, eF, eG, eH, eI, eJ, af, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, bL, bM, eS, eT, bN, eU, eV, eW, eX, eY, eZ, bO int32
	var e0, e1, e2, e3, e4, bP, e5, bQ, L, e6, bR, e7, ag, aL, e8, e9 int32
	var fa, aM, bS, ah, fb, bT, bU, bV, bW, D, E, bX, fc, ai, bY, u int32
	var J, fd, fe, ff, fg, fh, fi, fj, fk, K, fl, fm, fn, fo, fp, fq int32
	var fr, bZ, fs, b0, ft, aN, fu, b1, b2, fv, fw, fx, fy, fz, fA, fB int32
	var b3, fC, fD, fE, fF, fG, aO, fH, aj, fI, b4, b5, aP, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, ak, fR, fS, fT, fU, fV, fW, fX, fY, b6, b7 int32
	var fZ, f0, b8, f1, f2, f3, f4, f5, f6, b9, f7, f8, f9, ga, gb, ca int32
	var gc, aQ, gd, cb, aR, aS, aT, aU, aV, ge, gf, al, gg, gh, gi, cc int32
	var aW, aX, aY, aZ, a0, gj, gk, am, gl, gm, gn, cd, a1, a2, a3, a4 int32
	var a5, gp, gq, an, gr, gs, gt, ao, R, S, ap, aq, ar, gu, ce, A int32
	var v, d, a6, B, a7, gv, cf, N, O, gw, as, gx, P, gy, gz, T int32
	var U, cg, ch, at, V, au, av, gA, gB, gC, ci, gD, cj, ck, aw, W int32
	var X, Y, gE, cl, cm, a8, a9, ba, bb, gF, cn, gG, gH, gI, gJ, gK int32
	var co, gL, gM, ax, cp, gN, gO, gP, gQ, gR, gS, gT, cq, gU, gV, ay int32
	var gW, cr, bc, gX, gY, Q, gZ, cs, g0, ct, g1, g2, g3, g4, g5, g6 int32
	var cu, g7, g8, g9, cv, ha, cw, cx, cy, cz, cA, bd, hb, be, az, aA int32
	var aB, aC, hc, hd, aD, he, hf, hg, bf, bg, bh, bi, bj, hh, hi, bk int32
	var hj, hk, hl, h, i, j, k, l, n, o, p, q, hm, hn, ho, hp int32
	var hq, hr, C, hs, ht, hu int32
	F = 0
	cB = m.G1
	if cB == 2 {
		goto q
	}
	t = l0
	e = l1
	c = l2
	bl = F
	bm = F
	bn = F
	aE = F
	bo = F
	aF = F
r:
	cP = m.G1
	if cP == 2 {
		goto s
	}
	f = F
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	aG = bl
	g = bm
	x = bn
	G = bo
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	y = aG
	s = aF
x:
	c1 = m.G1
	bt = 0
	if base.B2i32(c1 == bt)|base.B2i32(f == bt) != 0 {
		goto y
	}
	Z = aE
z:
	dw = m.G1
	if dw == 0 {
		goto A
	}
	aa = Z
B:
	dx = m.G1
	if dx|aa != 0 {
		goto C
	}
	r = y >> 1
D:
	d2 = m.G1
	if d2 != 0 {
		goto E
	}
	ac = base.B2i32(uint32(x) < 3)
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	z = ac
H:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ad = x
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	ae = ad
L:
	eB = m.G1
	if eB|ae != 0 {
		goto M
	}
	L = z >> 1
N:
	e6 = m.G1
	if e6 == 0 {
		goto O
	}
	ag = t
	aL = ae
P:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	aM = ag
	bS = L
	ah = aL
T:
	fb = m.G1
	if fb == 0 {
		goto U
	}
	bV = bS
	bW = ah
V:
	D = aM
	E = bV
	bX = bW
W:
	fc = m.G1
	if fc == 0 {
		goto X
	}
	u = bX
	J = s
Y:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	aj = g
aa:
	fI = m.G1
	if fI == 0 {
		goto ab
	}
	aP = aj
ac:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	aQ = aP
ae:
	gd = m.G1
	if gd == 0 {
		A = D
		v = E
		d = aQ
		a6 = u
		B = r
		a7 = J
		goto j
	}
	cb = D
	aR = E
	aS = aQ
	aT = u
	aU = r
	aV = J
af:
	ge = m.G1
	if ge == 0 {
		goto ag
	}
	al = cb
ah:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	gi = m.G1
	if gi == 0 {
		goto ak
	}
	cc = al
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
	a0 = aV
al:
	gj = m.G1
	if gj == 0 {
		goto am
	}
	am = cc
an:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	gn = m.G1
	if gn == 0 {
		goto aq
	}
	cd = am
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
ar:
	gp = m.G1
	if gp == 0 {
		goto as
	}
	an = cd
at:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	gt = m.G1
	if gt == 0 {
		goto aw
	}
	ao = an
	R = a1
	S = a2
	ap = a3
	aq = a4
	ar = a5
b:
	gu = m.G1
	if gu != 0 {
		goto ax
	}
	ce = S - R
ay:
	A = ao
	v = R
	d = ce
	a6 = ap
	B = aq
	a7 = ar
j:
	gv = m.G1
	if gv == 0 {
		goto az
	}
	N = a6
	O = a7
aA:
	gw = m.G1
	if gw == 0 {
		goto aB
	}
	P = e
aC:
	gy = m.G1
	if gy == 0 {
		goto aD
	}
	at = A
	V = P
	au = c
	av = v
aE:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
	ci = at
aG:
	gD = m.G1
	if gD == 0 {
		goto aH
	}
	ck = ci
aI:
	aw = ck
	W = V
	X = au
	Y = av
c:
	gE = m.G1
	if gE == 0 {
		goto aJ
	}
	a8 = aw
	a9 = W
	ba = X
	bb = Y
aK:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 11) != 0 {
		goto aL
	}
	cw = d
aM:
	cx = a8
	cy = a9
	cz = ba
	cA = bb
	bd = cw
aN:
	hb = m.G1
	if hb == 0 {
		goto aO
	}
	be = cx
	az = cy
	aA = cz
	aB = cA
	aC = bd
k:
	hc = m.G1
	if hc == 0 {
		goto aP
	}
	aD = be
aQ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 12) != 0 {
		goto aR
	}
aS:
	hg = m.G1
	if hg == 0 {
		goto aT
	}
	bf = aD
	bg = az
	bh = aA
	bi = aB
	bj = aC
l:
	hh = m.G1
	if hh == 0 {
		goto aU
	}
	bk = bf
aV:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aW
	}
aX:
	hl = m.G1
	if hl == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 36
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	t = cG
	e = cO
	c = cH
	bl = cI
	bm = cJ
	bn = cK
	aE = cL
	bo = cM
	aF = cN
	goto r
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = q
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
s:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	f = cV
	goto t
u:
	cX = m.G0
	bp = cX - 16
	m.G0 = bp
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aG = base.B2i32(0 < bq)
	g = cY
	x = bq
	G = bp
	goto v
w:
	if aG != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(c+16)))
		c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
		y = c0
		s = bs
		goto x
	}
	br = 0
	ao = t
	R = br
	S = g
	ap = x
	aq = br
	ar = aF
	goto b
y:
	c2 = m.G1
	if c2 == 2 {
		goto aZ
	}
	H = y
a0:
	c9 = m.G1
	if c9 == 2 {
		goto a1
	}
	bu = 0
a2:
	dg = m.G1
	if dg == 0 {
		goto a3
	}
	aH = H
a4:
	di = m.G1
	bw = 0
	if base.B2i32(di == bw)|base.B2i32(bu == bw) != 0 {
		goto a5
	}
a6:
	dk = m.G1
	if dk == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dv = m.G1
	if dv == 1 {
		h = t
		i = e
		j = c
		k = y
		l = g
		n = x
		o = aE
		p = s
		q = 0
		goto a
	}
	Z = aI
	goto z
aZ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	H = c8
	goto a0
a8:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bx
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + by
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + by
	aI = 0
	goto d
a1:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bu = df
	goto a2
a3:
	if H&1 != 0 {
		goto a9
	}
	if H == 0 {
		goto e
	}
	if H&2 != 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if bv&31 != 10 {
		goto e
	}
	aI = base.B2i32(bv&8192 == 0)
	goto d
a9:
	aI = int32(uint32(H) >> 31)
	goto d
e:
	dh = *(*int32)(unsafe.Add(a, _consts[62]))
	aH = dh
	goto a4
a5:
	bx = 0
	m.StepsLeft = b - 1
	Fn4959(m, aH, 16829728, bx)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto a8
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if Z != 0 {
		cb = t
		aR = y
		aS = g
		aT = x
		aU = Z
		aV = s
		goto af
	}
	aa = base.B2i32(y&1 == 0)
	goto B
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 1) != 0 {
		goto ba
	}
	bF = aa
bb:
	r = bF
	goto D
ba:
	dz = m.G1
	if dz == 2 {
		goto bc
	}
	ab = y
bd:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto be
	}
	bz = 0
bf:
	if base.B2i32(dG == 0)|base.B2i32(bz == 0) != 0 {
		goto bg
	}
	bB = ab
bh:
	dQ = m.G1
	if dQ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = 1
	d1 = m.G1
	if d1 == bE {
		h = t
		i = e
		j = c
		k = y
		l = g
		n = x
		o = aa
		p = s
		q = bE
		goto a
	}
	bF = bD
	goto bb
bc:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ab = dF
	goto bd
bj:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bA
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bC
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ab
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + bC
	bD = 0
	goto m
be:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bz = dN
	goto bf
bg:
	bA = 0
	m.StepsLeft = b - 1
	dO = Fn7348(m, ab, bA)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bj
	}
	bB = dO
	goto bh
bi:
	bD = bB
	goto m
E:
	ac = y
	goto F
G:
	if ac != 0 {
		aM = t
		bS = ac
		ah = x
		goto T
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	z = d4
	goto H
I:
	d6 = m.G1
	if d6 == 2 {
		goto bk
	}
	I = z
bl:
	ed = m.G1
	if ed == 2 {
		goto bm
	}
	bG = 0
bn:
	ek = m.G1
	if ek == 0 {
		goto bo
	}
	aJ = I
bp:
	em = m.G1
	bI = 0
	if base.B2i32(em == bI)|base.B2i32(bG == bI) != 0 {
		goto bq
	}
br:
	eo = m.G1
	if eo == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		h = t
		i = e
		j = c
		k = z
		l = g
		n = x
		o = r
		p = s
		q = 2
		goto a
	}
	ad = aK
	goto J
bk:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	I = ec
	goto bl
bt:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bJ
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bK
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aJ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bK
	aK = 0
	goto f
bm:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bG = ej
	goto bn
bo:
	if I&1 != 0 {
		goto bu
	}
	if I == 0 {
		goto g
	}
	if I&2 != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if bH&31 != 10 {
		goto g
	}
	aK = base.B2i32(bH&8192 == 0)
	goto f
bu:
	aK = int32(uint32(I) >> 31)
	goto f
g:
	el = *(*int32)(unsafe.Add(a, _consts[62]))
	aJ = el
	goto bp
bq:
	bJ = 0
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16829728, bJ)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bt
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ad != 0 {
		cc = t
		aW = z
		aX = g
		aY = ad
		aZ = r
		a0 = s
		goto al
	}
	ae = base.B2i32(z&1 == 0)
	goto L
M:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 3) != 0 {
		goto bv
	}
	bQ = z
bw:
	L = bQ
	goto N
bv:
	eD = m.G1
	if eD == 2 {
		goto bx
	}
	af = z
by:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto bz
	}
	bL = 0
bA:
	if base.B2i32(eK == 0)|base.B2i32(bL == 0) != 0 {
		goto bB
	}
	bN = af
bC:
	eU = m.G1
	if eU == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e5 = m.G1
	if e5 == 1 {
		h = t
		i = e
		j = c
		k = z
		l = g
		n = ae
		o = r
		p = s
		q = 3
		goto a
	}
	bQ = bP
	goto bw
bx:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	af = eJ
	goto by
bE:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bM
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bO
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = af
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + bO
	bP = 0
	goto n
bz:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bL = eR
	goto bA
bB:
	bM = 0
	m.StepsLeft = b - 1
	eS = Fn7348(m, af, bM)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto bE
	}
	bN = eS
	goto bC
bD:
	bP = bN
	goto n
O:
	bR = base.B2i32(uint32(L) <= uint32(g))
	if uint32(L) <= uint32(g) {
		D = t
		E = L
		bX = bR
		goto W
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = e7
	aL = bR
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4959(m, ag, 16986186, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		h = ag
		i = e
		j = c
		k = L
		l = g
		n = aL
		o = r
		p = s
		q = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bT = 0
	bU = base.B2i32(ah == 1)
	if ah == 1 {
		ao = aM
		R = bT
		S = g
		ap = bU
		aq = r
		ar = s
		goto b
	}
	bV = bT
	bW = bU
	goto V
X:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bY = base.B2i32(ai == 2)
	if ai == 2 {
		ao = D
		R = E
		S = g
		ap = ai
		aq = r
		ar = bY
		goto b
	}
	u = ai
	J = bY
	goto Y
Z:
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	K = u
bG:
	fl = m.G1
	if fl == 2 {
		goto bH
	}
	bZ = 0
bI:
	fs = m.G1
	if fs == 0 {
		goto bJ
	}
	aN = K
bK:
	fu = m.G1
	b1 = 0
	if base.B2i32(fu == b1)|base.B2i32(bZ == b1) != 0 {
		goto bL
	}
bM:
	fw = m.G1
	if fw == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		h = D
		i = e
		j = c
		k = E
		l = g
		n = u
		o = r
		p = J
		q = 5
		goto a
	}
	aj = aO
	goto aa
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	K = fk
	goto bG
bO:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = b2
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + b3
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aN
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + b3
	aO = 0
	goto h
bH:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bZ = fr
	goto bI
bJ:
	if K&1 != 0 {
		goto bP
	}
	if K == 0 {
		goto i
	}
	if K&2 != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b0&31 != 10 {
		goto i
	}
	aO = base.B2i32(b0&8192 == 0)
	goto h
bP:
	aO = int32(uint32(K) >> 31)
	goto h
i:
	ft = *(*int32)(unsafe.Add(a, _consts[62]))
	aN = ft
	goto bK
bL:
	b2 = 0
	m.StepsLeft = b - 1
	Fn4959(m, aN, 16829728, b2)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bO
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aj != 0 {
		cd = D
		a1 = E
		a2 = aj
		a3 = u
		a4 = r
		a5 = J
		goto ar
	}
	b4 = 0
	b5 = base.B2i32(u&1 == b4)
	if b5 != b4 {
		aP = b5
		goto ac
	}
	A = D
	v = E
	d = u >> 1
	a6 = u
	B = r
	a7 = J
	goto j
ad:
	fK = m.G1
	if fK == 2 {
		goto bQ
	}
	ak = u
bR:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bS
	}
	b6 = 0
bT:
	if base.B2i32(fR == 0)|base.B2i32(b6 == 0) != 0 {
		goto bU
	}
	b8 = ak
bV:
	f1 = m.G1
	if f1 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		h = D
		i = e
		j = c
		k = E
		l = aP
		n = u
		o = r
		p = J
		q = 6
		goto a
	}
	aQ = ca
	goto ae
bQ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	ak = fQ
	goto bR
bX:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = b7
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + b9
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ak
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + b9
	ca = 0
	goto o
bS:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	b6 = fY
	goto bT
bU:
	b7 = 0
	m.StepsLeft = b - 1
	fZ = Fn7348(m, ak, b7)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bX
	}
	b8 = fZ
	goto bV
bW:
	ca = b8
	goto o
ag:
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	al = gf
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16986567, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		h = al
		i = e
		j = c
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	am = gk
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16986567, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = am
		i = e
		j = c
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gq = *(*int32)(unsafe.Add(a, _consts[1]))
	an = gq
	goto at
au:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16986618, 0)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = an
		i = e
		j = c
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ce = S
	goto ay
az:
	cf = d + B
	N = cf
	O = base.B2i32(uint32(cf) < uint32(B))
	goto aA
aB:
	if O != 0 {
		be = A
		az = e
		aA = c
		aB = v
		aC = d
		goto k
	}
	if uint32(e) < uint32(N) {
		be = A
		az = e
		aA = c
		aB = v
		aC = d
		goto k
	}
	as = v + d
	if uint32(as) < uint32(v) {
		bf = A
		bg = as
		bh = c
		bi = v
		bj = d
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(gx) < uint32(as) {
		bf = A
		bg = as
		bh = c
		bi = v
		bj = d
		goto l
	}
	P = base.B2i32(d == 0)
	goto aC
aD:
	if P != 0 {
		aw = A
		W = P
		X = c
		Y = v
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = v + gz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = T
	U = A + B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = d
	if !(uint32(d) <= 1048575) {
		ch = G + 4
		at = ch
		V = ch
		au = T
		av = U
		goto aE
	}
	cg = base.B2i32(d == 0)
	if d == 0 {
		aw = cg
		W = P
		X = T
		Y = U
		goto c
	}
	base.MemoryCopy(m, U, T, d)
	aw = cg
	W = P
	X = T
	Y = U
	goto c
aF:
	m.StepsLeft = b - 1
	gB = Fn10065(m, 3313, at, 3314, V, 4)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = at
		i = V
		j = au
		k = av
		l = d
		n = N
		o = B
		p = O
		q = 10
		goto a
	}
	ci = gB
	goto aG
aH:
	cj = base.B2i32(1073741823 < uint32(d))
	if 1073741823 < uint32(d) {
		a8 = cj
		a9 = V
		ba = au
		bb = av
		goto aK
	}
	ck = cj
	goto aI
aJ:
	cl = 1
	cm = d << (uint(cl) % 32)
	cx = cm
	cy = W
	cz = X
	cA = Y
	bd = cm | cl
	goto aN
aL:
	cn = 0
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	ax = d
	cp = cn
bZ:
	gN = m.G1
	if gN == 2 {
		goto b0
	}
	cq = cn
b1:
	gU = m.G1
	if gU == 0 {
		goto b2
	}
	ay = cp
b3:
	gW = m.G1
	cr = 0
	if base.B2i32(gW == cr)|base.B2i32(cq == cr) != 0 {
		goto b4
	}
	Q = ay
b5:
	gZ = m.G1
	if gZ == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		h = a8
		i = a9
		j = ba
		k = bb
		l = d
		n = N
		o = B
		p = O
		q = 11
		goto a
	}
	cw = cv
	goto aM
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(co)))
	gM = *(*int32)(unsafe.Add(a, uint32(co)+4))
	ax = gL
	cp = gM
	goto bZ
b7:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ay
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	cv = 0
	goto p
b0:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cq = gT
	goto b1
b2:
	gV = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = gV
	goto b3
b4:
	bc = 1
	m.StepsLeft = b - 1
	gX = Fn4097(m, ay, bc, bc)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == bc {
		goto b7
	}
	Q = gX
	goto b5
b6:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cs&16384 != 0 {
		goto b8
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ax
	ct = 1
b9:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = ct
	cv = Q
	goto p
b8:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs&-16744449 | 32768
	ct = ax
	goto b9
aO:
	m.G0 = G + 16
	m.StepsLeft = b
	return bd
aP:
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = hd
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4959(m, aD, 16986384, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		h = aD
		i = az
		j = aA
		k = aB
		l = aC
		n = N
		o = B
		p = O
		q = 12
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	hi = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = hi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, bk, 16985682, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		h = bk
		i = bg
		j = bh
		k = bi
		l = bj
		n = N
		o = B
		p = O
		q = 13
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bI, bJ, bK, bL, bM, w, bN, bO, bP, bQ, bR, bS, bT, bU, f int32
	var d, c, t, g, a0, a1, a2, bV, bW, bX, bY, bZ, b0, b1, h, b2 int32
	var b3, a3, a4, b4, i, e, D, a5, b5, b6, a6, b7, a7, a8, a9, aB int32
	var b8, ba, b9, ca, K, cb, cc, bb, cd, Z, ce, bc, cf, cg, ch, ci int32
	var cj, aa, ck, cl, cm, cn, aC, aD, ab, bd, co, cp, cq, cr, cs, ct int32
	var cu, aE, cv, cw, ac, cx, be, cy, cz, ad, bf, cA, aF, cB, bg, cC int32
	var cD, bh, bi, bj, cE, cF, cG, cH, cI, cJ, ae, cK, cL, cM, bk, cN int32
	var r, cO, cP, cQ, af, cR, cS, cT, bl, cU, cV, cW, ag, E, ah, ai int32
	var cX, bm, cY, cZ, L, c0, bn, bo, aG, bp, aH, aI, aJ, c1, c2, c3 int32
	var F, N, aj, O, G, aK, c4, c5, bq, c6, c7, br, T, ak, c8, bs int32
	var c9, da, H, db, bt, bu, u, x, v, y, z, A, dc, dd, de, al int32
	var df, I, P, B, Q, J, R, dg, dh, di, dj, am, dk, dl, U, an int32
	var V, ao, ap, aq, dm, dn, do, ar, dp, dq, aL, aM, as, aN, aO, aP int32
	var dr, ds, W, at, aQ, au, aR, av, dt, du, bv, bw, dv, bx, dw, by int32
	var bz, aS, aw, dx, bA, dy, dz, X, dA, bB, aT, bC, bD, bE, ax, Y int32
	var aU, ay, aV, aW, dB, dC, dD, aX, az, aY, aZ, dE, bF, dF, dG, aA int32
	var dH, bG, bH, s, dI, j, k, l, n, o, p, q, dJ, dK, dL, dM int32
	var dN, dO, C, dP, dQ, dR int32
	S = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	f = l0
	d = l1
	c = l2
	t = l3
	g = l4
	a0 = S
	a1 = S
	a2 = S
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = S
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	i = a0
	e = a1
	D = a2
	a5 = S
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aB = t
p:
	b8 = m.G1
	ba = 0
	if base.B2i32(b8 == ba)|base.B2i32(h == ba) != 0 {
		goto q
	}
	K = aB
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	Z = i
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	r = Z
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	af = K
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	bl = af
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	ag = c
	E = bl
	ah = g
	ai = e
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	L = ag
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aH = d
	aI = ah
	aJ = ai
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		s = E
		goto b
	}
	F = aH
	N = L
	aj = E
	O = aI
	G = r
	aK = aJ
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	T = aj
	ak = aK
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 7) != 0 {
		goto L
	}
	H = ak
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	u = F
	x = N
	v = T
	y = O
	z = G
	A = H
c:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 8) != 0 {
		goto O
	}
	al = A
P:
	df = m.G1
	if df == 0 {
		goto Q
	}
	I = u
	P = x
	B = v
	Q = y
	J = z
	R = al
d:
	dg = m.G1
	if dg|J == 0 {
		aL = I
		aM = P
		as = B
		aN = Q
		aO = J
		aP = R
		goto R
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 9) != 0 {
		goto S
	}
	am = J
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	U = I
	an = P
	V = B
	ao = Q
	ap = am
	aq = R
V:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 10) != 0 {
		goto W
	}
	ar = ap
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	aL = U
	aM = an
	as = V
	aN = ao
	aO = ar
	aP = aq
R:
	dr = m.G1
	if dr == 0 {
		goto Z
	}
	W = aL
	at = aM
	aQ = as
	au = aN
	aR = aO
	av = aP
e:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	aS = aQ
	aw = aR
ab:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 11) != 0 {
		goto ac
	}
	X = aw
ad:
	dA = m.G1
	if dA == 0 {
		goto ae
	}
	bD = aS
	bE = av
af:
	ax = W
	Y = at
	aU = bD
	ay = au
	aV = X
	aW = bE
f:
	dB = m.G1
	if dB == 0 {
		goto ag
	}
	az = Y
	aY = aU
	aZ = aV
ah:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 12) != 0 {
		goto ai
	}
	aA = az
aj:
	dH = m.G1
	if dH == 0 {
		goto ak
	}
al:
	s = aY
b:
	dI = m.G1
	if dI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 32
	bM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bN
	d = bU
	c = bO
	t = bP
	g = bQ
	a0 = bR
	a1 = bS
	a2 = bT
	goto j
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = q
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
	m.StepsLeft = b
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto l
m:
	b3 = m.G0
	a3 = b3 - 32
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = b4
	e = a4
	D = a3
	a5 = base.B2i32(a4 == 0)
	goto n
o:
	if a5 != 0 {
		F = d
		N = c
		aj = t
		O = g
		G = i
		aK = e
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(b6)>>8) & 127
	switch a6 - 95 {
	case 0, 14:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a6 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
an:
	if i == 0 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = int32(uint32(b7)>>8) & 127
	switch a7 - 95 {
	case 0, 14:
		goto ao
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a7 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
ao:
	a8 = 0
	a9 = base.B2i32(t == a8)
	if a9 != a8 {
		aB = a9
		goto p
	}
	s = 1
	goto b
q:
	m.StepsLeft = b - 1
	b9 = Fn6876(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = c
		l = aB
		n = g
		o = i
		p = e
		q = 0
		goto a
	}
	K = b9
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn6876(m, i)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cd = m.G1
	if cd == bb {
		j = d
		k = c
		l = K
		n = g
		o = i
		p = e
		q = bb
		goto a
	}
	Z = cc
	goto t
u:
	bc = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aC = K
	aD = Z
	ab = g
	bd = bc
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aE = bc
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ac = bd
au:
	cx = m.G1
	be = 0
	if base.B2i32(cx == be)|base.B2i32(aE == be) != 0 {
		goto av
	}
	ad = ac
aw:
	if ab != 0 {
		goto ax
	}
	bf = 0
ay:
	cA = m.G1
	if cA != 0 {
		goto az
	}
	aF = bf
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		j = d
		k = c
		l = K
		n = g
		o = Z
		p = e
		q = 2
		goto a
	}
	r = bk
	goto v
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = ck
	aD = cn
	ab = cl
	bd = cm
	goto aq
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bi
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bk = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aE = cu
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	ac = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn7506(m, ac)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		bh = ab
		bi = ac
		bj = 0
		goto h
	}
	ad = cy
	goto aw
ax:
	bf = 6
	goto ay
az:
	aF = ab
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn8468(m, ad, aC, aD, aF)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cC = m.G1
	if cC == bg {
		bh = aF
		bi = ad
		bj = bg
		goto h
	}
	goto aC
aD:
	bk = ad
	goto g
w:
	m.StepsLeft = b - 1
	cP = Fn7517(m, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = d
		k = c
		l = K
		n = g
		o = r
		p = e
		q = 3
		goto a
	}
	af = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn8274(m, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = d
		k = c
		l = af
		n = g
		o = r
		p = e
		q = 4
		goto a
	}
	bl = cS
	goto z
A:
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	ag = cW >> 15
	E = 1
	ah = D + 16
	ai = cV
	goto B
C:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn6655(m, f, ag, ai, 7, bm, ah)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		j = d
		k = ag
		l = E
		n = ah
		o = r
		p = ai
		q = 5
		goto a
	}
	L = cY
	goto D
E:
	bn = L + 8
	bo = d + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	*(*int32)(unsafe.Add(a, uint32(bo))) = L
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = L
	if r == 0 {
		s = E
		goto b
	}
	bp = r & 3
	if bp != 0 {
		s = E
		goto b
	}
	aH = bp
	aI = bn
	aJ = aG
	goto F
G:
	m.StepsLeft = b - 1
	Fn5526(m, f, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = aH
		k = L
		l = E
		n = aI
		o = r
		p = aJ
		q = 6
		goto a
	}
	goto H
J:
	if aj != 0 {
		I = F
		P = N
		B = aj
		Q = O
		J = G
		R = aK
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(c5 - -64)))
	if bq == 0 {
		goto aE
	}
	br = bq
aF:
	T = 0
	ak = br
	goto K
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+36)))
	br = c7
	goto aF
L:
	bs = 0
	m.StepsLeft = b - 1
	c9 = Fn6652(m, f, ak, -1, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = F
		k = N
		l = T
		n = O
		o = G
		p = ak
		q = 7
		goto a
	}
	H = c9
	goto M
N:
	bt = F + 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = H
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = H
	if G != 0 {
		U = F
		an = N
		V = T
		ao = O
		ap = G
		aq = H
		goto V
	}
	W = F
	at = N
	aQ = T
	au = O
	aR = G
	av = H
	goto e
O:
	m.StepsLeft = b - 1
	dd = Fn6662(m, f, u, A, v)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = u
		k = x
		l = v
		n = y
		o = z
		p = A
		q = 8
		goto a
	}
	al = dd
	goto P
Q:
	if al != 0 {
		I = u
		P = x
		B = v
		Q = y
		J = z
		R = al
		goto d
	}
	s = 0
	goto b
S:
	m.StepsLeft = b - 1
	di = Fn6662(m, f, I, J, B)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = I
		k = P
		l = B
		n = Q
		o = J
		p = R
		q = 9
		goto a
	}
	am = di
	goto T
U:
	if am == 0 {
		goto aG
	}
	dl = base.B2i32(B == 0)
	if B == 0 {
		ax = I
		Y = P
		aU = dl
		ay = Q
		aV = am
		aW = R
		goto f
	}
	s = 1
	goto b
aG:
	s = 0
	goto b
W:
	m.StepsLeft = b - 1
	dn = Fn6662(m, f, U, ap, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = U
		k = an
		l = V
		n = ao
		o = ap
		p = aq
		q = 10
		goto a
	}
	ar = dn
	goto X
Y:
	dq = base.B2i32(ar == 0)
	if ar == 0 {
		s = V
		goto b
	}
	ax = U
	Y = an
	aU = V
	ay = ao
	aV = dq
	aW = aq
	goto f
Z:
	ds = base.B2i32(as == 0)
	if as == 0 {
		W = aL
		at = aM
		aQ = ds
		au = aN
		aR = aO
		av = aP
		goto e
	}
	s = 1
	goto b
aa:
	du = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bv = du - -64
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto aH
	}
	by = bv
	bz = bw
aI:
	aS = by
	aw = bz
	goto ab
aH:
	dv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bx = dv + 36
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = bx
	bz = dw
	goto aI
ac:
	bA = 0
	m.StepsLeft = b - 1
	dy = Fn6652(m, f, aw, -1, 14, bA, bA)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = W
		k = at
		l = aS
		n = au
		o = aw
		p = av
		q = 11
		goto a
	}
	X = dy
	goto ad
ae:
	bB = W + 12
	aT = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(bB))) = X
	bC = aT + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = bC
	bE = aT
	goto af
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay<<(uint(aX)%32) | aX
	az = dD >> 15
	aY = aX
	aZ = dC
	goto ah
ai:
	bF = 1
	m.StepsLeft = b - 1
	dF = Fn6655(m, f, az, aZ, 55, bF, D)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bF {
		j = ax
		k = az
		l = aY
		n = ay
		o = aZ
		p = aW
		q = 12
		goto a
	}
	aA = dF
	goto aj
ak:
	bG = ax + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = aA
	goto al
am:
	m.G0 = D + 32
	m.StepsLeft = b
	return s
}
func Fn7329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, d1, d2, d3, d4, d5, P, d6, d7, d8, d9, c, s, bd, ce, ea int32
	var eb, ec, ed, ee, ef, eg, d, eh, k, ei, ej, cf, be, bf, Q, bg int32
	var ek, cg, el, em, bh, en, ap, ch, eo, ci, R, bi, ep, eq, cj, er int32
	var bj, es, bk, bl, et, eu, ev, bm, ew, aq, ck, ex, cl, ar, bn, ey int32
	var ez, eA, bo, eB, cm, cn, co, S, eC, as, eD, cp, cq, T, cr, eE int32
	var bp, eF, cs, ct, at, cu, cv, cw, au, bq, br, bs, eG, bt, eH, eI int32
	var eJ, eK, eL, bu, eM, eN, eO, U, cx, cy, eP, eQ, eR, eS, eT, eU int32
	var eV, cz, eW, cA, eX, av, aw, eY, cB, bv, eZ, e0, w, e1, bw, cC int32
	var e2, cD, cE, e3, e4, e5, e6, e7, e8, bx, e9, fa, fb, cF, fc, by int32
	var fd, D, cG, E, cH, fe, bz, bA, cI, cJ, bB, cK, cL, bC, V, ax int32
	var ff, bD, fg, fh, fi, fj, fk, bE, fl, fm, fn, W, cM, cN, fo, fp int32
	var fq, fr, fs, ft, fu, cO, fv, cP, fw, ay, az, fx, cQ, bF, fy, fz int32
	var x, fA, bG, cR, fB, cS, cT, fC, fD, fE, fF, fG, fH, bH, fI, fJ int32
	var fK, cU, fL, bI, fM, aA, X, Y, Z, fN, fO, aB, fP, fQ, fR, F int32
	var bJ, G, aC, fS, aD, fT, aE, cV, cW, cX, fU, aF, bK, bL, fV, fW int32
	var fX, aa, cY, bM, fY, cZ, bN, bO, bP, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, aG, f7, f8, f9, ga, gb, gc, gd, bQ, ge, c0, gf, gg, H, gh int32
	var gi, gj, gk, c1, gl, c2, gm, c3, c4, gn, gp, gq, gr, gs, c5, gt int32
	var gu, gv, gw, gx, c6, gy, c7, ab, bR, I, ac, gz, aH, gA, bS, gB int32
	var gC, gD, gE, gF, aI, gG, gH, gI, gJ, J, y, c8, c9, gK, gL, gM int32
	var gN, gO, gP, gQ, ad, gR, gS, da, n, aJ, gT, db, gU, dc, gV, gW int32
	var bT, gX, p, gY, ae, gZ, g0, g1, g2, dd, g3, bU, g4, af, g5, aK int32
	var aL, g6, de, g7, g8, g9, ha, aM, hb, df, hc, hd, dg, bV, he, aN int32
	var aO, aP, aQ, hf, hg, hh, hi, hj, hk, aR, hl, hm, hn, dh, ho, aS int32
	var hp, bW, hq, hr, hs, ht, hu, aT, hv, hw, hx, hy, K, z, di, dj int32
	var hz, hA, hB, hC, hD, hE, hF, ag, hG, hH, dk, o, aU, hI, dl, hJ int32
	var dm, hK, hL, bX, hM, q, hN, ah, hO, hP, hQ, hR, dn, hS, bY, hT int32
	var ai, hU, aV, aW, hV, do, hW, hX, hY, hZ, aX, h0, dp, h1, h2, dq int32
	var bZ, h3, aY, aZ, a0, a1, h4, h5, h6, h7, h8, h9, a2, ia, ib, ic int32
	var dr, id, ds, l, t, r, b0, ie, dt, ig, aj, du, ih, ii, ij, b1 int32
	var ik, dv, il, a3, im, b2, in, io, ip, iq, ir, is, dw, it, iu, a4 int32
	var b3, iv, iw, ix, iy, iz, iA, iB, iC, dx, iD, iE, dy, iF, iG, iH int32
	var iI, iJ, iK, iL, dz, iM, iN, iO, dA, iP, dB, u, iQ, iR, iS, L int32
	var iT, a5, iU, dC, dD, dE, dF, dG, b4, a6, iV, b5, iW, iX, iY, iZ int32
	var i0, b6, i1, i2, i3, ak, dH, dI, i4, i5, i6, i7, i8, i9, ja, dJ int32
	var jb, dK, jc, a7, a8, jd, dL, b7, je, jf, A, jg, b8, dM, jh, dN int32
	var dO, ji, jj, jk, jl, jm, jn, b9, jo, jp, jq, dP, jr, ca, js, dQ int32
	var a9, jt, ju, jv, jw, jx, jy, jz, jA, ba, jB, jC, jD, jE, jF, jG int32
	var jH, cb, jI, dR, jJ, jK, N, jL, jM, jN, jO, dS, jP, dT, jQ, dU int32
	var dV, jR, jS, jT, jU, jV, dW, jW, jX, jY, jZ, j0, dX, j1, dY, cc int32
	var j2, e, f, g, h, i, j3, j4, j5, j6, j7, j8, al, j9, ka, kb int32
	var kc, v, dZ, bb, cd, d0, am, B, an, O, ao, C, j float64
	_ = eE
	bc = 0
	d1 = m.G1
	if d1 == 2 {
		goto x
	}
	c = l0
	s = l1
	bd = bc
	ce = bc
	v = float64(0)
y:
	ea = m.G1
	if ea == 2 {
		goto z
	}
	d = bc
A:
	eh = m.G1
	if eh != 0 {
		goto B
	}
	k = c & 1
C:
	ei = m.G1
	if ei == 0 {
		goto D
	}
	Q = s
	bg = bd
E:
	ek = m.G1
	cg = 0
	if base.B2i32(ek == cg)|base.B2i32(d == cg) != 0 {
		goto F
	}
	bh = bg
G:
	en = m.G1
	if en == 0 {
		F = c
		bJ = Q
		G = bh
		aC = k
		O = v
		goto h
	}
	ap = Q
	ch = bh
H:
	eo = m.G1
	if eo == 0 {
		goto I
	}
	R = ap
	bi = ch
	bb = v
J:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bj = bi
L:
	es = m.G1
	if es == 0 {
		co = R
		S = bj
		B = bb
		goto M
	}
	bk = R
	bl = bj
	cd = bb
N:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bm = bl
P:
	ew = m.G1
	if ew != 0 {
		goto Q
	}
	d0 = base.F64_convert_i32_s(bm)
R:
	aq = bk
	ck = bm
	am = d0
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	ar = aq
	bn = ck
U:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	bo = bn
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
	cn = ar
Y:
	co = cn
	S = bo
	B = am
M:
	eC = m.G1
	if eC != 0 {
		goto Z
	}
	as = base.B2i32(S&1 == 0)
aa:
	eD = m.G1
	if eD == 0 {
		goto ab
	}
	au = c
	bq = as
	br = S
	bs = k
ac:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	by = au
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	D = by
	cG = bq
	E = br
	cH = bs
ag:
	fe = m.G1
	if fe == 0 {
		goto ah
	}
	bC = D
	V = cG
	ax = cH
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bI = bC
ak:
	fM = m.G1
	if fM == 0 {
		ab = bI
		bR = V
		I = E
		ac = ax
		ao = B
		goto i
	}
	aA = bI
	X = V
	Y = E
	Z = ax
	an = B
e:
	fN = m.G1
	if fN == 0 {
		goto al
	}
	aB = aA
am:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	F = aB
	bJ = X
	G = Y
	aC = Z
	O = an
h:
	fS = m.G1
	if fS != 0 {
		goto aq
	}
	aD = F & 2
ar:
	fT = m.G1
	if fT == 0 {
		goto as
	}
	aF = F
	bK = aD
	bL = aC
at:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fX = m.G1
	if fX == 0 {
		goto aw
	}
	aa = aF
	cY = bK
	bM = bL
ax:
	fY = m.G1
	if fY == 0 {
		goto ay
	}
	bO = cY
	bP = bM
az:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	c7 = aa
aB:
	ab = c7
	bR = bO
	I = G
	ac = bP
	ao = O
i:
	gz = m.G1
	if gz != 0 {
		goto aC
	}
	aH = 1
aD:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aS = ab
aF:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	ds = aS
aH:
	l = ds
	t = aH
	r = I
	b0 = ac
	C = ao
j:
	ie = m.G1
	dt = 1
	ig = m.G1
	if ig != 0 {
		goto aI
	}
	aj = base.B2i32(l&dt == 0)
aJ:
	if aj != 0 {
		goto aK
	}
	du = dt
aL:
	if du != 0 {
		goto aM
	}
	dv = aj
aN:
	il = m.G1
	if il == 0 {
		goto aO
	}
	b2 = dv
aP:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dB = b2
aR:
	u = dB
b:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	L = r
aT:
	iT = m.G1
	if iT == 0 {
		goto aU
	}
	a5 = l
aV:
	iU = m.G1
	if iU == 0 {
		goto aW
	}
	b4 = a5
	a6 = L
aX:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ca = b4
aZ:
	js = m.G1
	if js == 0 {
		goto a0
	}
	dQ = ca
	a9 = a6
a1:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dY = a9
a3:
	cc = dY
k:
	j2 = m.G1
	if j2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 24
	d5 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	d7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	kc = *(*float64)(unsafe.Add(a, uint32(P)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = d6
	s = d9
	bd = d7
	ce = d8
	v = kc
	goto y
a:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = i
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(al)+16)) = j
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 24
	m.StepsLeft = b
	return 0
z:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	d = eg
	goto A
B:
	k = ce
	goto C
D:
	if k != 0 {
		ap = s
		ch = bd
		goto H
	}
	ej = base.B2i32(c == 0)
	if c == 0 {
		aA = c
		X = s
		Y = ej
		Z = k
		an = v
		goto e
	}
	cf = c & 2
	if cf != 0 {
		aA = c
		X = s
		Y = cf
		Z = k
		an = v
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&31 != 10 {
		aA = c
		X = s
		Y = be
		Z = k
		an = v
		goto e
	}
	bf = be & 8192
	if bf != 0 {
		bk = s
		bl = bf
		cd = v
		goto N
	}
	Q = 0 - s
	bg = bf
	goto E
F:
	m.StepsLeft = b - 1
	el = Fn7330(m, 10, Q)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		e = c
		f = Q
		g = bg
		h = k
		j = v
		i = 0
		goto a
	}
	bh = el
	goto G
I:
	dZ = float64(4)
	ci = base.B2i32(0 <= c)
	if 0 <= c {
		aq = ap
		ck = ci
		am = dZ
		goto S
	}
	R = 0 - ap
	bi = ci
	bb = dZ
	goto J
K:
	m.StepsLeft = b - 1
	eq = Fn7330(m, 10, R)
	a = m.M
	b = m.StepsLeft
	cj = 1
	er = m.G1
	if er == cj {
		e = c
		f = R
		g = bi
		h = k
		j = bb
		i = cj
		goto a
	}
	bj = eq
	goto L
O:
	m.StepsLeft = b - 1
	eu = Fn4205(m, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		e = c
		f = bk
		g = bl
		h = k
		j = cd
		i = 2
		goto a
	}
	bm = eu
	goto P
Q:
	d0 = cd
	goto R
T:
	cl = 1
	if base.F64_lt(am, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cc = cl
		goto k
	}
	ar = 0 - aq
	bn = cl
	goto U
V:
	m.StepsLeft = b - 1
	ez = Fn7330(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		e = c
		f = ar
		g = bn
		h = k
		j = am
		i = 3
		goto a
	}
	bo = ez
	goto W
X:
	cm = base.B2i32(k == 0)
	if k == 0 {
		F = c
		bJ = cm
		G = bo
		aC = k
		O = am
		goto h
	}
	cn = cm
	goto Y
Z:
	as = co
	goto aa
ab:
	if as != 0 {
		D = c
		cG = as
		E = S
		cH = k
		goto ag
	}
	cp = 1
	cq = S >> (uint(cp) % 32)
	T = c >> (uint(cp) % 32)
	cr = cq + (T ^ -1)
	eE = base.B2i32(T < 0)
	if T < 0 {
		goto a5
	}
	bp = T
a6:
	eF = base.I32_rem_s(bp, cq)
	cs = bp - eF
	ct = 0 - cs
	if T < 0 {
		goto a7
	}
	at = cs
a8:
	cu = 0
	cv = base.B2i32(at+1073741824 < cu)
	if cv == cu {
		goto a9
	}
	au = at
	bq = cv
	br = ct
	bs = cr
	goto ac
a5:
	bp = cr
	goto a6
a7:
	at = ct
	goto a8
a9:
	cw = 1
	m.StepsLeft = b
	return at<<(uint(cw)%32) | cw
ad:
	bt = 0
	eH = m.G1
	if eH == 2 {
		goto ba
	}
	U = au
	cx = bt
	cy = bt
bb:
	eP = m.G1
	if eP == 2 {
		goto bc
	}
	cz = bt
bd:
	eW = m.G1
	if eW == 0 {
		goto be
	}
	av = cx
	aw = cy
bf:
	eY = m.G1
	cB = 0
	if base.B2i32(eY == cB)|base.B2i32(cz == cB) != 0 {
		goto bg
	}
	w = av
bh:
	e1 = m.G1
	if e1 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fc = m.G1
	if fc == 1 {
		e = au
		f = bq
		g = br
		h = bs
		j = B
		i = 4
		goto a
	}
	by = cF
	goto ae
ba:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bu)))
	eN = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	U = eM
	cx = eN
	cy = eO
	goto bb
bj:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = U
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aw
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 12
	cF = 0
	goto l
bc:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cz = eV
	goto bd
be:
	cA = U >> 31
	eX = *(*int32)(unsafe.Add(a, _consts[63]))
	av = eX
	aw = cA ^ U - cA
	goto bf
bg:
	bv = 1
	m.StepsLeft = b - 1
	eZ = Fn4097(m, av, bv, bv)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == bv {
		goto bj
	}
	w = eZ
	goto bh
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw&16384 != 0 {
		goto bk
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aw
	cD = bw
	cE = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = cE
	if U < 0 {
		goto bm
	}
bn:
	cF = w
	goto l
bk:
	cC = bw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	cD = cC
	cE = aw
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(w))) = cD & -8193
	goto bn
af:
	m.StepsLeft = b
	return by
ah:
	bz = 0
	bA = base.B2i32(bz <= D)
	if bz <= D {
		l = D
		t = bz
		r = E
		b0 = bA
		C = B
		goto j
	}
	cI = 0
	cJ = D >> 1
	bB = cI - cJ
	cK = base.B2i32(cJ == -1073741824)
	if cK != cI {
		bC = cK
		V = bB
		ax = bA
		goto ai
	}
	cL = 1
	ab = bB<<(uint(cL)%32) | cL
	bR = bB
	I = E
	ac = bA
	ao = B
	goto i
aj:
	bD = 0
	fg = m.G1
	if fg == 2 {
		goto bo
	}
	W = V
	cM = bD
	cN = bD
bp:
	fo = m.G1
	if fo == 2 {
		goto bq
	}
	cO = bD
br:
	fv = m.G1
	if fv == 0 {
		goto bs
	}
	ay = cM
	az = cN
bt:
	fx = m.G1
	cQ = 0
	if base.B2i32(fx == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bu
	}
	x = ay
bv:
	fA = m.G1
	if fA == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fL = m.G1
	if fL == 1 {
		e = bC
		f = V
		g = E
		h = ax
		j = B
		i = 5
		goto a
	}
	bI = cU
	goto ak
bo:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 12
	fk = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(bE)))
	fm = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	W = fl
	cM = fm
	cN = fn
	goto bp
bx:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = az
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	cU = 0
	goto m
bq:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cO = fu
	goto br
bs:
	cP = W >> 31
	fw = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = fw
	az = cP ^ W - cP
	goto bt
bu:
	bF = 1
	m.StepsLeft = b - 1
	fy = Fn4097(m, ay, bF, bF)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == bF {
		goto bx
	}
	x = fy
	goto bv
bw:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if bG&16384 != 0 {
		goto by
	}
	fB = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = az
	cS = bG
	cT = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cT
	if W < 0 {
		goto bA
	}
bB:
	cU = x
	goto m
by:
	cR = bG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	cS = cR
	cT = az
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(x))) = cS & -8193
	goto bB
al:
	fO = *(*int32)(unsafe.Add(a, _consts[62]))
	aB = fO
	goto am
an:
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16829728, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = aB
		f = X
		g = Y
		h = Z
		j = an
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aD = bJ
	goto ar
as:
	if aD == 0 {
		goto bC
	}
	cW = aD
	cX = aC
bD:
	fU = *(*int32)(unsafe.Add(a, _consts[62]))
	aF = fU
	bK = cW
	bL = cX
	goto at
bC:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	cV = base.B2i32(aE&31 == 10)
	if aE&31 == 10 {
		aa = F
		cY = cV
		bM = aE
		goto ax
	}
	cW = cV
	cX = aE
	goto bD
au:
	m.StepsLeft = b - 1
	Fn4959(m, aF, 16829728, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		e = aF
		f = bK
		g = G
		h = bL
		j = O
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cZ = 0
	bN = bM & 8192
	if bN != 0 {
		l = aa
		t = cZ
		r = G
		b0 = bN
		C = O
		goto j
	}
	bO = cZ
	bP = bN
	goto az
aA:
	f0 = m.G1
	if f0 == 2 {
		goto bE
	}
	aG = aa
bF:
	f7 = m.G1
	if f7 == 2 {
		goto bG
	}
	bQ = 0
bH:
	ge = m.G1
	c0 = 0
	if base.B2i32(ge == c0)|base.B2i32(bQ == c0) != 0 {
		goto bI
	}
	H = aG
bJ:
	gh = m.G1
	if gh == 0 {
		goto bK
	}
bL:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bQ == 1) != 0 {
		goto bM
	}
	c2 = H
bN:
	gm = m.G1
	if gm == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gy = m.G1
	if gy == 1 {
		e = aa
		f = bO
		g = G
		h = bP
		j = O
		i = 8
		goto a
	}
	c7 = c6
	goto aB
bE:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	aG = f6
	goto bF
o:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = c4
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + c5
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = c3
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + c5
	c6 = 0
	goto n
bG:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bQ = gd
	goto bH
bI:
	m.StepsLeft = b - 1
	gf = Fn4113(m, aG)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		c3 = aG
		c4 = 0
		goto o
	}
	H = gf
	goto bJ
bK:
	gi = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gi ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gk = Fn4116(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gl = m.G1
	if gl == c1 {
		c3 = H
		c4 = c1
		goto o
	}
	c2 = gk
	goto bN
bO:
	c6 = c2
	goto n
aC:
	aH = bR
	goto aD
aE:
	bS = 0
	gB = m.G1
	if gB == 2 {
		goto bP
	}
	J = ab
	y = I
	c8 = bS
	c9 = bS
bQ:
	gK = m.G1
	if gK == 2 {
		goto bR
	}
	ad = bS
bS:
	gR = m.G1
	if gR == 0 {
		goto bT
	}
	n = c8
	aJ = c9
bU:
	gT = m.G1
	if aJ != 0 {
		goto bV
	}
	db = 1
bW:
	if db != 0 {
		goto bX
	}
	p = J
bY:
	gY = m.G1
	if gY != 0 {
		goto bZ
	}
	ae = base.B2i32(p == 0)
b0:
	gZ = m.G1
	if gZ == 0 {
		goto b1
	}
b2:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(ad == 1) != 0 {
		goto b3
	}
	bU = p
b4:
	g4 = m.G1
	if g4 == 0 {
		bV = bU
		goto p
	}
	af = bU
f:
	g5 = m.G1
	if g5 == 0 {
		goto b5
	}
	aK = af
	aL = y
b6:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(ad == 2) != 0 {
		goto b7
	}
b8:
	g8 = m.G1
	if g8 == 0 {
		goto b9
	}
	aM = aK
ca:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ad == 3) != 0 {
		goto cb
	}
	dg = aM
cc:
	bV = dg
p:
	he = m.G1
	if he == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ho = m.G1
	if ho == 1 {
		e = ab
		f = aH
		g = I
		h = ac
		j = ao
		i = 9
		goto a
	}
	aS = dh
	goto aF
bP:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	gH = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = gG
	y = gJ
	c8 = gH
	c9 = gI
	goto bQ
c:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aQ
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	dh = 0
	goto q
bR:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ad = gQ
	goto bS
bT:
	gS = m.G0
	da = gS - 16
	m.G0 = da
	n = da
	aJ = base.B2i32(J&1 == 0)
	goto bU
bV:
	db = gT
	goto bW
bX:
	gU = m.G1
	dc = 0
	if base.B2i32(gU == dc)|base.B2i32(ad == dc) != 0 {
		goto ce
	}
	bT = J
cf:
	gX = m.G1
	if gX == 0 {
		bV = bT
		goto p
	}
	p = bT
	goto bY
ce:
	m.StepsLeft = b - 1
	gV = Fn7340(m, J, y)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aN = J
		aO = y
		aP = aJ
		aQ = 0
		goto c
	}
	bT = gV
	goto cf
bZ:
	ae = aJ
	goto b0
b1:
	if ae != 0 {
		af = p
		goto f
	}
	if p&2 != 0 {
		af = p
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if g0&31 != 10 {
		af = p
		goto f
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g2 = Fn4171(m, p, y)
	a = m.M
	b = m.StepsLeft
	dd = 1
	g3 = m.G1
	if g3 == dd {
		aN = p
		aO = y
		aP = ae
		aQ = dd
		goto c
	}
	bU = g2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	aK = n + 12
	aL = n + 8
	goto b6
b7:
	de = 1
	m.StepsLeft = b - 1
	Fn7301(m, aK, aL, de)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == de {
		aN = aK
		aO = aL
		aP = ae
		aQ = 2
		goto c
	}
	goto b8
b9:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = ha
	goto ca
cb:
	df = 1
	m.StepsLeft = b - 1
	hc = Fn10737(m, aM, 43, df, n)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == df {
		aN = aM
		aO = aL
		aP = ae
		aQ = 3
		goto c
	}
	dg = hc
	goto cc
cd:
	m.G0 = n + 16
	dh = bV
	goto q
aG:
	bW = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	K = aS
	z = 3
	di = bW
	dj = bW
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	ag = bW
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	o = di
	aU = dj
cl:
	hI = m.G1
	if aU != 0 {
		goto cm
	}
	dl = 1
cn:
	if dl != 0 {
		goto co
	}
	q = K
cp:
	hN = m.G1
	if hN != 0 {
		goto cq
	}
	ah = base.B2i32(q == 0)
cr:
	hO = m.G1
	if hO == 0 {
		goto cs
	}
ct:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(ag == 1) != 0 {
		goto cu
	}
	bY = q
cv:
	hT = m.G1
	if hT == 0 {
		bZ = bY
		goto r
	}
	ai = bY
g:
	hU = m.G1
	if hU == 0 {
		goto cw
	}
	aV = ai
	aW = z
cx:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(ag == 2) != 0 {
		goto cy
	}
cz:
	hX = m.G1
	if hX == 0 {
		goto cA
	}
	aX = aV
cB:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(ag == 3) != 0 {
		goto cC
	}
	dq = aX
cD:
	bZ = dq
r:
	h3 = m.G1
	if h3 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		e = aS
		f = aH
		g = I
		h = ac
		j = ao
		i = 10
		goto a
	}
	ds = dr
	goto aH
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aT)))
	hw = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = hv
	z = hy
	di = hw
	dj = hx
	goto ch
d:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = a1
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a0
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 16
	dr = 0
	goto s
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = hF
	goto cj
ck:
	hH = m.G0
	dk = hH - 16
	m.G0 = dk
	o = dk
	aU = base.B2i32(K&1 == 0)
	goto cl
cm:
	dl = hI
	goto cn
co:
	hJ = m.G1
	dm = 0
	if base.B2i32(hJ == dm)|base.B2i32(ag == dm) != 0 {
		goto cF
	}
	bX = K
cG:
	hM = m.G1
	if hM == 0 {
		bZ = bX
		goto r
	}
	q = bX
	goto cp
cF:
	m.StepsLeft = b - 1
	hK = Fn7341(m, K, z)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		aY = K
		aZ = z
		a0 = aU
		a1 = 0
		goto d
	}
	bX = hK
	goto cG
cq:
	ah = aU
	goto cr
cs:
	if ah != 0 {
		ai = q
		goto g
	}
	if q&2 != 0 {
		ai = q
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(q)))
	if hP&31 != 10 {
		ai = q
		goto g
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hR = Fn4176(m, q, z)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hS = m.G1
	if hS == dn {
		aY = q
		aZ = z
		a0 = ah
		a1 = dn
		goto d
	}
	bY = hR
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	aV = o + 12
	aW = o + 8
	goto cx
cy:
	do = 1
	m.StepsLeft = b - 1
	Fn7301(m, aV, aW, do)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == do {
		aY = aV
		aZ = aW
		a0 = ah
		a1 = 2
		goto d
	}
	goto cz
cA:
	hY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = hZ
	goto cB
cC:
	dp = 1
	m.StepsLeft = b - 1
	h1 = Fn10737(m, aX, 45, dp, o)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == dp {
		aY = aX
		aZ = aW
		a0 = ah
		a1 = 3
		goto d
	}
	dq = h1
	goto cD
cE:
	m.G0 = o + 16
	dr = bZ
	goto s
aI:
	aj = b0
	goto aJ
aK:
	du = ie
	goto aL
aM:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b1 = aj
cI:
	ik = m.G1
	if ik == 0 {
		u = b1
		goto b
	}
	dv = b1
	goto aN
cH:
	m.StepsLeft = b - 1
	ii = Fn7333(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		e = l
		f = t
		g = r
		h = aj
		j = C
		i = 11
		goto a
	}
	b1 = ii
	goto cI
aO:
	a3 = 2
	if l == 0 {
		u = a3
		goto b
	}
	if l&2 != 0 {
		u = a3
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(l)))
	if im&31 != 10 {
		u = a3
		goto b
	}
	b2 = a3
	goto aP
aQ:
	io = m.G1
	if io == 2 {
		goto cJ
	}
	a4 = l
	b3 = r
cK:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cL
	}
	dx = 0
cM:
	if base.B2i32(iv == 0)|base.B2i32(dx == 0) != 0 {
		goto cN
	}
	dy = a4
cO:
	iF = m.G1
	if iF == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iP = m.G1
	if iP == 1 {
		e = l
		f = t
		g = r
		h = b2
		j = C
		i = 12
		goto a
	}
	dB = dA
	goto aR
cJ:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(dw)))
	iu = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	a4 = it
	b3 = iu
	goto cK
cQ:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = a4
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = b3
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dA = 0
	goto t
cL:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	dx = iC
	goto cM
cN:
	m.StepsLeft = b - 1
	iD = Fn4181(m, a4, b3, 47)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cQ
	}
	dy = iD
	goto cO
cP:
	dA = dy
	goto t
aS:
	m.StepsLeft = b - 1
	iR = Fn7334(m, u, r)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		e = l
		f = t
		g = r
		h = u
		j = C
		i = 13
		goto a
	}
	L = iR
	goto aT
aU:
	if t == 0 {
		cc = L
		goto k
	}
	a5 = base.B2i32(L&1 == 0)
	goto aV
aW:
	if a5 != 0 {
		dQ = a5
		a9 = L
		goto a1
	}
	dC = 0
	dD = L >> 1
	dE = dC - dD
	dF = base.B2i32(dD == -1073741824)
	if dF != dC {
		b4 = dF
		a6 = dE
		goto aX
	}
	dG = 1
	m.StepsLeft = b
	return dE<<(uint(dG)%32) | dG
aY:
	b5 = 0
	iW = m.G1
	if iW == 2 {
		goto cR
	}
	ak = a6
	dH = b5
	dI = b5
cS:
	i4 = m.G1
	if i4 == 2 {
		goto cT
	}
	dJ = b5
cU:
	jb = m.G1
	if jb == 0 {
		goto cV
	}
	a7 = dH
	a8 = dI
cW:
	jd = m.G1
	dL = 0
	if base.B2i32(jd == dL)|base.B2i32(dJ == dL) != 0 {
		goto cX
	}
	A = a7
cY:
	jg = m.G1
	if jg == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jr = m.G1
	if jr == 1 {
		e = b4
		f = t
		g = a6
		h = u
		j = C
		i = 14
		goto a
	}
	ca = dP
	goto aZ
cR:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 12
	i0 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	i2 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ak = i1
	dH = i2
	dI = i3
	goto cS
c0:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = a8
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 12
	dP = 0
	goto u
cT:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	dJ = ja
	goto cU
cV:
	dK = ak >> 31
	jc = *(*int32)(unsafe.Add(a, _consts[63]))
	a7 = jc
	a8 = dK ^ ak - dK
	goto cW
cX:
	b7 = 1
	m.StepsLeft = b - 1
	je = Fn4097(m, a7, b7, b7)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == b7 {
		goto c0
	}
	A = je
	goto cY
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b8&16384 != 0 {
		goto c1
	}
	jh = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = a8
	dN = b8
	dO = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dO
	if ak < 0 {
		goto c3
	}
c4:
	dP = A
	goto u
c1:
	dM = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	dN = dM
	dO = a8
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(A))) = dN & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ca
a2:
	ju = m.G1
	if ju == 2 {
		goto c5
	}
	ba = a9
c6:
	jB = m.G1
	if jB == 2 {
		goto c7
	}
	cb = 0
c8:
	jI = m.G1
	dR = 0
	if base.B2i32(jI == dR)|base.B2i32(cb == dR) != 0 {
		goto c9
	}
	N = ba
da:
	jL = m.G1
	if jL == 0 {
		goto db
	}
dc:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(cb == 1) != 0 {
		goto dd
	}
	dT = N
de:
	jQ = m.G1
	if jQ == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j1 = m.G1
	if j1 == 1 {
		e = dQ
		f = t
		g = a9
		h = u
		j = C
		i = 15
		goto a
	}
	dY = dX
	goto a3
c5:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	ba = jA
	goto c6
w:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = dV
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + dW
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dU
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + dW
	dX = 0
	goto v
c7:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	cb = jH
	goto c8
c9:
	m.StepsLeft = b - 1
	jJ = Fn4113(m, ba)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		dU = ba
		dV = 0
		goto w
	}
	N = jJ
	goto da
db:
	jM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = jM ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jO = Fn4116(m, N)
	a = m.M
	b = m.StepsLeft
	dS = 1
	jP = m.G1
	if jP == dS {
		dU = N
		dV = dS
		goto w
	}
	dT = jO
	goto de
df:
	dX = dT
	goto v
a4:
	m.StepsLeft = b
	return cc
}
func Fn7336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, dZ, d0, d1, d2, d3, Q, d4, d5, d6, d7, c, t, bi, ci, d8 int32
	var d9, ea, eb, ec, ed, ee, d, ef, k, eg, eh, cj, ao, ck, R, bj int32
	var ei, cl, ej, ek, bk, el, ap, cm, em, cn, S, bl, en, eo, co, ep int32
	var bm, eq, bn, bo, er, es, et, bp, eu, aq, cp, ev, cq, ar, bq, ew int32
	var ex, ey, br, ez, cr, cs, ct, T, eA, as, eB, at, bs, U, cu, cv int32
	var eC, bt, eD, bu, au, cw, cx, cy, av, bv, bw, bx, eE, by, eF, eG int32
	var eH, eI, eJ, bz, eK, eL, eM, V, cz, cA, eN, eO, eP, eQ, eR, eS int32
	var eT, cB, eU, cC, eV, aw, ax, eW, cD, bA, eX, eY, x, eZ, bB, cE int32
	var e0, cF, cG, e1, e2, e3, e4, e5, e6, bC, e7, e8, e9, cH, fa, bD int32
	var fb, F, cI, G, bE, fc, fd, bF, cJ, cK, bG, cL, cM, bH, W, ay int32
	var fe, bI, ff, fg, fh, fi, fj, bJ, fk, fl, fm, X, cN, cO, fn, fo int32
	var fp, fq, fr, fs, ft, cP, fu, cQ, fv, az, aA, fw, cR, bK, fx, fy int32
	var y, fz, bL, cS, fA, cT, cU, fB, fC, fD, fE, fF, fG, bM, fH, fI int32
	var fJ, cV, fK, bN, fL, aB, Y, Z, aa, fM, fN, aC, fO, fP, fQ, H int32
	var bO, z, aD, fR, aE, fS, aF, cW, cX, cY, fT, aG, bP, bQ, fU, fV int32
	var fW, ab, bR, bS, fX, bT, aH, aI, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var aJ, f6, f7, f8, f9, ga, gb, gc, bU, gd, cZ, ge, gf, I, gg, gh int32
	var gi, gj, c0, gk, c1, gl, c2, c3, gm, gn, gp, gq, gr, c4, gs, gt int32
	var gu, gv, gw, c5, gx, bV, gy, J, aK, K, bW, gz, aL, gA, bX, gB int32
	var gC, gD, gE, gF, aM, gG, gH, gI, gJ, L, A, c6, c7, gK, gL, gM int32
	var gN, gO, gP, gQ, ac, gR, gS, c8, n, aN, gT, c9, gU, da, gV, gW int32
	var bY, gX, p, gY, ad, gZ, g0, g1, g2, db, g3, bZ, g4, ae, g5, aO int32
	var aP, g6, dc, g7, g8, g9, ha, aQ, hb, dd, hc, hd, de, b0, he, aR int32
	var aS, aT, aU, hf, hg, hh, hi, hj, hk, aV, hl, hm, hn, df, ho, aW int32
	var hp, b1, hq, hr, hs, ht, hu, aX, hv, hw, hx, hy, N, B, dg, dh int32
	var hz, hA, hB, hC, hD, hE, hF, af, hG, hH, di, o, aY, hI, dj, hJ int32
	var dk, hK, hL, b2, hM, q, hN, ag, hO, hP, hQ, hR, dl, hS, b3, hT int32
	var ah, hU, aZ, a0, hV, dm, hW, hX, hY, hZ, a1, h0, dn, h1, h2, do int32
	var b4, h3, a2, a3, a4, a5, h4, h5, h6, h7, h8, h9, a6, ia, ib, ic int32
	var dp, id, dq, l, a7, r, s, ie, dr, ig, ai, ds, ih, ii, ij, b5 int32
	var ik, dt, il, a8, im, b6, in, io, ip, iq, ir, is, du, it, iu, a9 int32
	var b7, iv, iw, ix, iy, iz, iA, iB, iC, dv, iD, iE, dw, iF, iG, iH int32
	var iI, iJ, iK, iL, dx, iM, iN, iO, dy, iP, dz, u, iQ, iR, iS, O int32
	var iT, ba, iU, dA, dB, dC, dD, dE, b8, bb, iV, b9, iW, iX, iY, iZ int32
	var i0, ca, i1, i2, i3, aj, dF, dG, i4, i5, i6, i7, i8, i9, ja, dH int32
	var jb, dI, jc, bc, bd, jd, dJ, cb, je, jf, C, jg, cc, dK, jh, dL int32
	var dM, ji, jj, jk, jl, jm, jn, cd, jo, jp, jq, dN, jr, ce, js, dO int32
	var be, jt, ju, jv, jw, jx, jy, jz, jA, bf, jB, jC, jD, jE, jF, jG int32
	var jH, cf, jI, dP, jJ, jK, P, jL, jM, jN, jO, dQ, jP, dR, jQ, dS int32
	var dT, jR, jS, jT, jU, jV, dU, jW, jX, jY, jZ, j0, dV, j1, dW, cg int32
	var j2, e, f, g, h, i, j3, j4, j5, j6, j7, j8, ak, j9, ka, kb int32
	var kc, v, dX, bg, ch, dY, al, D, am, E, an, w, j float64
	_ = eC
	bh = 0
	dZ = m.G1
	if dZ == 2 {
		goto x
	}
	c = l0
	t = l1
	bi = bh
	ci = bh
	v = float64(0)
y:
	d8 = m.G1
	if d8 == 2 {
		goto z
	}
	d = bh
A:
	ef = m.G1
	if ef != 0 {
		goto B
	}
	k = c & 1
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	R = t
	bj = bi
E:
	ei = m.G1
	cl = 0
	if base.B2i32(ei == cl)|base.B2i32(d == cl) != 0 {
		goto F
	}
	bk = bj
G:
	el = m.G1
	if el == 0 {
		H = c
		bO = R
		z = bk
		aD = k
		E = v
		goto i
	}
	ap = R
	cm = bk
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	S = ap
	bl = cm
	bg = v
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bm = bl
L:
	eq = m.G1
	if eq == 0 {
		ct = S
		T = bm
		D = bg
		goto M
	}
	bn = S
	bo = bm
	ch = bg
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bp = bo
P:
	eu = m.G1
	if eu != 0 {
		goto Q
	}
	dY = base.F64_convert_i32_s(bp)
R:
	aq = bn
	cp = bp
	al = dY
S:
	ev = m.G1
	if ev == 0 {
		goto T
	}
	ar = aq
	bq = cp
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	br = bq
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	cs = ar
Y:
	ct = cs
	T = br
	D = al
M:
	eA = m.G1
	if eA != 0 {
		goto Z
	}
	as = base.B2i32(T&1 == 0)
aa:
	eB = m.G1
	if eB == 0 {
		goto ab
	}
	av = c
	bv = as
	bw = T
	bx = k
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	bD = av
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
	F = bD
	cI = bv
	G = bw
	bE = bx
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
	bH = F
	W = cI
	ay = bE
ai:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bN = bH
ak:
	fL = m.G1
	if fL == 0 {
		l = bN
		a7 = W
		r = G
		s = ay
		w = D
		goto e
	}
	aB = bN
	Y = W
	Z = G
	aa = ay
	am = D
f:
	fM = m.G1
	if fM == 0 {
		goto al
	}
	aC = aB
am:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fQ = m.G1
	if fQ == 0 {
		goto ap
	}
	H = aC
	bO = Y
	z = Z
	aD = aa
	E = am
i:
	fR = m.G1
	if fR != 0 {
		goto aq
	}
	aE = H & 2
ar:
	fS = m.G1
	if fS == 0 {
		goto as
	}
	aG = H
	bP = aE
	bQ = aD
at:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fW = m.G1
	if fW == 0 {
		goto aw
	}
	ab = aG
	bR = bP
	bS = bQ
ax:
	fX = m.G1
	if fX == 0 {
		goto ay
	}
	aH = bR
	aI = bS
az:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bV = ab
aB:
	gy = m.G1
	if gy == 0 {
		l = bV
		a7 = aH
		r = z
		s = aI
		w = E
		goto e
	}
	J = bV
	aK = aH
	K = z
	bW = aI
	an = E
j:
	gz = m.G1
	if gz != 0 {
		goto aC
	}
	aL = 0
aD:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aW = aK
aF:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dq = J
aH:
	l = dq
	a7 = aW
	r = K
	s = aL
	w = an
e:
	ie = m.G1
	dr = 1
	ig = m.G1
	if ig != 0 {
		goto aI
	}
	ai = base.B2i32(l&dr == 0)
aJ:
	if ai != 0 {
		goto aK
	}
	ds = dr
aL:
	if ds != 0 {
		goto aM
	}
	dt = ai
aN:
	il = m.G1
	if il == 0 {
		goto aO
	}
	b6 = dt
aP:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dz = b6
aR:
	u = dz
b:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	O = r
aT:
	iT = m.G1
	if iT == 0 {
		goto aU
	}
	ba = l
aV:
	iU = m.G1
	if iU == 0 {
		goto aW
	}
	b8 = ba
	bb = O
aX:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ce = b8
aZ:
	js = m.G1
	if js == 0 {
		goto a0
	}
	dO = ce
	be = bb
a1:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dW = be
a3:
	cg = dW
k:
	j2 = m.G1
	if j2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 24
	d3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	kc = *(*float64)(unsafe.Add(a, uint32(Q)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = d4
	t = d7
	bi = d5
	ci = d6
	v = kc
	goto y
a:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = i
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(ak)+16)) = j
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 24
	m.StepsLeft = b
	return 0
z:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	d = ee
	goto A
B:
	k = ci
	goto C
D:
	if k != 0 {
		ap = t
		cm = bi
		goto H
	}
	eh = base.B2i32(c == 0)
	if c == 0 {
		aB = c
		Y = t
		Z = eh
		aa = k
		am = v
		goto f
	}
	cj = c & 2
	if cj != 0 {
		aB = c
		Y = t
		Z = cj
		aa = k
		am = v
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 10 {
		aB = c
		Y = t
		Z = ao
		aa = k
		am = v
		goto f
	}
	ck = base.B2i32(ao&8192 == 0)
	if ao&8192 == 0 {
		bn = t
		bo = ck
		ch = v
		goto N
	}
	R = 0 - t
	bj = ck
	goto E
F:
	m.StepsLeft = b - 1
	ej = Fn7330(m, 10, R)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		e = c
		f = R
		g = bj
		h = k
		j = v
		i = 0
		goto a
	}
	bk = ej
	goto G
I:
	dX = float64(4)
	cn = base.B2i32(c < 2)
	if c < 2 {
		aq = ap
		cp = cn
		al = dX
		goto S
	}
	S = 0 - ap
	bl = cn
	bg = dX
	goto J
K:
	m.StepsLeft = b - 1
	eo = Fn7330(m, 10, S)
	a = m.M
	b = m.StepsLeft
	co = 1
	ep = m.G1
	if ep == co {
		e = c
		f = S
		g = bl
		h = k
		j = bg
		i = co
		goto a
	}
	bm = eo
	goto L
O:
	m.StepsLeft = b - 1
	es = Fn4205(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		e = c
		f = bn
		g = bo
		h = k
		j = ch
		i = 2
		goto a
	}
	bp = es
	goto P
Q:
	dY = ch
	goto R
T:
	cq = 1
	if base.F64_lt(al, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cg = cq
		goto k
	}
	ar = 0 - aq
	bq = cq
	goto U
V:
	m.StepsLeft = b - 1
	ex = Fn7330(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		e = c
		f = ar
		g = bq
		h = k
		j = al
		i = 3
		goto a
	}
	br = ex
	goto W
X:
	cr = base.B2i32(k == 0)
	if k == 0 {
		H = c
		bO = cr
		z = br
		aD = k
		E = al
		goto i
	}
	cs = cr
	goto Y
Z:
	as = ct
	goto aa
ab:
	if as != 0 {
		F = c
		cI = as
		G = T
		bE = k
		goto ag
	}
	at = 0
	bs = 1
	U = c >> (uint(bs) % 32)
	cu = T >> (uint(bs) % 32)
	cv = cu + U - bs
	eC = base.B2i32(U < at)
	if U < at {
		goto a5
	}
	bt = cv
a6:
	eD = base.I32_rem_s(bt, cu)
	bu = bt - eD
	if U < at {
		goto a7
	}
	au = bu
a8:
	cw = 0
	cx = base.B2i32(au+1073741824 < cw)
	if cx == cw {
		goto a9
	}
	av = au
	bv = cx
	bw = bu
	bx = cv
	goto ac
a5:
	bt = at - U
	goto a6
a7:
	au = 0 - bu
	goto a8
a9:
	cy = 1
	m.StepsLeft = b
	return au<<(uint(cy)%32) | cy
ad:
	by = 0
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	V = av
	cz = by
	cA = by
bb:
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	cB = by
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	aw = cz
	ax = cA
bf:
	eW = m.G1
	cD = 0
	if base.B2i32(eW == cD)|base.B2i32(cB == cD) != 0 {
		goto bg
	}
	x = aw
bh:
	eZ = m.G1
	if eZ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		e = av
		f = bv
		g = bw
		h = bx
		j = D
		i = 4
		goto a
	}
	bD = cH
	goto ae
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bz)))
	eL = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	V = eK
	cz = eL
	cA = eM
	goto bb
bj:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ax
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cH = 0
	goto l
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cB = eT
	goto bd
be:
	cC = V >> 31
	eV = *(*int32)(unsafe.Add(a, _consts[63]))
	aw = eV
	ax = cC ^ V - cC
	goto bf
bg:
	bA = 1
	m.StepsLeft = b - 1
	eX = Fn4097(m, aw, bA, bA)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == bA {
		goto bj
	}
	x = eX
	goto bh
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB&16384 != 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ax
	cF = bB
	cG = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cG
	if V < 0 {
		goto bm
	}
bn:
	cH = x
	goto l
bk:
	cE = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	cF = cE
	cG = ax
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(x))) = cF & -8193
	goto bn
af:
	m.StepsLeft = b
	return bD
ah:
	fd = base.B2i32(0 <= F)
	if 0 <= F {
		J = F
		aK = fd
		K = G
		bW = bE
		an = D
		goto j
	}
	bF = 1
	cJ = 0
	cK = F >> (uint(bF) % 32)
	bG = cJ - cK
	cL = base.B2i32(cK == -1073741824)
	if cL != cJ {
		bH = cL
		W = bG
		ay = bF
		goto ai
	}
	cM = 1
	l = bG<<(uint(cM)%32) | cM
	a7 = bG
	r = G
	s = bF
	w = D
	goto e
aj:
	bI = 0
	ff = m.G1
	if ff == 2 {
		goto bo
	}
	X = W
	cN = bI
	cO = bI
bp:
	fn = m.G1
	if fn == 2 {
		goto bq
	}
	cP = bI
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	az = cN
	aA = cO
bt:
	fw = m.G1
	cR = 0
	if base.B2i32(fw == cR)|base.B2i32(cP == cR) != 0 {
		goto bu
	}
	y = az
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fK = m.G1
	if fK == 1 {
		e = bH
		f = W
		g = G
		h = ay
		j = D
		i = 5
		goto a
	}
	bN = cV
	goto ak
bo:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	X = fk
	cN = fl
	cO = fm
	goto bp
bx:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aA
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 12
	cV = 0
	goto m
bq:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cP = ft
	goto br
bs:
	cQ = X >> 31
	fv = *(*int32)(unsafe.Add(a, _consts[63]))
	az = fv
	aA = cQ ^ X - cQ
	goto bt
bu:
	bK = 1
	m.StepsLeft = b - 1
	fx = Fn4097(m, az, bK, bK)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == bK {
		goto bx
	}
	y = fx
	goto bv
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if bL&16384 != 0 {
		goto by
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aA
	cT = bL
	cU = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cU
	if X < 0 {
		goto bA
	}
bB:
	cV = y
	goto m
by:
	cS = bL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	cT = cS
	cU = aA
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(y))) = cT & -8193
	goto bB
al:
	fN = *(*int32)(unsafe.Add(a, _consts[62]))
	aC = fN
	goto am
an:
	m.StepsLeft = b - 1
	Fn4959(m, aC, 16829728, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		e = aC
		f = Y
		g = Z
		h = aa
		j = am
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aE = bO
	goto ar
as:
	if aE == 0 {
		goto bC
	}
	cX = aE
	cY = aD
bD:
	fT = *(*int32)(unsafe.Add(a, _consts[62]))
	aG = fT
	bP = cX
	bQ = cY
	goto at
bC:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	cW = base.B2i32(aF&31 == 10)
	if aF&31 == 10 {
		ab = H
		bR = aF
		bS = cW
		goto ax
	}
	cX = aF
	cY = cW
	goto bD
au:
	m.StepsLeft = b - 1
	Fn4959(m, aG, 16829728, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = aG
		f = bP
		g = z
		h = bQ
		j = E
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bT = bR & 8192
	if bT != 0 {
		J = ab
		aK = bT
		K = z
		bW = bS
		an = E
		goto j
	}
	aH = bT
	aI = 1
	goto az
aA:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	aJ = ab
bF:
	f6 = m.G1
	if f6 == 2 {
		goto bG
	}
	bU = 0
bH:
	gd = m.G1
	cZ = 0
	if base.B2i32(gd == cZ)|base.B2i32(bU == cZ) != 0 {
		goto bI
	}
	I = aJ
bJ:
	gg = m.G1
	if gg == 0 {
		goto bK
	}
bL:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bU == 1) != 0 {
		goto bM
	}
	c1 = I
bN:
	gl = m.G1
	if gl == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gx = m.G1
	if gx == 1 {
		e = ab
		f = aH
		g = z
		h = aI
		j = E
		i = 8
		goto a
	}
	bV = c5
	goto aB
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	aJ = f5
	goto bF
o:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = c3
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + c4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = c2
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + c4
	c5 = 0
	goto n
bG:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bU = gc
	goto bH
bI:
	m.StepsLeft = b - 1
	ge = Fn4113(m, aJ)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		c2 = aJ
		c3 = 0
		goto o
	}
	I = ge
	goto bJ
bK:
	gh = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = gh ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gj = Fn4116(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gk = m.G1
	if gk == c0 {
		c2 = I
		c3 = c0
		goto o
	}
	c1 = gj
	goto bN
bO:
	c5 = c1
	goto n
aC:
	aL = bW
	goto aD
aE:
	bX = 0
	gB = m.G1
	if gB == 2 {
		goto bP
	}
	L = K
	A = 3
	c6 = bX
	c7 = bX
bQ:
	gK = m.G1
	if gK == 2 {
		goto bR
	}
	ac = bX
bS:
	gR = m.G1
	if gR == 0 {
		goto bT
	}
	n = c6
	aN = c7
bU:
	gT = m.G1
	if aN != 0 {
		goto bV
	}
	c9 = 1
bW:
	if c9 != 0 {
		goto bX
	}
	p = L
bY:
	gY = m.G1
	if gY != 0 {
		goto bZ
	}
	ad = base.B2i32(p == 0)
b0:
	gZ = m.G1
	if gZ == 0 {
		goto b1
	}
b2:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(ac == 1) != 0 {
		goto b3
	}
	bZ = p
b4:
	g4 = m.G1
	if g4 == 0 {
		b0 = bZ
		goto p
	}
	ae = bZ
g:
	g5 = m.G1
	if g5 == 0 {
		goto b5
	}
	aO = ae
	aP = A
b6:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(ac == 2) != 0 {
		goto b7
	}
b8:
	g8 = m.G1
	if g8 == 0 {
		goto b9
	}
	aQ = aO
ca:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ac == 3) != 0 {
		goto cb
	}
	de = aQ
cc:
	b0 = de
p:
	he = m.G1
	if he == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ho = m.G1
	if ho == 1 {
		e = J
		f = aK
		g = K
		h = aL
		j = an
		i = 9
		goto a
	}
	aW = df
	goto aF
bP:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)))
	gH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = gG
	A = gJ
	c6 = gH
	c7 = gI
	goto bQ
c:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aU
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	df = 0
	goto q
bR:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ac = gQ
	goto bS
bT:
	gS = m.G0
	c8 = gS - 16
	m.G0 = c8
	n = c8
	aN = base.B2i32(L&1 == 0)
	goto bU
bV:
	c9 = gT
	goto bW
bX:
	gU = m.G1
	da = 0
	if base.B2i32(gU == da)|base.B2i32(ac == da) != 0 {
		goto ce
	}
	bY = L
cf:
	gX = m.G1
	if gX == 0 {
		b0 = bY
		goto p
	}
	p = bY
	goto bY
ce:
	m.StepsLeft = b - 1
	gV = Fn7341(m, L, A)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aR = L
		aS = A
		aT = aN
		aU = 0
		goto c
	}
	bY = gV
	goto cf
bZ:
	ad = aN
	goto b0
b1:
	if ad != 0 {
		ae = p
		goto g
	}
	if p&2 != 0 {
		ae = p
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if g0&31 != 10 {
		ae = p
		goto g
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g2 = Fn4176(m, p, A)
	a = m.M
	b = m.StepsLeft
	db = 1
	g3 = m.G1
	if g3 == db {
		aR = p
		aS = A
		aT = ad
		aU = db
		goto c
	}
	bZ = g2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aO = n + 12
	aP = n + 8
	goto b6
b7:
	dc = 1
	m.StepsLeft = b - 1
	Fn7301(m, aO, aP, dc)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == dc {
		aR = aO
		aS = aP
		aT = ad
		aU = 2
		goto c
	}
	goto b8
b9:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = ha
	goto ca
cb:
	dd = 1
	m.StepsLeft = b - 1
	hc = Fn10737(m, aQ, 45, dd, n)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == dd {
		aR = aQ
		aS = aP
		aT = ad
		aU = 3
		goto c
	}
	de = hc
	goto cc
cd:
	m.G0 = n + 16
	df = b0
	goto q
aG:
	b1 = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	N = J
	B = aW
	dg = b1
	dh = b1
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	af = b1
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	o = dg
	aY = dh
cl:
	hI = m.G1
	if aY != 0 {
		goto cm
	}
	dj = 1
cn:
	if dj != 0 {
		goto co
	}
	q = N
cp:
	hN = m.G1
	if hN != 0 {
		goto cq
	}
	ag = base.B2i32(q == 0)
cr:
	hO = m.G1
	if hO == 0 {
		goto cs
	}
ct:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(af == 1) != 0 {
		goto cu
	}
	b3 = q
cv:
	hT = m.G1
	if hT == 0 {
		b4 = b3
		goto r
	}
	ah = b3
h:
	hU = m.G1
	if hU == 0 {
		goto cw
	}
	aZ = ah
	a0 = B
cx:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(af == 2) != 0 {
		goto cy
	}
cz:
	hX = m.G1
	if hX == 0 {
		goto cA
	}
	a1 = aZ
cB:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(af == 3) != 0 {
		goto cC
	}
	do = a1
cD:
	b4 = do
r:
	h3 = m.G1
	if h3 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		e = J
		f = aW
		g = K
		h = aL
		j = an
		i = 10
		goto a
	}
	dq = dp
	goto aH
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aX)))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	N = hv
	B = hy
	dg = hw
	dh = hx
	goto ch
d:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = a5
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 16
	dp = 0
	goto s
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	af = hF
	goto cj
ck:
	hH = m.G0
	di = hH - 16
	m.G0 = di
	o = di
	aY = base.B2i32(N&1 == 0)
	goto cl
cm:
	dj = hI
	goto cn
co:
	hJ = m.G1
	dk = 0
	if base.B2i32(hJ == dk)|base.B2i32(af == dk) != 0 {
		goto cF
	}
	b2 = N
cG:
	hM = m.G1
	if hM == 0 {
		b4 = b2
		goto r
	}
	q = b2
	goto cp
cF:
	m.StepsLeft = b - 1
	hK = Fn7340(m, N, B)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		a2 = N
		a3 = B
		a4 = aY
		a5 = 0
		goto d
	}
	b2 = hK
	goto cG
cq:
	ag = aY
	goto cr
cs:
	if ag != 0 {
		ah = q
		goto h
	}
	if q&2 != 0 {
		ah = q
		goto h
	}
	hP = *(*int32)(unsafe.Add(a, uint32(q)))
	if hP&31 != 10 {
		ah = q
		goto h
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hR = Fn4171(m, q, B)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hS = m.G1
	if hS == dl {
		a2 = q
		a3 = B
		a4 = ag
		a5 = dl
		goto d
	}
	b3 = hR
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	aZ = o + 12
	a0 = o + 8
	goto cx
cy:
	dm = 1
	m.StepsLeft = b - 1
	Fn7301(m, aZ, a0, dm)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == dm {
		a2 = aZ
		a3 = a0
		a4 = ag
		a5 = 2
		goto d
	}
	goto cz
cA:
	hY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = hZ
	goto cB
cC:
	dn = 1
	m.StepsLeft = b - 1
	h1 = Fn10737(m, a1, 43, dn, o)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == dn {
		a2 = a1
		a3 = a0
		a4 = ag
		a5 = 3
		goto d
	}
	do = h1
	goto cD
cE:
	m.G0 = o + 16
	dp = b4
	goto s
aI:
	ai = a7
	goto aJ
aK:
	ds = ie
	goto aL
aM:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b5 = ai
cI:
	ik = m.G1
	if ik == 0 {
		u = b5
		goto b
	}
	dt = b5
	goto aN
cH:
	m.StepsLeft = b - 1
	ii = Fn7333(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		e = l
		f = ai
		g = r
		h = s
		j = w
		i = 11
		goto a
	}
	b5 = ii
	goto cI
aO:
	a8 = 2
	if l == 0 {
		u = a8
		goto b
	}
	if l&2 != 0 {
		u = a8
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(l)))
	if im&31 != 10 {
		u = a8
		goto b
	}
	b6 = a8
	goto aP
aQ:
	io = m.G1
	if io == 2 {
		goto cJ
	}
	a9 = l
	b7 = r
cK:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cL
	}
	dv = 0
cM:
	if base.B2i32(iv == 0)|base.B2i32(dv == 0) != 0 {
		goto cN
	}
	dw = a9
cO:
	iF = m.G1
	if iF == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iP = m.G1
	if iP == 1 {
		e = l
		f = b6
		g = r
		h = s
		j = w
		i = 12
		goto a
	}
	dz = dy
	goto aR
cJ:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(du)))
	iu = *(*int32)(unsafe.Add(a, uint32(du)+4))
	a9 = it
	b7 = iu
	goto cK
cQ:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a9
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = b7
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dy = 0
	goto t
cL:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	dv = iC
	goto cM
cN:
	m.StepsLeft = b - 1
	iD = Fn4181(m, a9, b7, 47)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cQ
	}
	dw = iD
	goto cO
cP:
	dy = dw
	goto t
aS:
	m.StepsLeft = b - 1
	iR = Fn7334(m, u, r)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		e = l
		f = u
		g = r
		h = s
		j = w
		i = 13
		goto a
	}
	O = iR
	goto aT
aU:
	if s == 0 {
		cg = O
		goto k
	}
	ba = base.B2i32(O&1 == 0)
	goto aV
aW:
	if ba != 0 {
		dO = ba
		be = O
		goto a1
	}
	dA = 0
	dB = O >> 1
	dC = dA - dB
	dD = base.B2i32(dB == -1073741824)
	if dD != dA {
		b8 = dD
		bb = dC
		goto aX
	}
	dE = 1
	m.StepsLeft = b
	return dC<<(uint(dE)%32) | dE
aY:
	b9 = 0
	iW = m.G1
	if iW == 2 {
		goto cR
	}
	aj = bb
	dF = b9
	dG = b9
cS:
	i4 = m.G1
	if i4 == 2 {
		goto cT
	}
	dH = b9
cU:
	jb = m.G1
	if jb == 0 {
		goto cV
	}
	bc = dF
	bd = dG
cW:
	jd = m.G1
	dJ = 0
	if base.B2i32(jd == dJ)|base.B2i32(dH == dJ) != 0 {
		goto cX
	}
	C = bc
cY:
	jg = m.G1
	if jg == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jr = m.G1
	if jr == 1 {
		e = b8
		f = u
		g = bb
		h = s
		j = w
		i = 14
		goto a
	}
	ce = dN
	goto aZ
cR:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 12
	i0 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aj = i1
	dF = i2
	dG = i3
	goto cS
c0:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = bd
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 12
	dN = 0
	goto u
cT:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	dH = ja
	goto cU
cV:
	dI = aj >> 31
	jc = *(*int32)(unsafe.Add(a, _consts[63]))
	bc = jc
	bd = dI ^ aj - dI
	goto cW
cX:
	cb = 1
	m.StepsLeft = b - 1
	je = Fn4097(m, bc, cb, cb)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == cb {
		goto c0
	}
	C = je
	goto cY
cZ:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if cc&16384 != 0 {
		goto c1
	}
	jh = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bd
	dL = cc
	dM = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dM
	if aj < 0 {
		goto c3
	}
c4:
	dN = C
	goto u
c1:
	dK = cc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	dL = dK
	dM = bd
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(C))) = dL & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ce
a2:
	ju = m.G1
	if ju == 2 {
		goto c5
	}
	bf = be
c6:
	jB = m.G1
	if jB == 2 {
		goto c7
	}
	cf = 0
c8:
	jI = m.G1
	dP = 0
	if base.B2i32(jI == dP)|base.B2i32(cf == dP) != 0 {
		goto c9
	}
	P = bf
da:
	jL = m.G1
	if jL == 0 {
		goto db
	}
dc:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(cf == 1) != 0 {
		goto dd
	}
	dR = P
de:
	jQ = m.G1
	if jQ == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j1 = m.G1
	if j1 == 1 {
		e = dO
		f = u
		g = be
		h = s
		j = w
		i = 15
		goto a
	}
	dW = dV
	goto a3
c5:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	bf = jA
	goto c6
w:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = dT
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + dU
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dS
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + dU
	dV = 0
	goto v
c7:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	cf = jH
	goto c8
c9:
	m.StepsLeft = b - 1
	jJ = Fn4113(m, bf)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		dS = bf
		dT = 0
		goto w
	}
	P = jJ
	goto da
db:
	jM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jM ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jO = Fn4116(m, P)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	jP = m.G1
	if jP == dQ {
		dS = P
		dT = dQ
		goto w
	}
	dR = jO
	goto de
df:
	dV = dR
	goto v
a4:
	m.StepsLeft = b
	return cg
}
func Fn7371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, ea, eb, ec, ed, ee, L, ef, eg, eh, ei, C, z, b0, b1, ej int32
	var ek, el, em, en, eo, ep, f, eq, er, b2, am, d, es, V, et, b3 int32
	var b4, W, p, an, eu, b5, ao, ev, b6, a7, ew, ex, ey, ez, eA, a8 int32
	var eB, eC, eD, X, b7, b8, eE, eF, eG, eH, eI, eJ, eK, b9, eL, ca int32
	var eM, ap, aq, eN, cb, a9, eO, eP, D, eQ, ba, cc, eR, cd, ce, eS int32
	var eT, eU, eV, eW, eX, bb, eY, eZ, e0, cf, e1, Y, e2, cg, e3, e4 int32
	var e5, e6, e7, ch, e8, e9, ar, ci, fa, fb, fc, fd, fe, ff, fg, cj int32
	var fh, fi, as, at, fj, ck, fk, fl, cl, fm, fn, fo, fp, fq, fr, fs int32
	var cm, ft, fu, fv, cn, co, fw, bc, fx, Z, bd, fy, au, aa, be, av int32
	var aw, ab, ac, bf, fz, cp, fA, fB, fC, fD, fE, cq, fF, fG, ax, cr int32
	var fH, fI, fJ, fK, fL, fM, fN, cs, fO, fP, ay, az, fQ, ct, fR, fS int32
	var cu, fT, fU, fV, fW, fX, fY, fZ, cv, f0, f1, f2, cw, f3, bg, f4 int32
	var E, h, cx, f5, aA, f6, cy, f7, F, f8, aB, f9, bh, ga, gb, gc int32
	var gd, ge, bi, gf, gg, gh, ad, cz, cA, gi, gj, gk, gl, gm, gn, gp int32
	var cB, gq, cC, gr, aC, aD, gs, cD, bj, gt, gu, G, gv, bk, cE, gw int32
	var cF, cG, gx, gy, gz, gA, gB, gC, bl, gD, gE, gF, cH, gG, ae, gH int32
	var gI, gJ, bm, gK, aE, H, gL, bn, cI, cJ, bo, cK, cL, cM, cN, bp int32
	var aF, cO, cP, cQ, bq, aG, cR, cS, br, cT, cU, aH, cV, cW, cX, cY int32
	var aI, bs, gM, gN, cZ, c0, bt, gO, c1, gP, gQ, gR, gS, gT, c2, gU int32
	var bu, gV, gW, gX, gY, gZ, g0, g1, bv, g2, c3, g3, g4, aJ, g5, g6 int32
	var c4, g7, c5, g8, c6, c7, g9, ha, hb, hc, hd, he, c8, hf, hg, hh int32
	var c9, hi, da, bw, hj, db, hk, aK, aL, hl, bx, hm, hn, ho, hp, hq int32
	var N, hr, hs, ht, hu, hv, hw, by, aM, aN, aO, dc, dd, hx, hy, hz int32
	var hA, hB, hC, hD, bz, hE, hF, bA, de, hG, hH, hI, aP, aQ, bB, hJ int32
	var df, dg, hK, hL, A, hM, hN, dh, aR, aS, bC, hO, di, dj, dk, hP int32
	var dl, dm, dn, do, hQ, dp, hR, hS, dq, dr, ds, dt, hT, hU, hV, hW int32
	var hX, hY, O, hZ, h0, h1, du, h2, r, h3, aT, h4, dv, h5, bD, bE int32
	var h6, h7, aU, h8, h9, af, ag, ia, dw, ib, ic, id, ie, ig, dx, ih int32
	var ii, aV, dy, ij, ik, il, im, in, io, ip, dz, iq, ir, aW, aX, is int32
	var dA, it, iu, dB, iv, iw, ix, iy, iz, iA, iB, dC, iC, iD, iE, dD int32
	var iF, bF, iG, ah, ai, P, iH, aY, Q, iI, dE, iJ, iK, iL, iM, aj int32
	var iN, dF, iO, iP, bG, iQ, s, I, dG, iR, aZ, iS, bH, iT, iU, iV int32
	var dH, u, v, t, iW, bI, bJ, bK, iX, dI, iY, iZ, i0, i1, i2, i3 int32
	var i4, dJ, i5, i6, i7, i8, i9, ja, jb, dK, jc, jd, bL, je, dL, dM int32
	var jf, jg, jh, ji, jj, jk, jl, dN, jm, jn, jo, jp, jq, jr, js, i int32
	var j, k, l, jt, ju, jv, jw, jx, jy, R, jz, jA, jB int32
	var dO, jC, jD, c, e, g, w, dP, dQ, ak, dR, a0, a1, a2, a3, dS float64
	var a4, dT, dU, bM, dV, dW, bN, dX, q, B, jE, bO, J, K, S, T float64
	var x, y, bP, bQ, n, o float64
	var al, bR, U, dY, dZ, d0, d1, bS, d2, d3, d4, bT, bU, bV, d5, d6 int64
	var bW, bX, a5, bY, d7, bZ, d8, d9 int64
	a6 = 0
	dO = float64(0)
	ea = m.G1
	if ea == 2 {
		goto x
	}
	C = l0
	z = l1
	b0 = a6
	b1 = a6
	c = dO
	e = dO
y:
	ej = m.G1
	if ej == 2 {
		goto z
	}
	f = a6
A:
	eq = m.G1
	if eq == 0 {
		goto B
	}
	am = b0
	d = b1
C:
	es = m.G1
	if es == 0 {
		goto D
	}
	V = am
E:
	et = m.G1
	if et == 0 {
		goto F
	}
	W = C
	p = z
	an = V
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	ao = an
I:
	ev = m.G1
	b6 = 0
	if base.B2i32(ev == b6)|base.B2i32(f == b6) != 0 {
		goto J
	}
	Y = W
K:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bc = ao
M:
	fx = m.G1
	if fx == 0 {
		u = Y
		v = p
		t = bc
		x = c
		y = e
		goto b
	}
	Z = Y
	bd = bc
g:
	fy = m.G1
	if fy == 0 {
		goto N
	}
	ab = Z
	ac = p
	bf = bd
O:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	bg = bf
Q:
	f4 = m.G1
	if f4 == 0 {
		u = ab
		v = ac
		t = bg
		x = c
		y = e
		goto b
	}
	E = ab
	h = ac
	cx = bg
R:
	f5 = m.G1
	if f5 != 0 {
		goto S
	}
	aA = base.B2i32(h == 0)
T:
	f6 = m.G1
	if f6 == 0 {
		goto U
	}
	F = aA
V:
	f8 = m.G1
	if f8 == 0 {
		goto W
	}
	aB = E
X:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	ae = aB
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	bm = F
ab:
	gK = m.G1
	if gK == 0 {
		u = ae
		v = h
		t = bm
		x = c
		y = e
		goto b
	}
	aE = ae
	H = bm
ac:
	gL = m.G1
	if gL == 0 {
		goto ad
	}
	aI = aE
	bs = h
	q = c
	B = e
ae:
	gM = m.G1
	if gM == 0 {
		goto af
	}
	bt = aI
ag:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	da = bt
ai:
	bw = da
aj:
	hj = m.G1
	if hj == 0 {
		goto ak
	}
	aK = bw
	aL = bs
al:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
	r = aK
an:
	h3 = m.G1
	if h3 == 0 {
		goto ao
	}
	aT = aL
ap:
	h4 = m.G1
	if h4 == 0 {
		goto aq
	}
	bE = aT
ar:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aU = bE
d:
	h8 = m.G1
	if h8 == 0 {
		goto au
	}
	af = r
	ag = aU
av:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	bF = H
ax:
	iG = m.G1
	if iG == 0 {
		u = af
		v = ag
		t = bF
		x = q
		y = B
		goto b
	}
	ah = af
	ai = ag
	P = bF
	J = q
	K = B
e:
	iH = m.G1
	if iH == 0 {
		goto ay
	}
	aY = ah
	Q = ai
az:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	iK = m.G1
	if iK == 0 {
		goto aC
	}
	aj = aY
aD:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	bG = P
aF:
	iQ = m.G1
	if iQ == 0 {
		u = aj
		v = Q
		t = bG
		x = J
		y = K
		goto b
	}
	s = aj
	I = Q
	dG = bG
	S = J
	T = K
aG:
	iR = m.G1
	if iR == 0 {
		goto aH
	}
	bH = dG
aI:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
	dH = bH
aK:
	u = s
	v = I
	t = dH
	x = S
	y = T
b:
	iW = m.G1
	if iW == 0 {
		goto aL
	}
	bI = u
	bJ = v
	bK = t
	bP = x
	bQ = y
h:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 32
	ee = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(L)))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jC = *(*float64)(unsafe.Add(a, uint32(L)+16))
	jD = *(*float64)(unsafe.Add(a, uint32(L)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = ef
	z = ei
	b0 = eg
	b1 = eh
	c = jC
	e = jD
	goto y
a:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = l
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = o
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 32
	m.StepsLeft = b
	return 0
z:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	f = ep
	goto A
B:
	er = m.G0
	b2 = er - 16
	m.G0 = b2
	am = base.B2i32(C&1 == 0)
	d = b2
	goto C
D:
	if am != 0 {
		s = C
		I = z
		dG = am
		S = c
		T = e
		goto aG
	}
	V = base.B2i32(z&1 == 0)
	goto E
F:
	if V != 0 {
		E = C
		h = z
		cx = V
		goto R
	}
	if z == 1 {
		bI = C
		bJ = z
		bK = V
		bP = c
		bQ = e
		goto h
	}
	b3 = 1
	b4 = C >> (uint(b3) % 32)
	W = b4
	p = z >> (uint(b3) % 32)
	an = base.B2i32(b4 != -1073741824)
	goto G
H:
	if an != 0 {
		Z = W
		bd = an
		goto g
	}
	b5 = base.B2i32(p != -1)
	if p != -1 {
		Z = W
		bd = b5
		goto g
	}
	ao = b5
	goto I
J:
	a7 = 0
	ew = m.G1
	if ew == 2 {
		goto aP
	}
	X = 1073741824
	b7 = a7
	b8 = a7
aQ:
	eE = m.G1
	if eE == 2 {
		goto aR
	}
	b9 = a7
aS:
	eL = m.G1
	if eL == 0 {
		goto aT
	}
	ap = b7
	aq = b8
aU:
	eN = m.G1
	cb = 0
	if base.B2i32(eN == cb)|base.B2i32(b9 == cb) != 0 {
		goto aV
	}
	D = ap
aW:
	eQ = m.G1
	if eQ == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e1 = m.G1
	if e1 == 1 {
		i = W
		j = p
		k = ao
		n = c
		o = e
		l = 0
		goto a
	}
	Y = cf
	goto K
aP:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	eC = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	X = eB
	b7 = eC
	b8 = eD
	goto aQ
aY:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	cf = 0
	goto i
aR:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b9 = eK
	goto aS
aT:
	ca = X >> 31
	eM = *(*int32)(unsafe.Add(a, _consts[63]))
	ap = eM
	aq = ca ^ X - ca
	goto aU
aV:
	a9 = 1
	m.StepsLeft = b - 1
	eO = Fn4097(m, ap, a9, a9)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == a9 {
		goto aY
	}
	D = eO
	goto aW
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if ba&16384 != 0 {
		goto aZ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aq
	cd = ba
	ce = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ce
	if X < 0 {
		goto a1
	}
a2:
	cf = D
	goto i
aZ:
	cc = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	cd = cc
	ce = aq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(D))) = cd & -8193
	goto a2
L:
	cg = 0
	e3 = m.G1
	if e3 == 2 {
		goto a3
	}
	ar = 1
	ci = cg
a4:
	fa = m.G1
	if fa == 2 {
		goto a5
	}
	cj = cg
a6:
	fh = m.G1
	if fh == 0 {
		goto a7
	}
	at = ci
a8:
	fj = m.G1
	ck = 0
	if base.B2i32(fj == ck)|base.B2i32(cj == ck) != 0 {
		goto a9
	}
	cl = ar
ba:
	fm = m.G1
	if fm == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	co = 1
	fw = m.G1
	if fw == co {
		i = Y
		j = p
		k = ao
		n = c
		o = e
		l = co
		goto a
	}
	bc = cn
	goto M
a3:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ar = e8
	ci = e9
	goto a4
bc:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = at
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	cn = 0
	goto j
a5:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cj = fg
	goto a6
a7:
	fi = m.G0
	as = fi - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	at = as
	goto a8
a9:
	m.StepsLeft = b - 1
	fk = Fn3889(m, 2, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bc
	}
	cl = fk
	goto ba
bb:
	m.G0 = at + 16
	cn = cl
	goto j
N:
	au = base.I32_div_s(Z, p)
	aa = Z - au*p
	if 0 < p {
		goto bd
	}
	if aa <= 0 {
		be = aa
		av = au
		goto k
	}
be:
	be = aa + p
	av = au - 1
k:
	aw = 1
	ab = be<<(uint(aw)%32) | aw
	ac = av<<(uint(aw)%32) | aw
	bf = av
	goto O
bd:
	if aa < 0 {
		goto be
	}
	be = aa
	av = au
	goto k
P:
	cp = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	ax = ab
	cr = cp
bg:
	fH = m.G1
	if fH == 2 {
		goto bh
	}
	cs = cp
bi:
	fO = m.G1
	if fO == 0 {
		goto bj
	}
	az = cr
bk:
	fQ = m.G1
	ct = 0
	if base.B2i32(fQ == ct)|base.B2i32(cs == ct) != 0 {
		goto bl
	}
	cu = ax
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f3 = m.G1
	if f3 == 1 {
		i = ab
		j = ac
		k = bf
		n = c
		o = e
		l = 2
		goto a
	}
	bg = cw
	goto Q
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ax = fF
	cr = fG
	goto bg
bo:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ax
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	cw = 0
	goto l
bh:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cs = fN
	goto bi
bj:
	fP = m.G0
	ay = fP - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	az = ay
	goto bk
bl:
	m.StepsLeft = b - 1
	fR = Fn3889(m, 2, az)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bo
	}
	cu = fR
	goto bm
bn:
	m.G0 = az + 16
	cw = cu
	goto l
S:
	aA = cx
	goto T
U:
	if aA != 0 {
		ah = E
		ai = h
		P = aA
		J = c
		K = e
		goto e
	}
	cy = h & 2
	if cy != 0 {
		ah = E
		ai = h
		P = cy
		J = c
		K = e
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = f7&31 - 4
	goto V
W:
	switch F {
	case 0:
		aE = E
		H = F
		goto ac
	default:
		ah = E
		ai = h
		P = F
		J = c
		K = e
		goto e
	case 6:
	}
	aB = E >> 1
	goto X
Y:
	bh = 0
	ga = m.G1
	if ga == 2 {
		goto bp
	}
	ad = aB
	cz = bh
	cA = bh
bq:
	gi = m.G1
	if gi == 2 {
		goto br
	}
	cB = bh
bs:
	gq = m.G1
	if gq == 0 {
		goto bt
	}
	aC = cz
	aD = cA
bu:
	gs = m.G1
	cD = 0
	if base.B2i32(gs == cD)|base.B2i32(cB == cD) != 0 {
		goto bv
	}
	G = aC
bw:
	gv = m.G1
	if gv == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gG = m.G1
	if gG == 1 {
		i = aB
		j = h
		k = F
		n = c
		o = e
		l = 3
		goto a
	}
	ae = cH
	goto Z
bp:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 12
	ge = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ad = gf
	cz = gg
	cA = gh
	goto bq
by:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aD
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	cH = 0
	goto m
br:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cB = gp
	goto bs
bt:
	cC = ad >> 31
	gr = *(*int32)(unsafe.Add(a, _consts[63]))
	aC = gr
	aD = cC ^ ad - cC
	goto bu
bv:
	bj = 1
	m.StepsLeft = b - 1
	gt = Fn4097(m, aC, bj, bj)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == bj {
		goto by
	}
	G = gt
	goto bw
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if bk&16384 != 0 {
		goto bz
	}
	gw = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aD
	cF = bk
	cG = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cG
	if ad < 0 {
		goto bB
	}
bC:
	cH = G
	goto m
bz:
	cE = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	cF = cE
	cG = aD
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(G))) = cF & -8193
	goto bC
aa:
	m.StepsLeft = b - 1
	gI = Fn4187(m, ae, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		i = ae
		j = h
		k = F
		n = c
		o = e
		l = 4
		goto a
	}
	bm = gI
	goto ab
ad:
	g = *(*float64)(unsafe.Add(a, uint32(h+12)))
	bn = base.F64_eq(g, g)
	if bn == 0 {
		goto bD
	}
	if base.F64_eq(g, float64(0)) != 0 {
		bI = aE
		bJ = bn
		bK = H
		bP = c
		bQ = g
		goto h
	}
	cI = aE >> 1
	w = base.F64_convert_i32_s(cI)
	al = base.I64_reinterpret_f64(g)
	bR = al << 1
	if bR == 0 {
		goto n
	}
	if base.F64_ne(g, g) != 0 {
		goto n
	}
	U = base.I64_reinterpret_f64(w)
	cJ = 2047
	bo = base.I32_wrap_i64(int64(uint64(U)>>52)) & cJ
	if bo != cJ {
		goto bE
	}
n:
	dP = base.F64_mul(w, g)
	ak = base.F64_div(dP, dP)
c:
	cV = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cV != 0 {
		goto bF
	}
	dR = w
bG:
	if cI != 0 {
		goto bH
	}
	a0 = w
bI:
	a1 = base.F64_div(base.F64_sub(w, a0), g)
	d9 = base.I64_reinterpret_f64(a1)
	cW = base.I32_wrap_i64(int64(uint64(d9)>>52)) & 2047
	if uint32(cW) <= 1074 {
		goto bJ
	}
	dU = a1
bK:
	bM = dU
bL:
	cX = base.F64_lt(base.F64_mul(g, a0), float64(0))
	if cX != 0 {
		goto bM
	}
	dV = bM
bN:
	if cX != 0 {
		goto bO
	}
	dW = math.Float64frombits(uint64(0x8000000000000000))
bP:
	cY = cV
	bN = dV
	dX = base.F64_add(a0, dW)
bQ:
	aI = base.B2i32(base.F64_lt(bN, float64(1.073741824e+09)) == 0)
	bs = cY
	q = bN
	B = dX
	goto ae
bD:
	cY = bn
	bN = g
	dX = g
	goto bQ
bE:
	dY = U << 1
	if uint64(dY) <= uint64(bR) {
		goto bR
	}
	cK = base.I32_wrap_i64(int64(uint64(al)>>52)) & 2047
	if bo == 0 {
		goto bS
	}
	aF = bo
	bS = U&4503599627370495 | 4503599627370496
bT:
	if cK == 0 {
		goto bU
	}
	aG = cK
	bT = al&4503599627370495 | 4503599627370496
bV:
	if aG < aF {
		goto bW
	}
	bW = bS
	br = aF
bX:
	bX = bW - bT
	if bX < 0 {
		a5 = bW
		goto o
	}
	if bX != 0 {
		a5 = bX
		goto o
	}
	ak = base.F64_mul(w, float64(0))
	goto c
bR:
	if bR == dY {
		goto bY
	}
	dQ = w
bZ:
	ak = dQ
	goto c
bY:
	dQ = base.F64_mul(w, float64(0))
	goto bZ
bS:
	cL = 0
	dZ = U << 12
	if 0 <= dZ {
		goto b0
	}
	bp = cL
b1:
	aF = bp
	bS = U << (uint(base.I64_extend_i32_u(1-bp)) % 64)
	goto bT
b0:
	d0 = dZ
	cM = cL
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM - 1
	d1 = d0 << 1
	if 0 <= d1 {
		d0 = d1
		cM = cN
		goto b2
	}
	bp = cN
	goto b1
bU:
	cO = 0
	d2 = al << 12
	if 0 <= d2 {
		goto b3
	}
	bq = cO
b4:
	aG = bq
	bT = al << (uint(base.I64_extend_i32_u(1-bq)) % 64)
	goto bV
b3:
	d3 = d2
	cP = cO
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cP - 1
	d4 = d3 << 1
	if 0 <= d4 {
		d3 = d4
		cP = cQ
		goto b5
	}
	bq = cQ
	goto b4
bW:
	bU = bS
	cR = aF
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU - bT
	if bV < 0 {
		d5 = bU
		goto p
	}
	if bV != 0 {
		d5 = bV
		goto p
	}
	ak = base.F64_mul(w, float64(0))
	goto c
b7:
	bW = d6
	br = aG
	goto bX
p:
	d6 = d5 << 1
	cS = cR - 1
	if aG < cS {
		bU = d6
		cR = cS
		goto b6
	}
	goto b7
o:
	if uint64(a5) <= 4503599627370495 {
		goto b8
	}
	bZ = a5
	aH = br
b9:
	if 0 < aH {
		goto ca
	}
	d8 = int64(uint64(bZ) >> (uint(base.I64_extend_i32_u(1-aH)) % 64))
cb:
	ak = base.F64_reinterpret_i64(U&int64(-9223372036854775807-1) | d8)
	goto c
b8:
	bY = a5
	cT = br
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = cT - 1
	d7 = bY << 1
	if uint64(bY) < 2251799813685248 {
		bY = d7
		cT = cU
		goto cc
	}
	bZ = d7
	aH = cU
	goto b9
ca:
	d8 = bZ - 4503599627370496 | base.I64_extend_i32_u(aH)<<52
	goto cb
bF:
	dR = ak
	goto bG
bH:
	a0 = dR
	goto bI
bJ:
	if uint32(cW) <= 1021 {
		goto cd
	}
	a2 = base.F64_abs(a1)
	a3 = base.F64_sub(base.F64_add(base.F64_add(a2, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a2)
	if base.F64_gt(a3, float64(0.5)) != 0 {
		goto ce
	}
	dS = base.F64_add(a2, a3)
	if base.F64_le(a3, float64(-0.5)) == 0 {
		a4 = dS
		goto q
	}
	a4 = base.F64_add(dS, float64(1))
q:
	if d9 < 0 {
		goto cf
	}
	dT = a4
cg:
	dU = dT
	goto bK
cd:
	bM = base.F64_mul(a1, float64(0))
	goto bL
ce:
	a4 = base.F64_add(base.F64_add(a2, a3), float64(-1))
	goto q
cf:
	dT = base.F64_neg(a4)
	goto cg
bM:
	dV = base.F64_add(bM, float64(-1))
	goto bN
bO:
	dW = g
	goto bP
af:
	if aI != 0 {
		c0 = aI
		goto r
	}
	gN = base.B2i32(base.F64_ge(q, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(q, float64(-1.073741824e+09)) == 0 {
		c0 = gN
		goto r
	}
	cZ = 1
	bw = base.I32_trunc_sat_f64_s(q)<<(uint(cZ)%32) | cZ
	goto aj
r:
	bt = c0
	goto ag
ah:
	c1 = 0
	gP = m.G1
	if gP == 2 {
		goto ch
	}
	bO = q
	bu = c1
ci:
	gV = m.G1
	if gV == 2 {
		goto cj
	}
	bv = c1
ck:
	g2 = m.G1
	c3 = 0
	if base.B2i32(g2 == c3)|base.B2i32(bv == c3) != 0 {
		goto cl
	}
	aJ = bu
cm:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bv == 1) != 0 {
		goto cn
	}
	c5 = aJ
co:
	g8 = m.G1
	if g8 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hi = m.G1
	if hi == 1 {
		i = bt
		j = bs
		k = H
		n = q
		o = B
		l = 5
		goto a
	}
	da = c9
	goto ai
ch:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	jE = *(*float64)(unsafe.Add(a, uint32(c2)))
	gU = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bO = jE
	bu = gU
	goto ci
t:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = c7
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*float64)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	c9 = 0
	goto s
cj:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bv = g1
	goto ck
cl:
	m.StepsLeft = b - 1
	g3 = Fn4155(m, bO)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		c6 = bu
		c7 = 0
		goto t
	}
	aJ = g3
	goto cm
cn:
	m.StepsLeft = b - 1
	g6 = Fn4116(m, aJ)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	g7 = m.G1
	if g7 == c4 {
		c6 = aJ
		c7 = c4
		goto t
	}
	c5 = g6
	goto co
cp:
	c9 = c5
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	db = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	hk = *(*int32)(unsafe.Add(a, _consts[65]))
	aK = db
	aL = hk
	goto al
am:
	bx = 0
	hm = m.G1
	if hm == 2 {
		goto cq
	}
	by = aK
	aM = aL
	aN = 4
	aO = 20
	dc = bx
	dd = bx
cr:
	hx = m.G1
	if hx == 2 {
		goto cs
	}
	bz = bx
ct:
	hE = m.G1
	if hE == 0 {
		goto cu
	}
	aP = by
	aQ = dc
	bB = dd
cv:
	hJ = m.G1
	df = 0
	if base.B2i32(hJ == df)|base.B2i32(bz == df) != 0 {
		goto cw
	}
	A = aP
cx:
	hM = m.G1
	hN = m.G1
	if hN != 0 {
		goto cy
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if A&3 != 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR&31 != 26 {
		goto f
	}
	if aR&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR & -131078
	dj = aR
	dk = dh
cz:
	hP = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	dl = dj
	dm = dk
	dn = base.B2i32(hP&64 == 0)
cA:
	if dn != 0 {
		goto cB
	}
	do = 1
cC:
	if do != 0 {
		goto cD
	}
cE:
	hS = m.G1
	if hS == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h2 = m.G1
	if h2 == 1 {
		i = aK
		j = aL
		k = H
		n = q
		o = B
		l = 6
		goto a
	}
	r = du
	goto an
cq:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 24
	hq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(N)))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = hr
	aM = hw
	aN = hs
	aO = ht
	dc = hu
	dd = hv
	goto cr
v:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = dt
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bB
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 24
	du = 0
	goto u
cs:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bz = hD
	goto ct
cu:
	hF = m.G0
	bA = hF - 16
	m.G0 = bA
	de = 12
	hG = *(*int32)(unsafe.Add(a, uint32(by+28)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG+de)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+328)))
	aP = hI
	aQ = bA
	bB = bA + de
	goto cv
cw:
	dg = 1
	m.StepsLeft = b - 1
	hK = Fn5519(m, aP, aM, aN, dg, aO, bB)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == dg {
		dq = aP
		dr = aN
		ds = aO
		dt = 0
		goto v
	}
	A = hK
	goto cx
cy:
	dl = aN
	dm = aO
	dn = aM
	goto cA
f:
	aS = int32(uint32(dh-12) >> 2)
	bC = 127
	hO = base.B2i32(uint32(aS) < uint32(bC))
	if uint32(aS) < uint32(bC) {
		goto cG
	}
	di = bC
cH:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = di<<19 | 1610612736
	dj = hO
	dk = aS
	goto cz
cG:
	di = aS
	goto cH
cB:
	do = hM
	goto cC
cD:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bz == 1) != 0 {
		goto cI
	}
cJ:
	goto cE
cI:
	m.StepsLeft = b - 1
	Fn5520(m, A)
	a = m.M
	b = m.StepsLeft
	dp = 1
	hR = m.G1
	if hR == dp {
		dq = A
		dr = dl
		ds = dm
		dt = dp
		goto v
	}
	goto cJ
cF:
	m.G0 = aQ + 16
	du = A
	goto u
ao:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = B
	aT = base.B2i32(r == 0)
	goto ap
aq:
	if aT != 0 {
		aU = aT
		goto d
	}
	dv = r & 3
	if dv != 0 {
		aU = dv
		goto d
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bD = h5 & 8
	if bD != 0 {
		aU = bD
		goto d
	}
	bE = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10463(m, r)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = r
		j = bE
		k = H
		n = q
		o = B
		l = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = h9
	ag = r
	goto av
aw:
	dw = 0
	ib = m.G1
	if ib == 2 {
		goto cK
	}
	aV = ag
	dy = dw
cL:
	ij = m.G1
	if ij == 2 {
		goto cM
	}
	dz = dw
cN:
	iq = m.G1
	if iq == 0 {
		goto cO
	}
	aX = dy
cP:
	is = m.G1
	dA = 0
	if base.B2i32(is == dA)|base.B2i32(dz == dA) != 0 {
		goto cQ
	}
	dB = aV
cR:
	iv = m.G1
	if iv == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iF = m.G1
	if iF == 1 {
		i = af
		j = ag
		k = H
		n = q
		o = B
		l = 8
		goto a
	}
	bF = dD
	goto ax
cK:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 8
	ig = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(dx)))
	ii = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aV = ih
	dy = ii
	goto cL
cT:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aV
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aX
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	dD = 0
	goto w
cM:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	dz = ip
	goto cN
cO:
	ir = m.G0
	aW = ir - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	aX = aW
	goto cP
cQ:
	m.StepsLeft = b - 1
	it = Fn3889(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cT
	}
	dB = it
	goto cR
cS:
	m.G0 = aX + 16
	dD = dB
	goto w
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	aY = d + 12
	Q = d + 8
	goto az
aA:
	dE = 1
	m.StepsLeft = b - 1
	Fn7301(m, aY, Q, dE)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == dE {
		i = aY
		j = Q
		k = P
		n = J
		o = K
		l = 9
		goto a
	}
	goto aB
aC:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = iM
	goto aD
aE:
	dF = 1
	m.StepsLeft = b - 1
	iO = Fn10737(m, aj, 3713, dF, d)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == dF {
		i = aj
		j = Q
		k = P
		n = J
		o = K
		l = 10
		goto a
	}
	bG = iO
	goto aF
aH:
	aZ = 2
	if s == 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	if s&2 != 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(s)))
	if iS&31 != 10 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	bH = aZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	iU = Fn4187(m, s, I)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		i = s
		j = I
		k = bH
		n = S
		o = T
		l = 11
		goto a
	}
	dH = iU
	goto aK
aL:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
aM:
	dI = 0
	iY = m.G1
	if iY == 2 {
		goto cU
	}
	dJ = dI
cV:
	i5 = m.G1
	if i5 == 2 {
		goto cW
	}
	dK = dI
cX:
	jc = m.G1
	if jc == 0 {
		goto cY
	}
	bL = dJ
cZ:
	je = m.G1
	dL = 0
	if base.B2i32(je == dL)|base.B2i32(dK == dL) != 0 {
		goto c0
	}
c1:
	jg = m.G1
	if jg == 0 {
		goto c2
	}
c3:
	jr = m.G1
	if jr == 1 {
		i = bI
		j = bJ
		k = bK
		n = bP
		o = bQ
		l = 12
		goto a
	}
	goto aN
cU:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dJ = i4
	goto cV
c4:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dM
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	dN = 4
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + dN
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bL
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + dN
	goto c3
cW:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dK = jb
	goto cX
cY:
	jd = *(*int32)(unsafe.Add(a, _consts[66]))
	bL = jd
	goto cZ
c0:
	dM = 0
	m.StepsLeft = b - 1
	Fn4959(m, bL, 16952362, dM)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cO, cP, cQ, cR, cS, A, cT, cU, cV, cW, cX, cY, cZ, c0, T int32
	var c, y, br, ad, bs, O, aF, c1, c2, c3, c4, c5, c6, c7, j, c8 int32
	var c9, bt, ae, P, da, Q, db, bu, bv, dc, dd, de, df, dg, dh, di int32
	var E, dj, dk, dl, dm, dn, do, dp, bw, dq, bx, dr, ds, dt, by, du int32
	var dv, bz, bA, dw, dx, dy, dz, dA, dB, bB, dC, dD, dE, dF, dG, bC int32
	var dH, U, dI, aG, dJ, dK, af, aH, dL, bD, dM, dN, B, aI, aJ, dO int32
	var bE, bF, V, x, dP, bG, ag, bH, dQ, bI, dR, dS, bJ, bK, bL, ah int32
	var aK, ai, dT, bM, dU, dV, dW, dX, dY, bN, dZ, aL, d0, d1, d2, d3 int32
	var d4, d5, d6, aM, d7, bO, d8, d9, aj, ea, eb, bP, ec, bQ, ed, bR int32
	var bS, ee, ef, eg, eh, ei, ej, bT, ek, el, em, bU, en, aN, eo, h int32
	var W, ak, ep, aO, bV, eq, bW, aP, g, er, bX, bY, aQ, es, bZ, et int32
	var eu, aR, ev, aS, ew, b0, X, R, ex, b1, aT, ey, b2, ez, eA, eB int32
	var eC, eD, b3, eE, eF, aU, aV, eG, eH, eI, eJ, eK, eL, eM, eN, b4 int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, b5, eW, eX, eY, eZ, e0, e, e1 int32
	var e2, e3, d, e4, e5, b6, b7, e6, aW, al, e7, b8, aX, e8, e9, fa int32
	var fb, fc, aY, fd, fe, ff, G, b9, ca, fg, fh, fi, fj, fk, fl, fm int32
	var aZ, fn, fo, cb, a0, am, fp, fq, an, fr, cc, fs, ft, a1, fu, fv int32
	var ao, fw, cd, fx, fy, a2, fz, ce, cf, cg, ch, fA, fB, fC, fD, fE int32
	var fF, a3, fG, fH, fI, fJ, fK, ci, fL, fM, fN, fO, fP, fQ, fR, F int32
	var fS, fT, fU, fV, fW, fX, fY, cj, fZ, ck, f0, f1, f2, cl, f3, f4 int32
	var cm, cn, f5, f6, f7, f8, f9, ga, co, gb, gc, gd, ge, gf, cp, gg int32
	var S, gh, gi, cq, cr, gj, cs, gk, gl, a4, gm, ap, gn, ct, gp, gq int32
	var gr, Y, gs, cu, a5, gt, gu, gv, gw, gx, a6, gy, gz, gA, H, cv int32
	var cw, gB, gC, gD, gE, gF, gG, gH, a7, gI, gJ, cx, a8, aq, gK, gL int32
	var ar, gM, cy, gN, gO, a9, gP, gQ, as, gR, cz, gS, gT, ba, gU, cA int32
	var cB, cC, cD, gV, gW, gX, gY, gZ, g0, bb, g1, g2, g3, g4, g5, at int32
	var cE, bc, bd, g6, g7, g8, be, bf, g9, ha, cF, hb, hc, I, hd, bg int32
	var he, hf, hg, hh, hi, J, hj, hk, hl, hm, hn, ho, hp, Z, au, av int32
	var bh, aw, bi, bj, hq, hr, hs, ht, hu, hv, hw, ax, hx, cG, bk, hy int32
	var hz, ay, hA, az, hB, bl, hC, hD, cH, bm, hE, cI, hF, hG, aA, hH int32
	var cJ, hI, hJ, hK, bn, bo, bp, hL, hM, hN, hO, hP, hQ, K, hR, hS int32
	var hT, cK, hU, C, hV, hW, cL, cM, cN, k, l, i, n, o, hX, aa int32
	var aB, ab, aC, aD, hY, hZ, h0, q, r, s, t, u, v, h1, h2, h3 int32
	var h4, h5, h6, D, h7, h8, h9 int32
	var ia, L, z, ac, ib, bq, f, p, aE, w float64
	N = 0
	cO = m.G1
	if cO == 2 {
		goto y
	}
	T = l0
	c = l1
	y = l2
	br = N
	ad = N
	bs = N
	L = float64(0)
	O = N
	aF = N
z:
	c1 = m.G1
	if c1 == 2 {
		goto A
	}
	j = N
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	ae = br
	P = bs
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	Q = ae
F:
	db = m.G1
	bu = 0
	if base.B2i32(db == bu)|base.B2i32(j == bu) != 0 {
		goto G
	}
	U = T
H:
	dI = m.G1
	if dI == 0 {
		goto I
	}
	af = U
	aH = ad
J:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 1) != 0 {
		goto K
	}
L:
	dN = m.G1
	if dN == 0 {
		goto M
	}
	B = af
	aI = Q
	aJ = aH
f:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = aI
	x = aJ
O:
	dP = m.G1
	if dP == 0 {
		goto P
	}
	ah = B
	aK = V
	ac = L
	ai = O
Q:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
	aN = aK
S:
	eo = m.G1
	if eo == 0 {
		k = ah
		l = c
		i = aN
		n = x
		p = ac
		o = ai
		goto a
	}
	h = ah
	W = aN
	f = ac
	ak = ai
g:
	ep = m.G1
	if ep == 0 {
		goto T
	}
	aP = W
	g = ak
U:
	er = m.G1
	if er == 0 {
		goto V
	}
	aQ = aP
W:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
	aR = aQ
Y:
	ev = m.G1
	if ev == 0 {
		k = h
		l = c
		i = aR
		n = x
		p = f
		o = g
		goto a
	}
	aS = aR
h:
	ew = m.G1
	if ew == 0 {
		goto Z
	}
	X = aS
	R = x
aa:
	ex = m.G1
	if ex == 0 {
		goto ab
	}
	aT = h
ac:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(j == 4) != 0 {
		goto ad
	}
ae:
	e0 = m.G1
	if e0 == 0 {
		goto af
	}
	e = aT
ag:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(j == 5) != 0 {
		goto ah
	}
	d = R
ai:
	e4 = m.G1
	if e4 == 0 {
		goto aj
	}
	al = X
ak:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(j == 6) != 0 {
		goto al
	}
am:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	S = al
ao:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto ap
	}
	cq = base.B2i32(S == 2)
aq:
	if cq != 0 {
		goto ar
	}
	cr = 1
as:
	if cr != 0 {
		goto at
	}
	ap = S
au:
	gn = m.G1
	if y != 0 {
		goto av
	}
	ct = 1
aw:
	if ct != 0 {
		goto ax
	}
	be = c
	bf = ap
ay:
	g9 = m.G1
	if g9 == 0 {
		goto az
	}
	I = be
aA:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(j == 12) != 0 {
		goto aB
	}
	C = bf
aC:
	hV = m.G1
	if hV == 0 {
		goto aD
	}
	cN = e
aE:
	k = cN
	l = I
	i = C
	n = d
	p = f
	o = g
a:
	hX = m.G1
	if hX == 0 {
		goto aF
	}
	aa = k
	aB = l
	ab = i
	aC = n
	aE = p
	aD = o
c:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(j == 13) != 0 {
		goto aG
	}
aH:
	h0 = m.G1
	if h0 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 40
	cS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ia = *(*float64)(unsafe.Add(a, uint32(A)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = cT
	c = c0
	y = cU
	br = cV
	ad = cW
	bs = cX
	L = ia
	O = cY
	aF = cZ
	goto z
b:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = v
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = P
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = aF
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 40
	m.StepsLeft = b
	return 0
A:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	j = c7
	goto B
C:
	c9 = m.G0
	bt = c9 - 16
	m.G0 = bt
	ae = base.B2i32(c == 0)
	P = bt
	goto D
E:
	if ae != 0 {
		B = T
		aI = ae
		aJ = ad
		goto f
	}
	Q = 2
	goto F
G:
	bv = 0
	dc = m.G1
	if dc == 2 {
		goto aJ
	}
	E = T
aK:
	dj = m.G1
	if dj == 2 {
		goto aL
	}
	bw = bv
aM:
	dq = m.G1
	if dq != 0 {
		goto aN
	}
	bx = base.B2i32(E == 0)
aO:
	dr = m.G1
	if dr == 0 {
		goto aP
	}
aQ:
	dt = m.G1
	by = 0
	if base.B2i32(dt == by)|base.B2i32(bw == by) != 0 {
		goto aR
	}
	bz = E
aS:
	bA = bz
aT:
	dw = m.G1
	if dw == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		q = T
		r = c
		s = Q
		t = ad
		w = L
		u = O
		v = 0
		goto b
	}
	U = bC
	goto H
aJ:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	E = di
	goto aK
aV:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bB
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = E
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bB
	bC = 0
	goto i
aL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bw = dp
	goto aM
aN:
	bx = bv
	goto aO
aP:
	if bx != 0 {
		goto j
	}
	if E&3 != 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if ds&31 == 5 {
		bA = E
		goto aT
	}
j:
	goto aQ
aR:
	m.StepsLeft = b - 1
	du = Fn7540(m, E, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aV
	}
	bz = du
	goto aS
aU:
	bC = bA
	goto i
I:
	aG = base.B2i32(U != 2)
	if U != 2 {
		B = U
		aI = Q
		aJ = aG
		goto f
	}
	dJ = base.B2i32(y == 0)
	if y == 0 {
		k = dJ
		l = c
		i = Q
		n = aG
		p = L
		o = O
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	af = dK
	aH = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn4959(m, af, 16868233, 0)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dM = m.G1
	if dM == bD {
		q = af
		r = c
		s = Q
		t = aH
		w = L
		u = O
		v = bD
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bE = 0
	bF = base.B2i32(B == bE)
	V = bF
	x = bF | base.B2i32(B&3 != bE)
	goto O
P:
	if x != 0 {
		h = B
		W = V
		f = L
		ak = O
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(bG&31 != 4)
	if bG&31 != 4 {
		h = B
		W = V
		f = L
		ak = ag
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(B+12)))
	if y == 0 {
		goto aW
	}
	bI = V
aX:
	dR = base.B2i32(base.F64_lt(z, float64(1.073741824e+09)) == 0)
	if base.F64_lt(z, float64(1.073741824e+09)) == 0 {
		bL = dR
		goto k
	}
	dS = base.B2i32(base.F64_ge(z, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(z, float64(-1.073741824e+09)) == 0 {
		bL = dS
		goto k
	}
	bJ = 1
	bK = base.I32_trunc_sat_f64_s(z) << (uint(bJ) % 32)
	k = bK
	l = c
	i = bK | bJ
	n = x
	p = z
	o = ag
	goto a
aW:
	bH = 2
	dQ = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		k = dQ
		l = c
		i = bH
		n = x
		p = z
		o = ag
		goto a
	}
	bI = bH
	goto aX
k:
	ah = bL
	aK = bI
	ac = z
	ai = ag
	goto Q
R:
	bM = 0
	dU = m.G1
	if dU == 2 {
		goto aY
	}
	bq = ac
	aL = bM
aZ:
	d0 = m.G1
	if d0 == 2 {
		goto a0
	}
	aM = bM
a1:
	d7 = m.G1
	bO = 0
	if base.B2i32(d7 == bO)|base.B2i32(aM == bO) != 0 {
		goto a2
	}
	aj = aL
a3:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aM == 1) != 0 {
		goto a4
	}
	bQ = aj
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	en = m.G1
	if en == 1 {
		q = ah
		r = c
		s = aK
		t = x
		w = ac
		u = ai
		v = 2
		goto b
	}
	aN = bU
	goto S
aY:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dY)))
	ib = *(*float64)(unsafe.Add(a, uint32(bN)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bq = ib
	aL = dZ
	goto aZ
m:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bS
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*float64)(unsafe.Add(a, uint32(bT))) = bq
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bU = 0
	goto l
a0:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aM = d6
	goto a1
a2:
	m.StepsLeft = b - 1
	d8 = Fn4155(m, bq)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bR = aL
		bS = 0
		goto m
	}
	aj = d8
	goto a3
a4:
	m.StepsLeft = b - 1
	eb = Fn4116(m, aj)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ec = m.G1
	if ec == bP {
		bR = aj
		bS = bP
		goto m
	}
	bQ = eb
	goto a5
a6:
	bU = bQ
	goto l
T:
	if h&1 != 0 {
		goto a7
	}
	aO = int32(uint32(h&2)>>1) | W
	if aO != 0 {
		bW = W
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	eq = base.B2i32(bV&31 != 10)
	if bV&31 != 10 {
		bW = eq
		goto n
	}
	k = h
	l = c
	i = h
	n = x
	p = f
	o = aO
	goto a
a7:
	k = h
	l = c
	i = h
	n = x
	p = f
	o = ak
	goto a
n:
	aP = bW
	g = aO
	goto U
V:
	if x != 0 {
		aS = aP
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	bY = base.B2i32(bX&31 != 5)
	if bX&31 != 5 {
		aS = bY
		goto h
	}
	aQ = bY
	goto W
X:
	bZ = 1
	m.StepsLeft = b - 1
	et = Fn4137(m, h, c, bZ, y)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bZ {
		q = h
		r = c
		s = aQ
		t = x
		w = f
		u = g
		v = 3
		goto b
	}
	aR = et
	goto Y
Z:
	b0 = 2
	X = b0
	R = base.B2i32(h != b0)
	goto aa
ab:
	if R != 0 {
		e = h
		goto ag
	}
	b1 = base.B2i32(y == 0)
	if y == 0 {
		k = b1
		l = c
		i = X
		n = R
		p = f
		o = g
		goto a
	}
	aT = b1
	goto ac
ad:
	b2 = 2
	ez = m.G1
	if ez == b2 {
		goto a8
	}
	aU = b2
	aV = 16829771
a9:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto ba
	}
	b4 = 0
bb:
	if base.B2i32(eG == 0)|base.B2i32(b4 == 0) != 0 {
		goto bc
	}
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
bf:
	eZ = m.G1
	if eZ == 1 {
		q = aT
		r = c
		s = X
		t = R
		w = f
		u = g
		v = 4
		goto b
	}
	goto ae
a8:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(b3)))
	eF = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aU = eE
	aV = eF
	goto a9
bg:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aU
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aV
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	goto bf
ba:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	b4 = eN
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5022(m, aU, aV, 16787813)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	e2 = Fn5172(m, 3607, e, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		q = e
		r = c
		s = X
		t = R
		w = f
		u = g
		v = 5
		goto b
	}
	d = e2
	goto ai
aj:
	if d&1 != 0 {
		goto bh
	}
	e5 = base.B2i32(d == 0)
	if d == 0 {
		aW = e5
		goto d
	}
	b6 = d & 2
	if b6 != 0 {
		aW = b6
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	e6 = base.B2i32(b7&31 != 10)
	if b7&31 != 10 {
		aW = e6
		goto d
	}
	k = e
	l = c
	i = d
	n = d
	p = f
	o = g
	goto a
bh:
	k = e
	l = c
	i = d
	n = d
	p = f
	o = g
	goto a
d:
	al = aW
	goto ak
al:
	b8 = 2
	aX = 0
	e8 = m.G1
	if e8 == b8 {
		goto bi
	}
	G = b8
	b9 = aX
	ca = aX
bj:
	fg = m.G1
	if fg == 2 {
		goto bk
	}
	aZ = aX
bl:
	fn = m.G1
	if fn == 0 {
		goto bm
	}
	a0 = b9
	am = ca
bn:
	fp = m.G1
	if fp == 0 {
		goto bo
	}
	an = a0
bp:
	fr = m.G1
	cc = 0
	if base.B2i32(fr == cc)|base.B2i32(aZ == cc) != 0 {
		goto bq
	}
	a1 = an
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	ao = G
bt:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aZ == 1) != 0 {
		goto bu
	}
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	a2 = ao
o:
	fz = m.G1
	if fz == 0 {
		goto bx
	}
p:
	fJ = m.G1
	if fJ == 1 {
		q = e
		r = c
		s = al
		t = d
		w = f
		u = g
		v = 6
		goto b
	}
	goto am
bi:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	fe = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	G = fd
	b9 = ff
	ca = fe
	goto bj
q:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = ch
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cf
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = am
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	goto p
bk:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aZ = fm
	goto bl
bm:
	fo = m.G0
	cb = fo - 16
	m.G0 = cb
	a0 = base.B2i32(G == 2)
	am = cb
	goto bn
bo:
	if a0 != 0 {
		a2 = G
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, _consts[67]))
	an = fq
	goto bp
bq:
	m.StepsLeft = b - 1
	fs = Fn7513(m, G, an)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cf = G
		cg = an
		ch = 0
		goto q
	}
	a1 = fs
	goto br
bs:
	if a1 != 0 {
		a2 = G
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, _consts[62]))
	ao = fv
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16987665, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fx = m.G1
	if fx == cd {
		cf = ao
		cg = a1
		ch = cd
		goto q
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	m.StepsLeft = b - 1
	ce = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ce+76))) = a2
	m.G0 = am + 16
	goto p
an:
	ci = 0
	fL = m.G1
	if fL == 2 {
		goto by
	}
	F = e
bz:
	fS = m.G1
	if fS == 2 {
		goto bA
	}
	cj = ci
bB:
	fZ = m.G1
	if fZ != 0 {
		goto bC
	}
	ck = base.B2i32(F == 0)
bD:
	f0 = m.G1
	if f0 == 0 {
		goto bE
	}
bF:
	f2 = m.G1
	cl = 0
	if base.B2i32(f2 == cl)|base.B2i32(cj == cl) != 0 {
		goto bG
	}
	cm = F
bH:
	cn = cm
bI:
	f5 = m.G1
	if f5 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gg = m.G1
	if gg == 1 {
		q = e
		r = c
		s = al
		t = d
		w = f
		u = g
		v = 7
		goto b
	}
	S = cp
	goto ao
by:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	F = fR
	goto bz
bK:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + co
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = F
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + co
	cp = 0
	goto r
bA:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cj = fY
	goto bB
bC:
	ck = ci
	goto bD
bE:
	if ck != 0 {
		goto s
	}
	if F&3 != 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if f1&31 == 5 {
		cn = F
		goto bI
	}
s:
	goto bF
bG:
	m.StepsLeft = b - 1
	f3 = Fn7540(m, F, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bK
	}
	cm = f3
	goto bH
bJ:
	cp = cn
	goto r
ap:
	cq = aF
	goto aq
ar:
	cr = gh
	goto as
at:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 8) != 0 {
		goto bL
	}
	a4 = S
bM:
	gm = m.G1
	if gm == 0 {
		k = e
		l = c
		i = a4
		n = d
		p = f
		o = g
		goto a
	}
	ap = a4
	goto au
bL:
	cs = 1
	m.StepsLeft = b - 1
	gk = Fn4137(m, S, c, cs, y)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cs {
		q = e
		r = c
		s = S
		t = d
		w = f
		u = g
		v = 8
		goto b
	}
	a4 = gk
	goto bM
av:
	ct = gn
	goto aw
ax:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(j == 9) != 0 {
		goto bN
	}
	Y = ap
bO:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(j == 10) != 0 {
		goto bP
	}
bQ:
	g5 = m.G1
	if g5 == 0 {
		goto bR
	}
	bc = c
	bd = Y
bS:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(j == 11) != 0 {
		goto bT
	}
bU:
	g8 = m.G1
	if g8 == 0 {
		goto bV
	}
	be = bc
	bf = bd
	goto ay
bN:
	m.StepsLeft = b - 1
	gq = Fn5172(m, 3608, e, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		q = e
		r = c
		s = ap
		t = d
		w = f
		u = g
		v = 9
		goto b
	}
	Y = gq
	goto bO
bP:
	cu = 2
	a5 = 0
	gt = m.G1
	if gt == cu {
		goto bW
	}
	H = cu
	cv = a5
	cw = a5
bX:
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	a7 = a5
bZ:
	gI = m.G1
	if gI == 0 {
		goto b0
	}
	a8 = cv
	aq = cw
b1:
	gK = m.G1
	if gK == 0 {
		goto b2
	}
	ar = a8
b3:
	gM = m.G1
	cy = 0
	if base.B2i32(gM == cy)|base.B2i32(a7 == cy) != 0 {
		goto b4
	}
	a9 = ar
b5:
	gP = m.G1
	if gP == 0 {
		goto b6
	}
	as = H
b7:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(a7 == 1) != 0 {
		goto b8
	}
b9:
	gT = m.G1
	if gT == 0 {
		goto ca
	}
	ba = as
t:
	gU = m.G1
	if gU == 0 {
		goto cb
	}
u:
	g4 = m.G1
	if g4 == 1 {
		q = e
		r = c
		s = Y
		t = d
		w = f
		u = g
		v = 10
		goto b
	}
	goto bQ
bW:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	H = gy
	cv = gA
	cw = gz
	goto bX
v:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cD
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cB
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	goto u
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	a7 = gH
	goto bZ
b0:
	gJ = m.G0
	cx = gJ - 16
	m.G0 = cx
	a8 = base.B2i32(H == 2)
	aq = cx
	goto b1
b2:
	if a8 != 0 {
		ba = H
		goto t
	}
	gL = *(*int32)(unsafe.Add(a, _consts[67]))
	ar = gL
	goto b3
b4:
	m.StepsLeft = b - 1
	gN = Fn7513(m, H, ar)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cB = H
		cC = ar
		cD = 0
		goto v
	}
	a9 = gN
	goto b5
b6:
	if a9 != 0 {
		ba = H
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[62]))
	as = gQ
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn4959(m, as, 16987665, 0)
	a = m.M
	b = m.StepsLeft
	cz = 1
	gS = m.G1
	if gS == cz {
		cB = as
		cC = a9
		cD = cz
		goto v
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.StepsLeft = b - 1
	cA = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(cA+76))) = ba
	m.G0 = aq + 16
	goto u
bR:
	if Y != 2 {
		k = e
		l = c
		i = Y
		n = d
		p = f
		o = g
		goto a
	}
	at = 2
	cE = base.B2i32(d == at)
	if d == at {
		k = e
		l = cE
		i = at
		n = d
		p = f
		o = g
		goto a
	}
	bc = cE
	bd = at
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5025(m, e, 16829771, 16789382, d)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		q = e
		r = bc
		s = bd
		t = d
		w = f
		u = g
		v = 11
		goto b
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if g != 0 {
		goto cc
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if ha&31 == 10 {
		k = e
		l = be
		i = e
		n = d
		p = f
		o = g
		goto a
	}
cc:
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cF
	hb = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	hc = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hc
	I = hb
	goto aA
aB:
	bg = 0
	he = m.G1
	if he == 2 {
		goto cd
	}
	Z = e
	au = 16829771
	av = 3489
	bh = 1
	aw = -1
	bi = bg
	bj = bg
ce:
	hq = m.G1
	if hq == 2 {
		goto cf
	}
	ax = bg
cg:
	hx = m.G1
	cG = 0
	if base.B2i32(hx == cG)|base.B2i32(ax == cG) != 0 {
		goto ch
	}
	ay = bi
ci:
	hA = m.G1
	if hA != 0 {
		goto cj
	}
	az = base.B2i32(ay != 10)
ck:
	hB = m.G1
	if hB == 0 {
		goto cl
	}
	bm = ay
cm:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(ax == 1) != 0 {
		goto cn
	}
co:
	hG = m.G1
	if hG == 0 {
		goto cp
	}
	aA = bm
w:
	hH = m.G1
	if hH == 0 {
		goto cq
	}
	cJ = aA
cr:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ax == 2) != 0 {
		goto cs
	}
ct:
	hK = m.G1
	if hK == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hU = m.G1
	if hU == 1 {
		q = e
		r = I
		s = bf
		t = d
		w = f
		u = g
		v = 12
		goto b
	}
	C = cK
	goto aC
cd:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 28
	hi = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	hk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(J)+24))
	hp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Z = hj
	au = hp
	av = hk
	bh = hl
	aw = hm
	bi = hn
	bj = ho
	goto ce
e:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bp
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bo
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	cK = 0
	goto x
cf:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	ax = hw
	goto cg
ch:
	bk = 0
	m.StepsLeft = b - 1
	hy = Fn10917(m, Z, av, bk, bk)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bn = bi
		bo = bj
		bp = bk
		goto e
	}
	ay = hy
	goto ci
cj:
	az = bj
	goto ck
cl:
	if az != 0 {
		aA = ay
		goto w
	}
	bl = 2
	if bh == 0 {
		aA = bl
		goto w
	}
	if aw < 0 {
		goto cv
	}
	cH = aw
cw:
	if uint32(cH) <= 6 {
		cJ = bl
		goto cr
	}
	bm = bl
	goto cm
cv:
	m.StepsLeft = b - 1
	hC = Fn9870(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hD = Fn7536(m, hC)
	a = m.M
	b = m.StepsLeft
	cH = hD
	goto cw
cn:
	m.StepsLeft = b - 1
	Fn5024(m, Z, au)
	a = m.M
	b = m.StepsLeft
	cI = 1
	hF = m.G1
	if hF == cI {
		bn = bm
		bo = az
		bp = cI
		goto e
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	cK = aA
	goto x
cs:
	m.StepsLeft = b - 1
	Fn5021(m, Z, au)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		bn = cJ
		bo = az
		bp = 2
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if C&1 == 0 {
		goto cx
	}
cy:
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cL
	cM = cL + 8
	*(*int32)(unsafe.Add(a, uint32(cM))) = I
	cN = cM
	goto aE
cx:
	if C == 0 {
		aa = e
		aB = I
		ab = C
		aC = d
		aE = f
		aD = g
		goto c
	}
	if C&2 != 0 {
		aa = e
		aB = I
		ab = C
		aC = d
		aE = f
		aD = g
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(C)))
	if hW&31 != 10 {
		aa = e
		aB = I
		ab = C
		aC = d
		aE = f
		aD = g
		goto c
	}
	goto cy
aF:
	m.G0 = P + 16
	m.StepsLeft = b
	return i
aG:
	m.StepsLeft = b - 1
	Fn5025(m, aa, 16829771, 16856516, ab)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		q = aa
		r = aB
		s = ab
		t = aC
		w = aE
		u = aD
		v = 13
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ba, bb, bc, bd, be, s, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var d, f, ar, as, X, at, E, F, au, bo, bp, bq, br, bs, bt, bu int32
	var e, bv, bw, av, bx, aw, by, ax, ay, az, aA, bz, Y, aB, bA, Z int32
	var t, o, aa, bB, aC, bC, bD, c, bE, aD, ab, bF, bG, aE, bH, q int32
	var bI, bJ, bK, bL, ac, bM, aF, aG, bN, K, p, bO, L, bP, bQ, N int32
	var bR, bS, bT, bU, r, bV, bW, bX, bY, u, bZ, b0, O, b1, P, b2 int32
	var b3, aH, b4, z, b5, A, b6, ad, G, b7, b8, b9, ae, af, aI, ag int32
	var ah, ai, Q, aj, B, ca, cb, cc, v, cd, ce, aJ, cf, cg, ak, ch int32
	var al, aK, aL, am, ci, cj, H, C, D, ck, aM, R, y, cl, aN, cm int32
	var an, aO, S, T, cn, co, cp, aP, cq, aQ, aR, cr, U, ao, aS, aT int32
	var ap, I, J, cs, ct, aU, cu, aV, V, aW, aX, cv, cw, cx, aY, aZ int32
	var a0, cy, a1, cz, cA, cB, cC, cD, a2, cE, cF, aq, W, cG, cH, cI int32
	var cJ, cK, cL, cM, a3, cN, cO, a4, cP, a5, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, a6, cY, cZ, c0, c1, c2, g, h, i, j, k, l, n, c3 int32
	var c4, c5, c6, c7, c8, w, c9, da, db int32
	var a7, a8, a9 int64
	x = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	d = l0
	f = l1
	ar = x
	as = x
	X = x
	at = x
	E = x
	F = x
	au = x
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	e = x
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	Z = ar
	t = as
	o = at
	aa = au
l:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(e == aC) != 0 {
		goto m
	}
	c = X
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	ab = Z
p:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	q = ab
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	ac = F
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	K = E
	p = ac
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	L = K
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	N = L
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	r = q
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
I:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	u = N
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
	O = t
M:
	b1 = m.G1
	if b1 == 0 {
		goto N
	}
	P = O
O:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	aH = P
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	z = aH
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	Q = f
	aj = r
	B = z
V:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	v = aj
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
Z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	ak = Q
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	am = ak
ad:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	H = am
	C = v
	D = B
b:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	R = H
	y = C
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	S = R
	T = D
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	aQ = S
	aR = T
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	aS = aQ
	aT = aR
ap:
	ap = aS
	I = y
	J = aT
d:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto aq
	}
	aU = d + 88
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cu << 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	V = aV
	aW = base.B2i32(I&256 == 0)
ar:
	if aW != 0 {
		goto as
	}
	aX = 1
at:
	if aX != 0 {
		goto au
	}
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	aY = V
	aZ = I
	a0 = J
ax:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	c2 = m.G1
	if c2 == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bf
	f = bn
	ar = bg
	as = bh
	X = bi
	at = bj
	E = bk
	F = bl
	au = bm
	goto h
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = n
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aa
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 36
	m.StepsLeft = b
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto j
k:
	bw = m.G0
	av = bw - 48
	m.G0 = av
	if f != 0 {
		goto aB
	}
	aw = 0
aC:
	by = m.G0
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	if ax != 0 {
		Y = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(by-16)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		Y = az
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	Y = bz
e:
	aB = Y + 312
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	Z = aB
	t = aw
	o = av
	aa = bA
	goto l
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(d+236)))
	aw = base.B2i32(bx != 0)
	goto aC
m:
	m.StepsLeft = b - 1
	bC = Fn5695(m, 32)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		g = f
		h = Z
		i = t
		j = X
		k = E
		l = F
		n = 0
		goto a
	}
	c = bC
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	ab = aD
	goto p
q:
	m.StepsLeft = b - 1
	bG = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bH = m.G1
	if bH == aE {
		g = f
		h = ab
		i = t
		j = c
		k = E
		l = F
		n = aE
		goto a
	}
	q = bG
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 34359738368
	goto t
u:
	m.StepsLeft = b - 1
	bK = Fn5619(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		g = f
		h = q
		i = t
		j = c
		k = E
		l = F
		n = 2
		goto a
	}
	ac = bK
	goto v
w:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	aG = d + 241
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	K = base.B2i32(bN&1 == aF)
	p = aG
	goto x
y:
	if K != 0 {
		N = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 15421
	L = o + 32
	goto z
A:
	m.StepsLeft = b - 1
	Fn7670(m, d, 17002322, L)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = f
		h = q
		i = t
		j = c
		k = L
		l = p
		n = 3
		goto a
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto E
F:
	m.StepsLeft = b - 1
	bT = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = f
		h = q
		i = t
		j = c
		k = N
		l = p
		n = 4
		goto a
	}
	r = bT
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 34359738368
	goto I
J:
	m.StepsLeft = b - 1
	bX = Fn5619(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = f
		h = r
		i = t
		j = c
		k = N
		l = p
		n = 5
		goto a
	}
	u = bX
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = base.B2i32(b0&1 == 0)
	goto M
N:
	if O != 0 {
		aH = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 15422
	P = o + 16
	goto O
P:
	m.StepsLeft = b - 1
	Fn7670(m, d, 17002322, P)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		g = f
		h = r
		i = P
		j = c
		k = u
		l = p
		n = 6
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	z = aa & -3
	goto T
U:
	if f == 0 {
		goto aD
	}
	A = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d+236)))
	ad = base.B2i32(b6 == A) & base.B2i32(z != A)
	G = *(*int32)(unsafe.Add(a, uint32(d+148)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b7 != 45 {
		goto f
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if b8 != 101 {
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	ae = base.B2i32(b9 != 0)
	af = ae & ad
	if af != 0 {
		ag = af
		ah = A
		ai = ae
		goto c
	}
	H = af
	C = A
	D = ae
	goto b
c:
	Q = ag
	aj = ah
	B = ai
	goto V
aD:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
	if z != 0 {
		ag = f
		ah = r
		ai = z
		goto c
	}
	H = f
	C = 0
	D = z
	goto b
f:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
	aI = base.B2i32(ad == 0)
	if ad == 0 {
		H = aI
		C = A
		D = G
		goto b
	}
	ag = aI
	ah = A
	ai = G
	goto c
W:
	m.StepsLeft = b - 1
	cb = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = Q
		h = aj
		i = B
		j = c
		k = u
		l = p
		n = 7
		goto a
	}
	v = cb
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 34359738368
	goto Z
aa:
	aJ = 8
	m.StepsLeft = b - 1
	cf = Fn5619(m, aJ, 4)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = Q
		h = v
		i = B
		j = c
		k = u
		l = p
		n = aJ
		goto a
	}
	ak = cf
	goto ab
ac:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	aL = base.B2i32(aK&1 == al)
	if aK&1 == al {
		H = aL
		C = v
		D = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = 15431
	am = aL
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7670(m, d, 17002322, o)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = am
		h = v
		i = B
		j = c
		k = u
		l = p
		n = 9
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+240))))
	R = aM & 16384
	y = aM
	goto ah
ai:
	if R != 0 {
		aQ = R
		aR = D
		goto an
	}
	aN = d + 92
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	an = cm << 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = an
	aO = base.B2i32(y&256 == 0)
	if y&256 == 0 {
		ap = an
		I = y
		J = aO
		goto d
	}
	S = an
	T = aO
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7672(m, d, S, 16966666, 694)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = S
		h = y
		i = T
		j = c
		k = u
		l = p
		n = 10
		goto a
	}
	goto al
am:
	aP = d + 240
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	ap = aP
	I = cq
	J = T
	goto d
ao:
	U = d + 96
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if ao != 0 {
		aY = U
		aZ = y
		a0 = ao
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 1
	aS = U
	aT = ao
	goto ap
aq:
	V = ap
	aW = J
	goto ar
as:
	aX = cs
	goto at
au:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 11) != 0 {
		goto aE
	}
aF:
	goto av
aE:
	m.StepsLeft = b - 1
	Fn7672(m, d, V, 16966685, 15437)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = V
		h = I
		i = J
		j = c
		k = u
		l = p
		n = 11
		goto a
	}
	goto aF
aw:
	*(*int32)(unsafe.Add(a, uint32(d+128))) = c
	m.G0 = o + 48
	m.StepsLeft = b
	return
ay:
	a1 = 0
	cz = m.G1
	if cz == 2 {
		goto aG
	}
	aq = 16847353
	W = a1
aH:
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	a3 = a1
aJ:
	cN = m.G1
	if cN == 0 {
		goto aK
	}
aL:
	cP = m.G1
	a5 = 0
	if base.B2i32(cP == a5)|base.B2i32(a3 == a5) != 0 {
		goto aM
	}
aN:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
aP:
	c1 = m.G1
	if c1 == 1 {
		g = aY
		h = aZ
		i = a0
		j = c
		k = u
		l = p
		n = 12
		goto a
	}
	goto az
aG:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aq = cE
	W = cF
	goto aH
aQ:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aq
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = W
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	goto aP
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a3 = cM
	goto aJ
aK:
	cO = m.G0
	a4 = cO - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = W
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4987(m, aq, W)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dH, dI, dJ, dK, dL, h, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, c, d, f, R, bY, bZ, b0, b1, b2, bs, ad, dX, dY, dZ int32
	var d0, d1, d2, d3, g, d4, d5, b3, bt, b4, bu, I, aA, e, aB, d6 int32
	var d7, aC, aD, aE, d8, b5, b6, d9, ea, ae, eb, b7, b8, b9, ca, cb int32
	var cc, J, L, y, af, ec, aF, ed, cd, ee, bv, aG, aH, z, A, ef int32
	var eg, ce, eh, G, ei, ej, cf, S, ag, cg, ek, el, ch, em, en, eo int32
	var ep, eq, ci, er, es, aI, cj, et, eu, ev, ew, ex, ey, ez, ck, eA int32
	var eB, aJ, eC, cl, bw, eD, eE, T, eF, cm, eG, cn, eH, eI, eJ, eK int32
	var eL, eM, co, eN, eO, eP, cp, eQ, cq, ah, eR, eS, eT, eU, ai, eV int32
	var eW, aj, eX, eY, eZ, aK, e0, bx, e1, e2, e3, e4, e5, aL, e6, e7 int32
	var e8, e9, U, N, cr, cs, fa, fb, fc, fd, fe, ff, fg, ak, fh, fi int32
	var ct, i, aM, fj, cu, fk, cv, fl, fm, by, fn, B, fo, al, fp, fq int32
	var fr, fs, cw, ft, bz, fu, am, fv, aN, aO, fw, cx, fx, fy, fz, fA int32
	var aP, fB, cy, fC, fD, cz, bA, fE, aQ, aR, aS, aT, fF, fG, fH, fI int32
	var fJ, fK, aU, fL, fM, fN, cA, fO, cB, aV, bB, aW, fP, an, fQ, cC int32
	var V, aX, bC, aY, aZ, fR, fS, bD, bE, a0, bF, bG, bH, fT, cD, fU int32
	var fV, fW, fX, fY, cE, fZ, f0, a1, cF, f1, f2, f3, f4, f5, f6, f7 int32
	var cG, f8, f9, a2, ga, cH, bI, gb, gc, W, gd, cI, ge, cJ, gf, gg int32
	var gh, gi, gj, gk, cK, gl, gm, gn, cL, gp, cM, cN, cO, cP, cQ, cR int32
	var cS, gq, gr, cT, C, cU, K, cV, cW, ao, gs, ap, aq, gt, cX, cY int32
	var cZ, bJ, c0, a3, a4, a5, X, Y, gu, gv, gw, D, gx, ar, gy, c1 int32
	var bK, a6, as, O, gz, c2, bL, gA, bM, gB, gC, gD, gE, gF, a7, gG int32
	var gH, gI, gJ, Z, P, c3, c4, gK, gL, gM, gN, gO, gP, gQ, at, gR int32
	var gS, c5, j, a8, gT, c6, gU, c7, gV, gW, bN, gX, E, gY, au, gZ int32
	var g0, g1, g2, c8, g3, bO, g4, av, g5, a9, ba, g6, c9, g7, g8, g9 int32
	var ha, bb, hb, da, hc, hd, db, bP, he, bc, bd, be, bf, hf, hg, hh int32
	var hi, hj, hk, bg, hl, hm, hn, dc, ho, bQ, hp, dd, hq, de, hr, aw int32
	var df, hs, bR, ht, hu, hv, hw, hx, bh, hy, hz, hA, hB, aa, Q, dg int32
	var dh, hC, hD, hE, hF, hG, hH, hI, ax, hJ, hK, di, k, bi, hL, dj int32
	var hM, dk, hN, hO, bS, hP, F, hQ, ay, hR, hS, hT, hU, dl, hV, bT int32
	var hW, az, hX, bj, bk, hY, dm, hZ, h0, h1, h2, bl, h3, dn, h4, h5 int32
	var do, bU, h6, bm, bn, bo, bp, h7, h8, h9, ia, ib, ic, bq, id, ie int32
	var ig, dp, ih, dq, br, ii, dr, ij, ik, il, im, in, io, ip, ab, iq int32
	var ir, is, it, iu, iv, iw, bV, ix, ds, iy, dt, du, iz, dv, iA, iB int32
	var bW, iC, ac, iD, iE, iF, iG, dw, iH, dx, iI, dy, dz, iJ, iK, iL int32
	var iM, iN, dA, iO, iP, iQ, iR, iS, bX, iT, dB, dC, dD, iU, dE, dF int32
	var dG, iV, l, iW, n, o, p, q, r, s, t, u, v, w, iX, iY int32
	var iZ, i0, i1, i2, x, i3, i4, i5 int32
	H = 0
	dH = m.G1
	if dH == 2 {
		goto u
	}
	c = l0
	d = l1
	f = l2
	R = l3
	bY = H
	bZ = H
	b0 = H
	b1 = H
	b2 = H
	bs = H
	ad = H
v:
	dX = m.G1
	if dX == 2 {
		goto w
	}
	g = H
x:
	d4 = m.G1
	if d4 == 0 {
		goto y
	}
	bu = bY
	I = bZ
	aA = b0
	e = b1
	aB = b2
z:
	d6 = m.G1
	if d6 == 0 {
		goto A
	}
	aC = bu
	aD = aA
	aE = aB
B:
	d8 = m.G1
	b5 = 0
	if base.B2i32(d8 == b5)|base.B2i32(g == b5) != 0 {
		goto C
	}
	ae = aC
D:
	eb = m.G1
	if eb != 0 {
		goto E
	}
	if ae == 2 {
		l = aD
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	b8 = 1
	b9 = b7
	ca = b8
	cb = base.B2i32(ae == b8)
	cc = 0
F:
	J = b9
	L = ca
	y = cb
	af = cc
j:
	ec = m.G1
	if ec != 0 {
		goto G
	}
	aF = base.B2i32(uint32(d) <= uint32(J))
H:
	ed = m.G1
	if ed == 0 {
		goto I
	}
	aG = af
	aH = J
	z = aF
	A = ad
J:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	G = aH
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	S = aG
	ag = L
N:
	cg = 1
	ek = m.G1
	if ek|S == 0 {
		ah = ag<<(uint(cg)%32) | cg
		goto O
	}
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	cq = ag
Q:
	ah = cq
O:
	eR = m.G1
	if eR == 0 {
		goto R
	}
S:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	ai = ah
U:
	eV = m.G1
	if eV == 0 {
		goto V
	}
	aj = S
W:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	aK = ai
Y:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	cB = G
aa:
	aV = aj
	bB = cB
	aW = aK
ab:
	fP = m.G1
	if fP == 0 {
		goto ac
	}
	V = aV
	aX = bB
	bC = aW
	aY = z
	aZ = A
k:
	fR = m.G1
	if fR == 0 {
		goto ad
	}
	bD = f
	bE = V
	a0 = aX
	bF = bC
	bG = aY
	bH = aZ
ae:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	cM = bD
ag:
	cN = bE
	cO = a0
	cP = bF
	cQ = bG
	cR = bH
	cS = cM
ah:
	gq = m.G1
	if gq == 0 {
		goto ai
	}
	cT = cO
aj:
	C = cS
	cU = cN
	K = cT
	cV = cP
	cW = cQ
	ao = cR
ak:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	a3 = d
	a4 = cU
	a5 = cV
	X = y
	Y = cW
am:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
	D = a3
ao:
	gx = m.G1
	if gx != 0 {
		goto ap
	}
	ar = base.B2i32(D == 2)
aq:
	gy = m.G1
	if gy == 0 {
		goto ar
	}
	a6 = c
	as = K
	O = a5
as:
	gz = m.G1
	if gz == 0 {
		goto at
	}
	bL = a6
au:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
	bQ = bL
aw:
	hp = m.G1
	if hp == 0 {
		goto ax
	}
	dd = bQ
ay:
	hq = m.G1
	de = 1
	hr = m.G1
	if hr != 0 {
		goto az
	}
	aw = base.B2i32(C == de)
aA:
	if aw != 0 {
		goto aB
	}
	df = de
aC:
	if df != 0 {
		goto aD
	}
	br = D
aE:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(g == 10) != 0 {
		goto aF
	}
	dB = br
aG:
	dC = aw
	dD = dB
aH:
	iU = m.G1
	if iU == 0 {
		goto aI
	}
	dE = dC
	dF = as
	dG = O
aJ:
	iV = m.G1
	if iV == 0 {
		goto aK
	}
aL:
	l = dG
b:
	iW = m.G1
	if iW == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 44
	dL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = dM
	d = dW
	f = dN
	R = dO
	bY = dP
	bZ = dQ
	b0 = dR
	b1 = dS
	b2 = dT
	bs = dU
	ad = dV
	goto v
a:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = w
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = v
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 44
	m.StepsLeft = b
	return 0
w:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	g = d3
	goto x
y:
	d5 = m.G0
	b3 = d5 - 16
	m.G0 = b3
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = base.B2i32(uint32(b4) < uint32(d))
	I = b4
	aA = 0
	e = b3
	aB = bt
	goto z
A:
	if bu == 0 {
		J = I
		L = aA
		y = aB
		af = 1
		goto j
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if d7 == 46 {
		J = I
		L = aA
		y = aB
		af = 1
		goto j
	}
	aC = d - I
	aD = 0
	aE = e + 12
	goto B
C:
	b6 = 0
	m.StepsLeft = b - 1
	d9 = Fn4131(m, I, aC, aE, b6, 10, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = c
		o = d
		p = f
		q = aC
		r = I
		s = aD
		t = aE
		u = bs
		v = ad
		w = b6
		goto a
	}
	ae = d9
	goto D
E:
	b9 = I
	ca = aD
	cb = aE
	cc = ae
	goto F
G:
	aF = bs
	goto H
I:
	if aF != 0 {
		V = af
		aX = J
		bC = L
		aY = aF
		aZ = ad
		goto k
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ee = base.B2i32(cd != 46)
	if cd != 46 {
		V = af
		aX = J
		bC = L
		aY = ee
		aZ = ad
		goto k
	}
	bv = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	aG = d - bv
	aH = bv
	z = e + 12
	A = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	eg = Fn4131(m, aH, aG, z, A, 10, 2)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eh = m.G1
	if eh == ce {
		n = c
		o = d
		p = f
		q = aG
		r = aH
		s = L
		t = y
		u = z
		v = A
		w = ce
		goto a
	}
	G = eg
	goto L
M:
	if G == 2 {
		l = L
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = base.B2i32(1073741823 < uint32(cf))
	ag = cf
	goto N
P:
	ch = 0
	em = m.G1
	if em == 2 {
		goto aN
	}
	aI = ag
	cj = ch
aO:
	et = m.G1
	if et == 2 {
		goto aP
	}
	ck = ch
aQ:
	eA = m.G1
	if eA == 0 {
		goto aR
	}
	aJ = cj
aS:
	eC = m.G1
	cl = 0
	if base.B2i32(eC == cl)|base.B2i32(ck == cl) != 0 {
		goto aT
	}
	T = aJ
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		n = c
		o = d
		p = f
		q = S
		r = G
		s = ag
		t = y
		u = z
		v = A
		w = 2
		goto a
	}
	cq = cp
	goto Q
aN:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ci)))
	es = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	aI = er
	cj = es
	goto aO
aW:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aI
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aJ
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	cp = 0
	goto l
aP:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ck = ez
	goto aQ
aR:
	eB = *(*int32)(unsafe.Add(a, _consts[63]))
	aJ = eB
	goto aS
aT:
	bw = 1
	m.StepsLeft = b - 1
	eD = Fn4097(m, aJ, bw, bw)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bw {
		goto aW
	}
	T = eD
	goto aU
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if cm&16384 != 0 {
		goto aX
	}
	eG = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aI
	cn = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = cn
	cp = T
	goto l
aX:
	*(*int32)(unsafe.Add(a, uint32(T))) = cm&-16744449 | 32768
	cn = aI
	goto aY
R:
	*(*int32)(unsafe.Add(a, uint32(R))) = ah
	goto S
T:
	m.StepsLeft = b - 1
	eT = Fn7373(m, 21, ah)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		n = c
		o = d
		p = f
		q = S
		r = G
		s = ah
		t = y
		u = z
		v = A
		w = 3
		goto a
	}
	ai = eT
	goto U
V:
	if y != 0 {
		aV = S
		bB = G
		aW = ai
		goto ab
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = eW
	goto W
X:
	m.StepsLeft = b - 1
	eY = Fn7334(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		n = c
		o = d
		p = f
		q = aj
		r = G
		s = ai
		t = y
		u = z
		v = A
		w = 4
		goto a
	}
	aK = eY
	goto Y
Z:
	bx = 0
	e1 = m.G1
	if e1 == 2 {
		goto aZ
	}
	U = aK
	N = G
	cr = bx
	cs = bx
a0:
	fa = m.G1
	if fa == 2 {
		goto a1
	}
	ak = bx
a2:
	fh = m.G1
	if fh == 0 {
		goto a3
	}
	i = cr
	aM = cs
a4:
	fj = m.G1
	if aM != 0 {
		goto a5
	}
	cu = 1
a6:
	if cu != 0 {
		goto a7
	}
	B = U
a8:
	fo = m.G1
	if fo != 0 {
		goto a9
	}
	al = base.B2i32(B == 0)
ba:
	fp = m.G1
	if fp == 0 {
		goto bb
	}
bc:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(ak == 1) != 0 {
		goto bd
	}
	bz = B
be:
	fu = m.G1
	if fu == 0 {
		bA = bz
		goto m
	}
	am = bz
f:
	fv = m.G1
	if fv == 0 {
		goto bf
	}
	aN = am
	aO = N
bg:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(ak == 2) != 0 {
		goto bh
	}
bi:
	fy = m.G1
	if fy == 0 {
		goto bj
	}
	aP = aN
bk:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(ak == 3) != 0 {
		goto bl
	}
	cz = aP
bm:
	bA = cz
m:
	fE = m.G1
	if fE == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fO = m.G1
	if fO == 1 {
		n = c
		o = d
		p = f
		q = aj
		r = G
		s = aK
		t = y
		u = z
		v = A
		w = 5
		goto a
	}
	cB = cA
	goto aa
aZ:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	U = e6
	N = e9
	cr = e7
	cs = e8
	goto a0
c:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = aT
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 16
	cA = 0
	goto n
a1:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ak = fg
	goto a2
a3:
	fi = m.G0
	ct = fi - 16
	m.G0 = ct
	i = ct
	aM = base.B2i32(U&1 == 0)
	goto a4
a5:
	cu = fj
	goto a6
a7:
	fk = m.G1
	cv = 0
	if base.B2i32(fk == cv)|base.B2i32(ak == cv) != 0 {
		goto bo
	}
	by = U
bp:
	fn = m.G1
	if fn == 0 {
		bA = by
		goto m
	}
	B = by
	goto a8
bo:
	m.StepsLeft = b - 1
	fl = Fn7340(m, U, N)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		aQ = U
		aR = N
		aS = aM
		aT = 0
		goto c
	}
	by = fl
	goto bp
a9:
	al = aM
	goto ba
bb:
	if al != 0 {
		am = B
		goto f
	}
	if B&2 != 0 {
		am = B
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if fq&31 != 10 {
		am = B
		goto f
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	fs = Fn4171(m, B, N)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ft = m.G1
	if ft == cw {
		aQ = B
		aR = N
		aS = al
		aT = cw
		goto c
	}
	bz = fs
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	aN = i + 12
	aO = i + 8
	goto bg
bh:
	cx = 1
	m.StepsLeft = b - 1
	Fn7301(m, aN, aO, cx)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == cx {
		aQ = aN
		aR = aO
		aS = al
		aT = 2
		goto c
	}
	goto bi
bj:
	fz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = fA
	goto bk
bl:
	cy = 1
	m.StepsLeft = b - 1
	fC = Fn10737(m, aP, 43, cy, i)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == cy {
		aQ = aP
		aR = aO
		aS = al
		aT = 3
		goto c
	}
	cz = fC
	goto bm
bn:
	m.G0 = i + 16
	cA = bA
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fQ = base.B2i32(1073741823 < uint32(an))
	if 1073741823 < uint32(an) {
		bD = fQ
		bE = aV
		a0 = an
		bF = aW
		bG = z
		bH = A
		goto ae
	}
	cC = 1
	cN = aV
	cO = an
	cP = aW
	cQ = z
	cR = A
	cS = an<<(uint(cC)%32) | cC
	goto ah
ad:
	fS = base.B2i32(V == 0)
	if V == 0 {
		C = 1
		cU = V
		K = aX
		cV = fS
		cW = aY
		ao = aZ
		goto ak
	}
	l = 0
	goto b
af:
	cD = 0
	fU = m.G1
	if fU == 2 {
		goto bq
	}
	a1 = a0
	cF = cD
br:
	f1 = m.G1
	if f1 == 2 {
		goto bs
	}
	cG = cD
bt:
	f8 = m.G1
	if f8 == 0 {
		goto bu
	}
	a2 = cF
bv:
	ga = m.G1
	cH = 0
	if base.B2i32(ga == cH)|base.B2i32(cG == cH) != 0 {
		goto bw
	}
	W = a2
bx:
	gd = m.G1
	if gd == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gp = m.G1
	if gp == 1 {
		n = c
		o = d
		p = bD
		q = bE
		r = a0
		s = bF
		t = y
		u = bG
		v = bH
		w = 6
		goto a
	}
	cM = cL
	goto ag
bq:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 8
	fY = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	a1 = fZ
	cF = f0
	goto br
bz:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = a1
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = a2
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 8
	cL = 0
	goto o
bs:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cG = f7
	goto bt
bu:
	f9 = *(*int32)(unsafe.Add(a, _consts[63]))
	a2 = f9
	goto bv
bw:
	bI = 1
	m.StepsLeft = b - 1
	gb = Fn4097(m, a2, bI, bI)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bI {
		goto bz
	}
	W = gb
	goto bx
by:
	cI = *(*int32)(unsafe.Add(a, uint32(W)))
	if cI&16384 != 0 {
		goto bA
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = a1
	cJ = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cJ
	cL = W
	goto o
bA:
	*(*int32)(unsafe.Add(a, uint32(W))) = cI&-16744449 | 32768
	cJ = a1
	goto bB
ai:
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = gr
	goto aj
al:
	ap = 1
	if uint32(d) <= uint32(K) {
		l = ap
		goto b
	}
	aq = K + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cX = gt & 223
	if cX == 82 {
		goto bC
	}
	if uint32(d) <= uint32(aq) {
		l = ap
		goto b
	}
	if cX != 69 {
		l = ap
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	switch cY - 43 {
	case 0, 2:
		goto bD
	default:
		bJ = aq
		c0 = 0
	}
bE:
	a3 = d - bJ
	a4 = bJ
	a5 = ap
	X = c0
	Y = e + 12
	goto am
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	l = ap
	goto b
bD:
	cZ = K + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	bJ = cZ
	c0 = base.B2i32(cY == 45)
	goto bE
an:
	m.StepsLeft = b - 1
	gv = Fn4131(m, a4, a3, Y, 0, 10, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		n = c
		o = a3
		p = C
		q = a4
		r = K
		s = a5
		t = X
		u = Y
		v = ao
		w = 7
		goto a
	}
	D = gv
	goto ao
ap:
	ar = a4
	goto aq
ar:
	if ar != 0 {
		dE = c
		dF = K
		dG = a5
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	bK = 1
	if D == bK {
		l = bK
		goto b
	}
	a6 = base.B2i32(X == 0)
	as = c1
	O = bK
	goto as
at:
	if a6 != 0 {
		dd = a6
		goto ay
	}
	c2 = base.B2i32(C == 1)
	if C == 1 {
		dC = c2
		dD = D
		goto aH
	}
	bL = c2
	goto au
av:
	bM = 0
	gB = m.G1
	if gB == 2 {
		goto bF
	}
	Z = D
	P = C
	c3 = bM
	c4 = bM
bG:
	gK = m.G1
	if gK == 2 {
		goto bH
	}
	at = bM
bI:
	gR = m.G1
	if gR == 0 {
		goto bJ
	}
	j = c3
	a8 = c4
bK:
	gT = m.G1
	if a8 != 0 {
		goto bL
	}
	c6 = 1
bM:
	if c6 != 0 {
		goto bN
	}
	E = Z
bO:
	gY = m.G1
	if gY != 0 {
		goto bP
	}
	au = base.B2i32(E == 0)
bQ:
	gZ = m.G1
	if gZ == 0 {
		goto bR
	}
bS:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(at == 1) != 0 {
		goto bT
	}
	bO = E
bU:
	g4 = m.G1
	if g4 == 0 {
		bP = bO
		goto p
	}
	av = bO
g:
	g5 = m.G1
	if g5 == 0 {
		goto bV
	}
	a9 = av
	ba = P
bW:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(at == 2) != 0 {
		goto bX
	}
bY:
	g8 = m.G1
	if g8 == 0 {
		goto bZ
	}
	bb = a9
b0:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(at == 3) != 0 {
		goto b1
	}
	db = bb
b2:
	bP = db
p:
	he = m.G1
	if he == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ho = m.G1
	if ho == 1 {
		n = bL
		o = D
		p = C
		q = ar
		r = as
		s = O
		t = X
		u = Y
		v = ao
		w = 8
		goto a
	}
	bQ = dc
	goto aw
bF:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(a7)))
	gH = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Z = gG
	P = gJ
	c3 = gH
	c4 = gI
	goto bG
d:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bf
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bc
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = be
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	dc = 0
	goto q
bH:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	at = gQ
	goto bI
bJ:
	gS = m.G0
	c5 = gS - 16
	m.G0 = c5
	j = c5
	a8 = base.B2i32(Z&1 == 0)
	goto bK
bL:
	c6 = gT
	goto bM
bN:
	gU = m.G1
	c7 = 0
	if base.B2i32(gU == c7)|base.B2i32(at == c7) != 0 {
		goto b4
	}
	bN = Z
b5:
	gX = m.G1
	if gX == 0 {
		bP = bN
		goto p
	}
	E = bN
	goto bO
b4:
	m.StepsLeft = b - 1
	gV = Fn7340(m, Z, P)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bc = Z
		bd = P
		be = a8
		bf = 0
		goto d
	}
	bN = gV
	goto b5
bP:
	au = a8
	goto bQ
bR:
	if au != 0 {
		av = E
		goto g
	}
	if E&2 != 0 {
		av = E
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if g0&31 != 10 {
		av = E
		goto g
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	g2 = Fn4171(m, E, P)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	g3 = m.G1
	if g3 == c8 {
		bc = E
		bd = P
		be = au
		bf = c8
		goto d
	}
	bO = g2
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	a9 = j + 12
	ba = j + 8
	goto bW
bX:
	c9 = 1
	m.StepsLeft = b - 1
	Fn7301(m, a9, ba, c9)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == c9 {
		bc = a9
		bd = ba
		be = au
		bf = 2
		goto d
	}
	goto bY
bZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = ha
	goto b0
b1:
	da = 1
	m.StepsLeft = b - 1
	hc = Fn10737(m, bb, 43, da, j)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == da {
		bc = bb
		bd = ba
		be = au
		bf = 3
		goto d
	}
	db = hc
	goto b2
b3:
	m.G0 = j + 16
	dc = bP
	goto q
ax:
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	l = O
	goto b
az:
	aw = dd
	goto aA
aB:
	df = hq
	goto aC
aD:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(g == 9) != 0 {
		goto b6
	}
	dq = D
b7:
	br = dq
	goto aE
b6:
	bR = 0
	ht = m.G1
	if ht == 2 {
		goto b8
	}
	aa = D
	Q = C
	dg = bR
	dh = bR
b9:
	hC = m.G1
	if hC == 2 {
		goto ca
	}
	ax = bR
cb:
	hJ = m.G1
	if hJ == 0 {
		goto cc
	}
	k = dg
	bi = dh
cd:
	hL = m.G1
	if bi != 0 {
		goto ce
	}
	dj = 1
cf:
	if dj != 0 {
		goto cg
	}
	F = aa
ch:
	hQ = m.G1
	if hQ != 0 {
		goto ci
	}
	ay = base.B2i32(F == 0)
cj:
	hR = m.G1
	if hR == 0 {
		goto ck
	}
cl:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ax == 1) != 0 {
		goto cm
	}
	bT = F
cn:
	hW = m.G1
	if hW == 0 {
		bU = bT
		goto r
	}
	az = bT
h:
	hX = m.G1
	if hX == 0 {
		goto co
	}
	bj = az
	bk = Q
cp:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ax == 2) != 0 {
		goto cq
	}
cr:
	h0 = m.G1
	if h0 == 0 {
		goto cs
	}
	bl = bj
ct:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(ax == 3) != 0 {
		goto cu
	}
	do = bl
cv:
	bU = do
r:
	h6 = m.G1
	if h6 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ih = m.G1
	if ih == 1 {
		n = aw
		o = D
		p = C
		q = ar
		r = as
		s = O
		t = X
		u = Y
		v = ao
		w = 9
		goto a
	}
	dq = dp
	goto b7
b8:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 16
	hx = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(bh)))
	hz = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aa = hy
	Q = hB
	dg = hz
	dh = hA
	goto b9
e:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bp
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bo
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 16
	dp = 0
	goto s
ca:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ax = hI
	goto cb
cc:
	hK = m.G0
	di = hK - 16
	m.G0 = di
	k = di
	bi = base.B2i32(aa&1 == 0)
	goto cd
ce:
	dj = hL
	goto cf
cg:
	hM = m.G1
	dk = 0
	if base.B2i32(hM == dk)|base.B2i32(ax == dk) != 0 {
		goto cx
	}
	bS = aa
cy:
	hP = m.G1
	if hP == 0 {
		bU = bS
		goto r
	}
	F = bS
	goto ch
cx:
	m.StepsLeft = b - 1
	hN = Fn7341(m, aa, Q)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		bm = aa
		bn = Q
		bo = bi
		bp = 0
		goto e
	}
	bS = hN
	goto cy
ci:
	ay = bi
	goto cj
ck:
	if ay != 0 {
		az = F
		goto h
	}
	if F&2 != 0 {
		az = F
		goto h
	}
	hS = *(*int32)(unsafe.Add(a, uint32(F)))
	if hS&31 != 10 {
		az = F
		goto h
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	hU = Fn4176(m, F, Q)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hV = m.G1
	if hV == dl {
		bm = F
		bn = Q
		bo = ay
		bp = dl
		goto e
	}
	bT = hU
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	bj = k + 12
	bk = k + 8
	goto cp
cq:
	dm = 1
	m.StepsLeft = b - 1
	Fn7301(m, bj, bk, dm)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == dm {
		bm = bj
		bn = bk
		bo = ay
		bp = 2
		goto e
	}
	goto cr
cs:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = h2
	goto ct
cu:
	dn = 1
	m.StepsLeft = b - 1
	h4 = Fn10737(m, bl, 45, dn, k)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == dn {
		bm = bl
		bn = bk
		bo = ay
		bp = 3
		goto e
	}
	do = h4
	goto cv
cw:
	m.G0 = k + 16
	dp = bU
	goto s
aF:
	dr = 0
	ij = m.G1
	if ij == 2 {
		goto cz
	}
	ab = br
cA:
	iq = m.G1
	if iq == 2 {
		goto cB
	}
	bV = dr
cC:
	ix = m.G1
	ds = 1
	iy = m.G1
	if iy != 0 {
		goto cD
	}
	dt = base.B2i32(ab&ds == 0)
cE:
	if dt != 0 {
		goto cF
	}
	du = ds
cG:
	if du != 0 {
		goto cH
	}
	ac = ab
cI:
	iD = m.G1
	if iD == 0 {
		goto cJ
	}
cK:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(bV == 1) != 0 {
		goto cL
	}
	dx = ac
cM:
	iI = m.G1
	if iI == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iT = m.G1
	if iT == 1 {
		n = aw
		o = br
		p = C
		q = ar
		r = as
		s = O
		t = X
		u = Y
		v = ao
		w = 10
		goto a
	}
	dB = bX
	goto aG
cz:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	ab = ip
	goto cA
t:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = dz
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + dA
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = dy
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + dA
	bX = 0
	goto i
cB:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bV = iw
	goto cC
cD:
	dt = dr
	goto cE
cF:
	du = ix
	goto cG
cH:
	iz = m.G1
	dv = 0
	if base.B2i32(iz == dv)|base.B2i32(bV == dv) != 0 {
		goto cO
	}
	bW = ab
cP:
	iC = m.G1
	if iC == 0 {
		goto cQ
	}
	ac = bW
	goto cI
cO:
	m.StepsLeft = b - 1
	iA = Fn7359(m, ab)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		dy = ab
		dz = 0
		goto t
	}
	bW = iA
	goto cP
cQ:
	bX = bW
	goto i
cJ:
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = iE ^ 8192
	goto cK
cL:
	m.StepsLeft = b - 1
	iG = Fn4115(m, ac)
	a = m.M
	b = m.StepsLeft
	dw = 1
	iH = m.G1
	if iH == dw {
		dy = ac
		dz = dw
		goto t
	}
	dx = iG
	goto cM
cN:
	bX = dx
	goto i
aI:
	*(*int32)(unsafe.Add(a, uint32(R))) = dD
	l = O
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	goto aL
aM:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
}
func Fn8595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, em, en, eo, ep, eq, S, er, es, et, eu, e, c, cz, ar, ev int32
	var ew, ex, ey, ez, eA, eB, l, eC, br, eD, eE, cA, cB, eF, cC, d int32
	var a6, eG, bs, eH, y, eI, bt, bu, cD, eJ, bv, cE, cF, eK, cG, cH int32
	var cI, bw, bx, cJ, eL, cK, as, a7, by, bz, cL, eM, bA, cM, cN, eN int32
	var cO, cP, cQ, bB, bC, cR, eO, cS, at, a8, T, cT, eP, eQ, w, eR int32
	var U, au, eS, cU, cV, eT, eU, eV, eW, eX, bD, eY, eZ, f, cW, e0 int32
	var e1, e2, e3, e4, e5, e6, V, e7, bE, e8, e9, cX, cY, bF, fa, cZ int32
	var fb, fc, c0, fd, fe, W, ff, fg, c1, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, c2, fq, fr, c3, fs, av, aw, ft, fu, fv, fw, fx, fy, bG int32
	var fz, fA, fB, fC, fD, fE, ax, fF, c4, fG, fH, fI, fJ, fK, bH, fL int32
	var fM, g, c5, fN, fO, fP, fQ, fR, fS, fT, X, fU, bI, fV, fW, c6 int32
	var c7, bJ, fX, c8, fY, fZ, c9, f0, f1, Y, f2, f3, da, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, db, gd, ge, dc, gf, ay, az, gg, gh, gi int32
	var gj, gk, gl, bK, gm, gn, gp, dd, gq, gr, a9, aA, gs, gt, bL, bM int32
	var gu, de, gv, gw, gx, gy, gz, bN, gA, gB, h, df, gC, gD, gE, gF int32
	var gG, gH, gI, Z, gJ, bO, gK, gL, dg, dh, bP, gM, di, gN, gO, dj int32
	var gP, gQ, aa, gR, gS, dk, gT, gU, gV, gW, gX, gY, gZ, g0, g1, dl int32
	var g2, g3, dm, g4, aB, aC, g5, g6, g7, g8, g9, ha, bQ, hb, hc, hd int32
	var he, hf, dn, ba, do, x, dp, bb, hg, hh, aD, hi, dq, o, bR, hj int32
	var hk, dr, ds, hl, z, hm, ab, aE, hn, dt, ho, hp, hq, hr, hs, bS int32
	var ht, hu, i, du, hv, hw, hx, hy, hz, hA, hB, ac, hC, bT, hD, hE int32
	var dv, dw, bU, hF, dx, hG, hH, dy, hI, hJ, ad, hK, hL, dz, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, dA, hV, hW, dB, hX, aF, aG, hY, hZ int32
	var h0, h1, h2, h3, bV, h4, h5, h6, h7, h8, h9, aH, ia, dC, ib, ic int32
	var id, ie, ig, bW, ih, ii, j, dD, ij, ik, il, im, in, io, ip, ae int32
	var iq, bX, ir, is, dE, dF, bY, it, dG, iu, iv, dH, iw, ix, af, iy int32
	var iz, dI, iA, iB, iC, iD, iE, iF, iG, iH, iI, dJ, iJ, iK, dK, iL int32
	var aI, aJ, iM, iN, iO, iP, iQ, iR, bZ, iS, iT, iU, iV, iW, bc, aK int32
	var iX, iY, dL, dM, iZ, dN, bd, dO, D, dP, dQ, i0, E, dR, b0, i1 int32
	var b1, b2, dS, i2, b3, dT, dU, i3, dV, dW, dX, b4, b5, dY, i4, dZ int32
	var aL, aM, i5, F, d0, b6, i6, b7, b8, d1, i7, b9, d2, d3, i8, d4 int32
	var d5, d6, ca, cb, d7, i9, d8, aN, aO, ja, ag, aP, aQ, jb, jc, jd int32
	var cc, je, A, aR, aS, jf, d9, jg, jh, be, aT, ji, jj, jk, bf, jl int32
	var ea, jm, jn, bg, bh, jo, jp, jq, cd, jr, eb, G, ah, aU, aV, js int32
	var jt, ju, bi, jv, jw, jx, ec, jy, p, q, r, s, t, jz, jA, jB int32
	var jC, jD, jE, ai, jF, jG, jH int32
	var ed, jI, jJ, n, k, jK, H, jL, jM, ce, cf, jN, cg, ch, ee, jO float64
	var aW, aj, bj, jP, I, jQ, jR, ci, cj, jS, ck, cl, ef, jT, aX, ak float64
	var bk, bl, bm, jU, eg, cm, B, jV, J, jW, jX, cn, co, jY, cp, cq float64
	var eh, jZ, aY, al, K, L, C, j0, N, j1, j2, cr, cs, j3, ct, cu float64
	var ei, j4, aZ, am, bn, j5, O, j6, j7, cv, cw, j8, cx, cy, ej, j9 float64
	var a0, an, bo, bp, bq, ka, ek, el, P, a1, ao, ap, a2, a3, Q, R float64
	var a4, a5, u, v float64
	aq = 0
	ed = float64(0)
	em = m.G1
	if em == 2 {
		goto N
	}
	e = l0
	c = l1
	cz = aq
	ar = aq
	n = ed
	k = ed
O:
	ev = m.G1
	if ev == 2 {
		goto P
	}
	l = aq
Q:
	eC = m.G1
	if eC != 0 {
		goto R
	}
	br = c & 1
S:
	eD = m.G1
	if eD == 0 {
		goto T
	}
	d = cz
	a6 = aq
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	au = ar
W:
	eS = m.G1
	cU = 0
	if base.B2i32(eS == cU)|base.B2i32(l == cU) != 0 {
		goto X
	}
	bj = n
Y:
	fD = m.G1
	if fD == 0 {
		goto Z
	}
	ax = e
aa:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(l == 1) != 0 {
		goto ab
	}
	bk = k
ac:
	gr = m.G1
	if gr == 0 {
		bL = ax
		bM = au
		cm = bk
		B = base.F64_div(bj, bk)
		goto ad
	}
	a9 = ax
	aA = au
	bl = bj
	bm = bk
C:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(l == 2) != 0 {
		goto ae
	}
	eg = bl
af:
	bL = a9
	bM = aA
	cm = bm
	B = eg
ad:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(l == 3) != 0 {
		goto ag
	}
	K = cm
ah:
	hf = m.G1
	if hf == 0 {
		goto ai
	}
	x = bL
	dp = d
	bb = bM
	L = B
	C = K
aj:
	hg = m.G1
	if hg == 0 {
		goto ak
	}
	aD = dp
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	o = aD
	bR = bb
an:
	hj = m.G1
	if hj == 0 {
		goto ao
	}
	aE = bR
ap:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(l == 4) != 0 {
		goto aq
	}
	bn = L
ar:
	h8 = m.G1
	if h8 == 0 {
		goto as
	}
	aH = x
at:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(l == 5) != 0 {
		goto au
	}
	bo = C
av:
	iW = m.G1
	if iW == 0 {
		dL = aH
		dM = aE
		el = bo
		P = base.F64_div(bn, bo)
		goto aw
	}
	bc = aH
	aK = aE
	bp = bn
	bq = bo
D:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(l == 6) != 0 {
		goto ax
	}
	ek = bp
ay:
	dL = bc
	dM = aK
	el = bq
	P = ek
aw:
	iZ = m.G1
	if iZ == 0 {
		goto az
	}
	D = dL
	dP = o
	dQ = dM
	ao = P
	ap = el
aA:
	i0 = m.G1
	if i0 == 0 {
		goto aB
	}
	ag = D
	aP = dP
	aQ = dQ
	a2 = ao
	a3 = ap
u:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(l == 7) != 0 {
		goto aC
	}
	cc = ag
aD:
	je = m.G1
	if je == 0 {
		goto aE
	}
	A = cc
	aR = aP
	aS = aQ
	Q = a2
	R = a3
r:
	jf = m.G1
	if jf == 0 {
		goto aF
	}
	be = aR
	aT = aS
aG:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(l == 8) != 0 {
		goto aH
	}
	bf = be
aI:
	jl = m.G1
	if jl == 0 {
		goto aJ
	}
	bg = A
	bh = c
aK:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(l == 9) != 0 {
		goto aL
	}
	cd = bg
aM:
	jr = m.G1
	if jr == 0 {
		goto aN
	}
	G = cd
	ah = bh
	aU = bf
	aV = aT
	a4 = Q
	a5 = R
s:
	js = m.G1
	if js == 0 {
		goto aO
	}
	bi = G
aP:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(l == 10) != 0 {
		goto aQ
	}
	ec = bi
aR:
	jy = m.G1
	if jy == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 32
	eq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	es = *(*int32)(unsafe.Add(a, uint32(S)+8))
	et = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jI = *(*float64)(unsafe.Add(a, uint32(S)+16))
	jJ = *(*float64)(unsafe.Add(a, uint32(S)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e = er
	c = eu
	cz = es
	ar = et
	n = jI
	k = jJ
	goto O
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = t
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = s
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = v
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 32
	m.StepsLeft = b
	return 0
P:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	l = eB
	goto Q
R:
	br = aq
	goto S
T:
	if br == 0 {
		goto aT
	}
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = cC
	a6 = cC & 1
	goto U
aT:
	eE = base.B2i32(c == 0)
	if c == 0 {
		ag = e
		aP = eE
		aQ = ar
		a2 = n
		a3 = k
		goto u
	}
	cA = c & 2
	if cA != 0 {
		ag = e
		aP = cA
		aQ = ar
		a2 = n
		a3 = k
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	eF = base.B2i32(cB&31 != 10)
	if cB&31 != 10 {
		x = e
		dp = eF
		bb = ar
		L = n
		C = k
		goto aj
	}
	goto aU
V:
	if a6 == 0 {
		goto aV
	}
aW:
	y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if y&1 == 0 {
		goto aX
	}
aY:
	if a6 != 0 {
		goto aZ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&16384 == 0 {
		goto a0
	}
	bv = 1
	cE = bt & 16744448
	if cE == 0 {
		as = bv
		goto h
	}
	cF = d + 12
	eK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if eK == 0 {
		goto a1
	}
	a7 = 0
v:
	if a7 == 0 {
		G = e
		ah = c
		aU = d
		aV = y
		a4 = n
		a5 = k
		goto s
	}
a2:
	if br != 0 {
		goto a3
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&16384 == 0 {
		goto a4
	}
	bA = 1
	cM = by & 16744448
	if cM == 0 {
		at = bA
		goto i
	}
	cN = c + 12
	eN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if eN == 0 {
		goto a5
	}
	a8 = 0
w:
	if a8 == 0 {
		G = e
		ah = c
		aU = d
		aV = y
		a4 = n
		a5 = k
		goto s
	}
	m.StepsLeft = b
	return 6
b:
	au = U
	goto W
E:
	if w&1 != 0 {
		a9 = e
		aA = w
		bl = n
		bm = k
		goto C
	}
	if w == 0 {
		U = w
		goto b
	}
	if w&2 != 0 {
		U = w
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	if eR&31 == 10 {
		a9 = e
		aA = w
		bl = n
		bm = k
		goto C
	}
	U = w
	goto b
t:
	if d == 0 {
		U = T
		goto b
	}
	if T != 0 {
		U = T
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	eP = base.B2i32(cT&31 != 10)
	if cT&31 != 10 {
		U = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	w = eQ
	goto E
aV:
	bs = d & 2
	if d == 0 {
		T = bs
		goto t
	}
	if bs != 0 {
		T = bs
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if eH&31 != 10 {
		T = 0
		goto t
	}
	goto aW
x:
	if a6 != 0 {
		w = y
		goto E
	}
	T = d & 2
	goto t
aX:
	if y == 0 {
		goto x
	}
	if y&2 != 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if eI&31 != 10 {
		goto x
	}
	goto aY
aZ:
	if d == 1 {
		goto a2
	}
	G = e
	ah = c
	aU = d
	aV = y
	a4 = n
	a5 = k
	goto s
h:
	a7 = as
	goto v
F:
	as = 1
	goto h
G:
	bx = bw<<2 + cI - 4
	cJ = bw
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eL != 0 {
		goto a7
	}
	cK = cJ - 1
	if cK != 0 {
		bx = bx - 4
		cJ = cK
		goto a6
	}
	goto F
a1:
	if cE == 32768 {
		as = bv
		goto h
	}
	cH = int32(uint32(bt)>>15) & 511
	if cH == 0 {
		as = bv
		goto h
	}
	cI = cF
	bw = cH
	goto G
a8:
	cG = 1
	if bu != cG {
		cI = cD
		bw = bu
		goto G
	}
	as = cG
	goto h
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eJ == 0 {
		goto a8
	}
	a7 = 0
	goto v
a7:
	a7 = 0
	goto v
a3:
	if c != 1 {
		G = e
		ah = c
		aU = d
		aV = y
		a4 = n
		a5 = k
		goto s
	}
	m.StepsLeft = b
	return 6
i:
	a8 = at
	goto w
H:
	at = 1
	goto i
I:
	bC = bB<<2 + cQ - 4
	cR = bB
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eO != 0 {
		goto ba
	}
	cS = cR - 1
	if cS != 0 {
		bC = bC - 4
		cR = cS
		goto a9
	}
	goto H
a5:
	if cM == 32768 {
		at = bA
		goto i
	}
	cP = int32(uint32(by)>>15) & 511
	if cP == 0 {
		at = bA
		goto i
	}
	cQ = cN
	bB = cP
	goto I
bb:
	cO = 1
	if bz != cO {
		cQ = cL
		bB = bz
		goto I
	}
	at = cO
	goto i
a4:
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bz == 0 {
		goto H
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if eM == 0 {
		goto bb
	}
	a8 = 0
	goto w
ba:
	a8 = 0
	goto w
X:
	cV = 0
	eT = m.G1
	if eT == 2 {
		goto bc
	}
	f = d
	cW = cV
	H = float64(0)
bd:
	e0 = m.G1
	if e0 == 2 {
		goto be
	}
	V = cV
bf:
	e7 = m.G1
	if e7 != 0 {
		goto bg
	}
	bE = base.B2i32(f == 0)
bh:
	e8 = m.G1
	if e8 == 0 {
		goto bi
	}
	bF = bE
bj:
	fa = m.G1
	cZ = 0
	if base.B2i32(fa == cZ)|base.B2i32(V == cZ) != 0 {
		goto bk
	}
bl:
	fc = m.G1
	if fc == 0 {
		goto bm
	}
	c0 = bF
bn:
	fd = m.G1
	if fd == 0 {
		goto bo
	}
	W = c0
bp:
	ff = m.G1
	if ff == 0 {
		goto bq
	}
br:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(V == 1) != 0 {
		goto bs
	}
	ce = H
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
	cf = ce
bv:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(V == 2) != 0 {
		goto bw
	}
	cg = cf
bx:
	fl = m.G1
	if fl == 0 {
		goto by
	}
	ch = cg
bz:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(V == 3) != 0 {
		goto bA
	}
bB:
	fo = m.G1
	if fo == 0 {
		goto bC
	}
	ee = ch
bD:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(V == 4) != 0 {
		goto bE
	}
	c3 = f
bF:
	fs = m.G1
	if fs == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fC = m.G1
	if fC == 1 {
		p = e
		q = c
		r = d
		s = au
		u = n
		v = k
		t = 0
		goto a
	}
	bj = aj
	goto Y
bc:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bD)))
	jK = *(*float64)(unsafe.Add(a, uint32(bD)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	f = eY
	cW = eZ
	H = jK
	goto bd
j:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aw
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = f
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = av
	*(*float64)(unsafe.Add(a, uint32(bG)+8)) = aW
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	aj = float64(0)
	goto c
be:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	V = e6
	goto bf
bg:
	bE = cW
	goto bh
bi:
	if bE == 0 {
		goto bH
	}
bI:
	cX = 0
	cY = base.B2i32(f&1 == cX)
	if cY == cX {
		goto bJ
	}
	bF = cY
	goto bj
bH:
	e9 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		c0 = e9
		goto bn
	}
	goto bI
bJ:
	aj = base.F64_convert_i32_s(f >> 1)
	goto c
bk:
	m.StepsLeft = b - 1
	Fn5021(m, f, 16798889)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		av = bF
		aW = H
		aw = 0
		goto j
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	W = fe&31 - 4
	goto bp
bq:
	switch W {
	case 0:
		goto bK
	case 1:
		ch = H
		goto bz
	default:
		ee = H
		goto bD
	case 6:
	case 11:
		cf = H
		goto bv
	}
	goto br
bK:
	jL = *(*float64)(unsafe.Add(a, uint32(f+12)))
	aj = jL
	goto c
bs:
	m.StepsLeft = b - 1
	jM = Fn4156(m, f)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fh = m.G1
	if fh == c1 {
		av = W
		aW = H
		aw = c1
		goto j
	}
	ce = jM
	goto bt
bu:
	aj = ce
	goto c
bw:
	m.StepsLeft = b - 1
	jN = Fn7560(m, f)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		av = W
		aW = cf
		aw = 2
		goto j
	}
	cg = jN
	goto bx
by:
	aj = cg
	goto c
bA:
	m.StepsLeft = b - 1
	Fn5021(m, f, 16798889)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		av = W
		aW = ch
		aw = 3
		goto j
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	c2 = 4
	m.StepsLeft = b - 1
	fq = Fn7537(m, f, c2, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		av = W
		aW = ee
		aw = c2
		goto j
	}
	c3 = fq
	goto bF
bG:
	jO = *(*float64)(unsafe.Add(a, uint32(c3+12)))
	aj = jO
	goto c
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ax = fE
	goto aa
ab:
	c4 = 0
	fG = m.G1
	if fG == 2 {
		goto bL
	}
	g = ax
	c5 = c4
	I = float64(0)
bM:
	fN = m.G1
	if fN == 2 {
		goto bN
	}
	X = c4
bO:
	fU = m.G1
	if fU != 0 {
		goto bP
	}
	bI = base.B2i32(g == 0)
bQ:
	fV = m.G1
	if fV == 0 {
		goto bR
	}
	bJ = bI
bS:
	fX = m.G1
	c8 = 0
	if base.B2i32(fX == c8)|base.B2i32(X == c8) != 0 {
		goto bT
	}
bU:
	fZ = m.G1
	if fZ == 0 {
		goto bV
	}
	c9 = bJ
bW:
	f0 = m.G1
	if f0 == 0 {
		goto bX
	}
	Y = c9
bY:
	f2 = m.G1
	if f2 == 0 {
		goto bZ
	}
b0:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(X == 1) != 0 {
		goto b1
	}
	ci = I
b2:
	f5 = m.G1
	if f5 == 0 {
		goto b3
	}
	cj = ci
b4:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(X == 2) != 0 {
		goto b5
	}
	ck = cj
b6:
	f8 = m.G1
	if f8 == 0 {
		goto b7
	}
	cl = ck
b8:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(X == 3) != 0 {
		goto b9
	}
ca:
	gb = m.G1
	if gb == 0 {
		goto cb
	}
	ef = cl
cc:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(X == 4) != 0 {
		goto cd
	}
	dc = g
ce:
	gf = m.G1
	if gf == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = 1
	gq = m.G1
	if gq == dd {
		p = ax
		q = c
		r = d
		s = au
		u = bj
		v = k
		t = dd
		goto a
	}
	bk = ak
	goto ac
bL:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 16
	fK = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bH)))
	jP = *(*float64)(unsafe.Add(a, uint32(bH)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g = fL
	c5 = fM
	I = jP
	goto bM
k:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = az
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = g
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ay
	*(*float64)(unsafe.Add(a, uint32(bK)+8)) = aX
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	ak = float64(0)
	goto d
bN:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	X = fT
	goto bO
bP:
	bI = c5
	goto bQ
bR:
	if bI == 0 {
		goto cg
	}
ch:
	c6 = 0
	c7 = base.B2i32(g&1 == c6)
	if c7 == c6 {
		goto ci
	}
	bJ = c7
	goto bS
cg:
	fW = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		c9 = fW
		goto bW
	}
	goto ch
ci:
	ak = base.F64_convert_i32_s(g >> 1)
	goto d
bT:
	m.StepsLeft = b - 1
	Fn5021(m, g, 16798889)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		ay = bJ
		aX = I
		az = 0
		goto k
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = f1&31 - 4
	goto bY
bZ:
	switch Y {
	case 0:
		goto cj
	case 1:
		cl = I
		goto b8
	default:
		ef = I
		goto cc
	case 6:
	case 11:
		cj = I
		goto b4
	}
	goto b0
cj:
	jQ = *(*float64)(unsafe.Add(a, uint32(g+12)))
	ak = jQ
	goto d
b1:
	m.StepsLeft = b - 1
	jR = Fn4156(m, g)
	a = m.M
	b = m.StepsLeft
	da = 1
	f4 = m.G1
	if f4 == da {
		ay = Y
		aX = I
		az = da
		goto k
	}
	ci = jR
	goto b2
b3:
	ak = ci
	goto d
b5:
	m.StepsLeft = b - 1
	jS = Fn7560(m, g)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		ay = Y
		aX = cj
		az = 2
		goto k
	}
	ck = jS
	goto b6
b7:
	ak = ck
	goto d
b9:
	m.StepsLeft = b - 1
	Fn5021(m, g, 16798889)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		ay = Y
		aX = cl
		az = 3
		goto k
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	db = 4
	m.StepsLeft = b - 1
	gd = Fn7537(m, g, db, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		ay = Y
		aX = ef
		az = db
		goto k
	}
	dc = gd
	goto ce
cf:
	jT = *(*float64)(unsafe.Add(a, uint32(dc+12)))
	ak = jT
	goto d
ae:
	m.StepsLeft = b - 1
	jU = Fn7365(m, d, aA)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		p = a9
		q = c
		r = d
		s = aA
		u = bl
		v = bm
		t = 2
		goto a
	}
	eg = jU
	goto af
ag:
	de = 0
	gv = m.G1
	if gv == 2 {
		goto ck
	}
	h = c
	df = de
	J = float64(0)
cl:
	gC = m.G1
	if gC == 2 {
		goto cm
	}
	Z = de
cn:
	gJ = m.G1
	if gJ != 0 {
		goto co
	}
	bO = base.B2i32(h == 0)
cp:
	gK = m.G1
	if gK == 0 {
		goto cq
	}
	bP = bO
cr:
	gM = m.G1
	di = 0
	if base.B2i32(gM == di)|base.B2i32(Z == di) != 0 {
		goto cs
	}
ct:
	gO = m.G1
	if gO == 0 {
		goto cu
	}
	dj = bP
cv:
	gP = m.G1
	if gP == 0 {
		goto cw
	}
	aa = dj
cx:
	gR = m.G1
	if gR == 0 {
		goto cy
	}
cz:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(Z == 1) != 0 {
		goto cA
	}
	cn = J
cB:
	gU = m.G1
	if gU == 0 {
		goto cC
	}
	co = cn
cD:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(Z == 2) != 0 {
		goto cE
	}
	cp = co
cF:
	gX = m.G1
	if gX == 0 {
		goto cG
	}
	cq = cp
cH:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(Z == 3) != 0 {
		goto cI
	}
cJ:
	g0 = m.G1
	if g0 == 0 {
		goto cK
	}
	eh = cq
cL:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(Z == 4) != 0 {
		goto cM
	}
	dm = h
cN:
	g4 = m.G1
	if g4 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	he = m.G1
	if he == 1 {
		p = bL
		q = c
		r = d
		s = bM
		u = B
		v = cm
		t = 3
		goto a
	}
	K = al
	goto ah
ck:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 16
	gz = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bN)))
	jV = *(*float64)(unsafe.Add(a, uint32(bN)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	h = gA
	df = gB
	J = jV
	goto cl
l:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aC
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aB
	*(*float64)(unsafe.Add(a, uint32(bQ)+8)) = aY
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	al = float64(0)
	goto e
cm:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	Z = gI
	goto cn
co:
	bO = df
	goto cp
cq:
	if bO == 0 {
		goto cP
	}
cQ:
	dg = 0
	dh = base.B2i32(h&1 == dg)
	if dh == dg {
		goto cR
	}
	bP = dh
	goto cr
cP:
	gL = base.B2i32(h&3 == 0)
	if h&3 == 0 {
		dj = gL
		goto cv
	}
	goto cQ
cR:
	al = base.F64_convert_i32_s(h >> 1)
	goto e
cs:
	m.StepsLeft = b - 1
	Fn5021(m, h, 16798889)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		aB = bP
		aY = J
		aC = 0
		goto l
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = gQ&31 - 4
	goto cx
cy:
	switch aa {
	case 0:
		goto cS
	case 1:
		cq = J
		goto cH
	default:
		eh = J
		goto cL
	case 6:
	case 11:
		co = J
		goto cD
	}
	goto cz
cS:
	jW = *(*float64)(unsafe.Add(a, uint32(h+12)))
	al = jW
	goto e
cA:
	m.StepsLeft = b - 1
	jX = Fn4156(m, h)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gT = m.G1
	if gT == dk {
		aB = aa
		aY = J
		aC = dk
		goto l
	}
	cn = jX
	goto cB
cC:
	al = cn
	goto e
cE:
	m.StepsLeft = b - 1
	jY = Fn7560(m, h)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aB = aa
		aY = co
		aC = 2
		goto l
	}
	cp = jY
	goto cF
cG:
	al = cp
	goto e
cI:
	m.StepsLeft = b - 1
	Fn5021(m, h, 16798889)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		aB = aa
		aY = cq
		aC = 3
		goto l
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	dl = 4
	m.StepsLeft = b - 1
	g2 = Fn7537(m, h, dl, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aB = aa
		aY = eh
		aC = dl
		goto l
	}
	dm = g2
	goto cN
cO:
	jZ = *(*float64)(unsafe.Add(a, uint32(dm+12)))
	al = jZ
	goto e
ai:
	if base.F64_ne(B, B)|base.F64_ne(K, K) != 0 {
		goto cT
	}
	if base.F64_eq(B, K) != 0 {
		goto cU
	}
	if base.F64_gt(B, K) != 0 {
		goto cV
	}
	if base.F64_lt(B, K) != 0 {
		goto cW
	}
	dn = 2
cX:
	ba = dn
y:
	if ba == 1 {
		goto cY
	}
	do = 0
cZ:
	m.StepsLeft = b
	return do
cT:
	ba = 2
	goto y
cU:
	ba = 1
	goto y
cV:
	ba = 3
	goto y
cW:
	dn = -1
	goto cX
cY:
	do = 6
	goto cZ
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = hh&31 - 4
	goto al
am:
	switch aD {
	case 0:
	default:
		ag = x
		aP = aD
		aQ = bb
		a2 = L
		a3 = C
		goto u
	case 11:
		D = x
		dP = aD
		dQ = bb
		ao = L
		ap = C
		goto aA
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	o = dq
	bR = dq & 1
	goto an
ao:
	if bR == 0 {
		goto c0
	}
c1:
	z = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if z&1 != 0 {
		bc = x
		aK = z
		bp = L
		bq = C
		goto D
	}
	if z == 0 {
		ab = z
		goto m
	}
	if z&2 != 0 {
		ab = z
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(z)))
	if hm&31 == 10 {
		bc = x
		aK = z
		bp = L
		bq = C
		goto D
	}
	ab = z
m:
	aE = ab
	goto ap
c0:
	hk = base.B2i32(o == 0)
	if o == 0 {
		ab = hk
		goto m
	}
	dr = o & 2
	if dr != 0 {
		ab = dr
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	hl = base.B2i32(ds&31 != 10)
	if ds&31 != 10 {
		ab = hl
		goto m
	}
	goto c1
aq:
	dt = 0
	ho = m.G1
	if ho == 2 {
		goto c2
	}
	i = o
	du = dt
	N = float64(0)
c3:
	hv = m.G1
	if hv == 2 {
		goto c4
	}
	ac = dt
c5:
	hC = m.G1
	if hC != 0 {
		goto c6
	}
	bT = base.B2i32(i == 0)
c7:
	hD = m.G1
	if hD == 0 {
		goto c8
	}
	bU = bT
c9:
	hF = m.G1
	dx = 0
	if base.B2i32(hF == dx)|base.B2i32(ac == dx) != 0 {
		goto da
	}
db:
	hH = m.G1
	if hH == 0 {
		goto dc
	}
	dy = bU
dd:
	hI = m.G1
	if hI == 0 {
		goto de
	}
	ad = dy
df:
	hK = m.G1
	if hK == 0 {
		goto dg
	}
dh:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ac == 1) != 0 {
		goto di
	}
	cr = N
dj:
	hN = m.G1
	if hN == 0 {
		goto dk
	}
	cs = cr
dl:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(ac == 2) != 0 {
		goto dm
	}
	ct = cs
dn:
	hQ = m.G1
	if hQ == 0 {
		goto do
	}
	cu = ct
dp:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(ac == 3) != 0 {
		goto dq
	}
dr:
	hT = m.G1
	if hT == 0 {
		goto ds
	}
	ei = cu
dt:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ac == 4) != 0 {
		goto du
	}
	dB = i
dv:
	hX = m.G1
	if hX == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h7 = m.G1
	if h7 == 1 {
		p = x
		q = c
		r = o
		s = aE
		u = L
		v = C
		t = 4
		goto a
	}
	bn = am
	goto ar
c2:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bS)))
	j0 = *(*float64)(unsafe.Add(a, uint32(bS)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	i = ht
	du = hu
	N = j0
	goto c3
n:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aG
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = i
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aF
	*(*float64)(unsafe.Add(a, uint32(bV)+8)) = aZ
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	am = float64(0)
	goto f
c4:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ac = hB
	goto c5
c6:
	bT = du
	goto c7
c8:
	if bT == 0 {
		goto dx
	}
dy:
	dv = 0
	dw = base.B2i32(i&1 == dv)
	if dw == dv {
		goto dz
	}
	bU = dw
	goto c9
dx:
	hE = base.B2i32(i&3 == 0)
	if i&3 == 0 {
		dy = hE
		goto dd
	}
	goto dy
dz:
	am = base.F64_convert_i32_s(i >> 1)
	goto f
da:
	m.StepsLeft = b - 1
	Fn5021(m, i, 16798889)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aF = bU
		aZ = N
		aG = 0
		goto n
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = hJ&31 - 4
	goto df
dg:
	switch ad {
	case 0:
		goto dA
	case 1:
		cu = N
		goto dp
	default:
		ei = N
		goto dt
	case 6:
	case 11:
		cs = N
		goto dl
	}
	goto dh
dA:
	j1 = *(*float64)(unsafe.Add(a, uint32(i+12)))
	am = j1
	goto f
di:
	m.StepsLeft = b - 1
	j2 = Fn4156(m, i)
	a = m.M
	b = m.StepsLeft
	dz = 1
	hM = m.G1
	if hM == dz {
		aF = ad
		aZ = N
		aG = dz
		goto n
	}
	cr = j2
	goto dj
dk:
	am = cr
	goto f
dm:
	m.StepsLeft = b - 1
	j3 = Fn7560(m, i)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		aF = ad
		aZ = cs
		aG = 2
		goto n
	}
	ct = j3
	goto dn
do:
	am = ct
	goto f
dq:
	m.StepsLeft = b - 1
	Fn5021(m, i, 16798889)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		aF = ad
		aZ = cu
		aG = 3
		goto n
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	dA = 4
	m.StepsLeft = b - 1
	hV = Fn7537(m, i, dA, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		aF = ad
		aZ = ei
		aG = dA
		goto n
	}
	dB = hV
	goto dv
dw:
	j4 = *(*float64)(unsafe.Add(a, uint32(dB+12)))
	am = j4
	goto f
as:
	h9 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aH = h9
	goto at
au:
	dC = 0
	ib = m.G1
	if ib == 2 {
		goto dB
	}
	j = aH
	dD = dC
	O = float64(0)
dC:
	ij = m.G1
	if ij == 2 {
		goto dD
	}
	ae = dC
dE:
	iq = m.G1
	if iq != 0 {
		goto dF
	}
	bX = base.B2i32(j == 0)
dG:
	ir = m.G1
	if ir == 0 {
		goto dH
	}
	bY = bX
dI:
	it = m.G1
	dG = 0
	if base.B2i32(it == dG)|base.B2i32(ae == dG) != 0 {
		goto dJ
	}
dK:
	iv = m.G1
	if iv == 0 {
		goto dL
	}
	dH = bY
dM:
	iw = m.G1
	if iw == 0 {
		goto dN
	}
	af = dH
dO:
	iy = m.G1
	if iy == 0 {
		goto dP
	}
dQ:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(ae == 1) != 0 {
		goto dR
	}
	cv = O
dS:
	iB = m.G1
	if iB == 0 {
		goto dT
	}
	cw = cv
dU:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(ae == 2) != 0 {
		goto dV
	}
	cx = cw
dW:
	iE = m.G1
	if iE == 0 {
		goto dX
	}
	cy = cx
dY:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ae == 3) != 0 {
		goto dZ
	}
d0:
	iH = m.G1
	if iH == 0 {
		goto d1
	}
	ej = cy
d2:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(ae == 4) != 0 {
		goto d3
	}
	dK = j
d4:
	iL = m.G1
	if iL == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iV = m.G1
	if iV == 1 {
		p = aH
		q = c
		r = o
		s = aE
		u = bn
		v = C
		t = 5
		goto a
	}
	bo = an
	goto av
dB:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 16
	ig = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bW)))
	j5 = *(*float64)(unsafe.Add(a, uint32(bW)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	j = ih
	dD = ii
	O = j5
	goto dC
o:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = aJ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aI
	*(*float64)(unsafe.Add(a, uint32(bZ)+8)) = a0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	an = float64(0)
	goto g
dD:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	ae = ip
	goto dE
dF:
	bX = dD
	goto dG
dH:
	if bX == 0 {
		goto d6
	}
d7:
	dE = 0
	dF = base.B2i32(j&1 == dE)
	if dF == dE {
		goto d8
	}
	bY = dF
	goto dI
d6:
	is = base.B2i32(j&3 == 0)
	if j&3 == 0 {
		dH = is
		goto dM
	}
	goto d7
d8:
	an = base.F64_convert_i32_s(j >> 1)
	goto g
dJ:
	m.StepsLeft = b - 1
	Fn5021(m, j, 16798889)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		aI = bY
		a0 = O
		aJ = 0
		goto o
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	ix = *(*int32)(unsafe.Add(a, uint32(j)))
	af = ix&31 - 4
	goto dO
dP:
	switch af {
	case 0:
		goto d9
	case 1:
		cy = O
		goto dY
	default:
		ej = O
		goto d2
	case 6:
	case 11:
		cw = O
		goto dU
	}
	goto dQ
d9:
	j6 = *(*float64)(unsafe.Add(a, uint32(j+12)))
	an = j6
	goto g
dR:
	m.StepsLeft = b - 1
	j7 = Fn4156(m, j)
	a = m.M
	b = m.StepsLeft
	dI = 1
	iA = m.G1
	if iA == dI {
		aI = af
		a0 = O
		aJ = dI
		goto o
	}
	cv = j7
	goto dS
dT:
	an = cv
	goto g
dV:
	m.StepsLeft = b - 1
	j8 = Fn7560(m, j)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		aI = af
		a0 = cw
		aJ = 2
		goto o
	}
	cx = j8
	goto dW
dX:
	an = cx
	goto g
dZ:
	m.StepsLeft = b - 1
	Fn5021(m, j, 16798889)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aI = af
		a0 = cy
		aJ = 3
		goto o
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	dJ = 4
	m.StepsLeft = b - 1
	iJ = Fn7537(m, j, dJ, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		aI = af
		a0 = ej
		aJ = dJ
		goto o
	}
	dK = iJ
	goto d4
d5:
	j9 = *(*float64)(unsafe.Add(a, uint32(dK+12)))
	an = j9
	goto g
ax:
	m.StepsLeft = b - 1
	ka = Fn7365(m, o, aK)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		p = bc
		q = c
		r = o
		s = aK
		u = bp
		v = bq
		t = 6
		goto a
	}
	ek = ka
	goto ay
az:
	a1 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_ne(P, P)|base.F64_ne(a1, a1) != 0 {
		goto ea
	}
	if base.F64_eq(P, a1) != 0 {
		goto eb
	}
	if base.F64_gt(P, a1) != 0 {
		goto ec
	}
	if base.F64_lt(P, a1) != 0 {
		goto ed
	}
	dN = 2
ee:
	bd = dN
z:
	if bd == 1 {
		goto ef
	}
	dO = 0
eg:
	m.StepsLeft = b
	return dO
ea:
	bd = 2
	goto z
eb:
	bd = 1
	goto z
ec:
	bd = 3
	goto z
ed:
	dN = -1
	goto ee
ef:
	dO = 6
	goto eg
aB:
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	dR = 0
	b0 = base.B2i32(E&1 == dR)
	if b0 == dR {
		goto eh
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b1&16384 == 0 {
		goto ei
	}
	b3 = 1
	dT = b1 & 16744448
	if dT == 0 {
		aL = b3
		goto p
	}
	dU = E + 12
	i3 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if i3 == 0 {
		goto ej
	}
	aM = 0
A:
	i5 = base.B2i32(aM == 0)
	if aM == 0 {
		A = D
		aR = i5
		aS = b0
		Q = ao
		R = ap
		goto r
	}
ek:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d0 = 0
	b6 = base.B2i32(F&1 == d0)
	if b6 == d0 {
		goto el
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b7&16384 == 0 {
		goto em
	}
	b9 = 1
	d2 = b7 & 16744448
	if d2 == 0 {
		aN = b9
		goto q
	}
	d3 = F + 12
	i8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if i8 == 0 {
		goto en
	}
	aO = 0
B:
	ja = base.B2i32(aO == 0)
	if aO == 0 {
		A = D
		aR = ja
		aS = b6
		Q = ao
		R = ap
		goto r
	}
	m.StepsLeft = b
	return 6
eh:
	i1 = base.B2i32(E == 1)
	if E == 1 {
		goto ek
	}
	A = D
	aR = i1
	aS = b0
	Q = ao
	R = ap
	goto r
p:
	aM = aL
	goto A
J:
	aL = 1
	goto p
K:
	b5 = b4<<2 + dX - 4
	dY = b4
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if i4 != 0 {
		goto ep
	}
	dZ = dY - 1
	if dZ != 0 {
		b5 = b5 - 4
		dY = dZ
		goto eo
	}
	goto J
ej:
	if dT == 32768 {
		aL = b3
		goto p
	}
	dW = int32(uint32(b1)>>15) & 511
	if dW == 0 {
		aL = b3
		goto p
	}
	dX = dU
	b4 = dW
	goto K
eq:
	dV = 1
	if b2 != dV {
		dX = dS
		b4 = b2
		goto K
	}
	aL = dV
	goto p
ei:
	b2 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if b2 == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E+16)))
	i2 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if i2 == 0 {
		goto eq
	}
	aM = 0
	goto A
ep:
	aM = 0
	goto A
el:
	i6 = base.B2i32(F != 1)
	if F != 1 {
		A = D
		aR = i6
		aS = b6
		Q = ao
		R = ap
		goto r
	}
	m.StepsLeft = b
	return 6
q:
	aO = aN
	goto B
L:
	aN = 1
	goto q
M:
	cb = ca<<2 + d6 - 4
	d7 = ca
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if i9 != 0 {
		goto es
	}
	d8 = d7 - 1
	if d8 != 0 {
		cb = cb - 4
		d7 = d8
		goto er
	}
	goto L
en:
	if d2 == 32768 {
		aN = b9
		goto q
	}
	d5 = int32(uint32(b7)>>15) & 511
	if d5 == 0 {
		aN = b9
		goto q
	}
	d6 = d3
	ca = d5
	goto M
et:
	d4 = 1
	if b8 != d4 {
		d6 = d1
		ca = b8
		goto M
	}
	aN = d4
	goto q
em:
	b8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if b8 == 0 {
		goto L
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	i7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if i7 == 0 {
		goto et
	}
	aO = 0
	goto B
es:
	aO = 0
	goto B
aC:
	m.StepsLeft = b - 1
	jc = Fn8586(m, c, ag)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		p = ag
		q = c
		r = aP
		s = aQ
		u = a2
		v = a3
		t = 7
		goto a
	}
	cc = jc
	goto aD
aE:
	m.StepsLeft = b
	return cc
aF:
	d9 = 12
	jg = *(*int32)(unsafe.Add(a, uint32(c+d9)))
	jh = *(*int32)(unsafe.Add(a, uint32(A+d9)))
	be = jh
	aT = jg
	goto aG
aH:
	m.StepsLeft = b - 1
	jj = Fn7376(m, be, aT)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		p = A
		q = c
		r = be
		s = aT
		u = Q
		v = R
		t = 8
		goto a
	}
	bf = jj
	goto aI
aJ:
	if bf != 0 {
		ea = 16
		jm = *(*int32)(unsafe.Add(a, uint32(c+ea)))
		jn = *(*int32)(unsafe.Add(a, uint32(A+ea)))
		bg = jn
		bh = jm
		goto aK
	}
	m.StepsLeft = b
	return 0
aL:
	m.StepsLeft = b - 1
	jp = Fn7376(m, bg, bh)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		p = bg
		q = bh
		r = bf
		s = aT
		u = Q
		v = R
		t = 9
		goto a
	}
	cd = jp
	goto aM
aN:
	if cd != 0 {
		goto eu
	}
	eb = 0
ev:
	m.StepsLeft = b
	return eb
eu:
	eb = 6
	goto ev
aO:
	jt = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if jt == 3 {
		ju = *(*int32)(unsafe.Add(a, uint32(G+12)))
		bi = ju
		goto aP
	}
	m.StepsLeft = b
	return 0
aQ:
	m.StepsLeft = b - 1
	jw = Fn7376(m, bi, ah)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		p = bi
		q = ah
		r = aU
		s = aV
		u = a4
		v = a5
		t = 10
		goto a
	}
	ec = jw
	goto aR
aS:
	m.StepsLeft = b
	return ec
}
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, cI, cJ, cK, cL, cM, h, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, ae, as, g, e, c, f, l, bo, bp, d, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, bq, at, C, c5, br, c6, bs, au, aP, c7, bt, bu int32
	var c8, c9, aQ, da, af, r, db, av, dc, bv, bw, W, dd, de, bx, aw int32
	var df, aR, dg, dh, aS, di, ag, dj, s, by, n, ax, bz, bA, aT, bB int32
	var aU, dk, dl, aV, ay, bC, bD, dm, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, X, ah, dn, do, dp, bN, ai, E, t, dq, bO, dr, bP, ds int32
	var dt, az, du, bQ, bR, dv, aW, bS, bT, bU, aX, aY, aZ, a0, a1, dw int32
	var aA, aj, a2, i, a3, bV, dx, bW, aB, aC, j, aD, bX, bY, a4, bZ int32
	var Y, dy, b0, b1, a5, b2, b3, a6, b4, b5, dz, b6, b7, b8, aE, a7 int32
	var F, aF, a8, a9, G, dA, b9, ca, cb, u, Z, aa, cc, dB, dC, cd int32
	var dD, ak, o, H, dE, ce, dF, cf, dG, dH, aG, dI, cg, ba, dJ, bb int32
	var ch, ci, cj, bc, ck, cl, cm, cn, aH, aI, aJ, aK, aL, aM, dK, co int32
	var dL, dM, aN, dN, cp, al, am, an, I, J, ao, ab, K, dO, cq, cr int32
	var L, bd, ap, dP, dQ, dR, ac, ad, dS, cs, dT, dU, aq, dV, ct, be int32
	var cu, cv, dW, v, w, x, y, z, p, A, B, dX, aO, bf, bg, bh int32
	var bi, bj, bk, bl, dY, cw, dZ, cx, cy, cz, bm, cA, cB, cC, cD, bn int32
	var cE, cF, d0, cG, d1, d2, cH, d3, N, O, P, Q, R, S, T, U int32
	var V, d4, d5, d6, d7, d8, d9, k, ea, eb, ec int32
	ar = 0
	cI = m.G1
	if cI == 2 {
		goto g
	}
	ae = l0
	as = l1
	g = l2
	e = l3
	c = l4
	f = l5
	l = l6
	bo = ar
	bp = ar
	d = ar
h:
	cX = m.G1
	if cX == 2 {
		goto i
	}
	q = ar
j:
	c4 = m.G1
	if c4 == 0 {
		goto k
	}
	at = bo
	C = bp
l:
	c5 = m.G1
	if c5 == 0 {
		goto m
	}
	au = ae
	aP = as
n:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(q == bt) != 0 {
		goto o
	}
	aQ = au
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	af = aQ
	r = aP
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	av = base.B2i32(e == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	W = av
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	aw = af
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aS = aw
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ag = aS
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	bF = ag
	bG = r
	bH = g
	bI = W
	bJ = C
D:
	bK = bF
	bL = bG
	D = bH
	bM = e
	X = bI
	ah = bJ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto F
	}
	ai = bK
	E = bL
	t = bM
G:
	dq = m.G1
	if ai != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
	bR = X
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aY = ai
	aZ = D
	a0 = bR
	a1 = ah
M:
	dw = m.G1
	if dw == 0 {
		bm = aY
		cA = E
		cB = aZ
		cC = t
		cD = c
		bn = a0
		cE = a1
		cF = d
		goto N
	}
	aA = aY
	aj = E
	a2 = aZ
	i = t
	a3 = a0
	bV = a1
O:
	dx = m.G1
	if dx == 0 {
		goto P
	}
	aE = aA
	a7 = aj
	F = a2
	aF = i
	a8 = c
	a9 = a3
	G = bV
Q:
	dA = m.G1
	if dA == 0 {
		goto R
	}
	b9 = aF
S:
	ca = aE
	cb = a7
	u = b9
	Z = a8
	aa = a9
	cc = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto U
	}
	ak = ca
	o = cb
	H = cc
V:
	dE = m.G1
	ce = 0
	if H&base.B2i32(dE == ce) == ce {
		goto W
	}
	ba = aa
X:
	dJ = m.G1
	if dJ == 0 {
		goto Y
	}
	ck = ak
	cl = u
	cm = Z
	cn = ba
Z:
	aH = ck
	aI = o
	aJ = cl
	aK = cm
	aL = cn
	aM = H
aa:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(q == 4) != 0 {
		goto ab
	}
	aN = aL
ac:
	dN = m.G1
	if aN != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp == 0 {
		v = aH
		w = aI
		x = F
		y = aJ
		z = aK
		p = aN
		A = G
		B = aM
		goto a
	}
	al = aH
	am = aI
	an = F
	I = aJ
	J = aK
	ao = aN
	ab = G
	K = aM
c:
	dO = m.G1
	if dO|ab == 0 {
		goto af
	}
	cq = al
	cr = am
	L = an
	bd = ao
	ap = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	ac = cq
	ad = cr
ai:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aq = bd
ak:
	dV = m.G1
	if dV == 0 {
		goto al
	}
	cu = L
	cv = ap
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	v = ac
	w = ad
	x = cu
	y = I
	z = J
	p = aq
	A = cv
	B = K
a:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aO = v
	bf = w
	bg = x
	bh = y
	bi = z
	bj = p
	bk = A
	bl = B
d:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	cy = aO
	cz = bj
aq:
	bm = cy
	cA = bf
	cB = bg
	cC = bh
	cD = bi
	bn = cz
	cE = bk
	cF = bl
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cH = bm
as:
	d3 = m.G1
	if d3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = cN
	as = cW
	g = cO
	e = cP
	c = cQ
	f = cR
	l = cS
	bo = cT
	bp = cU
	d = cV
	goto h
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = V
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = U
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
i:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto j
k:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	at = bq
	C = as | e
	goto l
m:
	if C != 0 {
		af = ae
		r = as
		goto r
	}
	br = base.B2i32(g|c == 0)
	if g|c == 0 {
		v = ae
		w = br
		x = g
		y = e
		z = c
		p = at
		A = C
		B = d
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if c6 <= 1 {
		goto au
	}
	bs = 0
av:
	au = bs
	aP = br
	goto n
au:
	bs = 128
	goto av
o:
	bu = 1
	m.StepsLeft = b - 1
	c8 = Fn8937(m, f, l, au, -1, bu)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == bu {
		N = au
		O = aP
		P = g
		Q = e
		R = c
		S = at
		T = C
		U = d
		V = 0
		goto b
	}
	aQ = c8
	goto p
q:
	m.StepsLeft = b
	return aQ
s:
	av = at
	goto t
u:
	if r != 0 {
		goto aw
	}
	bv = 1
ax:
	if bv == 0 {
		aA = af
		aj = r
		a2 = g
		i = e
		a3 = av
		bV = C
		goto O
	}
	if e != 0 {
		goto ay
	}
	bw = c
az:
	W = base.B2i32(bw == 0)
	goto v
aw:
	bv = av
	goto ax
ay:
	bw = g
	goto az
w:
	if W != 0 {
		ag = af
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if de <= 1 {
		goto aA
	}
	bx = 0
aB:
	aw = bx
	goto x
aA:
	bx = 128
	goto aB
y:
	aR = 1
	m.StepsLeft = b - 1
	dg = Fn8937(m, f, l, aw, -1, aR)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aR {
		N = aw
		O = r
		P = g
		Q = e
		R = c
		S = W
		T = C
		U = d
		V = aR
		goto b
	}
	aS = dg
	goto z
A:
	m.StepsLeft = b
	return aS
C:
	if e != 0 {
		goto aC
	}
	s = r
aD:
	if e != 0 {
		goto aE
	}
	by = g
aF:
	if by == 0 {
		goto aG
	}
	if s == 0 {
		aO = ag
		bf = r
		bg = g
		bh = e
		bi = c
		bj = W
		bk = s
		bl = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(aV)))
	bC = base.B2i32(ay <= 0)
	if ay <= 0 {
		aO = ag
		bf = bC
		bg = aV
		bh = e
		bi = c
		bj = W
		bk = ay
		bl = d
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	dm = base.B2i32(1 < bD)
	if 1 < bD {
		goto aH
	}
	bE = 128
aI:
	bF = dm
	bG = bC
	bH = aV + 8
	bI = bE
	bJ = ay
	goto D
aC:
	s = e
	goto aD
aE:
	by = c
	goto aF
aG:
	m.StepsLeft = b - 1
	n = Fn12590(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto aJ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ax == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	bz = Fn12589(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto e
	}
	aT = -5
aL:
	if aT != 0 {
		v = ax
		w = r
		x = n
		y = e
		z = c
		p = aT
		A = s
		B = d
		goto a
	}
	bB = 4
	aU = *(*int32)(unsafe.Add(a, uint32(s+bB)))
	*(*int32)(unsafe.Add(a, uint32(n+bB))) = aU
	if aU != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b
	return 0
aJ:
	m.StepsLeft = b
	return -5
e:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ax
	aT = bA
	goto aL
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto e
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, dk, dl, aU)
	goto aN
aH:
	bE = 0
	goto aI
F:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(D-4)))
	bN = dp - 1
	ai = base.B2i32(uint32(bN) < uint32(X))
	E = bN
	t = do
	goto G
H:
	bO = dq
	goto I
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto aO
	}
	az = X
aP:
	du = m.G1
	if az != 0 {
		goto aQ
	}
	bQ = 1
aR:
	if bQ == 0 {
		v = ai
		w = E
		x = D
		y = t
		z = c
		p = az
		A = ah
		B = d
		goto a
	}
	bR = az
	goto K
aO:
	bP = 1
	m.StepsLeft = b - 1
	ds = Fn8937(m, f, l, X, E, bP)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bP {
		N = ai
		O = E
		P = D
		Q = t
		R = c
		S = X
		T = ah
		U = d
		V = 2
		goto b
	}
	az = ds
	goto aP
aQ:
	bQ = du
	goto aR
L:
	aW = base.B2i32(t != -1)
	if aW == 0 {
		goto aS
	}
	bS = D + 8
	bT = 1
	bU = t + bT
	aX = ah - bT
	if aX != 0 {
		bK = aW
		bL = E
		D = bS
		bM = t
		X = bU
		ah = aX
		goto E
	}
	aY = aW
	aZ = bS
	a0 = bU
	a1 = aX
	goto M
aS:
	m.StepsLeft = b
	return 0
P:
	if a2 == 0 {
		goto aT
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = a5 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c != 0 {
		al = aA
		am = aj
		an = b2
		I = a5
		J = c
		ao = a3
		ab = b3
		K = d
		goto c
	}
	a6 = aj
	b4 = b2
	b5 = b3
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if dz <= 1 {
		goto aV
	}
	b6 = 0
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = base.B2i32(b8 <= 0)
	a7 = a6
	F = b4
	aF = b7
	a8 = b8
	a9 = b6
	G = b5
	goto Q
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = bW + 4
	aC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if c != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	j = Fn12590(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j == 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bX = Fn12589(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto f
	}
	a4 = -5
a0:
	if a4 != 0 {
		v = aD
		w = j
		x = aB
		y = i
		z = c
		p = a4
		A = aC
		B = d
		goto a
	}
	bZ = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	*(*int32)(unsafe.Add(a, uint32(j+bZ))) = Y
	dy = base.B2i32(Y == 0)
	if Y == 0 {
		al = dy
		am = j
		an = aB
		I = i
		J = c
		ao = Y
		ab = aC
		K = d
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, b0, b1, Y)
	al = b0
	am = b1
	an = aB
	I = i
	J = c
	ao = Y
	ab = aC
	K = d
	goto c
aX:
	a6 = i
	b4 = aB
	b5 = aC
	goto aU
aY:
	m.StepsLeft = b
	return -5
f:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bY
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aD
	a4 = bY
	goto a0
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto f
aV:
	b6 = 128
	goto aW
R:
	if aE != 0 {
		aH = aE
		aI = a7
		aJ = aF
		aK = a8
		aL = a9
		aM = d
		goto aa
	}
	b9 = aF + 8
	goto S
U:
	dC = *(*int32)(unsafe.Add(a, uint32(u-4)))
	cd = dC - 1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = cd
	o = dD
	H = base.B2i32(uint32(cd) < uint32(aa))
	goto V
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(q == 3) != 0 {
		goto a1
	}
	aG = aa
a2:
	dI = m.G1
	if aG != 0 {
		goto a3
	}
	cg = 1
a4:
	if cg == 0 {
		v = ak
		w = o
		x = F
		y = u
		z = Z
		p = aG
		A = G
		B = H
		goto a
	}
	ba = aG
	goto X
a1:
	cf = 1
	m.StepsLeft = b - 1
	dG = Fn8937(m, f, l, aa, ak, cf)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cf {
		N = ak
		O = o
		P = F
		Q = u
		R = Z
		S = aa
		T = G
		U = H
		V = 3
		goto b
	}
	aG = dG
	goto a2
a3:
	cg = dI
	goto a4
Y:
	bb = base.B2i32(o == -1)
	if o == -1 {
		al = bb
		am = o
		an = F
		I = u
		J = Z
		ao = ba
		ab = G
		K = H
		goto c
	}
	ch = u + 8
	ci = 1
	cj = o + ci
	bc = Z - ci
	if bc != 0 {
		ca = bb
		cb = o
		u = ch
		Z = bc
		aa = cj
		cc = H
		goto T
	}
	ck = bb
	cl = ch
	cm = bc
	cn = cj
	goto Z
ab:
	co = 1
	m.StepsLeft = b - 1
	dL = Fn8937(m, f, l, aL, -1, co)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == co {
		N = aH
		O = aI
		P = F
		Q = aJ
		R = aK
		S = aL
		T = G
		U = aM
		V = 4
		goto b
	}
	aN = dL
	goto ac
ad:
	cp = dN
	goto ae
af:
	m.StepsLeft = b
	return 0
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = dR
	ad = dQ
	goto ai
aj:
	cs = 1
	m.StepsLeft = b - 1
	dT = Fn8937(m, f, l, ac, ad, cs)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == cs {
		N = ac
		O = ad
		P = L
		Q = I
		R = J
		S = bd
		T = ap
		U = K
		V = 5
		goto b
	}
	aq = dT
	goto ak
al:
	if aq != 0 {
		v = ac
		w = ad
		x = L
		y = I
		z = J
		p = aq
		A = ap
		B = K
		goto a
	}
	ct = L + 8
	be = ap - 1
	if be != 0 {
		cq = ac
		cr = ad
		L = ct
		bd = aq
		ap = be
		goto ag
	}
	cu = ct
	cv = be
	goto am
an:
	m.StepsLeft = b
	return 0
ao:
	m.StepsLeft = b
	return p
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	dZ = base.B2i32(1 < cw)
	if 1 < cw {
		goto a5
	}
	cx = 128
a6:
	cy = dZ
	cz = cx
	goto aq
a5:
	cx = 0
	goto a6
ar:
	cG = 1
	m.StepsLeft = b - 1
	d1 = Fn8937(m, f, l, bn, -1, cG)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == cG {
		N = bm
		O = cA
		P = cB
		Q = cC
		R = cD
		S = bn
		T = cE
		U = cF
		V = 6
		goto b
	}
	cH = d1
	goto as
at:
	m.StepsLeft = b
	return cH
}
func Fn9213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fe, ff, fg, fh, fi, s, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, f, c, an, U, V, aV, cB, cC, cD, aW, aX, fu, fv, fw int32
	var fx, fy, fz, fA, g, fB, fC, cE, cF, fD, ao, aY, i, fE, cG, cH int32
	var cI, cJ, W, L, fF, cK, N, cL, fG, cM, aZ, cN, fH, fI, a0, a1 int32
	var cO, cP, cQ, cR, cS, a2, cT, cU, a3, cV, cW, a4, cX, cY, fJ, a5 int32
	var fK, cZ, O, fL, a6, d, a7, fM, c0, fN, fO, e, fP, fQ, a8, fR int32
	var c1, X, fS, c2, fT, c3, ap, fU, fV, fW, fX, fY, aq, fZ, f0, f1 int32
	var f2, z, a9, ba, bb, f3, f4, f5, f6, f7, f8, f9, ar, ga, c4, c5 int32
	var gb, gc, D, gd, c6, ge, c7, gf, c8, bc, E, gg, gh, c9, gi, da int32
	var gj, bd, gk, be, db, dc, dd, de, df, dg, dh, di, as, dj, bf, gl int32
	var dk, gm, gn, dl, gp, gq, bg, bh, bi, bj, bk, gr, gs, gt, gu, gv int32
	var gw, at, gx, gy, gz, dm, dn, gA, F, gB, do, gC, Y, au, gD, bl int32
	var gE, gF, gG, gH, gI, bm, gJ, gK, gL, t, dp, dq, gM, gN, gO, gP int32
	var gQ, gR, gS, dr, gT, gU, ds, bn, P, gV, gW, bo, gX, bp, dt, gY int32
	var gZ, bq, du, dv, g0, g1, br, dw, g2, g3, dx, av, dy, bs, g4, dz int32
	var g5, g6, bt, g7, Z, g8, dA, bu, g9, ha, hb, hc, hd, he, hf, bv int32
	var hg, hh, hi, dB, hj, G, hk, bw, hl, hm, hn, ho, hp, aw, hq, hr int32
	var hs, ht, aa, bx, dC, dD, hu, hv, hw, hx, hy, hz, hA, dE, hB, hC int32
	var dF, by, dG, hD, hE, dH, dI, bz, bA, ab, hF, dJ, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, ax, hO, hP, hQ, dK, hR, bB, hS, bC, bD, bE, hT int32
	var hU, hV, bF, hW, dL, ac, ay, hX, hY, az, hZ, bG, h0, h1, h2, h3 int32
	var h4, bH, h5, h6, h7, u, dM, dN, h8, h9, ia, ib, ic, id, ie, dO int32
	var ig, ih, dP, bI, Q, ii, ij, bJ, ik, bK, dQ, il, im, bL, dR, dS int32
	var in, io, bM, dT, ip, iq, dU, aA, dV, bN, ir, dW, is, it, bO, iu int32
	var ad, iv, dX, bP, iw, ix, iy, iz, iA, iB, iC, bQ, iD, iE, iF, dY int32
	var iG, R, iH, bR, iI, iJ, iK, iL, iM, aB, iN, iO, iP, iQ, ae, bS int32
	var dZ, d0, iR, iS, iT, iU, iV, iW, iX, d1, iY, iZ, d2, bT, d3, i0 int32
	var i1, d4, d5, bU, bV, af, i2, d6, i3, i4, i5, i6, i7, i8, i9, ja int32
	var aC, jb, jc, jd, d7, je, d8, jf, jg, d9, bW, ea, jh, H, eb, aD int32
	var ec, bX, ed, bY, bZ, ji, ee, aE, ag, jj, ef, jk, aF, jl, jm, b0 int32
	var jn, v, eg, eh, b1, S, T, jo, I, jp, ei, ej, jq, ek, b2, el int32
	var jr, js, b3, b4, em, en, eo, ep, eq, b5, er, es, b6, et, eu, b7 int32
	var ev, ew, jt, b8, ex, ey, b9, ah, ez, ju, ai, A, ca, jv, jw, jx int32
	var x, jy, aj, jz, eA, jA, eB, aG, jB, jC, jD, jE, jF, aH, jG, jH int32
	var jI, jJ, B, cb, cc, cd, jK, jL, jM, jN, jO, jP, jQ, aI, jR, eC int32
	var eD, jS, jT, J, jU, eE, jV, eF, jW, eG, ce, K, jX, jY, eH, jZ int32
	var eI, j0, cf, j1, cg, eJ, eK, eL, eM, eN, eO, eP, eQ, aJ, eR, ch int32
	var j2, eS, j3, j4, eT, j5, j6, ci, cj, ck, cl, cm, j7, j8, j9, ka int32
	var kb, kc, aK, kd, ke, kf, eU, kg, h, kh, eV, ki, aL, aM, kj, cn int32
	var kk, kl, km, kn, ko, aN, kp, kq, kr, ks, co, cp, eW, eX, kt, ku int32
	var kv, kw, kx, ky, kz, eY, kA, kB, eZ, cq, e0, kC, kD, e1, cr, ak int32
	var kE, e2, kF, kG, kH, kI, kJ, kK, kL, kM, aO, kN, kO, kP, e3, kQ int32
	var e4, kR, cs, kS, ct, cu, aP, kT, kU, aQ, aR, aS, kV, kW, kX, al int32
	var cv, kY, cw, kZ, k0, k1, k2, k3, aT, k4, k5, k6, k7, cx, cy, e5 int32
	var e6, k8, k9, la, lb, lc, ld, le, e7, lf, lg, e8, cz, e9, lh, li int32
	var fa, cA, am, lj, fb, lk, ll, lm, ln, lo, lp, lq, lr, aU, ls, lt int32
	var lu, lv, lw, lx, y, ly, j, k, l, n, o, p, q, r, lz, lA int32
	var lB, lC, lD, lE, w, lF, lG, lH int32
	var fc, fd int64
	C = 0
	fe = m.G1
	if fe == 2 {
		goto A
	}
	f = l0
	c = l1
	an = l2
	U = l3
	V = l4
	aV = C
	cB = C
	cC = C
	cD = C
	aW = C
	aX = C
B:
	fu = m.G1
	if fu == 2 {
		goto C
	}
	g = C
D:
	fB = m.G1
	if fB == 0 {
		goto E
	}
	ao = cB
	aY = cC
	i = cD
F:
	fE = m.G1
	if ao != 0 {
		goto G
	}
	cG = 1
H:
	if cG != 0 {
		goto I
	}
	v = f
	eg = aV
	eh = ao
	b1 = aY
	S = aW
	T = aX
J:
	jo = m.G1
	if jo == 0 {
		goto K
	}
	ai = eg
	A = eh
	ca = b1
L:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(g == 8) != 0 {
		goto M
	}
	x = ca
N:
	jy = m.G1
	if jy == 0 {
		goto O
	}
	aj = c
P:
	jz = m.G1
	if aj != 0 {
		goto Q
	}
	eA = 1
R:
	if eA == 0 {
		aQ = aj
		aR = ai
		aS = A
		goto c
	}
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 9) != 0 {
		goto S
	}
	h = ai
T:
	kh = m.G1
	if kh == 0 {
		goto U
	}
	aL = aj
	aM = A
V:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 10) != 0 {
		goto W
	}
	e4 = aL
X:
	kR = m.G1
	if kR == 0 {
		goto Y
	}
	cu = e4
	aP = aM
Z:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(g == 11) != 0 {
		goto aa
	}
ab:
	aQ = cu
	aR = h
	aS = aP
c:
	kV = m.G1
	if kV == 0 {
		goto ac
	}
	al = v
	cv = aQ
ad:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(g == 12) != 0 {
		goto ae
	}
af:
	lw = m.G1
	if lw == 0 {
		goto ag
	}
ah:
	y = x
b:
	ly = m.G1
	if ly == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 44
	fi = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(s)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(s)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = fj
	c = ft
	an = fk
	U = fl
	V = fm
	aV = fn
	cB = fo
	cC = fp
	cD = fq
	aW = fr
	aX = fs
	goto B
a:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = r
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = q
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 44
	m.StepsLeft = b
	return 0
C:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	g = fA
	goto D
E:
	fC = m.G0
	cE = fC - 16
	m.G0 = cE
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cF)
	fD = *(*int32)(unsafe.Add(a, _consts[29]))
	ao = fD
	aY = cF
	i = cE
	goto F
G:
	cG = fE
	goto H
I:
	cH = aV
	cI = ao
	cJ = aY
	W = aW
	L = aX
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	a6 = cH
	d = cI
	a7 = cJ
al:
	fM = m.G1
	c0 = 0
	if base.B2i32(fM == c0)|base.B2i32(g == c0) != 0 {
		goto am
	}
	e = a7
an:
	fP = m.G1
	if fP == 0 {
		goto ao
	}
	a8 = a6
ap:
	fR = m.G1
	if fR == 0 {
		goto aq
	}
	X = a8
ar:
	fS = m.G1
	if X != 0 {
		goto as
	}
	c2 = 1
at:
	if c2 != 0 {
		goto au
	}
	bC = X
	bD = W
	bE = L
av:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
	bF = bD
ax:
	hW = m.G1
	if hW == 0 {
		goto ay
	}
az:
	dL = bC
	ac = bF
	ay = bE
aA:
	hX = m.G1
	if hX == 0 {
		goto aB
	}
	az = dL
aC:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 5) != 0 {
		goto aD
	}
	R = az
aE:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 6) != 0 {
		goto aF
	}
	d8 = R
aG:
	jf = m.G1
	if jf == 0 {
		goto aH
	}
aI:
	d9 = d8
	bW = ac
	ea = ay
aJ:
	jh = m.G1
	if jh == 0 {
		goto aK
	}
	bX = d9
	ed = d
	bY = bW
	bZ = ea
aL:
	ji = m.G1
	if ji == 0 {
		goto aM
	}
	aE = f
	ag = ed
aN:
	jj = m.G1
	if jj == 0 {
		goto aO
	}
	aF = aE
aP:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(g == 7) != 0 {
		goto aQ
	}
aR:
	b0 = aF
h:
	jn = m.G1
	if jn == 0 {
		goto aS
	}
	v = b0
	eg = bX
	eh = ag
	b1 = e
	S = bY
	T = bZ
	goto J
ak:
	cK = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N == cK {
		O = cK
		goto i
	}
	if N&1 != 0 {
		goto aT
	}
	aZ = 0
	cN = N + 20
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if fH&1 == aZ {
		goto aU
	}
	a0 = cN
aV:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 <= 0 {
		a5 = aZ
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	cP = 2
	cQ = cO + a1<<(uint(cP)%32)
	cR = 1
	cS = a1 - cR
	a2 = cS & c
	cT = *(*int32)(unsafe.Add(a, uint32(cQ+a2<<(uint(cP)%32))))
	if int32(uint32(cT)>>(uint(cR)%32)) != c {
		goto aW
	}
	cY = a2
aX:
	fJ = *(*int32)(unsafe.Add(a, uint32(cO+cY<<2)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = fJ
	a5 = 1
j:
	fK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a5 != 0 {
		goto aY
	}
	cZ = 0
aZ:
	O = cZ
i:
	fL = base.B2i32(V == 0)
	if V == 0 {
		y = O
		goto b
	}
	if O != 0 {
		y = O
		goto b
	}
	a6 = fL
	d = N
	a7 = O
	goto al
aT:
	cL = N & -2
	fG = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	if fG == c {
		goto a0
	}
	cM = 0
a1:
	O = cM
	goto i
a0:
	cM = cL
	goto a1
aU:
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	a0 = fI
	goto aV
aW:
	cU = a2
	a3 = 1
	cV = cT
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&1 == 0 {
		a5 = aZ
		goto j
	}
	cW = 1
	a4 = (cU + a3) & cS
	cX = *(*int32)(unsafe.Add(a, uint32(cQ+a4<<2)))
	if c != int32(uint32(cX)>>(uint(cW)%32)) {
		cU = a4
		a3 = a3 + cW
		cV = cX
		goto a2
	}
	cY = a4
	goto aX
aY:
	cZ = fK
	goto aZ
am:
	m.StepsLeft = b - 1
	fN = Fn9214(m, c, f, an)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = f
		k = c
		l = a6
		n = d
		o = a7
		p = W
		q = L
		r = 0
		goto a
	}
	e = fN
	goto an
ao:
	fQ = base.B2i32(e == 0)
	if e == 0 {
		y = e
		goto b
	}
	a8 = fQ
	goto ap
aq:
	if d != 0 {
		X = base.B2i32(d&1 == 0)
		goto ar
	}
	c1 = e | 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c1
	d9 = a8
	bW = c1
	ea = L
	goto aJ
as:
	c2 = fS
	goto at
au:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 1) != 0 {
		goto a3
	}
	F = W
a4:
	gB = m.G1
	if gB == 0 {
		goto a5
	}
	Y = X
	au = L
a6:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 2) != 0 {
		goto a7
	}
	G = au
a8:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(g == 3) != 0 {
		goto a9
	}
	bB = Y
ba:
	hS = m.G1
	if hS == 0 {
		dL = bB
		ac = F
		ay = G
		goto aA
	}
	bC = bB
	bD = F
	bE = G
	goto av
a3:
	c3 = 2
	ap = 0
	fU = m.G1
	if fU == c3 {
		goto bb
	}
	z = c3
	a9 = ap
	ba = ap
	bb = ap
bc:
	f3 = m.G1
	if f3 == 2 {
		goto bd
	}
	ar = ap
be:
	ga = m.G1
	c4 = 0
	if base.B2i32(ga == c4)|base.B2i32(ar == c4) != 0 {
		goto bf
	}
	D = bb
bg:
	gd = m.G1
	if gd == 0 {
		goto bh
	}
	bc = a9
	E = ba
bi:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(ar == 1) != 0 {
		goto bj
	}
	da = bc
bk:
	gj = m.G1
	if gj == 0 {
		goto bl
	}
	bd = da
bm:
	gk = m.G1
	if gk == 0 {
		goto bn
	}
	as = z
	dj = bd
	bf = E
bo:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(ar == 2) != 0 {
		goto bp
	}
	dl = as
bq:
	gp = m.G1
	if gp == 0 {
		goto br
	}
k:
	gq = m.G1
	if gq == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dn = 1
	gA = m.G1
	if gA == dn {
		j = f
		k = c
		l = X
		n = d
		o = e
		p = W
		q = L
		r = dn
		goto a
	}
	F = dm
	goto a4
bb:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	z = fZ
	a9 = f2
	ba = f0
	bb = f1
	goto bc
d:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bk
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 16
	dm = 0
	goto l
bd:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ar = f9
	goto be
bf:
	c5 = 0
	m.StepsLeft = b - 1
	gb = Fn5532(m, c5, 16, 19475360)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bg = z
		bh = a9
		bi = ba
		bj = bb
		bk = c5
		goto d
	}
	D = gb
	goto bg
bh:
	c6 = D + 20
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	c7 = ge & 1
	if c7 != 0 {
		goto bt
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = gf
bu:
	bc = c7
	E = c8
	goto bi
bt:
	c8 = c6
	goto bu
bj:
	m.StepsLeft = b - 1
	gh = Fn8232(m, D)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gi = m.G1
	if gi == c9 {
		bg = z
		bh = bc
		bi = E
		bj = D
		bk = c9
		goto d
	}
	da = gh
	goto bk
bl:
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(E))) = fc
	bd = base.B2i32(z <= 0)
	goto bm
bn:
	if bd != 0 {
		goto k
	}
	be = 2
	db = 3
	dc = int32(uint32(z) >> (uint(db) % 32))
	dd = dc | int32(uint32(int32(uint32(z)>>(uint(be)%32))|z|dc)>>(uint(be)%32))
	de = 4
	df = dd | int32(uint32(dd)>>(uint(de)%32))
	dg = df | int32(uint32(df)>>8)
	dh = int32(uint32(dg) >> 16)
	di = (dg|dh)<<(uint(be)%32) + de
	*(*int32)(unsafe.Add(a, uint32(E))) = di
	as = di << (uint(db) % 32)
	dj = dh
	bf = E + 12
	goto bo
bp:
	dk = 1
	m.StepsLeft = b - 1
	gm = Fn5534(m, dk, as)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == dk {
		bg = as
		bh = dj
		bi = bf
		bj = D
		bk = 2
		goto d
	}
	dl = gm
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(bf))) = dl
	goto k
bs:
	dm = D
	goto l
a5:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	do = d & -2
	gC = *(*int32)(unsafe.Add(a, uint32(do+4)))
	Y = do
	au = gC
	goto a6
a7:
	bl = 0
	gE = m.G1
	if gE == 2 {
		goto bv
	}
	t = au
	dp = bl
	dq = bl
bw:
	gM = m.G1
	if gM == 2 {
		goto bx
	}
	dr = bl
by:
	gT = m.G1
	if gT == 0 {
		goto bz
	}
	bn = dp
	P = dq
bA:
	gV = m.G1
	if gV == 0 {
		goto bB
	}
	bo = bn
bC:
	gX = m.G1
	if gX == 0 {
		goto bD
	}
	bs = bo
bE:
	g4 = m.G1
	dz = 0
	if base.B2i32(g4 == dz)|base.B2i32(dr == dz) != 0 {
		goto bF
	}
	bt = t
bG:
	g7 = m.G1
	if g7 == 0 {
		bu = bt
		goto m
	}
	Z = bt
e:
	g8 = m.G1
	if g8 != 0 {
		goto bH
	}
	dA = Z<<4 | 15
bI:
	bu = dA
m:
	g9 = m.G1
	if g9 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hj = m.G1
	if hj == 1 {
		j = f
		k = c
		l = Y
		n = d
		o = e
		p = F
		q = au
		r = 2
		goto a
	}
	G = dB
	goto a8
bv:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	gK = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	t = gJ
	dp = gL
	dq = gK
	goto bw
bK:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = t
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = P
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	dB = 0
	goto n
bx:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	dr = gS
	goto by
bz:
	gU = m.G0
	ds = gU - 16
	m.G0 = ds
	bn = base.B2i32(uint32(t) < 175)
	P = ds
	goto bA
bB:
	if bn != 0 {
		bu = t
		goto m
	}
	gW = *(*int32)(unsafe.Add(a, _consts[42]))
	bo = base.B2i32(uint32(gW) <= uint32(t))
	goto bC
bD:
	if bo != 0 {
		Z = t
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bp
	dt = bp + 20
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	if gY&1 == 0 {
		goto bL
	}
	bq = dt
bM:
	du = 0
	dv = int32(uint32(t) >> 9)
	g0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(g0) <= uint32(dv) {
		av = du
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = *(*int32)(unsafe.Add(a, uint32(g1+dv<<2)))
	if br == 0 {
		av = du
		goto o
	}
	dw = br + 20
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(br+16))))
	if g2&1 != 0 {
		goto bN
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = g3
bO:
	av = dx + t&511<<3 + 8
o:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = P + 12
	if av == 0 {
		Z = t
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if dy == 0 {
		Z = t
		goto e
	}
	bs = dy
	goto bE
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	bq = gZ
	goto bM
bN:
	dx = dw
	goto bO
bF:
	m.StepsLeft = b - 1
	g5 = Fn9850(m, bs)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto bK
	}
	bt = g5
	goto bG
bH:
	dA = Z
	goto bI
bJ:
	m.G0 = P + 16
	dB = bu
	goto n
a9:
	bw = 0
	hl = m.G1
	if hl == 2 {
		goto bP
	}
	aa = F
	bx = Y
	dC = bw
	dD = bw
bQ:
	hu = m.G1
	if hu == 2 {
		goto bR
	}
	dE = bw
bS:
	hB = m.G1
	if hB == 0 {
		goto bT
	}
	bz = aa
	bA = dC
	ab = dD
bU:
	hF = m.G1
	dJ = 0
	if base.B2i32(hF == dJ)|base.B2i32(dE == dJ) != 0 {
		goto bV
	}
bW:
	hH = m.G1
	if hH == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hR = m.G1
	if hR == 1 {
		j = f
		k = c
		l = Y
		n = d
		o = e
		p = F
		q = G
		r = 3
		goto a
	}
	bB = dK
	goto ba
bP:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 16
	hp = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(aw)))
	hr = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aa = hq
	bx = hr
	dC = ht
	dD = hs
	goto bQ
bY:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bA
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 16
	dK = 0
	goto p
bR:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	dE = hA
	goto bS
bT:
	hC = m.G0
	dF = 16
	by = hC - dF
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = aa
	dG = aa + 20
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dF))))
	if hD&1 == 0 {
		goto bZ
	}
	dH = dG
b0:
	if 174 < uint32(G) {
		goto b1
	}
	dI = G
b2:
	bz = dI
	bA = dH
	ab = by
	goto bU
bZ:
	hE = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = hE
	goto b0
b1:
	dI = int32(uint32(G) >> 4)
	goto b2
bV:
	m.StepsLeft = b - 1
	Fn9904(m, bA, bz, bx)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto bY
	}
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	m.G0 = ab + 16
	dK = 1
	goto p
aw:
	m.StepsLeft = b - 1
	hU = Fn9913(m, d)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = f
		k = c
		l = bC
		n = d
		o = e
		p = bD
		q = bE
		r = 4
		goto a
	}
	bF = hU
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bF
	goto az
aB:
	hY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	az = hY
	goto aC
aD:
	bG = 0
	h0 = m.G1
	if h0 == 2 {
		goto b3
	}
	u = az
	dM = bG
	dN = bG
b4:
	h8 = m.G1
	if h8 == 2 {
		goto b5
	}
	dO = bG
b6:
	ig = m.G1
	if ig == 0 {
		goto b7
	}
	bI = dM
	Q = dN
b8:
	ii = m.G1
	if ii == 0 {
		goto b9
	}
	bJ = bI
ca:
	ik = m.G1
	if ik == 0 {
		goto cb
	}
	bN = bJ
cc:
	ir = m.G1
	dW = 0
	if base.B2i32(ir == dW)|base.B2i32(dO == dW) != 0 {
		goto cd
	}
	bO = u
ce:
	iu = m.G1
	if iu == 0 {
		bP = bO
		goto q
	}
	ad = bO
f:
	iv = m.G1
	if iv != 0 {
		goto cf
	}
	dX = ad<<4 | 15
cg:
	bP = dX
q:
	iw = m.G1
	if iw == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iG = m.G1
	if iG == 1 {
		j = f
		k = c
		l = az
		n = d
		o = e
		p = ac
		q = ay
		r = 5
		goto a
	}
	R = dY
	goto aE
b3:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	u = h5
	dM = h7
	dN = h6
	goto b4
ci:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = Q
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	dY = 0
	goto r
b5:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	dO = ie
	goto b6
b7:
	ih = m.G0
	dP = ih - 16
	m.G0 = dP
	bI = base.B2i32(uint32(u) < 175)
	Q = dP
	goto b8
b9:
	if bI != 0 {
		bP = u
		goto q
	}
	ij = *(*int32)(unsafe.Add(a, _consts[42]))
	bJ = base.B2i32(uint32(ij) <= uint32(u))
	goto ca
cb:
	if bJ != 0 {
		ad = u
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bK
	dQ = bK + 20
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	if il&1 == 0 {
		goto cj
	}
	bL = dQ
ck:
	dR = 0
	dS = int32(uint32(u) >> 9)
	in = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(in) <= uint32(dS) {
		aA = dR
		goto s
	}
	io = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(io+dS<<2)))
	if bM == 0 {
		aA = dR
		goto s
	}
	dT = bM + 20
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if ip&1 != 0 {
		goto cl
	}
	iq = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = iq
cm:
	aA = dU + u&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 12
	if aA == 0 {
		ad = u
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dV == 0 {
		ad = u
		goto f
	}
	bN = dV
	goto cc
cj:
	im = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bL = im
	goto ck
cl:
	dU = dT
	goto cm
cd:
	m.StepsLeft = b - 1
	is = Fn9850(m, bN)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto ci
	}
	bO = is
	goto ce
cf:
	dX = ad
	goto cg
ch:
	m.G0 = Q + 16
	dY = bP
	goto r
aF:
	bR = 0
	iI = m.G1
	if iI == 2 {
		goto cn
	}
	ae = ac
	bS = e
	dZ = bR
	d0 = bR
co:
	iR = m.G1
	if iR == 2 {
		goto cp
	}
	d1 = bR
cq:
	iY = m.G1
	if iY == 0 {
		goto cr
	}
	bU = ae
	bV = dZ
	af = d0
cs:
	i2 = m.G1
	d6 = 0
	if base.B2i32(i2 == d6)|base.B2i32(d1 == d6) != 0 {
		goto ct
	}
cu:
	i4 = m.G1
	if i4 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	je = m.G1
	if je == 1 {
		j = f
		k = c
		l = R
		n = d
		o = e
		p = ac
		q = ay
		r = 6
		goto a
	}
	d8 = d7
	goto aG
cn:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	iO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ae = iN
	bS = iO
	dZ = iQ
	d0 = iP
	goto co
cw:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bV
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 16
	d7 = 0
	goto t
cp:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	d1 = iX
	goto cq
cr:
	iZ = m.G0
	d2 = 16
	bT = iZ - d2
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = ae
	d3 = ae + 20
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d2))))
	if i0&1 == 0 {
		goto cx
	}
	d4 = d3
cy:
	if 174 < uint32(R) {
		goto cz
	}
	d5 = R
cA:
	bU = d5
	bV = d4
	af = bT
	goto cs
cx:
	i1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = i1
	goto cy
cz:
	d5 = int32(uint32(R) >> 4)
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn9904(m, bV, bU, bS)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto cw
	}
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 12
	m.G0 = af + 16
	d7 = 1
	goto t
aH:
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jg)
	goto aI
aK:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = base.B2i32(d == H)
	if d == H {
		goto cB
	}
	aD = H
cC:
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	ec = base.B2i32(H != d)
	if H != d {
		cH = H
		cI = ec
		cJ = e
		W = aD
		L = eb
		goto aj
	}
	bX = H
	ed = ec
	bY = aD
	bZ = eb
	goto aL
cB:
	aD = bW
	goto cC
aM:
	ee = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = base.B2i32(ee == 0)
	ag = ee
	goto aN
aO:
	if aE != 0 {
		b0 = aE
		goto h
	}
	ef = ag & 3
	if ef != 0 {
		b0 = ef
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, _consts[68]))
	aF = jk
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5526(m, aF, ag)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		j = aF
		k = c
		l = bX
		n = ag
		o = e
		p = bY
		q = bZ
		r = 7
		goto a
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	y = e
	goto b
K:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	jp = base.B2i32(I == 0)
	if I == 0 {
		b9 = jp
		ah = b1
		goto u
	}
	if I&1 != 0 {
		goto cD
	}
	b2 = 0
	el = I + 20
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if jr&1 == b2 {
		goto cE
	}
	b3 = el
cF:
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 <= 0 {
		b8 = b2
		goto v
	}
	em = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	en = 2
	eo = em + b4<<(uint(en)%32)
	ep = 1
	eq = b4 - ep
	b5 = eq & c
	er = *(*int32)(unsafe.Add(a, uint32(eo+b5<<(uint(en)%32))))
	if int32(uint32(er)>>(uint(ep)%32)) != c {
		goto cG
	}
	ew = b5
cH:
	jt = *(*int32)(unsafe.Add(a, uint32(em+ew<<2)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = jt
	b8 = 1
v:
	ex = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if b8 != 0 {
		goto cI
	}
	ey = 0
cJ:
	b9 = ex
	ah = ey
u:
	if V == 0 {
		y = ah
		goto b
	}
	if ah != 0 {
		y = ah
		goto b
	}
	ez = 0
	ju = *(*int32)(unsafe.Add(a, _consts[69]))
	if 524286 < uint32(ju) {
		y = ez
		goto b
	}
	ai = b9
	A = I
	ca = ez
	goto L
cD:
	ei = I & -2
	ej = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	jq = base.B2i32(ej == c)
	if ej == c {
		goto cK
	}
	ek = 0
cL:
	b9 = jq
	ah = ek
	goto u
cK:
	ek = ei
	goto cL
cE:
	js = *(*int32)(unsafe.Add(a, uint32(el)))
	b3 = js
	goto cF
cG:
	es = b5
	b6 = 1
	et = er
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et&1 == 0 {
		b8 = b2
		goto v
	}
	eu = 1
	b7 = (es + b6) & eq
	ev = *(*int32)(unsafe.Add(a, uint32(eo+b7<<2)))
	if c != int32(uint32(ev)>>(uint(eu)%32)) {
		es = b7
		b6 = b6 + eu
		et = ev
		goto cM
	}
	ew = b7
	goto cH
cI:
	ey = ex
	goto cJ
M:
	m.StepsLeft = b - 1
	jw = Fn9214(m, c, v, an)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		j = v
		k = c
		l = ai
		n = A
		o = ca
		p = S
		q = T
		r = 8
		goto a
	}
	x = jw
	goto N
O:
	if A != 0 {
		aj = base.B2i32(A&1 == 0)
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x | 1
	y = x
	goto b
Q:
	eA = jz
	goto R
S:
	eB = 2
	aG = 0
	jB = m.G1
	if jB == eB {
		goto cN
	}
	B = eB
	cb = aG
	cc = aG
	cd = aG
cO:
	jK = m.G1
	if jK == 2 {
		goto cP
	}
	aI = aG
cQ:
	jR = m.G1
	eC = 0
	if base.B2i32(jR == eC)|base.B2i32(aI == eC) != 0 {
		goto cR
	}
	J = cd
cS:
	jU = m.G1
	if jU == 0 {
		goto cT
	}
	ce = cb
	K = cc
cU:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(aI == 1) != 0 {
		goto cV
	}
	eI = ce
cW:
	j0 = m.G1
	if j0 == 0 {
		goto cX
	}
	cf = eI
cY:
	j1 = m.G1
	if j1 == 0 {
		goto cZ
	}
	aJ = B
	eR = cf
	ch = K
c0:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(aI == 2) != 0 {
		goto c1
	}
	eT = aJ
c2:
	j5 = m.G1
	if j5 == 0 {
		goto c3
	}
w:
	j6 = m.G1
	if j6 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kg = m.G1
	if kg == 1 {
		j = v
		k = aj
		l = ai
		n = A
		o = x
		p = S
		q = T
		r = 9
		goto a
	}
	h = eU
	goto T
cN:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 16
	jF = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(aH)))
	jH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	B = jG
	cb = jJ
	cc = jH
	cd = jI
	goto cO
g:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = cm
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cl
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 16
	eU = 0
	goto x
cP:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	aI = jQ
	goto cQ
cR:
	eD = 0
	m.StepsLeft = b - 1
	jS = Fn5532(m, eD, 16, 19475360)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		ci = B
		cj = cb
		ck = cc
		cl = cd
		cm = eD
		goto g
	}
	J = jS
	goto cS
cT:
	eE = J + 20
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	eF = jV & 1
	if eF != 0 {
		goto c5
	}
	jW = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = jW
c6:
	ce = eF
	K = eG
	goto cU
c5:
	eG = eE
	goto c6
cV:
	m.StepsLeft = b - 1
	jY = Fn8232(m, J)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jZ = m.G1
	if jZ == eH {
		ci = B
		cj = ce
		ck = K
		cl = J
		cm = eH
		goto g
	}
	eI = jY
	goto cW
cX:
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = fd
	*(*int64)(unsafe.Add(a, uint32(K))) = fd
	cf = base.B2i32(B <= 0)
	goto cY
cZ:
	if cf != 0 {
		goto w
	}
	cg = 2
	eJ = 3
	eK = int32(uint32(B) >> (uint(eJ) % 32))
	eL = eK | int32(uint32(int32(uint32(B)>>(uint(cg)%32))|B|eK)>>(uint(cg)%32))
	eM = 4
	eN = eL | int32(uint32(eL)>>(uint(eM)%32))
	eO = eN | int32(uint32(eN)>>8)
	eP = int32(uint32(eO) >> 16)
	eQ = (eO|eP)<<(uint(cg)%32) + eM
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	aJ = eQ << (uint(eJ) % 32)
	eR = eP
	ch = K + 12
	goto c0
c1:
	eS = 1
	m.StepsLeft = b - 1
	j3 = Fn5534(m, eS, aJ)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == eS {
		ci = aJ
		cj = eR
		ck = ch
		cl = J
		cm = 2
		goto g
	}
	eT = j3
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(ch))) = eT
	goto w
c4:
	eU = J
	goto x
U:
	eV = A & -2
	ki = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	aL = ki
	aM = eV
	goto V
W:
	cn = 0
	kk = m.G1
	if kk == 2 {
		goto c7
	}
	co = aL
	cp = aM
	eW = cn
	eX = cn
c8:
	kt = m.G1
	if kt == 2 {
		goto c9
	}
	eY = cn
da:
	kA = m.G1
	if kA == 0 {
		goto db
	}
	cr = eW
	ak = eX
dc:
	kE = m.G1
	e2 = 0
	if base.B2i32(kE == e2)|base.B2i32(eY == e2) != 0 {
		goto dd
	}
de:
	kG = m.G1
	if kG == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kQ = m.G1
	if kQ == 1 {
		j = v
		k = aL
		l = h
		n = aM
		o = x
		p = S
		q = T
		r = 10
		goto a
	}
	e4 = e3
	goto X
c7:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 16
	ko = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	co = kp
	cp = kq
	eW = ks
	eX = kr
	goto c8
dg:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = co
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cr
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 16
	e3 = 0
	goto y
c9:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	eY = kz
	goto da
db:
	kB = m.G0
	eZ = 16
	cq = kB - eZ
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = h
	e0 = h + 20
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(h+eZ))))
	if kC&1 != 0 {
		goto dh
	}
	kD = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = kD
di:
	cr = e1
	ak = cq
	goto dc
dh:
	e1 = e0
	goto di
dd:
	m.StepsLeft = b - 1
	Fn9904(m, cr, co, cp)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto dg
	}
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	m.G0 = ak + 16
	e3 = 1
	goto y
Y:
	cs = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	kS = base.B2i32(h == 0)
	if h == 0 {
		aQ = kS
		aR = h
		aS = cs
		goto c
	}
	ct = h & 3
	if ct != 0 {
		aQ = ct
		aR = h
		aS = cs
		goto c
	}
	cu = ct
	aP = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5526(m, aP, h)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		j = v
		k = cu
		l = h
		n = aP
		o = x
		p = S
		q = T
		r = 11
		goto a
	}
	goto ab
ac:
	kW = *(*int32)(unsafe.Add(a, uint32(x+4)))
	kX = *(*int32)(unsafe.Add(a, uint32(v)))
	al = kX
	cv = kW
	goto ad
ae:
	cw = 0
	kZ = m.G1
	if kZ == 2 {
		goto dj
	}
	cx = cv
	cy = x
	e5 = cw
	e6 = cw
dk:
	k8 = m.G1
	if k8 == 2 {
		goto dl
	}
	e7 = cw
dm:
	lf = m.G1
	if lf == 0 {
		goto dn
	}
	cA = e5
	am = e6
do:
	lj = m.G1
	fb = 0
	if base.B2i32(lj == fb)|base.B2i32(e7 == fb) != 0 {
		goto dp
	}
dq:
	ll = m.G1
	if ll == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lv = m.G1
	if lv == 1 {
		j = al
		k = cv
		l = aR
		n = aS
		o = x
		p = S
		q = T
		r = 12
		goto a
	}
	goto af
dj:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 16
	k3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	cx = k4
	cy = k5
	e5 = k7
	e6 = k6
	goto dk
ds:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cA
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 16
	goto z
dl:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	e7 = le
	goto dm
dn:
	lg = m.G0
	e8 = 16
	cz = lg - e8
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = al
	e9 = al + 20
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(al+e8))))
	if lh&1 != 0 {
		goto dt
	}
	li = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = li
du:
	cA = fa
	am = cz
	goto do
dt:
	fa = e9
	goto du
dp:
	m.StepsLeft = b - 1
	Fn9904(m, cA, cx, cy)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto ds
	}
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = am + 12
	m.G0 = am + 16
	goto z
ag:
	lx = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(lx)
	goto ah
ai:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cC, cD, cE, cF, cG, e, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, x, R, S, aT, bu, aU, X, bv, aV int32
	var Y, Z, aa, ab, ac, ad, ae, cX, cY, cZ, c0, c1, c2, c3, r, c4 int32
	var bw, bx, k, aW, c5, by, c6, c7, af, c8, aX, bz, c9, da, aY, bA int32
	var db, dc, au, ag, ah, dd, de, bB, df, l, dg, dh, di, av, dj, dk int32
	var dl, aZ, dm, bC, a0, bD, bE, n, a1, a2, a3, f, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, dn, bF, bG, bH, bI, bJ, bK, s, t, u, j int32
	var bL, bM, bN, bO, bP, o, v, bQ, do, p, ai, aj, T, aw, ak, dp int32
	var dq, y, z, ax, bR, dr, bS, bT, ds, al, ay, d, c, i, dt, bU int32
	var du, bV, az, aA, dv, dw, am, dx, dy, dz, bW, dA, bd, be, dB, bX int32
	var bY, an, dC, bZ, aB, dD, ao, dE, dF, dG, dH, dI, aC, dJ, dK, dL int32
	var dM, aD, b0, b1, b2, dN, dO, dP, dQ, dR, dS, dT, b3, dU, dV, bf int32
	var b4, b5, b6, b7, b8, dW, aE, dX, b9, aF, ca, aG, dY, cb, dZ, cc int32
	var cd, ce, cf, cg, d0, bg, bh, d1, ch, bi, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, aH, ea, eb, ec, ed, ee, ci, cj, w, ef, ck, eg, eh, bj int32
	var ei, cl, ej, cm, aI, U, ek, bk, cn, el, bl, em, ap, bm, en, aq int32
	var eo, bn, co, bo, cp, ep, aJ, eq, bp, er, es, aK, aL, et, eu, ev int32
	var ew, ex, aM, ey, ez, cq, eA, V, aN, aO, eB, eC, cr, eD, eE, eF int32
	var aP, eG, eH, eI, bq, eJ, br, eK, cs, aQ, aR, eL, ct, eM, eN, eO int32
	var ar, W, as, at, q, eP, cu, cv, cw, bs, eQ, bt, cx, cy, cz, cA int32
	var cB, aS, eR, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, eS, eT, eU, eV, eW, eX, g, eY, eZ, e0 int32
	var e1 int64
	h = 0
	cC = m.G1
	if cC == 2 {
		goto q
	}
	x = l0
	R = l1
	S = l2
	aT = h
	bu = h
	aU = h
	X = h
	bv = h
	aV = h
	Y = h
	Z = h
	aa = h
	ab = h
	ac = h
	ad = h
	ae = h
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	r = h
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	k = bu
	aW = bv
v:
	c5 = m.G1
	by = 0
	if base.B2i32(c5 == by)|base.B2i32(r == by) != 0 {
		goto w
	}
	af = aV
x:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	au = aT
	ag = aU
	ah = aW
z:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	l = af
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	av = R
D:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	aZ = av
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	bE = aZ
	n = Y
H:
	a1 = x
	a2 = bE
	a3 = S
	f = au
	a4 = ag
	a5 = X
	a6 = ah
	a7 = Z
	a8 = aa
	a9 = ab
	ba = ac
	bb = ad
	bc = ae
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto I
	}
	bI = a2
	bJ = a7
	bK = a8
	s = ba
	t = bb
	u = bc
J:
	j = a1
	bL = bI
	bM = a3
	bN = a4
	bO = a5
	bP = a6
	o = bJ
	v = bK
	bQ = a9
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	if do != 0 {
		goto L
	}
	p = o << 3
M:
	ai = bL
	aj = bM
	T = bN
	aw = bO
	ak = bP
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto N
	}
	al = ai
	ay = aj
	d = T
	c = aw
	i = ak
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
	az = al
	aA = ay
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	am = az
S:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
U:
	dz = m.G1
	if dz == 0 {
		aI = am
		U = aA
		goto e
	}
	bW = am
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	bY = bW
	an = aA
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	aB = bY
Z:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(r == 4) != 0 {
		goto aa
	}
ab:
	ee = m.G1
	if ee == 0 {
		goto ac
	}
	cm = aB
ad:
	aI = cm
	U = an
e:
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	ap = aI
	bm = U
af:
	en = m.G1
	if en == 0 {
		goto ag
	}
ah:
	eD = m.G1
	if eD == 0 {
		goto ai
	}
	aP = bm
aj:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(r == 5) != 0 {
		goto ak
	}
	bq = aP
al:
	eJ = m.G1
	if eJ == 0 {
		goto am
	}
	aQ = j
	aR = ap
an:
	eL = m.G1
	if aQ != 0 {
		goto ao
	}
	ct = 1
ap:
	if ct != 0 {
		goto aq
	}
ar:
	eO = m.G1
	if eO == 0 {
		goto as
	}
	ar = aQ
	W = aR
	as = d
	at = c
	q = i
d:
	eP = m.G1
	if eP == 0 {
		goto at
	}
	aS = l
f:
	eR = m.G1
	if eR == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + -64
	cG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = cH
	R = cW
	S = cI
	aT = cJ
	bu = cK
	aU = cL
	X = cM
	bv = cN
	aV = cO
	Y = cP
	Z = cQ
	aa = cR
	ab = cS
	ac = cT
	ad = cU
	ae = cV
	goto r
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = Q
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = P
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - -64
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
	r = c3
	goto t
u:
	bw = m.G0
	bx = bw - 16
	m.G0 = bx
	k = bx
	aW = bw
	goto v
w:
	m.StepsLeft = b - 1
	c6 = Fn9365(m, x, R)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		A = x
		B = R
		C = S
		D = aT
		E = aU
		F = X
		G = aW
		H = aV
		I = Y
		J = Z
		K = aa
		L = ab
		N = ac
		O = ad
		P = ae
		Q = 0
		goto a
	}
	af = c6
	goto x
y:
	if af != 0 {
		aS = af
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aX
	bz = aX + 20
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if c9&1 == 0 {
		goto av
	}
	aY = bz
aw:
	bA = aY + 12
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+8)))
	au = aY
	ag = bA
	ah = dc
	goto z
av:
	da = *(*int32)(unsafe.Add(a, uint32(bz)))
	aY = da
	goto aw
A:
	m.StepsLeft = b - 1
	de = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, R, S)
	a = m.M
	b = m.StepsLeft
	bB = 1
	df = m.G1
	if df == bB {
		A = x
		B = R
		C = S
		D = au
		E = ag
		F = X
		G = ah
		H = af
		I = Y
		J = Z
		K = aa
		L = ab
		N = ac
		O = ad
		P = ae
		Q = bB
		goto a
	}
	l = de
	goto B
C:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	av = di
	goto D
E:
	m.StepsLeft = b - 1
	dk = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		A = x
		B = av
		C = S
		D = au
		E = ag
		F = X
		G = ah
		H = l
		I = Y
		J = Z
		K = aa
		L = ab
		N = ac
		O = ad
		P = ae
		Q = 2
		goto a
	}
	aZ = dk
	goto F
G:
	bC = 2147483647
	a0 = aZ & bC
	if a0 != 0 {
		goto ax
	}
	bD = bC
ay:
	bE = a0
	n = bD
	goto H
ax:
	bD = a0
	goto ay
I:
	bF = f + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = bG - 1
	bI = bG
	bJ = bH & n
	bK = 0
	s = f + 16
	t = bF
	u = bH
	goto J
L:
	p = bQ
	goto M
N:
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	y = p + dq
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto az
	}
	dr = base.B2i32(n == z&2147483647)
	if n == z&2147483647 {
		bS = z
		goto h
	}
	ar = j
	W = y
	as = T
	at = dr
	q = z
	goto d
h:
	bT = y + 4
	ds = *(*int32)(unsafe.Add(a, uint32(bT)))
	al = y
	ay = z
	d = bT
	c = ds
	i = bS
	goto O
az:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax != 0 {
		goto aA
	}
	bR = n
aB:
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if ax != 0 {
		ai = y
		aj = z
		T = ax
		ak = n
		goto c
	}
	bS = n
	goto h
aA:
	bR = ax
	goto aB
P:
	switch c {
	case 0:
	case 1:
		ar = j
		W = al
		as = d
		at = c
		q = i
		goto d
	case 2:
		bY = al
		an = ay
		goto X
	default:
		ap = al
		bm = ay
		goto af
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	bV = du * 3
	az = base.B2i32(uint32(bU<<2) < uint32(bV))
	aA = bV
	goto Q
R:
	if az != 0 {
		bW = az
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = dw
	goto S
T:
	m.StepsLeft = b - 1
	Fn9367(m, am, j)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		A = j
		B = am
		C = aA
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 3
		goto a
	}
	goto U
W:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd != 0 {
		goto aC
	}
	be = l
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if bd == 0 {
		goto aE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = dB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	ai = bX
	aj = be
	T = d
	aw = c
	ak = i
	goto c
aC:
	be = bd
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	aS = l
	goto f
Y:
	bZ = *(*int32)(unsafe.Add(a, _consts[29]))
	if bZ != 0 {
		aI = bZ
		U = an
		goto e
	}
	aB = k + 8
	goto Z
aa:
	ao = 0
	dE = m.G1
	if dE == 2 {
		goto aF
	}
	aD = aB
	b0 = ao
	b1 = ao
	b2 = ao
aG:
	dN = m.G1
	if dN == 2 {
		goto aH
	}
	b3 = ao
aI:
	dU = m.G1
	if dU == 0 {
		goto aJ
	}
	b9 = ao
	aF = b0
	ca = b1
	aG = b2
aK:
	dY = m.G1
	if dY == 0 {
		goto aL
	}
	bh = ca
aM:
	d1 = m.G1
	ch = 0
	if base.B2i32(d1 == ch)|base.B2i32(b3 == ch) != 0 {
		goto aN
	}
i:
	d3 = m.G1
	if d3 == 0 {
		goto aO
	}
j:
	ed = m.G1
	if ed == 1 {
		A = j
		B = aB
		C = an
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 4
		goto a
	}
	goto ab
aF:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	dK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = dJ
	b0 = dM
	b1 = dK
	b2 = dL
	goto aG
aP:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bi
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	goto j
aH:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = dT
	goto aI
aJ:
	dV = m.G0
	bf = dV - 16
	m.G0 = bf
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	b5 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b5 != 0 {
		aE = b5
		goto k
	}
	m.StepsLeft = b - 1
	b6 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = b6
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	if b8 == b7 {
		aE = b7
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aE = dW
k:
	dX = *(*int32)(unsafe.Add(a, uint32(b4+44)))
	b9 = base.B2i32(aE != dX)
	aF = bf
	ca = aE
	aG = b4
	goto aK
aL:
	if b9 == 0 {
		goto aQ
	}
	cd = *(*int32)(unsafe.Add(a, _consts[29]))
	if cd != 0 {
		bg = cd
		goto l
	}
	m.StepsLeft = b - 1
	ce = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if cg == cf {
		bg = cf
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	bg = d0
l:
	bh = bg
	goto aM
aQ:
	cb = aG + 48
	dZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	*(*int32)(unsafe.Add(a, uint32(aD))) = cc
	goto i
aN:
	bi = 0
	m.StepsLeft = b - 1
	Fn11339(m, bh, aG, bi, bi, aD)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aP
	}
	goto i
aO:
	m.G0 = aF + 16
	goto j
ac:
	ci = *(*int32)(unsafe.Add(a, _consts[29]))
	if ci != 0 {
		aI = ci
		U = an
		goto e
	}
	cj = k + 8
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	ef = *(*int32)(unsafe.Add(a, uint32(w+184)))
	ck = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if ef != ck {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(w+188)))
	eh = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if eg != eh {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9966(m, w, ck)
	a = m.M
	b = m.StepsLeft
m:
	bj = w + 48
	ei = *(*int32)(unsafe.Add(a, uint32(bj)))
	cl = ei - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cl
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl
	ej = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ej == 0 {
		goto aR
	}
aS:
	cm = cj
	goto ad
aR:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, w+40)
	a = m.M
	b = m.StepsLeft
	goto aS
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bk
	cn = bk + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bk+16))))
	bl = el & 1
	if bl != 0 {
		a1 = j
		a2 = bl
		a3 = U
		f = cn
		a4 = d
		a5 = c
		a6 = i
		a7 = o
		a8 = v
		a9 = p
		ba = s
		bb = t
		bc = u
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(cn)))
	a1 = j
	a2 = bl
	a3 = U
	f = em
	a4 = d
	a5 = c
	a6 = i
	a7 = o
	a8 = v
	a9 = p
	ba = s
	bb = t
	bc = u
	goto g
ag:
	if c&3 != 0 {
		goto n
	}
	aq = 0
	eo = m.G0
	bn = eo - 16
	m.G0 = bn
	if c == aq {
		V = aq
		goto b
	}
	if c&3 != 0 {
		V = aq
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[29]))
	if co == 0 {
		goto aT
	}
	aJ = co
aU:
	if aJ != 0 {
		goto aV
	}
aW:
	bp = aJ
o:
	m.StepsLeft = b - 1
	er = Fn5502(m, bp)
	a = m.M
	b = m.StepsLeft
	aK = er
aX:
	aL = 0
	et = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if et == aL {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+36)))
	if ev == aK {
		goto p
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if ew&128 == 0 {
		V = aL
		goto b
	}
p:
	ex = *(*int32)(unsafe.Add(a, uint32(aK+1340)))
	if ex == 0 {
		V = aL
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aM+28))))
	if ey&1 == 0 {
		V = aL
		goto b
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(aM+8)))
	ez = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	cq = base.I32_wrap_i64(int64(uint64(e1*base.I64_extend_i32_u(c-ez)) >> 48))
	eA = *(*int32)(unsafe.Add(a, uint32(aM+int32(uint32(cq)>>3)&8188+316)))
	V = int32(uint32(eA^-1)>>(uint(cq)%32)) & 1
b:
	m.G0 = bn + 16
	if V == 0 {
		goto n
	}
	if bm < 0 {
		ar = j
		W = ap
		as = d
		at = c
		q = i
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == aN {
		goto aY
	}
	aO = aN
aZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	eB = base.B2i32(aN != c)
	if aN != c {
		ai = eB
		aj = aO
		T = d
		aw = c
		ak = i
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = eC - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	ai = cr
	aj = aO
	T = d
	aw = c
	ak = i
	goto c
n:
	goto ah
a0:
	es = *(*int32)(unsafe.Add(a, uint32(aJ+328)))
	aK = es
	goto aX
aT:
	m.StepsLeft = b - 1
	bo = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bo
	if bo == 0 {
		bp = aq
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if cp == 0 {
		bp = aq
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	aJ = ep
	goto aU
aV:
	eq = *(*int32)(unsafe.Add(a, _consts[39]))
	if eq == 0 {
		goto a0
	}
	goto aW
aY:
	aO = 0
	goto aZ
ai:
	eE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	aP = eF
	goto aj
ak:
	m.StepsLeft = b - 1
	eH = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, c)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		A = j
		B = ap
		C = aP
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 5
		goto a
	}
	bq = eH
	goto al
am:
	if bq == 0 {
		ar = j
		W = ap
		as = d
		at = c
		q = i
		goto d
	}
	br = 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + br
	eK = *(*int32)(unsafe.Add(a, uint32(f+br)))
	cs = *(*int32)(unsafe.Add(a, uint32(eK+br)))
	aQ = base.B2i32(cs == 0)
	aR = cs
	goto an
ao:
	ct = eL
	goto ap
aq:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(r == 6) != 0 {
		goto a1
	}
a2:
	goto ar
a1:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		A = aQ
		B = aR
		C = bq
		D = f
		E = d
		F = c
		G = i
		H = l
		I = n
		J = o
		K = v
		L = p
		N = s
		O = t
		P = u
		Q = 6
		goto a
	}
	goto a2
as:
	aS = c
	goto f
at:
	cu = 0
	cv = base.B2i32(q < cu)
	if cv == cu {
		goto a3
	}
	cx = cv
	cy = at
	cz = q
a4:
	cA = v + 1
	cB = cA + o
	j = ar
	bL = cB
	bM = cx
	bN = as
	bO = cy
	bP = cz
	o = u & cB
	v = cA
	bQ = p
	goto K
a3:
	cw = q | -2147483648
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	eQ = base.B2i32(q == bs)
	if q == bs {
		goto a5
	}
	bt = bs
a6:
	*(*int32)(unsafe.Add(a, uint32(W))) = bt
	cx = bt
	cy = cw
	cz = eQ
	goto a4
a5:
	bt = cw
	goto a6
au:
	m.G0 = k + 16
	m.StepsLeft = b
	return aS
}
func Fn9393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, b9, ca, cb, cc, cd, i, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, c, d, a5, a6, a7, aD, aE, aF, g, h, co, cp, cq, cr, cs int32
	var ct, cu, r, cv, a8, aG, ag, ah, cw, a9, ba, ai, aH, cx, bb, aI int32
	var cy, bc, cz, cA, aj, cB, bd, be, cC, cD, aJ, cE, bf, n, bg, cF int32
	var bh, bi, aK, bj, cG, aL, bk, bl, bm, cH, cI, bn, V, o, q, j int32
	var f, cJ, cK, bo, cL, cM, W, bp, X, cN, bq, br, aM, w, cO, cP int32
	var cQ, ak, cR, bs, Y, al, cS, bt, aN, cT, bu, bv, am, cU, aO, cV int32
	var cW, bw, an, aP, cX, cY, cZ, Z, c0, bx, by, c1, c2, bz, bA, bB int32
	var bC, e, s, aQ, bD, c3, c4, bE, p, t, aa, c5, aR, c6, ao, aS int32
	var ap, aq, c7, bF, bG, ar, as, c8, bH, c9, da, db, bI, at, dc, bJ int32
	var bK, dd, de, aT, bL, df, bM, bN, bO, aU, dg, bP, bQ, aV, x, y int32
	var z, A, dh, aW, aX, aY, au, ab, B, di, dj, dk, dl, dm, dn, aZ int32
	var do, dp, ac, bR, u, dq, bS, C, D, E, v, F, G, H, I, J int32
	var dr, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ds, av, dt, du, dv, dw int32
	var dx, a0, dy, dz, dA, aw, a1, b2, dB, dC, dD, dE, dF, dG, dH, ad int32
	var dI, dJ, b3, dK, b4, a2, dL, dM, ae, dN, b5, b6, dO, dP, b7, dQ int32
	var ax, af, dR, dS, dT, b8, dU, ay, dV, dW, az, dX, dY, dZ, a3, d0 int32
	var d1, d2, aA, aB, aC, d3, d4, d5, d6, d7, d8, a4, d9, ea, eb, ec int32
	var ed, K, L, N, O, P, Q, R, S, T, U, ee, ef, eg, eh, ei int32
	var ej, k, ek, el, em int32
	l = 0
	b9 = m.G1
	if b9 == 2 {
		goto n
	}
	c = l0
	d = l1
	a5 = l
	a6 = l
	a7 = l
	aD = l
	aE = l
	aF = l
	g = l
	h = l
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	r = l
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	aG = a5
	ag = a6
	ah = a7
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	ai = aG
	aH = ah
u:
	cx = m.G1
	if ai != 0 {
		goto v
	}
	bb = 1
w:
	aI = 0
	cy = m.G1
	if base.B2i32(cy == aI)|base.B2i32(r == aI) != 0 {
		goto x
	}
	bc = aI
y:
	if bc != 0 {
		goto z
	}
	aj = aH
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	bf = ai
C:
	n = bf
	bg = aj
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	V = ag
	o = bg
	q = aD
	j = aE
	f = aF
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	aM = n
	w = o
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	ak = aM
J:
	cR = m.G1
	if cR == 0 {
		goto K
	}
	am = ak
L:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(r == 1) != 0 {
		goto M
	}
	bw = d
N:
	an = bw
	aP = am
O:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
	Z = an
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	bA = aP
	bB = V
	bC = w
S:
	e = Z
	s = bA
	aQ = bB
	bD = bC
T:
	c3 = m.G1
	if c3 == 0 {
		goto U
	}
	p = aQ
	t = bD
	aa = q
V:
	c5 = m.G1
	if c5 == 0 {
		goto W
	}
	ao = aa
	aS = j
	ap = g
	aq = h
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	ar = p
	as = aS
Z:
	c8 = m.G1
	if as != 0 {
		goto aa
	}
	bH = 1
ab:
	if bH != 0 {
		goto ac
	}
	at = ar
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	bM = at
	bN = as
af:
	bO = bM
	aU = bN
ag:
	dg = m.G1
	if dg == 0 {
		goto ah
	}
	bQ = bO
ai:
	aV = bQ
	x = ao
	y = aU
	z = ap
	A = aq
h:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	au = s
	ab = aV
	B = f
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
am:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(r == 4) != 0 {
		goto an
	}
f:
	dl = m.G1
	if dl == 0 {
		goto ao
	}
	bS = au
ap:
	C = e
	D = bS
	E = ab
	v = t
	F = x
	G = y
	H = B
	I = z
	J = A
b:
	dr = m.G1
	if dr == 0 {
		goto aq
	}
	bT = C
	bU = D
	bV = E
	bW = v
	bX = F
	bY = G
	bZ = H
	b0 = I
	b1 = J
ar:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(r == 5) != 0 {
		goto as
	}
at:
	ed = m.G1
	if ed == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 40
	cd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ce
	d = cn
	a5 = cf
	a6 = cg
	a7 = ch
	aD = ci
	aE = cj
	aF = ck
	g = cl
	h = cm
	goto o
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = U
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = T
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 40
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
	r = cu
	goto q
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 1
	ag = base.B2i32(uint32(a8&532676608) < 12582912)
	ah = a8
	goto s
t:
	if ag != 0 {
		n = aG
		bg = ah
		goto D
	}
	a9 = 127
	ba = int32(uint32(ah)>>22) & a9
	ai = base.B2i32(ba != a9)
	aH = ba
	goto u
v:
	bb = cx
	goto w
x:
	bc = bb
	goto y
z:
	m.StepsLeft = b - 1
	cz = Fn4484(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		K = d
		L = ai
		N = ag
		O = aH
		P = aD
		Q = aE
		R = aF
		S = g
		T = h
		U = 0
		goto a
	}
	aj = cz
	goto A
B:
	bd = 0
	if aj < bd {
		aJ = bd
		goto i
	}
	be = aj & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[32]))
	if cC <= be {
		aJ = 0
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(be<<4)+uint32(_consts[33])))
	aJ = cD
i:
	cE = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	bf = cE
	goto C
E:
	bh = c & 3
	bi = d + 12
	if c == 0 {
		goto c
	}
	if bh != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 26 {
		goto c
	}
	if aK&127002 == 53274 {
		goto c
	}
	if aK&131072 != 0 {
		goto av
	}
	bj = 1610612736
aw:
	aL = bj
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(bi)))
	bl = bk + n
	bm = 66584576
	if aL&bm != bm {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH+16))))
	bn = cI
az:
	V = bi
	o = bk
	q = base.B2i32(bn-16 < bl)
	j = bl
	f = bh
	goto F
c:
	cG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aL = cG
	goto ax
av:
	bj = 1879048193
	goto aw
ay:
	bn = int32(uint32(aL)>>17)&508 + 12
	goto az
G:
	if q != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(d)))
		br = 12288
		aM = base.B2i32(bq&br != br)
		w = bq
		goto H
	}
	if c == 0 {
		goto j
	}
	if f != 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cK & -1073754113
j:
	bo = d + 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cL&32 != 0 {
		goto aA
	}
	W = bo
aB:
	bp = c + 16
	if o == 0 {
		goto k
	}
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, bp, W, o)
k:
	X = bp + o
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cN)
	if n < 2 {
		C = X
		D = n
		E = W
		v = o
		F = q
		G = j
		H = f
		I = g
		J = h
		goto b
	}
	if n == 0 {
		C = X
		D = n
		E = W
		v = o
		F = q
		G = j
		H = f
		I = g
		J = h
		goto b
	}
	base.MemoryFill(m, X, int32(0), n)
	C = X
	D = n
	E = W
	v = o
	F = q
	G = j
	H = f
	I = g
	J = h
	goto b
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(bo)))
	W = cM
	goto aB
I:
	if aM != 0 {
		ak = base.B2i32(w&18432 == 2048)
		goto J
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = cQ
	s = cP
	aQ = V
	bD = w
	goto T
K:
	if ak != 0 {
		an = d
		aP = ak
		goto O
	}
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	Y = d + 4
d:
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if al == 0 {
		goto aC
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if cS&8220 != 0 {
		goto aD
	}
	bu = al
aE:
	bv = bu
aF:
	am = bv
	goto L
l:
	switch d {
	case 0:
		Y = 20116356
		goto d
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if d&1 != 0 {
		goto aI
	}
	bs = 20117852
aJ:
	Y = bs
	goto d
aH:
	Y = 20116352
	goto d
aG:
	Y = 20116348
	goto d
aI:
	bs = 20116284
	goto aJ
aC:
	bv = 0
	goto aF
aD:
	bt = al
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(bt+20)))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if cT&8220 != 0 {
		bt = aN
		goto aK
	}
	bu = aN
	goto aE
M:
	aO = 1
	m.StepsLeft = b - 1
	cV = Fn9395(m, am, d, aO)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aO {
		K = d
		L = am
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = aO
		goto a
	}
	bw = cV
	goto N
P:
	m.StepsLeft = b - 1
	cY = Fn9396(m, an)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		K = an
		L = aP
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = 2
		goto a
	}
	Z = cY
	goto Q
R:
	bx = Z + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	c1 = base.B2i32(by&32 == 0)
	if by&32 == 0 {
		goto aL
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = c2
aM:
	bA = bz
	bB = Z + 12
	bC = c1
	goto S
aL:
	bz = bx
	goto aM
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bE
	t = c4
	aa = base.B2i32(bE&1073754112 != 8192)
	goto V
W:
	if aa != 0 {
		aV = p
		x = aa
		y = j
		z = g
		A = h
		goto h
	}
	if p&131072 != 0 {
		bT = e
		bU = s
		bV = p
		bW = t
		bX = aa
		bY = j
		bZ = f
		b0 = g
		b1 = h
		goto ar
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aR == s {
		aV = p
		x = aR
		y = j
		z = g
		A = h
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = aR
	aS = 1
	ap = c6
	aq = base.B2i32(uint32(p&532676608) < 12582912)
	goto X
Y:
	if aq != 0 {
		bO = p
		aU = aS
		goto ag
	}
	bF = 127
	bG = int32(uint32(p)>>22) & bF
	ar = bG
	as = base.B2i32(bG != bF)
	goto Z
aa:
	bH = c8
	goto ab
ac:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(r == 3) != 0 {
		goto aN
	}
	bI = ar
aO:
	at = bI
	goto ad
aN:
	m.StepsLeft = b - 1
	da = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		K = e
		L = s
		N = ar
		O = t
		P = ao
		Q = as
		R = f
		S = ap
		T = aq
		U = 3
		goto a
	}
	bI = da
	goto aO
ae:
	bJ = 0
	if at < bJ {
		aT = bJ
		goto m
	}
	bK = at & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[32]))
	if dd <= bK {
		aT = 0
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[33])))
	aT = de
m:
	bL = aT + 12
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = bL
	bN = df
	goto af
ah:
	bP = aU + ap
	m.StepsLeft = b - 1
	Fn5720(m, ao, bP)
	a = m.M
	b = m.StepsLeft
	bQ = bP
	goto ai
aj:
	aW = 0
	aX = base.B2i32(f == aW) & base.B2i32(c != aW)
	if aX == aW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = s
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY | 8192
	if aY < 0 {
		C = e
		D = aY
		E = aX
		v = t
		F = x
		G = y
		H = f
		I = z
		J = A
		goto b
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	au = base.B2i32(e == 0)
	ab = aX
	B = e & 3
	goto ak
aP:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = s
	goto aQ
al:
	if au != 0 {
		goto f
	}
	if B != 0 {
		goto f
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5526(m, c, e)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		K = e
		L = au
		N = ab
		O = t
		P = x
		Q = y
		R = B
		S = z
		T = A
		U = 4
		goto a
	}
	goto f
ao:
	if ab != 0 {
		goto aR
	}
aS:
	dn = m.G0
	aZ = dn - 16
	m.G0 = aZ
	do = *(*int32)(unsafe.Add(a, _consts[29]))
	if do == 0 {
		goto aT
	}
aU:
	m.G0 = aZ + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&131072 != 0 {
		u = ac
		goto g
	}
	if e == 0 {
		u = ac
		goto g
	}
	if B != 0 {
		u = ac
		goto g
	}
	bR = ac | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	u = bR
g:
	dq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dq|u&262144 != 0 {
		C = e
		D = u
		E = ab
		v = t
		F = x
		G = y
		H = B
		I = z
		J = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 262144
	bS = u
	goto ap
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dm | 4096
	goto aS
aT:
	m.StepsLeft = b - 1
	dp = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = dp
	goto aU
aq:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	m.StepsLeft = b
	return c
as:
	av = 0
	dt = m.G1
	if dt == 2 {
		goto aV
	}
	aw = 16788494
	a1 = av
	b2 = av
aW:
	dB = m.G1
	if dB == 2 {
		goto aX
	}
	ad = av
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	b4 = av
	a2 = b2
a0:
	dL = m.G1
	if dL == 0 {
		goto a1
	}
	ae = a1
a2:
	dN = m.G1
	b5 = 0
	if base.B2i32(dN == b5)|base.B2i32(ad == b5) != 0 {
		goto a3
	}
	b7 = aw
a4:
	dQ = m.G1
	if dQ == 0 {
		goto a5
	}
	ax = b7
	af = ae
a6:
	dR = m.G1
	if dR == 0 {
		goto a7
	}
a8:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ad == 1) != 0 {
		goto a9
	}
	ay = af
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
	az = ax
bc:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ad == 2) != 0 {
		goto bd
	}
	a3 = az
be:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(ad == 3) != 0 {
		goto bf
	}
bg:
	d2 = m.G1
	if d2 == 0 {
		goto bh
	}
bi:
	ec = m.G1
	if ec == 1 {
		K = bT
		L = bU
		N = bV
		O = bW
		P = bX
		Q = bY
		R = bZ
		S = b0
		T = b1
		U = 5
		goto a
	}
	goto at
aV:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(a0)))
	dz = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	aw = dy
	a1 = dz
	b2 = dA
	goto aW
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aC
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aA
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto bi
aX:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ad = dH
	goto aY
aZ:
	dJ = m.G0
	b3 = dJ - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	dK = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	b4 = dK
	a2 = b3
	goto a0
a1:
	if b4 != 0 {
		ax = aw
		af = a1
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, _consts[71]))
	ae = dM
	goto a2
a3:
	b6 = 1
	m.StepsLeft = b - 1
	dO = Fn12537(m, 17009052, 34, b6, ae)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == b6 {
		aA = aw
		aB = ae
		aC = 0
		goto e
	}
	b7 = dO
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn11334(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = af
	goto a8
a9:
	m.StepsLeft = b - 1
	dT = Fn9280(m, ax, af)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dU = m.G1
	if dU == b8 {
		aA = ax
		aB = af
		aC = b8
		goto e
	}
	ay = dT
	goto ba
bb:
	dW = *(*int32)(unsafe.Add(a, _consts[72]))
	az = dW
	goto bc
bd:
	m.StepsLeft = b - 1
	dY = Fn4963(m, az, ay)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aA = az
		aB = ay
		aC = 2
		goto e
	}
	a3 = dY
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5156(m, a3)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aA = a3
		aB = ay
		aC = 3
		goto e
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cU, cV, cW, cX, cY, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, o, aM, d, bI, W, aq, bJ, O, H, I, J, K int32
	var L, dc, dd, de, df, dg, dh, di, i, dj, dk, bK, dl, p, c, dm int32
	var dn, X, do, bL, dp, dq, aN, dr, Y, ar, ds, bM, dt, bN, bO, du int32
	var aO, aP, P, dv, Q, dw, dx, dy, dz, dA, Z, dB, dC, dD, dE, dF int32
	var aQ, aR, aa, bP, bQ, dG, dH, dI, dJ, dK, dL, dM, aS, dN, dO, aT int32
	var bR, dP, aU, bS, as, dQ, dR, at, dS, bT, bU, dT, dU, aV, dV, dW int32
	var dX, dY, aW, dZ, d0, bV, d1, bW, d2, bX, bY, bZ, d3, d4, d5, d6 int32
	var d7, d8, ab, d9, ea, eb, b0, b1, ec, ac, ed, b2, au, f, aX, ee int32
	var b3, b4, b5, j, b6, R, N, aY, E, b7, av, aZ, a0, ef, b8, b9 int32
	var a1, aw, ad, a2, eg, eh, ei, F, ej, ca, cb, ek, cc, ax, ay, G int32
	var k, l, el, em, en, n, eo, ae, ep, eq, a3, cd, az, a4, er, a5 int32
	var ce, cf, aA, a6, a7, es, et, eu, S, aB, a8, ev, cg, ch, aC, ci int32
	var T, af, U, ag, ew, ex, ah, ai, ey, ez, eA, a9, eB, eC, ba, aj int32
	var aD, ak, aE, V, al, aF, am, an, ao, eD, eE, aG, eF, eG, eH, ap int32
	var eI, cj, eJ, eK, bb, bc, bd, aH, be, bf, aI, eL, ck, cl, bg, cm int32
	var cn, co, cp, cq, bh, bi, bj, bk, bl, bm, bn, aJ, bo, bp, bq, eM int32
	var br, cr, aK, bs, eN, cs, ct, eO, cu, cv, cw, cx, cy, cz, bt, cA int32
	var cB, cC, cD, cE, cF, eP, cG, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, eQ, eR, aL, eS, eT, eU, bH, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, eV, eW, eX, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, eY, eZ, e0, e1, e2, e3, g int32
	var e4, e5, e6 int32
	h = 0
	cU = m.G1
	if cU == 2 {
		goto f
	}
	o = l0
	aM = l1
	d = l2
	bI = h
	W = h
	aq = h
	bJ = h
	O = h
	H = h
	I = h
	J = h
	K = h
	L = h
g:
	dc = m.G1
	if dc == 2 {
		goto h
	}
	i = h
i:
	dj = m.G1
	if dj == 0 {
		goto j
	}
	p = bI
	c = bJ
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	X = aM
m:
	do = m.G1
	bL = 0
	if base.B2i32(do == bL)|base.B2i32(i == bL) != 0 {
		goto n
	}
	aN = aq
o:
	dr = m.G1
	if dr == 0 {
		cw = o
		cx = X
		cy = p
		cz = W
		bt = aN
		cA = O
		cB = H
		cC = I
		cD = J
		cE = K
		cF = L
		goto p
	}
	Y = X
	ar = aN
q:
	ds = m.G1
	if ds == 0 {
		goto r
	}
	aP = o
	P = W
s:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ac = aP
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	au = p
	f = ar
	aX = O
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	b3 = au
	b4 = aX
	b5 = I
	j = J
y:
	b6 = ac
	R = Y
	N = b3
	aY = P
	E = b4
	b7 = H
	av = b5
	aZ = K
	a0 = L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto A
	}
	aw = b6
	ad = aY
	a2 = b7
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	F = aw
D:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	ax = ad
	ay = a2
	G = av
	k = aZ
	l = a0
F:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	n = ax
H:
	eo = m.G1
	if eo != 0 {
		goto I
	}
	ae = base.B2i32(n < 0)
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	aA = F
	a6 = R
	a7 = N
L:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	S = aA
	aB = a6
	a8 = a7
P:
	ev = m.G1
	if ev == 0 {
		goto Q
	}
	T = a8
	af = n
	U = E
	ag = ae
R:
	ew = m.G1
	if ew == 0 {
		goto S
	}
	ah = S
	ai = aB
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	a9 = f
V:
	eB = m.G1
	if eB == 0 {
		goto W
	}
	ba = ah
	aj = ai
	aD = T
	ak = af
	aE = a9
	V = U
	al = ag
	aF = G
	am = j
	an = k
	ao = l
b:
	eD = m.G1
	if eD == 0 {
		goto X
	}
	aG = ba
Y:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	ap = aE
aa:
	eI = m.G1
	if eI == 0 {
		goto ab
	}
	cm = aG
	cn = aD
	co = ak
	cp = V
	cq = aF
ac:
	bh = cm
	bi = aj
	bj = cn
	bk = co
	bl = ap
	bm = cp
	bn = al
	aJ = cq
	bo = am
	bp = an
	bq = ao
c:
	eM = m.G1
	if eM == 0 {
		goto ad
	}
	cu = bh
	cv = bj
ae:
	cw = cu
	cx = bi
	cy = cv
	cz = bk
	bt = bl
	cA = bm
	cB = bn
	cC = aJ
	cD = bo
	cE = bp
	cF = bq
p:
	eP = m.G1
	if eP == 0 {
		goto af
	}
	cG = cw
	bu = cx
	bv = d
	bw = cy
	bx = cz
	by = bt
	bz = c
	bA = cA
	bB = i
	bC = cB
	bD = cC
	bE = cD
	bF = cE
	bG = cF
ag:
	eQ = m.G1
	if eQ == 0 {
		goto ah
	}
	aL = cG
ai:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(bB == 7) != 0 {
		goto aj
	}
ak:
	eU = m.G1
	if eU == 0 {
		goto al
	}
	bH = aL
	cH = bu
	cI = bv
	cJ = bw
	cK = bx
	cL = by
	cM = bz
	cN = bA
	cO = bB
	cP = bC
	cQ = bD
	cR = bE
	cS = bF
	cT = bG
am:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(cO == 8) != 0 {
		goto an
	}
ao:
	eX = m.G1
	if eX == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 52
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	da = *(*int32)(unsafe.Add(a, uint32(e)+48))
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = cZ
	aM = db
	d = c0
	bI = c1
	W = c2
	aq = c4
	bJ = c3
	O = c5
	H = c6
	I = c7
	J = c8
	K = c9
	L = da
	goto g
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = D
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = C
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 52
	m.StepsLeft = b
	return 0
h:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	i = di
	goto i
j:
	dk = m.G0
	bK = dk - 16
	m.G0 = bK
	dl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = dl
	c = bK
	goto k
l:
	if p != 0 {
		Y = aM
		ar = aq
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	X = dn
	goto m
n:
	m.StepsLeft = b - 1
	dp = Fn9425(m, X, o)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		q = o
		r = X
		s = d
		t = p
		u = W
		v = aq
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = 0
		goto a
	}
	aN = dp
	goto o
r:
	if 2147483628 <= p {
		cG = o
		bu = Y
		bv = d
		bw = p
		bx = W
		by = ar
		bz = c
		bA = O
		bB = i
		bC = H
		bD = I
		bE = J
		bF = K
		bG = L
		goto ag
	}
	bM = o + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bN = 0
	bO = base.B2i32(dt&32 == bN)
	if bO == bN {
		goto aq
	}
	aO = bM
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = bO
	P = aO
	goto s
aq:
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	aO = du
	goto ar
t:
	Q = 0
	dw = m.G1
	if dw == 2 {
		goto as
	}
	aQ = Q
	aR = Q
	aa = 19475012
	bP = Q
	bQ = Q
at:
	dG = m.G1
	if dG == 2 {
		goto au
	}
	aS = Q
av:
	dN = m.G1
	if dN == 0 {
		goto aw
	}
	aU = bP
	bS = Q
	as = bQ
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	at = aQ
az:
	dS = m.G1
	bT = 0
	if base.B2i32(dS == bT)|base.B2i32(aS == bT) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	aV = at
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aW = as
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aS == 1) != 0 {
		goto aG
	}
	bW = aa
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = 1
	ec = m.G1
	if ec == b1 {
		q = aP
		r = Y
		s = d
		t = p
		u = P
		v = ar
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = b1
		goto a
	}
	ac = b0
	goto u
as:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aQ = dB
	aR = dC
	aa = dD
	bP = dF
	bQ = dE
	goto at
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bZ
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aU
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	b0 = 0
	goto d
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aS = dM
	goto av
aw:
	dO = m.G0
	aT = dO - 16
	m.G0 = aT
	m.StepsLeft = b - 1
	bR = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bR
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+60))))
	aU = aT
	bS = base.B2i32(dP&2 == 0)
	as = bR
	goto ax
ay:
	if bS != 0 {
		aV = aQ
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, _consts[62]))
	at = dR
	goto az
aA:
	bU = 0
	m.StepsLeft = b - 1
	Fn4959(m, at, 16910768, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bX = at
		bY = as
		bZ = bU
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+328)))
	aW = dY
	goto aF
aG:
	m.StepsLeft = b - 1
	d0 = Fn5530(m, aW, aV, 0, aR, aa, 24)
	a = m.M
	b = m.StepsLeft
	bV = 1
	d1 = m.G1
	if d1 == bV {
		bX = aV
		bY = aW
		bZ = bV
		goto e
	}
	bW = d0
	goto aH
aI:
	m.G0 = aU + 16
	b0 = bW
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	b2 = p + P
	au = base.B2i32(uint32(b2) <= uint32(P))
	f = b2
	aX = 0
	goto w
x:
	if au != 0 {
		ba = ac
		aj = Y
		aD = au
		ak = P
		aE = f
		V = aX
		al = H
		aF = I
		am = J
		an = K
		ao = L
		goto b
	}
	b3 = 1
	b4 = 0
	b5 = ac + 20
	j = d - -64
	goto y
A:
	b8 = f - aY
	b9 = base.I32_div_u_s(int32(2147483627), N)
	if uint32(b9) < uint32(b8) {
		goto aJ
	}
	a1 = N*b8 + 20
aK:
	aw = a1 + 12
	ad = a1
	a2 = b9
	goto B
aJ:
	a1 = 2147483647
	goto aK
C:
	m.StepsLeft = b - 1
	eh = Fn5695(m, aw)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = aw
		r = R
		s = d
		t = N
		u = ad
		v = f
		w = c
		x = E
		y = a2
		z = av
		A = j
		B = aZ
		C = a0
		D = 2
		goto a
	}
	F = eh
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	ca = F + 8
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = 12
	ek = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = F + cb
	ax = cc + ad
	ay = cc
	G = ca
	k = c + cb
	l = ek
	goto F
G:
	m.StepsLeft = b - 1
	em = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, R, k, f, ay, ax, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		q = F
		r = R
		s = d
		t = N
		u = ax
		v = f
		w = c
		x = E
		y = ay
		z = G
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	n = em
	goto H
I:
	ae = ay
	goto J
K:
	if base.B2i32(ae == 0)&base.B2i32(n <= E^2147483647) != 0 {
		S = F
		aB = R
		a8 = N
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = eq + 20
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	if cd != 0 {
		goto aL
	}
	a5 = a3
aM:
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = base.B2i32(n < 0)
	if n < 0 {
		bH = ce
		cH = cf
		cI = d
		cJ = a5
		cK = n
		cL = f
		cM = c
		cN = E
		cO = i
		cP = ae
		cQ = G
		cR = j
		cS = k
		cT = l
		goto am
	}
	aA = ce
	a6 = cf
	a7 = a5
	goto L
aL:
	az = cd
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn5720(m, az, er+12)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		az = a4
		goto aN
	}
	a5 = a4
	goto aM
M:
	m.StepsLeft = b - 1
	Fn4959(m, aA, 16863316, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		q = aA
		r = a6
		s = d
		t = a7
		u = n
		v = f
		w = c
		x = E
		y = ae
		z = G
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = n
	cg = a8 + 1
	ch = n + E
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = base.B2i32(uint32(aC) < uint32(f))
	if uint32(aC) < uint32(f) {
		b6 = S
		R = aB
		N = cg
		aY = aC
		E = ch
		b7 = ci
		av = G
		aZ = k
		a0 = l
		goto z
	}
	T = cg
	af = aC
	U = ch
	ag = ci
	goto R
S:
	if T != 2 {
		ba = S
		aj = aB
		aD = T
		ak = af
		aE = f
		V = U
		al = ag
		aF = G
		am = j
		an = k
		ao = l
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = S + 12
	ai = ex
	goto T
U:
	m.StepsLeft = b - 1
	ez = Fn9388(m, ai, ah, U, d)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		q = ah
		r = ai
		s = d
		t = T
		u = af
		v = f
		w = c
		x = U
		y = ag
		z = G
		A = j
		B = k
		C = l
		D = 5
		goto a
	}
	a9 = ez
	goto V
W:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = ah
	bi = ai
	bj = T
	bk = af
	bl = a9
	bm = U
	bn = ag
	aJ = eC
	bo = j
	bp = k
	bq = l
	goto c
X:
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = eE
	goto Y
Z:
	m.StepsLeft = b - 1
	eG = Fn9388(m, aG, 0, V, d)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		q = aG
		r = aj
		s = d
		t = aD
		u = ak
		v = aE
		w = c
		x = V
		y = al
		z = aF
		A = am
		B = an
		C = ao
		D = 6
		goto a
	}
	ap = eG
	goto aa
ab:
	cj = ap + 16
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if eJ&32 != 0 {
		goto aO
	}
	bb = cj
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	if bd == 0 {
		bh = bd
		bi = aj
		bj = bb
		bk = ak
		bl = ap
		bm = V
		bn = al
		aJ = bc
		bo = am
		bp = an
		bq = ao
		goto c
	}
	aH = bd
	be = bb
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = aH + 4
	aI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if aI != 0 {
		goto aR
	}
	ck = 0
aS:
	cl = ck + be
	bg = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if bg != 0 {
		aH = bg
		be = cl
		goto aQ
	}
	cm = bg
	cn = cl
	co = aI
	cp = bf
	cq = bc
	goto ac
aO:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	bb = eK
	goto aP
aR:
	if aI != 0 {
		goto aT
	}
aU:
	eL = *(*int32)(unsafe.Add(a, uint32(bf)))
	ck = eL
	goto aS
aT:
	base.MemoryCopy(m, be, aH+12, aI)
	goto aU
ad:
	br = aJ + 20
	cr = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	if cr != 0 {
		goto aV
	}
	cs = br
aW:
	ct = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ct
	eO = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eO
	cv = cs
	goto ae
aV:
	aK = cr
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	eN = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	Fn5720(m, aK, eN+12)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		aK = bs
		goto aX
	}
	cs = bs
	goto aW
af:
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
ah:
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = eR
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4959(m, aL, 16863316, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		q = aL
		r = bu
		s = bv
		t = bw
		u = bx
		v = by
		w = bz
		x = bA
		y = bC
		z = bD
		A = bE
		B = bF
		C = bG
		D = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn4959(m, bH, 16895794, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		q = bH
		r = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		x = cN
		y = cP
		z = cQ
		A = cR
		B = cS
		C = cT
		D = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10463(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, bM, bN, ah, bO, bP, bQ, g, ai, dP, dQ, dR, dS, dT, dU, dV int32
	var h, dW, dX, bR, aN, F, dY, bS, aO, bT, N, aj, ak, al, dZ, am int32
	var d0, bU, O, d1, d2, d3, d4, d5, an, d6, d7, d8, d9, ao, bV, bW int32
	var bX, ea, eb, ec, ed, ee, ef, eg, bY, eh, ei, aP, bZ, b0, b1, b2 int32
	var b3, ej, ap, ek, b4, aq, b5, ar, el, b6, em, b7, b8, b9, ca, cb int32
	var en, aQ, aR, eo, cc, aS, ep, eq, er, es, et, eu, ev, ew, as, ex int32
	var ey, ez, eA, aT, eB, eC, G, cd, aU, P, at, eD, ce, cf, aV, cg int32
	var aW, s, aX, aY, aZ, i, eE, eF, ch, a0, ci, cj, Q, t, d, e int32
	var eG, eH, a1, eI, eJ, eK, eL, eM, ck, eN, eO, cl, cm, eP, eQ, eR int32
	var eS, eT, eU, eV, cn, eW, eX, co, eY, au, av, eZ, e0, cp, aw, e1 int32
	var cq, e2, e3, cr, a2, e4, e5, e6, e7, e8, e9, fa, cs, fb, fc, fd int32
	var ct, cu, fe, y, ff, fg, cv, a3, a4, a5, fh, fi, fj, cw, a6, ax int32
	var fk, cx, H, D, fl, cy, fm, fn, fo, fp, I, fq, fr, fs, ft, fu int32
	var J, fv, fw, fx, fy, fz, fA, a7, ay, a8, cz, cA, cB, fB, fC, fD int32
	var fE, fF, fG, fH, cC, fI, fJ, a9, fK, fL, cD, cE, az, ba, bb, bc int32
	var bd, fM, cF, cG, fN, fO, cH, fP, fQ, fR, fS, fT, fU, fV, K, fW int32
	var fX, fY, cI, fZ, f, f0, f1, f2, f3, aA, f4, f5, be, f6, f7, f8 int32
	var f9, ga, cJ, gb, gc, cK, cL, gd, ge, gf, gg, gh, gi, gj, cM, gk int32
	var gl, cN, gm, aB, aC, gn, gp, cO, aD, gq, cP, gr, gs, cQ, bf, gt int32
	var gu, gv, gw, gx, gy, gz, cR, gA, gB, gC, cS, gD, z, gE, gF, cT int32
	var bg, bh, bi, gG, gH, gI, cU, bj, A, gJ, cV, gK, R, w, gL, gM int32
	var gN, gO, cW, cX, bk, gP, bl, cY, bm, cZ, gQ, aE, gR, bn, gS, gT int32
	var c0, S, gU, gV, gW, c1, c2, c3, c4, gX, c5, c6, bo, bp, gY, T int32
	var gZ, g0, g1, g2, g3, U, g4, g5, g6, g7, g8, bq, V, c7, c8, c9 int32
	var g9, ha, hb, hc, hd, he, hf, aF, hg, hh, da, hi, E, br, hj, W int32
	var hk, bs, db, hl, bt, bu, aG, dc, hm, aH, X, hn, dd, ho, hp, bv int32
	var hq, aI, de, hr, aJ, hs, ht, df, hu, dg, dh, hv, hw, hx, hy, hz int32
	var hA, bw, bx, by, hB, hC, hD, hE, hF, hG, Y, hH, hI, hJ, hK, di int32
	var Z, aK, aa, hL, L, bz, hM, dj, aL, bA, bB, bC, bD, bE, hN, dk int32
	var aM, dl, bF, dm, dn, hO, hP, ab, ac, ad, ae, af, ag, hQ, hR, B int32
	var hS, do, hT, hU, bG, hV, dp, hW, bH, hX, dq, hY, dr, hZ, h0, h1 int32
	var h2, h3, h4, h5, ds, h6, h7, h8, h9, ia, ib, ic, dt, id, du, dv int32
	var bI, bJ, C, bK, ie, ig, ih, ii, dw, dx, bL, ij, dy, ik, il, dz int32
	var im, in, io, ip, iq, dA, ir, is, it, iu, iv, iw, ix, j, k, l int32
	var n, o, p, q, r, iy, iz, iA, iB, iC, iD, x, iE, iF, iG int32
	var iH int64
	_, _ = ht, hy
	u = 0
	dB = m.G1
	if dB == 2 {
		goto C
	}
	c = l0
	bM = u
	bN = u
	ah = u
	bO = u
	bP = u
	bQ = u
	g = u
	ai = u
D:
	dP = m.G1
	if dP == 2 {
		goto E
	}
	h = u
F:
	dW = m.G1
	if dW == 0 {
		goto G
	}
	aN = bN
	F = bP
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	N = bM
	aj = aN
	ak = bO
	al = bQ
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	am = N
L:
	d0 = m.G1
	bU = 0
	if base.B2i32(d0 == bU)|base.B2i32(h == bU) != 0 {
		goto M
	}
N:
	aT = am
l:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	s = aT
	aX = aj
	aY = ah
	aZ = ak
	i = al
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	Q = aX
	t = aY
	d = aZ
	e = ai
R:
	eG = m.G1
	if eG|Q == 0 {
		a6 = Q
		ax = c + 16
		goto m
	}
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	y = s
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	a5 = Q
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	cw = y
X:
	a6 = a5
	ax = cw
m:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
	H = ax
	D = a6
Z:
	fl = m.G1
	if D != 0 {
		goto aa
	}
	cy = 1
ab:
	if cy != 0 {
		goto ac
	}
ad:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	f = H
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
ah:
	f2 = m.G1
	if f2 == 0 {
		goto ai
	}
	aA = D
aj:
	f4 = m.G1
	if f4|aA == 0 {
		bj = t
		A = c + 16
		goto n
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	z = aA
al:
	gE = m.G1
	if gE == 0 {
		goto am
	}
	bi = t
an:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cU = z
ap:
	bj = bi
	A = cU
n:
	gJ = m.G1
	if gJ == 0 {
		goto aq
	}
	R = bj
	w = g
ar:
	gL = m.G1
	if gL == 0 {
		goto as
	}
at:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
f:
	gO = m.G1
	if gO == 0 {
		goto av
	}
	bp = f
aw:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 9) != 0 {
		goto ax
	}
ay:
	di = bp
	Z = A
	aK = R
	aa = w
az:
	hL = m.G1
	if hL == 0 {
		goto aA
	}
	aL = di
	bA = Z
	bB = aK
	bC = d
	bD = aa
	bE = e
aB:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	dk = aL
	aM = bA
	dl = bB
	bF = bC
	dm = bD
	dn = bE
aD:
	hO = m.G1
	if hO == 0 {
		goto aE
	}
aF:
	ab = dk
	ac = aM
	ad = dl
	ae = bF
	af = dm
	ag = dn
d:
	hQ = m.G1
	if hQ == 0 {
		goto aG
	}
	dq = ab
aH:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 10) != 0 {
		goto aI
	}
b:
	ix = m.G1
	if ix == 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
C:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = dG
	bM = dO
	bN = dH
	ah = dI
	bO = dJ
	bP = dK
	bQ = dL
	g = dM
	ai = dN
	goto D
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = r
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 36
	m.StepsLeft = b
	return
E:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	h = dV
	goto F
G:
	dX = m.G0
	bR = dX - 16
	m.G0 = bR
	aN = base.B2i32(c == 0)
	F = bR
	goto H
I:
	if aN != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aO
	bT = *(*int32)(unsafe.Add(a, _consts[29]))
	N = base.B2i32(bS&256 == aO)
	aj = int32(uint32(bS) >> 8)
	ak = base.B2i32(bT == aO)
	al = bT
	goto J
K:
	if N != 0 {
		aT = N
		goto l
	}
	if al != 0 {
		aT = N
		goto l
	}
	am = F + 12
	goto L
M:
	O = 0
	d1 = m.G1
	if d1 == 2 {
		goto aL
	}
	ao = am
	bV = O
	bW = O
	bX = O
aM:
	ea = m.G1
	if ea == 2 {
		goto aN
	}
	bY = O
aO:
	eh = m.G1
	if eh == 0 {
		goto aP
	}
	b4 = O
	aq = bV
	b5 = bW
	ar = bX
aQ:
	el = m.G1
	if el == 0 {
		goto aR
	}
	aR = b5
aS:
	eo = m.G1
	cc = 0
	if base.B2i32(eo == cc)|base.B2i32(bY == cc) != 0 {
		goto aT
	}
o:
	eq = m.G1
	if eq == 0 {
		goto aU
	}
p:
	eA = m.G1
	if eA == 1 {
		j = am
		k = aj
		l = ah
		n = ak
		o = al
		p = g
		q = ai
		r = 0
		goto a
	}
	goto N
aL:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	d7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = d6
	bV = d9
	bW = d7
	bX = d8
	goto aM
aV:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aS
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	goto p
aN:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bY = eg
	goto aO
aP:
	ei = m.G0
	aP = ei - 16
	m.G0 = aP
	bZ = *(*int32)(unsafe.Add(a, _consts[30]))
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b0 != 0 {
		ap = b0
		goto q
	}
	m.StepsLeft = b - 1
	b1 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b1
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	if b3 == b2 {
		ap = b2
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	ap = ej
q:
	ek = *(*int32)(unsafe.Add(a, uint32(bZ+44)))
	b4 = base.B2i32(ap != ek)
	aq = aP
	b5 = ap
	ar = bZ
	goto aQ
aR:
	if b4 == 0 {
		goto aW
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b8 != 0 {
		aQ = b8
		goto r
	}
	m.StepsLeft = b - 1
	b9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b9
	ca = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	if cb == ca {
		aQ = ca
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	aQ = en
r:
	aR = aQ
	goto aS
aW:
	b6 = ar + 48
	em = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = em + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	goto o
aT:
	aS = 0
	m.StepsLeft = b - 1
	Fn11339(m, aR, ar, aS, aS, ao)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aV
	}
	goto o
aU:
	m.G0 = aq + 16
	goto p
O:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	G = eC
	cd = ah
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = G | 2048
	if G != aU {
		goto aY
	}
	ce = cd
	cf = aU
aZ:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 == 5 {
		goto a0
	}
	aW = aV
a1:
	s = aW
	aX = base.B2i32(aW&31 != 26)
	aY = ce
	aZ = cf
	i = aj & ak
	goto P
aY:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == P {
		goto a2
	}
	at = P
a3:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	eD = base.B2i32(G != P)
	if G != P {
		G = P
		cd = at
		goto aX
	}
	ce = at
	cf = eD
	goto aZ
a2:
	at = aU
	goto a3
a0:
	cg = aV & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	aW = cg
	goto a1
Q:
	if aX == 0 {
		goto a4
	}
a5:
	ch = c + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = a0 | 134217728
	cj = base.B2i32(s&30 != 2)
	if s&30 != 2 {
		dk = s
		aM = ch
		dl = cj
		bF = ci
		dm = g
		dn = a0
		goto aD
	}
	Q = base.B2i32(s&16384 == 0)
	t = cj
	d = ci
	e = a0
	goto R
a4:
	eF = base.B2i32(s&127002 != 53274)
	if s&127002 != 53274 {
		aL = s
		bA = eF
		bB = aY
		bC = aZ
		bD = g
		bE = ai
		goto aB
	}
	goto a5
S:
	a1 = 0
	eI = m.G1
	if eI == 2 {
		goto a6
	}
	cl = a1
	cm = a1
a7:
	eP = m.G1
	if eP == 2 {
		goto a8
	}
	cn = a1
a9:
	eW = m.G1
	if eW == 0 {
		goto ba
	}
	au = cl
	av = cm
bb:
	eZ = m.G1
	if eZ == 0 {
		goto bc
	}
	aw = au
bd:
	e1 = m.G1
	cq = 0
	if base.B2i32(e1 == cq)|base.B2i32(cn == cq) != 0 {
		goto be
	}
	cr = aw
bf:
	a2 = cr
s:
	e4 = m.G1
	if e4 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cu = 1
	fe = m.G1
	if fe == cu {
		j = s
		k = Q
		l = t
		n = d
		o = i
		p = g
		q = e
		r = cu
		goto a
	}
	y = ct
	goto T
a6:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ck)))
	eO = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = eN
	cm = eO
	goto a7
bh:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aw
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = av
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	ct = 0
	goto t
a8:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cn = eV
	goto a9
ba:
	eX = m.G0
	co = eX - 16
	m.G0 = co
	eY = *(*int32)(unsafe.Add(a, _consts[27]))
	au = eY
	av = co
	goto bb
bc:
	if au == 0 {
		goto bi
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[28]))
	if e0 == 0 {
		a2 = au
		goto s
	}
	m.StepsLeft = b - 1
	cp = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cp
	aw = cp
	goto bd
bi:
	a2 = 20100480
	goto s
be:
	m.StepsLeft = b - 1
	e2 = Fn11049(m, aw)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bh
	}
	cr = e2
	goto bf
bg:
	m.G0 = av + 16
	ct = a2
	goto t
U:
	fg = base.B2i32(y == 0)
	if y == 0 {
		a4 = fg
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if cv != 0 {
		a4 = cv
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if a3 != 0 {
		a4 = a3
		goto g
	}
	a6 = a3
	ax = c + 16
	goto m
g:
	a5 = a4
	goto V
W:
	m.StepsLeft = b - 1
	fi = Fn10529(m, c, y)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		j = y
		k = a5
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 2
		goto a
	}
	cw = fi
	goto X
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	H = cx
	D = base.B2i32(cx == 0)
	goto Z
aa:
	cy = fl
	goto ab
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 3) != 0 {
		goto bj
	}
bk:
	fo = m.G1
	if fo == 0 {
		di = H
		Z = D
		aK = t
		aa = g
		goto az
	}
	goto ad
bj:
	m.StepsLeft = b - 1
	Fn10463(m, H)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		j = H
		k = D
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 3
		goto a
	}
	goto bk
ae:
	I = 0
	fq = m.G1
	if fq == 2 {
		goto bl
	}
	a7 = c
	ay = I
	a8 = I
	cz = I
	cA = I
	cB = I
bm:
	fB = m.G1
	if fB == 2 {
		goto bn
	}
	cC = I
bo:
	fI = m.G1
	if fI == 0 {
		goto bp
	}
	az = ay
	ba = a8
	bb = cz
	bc = cA
	bd = cB
bq:
	fM = m.G1
	cF = 0
	if base.B2i32(fM == cF)|base.B2i32(cC == cF) != 0 {
		goto br
	}
	cH = az
bs:
	fP = m.G1
	if fP == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fZ = m.G1
	if fZ == 1 {
		j = H
		k = D
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 4
		goto a
	}
	f = cI
	goto af
bl:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 24
	fu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(J)))
	fw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(J)+20))
	a7 = fv
	ay = fw
	a8 = fx
	cz = fA
	cA = fy
	cB = fz
	goto bm
bu:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bb
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 24
	cI = 0
	goto u
bn:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cC = fH
	goto bo
bp:
	fJ = m.G0
	a9 = fJ - 16
	m.G0 = a9
	fK = *(*int32)(unsafe.Add(a, _consts[73]))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+ay&524287*20+17))))
	m.StepsLeft = b - 1
	cD = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cD
	if a8 != 0 {
		goto bv
	}
	cE = 53274
bw:
	az = ay & -1610612737
	ba = cE
	bb = cD
	bc = a9
	bd = fL<<2 + 12
	goto bq
bv:
	cE = 53530
	goto bw
br:
	cG = 1
	m.StepsLeft = b - 1
	fN = Fn5518(m, bb, a7, ba, az, cG, bd)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == cG {
		goto bu
	}
	cH = fN
	goto bs
bt:
	m.G0 = bc + 16
	cI = cH
	goto u
ag:
	m.StepsLeft = b - 1
	Fn10463(m, f)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = f
		k = D
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 5
		goto a
	}
	goto ah
ai:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aA = base.B2i32(f3&64 == 0)
	goto aj
ak:
	be = 0
	f6 = m.G1
	if f6 == 2 {
		goto bx
	}
	cK = be
	cL = be
by:
	gd = m.G1
	if gd == 2 {
		goto bz
	}
	cM = be
bA:
	gk = m.G1
	if gk == 0 {
		goto bB
	}
	aB = cK
	aC = cL
bC:
	gn = m.G1
	if gn == 0 {
		goto bD
	}
	aD = aB
bE:
	gq = m.G1
	cP = 0
	if base.B2i32(gq == cP)|base.B2i32(cM == cP) != 0 {
		goto bF
	}
	cQ = aD
bG:
	bf = cQ
v:
	gt = m.G1
	if gt == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gD = m.G1
	if gD == 1 {
		j = f
		k = aA
		l = t
		n = d
		o = i
		p = g
		q = e
		r = 6
		goto a
	}
	z = cS
	goto al
bx:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 8
	ga = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gc = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = gb
	cL = gc
	goto by
bI:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aD
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = aC
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 8
	cS = 0
	goto w
bz:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cM = gj
	goto bA
bB:
	gl = m.G0
	cN = gl - 16
	m.G0 = cN
	gm = *(*int32)(unsafe.Add(a, _consts[27]))
	aB = gm
	aC = cN
	goto bC
bD:
	if aB == 0 {
		goto bJ
	}
	gp = *(*int32)(unsafe.Add(a, _consts[28]))
	if gp == 0 {
		bf = aB
		goto v
	}
	m.StepsLeft = b - 1
	cO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cO
	aD = cO
	goto bE
bJ:
	bf = 20100480
	goto v
bF:
	m.StepsLeft = b - 1
	gr = Fn11049(m, aD)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto bI
	}
	cQ = gr
	goto bG
bH:
	m.G0 = aC + 16
	cS = bf
	goto w
am:
	gF = base.B2i32(z == 0)
	if z == 0 {
		bh = gF
		goto h
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if cT != 0 {
		bh = cT
		goto h
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if bg != 0 {
		bh = bg
		goto h
	}
	bj = bg
	A = c + 16
	goto n
h:
	bi = bh
	goto an
ao:
	m.StepsLeft = b - 1
	gH = Fn10529(m, c, z)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		j = f
		k = z
		l = bi
		n = d
		o = i
		p = g
		q = e
		r = 7
		goto a
	}
	cU = gH
	goto ap
aq:
	cV = A + 8
	gK = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = f
	R = base.B2i32(f == 0)
	w = gK
	goto ar
as:
	if R != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5526(m, c, f)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		j = f
		k = A
		l = R
		n = d
		o = i
		p = w
		q = e
		r = 8
		goto a
	}
	goto f
av:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cW
	if w == cW {
		bo = f
		goto x
	}
	cX = base.B2i32(f == w)
	if f == w {
		bo = cX
		goto x
	}
	bk = 0
	gP = m.G0
	bl = gP - 16
	m.G0 = bl
	cY = *(*int32)(unsafe.Add(a, _consts[29]))
	if cY == bk {
		goto bK
	}
	aE = cY
bL:
	if aE != 0 {
		goto bM
	}
bN:
	bn = aE
y:
	m.StepsLeft = b - 1
	gS = Fn5502(m, bn)
	a = m.M
	b = m.StepsLeft
	c0 = gS
bO:
	S = *(*int32)(unsafe.Add(a, uint32(w&-65536)))
	gU = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if gU != 0 {
		goto bP
	}
bQ:
	iH = *(*int64)(unsafe.Add(a, uint32(S+8)))
	gW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	c1 = base.I32_wrap_i64(int64(uint64(iH*base.I64_extend_i32_u(w-gW)) >> 48))
	c2 = int32(1) << (uint(c1) % 32)
	c3 = S + int32(uint32(c1)>>3)&8188 + 1596
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c2&c4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4 & int32(int64(c2)^int64(int32(-1)))
	gX = *(*int32)(unsafe.Add(a, uint32(S+36)))
	c5 = gX + 512
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6 - 1
i:
	m.G0 = bl + 16
	bo = cX
x:
	bp = bo
	goto aw
bR:
	gT = *(*int32)(unsafe.Add(a, uint32(aE+328)))
	c0 = gT
	goto bO
bK:
	m.StepsLeft = b - 1
	bm = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bm
	if bm == 0 {
		bn = bk
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if cZ == 0 {
		bn = bk
		goto y
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aE = gQ
	goto bL
bM:
	gR = *(*int32)(unsafe.Add(a, _consts[39]))
	if gR == 0 {
		goto bR
	}
	goto bN
bP:
	gV = *(*int32)(unsafe.Add(a, uint32(S+36)))
	if gV != c0 {
		goto i
	}
	goto bQ
ax:
	T = 0
	gZ = m.G1
	if gZ == 2 {
		goto bS
	}
	bq = c
	V = A
	c7 = T
	c8 = T
	c9 = T
bT:
	g9 = m.G1
	if g9 == 2 {
		goto bU
	}
	aF = T
bV:
	hg = m.G1
	if hg == 0 {
		goto bW
	}
	E = c7
	br = c8
bX:
	hj = m.G1
	if hj == 0 {
		goto bY
	}
	bu = br
	aG = c9
	dc = T
bZ:
	hm = m.G1
	if hm == 0 {
		goto b0
	}
	aH = bu
	X = aG
b1:
	hn = m.G1
	dd = 0
	if base.B2i32(hn == dd)|base.B2i32(aF == dd) != 0 {
		goto b2
	}
	bv = aH
b3:
	hq = m.G1
	if hq == 0 {
		dg = bv
		dh = X
		goto b4
	}
	aI = bv
	de = X
b5:
	hr = m.G1
	if hr != 0 {
		goto b6
	}
	aJ = E + 15
b7:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(aF == 1) != 0 {
		goto b8
	}
b9:
	dg = aI
	dh = aJ
b4:
	hv = m.G1
	if hv == 0 {
		goto ca
	}
cb:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(aF == 2) != 0 {
		goto cc
	}
e:
	hA = m.G1
	if hA == 0 {
		goto cd
	}
z:
	hK = m.G1
	if hK == 1 {
		j = bp
		k = A
		l = R
		n = d
		o = i
		p = w
		q = e
		r = 9
		goto a
	}
	goto ay
bS:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 20
	g3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(U)))
	g5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bq = g4
	V = g5
	c7 = g8
	c8 = g6
	c9 = g7
	goto bT
j:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = by
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = E
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	goto z
bU:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aF = hf
	goto bV
bW:
	hh = m.G0
	da = hh - 16
	m.G0 = da
	hi = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = da
	br = hi
	goto bX
bY:
	if br != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if W == 0 {
		goto e
	}
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(hk)
	if W&3 != 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if bs&31 != 26 {
		goto k
	}
	if bs&127002 == 53274 {
		goto k
	}
	if bs&131072 != 0 {
		goto ce
	}
	db = 1610612736
cf:
	bt = db
cg:
	bu = bt
	aG = W
	dc = base.B2i32(bt&67108864 == 0)
	goto bZ
k:
	hl = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bt = hl
	goto cg
ce:
	db = 1879048193
	goto cf
b0:
	if dc != 0 {
		aI = bu
		de = aG
		goto b5
	}
	aH = aG + 12
	X = E + 15
	goto b1
b2:
	m.StepsLeft = b - 1
	ho = Fn9319(m, aH, 4872, X)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		bw = aH
		bx = X
		by = 0
		goto j
	}
	bv = ho
	goto b3
b6:
	aJ = de
	goto b7
b8:
	m.StepsLeft = b - 1
	ht = Fn9227(m, aI, 4873, aJ)
	a = m.M
	b = m.StepsLeft
	df = 1
	hu = m.G1
	if hu == df {
		bw = aI
		bx = aJ
		by = df
		goto j
	}
	goto b9
ca:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+15)))
	if hw != 1 {
		goto e
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	hy = Fn10520(m, bq, V)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bw = dg
		bx = dh
		by = 2
		goto j
	}
	goto e
cd:
	m.G0 = E + 16
	goto z
aA:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&31 != 26 {
		goto A
	}
	if L&127002 == 53274 {
		goto A
	}
	if e&268435456 != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L & -131078
	ab = L
	ac = Z
	ad = aK
	ae = d
	af = aa
	ag = e
	goto d
A:
	bz = c + 8
	hM = *(*int32)(unsafe.Add(a, uint32(bz)))
	dj = hM & 1677197312
	*(*int32)(unsafe.Add(a, uint32(bz))) = dj | d&-1677197313
	ab = bz
	ac = Z
	ad = dj
	ae = d
	af = aa
	ag = e
	goto d
ch:
	*(*int32)(unsafe.Add(a, uint32(c))) = L | 131072
	ab = L
	ac = Z
	ad = aK
	ae = d
	af = aa
	ag = e
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ab = aL
	ac = bA
	ad = bB
	ae = bC
	af = bD
	ag = bE
	goto d
aE:
	hP = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF&-1677197313 | hP&1677197312
	goto aF
aG:
	hR = *(*int32)(unsafe.Add(a, _consts[29]))
	if base.B2i32(hR == 0)&i != 0 {
		goto ci
	}
cj:
	bH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bH == 0 {
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hX&8223 != 8194 {
		goto b
	}
	dq = bH
	goto aH
ci:
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	hS = *(*int32)(unsafe.Add(a, uint32(B+184)))
	do = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if hS != do {
		goto B
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B+188)))
	hU = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if hT != hU {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9966(m, B, do)
	a = m.M
	b = m.StepsLeft
B:
	bG = B + 48
	hV = *(*int32)(unsafe.Add(a, uint32(bG)))
	dp = hV - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dp
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dp
	hW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hW == 0 {
		goto ck
	}
cl:
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(B+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, B+40)
	a = m.M
	b = m.StepsLeft
	goto cl
aI:
	dr = 0
	hZ = m.G1
	if hZ == 2 {
		goto cm
	}
	ds = dr
cn:
	h6 = m.G1
	if h6 == 2 {
		goto co
	}
	dt = dr
cp:
	id = m.G1
	if id == 0 {
		goto cq
	}
	dv = ds
cr:
	bJ = c
	bK = dv
	bI = bJ
	C = bK
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	ig = m.G1
	if ig != 0 {
		goto ct
	}
	ih = *(*int32)(unsafe.Add(a, uint32(C)))
	if ih&10240 != 8192 {
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(C+68)))
	if ii != bI {
		goto c
	}
	dw = C & 3
cu:
	if dw != 0 {
		goto cv
	}
	dx = 1
cw:
	bL = 0
	ij = m.G1
	if base.B2i32(ij == bL)|base.B2i32(dt == bL) != 0 {
		goto cx
	}
	dy = bL
cy:
	if dy != 0 {
		goto cz
	}
cA:
	il = m.G1
	if il == 0 {
		goto cB
	}
c:
	iw = m.G1
	if iw == 1 {
		j = dq
		k = ac
		l = ad
		n = ae
		o = i
		p = af
		q = ag
		r = 10
		goto a
	}
	goto b
cm:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	ds = h5
	goto cn
cC:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + dA
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = C
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + dA
	goto c
co:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dt = ic
	goto cp
cq:
	du = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if du == 0 {
		goto c
	}
	dv = du
	goto cr
ct:
	dw = bI
	goto cu
cv:
	dx = ie
	goto cw
cx:
	dy = dx
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn10463(m, C)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cC
	}
	goto cA
cB:
	dz = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dz != 0 {
		bJ = C
		bK = dz
		bI = bJ
		C = bK
		goto cs
	}
	goto c
aJ:
	m.G0 = F + 16
	goto aK
}
func Fn11298(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c5, c6, c7, c8, c9, f, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, p, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, dl, dm, dn int32
	var do, dp, dq, dr, k, ds, dt, aB, V, du, dv, bx, by, aC, c, bz int32
	var aD, aE, dw, bA, aF, bB, dx, bC, dy, bD, dz, bE, bF, bG, bH, bI int32
	var bJ, bK, l, bL, W, X, aG, C, Y, aH, dA, bM, i, Z, dB, F int32
	var dC, dD, D, bN, dE, bO, dF, bP, bQ, dG, bR, aa, d, G, g, q int32
	var dH, H, dI, bS, dJ, dK, dL, dM, dN, bT, dO, dP, ab, aI, dQ, aJ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, bU, dZ, d0, bV, d1, d2, d3, d4 int32
	var d5, d6, d7, bW, d8, d9, ea, bX, eb, aK, ec, aL, aM, ed, ee, bY int32
	var ef, bZ, b0, n, eg, b1, eh, ei, ej, b2, b3, b4, I, o, ek, b5 int32
	var el, b6, em, en, b7, b8, eo, J, ep, ac, eq, b9, er, es, et, eu int32
	var ev, ad, ew, ex, ey, ez, aN, aO, K, ca, eA, eB, eC, eD, eE, eF int32
	var eG, cb, eH, eI, aP, aQ, eJ, cc, eK, eL, cd, eM, eN, eO, eP, eQ int32
	var eR, eS, ae, eT, eU, eV, ce, eW, aR, eX, aS, eY, cf, cg, eZ, e0 int32
	var aT, ch, af, ag, ah, ai, e1, ci, e2, e3, e4, e5, e6, aj, e7, e8 int32
	var e9, fa, aU, aV, L, cj, fb, fc, fd, fe, ff, fg, fh, ck, fi, fj int32
	var aW, aX, fk, cl, fl, fm, cm, fn, fo, fp, fq, fr, fs, ft, ak, fu int32
	var fv, fw, cn, fx, aY, fy, co, N, cp, j, r, cq, O, fz, aZ, fA int32
	var a0, a1, fB, fC, a2, fD, cr, al, am, fE, a3, fF, cs, P, ct, fG int32
	var a4, an, fH, a5, Q, fI, a6, cu, fJ, fK, a7, cv, fL, fM, a8, cw int32
	var fN, fO, cx, ao, fP, a9, ba, cy, fQ, fR, fS, cz, cA, cB, cC, E int32
	var s, t, fT, cD, fU, cE, fV, fW, cF, cG, fX, R, fY, fZ, cH, f0 int32
	var f1, f2, f3, f4, ap, f5, f6, f7, f8, bb, bc, S, cI, f9, ga, gb int32
	var gc, gd, ge, gf, cJ, gg, gh, bd, be, gi, cK, gj, gk, cL, gl, gm int32
	var gn, gp, gq, gr, gs, aq, gt, gu, gv, cM, gw, bf, gx, T, gy, cN int32
	var cO, gz, gA, bg, ar, bh, bi, gB, cP, gC, gD, gE, gF, gG, as, gH int32
	var gI, gJ, gK, bj, bk, U, cQ, gL, gM, gN, gO, gP, gQ, gR, cR, gS int32
	var gT, bl, bm, gU, cS, gV, gW, cT, gX, gY, gZ, g0, g1, g2, g3, at int32
	var g4, g5, g6, cU, g7, cV, au, av, aw, ax, ay, az, aA, g8, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, g9, c4, ha, u, v, w, x, y, z, A int32
	var B, hb, hc, hd, he, hf, hg, h, hh, hi, hj int32
	e = 0
	c5 = m.G1
	if c5 == 2 {
		goto m
	}
	p = l0
	bn = e
	bo = e
	bp = e
	bq = e
	br = e
	bs = e
	bt = e
	bu = e
	bv = e
	bw = e
n:
	dl = m.G1
	if dl == 2 {
		goto o
	}
	k = e
p:
	ds = m.G1
	if ds == 0 {
		goto q
	}
	aC = bn
	c = bo
	bz = bq
	aD = br
	aE = bu
r:
	dw = m.G1
	if dw == 0 {
		goto s
	}
	bE = aC
	bF = bp
	bG = aD
	bH = bs
	bI = aE
	bJ = bw
t:
	bK = bE
	l = bF
	bL = bz
	W = bG
	X = bH
	aG = bt
	C = bI
	Y = bv
	aH = bJ
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if dA == 0 {
		goto v
	}
	i = bK
	Z = bL
w:
	dB = m.G1
	if dB == 0 {
		goto x
	}
	aa = Z
	d = W
	G = X
	g = aG
	q = Y
y:
	dH = m.G1
	if dH == 0 {
		goto z
	}
	H = aa
A:
	dI = m.G1
	bS = 0
	if base.B2i32(dI == bS)|base.B2i32(k == bS) != 0 {
		goto B
	}
	aK = G
C:
	ec = m.G1
	if ec == 0 {
		b0 = H
		n = aK
		goto D
	}
	aL = H
	aM = aK
E:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	bZ = aM
G:
	b0 = aL
	n = bZ
D:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	I = i
	o = b0
I:
	ek = m.G1
	if l != 0 {
		goto J
	}
	b5 = 1
K:
	if b5 != 0 {
		goto L
	}
	b8 = l
M:
	eo = m.G1
	if eo != 0 {
		goto N
	}
	J = base.B2i32(g != 2)
O:
	ep = m.G1
	if ep == 0 {
		goto P
	}
	ac = I
Q:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(k == 3) != 0 {
		goto R
	}
	aR = ac
S:
	eX = m.G1
	if eX == 0 {
		au = aR
		av = J
		aw = o
		ax = d
		ay = n
		az = g
		aA = q
		goto d
	}
	aS = aR
T:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	af = aS
	ag = J
	ah = g
	ai = q
V:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 4) != 0 {
		goto W
	}
	aY = af
X:
	fy = m.G1
	if fy == 0 {
		au = aY
		av = ag
		aw = o
		ax = d
		ay = n
		az = ah
		aA = ai
		goto d
	}
	co = aY
	N = ag
	cp = o
	j = d
	r = n
	cq = ah
	O = ai
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	E = co
	s = cp
	t = cq
aa:
	fT = m.G1
	if N != 0 {
		goto ab
	}
	cD = 1
ac:
	if cD != 0 {
		goto ad
	}
	cG = N
ae:
	fX = m.G1
	if fX != 0 {
		goto af
	}
	R = base.B2i32(E != 2)
ag:
	fY = m.G1
	if fY == 0 {
		goto ah
	}
ai:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 6) != 0 {
		goto aj
	}
	bf = E
ak:
	gx = m.G1
	if gx == 0 {
		au = bf
		av = R
		aw = s
		ax = j
		ay = r
		az = t
		aA = O
		goto d
	}
	T = bf
al:
	gy = m.G1
	if gy == 0 {
		goto am
	}
	ar = T
	bh = R
	bi = O
an:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(k == 7) != 0 {
		goto ao
	}
	cV = ar
ap:
	au = cV
	av = bh
	aw = s
	ax = j
	ay = r
	az = t
	aA = bi
d:
	g8 = m.G1
	if g8 != 0 {
		goto aq
	}
	cW = 1
ar:
	cX = au
	cY = cW
	cZ = aw
	c0 = ax
	c1 = ay
	c2 = az
	c3 = aA
as:
	g9 = m.G1
	if g9 == 0 {
		goto at
	}
b:
	ha = m.G1
	if ha == 0 {
		goto au
	}
av:
	m.StepsLeft = b
	return
m:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 44
	c9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	de = *(*int32)(unsafe.Add(a, uint32(f)+20))
	df = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	di = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = da
	bn = dk
	bo = db
	bp = dc
	bq = dd
	br = de
	bs = df
	bt = dg
	bu = dh
	bv = di
	bw = dj
	goto n
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = B
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aH
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 44
	m.StepsLeft = b
	return
o:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	k = dr
	goto p
q:
	dt = m.G0
	aB = dt - 96
	m.G0 = aB
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(aB)+92)) = V
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	dv = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bx = dv << 2
	by = du + bx
	aC = base.B2i32(by == 0)
	c = aB
	bz = bx
	aD = V
	aE = by
	goto r
s:
	if aC != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	aF = aE - 56
	if uint32(aF) < uint32(bA) {
		goto b
	}
	bB = aF - bA
	dx = base.I32_div_s(bB, int32(28))
	if bB < -27 {
		goto b
	}
	bC = 0
	dy = *(*int32)(unsafe.Add(a, _consts[30]))
	bD = dy + 556
	dz = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	bF = bC
	bG = dz
	bH = bC
	bI = aF
	bJ = dx + 1
	goto t
v:
	bM = *(*int32)(unsafe.Add(a, uint32(C+8)))
	i = bM
	Z = base.B2i32(bM == 0)
	goto w
x:
	if Z != 0 {
		co = i
		N = l
		cp = Z
		j = W
		r = X
		cq = aG
		O = Y
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	dC = base.B2i32(F == 0)
	if F == 0 {
		cX = i
		cY = l
		cZ = F
		c0 = W
		c1 = X
		c2 = dC
		c3 = Y
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i+4)))
	D = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if D == 0 {
		goto e
	}
	if D&3 != 0 {
		goto e
	}
	if bN&31 == 5 {
		bP = D
		goto aw
	}
e:
	if bN&8192 != 0 {
		goto ax
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D+20)))
	bO = dE
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dF
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(bQ+32)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aa = F
	d = bP
	G = bR
	g = dG
	q = base.B2i32(bR == F)
	goto y
ax:
	bO = D + 12
	goto ay
z:
	if q != 0 {
		aL = aa
		aM = G
		goto E
	}
	H = (aa - G) >> 2
	goto A
B:
	dJ = m.G1
	if dJ == 2 {
		goto az
	}
	ab = i
	aI = H
aA:
	dQ = m.G1
	if dQ != 0 {
		goto aB
	}
	aJ = aI - 1
aC:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto aD
	}
	bU = 0
aE:
	if base.B2i32(dR == 0)|base.B2i32(bU == 0) != 0 {
		goto aF
	}
	bV = ab
aG:
	d1 = m.G1
	if d1 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eb = m.G1
	if eb == 1 {
		u = i
		v = l
		w = H
		x = d
		y = G
		z = g
		A = q
		B = 0
		goto a
	}
	aK = bX
	goto C
aI:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ab
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aJ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bX = 0
	goto f
az:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bT)))
	dP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ab = dO
	aI = dP
	goto aA
aB:
	aJ = aI
	goto aC
aD:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bU = dY
	goto aE
aF:
	m.StepsLeft = b - 1
	dZ = Fn7038(m, ab, aJ)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aI
	}
	bV = dZ
	goto aG
aH:
	bX = bV
	goto f
F:
	m.StepsLeft = b - 1
	ee = Fn7038(m, i, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	ef = m.G1
	if ef == bY {
		u = i
		v = l
		w = aL
		x = d
		y = aM
		z = g
		A = q
		B = bY
		goto a
	}
	bZ = ee
	goto G
H:
	if d == 2 {
		goto aJ
	}
	b1 = d + 16
	eh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ei&32 != 0 {
		goto aK
	}
	b2 = b1
aL:
	b3 = eh
	b4 = b2
aM:
	I = b4
	o = b3
	goto I
aJ:
	b3 = 4
	b4 = 16780971
	goto aM
aK:
	ej = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = ej
	goto aL
J:
	b5 = ek
	goto K
L:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(k == 2) != 0 {
		goto aN
	}
	b7 = l
aO:
	b8 = b7
	goto M
aN:
	b6 = 1
	m.StepsLeft = b - 1
	em = Fn12537(m, 17011037, 77, b6, p)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == b6 {
		u = I
		v = l
		w = o
		x = d
		y = n
		z = g
		A = q
		B = 2
		goto a
	}
	b7 = em
	goto aO
N:
	J = b8
	goto O
P:
	if J != 0 {
		aS = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	ac = c + 48
	goto Q
R:
	b9 = 0
	er = m.G1
	if er == 2 {
		goto aP
	}
	aN = p
	aO = 17004698
	K = ac
	ca = b9
aQ:
	eA = m.G1
	if eA == 2 {
		goto aR
	}
	cb = b9
aS:
	eH = m.G1
	if eH == 0 {
		goto aT
	}
	aQ = ca
aU:
	eJ = m.G1
	cc = 0
	if base.B2i32(eJ == cc)|base.B2i32(cb == cc) != 0 {
		goto aV
	}
	cd = K
aW:
	eM = m.G1
	if eM == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eW = m.G1
	if eW == 1 {
		u = ac
		v = J
		w = o
		x = d
		y = n
		z = g
		A = q
		B = 3
		goto a
	}
	aR = ce
	goto S
aP:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(ad)))
	ex = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aN = ew
	aO = ex
	K = ey
	ca = ez
	goto aQ
aY:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	ce = 0
	goto g
aR:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	cb = eG
	goto aS
aT:
	eI = m.G0
	aP = eI - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = K
	aQ = aP
	goto aU
aV:
	m.StepsLeft = b - 1
	eK = Fn12297(m, aN, aO, K)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto aY
	}
	cd = eK
	goto aW
aX:
	m.G0 = aQ + 16
	ce = cd
	goto g
U:
	cf = g + 16
	cg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eZ&32 != 0 {
		goto aZ
	}
	aT = cf
a0:
	ch = c + 80
	*(*int32)(unsafe.Add(a, uint32(ch))) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	af = c - -64
	ag = aT
	ah = ch
	ai = cg
	goto V
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	aT = e0
	goto a0
W:
	ci = 0
	e2 = m.G1
	if e2 == 2 {
		goto a1
	}
	aU = p
	aV = 17013798
	L = af
	cj = ci
a2:
	fb = m.G1
	if fb == 2 {
		goto a3
	}
	ck = ci
a4:
	fi = m.G1
	if fi == 0 {
		goto a5
	}
	aX = cj
a6:
	fk = m.G1
	cl = 0
	if base.B2i32(fk == cl)|base.B2i32(ck == cl) != 0 {
		goto a7
	}
	cm = L
a8:
	fn = m.G1
	if fn == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fx = m.G1
	if fx == 1 {
		u = af
		v = ag
		w = o
		x = d
		y = n
		z = ah
		A = ai
		B = 4
		goto a
	}
	aY = cn
	goto X
a1:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aU = e7
	aV = e8
	L = e9
	cj = fa
	goto a2
ba:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aX
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 16
	cn = 0
	goto h
a3:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	ck = fh
	goto a4
a5:
	fj = m.G0
	aW = fj - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = L
	aX = aW
	goto a6
a7:
	m.StepsLeft = b - 1
	fl = Fn12297(m, aU, aV, L)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto ba
	}
	cm = fl
	goto a8
a9:
	m.G0 = aX + 16
	cn = cm
	goto h
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(C+16)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fA&2 == 0 {
		goto bb
	}
	cr = aZ
bc:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(cr-8)))
	if am == al {
		P = al
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fE)>>12)&31 - 2 {
	case 0:
		goto bd
	default:
		P = al
	case 4:
		goto be
	}
c:
	ct = P
bf:
	fG = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(fG+32)))
	an = 0
	fH = m.G0
	a5 = fH - 16
	if 174 < uint32(a4) {
		goto bg
	}
	Q = a4
bh:
	if Q == 0 {
		a9 = an
		goto i
	}
	fI = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(fI) <= uint32(Q) {
		a9 = an
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a6
	cu = a6 + 20
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+16))))
	if fJ&1 == 0 {
		goto bi
	}
	a7 = cu
bj:
	cv = int32(uint32(Q) >> 9)
	fL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(fL) <= uint32(cv) {
		ao = an
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(fM+cv<<2)))
	if a8 == 0 {
		ao = an
		goto j
	}
	cw = a8 + 20
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	if fN&1 == 0 {
		goto bk
	}
	cx = cw
bl:
	ao = cx + Q&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a5 + 12
	if ao == 0 {
		goto bm
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	a9 = fP
i:
	ba = a9
bn:
	if j == 2 {
		goto bo
	}
	cy = j + 16
	fQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fR&32 != 0 {
		goto bp
	}
	cz = cy
bq:
	cA = fQ
	cB = cz
br:
	if ba != 0 {
		goto bs
	}
	cC = 2
bt:
	E = cC
	s = cB
	t = cA
	goto aa
bb:
	a0 = aZ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0-8)))
	if a1 != 0 {
		goto bv
	}
bw:
	fC = *(*int32)(unsafe.Add(a, uint32(a0-4)))
	a2 = fC & -4
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if fD&2 == 0 {
		a0 = a2
		goto bu
	}
	cr = a2
	goto bc
bv:
	fB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fB&126976 == 24576 {
		P = a1
		goto c
	}
	goto bw
bd:
	a3 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a3 == 0 {
		P = al
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fF&126976 == 24576 {
		goto bx
	}
	cs = 0
by:
	P = cs
	goto c
be:
	ct = am
	goto bf
bx:
	cs = a3
	goto by
bg:
	Q = int32(uint32(a4) >> 4)
	goto bh
bi:
	fK = *(*int32)(unsafe.Add(a, uint32(cu)))
	a7 = fK
	goto bj
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = fO
	goto bl
bm:
	ba = 0
	goto bn
bo:
	cA = 4
	cB = 16780971
	goto br
bp:
	fS = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fS
	goto bq
bs:
	cC = ba
	goto bt
ab:
	cD = fT
	goto ac
ad:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(k == 5) != 0 {
		goto bz
	}
	cF = N
bA:
	cG = cF
	goto ae
bz:
	cE = 1
	m.StepsLeft = b - 1
	fV = Fn12537(m, 17011037, 77, cE, p)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cE {
		u = E
		v = N
		w = s
		x = j
		y = r
		z = t
		A = O
		B = 5
		goto a
	}
	cF = fV
	goto bA
af:
	R = cG
	goto ag
ah:
	if R != 0 {
		T = E
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto ai
aj:
	cH = 0
	f0 = m.G1
	if f0 == 2 {
		goto bB
	}
	bb = p
	bc = 17004698
	S = c
	cI = cH
bC:
	f9 = m.G1
	if f9 == 2 {
		goto bD
	}
	cJ = cH
bE:
	gg = m.G1
	if gg == 0 {
		goto bF
	}
	be = cI
bG:
	gi = m.G1
	cK = 0
	if base.B2i32(gi == cK)|base.B2i32(cJ == cK) != 0 {
		goto bH
	}
	cL = S
bI:
	gl = m.G1
	if gl == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gw = m.G1
	if gw == 1 {
		u = E
		v = R
		w = s
		x = j
		y = r
		z = t
		A = O
		B = 6
		goto a
	}
	bf = cM
	goto ak
bB:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 16
	f4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bb = f5
	bc = f6
	S = f7
	cI = f8
	goto bC
bK:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bb
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = be
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 16
	cM = 0
	goto k
bD:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cJ = gf
	goto bE
bF:
	gh = m.G0
	bd = gh - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = S
	be = bd
	goto bG
bH:
	m.StepsLeft = b - 1
	gj = Fn12297(m, bb, bc, S)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bK
	}
	cL = gj
	goto bI
bJ:
	m.G0 = be + 16
	cM = cL
	goto k
am:
	cN = T + 16
	cO = *(*int32)(unsafe.Add(a, uint32(T+12)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if gz&32 != 0 {
		goto bL
	}
	bg = cN
bM:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	ar = c + 16
	bh = bg
	bi = cO
	goto an
bL:
	gA = *(*int32)(unsafe.Add(a, uint32(cN)))
	bg = gA
	goto bM
ao:
	cP = 0
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	bj = p
	bk = 17013798
	U = ar
	cQ = cP
bO:
	gL = m.G1
	if gL == 2 {
		goto bP
	}
	cR = cP
bQ:
	gS = m.G1
	if gS == 0 {
		goto bR
	}
	bm = cQ
bS:
	gU = m.G1
	cS = 0
	if base.B2i32(gU == cS)|base.B2i32(cR == cS) != 0 {
		goto bT
	}
	cT = U
bU:
	gX = m.G1
	if gX == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g7 = m.G1
	if g7 == 1 {
		u = ar
		v = bh
		w = s
		x = j
		y = r
		z = t
		A = bi
		B = 7
		goto a
	}
	cV = cU
	goto ap
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(as)))
	gI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bj = gH
	bk = gI
	U = gJ
	cQ = gK
	goto bO
bW:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bj
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bm
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 16
	cU = 0
	goto l
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cR = gR
	goto bQ
bR:
	gT = m.G0
	bl = gT - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = U
	bm = bl
	goto bS
bT:
	m.StepsLeft = b - 1
	gV = Fn12297(m, bj, bk, U)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto bW
	}
	cT = gV
	goto bU
bV:
	m.G0 = bm + 16
	cU = cT
	goto l
aq:
	cW = av
	goto ar
at:
	c4 = aH - 1
	if c4 != 0 {
		bK = cX
		l = cY
		bL = cZ
		W = c0
		X = c1
		aG = c2
		C = C - 28
		Y = c3
		aH = c4
		goto u
	}
	goto b
au:
	m.G0 = c + 96
	goto av
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ch, ci, cj, ck, cl, h, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, i, d, w, av, E, K, bi, aw, bj, S, T, ax, cy int32
	var cz, cA, cB, cC, cD, cE, k, cF, cG, bk, U, e, cH, ay, bl, cI int32
	var bm, az, bn, cJ, cK, aA, L, aB, cL, bo, aC, cM, cN, cO, cP, cQ int32
	var bp, cR, cS, F, bq, cT, cU, cV, cW, cX, cY, cZ, aD, c0, br, V int32
	var bs, c1, W, c2, bt, c3, c4, aE, c5, N, bu, c6, c7, aF, c8, c9 int32
	var bv, da, bw, db, bx, by, bz, dc, dd, de, df, dg, dh, bA, di, dj int32
	var dk, aG, dl, X, dm, bB, bC, bD, aH, aI, dn, bE, bF, aJ, aK, aL int32
	var do, dp, bG, bH, B, c, g, x, dq, bI, dr, bJ, aM, aN, Y, aO int32
	var f, ds, Z, dt, aP, du, bK, dv, bL, O, dw, bM, P, v, dx, dy int32
	var dz, dA, bN, bO, aa, dB, aQ, aR, ab, C, y, G, dC, dD, dE, Q int32
	var dF, ac, dG, dH, dI, dJ, bP, D, dK, bQ, dL, dM, ad, aS, dN, dO int32
	var dP, bR, bS, bT, dQ, dR, dS, bU, bV, aT, ae, af, dT, bW, aU, H int32
	var I, ag, dU, ah, dV, dW, dX, dY, bX, z, dZ, ai, d0, d1, d2, d3 int32
	var bY, J, d4, d5, bZ, b0, b1, aV, aW, aX, aY, aj, d6, b2, b3, b4 int32
	var b5, b6, d7, b7, ak, al, am, R, an, d8, b8, aZ, a0, a1, a2, d9 int32
	var ea, ao, ap, eb, ec, ed, b9, ca, a3, a4, aq, ee, ef, ar, as, eg int32
	var eh, ei, a5, a6, a7, at, a8, a9, ba, bb, ej, cb, cc, ek, el, em int32
	var en, eo, bc, ep, eq, er, au, bd, be, es, et, eu, ev, ew, ex, ey int32
	var bf, ez, cd, eA, eB, bg, eC, ce, eD, eE, cf, cg, eF, eG, eH, eI int32
	var eJ, eK, bh, eL, eM, eN, eO, eP, l, n, o, p, q, r, s, t int32
	var u, eQ, eR, eS, eT, eU, eV, j, eW, eX, eY int32
	A = 0
	ch = m.G1
	if ch == 2 {
		goto j
	}
	i = l0
	d = l1
	w = l2
	av = l3
	E = l4
	K = l5
	bi = A
	aw = A
	bj = A
	S = A
	T = A
	ax = A
k:
	cy = m.G1
	if cy == 2 {
		goto l
	}
	k = A
m:
	cF = m.G1
	if cF == 0 {
		goto n
	}
	U = bi
	e = bj
o:
	cH = m.G1
	if cH == 0 {
		goto p
	}
	aA = U
	L = aw
	aB = ax
q:
	cL = m.G1
	bo = 0
	if base.B2i32(cL == bo)|base.B2i32(k == bo) != 0 {
		goto r
	}
	X = aB
s:
	dm = m.G1
	if dm == 0 {
		goto t
	}
	bD = aA
	aH = L
	aI = X
u:
	dn = m.G1
	if dn == 0 {
		goto v
	}
	aJ = bD
	aK = aH
	aL = aI
d:
	do = m.G1
	if do != 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = dp
	bH = 1
x:
	B = aJ
	c = bG
	g = aL
	x = bH
e:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	Y = w
	aO = x
	f = T
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	Z = Y
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	bL = Z
D:
	O = bL
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	P = B
	v = aO
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ab = i
	C = d
	y = O
	G = P
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
	Q = ab
K:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	ac = Q
M:
	dG = m.G1
	if dG|ac != 0 {
		goto N
	}
	D = c >> 1
O:
	dK = m.G1
	if dK == 0 {
		goto P
	}
	ad = ac
	aS = v
Q:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	bR = ad
	bS = D
	bT = aS
U:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	bU = bS
	bV = bT
W:
	aT = bR
	ae = bU
	af = bV
X:
	dT = m.G1
	if dT == 0 {
		goto Y
	}
	bW = aT
	aU = ae
	H = y
	I = G
	ag = af
Z:
	dU = m.G1
	if dU != 0 {
		goto aa
	}
	ah = base.B2i32(c&1 == 0)
ab:
	dV = m.G1
	if ah|dV != 0 {
		goto ac
	}
	z = c >> 1
ad:
	dZ = m.G1
	if dZ != 0 {
		goto ae
	}
	ai = base.B2i32(f&1 == 0)
af:
	d0 = m.G1
	if ai|d0 != 0 {
		goto ag
	}
	J = f >> 1
ah:
	d4 = m.G1
	if d4 == 0 {
		goto ai
	}
	b0 = ai
	b1 = I
aj:
	aV = b0
	aW = z
	aX = H
	aY = b1
	aj = J
ak:
	d6 = m.G1
	if d6 == 0 {
		goto al
	}
	b2 = aV
	b3 = aW
	b4 = aX
	b5 = aY
	b6 = aj
am:
	d7 = m.G1
	if d7 != 0 {
		goto an
	}
	b7 = -1
ao:
	ak = b2
	al = b3
	am = b4
	R = b7
	an = b6
b:
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	b8 = ak
	aZ = al
	a0 = am
	a1 = R
	a2 = an
aq:
	d9 = m.G1
	if d9 == 0 {
		goto ar
	}
	ao = b8
	ap = aZ
as:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
au:
	ed = m.G1
	if ed == 0 {
		goto av
	}
	b9 = ao
	ca = ap
	a3 = a0
	a4 = a1
	aq = a2
aw:
	ee = m.G1
	if ee == 0 {
		goto ax
	}
	ar = b9
	as = ca
ay:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(k == 8) != 0 {
		goto az
	}
aA:
	ei = m.G1
	if ei == 0 {
		goto aB
	}
	a5 = ar
	a6 = as
	a7 = a3
	at = a4
	a8 = aq
	a9 = c
	ba = f
	bb = g
f:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(k == 9) != 0 {
		goto aC
	}
aD:
	eP = m.G1
	if eP == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 48
	cl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = cm
	d = cx
	w = cn
	av = co
	E = cp
	K = cq
	bi = cr
	aw = cs
	bj = ct
	S = cu
	T = cv
	ax = cw
	goto k
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = u
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 48
	m.StepsLeft = b
	return 0
l:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	k = cE
	goto m
n:
	cG = m.G0
	bk = cG - 48
	m.G0 = bk
	U = base.B2i32(d <= 0)
	e = bk
	goto o
p:
	if U != 0 {
		bD = U
		aH = aw
		aI = ax
		goto u
	}
	ay = 2
	bl = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ay)%32)+w-4)))
	cI = m.G0
	bm = 16
	az = cI - bm
	m.G0 = az
	m.StepsLeft = b - 1
	bn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bn
	cJ = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	cK = Fn10683(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + bm
	if cK == 0 {
		aJ = d
		aK = bl
		aL = ay
		goto d
	}
	aA = d
	L = bl
	aB = ay
	goto q
r:
	aC = 0
	cM = m.G1
	if cM == 2 {
		goto aF
	}
	F = L
	bq = aC
aG:
	cT = m.G1
	if cT == 2 {
		goto aH
	}
	aD = aC
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	V = bq
	bs = aC
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	W = V
aM:
	c2 = m.G1
	bt = 0
	if base.B2i32(c2 == bt)|base.B2i32(aD == bt) != 0 {
		goto aN
	}
	aE = F
aO:
	c5 = m.G1
	if c5 == 0 {
		goto aP
	}
	N = aE
	bu = W
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	aF = bu
aS:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(aD == 1) != 0 {
		goto aT
	}
	bw = N
aU:
	db = m.G1
	if db == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dl = m.G1
	if dl == 1 {
		l = i
		n = d
		o = w
		p = aA
		q = L
		r = S
		s = T
		t = aB
		u = 0
		goto a
	}
	X = aG
	goto s
aF:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bp)))
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	F = cR
	bq = cS
	goto aG
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bz
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = by
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aG = 0
	goto c
aH:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aD = cZ
	goto aI
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	V = br
	bs = br & 32768
	goto aK
aL:
	if bs != 0 {
		N = F
		bu = V
		goto aQ
	}
	W = int32(uint32(V)>>16) & 15
	goto aM
aN:
	m.StepsLeft = b - 1
	c3 = Fn5876(m, F, W)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bx = F
		by = W
		bz = 0
		goto g
	}
	aE = c3
	goto aO
aP:
	aG = aE
	goto c
aR:
	c7 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aF = c7
	goto aS
aT:
	m.StepsLeft = b - 1
	c9 = Fn5876(m, N, aF)
	a = m.M
	b = m.StepsLeft
	bv = 1
	da = m.G1
	if da == bv {
		bx = N
		by = aF
		bz = bv
		goto g
	}
	bw = c9
	goto aU
aV:
	aG = bw
	goto c
t:
	bB = d - 1
	if bB != 0 {
		aJ = bB
		aK = L
		aL = X
		goto d
	}
	bC = 0
	B = bC
	c = 2
	g = X
	x = bC
	goto e
v:
	bE = 0
	if !(d < bE) {
		bF = 2
		B = bE
		c = bF
		g = bF
		x = 0
		goto e
	}
	a5 = i
	a6 = d
	a7 = w
	at = d
	a8 = aH
	a9 = S
	ba = T
	bb = aI
	goto f
w:
	bG = S
	bH = aK
	goto x
y:
	if uint32(B) <= uint32(x) {
		goto aW
	}
	bI = x << 2
	dr = *(*int32)(unsafe.Add(a, uint32(bI+w)))
	bJ = x + 1
	aM = bI
	aN = dr
aX:
	if bJ != B {
		a5 = i
		a6 = d
		a7 = w
		at = B
		a8 = aM
		a9 = c
		ba = aN
		bb = g
		goto f
	}
	Y = base.B2i32(g == 2)
	aO = aM
	f = aN
	goto z
aW:
	bJ = x
	aM = x
	aN = 2
	goto aX
A:
	if Y != 0 {
		O = Y
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	Z = e + 44
	goto B
C:
	aP = 0
	m.StepsLeft = b - 1
	du = Fn4375(m, g, Z, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dv = m.G1
	if dv == bK {
		l = i
		n = d
		o = Z
		p = B
		q = aO
		r = c
		s = f
		t = g
		u = bK
		goto a
	}
	bL = du
	goto D
F:
	bM = 0
	P = bM
	v = bM
	goto G
H:
	switch d {
	case 0:
		goto aY
	case 1:
	case 2:
		goto aZ
	default:
		aV = i
		aW = d
		aX = O
		aY = P
		aj = v
		goto ak
	}
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	dA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bN = dz + dA<<2
	if bN == 0 {
		aQ = P
		aR = -1
		goto h
	}
	bO = bN - 56
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(bO) < uint32(aa) {
		aQ = aa
		aR = 0
		goto h
	}
	dB = base.I32_div_s(bO-aa, int32(28))
	aQ = aa
	aR = dB + 1
h:
	ab = e + 40
	C = aR - E
	y = e + 36
	G = aQ
	goto I
aZ:
	dy = base.B2i32(f != 2)
	if f != 2 {
		bW = i
		aU = dy
		H = O
		I = P
		ag = v
		goto Z
	}
	goto a0
aY:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	ak = i
	al = d
	am = O
	R = av + E
	an = v
	goto b
J:
	m.StepsLeft = b - 1
	dD = Fn8471(m, c, ab, y, C, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		l = ab
		n = C
		o = y
		p = G
		q = v
		r = c
		s = f
		t = g
		u = 2
		goto a
	}
	Q = dD
	goto K
L:
	switch Q {
	case 0:
	default:
		bR = Q
		bS = C
		bT = v
		goto U
	case 2:
		b2 = Q
		b3 = C
		b4 = y
		b5 = G
		b6 = v
		goto am
	}
	ac = base.B2i32(c&1 == 0)
	goto M
N:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 3) != 0 {
		goto a1
	}
	bP = C
a2:
	D = bP
	goto O
a1:
	m.StepsLeft = b - 1
	dI = Fn7322(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		l = ac
		n = C
		o = y
		p = G
		q = v
		r = c
		s = f
		t = g
		u = 3
		goto a
	}
	bP = dI
	goto a2
P:
	bQ = -1
	dL = base.B2i32(0 <= D)
	if 0 <= D {
		aT = dL
		ae = D
		af = bQ
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = dM
	aS = bQ
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, ad, 16969234, e)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		l = ad
		n = D
		o = y
		p = G
		q = aS
		r = c
		s = f
		t = g
		u = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bU = dS
	bV = dR
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	ak = aT
	al = ae
	am = y
	R = ae + E
	an = af
	goto b
aa:
	ah = bW
	goto ab
ac:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 5) != 0 {
		goto a3
	}
	bX = aU
a4:
	z = bX
	goto ad
a3:
	m.StepsLeft = b - 1
	dX = Fn7322(m, c)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		l = ah
		n = aU
		o = H
		p = I
		q = ag
		r = c
		s = f
		t = g
		u = 5
		goto a
	}
	bX = dX
	goto a4
ae:
	ai = ah
	goto af
ag:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(k == 6) != 0 {
		goto a5
	}
	bY = ag
a6:
	J = bY
	goto ah
a5:
	m.StepsLeft = b - 1
	d2 = Fn7322(m, f)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		l = ai
		n = z
		o = H
		p = I
		q = ag
		r = c
		s = f
		t = g
		u = 6
		goto a
	}
	bY = d2
	goto a6
ai:
	d5 = base.B2i32(z < 0)
	if z < 0 {
		b8 = d5
		aZ = z
		a0 = H
		a1 = I
		a2 = J
		goto aq
	}
	bZ = base.B2i32(J < 0)
	if J < 0 {
		b9 = bZ
		ca = z
		a3 = H
		a4 = I
		aq = J
		goto aw
	}
	b0 = bZ
	b1 = z + E
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	ak = aV
	al = aW
	am = aX
	R = aY
	an = aj
	goto b
an:
	b7 = b5
	goto ao
ap:
	m.G0 = e + 48
	m.StepsLeft = b
	return R
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aZ
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = ea
	ap = e + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16969234, ap)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = ao
		n = ap
		o = a0
		p = a1
		q = a2
		r = c
		s = f
		t = g
		u = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = ef
	as = e + 32
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16969277, as)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = ar
		n = as
		o = a3
		p = a4
		q = aq
		r = c
		s = f
		t = g
		u = 8
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cb = 0
	cc = 2
	ek = m.G1
	if ek == cc {
		goto a7
	}
	au = at
	bd = cb
	be = cc
a8:
	es = m.G1
	if es == 2 {
		goto a9
	}
	bf = cb
ba:
	ez = m.G1
	cd = 0
	if base.B2i32(ez == cd)|base.B2i32(bf == cd) != 0 {
		goto bb
	}
	bg = au
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(bf == 1) != 0 {
		goto bd
	}
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
bg:
	eO = m.G1
	if eO == 1 {
		l = a5
		n = a6
		o = a7
		p = at
		q = a8
		r = a9
		s = ba
		t = bb
		u = 9
		goto a
	}
	goto aD
a7:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bc)))
	eq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	au = ep
	bd = eq
	be = er
	goto a8
i:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cg
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = be
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	goto bg
a9:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bf = ey
	goto ba
bb:
	m.StepsLeft = b - 1
	eA = Fn10703(m, au, bd, be)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		cf = au
		cg = 0
		goto i
	}
	bg = eA
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5130(m, bg)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eD = m.G1
	if eD == ce {
		cf = bg
		cg = ce
		goto i
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11365(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aB, aC, aD, aE, aF, aG, aH, af, aI, aJ, aK, aL, aM, aN, aO int32
	var e, aP, ag, y, d, ah, aQ, ai, aR, z, A, aS, aj, aT, aU, h int32
	var aV, ak, aW, B, C, aX, aY, al, aZ, i, a0, am, a1, D, E, a2 int32
	var a3, a4, j, a5, an, a6, F, G, a7, a8, a9, k, ba, ao, bb, H int32
	var I, bc, bd, be, l, bf, ap, bg, J, K, bh, bi, bj, n, bk, aq int32
	var bl, L, N, bm, bn, bo, o, bp, ar, bq, O, P, br, bs, bt, p int32
	var bu, as, bv, Q, R, bw, bx, by, q, bz, at, bA, S, T, bB, bC int32
	var bD, r, bE, au, bF, U, V, bG, bH, bI, s, bJ, av, bK, W, X int32
	var bL, bM, bN, t, bO, aw, bP, Y, Z, bQ, ax, bR, bS, u, bT, ay int32
	var bU, aa, ab, bV, bW, bX, v, bY, az, bZ, ac, ad, b0, b1, b2, ae int32
	var b3, c, b4, w, b5, b6, f, g, b7, b8, b9, ca, cb, aA, cc, cd int32
	var ce, cf, cg int32
	x = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	af = x
e:
	aI = m.G1
	if aI == 2 {
		goto f
	}
	e = x
g:
	aP = m.G1
	if aP == 0 {
		goto h
	}
	y = l0
	d = af
	ah = x
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	ai = y
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	A = d
m:
	aS = m.G1
	aj = 0
	if base.B2i32(aS == aj)|base.B2i32(e == aj) != 0 {
		goto n
	}
	h = A
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	ak = h
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	C = ak
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = C
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	am = i
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	E = am
y:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	j = E
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	an = j
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	G = an
E:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	k = G
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	ao = k
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	I = ao
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	l = I
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	ap = l
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	K = ap
Q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	n = K
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	aq = n
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = aq
W:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	o = N
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	ar = o
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	P = ar
ac:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	p = P
ae:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	as = p
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	R = as
ai:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	q = R
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
	at = q
am:
	bA = m.G1
	if bA == 0 {
		goto an
	}
	T = at
ao:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
	r = T
aq:
	bE = m.G1
	if bE == 0 {
		goto ar
	}
	au = r
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	V = au
au:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	s = V
aw:
	bJ = m.G1
	if bJ == 0 {
		goto ax
	}
	av = s
ay:
	bK = m.G1
	if bK == 0 {
		goto az
	}
	X = av
aA:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	t = X
aC:
	bO = m.G1
	if bO == 0 {
		goto aD
	}
	aw = t
aE:
	bP = m.G1
	if bP == 0 {
		goto aF
	}
	Z = aw
aG:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 12) != 0 {
		goto aH
	}
	u = Z
aI:
	bT = m.G1
	if bT == 0 {
		goto aJ
	}
	ay = u
aK:
	bU = m.G1
	if bU == 0 {
		goto aL
	}
	ab = ay
aM:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 13) != 0 {
		goto aN
	}
	v = ab
aO:
	bY = m.G1
	if bY == 0 {
		goto aP
	}
	az = v
aQ:
	bZ = m.G1
	if bZ == 0 {
		goto aR
	}
	ad = az
aS:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
	ae = ad
aU:
	b3 = m.G1
	if b3 == 0 {
		goto aV
	}
aW:
	c = ae
a:
	b4 = m.G1
	if b4 == 0 {
		goto aX
	}
	w = c
c:
	b5 = m.G1
	if b5 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	af = aH
	goto e
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = g
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aA
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = f
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aA
	m.StepsLeft = b
	return 0
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	e = aO
	goto g
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = ag
	d = 0
	ah = base.B2i32(base.I32_popcnt(ag) != 1)
	goto i
j:
	if ah != 0 {
		w = d
		goto c
	}
	ai = base.I32_ctz(y)
	goto k
l:
	switch ai {
	case 0:
	case 1:
		ak = d
		goto q
	case 2:
		am = d
		goto w
	case 3:
		an = d
		goto C
	case 4:
		ao = d
		goto I
	case 5:
		ap = d
		goto O
	case 6:
		aq = d
		goto U
	default:
		w = d
		goto c
	case 8:
		as = d
		goto ag
	case 9:
		at = d
		goto am
	case 14:
		az = d
		goto aQ
	case 16:
		ar = d
		goto aa
	case 17:
		au = d
		goto as
	case 18:
		av = d
		goto ay
	case 19:
		aw = d
		goto aE
	case 20:
		ay = d
		goto aK
	}
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	if z != 0 {
		c = z
		goto a
	}
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	aT = Fn9860(m, 16877394, 4)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		f = A
		g = 0
		goto b
	}
	h = aT
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[74])) = h
	c = h
	goto a
r:
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	if B != 0 {
		c = B
		goto a
	}
	C = B
	goto s
t:
	m.StepsLeft = b - 1
	aY = Fn9860(m, 16804004, 5)
	a = m.M
	b = m.StepsLeft
	al = 1
	aZ = m.G1
	if aZ == al {
		f = C
		g = al
		goto b
	}
	i = aY
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[75])) = i
	c = i
	goto a
x:
	D = *(*int32)(unsafe.Add(a, _consts[76]))
	if D != 0 {
		c = D
		goto a
	}
	E = D
	goto y
z:
	m.StepsLeft = b - 1
	a3 = Fn9860(m, 16893927, 3)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		f = E
		g = 2
		goto b
	}
	j = a3
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[76])) = j
	c = j
	goto a
D:
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	if F != 0 {
		c = F
		goto a
	}
	G = F
	goto E
F:
	m.StepsLeft = b - 1
	a8 = Fn9860(m, 16850424, 4)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = G
		g = 3
		goto b
	}
	k = a8
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[77])) = k
	c = k
	goto a
J:
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	if H != 0 {
		c = H
		goto a
	}
	I = H
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn9860(m, 16838122, 6)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		f = I
		g = 4
		goto b
	}
	l = bd
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[78])) = l
	c = l
	goto a
P:
	J = *(*int32)(unsafe.Add(a, _consts[79]))
	if J != 0 {
		c = J
		goto a
	}
	K = J
	goto Q
R:
	m.StepsLeft = b - 1
	bi = Fn9860(m, 16850299, 6)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = K
		g = 5
		goto b
	}
	n = bi
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[79])) = n
	c = n
	goto a
V:
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	if L != 0 {
		c = L
		goto a
	}
	N = L
	goto W
X:
	m.StepsLeft = b - 1
	bn = Fn9860(m, 16838051, 8)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		f = N
		g = 6
		goto b
	}
	o = bn
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[80])) = o
	c = o
	goto a
ab:
	O = *(*int32)(unsafe.Add(a, _consts[81]))
	if O != 0 {
		c = O
		goto a
	}
	P = O
	goto ac
ad:
	m.StepsLeft = b - 1
	bs = Fn9860(m, 16873562, 5)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = P
		g = 7
		goto b
	}
	p = bs
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[81])) = p
	c = p
	goto a
ah:
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	if Q != 0 {
		c = Q
		goto a
	}
	R = Q
	goto ai
aj:
	m.StepsLeft = b - 1
	bx = Fn9860(m, 16850306, 6)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		f = R
		g = 8
		goto b
	}
	q = bx
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[82])) = q
	c = q
	goto a
an:
	S = *(*int32)(unsafe.Add(a, _consts[83]))
	if S != 0 {
		c = S
		goto a
	}
	T = S
	goto ao
ap:
	m.StepsLeft = b - 1
	bC = Fn9860(m, 16838060, 8)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		f = T
		g = 9
		goto b
	}
	r = bC
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[83])) = r
	c = r
	goto a
at:
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	if U != 0 {
		c = U
		goto a
	}
	V = U
	goto au
av:
	m.StepsLeft = b - 1
	bH = Fn9860(m, 16845492, 12)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		f = V
		g = 10
		goto b
	}
	s = bH
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[84])) = s
	c = s
	goto a
az:
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	if W != 0 {
		c = W
		goto a
	}
	X = W
	goto aA
aB:
	m.StepsLeft = b - 1
	bM = Fn9860(m, 16893747, 10)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = X
		g = 11
		goto b
	}
	t = bM
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[85])) = t
	c = t
	goto a
aF:
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	if Y != 0 {
		c = Y
		goto a
	}
	Z = Y
	goto aG
aH:
	ax = 12
	m.StepsLeft = b - 1
	bR = Fn9860(m, 16858419, ax)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ax
		goto b
	}
	u = bR
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[86])) = u
	c = u
	goto a
aL:
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	if aa != 0 {
		c = aa
		goto a
	}
	ab = aa
	goto aM
aN:
	m.StepsLeft = b - 1
	bW = Fn9860(m, 16901711, 15)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = ab
		g = 13
		goto b
	}
	v = bW
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[87])) = v
	c = v
	goto a
aR:
	ac = *(*int32)(unsafe.Add(a, _consts[88]))
	if ac != 0 {
		c = ac
		goto a
	}
	ad = ac
	goto aS
aT:
	m.StepsLeft = b - 1
	b1 = Fn9860(m, 16868578, 6)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = ad
		g = 14
		goto b
	}
	ae = b1
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[88])) = ae
	goto aW
aX:
	if c&1 == 0 {
		w = c
		goto c
	}
	m.StepsLeft = b
	return c<<8 | 14
aY:
	m.StepsLeft = b - 1
	b6 = Fn9868(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return b6
}
func Fn11990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, bL, bM, bN, bO, bP, g, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, e, k, b, a0, a1, ay, R, S, T, U, V, W int32
	var X, b3, b4, b5, b6, b7, b8, b9, l, ca, a2, a3, c, az, cb, a4 int32
	var a5, cc, cd, J, ce, Y, cf, cg, ch, Z, aa, ab, ac, ci, a6, cj int32
	var a7, a8, a9, ba, ck, cl, aA, bb, cm, bc, bd, cn, be, co, ad, ae int32
	var af, ag, ah, o, p, q, r, cp, ai, cq, cr, f, cs, bf, bg, ct int32
	var bh, aB, n, K, s, cu, bi, cv, cw, cx, cy, t, cz, aC, bj, bk int32
	var cA, bl, bm, bn, bo, cB, Q, L, aj, aD, cC, bp, cD, ak, al, cE int32
	var cF, cG, bq, cH, br, cI, cJ, am, an, ao, ap, cK, aE, cL, cM, cN int32
	var cO, cP, N, cQ, cR, cS, cT, cU, cV, aq, aF, aG, aH, aI, bs, cW int32
	var cX, cY, cZ, c0, c1, c2, bt, c3, bu, u, bv, c4, c5, aJ, bw, bx int32
	var ar, c6, by, c7, c8, bz, v, c9, da, db, dc, dd, de, df, dg, O int32
	var dh, di, dj, bA, dk, bB, aK, aL, aM, aN, dl, dm, as, at, au, dn int32
	var bC, do, dp, dq, dr, ds, av, dt, du, dv, dw, aw, aO, aP, aQ, dx int32
	var dy, dz, dA, dB, dC, dD, dE, bD, dF, dG, bE, dH, dI, dJ, dK, dL int32
	var dM, dN, ax, dO, dP, dQ, bF, dR, aR, dS, aS, aT, aU, aV, aW, aX int32
	var aY, dT, bG, dU, dV, dW, dX, dY, dZ, d0, bH, d1, d2, d3, d4, d5 int32
	var d6, d7, bI, d8, d9, P, aZ, ea, bJ, eb, ec, ed, ee, ef, eg, eh int32
	var ei, bK, ej, ek, el, em, en, eo, ep, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, eq, er, es, et, eu, ev, h, ew, ex, ey int32
	var i, ez, eA, eB, eC, eD, eE int64
	_ = eb
	j = 0
	bL = m.G1
	if bL == 2 {
		goto g
	}
	e = l0
	k = l1
	b = l2
	a0 = j
	a1 = j
	ay = j
	R = j
	S = j
	T = j
	U = j
	V = j
	W = j
	X = j
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	l = j
j:
	ca = m.G1
	if ca == 0 {
		goto k
	}
	c = a0
	az = a1
l:
	cb = m.G1
	a4 = 0
	if base.B2i32(cb == a4)|base.B2i32(l == a4) != 0 {
		goto m
	}
	J = ay
n:
	ce = m.G1
	if ce != 0 {
		goto o
	}
	Y = base.B2i32(J == 0)
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	Z = Y
	aa = J
	ab = R
	ac = S
r:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a7 = Z
	a8 = aa
	a9 = ab
	ba = ac
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	ad = a7
	ae = a8
	af = a9
	ag = ba
	ah = T
	o = U
	p = V
	q = W
	r = X
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	f = ae
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	aB = ad
	n = af
	K = ag
	s = ah
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
	Q = k
	L = aB
	aj = n
	aD = K
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
	ak = aj
	al = aD
E:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	am = Q
	an = ak
	ao = al
	ap = s
I:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
	bB = am
K:
	aK = an
	aL = ao
	aM = ap
	aN = bB
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	as = e
	at = aN
	au = b
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	aR = as
P:
	dS = m.G1
	if dS == 0 {
		goto Q
	}
	aS = aR
	aT = at
	aU = au
	aV = L
	aW = aK
	aX = aL
	aY = aM
c:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 6) != 0 {
		goto R
	}
S:
	ep = m.G1
	if ep == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 52
	bP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bQ
	k = b2
	b = bR
	a0 = bS
	a1 = bT
	ay = bU
	R = bV
	S = bW
	T = bX
	U = bY
	V = bZ
	W = b0
	X = b1
	goto h
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = I
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 52
	m.StepsLeft = d
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	l = b9
	goto j
k:
	a2 = m.G0
	a3 = a2 - 112
	m.G0 = a3
	c = a3
	az = a2
	goto l
m:
	a5 = 1
	m.StepsLeft = d - 1
	cc = Fn11978(m, e, k, a5)
	a = m.M
	d = m.StepsLeft
	cd = m.G1
	if cd == a5 {
		w = e
		x = k
		y = b
		z = az
		A = ay
		B = R
		C = S
		D = T
		E = U
		F = V
		G = W
		H = X
		I = 0
		goto a
	}
	J = cc
	goto n
o:
	Y = az
	goto p
q:
	if Y != 0 {
		a7 = Y
		a8 = J
		a9 = R
		ba = S
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(J+12)))
	Z = e + 4
	aa = ch
	ab = e + 276
	ac = cg
	goto r
s:
	m.StepsLeft = d - 1
	Fn11531(m, Z, ab, ac, aa, 295)
	a = m.M
	d = m.StepsLeft
	a6 = 1
	cj = m.G1
	if cj == a6 {
		w = e
		x = k
		y = b
		z = Z
		A = aa
		B = ab
		C = ac
		D = T
		E = U
		F = V
		G = W
		H = X
		I = a6
		goto a
	}
	goto t
v:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if cl == 134 {
		goto U
	}
	aA = 0
V:
	bb = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bb != 0 {
		goto W
	}
X:
	bc = aA | 256
Y:
	bd = e + 28
	cn = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cn + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	ad = be
	ae = bc
	af = co
	ag = c + 56
	ah = c + 48
	o = c + 40
	p = c + 32
	q = c + 24
	r = c + 16
	goto w
U:
	aA = 32
	goto V
W:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cm != 12 {
		bc = aA
		goto Y
	}
	goto X
x:
	ai = 0
	m.StepsLeft = d - 1
	cq = Fn11597(m, af, ad, ae, ag, ai, ah, ai, o, p, ai, q, r, ai)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		w = e
		x = k
		y = b
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = o
		F = p
		G = q
		H = r
		I = 2
		goto a
	}
	f = cq
	goto y
z:
	bf = 8
	bg = *(*int32)(unsafe.Add(a, uint32(k+bf)))
	*(*int32)(unsafe.Add(a, uint32(f+bf))) = bg
	ct = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aB = base.B2i32(bh == 0)
	n = ct
	K = bh
	s = bg
	goto A
B:
	if aB == 0 {
		goto Z
	}
	if n != 0 {
		goto aa
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cy == 0 {
		goto ab
	}
	t = b + 16
b:
	if t == 0 {
		aS = e
		aT = k
		aU = b
		aV = t
		aW = n
		aX = K
		aY = s
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bj = t
	bk = cz
ac:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = k
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bl
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bk + (cA - s)
	bm = b + 28
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = n - bl + bn
	ez = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = ez
	bo = b + 8
	cB = *(*int32)(unsafe.Add(a, uint32(bo)))
	Q = bo
	L = bm
	aj = cB
	aD = bn
	goto C
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aC == 0 {
		aS = e
		aT = k
		aU = b
		aV = b
		aW = n
		aX = aC
		aY = s
		goto c
	}
	bj = b
	bk = aC
	goto ac
Z:
	if n != 0 {
		goto ad
	}
ae:
	t = K + 8
	goto b
ad:
	bi = b + 28
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if uint32(cw+cx) < uint32(cv+n) {
		t = bi
		goto b
	}
	goto ae
aa:
	t = b + 28
	goto b
D:
	bp = 0
	if aj == bp {
		aK = aj
		aL = aD
		aM = s
		aN = bp
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = e + 156
	al = cD
	goto E
F:
	m.StepsLeft = d - 1
	Fn11574(m, ak, al, Q)
	a = m.M
	d = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		w = e
		x = Q
		y = b
		z = L
		A = f
		B = ak
		C = al
		D = s
		E = o
		F = p
		G = q
		H = r
		I = 3
		goto a
	}
	goto G
H:
	bq = e + 28
	cH = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = cH + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	eA = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eB
	am = c + 8
	an = br
	ao = cI
	ap = cJ
	goto I
J:
	aE = 0
	cL = m.G1
	if cL == 2 {
		goto af
	}
	aq = ap
	aF = an
	aG = ao
	aH = am
	aI = c
	bs = aE
ag:
	cW = m.G1
	if cW == 2 {
		goto ah
	}
	bt = aE
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	u = bs
	bv = aE
ak:
	c4 = m.G1
	if c4 == 0 {
		goto al
	}
am:
	c6 = m.G1
	by = 0
	if base.B2i32(c6 == by)|base.B2i32(bt == by) != 0 {
		goto an
	}
	bz = u
ao:
	v = bz
ap:
	c9 = m.G1
	if c9 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		w = e
		x = am
		y = b
		z = L
		A = f
		B = an
		C = ao
		D = ap
		E = o
		F = p
		G = q
		H = r
		I = 4
		goto a
	}
	bB = bA
	goto K
af:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = cQ
	aF = cV
	aG = cR
	aH = cS
	aI = cT
	bs = cU
	goto ag
ar:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = u
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 24
	bA = 0
	goto d
ah:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bt = c2
	goto ai
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = bu
	bv = base.B2i32(bu == 0)
	goto ak
al:
	if bv != 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bw = c5 - aJ
	bx = u + aJ
	ar = (-12 - bx) & 3
	if uint32(bw) < uint32(ar) {
		goto e
	}
	if !(uint32(bw-ar) < 24) {
		*(*int32)(unsafe.Add(a, uint32(u+8))) = ar + aJ + 24
		v = ar + (bx + 12)
		goto ap
	}
e:
	goto am
an:
	m.StepsLeft = d - 1
	c7 = Fn11465(m, aq, 24, 4)
	a = m.M
	d = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto ar
	}
	bz = c7
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aF
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(aG)
	da = 5
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(da)
	eC = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eD
	bA = v
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = aN
	eE = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(f+52))) = eE
	dm = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = dm
	as = e + 364
	at = f + 28
	au = e + 4
	goto N
O:
	bC = 2
	do = m.G1
	if do == bC {
		goto as
	}
	aw = au
	aO = as
	aP = 16913880
	aQ = bC
at:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto au
	}
	bD = 0
av:
	if base.B2i32(dx == 0)|base.B2i32(bD == 0) != 0 {
		goto aw
	}
	bE = aw
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dR = m.G1
	if dR == 1 {
		w = as
		x = at
		y = au
		z = L
		A = f
		B = aK
		C = aL
		D = aM
		E = o
		F = p
		G = q
		H = r
		I = 5
		goto a
	}
	aR = bF
	goto P
as:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(av)))
	du = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = dt
	aO = du
	aP = dv
	aQ = dw
	goto at
az:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aQ
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bF = 0
	goto f
au:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bD = dE
	goto av
aw:
	m.StepsLeft = d - 1
	dF = Fn11519(m, aw, aO, aP, aQ, 2)
	a = m.M
	d = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto az
	}
	bE = dF
	goto ax
ay:
	bF = bE
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(at))) = aR
	m.G0 = c + 112
	m.StepsLeft = d
	return f
R:
	bG = 0
	dU = m.G1
	if dU == 2 {
		goto aA
	}
	bH = bG
aB:
	d1 = m.G1
	if d1 == 2 {
		goto aC
	}
	bI = bG
aD:
	d8 = m.G1
	if d8 == 0 {
		goto aE
	}
	aZ = bH
aF:
	ea = m.G1
	bJ = 0
	if base.B2i32(ea == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aG
	}
aH:
	ed = m.G1
	if ed == 0 {
		goto aI
	}
aJ:
	eo = m.G1
	if eo == 1 {
		w = aS
		x = aT
		y = aU
		z = aV
		A = f
		B = aW
		C = aX
		D = aY
		E = o
		F = p
		G = q
		H = r
		I = 6
		goto a
	}
	goto S
aA:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bH = d0
	goto aB
aK:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bK
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aZ
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bK
	goto aJ
aC:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bI = d7
	goto aD
aE:
	d9 = m.G0
	P = d9 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 3046
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16869941
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16909505
	*(*int32)(unsafe.Add(a, uint32(P))) = 16983748
	aZ = P
	goto aF
aG:
	m.StepsLeft = d - 1
	eb = Fn12531(m, 20085344, 17012581, aZ)
	a = m.M
	d = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aK
	}
	goto aH
aI:
	m.StepsLeft = d - 1
	Fn12384(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12608(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aB, bi, b, K, aC, aD, aE, aF, aG, bj, aH, t, L, aI, bk, aJ int32
	var u, N, aK, h, f, aL, i, aM, aN, aO int32
	var aP, j, p, g, aQ, aR, q, aS, r, aT, O, aU, aV, aW, P, Q int64
	var aX, bl, R, S, T, aY, aZ, a0, U, V, bm, bn, v, w, W, X int64
	var Y, a1, a2, e, x, y, a3, a4, z, A, Z, aa, B, C, ab, D int64
	var a5, ac, E, ad, ae, a6, af, ag, a7, ah, ai, aj, ak, a8, al, am int64
	var an, ao, a9, F, G, H, ap, aq, I, k, l, n, o, ba, ar, as int64
	var bb, at, au, bc, av, aw, bd, ax, ay, bo, bp, bq, br, bs, bt, bu int64
	var bv, az, J, s, be, aA, bf, bg, bh, c, d int64
	_, _ = bj, bk
	aB = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	aP = 281474976710655
	j = l4 & aP
	p = (l2 ^ l4) & int64(-9223372036854775807-1)
	g = l2 & aP
	aQ = int64(uint64(g) >> 32)
	aR = 48
	K = 32767
	aC = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aR)%64))) & K
	aD = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aR)%64))) & K
	if 4294934530 <= uint32(aD-K) {
		goto i
	}
j:
	q = l2 & 9223372036854775807
	aS = 9223090561878065152
	if q == aS {
		goto k
	}
	aE = base.B2i32(uint64(q) < uint64(aS))
l:
	if aE == 0 {
		goto m
	}
	r = l4 & 9223372036854775807
	aT = 9223090561878065152
	if r == aT {
		goto n
	}
	aF = base.B2i32(uint64(r) < uint64(aT))
o:
	if aF == 0 {
		goto p
	}
	if l1|(q^9223090561878065152) == 0 {
		goto q
	}
	if l3|(r^9223090561878065152) == 0 {
		goto r
	}
	if l1|q == 0 {
		goto s
	}
	if r|l3 == 0 {
		goto t
	}
	if uint64(q) <= 281474976710655 {
		goto u
	}
	R = l1
	S = aQ
	T = g
	L = aB
v:
	if 281474976710655 < uint64(r) {
		v = R
		w = l3
		W = j
		X = S
		Y = T
		N = L
		goto b
	}
	aI = b - -64
	bk = base.B2i32(j == 0)
	if j == 0 {
		goto w
	}
	aY = j
x:
	if j == 0 {
		goto y
	}
	aZ = 0
z:
	aJ = base.I32_wrap_i64(base.I64_clz(aY) + aZ)
	u = aJ - 15
	if u&64 != 0 {
		goto A
	}
	if u == 0 {
		U = l3
		V = j
		goto c
	}
	a0 = base.I64_extend_i32_u(u)
	U = l3 << (uint(a0) % 64)
	V = j<<(uint(a0)%64) | int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-u))%64))
c:
	*(*int64)(unsafe.Add(a, uint32(aI))) = U
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = V
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	v = R
	w = bn
	W = bm
	X = S
	Y = T
	N = L - aJ + 16
b:
	aK = aC + aD + N - 16383
	a1 = 15
	a2 = W << (uint(a1) % 64)
	e = 32
	x = int64(uint64(a2)>>(uint(e)%64)) | 2147483648
	y = int64(uint64(v) >> (uint(e) % 64))
	a3 = x * y
	a4 = w << (uint(a1) % 64)
	z = int64(uint64(a4) >> (uint(e) % 64))
	A = X | 65536
	Z = a3 + z*A
	aa = 4294967295
	B = (int64(uint64(w)>>49) | a2) & aa
	C = Y & aa
	ab = Z + B*C
	D = a4 & 4294934528
	a5 = D * C
	ac = a5 + y*z
	E = v & aa
	ad = ac + B*E
	ae = ab + (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a5))) + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))))
	a6 = B * A
	af = a6 + x*C
	ag = ae + af<<(uint(e)%64)
	a7 = D * A
	ah = a7 + z*C
	ai = ah + E*x
	aj = ai + B*y
	ak = ag + (int64(uint64(aj)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ai)))+(base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(a7)))+base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah)))))<<(uint(e)%64))
	a8 = y * D
	al = a8 + E*z
	am = ad + (int64(uint64(al)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(a8)))<<(uint(e)%64))
	an = am + aj<<(uint(e)%64)
	ao = ak + (base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(am))))
	a9 = al << (uint(e) % 64)
	F = a9 + E*D
	G = an + base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(a9)))
	H = ao + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(an)))
	ap = base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(Z))) + x*A + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ab))) + (base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(a6)))<<(uint(e)%64) | int64(uint64(af)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(ag))) + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(ao)))
	if ap&281474976710656 != 0 {
		goto B
	}
	aq = 63
	I = 1
	k = F << (uint(I) % 64)
	l = int64(uint64(F)>>(uint(aq)%64)) | G<<(uint(I)%64)
	n = ap<<(uint(I)%64) | int64(uint64(H)>>(uint(aq)%64))
	o = H<<(uint(I)%64) | int64(uint64(G)>>(uint(aq)%64))
	h = aK
C:
	if 32767 <= h {
		goto D
	}
	if h <= 0 {
		goto E
	}
	az = k
	J = l
	s = o
	be = n&281474976710655 | base.I64_extend_i32_u(h)<<48
F:
	aA = p | be
	bf = 0
	if J == int64(-9223372036854775807-1) {
		goto G
	}
	aO = base.B2i32(bf <= J)
H:
	if aO == 0 {
		goto I
	}
	if az|(J^int64(-9223372036854775807-1)) != 0 {
		goto J
	}
	bh = s + s&1
	c = bh
	d = aA + base.I64_extend_i32_u(base.B2i32(uint64(bh) < uint64(s)))
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
i:
	if 4294934529 < uint32(aC-32767) {
		v = l1
		w = l3
		W = j
		X = aQ
		Y = g
		N = aB
		goto b
	}
	goto j
k:
	aE = base.B2i32(l1 == 0)
	goto l
m:
	c = l1
	d = l2 | 140737488355328
	goto a
n:
	aF = base.B2i32(l3 == 0)
	goto o
p:
	c = l3
	d = l4 | 140737488355328
	goto a
q:
	if r|l3 != 0 {
		c = 0
		d = p | 9223090561878065152
		goto a
	}
	c = 0
	d = 9223231299366420480
	goto a
r:
	O = 0
	if l1|q != O {
		c = O
		d = p | 9223090561878065152
		goto a
	}
	c = O
	d = 9223231299366420480
	goto a
s:
	c = 0
	d = p
	goto a
t:
	c = 0
	d = p
	goto a
u:
	aG = b + 80
	bj = base.B2i32(g == 0)
	if g == 0 {
		goto K
	}
	aU = g
L:
	if g == 0 {
		goto M
	}
	aV = 0
N:
	aH = base.I32_wrap_i64(base.I64_clz(aU) + aV)
	t = aH - 15
	if t&64 != 0 {
		goto O
	}
	if t == 0 {
		P = l1
		Q = g
		goto d
	}
	aW = base.I64_extend_i32_u(t)
	P = l1 << (uint(aW) % 64)
	Q = g<<(uint(aW)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-t))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aG))) = P
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	R = bl
	S = int64(uint64(aX) >> 32)
	T = aX
	L = 16 - aH
	goto v
K:
	aU = l1
	goto L
M:
	aV = 64
	goto N
O:
	P = 0
	Q = l1 << (uint(base.I64_extend_i32_u(t+-64)) % 64)
	goto d
w:
	aY = l3
	goto x
y:
	aZ = 64
	goto z
A:
	U = 0
	V = l3 << (uint(base.I64_extend_i32_u(u+-64)) % 64)
	goto c
B:
	k = F
	l = G
	n = ap
	o = H
	h = aK + 1
	goto C
D:
	c = 0
	d = p | 9223090561878065152
	goto a
E:
	f = 1 - h
	if !(uint32(f) <= 127) {
		c = 0
		d = p
		goto a
	}
	aL = b + 48
	i = h + 127
	if i&64 != 0 {
		goto P
	}
	if i == 0 {
		ar = k
		as = l
		goto e
	}
	ba = base.I64_extend_i32_u(i)
	ar = k << (uint(ba) % 64)
	as = l<<(uint(ba)%64) | int64(uint64(k)>>(uint(base.I64_extend_i32_u(64-i))%64))
e:
	*(*int64)(unsafe.Add(a, uint32(aL))) = ar
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = as
	aM = b + 32
	if i&64 != 0 {
		goto Q
	}
	if i == 0 {
		at = o
		au = n
		goto f
	}
	bb = base.I64_extend_i32_u(i)
	at = o << (uint(bb) % 64)
	au = n<<(uint(bb)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-i))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(aM))) = at
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = au
	aN = b + 16
	if f&64 != 0 {
		goto R
	}
	if f == 0 {
		av = k
		aw = l
		goto g
	}
	bc = base.I64_extend_i32_u(f)
	av = l<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(k)>>(uint(bc)%64))
	aw = int64(uint64(l) >> (uint(bc) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(aN))) = av
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aw
	if f&64 != 0 {
		goto S
	}
	if f == 0 {
		ax = o
		ay = n
		goto h
	}
	bd = base.I64_extend_i32_u(f)
	ax = n<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(o)>>(uint(bd)%64))
	ay = int64(uint64(n) >> (uint(bd) % 64))
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	az = base.I64_extend_i32_u(base.B2i32(bo|bp != 0)) | (bq | br)
	J = bs | bt
	s = bu
	be = bv
	goto F
P:
	ar = 0
	as = k << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto e
Q:
	at = 0
	au = o << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto f
R:
	av = int64(uint64(l) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	aw = 0
	goto g
S:
	ax = int64(uint64(n) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	ay = 0
	goto h
G:
	aO = base.B2i32(az == bf)
	goto H
I:
	bg = s + 1
	c = bg
	d = aA + base.I64_extend_i32_u(base.B2i32(bg == 0))
	goto a
J:
	c = s
	d = aA
	goto a
}
