package p113

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p103"
	"math"
	"unsafe"
)

func Fn304(m *base.Module, l0 int32) int32 {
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
	aG = base.B2i32(J == 17201076)
	if J == 17201076 {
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
	Fn4019(m, U, 17201076)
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
		K = 18725124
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
	aO = 18726620
aa:
	K = aO
	goto b
Y:
	K = 18725120
	goto b
X:
	K = 18725116
	goto b
Z:
	aO = 18725052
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
	bJ = Fn360(m, c)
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
	Fn371(m, c)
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
	Fn371(m, c)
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
	ax = 16941618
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
	ch = Fn7439(m, aw, ax, T)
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
	Fn4020(m, d, 16871513)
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
func Fn350(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, aF, aG, aH, aI, i, aJ, aK, aL, aM, aN, aO, aP, l, g int32
	var L, V, W, X, N, aQ, aR, aS, aT, aU, aV, aW, n, aX, aY, Y int32
	var Z, O, d, f, aZ, h, a0, a1, P, aa, ab, ac, C, D, a2, ad int32
	var ae, a3, a4, e, a5, a6, r, a7, af, a8, a9, ag, ba, Q, bb, E int32
	var bc, ah, ai, o, j, bd, aj, be, bf, c, bg, R, bh, bi, ak, al int32
	var am, p, an, ao, ap, bj, s, F, bk, aq, bl, bm, G, bn, ar, t int32
	var u, H, bo, bp, as, bq, br, at, I, J, v, bs, au, av, S, K int32
	var bt, aw, T, ax, ay, az, aA, aB, aC, bu, aD, U, bv, w, x, y int32
	var z, A, B, bw, bx, by, bz, bA, bB, k, bC, bD, bE int32
	q = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	l = l0
	g = l2
	L = l3
	V = q
	W = q
	X = q
	N = q
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	n = q
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	O = V
	d = W
	f = X
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	C = O
	D = N
n:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(n == ad) != 0 {
		goto o
	}
	e = C
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	r = l
r:
	a7 = m.G1
	if r != 0 {
		goto s
	}
	af = 1
t:
	if af != 0 {
		goto u
	}
	E = r
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	o = f
	j = D
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	c = E
z:
	bg = m.G1
	if bg == 0 {
		goto A
	}
	R = g
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	s = R
	F = j
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
	G = c
F:
	bn = m.G1
	if G != 0 {
		goto G
	}
	ar = 1
H:
	if ar == 0 {
		I = G
		J = s
		v = e
		goto b
	}
	t = G
	u = s
	H = F
c:
	bo = m.G1
	if bo == 0 {
		goto I
	}
J:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	at = e
L:
	I = t
	J = u
	v = at
b:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	au = I
	av = J
	S = v
	K = o
N:
	bt = m.G1
	if bt != 0 {
		goto O
	}
	aw = -4713 - S
	T = base.I32_div_u_s(aw, K)
	ax = -1
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = (T^ax)<<(uint(ay)%32) | ay
	az = T
	aA = K + (aw - T*K ^ ax)
P:
	aB = az
	aC = aA
Q:
	bu = m.G1
	if bu != 0 {
		goto R
	}
	aD = aC - 4712
S:
	U = aD
d:
	bv = m.G1
	if bv == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = aJ
	g = aP
	L = aK
	V = aL
	W = aM
	X = aN
	N = aO
	goto h
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = A
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto j
k:
	aY = m.G0
	Y = aY + -64
	m.G0 = Y
	if base.F64_lt(l1, float64(0)) != 0 {
		goto V
	}
	Z = 584388
W:
	O = base.B2i32(l&1 == 0)
	d = Y
	f = Z
	goto l
V:
	Z = 584400
	goto W
m:
	if O != 0 {
		ac = N
		goto e
	}
	h = l >> 1
	a0 = base.B2i32(1073737110 < h)
	if 1073737110 < h {
		ac = a0
		goto e
	}
	a1 = base.B2i32(h < -4712)
	if h < -4712 {
		au = a1
		av = g
		S = h
		K = f
		goto N
	}
	P = h + 4712
	aa = base.I32_div_u_s(P, f)
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa<<(uint(ab)%32) | ab
	if uint32(P) < uint32(f) {
		U = h
		goto d
	}
	aB = h
	aC = P - f*aa
	goto Q
e:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 9425
	C = d + 48
	D = ac
	goto n
o:
	ae = 1
	m.StepsLeft = b - 1
	a3 = Fn8625(m, l, 43, ae, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ae {
		w = l
		x = g
		y = C
		z = f
		A = D
		B = 0
		goto a
	}
	e = a3
	goto p
q:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = a6
	goto r
s:
	af = a7
	goto t
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 1) != 0 {
		goto X
	}
	Q = r
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
aa:
	E = Q
	goto v
X:
	m.StepsLeft = b - 1
	a9 = Fn7939(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	ag = 1
	ba = m.G1
	if ba == ag {
		w = r
		x = g
		y = e
		z = f
		A = D
		B = ag
		goto a
	}
	Q = a9
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	goto aa
w:
	ah = 1
	ai = f<<(uint(ah)%32) | ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	o = ai
	j = d + 32
	goto x
y:
	aj = 1
	m.StepsLeft = b - 1
	be = Fn8625(m, e, E, aj, j)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == aj {
		w = E
		x = g
		y = e
		z = o
		A = j
		B = 2
		goto a
	}
	c = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	R = base.B2i32(c == 0)
	goto B
C:
	if R != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bi & 31
ab:
	p = am - 10
	switch p {
	case 0:
		t = c
		u = p
		H = j
		goto c
	default:
	case 5:
		goto ac
	case 11:
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	s = bj
	F = d + 16
	goto D
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = base.B2i32(ao != 1)
	if ao != 1 {
		t = ap
		u = p
		H = j
		goto c
	}
	I = ap
	J = p
	v = e
	goto b
ad:
	an = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		t = an
		u = p
		H = j
		goto c
	}
	I = an
	J = p
	v = e
	goto b
f:
	ak = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ak)%32)&43 != 0 {
		goto af
	}
	al = 0
ag:
	if al != 0 {
		goto ae
	}
	am = c&1 | 20
	goto ab
af:
	al = base.B2i32(uint32(ak) <= 5)
	goto ag
E:
	aq = 1
	m.StepsLeft = b - 1
	bl = Fn8625(m, c, s, aq, F)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == aq {
		w = c
		x = s
		y = e
		z = o
		A = F
		B = 3
		goto a
	}
	G = bl
	goto F
G:
	ar = bn
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto J
K:
	as = 1
	m.StepsLeft = b - 1
	bq = Fn8625(m, e, 37, as, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == as {
		w = t
		x = u
		y = e
		z = o
		A = H
		B = 4
		goto a
	}
	at = bq
	goto L
M:
	U = v>>1 - 4712
	goto d
O:
	az = S
	aA = au
	goto P
R:
	aD = aB
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(L))) = U
	m.G0 = d - -64
	goto U
}
func Fn488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, bg, P, Q, aC int32
	var u, aD, ag, bh, bi, bj, bk, bl, bm, bn, o, bo, bp, ah, d, p int32
	var bq, aE, aF, aG, br, bs, ai, bt, bu, aH, bv, R, f, bw, H, bx int32
	var by, bz, bA, bB, I, bC, bD, bE, bF, bG, v, aI, aj, aJ, w, bH int32
	var bI, bJ, bK, bL, bM, bN, J, bO, bP, aK, aL, S, q, bQ, aM, bR int32
	var bS, e, bT, x, bU, bV, aN, aO, ak, K, L, bW, T, al, am, bX int32
	var aP, bY, bZ, aQ, b0, b1, an, b2, aR, b3, ao, aS, aT, b4, b5, b6 int32
	var U, V, W, b7, b8, b9, X, Y, Z, aa, ab, ca, cb, cc, cd, ce int32
	var cf, N, cg, ch, ci, aU, aV, cj, g, ck, O, cl, cm, aW, aX, ap int32
	var ac, i, cn, ad, aq, ar, co, cp, cq, aY, cr, aZ, cs, y, ct, a0 int32
	var c, j, h, cu, cv, cw, cx, cy, cz, cA, a1, as, at, a2, z, ae int32
	var a3, au, av, aw, cB, cC, cD, a4, r, k, l, n, cE, a5, cF, ax int32
	var cG, cH, cI, ay, cJ, az, af, aA, aB, cK, cL, cM, A, B, C, D int32
	var E, F, cN, cO, cP, cQ, cR, cS, G, cT, cU, cV int32
	var cW int64
	s = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	P = l0
	Q = s
	aC = s
	u = s
	aD = s
	ag = s
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	o = s
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	d = aC
	p = aD
n:
	bq = m.G1
	aE = 0
	if base.B2i32(bq == aE)|base.B2i32(o == aE) != 0 {
		goto o
	}
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	R = P
	f = ag
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	g = Q
t:
	ck = m.G1
	if ck != 0 {
		goto u
	}
	O = g & 3
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	ap = O
	ac = u
	i = p
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	ar = ap
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	aY = ar
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	c = aY
	j = g
	h = ac
F:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	au = j
	av = h
	aw = i
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	a4 = c
J:
	r = a4
	k = au
	l = av
	n = aw
a:
	cE = m.G1
	if cE == 0 {
		goto K
	}
	ax = r
L:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	ay = ax
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	az = ay
	af = k
	aA = l
	aB = n
e:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 5) != 0 {
		goto P
	}
Q:
	cM = m.G1
	if cM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	P = bb
	Q = bg
	aC = bc
	u = bd
	aD = be
	ag = bf
	goto j
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = F
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = b
	return 0
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = bn
	goto l
m:
	bp = m.G0
	ah = bp - 32
	m.G0 = ah
	d = ah
	p = ah + 24
	goto n
o:
	aF = 0
	aG = 1
	m.StepsLeft = b - 1
	Fn520(m, p, P, aF, aG)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == aG {
		A = P
		B = Q
		C = u
		D = p
		E = ag
		F = aF
		goto b
	}
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aH = 9
	bv = base.I32_div_u_s(bu*aH+17, aH)
	R = bv
	f = ai
	goto r
s:
	H = 0
	bx = m.G1
	if bx == 2 {
		goto S
	}
	v = R
	aI = H
	aj = H
	aJ = H
	w = H
T:
	bH = m.G1
	if bH == 2 {
		goto U
	}
	J = H
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	S = aI
	q = aJ
X:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(J == aM) != 0 {
		goto Y
	}
	e = aj
Z:
	bT = m.G1
	if bT != 0 {
		goto aa
	}
	x = base.B2i32(e == 0)
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	ak = x
	K = q
	L = w
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	am = ak
af:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(J == 1) != 0 {
		goto ag
	}
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	aQ = am
aj:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto ak
	}
	an = e + 20
	if L&1 != 0 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an)))
	aR = b2
am:
	*(*int32)(unsafe.Add(a, uint32(aR))) = v
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ao = an
	aS = b3 & 8
an:
	if aS != 0 {
		goto ao
	}
	aT = 1
ap:
	if aT != 0 {
		goto aq
	}
ar:
	b6 = m.G1
	if b6 == 0 {
		goto as
	}
	U = ao
	V = K
	W = L
d:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(J == 3) != 0 {
		goto at
	}
au:
	b9 = m.G1
	if b9 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = 1
	cj = m.G1
	if cj == aV {
		A = R
		B = Q
		C = u
		D = p
		E = f
		F = aV
		goto b
	}
	g = aU
	goto t
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	bD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	v = bC
	aI = bD
	aj = bG
	aJ = bE
	w = bF
	goto T
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ab
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aa
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	aU = 0
	goto f
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	J = bN
	goto V
W:
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = 1
	if uint32(v) <= uint32(aK) {
		goto aw
	}
	aL = v
ax:
	S = bP
	q = aL<<2 + 16
	goto X
aw:
	aL = aK
	goto ax
Y:
	m.StepsLeft = b - 1
	bR = Fn4473(m, S, q, 17212784)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		X = S
		Y = aj
		Z = q
		aa = w
		ab = 0
		goto c
	}
	e = bR
	goto Z
aa:
	x = S
	goto ab
ac:
	if x != 0 {
		U = x
		V = q
		W = w
		goto d
	}
	if e&3 != 0 {
		U = x
		V = q
		W = w
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV&31 != 12 {
		U = x
		V = q
		W = w
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = aN & -2
	ak = aO
	K = aO
	L = aN
	goto ad
ae:
	T = ak
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17212784 {
		aQ = T
		goto aj
	}
	al = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if al != 0 {
		T = al
		goto ay
	}
	am = al
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, K, 17212784)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bY = m.G1
	if bY == aP {
		X = am
		Y = e
		Z = K
		aa = L
		ab = aP
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ao = aQ
	aS = v
	goto an
al:
	aR = an
	goto am
ao:
	aT = b0
	goto ap
aq:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(J == 2) != 0 {
		goto az
	}
aA:
	goto ar
az:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		X = ao
		Y = e
		Z = K
		aa = L
		ab = 2
		goto c
	}
	goto aA
as:
	aU = e
	goto f
at:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16852159)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		X = U
		Y = e
		Z = V
		aa = W
		ab = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = R
	goto v
w:
	if O != 0 {
		az = O
		af = g
		aA = u
		aB = p
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm&31 != 12 {
		az = O
		af = g
		aA = u
		aB = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = aW & -2
	ap = aX
	ac = aW
	i = aX
	goto x
y:
	ad = ap
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17212784 {
		aY = ad
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aq != 0 {
		ad = aq
		goto aB
	}
	ar = aq
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17212784)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		A = ar
		B = g
		C = ac
		D = i
		E = f
		F = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aZ = g + 20
	if ac&1 == 0 {
		goto aC
	}
	y = aZ
aD:
	ct = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+12)) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	c = y
	j = a0
	h = base.I32_extend16_s(a0)
	goto F
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = cs
	goto aD
G:
	switch j {
	case 0:
		goto aE
	case 1:
		goto g
	case 2:
		goto aF
	case 3:
		goto h
	default:
	}
	switch j - 65533 {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA
	if 0 < h {
		goto aG
	}
	a1 = -2
aH:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(a1)
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto aI
	}
	z = at
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	ae = z << 2
	if ae != 0 {
		goto aK
	}
aL:
	if uint32(z*9) < 2 {
		r = c
		k = z
		l = ae
		n = a2
		goto a
	}
	au = z
	av = ae
	aw = a2
	goto H
g:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if 0 < h {
		goto aM
	}
	cz = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cz)
	r = c
	k = j
	l = h
	n = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if 0 < h {
		goto aN
	}
	cx = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cx)
	r = c
	k = j
	l = h
	n = i
	goto a
aE:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cv)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	r = c
	k = j
	l = h
	n = i
	goto a
aN:
	cw = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cw)
	r = c
	k = j
	l = h
	n = i
	goto a
aM:
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cy)
	r = c
	k = j
	l = h
	n = i
	goto a
aG:
	a1 = 2
	goto aH
aI:
	z = as
	goto aJ
aK:
	a3 = 16
	base.MemoryCopy(m, c+a3, f+a3, ae)
	goto aL
I:
	m.StepsLeft = b - 1
	cC = Fn528(m, c, 2, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		A = c
		B = au
		C = av
		D = aw
		E = f
		F = 3
		goto b
	}
	a4 = cC
	goto J
K:
	a5 = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cW
	ax = cF
	goto L
M:
	m.StepsLeft = b - 1
	cH = Fn517(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		A = ax
		B = k
		C = l
		D = n
		E = f
		F = 4
		goto b
	}
	ay = cH
	goto N
O:
	m.G0 = d + 32
	m.StepsLeft = b
	return ay
P:
	m.StepsLeft = b - 1
	Fn4020(m, af, 16852159)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		A = az
		B = af
		C = aA
		D = aB
		E = f
		F = 5
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn531(m *base.Module, l0 int32, l1 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	dz = Fn4021(m, ae, 18089328)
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
	dF = Fn7974(m, b6, af, G+12)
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
	ca = *(*int32)(unsafe.Add(a, _consts[4]))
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
	ej = Fn4021(m, d, 18089328)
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
	eo = Fn7977(m, i, I)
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
	er = Fn7969(m, 0)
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
	ew = Fn7975(m, al, I, h)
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
	Fn4102(m, N)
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
	e6 = Fn5926(m, aw, ay)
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
	Fn3993(m, aA, 16977281, aB)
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
	Fn3993(m, aC, 16977334, y)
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
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16783449
	fw = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = fw
	aE = t + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16819710, aE)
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
	cs = *(*int32)(unsafe.Add(a, _consts[4]))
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
	fZ = Fn4021(m, aI, 18089328)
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
	f5 = Fn7974(m, cy, aJ, Q+12)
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
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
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
	gK = Fn4021(m, e, 18089328)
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
	gP = Fn7977(m, l, S)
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
	gS = Fn7969(m, 0)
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
	gX = Fn7975(m, aP, S, k)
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
	Fn4102(m, W)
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
	hx = Fn5926(m, aY, a0)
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
	Fn3993(m, a2, 16977281, a3)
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
	Fn3993(m, a4, 16977334, C)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 16783293
	hX = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = hX
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, bQ, 16819710, t)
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
func Fn727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, av, aw, ax, ay, az, l, aA, aB, aC, aD, aE, aF, c, f, x int32
	var W, X, y, aG, aH, aI, aJ, aK, aL, aM, g, aN, aO, Y, n, h int32
	var aP, aQ, Z, aa, K, D, e, aR, E, L, N, aS, ab, aT, aU, ac int32
	var aV, ad, aW, ae, F, i, j, aX, aY, aZ, a0, a1, a2, af, a3, a4 int32
	var d, O, a5, a6, a7, a8, a9, ba, bb, ag, bc, ah, bd, ai, aj, be int32
	var bf, bg, bh, bi, bj, bk, ak, bl, bm, bn, bo, bp, bq, br, al, bs int32
	var bt, o, P, bu, am, bv, bw, bx, by, bz, bA, bB, bC, an, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ao, bR, bS, bT int32
	var ap, aq, bU, G, bV, H, bW, bX, bY, I, bZ, z, A, B, C, b0 int32
	var b1, b2, Q, R, S, T, b3, b4, J, b5, b6, b7, ar, as, U, at int32
	var au, b8, b9, ca, V, cb, cc, cd, p, q, r, s, t, u, ce, cf int32
	var cg, ch, ci, cj, v, ck, cl, cm int32
	var w int64
	_ = bv
	k = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	f = l1
	x = k
	W = k
	X = k
	y = k
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	g = k
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	n = W
	h = X
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	K = x
	D = n
	e = y
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	N = K
m:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(g == ab) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ac = N
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	F = f
	i = ac
	j = D
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	G = F
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	H = G
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	I = H
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	z = I
	A = i
	B = j
	C = e
b:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	Q = z
	R = A
	S = B
	T = C
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	J = c
F:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	ar = J
	as = Q
	U = R
	at = S
	au = T
J:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	V = ar
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cd = m.G1
	if cd == 0 {
		goto O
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
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aA
	f = aF
	x = aB
	W = aC
	X = aD
	y = aE
	goto e
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = u
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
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
	g = aM
	goto g
h:
	aO = m.G0
	Y = aO + -64
	m.G0 = Y
	n = base.B2i32(c == 0)
	h = Y
	goto i
j:
	if n != 0 {
		z = f
		A = x
		B = n
		C = y
		goto b
	}
	if c&3 != 0 {
		z = f
		A = x
		B = n
		C = y
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		z = f
		A = x
		B = n
		C = y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	K = aa
	D = aa
	e = Z
	goto k
l:
	E = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17218296 {
		ac = E
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if L != 0 {
		E = L
		goto P
	}
	N = L
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, D, 17218296)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		p = c
		q = f
		r = N
		s = D
		t = e
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	ae = ad
R:
	F = base.B2i32(f != 0)
	i = ae
	j = h + 8
	goto s
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aW
	goto R
t:
	aY = m.G1
	if aY == 2 {
		goto S
	}
	d = j
	O = F
T:
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	ag = k
V:
	bc = m.G1
	if d != 0 {
		goto W
	}
	ah = 1
X:
	if ah != 0 {
		goto Y
	}
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	bU = m.G1
	if bU == aq {
		p = c
		q = F
		r = i
		s = j
		t = e
		u = aq
		goto a
	}
	G = ap
	goto u
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d = a3
	O = a4
	goto T
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ap = 0
	goto c
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ag = bb
	goto V
W:
	ah = bc
	goto X
Y:
	bd = m.G1
	ai = 0
	if base.B2i32(bd == ai)|base.B2i32(ag == ai) != 0 {
		goto ac
	}
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	goto Z
ac:
	aj = 0
	be = m.G1
	if be == 2 {
		goto af
	}
	ak = aj
ag:
	bl = m.G1
	if bl == 2 {
		goto ah
	}
	al = aj
ai:
	bs = m.G1
	if bs == 0 {
		goto aj
	}
	P = ak
ak:
	bu = m.G1
	am = 0
	if base.B2i32(bu == am)|base.B2i32(al == am) != 0 {
		goto al
	}
am:
	bx = m.G1
	if bx == 0 {
		goto an
	}
ao:
	bI = m.G1
	if bI == 1 {
		goto ab
	}
	goto ad
af:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ak = bk
	goto ag
ap:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + an
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = P
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + an
	goto ao
ah:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	al = br
	goto ai
aj:
	bt = m.G0
	o = bt - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 785
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16865006
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(o))) = 16789877
	P = o
	goto ak
al:
	m.StepsLeft = b - 1
	bv = Fn9809(m, 18694048, 17011899, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	ap = 1
	goto c
v:
	if G == 0 {
		Q = G
		R = i
		S = j
		T = e
		goto D
	}
	H = h + 8
	goto w
x:
	m.StepsLeft = b - 1
	bX = Fn587(m, i, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		p = c
		q = H
		r = i
		s = j
		t = e
		u = 2
		goto a
	}
	I = bX
	goto y
z:
	if I == 0 {
		ar = c
		as = I
		U = i
		at = j
		au = e
		goto J
	}
	m.G0 = h - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = c
		q = z
		r = A
		s = B
		t = C
		u = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	J = b4
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16789726, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		p = J
		q = Q
		r = R
		s = S
		t = T
		u = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	V = ca
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16819710, h)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = V
		q = as
		r = U
		s = at
		t = au
		u = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn769(m *base.Module, l0 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	if P != 0 {
		D = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aH = Fn4592(m, 32)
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
	aL = Fn4592(m, 16)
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
	aP = Fn4537(m, 8, 4)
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
	aT = Fn4592(m, 16)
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
	aX = Fn4537(m, 8, X)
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
	a2 = Fn4592(m, 16)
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
	a6 = Fn4537(m, 8, 4)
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
	Fn6205(m, d, y, 16965984, 694)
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
	Fn6205(m, d, B, 16966003, 15437)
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
	Fn4013(m, 16846701, 0)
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
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bB = Fn6094(m, g, 5, 16860765, 3377)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	R = b6
	goto aj
ak:
	m.StepsLeft = c - 1
	b8 = Fn4473(m, R, 24, 18084512)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 919
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 920
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 17924568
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
	X = 16949932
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
	cG = Fn1231(m, z, W, 15, 8, aI, X, V)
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
	Z = 921
	aa = C
	ab = 922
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
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aP
	ad = aP
	ae = ac
	goto aE
aF:
	m.StepsLeft = c - 1
	di = Fn4149(m, ad, Z, aa, ab, E)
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
	Fn8601(m, q, aT, 2)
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
	Fn1350(m, ag, ah)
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
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = 18699016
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
		bF = *(*int32)(unsafe.Add(a, _consts[14]))
		s = bF
		goto q
	}
	as = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ax
	V = ax
	W = U
	goto av
aw:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn8635(m, V, T, u, az)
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
	aC = 18699000
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	w = cf
	goto u
aA:
	aC = 18699008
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
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aG
	ab = aG
	ac = aa
	goto aH
aI:
	aI = 0
	m.StepsLeft = b - 1
	cA = Fn8635(m, ab, Z, y, aI)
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
	cO = *(*int32)(unsafe.Add(a, _consts[16]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aP
	ag = aP
	ah = af
	goto aR
aS:
	aR = 0
	m.StepsLeft = b - 1
	c9 = Fn8635(m, ag, ae, C, aR)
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
	aj = 18699024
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
	ds = *(*int32)(unsafe.Add(a, _consts[12]))
	H = ds
	goto I
J:
	m.StepsLeft = b - 1
	du = Fn4760(m, k, H)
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
	dP = Fn5926(m, K, aW)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[13]))
	L = d6
	goto V
W:
	m.StepsLeft = b - 1
	d8 = Fn4760(m, k, L)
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
	et = Fn5926(m, N, a6)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[17]))
	P = eJ
	goto ai
aj:
	m.StepsLeft = b - 1
	eL = Fn4760(m, k, P)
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
	e5 = Fn5926(m, Q, bg)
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
func Fn1441(m *base.Module, l0 int32, l1 int32) int32 {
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
	bn = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bE = Fn8485(m, H, U, 2)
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
	at = 17924788
am:
	A = base.B2i32(c == 0)
	k = at
	goto q
al:
	at = 17924724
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
	Fn4019(m, I, k)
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
	ci = Fn6094(m, o, 5, 16860765, 3377)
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
	Fn1426(m, d, g)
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
	Fn1428(m, d, 0, e, aQ)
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
	Fn4020(m, c, S)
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
	cW = *(*int32)(unsafe.Add(a, _consts[19]))
	aj = cW
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16797859, 0)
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
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, s, aI, aJ, aK, aL, aM, d, c, t, u int32
	var ak, aN, aO, aP, aQ, aR, aS, aT, h, aU, i, aV, aW, al, am, R int32
	var f, e, aX, E, S, T, aY, an, aZ, a0, ao, a1, a2, ap, U, j int32
	var a3, a4, k, aq, ar, a5, a6, a7, a8, a9, ba, F, bb, bc, bd, be int32
	var V, as, v, G, bf, bg, bh, bi, bj, bk, bl, W, bm, bn, at, w int32
	var bo, au, bp, bq, X, br, bs, bt, Y, bu, Z, bv, bw, bx, av, aw int32
	var by, bz, bA, bB, bC, bD, H, bE, bF, bG, ax, bH, bI, bJ, x, bK int32
	var aa, bL, bM, ay, I, bN, ab, az, bO, bP, ac, aA, bQ, bR, ad, aB int32
	var bS, bT, aC, J, bU, ae, af, K, bV, bW, bX, y, z, A, B, bY int32
	var bZ, b0, ag, ah, ai, aj, b1, b2, L, b3, b4, b5, N, C, O, P int32
	var Q, b6, b7, b8, l, n, o, p, q, r, b9, ca, cb, cc, cd, ce int32
	var D, cf, cg, ch int32
	_ = bv
	g = 0
	aD = m.G1
	if aD == 2 {
		goto k
	}
	d = l0
	c = l1
	t = g
	u = g
	ak = g
l:
	aN = m.G1
	if aN == 2 {
		goto m
	}
	h = g
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	i = base.B2i32(d == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	R = t
	f = u
	e = i
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	T = R
t:
	aY = m.G1
	an = 0
	if base.B2i32(aY == an)|base.B2i32(h == an) != 0 {
		goto u
	}
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	ao = T
x:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto y
	}
	ap = d + 20
	if f&1 == 0 {
		goto z
	}
	j = ap
A:
	if c&255 != 14 {
		goto B
	}
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+94)))
	k = j
	aq = base.B2i32(a4 != 1)
D:
	if aq != 0 {
		goto E
	}
	ar = 1
F:
	if ar != 0 {
		goto G
	}
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	K = c
J:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	y = K
	z = k
	A = f
	B = e
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	ag = y
	ah = z
	ai = A
	aj = B
Q:
	b1 = m.G1
	if b1 == 0 {
		goto R
	}
	L = d
S:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	b5 = m.G1
	if b5 == 0 {
		goto V
	}
	N = L
	C = ag
	O = ah
	P = ai
	Q = aj
c:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d = aI
	c = aJ
	t = aK
	u = aM
	ak = aL
	goto l
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = r
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return 0
m:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto n
o:
	i = ak
	goto p
q:
	if i != 0 {
		y = c
		z = t
		A = u
		B = i
		goto b
	}
	if d&3 != 0 {
		y = c
		z = t
		A = u
		B = i
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&31 != 12 {
		y = c
		z = t
		A = u
		B = i
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = al & -2
	R = am
	f = al
	e = am
	goto r
s:
	E = R
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17924852 {
		ao = E
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if S != 0 {
		E = S
		goto Z
	}
	T = S
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924852)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		l = d
		n = c
		o = T
		p = f
		q = e
		r = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k = ao
	aq = e
	goto D
z:
	U = *(*int32)(unsafe.Add(a, uint32(ap)))
	if U == 0 {
		ag = c
		ah = U
		ai = f
		aj = e
		goto Q
	}
	j = U
	goto A
B:
	if c == 0 {
		N = d
		C = c
		O = j
		P = f
		Q = e
		goto c
	}
	if c&3 != 0 {
		N = d
		C = c
		O = j
		P = f
		Q = e
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 20 {
		N = d
		C = c
		O = j
		P = f
		Q = e
		goto c
	}
	goto C
E:
	ar = a1
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	goto H
aa:
	a6 = m.G1
	if a6 == 2 {
		goto ad
	}
	V = g
	as = g
	v = k
	G = c
ae:
	bf = m.G1
	if bf == 2 {
		goto af
	}
	W = g
ag:
	bm = m.G1
	if bm == 0 {
		goto ah
	}
	w = as
ai:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(W == au) != 0 {
		goto aj
	}
	X = V
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	Y = X
am:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(W == 1) != 0 {
		goto an
	}
e:
	bx = m.G1
	if bx == 0 {
		goto ao
	}
f:
	ax = 1
	bH = m.G1
	if bH == ax {
		l = d
		n = c
		o = k
		p = f
		q = e
		r = ax
		goto a
	}
	goto ab
ad:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	be = *(*int32)(unsafe.Add(a, uint32(F)+12))
	V = be
	as = bd
	v = bb
	G = bc
	goto ae
g:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aw
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = av
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	goto f
af:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	W = bl
	goto ag
ah:
	bn = m.G0
	at = bn - 16
	m.G0 = at
	w = at
	goto ai
aj:
	m.StepsLeft = b - 1
	bp = Fn1460(m, v, G)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		av = V
		aw = 0
		goto g
	}
	X = bp
	goto ak
al:
	if X != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)+80))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+84))
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	Y = bs
	goto am
an:
	Z = 1
	m.StepsLeft = b - 1
	bv = Fn8625(m, G, Y, Z, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == Z {
		av = Y
		aw = Z
		goto g
	}
	goto e
ao:
	m.G0 = w + 16
	goto f
ac:
	m.StepsLeft = b
	return d
I:
	x = 0
	bK = m.G0
	aa = bK - 16
	if c == x {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 != 20 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = bM
h:
	K = af
	goto J
d:
	if 44799 < uint32(c) {
		goto ap
	}
	ay = 8
aq:
	I = int32(uint32(c) >> (uint(ay) % 32))
	if I == 0 {
		ae = x
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(bN) <= uint32(I) {
		ae = x
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	az = ab + 20
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bO&1 == 0 {
		goto ar
	}
	ac = az
as:
	aA = int32(uint32(I) >> 9)
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bQ) <= uint32(aA) {
		J = x
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bR+aA<<2)))
	if ad == 0 {
		J = x
		goto j
	}
	aB = ad + 20
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if bS&1 != 0 {
		goto at
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bT
au:
	J = aC + I&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	if J == 0 {
		goto av
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ae = bU
i:
	af = ae
	goto h
ap:
	ay = 12
	goto aq
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	ac = bP
	goto as
at:
	aC = aB
	goto au
av:
	af = 0
	goto h
K:
	m.StepsLeft = b - 1
	Fn1506(m, k, K)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		l = d
		n = K
		o = k
		p = f
		q = e
		r = 2
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return d
N:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16828834)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = d
		n = y
		o = z
		p = A
		q = B
		r = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b2 = *(*int32)(unsafe.Add(a, _consts[19]))
	L = b2
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = L
		n = ag
		o = ah
		p = ai
		q = aj
		r = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn3996(m, C, 20)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		l = N
		n = C
		o = O
		p = P
		q = Q
		r = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a7, a8, a9, ba, bb, A, bc, bd, be, bf, c, as, q, r, bg int32
	var bh, bi, bj, bk, bl, bm, d, bn, o, bo, bp, at, au, s, W, e int32
	var bq, B, X, Y, br, av, bs, bt, k, bu, aw, bv, C, bw, bx, D int32
	var ax, E, F, by, bz, bA, bB, bC, bD, Z, bE, bF, bG, ay, az, t int32
	var bH, bI, bJ, bK, bL, bM, bN, aA, bO, aB, u, aa, bP, aC, ab, bQ int32
	var aD, bR, bS, aE, ac, bT, bU, bV, bW, bX, bY, bZ, ad, b0, b1, b2 int32
	var aF, aG, b3, l, b4, G, b5, b6, b7, b8, b9, H, ca, cb, cc, cd int32
	var ae, aH, aI, af, ce, cf, cg, ch, ci, cj, ck, ag, cl, aJ, cm, ah int32
	var I, cn, co, J, cp, aK, aL, cq, cr, v, cs, ct, cu, ai, aj, cv int32
	var cw, aM, cx, aN, cy, aO, aP, aQ, aR, cz, cA, cB, cC, cD, cE, K int32
	var cF, cG, cH, aS, cI, w, cJ, cK, cL, L, cM, cN, cO, p, x, y int32
	var z, cP, cQ, cR, ak, N, O, P, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var Q, c0, c1, c2, c3, c4, c5, c6, al, c7, aT, c8, c9, R, da, db int32
	var aU, dc, aV, dd, aW, aX, de, df, dg, dh, di, aY, dj, dk, dl, dm int32
	var dn, aZ, do, S, dp, dq, dr, am, an, ao, ap, ds, dt, du, dv, dw int32
	var dx, dy, dz, T, dA, dB, dC, dD, dE, dF, dG, aq, dH, a0, dI, dJ int32
	var U, dK, dL, a1, dM, a2, dN, a3, a4, dO, dP, dQ, dR, dS, a5, dT int32
	var dU, dV, dW, dX, a6, dY, ar, dZ, d0, d1, f, g, h, i, j, d2 int32
	var d3, d4, d5, d6, d7, V, d8, d9, ea int32
	n = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	c = l0
	as = n
	q = n
	r = n
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	d = n
n:
	bn = m.G1
	if bn != 0 {
		goto o
	}
	o = base.B2i32(c == 0)
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	s = o
	W = q
	e = r
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	Y = W
t:
	br = m.G1
	av = 0
	if base.B2i32(br == av)|base.B2i32(d == av) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	k = Y
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	E = c
	F = s
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = E
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	w = F
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	L = k
F:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	p = l
	x = w
	y = L
	z = e
b:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	ak = p
	N = x
	O = y
	P = z
M:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	S = ak
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	dr = m.G1
	if dr == 0 {
		goto R
	}
	am = S
	an = N
	ao = O
	ap = P
S:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
	ar = am
U:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 9) != 0 {
		goto V
	}
W:
	d1 = m.G1
	if d1 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	be = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = bc
	as = bf
	q = bd
	r = be
	goto l
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = j
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	m.StepsLeft = b
	return 0
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	d = bm
	goto n
o:
	o = as
	goto p
q:
	if o != 0 {
		p = c
		x = o
		y = q
		z = r
		goto b
	}
	if c&3 != 0 {
		p = c
		x = o
		y = q
		z = r
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		p = c
		x = o
		y = q
		z = r
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = at & -2
	s = au
	W = au
	e = at
	goto r
s:
	B = W
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17925240 {
		k = B
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if X != 0 {
		B = X
		goto Y
	}
	Y = X
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, s, 17925240)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = c
		g = s
		h = Y
		i = e
		j = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = c + 20
	if e&1 == 0 {
		goto Z
	}
	C = aw
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+52)))
	if bx&2 != 0 {
		ak = C
		N = s
		O = k
		P = e
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = base.B2i32(D == 0)
	if D == 0 {
		am = D
		an = ax
		ao = k
		ap = e
		goto S
	}
	E = D
	F = ax
	goto z
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = bv
	goto aa
A:
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	ay = n
	az = n
	t = E
ac:
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	aA = 0
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	u = ay
	aa = az
ag:
	bP = m.G1
	if bP == 0 {
		goto ah
	}
	ab = aa
ai:
	bQ = m.G1
	aD = 0
	if base.B2i32(bQ == aD)|base.B2i32(aA == aD) != 0 {
		goto aj
	}
	aE = u
ak:
	ac = aE
c:
	bT = m.G1
	if bT == 0 {
		aF = ac
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = 1
	b3 = m.G1
	if b3 == aG {
		f = E
		g = F
		h = k
		i = e
		j = aG
		goto a
	}
	l = aF
	goto B
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ay = bG
	az = bF
	t = bE
	goto ac
al:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = u
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aF = 0
	goto d
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aA = bN
	goto ae
af:
	aB = 0
	u = aB
	aa = base.B2i32(t == aB)
	goto ag
ah:
	if aa != 0 {
		ac = u
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if aC == 0 {
		ac = u
		goto c
	}
	ab = aC
	goto ai
aj:
	m.StepsLeft = b - 1
	bR = Fn1832(m, t, ab)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto al
	}
	aE = bR
	goto ak
C:
	G = 0
	b5 = m.G1
	if b5 == 2 {
		goto am
	}
	ae = l
	aH = G
	aI = G
	af = G
an:
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	ag = G
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	ah = aH
	I = aI
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	J = ae
at:
	cp = m.G1
	aK = 0
	if base.B2i32(cp == aK)|base.B2i32(ag == aK) != 0 {
		goto au
	}
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
	v = J
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	ai = I
	aj = af
az:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(ag == 1) != 0 {
		goto aA
	}
	aN = v
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		f = l
		g = F
		h = k
		i = e
		j = 2
		goto a
	}
	w = aS
	goto D
am:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ae = ca
	aH = cd
	aI = cb
	af = cc
	goto an
f:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aR
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	aS = 0
	goto e
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ag = ck
	goto ap
aq:
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	cm = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	ah = aJ
	I = base.B2i32(cm == 1)
	goto ar
as:
	if I != 0 {
		v = ae
		goto ax
	}
	co = *(*int32)(unsafe.Add(a, _consts[19]))
	J = co
	goto at
au:
	aL = 0
	m.StepsLeft = b - 1
	Fn3993(m, J, 16845613, aL)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aO = J
		aP = I
		aQ = af
		aR = aL
		goto f
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	cu = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	ai = ct
	aj = cu
	goto az
aA:
	m.StepsLeft = b - 1
	cw = Fn7527(m, ai, v, aj, ah)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cx = m.G1
	if cx == aM {
		aO = v
		aP = ai
		aQ = aj
		aR = aM
		goto f
	}
	aN = cw
	goto aB
aC:
	aS = aN
	goto e
E:
	m.StepsLeft = b - 1
	cK = Fn6077(m, w)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		f = l
		g = w
		h = k
		i = e
		j = 3
		goto a
	}
	L = cK
	goto F
G:
	m.StepsLeft = b - 1
	Fn1671(m, l)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = l
		g = w
		h = L
		i = e
		j = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return L
J:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16793025)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		f = p
		g = x
		h = y
		i = z
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cT = m.G1
	if cT == 2 {
		goto aD
	}
	Q = 16839278
aE:
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	al = 0
aG:
	c7 = m.G1
	aT = 0
	if base.B2i32(c7 == aT)|base.B2i32(al == aT) != 0 {
		goto aH
	}
	R = Q
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(al == 1) != 0 {
		goto aJ
	}
	aV = R
aK:
	dd = m.G1
	if dd == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		f = ak
		g = N
		h = O
		i = P
		j = 6
		goto a
	}
	S = aZ
	goto O
aD:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	Q = cZ
	goto aE
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aX
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aY
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aW
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + aY
	aZ = 0
	goto g
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	al = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c8 = Fn7547(m, Q)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aW = Q
		aX = 0
		goto h
	}
	R = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	db = Fn8435(m, R)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dc = m.G1
	if dc == aU {
		aW = R
		aX = aU
		goto h
	}
	aV = db
	goto aK
aL:
	aZ = aV
	goto g
P:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = S
		g = N
		h = O
		i = P
		j = 7
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	T = 16839278
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	aq = 0
aP:
	dH = m.G1
	a0 = 0
	if base.B2i32(dH == a0)|base.B2i32(aq == a0) != 0 {
		goto aQ
	}
	U = T
aR:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(aq == 1) != 0 {
		goto aS
	}
	a2 = U
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		f = am
		g = an
		h = ao
		i = ap
		j = 8
		goto a
	}
	ar = a6
	goto U
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	T = dz
	goto aN
j:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a4
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + a5
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a3
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + a5
	a6 = 0
	goto i
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aq = dG
	goto aP
aQ:
	m.StepsLeft = b - 1
	dI = Fn7547(m, T)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a3 = T
		a4 = 0
		goto j
	}
	U = dI
	goto aR
aS:
	m.StepsLeft = b - 1
	dL = Fn8435(m, U)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dM = m.G1
	if dM == a1 {
		a3 = U
		a4 = a1
		goto j
	}
	a2 = dL
	goto aT
aU:
	a6 = a2
	goto i
V:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = ar
		g = an
		h = ao
		i = ap
		j = 9
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1665(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, b, d, H int32
	var P, I, J, aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, v, aK, Q int32
	var R, S, T, g, i, aL, U, w, e, aM, x, aN, aO, aP, V, aQ int32
	var W, X, Y, y, aR, Z, aS, aT, K, aU, aV, z, aW, aX, A, aY int32
	var aZ, aa, a0, L, a1, a2, a3, a4, a5, ab, ac, ad, a6, a7, B, a8 int32
	var a9, j, ba, ae, C, af, ag, ah, ai, aj, D, t, u, E, bb, bc int32
	var bd, be, bf, bg, bh, bi, ak, al, bj, bk, bl, bm, bn, F, bo, bp int32
	var G, bq, br, bs, N, bt, bu, bv, bw, bx, am, an, ao, ap, by, bz int32
	var O, bA, bB, k, l, n, o, p, q, bC, bD, bE, bF, bG, bH, r int32
	var bI, bJ, bK int32
	_, _, _, _ = a2, a4, bu, bw
	s = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	b = l0
	d = l1
	H = s
	P = s
	I = s
	J = s
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	f = s
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	v = P
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	Q = I
	R = J
n:
	S = H
	T = v
	g = Q
	i = R
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = m.G1
	if aL == 0 {
		goto p
	}
	w = S
	e = T
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	x = w
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	y = x
u:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(f == Z) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		j = y
		goto b
	}
	K = y
c:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	z = K
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	A = z
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	L = A
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	ac = L
E:
	ad = ac
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	B = ad
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	j = B
b:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	ah = e
	ai = g
	aj = i
L:
	D = j
	t = ah
	u = ai
	E = aj
M:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bd) <= uint32(d) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(be) <= uint32(d) {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(d) < uint32(bg) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	m.StepsLeft = c
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = av
	d = aA
	H = aw
	P = ax
	I = ay
	J = az
	goto h
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 24
	m.StepsLeft = c
	return
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = aH
	goto j
e:
	m.StepsLeft = c
	return
k:
	if d == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	v = base.B2i32(aJ <= 0)
	goto l
m:
	if v != 0 {
		D = H
		t = v
		u = I
		E = J
		goto M
	}
	Q = d + 4
	R = 0
	goto n
p:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	w = base.B2i32(U == 0)
	e = U
	goto q
r:
	if w != 0 {
		j = w
		goto b
	}
	x = base.B2i32(b == 0)
	goto s
t:
	if x != 0 {
		K = x
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aO) <= uint32(e) {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aP) <= uint32(e) {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aQ)) {
		W = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = W
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		j = W
		goto b
	}
P:
	X = *(*int32)(unsafe.Add(a, uint32(b)+552))
	Y = base.B2i32(X == 0)
	if X == 0 {
		K = Y
		goto c
	}
	y = Y
	goto u
Q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	j = V
	goto b
v:
	m.StepsLeft = c - 1
	Fn1663(m, b, e)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		k = b
		l = y
		n = e
		o = g
		p = i
		q = 0
		goto a
	}
	goto w
x:
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	z = base.B2i32(aV == 0)
	goto y
z:
	if z != 0 {
		ad = z
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	A = aX
	goto A
B:
	m.StepsLeft = c - 1
	aZ = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aa = 1
	a0 = m.G1
	if a0 == aa {
		k = b
		l = A
		n = e
		o = g
		p = i
		q = aa
		goto a
	}
	L = aZ
	goto C
D:
	a2 = 18699368
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = a3 - L
	a4 = 18699404
	a5 = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ab
	ac = ab
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = a7
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		k = b
		l = B
		n = e
		o = g
		p = i
		q = 2
		goto a
	}
	goto J
K:
	ae = g + 4
	C = i + 1
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = base.B2i32(C < af)
	if C < af {
		S = j
		T = ag
		g = ae
		i = C
		goto o
	}
	ah = ag
	ai = ae
	aj = C
	goto L
N:
	ak = t
R:
	if ak != 0 {
		goto S
	}
	al = 1
T:
	if al != 0 {
		goto U
	}
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	F = b
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
	G = F
Z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	N = u
ab:
	bt = m.G1
	if bt == 0 {
		goto ac
	}
	an = G
ad:
	ao = an
	ap = N
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	O = ao
ag:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
f:
	goto e
d:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ak = base.B2i32(bi == 0)
	goto R
O:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
S:
	al = bb
	goto T
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 3) != 0 {
		goto ai
	}
aj:
	bl = m.G1
	if bl == 0 {
		goto ak
	}
	goto V
ai:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		k = b
		l = D
		n = t
		o = u
		p = E
		q = 3
		goto a
	}
	goto aj
ak:
	m.StepsLeft = c
	return
W:
	bn = *(*int32)(unsafe.Add(a, _consts[24]))
	F = base.B2i32(bn == 0)
	goto X
Y:
	if F != 0 {
		ao = F
		ap = u
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, _consts[25]))
	G = bp
	goto Z
aa:
	m.StepsLeft = c - 1
	br = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = G
		l = D
		n = t
		o = u
		p = E
		q = 4
		goto a
	}
	N = br
	goto ab
ac:
	bu = 18699368
	bv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bv - N
	bw = 18699404
	bx = *(*int32)(unsafe.Add(a, _consts[27]))
	am = bx - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = am
	an = am
	goto ad
af:
	bz = *(*int32)(unsafe.Add(a, _consts[28]))
	O = bz
	goto ag
ah:
	m.StepsLeft = c - 1
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = O
		l = D
		n = t
		o = ap
		p = E
		q = 5
		goto a
	}
	goto f
	goto f
}
func Fn1825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ag, ah, ai, aj, ak, p, al, am, an, ao, ap, q, H, P, x int32
	var I, aq, ar, as, at, au, av, aw, e, ax, ay, Q, c, az, J, R int32
	var S, r, s, y, aA, T, U, aB, aC, aD, V, aE, aF, l, K, d int32
	var aG, aH, z, aI, n, o, aJ, aK, aL, aM, aN, aO, aP, A, aQ, aR int32
	var aS, B, aT, aU, aV, f, C, W, aW, aX, D, aY, X, E, aZ, a0 int32
	var a1, t, a2, a3, F, Y, L, a4, a5, a6, a7, N, u, a8, Z, aa int32
	var O, a9, ba, bb, bc, ab, ac, ad, bd, ae, be, af, G, bf, g, h int32
	var i, j, k, bg, bh, bi, bj, bk, bl, v, bm, bn, bo int32
	var bp int64
	w = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = l0
	H = l1
	P = w
	x = w
	I = w
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = w
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	c = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = q
	s = H
	y = I
k:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(e == T) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
q:
	aF = m.G1
	if aF == 0 {
		G = s
		goto c
	}
	l = r
	K = s
	d = y
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	z = x
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	n = K
	o = z
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
z:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	A = l
D:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	B = A
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		G = n
		goto c
	}
	f = B
	C = n
	W = o
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	D = W
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	E = C
O:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	a1 = m.G1
	if a1 == 0 {
		G = E
		goto c
	}
	t = E
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	N = t
	u = D
T:
	a8 = m.G1
	if a8|N == 0 {
		goto U
	}
	O = N
V:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
X:
	bb = m.G1
	if bb == 0 {
		goto Y
	}
	ab = d
Z:
	ac = O
	ad = ab
aa:
	bd = m.G1
	if bd == 0 {
		goto ab
	}
	af = ac
ac:
	G = af
c:
	bf = m.G1
	if bf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = al
	H = am
	P = an
	x = ao
	I = ap
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto g
h:
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	c = Q
	goto i
j:
	if q != 0 {
		goto ae
	}
	R = I
	S = 16792154
af:
	r = S
	s = 21
	y = R
	goto k
ae:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != 0 {
		l = q
		K = H
		d = J
		goto r
	}
	R = J
	S = 16792109
	goto af
l:
	U = 0
	m.StepsLeft = b - 1
	Fn1658(m, 21, r, U)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		g = r
		h = s
		i = x
		j = y
		k = U
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96601
	*(*int32)(unsafe.Add(a, uint32(c))) = 16871545
	goto o
p:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aE = m.G1
	if aE == V {
		g = r
		h = s
		i = x
		j = y
		k = V
		goto a
	}
	goto q
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+151)))
	z = base.B2i32(aH == 1)
	goto t
u:
	if z != 0 {
		f = l
		C = K
		W = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96605
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16871545
	n = 21
	o = c + 48
	goto v
w:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, o)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		g = l
		h = n
		i = o
		j = d
		k = 2
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 21
	goto z
A:
	m.StepsLeft = b - 1
	Fn1732(m, d, 21)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = l
		h = n
		i = o
		j = d
		k = 3
		goto a
	}
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	A = c + 32
	goto D
E:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913133, A)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		g = A
		h = n
		i = o
		j = d
		k = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96609
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16871545
	B = c + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, B)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		g = B
		h = n
		i = o
		j = d
		k = 5
		goto a
	}
	goto J
L:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	D = base.B2i32(uint32(C) < uint32(aX))
	goto M
N:
	if D != 0 {
		t = C
		goto R
	}
	X = 25
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	E = X
	goto O
P:
	m.StepsLeft = b - 1
	Fn1732(m, d, 25)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = f
		h = E
		i = D
		j = d
		k = 6
		goto a
	}
	goto Q
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	F = a3 + t*40
	Y = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if Y == 0 {
		goto b
	}
	if 30 < uint32(t) {
		goto ag
	}
	L = int32(1) << (uint(t) % 32)
ah:
	if Y&L == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if a4&L != 0 {
		goto ai
	}
aj:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(a6)
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	N = a7 & 144
	u = F
	goto T
ag:
	L = -2147483648
	goto ah
ai:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if a5&4 == 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(F)))
	if 1 < uint64(bp) {
		goto b
	}
	goto aj
U:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+24))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		ac = aa
		ad = d
		goto aa
	}
	O = aa
	goto V
W:
	m.StepsLeft = b - 1
	Fn1789(m, u)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = f
		h = O
		i = u
		j = d
		k = 7
		goto a
	}
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = bc
	goto Z
ab:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ae
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(be)
	af = ae
	goto ac
ad:
	m.G0 = c - -64
	m.StepsLeft = b
	return G
}
func Fn1953(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = base.B2i32(w <= 0)
	if w <= 0 {
		i = aJ
		j = t
		d = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[29])) = q
	aM = *(*int32)(unsafe.Add(a, uint32(f+q<<2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if q != 0 {
		i = g
		j = q
		d = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[24]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aU = 18699368
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ab - N
	aV = 18699404
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ac
	ad = ac
	ae = ab
	goto r
t:
	aY = *(*int32)(unsafe.Add(a, _consts[28]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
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
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	k = Q
	D = base.B2i32(a6 == 0)
	goto E
F:
	if D != 0 {
		am = D
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	bd = 18699368
	be = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = be - R
	bf = 18699404
	bg = *(*int32)(unsafe.Add(a, _consts[27]))
	ak = bg - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ak
	al = ak
	goto K
M:
	bi = *(*int32)(unsafe.Add(a, _consts[28]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[24]))
	H = base.B2i32(bm == 0)
	goto R
S:
	if H != 0 {
		ap = H
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, _consts[25]))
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
	bt = 18699368
	bu = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bu - T
	bv = 18699404
	bw = *(*int32)(unsafe.Add(a, _consts[27]))
	an = bw - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = an
	ao = an
	goto X
Z:
	by = *(*int32)(unsafe.Add(a, _consts[28]))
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
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, b, f, q, S, ak, T, U, al, V, W, a2, a3, a4, a5, a6 int32
	var a7, a8, w, a9, ba, am, bb, x, g, bc, y, j, an, z, ao, X int32
	var ap, bd, be, bf, aq, bg, bh, Y, ar, Z, bi, bj, A, as, bk, B int32
	var C, l, n, o, bl, at, bm, bn, r, bo, au, bp, av, bq, D, aw int32
	var ax, E, F, G, H, I, br, ay, az, aA, bs, J, K, L, s, t int32
	var bt, bu, aB, bv, N, bw, aa, h, bx, by, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, O, p, k, u, P, Q, bz, ab, bA, v, bB, R int32
	var bC, bD, ac, bE, bF, bG, aM, ad, ae, af, ag, ah, ai, aj, bH, bI int32
	var bJ, bK, bL, bM, e, bN, bO, bP int32
	i = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	b = l0
	f = l1
	q = l2
	S = l3
	ak = i
	T = i
	U = i
	al = i
	V = i
	W = i
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	w = i
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	x = ak
	g = al
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	B = x
	C = T
	l = U
	n = V
	o = W
o:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(w == at) != 0 {
		goto p
	}
	r = B
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	aw = C
	ax = l
s:
	E = r
	F = aw
	G = ax
	H = n
	I = o
b:
	br = m.G1
	if br == 0 {
		goto t
	}
	J = E
	K = F
	L = G
	s = H
	t = I
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
	N = J
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	aI = b
	aJ = N
	aK = K
	aL = L
y:
	O = aI
	p = aJ
	k = aK
	u = aL
	P = s
	Q = t
c:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	ab = O
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	ac = u
C:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
a:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 40
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aS
	f = a1
	q = aT
	S = aU
	ak = aV
	T = aW
	U = aX
	al = aY
	V = aZ
	W = a0
	goto i
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aj
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 40
	m.StepsLeft = c
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	w = a8
	goto k
l:
	ba = m.G0
	am = ba - 16
	m.G0 = am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	x = base.B2i32(bb == 0)
	g = am
	goto m
n:
	if x != 0 {
		E = x
		F = T
		G = U
		H = V
		I = W
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	j = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = 0
	z = j + 1
	ao = base.B2i32(uint32(z) < 2)
	if ao == an {
		goto F
	}
	ar = an
	Z = ao
G:
	if z == ar {
		j = z
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bj = base.I32_div_u_s(y, bi)
	if j == bj {
		j = z
		goto e
	}
	A = j + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bk = base.B2i32(uint32(as) < uint32(A))
	if uint32(as) < uint32(A) {
		E = bk
		F = j
		G = A
		H = Z
		I = y
		goto b
	}
	B = g + 7
	C = g + 8
	l = A
	n = Z
	o = y
	goto o
F:
	X = 1
	ap = j - X
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = base.I32_div_u_s(bd, int32(5))
	bf = base.I32_rem_u_s(ap, be+X)
	aq = ap - bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = base.I32_div_u_s(y, bg)
	if aq+X == bh {
		goto H
	}
	Y = 2
I:
	ar = aq + Y
	Z = Y
	goto G
H:
	Y = 3
	goto I
p:
	m.StepsLeft = c - 1
	bm = Fn2006(m, b, l, B, C)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ad = b
		ae = B
		af = C
		ag = l
		ah = n
		ai = o
		aj = 0
		goto d
	}
	r = bm
	goto q
r:
	if r != 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	bp = base.B2i32(au != 4)
	if au != 4 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = base.B2i32(av != f)
	if av != f {
		E = bq
		F = bp
		G = l
		H = n
		I = o
		goto b
	}
	O = b
	p = 101
	k = 0
	u = l
	P = n
	Q = o
	goto c
f:
	D = 0
	if r != 0 {
		O = b
		p = r
		k = D
		u = D
		P = n
		Q = o
		goto c
	}
	aw = D
	ax = D
	goto s
t:
	ay = 0
	if q != 0 {
		goto J
	}
	az = 2
K:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)+220))
	J = aA
	K = g + 12
	L = ay
	s = bs
	t = az
	goto u
J:
	az = ay
	goto K
v:
	m.StepsLeft = c - 1
	bu = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, f, K, t)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bv = m.G1
	if bv == aB {
		ad = b
		ae = J
		af = K
		ag = L
		ah = s
		ai = t
		aj = aB
		goto d
	}
	N = bu
	goto w
x:
	if N == 0 {
		goto L
	}
	O = b
	p = N
	k = 0
	u = L
	P = s
	Q = t
	goto c
g:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 16711935
	aH = base.I32_rotr(aF&aG, int32(8))
	aI = aH
	aJ = 0
	aK = h
	aL = aH | base.I32_rotr(aF, int32(24))&aG
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aC
	if f == 1 {
		goto N
	}
	aD = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(aD)
	aE = aC
	goto g
L:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bx != f {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+56))
	aE = by
	goto g
N:
	aD = 100
	goto O
z:
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	ab = base.B2i32(q == 0)
	goto A
B:
	if ab == 0 {
		goto P
	}
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+72))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if bB&32 != 0 {
		goto Q
	}
	ac = v
	goto C
P:
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	goto a
Q:
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(R)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(R)+128))
	*(*int32)(unsafe.Add(a, uint32(R)+128)) = bD - 1
	goto a
D:
	m.StepsLeft = c - 1
	Fn1719(m, ac)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ad = ab
		ae = p
		af = k
		ag = ac
		ah = P
		ai = Q
		aj = 2
		goto d
	}
	goto a
E:
	m.G0 = g + 16
	if p != 101 {
		goto R
	}
	aM = 0
S:
	m.StepsLeft = c
	return aM
R:
	aM = p
	goto S
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, b int32
	var f, n, ac, ad, I, ae, J, a3, a4, a5, a6, a7, a8, a9, r, ba int32
	var bb, af, ag, s, K, k, bc, ah, t, L, bd, ai, be, bf, bg, u int32
	var v, w, x, bh, aj, bi, bj, y, bk, bl, ak, al, N, am, an, bm int32
	var O, ao, ap, bn, aq, z, h, o, A, bo, bp, bq, B, br, bs, ar int32
	var bt, C, bu, P, bv, bw, as, at, au, D, av, aw, bx, ax, ay, l int32
	var az, by, aA, aB, E, i, bz, bA, bB, F, bC, bD, bE, Q, aC, aD int32
	var aE, bF, bG, R, bH, aF, G, bI, S, T, U, V, W, bJ, bK, bL int32
	var bM, bN, bO, e, bP, bQ, bR int32
	var X, bS, bT, aG, aH, bU, g, aI, aJ, p, Y, bV, aK, aL, bW, aM int64
	var H, aN, q, Z, aO, aP, bX, aa, ab int64
	j = 0
	X = 0
	aQ = m.G1
	if aQ == 2 {
		goto d
	}
	b = l0
	f = l1
	n = l2
	ac = j
	ad = j
	I = j
	ae = j
	J = j
	aG = X
	aH = X
e:
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	r = j
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	s = ac
	K = ad
	k = ae
	g = aG
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	t = s
	L = K
	p = aH
	Y = X
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	u = t
	v = L
	w = I
	x = J
m:
	bh = m.G1
	aj = 0
	if base.B2i32(bh == aj)|base.B2i32(r == aj) != 0 {
		goto n
	}
	y = u
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	ak = v
q:
	al = y
	N = ak
	am = w
	an = x
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	z = al
	h = N
	o = am
	A = an
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	B = z
	q = g
	Z = p
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	C = B
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
z:
	P = C
	aO = q
	aP = Z
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	D = P
	av = h
	aw = o
C:
	bx = m.G1
	if D != 0 {
		goto D
	}
	ax = 1
E:
	if ax != 0 {
		goto F
	}
	aE = D
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
I:
	R = aE
c:
	bH = m.G1
	if bH != 0 {
		goto J
	}
	aF = 0
K:
	G = aF
a:
	bI = m.G1
	if bI == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 48
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bT = *(*int64)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aV
	f = a2
	n = aW
	ac = aX
	ad = aY
	I = aZ
	ae = a0
	J = a1
	aG = bS
	aH = bT
	goto e
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = W
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = V
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 48
	m.StepsLeft = c
	return 0
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto g
h:
	bb = m.G0
	af = bb - 16
	m.G0 = af
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = base.B2i32(ag == 0)
	K = ag
	k = af
	g = bU
	goto i
j:
	if s != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
		aI = base.I64_extend_i32_s(ah)
		aJ = base.I64_rem_s(g, aI)
		t = base.B2i32(aJ != 0)
		L = ah
		p = aJ
		Y = aI
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(f) + g
	*(*int32)(unsafe.Add(a, uint32(n))) = K + base.I32_wrap_i64(g)
	R = s
	goto c
l:
	if t != 0 {
		al = t
		N = L
		am = I
		an = J
		goto r
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aK = bV - g
	if aK < Y {
		goto M
	}
	aL = Y
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = bg
	v = ai
	w = base.I32_wrap_i64(aL)
	x = bf
	goto m
M:
	aL = aK
	goto N
n:
	m.StepsLeft = c - 1
	bi = m.T0[x].(func(*base.Module, int32, int32, int32, int64) int32)(m, v, u, w, g)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		S = u
		T = v
		U = w
		V = x
		aa = g
		ab = p
		W = 0
		goto b
	}
	y = bi
	goto o
p:
	if y != 0 {
		G = y
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = bl
	goto q
s:
	O = base.I32_wrap_i64(p)
	ao = N - O
	ap = base.B2i32(ao < f)
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
		z = aq
		h = ao
		o = O
		A = base.B2i32(aq < f)
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + bn
	bW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW + base.I64_extend_i32_s(f)
	R = ap
	goto c
u:
	if A == 0 {
		goto O
	}
	if z < 64 {
		goto P
	}
	aM = base.I64_extend_i32_s(z) << 1
Q:
	H = aM
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = H << 1
	if H < base.I64_extend_i32_s(f) {
		H = aN
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = bq
	q = H
	Z = aN
	goto v
O:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = bp
	aO = g
	aP = p
	goto A
P:
	aM = 128
	goto Q
w:
	m.StepsLeft = c - 1
	bs = Fn1672(m, B, q)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bt = m.G1
	if bt == ar {
		S = B
		T = h
		U = o
		V = A
		aa = q
		ab = Z
		W = ar
		goto b
	}
	C = bs
	goto x
y:
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
		*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(q)
		goto z
	}
	G = 7
	goto a
B:
	if h != 0 {
		goto S
	}
	at = o
T:
	bX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX + base.I64_extend_i32_s(h)
	au = f - h
	D = base.B2i32(au <= 0)
	av = au
	aw = at
	goto C
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = bw + o
	base.MemoryCopy(m, P, as, h)
	at = as
	goto T
D:
	ax = bx
	goto E
F:
	ay = D
	l = av
	az = aw
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = m.G1
	if by == 0 {
		goto V
	}
	E = ay
	i = az
W:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	F = E
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	aD = F
aa:
	aE = aD
	goto G
V:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l < aA {
		goto ab
	}
	aB = aA
ac:
	E = k + 12
	i = aB
	goto W
ab:
	aB = l
	goto ac
X:
	m.StepsLeft = c - 1
	bA = Fn2140(m, b, i, E)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		S = E
		T = l
		U = i
		V = A
		aa = aO
		ab = aP
		W = 2
		goto b
	}
	F = bA
	goto Y
Z:
	if F != 0 {
		G = F
		goto a
	}
	if i != 0 {
		goto ad
	}
ae:
	Q = l - i
	aC = base.B2i32(0 < Q)
	if 0 < Q {
		ay = aC
		l = Q
		az = i
		goto U
	}
	aD = aC
	goto aa
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	base.MemoryCopy(m, bD+(f-l), bE, i)
	goto ae
H:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	goto I
J:
	aF = R
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = c
	return G
}
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, a2, a3, a4, a5, a6, o, a7, a8, a9, ba, bb, bc, bd, d, ae int32
	var t, u, as, at, au, be, bf, bg, bh, bi, bj, bk, j, bl, bm, v int32
	var bn, bo, bp, i, J, b, K, bq, av, af, br, bs, bt, bu, bv, w int32
	var bw, bx, by, bz, bA, L, x, ag, N, aw, bB, bC, bD, bE, bF, bG int32
	var bH, ax, bI, bJ, ay, e, az, bK, aA, ah, bL, aB, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, y, bX, bY, bZ, aC, b0, p, b1, b2 int32
	var b3, O, b4, P, b5, aD, b6, aE, b7, Q, b8, ai, b9, ca, cb, cc int32
	var cd, z, ce, cf, cg, ch, ci, R, A, aj, S, aF, cj, ck, cl, cm int32
	var cn, co, cp, aG, cq, cr, aH, f, aI, cs, aJ, ak, ct, aK, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, B, cF, cG, cH, aL, cI, q int32
	var cJ, cK, cL, T, cM, U, cN, cO, aM, cP, V, cQ, al, cR, cS, cT int32
	var cU, cV, C, cW, cX, cY, cZ, c0, W, D, am, X, aN, c1, c2, c3 int32
	var c4, c5, c6, c7, aO, c8, c9, aP, g, aQ, da, aR, an, db, aS, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, E, dn, do, dp, aT, dq int32
	var r, dr, ds, dt, Y, du, Z, dv, dw, aU, dx, aa, dy, ao, dz, dA int32
	var dB, dC, dD, F, dE, dF, dG, dH, dI, ab, G, ap, ac, aV, dJ, dK int32
	var dL, dM, dN, dO, dP, aW, dQ, dR, aX, h, aY, dS, aZ, aq, dT, a0 int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, H, d5, d6, d7, a1 int32
	var d8, ad, d9, ea, eb, ar, ec, ed, ee, ef, k, l, n, eg, eh, ei int32
	var ej, ek, el, s, em, en, eo int32
	I = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	d = l0
	ae = l1
	t = l2
	u = l3
	as = I
	at = I
	au = I
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	j = I
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	i = ae
	J = as
	b = at
	K = au
p:
	bq = m.G1
	av = 0
	if base.B2i32(bq == av)|base.B2i32(j == av) != 0 {
		goto q
	}
	p = K
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	O = J
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	P = O
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	aE = P
y:
	b7 = m.G1
	if b7 == 0 {
		goto z
	}
	Q = aE
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	q = p
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	T = Q
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	U = T
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	aM = U
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	V = aM
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	r = q
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	Y = V
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	Z = Y
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	aU = Z
U:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aa = aU
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	ad = r
Y:
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	ar = aa
aa:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
b:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
af:
	m.StepsLeft = c
	return
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+24))
	d = a7
	ae = a8
	t = a9
	u = ba
	as = bb
	at = bc
	au = bd
	goto l
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = n
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 28
	m.StepsLeft = c
	return
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto n
o:
	bm = m.G0
	v = bm - 160
	m.G0 = v
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ae<<4)))
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = 1
	i = bp
	J = v + 112
	b = v
	K = v + 128
	goto p
q:
	af = 0
	br = m.G1
	if br == 2 {
		goto ag
	}
	L = 24
	x = K
	ag = 16904229
	N = J
	aw = af
ah:
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	ax = af
aj:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	e = aw
	az = af
al:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	ah = L
an:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ax == aB) != 0 {
		goto ao
	}
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
c:
	bQ = m.G1
	if bQ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b0 = m.G1
	if b0 == 1 {
		k = J
		l = K
		n = 0
		goto a
	}
	p = aC
	goto r
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	L = bw
	x = bx
	ag = by
	N = bz
	aw = bA
	goto ah
as:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	aC = 0
	goto d
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ax = bH
	goto aj
ak:
	bJ = m.G0
	ay = bJ - 32
	m.G0 = ay
	e = ay
	az = base.B2i32(L <= 0)
	goto al
am:
	if az != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ah = e + 8
	goto an
ao:
	m.StepsLeft = c - 1
	Fn1673(m, ah, ag, N)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto as
	}
	goto ap
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bO))) = uint8(bP)
	goto c
ar:
	m.G0 = e + 32
	aC = x
	goto d
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	b3 = Fn1852(m, b2, p, i)
	a = m.M
	c = m.StepsLeft
	O = base.B2i32(b3 == 0)
	goto t
u:
	if O != 0 {
		aE = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	P = b + 96
	goto v
w:
	m.StepsLeft = c - 1
	Fn2308(m, d, 16922110, P)
	a = m.M
	c = m.StepsLeft
	aD = 1
	b6 = m.G1
	if b6 == aD {
		k = P
		l = p
		n = aD
		goto a
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Q = b + 80
	goto A
B:
	ai = 0
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	R = 24
	A = p
	aj = 16904229
	S = Q
	aF = ai
au:
	cj = m.G1
	if cj == 2 {
		goto av
	}
	aG = ai
aw:
	cq = m.G1
	if cq == 0 {
		goto ax
	}
	f = aF
	aI = ai
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	ak = R
aA:
	ct = m.G1
	aK = 0
	if base.B2i32(ct == aK)|base.B2i32(aG == aK) != 0 {
		goto aB
	}
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
e:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		k = Q
		l = p
		n = 2
		goto a
	}
	q = aL
	goto C
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+16))
	R = ce
	A = cf
	aj = cg
	S = ch
	aF = ci
	goto au
aF:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aL = 0
	goto f
av:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = cp
	goto aw
ax:
	cr = m.G0
	aH = cr - 32
	m.G0 = aH
	f = aH
	aI = base.B2i32(R <= 0)
	goto ay
az:
	if aI != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	ak = f + 8
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn1673(m, ak, aj, S)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aF
	}
	goto aC
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(A+cw))) = uint8(cx)
	goto e
aE:
	m.G0 = f + 32
	aL = A
	goto f
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	cL = Fn1852(m, cK, q, i)
	a = m.M
	c = m.StepsLeft
	T = base.B2i32(cL == 0)
	goto E
F:
	if T != 0 {
		aM = T
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	U = b - -64
	goto G
H:
	m.StepsLeft = c - 1
	Fn2308(m, d, 16922110, U)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = U
		l = q
		n = 3
		goto a
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	V = b + 48
	goto L
M:
	al = 0
	cR = m.G1
	if cR == 2 {
		goto aG
	}
	W = 24
	D = q
	am = 16904229
	X = V
	aN = al
aH:
	c1 = m.G1
	if c1 == 2 {
		goto aI
	}
	aO = al
aJ:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	g = aN
	aQ = al
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	an = W
aN:
	db = m.G1
	aS = 0
	if base.B2i32(db == aS)|base.B2i32(aO == aS) != 0 {
		goto aO
	}
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
g:
	dg = m.G1
	if dg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		k = V
		l = q
		n = 4
		goto a
	}
	r = aT
	goto N
aG:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	W = cW
	D = cX
	am = cY
	X = cZ
	aN = c0
	goto aH
aS:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	aT = 0
	goto h
aI:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aO = c7
	goto aJ
aK:
	c9 = m.G0
	aP = c9 - 32
	m.G0 = aP
	g = aP
	aQ = base.B2i32(W <= 0)
	goto aL
aM:
	if aQ != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	an = g + 8
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn1673(m, an, am, X)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aS
	}
	goto aP
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(D+de))) = uint8(df)
	goto g
aR:
	m.G0 = g + 32
	aT = D
	goto h
O:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	dt = Fn1852(m, ds, r, i)
	a = m.M
	c = m.StepsLeft
	Y = base.B2i32(dt == 0)
	goto P
Q:
	if Y != 0 {
		aU = Y
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Z = b + 32
	goto R
S:
	m.StepsLeft = c - 1
	Fn2308(m, d, 16922110, Z)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Z
		l = r
		n = 5
		goto a
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	aa = b + 16
	goto W
X:
	ao = 0
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	ab = 24
	G = r
	ap = 16904229
	ac = aa
	aV = ao
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	aW = ao
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	h = aV
	aY = ao
aY:
	dS = m.G1
	if dS == 0 {
		goto aZ
	}
	aq = ab
a0:
	dT = m.G1
	a0 = 0
	if base.B2i32(dT == a0)|base.B2i32(aW == a0) != 0 {
		goto a1
	}
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
i:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		k = aa
		l = r
		n = 6
		goto a
	}
	ad = a1
	goto Y
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	dF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ab = dE
	G = dF
	ap = dG
	ac = dH
	aV = dI
	goto aU
a5:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	a1 = 0
	goto j
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aW = dP
	goto aW
aX:
	dR = m.G0
	aX = dR - 32
	m.G0 = aX
	h = aX
	aY = base.B2i32(ab <= 0)
	goto aY
aZ:
	if aY != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	aq = h + 8
	goto a0
a1:
	m.StepsLeft = c - 1
	Fn1673(m, aq, ap, ac)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto a5
	}
	goto a2
a3:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(G+dW))) = uint8(dX)
	goto i
a4:
	m.G0 = h + 32
	a1 = G
	goto j
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	eb = Fn1852(m, ea, ad, i)
	a = m.M
	c = m.StepsLeft
	ar = base.B2i32(eb == 0)
	goto aa
ab:
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2308(m, d, 16922110, b)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = ar
		l = ad
		n = 7
		goto a
	}
	goto b
ae:
	m.G0 = b + 160
	goto af
}
func Fn2455(m *base.Module, l0 int32, l1 int32) {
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
	at = 18699764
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[32]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[32]))))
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
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[32]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[32]))))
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[32]))))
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
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, aL, c, g int32
	var h, P, Q, R, S, aM, aN, aO, aP, aQ, aR, aS, v, aT, T, U int32
	var w, x, y, aU, aV, V, aW, aX, W, z, n, o, k, aY, X, aZ int32
	var a0, p, a1, Y, q, a2, Z, A, a3, aa, a4, B, a5, ab, l, a6 int32
	var a7, ac, a8, ad, a9, ba, ae, C, r, bb, af, bc, d, bd, be, s int32
	var ag, ah, ai, D, aj, ak, al, am, E, bf, F, i, an, bg, bh, ao int32
	var ap, G, aq, ar, as, bi, bj, bk, bl, bm, bn, f, bo, bp, bq int32
	var at, br, bs, au, av, aw, H, I, J, K, ax, t, L, ay, N, az int64
	var O, u int64
	j = 0
	at = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	c = l0
	g = l1
	h = l2
	P = j
	Q = j
	R = j
	S = j
	au = at
	av = at
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	v = j
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	w = P
	x = Q
	y = S
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	z = w
	n = x
	o = R
	k = y
	H = au
	I = av
m:
	aY = m.G1
	X = 0
	if base.B2i32(aY == X)|base.B2i32(v == X) != 0 {
		goto n
	}
	p = z
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	q = p
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	A = h
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	B = A
a:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	ab = B
	l = q
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	ae = k
y:
	C = ab
	r = ae
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 44
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int64)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aF
	g = aL
	h = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	au = br
	av = bs
	goto g
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = as
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = I
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 44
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
	v = aS
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = T
	x = base.B2i32(U < T)
	y = U
	goto k
l:
	if x != 0 {
		C = h
		r = y
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = w * 96
	aw = base.I64_extend_i32_u(W)
	z = W
	n = V
	o = aX
	k = aV
	H = aw
	I = aw | 16
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn1684(m, o, I)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		aq = h
		ar = z
		as = 0
		goto b
	}
	p = aZ
	goto o
p:
	if p != 0 {
		ab = h
		l = p
		goto w
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	q = base.B2i32(g == Y)
	goto q
r:
	if q != 0 {
		B = h
		goto a
	}
	Z = base.B2i32(h&1 == 0)
	if h&1 == 0 {
		B = Z
		goto a
	}
	A = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn1664(m, o, g)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a4 = m.G1
	if a4 == aa {
		aq = A
		ar = q
		as = aa
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	m.StepsLeft = b
	return 0
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = H
	ac = l + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = l
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = a8 * 48
	if ad != 0 {
		goto B
	}
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9 << 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = ba
	goto y
B:
	base.MemoryCopy(m, ac, k, ad)
	goto C
A:
	af = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C&2 == 0 {
		goto D
	}
E:
	d = r*48 + bc
	if g == 0 {
		goto F
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if be&8 == 0 {
		F = 1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = base.I64_extend_i32_s(s)
	if 8 <= uint32(s) {
		goto G
	}
	if uint32(s) < 2 {
		F = 65266
		goto c
	}
	al = 40
	N = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = N << 1
	am = al - 10
	if uint64(N) < 4 {
		al = am
		N = az
		goto H
	}
	E = am
	O = az
d:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&7<<1)+uint32(_consts[33]))))
	F = bf + E - 280
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(F)
	i = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an&532480 == 0 {
		G = i
		goto e
	}
	if an&524288 != 0 {
		goto J
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bh != 114 {
		G = i
		goto e
	}
	ao = i + 12
K:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		i = ap
		goto I
	}
L:
	G = 0
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	m.StepsLeft = b
	return r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	goto E
F:
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(bd)
	goto L
G:
	ag = 40
	if 256 <= uint32(s) {
		goto M
	}
	D = ag
	t = J
N:
	if uint64(t) < 16 {
		E = D
		O = t
		goto d
	}
	aj = D
	L = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int64(uint64(L) >> 1)
	ak = aj + 10
	if 31 < uint64(L) {
		aj = ak
		L = ay
		goto O
	}
	E = ak
	O = ay
	goto d
M:
	ah = ag
	K = J
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int64(uint64(K) >> 4)
	ai = ah + 40
	if 4095 < uint64(K) {
		ah = ai
		K = ax
		goto P
	}
	D = ai
	t = ax
	goto N
J:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ao = bg + 8
	goto K
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF&63)+uint32(_consts[34]))))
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
	cb = Fn1677(m, L, N)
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
	Fn1730(m, n)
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
	c4 = Fn1677(m, e, a7)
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
	Fn1730(m, y)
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
	Fn1730(m, q)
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
func Fn2631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, g, am, F int32
	var an, ao, k, bx, by, bz, bA, bB, bC, bD, l, bE, ap, aq, ar, h int32
	var as, P, bF, at, bG, bH, au, Q, R, S, bI, av, aw, bJ, bK, ax int32
	var bL, bM, ay, d, T, f, bN, az, n, U, bO, bP, bQ, aA, aB, aC int32
	var aD, V, W, X, bR, bS, bT, bU, bV, bW, aE, bX, bY, J, K, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aG, b9, ca, cb, cc, cd int32
	var ce, cf, cg, aH, ch, ci, cj, Y, aI, ck, aJ, G, r, c, cl, L int32
	var cm, aK, cn, co, o, p, cp, cq, aL, cr, cs, aM, ct, s, cu, cv int32
	var cw, cx, i, cy, aN, N, aO, aP, cz, aQ, aR, aS, cA, aT, Z, cB int32
	var cC, O, aa, aU, ab, cD, cE, ac, ad, ae, af, cF, aV, cG, aW, aX int32
	var aY, aZ, cH, ag, a0, a1, a2, cI, a3, cJ, cK, cL, cM, cN, a4, cO int32
	var cP, t, ah, cQ, cR, cS, cT, cU, cV, cW, ai, cX, cY, a5, cZ, H int32
	var a6, a7, c0, a8, c1, c2, c3, c4, c5, aj, c6, a9, c7, e, ak, c8 int32
	var c9, da, db, ba, dc, bb, al, dd, bc, de, df, bd, be, I, dg, bf int32
	var bg, bh, bi, dh, di, dj, dk, dl, dm, bj, dn, do, dp, dq, u, v int32
	var w, x, y, z, A, dr, ds, dt, du, dv, dw, q, dx, dy, dz int32
	var dA, B, C, bk, bl, D int64
	E = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	g = l0
	am = l1
	F = l2
	an = E
	ao = E
	k = E
	B = 0
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	l = E
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	h = am
	as = E
	P = an
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	R = P
	S = ao
o:
	bI = m.G1
	av = 0
	if base.B2i32(bI == av)|base.B2i32(l == av) != 0 {
		goto p
	}
	ax = S
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	ay = h
s:
	d = ay
	T = R
	f = ax
e:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	n = F
	U = T
u:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	W = n
	X = U
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aJ = X
y:
	G = d
	r = W
	c = aJ
c:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	L = base.B2i32(f == 0)
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	o = L
	p = r
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	aM = g
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	s = aM
I:
	cu = m.G1
	if cu != 0 {
		goto J
	}
	C = base.I64_extend_i32_s(c) + 1
K:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
	i = k
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	ae = o
	af = p
O:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	aW = s
	aX = ae
	aY = af
	aZ = i
	bk = C
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	ag = aW
	a0 = aX
	a1 = aY
	a2 = aZ
	bl = bk
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 32
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(j)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = br
	am = bw
	F = bs
	an = bt
	ao = bu
	k = bv
	B = dA
	goto i
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = A
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = D
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 32
	m.StepsLeft = b
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	l = bD
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	ar = 514
	h = ap
	as = aq
	P = base.B2i32(aq&ar != ar)
	goto m
n:
	if P != 0 {
		goto W
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	bG = base.B2i32(at != 1)
	if at == 1 {
		bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
		d = h
		T = bG
		f = bH
		goto e
	}
W:
	au = 0
	Q = as & 1
	if Q != 0 {
		d = h
		T = Q
		f = au
		goto e
	}
	R = Q
	S = au
	goto o
p:
	aw = 1
	m.StepsLeft = b - 1
	bJ = Fn1677(m, h, aw)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aw {
		u = g
		v = h
		w = F
		x = R
		y = S
		z = k
		D = B
		A = 0
		goto b
	}
	ax = bJ
	goto q
r:
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = bM
	goto s
t:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	n = az
	U = base.B2i32(az&2 == 0)
	goto u
v:
	if U != 0 {
		goto X
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bP == 1 {
		bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = d
		r = n
		c = bQ
		goto c
	}
X:
	if n&16 != 0 {
		goto Y
	}
	aD = 0
	V = n & 1
	if V != 0 {
		G = d
		r = V
		c = aD
		goto c
	}
	W = V
	X = aD
	goto w
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(n&1024 == 0)
	if n&1024 == 0 {
		G = d
		r = aB
		c = aA
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aC
	r = aB
	c = aA + aC
	goto c
x:
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	J = d
	K = 1
aa:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	aF = 0
ac:
	if base.B2i32(bZ == 0)|base.B2i32(aF == 0) != 0 {
		goto ad
	}
	aG = K
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	ck = m.G1
	if ck == aI {
		u = g
		v = d
		w = W
		x = X
		y = f
		z = k
		D = B
		A = aI
		goto b
	}
	aJ = Y
	goto y
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = bX
	K = bY
	goto aa
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	Y = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn1677(m, J, K)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	aG = b7
	goto ae
af:
	if aG != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
		Y = ca
		goto d
	}
	Y = 0
	goto d
z:
	L = G
	goto A
B:
	if L != 0 {
		aW = g
		aX = L
		aY = r
		aZ = k
		bk = B
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	o = aK
	p = base.B2i32(c < co)
	goto C
D:
	if p != 0 {
		s = g
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 18
	goto E
F:
	aL = 1
	m.StepsLeft = b - 1
	cr = Fn1729(m, o, 16862758, -1, aL, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aL {
		u = g
		v = o
		w = p
		x = c
		y = f
		z = k
		D = B
		A = 2
		goto b
	}
	aM = cr
	goto G
H:
	m.StepsLeft = b
	return
J:
	C = B
	goto K
L:
	m.StepsLeft = b - 1
	cw = Fn1669(m, C)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = s
		v = o
		w = p
		x = c
		y = f
		z = k
		D = C
		A = 3
		goto b
	}
	i = cw
	goto M
N:
	if i == 0 {
		ag = s
		a0 = o
		a1 = p
		a2 = i
		bl = C
		goto T
	}
	if c <= 0 {
		ac = o
		ad = p
		goto f
	}
	aN = 0
	if c != 1 {
		goto ah
	}
	aa = aN
ai:
	aU = aa + i
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+f))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[35]))))
	cE = ab & (cD ^ -1 | 223)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cE)
	ac = ab
	ad = aU
f:
	ae = ac
	af = ad
	goto O
ah:
	N = aN
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = N + f
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[35]))))
	aQ = -1
	aR = 223
	aS = N + i
	cA = aP & (cz ^ aQ | aR)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cA)
	aT = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aT))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[35]))))
	cC = Z & (cB ^ aQ | aR)
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(cC)
	O = N + 2
	if c&2147483646 != O {
		N = O
		goto aj
	}
	if c&1 == 0 {
		ac = O
		ad = Z
		goto f
	}
	aa = O
	goto ai
P:
	aV = 1
	m.StepsLeft = b - 1
	Fn1800(m, s, i, c, aV, 1147)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aV {
		u = s
		v = ae
		w = af
		x = c
		y = f
		z = i
		D = C
		A = 4
		goto b
	}
	goto Q
S:
	m.StepsLeft = b
	return
U:
	a3 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ak
	}
	t = ag
	ah = a3
al:
	cQ = m.G1
	if cQ == 2 {
		goto am
	}
	ai = a3
an:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	H = a5
	a6 = base.B2i32(cZ&144 == 0)
ap:
	if a6 != 0 {
		goto aq
	}
	a7 = 1
ar:
	if a7 != 0 {
		goto as
	}
at:
	c4 = m.G1
	if c4 == 0 {
		goto au
	}
av:
	aj = H
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	e = t
	ak = aj
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	al = ak
aA:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ai == 1) != 0 {
		goto aB
	}
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
a:
	dq = m.G1
	if dq == 1 {
		u = ag
		v = a0
		w = a1
		x = c
		y = f
		z = a2
		D = bl
		A = 5
		goto b
	}
	goto V
ak:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a4)))
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	t = cO
	ah = cP
	goto al
g:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bi
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	goto a
am:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ai = cW
	goto an
ao:
	H = ah
	a6 = ah
	goto ap
aq:
	a7 = cX
	goto ar
as:
	c0 = m.G1
	a8 = 0
	if base.B2i32(c0 == a8)|base.B2i32(ai == a8) != 0 {
		goto aE
	}
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	goto at
aE:
	m.StepsLeft = b - 1
	Fn1730(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bg = t
		bh = H
		bi = 0
		goto g
	}
	goto aF
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = c3
	goto aw
au:
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(c5)
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+83)))
	e = a9
	ak = c7
	goto ay
az:
	if ak != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if c9 != 0 {
		goto a
	}
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < db {
		goto aH
	}
aI:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ba)
	dc = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = dc + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if bb == ba {
		goto a
	}
	al = bb
	goto aA
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aI
aB:
	m.StepsLeft = b - 1
	Fn1725(m, al, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	de = m.G1
	if de == bc {
		bg = e
		bh = al
		bi = bc
		goto g
	}
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 7
	be = *(*int32)(unsafe.Add(a, uint32(bd)+164))
	if be == 0 {
		goto a
	}
	I = be
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	dg = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = dg + 1
	bf = *(*int32)(unsafe.Add(a, uint32(I)+164))
	if bf != 0 {
		I = bf
		goto aJ
	}
	goto a
	goto a
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, h, k, l, H int32
	var I, aq, ar, as, at, au, av, aw, n, ax, J, K, b, o, ay, L int32
	var az, aA, s, aB, aC, aD, aE, N, aF, t, O, aG, P, Q, aH, R int32
	var u, S, v, T, U, V, W, aI, X, aJ, aK, w, x, i, Y, Z int32
	var c, aa, aL, e, aM, ab, aN, aO, aP, aQ, ac, p, y, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, q, z, A, a0, a1, a2, B, a3, a4, a5 int32
	var C, a6, ad, a7, a8, D, E, F, G, a9, ba, bb, bc, bd, be, j int32
	var bf, bg, bh int32
	var ae, f, af int64
	r = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	k = l1
	l = l2
	H = r
	I = r
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	n = r
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	b = H
	o = I
h:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(n == L) != 0 {
		goto i
	}
	s = k
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	q = s
	z = l
	A = o
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto a
	}
q:
	a5 = m.G1
	if a5 != 0 {
		goto r
	}
	C = b | 1
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = al
	k = ap
	l = am
	H = an
	I = ao
	goto d
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = G
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = d
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto f
g:
	J = m.G0
	K = J + -64
	m.G0 = K
	b = K
	o = J + -48
	goto h
i:
	m.StepsLeft = d - 1
	az = Fn2712(m, h, k, l, o)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = k
		E = l
		F = o
		G = 0
		goto b
	}
	s = az
	goto j
k:
	if s != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aC != 0 {
		goto w
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aE == 0 {
		goto x
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 464269060800000 <= uint64(ae) {
		goto y
	}
	af = base.I64_div_u_s(ae+43200000, int64(86400000))
	O = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(af), float64(32044.75)), float64(36524.25)))
	aG = base.I32_div_s(O+48, int32(-4))
	P = base.I32_wrap_i64(af) + O + aG + 1498
	Q = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(P), float64(-122.1)), float64(365.25)))
	aH = base.I32_div_u_s(Q&32767*36525, int32(100))
	R = P - aH
	u = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(R), float64(30.6001)))
	if u < 14 {
		goto z
	}
	S = -13
A:
	v = S + u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(u), float64(30.6001)))
	if 2 < v {
		goto B
	}
	T = -4715
C:
	U = v
	V = Q + T
	W = b + 24
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aI)
	X = U
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = X
	x = aJ
	i = aK
F:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Y)
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(Z)
	c = 10
	aa = base.I32_div_s(x, c)
	aL = base.I32_rem_s(aa, c)
	e = 48
	aM = aL + e
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aM)
	ab = base.I32_div_s(w, c)
	aN = base.I32_rem_s(ab, c)
	aO = aN + e
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aO)
	aP = x - aa*c + e
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aP)
	aQ = w - ab*c + e
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aQ)
	ac = i >> 31
	p = i ^ ac - ac
	y = base.I32_div_u_s(p, c)
	aR = base.I32_rem_u_s(y, c)
	aS = aR | e
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aS)
	aT = base.I32_div_u_s(p, int32(100))
	aU = base.I32_rem_u_s(aT, c)
	aV = aU | e
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aV)
	aW = base.I32_div_u_s(p, int32(1000))
	aX = base.I32_rem_u_s(aW, c)
	aY = aX | e
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aY)
	aZ = p - y*c | e
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aZ)
	q = base.B2i32(Y <= i)
	z = i
	A = y
	goto l
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = aD
	goto E
x:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294969296
	N = 1
	U = N
	V = N
	W = b + 32
	goto D
y:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aF)
	t = 0
	w = t
	x = t
	i = t
	goto F
z:
	S = -1
	goto A
B:
	T = -4716
	goto C
m:
	if q != 0 {
		goto q
	}
	a1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	goto n
o:
	B = 1
	m.StepsLeft = d - 1
	Fn1800(m, h, b, 11, B, -1)
	a = m.M
	d = m.StepsLeft
	a3 = m.G1
	if a3 == B {
		D = q
		E = z
		F = A
		G = B
		goto b
	}
	goto p
r:
	C = q
	goto s
t:
	ad = 1
	m.StepsLeft = d - 1
	Fn1800(m, h, C, 10, ad, -1)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == ad {
		D = C
		E = z
		F = A
		G = 2
		goto b
	}
	goto a
u:
	m.G0 = b - -64
	goto v
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	bo = *(*int32)(unsafe.Add(a, _consts[23]))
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
	br = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	S = br & 4
	if S != 0 {
		e = S
		goto a
	}
	T = S
	goto v
w:
	m.StepsLeft = c - 1
	bt = Fn7640(m, d, b)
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
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	bS = Fn5900(m, t, A)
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
	bX = Fn5901(m, h)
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
	Fn3479(m, ac, A, 16850235)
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
	cx = Fn8649(m, G, aj, ak, al, aL)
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
	cN = Fn3263(m, n, d, I)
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
	cU = *(*int32)(unsafe.Add(a, _consts[8]))
	K = cU
	goto Q
R:
	m.StepsLeft = c - 1
	Fn3993(m, K, 16899805, 0)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[36]))
	L = cZ
	goto W
X:
	m.StepsLeft = c - 1
	Fn3993(m, L, 16787489, 0)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[8]))
	at = c4
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn3993(m, at, 16899805, 0)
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
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a8
	ct = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	a9 = Fn8588(m, ct)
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
	cA = Fn8777(m, ab)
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
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bk
	cG = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	cH = Fn8588(m, cG)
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
	V = 16898753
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
	c3 = Fn8728(m)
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
	c7 = Fn8830(m, af)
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
	dc = Fn4000(m, 0, ag, ah, V, y)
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
	df = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	dg = *(*int32)(unsafe.Add(a, _consts[39]))
	aC = df
	aD = dg
	aE = h + 12
	goto av
aw:
	br = 1
	m.StepsLeft = b - 1
	di = Fn8712(m, aC, aD, br, aE)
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
	dB = Fn3123(m, aj, o)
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
	dW = *(*int32)(unsafe.Add(a, _consts[40]))
	ak = dW
	al = bF ^ Y - bF
	goto aF
aG:
	aQ = 1
	m.StepsLeft = b - 1
	dY = Fn3252(m, ak, aQ, aQ)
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
	Fn8601(m, am, 0, bL)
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
	ez = *(*int32)(unsafe.Add(a, _consts[40]))
	ap = ez
	aq = bY ^ Z - bY
	goto aW
aX:
	a2 = 1
	m.StepsLeft = b - 1
	eB = Fn3252(m, ap, a2, a2)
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
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7564(m, c)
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
	Fn3058(m, c)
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
	bv = Fn6779(m, ag, U)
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
	Fn7564(m, c)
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
	Fn4103(m, c)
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
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = bL
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16880002, 0)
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
func Fn3554(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, ew, ex, ey, ez, eA, b7, eB, eC, h, b8, eD, eE, eF, eG, eH int32
	var eI, eJ, c, eK, aM, eL, eM, b9, ca, cb, aN, eN, cc, aO, eO, eP int32
	var eQ, eR, eS, aP, eT, eU, eV, x, cd, aQ, eW, eX, eY, eZ, e0, e1 int32
	var e2, aR, e3, X, e4, ce, aS, cf, cg, aT, aU, e5, ch, e6, e7, aV int32
	var e8, y, ci, e9, z, aW, fa, fb, fc, fd, cj, fe, ck, Y, ff, cl int32
	var cm, cn, co, fg, fh, fi, fj, fk, fl, aX, fm, fn, fo, Z, fp, P int32
	var fq, cp, fr, fs, ft, fu, fv, fw, fx, l, fy, fz, fA, fB, fC, fD int32
	var fE, aY, fF, cq, fG, cr, aZ, a0, fH, a1, fI, cs, fJ, fK, aa, fL int32
	var a2, fM, ct, A, fN, fO, cu, fP, cv, fQ, cw, cx, fR, fS, fT, fU int32
	var fV, cy, fW, fX, fY, fZ, f0, B, cz, f1, ab, f2, cA, f3, f4, f5 int32
	var f6, f7, cB, f8, f9, ac, cC, ga, gb, gc, gd, ge, gf, gg, cD, gh int32
	var gi, ad, ae, gj, cE, gk, gl, cF, gm, gn, gp, gq, gr, gs, gt, cG int32
	var gu, gv, gw, cH, gx, a3, gy, o, cI, gz, gA, C, gB, gC, a4, gD int32
	var gE, gF, gG, gH, af, gI, gJ, gK, a5, cJ, cK, gL, gM, gN, gO, gP int32
	var gQ, gR, a6, gS, gT, a7, cL, gU, ag, ah, a8, gV, cM, gW, gX, p int32
	var gY, a9, gZ, g0, g1, cN, g2, g3, cO, cP, cQ, g4, g5, g6, g7, g8 int32
	var g9, ai, ha, hb, hc, cR, hd, Q, he, hf, hg, aj, hh, cS, hi, hj int32
	var hk, hl, hm, cT, hn, ho, ak, cU, hp, hq, hr, hs, ht, hu, hv, cV int32
	var hw, hx, al, am, hy, cW, hz, hA, cX, hB, hC, hD, hE, hF, hG, hH int32
	var cY, hI, hJ, hK, cZ, hL, ba, hM, D, bb, hN, bc, hO, hP, hQ, hR int32
	var hS, bd, hT, hU, hV, i, c0, c1, hW, hX, hY, hZ, h0, h1, h2, be int32
	var h3, c2, t, bf, h4, h5, h6, c3, c4, bg, h7, c5, h8, h9, bh, ia int32
	var c6, R, ib, ic, an, bi, id, ie, c7, ig, c8, bj, ih, c9, da, db int32
	var dc, ii, ij, ik, il, im, in, bk, io, ip, iq, dd, ir, S, is, de int32
	var it, iu, iv, iw, ix, iy, iz, n, iA, iB, iC, iD, iE, iF, iG, bl int32
	var iH, df, iI, dg, bm, bn, iJ, bo, iK, dh, iL, iM, ao, iN, bp, iO int32
	var di, E, iP, iQ, dj, iR, dk, iS, dl, dm, iT, iU, iV, iW, iX, dn int32
	var iY, iZ, i0, i1, i2, F, i3, ap, i4, do, i5, i6, i7, i8, i9, dp int32
	var ja, jb, aq, dq, jc, jd, je, jf, jg, jh, ji, dr, jj, jk, ar, as int32
	var jl, ds, jm, jn, dt, jo, jp, jq, jr, js, jt, ju, du, jv, jw, jx int32
	var dv, jy, bq, jz, d, dw, jA, jB, q, jC, jD, br, jE, jF, jG, jH int32
	var jI, bs, jJ, jK, jL, G, dx, bt, jM, jN, jO, jP, jQ, jR, jS, bu int32
	var jT, at, jU, dy, bv, dz, dA, bw, bx, jV, dB, jW, jX, by, jY, H int32
	var dC, jZ, I, bz, j0, j1, j2, j3, dD, j4, dE, au, j5, dF, dG, dH int32
	var dI, j6, j7, j8, j9, ka, kb, bA, kc, kd, ke, av, kf, bB, kg, bC int32
	var kh, bD, ki, kj, kk, kl, km, aw, kn, ko, kp, bE, dJ, dK, kq, kr int32
	var ks, kt, ku, kv, kw, bF, kx, ky, bG, dL, kz, ax, ay, bH, kA, dM int32
	var kB, kC, r, kD, bI, kE, kF, kG, dN, kH, kI, dO, dP, dQ, kJ, kK int32
	var kL, kM, kN, kO, az, kP, kQ, kR, dR, kS, bJ, kT, bK, kU, bL, kV int32
	var kW, kX, kY, kZ, bM, k0, k1, k2, j, dS, dT, k3, k4, k5, k6, k7 int32
	var k8, k9, bN, la, dU, u, bO, lb, lc, ld, dV, dW, bP, le, dX, lf int32
	var lg, bQ, lh, dY, T, li, lj, aA, bR, lk, ll, dZ, lm, d0, bS, ln int32
	var d1, d2, d3, d4, lo, lp, lq, lr, ls, lt, bT, lu, lv, lw, d5, lx int32
	var bU, ly, bV, lz, lA, lB, bW, lC, J, aB, lD, lE, aC, lF, d6, lG int32
	var lH, d7, v, w, lI, d8, lJ, lK, lL, lM, lN, d9, lO, lP, k, ea int32
	var lQ, lR, lS, lT, lU, lV, lW, K, lX, bX, lY, lZ, eb, ec, ed, bY int32
	var l1, ee, l2, l3, bZ, l4, s, ef, l5, l6, L, l7, l8, l9, eg, ma int32
	var b0, mb, aD, mc, md, me, b1, mf, aE, mg, mh, mi, aF, aG, mj, mk int32
	var ml, b2, mm, N, aH, mn, mo, b3, mp, eh, mq, mr, ei, ms, U, V int32
	var W, mt, mu, mv, mw, mx, my, ej, mz, mA, mB, O, mC, aI, mD, ek int32
	var mE, mF, mG, mH, mI, el, mJ, mK, aJ, em, mL, mM, mN, mO, mP, mQ int32
	var mR, en, mS, mT, aK, aL, mU, eo, mV, mW, ep, mX, mY, mZ, m0, m1 int32
	var m2, m3, eq, m4, m5, m6, er, m7, es, m8, e, f, g, m9, na, nb int32
	var nc, nd, ne, et, nf, ng, nh int32
	var ni, nj, eu, nk, b4, nl, nm, ev, nn, b5 float64
	b6 = 0
	ew = m.G1
	if ew == 2 {
		goto O
	}
	h = l0
	b8 = b6
P:
	eD = m.G1
	if eD == 2 {
		goto Q
	}
	c = b6
R:
	eK = m.G1
	if eK != 0 {
		goto S
	}
	aM = h & 1
T:
	eL = m.G1
	if aM|eL == 0 {
		goto U
	}
	aN = aM
V:
	eN = m.G1
	cc = 0
	if base.B2i32(eN == cc)|base.B2i32(c == cc) != 0 {
		goto W
	}
	P = aN
X:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 1) != 0 {
		goto Y
	}
	ab = h
Z:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 2) != 0 {
		goto aa
	}
	a3 = ab
ab:
	gy = m.G1
	if gy == 0 {
		goto ac
	}
	o = a3
	cI = P
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	C = cI
af:
	gB = m.G1
	if gB == 0 {
		goto ag
	}
ah:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	Q = C
aj:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 4) != 0 {
		goto ak
	}
	aj = o
al:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 5) != 0 {
		goto am
	}
	ba = aj
an:
	hM = m.G1
	if hM == 0 {
		goto ao
	}
	D = ba
	bb = Q
ap:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	S = bb
ar:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
	ap = D
at:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	bq = ap
av:
	jz = m.G1
	if jz == 0 {
		goto aw
	}
	d = bq
	dw = S
ax:
	jA = m.G1
	if jA == 0 {
		goto ay
	}
	q = dw
az:
	jC = m.G1
	if jC == 0 {
		goto aA
	}
aB:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 9) != 0 {
		goto aC
	}
	bB = q
aD:
	kg = m.G1
	if kg == 0 {
		v = d
		w = bB
		goto f
	}
	bC = bB
aE:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 10) != 0 {
		goto aF
	}
	bJ = bC
aG:
	kT = m.G1
	if kT == 0 {
		v = d
		w = bJ
		goto f
	}
	bK = bJ
aH:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
	bU = bK
aJ:
	ly = m.G1
	if ly == 0 {
		v = d
		w = bU
		goto f
	}
	bV = bU
aK:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 12) != 0 {
		goto aL
	}
	bW = bV
aM:
	lC = m.G1
	if lC == 0 {
		v = d
		w = bW
		goto f
	}
	J = d
	aB = bW
o:
	lD = m.G1
	if lD == 0 {
		goto aN
	}
	aC = aB
aO:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
	d7 = aC
aQ:
	v = J
	w = d7
f:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 14) != 0 {
		goto aR
	}
	aI = v
aS:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(c == 15) != 0 {
		goto aT
	}
	es = aI
aU:
	m8 = m.G1
	if m8 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b7)))
	eC = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	h = eB
	b8 = eC
	goto P
a:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = g
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(et))) = e
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = f
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 8
	m.StepsLeft = b
	return 0
Q:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	c = eJ
	goto R
S:
	aM = b8
	goto T
U:
	eM = base.B2i32(h == 0)
	if h == 0 {
		J = h
		aB = eM
		goto o
	}
	b9 = h & 2
	if b9 != 0 {
		J = h
		aB = b9
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	cb = base.B2i32(ca&31 != 10)
	if ca&31 != 10 {
		o = h
		cI = cb
		goto ad
	}
	aN = cb
	goto V
W:
	aO = 0
	eO = m.G1
	if eO == 2 {
		goto aW
	}
	x = h
	cd = aO
	aQ = aO
aX:
	eW = m.G1
	if eW == 2 {
		goto aY
	}
	aR = aO
aZ:
	e3 = m.G1
	if e3 != 0 {
		goto a0
	}
	X = base.B2i32(x&1 == 0)
a1:
	e4 = m.G1
	if e4 == 0 {
		goto a2
	}
	aT = x
	aU = X
a3:
	e5 = m.G1
	ch = 0
	if base.B2i32(e5 == ch)|base.B2i32(aR == ch) != 0 {
		goto a4
	}
	aV = aT
a5:
	e8 = m.G1
	if e8 == 0 {
		goto a6
	}
	y = aV
	ci = aU
a7:
	e9 = m.G1
	if e9 == 0 {
		goto a8
	}
	z = ci
	aW = aQ
a9:
	fa = m.G1
	if fa == 0 {
		goto ba
	}
bb:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aR == 1) != 0 {
		goto bc
	}
	ck = z
bd:
	Y = ck
p:
	ff = m.G1
	if ff == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fp = m.G1
	if fp == 1 {
		e = h
		f = aN
		g = 0
		goto a
	}
	P = Z
	goto X
aW:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = eT
	cd = eV
	aQ = eU
	goto aX
u:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = co
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cl
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = cn
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	Z = 0
	goto g
aY:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aR = e2
	goto aZ
a0:
	X = cd
	goto a1
a2:
	if X != 0 {
		y = x
		ci = X
		goto a7
	}
	ce = x >> 31
	aS = x>>1 ^ ce - ce
	cf = base.B2i32(1073741823 < uint32(aS))
	if cf != 0 {
		aT = aS
		aU = cf
		goto a3
	}
	cg = 1
	Z = aS<<(uint(cg)%32) | cg
	goto g
a4:
	m.StepsLeft = b - 1
	e6 = Fn3269(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		cl = aT
		cm = aU
		cn = aQ
		co = 0
		goto u
	}
	aV = e6
	goto a5
a6:
	Z = aV
	goto g
a8:
	z = 2
	aW = base.B2i32(y == 0)
	goto a9
ba:
	if aW != 0 {
		Y = z
		goto p
	}
	if y&2 != 0 {
		Y = z
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(y)))
	if fb&31 != 10 {
		Y = z
		goto p
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn3339(m, y)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fe = m.G1
	if fe == cj {
		cl = y
		cm = z
		cn = aW
		co = cj
		goto u
	}
	ck = fd
	goto bd
be:
	Z = Y
	goto g
Y:
	cp = 0
	fr = m.G1
	if fr == 2 {
		goto bf
	}
	l = h
bg:
	fy = m.G1
	if fy == 2 {
		goto bh
	}
	aY = cp
bi:
	fF = m.G1
	if fF != 0 {
		goto bj
	}
	cq = l & 1
bk:
	fG = m.G1
	if fG == 0 {
		goto bl
	}
bm:
	fI = m.G1
	cs = 0
	if base.B2i32(fI == cs)|base.B2i32(aY == cs) != 0 {
		goto bn
	}
	aa = l
bo:
	fL = m.G1
	if fL == 0 {
		goto bp
	}
	a2 = aa
bq:
	fM = m.G1
	if fM == 0 {
		goto br
	}
	A = a2
h:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aY == 1) != 0 {
		goto bs
	}
	cv = A
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = 1
	f1 = m.G1
	if f1 == cz {
		e = h
		f = P
		g = cz
		goto a
	}
	ab = B
	goto Z
bf:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	l = fx
	goto bg
v:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + cy
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cw
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cy
	B = 0
	goto b
bh:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aY = fE
	goto bi
bj:
	cq = cp
	goto bk
bl:
	if cq == 0 {
		goto bv
	}
	aZ = int32(uint32(l) >> 31)
bw:
	if aZ != 0 {
		A = aZ
		goto h
	}
	B = 1
	goto b
q:
	goto bm
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a0&1 != 0 {
		goto by
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	a1 = base.B2i32(fH&32 == 0)
bz:
	if a1 != 0 {
		A = a1
		goto h
	}
	B = 1
	goto b
bA:
	aZ = base.B2i32(cr&8192 == 0)
	goto bw
bv:
	if l == 0 {
		goto q
	}
	if l&2 != 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	switch cr&31 - 4 {
	case 0:
		a2 = l
		goto bq
	default:
		goto q
	case 6:
		goto bA
	case 11:
		goto bx
	}
by:
	a1 = int32(uint32(a0) >> 31)
	goto bz
bn:
	m.StepsLeft = b - 1
	fJ = Fn5881(m, l)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cw = l
		cx = 0
		goto v
	}
	aa = fJ
	goto bo
bp:
	if aa != 0 {
		A = aa
		goto h
	}
	B = 1
	goto b
br:
	ni = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	ct = base.F64_lt(ni, float64(0))
	if ct != 0 {
		A = ct
		goto h
	}
	B = 1
	goto b
bs:
	m.StepsLeft = b - 1
	fO = Fn5888(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	cu = 1
	fP = m.G1
	if fP == cu {
		cw = A
		cx = cu
		goto v
	}
	cv = fO
	goto bt
bu:
	B = cv
	goto b
aa:
	cA = 0
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	ac = ab
	cC = cA
bC:
	ga = m.G1
	if ga == 2 {
		goto bD
	}
	cD = cA
bE:
	gh = m.G1
	if gh == 0 {
		goto bF
	}
	ae = cC
bG:
	gj = m.G1
	cE = 0
	if base.B2i32(gj == cE)|base.B2i32(cD == cE) != 0 {
		goto bH
	}
	cF = ac
bI:
	gm = m.G1
	if gm == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gx = m.G1
	if gx == 1 {
		e = ab
		f = P
		g = 2
		goto a
	}
	a3 = cH
	goto ab
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ac = f8
	cC = f9
	goto bC
bK:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ac
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ae
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 8
	cH = 0
	goto w
bD:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cD = gg
	goto bE
bF:
	gi = m.G0
	ad = gi - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = P
	ae = ad
	goto bG
bH:
	m.StepsLeft = b - 1
	gk = Fn3065(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bK
	}
	cF = gk
	goto bI
bJ:
	m.G0 = ae + 16
	cH = cF
	goto w
ac:
	m.StepsLeft = b
	return a3
ae:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	C = gA&31 - 4
	goto af
ag:
	switch C {
	case 0:
	default:
		d = o
		dw = C
		goto ax
	case 11:
		D = o
		bb = C
		goto ap
	}
	goto ah
ai:
	a4 = 0
	gD = m.G1
	if gD == 2 {
		goto bL
	}
	a5 = o
	cJ = a4
	cK = a4
	eu = float64(0)
bM:
	gL = m.G1
	if gL == 2 {
		goto bN
	}
	a6 = a4
bO:
	gS = m.G1
	if gS == 0 {
		goto bP
	}
	ag = a5
	ah = cJ
	a8 = cK
	b4 = eu
bQ:
	gV = m.G1
	cM = 0
	if base.B2i32(gV == cM)|base.B2i32(a6 == cM) != 0 {
		goto bR
	}
	p = ag
bS:
	gY = m.G1
	if gY == 0 {
		goto bT
	}
	a9 = ah
bU:
	gZ = m.G1
	if gZ == 0 {
		goto bV
	}
bW:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bX
	}
i:
	g3 = m.G1
	if g3 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hd = m.G1
	if hd == 1 {
		e = o
		f = C
		g = 3
		goto a
	}
	Q = cR
	goto aj
bL:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 20
	gH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(af)))
	nj = *(*float64)(unsafe.Add(a, uint32(af)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a5 = gI
	cJ = gK
	cK = gJ
	eu = nj
	goto bM
y:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = cQ
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = a8
	*(*float64)(unsafe.Add(a, uint32(ai)+12)) = b4
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 20
	cR = 0
	goto x
bN:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	a6 = gR
	goto bO
bP:
	gT = m.G0
	a7 = gT - 16
	m.G0 = a7
	nk = *(*float64)(unsafe.Add(a, uint32(a5+12)))
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cL
	gU = *(*int32)(unsafe.Add(a, _consts[43]))
	ag = cL
	ah = gU
	a8 = a7
	b4 = nk
	goto bQ
bR:
	m.StepsLeft = b - 1
	gW = Fn4462(m, ag, ah, 4, 20)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cO = ag
		cP = ah
		cQ = 0
		goto y
	}
	p = gW
	goto bS
bT:
	*(*float64)(unsafe.Add(a, uint32(p+12))) = base.F64_abs(b4)
	a9 = base.B2i32(p == 0)
	goto bU
bV:
	if a9 != 0 {
		goto i
	}
	if p&3 != 0 {
		goto i
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if g0&8 != 0 {
		goto i
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn8431(m, p)
	a = m.M
	b = m.StepsLeft
	cN = 1
	g2 = m.G1
	if g2 == cN {
		cO = p
		cP = a9
		cQ = cN
		goto y
	}
	goto i
bY:
	m.G0 = a8 + 16
	cR = p
	goto x
ak:
	m.StepsLeft = b - 1
	hf = Fn3517(m, o)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		e = o
		f = Q
		g = 4
		goto a
	}
	aj = hf
	goto al
am:
	cS = 0
	hi = m.G1
	if hi == 2 {
		goto bZ
	}
	ak = aj
	cU = cS
b0:
	hp = m.G1
	if hp == 2 {
		goto b1
	}
	cV = cS
b2:
	hw = m.G1
	if hw == 0 {
		goto b3
	}
	am = cU
b4:
	hy = m.G1
	cW = 0
	if base.B2i32(hy == cW)|base.B2i32(cV == cW) != 0 {
		goto b5
	}
	cX = ak
b6:
	hB = m.G1
	if hB == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hL = m.G1
	if hL == 1 {
		e = aj
		f = Q
		g = 5
		goto a
	}
	ba = cZ
	goto an
bZ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(cT)))
	ho = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	ak = hn
	cU = ho
	goto b0
b8:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ak
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = am
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	cZ = 0
	goto z
b1:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cV = hv
	goto b2
b3:
	hx = m.G0
	al = hx - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	am = al
	goto b4
b5:
	m.StepsLeft = b - 1
	hz = Fn3065(m, 2, am)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto b8
	}
	cX = hz
	goto b6
b7:
	m.G0 = am + 16
	cZ = cX
	goto z
ao:
	m.StepsLeft = b
	return ba
aq:
	bc = 0
	hO = m.G1
	if hO == 2 {
		goto b9
	}
	i = D
	c0 = bc
	c1 = bc
ca:
	hW = m.G1
	if hW == 2 {
		goto cb
	}
	be = bc
cc:
	h3 = m.G1
	if h3 == 0 {
		goto cd
	}
	t = c0
	bf = c1
ce:
	h4 = m.G1
	if h4 == 0 {
		goto cf
	}
	bg = bf
cg:
	h7 = m.G1
	c5 = 0
	if base.B2i32(h7 == c5)|base.B2i32(be == c5) != 0 {
		goto ch
	}
	bh = bg
ci:
	ia = m.G1
	if ia == 0 {
		goto cj
	}
	an = i
	bi = t
ck:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(be == 1) != 0 {
		goto cl
	}
	c8 = an
cm:
	bj = c8
A:
	ih = m.G1
	if ih == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ir = m.G1
	if ir == 1 {
		e = D
		f = bb
		g = 6
		goto a
	}
	S = dd
	goto ar
b9:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 12
	hS = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(bd)))
	hU = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	i = hT
	c0 = hU
	c1 = hV
	goto ca
C:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dc
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = c9
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = db
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 12
	dd = 0
	goto B
cb:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	be = h2
	goto cc
cd:
	c2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	t = c2
	bf = base.B2i32(c2&1 == 0)
	goto ce
cf:
	if bf == 0 {
		goto co
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	c3 = h6 & 32
	if c3 != 0 {
		bj = i
		goto A
	}
	c4 = c3
cp:
	bg = c4
	goto cg
co:
	h5 = base.B2i32(t < 0)
	if t < 0 {
		c4 = h5
		goto cp
	}
	bj = i
	goto A
ch:
	m.StepsLeft = b - 1
	h8 = Fn5964(m, t)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		c9 = i
		da = t
		db = bg
		dc = 0
		goto C
	}
	bh = h8
	goto ci
cj:
	if i == 0 {
		goto D
	}
	if i&3 != 0 {
		goto D
	}
	R = i + 4
j:
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	ic = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = ic
	bi = ib
	goto ck
D:
	switch i {
	case 0:
		R = 18725124
		goto j
	default:
	case 2:
		goto cq
	case 6:
		goto cr
	}
	if i&1 != 0 {
		goto cs
	}
	c6 = 18726620
ct:
	R = c6
	goto j
cr:
	R = 18725120
	goto j
cq:
	R = 18725116
	goto j
cs:
	c6 = 18725052
	goto ct
cl:
	m.StepsLeft = b - 1
	ie = Fn6872(m, bi, bh, an)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	ig = m.G1
	if ig == c7 {
		c9 = an
		da = bi
		db = bh
		dc = c7
		goto C
	}
	c8 = ie
	goto cm
cn:
	dd = bj
	goto B
as:
	de = 0
	it = m.G1
	if it == 2 {
		goto cu
	}
	n = D
cv:
	iA = m.G1
	if iA == 2 {
		goto cw
	}
	bl = de
cx:
	iH = m.G1
	if iH != 0 {
		goto cy
	}
	df = n & 1
cz:
	iI = m.G1
	if iI == 0 {
		goto cA
	}
cB:
	iK = m.G1
	dh = 0
	if base.B2i32(iK == dh)|base.B2i32(bl == dh) != 0 {
		goto cC
	}
	ao = n
cD:
	iN = m.G1
	if iN == 0 {
		goto cE
	}
	bp = ao
cF:
	iO = m.G1
	if iO == 0 {
		goto cG
	}
	E = bp
k:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(bl == 1) != 0 {
		goto cH
	}
	dk = E
cI:
	iS = m.G1
	if iS == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i3 = m.G1
	if i3 == 1 {
		e = D
		f = S
		g = 7
		goto a
	}
	ap = F
	goto at
cu:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	n = iz
	goto cv
E:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dm
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dn = 4
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + dn
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dl
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + dn
	F = 0
	goto c
cw:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bl = iG
	goto cx
cy:
	df = de
	goto cz
cA:
	if df == 0 {
		goto cK
	}
	bm = int32(uint32(n) >> 31)
cL:
	if bm != 0 {
		E = bm
		goto k
	}
	F = 1
	goto c
r:
	goto cB
cM:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bn&1 != 0 {
		goto cN
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	bo = base.B2i32(iJ&32 == 0)
cO:
	if bo != 0 {
		E = bo
		goto k
	}
	F = 1
	goto c
cP:
	bm = base.B2i32(dg&8192 == 0)
	goto cL
cK:
	if n == 0 {
		goto r
	}
	if n&2 != 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	switch dg&31 - 4 {
	case 0:
		bp = n
		goto cF
	default:
		goto r
	case 6:
		goto cP
	case 11:
		goto cM
	}
cN:
	bo = int32(uint32(bn) >> 31)
	goto cO
cC:
	m.StepsLeft = b - 1
	iL = Fn5881(m, n)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		dl = n
		dm = 0
		goto E
	}
	ao = iL
	goto cD
cE:
	if ao != 0 {
		E = ao
		goto k
	}
	F = 1
	goto c
cG:
	nl = *(*float64)(unsafe.Add(a, uint32(bp+12)))
	di = base.F64_lt(nl, float64(0))
	if di != 0 {
		E = di
		goto k
	}
	F = 1
	goto c
cH:
	m.StepsLeft = b - 1
	iQ = Fn5888(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	dj = 1
	iR = m.G1
	if iR == dj {
		dl = E
		dm = dj
		goto E
	}
	dk = iQ
	goto cI
cJ:
	F = dk
	goto c
au:
	do = 0
	i5 = m.G1
	if i5 == 2 {
		goto cQ
	}
	aq = ap
	dq = do
cR:
	jc = m.G1
	if jc == 2 {
		goto cS
	}
	dr = do
cT:
	jj = m.G1
	if jj == 0 {
		goto cU
	}
	as = dq
cV:
	jl = m.G1
	ds = 0
	if base.B2i32(jl == ds)|base.B2i32(dr == ds) != 0 {
		goto cW
	}
	dt = aq
cX:
	jo = m.G1
	if jo == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jy = m.G1
	if jy == 1 {
		e = ap
		f = S
		g = 8
		goto a
	}
	bq = dv
	goto av
cQ:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 8
	i9 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(dp)))
	jb = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aq = ja
	dq = jb
	goto cR
cZ:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aq
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = as
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	dv = 0
	goto F
cS:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dr = ji
	goto cT
cU:
	jk = m.G0
	ar = jk - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	as = ar
	goto cV
cW:
	m.StepsLeft = b - 1
	jm = Fn3065(m, 2, as)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cZ
	}
	dt = jm
	goto cX
cY:
	m.G0 = as + 16
	dv = dt
	goto F
aw:
	m.StepsLeft = b
	return bq
ay:
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	q = jB&31 - 4
	goto az
aA:
	switch q {
	case 0:
		bC = q
		goto aE
	default:
		J = d
		aB = q
		goto o
	case 6:
	case 10:
		bV = q
		goto aK
	case 11:
		bK = q
		goto aH
	}
	goto aB
aC:
	br = 0
	jE = m.G1
	if jE == 2 {
		goto c0
	}
	G = d
	dx = br
	bt = br
c1:
	jM = m.G1
	if jM == 2 {
		goto c2
	}
	bu = br
c3:
	jT = m.G1
	if jT != 0 {
		goto c4
	}
	at = base.B2i32(G&1 == 0)
c5:
	jU = m.G1
	if jU == 0 {
		goto c6
	}
	bw = G
	bx = at
c7:
	jV = m.G1
	dB = 0
	if base.B2i32(jV == dB)|base.B2i32(bu == dB) != 0 {
		goto c8
	}
	by = bw
c9:
	jY = m.G1
	if jY == 0 {
		goto da
	}
	H = by
	dC = bx
db:
	jZ = m.G1
	if jZ == 0 {
		goto dc
	}
	I = dC
	bz = bt
dd:
	j0 = m.G1
	if j0 == 0 {
		goto de
	}
df:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(bu == 1) != 0 {
		goto dg
	}
	dE = I
dh:
	au = dE
s:
	j5 = m.G1
	if j5 == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kf = m.G1
	if kf == 1 {
		e = d
		f = q
		g = 9
		goto a
	}
	bB = av
	goto aD
c0:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	jK = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	G = jJ
	dx = jL
	bt = jK
	goto c1
G:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dI
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dF
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = dH
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 12
	av = 0
	goto l
c2:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	bu = jS
	goto c3
c4:
	at = dx
	goto c5
c6:
	if at != 0 {
		H = G
		dC = at
		goto db
	}
	dy = G >> 31
	bv = G>>1 ^ dy - dy
	dz = base.B2i32(1073741823 < uint32(bv))
	if dz != 0 {
		bw = bv
		bx = dz
		goto c7
	}
	dA = 1
	av = bv<<(uint(dA)%32) | dA
	goto l
c8:
	m.StepsLeft = b - 1
	jW = Fn3269(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		dF = bw
		dG = bx
		dH = bt
		dI = 0
		goto G
	}
	by = jW
	goto c9
da:
	av = by
	goto l
dc:
	I = 2
	bz = base.B2i32(H == 0)
	goto dd
de:
	if bz != 0 {
		au = I
		goto s
	}
	if H&2 != 0 {
		au = I
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if j1&31 != 10 {
		au = I
		goto s
	}
	goto df
dg:
	m.StepsLeft = b - 1
	j3 = Fn3339(m, H)
	a = m.M
	b = m.StepsLeft
	dD = 1
	j4 = m.G1
	if j4 == dD {
		dF = H
		dG = I
		dH = bz
		dI = dD
		goto G
	}
	dE = j3
	goto dh
di:
	av = au
	goto l
aF:
	bD = 0
	ki = m.G1
	if ki == 2 {
		goto dj
	}
	bE = d
	dJ = bD
	dK = bD
	ev = float64(0)
dk:
	kq = m.G1
	if kq == 2 {
		goto dl
	}
	bF = bD
dm:
	kx = m.G1
	if kx == 0 {
		goto dn
	}
	ax = bE
	ay = dJ
	bH = dK
	b5 = ev
do:
	kA = m.G1
	dM = 0
	if base.B2i32(kA == dM)|base.B2i32(bF == dM) != 0 {
		goto dp
	}
	r = ax
dq:
	kD = m.G1
	if kD == 0 {
		goto dr
	}
	bI = ay
ds:
	kE = m.G1
	if kE == 0 {
		goto dt
	}
du:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(bF == 1) != 0 {
		goto dv
	}
m:
	kI = m.G1
	if kI == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kS = m.G1
	if kS == 1 {
		e = d
		f = bC
		g = 10
		goto a
	}
	bJ = dR
	goto aG
dj:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 20
	km = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(aw)))
	nm = *(*float64)(unsafe.Add(a, uint32(aw)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bE = kn
	dJ = kp
	dK = ko
	ev = nm
	goto dk
I:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = dQ
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bH
	*(*float64)(unsafe.Add(a, uint32(az)+12)) = b5
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 20
	dR = 0
	goto H
dl:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	bF = kw
	goto dm
dn:
	ky = m.G0
	bG = ky - 16
	m.G0 = bG
	nn = *(*float64)(unsafe.Add(a, uint32(bE+12)))
	dL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dL
	kz = *(*int32)(unsafe.Add(a, _consts[43]))
	ax = dL
	ay = kz
	bH = bG
	b5 = nn
	goto do
dp:
	m.StepsLeft = b - 1
	kB = Fn4462(m, ax, ay, 4, 20)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		dO = ax
		dP = ay
		dQ = 0
		goto I
	}
	r = kB
	goto dq
dr:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = base.F64_abs(b5)
	bI = base.B2i32(r == 0)
	goto ds
dt:
	if bI != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if kF&8 != 0 {
		goto m
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn8431(m, r)
	a = m.M
	b = m.StepsLeft
	dN = 1
	kH = m.G1
	if kH == dN {
		dO = r
		dP = bI
		dQ = dN
		goto I
	}
	goto m
dw:
	m.G0 = bH + 16
	dR = r
	goto H
aI:
	bL = 0
	kV = m.G1
	if kV == 2 {
		goto dx
	}
	j = d
	dS = bL
	dT = bL
dy:
	k3 = m.G1
	if k3 == 2 {
		goto dz
	}
	bN = bL
dA:
	la = m.G1
	if la == 0 {
		goto dB
	}
	u = dS
	bO = dT
dC:
	lb = m.G1
	if lb == 0 {
		goto dD
	}
	bP = bO
dE:
	le = m.G1
	dX = 0
	if base.B2i32(le == dX)|base.B2i32(bN == dX) != 0 {
		goto dF
	}
	bQ = bP
dG:
	lh = m.G1
	if lh == 0 {
		goto dH
	}
	aA = j
	bR = u
dI:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(bN == 1) != 0 {
		goto dJ
	}
	d0 = aA
dK:
	bS = d0
J:
	ln = m.G1
	if ln == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lx = m.G1
	if lx == 1 {
		e = d
		f = bK
		g = 11
		goto a
	}
	bU = d5
	goto aJ
dx:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	j = k0
	dS = k1
	dT = k2
	goto dy
L:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = d4
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = d1
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = d3
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 12
	d5 = 0
	goto K
dz:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	bN = k9
	goto dA
dB:
	dU = *(*int32)(unsafe.Add(a, uint32(j+12)))
	u = dU
	bO = base.B2i32(dU&1 == 0)
	goto dC
dD:
	if bO == 0 {
		goto dM
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	dV = ld & 32
	if dV != 0 {
		bS = j
		goto J
	}
	dW = dV
dN:
	bP = dW
	goto dE
dM:
	lc = base.B2i32(u < 0)
	if u < 0 {
		dW = lc
		goto dN
	}
	bS = j
	goto J
dF:
	m.StepsLeft = b - 1
	lf = Fn5964(m, u)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		d1 = j
		d2 = u
		d3 = bP
		d4 = 0
		goto L
	}
	bQ = lf
	goto dG
dH:
	if j == 0 {
		goto M
	}
	if j&3 != 0 {
		goto M
	}
	T = j + 4
n:
	li = *(*int32)(unsafe.Add(a, uint32(T)))
	lj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aA = lj
	bR = li
	goto dI
M:
	switch j {
	case 0:
		T = 18725124
		goto n
	default:
	case 2:
		goto dO
	case 6:
		goto dP
	}
	if j&1 != 0 {
		goto dQ
	}
	dY = 18726620
dR:
	T = dY
	goto n
dP:
	T = 18725120
	goto n
dO:
	T = 18725116
	goto n
dQ:
	dY = 18725052
	goto dR
dJ:
	m.StepsLeft = b - 1
	ll = Fn6872(m, bR, bQ, aA)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	lm = m.G1
	if lm == dZ {
		d1 = aA
		d2 = bR
		d3 = bQ
		d4 = dZ
		goto L
	}
	d0 = ll
	goto dK
dL:
	d5 = bS
	goto K
aL:
	m.StepsLeft = b - 1
	lA = Fn3508(m, d)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		e = d
		f = bV
		g = 12
		goto a
	}
	bW = lA
	goto aM
aN:
	lE = *(*int32)(unsafe.Add(a, _consts[41]))
	aC = lE
	goto aO
aP:
	d6 = 0
	m.StepsLeft = b - 1
	lG = Fn8625(m, J, aC, d6, d6)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		e = J
		f = aC
		g = 13
		goto a
	}
	d7 = lG
	goto aQ
aR:
	d8 = 0
	lJ = m.G1
	if lJ == 2 {
		goto dS
	}
	k = v
	ea = d8
dT:
	lQ = m.G1
	if lQ == 2 {
		goto dU
	}
	K = d8
dV:
	lX = m.G1
	if lX != 0 {
		goto dW
	}
	bX = k & 1
dX:
	lY = m.G1
	if bX|lY == 0 {
		goto dY
	}
	bY = bX
dZ:
	l1 = m.G1
	ee = 0
	if base.B2i32(l1 == ee)|base.B2i32(K == ee) != 0 {
		goto d0
	}
	bZ = k
d1:
	l4 = m.G1
	if l4 == 0 {
		goto d2
	}
	s = bZ
	ef = bY
d3:
	l5 = m.G1
	if l5 == 0 {
		goto d4
	}
	L = ef
d5:
	l7 = m.G1
	if l7 == 0 {
		goto d6
	}
d7:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(K == 1) != 0 {
		goto d8
	}
	b0 = s
d9:
	mb = m.G1
	if mb == 0 {
		goto ea
	}
	aD = b0
eb:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(K == 2) != 0 {
		goto ec
	}
	b1 = aD
ed:
	mf = m.G1
	if mf == 0 {
		goto ee
	}
	aE = b1
ef:
	mg = m.G1
	if mg == 0 {
		goto eg
	}
	aF = aE
	aG = L
eh:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(K == 3) != 0 {
		goto ei
	}
	b2 = aF
ej:
	mm = m.G1
	if mm == 0 {
		goto ek
	}
	N = b2
	aH = aG
t:
	mn = m.G1
	if mn == 0 {
		goto el
	}
	b3 = aH
em:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(K == 4) != 0 {
		goto en
	}
	ei = N
eo:
	ms = m.G1
	if ms == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	mC = m.G1
	if mC == 1 {
		e = v
		f = w
		g = 14
		goto a
	}
	aI = O
	goto aS
dS:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 8
	lN = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(d9)))
	lP = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	k = lO
	ea = lP
	goto dT
e:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = W
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = U
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = V
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 8
	O = 0
	goto d
dU:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	K = lW
	goto dV
dW:
	bX = ea
	goto dX
dY:
	lZ = base.B2i32(k == 0)
	if k == 0 {
		N = k
		aH = lZ
		goto t
	}
	eb = k & 2
	if eb != 0 {
		N = k
		aH = eb
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	ed = base.B2i32(ec&31 != 10)
	if ec&31 != 10 {
		s = k
		ef = ed
		goto d3
	}
	bY = ed
	goto dZ
d0:
	m.StepsLeft = b - 1
	l2 = Fn3516(m, k)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		U = k
		V = bY
		W = 0
		goto e
	}
	bZ = l2
	goto d1
d2:
	O = bZ
	goto d
d4:
	l6 = *(*int32)(unsafe.Add(a, uint32(s)))
	L = l6&31 - 4
	goto d5
d6:
	switch L {
	case 0:
	default:
		N = s
		aH = L
		goto t
	case 10:
		aE = s
		goto ef
	case 11:
		aD = s
		goto eb
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	l9 = Fn3517(m, s)
	a = m.M
	b = m.StepsLeft
	eg = 1
	ma = m.G1
	if ma == eg {
		U = s
		V = L
		W = eg
		goto e
	}
	b0 = l9
	goto d9
ea:
	O = b0
	goto d
ec:
	m.StepsLeft = b - 1
	md = Fn3516(m, aD)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		U = aD
		V = L
		W = 2
		goto e
	}
	b1 = md
	goto ed
ee:
	O = b1
	goto d
eg:
	mh = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	mi = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aF = mi
	aG = mh
	goto eh
ei:
	m.StepsLeft = b - 1
	mk = Fn5830(m, aG, aF)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		U = aF
		V = aG
		W = 3
		goto e
	}
	b2 = mk
	goto ej
ek:
	O = b2
	goto d
el:
	mo = *(*int32)(unsafe.Add(a, _consts[42]))
	b3 = mo
	goto em
en:
	eh = 0
	m.StepsLeft = b - 1
	mq = Fn8625(m, N, b3, eh, eh)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		U = N
		V = b3
		W = 4
		goto e
	}
	ei = mq
	goto eo
ep:
	O = ei
	goto d
aT:
	ek = 0
	mE = m.G1
	if mE == 2 {
		goto eq
	}
	aJ = aI
	em = ek
er:
	mL = m.G1
	if mL == 2 {
		goto es
	}
	en = ek
et:
	mS = m.G1
	if mS == 0 {
		goto eu
	}
	aL = em
ev:
	mU = m.G1
	eo = 0
	if base.B2i32(mU == eo)|base.B2i32(en == eo) != 0 {
		goto ew
	}
	ep = aJ
ex:
	mX = m.G1
	if mX == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m7 = m.G1
	if m7 == 1 {
		e = aI
		f = w
		g = 15
		goto a
	}
	es = er
	goto aU
eq:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 8
	mI = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(el)))
	mK = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aJ = mJ
	em = mK
	goto er
ez:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aJ
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = aL
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 8
	er = 0
	goto N
es:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	en = mR
	goto et
eu:
	mT = m.G0
	aK = mT - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = w
	aL = aK
	goto ev
ew:
	m.StepsLeft = b - 1
	mV = Fn3065(m, 2, aL)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto ez
	}
	ep = mV
	goto ex
ey:
	m.G0 = aL + 16
	er = ep
	goto N
aV:
	m.StepsLeft = b
	return es
}
func Fn3838(m *base.Module, l0 int32) {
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
	as = *(*int32)(unsafe.Add(a, _consts[9]))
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
	bq = Fn4448(m, ab)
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
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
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
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn4513(m, y, z)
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
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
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
	Fn4513(m, D, C)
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
	Fn4513(m, d, F)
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
	Fn4513(m, d, G)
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
	Fn8874(m, d, H)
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
	Fn4515(m, d, I)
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
	Fn4517(m, af, O)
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
	Fn4517(m, aj, T)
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
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bu, bv, bw, bx, by, u, bz, bA, bB, bC, bD, bE, bF, bG, H int32
	var B, am, an, aT, S, T, U, bH, bI, bJ, bK, bL, bM, bN, f, bO int32
	var V, bP, bQ, bR, ao, W, bS, aU, ap, bT, bU, bV, bW, bX, aq, bY int32
	var bZ, b0, c, aV, aW, b1, b2, b3, b4, b5, b6, b7, X, b8, b9, aX int32
	var Y, I, ca, Z, cb, ar, cc, aY, cd, as, at, ce, aZ, cf, cg, aa int32
	var ch, ab, ci, cj, a0, ck, a1, ac, au, cl, av, a2, cm, cn, aw, co int32
	var cp, cq, ax, ay, az, cr, cs, ct, cu, cv, cw, aA, cx, cy, cz, a3 int32
	var cA, a4, cB, a5, C, D, E, a6, cC, cD, ad, cE, cF, a7, cG, J int32
	var cH, a8, cI, a9, aB, ba, cJ, cK, cL, ae, i, j, cM, aC, cN, cO int32
	var cP, cQ, cR, K, cS, cT, cU, cV, cW, aD, aE, af, bb, bc, cX, cY int32
	var cZ, c0, c1, c2, c3, bd, c4, c5, aF, be, c6, c7, c8, aG, aH, c9 int32
	var bf, da, db, bg, dc, dd, de, df, dg, dh, di, L, dj, dk, dl, bh int32
	var dm, d, dn, aI, do, dp, aJ, w, g, dq, dr, ds, e, dt, du, bi int32
	var aK, bj, dv, dw, x, dx, dy, bk, bl, F, aL, h, dz, ag, aM, aN int32
	var dA, dB, dC, N, dD, dE, y, dF, z, G, dG, bm, dH, dI, dJ, dK int32
	var dL, dM, dN, bn, dO, dP, dQ, dR, dS, dT, dU, bo, dV, dW, ah, dX int32
	var bp, bq, dY, dZ, br, d0, d1, d2, d3, d4, d5, bs, d6, d7, d8, d9 int32
	var ea, bt, eb, k, ec, ed, ee, ai, aj, ak, al, ef, O, P, Q, R int32
	var eg, eh, ei, aO, aP, aQ, aR, ej, ek, aS, el, em, en, l, n, o int32
	var p, q, r, s, t, eo, ep, eq, er, es, et, v, eu, ev, ew int32
	A = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	H = l0
	B = l1
	am = l2
	an = A
	aT = A
	S = A
	T = A
	U = A
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	f = A
n:
	bO = m.G1
	if bO != 0 {
		goto o
	}
	V = base.B2i32(0 < H)
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	ao = H
	W = V
r:
	bS = m.G1
	aU = 0
	if base.B2i32(bS == aU)|base.B2i32(f == aU) != 0 {
		goto s
	}
	a4 = an
t:
	cB = m.G1
	if cB != 0 {
		goto u
	}
	a5 = B + 4
v:
	C = ao
	D = a5
	E = a4
	a6 = W
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	ad = a6
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	J = S
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	ae = ad
	i = T
	j = U
C:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	d = E
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	w = ae
	g = J
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	e = C
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	x = D
K:
	dx = m.G1
	if dx == 0 {
		goto L
	}
	F = x
	aL = d
	h = w
M:
	dz = m.G1
	if dz == 0 {
		goto N
	}
	aN = aL
O:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	dC = m.G1
	if dC == 0 {
		goto R
	}
	N = aN
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	z = F
	G = g
U:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	k = N
W:
	ec = m.G1
	if ec == 0 {
		goto X
	}
Y:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	ai = z
	aj = k
	ak = h
	al = G
b:
	ef = m.G1
	if ef == 0 {
		goto ab
	}
	O = ai
	P = aj
	Q = ak
	R = al
c:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	ei = m.G1
	if ei == 0 {
		goto ae
	}
	aO = O
	aP = P
	aQ = Q
	aR = R
f:
	ej = m.G1
	if ej == 0 {
		goto af
	}
	aS = e
ag:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	en = m.G1
	if en == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 32
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = bz
	B = bG
	am = bA
	an = bB
	aT = bC
	S = bD
	T = bE
	U = bF
	goto l
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = t
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 32
	m.StepsLeft = b
	return 0
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	f = bN
	goto n
o:
	V = aT
	goto p
q:
	if V != 0 {
		bR = *(*int32)(unsafe.Add(a, uint32(B)))
		ao = H - 1
		W = bR
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[47]))
	C = H
	D = B
	E = bQ
	a6 = V
	goto w
s:
	ap = 0
	bT = m.G1
	if bT == 2 {
		goto ak
	}
	c = W
	aV = ap
	aW = ap
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	X = ap
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	Y = aV
	I = aW
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	Z = Y
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	at = Z
at:
	ce = m.G1
	aZ = 0
	if base.B2i32(ce == aZ)|base.B2i32(X == aZ) != 0 {
		goto au
	}
	aa = at
av:
	ch = m.G1
	if base.B2i32(ch == 0)&base.B2i32(aa == 2) != 0 {
		av = c
		a2 = aa
		goto aw
	}
	ab = aa
ax:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(X == 1) != 0 {
		goto ay
	}
	a1 = c
az:
	ac = a1
	au = ab
g:
	cl = m.G1
	if cl == 0 {
		goto aA
	}
	av = ac
	a2 = au
aw:
	cm = m.G1
	if cm == 0 {
		goto aB
	}
	aw = av
aC:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(X == 2) != 0 {
		goto aD
	}
aE:
	cq = m.G1
	if cq == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cA = m.G1
	if cA == 1 {
		l = ao
		n = B
		o = an
		p = W
		q = S
		r = T
		s = U
		t = 0
		goto a
	}
	a4 = a3
	goto t
ak:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c = bY
	aV = b0
	aW = bZ
	goto al
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = az
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = I
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	a3 = 0
	goto h
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	X = b7
	goto an
ao:
	b9 = m.G0
	aX = b9 - 16
	m.G0 = aX
	Y = base.B2i32(c&255 == 14)
	I = aX
	goto ap
aq:
	if Y != 0 {
		ac = c
		au = Y
		goto g
	}
	Z = base.B2i32(c == 0)
	goto ar
as:
	if Z != 0 {
		as = Z
		goto e
	}
	ar = c & 3
	if ar != 0 {
		as = ar
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc&31 == 20 {
		ac = c
		au = ar
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		as = cd
		goto e
	}
	ab = c
	goto ax
e:
	at = as
	goto at
au:
	m.StepsLeft = b - 1
	cf = Fn6096(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ax = c
		ay = at
		az = 0
		goto d
	}
	aa = cf
	goto av
ay:
	m.StepsLeft = b - 1
	cj = Fn7944(m, ab)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ck = m.G1
	if ck == a0 {
		ax = c
		ay = ab
		az = a0
		goto d
	}
	a1 = cj
	goto az
aA:
	m.G0 = I + 16
	a3 = ac
	goto h
aB:
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	cn = *(*int32)(unsafe.Add(a, _consts[48]))
	aw = cn
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16860708, I)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ax = aw
		ay = a2
		az = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a5 = B
	goto v
x:
	cD = *(*int32)(unsafe.Add(a, _consts[49]))
	ad = cD
	goto y
z:
	m.StepsLeft = b - 1
	cF = Fn4760(m, ad, E)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cG = m.G1
	if cG == a7 {
		l = C
		n = D
		o = E
		p = ad
		q = S
		r = T
		s = U
		t = a7
		goto a
	}
	J = cF
	goto A
B:
	if J&-3 != 0 {
		goto aG
	}
	a8 = E
aH:
	cI = m.G0
	a9 = 16
	aB = cI - a9
	m.G0 = aB
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ba
	cJ = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cK = Fn8587(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + a9
	cL = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = cL
	i = a8
	j = cK
	goto C
aG:
	a8 = J
	goto aH
D:
	aC = 0
	cN = m.G1
	if cN == 2 {
		goto aI
	}
	aD = ae
	aE = 48
	af = 17966032
	bb = aC
	bc = aC
aJ:
	cX = m.G1
	if cX == 2 {
		goto aK
	}
	bd = aC
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
	aG = bb
	aH = bc
aN:
	c9 = m.G1
	bf = 0
	if base.B2i32(c9 == bf)|base.B2i32(bd == bf) != 0 {
		goto aO
	}
	bg = af
aP:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dm = m.G1
	if dm == 1 {
		l = C
		n = D
		o = E
		p = ae
		q = J
		r = i
		s = j
		t = 2
		goto a
	}
	d = bh
	goto E
aI:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aD = cS
	aE = cT
	af = cU
	bb = cW
	bc = cV
	goto aJ
aR:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	bh = 0
	goto i
aK:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bd = c3
	goto aL
aM:
	c5 = m.G0
	aF = c5 - 16
	m.G0 = aF
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = be
	c6 = *(*int32)(unsafe.Add(a, uint32(be+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+328)))
	aG = c8
	aH = aF
	goto aN
aO:
	m.StepsLeft = b - 1
	da = Fn4474(m, aG, aD, aE, af)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aR
	}
	bg = da
	goto aP
aQ:
	m.G0 = aH + 16
	bh = bg
	goto i
F:
	aI = d + 20
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if do&1 == 0 {
		goto aS
	}
	aJ = aI
aT:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 10
	w = aJ
	g = aI
	goto G
aS:
	dp = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dp
	goto aT
H:
	m.StepsLeft = b - 1
	dr = Fn3845(m, d, am, i, C, D, 0, 2, j)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = C
		n = D
		o = d
		p = w
		q = g
		r = i
		s = j
		t = 3
		goto a
	}
	e = dr
	goto I
J:
	du = m.G0
	bi = 16
	aK = du - bi
	m.G0 = aK
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bj
	dv = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	dw = Fn8588(m, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bi
	x = base.B2i32(base.B2i32(dw != 0) == 0)
	goto K
L:
	if x != 0 {
		ai = x
		aj = d
		ak = w
		al = g
		goto b
	}
	if e == 0 {
		O = x
		P = d
		Q = w
		R = g
		goto c
	}
	if e&3 != 0 {
		O = x
		P = d
		Q = w
		R = g
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if dy&31 != 12 {
		O = x
		P = d
		Q = w
		R = g
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bl = bk & -2
	F = bk
	aL = bl
	h = bl
	goto M
N:
	ag = aL
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 17966032 {
		N = ag
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aM != 0 {
		ag = aM
		goto aU
	}
	aN = aM
	goto O
P:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17966032)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		l = e
		n = F
		o = aN
		p = h
		q = g
		r = i
		s = j
		t = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if F&1 == 0 {
		goto aV
	}
	y = g
aW:
	if y == 0 {
		aO = F
		aP = N
		aQ = h
		aR = y
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF == 10 {
		aO = F
		aP = N
		aQ = h
		aR = y
		goto f
	}
	z = y + 32
	G = y
	goto U
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	y = dE
	goto aW
V:
	bm = 0
	dH = m.G1
	if dH == 2 {
		goto aX
	}
	bn = bm
aY:
	dO = m.G1
	if dO == 2 {
		goto aZ
	}
	bo = bm
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	ah = bn
a2:
	dX = m.G1
	bp = 0
	if base.B2i32(dX == bp)|base.B2i32(bo == bp) != 0 {
		goto a3
	}
	br = ah
a4:
	d0 = m.G1
	if d0 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eb = m.G1
	if eb == 1 {
		l = e
		n = z
		o = N
		p = h
		q = G
		r = i
		s = j
		t = 5
		goto a
	}
	k = bt
	goto W
aX:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bn = dN
	goto aY
a6:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bq
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + bs
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ah
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bs
	bt = 0
	goto j
aZ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bo = dU
	goto a0
a1:
	dW = *(*int32)(unsafe.Add(a, _consts[51]))
	ah = dW
	goto a2
a3:
	bq = 0
	m.StepsLeft = b - 1
	dY = Fn6416(m, ah, bq)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a6
	}
	br = dY
	goto a4
a5:
	bt = br
	goto j
X:
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	if k == 0 {
		ai = z
		aj = k
		ak = h
		al = G
		goto b
	}
	if k&3 != 0 {
		ai = z
		aj = k
		ak = h
		al = G
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4467(m, e, k)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		l = e
		n = z
		o = k
		p = h
		q = G
		r = i
		s = j
		t = 6
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return e
ac:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16823649)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = e
		n = O
		o = P
		p = Q
		q = R
		r = i
		s = j
		t = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ek = *(*int32)(unsafe.Add(a, _consts[19]))
	aS = ek
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3993(m, aS, 16823612, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		l = aS
		n = aO
		o = aP
		p = aQ
		q = aR
		r = i
		s = j
		t = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, h, bn, bo, bp, bq, br, bs, bt, bu, c int32
	var p, D, E, y, aB, aC, z, bv, bw, bx, by, bz, bA, bB, d, bC int32
	var bD, aD, u, q, bE, bF, aE, aF, ac, F, G, bG, H, ad, ae, bH int32
	var aG, bI, bJ, aH, bK, aI, bL, af, aJ, bM, ag, aK, bN, aL, e, A int32
	var I, f, bO, J, bP, ah, bQ, bR, bS, bT, bU, K, bV, bW, bX, bY int32
	var L, ai, aj, ak, bZ, b0, b1, b2, b3, b4, b5, b6, aM, aN, b7, b8 int32
	var aO, b9, ca, cb, cc, cd, ce, cf, N, cg, ch, ci, aP, aQ, cj, aR int32
	var ck, al, cl, aS, aT, cm, O, cn, aU, am, co, cp, cq, cr, cs, P int32
	var ct, cu, cv, cw, r, Q, aV, an, cx, cy, cz, cA, cB, cC, cD, ao int32
	var cE, cF, R, cG, aW, cH, cI, g, cJ, ap, cK, cL, aX, cM, cN, aY int32
	var cO, aZ, a0, a1, cP, cQ, cR, cS, cT, cU, S, cV, cW, cX, aq, cY int32
	var s, cZ, T, c0, ar, as, c1, c2, at, c3, au, c4, a2, a3, a4, av int32
	var v, c5, c6, a5, c7, c8, c9, a6, U, da, V, w, a7, db, dc, aw int32
	var dd, de, df, dg, dh, ax, di, dj, dk, B, a8, a9, dl, dm, dn, do int32
	var dp, dq, dr, ba, ds, bb, dt, W, X, du, bc, ay, dv, dw, t, dx int32
	var az, bd, dy, be, bf, dz, dA, dB, dC, dD, dE, aA, dF, dG, dH, bg int32
	var dI, bh, Y, dJ, dK, dL, C, Z, aa, ab, dM, dN, dO, i, j, k int32
	var l, n, dP, dQ, dR, dS, dT, dU, o, dV, dW, dX int32
	x = 0
	bi = m.G1
	if bi == 2 {
		goto i
	}
	c = l0
	p = l1
	D = l2
	E = l3
	y = x
	aB = x
	aC = x
	z = x
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	d = x
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	u = aB
	q = aC
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	ac = y
	F = u
	G = z
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	ae = ac
r:
	bH = m.G1
	aG = 0
	if base.B2i32(bH == aG)|base.B2i32(d == aG) != 0 {
		goto s
	}
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	aH = ae
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	e = c
	A = aH
	I = F
	f = G
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	J = I
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	aR = J
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aT = aR
D:
	cm = m.G1
	if cm != 0 {
		goto E
	}
	O = q + 8
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	s = A
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	T = O
J:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	as = T
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	at = as
e:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	a3 = s
	a4 = at
P:
	av = a3
	v = a4
Q:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto R
	}
	a5 = base.B2i32(e&1 == 0)
S:
	if c5|a5 != 0 {
		goto T
	}
	U = e >> 1
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	V = U
	w = av
W:
	a7 = 1
	db = m.G1
	if db|V == 0 {
		Y = w<<(uint(a7)%32) | a7
		goto X
	}
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	bh = V
Z:
	Y = bh
X:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
	C = Y
	Z = w
	aa = v
	ab = f
b:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 32
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bn
	p = bu
	D = bo
	E = bp
	y = bq
	aB = br
	aC = bs
	z = bt
	goto j
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = n
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = l
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 32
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
	d = bB
	goto l
m:
	bD = m.G0
	aD = bD - 16
	m.G0 = aD
	u = base.B2i32(c == 0)
	q = aD
	goto n
o:
	if u != 0 {
		C = c
		Z = y
		aa = u
		ab = z
		goto b
	}
	if c&3 != 0 {
		C = c
		Z = y
		aa = u
		ab = z
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if bF&31 != 12 {
		C = c
		Z = y
		aa = u
		ab = z
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	ac = aF
	F = aF
	G = aE
	goto p
q:
	H = ac
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17966328 {
		aH = H
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ad != 0 {
		H = ad
		goto ag
	}
	ae = ad
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, F, 17966328)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		i = c
		j = ae
		k = F
		l = G
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aI = c + 20
	if G&1 == 0 {
		goto ah
	}
	af = aI
ai:
	m.StepsLeft = b - 1
	aJ = Fn3087(m, D, E)
	a = m.M
	b = m.StepsLeft
	if aJ == 2 {
		goto aj
	}
	ag = aJ
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ag
	aK = p + 8
	bN = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bN
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	A = aL
	I = base.B2i32(aL == 0)
	f = aK
	goto x
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	af = bL
	goto ai
aj:
	bM = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = bM
	goto ak
y:
	if I != 0 {
		aT = I
		goto D
	}
	J = q + 8
	goto z
A:
	ah = 2
	bQ = m.G1
	if bQ == ah {
		goto al
	}
	L = A
	ai = ah
	aj = J
	ak = ah
am:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto an
	}
	aM = 0
ao:
	if base.B2i32(bZ == 0)|base.B2i32(aM == 0) != 0 {
		goto ap
	}
	aO = L
aq:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = 1
	cj = m.G1
	if cj == aQ {
		i = e
		j = A
		k = J
		l = f
		n = aQ
		goto a
	}
	aR = aP
	goto B
al:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bV
	ai = bW
	aj = bX
	ak = bY
	goto am
as:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ak
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aP = 0
	goto f
an:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aM = b6
	goto ao
ap:
	aN = 0
	m.StepsLeft = b - 1
	b7 = Fn6421(m, L, ai, aj, ak, aN)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto as
	}
	aO = b7
	goto aq
ar:
	aP = aO
	goto f
C:
	al = p + 12
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	aS = cl & -3
	*(*int32)(unsafe.Add(a, uint32(al))) = aS
	av = al
	v = aS
	goto Q
E:
	O = aT
	goto F
G:
	aU = 2
	am = 0
	co = m.G1
	if co == aU {
		goto at
	}
	r = aU
	Q = O
	aV = am
	an = am
au:
	cx = m.G1
	if cx == 2 {
		goto av
	}
	ao = am
aw:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
	R = aV
ay:
	cG = m.G1
	aW = 0
	if base.B2i32(cG == aW)|base.B2i32(ao == aW) != 0 {
		goto az
	}
	g = R
aA:
	cJ = m.G1
	if cJ != 0 {
		goto aB
	}
	ap = base.B2i32(r <= 0)
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
aE:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ao == 1) != 0 {
		goto aF
	}
aG:
	cN = m.G1
	if cN == 0 {
		goto aH
	}
c:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		i = e
		j = A
		k = O
		l = f
		n = 2
		goto a
	}
	s = aq
	goto H
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	cu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = ct
	Q = cw
	aV = cu
	an = cv
	goto au
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a1
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aq = 0
	goto d
av:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ao = cD
	goto aw
ax:
	cF = *(*int32)(unsafe.Add(a, _consts[52]))
	R = cF
	goto ay
az:
	m.StepsLeft = b - 1
	cH = Fn3063(m, R, r)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aZ = R
		a0 = an
		a1 = 0
		goto g
	}
	g = cH
	goto aA
aB:
	ap = an
	goto aC
aD:
	if ap != 0 {
		goto c
	}
	if Q == 0 {
		goto c
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3067(m, g, 0, r, Q, g)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cM = m.G1
	if cM == aX {
		aZ = g
		a0 = ap
		a1 = aX
		goto g
	}
	goto aG
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY&-4161537 | r<<15
	aq = g
	goto d
aI:
	aq = g
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	T = base.B2i32(s == 0)
	goto J
K:
	if T != 0 {
		at = T
		goto e
	}
	ar = s & 3
	if ar != 0 {
		at = ar
		goto e
	}
	as = ar
	goto L
M:
	m.StepsLeft = b - 1
	Fn4467(m, p, s)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = e
		j = s
		k = as
		l = f
		n = 3
		goto a
	}
	goto N
O:
	au = p + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	a2 = c4 | 2
	*(*int32)(unsafe.Add(a, uint32(au))) = a2
	a3 = au
	a4 = a2
	goto P
R:
	a5 = v
	goto S
T:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 4) != 0 {
		goto aJ
	}
	a6 = e
aK:
	U = a6
	goto U
aJ:
	m.StepsLeft = b - 1
	c8 = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = e
		j = av
		k = v
		l = f
		n = 4
		goto a
	}
	a6 = c8
	goto aK
V:
	V = base.B2i32(U+1073741825 < 0)
	w = U + 1
	goto W
Y:
	aw = 0
	dd = m.G1
	if dd == 2 {
		goto aL
	}
	B = w
	a8 = aw
	a9 = aw
aM:
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	ba = aw
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
	W = a8
	X = a9
aQ:
	du = m.G1
	bc = 0
	if base.B2i32(du == bc)|base.B2i32(ba == bc) != 0 {
		goto aR
	}
	t = W
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dI = m.G1
	if dI == 1 {
		i = V
		j = w
		k = v
		l = f
		n = 5
		goto a
	}
	bh = bg
	goto Z
aL:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	dj = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	B = di
	a8 = dj
	a9 = dk
	goto aM
aU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = X
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bg = 0
	goto h
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ba = dr
	goto aO
aP:
	bb = B >> 31
	dt = *(*int32)(unsafe.Add(a, _consts[40]))
	W = dt
	X = bb ^ B - bb
	goto aQ
aR:
	ay = 1
	m.StepsLeft = b - 1
	dv = Fn3252(m, W, ay, ay)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == ay {
		goto aU
	}
	t = dv
	goto aS
aT:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if az&16384 != 0 {
		goto aV
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = X
	be = az
	bf = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bf
	if B < 0 {
		goto aX
	}
aY:
	bg = t
	goto h
aV:
	bd = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	be = bd
	bf = X
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(t))) = be & -8193
	goto aY
aa:
	m.StepsLeft = b - 1
	Fn3075(m, D, E, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = Y
		j = w
		k = v
		l = f
		n = 6
		goto a
	}
	goto ab
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return p
ad:
	m.StepsLeft = b - 1
	Fn4020(m, C, 16778307)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = C
		j = Z
		k = aa
		l = ab
		n = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4161(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, y, z, A, B, h, C, D, E, c, o, p, F, G, H int32
	var I, J, K, L, i, N, O, q, j, d, P, Q, e, R, r, S int32
	var T, k, U, V, f, W, s, X, Y, l, Z, t, u, v, w, aa int32
	var ab, ac, ad, ae, af, n, ag, ah, ai int32
	g = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
	o = g
	p = g
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	i = g
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	j = o
	d = p
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	e = j
j:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(i == r) != 0 {
		goto k
	}
	k = e
l:
	U = m.G1
	if U == 0 {
		goto m
	}
	f = c
n:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	l = f
a:
	Z = m.G1
	if Z == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = C
	o = E
	p = D
	goto d
b:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = w
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	m.StepsLeft = b
	return
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	i = L
	goto f
g:
	O = m.G0
	q = O - 16
	m.G0 = q
	j = base.B2i32(c == 2)
	d = q
	goto h
i:
	if j != 0 {
		l = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Q
	goto j
k:
	m.StepsLeft = b - 1
	S = Fn6075(m, c, e)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		u = c
		v = e
		w = 0
		goto b
	}
	k = S
	goto l
m:
	if k != 0 {
		l = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[48]))
	f = V
	goto n
o:
	m.StepsLeft = b - 1
	Fn3993(m, f, 16986983, 0)
	a = m.M
	b = m.StepsLeft
	s = 1
	X = m.G1
	if X == s {
		u = f
		v = k
		w = s
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(t+76))) = l
	m.G0 = d + 16
	goto s
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bA, bB, bC, bD, bE, w, bF, bG, bH, bI, c, j, aM, aN, bJ int32
	var bK, bL, bM, bN, bO, bP, d, bQ, bR, x, bS, y, bT, aO, bU, bV int32
	var V, bW, aP, z, e, aQ, W, X, aR, aS, bX, bY, bZ, Y, b0, Z int32
	var aa, b1, b2, ab, b3, aT, A, B, b4, ac, b5, aU, p, C, b6, b7 int32
	var ad, b8, aV, b9, D, ae, aW, af, aX, ca, ag, aY, aZ, ah, cb, q int32
	var l, cc, a0, a1, ai, cd, a2, aj, ce, cf, cg, ch, ci, ak, cj, ck int32
	var cl, E, a3, a4, cm, cn, co, cp, cq, cr, cs, a5, ct, cu, al, am int32
	var an, cv, a6, cw, cx, a7, cy, cz, cA, cB, cC, cD, cE, ao, cF, cG int32
	var cH, a8, cI, ap, cJ, a9, F, cK, G, cL, cM, cN, cO, cP, r, cQ int32
	var cR, cS, cT, cU, s, n, ba, bb, aq, cV, cW, cX, cY, cZ, c0, c1 int32
	var H, c2, c3, bc, c4, c5, ar, k, c6, I, c7, bd, c8, c9, J, da int32
	var db, K, dc, dd, be, de, as, df, dg, dh, at, au, av, di, bf, dj int32
	var dk, dl, aw, ax, ay, az, aA, dm, dn, do, dp, dq, dr, t, ds, dt int32
	var du, bg, dv, aB, dw, o, dx, dy, dz, dA, dB, bh, dC, dD, bi, bj int32
	var dE, dF, dG, dH, dI, dJ, dK, bk, dL, dM, aC, L, dN, dO, bl, bm int32
	var bn, N, aD, bo, bp, dP, aE, bq, dQ, br, aF, aG, dR, bs, bt, dS int32
	var dT, O, dU, dV, dW, dX, dY, dZ, d0, bu, d1, d2, d3, bv, d4, P int32
	var d5, bw, Q, d6, aH, aI, d7, d8, d9, R, ea, eb, ec, aJ, ed, ee int32
	var S, ef, eg, eh, bx, aK, ei, ej, T, ek, el, em, u, v, en, eo int32
	var ep, by, bz, eq, er, aL, es, et, eu, f, g, h, ev, ew, ex, ey int32
	var ez, eA, U, eB, eC, eD int32
	_, _ = bS, dj
	i = 0
	bA = m.G1
	if bA == 2 {
		goto m
	}
	c = l0
	j = l1
	aM = i
	aN = i
n:
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	d = i
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	z = aM
	e = aN
	aQ = i
	W = i
	X = i
	aR = i
	aS = i
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	l = z
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	ai = l
v:
	cd = m.G1
	a2 = 0
	if base.B2i32(cd == a2)|base.B2i32(d == a2) != 0 {
		goto w
	}
	ap = ai
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	F = ap
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
B:
	aB = F
C:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	P = aB
E:
	d5 = m.G1
	if P != 0 {
		goto F
	}
	bw = 1
G:
	if bw == 0 {
		goto H
	}
	aI = P
I:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	R = aI
K:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	aJ = R
O:
	ed = m.G1
	if ed == 0 {
		goto P
	}
	S = c
Q:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	bx = S
	aK = aJ
U:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	T = bx
W:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	u = T
	v = aK
d:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
ab:
	ep = m.G1
	if ep == 0 {
		goto ac
	}
	by = u
	bz = v
ad:
	eq = m.G1
	if eq == 0 {
		goto ae
	}
	aL = by
af:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
ah:
	eu = m.G1
	if eu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c = bF
	j = bG
	aM = bH
	aN = bI
	goto n
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = h
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = e
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	m.StepsLeft = b
	return 0
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	d = bP
	goto p
q:
	bR = m.G0
	x = bR - 32
	m.G0 = x
	bS = 18728176
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = y
	bT = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aO = 8
	bU = *(*int32)(unsafe.Add(a, uint32(y+aO)))
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V+aO)))
	aP = bW + 28
	z = V
	e = x
	aQ = base.B2i32(aP == 0)
	W = bU
	X = aP
	aR = bT
	aS = bV
	goto r
s:
	if aQ != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	bZ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if X == bY+bZ<<2 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X+16)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if b0&2 == 0 {
		goto aj
	}
	aT = Y
ak:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(aT-8)))
	if B == A {
		p = A
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	switch int32(uint32(b4)>>12)&31 - 2 {
	case 0:
		goto al
	default:
		p = A
	case 4:
		goto am
	}
b:
	C = p
an:
	if C == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	if b7 != 0 {
		aJ = C
		goto O
	}
e:
	ad = W + 28
	if ad == 0 {
		goto h
	}
	if aS+aR<<2 == ad {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W+40)))
	if b8 != c {
		bx = c
		aK = ad
		goto U
	}
h:
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aV
	b9 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	D = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b9+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aW & 2147418113
	if af == 858980353 {
		q = D
		goto c
	}
	if af == 1145307137 {
		q = D
		goto c
	}
	if aW&2 == 0 {
		goto ao
	}
	aZ = ae
	ah = af
ap:
	if ah == 858980353 {
		q = D
		goto c
	}
	if ah == 1145307137 {
		q = D
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	q = cb
c:
	l = base.B2i32(q == 0)
	goto t
aj:
	Z = Y
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	if aa != 0 {
		goto ar
	}
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	ab = b2 & -4
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b3&2 == 0 {
		Z = ab
		goto aq
	}
	aT = ab
	goto ak
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b1&126976 == 24576 {
		p = aa
		goto b
	}
	goto as
al:
	ac = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ac == 0 {
		p = A
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5&126976 == 24576 {
		goto at
	}
	aU = 0
au:
	p = aU
	goto b
am:
	C = B
	goto an
at:
	aU = ac
	goto au
ao:
	aX = ae
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	ag = ca & -4
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aY&2 == 0 {
		aX = ag
		goto av
	}
	aZ = ag
	ah = aY & 2147418113
	goto ap
u:
	if l != 0 {
		aB = l
		goto C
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
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = base.B2i32(a0&31 != 3)
	if a0&31 != 3 {
		u = c
		v = a1
		goto d
	}
	ai = a1
	goto v
w:
	aj = 0
	ce = m.G1
	if ce == 2 {
		goto aw
	}
	E = j
	a3 = aj
	a4 = aj
ax:
	cm = m.G1
	if cm == 2 {
		goto ay
	}
	a5 = aj
az:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
	am = a3
	an = a4
aB:
	cv = m.G1
	a6 = 0
	if base.B2i32(cv == a6)|base.B2i32(a5 == a6) != 0 {
		goto aC
	}
	a7 = E
aD:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cI = m.G1
	if cI == 1 {
		f = c
		g = ai
		h = 0
		goto a
	}
	ap = a8
	goto x
aw:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	E = cj
	a3 = cl
	a4 = ck
	goto ax
aF:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	a8 = 0
	goto i
ay:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a5 = cs
	goto az
aA:
	cu = m.G0
	al = cu - 16
	m.G0 = al
	am = al + 15
	an = al
	goto aB
aC:
	m.StepsLeft = b - 1
	cw = Fn8430(m, E, am, 4645)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aF
	}
	a7 = cw
	goto aD
aE:
	m.G0 = an + 16
	a8 = a7
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16981009
	if ap&-3 != 0 {
		goto aG
	}
	a9 = 16783751
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a9
	F = e + 16
	goto z
aG:
	a9 = 17013876
	goto aH
A:
	G = 0
	cL = m.G1
	if cL == 2 {
		goto aI
	}
	s = 16954365
	n = F
	ba = G
	bb = G
	aq = G
aJ:
	cV = m.G1
	if cV == 2 {
		goto aK
	}
	H = G
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	ar = ba
	k = bb
aN:
	c6 = m.G1
	if c6 == 0 {
		goto aO
	}
	I = ar
aP:
	c7 = m.G1
	bd = 0
	if base.B2i32(c7 == bd)|base.B2i32(H == bd) != 0 {
		goto aQ
	}
	J = I
aR:
	da = m.G1
	if da == 0 {
		goto aS
	}
	K = aq
aT:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(H == 1) != 0 {
		goto aU
	}
	as = n
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	at = s
	au = as
	av = J
aX:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(H == 2) != 0 {
		goto aY
	}
j:
	dl = m.G1
	if dl == 0 {
		goto aZ
	}
k:
	bg = 1
	dv = m.G1
	if dv == bg {
		f = c
		g = F
		h = bg
		goto a
	}
	goto B
aI:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = cQ
	n = cU
	ba = cR
	bb = cS
	aq = cT
	goto aJ
f:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aA
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = az
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	goto k
aK:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	H = c1
	goto aL
aM:
	c3 = m.G0
	bc = c3 - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	c4 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ar = base.B2i32(c5 == 2)
	k = bc
	goto aN
aO:
	if ar != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	I = k + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	c8 = Fn8830(m, I)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aw = s
		ax = n
		ay = I
		az = aq
		aA = 0
		goto f
	}
	J = c8
	goto aR
aS:
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = db
	goto aT
aU:
	m.StepsLeft = b - 1
	dd = Fn4000(m, 0, J, K, s, n)
	a = m.M
	b = m.StepsLeft
	be = 1
	de = m.G1
	if de == be {
		aw = s
		ax = n
		ay = J
		az = K
		aA = be
		goto f
	}
	as = dd
	goto aV
aW:
	dg = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = as
	dh = *(*int32)(unsafe.Add(a, _consts[39]))
	at = dg
	au = dh
	av = k + 12
	goto aX
aY:
	bf = 1
	m.StepsLeft = b - 1
	dj = Fn8712(m, at, au, bf, av)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bf {
		aw = at
		ax = au
		ay = av
		az = K
		aA = 2
		goto f
	}
	goto j
aZ:
	m.G0 = k + 16
	goto k
D:
	o = 0
	dx = m.G1
	if dx == 2 {
		goto a0
	}
	bi = o
	bj = o
a1:
	dE = m.G1
	if dE == 2 {
		goto a2
	}
	bk = o
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	bn = o
	N = bi
	aD = bj
	bo = o
	bp = o
a5:
	dP = m.G1
	if dP == 0 {
		goto a6
	}
	aG = N
a7:
	dR = m.G1
	bs = 0
	if base.B2i32(dR == bs)|base.B2i32(bk == bs) != 0 {
		goto a8
	}
a9:
	dT = m.G1
	if dT == 0 {
		goto ba
	}
	O = aG
g:
	dU = m.G1
	if dU == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d4 = m.G1
	if d4 == 1 {
		f = c
		g = aB
		h = 2
		goto a
	}
	P = bv
	goto E
a0:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	dD = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dD
	bj = dC
	goto a1
bc:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bt
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aD
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aG
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bv = 0
	goto l
a2:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bk = dK
	goto a3
a4:
	dM = m.G0
	aC = dM - 16
	m.G0 = aC
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = L
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	dO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bl = dN + dO<<2
	bm = *(*int32)(unsafe.Add(a, uint32(L+8)))
	bn = bm
	N = 0
	aD = aC
	bo = bl
	bp = base.B2i32(uint32(bl) <= uint32(bm))
	goto a5
a6:
	if bp != 0 {
		O = N
		goto g
	}
	aE = bn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dQ&128 == 0 {
		goto be
	}
	br = aE + 28
	if uint32(br) < uint32(bo) {
		aE = br
		goto bd
	}
	O = N
	goto g
be:
	m.StepsLeft = b - 1
	aF = Fn8607(m, bq)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		O = aF
		goto g
	}
	aG = aF
	goto a7
a8:
	bt = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, bt)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = aD + 16
	bv = O
	goto l
F:
	bw = d5
	goto G
H:
	Q = P
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if d6&128 != 0 {
		by = c
		bz = Q
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if aH != 0 {
		Q = aH
		goto bf
	}
	aI = aH
	goto I
J:
	m.StepsLeft = b - 1
	d8 = Fn8851(m)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = c
		g = aI
		h = 3
		goto a
	}
	R = d8
	goto K
L:
	m.StepsLeft = b - 1
	Fn4188(m, R, j)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = c
		g = R
		h = 4
		goto a
	}
	goto M
N:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
P:
	ee = *(*int32)(unsafe.Add(a, _consts[8]))
	S = ee
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16810897, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = S
		g = aJ
		h = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ej = *(*int32)(unsafe.Add(a, _consts[8]))
	T = ej
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16863396, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		f = T
		g = aK
		h = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn3996(m, j, 3)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = u
		g = v
		h = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16859291
	er = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = er
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, aL, 16801260, e)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = aL
		g = bz
		h = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bJ, bK, bL, bM, bN, s, bO, bP, bQ, bR, bS, bT, bU, bV, c int32
	var h, i, ah, x, aQ, aR, O, bW, bX, bY, bZ, b0, b1, b2, j, b3 int32
	var b4, aS, d, P, b5, aT, Q, aU, E, F, b6, aV, ai, b7, aW, b8 int32
	var b9, R, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, t, z, G, aX int32
	var cj, ck, cl, cm, cn, co, cp, aj, cq, A, cr, cs, aY, aZ, a0, T int32
	var U, ct, ak, a1, cu, a2, cv, cw, cx, a3, cy, a4, V, W, cz, cA int32
	var al, cB, a5, cC, cD, a6, a7, a8, a9, cE, cF, cG, cH, cI, cJ, X int32
	var cK, cL, cM, ba, bb, cN, f, cO, bc, cP, cQ, bd, am, be, cR, bf int32
	var bg, an, bh, e, g, cS, cT, cU, cV, cW, bi, ao, bj, Y, ap, cX int32
	var cY, cZ, H, I, J, c0, c1, c2, aq, ar, as, c3, bk, c4, c5, c6 int32
	var c7, c8, c9, da, bl, db, dc, dd, de, df, dg, dh, bm, di, dj, at int32
	var dk, bn, bo, dl, dm, dn, do, dp, dq, dr, bp, ds, dt, du, dv, dw int32
	var dx, dy, Z, aa, K, dz, ab, dA, au, L, dB, av, bq, dC, dD, aw int32
	var br, dE, dF, ax, bs, dG, dH, bt, ac, dI, ay, az, ad, aA, dJ, dK int32
	var dL, u, v, y, N, dM, dN, aB, bu, dO, bv, dP, dQ, aC, bw, ae int32
	var af, aD, dR, aE, dS, dT, dU, dV, dW, B, dX, dY, dZ, d0, d1, d2 int32
	var aF, aG, aH, aI, bx, by, d3, d4, d5, d6, d7, d8, d9, bz, ea, eb int32
	var aJ, bA, aK, aL, ec, bB, ed, ee, ef, eg, eh, ei, ej, ek, el, C int32
	var em, en, eo, ep, eq, bC, aM, er, es, et, eu, ev, ew, bD, ex, ey int32
	var ag, aN, ez, eA, eB, eC, eD, eE, eF, aO, eG, bE, eH, eI, aP, eJ int32
	var bF, eK, eL, bG, bH, eM, eN, eO, eP, eQ, eR, bI, eS, eT, eU, eV int32
	var eW, k, l, n, o, p, q, r, eX, eY, eZ, e0, e1, e2, w, e3 int32
	var e4, e5 int32
	_ = ed
	D = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	c = l0
	h = l1
	i = l2
	ah = l3
	x = D
	aQ = D
	aR = D
	O = D
l:
	bW = m.G1
	if bW == 2 {
		goto m
	}
	j = D
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	d = aQ
	P = aR
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	E = P
	F = O
r:
	b6 = m.G1
	if E != 0 {
		goto s
	}
	aV = 1
t:
	ai = 0
	b7 = m.G1
	if base.B2i32(b7 == ai)|base.B2i32(j == ai) != 0 {
		goto u
	}
	aW = ai
v:
	if aW != 0 {
		goto w
	}
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	f = x
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	e = E
	g = F
B:
	cS = m.G1
	if cS == 0 {
		goto C
	}
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
F:
	cV = m.G1
	if cV == 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	Y = f
	ap = g
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	H = Y
	I = e
	J = ap
c:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	aq = H
	ar = I
	as = J
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
R:
	dy = m.G1
	if dy == 0 {
		goto S
	}
	Z = aq
	aa = ar
	K = as
T:
	dz = m.G1
	if dz == 0 {
		goto U
	}
	ad = c
	aA = K
V:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	dL = m.G1
	if dL == 0 {
		goto Y
	}
	u = ad
	v = Z
	y = aa
	N = aA
b:
	dM = m.G1
	if dM == 0 {
		goto Z
	}
	ae = h
	af = i
	aD = N
aa:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 7) != 0 {
		goto ab
	}
ac:
	eq = m.G1
	if eq == 0 {
		goto ad
	}
	aM = aD
ae:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(j == 8) != 0 {
		goto af
	}
ag:
	eW = m.G1
	if eW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 32
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+28))
	c = bO
	h = bP
	i = bQ
	ah = bR
	x = bV
	aQ = bS
	aR = bT
	O = bU
	goto l
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = r
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 32
	m.StepsLeft = b
	return 0
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j = b2
	goto n
o:
	b4 = m.G0
	aS = b4 + -64
	m.G0 = aS
	d = aS
	P = base.B2i32(c == 0)
	goto p
q:
	if P != 0 {
		H = x
		I = P
		J = O
		goto c
	}
	aT = c & 3
	if aT != 0 {
		H = x
		I = aT
		J = O
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = Q & 2048
	if aU != 0 {
		H = x
		I = aU
		J = Q
		goto c
	}
	E = base.B2i32(Q&16415 != 16389)
	F = Q
	goto r
s:
	aV = b6
	goto t
u:
	aW = aV
	goto v
w:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = c
		l = h
		n = i
		o = x
		p = E
		q = F
		r = 0
		goto a
	}
	goto x
y:
	R = 0
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	t = c
	z = 17967856
	G = R
	aX = R
aj:
	cj = m.G1
	if cj == 2 {
		goto ak
	}
	aj = R
al:
	cq = m.G1
	if cq != 0 {
		goto am
	}
	A = base.B2i32(t == 0)
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	a0 = R
	T = G
	U = A
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
ar:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(aj == a2) != 0 {
		goto as
	}
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	V = T
	W = U
d:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
	al = z
ay:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aj == 1) != 0 {
		goto az
	}
aA:
	cD = m.G1
	if cD == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = 1
	cN = m.G1
	if cN == bb {
		k = c
		l = h
		n = i
		o = x
		p = E
		q = F
		r = bb
		goto a
	}
	f = ba
	goto z
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = cf
	z = cg
	G = ci
	aX = ch
	goto aj
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a9
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a7
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	ba = 0
	goto e
ak:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aj = cp
	goto al
am:
	A = aX
	goto an
ao:
	if A != 0 {
		V = G
		W = A
		goto d
	}
	if t&3 != 0 {
		V = G
		W = A
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if cs&31 != 12 {
		V = G
		W = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aZ = aY & -2
	a0 = aZ
	T = aY
	U = aZ
	goto ap
aq:
	ak = a0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == ak {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if a1 != 0 {
		ak = a1
		goto aC
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4019(m, U, z)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		a6 = z
		a7 = T
		a8 = U
		a9 = 0
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = t + 20
	if T&1 != 0 {
		goto aD
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cy
aE:
	ba = a4
	goto e
aD:
	a4 = a3
	goto aE
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	al = cA
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4020(m, t, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cC = m.G1
	if cC == a5 {
		a6 = al
		a7 = V
		a8 = W
		a9 = a5
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = base.B2i32(bc == 0)
	if bc == 0 {
		aq = f
		ar = cP
		as = F
		goto P
	}
	cQ = m.G0
	bd = 16
	am = cQ - bd
	m.G0 = am
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = be
	cR = *(*int32)(unsafe.Add(a, uint32(be+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	m.G0 = am + bd
	bg = f + 8
	an = *(*int32)(unsafe.Add(a, uint32(bg)))
	if an != 0 {
		goto aF
	}
	bh = bf
aG:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	e = an
	g = bf
	goto B
aF:
	bh = an
	goto aG
C:
	if e != 0 {
		goto G
	}
	if g == 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	if g&3 != 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = c
		l = h
		n = i
		o = f
		p = e
		q = g
		r = 2
		goto a
	}
	goto F
H:
	if e == g {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	bi = f + 16
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[54]))
	if ao != 0 {
		Z = bj
		aa = e
		K = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = bj
	ap = ao
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16995078, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = c
		l = h
		n = i
		o = Y
		p = e
		q = ap
		r = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = c
		l = h
		n = i
		o = H
		p = I
		q = J
		r = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bk = 0
	c4 = m.G1
	if c4 == 2 {
		goto aH
	}
	bl = bk
aI:
	db = m.G1
	if db == 2 {
		goto aJ
	}
	bm = bk
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	at = bl
aM:
	dk = m.G1
	bn = 0
	if base.B2i32(dk == bn)|base.B2i32(bm == bn) != 0 {
		goto aN
	}
aO:
	dm = m.G1
	if dm == 0 {
		goto aP
	}
aQ:
	dx = m.G1
	if dx == 1 {
		k = c
		l = h
		n = i
		o = aq
		p = ar
		q = as
		r = 5
		goto a
	}
	goto R
aH:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bl = da
	goto aI
aR:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bo
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = at
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + bp
	goto aQ
aJ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bm = dh
	goto aK
aL:
	dj = *(*int32)(unsafe.Add(a, _consts[54]))
	at = dj
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	Fn3993(m, at, 16778589, bo)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ab = 0
	dA = m.G0
	au = dA - 16
	if 174 < uint32(K) {
		goto aS
	}
	L = K
aT:
	if L == 0 {
		ay = ab
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(dB) <= uint32(L) {
		ay = ab
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	bq = av + 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if dC&1 == 0 {
		goto aU
	}
	aw = bq
aV:
	br = int32(uint32(L) >> 9)
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(dE) <= uint32(br) {
		ac = ab
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(dF+br<<2)))
	if ax == 0 {
		ac = ab
		goto h
	}
	bs = ax + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if dG&1 != 0 {
		goto aW
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dH
aX:
	ac = bt + L&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = au + 12
	if ac == 0 {
		goto aY
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ay = dI
g:
	az = ay
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	ad = d + 16
	aA = az
	goto V
aS:
	L = int32(uint32(K) >> 4)
	goto aT
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(bq)))
	aw = dD
	goto aV
aW:
	bt = bs
	goto aX
aY:
	az = 0
	goto aZ
W:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16995226, ad)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = ad
		l = h
		n = i
		o = Z
		p = aa
		q = aA
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dN = m.G0
	aB = dN - 16
	m.G0 = aB
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
	dO = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	m.StepsLeft = b - 1
	bv = Fn8605(m, dO)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto a0
	}
	aC = 0
a1:
	m.G0 = aB + 16
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(v+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	bw = d + 36
	ae = bw
	af = bw
	aD = aC
	goto aa
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+32)))
	aC = dQ
	goto a1
ab:
	aE = 0
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	aF = 2367
	aG = ae
	aH = 2368
	aI = af
	bx = aE
	by = aE
a3:
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	bz = aE
a5:
	ea = m.G1
	if ea == 0 {
		goto a6
	}
	aK = bx
	aL = by
a7:
	ec = m.G1
	bB = 0
	if base.B2i32(ec == bB)|base.B2i32(bz == bB) != 0 {
		goto a8
	}
a9:
	ef = m.G1
	if ef == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ep = m.G1
	if ep == 1 {
		k = u
		l = ae
		n = af
		o = v
		p = y
		q = aD
		r = 7
		goto a
	}
	goto ac
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	dY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aF = dX
	aG = dY
	aH = dZ
	aI = d0
	bx = d2
	by = d1
	goto a3
bb:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aK
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	goto i
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bz = d9
	goto a5
a6:
	eb = m.G0
	aJ = eb - 16
	m.G0 = aJ
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bA
	aK = bA
	aL = aJ
	goto a7
a8:
	m.StepsLeft = b - 1
	ed = Fn4149(m, aK, aF, aG, aH, aI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bb
	}
	goto a9
ba:
	m.G0 = aL + 16
	goto i
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bC != 0 {
		aM = bC
		goto ae
	}
	m.G0 = d - -64
	m.StepsLeft = b
	return u
af:
	es = m.G1
	if es == 2 {
		goto bc
	}
	ag = aM
	aN = 16825784
bd:
	ez = m.G1
	if ez == 2 {
		goto be
	}
	aO = 0
bf:
	eG = m.G1
	bE = 0
	if base.B2i32(eG == bE)|base.B2i32(aO == bE) != 0 {
		goto bg
	}
	aP = ag
bh:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aO == 1) != 0 {
		goto bi
	}
bj:
	eL = m.G1
	if eL == 0 {
		goto bk
	}
bl:
	eV = m.G1
	if eV == 1 {
		k = u
		l = ae
		n = af
		o = v
		p = y
		q = aM
		r = 8
		goto a
	}
	goto ag
bc:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bD)))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ag = ex
	aN = ey
	goto bd
j:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bH
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aN
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	goto bl
be:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aO = eF
	goto bf
bg:
	m.StepsLeft = b - 1
	eH = Fn4092(m, ag, aN)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bG = ag
		bH = 0
		goto j
	}
	aP = eH
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4122(m, aP)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eK = m.G1
	if eK == bF {
		bG = aP
		bH = bF
		goto j
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = Fn4267(m, N, z, r, q)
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
	bG = Fn3608(m, f, j, q)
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
	bS = Fn3608(m, o, j, q)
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
	bY = Fn4267(m, V, ak, r, q)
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
func Fn4475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c1, c2, c3, c4, c5, q, c6, c7, c8, c9, da, r, s, bE, bF int32
	var bG, db, dc, dd, de, df, dg, dh, f, di, dj, aK, aL, bH, aM, bI int32
	var dk, V, dl, W, dm, dn, bJ, do, dp, dq, dr, bK, ds, bL, dt, bM int32
	var X, aN, g, du, bN, aO, dv, aP, dw, bO, aQ, bP, dx, Y, dy, aR int32
	var dz, dA, bQ, dB, Z, aS, aa, dC, bR, bS, dD, dE, dF, dG, dH, ab int32
	var dI, dJ, dK, dL, aT, ac, ad, bT, dM, dN, dO, dP, dQ, dR, dS, ae int32
	var dT, dU, i, dV, C, af, dW, bU, dX, bV, dY, dZ, bW, d0, aU, d1 int32
	var d2, D, d3, aV, d4, d5, bX, d6, d7, aW, d8, d9, ea, eb, aX, aY int32
	var aZ, ec, ed, ee, ef, eg, eh, ag, ei, ej, ek, el, em, bY, c, en int32
	var bZ, a0, a1, b0, b1, b2, eo, ah, ep, E, e, ai, eq, b3, er, a2 int32
	var b4, es, aj, b5, a3, et, F, eu, ev, ew, ex, ey, G, ez, eA, eB int32
	var eC, eD, H, t, b6, b7, a4, eE, eF, eG, eH, eI, eJ, eK, ak, eL int32
	var eM, b8, eN, eO, a5, h, eP, al, eQ, b9, eR, eS, am, eT, eU, an int32
	var eV, eW, ca, eX, a6, eY, eZ, e0, a7, a8, a9, e1, cb, e2, e3, e4 int32
	var ba, bb, bc, bd, be, e5, e6, e7, e8, e9, fa, I, fb, fc, fd, cc int32
	var fe, ao, ff, cd, ce, J, d, fg, cf, fh, ap, fi, fj, fk, fl, fm int32
	var bf, fn, fo, fp, K, cg, ch, fq, fr, fs, ft, fu, fv, fw, aq, fx int32
	var fy, ci, fz, u, bg, fA, fB, fC, fD, fE, fF, fG, cj, ck, fH, ar int32
	var cl, fI, as, fJ, cm, fK, fL, cn, fM, L, fN, co, fO, fP, fQ, fR int32
	var bh, bi, fS, fT, fU, fV, fW, fX, bj, fY, fZ, f0, f1, f2, cp, cq int32
	var cr, at, v, f3, bk, f4, au, f5, f6, f7, f8, f9, av, ga, gb, gc int32
	var gd, N, cs, ct, aw, ge, gf, gg, gh, gi, gj, gk, ax, gl, gm, cu int32
	var gn, gp, bl, w, x, gq, gr, gs, gt, cv, gu, ay, gv, cw, gw, gx int32
	var bm, gy, O, gz, cx, gA, gB, gC, P, gD, bn, bo, gE, gF, gG, gH int32
	var gI, gJ, az, gK, gL, gM, cy, gN, aA, gO, cz, cA, gP, cB, cC, cD int32
	var aB, y, gQ, bp, bq, br, bs, gR, gS, gT, bt, aC, z, aD, gU, cE int32
	var cF, cG, aE, A, gV, cH, bu, bv, bw, bx, gW, cI, gX, gY, gZ, g0 int32
	var g1, g2, g3, cJ, g4, g5, g6, g7, g8, g9, ha, Q, hb, hc, aF, hd int32
	var he, R, hf, cK, hg, cL, cM, hh, hi, by, hj, cN, hk, hl, aG, hm int32
	var bz, hn, ho, bA, hp, cO, hq, hr, cP, hs, ht, hu, aH, aI, hv, hw int32
	var hx, hy, hz, cQ, hA, hB, hC, hD, hE, hF, hG, j, S, aJ, T, hH int32
	var cR, cS, cT, cU, cV, bB, bC, hI, hJ, hK, k, l, n, o, p, hL int32
	var hM, hN, hO, hP, hQ, B, hR, hS, hT int32
	var hU, cW, cX, bD, cY, cZ, c0 int64
	_, _, _ = d9, e2, hn
	U = 0
	c1 = m.G1
	if c1 == 2 {
		goto x
	}
	r = l0
	s = l1
	bE = U
	bF = U
	bG = U
	cW = 0
y:
	db = m.G1
	if db == 2 {
		goto z
	}
	f = U
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	X = bE
	aN = bF
	g = bG
	bD = cW
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	aS = X
	aa = aN
E:
	dC = m.G1
	bR = 0
	if base.B2i32(dC == bR)|base.B2i32(f == bR) != 0 {
		goto F
	}
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	bY = aS
	c = aa
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	E = r
	e = s
	ai = bY
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	a3 = ai
M:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
O:
	ao = a3
e:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	J = E
	d = ao
Q:
	fg = m.G1
	if J != 0 {
		goto R
	}
	cf = 1
S:
	if cf != 0 {
		goto T
	}
	cA = J
U:
	gP = m.G1
	if gP == 0 {
		goto V
	}
	bp = cA
	bq = e
	br = d
	bs = c
W:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	gT = m.G1
	if gT == 0 {
		goto Z
	}
	bt = bp
	aC = bq
	z = br
	aD = bs
o:
	gU = m.G1
	if gU == 0 {
		goto aa
	}
	cH = bt
ab:
	bu = cH
	bv = aC
	bw = z
	bx = aD
ac:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	hG = m.G1
	if hG == 0 {
		goto af
	}
	j = bu
	S = bv
	aJ = bw
	T = bx
f:
	hH = m.G1
	if hH == 0 {
		goto ag
	}
	bB = S
	bC = aJ
ah:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hU = *(*int64)(unsafe.Add(a, uint32(q)+20))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = c6
	s = da
	bE = c7
	bF = c8
	bG = c9
	cW = hU
	goto y
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = p
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = bD
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	m.StepsLeft = b
	return 0
z:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	f = dh
	goto A
B:
	dj = m.G0
	aK = dj - 16
	m.G0 = aK
	aL = 0
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	if bH == aL {
		goto al
	}
	V = bH
am:
	if V != 0 {
		goto an
	}
ao:
	W = V
p:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if dm == 1 {
		goto ap
	}
aq:
	if W == 0 {
		goto ar
	}
	bK = W + 328
as:
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = ds
at:
	bM = bL
au:
	cX = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(s)
	X = base.B2i32(int64(uint64(cX)>>32) == 0)
	aN = bM
	g = aK
	bD = cX
	goto C
av:
	dt = *(*int32)(unsafe.Add(a, uint32(V+328)))
	bM = dt
	goto au
al:
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aM
	if aM == 0 {
		W = aL
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if bI == 0 {
		W = aL
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	V = dk
	goto am
an:
	dl = *(*int32)(unsafe.Add(a, _consts[45]))
	if dl == 0 {
		goto av
	}
	goto ao
ap:
	dn = *(*int32)(unsafe.Add(a, _consts[56]))
	bJ = dn + 616
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if do != 0 {
		bK = bJ
		goto as
	}
	goto aq
ar:
	dp = *(*int32)(unsafe.Add(a, _consts[56]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+32)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+328)))
	bL = dr
	goto at
D:
	if X != 0 {
		bY = X
		c = aN
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = 0
	dv = m.G0
	aP = dv - 16
	m.G0 = aP
	dw = *(*int32)(unsafe.Add(a, _consts[56]))
	if dw != 0 {
		goto aw
	}
	Z = aO
ax:
	m.G0 = aP + 16
	if Z != 0 {
		bp = r
		bq = s
		br = Z
		bs = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aS = Z
	aa = bN
	goto E
aw:
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	if bO == 0 {
		goto ay
	}
	Y = bO
az:
	if Y != 0 {
		goto aA
	}
aB:
	aR = Y
q:
	m.StepsLeft = b - 1
	dz = Fn4448(m, aR)
	a = m.M
	b = m.StepsLeft
	bQ = dz
aC:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	Z = int32(uint32(dB)>>6) & 1
	goto ax
aD:
	dA = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	bQ = dA
	goto aC
ay:
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	if aQ == 0 {
		aR = aO
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bP == 0 {
		aR = aO
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	Y = dx
	goto az
aA:
	dy = *(*int32)(unsafe.Add(a, _consts[45]))
	if dy == 0 {
		goto aD
	}
	goto aB
F:
	bS = 0
	dD = m.G1
	if dD == 2 {
		goto aE
	}
	aT = aa
	ac = 16784172
	ad = g
	bT = bS
aF:
	dM = m.G1
	if dM == 2 {
		goto aG
	}
	ae = bS
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	C = aT
	af = bT
aJ:
	dW = m.G1
	if C != 0 {
		goto aK
	}
	bU = 1
aL:
	if bU != 0 {
		goto aM
	}
	aU = C
aN:
	d1 = m.G1
	if d1 == 0 {
		goto aO
	}
	D = ad
aP:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ae == 1) != 0 {
		goto aQ
	}
	bX = aU
aR:
	d6 = m.G1
	if d6 == 0 {
		goto aS
	}
	aW = bX
aT:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ae == 2) != 0 {
		goto aU
	}
aV:
	eb = m.G1
	if eb == 0 {
		goto aW
	}
aX:
	el = m.G1
	if el == 1 {
		k = r
		l = s
		n = aS
		o = aa
		p = 0
		goto a
	}
	goto G
aE:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aT = dI
	ac = dL
	ad = dJ
	bT = dK
	goto aF
g:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = aZ
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = af
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	goto aX
aG:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ae = dS
	goto aH
aI:
	dU = m.G0
	i = dU - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.StepsLeft = b - 1
	dV = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(dV == 0)
	af = i
	goto aJ
aK:
	bU = dW
	goto aL
aM:
	dX = m.G1
	bV = 0
	if base.B2i32(dX == bV)|base.B2i32(ae == bV) != 0 {
		goto aY
	}
	bW = C
aZ:
	d0 = m.G1
	if d0 == 0 {
		goto a0
	}
	aU = bW
	goto aN
aY:
	m.StepsLeft = b - 1
	dY = Fn8105(m, 2521, af)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aX = C
		aY = ad
		aZ = 0
		goto g
	}
	bW = dY
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	d2 = *(*int32)(unsafe.Add(a, _consts[57]))
	D = d2
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	d4 = Fn9814(m, 16988211, 8, aV, D)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aV {
		aX = aU
		aY = D
		aZ = aV
		goto g
	}
	bX = d4
	goto aR
aS:
	d7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aW = d7
	goto aT
aU:
	m.StepsLeft = b - 1
	d9 = Fn9677(m, D, ac, aW)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aX = aW
		aY = D
		aZ = 2
		goto g
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	if bZ == 0 {
		goto a1
	}
	b2 = bZ
a2:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b2+320))))
	ah = eo ^ 1
h:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	E = base.I32_wrap_i64(bD)
	e = ah
	ai = base.B2i32(ep&72 != 64)
	goto K
a1:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	a1 = 1
	if a0 == 0 {
		ah = a1
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	if b0 == 0 {
		ah = a1
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	if b1 == 0 {
		ah = a1
		goto h
	}
	b2 = b1
	goto a2
L:
	if ai != 0 {
		ao = ai
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	er = base.B2i32(b3 == 0)
	if b3 == 0 {
		ao = er
		goto e
	}
	a2 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b4 == a2 {
		aj = a2
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(b4+168)))
	if es != 0 {
		aj = a2
		goto r
	}
	aj = 1
r:
	b5 = base.B2i32(aj == 0)
	if aj == 0 {
		ao = b5
		goto e
	}
	a3 = b5
	goto M
N:
	F = 0
	eu = m.G1
	if eu == 2 {
		goto a3
	}
	H = 16937488
	t = F
	b6 = F
	b7 = F
	a4 = F
a4:
	eE = m.G1
	if eE == 2 {
		goto a5
	}
	ak = F
a6:
	eL = m.G1
	if eL == 0 {
		goto a7
	}
	a5 = b6
	h = b7
a8:
	eP = m.G1
	if eP == 0 {
		goto a9
	}
	al = a5
ba:
	eQ = m.G1
	b9 = 0
	if base.B2i32(eQ == b9)|base.B2i32(ak == b9) != 0 {
		goto bb
	}
	am = al
bc:
	eT = m.G1
	if eT == 0 {
		goto bd
	}
	an = a4
be:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ak == 1) != 0 {
		goto bf
	}
	a6 = t
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	a7 = H
	a8 = a6
	a9 = am
bi:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(ak == 2) != 0 {
		goto bj
	}
s:
	e4 = m.G1
	if e4 == 0 {
		goto bk
	}
t:
	cc = 1
	fe = m.G1
	if fe == cc {
		k = E
		l = e
		n = a3
		o = c
		p = cc
		goto a
	}
	goto O
a3:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	eA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = ez
	t = eD
	b6 = eA
	b7 = eB
	a4 = eC
	goto a4
i:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = be
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bd
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	goto t
a5:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ak = eK
	goto a6
a7:
	eM = m.G0
	b8 = eM - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	eN = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	a5 = base.B2i32(eO == 2)
	h = b8
	goto a8
a9:
	if a5 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	al = h + 8
	goto ba
bb:
	m.StepsLeft = b - 1
	eR = Fn8830(m, al)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ba = H
		bb = t
		bc = al
		bd = a4
		be = 0
		goto i
	}
	am = eR
	goto bc
bd:
	eU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = eU
	goto be
bf:
	m.StepsLeft = b - 1
	eW = Fn4000(m, 0, am, an, H, t)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eX = m.G1
	if eX == ca {
		ba = H
		bb = t
		bc = am
		bd = an
		be = ca
		goto i
	}
	a6 = eW
	goto bg
bh:
	eZ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	e0 = *(*int32)(unsafe.Add(a, _consts[39]))
	a7 = eZ
	a8 = e0
	a9 = h + 12
	goto bi
bj:
	cb = 1
	m.StepsLeft = b - 1
	e2 = Fn8712(m, a7, a8, cb, a9)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cb {
		ba = a7
		bb = a8
		bc = a9
		bd = an
		be = 2
		goto i
	}
	goto s
bk:
	m.G0 = h + 16
	goto t
P:
	cd = 1
	if uint32(E) <= uint32(cd) {
		goto bl
	}
	ce = E
bm:
	J = base.B2i32(e&1 == 0)
	d = ce
	goto Q
bl:
	ce = cd
	goto bm
R:
	cf = fg
	goto S
T:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 2) != 0 {
		goto bn
	}
bo:
	f2 = m.G1
	if f2 == 0 {
		goto bp
	}
	bk = J
bq:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	aA = bk
bs:
	gO = m.G1
	if gO == 0 {
		goto bt
	}
	cA = aA
	goto U
bn:
	ap = 0
	fi = m.G1
	if fi == 2 {
		goto bu
	}
	K = c
	cg = ap
	ch = ap
bv:
	fq = m.G1
	if fq == 2 {
		goto bw
	}
	aq = ap
bx:
	fx = m.G1
	if fx == 0 {
		goto by
	}
	u = cg
	bg = ch
bz:
	fA = m.G1
	if fA == 0 {
		goto bA
	}
	ar = bg
	cl = ap
bB:
	fI = m.G1
	if fI == 0 {
		goto bC
	}
	as = K
bD:
	fJ = m.G1
	cm = 0
	if base.B2i32(fJ == cm)|base.B2i32(aq == cm) != 0 {
		goto bE
	}
	cn = as
bF:
	fM = m.G1
	if fM == 0 {
		goto b
	}
	L = cn
bG:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aq == 1) != 0 {
		goto bH
	}
bI:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(aq == 2) != 0 {
		goto bJ
	}
b:
	fR = m.G1
	if fR == 0 {
		goto bK
	}
u:
	f1 = m.G1
	if f1 == 1 {
		k = J
		l = e
		n = d
		o = c
		p = 2
		goto a
	}
	goto bo
bu:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bf)))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	K = fn
	cg = fp
	ch = fo
	goto bv
j:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bi
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = u
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	goto u
bw:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aq = fw
	goto bx
by:
	fy = m.G0
	ci = fy - 16
	m.G0 = ci
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	u = ci
	bg = base.B2i32(fz != 1)
	goto bz
bA:
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fB = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, _consts[60]))
	fD = *(*int32)(unsafe.Add(a, _consts[56]))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+608)))
	if fE != 0 {
		goto b
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if fF&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fG = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	if fG == 0 {
		goto b
	}
	cj = 9
	if fC&cj == cj {
		goto bL
	}
	ck = 45568
bM:
	m.StepsLeft = b - 1
	fH = Fn8106(m)
	a = m.M
	b = m.StepsLeft
	ar = ck
	cl = fH
	goto bB
bL:
	ck = 111104
	goto bM
bC:
	if cl != 0 {
		L = K
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	as = u + 8
	goto bD
bE:
	m.StepsLeft = b - 1
	fK = Fn8105(m, 2559, as)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		bh = as
		bi = 0
		goto j
	}
	cn = fK
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn4497(m, L)
	a = m.M
	b = m.StepsLeft
	co = 1
	fO = m.G1
	if fO == co {
		bh = L
		bi = co
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4558(m, L, ar)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bh = L
		bi = 2
		goto j
	}
	goto b
bK:
	m.G0 = u + 16
	goto u
bp:
	cp = 1
	cY = base.I64_extend_i32_u(cp) * base.I64_extend_i32_u(d)
	cq = base.I32_wrap_i64(cY)
	if uint32(cp|d) < 65536 {
		at = cq
		goto bN
	}
	if base.I32_wrap_i64(int64(uint64(cY)>>32)) != 0 {
		goto bO
	}
	cr = cq
bP:
	at = cr
bN:
	m.StepsLeft = b - 1
	v = Fn9848(m, at)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto k
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(v-4))))
	if f3&3 == 0 {
		goto k
	}
	if at == 0 {
		goto k
	}
	base.MemoryFill(m, v, int32(0), at)
k:
	if v != 0 {
		j = v
		S = e
		aJ = d
		T = c
		goto f
	}
	bk = v
	goto bq
bO:
	cr = -1
	goto bP
br:
	au = 0
	f5 = m.G1
	if f5 == 2 {
		goto bQ
	}
	N = c
	cs = au
	ct = au
	aw = 107008
bR:
	ge = m.G1
	if ge == 2 {
		goto bS
	}
	ax = au
bT:
	gl = m.G1
	if gl == 0 {
		goto bU
	}
	bl = au
	w = cs
	x = ct
bV:
	gq = m.G1
	if gq == 0 {
		goto bW
	}
	cv = bl
bX:
	gu = m.G1
	if gu == 0 {
		goto bY
	}
	ay = N
bZ:
	gv = m.G1
	cw = 0
	if base.B2i32(gv == cw)|base.B2i32(ax == cw) != 0 {
		goto b0
	}
	bm = ay
b1:
	gy = m.G1
	if gy == 0 {
		goto b2
	}
	O = bm
b3:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(ax == 1) != 0 {
		goto b4
	}
b5:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(ax == 2) != 0 {
		goto b6
	}
b7:
	P = w
c:
	gD = m.G1
	if gD == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gN = m.G1
	if gN == 1 {
		k = bk
		l = e
		n = d
		o = c
		p = 3
		goto a
	}
	aA = cy
	goto bs
bQ:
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
	N = ga
	cs = gd
	ct = gc
	aw = gb
	goto bR
l:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = bo
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = w
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 16
	cy = 0
	goto v
bS:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ax = gk
	goto bT
bU:
	gm = m.G0
	cu = gm - 16
	m.G0 = cu
	gn = *(*int32)(unsafe.Add(a, _consts[56]))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+608)))
	bl = gp
	w = 1
	x = cu
	goto bV
bW:
	if bl != 0 {
		P = w
		goto c
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if gr&8 != 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gs = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gt = Fn8106(m)
	a = m.M
	b = m.StepsLeft
	cv = gt
	goto bX
bY:
	if cv != 0 {
		O = N
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	ay = x + 8
	goto bZ
b0:
	m.StepsLeft = b - 1
	gw = Fn8105(m, 2559, ay)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bn = ay
		bo = 0
		goto l
	}
	bm = gw
	goto b1
b2:
	P = base.B2i32(bm != 0)
	goto c
b4:
	m.StepsLeft = b - 1
	Fn4497(m, O)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gA = m.G1
	if gA == cx {
		bn = O
		bo = cx
		goto l
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4558(m, O, aw)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bn = O
		bo = 2
		goto l
	}
	goto b7
b8:
	m.G0 = x + 16
	cy = P
	goto v
bt:
	cz = base.B2i32(aA == 0)
	if aA == 0 {
		bu = cz
		bv = e
		bw = d
		bx = c
		goto ac
	}
	bt = cz
	aC = e
	z = d
	aD = c
	goto o
V:
	cB = 1
	cZ = base.I64_extend_i32_u(cB) * base.I64_extend_i32_u(d)
	cC = base.I32_wrap_i64(cZ)
	if uint32(cB|d) < 65536 {
		aB = cC
		goto b9
	}
	if base.I32_wrap_i64(int64(uint64(cZ)>>32)) != 0 {
		goto ca
	}
	cD = cC
cb:
	aB = cD
b9:
	m.StepsLeft = b - 1
	y = Fn9848(m, aB)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto m
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(y-4))))
	if gQ&3 == 0 {
		goto m
	}
	if aB == 0 {
		goto m
	}
	base.MemoryFill(m, y, int32(0), aB)
m:
	if y == 0 {
		bt = y
		aC = e
		z = d
		aD = c
		goto o
	}
	j = y
	S = e
	aJ = d
	T = c
	goto f
ca:
	cD = -1
	goto cb
X:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		k = bp
		l = bq
		n = br
		o = bs
		p = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cE = 1
	c0 = base.I64_extend_i32_u(cE) * base.I64_extend_i32_u(z)
	cF = base.I32_wrap_i64(c0)
	if uint32(cE|z) < 65536 {
		aE = cF
		goto cc
	}
	if base.I32_wrap_i64(int64(uint64(c0)>>32)) != 0 {
		goto cd
	}
	cG = cF
ce:
	aE = cG
cc:
	m.StepsLeft = b - 1
	A = Fn9848(m, aE)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto n
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(A-4))))
	if gV&3 == 0 {
		goto n
	}
	if aE == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), aE)
n:
	if A != 0 {
		j = A
		S = aC
		aJ = z
		T = aD
		goto f
	}
	cH = A
	goto ab
cd:
	cG = -1
	goto ce
ad:
	cI = 0
	gX = m.G1
	if gX == 2 {
		goto cf
	}
	cJ = cI
cg:
	g4 = m.G1
	if g4 == 2 {
		goto ch
	}
	Q = cI
ci:
	hb = m.G1
	if hb == 0 {
		goto cj
	}
	aF = cJ
ck:
	hd = m.G1
	if hd == 0 {
		goto cl
	}
	R = aF
cm:
	hf = m.G1
	if R != 0 {
		goto cn
	}
	cK = 1
co:
	if cK != 0 {
		goto cp
	}
	cN = R
cq:
	hk = m.G1
	if hk == 0 {
		goto cr
	}
	aG = cN
cs:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(Q == 1) != 0 {
		goto ct
	}
cu:
	bA = aG
cv:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(Q == 2) != 0 {
		goto cw
	}
cx:
	hr = m.G1
	if hr == 0 {
		goto cy
	}
	cP = bA
cz:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(Q == 3) != 0 {
		goto cA
	}
cB:
	hu = m.G1
	if hu == 0 {
		goto cC
	}
cD:
	hF = m.G1
	if hF == 1 {
		k = bu
		l = bv
		n = bw
		o = bx
		p = 5
		goto a
	}
	goto ae
cf:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cJ = g3
	goto cg
d:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = aI
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + cQ
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = aH
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + cQ
	goto cD
ch:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	Q = ha
	goto ci
cj:
	m.StepsLeft = b - 1
	hc = Fn8106(m)
	a = m.M
	b = m.StepsLeft
	aF = hc
	goto ck
cl:
	if aF != 0 {
		cP = aF
		goto cz
	}
	m.StepsLeft = b - 1
	he = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(he == 0)
	goto cm
cn:
	cK = hf
	goto co
cp:
	hg = m.G1
	cL = 0
	if base.B2i32(hg == cL)|base.B2i32(Q == cL) != 0 {
		goto cE
	}
	by = R
cF:
	hj = m.G1
	if hj == 0 {
		bA = by
		goto cv
	}
	cN = by
	goto cq
cE:
	cM = 0
	m.StepsLeft = b - 1
	hh = Fn8105(m, 2539, cM)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		aH = R
		aI = cM
		goto d
	}
	by = hh
	goto cF
cr:
	hl = *(*int32)(unsafe.Add(a, _consts[57]))
	aG = hl
	goto cs
ct:
	bz = 1
	m.StepsLeft = b - 1
	hn = Fn9814(m, 16998418, 34, bz, aG)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == bz {
		aH = aG
		aI = bz
		goto d
	}
	goto cu
cw:
	cO = 1
	m.StepsLeft = b - 1
	Fn9754(m, cO)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == cO {
		aH = bA
		aI = 2
		goto d
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		aH = cP
		aI = 3
		goto d
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if j == 0 {
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j-4)))
	cS = cR & 3
	if cS == 1 {
		goto w
	}
	cT = -8
	if cS != 0 {
		goto cG
	}
	cU = cT
cH:
	cV = cR&cT + cU
cI:
	bB = S & 1
	bC = cV
	goto ah
w:
	cV = 0
	goto cI
cG:
	cU = -4
	goto cH
ai:
	m.StepsLeft = b - 1
	Fn4609(m, T, bC, bB)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = j
		l = bB
		n = bC
		o = T
		p = 6
		goto a
	}
	goto aj
ak:
	m.G0 = g + 16
	m.StepsLeft = b
	return j
}
func Fn4477(m *base.Module, l0 int32) {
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
	R = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	w = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	if aM == 0 {
		goto D
	}
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	T = aO + 616
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if aP != 0 {
		U = T
		goto A
	}
	goto y
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+32)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	V = aS
	goto B
l:
	if W != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	h = Fn9851(m, e, ac)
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
	bD = *(*int32)(unsafe.Add(a, _consts[19]))
	D = bD
	E = q
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16959708, E)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	H = b9
	I = s
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16959664, I)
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
	Fn4013(m, 16901297, 0)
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
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bO, bP, bQ, bR, bS, g, bT, bU, bV, bW, bX, bY, k, L, q int32
	var aR, af, ag, bZ, b0, b1, b2, b3, b4, b5, l, b6, b7, aS, c, b8 int32
	var aT, r, b9, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aU, co, cp, aV, ah, cq, ai, aW, aj, ak, cr, aX, cs, aY int32
	var s, ct, cu, cv, cw, cx, aZ, cy, cz, cA, cB, cC, al, cD, e, cE int32
	var am, cF, cG, cH, n, cI, cJ, cK, cL, a0, a1, a2, a3, cM, an, a4 int32
	var cN, cO, N, ao, cP, a5, cQ, cR, cS, cT, cU, O, cV, cW, cX, cY int32
	var ap, aq, t, a6, cZ, c0, c1, c2, c3, c4, c5, a7, c6, c7, ar, as int32
	var c8, a8, c9, da, a9, db, dc, dd, de, df, dg, dh, P, di, dj, dk int32
	var ba, bb, dl, bc, dm, u, v, dn, at, do, bd, Q, dp, dq, be, bf int32
	var bg, bh, dr, au, bi, ds, dt, R, S, av, du, bj, dv, dw, dx, dy int32
	var dz, T, dA, dB, dC, dD, aw, ax, w, bk, dE, dF, dG, dH, dI, dJ int32
	var dK, bl, dL, dM, ay, az, dN, bm, dO, dP, bn, dQ, dR, dS, dT, dU int32
	var dV, dW, U, dX, dY, dZ, bo, d0, bp, d1, x, y, bq, d2, br, d3 int32
	var d4, bs, bt, bu, bv, d5, aA, bw, d6, d7, V, W, aB, d8, bx, d9 int32
	var ea, eb, ec, ed, X, ee, ef, eg, eh, aC, aD, z, by, ei, ej, ek int32
	var el, em, en, eo, bz, ep, eq, aE, aF, er, bA, es, et, bB, eu, ev int32
	var ew, ex, ey, ez, eA, Y, eB, eC, eD, bC, eE, bD, eF, A, o, Z int32
	var eG, eH, bE, bF, bG, bH, eI, aG, eJ, aH, eK, eL, aI, aJ, eM, bI int32
	var eN, eO, eP, eQ, eR, aa, eS, eT, eU, eV, aK, aL, ab, bJ, eW, eX int32
	var eY, eZ, e0, e1, e2, bK, e3, e4, aM, aN, e5, bL, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ac, ff, fg, fh, fi, fj, fk, B, C, D, E int32
	var F, G, fl, fm, fn, fo, fp, fq, h, fr, fs, ft int32
	var fu, fv, fw, f, p, aO, fx, d, bM, aP, i, bN, aQ, ad, ae, fy float64
	var H, I, J float64
	_ = e6
	K = 0
	bO = m.G1
	if bO == 2 {
		goto o
	}
	k = l0
	L = l1
	f = l2
	p = l3
	q = l4
	aR = K
	af = K
	ag = K
	aO = float64(0)
p:
	bZ = m.G1
	if bZ == 2 {
		goto q
	}
	l = K
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	c = aR
t:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(l == aT) != 0 {
		goto u
	}
	e = af
v:
	cE = m.G1
	if cE != 0 {
		goto w
	}
	am = base.B2i32(e == 0)
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	n = am
	d = aO
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	N = k
	ao = L
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	bc = N
D:
	dm = m.G1
	if dm == 0 {
		goto a
	}
	u = bc
	v = ao
E:
	dn = m.G1
	if dn != 0 {
		goto F
	}
	at = base.B2i32(q == 0)
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	Q = at
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	R = u
	S = v
	aP = p
	av = Q
K:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
	bp = R
M:
	d1 = m.G1
	if d1 == 0 {
		goto a
	}
	x = bp
	y = S
	i = aP
	bq = av
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	V = x
	W = y
	aQ = f
	aB = bq
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	bD = V
R:
	eF = m.G1
	if eF == 0 {
		goto a
	}
	A = bD
	o = W
	ad = aQ
	ae = i
	Z = aB
d:
	eG = m.G1
	if eG == 0 {
		goto S
	}
	aH = Z
T:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	aI = A
	aJ = aH
V:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 4) != 0 {
		goto W
	}
f:
	fj = m.G1
	if fj == 0 {
		goto X
	}
a:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 48
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	fu = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(g)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fw = *(*float64)(unsafe.Add(a, uint32(g)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = bT
	L = bY
	f = fu
	p = fv
	q = bU
	aR = bV
	af = bW
	ag = bX
	aO = fw
	goto p
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = G
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = F
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 48
	m.StepsLeft = b
	return
q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	l = b5
	goto r
s:
	b7 = m.G0
	aS = b7 - 128
	m.G0 = aS
	c = aS
	goto t
u:
	r = 0
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	j = k
ab:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ac
	}
	aU = r
ad:
	if base.B2i32(cg == 0)|base.B2i32(aU == 0) != 0 {
		goto ae
	}
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cD = m.G1
	if cD == 1 {
		B = k
		C = L
		H = f
		I = p
		D = q
		E = af
		F = ag
		J = aO
		G = 0
		goto b
	}
	e = al
	goto v
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	j = cf
	goto ab
ah:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aZ
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = j
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aZ
	al = 0
	goto e
ac:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aU = cn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ah
	}
	goto af
ag:
	m.StepsLeft = b - 1
	aV = Fn9834(m, j, 61)
	a = m.M
	b = m.StepsLeft
	if j == aV {
		goto ai
	}
	ah = aV - j
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah+j))))
	if cq != 0 {
		s = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[62]))
	if ai == 0 {
		s = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aW == 0 {
		s = r
		goto c
	}
	aj = aW
	ak = ai + 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cr = Fn9842(m, j, aj, ah)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aY != 0 {
		aj = aY
		ak = ak + 4
		goto aj
	}
	s = r
c:
	al = s
	goto e
ai:
	al = 0
	goto e
am:
	s = aX + 1
	goto c
ak:
	aX = aj + ah
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cs == 61 {
		goto am
	}
	goto al
w:
	am = ag
	goto x
y:
	if am != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cG == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fx = Fn8413(m, e, c+124)
	a = m.M
	b = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = base.B2i32(cH == 0)
	d = fx
	goto z
A:
	if n == 0 {
		goto an
	}
ao:
	cL = m.G0
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a0 != 0 {
		an = a0
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cL-16)+12)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		an = a2
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	an = cM
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(an+312)))
	cN = base.B2i32(a4&-3 == 0)
	if a4&-3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cO = *(*int32)(unsafe.Add(a, _consts[57]))
	N = cO
	ao = cN
	goto B
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cK == 0 {
		u = k
		v = L
		goto E
	}
	goto ao
C:
	a5 = 0
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	ap = N
	aq = 17000627
	t = c
	a6 = a5
aq:
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	a7 = a5
as:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	as = a6
au:
	c8 = m.G1
	a8 = 0
	if base.B2i32(c8 == a8)|base.B2i32(a7 == a8) != 0 {
		goto av
	}
	a9 = t
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = 1
	dl = m.G1
	if dl == bb {
		B = N
		C = ao
		H = f
		I = p
		D = q
		E = e
		F = n
		J = d
		G = bb
		goto b
	}
	bc = ba
	goto D
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ap = cV
	aq = cW
	t = cX
	a6 = cY
	goto aq
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	ba = 0
	goto h
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a7 = c5
	goto as
at:
	c7 = m.G0
	ar = c7 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = t
	as = ar
	goto au
av:
	m.StepsLeft = b - 1
	c9 = Fn9677(m, ap, aq, t)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	a9 = c9
	goto aw
ax:
	m.G0 = as + 16
	ba = a9
	goto h
F:
	at = q
	goto G
H:
	if at == 0 {
		goto az
	}
aA:
	Q = base.B2i32(base.F64_ge(f, d) == 0)
	goto I
az:
	bd = base.F64_eq(d, float64(0))
	if bd != 0 {
		A = u
		o = v
		ad = f
		ae = p
		Z = bd
		goto d
	}
	goto aA
J:
	if Q != 0 {
		x = u
		y = v
		i = p
		bq = Q
		goto N
	}
	dq = m.G0
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	if be != 0 {
		au = be
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dq-16)+12)) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if bh == bg {
		au = bg
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	au = dr
i:
	bi = *(*int32)(unsafe.Add(a, uint32(au+312)))
	ds = base.B2i32(bi&-3 == 0)
	if bi&-3 == 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(c+104))) = f
	*(*float64)(unsafe.Add(a, uint32(c+96))) = bM
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	dt = *(*int32)(unsafe.Add(a, _consts[57]))
	R = dt
	S = c + 80
	aP = bM
	av = ds
	goto K
L:
	bj = 0
	dv = m.G1
	if dv == 2 {
		goto aB
	}
	aw = R
	ax = 17009247
	w = S
	bk = bj
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	bl = bj
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	az = bk
aG:
	dN = m.G1
	bm = 0
	if base.B2i32(dN == bm)|base.B2i32(bl == bm) != 0 {
		goto aH
	}
	bn = w
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		B = R
		C = S
		H = f
		I = aP
		D = av
		E = e
		F = n
		J = d
		G = 2
		goto b
	}
	bp = bo
	goto M
aB:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aw = dA
	ax = dB
	w = dC
	bk = dD
	goto aC
aK:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bo = 0
	goto j
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bl = dK
	goto aE
aF:
	dM = m.G0
	ay = dM - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = w
	az = ay
	goto aG
aH:
	m.StepsLeft = b - 1
	dO = Fn9677(m, aw, ax, w)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aK
	}
	bn = dO
	goto aI
aJ:
	m.G0 = az + 16
	bo = bn
	goto j
O:
	br = base.F64_eq(i, float64(0))
	if br != 0 {
		A = x
		o = y
		ad = f
		ae = i
		Z = br
		goto d
	}
	d3 = base.B2i32(base.F64_lt(i, d) == 0)
	if base.F64_lt(i, d) == 0 {
		A = x
		o = y
		ad = f
		ae = i
		Z = d3
		goto d
	}
	d4 = m.G0
	bs = *(*int32)(unsafe.Add(a, _consts[9]))
	if bs != 0 {
		aA = bs
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d4-16)+12)) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if bv == bu {
		aA = bu
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aA = d5
k:
	bw = *(*int32)(unsafe.Add(a, uint32(aA+312)))
	d6 = base.B2i32(bw&-3 == 0)
	if bw&-3 == 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(c+72))) = i
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = bN
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	d7 = *(*int32)(unsafe.Add(a, _consts[57]))
	V = d7
	W = c + 48
	aQ = bN
	aB = d6
	goto P
Q:
	bx = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	aC = V
	aD = 17009175
	z = W
	by = bx
aM:
	ei = m.G1
	if ei == 2 {
		goto aN
	}
	bz = bx
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	aF = by
aQ:
	er = m.G1
	bA = 0
	if base.B2i32(er == bA)|base.B2i32(bz == bA) != 0 {
		goto aR
	}
	bB = z
aS:
	eu = m.G1
	if eu == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eE = m.G1
	if eE == 1 {
		B = V
		C = W
		H = aQ
		I = i
		D = aB
		E = e
		F = n
		J = d
		G = 3
		goto b
	}
	bD = bC
	goto R
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	ef = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aC = ee
	aD = ef
	z = eg
	by = eh
	goto aM
aU:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aF
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bC = 0
	goto l
aN:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bz = eo
	goto aO
aP:
	eq = m.G0
	aE = eq - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = z
	aF = aE
	goto aQ
aR:
	m.StepsLeft = b - 1
	es = Fn9677(m, aC, aD, z)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aU
	}
	bB = es
	goto aS
aT:
	m.G0 = aF + 16
	bC = bB
	goto l
S:
	eH = m.G0
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	if bE != 0 {
		aG = bE
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(eH-16)+12)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		aG = bG
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aG = eI
m:
	eJ = *(*int32)(unsafe.Add(a, uint32(aG+312)))
	aH = base.B2i32(eJ&-3 == 0)
	goto T
U:
	if aH != 0 {
		goto f
	}
	fy = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(c+32))) = fy
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	eL = *(*int32)(unsafe.Add(a, _consts[57]))
	aI = eL
	aJ = c + 16
	goto V
W:
	bI = 0
	eN = m.G1
	if eN == 2 {
		goto aV
	}
	aK = aI
	aL = 17011586
	ab = aJ
	bJ = bI
aW:
	eW = m.G1
	if eW == 2 {
		goto aX
	}
	bK = bI
aY:
	e3 = m.G1
	if e3 == 0 {
		goto aZ
	}
	aN = bJ
a0:
	e5 = m.G1
	bL = 0
	if base.B2i32(e5 == bL)|base.B2i32(bK == bL) != 0 {
		goto a1
	}
a2:
	e8 = m.G1
	if e8 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fi = m.G1
	if fi == 1 {
		B = aI
		C = o
		H = ad
		I = ae
		D = aJ
		E = e
		F = n
		J = d
		G = 4
		goto b
	}
	goto f
aV:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aK = eS
	aL = eT
	ab = eU
	bJ = eV
	goto aW
a4:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aN
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto n
aX:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bK = e2
	goto aY
aZ:
	e4 = m.G0
	aM = e4 - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ab
	aN = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	e6 = Fn9677(m, aK, aL, ab)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto a4
	}
	goto a2
a3:
	m.G0 = aN + 16
	goto n
X:
	*(*float64)(unsafe.Add(a, uint32(o))) = d
	goto a
Y:
	m.G0 = c + 128
	goto Z
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if b0&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	ao = 16785012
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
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
	as = 16802218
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	aw = 16907312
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	aA = 16786476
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
	b1 = *(*int32)(unsafe.Add(a, _consts[68]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[69]))
	b3 = base.B2i32(uint32(a0) < uint32(c))
	if uint32(a0) < uint32(c) {
		i = b3
		j = z
		k = r
		l = o
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[70]))
	b5 = *(*int32)(unsafe.Add(a, _consts[71]))
	S = b5
	s = b4
	goto x
y:
	m.StepsLeft = b - 1
	b7 = Fn9821(m, c, S, s, 4, 2528)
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
	cc = *(*int32)(unsafe.Add(a, _consts[57]))
	T = cc
	goto D
E:
	a7 = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	aD = T
	aE = 17001572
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
	cx = Fn9677(m, aD, aE, y)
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
	c5 = Fn3354(m)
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
		bw = 16930049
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
	d = 16837158
a:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	do = *(*int32)(unsafe.Add(a, _consts[57]))
	aN = do
	aO = f + 16
	goto M
m:
	d = bw
	goto a
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[72])))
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
	bv = 16937949
aQ:
	d = bv
	goto a
aL:
	d = 16930895
	goto a
aM:
	d = 16936521
	goto a
aK:
	d = 16918474
	goto a
aJ:
	d = 16922946
	goto a
aI:
	d = 16928763
	goto a
aH:
	d = 16925460
	goto a
aG:
	d = 16925686
	goto a
aF:
	d = 16929653
	goto a
aE:
	d = 16929284
	goto a
aD:
	d = 16926050
	goto a
aC:
	d = 16926758
	goto a
aB:
	d = 16914471
	goto a
aA:
	d = 16927518
	goto a
ay:
	d = 16930603
	goto a
ax:
	d = 16925469
	goto a
aw:
	d = 16917447
	goto a
av:
	d = 16927486
	goto a
au:
	d = 16914181
	goto a
at:
	d = 16922629
	goto a
as:
	d = 16927898
	goto a
ar:
	d = 16917587
	goto a
aq:
	d = 16930526
	goto a
ap:
	d = 16918418
	goto a
ao:
	d = 16917571
	goto a
aO:
	d = 16937949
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
	aQ = 17011131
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
	dJ = Fn9677(m, aP, aQ, ab)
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
func Fn5016(m *base.Module, l0 int32) {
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
	bz = Fn5017(m, d)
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
	Fn7564(m, h)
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
	bJ = Fn5017(m, q)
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
	bO = *(*int32)(unsafe.Add(a, _consts[54]))
	y = bO
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16848498, 0)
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
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	W = aS
	X = V
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn8087(m, W)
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
	cn = *(*int32)(unsafe.Add(a, _consts[54]))
	A = cn
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, A, 17969328, 0)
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
	cs = *(*int32)(unsafe.Add(a, _consts[54]))
	B = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16862308, 0)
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
	cN = *(*int32)(unsafe.Add(a, _consts[73]))
	cO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	E = cO
	r = cN
	goto aW
aX:
	m.StepsLeft = b - 1
	cQ = Fn4099(m, 16868302, r, E)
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
	cV = *(*int32)(unsafe.Add(a, _consts[74]))
	G = cV
	goto a2
a3:
	m.StepsLeft = b - 1
	cX = Fn8500(m, s, G, 27)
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
	Fn4122(m, s)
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
	Fn4103(m, t)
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
	dh = *(*int32)(unsafe.Add(a, _consts[54]))
	I = dh
	goto am
an:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16848498, 0)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a5
	am = a5
	an = al
	goto be
bf:
	m.StepsLeft = b - 1
	Fn8087(m, am)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[54]))
	K = dQ
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, K, 17969328, 0)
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
	eb = *(*int32)(unsafe.Add(a, _consts[73]))
	ec = *(*int32)(unsafe.Add(a, uint32(j+24)))
	N = ec
	u = eb
	goto bo
bp:
	m.StepsLeft = b - 1
	ee = Fn4099(m, 16868302, u, N)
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
	ej = *(*int32)(unsafe.Add(a, _consts[74]))
	P = ej
	goto bu
bv:
	m.StepsLeft = b - 1
	el = Fn8500(m, v, P, 27)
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
	Fn4122(m, v)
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
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if V == 17969552 {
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
	Fn4019(m, w, 17969552)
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
	Fn9849(m, aU-24)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	bV = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn9849(m, aS)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aT = bS
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	goto d
af:
	aV = 2
	goto ag
x:
	m.StepsLeft = b - 1
	Fn5317(m, c, s, 0, d, t, 2)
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
	b0 = Fn5333(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3105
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
	if Z == 17969552 {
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
	Fn4019(m, Y, 17969552)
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
	cu = Fn5321(m, aa)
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
	Fn4020(m, g, 16829911)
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
	cB = *(*int32)(unsafe.Add(a, _consts[76]))
	av = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16985338, 0)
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
	ax = 3106
	ay = G
	az = 3035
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
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	aB = bd
	aC = aA
	goto aR
aS:
	m.StepsLeft = b - 1
	db = Fn4149(m, aB, ax, ay, az, aj)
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
	Fn4020(m, C, 16829911)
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
	dt = *(*int32)(unsafe.Add(a, _consts[77]))
	ak = dt
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16985367, 0)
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
	dy = *(*int32)(unsafe.Add(a, _consts[76]))
	aJ = dy
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16985138, 0)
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
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4013(m, 16882714, q)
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
func Fn5844(m *base.Module, l0 int32, l1 int32) int32 {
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
	bp = Fn6117(m, v)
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
	ax = *(*int32)(unsafe.Add(a, _consts[78]))
	l = ax
	goto o
p:
	m.StepsLeft = c - 1
	Fn3993(m, l, 16844517, 0)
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
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Q
	aU = *(*int32)(unsafe.Add(a, _consts[43]))
	p = Q
	q = aU
	z = y
	goto K
L:
	m.StepsLeft = c - 1
	aW = Fn4462(m, p, q, 4, 20)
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
	Fn8431(m, f)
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
func Fn5895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, b7, b8, b9, ca, cb, v, cc, cd, ce, cf, Q, R, aU, aV, cg int32
	var ch, ci, cj, ck, cl, cm, j, cn, co, aW, d, I, cp, aX, cq, J int32
	var S, cr, aY, ax, cs, ct, cu, cv, cw, w, cx, cy, cz, cA, cB, cC int32
	var ay, T, U, V, aZ, a0, cD, cE, cF, cG, cH, cI, cJ, az, cK, cL int32
	var aA, a1, cM, cN, cO, W, X, aB, cP, a2, a3, cQ, cR, k, cS, cT int32
	var a4, Y, Z, aC, cU, a5, a6, a7, cV, a8, a9, ba, bb, cW, bc, cX int32
	var cY, bd, be, bf, bg, cZ, c0, c1, c2, c3, c4, x, c5, c6, c7, bh int32
	var c8, e, c9, da, l, c, db, aa, dc, bi, bj, f, dd, de, bk, bl int32
	var df, aD, aE, dg, dh, bm, di, aF, dj, K, L, dk, ab, N, dl, dm int32
	var dn, do, dp, ac, dq, bn, dr, ds, aG, dt, aH, ad, du, bo, aI, dv int32
	var dw, dx, dy, dz, dA, bp, dB, ae, dC, dD, dE, dF, dG, dH, dI, aJ int32
	var dJ, bq, dK, dL, dM, br, bs, dN, bt, dO, dP, dQ, bu, dR, dS, dT int32
	var dU, dV, dW, bv, dX, dY, dZ, d0, af, ag, O, d1, bw, d2, ah, ai int32
	var d3, aK, d4, d5, d6, d7, d8, y, d9, ea, eb, ec, ed, ee, aL, aj int32
	var ak, al, bx, by, ef, eg, eh, ei, ej, ek, el, aM, em, en, aN, bz int32
	var eo, ep, eq, am, an, aO, er, bA, bB, es, et, n, eu, ev, bC, ao int32
	var ap, aP, ew, bD, bE, bF, ex, bG, bH, bI, bJ, ey, bK, ez, eA, bL int32
	var bM, bN, bO, eB, eC, eD, eE, eF, eG, z, eH, eI, eJ, bP, eK, g int32
	var eL, eM, bQ, aq, bR, eN, eO, h, eP, p, q, r, s, eQ, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY int32
	var bS, eZ, e0, aQ, o, e1, B, C, e2, P, i, ar, as, bT, at, bU float64
	var bV, bW, e3, au, av, D, E, aR, bX, e4, aS, e5, aT, e6, F, bY float64
	var bZ, b0, b1, b2, b3, G, H, e7, b4, b5, t, u float64
	var b6 int64
	aw = 0
	bS = float64(0)
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	Q = l0
	R = l1
	aU = aw
	aV = aw
	aQ = bS
	o = bS
o:
	cg = m.G1
	if cg == 2 {
		goto p
	}
	j = aw
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	d = aU
	I = aV
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	J = Q
	S = R
	B = aQ
u:
	cr = m.G1
	aY = 0
	if base.B2i32(cr == aY)|base.B2i32(j == aY) != 0 {
		goto v
	}
	e = S
w:
	c9 = m.G1
	if c9 == 0 {
		goto x
	}
	l = J
	c = e
	C = B
y:
	db = m.G1
	if db != 0 {
		goto z
	}
	aa = base.B2i32(c&1 == 0)
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	f = aa
C:
	dd = m.G1
	if dd == 0 {
		goto D
	}
	aE = l
	au = C
	av = o
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	aF = c
G:
	dj = m.G1
	if dj == 0 {
		h = aF
		goto a
	}
	K = aE
	L = aF
	D = au
	E = av
c:
	dk = m.G1
	if dk == 0 {
		goto H
	}
	ab = K
	N = L
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
	ac = ab
M:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	aG = N
O:
	dt = m.G1
	if dt == 0 {
		h = aG
		goto a
	}
	aH = ac
	ad = aG
	aR = D
	bX = E
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	aI = aH
	aS = bX
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	b3 = aR
T:
	af = aI
	ag = ad
	O = f
	G = b3
	H = aS
d:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	ah = af
	ai = ag
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	g = ai
X:
	eL = m.G1
	if eL == 0 {
		goto Y
	}
Z:
	bQ = ah
	aq = g
	bR = O
	b4 = G
	b5 = H
aa:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
ac:
	h = aq
a:
	eP = m.G1
	if eP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 32
	cb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*float64)(unsafe.Add(a, uint32(v)+12))
	e0 = *(*float64)(unsafe.Add(a, uint32(v)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = cc
	R = cf
	aU = cd
	aV = ce
	aQ = eZ
	o = e0
	goto o
b:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = s
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(A)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = r
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 32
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
	j = cm
	goto q
r:
	co = m.G0
	aW = co - 16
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
	e1 = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	cq = *(*int32)(unsafe.Add(a, _consts[43]))
	J = aX
	S = cq
	B = e1
	goto u
v:
	ax = 0
	cs = m.G1
	if cs == 2 {
		goto ae
	}
	ay = J
	T = S
	U = 4
	V = 20
	aZ = ax
	a0 = ax
af:
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	az = ax
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	W = ay
	X = aZ
	aB = a0
aj:
	cP = m.G1
	a2 = 0
	if base.B2i32(cP == a2)|base.B2i32(az == a2) != 0 {
		goto ak
	}
	k = W
al:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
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
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(cV&64 == 0)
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
	cY = m.G1
	if cY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c8 = m.G1
	if c8 == 1 {
		p = J
		q = S
		r = I
		t = B
		u = o
		s = 0
		goto b
	}
	e = bh
	goto w
ae:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ay = cx
	T = cC
	U = cy
	V = cz
	aZ = cA
	a0 = cB
	goto af
h:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bg
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aB
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	bh = 0
	goto g
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	az = cJ
	goto ah
ai:
	cL = m.G0
	aA = cL - 16
	m.G0 = aA
	a1 = 12
	cM = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+a1)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+328)))
	W = cO
	X = aA
	aB = aA + a1
	goto aj
ak:
	a3 = 1
	m.StepsLeft = b - 1
	cQ = Fn4460(m, W, T, U, a3, V, aB)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a3 {
		bd = W
		be = U
		bf = V
		bg = 0
		goto h
	}
	k = cQ
	goto al
am:
	a8 = U
	a9 = V
	ba = T
	goto ao
e:
	Z = int32(uint32(a4-12) >> 2)
	aC = 127
	cU = base.B2i32(uint32(Z) < uint32(aC))
	if uint32(Z) < uint32(aC) {
		goto au
	}
	a5 = aC
av:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = a5<<19 | 1610612736
	a6 = cU
	a7 = Z
	goto an
au:
	a5 = Z
	goto av
ap:
	bb = cS
	goto aq
ar:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(az == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn4461(m, k)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cX = m.G1
	if cX == bc {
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
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if da&8 == 0 {
		bQ = J
		aq = e
		bR = I
		b4 = B
		b5 = o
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
	e2 = *(*float64)(unsafe.Add(a, uint32(bj)))
	af = bj
	ag = bi
	O = aa
	G = base.F64_convert_i32_s(bi)
	H = e2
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
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	switch de&31 - 4 {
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
		bX = o
		goto P
	}
	bk = 12
	P = *(*float64)(unsafe.Add(a, uint32(l+bk)))
	i = *(*float64)(unsafe.Add(a, uint32(c+bk)))
	b6 = base.I64_reinterpret_f64(i)
	bl = base.I32_wrap_i64(int64(uint64(b6)>>52)) & 2047
	if uint32(bl) <= 1074 {
		goto ay
	}
	bV = i
az:
	bW = bV
aA:
	df = base.B2i32(base.F64_lt(P, float64(0)) == 0)
	if base.F64_lt(P, float64(0)) == 0 {
		af = df
		ag = c
		O = f
		G = i
		H = P
		goto d
	}
	aD = base.F64_eq(i, bW)
	if aD != 0 {
		af = aD
		ag = c
		O = f
		G = i
		H = P
		goto d
	}
	m.StepsLeft = b - 1
	e3 = Fn9790(m, base.F64_neg(P), i)
	a = m.M
	b = m.StepsLeft
	aE = aD
	au = i
	av = e3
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
	bT = base.F64_add(ar, as)
	if base.F64_le(as, float64(-0.5)) == 0 {
		at = bT
		goto i
	}
	at = base.F64_add(bT, float64(1))
i:
	if b6 < 0 {
		goto aD
	}
	bU = at
aE:
	bV = bU
	goto az
aB:
	bW = base.F64_mul(i, float64(0))
	goto aA
aC:
	at = base.F64_add(base.F64_add(ar, as), float64(-1))
	goto i
aD:
	bU = base.F64_neg(at)
	goto aE
F:
	m.StepsLeft = b - 1
	dh = Fn3490(m, av, au)
	a = m.M
	b = m.StepsLeft
	bm = 1
	di = m.G1
	if di == bm {
		p = aE
		q = c
		r = f
		t = au
		u = av
		s = bm
		goto b
	}
	aF = dh
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ab = d + 12
	N = d + 8
	goto I
J:
	m.StepsLeft = b - 1
	Fn5883(m, ab, N)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		p = ab
		q = N
		r = f
		t = D
		u = E
		s = 2
		goto b
	}
	goto K
L:
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = dp
	goto M
N:
	bn = 1
	m.StepsLeft = b - 1
	dr = Fn8625(m, ac, 134, bn, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == bn {
		p = ac
		q = N
		r = f
		t = D
		u = E
		s = 3
		goto b
	}
	aG = dr
	goto O
Q:
	bo = aH + 12
	e4 = *(*float64)(unsafe.Add(a, uint32(bo)))
	aI = bo
	aS = e4
	goto R
S:
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	ae = ad
	aT = float64(0)
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	aJ = 0
aI:
	dJ = m.G1
	bq = 0
	if base.B2i32(dJ == bq)|base.B2i32(aJ == bq) != 0 {
		goto aJ
	}
	F = aT
aK:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto aL
	}
	br = base.F64_ne(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if br != 0 {
		goto aN
	}
	bs = 1
aO:
	if bs != 0 {
		goto aP
	}
	b0 = F
aQ:
	dQ = m.G1
	if dQ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		p = aI
		q = ad
		r = f
		t = aR
		u = aS
		s = 4
		goto b
	}
	b3 = b2
	goto T
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)))
	e5 = *(*float64)(unsafe.Add(a, uint32(bp)+4))
	ae = dB
	aT = e5
	goto aG
k:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bu
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	*(*float64)(unsafe.Add(a, uint32(bv)+4)) = b1
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	b2 = float64(0)
	goto j
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aJ = dI
	goto aI
aJ:
	m.StepsLeft = b - 1
	e6 = Fn3301(m, ae)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		b1 = aT
		bu = 0
		goto k
	}
	F = e6
	goto aK
aL:
	br = ae
	goto aM
aN:
	bs = dL
	goto aO
aP:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aJ == 1) != 0 {
		goto aS
	}
aT:
	dP = m.G1
	if dP != 0 {
		goto aU
	}
	if base.F64_lt(F, float64(0)) != 0 {
		goto aV
	}
	bY = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	bZ = bY
aX:
	b0 = bZ
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dO = m.G1
	if dO == bt {
		b1 = F
		bu = bt
		goto k
	}
	goto aT
aU:
	bZ = F
	goto aX
aV:
	bY = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	b2 = b0
	goto j
U:
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	d2 = *(*int32)(unsafe.Add(a, _consts[43]))
	ah = bw
	ai = d2
	goto V
W:
	aK = 0
	d4 = m.G1
	if d4 == 2 {
		goto aY
	}
	aL = ah
	aj = ai
	ak = 4
	al = 20
	bx = aK
	by = aK
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	aM = aK
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	am = aL
	an = bx
	aO = by
a3:
	er = m.G1
	bA = 0
	if base.B2i32(er == bA)|base.B2i32(aM == bA) != 0 {
		goto a4
	}
	n = am
a5:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto a6
	}
	bC = *(*int32)(unsafe.Add(a, uint32(an)+12))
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
	bE = ao
	bF = bC
a7:
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	bG = bE
	bH = bF
	bI = base.B2i32(ex&64 == 0)
a8:
	if bI != 0 {
		goto a9
	}
	bJ = 1
ba:
	if bJ != 0 {
		goto bb
	}
bc:
	eA = m.G1
	if eA == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eK = m.G1
	if eK == 1 {
		p = ah
		q = ai
		r = O
		t = G
		u = H
		s = 5
		goto b
	}
	g = bP
	goto X
aY:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 24
	d8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aL = d9
	aj = ee
	ak = ea
	al = eb
	bx = ec
	by = ed
	goto aZ
m:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bO
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aO
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 24
	bP = 0
	goto l
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aM = el
	goto a1
a2:
	en = m.G0
	aN = en - 16
	m.G0 = aN
	bz = 12
	eo = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+bz)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	am = eq
	an = aN
	aO = aN + bz
	goto a3
a4:
	bB = 1
	m.StepsLeft = b - 1
	es = Fn4460(m, am, aj, ak, bB, al, aO)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bB {
		bL = am
		bM = ak
		bN = al
		bO = 0
		goto m
	}
	n = es
	goto a5
a6:
	bG = ak
	bH = al
	bI = aj
	goto a8
f:
	ap = int32(uint32(bC-12) >> 2)
	aP = 127
	ew = base.B2i32(uint32(ap) < uint32(aP))
	if uint32(ap) < uint32(aP) {
		goto be
	}
	bD = aP
bf:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bD<<19 | 1610612736
	bE = ew
	bF = ap
	goto a7
be:
	bD = ap
	goto bf
a9:
	bJ = eu
	goto ba
bb:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aM == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn4461(m, n)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ez = m.G1
	if ez == bK {
		bL = n
		bM = bG
		bN = bH
		bO = bK
		goto m
	}
	goto bh
bd:
	m.G0 = an + 16
	bP = n
	goto l
Y:
	m.StepsLeft = b - 1
	e7 = Fn9790(m, H, G)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(g+12))) = e7
	if g == 0 {
		h = g
		goto a
	}
	if g&3 != 0 {
		h = g
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eM&8 != 0 {
		h = g
		goto a
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn8431(m, aq)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		p = bQ
		q = aq
		r = bR
		t = b4
		u = b5
		s = 6
		goto b
	}
	goto ac
ad:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn6304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, q, ak, al, am, an, ao, ap, d, L, N int32
	var y, O, P, aq, ar, as, at, au, av, aw, e, ax, ay, Q, R, S int32
	var az, G, r, c, u, aA, T, aB, aC, f, aD, aE, aF, U, aG, H int32
	var aH, V, aI, z, o, aJ, A, aK, aL, B, aM, W, X, aN, I, v int32
	var aO, aP, aQ, g, aR, aS, Y, aT, aU, s, aV, aW, C, aX, D, aY int32
	var aZ, Z, a0, J, aa, E, w, x, a1, ab, a2, a3, a4, n, a5, a6 int32
	var a7, a8, K, a9, ba, F, bb, bc, bd, be, ac, ad, ae, bf, bg, h int32
	var i, j, k, l, bh, bi, bj, bk, bl, bm, t, bn, bo, bp int32
	p = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	d = l0
	L = p
	N = p
	y = p
	O = p
	P = p
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	e = p
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	G = L
	r = N
	c = O
	u = P
h:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(e == T) != 0 {
		goto i
	}
	f = G
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
l:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	H = y
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	z = H
	o = u
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	A = z
r:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	B = A
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	I = f
	v = r
w:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	g = I
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	s = B
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	C = v
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	D = C
G:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	Z = D
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	E = g
	w = Z
	x = o
L:
	a1 = m.G1
	if E != 0 {
		goto M
	}
	ab = 1
N:
	if ab != 0 {
		goto O
	}
	ae = w
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = ak
	L = ap
	N = al
	y = an
	O = am
	P = ao
	goto d
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = l
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto f
g:
	ay = m.G0
	Q = ay - 48
	m.G0 = Q
	R = d + 128
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	G = S
	r = R
	c = Q
	u = az
	goto h
i:
	m.StepsLeft = b - 1
	aB = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		h = G
		i = r
		j = y
		k = u
		l = 0
		goto a
	}
	f = aB
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 34359738368
	goto l
m:
	m.StepsLeft = b - 1
	aF = Fn4537(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	U = 1
	aG = m.G1
	if aG == U {
		h = f
		i = r
		j = y
		k = u
		l = U
		goto a
	}
	H = aF
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	V = d + 241
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	z = base.B2i32(aI&1 == 0)
	o = V
	goto p
q:
	if z != 0 {
		B = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15681
	A = c + 32
	goto r
s:
	m.StepsLeft = b - 1
	Fn6204(m, d, 17001640, A)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = f
		i = r
		j = A
		k = o
		l = 2
		goto a
	}
	goto t
v:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	X = W + 4
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	I = X
	v = aN
	goto w
x:
	m.StepsLeft = b - 1
	aP = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		h = I
		i = v
		j = B
		k = o
		l = 3
		goto a
	}
	g = aP
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 34359738368
	goto A
B:
	Y = 4
	m.StepsLeft = b - 1
	aT = Fn4537(m, 8, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = g
		i = v
		j = B
		k = o
		l = Y
		goto a
	}
	s = aT
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	C = base.B2i32(aW&1 == 0)
	goto E
F:
	if C != 0 {
		Z = C
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15682
	D = c + 16
	goto G
H:
	m.StepsLeft = b - 1
	Fn6204(m, d, 17001640, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = g
		i = D
		j = s
		k = o
		l = 5
		goto a
	}
	goto I
K:
	J = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = g
	aa = *(*int32)(unsafe.Add(a, uint32(J+8)))
	E = base.B2i32(aa == 0)
	w = J
	x = aa
	goto L
M:
	ab = a1
	goto N
O:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	n = E
S:
	a5 = m.G1
	if a5 == 0 {
		goto T
	}
U:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
	K = w
W:
	a9 = m.G1
	if a9 == 0 {
		goto X
	}
	F = K
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
aa:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
b:
	be = m.G1
	if be == 0 {
		goto ac
	}
	ad = F
ad:
	ae = ad
	goto P
R:
	m.StepsLeft = b - 1
	a3 = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = E
		i = w
		j = s
		k = x
		l = 6
		goto a
	}
	n = a3
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 34359738368
	goto U
V:
	m.StepsLeft = b - 1
	a7 = Fn4537(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = n
		i = w
		j = s
		k = x
		l = 7
		goto a
	}
	K = a7
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	F = base.B2i32(ba&1 == 0)
	goto Y
Z:
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 15684
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6204(m, d, 17001640, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = n
		i = F
		j = s
		k = x
		l = 8
		goto a
	}
	goto b
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = n
	ad = ac
	goto ad
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.G0 = c + 48
	m.StepsLeft = b
	return bg
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dc = Fn6424(m, Z, aa)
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
	dk = Fn5901(m, O)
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
	dK = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	dL = Fn4579(m, 24)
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
	dO = Fn4463(m, Q, 8199, 24)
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
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bV
	ak = bV
	goto aw
ax:
	m.StepsLeft = b - 1
	dT = Fn4462(m, ak, aj, 7, 24)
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
	dX = Fn4537(m, 0, 4)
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
	ed = Fn3065(m, b4, p)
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
	eH = Fn4613(m, ap, U, 4, ao)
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
	eL = Fn6077(m, d)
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
	fm = Fn4613(m, ax, V, 4, aw)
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
	fq = Fn6077(m, e)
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
	fE = *(*int32)(unsafe.Add(a, _consts[80]))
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
	W = 3609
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
	f2 = Fn6413(m, W, bp, cD, -1)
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
	cE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = cE
	bv = X + 8
	bw = cE
	goto bw
bx:
	m.StepsLeft = b - 1
	f6 = Fn8784(m, 4743, bv, bu, bw)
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
	Fn8601(m, aF, 0, cN)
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
	Fn8601(m, aG, aI, aH)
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
func Fn6474(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cy, cz, cA, cB, cC, k, cD, cE, cF, cG, cH, cI, cJ, cK, c int32
	var ae, bC, bD, bE, f, g, h, cL, cM, cN, cO, cP, cQ, cR, i, cS int32
	var cT, bF, bG, bH, cU, cV, bI, J, K, L, cW, aN, aO, aP, af, cX int32
	var bJ, aQ, cY, bK, cZ, c0, bL, N, l, c1, bM, c2, O, c3, c4, c5 int32
	var c6, c7, P, c8, c9, da, db, dc, Q, x, bN, bO, aR, dd, de, df int32
	var dg, dh, di, dj, ag, dk, dl, bP, dm, dn, aS, n, do, ah, dp, bQ int32
	var dq, dr, ai, ds, dt, aj, du, dv, bR, dw, aT, dx, dy, dz, aU, aV int32
	var aW, dA, bS, dB, dC, dD, aX, aY, aZ, a0, a1, dE, dF, dG, dH, dI int32
	var dJ, R, dK, dL, dM, bT, dN, dO, dP, ak, dQ, bU, bV, a2, bW, S int32
	var y, T, d, dR, U, dS, bX, dT, dU, dV, e, dW, bY, dX, a3, dY int32
	var bZ, dZ, al, z, A, d0, am, d1, V, d2, d3, d4, d5, d6, an, d7 int32
	var d8, d9, ea, ao, b0, b1, b2, eb, ec, ed, ee, ef, eg, eh, b3, ei int32
	var ej, a4, b4, b5, b6, b7, b8, ek, ap, el, b9, aq, ca, ar, em, cb int32
	var en, cc, cd, ce, cf, cg, eo, a5, a6, ep, ch, eq, er, es, et, eu int32
	var ev, ew, ex, as, ey, ez, eA, eB, ci, eC, B, eD, cj, eE, eF, eG int32
	var eH, at, eI, eJ, a7, eK, ck, eL, au, a8, a9, av, eM, eN, aw, ax int32
	var ay, az, eO, W, eP, eQ, eR, eS, eT, X, eU, eV, eW, eX, eY, Y int32
	var C, cl, cm, ba, eZ, e0, e1, e2, e3, e4, e5, aA, e6, e7, cn, e8 int32
	var e9, bb, o, fa, aB, fb, co, fc, fd, aC, fe, ff, aD, fg, fh, cp int32
	var fi, bc, fj, fk, fl, bd, be, bf, fm, cq, fn, fo, fp, bg, bh, bi int32
	var bj, bk, fq, fr, fs, ft, fu, fv, Z, fw, fx, fy, fz, fA, bl, bm int32
	var bn, bo, bp, fB, aa, fC, fD, fE, fF, fG, ab, fH, fI, fJ, fK, fL int32
	var ac, D, cr, cs, bq, fM, fN, fO, fP, fQ, fR, fS, aE, fT, fU, ct int32
	var fV, fW, br, p, fX, aF, fY, cu, fZ, f0, aG, f1, f2, aH, f3, f4 int32
	var cv, f5, bs, f6, f7, f8, bt, bu, bv, f9, cw, ga, gb, gc, bw, bx int32
	var by, bz, bA, gd, ge, gf, gg, gh, gi, ad, gj, gk, gl, gm, E, F int32
	var G, H, I, gn, aI, aJ, aK, aL, aM, gp, gq, gr, q, r, s, t int32
	var u, v, gs, gt, gu, gv, gw, gx, w, gy, gz, gA int32
	var cx, bB int64
	_, _, _ = dB, fn, ga
	j = 0
	cy = m.G1
	if cy == 2 {
		goto q
	}
	c = l0
	ae = j
	bC = j
	bD = j
	bE = j
	f = j
	g = j
	h = j
r:
	cL = m.G1
	if cL == 2 {
		goto s
	}
	i = j
t:
	cS = m.G1
	if cS == 0 {
		goto u
	}
	J = bC
	K = bD
	L = bE
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	aP = ae
	af = J
x:
	cX = m.G1
	if af != 0 {
		goto y
	}
	bJ = 1
z:
	aQ = 0
	cY = m.G1
	if base.B2i32(cY == aQ)|base.B2i32(i == aQ) != 0 {
		goto A
	}
	bK = aQ
B:
	if bK != 0 {
		goto C
	}
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	N = aP
	l = af
F:
	c1 = m.G1
	if N != 0 {
		goto G
	}
	bM = 1
H:
	if bM != 0 {
		goto I
	}
J:
	dP = m.G1
	if dP != 0 {
		goto K
	}
	ak = l & 255
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	S = ak
	y = f
	T = g
	d = h
N:
	dR = m.G1
	if dR == 0 {
		goto O
	}
	U = l
P:
	dS = m.G1
	if U != 0 {
		goto Q
	}
	bX = 1
R:
	if bX != 0 {
		goto S
	}
	au = S
	a8 = U
	a9 = y
	av = T
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	aw = au
	ax = a8
	ay = a9
	az = av
V:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	fA = m.G1
	if fA == 0 {
		E = aw
		F = ax
		G = ay
		H = az
		I = d
		goto b
	}
	bl = aw
	bm = ax
	bn = ay
	bo = az
	bp = d
Y:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	E = bl
	F = bm
	G = bn
	H = bo
	I = bp
b:
	gn = m.G1
	if gn == 0 {
		goto ab
	}
	aI = E
	aJ = F
	aK = G
	aL = H
	aM = I
c:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
ad:
	gr = m.G1
	if gr == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = cD
	ae = cE
	bC = cK
	bD = cF
	bE = cG
	f = cH
	g = cI
	h = cJ
	goto r
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = v
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 32
	m.StepsLeft = b
	return 0
s:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	i = cR
	goto t
u:
	cT = m.G0
	bF = 16
	bG = cT - bF
	m.G0 = bG
	bH = c + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+bF))))
	if cU&1 == 0 {
		goto af
	}
	bI = bH
ag:
	J = base.B2i32(c == 0)
	K = bI
	L = bG
	goto v
af:
	cV = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = cV
	goto ag
w:
	if J != 0 {
		aI = ae
		aJ = J
		aK = f
		aL = g
		aM = h
		goto c
	}
	if c&3 != 0 {
		aI = ae
		aJ = J
		aK = f
		aL = g
		aM = h
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = aN & 2048
	if aO != 0 {
		aI = aO
		aJ = aN
		aK = f
		aL = g
		aM = h
		goto c
	}
	aP = aO
	af = base.B2i32(aN&16415 != 16389)
	goto x
y:
	bJ = cX
	goto z
A:
	bK = bJ
	goto B
C:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = aP
		r = af
		s = f
		t = g
		u = h
		v = 0
		goto a
	}
	goto D
E:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	N = base.B2i32(bL&256 == 0)
	l = bL
	goto F
G:
	bM = c1
	goto H
I:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
ai:
	dO = m.G1
	if dO == 0 {
		E = N
		F = l
		G = f
		H = g
		I = h
		goto b
	}
	goto J
ah:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aj
	}
	Q = 16968155
	x = O
	bN = O
	bO = O
	aR = O
ak:
	dd = m.G1
	if dd == 2 {
		goto al
	}
	ag = O
am:
	dk = m.G1
	if dk == 0 {
		goto an
	}
	aS = bN
	n = bO
ao:
	do = m.G1
	if do == 0 {
		goto ap
	}
	ah = aS
aq:
	dp = m.G1
	bQ = 0
	if base.B2i32(dp == bQ)|base.B2i32(ag == bQ) != 0 {
		goto ar
	}
	ai = ah
as:
	ds = m.G1
	if ds == 0 {
		goto at
	}
	aj = aR
au:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ag == 1) != 0 {
		goto av
	}
	aT = x
aw:
	dx = m.G1
	if dx == 0 {
		goto ax
	}
	aU = Q
	aV = aT
	aW = ai
ay:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ag == 2) != 0 {
		goto az
	}
g:
	dD = m.G1
	if dD == 0 {
		goto aA
	}
h:
	bT = 1
	dN = m.G1
	if dN == bT {
		q = N
		r = l
		s = f
		t = g
		u = h
		v = bT
		goto a
	}
	goto ai
aj:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 20
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	da = *(*int32)(unsafe.Add(a, uint32(P)+12))
	db = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c8
	x = dc
	bN = c9
	bO = da
	aR = db
	goto ak
d:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a1
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	goto h
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	ag = dj
	goto am
an:
	dl = m.G0
	bP = dl - 16
	m.G0 = bP
	m.StepsLeft = b - 1
	dm = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aS = base.B2i32(dn == 2)
	n = bP
	goto ao
ap:
	if aS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	ah = n + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	dq = Fn8830(m, ah)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aX = Q
		aY = x
		aZ = ah
		a0 = aR
		a1 = 0
		goto d
	}
	ai = dq
	goto as
at:
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aj = dt
	goto au
av:
	m.StepsLeft = b - 1
	dv = Fn4000(m, 0, ai, aj, Q, x)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dw = m.G1
	if dw == bR {
		aX = Q
		aY = x
		aZ = ai
		a0 = aj
		a1 = bR
		goto d
	}
	aT = dv
	goto aw
ax:
	dy = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	dz = *(*int32)(unsafe.Add(a, _consts[39]))
	aU = dy
	aV = dz
	aW = n + 12
	goto ay
az:
	bS = 1
	m.StepsLeft = b - 1
	dB = Fn8712(m, aU, aV, bS, aW)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bS {
		aX = aU
		aY = aV
		aZ = aW
		a0 = aj
		a1 = 2
		goto d
	}
	goto g
aA:
	m.G0 = n + 16
	goto h
K:
	ak = N
	goto L
M:
	if ak != 0 {
		bl = ak
		bm = l
		bn = f
		bo = g
		bp = h
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K+12)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	cx = *(*int64)(unsafe.Add(a, uint32(bV+16)))
	if cx&1 == 0 {
		goto aB
	}
	a2 = bV + 17
aC:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	S = a2
	y = bU
	T = bW
	d = base.B2i32(bW&60 != 4)
	goto N
aB:
	a2 = base.I32_wrap_i64(cx)
	goto aC
O:
	if d != 0 {
		aw = S
		ax = l
		ay = y
		az = T
		goto V
	}
	U = base.B2i32(l&2048 == 0)
	goto P
Q:
	bX = dS
	goto R
S:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 2) != 0 {
		goto aD
	}
	e = U
aE:
	dW = m.G1
	if dW == 0 {
		goto aF
	}
	al = S
	z = y
	A = T
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	am = al
aI:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 3) != 0 {
		goto aJ
	}
aK:
	ci = am
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	B = ci
aN:
	eD = m.G1
	if B != 0 {
		goto aO
	}
	cj = 1
aP:
	if cj != 0 {
		goto aQ
	}
aR:
	eG = m.G1
	if eG == 0 {
		goto aS
	}
	au = B
	a8 = e
	a9 = z
	av = A
	goto T
aD:
	m.StepsLeft = b - 1
	dU = Fn5439(m, y)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		q = S
		r = U
		s = y
		t = T
		u = d
		v = 2
		goto a
	}
	e = dU
	goto aE
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bB = *(*int64)(unsafe.Add(a, uint32(bY+16)))
	dX = base.B2i32(bB&1 == 0)
	if bB&1 == 0 {
		goto aT
	}
	a3 = bY + 17
aU:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	bZ = dY | 512
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(bZ)
	dZ = *(*int32)(unsafe.Add(a, _consts[9]))
	al = dZ
	z = bZ
	A = dX
	goto aG
aT:
	a3 = base.I32_wrap_i64(bB)
	goto aU
aH:
	if al != 0 {
		ci = al
		goto aL
	}
	am = L + 12
	goto aI
aJ:
	V = 0
	d2 = m.G1
	if d2 == 2 {
		goto aV
	}
	ao = am
	b0 = V
	b1 = V
	b2 = V
aW:
	eb = m.G1
	if eb == 2 {
		goto aX
	}
	b3 = V
aY:
	ei = m.G1
	if ei == 0 {
		goto aZ
	}
	b9 = V
	aq = b0
	ca = b1
	ar = b2
a0:
	em = m.G1
	if em == 0 {
		goto a1
	}
	a6 = ca
a2:
	ep = m.G1
	ch = 0
	if base.B2i32(ep == ch)|base.B2i32(b3 == ch) != 0 {
		goto a3
	}
i:
	er = m.G1
	if er == 0 {
		goto a4
	}
j:
	eB = m.G1
	if eB == 1 {
		q = am
		r = e
		s = z
		t = A
		u = d
		v = 3
		goto a
	}
	goto aK
aV:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	d8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = d7
	b0 = ea
	b1 = d8
	b2 = d9
	goto aW
a5:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	goto j
aX:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	b3 = eh
	goto aY
aZ:
	ej = m.G0
	a4 = ej - 16
	m.G0 = a4
	b4 = *(*int32)(unsafe.Add(a, _consts[56]))
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	if b5 != 0 {
		ap = b5
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b6
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	if b8 == b7 {
		ap = b7
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	ap = ek
k:
	el = *(*int32)(unsafe.Add(a, uint32(b4+44)))
	b9 = base.B2i32(ap != el)
	aq = a4
	ca = ap
	ar = b4
	goto a0
a1:
	if b9 == 0 {
		goto a6
	}
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	if cd != 0 {
		a5 = cd
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if cg == cf {
		a5 = cf
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	a5 = eo
l:
	a6 = a5
	goto a2
a6:
	cb = ar + 48
	en = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = en + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	*(*int32)(unsafe.Add(a, uint32(ao))) = cc
	goto i
a3:
	m.StepsLeft = b - 1
	Fn9086(m, a6, ar, ao)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a5
	}
	goto i
a4:
	m.G0 = aq + 16
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = e
	B = e & 3
	goto aN
aO:
	cj = eD
	goto aP
aQ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 4) != 0 {
		goto a7
	}
a8:
	goto aR
a7:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = B
		r = e
		s = z
		t = A
		u = d
		v = 4
		goto a
	}
	goto a8
aS:
	eH = *(*int32)(unsafe.Add(a, _consts[9]))
	if eH != 0 {
		E = B
		F = e
		G = z
		H = A
		I = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	eI = *(*int32)(unsafe.Add(a, uint32(at+184)))
	eJ = *(*int32)(unsafe.Add(a, uint32(at+44)))
	if eI == eJ {
	}
	a7 = at + 48
	eK = *(*int32)(unsafe.Add(a, uint32(a7)))
	ck = eK - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ck
	*(*int32)(unsafe.Add(a, uint32(L+12))) = ck
	eL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eL == 0 {
		goto a9
	}
ba:
	E = B
	F = e
	G = z
	H = A
	I = d
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(at+44))) = 0
	goto ba
U:
	eN = av | 512
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(eN)
	E = au
	F = a8
	G = a9
	H = av
	I = d
	goto b
W:
	W = 0
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	Y = 16961078
	C = W
	cl = W
	cm = W
	ba = W
bc:
	eZ = m.G1
	if eZ == 2 {
		goto bd
	}
	aA = W
be:
	e6 = m.G1
	if e6 == 0 {
		goto bf
	}
	bb = cl
	o = cm
bg:
	fa = m.G1
	if fa == 0 {
		goto bh
	}
	aB = bb
bi:
	fb = m.G1
	co = 0
	if base.B2i32(fb == co)|base.B2i32(aA == co) != 0 {
		goto bj
	}
	aC = aB
bk:
	fe = m.G1
	if fe == 0 {
		goto bl
	}
	aD = ba
bm:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aA == 1) != 0 {
		goto bn
	}
	bc = C
bo:
	fj = m.G1
	if fj == 0 {
		goto bp
	}
	bd = Y
	be = bc
	bf = aC
bq:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aA == 2) != 0 {
		goto br
	}
m:
	fp = m.G1
	if fp == 0 {
		goto bs
	}
n:
	fz = m.G1
	if fz == 1 {
		q = aw
		r = ax
		s = ay
		t = az
		u = d
		v = 5
		goto a
	}
	goto X
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(X)))
	eV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = eU
	C = eY
	cl = eV
	cm = eW
	ba = eX
	goto bc
e:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bk
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bj
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto n
bd:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aA = e5
	goto be
bf:
	e7 = m.G0
	cn = e7 - 16
	m.G0 = cn
	m.StepsLeft = b - 1
	e8 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bb = base.B2i32(e9 == 2)
	o = cn
	goto bg
bh:
	if bb != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	aB = o + 8
	goto bi
bj:
	m.StepsLeft = b - 1
	fc = Fn8830(m, aB)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bg = Y
		bh = C
		bi = aB
		bj = ba
		bk = 0
		goto e
	}
	aC = fc
	goto bk
bl:
	ff = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = ff
	goto bm
bn:
	m.StepsLeft = b - 1
	fh = Fn4000(m, 0, aC, aD, Y, C)
	a = m.M
	b = m.StepsLeft
	cp = 1
	fi = m.G1
	if fi == cp {
		bg = Y
		bh = C
		bi = aC
		bj = aD
		bk = cp
		goto e
	}
	bc = fh
	goto bo
bp:
	fk = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	fl = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = fk
	be = fl
	bf = o + 12
	goto bq
br:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn8712(m, bd, be, cq, bf)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cq {
		bg = bd
		bh = be
		bi = bf
		bj = aD
		bk = 2
		goto e
	}
	goto m
bs:
	m.G0 = o + 16
	goto n
Z:
	aa = 0
	fC = m.G1
	if fC == 2 {
		goto bt
	}
	ac = 16959019
	D = aa
	cr = aa
	cs = aa
	bq = aa
bu:
	fM = m.G1
	if fM == 2 {
		goto bv
	}
	aE = aa
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	br = cr
	p = cs
by:
	fX = m.G1
	if fX == 0 {
		goto bz
	}
	aF = br
bA:
	fY = m.G1
	cu = 0
	if base.B2i32(fY == cu)|base.B2i32(aE == cu) != 0 {
		goto bB
	}
	aG = aF
bC:
	f1 = m.G1
	if f1 == 0 {
		goto bD
	}
	aH = bq
bE:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aE == 1) != 0 {
		goto bF
	}
	bs = D
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
	bt = ac
	bu = bs
	bv = aG
bI:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aE == 2) != 0 {
		goto bJ
	}
o:
	gc = m.G1
	if gc == 0 {
		goto bK
	}
p:
	gm = m.G1
	if gm == 1 {
		q = bl
		r = bm
		s = bn
		t = bo
		u = bp
		v = 6
		goto a
	}
	goto aa
bt:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	fI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = fH
	D = fL
	cr = fI
	cs = fJ
	bq = fK
	goto bu
f:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bA
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bz
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto p
bv:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aE = fS
	goto bw
bx:
	fU = m.G0
	ct = fU - 16
	m.G0 = ct
	m.StepsLeft = b - 1
	fV = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	br = base.B2i32(fW == 2)
	p = ct
	goto by
bz:
	if br != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	aF = p + 8
	goto bA
bB:
	m.StepsLeft = b - 1
	fZ = Fn8830(m, aF)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bw = ac
		bx = D
		by = aF
		bz = bq
		bA = 0
		goto f
	}
	aG = fZ
	goto bC
bD:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = f2
	goto bE
bF:
	m.StepsLeft = b - 1
	f4 = Fn4000(m, 0, aG, aH, ac, D)
	a = m.M
	b = m.StepsLeft
	cv = 1
	f5 = m.G1
	if f5 == cv {
		bw = ac
		bx = D
		by = aG
		bz = aH
		bA = cv
		goto f
	}
	bs = f4
	goto bG
bH:
	f7 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bs
	f8 = *(*int32)(unsafe.Add(a, _consts[39]))
	bt = f7
	bu = f8
	bv = p + 12
	goto bI
bJ:
	cw = 1
	m.StepsLeft = b - 1
	ga = Fn8712(m, bt, bu, cw, bv)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cw {
		bw = bt
		bx = bu
		by = bv
		bz = aH
		bA = 2
		goto f
	}
	goto o
bK:
	m.G0 = p + 16
	goto p
ab:
	m.G0 = L + 16
	m.StepsLeft = b
	return c
ac:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6509(m *base.Module, l0 int32) int32 {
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
	aB = base.B2i32(x == 18074624)
	if x == 18074624 {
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
	Fn4019(m, I, 18074624)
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
		y = 18725124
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
	aH = 18726620
ax:
	y = aH
	goto b
av:
	y = 18725120
	goto b
au:
	y = 18725116
	goto b
aw:
	aH = 18725052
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
	L = 18074624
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
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aO
	bP = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+328)))
	ai = bR
	aj = ah
	goto aE
aF:
	m.StepsLeft = b - 1
	bT = Fn4474(m, ai, af, ag, L)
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
	Fn4467(m, d, B)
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
	Fn4467(m, d, C)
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
	Fn4467(m, d, D)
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
	Fn4467(m, d, E)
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
	cG = Fn8670(m, R, aZ)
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
	Fn4467(m, d, o)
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
	Fn4020(m, G, 16892237)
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
func Fn6696(m *base.Module, l0 int32, l1 int32) {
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
	aw = base.B2i32(y == 18075296)
	if y == 18075296 {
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
	Fn4019(m, I, 18075296)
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
	bt = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bt
	z = d - -64
	goto y
z:
	m.StepsLeft = b - 1
	bv = Fn4146(m, e, c, 3734, c, z)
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
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	if aC != 0 {
		af = aC
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aH
	bD = *(*int32)(unsafe.Add(a, uint32(aH+76)))
	m.G0 = ag + aG
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	bE = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bE
	A = bD
	B = bB
	C = d + 48
	goto E
F:
	m.StepsLeft = b - 1
	bG = Fn4146(m, L, c, 3734, c, C)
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
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	if aI != 0 {
		ai = aI
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[53]))
	O = b4
	goto al
am:
	m.StepsLeft = b - 1
	b6 = Fn6075(m, p, O)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[48]))
	P = b9
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16986983, 0)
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
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cq = Fn3065(m, 2, Q)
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
	cu = Fn3065(m, 2, G)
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
	cx = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	goto U
V:
	m.StepsLeft = b - 1
	cz = Fn4146(m, 3735, S, 3736, c, d)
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
	Fn4020(m, H, 16874355)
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
func Fn6701(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a3, a4, a5, a6, a7, V, a8, a9, ba, c, ap, o, bb, bc, bd int32
	var be, bf, bg, bh, C, bi, g, bj, bk, aq, ar, as, D, p, bl, W int32
	var at, bm, au, bn, bo, bp, av, bq, X, br, bs, E, F, bt, bu, bv int32
	var bw, bx, by, G, bz, bA, bB, bC, q, h, aw, Y, bD, bE, bF, bG int32
	var bH, bI, bJ, i, bK, bL, Z, e, bM, ax, aa, bN, bO, bP, bQ, bR int32
	var ab, bS, bT, bU, d, ay, az, bV, bW, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, aA, H, j, b4, b5, b6, s, b7, aB, b8, aC, b9, ca, ac, cb int32
	var t, cc, aD, cd, aE, ce, ad, cf, I, cg, ch, ci, aF, cj, ck, aG int32
	var J, aH, cl, cm, cn, aI, co, K, L, N, cp, cq, cr, cs, ct, cu int32
	var ae, cv, cw, cx, aJ, cy, u, cz, aK, cA, O, cB, cC, af, ag, aL int32
	var aM, aN, cD, aO, aP, aQ, aR, P, v, Q, cE, cF, aS, cG, ah, cH int32
	var w, k, l, cI, cJ, cK, n, cL, aT, R, cM, cN, aU, aV, aW, cO int32
	var aX, aY, aZ, cP, cQ, ai, cR, cS, cT, cU, cV, cW, cX, cY, aj, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, a0, c7, c8, c9, da, db, dc, dd, a1 int32
	var de, df, dg, dh, di, dj, dk, x, y, z, A, dl, dm, dn, do, dp int32
	var dq, S, dr, ds, dt, a2, du, dv, B, T, U, dw, dx, dy, ak, al int32
	var am, an, dz, dA, dB, dC, dD, dE, ao, dF, dG, dH int32
	f = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	c = l0
	ap = f
	o = f
j:
	bb = m.G1
	if bb == 2 {
		goto k
	}
	C = f
l:
	bi = m.G1
	if bi != 0 {
		goto m
	}
	g = base.B2i32(c == 0)
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	as = f
	D = g
	p = o
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
r:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(C == au) != 0 {
		goto s
	}
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	E = c
	F = D
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(C == 1) != 0 {
		goto y
	}
z:
	dv = m.G1
	if dv == 0 {
		goto A
	}
	B = E
	T = F
	U = p
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(C == 2) != 0 {
		goto B
	}
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = a8
	ap = a9
	o = ba
	goto j
d:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = an
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return 0
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	C = bh
	goto l
m:
	g = ap
	goto n
o:
	if g != 0 {
		B = c
		T = g
		U = o
		goto c
	}
	if c&3 != 0 {
		B = c
		T = g
		U = o
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		B = c
		T = g
		U = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = aq & -2
	as = ar
	D = ar
	p = aq
	goto p
q:
	W = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 18075296 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if at != 0 {
		W = at
		goto E
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, D, 18075296)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ak = c
		al = D
		am = p
		an = 0
		goto d
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = c + 20
	if p&1 == 0 {
		goto F
	}
	X = av
G:
	br = *(*int32)(unsafe.Add(a, uint32(X+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(X+20)))
	E = base.B2i32(bs&-3 != 0)
	F = br
	goto x
F:
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	X = bq
	goto G
y:
	bu = m.G1
	if bu == 2 {
		goto H
	}
	q = F
	h = E
	aw = f
	Y = f
I:
	bD = m.G1
	if bD == 2 {
		goto J
	}
	i = f
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	e = aw
M:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(i == ax) != 0 {
		goto N
	}
	u = q
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	O = Y
Q:
	cB = m.G1
	if cB == 0 {
		goto R
	}
	P = u
	v = h
	Q = O
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	ah = P
U:
	cH = m.G1
	if cH == 0 {
		aU = ah
		aV = v
		aW = Q
		goto V
	}
	w = ah
	k = v
	l = Q
e:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 2) != 0 {
		goto W
	}
	n = w
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	R = k
Z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
ab:
	aU = n
	aV = R
	aW = l
V:
	cO = m.G1
	if cO == 0 {
		goto ac
	}
	aX = aU
	aY = aV
	aZ = aW
ad:
	cP = m.G1
	if cP == 0 {
		goto ae
	}
	ai = aX
af:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
f:
	a2 = 1
	du = m.G1
	if du == a2 {
		ak = E
		al = F
		am = p
		an = a2
		goto d
	}
	goto z
H:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = bz
	h = bC
	aw = bA
	Y = bB
	goto I
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = A
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = z
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	goto f
J:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	i = bJ
	goto K
L:
	bL = m.G0
	Z = bL - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = q
	e = Z
	goto M
N:
	aa = 0
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	d = q
	ay = aa
	az = aa
ak:
	bV = m.G1
	if bV == 2 {
		goto al
	}
	r = aa
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	H = ay
	j = az
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	s = H
aq:
	b7 = m.G1
	if s != 0 {
		goto ar
	}
	aB = 1
as:
	if aB != 0 {
		goto at
	}
	t = s
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(r == 1) != 0 {
		goto av
	}
	ad = d
aw:
	cf = m.G1
	if cf == 0 {
		goto ax
	}
	I = ad
ay:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 2) != 0 {
		goto az
	}
	aF = I
aA:
	cj = m.G1
	if cj == 0 {
		goto aB
	}
	aG = aF
aC:
	J = aG
	aH = t
aD:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(r == 3) != 0 {
		goto aE
	}
	aI = J
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		x = q
		y = h
		z = Y
		A = 0
		goto a
	}
	u = aJ
	goto O
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = bS
	ay = bU
	az = bT
	goto ak
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = N
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = j
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aJ = 0
	goto g
al:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	r = b1
	goto am
an:
	b3 = m.G0
	aA = b3 - 16
	m.G0 = aA
	H = base.B2i32(d == 0)
	j = aA
	goto ao
ap:
	if H != 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 5 {
		J = d
		aH = H
		goto aD
	}
h:
	b6 = *(*int32)(unsafe.Add(a, _consts[81]))
	s = b6
	goto aq
ar:
	aB = b7
	goto as
at:
	b8 = m.G1
	aC = 0
	if base.B2i32(b8 == aC)|base.B2i32(r == aC) != 0 {
		goto aH
	}
	ac = s
aI:
	cb = m.G1
	if cb == 0 {
		goto aJ
	}
aK:
	t = ac
	goto au
aH:
	m.StepsLeft = b - 1
	b9 = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		K = d
		L = s
		N = 0
		goto b
	}
	ac = b9
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[81])) = ac
	goto aK
av:
	aD = 0
	m.StepsLeft = b - 1
	cd = Fn8763(m, d, t, aD, aD, d)
	a = m.M
	b = m.StepsLeft
	aE = 1
	ce = m.G1
	if ce == aE {
		K = d
		L = t
		N = aE
		goto b
	}
	ad = cd
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	I = j + 12
	goto ay
az:
	m.StepsLeft = b - 1
	ch = Fn7606(m, I)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		K = I
		L = t
		N = 2
		goto b
	}
	aF = ch
	goto aA
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = ck
	goto aC
aE:
	m.StepsLeft = b - 1
	cm = Fn4283(m, J)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		K = J
		L = aH
		N = 3
		goto b
	}
	aI = cm
	goto aF
aG:
	m.G0 = j + 16
	aJ = aI
	goto g
P:
	aK = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	cA = *(*int32)(unsafe.Add(a, _consts[9]))
	O = cA
	goto Q
R:
	if O != 0 {
		w = u
		k = h
		l = O
		goto e
	}
	cC = m.G0
	af = 16
	ag = cC - af
	m.G0 = ag
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(aM+af)))
	aO = *(*int32)(unsafe.Add(a, uint32(cD+32)))
	m.G0 = ag + af
	aP = base.B2i32(aO == aN)
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aO == aN {
		w = aQ
		k = h
		l = aP
		goto e
	}
	if h != 0 {
		goto aL
	}
	aR = 0
aM:
	P = aQ
	v = aR
	Q = aP
	goto S
aL:
	aR = 6
	goto aM
T:
	m.StepsLeft = b - 1
	cF = Fn6697(m, P, v, 0)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cG = m.G1
	if cG == aS {
		x = P
		y = v
		z = Q
		A = aS
		goto a
	}
	ah = cF
	goto U
W:
	m.StepsLeft = b - 1
	cJ = Fn4320(m, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = w
		y = k
		z = l
		A = 2
		goto a
	}
	n = cJ
	goto X
Y:
	if n == 0 {
		aX = n
		aY = k
		aZ = l
		goto ad
	}
	if k != 0 {
		goto aN
	}
	aT = 0
aO:
	R = aT
	goto Z
aN:
	aT = 6
	goto aO
aa:
	m.StepsLeft = b - 1
	Fn5734(m, n, R)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		x = n
		y = R
		z = l
		A = 3
		goto a
	}
	goto ab
ac:
	m.G0 = e + 16
	goto f
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = cQ
	goto af
ag:
	cS = m.G1
	if cS == 2 {
		goto aP
	}
	aj = ai
aQ:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto aR
	}
	a0 = 0
aS:
	if base.B2i32(cZ == 0)|base.B2i32(a0 == 0) != 0 {
		goto aT
	}
aU:
	c8 = m.G1
	if c8 == 0 {
		goto aV
	}
aW:
	dj = m.G1
	if dj == 1 {
		x = ai
		y = aY
		z = aZ
		A = 4
		goto a
	}
	goto ah
aP:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aj = cY
	goto aQ
aX:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + a1
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aj
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a1
	goto aW
aR:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a0 = c6
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4101(m, aj, 16879479)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16874355)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		ak = B
		al = T
		am = U
		an = 2
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, an, j int32
	var ao, ap, aq, ar, as, bh, bi, bj, bk, bl, bm, bn, o, bo, at, au int32
	var av, r, e, k, aw, ax, ay, bp, bq, f, l, g, br, az, p, s int32
	var aA, aB, t, bs, aC, bt, u, E, bu, aD, bv, bw, d, bx, by, aE int32
	var bz, F, G, bA, bB, aF, bC, H, bD, bE, aG, U, V, bF, aH, W int32
	var aI, X, bG, aJ, I, aK, aL, aM, bH, aN, v, J, aO, Y, bI, bJ int32
	var K, bK, bL, bM, h, bN, Z, aP, aa, aQ, ab, aR, bO, w, L, aS int32
	var ac, ad, bP, bQ, N, bR, bS, bT, O, bU, bV, ae, aT, P, aU, aV int32
	var bW, af, bX, aW, aX, ag, ah, ai, Q, aj, bY, bZ, x, R, ak, aY int32
	var aZ, b0, S, a0, a1, a2, b1, al, am, a3, T, b2, b3, b4, a4, b5 int32
	var b6, c, b7, y, z, A, B, C, D, b8, b9, ca, cb, cc, cd, n int32
	var ce, cf, cg int32
	q = 0
	a5 = m.G1
	if a5 == 2 {
		goto c
	}
	an = l0
	j = l1
	ao = l2
	ap = q
	aq = q
	ar = q
	as = q
d:
	bh = m.G1
	if bh == 2 {
		goto e
	}
	o = q
f:
	bo = m.G1
	if bo == 0 {
		goto g
	}
	av = ap
	r = as
h:
	e = an
	k = ao
	aw = av
	ax = aq
	ay = ar
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto j
	}
	f = aw
	l = ax
	g = ay
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	az = g
m:
	p = e
	s = k
	aA = f
	aB = l
	t = az
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto o
	}
	u = aA
	E = aB
p:
	bu = m.G1
	aD = 0
	if base.B2i32(bu == aD)|base.B2i32(o == aD) != 0 {
		goto q
	}
	d = E
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = s
	G = u
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	H = G
x:
	bD = m.G1
	if bD != 0 {
		goto y
	}
	if H != 0 {
		c = H
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = base.B2i32(bE == 0)
z:
	U = H
	V = aG
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	aI = p
	X = t
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	aJ = aI
	I = V
	aK = U
	aL = d
	aM = X
E:
	bH = m.G1
	if bH != 0 {
		goto F
	}
	aN = 1
G:
	v = aJ
	J = aN
	aO = aL
	Y = aM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto I
	}
	K = aO
J:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	h = K
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	aQ = v
	ab = J
	aR = Y
N:
	bO = m.G1
	if bO == 0 {
		c = ab
		goto a
	}
	w = aQ
	L = I
	aS = ab
	ac = h
	ad = aR
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	N = aS
Q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 3) != 0 {
		goto R
	}
	O = N
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	ae = w
	aT = L
	P = O
	aU = ac
	aV = ad
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	aW = aU
	aX = aV
W:
	ag = ae
	ah = aT
	ai = P
	Q = aW
	aj = aX
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	x = ag
	R = ah
	ak = ai
	aY = Q
	aZ = aj
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	al = x
	am = ak
	a3 = aY
	T = aZ
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 4) != 0 {
		goto ac
	}
	a4 = am
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
af:
	c = a4
a:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 28
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = ba
	j = bg
	ao = bb
	ap = bc
	aq = bd
	ar = be
	as = bf
	goto d
b:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = D
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 28
	m.StepsLeft = b
	return 0
e:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = bn
	goto f
g:
	at = m.G0
	au = at - 16
	m.G0 = au
	av = at
	r = au
	goto h
j:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	l = 20
	g = bq - 5
	goto k
l:
	switch g {
	case 0:
		w = e
		L = k
		aS = f
		ac = l
		ad = g
		goto O
	case 1:
		x = e
		R = k
		ak = f
		aY = l
		aZ = g
		goto Z
	case 2:
		ae = e
		aT = k
		P = f
		aU = l
		aV = g
		goto U
	case 3:
	case 4:
		aJ = e
		I = k
		aK = f
		aL = l
		aM = g
		goto E
	case 5:
		ag = e
		ah = k
		ai = f
		Q = l
		aj = g
		goto X
	default:
		c = f
		goto a
	}
	az = 0
	goto m
o:
	aC = p + 4
	bt = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aC
	E = bt
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn7078(m, E, j, s)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		y = p
		z = s
		A = u
		B = E
		C = t
		D = 0
		goto b
	}
	d = bv
	goto r
s:
	if d < 0 {
		goto ah
	}
	if d == 2 {
		goto ai
	}
	goto t
ah:
	c = d
	goto a
ai:
	c = d
	goto a
u:
	aE = 0
	if s == aE {
		U = u
		V = aE
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	F = bz
	G = r + 12
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn7084(m, F, G, j)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bC = m.G1
	if bC == aF {
		y = p
		z = F
		A = G
		B = d
		C = t
		D = aF
		goto b
	}
	H = bB
	goto x
y:
	aG = F
	goto z
B:
	aH = d | t
	W = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if W != 0 {
		p = W
		s = V
		aA = U
		aB = d
		t = aH
		goto n
	}
	aI = W
	X = aH
	goto C
D:
	c = X
	goto a
F:
	aN = aK
	goto G
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = bJ
	goto J
K:
	m.StepsLeft = b - 1
	bL = Fn7078(m, K, j, I)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		y = v
		z = I
		A = J
		B = K
		C = Y
		D = 2
		goto b
	}
	h = bL
	goto L
M:
	if h < 0 {
		goto aj
	}
	Z = base.B2i32(h != 2)
	if Z == 0 {
		goto ak
	}
	aP = J & h
	aa = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aa != 0 {
		v = aa
		J = aP
		aO = h
		Y = Z
		goto H
	}
	aQ = aa
	ab = aP
	aR = Z
	goto N
aj:
	c = h
	goto a
ak:
	c = h
	goto a
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = bQ
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn7078(m, N, j, L)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = w
		z = L
		A = N
		B = ac
		C = ad
		D = 3
		goto b
	}
	O = bS
	goto S
T:
	if O != 1 {
		c = O
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	c = base.B2i32(bV != 0)
	goto a
V:
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bX = base.B2i32(base.I32_popcnt(af) != 1)
	if base.I32_popcnt(af) != 1 {
		c = P
		goto a
	}
	if 3 < uint32(base.I32_ctz(af)-10) {
		c = P
		goto a
	}
	aW = 8
	aX = bX
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+Q)))
	e = bZ
	k = ah
	aw = ai
	ax = Q
	ay = aj
	goto i
aa:
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S&16 != 0 {
		c = ak
		goto a
	}
	if S&8 == 0 {
		a1 = x + 4
		a2 = S | 16
		*(*int32)(unsafe.Add(a, uint32(a1))) = a2
		b1 = *(*int32)(unsafe.Add(a, uint32(x+24)))
		al = b1
		am = a2
		a3 = S
		T = a1
		goto ab
	}
	if R != 0 {
		goto al
	}
	a0 = 1
am:
	c = a0
	goto a
al:
	a0 = 2
	goto am
ac:
	m.StepsLeft = b - 1
	b3 = Fn7078(m, al, j, R)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		y = al
		z = R
		A = am
		B = a3
		C = T
		D = 4
		goto b
	}
	a4 = b3
	goto ad
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b6 & -17
	goto af
ag:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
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
	bI = Fn7178(m, J, x, q, B, C, v)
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
	Fn7158(m, bM)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn9849(m, c)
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
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
af:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bR)
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn9849(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn7158(m, bP)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bO)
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
	Fn9849(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, S)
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
	Fn9849(m, R)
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
	s = Fn9848(m, 44)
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
	bY = Fn7168(m, x, B, C, v)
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
	Fn7158(m, b2)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9849(m, d)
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
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7158(m, b7)
	a = m.M
	b = m.StepsLeft
	goto b
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn9849(m, b6)
	a = m.M
	b = m.StepsLeft
	goto b
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn7158(m, b5)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7158(m, b4)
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
	Fn9849(m, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, Y)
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
	Fn9849(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	m.StepsLeft = b - 1
	b9 = Fn7178(m, L, x, q, B, C, v)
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
	w = Fn9848(m, 44)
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
	Fn7158(m, cd)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn9849(m, e)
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
	Fn7158(m, ck)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9849(m, f)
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
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
	goto n
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn7158(m, ci)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn9849(m, ch)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	cg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn7158(m, cg)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cf)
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
	Fn9849(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, aa)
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
	Fn9849(m, Z)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
aC:
	cp = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cp)
	a = m.M
	b = m.StepsLeft
	goto d
aD:
	co = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn9849(m, co)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn7158(m, cn)
	a = m.M
	b = m.StepsLeft
	goto d
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cm)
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
	Fn9849(m, cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, ac)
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
	Fn9849(m, ab)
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
	Fn7158(m, cu)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn9849(m, g)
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
	Fn9849(m, g)
	a = m.M
	b = m.StepsLeft
	goto p
aL:
	cz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cz)
	a = m.M
	b = m.StepsLeft
	goto e
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn9849(m, cy)
	a = m.M
	b = m.StepsLeft
	goto e
aN:
	cx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn7158(m, cx)
	a = m.M
	b = m.StepsLeft
	goto e
aO:
	cw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cw)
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
	Fn9849(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, ae)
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
	Fn9849(m, ad)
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
	Fn7158(m, cC)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn9849(m, h)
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
	Fn9849(m, h)
	a = m.M
	b = m.StepsLeft
	goto q
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cH)
	a = m.M
	b = m.StepsLeft
	goto f
aT:
	cG = *(*int32)(unsafe.Add(a, uint32(h+36)))
	m.StepsLeft = b - 1
	Fn9849(m, cG)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn7158(m, cF)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cE)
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
	Fn9849(m, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, ah)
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
	Fn9849(m, ag)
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
	Fn7158(m, cK)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn9849(m, i)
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
	Fn7158(m, cR)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn9849(m, j)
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
	Fn9849(m, i)
	a = m.M
	b = m.StepsLeft
	goto r
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cP)
	a = m.M
	b = m.StepsLeft
	goto g
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn9849(m, cO)
	a = m.M
	b = m.StepsLeft
	goto g
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn7158(m, cN)
	a = m.M
	b = m.StepsLeft
	goto g
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cM)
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
	Fn9849(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, ak)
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
	Fn9849(m, aj)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn9849(m, j)
	a = m.M
	b = m.StepsLeft
	goto s
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cW)
	a = m.M
	b = m.StepsLeft
	goto h
a7:
	cV = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn9849(m, cV)
	a = m.M
	b = m.StepsLeft
	goto h
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(j+24)))
	m.StepsLeft = b - 1
	Fn7158(m, cU)
	a = m.M
	b = m.StepsLeft
	goto h
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn7158(m, cT)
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
	Fn9849(m, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, am)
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
	Fn9849(m, al)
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
func Fn7276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, n, bW, bX, bY, bZ, b0, c, aP, aQ, aR int32
	var d, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, X, aS, ca, p, Y int32
	var q, cb, cc, r, cd, aT, Z, ce, cf, cg, ch, ci, s, cj, ck, cl int32
	var cm, aa, t, aU, aV, cn, co, cp, cq, cr, cs, ct, aW, cu, cv, ab int32
	var aX, ac, ad, cw, aY, aZ, cx, cy, a0, cz, cA, cB, cC, cD, cE, cF int32
	var u, cG, cH, cI, a1, cJ, v, cK, cL, w, cM, ae, cN, cO, cP, cQ int32
	var cR, x, cS, cT, cU, cV, af, y, a2, a3, cW, cX, cY, cZ, c0, c1 int32
	var c2, a4, c3, c4, ag, a5, ah, ai, c5, a6, a7, c6, c7, a8, c8, c9 int32
	var da, db, dc, dd, de, z, df, dg, dh, a9, ba, di, A, dj, dk, B int32
	var dl, aj, dm, dn, do, dp, dq, C, dr, ds, dt, du, ak, D, bb, bc int32
	var dv, dw, dx, dy, dz, dA, dB, bd, dC, dD, al, be, am, an, dE, bf int32
	var bg, dF, dG, bh, dH, dI, dJ, dK, dL, dM, dN, E, dO, dP, dQ, bi int32
	var dR, F, dS, dT, G, dU, ao, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var d3, ap, I, bj, bk, d4, d5, d6, d7, d8, d9, ea, bl, eb, ec, aq int32
	var bm, ar, as, ed, bn, bo, ee, ef, bp, eg, eh, ei, ej, ek, el, em int32
	var J, en, eo, ep, bq, eq, K, er, es, L, et, at, eu, ev, ew, ex int32
	var ey, N, ez, eA, eB, eC, au, O, br, bs, eD, eE, eF, eG, eH, eI int32
	var eJ, bt, eK, eL, av, bu, aw, ax, eM, bv, bw, eN, eO, bx, eP, eQ int32
	var eR, eS, eT, eU, eV, P, eW, eX, eY, by, eZ, Q, e0, bz, bA, bB int32
	var e1, e2, bC, bD, R, S, bE, bF, e3, ay, e4, e5, e6, e7, e8, j int32
	var e9, fa, fb, fc, fd, fe, az, aA, aB, aC, bG, bH, ff, fg, fh, fi int32
	var fj, fk, fl, bI, fm, fn, aD, bJ, aE, aF, fo, bK, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, k, fy, fz, fA, fB, fC, aG, aH, fD, fE, T int32
	var fF, fG, fH, bL, aI, aJ, fI, fJ, U, fK, fL, fM, bM, aK, aL, fN int32
	var fO, V, fP, fQ, fR, bN, aM, aN, fS, fT, W, fU, fV, fW, bO, bP int32
	var bQ, fX, fY, aO, fZ, f0, f1, f, g, h, i, f2, f3, f4, f5, f6 int32
	var f7, o, f8, f9, ga int32
	_ = fp
	l = 0
	bR = m.G1
	if bR == 2 {
		goto h
	}
	c = l0
	aP = l
	aQ = l
	aR = l
	d = l
i:
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	e = l
k:
	b8 = m.G1
	if b8 == 0 {
		goto l
	}
	p = aP
	Y = aQ
	q = aR
m:
	cb = m.G1
	if cb == 0 {
		goto n
	}
	r = p
o:
	cd = m.G1
	aT = 0
	if base.B2i32(cd == aT)|base.B2i32(e == aT) != 0 {
		goto p
	}
	v = r
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	w = v
s:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	A = w
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	B = A
w:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	F = B
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	G = F
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	K = G
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	L = K
E:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	Q = L
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	bA = Q
I:
	bB = bA
J:
	e1 = m.G1
	e2 = m.G1
	if e2 != 0 {
		goto K
	}
	bC = q + 244
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	R = bC
	S = bD
	bE = base.B2i32(bD == 2)
L:
	if bE != 0 {
		goto M
	}
	bF = 1
N:
	if bF != 0 {
		goto O
	}
P:
	fC = m.G1
	if fC == 0 {
		goto Q
	}
	aG = R
	aH = S
R:
	fD = m.G1
	if fD == 0 {
		goto S
	}
	T = c
T:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	fH = m.G1
	if fH == 0 {
		goto W
	}
	bL = T
	aI = aG
	aJ = aH
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	U = bL
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fM = m.G1
	if fM == 0 {
		goto ac
	}
	bM = U
	aK = aI
	aL = aJ
ad:
	fN = m.G1
	if fN == 0 {
		goto ae
	}
	V = bM
af:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	fR = m.G1
	if fR == 0 {
		goto ai
	}
	bN = V
	aM = aK
	aN = aL
aj:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	W = bN
al:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	fW = m.G1
	if fW == 0 {
		goto ao
	}
	bO = W
	bP = aM
	bQ = aN
ap:
	fX = m.G1
	if fX == 0 {
		goto aq
	}
	aO = bO
ar:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 10) != 0 {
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
h:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bW
	aP = b0
	aQ = bX
	aR = bY
	d = bZ
	goto i
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = i
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 20
	m.StepsLeft = b
	return 0
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto k
l:
	b9 = m.G0
	X = b9 - 16
	m.G0 = X
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aS
	ca = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	p = base.B2i32(c == 2)
	Y = X
	q = ca
	goto m
n:
	if p != 0 {
		bB = p
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, _consts[83]))
	r = cc
	goto o
p:
	Z = 0
	ce = m.G1
	if ce == 2 {
		goto av
	}
	aa = c
	t = r
	aU = Z
	aV = Z
aw:
	cn = m.G1
	if cn == 2 {
		goto ax
	}
	aW = Z
ay:
	cu = m.G1
	if cu == 0 {
		goto az
	}
	ac = aU
	ad = aV
aA:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aW == aY) != 0 {
		goto aB
	}
	a0 = t
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = r
		h = d
		i = 0
		goto a
	}
	v = a1
	goto q
av:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = cj
	t = ck
	aU = cm
	aV = cl
	goto aw
aE:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ac
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a1 = 0
	goto b
ax:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aW = ct
	goto ay
az:
	cv = m.G0
	ab = cv - 16
	m.G0 = ab
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aX
	ac = aX
	ad = ab
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn8635(m, ac, aa, t, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aE
	}
	a0 = cx
	goto aC
aD:
	m.G0 = ad + 16
	a1 = a0
	goto b
r:
	if v == 0 {
		aG = v
		aH = d
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, _consts[84]))
	w = cL
	goto s
t:
	ae = 0
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	af = c
	y = w
	a2 = ae
	a3 = ae
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	a4 = ae
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	ah = a2
	ai = a3
aK:
	c5 = m.G1
	a6 = 0
	if base.B2i32(c5 == a6)|base.B2i32(a4 == a6) != 0 {
		goto aL
	}
	a8 = y
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = 1
	di = m.G1
	if di == ba {
		f = c
		g = w
		h = d
		i = ba
		goto a
	}
	A = a9
	goto u
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	af = cS
	y = cT
	a2 = cV
	a3 = cU
	goto aG
aO:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a7
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	a9 = 0
	goto c
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a4 = c2
	goto aI
aJ:
	c4 = m.G0
	ag = c4 - 16
	m.G0 = ag
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a5
	ah = a5
	ai = ag
	goto aK
aL:
	a7 = 0
	m.StepsLeft = b - 1
	c6 = Fn8635(m, ah, af, y, a7)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aO
	}
	a8 = c6
	goto aM
aN:
	m.G0 = ai + 16
	a9 = a8
	goto c
v:
	if A == 0 {
		bL = c
		aI = A
		aJ = d
		goto X
	}
	dk = *(*int32)(unsafe.Add(a, _consts[85]))
	B = dk
	goto w
x:
	aj = 0
	dm = m.G1
	if dm == 2 {
		goto aP
	}
	ak = c
	D = B
	bb = aj
	bc = aj
aQ:
	dv = m.G1
	if dv == 2 {
		goto aR
	}
	bd = aj
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	am = bb
	an = bc
aU:
	dE = m.G1
	bf = 0
	if base.B2i32(dE == bf)|base.B2i32(bd == bf) != 0 {
		goto aV
	}
	bh = D
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dR = m.G1
	if dR == 1 {
		f = c
		g = B
		h = d
		i = 2
		goto a
	}
	F = bi
	goto y
aP:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	du = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ak = dr
	D = ds
	bb = du
	bc = dt
	goto aQ
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bg
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = am
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bi = 0
	goto d
aR:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bd = dB
	goto aS
aT:
	dD = m.G0
	al = dD - 16
	m.G0 = al
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = be
	am = be
	an = al
	goto aU
aV:
	bg = 0
	m.StepsLeft = b - 1
	dF = Fn8635(m, am, ak, D, bg)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aY
	}
	bh = dF
	goto aW
aX:
	m.G0 = an + 16
	bi = bh
	goto d
z:
	if F == 0 {
		bM = c
		aK = F
		aL = d
		goto ad
	}
	dT = *(*int32)(unsafe.Add(a, _consts[86]))
	G = dT
	goto A
B:
	ao = 0
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	ap = c
	I = G
	bj = ao
	bk = ao
a0:
	d4 = m.G1
	if d4 == 2 {
		goto a1
	}
	bl = ao
a2:
	eb = m.G1
	if eb == 0 {
		goto a3
	}
	ar = bj
	as = bk
a4:
	ed = m.G1
	bn = 0
	if base.B2i32(ed == bn)|base.B2i32(bl == bn) != 0 {
		goto a5
	}
	bp = I
a6:
	eg = m.G1
	if eg == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eq = m.G1
	if eq == 1 {
		f = c
		g = G
		h = d
		i = 3
		goto a
	}
	K = bq
	goto C
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = d0
	I = d1
	bj = d3
	bk = d2
	goto a0
a8:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ar
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bq = 0
	goto e
a1:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bl = ea
	goto a2
a3:
	ec = m.G0
	aq = ec - 16
	m.G0 = aq
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	ar = bm
	as = aq
	goto a4
a5:
	bo = 0
	m.StepsLeft = b - 1
	ee = Fn8635(m, ar, ap, I, bo)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a8
	}
	bp = ee
	goto a6
a7:
	m.G0 = as + 16
	bq = bp
	goto e
D:
	if K == 0 {
		bN = c
		aM = K
		aN = d
		goto aj
	}
	es = *(*int32)(unsafe.Add(a, _consts[87]))
	L = es
	goto E
F:
	at = 0
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	au = c
	O = L
	br = at
	bs = at
ba:
	eD = m.G1
	if eD == 2 {
		goto bb
	}
	bt = at
bc:
	eK = m.G1
	if eK == 0 {
		goto bd
	}
	aw = br
	ax = bs
be:
	eM = m.G1
	bv = 0
	if base.B2i32(eM == bv)|base.B2i32(bt == bv) != 0 {
		goto bf
	}
	bx = O
bg:
	eP = m.G1
	if eP == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = L
		h = d
		i = 4
		goto a
	}
	Q = by
	goto G
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	eA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	au = ez
	O = eA
	br = eC
	bs = eB
	goto ba
bi:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bw
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	by = 0
	goto f
bb:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bt = eJ
	goto bc
bd:
	eL = m.G0
	av = eL - 16
	m.G0 = av
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bu
	aw = bu
	ax = av
	goto be
bf:
	bw = 0
	m.StepsLeft = b - 1
	eN = Fn8635(m, aw, au, O, bw)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bi
	}
	bx = eN
	goto bg
bh:
	m.G0 = ax + 16
	by = bx
	goto f
H:
	bz = base.B2i32(Q == 0)
	if Q == 0 {
		bO = c
		bP = bz
		bQ = d
		goto ap
	}
	bA = bz
	goto I
K:
	R = bB
	S = d
	bE = d
	goto L
M:
	bF = e1
	goto N
O:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 5) != 0 {
		goto bj
	}
bk:
	goto P
bj:
	ay = 0
	e4 = m.G1
	if e4 == 2 {
		goto bl
	}
	az = 4036
	aA = S
	aB = 4037
	aC = q
	bG = ay
	bH = ay
bm:
	ff = m.G1
	if ff == 2 {
		goto bn
	}
	bI = ay
bo:
	fm = m.G1
	if fm == 0 {
		goto bp
	}
	aE = bG
	aF = bH
bq:
	fo = m.G1
	bK = 0
	if base.B2i32(fo == bK)|base.B2i32(bI == bK) != 0 {
		goto br
	}
bs:
	fr = m.G1
	if fr == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fB = m.G1
	if fB == 1 {
		f = c
		g = R
		h = S
		i = 5
		goto a
	}
	goto bk
bl:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(j)+20))
	az = e9
	aA = fa
	aB = fb
	aC = fc
	bG = fe
	bH = fd
	goto bm
bu:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	goto g
bn:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bI = fl
	goto bo
bp:
	fn = m.G0
	aD = fn - 16
	m.G0 = aD
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bJ
	aE = bJ
	aF = aD
	goto bq
br:
	m.StepsLeft = b - 1
	fp = Fn4149(m, aE, az, aA, aB, aC)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bu
	}
	goto bs
bt:
	m.G0 = aF + 16
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	m.G0 = Y + 16
	m.StepsLeft = b
	return c
S:
	fE = *(*int32)(unsafe.Add(a, _consts[19]))
	T = fE
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16853492, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		f = T
		g = aG
		h = aH
		i = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fJ = *(*int32)(unsafe.Add(a, _consts[19]))
	U = fJ
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16853011, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = U
		g = aI
		h = aJ
		i = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fO = *(*int32)(unsafe.Add(a, _consts[19]))
	V = fO
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16833995, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		f = V
		g = aK
		h = aL
		i = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fT = *(*int32)(unsafe.Add(a, _consts[19]))
	W = fT
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16794747, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = W
		g = aM
		h = aN
		i = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fY = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = fY
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, aO, 16788218, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = aO
		g = bP
		h = bQ
		i = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bF = *(*int32)(unsafe.Add(a, _consts[19]))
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
	bH = Fn4450(m)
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
	Fn4451(m, S, 16891142, h)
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
	bM = Fn4592(m, v)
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
	Fn4452(m)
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
	b9 = Fn3568(m, b)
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
	cc = *(*int32)(unsafe.Add(a, _consts[88]))
	if !(cc <= ac&16777215) {
	}
as:
	goto d
H:
	m.StepsLeft = c - 1
	Fn4615(m, y)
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
func Fn7608(m *base.Module, l0 int32, l1 int32) {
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
	a9 = Fn3568(m, h)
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
	Fn7564(m, i)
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
	bw = Fn3590(m, v)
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
	Fn3596(m, i, v)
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
	Fn4103(m, i)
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
	bU = Fn3568(m, h)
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
	bX = *(*int32)(unsafe.Add(a, _consts[88]))
	if bX <= at {
		q = 0
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at<<4)+uint32(_consts[89])))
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
	b4 = Fn3568(m, h)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[88]))
	if b7 <= aE {
		D = 0
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[89])))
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
func Fn7718(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn6094(m, d, 5, 16860765, 3377)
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
	Fn7564(m, c)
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
		a8 = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn3993(m, E, 16968615, f)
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
func Fn7720(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn6094(m, d, 5, 16860765, 3377)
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
	Fn7564(m, c)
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
		a8 = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn3993(m, E, 16968615, f)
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
func Fn7722(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn6094(m, d, 5, 16860765, 3377)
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
	Fn7564(m, c)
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
		a8 = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn3993(m, E, 16968615, f)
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
func Fn7824(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bv = Fn6098(m, R)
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
	bB = *(*int32)(unsafe.Add(a, _consts[90]))
	T = bB
	U = r + 32
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16860120, U)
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
	aM = 16884550
al:
	h = aM
	goto B
ak:
	aM = 16795616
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
	bX = *(*int32)(unsafe.Add(a, _consts[48]))
	am = bX
	goto ar
as:
	aQ = 0
	m.StepsLeft = b - 1
	Fn3993(m, am, 16829718, aQ)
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
	ce = Fn3288(m, -1)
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
	ch = Fn5954(m, d, W)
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
	ck = Fn3288(m, -1)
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
	cn = Fn3263(m, G, d, v)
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
	dH = Fn5929(m, d)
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
	cP = Fn6817(m, s, aa, av, aw)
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
	cU = Fn7862(m, ab)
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
	c0 = Fn7862(m, ad)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[90]))
	ae = c3
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16860149, B)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[90]))
	aA = c8
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3993(m, aA, 16860072, 0)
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
	do = *(*int32)(unsafe.Add(a, _consts[90]))
	ag = do
	ah = r + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16860051, ah)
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
	dt = *(*int32)(unsafe.Add(a, _consts[19]))
	aE = dt
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3993(m, aE, 16884425, r)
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
func Fn7904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bT, bU, bV, bW, bX, e, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, c, aQ, aR, aS, S, H, T, aq, I, J, K, L, ca int32
	var cb, cc, cd, ce, cf, cg, p, ch, ci, aT, aU, aV, aW, cj, aX, aY int32
	var ar, N, j, ck, aZ, U, cl, cm, cn, co, cp, V, cq, cr, cs, ct int32
	var f, a0, as, O, cu, cv, cw, cx, cy, cz, cA, W, cB, X, cC, cD int32
	var a1, Y, Z, cE, a2, cF, cG, k, cH, aa, cI, cJ, a3, ab, ac, cK int32
	var cL, a4, cM, a5, cN, cO, a6, a7, a8, a9, ba, cP, bb, bc, bd, be int32
	var cQ, cR, at, cS, cT, cU, au, av, aw, ax, ay, cV, cW, cX, cY, cZ int32
	var c0, ad, c1, c2, c3, bf, c4, l, c5, bg, P, ae, c6, bh, az, c7 int32
	var bi, bj, af, c8, bk, c9, da, db, dc, dd, de, df, h, dg, dh, di int32
	var dj, dk, dl, dm, aA, dn, bl, do, bm, dp, ag, dq, ah, dr, ds, bn int32
	var bo, bp, ai, dt, bq, du, dv, aj, aB, dw, br, dx, dy, Q, dz, dA int32
	var aC, dB, bs, dC, dD, bt, bu, dE, dF, dG, dH, dI, bv, dJ, dK, dL int32
	var dM, dN, bw, bx, dO, n, dP, by, dQ, aD, bz, dR, aE, ak, aF, aG int32
	var dS, bA, dT, bB, aH, bC, dU, dV, bD, bE, q, t, u, al, i, r int32
	var bF, am, dW, an, dX, dY, dZ, d0, bG, bH, d1, R, o, s, d2, d3 int32
	var bI, d4, d5, ao, d6, d7, d8, aI, d9, ap, ea, eb, ec, bJ, aJ, ed int32
	var aK, aL, aM, ee, bK, aN, bL, bM, bN, bO, bP, bQ, ef, eg, bR, eh int32
	var bS, aO, aP, ei, ej, ek, v, w, x, y, z, A, B, C, D, E int32
	var F, G, el, em, en, eo, ep, eq, g, er, es, et int32
	d = 0
	bT = m.G1
	if bT == 2 {
		goto l
	}
	c = l0
	aQ = d
	aR = d
	aS = d
	S = d
	H = d
	T = d
	aq = d
	I = d
	J = d
	K = d
	L = d
m:
	ca = m.G1
	if ca == 2 {
		goto n
	}
	p = d
o:
	ch = m.G1
	if ch == 0 {
		goto p
	}
	ar = aQ
	N = aR
	j = aS
q:
	ck = m.G1
	aZ = 0
	if base.B2i32(ck == aZ)|base.B2i32(p == aZ) != 0 {
		goto r
	}
	l = aq
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	af = ar
u:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	n = T
w:
	dP = m.G1
	if dP == 0 {
		goto x
	}
	ak = af
	aF = N
	aG = S
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	bD = aF
	bE = aG
	q = I
	t = J
	u = K
A:
	al = ak
	i = bD
	r = bE
	bF = H
	am = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto C
	}
	R = al
	o = bF
	s = am
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
F:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	ao = R
H:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	aI = ao
J:
	d9 = m.G1
	if d9 == 0 {
		aJ = aI
		goto K
	}
	ap = aI
L:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(p == 4) != 0 {
		goto M
	}
	bJ = ap
N:
	aJ = bJ
K:
	ed = m.G1
	if ed == 0 {
		goto O
	}
	aK = aJ
	aL = o
	aM = s
f:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	bK = aK
	aN = i
	bL = r
	bM = aL
	bN = q
	bO = t
	bP = u
	bQ = aM
Q:
	ef = m.G1
	if ef == 0 {
		goto R
	}
	aO = c
	aP = bL
S:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(p == 5) != 0 {
		goto T
	}
U:
	ek = m.G1
	if ek == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = bY
	aQ = b9
	aR = bZ
	aS = b0
	S = b1
	H = b2
	T = b3
	aq = b4
	I = b5
	J = b6
	K = b7
	L = b8
	goto m
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = G
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 48
	m.StepsLeft = b
	return 0
n:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	p = cg
	goto o
p:
	ci = m.G0
	aT = ci - 32
	m.G0 = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&1040384 != 0 {
		goto W
	}
	aW = c + 16
	cj = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = aW
	aY = cj
X:
	ar = aX
	N = aY
	j = aT
	goto q
W:
	aV = int32(uint32(aU) >> 13)
	aX = aV
	aY = aV & 127
	goto X
r:
	U = 0
	cl = m.G1
	if cl == 2 {
		goto Y
	}
	f = N
	a0 = U
	as = U
	O = U
Z:
	cu = m.G1
	if cu == 2 {
		goto aa
	}
	W = U
ab:
	cB = m.G1
	if cB != 0 {
		goto ac
	}
	X = base.B2i32(f < 0)
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	Y = X
	Z = as
af:
	cE = m.G1
	a2 = 0
	if base.B2i32(cE == a2)|base.B2i32(W == a2) != 0 {
		goto ag
	}
	k = Y
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
	aa = Z
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	ab = aa
	ac = O
al:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(W == 1) != 0 {
		goto am
	}
	a5 = f
an:
	cN = m.G1
	if cN == 0 {
		goto ao
	}
	a7 = a5
ap:
	a8 = a7
	a9 = ab
	ba = ac
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	bb = a8
	bc = k
	bd = a9
	be = ba
as:
	cQ = m.G1
	if cQ == 0 {
		goto at
	}
	at = bb
au:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(W == 2) != 0 {
		goto av
	}
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G1
	if c4 == 1 {
		v = c
		w = ar
		x = N
		y = S
		z = H
		A = T
		B = aq
		C = I
		D = J
		E = K
		F = L
		G = 0
		goto a
	}
	l = bf
	goto s
Y:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f = cq
	a0 = ct
	as = cr
	O = cs
	goto Z
d:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ay
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	bf = 0
	goto g
aa:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	W = cA
	goto ab
ac:
	X = a0
	goto ad
ae:
	if X != 0 {
		bb = f
		bc = X
		bd = as
		be = O
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, _consts[91]))
	if 4 < uint32(f) {
		goto h
	}
	if uint32(f) <= 2 {
		goto h
	}
	a1 = f<<3 + 20
ay:
	Y = cD
	Z = a1
	goto af
h:
	a1 = 40
	goto ay
ag:
	m.StepsLeft = b - 1
	cF = Fn4463(m, Y, 8, Z)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		au = f
		av = Y
		aw = Z
		ax = O
		ay = 0
		goto d
	}
	k = cF
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 2
	aa = base.B2i32(uint32(f) < 5)
	goto aj
ak:
	if aa != 0 {
		a8 = f
		a9 = aa
		ba = O
		goto aq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if cJ&16777216 != 0 {
		goto az
	}
	a3 = 17968704
aA:
	ab = k + 16
	ac = a3
	goto al
az:
	a3 = 17968592
	goto aA
am:
	m.StepsLeft = b - 1
	cL = Fn7450(m, ab, ac, f)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cM = m.G1
	if cM == a4 {
		au = f
		av = k
		aw = ab
		ax = ac
		ay = a4
		goto d
	}
	a5 = cL
	goto an
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = cO | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	a7 = a6
	goto ap
ar:
	bf = k
	goto g
at:
	cR = *(*int32)(unsafe.Add(a, _consts[19]))
	at = cR
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		au = at
		av = bc
		aw = bd
		ax = be
		ay = 2
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	P = c + 4
b:
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if ae == 0 {
		goto aB
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if c6&8220 != 0 {
		goto aC
	}
	bi = ae
aD:
	bj = bi
aE:
	af = bj
	goto u
i:
	switch c {
	case 0:
		P = 18725124
		goto b
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if c&1 != 0 {
		goto aH
	}
	bg = 18726620
aI:
	P = bg
	goto b
aG:
	P = 18725120
	goto b
aF:
	P = 18725116
	goto b
aH:
	bg = 18725052
	goto aI
aB:
	bj = 0
	goto aE
aC:
	bh = ae
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if c7&8220 != 0 {
		bh = az
		goto aJ
	}
	bi = az
	goto aD
v:
	bk = 0
	c9 = m.G1
	if c9 == 2 {
		goto aK
	}
	h = af
aL:
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	aA = bk
aN:
	dn = m.G1
	if dn != 0 {
		goto aO
	}
	bl = base.B2i32(h == 0)
aP:
	do = m.G1
	if do == 0 {
		goto aQ
	}
aR:
	dw = m.G1
	br = 0
	if base.B2i32(dw == br)|base.B2i32(aA == br) != 0 {
		goto aS
	}
aT:
	dy = m.G1
	if dy == 0 {
		goto aU
	}
	Q = h
c:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	aC = Q
aW:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aA == 1) != 0 {
		goto aX
	}
aY:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = 1
	dO = m.G1
	if dO == bx {
		v = c
		w = af
		x = N
		y = S
		z = H
		A = T
		B = l
		C = I
		D = J
		E = K
		F = L
		G = bx
		goto a
	}
	n = bw
	goto w
aK:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	h = df
	goto aL
k:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bu
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bv
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bt
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bv
	bw = 0
	goto j
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aA = dm
	goto aN
aO:
	bl = bk
	goto aP
aQ:
	if bl != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if bm&31 != 2 {
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h+94))))
	if dp&32 == 0 {
		goto a0
	}
	bn = h
	bo = bm
a1:
	if bo&65536 != 0 {
		goto a2
	}
	bp = 96
a3:
	ai = *(*int32)(unsafe.Add(a, uint32(bp+bn)))
	dt = base.B2i32(ai == 2)
	if ai == 2 {
		Q = dt
		goto c
	}
	bq = ai + 20
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if du&1 == 0 {
		goto a4
	}
	aj = bq
a5:
	if aj == 0 {
		Q = aj
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aB == 2 {
		Q = aB
		goto c
	}
	bw = aB
	goto j
e:
	goto aR
a0:
	ag = h
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dq&8223 != 8194 {
		Q = ag
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn6056(m, ag)
	a = m.M
	b = m.StepsLeft
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ah+94))))
	if dr&32 == 0 {
		ag = ah
		goto a6
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	bn = ah
	bo = ds
	goto a1
a2:
	bp = 104
	goto a3
a4:
	dv = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = dv
	goto a5
aS:
	m.StepsLeft = b - 1
	Fn3996(m, h, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		bt = h
		bu = 0
		goto k
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[48]))
	aC = dA
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16797055, 0)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dC = m.G1
	if dC == bs {
		bt = aC
		bu = bs
		goto k
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&1040384 != 0 {
		goto a7
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = dQ
a8:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if bz&8192 != 0 {
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aE = dR
ba:
	ak = base.B2i32(aD != aE)
	aF = aE
	aG = aD
	goto y
a7:
	aD = int32(uint32(by)>>13) & 127
	goto a8
a9:
	aE = int32(uint32(bz)>>15) & 127
	goto ba
z:
	if ak != 0 {
		bK = ak
		aN = aF
		bL = aG
		bM = H
		bN = I
		bO = J
		bP = K
		bQ = L
		goto Q
	}
	bA = 0
	dT = m.G0
	bB = 16
	aH = dT - bB
	m.G0 = aH
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bC
	dU = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dV = Fn8588(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bB
	bD = 0
	bE = bA
	q = c + 16
	t = base.B2i32(dV != bA)
	u = c + 20
	goto A
C:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&1040384 == 0 {
		goto bb
	}
	if uint32(int32(uint32(an)>>13)&127) <= uint32(i) {
		aK = al
		aL = an
		aM = am
		goto f
	}
	m.StepsLeft = b - 1
	d0 = Fn3087(m, n, i)
	a = m.M
	b = m.StepsLeft
	bG = d0
	bH = q
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(bH+r)))
	R = d1
	o = bG
	s = base.B2i32(t == 0)
	goto D
bb:
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if dX <= i {
		aK = al
		aL = an
		aM = am
		goto f
	}
	m.StepsLeft = b - 1
	dY = Fn3087(m, n, i)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = dY
	bH = dZ
	goto bc
E:
	if s != 0 {
		ap = R
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	goto F
G:
	bI = 2
	m.StepsLeft = b - 1
	d4 = Fn8779(m, bI, j)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		v = c
		w = R
		x = i
		y = r
		z = o
		A = n
		B = l
		C = q
		D = t
		E = u
		F = s
		G = bI
		goto a
	}
	ao = d4
	goto H
I:
	m.StepsLeft = b - 1
	d7 = Fn4784(m, l, ao)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		v = c
		w = ao
		x = i
		y = r
		z = o
		A = n
		B = l
		C = q
		D = t
		E = u
		F = s
		G = 3
		goto a
	}
	aI = d7
	goto J
M:
	m.StepsLeft = b - 1
	eb = Fn4775(m, l, o, ap)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		v = c
		w = ap
		x = i
		y = r
		z = o
		A = n
		B = l
		C = q
		D = t
		E = u
		F = s
		G = 4
		goto a
	}
	bJ = eb
	goto N
O:
	al = aJ
	i = i + 1
	r = r + 4
	bF = o
	am = s
	goto B
P:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
R:
	eg = *(*int32)(unsafe.Add(a, _consts[48]))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&1040384 != 0 {
		goto bd
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bS = eh
be:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aN
	aO = j + 16
	aP = eg
	goto S
bd:
	bS = int32(uint32(bR)>>13) & 127
	goto be
T:
	m.StepsLeft = b - 1
	Fn3993(m, aP, 16965048, aO)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		v = aO
		w = bK
		x = aN
		y = aP
		z = bM
		A = n
		B = l
		C = bN
		D = bO
		E = bP
		F = bQ
		G = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8215(m *base.Module, l0 int32) int32 {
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
	if O == 18085776 {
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
	Fn4019(m, y, 18085776)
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
	Fn4020(m, g, 16877298)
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
	bW = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	bX = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	ae = bW
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16996176, w)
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
	Fn7564(m, d)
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
	cg = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cg
	cU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cU
	S = f + 8
	goto z
A:
	m.StepsLeft = b - 1
	ci = Fn8222(m, f, S)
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
	Fn4467(m, d, E)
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
	Fn4467(m, d, F)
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
	Fn4467(m, d, G)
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
	Fn4467(m, d, H)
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
	Fn4103(m, d)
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
	cH = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = cH
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16824383, 0)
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
func Fn8238(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, cD, cE, cF, cG, cH, ab, cI, cJ, cK, ac, J, bi, cL, cM, cN int32
	var cO, cP, cQ, cR, v, cS, cT, bj, r, cU, bk, K, cV, cW, cX, cY int32
	var cZ, L, c0, c1, c2, c3, c4, j, N, O, bl, bm, c5, c6, c7, c8 int32
	var c9, da, db, ad, dc, dd, bn, A, P, de, df, bo, bp, at, Q, R int32
	var dg, ae, au, av, dh, bq, di, dj, br, dk, bs, dl, af, dm, S, T int32
	var U, dn, bt, do, dp, bu, bv, bw, dq, dr, ds, aw, dt, du, dv, ax int32
	var ay, az, aA, dw, dx, dy, dz, dA, dB, V, dC, dD, dE, bx, dF, aB int32
	var dG, aC, dH, aD, by, k, ag, dI, bz, bA, bB, ah, dJ, dK, dL, dM int32
	var dN, dO, bC, dP, dQ, ai, aE, dR, dS, dT, dU, dV, dW, dX, dY, bD int32
	var dZ, d0, bE, d1, d2, d3, d4, d5, d6, d7, bF, d8, d9, ea, bG, bH int32
	var eb, aF, ec, B, W, ed, ee, bI, ef, eg, bJ, f, bK, eh, w, ei int32
	var ej, ek, el, c, bL, bM, d, aG, em, aH, en, eo, ep, eq, er, aI int32
	var es, et, eu, aj, C, bN, ev, ew, ex, ey, ez, eA, eB, bO, eC, eD int32
	var bP, D, eE, bQ, eF, eG, s, eH, bR, bS, eI, eJ, aJ, bT, ak, aK int32
	var X, aL, bU, bV, eK, aM, eL, bW, aN, eM, eN, eO, eP, eQ, eR, aO int32
	var eS, eT, eU, bX, eV, al, eW, am, eX, Y, eY, eZ, e0, e1, e2, l int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, Z, aP, aQ, aR, aS, aT, bY int32
	var aU, aV, fc, fd, fe, ff, fg, fh, fi, aW, fj, fk, aX, t, fl, bZ int32
	var fm, fn, aY, fo, b0, b1, x, b2, aZ, a0, a1, fp, fq, a2, a3, a4 int32
	var an, a5, a6, fr, fs, b3, ft, b4, fu, b5, b6, b7, b8, fv, fw, fx int32
	var fy, fz, fA, n, fB, fC, fD, b9, fE, g, fF, h, o, fG, E, y int32
	var fH, fI, ca, cb, cc, cd, fJ, ce, a7, cf, fK, cg, fL, fM, fN, fO int32
	var fP, a8, fQ, ch, fR, fS, fT, fU, fV, fW, fX, ci, fY, cj, fZ, ao int32
	var f0, ck, cl, f1, f2, p, f3, cm, cn, co, f4, cp, f5, f6, f7, f8 int32
	var f9, ga, gb, a9, gc, gd, ge, ba, gf, bb, gg, cq, gh, cr, bc, gi int32
	var F, G, H, gj, gk, gl, gm, gn, gp, ap, gq, gr, gs int32
	var gt, bd, cs, e, be, ct, cu, cv, aa, bf, cw, bg, cx, q, cy, i int64
	var aq, cz, bh, ar, gu, gv, z, cA, cB, u, cC, I int64
	as = 0
	cD = m.G1
	if cD == 2 {
		goto q
	}
	ac = l0
	bd = 0
	J = as
	bi = as
r:
	cL = m.G1
	if cL == 2 {
		goto s
	}
	v = as
t:
	cS = m.G1
	if cS == 0 {
		goto u
	}
	r = bi
v:
	cU = m.G1
	bk = 0
	if base.B2i32(cU == bk)|base.B2i32(v == bk) != 0 {
		goto w
	}
	aB = ac
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	aC = aB
	e = bd
z:
	dH = m.G1
	if dH == 0 {
		goto A
	}
	k = aC
	ag = J
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	ah = ag
D:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(v == 1) != 0 {
		goto E
	}
	aF = k
F:
	ec = m.G1
	if ec == 0 {
		f = aF
		bK = ah
		goto G
	}
	B = aF
	W = ah
d:
	ed = m.G1
	if ed == 0 {
		goto H
	}
I:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(v == 2) != 0 {
		goto J
	}
	bJ = B
K:
	f = bJ
	bK = W
G:
	eh = m.G1
	if eh != 0 {
		goto L
	}
	w = base.B2i32(f == 0)
M:
	ei = m.G1
	if ei == 0 {
		goto N
	}
	d = f
	aG = w
O:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(v == 3) != 0 {
		goto P
	}
	al = aG
Q:
	eW = m.G1
	if eW == 0 {
		goto R
	}
	aa = e
	am = al
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(v == 4) != 0 {
		goto T
	}
	g = am
U:
	fF = m.G1
	if fF == 0 {
		goto V
	}
	h = d
	q = aa
	o = g
a:
	fG = m.G1
	if fG != 0 {
		goto W
	}
	cy = base.I64_extend_i32_u(h)
X:
	E = h
	i = cy
	y = o
c:
	fH = m.G1
	if fH == 0 {
		goto Y
	}
	cb = E
	cz = i
Z:
	cc = cb
	bh = cz
	cd = y
aa:
	fJ = m.G1
	if fJ == 0 {
		goto ab
	}
	a7 = cc
	ar = bh
	cf = cd
ac:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(v == 5) != 0 {
		goto ad
	}
	bb = a7
ae:
	gg = m.G1
	if gg == 0 {
		bc = bb
		goto i
	}
	cq = bb
	cC = ar
af:
	gh = m.G1
	if gh != 0 {
		goto ag
	}
	cr = base.I32_wrap_i64(cC)
ah:
	bc = cr
i:
	gi = m.G1
	if gi == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	gt = *(*int64)(unsafe.Add(a, uint32(ab)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cI
	bd = gt
	J = cK
	bi = cJ
	goto r
b:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = H
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = r
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 20
	m.StepsLeft = b
	return 0
s:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	v = cR
	goto t
u:
	cT = m.G0
	bj = cT - 16
	m.G0 = bj
	r = bj
	goto v
w:
	K = 0
	cV = m.G1
	if cV == 2 {
		goto aj
	}
	j = ac
	N = K
	O = K
	bl = K
	bm = K
ak:
	c5 = m.G1
	if c5 == 2 {
		goto al
	}
	ad = K
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
	A = bl
	P = bm
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	at = N
	Q = O
	R = A
aq:
	dg = m.G1
	if dg == 0 {
		goto ar
	}
	av = at
as:
	dh = m.G1
	bq = 0
	if base.B2i32(dh == bq)|base.B2i32(ad == bq) != 0 {
		goto at
	}
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	br = av
aw:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
	S = br
	T = Q
	U = R
e:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ad == 1) != 0 {
		goto ay
	}
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
	bu = S
	bv = T
	bw = U
aB:
	dq = m.G1
	if dq == 0 {
		goto aC
	}
	aw = bu
aD:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ad == 2) != 0 {
		goto aE
	}
aF:
	dv = m.G1
	if dv == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dF = m.G1
	if dF == 1 {
		F = ac
		I = bd
		G = J
		H = 0
		goto b
	}
	aB = bx
	goto x
aj:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	j = c0
	N = c1
	O = c4
	bl = c2
	bm = c3
	goto ak
f:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aA
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ay
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	bx = 0
	goto j
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ad = db
	goto am
an:
	dd = m.G0
	bn = dd - 16
	m.G0 = bn
	A = base.B2i32(j == 0)
	P = bn
	goto ao
ap:
	if A != 0 {
		S = N
		T = O
		U = A
		goto e
	}
	if j&3 != 0 {
		S = N
		T = O
		U = A
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if df&31 != 12 {
		S = N
		T = O
		U = A
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bp = bo & -2
	at = bp
	Q = bo
	R = bp
	goto aq
ar:
	ae = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 18085776 {
		br = ae
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if au != 0 {
		ae = au
		goto aH
	}
	av = au
	goto as
at:
	m.StepsLeft = b - 1
	Fn4019(m, R, 18085776)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		ax = av
		ay = Q
		az = R
		aA = 0
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bs = j + 20
	if Q&1 == 0 {
		goto aI
	}
	af = bs
aJ:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(af+28))))
	if dm&14336 == 6144 {
		bu = af
		bv = Q
		bw = R
		goto aB
	}
	m.G0 = P + 16
	bx = af
	goto j
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = dl
	goto aJ
ay:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16877298)
	a = m.M
	b = m.StepsLeft
	bt = 1
	do = m.G1
	if do == bt {
		ax = S
		ay = T
		az = U
		aA = bt
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	ds = Fn6057(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = ds
	aw = dr
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16996176, P)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		ax = aw
		ay = bv
		az = bw
		aA = 2
		goto f
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cs = *(*int64)(unsafe.Add(a, uint32(aB)))
	aC = base.B2i32(cs&1 == 0)
	e = cs
	goto z
A:
	if aC != 0 {
		by = base.I32_wrap_i64(e)
		k = by
		ag = base.B2i32(by == 0)
		goto B
	}
	be = e >> 1
	aD = base.B2i32(be != 0)
	if aD != 0 {
		ct = 1000000000
		cu = base.I64_div_s(be, ct)
		cv = 1
		E = aD
		i = ((be-cu*ct)>>63+cu)<<(uint(cv)%64) | cv
		y = J
		goto c
	}
	cc = aD
	bh = 0
	cd = J
	goto aa
C:
	if ag != 0 {
		B = k
		W = ag
		goto d
	}
	bz = k & 2
	if bz != 0 {
		B = k
		W = bz
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = base.B2i32(bA&31 != 10)
	if bA&31 != 10 {
		B = k
		W = bB
		goto d
	}
	ah = bB
	goto D
E:
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	ai = k
	aE = 2000000001
aL:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	bD = 0
aN:
	if base.B2i32(dR == 0)|base.B2i32(bD == 0) != 0 {
		goto aO
	}
	bE = ai
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = 1
	eb = m.G1
	if eb == bH {
		F = k
		I = e
		G = ah
		H = bH
		goto b
	}
	aF = bG
	goto F
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bC)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ai = dP
	aE = dQ
	goto aL
aR:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ai
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bG = 0
	goto k
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bD = dY
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn3319(m, ai, aE, 47)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aR
	}
	bE = dZ
	goto aP
aQ:
	bG = bE
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(r))) = 2000000001
	goto I
J:
	bI = 1
	m.StepsLeft = b - 1
	ef = Fn8625(m, B, 3697, bI, r)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bI {
		F = B
		I = e
		G = W
		H = 2
		goto b
	}
	bJ = ef
	goto K
L:
	w = bK
	goto M
N:
	if w != 0 {
		c = f
		goto g
	}
	if f&3 != 0 {
		c = f
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if ej&31 != 15 {
		c = f
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ek != 3 {
		h = f
		q = e
		o = w
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = el
g:
	if c&1 != 0 {
		goto aS
	}
	if c == 0 {
		h = c
		q = e
		o = w
		goto a
	}
	if c&2 != 0 {
		h = c
		q = e
		o = w
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		h = c
		q = e
		o = bM
		goto a
	}
	d = c
	aG = bM
	goto O
aS:
	E = c
	i = base.I64_extend_i32_s(c)
	y = w
	goto c
P:
	aH = 0
	en = m.G1
	if en == 2 {
		goto aT
	}
	aj = d
	C = aH
	bN = aH
aU:
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	bO = aH
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	D = bN
aY:
	eE = m.G1
	bQ = 0
	if base.B2i32(eE == bQ)|base.B2i32(bO == bQ) != 0 {
		goto aZ
	}
	s = aj
a0:
	eH = m.G1
	if eH == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eV = m.G1
	if eV == 1 {
		F = d
		I = e
		G = aG
		H = 3
		goto b
	}
	al = bX
	goto Q
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aI)))
	et = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aj = es
	C = eu
	bN = et
	goto aU
a2:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aj
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = D
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	bX = 0
	goto l
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bO = eB
	goto aW
aX:
	eD = m.G0
	bP = eD - 16
	m.G0 = bP
	D = bP
	goto aY
aZ:
	m.StepsLeft = b - 1
	eF = Fn6098(m, aj)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a2
	}
	s = eF
	goto a0
a1:
	if s&1 != 0 {
		goto a3
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS&16384 == 0 {
		goto a4
	}
	aJ = s + 12
	bT = int32(uint32(bS)>>15) & 511
a5:
	ak = aJ
	aK = bT<<2 + aJ
a6:
	X = aK
	aL = ak - aK
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(ak) {
		goto a8
	}
	bU = 4
	bV = X - bU
	eK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if eK == 0 {
		X = bV
		aL = aL + bU
		goto a7
	}
a8:
	if X == ak {
		goto a9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(X-4)))
	bW = base.I32_clz(eL)
	if C != 0 {
		goto ba
	}
bb:
	aN = 0 - (aL + int32(uint32(bW)>>3))
m:
	m.G0 = D + 16
	bX = aN
	goto l
a3:
	bR = s >> 31
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s>>1 ^ bR - bR
	ak = D + 12
	aK = D + 16
	goto a6
a4:
	eI = *(*int32)(unsafe.Add(a, uint32(s+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aJ = eI
	bT = eJ
	goto a5
a9:
	aM = 0
	if C == aM {
		aN = aM
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aN = aM
	goto m
ba:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW & 7
	goto bb
R:
	if 8 < uint32(al) {
		h = d
		q = e
		o = al
		goto a
	}
	aa = 1
	am = r + 8
	goto S
T:
	Y = 0
	eY = m.G1
	if eY == 2 {
		goto bc
	}
	Z = d
	aP = am
	aQ = 1
	aR = 8
	aS = Y
	aT = 64
	bY = Y
	aU = Y
	aV = Y
bd:
	fc = m.G1
	if fc == 2 {
		goto be
	}
	aW = Y
bf:
	fj = m.G1
	if fj == 0 {
		goto bg
	}
	t = bY
bh:
	fl = m.G1
	bZ = 0
	if base.B2i32(fl == bZ)|base.B2i32(aW == bZ) != 0 {
		goto bi
	}
	aY = Z
bj:
	fo = m.G1
	if fo == 0 {
		goto bk
	}
	an = aY
	a5 = aU
	a6 = aV
bl:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aW == 1) != 0 {
		goto bm
	}
	b4 = an
bn:
	fu = m.G1
	if fu == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fE = m.G1
	if fE == 1 {
		F = d
		I = aa
		G = am
		H = 4
		goto b
	}
	g = b9
	goto U
bc:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 36
	e2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(l)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = e3
	aP = fb
	aQ = e4
	aR = e5
	aS = e6
	aT = e7
	bY = e8
	aU = e9
	aV = fa
	goto bd
o:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = b8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b7
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 36
	b9 = 0
	goto n
be:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aW = fi
	goto bf
bg:
	fk = m.G0
	aX = fk - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = Z
	t = aX
	goto bh
bi:
	m.StepsLeft = b - 1
	fm = Fn6098(m, Z)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		b5 = Z
		b6 = aU
		b7 = aV
		b8 = 0
		goto o
	}
	aY = fm
	goto bj
bk:
	b0 = t + 12
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b0))) = aY
	b1 = 1
	x = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x&b1 != 0 {
		goto bp
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a0&8192 != 0 {
		goto bq
	}
	a1 = -1
br:
	if a0&16384 == 0 {
		goto bs
	}
	a2 = int32(uint32(a0)>>15) & 511
	a3 = a1
	a4 = x + 12
p:
	an = a4
	a5 = a2
	a6 = a3
	goto bl
bp:
	b2 = 1
	aZ = x >> 31
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x>>(uint(b2)%32) ^ aZ - aZ
	a2 = b1
	a3 = aZ | b2
	a4 = t + 8
	goto p
bq:
	a1 = 1
	goto br
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(x+12)))
	fq = *(*int32)(unsafe.Add(a, uint32(x+16)))
	a2 = fp
	a3 = a1
	a4 = fq
	goto p
bm:
	m.StepsLeft = b - 1
	fs = Fn3272(m, a6, an, a5, aP, aQ, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	ft = m.G1
	if ft == b3 {
		b5 = an
		b6 = a5
		b7 = a6
		b8 = b3
		goto o
	}
	b4 = fs
	goto bn
bo:
	m.G0 = t + 16
	b9 = b4
	goto n
V:
	switch g + 1 {
	case 0:
		goto bt
	case 1:
		E = d
		i = aa
		y = g
		goto c
	default:
	}
	if g != 1 {
		h = d
		q = aa
		o = g
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 4611686018427387903 < uint64(bg) {
		h = d
		q = bg
		o = g
		goto a
	}
	cx = 1
	E = d
	i = bg<<(uint(cx)%64) | cx
	y = g
	goto c
bt:
	bf = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 4611686018427387904 < uint64(bf) {
		h = d
		q = bf
		o = g
		goto a
	}
	cw = 1
	E = d
	i = cw - bf<<(uint(cw)%64)
	y = g
	goto c
W:
	cy = q
	goto X
Y:
	fI = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		cq = fI
		cC = i
		goto af
	}
	aq = i >> 1
	ca = base.B2i32(2147483647 < uint64(aq+1073741824))
	if 2147483647 < uint64(aq+1073741824) {
		a7 = ca
		ar = aq
		cf = y
		goto ac
	}
	cb = ca
	cz = aq
	goto Z
ab:
	ce = 1
	bc = base.I32_wrap_i64(bh)<<(uint(ce)%32) | ce
	goto i
ad:
	cg = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	z = ar
	ch = cg
	cA = 0
bv:
	fR = m.G1
	if fR == 2 {
		goto bw
	}
	ci = cg
bx:
	fY = m.G1
	if fY == 0 {
		goto by
	}
	ao = ch
	u = cA
bz:
	f0 = m.G1
	ck = 0
	if base.B2i32(f0 == ck)|base.B2i32(ci == ck) != 0 {
		goto bA
	}
	p = ao
bB:
	f3 = m.G1
	if f3 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gf = m.G1
	if gf == 1 {
		F = a7
		I = ar
		G = cf
		H = 5
		goto b
	}
	bb = ba
	goto ae
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 20
	fP = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fP)))
	gu = *(*int64)(unsafe.Add(a, uint32(a8)))
	gv = *(*int64)(unsafe.Add(a, uint32(a8)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	z = gu
	ch = fQ
	cA = gv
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
	a9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = z
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(a9)+12)) = u
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 20
	ba = 0
	goto h
bw:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ci = fX
	goto bx
by:
	if !(uint64(z+1073741824) <= 2147483647) {
		cB = z >> 63
		fZ = *(*int32)(unsafe.Add(a, _consts[40]))
		ao = fZ
		u = cB ^ z - cB
		goto bz
	}
	cj = 1
	ba = base.I32_wrap_i64(z)<<(uint(cj)%32) | cj
	goto h
bA:
	cl = 1
	m.StepsLeft = b - 1
	f1 = Fn3252(m, ao, 2, cl)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cl {
		goto bD
	}
	p = f1
	goto bB
bC:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if cm&16384 != 0 {
		goto bE
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(f4))) = u
	if 4294967296 <= uint64(u) {
		goto bF
	}
	cp = base.B2i32(base.I32_wrap_i64(u) != 0)
bG:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = cp
bH:
	if z < 0 {
		goto bI
	}
bJ:
	ba = p
	goto h
bE:
	*(*int64)(unsafe.Add(a, uint32(p+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bK
	}
	cn = 0
bL:
	if 4294967296 <= uint64(u) {
		goto bM
	}
	co = cn
bN:
	*(*int32)(unsafe.Add(a, uint32(p))) = cm&-16744449 | co
	goto bH
bK:
	cn = 32768
	goto bL
bM:
	co = 65536
	goto bN
bF:
	cp = 2
	goto bG
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f5 & -8193
	goto bJ
ag:
	cr = cq
	goto ah
ai:
	m.G0 = r + 16
	m.StepsLeft = b
	return bc
}
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, K, C, w, ag, aB, aC, ah, aD, x, y, bG, bH, bI, bJ, bK int32
	var bL, bM, h, bN, bO, aE, bP, ai, d, u, bQ, bR, L, bS, N, bT int32
	var aF, D, bU, bV, bW, bX, bY, O, bZ, b0, b1, b2, P, aG, aH, aI int32
	var b3, b4, b5, b6, b7, b8, b9, aJ, ca, cb, aj, aK, aL, aM, aN, aO int32
	var cc, Q, cd, aP, R, aQ, S, ce, aR, cf, aS, aT, aU, aV, aW, cg int32
	var ak, al, ch, aX, ci, cj, ck, cl, cm, cn, co, cp, T, cq, cr, cs int32
	var ct, aY, cu, cv, E, z, cw, cx, aZ, cy, am, cz, U, cA, cB, V int32
	var F, cC, cD, cE, W, cF, an, G, cG, cH, X, cI, cJ, ao, cK, a0 int32
	var cL, ap, cM, j, Y, cN, e, cO, cP, Z, cQ, aa, cR, a1, ab, cS int32
	var aq, A, a2, a3, a4, a5, ar, a6, a7, a8, as, a9, ba, cT, H, at int32
	var au, i, k, v, cU, ac, cV, cW, cX, cY, cZ, ad, c0, c1, c2, c3 int32
	var ae, av, bb, bc, c4, c5, c6, c7, c8, c9, da, bd, db, dc, dd, aw int32
	var ax, de, be, df, dg, bf, dh, di, dj, dk, dl, dm, dn, af, do, dp int32
	var dq, bg, dr, c, ds, bh, dt, du, B, dv, bi, ay, az, dw, dx, dy int32
	var I, dz, dA, dB, dC, dD, dE, dF, bj, dG, bk, bl, aA, bm, bn, bo int32
	var bp, dH, dI, dJ, bq, J, dK, l, n, o, p, q, r, s, dL, dM int32
	var dN, dO, dP, dQ, g, dR, dS, dT int32
	var dU int64
	t = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	K = l0
	C = l1
	w = l2
	ag = l3
	aB = t
	aC = t
	ah = t
	aD = t
	x = t
	y = t
n:
	bG = m.G1
	if bG == 2 {
		goto o
	}
	h = t
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	ai = aB
	d = aC
	u = aD
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	L = ai
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	N = L
v:
	bT = m.G1
	aF = 0
	if base.B2i32(bT == aF)|base.B2i32(h == aF) != 0 {
		goto w
	}
x:
	aY = N
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	E = aY
	z = ah
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	am = C
C:
	cz = m.G1
	if cz != 0 {
		goto D
	}
	U = base.B2i32(am == 0)
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	V = U
	F = E
G:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	W = V
I:
	cF = m.G1
	if cF == 0 {
		goto J
	}
K:
	an = W
	G = F
f:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	j = an
	Y = w
M:
	cN = m.G1
	if cN == 0 {
		goto N
	}
	au = Y
	i = z
	k = x
	v = y
O:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	c = au
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	az = G
S:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	dy = m.G1
	if dy != 0 {
		goto V
	}
	I = base.B2i32(c == 0)
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
b:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	bj = c
ab:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	bl = bj
ad:
	aA = bl
	bm = I
	bn = i
	bo = k
	bp = v
ae:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	dJ = m.G1
	if dJ != 0 {
		goto ah
	}
	bq = 0
ai:
	J = bq
c:
	dK = m.G1
	if dK == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = bw
	C = bF
	w = bx
	ag = by
	aB = bz
	aC = bA
	ah = bB
	aD = bC
	x = bD
	y = bE
	goto n
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = s
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = r
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 40
	m.StepsLeft = b
	return 0
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	h = bM
	goto p
q:
	bO = m.G0
	aE = bO - 16
	m.G0 = aE
	bP = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ai = bP
	d = aE
	u = -1
	goto r
s:
	if ai != 0 {
		J = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	L = bR
	goto t
u:
	if L != 0 {
		aY = L
		goto y
	}
	N = d + 8
	goto v
w:
	D = 0
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	P = N
	aG = D
	aH = D
	aI = D
al:
	b3 = m.G1
	if b3 == 2 {
		goto am
	}
	aJ = D
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	aP = D
	R = aG
	aQ = aH
	S = aI
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	al = aQ
ar:
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(aJ == aX) != 0 {
		goto as
	}
g:
	cj = m.G1
	if cj == 0 {
		goto at
	}
h:
	ct = m.G1
	if ct == 1 {
		l = C
		n = w
		o = N
		p = ah
		q = x
		r = y
		s = 0
		goto a
	}
	goto x
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bZ
	aG = b2
	aH = b0
	aI = b1
	goto al
au:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	goto h
am:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aJ = b9
	goto an
ao:
	cb = m.G0
	aj = cb - 16
	m.G0 = aj
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	if aL != 0 {
		Q = aL
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if aO == aN {
		Q = aN
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	Q = cc
i:
	cd = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	aP = base.B2i32(Q != cd)
	R = aj
	aQ = Q
	S = aK
	goto ap
aq:
	if aP == 0 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	if aT != 0 {
		ak = aT
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if aW == aV {
		ak = aV
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ak = cg
j:
	al = ak
	goto ar
av:
	aR = S + 48
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	goto g
as:
	m.StepsLeft = b - 1
	Fn9086(m, al, S, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto au
	}
	goto g
at:
	m.G0 = R + 16
	goto h
z:
	cv = *(*int32)(unsafe.Add(a, _consts[93]))
	E = cv
	z = d + 12
	goto A
B:
	m.StepsLeft = b - 1
	cx = Fn7464(m, E, C, z)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cy = m.G1
	if cy == aZ {
		l = C
		n = w
		o = E
		p = z
		q = x
		r = y
		s = aZ
		goto a
	}
	am = cx
	goto C
D:
	U = am
	goto E
F:
	if U != 0 {
		an = U
		G = E
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = cB
	F = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	cD = Fn7464(m, V, w, F)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = V
		n = w
		o = F
		p = z
		q = x
		r = y
		s = 2
		goto a
	}
	W = cD
	goto I
J:
	if W != 0 {
		an = W
		G = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto K
L:
	cH = *(*int32)(unsafe.Add(a, _consts[9]))
	if cH == 0 {
		goto aw
	}
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap == 0 {
		J = u
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	j = ap
	Y = cM
	goto M
aw:
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	cI = *(*int32)(unsafe.Add(a, uint32(X+184)))
	cJ = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if cI == cJ {
	}
	ao = X + 48
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	a0 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a0
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cL == 0 {
		goto ay
	}
az:
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto az
N:
	if Y != 0 {
		aA = Y
		bm = G
		bn = z
		bo = x
		bp = y
		goto ae
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cO = base.B2i32(e == 0)
	if e == 0 {
		J = u
		goto c
	}
	if e&3 == 0 {
		A = e
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cP == 0 {
		goto aA
	}
	Z = e + 1
	if Z&3 == 0 {
		A = Z
		goto d
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cQ == 0 {
		H = Z
		goto e
	}
	aa = e + 2
	if aa&3 == 0 {
		A = aa
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cR == 0 {
		H = aa
		goto e
	}
	a1 = 3
	ab = e + a1
	if ab&a1 == 0 {
		A = ab
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cS == 0 {
		H = ab
		goto e
	}
	aq = e + 4
	if aq&3 != 0 {
		H = aq
		goto e
	}
	A = aq
d:
	a2 = A - 5
	a3 = A - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 4
	a5 = a2 + a4
	ar = a3 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a7 = -2139062144
	if (16843008-a6|a6)&a7 == a7 {
		a2 = a5
		a3 = ar
		goto aB
	}
	a8 = a5
	as = ar
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ba = a8 + a9
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cT != 0 {
		a8 = ba
		as = as + a9
		goto aC
	}
	H = ba
e:
	at = H - e
aD:
	au = cO
	i = at
	k = at + 10
	v = e
	goto O
aA:
	at = 0
	goto aD
P:
	ac = 0
	cV = m.G1
	if cV == 2 {
		goto aE
	}
	ae = ac
	av = k
	bb = ac
	bc = ac
aF:
	c4 = m.G1
	if c4 == 2 {
		goto aG
	}
	bd = ac
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	aw = bb
	ax = bc
aJ:
	de = m.G1
	be = 0
	if base.B2i32(de == be)|base.B2i32(bd == be) != 0 {
		goto aK
	}
	bf = ae
aL:
	dh = m.G1
	if dh == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dr = m.G1
	if dr == 1 {
		l = j
		n = au
		o = G
		p = i
		q = k
		r = v
		s = 3
		goto a
	}
	c = bg
	goto Q
aE:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = c0
	av = c1
	bb = c3
	bc = c2
	goto aF
aN:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aw
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	bg = 0
	goto k
aG:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bd = da
	goto aH
aI:
	dc = *(*int32)(unsafe.Add(a, _consts[94]))
	dd = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = dd
	ax = dc
	goto aJ
aK:
	m.StepsLeft = b - 1
	df = Fn7527(m, aw, ae, av, ax)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aN
	}
	bf = df
	goto aL
aM:
	bg = bf
	goto k
R:
	bh = c + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dt&32 != 0 {
		goto aO
	}
	B = bh
aP:
	dv = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(dv)
	dU = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(B))) = dU
	if i == 0 {
		ay = B
		goto l
	}
	if i == 0 {
		ay = B
		goto l
	}
	bi = B + 10
	base.MemoryCopy(m, bi, v, i)
	ay = bi
l:
	az = ay
	goto S
aO:
	du = *(*int32)(unsafe.Add(a, uint32(bh)))
	B = du
	goto aP
T:
	m.StepsLeft = b - 1
	Fn7561(m, c, k)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		l = j
		n = c
		o = az
		p = i
		q = k
		r = v
		s = 4
		goto a
	}
	goto U
V:
	I = az
	goto W
X:
	if I != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dA&8 != 0 {
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = j
		n = c
		o = I
		p = i
		q = k
		r = v
		s = 5
		goto a
	}
	goto b
aa:
	m.StepsLeft = b - 1
	dE = Fn5745(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		l = j
		n = c
		o = I
		p = i
		q = k
		r = v
		s = 6
		goto a
	}
	bj = dE
	goto ab
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bk == 0 {
		J = u
		goto c
	}
	bl = bk
	goto ad
af:
	m.StepsLeft = b - 1
	Fn8338(m, K, aA, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = j
		n = aA
		o = bm
		p = bn
		q = bo
		r = bp
		s = 7
		goto a
	}
	goto ag
ah:
	bq = u
	goto ai
aj:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn8373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, am, an, ao, ap, aq, o, ar, as, at, au, av, f, g, b, W int32
	var X, aw, ax, ay, az, aA, aB, aC, h, aD, aE, Y, p, e, aF, O int32
	var v, aG, Z, P, aH, aa, aI, aJ, q, aK, aL, ab, aM, d, aN, w int32
	var aO, ac, x, i, aP, ad, aQ, aR, aS, Q, aT, r, aU, aV, aW, aX int32
	var aY, aZ, ae, a0, a1, y, z, a2, R, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, af, bb, bc, bd, be, bf, bg, bh, ag, bi, bj, bk, bl, bm, bn int32
	var bo, bp, S, bq, br, ah, ai, bs, bt, A, bu, B, s, t, bv, bw int32
	var aj, bx, by, T, bz, C, D, E, bA, bB, bC, ak, bD, bE, al, F int32
	var U, V, bF, bG, G, H, I, bH, J, K, L, bI, bJ, bK, j, k int32
	var l, n, bL, bM, bN, bO, bP, bQ, u, bR, bS, bT int32
	N = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	f = l0
	g = l1
	b = l2
	W = N
	X = N
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	h = N
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	p = W
	e = X
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	v = p
n:
	aG = m.G1
	if v != 0 {
		goto o
	}
	Z = 1
p:
	P = 0
	aH = m.G1
	if base.B2i32(aH == P)|base.B2i32(h == P) != 0 {
		goto q
	}
	aa = P
r:
	if aa != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	q = v
v:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	d = g
x:
	aN = m.G1
	if aN != 0 {
		goto y
	}
	w = base.B2i32(d < 0)
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	x = w
	i = q
B:
	aP = m.G1
	if i != 0 {
		goto C
	}
	ad = 1
D:
	if ad != 0 {
		goto E
	}
	r = x
F:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	S = r
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	B = S
	s = d
	t = i
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	C = B
	D = s
	E = t
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	ak = C
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	al = ak
T:
	F = al
	U = D
	V = E
d:
	bF = m.G1
	if bF == 0 {
		goto U
	}
V:
	G = F
	H = U
	I = V
b:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	J = G
	K = H
	L = I
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = ar
	g = av
	b = as
	W = at
	X = au
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = c
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = aC
	goto j
k:
	aE = m.G0
	Y = aE - 16
	m.G0 = Y
	p = base.B2i32(b == 0)
	e = Y
	goto l
m:
	if p != 0 {
		J = f
		K = g
		L = p
		goto c
	}
	if b&3 != 0 {
		J = f
		K = g
		L = p
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&2048 != 0 {
		J = f
		K = g
		L = O
		goto c
	}
	v = base.B2i32(O&16415 != 16389)
	goto n
o:
	Z = aG
	goto p
q:
	aa = Z
	goto r
s:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		j = f
		k = g
		l = v
		n = 0
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	q = e + 8
	goto v
w:
	m.StepsLeft = c - 1
	aL = Fn8400(m, f, g, q)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aM = m.G1
	if aM == ab {
		j = f
		k = g
		l = q
		n = ab
		goto a
	}
	d = aL
	goto x
y:
	w = f
	goto z
A:
	if w != 0 {
		G = w
		H = d
		I = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = ac
	i = base.B2i32(b != ac)
	goto B
C:
	ad = aP
	goto D
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 2) != 0 {
		goto aa
	}
	Q = x
ab:
	aT = m.G1
	if aT == 0 {
		G = Q
		H = d
		I = i
		goto b
	}
	r = Q
	goto F
aa:
	m.StepsLeft = c - 1
	aR = Fn3597(m, b, d)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = x
		k = d
		l = i
		n = 2
		goto a
	}
	Q = aR
	goto ab
G:
	aV = m.G1
	if aV == 2 {
		goto ac
	}
	y = r
	z = b
ad:
	a2 = m.G1
	R = 0
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto ae
	}
	af = 0
af:
	if base.B2i32(base.B2i32(a2 == R)&base.B2i32(y == z) == R)&(base.B2i32(a3 == R)|base.B2i32(af == 0)) != 0 {
		goto ag
	}
e:
	bl = m.G1
	if bl == 1 {
		j = r
		k = d
		l = i
		n = 3
		goto a
	}
	goto H
ac:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = a1
	z = a0
	goto ad
ah:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	goto e
ae:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = ba
	goto af
ag:
	m.StepsLeft = c - 1
	Fn7584(m, z, y)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto ah
	}
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto J
K:
	m.StepsLeft = c - 1
	bo = Fn3597(m, b, d)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		j = r
		k = d
		l = i
		n = 4
		goto a
	}
	S = bo
	goto L
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if br&48 != 0 {
		G = S
		H = d
		I = i
		goto b
	}
	ah = 0
	if d < ah {
		A = ah
		goto f
	}
	ai = d & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[88]))
	if bs <= ai {
		A = 0
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[89])))
	A = bt
f:
	bu = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = 2097152
	s = A
	t = base.B2i32(bu != 1)
	goto N
O:
	if t != 0 {
		F = B
		U = s
		V = t
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s+71))))
	if bw&1 != 0 {
		F = B
		U = s
		V = t
		goto d
	}
	aj = b + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bx&32 != 0 {
		goto ai
	}
	T = aj
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = T + bz
	D = T
	E = e + 12
	goto P
ai:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	T = by
	goto aj
Q:
	m.StepsLeft = c - 1
	bB = Fn7539(m, D, C, 0, E)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = C
		k = D
		l = E
		n = 5
		goto a
	}
	ak = bB
	goto R
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = bE
	goto T
U:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG&-3145729 | F
	goto V
W:
	m.G0 = e + 16
	m.StepsLeft = c
	return b
X:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bt, bu, bv, bw, bx, s, by, bz, bA, bB, bC, bD, bE, bF, f int32
	var D, g, ay, az, ab, d, c, bG, bH, bI, bJ, bK, bL, bM, e, bN int32
	var bO, aA, bP, E, v, bQ, K, bR, aB, aC, bS, bT, bU, bV, bW, aD int32
	var bX, bY, w, aE, bZ, b0, b1, b2, b3, b4, b5, aF, b6, b7, ac, b8 int32
	var b9, ad, ca, aG, aH, cb, cc, aI, aJ, cd, ce, cf, cg, ch, ci, cj int32
	var aK, ck, cl, cm, aL, cn, ae, co, L, x, cp, z, cq, cr, aM, cs int32
	var N, ct, aN, cu, cv, cw, cx, cy, aO, cz, cA, F, aP, cB, cC, cD int32
	var cE, cF, cG, cH, aQ, cI, cJ, af, cK, aR, cL, cM, aS, cN, cO, cP int32
	var cQ, cR, cS, cT, aT, cU, cV, cW, aU, cX, t, cY, cZ, c0, O, c1 int32
	var ag, c2, c3, c4, c5, c6, ah, c7, c8, c9, ai, q, aV, da, db, dc int32
	var dd, de, df, dg, aj, dh, di, ak, aW, P, dj, dk, dl, aX, dm, dn int32
	var al, do, Q, dp, dq, aY, dr, aZ, ds, a0, a1, dt, du, dv, dw, dx int32
	var dy, am, dz, dA, dB, a2, dC, an, dD, dE, dF, a3, dG, dH, a4, h int32
	var ao, G, A, dI, dJ, dK, dL, dM, dN, dO, dP, R, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, a5, dY, dZ, d0, d1, d2, d3, d4, a6, d5, d6, d7 int32
	var d8, d9, a7, ea, a8, eb, ec, ap, ed, a9, aq, ee, ar, ef, eg, eh int32
	var ei, ej, ba, ek, el, bb, bc, em, en, eo, ep, eq, er, es, bd, et int32
	var eu, be, ev, S, T, ew, ex, bf, U, ey, bg, ez, eA, bh, as, eB int32
	var eC, eD, eE, eF, eG, eH, bi, eI, eJ, eK, bj, eL, r, eM, eN, eO int32
	var eP, bk, B, V, eQ, at, eR, W, H, I, eS, eT, eU, X, eV, bl int32
	var eW, bm, bn, C, Y, Z, aa, eX, bo, bp, bq, br, au, av, aw, J int32
	var eY, ax, eZ, e0, e1, e2, bs, e3, e4, i, j, k, l, n, o, p int32
	var e5, e6, e7, e8, e9, fa, u, fb, fc, fd int32
	y = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	f = l0
	D = l1
	g = l2
	ay = y
	az = y
	ab = y
	d = y
	c = y
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	e = y
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	E = ay
	v = az
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	K = ab
u:
	bR = m.G1
	aB = 0
	if base.B2i32(bR == aB)|base.B2i32(e == aB) != 0 {
		goto v
	}
	ae = D
w:
	co = m.G1
	if co == 0 {
		h = ae
		ao = g
		G = E
		A = K
		goto x
	}
	L = ae
	x = K
y:
	cp = m.G1
	if cp != 0 {
		goto z
	}
	z = v + 11
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	N = L
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	t = N
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	O = z
G:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	an = g
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	a3 = t
K:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	a4 = x
M:
	h = a3
	ao = an
	G = O
	A = a4
x:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	a8 = ao
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	ap = a8
Q:
	ed = m.G1
	if ed == 0 {
		goto R
	}
	aq = ap
S:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	r = G
U:
	eM = m.G1
	if eM == 0 {
		goto V
	}
	B = aq
	V = d
W:
	eQ = m.G1
	if eQ == 0 {
		goto X
	}
	W = r
	H = V
	I = c
Y:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
	X = W
aa:
	eV = m.G1
	if eV == 0 {
		goto ab
	}
	bm = B
	bn = X
ac:
	C = bm
	Y = bn
	Z = H
	aa = I
b:
	eX = m.G1
	if eX != 0 {
		goto ad
	}
	bo = f + 16
	if C != 0 {
		goto ae
	}
	bp = bo
af:
	bq = bo
	br = bp
ag:
	au = bq
	av = Z
	aw = aa
	J = br
d:
	eY = m.G1
	if eY == 0 {
		goto ah
	}
	ax = au
ai:
	eZ = m.G1
	if eZ == 0 {
		goto aj
	}
ak:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
c:
	e2 = m.G1
	if e2 == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = by
	D = bF
	g = bz
	ay = bA
	az = bB
	ab = bC
	d = bD
	c = bE
	goto o
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = p
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 32
	m.StepsLeft = b
	return
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	e = bM
	goto q
r:
	bO = m.G0
	aA = bO - 16
	m.G0 = aA
	bP = *(*int32)(unsafe.Add(a, _consts[97]))
	E = base.B2i32(bP != D)
	v = aA
	goto s
t:
	if E != 0 {
		L = D
		x = ab
		goto y
	}
	K = 1
	goto u
v:
	aC = 0
	bS = m.G1
	if bS == 2 {
		goto ao
	}
	w = g
	aE = aC
ap:
	bZ = m.G1
	if bZ == 2 {
		goto aq
	}
	aF = aC
ar:
	b6 = m.G1
	if b6 == 0 {
		goto as
	}
	ac = aE
at:
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	ad = ac
av:
	ca = m.G1
	aG = 0
	if base.B2i32(ca == aG)|base.B2i32(aF == aG) != 0 {
		goto aw
	}
	aI = w
ax:
	aJ = aI
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		i = D
		j = g
		k = E
		l = K
		n = d
		o = c
		p = 0
		goto a
	}
	ae = aL
	goto w
ao:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	bY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	w = bX
	aE = bY
	goto ap
aA:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = w
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ad
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aL = 0
	goto e
aq:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aF = b5
	goto ar
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = base.B2i32(b7&18432 == 2048)
	goto at
au:
	if ac != 0 {
		aJ = w
		goto ay
	}
	m.StepsLeft = b - 1
	b9 = Fn6057(m, w)
	a = m.M
	b = m.StepsLeft
	ad = b9
	goto av
aw:
	aH = 1
	m.StepsLeft = b - 1
	cb = Fn7532(m, ad, w, aH)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aH {
		goto aA
	}
	aI = cb
	goto ax
az:
	aL = aJ
	goto e
z:
	z = E
	goto A
B:
	m.StepsLeft = b - 1
	cr = Fn8430(m, L, z, 4644)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cs = m.G1
	if cs == aM {
		i = L
		j = g
		k = z
		l = x
		n = d
		o = c
		p = aM
		goto a
	}
	N = cr
	goto C
D:
	aN = 0
	cu = m.G1
	if cu == 2 {
		goto aB
	}
	F = N
	aP = aN
aC:
	cB = m.G1
	if cB == 2 {
		goto aD
	}
	aQ = aN
aE:
	cI = m.G1
	if cI == 0 {
		goto aF
	}
	af = aP
aG:
	cK = m.G1
	aR = 0
	if base.B2i32(cK == aR)|base.B2i32(aQ == aR) != 0 {
		goto aH
	}
	aS = F
aI:
	cN = m.G1
	if cN == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		i = N
		j = g
		k = z
		l = x
		n = d
		o = c
		p = 2
		goto a
	}
	t = aU
	goto E
aB:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	F = cz
	aP = cA
	goto aC
aK:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = F
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = af
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	aU = 0
	goto f
aD:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aQ = cH
	goto aE
aF:
	m.StepsLeft = b - 1
	cJ = Fn6057(m, F)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto aG
aH:
	m.StepsLeft = b - 1
	cL = Fn7557(m, af, F)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aK
	}
	aS = cL
	goto aI
aJ:
	aU = aS
	goto f
F:
	m.StepsLeft = b - 1
	cZ = Fn7565(m, t, 16945407, 2)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = t
		j = g
		k = z
		l = x
		n = d
		o = c
		p = 3
		goto a
	}
	O = cZ
	goto G
H:
	ag = 0
	c2 = m.G1
	if c2 == 2 {
		goto aL
	}
	ai = t
	q = g
	aV = ag
aM:
	da = m.G1
	if da == 2 {
		goto aN
	}
	aj = ag
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
	aW = ag
	P = aV
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
aS:
	dl = m.G1
	aX = 0
	if base.B2i32(dl == aX)|base.B2i32(aj == aX) != 0 {
		goto aT
	}
	al = q
aU:
	do = m.G1
	if do == 0 {
		goto aV
	}
aW:
	Q = al
aX:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aj == 1) != 0 {
		goto aY
	}
	aZ = Q
aZ:
	ds = m.G1
	if ds == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dC = m.G1
	if dC == 1 {
		i = t
		j = g
		k = O
		l = x
		n = d
		o = c
		p = 4
		goto a
	}
	an = a2
	goto I
aL:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = c7
	q = c8
	aV = c9
	goto aM
h:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = a1
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = P
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	a2 = 0
	goto g
aN:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aj = dg
	goto aO
aP:
	di = m.G0
	ak = di - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = q
	aW = base.B2i32(q == 0)
	P = ak
	goto aQ
aR:
	if aW != 0 {
		goto i
	}
	if q&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if dk&31 == 5 {
		Q = q
		goto aX
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	dm = Fn6094(m, q, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		a0 = q
		a1 = 0
		goto h
	}
	al = dm
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = al
	goto aW
aY:
	m.StepsLeft = b - 1
	dq = Fn7633(m, ai, Q)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dr = m.G1
	if dr == aY {
		a0 = Q
		a1 = aY
		goto h
	}
	aZ = dq
	goto aZ
a0:
	m.G0 = P + 16
	a2 = aZ
	goto g
J:
	m.StepsLeft = b - 1
	dE = Fn7526(m, t)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = t
		j = an
		k = O
		l = x
		n = d
		o = c
		p = 5
		goto a
	}
	a3 = dE
	goto K
L:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+11)))
	a4 = dH
	goto M
N:
	dJ = m.G1
	if dJ == 2 {
		goto a1
	}
	R = h
a2:
	dQ = m.G1
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	a5 = 0
a4:
	if base.B2i32(dQ == 0)|base.B2i32(a5 == 0) != 0 {
		goto a5
	}
a6:
	dZ = m.G1
	if dZ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		i = h
		j = ao
		k = G
		l = A
		n = d
		o = c
		p = 6
		goto a
	}
	a8 = a7
	goto O
a1:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	R = dP
	goto a2
a8:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + a6
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = R
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + a6
	a7 = 0
	goto j
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	a5 = dX
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn6630(m, R)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto a8
	}
	goto a6
a7:
	a7 = R
	goto j
P:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ap = base.B2i32(ec&1 == 0)
	goto Q
R:
	if ap == 0 {
		goto a9
	}
ba:
	au = G
	av = d
	aw = c
	J = f + 16
	goto d
bb:
	aq = a9
	goto S
a9:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if a9 != 0 {
		goto bb
	}
	goto ba
T:
	ar = 0
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	bb = ar
	bc = ar
bd:
	em = m.G1
	if em == 2 {
		goto be
	}
	bd = ar
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
	S = bb
	T = bc
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
	U = S
bj:
	ey = m.G1
	bg = 0
	if base.B2i32(ey == bg)|base.B2i32(bd == bg) != 0 {
		goto bk
	}
	bh = U
bl:
	as = bh
k:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eL = m.G1
	if eL == 1 {
		i = h
		j = aq
		k = G
		l = A
		n = d
		o = c
		p = 7
		goto a
	}
	r = bj
	goto U
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ba)))
	el = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = ek
	bc = el
	goto bd
bn:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = U
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = T
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	bj = 0
	goto l
be:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bd = es
	goto bf
bg:
	eu = m.G0
	be = eu - 16
	m.G0 = be
	ev = *(*int32)(unsafe.Add(a, _consts[98]))
	S = ev
	T = be
	goto bh
bi:
	if S == 0 {
		goto bo
	}
	ex = *(*int32)(unsafe.Add(a, _consts[99]))
	if ex == 0 {
		as = S
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bf
	U = bf
	goto bj
bo:
	as = 18709248
	goto k
bk:
	m.StepsLeft = b - 1
	ez = Fn8865(m, U)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bn
	}
	bh = ez
	goto bl
bm:
	m.G0 = T + 16
	bj = as
	goto l
V:
	if r == 0 {
		goto m
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if eN != 0 {
		goto m
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	if eO == 0 {
		au = r
		av = d
		aw = c
		J = f + 16
		goto d
	}
m:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bk = 0
	B = bk
	V = base.B2i32(eP&1 == bk)
	goto W
X:
	if V != 0 {
		C = B
		Y = r
		Z = V
		aa = c
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if at == 0 {
		C = B
		Y = r
		Z = at
		aa = c
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	W = eR
	H = at
	I = v + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	eT = Fn7464(m, H, W, I)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = h
		j = B
		k = W
		l = A
		n = H
		o = I
		p = 8
		goto a
	}
	X = eT
	goto aa
ab:
	bl = base.B2i32(X == 0)
	if X == 0 {
		C = B
		Y = bl
		Z = H
		aa = I
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = eW
	bn = bl
	goto ac
ad:
	bq = Y
	br = C
	goto ag
ae:
	bp = C
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(J+56))) = h
	ax = base.B2i32(h == 0)
	goto ai
aj:
	if ax != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4467(m, f, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		i = h
		j = J
		k = ax
		l = A
		n = av
		o = aw
		p = 9
		goto a
	}
	goto c
am:
	bs = J + 78
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	e4 = A | e3&254
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(e4)
	m.G0 = v + 16
	goto an
}
func Fn8480(m *base.Module, l0 int32) {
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
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	V = U + 92
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if b == aE {
		goto Q
	}
R:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	if aG != 0 {
	}
	aH = *(*int32)(unsafe.Add(a, _consts[100]))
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
	aJ = Fn7475(m, o, t, u)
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
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	if aM != 0 {
	}
	if v != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn4013(m, 16850708, 0)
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
func Fn8534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cR = Fn8522(m, c, J)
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
	dd = Fn8522(m, X, Y)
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
	dk = Fn4021(m, Z, 18088648)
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
	dp = Fn4021(m, aa, 18088712)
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
	ds = *(*int32)(unsafe.Add(a, _consts[56]))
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
	dw = Fn8025(m, Q)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[98]))
	ak = d7
	al = bM
	goto a3
a4:
	if ak == 0 {
		goto ba
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[99]))
	if d9 == 0 {
		a8 = ak
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bN
	am = bN
	goto a5
ba:
	a8 = 18709248
	goto l
a6:
	m.StepsLeft = b - 1
	eb = Fn8865(m, am)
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
	ev = Fn7464(m, ap, R, S)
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
	eE = Fn8529(m, az, J, 0)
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
	E = 18088648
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
	Fn4019(m, aH, E)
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
	Fn4020(m, j, bc)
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
	G = 18088712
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
	Fn4019(m, aP, G)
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
	Fn4020(m, k, bg)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[56]))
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
func Fn8574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b2, b3, b4, b5, b6, r, b7, b8, b9, ca, cb, c, ad, ba, bb int32
	var ae, cc, cd, ce, cf, cg, ch, ci, e, cj, bc, z, A, af, n, ck int32
	var bd, cl, cm, l, cn, co, B, f, cp, cq, be, ag, ah, ai, cr, bf int32
	var cs, ct, s, cu, C, cv, cw, cx, cy, cz, D, cA, cB, cC, cD, aj int32
	var bg, ak, al, cE, cF, cG, cH, cI, cJ, cK, E, cL, cM, F, G, p int32
	var cN, bh, cO, cP, H, cQ, bi, cR, I, J, cS, cT, bj, cU, K, cV int32
	var cW, cX, bk, cY, bl, am, an, ao, ap, cZ, c0, c1, c2, c3, c4, L int32
	var c5, c6, c7, bm, c8, N, c9, bn, aq, t, da, bo, db, dc, dd, de int32
	var df, ar, dg, dh, di, O, o, bp, dj, dk, dl, dm, dn, do, dp, P int32
	var dq, dr, as, d, ds, bq, at, dt, br, du, dv, Q, dw, dx, dy, R int32
	var dz, dA, bs, dB, au, dC, S, av, dD, dE, dF, bt, dG, aw, ax, ay int32
	var dH, dI, dJ, dK, dL, dM, az, dN, dO, dP, bu, dQ, T, dR, dS, dT int32
	var dU, dV, dW, aA, dX, dY, dZ, U, aB, aC, d0, d1, d2, d3, d4, d5 int32
	var d6, aD, d7, bv, d8, d9, aE, ea, bw, eb, ec, bx, by, ed, ee, ef int32
	var eg, eh, ei, aF, ej, ek, el, em, en, g, aG, eo, ep, V, bz, eq int32
	var er, es, bA, et, aH, aI, bB, bC, bD, eu, bE, bF, ev, aJ, bG, bH int32
	var ew, ex, bI, bJ, aK, aL, ey, ez, eA, u, eB, eC, eD, eE, W, eF int32
	var bK, bL, aM, eG, eH, X, eI, eJ, eK, eL, eM, eN, aN, eO, eP, eQ int32
	var Y, aO, aP, eR, eS, eT, eU, eV, eW, eX, aQ, eY, bM, eZ, e0, aR int32
	var e1, bN, e2, e3, bO, bP, e4, e5, e6, e7, e8, e9, aS, fa, fb, fc int32
	var fd, fe, bQ, aT, ff, fg, v, aU, fh, fi, bR, Z, fj, fk, fl, fm int32
	var fn, fo, aV, fp, fq, fr, aa, aW, aX, fs, ft, fu, fv, fw, fx, fy int32
	var aY, fz, bS, fA, fB, aZ, fC, bT, fD, fE, bU, bV, fF, fG, fH, fI int32
	var fJ, fK, a0, fL, fM, fN, fO, fP, q, a1, fQ, fR, ab, fS, a2, w int32
	var fT, a3, bW, fU, fV, a4, bX, fW, fX, a5, bY, fY, fZ, bZ, ac, f0 int32
	var a6, a7, b0, a8, f1, f2, f3, h, i, j, k, f4, f5, f6, f7, f8 int32
	var f9, x, ga, gb, gc int32
	var a9, b1, gd int64
	_ = fg
	y = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	c = l0
	ad = l1
	ba = y
	bb = y
	ae = y
p:
	cc = m.G1
	if cc == 2 {
		goto q
	}
	e = y
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	A = ad
	af = ba
	n = bb
t:
	ck = m.G1
	bd = 0
	if base.B2i32(ck == bd)|base.B2i32(e == bd) != 0 {
		goto u
	}
	l = A
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	B = af
	f = ae
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	ai = B
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	s = ai
D:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	N = l
F:
	c9 = m.G1
	if N != 0 {
		goto G
	}
	bn = 1
H:
	if bn == 0 {
		bL = N
		aM = s
		goto I
	}
	aq = N
	t = s
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	T = aq
L:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	g = T
	aG = t
P:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto Q
	}
	V = base.B2i32(aG&16415 != 16389)
R:
	if V != 0 {
		goto S
	}
	bz = 1
T:
	if bz != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	aL = V
X:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	u = aL
Z:
	eB = m.G1
	if base.B2i32(eB == 0)&base.B2i32(u != 10) != 0 {
		bQ = g
		aT = u
		goto aa
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	W = u
ac:
	eF = m.G1
	if W != 0 {
		goto ad
	}
	bK = 1
ae:
	if bK == 0 {
		v = g
		aU = W
		goto af
	}
	bL = g
	aM = W
I:
	eG = m.G1
	if eG == 0 {
		goto ag
	}
	X = bL
ah:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	fe = m.G1
	if fe == 0 {
		goto ak
	}
	bQ = X
	aT = aM
aa:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	v = bQ
	aU = aT
af:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	Z = v
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	q = Z
	a1 = aU
d:
	fQ = m.G1
	if fQ == 0 {
		goto ar
	}
	b0 = q
	a8 = a1
as:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	f3 = m.G1
	if f3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b7
	ad = cb
	ba = b8
	bb = b9
	ae = ca
	goto p
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = k
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	m.StepsLeft = b
	return 0
q:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto r
s:
	bc = m.G0
	z = bc - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	A = z + 12
	af = bc
	n = z
	goto t
u:
	m.StepsLeft = b - 1
	cl = Fn7957(m, A)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = A
		i = af
		j = ae
		k = 0
		goto a
	}
	l = cl
	goto v
w:
	co = *(*int32)(unsafe.Add(a, uint32(n)+12))
	B = co
	f = base.B2i32(l == 0)
	goto x
y:
	if f != 0 {
		s = B
		goto D
	}
	if base.B2i32(l&14 == 12)&base.B2i32(174 < uint32(l)) == 0 {
		aq = l
		t = B
		goto J
	}
	cq = base.B2i32(c == 0)
	if c == 0 {
		ah = cq
		goto e
	}
	be = c & 3
	if be != 0 {
		ah = be
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&2048 == 0 {
		g = l
		aG = ag
		goto P
	}
	ah = ag
e:
	ai = ah
	goto z
A:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cs = m.G1
	if cs == bf {
		h = l
		i = ai
		j = f
		k = bf
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	C = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	aj = s
	bg = C
	ak = C
	al = C
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	E = C
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	G = aj
	p = bg
aB:
	cN = m.G1
	bh = 0
	if base.B2i32(cN == bh)|base.B2i32(E == bh) != 0 {
		goto aC
	}
	H = ak
aD:
	cQ = m.G1
	if cQ == 0 {
		goto aE
	}
	I = G
	J = al
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto aG
	}
	K = I
aH:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(E == 2) != 0 {
		goto aI
	}
	bk = K
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		h = l
		i = s
		j = f
		k = 2
		goto a
	}
	N = bm
	goto F
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aj = cA
	bg = cB
	ak = cD
	al = cC
	goto ax
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ap
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	bm = 0
	goto f
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto az
aA:
	cM = m.G0
	F = cM - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	G = F + 12
	p = F
	goto aB
aC:
	m.StepsLeft = b - 1
	cO = Fn7611(m, G)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = G
		an = ak
		ao = al
		ap = 0
		goto b
	}
	H = cO
	goto aD
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	I = bi
	J = cR
	goto aF
aG:
	m.StepsLeft = b - 1
	cT = Fn3570(m, I)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cU = m.G1
	if cU == bj {
		am = I
		an = H
		ao = J
		ap = bj
		goto b
	}
	K = cT
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn7935(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		am = K
		an = H
		ao = J
		ap = 2
		goto b
	}
	bk = cW
	goto aJ
aK:
	bl = 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + bl
	m.G0 = p + 16
	bm = base.B2i32(bk == bl)
	goto f
G:
	bn = c9
	goto H
K:
	bo = 0
	db = m.G1
	if db == 2 {
		goto aL
	}
	O = 16820309
	o = 30
	bp = bo
aM:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	P = bo
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	d = bp
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
	at = O
aS:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(P == br) != 0 {
		goto aT
	}
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	Q = at
g:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	R = Q
aX:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(P == 1) != 0 {
		goto aY
	}
	au = R
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	S = au
	av = o
a1:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(P == 2) != 0 {
		goto a2
	}
	bt = S
a3:
	dG = m.G1
	if dG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = m.G1
	if dQ == 1 {
		h = aq
		i = t
		j = f
		k = 3
		goto a
	}
	T = bu
	goto L
aL:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	di = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	O = dg
	o = di
	bp = dh
	goto aM
c:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ay
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = d
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bu = 0
	goto h
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	P = dp
	goto aO
aP:
	dr = m.G0
	as = dr - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1610612736
	d = as
	goto aQ
aR:
	if O != 0 {
		Q = O
		goto g
	}
	bq = 17013876
	if o == 0 {
		Q = bq
		goto g
	}
	at = bq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aw = at
		ax = o
		ay = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	dx = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dx
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dy)
	R = d + 4
	goto aX
aY:
	m.StepsLeft = b - 1
	dA = Fn7529(m, R)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dB = m.G1
	if dB == bs {
		aw = R
		ax = o
		ay = bs
		goto c
	}
	au = dA
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	S = d + 4
	av = d + 30
	goto a1
a2:
	m.StepsLeft = b - 1
	dE = Fn7513(m, 18726576, S, av)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aw = S
		ax = av
		ay = 2
		goto c
	}
	bt = dE
	goto a3
a4:
	m.G0 = d + 32
	bu = bt
	goto h
M:
	dS = m.G1
	if dS == 2 {
		goto a5
	}
	U = T
	aB = c
	aC = t
a6:
	d0 = m.G1
	if d0 == 2 {
		goto a7
	}
	aD = 0
a8:
	d7 = m.G1
	bv = 0
	if base.B2i32(d7 == bv)|base.B2i32(aD == bv) != 0 {
		goto a9
	}
	aE = U
ba:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aD == 1) != 0 {
		goto bb
	}
bc:
	ec = m.G1
	if ec == 0 {
		goto bd
	}
be:
	em = m.G1
	if em == 1 {
		h = T
		i = t
		j = f
		k = 4
		goto a
	}
	goto N
a5:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	dY = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	U = dX
	aB = dY
	aC = dZ
	goto a6
i:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = by
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bx
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto be
a7:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aD = d6
	goto a8
a9:
	m.StepsLeft = b - 1
	d8 = Fn4032(m, U, aB, aC)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bx = U
		by = 0
		goto i
	}
	aE = d8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4122(m, aE)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eb = m.G1
	if eb == bw {
		bx = aE
		by = bw
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	V = aG
	goto R
S:
	bz = eo
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 5) != 0 {
		goto bf
	}
bg:
	goto V
bf:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		h = g
		i = V
		j = f
		k = 5
		goto a
	}
	goto bg
W:
	a9 = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if a9 == 0 {
		goto bh
	}
	ev = m.G0
	aJ = ev - 16
	m.G0 = aJ
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG != 0 {
		goto bi
	}
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bH
	ew = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bI = ex
bj:
	b1 = *(*int64)(unsafe.Add(a, uint32(bI+8)))
	m.G0 = aJ + 16
	bJ = base.B2i32(base.B2i32(a9 == b1) == 0)
	if base.B2i32(a9 == b1) == 0 {
		q = g
		a1 = bJ
		goto d
	}
	aK = bJ
j:
	aL = aK
	goto X
bh:
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	if bA != 0 {
		aK = bA
		goto j
	}
	et = m.G0
	aH = 16
	aI = et - aH
	m.G0 = aI
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	eu = *(*int32)(unsafe.Add(a, uint32(bC+aH)))
	bE = *(*int32)(unsafe.Add(a, uint32(eu+32)))
	m.G0 = aI + aH
	bF = base.B2i32(bE == bD)
	if bE == bD {
		aK = bF
		goto j
	}
	q = g
	a1 = bF
	goto d
bi:
	bI = bG
	goto bj
Y:
	m.StepsLeft = b - 1
	ez = Fn8489(m, c, g, 10)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = g
		i = aL
		j = f
		k = 6
		goto a
	}
	u = ez
	goto Z
ab:
	m.StepsLeft = b - 1
	eD = Fn8571(m, c, g)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = g
		i = u
		j = f
		k = 7
		goto a
	}
	W = eD
	goto ac
ad:
	bK = eF
	goto ae
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = eH
	goto ah
ai:
	eJ = m.G1
	if eJ == 2 {
		goto bk
	}
	Y = 16820063
	aO = c
	aP = X
bl:
	eR = m.G1
	if eR == 2 {
		goto bm
	}
	aQ = 0
bn:
	eY = m.G1
	bM = 0
	if base.B2i32(eY == bM)|base.B2i32(aQ == bM) != 0 {
		goto bo
	}
	aR = Y
bp:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bq
	}
br:
	e3 = m.G1
	if e3 == 0 {
		goto bs
	}
bt:
	fd = m.G1
	if fd == 1 {
		h = X
		i = aM
		j = f
		k = 8
		goto a
	}
	goto aj
bk:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(aN)))
	eP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	Y = eO
	aO = eP
	aP = eQ
	goto bl
k:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bP
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	goto bt
bm:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aQ = eX
	goto bn
bo:
	m.StepsLeft = b - 1
	eZ = Fn7538(m, Y)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bO = Y
		bP = 0
		goto k
	}
	aR = eZ
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn4121(m, aR, aO, aP)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e2 = m.G1
	if e2 == bN {
		bO = aR
		bP = bN
		goto k
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fg = 18691712
	gd = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, _consts[101])) = gd + 1
	m.G0 = n + 16
	m.StepsLeft = b
	return aT
am:
	if v&1 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	fi = Fn7945(m, v)
	a = m.M
	b = m.StepsLeft
	bR = fi
bv:
	Z = bR
	goto an
bu:
	bR = v<<8 | 14
	goto bv
ao:
	fk = m.G1
	if fk == 2 {
		goto bw
	}
	aa = 16819939
	aW = c
	aX = Z
bx:
	fs = m.G1
	if fs == 2 {
		goto by
	}
	aY = 0
bz:
	fz = m.G1
	bS = 0
	if base.B2i32(fz == bS)|base.B2i32(aY == bS) != 0 {
		goto bA
	}
	aZ = aa
bB:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aY == 1) != 0 {
		goto bC
	}
bD:
	fE = m.G1
	if fE == 0 {
		goto bE
	}
bF:
	fO = m.G1
	if fO == 1 {
		h = Z
		i = aU
		j = f
		k = 9
		goto a
	}
	goto ap
bw:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 12
	fo = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	fq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aa = fp
	aW = fq
	aX = fr
	goto bx
l:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bV
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bU
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	goto bF
by:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aY = fy
	goto bz
bA:
	m.StepsLeft = b - 1
	fA = Fn7538(m, aa)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bU = aa
		bV = 0
		goto l
	}
	aZ = fA
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4121(m, aZ, aW, aX)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fD = m.G1
	if fD == bT {
		bU = aZ
		bV = bT
		goto l
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fR = *(*int32)(unsafe.Add(a, _consts[102]))
	ab = 0
	fS = m.G0
	a2 = fS - 16
	if 174 < uint32(q) {
		goto bG
	}
	w = q
bH:
	if w == 0 {
		a6 = ab
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(fT) <= uint32(w) {
		a6 = ab
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	bW = a3 + 20
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if fU&1 == 0 {
		goto bI
	}
	a4 = bW
bJ:
	bX = int32(uint32(w) >> 9)
	fW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(fW) <= uint32(bX) {
		ac = ab
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(fX+bX<<2)))
	if a5 == 0 {
		ac = ab
		goto n
	}
	bY = a5 + 20
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if fY&1 != 0 {
		goto bK
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = fZ
bL:
	ac = bZ + w&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a2 + 12
	if ac == 0 {
		goto bM
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a6 = f0
m:
	a7 = a6
bN:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	b0 = a7
	a8 = fR
	goto as
bG:
	w = int32(uint32(q) >> 4)
	goto bH
bI:
	fV = *(*int32)(unsafe.Add(a, uint32(bW)))
	a4 = fV
	goto bJ
bK:
	bZ = bY
	goto bL
bM:
	a7 = 0
	goto bN
at:
	m.StepsLeft = b - 1
	Fn3993(m, a8, 16821035, n)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = b0
		i = a8
		j = f
		k = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b1 = Fn4463(m, ag, I, ah)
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
	Fn4467(m, Q, r)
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
	Fn4544(m, Q)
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
	Fn4467(m, S, e)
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
	Fn4467(m, d, g)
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
	Fn4467(m, d, g)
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
	di = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a8 = dh
	a9 = di
	ba = dj
	aq = dl
	U = dk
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
	dv = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	dw = Fn4579(m, 24)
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
	dz = Fn4463(m, D, 8199, 24)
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
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	Z = be
	goto aV
aW:
	m.StepsLeft = b - 1
	dE = Fn4462(m, Z, Y, 7, 24)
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
	dI = Fn4537(m, 0, 4)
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
	Fn4467(m, d, i)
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
	Fn3075(m, G, aA, g)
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
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, c, u, o, aK, aL, aM, aN, aO, aP, aQ, bz, bA, bB, bC, bD int32
	var bE, bF, O, bG, bH, P, aR, v, Q, aS, R, aT, af, bI, aU, bJ int32
	var ag, aV, aW, w, x, y, ah, ai, g, S, p, bK, T, U, aX, aY int32
	var k, z, h, q, i, bL, bM, aZ, aj, V, ak, a0, a1, bN, W, A int32
	var X, bO, a2, bP, bQ, al, bR, Y, a3, am, an, bS, a4, a5, a6, a7 int32
	var ao, l, r, B, C, Z, s, bT, D, bU, aa, a8, a9, E, j, n int32
	var t, bV, bW, ba, ap, ab, aq, bb, bc, bX, ac, ad, F, bY, bZ, bd int32
	var b0, ar, b1, as, at, au, ae, b2, av, aw, ax, ay, az, aA, b3, G int32
	var H, I, J, K, L, N, b4, be, b5, b6, b7, b8, b9, ca, cb, bf int32
	var cc, cd, ce, cf, cg, ch, ci, bg, cj, ck, aB, cl, bh, bi, cm, cn int32
	var co, cp, cq, cr, cs, ct, bj, cu, cv, cw, cx, cy, cz, cA, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, cB, cC, cD, cE, cF, cG, e, cH, cI, cJ int32
	_ = cm
	f = 0
	bk = m.G1
	if bk == 2 {
		goto e
	}
	c = l0
	u = l1
	o = l2
	aK = f
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	O = f
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	w = u
	x = aK
	y = aL
	ah = aM
	ai = aN
	g = aO
	S = aP
	p = aQ
j:
	bK = m.G1
	if bK == 0 {
		goto k
	}
	k = w
	z = o
	h = y
	q = ah
	i = ai
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	W = z
	A = x
	X = p
n:
	bO = m.G1
	a2 = 0
	if base.B2i32(bO == a2)|base.B2i32(O == a2) != 0 {
		goto o
	}
	al = k
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
r:
	Y = al
	a3 = W
	am = A
	an = X
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	a6 = Y
	a7 = a3
u:
	ao = a6
	l = a7
	r = am
	B = h
	C = q
	Z = i
	s = an
c:
	bT = m.G1
	if bT != 0 {
		goto v
	}
	D = base.B2i32(g == 0)
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	E = D
	j = B
	n = C
	t = Z
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	ac = E
	ad = l
	F = r
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(O == 1) != 0 {
		goto B
	}
	ar = n
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
E:
	as = ac
	at = ad
	au = F
	ae = ar
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
H:
	av = as
	aw = at
	ax = au
	ay = j
	az = ae
	aA = t
d:
	b3 = m.G1
	if b3 == 0 {
		goto I
	}
	G = av
	H = aw
	I = ax
	J = ay
	K = az
	L = aA
	N = s
a:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(O == 2) != 0 {
		goto J
	}
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	m.StepsLeft = b
	return
e:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 40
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
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bp
	u = by
	o = bq
	aK = br
	aL = bs
	aM = bt
	aN = bu
	aO = bv
	aP = bw
	aQ = bx
	goto f
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aJ
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aI
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 40
	m.StepsLeft = b
	return
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	O = bF
	goto h
i:
	bH = m.G0
	P = bH - 16
	m.G0 = P
	aR = u >> 31
	v = aR ^ u - aR
	Q = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 10
	R = base.I32_div_u_s(v, aS)
	aT = v - R*aS | 48
	*(*uint8)(unsafe.Add(a, uint32(P-Q&255+15))) = uint8(aT)
	af = Q + 1
	bI = base.B2i32(9 < uint32(v))
	if 9 < uint32(v) {
		v = R
		Q = af
		goto M
	}
	if u < 0 {
		goto N
	}
	ag = af
	aV = R
O:
	aW = ag & 255
	w = base.B2i32(uint32(o) <= uint32(aW))
	x = R
	y = ag
	ah = bI
	ai = aV
	g = aW
	S = P
	p = aT
	goto j
N:
	aU = P + 5
	bJ = 45
	*(*uint8)(unsafe.Add(a, uint32(aU-af&255+10))) = uint8(bJ)
	ag = Q + 2
	aV = aU
	goto O
k:
	if w != 0 {
		ao = w
		l = o
		r = x
		B = y
		C = ah
		Z = ai
		s = p
		goto c
	}
	T = (o - y) & 255
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(U^-1) < uint32(T) {
		G = w
		H = o
		I = x
		J = y
		K = U
		L = T
		N = p
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = U + T
	k = aX
	z = base.B2i32(uint32(aX) < uint32(aY))
	h = aY
	q = U
	i = T
	goto l
m:
	if z == 0 {
		goto P
	}
	aZ = 1
	if uint32(k) <= uint32(aZ) {
		goto Q
	}
	aj = k
R:
	if 2 <= uint32(h) {
		goto S
	}
	a0 = aj
T:
	a1 = c + 8
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	W = a1
	A = a0
	X = bN
	goto n
P:
	bM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Y = bM
	a3 = z
	am = x
	an = p
	goto s
Q:
	aj = aZ
	goto R
S:
	V = aj
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V < 0 {
		G = k
		H = z
		I = V
		J = h
		K = q
		L = i
		N = p
		goto a
	}
	ak = V << 1
	if uint32(ak) < uint32(h) {
		V = ak
		goto U
	}
	a0 = ak
	goto T
o:
	m.StepsLeft = b - 1
	bP = Fn4610(m, X, A, k)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aC = k
		aD = W
		aE = A
		aF = h
		aG = q
		aH = i
		aI = X
		aJ = 0
		goto b
	}
	al = bP
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	*(*int32)(unsafe.Add(a, uint32(W))) = al
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	a4 = base.B2i32(i == 0)
	if i == 0 {
		ao = Y
		l = a4
		r = am
		B = h
		C = q
		Z = i
		s = an
		goto c
	}
	a5 = Y + q
	base.MemoryFill(m, a5, int32(32), i)
	a6 = a5
	a7 = a4
	goto u
v:
	D = ao
	goto w
x:
	if D != 0 {
		av = D
		aw = l
		ax = r
		ay = B
		az = C
		aA = Z
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aa^-1) < uint32(g) {
		G = D
		H = l
		I = r
		J = B
		K = C
		L = aa
		N = s
		goto a
	}
	a8 = aa + g
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = base.B2i32(uint32(a9) < uint32(a8))
	j = a8
	n = a9
	t = aa
	goto y
z:
	if E == 0 {
		goto V
	}
	ba = 1
	if uint32(n) <= uint32(ba) {
		goto W
	}
	ap = n
X:
	if 2 <= uint32(j) {
		goto Y
	}
	bb = ap
Z:
	bc = c + 8
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bc
	ad = bX
	F = bb
	goto A
V:
	bW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	as = E
	at = l
	au = r
	ae = bW
	goto F
W:
	ap = ba
	goto X
Y:
	ab = ap
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab < 0 {
		G = E
		H = l
		I = ab
		J = j
		K = n
		L = t
		N = s
		goto a
	}
	aq = ab << 1
	if uint32(aq) < uint32(j) {
		ab = aq
		goto aa
	}
	bb = aq
	goto Z
B:
	m.StepsLeft = b - 1
	bZ = Fn4610(m, ad, F, n)
	a = m.M
	b = m.StepsLeft
	bd = 1
	b0 = m.G1
	if b0 == bd {
		aC = ac
		aD = ad
		aE = F
		aF = j
		aG = n
		aH = t
		aI = s
		aJ = bd
		goto b
	}
	ar = bZ
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = F
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if g == 0 {
		av = as
		aw = at
		ax = au
		ay = j
		az = ae
		aA = t
		goto d
	}
	base.MemoryCopy(m, ae+t, S-g+16, g)
	goto H
I:
	m.G0 = S + 16
	m.StepsLeft = b
	return
J:
	be = 0
	b5 = m.G1
	if b5 == 2 {
		goto ab
	}
	bf = be
ac:
	cc = m.G1
	if cc == 2 {
		goto ad
	}
	bg = be
ae:
	cj = m.G1
	if cj == 0 {
		goto af
	}
	aB = bf
ag:
	cl = m.G1
	bh = 0
	if base.B2i32(cl == bh)|base.B2i32(bg == bh) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
ak:
	cz = m.G1
	if cz == 1 {
		aC = G
		aD = H
		aE = I
		aF = J
		aG = K
		aH = L
		aI = N
		aJ = 2
		goto b
	}
	goto K
ab:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	bf = cb
	goto ac
al:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + bj
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aB
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + bj
	goto ak
ad:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	bg = ci
	goto ae
af:
	ck = *(*int32)(unsafe.Add(a, _consts[57]))
	aB = ck
	goto ag
ah:
	bi = 1
	m.StepsLeft = b - 1
	cm = Fn9814(m, 17003065, 33, bi, aB)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == bi {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9199(m *base.Module, l0 int32, l1 int32) {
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
	bF = Fn4610(m, O, C, n)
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
	bO = Fn4610(m, T, D, o)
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
	bX = Fn4610(m, Y, H, p)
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
	ch = *(*int32)(unsafe.Add(a, _consts[57]))
	aG = ch
	goto ar
as:
	bc = 1
	m.StepsLeft = b - 1
	cj = Fn9814(m, 17003065, 33, bc, aG)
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
func Fn9435(m *base.Module, l0 int32, l1 int32) int32 {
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
	bg = Fn9182(m, u, 24, 4)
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16870722
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(l))) = 16912897
	G = l
	goto O
P:
	m.StepsLeft = d - 1
	bN = Fn9809(m, 18694048, 17011899, G)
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
func Fn9511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, a6, a7, j int32
	var o, V, W, X, Y, Z, aa, a8, a9, ba, bb, bc, bd, be, B, bf int32
	var bg, ab, bh, C, c, D, bi, ac, q, E, u, bj, ad, bk, ae, bl int32
	var af, F, v, G, H, I, w, J, bm, ag, x, ah, e, ai, r, f int32
	var bn, aj, k, s, bo, ak, al, am, an, y, bp, ao, bq, br, bs, ap int32
	var h, g, d, bt, z, aq, ar, as, at, K, au, av, aw, ax, bu, ay int32
	var L, p, bv, bw, az, aA, aB, aC, bx, N, aD, A, t, aE, O, aF int32
	var by, aG, P, aH, Q, R, aI, S, T, U, bz, aJ, bA, bB, bC, aK int32
	var bD, aL, aM, aN, aO, aP, aQ, aR, aS, bE, bF, bG, bH, bI, bJ, l int32
	var bK, bL, bM int32
	var bN, aT, aU, bO, bP int64
	_ = bw
	n = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	j = l0
	o = l1
	V = n
	W = n
	X = n
	Y = n
	Z = n
	aa = n
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	B = n
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	C = V
	c = W
	D = Y
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	G = C
	H = X
	I = D
	w = Z
	J = aa
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	ag = G
	x = w
n:
	ah = o
	e = ag
	ai = H
	r = I
	f = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto p
	}
	k = ah
	s = ai
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	y = f
s:
	bp = m.G1
	ao = 0
	if base.B2i32(bp == ao)|base.B2i32(B == ao) != 0 {
		goto t
	}
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	ap = y
w:
	h = k
	g = e
	d = ap
a:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	ar = h
	as = r
y:
	at = ar
	K = g
	au = s
	av = as
	aw = x
	ax = d
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	L = at
	p = av
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	Q = j
	R = L
	aI = au
	S = p
	T = aw
	U = ax
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(B == 1) != 0 {
		goto E
	}
b:
	bB = m.G1
	if bB == 0 {
		goto F
	}
G:
	aK = K
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	j = a0
	o = a1
	V = a2
	W = a3
	X = a7
	Y = a4
	Z = a5
	aa = a6
	goto f
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aS
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aO
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
	m.StepsLeft = b
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto h
i:
	bg = m.G0
	ab = bg - 48
	m.G0 = ab
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	C = 0
	c = ab
	D = base.B2i32(bh != 146)
	goto j
k:
	if D != 0 {
		aK = C
		goto H
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	E = q + 1
	u = *(*int32)(unsafe.Add(a, uint32(o+8)))
	bj = base.B2i32(u-q < 2)
	if u-q < 2 {
		F = bj
		v = E
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bk = base.B2i32(ad != 13)
	if ad != 13 {
		F = bk
		v = E
		goto d
	}
	ae = q + 2
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if bl == 10 {
		goto J
	}
	af = E
K:
	F = ae
	v = af
d:
	G = ac
	H = F
	I = v
	w = base.B2i32(uint32(u) <= uint32(v))
	J = u
	goto l
J:
	af = ae
	goto K
m:
	if w != 0 {
		at = o
		K = G
		au = H
		av = I
		aw = w
		ax = J
		goto z
	}
	ag = 0
	x = o + 8
	goto n
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	k = aj
	s = aj - 101
	goto q
r:
	switch s {
	case 0:
		goto L
	default:
	case 4:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	case 14:
		goto Q
	case 16:
		goto R
	case 19:
		goto S
	}
	y = c + 32
	goto s
R:
	an = e & -961
	h = an
	g = an | 512
	d = f
	goto a
Q:
	am = e & -961
	h = am
	g = am | 256
	d = f
	goto a
O:
	al = e & -961
	h = al
	g = al | 128
	d = f
	goto a
L:
	ak = e & -961
	h = ak
	g = ak | 64
	d = f
	goto a
P:
	h = k
	g = e | 32
	d = f
	goto a
S:
	h = k
	g = e | 8
	d = f
	goto a
N:
	h = k
	g = e | 16
	d = f
	goto a
M:
	h = k
	g = e | 4
	d = f
	goto a
t:
	m.StepsLeft = b - 1
	Fn9198(m, y, k)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aL = j
		aM = k
		aN = e
		aO = s
		aP = r
		aQ = x
		aR = y
		aS = 0
		goto c
	}
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = bs
	goto w
x:
	z = r + 1
	aq = base.B2i32(uint32(z) < uint32(d))
	if uint32(z) < uint32(d) {
		ah = aq
		e = g
		ai = s
		r = z
		f = d
		goto o
	}
	ar = aq
	as = z
	goto y
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c+32)))
	L = base.B2i32(ay == 0)
	p = ay
	goto B
C:
	if L != 0 {
		goto b
	}
	bw = base.B2i32(p == 1)
	if p == 1 {
		goto T
	}
	az = 7
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	if p == 1 {
		goto V
	}
	aA = 16805874
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j+172)))
	aC = *(*int32)(unsafe.Add(a, uint32(j+188)))
	bx = *(*int32)(unsafe.Add(a, uint32(j+192)))
	N = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aD = 0
	A = N
	t = p
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < 8 {
		goto Y
	}
	aE = 8
	bN = *(*int64)(unsafe.Add(a, uint32(A)))
	aT = bN ^ base.I64_extend_i32_u(aD)*72340172838076673
	aU = -9187201950435737472
	if (72340172838076672-aT|aT)&aU == aU {
		A = A + aE
		t = t - aE
		goto X
	}
Z:
	O = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = O + A
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if by == aD {
		P = aF
		goto ab
	}
	aG = O + 1
	if t != aG {
		O = aG
		goto aa
	}
ac:
	P = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	if P != 0 {
		goto ad
	}
	aH = p
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	bO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bP
	Q = j + 276
	R = j + 4
	aI = aB
	S = aC - aB
	T = bx - aC
	U = c + 8
	goto D
T:
	az = 6
	goto U
V:
	aA = 16838447
	goto W
Y:
	if t == 0 {
		goto ac
	}
	goto Z
ad:
	aH = P - N
	goto ae
E:
	m.StepsLeft = b - 1
	Fn9232(m, R, Q, S, T, 256, U, c)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bA = m.G1
	if bA == aJ {
		aL = Q
		aM = R
		aN = K
		aO = aI
		aP = S
		aQ = T
		aR = U
		aS = aJ
		goto c
	}
	goto b
F:
	bC = *(*int32)(unsafe.Add(a, uint32(c+40)))
	m.StepsLeft = b - 1
	Fn4615(m, bC)
	a = m.M
	b = m.StepsLeft
	goto G
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return aK & 65535
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, j, y, k, L, N, O, P, Q, R, S, T, aT, aU, aV int32
	var aW, aX, aY, aZ, z, a0, a1, U, A, c, e, a2, V, B, C, D int32
	var p, W, l, E, a3, a4, r, a5, X, a6, a7, n, a8, a9, Y, F int32
	var Z, ba, s, d, t, bb, aa, bc, bd, ab, be, ac, ad, bf, G, bg int32
	var bh, ae, bi, u, bj, bk, af, bl, bm, ag, bn, bo, ah, bp, bq, ai int32
	var br, bs, aj, bt, bu, ak, H, bv, bw, al, bx, am, an, v, by, ao int32
	var ap, aq, ar, I, o, J, q, as, K, at, au, w, x, av, aw, bz int32
	var ax, bA, bB, ay, h, bC, az, aA, aB, aC, bD, bE, bF, bG, bH, bI int32
	var g, bJ, bK, bL int32
	i = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	j = l0
	y = l1
	k = l2
	L = i
	N = i
	O = i
	P = i
	Q = i
	R = i
	S = i
	T = i
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	z = i
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	A = N
	c = O
	e = S
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	V = A
	B = P
	C = Q
	D = R
l:
	p = y
	W = L
	l = V
	E = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	r = W
o:
	a5 = m.G1
	X = 0
	if base.B2i32(a5 == X)|base.B2i32(z == X) != 0 {
		goto p
	}
	n = r
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	s = n
	d = l
	t = E
s:
	bb = m.G1
	aa = 0
	if t&base.B2i32(bb == aa) == aa {
		goto t
	}
	ad = s
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	ay = e
y:
	h = ay
a:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 44
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aI
	y = aS
	k = aJ
	L = aK
	N = aL
	O = aM
	P = aN
	Q = aO
	R = aP
	S = aQ
	T = aR
	goto f
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aC
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aB
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 44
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
	z = aZ
	goto h
i:
	a1 = m.G0
	U = a1 - 48
	m.G0 = U
	A = base.B2i32(uint32(k) <= uint32(y))
	c = U
	e = -223
	goto j
k:
	if A != 0 {
		h = e
		goto a
	}
	V = 0
	B = j + 20
	C = j + 12
	D = j + 8
	goto l
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	r = a4
	goto o
p:
	m.StepsLeft = b - 1
	a6 = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, k, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		az = r
		aA = l
		aB = E
		aC = 0
		goto c
	}
	n = a6
	goto q
r:
	switch n - 32 {
	case 0, 13:
		F = l
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto A
	default:
	}
	if n == 95 {
		F = l
		goto d
	}
A:
	if 127 < uint32(n) {
		h = e
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(a9)
	Y = l + 1
	if 45 < Y {
		h = e
		goto a
	}
	F = Y
d:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	s = Z
	d = F
	t = base.B2i32(Z == ba)
	goto s
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(z == 1) != 0 {
		goto B
	}
	ac = s
C:
	ad = ac
	goto u
B:
	m.StepsLeft = b - 1
	bd = Fn7102(m, p, k, j)
	a = m.M
	b = m.StepsLeft
	ab = 1
	be = m.G1
	if be == ab {
		az = s
		aA = d
		aB = t
		aC = ab
		goto c
	}
	ac = bd
	goto C
v:
	G = p + ad
	bg = base.B2i32(uint32(G) < uint32(k))
	if uint32(G) < uint32(k) {
		p = G
		W = bg
		l = d
		E = t
		goto m
	}
	goto w
x:
	ae = d + c
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bi)
	u = d - 1
	if 44 < uint32(u) {
		h = e
		goto a
	}
	switch u {
	case 0:
		ak = d
		goto D
	case 1:
		aj = d
		goto E
	case 2, 3:
		ai = d
		goto F
	case 4:
		ah = d
		goto G
	case 5, 6, 7, 8, 9, 10:
		ag = d
		goto H
	case 11, 12, 13, 14:
		af = d
		goto I
	default:
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[104]))))
	af = d + bk
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[104]))))
	ag = bm + af
H:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[104]))))
	ah = ag + bo
G:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[104]))))
	ai = ah + bq
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[104]))))
	aj = ai + bs
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[105]))))
	ak = bu + aj
D:
	H = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae-H))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(H)%32))+uint32(_consts[104]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(H)%32))+uint32(_consts[105]))))
	am = bw + (bx + ak)
	if 7474 < uint32(am) {
		h = e
		goto a
	}
	an = am << 2
	v = int32(*(*int16)(unsafe.Add(a, uint32(an)+uint32(_consts[106]))))
	if v < 0 {
		h = e
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))))
	if by != al {
		h = e
		goto a
	}
	ao = c | 1
	ap = v + 18520989
	if u == 0 {
		goto J
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aq == 0 {
		goto K
	}
	ar = 1
	I = ao + ar
	o = ap
	J = u - ar
	q = aq
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q != as {
		w = o
		x = q
		goto b
	}
	if as == 0 {
		w = o
		x = q
		goto b
	}
	if J == 0 {
		w = o
		x = q
		goto b
	}
	K = 1
	at = o + K
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if au != 0 {
		I = I + K
		o = at
		J = J - K
		q = au
		goto L
	}
	w = at
	x = 0
b:
	av = w
	aw = x
M:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ax = aw - bz
N:
	if ax != 0 {
		h = e
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+18520988+d))))
	if bA != 0 {
		h = e
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[108]))))
	ay = bB
	goto y
J:
	ax = 0
	goto N
K:
	av = ap
	aw = 0
	goto M
z:
	m.G0 = c + 48
	m.StepsLeft = b
	return h
}
