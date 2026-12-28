package p71

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p61"
	"math"
	"unsafe"
)

func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, bb, bc, bd, be, bf, i, bg, bh, bi, bj, bk, bl, b, c, K int32
	var av, u, aw, bm, bn, bo, bp, bq, br, bs, o, bt, bu, ax, bv, j int32
	var p, f, bw, ay, bx, az, by, aA, bz, bA, q, bB, L, bC, bD, aB int32
	var aC, v, bE, aD, bF, w, N, O, aE, bG, P, aF, Q, aG, R, bH int32
	var bI, r, bJ, bK, aH, bL, bM, S, bN, x, aI, bO, aJ, aK, bP, aL int32
	var T, y, bQ, aM, U, z, A, bR, bS, aN, bT, B, bU, V, W, X int32
	var bV, Y, Z, bW, h, C, aa, bX, aO, ab, bY, aP, ac, g, ad, bZ int32
	var b0, b1, ae, b2, af, b3, b4, D, aQ, b5, aR, b6, ag, ah, b7, E int32
	var F, ai, aS, b8, aj, aT, ak, aU, al, b9, ca, s, cb, cc, aV, cd int32
	var ce, am, cf, an, aW, ao, cg, aX, ch, ci, ap, cj, aY, aq, ck, aZ int32
	var ar, cl, as, a0, a1, k, a2, cm, cn, a3, co, cp, a4, cq, cr, a5 int32
	var a6, cs, ct, at, a7, cu, cv, au, cw, a8, e, cx, G, H, I, J int32
	var cy, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, a9, ba, n, cJ, cK, cL, cM int64
	t = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	b = l0
	c = l1
	K = l2
	av = t
	u = t
	aw = t
h:
	bm = m.G1
	if bm == 2 {
		goto i
	}
	o = t
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	j = K
	p = av
	f = aw
l:
	bw = m.G1
	if j != 0 {
		goto m
	}
	ay = 1
n:
	if ay != 0 {
		goto o
	}
	T = j
	y = p
p:
	bQ = m.G1
	if y != 0 {
		goto q
	}
	aM = 1
r:
	if aM == 0 {
		V = T
		W = y
		X = u
		goto c
	}
	U = T
	z = y
	A = u
s:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = U
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	V = B
	W = z
	X = A
c:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	h = V
	C = W
	aa = X
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	ac = h
	g = C
	ad = aa
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ae = ac
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	D = ae
	aQ = ad
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	ag = D
	ah = aQ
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
	ap = g
J:
	cj = m.G1
	if cj == 0 {
		e = ap
		goto a
	}
	aY = ao
	aq = ap
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	aZ = aY
	ar = aq
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	k = aZ
	a2 = ar
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	at = k
	a7 = a2
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	e = a7
a:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	b = bg
	c = bl
	K = bh
	av = bi
	u = bj
	aw = bk
	goto h
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = J
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = d
	return 0
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto j
k:
	bu = m.G0
	ax = bu - 48
	m.G0 = ax
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = base.B2i32(K == 0)
	p = bv
	f = ax
	goto l
m:
	ay = bw
	goto n
o:
	bx = m.G1
	if p != 0 {
		goto U
	}
	az = 1
V:
	if az == 0 {
		L = j
		goto d
	}
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(o == aA) != 0 {
		goto W
	}
	q = j
X:
	bB = m.G1
	if bB == 0 {
		goto Y
	}
	L = q
d:
	bC = m.G1
	if bC != 0 {
		goto Z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aB = bD
aa:
	aC = L
	v = aB
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	T = aC
	y = v
	goto p
U:
	az = bx
	goto V
W:
	m.StepsLeft = d - 1
	bz = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		G = j
		H = p
		I = u
		J = 0
		goto b
	}
	q = bz
	goto X
Y:
	if q != 0 {
		L = q
		goto d
	}
	aC = q
	v = 0
	goto ab
Z:
	aB = p
	goto aa
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aD == bF {
		goto ad
	}
	x = aD
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x + 12
	aI = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aI
	cH = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aK = aJ + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = base.B2i32(bP == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	U = aL
	z = aK
	A = aI
	goto s
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ad:
	w = b + 208
	N = b + 216
	O = b + 212
	aE = 0
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = bG - P
	if 1073741822 < aF {
		S = aE
		goto e
	}
	Q = 1
	aG = aF << (uint(Q) % 32)
	if uint32(aG) <= uint32(Q) {
		goto ag
	}
	R = aG
ah:
	if P != 0 {
		goto ai
	}
	m.StepsLeft = d - 1
	bI = Fn8209(m, R)
	a = m.M
	d = m.StepsLeft
	r = bI
aj:
	if r == 0 {
		S = aE
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r + (bJ - bK)
	aH = 1
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(O))) = r + (bL-bM)<<(uint(aH)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	S = aH
e:
	if S == 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	x = bN
	goto ae
ag:
	R = Q
	goto ah
ai:
	m.StepsLeft = d - 1
	bH = Fn8212(m, P, R)
	a = m.M
	d = m.StepsLeft
	r = bH
	goto aj
q:
	aM = bQ
	goto r
t:
	m.StepsLeft = d - 1
	bS = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	aN = 1
	bT = m.G1
	if bT == aN {
		G = U
		H = z
		I = A
		J = aN
		goto b
	}
	B = bS
	goto u
v:
	if B != 0 {
		V = B
		W = z
		X = A
		goto c
	}
	e = 0
	goto a
w:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Z == Y {
		e = Y
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = Z
	C = Y
	aa = bW - 9
	goto x
y:
	switch aa {
	case 0:
		k = h
		a2 = C
		goto O
	default:
		at = h
		a7 = C
		goto Q
	case 5:
	}
	cI = *(*int64)(unsafe.Add(a, uint32(h)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	bY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aP = bY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	ac = aP
	g = ab
	ad = aO
	goto z
A:
	m.StepsLeft = d - 1
	b0 = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = ac
		H = g
		I = ad
		J = 2
		goto b
	}
	ae = b0
	goto B
C:
	if ae == 0 {
		e = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b3 = base.B2i32(af == 0)
	if af == 0 {
		e = g
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	D = b4 - 9
	aQ = b3
	goto D
E:
	switch D {
	case 0, 5:
		aZ = D
		ar = g
		goto M
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ag = aR
	ah = base.B2i32(aR != b6)
	goto F
G:
	if ah == 0 {
		goto ak
	}
	an = ag
al:
	*(*int32)(unsafe.Add(a, uint32(an))) = 9
	aW = an + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aW
	ao = aW
	goto H
ak:
	E = b + 192
	F = b + 200
	ai = b + 196
	aS = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = b8 - aj
	if 1073741822 < aT {
		am = aS
		goto f
	}
	ak = 1
	aU = aT << (uint(ak) % 32)
	if uint32(aU) <= uint32(ak) {
		goto am
	}
	al = aU
an:
	if aj != 0 {
		goto ao
	}
	m.StepsLeft = d - 1
	ca = Fn8209(m, al)
	a = m.M
	d = m.StepsLeft
	s = ca
ap:
	if s == 0 {
		am = aS
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s + (cb - cc)
	aV = 1
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s + (cd-ce)<<(uint(aV)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	am = aV
f:
	if am == 0 {
		aY = F
		aq = g
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	an = cf
	goto al
am:
	al = ak
	goto an
ao:
	m.StepsLeft = d - 1
	b9 = Fn8212(m, aj, al)
	a = m.M
	d = m.StepsLeft
	s = b9
	goto ap
I:
	aX = 1
	m.StepsLeft = d - 1
	ch = Fn707(m, b, c, aX, 0)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == aX {
		G = ao
		H = g
		I = ah
		J = 3
		goto b
	}
	ap = ch
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = aq
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 9
	m.StepsLeft = d - 1
	as = Fn8209(m, 1)
	a = m.M
	d = m.StepsLeft
	if as != 0 {
		a0 = 0
		*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(a0)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		a9 = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a9
		a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a1
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = a9
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
		ba = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = ar
	goto a
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a3 = cn - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a3
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = co - 12
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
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
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5 + 40
	a6 = 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs + a6
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(ct == 2)
	e = a6
	goto a
R:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	au = cv - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(au)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)+24))
	cL = *(*int64)(unsafe.Add(a, uint32(at)+16))
	cM = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16828101
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16814239
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = a8
	goto S
T:
	m.G0 = f + 48
	m.StepsLeft = d
	return e
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bB = Fn968(m, b)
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
	bK = Fn8209(m, Q)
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
	bJ = Fn8212(m, O, Q)
	a = m.M
	d = m.StepsLeft
	r = bJ
	goto aj
q:
	aN = bS
	goto r
t:
	m.StepsLeft = d - 1
	bU = Fn968(m, b)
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
	b2 = Fn968(m, b)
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
	ca = Fn8209(m, al)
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
	b9 = Fn8212(m, aj, al)
	a = m.M
	d = m.StepsLeft
	s = b9
	goto ar
I:
	ap = 1
	m.StepsLeft = d - 1
	ch = Fn707(m, b, c, ap, ap)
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
	at = Fn8209(m, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16845987
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16780205
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	goto S
T:
	m.G0 = f + 48
	m.StepsLeft = d
	return e
}
func Fn1353(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dU, dV, dW, dX, dY, I, dZ, d0, d1, d2, d3, c, bR, bS, v int32
	var bT, d4, d5, d6, d7, d8, d9, ea, d, eb, ec, bU, bV, al, am, w int32
	var ed, bW, ee, bX, J, ef, eg, eh, ei, ej, K, ek, el, em, en, eo int32
	var an, bY, bZ, b0, b1, ep, eq, er, es, et, eu, ev, ao, ew, ex, b2 int32
	var b3, b4, aV, ey, ez, L, N, O, ap, eA, b5, aq, eB, b6, eC, eD int32
	var P, eE, b7, x, b8, eF, b9, ar, eG, eH, ca, eI, y, eJ, aW, eK int32
	var cb, eL, eM, aX, eN, eO, cc, eP, aY, aZ, a0, a1, eQ, eR, eS, eT int32
	var eU, eV, Q, eW, eX, eY, cd, eZ, o, e0, ce, e1, e2, cf, a2, e3 int32
	var e4, as, e5, e6, cg, a3, ch, e7, ci, a4, e8, at, p, e9, fa, fb int32
	var a5, cj, fc, au, l, fd, fe, av, ff, ck, fg, fh, fi, fj, fk, cl int32
	var fl, fm, r, z, fn, fo, fp, fq, fr, fs, ft, cm, fu, cn, fv, fw int32
	var co, fx, fy, fz, fA, fB, fC, fD, fE, cp, fF, fG, fH, cq, cr, fI int32
	var cs, fJ, fK, ct, cu, aw, fL, s, fM, fN, fO, cv, fP, fQ, ax, fR int32
	var fS, ay, fT, fU, fV, fW, az, fX, fY, fZ, aA, cw, cx, cy, a6, a7 int32
	var f0, R, f1, f2, f3, f4, f5, S, f6, f7, f8, f9, ga, aB, cz, cA int32
	var cB, cC, gb, gc, gd, ge, gf, gg, gh, aC, gi, gj, cD, cE, cF, a8 int32
	var gk, gl, T, U, V, aD, gm, cG, aE, gn, cH, gp, gq, W, gr, cI int32
	var A, cJ, gs, cK, aF, gt, gu, cL, gv, B, gw, a9, gx, cM, gy, gz int32
	var ba, gA, gB, cN, gC, bb, bc, bd, be, gD, gE, gF, gG, gH, gI, X int32
	var gJ, gK, gL, cO, gM, k, gN, cP, gO, cQ, cR, gP, bf, cS, Y, gQ int32
	var cT, cU, bg, gR, gS, gT, bh, cV, gU, cW, cX, gV, bi, gW, cY, cZ int32
	var c0, c1, bj, aG, bk, aH, gX, bl, gY, aI, bm, gZ, bn, g0, g1, g2 int32
	var g3, g4, c2, g5, g6, Z, c3, g7, g8, g9, ha, hb, hc, hd, bo, he int32
	var hf, c4, aa, c5, hg, hh, c6, hi, hj, hk, hl, bp, hm, c7, hn, ho int32
	var c8, c9, hp, hq, hr, hs, ht, hu, da, hv, hw, hx, hy, hz, C, bq int32
	var br, bs, hA, ab, hB, hC, hD, hE, hF, ac, hG, hH, hI, hJ, hK, aJ int32
	var db, dc, dd, de, hL, hM, hN, hO, hP, hQ, hR, aK, hS, hT, df, dg int32
	var dh, bt, hU, hV, ad, ae, af, aL, hW, di, aM, hX, dj, hY, hZ, ag int32
	var h0, dk, D, dl, h1, dm, aN, h2, h3, dn, h4, E, h5, bu, h6, do int32
	var h7, h8, bv, h9, ia, dp, ib, bw, bx, by, bz, ic, id, ie, ig, ih int32
	var ii, ah, ij, ik, il, dq, im, q, in, dr, io, ip, ds, t, bA, aO int32
	var dt, iq, bB, du, ir, ai, bC, is, it, iu, bD, dv, iv, iw, dw, ix int32
	var u, aP, n, aQ, iy, aR, iz, iA, iB, iC, iD, bE, iE, iF, iG, j int32
	var dx, dy, iH, iI, iJ, iK, iL, iM, iN, dz, iO, dA, aS, bF, dB, iP int32
	var dC, dD, bG, aT, iQ, dE, bH, iR, dF, iS, iT, bI, iU, iV, iW, iX int32
	var dG, dH, F, bJ, iY, dI, iZ, bK, dJ, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, bL, i9, ja, jb, aj, jc, bM, jd, dK, bN, bO, je, bP, bQ int32
	var jf, dL, G, dM, jg, jh, ji, jj, dN, dO, dP, dQ, aU, dR, jk, dS int32
	var jl, jm, dT, jn, jo, e, f, g, h, i, jp, jq, jr, js, jt, ju int32
	var ak, jv, jw, jx int32
	H = 0
	dU = m.G1
	if dU == 2 {
		goto s
	}
	c = l0
	bR = H
	bS = H
	v = H
	bT = H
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
	al = bR
	am = bS
	w = bT
x:
	ed = m.G1
	if al != 0 {
		goto y
	}
	bW = 1
z:
	if bW != 0 {
		goto A
	}
	a2 = am
B:
	e3 = m.G1
	if e3 == 0 {
		goto C
	}
	as = al
D:
	e5 = m.G1
	if e5 == 0 {
		goto E
	}
	at = as
	p = a2
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	au = at
	l = v
H:
	fd = m.G1
	if fd == 0 {
		goto I
	}
	av = au
J:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	cs = p
L:
	fJ = m.G1
	if fJ == 0 {
		goto M
	}
	ct = cs
N:
	cu = av
	aw = ct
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
	cv = aw
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	ax = cv
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
	ay = ax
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
	az = ay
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
	cx = s
	cy = az
ae:
	a6 = cx
	a7 = cy
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	k = a7
ah:
	gN = m.G1
	if gN == 0 {
		goto ai
	}
	cS = a6
	Y = k
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	bg = cS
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
	cZ = bg
	c0 = Y
	c1 = l
ap:
	bj = c
	aG = cZ
	bk = c0
	aH = c1
i:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	aI = bj
	bm = bk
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
	C = aI
	bq = aG
	br = bm
	bs = aH
av:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
	q = br
ax:
	in = m.G1
	if in == 0 {
		goto ay
	}
	t = C
	bA = bq
	aO = q
	dt = bs
az:
	iq = m.G1
	if iq == 0 {
		goto aA
	}
	ai = bA
	bC = dt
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
	aP = ai
	n = aO
	aQ = bC
j:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	bM = aQ
aG:
	jd = m.G1
	if jd == 0 {
		goto aH
	}
	bN = aP
	bO = bM
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	G = bN
	dM = bO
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
	aU = dP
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
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = dZ
	bR = d0
	bS = d3
	v = d1
	bT = d2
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
	bU = ec - 16
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = base.B2i32(bV != 2)
	am = bV
	w = bU
	goto x
y:
	bW = ed
	goto z
A:
	ee = m.G1
	bX = 0
	if base.B2i32(ee == bX)|base.B2i32(d == bX) != 0 {
		goto aV
	}
	o = am
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	a2 = o
	goto B
aV:
	J = 0
	ef = m.G1
	if ef == 2 {
		goto aY
	}
	an = 1024
	bY = J
	bZ = J
	b0 = J
	b1 = J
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
	L = bY
	N = bZ
	O = b0
	ap = b1
a3:
	eA = m.G1
	if eA == 0 {
		goto a4
	}
	aq = an
a5:
	eB = m.G1
	b6 = 0
	if base.B2i32(eB == b6)|base.B2i32(ao == b6) != 0 {
		goto a6
	}
	P = L
a7:
	eE = m.G1
	if eE == 0 {
		goto a8
	}
	x = aq
	b8 = P
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	ar = b8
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
	aW = N
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ao == 2) != 0 {
		goto bg
	}
	aX = x
bh:
	eN = m.G1
	if eN == 0 {
		goto bi
	}
bj:
	cc = y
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
	o = cd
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
	bY = eo
	bZ = el
	b0 = em
	b1 = en
	goto aZ
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a1
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ap
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	cd = 0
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
	b2 = ex - 16
	m.G0 = b2
	b3 = an + 17
	b4 = 24
	if uint32(b4) < uint32(b3) {
		goto bm
	}
	aV = b4
bn:
	m.StepsLeft = b - 1
	ey = Fn2931(m, aV)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.B2i32(ey == 0)
	N = aV
	O = b2
	ap = ez
	goto a3
bm:
	aV = b3
	goto bn
a4:
	if L != 0 {
		x = an
		b8 = L
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b5
	aq = b5
	goto a5
a6:
	m.StepsLeft = b - 1
	eC = Fn2814(m, aq, ap, 5, N)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aY = aq
		aZ = L
		a0 = N
		a1 = 0
		goto f
	}
	P = eC
	goto a7
a8:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(P+16))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = b7
	cc = P
	goto bk
ba:
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b9
	ar = b9
	goto bb
bc:
	m.StepsLeft = b - 1
	eH = Fn2814(m, ar, ap, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eI = m.G1
	if eI == ca {
		aY = x
		aZ = ar
		a0 = N
		a1 = ca
		goto f
	}
	y = eH
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aW = y + 16
	goto bf
bg:
	cb = 1
	m.StepsLeft = b - 1
	eL = Fn2969(m, x, cb)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == cb {
		aY = x
		aZ = y
		a0 = aW
		a1 = 2
		goto f
	}
	aX = eL
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(eO)
	goto bj
bl:
	m.G0 = O + 16
	cd = cc
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	ce = o + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if e1&32 != 0 {
		goto bo
	}
	cf = ce
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cf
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
	e2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = e2
	goto bp
C:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = e4 & 16
	goto D
E:
	if as != 0 {
		u = c
		aP = as
		n = a2
		aQ = v
		goto j
	}
	e6 = m.G0
	cg = 16
	a3 = e6 - cg
	m.G0 = a3
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ch
	e7 = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	ci = Fn6941(m, e7)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + cg
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = base.B2i32(base.B2i32(ci != 0) == 0)
	if base.B2i32(ci != 0) == 0 {
		u = c
		aP = e8
		n = a4
		aQ = v
		goto j
	}
	at = base.B2i32(a4 == 2)
	p = a4
	goto F
G:
	if at != 0 {
		C = c
		bq = at
		br = p
		bs = v
		goto av
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = fa - fb
	cj = base.B2i32(a5 < 16384)
	if a5 < 16384 {
		t = c
		bA = a5
		aO = p
		dt = cj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = fc & 32
	l = cj
	goto H
I:
	if au != 0 {
		cu = au
		aw = p
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	av = fe
	goto J
K:
	ck = 0
	fg = m.G1
	if fg == 2 {
		goto bq
	}
	r = p
	z = av
br:
	fn = m.G1
	if fn == 2 {
		goto bs
	}
	cm = ck
bt:
	fu = m.G1
	if fu != 0 {
		goto bu
	}
	cn = base.B2i32(r == 0)
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
bx:
	fw = m.G1
	co = 0
	if base.B2i32(fw == co)|base.B2i32(cm == co) != 0 {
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
	cr = 1
	fI = m.G1
	if fI == cr {
		e = c
		f = av
		g = p
		h = l
		i = cr
		goto a
	}
	cs = cq
	goto L
bq:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(cl)))
	fm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = r
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = z
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	cq = 0
	goto m
bs:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cm = ft
	goto bt
bu:
	cn = ck
	goto bv
bw:
	if cn != 0 {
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
	Fn2819(m, r, z)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bA
	}
	goto c
bz:
	cq = r
	goto m
M:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = fK
	goto N
P:
	s = cu
	goto Q
R:
	m.StepsLeft = b - 1
	fN = Fn2500(m, 369, aw, s)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = s
		g = aw
		h = l
		i = 2
		goto a
	}
	cv = fN
	goto S
T:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = fQ & 32
	goto U
V:
	if ax != 0 {
		fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
		ay = fS
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	a6 = s
	a7 = ax
	goto af
X:
	m.StepsLeft = b - 1
	Fn5918(m, ay)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = c
		f = s
		g = ay
		h = l
		i = 3
		goto a
	}
	goto Y
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = fW
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5915(m, az, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = s
		g = az
		h = l
		i = 4
		goto a
	}
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = base.B2i32(aA != 2)
	if aA != 2 {
		cS = cw
		Y = aA
		goto aj
	}
	cx = cw
	cy = aA
	goto ae
ag:
	R = 0
	f1 = m.G1
	if f1 == 2 {
		goto bB
	}
	aB = 16384
	cz = R
	cA = R
	cB = R
	cC = R
bC:
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aC = R
bE:
	gi = m.G1
	if gi == 0 {
		goto bF
	}
	T = cz
	U = cA
	V = cB
	aD = cC
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	aE = aB
bI:
	gn = m.G1
	cH = 0
	if base.B2i32(gn == cH)|base.B2i32(aC == cH) != 0 {
		goto bJ
	}
	W = T
bK:
	gr = m.G1
	if gr == 0 {
		goto bL
	}
	A = aE
	cJ = W
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aF = cJ
bO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aC == 1) != 0 {
		goto bP
	}
	B = aF
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	a9 = U
bS:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aC == 2) != 0 {
		goto bT
	}
	ba = A
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cN = B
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
		f = a6
		g = a7
		h = l
		i = 5
		goto a
	}
	k = cO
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
	aB = f6
	cz = ga
	cA = f7
	cB = f8
	cC = f9
	goto bC
g:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = be
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aD
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	cO = 0
	goto n
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aC = gh
	goto bE
bF:
	gj = m.G0
	cD = gj - 16
	m.G0 = cD
	cE = aB + 17
	cF = 24
	if uint32(cF) < uint32(cE) {
		goto bZ
	}
	a8 = cF
b0:
	m.StepsLeft = b - 1
	gk = Fn2931(m, a8)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	T = base.B2i32(gk == 0)
	U = a8
	V = cD
	aD = gl
	goto bG
bZ:
	a8 = cE
	goto b0
bH:
	if T != 0 {
		A = aB
		cJ = T
		goto bM
	}
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cG
	aE = cG
	goto bI
bJ:
	m.StepsLeft = b - 1
	gp = Fn2814(m, aE, aD, 5, U)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bb = aE
		bc = T
		bd = U
		be = 0
		goto g
	}
	W = gp
	goto bK
bL:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(W+16))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cI
	cN = W
	goto bX
bN:
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cK
	aF = cK
	goto bO
bP:
	m.StepsLeft = b - 1
	gu = Fn2814(m, aF, aD, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gv = m.G1
	if gv == cL {
		bb = A
		bc = aF
		bd = U
		be = cL
		goto g
	}
	B = gu
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = A
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	a9 = B + 16
	goto bS
bT:
	cM = 1
	m.StepsLeft = b - 1
	gy = Fn2969(m, A, cM)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cM {
		bb = A
		bc = B
		bd = a9
		be = 2
		goto g
	}
	ba = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(gB)
	goto bW
bY:
	m.G0 = V + 16
	cO = cN
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	cP = k + 16
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cQ = 0
	cR = base.B2i32(gO&32 == cQ)
	if cR == cQ {
		goto b1
	}
	bf = cP
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	if k == 0 {
		goto o
	}
	if k&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
o:
	bj = k
	aG = bf
	bk = k
	aH = cR
	goto i
b1:
	gP = *(*int32)(unsafe.Add(a, uint32(cP)))
	bf = gP
	goto b2
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cU = base.B2i32(cT == 16384)
	if cT == 16384 {
		bj = c
		aG = cU
		bk = Y
		aH = l
		goto i
	}
	bg = cU
	goto al
am:
	m.StepsLeft = b - 1
	Fn5963(m, Y, 16384)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = c
		f = bg
		g = Y
		h = l
		i = 6
		goto a
	}
	goto an
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = bh + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	cW = 0
	cX = base.B2i32(gU&32 == cW)
	if cX == cW {
		goto b3
	}
	bi = cV
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	gW = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	cY = bi + gW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = bi
	c0 = cY
	c1 = cX
	goto ap
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(cV)))
	bi = gV
	goto b4
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gY = base.B2i32(bl == 0)
	if bl == 0 {
		goto b
	}
	aI = bl
	bm = gY
	goto ar
as:
	bn = 0
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	Z = aI
	c3 = bn
b6:
	g7 = m.G1
	if g7 == 2 {
		goto b7
	}
	bo = bn
b8:
	he = m.G1
	if he == 0 {
		goto b9
	}
	aa = c3
	c5 = bn
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
cc:
	hh = m.G1
	c6 = 0
	if base.B2i32(hh == c6)|base.B2i32(bo == c6) != 0 {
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
	bp = aa
ci:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bo == 1) != 0 {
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
		e = aI
		f = aG
		g = bm
		h = aH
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
	c2 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	Z = g5
	c3 = g6
	goto b6
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = c9
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(da))) = Z
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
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
	bo = hd
	goto b8
b9:
	hf = m.G0
	c4 = hf - 16
	m.G0 = c4
	aa = c4
	c5 = base.B2i32(4294967287 < uint32(Z-9))
	goto ca
cb:
	if c5 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, aa)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		c8 = aa
		c9 = 0
		goto p
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	hl = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	bp = hl
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn2494(m, bp, Z)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hn = m.G1
	if hn == c7 {
		c8 = bp
		c9 = c7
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
	aJ = 16384
	db = ab
	dc = ab
	dd = ab
	de = ab
co:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	aK = ab
cq:
	hS = m.G1
	if hS == 0 {
		goto cr
	}
	ad = db
	ae = dc
	af = dd
	aL = de
cs:
	hW = m.G1
	if hW == 0 {
		goto ct
	}
	aM = aJ
cu:
	hX = m.G1
	dj = 0
	if base.B2i32(hX == dj)|base.B2i32(aK == dj) != 0 {
		goto cv
	}
	ag = ad
cw:
	h0 = m.G1
	if h0 == 0 {
		goto cx
	}
	D = aM
	dl = ag
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
	aN = dl
cA:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aK == 1) != 0 {
		goto cB
	}
	E = aN
cC:
	h5 = m.G1
	if h5 == 0 {
		goto cD
	}
	bu = ae
cE:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aK == 2) != 0 {
		goto cF
	}
	bv = D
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
		f = bq
		g = br
		h = bs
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
	aJ = hG
	db = hK
	dc = hH
	dd = hI
	de = hJ
	goto co
h:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bz
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aL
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
	aK = hR
	goto cq
cr:
	hT = m.G0
	df = hT - 16
	m.G0 = df
	dg = aJ + 17
	dh = 24
	if uint32(dh) < uint32(dg) {
		goto cL
	}
	bt = dh
cM:
	m.StepsLeft = b - 1
	hU = Fn2931(m, bt)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = base.B2i32(hU == 0)
	ae = bt
	af = df
	aL = hV
	goto cs
cL:
	bt = dg
	goto cM
ct:
	if ad != 0 {
		D = aJ
		dl = ad
		goto cy
	}
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = di
	aM = di
	goto cu
cv:
	m.StepsLeft = b - 1
	hY = Fn2814(m, aM, aL, 5, ae)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		bw = aM
		bx = ad
		by = ae
		bz = 0
		goto h
	}
	ag = hY
	goto cw
cx:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = dk
	dp = ag
	goto cJ
cz:
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dm
	aN = dm
	goto cA
cB:
	m.StepsLeft = b - 1
	h3 = Fn2814(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dn = 1
	h4 = m.G1
	if h4 == dn {
		bw = D
		bx = aN
		by = ae
		bz = dn
		goto h
	}
	E = h3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = D
	*(*int64)(unsafe.Add(a, uint32(E+12))) = 0
	bu = E + 16
	goto cE
cF:
	do = 1
	m.StepsLeft = b - 1
	h7 = Fn2969(m, D, do)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == do {
		bw = D
		bx = E
		by = bu
		bz = 2
		goto h
	}
	bv = h7
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ia)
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
	bB = 16384 - bA
	du = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ir = base.B2i32(bB == du)
	if bB == du {
		goto b
	}
	ai = bB
	bC = ir
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5963(m, aO, ai)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = t
		f = ai
		g = aO
		h = bC
		i = 9
		goto a
	}
	goto aD
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = bD + 16
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if iv&32 != 0 {
		goto cP
	}
	dw = dv
cQ:
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ai
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dw + ix
	goto b
cP:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = iw
	goto cQ
aF:
	aR = 0
	iz = m.G1
	if iz == 2 {
		goto cR
	}
	j = n
	dx = aR
	dy = aR
cS:
	iH = m.G1
	if iH == 2 {
		goto cT
	}
	dz = aR
cU:
	iO = m.G1
	if iO == 0 {
		goto cV
	}
	aS = dx
	bF = dy
	dB = aR
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	bG = aS
	aT = bF
cY:
	iQ = m.G1
	if aT != 0 {
		goto cZ
	}
	dE = 1
c0:
	bH = 0
	iR = m.G1
	if base.B2i32(iR == bH)|base.B2i32(dz == bH) != 0 {
		goto c1
	}
	dF = bH
c2:
	if dF != 0 {
		goto c3
	}
	bI = bG
c4:
	iU = m.G1
	if iU == 0 {
		goto c5
	}
	dG = bI
	dH = aT
c6:
	F = dG
	bJ = dH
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
		f = aP
		g = n
		h = aQ
		i = 10
		goto a
	}
	bM = aj
	goto aG
cR:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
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
	bL = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aT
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
	aS = dA
	bF = -17
	dB = base.B2i32(uint32(dA&532676608) < 12582912)
	goto cW
cX:
	if dB != 0 {
		F = aS
		bJ = bF
		goto c7
	}
	dC = 127
	dD = int32(uint32(aS)>>22) & dC
	bG = dD
	aT = base.B2i32(dD != dC)
	goto cY
cZ:
	dE = iQ
	goto c0
c1:
	dF = dE
	goto c2
c3:
	m.StepsLeft = b - 1
	iS = Fn1919(m, j)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto c9
	}
	bI = iS
	goto c4
c5:
	m.StepsLeft = b - 1
	iV = Fn1926(m, bI)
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
	bK = dI
de:
	dJ = 66584576
	if bK&dJ != dJ {
		goto df
	}
	m.StepsLeft = b - 1
	i0 = Fn2810(m, j)
	a = m.M
	b = m.StepsLeft
	aj = i0 + bJ
	goto d
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bK = iZ
	goto de
dc:
	dI = 1879048193
	goto dd
df:
	aj = bJ + (int32(uint32(bK)>>17)&508 + 12)
	goto d
db:
	i1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aj = i1
	goto d
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = dK
	bO = base.B2i32(uint32(bM-dK) <= 16383)
	goto aI
aJ:
	if bO == 0 {
		aU = n
		dR = 16384
		goto aR
	}
	bP = base.I32_div_s(bN, int32(2))
	bQ = 2048
	jf = base.B2i32(bQ < bP)
	if bQ < bP {
		goto dg
	}
	dL = bQ
dh:
	G = dL
	dM = jf
	goto aK
dg:
	dL = bP
	goto dh
aL:
	m.StepsLeft = b - 1
	Fn5963(m, n, G)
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
	dS = aU + 16
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if jl&32 != 0 {
		goto di
	}
	dT = dS
dj:
	jn = *(*int32)(unsafe.Add(a, uint32(aU)+12))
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
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	B = bn
	N = L
	goto o
p:
	m.StepsLeft = c - 1
	Fn2345(m, B, 16875085, e)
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
	Fn5918(m, b)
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
	Fn1409(m, b)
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
	Fn1427(m, b, D)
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
	Fn2819(m, b, u)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	G = bZ
	H = e + 16
	goto W
X:
	m.StepsLeft = c - 1
	Fn2345(m, G, 16847601, H)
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
	Fn2455(m, I)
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
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	dJ = Fn5987(m, p, E)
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
	dT = Fn5987(m, p, d)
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
	ec = Fn1919(m, Z)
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
	ef = Fn1948(m, ax, az)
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
	ab = 950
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
	eL = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	aD = eL
	goto bp
bq:
	aE = 0
	m.StepsLeft = b - 1
	eN = Fn6480(m, ab, aB, aE, aC, aE, aD)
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
	fk = Fn4449(m, v, 5, 16845851, 3377)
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
	fS = Fn4449(m, w, 5, 16845851, 3377)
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
	f8 = Fn5987(m, p, x)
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
	gs = Fn1919(m, af)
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
	gv = Fn1948(m, aH, aJ)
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
	aN = 16780924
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
	g4 = Fn7115(m, ah, aj, aQ, aQ)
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
	g9 = Fn6300(m, aj)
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
	g8 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[3])))
	aR = R
	aS = g8
	goto t
cb:
	m.StepsLeft = b - 1
	Fn2392(m, ah, aN, aT, r)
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
	an = 950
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
	hH = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	aW = hH
	goto cl
cm:
	aX = 0
	m.StepsLeft = b - 1
	hJ = Fn6480(m, an, aU, aX, aV, aX, aW)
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
	ii = Fn6978(m, t, 3473, a5, a5)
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
	io = Fn4425(m, t)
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
	iC = Fn5987(m, p, A)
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
	iV = Fn1919(m, aq)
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
	iY = Fn1948(m, ba, bc)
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
	je = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = je
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2345(m, ar, 16831211, 0)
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
	jj = *(*int32)(unsafe.Add(a, _consts[4]))
	bj = jj
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2345(m, bj, 16831211, 0)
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
func Fn1477(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, H, I, J, K, L, t, N, O, b, u, P, Q, R, S, T int32
	var U, V, g, W, e, X, Y, h, i, v, w, Z, x, aa, ab, ac int32
	var y, d, ad, j, ae, z, af, ag, k, A, f, B, ah, p, C, ai int32
	var aj, D, ak, al, q, l, am, E, an, F, ao, ap, n, aq, ar, as int32
	var r, s, at, au, av, aw, ax, ay, G, az, aA, aB int32
	o = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	b = l0
	u = o
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	g = o
h:
	W = m.G1
	if W != 0 {
		goto i
	}
	e = base.B2i32(b == 0)
j:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto k
	}
	if e != 0 {
		n = e
		goto a
	}
	if b&3 != 0 {
		n = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		n = h
		goto a
	}
	i = h
	v = base.B2i32(h&16415 != 16389)
l:
	if v != 0 {
		goto m
	}
	w = 1
n:
	if w != 0 {
		goto o
	}
	d = i
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	l = d
r:
	am = m.G1
	if l != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	n = l
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = N
	u = O
	goto f
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = c
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto h
i:
	e = u
	goto j
k:
	i = e
	v = o
	goto l
m:
	w = X
	goto n
o:
	Z = m.G1
	x = 0
	if base.B2i32(Z == x)|base.B2i32(g == x) != 0 {
		goto A
	}
B:
	ab = m.G1
	if ab != 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ac
D:
	d = y
	goto p
A:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = i
		s = 0
		goto b
	}
	goto B
C:
	y = i
	goto D
q:
	if d&4096 != 0 {
		goto E
	}
	if d&8192 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	f = d
G:
	if f&8192 != 0 {
		goto H
	}
	if f&16777216 != 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = al
d:
	l = base.B2i32(q < 33)
	goto r
E:
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if j == 0 {
		k = d
		goto c
	}
	if j&3 != 0 {
		k = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ae&8 != 0 {
		k = d
		goto c
	}
	z = j + 16
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ag
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k&-4173825 | 8192
	m.StepsLeft = c
	return b
F:
	A = d & -4165633
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	f = A
	goto G
H:
	if f&31 == 26 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = ah
K:
	C = 66584576
	if p&C != C {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+16))))
	D = aj - 12
M:
	q = int32(uint32(D) >> 2)
	goto d
J:
	if f&131072 != 0 {
		goto N
	}
	B = 1610612736
O:
	p = B
	goto K
N:
	B = 1879048193
	goto O
L:
	D = int32(uint32(p)>>17) & 508
	goto M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = ak
	goto d
s:
	E = am
	goto t
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(g == 1) != 0 {
		goto P
	}
Q:
	goto v
P:
	m.StepsLeft = c - 1
	Fn1427(m, b, 32)
	a = m.M
	c = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		r = l
		s = F
		goto b
	}
	goto Q
w:
	m.StepsLeft = c
	return b
x:
	m.StepsLeft = c - 1
	Fn2455(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = n
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	fp = Fn4447(m, aQ, 7, 16780924, 3361)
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
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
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
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fW = Fn2812(m, an, Q, aV, dc, aW, b7)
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
	Fn2813(m, D)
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
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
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
	gM = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	gH = Fn2812(m, a5, a2, a3, dA, a4, cf)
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
	Fn2813(m, E)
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
	g2 = Fn2889(m, 0, 4)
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
	Fn1572(m, F, f)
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
	Fn1572(m, F, aq)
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
	hx = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = hx
	goto bL
bM:
	m.StepsLeft = b - 1
	hz = Fn2825(m, bg, 24, 18004156)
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
	hF = Fn5846(m, cs, 18004228, cp)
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
	if bm == 18004156 {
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
	Fn2371(m, ae, 18004156)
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
	iw = Fn5854(m, bn, ac)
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
	Fn2819(m, A, ac)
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
	Fn2372(m, A, 16793575)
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
	i6 = Fn5657(m, bD)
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
	if bM == 18004156 {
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
	Fn2371(m, ai, 18004156)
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
	jP = Fn5854(m, bN, ag)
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
	Fn2819(m, B, ag)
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
	Fn2372(m, B, 16793575)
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
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dp, dq, dr, ds, dt, k, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, c, g, h, bQ, bR, aN, aO, bS, bT, bU, dE, dF, dG, dH, dI int32
	var dJ, dK, i, dL, dM, bV, aP, dN, bW, ai, aQ, O, D, aR, dO, aS int32
	var bX, dP, bY, aT, bZ, dQ, b0, b1, aj, aU, ak, P, dR, b2, aV, dS int32
	var dT, dU, dV, dW, b3, dX, dY, E, b4, dZ, d0, d1, d2, d3, d4, d5 int32
	var aW, d6, b5, al, b6, d7, am, d8, b7, d9, ea, aX, eb, Q, b8, ec int32
	var ed, aY, ee, ef, b9, eg, ca, eh, cb, cc, cd, ei, ej, ek, el, em int32
	var en, ce, eo, ep, eq, aZ, er, an, es, cf, cg, a0, a1, a2, et, ch int32
	var ci, ao, a3, a4, a5, eu, ev, cj, ck, cl, ap, F, e, d, R, ew int32
	var cm, ex, cn, a6, co, ey, ez, S, j, eA, eB, a7, cp, eC, cq, eD int32
	var eE, aq, cr, cs, ct, eF, cu, cv, ar, T, eG, a8, eH, eI, eJ, eK int32
	var eL, G, eM, eN, eO, eP, eQ, eR, as, a9, ba, bb, bc, cw, eS, eT int32
	var eU, eV, eW, eX, eY, cx, eZ, e0, bd, e1, cy, e2, e3, cz, e4, e5 int32
	var e6, e7, e8, e9, fa, H, fb, fc, fd, cA, cB, fe, be, ff, at, I int32
	var au, fg, cC, bf, fh, U, fi, fj, fk, fl, fm, V, fn, fo, fp, fq int32
	var fr, W, J, cD, cE, bg, fs, ft, fu, fv, fw, fx, fy, av, fz, fA int32
	var cF, fB, fC, bh, y, fD, aw, fE, cG, fF, fG, ax, fH, fI, ay, fJ int32
	var fK, cH, fL, bi, fM, fN, fO, bj, bk, bl, fP, cI, fQ, fR, fS, bm int32
	var bn, bo, bp, bq, fT, fU, fV, fW, fX, fY, X, fZ, f0, f1, f2, br int32
	var bs, bt, z, f3, cJ, K, B, az, f4, f5, Y, f6, cK, f7, f8, f9 int32
	var bu, ga, cL, gb, aA, gc, cM, gd, ge, cN, gf, Z, cO, aB, bv, aa int32
	var gg, gh, gi, gj, cP, ab, gk, cQ, gl, aC, aD, gm, aE, aF, gn, cR int32
	var cS, cT, cU, L, bw, aG, gp, gq, gr, cV, v, A, f, bx, cW, gs int32
	var gt, cX, gu, ac, w, gv, cY, gw, gx, gy, by, gz, bz, bA, gA, gB int32
	var gC, aH, gD, cZ, c0, c1, gE, c2, c3, bB, gF, bC, gG, gH, gI, gJ int32
	var gK, bD, gL, gM, gN, ad, c4, c5, gO, gP, gQ, gR, gS, gT, gU, c6 int32
	var gV, c7, gW, aI, aJ, gX, c8, bE, gY, gZ, C, g0, bF, c9, g1, da int32
	var db, g2, g3, g4, g5, g6, g7, bG, g8, g9, ha, dc, hb, bH, hc, bI int32
	var hd, aK, he, bJ, dd, aL, de, df, dg, dh, di, dj, dk, dl, dm, hf int32
	var dn, ae, N, af, ag, ah, hg, bK, bL, aM, bM, bN, bO, bP, hh, do int32
	var hi, hj, l, n, o, p, q, r, s, t, hk, hl, hm, hn, ho, hp int32
	var u, hq, hr, hs int32
	_ = fQ
	x = 0
	dp = m.G1
	if dp == 2 {
		goto p
	}
	c = l0
	g = l1
	h = l2
	bQ = x
	bR = x
	aN = x
	aO = x
	bS = x
	bT = x
	bU = x
q:
	dE = m.G1
	if dE == 2 {
		goto r
	}
	i = x
s:
	dL = m.G1
	if dL == 0 {
		goto t
	}
	ai = bQ
	aQ = bR
	O = bS
	D = bT
	aR = bU
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	aj = ai
	aU = aQ
	ak = aN
	P = aO
w:
	dR = m.G1
	b2 = 0
	if base.B2i32(dR == b2)|base.B2i32(i == b2) != 0 {
		goto x
	}
	an = aU
y:
	es = m.G1
	if es == 0 {
		goto z
	}
	cg = aj
	a0 = an
	a1 = ak
	a2 = P
A:
	et = m.G1
	if et == 0 {
		goto B
	}
	ao = cg
	a3 = a0
	a4 = a1
	a5 = a2
e:
	eu = m.G1
	if eu != 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = ev
	ck = 0
	cl = base.B2i32(ao == 1)
D:
	ap = ao
	F = a3
	e = cj
	d = ck
	R = cl
f:
	ew = m.G1
	if ew == 0 {
		goto E
	}
	S = ap
	j = R
F:
	eA = m.G1
	if eA == 0 {
		goto G
	}
	ar = S
	T = F
H:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	be = g
J:
	ff = m.G1
	if ff == 0 {
		ae = c
		N = be
		af = ar
		ag = T
		ah = j
		goto b
	}
	at = be
	I = ar
	au = T
K:
	fg = m.G1
	if fg == 0 {
		goto L
	}
	bf = c
M:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	br = bf
	bs = at
	bt = I
	z = au
g:
	f3 = m.G1
	if f3 == 0 {
		goto P
	}
	K = br
	B = bs
	az = bt
Q:
	f4 = m.G1
	if f4 == 0 {
		goto R
	}
	Y = az
S:
	f6 = m.G1
	if Y != 0 {
		goto T
	}
	cK = 1
U:
	if cK != 0 {
		goto V
	}
	cL = Y
W:
	gb = m.G1
	if gb != 0 {
		goto X
	}
	aA = O + 12
Y:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	cN = aA
aa:
	gf = m.G1
	if gf == 0 {
		goto ab
	}
	aB = K
	bv = cN
	aa = z
ac:
	gg = m.G1
	if gg|aB == 0 {
		ab = aa >> 1
		goto ad
	}
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	cP = aB
af:
	ab = cP
ad:
	gk = m.G1
	if gk == 0 {
		goto ag
	}
	cS = ab
	cT = bv
	cU = aa
ah:
	L = cS
	bw = cT
	aG = cU
h:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	cV = B
	v = bw
	A = j
aj:
	f = L
	bx = cV
	cW = aG
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto al
	}
	ac = bx
	w = cW
am:
	gv = m.G1
	if ac != 0 {
		goto an
	}
	cY = 1
ao:
	if cY != 0 {
		goto ap
	}
	bA = ac
aq:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(i == 7) != 0 {
		goto ar
	}
	aH = bA
as:
	gD = m.G1
	if gD == 0 {
		goto at
	}
	c0 = aH
au:
	c1 = c0
av:
	gE = m.G1
	if gE == 0 {
		goto aw
	}
	bB = c1
ax:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(i == 8) != 0 {
		goto ay
	}
	bH = bB
az:
	hc = m.G1
	if hc == 0 {
		ae = f
		N = bH
		af = v
		ag = w
		ah = A
		goto b
	}
	bI = bH
i:
	hd = m.G1
	if hd == 0 {
		goto aA
	}
	df = f
	dg = bI
	dh = w
aB:
	di = df
	dj = dg
	dk = v
	dl = dh
	dm = A
aC:
	hf = m.G1
	if hf != 0 {
		goto aD
	}
	dn = 2
aE:
	ae = di
	N = dn
	af = dk
	ag = dl
	ah = dm
b:
	hg = m.G1
	if hg == 0 {
		goto aF
	}
	bK = ae
	bL = N
	aM = af
	bM = ag
	bN = ah
	bO = e
	bP = d
j:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(i == 9) != 0 {
		goto aG
	}
aH:
	hj = m.G1
	if hj == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 40
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = du
	g = dD
	h = dv
	bQ = dw
	bR = dx
	aN = dy
	aO = dz
	bS = dA
	bT = dB
	bU = dC
	goto q
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = t
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aR
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 40
	m.StepsLeft = b
	return 0
r:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	i = dK
	goto s
t:
	dM = m.G0
	bV = dM - 16
	m.G0 = bV
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP&8192 != 0 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bW = dN
aK:
	ai = base.B2i32(c <= 0)
	aQ = aP
	O = bV
	D = 1
	aR = bW
	goto u
aJ:
	bW = int32(uint32(aP)>>15) & 127
	goto aK
v:
	if ai != 0 {
		cg = ai
		a0 = aQ
		a1 = aN
		a2 = aO
		goto A
	}
	aS = 2
	bX = *(*int32)(unsafe.Add(a, uint32(c<<(uint(aS)%32)+g-4)))
	dP = m.G0
	bY = 16
	aT = dP - bY
	m.G0 = aT
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bZ
	dQ = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn6940(m, dQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + bY
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		ao = c
		a3 = aS
		a4 = b1
		a5 = bX
		goto e
	}
	aj = c
	aU = aS
	ak = b1
	P = bX
	goto w
x:
	aV = 0
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	E = P
	b4 = aV
aM:
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	aW = aV
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	al = b4
	b6 = aV
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	am = al
aS:
	d8 = m.G1
	b7 = 0
	if base.B2i32(d8 == b7)|base.B2i32(aW == b7) != 0 {
		goto aT
	}
	aX = E
aU:
	eb = m.G1
	if eb == 0 {
		goto aV
	}
	Q = aX
	b8 = am
aW:
	ec = m.G1
	if ec == 0 {
		goto aX
	}
	aY = b8
aY:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aW == 1) != 0 {
		goto aZ
	}
	ca = Q
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	er = m.G1
	if er == 1 {
		l = c
		n = g
		o = aj
		p = aU
		q = ak
		r = P
		s = D
		t = 0
		goto a
	}
	an = aZ
	goto y
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(b3)))
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	E = dX
	b4 = dY
	goto aM
k:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cd
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cb
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	aZ = 0
	goto c
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aW = d5
	goto aO
aP:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	al = b5
	b6 = b5 & 32768
	goto aQ
aR:
	if b6 != 0 {
		Q = E
		b8 = al
		goto aW
	}
	am = int32(uint32(al)>>16) & 15
	goto aS
aT:
	m.StepsLeft = b - 1
	d9 = Fn3097(m, E, am)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		cb = E
		cc = am
		cd = 0
		goto k
	}
	aX = d9
	goto aU
aV:
	aZ = aX
	goto c
aX:
	ed = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aY = ed
	goto aY
aZ:
	m.StepsLeft = b - 1
	ef = Fn3097(m, Q, aY)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eg = m.G1
	if eg == b9 {
		cb = Q
		cc = aY
		cd = b9
		goto k
	}
	ca = ef
	goto a0
a1:
	aZ = ca
	goto c
z:
	cf = aj - 1
	if cf != 0 {
		ao = cf
		a3 = an
		a4 = ak
		a5 = P
		goto e
	}
	ap = 0
	F = an
	e = 2
	d = D
	R = 1
	goto f
B:
	ch = 0
	if !(c < ch) {
		ci = 2
		ap = ch
		F = ci
		e = ci
		d = D
		R = 1
		goto f
	}
	bK = c
	bL = g
	aM = c
	bM = a0
	bN = a1
	bO = a2
	bP = D
	goto j
C:
	cj = a5
	ck = D
	cl = a4
	goto D
E:
	if R == 0 {
		bK = c
		bL = g
		aM = ap
		bM = F
		bN = R
		bO = e
		bP = d
		goto j
	}
	cm = 0
	ex = m.G0
	cn = 16
	a6 = ex - cn
	m.G0 = a6
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = co
	ey = *(*int32)(unsafe.Add(a, uint32(co+8)))
	m.StepsLeft = b - 1
	ez = Fn6941(m, ey)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + cn
	S = base.B2i32(ez != cm)
	j = base.B2i32(d == cm)
	goto F
G:
	if j != 0 {
		at = g
		I = S
		au = F
		goto K
	}
	if S != 0 {
		br = c
		bs = g
		bt = S
		z = F
		goto g
	}
	eB = m.G0
	a7 = eB - 16
	m.G0 = a7
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cp
	eC = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	cq = Fn6958(m, eC)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		goto a2
	}
	aq = 0
a3:
	m.G0 = a7 + 16
	cr = 0
	cs = base.B2i32(aq&1 == cr)
	if cs == cr {
		goto a4
	}
	m.StepsLeft = b - 1
	eF = Fn6298(m, aq)
	a = m.M
	b = m.StepsLeft
	cu = cs
	cv = eF
a5:
	ar = cu
	T = cv
	goto H
a2:
	eD = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+32)))
	aq = eE
	goto a3
a4:
	ct = aq << 8
	cu = ct
	cv = ct | 14
	goto a5
I:
	a8 = 0
	eH = m.G1
	if eH == 2 {
		goto a6
	}
	as = h
	a9 = T
	ba = c
	bb = g
	bc = a8
	cw = a8
a7:
	eS = m.G1
	if eS == 2 {
		goto a8
	}
	cx = a8
a9:
	eZ = m.G1
	if eZ == 0 {
		goto ba
	}
	bd = cw
bb:
	e1 = m.G1
	cy = 0
	if base.B2i32(e1 == cy)|base.B2i32(cx == cy) != 0 {
		goto bc
	}
	cz = as
bd:
	e4 = m.G1
	if e4 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cB = 1
	fe = m.G1
	if fe == cB {
		l = c
		n = g
		o = ar
		p = T
		q = j
		r = e
		s = d
		t = cB
		goto a
	}
	be = cA
	goto J
a6:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 24
	eL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	as = eM
	a9 = eN
	ba = eO
	bb = eP
	bc = eQ
	cw = eR
	goto a7
bf:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bd
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	cA = 0
	goto l
a8:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cx = eY
	goto a9
ba:
	m.StepsLeft = b - 1
	e0 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	bd = e0
	goto bb
bc:
	m.StepsLeft = b - 1
	e2 = Fn2194(m, as, a9, ba, bb, bc, bd)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bf
	}
	cz = e2
	goto bd
be:
	cA = cz
	goto l
L:
	cC = base.B2i32(I == 0)
	if I == 0 {
		br = cC
		bs = at
		bt = I
		z = au
		goto g
	}
	bf = cC
	goto M
N:
	U = 0
	fi = m.G1
	if fi == 2 {
		goto bg
	}
	W = 16878565
	J = U
	cD = U
	cE = U
	bg = U
bh:
	fs = m.G1
	if fs == 2 {
		goto bi
	}
	av = U
bj:
	fz = m.G1
	if fz == 0 {
		goto bk
	}
	bh = cD
	y = cE
bl:
	fD = m.G1
	if fD == 0 {
		goto bm
	}
	aw = bh
bn:
	fE = m.G1
	cG = 0
	if base.B2i32(fE == cG)|base.B2i32(av == cG) != 0 {
		goto bo
	}
	ax = aw
bp:
	fH = m.G1
	if fH == 0 {
		goto bq
	}
	ay = bg
br:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(av == 1) != 0 {
		goto bs
	}
	bi = J
bt:
	fM = m.G1
	if fM == 0 {
		goto bu
	}
	bj = W
	bk = bi
	bl = ax
bv:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(av == 2) != 0 {
		goto bw
	}
m:
	fS = m.G1
	if fS == 0 {
		goto bx
	}
n:
	f2 = m.G1
	if f2 == 1 {
		l = bf
		n = at
		o = I
		p = au
		q = j
		r = e
		s = d
		t = 2
		goto a
	}
	goto O
bg:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 20
	fm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	fo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = fn
	J = fr
	cD = fo
	cE = fp
	bg = fq
	goto bh
d:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bq
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bp
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	goto n
bi:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	av = fy
	goto bj
bk:
	fA = m.G0
	cF = fA - 16
	m.G0 = cF
	m.StepsLeft = b - 1
	fB = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bh = base.B2i32(fC == 2)
	y = cF
	goto bl
bm:
	if bh != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = J
	aw = y + 8
	goto bn
bo:
	m.StepsLeft = b - 1
	fF = Fn7181(m, aw)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bm = W
		bn = J
		bo = aw
		bp = bg
		bq = 0
		goto d
	}
	ax = fF
	goto bp
bq:
	fI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ay = fI
	goto br
bs:
	m.StepsLeft = b - 1
	fK = Fn2352(m, 0, ax, ay, W, J)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fL = m.G1
	if fL == cH {
		bm = W
		bn = J
		bo = ax
		bp = ay
		bq = cH
		goto d
	}
	bi = fK
	goto bt
bu:
	fN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bi
	fO = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = fN
	bk = fO
	bl = y + 12
	goto bv
bw:
	cI = 1
	m.StepsLeft = b - 1
	fQ = Fn7065(m, bj, bk, cI, bl)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cI {
		bm = bj
		bn = bk
		bo = bl
		bp = ay
		bq = 2
		goto d
	}
	goto m
bx:
	m.G0 = y + 16
	goto n
P:
	cJ = 2
	K = aR - 1
	B = cJ
	az = base.B2i32(z == cJ)
	goto Q
R:
	if az != 0 {
		L = K
		bw = az
		aG = z
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = f5
	goto S
T:
	cK = f6
	goto U
V:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(i == 3) != 0 {
		goto by
	}
	bu = Y
bz:
	ga = m.G1
	if ga == 0 {
		goto bA
	}
bB:
	cL = bu
	goto W
by:
	m.StepsLeft = b - 1
	f8 = Fn6292(m, 16792921, 6)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		l = K
		n = B
		o = Y
		p = z
		q = j
		r = e
		s = d
		t = 3
		goto a
	}
	bu = f8
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[10])) = bu
	goto bB
X:
	aA = cL
	goto Y
Z:
	cM = 1
	m.StepsLeft = b - 1
	gd = Fn1828(m, z, 18627784, cM, aA)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cM {
		l = K
		n = B
		o = aA
		p = z
		q = j
		r = e
		s = d
		t = 4
		goto a
	}
	cN = gd
	goto aa
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cO = base.B2i32(Z == 10)
	if Z == 10 {
		L = K
		bw = cO
		aG = Z
		goto h
	}
	aB = base.B2i32(Z&1 == 0)
	bv = cO
	aa = Z
	goto ac
ae:
	m.StepsLeft = b - 1
	gi = Fn4254(m, aa)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		l = aB
		n = B
		o = bv
		p = aa
		q = j
		r = e
		s = d
		t = 5
		goto a
	}
	cP = gi
	goto af
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ&8192 != 0 {
		goto bC
	}
	gl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aC = gl
bD:
	if ab < 0 {
		goto bE
	}
	aE = ab
bF:
	aF = aC - 1
	gn = base.B2i32(aE < aF)
	if aE < aF {
		goto bG
	}
	cR = aF
bH:
	cS = cR
	cT = gn
	cU = aF
	goto ah
bC:
	aC = int32(uint32(cQ)>>15) & 127
	goto bD
bE:
	aD = ab + aC
	gm = base.B2i32(aD < 0)
	if aD < 0 {
		di = aD
		dj = B
		dk = gm
		dl = aC
		dm = j
		goto aC
	}
	aE = aD
	goto bF
bG:
	cR = aE
	goto bH
ai:
	gq = base.B2i32(L < 0)
	if L < 0 {
		ae = L
		N = B
		af = gq
		ag = aG
		ah = j
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	cV = gr
	v = h + 12
	A = h + 20
	goto aj
al:
	if bx&8192 != 0 {
		goto bI
	}
	gt = *(*int32)(unsafe.Add(a, uint32(A)))
	cX = gt
bJ:
	gu = *(*int32)(unsafe.Add(a, uint32(cX+f<<2)))
	ac = base.B2i32(d == 0)
	w = gu
	goto am
bI:
	cX = v
	goto bJ
an:
	cY = gv
	goto ao
ap:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(i == 6) != 0 {
		goto bK
	}
	by = ac
bL:
	gz = m.G1
	if gz == 0 {
		goto bM
	}
	bA = by
	goto aq
bK:
	m.StepsLeft = b - 1
	gx = Fn7129(m, w)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		l = f
		n = ac
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 6
		goto a
	}
	by = gx
	goto bL
bM:
	bz = by & -3
	if bz != 0 {
		c1 = bz
		goto av
	}
	bI = bz
	goto i
ar:
	m.StepsLeft = b - 1
	gB = Fn1474(m, w, e)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		l = f
		n = bA
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 7
		goto a
	}
	aH = gB
	goto as
at:
	cZ = base.B2i32(aH == 0)
	if aH == 0 {
		bI = cZ
		goto i
	}
	c0 = cZ
	goto au
aw:
	c2 = base.B2i32(1073741823 < uint32(f))
	if c2 != 0 {
		bB = c2
		goto ax
	}
	c3 = 1
	ae = f
	N = f<<(uint(c3)%32) | c3
	af = v
	ag = w
	ah = A
	goto b
ay:
	bC = 0
	gG = m.G1
	if gG == 2 {
		goto bN
	}
	ad = f
	c4 = bC
	c5 = bC
bO:
	gO = m.G1
	if gO == 2 {
		goto bP
	}
	c6 = bC
bQ:
	gV = m.G1
	if gV == 0 {
		goto bR
	}
	aI = c4
	aJ = c5
bS:
	gX = m.G1
	c8 = 0
	if base.B2i32(gX == c8)|base.B2i32(c6 == c8) != 0 {
		goto bT
	}
	C = aI
bU:
	g0 = m.G1
	if g0 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hb = m.G1
	if hb == 1 {
		l = f
		n = bB
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 8
		goto a
	}
	bH = dc
	goto az
bN:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bD)))
	gM = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ad = gL
	c4 = gM
	c5 = gN
	goto bO
bW:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aJ
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	dc = 0
	goto o
bP:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	c6 = gU
	goto bQ
bR:
	c7 = ad >> 31
	gW = *(*int32)(unsafe.Add(a, _consts[11]))
	aI = gW
	aJ = c7 ^ ad - c7
	goto bS
bT:
	bE = 1
	m.StepsLeft = b - 1
	gY = Fn1604(m, aI, bE, bE)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == bE {
		goto bW
	}
	C = gY
	goto bU
bV:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if bF&16384 != 0 {
		goto bX
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = aJ
	da = bF
	db = 1
bY:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = db
	if ad < 0 {
		goto bZ
	}
b0:
	dc = C
	goto o
bX:
	c9 = bF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	da = c9
	db = aJ
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(C))) = da & -8193
	goto b0
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK&8192 != 0 {
		goto b1
	}
	he = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = he
b2:
	if f < bJ {
		goto b3
	}
	dd = bJ
b4:
	aL = dd - 1
	de = base.B2i32(0 <= aL)
	if 0 <= aL {
		f = aL
		bx = aK
		cW = de
		goto ak
	}
	df = aL
	dg = aK
	dh = de
	goto aB
b1:
	bJ = int32(uint32(aK)>>15) & 127
	goto b2
b3:
	dd = f
	goto b4
aD:
	dn = dj
	goto aE
aF:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
aG:
	do = 1
	m.StepsLeft = b - 1
	Fn6954(m, aM, 0, do)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == do {
		l = bK
		n = bL
		o = aM
		p = bM
		q = bN
		r = bO
		s = bP
		t = 9
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, h, a4, a5, T, ae, af, ag, ah, ai, a6 int32
	var a7, aj, ak, al, am, cb, cc, cd, ce, cf, cg, ch, o, ci, cj, a8 int32
	var a9, aD, U, O, ck, V, cl, ba, aE, bb, cm, an, ao, cn, bc, bd int32
	var co, cp, l, cq, cr, be, cs, bf, bg, aF, ap, ct, bh, bi, cu, cv int32
	var bj, W, aG, aH, i, cw, bk, bl, bm, bn, p, t, j, bo, bp, X int32
	var Y, bq, aI, g, br, q, r, cx, bs, aJ, cy, aq, cz, cA, bt, bu int32
	var cB, bv, bw, ar, aK, aL, s, cC, cD, cE, f, cF, bx, as, P, n int32
	var cG, cH, by, cI, at, k, cJ, cK, cL, J, cM, bz, Q, bA, cN, cO int32
	var au, cP, cQ, cR, av, cS, cT, cU, aw, bB, aM, aN, cV, aO, bC, Z int32
	var K, cW, cX, aa, ax, cY, ay, aP, aQ, cZ, c0, c1, az, aR, aS, L int32
	var R, c2, bD, bE, bF, bG, ab, ac, N, bH, S, bI, c3, bJ, c4, c5 int32
	var bK, c6, aT, bL, c7, c8, bM, c9, aU, aA, ad, da, db, dc, bN, aV int32
	var bO, bP, bQ, aW, aX, aB, aY, aZ, a0, a1, a2, dd, a3, de, aC, df int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	c = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	h = l0
	a4 = c
	a5 = c
	T = c
	ae = c
	af = c
	ag = c
	ah = c
	ai = c
	a6 = c
	a7 = c
	aj = c
	ak = c
	al = c
	am = c
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	o = c
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	aD = a4
	U = a5
	O = a6
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	an = aD
	ao = a7
q:
	cn = m.G1
	bc = 0
	if base.B2i32(cn == bc)|base.B2i32(o == bc) != 0 {
		goto r
	}
	l = T
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	aF = h
	ap = an
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	W = aF
	aG = ap
	aH = l
	i = ao
c:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	bl = aH
	bm = ae
	bn = ah
	p = aj
	t = am
z:
	j = W
	bo = aG
	bp = U
	X = bl
	Y = bm
	bq = af
	aI = ag
	g = bn
	br = ai
	q = ak
	r = al
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto B
	}
	ar = bo
	aK = bp
	aL = bq
	s = br
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	f = aI
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	as = ar
	P = aK
	n = aL
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	at = as
	k = Y
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	J = X
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	bz = at
M:
	Q = bz
	bA = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto O
	}
	au = bA
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
	av = au
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto S
	}
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	aM = Q
	aN = av
V:
	cV = m.G1
	if cV == 0 {
		az = j
		aR = aM
		aS = aN
		L = J
		R = k
		goto d
	}
	aO = aM
	bC = aN
	Z = J
	K = k
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	ay = j
	aP = aO
	aQ = bC
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 6) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	az = ay
	aR = aP
	aS = aQ
	L = Z
	R = K
d:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
	bF = aR
	bG = n
	ab = q
	ac = r
ad:
	N = bF
	bH = aS
	S = bG
	bI = s
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto af
	}
	aA = bH
	ad = bI
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 7) != 0 {
		goto ah
	}
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	bP = aA
	bQ = S
ak:
	aW = az
	aX = bP
	aB = L
	aY = R
	aZ = bQ
	a0 = ad
	a1 = ab
	a2 = ac
e:
	dd = m.G1
	if dd == 0 {
		goto al
	}
am:
	aC = aB
b:
	df = m.G1
	if df == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 60
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = bW
	a4 = bX
	a5 = bY
	T = ca
	ae = bZ
	af = b0
	ag = b1
	ah = b2
	ai = b3
	a6 = b4
	a7 = b5
	aj = b6
	ak = b7
	al = b8
	am = b9
	goto k
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = I
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 60
	m.StepsLeft = b
	return 0
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto m
n:
	cj = m.G0
	a8 = cj - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = a9
	U = a9 & 8192
	O = a8
	goto o
p:
	if U == 0 {
		goto ao
	}
	ba = int32(uint32(aD) >> 15)
	aE = ba & 127
	if aE != 0 {
		W = h
		aG = ba
		aH = T
		i = aE
		goto c
	}
	bb = aE
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	an = cm
	ao = bb
	goto q
ao:
	V = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if V == 0 {
		bb = V
		goto ap
	}
	cl = base.B2i32(0 < V)
	if 0 < V {
		W = h
		aG = cl
		aH = T
		i = V
		goto c
	}
	aC = 0
	goto b
r:
	bd = 0
	m.StepsLeft = b - 1
	co = Fn1414(m, an, bd)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = h
		v = an
		w = U
		x = T
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bd
		goto a
	}
	l = co
	goto s
t:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cr&32 != 0 {
		goto aq
	}
	be = h + 20
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = cs
ar:
	aF = bf
	ap = bg
	goto u
aq:
	bf = h
	bg = h + 12
	goto ar
v:
	bh = 0
	m.StepsLeft = b - 1
	Fn1418(m, l, bh, bh, ap, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cu = m.G1
	if cu == bi {
		u = aF
		v = ap
		w = U
		x = l
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bi
		goto a
	}
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		aC = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj & -4161537
	aC = l
	goto b
y:
	bk = 0
	bl = bk
	bm = -1
	bn = bk
	p = W + 12
	t = W + 20
	goto z
B:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = bs & 8192
	if aJ != 0 {
		goto as
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = cy
at:
	cz = base.B2i32(aq <= g)
	if aq <= g {
		goto au
	}
	if aJ != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = cA
aw:
	bu = g << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	bv = bu
	bw = cB
ax:
	ar = bw
	aK = bv
	aL = aq
	s = aJ
	goto C
as:
	aq = int32(uint32(bs)>>15) & 127
	goto at
au:
	bv = cz
	bw = 2
	goto ax
av:
	bt = p
	goto aw
D:
	m.StepsLeft = b - 1
	cD = Fn4447(m, ar, 7, 16780924, 3361)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = j
		v = ar
		w = aK
		x = X
		y = Y
		z = aL
		A = aI
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 2
		goto a
	}
	f = cD
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bx & 8192
	P = base.B2i32(0 <= Y)
	n = bx
	goto G
H:
	if P != 0 {
		aO = as
		bC = P
		Z = X
		K = Y
		goto W
	}
	if as != 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	by = cH
az:
	cI = *(*int32)(unsafe.Add(a, _consts[5]))
	at = cI
	k = by
	goto I
ay:
	by = int32(uint32(n)>>15) & 127
	goto az
J:
	m.StepsLeft = b - 1
	cK = Fn1414(m, at, k)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = j
		v = at
		w = P
		x = X
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 3
		goto a
	}
	J = cK
	goto K
L:
	if k <= 0 {
		aW = j
		aX = P
		aB = J
		aY = k
		aZ = n
		a0 = s
		a1 = q
		a2 = r
		goto e
	}
	bz = 0
	goto M
O:
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	au = cO
	goto P
Q:
	m.StepsLeft = b - 1
	cQ = Fn1414(m, au, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		u = j
		v = Q
		w = au
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 4
		goto a
	}
	av = cQ
	goto R
S:
	m.StepsLeft = b - 1
	Fn1426(m, J, Q, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = j
		v = Q
		w = av
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 5
		goto a
	}
	goto T
U:
	aw = Q + 1
	bB = base.B2i32(k != aw)
	if k != aw {
		Q = aw
		bA = bB
		goto N
	}
	aM = aw
	aN = bB
	goto V
X:
	if aO != 0 {
		goto aA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aa = cX
aB:
	ax = base.B2i32(K != aa)
	if ax == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = cY
	aP = aa
	aQ = ax
	goto Y
aA:
	aa = int32(uint32(n)>>15) & 127
	goto aB
aC:
	if K != 0 {
		az = j
		aR = aa
		aS = ax
		L = Z
		R = K
		goto d
	}
	aW = j
	aX = ax
	aB = Z
	aY = 0
	aZ = n
	a0 = s
	a1 = q
	a2 = r
	goto e
Z:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 16938253, O)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = ay
		v = aP
		w = aQ
		x = Z
		y = K
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bD = 12
	bE = 0
	bF = bE
	bG = bE
	ab = f + bD
	ac = L + bD
	goto ad
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bJ&8192 == 0 {
		goto aD
	}
	if uint32(N) < uint32(int32(uint32(bJ)>>15)&127) {
		bK = ac
		goto f
	}
	aT = 2
g:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&8192 == 0 {
		goto aE
	}
	if uint32(N) < uint32(int32(uint32(bL)>>15)&127) {
		bM = ab
		goto h
	}
	aU = 2
i:
	aA = aU
	ad = aT
	goto ag
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK+S)))
	aT = c6
	goto g
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	bK = c5
	goto f
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N < c4 {
		goto aF
	}
	aT = 2
	goto g
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	aU = c9
	goto i
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bM = c8
	goto h
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if N < c7 {
		goto aG
	}
	aU = 2
	goto i
ah:
	m.StepsLeft = b - 1
	Fn1426(m, ad, g, aA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = az
		v = N
		w = aA
		x = L
		y = R
		z = S
		A = f
		B = g
		C = ad
		D = i
		E = p
		F = ab
		G = ac
		H = t
		I = 7
		goto a
	}
	goto ai
aj:
	bN = S + 4
	aV = N + 1
	bO = base.B2i32(R != aV)
	if R != aV {
		N = aV
		bH = bO
		S = bN
		bI = ad
		goto ae
	}
	bP = bO
	bQ = bN
	goto ak
al:
	a3 = g + 1
	de = base.B2i32(a3 != i)
	if a3 != i {
		j = aW
		bo = de
		bp = aX
		X = aB
		Y = aY
		bq = aZ
		aI = f
		g = a3
		br = a0
		q = a1
		r = a2
		goto A
	}
	goto am
an:
	m.G0 = O + 16
	m.StepsLeft = b
	return aC
}
func Fn1786(m *base.Module, l0 int32, l1 int32) int32 {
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
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = dD
	ae = bG
	goto ba
bb:
	if ad == 0 {
		goto bh
	}
	dF = *(*int32)(unsafe.Add(a, _consts[13]))
	if dF == 0 {
		a4 = ad
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bH
	af = bH
	goto bc
bh:
	a4 = 18637072
	goto k
bd:
	m.StepsLeft = b - 1
	dH = Fn7216(m, af)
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
	d1 = Fn5818(m, P, ai, Q)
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
	eq = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = eq
	ar = b0
	goto bq
br:
	if aq == 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, _consts[13]))
	if es == 0 {
		a9 = aq
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b1
	as = b1
	goto bs
bx:
	a9 = 18637072
	goto n
bt:
	m.StepsLeft = b - 1
	eu = Fn7216(m, as)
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
	eO = Fn5818(m, S, av, T)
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
	fg = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = fg
	aE = co
	goto bG
bH:
	if aD == 0 {
		goto bN
	}
	fi = *(*int32)(unsafe.Add(a, _consts[13]))
	if fi == 0 {
		bl = aD
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bI
bN:
	bl = 18637072
	goto q
bJ:
	m.StepsLeft = b - 1
	fk = Fn7216(m, aF)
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
	fF = Fn5818(m, V, aI, W)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[12]))
	aQ = f4
	aR = cK
	goto bW
bX:
	if aQ == 0 {
		goto b3
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[13]))
	if f6 == 0 {
		br = aQ
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cL
	aS = cL
	goto bY
b3:
	br = 18637072
	goto t
bZ:
	m.StepsLeft = b - 1
	f8 = Fn7216(m, aS)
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
	gt = Fn5818(m, Z, aV, aa)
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
func Fn1927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cy, cz, cA, cB, cC, q, cD, cE, cF, cG, cH, cI, cJ, c, e int32
	var a8, U, a9, r, n, cK, cL, cM, cN, cO, cP, cQ, o, cR, cS, ba int32
	var cT, V, d, cU, W, cV, bb, E, cW, cX, cY, cZ, c0, X, c1, c2 int32
	var c3, c4, Y, bc, bd, be, c5, c6, c7, c8, c9, da, db, bf, dc, dd int32
	var az, bg, bh, bi, bj, bk, de, Z, df, bl, aa, bm, ab, dg, bn, dh int32
	var bo, bp, bq, br, bs, di, aA, aB, dj, bt, dk, dl, dm, dn, do, dp int32
	var dq, dr, ac, ds, dt, du, dv, bu, dw, bv, ad, dx, bw, F, ae, dy int32
	var G, dz, dA, bx, dB, af, dC, dD, ag, H, dE, by, bz, dF, aC, dG int32
	var aD, aE, I, J, bA, bB, bC, bD, aF, aG, bE, bF, aH, K, aI, k int32
	var dH, dI, ah, dJ, ai, dK, bG, aj, dL, aJ, B, bH, bI, bJ, bK, aK int32
	var bL, bM, bN, aL, bO, bP, dM, L, bQ, bR, bS, C, bT, aM, ak, al int32
	var dN, dO, dP, aN, dQ, N, am, an, dR, dS, dT, dU, bU, ao, bV, dV int32
	var bW, p, dW, h, dX, dY, bX, dZ, bY, ap, O, P, Q, d0, d1, aq int32
	var d2, ar, d3, bZ, as, d4, aO, D, b0, b1, b2, b3, aP, b4, b5, b6 int32
	var aQ, b7, b8, d5, R, aR, b9, ca, cb, aS, cc, aT, d6, cd, ce, cf int32
	var cg, d7, aU, aV, aW, ch, S, aX, at, aY, aZ, d8, d9, ea, ci, l int32
	var f, i, g, j, eb, ec, au, ed, ee, a0, ef, cj, eg, T, eh, av int32
	var ei, a1, ej, a2, ek, ck, el, a3, a4, a5, aw, em, en, cl, cm, eo int32
	var cn, a6, ep, eq, ax, ay, er, es, et, co, cp, cq, eu, ev, a7, ew int32
	var ex, ey, s, t, u, v, w, x, y, ez, eA, eB, eC, eD, eE, z int32
	var eF, eG, eH int32
	var cr, cs, ct, cu, cv, cw, cx int64
	A = 0
	cy = m.G1
	if cy == 2 {
		goto m
	}
	c = l0
	e = l1
	a8 = A
	U = A
	a9 = A
	r = A
	n = A
n:
	cK = m.G1
	if cK == 2 {
		goto o
	}
	o = A
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	V = a8
	d = a9
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	W = V
t:
	cV = m.G1
	bb = 0
	if base.B2i32(cV == bb)|base.B2i32(o == bb) != 0 {
		goto u
	}
v:
	bu = W
w:
	dw = m.G1
	if dw == 0 {
		goto x
	}
	ad = bu
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	F = ad
	ae = U
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	G = ae
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
	af = F
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	aH = af
	K = G
	aI = r
	k = n
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	aM = aH
	ak = K
	al = aI
I:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
	aN = aM
K:
	dQ = m.G1
	if dQ == 0 {
		l = e
		f = aN
		i = ak
		g = al
		j = k
		goto a
	}
	N = aN
	am = ak
	an = al
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	ap = N
	O = am
	P = an
	Q = k
g:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	ca = ap
O:
	cb = ca
	aS = O
	cc = P
	aT = Q
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	cd = cb
	ce = aS
	cf = cc
	cg = aT
R:
	d7 = m.G1
	if d7 == 0 {
		goto S
	}
	aX = cd
	at = ce
	aY = cf
	aZ = cg
T:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(o == 3) != 0 {
		goto U
	}
	ci = aX
V:
	l = e
	f = ci
	i = at
	g = aY
	j = aZ
a:
	eb = m.G1
	if eb == 0 {
		goto W
	}
	T = l
X:
	eh = m.G1
	if eh == 0 {
		goto Y
	}
	av = T
Z:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	a5 = av
	aw = g
ab:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(o == 4) != 0 {
		goto ac
	}
ad:
	cl = a5
	cm = aw
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	cn = cl
	a6 = cm
ag:
	ep = m.G1
	if ep == 0 {
		goto ah
	}
	ax = c
	ay = cn
ai:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 5) != 0 {
		goto aj
	}
ak:
	et = m.G1
	if et == 0 {
		goto al
	}
	co = ax
	cp = ay
	cq = a6
am:
	eu = m.G1
	if eu == 0 {
		goto an
	}
	a7 = co
ao:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(o == 6) != 0 {
		goto ap
	}
aq:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 28
	cC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = cD
	e = cJ
	a8 = cE
	U = cF
	a9 = cG
	r = cH
	n = cI
	goto n
b:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = y
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = x
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return
o:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	o = cQ
	goto p
q:
	cS = m.G0
	ba = cS - 96
	m.G0 = ba
	cT = *(*int32)(unsafe.Add(a, _consts[14]))
	V = cT
	d = ba
	goto r
s:
	if V != 0 {
		bu = V
		goto w
	}
	W = d + 28
	goto t
u:
	E = 0
	cW = m.G1
	if cW == 2 {
		goto as
	}
	Y = W
	bc = E
	bd = E
	be = E
at:
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	bf = E
av:
	dc = m.G1
	if dc == 0 {
		goto aw
	}
	bl = E
	aa = bc
	bm = bd
	ab = be
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	aB = bm
az:
	dj = m.G1
	bt = 0
	if base.B2i32(dj == bt)|base.B2i32(bf == bt) != 0 {
		goto aA
	}
h:
	dl = m.G1
	if dl == 0 {
		goto aB
	}
i:
	dv = m.G1
	if dv == 1 {
		s = c
		t = e
		u = W
		v = U
		w = r
		x = n
		y = 0
		goto b
	}
	goto v
as:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	c2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = c1
	bc = c4
	bd = c2
	be = c3
	goto at
aC:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	goto i
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bf = db
	goto av
aw:
	dd = m.G0
	az = dd - 16
	m.G0 = az
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	if bh != 0 {
		Z = bh
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		Z = bj
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	Z = de
j:
	df = *(*int32)(unsafe.Add(a, uint32(bg+44)))
	bl = base.B2i32(Z != df)
	aa = az
	bm = Z
	ab = bg
	goto ax
ay:
	if bl == 0 {
		goto aD
	}
	bp = *(*int32)(unsafe.Add(a, _consts[14]))
	if bp != 0 {
		aA = bp
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bq
	br = 0
	bs = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	if bs == br {
		aA = br
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	aA = di
k:
	aB = aA
	goto az
aD:
	bn = ab + 48
	dh = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dh + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	goto h
aA:
	m.StepsLeft = b - 1
	Fn7437(m, aB, ab, Y)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aC
	}
	goto h
aB:
	m.G0 = aa + 16
	goto i
x:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bv
	ad = base.B2i32(c == bv)
	goto y
z:
	if ad != 0 {
		cb = ad
		aS = U
		cc = r
		aT = n
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bw
	ae = base.B2i32(bw == 0)
	goto A
B:
	if ae != 0 {
		ap = F
		O = ae
		P = r
		Q = n
		goto g
	}
	G = d + 32
	goto C
D:
	m.StepsLeft = b - 1
	dA = Fn5818(m, F, c, G)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dB = m.G1
	if dB == bx {
		s = c
		t = e
		u = F
		v = G
		w = r
		x = n
		y = bx
		goto b
	}
	af = dA
	goto E
F:
	dD = base.B2i32(af == 0)
	if af == 0 {
		ap = dD
		O = G
		P = r
		Q = n
		goto g
	}
	ag = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = base.B2i32(H < ag)
	if H < ag {
		ap = H
		O = dE
		P = ag
		Q = n
		goto g
	}
	by = H & 16777215
	bz = *(*int32)(unsafe.Add(a, _consts[17]))
	if by < bz {
		goto aE
	}
	aC = ag
aF:
	dG = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = c
	aE = dG
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if J != 0 {
		goto aH
	}
	bA = 0
aI:
	if bA == 0 {
		goto aJ
	}
	bD = 1
	if uint32((I-65)&255) < 26 {
		goto aK
	}
	aF = I
aL:
	if uint32((J-65)&255) < 26 {
		goto aM
	}
	aG = J
aN:
	if aF == aG&255 {
		aD = aD + bD
		aE = aE + bD
		goto aG
	}
	if base.I32_extend8_s(aG) < base.I32_extend8_s(aF) {
		goto aO
	}
	bE = -1
aP:
	bF = bE
aQ:
	aH = H
	K = base.B2i32(bF == 0)
	aI = aC
	k = bz
	goto G
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[18])))
	aC = dF
	goto aF
aH:
	bA = I
	goto aI
aJ:
	if J&255 != 0 {
		goto aR
	}
	bB = 0
aS:
	if I != 0 {
		goto aT
	}
	bC = bB
aU:
	bF = bC
	goto aQ
aR:
	bB = -1
	goto aS
aT:
	bC = 1
	goto aU
aK:
	aF = I | 32
	goto aL
aM:
	aG = J | 32
	goto aN
aO:
	bE = 1
	goto aP
H:
	if K != 0 {
		N = aH
		am = K
		an = aI
		goto L
	}
	if c&3 == 0 {
		B = c
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dI == 0 {
		goto aV
	}
	ah = c + 1
	if ah&3 == 0 {
		B = ah
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dJ == 0 {
		L = ah
		goto d
	}
	ai = c + 2
	if ai&3 == 0 {
		B = ai
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dK == 0 {
		L = ai
		goto d
	}
	bG = 3
	aj = c + bG
	if aj&bG == 0 {
		B = aj
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dL == 0 {
		L = aj
		goto d
	}
	aJ = c + 4
	if aJ&3 != 0 {
		L = aJ
		goto d
	}
	B = aJ
c:
	bH = B - 5
	bI = B - 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aK = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aK
		goto aW
	}
	bN = bK
	aL = aK
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dM != 0 {
		bN = bP
		aL = aL + bO
		goto aX
	}
	L = bP
d:
	bQ = L - c
aY:
	if 63 < uint32(bQ) {
		goto aZ
	}
	bR = 0
	bS = k + 1
	if 256 < bS {
		goto a0
	}
	C = bS
a1:
	bT = base.B2i32(C < 0)
	if C < 0 {
		l = e
		f = C
		i = bT
		g = bR
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = C
	aM = C
	ak = bT
	al = bR
	goto I
aV:
	bQ = 0
	goto aY
aZ:
	l = e
	f = -1
	i = K
	g = 0
	j = k
	goto a
a0:
	C = -2
	goto a1
J:
	m.StepsLeft = b - 1
	dO = Fn1928(m, 18641356, k, c, e)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		s = c
		t = e
		u = aM
		v = ak
		w = al
		x = k
		y = 2
		goto b
	}
	aN = dO
	goto K
M:
	dS = *(*int32)(unsafe.Add(a, uint32(an+68)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS&16777215<<4)+uint32(_consts[19])))
	if dT == 0 {
		goto a2
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(an+71))))
	if dU&1 != 0 {
		l = e
		f = -3
		i = am
		g = 0
		j = k
		goto a
	}
a2:
	bU = 0
	ao = N << 4
	bV = ao + 18641356
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	if dV != 0 {
		l = e
		f = N
		i = am
		g = bU
		j = bV
		goto a
	}
	bW = 8
	p = e + bW
	dW = *(*int32)(unsafe.Add(a, uint32(p)+56))
	cr = *(*int64)(unsafe.Add(a, uint32(p)))
	cs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(p)+16))
	cu = *(*int64)(unsafe.Add(a, uint32(p)+24))
	cv = *(*int64)(unsafe.Add(a, uint32(p)+32))
	cw = *(*int64)(unsafe.Add(a, uint32(p)+40))
	cx = *(*int64)(unsafe.Add(a, uint32(p)+48))
	h = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(h+56))) = cx
	*(*int64)(unsafe.Add(a, uint32(h+48))) = cw
	*(*int64)(unsafe.Add(a, uint32(h+40))) = cv
	*(*int64)(unsafe.Add(a, uint32(h+32))) = cu
	*(*int64)(unsafe.Add(a, uint32(h+24))) = ct
	*(*int64)(unsafe.Add(a, uint32(h+16))) = cs
	bX = h + bW
	*(*int64)(unsafe.Add(a, uint32(bX))) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dW
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = dZ
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19]))) = bY
	l = bY
	f = N
	i = h
	g = bU
	j = bV
	goto a
N:
	if c&3 == 0 {
		D = c
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d1 == 0 {
		goto a3
	}
	aq = c + 1
	if aq&3 == 0 {
		D = aq
		goto e
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d2 == 0 {
		R = aq
		goto f
	}
	ar = c + 2
	if ar&3 == 0 {
		D = ar
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d3 == 0 {
		R = ar
		goto f
	}
	bZ = 3
	as = c + bZ
	if as&bZ == 0 {
		D = as
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if d4 == 0 {
		R = as
		goto f
	}
	aO = c + 4
	if aO&3 != 0 {
		R = aO
		goto f
	}
	D = aO
e:
	b0 = D - 5
	b1 = D - 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 4
	b3 = b0 + b2
	aP = b1 + b2
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b5 = -2139062144
	if (16843008-b4|b4)&b5 == b5 {
		b0 = b3
		b1 = aP
		goto a4
	}
	b6 = b3
	aQ = aP
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 1
	b8 = b6 + b7
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if d5 != 0 {
		b6 = b8
		aQ = aQ + b7
		goto a5
	}
	R = b8
f:
	aR = R - c
a6:
	b9 = base.B2i32(uint32(aR) <= 63)
	if uint32(aR) <= 63 {
		cd = b9
		ce = O
		cf = P
		cg = Q
		goto R
	}
	ca = b9
	goto O
a3:
	aR = 0
	goto a6
Q:
	l = e
	f = -1
	i = aS
	g = 1
	j = aT
	goto a
S:
	aU = 1
	aV = *(*int32)(unsafe.Add(a, _consts[17]))
	aW = aV + aU
	ch = base.B2i32(256 < aW)
	if 256 < aW {
		goto a7
	}
	S = aW
a8:
	if S < 0 {
		l = e
		f = S
		i = aV
		g = aU
		j = ch
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = S
	aX = S
	at = aV
	aY = aU
	aZ = ch
	goto T
a7:
	S = -2
	goto a8
U:
	m.StepsLeft = b - 1
	d9 = Fn1928(m, 18641356, at, c, e)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		s = c
		t = e
		u = aX
		v = at
		w = aY
		x = aZ
		y = 3
		goto b
	}
	ci = d9
	goto V
W:
	ec = *(*int32)(unsafe.Add(a, _consts[14]))
	if ec == 0 {
		goto a9
	}
ba:
	T = f + 3
	goto X
a9:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	ed = *(*int32)(unsafe.Add(a, uint32(au+184)))
	ee = *(*int32)(unsafe.Add(a, uint32(au+44)))
	if ed == ee {
	}
	a0 = au + 48
	ef = *(*int32)(unsafe.Add(a, uint32(a0)))
	cj = ef - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cj
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cj
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eg == 0 {
		goto bb
	}
bc:
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(au+44))) = 0
	goto bc
Y:
	switch T {
	case 0:
		cn = T
		a6 = g
		goto ag
	case 1:
		co = c
		cp = T
		cq = g
		goto am
	default:
	}
	av = base.B2i32(g == 0)
	goto Z
aa:
	if av != 0 {
		cl = av
		cm = g
		goto ae
	}
	a1 = 0
	ej = base.B2i32(f < a1)
	if f < a1 {
		a3 = ej
		a4 = a1
		goto l
	}
	a2 = f & 16777215
	ek = *(*int32)(unsafe.Add(a, _consts[17]))
	if ek <= a2 {
		a3 = a2
		a4 = 0
		goto l
	}
	ck = a2 << 4
	el = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[18])))
	a3 = ck + 18641364
	a4 = el
l:
	a5 = a3
	aw = a4
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1929(m, c, aw)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		s = c
		t = a5
		u = f
		v = i
		w = aw
		x = j
		y = 4
		goto b
	}
	goto ad
af:
	m.G0 = d + 96
	m.StepsLeft = b
	return
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	eq = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = eq
	ay = d + 16
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16879400, ay)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		s = ax
		t = ay
		u = f
		v = i
		w = a6
		x = j
		y = 5
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	ev = *(*int32)(unsafe.Add(a, _consts[20]))
	a7 = ev
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, a7, 16939446, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		s = a7
		t = cp
		u = f
		v = i
		w = cq
		x = j
		y = 6
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2002(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, f, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cB int32
	var cC, cD, cE, cF, cG, cH, F, cI, cJ, a1, a2, a3, a4, cK, V, a5 int32
	var k, r, cL, cM, w, a6, a7, W, cN, X, a8, Y, a9, cO, G, cP int32
	var Z, cQ, cR, ba, cS, bb, cT, bc, bd, cU, aa, be, bf, bg, bh, bi int32
	var bj, g, l, n, bk, bl, ab, ac, ad, ae, bm, bn, af, bo, ag, o int32
	var p, bp, bq, br, cV, bs, cW, bt, bu, H, bv, ah, bw, bx, I, h int32
	var by, s, ai, aj, cX, bz, bA, bB, t, bC, q, bD, v, x, cY, cZ int32
	var J, j, c0, bE, c1, c2, y, c3, c4, c5, ak, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, z, al, am, K, L, bN, c6, bO, c7, c8, c9, da, db int32
	var bP, dc, dd, an, bQ, de, df, dg, dh, di, dj, dk, bR, dl, dm, N int32
	var bS, bT, bU, dn, ao, ap, do, bV, dp, dq, dr, ds, dt, du, dv, dw int32
	var bW, dx, dy, dz, bX, dA, dB, aq, O, i, P, A, u, dC, dD, ar int32
	var Q, bY, R, B, dE, S, dF, T, C, D, E, as, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, dG, U, dH, dI, b9, dJ, at, au, dK, av int32
	var ca, aw, cb, dL, dM, dN, dO, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, dP, dQ, dR, dS, dT, dU, e, dV, dW, dX int32
	_ = dM
	c = 0
	cc = m.G1
	if cc == 2 {
		goto f
	}
	f = l0
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	aN = c
	aO = c
	aP = c
	aQ = c
	aR = c
	aS = c
	aT = c
	aU = c
	aV = c
	aW = c
	aX = c
	aY = c
	aZ = c
	a0 = c
g:
	cB = m.G1
	if cB == 2 {
		goto h
	}
	F = c
i:
	cI = m.G1
	if cI == 0 {
		goto j
	}
	V = aI
	a5 = aL
	k = aO
	r = aW
k:
	cL = m.G1
	if cL == 0 {
		goto l
	}
	bh = V
	bi = aJ
	bj = a5
	g = aM
	l = aP
	n = aQ
	bk = aR
	bl = aS
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
m:
	bm = bh
	bn = bi
	af = aK
	bo = bj
	ag = aN
	o = bk
	p = bl
	bp = aT
	bq = aU
	br = aV
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto o
	}
	I = bm
	h = bn
	by = bo
	s = bp
	ai = bq
	aj = br
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	bz = I
	bA = by
	bB = ai
r:
	t = bz
	bC = af
	q = bA
	bD = ag
	v = bB
	x = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto t
	}
	J = bC
	j = bD
u:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(F == bE) != 0 {
		goto v
	}
	y = J
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
y:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(F == 1) != 0 {
		goto z
	}
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	aq = t
	O = y
	i = q
	P = j
	A = v
	u = x
c:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	b4 = aq
	b5 = h
	b6 = O
	b7 = P
	b8 = s
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	av = f
	ca = b4
	aw = b5
	cb = l
F:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(F == 2) != 0 {
		goto G
	}
d:
	dO = m.G1
	if dO == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 80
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
	cz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ch
	aI = cA
	aJ = ci
	aK = cj
	aL = ck
	aM = cl
	aN = cm
	aO = cn
	aP = co
	aQ = cp
	aR = cq
	aS = cr
	aT = cs
	aU = ct
	aV = cu
	aW = cv
	aX = cw
	aY = cx
	aZ = cy
	a0 = cz
	goto g
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 80
	m.StepsLeft = b
	return
h:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	F = cH
	goto i
j:
	cJ = m.G0
	a1 = 16
	a2 = cJ - a1
	m.G0 = a2
	a3 = f + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	cK = *(*int32)(unsafe.Add(a, uint32(f+a1)))
	V = base.B2i32(cK <= a4)
	a5 = a3
	k = a2
	r = a4
	goto k
l:
	if V != 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = a6 & 2048
	if a7 != 0 {
		goto J
	}
	W = 0
	cN = m.G0
	X = cN - 16
	m.G0 = X
	a8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a8 == W {
		goto K
	}
	G = a8
L:
	if G != 0 {
		goto M
	}
N:
	Z = G
e:
	m.StepsLeft = b - 1
	cQ = Fn2800(m, Z)
	a = m.M
	b = m.StepsLeft
	ba = cQ
O:
	m.StepsLeft = b - 1
	Fn2895(m, ba, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = cS
P:
	if bb&8192 != 0 {
		goto Q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bc = cT
R:
	bd = f + 28
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aa = cU & 2
	if aa != 0 {
		goto S
	}
	be = 4
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bg = 1
	bh = bf
	bi = aa
	bj = a7
	g = be
	l = bc
	n = int32(uint32(aa) >> (uint(bg) % 32))
	bk = bf - bg
	bl = 0
	ab = cM
	ac = bd
	ad = f + 20
	ae = f + 24
	goto m
J:
	bb = a6
	goto P
U:
	cR = *(*int32)(unsafe.Add(a, uint32(G+328)))
	ba = cR
	goto O
K:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	if Y == 0 {
		Z = W
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if a9 == 0 {
		Z = W
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	G = cO
	goto L
M:
	cP = *(*int32)(unsafe.Add(a, _consts[21]))
	if cP == 0 {
		goto U
	}
	goto N
Q:
	bc = w + 12
	goto R
S:
	be = 8
	goto T
o:
	bs = 2
	cW = base.I32_div_s(o-p, bs)
	bt = l + (p+cW)<<(uint(n)%32)<<(uint(bs)%32)
	bu = 0
	H = base.B2i32(g == bu)
	if H == bu {
		goto V
	}
W:
	bv = o << (uint(n) % 32) << 2
	ah = l + bv
	if H == 0 {
		goto X
	}
Y:
	if H == 0 {
		goto Z
	}
aa:
	bw = 1
	bx = o - bw
	I = base.B2i32(p <= bx)
	h = H
	by = bv
	s = ah
	ai = bw
	aj = bx
	goto p
V:
	base.MemoryCopy(m, k+8, bt, g)
	goto W
X:
	base.MemoryCopy(m, bt, ah, g)
	goto Y
Z:
	base.MemoryCopy(m, ah, k+8, g)
	goto aa
q:
	if I != 0 {
		bz = p
		bA = p
		bB = 1
		goto r
	}
	aq = I
	O = af
	i = p
	P = ag
	A = ai
	u = aj
	goto c
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = cZ
	j = l + t<<(uint(n)%32)<<2
	goto u
v:
	m.StepsLeft = b - 1
	c1 = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, j, s, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = f
		ay = t
		az = h
		aA = J
		aB = q
		aC = j
		aD = l
		aE = s
		aF = v
		aG = x
		aH = 0
		goto a
	}
	y = c1
	goto w
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ab != c4 {
		goto y
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c5&1 != 0 {
		goto ab
	}
	ak = y
ac:
	if ak == 0 {
		goto ad
	}
	if ak < 0 {
		goto ae
	}
	bL = q
	bM = j
af:
	z = t + 1
	al = bL
	am = bM
	K = v
ag:
	L = o - K
	bN = base.B2i32(L < z)
	if L < z {
		aq = z
		O = bN
		i = al
		P = am
		A = K
		u = L
		goto c
	}
	t = z
	bC = bN
	q = al
	bD = am
	v = K
	x = L
	goto s
ab:
	ak = 0 - y
	goto ac
ad:
	if h == 0 {
		goto ah
	}
ai:
	bF = l + x<<(uint(n)%32)<<2
	if h == 0 {
		goto aj
	}
ak:
	if h == 0 {
		goto al
	}
	bH = j
am:
	z = t
	al = q
	am = bH
	K = v + 1
	goto ag
ah:
	base.MemoryCopy(m, k+8, j, g)
	goto ai
aj:
	base.MemoryCopy(m, j, bF, g)
	goto ak
al:
	bG = k + 8
	base.MemoryCopy(m, bF, bG, g)
	bH = bG
	goto am
ae:
	if h == 0 {
		goto an
	}
ao:
	bI = l + q<<(uint(n)%32)<<2
	if h == 0 {
		goto ap
	}
aq:
	if h == 0 {
		goto ar
	}
	bK = j
as:
	bL = q + 1
	bM = bK
	goto af
an:
	base.MemoryCopy(m, k+8, j, g)
	goto ao
ap:
	base.MemoryCopy(m, j, bI, g)
	goto aq
ar:
	bJ = k + 8
	base.MemoryCopy(m, bI, bJ, g)
	bK = bJ
	goto as
z:
	bO = 0
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	an = f
	bQ = bO
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	bR = bO
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	ao = an
	ap = bQ
ay:
	do = m.G1
	bV = 0
	if base.B2i32(do == bV)|base.B2i32(bR == bV) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
aC:
	bX = 1
	dA = m.G1
	if dA == bX {
		ax = f
		ay = t
		az = h
		aA = y
		aB = q
		aC = j
		aD = l
		aE = s
		aF = v
		aG = x
		aH = bX
		goto a
	}
	goto A
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bP)))
	dd = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	an = dc
	bQ = dd
	goto au
aD:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ap
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	goto aC
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bR = dk
	goto aw
ax:
	dm = m.G0
	N = dm - 16
	m.G0 = N
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(an+28))))
	if bS&1 != 0 {
		goto aE
	}
	bT = 16831232
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bS&2 != 0 {
		goto aG
	}
	bU = 16976656
aH:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bU
	dn = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = dn
	ap = N
	goto ay
aE:
	bT = 16782331
	goto aF
aG:
	bU = 16780668
	goto aH
az:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16879568, ap)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if o <= u {
		T = O
		C = P
		D = s
		goto b
	}
	dD = base.B2i32(o <= i)
	if o <= i {
		T = i
		C = dD
		D = s
		goto b
	}
	ar = o
	Q = i
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = l + Q<<(uint(n)%32)<<2
	if h == 0 {
		goto aJ
	}
aK:
	R = ar<<(uint(n)%32)<<2 + l
	if h == 0 {
		goto aL
	}
aM:
	if h == 0 {
		goto aN
	}
aO:
	B = ar - 1
	dE = base.B2i32(B <= u)
	if B <= u {
		T = Q
		C = dE
		D = R
		goto b
	}
	S = Q + 1
	dF = base.B2i32(S < B)
	if S < B {
		ar = B
		Q = S
		goto aI
	}
	T = S
	C = dF
	D = R
b:
	E = i + A
	as = base.B2i32(r < i)
	if as == 0 {
		goto aP
	}
	b0 = T
aQ:
	b1 = i - 1
	if r < i {
		goto aR
	}
	b2 = o
aS:
	if r < i {
		goto aT
	}
	b3 = E
aU:
	bm = E
	bn = as
	af = b0
	bo = b1
	ag = C
	o = b2
	p = b3
	bp = D
	bq = A
	br = u
	goto n
aJ:
	base.MemoryCopy(m, k+8, bY, g)
	goto aK
aL:
	base.MemoryCopy(m, bY, R, g)
	goto aM
aN:
	base.MemoryCopy(m, R, k+8, g)
	goto aO
aV:
	b4 = E
	b5 = as
	b6 = bZ
	b7 = C
	b8 = D
	goto D
aP:
	bZ = base.B2i32(r <= E)
	if r <= E {
		goto aV
	}
	b0 = bZ
	goto aQ
aR:
	b2 = b1
	goto aS
aT:
	b3 = p
	goto aU
E:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if dH&32 != 0 {
		goto aW
	}
	dI = *(*int32)(unsafe.Add(a, uint32(U+20)))
	b9 = dI
aX:
	dJ = *(*int32)(unsafe.Add(a, uint32(b9+i<<(uint(n)%32)<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dJ
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = at
	au = f + 20
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	av = at << (uint(n) % 32)
	ca = at
	aw = U
	cb = au
	goto F
aW:
	b9 = U + 12
	goto aX
G:
	m.StepsLeft = b - 1
	dM = Fn1448(m, aw, av)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ax = av
		ay = ca
		az = aw
		aA = b6
		aB = i
		aC = b7
		aD = cb
		aE = b8
		aF = A
		aG = u
		aH = 2
		goto a
	}
	goto d
H:
	m.G0 = k + 16
	goto I
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, b6, b7, b8, b9, ca, w, cb, cc, cd, ce, cf, cg, ap, aq, ar int32
	var as, G, aW, ch, ci, cj, ck, cl, cm, cn, aX, co, cp, at, au, cq int32
	var aY, cr, cs, ct, cu, cv, x, cw, cx, cy, cz, cA, cB, aZ, j, av int32
	var aw, k, ax, cC, cD, cE, cF, cG, cH, cI, h, cJ, cK, e, l, cL int32
	var ay, cM, a0, a1, a2, a3, cN, cO, cP, az, c, u, aA, f, cQ, a4 int32
	var cR, cS, y, cT, cU, cV, cW, cX, cY, cZ, a5, c0, c1, d, a6, c2 int32
	var c3, aB, c4, c5, c6, c7, c8, c9, da, db, a7, dc, a8, dd, aC, de int32
	var a9, df, dg, dh, di, dj, dk, dl, ba, dm, dn, do, bb, bc, dp, T int32
	var dq, bd, dr, g, ds, H, dt, du, dv, dw, dx, U, dy, dz, dA, dB int32
	var V, be, bf, bg, dC, dD, dE, dF, dG, dH, dI, bh, dJ, dK, bi, bj int32
	var bk, bl, dL, bm, bn, bo, dM, dN, dO, aD, bp, aE, aF, aG, bq, br int32
	var aH, dP, bs, dQ, dR, dS, dT, dU, dV, dW, dX, W, dY, dZ, d0, bt int32
	var d1, i, d2, d3, d4, d5, d6, X, n, d7, I, d8, d9, ea, eb, ec int32
	var z, ed, ee, ef, eg, eh, ei, A, J, bu, bv, bw, bx, ej, ek, el int32
	var em, en, eo, ep, aI, eq, by, bz, aJ, bA, Y, bB, K, er, es, et int32
	var Z, eu, ev, ew, aa, ex, ey, ab, ez, bC, bD, eA, eB, bE, eC, bF int32
	var bG, eD, bH, eE, eF, eG, bI, ac, eH, eI, bJ, bK, eJ, eK, eL, eM int32
	var eN, eO, B, eP, eQ, eR, eS, eT, eU, bL, bM, bN, bO, eV, bP, ad int32
	var eW, eX, eY, ae, C, eZ, e0, e1, af, e2, bQ, bR, e3, e4, ag, e5 int32
	var e6, e7, e8, e9, ah, ai, aj, fa, fb, fc, aK, fd, bS, bT, aL, fe int32
	var ff, bU, fg, aM, bV, aN, fh, L, ak, al, N, am, fi, fj, fk, aO int32
	var fl, fm, bW, bX, O, v, P, Q, D, fn, fo, an, fp, aP, fq, bY int32
	var aQ, aR, bZ, fr, R, fs, ft, ao, fu, aS, fv, fw, aT, fx, fy, fz int32
	var fA, fB, fC, fD, fE, aU, fF, fG, fH, fI, fJ, fK, fL, b0, fM, b1 int32
	var fN, aV, fO, b2, fP, fQ, fR, fS, fT, fU, fV, b3, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, o, p, q, r, s, t, f5, f6, f7, f8, f9 int32
	var ga, E, gb, gc, gd, b4, ge, b5, gf, gg, gh, gi, gj, gk, gl, F int32
	var gm, gn, gp int32
	_ = eA
	S = 0
	b6 = m.G1
	if b6 == 2 {
		goto l
	}
	ap = l0
	aq = l1
	ar = l2
	as = l3
	G = l4
	aW = S
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	aX = S
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	au = aW
q:
	cq = m.G1
	aY = 0
	if base.B2i32(cq == aY)|base.B2i32(aX == aY) != 0 {
		goto r
	}
	b5 = G
s:
	gf = m.G1
	if gf == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ap = cb
	aq = cc
	ar = cd
	as = ce
	G = cf
	aW = cg
	goto m
u:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = au
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 24
	m.StepsLeft = b
	return 0
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aX = cn
	goto o
p:
	cp = m.G0
	at = cp - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = G
	au = at
	goto q
r:
	cr = m.G1
	if cr == 2 {
		goto v
	}
	aZ = S
	j = ap
	av = G
	aw = ar
	k = aq
	ax = as
w:
	cC = m.G1
	if cC == 2 {
		goto x
	}
	h = S
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	c = aZ
	u = av
	aA = aw
	f = ax
A:
	cQ = m.G1
	a4 = 0
	if base.B2i32(cQ == a4)|base.B2i32(h == a4) != 0 {
		goto B
	}
	y = aA
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	T = y
G:
	dq = m.G1
	if dq == 0 {
		goto H
	}
	g = T
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	i = u
K:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	X = j
	n = k
M:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	eT = m.G1
	if eT == 0 {
		goto P
	}
	bM = X
Q:
	bN = bM
	bO = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = m.G1
	if eV == 0 {
		goto S
	}
	ae = bN
	C = bO
T:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	af = ae
V:
	e2 = m.G1
	if e2 == 0 {
		goto W
	}
	bR = af
X:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	ag = bR
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	ah = ag
	ai = C
	aj = n
ab:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	aK = ah
ad:
	fd = m.G1
	if fd == 0 {
		goto ae
	}
af:
	bS = aK
	bT = ai
	aL = aj
ag:
	fe = m.G1
	if fe == 0 {
		goto ah
	}
	aM = bS
	bV = bT
	aN = aL
ai:
	fh = m.G1
	if fh == 0 {
		goto aj
	}
	L = aM
	ak = bV
	al = g
	N = aN
	am = f
g:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	aO = L
al:
	fl = m.G1
	if fl == 0 {
		goto am
	}
	bW = ak
	bX = am
an:
	O = aO
	v = bW
	P = al
	Q = N
	D = bX
b:
	fn = m.G1
	if fn == 0 {
		goto ao
	}
	aS = O
ap:
	fv = m.G1
	if fv == 0 {
		goto aq
	}
	aT = aS
ar:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 7) != 0 {
		goto as
	}
at:
	f2 = m.G1
	if f2 == 0 {
		goto au
	}
av:
	f3 = m.G1
	if f3 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ge = m.G1
	if ge == 1 {
		goto u
	}
	b5 = b4
	goto s
v:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = cz
	j = cw
	av = cy
	aw = cB
	k = cA
	ax = cx
	goto w
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = t
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = c
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	b4 = 0
	goto h
x:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	h = cI
	goto y
z:
	cK = m.G0
	e = cK + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = av
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = l
	cL = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cL
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ax
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ay
	cM = *(*int32)(unsafe.Add(a, uint32(l+76)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	a0 = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(l+a0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	cN = *(*int32)(unsafe.Add(a, uint32(a3+44)))
	cO = *(*int32)(unsafe.Add(a, uint32(a2+a0)))
	if cN == cO {
		goto ax
	}
	az = ay
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = az
	c = e
	u = l
	aA = az
	f = a1
	goto A
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(a3+48)))
	az = cP
	goto ay
B:
	m.StepsLeft = b - 1
	cR = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		o = j
		p = u
		q = aA
		r = k
		s = f
		t = 0
		goto a
	}
	y = cR
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	goto E
F:
	cV = m.G1
	if cV == 2 {
		goto az
	}
	d = y
	a6 = 0
aA:
	c2 = m.G0
	c3 = m.G1
	if c3 != 0 {
		goto aB
	}
	aB = c2
aC:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	a7 = 0
aE:
	if base.B2i32(c4 == 0)|base.B2i32(a7 == 0) != 0 {
		goto aF
	}
	a9 = d
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = 1
	dp = m.G1
	if dp == bc {
		o = j
		p = u
		q = y
		r = k
		s = f
		t = bc
		goto a
	}
	T = bb
	goto G
aI:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = d
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aB
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bb = 0
	goto i
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	d = c0
	a6 = c1
	goto aA
aB:
	aB = a6
	goto aC
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a7 = db
	goto aE
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	switch dc {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	case 3:
		goto aL
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	de = m.G1
	if de == 1 {
		goto aI
	}
	a9 = aC
	goto aG
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	aC = -1
	goto d
aL:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = 2
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	aC = dd
	goto d
aK:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = 2
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = a8
	aC = a8
	goto d
aH:
	m.G0 = aB
	bb = a9
	goto i
H:
	if T != 0 {
		dr = *(*int32)(unsafe.Add(a, uint32(c)+32))
		g = dr
		goto I
	}
	bd = c + 8
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bd
	L = j
	ak = u
	al = T
	N = k
	am = bd
	goto g
J:
	H = 0
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	V = g
	be = H
	bf = H
	bg = H
aN:
	dC = m.G1
	if dC == 2 {
		goto aO
	}
	bh = H
aP:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto aQ
	}
	bi = 12
	bj = *(*int32)(unsafe.Add(a, uint32(V+bi)))
	bk = 16
	bl = bj + bk
	dL = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+bk)))
	dM = *(*int32)(unsafe.Add(a, uint32(bo+44)))
	dN = *(*int32)(unsafe.Add(a, uint32(bn+bi)))
	if dM == dN {
		goto aR
	}
	aD = bm
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	aE = dL
	aF = bp
	aG = aD
	bq = base.B2i32(aD == bp)
aT:
	if bq != 0 {
		goto aU
	}
	br = 1
aV:
	aH = 0
	dP = m.G1
	if base.B2i32(dP == aH)|base.B2i32(bh == aH) != 0 {
		goto aW
	}
	bs = aH
aX:
	if bs != 0 {
		goto aY
	}
aZ:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		o = j
		p = u
		q = g
		r = k
		s = f
		t = 2
		goto a
	}
	i = bt
	goto K
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dy
	be = dB
	bf = dz
	bg = dA
	goto aN
a1:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aE
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bt = 0
	goto j
aO:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bh = dI
	goto aP
aQ:
	aE = be
	aF = bf
	aG = bg
	bq = H
	goto aT
aR:
	dO = *(*int32)(unsafe.Add(a, uint32(bo+48)))
	aD = dO
	goto aS
aU:
	br = dJ
	goto aV
aW:
	bs = br
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn7443(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a1
	}
	goto aZ
a0:
	bt = aE
	goto j
L:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d3 == 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
		d6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
		X = d6
		n = d5
		goto M
	}
	if i != 4 {
		O = j
		v = i
		P = g
		Q = k
		D = f
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d4+76))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	L = j
	ak = i
	al = g
	N = k
	am = f
	goto g
N:
	I = 0
	d8 = m.G1
	if d8 == 2 {
		goto a2
	}
	A = X
	J = n
	bu = I
	bv = I
	bw = I
	bx = I
a3:
	ej = m.G1
	if ej == 2 {
		goto a4
	}
	aI = I
a5:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
	aJ = bu
	bA = bw
	Y = bx
a7:
	bB = bv
	K = bA
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto a9
	}
	Z = bB
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	aa = Z
bc:
	ex = m.G1
	if ex == 0 {
		goto bd
	}
	ab = aa
be:
	ez = m.G1
	bC = 0
	if base.B2i32(ez == bC)|base.B2i32(aI == bC) != 0 {
		goto bf
	}
bg:
	bE = ab
bh:
	eC = m.G1
	if eC == 0 {
		goto bi
	}
	bG = bE
bj:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aI == 1) != 0 {
		goto bk
	}
bl:
	eF = m.G1
	if eF == 0 {
		goto bm
	}
	bI = K
bn:
	ac = bI
bo:
	eH = m.G1
	if eH == 0 {
		goto bp
	}
e:
	eS = m.G1
	if eS == 1 {
		o = X
		p = i
		q = g
		r = n
		s = f
		t = 3
		goto a
	}
	goto O
a2:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(z)+20))
	A = ed
	J = ee
	bu = ei
	bv = ef
	bw = eg
	bx = eh
	goto a3
k:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bK
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aJ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	goto e
a4:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aI = ep
	goto a5
a6:
	by = A + 8
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz == J {
		goto e
	}
	aJ = A + 20
	bA = bz
	Y = by
	goto a7
a9:
	es = *(*int32)(unsafe.Add(a, uint32(K+16)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	Z = base.B2i32(et&2147418113 == 1431633921)
	goto ba
bb:
	if Z != 0 {
		bG = Z
		goto bj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aa = base.B2i32(ev&(ew^-1) == 0)
	goto bc
bd:
	if aa != 0 {
		bE = aa
		goto bh
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ab = ey
	goto be
bf:
	bD = 0
	m.StepsLeft = b - 1
	eA = Fn6366(m, ab, bD)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bJ = ab
		bK = bD
		goto k
	}
	goto bg
bi:
	bF = K + 28
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	ac = bF
	goto bo
bk:
	m.StepsLeft = b - 1
	Fn7139(m)
	a = m.M
	b = m.StepsLeft
	bH = 1
	eE = m.G1
	if eE == bH {
		bJ = bG
		bK = bH
		goto k
	}
	goto bl
bm:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = eG
	goto bn
bp:
	eI = base.B2i32(J != ac)
	if J != ac {
		bB = eI
		K = ac
		goto a8
	}
	goto e
P:
	eU = base.B2i32(i != 6)
	if i != 6 {
		O = eU
		v = i
		P = g
		Q = n
		D = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	bM = bL
	goto Q
S:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP + 4
	ad = *(*int32)(unsafe.Add(a, uint32(bP)))
	eW = base.B2i32(ad == 0)
	if ad == 0 {
		aM = eW
		bV = ad
		aN = n
		goto ai
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+76)))
	ae = eY
	C = ad
	goto T
U:
	m.StepsLeft = b - 1
	e0 = Fn4428(m, ae, C)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		o = ae
		p = C
		q = g
		r = n
		s = f
		t = 4
		goto a
	}
	af = e0
	goto V
W:
	bQ = base.B2i32(af == 0)
	if af == 0 {
		bN = bQ
		bO = C
		goto R
	}
	bR = bQ
	goto X
Y:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = base.B2i32(e4 == 0)
	goto Z
aa:
	if ag != 0 {
		bS = ag
		bT = C
		aL = n
		goto ag
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+76)))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = e9
	ai = e6
	aj = e8
	goto ab
ac:
	m.StepsLeft = b - 1
	fb = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, ah, aj)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		o = ah
		p = ai
		q = g
		r = aj
		s = f
		t = 5
		goto a
	}
	aK = fb
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	goto af
ah:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bU = ff + 76
	fg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fg
	O = bU
	v = 0
	P = g
	Q = aL
	D = f
	goto b
aj:
	O = aM
	v = 6
	P = g
	Q = aN
	D = f
	goto b
ak:
	m.StepsLeft = b - 1
	fj = m.T0[L].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		o = L
		p = ak
		q = al
		r = N
		s = am
		t = 6
		goto a
	}
	aO = fj
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aO
	fm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = 0
	bX = fm
	goto an
ao:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(fo+12))) = D
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fp = m.G0
	aP = fp - 16
	m.G0 = aP
	if an == 0 {
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, _consts[15]))
	if fq != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn8210(m, an)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = aP + 16
	aS = base.B2i32(v == 0)
	goto ap
bq:
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	if bY == 0 {
		goto br
	}
	R = bY
bs:
	if R == 0 {
		ao = R
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, _consts[21]))
	if fs != 0 {
		ao = R
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(R+328)))
	m.StepsLeft = b - 1
	Fn2890(m, ft, an)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	fu = Fn2800(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, fu, an)
	a = m.M
	b = m.StepsLeft
	goto f
br:
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	aR = 0
	if aQ == aR {
		ao = aR
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bZ == 0 {
		ao = aR
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	R = fr
	goto bs
aq:
	if aS != 0 {
		goto av
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aT = fw
	goto ar
as:
	fy = m.G1
	if fy == 2 {
		goto bt
	}
	aU = aT
bu:
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	b0 = 0
bw:
	fM = m.G1
	if fM == 0 {
		goto bx
	}
	aV = aU
by:
	fO = m.G1
	b2 = 0
	if base.B2i32(fO == b2)|base.B2i32(b0 == b2) != 0 {
		goto bz
	}
bA:
	fQ = m.G1
	if fQ == 0 {
		goto bB
	}
bC:
	f1 = m.G1
	if f1 == 1 {
		o = aT
		p = v
		q = P
		r = Q
		s = D
		t = 7
		goto a
	}
	goto at
bt:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aU = fE
	goto bu
bD:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + b3
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aV
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + b3
	goto bC
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b0 = fL
	goto bw
bx:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(b1+16))) = v
	fN = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	aV = fN
	goto by
bz:
	m.StepsLeft = b - 1
	Fn8012(m, aV)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bD
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = c - -64
	b4 = f4
	goto h
t:
	m.G0 = au + 16
	m.StepsLeft = b
	return b5
}
func Fn2909(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, cY, cZ, c0, c1, c2, e, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, q, r, bu, aC, bv, aD, s, Y, aE, aF, S, j int32
	var k, dg, dh, di, dj, dk, dl, dm, l, dn, do, bw, dp, b, Z, dq int32
	var bx, aG, dr, by, T, ds, dt, du, dv, dw, aa, dx, dy, dz, dA, ab int32
	var bz, bA, bB, dB, dC, dD, dE, dF, dG, dH, bC, dI, dJ, aH, bD, bE int32
	var bF, bG, bH, dK, ac, dL, bI, ad, bJ, ae, dM, bK, dN, bL, bM, bN int32
	var bO, bP, dO, aI, aJ, dP, bQ, dQ, dR, dS, dT, dU, dV, dW, dX, af int32
	var dY, dZ, d0, d1, d2, d3, aK, bR, aL, aM, bS, d4, U, d5, d6, V int32
	var d7, d8, bT, d9, ea, eb, ec, bU, ed, bV, ag, bW, ee, ah, W, c int32
	var h, i, ef, bX, eg, eh, ei, bY, bZ, b0, ai, aj, aN, ej, aO, ek int32
	var el, em, en, eo, t, ep, eq, er, es, et, eu, aP, aQ, aR, ak, b1 int32
	var b2, ev, ew, ex, ey, ez, eA, eB, b3, eC, eD, aS, b4, aT, aU, eE int32
	var b5, eF, eG, b6, eH, eI, eJ, eK, eL, eM, eN, u, eO, eP, eQ, b7 int32
	var eR, b8, eS, b9, aV, ca, al, aW, v, w, eT, cb, cc, n, cd, eU int32
	var ce, o, am, eV, eW, eX, cf, an, ao, eY, aX, eZ, e0, e1, e2, e3 int32
	var x, e4, e5, e6, e7, e8, e9, aY, aZ, a0, ap, cg, ch, fa, fb, fc int32
	var fd, fe, ff, fg, ci, fh, fi, a1, cj, a2, a3, fj, ck, fk, fl, cl int32
	var fm, fn, fo, fp, fq, fr, fs, y, ft, fu, fv, cm, fw, cn, a4, a5 int32
	var fx, co, p, aq, fy, fz, fA, cp, ar, as, fB, a6, fC, fD, fE, fF int32
	var fG, z, fH, fI, fJ, fK, fL, fM, a7, a8, a9, at, cq, cr, fN, fO int32
	var fP, fQ, fR, fS, fT, cs, fU, fV, ba, ct, bb, bc, fW, cu, fX, fY int32
	var cv, fZ, f0, f1, f2, f3, f4, f5, A, f6, f7, f8, cw, f9, cx, bd int32
	var au, ga, av, cy, cz, cA, cB, cC, cD, gb, cE, cF, be, bf, cG, gc int32
	var cH, cI, cJ, bg, bh, aw, bi, cK, cL, gd, ge, cM, bj, ax, gf, gg int32
	var cN, ay, bk, gh, bl, gi, gj, gk, gl, gm, B, gn, gp, gq, gr, gs int32
	var gt, bm, bn, bo, az, cO, cP, gu, gv, gw, gx, gy, gz, gA, cQ, gB int32
	var gC, bp, cR, bq, br, gD, cS, gE, gF, cT, gG, gH, gI, gJ, gK, gL int32
	var gM, C, gN, gO, gP, cU, gQ, cV, gR, gS, cW, aA, gT, bs, gU, gV int32
	var gW, aB, gX, gY, bt, gZ, cX, g0, D, E, F, G, H, I, J, K int32
	var L, N, O, g1, g2, g3, g4, g5, g6, f, g7, g8, g9 int32
	var X, P, Q, R int64
	g = 0
	cY = m.G1
	if cY == 2 {
		goto n
	}
	q = l0
	r = l1
	bu = g
	aC = g
	bv = g
	aD = g
	s = g
	Y = g
	aE = g
	aF = g
	S = g
	j = g
	k = g
o:
	dg = m.G1
	if dg == 2 {
		goto p
	}
	l = g
q:
	dn = m.G1
	if dn == 0 {
		goto r
	}
	b = bu
	Z = bv
s:
	dq = m.G1
	if Z != 0 {
		goto t
	}
	bx = 1
u:
	aG = 0
	dr = m.G1
	if base.B2i32(dr == aG)|base.B2i32(l == aG) != 0 {
		goto v
	}
	by = aG
w:
	if by != 0 {
		goto x
	}
y:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	ah = aC
	W = Z
	c = aD
	h = aE
	i = aF
A:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	ai = ah
	aj = W
	aN = Y
E:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	b8 = aj
G:
	eS = m.G1
	if eS == 0 {
		goto H
	}
	al = ai
	aW = b8
	v = aN
	w = S
I:
	eT = m.G1
	if al != 0 {
		goto J
	}
	cb = 1
K:
	if cb != 0 {
		goto L
	}
	cB = al
	cC = aW
	cD = s
M:
	gb = m.G1
	if gb == 0 {
		goto N
	}
	be = cC
	bf = cD
	cG = v
O:
	gc = m.G1
	if gc == 0 {
		goto P
	}
	cI = cB
	cJ = be
	bg = k
Q:
	bh = cI
	aw = cJ
	bi = cG
	cK = w
	cL = j
R:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gd = m.G1
	if gd == 0 {
		goto S
	}
	bj = cK
	ax = cL
T:
	gf = m.G1
	if gf == 0 {
		goto U
	}
	ay = bi
	bk = bj
V:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
	cV = ay
X:
	gR = m.G1
	if gR == 0 {
		goto Y
	}
	cW = cV
Z:
	aA = cW
aa:
	gT = m.G1
	if gT == 0 {
		goto ab
	}
c:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
ad:
	m.StepsLeft = d
	return
n:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 52
	c2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = *(*int32)(unsafe.Add(a, uint32(e)+32))
	db = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+44))
	de = *(*int32)(unsafe.Add(a, uint32(e)+48))
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = c3
	r = df
	bu = c4
	aC = c6
	bv = c5
	aD = c7
	s = c8
	Y = c9
	aE = da
	aF = db
	S = dc
	j = dd
	k = de
	goto o
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = O
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = N
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 52
	m.StepsLeft = d
	return
p:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	l = dm
	goto q
r:
	do = m.G0
	bw = do + -64
	m.G0 = bw
	dp = *(*int32)(unsafe.Add(a, _consts[14]))
	b = bw
	Z = dp
	goto s
t:
	bx = dq
	goto u
v:
	by = bx
	goto w
x:
	T = 0
	ds = m.G1
	if ds == 2 {
		goto ae
	}
	ab = b
	bz = T
	bA = T
	bB = T
af:
	dB = m.G1
	if dB == 2 {
		goto ag
	}
	bC = T
ah:
	dI = m.G1
	if dI == 0 {
		goto ai
	}
	bI = T
	ad = bz
	bJ = bA
	ae = bB
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
	aJ = bJ
al:
	dP = m.G1
	bQ = 0
	if base.B2i32(dP == bQ)|base.B2i32(bC == bQ) != 0 {
		goto am
	}
d:
	dR = m.G1
	if dR == 0 {
		goto an
	}
e:
	d1 = m.G1
	if d1 == 1 {
		D = aC
		E = Z
		F = aD
		G = s
		H = Y
		I = aE
		J = aF
		K = S
		L = j
		N = k
		O = 0
		goto a
	}
	goto y
ae:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = dx
	bz = dA
	bA = dy
	bB = dz
	goto af
ao:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	goto e
ag:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bC = dH
	goto ah
ai:
	dJ = m.G0
	aH = dJ - 16
	m.G0 = aH
	bD = *(*int32)(unsafe.Add(a, _consts[15]))
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	if bE != 0 {
		ac = bE
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		ac = bG
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ac = dK
f:
	dL = *(*int32)(unsafe.Add(a, uint32(bD+44)))
	bI = base.B2i32(ac != dL)
	ad = aH
	bJ = ac
	ae = bD
	goto aj
ak:
	if bI == 0 {
		goto ap
	}
	bM = *(*int32)(unsafe.Add(a, _consts[14]))
	if bM != 0 {
		aI = bM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bN
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	if bP == bO {
		aI = bO
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aI = dO
g:
	aJ = aI
	goto al
ap:
	bK = ae + 48
	dN = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dN + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	*(*int32)(unsafe.Add(a, uint32(ab))) = bL
	goto d
am:
	m.StepsLeft = d - 1
	Fn7437(m, aJ, ae, ab)
	a = m.M
	d = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto ao
	}
	goto d
an:
	m.G0 = ad + 16
	goto e
z:
	d3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d3 == 0 {
	}
	aK = b + 8
	bR = *(*int32)(unsafe.Add(a, _consts[14]))
	if bR == 0 {
		goto aq
	}
	U = bR
ar:
	if U == 0 {
		V = U
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d5 != 0 {
		V = U
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U+328)))
	ag = d6
as:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	bW = ag + 16
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	ah = ee
	W = bW
	c = b + 24
	h = ag
	i = aK
	goto A
b:
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if d7 == 1 {
		goto at
	}
au:
	if V == 0 {
		goto av
	}
	bU = V + 328
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = ed
ax:
	ag = bV
	goto as
aq:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = 0
	if aL == aM {
		V = aM
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if bS == 0 {
		V = aM
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	U = d4
	goto ar
at:
	d8 = *(*int32)(unsafe.Add(a, _consts[15]))
	bT = d8 + 616
	d9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if d9 != 0 {
		bU = bT
		goto aw
	}
	goto au
av:
	ea = *(*int32)(unsafe.Add(a, _consts[15]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+328)))
	bV = ec
	goto ax
B:
	m.StepsLeft = d - 1
	Fn2849(m, h)
	a = m.M
	d = m.StepsLeft
	bX = 1
	eg = m.G1
	if eg == bX {
		D = ah
		E = W
		F = c
		G = s
		H = Y
		I = h
		J = i
		K = S
		L = j
		N = k
		O = bX
		goto a
	}
	goto C
D:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	bY = 32
	bZ = ei | bY
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bZ)
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(ah&bY == 0))
	b0 = b + 4
	ai = b0
	aj = b0
	aN = bZ
	goto E
F:
	aO = 0
	ek = m.G1
	if ek == 2 {
		goto ay
	}
	aP = 1842
	aQ = aj
	aR = 1843
	ak = ai
	b1 = aO
	b2 = aO
az:
	ev = m.G1
	if ev == 2 {
		goto aA
	}
	b3 = aO
aB:
	eC = m.G1
	if eC == 0 {
		goto aC
	}
	aT = b1
	aU = b2
aD:
	eE = m.G1
	b5 = 0
	if base.B2i32(eE == b5)|base.B2i32(b3 == b5) != 0 {
		goto aE
	}
	b6 = ak
aF:
	eH = m.G1
	if eH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eR = m.G1
	if eR == 1 {
		D = ai
		E = aj
		F = c
		G = s
		H = aN
		I = h
		J = i
		K = S
		L = j
		N = k
		O = 2
		goto a
	}
	b8 = b7
	goto G
ay:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	es = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aP = ep
	aQ = eq
	aR = er
	ak = es
	b1 = eu
	b2 = et
	goto az
aH:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aT
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	b7 = 0
	goto h
aA:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b3 = eB
	goto aB
aC:
	eD = m.G0
	aS = eD - 16
	m.G0 = aS
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = b4
	aT = b4
	aU = aS
	goto aD
aE:
	m.StepsLeft = d - 1
	eF = Fn2501(m, aT, aP, aQ, aR, ak)
	a = m.M
	d = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aH
	}
	b6 = eF
	goto aF
aG:
	m.G0 = aU + 16
	b7 = b6
	goto h
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[15]))
	aV = b9 + 8
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	al = base.B2i32(ca == aV)
	aW = ca
	v = aV
	w = b9
	goto I
J:
	cb = eT
	goto K
L:
	cc = al
	n = aW
	cd = s
aI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eU = m.G1
	if eU == 0 {
		goto aJ
	}
	o = cc
	am = cd
aK:
	eV = m.G1
	if eV == 0 {
		goto aL
	}
	an = o
	ao = am
aM:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(l == 3) != 0 {
		goto aN
	}
	cn = an
aO:
	a4 = cn
	a5 = ao
i:
	fx = m.G1
	if fx == 0 {
		goto aP
	}
	p = a4
	aq = a5
aQ:
	fy = m.G1
	if fy == 0 {
		goto aR
	}
	ar = p
	as = aq
aS:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(l == 4) != 0 {
		goto aT
	}
	cx = ar
aU:
	bd = cx
	au = as
j:
	ga = m.G1
	if ga == 0 {
		goto aV
	}
	cz = bd
	cA = n
aW:
	cB = cz
	cC = cA
	cD = au
	goto M
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(n+60)))
	o = ce
	am = base.B2i32(ce == 0)
	goto aK
aL:
	if am != 0 {
		a4 = o
		a5 = am
		goto i
	}
	eW = base.B2i32(o == h)
	if o == h {
		a4 = o
		a5 = eW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(eX)
	cf = b + 4
	an = cf
	ao = cf
	goto aM
aN:
	aX = 0
	eZ = m.G1
	if eZ == 2 {
		goto aX
	}
	aY = 1842
	aZ = an
	a0 = 1843
	ap = ao
	cg = aX
	ch = aX
aY:
	fa = m.G1
	if fa == 2 {
		goto aZ
	}
	ci = aX
a0:
	fh = m.G1
	if fh == 0 {
		goto a1
	}
	a2 = cg
	a3 = ch
a2:
	fj = m.G1
	ck = 0
	if base.B2i32(fj == ck)|base.B2i32(ci == ck) != 0 {
		goto a3
	}
	cl = ap
a4:
	fm = m.G1
	if fm == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fw = m.G1
	if fw == 1 {
		D = an
		E = n
		F = c
		G = ao
		H = v
		I = h
		J = i
		K = w
		L = j
		N = k
		O = 3
		goto a
	}
	cn = cm
	goto aO
aX:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aY = e4
	aZ = e5
	a0 = e6
	ap = e7
	cg = e9
	ch = e8
	goto aY
a6:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a2
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 24
	cm = 0
	goto k
aZ:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ci = fg
	goto a0
a1:
	fi = m.G0
	a1 = fi - 16
	m.G0 = a1
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cj
	a2 = cj
	a3 = a1
	goto a2
a3:
	m.StepsLeft = d - 1
	fk = Fn2501(m, a2, aY, aZ, a0, ap)
	a = m.M
	d = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a6
	}
	cl = fk
	goto a4
a5:
	m.G0 = a3 + 16
	cm = cl
	goto k
aP:
	co = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	p = co
	aq = base.B2i32(co == 0)
	goto aQ
aR:
	if aq != 0 {
		bd = p
		au = aq
		goto j
	}
	fz = base.B2i32(p == h)
	if p == h {
		bd = p
		au = fz
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(fA)
	cp = b + 4
	ar = cp
	as = cp
	goto aS
aT:
	a6 = 0
	fC = m.G1
	if fC == 2 {
		goto a7
	}
	a7 = 1842
	a8 = ar
	a9 = 1843
	at = as
	cq = a6
	cr = a6
a8:
	fN = m.G1
	if fN == 2 {
		goto a9
	}
	cs = a6
ba:
	fU = m.G1
	if fU == 0 {
		goto bb
	}
	bb = cq
	bc = cr
bc:
	fW = m.G1
	cu = 0
	if base.B2i32(fW == cu)|base.B2i32(cs == cu) != 0 {
		goto bd
	}
	cv = at
be:
	fZ = m.G1
	if fZ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f9 = m.G1
	if f9 == 1 {
		D = ar
		E = n
		F = c
		G = as
		H = v
		I = h
		J = i
		K = w
		L = j
		N = k
		O = 4
		goto a
	}
	cx = cw
	goto aU
a7:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 24
	fG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	fI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+20))
	a7 = fH
	a8 = fI
	a9 = fJ
	at = fK
	cq = fM
	cr = fL
	goto a8
bg:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bb
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 24
	cw = 0
	goto l
a9:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cs = fT
	goto ba
bb:
	fV = m.G0
	ba = fV - 16
	m.G0 = ba
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ct
	bb = ct
	bc = ba
	goto bc
bd:
	m.StepsLeft = d - 1
	fX = Fn2501(m, bb, a7, a8, a9, at)
	a = m.M
	d = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bg
	}
	cv = fX
	goto be
bf:
	m.G0 = bc + 16
	cw = cv
	goto l
aV:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = base.B2i32(v != av)
	if v != av {
		cc = cy
		n = av
		cd = au
		goto aI
	}
	cz = cy
	cA = av
	goto aW
N:
	cE = w + 584
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	be = base.B2i32(cF == 0)
	bf = cE
	cG = cF
	goto O
P:
	if be != 0 {
		goto c
	}
	cH = 0
	cI = cH
	cJ = cH
	bg = w + 580
	goto Q
S:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	cM = *(*int32)(unsafe.Add(a, uint32(ge+aw)))
	bj = cM
	ax = base.B2i32(cM == h)
	goto T
U:
	if ax != 0 {
		aA = bi
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(gg)
	cN = b + 4
	ay = cN
	bk = cN
	goto V
W:
	bl = 0
	gi = m.G1
	if gi == 2 {
		goto bh
	}
	bm = 1842
	bn = ay
	bo = 1843
	az = bk
	cO = bl
	cP = bl
bi:
	gu = m.G1
	if gu == 2 {
		goto bj
	}
	cQ = bl
bk:
	gB = m.G1
	if gB == 0 {
		goto bl
	}
	bq = cO
	br = cP
bm:
	gD = m.G1
	cS = 0
	if base.B2i32(gD == cS)|base.B2i32(cQ == cS) != 0 {
		goto bn
	}
	cT = az
bo:
	gG = m.G1
	if gG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gQ = m.G1
	if gQ == 1 {
		D = bh
		E = aw
		F = c
		G = bf
		H = ay
		I = h
		J = i
		K = bk
		L = ax
		N = bg
		O = 5
		goto a
	}
	cV = cU
	goto X
bh:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 24
	gm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bm = gn
	bn = gp
	bo = gq
	az = gr
	cO = gt
	cP = gs
	goto bi
bq:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bq
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 24
	cU = 0
	goto m
bj:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cQ = gA
	goto bk
bl:
	gC = m.G0
	bp = gC - 16
	m.G0 = bp
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cR
	bq = cR
	br = bp
	goto bm
bn:
	m.StepsLeft = d - 1
	gE = Fn2501(m, bq, bm, bn, bo, az)
	a = m.M
	d = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bq
	}
	cT = gE
	goto bo
bp:
	m.G0 = br + 16
	cU = cT
	goto m
Y:
	gS = *(*int32)(unsafe.Add(a, uint32(bf)))
	cW = gS
	goto Z
ab:
	bs = bh + 1
	gU = base.B2i32(uint32(bs) < uint32(aA))
	if uint32(bs) < uint32(aA) {
		bh = bs
		aw = aw + 12
		bi = aA
		cK = gU
		cL = ax
		goto R
	}
	goto c
ac:
	gW = *(*int32)(unsafe.Add(a, _consts[14]))
	if gW == 0 {
		goto br
	}
bs:
	m.G0 = b - -64
	goto ad
br:
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	gX = *(*int32)(unsafe.Add(a, uint32(aB+184)))
	gY = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	if gX == gY {
	}
	bt = aB + 48
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	cX = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	g0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if g0 == 0 {
		goto bt
	}
bu:
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(aB+44))) = 0
	goto bu
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var P, dx, dy, dz, dA, dB, w, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var Q, K, g, b8, at, b9, L, N, Y, dL, dM, dN, dO, dP, dQ, dR int32
	var v, dS, dT, ca, a4, h, dU, dV, dW, a5, cb, dX, cc, cd, dY, ce int32
	var b, au, dZ, cf, a6, d0, d1, d2, d3, d4, Z, d5, d6, d7, d8, d9 int32
	var ea, R, av, a7, aw, cg, ch, eb, ec, ed, ee, ef, eg, eh, ci, ei int32
	var ej, cj, ax, j, ek, ck, cl, el, cm, a8, a9, ba, em, cn, en, eo int32
	var bb, ep, eq, er, bc, es, et, eu, ev, ew, ex, ey, aa, ez, eA, eB int32
	var co, eC, i, eD, ay, eE, az, aA, aB, eF, bd, eG, eH, eI, eJ, eK int32
	var ab, eL, eM, eN, eO, eP, eQ, S, aC, be, aD, cp, cq, eR, eS, eT int32
	var eU, eV, eW, eX, cr, eY, eZ, cs, aE, k, e0, ct, cu, e1, cv, bf int32
	var bg, bh, e2, cw, e3, e4, bi, e5, e6, e7, bj, e8, e9, fa, fb, fc int32
	var fd, fe, ac, ff, fg, fh, cx, cy, fi, bk, fj, aF, ao, ad, fk, fl int32
	var aG, fm, fn, fo, ap, fp, aH, fq, bl, aq, fr, bm, cz, fs, ft, bn int32
	var cA, fu, fv, bo, cB, fw, fx, cC, aI, bp, bq, cD, fy, fz, ae, aJ int32
	var aK, fA, br, fB, fC, fD, fE, fF, af, fG, fH, fI, fJ, fK, fL, T int32
	var aL, bs, aM, cE, cF, fM, fN, fO, fP, fQ, fR, fS, cG, fT, fU, cH int32
	var aN, l, fV, cI, cJ, fW, cK, bt, bu, bv, fX, cL, fY, fZ, bw, f0 int32
	var f1, f2, bx, f3, f4, f5, f6, f7, f8, f9, ag, ga, gb, gc, cM, gd int32
	var by, ge, x, r, d, cN, cO, gf, bz, cP, bA, cQ, gg, aO, gh, aP int32
	var gi, gj, cR, gk, gl, gm, gn, cS, gp, cT, gq, bB, gr, ah, aQ, U int32
	var gs, gt, aR, gu, cU, bC, s, ai, V, gv, cV, gw, gx, ar, gy, y int32
	var O, z, gz, gA, gB, cW, cX, gC, bD, cY, gD, cZ, c0, gE, c1, c int32
	var aS, bE, bF, gF, bG, gG, gH, gI, gJ, gK, aj, gL, gM, gN, gO, gP int32
	var gQ, W, aT, bH, aU, c2, c3, gR, gS, gT, gU, gV, gW, gX, c4, gY int32
	var gZ, c5, aV, n, g0, c6, c7, g1, c8, bI, bJ, bK, g2, c9, g3, g4 int32
	var bL, g5, g6, g7, bM, g8, g9, ha, hb, hc, hd, he, ak, hf, hg, hh int32
	var da, hi, as, hj, hk, db, t, e, p, q, hl, hm, hn, aW, ho, bN int32
	var bO, aX, hp, bP, hq, hr, hs, ht, hu, bQ, hv, hw, hx, aY, dc, dd int32
	var hy, hz, hA, hB, hC, hD, hE, de, hF, hG, bR, bS, bT, hH, df, hI int32
	var hJ, dg, hK, hL, hM, hN, hO, hP, hQ, bU, hR, hS, hT, dh, hU, al int32
	var hV, bV, bW, hW, bX, bY, hX, hY, di, aZ, bZ, b0, dj, dk, dl, hZ int32
	var b1, h0, h1, h2, h3, h4, am, h5, h6, h7, h8, h9, ia, X, a0, b2 int32
	var a1, dm, dn, ib, ic, id, ie, ig, ih, ii, do, ij, ik, dp, a2, o int32
	var il, dq, dr, im, ds, b3, b4, b5, in, dt, io, ip, b6, iq, ir, is int32
	var b7, it, iu, iv, iw, ix, iy, iz, an, iA, iB, iC, du, iD, dv, iE int32
	var dw, u, iF, A, B, C, D, E, F, G, H, I, iG, iH, iI, iJ int32
	var iK, iL, J, iM, iN, iO int32
	var a3, iP, iQ, iR int64
	P = 0
	dx = m.G1
	if dx == 2 {
		goto x
	}
	Q = l0
	K = l1
	g = l2
	b8 = P
	at = P
	b9 = P
	L = P
	N = P
	Y = P
y:
	dL = m.G1
	if dL == 2 {
		goto z
	}
	v = P
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	a4 = b8
	h = b9
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	au = a4
E:
	dZ = m.G1
	cf = 0
	if base.B2i32(dZ == cf)|base.B2i32(v == cf) != 0 {
		goto F
	}
	i = at
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	ay = au
I:
	eE = m.G1
	if eE == 0 {
		goto J
	}
	az = Q
	aA = K
	aB = g
K:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(v == 1) != 0 {
		goto L
	}
	bk = az
M:
	fj = m.G1
	if fj == 0 {
		goto N
	}
	aF = bk
	ao = aA
	ad = aB
O:
	fk = m.G1
	if fk == 0 {
		goto P
	}
	aG = ay
Q:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(v == 2) != 0 {
		goto R
	}
	ap = ad
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
	aJ = aF
	aK = ap
U:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(v == 3) != 0 {
		goto V
	}
	by = aJ
W:
	ge = m.G1
	if ge == 0 {
		goto X
	}
	x = by
	r = ao
	d = aK
	cN = aG
	cO = i
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	ah = cN
	aQ = cO
	U = Y
aa:
	gs = m.G1
	if gs == 0 {
		goto ab
	}
	bC = ah
	s = aQ
	ai = L
	V = N
ac:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(v == 4) != 0 {
		goto ad
	}
	ar = bC
ae:
	gy = m.G1
	if gy == 0 {
		goto af
	}
	aS = ar
	bE = ai
	bF = V
ag:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(v == 5) != 0 {
		goto ah
	}
	as = s
ai:
	hj = m.G1
	if hj == 0 {
		goto aj
	}
	db = aS
ak:
	t = db
	e = as
	p = bE
	q = bF
d:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(v == 6) != 0 {
		goto al
	}
	aW = t
am:
	ho = m.G1
	if ho == 0 {
		goto an
	}
	aX = d
ao:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(v == 7) != 0 {
		goto ap
	}
	al = aX
aq:
	hV = m.G1
	if hV == 0 {
		goto ar
	}
	aZ = x
	bZ = r
	b0 = al
	dj = aW
	dk = p
	dl = U
as:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(v == 8) != 0 {
		goto at
	}
	dv = aZ
au:
	iE = m.G1
	if iE != 0 {
		goto av
	}
	dw = dv + e
aw:
	u = dw
c:
	iF = m.G1
	if iF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 36
	dB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = dC
	K = dK
	g = dD
	b8 = dE
	at = dF
	b9 = dG
	L = dH
	N = dI
	Y = dJ
	goto y
e:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = I
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(J))) = A
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = H
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 36
	m.StepsLeft = f
	return 0
z:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	v = dR
	goto A
B:
	dT = m.G0
	ca = dT - 80
	m.G0 = ca
	a4 = base.B2i32(g == 0)
	h = ca
	goto C
D:
	if a4 == 0 {
		goto ay
	}
az:
	if g == 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = dW & 31
aA:
	switch cb {
	case 0:
		ce = 16903930
		goto h
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8:
		goto aI
	case 9:
		goto aJ
	case 10:
		goto aK
	case 11:
		goto aL
	case 12:
		goto aM
	case 13:
		goto aN
	case 14:
		goto aO
	case 15:
		goto aP
	default:
	case 17:
		goto aQ
	case 18:
		goto aR
	case 19:
		goto aS
	case 20:
		goto aT
	case 21:
		goto aU
	case 22:
		goto aV
	case 26:
		goto aW
	case 28:
		goto aX
	case 29:
		goto aY
	case 30:
		goto aZ
	}
	b = 16825688
a:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b
	au = h + 32
	goto E
ay:
	dV = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		x = Q
		r = K
		d = g
		cN = dV
		cO = at
		goto Y
	}
	goto az
h:
	b = ce
	goto a
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[29])))
	ce = dY
	goto h
g:
	a5 = base.I32_rotl(g, int32(31))
	if base.B2i32(uint32(a5) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a5)%32))&1) != 0 {
		goto a0
	}
	cb = g&1 | 20
	goto aA
aM:
	if g == 0 {
		goto a1
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cc = *(*int32)(unsafe.Add(a, uint32(dX&-2)))
	if cc != 0 {
		goto a2
	}
	cd = 16911187
a3:
	b = cd
	goto a
aY:
	b = 16904763
	goto a
aZ:
	b = 16910090
	goto a
aX:
	b = 16894462
	goto a
aW:
	b = 16897944
	goto a
aV:
	b = 16902827
	goto a
aU:
	b = 16899945
	goto a
aT:
	b = 16900127
	goto a
aS:
	b = 16903633
	goto a
aR:
	b = 16903338
	goto a
aQ:
	b = 16900328
	goto a
aP:
	b = 16900966
	goto a
aO:
	b = 16891335
	goto a
aN:
	b = 16901692
	goto a
aL:
	b = 16904471
	goto a
aK:
	b = 16899954
	goto a
aJ:
	b = 16893795
	goto a
aI:
	b = 16901660
	goto a
aH:
	b = 16891077
	goto a
aG:
	b = 16897654
	goto a
aF:
	b = 16902059
	goto a
aE:
	b = 16893873
	goto a
aD:
	b = 16904394
	goto a
aC:
	b = 16894406
	goto a
aB:
	b = 16893857
	goto a
a1:
	b = 16911187
	goto a
a2:
	cd = cc
	goto a3
F:
	a6 = 0
	d0 = m.G1
	if d0 == 2 {
		goto a4
	}
	R = Q
	av = K
	a7 = 16810140
	aw = au
	cg = a6
	ch = a6
a5:
	eb = m.G1
	if eb == 2 {
		goto a6
	}
	ci = a6
a7:
	ei = m.G1
	if ei == 0 {
		goto a8
	}
	ax = cg
	j = ch
a9:
	ek = m.G1
	if ek == 0 {
		goto ba
	}
	a9 = av
	ba = ax
bb:
	em = m.G1
	cn = 0
	if base.B2i32(em == cn)|base.B2i32(ci == cn) != 0 {
		goto bc
	}
	bb = ba
bd:
	ep = m.G1
	if ep == 0 {
		goto be
	}
bf:
	bc = bb
i:
	es = m.G1
	if es == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		A = Q
		B = K
		C = g
		D = au
		E = at
		F = L
		G = N
		H = Y
		I = 0
		goto e
	}
	i = co
	goto G
a4:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 24
	d4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	R = d5
	av = d6
	a7 = d7
	aw = d8
	cg = ea
	ch = d9
	goto a5
bh:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ba
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	co = 0
	goto j
a6:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ci = eh
	goto a7
a8:
	ej = m.G0
	cj = ej - 32
	m.G0 = cj
	ax = base.B2i32(R == 0)
	j = cj
	goto a9
ba:
	if ax == 0 {
		goto bi
	}
	cl = ax
bj:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	el = 520
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 3467
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cm
	if R != 0 {
		goto bk
	}
	a8 = cm
bl:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a8
	a9 = j + 4
	ba = cl
	goto bb
bi:
	ck = -1
	if av <= 0 {
		bc = ck
		goto i
	}
	cl = ck
	goto bj
bk:
	a8 = av - 1
	goto bl
bc:
	m.StepsLeft = f - 1
	en = Fn5797(m, a9, a7, aw)
	a = m.M
	f = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bh
	}
	bb = en
	goto bd
be:
	if R == 0 {
		bc = bb
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(er)
	goto bf
bg:
	m.G0 = j + 32
	co = bc
	goto j
H:
	if uint32(K) <= uint32(i) {
		u = i
		goto c
	}
	ay = base.B2i32(g&1 == 0)
	goto I
J:
	if ay != 0 {
		aF = Q
		ao = K
		ad = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g >> 1
	az = h + 16
	aA = K - i
	aB = Q + i
	goto K
L:
	bd = 0
	eG = m.G1
	if eG == 2 {
		goto bm
	}
	S = aB
	aC = aA
	be = 16875199
	aD = az
	cp = bd
	cq = bd
bn:
	eR = m.G1
	if eR == 2 {
		goto bo
	}
	cr = bd
bp:
	eY = m.G1
	if eY == 0 {
		goto bq
	}
	aE = cp
	k = cq
br:
	e0 = m.G1
	if e0 == 0 {
		goto bs
	}
	bg = aC
	bh = aE
bt:
	e2 = m.G1
	cw = 0
	if base.B2i32(e2 == cw)|base.B2i32(cr == cw) != 0 {
		goto bu
	}
	bi = bh
bv:
	e5 = m.G1
	if e5 == 0 {
		goto bw
	}
bx:
	bj = bi
k:
	e8 = m.G1
	if e8 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cy = 1
	fi = m.G1
	if fi == cy {
		A = az
		B = aA
		C = aB
		D = ay
		E = i
		F = L
		G = N
		H = Y
		I = cy
		goto e
	}
	bk = cx
	goto M
bm:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 24
	eK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	eM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	S = eL
	aC = eM
	be = eN
	aD = eO
	cp = eQ
	cq = eP
	goto bn
bz:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bh
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	cx = 0
	goto l
bo:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cr = eX
	goto bp
bq:
	eZ = m.G0
	cs = eZ - 32
	m.G0 = cs
	aE = base.B2i32(S == 0)
	k = cs
	goto br
bs:
	if aE == 0 {
		goto bA
	}
	cu = aE
bB:
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	e1 = 520
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 3467
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cv
	if S != 0 {
		goto bC
	}
	bf = cv
bD:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bf
	bg = k + 4
	bh = cu
	goto bt
bA:
	ct = -1
	if aC <= 0 {
		bj = ct
		goto k
	}
	cu = ct
	goto bB
bC:
	bf = aC - 1
	goto bD
bu:
	m.StepsLeft = f - 1
	e3 = Fn5797(m, bg, be, aD)
	a = m.M
	f = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bz
	}
	bi = e3
	goto bv
bw:
	if S == 0 {
		bj = bi
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(e7)
	goto bx
by:
	m.G0 = k + 32
	cx = bj
	goto l
N:
	u = bk + i
	goto c
P:
	fl = base.B2i32(ad&254 != 14)
	if ad&254 != 14 {
		u = i
		goto c
	}
	aG = fl
	goto Q
R:
	m.StepsLeft = f - 1
	fn = Fn6285(m, ad)
	a = m.M
	f = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		A = aF
		B = ao
		C = ad
		D = aG
		E = i
		F = L
		G = N
		H = Y
		I = 2
		goto e
	}
	ap = fn
	goto S
T:
	aH = 0
	fq = m.G0
	bl = fq - 16
	if 174 < uint32(ap) {
		goto bE
	}
	aq = ap
bF:
	if aq == 0 {
		ae = aH
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(fr) <= uint32(aq) {
		ae = aH
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bm
	cz = bm + 20
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if fs&1 == 0 {
		goto bG
	}
	bn = cz
bH:
	cA = int32(uint32(aq) >> 9)
	fu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(fu) <= uint32(cA) {
		aI = aH
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(fv+cA<<2)))
	if bo == 0 {
		aI = aH
		goto m
	}
	cB = bo + 20
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bo+16))))
	if fw&1 != 0 {
		goto bI
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = fx
bJ:
	aI = cC + aq&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bl + 12
	bp = 0
	if aI == bp {
		ae = bp
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if bq == 0 {
		ae = bp
		goto f
	}
	cD = bq + 16
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if fy&32 == 0 {
		ae = cD
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cD)))
	ae = fz
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	aJ = ao - i
	aK = aF + i
	goto U
bE:
	aq = int32(uint32(ap) >> 4)
	goto bF
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(cz)))
	bn = ft
	goto bH
bI:
	cC = cB
	goto bJ
V:
	br = 0
	fB = m.G1
	if fB == 2 {
		goto bK
	}
	T = aK
	aL = aJ
	bs = 16810094
	aM = h
	cE = br
	cF = br
bL:
	fM = m.G1
	if fM == 2 {
		goto bM
	}
	cG = br
bN:
	fT = m.G1
	if fT == 0 {
		goto bO
	}
	aN = cE
	l = cF
bP:
	fV = m.G1
	if fV == 0 {
		goto bQ
	}
	bu = aL
	bv = aN
bR:
	fX = m.G1
	cL = 0
	if base.B2i32(fX == cL)|base.B2i32(cG == cL) != 0 {
		goto bS
	}
	bw = bv
bT:
	f0 = m.G1
	if f0 == 0 {
		goto bU
	}
bV:
	bx = bw
n:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		A = aJ
		B = ao
		C = aK
		D = aG
		E = i
		F = L
		G = N
		H = Y
		I = 3
		goto e
	}
	by = cM
	goto W
bK:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 24
	fF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	fH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(af)+20))
	T = fG
	aL = fH
	bs = fI
	aM = fJ
	cE = fL
	cF = fK
	goto bL
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = T
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = bv
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 24
	cM = 0
	goto o
bM:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cG = fS
	goto bN
bO:
	fU = m.G0
	cH = fU - 32
	m.G0 = cH
	aN = base.B2i32(T == 0)
	l = cH
	goto bP
bQ:
	if aN == 0 {
		goto bY
	}
	cJ = aN
bZ:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	fW = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 3467
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cK
	if T != 0 {
		goto b0
	}
	bt = cK
b1:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bt
	bu = l + 4
	bv = cJ
	goto bR
bY:
	cI = -1
	if aL <= 0 {
		bx = cI
		goto n
	}
	cJ = cI
	goto bZ
b0:
	bt = aL - 1
	goto b1
bS:
	m.StepsLeft = f - 1
	fY = Fn5797(m, bu, bs, aM)
	a = m.M
	f = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bX
	}
	bw = fY
	goto bT
bU:
	if T == 0 {
		bx = bw
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(f2)
	goto bV
bW:
	m.G0 = l + 32
	cM = bx
	goto o
X:
	u = by + i
	goto c
Z:
	bz = 0
	cP = *(*int32)(unsafe.Add(a, _consts[14]))
	if cP == bz {
		goto b2
	}
	aO = cP
b3:
	if aO != 0 {
		goto b4
	}
b5:
	aP = aO
p:
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gi == 1 {
		goto b6
	}
b7:
	if aP == 0 {
		goto b8
	}
	cS = aP + 328
b9:
	gp = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gp
ca:
	bB = cT
cb:
	gr = *(*int32)(unsafe.Add(a, uint32(bB+536)))
	ah = bB
	aQ = 0
	U = base.B2i32(uint32(d) < uint32(gr))
	goto aa
cc:
	gq = *(*int32)(unsafe.Add(a, uint32(aO+328)))
	bB = gq
	goto cb
b2:
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = bA
	if bA == 0 {
		aP = bz
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if cQ == 0 {
		aP = bz
		goto p
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	aO = gg
	goto b3
b4:
	gh = *(*int32)(unsafe.Add(a, _consts[21]))
	if gh == 0 {
		goto cc
	}
	goto b5
b6:
	gj = *(*int32)(unsafe.Add(a, _consts[15]))
	cR = gj + 616
	gk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if gk != 0 {
		cS = cR
		goto b9
	}
	goto b7
b8:
	gl = *(*int32)(unsafe.Add(a, _consts[15]))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+32)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm+328)))
	cT = gn
	goto ca
ab:
	if U != 0 {
		t = ah
		e = aQ
		p = L
		q = N
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ah+540)))
	if uint32(gt) < uint32(d) {
		t = ah
		e = aQ
		p = L
		q = N
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ah+524)))
	if aR != 0 {
		goto cd
	}
	cU = 0
ce:
	bC = aR
	s = 0
	ai = cU
	V = aR + 8
	goto ac
cd:
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	cU = gu
	goto ce
ad:
	cV = 4
	m.StepsLeft = f - 1
	gw = Fn8183(m, d, V, ai, cV, 1840)
	a = m.M
	f = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		A = x
		B = r
		C = d
		D = bC
		E = s
		F = ai
		G = V
		H = U
		I = cV
		goto e
	}
	ar = gw
	goto ae
af:
	if ar == 0 {
		t = ar
		e = s
		p = ai
		q = V
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	if y == 0 {
		t = y
		e = s
		p = ai
		q = V
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y+18))))
	if O == 0 {
		t = y
		e = s
		p = O
		q = V
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(d) < uint32(z) {
		t = y
		e = s
		p = O
		q = z
		goto d
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(y+16))))
	if uint32(z+O*gz) <= uint32(d) {
		t = y
		e = s
		p = O
		q = z
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(y+8)))
	gA = base.B2i32(uint64(a3) <= uint64(a3*base.I64_extend_i32_u(d-z)&281474976710655))
	if uint64(a3) <= uint64(a3*base.I64_extend_i32_u(d-z)&281474976710655) {
		t = gA
		e = s
		p = O
		q = z
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = gB & 31
	if uint32(cW) <= 30 {
		goto cf
	}
cg:
	if d == 0 {
		goto q
	}
	if d&3 != 0 {
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = gC & 31
ch:
	switch cY {
	case 0:
		c1 = 16903930
		goto r
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	case 4:
		goto cl
	case 5:
		goto cm
	case 6:
		goto cn
	case 7:
		goto co
	case 8:
		goto cp
	case 9:
		goto cq
	case 10:
		goto cr
	case 11:
		goto cs
	case 12:
		goto ct
	case 13:
		goto cu
	case 14:
		goto cv
	case 15:
		goto cw
	default:
	case 17:
		goto cx
	case 18:
		goto cy
	case 19:
		goto cz
	case 20:
		goto cA
	case 21:
		goto cB
	case 22:
		goto cC
	case 26:
		goto cD
	case 28:
		goto cE
	case 29:
		goto cF
	case 30:
		goto cG
	}
	c = 16825688
b:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = d
	aS = h - -64
	bE = O
	bF = z
	goto ag
cf:
	cX = int32(1) << (uint(cW) % 32) & 1610612737
	if cX != 0 {
		t = cX
		e = s
		p = O
		q = z
		goto d
	}
	goto cg
r:
	c = c1
	goto b
cH:
	gE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[29])))
	c1 = gE
	goto r
q:
	bD = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(bD) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bD)%32))&1) != 0 {
		goto cH
	}
	cY = d&1 | 20
	goto ch
ct:
	if d == 0 {
		goto cI
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cZ = *(*int32)(unsafe.Add(a, uint32(gD&-2)))
	if cZ != 0 {
		goto cJ
	}
	c0 = 16911187
cK:
	c = c0
	goto b
cF:
	c = 16904763
	goto b
cG:
	c = 16910090
	goto b
cE:
	c = 16894462
	goto b
cD:
	c = 16897944
	goto b
cC:
	c = 16902827
	goto b
cB:
	c = 16899945
	goto b
cA:
	c = 16900127
	goto b
cz:
	c = 16903633
	goto b
cy:
	c = 16903338
	goto b
cx:
	c = 16900328
	goto b
cw:
	c = 16900966
	goto b
cv:
	c = 16891335
	goto b
cu:
	c = 16901692
	goto b
cs:
	c = 16904471
	goto b
cr:
	c = 16899954
	goto b
cq:
	c = 16893795
	goto b
cp:
	c = 16901660
	goto b
co:
	c = 16891077
	goto b
cn:
	c = 16897654
	goto b
cm:
	c = 16902059
	goto b
cl:
	c = 16893873
	goto b
ck:
	c = 16904394
	goto b
cj:
	c = 16894406
	goto b
ci:
	c = 16893857
	goto b
cI:
	c = 16911187
	goto b
cJ:
	c0 = cZ
	goto cK
ah:
	bG = 0
	gG = m.G1
	if gG == 2 {
		goto cL
	}
	W = x
	aT = r
	bH = 16922993
	aU = aS
	c2 = bG
	c3 = bG
cM:
	gR = m.G1
	if gR == 2 {
		goto cN
	}
	c4 = bG
cO:
	gY = m.G1
	if gY == 0 {
		goto cP
	}
	aV = c2
	n = c3
cQ:
	g0 = m.G1
	if g0 == 0 {
		goto cR
	}
	bJ = aT
	bK = aV
cS:
	g2 = m.G1
	c9 = 0
	if base.B2i32(g2 == c9)|base.B2i32(c4 == c9) != 0 {
		goto cT
	}
	bL = bK
cU:
	g5 = m.G1
	if g5 == 0 {
		goto cV
	}
cW:
	bM = bL
s:
	g8 = m.G1
	if g8 == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hi = m.G1
	if hi == 1 {
		A = x
		B = r
		C = d
		D = aS
		E = s
		F = bE
		G = bF
		H = U
		I = 5
		goto e
	}
	as = da
	goto ai
cL:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 24
	gK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	W = gL
	aT = gM
	bH = gN
	aU = gO
	c2 = gQ
	c3 = gP
	goto cM
cY:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = W
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = bK
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 24
	da = 0
	goto t
cN:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c4 = gX
	goto cO
cP:
	gZ = m.G0
	c5 = gZ - 32
	m.G0 = c5
	aV = base.B2i32(W == 0)
	n = c5
	goto cQ
cR:
	if aV == 0 {
		goto cZ
	}
	c7 = aV
c0:
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	g1 = 520
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 3467
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = c8
	if W != 0 {
		goto c1
	}
	bI = c8
c2:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bI
	bJ = n + 4
	bK = c7
	goto cS
cZ:
	c6 = -1
	if aT <= 0 {
		bM = c6
		goto s
	}
	c7 = c6
	goto c0
c1:
	bI = aT - 1
	goto c2
cT:
	m.StepsLeft = f - 1
	g3 = Fn5797(m, bJ, bH, aU)
	a = m.M
	f = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto cY
	}
	bL = g3
	goto cU
cV:
	if W == 0 {
		bM = bL
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(g7)
	goto cW
cX:
	m.G0 = n + 32
	da = bM
	goto t
aj:
	hk = base.B2i32(uint32(r) <= uint32(as))
	if uint32(r) <= uint32(as) {
		u = as
		goto c
	}
	db = hk
	goto ak
al:
	m.StepsLeft = f - 1
	hm = Fn2832(m, d)
	a = m.M
	f = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		A = x
		B = r
		C = d
		D = t
		E = e
		F = p
		G = q
		H = U
		I = 6
		goto e
	}
	aW = hm
	goto am
an:
	if aW != 0 {
		u = e
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bN == 0 {
		goto c3
	}
	if bN&-3 == 0 {
		u = e
		goto c
	}
	aX = bN
	goto ao
c3:
	if uint32(r) <= uint32(e+20) {
		u = e
		goto c
	}
	bO = x + e
	iP = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(bO)+13)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(bO))) = iR
	u = e
	goto c
ap:
	bP = 0
	hq = m.G1
	if hq == 2 {
		goto c4
	}
	aY = aX
	dc = bP
	dd = bP
c5:
	hy = m.G1
	if hy == 2 {
		goto c6
	}
	de = bP
c7:
	hF = m.G1
	if hF == 0 {
		goto c8
	}
	bS = dc
	bT = dd
c9:
	hH = m.G1
	df = 0
	if base.B2i32(hH == df)|base.B2i32(de == df) != 0 {
		goto da
	}
	dg = aY
db:
	hK = m.G1
	if hK == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hU = m.G1
	if hU == 1 {
		A = x
		B = r
		C = aX
		D = aW
		E = e
		F = p
		G = q
		H = U
		I = 7
		goto e
	}
	al = dh
	goto aq
c4:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	hw = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	aY = hv
	dc = hx
	dd = hw
	goto c5
dd:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aY
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bS
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	dh = 0
	goto u
c6:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	de = hE
	goto c7
c8:
	hG = m.G0
	bR = hG - 16
	m.G0 = bR
	bS = bR + 15
	bT = bR
	goto c9
da:
	m.StepsLeft = f - 1
	hI = Fn6777(m, aY, bS)
	a = m.M
	f = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto dd
	}
	dg = hI
	goto db
dc:
	m.G0 = bT + 16
	dh = dg
	goto u
ar:
	if al == 2 {
		u = e
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(al+12)))
	bW = 0
	hW = base.B2i32(bW < bV)
	if bW < bV {
		goto de
	}
	bX = bW
df:
	bY = al + 16
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hX&32 != 0 {
		goto dg
	}
	di = bY
dh:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = di
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bX
	aZ = x + e
	bZ = r - e
	b0 = h + 48
	dj = bY
	dk = bX
	dl = hW
	goto as
de:
	bX = bV
	goto df
dg:
	hY = *(*int32)(unsafe.Add(a, uint32(bY)))
	di = hY
	goto dh
at:
	b1 = 0
	h0 = m.G1
	if h0 == 2 {
		goto di
	}
	X = aZ
	a0 = bZ
	b2 = 16950905
	a1 = b0
	dm = b1
	dn = b1
dj:
	ib = m.G1
	if ib == 2 {
		goto dk
	}
	do = b1
dl:
	ij = m.G1
	if ij == 0 {
		goto dm
	}
	a2 = dm
	o = dn
dn:
	il = m.G1
	if il == 0 {
		goto do
	}
	b4 = a0
	b5 = a2
dp:
	in = m.G1
	dt = 0
	if base.B2i32(in == dt)|base.B2i32(do == dt) != 0 {
		goto dq
	}
	b6 = b5
dr:
	iq = m.G1
	if iq == 0 {
		goto ds
	}
dt:
	b7 = b6
v:
	it = m.G1
	if it == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iD = m.G1
	if iD == 1 {
		A = aZ
		B = bZ
		C = b0
		D = dj
		E = e
		F = dk
		G = q
		H = dl
		I = 8
		goto e
	}
	dv = du
	goto au
di:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 24
	h4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(am)))
	h6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(am)+20))
	X = h5
	a0 = h6
	b2 = h7
	a1 = h8
	dm = ia
	dn = h9
	goto dj
dv:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(an))) = X
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = b5
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 24
	du = 0
	goto w
dk:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	do = ii
	goto dl
dm:
	ik = m.G0
	dp = ik - 32
	m.G0 = dp
	a2 = base.B2i32(X == 0)
	o = dp
	goto dn
do:
	if a2 == 0 {
		goto dw
	}
	dr = a2
dx:
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = X
	im = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 3467
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ds
	if X != 0 {
		goto dy
	}
	b3 = ds
dz:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b3
	b4 = o + 4
	b5 = dr
	goto dp
dw:
	dq = -1
	if a0 <= 0 {
		b7 = dq
		goto v
	}
	dr = dq
	goto dx
dy:
	b3 = a0 - 1
	goto dz
dq:
	m.StepsLeft = f - 1
	io = Fn5797(m, b4, b2, a1)
	a = m.M
	f = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		goto dv
	}
	b6 = io
	goto dr
ds:
	if X == 0 {
		b7 = b6
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)+4))
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(ir))) = uint8(is)
	goto dt
du:
	m.G0 = o + 32
	du = b7
	goto w
av:
	dw = e
	goto aw
ax:
	m.G0 = h + 80
	m.StepsLeft = f
	return u
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2864(m, V, x)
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
	Fn6332(m, ao, 1873, c)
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
	Fn2864(m, X, A)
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
	Fn2864(m, Y, C)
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
	Fn2864(m, Z, E)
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
	Fn2864(m, aa, G)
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
	Fn2864(m, aK, U)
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
func Fn3105(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, cN, cO, cP, cQ, cR, w, cS, cT, cU, cV, cW, cX, b, bg, bh int32
	var X, p, q, cY, cZ, c0, c1, c2, c3, c4, f, c5, bi, x, r, c6 int32
	var aw, Y, u, c7, bj, c8, bk, c9, da, db, bl, K, dc, Z, dd, L int32
	var de, df, bm, bn, bo, bp, ax, aa, dg, N, dh, di, dj, dk, dl, y int32
	var dm, dn, do, dp, dq, dr, z, ab, ac, bq, br, bs, ds, dt, du, dv int32
	var dw, dx, dy, ay, dz, dA, ad, bt, bu, dB, dC, dD, ae, O, az, dE int32
	var bv, bw, dF, dG, s, dH, dI, bx, A, aA, af, aB, dJ, by, bz, bA int32
	var bB, dK, bC, bD, bE, bF, bG, dL, bH, dM, dN, bI, bJ, bK, bL, bM int32
	var dO, dP, dQ, dR, dS, dT, B, dU, dV, dW, bN, bO, dX, d, dY, dZ int32
	var bP, bQ, d0, bR, bS, aC, d1, d2, d3, P, bT, bU, bV, d4, d5, aD int32
	var bW, bX, bY, Q, R, bZ, aE, b0, b1, ag, aF, aG, S, ah, aH, aI int32
	var d6, d7, T, b2, d8, d9, aJ, aK, aL, aM, b3, ea, b4, eb, ec, b5 int32
	var b6, aN, ed, ee, ai, b7, aO, aP, ef, b8, b9, eg, ca, cb, aQ, aR int32
	var aS, aT, aU, eh, ei, ej, aV, aW, aX, aY, aZ, ek, U, el, em, en int32
	var eo, ep, C, eq, er, es, et, eu, ev, D, aj, ak, cc, cd, ce, ew int32
	var ex, ey, ez, eA, eB, eC, a0, eD, eE, al, cf, cg, eF, eG, eH, am int32
	var V, a1, eI, ch, ci, eJ, eK, t, eL, eM, cj, E, a2, an, a3, eN int32
	var ck, cl, cm, cn, eO, co, cp, cq, cr, cs, eP, ct, eQ, eR, cu, cv int32
	var cw, cx, cy, eS, eT, eU, eV, eW, eX, F, eY, eZ, e0, cz, e1, e int32
	var e2, cA, cB, e3, cC, cD, e4, cE, g, G, H, I, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ao, ff, fg, fh, a4, a5, a6, a7, a8, fi int32
	var fj, ap, fk, fl, fm, W, aq, ar, as, at, au, fn, fo, fp, cF, a9 int32
	var ba, bb, bc, bd, fq, fr, av, fs, ft, fu, cG, cH, cI, cJ, cK, cL int32
	var fv, fw, be, fx, fy, fz, h, i, j, k, l, n, o, fA, fB, fC int32
	var fD, fE, fF, J, fG, fH, fI, cM int32
	var fJ, fK, fL, fM, fN, fO, bf int64
	_ = e6
	v = 0
	cN = m.G1
	if cN == 2 {
		goto n
	}
	b = l0
	bg = v
	bh = v
	X = v
	p = v
	q = v
o:
	cY = m.G1
	if cY == 2 {
		goto p
	}
	f = v
q:
	c5 = m.G1
	if c5 == 0 {
		goto r
	}
	x = bg
	r = bh
s:
	c6 = m.G1
	if c6 == 0 {
		goto t
	}
	Y = x
	u = X
u:
	c7 = m.G1
	if Y != 0 {
		goto v
	}
	bj = 1
w:
	if bj != 0 {
		goto x
	}
	K = r
y:
	dc = m.G1
	if dc != 0 {
		goto z
	}
	Z = K & 32768
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	ax = Z
	aa = K
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	d = aa
E:
	dY = m.G1
	if dY == 0 {
		goto F
	}
	aC = ax
G:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	aQ = aC
	aR = d
	aS = u
	aT = p
	aU = q
K:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	ej = m.G1
	if ej == 0 {
		goto N
	}
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
O:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	e = aV
Q:
	e2 = m.G1
	if e2 == 0 {
		goto R
	}
	g = aW
	G = aX
	H = aY
	I = aZ
S:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	fd = m.G1
	if fd == 0 {
		goto Z
	}
	a4 = e
	a5 = g
	a6 = G
	a7 = H
	a8 = I
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	ap = b
ac:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	W = ap
	aq = a4
	ar = a5
	as = a6
	at = a7
	au = a8
e:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	cF = W
	a9 = aq
	ba = ar
	bb = as
	bc = at
	bd = au
aj:
	fq = m.G1
	if fq == 0 {
		goto ak
	}
	av = cF
al:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	fu = m.G1
	if fu == 0 {
		goto ao
	}
	cG = av
	cH = a9
	cI = ba
	cJ = bb
	cK = bc
	cL = bd
ap:
	fv = m.G1
	if fv == 0 {
		goto aq
	}
	be = cG
ar:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto as
	}
at:
	fz = m.G1
	if fz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = cS
	bg = cX
	bh = cT
	X = cU
	p = cV
	q = cW
	goto o
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = o
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 24
	m.StepsLeft = c
	return 0
p:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto q
r:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	x = base.B2i32(33554432 <= uint32(bi))
	r = bi
	goto s
t:
	if x != 0 {
		a4 = x
		a5 = r
		a6 = X
		a7 = p
		a8 = q
		goto aa
	}
	if b == 0 {
		W = b
		aq = x
		ar = r
		as = X
		at = p
		au = q
		goto e
	}
	aw = b & 3
	if aw|r&2048 != 0 {
		W = b
		aq = x
		ar = r
		as = aw
		at = p
		au = q
		goto e
	}
	Y = base.B2i32(r&16415 != 16389)
	u = aw
	goto u
v:
	bj = c7
	goto w
x:
	c8 = m.G1
	bk = 0
	if base.B2i32(c8 == bk)|base.B2i32(f == bk) != 0 {
		goto av
	}
aw:
	da = m.G1
	if da != 0 {
		goto ax
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = db
ay:
	K = bl
	goto y
av:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = b
		i = Y
		j = r
		k = u
		l = p
		n = q
		o = 0
		goto a
	}
	goto aw
ax:
	bl = r
	goto ay
z:
	Z = Y
	goto A
B:
	if Z != 0 {
		aV = Z
		aW = K
		aX = u
		aY = p
		aZ = q
		goto O
	}
	L = int32(uint32(K)>>16) & 15
	de = base.B2i32(4 < uint32(L))
	if 4 < uint32(L) {
		bn = de
		goto f
	}
	df = base.B2i32(uint32(L) <= 2)
	if uint32(L) <= 2 {
		bn = df
		goto f
	}
	bm = L << 3
	bo = bm
	bp = bm + 20
az:
	ax = bo
	aa = bp
	goto C
f:
	bo = bn
	bp = 40
	goto az
D:
	N = 0
	dh = m.G1
	if dh == 2 {
		goto aA
	}
	z = N
	ab = 8
	ac = aa
	bq = N
	br = N
	bs = N
aB:
	ds = m.G1
	if ds == 2 {
		goto aC
	}
	ay = N
aD:
	dz = m.G1
	if dz == 0 {
		goto aE
	}
	ae = bq
	O = br
	az = bs
aF:
	dE = m.G1
	bv = 0
	if base.B2i32(dE == bv)|base.B2i32(ay == bv) != 0 {
		goto aG
	}
	s = ac
aH:
	dH = m.G1
	dI = m.G1
	if dI != 0 {
		goto aI
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if s&3 != 0 {
		aA = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A&31 != 26 {
		aA = A
		goto b
	}
	if A&127002 == 53274 {
		aA = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A & -131078
	bz = A
	bA = bx
	bB = O
aJ:
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bC = bz
	bD = bA
	bE = bB
	bF = base.B2i32(dK&64 == 0)
aK:
	if bF != 0 {
		goto aL
	}
	bG = 1
aM:
	if bG != 0 {
		goto aN
	}
aO:
	dN = m.G1
	if dN == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bO = 1
	dX = m.G1
	if dX == bO {
		h = b
		i = ax
		j = aa
		k = u
		l = p
		n = q
		o = bO
		goto a
	}
	d = bN
	goto E
aA:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	do = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = dm
	ab = dr
	ac = dn
	bq = do
	br = dp
	bs = dq
	goto aB
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bM
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = az
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	bN = 0
	goto g
aC:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ay = dy
	goto aD
aE:
	dA = m.G0
	ad = dA - 16
	m.G0 = ad
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bt
	bu = 12
	dB = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+bu)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+328)))
	ae = ad
	O = dD
	az = ad + bu
	goto aF
aG:
	bw = 1
	m.StepsLeft = c - 1
	dF = Fn2812(m, O, z, ab, bw, ac, az)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bw {
		bI = z
		bJ = ab
		bK = ac
		bL = O
		bM = 0
		goto h
	}
	s = dF
	goto aH
aI:
	bC = z
	bD = ab
	bE = O
	bF = z
	goto aK
b:
	af = int32(uint32(bx-12) >> 2)
	aB = 127
	dJ = base.B2i32(uint32(af) < uint32(aB))
	if uint32(af) < uint32(aB) {
		goto aQ
	}
	by = aB
aR:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = by<<19 | 1610612736
	bz = aA
	bA = af
	bB = dJ
	goto aJ
aQ:
	by = af
	goto aR
aL:
	bG = dH
	goto aM
aN:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ay == 1) != 0 {
		goto aS
	}
aT:
	goto aO
aS:
	m.StepsLeft = c - 1
	Fn2813(m, s)
	a = m.M
	c = m.StepsLeft
	bH = 1
	dM = m.G1
	if dM == bH {
		bI = bC
		bJ = bD
		bK = s
		bL = bE
		bM = bH
		goto h
	}
	goto aT
aP:
	m.G0 = ae + 16
	bN = s
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bP = 0
	bQ = base.B2i32(dZ&1 == bP)
	if bQ == bP {
		goto aU
	}
	bS = bQ
aV:
	aC = bS
	goto G
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = d0 | 16777216
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	bS = bR
	goto aV
H:
	m.StepsLeft = c - 1
	Fn3086(m, b, 1933, d)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		h = b
		i = aC
		j = d
		k = u
		l = p
		n = q
		o = 2
		goto a
	}
	goto I
J:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(P) {
		cF = b
		a9 = P
		ba = d
		bb = u
		bc = p
		bd = q
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P & 16842751
	bT = b + 16
	if P&31 != 26 {
		goto i
	}
	if P&61466 == 53274 {
		goto i
	}
	aD = 12
j:
	bW = aD - 16
	if bW != 0 {
		goto aW
	}
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = 15
	Q = int32(uint32(bX)>>20) & bY
	if Q != int32(uint32(bX)>>16)&bY {
		goto aY
	}
	aN = d + 16
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ed
	ee = base.B2i32(Q == 0)
	if Q == 0 {
		aO = aN
		aP = ee
		goto k
	}
	ai = Q << 3
	if ai == 0 {
		aO = aN
		aP = ai
		goto k
	}
	cM = 20
	b7 = d + cM
	base.MemoryCopy(m, b+cM, b7, ai)
	aO = b7
	aP = ai
k:
	ef = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = ef & -15728641
	b9 = b8 | Q<<20
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = eg & 983040
	cb = ca | b9&-983041
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	aQ = cb
	aR = ca
	aS = b8
	aT = aO
	aU = aP
	goto K
i:
	bU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bV = 66584576
	if bU&bV == bV {
		d4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
		d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4+16))))
		aD = d5
		goto j
	}
	aD = int32(uint32(bU)>>17)&508 + 12
	goto j
aW:
	base.MemoryFill(m, bT, int32(0), bW)
	goto aX
aY:
	R = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(uint32(bZ) >> 20)
	b0 = aE & 15
	if b0 == R {
		goto c
	}
	b1 = 16
	ag = d + b1
	aF = b + 20
	aG = b + b1
	if b0 != 1 {
		goto aZ
	}
	aL = R
	aM = R
a0:
	b3 = aM + ag
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if ea == 0 {
		goto c
	}
	b4 = 3
	fL = *(*int64)(unsafe.Add(a, uint32(d+20+aM<<(uint(b4)%32))))
	*(*int64)(unsafe.Add(a, uint32(aF+aL<<(uint(b4)%32)))) = fL
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(aL+aG))) = uint8(eb)
c:
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = 16
	b6 = int32(uint32(bZ)>>(uint(b5)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b))) = ec&-16711681 | b6<<20 | b6<<(uint(b5)%32)
	m.StepsLeft = c
	return b
aZ:
	S = R
	ah = 0
	aH = R
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = aH + ag
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if d6 != 0 {
		goto a2
	}
	T = S
a3:
	b2 = aI + 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if d8 != 0 {
		goto a4
	}
	aJ = T
a5:
	aK = aH + 2
	if aE&14 != aK {
		S = aJ
		ah = ah + 16
		aH = aK
		goto a1
	}
	if aE&1 == 0 {
		goto c
	}
	aL = aJ
	aM = aK
	goto a0
a2:
	fJ = *(*int64)(unsafe.Add(a, uint32(ah+ag+4)))
	*(*int64)(unsafe.Add(a, uint32(aF+S<<3))) = fJ
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(d7)
	T = S + 1
	goto a3
a4:
	fK = *(*int64)(unsafe.Add(a, uint32(ah+ag+12)))
	*(*int64)(unsafe.Add(a, uint32(aF+T<<3))) = fK
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(T+aG))) = uint8(d9)
	aJ = T + 1
	goto a5
L:
	m.StepsLeft = c - 1
	Fn2896(m, b)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		h = b
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = c
	return b
P:
	U = 0
	el = m.G1
	if el == 2 {
		goto a6
	}
	D = U
	aj = 8
	ak = 40
	cc = U
	cd = U
	ce = U
a7:
	ew = m.G1
	if ew == 2 {
		goto a8
	}
	a0 = U
a9:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	am = cc
	V = cd
	a1 = ce
bb:
	eI = m.G1
	ch = 0
	if base.B2i32(eI == ch)|base.B2i32(a0 == ch) != 0 {
		goto bc
	}
	t = ak
bd:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if t&3 != 0 {
		a2 = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if E&31 != 26 {
		a2 = E
		goto d
	}
	if E&127002 == 53274 {
		a2 = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E & -131078
	cl = E
	cm = cj
	cn = V
bf:
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	co = cl
	cp = cm
	cq = cn
	cr = base.B2i32(eO&64 == 0)
bg:
	if cr != 0 {
		goto bh
	}
	cs = 1
bi:
	if cs != 0 {
		goto bj
	}
bk:
	eR = m.G1
	if eR == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e1 = m.G1
	if e1 == 1 {
		h = b
		i = aV
		j = aW
		k = aX
		l = aY
		n = aZ
		o = 4
		goto a
	}
	e = cz
	goto Q
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 24
	ep = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(C)))
	er = *(*int32)(unsafe.Add(a, uint32(C)+8))
	es = *(*int32)(unsafe.Add(a, uint32(C)+12))
	et = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = eq
	aj = ev
	ak = er
	cc = es
	cd = et
	ce = eu
	goto a7
m:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cy
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = a1
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 24
	cz = 0
	goto l
a8:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	a0 = eC
	goto a9
ba:
	eE = m.G0
	al = eE - 16
	m.G0 = al
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cf
	cg = 12
	eF = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+cg)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+328)))
	am = al
	V = eH
	a1 = al + cg
	goto bb
bc:
	ci = 1
	m.StepsLeft = c - 1
	eJ = Fn2812(m, V, D, aj, ci, ak, a1)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == ci {
		cu = D
		cv = aj
		cw = ak
		cx = V
		cy = 0
		goto m
	}
	t = eJ
	goto bd
be:
	co = D
	cp = aj
	cq = V
	cr = D
	goto bg
d:
	an = int32(uint32(cj-12) >> 2)
	a3 = 127
	eN = base.B2i32(uint32(an) < uint32(a3))
	if uint32(an) < uint32(a3) {
		goto bm
	}
	ck = a3
bn:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ck<<19 | 1610612736
	cl = a2
	cm = an
	cn = eN
	goto bf
bm:
	ck = an
	goto bn
bh:
	cs = eL
	goto bi
bj:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(a0 == 1) != 0 {
		goto bo
	}
bp:
	goto bk
bo:
	m.StepsLeft = c - 1
	Fn2813(m, t)
	a = m.M
	c = m.StepsLeft
	ct = 1
	eQ = m.G1
	if eQ == ct {
		cu = co
		cv = cp
		cw = t
		cx = cq
		cy = ct
		goto m
	}
	goto bp
bl:
	m.G0 = am + 16
	cz = t
	goto l
R:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = b + 24
	e3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if e3 == 17891568 {
		goto bq
	}
	cD = cA
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if cD&16777216 != 0 {
		goto bs
	}
	cE = 17891680
bt:
	g = e + 16
	G = cE
	H = cB
	I = e4
	goto S
bq:
	cC = cA | 16777216
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	cD = cC
	goto br
bs:
	cE = 17891568
	goto bt
T:
	m.StepsLeft = c - 1
	e6 = Fn5804(m, g, G, I)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = b
		i = e
		j = g
		k = G
		l = H
		n = I
		o = 5
		goto a
	}
	goto U
V:
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fa | 32768
	goto W
X:
	m.StepsLeft = c - 1
	Fn3086(m, b, 1933, e)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		h = b
		i = e
		j = g
		k = G
		l = H
		n = I
		o = 6
		goto a
	}
	goto Y
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(fe) {
		cG = b
		cH = e
		cI = g
		cJ = G
		cK = H
		cL = I
		goto ap
	}
	ao = b + 16
	ff = *(*int32)(unsafe.Add(a, uint32(b+36)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if !(5 <= uint32(fg)) {
	}
	m.StepsLeft = c - 1
	Fn2967(m, ff)
	a = m.M
	c = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh | 32768
	fM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = fO
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf
	m.StepsLeft = c
	return b
ab:
	fj = *(*int32)(unsafe.Add(a, _consts[22]))
	ap = fj
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2345(m, ap, 16828799, 0)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = ap
		i = a4
		j = a5
		k = a6
		l = a7
		n = a8
		o = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = c - 1
	Fn2455(m, W)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = W
		i = aq
		j = ar
		k = as
		l = at
		n = au
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fr = *(*int32)(unsafe.Add(a, _consts[22]))
	av = fr
	goto al
am:
	m.StepsLeft = c - 1
	Fn2345(m, av, 16828799, 0)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = av
		i = a9
		j = ba
		k = bb
		l = bc
		n = bd
		o = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fw = *(*int32)(unsafe.Add(a, _consts[22]))
	be = fw
	goto ar
as:
	m.StepsLeft = c - 1
	Fn2345(m, be, 16828799, 0)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		h = be
		i = cH
		j = cI
		k = cJ
		l = cK
		n = cL
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3404(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, l)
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
	Fn3368(m, c)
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
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	E = cM
	goto a3
a4:
	if E != 0 {
		G = E
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[37]))
	if !(0 <= aj) {
		al = aj
		F = 0
		goto a5
	}
	aY = aj & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[17]))
	if aY < cO {
		goto bc
	}
	ak = 0
bd:
	*(*int32)(unsafe.Add(a, _consts[36])) = ak
	an = ak
	goto e
bc:
	cP = *(*int32)(unsafe.Add(a, uint32(aY<<4)+uint32(_consts[18])))
	ak = cP
	goto bd
a6:
	m.StepsLeft = b - 1
	cR = Fn1965(m)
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
	cU = *(*int32)(unsafe.Add(a, _consts[17]))
	if cU <= a0 {
		G = 0
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[18])))
	a1 = cV
	goto a9
ba:
	an = G
	goto e
N:
	m.StepsLeft = b - 1
	c8 = Fn4289(m, p, H)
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
	dt = Fn4279(m, K, a9)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[36]))
	L = d0
	goto bt
bu:
	if L != 0 {
		O = L
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	if !(0 <= aq) {
		as = aq
		N = 0
		goto bv
	}
	bi = aq & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[17]))
	if bi < d2 {
		goto bC
	}
	ar = 0
bD:
	*(*int32)(unsafe.Add(a, _consts[36])) = ar
	au = ar
	goto g
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[18])))
	ar = d3
	goto bD
bw:
	m.StepsLeft = b - 1
	d5 = Fn1965(m)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d8 <= bk {
		O = 0
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[18])))
	bl = d9
	goto bz
bA:
	au = O
	goto g
ad:
	m.StepsLeft = b - 1
	em = Fn4289(m, q, P)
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
	eJ = Fn4447(m, o, 5, 16845851, 3377)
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
	Fn3398(m, c, j)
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
	Fn3403(m, X, W, c)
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
	Fn2455(m, t)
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
	fm = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = fm
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16834645, 0)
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
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bX
	aJ = bX
	aK = aI
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn6440(m, aJ)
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
	fV = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = fV
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 17892304, 0)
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
	f0 = *(*int32)(unsafe.Add(a, _consts[35]))
	aL = f0
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16880509, 0)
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
func Fn3516(m *base.Module, l0 int32) int32 {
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
	var av, dK, bT, dL, bU, dM, bV, dN, bW, a0, dO, bX, bY, dP, dQ, dR int32
	var dS, dT, dU, G, dV, dW, dX, bZ, dY, a1, dZ, l, a2, c, d0, a3 int32
	var b0, aw, o, d1, a4, ax, V, a5, d2, b1, d3, d4, d5, a6, W, b2 int32
	var b3, d6, b4, d7, H, X, I, d8, b5, d9, ea, eb, ec, ed, a7, ee int32
	var ef, eg, ay, a8, az, eh, ei, ej, ek, el, em, en, a9, eo, b6, ep int32
	var eq, er, b7, es, et, b8, eu, ev, ew, ex, ey, ez, ba, eA, eB, eC int32
	var b9, eD, aA, eE, eF, eG, eH, J, bb, x, y, eI, ca, cb, Y, eJ int32
	var eK, eL, Z, eM, aB, eN, eO, cc, bc, cd, eP, eQ, aC, aD, eR, aa int32
	var eS, eT, eU, eV, eW, K, eX, eY, eZ, e0, e1, e2, aE, aF, aG, ce int32
	var bd, cf, e3, e4, e5, e6, e7, e8, e9, be, fa, fb, cg, ch, aH, fc int32
	var ci, fd, fe, ab, ff, fg, cj, ck, fh, fi, cl, fj, aI, fk, fl, fm int32
	var fn, cm, fo, fp, cn, co, fq, fr, fs, ft, fu, fv, L, fw, fx, fy int32
	var fz, fA, q, r, s, t, u, fB, N, ac, ad, ae, af, fC, fD, fE int32
	var cp, bf, bg, bh, bi, fF, fG, aJ, fH, fI, fJ, cq, bj, bk, bl, aK int32
	var fK, fL, aL, fM, fN, fO, fP, fQ, fR, bm, fS, fT, fU, aM, bn, bo int32
	var fV, fW, fX, fY, fZ, f0, f1, bp, f2, cr, f3, f4, bq, f5, cs, f6 int32
	var f7, ct, cu, f8, f9, ga, gb, gc, gd, br, ge, gf, gg, gh, gi, cv int32
	var bs, bt, bu, bv, gj, gk, aN, gl, gm, gn, aO, aP, ag, aQ, aR, gp int32
	var gq, gr, cw, bw, bx, by, bz, gs, gt, aS, gu, gv, gw, cx, cy, cz int32
	var cA, cB, gx, gy, bA, gz, gA, gB, f, g, h, i, j, k, gC, gD int32
	var gE, gF, gG, gH, O, gI, gJ, gK int32
	_ = er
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
	dZ = m.G1
	if dZ == 0 {
		goto S
	}
	l = S
	a2 = a1
	c = B
T:
	d0 = m.G1
	if d0 == 0 {
		goto U
	}
	aw = a2
	o = p
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	V = aw
	a5 = n
X:
	d2 = m.G1
	if V != 0 {
		goto Y
	}
	b1 = 1
Z:
	if b1 != 0 {
		goto aa
	}
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	H = V
	X = o
	I = a5
ad:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	aA = l
af:
	eE = m.G1
	if eE == 0 {
		goto ag
	}
ah:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	eH = m.G1
	if eH == 0 {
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
	eI = m.G1
	if eI == 0 {
		goto ak
	}
	Y = bb
al:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	Z = J
an:
	eM = m.G1
	if eM == 0 {
		goto ao
	}
	aC = Z
	aD = Y
ap:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	fA = m.G1
	if fA == 0 {
		goto as
	}
at:
	q = aC
	r = aD
	s = x
	t = c
	u = y
b:
	fB = m.G1
	if fB == 0 {
		goto au
	}
	N = q
	ac = r
	ad = s
	ae = t
	af = u
c:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	fE = m.G1
	if fE == 0 {
		goto ax
	}
	cp = N
	bf = ac
	bg = ad
	bh = ae
	bi = af
ay:
	fF = m.G1
	if fF == 0 {
		goto az
	}
	aJ = cp
aA:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	fJ = m.G1
	if fJ == 0 {
		goto aD
	}
	cq = aJ
	bj = bf
	bk = bg
	bl = bh
	aK = bi
aE:
	fK = m.G1
	if fK == 0 {
		goto aF
	}
	aL = cq
aG:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	gi = m.G1
	if gi == 0 {
		goto aJ
	}
	cv = aL
	bs = bj
	bt = bk
	bu = bl
	bv = aK
aK:
	gj = m.G1
	if gj == 0 {
		goto aL
	}
	aN = cv
aM:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
aO:
	gn = m.G1
	if gn == 0 {
		goto aP
	}
	aO = aN
	aP = bs
	ag = bt
	aQ = bu
	aR = bv
f:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gr = m.G1
	if gr == 0 {
		goto aS
	}
	cw = aO
	bw = aP
	bx = ag
	by = aQ
	bz = aR
aT:
	gs = m.G1
	if gs == 0 {
		goto aU
	}
	aS = cw
aV:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
aX:
	gw = m.G1
	if gw == 0 {
		goto aY
	}
	cx = aS
	cy = bw
	cz = bx
	cA = by
	cB = bz
aZ:
	gx = m.G1
	if gx == 0 {
		goto a0
	}
	bA = cx
a1:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	gB = m.G1
	if gB == 0 {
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
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = k
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 24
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
	Fn5918(m, d)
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
	c4 = Fn8043(m, p, A)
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
	da = Fn3409(m, d)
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
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dY = m.G1
	if dY == 1 {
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
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bY
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aY
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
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
	dD = Fn4887(m, aq, as)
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
	dI = Fn2373(m, U, 17997804)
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
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bV
	dN = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	*(*int32)(unsafe.Add(a, uint32(dN+144))) = U
	bW = bT
	goto bk
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	goto bn
bo:
	dM = *(*int32)(unsafe.Add(a, uint32(av+8)))
	*(*int32)(unsafe.Add(a, _consts[38])) = dM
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
	b1 = d2
	goto Z
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 4) != 0 {
		goto bp
	}
bq:
	goto ab
bp:
	m.StepsLeft = b - 1
	Fn5918(m, o)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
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
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(W+b2))) = d6
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = b4
	*(*int32)(unsafe.Add(a, uint32(l+12))) = W
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	d7 = *(*int32)(unsafe.Add(a, _consts[39]))
	H = d7
	X = W
	I = a6
	goto ad
ae:
	b5 = 2
	d9 = m.G1
	if d9 == b5 {
		goto br
	}
	ay = l
	a8 = H
	az = b5
bs:
	eh = m.G1
	if eh == 2 {
		goto bt
	}
	a9 = 0
bu:
	eo = m.G1
	b6 = 0
	if base.B2i32(eo == b6)|base.B2i32(a9 == b6) != 0 {
		goto bv
	}
bw:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(a9 == 1) != 0 {
		goto bx
	}
by:
	et = m.G1
	if et == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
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
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(a7)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ay = ee
	a8 = ef
	az = eg
	goto bs
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b8
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = az
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	b9 = 0
	goto j
bt:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	a9 = en
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6851(m, ay)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		b8 = 0
		goto k
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	er = Fn6854(m, ay, a8, az)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	es = m.G1
	if es == b7 {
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
	Fn3407(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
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
	eK = Fn3409(m, J)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = J
		g = Y
		h = x
		i = c
		j = y
		k = 7
		goto a
	}
	Z = eK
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
	eN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eN == 0 {
		q = aB
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	eO = m.G0
	cc = 16
	bc = eO - cc
	m.G0 = bc
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cd
	eP = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	*(*int32)(unsafe.Add(a, uint32(eP+144))) = 2
	m.G0 = bc + cc
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = aB
	aD = eQ
	goto ap
aq:
	aa = 0
	eS = m.G1
	if eS == 2 {
		goto bA
	}
	aE = aD
	aF = A
	aG = aa
	ce = aa
	bd = aa
	cf = aa
bB:
	e3 = m.G1
	if e3 == 2 {
		goto bC
	}
	be = aa
bD:
	fa = m.G1
	if fa == 0 {
		goto bE
	}
	ch = ce
	aH = cf
bF:
	fc = m.G1
	ci = 0
	if base.B2i32(fc == ci)|base.B2i32(be == ci) != 0 {
		goto bG
	}
	ab = aG
bH:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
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
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(be == 1) != 0 {
		goto bM
	}
	aI = bd
bN:
	fk = m.G1
	if fk == 0 {
		goto bO
	}
d:
	fp = m.G1
	if fp == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fz = m.G1
	if fz == 1 {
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
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aE = eX
	aF = e2
	aG = eY
	ce = eZ
	bd = e1
	cf = e0
	goto bB
m:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = co
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bd
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	goto l
bC:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	be = e9
	goto bD
bE:
	fb = m.G0
	cg = fb - 16
	m.G0 = cg
	ch = 0
	aH = cg
	goto bF
bG:
	m.StepsLeft = b - 1
	fd = Fn4887(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cn = aG
		co = 0
		goto m
	}
	ab = fd
	goto bH
bI:
	cj = aE
	goto bJ
bK:
	ck = ff
	goto bL
bM:
	m.StepsLeft = b - 1
	fi = Fn2373(m, ab, 17997804)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fj = m.G1
	if fj == cl {
		cn = ab
		co = cl
		goto m
	}
	aI = fi
	goto bN
bO:
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aF != 0 {
		goto bQ
	}
bR:
	if fl == -1 {
		goto bS
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cm
	fo = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	*(*int32)(unsafe.Add(a, uint32(fo+144))) = ab
	goto d
bQ:
	fm = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	goto bR
bS:
	fn = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	*(*int32)(unsafe.Add(a, _consts[38])) = fn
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
	Fn2455(m, N)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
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
	fG = *(*int32)(unsafe.Add(a, _consts[35]))
	aJ = fG
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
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
	fL = *(*int32)(unsafe.Add(a, _consts[38]))
	aL = fL
	goto aG
aH:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	aM = 16793579
	bn = aL
	bo = aK
bU:
	fV = m.G1
	if fV == 2 {
		goto bV
	}
	bp = 0
bW:
	f2 = m.G1
	cr = 0
	if base.B2i32(f2 == cr)|base.B2i32(bp == cr) != 0 {
		goto bX
	}
	bq = aM
bY:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(bp == 1) != 0 {
		goto bZ
	}
b0:
	f7 = m.G1
	if f7 == 0 {
		goto b1
	}
b2:
	gh = m.G1
	if gh == 1 {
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
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bm)))
	fT = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aM = fS
	bn = fT
	bo = fU
	goto bU
n:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cu
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ct
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bo
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	goto b2
bV:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	bp = f1
	goto bW
bX:
	m.StepsLeft = b - 1
	f3 = Fn2451(m, aM, bn, bo)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		ct = aM
		cu = 0
		goto n
	}
	bq = f3
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2474(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f6 = m.G1
	if f6 == cs {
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
	gk = *(*int32)(unsafe.Add(a, _consts[35]))
	aN = gk
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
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
	Fn2455(m, ag)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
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
	gt = *(*int32)(unsafe.Add(a, _consts[35]))
	aS = gt
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, aS, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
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
	gy = *(*int32)(unsafe.Add(a, _consts[35]))
	bA = gy
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2345(m, bA, 16847221, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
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
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dc, dd, de, df, dg, z, dh, di, dj, dk, dl, dm, dn, A, F int32
	var c, bT, bU, aR, bV, do, dp, dq, dr, ds, dt, du, f, dv, dw, bW int32
	var ag, ah, t, dx, dy, aS, L, bX, bY, N, ai, d, aT, O, dz, dA int32
	var bZ, dB, dC, b0, g, dD, aU, dE, aV, aj, b1, aW, P, aX, dF, b2 int32
	var dG, dH, dI, dJ, dK, dL, dM, w, dN, dO, dP, dQ, dR, dS, dT, b3 int32
	var dU, b4, dV, dW, dX, b5, dY, dZ, b6, b7, d0, d1, d2, d3, d4, d5 int32
	var b8, d6, d7, d8, d9, ea, b9, ca, eb, h, ec, ed, Q, cb, ee, ef int32
	var eg, aY, eh, cc, ei, ak, ej, ek, cd, x, aZ, a0, el, em, en, ce int32
	var y, a1, eo, R, ep, eq, er, es, cf, et, eu, cg, al, ch, ci, cj int32
	var am, an, S, ev, ao, ew, ex, ey, ez, eA, ap, eB, eC, eD, eE, B int32
	var ck, cl, cm, eF, eG, eH, eI, eJ, eK, eL, aq, eM, a2, ar, T, a3 int32
	var eN, cn, co, a4, as, eO, cp, a5, eP, cq, eQ, eR, a6, eS, eT, cr int32
	var eU, cs, ct, cu, at, eV, eW, U, eX, eY, cv, eZ, a7, e0, a8, e1 int32
	var e2, a9, ba, bb, bc, e3, e4, e5, e6, e7, e8, au, e9, fa, fb, fc int32
	var fd, cw, fe, ff, bd, cx, fg, cy, cz, e, C, i, s, fh, be, V int32
	var fi, cA, fj, fk, fl, G, av, bf, D, aw, fm, cB, fn, W, fo, fp int32
	var fq, bg, fr, cC, bh, fs, ax, ft, bi, fu, fv, fw, fx, fy, ay, fz int32
	var fA, fB, fC, j, bj, bk, cD, fD, fE, fF, fG, fH, fI, fJ, X, fK int32
	var Y, fL, fM, az, aA, cE, cF, fN, cG, fO, fP, fQ, cH, H, fR, fS int32
	var fT, cI, fU, bl, fV, I, Z, fW, fX, fY, cJ, cK, fZ, f0, bm, f1 int32
	var f2, f3, aB, aC, aD, f4, f5, f6, f7, f8, f9, aE, ga, gb, gc, cL int32
	var gd, cM, bn, aF, ge, gf, gg, gh, gi, gj, bo, gk, gl, gm, u, v int32
	var bp, gn, gp, gq, gr, gs, gt, gu, aG, cN, gv, cO, gw, gx, cP, bq int32
	var cQ, gy, cR, gz, br, cS, cT, gA, aH, cU, cV, bs, bt, gB, cW, gC int32
	var gD, bu, gE, cX, cY, aI, gF, gG, gH, aJ, aK, gI, cZ, gJ, gK, c0 int32
	var c1, c2, gL, gM, bv, gN, gO, gP, bw, bx, by, bz, gQ, gR, gS, gT int32
	var gU, gV, bA, gW, gX, gY, bB, gZ, bC, g0, aa, aL, aM, aN, aO, aP int32
	var g1, c3, g2, g3, ab, ac, J, ad, ae, af, g4, g5, g6, c4, bD, bE int32
	var bF, bG, bH, g7, g8, aQ, g9, ha, hb, bI, bJ, bK, bL, bM, bN, hc int32
	var bO, hd, he, hf, hg, hh, c5, hi, hj, c6, c7, hk, hl, hm, hn, ho int32
	var hp, hq, c8, hr, hs, bP, c9, bQ, bR, ht, da, hu, hv, hw, hx, hy int32
	var hz, hA, hB, db, hC, hD, hE, hF, hG, hH, bS, hI, hJ, hK, k, l int32
	var n, o, p, q, r, hL, hM, hN, hO, hP, hQ, E, hR, hS, hT int32
	_ = eq
	K = 0
	dc = m.G1
	if dc == 2 {
		goto r
	}
	A = l0
	F = l1
	c = l2
	bT = K
	bU = K
	aR = K
	bV = K
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	f = K
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	ag = bT
	ah = bU
	t = bV
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	N = A
	ai = F
	d = ag
	aT = ah
	O = aR
y:
	dz = m.G1
	if dz|ai == 0 {
		g = N >> 1
		goto z
	}
	dA = m.G1
	bZ = 0
	if base.B2i32(dA == bZ)|base.B2i32(f == bZ) != 0 {
		goto A
	}
	b0 = ai
B:
	g = b0
z:
	dD = m.G1
	if dD != 0 {
		goto C
	}
	aU = d & -3
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	aW = aU
	P = aT
	aX = O
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	h = aW
H:
	ec = m.G1
	ed = m.G1
	if ed != 0 {
		goto I
	}
	Q = base.B2i32(h != 2)
J:
	if Q != 0 {
		goto K
	}
	cb = 1
L:
	if cb != 0 {
		goto M
	}
	cc = P
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	x = d
	aZ = cc
	a0 = Q
P:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	y = aZ
	a1 = a0
T:
	eo = m.G1
	if eo == 0 {
		goto U
	}
	R = a1
V:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
X:
	es = m.G1
	if es == 0 {
		goto Y
	}
	ci = x
	cj = y
Z:
	am = ci
	an = cj
	S = R
k:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
ab:
	fd = m.G1
	if fd == 0 {
		goto ac
	}
	cy = am
	cz = an
ad:
	e = h
	C = cy
	i = cz
	s = S
b:
	fh = m.G1
	if fh == 0 {
		goto ae
	}
	V = C
af:
	fi = m.G1
	if V != 0 {
		goto ag
	}
	cA = 1
ah:
	if cA != 0 {
		goto ai
	}
aj:
	fl = m.G1
	if fl == 0 {
		goto ak
	}
	bf = g
	D = c
	aw = V
al:
	fm = m.G1
	if fm == 0 {
		goto am
	}
	W = bf
an:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	bg = aw
ap:
	fr = m.G1
	if fr == 0 {
		bn = W
		aF = bg
		goto aq
	}
	cC = W
	bh = bg
ar:
	fs = m.G1
	if fs != 0 {
		goto as
	}
	ax = t + 20
at:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
	cM = bh
av:
	bn = ax
	aF = cM
aq:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	bC = e
ax:
	g0 = m.G1
	if g0 == 0 {
		goto ay
	}
	aa = bC
	aL = bn
	aM = D
	aN = aF
	aO = i
	aP = s
l:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	g3 = m.G1
	if g3 == 0 {
		goto aB
	}
	ab = aa
	ac = aL
	J = aM
	ad = aN
	ae = aO
	af = aP
d:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	g6 = m.G1
	if g6 == 0 {
		goto aE
	}
	c4 = ab
	bD = ac
	bE = J
	bF = ad
	bG = ae
	bH = af
aF:
	g7 = m.G1
	if g7 == 0 {
		goto aG
	}
	aQ = c4
aH:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	hb = m.G1
	if hb == 0 {
		goto aK
	}
	bI = aQ
	bJ = bD
	bK = bE
	bL = bF
	bM = bG
	bN = bH
aL:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
aN:
	hG = m.G1
	if hG == 0 {
		goto aO
	}
	bS = bI
aP:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 14) != 0 {
		goto aQ
	}
aR:
	hK = m.G1
	if hK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 28
	dg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	di = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = dh
	F = dn
	c = di
	bT = dj
	bU = dk
	aR = dl
	bV = dm
	goto s
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = r
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto u
v:
	dw = m.G0
	bW = dw - 32
	m.G0 = bW
	ag = base.B2i32(A <= 0)
	ah = 1
	t = bW
	goto w
x:
	if ag != 0 {
		aa = A
		aL = F
		aM = c
		aN = ag
		aO = ah
		aP = aR
		goto l
	}
	if A != 1 {
		goto aT
	}
	aS = 2
	L = ah
aU:
	bX = base.B2i32(L == 0)
	if L == 0 {
		aa = A
		aL = F
		aM = c
		aN = aS
		aO = L
		aP = bX
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	N = bY
	ai = base.B2i32(bY&1 == 0)
	d = aS
	aT = L
	O = bX
	goto y
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aS = dy
	L = base.B2i32(A == 2)
	goto aU
A:
	m.StepsLeft = b - 1
	dB = Fn4254(m, N)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = N
		l = ai
		n = c
		o = d
		p = aT
		q = O
		r = 0
		goto a
	}
	b0 = dB
	goto B
C:
	aU = N
	goto D
E:
	if aU == 0 {
		goto aV
	}
	aV = 1
	if d&aV != 0 {
		goto aW
	}
	aj = 6
	b1 = base.B2i32(d == aj)
	if d == aj {
		e = aj
		C = d
		i = aV
		s = b1
		goto b
	}
	aW = aj
	P = aV
	aX = b1
	goto F
aV:
	e = d
	C = d
	i = 0
	s = O
	goto b
aW:
	e = d
	C = d
	i = d >> 1
	s = O
	goto b
G:
	b2 = 0
	dG = m.G1
	if dG == 2 {
		goto aX
	}
	w = d
aY:
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	b3 = b2
a0:
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	b4 = base.B2i32(w == 0)
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
a4:
	dX = m.G1
	b5 = 0
	if base.B2i32(dX == b5)|base.B2i32(b3 == b5) != 0 {
		goto a5
	}
	b6 = w
a6:
	b7 = b6
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ca = 1
	eb = m.G1
	if eb == ca {
		k = aW
		l = g
		n = c
		o = d
		p = P
		q = aX
		r = ca
		goto a
	}
	h = b9
	goto H
aX:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	w = dM
	goto aY
a9:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + b8
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = w
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + b8
	b9 = 0
	goto m
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = dT
	goto a0
a1:
	b4 = b2
	goto a2
a3:
	if b4 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if dW&31 == 5 {
		b7 = w
		goto a7
	}
n:
	goto a4
a5:
	m.StepsLeft = b - 1
	dY = Fn4449(m, w, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a9
	}
	b6 = dY
	goto a6
a8:
	b9 = b7
	goto m
I:
	Q = aX
	goto J
K:
	cb = ec
	goto L
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 2) != 0 {
		goto ba
	}
	aY = P
bb:
	eh = m.G1
	if eh == 0 {
		goto bc
	}
	cc = aY
	goto N
ba:
	m.StepsLeft = b - 1
	ef = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = h
		l = g
		n = c
		o = d
		p = P
		q = Q
		r = 2
		goto a
	}
	aY = ef
	goto bb
bc:
	e = d
	C = d
	i = aY
	s = Q
	goto b
O:
	ak = g - 1
	ej = base.B2i32(3 < uint32(ak))
	if 3 < uint32(ak) {
		goto bd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[40])))
	cd = ek
be:
	x = cd
	aZ = ak
	a0 = ej
	goto P
bd:
	cd = 256
	goto be
Q:
	m.StepsLeft = b - 1
	Fn5918(m, h)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = h
		l = g
		n = c
		o = x
		p = aZ
		q = a0
		r = 3
		goto a
	}
	goto R
S:
	ce = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = ce
	a1 = base.B2i32(ce <= x)
	goto T
U:
	if a1 != 0 {
		R = x + 1
		goto V
	}
	am = x
	an = y
	S = y
	goto k
W:
	m.StepsLeft = b - 1
	eq = Fn5882(m, h, R)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		k = h
		l = g
		n = c
		o = x
		p = y
		q = R
		r = 4
		goto a
	}
	goto X
Y:
	cf = h + 16
	et = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if et&32 != 0 {
		goto bf
	}
	cg = cf
bg:
	al = x - y
	if al == 0 {
		am = al
		an = y
		S = R
		goto k
	}
	ch = cg + y
	base.MemoryFill(m, ch, int32(0), al)
	ci = al
	cj = ch
	goto Z
bf:
	eu = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eu
	goto bg
aa:
	ao = 0
	ew = m.G1
	if ew == 2 {
		goto bh
	}
	B = h
	ck = ao
	cl = ao
	cm = ao
bi:
	eF = m.G1
	if eF == 2 {
		goto bj
	}
	aq = ao
bk:
	eM = m.G1
	if eM == 0 {
		goto bl
	}
	ar = ck
	T = cl
	a3 = cm
bm:
	eN = m.G1
	if eN == 0 {
		goto bn
	}
	a4 = ar
	as = a3
bo:
	eO = m.G1
	if as != 0 {
		goto bp
	}
	cp = 1
bq:
	a5 = 0
	eP = m.G1
	if base.B2i32(eP == a5)|base.B2i32(aq == a5) != 0 {
		goto br
	}
	cq = a5
bs:
	if cq != 0 {
		goto bt
	}
	a6 = a4
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	cs = a6
	ct = as
bw:
	cu = cs
	at = ct
bx:
	eV = m.G1
	if eV == 0 {
		goto by
	}
	U = cu
bz:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aq == 1) != 0 {
		goto bA
	}
	a7 = T
bB:
	e0 = m.G1
	if e0 != 0 {
		goto bC
	}
	a8 = a7 - U
bD:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aq == 2) != 0 {
		goto bE
	}
e:
	fc = m.G1
	if fc == 1 {
		k = h
		l = g
		n = c
		o = am
		p = an
		q = S
		r = 5
		goto a
	}
	goto ab
bh:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ap)))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	B = eB
	ck = eE
	cl = eC
	cm = eD
	goto bi
f:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bc
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bb
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	goto e
bj:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aq = eL
	goto bk
bl:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2&8192 != 0 {
		goto e
	}
	ar = a2
	T = base.B2i32(uint32(a2&532676608) < 12582912)
	a3 = 1
	goto bm
bn:
	if T != 0 {
		cu = ar
		at = a3
		goto bx
	}
	cn = 127
	co = int32(uint32(ar)>>22) & cn
	a4 = co
	as = base.B2i32(co != cn)
	goto bo
bp:
	cp = eO
	goto bq
br:
	cq = cp
	goto bs
bt:
	m.StepsLeft = b - 1
	eQ = Fn1919(m, B)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a9 = a4
		ba = T
		bb = as
		bc = 0
		goto f
	}
	a6 = eQ
	goto bu
bv:
	m.StepsLeft = b - 1
	eT = Fn1926(m, a6)
	a = m.M
	b = m.StepsLeft
	cr = eT + 12
	eU = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = cr
	ct = eU
	goto bw
by:
	eW = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = eW
	goto bz
bA:
	m.StepsLeft = b - 1
	eY = Fn5877(m, B)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eZ = m.G1
	if eZ == cv {
		a9 = U
		ba = T
		bb = at
		bc = cv
		goto f
	}
	a7 = eY
	goto bB
bC:
	a8 = a7
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5875(m, B, U, a8, at)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		a9 = U
		ba = a8
		bb = at
		bc = 2
		goto f
	}
	goto e
ac:
	cw = h + 16
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fe&32 != 0 {
		goto bF
	}
	bd = cw
bG:
	cx = bd + S - 1
	fg = 17
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(fg)
	cy = cx
	cz = bd
	goto ad
bF:
	ff = *(*int32)(unsafe.Add(a, uint32(cw)))
	bd = ff
	goto bG
ae:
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
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&2048 != 0 {
		ab = e
		ac = g
		J = c
		ad = be
		ae = i
		af = s
		goto d
	}
	V = base.B2i32(be&16415 != 16389)
	goto af
ag:
	cA = fi
	goto ah
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto bH
	}
bI:
	goto aj
bH:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = e
		l = g
		n = c
		o = V
		p = i
		q = s
		r = 6
		goto a
	}
	goto bI
ak:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G == 0 {
		c4 = e
		bD = g
		bE = G
		bF = V
		bG = i
		bH = s
		goto aF
	}
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 0 {
		bI = e
		bJ = g
		bK = G
		bL = av
		bM = i
		bN = s
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 2322
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 8
	bf = base.B2i32(e == 0)
	D = G
	aw = av
	goto al
am:
	if bf != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	fn = base.B2i32(cB&31 == 5)
	if cB&31 == 5 {
		cC = fn
		bh = aw
		goto ar
	}
o:
	W = t + 8
	goto an
ao:
	m.StepsLeft = b - 1
	fp = Fn6455(m, D, 2322, W, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		k = e
		l = W
		n = D
		o = aw
		p = i
		q = s
		r = 7
		goto a
	}
	bg = fp
	goto ap
as:
	ax = cC
	goto at
au:
	bi = 0
	fu = m.G1
	if fu == 2 {
		goto bJ
	}
	j = e
	bj = 2321
	bk = ax
	cD = bi
bK:
	fD = m.G1
	if fD == 2 {
		goto bL
	}
	X = bi
bM:
	fK = m.G1
	if fK != 0 {
		goto bN
	}
	Y = base.B2i32(j == 0)
bO:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto bP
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
	cE = base.B2i32(az&16415 != 16389)
bQ:
	if cE != 0 {
		goto bR
	}
	cF = 1
bS:
	if cF != 0 {
		goto bT
	}
	H = aA
bU:
	fR = m.G1
	if fR == 0 {
		goto bV
	}
bW:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(X == 1) != 0 {
		goto bX
	}
	bl = j
bY:
	fV = m.G1
	if fV == 0 {
		goto bZ
	}
	I = bl
	Z = H
g:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(X == 2) != 0 {
		goto b0
	}
b1:
	fY = m.G1
	if fY == 0 {
		goto b2
	}
	cJ = I
	cK = Z
b3:
	fZ = m.G1
	if fZ == 0 {
		goto b4
	}
	bm = cJ
b5:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(X == 3) != 0 {
		goto b6
	}
b7:
	f3 = m.G1
	if f3 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gd = m.G1
	if gd == 1 {
		k = e
		l = ax
		n = D
		o = bh
		p = i
		q = s
		r = 8
		goto a
	}
	cM = cL
	goto av
bJ:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(ay)))
	fA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	j = fz
	bj = fA
	bk = fB
	cD = fC
	goto bK
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = aD
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cL = 0
	goto p
bL:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	X = fJ
	goto bM
bN:
	Y = cD
	goto bO
bP:
	aA = Y
	cE = bi
	goto bQ
bR:
	cF = fL
	goto bS
bT:
	fN = m.G1
	cG = 0
	if base.B2i32(fN == cG)|base.B2i32(X == cG) != 0 {
		goto b9
	}
ca:
	fP = m.G1
	if fP != 0 {
		goto cb
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = fQ
cc:
	H = cH
	goto bU
b9:
	m.StepsLeft = b - 1
	Fn5918(m, j)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aB = j
		aC = aA
		aD = 0
		goto c
	}
	goto ca
cb:
	cH = aA
	goto cc
bV:
	if H&524288 != 0 {
		cJ = j
		cK = H
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H | 524288
	goto bW
bX:
	m.StepsLeft = b - 1
	fT = Fn2502(m, bj, bk, 2315, j)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fU = m.G1
	if fU == cI {
		aB = j
		aC = H
		aD = cI
		goto c
	}
	bl = fT
	goto bY
bZ:
	cL = bl
	goto p
b0:
	m.StepsLeft = b - 1
	Fn2455(m, I)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aB = I
		aC = Z
		aD = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	f0 = *(*int32)(unsafe.Add(a, _consts[22]))
	bm = f0
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2345(m, bm, 16845755, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		aB = bm
		aC = cK
		aD = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gf = m.G1
	if gf == 2 {
		goto cd
	}
	u = aF
	v = e
	bp = D
ce:
	gn = m.G1
	if gn == 2 {
		goto cf
	}
	aG = 0
cg:
	cN = 0
	gv = m.G1
	if gv != 0 {
		goto ch
	}
	cO = base.B2i32(u < cN)
ci:
	gw = m.G1
	if gw == 0 {
		goto cj
	}
	bs = v
	bt = bp
ck:
	gB = m.G1
	cW = 0
	if base.B2i32(gB == cW)|base.B2i32(aG == cW) != 0 {
		goto cl
	}
	bu = u
cm:
	gE = m.G1
	if gE == 0 {
		goto cn
	}
	cX = bu
	cY = bs
	aI = bt
co:
	gF = m.G1
	if gF == 0 {
		goto cp
	}
	aJ = cX
	aK = cY
cq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aG == 1) != 0 {
		goto cr
	}
cs:
	gK = m.G1
	if gK == 0 {
		goto ct
	}
	c0 = aJ
	c1 = aK
	c2 = aI
cu:
	gL = m.G1
	if gL == 0 {
		goto cv
	}
	bv = c0
cw:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(aG == 2) != 0 {
		goto cx
	}
cy:
	gP = m.G1
	if gP == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gZ = m.G1
	if gZ == 1 {
		k = e
		l = bn
		n = D
		o = aF
		p = i
		q = s
		r = 9
		goto a
	}
	bC = bB
	goto ax
cd:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 12
	gj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)))
	gl = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	u = gk
	v = gl
	bp = gm
	goto ce
i:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = bz
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = by
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 12
	bB = 0
	goto h
cf:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	aG = gu
	goto cg
ch:
	cO = cN
	goto ci
cj:
	if cO != 0 {
		cX = u
		cY = v
		aI = bp
		goto co
	}
	gx = base.B2i32(v == 0)
	if v == 0 {
		aH = gx
		goto j
	}
	cP = v & 3
	if cP != 0 {
		aH = cP
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq&31 != 5 {
		aH = bq
		goto j
	}
	cQ = v + 16
	if bq&8192 != 0 {
		goto cA
	}
	cR = cQ
cB:
	gz = *(*int32)(unsafe.Add(a, uint32(v+12)))
	br = cR + gz - 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	cT = base.B2i32(cS != 17)
	if cS != 17 {
		c0 = u
		c1 = br
		c2 = cT
		goto cu
	}
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(gA)
	aH = cT
j:
	cU = base.B2i32(1073741823 < uint32(u))
	if cU == 0 {
		goto cC
	}
	bs = cU
	bt = aH
	goto ck
cA:
	gy = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = gy
	goto cB
cC:
	cV = 1
	bB = u<<(uint(cV)%32) | cV
	goto h
cl:
	m.StepsLeft = b - 1
	gC = Fn1621(m, u)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		bw = u
		bx = bs
		by = bt
		bz = 0
		goto i
	}
	bu = gC
	goto cm
cn:
	bB = bu
	goto h
cp:
	gG = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	gH = *(*int32)(unsafe.Add(a, _consts[38]))
	aJ = gH
	aK = gG
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn2450(m, 16843642, aJ, aK)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gJ = m.G1
	if gJ == cZ {
		bw = aJ
		bx = aK
		by = aI
		bz = cZ
		goto i
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	gM = *(*int32)(unsafe.Add(a, _consts[4]))
	bv = gM
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn2345(m, bv, 16845487, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		bw = bv
		bx = c1
		by = c2
		bz = 2
		goto i
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.G0 = t + 32
	m.StepsLeft = b
	return bC
az:
	c3 = 1
	m.StepsLeft = b - 1
	Fn6954(m, aa, c3, 2)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == c3 {
		k = aa
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn2455(m, J)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		k = ab
		l = ac
		n = J
		o = ad
		p = ae
		q = af
		r = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	g8 = *(*int32)(unsafe.Add(a, _consts[35]))
	aQ = g8
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, aQ, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		k = aQ
		l = bD
		n = bE
		o = bF
		p = bG
		q = bH
		r = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bO = 0
	hd = m.G1
	if hd == 2 {
		goto cD
	}
	c6 = bO
	c7 = bO
cE:
	hk = m.G1
	if hk == 2 {
		goto cF
	}
	c8 = bO
cG:
	hr = m.G1
	if hr == 0 {
		goto cH
	}
	bQ = c6
	bR = c7
cI:
	ht = m.G1
	da = 0
	if base.B2i32(ht == da)|base.B2i32(c8 == da) != 0 {
		goto cJ
	}
cK:
	hv = m.G1
	if hv == 0 {
		goto cL
	}
q:
	hF = m.G1
	if hF == 1 {
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 13
		goto a
	}
	goto aN
cD:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(c5)))
	hj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = hj
	c7 = hi
	goto cE
cM:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bR
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = bQ
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	goto q
cF:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	c8 = hq
	goto cG
cH:
	hs = m.G0
	bP = hs - 16
	m.G0 = bP
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = c9
	bQ = c9
	bR = bP
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn6440(m, bQ)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto cM
	}
	goto cK
cL:
	m.G0 = bR + 16
	goto q
aO:
	hH = *(*int32)(unsafe.Add(a, _consts[35]))
	bS = hH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2345(m, bS, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = bS
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 14
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ds, dt, du, dv, dw, u, dx, dy, dz, dA, dB, dC, dD, dE, bV int32
	var z, q, ae, bW, af, l, n, dF, dG, dH, dI, dJ, dK, dL, c, dM int32
	var dN, aR, ag, v, dO, bX, bY, bZ, aS, aT, dP, b0, aU, dQ, dR, dS int32
	var dT, dU, aV, dV, dW, dX, r, b1, aW, dY, dZ, d0, d1, d2, d3, d4 int32
	var aX, d5, d6, b2, b3, d7, aY, aZ, d8, b4, a0, d9, ea, A, eb, a1 int32
	var ec, ed, ee, ef, b5, eg, b6, b7, eh, b8, b9, ca, ei, ej, ek, el int32
	var em, en, a2, eo, ep, eq, a3, er, a4, es, a5, d, et, a6, eu, ev int32
	var ew, ex, ey, ah, ez, eA, eB, eC, G, ai, cb, cc, eD, eE, eF, eG int32
	var eH, eI, eJ, a7, eK, eL, cd, P, B, eM, eN, ce, eO, eP, cf, aj int32
	var eQ, cg, eR, eS, a8, a9, eT, ch, eU, eV, ci, cj, ck, cl, eW, eX int32
	var eY, eZ, e0, e1, ak, e2, e3, e4, cm, cn, e5, co, e6, cp, al, H int32
	var e7, cq, s, e8, cr, ba, bb, am, Q, w, e9, cs, fa, fb, fc, I int32
	var fd, ct, cu, an, o, fe, cv, ff, fg, fh, fi, fj, fk, fl, p, fm int32
	var fn, fo, fp, fq, fr, fs, J, ft, bc, fu, fv, fw, fx, fy, cw, cx int32
	var bd, fz, cy, cz, fA, fB, fC, fD, ao, fE, cA, fF, fG, be, fH, fI int32
	var fJ, fK, ap, fL, fM, fN, cB, fO, fP, bf, fQ, fR, fS, R, S, fT int32
	var fU, fV, fW, fX, cC, fY, fZ, f0, f1, f2, f3, f4, f5, f6, aq, f7 int32
	var cD, f8, C, T, f9, ga, gb, t, gc, x, gd, ge, gf, gg, cE, cF int32
	var gh, cG, gi, gj, gk, cH, gl, ar, as, D, gm, cI, gn, gp, gq, gr int32
	var gs, at, gt, gu, gv, gw, bg, bh, bi, cJ, gx, gy, gz, gA, gB, gC int32
	var gD, cK, gE, gF, K, bj, au, av, gG, cL, cM, gH, gI, aw, gJ, cN int32
	var gK, cO, gL, gM, gN, gO, gP, gQ, ax, gR, gS, gT, cP, gU, ay, gV int32
	var az, gW, cQ, U, V, gX, gY, gZ, cR, g0, g1, g2, g3, aA, g4, g5 int32
	var g6, g7, g8, g9, bk, ha, hb, hc, aB, bl, bm, hd, he, hf, hg, hh int32
	var hi, hj, bn, hk, cS, hl, hm, bo, hn, cT, ho, hp, cU, cV, hq, hr int32
	var hs, ht, hu, hv, bp, hw, hx, hy, hz, hA, cW, L, hB, cX, cY, cZ int32
	var bq, hC, br, hD, hE, hF, hG, hH, bs, hI, hJ, hK, W, c0, c1, hL int32
	var hM, hN, hO, hP, hQ, hR, c2, hS, c3, hT, aC, aD, hU, c4, bt, hV int32
	var hW, E, hX, bu, c5, hY, c6, c7, hZ, h0, h1, h2, h3, h4, bv, h5 int32
	var h6, h7, c8, h8, c9, bw, aE, h9, da, bx, by, bz, bA, bB, ia, ib int32
	var aF, ic, id, ie, X, N, Y, Z, aa, ab, ig, ih, ii, db, bC, bD int32
	var bE, bF, bG, ij, ik, aG, il, im, in, bH, aH, aI, aJ, aK, aL, io int32
	var bI, ip, iq, ir, is, it, dc, iu, iv, dd, de, iw, ix, iy, iz, iA int32
	var iB, iC, df, iD, iE, bJ, dg, bK, bL, iF, dh, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, di, iO, iP, iQ, iR, iS, iT, aM, iU, iV, iW, dj, bM int32
	var dk, dl, dm, dn, iX, bN, iY, iZ, i0, i1, i2, bO, i3, i4, i5, F int32
	var do, dp, i6, i7, i8, i9, ja, jb, jc, aN, jd, je, jf, aO, ac, jg int32
	var dq, jh, ji, ad, jj, aP, jk, jl, jm, aQ, jn, jo, dr, jp, bP, jq int32
	var jr, js, bQ, bR, bS, bT, jt, ju, jv, jw, jx, jy, bU, jz, jA, jB int32
	var jC, jD, e, f, g, h, i, j, k, jE, jF, jG, jH, jI, jJ, y int32
	var jK, jL, jM int32
	_ = jo
	O = 0
	ds = m.G1
	if ds == 2 {
		goto t
	}
	bV = l0
	z = l1
	q = l2
	ae = l3
	bW = O
	af = O
	l = O
	n = O
u:
	dF = m.G1
	if dF == 2 {
		goto v
	}
	c = O
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	ag = bV
	v = bW
y:
	dO = m.G1
	if dO == 0 {
		goto z
	}
	aT = ag
A:
	dP = m.G1
	b0 = 0
	if base.B2i32(dP == b0)|base.B2i32(c == b0) != 0 {
		goto B
	}
	a4 = q
C:
	es = m.G1
	if es == 0 {
		goto D
	}
E:
	a5 = aT
	d = a4
F:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 1) != 0 {
		goto G
	}
	co = a5
H:
	e6 = m.G1
	if e6 == 0 {
		goto I
	}
	al = co
	H = af
J:
	e7 = m.G1
	if e7 == 0 {
		goto K
	}
	am = al
	Q = z
	w = H
L:
	e9 = m.G1
	if am != 0 {
		goto M
	}
	cs = 1
N:
	if cs != 0 {
		goto O
	}
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	an = am
	o = Q
R:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 3) != 0 {
		goto S
	}
T:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
	aq = an
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	C = aq
	T = w
X:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 5) != 0 {
		goto Y
	}
	t = l
Z:
	gc = m.G1
	if gc != 0 {
		goto aa
	}
	x = t & 4
ab:
	gd = m.G1
	if gd == 0 {
		goto ac
	}
ad:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 6) != 0 {
		goto ae
	}
	cE = C
af:
	cF = cE
ag:
	gh = m.G1
	if gh == 0 {
		goto ah
	}
	ar = cF
	as = d
	D = T
ai:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	ay = as
ak:
	gV = m.G1
	if gV == 0 {
		goto al
	}
	az = ar
am:
	gW = m.G1
	if gW == 0 {
		goto an
	}
	U = az
	V = ay
ao:
	gX = m.G1
	if gX == 0 {
		goto ap
	}
aq:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(c == 8) != 0 {
		goto ar
	}
as:
	g1 = m.G1
	if g1 == 0 {
		goto at
	}
au:
	g2 = m.G1
	if g2 == 0 {
		goto av
	}
	aA = U
aw:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(c == 9) != 0 {
		goto ax
	}
ay:
	hA = m.G1
	if hA == 0 {
		goto az
	}
	cW = aA
	L = V
aA:
	hB = m.G1
	if hB == 0 {
		goto aB
	}
	bq = cW
aC:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(c == 10) != 0 {
		goto aD
	}
	c9 = L
aE:
	bw = bq
	aE = c9
g:
	h9 = m.G1
	if h9 == 0 {
		goto aF
	}
	da = bw
	bx = o
	by = aE
	bz = D
	bA = t
	bB = x
aG:
	ia = m.G1
	if ia == 0 {
		goto aH
	}
	aF = da
aI:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 11) != 0 {
		goto aJ
	}
aK:
	ie = m.G1
	if ie == 0 {
		goto aL
	}
	X = aF
	N = bx
	Y = by
	Z = bz
	aa = bA
	ab = bB
c:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 12) != 0 {
		goto aM
	}
aN:
	ii = m.G1
	if ii == 0 {
		goto aO
	}
	db = X
	bC = N
	bD = Y
	bE = Z
	bF = aa
	bG = ab
aP:
	ij = m.G1
	if ij == 0 {
		goto aQ
	}
	aG = db
aR:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(c == 13) != 0 {
		goto aS
	}
aT:
	in = m.G1
	if in == 0 {
		goto aU
	}
	bH = aG
	aH = bC
	aI = bD
	aJ = bE
	aK = bF
	aL = bG
aV:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c == 14) != 0 {
		goto aW
	}
aX:
	iS = m.G1
	if iS == 0 {
		goto aY
	}
	aM = bH
aZ:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(c == 15) != 0 {
		goto a0
	}
a1:
	iW = m.G1
	if iW == 0 {
		goto a2
	}
	dj = aM
	bM = aH
	dk = aI
	dl = aJ
	dm = aK
	dn = aL
a3:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(c == 16) != 0 {
		goto a4
	}
a5:
	jD = m.G1
	if jD == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 32
	dw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = dx
	z = dE
	q = dy
	ae = dz
	bW = dA
	af = dB
	l = dC
	n = dD
	goto u
a:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = k
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 32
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
	c = dL
	goto w
x:
	dN = m.G0
	aR = dN - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = q
	ag = base.B2i32(q == 0)
	v = aR
	goto y
z:
	if ag != 0 {
		aS = ag
		goto h
	}
	bX = q & 3
	if bX != 0 {
		aS = bX
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	bZ = base.B2i32(bY&31 == 5)
	if bY&31 == 5 {
		a5 = bZ
		d = q
		goto F
	}
	aS = bZ
h:
	aT = aS
	goto A
B:
	aU = 0
	dQ = m.G1
	if dQ == 2 {
		goto a7
	}
	r = q
	b1 = aU
	aW = aU
a8:
	dY = m.G1
	if dY == 2 {
		goto a9
	}
	aX = aU
ba:
	d5 = m.G1
	if d5 == 0 {
		goto bb
	}
	aZ = b1
bc:
	d8 = m.G1
	b4 = 0
	if base.B2i32(d8 == b4)|base.B2i32(aX == b4) != 0 {
		goto bd
	}
	A = aZ
be:
	eb = m.G1
	if eb != 0 {
		goto bf
	}
	a1 = base.B2i32(A == 0)
bg:
	ec = m.G1
	if ec == 0 {
		goto bh
	}
bi:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aX == 1) != 0 {
		goto bj
	}
	b6 = A
bk:
	b7 = b6
bl:
	eh = m.G1
	if eh == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	er = m.G1
	if er == 1 {
		e = aT
		f = z
		g = q
		h = af
		i = l
		j = n
		k = 0
		goto a
	}
	a4 = a3
	goto C
a7:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	r = dV
	b1 = dX
	aW = dW
	goto a8
i:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ca
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = r
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b9
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	a3 = 0
	goto d
a9:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aX = d4
	goto ba
bb:
	d6 = base.B2i32(r == 0)
	if r == 0 {
		aY = d6
		goto e
	}
	b2 = r & 3
	if b2 != 0 {
		aY = b2
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	d7 = base.B2i32(b3&31 != 5)
	if b3&31 != 5 {
		aY = d7
		goto e
	}
	a3 = r
	goto d
e:
	aZ = aY
	goto bc
bd:
	a0 = 0
	m.StepsLeft = b - 1
	d9 = Fn6978(m, r, 3473, a0, a0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		b8 = aZ
		b9 = aW
		ca = a0
		goto i
	}
	A = d9
	goto be
bf:
	a1 = aW
	goto bg
bh:
	if a1 != 0 {
		goto j
	}
	if A&3 != 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if ed&31 == 5 {
		b7 = A
		goto bl
	}
j:
	goto bi
bj:
	m.StepsLeft = b - 1
	ef = Fn4425(m, r)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eg = m.G1
	if eg == b5 {
		b8 = A
		b9 = a1
		ca = b5
		goto i
	}
	b6 = ef
	goto bk
bm:
	a3 = b7
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a4
	goto E
G:
	a6 = 0
	eu = m.G1
	if eu == 2 {
		goto bn
	}
	G = ae
	ai = 16826994
	cb = a6
	cc = a6
bo:
	eD = m.G1
	if eD == 2 {
		goto bp
	}
	a7 = a6
bq:
	eK = m.G1
	if eK == 0 {
		goto br
	}
	P = cb
	B = cc
bs:
	eM = m.G1
	if eM == 0 {
		goto bt
	}
	eN = m.G1
	ce = 0
	if base.B2i32(eN == ce)|base.B2i32(a7 == ce) != 0 {
		goto bu
	}
bv:
	eP = m.G1
	if eP != 0 {
		goto bw
	}
	cf = base.B2i32(G != 2)
bx:
	aj = cf
k:
	eQ = m.G1
	if eQ == 0 {
		goto by
	}
	cg = aj
bz:
	eR = m.G1
	if eR == 0 {
		goto bA
	}
	a8 = G
	a9 = ai
bB:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(a7 == 1) != 0 {
		goto bC
	}
bD:
	eV = m.G1
	if eV == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = 1
	e5 = m.G1
	if e5 == cn {
		e = a5
		f = z
		g = d
		h = af
		i = l
		j = n
		k = cn
		goto a
	}
	co = cm
	goto H
bn:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ah)))
	eA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	G = ez
	ai = eA
	cb = eC
	cc = eB
	goto bo
m:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cl
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ck
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	cm = 0
	goto l
bp:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	a7 = eJ
	goto bq
br:
	eL = m.G0
	cd = eL - 32
	m.G0 = cd
	P = 1
	B = cd
	goto bs
bt:
	switch G {
	case 0:
		goto bF
	default:
	case 6:
		aj = P
		goto k
	}
	cg = P
	goto bz
bF:
	aj = 0
	goto k
bu:
	m.StepsLeft = b - 1
	Fn2358(m, 17900416, B)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ci = G
		cj = ai
		ck = P
		cl = 0
		goto m
	}
	goto bv
bw:
	cf = P
	goto bx
by:
	m.G0 = B + 32
	cm = aj
	goto l
bA:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = G
	eS = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = eS
	a9 = B + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2345(m, a8, 17900416, a9)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eU = m.G1
	if eU == ch {
		ci = a8
		cj = a9
		ck = cg
		cl = ch
		goto m
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cp = *(*int32)(unsafe.Add(a, uint32(z+12)))
	al = cp
	H = base.B2i32(cp == 0)
	goto J
K:
	if H != 0 {
		da = al
		bx = z
		by = d
		bz = H
		bA = l
		bB = n
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(al - -64)))
	if cq != 0 {
		goto bG
	}
	s = z
bH:
	e8 = base.B2i32(s == 0)
	if s == 0 {
		X = e8
		N = s
		Y = d
		Z = H
		aa = l
		ab = n
		goto c
	}
	cr = s & 3
	if cr != 0 {
		X = cr
		N = s
		Y = d
		Z = H
		aa = l
		ab = n
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = ba & 2048
	if bb != 0 {
		X = ba
		N = s
		Y = d
		Z = bb
		aa = l
		ab = n
		goto c
	}
	am = base.B2i32(ba&16415 != 16389)
	Q = s
	w = bb
	goto L
bG:
	s = cq
	goto bH
M:
	cs = e9
	goto N
O:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 2) != 0 {
		goto bI
	}
bJ:
	goto P
bI:
	m.StepsLeft = b - 1
	Fn5918(m, Q)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = am
		f = Q
		g = d
		h = w
		i = l
		j = n
		k = 2
		goto a
	}
	goto bJ
Q:
	I = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	fd = base.B2i32(I == 0)
	if I == 0 {
		db = fd
		bC = I
		bD = d
		bE = w
		bF = l
		bG = n
		goto aP
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I+8)))
	cu = base.B2i32(ct < 0)
	if ct < 0 {
		bH = cu
		aH = I
		aI = d
		aJ = w
		aK = l
		aL = n
		goto aV
	}
	an = cu
	o = I
	goto R
S:
	cv = 0
	ff = m.G1
	if ff == 2 {
		goto bK
	}
	p = o
bL:
	fm = m.G1
	if fm == 2 {
		goto bM
	}
	J = cv
bN:
	ft = m.G1
	if ft != 0 {
		goto bO
	}
	bc = base.B2i32(p == 0)
bP:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto bQ
	}
	if bc != 0 {
		goto bR
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if fw < 0 {
		be = p
		goto bS
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	if fx&2 == 0 {
		cB = p
		goto bT
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p+56)))
	cw = base.B2i32(fy == 0)
bU:
	if cw != 0 {
		goto bV
	}
	cx = 1
bW:
	bd = 0
	fz = m.G1
	if base.B2i32(fz == bd)|base.B2i32(J == bd) != 0 {
		goto bX
	}
	cy = bd
bY:
	if cy != 0 {
		goto bZ
	}
b0:
	fB = m.G1
	if fB == 0 {
		goto n
	}
bR:
	fC = m.G1
	if fC == 0 {
		goto b1
	}
	ao = p
b2:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(J == 1) != 0 {
		goto b3
	}
b4:
	fG = m.G1
	if fG == 0 {
		goto b5
	}
	be = ao
bS:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(J == 2) != 0 {
		goto b6
	}
b7:
	fJ = m.G1
	if fJ == 0 {
		goto b8
	}
	ap = be
b9:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(J == 3) != 0 {
		goto ca
	}
cb:
	fN = m.G1
	if fN == 0 {
		goto cc
	}
	cB = ap
bT:
	fO = m.G1
	if fO == 0 {
		goto cd
	}
	bf = cB
ce:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(J == 4) != 0 {
		goto cf
	}
cg:
	fS = m.G1
	if fS == 0 {
		goto ch
	}
n:
	f3 = m.G1
	if f3 == 1 {
		e = an
		f = o
		g = d
		h = w
		i = l
		j = n
		k = 3
		goto a
	}
	goto T
bK:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	p = fl
	goto bL
b:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = S
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + cC
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = R
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cC
	goto n
bM:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	J = fs
	goto bN
bO:
	bc = cv
	goto bP
bQ:
	cw = bc
	goto bU
bV:
	cx = fu
	goto bW
bX:
	cy = cx
	goto bY
bZ:
	cz = 1
	m.StepsLeft = b - 1
	Fn3374(m, p, cz)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cz {
		R = p
		S = 0
		goto b
	}
	goto b0
b1:
	fD = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = fD
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fF = m.G1
	if fF == cA {
		R = ao
		S = cA
		goto b
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		R = be
		S = 2
		goto b
	}
	goto b7
b8:
	fK = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = fK
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		R = ap
		S = 3
		goto b
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	fP = *(*int32)(unsafe.Add(a, _consts[35]))
	bf = fP
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2345(m, bf, 16844360, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		R = bf
		S = 4
		goto b
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	f5 = Fn3369(m, o)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = an
		f = o
		g = d
		h = w
		i = l
		j = n
		k = 4
		goto a
	}
	aq = f5
	goto V
W:
	if aq < 0 {
		dj = aq
		bM = o
		dk = d
		dl = w
		dm = l
		dn = n
		goto a3
	}
	cD = o + 8
	f8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	C = f8
	T = cD
	goto X
Y:
	m.StepsLeft = b - 1
	ga = Fn8038(m, C, 3, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = C
		f = o
		g = d
		h = T
		i = l
		j = n
		k = 5
		goto a
	}
	t = ga
	goto Z
aa:
	x = n
	goto ab
ac:
	if x != 0 {
		cF = C
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = t | 4
	goto ad
ae:
	m.StepsLeft = b - 1
	gf = Fn8038(m, C, 4, v)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		e = C
		f = o
		g = d
		h = T
		i = t
		j = x
		k = 6
		goto a
	}
	cE = gf
	goto af
ah:
	cG = d + 16
	gi = *(*int32)(unsafe.Add(a, uint32(T)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gj&32 != 0 {
		goto ci
	}
	cH = cG
cj:
	gl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ar = cH
	as = gl
	D = gi
	goto ai
ci:
	gk = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = gk
	goto cj
aj:
	cI = 0
	gn = m.G1
	if gn == 2 {
		goto ck
	}
	bg = D
	bh = ar
	bi = as
	cJ = cI
cl:
	gx = m.G1
	if gx == 2 {
		goto cm
	}
	cK = cI
cn:
	gE = m.G1
	if gE == 0 {
		goto co
	}
	bj = bh
	au = bi
	av = cJ
cp:
	gG = m.G1
	cL = 0
	if base.B2i32(gG == cL)|base.B2i32(cK == cL) != 0 {
		goto cq
	}
	aw = au
cr:
	gJ = m.G1
	if gJ == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gU = m.G1
	if gU == 1 {
		e = ar
		f = o
		g = as
		h = D
		i = t
		j = x
		k = 7
		goto a
	}
	ay = cP
	goto ak
ck:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 16
	gs = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(at)))
	gu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bg = gt
	bh = gu
	bi = gv
	cJ = gw
	goto cl
ct:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bg
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = av
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	cP = 0
	goto o
cm:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cK = gD
	goto cn
co:
	gF = m.G0
	K = gF - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bh
	bj = K + 8
	au = K + 4
	av = K
	goto cp
cq:
	cM = 1
	m.StepsLeft = b - 1
	gH = Fn8064(m, bg, bj, cM, au)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == cM {
		goto ct
	}
	aw = gH
	goto cr
cs:
	if aw != 0 {
		goto cu
	}
	gK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cO = gK
cv:
	m.G0 = av + 16
	cP = cO
	goto o
cu:
	if aw == 76 {
		goto cw
	}
	cN = aw
cx:
	*(*int32)(unsafe.Add(a, _consts[38])) = cN
	cO = -1
	goto cv
cw:
	cN = 8
	goto cx
al:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	az = base.B2i32(0 <= ay)
	goto am
an:
	if az != 0 {
		cW = az
		L = ay
		goto aA
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[38]))
	U = base.B2i32(cQ != 6)
	V = cQ
	goto ao
ap:
	if U != 0 {
		goto au
	}
	if ae != 0 {
		goto aq
	}
	gY = *(*int32)(unsafe.Add(a, _consts[41]))
	bw = U
	aE = gY
	goto g
ar:
	cR = 1
	m.StepsLeft = b - 1
	Fn3454(m, cR, 16839756)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == cR {
		e = U
		f = o
		g = V
		h = D
		i = t
		j = x
		k = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	g3 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	aA = g3
	goto aw
ax:
	g5 = m.G1
	if g5 == 2 {
		goto cy
	}
	aB = 16838774
	bl = V
	bm = aA
cz:
	hd = m.G1
	if hd == 2 {
		goto cA
	}
	bn = 0
cB:
	hk = m.G1
	cS = 0
	if base.B2i32(hk == cS)|base.B2i32(bn == cS) != 0 {
		goto cC
	}
	bo = aB
cD:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(bn == 1) != 0 {
		goto cE
	}
cF:
	hp = m.G1
	if hp == 0 {
		goto cG
	}
cH:
	hz = m.G1
	if hz == 1 {
		e = aA
		f = o
		g = V
		h = D
		i = t
		j = x
		k = 9
		goto a
	}
	goto ay
cy:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(bk)))
	hb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aB = ha
	bl = hb
	bm = hc
	goto cz
p:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cV
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bm
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto cH
cA:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	bn = hj
	goto cB
cC:
	m.StepsLeft = b - 1
	hl = Fn2451(m, aB, bl, bm)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		cU = aB
		cV = 0
		goto p
	}
	bo = hl
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn2474(m, bo)
	a = m.M
	b = m.StepsLeft
	cT = 1
	ho = m.G1
	if ho == cT {
		cU = bo
		cV = cT
		goto p
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cX = base.B2i32(1073741823 < uint32(L))
	if cX != 0 {
		bq = cX
		goto aC
	}
	cY = 1
	cZ = L << (uint(cY) % 32)
	bw = cZ
	aE = cZ | cY
	goto g
aD:
	br = 0
	hD = m.G1
	if hD == 2 {
		goto cI
	}
	W = L
	c0 = br
	c1 = br
cJ:
	hL = m.G1
	if hL == 2 {
		goto cK
	}
	c2 = br
cL:
	hS = m.G1
	if hS == 0 {
		goto cM
	}
	aC = c0
	aD = c1
cN:
	hU = m.G1
	c4 = 0
	if base.B2i32(hU == c4)|base.B2i32(c2 == c4) != 0 {
		goto cO
	}
	E = aC
cP:
	hX = m.G1
	if hX == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h8 = m.G1
	if h8 == 1 {
		e = bq
		f = o
		g = L
		h = D
		i = t
		j = x
		k = 10
		goto a
	}
	c9 = c8
	goto aE
cI:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 12
	hH = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(bs)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	W = hI
	c0 = hJ
	c1 = hK
	goto cJ
cR:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = W
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aD
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 12
	c8 = 0
	goto q
cK:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	c2 = hR
	goto cL
cM:
	c3 = W >> 31
	hT = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = hT
	aD = c3 ^ W - c3
	goto cN
cO:
	bt = 1
	m.StepsLeft = b - 1
	hV = Fn1604(m, aC, bt, bt)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == bt {
		goto cR
	}
	E = hV
	goto cP
cQ:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if bu&16384 != 0 {
		goto cS
	}
	hY = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = aD
	c6 = bu
	c7 = 1
cT:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = c7
	if W < 0 {
		goto cU
	}
cV:
	c8 = E
	goto q
cS:
	c5 = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	c6 = c5
	c7 = aD
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(E))) = c6 & -8193
	goto cV
aF:
	m.G0 = v + 16
	m.StepsLeft = b
	return aE
aH:
	ib = *(*int32)(unsafe.Add(a, _consts[35]))
	aF = ib
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		e = aF
		f = bx
		g = by
		h = bz
		i = bA
		j = bB
		k = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn2455(m, N)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = X
		f = N
		g = Y
		h = Z
		i = aa
		j = ab
		k = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ik = *(*int32)(unsafe.Add(a, _consts[35]))
	aG = ik
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		e = aG
		f = bC
		g = bD
		h = bE
		i = bF
		j = bG
		k = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bI = 0
	ip = m.G1
	if ip == 2 {
		goto cW
	}
	dd = bI
	de = bI
cX:
	iw = m.G1
	if iw == 2 {
		goto cY
	}
	df = bI
cZ:
	iD = m.G1
	if iD == 0 {
		goto c0
	}
	bK = dd
	bL = de
c1:
	iF = m.G1
	dh = 0
	if base.B2i32(iF == dh)|base.B2i32(df == dh) != 0 {
		goto c2
	}
c3:
	iH = m.G1
	if iH == 0 {
		goto c4
	}
r:
	iR = m.G1
	if iR == 1 {
		e = bH
		f = aH
		g = aI
		h = aJ
		i = aK
		j = aL
		k = 14
		goto a
	}
	goto aX
cW:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 8
	it = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(dc)))
	iv = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = iv
	de = iu
	goto cX
c5:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bL
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bK
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 8
	goto r
cY:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	df = iC
	goto cZ
c0:
	iE = m.G0
	bJ = iE - 16
	m.G0 = bJ
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dg
	bK = dg
	bL = bJ
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn6440(m, bK)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = bL + 16
	goto r
aY:
	iT = *(*int32)(unsafe.Add(a, _consts[35]))
	aM = iT
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2345(m, aM, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = aM
		f = aH
		g = aI
		h = aJ
		i = aK
		j = aL
		k = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bN = 0
	iY = m.G1
	if iY == 2 {
		goto c6
	}
	F = bM
	do = bN
	dp = bN
c7:
	i6 = m.G1
	if i6 == 2 {
		goto c8
	}
	aN = bN
c9:
	jd = m.G1
	if jd == 0 {
		goto da
	}
	aO = do
	ac = dp
db:
	jg = m.G1
	dq = 0
	if base.B2i32(jg == dq)|base.B2i32(aN == dq) != 0 {
		goto dc
	}
	ad = aO
dd:
	jj = m.G1
	if jj != 0 {
		goto de
	}
	aP = base.B2i32(ac != 64)
df:
	jk = m.G1
	if jk == 0 {
		goto dg
	}
	aQ = F
dh:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(aN == 1) != 0 {
		goto di
	}
dj:
	bP = aQ
s:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aN == 2) != 0 {
		goto dk
	}
dl:
	js = m.G1
	if js == 0 {
		goto dm
	}
dn:
	jC = m.G1
	if jC == 1 {
		e = dj
		f = bM
		g = dk
		h = dl
		i = dm
		j = dn
		k = 16
		goto a
	}
	goto a5
c6:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 12
	i2 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	F = i3
	do = i5
	dp = i4
	goto c7
f:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = bT
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bR
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 12
	goto dn
c8:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	aN = jc
	goto c9
da:
	je = *(*int32)(unsafe.Add(a, _consts[38]))
	jf = *(*int32)(unsafe.Add(a, uint32(F+24)))
	aO = jf
	ac = je
	goto db
dc:
	m.StepsLeft = b - 1
	jh = Fn2451(m, 16852249, ac, aO)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		bQ = F
		bR = aO
		bS = ac
		bT = 0
		goto f
	}
	ad = jh
	goto dd
de:
	aP = ac
	goto df
dg:
	if aP != 0 {
		bP = F
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if jl&131072 == 0 {
		bP = F
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, _consts[42]))
	aQ = jm
	goto dh
di:
	m.StepsLeft = b - 1
	jo = Fn6853(m, ad, aQ, 27)
	a = m.M
	b = m.StepsLeft
	dr = 1
	jp = m.G1
	if jp == dr {
		bQ = aQ
		bR = ad
		bS = aP
		bT = dr
		goto f
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn2474(m, ad)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		bQ = bP
		bR = ad
		bS = aP
		bT = 2
		goto f
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = base.B2i32(R == 17892528)
	if R == 17892528 {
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
	Fn2371(m, F, 17892528)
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
	bp = base.B2i32(W == 17892528)
	if W == 17892528 {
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
	Fn2371(m, am, 17892528)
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
	cl = Fn3677(m, V, X, t)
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
	cr = Fn3677(m, G, ao, I)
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
	cx = *(*int32)(unsafe.Add(a, _consts[43]))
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
	cz = Fn3672(m, 0, v, J)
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
	if at == 17892528 {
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
	Fn2371(m, as, 17892528)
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
	Fn2372(m, L, 16819401)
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
	Fn2372(m, N, 16819401)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[44]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16950256, 0)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16950256, 0)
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
	dc = *(*int32)(unsafe.Add(a, _consts[45]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16949041, 0)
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
	Fn2372(m, ay, 16819401)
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
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = base.B2i32(R == 17892528)
	if R == 17892528 {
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
	Fn2371(m, F, 17892528)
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
	bp = base.B2i32(W == 17892528)
	if W == 17892528 {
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
	Fn2371(m, am, 17892528)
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
	cl = Fn3677(m, V, X, t)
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
	cr = Fn3677(m, G, ao, I)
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
	cx = *(*int32)(unsafe.Add(a, _consts[43]))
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
	cz = Fn3672(m, 0, v, J)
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
	if at == 17892528 {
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
	Fn2371(m, as, 17892528)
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
	Fn2372(m, L, 16819401)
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
	Fn2372(m, N, 16819401)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[44]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16950256, 0)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16950256, 0)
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
	dc = *(*int32)(unsafe.Add(a, _consts[45]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16949041, 0)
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
	Fn2372(m, ay, 16819401)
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
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = base.B2i32(R == 17892528)
	if R == 17892528 {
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
	Fn2371(m, F, 17892528)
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
	bp = base.B2i32(W == 17892528)
	if W == 17892528 {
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
	Fn2371(m, am, 17892528)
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
	cl = Fn3677(m, V, X, t)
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
	cr = Fn3677(m, G, ao, I)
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
	cx = *(*int32)(unsafe.Add(a, _consts[43]))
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
	cz = Fn3672(m, 0, v, J)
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
	if at == 17892528 {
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
	Fn2371(m, as, 17892528)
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
	Fn2372(m, L, 16819401)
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
	Fn2372(m, N, 16819401)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[44]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16950256, 0)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16950256, 0)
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
	dc = *(*int32)(unsafe.Add(a, _consts[45]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16949041, 0)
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
	Fn2372(m, ay, 16819401)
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
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var t, e, c, bl, bm, bn, aE, bo, aF, cP, cQ, cR, cS, cT, cU, cV int32
	var f, cW, cX, bp, bq, cY, aG, g, x, G, cZ, br, bs, c0, y, s int32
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
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
	dh = *(*int32)(unsafe.Add(a, _consts[46]))
	aH = dh
	goto a4
a5:
	bx = 0
	m.StepsLeft = b - 1
	Fn2345(m, aH, 16819254, bx)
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
	dO = Fn4279(m, ab, bA)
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
	el = *(*int32)(unsafe.Add(a, _consts[46]))
	aJ = el
	goto bp
bq:
	bJ = 0
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16819254, bJ)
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
	eS = Fn4279(m, af, bM)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = e7
	aL = bR
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16949141, 0)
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
	ft = *(*int32)(unsafe.Add(a, _consts[46]))
	aN = ft
	goto bK
bL:
	b2 = 0
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16819254, b2)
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
	fZ = Fn4279(m, ak, b7)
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
	gf = *(*int32)(unsafe.Add(a, _consts[4]))
	al = gf
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16949522, 0)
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
	gk = *(*int32)(unsafe.Add(a, _consts[4]))
	am = gk
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16949522, 0)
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
	gq = *(*int32)(unsafe.Add(a, _consts[4]))
	an = gq
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16949573, 0)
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
	gB = Fn6445(m, 2419, at, 2420, V, 4)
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
	gV = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = gV
	goto b3
b4:
	bc = 1
	m.StepsLeft = b - 1
	gX = Fn1604(m, ay, bc, bc)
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
	hd = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = hd
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2345(m, aD, 16949339, 0)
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
	hi = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = hi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, bk, 16948637, 0)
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
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b9 = Fn3897(m, e)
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
	cc = Fn3897(m, i)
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
	cw = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn4421(m, ac)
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
	Fn5170(m, ad, aC, aD, aF)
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
	cP = Fn4430(m, r)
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
	cS = Fn5012(m, af)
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
	cY = Fn3770(m, f, ag, ai, 7, bm, ah)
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
	Fn2819(m, f, r)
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
	c9 = Fn3767(m, f, ak, -1, 14, bs, bs)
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
	dd = Fn3774(m, f, u, A, v)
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
	di = Fn3774(m, f, I, J, B)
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
	dn = Fn3774(m, f, U, ap, 0)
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
	dy = Fn3767(m, f, aw, -1, 14, bA, bA)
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
	dF = Fn3770(m, f, az, aZ, 55, bF, D)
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
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, dZ, d0, d1, d2, d3, P, d4, d5, d6, d7, c, s, bd, ce, d8 int32
	var d9, ea, eb, ec, ed, ee, d, ef, k, eg, eh, cf, be, bf, Q, bg int32
	var ei, cg, ej, ek, bh, el, ap, ch, em, ci, R, bi, en, eo, cj, ep int32
	var bj, eq, bk, bl, er, es, et, bm, eu, aq, ck, ev, cl, ar, bn, ew int32
	var ex, ey, bo, ez, cm, cn, co, S, eA, as, eB, cp, cq, T, cr, eC int32
	var bp, eD, cs, ct, at, cu, cv, cw, au, bq, br, bs, eE, bt, eF, eG int32
	var eH, eI, eJ, bu, eK, eL, eM, U, cx, cy, eN, eO, eP, eQ, eR, eS int32
	var eT, cz, eU, cA, eV, av, aw, eW, cB, bv, eX, eY, w, eZ, bw, cC int32
	var e0, cD, cE, e1, e2, e3, e4, e5, e6, bx, e7, e8, e9, cF, fa, by int32
	var fb, D, cG, E, cH, fc, bz, bA, cI, cJ, bB, cK, cL, bC, V, ax int32
	var fd, bD, fe, ff, fg, fh, fi, bE, fj, fk, fl, W, cM, cN, fm, fn int32
	var fo, fp, fq, fr, fs, cO, ft, cP, fu, ay, az, fv, cQ, bF, fw, fx int32
	var x, fy, bG, cR, fz, cS, cT, fA, fB, fC, fD, fE, fF, bH, fG, fH int32
	var fI, cU, fJ, bI, fK, aA, X, Y, Z, fL, fM, aB, fN, fO, fP, F int32
	var bJ, G, aC, fQ, aD, fR, aE, cV, cW, cX, fS, aF, bK, bL, fT, fU int32
	var fV, aa, cY, bM, fW, cZ, bN, bO, bP, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, aG, f5, f6, f7, f8, f9, ga, gb, bQ, gc, c0, gd, ge, H, gf int32
	var gg, gh, gi, c1, gj, c2, gk, c3, c4, gl, gm, gn, gp, gq, c5, gr int32
	var gs, gt, gu, gv, c6, gw, c7, ab, bR, I, ac, gx, aH, gy, bS, gz int32
	var gA, gB, gC, gD, aI, gE, gF, gG, gH, J, y, c8, c9, gI, gJ, gK int32
	var gL, gM, gN, gO, ad, gP, gQ, da, n, aJ, gR, db, gS, dc, gT, gU int32
	var bT, gV, p, gW, ae, gX, gY, gZ, g0, dd, g1, bU, g2, af, g3, aK int32
	var aL, g4, g5, g6, g7, g8, aM, g9, de, ha, hb, df, bV, hc, aN, aO int32
	var aP, aQ, hd, he, hf, hg, hh, hi, aR, hj, hk, hl, dg, hm, aS, hn int32
	var bW, ho, hp, hq, hr, hs, aT, ht, hu, hv, hw, K, z, dh, di, hx int32
	var hy, hz, hA, hB, hC, hD, ag, hE, hF, dj, o, aU, hG, dk, hH, dl int32
	var hI, hJ, bX, hK, q, hL, ah, hM, hN, hO, hP, dm, hQ, bY, hR, ai int32
	var hS, aV, aW, hT, hU, hV, hW, hX, aX, hY, dn, hZ, h0, do, bZ, h1 int32
	var aY, aZ, a0, a1, h2, h3, h4, h5, h6, h7, a2, h8, h9, ia, dp, ib int32
	var dq, l, t, r, b0, ic, dr, id, aj, ds, ie, ig, ih, b1, ii, dt int32
	var ij, a3, ik, b2, il, im, in, io, ip, iq, du, ir, is, a4, b3, it int32
	var iu, iv, iw, ix, iy, iz, iA, dv, iB, iC, dw, iD, iE, iF, iG, iH int32
	var iI, iJ, dx, iK, iL, iM, dy, iN, dz, u, iO, iP, iQ, L, iR, a5 int32
	var iS, dA, dB, dC, dD, dE, b4, a6, iT, b5, iU, iV, iW, iX, iY, b6 int32
	var iZ, i0, i1, ak, dF, dG, i2, i3, i4, i5, i6, i7, i8, dH, i9, dI int32
	var ja, a7, a8, jb, dJ, b7, jc, jd, A, je, b8, dK, jf, dL, dM, jg int32
	var jh, ji, jj, jk, jl, b9, jm, jn, jo, dN, jp, ca, jq, dO, a9, jr int32
	var js, jt, ju, jv, jw, jx, jy, ba, jz, jA, jB, jC, jD, jE, jF, cb int32
	var jG, dP, jH, jI, N, jJ, jK, jL, jM, dQ, jN, dR, jO, dS, dT, jP int32
	var jQ, jR, jS, jT, dU, jU, jV, jW, jX, jY, dV, jZ, dW, cc, j0, e int32
	var f, g, h, i, j1, j2, j3, j4, j5, j6, al, j7, j8, j9 int32
	var ka, v, dX, bb, cd, dY, am, B, an, O, ao, C, j float64
	_ = eC
	bc = 0
	dZ = m.G1
	if dZ == 2 {
		goto x
	}
	c = l0
	s = l1
	bd = bc
	ce = bc
	v = float64(0)
y:
	d8 = m.G1
	if d8 == 2 {
		goto z
	}
	d = bc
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
	Q = s
	bg = bd
E:
	ei = m.G1
	cg = 0
	if base.B2i32(ei == cg)|base.B2i32(d == cg) != 0 {
		goto F
	}
	bh = bg
G:
	el = m.G1
	if el == 0 {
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
	em = m.G1
	if em == 0 {
		goto I
	}
	R = ap
	bi = ch
	bb = v
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bj = bi
L:
	eq = m.G1
	if eq == 0 {
		co = R
		S = bj
		B = bb
		goto M
	}
	bk = R
	bl = bj
	cd = bb
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bm = bl
P:
	eu = m.G1
	if eu != 0 {
		goto Q
	}
	dY = base.F64_convert_i32_s(bm)
R:
	aq = bk
	ck = bm
	am = dY
S:
	ev = m.G1
	if ev == 0 {
		goto T
	}
	ar = aq
	bn = ck
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	bo = bn
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	cn = ar
Y:
	co = cn
	S = bo
	B = am
M:
	eA = m.G1
	if eA != 0 {
		goto Z
	}
	as = base.B2i32(S&1 == 0)
aa:
	eB = m.G1
	if eB == 0 {
		goto ab
	}
	au = c
	bq = as
	br = S
	bs = k
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	by = au
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
	D = by
	cG = bq
	E = br
	cH = bs
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
	bC = D
	V = cG
	ax = cH
ai:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bI = bC
ak:
	fK = m.G1
	if fK == 0 {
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
	fL = m.G1
	if fL == 0 {
		goto al
	}
	aB = aA
am:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fP = m.G1
	if fP == 0 {
		goto ap
	}
	F = aB
	bJ = X
	G = Y
	aC = Z
	O = an
h:
	fQ = m.G1
	if fQ != 0 {
		goto aq
	}
	aD = F & 2
ar:
	fR = m.G1
	if fR == 0 {
		goto as
	}
	aF = F
	bK = aD
	bL = aC
at:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fV = m.G1
	if fV == 0 {
		goto aw
	}
	aa = aF
	cY = bK
	bM = bL
ax:
	fW = m.G1
	if fW == 0 {
		goto ay
	}
	bO = cY
	bP = bM
az:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 8) != 0 {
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
	gx = m.G1
	if gx != 0 {
		goto aC
	}
	aH = 1
aD:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aS = ab
aF:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dq = aS
aH:
	l = dq
	t = aH
	r = I
	b0 = ac
	C = ao
j:
	ic = m.G1
	dr = 1
	id = m.G1
	if id != 0 {
		goto aI
	}
	aj = base.B2i32(l&dr == 0)
aJ:
	if aj != 0 {
		goto aK
	}
	ds = dr
aL:
	if ds != 0 {
		goto aM
	}
	dt = aj
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	b2 = dt
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dz = b2
aR:
	u = dz
b:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	L = r
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	a5 = l
aV:
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	b4 = a5
	a6 = L
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ca = b4
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	dO = ca
	a9 = a6
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dW = a9
a3:
	cc = dW
k:
	j0 = m.G1
	if j0 == 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ka = *(*float64)(unsafe.Add(a, uint32(P)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = d4
	s = d7
	bd = d5
	ce = d6
	v = ka
	goto y
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = i
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(al)+16)) = j
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 24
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
	k = ce
	goto C
D:
	if k != 0 {
		ap = s
		ch = bd
		goto H
	}
	eh = base.B2i32(c == 0)
	if c == 0 {
		aA = c
		X = s
		Y = eh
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
	ej = Fn4262(m, 10, Q)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		e = c
		f = Q
		g = bg
		h = k
		j = v
		i = 0
		goto a
	}
	bh = ej
	goto G
I:
	dX = float64(4)
	ci = base.B2i32(0 <= c)
	if 0 <= c {
		aq = ap
		ck = ci
		am = dX
		goto S
	}
	R = 0 - ap
	bi = ci
	bb = dX
	goto J
K:
	m.StepsLeft = b - 1
	eo = Fn4262(m, 10, R)
	a = m.M
	b = m.StepsLeft
	cj = 1
	ep = m.G1
	if ep == cj {
		e = c
		f = R
		g = bi
		h = k
		j = bb
		i = cj
		goto a
	}
	bj = eo
	goto L
O:
	m.StepsLeft = b - 1
	es = Fn1691(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		e = c
		f = bk
		g = bl
		h = k
		j = cd
		i = 2
		goto a
	}
	bm = es
	goto P
Q:
	dY = cd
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
	ex = Fn4262(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		e = c
		f = ar
		g = bn
		h = k
		j = am
		i = 3
		goto a
	}
	bo = ex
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
	eC = base.B2i32(T < 0)
	if T < 0 {
		goto a5
	}
	bp = T
a6:
	eD = base.I32_rem_s(bp, cq)
	cs = bp - eD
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
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	U = au
	cx = bt
	cy = bt
bb:
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	cz = bt
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	av = cx
	aw = cy
bf:
	eW = m.G1
	cB = 0
	if base.B2i32(eW == cB)|base.B2i32(cz == cB) != 0 {
		goto bg
	}
	w = av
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
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bu)))
	eL = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	U = eK
	cx = eL
	cy = eM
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
	bx = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = U
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aw
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cF = 0
	goto l
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cz = eT
	goto bd
be:
	cA = U >> 31
	eV = *(*int32)(unsafe.Add(a, _consts[11]))
	av = eV
	aw = cA ^ U - cA
	goto bf
bg:
	bv = 1
	m.StepsLeft = b - 1
	eX = Fn1604(m, av, bv, bv)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == bv {
		goto bj
	}
	w = eX
	goto bh
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw&16384 != 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aw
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
	fe = m.G1
	if fe == 2 {
		goto bo
	}
	W = V
	cM = bD
	cN = bD
bp:
	fm = m.G1
	if fm == 2 {
		goto bq
	}
	cO = bD
br:
	ft = m.G1
	if ft == 0 {
		goto bs
	}
	ay = cM
	az = cN
bt:
	fv = m.G1
	cQ = 0
	if base.B2i32(fv == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bu
	}
	x = ay
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fJ = m.G1
	if fJ == 1 {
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
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bE)))
	fk = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	W = fj
	cM = fk
	cN = fl
	goto bp
bx:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = az
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	cU = 0
	goto m
bq:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cO = fs
	goto br
bs:
	cP = W >> 31
	fu = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = fu
	az = cP ^ W - cP
	goto bt
bu:
	bF = 1
	m.StepsLeft = b - 1
	fw = Fn1604(m, ay, bF, bF)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == bF {
		goto bx
	}
	x = fw
	goto bv
bw:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if bG&16384 != 0 {
		goto by
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = az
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
	fM = *(*int32)(unsafe.Add(a, _consts[46]))
	aB = fM
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16819254, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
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
	fS = *(*int32)(unsafe.Add(a, _consts[46]))
	aF = fS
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
	Fn2345(m, aF, 16819254, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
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
	fY = m.G1
	if fY == 2 {
		goto bE
	}
	aG = aa
bF:
	f5 = m.G1
	if f5 == 2 {
		goto bG
	}
	bQ = 0
bH:
	gc = m.G1
	c0 = 0
	if base.B2i32(gc == c0)|base.B2i32(bQ == c0) != 0 {
		goto bI
	}
	H = aG
bJ:
	gf = m.G1
	if gf == 0 {
		goto bK
	}
bL:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bQ == 1) != 0 {
		goto bM
	}
	c2 = H
bN:
	gk = m.G1
	if gk == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gw = m.G1
	if gw == 1 {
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
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	aG = f4
	goto bF
o:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = c4
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + c5
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = c3
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + c5
	c6 = 0
	goto n
bG:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bQ = gb
	goto bH
bI:
	m.StepsLeft = b - 1
	gd = Fn1616(m, aG)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		c3 = aG
		c4 = 0
		goto o
	}
	H = gd
	goto bJ
bK:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gg ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gi = Fn1619(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gj = m.G1
	if gj == c1 {
		c3 = H
		c4 = c1
		goto o
	}
	c2 = gi
	goto bN
bO:
	c6 = c2
	goto n
aC:
	aH = bR
	goto aD
aE:
	bS = 0
	gz = m.G1
	if gz == 2 {
		goto bP
	}
	J = ab
	y = I
	c8 = bS
	c9 = bS
bQ:
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	ad = bS
bS:
	gP = m.G1
	if gP == 0 {
		goto bT
	}
	n = c8
	aJ = c9
bU:
	gR = m.G1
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
	gW = m.G1
	if gW != 0 {
		goto bZ
	}
	ae = base.B2i32(p == 0)
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
b2:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ad == 1) != 0 {
		goto b3
	}
	bU = p
b4:
	g2 = m.G1
	if g2 == 0 {
		bV = bU
		goto p
	}
	af = bU
f:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
	aK = af
	aL = y
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ad == 2) != 0 {
		goto b7
	}
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aM = aK
ca:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ad == 3) != 0 {
		goto cb
	}
	df = aM
cc:
	bV = df
p:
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
		e = ab
		f = aH
		g = I
		h = ac
		j = ao
		i = 9
		goto a
	}
	aS = dg
	goto aF
bP:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	gF = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = gE
	y = gH
	c8 = gF
	c9 = gG
	goto bQ
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aQ
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	dg = 0
	goto q
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ad = gO
	goto bS
bT:
	gQ = m.G0
	da = gQ - 16
	m.G0 = da
	n = da
	aJ = base.B2i32(J&1 == 0)
	goto bU
bV:
	db = gR
	goto bW
bX:
	gS = m.G1
	dc = 0
	if base.B2i32(gS == dc)|base.B2i32(ad == dc) != 0 {
		goto ce
	}
	bT = J
cf:
	gV = m.G1
	if gV == 0 {
		bV = bT
		goto p
	}
	p = bT
	goto bY
ce:
	m.StepsLeft = b - 1
	gT = Fn4271(m, J, y)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aN = J
		aO = y
		aP = aJ
		aQ = 0
		goto c
	}
	bT = gT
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
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if gY&31 != 10 {
		af = p
		goto f
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g0 = Fn1659(m, p, y)
	a = m.M
	b = m.StepsLeft
	dd = 1
	g1 = m.G1
	if g1 == dd {
		aN = p
		aO = y
		aP = ae
		aQ = dd
		goto c
	}
	bU = g0
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	aK = n + 12
	aL = n + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4236(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aN = aK
		aO = aL
		aP = ae
		aQ = 2
		goto c
	}
	goto b8
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = g8
	goto ca
cb:
	de = 1
	m.StepsLeft = b - 1
	ha = Fn6978(m, aM, 43, de, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == de {
		aN = aM
		aO = aL
		aP = ae
		aQ = 3
		goto c
	}
	df = ha
	goto cc
cd:
	m.G0 = n + 16
	dg = bV
	goto q
aG:
	bW = 0
	ho = m.G1
	if ho == 2 {
		goto cg
	}
	K = aS
	z = 3
	dh = bW
	di = bW
ch:
	hx = m.G1
	if hx == 2 {
		goto ci
	}
	ag = bW
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	o = dh
	aU = di
cl:
	hG = m.G1
	if aU != 0 {
		goto cm
	}
	dk = 1
cn:
	if dk != 0 {
		goto co
	}
	q = K
cp:
	hL = m.G1
	if hL != 0 {
		goto cq
	}
	ah = base.B2i32(q == 0)
cr:
	hM = m.G1
	if hM == 0 {
		goto cs
	}
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(ag == 1) != 0 {
		goto cu
	}
	bY = q
cv:
	hR = m.G1
	if hR == 0 {
		bZ = bY
		goto r
	}
	ai = bY
g:
	hS = m.G1
	if hS == 0 {
		goto cw
	}
	aV = ai
	aW = z
cx:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ag == 2) != 0 {
		goto cy
	}
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	aX = aV
cB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ag == 3) != 0 {
		goto cC
	}
	do = aX
cD:
	bZ = do
r:
	h1 = m.G1
	if h1 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		e = aS
		f = aH
		g = I
		h = ac
		j = ao
		i = 10
		goto a
	}
	dq = dp
	goto aH
cg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	hu = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = ht
	z = hw
	dh = hu
	di = hv
	goto ch
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = a1
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dp = 0
	goto s
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ag = hD
	goto cj
ck:
	hF = m.G0
	dj = hF - 16
	m.G0 = dj
	o = dj
	aU = base.B2i32(K&1 == 0)
	goto cl
cm:
	dk = hG
	goto cn
co:
	hH = m.G1
	dl = 0
	if base.B2i32(hH == dl)|base.B2i32(ag == dl) != 0 {
		goto cF
	}
	bX = K
cG:
	hK = m.G1
	if hK == 0 {
		bZ = bX
		goto r
	}
	q = bX
	goto cp
cF:
	m.StepsLeft = b - 1
	hI = Fn4272(m, K, z)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aY = K
		aZ = z
		a0 = aU
		a1 = 0
		goto d
	}
	bX = hI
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
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 10 {
		ai = q
		goto g
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn1664(m, q, z)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hQ = m.G1
	if hQ == dm {
		aY = q
		aZ = z
		a0 = ah
		a1 = dm
		goto d
	}
	bY = hP
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	aV = o + 12
	aW = o + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4236(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		aY = aV
		aZ = aW
		a0 = ah
		a1 = 2
		goto d
	}
	goto cz
cA:
	hW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = hX
	goto cB
cC:
	dn = 1
	m.StepsLeft = b - 1
	hZ = Fn6978(m, aX, 45, dn, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == dn {
		aY = aX
		aZ = aW
		a0 = ah
		a1 = 3
		goto d
	}
	do = hZ
	goto cD
cE:
	m.G0 = o + 16
	dp = bZ
	goto s
aI:
	aj = b0
	goto aJ
aK:
	ds = ic
	goto aL
aM:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b1 = aj
cI:
	ii = m.G1
	if ii == 0 {
		u = b1
		goto b
	}
	dt = b1
	goto aN
cH:
	m.StepsLeft = b - 1
	ig = Fn4265(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = l
		f = t
		g = r
		h = aj
		j = C
		i = 11
		goto a
	}
	b1 = ig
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
	ik = *(*int32)(unsafe.Add(a, uint32(l)))
	if ik&31 != 10 {
		u = a3
		goto b
	}
	b2 = a3
	goto aP
aQ:
	im = m.G1
	if im == 2 {
		goto cJ
	}
	a4 = l
	b3 = r
cK:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto cL
	}
	dv = 0
cM:
	if base.B2i32(it == 0)|base.B2i32(dv == 0) != 0 {
		goto cN
	}
	dw = a4
cO:
	iD = m.G1
	if iD == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		e = l
		f = t
		g = r
		h = b2
		j = C
		i = 12
		goto a
	}
	dz = dy
	goto aR
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 8
	iq = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(du)))
	is = *(*int32)(unsafe.Add(a, uint32(du)+4))
	a4 = ir
	b3 = is
	goto cK
cQ:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a4
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = b3
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	dy = 0
	goto t
cL:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dv = iA
	goto cM
cN:
	m.StepsLeft = b - 1
	iB = Fn1669(m, a4, b3, 47)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cQ
	}
	dw = iB
	goto cO
cP:
	dy = dw
	goto t
aS:
	m.StepsLeft = b - 1
	iP = Fn4266(m, u, r)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = l
		f = t
		g = r
		h = u
		j = C
		i = 13
		goto a
	}
	L = iP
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
		dO = a5
		a9 = L
		goto a1
	}
	dA = 0
	dB = L >> 1
	dC = dA - dB
	dD = base.B2i32(dB == -1073741824)
	if dD != dA {
		b4 = dD
		a6 = dC
		goto aX
	}
	dE = 1
	m.StepsLeft = b
	return dC<<(uint(dE)%32) | dE
aY:
	b5 = 0
	iU = m.G1
	if iU == 2 {
		goto cR
	}
	ak = a6
	dF = b5
	dG = b5
cS:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	dH = b5
cU:
	i9 = m.G1
	if i9 == 0 {
		goto cV
	}
	a7 = dF
	a8 = dG
cW:
	jb = m.G1
	dJ = 0
	if base.B2i32(jb == dJ)|base.B2i32(dH == dJ) != 0 {
		goto cX
	}
	A = a7
cY:
	je = m.G1
	if je == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		e = b4
		f = t
		g = a6
		h = u
		j = C
		i = 14
		goto a
	}
	ca = dN
	goto aZ
cR:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ak = iZ
	dF = i0
	dG = i1
	goto cS
c0:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = a8
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	dN = 0
	goto u
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dH = i8
	goto cU
cV:
	dI = ak >> 31
	ja = *(*int32)(unsafe.Add(a, _consts[11]))
	a7 = ja
	a8 = dI ^ ak - dI
	goto cW
cX:
	b7 = 1
	m.StepsLeft = b - 1
	jc = Fn1604(m, a7, b7, b7)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == b7 {
		goto c0
	}
	A = jc
	goto cY
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b8&16384 != 0 {
		goto c1
	}
	jf = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = a8
	dL = b8
	dM = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dM
	if ak < 0 {
		goto c3
	}
c4:
	dN = A
	goto u
c1:
	dK = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	dL = dK
	dM = a8
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(A))) = dL & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ca
a2:
	js = m.G1
	if js == 2 {
		goto c5
	}
	ba = a9
c6:
	jz = m.G1
	if jz == 2 {
		goto c7
	}
	cb = 0
c8:
	jG = m.G1
	dP = 0
	if base.B2i32(jG == dP)|base.B2i32(cb == dP) != 0 {
		goto c9
	}
	N = ba
da:
	jJ = m.G1
	if jJ == 0 {
		goto db
	}
dc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cb == 1) != 0 {
		goto dd
	}
	dR = N
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jZ = m.G1
	if jZ == 1 {
		e = dO
		f = t
		g = a9
		h = u
		j = C
		i = 15
		goto a
	}
	dW = dV
	goto a3
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ba = jy
	goto c6
w:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dT
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + dU
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dS
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + dU
	dV = 0
	goto v
c7:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cb = jF
	goto c8
c9:
	m.StepsLeft = b - 1
	jH = Fn1616(m, ba)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		dS = ba
		dT = 0
		goto w
	}
	N = jH
	goto da
db:
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = jK ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jM = Fn1619(m, N)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	jN = m.G1
	if jN == dQ {
		dS = N
		dT = dQ
		goto w
	}
	dR = jM
	goto de
df:
	dV = dR
	goto v
a4:
	m.StepsLeft = b
	return cc
}
func Fn4267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dP, dQ, dR, dS, dT, D, dU, dV, dW, dX, dY, an, ao, bT, bU int32
	var S, dZ, d0, d1, d2, d3, d4, d5, g, d6, d7, bV, T, k, d8, bW int32
	var d9, ap, aq, ea, bX, a9, eb, ec, ed, ee, ef, E, eg, eh, ei, ej int32
	var ek, el, ba, ar, as, at, bY, bZ, em, en, eo, ep, eq, er, es, bb int32
	var et, eu, bc, b0, ev, ew, ex, au, av, bd, ey, b1, b2, ez, eA, l int32
	var eB, eC, b3, aw, ax, be, eD, b4, b5, b6, eE, b7, b8, b9, ca, eF int32
	var cb, eG, eH, cc, cd, ce, cf, eI, eJ, eK, eL, eM, eN, F, eO, eP int32
	var eQ, cg, eR, e, eS, eT, ch, bf, eU, ci, eV, eW, G, h, eX, ay int32
	var eY, U, cj, bg, eZ, az, e0, ck, H, y, e1, e2, bh, cl, cm, e3 int32
	var aA, aB, aC, e4, bi, e5, e6, e7, e8, e9, I, fa, fb, fc, fd, fe int32
	var ff, bj, aD, aE, aF, cn, co, fg, fh, fi, fj, fk, fl, fm, bk, fn int32
	var fo, bl, cp, fp, fq, fr, aG, aH, bm, fs, cq, cr, ft, fu, n, fv int32
	var fw, cs, aI, aJ, bn, fx, ct, cu, cv, fy, cw, cx, cy, cz, fz, cA int32
	var fA, fB, cB, cC, cD, cE, fC, fD, fE, fF, fG, fH, J, fI, fJ, fK int32
	var cF, fL, f, fM, cG, fN, K, o, bo, fO, fP, aK, cH, fQ, fR, fS int32
	var fT, fU, fV, bp, fW, fX, fY, aL, z, bq, fZ, f0, f1, f2, f3, f4 int32
	var f5, V, f6, cI, f7, f8, W, f9, ga, cJ, gb, br, gc, gd, ge, gf int32
	var gg, bs, gh, gi, gj, X, cK, cL, gk, gl, gm, gn, gp, gq, gr, cM int32
	var gs, cN, gt, aM, aN, gu, cO, bt, gv, gw, A, gx, bu, cP, gy, cQ int32
	var cR, gz, gA, gB, gC, gD, gE, bv, gF, gG, gH, cS, cT, gI, cU, cV int32
	var aO, gJ, gK, gL, aP, gM, bw, gN, gO, gP, gQ, gR, Y, gS, gT, gU int32
	var p, cW, cX, gV, gW, gX, gY, gZ, g0, g1, L, g2, cY, bx, q, g3 int32
	var g4, cZ, c0, g5, i, g6, N, Z, g7, c1, g8, g9, ha, aa, hb, c2 int32
	var hc, hd, he, hf, hg, by, hh, ab, ac, hi, hj, hk, hl, hm, c3, hn int32
	var ad, ae, af, ho, hp, hq, hr, hs, ht, ag, hu, hv, hw, bz, hx, c4 int32
	var hy, aQ, aR, aS, hz, hA, hB, hC, hD, hE, bA, hF, hG, hH, c5, hI int32
	var bB, hJ, c6, hK, c7, hL, aT, aU, hM, bC, hN, hO, hP, hQ, hR, O int32
	var hS, hT, hU, hV, hW, hX, bD, aV, aW, aX, c8, c9, hY, hZ, h0, h1 int32
	var h2, h3, h4, bE, h5, h6, bF, da, h7, h8, h9, aY, aZ, bG, ia, db int32
	var dc, ib, ic, r, id, ie, dd, a0, a1, bH, ig, de, df, dg, ih, dh int32
	var di, dj, dk, ii, dl, ij, ik, dm, dn, do, dp, il, im, in, io, ip int32
	var iq, P, ir, is, it, dq, iu, j, iv, iw, dr, ds, ah, bI, bJ, ix int32
	var iy, iz, dt, ai, bK, bL, iA, a2, iB, iC, du, dv, bM, iD, dw, iE int32
	var iF, iG, iH, iI, dx, iJ, bN, iK, iL, iM, iN, iO, iP, iQ, bO, iR int32
	var dy, iS, iT, a3, iU, iV, dz, iW, dA, iX, dB, dC, iY, iZ, i0, i1 int32
	var i2, i3, dD, i4, i5, i6, dE, i7, dF, aj, i8, dG, i9, ja, jb, dH int32
	var c, jc, s, t, u, v, w, jd, je, jf, jg, jh, ji, Q, jj, jk int32
	var jl int32
	var jm, dI, dJ, d, jn, dK, jo, jp, ak, R, jq, a4, jr, a5, a6, a7 float64
	var a8, js, bP, al, am, dL, dM, dN, bQ, bR, dO, B, jt, bS, x float64
	_ = jn
	C = 0
	dP = m.G1
	if dP == 2 {
		goto x
	}
	an = l0
	ao = l1
	bT = C
	bU = C
	S = C
	dI = float64(0)
y:
	dZ = m.G1
	if dZ == 2 {
		goto z
	}
	g = C
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	T = bT
	k = bU
	d = dI
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	ap = an
	aq = ao
E:
	ea = m.G1
	bX = 0
	if base.B2i32(ea == bX)|base.B2i32(g == bX) != 0 {
		goto F
	}
	e = ap
G:
	eS = m.G1
	if eS == 0 {
		goto H
	}
	bf = aq
I:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	eW = m.G1
	if eW == 0 {
		c = e
		goto a
	}
	G = e
	h = bf
L:
	eX = m.G1
	if eX != 0 {
		goto M
	}
	ay = base.B2i32(h <= 0)
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	H = ay
	y = S
P:
	e1 = m.G1
	if e1 == 0 {
		goto Q
	}
	aA = G
	aB = h
	aC = H
R:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	f = aA
T:
	fM = m.G1
	if fM == 0 {
		goto U
	}
	K = f
	o = aB
	bo = aC
k:
	fO = m.G1
	fP = m.G1
	if fP != 0 {
		goto V
	}
	aK = base.B2i32(uint32(o) < 15)
W:
	if aK != 0 {
		goto X
	}
	cH = 1
Y:
	if cH != 0 {
		goto Z
	}
	c6 = K
aa:
	hK = m.G1
	if hK == 0 {
		goto ab
	}
	aT = c6
	aU = aK
ac:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	j = aT
ae:
	iv = m.G1
	if iv == 0 {
		goto af
	}
	ds = o
	dN = d
ag:
	ah = j
	bI = ds
	bJ = aU
	bQ = dN
ah:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	iz = m.G1
	if iz == 0 {
		c = ah
		goto a
	}
	dt = ah
	ai = bI
	bK = bJ
	bL = y
	bR = bQ
ak:
	iA = m.G1
	if iA == 0 {
		goto al
	}
	a2 = dt
	B = bR
am:
	iB = m.G1
	if iB == 0 {
		goto an
	}
	bM = a2
ao:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(g == 6) != 0 {
		goto ap
	}
	dF = bM
aq:
	aj = dF
ar:
	i8 = m.G1
	dG = 0
	if base.B2i32(i8 == dG)&base.B2i32(dG <= ai) != 0 {
		c = aj
		goto a
	}
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	dH = aj
at:
	c = dH
a:
	jc = m.G1
	if jc == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 28
	dT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jm = *(*float64)(unsafe.Add(a, uint32(D)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	an = dU
	ao = dY
	bT = dV
	bU = dW
	S = dX
	dI = jm
	goto y
b:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = w
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(Q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = v
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 28
	m.StepsLeft = b
	return 0
z:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	g = d5
	goto A
B:
	d7 = m.G0
	bV = d7 - 16
	m.G0 = bV
	dJ = *(*float64)(unsafe.Add(a, uint32(an+12)))
	T = base.F64_ne(dJ, float64(0))
	k = bV
	d = dJ
	goto C
D:
	if T != 0 {
		G = an
		h = ao
		goto L
	}
	if ao <= 0 {
		c = 1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bW
	d9 = *(*int32)(unsafe.Add(a, _consts[48]))
	ap = bW
	aq = d9
	goto E
F:
	a9 = 0
	eb = m.G1
	if eb == 2 {
		goto av
	}
	ba = ap
	ar = aq
	as = 4
	at = 20
	bY = a9
	bZ = a9
aw:
	em = m.G1
	if em == 2 {
		goto ax
	}
	bb = a9
ay:
	et = m.G1
	if et == 0 {
		goto az
	}
	au = ba
	av = bY
	bd = bZ
aA:
	ey = m.G1
	b1 = 0
	if base.B2i32(ey == b1)|base.B2i32(bb == b1) != 0 {
		goto aB
	}
	l = au
aC:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if l&3 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw&31 != 26 {
		goto f
	}
	if aw&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw & -131078
	b5 = aw
	b6 = b3
aE:
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(eE&64 == 0)
aF:
	if b9 != 0 {
		goto aG
	}
	ca = 1
aH:
	if ca != 0 {
		goto aI
	}
aJ:
	eH = m.G1
	if eH == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		s = ap
		t = aq
		u = T
		v = S
		x = d
		w = 0
		goto b
	}
	e = cg
	goto G
av:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 24
	ef = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+20))
	el = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = eg
	ar = el
	as = eh
	at = ei
	bY = ej
	bZ = ek
	goto aw
m:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cf
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cc
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bd
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	cg = 0
	goto l
ax:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bb = es
	goto ay
az:
	eu = m.G0
	bc = eu - 16
	m.G0 = bc
	b0 = 12
	ev = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+b0)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	au = ex
	av = bc
	bd = bc + b0
	goto aA
aB:
	b2 = 1
	m.StepsLeft = b - 1
	ez = Fn2812(m, au, ar, as, b2, at, bd)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b2 {
		cc = au
		cd = as
		ce = at
		cf = 0
		goto m
	}
	l = ez
	goto aC
aD:
	b7 = as
	b8 = at
	b9 = ar
	goto aF
f:
	ax = int32(uint32(b3-12) >> 2)
	be = 127
	eD = base.B2i32(uint32(ax) < uint32(be))
	if uint32(ax) < uint32(be) {
		goto aL
	}
	b4 = be
aM:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b4<<19 | 1610612736
	b5 = eD
	b6 = ax
	goto aE
aL:
	b4 = ax
	goto aM
aG:
	ca = eB
	goto aH
aI:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bb == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn2813(m, l)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eG = m.G1
	if eG == cb {
		cc = l
		cd = b7
		ce = b8
		cf = cb
		goto m
	}
	goto aO
aK:
	m.G0 = av + 16
	cg = l
	goto l
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = d
	if e == 0 {
		c = e
		goto a
	}
	if e&3 != 0 {
		c = e
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ch = eT & 8
	if ch != 0 {
		c = e
		goto a
	}
	bf = ch
	goto I
J:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eV = m.G1
	if eV == ci {
		s = e
		t = bf
		u = T
		v = S
		x = d
		w = ci
		goto b
	}
	goto K
M:
	ay = T
	goto N
O:
	if ay != 0 {
		dt = G
		ai = h
		bK = ay
		bL = S
		bR = d
		goto ak
	}
	U = k + 8
	cj = 2047
	bg = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & cj
	if bg != cj {
		goto aP
	}
g:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < az {
		goto aQ
	}
	e0 = base.I32_div_u_s(0-az, int32(3))
	ck = e0 ^ -1
aR:
	if 17-ck <= h {
		c = G
		goto a
	}
	H = az
	y = base.B2i32(base.F64_lt(d, float64(0)) == 0)
	goto P
aP:
	if bg != 0 {
		*(*int32)(unsafe.Add(a, uint32(U))) = bg - 1022
		goto g
	}
	if base.F64_eq(d, float64(0)) == 0 {
		m.StepsLeft = b - 1
		jn = Fn8140(m, base.F64_mul(d, float64(1.8446744073709552e+19)), U)
		a = m.M
		b = m.StepsLeft
		eZ = *(*int32)(unsafe.Add(a, uint32(U)))
		*(*int32)(unsafe.Add(a, uint32(U))) = eZ + -64
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto g
aQ:
	ck = int32(uint32(az) >> 2)
	goto aR
Q:
	if y != 0 {
		K = G
		o = h
		bo = H
		goto k
	}
	if 0 < H {
		goto aS
	}
	bh = int32(uint32(0-H) >> 2)
aT:
	cl = base.B2i32(bh <= h)
	if bh <= h {
		K = G
		o = h
		bo = cl
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cm
	e3 = *(*int32)(unsafe.Add(a, _consts[48]))
	aA = cm
	aB = e3
	aC = cl
	goto R
aS:
	e2 = base.I32_div_u_s(H, int32(3))
	bh = e2 ^ -1
	goto aT
S:
	bi = 0
	e5 = m.G1
	if e5 == 2 {
		goto aU
	}
	bj = aA
	aD = aB
	aE = 4
	aF = 20
	cn = bi
	co = bi
aV:
	fg = m.G1
	if fg == 2 {
		goto aW
	}
	bk = bi
aX:
	fn = m.G1
	if fn == 0 {
		goto aY
	}
	aG = bj
	aH = cn
	bm = co
aZ:
	fs = m.G1
	cq = 0
	if base.B2i32(fs == cq)|base.B2i32(bk == cq) != 0 {
		goto a0
	}
	n = aG
a1:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto a2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if n&3 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI&31 != 26 {
		goto h
	}
	if aI&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI & -131078
	cu = aI
	cv = cs
a3:
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cw = cu
	cx = cv
	cy = base.B2i32(fy&64 == 0)
a4:
	if cy != 0 {
		goto a5
	}
	cz = 1
a6:
	if cz != 0 {
		goto a7
	}
a8:
	fB = m.G1
	if fB == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		s = aA
		t = aB
		u = aC
		v = y
		x = d
		w = 2
		goto b
	}
	f = cF
	goto T
aU:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 24
	e9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	fb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bj = fa
	aD = ff
	aE = fb
	aF = fc
	cn = fd
	co = fe
	goto aV
o:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cE
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bm
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 24
	cF = 0
	goto n
aW:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bk = fm
	goto aX
aY:
	fo = m.G0
	bl = fo - 16
	m.G0 = bl
	cp = 12
	fp = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+cp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+328)))
	aG = fr
	aH = bl
	bm = bl + cp
	goto aZ
a0:
	cr = 1
	m.StepsLeft = b - 1
	ft = Fn2812(m, aG, aD, aE, cr, aF, bm)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cr {
		cB = aG
		cC = aE
		cD = aF
		cE = 0
		goto o
	}
	n = ft
	goto a1
a2:
	cw = aE
	cx = aF
	cy = aD
	goto a4
h:
	aJ = int32(uint32(cs-12) >> 2)
	bn = 127
	fx = base.B2i32(uint32(aJ) < uint32(bn))
	if uint32(aJ) < uint32(bn) {
		goto ba
	}
	ct = bn
bb:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ct<<19 | 1610612736
	cu = fx
	cv = aJ
	goto a3
ba:
	ct = aJ
	goto bb
a5:
	cz = fv
	goto a6
a7:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(bk == 1) != 0 {
		goto bc
	}
bd:
	goto a8
bc:
	m.StepsLeft = b - 1
	Fn2813(m, n)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fA = m.G1
	if fA == cA {
		cB = n
		cC = cw
		cD = cx
		cE = cA
		goto o
	}
	goto bd
a9:
	m.G0 = aH + 16
	cF = n
	goto n
U:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		c = f
		goto a
	}
	if f&3 != 0 {
		c = f
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fN = base.B2i32(cG&8 == 0)
	if cG&8 == 0 {
		ah = f
		bI = fN
		bJ = aC
		bQ = d
		goto ah
	}
	c = f
	goto a
V:
	aK = bo
	goto W
X:
	cH = fO
	goto Y
Z:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 3) != 0 {
		goto be
	}
	bB = K
bf:
	hJ = m.G1
	if hJ == 0 {
		c = bB
		goto a
	}
	c6 = bB
	goto aa
be:
	fR = m.G1
	if fR == 2 {
		goto bg
	}
	aL = K
	z = o
	bq = C
bh:
	fZ = m.G1
	if fZ == 2 {
		goto bi
	}
	V = C
bj:
	f6 = m.G1
	cI = 0
	if base.B2i32(f6 == cI)|base.B2i32(V == cI) != 0 {
		goto bk
	}
	W = aL
bl:
	f9 = m.G1
	ga = m.G1
	if ga != 0 {
		goto bm
	}
	cJ = base.B2i32(z+1073741824 < 0)
bn:
	if f9|cJ != 0 {
		goto bo
	}
	cV = 1
	aO = z<<(uint(cV)%32) | cV
bp:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(V == 2) != 0 {
		goto bq
	}
	aP = W
br:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(V == 3) != 0 {
		goto bs
	}
	c4 = aP
bt:
	hy = m.G1
	if hy == 0 {
		c5 = c4
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hI = m.G1
	if hI == 1 {
		s = K
		t = o
		u = aK
		v = y
		x = d
		w = 3
		goto b
	}
	bB = c5
	goto bf
bg:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bp)))
	fX = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aL = fW
	z = fY
	bq = fX
	goto bh
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = aS
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bq
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	c5 = 0
	goto p
bi:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	V = f5
	goto bj
bk:
	m.StepsLeft = b - 1
	f7 = Fn5242(m, aL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		aQ = aL
		aR = z
		aS = 0
		goto e
	}
	W = f7
	goto bl
bm:
	cJ = bq
	goto bn
bo:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(V == 1) != 0 {
		goto bu
	}
	cU = z
bv:
	aO = cU
	goto bp
bu:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bw
	}
	X = z
	cK = br
	cL = br
bx:
	gk = m.G1
	if gk == 2 {
		goto by
	}
	cM = br
bz:
	gs = m.G1
	if gs == 0 {
		goto bA
	}
	aM = cK
	aN = cL
bB:
	gu = m.G1
	cO = 0
	if base.B2i32(gu == cO)|base.B2i32(cM == cO) != 0 {
		goto bC
	}
	A = aM
bD:
	gx = m.G1
	if gx == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cT = 1
	gI = m.G1
	if gI == cT {
		aQ = W
		aR = z
		aS = cT
		goto e
	}
	cU = cS
	goto bv
bw:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bs)))
	gi = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	X = gh
	cK = gi
	cL = gj
	goto bx
bF:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = X
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aN
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 12
	cS = 0
	goto q
by:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cM = gr
	goto bz
bA:
	cN = X >> 31
	gt = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = gt
	aN = cN ^ X - cN
	goto bB
bC:
	bt = 1
	m.StepsLeft = b - 1
	gv = Fn1604(m, aM, bt, bt)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == bt {
		goto bF
	}
	A = gv
	goto bD
bE:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if bu&16384 != 0 {
		goto bG
	}
	gy = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aN
	cQ = bu
	cR = 1
bH:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cR
	if X < 0 {
		goto bI
	}
bJ:
	cS = A
	goto q
bG:
	cP = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	cQ = cP
	cR = aN
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ & -8193
	goto bJ
bq:
	m.StepsLeft = b - 1
	gK = Fn5241(m, W, aO, 3183)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aQ = W
		aR = aO
		aS = 2
		goto e
	}
	aP = gK
	goto br
bs:
	bw = 0
	dK = float64(0)
	gN = m.G1
	if gN == 2 {
		goto bK
	}
	p = aP
	cW = bw
	cX = bw
	ak = dK
	R = dK
bL:
	gV = m.G1
	if gV == 2 {
		goto bM
	}
	L = bw
bN:
	g2 = m.G1
	if g2 == 0 {
		goto bO
	}
	bx = cW
	q = cX
bP:
	g3 = m.G1
	if g3 == 0 {
		goto bQ
	}
	Z = bx
bR:
	g7 = m.G1
	c1 = 0
	if base.B2i32(g7 == c1)|base.B2i32(L == c1) != 0 {
		goto bS
	}
	a4 = ak
bT:
	g9 = m.G1
	if g9 == 0 {
		goto bU
	}
	aa = p
bV:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(L == 1) != 0 {
		goto bW
	}
	a5 = R
bX:
	hd = m.G1
	if hd != 0 {
		goto bY
	}
	a6 = base.F64_div(a4, a5)
bZ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(L == 2) != 0 {
		goto b0
	}
	by = aa
b1:
	hh = m.G1
	if hh == 0 {
		goto b2
	}
	ab = by
	ac = Z
	a7 = a6
	a8 = a5
r:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(L == 3) != 0 {
		goto b3
	}
	bP = a7
b4:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(L == 4) != 0 {
		goto b5
	}
	c3 = ab
b6:
	hn = m.G1
	if hn == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hx = m.G1
	if hx == 1 {
		aQ = aP
		aR = aO
		aS = 3
		goto e
	}
	c4 = bz
	goto bt
bK:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 28
	gR = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(Y)))
	gT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	jo = *(*float64)(unsafe.Add(a, uint32(Y)+20))
	jp = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	p = gS
	cW = gT
	cX = gU
	ak = jp
	R = jo
	goto bL
c:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = af
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(ag)+20)) = am
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 28
	bz = 0
	goto i
bM:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	L = g1
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bx = cY & 1
	q = cY
	goto bP
bQ:
	if bx == 0 {
		goto b8
	}
b9:
	i = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if i&1 != 0 {
		ab = p
		ac = i
		a7 = ak
		a8 = R
		goto r
	}
	if i == 0 {
		N = i
		goto d
	}
	if i&2 != 0 {
		N = i
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if g6&31 == 10 {
		ab = p
		ac = i
		a7 = ak
		a8 = R
		goto r
	}
	N = i
d:
	Z = N
	goto bR
b8:
	g4 = base.B2i32(q == 0)
	if q == 0 {
		N = g4
		goto d
	}
	cZ = q & 2
	if cZ != 0 {
		N = cZ
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	g5 = base.B2i32(c0&31 != 10)
	if c0&31 != 10 {
		N = g5
		goto d
	}
	goto b9
bS:
	m.StepsLeft = b - 1
	jq = Fn4471(m, q)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		ad = p
		ae = Z
		al = ak
		am = R
		af = 0
		goto c
	}
	a4 = jq
	goto bT
bU:
	ha = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aa = ha
	goto bV
bW:
	m.StepsLeft = b - 1
	jr = Fn4471(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hc = m.G1
	if hc == c2 {
		ad = aa
		ae = Z
		al = a4
		am = R
		af = c2
		goto c
	}
	a5 = jr
	goto bX
bY:
	a6 = a4
	goto bZ
b0:
	m.StepsLeft = b - 1
	hf = Fn4241(m, a6)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		ad = aa
		ae = Z
		al = a6
		am = a5
		af = 2
		goto c
	}
	by = hf
	goto b1
b2:
	bz = by
	goto i
b3:
	m.StepsLeft = b - 1
	js = Fn4295(m, q, ac)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		ad = ab
		ae = ac
		al = a7
		am = a8
		af = 3
		goto c
	}
	bP = js
	goto b4
b5:
	m.StepsLeft = b - 1
	hl = Fn4241(m, bP)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ad = ab
		ae = ac
		al = bP
		am = a8
		af = 4
		goto c
	}
	c3 = hl
	goto b6
b7:
	bz = c3
	goto i
ab:
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c7
	hL = *(*int32)(unsafe.Add(a, _consts[48]))
	aT = c7
	aU = hL
	goto ac
ad:
	bC = 0
	hN = m.G1
	if hN == 2 {
		goto ca
	}
	bD = aT
	aV = aU
	aW = 4
	aX = 20
	c8 = bC
	c9 = bC
cb:
	hY = m.G1
	if hY == 2 {
		goto cc
	}
	bE = bC
cd:
	h5 = m.G1
	if h5 == 0 {
		goto ce
	}
	aY = bD
	aZ = c8
	bG = c9
cf:
	ia = m.G1
	db = 0
	if base.B2i32(ia == db)|base.B2i32(bE == db) != 0 {
		goto cg
	}
	r = aY
ch:
	id = m.G1
	ie = m.G1
	if ie != 0 {
		goto ci
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if r&3 != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0&31 != 26 {
		goto j
	}
	if a0&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 & -131078
	df = a0
	dg = dd
cj:
	ih = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	dh = df
	di = dg
	dj = base.B2i32(ih&64 == 0)
ck:
	if dj != 0 {
		goto cl
	}
	dk = 1
cm:
	if dk != 0 {
		goto cn
	}
co:
	ik = m.G1
	if ik == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iu = m.G1
	if iu == 1 {
		s = aT
		t = o
		u = aU
		v = y
		x = d
		w = 4
		goto b
	}
	j = dq
	goto ae
ca:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 24
	hR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(O)))
	hT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(O)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bD = hS
	aV = hX
	aW = hT
	aX = hU
	c8 = hV
	c9 = hW
	goto cb
t:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = dp
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dm
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bG
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 24
	dq = 0
	goto s
cc:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	bE = h4
	goto cd
ce:
	h6 = m.G0
	bF = h6 - 16
	m.G0 = bF
	da = 12
	h7 = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+da)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+328)))
	aY = h9
	aZ = bF
	bG = bF + da
	goto cf
cg:
	dc = 1
	m.StepsLeft = b - 1
	ib = Fn2812(m, aY, aV, aW, dc, aX, bG)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == dc {
		dm = aY
		dn = aW
		do = aX
		dp = 0
		goto t
	}
	r = ib
	goto ch
ci:
	dh = aW
	di = aX
	dj = aV
	goto ck
j:
	a1 = int32(uint32(dd-12) >> 2)
	bH = 127
	ig = base.B2i32(uint32(a1) < uint32(bH))
	if uint32(a1) < uint32(bH) {
		goto cq
	}
	de = bH
cr:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = de<<19 | 1610612736
	df = ig
	dg = a1
	goto cj
cq:
	de = a1
	goto cr
cl:
	dk = id
	goto cm
cn:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(bE == 1) != 0 {
		goto cs
	}
ct:
	goto co
cs:
	m.StepsLeft = b - 1
	Fn2813(m, r)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ij = m.G1
	if ij == dl {
		dm = r
		dn = dh
		do = di
		dp = dl
		goto t
	}
	goto ct
cp:
	m.G0 = aZ + 16
	dq = r
	goto s
af:
	m.StepsLeft = b - 1
	dL = Fn8150(m, float64(10), base.F64_convert_i32_u(o))
	a = m.M
	b = m.StepsLeft
	dM = base.F64_div(base.F64_ceil(base.F64_mul(dL, d)), dL)
	*(*float64)(unsafe.Add(a, uint32(j+12))) = dM
	if j == 0 {
		c = j
		goto a
	}
	if j&3 != 0 {
		c = j
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dr = iw & 8
	if dr != 0 {
		c = j
		goto a
	}
	ds = dr
	dN = dM
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn6784(m, ah)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		s = ah
		t = bI
		u = bJ
		v = y
		x = bQ
		w = 5
		goto b
	}
	goto aj
al:
	dO = base.F64_ceil(bR)
	a2 = base.B2i32(base.F64_lt(dO, float64(1.073741824e+09)) == 0)
	B = dO
	goto am
an:
	if a2 != 0 {
		dv = a2
		goto u
	}
	iC = base.B2i32(base.F64_ge(B, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(B, float64(-1.073741824e+09)) == 0 {
		dv = iC
		goto u
	}
	du = 1
	aj = base.I32_trunc_sat_f64_s(B)<<(uint(du)%32) | du
	goto ar
u:
	bM = dv
	goto ao
ap:
	dw = 0
	iE = m.G1
	if iE == 2 {
		goto cu
	}
	bS = B
	bN = dw
cv:
	iK = m.G1
	if iK == 2 {
		goto cw
	}
	bO = dw
cx:
	iR = m.G1
	dy = 0
	if base.B2i32(iR == dy)|base.B2i32(bO == dy) != 0 {
		goto cy
	}
	a3 = bN
cz:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(bO == 1) != 0 {
		goto cA
	}
	dA = a3
cB:
	iX = m.G1
	if iX == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i7 = m.G1
	if i7 == 1 {
		s = bM
		t = ai
		u = bK
		v = bL
		x = B
		w = 6
		goto b
	}
	dF = dE
	goto aq
cu:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iI)))
	jt = *(*float64)(unsafe.Add(a, uint32(dx)))
	iJ = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	bS = jt
	bN = iJ
	goto cv
w:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dC
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*float64)(unsafe.Add(a, uint32(dD))) = bS
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dB
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	dE = 0
	goto v
cw:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	bO = iQ
	goto cx
cy:
	m.StepsLeft = b - 1
	iS = Fn1649(m, bS)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		dB = bN
		dC = 0
		goto w
	}
	a3 = iS
	goto cz
cA:
	m.StepsLeft = b - 1
	iV = Fn1619(m, a3)
	a = m.M
	b = m.StepsLeft
	dz = 1
	iW = m.G1
	if iW == dz {
		dB = a3
		dC = dz
		goto w
	}
	dA = iV
	goto cB
cC:
	dE = dA
	goto v
as:
	m.StepsLeft = b - 1
	ja = Fn4268(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		s = aj
		t = ai
		u = bK
		v = bL
		x = B
		w = 7
		goto b
	}
	dH = ja
	goto at
au:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn4268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, dX, dY, dZ, d0, d1, Q, d2, d3, d4, d5, c, t, bi, ci, d6 int32
	var d7, d8, d9, ea, eb, ec, d, ed, k, ee, ef, cj, ao, ck, R, bj int32
	var eg, cl, eh, ei, bk, ej, ap, cm, ek, cn, S, bl, el, em, co, en int32
	var bm, eo, bn, bo, ep, eq, er, bp, es, aq, cp, et, cq, ar, bq, eu int32
	var ev, ew, br, ex, cr, cs, ct, T, ey, as, ez, at, bs, U, cu, cv int32
	var eA, bt, eB, bu, au, cw, cx, cy, av, bv, bw, bx, eC, by, eD, eE int32
	var eF, eG, eH, bz, eI, eJ, eK, V, cz, cA, eL, eM, eN, eO, eP, eQ int32
	var eR, cB, eS, cC, eT, aw, ax, eU, cD, bA, eV, eW, x, eX, bB, cE int32
	var eY, cF, cG, eZ, e0, e1, e2, e3, e4, bC, e5, e6, e7, cH, e8, bD int32
	var e9, F, cI, G, bE, fa, fb, bF, cJ, cK, bG, cL, cM, bH, W, ay int32
	var fc, bI, fd, fe, ff, fg, fh, bJ, fi, fj, fk, X, cN, cO, fl, fm int32
	var fn, fo, fp, fq, fr, cP, fs, cQ, ft, az, aA, fu, cR, bK, fv, fw int32
	var y, fx, bL, cS, fy, cT, cU, fz, fA, fB, fC, fD, fE, bM, fF, fG int32
	var fH, cV, fI, bN, fJ, aB, Y, Z, aa, fK, fL, aC, fM, fN, fO, H int32
	var bO, z, aD, fP, aE, fQ, aF, cW, cX, cY, fR, aG, bP, bQ, fS, fT int32
	var fU, ab, bR, bS, fV, bT, aH, aI, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var aJ, f4, f5, f6, f7, f8, f9, ga, bU, gb, cZ, gc, gd, I, ge, gf int32
	var gg, gh, c0, gi, c1, gj, c2, c3, gk, gl, gm, gn, gp, c4, gq, gr int32
	var gs, gt, gu, c5, gv, bV, gw, J, aK, K, bW, gx, aL, gy, bX, gz int32
	var gA, gB, gC, gD, aM, gE, gF, gG, gH, L, A, c6, c7, gI, gJ, gK int32
	var gL, gM, gN, gO, ac, gP, gQ, c8, n, aN, gR, c9, gS, da, gT, gU int32
	var bY, gV, p, gW, ad, gX, gY, gZ, g0, db, g1, bZ, g2, ae, g3, aO int32
	var aP, g4, g5, g6, g7, g8, aQ, g9, dc, ha, hb, dd, b0, hc, aR, aS int32
	var aT, aU, hd, he, hf, hg, hh, hi, aV, hj, hk, hl, de, hm, aW, hn int32
	var b1, ho, hp, hq, hr, hs, aX, ht, hu, hv, hw, N, B, df, dg, hx int32
	var hy, hz, hA, hB, hC, hD, af, hE, hF, dh, o, aY, hG, di, hH, dj int32
	var hI, hJ, b2, hK, q, hL, ag, hM, hN, hO, hP, dk, hQ, b3, hR, ah int32
	var hS, aZ, a0, hT, hU, hV, hW, hX, a1, hY, dl, hZ, h0, dm, b4, h1 int32
	var a2, a3, a4, a5, h2, h3, h4, h5, h6, h7, a6, h8, h9, ia, dn, ib int32
	var do, l, a7, r, s, ic, dp, id, ai, dq, ie, ig, ih, b5, ii, dr int32
	var ij, a8, ik, b6, il, im, in, io, ip, iq, ds, ir, is, a9, b7, it int32
	var iu, iv, iw, ix, iy, iz, iA, dt, iB, iC, du, iD, iE, iF, iG, iH int32
	var iI, iJ, dv, iK, iL, iM, dw, iN, dx, u, iO, iP, iQ, O, iR, ba int32
	var iS, dy, dz, dA, dB, dC, b8, bb, iT, b9, iU, iV, iW, iX, iY, ca int32
	var iZ, i0, i1, aj, dD, dE, i2, i3, i4, i5, i6, i7, i8, dF, i9, dG int32
	var ja, bc, bd, jb, dH, cb, jc, jd, C, je, cc, dI, jf, dJ, dK, jg int32
	var jh, ji, jj, jk, jl, cd, jm, jn, jo, dL, jp, ce, jq, dM, be, jr int32
	var js, jt, ju, jv, jw, jx, jy, bf, jz, jA, jB, jC, jD, jE, jF, cf int32
	var jG, dN, jH, jI, P, jJ, jK, jL, jM, dO, jN, dP, jO, dQ, dR, jP int32
	var jQ, jR, jS, jT, dS, jU, jV, jW, jX, jY, dT, jZ, dU, cg, j0, e int32
	var f, g, h, i, j1, j2, j3, j4, j5, j6, ak, j7, j8, j9 int32
	var ka, v, dV, bg, ch, dW, al, D, am, E, an, w, j float64
	_ = eA
	bh = 0
	dX = m.G1
	if dX == 2 {
		goto x
	}
	c = l0
	t = l1
	bi = bh
	ci = bh
	v = float64(0)
y:
	d6 = m.G1
	if d6 == 2 {
		goto z
	}
	d = bh
A:
	ed = m.G1
	if ed != 0 {
		goto B
	}
	k = c & 1
C:
	ee = m.G1
	if ee == 0 {
		goto D
	}
	R = t
	bj = bi
E:
	eg = m.G1
	cl = 0
	if base.B2i32(eg == cl)|base.B2i32(d == cl) != 0 {
		goto F
	}
	bk = bj
G:
	ej = m.G1
	if ej == 0 {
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
	ek = m.G1
	if ek == 0 {
		goto I
	}
	S = ap
	bl = cm
	bg = v
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bm = bl
L:
	eo = m.G1
	if eo == 0 {
		ct = S
		T = bm
		D = bg
		goto M
	}
	bn = S
	bo = bm
	ch = bg
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bp = bo
P:
	es = m.G1
	if es != 0 {
		goto Q
	}
	dW = base.F64_convert_i32_s(bp)
R:
	aq = bn
	cp = bp
	al = dW
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	ar = aq
	bq = cp
U:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	br = bq
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	cs = ar
Y:
	ct = cs
	T = br
	D = al
M:
	ey = m.G1
	if ey != 0 {
		goto Z
	}
	as = base.B2i32(T&1 == 0)
aa:
	ez = m.G1
	if ez == 0 {
		goto ab
	}
	av = c
	bv = as
	bw = T
	bx = k
ac:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	bD = av
ae:
	e9 = m.G1
	if e9 == 0 {
		goto af
	}
	F = bD
	cI = bv
	G = bw
	bE = bx
ag:
	fa = m.G1
	if fa == 0 {
		goto ah
	}
	bH = F
	W = cI
	ay = bE
ai:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bN = bH
ak:
	fJ = m.G1
	if fJ == 0 {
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
	fK = m.G1
	if fK == 0 {
		goto al
	}
	aC = aB
am:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fO = m.G1
	if fO == 0 {
		goto ap
	}
	H = aC
	bO = Y
	z = Z
	aD = aa
	E = am
i:
	fP = m.G1
	if fP != 0 {
		goto aq
	}
	aE = H & 2
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	aG = H
	bP = aE
	bQ = aD
at:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	ab = aG
	bR = bP
	bS = bQ
ax:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	aH = bR
	aI = bS
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bV = ab
aB:
	gw = m.G1
	if gw == 0 {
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
	gx = m.G1
	if gx != 0 {
		goto aC
	}
	aL = 0
aD:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aW = aK
aF:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	do = J
aH:
	l = do
	a7 = aW
	r = K
	s = aL
	w = an
e:
	ic = m.G1
	dp = 1
	id = m.G1
	if id != 0 {
		goto aI
	}
	ai = base.B2i32(l&dp == 0)
aJ:
	if ai != 0 {
		goto aK
	}
	dq = dp
aL:
	if dq != 0 {
		goto aM
	}
	dr = ai
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	b6 = dr
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dx = b6
aR:
	u = dx
b:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	O = r
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	ba = l
aV:
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	b8 = ba
	bb = O
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ce = b8
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	dM = ce
	be = bb
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dU = be
a3:
	cg = dU
k:
	j0 = m.G1
	if j0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ka = *(*float64)(unsafe.Add(a, uint32(Q)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = d2
	t = d5
	bi = d3
	ci = d4
	v = ka
	goto y
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = i
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(ak)+16)) = j
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 24
	m.StepsLeft = b
	return 0
z:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	d = ec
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
	ef = base.B2i32(c == 0)
	if c == 0 {
		aB = c
		Y = t
		Z = ef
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
	eh = Fn4262(m, 10, R)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = c
		f = R
		g = bj
		h = k
		j = v
		i = 0
		goto a
	}
	bk = eh
	goto G
I:
	dV = float64(4)
	cn = base.B2i32(c < 2)
	if c < 2 {
		aq = ap
		cp = cn
		al = dV
		goto S
	}
	S = 0 - ap
	bl = cn
	bg = dV
	goto J
K:
	m.StepsLeft = b - 1
	em = Fn4262(m, 10, S)
	a = m.M
	b = m.StepsLeft
	co = 1
	en = m.G1
	if en == co {
		e = c
		f = S
		g = bl
		h = k
		j = bg
		i = co
		goto a
	}
	bm = em
	goto L
O:
	m.StepsLeft = b - 1
	eq = Fn1691(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = c
		f = bn
		g = bo
		h = k
		j = ch
		i = 2
		goto a
	}
	bp = eq
	goto P
Q:
	dW = ch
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
	ev = Fn4262(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = c
		f = ar
		g = bq
		h = k
		j = al
		i = 3
		goto a
	}
	br = ev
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
	eA = base.B2i32(U < at)
	if U < at {
		goto a5
	}
	bt = cv
a6:
	eB = base.I32_rem_s(bt, cu)
	bu = bt - eB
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
	eD = m.G1
	if eD == 2 {
		goto ba
	}
	V = av
	cz = by
	cA = by
bb:
	eL = m.G1
	if eL == 2 {
		goto bc
	}
	cB = by
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
	aw = cz
	ax = cA
bf:
	eU = m.G1
	cD = 0
	if base.B2i32(eU == cD)|base.B2i32(cB == cD) != 0 {
		goto bg
	}
	x = aw
bh:
	eX = m.G1
	if eX == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e8 = m.G1
	if e8 == 1 {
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
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bz)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	V = eI
	cz = eJ
	cA = eK
	goto bb
bj:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ax
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	cH = 0
	goto l
bc:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cB = eR
	goto bd
be:
	cC = V >> 31
	eT = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = eT
	ax = cC ^ V - cC
	goto bf
bg:
	bA = 1
	m.StepsLeft = b - 1
	eV = Fn1604(m, aw, bA, bA)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bA {
		goto bj
	}
	x = eV
	goto bh
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB&16384 != 0 {
		goto bk
	}
	eY = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ax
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
	fb = base.B2i32(0 <= F)
	if 0 <= F {
		J = F
		aK = fb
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
	fd = m.G1
	if fd == 2 {
		goto bo
	}
	X = W
	cN = bI
	cO = bI
bp:
	fl = m.G1
	if fl == 2 {
		goto bq
	}
	cP = bI
br:
	fs = m.G1
	if fs == 0 {
		goto bs
	}
	az = cN
	aA = cO
bt:
	fu = m.G1
	cR = 0
	if base.B2i32(fu == cR)|base.B2i32(cP == cR) != 0 {
		goto bu
	}
	y = az
bv:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fI = m.G1
	if fI == 1 {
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
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fj = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	X = fi
	cN = fj
	cO = fk
	goto bp
bx:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	cV = 0
	goto m
bq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cP = fr
	goto br
bs:
	cQ = X >> 31
	ft = *(*int32)(unsafe.Add(a, _consts[11]))
	az = ft
	aA = cQ ^ X - cQ
	goto bt
bu:
	bK = 1
	m.StepsLeft = b - 1
	fv = Fn1604(m, az, bK, bK)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bK {
		goto bx
	}
	y = fv
	goto bv
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if bL&16384 != 0 {
		goto by
	}
	fy = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aA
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
	fL = *(*int32)(unsafe.Add(a, _consts[46]))
	aC = fL
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16819254, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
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
	fR = *(*int32)(unsafe.Add(a, _consts[46]))
	aG = fR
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
	Fn2345(m, aG, 16819254, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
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
	fX = m.G1
	if fX == 2 {
		goto bE
	}
	aJ = ab
bF:
	f4 = m.G1
	if f4 == 2 {
		goto bG
	}
	bU = 0
bH:
	gb = m.G1
	cZ = 0
	if base.B2i32(gb == cZ)|base.B2i32(bU == cZ) != 0 {
		goto bI
	}
	I = aJ
bJ:
	ge = m.G1
	if ge == 0 {
		goto bK
	}
bL:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bU == 1) != 0 {
		goto bM
	}
	c1 = I
bN:
	gj = m.G1
	if gj == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gv = m.G1
	if gv == 1 {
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
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aJ = f3
	goto bF
o:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = c3
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + c4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = c2
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + c4
	c5 = 0
	goto n
bG:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bU = ga
	goto bH
bI:
	m.StepsLeft = b - 1
	gc = Fn1616(m, aJ)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		c2 = aJ
		c3 = 0
		goto o
	}
	I = gc
	goto bJ
bK:
	gf = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = gf ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gh = Fn1619(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gi = m.G1
	if gi == c0 {
		c2 = I
		c3 = c0
		goto o
	}
	c1 = gh
	goto bN
bO:
	c5 = c1
	goto n
aC:
	aL = bW
	goto aD
aE:
	bX = 0
	gz = m.G1
	if gz == 2 {
		goto bP
	}
	L = K
	A = 3
	c6 = bX
	c7 = bX
bQ:
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	ac = bX
bS:
	gP = m.G1
	if gP == 0 {
		goto bT
	}
	n = c6
	aN = c7
bU:
	gR = m.G1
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
	gW = m.G1
	if gW != 0 {
		goto bZ
	}
	ad = base.B2i32(p == 0)
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
b2:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ac == 1) != 0 {
		goto b3
	}
	bZ = p
b4:
	g2 = m.G1
	if g2 == 0 {
		b0 = bZ
		goto p
	}
	ae = bZ
g:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
	aO = ae
	aP = A
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ac == 2) != 0 {
		goto b7
	}
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aQ = aO
ca:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ac == 3) != 0 {
		goto cb
	}
	dd = aQ
cc:
	b0 = dd
p:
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
		e = J
		f = aK
		g = K
		h = aL
		j = an
		i = 9
		goto a
	}
	aW = de
	goto aF
bP:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	gF = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = gE
	A = gH
	c6 = gF
	c7 = gG
	goto bQ
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aU
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	de = 0
	goto q
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ac = gO
	goto bS
bT:
	gQ = m.G0
	c8 = gQ - 16
	m.G0 = c8
	n = c8
	aN = base.B2i32(L&1 == 0)
	goto bU
bV:
	c9 = gR
	goto bW
bX:
	gS = m.G1
	da = 0
	if base.B2i32(gS == da)|base.B2i32(ac == da) != 0 {
		goto ce
	}
	bY = L
cf:
	gV = m.G1
	if gV == 0 {
		b0 = bY
		goto p
	}
	p = bY
	goto bY
ce:
	m.StepsLeft = b - 1
	gT = Fn4272(m, L, A)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aR = L
		aS = A
		aT = aN
		aU = 0
		goto c
	}
	bY = gT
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
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if gY&31 != 10 {
		ae = p
		goto g
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g0 = Fn1664(m, p, A)
	a = m.M
	b = m.StepsLeft
	db = 1
	g1 = m.G1
	if g1 == db {
		aR = p
		aS = A
		aT = ad
		aU = db
		goto c
	}
	bZ = g0
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aO = n + 12
	aP = n + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4236(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aR = aO
		aS = aP
		aT = ad
		aU = 2
		goto c
	}
	goto b8
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = g8
	goto ca
cb:
	dc = 1
	m.StepsLeft = b - 1
	ha = Fn6978(m, aQ, 45, dc, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == dc {
		aR = aQ
		aS = aP
		aT = ad
		aU = 3
		goto c
	}
	dd = ha
	goto cc
cd:
	m.G0 = n + 16
	de = b0
	goto q
aG:
	b1 = 0
	ho = m.G1
	if ho == 2 {
		goto cg
	}
	N = J
	B = aW
	df = b1
	dg = b1
ch:
	hx = m.G1
	if hx == 2 {
		goto ci
	}
	af = b1
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	o = df
	aY = dg
cl:
	hG = m.G1
	if aY != 0 {
		goto cm
	}
	di = 1
cn:
	if di != 0 {
		goto co
	}
	q = N
cp:
	hL = m.G1
	if hL != 0 {
		goto cq
	}
	ag = base.B2i32(q == 0)
cr:
	hM = m.G1
	if hM == 0 {
		goto cs
	}
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(af == 1) != 0 {
		goto cu
	}
	b3 = q
cv:
	hR = m.G1
	if hR == 0 {
		b4 = b3
		goto r
	}
	ah = b3
h:
	hS = m.G1
	if hS == 0 {
		goto cw
	}
	aZ = ah
	a0 = B
cx:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(af == 2) != 0 {
		goto cy
	}
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	a1 = aZ
cB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(af == 3) != 0 {
		goto cC
	}
	dm = a1
cD:
	b4 = dm
r:
	h1 = m.G1
	if h1 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		e = J
		f = aW
		g = K
		h = aL
		j = an
		i = 10
		goto a
	}
	do = dn
	goto aH
cg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aX)))
	hu = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	N = ht
	B = hw
	df = hu
	dg = hv
	goto ch
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = a5
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dn = 0
	goto s
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	af = hD
	goto cj
ck:
	hF = m.G0
	dh = hF - 16
	m.G0 = dh
	o = dh
	aY = base.B2i32(N&1 == 0)
	goto cl
cm:
	di = hG
	goto cn
co:
	hH = m.G1
	dj = 0
	if base.B2i32(hH == dj)|base.B2i32(af == dj) != 0 {
		goto cF
	}
	b2 = N
cG:
	hK = m.G1
	if hK == 0 {
		b4 = b2
		goto r
	}
	q = b2
	goto cp
cF:
	m.StepsLeft = b - 1
	hI = Fn4271(m, N, B)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		a2 = N
		a3 = B
		a4 = aY
		a5 = 0
		goto d
	}
	b2 = hI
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
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 10 {
		ah = q
		goto h
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn1659(m, q, B)
	a = m.M
	b = m.StepsLeft
	dk = 1
	hQ = m.G1
	if hQ == dk {
		a2 = q
		a3 = B
		a4 = ag
		a5 = dk
		goto d
	}
	b3 = hP
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	aZ = o + 12
	a0 = o + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4236(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		a2 = aZ
		a3 = a0
		a4 = ag
		a5 = 2
		goto d
	}
	goto cz
cA:
	hW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = hX
	goto cB
cC:
	dl = 1
	m.StepsLeft = b - 1
	hZ = Fn6978(m, a1, 43, dl, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == dl {
		a2 = a1
		a3 = a0
		a4 = ag
		a5 = 3
		goto d
	}
	dm = hZ
	goto cD
cE:
	m.G0 = o + 16
	dn = b4
	goto s
aI:
	ai = a7
	goto aJ
aK:
	dq = ic
	goto aL
aM:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b5 = ai
cI:
	ii = m.G1
	if ii == 0 {
		u = b5
		goto b
	}
	dr = b5
	goto aN
cH:
	m.StepsLeft = b - 1
	ig = Fn4265(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = l
		f = ai
		g = r
		h = s
		j = w
		i = 11
		goto a
	}
	b5 = ig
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
	ik = *(*int32)(unsafe.Add(a, uint32(l)))
	if ik&31 != 10 {
		u = a8
		goto b
	}
	b6 = a8
	goto aP
aQ:
	im = m.G1
	if im == 2 {
		goto cJ
	}
	a9 = l
	b7 = r
cK:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto cL
	}
	dt = 0
cM:
	if base.B2i32(it == 0)|base.B2i32(dt == 0) != 0 {
		goto cN
	}
	du = a9
cO:
	iD = m.G1
	if iD == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		e = l
		f = b6
		g = r
		h = s
		j = w
		i = 12
		goto a
	}
	dx = dw
	goto aR
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 8
	iq = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(ds)))
	is = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	a9 = ir
	b7 = is
	goto cK
cQ:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = a9
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = b7
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	dw = 0
	goto t
cL:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dt = iA
	goto cM
cN:
	m.StepsLeft = b - 1
	iB = Fn1669(m, a9, b7, 47)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cQ
	}
	du = iB
	goto cO
cP:
	dw = du
	goto t
aS:
	m.StepsLeft = b - 1
	iP = Fn4266(m, u, r)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = l
		f = u
		g = r
		h = s
		j = w
		i = 13
		goto a
	}
	O = iP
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
		dM = ba
		be = O
		goto a1
	}
	dy = 0
	dz = O >> 1
	dA = dy - dz
	dB = base.B2i32(dz == -1073741824)
	if dB != dy {
		b8 = dB
		bb = dA
		goto aX
	}
	dC = 1
	m.StepsLeft = b
	return dA<<(uint(dC)%32) | dC
aY:
	b9 = 0
	iU = m.G1
	if iU == 2 {
		goto cR
	}
	aj = bb
	dD = b9
	dE = b9
cS:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	dF = b9
cU:
	i9 = m.G1
	if i9 == 0 {
		goto cV
	}
	bc = dD
	bd = dE
cW:
	jb = m.G1
	dH = 0
	if base.B2i32(jb == dH)|base.B2i32(dF == dH) != 0 {
		goto cX
	}
	C = bc
cY:
	je = m.G1
	if je == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		e = b8
		f = u
		g = bb
		h = s
		j = w
		i = 14
		goto a
	}
	ce = dL
	goto aZ
cR:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	i0 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aj = iZ
	dD = i0
	dE = i1
	goto cS
c0:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = bd
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	dL = 0
	goto u
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dF = i8
	goto cU
cV:
	dG = aj >> 31
	ja = *(*int32)(unsafe.Add(a, _consts[11]))
	bc = ja
	bd = dG ^ aj - dG
	goto cW
cX:
	cb = 1
	m.StepsLeft = b - 1
	jc = Fn1604(m, bc, cb, cb)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == cb {
		goto c0
	}
	C = jc
	goto cY
cZ:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if cc&16384 != 0 {
		goto c1
	}
	jf = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bd
	dJ = cc
	dK = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dK
	if aj < 0 {
		goto c3
	}
c4:
	dL = C
	goto u
c1:
	dI = cc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	dJ = dI
	dK = bd
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ce
a2:
	js = m.G1
	if js == 2 {
		goto c5
	}
	bf = be
c6:
	jz = m.G1
	if jz == 2 {
		goto c7
	}
	cf = 0
c8:
	jG = m.G1
	dN = 0
	if base.B2i32(jG == dN)|base.B2i32(cf == dN) != 0 {
		goto c9
	}
	P = bf
da:
	jJ = m.G1
	if jJ == 0 {
		goto db
	}
dc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cf == 1) != 0 {
		goto dd
	}
	dP = P
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jZ = m.G1
	if jZ == 1 {
		e = dM
		f = u
		g = be
		h = s
		j = w
		i = 15
		goto a
	}
	dU = dT
	goto a3
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bf = jy
	goto c6
w:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dR
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + dS
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dQ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + dS
	dT = 0
	goto v
c7:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cf = jF
	goto c8
c9:
	m.StepsLeft = b - 1
	jH = Fn1616(m, bf)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		dQ = bf
		dR = 0
		goto w
	}
	P = jH
	goto da
db:
	jK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jK ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jM = Fn1619(m, P)
	a = m.M
	b = m.StepsLeft
	dO = 1
	jN = m.G1
	if jN == dO {
		dQ = P
		dR = dO
		goto w
	}
	dP = jM
	goto de
df:
	dT = dP
	goto v
a4:
	m.StepsLeft = b
	return cg
}
func Fn4301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, d9, ea, eb, ec, ed, L, ee, ef, eg, eh, C, z, b0, b1, ei int32
	var ej, ek, el, em, en, eo, f, ep, eq, b2, am, d, er, V, es, b3 int32
	var b4, W, p, an, et, b5, ao, eu, b6, a7, ev, ew, ex, ey, ez, a8 int32
	var eA, eB, eC, X, b7, b8, eD, eE, eF, eG, eH, eI, eJ, b9, eK, ca int32
	var eL, ap, aq, eM, cb, a9, eN, eO, D, eP, ba, cc, eQ, cd, ce, eR int32
	var eS, eT, eU, eV, eW, bb, eX, eY, eZ, cf, e0, Y, e1, cg, e2, e3 int32
	var e4, e5, e6, ch, e7, e8, ar, ci, e9, fa, fb, fc, fd, fe, ff, cj int32
	var fg, fh, as, at, fi, ck, fj, fk, cl, fl, fm, fn, fo, fp, fq, fr int32
	var cm, fs, ft, fu, cn, co, fv, bc, fw, Z, bd, fx, au, aa, be, av int32
	var aw, ab, ac, bf, fy, cp, fz, fA, fB, fC, fD, cq, fE, fF, ax, cr int32
	var fG, fH, fI, fJ, fK, fL, fM, cs, fN, fO, ay, az, fP, ct, fQ, fR int32
	var cu, fS, fT, fU, fV, fW, fX, fY, cv, fZ, f0, f1, cw, f2, bg, f3 int32
	var E, h, cx, f4, aA, f5, cy, f6, F, f7, aB, f8, bh, f9, ga, gb int32
	var gc, gd, bi, ge, gf, gg, ad, cz, cA, gh, gi, gj, gk, gl, gm, gn int32
	var cB, gp, cC, gq, aC, aD, gr, cD, bj, gs, gt, G, gu, bk, cE, gv int32
	var cF, cG, gw, gx, gy, gz, gA, gB, bl, gC, gD, gE, cH, gF, ae, gG int32
	var gH, gI, bm, gJ, aE, H, gK, bn, cI, cJ, bo, cK, cL, cM, cN, bp int32
	var aF, cO, cP, cQ, bq, aG, cR, cS, br, cT, cU, aH, cV, cW, cX, cY int32
	var aI, bs, gL, gM, cZ, c0, bt, gN, c1, gO, gP, gQ, gR, gS, c2, gT int32
	var bu, gU, gV, gW, gX, gY, gZ, g0, bv, g1, c3, g2, g3, aJ, g4, g5 int32
	var c4, g6, c5, g7, c6, c7, g8, g9, ha, hb, hc, hd, c8, he, hf, hg int32
	var c9, hh, da, bw, hi, db, hj, aK, aL, hk, bx, hl, hm, hn, ho, hp int32
	var N, hq, hr, hs, ht, hu, hv, by, aM, aN, aO, dc, dd, hw, hx, hy int32
	var hz, hA, hB, hC, bz, hD, hE, bA, de, hF, hG, hH, aP, aQ, bB, hI int32
	var df, dg, hJ, hK, A, hL, hM, dh, aR, aS, bC, hN, di, dj, dk, hO int32
	var dl, dm, dn, do, hP, dp, hQ, hR, dq, dr, ds, dt, hS, hT, hU, hV int32
	var hW, hX, O, hY, hZ, h0, du, h1, r, h2, aT, h3, dv, h4, bD, bE int32
	var h5, h6, aU, h7, h8, af, ag, h9, dw, ia, ib, ic, id, ie, dx, ig int32
	var ih, aV, dy, ii, ij, ik, il, im, in, io, dz, ip, iq, aW, aX, ir int32
	var dA, is, it, dB, iu, iv, iw, ix, iy, iz, iA, dC, iB, iC, iD, dD int32
	var iE, bF, iF, ah, ai, P, iG, aY, Q, iH, iI, iJ, iK, iL, aj, iM int32
	var dE, iN, iO, bG, iP, s, I, dF, iQ, aZ, iR, bH, iS, iT, iU, dG int32
	var u, v, t, iV, bI, bJ, bK, iW, dH, iX, iY, iZ, i0, i1, i2, i3 int32
	var dI, i4, i5, i6, i7, i8, i9, ja, dJ, jb, jc, bL, jd, dK, dL, je int32
	var jf, jg, jh, ji, jj, jk, dM, jl, jm, jn, jo, jp, jq, jr, i, j int32
	var k, l, js, jt, ju, jv, jw, jx, R, jy, jz, jA int32
	var dN, jB, jC, c, e, g, w, dO, dP, ak, dQ, a0, a1, a2, a3, dR float64
	var a4, dS, dT, bM, dU, dV, bN, dW, q, B, jD, bO, J, K, S, T float64
	var x, y, bP, bQ, n, o float64
	var al, bR, U, dX, dY, dZ, d0, bS, d1, d2, d3, bT, bU, bV, d4, d5 int64
	var bW, bX, a5, bY, d6, bZ, d7, d8 int64
	a6 = 0
	dN = float64(0)
	d9 = m.G1
	if d9 == 2 {
		goto x
	}
	C = l0
	z = l1
	b0 = a6
	b1 = a6
	c = dN
	e = dN
y:
	ei = m.G1
	if ei == 2 {
		goto z
	}
	f = a6
A:
	ep = m.G1
	if ep == 0 {
		goto B
	}
	am = b0
	d = b1
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	V = am
E:
	es = m.G1
	if es == 0 {
		goto F
	}
	W = C
	p = z
	an = V
G:
	et = m.G1
	if et == 0 {
		goto H
	}
	ao = an
I:
	eu = m.G1
	b6 = 0
	if base.B2i32(eu == b6)|base.B2i32(f == b6) != 0 {
		goto J
	}
	Y = W
K:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bc = ao
M:
	fw = m.G1
	if fw == 0 {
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
	fx = m.G1
	if fx == 0 {
		goto N
	}
	ab = Z
	ac = p
	bf = bd
O:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	bg = bf
Q:
	f3 = m.G1
	if f3 == 0 {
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
	f4 = m.G1
	if f4 != 0 {
		goto S
	}
	aA = base.B2i32(h == 0)
T:
	f5 = m.G1
	if f5 == 0 {
		goto U
	}
	F = aA
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	aB = E
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	ae = aB
Z:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	bm = F
ab:
	gJ = m.G1
	if gJ == 0 {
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
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aI = aE
	bs = h
	q = c
	B = e
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	bt = aI
ag:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	da = bt
ai:
	bw = da
aj:
	hi = m.G1
	if hi == 0 {
		goto ak
	}
	aK = bw
	aL = bs
al:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
	r = aK
an:
	h2 = m.G1
	if h2 == 0 {
		goto ao
	}
	aT = aL
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bE = aT
ar:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aU = bE
d:
	h7 = m.G1
	if h7 == 0 {
		goto au
	}
	af = r
	ag = aU
av:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	bF = H
ax:
	iF = m.G1
	if iF == 0 {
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
	iG = m.G1
	if iG == 0 {
		goto ay
	}
	aY = ah
	Q = ai
az:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	iJ = m.G1
	if iJ == 0 {
		goto aC
	}
	aj = aY
aD:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	bG = P
aF:
	iP = m.G1
	if iP == 0 {
		u = aj
		v = Q
		t = bG
		x = J
		y = K
		goto b
	}
	s = aj
	I = Q
	dF = bG
	S = J
	T = K
aG:
	iQ = m.G1
	if iQ == 0 {
		goto aH
	}
	bH = dF
aI:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
	dG = bH
aK:
	u = s
	v = I
	t = dG
	x = S
	y = T
b:
	iV = m.G1
	if iV == 0 {
		goto aL
	}
	bI = u
	bJ = v
	bK = t
	bP = x
	bQ = y
h:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	jr = m.G1
	if jr == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 32
	ed = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jB = *(*float64)(unsafe.Add(a, uint32(L)+16))
	jC = *(*float64)(unsafe.Add(a, uint32(L)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = ee
	z = eh
	b0 = ef
	b1 = eg
	c = jB
	e = jC
	goto y
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = l
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = o
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 32
	m.StepsLeft = b
	return 0
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	f = eo
	goto A
B:
	eq = m.G0
	b2 = eq - 16
	m.G0 = b2
	am = base.B2i32(C&1 == 0)
	d = b2
	goto C
D:
	if am != 0 {
		s = C
		I = z
		dF = am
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
	ev = m.G1
	if ev == 2 {
		goto aP
	}
	X = 1073741824
	b7 = a7
	b8 = a7
aQ:
	eD = m.G1
	if eD == 2 {
		goto aR
	}
	b9 = a7
aS:
	eK = m.G1
	if eK == 0 {
		goto aT
	}
	ap = b7
	aq = b8
aU:
	eM = m.G1
	cb = 0
	if base.B2i32(eM == cb)|base.B2i32(b9 == cb) != 0 {
		goto aV
	}
	D = ap
aW:
	eP = m.G1
	if eP == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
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
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(a8)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	X = eA
	b7 = eB
	b8 = eC
	goto aQ
aY:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	cf = 0
	goto i
aR:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b9 = eJ
	goto aS
aT:
	ca = X >> 31
	eL = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = eL
	aq = ca ^ X - ca
	goto aU
aV:
	a9 = 1
	m.StepsLeft = b - 1
	eN = Fn1604(m, ap, a9, a9)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == a9 {
		goto aY
	}
	D = eN
	goto aW
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if ba&16384 != 0 {
		goto aZ
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aq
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
	e2 = m.G1
	if e2 == 2 {
		goto a3
	}
	ar = 1
	ci = cg
a4:
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	cj = cg
a6:
	fg = m.G1
	if fg == 0 {
		goto a7
	}
	at = ci
a8:
	fi = m.G1
	ck = 0
	if base.B2i32(fi == ck)|base.B2i32(cj == ck) != 0 {
		goto a9
	}
	cl = ar
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	co = 1
	fv = m.G1
	if fv == co {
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
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 8
	e6 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ar = e7
	ci = e8
	goto a4
bc:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = at
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cn = 0
	goto j
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cj = ff
	goto a6
a7:
	fh = m.G0
	as = fh - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	at = as
	goto a8
a9:
	m.StepsLeft = b - 1
	fj = Fn1416(m, 2, at)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bc
	}
	cl = fj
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
	fz = m.G1
	if fz == 2 {
		goto bf
	}
	ax = ab
	cr = cp
bg:
	fG = m.G1
	if fG == 2 {
		goto bh
	}
	cs = cp
bi:
	fN = m.G1
	if fN == 0 {
		goto bj
	}
	az = cr
bk:
	fP = m.G1
	ct = 0
	if base.B2i32(fP == ct)|base.B2i32(cs == ct) != 0 {
		goto bl
	}
	cu = ax
bm:
	fS = m.G1
	if fS == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f2 = m.G1
	if f2 == 1 {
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
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cq)))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ax = fE
	cr = fF
	goto bg
bo:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ax
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cw = 0
	goto l
bh:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cs = fM
	goto bi
bj:
	fO = m.G0
	ay = fO - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	az = ay
	goto bk
bl:
	m.StepsLeft = b - 1
	fQ = Fn1416(m, 2, az)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bo
	}
	cu = fQ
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
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = f6&31 - 4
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
	f9 = m.G1
	if f9 == 2 {
		goto bp
	}
	ad = aB
	cz = bh
	cA = bh
bq:
	gh = m.G1
	if gh == 2 {
		goto br
	}
	cB = bh
bs:
	gp = m.G1
	if gp == 0 {
		goto bt
	}
	aC = cz
	aD = cA
bu:
	gr = m.G1
	cD = 0
	if base.B2i32(gr == cD)|base.B2i32(cB == cD) != 0 {
		goto bv
	}
	G = aC
bw:
	gu = m.G1
	if gu == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gF = m.G1
	if gF == 1 {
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
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	gf = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ad = ge
	cz = gf
	cA = gg
	goto bq
by:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aD
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	cH = 0
	goto m
br:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cB = gn
	goto bs
bt:
	cC = ad >> 31
	gq = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = gq
	aD = cC ^ ad - cC
	goto bu
bv:
	bj = 1
	m.StepsLeft = b - 1
	gs = Fn1604(m, aC, bj, bj)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == bj {
		goto by
	}
	G = gs
	goto bw
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if bk&16384 != 0 {
		goto bz
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = aD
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
	gH = Fn1674(m, ae, h)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = ae
		j = h
		k = F
		n = c
		o = e
		l = 4
		goto a
	}
	bm = gH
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
	dO = base.F64_mul(w, g)
	ak = base.F64_div(dO, dO)
c:
	cV = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cV != 0 {
		goto bF
	}
	dQ = w
bG:
	if cI != 0 {
		goto bH
	}
	a0 = w
bI:
	a1 = base.F64_div(base.F64_sub(w, a0), g)
	d8 = base.I64_reinterpret_f64(a1)
	cW = base.I32_wrap_i64(int64(uint64(d8)>>52)) & 2047
	if uint32(cW) <= 1074 {
		goto bJ
	}
	dT = a1
bK:
	bM = dT
bL:
	cX = base.F64_lt(base.F64_mul(g, a0), float64(0))
	if cX != 0 {
		goto bM
	}
	dU = bM
bN:
	if cX != 0 {
		goto bO
	}
	dV = math.Float64frombits(uint64(0x8000000000000000))
bP:
	cY = cV
	bN = dU
	dW = base.F64_add(a0, dV)
bQ:
	aI = base.B2i32(base.F64_lt(bN, float64(1.073741824e+09)) == 0)
	bs = cY
	q = bN
	B = dW
	goto ae
bD:
	cY = bn
	bN = g
	dW = g
	goto bQ
bE:
	dX = U << 1
	if uint64(dX) <= uint64(bR) {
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
	if bR == dX {
		goto bY
	}
	dP = w
bZ:
	ak = dP
	goto c
bY:
	dP = base.F64_mul(w, float64(0))
	goto bZ
bS:
	cL = 0
	dY = U << 12
	if 0 <= dY {
		goto b0
	}
	bp = cL
b1:
	aF = bp
	bS = U << (uint(base.I64_extend_i32_u(1-bp)) % 64)
	goto bT
b0:
	dZ = dY
	cM = cL
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM - 1
	d0 = dZ << 1
	if 0 <= d0 {
		dZ = d0
		cM = cN
		goto b2
	}
	bp = cN
	goto b1
bU:
	cO = 0
	d1 = al << 12
	if 0 <= d1 {
		goto b3
	}
	bq = cO
b4:
	aG = bq
	bT = al << (uint(base.I64_extend_i32_u(1-bq)) % 64)
	goto bV
b3:
	d2 = d1
	cP = cO
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cP - 1
	d3 = d2 << 1
	if 0 <= d3 {
		d2 = d3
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
		d4 = bU
		goto p
	}
	if bV != 0 {
		d4 = bV
		goto p
	}
	ak = base.F64_mul(w, float64(0))
	goto c
b7:
	bW = d5
	br = aG
	goto bX
p:
	d5 = d4 << 1
	cS = cR - 1
	if aG < cS {
		bU = d5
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
	d7 = int64(uint64(bZ) >> (uint(base.I64_extend_i32_u(1-aH)) % 64))
cb:
	ak = base.F64_reinterpret_i64(d7 | U&int64(-9223372036854775807-1))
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
	d6 = bY << 1
	if uint64(bY) < 2251799813685248 {
		bY = d6
		cT = cU
		goto cc
	}
	bZ = d6
	aH = cU
	goto b9
ca:
	d7 = bZ - 4503599627370496 | base.I64_extend_i32_u(aH)<<52
	goto cb
bF:
	dQ = ak
	goto bG
bH:
	a0 = dQ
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
	dR = base.F64_add(a2, a3)
	if base.F64_le(a3, float64(-0.5)) == 0 {
		a4 = dR
		goto q
	}
	a4 = base.F64_add(dR, float64(1))
q:
	if d8 < 0 {
		goto cf
	}
	dS = a4
cg:
	dT = dS
	goto bK
cd:
	bM = base.F64_mul(a1, float64(0))
	goto bL
ce:
	a4 = base.F64_add(base.F64_add(a2, a3), float64(-1))
	goto q
cf:
	dS = base.F64_neg(a4)
	goto cg
bM:
	dU = base.F64_add(bM, float64(-1))
	goto bN
bO:
	dV = g
	goto bP
af:
	if aI != 0 {
		c0 = aI
		goto r
	}
	gM = base.B2i32(base.F64_ge(q, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(q, float64(-1.073741824e+09)) == 0 {
		c0 = gM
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
	gO = m.G1
	if gO == 2 {
		goto ch
	}
	bO = q
	bu = c1
ci:
	gU = m.G1
	if gU == 2 {
		goto cj
	}
	bv = c1
ck:
	g1 = m.G1
	c3 = 0
	if base.B2i32(g1 == c3)|base.B2i32(bv == c3) != 0 {
		goto cl
	}
	aJ = bu
cm:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(bv == 1) != 0 {
		goto cn
	}
	c5 = aJ
co:
	g7 = m.G1
	if g7 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hh = m.G1
	if hh == 1 {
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
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gS)))
	jD = *(*float64)(unsafe.Add(a, uint32(c2)))
	gT = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bO = jD
	bu = gT
	goto ci
t:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = c7
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*float64)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 12
	c9 = 0
	goto s
cj:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bv = g0
	goto ck
cl:
	m.StepsLeft = b - 1
	g2 = Fn1649(m, bO)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		c6 = bu
		c7 = 0
		goto t
	}
	aJ = g2
	goto cm
cn:
	m.StepsLeft = b - 1
	g5 = Fn1619(m, aJ)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	g6 = m.G1
	if g6 == c4 {
		c6 = aJ
		c7 = c4
		goto t
	}
	c5 = g5
	goto co
cp:
	c9 = c5
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	hj = *(*int32)(unsafe.Add(a, _consts[48]))
	aK = db
	aL = hj
	goto al
am:
	bx = 0
	hl = m.G1
	if hl == 2 {
		goto cq
	}
	by = aK
	aM = aL
	aN = 4
	aO = 20
	dc = bx
	dd = bx
cr:
	hw = m.G1
	if hw == 2 {
		goto cs
	}
	bz = bx
ct:
	hD = m.G1
	if hD == 0 {
		goto cu
	}
	aP = by
	aQ = dc
	bB = dd
cv:
	hI = m.G1
	df = 0
	if base.B2i32(hI == df)|base.B2i32(bz == df) != 0 {
		goto cw
	}
	A = aP
cx:
	hL = m.G1
	hM = m.G1
	if hM != 0 {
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
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	dl = dj
	dm = dk
	dn = base.B2i32(hO&64 == 0)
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
	hR = m.G1
	if hR == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h1 = m.G1
	if h1 == 1 {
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
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(N)))
	hr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = hq
	aM = hv
	aN = hr
	aO = hs
	dc = ht
	dd = hu
	goto cr
v:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = dt
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bB
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
	du = 0
	goto u
cs:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	bz = hC
	goto ct
cu:
	hE = m.G0
	bA = hE - 16
	m.G0 = bA
	de = 12
	hF = *(*int32)(unsafe.Add(a, uint32(by+28)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+de)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG+328)))
	aP = hH
	aQ = bA
	bB = bA + de
	goto cv
cw:
	dg = 1
	m.StepsLeft = b - 1
	hJ = Fn2812(m, aP, aM, aN, dg, aO, bB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dg {
		dq = aP
		dr = aN
		ds = aO
		dt = 0
		goto v
	}
	A = hJ
	goto cx
cy:
	dl = aN
	dm = aO
	dn = aM
	goto cA
f:
	aS = int32(uint32(dh-12) >> 2)
	bC = 127
	hN = base.B2i32(uint32(aS) < uint32(bC))
	if uint32(aS) < uint32(bC) {
		goto cG
	}
	di = bC
cH:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = di<<19 | 1610612736
	dj = hN
	dk = aS
	goto cz
cG:
	di = aS
	goto cH
cB:
	do = hL
	goto cC
cD:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bz == 1) != 0 {
		goto cI
	}
cJ:
	goto cE
cI:
	m.StepsLeft = b - 1
	Fn2813(m, A)
	a = m.M
	b = m.StepsLeft
	dp = 1
	hQ = m.G1
	if hQ == dp {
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
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bD = h4 & 8
	if bD != 0 {
		aU = bD
		goto d
	}
	bE = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6784(m, r)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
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
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = h8
	ag = r
	goto av
aw:
	dw = 0
	ia = m.G1
	if ia == 2 {
		goto cK
	}
	aV = ag
	dy = dw
cL:
	ii = m.G1
	if ii == 2 {
		goto cM
	}
	dz = dw
cN:
	ip = m.G1
	if ip == 0 {
		goto cO
	}
	aX = dy
cP:
	ir = m.G1
	dA = 0
	if base.B2i32(ir == dA)|base.B2i32(dz == dA) != 0 {
		goto cQ
	}
	dB = aV
cR:
	iu = m.G1
	if iu == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iE = m.G1
	if iE == 1 {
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
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dx)))
	ih = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aV = ig
	dy = ih
	goto cL
cT:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aV
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aX
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	dD = 0
	goto w
cM:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dz = io
	goto cN
cO:
	iq = m.G0
	aW = iq - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	aX = aW
	goto cP
cQ:
	m.StepsLeft = b - 1
	is = Fn1416(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cT
	}
	dB = is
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
	m.StepsLeft = b - 1
	Fn4236(m, aY, Q)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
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
	iK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = iL
	goto aD
aE:
	dE = 1
	m.StepsLeft = b - 1
	iN = Fn6978(m, aj, 3713, dE, d)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == dE {
		i = aj
		j = Q
		k = P
		n = J
		o = K
		l = 10
		goto a
	}
	bG = iN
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
	iR = *(*int32)(unsafe.Add(a, uint32(s)))
	if iR&31 != 10 {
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
	iT = Fn1674(m, s, I)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		i = s
		j = I
		k = bH
		n = S
		o = T
		l = 11
		goto a
	}
	dG = iT
	goto aK
aL:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
aM:
	dH = 0
	iX = m.G1
	if iX == 2 {
		goto cU
	}
	dI = dH
cV:
	i4 = m.G1
	if i4 == 2 {
		goto cW
	}
	dJ = dH
cX:
	jb = m.G1
	if jb == 0 {
		goto cY
	}
	bL = dI
cZ:
	jd = m.G1
	dK = 0
	if base.B2i32(jd == dK)|base.B2i32(dJ == dK) != 0 {
		goto c0
	}
c1:
	jf = m.G1
	if jf == 0 {
		goto c2
	}
c3:
	jq = m.G1
	if jq == 1 {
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
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dI = i3
	goto cV
c4:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = dL
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + dM
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = bL
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + dM
	goto c3
cW:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	dJ = ja
	goto cX
cY:
	jc = *(*int32)(unsafe.Add(a, _consts[49]))
	bL = jc
	goto cZ
c0:
	dL = 0
	m.StepsLeft = b - 1
	Fn2345(m, bL, 16921984, dL)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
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
func Fn4563(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var d, f, ap, aq, W, ar, E, F, as, bg, bh, bi, bj, bk, bl, bm int32
	var e, bn, bo, at, bp, au, bq, av, aw, ax, ay, br, X, az, bs, Y int32
	var t, o, Z, bt, aA, bu, bv, c, bw, aB, aa, bx, by, aC, bz, q int32
	var bA, bB, bC, bD, ab, bE, aD, aE, bF, K, p, bG, L, bH, bI, N int32
	var bJ, bK, bL, bM, r, bN, bO, bP, bQ, u, bR, bS, O, bT, P, bU int32
	var bV, aF, bW, z, bX, A, bY, ac, G, bZ, b0, b1, ad, ae, aG, af int32
	var ag, ah, Q, ai, B, b2, b3, b4, v, b5, b6, aH, b7, b8, aj, b9 int32
	var ak, aI, aJ, al, ca, cb, H, C, D, cc, aK, R, y, cd, aL, ce int32
	var am, aM, S, T, cf, cg, ch, aN, ci, aO, aP, cj, U, an, aQ, aR int32
	var ao, I, J, ck, cl, aS, cm, aT, V, aU, aV, cn, co, cp, aW, aX int32
	var aY, cq, cr, cs, g, h, i, j, k, l, n, ct, cu, cv, cw, cx int32
	var cy, w, cz, cA, cB int32
	var aZ, a0, a1 int64
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	d = l0
	f = l1
	ap = x
	aq = x
	W = x
	ar = x
	E = x
	F = x
	as = x
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	e = x
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	Y = ap
	t = aq
	o = ar
	Z = as
l:
	bt = m.G1
	aA = 0
	if base.B2i32(bt == aA)|base.B2i32(e == aA) != 0 {
		goto m
	}
	c = W
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	aa = Y
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	q = aa
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	ab = F
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	K = E
	p = ab
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	L = K
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	N = L
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
E:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	r = q
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
I:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	u = N
K:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	O = t
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	P = O
O:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	aF = P
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	z = aF
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	Q = f
	ai = r
	B = z
V:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	v = ai
X:
	b5 = m.G1
	if b5 == 0 {
		goto Y
	}
Z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	aj = Q
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	al = aj
ad:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	H = al
	C = v
	D = B
b:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	R = H
	y = C
ah:
	cd = m.G1
	if cd == 0 {
		goto ai
	}
	S = R
	T = D
aj:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	aO = S
	aP = T
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	aQ = aO
	aR = aP
ap:
	ao = aQ
	I = y
	J = aR
d:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto aq
	}
	aS = d + 88
	cm = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cm << 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	V = aT
	aU = base.B2i32(I&256 == 0)
ar:
	if aU != 0 {
		goto as
	}
	aV = 1
at:
	if aV != 0 {
		goto au
	}
av:
	cp = m.G1
	if cp == 0 {
		goto aw
	}
	aW = V
	aX = I
	aY = J
ax:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = a7
	f = bf
	ap = a8
	aq = a9
	W = ba
	ar = bb
	E = bc
	F = bd
	as = be
	goto h
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
	m.StepsLeft = b
	return
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	e = bm
	goto j
k:
	bo = m.G0
	at = bo - 48
	m.G0 = at
	if f != 0 {
		goto aB
	}
	au = 0
aC:
	bq = m.G0
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	if av != 0 {
		X = av
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bq-16)+12)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if ay == ax {
		X = ax
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	X = br
e:
	az = X + 312
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	Y = az
	t = au
	o = at
	Z = bs
	goto l
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(d+236)))
	au = base.B2i32(bp != 0)
	goto aC
m:
	m.StepsLeft = b - 1
	bu = Fn2944(m, 32)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = f
		h = Y
		i = t
		j = W
		k = E
		l = F
		n = 0
		goto a
	}
	c = bu
	goto n
o:
	aB = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	aa = aB
	goto p
q:
	m.StepsLeft = b - 1
	by = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bz = m.G1
	if bz == aC {
		g = f
		h = aa
		i = t
		j = c
		k = E
		l = F
		n = aC
		goto a
	}
	q = by
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 34359738368
	goto t
u:
	m.StepsLeft = b - 1
	bC = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		g = f
		h = q
		i = t
		j = c
		k = E
		l = F
		n = 2
		goto a
	}
	ab = bC
	goto v
w:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	aE = d + 241
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	K = base.B2i32(bF&1 == aD)
	p = aE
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
	Fn4557(m, d, 16964447, L)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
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
	bL = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = f
		h = q
		i = t
		j = c
		k = N
		l = p
		n = 4
		goto a
	}
	r = bL
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 34359738368
	goto I
J:
	m.StepsLeft = b - 1
	bP = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = f
		h = r
		i = t
		j = c
		k = N
		l = p
		n = 5
		goto a
	}
	u = bP
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = base.B2i32(bS&1 == 0)
	goto M
N:
	if O != 0 {
		aF = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 15422
	P = o + 16
	goto O
P:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16964447, P)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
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
	z = Z & -3
	goto T
U:
	if f == 0 {
		goto aD
	}
	A = 0
	bY = *(*int32)(unsafe.Add(a, uint32(d+236)))
	ac = base.B2i32(bY == A) & base.B2i32(z != A)
	G = *(*int32)(unsafe.Add(a, uint32(d+148)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bZ != 45 {
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if b0 != 101 {
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	ad = base.B2i32(b1 != 0)
	ae = ad & ac
	if ae != 0 {
		af = ae
		ag = A
		ah = ad
		goto c
	}
	H = ae
	C = A
	D = ad
	goto b
c:
	Q = af
	ai = ag
	B = ah
	goto V
aD:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	if z != 0 {
		af = f
		ag = r
		ah = z
		goto c
	}
	H = f
	C = 0
	D = z
	goto b
f:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	aG = base.B2i32(ac == 0)
	if ac == 0 {
		H = aG
		C = A
		D = G
		goto b
	}
	af = aG
	ag = A
	ah = G
	goto c
W:
	m.StepsLeft = b - 1
	b3 = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = Q
		h = ai
		i = B
		j = c
		k = u
		l = p
		n = 7
		goto a
	}
	v = b3
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 34359738368
	goto Z
aa:
	aH = 8
	m.StepsLeft = b - 1
	b7 = Fn2889(m, aH, 4)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = Q
		h = v
		i = B
		j = c
		k = u
		l = p
		n = aH
		goto a
	}
	aj = b7
	goto ab
ac:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	aJ = base.B2i32(aI&1 == ak)
	if aI&1 == ak {
		H = aJ
		C = v
		D = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = 15431
	al = aJ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16964447, o)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = al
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
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d+240))))
	R = aK & 16384
	y = aK
	goto ah
ai:
	if R != 0 {
		aO = R
		aP = D
		goto an
	}
	aL = d + 92
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	am = ce << 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = am
	aM = base.B2i32(y&256 == 0)
	if y&256 == 0 {
		ao = am
		I = y
		J = aM
		goto d
	}
	S = am
	T = aM
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4558(m, d, S, 16935626, 694)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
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
	aN = d + 240
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	ao = aN
	I = ci
	J = T
	goto d
ao:
	U = d + 96
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if an != 0 {
		aW = U
		aX = y
		aY = an
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 1
	aQ = U
	aR = an
	goto ap
aq:
	V = ao
	aU = J
	goto ar
as:
	aV = ck
	goto at
au:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 11) != 0 {
		goto aE
	}
aF:
	goto av
aE:
	m.StepsLeft = b - 1
	Fn4558(m, d, V, 16935645, 15437)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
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
	m.StepsLeft = b - 1
	Fn2365(m, 16833128, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = aW
		h = aX
		i = aY
		j = c
		k = u
		l = p
		n = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dq, fZ, f0, f1, f2, f3, E, f4, f5, f6, f7, f8, f9, ga, F, t int32
	var r, c, s, R, dr, gb, gc, gd, ge, gf, gg, gh, e, gi, bZ, gj int32
	var ds, gk, dt, gl, du, gm, gn, dv, dw, dx, a4, Y, gp, dy, dz, gq int32
	var gr, gs, gt, gu, b0, gv, gw, x, dA, gx, gy, gz, gA, gB, gC, gD int32
	var ae, gE, b1, gF, gG, dB, dC, b2, gH, dD, gI, gJ, dE, gK, gL, af int32
	var gM, gN, dF, gO, gP, gQ, gR, gS, gT, gU, gV, gW, dG, gX, gY, dH int32
	var gZ, aH, aI, g0, g1, g2, g3, g4, g5, b3, g6, g7, g8, g9, ha, dI int32
	var hb, hc, hd, he, hf, b4, hg, hh, y, dJ, hi, hj, hk, hl, hm, hn int32
	var ho, ag, hp, b5, hq, hr, dK, dL, b6, hs, dM, ht, hu, dN, hv, hw int32
	var ah, hx, hy, dO, hz, hA, hB, hC, hD, hE, hF, hG, hH, dP, hI, hJ int32
	var dQ, hK, aJ, aK, hL, hM, hN, hO, hP, hQ, b7, hR, hS, hT, dR, hU int32
	var hV, dS, hW, hX, hY, hZ, h0, b8, h1, h2, z, dT, h3, h4, h5, h6 int32
	var h7, h8, h9, ai, ia, b9, ib, ic, dU, dV, ca, id, dW, ie, ig, dX int32
	var ih, ii, aj, ij, ik, dY, il, im, in, io, ip, iq, ir, is, it, dZ int32
	var iu, iv, d0, iw, aL, aM, ix, iy, iz, iA, iB, iC, cb, iD, iE, iF int32
	var iG, iH, iI, d1, iJ, iK, iL, iM, iN, cc, iO, iP, A, d2, iQ, iR int32
	var iS, iT, iU, iV, iW, ak, iX, cd, iY, iZ, d3, d4, ce, i0, d5, i1 int32
	var i2, d6, i3, i4, al, i5, i6, d7, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, d8, jg, jh, d9, ji, aN, aO, jj, jk, jl, jm, jn, jo, cf, jp int32
	var jq, jr, js, jt, ju, a5, jv, jw, jx, jy, jz, a6, jA, jB, jC, ea int32
	var eb, ec, jD, jE, jF, jG, jH, jI, jJ, cg, jK, jL, ch, ed, jM, a7 int32
	var a8, ci, jN, ee, jO, jP, S, jQ, cj, jR, jS, jT, ef, jU, jV, eg int32
	var eh, ei, jW, jX, jY, jZ, j0, j1, a9, j2, j3, j4, ej, j5, ck, j6 int32
	var d, T, j7, cl, j8, j9, ek, ka, el, ba, kb, em, kc, kd, ke, kf int32
	var kg, en, kh, ki, aP, eo, kj, kk, kl, km, kn, ko, kp, cm, kq, bb int32
	var kr, ep, eq, er, es, et, cn, bc, ks, eu, kt, ku, co, kv, bd, ev int32
	var kw, kx, ew, ky, ex, kz, ey, ez, eA, kA, kB, kC, kD, kE, kF, eB int32
	var kG, kH, kI, be, kJ, cp, kK, eC, kL, kM, kN, kO, kP, eD, kQ, kR int32
	var aQ, eE, kS, kT, kU, kV, kW, kX, kY, cq, kZ, bf, k0, eF, eG, eH int32
	var eI, eJ, cr, bg, k1, eK, k2, k3, cs, k4, bh, eL, k5, k6, eM, k7 int32
	var eN, k8, eO, eP, eQ, k9, la, lb, lc, ld, le, eR, lf, lg, lh, bi int32
	var li, eS, U, V, N, lj, bj, lk, ll, eT, bk, bl, eU, eV, bm, eW int32
	var bn, eX, eY, eZ, bo, e0, ct, cu, e1, e2, e3, bp, e4, am, O, e5 int32
	var cv, cw, e6, cx, lm, e7, bq, br, e8, e9, bs, fa, bt, fb, fc, fd int32
	var bu, fe, cy, cz, ff, fg, fh, bv, fi, an, P, fj, cA, cB, fk, cC int32
	var ln, bw, bx, ao, by, ap, aq, lo, lp, lq, bz, lr, ls, lt, aR, bA int32
	var lu, lv, lw, cD, lx, W, C, bB, Q, B, aS, ly, lz, lA, D, lB int32
	var lC, lD, G, lE, fl, lF, lG, lH, lI, lJ, cE, lK, lL, lM, ar, aT int32
	var fm, lN, lO, lP, lQ, lR, lS, lT, bC, lU, fn, lV, bD, fo, lW, fp int32
	var lX, lY, cF, lZ, H, l6, bE, l7, l8, l9, ma, fq, mb, cG, mc, as int32
	var md, me, mf, fr, mg, cH, cI, cJ, mh, mi, mj, mk, ml, mm, cK, mn int32
	var mo, mp, bF, mq, at, mr, fs, ms, mt, mu, mv, mw, cL, mx, my, mz int32
	var au, aU, ft, mA, mB, mC, mD, mE, mF, mG, bG, mH, fu, mI, bH, fv int32
	var mJ, fw, mK, mL, cM, mM, I, mN, bI, mO, mP, mQ, mR, fx, mS, cN int32
	var mT, av, mU, mV, mW, fy, mX, cO, cP, cQ, mY, mZ, m0, m1, m2, m3 int32
	var cR, m4, m5, m6, bJ, m7, bK, m8, m9, na, aV, nb, fz, nc, nd, ne int32
	var nf, ng, cS, nh, ni, nj, aw, aW, fA, nk, nl, nm, nn, no, np, nq int32
	var bL, nr, fB, ns, bM, fC, nt, fD, nu, nv, cT, nw, J, nx, bN, ny int32
	var nz, nA, nB, fE, nC, cU, nD, ax, nE, nF, nG, fF, nH, cV, cW, cX int32
	var nI, nJ, nK, nL, nM, nN, cY, nO, nP, nQ, bO, nR, aX, nS, fG, nT int32
	var nU, nV, nW, nX, cZ, nY, nZ, n0, ay, aY, fH, n1, n2, n3, n4, n5 int32
	var n6, n7, bP, n8, fI, n9, bQ, fJ, oa, fK, ob, oc, c0, od, K, oe int32
	var bR, of, og, oh, oi, fL, oj, c1, ok, az, ol, om, on, fM, oo, c2 int32
	var c3, c4, op, oq, or, os, ot, ou, c5, ov, ow, ox, bS, oy, bT, oz int32
	var oA, oB, fN, fO, c6, fP, c7, fQ, fR, oC, fS, aA, oD, bU, fT, oE int32
	var oF, oG, fU, oH, f, g, h, i, j, k, l, n, oI, oJ, oK, oL int32
	var oM, oN, L, oO, oP, oQ int32
	var c8, oR, oS, oT, aB, X, Z, oU, aa, oV, oW, c9, da, oX, db, dc float64
	var fV, oY, aZ, aC, a0, oZ, ab, o0, o1, dd, de, o2, df, dg, fW, o3 float64
	var a1, aD, aE, o4, ac, o5, o6, dh, di, o7, dj, dk, fX, o8, a2, aF float64
	var bV, bW, o9, ad, pa, pb, dl, dm, pc, dn, do, fY, pd, a3, aG, bX float64
	var bY, pe, dp, u, v, w, o, p, q float64
	dq = 0
	c8 = float64(0)
	fZ = m.G1
	if fZ == 2 {
		goto O
	}
	F = l0
	t = l1
	r = l2
	c = l3
	s = l4
	R = l5
	dr = dq
	aB = c8
	X = c8
	Z = c8
P:
	gb = m.G1
	if gb == 2 {
		goto Q
	}
	e = dq
R:
	gi = m.G1
	if gi != 0 {
		goto S
	}
	bZ = base.B2i32(t == 0)
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	Y = bZ
V:
	gp = m.G1
	dy = 0
	if base.B2i32(gp == dy)|base.B2i32(e == dy) != 0 {
		goto W
	}
	a0 = aB
X:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	aE = Z
Z:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
	bV = X
ab:
	iH = m.G1
	if iH != 0 {
		goto ac
	}
	bW = base.F64_mul(a0, bV)
ad:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
	bX = bV
af:
	jt = m.G1
	if jt == 0 {
		goto ag
	}
	bY = bW
ah:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 4) != 0 {
		goto ai
	}
	ck = F
aj:
	j6 = m.G1
	if j6 == 0 {
		goto ak
	}
	d = ck
	T = Y
	u = bY
	v = bX
	w = aE
r:
	j7 = m.G1
	if j7 != 0 {
		goto al
	}
	cl = base.B2i32(R == 47)
am:
	j8 = m.G1
	if j8 == 0 {
		goto an
	}
	ba = cl
ao:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	cp = t
aq:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	eS = ba
as:
	U = cp
	V = s
	N = eS
s:
	lj = m.G1
	if lj == 0 {
		goto at
	}
	bj = c
au:
	lk = m.G1
	if lk == 0 {
		goto av
	}
	bw = U
	bx = r
	ao = bj
	by = V
	ap = N
	aq = T
aw:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(e == 7) != 0 {
		goto ax
	}
	bz = by
ay:
	lr = m.G1
	if lr == 0 {
		goto az
	}
	aR = bw
	bA = bx
aA:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
	cD = bA
aC:
	lx = m.G1
	if lx == 0 {
		fO = aR
		c6 = cD
		fP = ao
		c7 = bz
		fQ = ap
		fR = aq
		goto aD
	}
	W = aR
	C = cD
	bB = ao
	Q = bz
	B = ap
	aS = aq
C:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(e == 9) != 0 {
		goto aE
	}
	D = bB
aF:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
	G = aS
aH:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
	at = W
aJ:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
	bK = Q
aL:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	aV = bK
aN:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
	aX = at
aP:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(e == 15) != 0 {
		goto aQ
	}
	bT = C
aR:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	fN = bT
aT:
	fO = aX
	c6 = fN
	fP = D
	c7 = aV
	fQ = B
	fR = G
aD:
	oC = m.G1
	if oC == 0 {
		goto aU
	}
	bU = d
	fT = fO
aV:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(e == 17) != 0 {
		goto aW
	}
	fU = bU
aX:
	oH = m.G1
	if oH == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 52
	f3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	f5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	oR = *(*float64)(unsafe.Add(a, uint32(E)+28))
	oS = *(*float64)(unsafe.Add(a, uint32(E)+36))
	oT = *(*float64)(unsafe.Add(a, uint32(E)+44))
	ga = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = f4
	t = ga
	r = f5
	c = f6
	s = f7
	R = f8
	dr = f9
	aB = oR
	X = oS
	Z = oT
	goto P
a:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = n
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(L)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(L)+36)) = p
	*(*float64)(unsafe.Add(a, uint32(L)+44)) = q
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 52
	m.StepsLeft = b
	return 0
Q:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	e = gh
	goto R
S:
	bZ = dr
	goto T
U:
	if bZ != 0 {
		goto D
	}
	if t&3 != 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	gk = base.B2i32(ds&31 == 4)
	if ds&31 == 4 {
		a4 = gk
		goto t
	}
D:
	if r == 0 {
		goto E
	}
	if r&3 != 0 {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	gl = base.B2i32(dt&31 == 4)
	if dt&31 == 4 {
		a4 = gl
		goto t
	}
E:
	if c == 0 {
		goto F
	}
	if c&3 != 0 {
		goto F
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	gm = base.B2i32(du&31 == 4)
	if du&31 == 4 {
		a4 = gm
		goto t
	}
F:
	gn = base.B2i32(s == 0)
	if s == 0 {
		d = F
		T = gn
		u = aB
		v = X
		w = Z
		goto r
	}
	dv = s & 3
	if dv != 0 {
		d = F
		T = dv
		u = aB
		v = X
		w = Z
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	dx = base.B2i32(dw&31 != 4)
	if dw&31 != 4 {
		d = F
		T = dx
		u = aB
		v = X
		w = Z
		goto r
	}
	a4 = dx
t:
	Y = a4
	goto V
W:
	dz = 0
	gq = m.G1
	if gq == 2 {
		goto aZ
	}
	x = t
	dA = dz
	aa = float64(0)
a0:
	gx = m.G1
	if gx == 2 {
		goto a1
	}
	ae = dz
a2:
	gE = m.G1
	if gE != 0 {
		goto a3
	}
	b1 = base.B2i32(x == 0)
a4:
	gF = m.G1
	if gF == 0 {
		goto a5
	}
	b2 = b1
a6:
	gH = m.G1
	dD = 0
	if base.B2i32(gH == dD)|base.B2i32(ae == dD) != 0 {
		goto a7
	}
a8:
	gJ = m.G1
	if gJ == 0 {
		goto a9
	}
	dE = b2
ba:
	gK = m.G1
	if gK == 0 {
		goto bb
	}
	af = dE
bc:
	gM = m.G1
	if gM == 0 {
		goto bd
	}
be:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(ae == 1) != 0 {
		goto bf
	}
	c9 = aa
bg:
	gP = m.G1
	if gP == 0 {
		goto bh
	}
	da = c9
bi:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(ae == 2) != 0 {
		goto bj
	}
	db = da
bk:
	gS = m.G1
	if gS == 0 {
		goto bl
	}
	dc = db
bm:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(ae == 3) != 0 {
		goto bn
	}
bo:
	gV = m.G1
	if gV == 0 {
		goto bp
	}
	fV = dc
bq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(ae == 4) != 0 {
		goto br
	}
	dH = x
bs:
	gZ = m.G1
	if gZ == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g9 = m.G1
	if g9 == 1 {
		f = F
		g = t
		h = r
		i = c
		j = s
		k = R
		l = Y
		o = aB
		p = X
		q = Z
		n = 0
		goto a
	}
	a0 = aC
	goto X
aZ:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(b0)))
	gw = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	oU = *(*float64)(unsafe.Add(a, uint32(b0)+8))
	x = gv
	dA = gw
	aa = oU
	goto a0
f:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = aI
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = x
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aH
	*(*float64)(unsafe.Add(a, uint32(b3)+8)) = aZ
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 16
	aC = float64(0)
	goto b
a1:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ae = gD
	goto a2
a3:
	b1 = dA
	goto a4
a5:
	if b1 == 0 {
		goto bu
	}
bv:
	dB = 0
	dC = base.B2i32(x&1 == dB)
	if dC == dB {
		goto bw
	}
	b2 = dC
	goto a6
bu:
	gG = base.B2i32(x&3 == 0)
	if x&3 == 0 {
		dE = gG
		goto ba
	}
	goto bv
bw:
	aC = base.F64_convert_i32_s(x >> 1)
	goto b
a7:
	m.StepsLeft = b - 1
	Fn2388(m, x, 16795689)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		aH = b2
		aZ = aa
		aI = 0
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	gL = *(*int32)(unsafe.Add(a, uint32(x)))
	af = gL&31 - 4
	goto bc
bd:
	switch af {
	case 0:
		goto bx
	case 1:
		dc = aa
		goto bm
	default:
		fV = aa
		goto bq
	case 6:
	case 11:
		da = aa
		goto bi
	}
	goto be
bx:
	oV = *(*float64)(unsafe.Add(a, uint32(x+12)))
	aC = oV
	goto b
bf:
	m.StepsLeft = b - 1
	oW = Fn1650(m, x)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gO = m.G1
	if gO == dF {
		aH = af
		aZ = aa
		aI = dF
		goto f
	}
	c9 = oW
	goto bg
bh:
	aC = c9
	goto b
bj:
	m.StepsLeft = b - 1
	oX = Fn4468(m, x)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		aH = af
		aZ = da
		aI = 2
		goto f
	}
	db = oX
	goto bk
bl:
	aC = db
	goto b
bn:
	m.StepsLeft = b - 1
	Fn2388(m, x, 16795689)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aH = af
		aZ = dc
		aI = 3
		goto f
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dG = 4
	m.StepsLeft = b - 1
	gX = Fn4447(m, x, dG, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		aH = af
		aZ = fV
		aI = dG
		goto f
	}
	dH = gX
	goto bs
bt:
	oY = *(*float64)(unsafe.Add(a, uint32(dH+12)))
	aC = oY
	goto b
Y:
	dI = 0
	hb = m.G1
	if hb == 2 {
		goto by
	}
	y = r
	dJ = dI
	ab = float64(0)
bz:
	hi = m.G1
	if hi == 2 {
		goto bA
	}
	ag = dI
bB:
	hp = m.G1
	if hp != 0 {
		goto bC
	}
	b5 = base.B2i32(y == 0)
bD:
	hq = m.G1
	if hq == 0 {
		goto bE
	}
	b6 = b5
bF:
	hs = m.G1
	dM = 0
	if base.B2i32(hs == dM)|base.B2i32(ag == dM) != 0 {
		goto bG
	}
bH:
	hu = m.G1
	if hu == 0 {
		goto bI
	}
	dN = b6
bJ:
	hv = m.G1
	if hv == 0 {
		goto bK
	}
	ah = dN
bL:
	hx = m.G1
	if hx == 0 {
		goto bM
	}
bN:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(ag == 1) != 0 {
		goto bO
	}
	dd = ab
bP:
	hA = m.G1
	if hA == 0 {
		goto bQ
	}
	de = dd
bR:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(ag == 2) != 0 {
		goto bS
	}
	df = de
bT:
	hD = m.G1
	if hD == 0 {
		goto bU
	}
	dg = df
bV:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(ag == 3) != 0 {
		goto bW
	}
bX:
	hG = m.G1
	if hG == 0 {
		goto bY
	}
	fW = dg
bZ:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(ag == 4) != 0 {
		goto b0
	}
	dQ = y
b1:
	hK = m.G1
	if hK == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dR = 1
	hU = m.G1
	if hU == dR {
		f = F
		g = t
		h = r
		i = c
		j = s
		k = R
		l = Y
		o = a0
		p = X
		q = Z
		n = dR
		goto a
	}
	aE = aD
	goto Z
by:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(b4)))
	hh = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	oZ = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	y = hg
	dJ = hh
	ab = oZ
	goto bz
g:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = aK
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = y
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b7)+8)) = a1
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 16
	aD = float64(0)
	goto c
bA:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	ag = ho
	goto bB
bC:
	b5 = dJ
	goto bD
bE:
	if b5 == 0 {
		goto b3
	}
b4:
	dK = 0
	dL = base.B2i32(y&1 == dK)
	if dL == dK {
		goto b5
	}
	b6 = dL
	goto bF
b3:
	hr = base.B2i32(y&3 == 0)
	if y&3 == 0 {
		dN = hr
		goto bJ
	}
	goto b4
b5:
	aD = base.F64_convert_i32_s(y >> 1)
	goto c
bG:
	m.StepsLeft = b - 1
	Fn2388(m, y, 16795689)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		aJ = b6
		a1 = ab
		aK = 0
		goto g
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = hw&31 - 4
	goto bL
bM:
	switch ah {
	case 0:
		goto b6
	case 1:
		dg = ab
		goto bV
	default:
		fW = ab
		goto bZ
	case 6:
	case 11:
		de = ab
		goto bR
	}
	goto bN
b6:
	o0 = *(*float64)(unsafe.Add(a, uint32(y+12)))
	aD = o0
	goto c
bO:
	m.StepsLeft = b - 1
	o1 = Fn1650(m, y)
	a = m.M
	b = m.StepsLeft
	dO = 1
	hz = m.G1
	if hz == dO {
		aJ = ah
		a1 = ab
		aK = dO
		goto g
	}
	dd = o1
	goto bP
bQ:
	aD = dd
	goto c
bS:
	m.StepsLeft = b - 1
	o2 = Fn4468(m, y)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		aJ = ah
		a1 = de
		aK = 2
		goto g
	}
	df = o2
	goto bT
bU:
	aD = df
	goto c
bW:
	m.StepsLeft = b - 1
	Fn2388(m, y, 16795689)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		aJ = ah
		a1 = dg
		aK = 3
		goto g
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	dP = 4
	m.StepsLeft = b - 1
	hI = Fn4447(m, y, dP, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aJ = ah
		a1 = fW
		aK = dP
		goto g
	}
	dQ = hI
	goto b1
b2:
	o3 = *(*float64)(unsafe.Add(a, uint32(dQ+12)))
	aD = o3
	goto c
aa:
	dS = 0
	hW = m.G1
	if hW == 2 {
		goto b7
	}
	z = c
	dT = dS
	ac = float64(0)
b8:
	h3 = m.G1
	if h3 == 2 {
		goto b9
	}
	ai = dS
ca:
	ia = m.G1
	if ia != 0 {
		goto cb
	}
	b9 = base.B2i32(z == 0)
cc:
	ib = m.G1
	if ib == 0 {
		goto cd
	}
	ca = b9
ce:
	id = m.G1
	dW = 0
	if base.B2i32(id == dW)|base.B2i32(ai == dW) != 0 {
		goto cf
	}
cg:
	ig = m.G1
	if ig == 0 {
		goto ch
	}
	dX = ca
ci:
	ih = m.G1
	if ih == 0 {
		goto cj
	}
	aj = dX
ck:
	ij = m.G1
	if ij == 0 {
		goto cl
	}
cm:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(ai == 1) != 0 {
		goto cn
	}
	dh = ac
co:
	im = m.G1
	if im == 0 {
		goto cp
	}
	di = dh
cq:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(ai == 2) != 0 {
		goto cr
	}
	dj = di
cs:
	ip = m.G1
	if ip == 0 {
		goto ct
	}
	dk = dj
cu:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(ai == 3) != 0 {
		goto cv
	}
cw:
	is = m.G1
	if is == 0 {
		goto cx
	}
	fX = dk
cy:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ai == 4) != 0 {
		goto cz
	}
	d0 = z
cA:
	iw = m.G1
	if iw == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iG = m.G1
	if iG == 1 {
		f = F
		g = t
		h = r
		i = c
		j = s
		k = R
		l = Y
		o = a0
		p = X
		q = aE
		n = 2
		goto a
	}
	bV = aF
	goto ab
b7:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 16
	h0 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	h2 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	o4 = *(*float64)(unsafe.Add(a, uint32(b8)+8))
	z = h1
	dT = h2
	ac = o4
	goto b8
h:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = aM
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = z
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = aL
	*(*float64)(unsafe.Add(a, uint32(cb)+8)) = a2
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	aF = float64(0)
	goto d
b9:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ai = h9
	goto ca
cb:
	b9 = dT
	goto cc
cd:
	if b9 == 0 {
		goto cC
	}
cD:
	dU = 0
	dV = base.B2i32(z&1 == dU)
	if dV == dU {
		goto cE
	}
	ca = dV
	goto ce
cC:
	ic = base.B2i32(z&3 == 0)
	if z&3 == 0 {
		dX = ic
		goto ci
	}
	goto cD
cE:
	aF = base.F64_convert_i32_s(z >> 1)
	goto d
cf:
	m.StepsLeft = b - 1
	Fn2388(m, z, 16795689)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		aL = ca
		a2 = ac
		aM = 0
		goto h
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	ii = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = ii&31 - 4
	goto ck
cl:
	switch aj {
	case 0:
		goto cF
	case 1:
		dk = ac
		goto cu
	default:
		fX = ac
		goto cy
	case 6:
	case 11:
		di = ac
		goto cq
	}
	goto cm
cF:
	o5 = *(*float64)(unsafe.Add(a, uint32(z+12)))
	aF = o5
	goto d
cn:
	m.StepsLeft = b - 1
	o6 = Fn1650(m, z)
	a = m.M
	b = m.StepsLeft
	dY = 1
	il = m.G1
	if il == dY {
		aL = aj
		a2 = ac
		aM = dY
		goto h
	}
	dh = o6
	goto co
cp:
	aF = dh
	goto d
cr:
	m.StepsLeft = b - 1
	o7 = Fn4468(m, z)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		aL = aj
		a2 = di
		aM = 2
		goto h
	}
	dj = o7
	goto cs
ct:
	aF = dj
	goto d
cv:
	m.StepsLeft = b - 1
	Fn2388(m, z, 16795689)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		aL = aj
		a2 = dk
		aM = 3
		goto h
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	dZ = 4
	m.StepsLeft = b - 1
	iu = Fn4447(m, z, dZ, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		aL = aj
		a2 = fX
		aM = dZ
		goto h
	}
	d0 = iu
	goto cA
cB:
	o8 = *(*float64)(unsafe.Add(a, uint32(d0+12)))
	aF = o8
	goto d
ac:
	bW = a0
	goto ad
ae:
	d1 = 0
	iJ = m.G1
	if iJ == 2 {
		goto cG
	}
	A = s
	d2 = d1
	ad = float64(0)
cH:
	iQ = m.G1
	if iQ == 2 {
		goto cI
	}
	ak = d1
cJ:
	iX = m.G1
	if iX != 0 {
		goto cK
	}
	cd = base.B2i32(A == 0)
cL:
	iY = m.G1
	if iY == 0 {
		goto cM
	}
	ce = cd
cN:
	i0 = m.G1
	d5 = 0
	if base.B2i32(i0 == d5)|base.B2i32(ak == d5) != 0 {
		goto cO
	}
cP:
	i2 = m.G1
	if i2 == 0 {
		goto cQ
	}
	d6 = ce
cR:
	i3 = m.G1
	if i3 == 0 {
		goto cS
	}
	al = d6
cT:
	i5 = m.G1
	if i5 == 0 {
		goto cU
	}
cV:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(ak == 1) != 0 {
		goto cW
	}
	dl = ad
cX:
	i8 = m.G1
	if i8 == 0 {
		goto cY
	}
	dm = dl
cZ:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(ak == 2) != 0 {
		goto c0
	}
	dn = dm
c1:
	jb = m.G1
	if jb == 0 {
		goto c2
	}
	do = dn
c3:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(ak == 3) != 0 {
		goto c4
	}
c5:
	je = m.G1
	if je == 0 {
		goto c6
	}
	fY = do
c7:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(ak == 4) != 0 {
		goto c8
	}
	d9 = A
c9:
	ji = m.G1
	if ji == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	js = m.G1
	if js == 1 {
		f = F
		g = t
		h = r
		i = c
		j = s
		k = R
		l = Y
		o = bW
		p = bV
		q = aE
		n = 3
		goto a
	}
	bX = aG
	goto af
cG:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 16
	iN = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)))
	iP = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	o9 = *(*float64)(unsafe.Add(a, uint32(cc)+8))
	A = iO
	d2 = iP
	ad = o9
	goto cH
i:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = aO
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = A
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aN
	*(*float64)(unsafe.Add(a, uint32(cf)+8)) = a3
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	aG = float64(0)
	goto e
cI:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	ak = iW
	goto cJ
cK:
	cd = d2
	goto cL
cM:
	if cd == 0 {
		goto db
	}
dc:
	d3 = 0
	d4 = base.B2i32(A&1 == d3)
	if d4 == d3 {
		goto dd
	}
	ce = d4
	goto cN
db:
	iZ = base.B2i32(A&3 == 0)
	if A&3 == 0 {
		d6 = iZ
		goto cR
	}
	goto dc
dd:
	aG = base.F64_convert_i32_s(A >> 1)
	goto e
cO:
	m.StepsLeft = b - 1
	Fn2388(m, A, 16795689)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		aN = ce
		a3 = ad
		aO = 0
		goto i
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	i4 = *(*int32)(unsafe.Add(a, uint32(A)))
	al = i4&31 - 4
	goto cT
cU:
	switch al {
	case 0:
		goto de
	case 1:
		do = ad
		goto c3
	default:
		fY = ad
		goto c7
	case 6:
	case 11:
		dm = ad
		goto cZ
	}
	goto cV
de:
	pa = *(*float64)(unsafe.Add(a, uint32(A+12)))
	aG = pa
	goto e
cW:
	m.StepsLeft = b - 1
	pb = Fn1650(m, A)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	i7 = m.G1
	if i7 == d7 {
		aN = al
		a3 = ad
		aO = d7
		goto i
	}
	dl = pb
	goto cX
cY:
	aG = dl
	goto e
c0:
	m.StepsLeft = b - 1
	pc = Fn4468(m, A)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		aN = al
		a3 = dm
		aO = 2
		goto i
	}
	dn = pc
	goto c1
c2:
	aG = dn
	goto e
c4:
	m.StepsLeft = b - 1
	Fn2388(m, A, 16795689)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		aN = al
		a3 = do
		aO = 3
		goto i
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	d8 = 4
	m.StepsLeft = b - 1
	jg = Fn4447(m, A, d8, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		aN = al
		a3 = fY
		aO = d8
		goto i
	}
	d9 = jg
	goto c9
da:
	pd = *(*float64)(unsafe.Add(a, uint32(d9+12)))
	aG = pd
	goto e
ag:
	bY = base.F64_div(bW, base.F64_mul(aE, bX))
	goto ah
ai:
	a5 = 0
	jv = m.G1
	if jv == 2 {
		goto df
	}
	dp = bY
	ea = a5
	eb = a5
	ec = a5
dg:
	jD = m.G1
	if jD == 2 {
		goto dh
	}
	cg = a5
di:
	jK = m.G1
	if jK == 0 {
		goto dj
	}
	a7 = ea
	a8 = eb
	ci = ec
dk:
	jN = m.G1
	ee = 0
	if base.B2i32(jN == ee)|base.B2i32(cg == ee) != 0 {
		goto dl
	}
	S = a7
dm:
	jQ = m.G1
	if jQ == 0 {
		goto dn
	}
	cj = a8
do:
	jR = m.G1
	if jR == 0 {
		goto dp
	}
dq:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(cg == 1) != 0 {
		goto dr
	}
j:
	jV = m.G1
	if jV == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j5 = m.G1
	if j5 == 1 {
		f = F
		g = t
		h = r
		i = c
		j = s
		k = R
		l = Y
		o = bY
		p = bX
		q = aE
		n = 4
		goto a
	}
	ck = ej
	goto aj
df:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 20
	jz = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(jz)))
	pe = *(*float64)(unsafe.Add(a, uint32(a6)))
	jA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	dp = pe
	ea = jC
	eb = jA
	ec = jB
	goto dg
H:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = ei
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*float64)(unsafe.Add(a, uint32(a9))) = dp
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = ci
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 20
	ej = 0
	goto G
dh:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	cg = jJ
	goto di
dj:
	jL = m.G0
	ch = jL - 16
	m.G0 = ch
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = ed
	jM = *(*int32)(unsafe.Add(a, _consts[48]))
	a7 = ed
	a8 = jM
	ci = ch
	goto dk
dl:
	m.StepsLeft = b - 1
	jO = Fn2814(m, a7, a8, 4, 20)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		eg = a7
		eh = a8
		ei = 0
		goto H
	}
	S = jO
	goto dm
dn:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = dp
	cj = base.B2i32(S == 0)
	goto do
dp:
	if cj != 0 {
		goto j
	}
	if S&3 != 0 {
		goto j
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if jS&8 != 0 {
		goto j
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn6784(m, S)
	a = m.M
	b = m.StepsLeft
	ef = 1
	jU = m.G1
	if jU == ef {
		eg = S
		eh = cj
		ei = ef
		goto H
	}
	goto j
ds:
	m.G0 = ci + 16
	ej = S
	goto G
ak:
	m.StepsLeft = b
	return ck
al:
	cl = R
	goto am
an:
	if cl == 0 {
		goto dt
	}
	if c&1 != 0 {
		goto du
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ka = base.B2i32(ek&32 == 0)
	if ek&32 == 0 {
		el = ka
		goto I
	}
	U = t
	V = s
	N = c
	goto s
dt:
	U = t
	V = c
	N = s
	goto s
I:
	ba = el
	goto ao
du:
	j9 = base.B2i32(c < 0)
	if c < 0 {
		el = j9
		goto I
	}
	U = t
	V = s
	N = c
	goto s
ap:
	em = 0
	kc = m.G1
	if kc == 2 {
		goto dv
	}
	aP = t
	eo = em
dw:
	kj = m.G1
	if kj == 2 {
		goto dx
	}
	cm = em
dy:
	kq = m.G1
	if kq != 0 {
		goto dz
	}
	bb = base.B2i32(aP&1 == 0)
dA:
	kr = m.G1
	if kr == 0 {
		goto dB
	}
	cn = aP
	bc = bb
dC:
	ks = m.G1
	eu = 0
	if base.B2i32(ks == eu)|base.B2i32(cm == eu) != 0 {
		goto dD
	}
	co = cn
dE:
	kv = m.G1
	if kv == 0 {
		goto dF
	}
	bd = co
	ev = bc
dG:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(cm == 1) != 0 {
		goto dH
	}
	ex = bd
dI:
	kz = m.G1
	if kz == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kJ = m.G1
	if kJ == 1 {
		f = d
		g = t
		h = r
		i = c
		j = s
		k = ba
		l = T
		o = u
		p = v
		q = w
		n = 5
		goto a
	}
	cp = be
	goto aq
dv:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(en)))
	ki = *(*int32)(unsafe.Add(a, uint32(en)+4))
	aP = kh
	eo = ki
	goto dw
J:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eA
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ey
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ez
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 8
	be = 0
	goto k
dx:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	cm = kp
	goto dy
dz:
	bb = eo
	goto dA
dB:
	if bb != 0 {
		bd = aP
		ev = bb
		goto dG
	}
	ep = 0
	eq = aP >> 1
	er = ep - eq
	es = base.B2i32(eq == -1073741824)
	if es != ep {
		cn = es
		bc = er
		goto dC
	}
	et = 1
	be = er<<(uint(et)%32) | et
	goto k
dD:
	m.StepsLeft = b - 1
	kt = Fn1621(m, bc)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		ey = cn
		ez = bc
		eA = 0
		goto J
	}
	co = kt
	goto dE
dF:
	be = co
	goto k
dH:
	m.StepsLeft = b - 1
	kx = Fn1658(m, bd)
	a = m.M
	b = m.StepsLeft
	ew = 1
	ky = m.G1
	if ky == ew {
		ey = bd
		ez = ev
		eA = ew
		goto J
	}
	ex = kx
	goto dI
dJ:
	be = ex
	goto k
ar:
	eC = 0
	kL = m.G1
	if kL == 2 {
		goto dK
	}
	aQ = c
	eE = eC
dL:
	kS = m.G1
	if kS == 2 {
		goto dM
	}
	cq = eC
dN:
	kZ = m.G1
	if kZ != 0 {
		goto dO
	}
	bf = base.B2i32(aQ&1 == 0)
dP:
	k0 = m.G1
	if k0 == 0 {
		goto dQ
	}
	cr = aQ
	bg = bf
dR:
	k1 = m.G1
	eK = 0
	if base.B2i32(k1 == eK)|base.B2i32(cq == eK) != 0 {
		goto dS
	}
	cs = cr
dT:
	k4 = m.G1
	if k4 == 0 {
		goto dU
	}
	bh = cs
	eL = bg
dV:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(cq == 1) != 0 {
		goto dW
	}
	eN = bh
dX:
	k8 = m.G1
	if k8 == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	li = m.G1
	if li == 1 {
		f = d
		g = cp
		h = r
		i = c
		j = s
		k = ba
		l = T
		o = u
		p = v
		q = w
		n = 6
		goto a
	}
	eS = bi
	goto as
dK:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 8
	kP = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	kR = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aQ = kQ
	eE = kR
	goto dL
K:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = eQ
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eO
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = eP
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 8
	bi = 0
	goto l
dM:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	cq = kY
	goto dN
dO:
	bf = eE
	goto dP
dQ:
	if bf != 0 {
		bh = aQ
		eL = bf
		goto dV
	}
	eF = 0
	eG = aQ >> 1
	eH = eF - eG
	eI = base.B2i32(eG == -1073741824)
	if eI != eF {
		cr = eI
		bg = eH
		goto dR
	}
	eJ = 1
	bi = eH<<(uint(eJ)%32) | eJ
	goto l
dS:
	m.StepsLeft = b - 1
	k2 = Fn1621(m, bg)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		eO = cr
		eP = bg
		eQ = 0
		goto K
	}
	cs = k2
	goto dT
dU:
	bi = cs
	goto l
dW:
	m.StepsLeft = b - 1
	k6 = Fn1658(m, bh)
	a = m.M
	b = m.StepsLeft
	eM = 1
	k7 = m.G1
	if k7 == eM {
		eO = bh
		eP = eL
		eQ = eM
		goto K
	}
	eN = k6
	goto dX
dY:
	bi = eN
	goto l
at:
	bj = base.B2i32(r&V&U&1 == 0)
	goto au
av:
	if bj != 0 {
		W = U
		C = r
		bB = bj
		Q = V
		B = N
		aS = T
		goto C
	}
	ll = base.B2i32(N&1 == 0)
	if N&1 == 0 {
		W = U
		C = r
		bB = ll
		Q = V
		B = N
		aS = T
		goto C
	}
	eT = 1
	bk = U >> (uint(eT) % 32)
	bl = N >> (uint(eT) % 32)
	eU = 0
	eV = bl >> 31
	bm = bl ^ eV - eV
	if bk != 0 {
		goto dZ
	}
	e6 = bm
d0:
	cx = e6
d1:
	lm = base.I32_div_s(bk, cx)
	e7 = 1
	bq = r >> (uint(e7) % 32)
	br = V >> (uint(e7) % 32)
	e8 = 0
	e9 = br >> 31
	bs = br ^ e9 - e9
	if bq != 0 {
		goto d2
	}
	fk = bs
d3:
	cC = fk
d4:
	ln = base.I32_div_s(br, cC)
	bw = bq
	bx = cC
	ao = bl
	by = ln
	ap = cx
	aq = lm
	goto aw
dZ:
	eW = bk >> 31
	bn = bk ^ eW - eW
	if bl == 0 {
		goto d5
	}
	if (bn|bm)&1 == 0 {
		goto d6
	}
	e1 = bn
	e2 = bm
	e3 = eU
d7:
	bp = e1
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = 1
	if bp&e4 == 0 {
		bp = int32(uint32(bp) >> (uint(e4) % 32))
		goto d8
	}
	am = bp
	O = e2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 1
	if O&e5 == 0 {
		O = int32(uint32(O) >> (uint(e5) % 32))
		goto L
	}
	if uint32(am) < uint32(O) {
		goto d9
	}
	cv = O
ea:
	if uint32(O) < uint32(am) {
		goto eb
	}
	cw = O - am
ec:
	if cw != 0 {
		am = cv
		O = cw
		goto L
	}
	e6 = cv << (uint(e3) % 32)
	goto d0
d5:
	cx = bn
	goto d1
d6:
	eX = bn
	eY = bm
	eZ = eU
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	e0 = eZ + bo
	ct = int32(uint32(eY) >> (uint(bo) % 32))
	cu = int32(uint32(eX) >> (uint(bo) % 32))
	if (ct|cu)&bo == 0 {
		eX = cu
		eY = ct
		eZ = e0
		goto ed
	}
	e1 = cu
	e2 = ct
	e3 = e0
	goto d7
d9:
	cv = am
	goto ea
eb:
	cw = am - O
	goto ec
d2:
	fa = bq >> 31
	bt = bq ^ fa - fa
	if br == 0 {
		goto ee
	}
	if (bt|bs)&1 == 0 {
		goto ef
	}
	ff = bt
	fg = bs
	fh = e8
eg:
	bv = ff
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = 1
	if bv&fi == 0 {
		bv = int32(uint32(bv) >> (uint(fi) % 32))
		goto eh
	}
	an = bv
	P = fg
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = 1
	if P&fj == 0 {
		P = int32(uint32(P) >> (uint(fj) % 32))
		goto M
	}
	if uint32(an) < uint32(P) {
		goto ei
	}
	cA = P
ej:
	if uint32(P) < uint32(an) {
		goto ek
	}
	cB = P - an
el:
	if cB != 0 {
		an = cA
		P = cB
		goto M
	}
	fk = cA << (uint(fh) % 32)
	goto d3
ee:
	cC = bt
	goto d4
ef:
	fb = bt
	fc = bs
	fd = e8
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	fe = fd + bu
	cy = int32(uint32(fc) >> (uint(bu) % 32))
	cz = int32(uint32(fb) >> (uint(bu) % 32))
	if (cy|cz)&bu == 0 {
		fb = cz
		fc = cy
		fd = fe
		goto em
	}
	ff = cz
	fg = cy
	fh = fe
	goto eg
ei:
	cA = an
	goto ej
ek:
	cB = an - P
	goto el
ax:
	m.StepsLeft = b - 1
	lp = Fn5232(m, aq, by)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f = d
		g = bw
		h = bx
		i = ao
		j = by
		k = ap
		l = aq
		o = u
		p = v
		q = w
		n = 7
		goto a
	}
	bz = lp
	goto ay
az:
	ls = base.I32_div_s(bw, bx)
	lt = base.I32_div_s(ao, ap)
	aR = ls
	bA = lt
	goto aA
aB:
	m.StepsLeft = b - 1
	lv = Fn5232(m, aR, bA)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		f = d
		g = aR
		h = bA
		i = ao
		j = bz
		k = ap
		l = aq
		o = u
		p = v
		q = w
		n = 8
		goto a
	}
	cD = lv
	goto aC
aE:
	m.StepsLeft = b - 1
	lz = Fn5222(m, W, B)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		f = d
		g = W
		h = C
		i = bB
		j = Q
		k = B
		l = aS
		o = u
		p = v
		q = w
		n = 9
		goto a
	}
	D = lz
	goto aF
aG:
	m.StepsLeft = b - 1
	lC = Fn5222(m, C, Q)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		f = d
		g = W
		h = C
		i = D
		j = Q
		k = B
		l = aS
		o = u
		p = v
		q = w
		n = 10
		goto a
	}
	G = lC
	goto aH
aI:
	fl = 0
	lF = m.G1
	if lF == 2 {
		goto en
	}
	ar = W
	aT = D
	fm = fl
eo:
	lN = m.G1
	if lN == 2 {
		goto ep
	}
	bC = fl
eq:
	lU = m.G1
	fn = 1
	lV = m.G1
	if lV != 0 {
		goto er
	}
	bD = base.B2i32(ar&fn == 0)
es:
	if bD != 0 {
		goto et
	}
	fo = fn
eu:
	if fo != 0 {
		goto ev
	}
	H = ar
ew:
	l6 = m.G1
	if l6 != 0 {
		goto ex
	}
	bE = base.B2i32(H == 0)
ey:
	l7 = m.G1
	if l7 == 0 {
		goto ez
	}
eA:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(bC == 1) != 0 {
		goto eB
	}
	cG = H
eC:
	mc = m.G1
	if mc == 0 {
		goto eD
	}
	as = cG
u:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(bC == 2) != 0 {
		goto eE
	}
	fr = as
eF:
	mg = m.G1
	if mg == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mq = m.G1
	if mq == 1 {
		f = d
		g = W
		h = C
		i = D
		j = Q
		k = B
		l = G
		o = u
		p = v
		q = w
		n = 11
		goto a
	}
	at = bF
	goto aJ
en:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 12
	lJ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(cE)))
	lL = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	ar = lK
	aT = lM
	fm = lL
	goto eo
v:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = cJ
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cH
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cI
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 12
	bF = 0
	goto m
ep:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	bC = lT
	goto eq
er:
	bD = fm
	goto es
et:
	fo = lU
	goto eu
ev:
	lW = m.G1
	fp = 0
	if base.B2i32(lW == fp)|base.B2i32(bC == fp) != 0 {
		goto eH
	}
	cF = ar
eI:
	lZ = m.G1
	if lZ == 0 {
		goto eJ
	}
	H = cF
	goto ew
eH:
	m.StepsLeft = b - 1
	lX = Fn4265(m, ar, aT, 3697)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		cH = ar
		cI = bD
		cJ = 0
		goto v
	}
	cF = lX
	goto eI
eJ:
	bF = cF
	goto m
ex:
	bE = bD
	goto ey
ez:
	if bE != 0 {
		as = H
		goto u
	}
	if H&2 != 0 {
		as = H
		goto u
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if l8&31 != 10 {
		as = H
		goto u
	}
	goto eA
eB:
	m.StepsLeft = b - 1
	ma = Fn1671(m, H, aT)
	a = m.M
	b = m.StepsLeft
	fq = 1
	mb = m.G1
	if mb == fq {
		cH = H
		cI = bE
		cJ = fq
		goto v
	}
	cG = ma
	goto eC
eD:
	bF = cG
	goto m
eE:
	m.StepsLeft = b - 1
	me = Fn4296(m, as, aT)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		cH = as
		cI = bE
		cJ = 2
		goto v
	}
	fr = me
	goto eF
eG:
	bF = fr
	goto m
aK:
	fs = 0
	ms = m.G1
	if ms == 2 {
		goto eK
	}
	au = Q
	aU = G
	ft = fs
eL:
	mA = m.G1
	if mA == 2 {
		goto eM
	}
	bG = fs
eN:
	mH = m.G1
	fu = 1
	mI = m.G1
	if mI != 0 {
		goto eO
	}
	bH = base.B2i32(au&fu == 0)
eP:
	if bH != 0 {
		goto eQ
	}
	fv = fu
eR:
	if fv != 0 {
		goto eS
	}
	I = au
eT:
	mN = m.G1
	if mN != 0 {
		goto eU
	}
	bI = base.B2i32(I == 0)
eV:
	mO = m.G1
	if mO == 0 {
		goto eW
	}
eX:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(bG == 1) != 0 {
		goto eY
	}
	cN = I
eZ:
	mT = m.G1
	if mT == 0 {
		goto e0
	}
	av = cN
w:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(bG == 2) != 0 {
		goto e1
	}
	fy = av
e2:
	mX = m.G1
	if mX == 0 {
		goto e3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m7 = m.G1
	if m7 == 1 {
		f = d
		g = at
		h = C
		i = D
		j = Q
		k = B
		l = G
		o = u
		p = v
		q = w
		n = 12
		goto a
	}
	bK = bJ
	goto aL
eK:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 12
	mw = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(cL)))
	my = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	au = mx
	aU = mz
	ft = my
	goto eL
x:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = cQ
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cO
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cP
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 12
	bJ = 0
	goto n
eM:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	bG = mG
	goto eN
eO:
	bH = ft
	goto eP
eQ:
	fv = mH
	goto eR
eS:
	mJ = m.G1
	fw = 0
	if base.B2i32(mJ == fw)|base.B2i32(bG == fw) != 0 {
		goto e4
	}
	cM = au
e5:
	mM = m.G1
	if mM == 0 {
		goto e6
	}
	I = cM
	goto eT
e4:
	m.StepsLeft = b - 1
	mK = Fn4265(m, au, aU, 3697)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		cO = au
		cP = bH
		cQ = 0
		goto x
	}
	cM = mK
	goto e5
e6:
	bJ = cM
	goto n
eU:
	bI = bH
	goto eV
eW:
	if bI != 0 {
		av = I
		goto w
	}
	if I&2 != 0 {
		av = I
		goto w
	}
	mP = *(*int32)(unsafe.Add(a, uint32(I)))
	if mP&31 != 10 {
		av = I
		goto w
	}
	goto eX
eY:
	m.StepsLeft = b - 1
	mR = Fn1671(m, I, aU)
	a = m.M
	b = m.StepsLeft
	fx = 1
	mS = m.G1
	if mS == fx {
		cO = I
		cP = bI
		cQ = fx
		goto x
	}
	cN = mR
	goto eZ
e0:
	bJ = cN
	goto n
e1:
	m.StepsLeft = b - 1
	mV = Fn4296(m, av, aU)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		cO = av
		cP = bI
		cQ = 2
		goto x
	}
	fy = mV
	goto e2
e3:
	bJ = fy
	goto n
aM:
	m.StepsLeft = b - 1
	m9 = Fn4266(m, at, bK)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		f = d
		g = at
		h = C
		i = D
		j = bK
		k = B
		l = G
		o = u
		p = v
		q = w
		n = 13
		goto a
	}
	aV = m9
	goto aN
aO:
	fz = 0
	nc = m.G1
	if nc == 2 {
		goto e7
	}
	aw = C
	aW = G
	fA = fz
e8:
	nk = m.G1
	if nk == 2 {
		goto e9
	}
	bL = fz
fa:
	nr = m.G1
	fB = 1
	ns = m.G1
	if ns != 0 {
		goto fb
	}
	bM = base.B2i32(aw&fB == 0)
fc:
	if bM != 0 {
		goto fd
	}
	fC = fB
fe:
	if fC != 0 {
		goto ff
	}
	J = aw
fg:
	nx = m.G1
	if nx != 0 {
		goto fh
	}
	bN = base.B2i32(J == 0)
fi:
	ny = m.G1
	if ny == 0 {
		goto fj
	}
fk:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(bL == 1) != 0 {
		goto fl
	}
	cU = J
fm:
	nD = m.G1
	if nD == 0 {
		goto fn
	}
	ax = cU
y:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(bL == 2) != 0 {
		goto fo
	}
	fF = ax
fp:
	nH = m.G1
	if nH == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	nR = m.G1
	if nR == 1 {
		f = d
		g = at
		h = C
		i = D
		j = aV
		k = B
		l = G
		o = u
		p = v
		q = w
		n = 14
		goto a
	}
	aX = bO
	goto aP
e7:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 12
	ng = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(cS)))
	ni = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aw = nh
	aW = nj
	fA = ni
	goto e8
z:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = cX
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cV
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = cW
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 12
	bO = 0
	goto o
e9:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	bL = nq
	goto fa
fb:
	bM = fA
	goto fc
fd:
	fC = nr
	goto fe
ff:
	nt = m.G1
	fD = 0
	if base.B2i32(nt == fD)|base.B2i32(bL == fD) != 0 {
		goto fr
	}
	cT = aw
fs:
	nw = m.G1
	if nw == 0 {
		goto ft
	}
	J = cT
	goto fg
fr:
	m.StepsLeft = b - 1
	nu = Fn4265(m, aw, aW, 3697)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		cV = aw
		cW = bM
		cX = 0
		goto z
	}
	cT = nu
	goto fs
ft:
	bO = cT
	goto o
fh:
	bN = bM
	goto fi
fj:
	if bN != 0 {
		ax = J
		goto y
	}
	if J&2 != 0 {
		ax = J
		goto y
	}
	nz = *(*int32)(unsafe.Add(a, uint32(J)))
	if nz&31 != 10 {
		ax = J
		goto y
	}
	goto fk
fl:
	m.StepsLeft = b - 1
	nB = Fn1671(m, J, aW)
	a = m.M
	b = m.StepsLeft
	fE = 1
	nC = m.G1
	if nC == fE {
		cV = J
		cW = bN
		cX = fE
		goto z
	}
	cU = nB
	goto fm
fn:
	bO = cU
	goto o
fo:
	m.StepsLeft = b - 1
	nF = Fn4296(m, ax, aW)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		cV = ax
		cW = bN
		cX = 2
		goto z
	}
	fF = nF
	goto fp
fq:
	bO = fF
	goto o
aQ:
	fG = 0
	nT = m.G1
	if nT == 2 {
		goto fu
	}
	ay = B
	aY = D
	fH = fG
fv:
	n1 = m.G1
	if n1 == 2 {
		goto fw
	}
	bP = fG
fx:
	n8 = m.G1
	fI = 1
	n9 = m.G1
	if n9 != 0 {
		goto fy
	}
	bQ = base.B2i32(ay&fI == 0)
fz:
	if bQ != 0 {
		goto fA
	}
	fJ = fI
fB:
	if fJ != 0 {
		goto fC
	}
	K = ay
fD:
	oe = m.G1
	if oe != 0 {
		goto fE
	}
	bR = base.B2i32(K == 0)
fF:
	of = m.G1
	if of == 0 {
		goto fG
	}
fH:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(bP == 1) != 0 {
		goto fI
	}
	c1 = K
fJ:
	ok = m.G1
	if ok == 0 {
		goto fK
	}
	az = c1
A:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(bP == 2) != 0 {
		goto fL
	}
	fM = az
fM:
	oo = m.G1
	if oo == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	oy = m.G1
	if oy == 1 {
		f = d
		g = aX
		h = C
		i = D
		j = aV
		k = B
		l = G
		o = u
		p = v
		q = w
		n = 15
		goto a
	}
	bT = bS
	goto aR
fu:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 12
	nX = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	nZ = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	ay = nY
	aY = n0
	fH = nZ
	goto fv
B:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = c4
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c2
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = c3
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 12
	bS = 0
	goto p
fw:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	bP = n7
	goto fx
fy:
	bQ = fH
	goto fz
fA:
	fJ = n8
	goto fB
fC:
	oa = m.G1
	fK = 0
	if base.B2i32(oa == fK)|base.B2i32(bP == fK) != 0 {
		goto fO
	}
	c0 = ay
fP:
	od = m.G1
	if od == 0 {
		goto fQ
	}
	K = c0
	goto fD
fO:
	m.StepsLeft = b - 1
	ob = Fn4265(m, ay, aY, 3697)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		c2 = ay
		c3 = bQ
		c4 = 0
		goto B
	}
	c0 = ob
	goto fP
fQ:
	bS = c0
	goto p
fE:
	bR = bQ
	goto fF
fG:
	if bR != 0 {
		az = K
		goto A
	}
	if K&2 != 0 {
		az = K
		goto A
	}
	og = *(*int32)(unsafe.Add(a, uint32(K)))
	if og&31 != 10 {
		az = K
		goto A
	}
	goto fH
fI:
	m.StepsLeft = b - 1
	oi = Fn1671(m, K, aY)
	a = m.M
	b = m.StepsLeft
	fL = 1
	oj = m.G1
	if oj == fL {
		c2 = K
		c3 = bR
		c4 = fL
		goto B
	}
	c1 = oi
	goto fJ
fK:
	bS = c1
	goto p
fL:
	m.StepsLeft = b - 1
	om = Fn4296(m, az, aY)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		c2 = az
		c3 = bR
		c4 = 2
		goto B
	}
	fM = om
	goto fM
fN:
	bS = fM
	goto p
aS:
	m.StepsLeft = b - 1
	oA = Fn4266(m, aX, bT)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		f = d
		g = aX
		h = bT
		i = D
		j = aV
		k = B
		l = G
		o = u
		p = v
		q = w
		n = 16
		goto a
	}
	fN = oA
	goto aT
aU:
	if d == 0 {
		goto N
	}
	if d&3 != 0 {
		goto N
	}
	aA = d + 4
q:
	oD = *(*int32)(unsafe.Add(a, uint32(aA)))
	bU = oD
	fT = aA
	goto aV
N:
	switch d {
	case 0:
		aA = 18652948
		goto q
	default:
	case 2:
		goto fR
	case 6:
		goto fS
	}
	if d&1 != 0 {
		goto fT
	}
	fS = 18654428
fU:
	aA = fS
	goto q
fS:
	aA = 18652944
	goto q
fR:
	aA = 18652940
	goto q
fT:
	fS = 18652876
	goto fU
aW:
	m.StepsLeft = b - 1
	oF = Fn5226(m, bU, c7, c6)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		f = bU
		g = fT
		h = c6
		i = fP
		j = c7
		k = fQ
		l = fR
		o = u
		p = v
		q = w
		n = 17
		goto a
	}
	fU = oF
	goto aX
aY:
	m.StepsLeft = b
	return fU
}
func Fn5270(m *base.Module, l0 int32, l1 int32) int32 {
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
	eZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	jK = *(*float64)(unsafe.Add(a, uint32(bD)+8))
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
	Fn2388(m, f, 16795689)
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
	jM = Fn1650(m, f)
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
	jN = Fn4468(m, f)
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
	Fn2388(m, f, 16795689)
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
	fq = Fn4447(m, f, c2, 16795689, 3505)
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
	fM = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	jP = *(*float64)(unsafe.Add(a, uint32(bH)+8))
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
	Fn2388(m, g, 16795689)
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
	jR = Fn1650(m, g)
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
	jS = Fn4468(m, g)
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
	Fn2388(m, g, 16795689)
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
	gd = Fn4447(m, g, db, 16795689, 3505)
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
	jU = Fn4295(m, d, aA)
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
	gB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	jV = *(*float64)(unsafe.Add(a, uint32(bN)+8))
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
	Fn2388(m, h, 16795689)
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
	jX = Fn1650(m, h)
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
	jY = Fn4468(m, h)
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
	Fn2388(m, h, 16795689)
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
	g2 = Fn4447(m, h, dl, 16795689, 3505)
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
	hu = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	j0 = *(*float64)(unsafe.Add(a, uint32(bS)+8))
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
	Fn2388(m, i, 16795689)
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
	j2 = Fn1650(m, i)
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
	j3 = Fn4468(m, i)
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
	Fn2388(m, i, 16795689)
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
	hV = Fn4447(m, i, dA, 16795689, 3505)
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
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	j5 = *(*float64)(unsafe.Add(a, uint32(bW)+8))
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
	Fn2388(m, j, 16795689)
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
	j7 = Fn1650(m, j)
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
	j8 = Fn4468(m, j)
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
	Fn2388(m, j, 16795689)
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
	iJ = Fn4447(m, j, dJ, 16795689, 3505)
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
	ka = Fn4295(m, o, aK)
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
	jc = Fn1474(m, c, ag)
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
	jj = Fn4306(m, be, aT)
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
	jp = Fn4306(m, bg, bh)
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
	jw = Fn4306(m, bi, ah)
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
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	c8 = Fn5541(m, f, l, au, -1, bu)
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
	dg = Fn5541(m, f, l, aw, -1, aR)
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
	n = Fn8209(m, 12)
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
	bz = Fn8209(m, ax)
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
	ds = Fn5541(m, f, l, X, E, bP)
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
	j = Fn8209(m, 12)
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
	bX = Fn8209(m, aD)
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
	dG = Fn5541(m, f, l, aa, ak, cf)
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
	dL = Fn5541(m, f, l, aL, -1, co)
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
	dT = Fn5541(m, f, l, ac, ad, cs)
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
	d1 = Fn5541(m, f, l, bn, -1, cG)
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
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fe, ff, fg, fh, fi, s, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, f, c, an, U, V, aV, cB, cC, cD, aW, aX, fu, fv, fw int32
	var fx, fy, fz, fA, g, fB, fC, cE, cF, fD, aY, ao, i, fE, cG, cH int32
	var cI, cJ, W, L, fF, cK, N, cL, fG, cM, aZ, cN, fH, fI, a0, a1 int32
	var cO, cP, cQ, cR, cS, a2, cT, cU, a3, cV, cW, a4, cX, cY, fJ, a5 int32
	var fK, cZ, O, fL, a6, a7, d, fM, c0, fN, fO, e, fP, fQ, a8, fR int32
	var c1, X, fS, c2, fT, ap, c3, fU, fV, fW, fX, fY, aq, fZ, f0, f1 int32
	var f2, z, a9, ba, bb, f3, f4, f5, f6, f7, f8, f9, ar, ga, c4, c5 int32
	var gb, gc, D, gd, c6, ge, c7, gf, c8, E, bc, gg, gh, c9, gi, da int32
	var gj, bd, gk, be, db, dc, dd, de, df, dg, dh, di, as, bf, dj, gl int32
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
	var jn, v, eg, b1, eh, S, T, jo, I, jp, ei, ej, jq, ek, b2, el int32
	var jr, js, b3, b4, em, en, eo, ep, eq, b5, er, es, b6, et, eu, b7 int32
	var ev, ew, jt, b8, ex, ey, b9, ah, ez, ju, ai, ca, A, jv, jw, jx int32
	var x, jy, aj, jz, eA, jA, aG, eB, jB, jC, jD, jE, jF, aH, jG, jH int32
	var jI, jJ, B, cb, cc, cd, jK, jL, jM, jN, jO, jP, jQ, aI, jR, eC int32
	var eD, jS, jT, J, jU, eE, jV, eF, jW, eG, K, ce, jX, jY, eH, jZ int32
	var eI, j0, cf, j1, cg, eJ, eK, eL, eM, eN, eO, eP, eQ, aJ, ch, eR int32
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
	aY = cB
	ao = cC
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
	b1 = aY
	eh = ao
	S = aW
	T = aX
J:
	jo = m.G1
	if jo == 0 {
		goto K
	}
	ai = eg
	ca = b1
	A = eh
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
	cB = fp
	cC = fo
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
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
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
	fD = *(*int32)(unsafe.Add(a, _consts[14]))
	aY = cF
	ao = fD
	i = cE
	goto F
G:
	cG = fE
	goto H
I:
	cH = aV
	cI = aY
	cJ = ao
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
	a7 = cI
	d = cJ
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
	b1 = e
	eh = ag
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
	a7 = O
	d = N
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
	fN = Fn5756(m, c, f, an)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = f
		k = c
		l = a6
		n = a7
		o = d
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
	ap = 0
	c3 = 2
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
	E = a9
	bc = ba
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
	bf = E
	dj = bd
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
		n = e
		o = d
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
	a9 = f0
	ba = f2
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
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bh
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
	gb = Fn2825(m, c5, 16, 18007040)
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
	E = c8
	bc = c7
	goto bi
bt:
	c8 = c6
	goto bu
bj:
	m.StepsLeft = b - 1
	gh = Fn4985(m, D)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gi = m.G1
	if gi == c9 {
		bg = z
		bh = E
		bi = bc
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
	dd = int32(uint32(int32(uint32(z)>>(uint(be)%32))|z|dc)>>(uint(be)%32)) | dc
	de = 4
	df = int32(uint32(dd)>>(uint(de)%32)) | dd
	dg = int32(uint32(df)>>8) | df
	dh = int32(uint32(dg) >> 16)
	di = (dh|dg)<<(uint(be)%32) + de
	*(*int32)(unsafe.Add(a, uint32(E))) = di
	as = di << (uint(db) % 32)
	bf = E + 12
	dj = dh
	goto bo
bp:
	dk = 1
	m.StepsLeft = b - 1
	gm = Fn2827(m, dk, as)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == dk {
		bg = as
		bh = bf
		bi = dj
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
		n = e
		o = d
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
	gW = *(*int32)(unsafe.Add(a, _consts[30]))
	bo = base.B2i32(uint32(gW) <= uint32(t))
	goto bC
bD:
	if bo != 0 {
		Z = t
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, _consts[31]))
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
	g5 = Fn6285(m, bs)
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
		n = e
		o = d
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
	Fn6329(m, bA, bz, bx)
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
	hU = Fn6337(m, d)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = f
		k = c
		l = bC
		n = e
		o = d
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
		n = e
		o = d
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
	ij = *(*int32)(unsafe.Add(a, _consts[30]))
	bJ = base.B2i32(uint32(ij) <= uint32(u))
	goto ca
cb:
	if bJ != 0 {
		ad = u
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[31]))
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
	is = Fn6285(m, bN)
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
		n = e
		o = d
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
	Fn6329(m, bV, bU, bS)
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
		cI = e
		cJ = ec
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
	jk = *(*int32)(unsafe.Add(a, _consts[50]))
	aF = jk
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2819(m, aF, ag)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		j = aF
		k = c
		l = bX
		n = e
		o = ag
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
	ju = *(*int32)(unsafe.Add(a, _consts[51]))
	if 524286 < uint32(ju) {
		y = ez
		goto b
	}
	ai = b9
	ca = ez
	A = I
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
	jw = Fn5756(m, c, v, an)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		j = v
		k = c
		l = ai
		n = ca
		o = A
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
	aG = 0
	eB = 2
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
	K = cb
	ce = cc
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
	ch = K
	eR = cf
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
		n = x
		o = A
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
	cb = jH
	cc = jJ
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
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = cj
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
	jS = Fn2825(m, eD, 16, 18007040)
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
	K = eG
	ce = eF
	goto cU
c5:
	eG = eE
	goto c6
cV:
	m.StepsLeft = b - 1
	jY = Fn4985(m, J)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jZ = m.G1
	if jZ == eH {
		ci = B
		cj = K
		ck = ce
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
	eL = int32(uint32(int32(uint32(B)>>(uint(cg)%32))|B|eK)>>(uint(cg)%32)) | eK
	eM = 4
	eN = int32(uint32(eL)>>(uint(eM)%32)) | eL
	eO = int32(uint32(eN)>>8) | eN
	eP = int32(uint32(eO) >> 16)
	eQ = (eP|eO)<<(uint(cg)%32) + eM
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	aJ = eQ << (uint(eJ) % 32)
	ch = K + 12
	eR = eP
	goto c0
c1:
	eS = 1
	m.StepsLeft = b - 1
	j3 = Fn2827(m, eS, aJ)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == eS {
		ci = aJ
		cj = ch
		ck = eR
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
		n = x
		o = aM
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
	Fn6329(m, cr, co, cp)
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
	cs = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn2819(m, aP, h)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		j = v
		k = cu
		l = h
		n = x
		o = aP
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
		n = x
		o = aS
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
	Fn6329(m, cA, cx, cy)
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
func Fn5884(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b, d, aP, aQ, aR, as, at, au, g, h, b0, b1, b2, b3, b4 int32
	var b5, b6, r, b7, aS, av, ad, ae, b8, aT, aU, af, aw, b9, aV, ax int32
	var ca, aW, cb, cc, ag, cd, aX, aY, ce, cf, ay, cg, aZ, n, a0, ch int32
	var a1, a2, az, a3, ci, aA, a4, a5, a6, cj, ck, a7, V, o, q, j int32
	var f, cl, cm, a8, cn, co, W, a9, X, cp, ba, bb, aB, w, cq, cr int32
	var cs, ah, ct, bc, Y, ai, cu, bd, aC, cv, be, bf, aj, cw, aD, cx int32
	var cy, bg, ak, aE, cz, cA, cB, Z, cC, bh, bi, cD, cE, bj, bk, bl int32
	var bm, e, s, aF, bn, cF, cG, bo, p, t, aa, cH, aG, cI, al, aH int32
	var am, an, cJ, bp, bq, ao, ap, cK, br, cL, cM, cN, bs, aq, cO, bt int32
	var bu, cP, cQ, aI, bv, cR, bw, bx, by, aJ, cS, bz, aK, x, y, z int32
	var A, cT, aL, aM, aN, ar, ab, B, cU, cV, cW, cX, cY, cZ, aO, c0 int32
	var c1, ac, bA, u, c2, bB, C, D, E, v, F, G, H, I, J, c3 int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, c4, c5, c6, K, L, N, O int32
	var P, Q, R, S, T, U, c7, c8, c9, da, db, dc, k, dd, de, df int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	b = l0
	d = l1
	aP = l
	aQ = l
	aR = l
	as = l
	at = l
	au = l
	g = l
	h = l
n:
	b0 = m.G1
	if b0 == 2 {
		goto o
	}
	r = l
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	av = aP
	ad = aQ
	ae = aR
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	af = av
	aw = ae
t:
	b9 = m.G1
	if af != 0 {
		goto u
	}
	aV = 1
v:
	ax = 0
	ca = m.G1
	if base.B2i32(ca == ax)|base.B2i32(r == ax) != 0 {
		goto w
	}
	aW = ax
x:
	if aW != 0 {
		goto y
	}
	ag = aw
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	aZ = af
B:
	n = aZ
	a0 = ag
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	V = ad
	o = a0
	q = as
	j = at
	f = au
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	aB = n
	w = o
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	ah = aB
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	aj = ah
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(r == 1) != 0 {
		goto L
	}
	bg = d
M:
	ak = bg
	aE = aj
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
	Z = ak
P:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	bk = aE
	bl = V
	bm = w
R:
	e = Z
	s = bk
	aF = bl
	bn = bm
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	p = aF
	t = bn
	aa = q
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	al = aa
	aH = j
	am = g
	an = h
W:
	cJ = m.G1
	if cJ == 0 {
		goto X
	}
	ao = p
	ap = aH
Y:
	cK = m.G1
	if ap != 0 {
		goto Z
	}
	br = 1
aa:
	if br != 0 {
		goto ab
	}
	aq = ao
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
	bw = aq
	bx = ap
ae:
	by = bw
	aJ = bx
af:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
	bz = by
ah:
	aK = bz
	x = al
	y = aJ
	z = am
	A = an
g:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	ar = s
	ab = aK
	B = f
aj:
	cU = m.G1
	if cU == 0 {
		goto ak
	}
al:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 4) != 0 {
		goto am
	}
e:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	bB = ar
ao:
	C = e
	D = bB
	E = ab
	v = t
	F = x
	G = y
	H = B
	I = z
	J = A
b:
	c3 = m.G1
	if c3 == 0 {
		goto ap
	}
	bC = C
	bD = D
	bE = E
	bF = v
	bG = F
	bH = G
	bI = H
	bJ = I
	bK = J
aq:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 5) != 0 {
		goto ar
	}
as:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 40
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bQ
	d = bZ
	aP = bR
	aQ = bS
	aR = bT
	as = bU
	at = bV
	au = bW
	g = bX
	h = bY
	goto n
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = U
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 40
	m.StepsLeft = c
	return 0
o:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	r = b6
	goto p
q:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	av = 1
	ad = base.B2i32(uint32(aS&532676608) < 12582912)
	ae = aS
	goto r
s:
	if ad != 0 {
		n = av
		a0 = ae
		goto C
	}
	aT = 127
	aU = int32(uint32(ae)>>22) & aT
	af = base.B2i32(aU != aT)
	aw = aU
	goto t
u:
	aV = b9
	goto v
w:
	aW = aV
	goto x
y:
	m.StepsLeft = c - 1
	cb = Fn1919(m, d)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		K = d
		L = af
		N = ad
		O = aw
		P = as
		Q = at
		R = au
		S = g
		T = h
		U = 0
		goto a
	}
	ag = cb
	goto z
A:
	aX = 0
	if ag < aX {
		ay = aX
		goto h
	}
	aY = ag & 16777215
	ce = *(*int32)(unsafe.Add(a, _consts[17]))
	if ce <= aY {
		ay = 0
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY<<4)+uint32(_consts[18])))
	ay = cf
h:
	cg = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	aZ = cg
	goto B
D:
	a1 = b & 3
	a2 = d + 12
	if b == 0 {
		goto c
	}
	if a1 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az&31 != 26 {
		goto c
	}
	if az&127002 == 53274 {
		goto c
	}
	if az&131072 != 0 {
		goto au
	}
	a3 = 1610612736
av:
	aA = a3
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = a4 + n
	a6 = 66584576
	if aA&a6 != a6 {
		goto ax
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj+16))))
	a7 = ck
ay:
	V = a2
	o = a4
	q = base.B2i32(a7-16 < a5)
	j = a5
	f = a1
	goto E
c:
	ci = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aA = ci
	goto aw
au:
	a3 = 1879048193
	goto av
ax:
	a7 = int32(uint32(aA)>>17)&508 + 12
	goto ay
F:
	if q != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(d)))
		bb = 12288
		aB = base.B2i32(ba&bb != bb)
		w = ba
		goto G
	}
	if b == 0 {
		goto i
	}
	if f != 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm & -1073754113
i:
	a8 = d + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cn&32 != 0 {
		goto az
	}
	W = a8
aA:
	a9 = b + 16
	if o == 0 {
		goto j
	}
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, a9, W, o)
j:
	X = a9 + o
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cp)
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
az:
	co = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = co
	goto aA
H:
	if aB != 0 {
		ah = base.B2i32(w&18432 == 2048)
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = cs
	s = cr
	aF = V
	bn = w
	goto S
J:
	if ah != 0 {
		ak = d
		aE = ah
		goto N
	}
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	Y = d + 4
d:
	ai = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ai == 0 {
		goto aB
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if cu&8220 != 0 {
		goto aC
	}
	be = ai
aD:
	bf = be
aE:
	aj = bf
	goto K
k:
	switch d {
	case 0:
		Y = 18652948
		goto d
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if d&1 != 0 {
		goto aH
	}
	bc = 18654428
aI:
	Y = bc
	goto d
aG:
	Y = 18652944
	goto d
aF:
	Y = 18652940
	goto d
aH:
	bc = 18652876
	goto aI
aB:
	bf = 0
	goto aE
aC:
	bd = ai
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if cv&8220 != 0 {
		bd = aC
		goto aJ
	}
	be = aC
	goto aD
L:
	aD = 1
	m.StepsLeft = c - 1
	cx = Fn5886(m, aj, d, aD)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == aD {
		K = d
		L = aj
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = aD
		goto a
	}
	bg = cx
	goto M
O:
	m.StepsLeft = c - 1
	cA = Fn5887(m, ak)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		K = ak
		L = aE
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
	Z = cA
	goto P
Q:
	bh = Z + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	cD = base.B2i32(bi&32 == 0)
	if bi&32 == 0 {
		goto aK
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = cE
aL:
	bk = bj
	bl = Z + 12
	bm = cD
	goto R
aK:
	bj = bh
	goto aL
T:
	cG = *(*int32)(unsafe.Add(a, uint32(aF)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	p = bo
	t = cG
	aa = base.B2i32(bo&1073754112 != 8192)
	goto U
V:
	if aa != 0 {
		aK = p
		x = aa
		y = j
		z = g
		A = h
		goto g
	}
	if p&131072 != 0 {
		bC = e
		bD = s
		bE = p
		bF = t
		bG = aa
		bH = j
		bI = f
		bJ = g
		bK = h
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG == s {
		aK = p
		x = aG
		y = j
		z = g
		A = h
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	al = aG
	aH = 1
	am = cI
	an = base.B2i32(uint32(p&532676608) < 12582912)
	goto W
X:
	if an != 0 {
		by = p
		aJ = aH
		goto af
	}
	bp = 127
	bq = int32(uint32(p)>>22) & bp
	ao = bq
	ap = base.B2i32(bq != bp)
	goto Y
Z:
	br = cK
	goto aa
ab:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(r == 3) != 0 {
		goto aM
	}
	bs = ao
aN:
	aq = bs
	goto ac
aM:
	m.StepsLeft = c - 1
	cM = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		K = e
		L = s
		N = ao
		O = t
		P = al
		Q = ap
		R = f
		S = am
		T = an
		U = 3
		goto a
	}
	bs = cM
	goto aN
ad:
	bt = 0
	if aq < bt {
		aI = bt
		goto l
	}
	bu = aq & 16777215
	cP = *(*int32)(unsafe.Add(a, _consts[17]))
	if cP <= bu {
		aI = 0
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bu<<4)+uint32(_consts[18])))
	aI = cQ
l:
	bv = aI + 12
	cR = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = cR
	goto ae
ag:
	m.StepsLeft = c - 1
	Fn2967(m, al)
	a = m.M
	c = m.StepsLeft
	bz = aJ + am
	goto ah
ai:
	aL = 0
	aM = base.B2i32(f == aL) & base.B2i32(b != aL)
	if aM == aL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN | 8192
	if aN < 0 {
		C = e
		D = aN
		E = aM
		v = t
		F = x
		G = y
		H = f
		I = z
		J = A
		goto b
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	ar = base.B2i32(e == 0)
	ab = aM
	B = e & 3
	goto aj
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	goto aP
ak:
	if ar != 0 {
		goto e
	}
	if B != 0 {
		goto e
	}
	goto al
am:
	m.StepsLeft = c - 1
	Fn2819(m, b, e)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		K = e
		L = ar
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
	goto e
an:
	if ab != 0 {
		goto aQ
	}
aR:
	cZ = m.G0
	aO = cZ - 16
	m.G0 = aO
	c0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c0 == 0 {
		goto aS
	}
aT:
	m.G0 = aO + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&131072 != 0 {
		u = ac
		goto f
	}
	if e == 0 {
		u = ac
		goto f
	}
	if B != 0 {
		u = ac
		goto f
	}
	bA = ac | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	u = bA
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c2|u&262144 != 0 {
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
	bB = u
	goto ao
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cY | 4096
	goto aR
aS:
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = c1
	goto aT
ap:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	m.StepsLeft = c
	return b
ar:
	m.StepsLeft = c - 1
	Fn2443(m, 16786787, 0)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		K = bC
		L = bD
		N = bE
		O = bF
		P = bG
		Q = bH
		R = bI
		S = bJ
		T = bK
		U = 5
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bn, bo, bp, bq, br, v, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, b, K, aa, aM, S, r, s, L, aN, t, u, bD, bE, bF int32
	var bG, bH, bI, bJ, f, bK, bL, aO, T, U, bM, bN, aP, bO, bP, aQ int32
	var e, bQ, bR, aR, bS, ab, bT, bU, bV, N, aS, bW, O, bX, bY, bZ int32
	var b0, aT, d, b1, b2, V, b3, aU, b4, at, b5, b6, b7, b8, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, ac, cj, aV, au, aW, ck, cl int32
	var aX, cm, cn, aY, co, cp, cq, av, cr, cs, ct, cu, cv, aZ, cw, cx int32
	var cy, cz, cA, cB, cC, x, cD, cE, a0, cF, cG, ad, W, aw, X, cH int32
	var a1, a2, ae, af, cI, a3, cJ, cK, cL, a4, ag, cM, a5, a6, cN, cO int32
	var ax, a7, cP, a8, a9, ay, ah, cQ, cR, P, Q, C, D, cS, ba, B int32
	var Y, cT, cU, bb, bc, ai, aj, ak, cV, bd, cW, cX, cY, be, al, cZ int32
	var bf, bg, bh, bi, c0, c1, az, am, bj, bk, G, E, an, y, H, I int32
	var c2, c3, ao, aA, c4, c5, c6, aB, c7, bl, J, aC, aD, c8, F, c9 int32
	var da, db, R, dc, dd, de, ap, df, dg, dh, di, aq, dj, dk, bm, dl int32
	var Z, aE, aF, ar, aG, aH, aI, dm, dn, as, do, dp, dq, aJ, aK, aL int32
	var dr, ds, g, h, i, j, k, l, n, o, p, q, dt, du, dv, dw int32
	var dx, dy, w, dz, dA, dB int32
	z = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	b = l0
	K = l1
	aa = l2
	aM = z
	S = z
	r = z
	s = z
	L = z
	aN = z
	t = z
	u = z
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	f = z
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	T = aM
	U = aN
p:
	bM = m.G1
	if bM|T != 0 {
		goto q
	}
	e = K >> 1
r:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	ab = T
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	N = ab
v:
	aS = 1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	O = base.B2i32(N&aS == 0)
x:
	bX = m.G1
	if O|bX == 0 {
		d = N >> (uint(aS) % 32)
		goto y
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aT = L
A:
	d = aT
y:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	V = N
C:
	b3 = m.G1
	if V != 0 {
		goto D
	}
	aU = 1
E:
	if aU == 0 {
		P = V
		Q = O
		C = r
		D = s
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	ad = V
	W = O
	aw = r
	X = s
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	ae = ad
	af = aw
K:
	cI = m.G1
	if af != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
	ag = ae
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	a8 = ag
	a9 = af
Q:
	ay = a8
	ah = a9
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	P = ay
	Q = W
	C = ah
	D = X
c:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	B = P
	Y = Q
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	ai = Y
	aj = C
	ak = D
X:
	cV = m.G1
	if ak != 0 {
		goto Y
	}
	bd = 1
Z:
	if bd != 0 {
		goto aa
	}
	al = aj
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	G = e
	E = ai
	an = al
	y = ak
	H = t
	I = u
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	ao = B
	aA = an
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	aB = G
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	J = aB
	aC = ao
	aD = aA
aj:
	c8 = m.G1
	if c8 != 0 {
		goto ak
	}
	F = aC + E
al:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	R = aD
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	ap = E
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	aq = J
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Z = aq
	aE = F
	aF = ap
	ar = R
	aG = y
	aH = H
	aI = I
g:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	as = b
aw:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	aJ = as
	aK = Z
	aL = ar
h:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
b:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	by = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = bs
	K = bC
	aa = bt
	aM = bu
	S = bv
	r = bw
	s = bx
	L = by
	aN = bz
	t = bA
	u = bB
	goto l
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = q
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = p
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = c
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto n
o:
	bL = m.G0
	aO = bL - 16
	m.G0 = aO
	T = base.B2i32(K&1 == 0)
	U = aO
	goto p
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(f == aP) != 0 {
		goto aC
	}
	aQ = K
aD:
	e = aQ
	goto r
aC:
	m.StepsLeft = c - 1
	bO = Fn4254(m, K)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = b
		h = K
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 0
		goto a
	}
	aQ = bO
	goto aD
s:
	m.StepsLeft = c - 1
	bR = Fn4451(m, aa)
	a = m.M
	c = m.StepsLeft
	aR = 1
	bS = m.G1
	if bS == aR {
		g = b
		h = e
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = aR
		goto a
	}
	ab = bR
	goto t
u:
	m.StepsLeft = c - 1
	bU = Fn4313(m, ab, 511)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = b
		h = e
		i = ab
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 2
		goto a
	}
	N = bU
	goto v
w:
	O = S
	goto x
z:
	m.StepsLeft = c - 1
	bZ = Fn4254(m, N)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = b
		h = e
		i = N
		j = O
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 3
		goto a
	}
	aT = bZ
	goto A
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	V = base.B2i32(b2&1074288640 == 0)
	goto C
D:
	aU = b3
	goto E
F:
	at = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	A = b
aF:
	cc = m.G1
	if cc == 2 {
		goto aG
	}
	ac = at
aH:
	cj = m.G1
	if cj == 0 {
		goto aI
	}
	au = at
	aW = at
aJ:
	ck = m.G1
	if ck == 0 {
		goto aK
	}
aL:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(ac == aX) != 0 {
		goto aM
	}
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ac == 1) != 0 {
		goto aN
	}
aO:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ac == 2) != 0 {
		goto aP
	}
e:
	cB = m.G1
	if cB == 1 {
		g = b
		h = e
		i = V
		j = O
		k = r
		l = s
		n = d
		o = t
		p = u
		q = 4
		goto a
	}
	goto G
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	A = cb
	goto aF
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = av
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aZ
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = A
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aZ
	goto e
aG:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto aH
aI:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV&542720 == 0 {
		goto e
	}
	au = aV
	aW = base.B2i32(A == 0)
	goto aJ
aK:
	if aW != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	if au&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au & -16411
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn2457(m, A)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		av = 0
		goto f
	}
	goto d
aN:
	m.StepsLeft = c - 1
	Fn5950(m, A)
	a = m.M
	c = m.StepsLeft
	aY = 1
	co = m.G1
	if co == aY {
		av = aY
		goto f
	}
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn5951(m, A)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = 2
		goto f
	}
	goto e
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = base.B2i32(x&8192 == 0)
	if x&8192 == 0 {
		P = x
		Q = cD
		C = r
		D = s
		goto c
	}
	cE = base.B2i32(b == 0)
	if b == 0 {
		P = x
		Q = cE
		C = r
		D = s
		goto c
	}
	a0 = b & 3
	if a0 != 0 {
		P = x
		Q = a0
		C = r
		D = s
		goto c
	}
	cF = base.B2i32(x&1073745920 == 0)
	if x&1073745920 == 0 {
		P = x
		Q = cF
		C = r
		D = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ad = x
	W = cG
	aw = 1
	X = base.B2i32(uint32(x&532676608) < 12582912)
	goto I
J:
	if X != 0 {
		ay = ad
		ah = aw
		goto R
	}
	a1 = 127
	a2 = int32(uint32(ad)>>22) & a1
	ae = a2
	af = base.B2i32(a2 != a1)
	goto K
L:
	a3 = cI
	goto M
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	a4 = ae
aR:
	ag = a4
	goto O
aQ:
	m.StepsLeft = c - 1
	cK = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = b
		h = e
		i = ae
		j = W
		k = af
		l = X
		n = d
		o = t
		p = u
		q = 5
		goto a
	}
	a4 = cK
	goto aR
P:
	a5 = 0
	if ag < a5 {
		ax = a5
		goto i
	}
	a6 = ag & 16777215
	cN = *(*int32)(unsafe.Add(a, _consts[17]))
	if cN <= a6 {
		ax = 0
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[18])))
	ax = cO
i:
	a7 = ax + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto Q
S:
	m.StepsLeft = c - 1
	Fn5875(m, b, W, 0, ah)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = b
		h = e
		i = ay
		j = W
		k = ah
		l = X
		n = d
		o = t
		p = u
		q = 6
		goto a
	}
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = ba
	Y = base.B2i32(e < 0-ba)
	goto V
W:
	if Y != 0 {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	if B <= e {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = 127
	bc = int32(uint32(cU)>>22) & bb
	ai = e >> 31 & B
	aj = bc
	ak = base.B2i32(bc != bb)
	goto X
Y:
	bd = cV
	goto Z
aa:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 7) != 0 {
		goto aS
	}
	be = aj
aT:
	al = be
	goto ab
aS:
	m.StepsLeft = c - 1
	cX = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = b
		h = e
		i = B
		j = ai
		k = aj
		l = ak
		n = d
		o = t
		p = u
		q = 7
		goto a
	}
	be = cX
	goto aT
ac:
	bf = e + ai
	bg = b + 16
	bh = 0
	if al < bh {
		az = bh
		goto j
	}
	bi = al & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[17]))
	if c0 <= bi {
		az = 0
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[18])))
	az = c1
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&8192 != 0 {
		bj = am & 3145728
		bk = *(*int32)(unsafe.Add(a, uint32(bg)))
		G = bk + bf
		E = bk
		an = am
		y = az
		H = bj
		I = base.B2i32(bj == 2097152)
		goto ad
	}
	aJ = b
	aK = bf + bg
	aL = am
	goto h
ae:
	if I != 0 {
		J = G
		aC = B
		aD = an
		goto aj
	}
	if H != 1048576 {
		aJ = b
		aK = G
		aL = an
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d)
	c3 = base.B2i32(d&128 == 0)
	if d&128 == 0 {
		goto b
	}
	ao = B + E
	aA = c3
	goto af
ag:
	m.StepsLeft = c - 1
	c5 = Fn1960(m, G, ao, y)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = b
		h = G
		i = ao
		j = E
		k = aA
		l = y
		n = d
		o = H
		p = I
		q = 8
		goto a
	}
	aB = c5
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aB <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b))) = bl&-3145729 | 2097152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl | 3145728
	goto b
ak:
	F = aC
	goto al
am:
	m.StepsLeft = c - 1
	da = Fn5463(m, y, E, J, F)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = b
		h = J
		i = F
		j = E
		k = aD
		l = y
		n = d
		o = H
		p = I
		q = 9
		goto a
	}
	R = da
	goto an
ao:
	m.StepsLeft = c - 1
	dd = Fn1960(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = b
		h = J
		i = F
		j = E
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 10
		goto a
	}
	ap = dd
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d)
	goto ar
as:
	m.StepsLeft = c - 1
	dh = Fn1960(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = b
		h = J
		i = F
		j = ap
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 11
		goto a
	}
	aq = dh
	goto at
au:
	if aq <= 0 {
		goto aU
	}
	if d&128 != 0 {
		goto aV
	}
	bm = 0
aW:
	if bm != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl & -3145729
	goto b
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk | 3145728
	goto b
aV:
	bm = base.B2i32(aq == ap)
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	dn = *(*int32)(unsafe.Add(a, _consts[2]))
	as = dn
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn2345(m, as, 16845202, U)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = as
		h = Z
		i = aE
		j = aF
		k = ar
		l = aG
		n = d
		o = aH
		p = aI
		q = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL & -3145729
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	goto b
aB:
	m.G0 = U + 16
	m.StepsLeft = c
	return aa
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, br, bs, bt, bu, bv, z, bw, bx, by, bz, bA, bB, O, P, c int32
	var aA, Q, aB, bC, bD, bE, bF, bG, bH, bI, h, bJ, aC, aD, al, q int32
	var bK, aE, bL, bM, e, bN, bO, aF, aG, R, G, bP, aH, bQ, bR, aI int32
	var bS, aJ, S, bT, aK, aL, bU, bV, T, bW, U, f, bX, bY, V, bZ int32
	var W, b0, b1, aM, am, A, b2, b3, b4, aN, b5, aO, b6, b7, b8, aP int32
	var b9, ca, cb, X, Y, Z, B, cc, cd, ce, d, cf, cg, aQ, aR, H int32
	var C, ch, aS, ci, cj, ck, I, cl, aT, cm, cn, co, cp, cq, aU, cr int32
	var cs, r, aa, ct, cu, cv, cw, cx, cy, cz, J, cA, an, cB, cC, aV int32
	var aW, aX, ao, cD, aY, cE, cF, cG, aZ, cH, cI, cJ, cK, cL, cM, cN int32
	var ab, cO, cP, cQ, cR, cS, cT, a0, cU, cV, cW, cX, cY, a1, cZ, a2 int32
	var c0, a3, a4, a5, a6, ap, c1, a7, c2, c3, t, c4, D, aq, c5, a8 int32
	var g, c6, a9, ar, ba, ac, bb, c7, bc, bd, as, be, at, c8, au, u int32
	var bf, c9, bg, bh, da, bi, bj, db, av, bk, dc, ad, dd, ae, af, ag int32
	var i, de, ah, df, dg, dh, di, ai, E, aj, dj, dk, dl, K, dm, L int32
	var dn, do, dp, bl, aw, ax, dq, ak, dr, ds, dt, bm, v, w, x, s int32
	var y, du, bn, bo, bp, bq, ay, dv, dw, dx, az, dy, dz, dA, j, k int32
	var l, n, o, p, dB, dC, dD, dE, dF, dG, F, dH, dI, dJ int32
	_ = cG
	N = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	O = l0
	P = l1
	c = l2
	aA = N
	Q = N
	aB = N
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	h = N
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	al = aA
	q = aB
n:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto o
	}
	e = O
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	R = P
	G = al
r:
	bP = m.G1
	if G != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	S = R
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	U = S
	f = Q
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	V = U
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	am = V
	A = G
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	X = e
	Y = am
	Z = A
	B = f
D:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	d = Z
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	H = X
	C = Y
H:
	ch = m.G1
	if H != 0 {
		goto I
	}
	aS = 1
J:
	if aS != 0 {
		goto K
	}
	a1 = H
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	a4 = a1
	a5 = C
N:
	a6 = a4
	ap = a5
O:
	c1 = m.G1
	if c1 == 0 {
		goto P
	}
	ae = a6
	af = ap
	ag = d
	i = B
f:
	de = m.G1
	if de != 0 {
		goto Q
	}
	ah = base.B2i32(uint32(ae) < 4194304)
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	ai = ah
	E = af
	aj = ag
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	K = aj
V:
	dm = m.G1
	if dm != 0 {
		goto W
	}
	L = q + 12
X:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	dp = m.G1
	if dp == 0 {
		v = L
		w = E
		x = c
		s = K
		y = i
		goto b
	}
	bl = L
	aw = E
	ax = K
aa:
	dq = m.G1
	if dq != 0 {
		goto ab
	}
	ak = q + 12
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
	bm = ax
ae:
	v = ak
	w = aw
	x = c
	s = bm
	y = i
b:
	du = m.G1
	if du == 0 {
		goto af
	}
	bn = v
	bo = w
	bp = x
	bq = s
	ay = y
ag:
	dv = m.G1
	if dv == 0 {
		goto ah
	}
	az = bn
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
ak:
	dA = m.G1
	if dA == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	by = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	O = bw
	P = bB
	c = bx
	aA = bz
	Q = by
	aB = bA
	goto j
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = p
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = q
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return 0
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto l
m:
	aC = m.G0
	aD = aC - 16
	m.G0 = aD
	al = aC
	q = aD
	goto n
o:
	m.StepsLeft = b - 1
	bL = Fn6184(m, O, P, 40960)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		j = O
		k = P
		l = c
		n = al
		o = Q
		p = 0
		goto a
	}
	e = bL
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = 127
	aG = int32(uint32(bO)>>22) & aF
	R = aG
	G = base.B2i32(aG != aF)
	goto r
s:
	aH = bP
	goto t
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto am
	}
	aJ = R
an:
	S = aJ
	goto v
am:
	m.StepsLeft = b - 1
	bR = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bS = m.G1
	if bS == aI {
		j = e
		k = R
		l = c
		n = G
		o = Q
		p = aI
		goto a
	}
	aJ = bR
	goto an
w:
	aK = 0
	if S < aK {
		T = aK
		goto g
	}
	aL = S & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[17]))
	if bU <= aL {
		T = 0
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[18])))
	T = bV
g:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T+71))))
	U = bW & 1
	f = T
	goto x
y:
	if U != 0 {
		bn = e
		bo = U
		bp = c
		bq = G
		ay = f
		goto ag
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	V = bY
	goto z
A:
	if V == 0 {
		goto ao
	}
	W = c + 16
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0&32 != 0 {
		goto ap
	}
	aM = W
aq:
	if aM == 0 {
		goto ar
	}
	am = base.B2i32(uint32(e) < 4194304)
	A = W
	goto B
ao:
	v = e
	w = V
	x = c
	s = c
	y = f
	goto b
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = b1
	goto aq
ar:
	v = e
	w = W
	x = c
	s = c
	y = f
	goto b
C:
	if am == 0 {
		goto as
	}
at:
	aN = e & 1048576
	if aN != 0 {
		ae = e
		af = aN
		ag = A
		i = f
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&3145728 == 1048576 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	b6 = base.B2i32(f != aO)
	if f != aO {
		ae = e
		af = b6
		ag = A
		i = f
		goto f
	}
d:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7&32 != 0 {
		goto au
	}
	aP = A
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	X = cb
	Y = b9
	Z = aP
	B = ca
	goto D
as:
	b3 = *(*int32)(unsafe.Add(a, _consts[53]))
	if f == b3 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b4 == 1 {
		goto d
	}
	goto at
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = b8
	goto av
E:
	m.StepsLeft = b - 1
	cd = Fn5881(m, X, Z, Y, B)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		j = X
		k = Y
		l = c
		n = Z
		o = B
		p = 2
		goto a
	}
	d = cd
	goto F
G:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = 127
	aR = int32(uint32(cg)>>22) & aQ
	H = base.B2i32(aR != aQ)
	C = aR
	goto H
I:
	aS = ch
	goto J
K:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 3) != 0 {
		goto aw
	}
	I = H
ax:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 4) != 0 {
		goto ay
	}
az:
	cY = m.G1
	if cY == 0 {
		a6 = I
		ap = C
		goto O
	}
	a1 = I
	goto L
aw:
	m.StepsLeft = b - 1
	cj = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = H
		k = C
		l = c
		n = d
		o = B
		p = 3
		goto a
	}
	I = cj
	goto ax
ay:
	aT = 0
	cm = m.G1
	if cm == 2 {
		goto aA
	}
	r = d
	aa = I
aB:
	ct = m.G1
	if ct == 2 {
		goto aC
	}
	J = aT
aD:
	cA = m.G1
	if cA != 0 {
		goto aE
	}
	an = base.B2i32(r == 0)
aF:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto aG
	}
	if an != 0 {
		goto e
	}
	if r&3 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if aV&2048 != 0 {
		goto e
	}
	aW = base.B2i32(aV&16415 != 16389)
aH:
	if aW != 0 {
		goto aI
	}
	aX = 1
aJ:
	ao = 0
	cD = m.G1
	if base.B2i32(cD == ao)|base.B2i32(J == ao) != 0 {
		goto aK
	}
	aY = ao
aL:
	if aY != 0 {
		goto aM
	}
aN:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(J == 1) != 0 {
		goto aO
	}
aP:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(J == 2) != 0 {
		goto aQ
	}
aR:
	cK = m.G1
	if cK == 0 {
		goto h
	}
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(J == 3) != 0 {
		goto aS
	}
aT:
	cN = m.G1
	if cN == 0 {
		goto aU
	}
h:
	cX = m.G1
	if cX == 1 {
		j = I
		k = C
		l = c
		n = d
		o = B
		p = 4
		goto a
	}
	goto az
aA:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	r = cr
	aa = cs
	goto aB
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ab
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = r
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aa
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto h
aC:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	J = cz
	goto aD
aE:
	an = aT
	goto aF
aG:
	aW = an
	goto aH
aI:
	aX = cB
	goto aJ
aK:
	aY = aX
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5918(m, r)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ab = 0
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	cG = Fn1941(m, aa)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cH = m.G1
	if cH == aZ {
		ab = aZ
		goto c
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1947(m, r, aa)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ab = 2
		goto c
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2455(m, r)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ab = 3
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a2 = C << 22
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = a2 | c0&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	a4 = a3
	a5 = a2
	goto N
P:
	a7 = d + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c2&32 != 0 {
		goto aV
	}
	t = a7
aW:
	c4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = t + c4
	if uint32(t) < uint32(D) {
		goto aX
	}
	a8 = c
	g = t
aY:
	c6 = base.B2i32(uint32(D) <= uint32(g))
	if uint32(D) <= uint32(g) {
		v = c6
		w = ap
		x = a8
		s = d
		y = g
		goto b
	}
	a9 = D - g
	ar = a9 & 3
	if ar != 0 {
		goto aZ
	}
	be = ar
	at = g
a0:
	c8 = base.B2i32(4294967292 < uint32(g-D))
	if 4294967292 < uint32(g-D) {
		v = c8
		w = be
		x = at
		s = d
		y = g
		goto b
	}
	au = g + a9
	u = at
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((bf-65)&255) <= 25 {
		goto a2
	}
a3:
	bg = u + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if uint32((bh-65)&255) <= 25 {
		goto a4
	}
a5:
	bi = u + 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if uint32((bj-65)&255) <= 25 {
		goto a6
	}
a7:
	av = u + 3
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32((bk-65)&255) <= 25 {
		goto a8
	}
a9:
	ad = u + 4
	dd = base.B2i32(au != ad)
	if au != ad {
		u = ad
		goto a1
	}
	v = dd
	w = av
	x = ad
	s = d
	y = au
	goto b
aV:
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	t = c3
	goto aW
aX:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((aq-97)&255) <= 25 {
		goto ba
	}
bb:
	a8 = aq
	g = t + 1
	goto aY
ba:
	c5 = aq - 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c5)
	goto bb
aZ:
	ba = ar
	ac = g
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((bb-65)&255) <= 25 {
		goto bd
	}
be:
	bc = 1
	bd = ac + bc
	as = ba - bc
	if as != 0 {
		ba = as
		ac = bd
		goto bc
	}
	be = as
	at = bd
	goto a0
bd:
	c7 = bb | 32
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(c7)
	goto be
a2:
	c9 = bf | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c9)
	goto a3
a4:
	da = bh | 32
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(da)
	goto a5
a6:
	db = bj | 32
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(db)
	goto a7
a8:
	dc = bk | 32
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(dc)
	goto a9
Q:
	ah = ae
	goto R
S:
	if ah != 0 {
		bl = ah
		aw = af
		ax = ag
		goto aa
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dh = *(*int32)(unsafe.Add(a, _consts[52]))
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = di
	E = dg
	aj = dh
	goto T
U:
	m.StepsLeft = b - 1
	dk = Fn5881(m, ai, 0, E, aj)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = ai
		k = E
		l = c
		n = aj
		o = i
		p = 5
		goto a
	}
	K = dk
	goto V
W:
	L = ai
	goto X
Y:
	m.StepsLeft = b - 1
	Fn6185(m, c, K, L, i)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = L
		k = E
		l = c
		n = K
		o = i
		p = 6
		goto a
	}
	goto Z
ab:
	ak = bl
	goto ac
ad:
	m.StepsLeft = b - 1
	ds = Fn6186(m, c, ak, i)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ak
		k = aw
		l = c
		n = ax
		o = i
		p = 7
		goto a
	}
	bm = ds
	goto ae
af:
	m.G0 = q + 16
	m.StepsLeft = b
	return s
ah:
	dw = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dw
	dx = *(*int32)(unsafe.Add(a, _consts[54]))
	az = dx
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16807987, q)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = az
		k = bo
		l = bp
		n = bq
		o = ay
		p = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cU, cV, cW, cX, cY, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, o, aK, d, bI, W, aq, bJ, O, H, I, J, K int32
	var L, dc, dd, de, df, dg, dh, di, i, dj, dk, bK, dl, p, c, dm int32
	var dn, X, do, bL, dp, dq, aL, dr, Y, ar, ds, bM, dt, bN, bO, du int32
	var aM, aN, P, dv, Q, dw, dx, dy, dz, dA, Z, dB, dC, dD, dE, dF int32
	var aO, aP, aa, bP, bQ, dG, dH, dI, dJ, dK, dL, dM, aQ, dN, dO, aR int32
	var bR, dP, aS, bS, as, dQ, dR, at, dS, bT, bU, dT, dU, aT, dV, dW int32
	var dX, dY, aU, dZ, d0, bV, d1, bW, d2, bX, bY, bZ, d3, d4, d5, d6 int32
	var d7, d8, ab, d9, ea, eb, b0, b1, ec, ac, ed, b2, au, f, aV, ee int32
	var b3, b4, b5, j, b6, R, N, aW, E, b7, av, aX, aY, ef, b8, b9 int32
	var aZ, aw, ad, a0, eg, eh, ei, F, ej, ca, cb, ek, cc, ax, ay, G int32
	var k, l, el, em, en, n, eo, ae, ep, eq, a1, cd, a2, a3, a4, ce int32
	var cf, az, a5, a6, er, es, et, S, aA, a7, eu, cg, ch, aB, ci, T int32
	var af, U, ag, ev, ew, ah, ai, ex, ey, ez, a8, eA, eB, a9, aj, aC int32
	var ak, aD, V, al, aE, am, an, ao, eC, eD, aF, eE, eF, eG, ap, eH int32
	var cj, eI, eJ, ba, bb, bc, aG, bd, be, aH, eK, ck, cl, bf, cm, cn int32
	var co, cp, cq, bg, bh, bi, bj, bk, bl, bm, aI, bn, bo, bp, eL, bq int32
	var cr, br, bs, cs, ct, eM, cu, cv, cw, cx, cy, cz, bt, cA, cB, cC int32
	var cD, cE, cF, eN, cG, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, eO, eP, aJ, eQ, eR, eS, bH, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, eT, eU, eV, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, eW, eX, eY, eZ, e0, e1, g, e2, e3 int32
	var e4 int32
	h = 0
	cU = m.G1
	if cU == 2 {
		goto f
	}
	o = l0
	aK = l1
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
	X = aK
m:
	do = m.G1
	bL = 0
	if base.B2i32(do == bL)|base.B2i32(i == bL) != 0 {
		goto n
	}
	aL = aq
o:
	dr = m.G1
	if dr == 0 {
		cw = o
		cx = X
		cy = p
		cz = W
		bt = aL
		cA = O
		cB = H
		cC = I
		cD = J
		cE = K
		cF = L
		goto p
	}
	Y = X
	ar = aL
q:
	ds = m.G1
	if ds == 0 {
		goto r
	}
	aN = o
	P = W
s:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ac = aN
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	au = p
	f = ar
	aV = O
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	b3 = au
	b4 = aV
	b5 = I
	j = J
y:
	b6 = ac
	R = Y
	N = b3
	aW = P
	E = b4
	b7 = H
	av = b5
	aX = K
	aY = L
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
	ad = aW
	a0 = b7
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
	ay = a0
	G = av
	k = aX
	l = aY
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
	az = F
	a5 = R
	a6 = N
L:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	S = az
	aA = a5
	a7 = a6
P:
	eu = m.G1
	if eu == 0 {
		goto Q
	}
	T = a7
	af = n
	U = E
	ag = ae
R:
	ev = m.G1
	if ev == 0 {
		goto S
	}
	ah = S
	ai = aA
T:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	a8 = f
V:
	eA = m.G1
	if eA == 0 {
		goto W
	}
	a9 = ah
	aj = ai
	aC = T
	ak = af
	aD = a8
	V = U
	al = ag
	aE = G
	am = j
	an = k
	ao = l
b:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	aF = a9
Y:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	ap = aD
aa:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
	cm = aF
	cn = aC
	co = ak
	cp = V
	cq = aE
ac:
	bg = cm
	bh = aj
	bi = cn
	bj = co
	bk = ap
	bl = cp
	bm = al
	aI = cq
	bn = am
	bo = an
	bp = ao
c:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	cu = bg
	cv = bi
ae:
	cw = cu
	cx = bh
	cy = cv
	cz = bj
	bt = bk
	cA = bl
	cB = bm
	cC = aI
	cD = bn
	cE = bo
	cF = bp
p:
	eN = m.G1
	if eN == 0 {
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
	eO = m.G1
	if eO == 0 {
		goto ah
	}
	aJ = cG
ai:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(bB == 7) != 0 {
		goto aj
	}
ak:
	eS = m.G1
	if eS == 0 {
		goto al
	}
	bH = aJ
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
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(cO == 8) != 0 {
		goto an
	}
ao:
	eV = m.G1
	if eV == 0 {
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
	aK = db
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
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = D
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e1)))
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
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 52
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
		Y = aK
		ar = aq
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	X = dn
	goto m
n:
	m.StepsLeft = b - 1
	dp = Fn5911(m, X, o)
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
	aL = dp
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
	aM = bM
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	aN = bO
	P = aM
	goto s
aq:
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	aM = du
	goto ar
t:
	Q = 0
	dw = m.G1
	if dw == 2 {
		goto as
	}
	aO = Q
	aP = Q
	aa = 18006692
	bP = Q
	bQ = Q
at:
	dG = m.G1
	if dG == 2 {
		goto au
	}
	aQ = Q
av:
	dN = m.G1
	if dN == 0 {
		goto aw
	}
	aS = bP
	bS = Q
	as = bQ
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	at = aO
az:
	dS = m.G1
	bT = 0
	if base.B2i32(dS == bT)|base.B2i32(aQ == bT) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	aT = at
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aU = as
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aQ == 1) != 0 {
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
		q = aN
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
	aO = dB
	aP = dC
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
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aS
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
	aQ = dM
	goto av
aw:
	dO = m.G0
	aR = dO - 16
	m.G0 = aR
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bR
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+60))))
	aS = aR
	bS = base.B2i32(dP&2 == 0)
	as = bR
	goto ax
ay:
	if bS != 0 {
		aT = aO
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, _consts[46]))
	at = dR
	goto az
aA:
	bU = 0
	m.StepsLeft = b - 1
	Fn2345(m, at, 16887556, bU)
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
	aU = dY
	goto aF
aG:
	m.StepsLeft = b - 1
	d0 = Fn2823(m, aU, aT, 0, aP, aa, 24)
	a = m.M
	b = m.StepsLeft
	bV = 1
	d1 = m.G1
	if d1 == bV {
		bX = aT
		bY = aU
		bZ = bV
		goto e
	}
	bW = d0
	goto aH
aI:
	m.G0 = aS + 16
	b0 = bW
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	b2 = p + P
	au = base.B2i32(uint32(b2) <= uint32(P))
	f = b2
	aV = 0
	goto w
x:
	if au != 0 {
		a9 = ac
		aj = Y
		aC = au
		ak = P
		aD = f
		V = aV
		al = H
		aE = I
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
	b8 = f - aW
	b9 = base.I32_div_u_s(int32(2147483627), N)
	if uint32(b9) < uint32(b8) {
		goto aJ
	}
	aZ = N*b8 + 20
aK:
	aw = aZ + 12
	ad = aZ
	a0 = b9
	goto B
aJ:
	aZ = 2147483647
	goto aK
C:
	m.StepsLeft = b - 1
	eh = Fn2944(m, aw)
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
		y = a0
		z = av
		A = j
		B = aX
		C = aY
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
		aA = R
		a7 = N
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = eq + 20
	cd = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	if cd != 0 {
		goto aL
	}
	a4 = a1
aM:
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	cf = base.B2i32(n < 0)
	if n < 0 {
		bH = ce
		cH = cf
		cI = d
		cJ = a4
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
	az = ce
	a5 = cf
	a6 = a4
	goto L
aL:
	a2 = cd
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	Fn2967(m, a2)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		a2 = a3
		goto aN
	}
	a4 = a3
	goto aM
M:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16847538, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		q = az
		r = a5
		s = d
		t = a6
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
	cg = a7 + 1
	ch = n + E
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = base.B2i32(uint32(aB) < uint32(f))
	if uint32(aB) < uint32(f) {
		b6 = S
		R = aA
		N = cg
		aW = aB
		E = ch
		b7 = ci
		av = G
		aX = k
		aY = l
		goto z
	}
	T = cg
	af = aB
	U = ch
	ag = ci
	goto R
S:
	if T != 2 {
		a9 = S
		aj = aA
		aC = T
		ak = af
		aD = f
		V = U
		al = ag
		aE = G
		am = j
		an = k
		ao = l
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = S + 12
	ai = ew
	goto T
U:
	m.StepsLeft = b - 1
	ey = Fn5881(m, ai, ah, U, d)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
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
	a8 = ey
	goto V
W:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = ah
	bh = ai
	bi = T
	bj = af
	bk = a8
	bl = U
	bm = ag
	aI = eB
	bn = j
	bo = k
	bp = l
	goto c
X:
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = eD
	goto Y
Z:
	m.StepsLeft = b - 1
	eF = Fn5881(m, aF, 0, V, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		q = aF
		r = aj
		s = d
		t = aC
		u = ak
		v = aD
		w = c
		x = V
		y = al
		z = aE
		A = am
		B = an
		C = ao
		D = 6
		goto a
	}
	ap = eF
	goto aa
ab:
	cj = ap + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if eI&32 != 0 {
		goto aO
	}
	ba = cj
aP:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	if bc == 0 {
		bg = bc
		bh = aj
		bi = ba
		bj = ak
		bk = ap
		bl = V
		bm = al
		aI = bb
		bn = am
		bo = an
		bp = ao
		goto c
	}
	aG = bc
	bd = ba
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = aG + 4
	aH = *(*int32)(unsafe.Add(a, uint32(be)))
	if aH != 0 {
		goto aR
	}
	ck = 0
aS:
	cl = ck + bd
	bf = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if bf != 0 {
		aG = bf
		bd = cl
		goto aQ
	}
	cm = bf
	cn = cl
	co = aH
	cp = be
	cq = bb
	goto ac
aO:
	eJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ba = eJ
	goto aP
aR:
	if aH != 0 {
		goto aT
	}
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(be)))
	ck = eK
	goto aS
aT:
	base.MemoryCopy(m, bd, aG+12, aH)
	goto aU
ad:
	bq = aI + 20
	cr = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	if cr != 0 {
		goto aV
	}
	cs = bq
aW:
	ct = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ct
	eM = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eM
	cv = cs
	goto ae
aV:
	br = cr
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn2967(m, br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		br = bs
		goto aX
	}
	cs = bs
	goto aW
af:
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
ah:
	eP = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = eP
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16847538, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		q = aJ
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
	Fn2345(m, bH, 16875438, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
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
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, V, bD, bE, bF, bG, D, W, x, aI, bH int32
	var bI, bJ, bK, bL, bM, bN, aJ, bO, aK, bP, aL, X, bQ, aM, bR, bS int32
	var bT, bU, bV, f, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aN, Y, Z, aO, aa, au, d, aP, E, y, ab, F, av, b9, ca int32
	var cb, cc, cd, ce, cf, i, cg, ch, aQ, ci, ac, k, ad, cj, aR, ck int32
	var cl, c, cm, ae, cn, g, aS, aT, aU, G, e, co, aV, aW, aw, w int32
	var z, cp, af, cq, cr, aX, cs, ag, ct, cu, cv, ax, cw, ah, cx, H int32
	var I, cy, aY, cz, cA, ay, cB, ai, cC, az, cD, aA, aB, A, aj, ak int32
	var J, cE, B, aC, cF, cG, cH, al, cI, cJ, cK, aZ, cL, am, a0, a1 int32
	var a2, cM, a3, a4, a5, a6, a7, C, a8, aD, v, cN, cO, K, a9, cP int32
	var L, ba, an, ao, ap, cQ, cR, cS, aE, cT, aF, bb, N, O, cU, bc int32
	var P, Q, cV, cW, cX, cY, bd, R, cZ, c0, c1, aq, c2, c3, c4, ar int32
	var S, T, U, c5, as, be, bf, bg, bh, bi, bj, bk, bl, bm, c6, bn int32
	var bo, bp, aG, bq, br, c7, c8, aH, c9, da, db, l, n, o, p, q int32
	var r, s, t, u, dc, dd, de, df, dg, dh, h, di, dj, dk, bs, bt int32
	var bu, bv, bw, dl, bx, dm, dn, do, dp, dq, dr, ds, at, dt, du, dv int32
	_ = c3
	j = 0
	by = m.G1
	if by == 2 {
		goto d
	}
	D = l0
	W = l1
	x = l2
	aI = j
e:
	bH = m.G1
	if bH == 2 {
		goto f
	}
	aJ = j
g:
	bO = m.G1
	if bO == 0 {
		goto h
	}
	X = aI
i:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(aJ == aM) != 0 {
		goto j
	}
	bx = D
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	D = bD
	W = bE
	x = bF
	aI = bG
	goto e
m:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bs
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bv
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	m.StepsLeft = b
	return 0
f:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aJ = bN
	goto g
h:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if aK&1040384 != 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aL = bP
o:
	X = aL
	goto i
n:
	aL = int32(uint32(aK)>>13) & 127
	goto o
j:
	bR = m.G1
	if bR == 2 {
		goto p
	}
	aN = j
	Y = j
	Z = j
	aO = j
	aa = j
	au = j
	d = x
	aP = j
	E = X
	y = D
	ab = j
	F = 3689
	av = W
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	i = j
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	ac = aN
	k = aO
	ad = aP
u:
	cj = m.G1
	aR = 0
	if base.B2i32(cj == aR)|base.B2i32(i == aR) != 0 {
		goto v
	}
	c = au
w:
	cm = m.G1
	if cm != 0 {
		goto x
	}
	ae = base.B2i32(y <= 0)
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	g = ab
A:
	aS = ae
	aT = Y
	aU = Z
	G = aa
	e = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto C
	}
	aw = aS
	w = aT
	z = aU
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	af = aw
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	ag = af
H:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	ax = ag
J:
	cw = m.G1
	if cw == 0 {
		ar = ax
		S = w
		T = z
		U = G
		goto b
	}
	ah = ax
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	H = z
	I = G
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ay = w
O:
	cB = m.G1
	if cB != 0 {
		goto P
	}
	ai = base.B2i32(ay == 0)
Q:
	cC = m.G1
	if cC == 0 {
		goto R
	}
	A = ah
	aj = ai
	ak = H
	J = I
S:
	cE = m.G1
	if cE|ak == 0 {
		goto T
	}
	B = aj
	aC = ak
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	al = aC
W:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aZ = al
Y:
	cL = m.G1
	if cL == 0 {
		goto Z
	}
	a1 = B
	a2 = aZ
aa:
	cM = m.G1
	if cM == 0 {
		goto ab
	}
	a5 = a1
	a6 = a2
	a7 = J
ac:
	C = A
	a8 = a5
	aD = a6
	v = a7
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	an = C
	ao = a8
	ap = aD
af:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aE = an
ah:
	cT = m.G1
	if cT == 0 {
		ar = aE
		S = ao
		T = ap
		U = v
		goto b
	}
	aF = aE
	bb = ao
	N = ap
	O = v
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	P = aF
	Q = bb
ak:
	cV = m.G1
	if cV|P == 0 {
		R = Q >> 1
		goto al
	}
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 7) != 0 {
		goto am
	}
	bd = Q
an:
	R = bd
al:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	aq = P
ap:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
ar:
	ar = aq
	S = R
	T = N
	U = O
b:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	bf = ar
	bg = e
at:
	bh = bf
	bi = S
	bj = T
	bk = U
	bl = bg
	bm = g
au:
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	bn = bh
	bo = bi
	bp = bj
	aG = bk
	bq = bl
	br = bm
aw:
	c7 = m.G1
	if c7 == 0 {
		goto ax
	}
	aH = d
ay:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 10) != 0 {
		goto az
	}
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dl = m.G1
	if dl == 1 {
		goto m
	}
	bx = bw
	goto k
p:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 52
	bV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = b8
	Y = b0
	Z = b1
	aO = b2
	aa = b3
	au = b4
	d = bW
	aP = b5
	E = b7
	y = bX
	ab = b6
	F = bZ
	av = bY
	goto q
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 52
	bs = D
	bt = W
	bu = x
	bv = X
	bw = 0
	goto c
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	i = cf
	goto s
t:
	ch = m.G0
	aQ = ch - 16
	m.G0 = aQ
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = ci
	k = aQ
	ad = 0
	goto u
v:
	m.StepsLeft = b - 1
	ck = Fn1414(m, ac, y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		l = ac
		n = Y
		o = Z
		p = aa
		q = au
		r = d
		s = ad
		t = ab
		u = 0
		goto a
	}
	c = ck
	goto w
x:
	ae = ac
	goto y
z:
	if ae != 0 {
		bh = ae
		bi = Y
		bj = Z
		bk = aa
		bl = ad
		bm = ab
		goto au
	}
	g = c + 12
	goto A
C:
	aV = e<<2 + av
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aw = aV
	w = aW
	z = base.B2i32(aW&1 == 0)
	goto D
E:
	if z != 0 {
		ah = aw
		goto K
	}
	af = w >> 1
	goto F
G:
	m.StepsLeft = b - 1
	cr = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cs = m.G1
	if cs == aX {
		l = af
		n = w
		o = z
		p = G
		q = c
		r = d
		s = e
		t = g
		u = aX
		goto a
	}
	ag = cr
	goto H
I:
	m.StepsLeft = b - 1
	cu = Fn1428(m, c, ag)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = ag
		n = w
		o = z
		p = G
		q = c
		r = d
		s = e
		t = g
		u = 2
		goto a
	}
	ax = cu
	goto J
L:
	H = k + 8
	I = k + 12
	goto M
N:
	aY = 1
	m.StepsLeft = b - 1
	cz = Fn5173(m, w, I, H, E, aY)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aY {
		l = ah
		n = w
		o = H
		p = I
		q = c
		r = d
		s = e
		t = g
		u = 3
		goto a
	}
	ay = cz
	goto O
P:
	ai = ay
	goto Q
R:
	if ai != 0 {
		aF = ah
		bb = ai
		N = H
		O = I
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = az + cD
	if E < aA {
		goto aC
	}
	aB = aA
aD:
	A = aB
	aj = az
	ak = base.B2i32(az < aB)
	J = aA
	goto S
aC:
	aB = E
	goto aD
T:
	C = aj
	a8 = aj
	aD = ak
	v = J
	goto ad
V:
	m.StepsLeft = b - 1
	cG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		l = A
		n = B
		o = aC
		p = J
		q = c
		r = d
		s = e
		t = g
		u = 4
		goto a
	}
	al = cG
	goto W
X:
	m.StepsLeft = b - 1
	cJ = Fn1428(m, c, al)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		l = A
		n = B
		o = al
		p = J
		q = c
		r = d
		s = e
		t = g
		u = 5
		goto a
	}
	aZ = cJ
	goto Y
Z:
	am = B + 1
	a0 = base.B2i32(am != A)
	if am != A {
		B = am
		aC = a0
		goto U
	}
	a1 = am
	a2 = a0
	goto aa
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = a3
	a6 = a4
	a7 = a3 + a4
	goto ac
ae:
	cO = base.B2i32(v <= C)
	if v <= C {
		ar = C
		S = cO
		T = aD
		U = v
		goto b
	}
	K = v - C
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&8192 != 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	L = cP
aF:
	ba = base.B2i32(536870911-L < K)
	if 536870911-L < K {
		bn = L
		bo = K
		bp = ba
		aG = v
		bq = e
		br = g
		goto aw
	}
	an = L + K
	ao = K
	ap = ba
	goto af
aE:
	L = int32(uint32(a9)>>15) & 127
	goto aF
ag:
	m.StepsLeft = b - 1
	cR = Fn1448(m, c, an)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		l = an
		n = ao
		o = ap
		p = v
		q = c
		r = d
		s = e
		t = g
		u = 6
		goto a
	}
	aE = cR
	goto ah
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = base.B2i32(bc&1 == 0)
	Q = bc
	goto ak
am:
	m.StepsLeft = b - 1
	cX = Fn4254(m, Q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		l = P
		n = Q
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 7
		goto a
	}
	bd = cX
	goto an
ao:
	m.StepsLeft = b - 1
	c0 = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		l = P
		n = R
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 8
		goto a
	}
	aq = c0
	goto ap
aq:
	m.StepsLeft = b - 1
	c3 = Fn1428(m, c, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		l = aq
		n = R
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 9
		goto a
	}
	goto ar
as:
	as = e + 1
	be = base.B2i32(as != y)
	if as != y {
		aS = be
		aT = S
		aU = T
		G = U
		e = as
		goto B
	}
	bf = be
	bg = as
	goto at
av:
	m.G0 = k + 16
	bs = D
	bt = W
	bu = x
	bv = X
	bw = c
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = c8
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2345(m, aH, 16847601, k)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		l = bn
		n = bo
		o = bp
		p = aG
		q = c
		r = aH
		s = bq
		t = br
		u = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return bx
}
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b4, b5, b6, b7, b8, h, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, i, d, w, au, E, K, ba, av, bb, S, T, aw, cl int32
	var cm, cn, co, cp, cq, cr, k, cs, ct, bc, U, e, cu, ax, bd, cv int32
	var be, ay, bf, cw, cx, az, L, aA, cy, bg, aB, cz, cA, cB, cC, cD int32
	var bh, cE, cF, F, bi, cG, cH, cI, cJ, cK, cL, cM, aC, cN, bj, V int32
	var bk, cO, W, cP, bl, cQ, cR, aD, cS, N, bm, cT, cU, aE, cV, cW int32
	var bn, cX, bo, cY, bp, bq, br, cZ, c0, c1, c2, c3, c4, bs, c5, c6 int32
	var c7, aF, c8, X, c9, bt, bu, bv, aG, aH, da, bw, bx, aI, aJ, aK int32
	var db, dc, by, bz, B, c, g, x, dd, bA, de, bB, aL, aM, Y, aN int32
	var f, df, Z, dg, bC, dh, bD, di, bE, O, dj, bF, P, v, dk, dl int32
	var dm, dn, bG, bH, aa, do, aO, aP, ab, C, y, G, dp, dq, dr, Q int32
	var ds, ac, dt, du, dv, dw, bI, D, dx, bJ, dy, dz, ad, aQ, dA, dB int32
	var dC, bK, bL, bM, dD, dE, dF, bN, bO, aR, ae, af, dG, bP, aS, H int32
	var I, ag, dH, ah, dI, dJ, dK, dL, bQ, z, dM, ai, dN, dO, dP, dQ int32
	var bR, J, dR, dS, bS, bT, bU, aT, aU, aV, aW, aj, dT, bV, bW, bX int32
	var bY, bZ, dU, b0, ak, al, am, R, an, dV, b1, aX, aY, aZ, a0, dW int32
	var dX, ao, ap, dY, dZ, d0, b2, b3, a1, a2, aq, d1, d2, ar, as, d3 int32
	var d4, d5, a3, a4, a5, at, a6, a7, a8, a9, d6, d7, d8, l, n, o int32
	var p, q, r, s, t, u, d9, ea, eb, ec, ed, ee, j, ef, eg, eh int32
	A = 0
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	i = l0
	d = l1
	w = l2
	au = l3
	E = l4
	K = l5
	ba = A
	av = A
	bb = A
	S = A
	T = A
	aw = A
j:
	cl = m.G1
	if cl == 2 {
		goto k
	}
	k = A
l:
	cs = m.G1
	if cs == 0 {
		goto m
	}
	U = ba
	e = bb
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	az = U
	L = av
	aA = aw
p:
	cy = m.G1
	bg = 0
	if base.B2i32(cy == bg)|base.B2i32(k == bg) != 0 {
		goto q
	}
	X = aA
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	bv = az
	aG = L
	aH = X
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	aI = bv
	aJ = aG
	aK = aH
d:
	db = m.G1
	if db != 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	by = dc
	bz = 1
w:
	B = aI
	c = by
	g = aK
	x = bz
e:
	dd = m.G1
	if dd == 0 {
		goto x
	}
	Y = w
	aN = x
	f = T
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	Z = Y
A:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	bE = Z
C:
	O = bE
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	P = B
	v = aN
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	ab = i
	C = d
	y = O
	G = P
H:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
	Q = ab
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	ac = Q
L:
	dt = m.G1
	if dt|ac != 0 {
		goto M
	}
	D = c >> 1
N:
	dx = m.G1
	if dx == 0 {
		goto O
	}
	ad = ac
	aQ = v
P:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
R:
	dC = m.G1
	if dC == 0 {
		goto S
	}
	bK = ad
	bL = D
	bM = aQ
T:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	bN = bL
	bO = bM
V:
	aR = bK
	ae = bN
	af = bO
W:
	dG = m.G1
	if dG == 0 {
		goto X
	}
	bP = aR
	aS = ae
	H = y
	I = G
	ag = af
Y:
	dH = m.G1
	if dH != 0 {
		goto Z
	}
	ah = base.B2i32(c&1 == 0)
aa:
	dI = m.G1
	if ah|dI != 0 {
		goto ab
	}
	z = c >> 1
ac:
	dM = m.G1
	if dM != 0 {
		goto ad
	}
	ai = base.B2i32(f&1 == 0)
ae:
	dN = m.G1
	if ai|dN != 0 {
		goto af
	}
	J = f >> 1
ag:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
	bT = ai
	bU = I
ai:
	aT = bT
	aU = z
	aV = H
	aW = bU
	aj = J
aj:
	dT = m.G1
	if dT == 0 {
		goto ak
	}
	bV = aT
	bW = aU
	bX = aV
	bY = aW
	bZ = aj
al:
	dU = m.G1
	if dU != 0 {
		goto am
	}
	b0 = -1
an:
	ak = bV
	al = bW
	am = bX
	R = b0
	an = bZ
b:
	dV = m.G1
	if dV == 0 {
		goto ao
	}
	b1 = ak
	aX = al
	aY = am
	aZ = R
	a0 = an
ap:
	dW = m.G1
	if dW == 0 {
		goto aq
	}
	ao = b1
	ap = aX
ar:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(k == 7) != 0 {
		goto as
	}
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	b2 = ao
	b3 = ap
	a1 = aY
	a2 = aZ
	aq = a0
av:
	d1 = m.G1
	if d1 == 0 {
		goto aw
	}
	ar = b2
	as = b3
ax:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(k == 8) != 0 {
		goto ay
	}
az:
	d5 = m.G1
	if d5 == 0 {
		goto aA
	}
	a3 = ar
	a4 = as
	a5 = a1
	at = a2
	a6 = aq
	a7 = c
	a8 = f
	a9 = g
f:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(k == 9) != 0 {
		goto aB
	}
aC:
	d8 = m.G1
	if d8 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 48
	b8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = b9
	d = ck
	w = ca
	au = cb
	E = cc
	K = cd
	ba = ce
	av = cf
	bb = cg
	S = ch
	T = ci
	aw = cj
	goto j
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = u
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = t
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 48
	m.StepsLeft = b
	return 0
k:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	k = cr
	goto l
m:
	ct = m.G0
	bc = ct - 48
	m.G0 = bc
	U = base.B2i32(d <= 0)
	e = bc
	goto n
o:
	if U != 0 {
		bv = U
		aG = av
		aH = aw
		goto t
	}
	ax = 2
	bd = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32)+w-4)))
	cv = m.G0
	be = 16
	ay = cv - be
	m.G0 = ay
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bf
	cw = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	cx = Fn6940(m, cw)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + be
	if cx == 0 {
		aI = d
		aJ = bd
		aK = ax
		goto d
	}
	az = d
	L = bd
	aA = ax
	goto p
q:
	aB = 0
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	F = L
	bi = aB
aF:
	cG = m.G1
	if cG == 2 {
		goto aG
	}
	aC = aB
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
	V = bi
	bk = aB
aJ:
	cO = m.G1
	if cO == 0 {
		goto aK
	}
	W = V
aL:
	cP = m.G1
	bl = 0
	if base.B2i32(cP == bl)|base.B2i32(aC == bl) != 0 {
		goto aM
	}
	aD = F
aN:
	cS = m.G1
	if cS == 0 {
		goto aO
	}
	N = aD
	bm = W
aP:
	cT = m.G1
	if cT == 0 {
		goto aQ
	}
	aE = bm
aR:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
	bo = N
aT:
	cY = m.G1
	if cY == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c8 = m.G1
	if c8 == 1 {
		l = i
		n = d
		o = w
		p = az
		q = L
		r = S
		s = T
		t = aA
		u = 0
		goto a
	}
	X = aF
	goto r
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(bh)))
	cF = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	F = cE
	bi = cF
	goto aF
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = br
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aF = 0
	goto c
aG:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aC = cM
	goto aH
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	V = bj
	bk = bj & 32768
	goto aJ
aK:
	if bk != 0 {
		N = F
		bm = V
		goto aP
	}
	W = int32(uint32(V)>>16) & 15
	goto aL
aM:
	m.StepsLeft = b - 1
	cQ = Fn3097(m, F, W)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		bp = F
		bq = W
		br = 0
		goto g
	}
	aD = cQ
	goto aN
aO:
	aF = aD
	goto c
aQ:
	cU = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aE = cU
	goto aR
aS:
	m.StepsLeft = b - 1
	cW = Fn3097(m, N, aE)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cX = m.G1
	if cX == bn {
		bp = N
		bq = aE
		br = bn
		goto g
	}
	bo = cW
	goto aT
aU:
	aF = bo
	goto c
s:
	bt = d - 1
	if bt != 0 {
		aI = bt
		aJ = L
		aK = X
		goto d
	}
	bu = 0
	B = bu
	c = 2
	g = X
	x = bu
	goto e
u:
	bw = 0
	if !(d < bw) {
		bx = 2
		B = bw
		c = bx
		g = bx
		x = 0
		goto e
	}
	a3 = i
	a4 = d
	a5 = w
	at = d
	a6 = aG
	a7 = S
	a8 = T
	a9 = aH
	goto f
v:
	by = S
	bz = aJ
	goto w
x:
	if uint32(B) <= uint32(x) {
		goto aV
	}
	bA = x << 2
	de = *(*int32)(unsafe.Add(a, uint32(bA+w)))
	bB = x + 1
	aL = bA
	aM = de
aW:
	if bB != B {
		a3 = i
		a4 = d
		a5 = w
		at = B
		a6 = aL
		a7 = c
		a8 = aM
		a9 = g
		goto f
	}
	Y = base.B2i32(g == 2)
	aN = aL
	f = aM
	goto y
aV:
	bB = x
	aL = x
	aM = 2
	goto aW
z:
	if Y != 0 {
		O = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	Z = e + 44
	goto A
B:
	bC = 0
	m.StepsLeft = b - 1
	dh = Fn1828(m, g, Z, bC, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	di = m.G1
	if di == bD {
		l = i
		n = d
		o = Z
		p = B
		q = aN
		r = c
		s = f
		t = g
		u = bD
		goto a
	}
	bE = dh
	goto C
E:
	bF = 0
	P = bF
	v = bF
	goto F
G:
	switch d {
	case 0:
		goto aX
	case 1:
	case 2:
		goto aY
	default:
		aT = i
		aU = d
		aV = O
		aW = P
		aj = v
		goto aj
	}
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	dn = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bG = dm + dn<<2
	if bG == 0 {
		aO = P
		aP = -1
		goto h
	}
	bH = bG - 56
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(bH) < uint32(aa) {
		aO = aa
		aP = 0
		goto h
	}
	do = base.I32_div_s(bH-aa, int32(28))
	aO = aa
	aP = do + 1
h:
	ab = e + 40
	C = aP - E
	y = e + 36
	G = aO
	goto H
aY:
	dl = base.B2i32(f != 2)
	if f != 2 {
		bP = i
		aS = dl
		H = O
		I = P
		ag = v
		goto Y
	}
	goto aZ
aX:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	ak = i
	al = d
	am = O
	R = au + E
	an = v
	goto b
I:
	m.StepsLeft = b - 1
	dq = Fn5173(m, c, ab, y, C, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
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
	Q = dq
	goto J
K:
	switch Q {
	case 0:
	default:
		bK = Q
		bL = C
		bM = v
		goto T
	case 2:
		bV = Q
		bW = C
		bX = y
		bY = G
		bZ = v
		goto al
	}
	ac = base.B2i32(c&1 == 0)
	goto L
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(k == 3) != 0 {
		goto a0
	}
	bI = C
a1:
	D = bI
	goto N
a0:
	m.StepsLeft = b - 1
	dv = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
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
	bI = dv
	goto a1
O:
	bJ = -1
	dy = base.B2i32(0 <= D)
	if 0 <= D {
		aR = dy
		ae = D
		af = bJ
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	dz = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = dz
	aQ = bJ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16938005, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		l = ad
		n = D
		o = y
		p = G
		q = aQ
		r = c
		s = f
		t = g
		u = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = dF
	bO = dE
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	ak = aR
	al = ae
	am = y
	R = ae + E
	an = af
	goto b
Z:
	ah = bP
	goto aa
ab:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 5) != 0 {
		goto a2
	}
	bQ = aS
a3:
	z = bQ
	goto ac
a2:
	m.StepsLeft = b - 1
	dK = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		l = ah
		n = aS
		o = H
		p = I
		q = ag
		r = c
		s = f
		t = g
		u = 5
		goto a
	}
	bQ = dK
	goto a3
ad:
	ai = ah
	goto ae
af:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(k == 6) != 0 {
		goto a4
	}
	bR = ag
a5:
	J = bR
	goto ag
a4:
	m.StepsLeft = b - 1
	dP = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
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
	bR = dP
	goto a5
ah:
	dS = base.B2i32(z < 0)
	if z < 0 {
		b1 = dS
		aX = z
		aY = H
		aZ = I
		a0 = J
		goto ap
	}
	bS = base.B2i32(J < 0)
	if J < 0 {
		b2 = bS
		b3 = z
		a1 = H
		a2 = I
		aq = J
		goto av
	}
	bT = bS
	bU = z + E
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	ak = aT
	al = aU
	am = aV
	R = aW
	an = aj
	goto b
am:
	b0 = bY
	goto an
ao:
	m.G0 = e + 48
	m.StepsLeft = b
	return R
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aX
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = dX
	ap = e + 16
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16938005, ap)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		l = ao
		n = ap
		o = aY
		p = aZ
		q = a0
		r = c
		s = f
		t = g
		u = 7
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	d2 = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = d2
	as = e + 32
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, ar, 16938048, as)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = ar
		n = as
		o = a1
		p = a2
		q = aq
		r = c
		s = f
		t = g
		u = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn6954(m, at, 0, 2)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		l = a3
		n = a4
		o = a5
		p = at
		q = a6
		r = a7
		s = a8
		t = a9
		u = 9
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7454(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[55]))
	if z != 0 {
		c = z
		goto a
	}
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	aT = Fn6292(m, 16859153, 4)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = h
	c = h
	goto a
r:
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	if B != 0 {
		c = B
		goto a
	}
	C = B
	goto s
t:
	m.StepsLeft = b - 1
	aY = Fn6292(m, 16799624, 5)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = i
	c = i
	goto a
x:
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	if D != 0 {
		c = D
		goto a
	}
	E = D
	goto y
z:
	m.StepsLeft = b - 1
	a3 = Fn6292(m, 16873884, 3)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = j
	c = j
	goto a
D:
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	if F != 0 {
		c = F
		goto a
	}
	G = F
	goto E
F:
	m.StepsLeft = b - 1
	a8 = Fn6292(m, 16835721, 4)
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
	*(*int32)(unsafe.Add(a, _consts[58])) = k
	c = k
	goto a
J:
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	if H != 0 {
		c = H
		goto a
	}
	I = H
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6292(m, 16825995, 6)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = l
	c = l
	goto a
P:
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J != 0 {
		c = J
		goto a
	}
	K = J
	goto Q
R:
	m.StepsLeft = b - 1
	bi = Fn6292(m, 16835596, 6)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = n
	c = n
	goto a
V:
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	if L != 0 {
		c = L
		goto a
	}
	N = L
	goto W
X:
	m.StepsLeft = b - 1
	bn = Fn6292(m, 16825924, 8)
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
	*(*int32)(unsafe.Add(a, _consts[61])) = o
	c = o
	goto a
ab:
	O = *(*int32)(unsafe.Add(a, _consts[62]))
	if O != 0 {
		c = O
		goto a
	}
	P = O
	goto ac
ad:
	m.StepsLeft = b - 1
	bs = Fn6292(m, 16856335, 5)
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
	*(*int32)(unsafe.Add(a, _consts[62])) = p
	c = p
	goto a
ah:
	Q = *(*int32)(unsafe.Add(a, _consts[63]))
	if Q != 0 {
		c = Q
		goto a
	}
	R = Q
	goto ai
aj:
	m.StepsLeft = b - 1
	bx = Fn6292(m, 16835603, 6)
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
	*(*int32)(unsafe.Add(a, _consts[63])) = q
	c = q
	goto a
an:
	S = *(*int32)(unsafe.Add(a, _consts[64]))
	if S != 0 {
		c = S
		goto a
	}
	T = S
	goto ao
ap:
	m.StepsLeft = b - 1
	bC = Fn6292(m, 16825933, 8)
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
	*(*int32)(unsafe.Add(a, _consts[64])) = r
	c = r
	goto a
at:
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	if U != 0 {
		c = U
		goto a
	}
	V = U
	goto au
av:
	m.StepsLeft = b - 1
	bH = Fn6292(m, 16831414, 12)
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
	*(*int32)(unsafe.Add(a, _consts[65])) = s
	c = s
	goto a
az:
	W = *(*int32)(unsafe.Add(a, _consts[66]))
	if W != 0 {
		c = W
		goto a
	}
	X = W
	goto aA
aB:
	m.StepsLeft = b - 1
	bM = Fn6292(m, 16873704, 10)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = t
	c = t
	goto a
aF:
	Y = *(*int32)(unsafe.Add(a, _consts[67]))
	if Y != 0 {
		c = Y
		goto a
	}
	Z = Y
	goto aG
aH:
	ax = 12
	m.StepsLeft = b - 1
	bR = Fn6292(m, 16843147, ax)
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
	*(*int32)(unsafe.Add(a, _consts[67])) = u
	c = u
	goto a
aL:
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	if aa != 0 {
		c = aa
		goto a
	}
	ab = aa
	goto aM
aN:
	m.StepsLeft = b - 1
	bW = Fn6292(m, 16880414, 15)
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
	*(*int32)(unsafe.Add(a, _consts[68])) = v
	c = v
	goto a
aR:
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	if ac != 0 {
		c = ac
		goto a
	}
	ad = ac
	goto aS
aT:
	m.StepsLeft = b - 1
	b1 = Fn6292(m, 16851910, 6)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = ae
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
	b6 = Fn6298(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return b6
}
func Fn7809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, F, d, z, e, I, K, aF, aG, aH, aI, aJ, aK int32
	var T, br, bs, bt, bu, bv, bw, bx, j, by, bz, ax, bA, aL, aM, aN int32
	var c, U, L, N, n, O, bB, aO, bC, bD, bE, h, bF, bG, bH, V int32
	var W, X, Y, bI, aP, bJ, P, G, H, y, bK, bL, bM, Z, bN, bO int32
	var aa, bP, Q, aQ, bQ, aR, bR, bS, ab, ac, ad, ae, bT, bU, af, D int32
	var k, l, bV, aS, bW, bX, aT, bY, ag, bZ, b0, b1, aU, b2, ah, A int32
	var b3, E, ay, ai, b4, b5, b6, aj, b7, b8, b9, ca, B, ak, cb, cc int32
	var cd, ce, aV, aW, aX, aY, al, cf, cg, ch, aZ, a0, a1, az, R, S int32
	var ci, am, cj, a2, ck, cl, an, cm, ao, ap, cn, a3, co, cp, aq, J int32
	var ar, as, at, au, av, cq, aA, aB, cr, cs, ct, cu, cv, cw, o, p int32
	var q, r, s, t, u, v, w, cx, cy, cz, cA, cB, cC, i, cD, cE int32
	var cF int32
	var cG, f, a4, aC, cH, aw, a5, aD, a6, a7, aE, a8, x int64
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	F = l0
	d = l1
	z = l2
	e = l3
	I = l4
	K = l5
	aF = C
	aG = C
	aH = C
	aI = C
	aJ = C
	aK = C
	T = C
	f = 0
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	j = C
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	c = aF
	U = aG
	L = aH
	N = aI
	n = aJ
	O = aK
k:
	bB = m.G1
	aO = 0
	if base.B2i32(bB == aO)|base.B2i32(j == aO) != 0 {
		goto l
	}
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	h = U
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = L
	W = N
	X = O
	Y = T
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	P = V
	G = W
	H = X
	y = Y
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM != 0 {
		goto w
	}
	Z = base.B2i32(z != 2)
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	aa = Z
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ab = aa
	ac = P
	ad = G
	ae = H
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	af = ab
	D = ac
	k = ad
	l = ae
b:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	ag = af
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	ah = ag
	A = h
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	E = D
L:
	ay = ah
	ai = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 != 0 {
		goto P
	}
	aj = c + 16
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	B = aj
	ak = ai
U:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 7) != 0 {
		goto V
	}
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	al = ak
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	ch = m.G1
	if ch == 0 {
		goto ab
	}
	a1 = B
ac:
	az = a1
	R = E
	S = al
e:
	ci = m.G1
	if ci != 0 {
		goto ad
	}
	am = c + 24
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 9) != 0 {
		goto af
	}
	an = am
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	ao = an
	ap = e
	aC = f
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 10) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	aq = ao
	J = ap
	ar = A
	as = R
	at = k
	au = S
	av = l
	aw = aC
c:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aA = aq
	aB = ar
	aD = aw
an:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 11) != 0 {
		goto ao
	}
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aD
ar:
	aE = a7
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	a8 = aE
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	m.StepsLeft = b
	return
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 60
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = be
	d = bq
	z = bf
	e = bg
	I = bh
	K = bi
	aF = bj
	aG = bk
	aH = bl
	aI = bm
	aJ = bn
	aK = bo
	T = bp
	f = cG
	goto g
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 60
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	j = bx
	goto i
j:
	bz = m.G0
	ax = bz - 48
	m.G0 = ax
	if z != 2 {
		goto ay
	}
	aL = 1
az:
	if z == 18 {
		goto aA
	}
	aM = base.B2i32(uint32(z) < 6)
aB:
	aN = K + 1
	c = ax
	U = ax + 40
	L = aL
	N = I&4 | aM
	n = aN
	O = aN & 65535
	goto k
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aL = base.B2i32(bA != 165)
	goto az
aA:
	aM = I & 1
	goto aB
l:
	m.StepsLeft = b - 1
	Fn7877(m, U, d, e, N, 94, O)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = z
		p = e
		q = U
		r = L
		s = N
		t = n
		u = O
		v = T
		x = f
		w = 0
		goto a
	}
	goto m
n:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = bE
	goto o
p:
	if L != 0 {
		P = L
		G = N
		H = O
		y = T
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	V = d + 4
	W = d + 276
	X = bG
	Y = bH
	goto q
r:
	m.StepsLeft = b - 1
	Fn7578(m, V, W, X, Y, 288)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bJ = m.G1
	if bJ == aP {
		o = z
		p = e
		q = h
		r = V
		s = W
		t = n
		u = X
		v = Y
		x = f
		w = aP
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn7889(m, d, h)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = z
		p = e
		q = h
		r = P
		s = G
		t = n
		u = H
		v = y
		x = f
		w = 2
		goto a
	}
	goto v
w:
	Z = z
	goto x
y:
	if Z != 0 {
		aq = Z
		J = e
		ar = h
		as = P
		at = G
		au = n
		av = H
		aw = f
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aa = base.B2i32(bO != 3)
	goto z
A:
	if aa != 0 {
		af = aa
		D = P
		k = G
		l = H
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = base.B2i32(6 < uint32(Q))
	if 6 < uint32(Q) {
		af = Q
		D = aQ
		k = G
		l = H
		goto b
	}
	bQ = base.B2i32(int32(1)<<(uint(Q)%32)&88 == 0)
	if int32(1)<<(uint(Q)%32)&88 == 0 {
		af = bQ
		D = aQ
		k = G
		l = H
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+200)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ab = bS - aR
	ac = d + 4
	ad = d + 276
	ae = aR - bR
	goto B
C:
	m.StepsLeft = b - 1
	Fn7578(m, ac, ad, ae, ab, 146)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = e
		q = h
		r = ac
		s = ad
		t = n
		u = ae
		v = y
		x = f
		w = 3
		goto a
	}
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = base.B2i32(aS == 4)
	if aS == 4 {
		aq = bW
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bX != 140 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ag = c + 24
	goto F
aC:
	aT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bY = base.B2i32(aT != 3)
	if aT != 3 {
		aq = bY
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	goto aD
G:
	m.StepsLeft = b - 1
	Fn7840(m, d, ag, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = ag
		p = e
		q = h
		r = D
		s = k
		t = n
		u = l
		v = y
		x = f
		w = 4
		goto a
	}
	goto H
I:
	aU = d + 196
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ah = base.B2i32(b2 != 3)
	A = aU
	goto J
K:
	if ah != 0 {
		az = ah
		R = D
		S = n
		goto e
	}
	E = n & 65535
	goto L
N:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		o = ay
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		v = y
		x = f
		w = 5
		goto a
	}
	goto O
P:
	aj = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7877(m, aj, d, e, 0, 25, E)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = aj
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		v = y
		x = f
		w = 6
		goto a
	}
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ca
	ak = c + 24
	goto U
V:
	m.StepsLeft = b - 1
	Fn7840(m, d, ak, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = ak
		u = l
		v = y
		x = f
		w = 7
		goto a
	}
	goto W
X:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aV = base.B2i32(ce != 51)
	if aV == 0 {
		goto aE
	}
	aY = aV
aF:
	al = aY
	goto Y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aX = base.B2i32(aW == 0)
	if aW == 0 {
		az = B
		R = E
		S = aX
		goto e
	}
	aY = aX
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn7889(m, d, B)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = al
		u = l
		v = y
		x = f
		w = 8
		goto a
	}
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = base.B2i32(aZ == 3)
	if aZ == 3 {
		ay = a0
		ai = al
		goto M
	}
	a1 = a0
	goto ac
ad:
	am = az
	goto ae
af:
	a2 = 0
	m.StepsLeft = b - 1
	ck = Fn7841(m, d, a2, am, a2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = am
		p = e
		q = A
		r = R
		s = k
		t = S
		u = l
		v = y
		x = f
		w = 9
		goto a
	}
	an = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	if e == 17 {
		a4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
		ao = c + 24
		ap = c + 8
		aC = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	goto d
aj:
	a3 = 1
	m.StepsLeft = b - 1
	Fn7814(m, ao, d, ap, a3, I, K)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == a3 {
		o = ao
		p = ap
		q = A
		r = R
		s = k
		t = S
		u = l
		v = y
		x = aC
		w = 10
		goto a
	}
	goto ak
al:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = cH
	goto as
am:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	aA = c + 24
	aB = base.B2i32(J == 17)
	aD = a5
	goto an
ao:
	m.StepsLeft = b - 1
	Fn7814(m, aA, d, c, aB, I, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		o = aA
		p = J
		q = aB
		r = as
		s = at
		t = au
		u = av
		v = y
		x = aD
		w = 11
		goto a
	}
	goto ap
aq:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if J != 17 {
		a8 = a6
		goto au
	}
	a7 = a6
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aE)
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(F))) = a8
	goto d
aw:
	m.G0 = c + 48
	goto ax
}
func Fn7821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b0, b1, b2, b3, b4, e, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, d, h, l, f, C, bf, aM, aN, ab, ac int32
	var G, H, I, J, K, ck, cl, cm, cn, co, cp, cq, n, cr, cs, bg int32
	var b, ct, bh, bi, cu, cv, L, cw, ad, cx, cy, cz, ae, af, ag, ah int32
	var cA, bj, cB, aO, aP, ai, aj, cC, bk, cD, cE, N, cF, ak, cG, cH int32
	var cI, al, am, an, ao, cJ, cK, bl, bm, bn, bo, cL, cM, aQ, cN, bp int32
	var cO, bq, ap, aq, U, ar, as, at, au, O, P, Q, cP, cQ, cR, k int32
	var cS, aR, br, cT, aS, cU, bs, bt, cV, bu, cW, cX, cY, aT, bv, cZ int32
	var bw, c0, bx, c1, by, aU, c2, c3, bz, c4, c5, V, W, av, aw, R int32
	var X, Y, ax, c6, aV, c7, c8, c9, da, db, ay, dc, dd, de, df, az int32
	var aA, aW, bA, dg, dh, di, dj, dk, dl, dm, bB, dn, bC, D, bD, do int32
	var dp, aX, bE, bF, aB, dq, bG, bH, dr, ds, bI, aY, dt, du, dv, dw int32
	var dx, dy, dz, aC, dA, dB, dC, dD, dE, bJ, aD, aE, aF, dF, aZ, dG int32
	var dH, dI, dJ, dK, S, dL, dM, dN, dO, dP, dQ, aG, a0, a1, a2, a3 int32
	var bK, dR, dS, dT, dU, dV, dW, dX, bL, dY, bM, E, bN, dZ, d0, a4 int32
	var bO, bP, aH, d1, bQ, d2, d3, bR, F, d4, d5, d6, d7, d8, d9, ea int32
	var eb, T, ec, ed, ee, bS, ef, a5, eg, bT, bU, eh, ei, Z, a6, aa int32
	var a7, ej, ek, el, a8, aI, a9, ba, em, en, eo, ep, eq, er, aJ, es int32
	var et, eu, ev, aK, bb, bc, bd, ew, ex, ey, ez, eA, eB, eC, eD, bV int32
	var bW, eE, eF, bX, eG, eH, eI, eJ, eK, eL, eM, aL, eN, eO, eP, bY int32
	var eQ, be, eR, bZ, eS, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, eT, eU, eV, eW, eX, eY, g, eZ, e0, e1 int32
	var i, e2, e3, e4, e5 int64
	j = 0
	b0 = m.G1
	if b0 == 2 {
		goto g
	}
	d = l0
	h = l1
	l = l2
	f = l3
	C = l4
	bf = j
	aM = j
	aN = j
	ab = j
	ac = j
	G = j
	H = j
	I = j
	J = j
	K = j
h:
	ck = m.G1
	if ck == 2 {
		goto i
	}
	n = j
j:
	cr = m.G1
	if cr == 0 {
		goto k
	}
	b = bf
l:
	ct = m.G1
	bh = 0
	if base.B2i32(ct == bh)|base.B2i32(n == bh) != 0 {
		goto m
	}
	L = aM
n:
	cw = m.G1
	if cw != 0 {
		goto o
	}
	ad = base.B2i32(L == 0)
p:
	cx = m.G1
	if cx == 0 {
		goto q
	}
	ae = L
	af = ad
	ag = ab
	ah = ac
r:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aO = ae
	aP = af
	ai = ag
	aj = ah
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	N = aO
w:
	cF = m.G1
	if cF != 0 {
		goto x
	}
	ak = base.B2i32(N == 0)
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	al = N
	am = ak
	an = ai
	ao = aj
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	bl = al
	bm = am
	bn = an
	bo = ao
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	ap = C
	aq = bl
	U = bm
	ar = bn
	as = bo
	at = G
	au = H
	O = I
	P = J
	Q = K
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
	k = aq
H:
	cS = m.G1
	if cS == 0 {
		goto I
	}
	V = h
	W = l
	av = ap
	aw = U
	R = ar
	X = as
	Y = at
	ax = au
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(n == 5) != 0 {
		goto K
	}
L:
	dE = m.G1
	if dE == 0 {
		goto M
	}
	aD = f
	aE = av
	aF = aw
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 6) != 0 {
		goto O
	}
	a5 = V
P:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	Z = a5
	a6 = W
	aa = aD
	a7 = aE
R:
	ej = m.G1
	if ej == 0 {
		goto S
	}
	a8 = a7
	aI = aF
	a9 = R
	ba = X
T:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(n == 7) != 0 {
		goto U
	}
	be = aI
V:
	eR = m.G1
	if eR == 0 {
		goto W
	}
X:
	bZ = be
Y:
	eS = m.G1
	if eS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 60
	b4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = b5
	h = cj
	l = b6
	f = b7
	C = b8
	bf = b9
	aM = ca
	aN = cb
	ab = cc
	ac = cd
	G = ce
	H = cf
	I = cg
	J = ch
	K = ci
	goto h
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = B
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = A
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 60
	m.StepsLeft = c
	return 0
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	n = cq
	goto j
k:
	cs = m.G0
	bg = cs - 112
	m.G0 = bg
	b = bg
	goto l
m:
	bi = 1
	m.StepsLeft = c - 1
	cu = Fn7813(m, d, h, bi)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == bi {
		o = h
		p = l
		q = f
		r = C
		s = aM
		t = aN
		u = ab
		v = ac
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 0
		goto a
	}
	L = cu
	goto n
o:
	ad = aN
	goto p
q:
	if ad != 0 {
		aO = L
		aP = ad
		ai = ab
		aj = ac
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ae = cz
	af = d + 4
	ag = d + 276
	ah = cy
	goto r
s:
	m.StepsLeft = c - 1
	Fn7578(m, af, ag, ah, ae, 295)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cB = m.G1
	if cB == bj {
		o = h
		p = l
		q = f
		r = C
		s = ae
		t = af
		u = ag
		v = ah
		w = G
		x = H
		y = I
		z = J
		A = K
		B = bj
		goto a
	}
	goto t
v:
	bk = 1
	m.StepsLeft = c - 1
	cD = Fn7813(m, d, f, bk)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == bk {
		o = h
		p = l
		q = f
		r = C
		s = aO
		t = aP
		u = ai
		v = aj
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 2
		goto a
	}
	N = cD
	goto w
x:
	ak = aP
	goto y
z:
	if ak != 0 {
		bl = N
		bm = ak
		bn = ai
		bo = aj
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(N+12)))
	al = cI
	am = d + 4
	an = d + 276
	ao = cH
	goto A
B:
	m.StepsLeft = c - 1
	Fn7578(m, am, an, ao, al, 295)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		o = h
		p = l
		q = f
		r = C
		s = al
		t = am
		u = an
		v = ao
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 3
		goto a
	}
	goto C
E:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aQ = d + 28
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bp = cN + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	if cM == 134 {
		goto aa
	}
	bq = 0
ab:
	ap = bq | C
	aq = b + 56
	U = aQ
	ar = bp
	as = cO
	at = b + 48
	au = b + 40
	O = b + 32
	P = b + 24
	Q = b + 16
	goto F
aa:
	bq = 32
	goto ab
G:
	m.StepsLeft = c - 1
	cQ = Fn7618(m, as, ar, ap, aq, at, au, O, P, Q)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		o = h
		p = l
		q = f
		r = ap
		s = aq
		t = U
		u = ar
		v = as
		w = at
		x = au
		y = O
		z = P
		A = Q
		B = 4
		goto a
	}
	k = cQ
	goto H
I:
	aR = 8
	br = h + aR
	cT = *(*int32)(unsafe.Add(a, uint32(br)))
	aS = f + aR
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(cT) < uint32(cU) {
		goto ac
	}
	bs = f
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	*(*int32)(unsafe.Add(a, uint32(k+aR))) = bt
	*(*int32)(unsafe.Add(a, uint32(k+16))) = h
	cV = *(*int32)(unsafe.Add(a, uint32(br)))
	bu = 12
	cW = *(*int32)(unsafe.Add(a, uint32(h+bu)))
	cX = *(*int32)(unsafe.Add(a, uint32(f+bu)))
	cY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(cX+cY) < uint32(cV+cW) {
		goto ae
	}
	aT = f
af:
	bv = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+bv)))
	bw = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(aT+bw)))
	bx = l + bw
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = l + 4
	aU = *(*int32)(unsafe.Add(a, uint32(by)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = base.I64_extend_i32_u(c1-aU)<<32 | base.I64_extend_i32_u(aU-c2)
	*(*int32)(unsafe.Add(a, uint32(k+bv))) = cZ + (c0 - bt)
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	bz = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	V = bz
	W = by
	av = aS
	aw = c5
	R = c4
	X = b + 104
	Y = bx
	ax = aU
	goto J
ac:
	bs = h
	goto ad
ae:
	aT = h
	goto af
K:
	aV = 0
	c7 = m.G1
	if c7 == 2 {
		goto ag
	}
	az = X
	aA = R
	aW = f
	bA = aV
ah:
	dg = m.G1
	if dg == 2 {
		goto ai
	}
	bB = aV
aj:
	dn = m.G1
	if dn == 0 {
		goto ak
	}
	D = bA
	bD = aV
al:
	do = m.G1
	if do == 0 {
		goto am
	}
an:
	dq = m.G1
	bG = 0
	if base.B2i32(dq == bG)|base.B2i32(bB == bG) != 0 {
		goto ao
	}
	bI = D
ap:
	aY = bI
aq:
	dt = m.G1
	if dt == 0 {
		goto ar
	}
b:
	dD = m.G1
	if dD == 1 {
		o = V
		p = W
		q = f
		r = av
		s = k
		t = aw
		u = R
		v = X
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 5
		goto a
	}
	goto L
ag:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = dc
	aA = df
	aW = dd
	bA = de
	goto ah
as:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	goto b
ai:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bB = dm
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = bC
	bD = base.B2i32(bC == 0)
	goto al
am:
	if bD != 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bE = dp - aX
	bF = D + aX
	aB = (-12 - bF) & 3
	if uint32(bE) < uint32(aB) {
		goto c
	}
	if !(uint32(bE-aB) < 4) {
		*(*int32)(unsafe.Add(a, uint32(D+8))) = aB + aX + 4
		aY = aB + (bF + 12)
		goto aq
	}
c:
	goto an
ao:
	bH = 4
	m.StepsLeft = c - 1
	dr = Fn7533(m, aA, bH, bH)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto as
	}
	bI = dr
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aW
	goto b
M:
	e2 = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	if aw == 140 {
		goto at
	}
	bJ = 0
au:
	aD = k + 48
	aE = bJ
	aF = b + 8
	goto N
at:
	bJ = 32
	goto au
O:
	aZ = 0
	dG = m.G1
	if dG == 2 {
		goto av
	}
	aG = R
	a0 = V
	a1 = aE
	a2 = aF
	a3 = b
	bK = aZ
aw:
	dR = m.G1
	if dR == 2 {
		goto ax
	}
	bL = aZ
ay:
	dY = m.G1
	if dY == 0 {
		goto az
	}
	E = bK
	bN = aZ
aA:
	dZ = m.G1
	if dZ == 0 {
		goto aB
	}
aC:
	d1 = m.G1
	bQ = 0
	if base.B2i32(d1 == bQ)|base.B2i32(bL == bQ) != 0 {
		goto aD
	}
	bR = E
aE:
	F = bR
aF:
	d4 = m.G1
	if d4 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ef = m.G1
	if ef == 1 {
		o = V
		p = W
		q = aD
		r = aE
		s = k
		t = aF
		u = R
		v = X
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 6
		goto a
	}
	a5 = bS
	goto P
av:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 24
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aG = dL
	a0 = dQ
	a1 = dM
	a2 = dN
	a3 = dO
	bK = dP
	goto aw
aH:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = E
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	bS = 0
	goto d
ax:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bL = dX
	goto ay
az:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	E = bM
	bN = base.B2i32(bM == 0)
	goto aA
aB:
	if bN != 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bO = d0 - a4
	bP = E + a4
	aH = (-12 - bP) & 3
	if uint32(bO) < uint32(aH) {
		goto e
	}
	if !(uint32(bO-aH) < 24) {
		*(*int32)(unsafe.Add(a, uint32(E+8))) = aH + a4 + 24
		F = aH + (bP + 12)
		goto aF
	}
e:
	goto aC
aD:
	m.StepsLeft = c - 1
	d2 = Fn7533(m, aG, 24, 4)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aH
	}
	bR = d2
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a0
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(a1)
	d5 = 5
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(d5)
	e4 = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = e5
	bS = F
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(aD))) = a5
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	bU = d + 32
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ei
	a6 = bU
	aa = bT
	a7 = base.B2i32(bT != eh)
	goto R
S:
	if a7 != 0 {
		goto aI
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if ek == Z {
		el = *(*int32)(unsafe.Add(a, uint32(d+40)))
		bZ = el
		goto Y
	}
aI:
	a8 = d + 40
	aI = d + 4
	a9 = d + 364
	ba = Z - aa
	goto T
U:
	en = m.G1
	if en == 2 {
		goto aJ
	}
	aK = aI
	bb = a9
	bc = aa
	bd = ba
aK:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto aL
	}
	bV = 0
aM:
	if base.B2i32(ew == 0)|base.B2i32(bV == 0) != 0 {
		goto aN
	}
	bX = aK
aO:
	eG = m.G1
	if eG == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		o = Z
		p = a6
		q = aa
		r = a8
		s = k
		t = aI
		u = a9
		v = ba
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 7
		goto a
	}
	be = bY
	goto V
aJ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	et = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = es
	bb = et
	bc = eu
	bd = ev
	goto aK
aQ:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bW
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bd
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bY = 0
	goto f
aL:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bV = eD
	goto aM
aN:
	bW = 0
	m.StepsLeft = c - 1
	eE = Fn7572(m, aK, bb, bc, bd, bW)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aQ
	}
	bX = eE
	goto aO
aP:
	bY = bX
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(a8))) = be
	*(*int32)(unsafe.Add(a, uint32(d+36))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(k+28))) = bZ
	m.G0 = b + 112
	m.StepsLeft = c
	return k
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, b, o, l, h, aM, af, aN, w, x, r, p, s, bH int32
	var bI, bJ, bK, bL, bM, bN, t, bO, aO, aP, c, ag, bP, aQ, aR, bQ int32
	var bR, q, bS, y, bT, bU, bV, z, A, B, C, bW, aS, bX, aT, aU int32
	var ah, D, bY, bZ, ai, u, b0, E, F, aj, b1, b2, b3, G, H, v int32
	var I, J, K, L, b4, b5, b6, b7, b8, b9, N, ca, cb, cc, cd, O int32
	var ak, al, am, ce, cf, cg, ch, ci, cj, ck, cl, aV, aW, cm, cn, aX int32
	var co, cp, cq, cr, cs, ct, cu, P, cv, cw, cx, aY, cy, an, cz, Q int32
	var ao, ap, aq, ar, as, at, cA, aZ, cB, a0, cC, a1, au, a2, a3, a4 int32
	var av, a5, a6, a7, a8, a9, aw, ax, ay, az, ba, cD, aA, R, aB, bb int32
	var bc, bd, be, aC, bf, aD, cE, cF, cG, cH, cI, cJ, j, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, aE, bg, aF, S, aG, aH, aI, aJ, aK, cT int32
	var cU, cV, cW, cX, cY, cZ, bh, c0, bi, n, bj, c1, c2, aL, bk, bl int32
	var T, c3, bm, c4, c5, bn, i, c6, c7, c8, c9, da, db, dc, dd, k int32
	var de, df, dg, bo, dh, bp, di, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, dj, dk, dl, dm, dn, do, g, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx int64
	d = 0
	bq = m.G1
	if bq == 2 {
		goto f
	}
	b = l0
	o = l1
	l = l2
	h = l3
	aM = d
	af = d
	aN = d
	w = d
	x = d
	r = d
	p = d
	s = d
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	t = d
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	c = aM
	ag = aN
k:
	bP = m.G1
	aQ = 0
	if base.B2i32(bP == aQ)|base.B2i32(t == aQ) != 0 {
		goto l
	}
	q = af
m:
	bS = m.G1
	if bS != 0 {
		goto n
	}
	y = base.B2i32(q == 0)
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	z = q
	A = y
	B = w
	C = x
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	aT = z
	aU = A
	ah = B
	D = C
t:
	bY = m.G1
	if bY == 0 {
		goto u
	}
	ai = aT
	u = aU
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	G = ai
	H = u
	v = ah
	I = D
	J = r
	K = p
	L = s
x:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	an = G
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
B:
	Q = an
	ao = H
	ap = v
	aq = I
	ar = J
	as = K
	at = L
b:
	cA = m.G1
	if cA == 0 {
		goto C
	}
	R = b
	aB = l
	bb = h
	bc = ao
	bd = ap
	be = aq
	aC = ar
	bf = as
	aD = at
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
	bp = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bv
	o = bG
	l = bw
	h = bx
	aM = by
	af = bA
	aN = bz
	w = bB
	x = bC
	r = bD
	p = bE
	s = bF
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ae
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ad
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 48
	m.StepsLeft = e
	return 0
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	t = bN
	goto i
j:
	aO = m.G0
	aP = aO - 48
	m.G0 = aP
	c = aP
	ag = aO
	goto k
l:
	aR = 1
	m.StepsLeft = e - 1
	bQ = Fn7813(m, b, o, aR)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == aR {
		U = b
		V = l
		W = h
		X = af
		Y = ag
		Z = w
		aa = x
		ab = r
		ac = p
		ad = s
		ae = 0
		goto a
	}
	q = bQ
	goto m
n:
	y = ag
	goto o
p:
	if y != 0 {
		aT = q
		aU = y
		ah = w
		D = x
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = bV
	A = b + 4
	B = bU
	C = b + 276
	goto q
r:
	m.StepsLeft = e - 1
	Fn7578(m, A, C, B, z, 295)
	a = m.M
	e = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		U = b
		V = l
		W = h
		X = z
		Y = A
		Z = B
		aa = C
		ab = r
		ac = p
		ad = s
		ae = aS
		goto a
	}
	goto s
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = 0
	u = base.B2i32(bZ != 45)
	goto v
w:
	if u != 0 {
		Q = ai
		ao = u
		ap = ah
		aq = D
		ar = r
		as = p
		at = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+8)))
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = b + 32
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if F != b1 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if E == b2 {
		b3 = *(*int32)(unsafe.Add(a, uint32(b+40)))
		Q = b3
		ao = u
		ap = F
		aq = D
		ar = E
		as = p
		at = aj
		goto b
	}
H:
	G = b + 364
	H = b + 40
	v = F
	I = b + 4
	J = E
	K = E - F
	L = aj
	goto x
y:
	b5 = m.G1
	if b5 == 2 {
		goto I
	}
	O = I
	ak = G
	al = v
	am = K
J:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto K
	}
	aV = 0
L:
	if base.B2i32(ce == 0)|base.B2i32(aV == 0) != 0 {
		goto M
	}
	aX = O
N:
	co = m.G1
	if co == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cy = m.G1
	if cy == 1 {
		U = b
		V = l
		W = h
		X = G
		Y = H
		Z = v
		aa = I
		ab = J
		ac = K
		ad = L
		ae = 2
		goto a
	}
	an = aY
	goto z
I:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ca
	ak = cb
	al = cc
	am = cd
	goto J
P:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = am
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aY = 0
	goto c
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aV = cl
	goto L
M:
	aW = 0
	m.StepsLeft = e - 1
	cm = Fn7572(m, O, ak, al, am, aW)
	a = m.M
	e = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto P
	}
	aX = cm
	goto N
O:
	aY = aX
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	*(*int32)(unsafe.Add(a, uint32(b+36))) = J
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	goto B
C:
	aZ = b + 28
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cB + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	av = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a5 = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(h+a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o+a5)))
	a8 = av
	a9 = a6 - (a7 + av)
	aw = a4 - av
	ax = a4
	ay = a7
	az = a6
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ba = 8
	cD = *(*int32)(unsafe.Add(a, uint32(l+ba)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cD - ax
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az - aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA - a8
	ds = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = du
	R = c + 16
	aB = c + ba
	bb = aA
	bc = aw
	bd = ax
	be = ay
	aC = a0
	bf = az
	aD = cC
	goto D
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a3 = au - a2
	a8 = a2
	a9 = a1 - au
	aw = a3
	ax = au
	ay = a3
	az = a1
	goto R
E:
	cF = m.G1
	if cF == 2 {
		goto S
	}
	aE = c
	bg = d
	aF = aB
	S = aD
	aG = aC
	aH = R
	aI = o
	aJ = Q
	aK = d
T:
	cT = m.G1
	if cT == 2 {
		goto U
	}
	bh = d
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	n = bg
	bj = d
X:
	c1 = m.G1
	if c1 == 0 {
		goto Y
	}
Z:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(bh == bm) != 0 {
		goto aa
	}
	bn = n
ab:
	i = bn
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dh = m.G1
	if dh == 1 {
		U = R
		V = aB
		W = bb
		X = Q
		Y = bc
		Z = bd
		aa = be
		ab = aC
		ac = bf
		ad = aD
		ae = 3
		goto a
	}
	bp = bo
	goto F
S:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 36
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aE = cS
	bg = cQ
	aF = cP
	S = cK
	aG = cR
	aH = cM
	aI = cN
	aJ = cO
	aK = cL
	goto T
ae:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = n
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	bo = 0
	goto d
U:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bh = cZ
	goto V
W:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	n = bi
	bj = base.B2i32(bi == 0)
	goto X
Y:
	if bj != 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bk = c2 - aL
	bl = n + aL
	T = (-12 - bl) & 3
	if uint32(bk) < uint32(T) {
		goto e
	}
	if !(uint32(bk-T) < 40) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = T + aL + 40
		i = T + (bl + 12)
		goto ac
	}
e:
	goto Z
aa:
	m.StepsLeft = e - 1
	c4 = Fn7533(m, S, 40, 4)
	a = m.M
	e = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ae
	}
	bn = c4
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aK)
	c7 = 37
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(c7)
	dv = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dx
	bo = i
	goto d
G:
	m.G0 = c + 48
	m.StepsLeft = e
	return bp
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var c, g, d, e, ae, af, ag, q, r, bd, be, bf, bg, bh, bi, bj int32
	var s, bk, bl, ah, t, b, bm, u, bn, v, w, bo, ai, bp, bq, aj int32
	var ak, br, al, am, an, bs, bt, bu, bv, ao, ap, aq, bw, ar, bx, by int32
	var x, H, bz, bA, as, bB, bC, at, bD, au, I, bE, av, bF, aw, ax int32
	var bG, bH, ay, bI, az, J, aA, aB, y, z, A, B, C, K, D, E int32
	var bJ, bK, bL, bM, bN, bO, l, bP, bQ, bR, bS, bT, bU, bV, bW, F int32
	var aC, L, N, O, P, Q, R, bX, bY, bZ, b0, b1, b2, b3, aD, b4 int32
	var aE, o, aF, b5, b6, S, aG, aH, G, b7, aI, b8, b9, aJ, j, ca int32
	var cb, cc, cd, ce, cf, cg, ch, n, ci, cj, ck, aK, aL, cl, T, cm int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, cn, aU, co, cp, cq, cr, cs, ct int32
	var cu, aV, cv, cw, cx, cy, cz, cA, cB, aW, cC, cD, p, U, cE, aX int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aY, cN, cO, cP, cQ, cR, cS, cT int32
	var V, W, X, Y, Z, aa, ab, ac, ad, cU, cV, cW, cX, cY, cZ, k int32
	var c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da int64
	_ = cF
	h = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	c = l0
	g = l1
	d = l2
	e = l3
	ae = h
	af = h
	ag = h
	q = h
	r = h
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = h
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	t = ae
	b = af
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	v = t
	w = ag
n:
	bo = m.G1
	ai = 0
	if base.B2i32(bo == ai)|base.B2i32(s == ai) != 0 {
		goto o
	}
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	y = c
	z = g
	A = d
	B = e
	C = v
	K = w
	D = q
	E = r
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	T = y
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	aM = T
	aN = z
	aO = A
	aP = B
	aQ = C
	aR = K
	aS = D
	aT = E
v:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = a4
	g = bc
	d = a5
	e = a6
	ae = a7
	af = a8
	ag = a9
	q = ba
	r = bb
	goto h
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ad
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ac
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 36
	m.StepsLeft = f
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	ah = bl + -64
	m.G0 = ah
	t = base.B2i32(e == 0)
	b = ah
	goto l
m:
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto b
	}
	if u == 37 {
		goto b
	}
	if u != 155 {
		aM = c
		aN = g
		aO = d
		aP = e
		aQ = t
		aR = u
		aS = q
		aT = r
		goto v
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	v = c + 156
	w = bn
	goto n
o:
	m.StepsLeft = f - 1
	Fn7608(m, v, w, d)
	a = m.M
	f = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		V = c
		W = g
		X = d
		Y = e
		Z = v
		aa = w
		ab = q
		ac = r
		ad = 0
		goto a
	}
	goto p
q:
	if g == 0 {
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+4)))
	al = *(*int32)(unsafe.Add(a, uint32(c+172)))
	am = br - al
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an != 0 {
		ao = an
		ap = am
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g+8)))
	x = am
	H = bs - al
d:
	if e != 0 {
		goto A
	}
	as = H
B:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	at = c + 28
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bD + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as - x
	I = 0
	if g != 0 {
		goto C
	}
	aw = I
	ax = I
D:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	if e != 0 {
		goto E
	}
	az = 0
	J = I
F:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	c4 = *(*int64)(unsafe.Add(a, uint32(d)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	aA = 2
	if bC&1 != 0 {
		goto G
	}
	aB = aA
H:
	y = bB<<(uint(aA)%32)&252 | aB
	z = b + 32
	A = b + 24
	B = b + 16
	C = b + 8
	K = J
	D = au
	E = bG
	goto r
c:
	aq = 4
	bw = *(*int32)(unsafe.Add(a, uint32(d+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(bw+ao<<2-aq)))
	bx = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	by = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	x = ap
	H = bx + by
	goto d
I:
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	ao = aj
	ap = bv
	goto c
z:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto I
	}
	ak = 0
	x = ak
	H = ak
	goto d
A:
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(c+172)))
	as = bz - bA
	goto B
C:
	bE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aw = bE - av
	ax = av - bF
	goto D
E:
	bH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+172)))
	az = bH - ay
	J = ay - bI
	goto F
G:
	aB = 0
	goto H
s:
	bK = m.G1
	if bK == 2 {
		goto J
	}
	F = E
	aC = h
	L = D
	N = y
	O = z
	P = A
	Q = B
	R = C
K:
	bX = m.G1
	if bX == 2 {
		goto L
	}
	aD = h
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	o = aC
	aF = h
O:
	b5 = m.G1
	if b5 == 0 {
		goto P
	}
Q:
	b7 = m.G1
	aI = 0
	if base.B2i32(b7 == aI)|base.B2i32(aD == aI) != 0 {
		goto R
	}
	aJ = o
S:
	j = aJ
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	cl = m.G1
	if cl == aL {
		V = y
		W = z
		X = A
		Y = B
		Z = C
		aa = K
		ab = D
		ac = E
		ad = aL
		goto a
	}
	T = aK
	goto t
J:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = bP
	aC = bV
	L = bW
	N = bQ
	O = bR
	P = bS
	Q = bT
	R = bU
	goto K
V:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 32
	aK = 0
	goto e
L:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aD = b3
	goto M
N:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto O
P:
	if aF != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	S = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = b6 - S
	aH = o + S
	G = (-12 - aH) & 3
	if uint32(aG) < uint32(G) {
		goto f
	}
	if !(uint32(aG-G) < 40) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = G + S + 40
		j = G + (aH + 12)
		goto T
	}
f:
	goto Q
R:
	m.StepsLeft = f - 1
	b8 = Fn7533(m, F, 40, 4)
	a = m.M
	f = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto V
	}
	aJ = b8
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = L
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(N)
	cb = 6
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cb)
	c7 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = da
	aK = j
	goto e
u:
	m.G0 = b - -64
	m.StepsLeft = f
	return T
w:
	aU = 0
	co = m.G1
	if co == 2 {
		goto W
	}
	aV = aU
X:
	cv = m.G1
	if cv == 2 {
		goto Y
	}
	aW = aU
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	U = aV
ab:
	cE = m.G1
	aX = 0
	if base.B2i32(cE == aX)|base.B2i32(aW == aX) != 0 {
		goto ac
	}
ad:
	cH = m.G1
	if cH == 0 {
		goto ae
	}
af:
	cS = m.G1
	if cS == 1 {
		V = aM
		W = aN
		X = aO
		Y = aP
		Z = aQ
		aa = aR
		ab = aS
		ac = aT
		ad = 2
		goto a
	}
	goto x
W:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aV = cu
	goto X
ag:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aY
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = U
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aY
	goto af
Y:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aW = cB
	goto Z
aa:
	cD = m.G0
	p = cD - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2581
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16853179
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(p))) = 16922539
	U = p
	goto ab
ac:
	m.StepsLeft = f - 1
	cF = Fn8169(m, 18622928, 16974679, U)
	a = m.M
	f = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ba, bb, bc, bd, be, u, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var q, E, y, F, aF, an, ao, aG, ap, bo, bp, bq, br, bs, bt, bu int32
	var g, bv, aH, Y, t, bw, aI, z, r, aJ, aK, bx, aL, A, N, by int32
	var aq, aM, Z, bz, aN, bA, bB, G, bC, aO, aP, aQ, aR, ar, O, bD int32
	var aS, aT, as, at, au, av, bE, aU, bF, bG, P, Q, R, f, c, aV int32
	var aw, aW, s, bH, aX, S, d, bI, ax, aa, ab, bJ, bK, bL, ac, bM int32
	var aY, ay, az, T, bN, bO, bP, aZ, ad, bQ, ae, bR, H, bS, bT, bU int32
	var e, bV, a0, bW, bX, bY, bZ, b0, b1, h, b2, b3, I, a1, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, U, a2, cd, ce, cf, cg, ch, ci, a3 int32
	var aA, cj, ck, cl, a4, a5, V, cm, cn, af, co, cp, cq, ag, a6, aB int32
	var ah, cr, cs, ct, J, ai, v, K, cu, cv, a7, a8, cw, cx, cy, cz int32
	var aC, cA, a9, aj, ak, L, W, cB, cC, cD, aD, al, X, am, cE, cF int32
	var w, B, C, cG, aE, cH, i, j, k, l, n, o, p, cI, cJ, cK int32
	var cL, cM, cN, x, cO, cP, cQ int32
	D = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	q = l0
	E = l1
	y = l2
	F = l3
	aF = D
	an = D
	ao = D
	aG = D
	ap = D
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	g = D
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	Y = aF
	t = aG
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	aI = Y
	z = ao
n:
	r = aI
	aJ = an
	aK = ap
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = m.G1
	if bx == 0 {
		goto p
	}
	A = aJ
	N = aK
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	Z = A
s:
	bz = m.G1
	aN = 0
	if base.B2i32(bz == aN)|base.B2i32(g == aN) != 0 {
		goto t
	}
	G = Z
u:
	bC = m.G1
	if bC != 0 {
		goto v
	}
	aO = base.B2i32(G == 0)
	if G == 0 {
		P = r
		Q = G
		R = z
		f = aO
		goto c
	}
	aP = aO
	aQ = r + G
w:
	aR = G
	ar = aP
	O = aQ
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	aT = aR
z:
	as = O
	at = aT
	au = z
	av = ar
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	P = as
	Q = at
	R = au
	f = av
c:
	c = y
	aV = F
	aw = P
	aW = Q
	s = R
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = m.G1
	if bH == 0 {
		goto F
	}
	S = aV
	d = aW
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	aa = S
	ab = aw
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ac = ab
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	az = aa
	T = ac
M:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bP = m.G1
	if bP == 0 {
		w = T
		B = d
		C = s
		goto b
	}
	aZ = az
	ad = T
P:
	bQ = m.G1
	if bQ != 0 {
		goto Q
	}
	ae = base.B2i32(0 <= base.I32_extend8_s(d))
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	H = ae
T:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	e = ad
V:
	bV = m.G1
	if e != 0 {
		goto W
	}
	a0 = 1
X:
	if a0 != 0 {
		goto Y
	}
Z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	h = s
ab:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto ac
	}
	I = base.B2i32(h < 65536)
ad:
	if I != 0 {
		goto ae
	}
	a1 = 1
af:
	if a1 != 0 {
		goto ag
	}
ah:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto ai
	}
	U = base.B2i32(h < 0)
aj:
	if U != 0 {
		goto ak
	}
	a2 = 1
al:
	if a2 != 0 {
		goto am
	}
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	aA = U
ap:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
ar:
	cl = m.G1
	if cl != 0 {
		goto as
	}
	a4 = 0
at:
	a5 = aA
	V = a4
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = m.G1
	if cm == 0 {
		goto av
	}
	af = a5
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 13) != 0 {
		goto ax
	}
ay:
	cq = m.G1
	if cq == 0 {
		goto az
	}
	aB = af
	ah = V
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 14) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		w = e
		B = ah
		C = h
		goto b
	}
	J = aB
	ai = e
	v = ah
	K = h
aD:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto aE
	}
	a7 = base.B2i32(v != 47)
aF:
	if a7 != 0 {
		goto aG
	}
	a8 = 1
aH:
	if a8 != 0 {
		goto aI
	}
aJ:
	cz = m.G1
	if cz == 0 {
		goto aK
	}
	a9 = ai
aL:
	aj = J
	ak = a9
	L = v
	W = K
d:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 16) != 0 {
		goto aM
	}
aN:
	cD = m.G1
	if cD == 0 {
		goto aO
	}
	aD = aj
	al = ak
	X = L
	am = W
e:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 17) != 0 {
		goto aP
	}
aQ:
	w = al
	B = X
	C = am
b:
	cG = m.G1
	if cG == 0 {
		goto aR
	}
f:
	m.StepsLeft = a
	return
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	*(*int32)(unsafe.Add(b, uint32(bb))) = bd - 36
	be = m.G2
	u = *(*int32)(unsafe.Add(b, uint32(be)))
	bf = *(*int32)(unsafe.Add(b, uint32(u)))
	bg = *(*int32)(unsafe.Add(b, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(b, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(b, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(b, uint32(u)+20))
	bk = *(*int32)(unsafe.Add(b, uint32(u)+24))
	bl = *(*int32)(unsafe.Add(b, uint32(u)+28))
	bm = *(*int32)(unsafe.Add(b, uint32(u)+32))
	bn = *(*int32)(unsafe.Add(b, uint32(u)+4))
	q = bf
	E = bn
	y = bg
	F = bh
	aF = bi
	an = bj
	ao = bl
	aG = bk
	ap = bm
	goto h
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(b, uint32(cI)))
	*(*int32)(unsafe.Add(b, uint32(cJ))) = p
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(b, uint32(cL)))
	*(*int32)(unsafe.Add(b, uint32(cK))) = cM + 4
	cN = m.G2
	x = *(*int32)(unsafe.Add(b, uint32(cN)))
	*(*int32)(unsafe.Add(b, uint32(x))) = q
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = E
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(b, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(x)+24)) = t
	*(*int32)(unsafe.Add(b, uint32(x)+28)) = n
	*(*int32)(unsafe.Add(b, uint32(x)+32)) = o
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(b, uint32(cP)))
	*(*int32)(unsafe.Add(b, uint32(cO))) = cQ + 36
	m.StepsLeft = a
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(b, uint32(bq)))
	*(*int32)(unsafe.Add(b, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(b, uint32(bs)))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)))
	g = bu
	goto j
k:
	aH = y + F
	Y = base.B2i32(uint32(aH) <= uint32(y))
	t = aH
	goto l
m:
	if Y != 0 {
		as = Y
		at = an
		au = ao
		av = ap
		goto A
	}
	aI = y
	z = base.B2i32(E != 18021520)
	goto n
p:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	A = aL
	N = base.B2i32(aL < 0)
	goto q
r:
	if N == 0 {
		goto aS
	}
	if z != 0 {
		P = r
		Q = A
		R = z
		f = N
		goto c
	}
	Z = t - r
	goto s
aS:
	aq = base.B2i32(A == 47)
	if A == 47 {
		P = r
		Q = A
		R = z
		f = aq
		goto c
	}
	aM = base.B2i32(95 <= uint32((A-32)&255))
	if 95 <= uint32((A-32)&255) {
		P = r
		Q = aM
		R = z
		f = aq
		goto c
	}
	aR = aM
	ar = aq
	O = r + 1
	goto x
t:
	m.StepsLeft = a - 1
	bA = Fn7588(m, 18021520, r, Z)
	b = m.M
	a = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = y
		j = F
		k = r
		l = Z
		n = z
		o = N
		p = 0
		goto a
	}
	G = bA
	goto u
v:
	aP = N
	aQ = r
	goto w
y:
	aS = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		r = O
		aJ = aS
		aK = ar
		goto o
	}
	aT = aS
	goto z
B:
	m.StepsLeft = a - 1
	Fn7543(m, q, y, F)
	b = m.M
	a = m.StepsLeft
	aU = 1
	bF = m.G1
	if bF == aU {
		i = y
		j = F
		k = as
		l = at
		n = au
		o = av
		p = aU
		goto a
	}
	goto C
D:
	m.StepsLeft = a
	return
F:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = base.B2i32(aX != 92)
	d = aX
	goto G
H:
	if S != 0 {
		aZ = S
		ad = aw
		goto P
	}
	ax = c + 1
	if uint32(t) <= uint32(ax) {
		aj = S
		ak = ax
		L = d
		W = s
		goto d
	}
	aa = t + (c ^ -1)
	ab = ax
	goto I
J:
	m.StepsLeft = a - 1
	bK = Fn7588(m, E, ab, aa)
	b = m.M
	a = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = c
		j = aa
		k = ab
		l = d
		n = s
		o = f
		p = 2
		goto a
	}
	ac = bK
	goto K
L:
	aY = 1
	if uint32(ac) <= uint32(aY) {
		goto aT
	}
	ay = ac
aU:
	az = ay
	T = ay + 1
	goto M
aT:
	ay = aY
	goto aU
N:
	m.StepsLeft = a - 1
	Fn7543(m, q, c, T)
	b = m.M
	a = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = az
		k = T
		l = d
		n = s
		o = f
		p = 3
		goto a
	}
	goto O
Q:
	ae = aZ
	goto R
S:
	if ae != 0 {
		J = ae
		ai = ad
		v = d
		K = s
		goto aD
	}
	H = t - c
	goto T
U:
	m.StepsLeft = a - 1
	bT = Fn7588(m, E, c, H)
	b = m.M
	a = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = c
		j = H
		k = ad
		l = d
		n = s
		o = f
		p = 4
		goto a
	}
	e = bT
	goto V
W:
	a0 = bV
	goto X
Y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 5) != 0 {
		goto aV
	}
aW:
	bY = m.G1
	if bY == 0 {
		goto aX
	}
	goto Z
aV:
	m.StepsLeft = a - 1
	Fn7545(m, q, d)
	b = m.M
	a = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = c
		j = H
		k = e
		l = d
		n = s
		o = f
		p = 5
		goto a
	}
	goto aW
aX:
	w = 1
	B = d
	C = s
	goto b
aa:
	m.StepsLeft = a - 1
	b0 = Fn7587(m, E, c, e)
	b = m.M
	a = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = c
		j = H
		k = e
		l = d
		n = s
		o = f
		p = 6
		goto a
	}
	h = b0
	goto ab
ac:
	I = H
	goto ad
ae:
	a1 = b2
	goto af
ag:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 7) != 0 {
		goto aY
	}
aZ:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 8) != 0 {
		goto a0
	}
a1:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 9) != 0 {
		goto a2
	}
a3:
	ca = m.G1
	if ca == 0 {
		w = e
		B = d
		C = h
		goto b
	}
	goto ah
aY:
	m.StepsLeft = a - 1
	Fn7543(m, q, 16777342, 3)
	b = m.M
	a = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = c
		j = I
		k = e
		l = d
		n = h
		o = f
		p = 7
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = a - 1
	Fn7544(m, q, h, 0)
	b = m.M
	a = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = I
		k = e
		l = d
		n = h
		o = f
		p = 8
		goto a
	}
	goto a1
a2:
	m.StepsLeft = a - 1
	Fn7549(m, q, 125)
	b = m.M
	a = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = c
		j = I
		k = e
		l = d
		n = h
		o = f
		p = 9
		goto a
	}
	goto a3
ai:
	U = I
	goto aj
ak:
	a2 = cb
	goto al
am:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 10) != 0 {
		goto a4
	}
a5:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 11) != 0 {
		goto a6
	}
a7:
	ch = m.G1
	if ch == 0 {
		w = e
		B = d
		C = h
		goto b
	}
	goto an
a4:
	m.StepsLeft = a - 1
	Fn7543(m, q, 16783542, 2)
	b = m.M
	a = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = c
		j = U
		k = e
		l = d
		n = h
		o = f
		p = 10
		goto a
	}
	goto a5
a6:
	m.StepsLeft = a - 1
	Fn7544(m, q, h, 4)
	b = m.M
	a = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = U
		k = e
		l = d
		n = h
		o = f
		p = 11
		goto a
	}
	goto a7
ao:
	a3 = base.B2i32(e == 1)
	if e == 1 {
		aD = a3
		al = e
		X = d
		am = h
		goto e
	}
	aA = a3
	goto ap
aq:
	m.StepsLeft = a - 1
	Fn7543(m, q, 16777338, 3)
	b = m.M
	a = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = c
		j = aA
		k = e
		l = d
		n = h
		o = f
		p = 12
		goto a
	}
	goto ar
as:
	a4 = d
	goto at
av:
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(c+V))))
	af = cn
	goto aw
ax:
	m.StepsLeft = a - 1
	Fn7544(m, q, af, 2)
	b = m.M
	a = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = c
		j = af
		k = e
		l = V
		n = h
		o = f
		p = 13
		goto a
	}
	goto ay
az:
	ag = V + 1
	a6 = base.B2i32(e != ag)
	if e != ag {
		a5 = a6
		V = ag
		goto au
	}
	aB = a6
	ah = ag
	goto aA
aB:
	m.StepsLeft = a - 1
	Fn7549(m, q, 125)
	b = m.M
	a = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = c
		j = aB
		k = e
		l = ah
		n = h
		o = f
		p = 14
		goto a
	}
	goto aC
aE:
	a7 = J
	goto aF
aG:
	a8 = cu
	goto aH
aI:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 15) != 0 {
		goto a8
	}
a9:
	cy = m.G1
	if cy == 0 {
		goto ba
	}
	goto aJ
a8:
	m.StepsLeft = a - 1
	Fn7543(m, q, 16923000, 2)
	b = m.M
	a = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = c
		j = J
		k = ai
		l = v
		n = K
		o = f
		p = 15
		goto a
	}
	goto a9
ba:
	w = 1
	B = v
	C = K
	goto b
aK:
	if uint32((v-32)&255) < 95 {
		aj = J
		ak = ai
		L = v
		W = K
		goto d
	}
	aC = 1
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[70]))))
	if cA&aC == 0 {
		aD = J
		al = aC
		X = v
		am = K
		goto e
	}
	a9 = aC
	goto aL
aM:
	m.StepsLeft = a - 1
	Fn7549(m, q, L)
	b = m.M
	a = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = c
		j = aj
		k = ak
		l = L
		n = W
		o = f
		p = 16
		goto a
	}
	goto aN
aO:
	w = 1
	B = L
	C = W
	goto b
aP:
	m.StepsLeft = a - 1
	Fn7545(m, q, X)
	b = m.M
	a = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = c
		j = aD
		k = al
		l = X
		n = am
		o = f
		p = 17
		goto a
	}
	goto aQ
aR:
	aE = c + w
	cH = base.B2i32(uint32(aE) < uint32(t))
	if uint32(aE) < uint32(t) {
		c = aE
		aV = cH
		aw = w
		aW = B
		s = C
		goto E
	}
	goto f
	goto f
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, du, dv, dw, dx, dy, z, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, R, S, bJ, bK, G, H, w, x, a4, h, I, y int32
	var a5, dM, dN, dO, dP, dQ, dR, dS, g, dT, dU, bL, d, al, dV, bM int32
	var dW, dX, bN, a6, bO, dY, dZ, ac, am, E, d0, bP, d1, bQ, a7, d2 int32
	var d3, d4, d5, d6, bR, d7, d8, W, bS, d9, ea, eb, ec, ed, ee, ef int32
	var a8, eg, bT, an, bU, eh, ao, ei, bV, ej, ek, a9, el, ad, bW, em int32
	var en, ba, eo, ep, bX, eq, bY, er, bZ, b0, b1, es, et, eu, ev, ew int32
	var ex, b2, ey, ez, eA, bb, eB, ap, eC, b3, T, L, eD, b4, eE, X int32
	var aq, eF, b5, eG, eH, eI, eJ, eK, eL, eM, bc, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, b6, b7, eV, eW, ar, eX, eY, eZ, e0, e1, e2, b8, e3 int32
	var e4, e5, e6, e7, b9, ca, e8, c, e9, cb, as, fa, fb, fc, fd, fe int32
	var at, ff, fg, fh, fi, O, ae, cc, cd, fj, fk, fl, fm, fn, fo, fp int32
	var bd, fq, fr, ce, fs, cf, ft, cg, au, J, ch, fu, af, fv, ci, fw int32
	var fx, be, fy, fz, cj, bf, fA, ck, cl, fB, fC, bg, fD, cm, fE, fF int32
	var cn, co, cp, cq, fG, fH, fI, fJ, fK, fL, av, fM, fN, fO, cr, fP int32
	var aw, fQ, fR, bh, fS, fT, fU, fV, fW, ag, fX, fY, fZ, f0, f1, bi int32
	var bj, bk, bl, bm, f2, f3, f4, f5, f6, f7, f8, bn, f9, cs, ga, gb int32
	var K, gc, gd, ge, ct, gf, cu, gg, gh, cv, cw, gi, gj, gk, gl, gm int32
	var gn, ah, gp, gq, gr, cx, gs, e, gt, ai, gu, cy, gv, gw, gx, gy int32
	var gz, gA, gB, bo, gC, gD, gE, gF, gG, gH, gI, gJ, cz, cA, gK, gL int32
	var cB, gM, gN, gO, gP, gQ, gR, cC, gS, gT, gU, gV, gW, cD, gX, f int32
	var gY, gZ, g0, A, g1, g2, Y, ax, U, g3, g4, g5, cE, ay, B, g6 int32
	var g7, g8, g9, ha, az, hb, cF, hc, hd, he, hf, hg, cG, hh, hi, aA int32
	var cH, hj, bp, hk, hl, hm, hn, ho, hp, hq, hr, cI, hs, ht, bq, hu int32
	var cJ, cK, cL, hv, hw, cM, hx, hy, hz, hA, hB, hC, cN, hD, hE, hF int32
	var cO, hG, C, hH, hI, hJ, aB, hK, cP, hL, hM, hN, hO, hP, cQ, hQ int32
	var hR, aC, cR, hS, hT, hU, hV, hW, hX, hY, cS, hZ, h0, br, h1, cT int32
	var h2, h3, cU, h4, h5, h6, h7, h8, h9, ia, cV, ib, ic, id, cW, ie int32
	var N, ig, bs, cX, cY, cZ, ih, c0, aD, Z, aE, bt, ii, c1, ij, ik int32
	var il, im, in, c2, io, ip, aF, c3, iq, ir, is, it, iu, iv, iw, c4 int32
	var ix, iy, bu, iz, c5, iA, iB, c6, iC, iD, iE, iF, iG, iH, iI, c7 int32
	var iJ, iK, iL, c8, iM, P, c9, iN, aG, iO, da, iP, iQ, iR, iS, iT int32
	var db, iU, iV, aH, dc, iW, iX, iY, iZ, i0, i1, i2, dd, i3, i4, bv int32
	var i5, de, i6, i7, df, i8, i9, ja, jb, jc, jd, je, dg, jf, jg, jh int32
	var dh, ji, V, jj, jk, jl, aI, aJ, jm, jn, jo, Q, jp, jq, jr, aK int32
	var aL, js, jt, ju, jv, jw, aa, ab, jx, jy, jz, jA, jB, aM, aN, jC int32
	var jD, jE, aO, jF, jG, jH, jI, aP, aQ, aR, jJ, jK, jL, di, bw, bx int32
	var by, bz, bA, bB, bC, aj, jM, jN, jO, jP, aS, dj, bD, dk, dl, bE int32
	var dm, dn, do, jQ, bF, dp, jR, jS, dq, jT, jU, dr, jV, bG, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, bH, j4, j5, j6, j7, j8, j9, ka, kb, ds int32
	var kc, kd, ke, kf, kg, kh, ki, dt, kj, kk, kl, km, kn, ko, kp, ak int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, kq, bI, kr, ks, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, kt, ku, kv, kw int32
	var kx, ky, D, kz, kA, kB int32
	F = 0
	du = m.G1
	if du == 2 {
		goto s
	}
	R = l0
	S = l1
	bJ = l2
	bK = F
	G = F
	H = F
	w = F
	x = F
	a4 = F
	h = F
	I = F
	y = F
	a5 = F
t:
	dM = m.G1
	if dM == 2 {
		goto u
	}
	g = F
v:
	dT = m.G1
	if dT == 0 {
		goto w
	}
	d = bJ
	al = bK
x:
	dV = m.G1
	if dV == 0 {
		goto y
	}
	ac = al
	am = a4
	E = a5
z:
	d0 = m.G1
	if ac != 0 {
		goto A
	}
	bP = 1
B:
	if bP == 0 {
		T = R
		L = am
		goto d
	}
	d1 = m.G1
	bQ = 0
	if base.B2i32(d1 == bQ)|base.B2i32(g == bQ) != 0 {
		goto C
	}
	ap = am
D:
	eC = m.G1
	if eC == 0 {
		goto E
	}
	T = R
	L = ap
d:
	eD = m.G1
	if eD == 0 {
		goto F
	}
	X = S
	aq = ac
G:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	c = T
I:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	aw = aq
K:
	fQ = m.G1
	if fQ == 0 {
		goto L
	}
M:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	e = X
O:
	gt = m.G1
	if gt != 0 {
		goto P
	}
	ai = d + 24
Q:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	f = L
S:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	A = I
U:
	g1 = m.G1
	if g1 == 0 {
		goto V
	}
	Y = ai
	ax = G
	U = H
W:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	g5 = m.G1
	if g5 == 0 {
		goto Z
	}
	ay = ax
	B = E
aa:
	g6 = m.G1
	if g6 == 0 {
		goto ab
	}
	az = ay
ac:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	C = y
ae:
	hH = m.G1
	if hH == 0 {
		goto af
	}
	aB = az
ag:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
	N = U
ai:
	ig = m.G1
	if ig == 0 {
		goto aj
	}
	aD = Y
	Z = aB
	aE = w
	bt = x
ak:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	P = bt
am:
	if Z != 0 {
		goto an
	}
	c9 = 0
ao:
	iN = m.G1
	if iN != 0 {
		goto ap
	}
	aG = c9
aq:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
	V = Z
as:
	jj = m.G1
	if jj == 0 {
		goto at
	}
	aI = aG
	aJ = aE
au:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(g == 11) != 0 {
		goto av
	}
	Q = aI
aw:
	jp = m.G1
	if jp == 0 {
		goto ax
	}
	aK = aJ
	aL = h
ay:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 12) != 0 {
		goto az
	}
aA:
	ju = m.G1
	if ju == 0 {
		goto aB
	}
	aa = aK
	ab = aL
aC:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(g == 13) != 0 {
		goto aD
	}
aE:
	jz = m.G1
	if jz == 0 {
		goto aF
	}
	aM = V
	aN = N
aG:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(g == 14) != 0 {
		goto aH
	}
	aO = aN
aI:
	jF = m.G1
	if jF == 0 {
		goto aJ
	}
	aP = aM
	aQ = P
	aR = A
aK:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 15) != 0 {
		goto aL
	}
	di = Q
aM:
	bw = aP
	bx = aO
	by = aa
	bz = aQ
	bA = ab
	bB = aR
	bC = C
	aj = di
aN:
	jM = m.G1
	if jM == 0 {
		goto aO
	}
	bG = c
aP:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 16) != 0 {
		goto aQ
	}
aR:
	kp = m.G1
	if kp == 0 {
		goto aS
	}
	ak = bG
	aT = e
	aU = aj
	aV = bw
	aW = bx
	aX = by
	aY = bz
	aZ = f
	a0 = bA
	a1 = bB
	a2 = bC
	a3 = B
b:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(g == 17) != 0 {
		goto aT
	}
aU:
	ks = m.G1
	if ks == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 52
	dy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = dz
	S = dL
	bJ = dA
	bK = dB
	G = dC
	H = dD
	w = dE
	x = dF
	a4 = dG
	h = dH
	I = dI
	y = dK
	a5 = dJ
	goto t
a:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = v
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 52
	m.StepsLeft = b
	return 0
u:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	g = dS
	goto v
w:
	dU = m.G0
	bL = dU - 32
	m.G0 = bL
	d = bL
	al = base.B2i32(R <= 0)
	goto x
y:
	if al != 0 {
		ak = R
		aT = S
		aU = al
		aV = G
		aW = H
		aX = w
		aY = x
		aZ = a4
		a0 = h
		a1 = I
		a2 = y
		a3 = a5
		goto b
	}
	bM = 2
	dW = *(*int32)(unsafe.Add(a, uint32(R<<(uint(bM)%32)+S-4)))
	dX = m.G0
	bN = 16
	a6 = dX - bN
	m.G0 = a6
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bO
	dY = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.StepsLeft = b - 1
	dZ = Fn6940(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + bN
	ac = base.B2i32(dZ == 0)
	am = bM
	E = dW
	goto z
A:
	bP = d0
	goto B
C:
	a7 = 0
	d2 = m.G1
	if d2 == 2 {
		goto aW
	}
	W = E
	bS = a7
aX:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	a8 = a7
aZ:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	an = bS
	bU = a7
a1:
	eh = m.G1
	if eh == 0 {
		goto a2
	}
	ao = an
a3:
	ei = m.G1
	bV = 0
	if base.B2i32(ei == bV)|base.B2i32(a8 == bV) != 0 {
		goto a4
	}
	a9 = W
a5:
	el = m.G1
	if el == 0 {
		goto a6
	}
	ad = a9
	bW = ao
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
	ba = bW
a9:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(a8 == 1) != 0 {
		goto ba
	}
	bY = ad
bb:
	er = m.G1
	if er == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eB = m.G1
	if eB == 1 {
		i = R
		j = S
		k = ac
		l = G
		n = H
		o = w
		p = x
		q = am
		r = h
		s = I
		t = y
		u = E
		v = 0
		goto a
	}
	ap = bb
	goto D
aW:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	W = d7
	bS = d8
	goto aX
e:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = b1
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	bb = 0
	goto c
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	a8 = ef
	goto aZ
a0:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	an = bT
	bU = bT & 32768
	goto a1
a2:
	if bU != 0 {
		ad = W
		bW = an
		goto a7
	}
	ao = int32(uint32(an)>>16) & 15
	goto a3
a4:
	m.StepsLeft = b - 1
	ej = Fn3097(m, W, ao)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bZ = W
		b0 = ao
		b1 = 0
		goto e
	}
	a9 = ej
	goto a5
a6:
	bb = a9
	goto c
a8:
	en = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	ba = en
	goto a9
ba:
	m.StepsLeft = b - 1
	ep = Fn3097(m, ad, ba)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eq = m.G1
	if eq == bX {
		bZ = ad
		b0 = ba
		b1 = bX
		goto e
	}
	bY = ep
	goto bb
bc:
	bb = bY
	goto c
E:
	b3 = R - 1
	if b3 != 0 {
		T = b3
		L = ap
		goto d
	}
	ak = 0
	aT = S
	aU = ac
	aV = G
	aW = H
	aX = w
	aY = x
	aZ = ap
	a0 = h
	a1 = I
	a2 = y
	a3 = E
	goto b
F:
	b4 = base.B2i32(T != 1)
	if T != 1 {
		ak = T
		aT = S
		aU = b4
		aV = G
		aW = H
		aX = w
		aY = x
		aZ = L
		a0 = h
		a1 = I
		a2 = y
		a3 = E
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	X = eE
	aq = b4
	goto G
H:
	b5 = 0
	eG = m.G1
	if eG == 2 {
		goto bd
	}
	bc = b5
be:
	eN = m.G1
	eO = m.G1
	if eO == 2 {
		goto bf
	}
	b6 = b5
bg:
	if base.B2i32(eN == 0)|base.B2i32(b6 == 0) != 0 {
		goto bh
	}
	ar = bc
bi:
	eX = m.G1
	if eX == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = 1
	e8 = m.G1
	if e8 == ca {
		i = T
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = ca
		goto a
	}
	c = b9
	goto I
bd:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bc = eM
	goto be
bk:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + b8
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bc
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + b8
	b9 = 0
	goto f
bf:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b6 = eU
	goto bg
bh:
	b7 = 1
	m.StepsLeft = b - 1
	eV = Fn2827(m, b7, 52)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == b7 {
		goto bk
	}
	ar = eV
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 1
	b9 = ar
	goto f
J:
	cb = 2
	as = 0
	fa = m.G1
	if fa == cb {
		goto bl
	}
	O = c
	ae = cb
	cc = as
	cd = as
bm:
	fj = m.G1
	if fj == 2 {
		goto bn
	}
	bd = as
bo:
	fq = m.G1
	if fq == 0 {
		goto bp
	}
	au = cc
	J = cd
	ch = as
bq:
	fu = m.G1
	if fu == 0 {
		goto br
	}
	af = ae
bs:
	fv = m.G1
	ci = 0
	if base.B2i32(fv == ci)|base.B2i32(bd == ci) != 0 {
		goto bt
	}
	be = au
bu:
	fy = m.G1
	if fy == 0 {
		goto bv
	}
bw:
	cj = af
	bf = be
bx:
	fA = m.G1
	if fA == 0 {
		goto by
	}
	ck = cj
	cl = bf
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	bg = O
bB:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bd == 1) != 0 {
		goto bC
	}
bD:
	fF = m.G1
	if fF == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fP = m.G1
	if fP == 1 {
		i = c
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 2
		goto a
	}
	aw = cr
	goto K
bl:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	fg = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(at)+12))
	O = ff
	ae = fg
	cc = fi
	cd = fh
	goto bm
h:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cq
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cp
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 16
	cr = 0
	goto g
bn:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bd = fp
	goto bo
bp:
	fr = m.G0
	ce = fr - 16
	m.G0 = ce
	m.StepsLeft = b - 1
	Fn7656(m, O, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fs = Fn7660(m, O, 18011764, 3)
	a = m.M
	b = m.StepsLeft
	if fs != 0 {
		goto i
	}
	cf = int32(*(*int8)(unsafe.Add(a, _consts[71])))
	if 51 <= cf {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn7662(m, O)
	a = m.M
	b = m.StepsLeft
i:
	cg = 2
	au = cg
	J = ce
	ch = base.B2i32(ae != cg)
	goto bq
j:
	m.StepsLeft = b - 1
	Fn7663(m, O)
	a = m.M
	b = m.StepsLeft
	goto i
bF:
	if cf != 51 {
		goto j
	}
	ft = int32(*(*int8)(unsafe.Add(a, _consts[72])))
	if 50 < ft {
		goto j
	}
	goto bG
br:
	if base.B2i32(ch == 0)&base.B2i32(L == 2) != 0 {
		cj = ae
		bf = au
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	af = J + 4
	goto bs
bt:
	m.StepsLeft = b - 1
	fw = Fn2500(m, 4347, af, J)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		cn = O
		co = af
		cp = au
		cq = 0
		goto h
	}
	be = fw
	goto bu
bv:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	if fz != 0 {
		ck = af
		cl = be
		goto bz
	}
	goto bw
by:
	m.G0 = J + 16
	cr = bf
	goto g
bA:
	m.StepsLeft = b - 1
	Fn7651(m, O)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	bg = fC
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2493(m, bg)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fE = m.G1
	if fE == cm {
		cn = bg
		co = ck
		cp = cl
		cq = cm
		goto h
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw
	goto M
N:
	bh = 0
	fS = m.G1
	if fS == 2 {
		goto bH
	}
	bi = X
	bj = 4342
	bk = 4343
	bl = bh
	bm = bh
bI:
	f2 = m.G1
	if f2 == 2 {
		goto bJ
	}
	bn = bh
bK:
	f9 = m.G1
	cs = 0
	if base.B2i32(f9 == cs)|base.B2i32(bn == cs) != 0 {
		goto bL
	}
	K = bl
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
bO:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bn == 1) != 0 {
		goto bP
	}
	cu = bm
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gs = m.G1
	if gs == 1 {
		i = c
		j = X
		k = aw
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 3
		goto a
	}
	e = cx
	goto O
bH:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 20
	fW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bi = fX
	bj = f1
	bk = fY
	bl = fZ
	bm = f0
	goto bI
l:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = cw
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bm
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 20
	cx = 0
	goto k
bJ:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	bn = f8
	goto bK
bL:
	m.StepsLeft = b - 1
	ga = Fn2944(m, 32)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		cv = bl
		cw = 0
		goto l
	}
	K = ga
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto bO
bP:
	m.StepsLeft = b - 1
	ge = Fn7538(m)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gf = m.G1
	if gf == ct {
		cv = K
		cw = ct
		goto l
	}
	cu = ge
	goto bQ
bR:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cu
	cx = K
	goto k
P:
	ai = aw
	goto Q
R:
	cy = 0
	gv = m.G1
	if gv == 2 {
		goto bS
	}
	bo = cy
bT:
	gC = m.G1
	gD = m.G1
	if gD == 2 {
		goto bU
	}
	cz = cy
bV:
	if base.B2i32(gC == 0)|base.B2i32(cz == 0) != 0 {
		goto bW
	}
	cB = bo
bX:
	gM = m.G1
	if gM == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gX = m.G1
	if gX == 1 {
		i = c
		j = e
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 4
		goto a
	}
	f = cD
	goto S
bS:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	bo = gB
	goto bT
bZ:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cC
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bo
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cC
	cD = 0
	goto m
bU:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cz = gJ
	goto bV
bW:
	cA = 1
	m.StepsLeft = b - 1
	gK = Fn2827(m, cA, 12)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == cA {
		goto bZ
	}
	cB = gK
	goto bX
bY:
	cD = cB
	goto m
T:
	m.StepsLeft = b - 1
	gZ = Fn7729(m, ai, f, e, c)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		i = c
		j = e
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = f
		r = h
		s = I
		t = y
		u = E
		v = 5
		goto a
	}
	A = gZ
	goto U
V:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = 0
	ax = d + 16
	U = g2
	goto W
X:
	m.StepsLeft = b - 1
	Fn7973(m, ax, U, c, 0)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		i = c
		j = e
		k = Y
		l = ax
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = E
		v = 6
		goto a
	}
	goto Y
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = base.B2i32(cE == 0)
	B = cE
	goto aa
ab:
	if ay != 0 {
		g8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
		g9 = *(*int32)(unsafe.Add(a, uint32(g8+336)))
		ha = *(*int32)(unsafe.Add(a, uint32(g9)))
		az = ha
		goto ac
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bw = ay
	bx = U
	by = w
	bz = x
	bA = h
	bB = A
	bC = y
	aj = g7
	goto aN
ad:
	cF = 0
	hc = m.G1
	if hc == 2 {
		goto b0
	}
	aA = az
	cH = cF
b1:
	hj = m.G1
	if hj != 0 {
		goto b2
	}
	bp = 0
b3:
	hk = m.G1
	hl = m.G1
	if hl == 2 {
		goto b4
	}
	cI = cF
b5:
	if base.B2i32(hk == 0)|base.B2i32(cI == 0) != 0 {
		goto b6
	}
	bq = aA
b7:
	hu = m.G1
	if hu == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hG = m.G1
	if hG == 1 {
		i = c
		j = e
		k = Y
		l = az
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = B
		v = 7
		goto a
	}
	C = cO
	goto ae
b9:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aA
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = bp
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	cO = 0
	goto n
b0:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 8
	hg = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(cG)))
	hi = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aA = hh
	cH = hi
	goto b1
b2:
	bp = cH
	goto b3
b4:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cI = hr
	goto b5
b6:
	m.StepsLeft = b - 1
	hs = Fn1920(m, aA)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto b9
	}
	bq = hs
	goto b7
b8:
	cJ = 0
	if cJ < bq {
		goto ca
	}
	cK = cJ
cb:
	cL = cK & 16777215
	hv = *(*int32)(unsafe.Add(a, _consts[17]))
	if cL < hv {
		goto cc
	}
	cM = bp
cd:
	cO = cM
	goto n
ca:
	cK = bq
	goto cb
cc:
	hw = *(*int32)(unsafe.Add(a, uint32(cL<<4)+uint32(_consts[18])))
	cM = hw
	goto cd
af:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+216)))
	aB = hJ
	goto ag
ah:
	cP = 0
	hL = m.G1
	if hL == 2 {
		goto ce
	}
	aC = aB
	cR = cP
cf:
	hS = m.G1
	if hS == 2 {
		goto cg
	}
	cS = cP
ch:
	hZ = m.G1
	if hZ == 0 {
		goto ci
	}
	br = cR
cj:
	h1 = m.G1
	cT = 0
	if base.B2i32(h1 == cT)|base.B2i32(cS == cT) != 0 {
		goto ck
	}
	cU = aC
cl:
	h4 = m.G1
	if h4 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ie = m.G1
	if ie == 1 {
		i = c
		j = e
		k = Y
		l = aB
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 8
		goto a
	}
	N = cW
	goto ai
ce:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 8
	hP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aC = hQ
	cR = hR
	goto cf
cn:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aC
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = br
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	cW = 0
	goto o
cg:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	cS = hY
	goto ch
ci:
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	br = h0
	goto cj
ck:
	m.StepsLeft = b - 1
	h2 = Fn1414(m, br, aC)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto cn
	}
	cU = h2
	goto cl
cm:
	cW = cU
	goto o
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(bs+240)))
	cY = 0
	cZ = base.B2i32(cX == cY)
	if cZ == cY {
		goto co
	}
	c0 = Y
cp:
	aD = c0
	Z = cX
	aE = cZ
	bt = bs
	goto ak
co:
	ih = *(*int32)(unsafe.Add(a, uint32(bs+216)))
	c0 = ih
	goto cp
al:
	c1 = 0
	ij = m.G1
	if ij == 2 {
		goto cq
	}
	aF = aD
	c3 = c1
cr:
	iq = m.G1
	if iq == 2 {
		goto cs
	}
	c4 = c1
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	bu = c3
cv:
	iz = m.G1
	c5 = 0
	if base.B2i32(iz == c5)|base.B2i32(c4 == c5) != 0 {
		goto cw
	}
	c6 = aF
cx:
	iC = m.G1
	if iC == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iM = m.G1
	if iM == 1 {
		i = c
		j = e
		k = aD
		l = Z
		n = N
		o = aE
		p = bt
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 9
		goto a
	}
	P = c8
	goto am
cq:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 8
	in = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(c2)))
	ip = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aF = io
	c3 = ip
	goto cr
cz:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aF
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bu
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 8
	c8 = 0
	goto p
cs:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	c4 = iw
	goto ct
cu:
	iy = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = iy
	goto cv
cw:
	m.StepsLeft = b - 1
	iA = Fn1414(m, bu, aF)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cz
	}
	c6 = iA
	goto cx
cy:
	c8 = c6
	goto p
an:
	c9 = Z + 1
	goto ao
ap:
	aG = aD
	goto aq
ar:
	da = 0
	iP = m.G1
	if iP == 2 {
		goto cA
	}
	aH = aG
	dc = da
cB:
	iW = m.G1
	if iW == 2 {
		goto cC
	}
	dd = da
cD:
	i3 = m.G1
	if i3 == 0 {
		goto cE
	}
	bv = dc
cF:
	i5 = m.G1
	de = 0
	if base.B2i32(i5 == de)|base.B2i32(dd == de) != 0 {
		goto cG
	}
	df = aH
cH:
	i8 = m.G1
	if i8 == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ji = m.G1
	if ji == 1 {
		i = c
		j = e
		k = aG
		l = Z
		n = N
		o = aE
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 10
		goto a
	}
	V = dh
	goto as
cA:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 8
	iT = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(db)))
	iV = *(*int32)(unsafe.Add(a, uint32(db)+4))
	aH = iU
	dc = iV
	goto cB
cJ:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aH
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = bv
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	dh = 0
	goto q
cC:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	dd = i2
	goto cD
cE:
	i4 = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = i4
	goto cF
cG:
	m.StepsLeft = b - 1
	i6 = Fn1414(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto cJ
	}
	df = i6
	goto cH
cI:
	dh = df
	goto q
at:
	jk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aI = jk
	aJ = jl
	goto au
av:
	m.StepsLeft = b - 1
	jn = Fn7944(m, aI, C, N, P, V, aJ)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		i = c
		j = e
		k = aI
		l = V
		n = N
		o = aJ
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 11
		goto a
	}
	Q = jn
	goto aw
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aK = jq
	aL = jr
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7977(m, aK, N, Q, aL)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		i = c
		j = e
		k = Q
		l = V
		n = N
		o = aK
		p = P
		q = f
		r = aL
		s = A
		t = C
		u = B
		v = 12
		goto a
	}
	goto aA
aB:
	jv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aa = jv
	ab = jw
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn7978(m, aa, N, P, V, ab)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		i = c
		j = e
		k = Q
		l = V
		n = N
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 13
		goto a
	}
	goto aE
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aM = jA
	aN = jB
	goto aG
aH:
	m.StepsLeft = b - 1
	jD = Fn7945(m, aM, A, C, Q, aN)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = c
		j = e
		k = Q
		l = aM
		n = aN
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 14
		goto a
	}
	aO = jD
	goto aI
aJ:
	jG = *(*int32)(unsafe.Add(a, _consts[73]))
	jH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aP = jG
	aQ = jH
	aR = jI
	goto aK
aL:
	m.StepsLeft = b - 1
	jK = Fn7979(m, aP, aQ, aO, C, Q, aR)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		i = c
		j = e
		k = Q
		l = aP
		n = aO
		o = aa
		p = aQ
		q = f
		r = ab
		s = aR
		t = C
		u = B
		v = 15
		goto a
	}
	di = jK
	goto aM
aO:
	jN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	switch jN - 2 {
	case 0:
		goto cK
	default:
	case 2:
		goto cL
	}
r:
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn7555(m, aS+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, aS+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7535(m, aS+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, aS)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if dj != 0 {
		goto cM
	}
cN:
	dl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dl != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, f)
	a = m.M
	b = m.StepsLeft
	dn = 0
	do = c + 32
	jQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if jQ != 0 {
		goto cQ
	}
cR:
	jU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, jU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	dr = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	jV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if B == 0 {
		goto cS
	}
	bG = jV
	goto aP
cL:
	jP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	Fn7556(m, jP)
	a = m.M
	b = m.StepsLeft
	goto r
cK:
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn2967(m, jO)
	a = m.M
	b = m.StepsLeft
	goto r
cM:
	bD = dj
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	Fn2967(m, bD)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		bD = dk
		goto cT
	}
	goto cN
cO:
	bE = dl
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	Fn2967(m, bE)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		bE = dm
		goto cU
	}
	goto cP
cQ:
	bF = dn
	dp = dn
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR+bF+4)))
	m.StepsLeft = b - 1
	Fn2967(m, jS)
	a = m.M
	b = m.StepsLeft
	dq = dp + 1
	jT = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(dq) < uint32(jT) {
		bF = bF + 12
		dp = dq
		goto cV
	}
	goto cR
cS:
	m.G0 = d + 32
	m.StepsLeft = b
	return aj
aQ:
	jX = m.G1
	if jX == 2 {
		goto cW
	}
	bH = aj
cX:
	j4 = m.G1
	j5 = m.G1
	if j5 == 2 {
		goto cY
	}
	ds = 0
cZ:
	if base.B2i32(j4 == 0)|base.B2i32(ds == 0) != 0 {
		goto c0
	}
c1:
	kd = m.G1
	if kd == 0 {
		goto c2
	}
c3:
	ko = m.G1
	if ko == 1 {
		i = bG
		j = e
		k = aj
		l = bw
		n = bx
		o = by
		p = bz
		q = f
		r = bA
		s = bB
		t = bC
		u = B
		v = 16
		goto a
	}
	goto aR
cW:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	bH = j3
	goto cX
c4:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	dt = 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + dt
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = bH
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + dt
	goto c3
cY:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	ds = kb
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn2486(m, bH, 6, 10)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bI = 1
	m.StepsLeft = b - 1
	Fn6954(m, ak, bI, bI)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == bI {
		i = ak
		j = aT
		k = aU
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = 17
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
