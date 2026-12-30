package p123

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p113"
	"math"
	"unsafe"
)

func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var t, ag, ah, ai, aj, ak, b, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, o, e, u, v, d, w, x, y, z, A int32
	var B, C, D, E, F, aA, aB, aC, aD, aE, aF, aG, p, aH, W, G int32
	var aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, aR, H, I, q, X, Y int32
	var aS, aT, aU, aV, aW, aX, aY, Z, aZ, a0, J, aa, a1, a2, a3, K int32
	var L, a4, ab, a5, a6, ac, a7, a8, a9, ba, bb, bc, bd, l, be, bf int32
	var bg, ad, bh, h, bi, ae, bj, bk, N, bl, bm, bn, i, f, n, r int32
	var bo, bp, af, bq, br, bs, bt, bu, j, O, s, bv, bw, bx, by, P int32
	var Q, R, S, T, U, bz, bA, bB, bC, bD, bE, c, bF, bG, bH int32
	var bI, V float64
	t = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	o = l0
	e = l1
	u = l2
	v = l3
	d = l4
	w = l5
	V = l6
	x = l7
	y = l8
	z = l9
	A = l10
	B = l11
	C = l12
	D = l13
	E = t
	F = t
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	p = t
j:
	aH = m.G1
	W = 0
	if base.B2i32(aH == W)|base.B2i32(p == W) != 0 {
		goto k
	}
	h = E
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	f = o
	n = e
	r = F
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
p:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
c:
	br = m.G1
	if br == 0 {
		goto r
	}
	O = n
	s = d
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
d:
	by = m.G1
	if by == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 68
	ak = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = al
	e = az
	u = am
	v = an
	d = ao
	w = ap
	V = bI
	x = aq
	y = ar
	z = as
	A = at
	B = au
	C = av
	D = aw
	E = ax
	F = ay
	goto h
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 68
	m.StepsLeft = g
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
	goto j
k:
	G = 0
	aI = m.G1
	if aI == 2 {
		goto x
	}
	H = o
	I = 36
	q = 17201076
	X = G
	Y = G
y:
	aS = m.G1
	if aS == 2 {
		goto z
	}
	Z = G
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	K = X
	L = Y
C:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto D
	}
	ac = q
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G1
	if bh == 1 {
		P = o
		Q = e
		R = d
		S = E
		T = F
		U = 0
		goto e
	}
	h = ad
	goto l
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	H = aN
	I = aO
	q = aP
	X = aR
	Y = aQ
	goto y
G:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	ad = 0
	goto f
z:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Z = aY
	goto A
B:
	a0 = m.G0
	J = a0 - 16
	m.G0 = J
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aa
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+328)))
	K = a3
	L = J
	goto C
D:
	m.StepsLeft = g - 1
	a5 = Fn4474(m, K, H, I, q)
	a = m.M
	g = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto G
	}
	ac = a5
	goto E
F:
	m.G0 = L + 16
	ad = ac
	goto f
m:
	ae = h + 20
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bj&1 == 0 {
		goto H
	}
	N = ae
I:
	if e == 0 {
		i = e
		goto a
	}
	if e&3 != 0 {
		i = e
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl&31 != 15 {
		i = e
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bm != 3 {
		i = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	i = bn
a:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	f = N
	n = i
	r = base.B2i32(i == 0)
	goto n
H:
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = bk
	goto I
o:
	if r != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	goto p
q:
	m.StepsLeft = g - 1
	Fn4467(m, h, n)
	a = m.M
	g = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		P = f
		Q = n
		R = d
		S = h
		T = r
		U = af
		goto e
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	if d == 0 {
		j = d
		goto b
	}
	if d&3 != 0 {
		j = d
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 15 {
		j = d
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bt != 3 {
		j = d
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = bu
b:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	O = base.B2i32(j == 0)
	s = j
	goto s
t:
	if O != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	goto u
v:
	m.StepsLeft = g - 1
	Fn4467(m, h, s)
	a = m.M
	g = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		P = f
		Q = O
		R = s
		S = h
		T = r
		U = 2
		goto e
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*float32)(unsafe.Add(a, uint32(f)+12)) = base.F32_demote_f64(V)
	*(*int32)(unsafe.Add(a, uint32(f))) = D | 128
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C | (z<<17 | y<<22 | A<<12 | B<<6)
	m.StepsLeft = g
	return h
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bZ, b0, b1, b2, b3, h, b4, b5, b6, b7, b8, b9, ca, d, c int32
	var e, l, bb, bc, bd, cb, cc, cd, ce, cf, cg, ch, i, ci, cj, be int32
	var ck, g, f, n, cl, cm, bf, W, cn, co, cp, cq, cr, t, cs, ct int32
	var cu, cv, cw, u, X, v, bg, aw, cx, cy, cz, cA, cB, cC, cD, Y int32
	var cE, cF, ax, w, cG, bh, cH, cI, Z, cJ, cK, cL, x, aa, cM, bi int32
	var cN, cO, bj, cP, ay, cQ, az, cR, cS, bk, cT, cU, cV, cW, cX, aA int32
	var aB, aC, aD, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, c7, c8, c9 int32
	var ab, da, db, dc, dd, de, z, df, dg, dh, di, dj, A, ac, B, bl int32
	var aE, dk, dl, dm, dn, do, dp, dq, ad, dr, ds, aF, C, dt, bm, du int32
	var dv, ae, dw, dx, dy, D, af, dz, bn, dA, dB, bo, dC, aG, dD, aH int32
	var dE, dF, bp, dG, dH, dI, dJ, dK, aI, aJ, aK, aL, dL, dM, dN, dO int32
	var dP, dQ, E, dR, dS, dT, bq, dU, dV, dW, ag, dX, dY, dZ, d0, d1 int32
	var F, d2, d3, d4, d5, d6, G, ah, H, br, aM, d7, d8, d9, ea, eb int32
	var ec, ed, ai, ee, ef, aN, I, eg, bs, eh, ei, aj, ej, ek, el, J int32
	var ak, em, bt, en, eo, bu, ep, aO, eq, aP, er, es, bv, et, eu, ev int32
	var ew, ex, aQ, aR, aS, aT, ey, ez, eA, eB, eC, eD, K, eE, eF, eG int32
	var eH, eI, eJ, o, eK, eL, eM, eN, eO, L, eP, eQ, eR, eS, eT, aU int32
	var bw, bx, by, bz, eU, eV, eW, eX, eY, eZ, e0, aV, e1, e2, bA, e3 int32
	var bB, aW, al, am, N, bC, e4, e5, e6, e7, e8, e9, bD, fa, fb, bE int32
	var an, fc, fd, bF, fe, p, ff, bG, bH, fg, fh, fi, fj, fk, fl, O int32
	var fm, fn, fo, bI, fp, j, fq, ao, fr, aX, bJ, bK, aY, aZ, fs, ap int32
	var ft, fu, fv, fw, fx, P, fy, fz, fA, fB, fC, Q, aq, R, bL, a0 int32
	var fD, fE, fF, fG, fH, fI, fJ, ar, fK, fL, a1, S, fM, bM, fN, fO int32
	var as, fP, fQ, fR, T, at, fS, bN, fT, fU, bO, fV, a2, fW, a3, fX int32
	var fY, bP, fZ, f0, f1, f2, f3, a4, a5, a6, a7, f4, f5, f6, f7, f8 int32
	var f9, U, ga, gb, gc, gd, au, av, ge, bQ, bR, gf, bS, a8, bT, gg int32
	var bU, bV, a9, ba, gh, gi, gj, bW, gk, gl, bX, bY, gm, q, r, s int32
	var gn, gp, gq, gr, gs, gt, k, gu, gv, gw int32
	var gx, gy, gz, gA, gB int64
	_, _, _, _ = cT, dG, et, fZ
	V = 0
	bZ = m.G1
	if bZ == 2 {
		goto p
	}
	d = l0
	c = l1
	e = l2
	l = l3
	bb = V
	bc = V
	bd = V
q:
	cb = m.G1
	if cb == 2 {
		goto r
	}
	i = V
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	g = bb
	f = bc
	n = bd
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
w:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(i == bf) != 0 {
		goto x
	}
y:
	c8 = m.G1
	if c8 == 0 {
		goto c
	}
z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dV = m.G1
	if dV == 0 {
		goto c
	}
C:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	eI = m.G1
	if eI == 0 {
		goto c
	}
F:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	j = g
H:
	fq = m.G1
	if fq != 0 {
		goto I
	}
	ao = base.B2i32(e == 0)
J:
	fr = m.G1
	if fr == 0 {
		goto K
	}
	aY = j
	aZ = ao
L:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	au = aY
	av = aZ
d:
	ge = m.G1
	if ge == 0 {
		goto O
	}
	bQ = au
	bR = av
P:
	gf = m.G1
	if gf != 0 {
		goto Q
	}
	bS = 28
R:
	a8 = bS
	bT = bR
S:
	gg = m.G1
	if gg == 0 {
		goto T
	}
	a9 = a8
	ba = bT
U:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
	bW = d
W:
	gk = m.G1
	if gk == 0 {
		goto X
	}
c:
	gl = m.G1
	if gl != 0 {
		goto Y
	}
	bX = c
Z:
	bY = bX
aa:
	gm = m.G1
	if gm == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = b4
	c = ca
	e = b5
	l = b6
	bb = b7
	bc = b8
	bd = b9
	goto q
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = s
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 28
	m.StepsLeft = b
	return 0
r:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	i = ch
	goto s
t:
	cj = m.G0
	be = cj - 16
	m.G0 = be
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 24
	f = int32(uint32(ck)>>8)&127 - 14
	n = be
	goto u
v:
	switch f {
	case 0, 1:
		bQ = g
		bR = f
		goto P
	case 2:
		goto z
	case 3:
		goto C
	default:
		goto F
	case 32:
		a8 = g
		bT = f
		goto S
	case 33:
	}
	goto w
x:
	W = 0
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	u = d
	X = 16893662
	v = W
	bg = W
	aw = W
ad:
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	Y = W
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	w = bg
ah:
	cG = m.G1
	bh = 0
	if base.B2i32(cG == bh)|base.B2i32(Y == bh) != 0 {
		goto ai
	}
	Z = X
aj:
	cJ = m.G1
	if cJ == 0 {
		goto ak
	}
	x = v
	aa = aw
al:
	cM = m.G1
	if x != 0 {
		goto am
	}
	bi = 1
an:
	if bi != 0 {
		goto ao
	}
	az = x
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
ar:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Y == 2) != 0 {
		goto as
	}
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
i:
	c7 = m.G1
	if c7 == 1 {
		q = g
		r = f
		s = 0
		goto a
	}
	goto y
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = cs
	X = cw
	v = ct
	bg = cu
	aw = cv
	goto ad
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aD
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aC
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	goto i
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	Y = cD
	goto af
ag:
	cF = m.G0
	ax = cF - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = v
	w = ax
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn7448(m, X, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aA = X
		aB = v
		aC = aw
		aD = 0
		goto e
	}
	Z = cH
	goto aj
ak:
	cK = *(*int32)(unsafe.Add(a, uint32(u)+256))
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	x = cL
	aa = cK
	goto al
am:
	bi = cM
	goto an
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Y == 1) != 0 {
		goto av
	}
	ay = x
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
ay:
	az = ay
	goto ap
av:
	m.StepsLeft = b - 1
	cO = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cP = m.G1
	if cP == bj {
		aA = Z
		aB = x
		aC = aa
		aD = bj
		goto e
	}
	ay = cO
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[1])) = ay
	goto ay
aq:
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	goto ar
as:
	bk = 1
	m.StepsLeft = b - 1
	cT = Fn8625(m, aa, az, bk, w)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bk {
		aA = Z
		aB = az
		aC = aa
		aD = 2
		goto e
	}
	goto at
au:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(u)+240)))
	cX = cW | 4096
	*(*uint16)(unsafe.Add(a, uint32(u)+240)) = uint16(cX)
	m.G0 = w + 16
	goto i
A:
	ab = 0
	da = m.G1
	if da == 2 {
		goto az
	}
	A = d
	ac = 16923509
	B = ab
	bl = ab
	aE = ab
aA:
	dk = m.G1
	if dk == 2 {
		goto aB
	}
	ad = ab
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
	C = bl
aE:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(ad == bm) != 0 {
		goto aF
	}
	ae = ac
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	D = B
	af = aE
aI:
	dz = m.G1
	if D != 0 {
		goto aJ
	}
	bn = 1
aK:
	if bn != 0 {
		goto aL
	}
	aH = D
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
aO:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(ad == 2) != 0 {
		goto aP
	}
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
j:
	bq = 1
	dU = m.G1
	if dU == bq {
		q = g
		r = f
		s = bq
		goto a
	}
	goto B
az:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	di = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = df
	ac = dj
	B = dg
	bl = dh
	aE = di
	goto aA
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aL
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aK
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	goto j
aB:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ad = dq
	goto aC
aD:
	ds = m.G0
	aF = ds - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = B
	C = aF
	goto aE
aF:
	m.StepsLeft = b - 1
	du = Fn7448(m, ac, B)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aI = ac
		aJ = B
		aK = aE
		aL = 0
		goto f
	}
	ae = du
	goto aG
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(A)+256))
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	D = dy
	af = dx
	goto aI
aJ:
	bn = dz
	goto aK
aL:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ad == 1) != 0 {
		goto aS
	}
	aG = D
aT:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
aV:
	aH = aG
	goto aM
aS:
	m.StepsLeft = b - 1
	dB = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dC = m.G1
	if dC == bo {
		aI = ae
		aJ = D
		aK = af
		aL = bo
		goto f
	}
	aG = dB
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[1])) = aG
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	goto aO
aP:
	bp = 1
	m.StepsLeft = b - 1
	dG = Fn8625(m, af, aH, bp, C)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bp {
		aI = ae
		aJ = aH
		aK = af
		aL = 2
		goto f
	}
	goto aQ
aR:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+240)))
	dK = dJ | 4096
	*(*uint16)(unsafe.Add(a, uint32(A)+240)) = uint16(dK)
	m.G0 = C + 16
	goto j
D:
	ag = 0
	dX = m.G1
	if dX == 2 {
		goto aW
	}
	G = d
	ah = 16913456
	H = ag
	br = ag
	aM = ag
aX:
	d7 = m.G1
	if d7 == 2 {
		goto aY
	}
	ai = ag
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	I = br
a1:
	eg = m.G1
	bs = 0
	if base.B2i32(eg == bs)|base.B2i32(ai == bs) != 0 {
		goto a2
	}
	aj = ah
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	J = H
	ak = aM
a5:
	em = m.G1
	if J != 0 {
		goto a6
	}
	bt = 1
a7:
	if bt != 0 {
		goto a8
	}
	aP = J
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
bb:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
k:
	eH = m.G1
	if eH == 1 {
		q = g
		r = f
		s = 2
		goto a
	}
	goto E
aW:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = d2
	ah = d6
	H = d3
	br = d4
	aM = d5
	goto aX
g:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = aT
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aS
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	goto k
aY:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ai = ed
	goto aZ
a0:
	ef = m.G0
	aN = ef - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	I = aN
	goto a1
a2:
	m.StepsLeft = b - 1
	eh = Fn7448(m, ah, H)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aQ = ah
		aR = H
		aS = aM
		aT = 0
		goto g
	}
	aj = eh
	goto a3
a4:
	ek = *(*int32)(unsafe.Add(a, uint32(G)+256))
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	J = el
	ak = ek
	goto a5
a6:
	bt = em
	goto a7
a8:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ai == 1) != 0 {
		goto bf
	}
	aO = J
bg:
	eq = m.G1
	if eq == 0 {
		goto bh
	}
bi:
	aP = aO
	goto a9
bf:
	m.StepsLeft = b - 1
	eo = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ep = m.G1
	if ep == bu {
		aQ = aj
		aR = J
		aS = ak
		aT = bu
		goto g
	}
	aO = eo
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[1])) = aO
	goto bi
ba:
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	goto bb
bc:
	bv = 1
	m.StepsLeft = b - 1
	et = Fn8625(m, ak, aP, bv, I)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bv {
		aQ = aj
		aR = aP
		aS = ak
		aT = 2
		goto g
	}
	goto bd
be:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(G)+240)))
	ex = ew | 4096
	*(*uint16)(unsafe.Add(a, uint32(G)+240)) = uint16(ex)
	m.G0 = I + 16
	goto k
G:
	o = 0
	eK = m.G1
	if eK == 2 {
		goto bj
	}
	aU = d
	bw = o
	bx = o
	by = o
	bz = o
bk:
	eU = m.G1
	if eU == 2 {
		goto bl
	}
	aV = o
bm:
	e1 = m.G1
	if e1 == 0 {
		goto bn
	}
	aW = bw
	al = bx
	am = by
	N = bz
	bC = o
bo:
	e4 = m.G1
	if e4 == 0 {
		goto bp
	}
bq:
	e9 = m.G1
	bD = 0
	if base.B2i32(e9 == bD)|base.B2i32(aV == bD) != 0 {
		goto br
	}
	bE = am
bs:
	an = bE
l:
	fc = m.G1
	if fc == 0 {
		goto bt
	}
bu:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(aV == 1) != 0 {
		goto bv
	}
bw:
	p = al
b:
	ff = m.G1
	if ff == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fp = m.G1
	if fp == 1 {
		q = g
		r = f
		s = 3
		goto a
	}
	j = bI
	goto H
bj:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(L)))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aU = eP
	bw = eT
	bx = eQ
	by = eS
	bz = eR
	goto bk
n:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bH
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aW
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	bI = 0
	goto m
bl:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aV = e0
	goto bm
bn:
	e2 = m.G0
	bA = e2 - 16
	m.G0 = bA
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = int32(uint32(e3)>>8) & 127
	aW = bB
	al = 0
	am = 16922759
	N = bA
	bC = bB - 14
	goto bo
bp:
	switch bC {
	case 0, 1, 25, 28, 32, 33:
		p = al
		goto b
	default:
	case 22, 23:
		goto by
	case 24:
		goto bz
	case 26:
		goto bA
	case 27:
		goto bB
	case 99:
		an = am
		goto l
	case 100:
		goto bC
	}
	goto bq
bC:
	an = 16918203
	goto l
bB:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = e8
	goto b
bA:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = e7
	goto b
bz:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = e6
	goto b
by:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = e5
	goto b
br:
	m.StepsLeft = b - 1
	fa = Fn5867(m, aW)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bG = am
		bH = 0
		goto n
	}
	bE = fa
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn946(m, aU, 16818172, N)
	a = m.M
	b = m.StepsLeft
	bF = 1
	fe = m.G1
	if fe == bF {
		bG = an
		bH = bF
		goto n
	}
	goto bw
bx:
	m.G0 = N + 16
	bI = p
	goto m
I:
	ao = f
	goto J
K:
	if ao != 0 {
		au = j
		av = ao
		goto d
	}
	aX = base.B2i32(j == 0)
	if j == 0 {
		au = j
		av = aX
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = base.B2i32(bJ&32512 != 20224)
	if bJ&32512 != 20224 {
		au = bK
		av = aX
		goto d
	}
	aY = bK
	aZ = aX
	goto L
M:
	ap = 0
	ft = m.G1
	if ft == 2 {
		goto bD
	}
	Q = d
	aq = 16845512
	R = ap
	bL = ap
	a0 = ap
bE:
	fD = m.G1
	if fD == 2 {
		goto bF
	}
	ar = ap
bG:
	fK = m.G1
	if fK == 0 {
		goto bH
	}
	S = bL
bI:
	fM = m.G1
	bM = 0
	if base.B2i32(fM == bM)|base.B2i32(ar == bM) != 0 {
		goto bJ
	}
	as = aq
bK:
	fP = m.G1
	if fP == 0 {
		goto bL
	}
	T = R
	at = a0
bM:
	fS = m.G1
	if T != 0 {
		goto bN
	}
	bN = 1
bO:
	if bN != 0 {
		goto bP
	}
	a3 = T
bQ:
	fX = m.G1
	if fX == 0 {
		goto bR
	}
bS:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(ar == 2) != 0 {
		goto bT
	}
bU:
	f1 = m.G1
	if f1 == 0 {
		goto bV
	}
o:
	gd = m.G1
	if gd == 1 {
		q = aY
		r = aZ
		s = 4
		goto a
	}
	goto N
bD:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 20
	fx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	fz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = fy
	aq = fC
	R = fz
	bL = fA
	a0 = fB
	goto bE
h:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a7
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a6
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	goto o
bF:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ar = fJ
	goto bG
bH:
	fL = m.G0
	a1 = fL - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = R
	S = a1
	goto bI
bJ:
	m.StepsLeft = b - 1
	fN = Fn7448(m, aq, R)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		a4 = aq
		a5 = R
		a6 = a0
		a7 = 0
		goto h
	}
	as = fN
	goto bK
bL:
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)+256))
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	T = fR
	at = fQ
	goto bM
bN:
	bN = fS
	goto bO
bP:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(ar == 1) != 0 {
		goto bW
	}
	a2 = T
bX:
	fW = m.G1
	if fW == 0 {
		goto bY
	}
bZ:
	a3 = a2
	goto bQ
bW:
	m.StepsLeft = b - 1
	fU = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fV = m.G1
	if fV == bO {
		a4 = as
		a5 = T
		a6 = at
		a7 = bO
		goto h
	}
	a2 = fU
	goto bX
bY:
	*(*int32)(unsafe.Add(a, _consts[1])) = a2
	goto bZ
bR:
	*(*int32)(unsafe.Add(a, uint32(S))) = as
	goto bS
bT:
	bP = 1
	m.StepsLeft = b - 1
	fZ = Fn8625(m, at, a3, bP, S)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == bP {
		a4 = as
		a5 = a3
		a6 = at
		a7 = 2
		goto h
	}
	goto bU
bV:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+240)))
	f3 = f2 | 4096
	*(*uint16)(unsafe.Add(a, uint32(Q)+240)) = uint16(f3)
	m.G0 = S + 16
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	gx = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = gy
	bY = e
	goto aa
Q:
	bS = bQ
	goto R
T:
	gz = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gz
	bU = c + a8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	gA = *(*int64)(unsafe.Add(a, uint32(bV)+4))
	*(*int64)(unsafe.Add(a, uint32(n))) = gA
	a9 = bU
	ba = bV
	goto U
V:
	m.StepsLeft = b - 1
	gi = Fn863(m, d, ba, e, n)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		q = a9
		r = ba
		s = 5
		goto a
	}
	bW = gi
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW
	gB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = gB
	goto c
Y:
	bX = e
	goto Z
ab:
	m.G0 = n + 16
	m.StepsLeft = b
	return bY
}
func Fn1108(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bJ, bK, bL, bM, bN, j, bO, bP, bQ, bR, bS, s, ab, ac, t int32
	var aA, bT, f, bU, bV, bW, bX, bY, bZ, b0, k, b1, aB, u, b2, b3 int32
	var b4, b5, b6, v, b7, b8, b9, ca, d, g, l, aC, cb, cc, cd, ce int32
	var cf, cg, ch, ad, ci, h, cj, ck, aD, aE, aF, w, x, cl, ae, aG int32
	var cm, aH, cn, co, cp, aI, cq, aJ, y, z, cr, cs, af, ct, aK, cu int32
	var cv, aL, aM, aN, aO, cw, cx, cy, cz, cA, cB, A, cC, cD, cE, aP int32
	var cF, b, cG, aQ, B, C, cH, aR, aS, cI, D, n, E, cJ, aT, ag int32
	var ah, F, aU, aV, aW, G, aX, H, e, I, ai, aY, aZ, aj, a0, a1 int32
	var ak, al, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cK, bc, bd, be int32
	var cL, bf, bg, cM, cN, bh, cO, bi, cP, cQ, bj, cR, cS, cT, cU, bk int32
	var cV, cW, bl, cX, cY, cZ, c0, bm, bn, c1, c2, o, J, p, am, an int32
	var bo, c3, c4, bp, q, K, L, N, c5, ao, c6, c7, c8, c9, da, O int32
	var db, dc, dd, de, P, ap, bq, br, df, dg, dh, di, dj, dk, dl, bs int32
	var dm, dn, do, aq, ar, dp, bt, dq, dr, bu, ds, dt, du, dv, dw, dx int32
	var dy, Q, dz, dA, dB, bv, bw, dC, R, dD, dE, S, dF, dG, dH, dI int32
	var dJ, dK, bx, dL, dM, as, T, dN, dO, dP, dQ, dR, dS, dT, at, dU int32
	var by, dV, dW, au, dX, dY, bz, dZ, bA, bB, d0, d1, d2, d3, d4, d5 int32
	var bC, d6, d7, d8, d9, av, aw, ax, U, ay, ea, bD, bE, bF, bG, bH int32
	var eb, ec, az, ed, ee, ef, V, W, X, Y, Z, aa, eg, eh, ei, ej int32
	var ek, el, r, em, en, eo int32
	var bI int64
	_ = dY
	i = 0
	bJ = m.G1
	if bJ == 2 {
		goto l
	}
	s = l0
	ab = i
	ac = i
	t = i
	aA = i
m:
	bT = m.G1
	if bT != 0 {
		goto n
	}
	f = 2
o:
	bU = m.G1
	if bU == 2 {
		goto p
	}
	k = i
q:
	b1 = m.G1
	aB = 0
	if base.B2i32(b1 == aB)|base.B2i32(k == aB) != 0 {
		goto r
	}
	b = s
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	B = ab
	C = ac
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
	D = B
	n = C
	E = t
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	q = D
	K = n
	L = f
	N = E
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	R = L
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
	S = b
C:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	av = S
	aw = q
	ax = K
	U = R
	ay = N
d:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	bD = av
	bE = aw
	bF = ax
	bG = U
	bH = ay
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	az = bD
I:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aa
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = c
	return 0
l:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = bO
	ab = bP
	ac = bQ
	t = bR
	aA = bS
	goto m
n:
	f = aA
	goto o
p:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	k = b0
	goto q
r:
	u = 0
	b2 = m.G1
	if b2 == 2 {
		goto M
	}
	d = s
	g = 17317340
	l = u
	aC = u
N:
	cb = m.G1
	if cb == 2 {
		goto O
	}
	ad = u
P:
	ci = m.G1
	if ci != 0 {
		goto Q
	}
	h = base.B2i32(d == 0)
R:
	cj = m.G1
	if cj == 0 {
		goto S
	}
	aF = u
	w = l
	x = h
T:
	cl = m.G1
	if cl == 0 {
		goto U
	}
V:
	cm = m.G1
	aH = 0
	if base.B2i32(cm == aH)|base.B2i32(ad == aH) != 0 {
		goto W
	}
X:
	co = m.G1
	if co == 0 {
		goto Y
	}
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	y = w
	z = x
c:
	cr = m.G1
	if cr == 0 {
		goto ab
	}
	af = g
ac:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		V = s
		W = ab
		X = ac
		Y = f
		Z = t
		aa = 0
		goto a
	}
	b = aP
	goto s
M:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = b7
	g = b8
	l = ca
	aC = b9
	goto N
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aM
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aP = 0
	goto e
O:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = ch
	goto P
Q:
	h = aC
	goto R
S:
	if h != 0 {
		y = l
		z = h
		goto c
	}
	if d&3 != 0 {
		y = l
		z = h
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck&31 != 12 {
		y = l
		z = h
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aE = aD & -2
	aF = aE
	w = aD
	x = aE
	goto T
U:
	ae = aF
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g == ae {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aG != 0 {
		ae = aG
		goto ag
	}
	goto V
W:
	m.StepsLeft = c - 1
	Fn4019(m, x, g)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aL = g
		aM = w
		aN = x
		aO = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aI = d + 20
	if w&1 != 0 {
		goto ah
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cq
ai:
	aP = aJ
	goto e
ah:
	aJ = aI
	goto ai
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	af = cs
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn4020(m, d, af)
	a = m.M
	c = m.StepsLeft
	aK = 1
	cu = m.G1
	if cu == aK {
		aL = af
		aM = y
		aN = z
		aO = aK
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = aQ
	C = base.B2i32(aQ == 2)
	goto u
v:
	if C != 0 {
		bD = b
		bE = B
		bF = C
		bG = f
		bH = t
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR & -2
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = base.B2i32(cI <= aS)
	n = aS
	E = aR
	goto w
x:
	if D != 0 {
		av = b
		aw = D
		ax = n
		U = f
		ay = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + aT
	*(*int32)(unsafe.Add(a, uint32(b))) = E | aT
	ag = b + 16
	ah = 0
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if F <= ah {
		goto g
	}
	aU = F & 3
	aV = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 4 <= uint32(F) {
		goto aj
	}
	a0 = ah
ak:
	a1 = a0 << 2
	ak = aW + a1
	al = a1 + aV
	a2 = aU
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	a4 = 4
	a5 = a2 - 1
	if a5 != 0 {
		ak = ak + a4
		al = al + a4
		a2 = a5
		goto al
	}
g:
	a6 = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 == 0 {
		goto am
	}
	if a6 <= a7 {
		goto an
	}
	bb = b + 24
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 16
	m.StepsLeft = c - 1
	bd = Fn9851(m, cK, bc)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd
	be = b + 28
	cL = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = c - 1
	bf = Fn9851(m, cL, bc)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
ao:
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
an:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	bh = 0
ap:
	if bh != 0 {
		goto aq
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cQ != 1 {
		goto ar
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cU
as:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	o = bk
	J = cW
at:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am < o {
		av = b
		aw = o
		ax = J
		U = f
		ay = p
		goto d
	}
	if J < am {
		goto au
	}
	an = am
av:
	bo = p + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if c3&32 != 0 {
		goto aw
	}
	bp = bo
ax:
	q = an - o
	K = an
	L = bp + o
	N = p
	goto y
aj:
	G = 0
	aX = ah
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = G + aW
	e = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	I = G + aV
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(H+ai))) = e
	*(*int32)(unsafe.Add(a, uint32(I+ai))) = e
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(H+aY))) = e
	*(*int32)(unsafe.Add(a, uint32(I+aY))) = e
	aZ = 12
	*(*int32)(unsafe.Add(a, uint32(H+aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(I+aZ))) = e
	aj = aX + ai
	if F&2147483644 != aj {
		G = G + 16
		aX = aj
		goto ay
	}
	if aU == 0 {
		goto g
	}
	a0 = aj
	goto ak
h:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	o = bn + bm
	J = c2 + bn
	goto at
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY - cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = c0
	goto h
b:
	bg = b + 24
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = c - 1
	Fn9849(m, cM)
	a = m.M
	c = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.StepsLeft = c - 1
	Fn9849(m, cN)
	a = m.M
	c = m.StepsLeft
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = bI
	*(*int64)(unsafe.Add(a, uint32(ag))) = bI
	bh = -5
	goto ap
am:
	a8 = 16
	m.StepsLeft = c - 1
	a9 = Fn9848(m, a8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+24))) = a9
	m.StepsLeft = c - 1
	ba = Fn9848(m, a8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ba
	if a9 == 0 {
		goto b
	}
	if ba != 0 {
		goto ao
	}
	goto b
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cP != 0 {
		bk = bi
		goto as
	}
	bm = bi
	goto h
au:
	an = J
	goto av
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = c4
	goto ax
z:
	ao = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	P = L
	ap = q
	bq = ao
	br = ao
aA:
	df = m.G1
	if df == 2 {
		goto aB
	}
	bs = ao
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	aq = bq
	ar = br
aE:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(bs == bt) != 0 {
		goto aF
	}
	bu = P
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 1
	dC = m.G1
	if dC == bw {
		V = b
		W = q
		X = K
		Y = L
		Z = N
		aa = bw
		goto a
	}
	R = bv
	goto A
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	de = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = db
	ap = dc
	bq = de
	br = dd
	goto aA
aI:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aq
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bv = 0
	goto i
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bs = dl
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[2]))
	do = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = do
	ar = dn
	goto aE
aF:
	m.StepsLeft = c - 1
	dq = Fn7527(m, aq, P, ap, ar)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aI
	}
	bu = dq
	goto aG
aH:
	bv = bu
	goto i
B:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = dE
	goto C
D:
	dG = m.G1
	if dG == 2 {
		goto aJ
	}
	as = R
	T = S
aK:
	dN = m.G1
	if dN == 2 {
		goto aL
	}
	at = 0
aM:
	dU = m.G1
	by = 0
	if base.B2i32(dU == by)|base.B2i32(at == by) != 0 {
		goto aN
	}
	au = T
aO:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
j:
	d9 = m.G1
	if d9 == 1 {
		V = S
		W = q
		X = K
		Y = R
		Z = N
		aa = 2
		goto a
	}
	goto E
aJ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	as = dL
	T = dM
	goto aK
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = as
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	goto j
aL:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	at = dT
	goto aM
aN:
	m.StepsLeft = c - 1
	dV = Fn3568(m, T)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bA = T
		bB = 0
		goto k
	}
	au = dV
	goto aO
aP:
	m.StepsLeft = c - 1
	dY = Fn3597(m, as, au)
	a = m.M
	c = m.StepsLeft
	bz = 1
	dZ = m.G1
	if dZ == bz {
		bA = au
		bB = bz
		goto k
	}
	goto j
F:
	m.StepsLeft = c
	return U
H:
	ec = *(*int32)(unsafe.Add(a, _consts[4]))
	az = ec
	goto I
J:
	m.StepsLeft = c - 1
	Fn3993(m, az, 16797766, 0)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		V = az
		W = bE
		X = bF
		Y = bG
		Z = bH
		aa = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var N, ab, O, b, ac, ad, ae, af, p, aW, aX, aY, aZ, a0, a1, a2 int32
	var q, a3, P, ag, ah, ai, a4, aj, u, i, e, v, j, a5, ak, al int32
	var w, r, a6, am, a7, an, a8, a9, ao, ba, bb, ap, x, g, bc, aq int32
	var bd, ar, be, bf, as, bg, s, y, k, t, bh, at, bi, bj, bk, bl int32
	var bm, au, bn, bo, z, av, bp, Q, bq, br, bs, bt, bu, bv, bw, bx int32
	var aw, by, bz, R, bA, ax, bB, bC, S, bD, bE, bF, bG, bH, bI, ay int32
	var bJ, bK, bL, az, aA, bM, A, bN, B, bO, bP, bQ, T, bR, bS, aB int32
	var U, l, V, W, X, Y, bT, n, bU, aC, bV, aD, bW, aE, bX, o int32
	var C, bY, bZ, D, Z, aa, aF, b0, b1, b2, aG, aH, b3, E, F, G int32
	var H, I, J, K, L, b4, b5, b6, b7, b8, b9, f, ca, cb, cc int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	N = l0
	ab = l1
	O = l2
	b = l3
	ac = h
	ad = h
	ae = h
	af = h
	p = h
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	q = h
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = ab
	i = ac
	e = ad
	v = ae
	j = af
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	w = u
	r = v
m:
	a6 = m.G1
	if r != 0 {
		goto n
	}
	am = 1
o:
	if am != 0 {
		goto p
	}
	x = w
	g = i
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	s = x
	y = r
	k = j
	t = p
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = g
u:
	bN = m.G1
	if bN != 0 {
		goto v
	}
	B = y + t
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	T = e
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	aB = A
A:
	U = s
	l = aB
	V = T
	W = B
	X = k
	Y = t
c:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	D = U
	Z = b
	aa = l
	aF = V
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
	aG = D
E:
	aH = aG
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = aN
	ab = aV
	O = aO
	b = aP
	ac = aQ
	ad = aR
	ae = aS
	af = aT
	p = aU
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = L
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 36
	m.StepsLeft = c
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = P + 16
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if ai&8192 != 0 {
		goto H
	}
	aj = ag
I:
	u = ai
	i = P
	e = aj
	v = base.B2i32(ah == 0)
	j = ah
	goto k
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = a4
	goto I
l:
	if v != 0 {
		U = u
		l = i
		V = e
		W = v
		X = j
		Y = p
		goto c
	}
	ak = 127
	al = int32(uint32(u)>>22) & ak
	w = al
	r = base.B2i32(al != ak)
	goto m
n:
	am = a6
	goto o
p:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(q == an) != 0 {
		goto J
	}
	ao = w
K:
	ba = m.G1
	if ba != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = bb
M:
	x = ao
	g = ap
	goto q
J:
	m.StepsLeft = c - 1
	a8 = Fn3568(m, i)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		E = w
		F = b
		G = i
		H = e
		I = r
		J = j
		K = p
		L = 0
		goto a
	}
	ao = a8
	goto K
L:
	ap = i
	goto M
r:
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = base.B2i32(aq == x)
	if aq == x {
		U = bd
		l = g
		V = e
		W = r
		X = j
		Y = p
		goto c
	}
	ar = g + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if be&32 != 0 {
		goto N
	}
	as = ar
O:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = -1
	y = as
	k = e + j
	t = bg
	goto s
N:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bf
	goto O
t:
	at = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	z = g
	av = at
Q:
	bp = m.G1
	if bp != 0 {
		goto R
	}
	Q = 0
S:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto T
	}
	aw = at
U:
	if base.B2i32(bq == 0)|base.B2i32(aw == 0) != 0 {
		goto V
	}
	R = z
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	bM = m.G1
	if bM == aA {
		E = s
		F = b
		G = g
		H = e
		I = y
		J = k
		K = t
		L = aA
		goto a
	}
	A = az
	goto u
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	az = 0
	goto d
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	bo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = bn
	av = bo
	goto Q
R:
	Q = av
	goto S
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aw = bx
	goto U
V:
	m.StepsLeft = c - 1
	by = Fn3568(m, z)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Y
	}
	R = by
	goto W
X:
	if R < 0 {
		S = Q
		goto e
	}
	ax = R & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	if bB <= ax {
		S = 0
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[7])))
	S = bC
e:
	az = S
	goto d
v:
	B = y
	goto w
x:
	m.StepsLeft = c - 1
	bP = Fn7109(m, A, e, k, B)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		E = s
		F = b
		G = A
		H = e
		I = B
		J = k
		K = t
		L = 2
		goto a
	}
	T = bP
	goto y
z:
	if T != k {
		aH = s
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = bS
	goto A
B:
	n = l + 16
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = bU & 8192
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bV == 1 {
		goto Z
	}
	if aC == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = aE
	C = aE + bX
b:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = C
	Z = o + bZ
	aa = bY + o
	aF = o
	goto C
Z:
	if aC == 0 {
		o = n
		C = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	o = aD
	C = aD
	goto b
aa:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n
	C = n + bW
	goto b
D:
	m.StepsLeft = c - 1
	b1 = Fn7135(m, N, D, aa, Z, O)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		E = D
		F = Z
		G = aa
		H = aF
		I = W
		J = X
		K = Y
		L = 3
		goto a
	}
	aG = b1
	goto E
G:
	m.StepsLeft = c
	return aH
}
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, n, z, o, p, A, B, C, c, q, D, i, E, r, F, G int32
	var H, s, I, J, b, j, K, d, t, L, N, O, P, g, Q, R int32
	var S, T, U, u, V, k, v, W, X, Y, Z, aa, h, e, l, ab int32
	var ac, w, x, ad, ae, f, af, ag, ah, ai int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 3 {
		b = l3
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if n == 0 {
		b = l3
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(z)
	o = n & 127
	p = o << 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A != 2 {
		goto f
	}
	c = l3
g:
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	i = p + 17319680 - 65
	if l2 != q {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 142 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 222 {
		goto h
	}
	if r != 223 {
		goto a
	}
	if 4 < uint32((o-74)&255) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = 2
	I = H + s
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(I)
	return c + s - l3
b:
	j = 1
	switch l2 - j {
	case 0:
		h = l1
		e = 0
		l = j
		goto c
	case 1:
		goto i
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa != 142 {
		goto d
	}
	h = l1 + 1
	e = 3
	l = j
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab != e {
		goto j
	}
	f = b
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = af & 127
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ag)
	if l != 0 {
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ai = ah & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ai)
	return f + 2 - l3
f:
	B = 66
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(B)
	C = 9243
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(C)
	c = l3 + 3
	goto g
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(J)
	b = c + 2
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	G = F + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(G)
	return c + 2 - l3
d:
	h = l1
	e = 2
	l = 0
	goto c
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 142 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((d+49)&255) < 17 {
		goto e
	}
	if uint32((d+95)&255) < 21 {
		goto e
	}
	if 4 < uint32((d+59)&255) {
		goto m
	}
e:
	t = d << 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L != 2 {
		goto n
	}
	g = b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t+17319680-321))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(R)
	return g + 2 - l3
m:
	if 224 <= uint32(d) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(d)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Z = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	return b - l3
n:
	N = 66
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(N)
	O = 9243
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(O)
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	g = b + 3
	goto o
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 3 {
		goto q
	}
	k = b
	v = d
r:
	W = v & 127
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(X)
	return k + 1 - l3
q:
	T = 73
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(T)
	U = 10267
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(U)
	u = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = b + u
	v = V
	goto r
j:
	ac = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	w = 3
	x = e << (uint(w) % 32)
	ad = int32(base.Ui32(int32(1229062210)) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	ae = int32(base.Ui32(int32(673447976)) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	f = b + w
	goto k
l:
	return f + 1 - l3
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aQ, aR, aS, aT, aU, p, aV, aW, aX, aY, aZ, a0, h, N, O int32
	var an, q, ao, a1, a2, a3, a4, a5, a6, a7, f, a8, ap, aq, Z, A int32
	var a9, ar, P, ba, bb, bc, bd, be, aa, bf, bg, bh, d, B, as, bi int32
	var bj, bk, bl, bm, bn, bo, C, bp, r, bq, br, at, au, av, s, t int32
	var bs, ab, aw, bt, ax, bu, bv, bw, ay, bx, D, az, E, F, by, aA int32
	var bz, bA, aB, ac, ad, bB, bC, Q, bD, bE, bF, aC, aD, aE, bG, bH int32
	var ae, bI, bJ, bK, R, S, T, U, bL, bM, bN, bO, bP, bQ, af, bR int32
	var bS, bT, aF, bU, c, bV, bW, u, aG, bX, aH, bY, bZ, aI, b0, ag int32
	var b1, G, b2, v, w, i, b3, ah, H, g, e, b4, aJ, b5, b6, b7 int32
	var ai, b8, aK, b9, V, ca, cb, cc, cd, aL, x, ce, aM, cf, cg, ch int32
	var aN, W, aj, ak, ci, I, X, Y, cj, ck, cl, y, J, K, cm, cn int32
	var co, al, aO, aP, cp, cq, am, cr, cs, ct, j, k, l, n, o, cu int32
	var cv, cw, cx, cy, cz, z, cA, cB, cC int32
	L = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	h = l0
	N = l1
	O = l2
	an = L
	q = L
	ao = L
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	f = L
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	Z = an
	A = ao
n:
	a9 = m.G1
	ar = 0
	if base.B2i32(a9 == ar)|base.B2i32(f == ar) != 0 {
		goto o
	}
	c = O
p:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto q
	}
	u = base.B2i32(h < 0)
r:
	if u != 0 {
		goto s
	}
	aG = 1
t:
	if aG == 0 {
		I = h
		X = u
		Y = q
		goto e
	}
	bX = m.G1
	if h != 0 {
		goto u
	}
	aH = 1
v:
	if aH != 0 {
		goto w
	}
	G = h
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	H = G
	g = u
	e = q
z:
	b4 = m.G1
	if H != 0 {
		goto A
	}
	aJ = 1
B:
	if aJ != 0 {
		goto C
	}
	aK = H
D:
	b9 = m.G1
	if b9 != 0 {
		goto E
	}
	V = base.B2i32(e&1 == 0)
F:
	ca = m.G1
	if V|ca != 0 {
		goto G
	}
	x = e >> 1
H:
	ce = m.G1
	aM = 0
	if base.B2i32(ce == aM)&base.B2i32(x < aM) != 0 {
		al = x
		aO = g
		aP = e
		goto I
	}
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	aN = x
K:
	W = aN
	aj = g
	ak = e
f:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	I = W
	X = aj
	Y = ak
e:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	y = I
	J = X
	K = Y
c:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	al = y
	aO = J
	aP = K
I:
	cp = m.G1
	if cp == 0 {
		goto S
	}
	am = al
T:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aV
	N = a0
	O = aW
	an = aX
	q = aY
	ao = aZ
	goto j
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = A
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto l
m:
	ap = m.G0
	aq = ap - 16
	m.G0 = aq
	Z = ap
	A = aq
	goto n
o:
	P = 0
	ba = m.G1
	if ba == 2 {
		goto X
	}
	d = O
	B = P
	as = P
Y:
	bi = m.G1
	if bi == 2 {
		goto Z
	}
	C = P
aa:
	bp = m.G1
	if bp != 0 {
		goto ab
	}
	r = base.B2i32(d == 0)
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	av = P
	s = B
	t = r
ae:
	bs = m.G1
	if bs == 0 {
		goto af
	}
ag:
	bt = m.G1
	ax = 0
	if base.B2i32(bt == ax)|base.B2i32(C == ax) != 0 {
		goto ah
	}
ai:
	bv = m.G1
	if bv == 0 {
		goto aj
	}
ak:
	bw = m.G1
	if bw == 0 {
		goto al
	}
	E = s
	F = t
d:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(C == 1) != 0 {
		goto am
	}
an:
	bA = m.G1
	if bA == 0 {
		goto ao
	}
	aB = d
	ac = E
	ad = F
ap:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
	Q = aB
ar:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(C == 2) != 0 {
		goto as
	}
at:
	bF = m.G1
	if bF == 0 {
		goto au
	}
	aC = Q
	aD = ac
	aE = ad
av:
	bG = m.G1
	if bG == 0 {
		goto aw
	}
	ae = aC
ax:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(C == 3) != 0 {
		goto ay
	}
az:
	bK = m.G1
	if bK == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G1
	if bU == 1 {
		j = h
		k = O
		l = Z
		n = q
		o = 0
		goto a
	}
	c = aF
	goto p
X:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d = bf
	B = bh
	as = bg
	goto Y
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = U
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = R
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = S
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	aF = 0
	goto g
Z:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	C = bo
	goto aa
ab:
	r = as
	goto ac
ad:
	if r != 0 {
		E = B
		F = r
		goto d
	}
	if d&3 != 0 {
		E = B
		F = r
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br&31 != 12 {
		E = B
		F = r
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = at & -2
	av = au
	s = at
	t = au
	goto ae
af:
	ab = av
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17924592 {
		goto ak
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aw != 0 {
		ab = aw
		goto aB
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4019(m, t, 17924592)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		R = d
		S = s
		T = t
		U = 0
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ay = d + 20
	if s&1 == 0 {
		goto aC
	}
	D = ay
aD:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if az&1 == 0 {
		aB = D
		ac = s
		ad = t
		goto ap
	}
	if az&64 != 0 {
		aC = D
		aD = s
		aE = t
		goto av
	}
	aF = D
	goto g
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	D = bx
	goto aD
am:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16879315)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bz = m.G1
	if bz == aA {
		R = d
		S = E
		T = F
		U = aA
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = bC
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		R = Q
		S = ac
		T = ad
		U = 2
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = bH
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		R = ae
		S = aD
		T = aE
		U = 3
		goto b
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	u = Z
	goto r
s:
	aG = bV
	goto t
u:
	aH = bX
	goto v
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 1) != 0 {
		goto aE
	}
	ag = h
aF:
	b1 = m.G1
	if b1 == 0 {
		W = ag
		aj = u
		ak = q
		goto f
	}
	G = ag
	goto x
aE:
	m.StepsLeft = b - 1
	bZ = Fn1375(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b0 = m.G1
	if b0 == aI {
		j = h
		k = c
		l = u
		n = q
		o = aI
		goto a
	}
	ag = bZ
	goto aF
y:
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	w = 2
	if G == 1 {
		ah = w
		goto h
	}
	if G != 2 {
		I = G
		X = w
		Y = v
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if i == 2 {
		ah = w
		goto h
	}
	if i == 0 {
		y = i
		J = w
		K = v
		goto c
	}
	if i&3 != 0 {
		y = i
		J = w
		K = v
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b3&31 != 5 {
		y = i
		J = w
		K = v
		goto c
	}
	ah = i
h:
	H = base.B2i32(v != 2)
	g = ah
	e = v
	goto z
A:
	aJ = b4
	goto B
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 2) != 0 {
		goto aG
	}
	ai = H
aH:
	b8 = m.G1
	if b8 == 0 {
		W = ai
		aj = g
		ak = e
		goto f
	}
	aK = ai
	goto D
aG:
	m.StepsLeft = b - 1
	b6 = Fn1375(m, c, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = H
		k = c
		l = g
		n = e
		o = 2
		goto a
	}
	ai = b6
	goto aH
E:
	V = aK
	goto F
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 3) != 0 {
		goto aI
	}
	aL = V
aJ:
	x = aL
	goto H
aI:
	m.StepsLeft = b - 1
	cc = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = V
		k = c
		l = g
		n = e
		o = 3
		goto a
	}
	aL = cc
	goto aJ
J:
	m.StepsLeft = b - 1
	cg = Fn1379(m, c, x, g)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = x
		k = c
		l = g
		n = e
		o = 4
		goto a
	}
	aN = cg
	goto K
L:
	m.G0 = A + 16
	m.StepsLeft = b
	return W
M:
	m.StepsLeft = b - 1
	Fn8601(m, I, 0, 2)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = I
		k = c
		l = X
		n = Y
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn3996(m, y, 5)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		j = y
		k = c
		l = J
		n = K
		o = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	am = cq
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16845749, A)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = am
		k = c
		l = aO
		n = aP
		o = 7
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1404(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, am, an, ao, ap, aq, l, ar, as, at, au, b, L, N, O, av int32
	var aw, ax, ay, az, aA, aB, e, aC, aD, P, aE, C, aF, Q, aG, s int32
	var t, d, aH, aI, R, u, aJ, aK, aL, aM, aN, D, aO, aP, aQ, v int32
	var S, T, aR, aS, aT, aU, aV, aW, aX, U, aY, aZ, w, E, x, a0 int32
	var V, W, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, X, G, Y, y, H, bj, Z, bk, bl, aa, g int32
	var z, bm, ab, bn, bo, ac, bp, n, o, bq, br, bs, ad, bt, ae, af int32
	var bu, ag, p, I, bv, ah, bw, bx, ai, by, A, B, bz, bA, bB, aj int32
	var bC, bD, bE, h, i, j, bF, bG, bH, bI, bJ, bK, q, bL, bM, bN int32
	var bO, J, bP, bQ, ak, al, K, f, k int64
	_ = a1
	r = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	b = l0
	L = r
	N = r
	O = r
	J = 0
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	e = r
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	s = L
	t = N
	d = O
i:
	aH = m.G1
	if aH|t == 0 {
		goto j
	}
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(e == R) != 0 {
		goto k
	}
	K = J
l:
	be = m.G1
	if be == 0 {
		goto m
	}
n:
	f = K
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	y = s
	H = t
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	g = y
	z = H
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	n = g
	o = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	ae = n
	af = o
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	p = ae
	I = af
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	A = p
	B = I
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
b:
	bD = m.G1
	if bD == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int64)(unsafe.Add(a, uint32(l)+16))
	b = ar
	L = as
	N = at
	O = au
	J = bO
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = c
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
	P = aD - 16
	m.G0 = P
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 2 {
		goto L
	}
	C = 0
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 2 {
		goto N
	}
	Q = C | 16
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = Q
	t = base.B2i32(aG&4 == 0)
	d = P
	goto i
L:
	C = 8
	goto M
N:
	Q = C
	goto O
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	f = bP
	goto o
k:
	u = 0
	aJ = m.G1
	if aJ == 2 {
		goto P
	}
	v = u
	S = u
	T = u
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	U = u
S:
	aY = m.G1
	if aY == 0 {
		goto T
	}
	E = S
	x = T
U:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(U == V) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bd = m.G1
	if bd == 1 {
		h = s
		i = t
		k = J
		j = 0
		goto a
	}
	K = al
	goto l
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	v = aO
	S = aQ
	T = aP
	goto Q
Y:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	al = 0
	goto c
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto S
T:
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	E = w + 8
	x = w
	goto U
V:
	W = 0
	m.StepsLeft = c - 1
	a1 = Fn9710(m, W, 1000000000, E)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Y
	}
	goto W
X:
	bQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ak = base.I64_div_u_s(bQ, int64(1000000000))
	if v != 0 {
		goto Z
	}
aa:
	m.G0 = x + 16
	al = ak
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(v))) = ak
	goto aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	goto n
p:
	*(*uint32)(unsafe.Add(a, uint32(d)+10)) = uint32(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(s)
	bg = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bg)
	bh = 35615
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bi)
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 9 {
		goto ab
	}
	G = 0
ac:
	if X == 1 {
		goto ad
	}
	Y = G
ae:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(Y)
	y = d + 6
	H = G
	goto q
ab:
	G = 2
	goto ac
ad:
	Y = 4
	goto ae
r:
	m.StepsLeft = c - 1
	Fn1363(m, b, y, 10)
	a = m.M
	c = m.StepsLeft
	Z = 1
	bk = m.G1
	if bk == Z {
		h = y
		i = H
		k = f
		j = Z
		goto a
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = aa
	z = base.B2i32(aa == 2)
	goto u
v:
	if z != 0 {
		ae = g
		af = z
		goto B
	}
	ab = g + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bn&32 != 0 {
		goto af
	}
	ac = ab
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = bp
	o = ac
	goto w
af:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo
	goto ag
x:
	m.StepsLeft = c - 1
	Fn1363(m, b, o, n)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = n
		i = o
		k = f
		j = 2
		goto a
	}
	goto y
z:
	ad = 1
	m.StepsLeft = c - 1
	Fn1363(m, b, 17924656, ad)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == ad {
		h = n
		i = o
		k = f
		j = 3
		goto a
	}
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = ag
	I = base.B2i32(ag == 2)
	goto D
E:
	if I != 0 {
		goto b
	}
	ah = p + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bw&32 != 0 {
		goto ah
	}
	ai = ah
ai:
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = by
	B = ai
	goto F
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bx
	goto ai
G:
	m.StepsLeft = c - 1
	Fn1363(m, b, B, A)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = A
		i = B
		k = f
		j = 4
		goto a
	}
	goto H
I:
	aj = 1
	m.StepsLeft = c - 1
	Fn1363(m, b, 17924656, aj)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == aj {
		h = A
		i = B
		k = f
		j = 5
		goto a
	}
	goto b
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE | 256
	m.G0 = d + 16
	goto K
}
func Fn1453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a9, ba, bb, bc, bd, C, be, bf, bg, bh, f, D, ar, as, bi int32
	var bj, bk, bl, bm, bn, bo, g, bp, bq, at, e, h, br, bs, s, bt int32
	var au, bu, av, bv, bw, E, bx, X, by, bz, bA, bB, bC, Y, bD, bE int32
	var bF, d, aw, ax, bG, bH, bI, bJ, bK, bL, bM, ay, bN, bO, az, Z int32
	var F, bP, bQ, bR, aA, bS, bT, G, aa, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, ab, b3, b4, b5, aB, b6, b7, ac, b8, p, b9, ca, cb, cc int32
	var cd, t, ce, cf, cg, ch, ci, H, aC, aD, aE, aF, cj, ck, cl, cm int32
	var cn, co, cp, I, cq, cr, aG, aH, aI, ad, cs, ct, u, v, w, J int32
	var cu, aJ, K, cv, aK, cw, cx, x, cy, aL, q, aM, cz, aN, L, cA int32
	var cB, aO, cC, r, cD, ae, cE, aP, cF, cG, af, cH, cI, aQ, cJ, ag int32
	var ah, ai, aj, cK, cL, cM, cN, cO, cP, y, cQ, cR, cS, aR, cT, ak int32
	var cU, N, cV, cW, cX, aS, o, aT, cY, cZ, O, c0, al, c1, aU, P int32
	var Q, c2, c3, c4, aV, c5, i, aW, c6, z, c7, c8, c9, da, R, db int32
	var aX, dc, dd, de, aY, df, A, dg, S, dh, aZ, di, dj, dk, dl, dm int32
	var a0, dn, do, c, a1, dp, dq, dr, ds, dt, du, dv, a2, dw, dx, a3 int32
	var am, dy, a4, dz, dA, T, an, ao, a5, dB, dC, dD, dE, dF, dG, dH int32
	var dI, a6, dJ, dK, dL, ap, dM, a7, dN, aq, U, dO, dP, dQ, B, dR int32
	var j, k, l, n, dS, dT, dU, dV, dW, dX, V, dY, dZ, d0 int32
	var a8 int64
	_ = dP
	W = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	f = l0
	D = l1
	ar = W
	as = W
h:
	bi = m.G1
	if bi == 2 {
		goto i
	}
	g = W
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	e = ar
	h = as
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	s = D
n:
	bt = m.G1
	if s != 0 {
		goto o
	}
	au = 1
p:
	if au != 0 {
		goto q
	}
	ac = s
r:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	ak = ac
t:
	cU = m.G1
	if cU == 0 {
		o = ak
		aT = h
		goto u
	}
	N = ak
v:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	aS = h
x:
	o = N
	aT = aS
u:
	cY = m.G1
	if cY == 0 {
		goto y
	}
	O = aT
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	P = f
	Q = O
B:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	aV = P
D:
	c5 = m.G1
	if c5 == 0 {
		B = o
		goto b
	}
	i = aV
	aW = Q
E:
	c6 = m.G1
	if c6 != 0 {
		goto F
	}
	z = base.B2i32(o != 2)
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	R = o
I:
	db = m.G1
	if R != 0 {
		goto J
	}
	aX = 1
K:
	if aX != 0 {
		goto L
	}
	A = i
M:
	dg = m.G1
	if dg == 0 {
		goto N
	}
	S = R
O:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	a7 = A
Q:
	dN = m.G1
	if dN == 0 {
		B = S
		goto b
	}
	aq = a7
	U = S
R:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	B = U
b:
	dR = m.G1
	if dR == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = be
	D = bh
	ar = bf
	as = bg
	goto h
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = n
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = l
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	m.StepsLeft = b
	return 0
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	g = bo
	goto j
k:
	bq = m.G0
	at = bq - 48
	m.G0 = at
	e = at
	h = base.B2i32(D != 2)
	goto l
m:
	if h != 0 {
		N = D
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+52))
	s = base.B2i32(bs != 2)
	goto n
o:
	au = bt
	goto p
q:
	bu = m.G1
	av = 0
	if base.B2i32(bu == av)|base.B2i32(g == av) != 0 {
		goto V
	}
	E = s
W:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 1) != 0 {
		goto X
	}
Y:
	b7 = m.G1
	if b7 == 0 {
		B = E
		goto b
	}
	ac = E
	goto r
V:
	m.StepsLeft = b - 1
	bv = Fn1429(m, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = f
		k = s
		l = h
		n = 0
		goto a
	}
	E = bv
	goto W
X:
	X = 0
	by = m.G1
	if by == 2 {
		goto Z
	}
	d = f
	aw = X
	ax = X
aa:
	bG = m.G1
	if bG == 2 {
		goto ab
	}
	ay = X
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	az = aw
	Z = ax
ae:
	F = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if bP == 0 {
		goto ag
	}
ah:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(ay == aA) != 0 {
		goto ai
	}
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
al:
	bW = m.G1
	if bW == 0 {
		goto am
	}
e:
	aB = 1
	b6 = m.G1
	if b6 == aB {
		j = f
		k = E
		l = h
		n = aB
		goto a
	}
	goto Y
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	d = bD
	aw = bE
	ax = bF
	goto aa
an:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	goto e
ab:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ay = bM
	goto ac
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = bO
	Z = d + 8
	goto ae
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bQ == F+8 {
		goto ao
	}
ap:
	goto ah
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn1416(m, F)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto an
	}
	goto aj
ak:
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G == Z {
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	F = aa
	goto af
am:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a8
	goto e
s:
	p = 0
	b9 = m.G1
	if b9 == 2 {
		goto aq
	}
	H = p
	aC = p
	aD = p
	aE = p
	aF = p
ar:
	cj = m.G1
	if cj == 2 {
		goto as
	}
	I = p
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	u = aC
	v = aD
	w = aE
	J = aF
av:
	cu = m.G1
	if cu == 0 {
		goto aw
	}
	K = H
ax:
	cv = m.G1
	aK = 0
	if base.B2i32(cv == aK)|base.B2i32(I == aK) != 0 {
		goto ay
	}
	x = u
az:
	cy = m.G1
	if cy == 0 {
		goto aA
	}
	q = K
	aM = x
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	L = aM
aD:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(I == 1) != 0 {
		goto aE
	}
	r = L
aF:
	cD = m.G1
	if cD == 0 {
		goto aG
	}
	ae = v
aH:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(I == 2) != 0 {
		goto aI
	}
	af = q
aJ:
	cH = m.G1
	if cH == 0 {
		goto aK
	}
aL:
	aQ = r
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cT = m.G1
	if cT == 1 {
		j = f
		k = ac
		l = h
		n = 2
		goto a
	}
	ak = aR
	goto t
aq:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = ce
	aC = ci
	aD = cf
	aE = cg
	aF = ch
	goto ar
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aj
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = J
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	aR = 0
	goto f
as:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	I = cp
	goto at
au:
	cr = m.G0
	aG = cr - 16
	m.G0 = aG
	aH = H + 17
	aI = 24
	if uint32(aI) < uint32(aH) {
		goto aO
	}
	ad = aI
aP:
	m.StepsLeft = b - 1
	cs = Fn4579(m, ad)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.B2i32(cs == 0)
	v = ad
	w = aG
	J = ct
	goto av
aO:
	ad = aH
	goto aP
aw:
	if u != 0 {
		q = H
		aM = u
		goto aB
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aJ
	K = aJ
	goto ax
ay:
	m.StepsLeft = b - 1
	cw = Fn4462(m, K, J, 5, v)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ag = K
		ah = u
		ai = v
		aj = 0
		goto c
	}
	x = cw
	goto az
aA:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(x+16))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(x+12))) = aL
	aQ = x
	goto aM
aC:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aN
	L = aN
	goto aD
aE:
	m.StepsLeft = b - 1
	cB = Fn4462(m, L, J, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cC = m.G1
	if cC == aO {
		ag = q
		ah = L
		ai = v
		aj = aO
		goto c
	}
	r = cB
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = q
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 0
	ae = r + 16
	goto aH
aI:
	aP = 1
	m.StepsLeft = b - 1
	cF = Fn4617(m, q, aP)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aP {
		ag = q
		ah = r
		ai = ae
		aj = 2
		goto c
	}
	af = cF
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cI)
	goto aL
aN:
	m.G0 = w + 16
	aR = aQ
	goto f
w:
	m.StepsLeft = b - 1
	cW = Fn7528(m, N, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = f
		k = N
		l = h
		n = 3
		goto a
	}
	aS = cW
	goto x
y:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	O = base.B2i32(cZ == 2)
	goto z
A:
	if O != 0 {
		i = f
		aW = O
		goto E
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	c1 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e + 44
	aU = e + 16
	P = aU
	Q = aU
	goto B
C:
	m.StepsLeft = b - 1
	c3 = Fn4146(m, 977, P, 978, Q, e)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = P
		k = o
		l = Q
		n = 4
		goto a
	}
	aV = c3
	goto D
F:
	z = aW
	goto G
H:
	if z != 0 {
		aq = i
		U = o
		goto R
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	R = base.B2i32(c9-da == -1)
	goto I
J:
	aX = db
	goto K
L:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 5) != 0 {
		goto aQ
	}
	aY = i
aR:
	df = m.G1
	if df == 0 {
		goto aS
	}
	A = aY
	goto M
aQ:
	m.StepsLeft = b - 1
	dd = Fn1422(m, i, 0, -1)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = i
		k = R
		l = z
		n = 5
		goto a
	}
	aY = dd
	goto aR
aS:
	B = 2
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	S = 2
	goto O
P:
	aZ = 0
	di = m.G1
	if di == 2 {
		goto aT
	}
	c = A
	a1 = aZ
aU:
	dp = m.G1
	if dp == 2 {
		goto aV
	}
	a2 = aZ
aW:
	dw = m.G1
	if dw == 0 {
		goto aX
	}
	am = a1
aY:
	dy = m.G1
	a4 = 0
	if base.B2i32(dy == a4)|base.B2i32(a2 == a4) != 0 {
		goto aZ
	}
a0:
	dA = m.G1
	if dA == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dM = m.G1
	if dM == 1 {
		j = A
		k = S
		l = z
		n = 6
		goto a
	}
	a7 = ap
	goto Q
aT:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(a0)))
	do = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	c = dn
	a1 = do
	goto aU
a2:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = am
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	ap = 0
	goto d
aV:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a2 = dv
	goto aW
aX:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dx == a3+8 {
		goto a3
	}
a4:
	am = a3
	goto aY
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto a4
aZ:
	m.StepsLeft = b - 1
	Fn1416(m, am)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a2
	}
	goto a0
a1:
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = base.B2i32(T != c+8)
	if an != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
		dB = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(T)+12)) = dB
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a5
		dC = *(*int32)(unsafe.Add(a, uint32(a5)))
		*(*int32)(unsafe.Add(a, uint32(c))) = dC
		ap = an
		goto d
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	ap = an
	goto d
S:
	m.StepsLeft = b - 1
	dP = Fn1421(m, aq, U, -1)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = aq
		k = U
		l = z
		n = 7
		goto a
	}
	goto T
U:
	m.G0 = e + 48
	m.StepsLeft = b
	return B
}
func Fn1467(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aa, ab, ac, ad, ae, g, af, ag, ah, ai, b, d, z, v, aj int32
	var ak, al, am, an, ao, ap, e, aq, h, ar, A, as, i, j, at, B int32
	var au, C, D, w, av, aw, ax, E, k, ay, az, F, f, aA, l, aB int32
	var aC, G, aD, H, n, I, J, aE, x, aF, aG, aH, K, o, aI, L int32
	var aJ, aK, aL, N, aM, O, P, Q, aN, aO, aP, p, aQ, R, aR, S int32
	var aS, aT, T, aU, aV, U, aW, aX, y, aY, aZ, a0, a1, V, W, a2 int32
	var X, a3, a4, Y, a5, a6, Z, a7, q, r, s, a8, a9, ba, bb, bc int32
	var bd, t, be, bf, bg int32
	u = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	b = l0
	d = l1
	z = u
	v = u
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	e = u
e:
	aq = m.G1
	if aq != 0 {
		goto f
	}
	h = base.B2i32(31 < uint32(d))
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	i = h
	j = v
i:
	at = m.G1
	B = 0
	if j&base.B2i32(at == B) == B {
		goto j
	}
	k = i
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	F = k
	f = j
m:
	aA = m.G1
	if aA != 0 {
		goto n
	}
	l = base.B2i32(255 < uint32(d))
o:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto p
	}
	if l != 0 {
		N = l
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if G != 0 {
		Q = G
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = H
	I = base.B2i32(1 < uint32(aD-H))
s:
	if I != 0 {
		goto t
	}
	J = 1
u:
	if J != 0 {
		goto v
	}
	o = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	N = o
q:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	P = N
z:
	Q = P
r:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = Q
B:
	aQ = m.G1
	if p != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	y = p
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = base.B2i32(4 < uint32(a0-a1))
J:
	if V != 0 {
		goto K
	}
	W = 1
L:
	if W != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = af
	d = ag
	z = ah
	v = ai
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = c
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto e
f:
	h = z
	goto g
h:
	if h != 0 {
		F = h
		f = v
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = A
	j = base.B2i32(A != as)
	goto i
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(e == C) != 0 {
		goto Q
	}
R:
	aw = m.G1
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = ax
T:
	k = E
	goto k
Q:
	D = 0
	w = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, D, w, w)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == w {
		q = i
		r = j
		s = D
		goto a
	}
	goto R
S:
	E = i
	goto T
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	az = d | 160
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	m.StepsLeft = c
	return
n:
	l = F
	goto o
p:
	n = l
	I = f
	goto s
t:
	J = aB
	goto u
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	aG = m.G1
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = aH
X:
	o = K
	goto w
U:
	x = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, 2, x)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == x {
		q = n
		r = f
		s = x
		goto a
	}
	goto V
W:
	K = n
	goto X
x:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + L
	aJ = 217
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL + L
	m.StepsLeft = c
	return
y:
	O = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		y = O
		goto H
	}
	P = O
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.B2i32(2 < uint32(aO-aP))
	goto B
C:
	R = aQ
	goto D
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
Z:
	goto F
Y:
	S = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, 3, S)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == S {
		q = p
		r = f
		s = 2
		goto a
	}
	goto Z
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 1
	aU = 218
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = 8
	aW = (d<<(uint(U)%32) | int32(uint32(d)>>(uint(U)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 2
	m.StepsLeft = c
	return
I:
	V = y
	goto J
K:
	W = aY
	goto L
M:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	goto N
aa:
	X = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, 5, X)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == X {
		q = y
		r = f
		s = 3
		goto a
	}
	goto ab
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 1
	a5 = 219
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 16711935
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_rotr(d, int32(24))&Z | base.I32_rotr(d&Z, int32(8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 4
	goto P
}
func Fn1484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aQ, aR, aS, aT, aU, k, aV, aW, aX, aY, aZ, d, f, s, ae int32
	var t, a0, a1, a2, a3, a4, a5, a6, l, a7, n, a8, a9, af, ag, S int32
	var L, i, ba, N, T, U, bb, ah, bc, bd, ai, be, aj, ak, O, al int32
	var am, an, e, u, bf, ao, bg, bh, bi, bj, bk, V, bl, bm, c, ap int32
	var bn, bo, bp, bq, br, bs, bt, o, bu, W, bv, bw, aq, ar, X, bx int32
	var as, by, bz, at, bA, bB, p, bC, bD, au, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, av, bN, bO, aw, bP, v, w, bQ, bR, bS, bT, bU, bV int32
	var Y, bW, bX, bY, ax, bZ, b0, b1, b2, ay, P, az, aA, b3, aB, b4 int32
	var b5, b6, aC, Q, b7, b8, b9, ca, x, y, z, A, cb, cc, cd, aD int32
	var aE, aF, aG, ce, cf, Z, cg, ch, ci, B, C, D, E, F, G, cj int32
	var ck, cl, cm, cn, co, q, cp, cq, cr int32
	var cs, g, ct, j, cu, cv, aa, ab, cw, ac, ad, aH, cx, H, r, R float64
	var I, aI, J float64
	var h, aJ, aK, aL, aM, aN, aO, aP int64
	K = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	f = l1
	s = K
	ae = K
	t = K
	g = float64(0)
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	l = K
h:
	a7 = m.G1
	if a7 != 0 {
		goto i
	}
	n = base.B2i32(d == 0)
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	S = s
	L = n
	i = t
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	U = S
n:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(l == ah) != 0 {
		goto o
	}
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	ai = U
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	e = ai
	u = L
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	R = g
v:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = ay
	az = base.B2i32(8 < uint32(b2-ay))
x:
	if az != 0 {
		goto y
	}
	aA = 1
z:
	if aA != 0 {
		goto A
	}
	Q = P
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	x = Q
	y = e
	z = u
	A = i
	I = R
d:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	aD = x
	aE = y
	aF = z
	aG = A
	aI = I
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	Z = d
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cs = *(*float64)(unsafe.Add(a, uint32(k)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aV
	f = aZ
	s = aW
	ae = aX
	t = aY
	g = cs
	goto f
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = G
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = F
	*(*float64)(unsafe.Add(a, uint32(q)+20)) = J
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 28
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto h
i:
	n = ae
	goto j
k:
	if n != 0 {
		x = f
		y = s
		z = n
		A = t
		I = g
		goto d
	}
	if d&3 != 0 {
		x = f
		y = s
		z = n
		A = t
		I = g
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9&31 != 12 {
		x = f
		y = s
		z = n
		A = t
		I = g
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = af & -2
	S = ag
	L = ag
	i = af
	goto l
m:
	N = S
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17924852 {
		ai = N
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if T != 0 {
		N = T
		goto M
	}
	U = T
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, L, 17924852)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = d
		C = f
		D = U
		E = L
		F = i
		J = g
		G = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = d + 20
	ak = i & 1
	if ak == 0 {
		goto N
	}
	am = aj
	an = ak
O:
	e = am
	u = an
	goto t
N:
	O = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(O == 0)
	if O == 0 {
		aD = f
		aE = O
		aF = al
		aG = i
		aI = g
		goto G
	}
	am = O
	an = al
	goto O
u:
	ao = 0
	bg = m.G1
	if bg == 2 {
		goto P
	}
	c = f
	ap = ao
	j = float64(0)
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	o = ao
S:
	bu = m.G1
	if bu != 0 {
		goto T
	}
	W = base.B2i32(c == 0)
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	X = W
W:
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(o == as) != 0 {
		goto X
	}
Y:
	bz = m.G1
	if bz == 0 {
		goto Z
	}
	at = X
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	p = at
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(o == 1) != 0 {
		goto af
	}
	aa = j
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	ab = aa
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto aj
	}
	ac = ab
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	ad = ac
am:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 3) != 0 {
		goto an
	}
ao:
	bL = m.G1
	if bL == 0 {
		goto ap
	}
	aH = ad
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 4) != 0 {
		goto ar
	}
	aw = c
as:
	bP = m.G1
	if bP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = 1
	bZ = m.G1
	if bZ == ax {
		B = d
		C = f
		D = e
		E = u
		F = i
		J = g
		G = ax
		goto b
	}
	R = r
	goto v
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	bm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ct = *(*float64)(unsafe.Add(a, uint32(V)+8))
	c = bl
	ap = bm
	j = ct
	goto Q
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = w
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(Y)+8)) = H
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	r = float64(0)
	goto a
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	o = bt
	goto S
T:
	W = ap
	goto U
V:
	if W == 0 {
		goto au
	}
av:
	aq = 0
	ar = base.B2i32(c&1 == aq)
	if ar == aq {
		goto aw
	}
	X = ar
	goto W
au:
	bw = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		at = bw
		goto aa
	}
	goto av
aw:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
X:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		v = X
		H = j
		w = 0
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bB&31 - 4
	goto ac
ad:
	switch p {
	case 0:
		goto ax
	case 1:
		ad = j
		goto am
	default:
		aH = j
		goto aq
	case 6:
	case 11:
		ab = j
		goto ai
	}
	goto ae
ax:
	cu = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = cu
	goto a
af:
	m.StepsLeft = b - 1
	cv = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bE = m.G1
	if bE == au {
		v = p
		H = j
		w = au
		goto c
	}
	aa = cv
	goto ag
ah:
	r = aa
	goto a
aj:
	m.StepsLeft = b - 1
	cw = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		v = p
		H = ab
		w = 2
		goto c
	}
	ac = cw
	goto ak
al:
	r = ac
	goto a
an:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = p
		H = ad
		w = 3
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	av = 4
	m.StepsLeft = b - 1
	bN = Fn6094(m, c, av, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		v = p
		H = aH
		w = av
		goto c
	}
	aw = bN
	goto as
at:
	cx = *(*float64)(unsafe.Add(a, uint32(aw+12)))
	r = cx
	goto a
w:
	P = f
	az = u
	goto x
y:
	aA = b0
	goto z
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 2) != 0 {
		goto ay
	}
az:
	b5 = m.G1
	if b5 != 0 {
		goto aA
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = b6
aB:
	Q = aC
	goto B
ay:
	aB = 1
	m.StepsLeft = b - 1
	Fn1428(m, e, 0, 9, aB)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aB {
		B = d
		C = P
		D = e
		E = u
		F = i
		J = R
		G = 2
		goto b
	}
	goto az
aA:
	aC = P
	goto aB
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 1
	b8 = 203
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(b8)
	h = base.I64_reinterpret_f64(R)
	aJ = 56
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = 40
	aL = 65280
	aM = 24
	aN = 16711680
	aO = 8
	aP = 4278190080
	*(*int64)(unsafe.Add(a, uint32(b9))) = int64(uint64(h)>>(uint(aK)%64))&aL | int64(uint64(h)>>(uint(aJ)%64)) | (int64(uint64(h)>>(uint(aM)%64))&aN | int64(uint64(h)>>(uint(aO)%64))&aP) | (h&aP<<(uint(aO)%64) | h&aN<<(uint(aM)%64) | (h<<(uint(aJ)%64) | h&aL<<(uint(aK)%64)))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ca + 8
	m.StepsLeft = b
	return d
D:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16828834)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		B = d
		C = x
		D = y
		E = z
		F = A
		J = I
		G = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cf = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = cf
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		B = Z
		C = aD
		D = aE
		E = aF
		F = aG
		J = aI
		G = 4
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aw, ax, ay, az, aA, r, aB, aC, aD, aE, aF, aG, c, d, I int32
	var X, Y, u, aH, aI, aJ, aK, aL, aM, aN, f, aO, Z, J, s, v int32
	var g, aP, aQ, aa, ab, K, w, e, aR, D, L, N, aS, ac, aT, aU int32
	var ad, aV, ae, O, af, h, x, aW, aX, aY, ag, aZ, ah, i, a0, E int32
	var a1, P, a2, a3, a4, a5, a6, ai, a7, a8, F, aj, a9, ba, bb, bc int32
	var bd, be, bf, ak, bg, al, j, am, bh, bi, bj, an, bk, bl, Q, bm int32
	var ao, bn, bo, bp, bq, br, bs, bt, ap, bu, bv, bw, aq, bx, ar, by int32
	var bz, G, bA, bB, bC, y, z, A, B, bD, bE, bF, R, S, T, U int32
	var bG, bH, H, bI, bJ, bK, as, V, at, au, av, bL, bM, W, bN, bO int32
	var bP, k, l, n, o, p, q, bQ, bR, bS, bT, bU, bV, t, bW, bX int32
	var bY int32
	C = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	d = l1
	I = l2
	X = C
	Y = C
	u = C
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = C
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	s = I
	v = X
	g = Y
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	K = s
	w = v
	e = u
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	N = K
n:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(f == ac) != 0 {
		goto o
	}
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	ad = N
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	h = ad
	x = w
t:
	aW = m.G1
	if aW|x != 0 {
		goto u
	}
	i = d >> 1
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	E = x
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ar = E
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	G = ar
B:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	y = i
	z = h
	A = G
	B = e
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	R = y
	S = z
	T = A
	U = B
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	H = c
K:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	as = H
	V = R
	at = S
	au = T
	av = U
O:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	W = as
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 6) != 0 {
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
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aB
	d = aG
	I = aC
	X = aD
	Y = aE
	u = aF
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = q
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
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
	f = aN
	goto h
i:
	Z = m.G0
	J = Z - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	s = base.B2i32(c == 0)
	v = Z
	g = J
	goto j
k:
	if s != 0 {
		y = d
		z = s
		A = v
		B = u
		goto b
	}
	if c&3 != 0 {
		y = d
		z = s
		A = v
		B = u
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		y = d
		z = s
		A = v
		B = u
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = aa & -2
	K = ab
	w = ab
	e = aa
	goto l
m:
	D = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17924852 {
		ad = D
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if L != 0 {
		D = L
		goto U
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, w, 17924852)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		k = c
		l = d
		n = N
		o = w
		p = e
		q = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ae = c + 20
	if e&1 == 0 {
		goto V
	}
	af = ae
W:
	h = af
	x = base.B2i32(d&1 == 0)
	goto t
V:
	O = *(*int32)(unsafe.Add(a, uint32(ae)))
	if O == 0 {
		R = d
		S = O
		T = w
		U = e
		goto I
	}
	af = O
	goto W
u:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 1) != 0 {
		goto X
	}
	ah = d
Y:
	i = ah
	goto v
X:
	m.StepsLeft = b - 1
	aY = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aZ = m.G1
	if aZ == ag {
		k = c
		l = d
		n = h
		o = x
		p = e
		q = ag
		goto a
	}
	ah = aY
	goto Y
w:
	if uint32(i-128) <= 4294967039 {
		as = c
		V = i
		at = h
		au = x
		av = e
		goto O
	}
	E = g + 12
	goto x
y:
	P = 0
	a2 = m.G1
	if a2 == 2 {
		goto Z
	}
	F = E
	aj = P
aa:
	a9 = m.G1
	if a9 == 2 {
		goto ab
	}
	ak = P
ac:
	bg = m.G1
	if bg == 0 {
		goto ad
	}
	j = aj
	am = P
ae:
	bh = m.G1
	if bh == 0 {
		goto af
	}
ag:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(ak == an) != 0 {
		goto ah
	}
	Q = j
ai:
	bm = m.G1
	if bm == 0 {
		goto aj
	}
ak:
	ao = Q
al:
	bn = m.G1
	if bn == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		k = c
		l = i
		n = h
		o = E
		p = e
		q = 2
		goto a
	}
	ar = aq
	goto z
Z:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	F = a7
	aj = a8
	goto aa
an:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = j
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	aq = 0
	goto c
ab:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto ac
ad:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	j = al
	am = base.B2i32(al == 0)
	goto ae
af:
	if am != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if bi&31 == 5 {
		ao = j
		goto al
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	bk = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto an
	}
	Q = bk
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(F))) = Q
	goto ak
am:
	aq = ao
	goto c
A:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = bz
	goto B
C:
	m.StepsLeft = b - 1
	Fn1466(m, h, i, G)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = c
		l = i
		n = h
		o = G
		p = e
		q = 3
		goto a
	}
	goto D
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = c
		l = y
		n = z
		o = A
		p = B
		q = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	H = bH
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = H
		l = R
		n = S
		o = T
		p = U
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	bM = *(*int32)(unsafe.Add(a, _consts[13]))
	W = bM
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16978344, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = W
		l = V
		n = at
		o = au
		p = av
		q = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, T, d int32
	var y, ay, az, aA, aB, bC, bD, bE, bF, bG, bH, bI, g, bJ, bK, U int32
	var aC, bL, V, aD, bM, bN, bO, z, A, B, h, bP, aE, aF, bQ, bR int32
	var bS, bT, bU, W, bV, bW, bX, C, D, aG, bY, bZ, b0, b1, b2, b3 int32
	var b4, aH, b5, b6, aI, v, b7, aJ, b8, b9, X, ca, cb, cc, cd, aK int32
	var ce, cf, aL, Y, cg, ch, ci, cj, ck, cl, Z, cm, cn, co, aM, cp int32
	var i, cq, aN, cr, cs, aa, aO, aP, aQ, ct, n, cu, aR, ab, aS, cv int32
	var cw, cx, e, E, c, cy, aT, cz, cA, cB, cC, cD, ac, cE, cF, cG int32
	var F, G, aU, cH, cI, cJ, cK, cL, cM, cN, aV, cO, cP, aW, w, cQ int32
	var aX, cR, cS, ad, cT, cU, cV, cW, aY, cX, cY, aZ, ae, cZ, c0, c1 int32
	var c2, c3, c4, af, c5, c6, c7, a0, a1, c8, ag, c9, H, da, o, db int32
	var dc, dd, a2, de, a3, a4, ah, df, a5, ai, dg, dh, di, dj, dk, aj int32
	var dl, dm, dn, j, a6, a7, do, dp, dq, dr, ds, dt, du, ak, dv, dw int32
	var a8, al, I, dx, dy, J, dz, a9, dA, dB, am, dC, dD, K, dE, ba int32
	var dF, dG, an, dH, bb, bc, bd, be, dI, dJ, dK, dL, dM, dN, ao, dO int32
	var dP, dQ, dR, ap, L, dS, aq, dT, dU, N, dV, dW, dX, x, dY, O int32
	var bf, dZ, bg, ar, d0, d1, d2, d3, d4, as, d5, d6, d7, k, bh, bi int32
	var d8, d9, ea, eb, ec, ed, ee, at, ef, eg, bj, au, P, eh, ei, Q int32
	var ej, bk, ek, el, av, em, en, R, eo, bl, ep, eq, aw, er, bm, bn int32
	var bo, bp, es, et, eu, ev, ew, ex, ax, ey, ez, eA, eB, S, eC, p int32
	var q, r, s, t, eD, eE, eF, eG, eH, eI, l, eJ, eK, eL int32
	u = 0
	bq = m.G1
	if bq == 2 {
		goto o
	}
	T = l0
	d = l1
	y = l2
	ay = u
	az = u
	aA = u
	aB = u
p:
	bC = m.G1
	if bC == 2 {
		goto q
	}
	g = u
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	z = ay
	A = az
	B = aA
	h = aB
t:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(g == aE) != 0 {
		goto u
	}
	i = z
v:
	cq = m.G1
	if cq == 0 {
		goto w
	}
	e = i
	E = A
	c = B
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	ag = E
z:
	c9 = m.G1
	if c9 != 0 {
		goto A
	}
	H = base.B2i32(e == ag)
B:
	da = m.G1
	if da == 0 {
		goto C
	}
	o = H
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	a2 = e
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	ah = a2
H:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	ap = ah
	L = o
d:
	dS = m.G1
	if dS != 0 {
		goto K
	}
	aq = base.B2i32(c == 0)
L:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	N = aq
N:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	x = N
P:
	dY = m.G1
	if dY == 0 {
		goto Q
	}
	bf = d
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	S = x
c:
	eC = m.G1
	if eC == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = bv
	d = bB
	y = bw
	ay = bx
	az = bz
	aA = by
	aB = bA
	goto p
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = t
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = h
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 28
	m.StepsLeft = b
	return 0
q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	g = bI
	goto r
s:
	bK = m.G0
	U = 16
	aC = bK - U
	m.G0 = aC
	bL = m.G0
	V = bL - U
	m.G0 = V
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aD
	bM = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.G0 = V + U
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	z = bN
	A = bO
	B = 0
	h = aC
	goto t
u:
	aF = 0
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	C = z
	D = A
	aG = aF
W:
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aH = aF
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	v = aG
aa:
	b7 = m.G1
	aJ = 0
	if base.B2i32(b7 == aJ)|base.B2i32(aH == aJ) != 0 {
		goto ab
	}
	X = C
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		p = d
		q = z
		r = A
		s = B
		t = 0
		goto a
	}
	i = aM
	goto v
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	bW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	C = bV
	D = bW
	aG = bX
	goto W
ae:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aM = 0
	goto e
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aH = b4
	goto Y
Z:
	b6 = m.G0
	aI = b6 - 16
	m.G0 = aI
	v = aI
	goto aa
ab:
	m.StepsLeft = b - 1
	b8 = Fn4021(m, C, 18089328)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ae
	}
	X = b8
	goto ac
ad:
	if D == 3249 {
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X+24)))
	aK = *(*int32)(unsafe.Add(a, uint32(cd+48)))
	if aK == 0 {
		Y = 2
		goto f
	}
	m.StepsLeft = b - 1
	ce = Fn7974(m, aK, D, v+12)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ce != 0 {
		goto ag
	}
	aL = 2
ah:
	Y = aL
f:
	m.G0 = v + 16
	aM = Y
	goto e
af:
	cb = *(*int32)(unsafe.Add(a, uint32(X+24)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+52)))
	Y = cc
	goto f
ag:
	aL = cf
	goto ah
w:
	if i == 0 {
		n = B
		goto b
	}
	aN = 0
	if i&3 != 0 {
		n = aN
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if cr&31 != 12 {
		n = aN
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = cs & -2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 17925044 {
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aO != 0 {
		aa = aO
		goto ai
	}
	n = 0
b:
	cu = m.G0
	aR = 16
	ab = cu - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = ab + aR
	cx = *(*int32)(unsafe.Add(a, _consts[15]))
	e = cw
	E = cx
	c = n
	goto x
aj:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aQ == aP {
		n = aP
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)))
	n = ct
	goto b
y:
	aT = 0
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	F = e
	G = E
	aU = aT
al:
	cH = m.G1
	if cH == 2 {
		goto am
	}
	aV = aT
an:
	cO = m.G1
	if cO == 0 {
		goto ao
	}
	w = aU
ap:
	cQ = m.G1
	aX = 0
	if base.B2i32(cQ == aX)|base.B2i32(aV == aX) != 0 {
		goto aq
	}
	ad = F
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		p = d
		q = e
		r = E
		s = c
		t = a1
		goto a
	}
	ag = a0
	goto z
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	F = cE
	G = cF
	aU = cG
	goto al
at:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = w
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	a0 = 0
	goto g
am:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aV = cN
	goto an
ao:
	cP = m.G0
	aW = cP - 16
	m.G0 = aW
	w = aW
	goto ap
aq:
	m.StepsLeft = b - 1
	cR = Fn4021(m, F, 18089328)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto at
	}
	ad = cR
	goto ar
as:
	if G == 3249 {
		goto au
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(cW+48)))
	if aY == 0 {
		ae = 2
		goto h
	}
	m.StepsLeft = b - 1
	cX = Fn7974(m, aY, G, w+12)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cX != 0 {
		goto av
	}
	aZ = 2
aw:
	ae = aZ
h:
	m.G0 = w + 16
	a0 = ae
	goto g
au:
	cU = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+52)))
	ae = cV
	goto h
av:
	aZ = cY
	goto aw
A:
	H = ag
	goto B
C:
	if H != 0 {
		ap = e
		L = H
		goto d
	}
	o = h + 12
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn4148(m, 1056, e, o)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		p = d
		q = e
		r = o
		s = c
		t = 2
		goto a
	}
	a2 = dc
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		ap = a4
		L = o
		goto d
	}
	ah = a4
	goto H
I:
	a5 = 2
	ai = 0
	dg = m.G1
	if dg == a5 {
		goto ax
	}
	j = a5
	a6 = ai
	a7 = ai
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	ak = ai
aA:
	dv = m.G1
	if dv == 0 {
		goto aB
	}
	al = a6
	I = a7
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	J = al
aE:
	dz = m.G1
	a9 = 0
	if base.B2i32(dz == a9)|base.B2i32(ak == a9) != 0 {
		goto aF
	}
	am = J
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	K = j
aI:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ak == 1) != 0 {
		goto aJ
	}
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
	an = K
i:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
j:
	dR = m.G1
	if dR == 1 {
		p = d
		q = ah
		r = o
		s = c
		t = 3
		goto a
	}
	goto J
ax:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	dm = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	j = dl
	a6 = dn
	a7 = dm
	goto ay
k:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = be
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	goto j
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ak = du
	goto aA
aB:
	dw = m.G0
	a8 = dw - 16
	m.G0 = a8
	al = base.B2i32(j == 2)
	I = a8
	goto aC
aD:
	if al != 0 {
		an = j
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, _consts[16]))
	J = dy
	goto aE
aF:
	m.StepsLeft = b - 1
	dA = Fn6075(m, j, J)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bc = j
		bd = J
		be = 0
		goto k
	}
	am = dA
	goto aG
aH:
	if am != 0 {
		an = j
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, _consts[17]))
	K = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16986983, 0)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dF = m.G1
	if dF == ba {
		bc = K
		bd = am
		be = ba
		goto k
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb+76))) = an
	m.G0 = I + 16
	goto j
K:
	aq = ap
	goto L
M:
	if aq != 0 {
		goto aN
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU != 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = 1
		S = 2
		goto c
	}
aN:
	N = h + 8
	goto N
O:
	m.StepsLeft = b - 1
	dW = Fn4148(m, T, d, N)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = d
		q = N
		r = L
		s = c
		t = 4
		goto a
	}
	x = dW
	goto P
Q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = base.B2i32(O != 0)
	if c != 0 {
		goto aO
	}
	if O == 0 {
		S = x
		goto c
	}
	bf = O
	goto R
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	S = x
	goto c
S:
	bg = 2
	ar = 0
	d0 = m.G1
	if d0 == bg {
		goto aP
	}
	k = bg
	bh = ar
	bi = ar
aQ:
	d8 = m.G1
	if d8 == 2 {
		goto aR
	}
	at = ar
aS:
	ef = m.G1
	if ef == 0 {
		goto aT
	}
	au = bh
	P = bi
aU:
	eh = m.G1
	if eh == 0 {
		goto aV
	}
	Q = au
aW:
	ej = m.G1
	bk = 0
	if base.B2i32(ej == bk)|base.B2i32(at == bk) != 0 {
		goto aX
	}
	av = Q
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	R = k
a0:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
a2:
	eq = m.G1
	if eq == 0 {
		goto a3
	}
	aw = R
l:
	er = m.G1
	if er == 0 {
		goto a4
	}
m:
	eB = m.G1
	if eB == 1 {
		p = bf
		q = x
		r = L
		s = c
		t = 5
		goto a
	}
	goto T
aP:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = d5
	bh = d7
	bi = d6
	goto aQ
n:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bp
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = P
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto m
aR:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	at = ee
	goto aS
aT:
	eg = m.G0
	bj = eg - 16
	m.G0 = bj
	au = base.B2i32(k == 2)
	P = bj
	goto aU
aV:
	if au != 0 {
		aw = k
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = ei
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn6075(m, k, Q)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bn = k
		bo = Q
		bp = 0
		goto n
	}
	av = ek
	goto aY
aZ:
	if av != 0 {
		aw = k
		goto l
	}
	en = *(*int32)(unsafe.Add(a, _consts[17]))
	R = en
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16986983, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ep = m.G1
	if ep == bl {
		bn = R
		bo = av
		bp = bl
		goto n
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(bm+76))) = aw
	m.G0 = P + 16
	goto m
U:
	m.G0 = h + 16
	m.StepsLeft = b
	return S
}
func Fn1581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bg, bh, bi, bj, bk, o, bl, bm, bn, bo, bp, bq, l, as, L int32
	var at, au, av, br, bs, bt, bu, bv, bw, bx, d, by, bz, aw, N, ax int32
	var ay, bA, bB, O, P, bC, bD, B, C, c, p, bE, az, Q, bF, bG int32
	var bH, bI, bJ, D, bK, bL, bM, bN, E, R, aA, aB, bO, bP, bQ, bR int32
	var bS, bT, bU, aC, bV, bW, bX, S, T, bY, aD, bZ, b0, aE, b1, b2 int32
	var b3, b4, b5, b6, b7, F, b8, b9, ca, aF, cb, e, cc, cd, ce, G int32
	var H, cf, U, cg, ch, ci, cj, ck, I, cl, cm, cn, co, J, V, aG int32
	var aH, cp, cq, cr, cs, ct, cu, cv, aI, cw, cx, cy, W, X, cz, aJ int32
	var cA, cB, aK, cC, cD, cE, cF, cG, cH, cI, K, cJ, cK, cL, aL, aM int32
	var cM, f, cN, q, cO, cP, cQ, cR, cS, cT, aN, cU, cV, v, aO, cW int32
	var aP, cX, cY, cZ, c0, c1, Y, c2, c3, c4, r, Z, aa, c5, c6, c7 int32
	var c8, c9, da, db, ab, dc, dd, de, aQ, aR, ac, aS, aT, ad, df, aU int32
	var dg, dh, ae, di, dj, af, dk, dl, aV, dm, aW, dn, aX, aY, do, dp int32
	var dq, dr, ds, dt, ag, du, dv, dw, aZ, dx, ah, dy, a0, dz, dA, dB int32
	var dC, dD, ai, dE, dF, dG, s, aj, ak, dH, dI, dJ, dK, dL, dM, dN int32
	var al, dO, dP, dQ, a1, a2, am, a3, a4, an, dR, a5, dS, dT, ao, dU int32
	var dV, ap, dW, dX, a6, dY, a7, dZ, a8, a9, d0, d1, d2, d3, d4, d5 int32
	var aq, d6, d7, d8, ba, d9, bb, w, x, ea, eb, ec, y, z, ed, bc int32
	var ee, ef, eg, ar, eh, A, ei, ej, ek, el, t, em, en, bd, eo, ep int32
	var eq, be, bf, er, g, h, i, j, k, es, et, eu, ev, ew, ex, u int32
	var ey, ez, eA int32
	_ = cP
	n = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	l = l0
	as = n
	L = n
	at = n
	au = n
	av = n
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	d = n
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	B = as
	C = at
	c = au
	p = av
n:
	bE = m.G1
	az = 0
	if base.B2i32(bE == az)|base.B2i32(d == az) != 0 {
		goto o
	}
	e = B
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	G = L
	H = C
r:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	f = H
t:
	cN = m.G1
	if cN != 0 {
		goto u
	}
	q = 1
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
	aN = q
z:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto A
	}
	v = base.B2i32(c == 0)
B:
	if v != 0 {
		goto C
	}
	aO = 1
D:
	if aO != 0 {
		goto E
	}
	w = e
	x = f
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	y = v
	z = c
H:
	ed = m.G1
	if z != 0 {
		goto I
	}
	bc = 1
J:
	if bc != 0 {
		goto K
	}
	A = z
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
N:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
	t = w
P:
	em = m.G1
	en = m.G1
	if en != 0 {
		goto Q
	}
	bd = base.B2i32(t&1 == 0)
R:
	if em|bd != 0 {
		goto S
	}
	bf = t >> 1
T:
	er = m.G1
	if er == 0 {
		goto U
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
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = bl
	as = bq
	L = bm
	at = bo
	au = bn
	av = bp
	goto j
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = k
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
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
	d = bx
	goto l
m:
	bz = m.G0
	aw = bz - 16
	m.G0 = aw
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	if N != 0 {
		P = N
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	if ax < 0 {
		P = N
		goto b
	}
	ay = ax & 16777215
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	if ay < bA {
		goto V
	}
	O = 0
W:
	*(*int32)(unsafe.Add(a, _consts[18])) = O
	P = O
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = bD
	C = bC
	c = P
	p = aw
	goto n
V:
	bB = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[7])))
	O = bB
	goto W
o:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	E = B
	R = C
	aA = Q
	aB = Q
Y:
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	aC = Q
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	S = aA
	T = aB
ac:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(aC == aD) != 0 {
		goto ad
	}
	aE = E
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		g = B
		h = L
		i = C
		j = c
		k = 0
		goto a
	}
	e = aF
	goto p
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bK
	R = bL
	aA = bN
	aB = bM
	goto Y
ag:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aF = 0
	goto c
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = bU
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	S = bX
	T = bW
	goto ac
ad:
	m.StepsLeft = b - 1
	bZ = Fn7527(m, S, E, R, T)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ag
	}
	aE = bZ
	goto ae
af:
	aF = aE
	goto c
q:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+12))
	G = ce
	H = cd
	goto r
s:
	U = 0
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	J = H
	V = G
	aG = U
	aH = U
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	aI = U
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	W = aG
	X = aH
am:
	cz = m.G1
	aJ = 0
	if base.B2i32(cz == aJ)|base.B2i32(aI == aJ) != 0 {
		goto an
	}
	aK = J
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = 1
	cM = m.G1
	if cM == aM {
		g = e
		h = G
		i = H
		j = c
		k = aM
		goto a
	}
	f = aL
	goto t
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	co = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cl
	V = cm
	aG = co
	aH = cn
	goto ai
aq:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = W
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aL = 0
	goto d
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aI = cv
	goto ak
al:
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	W = cy
	X = cx
	goto am
an:
	m.StepsLeft = b - 1
	cA = Fn7527(m, W, J, V, X)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aq
	}
	aK = cA
	goto ao
ap:
	aL = aK
	goto d
u:
	q = G
	goto v
w:
	m.StepsLeft = b - 1
	cP = Fn3597(m, e, q)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = e
		h = q
		i = f
		j = c
		k = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn3597(m, f, q)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		g = e
		h = q
		i = f
		j = c
		k = 3
		goto a
	}
	aN = cS
	goto z
A:
	v = aN
	goto B
C:
	aO = cU
	goto D
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 4) != 0 {
		goto ar
	}
	ah = e
as:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 5) != 0 {
		goto at
	}
	bb = f
au:
	w = ah
	x = bb
	goto F
ar:
	aP = 0
	cX = m.G1
	if cX == 2 {
		goto av
	}
	r = e
	Z = c
	aa = aP
aw:
	c5 = m.G1
	if c5 == 2 {
		goto ax
	}
	ab = aP
ay:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = 127
	aR = int32(uint32(de)>>22) & aQ
	ac = aR
	aS = base.B2i32(aR != aQ)
aA:
	if aS != 0 {
		goto aB
	}
	aT = 1
aC:
	ad = 0
	df = m.G1
	if base.B2i32(df == ad)|base.B2i32(ab == ad) != 0 {
		goto aD
	}
	aU = ad
aE:
	if aU != 0 {
		goto aF
	}
	ae = ac
aG:
	di = m.G1
	if di == 0 {
		goto aH
	}
	af = ae
aI:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto aJ
	}
	aW = r
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dx = m.G1
	if dx == 1 {
		g = e
		h = v
		i = f
		j = c
		k = 4
		goto a
	}
	ah = aZ
	goto as
av:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = c2
	Z = c4
	aa = c3
	goto aw
f:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aY
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aX
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	aZ = 0
	goto e
ax:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ab = db
	goto ay
az:
	ac = aa
	aS = aa
	goto aA
aB:
	aT = dc
	goto aC
aD:
	aU = aT
	goto aE
aF:
	m.StepsLeft = b - 1
	dg = Fn3568(m, r)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		aX = ac
		aY = 0
		goto f
	}
	ae = dg
	goto aG
aH:
	m.StepsLeft = b - 1
	dj = Fn3575(m, ae)
	a = m.M
	b = m.StepsLeft
	af = dj
	goto aI
aJ:
	m.StepsLeft = b - 1
	dl = Fn7556(m, r, af, Z, 0, 2)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dm = m.G1
	if dm == aV {
		aX = af
		aY = aV
		goto f
	}
	aW = dl
	goto aK
aL:
	aZ = aW
	goto e
at:
	a0 = 0
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	s = f
	aj = c
	ak = a0
aN:
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	al = a0
aP:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto aQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = 127
	a2 = int32(uint32(dQ)>>22) & a1
	am = a2
	a3 = base.B2i32(a2 != a1)
aR:
	if a3 != 0 {
		goto aS
	}
	a4 = 1
aT:
	an = 0
	dR = m.G1
	if base.B2i32(dR == an)|base.B2i32(al == an) != 0 {
		goto aU
	}
	a5 = an
aV:
	if a5 != 0 {
		goto aW
	}
	ao = am
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	ap = ao
aZ:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(al == 1) != 0 {
		goto a0
	}
	a7 = s
a1:
	dZ = m.G1
	if dZ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		g = ah
		h = v
		i = f
		j = c
		k = 5
		goto a
	}
	bb = ba
	goto au
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = dE
	aj = dG
	ak = dF
	goto aN
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = a9
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a8
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	ba = 0
	goto g
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	al = dN
	goto aP
aQ:
	am = ak
	a3 = ak
	goto aR
aS:
	a4 = dO
	goto aT
aU:
	a5 = a4
	goto aV
aW:
	m.StepsLeft = b - 1
	dS = Fn3568(m, s)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		a8 = am
		a9 = 0
		goto h
	}
	ao = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dV = Fn3575(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = dV
	goto aZ
a0:
	m.StepsLeft = b - 1
	dX = Fn7556(m, s, ap, aj, 0, 2)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dY = m.G1
	if dY == a6 {
		a8 = ap
		a9 = a6
		goto h
	}
	a7 = dX
	goto a1
a2:
	ba = a7
	goto g
G:
	eb = *(*int32)(unsafe.Add(a, _consts[20]))
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	y = ec
	z = eb
	goto H
I:
	bc = ed
	goto J
K:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 6) != 0 {
		goto a3
	}
	ar = z
a4:
	eh = m.G1
	if eh == 0 {
		goto a5
	}
a6:
	A = ar
	goto L
a3:
	m.StepsLeft = b - 1
	ef = Fn7939(m, 16874947, 7)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = w
		h = y
		i = x
		j = z
		k = 6
		goto a
	}
	ar = ef
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[20])) = ar
	goto a6
M:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto N
O:
	m.StepsLeft = b - 1
	ek = Fn8625(m, y, A, 2, p)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = w
		h = y
		i = x
		j = A
		k = 7
		goto a
	}
	t = ek
	goto P
Q:
	bd = A
	goto R
S:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 8) != 0 {
		goto a7
	}
	be = t
a8:
	bf = be
	goto T
a7:
	m.StepsLeft = b - 1
	ep = Fn5901(m, t)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		g = t
		h = y
		i = x
		j = A
		k = 8
		goto a
	}
	be = ep
	goto a8
U:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bf
	m.G0 = p + 16
	m.StepsLeft = b
	return 2
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, am, an, ao, g int32
	var d, i, H, O, P, I, J, ap, aq, ar, as, at, au, av, o, aw int32
	var ax, Q, ay, q, e, az, r, aA, R, aB, aC, s, aD, S, aE, t int32
	var u, p, aF, aG, T, aH, v, aI, U, V, aJ, j, b, w, aK, aL int32
	var aM, K, W, x, aN, aO, aP, k, aQ, X, aR, l, Y, aS, y, Z int32
	var aT, aU, aV, aa, aW, L, N, aX, ab, z, aY, A, B, C, D, E int32
	var F, G, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7 int32
	n = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	g = l0
	d = l1
	i = l2
	H = l3
	O = n
	P = n
	I = n
	J = n
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	o = n
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	q = O
	e = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = H
k:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(o == R) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		z = r
		goto b
	}
	s = r
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	t = q
	u = I
	p = J
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	v = s
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	j = v
	b = t
	w = u
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	x = g
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	k = j
x:
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	if k == 0 {
		L = k
		N = b
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+28)))
	l = X
	Y = base.B2i32(aR&32 == 0)
z:
	aS = m.G1
	if Y|aS == 0 {
		goto A
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
C:
	aa = b
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	L = k
	N = aa
c:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	ab = L
G:
	z = ab
b:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	am = *(*int32)(unsafe.Add(a, uint32(f)+24))
	an = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ah
	d = ao
	i = ai
	H = aj
	O = ak
	P = al
	I = am
	J = an
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 32
	m.StepsLeft = c
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	o = av
	goto g
h:
	ax = m.G0
	Q = ax - 16
	m.G0 = Q
	ay = *(*int32)(unsafe.Add(a, uint32(g)+48))
	q = base.B2i32(uint32(d) <= uint32(ay))
	e = Q
	goto i
j:
	if q != 0 {
		s = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 76555
	*(*int32)(unsafe.Add(a, uint32(e))) = 16838181
	r = 11
	goto k
l:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, e)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		A = g
		B = d
		C = r
		D = q
		E = I
		F = J
		G = 0
		goto a
	}
	goto m
o:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+220))
	t = S
	u = e + 12
	p = aE
	goto p
q:
	m.StepsLeft = c - 1
	aG = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, d, u, s)
	a = m.M
	c = m.StepsLeft
	T = 1
	aH = m.G1
	if aH == T {
		A = g
		B = d
		C = s
		D = t
		E = u
		F = p
		G = T
		goto a
	}
	v = aG
	goto r
s:
	if v == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(e)+12))
		V = *(*int32)(unsafe.Add(a, uint32(U)+8))
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
		j = U
		b = V
		w = aJ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	z = v
	goto b
u:
	if w != 0 {
		L = j
		N = b
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != aL {
		goto I
	}
	W = g
J:
	x = W
	goto v
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if d == 1 {
		goto K
	}
	K = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(K)
	W = K
	goto J
K:
	K = 100
	goto L
w:
	m.StepsLeft = c - 1
	aO = Fn2017(m, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		A = x
		B = d
		C = j
		D = b
		E = w
		F = p
		G = 2
		goto a
	}
	k = aO
	goto x
y:
	l = d
	Y = x
	goto z
A:
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	aT = *(*int32)(unsafe.Add(a, uint32(y)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = aT - 1
	aa = Z
	goto D
B:
	m.StepsLeft = c - 1
	Fn1719(m, l)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		A = x
		B = l
		C = k
		D = b
		E = w
		F = p
		G = 3
		goto a
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	z = k
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	ab = 0
	goto G
H:
	m.G0 = e + 16
	m.StepsLeft = c
	return z
}
func Fn2143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, g, c, h, d, e, i, f, j, k, l, n, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	c = q + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+c<<2))) = l1
	h = int32(uint32(c) >> (uint(g) % 32))
	if h == 0 {
		goto a
	}
	e = h
	f = c
	d = e
	i = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 2
	k = l0 + d<<(uint(j)%32)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l0 + i<<(uint(j)%32)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l) <= uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	p = int32(uint32(d) >> 1)
	if p != 0 {
		e = p
		f = d
		d = e
		i = f
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, av, aw, ax, ay, az, t, aA, aB, aC, aD, e, n, D, U, aE int32
	var aF, aG, aH, aI, aJ, aK, f, aL, aM, V, k, l, aN, q, aO, W int32
	var aP, aQ, E, aR, u, F, aS, aT, X, aU, G, aV, v, H, aW, aX int32
	var aY, I, aZ, w, J, a0, a1, a2, a3, Y, x, c, a4, K, a5, o int32
	var a6, a7, y, a8, Z, a9, ba, aa, bb, bc, z, bd, be, A, bf, bg int32
	var bh, L, bi, bj, bk, bl, bm, ab, ac, ad, bn, bo, B, bp, bq, br int32
	var N, bs, ae, bt, bu, bv, bw, bx, af, by, bz, p, O, bA, bB, bC int32
	var bD, bE, bF, bG, P, bH, bI, ag, bJ, r, ah, ai, bK, aj, bL, bM int32
	var bN, bO, bP, Q, bQ, ak, bR, d, R, bS, bT, bU, bV, al, bW, am int32
	var S, bX, an, bY, bZ, ao, ap, s, b0, aq, ar, as, at, b1, b2, b3 int32
	var b4, b5, b6, au, b7, b8, b9, ca, cb, g, h, i, j, cc, cd, ce int32
	var cf, cg, ch, C, ci, cj, ck int32
	_, _ = bj, bl
	T = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	e = l0
	n = l1
	D = l2
	U = T
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	f = T
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	k = D
	l = U
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	q = n
m:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(f == W) != 0 {
		goto n
	}
	E = k
o:
	aR = m.G1
	if aR == 0 {
		x = q
		c = E
		goto c
	}
	u = q
	F = E
p:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	G = F
r:
	aV = m.G1
	if aV == 0 {
		x = u
		c = G
		goto c
	}
	v = u
	H = G
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	I = H
u:
	aZ = m.G1
	if aZ == 0 {
		x = v
		c = I
		goto c
	}
	w = v
	J = I
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	Y = J
z:
	x = w
	c = Y
c:
	a4 = m.G1
	if a4 != 0 {
		goto A
	}
	K = base.B2i32(e == 0)
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	o = K
D:
	a6 = m.G1
	if a6 == 0 {
		goto E
	}
	y = e
F:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	aa = y
H:
	bb = m.G1
	if bb == 0 {
		goto I
	}
	z = aa
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	A = z
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	L = A
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	ac = L
P:
	ad = ac
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	B = ad
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto d
	}
	N = B
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
d:
	cb = m.G1
	if cb == 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = aA
	n = aD
	D = aB
	U = aC
	goto g
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = j
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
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
	f = aK
	goto i
j:
	aM = m.G0
	V = aM - 32
	m.G0 = V
	k = D + 4
	l = V
	goto k
l:
	switch k {
	case 0:
		v = n
		H = k
		goto s
	case 1:
	default:
		w = n
		J = k
		goto v
	case 3:
		u = n
		F = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = n
	q = l + 16
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn1689(m, 16922436, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = e
		h = q
		i = k
		j = 0
		goto a
	}
	E = aP
	goto o
q:
	m.StepsLeft = b - 1
	aT = Fn1689(m, 16923905, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	aU = m.G1
	if aU == X {
		g = e
		h = u
		i = F
		j = X
		goto a
	}
	G = aT
	goto r
t:
	m.StepsLeft = b - 1
	aX = Fn1689(m, 16834099, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = e
		h = v
		i = H
		j = 2
		goto a
	}
	I = aX
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto x
y:
	m.StepsLeft = b - 1
	a2 = Fn1689(m, 16922461, l)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		g = e
		h = w
		i = J
		j = 3
		goto a
	}
	Y = a2
	goto z
A:
	K = x
	goto B
C:
	if K != 0 {
		goto d
	}
	o = base.B2i32(c == 0)
	goto D
E:
	if o != 0 {
		N = e
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	y = a7
	goto F
G:
	Z = 1
	m.StepsLeft = b - 1
	a9 = Fn1729(m, y, c, -1, Z, -1)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == Z {
		g = y
		h = o
		i = c
		j = 4
		goto a
	}
	aa = a9
	goto H
I:
	bc = *(*int32)(unsafe.Add(a, _consts[21]))
	z = base.B2i32(bc == 0)
	goto J
K:
	if z != 0 {
		ad = z
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	A = be
	goto L
M:
	m.StepsLeft = b - 1
	bg = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		g = A
		h = o
		i = c
		j = 5
		goto a
	}
	L = bg
	goto N
O:
	bj = 18699368
	bk = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bk - L
	bl = 18699404
	bm = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = bm - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ab
	ac = ab
	goto P
R:
	bo = *(*int32)(unsafe.Add(a, _consts[25]))
	B = bo
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = B
		h = o
		i = c
		j = 6
		goto a
	}
	goto U
W:
	ae = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	p = N
	O = ae
aa:
	bA = m.G1
	if bA == 2 {
		goto ab
	}
	P = ae
ac:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	r = ag
	ah = base.B2i32(bJ&144 == 0)
ae:
	if ah != 0 {
		goto af
	}
	ai = 1
ag:
	if ai != 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
ak:
	Q = r
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	d = p
	R = Q
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
	S = R
ap:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(P == 1) != 0 {
		goto aq
	}
ar:
	bZ = m.G1
	if bZ == 0 {
		goto as
	}
b:
	ca = m.G1
	if ca == 1 {
		g = N
		h = o
		i = c
		j = 7
		goto a
	}
	goto d
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	bz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = by
	O = bz
	goto aa
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto b
ab:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	P = bG
	goto ac
ad:
	r = O
	ah = O
	goto ae
af:
	ai = bH
	goto ag
ah:
	bK = m.G1
	aj = 0
	if base.B2i32(bK == aj)|base.B2i32(P == aj) != 0 {
		goto at
	}
au:
	bM = m.G1
	if bM == 0 {
		goto av
	}
	goto ai
at:
	m.StepsLeft = b - 1
	Fn1730(m, r)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ar = p
		as = r
		at = 0
		goto e
	}
	goto au
av:
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = bN
	goto al
aj:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bP)
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+83)))
	d = ak
	R = bR
	goto an
ao:
	if R != 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bT != 0 {
		goto b
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bV {
		goto aw
	}
ax:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(al)
	bW = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bW + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if am == al {
		goto b
	}
	S = am
	goto ap
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto ax
aq:
	m.StepsLeft = b - 1
	Fn1725(m, S, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bY = m.G1
	if bY == an {
		ar = d
		as = S
		at = an
		goto e
	}
	goto ar
as:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+164))
	if ap == 0 {
		goto b
	}
	s = ap
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = b0 + 1
	aq = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if aq != 0 {
		s = aq
		goto ay
	}
	goto b
X:
	m.G0 = l + 32
	goto Y
}
func Fn2208(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, Q, R, S, T, U, q, V, W, X, f, l, r, Y, Z, aa int32
	var ab, ac, ad, ae, x, af, ag, y, ah, n, z, A, ai, B, aj, ak int32
	var al, am, an, i, ao, ap, aq, ar, C, b, D, s, as, at, au, av int32
	var aw, ax, ay, t, az, E, u, F, aA, aB, j, e, aC, G, aD, H int32
	var aE, aF, v, aG, d, aH, aI, aJ, aK, aL, aM, I, aN, J, o, aO int32
	var aP, p, aQ, aR, K, aS, L, N, aT, aU, aV, aW, aX, aY, k, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, w, bc, bd, be int32
	var bf, O, P, g, bg int64
	h = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	f = l0
	l = l1
	r = h
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	x = h
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = y
	z = base.B2i32(uint32(y) < uint32(ah))
j:
	if z != 0 {
		goto k
	}
	A = 1
l:
	if A != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
p:
	m.StepsLeft = c
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f = V
	l = W
	r = X
	goto f
q:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = c
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ae
	goto h
i:
	n = r
	z = r
	goto j
k:
	A = af
	goto l
m:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(x == B) != 0 {
		goto r
	}
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	goto n
r:
	aj = m.G1
	if aj == 2 {
		goto u
	}
	C = h
	b = f
	D = h
	s = l
	O = 0
v:
	as = m.G1
	if as == 2 {
		goto w
	}
	t = h
x:
	az = m.G1
	if az == 0 {
		goto y
	}
	j = C
	e = D
	g = O
z:
	aC = m.G1
	if j != 0 {
		goto A
	}
	G = 1
B:
	if G != 0 {
		goto C
	}
	d = j
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
	J = d
H:
	o = J
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	p = o
b:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
a:
	a2 = m.G1
	if a2 == 1 {
		goto q
	}
	goto s
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int64)(unsafe.Add(a, uint32(i)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = ar
	b = ao
	D = ap
	s = aq
	O = bf
	goto v
d:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = g
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 24
	goto a
w:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	t = ay
	goto x
y:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 0 {
		goto L
	}
	u = 100
M:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(F) < uint32(u) {
		goto N
	}
	P = base.I64_extend_i32_u(F) + 101
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	j = aB
	e = aA
	g = P
	goto z
L:
	u = E << 1
	goto M
N:
	P = base.I64_extend_i32_u(u)
	goto O
A:
	G = aC
	goto B
C:
	aD = m.G1
	H = 0
	if base.B2i32(aD == H)|base.B2i32(t == H) != 0 {
		goto P
	}
	v = j
Q:
	aG = m.G1
	if aG == 0 {
		o = v
		goto I
	}
	d = v
	goto D
P:
	m.StepsLeft = c - 1
	aE = Fn1684(m, e, g)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		L = j
		N = 0
		goto d
	}
	v = aE
	goto Q
E:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(aI) <= uint32(d) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(aJ) <= uint32(d) {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(d) < uint32(aK) {
		goto c
	}
	bg = int64(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	if uint64(g) <= uint64(bg) {
		p = d
		goto b
	}
c:
	goto F
R:
	if 129 <= uint64(g) {
		goto c
	}
	p = d
	goto b
G:
	m.StepsLeft = c - 1
	aM = Fn1685(m, e, d, g)
	a = m.M
	c = m.StepsLeft
	I = 1
	aN = m.G1
	if aN == I {
		L = d
		N = I
		goto d
	}
	J = aM
	goto H
J:
	if o != 0 {
		p = o
		goto b
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(aP)
	goto a
K:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if aR != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(K+aS))) = uint8(s)
	goto a
t:
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(n+a5))) = uint8(l)
	goto p
}
func Fn2447(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var p, K, L, N, O, P, r, Q, R, S, q, j, B, T, U, V int32
	var W, X, Y, Z, C, aa, ab, D, E, F, b, l, ac, c, s, t int32
	var u, v, w, x, y, g, h, ad, d, e, ae, af, G, H, f, n int32
	var ag, ah, ai, aj, ak, o, z, al, I, am, an, J, k, ao, ap, aq int32
	var ar, as, at, au, A, av, aw, ax int32
	p = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	q = l0
	j = l1
	B = p
f:
	T = m.G1
	if T == 2 {
		goto g
	}
	C = p
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	F = p
	b = p
	l = B
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	z = j
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(C == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an != 0 {
		goto o
	}
	J = 1
p:
	k = J
c:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q = Q
	j = S
	B = R
	goto f
r:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = i
	return 0
g:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = Z
	goto h
i:
	ab = m.G0
	D = ab - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(E == 0)
	b = E
	l = D
	goto j
k:
	if F == 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(j)+28))
	H = G & 32768
	if H != 0 {
		o = H
		goto d
	}
	f = 0
	if G&4096 == f {
		k = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+35)))
	if ag&16 == 0 {
		k = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+428))
	if ah != 0 {
		k = f
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+220))
	if ai != 0 {
		k = f
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+408))
	if aj <= 0 {
		o = f
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+432))
	if ak == 0 {
		k = f
		goto c
	}
	o = f
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	z = o
	goto l
s:
	c = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == c {
		goto u
	}
	if s&223 != 83 {
		goto v
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if t == 0 {
		goto w
	}
	if t&223 != 81 {
		goto x
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if u == 0 {
		goto y
	}
	if u&223 != 76 {
		goto z
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if v == 0 {
		goto A
	}
	if v&223 != 73 {
		goto B
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w == 0 {
		goto C
	}
	if w&223 != 84 {
		goto D
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if x == 0 {
		goto E
	}
	if x&223 != 69 {
		goto F
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if y == 0 {
		goto G
	}
	if y == 95 {
		o = j
		goto d
	}
	g = y + 17925552
	h = 16912420
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d = h
	e = ad
a:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[26]))))
	if e == af {
		o = j
		goto d
	}
	goto t
u:
	d = 16912414
	e = c
	goto a
v:
	g = s + 17925552
	h = 16912414
	goto b
w:
	d = 16912415
	e = c
	goto a
x:
	g = t + 17925552
	h = 16912415
	goto b
y:
	d = 16912416
	e = c
	goto a
z:
	g = u + 17925552
	h = 16912416
	goto b
A:
	d = 16912417
	e = c
	goto a
B:
	g = v + 17925552
	h = 16912417
	goto b
C:
	d = 16912418
	e = c
	goto a
D:
	g = w + 17925552
	h = 16912418
	goto b
E:
	d = 16912419
	e = c
	goto a
F:
	g = x + 17925552
	h = 16912419
	goto b
G:
	d = 16912420
	e = c
	goto a
m:
	m.StepsLeft = i - 1
	Fn1725(m, q, 16900032, l)
	a = m.M
	i = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto r
	}
	goto n
o:
	J = z
	goto p
q:
	m.G0 = l + 16
	m.StepsLeft = i
	return k
}
func Fn2477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, g, A, k, B int32
	var C, an, ao, ap, aq, ar, as, at, t, au, av, h, D, aw, E, F int32
	var ax, G, ay, az, u, aA, aB, H, I, v, c, i, l, J, K, aC int32
	var L, aD, aE, w, aF, x, aG, aH, N, aI, O, j, aJ, n, o, P int32
	var y, aK, Q, R, aL, S, aM, aN, aO, aP, T, aQ, aR, z, p, aS int32
	var aT, q, U, V, W, X, r, aU, Y, Z, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, e, a2, a3, a4 int32
	var a5, ac, s int64
	f = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	g = l1
	A = f
	k = f
	B = f
	C = f
	ac = 0
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	t = f
h:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 176 {
		goto j
	}
	E = D
k:
	F = E & 255
	if F != 177 {
		goto l
	}
	G = h
m:
	ay = *(*int32)(unsafe.Add(a, uint32(G)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = az
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if aA&16 != 0 {
		goto o
	}
	H = 0
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = I
	c = h
	i = u
	l = H
	s = base.I64_extend_i32_s(u) + 1
	J = base.B2i32(I == 0)
q:
	if J != 0 {
		goto r
	}
	K = 1
s:
	if K != 0 {
		goto t
	}
	x = k
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	O = x
w:
	j = O
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ai
	A = am
	k = aj
	B = ak
	C = al
	ac = a5
	goto f
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = s
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 28
	m.StepsLeft = b
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	t = at
	goto h
i:
	v = g
	c = A
	i = B
	l = C
	s = ac
	J = l0
	goto q
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	E = aw
	goto k
l:
	if F != 139 {
		u = 1
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = ax
	goto m
o:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = aB
	goto p
r:
	K = au
	goto s
t:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(t == L) != 0 {
		goto z
	}
	w = k
A:
	aF = m.G1
	if aF == 0 {
		j = w
		goto x
	}
	x = w
	goto u
z:
	m.StepsLeft = b - 1
	aD = Fn1684(m, v, s)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		aa = k
		ab = 0
		goto a
	}
	w = aD
	goto A
v:
	m.StepsLeft = b - 1
	aH = Fn1669(m, s)
	a = m.M
	b = m.StepsLeft
	N = 1
	aI = m.G1
	if aI == N {
		aa = x
		ab = N
		goto a
	}
	O = aH
	goto w
y:
	if j != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return j
B:
	if 0 < i {
		goto D
	}
E:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(aV)
	goto C
D:
	n = 8
	o = j
	P = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 176 {
		goto G
	}
	Q = y
H:
	R = Q & 255
	if R != 177 {
		goto I
	}
	S = c
J:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN < 2 {
		z = c
		goto b
	}
	if y != 139 {
		goto K
	}
L:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = aP
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+n)))
	z = aR
b:
	m.StepsLeft = b - 1
	p = Fn2392(m, z)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		r = p
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+n)))
	m.StepsLeft = b - 1
	q = Fn2392(m, aT)
	a = m.M
	b = m.StepsLeft
	if p < 65 {
		goto d
	}
	if q < 65 {
		goto d
	}
	U = 67
	if 66 < uint32(q) {
		goto N
	}
	V = 65
O:
	if 66 < uint32(p) {
		goto P
	}
	W = V
Q:
	r = W
c:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(r)
	if r == 69 {
		goto R
	}
S:
	Y = 1
	Z = P - Y
	if Z != 0 {
		n = n + 16
		o = o + Y
		P = Z
		goto F
	}
	goto E
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Q = aK
	goto H
I:
	if R != 139 {
		z = c
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = aL
	goto J
K:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aO != 139 {
		T = c
		goto M
	}
	goto L
d:
	if q < 65 {
		goto T
	}
	X = q
U:
	r = X | 64
	goto c
N:
	V = U
	goto O
P:
	W = U
	goto Q
T:
	X = p
	goto U
R:
	aU = 67
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aU)
	goto S
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, b, d, g int32
	var o, G, H, ar, as, at, au, av, aw, ax, p, ay, I, az, q, j int32
	var aA, J, aB, K, w, aC, aD, x, aE, r, aF, L, k, N, O, P int32
	var Q, R, aG, S, T, aH, l, s, h, aI, U, aJ, V, aK, W, aL int32
	var y, aM, t, aN, aO, e, z, X, Y, A, aP, aQ, Z, aR, u, aa int32
	var ab, aS, aT, aU, ac, aV, ad, aW, aX, n, ae, aY, B, aZ, a0, a1 int32
	var a2, a3, af, C, D, E, F, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	v = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	b = l0
	d = l1
	g = l2
	o = l3
	G = v
	H = v
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	p = v
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	q = G
	j = H
h:
	aA = m.G1
	if j != 0 {
		goto i
	}
	J = 1
j:
	if J != 0 {
		goto k
	}
	r = q
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	O = r
	P = j
n:
	Q = O
	R = P
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	l = o
	s = Q
	h = R
q:
	aI = m.G1
	if l != 0 {
		goto r
	}
	U = 1
s:
	if U != 0 {
		goto t
	}
	t = s
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	X = l
w:
	Y = X
	A = t
x:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	u = Z
	aa = base.B2i32(Z < aR)
z:
	if aa != 0 {
		goto A
	}
	ab = 1
B:
	if ab != 0 {
		goto C
	}
	ad = d
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
b:
	aY = m.G1
	if aY == 0 {
		goto F
	}
G:
	m.StepsLeft = c
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = al
	d = aq
	g = am
	o = an
	G = ao
	H = ap
	goto d
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = c
	return
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	q = I
	j = base.B2i32(I < az)
	goto h
i:
	J = aA
	goto j
k:
	aB = m.G1
	K = 0
	if base.B2i32(aB == K)|base.B2i32(p == K) != 0 {
		goto H
	}
	x = q
I:
	aE = m.G1
	if aE == 0 {
		Q = x
		R = j
		goto o
	}
	r = x
	goto l
H:
	w = 0
	m.StepsLeft = c - 1
	aC = Fn1858(m, b, 72, w, g, w)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		C = o
		D = q
		E = j
		F = w
		goto a
	}
	x = aC
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = L + r*20
	N = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(k))) = 72
	O = k
	P = L
	goto n
p:
	if o != 0 {
		goto J
	}
	S = 35
K:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = base.B2i32(T < aH)
	s = T
	h = S
	goto q
J:
	S = 31
	goto K
r:
	U = aI
	goto s
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	y = s
M:
	aM = m.G1
	if aM == 0 {
		Y = l
		A = y
		goto x
	}
	t = y
	goto u
L:
	V = 0
	m.StepsLeft = c - 1
	aK = Fn1858(m, b, h, d, V, V)
	a = m.M
	c = m.StepsLeft
	W = 1
	aL = m.G1
	if aL == W {
		C = l
		D = s
		E = h
		F = W
		goto a
	}
	y = aK
	goto M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = aO + t*20
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(z)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(z)
	X = e
	goto w
y:
	u = Y
	aa = h
	goto z
A:
	ab = aP
	goto B
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	ac = d
O:
	aV = m.G1
	if aV == 0 {
		goto b
	}
	ad = ac
	goto D
N:
	m.StepsLeft = c - 1
	aT = Fn1858(m, b, 95, d, 0, g)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		C = u
		D = A
		E = h
		F = 2
		goto a
	}
	ac = aT
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aX + u*20
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(n))) = 95
	goto b
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < B {
		goto P
	}
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+83)))
	if a2 != 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = a3 + A*20
S:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	goto G
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = 128
	*(*uint16)(unsafe.Add(a, uint32(aZ+B*20-18))) = uint16(a0)
	goto Q
R:
	af = 18699784
	goto S
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, p, q, r, s, t, u, v, e, f, N, c, d, O, P, w int32
	var G, x, g, y, z, A, h, H, i, j, k, B, I, Q, R, l int32
	var C, J, S, T, n, D, K, U, V, o, E, L, W, X int32
	F = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == F {
		goto f
	}
	if p&223 != 83 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto h
	}
	if q&223 != 81 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		goto j
	}
	if r&223 != 76 {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if s == 0 {
		goto l
	}
	if s&223 != 73 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if t == 0 {
		goto n
	}
	if t&223 != 84 {
		goto o
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if u == 0 {
		goto p
	}
	if u&223 != 69 {
		goto q
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if v == 0 {
		goto r
	}
	if v == 95 {
		goto s
	}
	e = 16912420
	f = v + 17925552
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = e
	d = N
a:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))))
	if d != P {
		goto c
	}
s:
	w = 7
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(G+w))))
	if g == 0 {
		i = x
		j = g
		goto d
	}
	if x != g {
		i = x
		j = g
		goto d
	}
	y = G + 8
	z = 16826217
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h == 0 {
		i = A
		j = h
		goto d
	}
	H = 1
	if A == h {
		y = y + H
		z = z + H
		goto t
	}
	i = A
	j = h
d:
	if j-i == 0 {
		goto u
	}
	o = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))))
	if E == L {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[26]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[26]))))
	if W != X {
		goto c
	}
x:
	o = o + 1
	goto v
c:
	m.StepsLeft = b
	return F
f:
	c = 16912414
	d = 0
	goto a
g:
	e = 16912414
	f = p + 17925552
	goto b
h:
	c = 16912415
	d = 0
	goto a
i:
	e = 16912415
	f = q + 17925552
	goto b
j:
	c = 16912416
	d = 0
	goto a
k:
	e = 16912416
	f = r + 17925552
	goto b
l:
	c = 16912417
	d = 0
	goto a
m:
	e = 16912417
	f = s + 17925552
	goto b
n:
	c = 16912418
	d = 0
	goto a
o:
	e = 16912418
	f = t + 17925552
	goto b
p:
	c = 16912419
	d = 0
	goto a
q:
	e = 16912419
	f = u + 17925552
	goto b
r:
	c = 16912420
	d = 0
	goto a
u:
	k = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[29]))))
	if B == I {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[26]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[26]))))
	if Q != R {
		goto A
	}
B:
	k = k + 1
	goto y
A:
	if l2 == 0 {
		goto c
	}
	l = 7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))))
	if C == J {
		goto D
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[26]))))
	if S == T {
		goto e
	}
	n = 7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))))
	if D == K {
		goto F
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[26]))))
	if U != V {
		goto c
	}
G:
	n = n + 1
	goto E
z:
	if B != 0 {
		goto B
	}
	m.StepsLeft = b
	return 1
e:
	l = l + 1
	goto C
D:
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return 1
F:
	if D != 0 {
		goto G
	}
	m.StepsLeft = b
	return 1
w:
	if E != 0 {
		goto x
	}
	m.StepsLeft = b
	return 1
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, c, g int32
	var k, u, am, an, v, a6, a7, a8, a9, ba, bb, bc, w, bd, be, ao int32
	var ap, bf, N, d, bg, bh, bi, x, bj, aq, O, bk, bl, bm, bn, bo int32
	var y, bp, bq, br, bs, n, h, ar, P, bt, bu, bv, bw, bx, by, bz int32
	var z, bA, bB, A, bC, o, bD, B, as, at, bE, Q, au, R, p, C int32
	var bF, av, bG, bH, q, bI, r, aw, ax, bJ, s, bK, D, ay, az, bL int32
	var S, aA, T, E, U, bM, bN, aB, bO, F, bP, aC, i, l, j, bQ int32
	var bR, bS, aD, V, bT, W, X, Y, Z, bU, bV, bW, bX, bY, bZ, G int32
	var b0, b1, b2, aE, b3, H, b4, aF, aG, b5, b6, aH, I, aa, b7, J int32
	var b8, b9, aI, ca, aJ, cb, aK, aL, aM, cc, ab, cd, ce, ac, aN, aO int32
	var cf, cg, ch, aP, ci, aQ, aR, cj, ck, cl, ad, ae, af, cm, cn, co int32
	var K, cp, cq, aS, cr, ag, ah, ai, aj, cs, ct, cu, cv, cw, cx, f int32
	var cy, cz, cA int32
	var cB, L, aT, ak, al int64
	t = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	c = l0
	g = l1
	k = l2
	u = l3
	am = t
	an = t
	v = t
	L = 0
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	w = t
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	N = am
	d = an
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	x = N
n:
	bj = m.G1
	aq = 0
	if base.B2i32(bj == aq)|base.B2i32(w == aq) != 0 {
		goto o
	}
	H = u
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	I = H
	aa = x
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	J = I
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	aJ = J
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	aL = aJ
x:
	aM = aL
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	ad = aM
	ae = aa
	af = v
	ak = L
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	K = ad
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
a:
	cr = m.G1
	if cr == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aZ
	g = a5
	k = a0
	u = a1
	am = a2
	an = a3
	v = a4
	L = cB
	goto h
c:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aj
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = al
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 36
	m.StepsLeft = b
	return
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	w = bc
	goto j
k:
	be = m.G0
	ao = 32
	ap = be - ao
	m.G0 = ap
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	N = bf & ao
	d = ap
	goto l
m:
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn2392(m, k)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bi
	goto n
o:
	O = 0
	bk = m.G1
	if bk == 2 {
		goto G
	}
	n = x
	h = u
	ar = O
	P = O
H:
	bt = m.G1
	if bt == 2 {
		goto I
	}
	z = O
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	A = ar
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	R = h
	p = A
	C = P
N:
	bF = m.G1
	av = 0
	if base.B2i32(bF == av)|base.B2i32(z == av) != 0 {
		goto O
	}
	q = R
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	r = q
	aw = p
	ax = C
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	T = r
	E = aw
	U = ax
T:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	F = T
V:
	bP = m.G1
	if F != 0 {
		goto W
	}
	aC = 1
X:
	if aC == 0 {
		V = F
		goto e
	}
	i = F
	l = E
	j = U
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
	aD = i
Z:
	V = aD
e:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		ag = u
		ah = x
		ai = v
		al = L
		aj = 0
		goto c
	}
	H = aE
	goto p
G:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bp
	h = bs
	ar = bq
	P = br
	goto H
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aE = 0
	goto f
I:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto J
K:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	A = base.B2i32(bB&4 == 0)
	goto L
M:
	if A != 0 {
		r = h
		aw = A
		ax = P
		goto R
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if bD&2 != 0 {
		goto ab
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = 0
	at = base.B2i32(B == as)
	if at == as {
		goto ac
	}
	au = at
ad:
	R = au
	p = o
	C = B
	goto N
ab:
	i = h
	l = o
	j = o
	goto b
ac:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	Q = bE & 2
	if Q != 0 {
		i = Q
		l = o
		j = B
		goto b
	}
	au = Q
	goto ad
O:
	m.StepsLeft = b - 1
	bG = Fn1882(m, n, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		W = R
		X = p
		Y = C
		Z = 0
		goto d
	}
	q = bG
	goto P
Q:
	if q == 0 {
		i = q
		l = p
		j = C
		goto b
	}
	V = q
	goto e
S:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if bK&2 != 0 {
		goto ae
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ay = 0
	az = base.B2i32(D == ay)
	if az == ay {
		goto af
	}
	aA = az
ag:
	T = aA
	E = s
	U = D
	goto T
ae:
	i = r
	l = s
	j = s
	goto b
af:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	S = bL & 2
	if S != 0 {
		i = S
		l = s
		j = D
		goto b
	}
	aA = S
	goto ag
U:
	m.StepsLeft = b - 1
	bN = Fn1882(m, n, E)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bO = m.G1
	if bO == aB {
		W = T
		X = E
		Y = U
		Z = aB
		goto d
	}
	F = bN
	goto V
W:
	aC = bP
	goto X
Y:
	m.StepsLeft = b - 1
	bR = Fn1882(m, n, j)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		W = i
		X = l
		Y = j
		Z = 2
		goto d
	}
	aD = bR
	goto Z
aa:
	aE = V
	goto f
q:
	aF = 0
	aG = base.B2i32(H == aF)
	if aG == aF {
		goto ah
	}
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1225
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	I = base.B2i32(k == aH)
	aa = aG
	goto r
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if b5 != 1164 {
		goto a
	}
	goto ai
s:
	if I != 0 {
		aM = I
		goto y
	}
	J = d + 4
	goto t
u:
	m.StepsLeft = b - 1
	b9 = Fn1844(m, J, k)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ca = m.G1
	if ca == aI {
		ag = J
		ah = aa
		ai = v
		al = L
		aj = aI
		goto c
	}
	aJ = b9
	goto v
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if aK != 0 {
		goto a
	}
	aL = aK
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ab {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	ci = Fn2392(m, g)
	a = m.M
	b = m.StepsLeft
	if ci <= 65 {
		goto al
	}
am:
	aQ = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	aR = aQ << 3
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = aR
	ae = ck
	af = cl
	ak = base.I64_extend_i32_u(aR)
	goto A
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = ce
	aN = ab
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if cf == cd {
		goto ao
	}
ap:
	aP = aN - 1
	if aP != 0 {
		ac = ac + 8
		aN = aP
		goto an
	}
	goto ak
ao:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+32)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(g)+32)))
	if cg == ch {
		goto a
	}
	goto ap
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto am
B:
	m.StepsLeft = b - 1
	cn = Fn2036(m, ae, af, ak)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ag = ad
		ah = ae
		ai = af
		al = ak
		aj = 2
		goto c
	}
	K = cn
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if K != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aS = K + cq<<3
		*(*int32)(unsafe.Add(a, uint32(aS-4))) = k
		*(*int32)(unsafe.Add(a, uint32(aS-8))) = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
E:
	m.G0 = d + 32
	goto F
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, U, V, W, X, Y, f, Z, aa, ab, ac, ad, ae, c, e, l int32
	var F, v, G, af, ag, ah, ai, aj, ak, al, i, am, an, w, x, ao int32
	var H, I, J, y, n, z, ap, K, aq, ar, g, as, at, L, au, N int32
	var b, A, av, j, aw, ax, ay, az, aA, aB, aC, aD, O, aE, aF, aG int32
	var aH, o, aI, aJ, p, aK, aL, aM, B, aN, aO, aP, aQ, aR, P, Q int32
	var R, aS, aT, C, aU, aV, aW, S, D, aX, q, r, s, t, u, aY int32
	var aZ, a0, a1, a2, a3, h, a4, a5, a6 int32
	var a7, T, E int64
	_, _ = aO, aQ
	k = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	e = l1
	l = l2
	F = k
	v = k
	G = k
	T = 0
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	i = k
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	w = F
	x = G
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	y = l
	n = w
	z = x
	E = T
l:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(i == K) != 0 {
		goto m
	}
	g = y
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	b = n
	A = v
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	j = A
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	aF = m.G1
	if aF == 0 {
		goto a
	}
c:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	o = c
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	p = o
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = p
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	Q = B
D:
	R = Q
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	C = R
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
a:
	aW = m.G1
	if aW == 0 {
		goto I
	}
	S = b
J:
	D = S
d:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Z
	e = ae
	l = aa
	F = ab
	v = ac
	G = ad
	T = a7
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 32
	m.StepsLeft = d
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = al
	goto h
i:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	w = 0
	x = base.B2i32(l <= an)
	goto j
k:
	if x != 0 {
		D = w
		goto d
	}
	H = 7
	I = (l + H) & -8
	J = I << 2
	y = J
	n = H
	z = I
	E = base.I64_extend_i32_u(J)
	goto l
m:
	m.StepsLeft = d - 1
	aq = Fn1684(m, c, E)
	a = m.M
	d = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		q = c
		r = y
		s = n
		t = v
		u = 0
		goto b
	}
	g = aq
	goto n
o:
	if g == 0 {
		D = n
		goto d
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	L = at << 2
	if L != 0 {
		goto L
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b = N
	A = base.B2i32(N == e+60)
	goto p
L:
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, g, au, L)
	goto M
q:
	if A != 0 {
		goto a
	}
	j = base.B2i32(c == 0)
	goto r
s:
	if j != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ax) <= uint32(b) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ay) <= uint32(b) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(b) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = aB
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = b
		goto a
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aC == 0 {
		goto c
	}
	goto t
O:
	az = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = b
	goto a
u:
	m.StepsLeft = d - 1
	Fn1663(m, c, b)
	a = m.M
	d = m.StepsLeft
	O = 1
	aE = m.G1
	if aE == O {
		q = c
		r = g
		s = b
		t = j
		u = O
		goto b
	}
	goto v
w:
	if b == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	o = base.B2i32(aH == 0)
	goto x
y:
	if o != 0 {
		R = o
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	p = aJ
	goto z
A:
	m.StepsLeft = d - 1
	aL = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		q = p
		r = g
		s = b
		t = j
		u = 2
		goto b
	}
	B = aL
	goto B
C:
	aO = 18699368
	aP = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aP - B
	aQ = 18699404
	aR = *(*int32)(unsafe.Add(a, _consts[24]))
	P = aR - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = P
	Q = P
	goto D
F:
	aT = *(*int32)(unsafe.Add(a, _consts[25]))
	C = aT
	goto G
H:
	m.StepsLeft = d - 1
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		q = C
		r = g
		s = b
		t = j
		u = 3
		goto b
	}
	goto a
I:
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g
	S = 0
	goto J
K:
	m.StepsLeft = d
	return D
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, aG, l, n, o int32
	var I, J, v, aH, aI, aJ, aK, aL, aM, aN, w, aO, K, L, b, p int32
	var aP, N, aQ, aR, x, aS, aT, aU, aV, aW, c, aX, aY, q, y, aZ int32
	var a0, O, a1, a2, e, r, s, P, a3, a4, a5, Q, R, a6, S, T int32
	var a7, U, a8, a9, ba, bb, bc, V, W, bd, be, bf, X, z, Y, Z int32
	var aa, ab, A, B, ac, ad, g, ae, bg, t, bh, af, bi, bj, bk, bl int32
	var bm, j, u, ag, bn, C, bo, bp, bq, br, bs, bt, bu, ah, bv, D int32
	var E, ai, F, aj, bw, ak, bx, by, bz, al, am, an, G, bA, H, bB int32
	var bC, ao, ap, aq, ar, as, bD, bE, bF, bG, bH, bI, h, bJ, bK, bL int32
	var i, at, au, bM, bN int64
	var bO, av float64
	k = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	l = l0
	n = l1
	o = l2
	I = k
	J = k
	v = k
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	w = k
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	b = I
	p = J
j:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(w == N) != 0 {
		goto k
	}
	x = n
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	al = x
	am = o
	an = p
	G = v
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(w == 1) != 0 {
		goto o
	}
c:
	bC = m.G1
	if bC == 0 {
		goto p
	}
q:
	m.StepsLeft = d
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = aB
	n = aG
	o = aC
	I = aD
	J = aE
	v = aF
	goto f
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = d
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = aN
	goto h
i:
	K = m.G0
	L = K + -64
	m.G0 = L
	b = L
	p = K + -48
	goto j
k:
	m.StepsLeft = d - 1
	aQ = Fn2712(m, l, n, o, p)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ao = n
		ap = o
		aq = p
		ar = v
		as = 0
		goto d
	}
	x = aQ
	goto l
m:
	if x != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if aT != 0 {
		goto r
	}
	c = b + 16
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aY == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(O-10000) < 4294952583 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = a1
	r = O
	s = a2
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if P&1 == 0 {
		goto u
	}
t:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(a3)
v:
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	X = bf & -2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(X)
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bN = base.I64_rem_s(bM+43200000, int64(86400000))
	z = base.I32_wrap_i64(bN)
	Y = base.I32_div_s(z, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = 60000
	aa = base.I32_div_s(z, Z)
	ab = base.I32_rem_s(base.I32_extend16_s(aa), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_div(base.F64_convert_i32_s(z-aa*Z), float64(1000))
	A = Y
	B = ab
	ac = X
w:
	ad = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	g = 10
	ae = base.I32_div_s(B, g)
	bg = base.I32_rem_s(ae, g)
	t = 48
	bh = bg + t
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bh)
	af = base.I32_div_s(A, g)
	bi = base.I32_rem_s(af, g)
	bj = bi + t
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	bk = B - ae*g + t
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bk)
	bl = A - af*g + t
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bl)
	av = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if ac&4 != 0 {
		goto x
	}
	ah = base.I32_trunc_sat_f64_s(av)
	bv = base.I32_div_s(ah, int32(10))
	D = ah
	E = 0
	ai = 8
	F = bv
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(E)
	aj = 10
	bw = base.I32_rem_s(D, aj)
	ak = 48
	bx = bw + ak
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bx)
	by = base.I32_rem_s(F, aj)
	bz = by + ak
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bz)
	al = D
	am = F
	an = E
	G = ai
	goto n
r:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = aW
	B = aV
	ac = aU
	goto w
a:
	goto v
u:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(a4)
	a5 = base.B2i32(e < 3)
	if e < 3 {
		goto z
	}
	Q = e
A:
	R = 306001
	a6 = base.I32_div_s(Q*R+R, int32(10000))
	S = r - a5
	T = 100
	a7 = base.I32_div_u_s(S*36525+172251900, T)
	U = (S + 4800) & 65535
	a8 = base.I32_div_u_s(U, T)
	a9 = base.I32_div_u_s(U, int32(400))
	at = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(s+a6+a7-a8+a9+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ba == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+32))
	au = base.I64_extend_i32_s(bb*60000+bc*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bO, float64(1000)), float64(0.5))) + at)
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if V == 0 {
		goto a
	}
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bd = P&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(c))) = au - base.I64_extend_i32_s(V*60000)
	goto a
s:
	q = 1
	y = 2000
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if aZ == 0 {
		e = q
		r = y
		s = q
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a0 != 24 {
		e = q
		r = y
		s = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	e = q
	r = y
	s = 2
	goto b
z:
	Q = e + 12
	goto A
x:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bm)
	j = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(av, float64(1000)), float64(0.5)))
	u = 10
	ag = base.I32_div_s(j, u)
	bn = base.I32_rem_s(ag, u)
	C = 48
	bo = bn + C
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bo)
	bp = base.I32_div_s(j, int32(100))
	bq = base.I32_rem_s(bp, u)
	br = bq + C
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(br)
	bs = j - ag*u + C
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bs)
	bt = base.I32_div_s(j, int32(1000))
	bu = base.I32_div_s(j, int32(10000))
	D = bt
	E = 46
	ai = 12
	F = bu
	goto y
o:
	H = 1
	m.StepsLeft = d - 1
	Fn1800(m, l, b, G, H, -1)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == H {
		ao = al
		ap = am
		aq = an
		ar = G
		as = H
		goto d
	}
	goto c
p:
	m.G0 = b - -64
	goto q
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ap, aq, ar, as, at, e, au, av, aw, ax, ay, az, aA, aB, aC int32
	var h, c, I, J, K, L, Q, R, i, aD, aE, aF, aG, aH, aI, aJ int32
	var j, aK, aL, S, aM, g, o, aN, T, U, V, aO, aP, p, aQ, aR int32
	var aS, W, aT, q, aU, aV, aW, aX, A, aY, X, Y, aZ, a0, B, a1 int32
	var C, a2, Z, D, a3, N, k, aa, ab, ac, ad, O, ae, af, ag, P int32
	var ah, ai, a4, r, aj, a5, s, t, a6, ak, a7, a8, a9, E, ba, bb int32
	var F, bc, al, G, bd, be, bf, d, bg, am, an, bh, ao, u, bi, v int32
	var w, x, y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	var bs, l, H, z int64
	n = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	h = l0
	c = l1
	I = l2
	J = l3
	K = l4
	L = n
	Q = n
	R = n
	i = n
	l = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	j = n
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	g = Q
	o = R
k:
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(j == T) != 0 {
		goto l
	}
	p = L
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
o:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	q = p
q:
	aU = m.G1
	if aU|q == 0 {
		goto r
	}
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	A = q
t:
	aY = m.G1
	if A != 0 {
		goto u
	}
	X = 1
v:
	if X == 0 {
		u = A
		goto b
	}
	Y = A
w:
	aZ = m.G1
	if aZ == 0 {
		goto x
	}
	s = Y
	t = g
y:
	a6 = m.G1
	if s != 0 {
		goto z
	}
	ak = 1
A:
	if ak == 0 {
		F = s
		goto e
	}
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	E = s
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	F = E
e:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	G = i
	H = l
F:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	d = t
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	ao = F
J:
	u = ao
b:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 44
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bs = *(*int64)(unsafe.Add(a, uint32(e)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = au
	c = aC
	I = av
	J = aw
	K = ax
	L = ay
	Q = az
	R = aA
	i = aB
	l = bs
	goto g
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 44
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
	S = aL - 16
	m.G0 = S
	aM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	g = aM
	o = S
	goto k
l:
	U = 1
	V = 0
	m.StepsLeft = b - 1
	aO = Fn1896(m, g, c, -1, U, V)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == U {
		v = L
		w = g
		x = i
		z = l
		y = V
		goto a
	}
	p = aO
	goto m
n:
	if p != 0 {
		Y = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	goto o
p:
	m.StepsLeft = b - 1
	aS = Fn1689(m, 16819710, o)
	a = m.M
	b = m.StepsLeft
	W = 1
	aT = m.G1
	if aT == W {
		v = p
		w = g
		x = i
		z = l
		y = W
		goto a
	}
	q = aS
	goto q
r:
	u = 7
	goto b
s:
	m.StepsLeft = b - 1
	aW = Fn1895(m, g, c, -1, q)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		v = q
		w = g
		x = i
		z = l
		y = 2
		goto a
	}
	A = aW
	goto t
u:
	X = aY
	goto v
x:
	if c&3 == 0 {
		k = c
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 == 0 {
		goto L
	}
	B = c + 1
	if B&3 == 0 {
		k = B
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a1 == 0 {
		r = B
		goto d
	}
	C = c + 2
	if C&3 == 0 {
		k = C
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a2 == 0 {
		r = C
		goto d
	}
	Z = 3
	D = c + Z
	if D&Z == 0 {
		k = D
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a3 == 0 {
		r = D
		goto d
	}
	N = c + 4
	if N&3 != 0 {
		r = N
		goto d
	}
	k = N
c:
	aa = k - 5
	ab = k - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	O = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = O
		goto M
	}
	ag = ad
	P = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if a4 != 0 {
		ag = ai
		P = P + ah
		goto N
	}
	r = ai
d:
	aj = r - c
O:
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	s = a5
	t = aj
	goto y
L:
	aj = 0
	goto O
z:
	ak = a6
	goto A
B:
	m.StepsLeft = b - 1
	a8 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		v = s
		w = t
		x = i
		z = l
		y = 3
		goto a
	}
	E = a8
	goto C
D:
	bb = base.B2i32(E == 0)
	if E == 0 {
		F = bb
		goto e
	}
	u = 7
	goto b
E:
	al = t + 1
	G = al
	H = base.I64_extend_i32_u(al) + 24
	goto F
G:
	m.StepsLeft = b - 1
	be = Fn1669(m, H)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		v = F
		w = t
		x = G
		z = H
		y = 4
		goto a
	}
	d = be
	goto H
I:
	if d == 0 {
		goto P
	}
	am = base.I32_wrap_i64(H)
	if am != 0 {
		goto Q
	}
R:
	an = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	if G != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	ao = 0
	goto J
P:
	u = 7
	goto b
Q:
	base.MemoryFill(m, d, int32(0), am)
	goto R
S:
	base.MemoryCopy(m, an, c, G)
	goto T
K:
	m.G0 = o + 16
	m.StepsLeft = b
	return u
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, w, f, J int32
	var ab, ac, l, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW, K, ad, j int32
	var x, c, aX, aY, y, aZ, a0, z, a1, ae, a2, a3, L, a4, a5, af int32
	var a6, a7, ag, ah, ai, aj, N, a8, a9, A, ba, ak, bb, al, am, bc int32
	var bd, be, B, n, o, bf, an, bg, bh, bi, O, bj, ao, P, bk, Q int32
	var C, bl, bm, bn, ap, R, g, bo, bp, aq, bq, br, S, bs, T, bt int32
	var bu, bv, bw, bx, D, by, bz, bA, d, ar, as, bB, bC, bD, bE, bF int32
	var bG, bH, E, bI, at, p, F, bJ, au, bK, av, bL, bM, U, bN, V int32
	var bO, bP, aw, bQ, ax, e, bR, bS, bT, ay, bU, bV, bW, bX, bY, az int32
	var aA, bZ, b0, b1, W, X, b2, b3, b4, b5, b6, b7, G, b8, b9, ca int32
	var Y, cb, Z, cc, H, cd, ce, aB, aa, cf, q, r, s, t, u, cg int32
	var ch, ci, cj, ck, cl, k, cm, cn, co int32
	var cp, aC, cq, I int64
	_, _ = a5, a6
	v = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	w = l0
	f = l1
	J = l2
	ab = v
	ac = v
	l = v
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	i = v
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	j = J
	x = ab
	c = ac
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	y = x
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	z = y
o:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(i == ae) != 0 {
		goto p
	}
	L = z
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	ah = L
	ai = l
s:
	aj = ah
	N = ai
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	A = aj
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
x:
	al = A
	am = N
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = j
	n = al
	o = am
A:
	bf = m.G1
	if o != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	P = o
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	C = B
G:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	R = f
	g = C
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	S = R
M:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	Z = g
O:
	cc = m.G1
	if cc == 0 {
		aa = Z
		goto e
	}
	H = Z
b:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	aB = H
Q:
	aa = aB
e:
	cf = m.G1
	if cf == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = aI
	f = aN
	J = aJ
	ab = aL
	ac = aK
	l = aM
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = u
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto i
j:
	aW = m.G0
	K = aW - 112
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = ad
	x = base.B2i32(ad == 0)
	c = K
	goto k
l:
	if x != 0 {
		al = x
		am = l
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, _consts[21]))
	y = base.B2i32(aY == 0)
	goto m
n:
	if y != 0 {
		aj = y
		N = l
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	z = a0
	goto o
p:
	m.StepsLeft = b - 1
	a2 = m.T0[z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		q = f
		r = j
		s = z
		t = l
		u = 0
		goto a
	}
	L = a2
	goto q
r:
	a5 = 18699368
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = af - L
	a6 = 18699404
	a7 = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = a7 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ag
	ah = ag
	ai = af
	goto s
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[25]))
	A = a9
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bb = m.G1
	if bb == ak {
		q = f
		r = j
		s = A
		t = N
		u = ak
		goto a
	}
	goto x
z:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	B = 0
	n = bd
	o = be
	goto A
B:
	an = bf
	goto C
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto T
	}
	O = o
U:
	bj = m.G1
	if O != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		aa = B
		goto e
	}
	P = O
	goto E
T:
	m.StepsLeft = b - 1
	bh = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		q = f
		r = B
		s = n
		t = o
		u = 2
		goto a
	}
	O = bh
	goto U
V:
	ao = bj
	goto W
F:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	C = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	Fn1673(m, C, f, n)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = f
		r = C
		s = n
		t = P
		u = 3
		goto a
	}
	goto I
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = base.B2i32(ap == 0)
	g = ap
	goto K
L:
	if R != 0 {
		H = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(g+bp))) = uint8(aq)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bq == aq {
		H = g
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if br&4 != 0 {
		H = g
		goto b
	}
	S = c + 8
	goto M
N:
	T = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	d = S
	ar = T
	as = T
	aC = 0
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	E = T
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	p = ar
	F = as
	I = aC
ac:
	bJ = m.G1
	if F != 0 {
		goto ad
	}
	au = 1
ae:
	if au != 0 {
		goto af
	}
	V = p
ag:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(E == 1) != 0 {
		goto ah
	}
	ax = V
ai:
	e = ax
aj:
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto ak
	}
	if e != 0 {
		goto al
	}
	bX = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = base.B2i32(bY == 0)
am:
	if az != 0 {
		goto an
	}
	aA = 1
ao:
	if aA != 0 {
		goto ap
	}
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		q = S
		r = g
		s = n
		t = P
		u = 4
		goto a
	}
	Z = Y
	goto O
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(D)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = by
	ar = bA
	as = bz
	aC = cp
	goto Y
d:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = I
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	Y = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	E = bH
	goto aa
ab:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	p = at
	F = base.B2i32(at == 0)
	I = cq + 1
	goto ac
ad:
	au = bJ
	goto ae
af:
	bK = m.G1
	av = 0
	if base.B2i32(bK == av)|base.B2i32(E == av) != 0 {
		goto as
	}
	U = p
at:
	bN = m.G1
	if bN == 0 {
		e = U
		goto aj
	}
	V = U
	goto ag
as:
	m.StepsLeft = b - 1
	bL = Fn1684(m, p, I)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		W = p
		X = 0
		goto d
	}
	U = bL
	goto at
ah:
	m.StepsLeft = b - 1
	bP = Fn1669(m, I)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bQ = m.G1
	if bQ == aw {
		W = V
		X = aw
		goto d
	}
	ax = bP
	goto ai
ak:
	az = F
	goto am
al:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = bT + 1
	if ay != 0 {
		goto au
	}
av:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bW = bV | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Y = e
	goto c
au:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, e, bU, ay)
	goto av
an:
	aA = bR
	goto ao
ap:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(E == 2) != 0 {
		goto aw
	}
ax:
	goto aq
aw:
	m.StepsLeft = b - 1
	Fn1680(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		W = e
		X = 2
		goto d
	}
	goto ax
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Y = e
	goto c
P:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = ce
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	m.G0 = c + 112
	goto S
}
func Fn2842(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, c, S, T int32
	var U, V, W, az, aA, aB, aC, aD, aE, aF, j, aG, aH, g, aI, aJ int32
	var N, d, l, A, B, n, aK, X, aL, aM, aN, C, Y, D, o, Z int32
	var aa, aO, aP, p, q, aQ, ab, aR, aS, ac, O, ad, ae, af, ag, E int32
	var F, aT, aU, aV, G, e, aW, aX, aY, k, H, aZ, a0, a1, a2, ah int32
	var ai, I, a3, P, a4, a5, J, a6, a7, K, a8, a9, ba, Q, bb, bc int32
	var bd, be, bf, aj, ak, al, bg, bh, R, bi, bj, bk, r, s, t, u int32
	var v, w, bl, bm, bn, bo, bp, bq, h, br, bs, bt int32
	var bu, am, bv, x, an, bw, y, L, z int64
	_, _ = bc, be
	i = 0
	ao = m.G1
	if ao == 2 {
		goto c
	}
	c = l0
	S = i
	T = i
	U = i
	V = i
	W = i
	am = 0
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	j = i
f:
	aG = m.G1
	if aG == 0 {
		goto g
	}
	d = S
	l = T
	A = U
	B = V
	n = W
	x = am
h:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(j == X) != 0 {
		goto i
	}
j:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto k
	}
	C = base.B2i32(l <= 0)
l:
	if C != 0 {
		goto m
	}
	Y = 1
n:
	if Y != 0 {
		goto o
	}
	af = l
	ag = A
	E = C
	F = n
	L = x
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	G = af
	e = ag
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	k = c
	H = G
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	ah = H
x:
	ai = k
	I = ah
y:
	a3 = m.G1
	if a3 != 0 {
		goto z
	}
	P = base.B2i32(e == 0)
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
	J = P
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	K = J
E:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	Q = K
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
	ak = Q
I:
	al = ak
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	R = al
L:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
b:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 32
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int64)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = at
	S = ay
	T = au
	U = av
	V = aw
	W = ax
	am = bu
	goto d
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = w
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = z
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 32
	m.StepsLeft = b
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	j = aF
	goto f
g:
	aH = m.G0
	g = aH - 32
	m.G0 = g
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	N = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	bv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	d = g
	l = aJ
	A = N
	B = g + 12
	n = g + 16
	x = bv
	goto h
i:
	m.StepsLeft = b - 1
	Fn2822(m, B, n, x)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		r = c
		s = l
		t = A
		u = B
		v = n
		z = x
		w = 0
		goto a
	}
	goto j
k:
	C = B
	goto l
m:
	Y = aM
	goto n
o:
	D = l
	o = A
	Z = C
	aa = n
	an = x
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if aO == 0 {
		goto P
	}
	p = Z
	q = aa
	y = an
Q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto R
	}
S:
	aS = m.G1
	if aS == 0 {
		goto T
	}
	ad = D
	ae = o
U:
	af = ad
	ag = ae
	E = p
	F = q
	L = y
	goto p
P:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bw = *(*int64)(unsafe.Add(a, uint32(aP+o)))
	p = d + 12
	q = d + 16
	y = bw
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2822(m, p, q, y)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aR = m.G1
	if aR == ab {
		r = c
		s = D
		t = o
		u = p
		v = q
		z = y
		w = ab
		goto a
	}
	goto S
T:
	ac = o + 8
	O = D - 1
	if O != 0 {
		D = O
		o = ac
		Z = p
		aa = q
		an = y
		goto O
	}
	ad = O
	ae = ac
	goto U
q:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = aV
	e = aU
	goto r
s:
	if G != 0 {
		ai = c
		I = G
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aY
	H = aX
	goto t
u:
	m.StepsLeft = b - 1
	Fn2872(m, k, 1, e, H)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		r = k
		s = H
		t = e
		u = E
		v = F
		z = L
		w = 2
		goto a
	}
	goto v
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	ah = a2
	goto x
z:
	P = ai
	goto A
B:
	if P != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
	J = base.B2i32(a5 == 0)
	goto C
D:
	if J != 0 {
		al = J
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
	K = a7
	goto E
F:
	m.StepsLeft = b - 1
	a9 = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		r = K
		s = I
		t = e
		u = E
		v = F
		z = L
		w = 3
		goto a
	}
	Q = a9
	goto G
H:
	bc = 18699368
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bd - Q
	be = 18699404
	bf = *(*int32)(unsafe.Add(a, _consts[24]))
	aj = bf - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aj
	ak = aj
	goto I
K:
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	R = bh
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		r = R
		s = I
		t = e
		u = E
		v = F
		z = L
		w = 4
		goto a
	}
	goto b
N:
	m.G0 = d + 32
	m.StepsLeft = b
	return I
}
func Fn3002(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, U, V, W, X, Y, s, Z, aa, ab, ac, ad, c, f, F, G int32
	var H, ae, af, ag, ah, ai, aj, ak, n, al, am, I, an, A, i, g int32
	var ao, B, J, d, K, L, ap, t, aq, N, ar, as, at, O, au, av int32
	var aw, j, ax, ay, az, aA, aB, aC, aD, C, aE, aF, D, aG, P, aH int32
	var aI, Q, aJ, h, e, o, k, aK, aL, R, p, aM, q, r, S, E int32
	var aN, T, aO, aP, u, v, w, x, y, aQ, aR, aS, aT, aU, aV, z int32
	var aW, aX, aY int32
	l = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	c = l0
	f = l1
	F = l
	G = l
	H = l
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	n = l
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	A = F
	i = G
	g = H
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	d = A
	K = l
	L = l
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	t = i
o:
	aq = m.G1
	N = 0
	if base.B2i32(aq == N)|base.B2i32(n == N) != 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		goto r
	}
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	j = t
e:
	ax = m.G1
	if ax == 0 {
		goto w
	}
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	C = f
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	D = c
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
	Q = D
D:
	aJ = m.G1
	if aJ == 0 {
		goto d
	}
	h = Q
	e = C
	o = d
	k = j
a:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	S = e
	E = k
F:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
d:
	aP = m.G1
	if aP == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = Z
	f = aa
	F = ad
	G = ab
	H = ac
	goto g
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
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
	am = m.G0
	I = am - 32
	m.G0 = I
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	A = base.B2i32(f != 1)
	i = an
	g = I
	goto k
l:
	if A != 0 {
		h = c
		e = f
		o = A
		k = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B == 0 {
		h = c
		e = f
		o = B
		k = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(B)+93)))
	d = B
	K = J - 109
	L = J
	goto m
n:
	switch K {
	case 0, 9:
		j = i
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto J
	default:
	}
	if L == 186 {
		j = i
		goto e
	}
J:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16895168
	t = g + 16
	goto o
p:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16826349, t)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		u = c
		v = f
		w = d
		x = t
		y = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(g))) = 16871545
	goto s
t:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, g)
	a = m.M
	b = m.StepsLeft
	O = 1
	au = m.G1
	if au == O {
		u = c
		v = f
		w = d
		x = t
		y = O
		goto b
	}
	goto u
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	h = c
	e = f
	o = d
	k = aw
	goto a
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if ay != 0 {
		h = c
		e = f
		o = d
		k = j
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if az&aA != 1 {
		h = c
		e = f
		o = d
		k = j
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	aC = Fn1735(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = c
		v = f
		w = d
		x = j
		y = 2
		goto b
	}
	C = aC
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	D = aF
	goto B
C:
	P = 1
	m.StepsLeft = b - 1
	aH = Fn1729(m, D, C, -1, P, -1)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == P {
		u = D
		v = C
		w = d
		x = j
		y = 3
		goto b
	}
	Q = aH
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aL&1 == 0 {
		goto d
	}
	switch e - 100 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if e == 516 {
		q = e
		r = 16927128
		goto c
	}
	R = 16824291
	p = e & 255
	if 28 < uint32(p) {
		q = p
		r = R
		goto c
	}
	if int32(1)<<(uint(p)%32)&21037060 != 0 {
		q = p
		r = R
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[32])))
	q = p
	r = aM
c:
	S = q
	E = r
	goto F
L:
	q = e
	r = 16881505
	goto c
K:
	q = e
	r = 16881483
	goto c
G:
	T = 1
	m.StepsLeft = b - 1
	Fn1800(m, h, E, -1, T, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == T {
		u = h
		v = S
		w = o
		x = E
		y = 4
		goto b
	}
	goto d
H:
	m.G0 = g + 32
	goto I
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, at, au, av, aw, ax, b, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, f, g, w, F, G, H, I, J, K, L, N, aJ, aK, aL int32
	var aM, aN, aO, aP, O, aQ, P, Q, x, R, h, aR, S, aS, l, T int32
	var aT, n, aU, y, U, V, W, X, Y, o, p, q, z, i, Z, aa int32
	var j, aV, ab, ac, aW, ad, aX, ae, aY, af, ag, ah, aZ, ai, a0, aj int32
	var a1, ak, r, A, a2, al, a3, a4, a5, a6, a7, s, a8, a9, ba, bb int32
	var t, B, C, D, bc, bd, be, bf, bg, bh, bi, bj, am, an, bk, bl int32
	var ao, bm, bn, bo, bp, bq, br, bs, u, bt, bu, bv, ap, bw, k, bx int32
	var by, E, aq, ar, bz, as, v, bA, bB, bC, bD, bE, bF, bG, c, bH int32
	var bI, bJ int32
	e = 0
	at = m.G1
	if at == 2 {
		goto c
	}
	f = l0
	g = l1
	w = l2
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
d:
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	O = e
f:
	aQ = m.G1
	if aQ == 0 {
		goto g
	}
	x = w
	R = F
	h = I
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	W = x
	X = R
	Y = H
	o = J
	p = K
	q = L
	z = N
j:
	i = W
	Z = X
	aa = G
	j = Y
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = Z
	A = aa
m:
	a2 = m.G1
	al = 0
	if base.B2i32(a2 == al)|base.B2i32(O == al) != 0 {
		goto n
	}
	k = r
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	ar = k
q:
	bz = m.G1
	if bz != 0 {
		goto r
	}
	as = 10
s:
	v = as
a:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 44
	ax = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = ay
	g = aI
	w = az
	F = aA
	G = aB
	H = aC
	I = aD
	J = aE
	K = aF
	L = aG
	N = aH
	goto d
u:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 44
	m.StepsLeft = d
	return 0
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto f
g:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	x = base.B2i32(w == 0)
	R = P
	h = Q
	goto h
i:
	if x == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&8192 != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	l = aS
x:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T&8192 != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	n = aT
z:
	aU = base.B2i32(l < n)
	if l < n {
		goto A
	}
	y = n
B:
	if y <= 0 {
		goto C
	}
	U = 12
	V = 0
	W = V
	X = aU
	Y = V
	o = g + U
	p = f + U
	q = y
	z = f + 20
	goto j
v:
	v = 10
	goto a
w:
	l = int32(uint32(S)>>15) & 127
	goto x
y:
	n = int32(uint32(T)>>15) & 127
	goto z
A:
	y = l
	goto B
C:
	v = 10
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = ab & 8192
	if ac != 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = aW
E:
	if i < ad {
		goto F
	}
	af = 2
G:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag & 8192
	if ah != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = aZ
I:
	if i < ai {
		goto J
	}
	ak = 2
K:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	r = af
	A = h + 12
	goto m
D:
	ad = int32(uint32(ab)>>15) & 127
	goto E
F:
	if ac != 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = aX
M:
	aY = *(*int32)(unsafe.Add(a, uint32(ae+j)))
	af = aY
	goto G
L:
	ae = p
	goto M
H:
	ai = int32(uint32(ag)>>15) & 127
	goto I
J:
	if ah != 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aj = a0
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(aj+j)))
	ak = a1
	goto K
N:
	aj = o
	goto O
n:
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	t = r
	B = 135
	C = 1
	D = A
Q:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto R
	}
	am = 0
S:
	if base.B2i32(bc == 0)|base.B2i32(am == 0) != 0 {
		goto T
	}
	ao = t
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		goto u
	}
	k = ap
	goto o
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a8
	B = a9
	C = ba
	D = bb
	goto Q
W:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ap = 0
	goto b
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	am = bj
	goto S
T:
	an = 1
	m.StepsLeft = d - 1
	bk = Fn8649(m, t, B, C, D, an)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == an {
		goto W
	}
	ao = bk
	goto U
V:
	ap = ao
	goto b
p:
	by = base.B2i32(k != 1)
	if k != 1 {
		v = k
		goto a
	}
	E = i + 1
	aq = base.B2i32(q != E)
	if q != E {
		i = E
		Z = aq
		aa = by
		j = j + 4
		goto k
	}
	ar = aq
	goto q
r:
	as = ar
	goto s
t:
	m.G0 = h + 16
	m.StepsLeft = d
	return v
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, aB, aC, aD, aE, aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, f, g, p, G, H, I, J, K, L, N, O, P int32
	var Q, aT, aU, aV, aW, aX, aY, aZ, R, a0, S, T, a1, w, a2, a3 int32
	var U, a4, x, V, W, X, Y, Z, aa, ab, q, r, y, s, h, t int32
	var i, ac, j, ad, ae, a5, af, ag, z, k, l, a6, n, a7, ah, a8 int32
	var a9, A, ba, ai, aj, bb, o, ak, B, al, am, bc, an, bd, be, ao int32
	var bf, ap, aq, ar, as, at, au, C, av, u, aw, ax, bg, D, ay, E int32
	var bh, az, v, bi, aA, F, bj, bk, bl, bm, bn, bo, bp, c, bq, br int32
	var bs int32
	d = 0
	aB = m.G1
	if aB == 2 {
		goto c
	}
	f = l0
	g = l1
	p = l2
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
d:
	aT = m.G1
	if aT == 2 {
		goto e
	}
	R = d
f:
	a0 = m.G1
	if a0 == 0 {
		goto g
	}
	X = p
	Y = G
	Z = H
	aa = I
	ab = K
	q = L
	r = P
	y = Q
h:
	s = X
	h = Y
	t = Z
	i = aa
	ac = J
	j = ab
	ad = N
	ae = O
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	z = ac
	k = ad
	l = ae
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	n = s
m:
	a7 = m.G1
	ah = 0
	if base.B2i32(a7 == ah)|base.B2i32(R == ah) != 0 {
		goto n
	}
	A = h
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	aq = n
	ar = A
	as = t
	at = k
	au = l
q:
	C = aq
	av = ar
	u = as
	aw = at
	ax = au
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	az = C
t:
	v = az
a:
	bi = m.G1
	if bi != 0 {
		goto u
	}
	aA = 6
v:
	F = aA
b:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 52
	aF = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = aG
	g = aS
	p = aH
	G = aI
	H = aJ
	I = aK
	J = aL
	K = aM
	L = aN
	N = aO
	O = aP
	P = aQ
	Q = aR
	goto d
x:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 52
	m.StepsLeft = e
	return 0
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = aZ
	goto f
g:
	if p != 0 {
		v = p
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = S & 8192
	if T != 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = a1
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a2&32 != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	U = a3
B:
	if T != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = a4
D:
	if x <= 0 {
		v = w
		goto a
	}
	V = 12
	W = 0
	X = w
	Y = U
	Z = x
	aa = W
	ab = W
	q = g + V
	r = f + V
	y = f + 20
	goto h
y:
	w = f + 12
	goto z
A:
	U = g + 12
	goto B
C:
	x = int32(uint32(S)>>15) & 127
	goto D
j:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	z = af
	k = ag
	l = base.B2i32(af == ag)
	goto k
l:
	if l != 0 {
		C = s
		av = h
		u = t
		aw = k
		ax = l
		goto r
	}
	n = 0
	goto m
n:
	m.StepsLeft = e - 1
	a8 = Fn3123(m, z, k)
	a = m.M
	e = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto x
	}
	A = a8
	goto o
p:
	if A == 0 {
		F = n
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = ai & 8192
	if aj != 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	o = bb
F:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	B = ak & 8192
	al = 0
	am = base.B2i32(B == al)
	if am == al {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bc
H:
	if an != o {
		F = n
		goto b
	}
	bd = base.B2i32(o < j)
	if o < j {
		v = bd
		goto a
	}
	if aj == 0 {
		goto I
	}
	ao = r
J:
	if B != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ap = bf
L:
	aq = ao + i
	ar = ap + i
	as = o
	at = B
	au = am
	goto q
E:
	o = int32(uint32(ai)>>15) & 127
	goto F
G:
	an = int32(uint32(ak)>>15) & 127
	goto H
I:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = be
	goto J
K:
	ap = q
	goto L
s:
	D = 4
	ay = C + D
	E = j + 1
	bh = base.B2i32(E < u)
	if E < u {
		s = ay
		h = av + D
		t = u
		i = i + D
		ac = bh
		j = E
		ad = aw
		ae = ax
		goto i
	}
	az = ay
	goto t
u:
	aA = v
	goto v
w:
	m.StepsLeft = e
	return F
}
func Fn3561(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bz, bA, bB, bC, bD, R, bE, bF, h, az, bG, bH, bI, bJ, bK int32
	var bL, bM, k, bN, aA, aB, bO, aC, u, bP, aD, bQ, aE, bR, bS, bT int32
	var bU, bV, S, bW, bX, bY, c, v, aF, bZ, b0, b1, b2, b3, b4, b5 int32
	var T, b6, b7, w, b8, x, b9, aG, y, ca, U, i, aH, aI, aJ, aK int32
	var V, aL, aM, aN, W, aO, aP, cb, l, aQ, X, cc, aR, aS, cd, ce int32
	var e, cf, Y, cg, ch, ci, z, cj, aT, ck, cl, n, cm, aU, aV, aW int32
	var cn, co, cp, cq, cr, cs, Z, ct, cu, cv, aX, cw, aa, cx, d, cy int32
	var cz, cA, f, ab, cB, cC, ac, ad, aY, cD, aZ, a0, a1, ae, af, cE int32
	var ag, a2, A, a3, cF, a4, o, cG, a5, cH, a6, cI, cJ, cK, cL, cM int32
	var ah, cN, cO, ai, aj, cP, cQ, cR, cS, cT, cU, cV, cW, a7, ak, a8 int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, al, c5, c6, c7, a9, c8, c9, B int32
	var da, db, dc, dd, de, C, df, dg, dh, ba, bb, bc, di, dj, dk, dl int32
	var dm, dn, do, am, dp, dq, an, bd, dr, D, E, ao, ds, be, dt, du int32
	var g, dv, ap, dw, dx, dy, bf, dz, dA, bg, bh, bi, dB, dC, dD, dE int32
	var dF, dG, F, dH, dI, dJ, bj, dK, aq, dL, G, dM, H, dN, dO, dP int32
	var dQ, dR, p, dS, dT, dU, dV, dW, I, J, q, bk, bl, dX, dY, dZ int32
	var d0, d1, d2, d3, ar, d4, d5, as, bm, at, au, d6, bn, bo, d7, d8 int32
	var r, d9, av, ea, eb, bp, ec, ed, ee, bq, br, bs, bt, ef, eg, eh int32
	var ei, ej, ek, s, el, em, en, bu, eo, bv, ep, K, L, N, eq, er int32
	var es, et, eu, ev, aw, ew, ex, ey int32
	var ez, t, eA, eB, ax, eC, bw, bx, O, eD, ay, by, P float64
	var Q int64
	_ = cz
	j = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	h = l0
	az = j
	t = float64(0)
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	k = j
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	u = az
t:
	bP = m.G1
	aD = 0
	if u&base.B2i32(bP == aD) == aD {
		goto u
	}
	d = h
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	o = u
x:
	cG = m.G1
	a5 = 0
	if o&base.B2i32(cG == a5) == a5 {
		goto y
	}
	G = d
	by = t
z:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
	bv = G
B:
	ep = m.G1
	if ep == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ez = *(*float64)(unsafe.Add(a, uint32(R)+8))
	h = bE
	az = bF
	t = ez
	goto p
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = N
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = K
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = L
	*(*float64)(unsafe.Add(a, uint32(aw)+8)) = P
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	m.StepsLeft = b
	return 0
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto r
s:
	aA = 47
	m.StepsLeft = b - 1
	aB = Fn9834(m, h, aA)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bO == aA {
		goto D
	}
	aC = 0
E:
	u = base.B2i32(aC == 0)
	goto t
D:
	aC = aB
	goto E
u:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(k == aE) != 0 {
		goto F
	}
	aa = h
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	d = aa
	goto v
F:
	bR = m.G1
	if bR == 2 {
		goto I
	}
	c = h
	v = j
	aF = j
J:
	bZ = m.G1
	if bZ == 2 {
		goto K
	}
	T = j
L:
	b6 = m.G1
	if b6 == 0 {
		goto M
	}
	X = aF
N:
	cc = m.G1
	aR = 0
	if base.B2i32(cc == aR)|base.B2i32(T == aR) != 0 {
		goto O
	}
	e = c
P:
	cf = m.G1
	if cf != 0 {
		goto Q
	}
	Y = base.B2i32(e == 0)
R:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	z = e
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(T == 1) != 0 {
		goto U
	}
V:
	cl = m.G1
	if cl == 0 {
		goto W
	}
	n = z
b:
	cm = m.G1
	if cm == 0 {
		aX = n
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = m.G1
	if cw == 1 {
		K = h
		L = u
		P = t
		N = 0
		goto a
	}
	aa = aX
	goto G
I:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	bX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = bW
	v = bY
	aF = bX
	goto J
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	aX = 0
	goto g
K:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	T = b5
	goto L
M:
	if c&3 == 0 {
		i = c
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b7 == 0 {
		goto X
	}
	w = c + 1
	if w&3 == 0 {
		i = w
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b8 == 0 {
		l = w
		goto d
	}
	x = c + 2
	if x&3 == 0 {
		i = x
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b9 == 0 {
		l = x
		goto d
	}
	aG = 3
	y = c + aG
	if y&aG == 0 {
		i = y
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ca == 0 {
		l = y
		goto d
	}
	U = c + 4
	if U&3 != 0 {
		l = U
		goto d
	}
	i = U
c:
	aH = i - 5
	aI = i - 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	V = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = V
		goto Y
	}
	aN = aK
	W = V
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cb != 0 {
		aN = aP
		W = W + aO
		goto Z
	}
	l = aP
d:
	aQ = l - c
aa:
	X = aQ + c
	goto N
X:
	aQ = 0
	goto aa
O:
	aS = 1
	m.StepsLeft = b - 1
	cd = Fn6912(m, c, X, v, aS)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aS {
		aU = c
		aV = v
		aW = 0
		goto h
	}
	e = cd
	goto P
Q:
	Y = v
	goto R
S:
	if Y != 0 {
		n = e
		goto b
	}
	if e&3 != 0 {
		n = e
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if ch&31 != 4 {
		n = e
		goto b
	}
	eA = *(*float64)(unsafe.Add(a, uint32(e+12)))
	if base.F64_eq(eA, float64(0)) != 0 {
		n = e
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, _consts[33]))
	z = ci
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16777966, 0)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ck = m.G1
	if ck == aT {
		aU = z
		aV = Y
		aW = aT
		goto h
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b
	return aa
w:
	cz = 16928878
	cA = m.G0
	f = cA - 32
	m.G0 = f
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if ab != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	cC = Fn9834(m, d, base.I32_extend8_s(ab))
	a = m.M
	b = m.StepsLeft
	A = cC
f:
	m.G0 = f + 32
	a3 = A - d + d
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cF != 0 {
		goto ad
	}
	a4 = 0
ae:
	o = base.B2i32(a4 == 0)
	goto x
af:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	ac = 16928879
	ad = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = f + int32(uint32(ad)>>3)&28
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = int32(int64(cD) | int64(aZ<<(uint(ad)%32)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a0 != 0 {
		ac = ac + aZ
		ad = a0
		goto ag
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		A = d
		goto f
	}
	ae = d
	af = a1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(af)>>3)&28)))
	if int32(uint32(cE)>>(uint(af)%32))&1 != 0 {
		A = ae
		goto f
	}
	ag = ae + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a2 != 0 {
		ae = ag
		af = a2
		goto ah
	}
	A = ag
	goto f
ab:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cB != 0 {
		goto af
	}
	goto ac
ad:
	a4 = a3
	goto ae
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 1) != 0 {
		goto ai
	}
	O = t
aj:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	aq = d
al:
	dL = m.G1
	if dL == 0 {
		goto am
	}
	G = aq
	by = O
	goto z
ai:
	a6 = 0
	cI = m.G1
	if cI == 2 {
		goto an
	}
	ai = d
	aj = a6
	ax = float64(0)
ao:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	a7 = a6
aq:
	if base.B2i32(cP == 0)|base.B2i32(a7 == 0) != 0 {
		goto ar
	}
	bw = ax
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = 1
	c8 = m.G1
	if c8 == a9 {
		K = d
		L = o
		P = t
		N = a9
		goto a
	}
	O = bx
	goto aj
an:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	eB = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = cN
	aj = cO
	ax = eB
	goto ao
au:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ak
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*float64)(unsafe.Add(a, uint32(al)+8)) = ax
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	bx = float64(0)
	goto i
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a7 = cW
	goto aq
ar:
	ak = 0
	a8 = 1
	m.StepsLeft = b - 1
	eC = Fn6107(m, ai, ak, aj, a8, ak)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a8 {
		goto au
	}
	bw = eC
	goto as
at:
	bx = bw
	goto i
ak:
	B = 0
	da = m.G1
	if da == 2 {
		goto av
	}
	ay = O
	ba = B
	bb = B
	bc = B
aw:
	di = m.G1
	if di == 2 {
		goto ax
	}
	am = B
ay:
	dp = m.G1
	if dp == 0 {
		goto az
	}
	D = ba
	E = bb
	ao = bc
aA:
	ds = m.G1
	be = 0
	if base.B2i32(ds == be)|base.B2i32(am == be) != 0 {
		goto aB
	}
	g = D
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	ap = E
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
aG:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(am == 1) != 0 {
		goto aH
	}
e:
	dA = m.G1
	if dA == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G1
	if dK == 1 {
		K = d
		L = o
		P = O
		N = 2
		goto a
	}
	aq = bj
	goto al
av:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(de)))
	eD = *(*float64)(unsafe.Add(a, uint32(C)))
	df = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ay = eD
	ba = dh
	bb = df
	bc = dg
	goto aw
k:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bi
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*float64)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ao
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 20
	bj = 0
	goto j
ax:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	am = do
	goto ay
az:
	dq = m.G0
	an = dq - 16
	m.G0 = an
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bd
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
	D = bd
	E = dr
	ao = an
	goto aA
aB:
	m.StepsLeft = b - 1
	dt = Fn4462(m, D, E, 4, 20)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bg = D
		bh = E
		bi = 0
		goto k
	}
	g = dt
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = ay
	ap = base.B2i32(g == 0)
	goto aE
aF:
	if ap != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dx&8 != 0 {
		goto e
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8431(m, g)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dz = m.G1
	if dz == bf {
		bg = g
		bh = ap
		bi = bf
		goto k
	}
	goto e
aI:
	m.G0 = ao + 16
	bj = g
	goto j
am:
	m.StepsLeft = b
	return aq
A:
	H = 0
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	I = G
	J = 10
	q = H
	bk = H
	bl = H
aK:
	dX = m.G1
	if dX == 2 {
		goto aL
	}
	ar = H
aM:
	d4 = m.G1
	if d4 == 0 {
		goto aN
	}
	at = bk
	au = bl
aO:
	d6 = m.G1
	bn = 0
	if base.B2i32(d6 == bn)|base.B2i32(ar == bn) != 0 {
		goto aP
	}
	r = J
aQ:
	d9 = m.G1
	if d9 != 0 {
		goto aR
	}
	av = base.B2i32(q == 0)
aS:
	ea = m.G1
	if ea == 0 {
		goto aT
	}
aU:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ar == 1) != 0 {
		goto aV
	}
aW:
	ed = m.G1
	if ed == 0 {
		goto aX
	}
l:
	ee = m.G1
	if ee == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eo = m.G1
	if eo == 1 {
		K = G
		L = o
		P = by
		N = 3
		goto a
	}
	bv = bu
	goto B
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 20
	dR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	dT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = dS
	J = dW
	q = dT
	bk = dU
	bl = dV
	goto aK
n:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bt
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = au
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	bu = 0
	goto m
aL:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ar = d3
	goto aM
aN:
	d5 = m.G0
	as = d5 - 16
	m.G0 = as
	if q != 0 {
		goto aZ
	}
	bm = as + 12
a0:
	at = as
	au = bm
	goto aO
aZ:
	bm = 0
	goto a0
aP:
	bo = 0
	m.StepsLeft = b - 1
	d7 = Fn3281(m, I, -1, au, bo, J, 7)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		br = J
		bs = q
		bt = bo
		goto n
	}
	r = d7
	goto aQ
aR:
	av = q
	goto aS
aT:
	if av != 0 {
		goto l
	}
	if r != 2 {
		goto l
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4041(m, I)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ec = m.G1
	if ec == bp {
		br = r
		bs = av
		bt = bp
		goto n
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.G0 = at + 16
	if r == 2 {
		goto a1
	}
	bq = r
a2:
	bu = bq
	goto m
a1:
	bq = 1
	goto a2
C:
	m.StepsLeft = b
	return bv
}
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bS, bT, bU, bV, bW, g, bX, bY, bZ, b0, b1, b2, b3, l, h int32
	var aL, Y, aM, Z, F, b4, b5, b6, b7, b8, b9, ca, i, cb, aN, aO int32
	var aa, n, cc, aP, ab, cd, ce, cf, cg, ch, ac, ci, cj, ck, d, ad int32
	var aQ, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, aS, o, cu, aT, aU int32
	var cv, cw, e, cx, cy, cz, ae, aV, af, aW, aX, aY, aZ, a0, p, a1 int32
	var a2, a3, a4, cA, cB, cC, cD, cE, cF, ag, cG, cH, cI, a5, cJ, c int32
	var cK, a6, ah, cL, ai, a7, aj, a8, cM, G, cN, ak, cO, cP, a9, cQ int32
	var ba, cR, bb, cS, f, H, cT, cU, cV, cW, cX, cY, bc, cZ, c0, I int32
	var al, c1, c2, c3, c4, c5, c6, c7, c8, bd, c9, da, be, db, dc, dd int32
	var de, df, dg, dh, bf, di, dj, dk, bg, bh, dl, q, dm, dn, r, do int32
	var dp, dq, dr, ds, dt, bi, du, dv, J, am, dw, dx, dy, dz, dA, dB int32
	var dC, dD, bj, dE, dF, bk, dG, dH, dI, dJ, dK, dL, dM, bl, dN, dO int32
	var dP, bm, dQ, B, dR, bn, an, dS, K, dT, dU, dV, dW, dX, s, dY int32
	var dZ, d0, d1, d2, d3, ao, L, ap, C, aq, bo, d4, d5, d6, d7, d8 int32
	var d9, ea, ar, eb, ec, j, as, N, at, D, ed, bp, au, ee, bq, br int32
	var ef, eg, av, eh, bs, aw, ax, ei, ej, bt, ek, bu, el, bv, bw, bx int32
	var by, em, en, eo, ep, eq, er, t, es, et, eu, bz, ev, bA, ew, bB int32
	var ay, ex, az, bC, aA, bD, ey, O, ez, aB, eA, eB, bE, eC, bF, eD int32
	var aC, bG, aD, E, P, eE, eF, Q, eG, bH, eH, eI, eJ, eK, eL, bI int32
	var eM, eN, R, bJ, eO, eP, eQ, eR, eS, eT, eU, bK, eV, eW, S, T int32
	var eX, bL, eY, eZ, bM, e0, e1, e2, e3, e4, e5, e6, bN, e7, e8, e9 int32
	var bO, fa, aE, fb, bP, fc, aF, aG, fd, fe, ff, fg, fh, fi, U, fj int32
	var fk, fl, fm, aH, aI, aJ, aK, fn, fo, fp, fq, fr, fs, ft, fu, bQ int32
	var bR, fv, fw, fx, fy, fz, fA, fB, fC, fD, V, fE, fF, fG, fH, fI int32
	var u, v, w, x, y, z, A, fJ, fK, fL, fM, fN, fO, k, fP, fQ int32
	var fR int32
	var W int64
	_ = fv
	X = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	l = l0
	h = l1
	aL = l2
	Y = l3
	aM = l4
	Z = X
	F = X
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	i = X
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	aa = aL
	n = aM
r:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(i == aP) != 0 {
		goto s
	}
	c = aa
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	f = Y
	H = Z
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	q = H
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	r = F
z:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = h
B:
	dR = m.G1
	if dR == 0 {
		goto C
	}
	an = l
D:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	bA = an
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	aD = bA
	E = c
	P = f
H:
	eE = m.G1
	if eE == 0 {
		goto I
	}
	Q = aD
J:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aE = Q
L:
	fb = m.G1
	if fb == 0 {
		goto M
	}
	aF = aE
	aG = B
N:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
b:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bX
	h = b3
	aL = bY
	Y = bZ
	aM = b0
	Z = b1
	F = b2
	goto n
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = A
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 28
	m.StepsLeft = b
	return 0
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto p
q:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aa = aN
	n = aO
	goto r
s:
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto Q
	}
	d = 4
	ad = ab
	aQ = ab
R:
	cl = m.G1
	if cl == 2 {
		goto S
	}
	aR = ab
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	o = aQ
V:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(aR == aT) != 0 {
		goto W
	}
	e = ad
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		u = l
		v = h
		w = aa
		x = Y
		y = Z
		z = F
		A = 0
		goto a
	}
	c = a5
	goto t
Q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = ci
	ad = ck
	aQ = cj
	goto R
Z:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aU
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = o
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a5 = 0
	goto c
S:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto T
U:
	ct = m.G0
	aS = ct - 16
	m.G0 = aS
	o = aS
	goto V
W:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn3063(m, aU, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto Z
	}
	e = cv
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy&32 != 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ae = cz
ab:
	if d == 0 {
		goto d
	}
	aV = d & 7
	if aV == 0 {
		goto ac
	}
	af = ae
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	aX = af + 4
	aY = aW - 1
	if aY != 0 {
		af = aX
		aW = aY
		goto ad
	}
	aZ = aX
	a0 = d & -8
ae:
	if uint32(d) < 8 {
		goto d
	}
	p = aZ
	a1 = a0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = W
	*(*int64)(unsafe.Add(a, uint32(p+24))) = W
	*(*int64)(unsafe.Add(a, uint32(p+16))) = W
	a2 = 8
	*(*int64)(unsafe.Add(a, uint32(p+a2))) = W
	a3 = a1 - a2
	if a3 != 0 {
		p = p + 32
		a1 = a3
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
ah:
	m.G0 = o + 16
	a5 = e
	goto c
aa:
	ae = e + 12
	goto ab
ac:
	aZ = ae
	a0 = d
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = a4&-4161537 | d<<15
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto ai
	}
	ah = 0
	cL = m.G0
	ai = cL - 16
	m.G0 = ai
	a7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a7 == ah {
		goto aj
	}
	G = a7
ak:
	if G != 0 {
		goto al
	}
am:
	ak = G
e:
	m.StepsLeft = b - 1
	cO = Fn4448(m, ak)
	a = m.M
	b = m.StepsLeft
	a9 = cO
an:
	m.StepsLeft = b - 1
	Fn4543(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cQ
ao:
	if ba&8192 != 0 {
		goto ap
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bb = cR
aq:
	cS = *(*int32)(unsafe.Add(a, _consts[38]))
	f = bb
	H = cS
	goto v
ai:
	ba = a6
	goto ao
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(G+328)))
	a9 = cP
	goto an
aj:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = ah
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a8 == 0 {
		ak = ah
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	G = cM
	goto ak
al:
	cN = *(*int32)(unsafe.Add(a, _consts[39]))
	if cN == 0 {
		goto ar
	}
	goto am
ap:
	bb = c + 12
	goto aq
w:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	I = h
	al = H
at:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	bd = 0
av:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto aw
	}
	be = I
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = 1
	dl = m.G1
	if dl == bh {
		u = l
		v = h
		w = c
		x = f
		y = H
		z = F
		A = bh
		goto a
	}
	q = bg
	goto x
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	I = cZ
	al = c0
	goto at
az:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = I
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = al
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	bg = 0
	goto f
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto av
aw:
	m.StepsLeft = b - 1
	c9 = Fn8485(m, I, al, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto az
	}
	be = c9
	goto ax
ay:
	bg = be
	goto f
y:
	dn = *(*int32)(unsafe.Add(a, _consts[40]))
	r = dn
	goto z
A:
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	J = h
	am = r
aB:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bj = 0
aD:
	if base.B2i32(dw == 0)|base.B2i32(bj == 0) != 0 {
		goto aE
	}
	bk = J
aF:
	dG = m.G1
	if dG == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		u = l
		v = h
		w = c
		x = f
		y = q
		z = r
		A = 2
		goto a
	}
	B = bm
	goto B
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = du
	am = dv
	goto aB
aH:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = J
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = am
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bm = 0
	goto g
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bj = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dE = Fn8485(m, J, am, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aH
	}
	bk = dE
	goto aF
aG:
	bm = bk
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l
	bn = f + 4
	*(*int64)(unsafe.Add(a, uint32(bn))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	an = bn
	goto D
E:
	K = 0
	dT = m.G1
	if dT == 2 {
		goto aI
	}
	ao = q
	L = 3169
	ap = K
	C = 2050
	aq = c
	bo = K
aJ:
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	ar = K
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	N = ao
	at = ap
	D = bo
aN:
	ed = m.G1
	if N != 0 {
		goto aO
	}
	bp = 1
aP:
	au = 0
	ee = m.G1
	if base.B2i32(ee == au)|base.B2i32(ar == au) != 0 {
		goto aQ
	}
	bq = au
aR:
	if bq != 0 {
		goto aS
	}
	av = at
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
	aw = N
	ax = L
aV:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ar == 1) != 0 {
		goto aW
	}
	bu = C
aX:
	el = m.G1
	if el == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		u = an
		v = B
		w = c
		x = f
		y = q
		z = r
		A = 3
		goto a
	}
	bA = bz
	goto F
aI:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ao = dY
	L = dZ
	ap = d0
	C = d1
	aq = d2
	bo = d3
	goto aJ
i:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = by
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = D
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	bz = 0
	goto h
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aL
aM:
	ec = m.G0
	j = ec - 32
	m.G0 = j
	as = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	N = base.B2i32(C == as)
	at = as
	D = j
	goto aN
aO:
	bp = ed
	goto aP
aQ:
	bq = bp
	goto aR
aS:
	br = 0
	m.StepsLeft = b - 1
	ef = Fn6413(m, C, aq, br, -1)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bv = N
		bw = L
		bx = at
		by = br
		goto i
	}
	av = ef
	goto aT
aU:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bs
	aw = D + 8
	ax = bs
	goto aV
aW:
	m.StepsLeft = b - 1
	ej = Fn8784(m, 4743, aw, av, ax)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ek = m.G1
	if ek == bt {
		bv = aw
		bw = ax
		bx = av
		by = bt
		goto i
	}
	bu = ej
	goto aX
aY:
	m.G0 = D + 32
	bz = bu
	goto h
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&2048 != 0 {
		goto aZ
	}
	ay = 0
	ex = m.G0
	az = ex - 16
	m.G0 = az
	bC = *(*int32)(unsafe.Add(a, _consts[37]))
	if bC == ay {
		goto a0
	}
	O = bC
a1:
	if O != 0 {
		goto a2
	}
a3:
	aB = O
j:
	m.StepsLeft = b - 1
	eA = Fn4448(m, aB)
	a = m.M
	b = m.StepsLeft
	bE = eA
a4:
	m.StepsLeft = b - 1
	Fn4543(m, bE, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + 16
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = eC
a5:
	if bF&8192 != 0 {
		goto a6
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = eD
a7:
	bG = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	aD = base.B2i32(bG == 2)
	E = aC
	P = bG
	goto H
aZ:
	bF = bB
	goto a5
a8:
	eB = *(*int32)(unsafe.Add(a, uint32(O+328)))
	bE = eB
	goto a4
a0:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	if aA == 0 {
		aB = ay
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bD == 0 {
		aB = ay
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	O = ey
	goto a1
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[39]))
	if ez == 0 {
		goto a8
	}
	goto a3
a6:
	aC = c + 12
	goto a7
I:
	if aD != 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	Q = eF
	goto J
K:
	bH = 0
	eH = m.G1
	if eH == 2 {
		goto a9
	}
	R = P
	bJ = bH
ba:
	eO = m.G1
	if eO == 2 {
		goto bb
	}
	bK = bH
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	T = bJ
be:
	eX = m.G1
	bL = 0
	if base.B2i32(eX == bL)|base.B2i32(bK == bL) != 0 {
		goto bf
	}
	bM = R
bg:
	e0 = m.G1
	if e0 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		u = Q
		v = B
		w = E
		x = P
		y = q
		z = r
		A = 4
		goto a
	}
	aE = bO
	goto L
a9:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	R = eM
	bJ = eN
	goto ba
bi:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = R
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = T
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	bO = 0
	goto k
bb:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bK = eU
	goto bc
bd:
	eW = m.G0
	S = eW - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	T = S
	goto be
bf:
	m.StepsLeft = b - 1
	eY = Fn3065(m, 2, T)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bi
	}
	bM = eY
	goto bg
bh:
	m.G0 = T + 16
	bO = bM
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	bP = 12
	fc = *(*int32)(unsafe.Add(a, uint32(E+bP)))
	aF = fc
	aG = n + bP
	goto N
O:
	fe = m.G1
	if fe == 2 {
		goto bj
	}
	aH = aF
	aI = 136
	aJ = 1
	aK = aG
bk:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bl
	}
	bQ = 0
bm:
	if base.B2i32(fn == 0)|base.B2i32(bQ == 0) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fH = m.G1
	if fH == 1 {
		u = aF
		v = aG
		w = E
		x = P
		y = q
		z = r
		A = 5
		goto a
	}
	goto b
bj:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aH = fj
	aI = fk
	aJ = fl
	aK = fm
	goto bk
bp:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	goto l
bl:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bQ = fu
	goto bm
bn:
	bR = 1
	m.StepsLeft = b - 1
	fv = Fn8649(m, aH, aI, aJ, aK, bR)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bR {
		goto bp
	}
	goto bo
P:
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
}
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bM, bN, bO, bP, bQ, h, bR, bS, bT, bU, bV, bW, bX, i, f int32
	var aJ, U, aK, D, V, bY, bZ, b0, b1, b2, b3, b4, j, b5, aL, aM int32
	var W, n, b6, aN, X, b7, b8, b9, ca, cb, Y, cc, cd, ce, d, Z int32
	var aO, cf, cg, ch, ci, cj, ck, cl, aP, cm, cn, aQ, o, co, aR, aS int32
	var cp, cq, g, cr, cs, ct, aa, aT, ab, aU, aV, aW, aX, aY, p, aZ int32
	var a0, a1, a2, cu, cv, cw, cx, cy, cz, ac, cA, cB, cC, a3, cD, c int32
	var cE, a4, ad, cF, ae, a5, af, a6, cG, E, cH, ag, cI, cJ, a7, cK int32
	var a8, cL, a9, cM, e, F, cN, cO, cP, cQ, cR, cS, ba, cT, cU, G int32
	var ah, cV, cW, cX, cY, cZ, c0, c1, c2, bb, c3, c4, bc, c5, c6, c7 int32
	var c8, c9, da, db, bd, dc, dd, de, be, bf, df, q, dg, dh, H, di int32
	var dj, dk, dl, dm, dn, bg, do, dp, I, ai, dq, dr, ds, dt, du, dv int32
	var dw, dx, bh, dy, dz, bi, dA, dB, dC, dD, dE, dF, dG, bj, dH, dI int32
	var dJ, bk, dK, aj, dL, dM, A, dN, dO, dP, dQ, dR, dS, bl, dT, dU int32
	var J, ak, dV, dW, dX, dY, dZ, d0, d1, d2, bm, d3, d4, bn, d5, d6 int32
	var d7, d8, d9, ea, eb, bo, ec, ed, ee, bp, ef, K, eg, bq, al, eh int32
	var L, ei, ej, ek, el, em, r, en, eo, ep, eq, er, es, am, N, an int32
	var B, ao, br, et, eu, ev, ew, ex, ey, ez, ap, eA, eB, k, aq, O int32
	var ar, C, eC, bs, as, eD, bt, bu, eE, eF, at, eG, bv, au, av, eH int32
	var eI, bw, eJ, bx, eK, by, bz, bA, bB, eL, eM, eN, eO, eP, eQ, s int32
	var eR, eS, eT, bC, eU, bD, eV, bE, aw, eW, ax, bF, ay, bG, eX, P int32
	var eY, az, eZ, e0, bH, e1, bI, e2, aA, bJ, e3, aB, aC, aD, e4, e5 int32
	var aE, e6, e7, e8, e9, fa, fb, Q, fc, fd, fe, ff, aF, aG, aH, aI int32
	var fg, fh, fi, fj, fk, fl, fm, fn, bK, bL, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, R, fx, fy, fz, fA, fB, t, u, v, w, x, y, z int32
	var fC, fD, fE, fF, fG, fH, l, fI, fJ, fK int32
	var S int64
	_ = fo
	T = 0
	bM = m.G1
	if bM == 2 {
		goto m
	}
	i = l0
	f = l1
	aJ = l2
	U = l3
	aK = l4
	D = T
	V = T
n:
	bY = m.G1
	if bY == 2 {
		goto o
	}
	j = T
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	W = aJ
	n = aK
r:
	b6 = m.G1
	aN = 0
	if base.B2i32(b6 == aN)|base.B2i32(j == aN) != 0 {
		goto s
	}
	c = W
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	e = U
	F = V
v:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	q = F
x:
	dg = m.G1
	if dg == 0 {
		goto y
	}
	H = D
z:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aj = H
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	A = aj
D:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	K = f
F:
	eg = m.G1
	if eg == 0 {
		goto G
	}
	al = i
H:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	bD = al
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	aB = bD
	aC = c
	aD = e
L:
	e4 = m.G1
	if e4 == 0 {
		goto M
	}
	aE = aB
N:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
b:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 28
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bR
	f = bX
	aJ = bS
	U = bT
	aK = bU
	D = bV
	V = bW
	goto n
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = z
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 28
	m.StepsLeft = b
	return 0
o:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto p
q:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	W = aL
	n = aM
	goto r
s:
	X = 0
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	d = 4
	Z = X
	aO = X
R:
	cf = m.G1
	if cf == 2 {
		goto S
	}
	aP = X
T:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	o = aO
V:
	co = m.G1
	aR = 0
	if base.B2i32(co == aR)|base.B2i32(aP == aR) != 0 {
		goto W
	}
	g = Z
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		t = i
		u = f
		v = W
		w = U
		x = D
		y = V
		z = 0
		goto a
	}
	c = a3
	goto t
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = cc
	Z = ce
	aO = cd
	goto R
Z:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aS
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = o
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	a3 = 0
	goto c
S:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aP = cl
	goto T
U:
	cn = m.G0
	aQ = cn - 16
	m.G0 = aQ
	o = aQ
	goto V
W:
	aS = 0
	m.StepsLeft = b - 1
	cp = Fn3063(m, aS, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto Z
	}
	g = cp
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cs&32 != 0 {
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aa = ct
ab:
	if d == 0 {
		goto d
	}
	aT = d & 7
	if aT == 0 {
		goto ac
	}
	ab = aa
	aU = aT
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	aV = ab + 4
	aW = aU - 1
	if aW != 0 {
		ab = aV
		aU = aW
		goto ad
	}
	aX = aV
	aY = d & -8
ae:
	if uint32(d) < 8 {
		goto d
	}
	p = aX
	aZ = aY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = S
	*(*int64)(unsafe.Add(a, uint32(p+24))) = S
	*(*int64)(unsafe.Add(a, uint32(p+16))) = S
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(p+a0))) = S
	a1 = aZ - a0
	if a1 != 0 {
		p = p + 32
		aZ = a1
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = d
ah:
	m.G0 = o + 16
	a3 = g
	goto c
aa:
	aa = g + 12
	goto ab
ac:
	aX = aa
	aY = d
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = a2&-4161537 | d<<15
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&2048 != 0 {
		goto ai
	}
	ad = 0
	cF = m.G0
	ae = cF - 16
	m.G0 = ae
	a5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a5 == ad {
		goto aj
	}
	E = a5
ak:
	if E != 0 {
		goto al
	}
am:
	ag = E
e:
	m.StepsLeft = b - 1
	cI = Fn4448(m, ag)
	a = m.M
	b = m.StepsLeft
	a7 = cI
an:
	m.StepsLeft = b - 1
	Fn4543(m, a7, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + 16
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = cK
ao:
	if a8&8192 != 0 {
		goto ap
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = cL
aq:
	cM = *(*int32)(unsafe.Add(a, _consts[41]))
	e = a9
	F = cM
	goto v
ai:
	a8 = a4
	goto ao
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(E+328)))
	a7 = cJ
	goto an
aj:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = ad
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if a6 == 0 {
		ag = ad
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	E = cG
	goto ak
al:
	cH = *(*int32)(unsafe.Add(a, _consts[39]))
	if cH == 0 {
		goto ar
	}
	goto am
ap:
	a9 = c + 12
	goto aq
w:
	cO = m.G1
	if cO == 2 {
		goto as
	}
	G = f
	ah = F
at:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto au
	}
	bb = 0
av:
	if base.B2i32(cV == 0)|base.B2i32(bb == 0) != 0 {
		goto aw
	}
	bc = G
ax:
	c5 = m.G1
	if c5 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	df = m.G1
	if df == bf {
		t = i
		u = f
		v = c
		w = e
		x = D
		y = F
		z = bf
		goto a
	}
	q = be
	goto x
as:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	G = cT
	ah = cU
	goto at
az:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = G
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	be = 0
	goto f
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bb = c2
	goto av
aw:
	m.StepsLeft = b - 1
	c3 = Fn8485(m, G, ah, 2)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto az
	}
	bc = c3
	goto ax
ay:
	be = bc
	goto f
y:
	dh = *(*int32)(unsafe.Add(a, _consts[42]))
	H = dh
	goto z
A:
	dj = m.G1
	if dj == 2 {
		goto aA
	}
	I = f
	ai = H
aB:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aC
	}
	bh = 0
aD:
	if base.B2i32(dq == 0)|base.B2i32(bh == 0) != 0 {
		goto aE
	}
	bi = I
aF:
	dA = m.G1
	if dA == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		t = i
		u = f
		v = c
		w = e
		x = H
		y = q
		z = 2
		goto a
	}
	aj = bk
	goto B
aA:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	dp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	I = do
	ai = dp
	goto aB
aH:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = I
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ai
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	bk = 0
	goto g
aC:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bh = dx
	goto aD
aE:
	m.StepsLeft = b - 1
	dy = Fn8485(m, I, ai, 2)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aH
	}
	bi = dy
	goto aF
aG:
	bk = bi
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	dM = *(*int32)(unsafe.Add(a, _consts[43]))
	A = dM
	goto D
E:
	dO = m.G1
	if dO == 2 {
		goto aI
	}
	J = f
	ak = A
aJ:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aK
	}
	bm = 0
aL:
	if base.B2i32(dV == 0)|base.B2i32(bm == 0) != 0 {
		goto aM
	}
	bn = J
aN:
	d5 = m.G1
	if d5 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		t = i
		u = f
		v = c
		w = e
		x = A
		y = q
		z = 3
		goto a
	}
	K = bp
	goto F
aI:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bl)))
	dU = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	J = dT
	ak = dU
	goto aJ
aP:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = J
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ak
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	bp = 0
	goto h
aK:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bm = d2
	goto aL
aM:
	m.StepsLeft = b - 1
	d3 = Fn8485(m, J, ak, 2)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aP
	}
	bn = d3
	goto aN
aO:
	bp = bn
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	bq = e + 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = K
	al = bq
	goto H
I:
	L = 0
	ei = m.G1
	if ei == 2 {
		goto aQ
	}
	am = q
	N = 3169
	an = L
	B = 2052
	ao = c
	br = L
aR:
	et = m.G1
	if et == 2 {
		goto aS
	}
	ap = L
aT:
	eA = m.G1
	if eA == 0 {
		goto aU
	}
	O = am
	ar = an
	C = br
aV:
	eC = m.G1
	if O != 0 {
		goto aW
	}
	bs = 1
aX:
	as = 0
	eD = m.G1
	if base.B2i32(eD == as)|base.B2i32(ap == as) != 0 {
		goto aY
	}
	bt = as
aZ:
	if bt != 0 {
		goto a0
	}
	at = ar
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	au = O
	av = N
a3:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(ap == 1) != 0 {
		goto a4
	}
	bx = B
a5:
	eK = m.G1
	if eK == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eU = m.G1
	if eU == 1 {
		t = al
		u = K
		v = c
		w = e
		x = A
		y = q
		z = 4
		goto a
	}
	bD = bC
	goto J
aQ:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	eo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	er = *(*int32)(unsafe.Add(a, uint32(r)+16))
	es = *(*int32)(unsafe.Add(a, uint32(r)+20))
	am = en
	N = eo
	an = ep
	B = eq
	ao = er
	br = es
	goto aR
j:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bB
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 24
	bC = 0
	goto i
aS:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ap = ez
	goto aT
aU:
	eB = m.G0
	k = eB - 32
	m.G0 = k
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	O = base.B2i32(B == aq)
	ar = aq
	C = k
	goto aV
aW:
	bs = eC
	goto aX
aY:
	bt = bs
	goto aZ
a0:
	bu = 0
	m.StepsLeft = b - 1
	eE = Fn6413(m, B, ao, bu, -1)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		by = O
		bz = N
		bA = ar
		bB = bu
		goto j
	}
	at = eE
	goto a1
a2:
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bv
	au = C + 8
	av = bv
	goto a3
a4:
	m.StepsLeft = b - 1
	eI = Fn8784(m, 4743, au, at, av)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eJ = m.G1
	if eJ == bw {
		by = au
		bz = av
		bA = at
		bB = bw
		goto j
	}
	bx = eI
	goto a5
a6:
	m.G0 = C + 32
	bC = bx
	goto i
K:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&2048 != 0 {
		goto a7
	}
	aw = 0
	eW = m.G0
	ax = eW - 16
	m.G0 = ax
	bF = *(*int32)(unsafe.Add(a, _consts[37]))
	if bF == aw {
		goto a8
	}
	P = bF
a9:
	if P != 0 {
		goto ba
	}
bb:
	az = P
k:
	m.StepsLeft = b - 1
	eZ = Fn4448(m, az)
	a = m.M
	b = m.StepsLeft
	bH = eZ
bc:
	m.StepsLeft = b - 1
	Fn4543(m, bH, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = e1
bd:
	if bI&8192 != 0 {
		goto be
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = e2
bf:
	bJ = aA + 8
	e3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aB = base.B2i32(e3 == 2)
	aC = aA
	aD = bJ
	goto L
a7:
	bI = bE
	goto bd
bg:
	e0 = *(*int32)(unsafe.Add(a, uint32(P+328)))
	bH = e0
	goto bc
a8:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	if ay == 0 {
		az = aw
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bG == 0 {
		az = aw
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	P = eX
	goto a9
ba:
	eY = *(*int32)(unsafe.Add(a, _consts[39]))
	if eY == 0 {
		goto bg
	}
	goto bb
be:
	aA = c + 12
	goto bf
M:
	if aB != 0 {
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = e5
	goto N
O:
	e7 = m.G1
	if e7 == 2 {
		goto bh
	}
	aF = aE
	aG = 136
	aH = 1
	aI = aD
bi:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto bj
	}
	bK = 0
bk:
	if base.B2i32(fg == 0)|base.B2i32(bK == 0) != 0 {
		goto bl
	}
bm:
	fq = m.G1
	if fq == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fA = m.G1
	if fA == 1 {
		t = aE
		u = K
		v = aC
		w = aD
		x = A
		y = q
		z = 5
		goto a
	}
	goto b
bh:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	fd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = fc
	aG = fd
	aH = fe
	aI = ff
	goto bi
bn:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aI
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto l
bj:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bK = fn
	goto bk
bl:
	bL = 1
	m.StepsLeft = b - 1
	fo = Fn8649(m, aF, aG, aH, aI, bL)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == bL {
		goto bn
	}
	goto bm
P:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bm, bn, bo, bp, bq, o, br, bs, bt, bu, bv, bw, d, c, r int32
	var ay, az, V, bx, by, bz, bA, bB, bC, bD, h, bE, bF, aA, e, y int32
	var bG, W, aB, bH, aC, X, aD, bI, bJ, s, Y, bK, aE, Z, bL, bM int32
	var bN, bO, bP, aF, bQ, bR, p, aG, bS, bT, bU, bV, bW, bX, bY, aa int32
	var bZ, aH, z, aI, b0, A, b1, aJ, b2, b3, ab, b4, t, aK, b5, b6 int32
	var ac, b7, b8, aL, b9, aM, ca, aN, aO, aP, cb, cc, cd, ce, cf, cg int32
	var aQ, ch, ci, cj, ad, ck, B, cl, ae, aR, u, cm, aS, C, cn, co int32
	var cp, cq, cr, cs, aT, ct, cu, D, af, cv, cw, cx, cy, cz, cA, cB int32
	var cC, aU, aV, cD, cE, aW, cF, cG, cH, cI, cJ, cK, cL, aX, cM, cN int32
	var cO, aY, aZ, cP, ag, cQ, v, ah, E, cR, ai, a0, aj, g, f, cS int32
	var cT, cU, cV, cW, cX, a1, cY, cZ, F, ak, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a2, a3, c8, c9, a4, da, db, dc, dd, de, df, dg, a5, dh int32
	var di, dj, a6, dk, a7, dl, dm, dn, do, G, dp, dq, dr, a8, ds, a9 int32
	var w, H, dt, du, I, dv, dw, dx, dy, dz, dA, al, dB, dC, dD, J int32
	var am, K, dE, dF, dG, dH, dI, dJ, dK, an, dL, ba, dM, dN, dO, bb int32
	var dP, dQ, bc, dR, dS, dT, dU, dV, dW, ao, dX, dY, dZ, bd, d0, be int32
	var bf, ap, d1, aq, d2, L, N, d3, d4, d5, d6, d7, d8, ar, d9, ea int32
	var eb, O, as, P, ec, ed, ee, ef, eg, eh, ei, at, ej, bg, ek, el int32
	var em, bh, en, eo, bi, ep, eq, er, es, et, eu, au, ev, ew, ex, bj int32
	var ey, bk, Q, R, S, T, ez, U, av, aw, ax, eA, bl, eB, eC, i int32
	var j, k, l, n, eD, eE, eF, eG, eH, eI, q, eJ, eK, eL int32
	_, _ = dO, em
	x = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	c = l1
	r = l2
	ay = x
	az = x
	V = x
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	h = x
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	e = ay
	y = az
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	s = y
	Y = V
t:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto u
	}
	B = Y
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aR = s
	u = B
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	C = aR
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ag = d
B:
	cQ = m.G1
	if cQ == 0 {
		Q = ag
		R = c
		S = C
		T = u
		goto b
	}
	v = ag
	ah = C
	E = u
d:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	a0 = ah
D:
	aj = v
	g = a0
	f = E
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	a7 = aj
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	G = a7
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	a8 = G
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	w = a8
	H = c
M:
	dt = m.G1
	if dt == 0 {
		goto N
	}
	I = H
O:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	be = w
Q:
	bf = be
	ap = I
R:
	d1 = m.G1
	if d1 == 0 {
		goto S
	}
	L = bf
	N = ap
T:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	bk = L
V:
	Q = bk
	R = N
	S = g
	T = f
b:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	U = Q
	av = R
	aw = S
	ax = T
e:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	eC = m.G1
	if eC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = br
	c = bw
	r = bs
	ay = bt
	az = bu
	V = bv
	goto n
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto p
q:
	bF = m.G0
	aA = bF - 16
	m.G0 = aA
	e = aA
	y = base.B2i32(d <= 0)
	goto r
s:
	if y != 0 {
		aR = y
		u = V
		goto x
	}
	W = 2
	aB = *(*int32)(unsafe.Add(a, uint32(d<<(uint(W)%32)+c-4)))
	bH = m.G0
	aC = 16
	X = bH - aC
	m.G0 = X
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	bI = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bJ = Fn8587(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aC
	if bJ == 0 {
		v = d
		ah = aB
		E = W
		goto d
	}
	s = aB
	Y = W
	goto t
u:
	Z = 0
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	p = s
	aG = Z
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aa = Z
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	z = aG
	aI = Z
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	A = z
ah:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(aa == aJ) != 0 {
		goto ai
	}
	ab = p
aj:
	b4 = m.G1
	if b4 == 0 {
		goto ak
	}
	t = ab
	aK = A
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	ac = aK
an:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(aa == 1) != 0 {
		goto ao
	}
	aM = t
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		i = d
		j = c
		k = s
		l = Y
		n = 0
		goto a
	}
	B = ad
	goto v
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p = bQ
	aG = bR
	goto ab
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aP
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ad = 0
	goto c
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aa = bY
	goto ad
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aH
	aI = aH & 32768
	goto af
ag:
	if aI != 0 {
		t = p
		aK = z
		goto al
	}
	A = int32(uint32(z)>>16) & 15
	goto ah
ai:
	m.StepsLeft = b - 1
	b2 = Fn4745(m, p, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aN = p
		aO = A
		aP = 0
		goto f
	}
	ab = b2
	goto aj
ak:
	ad = ab
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ac = b6
	goto an
ao:
	m.StepsLeft = b - 1
	b8 = Fn4745(m, t, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		aN = t
		aO = ac
		aP = aL
		goto f
	}
	aM = b8
	goto ap
aq:
	ad = aM
	goto c
w:
	ae = d - 1
	if ae != 0 {
		v = ae
		ah = s
		E = B
		goto d
	}
	aj = ae
	g = 0
	f = B
	goto E
y:
	aS = base.B2i32(d < 0)
	if d < 0 {
		U = d
		av = c
		aw = aS
		ax = u
		goto e
	}
	C = aS
	goto z
A:
	co = m.G1
	if co == 2 {
		goto ar
	}
	D = d
	af = c
as:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto at
	}
	aU = 0
au:
	if base.B2i32(cv == 0)|base.B2i32(aU == 0) != 0 {
		goto av
	}
	aW = D
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		i = d
		j = c
		k = C
		l = u
		n = aZ
		goto a
	}
	ag = aY
	goto B
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	D = ct
	af = cu
	goto as
ay:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto g
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aU = cC
	goto au
av:
	aV = 0
	m.StepsLeft = b - 1
	cD = Fn8697(m, D, af, aV)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ay
	}
	aW = cD
	goto aw
ax:
	aY = aW
	goto g
C:
	ai = 1
	if v != ai {
		U = v
		av = c
		aw = ai
		ax = E
		goto e
	}
	a0 = ai
	goto D
F:
	cT = m.G1
	if cT == 2 {
		goto az
	}
	F = g
	ak = c
aA:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(c0 == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = F
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		i = aj
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	a7 = a6
	goto G
az:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	F = cY
	ak = cZ
	goto aA
aG:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a3
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	a6 = 0
	goto h
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a2 = c7
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	c8 = Fn8697(m, F, ak, a3)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aG
	}
	a4 = c8
	goto aE
aF:
	a6 = a4
	goto h
H:
	dm = base.B2i32(f == 2)
	if f == 2 {
		Q = dm
		R = c
		S = g
		T = f
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn
	do = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	G = e + 8
	goto I
J:
	m.StepsLeft = b - 1
	dq = Fn3477(m, f, G, 2, e)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	a8 = dq
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a9
	H = base.B2i32(a9 == 10)
	goto M
N:
	if H != 0 {
		bf = w
		ap = H
		goto R
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = du
	goto O
P:
	dw = m.G1
	if dw == 2 {
		goto aH
	}
	J = r
	am = I
	K = w
aI:
	dE = m.G1
	if dE == 2 {
		goto aJ
	}
	an = 0
aK:
	dL = m.G1
	ba = 0
	if base.B2i32(dL == ba)|base.B2i32(an == ba) != 0 {
		goto aL
	}
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	be = bd
	goto Q
aH:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	J = dB
	am = dC
	K = dD
	goto aI
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = K
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bd = 0
	goto i
aJ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	an = dK
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8498(m, J)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bc = 0
		goto j
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dO = Fn8501(m, J, am, K)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dP = m.G1
	if dP == bb {
		bc = bb
		goto j
	}
	goto aO
aP:
	bd = K
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq == 10 {
		Q = aq
		R = ap
		S = g
		T = f
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aq
	N = d2
	goto T
U:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	O = r
	as = N
	P = L
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	at = 0
aT:
	ej = m.G1
	bg = 0
	if base.B2i32(ej == bg)|base.B2i32(at == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto aW
	}
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	bk = bj
	goto V
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	O = d9
	as = ea
	P = eb
	goto aR
l:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bi
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = P
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bj = 0
	goto k
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn8498(m, O)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bi = 0
		goto l
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	em = Fn8501(m, O, as, P)
	a = m.M
	b = m.StepsLeft
	bh = 1
	en = m.G1
	if en == bh {
		bi = bh
		goto l
	}
	goto aX
aY:
	bj = P
	goto k
W:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
X:
	bl = 1
	m.StepsLeft = b - 1
	Fn8601(m, U, 0, bl)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bl {
		i = U
		j = av
		k = aw
		l = ax
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bm, bn, bo, bp, bq, o, br, bs, bt, bu, bv, bw, d, c, r int32
	var ay, az, V, bx, by, bz, bA, bB, bC, bD, h, bE, bF, aA, e, y int32
	var bG, W, aB, bH, aC, X, aD, bI, bJ, s, Y, bK, aE, Z, bL, bM int32
	var bN, bO, bP, aF, bQ, bR, p, aG, bS, bT, bU, bV, bW, bX, bY, aa int32
	var bZ, aH, z, aI, b0, A, b1, aJ, b2, b3, ab, b4, t, aK, b5, b6 int32
	var ac, b7, b8, aL, b9, aM, ca, aN, aO, aP, cb, cc, cd, ce, cf, cg int32
	var aQ, ch, ci, cj, ad, ck, B, cl, ae, aR, u, cm, aS, C, cn, co int32
	var cp, cq, cr, cs, aT, ct, cu, D, af, cv, cw, cx, cy, cz, cA, cB int32
	var cC, aU, aV, cD, cE, aW, cF, cG, cH, cI, cJ, cK, cL, aX, cM, cN int32
	var cO, aY, aZ, cP, ag, cQ, v, ah, E, cR, ai, a0, aj, g, f, cS int32
	var cT, cU, cV, cW, cX, a1, cY, cZ, F, ak, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a2, a3, c8, c9, a4, da, db, dc, dd, de, df, dg, a5, dh int32
	var di, dj, a6, dk, a7, dl, dm, dn, do, G, dp, dq, dr, a8, ds, a9 int32
	var w, H, dt, du, I, dv, dw, dx, dy, dz, dA, al, dB, dC, dD, J int32
	var am, K, dE, dF, dG, dH, dI, dJ, dK, an, dL, ba, dM, dN, dO, bb int32
	var dP, dQ, bc, dR, dS, dT, dU, dV, dW, ao, dX, dY, dZ, bd, d0, be int32
	var bf, ap, d1, aq, d2, L, N, d3, d4, d5, d6, d7, d8, ar, d9, ea int32
	var eb, O, as, P, ec, ed, ee, ef, eg, eh, ei, at, ej, bg, ek, el int32
	var em, bh, en, eo, bi, ep, eq, er, es, et, eu, au, ev, ew, ex, bj int32
	var ey, bk, Q, R, S, T, ez, U, av, aw, ax, eA, bl, eB, eC, i int32
	var j, k, l, n, eD, eE, eF, eG, eH, eI, q, eJ, eK, eL int32
	_, _ = dO, em
	x = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	c = l1
	r = l2
	ay = x
	az = x
	V = x
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	h = x
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	e = ay
	y = az
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	s = y
	Y = V
t:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto u
	}
	B = Y
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aR = s
	u = B
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	C = aR
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ag = d
B:
	cQ = m.G1
	if cQ == 0 {
		Q = ag
		R = c
		S = C
		T = u
		goto b
	}
	v = ag
	ah = C
	E = u
d:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	a0 = ah
D:
	aj = v
	g = a0
	f = E
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	a7 = aj
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	G = a7
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	a8 = G
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	w = a8
	H = c
M:
	dt = m.G1
	if dt == 0 {
		goto N
	}
	I = H
O:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	be = w
Q:
	bf = be
	ap = I
R:
	d1 = m.G1
	if d1 == 0 {
		goto S
	}
	L = bf
	N = ap
T:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	bk = L
V:
	Q = bk
	R = N
	S = g
	T = f
b:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	U = Q
	av = R
	aw = S
	ax = T
e:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	eC = m.G1
	if eC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = br
	c = bw
	r = bs
	ay = bt
	az = bu
	V = bv
	goto n
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto p
q:
	bF = m.G0
	aA = bF - 16
	m.G0 = aA
	e = aA
	y = base.B2i32(d <= 0)
	goto r
s:
	if y != 0 {
		aR = y
		u = V
		goto x
	}
	W = 2
	aB = *(*int32)(unsafe.Add(a, uint32(d<<(uint(W)%32)+c-4)))
	bH = m.G0
	aC = 16
	X = bH - aC
	m.G0 = X
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	bI = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bJ = Fn8587(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aC
	if bJ == 0 {
		v = d
		ah = aB
		E = W
		goto d
	}
	s = aB
	Y = W
	goto t
u:
	Z = 0
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	p = s
	aG = Z
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aa = Z
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	z = aG
	aI = Z
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	A = z
ah:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(aa == aJ) != 0 {
		goto ai
	}
	ab = p
aj:
	b4 = m.G1
	if b4 == 0 {
		goto ak
	}
	t = ab
	aK = A
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	ac = aK
an:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(aa == 1) != 0 {
		goto ao
	}
	aM = t
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		i = d
		j = c
		k = s
		l = Y
		n = 0
		goto a
	}
	B = ad
	goto v
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p = bQ
	aG = bR
	goto ab
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aP
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ad = 0
	goto c
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aa = bY
	goto ad
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aH
	aI = aH & 32768
	goto af
ag:
	if aI != 0 {
		t = p
		aK = z
		goto al
	}
	A = int32(uint32(z)>>16) & 15
	goto ah
ai:
	m.StepsLeft = b - 1
	b2 = Fn4745(m, p, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aN = p
		aO = A
		aP = 0
		goto f
	}
	ab = b2
	goto aj
ak:
	ad = ab
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ac = b6
	goto an
ao:
	m.StepsLeft = b - 1
	b8 = Fn4745(m, t, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		aN = t
		aO = ac
		aP = aL
		goto f
	}
	aM = b8
	goto ap
aq:
	ad = aM
	goto c
w:
	ae = d - 1
	if ae != 0 {
		v = ae
		ah = s
		E = B
		goto d
	}
	aj = ae
	g = 0
	f = B
	goto E
y:
	aS = base.B2i32(d < 0)
	if d < 0 {
		U = d
		av = c
		aw = aS
		ax = u
		goto e
	}
	C = aS
	goto z
A:
	co = m.G1
	if co == 2 {
		goto ar
	}
	D = d
	af = c
as:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto at
	}
	aU = 0
au:
	if base.B2i32(cv == 0)|base.B2i32(aU == 0) != 0 {
		goto av
	}
	aW = D
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		i = d
		j = c
		k = C
		l = u
		n = aZ
		goto a
	}
	ag = aY
	goto B
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	D = ct
	af = cu
	goto as
ay:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto g
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aU = cC
	goto au
av:
	aV = 0
	m.StepsLeft = b - 1
	cD = Fn8697(m, D, af, aV)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ay
	}
	aW = cD
	goto aw
ax:
	aY = aW
	goto g
C:
	ai = 1
	if v != ai {
		U = v
		av = c
		aw = ai
		ax = E
		goto e
	}
	a0 = ai
	goto D
F:
	cT = m.G1
	if cT == 2 {
		goto az
	}
	F = g
	ak = c
aA:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(c0 == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = F
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		i = aj
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	a7 = a6
	goto G
az:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	F = cY
	ak = cZ
	goto aA
aG:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a3
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	a6 = 0
	goto h
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a2 = c7
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	c8 = Fn8697(m, F, ak, a3)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aG
	}
	a4 = c8
	goto aE
aF:
	a6 = a4
	goto h
H:
	dm = base.B2i32(f == 2)
	if f == 2 {
		Q = dm
		R = c
		S = g
		T = f
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn
	do = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	G = e + 8
	goto I
J:
	m.StepsLeft = b - 1
	dq = Fn3477(m, f, G, 2, e)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	a8 = dq
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a9
	H = base.B2i32(a9 == 10)
	goto M
N:
	if H != 0 {
		bf = w
		ap = H
		goto R
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = du
	goto O
P:
	dw = m.G1
	if dw == 2 {
		goto aH
	}
	J = r
	am = I
	K = w
aI:
	dE = m.G1
	if dE == 2 {
		goto aJ
	}
	an = 0
aK:
	dL = m.G1
	ba = 0
	if base.B2i32(dL == ba)|base.B2i32(an == ba) != 0 {
		goto aL
	}
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	be = bd
	goto Q
aH:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	J = dB
	am = dC
	K = dD
	goto aI
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = K
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bd = 0
	goto i
aJ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	an = dK
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8498(m, J)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bc = 0
		goto j
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dO = Fn8501(m, J, am, K)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dP = m.G1
	if dP == bb {
		bc = bb
		goto j
	}
	goto aO
aP:
	bd = K
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq == 10 {
		Q = aq
		R = ap
		S = g
		T = f
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aq
	N = d2
	goto T
U:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	O = r
	as = N
	P = L
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	at = 0
aT:
	ej = m.G1
	bg = 0
	if base.B2i32(ej == bg)|base.B2i32(at == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto aW
	}
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	bk = bj
	goto V
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	O = d9
	as = ea
	P = eb
	goto aR
l:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bi
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = P
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bj = 0
	goto k
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn8498(m, O)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bi = 0
		goto l
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	em = Fn8501(m, O, as, P)
	a = m.M
	b = m.StepsLeft
	bh = 1
	en = m.G1
	if en == bh {
		bi = bh
		goto l
	}
	goto aX
aY:
	bj = P
	goto k
W:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
X:
	bl = 1
	m.StepsLeft = b - 1
	Fn8601(m, U, 0, bl)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bl {
		i = U
		j = av
		k = aw
		l = ax
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, W, X int32
	var F, Y, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, s, a1, ac, ad int32
	var ae, l, af, c, ag, ah, g, a2, ai, n, aj, ak, h, t, G, a3 int32
	var al, a4, o, u, a5, am, a6, a7, an, a8, a9, H, ba, I, ao, ap int32
	var J, i, bb, K, bc, bd, be, bf, bg, aq, bh, bi, ar, as, bj, bk int32
	var bl, bm, bn, bo, bp, at, bq, br, au, bs, v, w, bt, bu, av, x int32
	var bv, aw, bw, bx, ax, L, by, bz, bA, bB, bC, bD, bE, ay, bF, bG int32
	var bH, az, aA, bI, d, bJ, bK, bL, bM, aB, j, y, bN, z, bO, bP int32
	var A, p, q, bQ, bR, bS, B, bT, aC, bU, aD, aE, r, C, D, E int32
	var aF, bV, aG, N, O, P, Q, bW, aH, bX, bY, R, S, T, U, V int32
	var bZ, b0, b1, b2, b3, b4, f, b5, b6, b7 int32
	k = 0
	aI = m.G1
	if aI == 2 {
		goto j
	}
	W = l0
	X = l1
	F = l2
	Y = k
	Z = k
	aa = k
	ab = k
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	s = k
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	ae = W
	l = ab
o:
	af = ae
	c = X
	ag = Y
	ah = Z
	g = aa
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	h = af
	t = ag
	G = ah
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	o = t
	u = G
t:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(s == am) != 0 {
		goto u
	}
	an = h
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	H = an
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	J = H
	i = u
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	d = o
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	j = J
	y = g
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	A = d
	p = i
	q = y
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
	B = A
H:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	aD = j
	aE = B
J:
	r = aD
	C = aE
	D = p
	E = q
c:
	if r != 0 {
		goto K
	}
	aF = c + 16
L:
	bV = m.G1
	if bV != 0 {
		goto M
	}
	aG = aF
N:
	N = C
	O = D
	P = E
	Q = aG
e:
	bW = m.G1
	if bW == 0 {
		goto O
	}
a:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = aN
	X = aT
	F = aO
	Y = aP
	Z = aQ
	aa = aR
	ab = aS
	goto k
d:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = V
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	s = a0
	goto m
n:
	ac = m.G0
	ad = ac - 16
	m.G0 = ad
	ae = ac
	l = ad
	goto o
q:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	n = c + 4
b:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = aj
	t = ak
	G = base.B2i32(ak&31 != 3)
	goto r
f:
	switch c {
	case 0:
		n = 18725124
		goto b
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if c&1 != 0 {
		goto S
	}
	ai = 18726620
T:
	n = ai
	goto b
R:
	n = 18725120
	goto b
Q:
	n = 18725116
	goto b
S:
	ai = 18725052
	goto T
s:
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	al = h & 3
	if al != 0 {
		goto a
	}
	a4 = base.B2i32(t&8192 == 0)
	if t&8192 == 0 {
		goto a
	}
	o = a4
	u = al
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn3077(m, F, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		R = h
		S = o
		T = u
		U = g
		V = 0
		goto d
	}
	an = a6
	goto v
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(a9&1 == 0)
	goto x
y:
	if H == 0 {
		goto U
	}
	ap = u
V:
	N = o
	O = ap
	P = g
	Q = c + 16
	goto e
W:
	J = ao
	i = I
	goto z
U:
	I = c + 96
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao != 0 {
		goto W
	}
	ap = I
	goto V
A:
	K = 0
	bc = m.G1
	if bc == 2 {
		goto X
	}
	ar = K
	as = K
Y:
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	at = K
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	v = ar
	w = as
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	x = v
ae:
	bv = m.G1
	aw = 0
	if base.B2i32(bv == aw)|base.B2i32(at == aw) != 0 {
		goto af
	}
	ax = x
ag:
	L = ax
g:
	by = m.G1
	if by == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = 1
	bI = m.G1
	if bI == aA {
		R = J
		S = o
		T = i
		U = g
		V = aA
		goto d
	}
	d = az
	goto B
X:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bh
	as = bi
	goto Y
ai:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	az = 0
	goto h
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = bp
	goto aa
ab:
	br = m.G0
	au = br - 16
	m.G0 = au
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	v = bs
	w = au
	goto ac
ad:
	if v == 0 {
		goto aj
	}
	bu = *(*int32)(unsafe.Add(a, _consts[48]))
	if bu == 0 {
		L = v
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = av
	x = av
	goto ae
aj:
	L = 18709248
	goto g
af:
	m.StepsLeft = b - 1
	bw = Fn8865(m, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ai
	}
	ax = bw
	goto ag
ah:
	m.G0 = w + 16
	az = L
	goto h
C:
	if d == 0 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bK != 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bL == 0 {
		N = d
		O = i
		P = g
		Q = c + 16
		goto e
	}
i:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = 0
	j = aB
	y = base.B2i32(bM&1 == aB)
	goto D
E:
	if y != 0 {
		r = j
		C = d
		D = i
		E = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = base.B2i32(z == 0)
	if z == 0 {
		r = j
		C = d
		D = z
		E = bO
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	A = bP
	p = z
	q = l + 12
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn7464(m, p, A, q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		R = j
		S = A
		T = p
		U = q
		V = 2
		goto d
	}
	B = bR
	goto H
I:
	aC = base.B2i32(B == 0)
	if B == 0 {
		r = j
		C = aC
		D = p
		E = q
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = bU
	aE = aC
	goto J
K:
	aF = r
	goto L
M:
	aG = c
	goto N
O:
	aH = Q + 4
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	af = aH
	c = bX
	ag = N
	ah = O
	g = P
	goto p
P:
	m.G0 = l + 16
	m.StepsLeft = b
	return 0
}
func Fn4260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bL, bM, bN, bO, bP, q, bQ, bR, bS, bT, bU, c, aG, aH, D int32
	var aI, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aJ, b4, b5, E, F int32
	var r, b6, aK, b7, b8, b9, ca, cb, ai, cc, cd, ce, s, t, G, cf int32
	var cg, ch, ci, cj, ck, cl, aj, cm, cn, aL, co, cp, aM, aN, cq, cr int32
	var ak, cs, H, ct, cu, aO, cv, aP, cw, aQ, aR, cx, cy, cz, cA, cB int32
	var cC, al, cD, cE, cF, am, cG, f, cH, cI, u, aS, cJ, I, cK, cL int32
	var cM, cN, cO, J, cP, cQ, cR, cS, K, aT, aU, aV, cT, cU, cV, cW int32
	var cX, cY, cZ, aW, c0, aX, aY, an, d, ao, c1, ap, L, aq, c2, aZ int32
	var c3, c4, N, c5, c6, a0, a1, c7, c8, c9, da, db, dc, dd, O, de int32
	var df, dg, P, a2, dh, Q, di, a3, a4, dj, a5, dk, v, g, dl, a6 int32
	var dm, ar, dn, do, dp, dq, dr, ds, dt, a7, du, dv, dw, dx, dy, dz int32
	var dA, a8, dB, a9, ba, w, bb, dC, dD, bc, dE, dF, bd, as, dG, dH int32
	var dI, dJ, dK, dL, be, dM, dN, dO, dP, dQ, bf, dR, x, dS, bg, dT int32
	var R, dU, dV, dW, S, dX, bh, bi, bj, dY, o, dZ, d0, d1, T, U int32
	var d2, d3, d4, d5, d6, d7, at, d8, d9, ea, y, z, V, eb, ec, ed int32
	var ee, ef, eg, eh, au, ei, ej, bk, ek, el, bl, bm, em, en, av, eo int32
	var W, ep, eq, bn, er, bo, es, bp, bq, et, eu, ev, ew, ex, ey, aw int32
	var ez, eA, eB, ax, eC, A, eD, br, bs, ay, X, eE, Y, eF, eG, eH int32
	var eI, eJ, Z, eK, eL, eM, eN, aa, bt, bu, bv, eO, eP, eQ, eR, eS int32
	var eT, eU, bw, eV, bx, by, az, e, aA, eW, aB, ab, aC, eX, bz, eY int32
	var eZ, ac, e0, e1, bA, bB, e2, e3, e4, e5, e6, e7, e8, ad, e9, fa int32
	var fb, ae, fc, af, fd, bC, bD, bE, bF, fe, ff, fg, bG, bH, ag, aD int32
	var B, ah, fh, fi, bI, aE, bJ, bK, fj, fk, fl, fm, aF, fn, i, j int32
	var k, l, n, fo, fp, fq, fr, fs, ft, C, fu, fv, fw int32
	_ = fk
	p = 0
	bL = m.G1
	if bL == 2 {
		goto l
	}
	c = l0
	aG = p
	aH = p
	D = p
	aI = p
m:
	bV = m.G1
	if bV == 2 {
		goto n
	}
	h = p
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	E = aG
	F = aH
	r = aI
q:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(h == aK) != 0 {
		goto r
	}
	f = F
s:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto t
	}
	u = base.B2i32(f < 0)
u:
	if u != 0 {
		goto v
	}
	aS = 1
w:
	if aS != 0 {
		goto x
	}
	a4 = u
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	v = a4
	g = D
A:
	dl = m.G1
	if v != 0 {
		goto B
	}
	a6 = 1
C:
	if a6 != 0 {
		goto D
	}
	bg = v
E:
	dT = m.G1
	if dT != 0 {
		goto F
	}
	R = r + 12
G:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	S = R
I:
	dX = m.G1
	if dX == 0 {
		goto J
	}
	bi = S
K:
	bj = bi
L:
	dY = m.G1
	if dY != 0 {
		goto M
	}
	o = base.B2i32(0 <= f)
N:
	dZ = m.G1
	if dZ == 0 {
		goto O
	}
	T = c
	U = f
P:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	A = U
R:
	eD = m.G1
	if eD == 0 {
		goto S
	}
	bs = T
T:
	ay = bs
	X = A
U:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	af = o
W:
	fd = m.G1
	if af != 0 {
		goto X
	}
	bC = 1
Y:
	if bC == 0 {
		aF = af
		goto f
	}
	bD = ay
	bE = af
	bF = X
Z:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	bG = bD
	bH = g
ab:
	ag = bG
	aD = bE
	B = bF
	ah = bH
g:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto ac
	}
	bI = 0
	aE = bI
	bJ = base.B2i32(B < bI)
ad:
	if bJ != 0 {
		goto ae
	}
	bK = 1
af:
	if bK != 0 {
		goto ag
	}
ah:
	fm = m.G1
	if fm == 0 {
		goto ai
	}
aj:
	aF = aE
f:
	fn = m.G1
	if fn == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bQ
	aG = bU
	aH = bR
	D = bS
	aI = bT
	goto m
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = n
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	m.StepsLeft = b
	return 0
n:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto o
p:
	b3 = m.G0
	aJ = b3 - 16
	m.G0 = aJ
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = b5
	F = b4
	r = aJ
	goto q
r:
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	s = F
	t = E
	G = 67117056
am:
	cf = m.G1
	if cf == 2 {
		goto an
	}
	aj = 0
ao:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto ap
	}
	aL = base.B2i32(s == -2)
aq:
	if cm|aL == 0 {
		goto ar
	}
as:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(aj == aM) != 0 {
		goto at
	}
	ak = s
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	H = ak
aw:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(aj == 1) != 0 {
		goto ax
	}
	aP = H
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cG = m.G1
	if cG == 1 {
		i = c
		j = E
		k = F
		l = D
		n = 0
		goto a
	}
	f = am
	goto s
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	s = cc
	t = cd
	G = ce
	goto am
h:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aR
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = G
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	am = 0
	goto d
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aj = cl
	goto ao
ap:
	aL = 0
	goto aq
ar:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if co != 47 {
		H = s
		goto aw
	}
	goto as
at:
	aN = 0
	m.StepsLeft = b - 1
	cq = Fn9734(m, t, G, aN)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aQ = s
		aR = aN
		goto h
	}
	ak = cq
	goto au
av:
	am = ak
	goto d
ax:
	m.StepsLeft = b - 1
	cu = Fn9719(m, H, t, G)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cv = m.G1
	if cv == aO {
		aQ = H
		aR = aO
		goto h
	}
	aP = cu
	goto ay
az:
	am = aP
	goto d
t:
	u = E
	goto u
v:
	aS = cH
	goto w
x:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto aA
	}
	Q = u
aB:
	di = m.G1
	if Q != 0 {
		goto aC
	}
	a3 = 1
aD:
	if a3 == 0 {
		aF = Q
		goto f
	}
	a4 = Q
	goto y
aA:
	I = 0
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	K = f
	aT = I
	aU = I
	aV = I
aF:
	cT = m.G1
	if cT == 2 {
		goto aG
	}
	aW = I
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
	an = aT
	d = aU
	ao = aV
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	L = an
	aq = ao
aL:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aM
	}
	N = L
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
	a0 = N
aP:
	a1 = a0
aQ:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		i = c
		j = u
		k = f
		l = D
		n = a2
		goto a
	}
	Q = P
	goto aB
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cP
	aT = cR
	aU = cQ
	aV = cS
	goto aF
aS:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	P = 0
	goto b
aG:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aW = cZ
	goto aH
aI:
	m.StepsLeft = b - 1
	aX = Fn9848(m, 40)
	a = m.M
	b = m.StepsLeft
	aY = 0
	an = aY
	d = aX
	ao = base.B2i32(aX == aY)
	goto aJ
aK:
	if ao != 0 {
		a1 = an
		goto aQ
	}
	m.StepsLeft = b - 1
	ap = Fn9848(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if ap != 0 {
		L = ap
		aq = d + 28
		goto aL
	}
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	P = 0
	goto b
aM:
	m.StepsLeft = b - 1
	c3 = Fn9714(m, K, L, 4096, 0, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aS
	}
	N = c3
	goto aN
aO:
	if N == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = K
		a0 = d
		goto aP
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9849(m, c6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[49])) = N
	P = 0
	goto b
aR:
	P = a1
	goto b
aC:
	a3 = di
	goto aD
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a5
	dk = *(*int32)(unsafe.Add(a, _consts[50]))
	v = dk
	g = a5
	goto A
B:
	a6 = dl
	goto C
D:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 2) != 0 {
		goto aT
	}
	x = v
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
	bg = x
	goto E
aT:
	ar = 0
	dn = m.G1
	if dn == 2 {
		goto aW
	}
	a7 = ar
aX:
	du = m.G1
	if du == 2 {
		goto aY
	}
	a8 = ar
aZ:
	dB = m.G1
	if dB == 0 {
		goto a0
	}
	ba = g
	w = a7
	bb = ar
a1:
	dC = m.G1
	if dC == 0 {
		goto a2
	}
a3:
	dD = m.G1
	bc = 0
	if base.B2i32(dD == bc)|base.B2i32(a8 == bc) != 0 {
		goto a4
	}
a5:
	dF = m.G1
	if dF != 0 {
		goto a6
	}
	bd = 1
a7:
	as = bd
i:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dR = m.G1
	if dR == 1 {
		i = c
		j = v
		k = f
		l = g
		n = 2
		goto a
	}
	x = bf
	goto aU
aW:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a7 = dt
	goto aX
a9:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + be
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = w
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + be
	bf = 0
	goto j
aY:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a8 = dA
	goto aZ
a0:
	a9 = g - 33
	ba = a9
	w = 0
	bb = base.B2i32(15 < uint32(a9))
	goto a1
a2:
	if bb != 0 {
		as = w
		goto i
	}
	if int32(1)<<(uint(ba)%32)&33025 == 0 {
		as = w
		goto i
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4580(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a9
	}
	goto a5
a6:
	bd = w
	goto a7
a8:
	bf = as
	goto j
aV:
	if x != 0 {
		bj = x
		goto L
	}
	ag = c
	aD = x
	B = f
	ah = g
	goto g
F:
	R = bg
	goto G
H:
	m.StepsLeft = b - 1
	dV = Fn8105(m, 2372, R)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = c
		j = R
		k = f
		l = g
		n = 3
		goto a
	}
	S = dV
	goto I
J:
	bh = base.B2i32(S == 0)
	if S == 0 {
		ag = c
		aD = bh
		B = f
		ah = g
		goto g
	}
	bi = bh
	goto K
M:
	o = bj
	goto N
O:
	if o != 0 {
		ay = c
		X = f
		goto U
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = d1
	U = d0
	goto P
Q:
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	y = U
	z = T
	V = 67117056
bb:
	eb = m.G1
	if eb == 2 {
		goto bc
	}
	au = 0
bd:
	ei = m.G1
	ej = m.G1
	if ej != 0 {
		goto be
	}
	bk = base.B2i32(y == -2)
bf:
	if ei|bk == 0 {
		goto bg
	}
bh:
	el = m.G1
	bl = 0
	if base.B2i32(el == bl)|base.B2i32(au == bl) != 0 {
		goto bi
	}
	av = y
bj:
	eo = m.G1
	if eo == 0 {
		goto bk
	}
	W = av
bl:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(au == 1) != 0 {
		goto bm
	}
	bo = W
bn:
	es = m.G1
	if es == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eC = m.G1
	if eC == 1 {
		i = T
		j = o
		k = U
		l = g
		n = 4
		goto a
	}
	A = ax
	goto R
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+8))
	y = d8
	z = d9
	V = ea
	goto bb
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bq
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = V
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	ax = 0
	goto e
bc:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	au = eh
	goto bd
be:
	bk = 0
	goto bf
bg:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ek != 47 {
		W = y
		goto bl
	}
	goto bh
bi:
	bm = 0
	m.StepsLeft = b - 1
	em = Fn9734(m, z, V, bm)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bp = y
		bq = bm
		goto k
	}
	av = em
	goto bj
bk:
	ax = av
	goto e
bm:
	m.StepsLeft = b - 1
	eq = Fn9719(m, W, z, V)
	a = m.M
	b = m.StepsLeft
	bn = 1
	er = m.G1
	if er == bn {
		bp = W
		bq = bn
		goto k
	}
	bo = eq
	goto bn
bo:
	ax = bo
	goto e
S:
	br = base.B2i32(A < 0)
	if A < 0 {
		bD = br
		bE = o
		bF = A
		goto Z
	}
	bs = br
	goto T
V:
	Y = 0
	eF = m.G1
	if eF == 2 {
		goto bp
	}
	aa = X
	bt = Y
	bu = Y
	bv = Y
bq:
	eO = m.G1
	if eO == 2 {
		goto br
	}
	bw = Y
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	az = bt
	e = bu
	aA = bv
bu:
	eW = m.G1
	if eW == 0 {
		goto bv
	}
	ab = az
	aC = aA
bw:
	eX = m.G1
	bz = 0
	if base.B2i32(eX == bz)|base.B2i32(bw == bz) != 0 {
		goto bx
	}
	ac = ab
by:
	e0 = m.G1
	if e0 == 0 {
		goto bz
	}
	bA = ac
bA:
	bB = bA
bB:
	e2 = m.G1
	if e2 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fc = m.G1
	if fc == 1 {
		i = ay
		j = o
		k = X
		l = g
		n = 5
		goto a
	}
	af = ae
	goto W
bp:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = eK
	bt = eM
	bu = eL
	bv = eN
	goto bq
bD:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aC
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ae = 0
	goto c
br:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bw = eU
	goto bs
bt:
	m.StepsLeft = b - 1
	bx = Fn9848(m, 40)
	a = m.M
	b = m.StepsLeft
	by = 0
	az = by
	e = bx
	aA = base.B2i32(bx == by)
	goto bu
bv:
	if aA != 0 {
		bB = az
		goto bB
	}
	m.StepsLeft = b - 1
	aB = Fn9848(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	if aB != 0 {
		ab = aB
		aC = e + 28
		goto bw
	}
	m.StepsLeft = b - 1
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
	ae = 0
	goto c
bx:
	m.StepsLeft = b - 1
	eY = Fn9714(m, aa, ab, 4096, 0, aC)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bD
	}
	ac = eY
	goto by
bz:
	if ac == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = aa
		bA = e
		goto bA
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn9849(m, e1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[49])) = ac
	ae = 0
	goto c
bC:
	ae = bB
	goto c
X:
	bC = fd
	goto Y
aa:
	ff = 18890484
	fg = *(*int32)(unsafe.Add(a, _consts[49]))
	bG = ff
	bH = fg
	goto ab
ac:
	aE = aD
	bJ = ag
	goto ad
ae:
	bK = fh
	goto af
ag:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(h == 6) != 0 {
		goto bE
	}
bF:
	goto ah
bE:
	m.StepsLeft = b - 1
	fk = Fn9709(m, B)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = ag
		j = aE
		k = B
		l = ah
		n = 6
		goto a
	}
	goto bF
ai:
	*(*int32)(unsafe.Add(a, _consts[49])) = ah
	goto aj
ak:
	m.G0 = r + 16
	m.StepsLeft = b
	return aF
}
func Fn4429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, be, bf, bg, bh, bi, o, bj, bk, bl, bm, bn, r, s, l, t int32
	var av, bo, bp, bq, br, bs, bt, bu, d, bv, bw, n, aw, bx, ax, by int32
	var bz, u, bA, bB, bC, bD, bE, bF, F, bG, bH, bI, v, G, H, bJ int32
	var bK, bL, bM, bN, bO, bP, I, bQ, ay, bR, bS, J, bT, az, bU, bV int32
	var aA, aB, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4, aC, b5, b6, e int32
	var b7, b8, b9, ca, cb, cc, cd, ce, L, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aD, aE, cn, co, cp, cq, cr, N, cs, ct, cu, w, O, aF, cv int32
	var cw, cx, cy, cz, cA, cB, aG, cC, cD, P, cE, aH, aI, cF, cG, aJ int32
	var cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, cQ, aK, cR, aL, cS, cT int32
	var cU, cV, cW, cX, aM, cY, cZ, c0, c1, c2, aN, c3, c, c4, c5, c6 int32
	var x, c7, R, c8, c9, da, db, dc, S, dd, de, df, T, j, aO, dg int32
	var dh, di, dj, dk, dl, dm, U, dn, do, V, aP, y, dp, dq, dr, aQ int32
	var ds, dt, W, du, z, dv, dw, aR, dx, aS, dy, aT, aU, dz, dA, dB int32
	var dC, dD, dE, X, dF, dG, dH, aV, dI, A, dJ, aW, dK, dL, dM, dN int32
	var dO, Y, dP, dQ, dR, Z, B, aX, dS, dT, dU, dV, dW, dX, dY, aY int32
	var dZ, d0, aa, d1, aZ, d2, d3, d4, d5, d6, d7, d8, d9, ab, ea, eb int32
	var ec, ed, ee, ef, eg, p, eh, ac, ei, ej, ek, el, em, ad, en, eo int32
	var ep, ae, k, a0, eq, er, es, et, eu, ev, ew, af, ex, ey, ag, a1 int32
	var C, ez, eA, eB, a2, eC, eD, ah, eE, ai, eF, eG, a3, eH, eI, a4 int32
	var a5, eJ, eK, eL, eM, eN, eO, aj, eP, eQ, eR, eS, eT, a6, eU, eV int32
	var eW, eX, eY, ak, eZ, e0, e1, al, D, a7, e2, e3, e4, e5, e6, e7 int32
	var e8, a8, e9, fa, am, fb, a9, fc, fd, fe, ff, fg, fh, fi, fj, an int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ao, fu, fv, fw, E, ap int32
	var aq, fx, fy, fz, fA, fB, fC, fD, ar, fE, ba, fF, fG, as, fH, bb int32
	var fI, fJ, bc, bd, fK, fL, fM, fN, fO, fP, at, fQ, fR, fS, fT, fU int32
	var f, g, h, i, fV, fW, fX, fY, fZ, f0, q, f1, f2, f3 int32
	_, _, _ = d2, eG, fc
	au = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	r = l0
	s = l1
	l = l2
	t = l3
	av = au
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	d = au
q:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto r
	}
	n = base.B2i32(s != 20)
s:
	if n != 0 {
		goto t
	}
	aw = 1
u:
	if aw != 0 {
		goto v
	}
	e = r
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	c = n
y:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	x = l
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
	A = x
C:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
E:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 6) != 0 {
		goto F
	}
	p = A
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto H
	}
I:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 8) != 0 {
		goto J
	}
K:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 9) != 0 {
		goto L
	}
M:
	fU = m.G1
	if fU == 0 {
		goto N
	}
	m.StepsLeft = b
	return
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = bj
	s = bn
	l = bk
	t = bl
	av = bm
	goto o
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = i
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	d = bu
	goto q
r:
	n = av
	goto s
t:
	aw = bv
	goto u
v:
	bx = m.G1
	ax = 0
	if base.B2i32(bx == ax)|base.B2i32(d == ax) != 0 {
		goto O
	}
	u = r
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	e = u
	goto w
O:
	m.StepsLeft = b - 1
	by = Fn7668(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		f = r
		g = l
		h = n
		i = 0
		goto a
	}
	u = by
	goto P
Q:
	bB = m.G1
	if bB == 2 {
		goto T
	}
	v = 16845082
	G = 20
	H = u
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	I = 0
W:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(I == ay) != 0 {
		goto X
	}
	J = v
Y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
ac:
	aC = 1
	b5 = m.G1
	if b5 == aC {
		f = u
		g = l
		h = n
		i = aC
		goto a
	}
	goto R
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	v = bG
	G = bH
	H = bI
	goto U
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto ac
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	I = bP
	goto W
X:
	m.StepsLeft = b - 1
	bR = Fn4099(m, v, G, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = v
		aB = 0
		goto b
	}
	J = bR
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4122(m, J)
	a = m.M
	b = m.StepsLeft
	az = 1
	bU = m.G1
	if bU == az {
		aA = J
		aB = az
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	L = 0
ae:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aD = 0
ag:
	if base.B2i32(cf == 0)|base.B2i32(aD == 0) != 0 {
		goto ah
	}
	aL = L
ai:
	cS = m.G1
	if cS == 0 {
		aN = aL
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c3 = m.G1
	if c3 == 1 {
		f = e
		g = l
		h = n
		i = 2
		goto a
	}
	c = aN
	goto y
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	L = ce
	goto ae
aj:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aM
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = L
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aM
	aN = 0
	goto c
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto ag
ah:
	aE = 0
	cn = m.G1
	if cn == 2 {
		goto ak
	}
	w = 16976911
	O = 1
	aF = aE
al:
	cv = m.G1
	if cv == 2 {
		goto am
	}
	aG = aE
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	P = aF
ap:
	cE = m.G1
	aH = 0
	if base.B2i32(cE == aH)|base.B2i32(aG == aH) != 0 {
		goto aq
	}
	aJ = w
ar:
	cH = m.G1
	if cH == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		goto aj
	}
	aL = aK
	goto ai
ak:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	ct = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	w = cs
	O = ct
	aF = cu
	goto al
at:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aK = 0
	goto d
am:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aG = cB
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, _consts[3]))
	P = cD
	goto ap
aq:
	aI = 0
	m.StepsLeft = b - 1
	cF = Fn7552(m, P, w, O, aI)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto at
	}
	aJ = cF
	goto ar
as:
	aK = aJ
	goto d
z:
	m.StepsLeft = b - 1
	c5 = Fn7668(m, l, 4096)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = e
		g = l
		h = c
		i = 3
		goto a
	}
	x = c5
	goto A
B:
	R = 0
	c8 = m.G1
	if c8 == 2 {
		goto au
	}
	T = c
	j = x
	aO = R
av:
	dg = m.G1
	if dg == 2 {
		goto aw
	}
	U = R
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	aP = R
	y = aO
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
aB:
	dr = m.G1
	aQ = 0
	if base.B2i32(dr == aQ)|base.B2i32(U == aQ) != 0 {
		goto aC
	}
	W = j
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
aF:
	z = W
aG:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(U == 1) != 0 {
		goto aH
	}
	aS = z
aI:
	dy = m.G1
	if dy == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dI = m.G1
	if dI == 1 {
		f = e
		g = x
		h = c
		i = 4
		goto a
	}
	A = aV
	goto C
au:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	de = *(*int32)(unsafe.Add(a, uint32(S)+4))
	df = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = dd
	j = de
	aO = df
	goto av
f:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aU
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = y
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	aV = 0
	goto e
aw:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	U = dm
	goto ax
ay:
	do = m.G0
	V = do - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	aP = base.B2i32(j == 0)
	y = V
	goto az
aA:
	if aP != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if dq&31 == 5 {
		z = j
		goto aG
	}
g:
	goto aB
aC:
	m.StepsLeft = b - 1
	ds = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aT = j
		aU = 0
		goto f
	}
	W = ds
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	goto aF
aH:
	m.StepsLeft = b - 1
	dw = Fn7633(m, T, z)
	a = m.M
	b = m.StepsLeft
	aR = 1
	dx = m.G1
	if dx == aR {
		aT = z
		aU = aR
		goto f
	}
	aS = dw
	goto aI
aJ:
	m.G0 = y + 16
	aV = aS
	goto e
D:
	aW = 0
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	Z = c
	B = 16994187
	aX = aW
aL:
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	aY = aW
aN:
	dZ = m.G1
	if dZ == 0 {
		goto aO
	}
	aa = aX
aP:
	d1 = m.G1
	aZ = 0
	if base.B2i32(d1 == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aQ
	}
h:
	ed = m.G1
	if ed == 1 {
		f = e
		g = A
		h = c
		i = 5
		goto a
	}
	goto E
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = dP
	B = dQ
	aX = dR
	goto aL
aR:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto h
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aY = dY
	goto aN
aO:
	m.StepsLeft = b - 1
	d0 = Fn9840(m, B)
	a = m.M
	b = m.StepsLeft
	aa = d0
	goto aP
aQ:
	m.StepsLeft = b - 1
	d2 = Fn7565(m, Z, B, aa)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aR
	}
	goto h
F:
	m.StepsLeft = b - 1
	ef = Fn7668(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = e
		g = A
		h = c
		i = 6
		goto a
	}
	p = ef
	goto G
H:
	ac = 0
	ei = m.G1
	if ei == 2 {
		goto aS
	}
	ae = c
	k = p
	a0 = ac
aT:
	eq = m.G1
	if eq == 2 {
		goto aU
	}
	af = ac
aV:
	ex = m.G1
	if ex == 0 {
		goto aW
	}
	a1 = ac
	C = a0
aX:
	ez = m.G1
	if ez == 0 {
		goto aY
	}
aZ:
	eB = m.G1
	a2 = 0
	if base.B2i32(eB == a2)|base.B2i32(af == a2) != 0 {
		goto a0
	}
	ah = k
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
a3:
	ai = ah
a4:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(af == 1) != 0 {
		goto a5
	}
a6:
	eI = m.G1
	if eI == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		f = e
		g = p
		h = c
		i = 7
		goto a
	}
	goto I
aS:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = en
	k = eo
	a0 = ep
	goto aT
j:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a5
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ae
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = C
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	goto i
aU:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	af = ew
	goto aV
aW:
	ey = m.G0
	ag = ey - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = k
	a1 = base.B2i32(k == 0)
	C = ag
	goto aX
aY:
	if a1 != 0 {
		goto k
	}
	if k&3 != 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA&31 == 5 {
		ai = k
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	eC = Fn6094(m, k, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a4 = k
		a5 = 0
		goto j
	}
	ah = eC
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ah
	goto a3
a5:
	m.StepsLeft = b - 1
	eG = Fn7633(m, ae, ai)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eH = m.G1
	if eH == a3 {
		a4 = ai
		a5 = a3
		goto j
	}
	goto a6
a7:
	m.G0 = C + 16
	goto i
J:
	a6 = 0
	eU = m.G1
	if eU == 2 {
		goto a8
	}
	al = c
	D = 16976825
	a7 = a6
a9:
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	a8 = a6
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	am = a7
bd:
	fb = m.G1
	a9 = 0
	if base.B2i32(fb == a9)|base.B2i32(a8 == a9) != 0 {
		goto be
	}
l:
	fn = m.G1
	if fn == 1 {
		f = e
		g = p
		h = c
		i = 8
		goto a
	}
	goto K
a8:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = eZ
	D = e0
	a7 = e1
	goto a9
bf:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto l
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a8 = e8
	goto bb
bc:
	m.StepsLeft = b - 1
	fa = Fn9840(m, D)
	a = m.M
	b = m.StepsLeft
	am = fa
	goto bd
be:
	m.StepsLeft = b - 1
	fc = Fn7565(m, al, D, am)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bf
	}
	goto l
L:
	fp = m.G1
	if fp == 2 {
		goto bg
	}
	E = e
	ap = s
	aq = c
bh:
	fx = m.G1
	if fx == 2 {
		goto bi
	}
	ar = 0
bj:
	fE = m.G1
	ba = 0
	if base.B2i32(fE == ba)|base.B2i32(ar == ba) != 0 {
		goto bk
	}
	as = E
bl:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
bn:
	fJ = m.G1
	if fJ == 0 {
		goto bo
	}
bp:
	fT = m.G1
	if fT == 1 {
		f = e
		g = p
		h = c
		i = 9
		goto a
	}
	goto M
bg:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	fv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	E = fu
	ap = fv
	aq = fw
	goto bh
m:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bd
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	goto bp
bi:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	ar = fD
	goto bj
bk:
	m.StepsLeft = b - 1
	fF = Fn4099(m, E, ap, aq)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bc = E
		bd = 0
		goto m
	}
	as = fF
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn4122(m, as)
	a = m.M
	b = m.StepsLeft
	bb = 1
	fI = m.G1
	if fI == bb {
		bc = as
		bd = bb
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4514(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, at, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, c, P, Q int32
	var x, R, S, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, T, z, q int32
	var aN, A, U, r, V, aO, B, W, aP, o, C, X, aQ, s, D, E int32
	var aR, aS, Y, aT, aU, aV, aW, Z, aX, aa, aY, ab, F, ac, aZ, t int32
	var e, G, f, a0, b, a1, a2, ad, ae, a3, u, H, af, a4, a5, a6 int32
	var i, a7, ag, ah, v, ai, aj, I, a8, ak, j, k, l, J, K, L int32
	var a9, al, ba, bb, p, am, w, bc, bd, be, N, O, bf, an, bg, bh int32
	var bi, ao, ap, aq, ar, as, bj, bk, bl, bm, bn, bo, n, bp, bq, br int32
	var bs int64
	g = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	P = g
	Q = g
	x = g
	R = g
	S = g
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	y = g
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	z = Q
	q = S
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = P
	e = z
	G = x
	f = R
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	J = t
	K = G
	L = f
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(y == al) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto b
	}
	p = J
	am = K
	w = L
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	N = e
	O = am
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(y == 1) != 0 {
		goto t
	}
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	m.StepsLeft = d
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = ay
	P = az
	Q = aD
	x = aA
	R = aB
	S = aC
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = q
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = d
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	y = aK
	goto h
i:
	aM = m.G0
	T = aM - 16
	m.G0 = T
	z = base.B2i32(c == 0)
	q = T
	goto j
k:
	if z != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	if U == A {
		goto y
	}
	o = U
	C = x
z:
	X = o + 156
	if o != 0 {
		goto A
	}
B:
	s = o
	D = C
	E = X
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aR == 1 {
		goto C
	}
D:
	if s == 0 {
		goto E
	}
	Z = s + 328
F:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aX
G:
	ab = D
	F = E
	ac = aa
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	t = aZ
	e = ac
	G = ab
	f = F
	goto l
I:
	aY = *(*int32)(unsafe.Add(a, uint32(o+328)))
	ab = C
	F = X
	ac = aY
	goto H
y:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	V = 156
	aO = base.B2i32(r == 0)
	if r == 0 {
		s = A
		D = aO
		E = V
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+28)))
	W = base.B2i32(B == 0)
	if B == 0 {
		s = A
		D = W
		E = V
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B+12)))
	o = aP
	C = W
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	if aQ == 0 {
		goto I
	}
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[52]))
	Y = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aT != 0 {
		Z = Y
		goto F
	}
	goto D
E:
	aU = *(*int32)(unsafe.Add(a, _consts[52]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	aa = aW
	goto G
m:
	if t != 0 {
		p = t
		am = G
		w = f
		goto q
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a1 = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		j = b
		k = a1
		l = f
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	ad = 0
	ae = base.B2i32(a2 == ad)
	if ae == ad {
		goto J
	}
	a5 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = a5
		k = ae
		l = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	i = a6
K:
	bs = *(*int64)(unsafe.Add(a, uint32(i+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = base.I32_wrap_i64(int64(uint64(bs*base.I64_extend_i32_u(c-a7)) >> 48))
	ah = int32(1) << (uint(ag) % 32)
	v = i + int32(uint32(ag)>>3)&8188 + 1852
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = ah & ai
	if aj != 0 {
		j = i
		k = aj
		l = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(ah) | int64(ai))
	I = i + 24
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ak = a8 + 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ak)
	j = I
	k = ak
	l = v
a:
	J = j
	K = k
	L = l
	goto n
J:
	a3 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = b
		k = a3
		l = f
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	af = *(*int32)(unsafe.Add(a, uint32(H+36)))
	a4 = base.B2i32(base.B2i32(b&128 == u)&base.B2i32(e != af) == u)
	if base.B2i32(b&128 == u)&base.B2i32(e != af) == u {
		i = H
		goto K
	}
	j = H
	k = a4
	l = f
	goto a
o:
	m.StepsLeft = d - 1
	Fn4512(m, e, c)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ao = J
		ap = e
		aq = K
		ar = L
		as = 0
		goto c
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p+4)))
	N = be
	O = bd
	goto s
t:
	m.StepsLeft = d - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, c, O)
	a = m.M
	d = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		ao = p
		ap = N
		aq = O
		ar = w
		as = an
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	goto b
w:
	m.G0 = q + 16
	goto x
}
func Fn4639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ah, ai, aj, ak, al, am, an, r, ao, ap, aq, ar, as, at, au int32
	var I, av, aw, ax, ay, g, az, J, K, aA, aB, aC, aD, aE, s, aF int32
	var aG, aH, t, d, L, aI, aJ, aK, aL, aM, aN, aO, h, aP, aQ, N int32
	var O, e, aR, aS, aT, u, P, v, Q, aU, i, aV, j, aW, aX, R int32
	var aY, aZ, a0, a1, S, a2, T, a3, k, a4, U, V, a5, a6, w, W int32
	var a7, a8, X, c, l, a9, ba, Y, bb, n, bc, bd, f, be, x, bf int32
	var bg, Z, o, bh, y, aa, bi, bj, z, ab, bk, bl, A, ac, bm, bn int32
	var ad, p, bo, B, C, D, bp, bq, br, E, F, G, bs, bt, bu, bv int32
	var bw, bx, H, by, bz, bA, ae, bB, af, bC, bD, bE, bF, bG, bH, ag int32
	var bI, bJ, bK, bL, bM int32
	q = 0
	ah = m.G1
	if ah == 2 {
		goto j
	}
	r = l0
k:
	ao = m.G1
	if ao == 2 {
		goto l
	}
	I = q
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	g = r
o:
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(I == J) != 0 {
		goto p
	}
	af = g
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = an
	goto k
s:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ag
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ag
	m.StepsLeft = b
	return 0
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	I = au
	goto m
n:
	aw = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax-12)))
	g = ay
	goto o
p:
	K = 0
	aA = m.G1
	if aA == 2 {
		goto t
	}
	t = K
	d = g
	L = q
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	h = q
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	O = K
	e = L
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	k = d
A:
	a4 = m.G1
	U = 0
	if base.B2i32(a4 == U)|base.B2i32(h == U) != 0 {
		goto B
	}
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	w = t
	W = k
E:
	a7 = m.G1
	if a7 != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w+328)))
	X = a8
G:
	c = W
	l = X
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	n = l
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	D = n
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		goto s
	}
	af = ae
	goto q
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = aG
	d = aF
	L = aH
	goto u
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = G
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = e
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	ae = 0
	goto d
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto w
x:
	aQ = m.G0
	N = aQ - 16
	m.G0 = N
	O = base.B2i32(d&255 == 14)
	e = N
	goto y
z:
	if O != 0 {
		goto e
	}
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 == 20 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 != 8 {
		goto b
	}
e:
	u = 0
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	if P == u {
		goto P
	}
	i = P
Q:
	if i != 0 {
		goto R
	}
S:
	j = i
f:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aW == 1 {
		goto T
	}
U:
	if j == 0 {
		goto V
	}
	S = j + 328
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a2
X:
	c = d
	l = T
	goto H
b:
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	k = a3
	goto A
P:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	if v == 0 {
		j = u
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if Q == 0 {
		j = u
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	i = aU
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	if aV == 0 {
		w = i
		W = d
		goto E
	}
	goto S
T:
	aX = *(*int32)(unsafe.Add(a, _consts[52]))
	R = aX + 616
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if aY != 0 {
		S = R
		goto W
	}
	goto U
V:
	aZ = *(*int32)(unsafe.Add(a, _consts[52]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+328)))
	T = a1
	goto X
B:
	V = 0
	m.StepsLeft = b - 1
	Fn3993(m, k, 16845472, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		E = t
		F = k
		G = V
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	X = w
	goto G
I:
	m.StepsLeft = b - 1
	ba = Fn4584(m, l, c, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bb = m.G1
	if bb == Y {
		E = l
		F = c
		G = Y
		goto a
	}
	n = ba
	goto J
K:
	if n != 10 {
		goto Y
	}
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	f = 0
	be = m.G0
	x = be - 16
	if c == f {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 20 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = bg
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	D = bd
	goto L
Y:
	m.G0 = e + 16
	ae = n
	goto d
c:
	if 44799 < uint32(c) {
		goto Z
	}
	Z = 8
aa:
	o = int32(uint32(c) >> (uint(Z) % 32))
	if o == 0 {
		B = f
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(bh) <= uint32(o) {
		B = f
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	aa = y + 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if bi&1 == 0 {
		goto ab
	}
	z = aa
ac:
	ab = int32(uint32(o) >> 9)
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bk) <= uint32(ab) {
		p = f
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = *(*int32)(unsafe.Add(a, uint32(bl+ab<<2)))
	if A == 0 {
		p = f
		goto i
	}
	ac = A + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if bm&1 != 0 {
		goto ad
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bn
ae:
	p = ad + o&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = x + 12
	if p == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+4)))
	B = bo
h:
	C = B
	goto g
Z:
	Z = 12
	goto aa
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = bj
	goto ac
ad:
	ad = ac
	goto ae
af:
	C = 0
	goto g
M:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16996398, e)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		E = D
		F = c
		G = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return af
}
func Fn4883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ck, cl, cm, cn, co, c, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, a8, k, l, a9, w, x, n, U, o, p, cz, cA, cB, cC, cD int32
	var cE, cF, q, cG, cH, V, W, r, cI, ba, ay, cJ, cK, cL, cM, cN int32
	var bb, cO, cP, X, bc, cQ, cR, cS, cT, cU, cV, cW, bd, cX, be, h int32
	var bf, cY, cZ, c0, bg, c1, c2, az, c3, bh, c4, c5, c6, c7, c8, c9 int32
	var da, bi, db, dc, dd, bj, de, aA, df, aB, dg, dh, di, dj, dk, bk int32
	var dl, dm, aC, bl, dn, aD, do, dp, dq, dr, ds, dt, du, dv, bm, dw int32
	var dx, aE, dy, bn, dz, dA, aF, dB, dC, dD, dE, dF, dG, bo, dH, dI int32
	var dJ, bp, bq, dK, y, dL, dM, Y, dN, Z, dO, z, dP, dQ, dR, dS int32
	var dT, aa, dU, dV, dW, dX, ab, br, bs, bt, dY, dZ, d0, d1, d2, d3 int32
	var d4, bu, d5, d6, aG, bv, bw, bx, by, bz, d7, ac, d8, bA, ad, bB int32
	var ae, d9, bC, ea, bD, bE, bF, bG, bH, eb, aH, aI, ec, bI, ed, ee int32
	var ef, eg, eh, ei, ej, ek, af, el, em, en, eo, bJ, ep, bK, bL, ag int32
	var ah, aJ, aK, eq, aL, bM, A, s, B, aM, bN, bO, i, t, er, bP int32
	var bQ, es, aN, f, C, ai, et, bR, g, eu, aj, ev, ak, ew, al, ex int32
	var aO, u, bS, bT, bU, bV, aP, bW, bX, bY, aQ, bZ, b0, ey, D, E int32
	var ez, eA, eB, aR, b1, aS, v, aT, F, b2, aU, b3, b4, am, an, b5 int32
	var b6, eC, ao, b7, G, ap, aq, eD, aV, eE, eF, eG, eH, eI, ar, eJ int32
	var eK, eL, eM, as, aW, b8, b9, eN, eO, eP, eQ, eR, eS, eT, ca, eU int32
	var eV, eW, aX, aY, eX, cb, eY, eZ, cc, e0, e1, e2, e3, e4, e5, e6 int32
	var at, e7, e8, e9, cd, fa, aZ, fb, au, j, H, I, fc, ce, a0, cf int32
	var cg, a1, av, a2, a3, aw, a4, a5, a6, fd, fe, ax, ff, fg, a7, fh int32
	var ch, fi, fj, fk, fl, ci, fm, J, K, L, N, O, P, Q, R, S int32
	var T, fn, fo, fp, fq, fr, fs, d, ft, fu, fv, cj int32
	e = 0
	ck = m.G1
	if ck == 2 {
		goto p
	}
	a8 = l0
	k = l1
	l = e
	a9 = e
	w = e
	x = e
	n = e
	U = e
	o = e
	p = e
q:
	cz = m.G1
	if cz == 2 {
		goto r
	}
	q = e
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	W = a8
	r = a9
u:
	cI = m.G1
	ba = 0
	if base.B2i32(cI == ba)|base.B2i32(q == ba) != 0 {
		goto v
	}
	aA = W
w:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	y = U
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	Y = aA
A:
	dN = m.G1
	if dN == 0 {
		goto B
	}
	Z = Y
C:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
E:
	bJ = Z
F:
	ep = m.G1
	if ep == 0 {
		goto G
	}
	ag = bJ
	ah = k
	aJ = w
	aK = x
H:
	eq = m.G1
	if eq == 0 {
		goto I
	}
	bM = ag
	A = n
	s = o
	B = p
J:
	aM = bM
	bN = ah
	bO = l
	i = aJ
	t = aK
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto L
	}
	f = aM
	C = bN
	ai = bO
M:
	et = m.G1
	if et == 0 {
		goto N
	}
	G = f
	ap = C
	aq = ai
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(q == 3) != 0 {
		goto P
	}
	aZ = t
Q:
	fb = m.G1
	if fb == 0 {
		a1 = G
		av = ap
		a2 = aq
		a3 = i
		aw = aZ
		a4 = A
		a5 = s
		a6 = B
		goto f
	}
	au = G
	j = ap
	H = aq
	I = aZ
d:
	fc = m.G1
	if fc == 0 {
		goto R
	}
	cf = au
	cg = i
S:
	a1 = cf
	av = j
	a2 = H
	a3 = cg
	aw = I
	a4 = A
	a5 = s
	a6 = B
f:
	fd = m.G1
	if fd == 0 {
		goto T
	}
U:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 4) != 0 {
		goto V
	}
	ci = av
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 40
	co = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = cp
	k = cy
	l = cq
	a9 = cr
	w = cs
	x = ct
	n = cu
	U = cv
	o = cw
	p = cx
	goto q
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = T
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 40
	m.StepsLeft = b
	return 0
r:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	q = cF
	goto s
t:
	cH = m.G0
	V = cH - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = k
	W = V + 12
	r = V
	goto u
v:
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto Y
	}
	X = W
	bc = ay
Z:
	cQ = m.G1
	if cQ == 2 {
		goto aa
	}
	bd = ay
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	h = bc
	bf = ay
ad:
	cY = m.G1
	if cY == 0 {
		goto ae
	}
af:
	c0 = m.G1
	bg = 0
	if base.B2i32(c0 == bg)|base.B2i32(bd == bg) != 0 {
		goto ag
	}
	az = h
ah:
	c3 = m.G1
	if c3 == 0 {
		goto ai
	}
aj:
	bh = az
ak:
	c4 = m.G1
	if c4 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		J = W
		K = k
		L = l
		N = w
		O = x
		P = n
		Q = U
		R = o
		S = p
		T = 0
		goto a
	}
	aA = bj
	goto w
Y:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = cO
	bc = cP
	goto Z
am:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = X
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = h
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bj = 0
	goto g
aa:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bd = cW
	goto ab
ac:
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	h = be
	bf = base.B2i32(be == 0)
	goto ad
ae:
	if bf != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cZ&31 == 5 {
		bh = h
		goto ak
	}
h:
	goto af
ag:
	m.StepsLeft = b - 1
	c1 = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto am
	}
	az = c1
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(X))) = az
	goto aj
al:
	bj = bh
	goto g
x:
	aB = 0
	dg = m.G1
	if dg == 2 {
		goto an
	}
	aC = aB
	bl = aB
ao:
	dn = m.G1
	if dn != 0 {
		goto ap
	}
	aD = 0
aq:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto ar
	}
	bm = aB
as:
	if base.B2i32(do == 0)|base.B2i32(bm == 0) != 0 {
		goto at
	}
	aE = aC
au:
	dy = m.G1
	if dy == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bq = 1
	dK = m.G1
	if dK == bq {
		J = aA
		K = k
		L = l
		N = w
		O = x
		P = n
		Q = U
		R = o
		S = p
		T = bq
		goto a
	}
	y = bp
	goto y
an:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)))
	dm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aC = dm
	bl = dl
	goto ao
aw:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aD
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aC
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	bp = 0
	goto i
ap:
	aD = bl
	goto aq
ar:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bm = dv
	goto as
at:
	m.StepsLeft = b - 1
	dw = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aw
	}
	aE = dw
	goto au
av:
	if aE < 0 {
		aF = aD
		goto j
	}
	bn = aE & 16777215
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	if dz <= bn {
		aF = 0
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[7])))
	aF = dA
j:
	bp = aF
	goto i
z:
	dM = *(*int32)(unsafe.Add(a, _consts[37]))
	Y = dM
	goto A
B:
	if Y != 0 {
		bJ = Y
		goto F
	}
	Z = r + 8
	goto C
D:
	z = 0
	dP = m.G1
	if dP == 2 {
		goto ax
	}
	ab = Z
	br = z
	bs = z
	bt = z
ay:
	dY = m.G1
	if dY == 2 {
		goto az
	}
	bu = z
aA:
	d5 = m.G1
	if d5 == 0 {
		goto aB
	}
	bA = z
	ad = br
	bB = bs
	ae = bt
aC:
	d9 = m.G1
	if d9 == 0 {
		goto aD
	}
	aI = bB
aE:
	ec = m.G1
	bI = 0
	if base.B2i32(ec == bI)|base.B2i32(bu == bI) != 0 {
		goto aF
	}
k:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
l:
	eo = m.G1
	if eo == 1 {
		J = Z
		K = k
		L = l
		N = w
		O = x
		P = n
		Q = y
		R = o
		S = p
		T = 2
		goto a
	}
	goto E
ax:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	dV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = dU
	br = dX
	bs = dV
	bt = dW
	goto ay
aH:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	goto l
az:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bu = d4
	goto aA
aB:
	d6 = m.G0
	aG = d6 - 16
	m.G0 = aG
	bv = *(*int32)(unsafe.Add(a, _consts[52]))
	bw = *(*int32)(unsafe.Add(a, _consts[37]))
	if bw != 0 {
		ac = bw
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bx
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	if bz == by {
		ac = by
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	ac = d7
m:
	d8 = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	bA = base.B2i32(ac != d8)
	ad = aG
	bB = ac
	ae = bv
	goto aC
aD:
	if bA == 0 {
		goto aI
	}
	bE = *(*int32)(unsafe.Add(a, _consts[37]))
	if bE != 0 {
		aH = bE
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		aH = bG
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aH = eb
n:
	aI = aH
	goto aE
aI:
	bC = ae + 48
	ea = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = ea + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD
	goto k
aF:
	m.StepsLeft = b - 1
	Fn9086(m, aI, ae, ab)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aH
	}
	goto k
aG:
	m.G0 = ad + 16
	goto l
G:
	bK = *(*int32)(unsafe.Add(a, _consts[56]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ag = base.B2i32(bL == 0)
	ah = bK
	aJ = bL
	aK = 2
	goto H
I:
	if ag != 0 {
		a1 = ag
		av = ah
		a2 = l
		a3 = aJ
		aw = aK
		a4 = n
		a5 = o
		a6 = p
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = ah + 4
	A = aL
	s = aL + 16
	B = aL + 12
	goto J
L:
	bP = 61
	m.StepsLeft = b - 1
	bQ = Fn9834(m, i, bP)
	a = m.M
	b = m.StepsLeft
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if es == bP {
		goto aJ
	}
	aN = 0
aK:
	f = aN
	C = aM
	ai = base.B2i32(aN == 0)
	goto M
aJ:
	aN = bQ
	goto aK
N:
	if ai != 0 {
		au = f
		j = C
		H = ai
		I = t
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	g = f + 1
	if g&3 == 0 {
		u = g
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eu == 0 {
		goto aL
	}
	aj = f + 2
	if aj&3 == 0 {
		u = aj
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ev == 0 {
		D = aj
		goto c
	}
	cj = 3
	ak = f + cj
	if ak&cj == 0 {
		u = ak
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ew == 0 {
		D = ak
		goto c
	}
	al = f + 4
	if al&3 == 0 {
		u = al
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ex == 0 {
		D = al
		goto c
	}
	aO = f + 5
	if aO&3 != 0 {
		D = aO
		goto c
	}
	u = aO
b:
	bS = u - 5
	bT = u - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 4
	bV = bS + bU
	aP = bT + bU
	bW = *(*int32)(unsafe.Add(a, uint32(aP)))
	bX = -2139062144
	if (16843008-bW|bW)&bX == bX {
		bS = bV
		bT = aP
		goto aM
	}
	bY = bV
	aQ = aP
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 1
	b0 = bY + bZ
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ey != 0 {
		bY = b0
		aQ = aQ + bZ
		goto aN
	}
	D = b0
c:
	E = D - g
aO:
	ez = base.B2i32(bR != E)
	if bR != E {
		au = g
		j = C
		H = ez
		I = t
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if eA&32 != 0 {
		goto aP
	}
	aR = s
aQ:
	if E == 0 {
		goto aR
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b1 == 0 {
		goto aS
	}
	aS = f + 2
	v = aR
	aT = E - 1
	F = b1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F != b2 {
		am = v
		an = F
		goto e
	}
	if b2 == 0 {
		am = v
		an = F
		goto e
	}
	if aT == 0 {
		am = v
		an = F
		goto e
	}
	aU = 1
	b3 = v + aU
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if b4 != 0 {
		aS = aS + aU
		v = b3
		aT = aT - aU
		F = b4
		goto aT
	}
	am = b3
	an = 0
e:
	b5 = am
	b6 = an
aU:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	ao = b6 - eC
aV:
	if ao != 0 {
		au = g
		j = C
		H = ao
		I = t
		goto d
	}
	b7 = i ^ -1
	G = b7 + g
	ap = b7
	aq = ao
	goto O
aL:
	E = 0
	goto aO
aP:
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = eB
	goto aQ
aR:
	ao = 0
	goto aV
aS:
	b5 = aR
	b6 = 0
	goto aU
P:
	aV = 0
	eE = m.G1
	if eE == 2 {
		goto aW
	}
	as = i
	aW = G
	b8 = aV
	b9 = aV
aX:
	eN = m.G1
	if eN == 2 {
		goto aY
	}
	ca = aV
aZ:
	eU = m.G1
	if eU == 0 {
		goto a0
	}
	aX = b8
	aY = b9
a1:
	eX = m.G1
	cb = 0
	if base.B2i32(eX == cb)|base.B2i32(ca == cb) != 0 {
		goto a2
	}
	cc = as
a3:
	e0 = m.G1
	if e0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fa = m.G1
	if fa == 1 {
		J = G
		K = ap
		L = aq
		N = i
		O = t
		P = A
		Q = y
		R = s
		S = B
		T = 3
		goto a
	}
	aZ = cd
	goto Q
aW:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = eJ
	aW = eK
	b8 = eM
	b9 = eL
	goto aX
a5:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aX
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 16
	cd = 0
	goto o
aY:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	ca = eT
	goto aZ
a0:
	eV = *(*int32)(unsafe.Add(a, _consts[2]))
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = eW
	aY = eV
	goto a1
a2:
	m.StepsLeft = b - 1
	eY = Fn7527(m, aX, as, aW, aY)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a5
	}
	cc = eY
	goto a3
a4:
	cd = cc
	goto o
R:
	ce = j + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 != 0 {
		aM = ce
		bN = j
		bO = H
		i = a0
		t = I
		goto K
	}
	cf = ce
	cg = a0
	goto S
T:
	fe = *(*int32)(unsafe.Add(a, _consts[37]))
	if fe == 0 {
		goto a6
	}
a7:
	goto U
a6:
	ax = *(*int32)(unsafe.Add(a, _consts[52]))
	ff = *(*int32)(unsafe.Add(a, uint32(ax+184)))
	fg = *(*int32)(unsafe.Add(a, uint32(ax+44)))
	if ff == fg {
	}
	a7 = ax + 48
	fh = *(*int32)(unsafe.Add(a, uint32(a7)))
	ch = fh - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ch
	fi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fi == 0 {
		goto a8
	}
a9:
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(ax+44))) = 0
	goto a9
V:
	m.StepsLeft = b - 1
	fk = Fn4806(m, aw, y)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		J = a1
		K = av
		L = a2
		N = a3
		O = aw
		P = a4
		Q = y
		R = a5
		S = a6
		T = 4
		goto a
	}
	ci = fk
	goto W
X:
	m.G0 = r + 16
	m.StepsLeft = b
	return ci
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a5, a6, a7, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, aa, n, B, C, an, ao, D, E, ab, F, bk, bl, bm, bn, bo int32
	var bp, bq, o, br, ap, aq, G, p, bs, ar, as, bt, bu, bv, bw, bx int32
	var at, by, bz, H, au, bA, bB, bC, bD, bE, bF, bG, av, bH, bI, ac int32
	var bJ, aw, bK, bL, ax, bM, bN, bO, bP, bQ, bR, bS, ay, bT, bU, bV int32
	var az, bW, i, bX, I, bY, aA, aB, j, aC, g, aD, k, bZ, ad, aE int32
	var b0, aF, l, c, b1, b2, J, b3, ae, b4, b5, b6, b7, b8, q, b9 int32
	var ca, cb, cc, cd, af, ag, K, aG, aH, ce, cf, cg, ch, ci, cj, ck int32
	var aI, cl, cm, ah, aJ, cn, co, cp, ai, aj, cq, aK, cr, cs, aL, ct int32
	var cu, cv, cw, cx, cy, cz, r, cA, cB, cC, aM, aN, cD, d, cE, cF int32
	var aO, aP, ak, L, N, cG, O, al, am, cH, cI, cJ, aQ, cK, aR, cL int32
	var P, aS, aT, aU, Q, R, S, T, cM, cN, cO, aV, cP, U, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, cQ, s, V, W, X, Y, Z, cR, cS int32
	var cT, t, u, v, w, x, y, z, A, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	h = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	aa = l0
	n = l1
	B = l2
	C = h
	an = h
	ao = h
	D = h
	E = h
	ab = h
	F = h
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	o = h
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	G = an
	p = ao
j:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(o == ar) != 0 {
		goto k
	}
	i = ab
l:
	bX = m.G1
	if bX == 0 {
		goto m
	}
	I = B
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	aA = D
p:
	aB = I
	j = C
	aC = G
	g = aA
	aD = E
	k = F
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	aF = aB
	l = aC
	c = aD
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	J = aF
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	d = J
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	ak = j
	L = l
	N = k
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	am = ak
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	aQ = am
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	aT = aQ
	aU = L
G:
	Q = d
	R = aT
	S = aU
	T = N
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aV = Q
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	aX = aV
	aY = g
L:
	aZ = aX
	a0 = R
	a1 = S
	a2 = aY
	a3 = c
	a4 = T
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	s = aZ
	V = a0
	W = a1
	X = a2
	Y = a3
	Z = a4
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 4) != 0 {
		goto O
	}
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 40
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = ba
	n = bj
	B = bb
	C = bc
	an = bd
	ao = be
	D = bf
	E = bg
	ab = bh
	F = bi
	goto f
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = A
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 40
	m.StepsLeft = b
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = bq
	goto h
i:
	ap = m.G0
	aq = ap - 16
	m.G0 = aq
	G = ap
	p = aq
	goto j
k:
	as = 0
	bt = m.G1
	if bt == 2 {
		goto R
	}
	H = n
	au = as
S:
	bA = m.G1
	if bA == 2 {
		goto T
	}
	av = as
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
	ac = au
W:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(av == aw) != 0 {
		goto X
	}
	ax = H
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		t = B
		u = C
		v = G
		w = D
		x = E
		y = ab
		z = F
		A = 0
		goto a
	}
	i = az
	goto l
R:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	H = by
	au = bz
	goto S
aa:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = H
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	az = 0
	goto c
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	av = bG
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = bI
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn3063(m, ac, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto aa
	}
	ax = bK
	goto Y
Z:
	az = ax
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	I = base.B2i32(n == 0)
	goto n
o:
	if I != 0 {
		aZ = I
		a0 = C
		a1 = G
		a2 = D
		a3 = E
		a4 = F
		goto M
	}
	aA = 0
	goto p
r:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = ad + 4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aE
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aF = ad
	l = aE
	c = b0
	goto s
t:
	if c != 0 {
		b2 = *(*int32)(unsafe.Add(a, _consts[58]))
		J = b2
		goto u
	}
	Q = 2
	R = j
	S = l
	T = k
	goto H
v:
	ae = 0
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	af = J
	ag = 8
	K = 17968780
	aG = ae
	aH = ae
ac:
	ce = m.G1
	if ce == 2 {
		goto ad
	}
	aI = ae
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	ai = aG
	aj = aH
ag:
	cq = m.G1
	aK = 0
	if base.B2i32(cq == aK)|base.B2i32(aI == aK) != 0 {
		goto ah
	}
	aL = K
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = 1
	cD = m.G1
	if cD == aN {
		t = J
		u = j
		v = l
		w = g
		x = c
		y = i
		z = k
		A = aN
		goto a
	}
	d = aM
	goto w
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = b9
	ag = ca
	K = cb
	aG = cd
	aH = cc
	goto ac
ak:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ai
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	aM = 0
	goto d
ad:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aI = ck
	goto ae
af:
	cm = m.G0
	ah = cm - 16
	m.G0 = ah
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aJ
	cn = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+328)))
	ai = cp
	aj = ah
	goto ag
ah:
	m.StepsLeft = b - 1
	cr = Fn4474(m, ai, af, ag, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ak
	}
	aL = cr
	goto ai
aj:
	m.G0 = aj + 16
	aM = aL
	goto d
x:
	if d == 0 {
		s = d
		V = j
		W = l
		X = g
		Y = c
		Z = k
		goto b
	}
	if d&3 != 0 {
		s = d
		V = j
		W = l
		X = g
		Y = c
		Z = k
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cF&31 != 12 {
		s = d
		V = j
		W = l
		X = g
		Y = c
		Z = k
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = aO & -2
	ak = aP
	L = aP
	N = aO
	goto y
z:
	O = ak
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17968780 {
		aQ = O
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if al != 0 {
		O = al
		goto al
	}
	am = al
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, L, 17968780)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		t = d
		u = am
		v = L
		w = g
		x = c
		y = i
		z = N
		A = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aR = d + 20
	if N&1 == 0 {
		goto am
	}
	P = aR
an:
	*(*int32)(unsafe.Add(a, uint32(P))) = aa
	aS = P + 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = c
	aT = P
	aU = aS
	goto G
am:
	cL = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = cL
	goto an
I:
	m.StepsLeft = b - 1
	cN = Fn3077(m, i, Q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		t = Q
		u = R
		v = S
		w = g
		x = c
		y = i
		z = T
		A = 3
		goto a
	}
	aV = cN
	goto J
K:
	U = g + 1
	aW = base.B2i32(U != n)
	if U != n {
		aB = aW
		j = R
		aC = S
		g = U
		aD = c
		k = T
		goto q
	}
	aX = aW
	aY = U
	goto L
N:
	m.G0 = p + 16
	m.StepsLeft = b
	return i
O:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16885251)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		t = s
		u = V
		v = W
		w = X
		x = Y
		y = i
		z = Z
		A = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5091(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, a8, a9, d, al int32
	var T, U, V, am, W, ba, bb, bc, bd, be, bf, bg, l, bh, bi, an int32
	var bj, A, n, bk, B, ao, bl, ap, o, aq, f, X, j, g, ar, bm int32
	var Y, C, as, bn, D, Z, bo, at, bp, bq, E, aa, br, au, av, aw int32
	var bs, ax, e, c, bt, bu, ay, bv, F, bw, G, H, az, I, p, bx int32
	var ab, by, bz, bA, bB, bC, aA, bD, bE, aB, aC, bF, bG, bH, bI, bJ int32
	var bK, bL, aD, bM, bN, aE, bO, ac, J, bP, aF, ad, ae, aG, bQ, q int32
	var bR, bS, K, bT, aH, af, bU, aI, r, aJ, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aK, b3, b4, b5, b6, b7, b8, b9, L, ca, ag, aL, cb, aM int32
	var ah, aN, aO, aP, aQ, cc, N, O, P, Q, s, R, cd, aR, ce, cf int32
	var cg, ch, ci, aS, cj, ck, S, ai, cl, cm, cn, co, cp, cq, cr, aj int32
	var cs, aT, ct, cu, ak, cv, aU, cw, cx, aV, aW, cy, cz, cA, cB, cC int32
	var cD, aX, cE, cF, cG, cH, cI, t, u, v, w, x, y, z, cJ, cK int32
	var cL, cM, cN, cO, k, cP, cQ, cR int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	d = l0
	al = h
	T = h
	U = h
	V = h
	am = h
	W = h
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	l = h
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	A = al
	n = am
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	o = A
	aq = h
	f = T
	X = U
	j = V
	g = W
	ar = h
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	D = d
	Z = X
s:
	bo = m.G1
	at = 0
	if base.B2i32(bo == at)|base.B2i32(l == at) != 0 {
		goto t
	}
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	E = D
	aa = Z
e:
	br = m.G1
	if br == 0 {
		goto w
	}
	au = E
	av = aa
x:
	if g != 0 {
		goto y
	}
	aw = 16958727
z:
	bs = m.G1
	if bs != 0 {
		goto A
	}
	ax = aw
B:
	e = au
	c = ax
b:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	F = o
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	I = F
	p = j
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
H:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	L = I
J:
	ca = m.G1
	if ca|L == 0 {
		N = e
		O = L
		P = f
		Q = c
		s = p
		R = g
		goto d
	}
	ag = L
	aL = p
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
M:
	aM = e
	ah = ag
	aN = f
	aO = c
	aP = aL
	aQ = g
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	N = aM
	O = ah
	P = aN
	Q = aO
	s = aP
	R = aQ
d:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	cI = m.G1
	if cI == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d = a3
	al = a4
	T = a9
	U = a5
	V = a6
	am = a7
	W = a8
	goto k
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = z
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	l = bg
	goto m
n:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = bj
	n = an
	goto o
p:
	if A != 0 {
		aM = d
		ah = A
		aN = T
		aO = U
		aP = V
		aQ = W
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ao = int32(uint32(B)>>6) & 1
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(B&3<<2)+uint32(_consts[59])))
	o = B
	aq = ao
	f = bl
	X = base.B2i32(ao == 0)
	j = int32(uint32(ap) >> 26)
	g = B << 4 & 32768
	ar = ap
	goto q
r:
	if X == 0 {
		goto S
	}
	C = 16783898
	switch j - 1 {
	case 0:
		E = d
		aa = C
		goto e
	case 1, 2:
		goto f
	case 3:
		e = d
		c = C
		goto b
	case 4:
		au = d
		av = C
		goto x
	default:
		as = C
	}
T:
	*(*int32)(unsafe.Add(a, uint32(n))) = ar | (aq | (g | o<<5&4096))
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	D = bn
	Z = as
	goto s
f:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Y = 16910830
	switch j - 1 {
	case 0:
		E = d
		aa = Y
		goto e
	case 1, 2:
		goto f
	case 3:
		e = d
		c = Y
		goto b
	case 4:
	default:
		as = Y
		goto T
	}
	e = d
	c = 16958742
	goto b
t:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16783103, n)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = D
		u = o
		v = f
		w = Z
		x = j
		y = g
		z = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e = E
	c = 16832104
	goto b
y:
	aw = 16958712
	goto z
A:
	ax = av
	goto B
C:
	m.StepsLeft = b - 1
	bu = Fn9798(m, f, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bv = m.G1
	if bv == ay {
		t = e
		u = o
		v = f
		w = c
		x = j
		y = g
		z = ay
		goto a
	}
	F = bu
	goto D
E:
	if F != 0 {
		ag = F
		aL = j
		goto K
	}
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	H = G - 33
	if 15 < uint32(H) {
		N = e
		O = H
		P = f
		Q = c
		s = G
		R = g
		goto d
	}
	az = base.B2i32(int32(1)<<(uint(H)%32)&33025 == 0)
	if int32(1)<<(uint(H)%32)&33025 == 0 {
		N = e
		O = az
		P = f
		Q = c
		s = G
		R = g
		goto d
	}
	I = az
	p = G
	goto F
G:
	ab = 0
	by = m.G1
	if by == 2 {
		goto U
	}
	aB = ab
	aC = ab
V:
	bF = m.G1
	if bF == 2 {
		goto W
	}
	aD = ab
X:
	bM = m.G1
	if bM == 0 {
		goto Y
	}
	ac = aB
	J = aC
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	af = ac
ab:
	bU = m.G1
	aI = 0
	if base.B2i32(bU == aI)|base.B2i32(aD == aI) != 0 {
		goto ac
	}
g:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
h:
	b6 = m.G1
	if b6 == 1 {
		t = e
		u = I
		v = f
		w = c
		x = p
		y = g
		z = 2
		goto a
	}
	goto H
U:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = bD
	aC = bE
	goto V
ae:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aJ
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = af
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = J
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	goto h
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aD = bL
	goto X
Y:
	bN = m.G0
	aE = bN - 16
	m.G0 = aE
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = base.B2i32(bO == 0)
	J = aE
	goto Z
aa:
	if ac != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[37]))
	if aF == 0 {
		goto af
	}
	q = aF
ag:
	if q == 0 {
		K = q
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[39]))
	if bR != 0 {
		K = q
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q+328)))
	aH = bS
ah:
	af = aH
	goto ab
c:
	m.StepsLeft = b - 1
	bT = Fn4448(m, K)
	a = m.M
	b = m.StepsLeft
	aH = bT
	goto ah
af:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ad
	ae = 0
	if ad == ae {
		K = ae
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if aG == 0 {
		K = ae
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	q = bQ
	goto ag
ac:
	r = 1
	aJ = 0
	m.StepsLeft = b - 1
	Fn4577(m, af, r, r, r, aJ, r)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == r {
		goto ae
	}
	goto g
ad:
	m.G0 = J + 16
	goto h
I:
	m.StepsLeft = b - 1
	b8 = Fn9798(m, f, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		t = e
		u = I
		v = f
		w = c
		x = p
		y = g
		z = 3
		goto a
	}
	L = b8
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ag
	goto M
O:
	m.G0 = n + 16
	m.StepsLeft = b
	return ah
P:
	aR = 0
	ce = m.G1
	if ce == 2 {
		goto ai
	}
	S = s
	ai = aR
aj:
	cl = m.G1
	if cl == 2 {
		goto ak
	}
	aj = aR
al:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(aj == aT) != 0 {
		goto am
	}
	ak = S
an:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(aj == 1) != 0 {
		goto ao
	}
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
ar:
	cH = m.G1
	if cH == 1 {
		t = N
		u = O
		v = P
		w = Q
		x = s
		y = R
		z = 4
		goto a
	}
	goto Q
ai:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	S = cj
	ai = ck
	goto aj
i:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aW
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ai
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	goto ar
ak:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aj = cr
	goto al
am:
	m.StepsLeft = b - 1
	ct = Fn4092(m, S, ai)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aV = S
		aW = 0
		goto i
	}
	ak = ct
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4122(m, ak)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		aV = ak
		aW = aU
		goto i
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5153(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aE, aF, aG, aH, aI, X, aJ, aK, d, Y, aL, aM, aN, aO, aP int32
	var aQ, aR, e, aS, k, aT, w, l, aU, Z, x, aV, aa, aW, aX, n int32
	var ab, ac, c, y, aY, ad, aZ, a0, a1, p, a2, z, A, a3, B, a4 int32
	var a5, a6, a7, a8, ae, a9, ba, af, ag, bb, bc, bd, be, bf, bg, bh int32
	var ah, bi, bj, q, bk, C, ai, bl, bm, D, E, r, bn, aj, bo, bp int32
	var F, bq, ak, br, bs, al, s, bt, bu, bv, bw, bx, by, bz, am, bA int32
	var bB, bC, G, bD, an, i, bE, bF, bG, bH, bI, bJ, H, bK, j, o int32
	var bL, bM, bN, ao, I, bO, bP, t, bQ, bR, bS, J, u, bT, K, bU int32
	var bV, bW, bX, bY, ap, bZ, b0, aq, ar, b1, b2, b3, b4, b5, b6, b7 int32
	var as, b8, b9, L, at, N, O, ca, au, cb, cc, cd, ce, cf, cg, ch int32
	var ci, av, cj, ck, cl, cm, cn, co, v, cp, cq, cr, P, Q, cs, R int32
	var ct, cu, cv, cw, cx, aw, cy, cz, ax, ay, cA, cB, cC, cD, cE, cF int32
	var cG, az, cH, cI, S, aA, T, U, cJ, aB, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aC, cS, cT, cU, cV, cW, cX, V, cY, cZ, c0, f, g, h int32
	var c1, c2, c3, c4, c5, c6, aD, c7, c8, c9 int32
	W = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = l0
	Y = W
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	e = W
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	k = base.B2i32(d == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	l = k
o:
	aU = m.G1
	if l != 0 {
		goto p
	}
	Z = 1
q:
	x = 0
	aV = m.G1
	if base.B2i32(aV == x)|base.B2i32(e == x) != 0 {
		goto r
	}
	aa = x
s:
	if aa != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	c = d
	y = l
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	p = y
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	A = p
C:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	an = A
E:
	i = an
e:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	H = c
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	j = H
	o = i
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	ao = j
	I = o
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	t = ao
P:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	J = t
	u = I
T:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	v = J
X:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	P = v
	Q = u
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	cW = m.G1
	if cW == 0 {
		goto ae
	}
	V = P
af:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = aJ
	Y = aK
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = h
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = f
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = g
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = aR
	goto k
l:
	k = Y
	goto m
n:
	if k != 0 {
		j = d
		o = k
		goto b
	}
	if d&3 != 0 {
		j = d
		o = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&2048 != 0 {
		j = d
		o = w
		goto b
	}
	l = base.B2i32(w&16415 != 16389)
	goto o
p:
	Z = aU
	goto q
r:
	aa = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = d
		g = l
		h = 0
		goto a
	}
	goto u
v:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		ao = n
		I = l
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ac = base.B2i32(ab < 0)
	if ab < 0 {
		J = n
		u = ac
		goto T
	}
	c = n
	y = ac
	goto w
x:
	m.StepsLeft = b - 1
	Fn5016(m, c)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aZ = m.G1
	if aZ == ad {
		f = c
		g = y
		h = ad
		goto a
	}
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+72)))
	p = a1
	goto A
B:
	if p != 0 {
		i = p
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if z != 0 {
		i = z
		goto e
	}
	A = z
	goto C
D:
	B = 0
	a4 = m.G1
	if a4 == 2 {
		goto aj
	}
	af = B
	ag = B
ak:
	bb = m.G1
	if bb == 2 {
		goto al
	}
	ah = B
am:
	bi = m.G1
	if bi == 0 {
		goto an
	}
	q = ag
ao:
	bk = m.G1
	if bk == 0 {
		goto ap
	}
	E = af
	r = q
aq:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ah == aj) != 0 {
		goto ar
	}
	F = E
as:
	bq = m.G1
	if bq == 0 {
		goto at
	}
	al = r
au:
	s = al
c:
	bt = m.G1
	if bt == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		f = c
		g = A
		h = 2
		goto a
	}
	an = G
	goto E
aj:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ba
	ag = a9
	goto ak
aw:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = r
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	G = 0
	goto d
al:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = bh
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, _consts[61]))
	q = bj
	goto ao
ap:
	if q != 0 {
		s = q
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	if !(0 <= C) {
		E = C
		r = 0
		goto aq
	}
	ai = C & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai < bl {
		goto ax
	}
	D = 0
ay:
	*(*int32)(unsafe.Add(a, _consts[61])) = D
	G = D
	goto d
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[7])))
	D = bm
	goto ay
ar:
	m.StepsLeft = b - 1
	bo = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto aw
	}
	F = bo
	goto as
at:
	if F < 0 {
		s = r
		goto c
	}
	ak = F & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	if br <= ak {
		s = 0
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak<<4)+uint32(_consts[7])))
	al = bs
	goto au
av:
	G = s
	goto d
F:
	bF = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if bF == 0 {
		goto az
	}
aA:
	goto G
az:
	bG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bG < 0 {
		P = c
		Q = i
		goto ab
	}
	goto aA
H:
	m.StepsLeft = b - 1
	bI = Fn5256(m, c, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = i
		h = 3
		goto a
	}
	H = bI
	goto I
J:
	m.StepsLeft = b
	return H
K:
	m.StepsLeft = b - 1
	Fn4103(m, j)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		f = j
		g = o
		h = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bP = *(*int32)(unsafe.Add(a, _consts[60]))
	t = bP
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		f = t
		g = I
		h = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	K = 0
	bU = m.G1
	if bU == 2 {
		goto aB
	}
	aq = K
	ar = K
aC:
	b1 = m.G1
	if b1 == 2 {
		goto aD
	}
	as = K
aE:
	b8 = m.G1
	if b8 == 0 {
		goto aF
	}
	N = aq
	O = ar
aG:
	ca = m.G1
	au = 0
	if base.B2i32(ca == au)|base.B2i32(as == au) != 0 {
		goto aH
	}
aI:
	cc = m.G1
	if cc == 0 {
		goto aJ
	}
f:
	cm = m.G1
	if cm == 1 {
		f = J
		g = u
		h = 6
		goto a
	}
	goto V
aB:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = b0
	ar = bZ
	goto aC
aK:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = N
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto f
aD:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	as = b7
	goto aE
aF:
	b9 = m.G0
	L = b9 - 16
	m.G0 = L
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = at
	N = at
	O = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8087(m, N)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aK
	}
	goto aI
aJ:
	m.G0 = O + 16
	goto f
W:
	co = *(*int32)(unsafe.Add(a, _consts[60]))
	v = co
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, v, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		f = v
		g = u
		h = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	R = 0
	ct = m.G1
	if ct == 2 {
		goto aL
	}
	ax = R
	ay = R
aM:
	cA = m.G1
	if cA == 2 {
		goto aN
	}
	az = R
aO:
	cH = m.G1
	if cH == 0 {
		goto aP
	}
	T = ax
	U = ay
aQ:
	cJ = m.G1
	aB = 0
	if base.B2i32(cJ == aB)|base.B2i32(az == aB) != 0 {
		goto aR
	}
aS:
	cL = m.G1
	if cL == 0 {
		goto aT
	}
g:
	cV = m.G1
	if cV == 1 {
		f = P
		g = Q
		h = 8
		goto a
	}
	goto ad
aL:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = cz
	ay = cy
	goto aM
aU:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = U
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = T
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto g
aN:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	az = cG
	goto aO
aP:
	cI = m.G0
	S = cI - 16
	m.G0 = S
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	T = aA
	U = S
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn8087(m, T)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aU
	}
	goto aS
aT:
	m.G0 = U + 16
	goto g
ae:
	cX = *(*int32)(unsafe.Add(a, _consts[60]))
	V = cX
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, V, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = V
		g = Q
		h = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX, c, ab, y, E, aY int32
	var aZ, a0, a1, a2, a3, a4, f, a5, p, a6, F, G, z, A, a7, ac int32
	var H, a8, ad, a9, ba, q, ae, af, d, I, bb, ag, bc, bd, be, bf int32
	var ah, bg, ai, bh, bi, aj, ak, al, r, s, am, an, bj, k, bk, bl int32
	var bm, bn, bo, l, bp, bq, br, bs, bt, bu, e, ao, J, ap, aq, ar int32
	var bv, bw, bx, by, bz, bA, bB, as, bC, bD, bE, bF, at, au, bG, K int32
	var av, L, bH, aw, ax, B, t, N, ay, bI, bJ, bK, O, bL, az, bM int32
	var bN, bO, bP, P, aA, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, n int32
	var b0, b1, b2, b3, b4, aB, Q, aC, aD, aE, aF, aG, b5, o, u, v int32
	var b6, b7, b8, aH, R, S, b9, ca, C, cb, cc, cd, T, U, V, ce int32
	var W, cf, cg, ch, ci, cj, aI, ck, cl, aJ, aK, cm, cn, co, cp, cq int32
	var cr, cs, aL, ct, cu, X, aM, Y, Z, cv, aN, cw, cx, cy, cz, cA int32
	var cB, cC, cD, aO, cE, cF, cG, cH, cI, cJ, aa, cK, cL, cM, g, h int32
	var i, j, cN, cO, cP, cQ, cR, cS, D, cT, cU, cV int32
	var cW int64
	_ = cW
	w = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	c = l0
	ab = w
	y = w
	E = w
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	f = w
i:
	a5 = m.G1
	if a5 != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	z = p
	A = y
m:
	a7 = m.G1
	if z != 0 {
		goto n
	}
	ac = 1
o:
	H = 0
	a8 = m.G1
	if base.B2i32(a8 == H)|base.B2i32(f == H) != 0 {
		goto p
	}
	ad = H
q:
	if ad != 0 {
		goto r
	}
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	d = z
	I = A
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, _consts[63]))
	ah = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if c == bg {
		goto y
	}
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aj
	ak = d + 84
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = ak
	s = al
	am = base.B2i32(al == aj)
A:
	if am != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	aF = r
	aG = s
E:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	o = aF
	u = d
	v = aG
b:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	aH = o
	R = u
	S = v
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	C = aH
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cd = m.G1
	if cd == 0 {
		goto O
	}
	T = C
	U = R
	V = S
P:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	cI = m.G1
	if cI == 0 {
		goto S
	}
	aa = T
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	cM = m.G1
	if cM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = aU
	ab = aV
	y = aW
	E = aX
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = j
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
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
	f = a4
	goto i
j:
	p = ab
	goto k
l:
	if p != 0 {
		o = c
		u = p
		v = y
		goto b
	}
	if c&3 != 0 {
		o = c
		u = p
		v = y
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 2048
	if G != 0 {
		o = c
		u = F
		v = G
		goto b
	}
	z = base.B2i32(F&16415 != 16389)
	A = G
	goto m
n:
	ac = a7
	goto o
p:
	ad = ac
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = c
		h = z
		i = A
		j = 0
		goto a
	}
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q == 0 {
		aH = c
		R = q
		S = A
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+8)))
	af = base.B2i32(ae < 0)
	if ae < 0 {
		T = c
		U = q
		V = af
		goto P
	}
	d = q
	I = af
	goto u
v:
	m.StepsLeft = b - 1
	cW = Fn5268(m, d, 0, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bc = m.G1
	if bc == ag {
		g = c
		h = d
		i = I
		j = ag
		goto a
	}
	goto w
x:
	r = c
	s = I
	am = E
	goto A
y:
	ai = ah + 12
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bh - bi
	goto z
B:
	an = bd
	goto C
D:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	aD = r
	aE = s
aa:
	aF = aD
	aG = aE
	goto E
X:
	k = 0
	bk = m.G1
	if bk == 2 {
		goto ab
	}
	e = s
	ao = k
	J = k
	ap = k
	aq = k
	ar = k
ac:
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	as = k
ae:
	bC = m.G1
	if bC == 0 {
		goto af
	}
	K = ao
	av = J
	L = ar
ag:
	bH = m.G1
	if bH == 0 {
		goto ah
	}
	aw = K
	ax = av
	B = aq
ai:
	t = aw
	N = ax
	ay = ap
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	O = ay
al:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(as == az) != 0 {
		goto am
	}
an:
	bN = m.G1
	if bN == 0 {
		goto ao
	}
c:
	bR = m.G1
	if bR == 0 {
		goto ap
	}
d:
	b3 = m.G1
	if b3 == 1 {
		g = r
		h = d
		i = s
		j = 2
		goto a
	}
	goto Y
ab:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bp
	ao = bu
	J = bq
	ap = br
	aq = bs
	ar = bt
	goto ac
aq:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	goto d
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto ae
af:
	bD = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if bD != 0 {
		goto ar
	}
	at = J
as:
	au = e + 60
	bG = *(*int32)(unsafe.Add(a, uint32(au)))
	K = base.B2i32(bG <= 0)
	av = at
	L = au
	goto ag
ar:
	bE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn4615(m, bE)
	a = m.M
	b = m.StepsLeft
	at = bF
	goto as
ah:
	if K != 0 {
		goto c
	}
	aw = 16
	ax = 0
	B = e + 48
	goto ai
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+t-16)))
	O = bK
	goto al
am:
	m.StepsLeft = b - 1
	Fn8341(m, O)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto aq
	}
	goto an
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+t-12)))
	m.StepsLeft = b - 1
	Fn4615(m, bP)
	a = m.M
	b = m.StepsLeft
	P = N + 1
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	bQ = base.B2i32(P < aA)
	if P < aA {
		t = t + 24
		N = P
		ay = bQ
		goto aj
	}
	goto c
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn4615(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn4615(m, bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aB = d + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aB)))
	if Q != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d+100))) = 0
	aC = d + 92
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	aD = aC
	aE = Q
	goto aa
at:
	m.StepsLeft = b - 1
	Fn4615(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	goto au
F:
	m.StepsLeft = b
	return 1
G:
	m.StepsLeft = b - 1
	Fn4103(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		g = o
		h = u
		i = v
		j = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	C = ca
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = C
		h = R
		i = S
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	W = 0
	cf = m.G1
	if cf == 2 {
		goto av
	}
	aJ = W
	aK = W
aw:
	cm = m.G1
	if cm == 2 {
		goto ax
	}
	aL = W
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	Y = aJ
	Z = aK
aA:
	cv = m.G1
	aN = 0
	if base.B2i32(cv == aN)|base.B2i32(aL == aN) != 0 {
		goto aB
	}
aC:
	cx = m.G1
	if cx == 0 {
		goto aD
	}
e:
	cH = m.G1
	if cH == 1 {
		g = T
		h = U
		i = V
		j = 5
		goto a
	}
	goto R
av:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = cl
	aK = ck
	goto aw
aE:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Z
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = Y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	goto e
ax:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aL = cs
	goto ay
az:
	cu = m.G0
	X = cu - 16
	m.G0 = X
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aM
	Y = aM
	Z = X
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn8087(m, Y)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = Z + 16
	goto e
S:
	cJ = *(*int32)(unsafe.Add(a, _consts[60]))
	aa = cJ
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = aa
		h = U
		i = V
		j = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ax, ay, az, aA, aB, s, aC, aD, aE, aF, c, ac, ad, B, aG int32
	var aH, aI, aJ, aK, aL, aM, f, aN, ae, t, d, aO, H, I, o, u int32
	var aP, af, J, aQ, ag, aR, aS, p, aT, ah, C, g, q, aU, ai, aV int32
	var aj, aW, aX, aY, ak, D, al, am, aZ, a0, a1, an, a2, K, a3, ao int32
	var a4, E, L, N, a5, a6, a7, v, w, r, x, a8, a9, ba, ap, O int32
	var P, Q, bb, bc, F, bd, be, bf, R, S, T, U, bg, V, bh, bi int32
	var bj, bk, bl, aq, bm, bn, ar, as, bo, bp, bq, br, bs, bt, bu, at int32
	var bv, bw, W, au, X, Y, bx, av, by, bz, bA, bB, bC, bD, bE, bF int32
	var aw, bG, bH, bI, bJ, bK, bL, Z, bM, bN, bO, h, i, j, k, l int32
	var bP, bQ, bR, bS, bT, bU, y, bV, bW, bX int32
	var bY, e, bZ, G, b0, z, aa, ab, n int64
	_ = b0
	A = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	c = l0
	ac = A
	ad = A
	B = A
	e = 0
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	f = A
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	t = ac
	d = ad
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	o = t
	u = B
k:
	aP = m.G1
	if o != 0 {
		goto l
	}
	af = 1
m:
	J = 0
	aQ = m.G1
	if base.B2i32(aQ == J)|base.B2i32(f == J) != 0 {
		goto n
	}
	ag = J
o:
	if ag != 0 {
		goto p
	}
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	C = o
	g = d
	q = u
s:
	aU = m.G1
	if q != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
w:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+104)))
	D = ak
	al = base.B2i32(ak == 0)
y:
	if al != 0 {
		goto z
	}
	am = 1
A:
	if am != 0 {
		goto B
	}
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	E = c
	L = D
	N = q
	G = e
E:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	v = E
	w = L
	r = g
	x = N
	z = G
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	ap = v
	O = w
	P = r
	Q = x
	aa = z
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	F = ap
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	R = F
	S = O
	T = P
	U = Q
	ab = aa
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	Z = R
V:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int64)(unsafe.Add(a, uint32(s)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aC
	ac = aF
	ad = aD
	B = aE
	e = bY
	goto e
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = l
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = n
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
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
	f = aM
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	t = base.B2i32(ae == 0)
	d = ae
	goto i
j:
	if t != 0 {
		v = c
		w = t
		r = d
		x = B
		z = e
		goto b
	}
	if d&3 != 0 {
		v = c
		w = t
		r = d
		x = B
		z = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = H & 2048
	if I != 0 {
		v = c
		w = H
		r = d
		x = I
		z = e
		goto b
	}
	o = base.B2i32(H&16415 != 16389)
	u = I
	goto k
l:
	af = aP
	goto m
n:
	ag = af
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = c
		i = o
		j = d
		k = u
		n = e
		l = 0
		goto a
	}
	goto q
r:
	p = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if p == 0 {
		ap = c
		O = o
		P = p
		Q = u
		aa = e
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aT < 0 {
		R = c
		S = o
		T = p
		U = u
		ab = e
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+84)))
	C = ah
	g = p
	q = base.B2i32(ah == 0)
	goto s
t:
	ai = aU
	goto u
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
aa:
	goto w
Z:
	m.StepsLeft = b - 1
	Fn8354(m, C)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aW = m.G1
	if aW == aj {
		h = c
		i = C
		j = g
		k = q
		n = e
		l = aj
		goto a
	}
	goto aa
x:
	D = C
	al = q
	goto y
z:
	am = aX
	goto A
B:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
ac:
	goto C
ab:
	m.StepsLeft = b - 1
	Fn8354(m, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = c
		i = D
		j = g
		k = q
		n = e
		l = 2
		goto a
	}
	goto ac
D:
	an = g + 116
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 & -32513
	K = g + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = a3&-4101 | 4
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	bZ = *(*int64)(unsafe.Add(a, uint32(c+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = a4
	L = K
	N = ao
	G = bZ
	goto E
F:
	m.StepsLeft = b - 1
	b0 = Fn5268(m, g, G, E)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = E
		i = L
		j = g
		k = N
		n = G
		l = 3
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return 2
I:
	m.StepsLeft = b - 1
	Fn4103(m, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		h = v
		i = w
		j = r
		k = x
		n = z
		l = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	F = bc
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		h = F
		i = O
		j = P
		k = Q
		n = aa
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	V = 0
	bh = m.G1
	if bh == 2 {
		goto ad
	}
	ar = V
	as = V
ae:
	bo = m.G1
	if bo == 2 {
		goto af
	}
	at = V
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	X = ar
	Y = as
ai:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(at == av) != 0 {
		goto aj
	}
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
c:
	bJ = m.G1
	if bJ == 1 {
		h = R
		i = S
		j = T
		k = U
		n = ab
		l = 6
		goto a
	}
	goto T
ad:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bn
	as = bm
	goto ae
am:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = Y
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = X
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	goto c
af:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	at = bu
	goto ag
ah:
	bw = m.G0
	W = bw - 16
	m.G0 = W
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	X = au
	Y = W
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8087(m, X)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto am
	}
	goto ak
al:
	m.G0 = Y + 16
	goto c
U:
	bL = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = bL
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = Z
		i = S
		j = T
		k = U
		n = ab
		l = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5269(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, N, O, P, Q, R, d, S, T, c, z, U, V, W, X, Y int32
	var Z, aa, A, ab, ac, ad, e, p, ae, B, af, ag, ah, ai, aj, f int32
	var ak, al, g, q, am, an, ao, ap, aq, ar, as, C, at, r, au, D int32
	var av, aw, ax, ay, az, h, aA, aB, i, s, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, E, aK, aL, F, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU int32
	var aV, G, aW, H, aX, aY, aZ, a0, a1, a2, a3, k, a4, a5, a6, t int32
	var a7, I, a8, a9, ba, bb, bc, bd, be, l, bf, bg, bh int32
	var J, bi, bj, K, L, bk, bl, u, v, bm, bn, n, o, bo, bp, w int64
	var x int64
	y = 0
	J = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	z = y
	K = J
	L = J
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	A = y
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	e = c
	p = z
	u = K
	v = L
h:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(A == B) != 0 {
		goto i
	}
	I = e
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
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
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	c = S
	z = T
	K = bj
	L = bi
	goto d
l:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = u
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 24
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	A = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int64)(unsafe.Add(a, uint32(c+8)))
	bl = *(*int64)(unsafe.Add(a, uint32(c+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = ad
	p = ac
	u = bl
	v = bk
	goto h
i:
	af = m.G1
	if af == 2 {
		goto m
	}
	g = p
	q = e
	n = v
	o = u
n:
	am = m.G1
	if am == 2 {
		goto o
	}
	C = 0
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	r = q
r:
	au = m.G1
	D = 0
	if base.B2i32(au == D)|base.B2i32(C == D) != 0 {
		goto s
	}
	H = g
t:
	aX = m.G1
	if aX == 0 {
		t = H
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a7 = m.G1
	if a7 == 1 {
		goto l
	}
	I = t
	goto j
m:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int64)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = ak
	q = al
	n = bm
	o = bn
	goto n
u:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	t = 0
	goto a
o:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = as
	goto p
q:
	if n|o < 0 {
		t = 28
		goto a
	}
	r = q & 255
	goto r
s:
	av = m.G1
	if av == 2 {
		goto v
	}
	i = g
	s = r
	w = n
	x = o
w:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto x
	}
	E = 0
y:
	if base.B2i32(aC == 0)|base.B2i32(E == 0) != 0 {
		goto z
	}
	F = i
A:
	aM = m.G1
	if aM == 0 {
		G = F & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		goto u
	}
	H = G
	goto t
v:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int64)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int64)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = aA
	s = aB
	w = bo
	x = bp
	goto w
B:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	G = 0
	goto b
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto y
z:
	m.StepsLeft = b - 1
	aK = m.Wasi_snapshot_preview1.Fd_advise(m, i, w, x, s)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto B
	}
	F = aK
	goto A
k:
	m.StepsLeft = b
	return I
}
func Fn5335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bw, bx, by, bz, bA, q, bB, bC, bD, bE, bF, bG, c, aS, z int32
	var aT, A, B, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, aU, r, C int32
	var bQ, bR, aV, aW, L, ah, g, bS, D, aX, ai, aj, ak, bT, aY, bU int32
	var bV, aZ, a0, bW, a1, bX, a2, N, h, f, bY, bZ, a3, b0, O, b1 int32
	var a4, al, b2, P, b3, b4, b5, b6, b7, Q, b8, b9, ca, cb, R, am int32
	var a5, an, cc, cd, ce, cf, cg, ch, ci, S, cj, ck, T, cl, a6, ao int32
	var s, t, u, cm, d, cn, a7, a8, U, E, V, ap, co, W, aq, ar int32
	var cp, a9, cq, cr, as, cs, ba, ct, X, cu, at, bb, bc, au, bd, be int32
	var bf, cv, bg, av, aw, ax, cw, cx, Y, cy, bh, cz, cA, F, Z, aa int32
	var ab, cB, cC, cD, ay, az, aA, aB, aC, cE, cF, cG, cH, cI, cJ, ac int32
	var cK, cL, cM, bi, cN, G, cO, ad, ae, aD, aE, cP, aF, cQ, cR, cS int32
	var cT, cU, v, cV, cW, cX, cY, cZ, c0, aG, aH, aI, af, bj, bk, c1 int32
	var c2, c3, c4, c5, c6, c7, bl, c8, c9, aJ, bm, aK, aL, da, bn, db int32
	var dc, bo, dd, de, df, dg, dh, di, dj, w, dk, dl, dm, bp, dn, aM int32
	var do, x, H, I, J, K, dp, dq, dr, bq, aN, aO, aP, aQ, ds, dt int32
	var ag, du, dv, dw, br, bs, bt, bu, bv, dx, dy, aR, dz, dA, dB, i int32
	var j, k, l, n, o, dC, dD, dE, dF, dG, dH, y, dI, dJ, dK int32
	p = 0
	bw = m.G1
	if bw == 2 {
		goto g
	}
	c = l0
	aS = p
	z = p
	aT = p
	A = p
	B = p
h:
	bH = m.G1
	if bH == 2 {
		goto i
	}
	e = p
j:
	bO = m.G1
	if bO == 0 {
		goto k
	}
	r = aS
	C = aT
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	L = r
	ah = z
	g = A
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	aj = ah
	ak = B
p:
	bT = m.G1
	aY = 0
	if base.B2i32(bT == aY)|base.B2i32(e == aY) != 0 {
		goto q
	}
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	aZ = aj
	a0 = ak
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	N = L
	h = aZ
	f = a0
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	O = N
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	al = O
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	G = al
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	aD = h
	aE = g
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aM = c
F:
	do = m.G1
	if do == 0 {
		goto G
	}
	x = aM
	H = G
	I = aD
	J = aE
	K = f
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	bq = x
	aN = H
	aO = I
	aP = J
	aQ = K
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	ag = bq
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	br = ag
	bs = aN
	bt = aO
	bu = aP
	bv = aQ
Q:
	dx = m.G1
	if dx == 0 {
		goto R
	}
	aR = br
S:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bB
	aS = bG
	z = bC
	aT = bD
	A = bE
	B = bF
	goto h
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = o
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return 0
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	e = bN
	goto j
k:
	bP = m.G0
	aU = bP - 16
	m.G0 = aU
	r = base.B2i32(c == 0)
	C = aU
	goto l
m:
	if r != 0 {
		x = c
		H = r
		I = z
		J = A
		K = B
		goto b
	}
	if c&3 != 0 {
		x = c
		H = r
		I = z
		J = A
		K = B
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&31 != 12 {
		x = c
		H = r
		I = z
		J = A
		K = B
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	L = aW
	ah = aW
	g = aV
	goto n
o:
	D = ah
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = base.B2i32(D == 17969552)
	if D == 17969552 {
		aZ = D
		a0 = aX
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ai != 0 {
		D = ai
		goto W
	}
	aj = ai
	ak = aX
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, L, 17969552)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = c
		j = L
		k = aj
		l = g
		n = ak
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a1 = c + 20
	if g&1 == 0 {
		goto X
	}
	a2 = a1
Y:
	N = C + 8
	h = a2
	f = C + 12
	goto v
X:
	bX = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bX
	goto Y
w:
	m.StepsLeft = b - 1
	bZ = Fn5324(m, h, f, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b0 = m.G1
	if b0 == a3 {
		i = c
		j = N
		k = h
		l = g
		n = f
		o = a3
		goto a
	}
	O = bZ
	goto x
y:
	a4 = base.B2i32(O == 0)
	if O == 0 {
		bq = c
		aN = a4
		aO = h
		aP = g
		aQ = f
		goto K
	}
	al = a4
	goto z
A:
	P = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	R = h
	am = P
	a5 = P
	an = P
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	S = P
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	T = a5
ae:
	cl = m.G1
	if T != 0 {
		goto af
	}
	a6 = 1
ag:
	if a6 != 0 {
		goto ah
	}
	au = R
	bd = am
	be = T
	bf = an
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	bg = au
	av = bd
	aw = be
	ax = bf
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	Y = bg
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(S == 1) != 0 {
		goto an
	}
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	F = Y
	Z = av
	aa = aw
	ab = ax
c:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(S == 2) != 0 {
		goto aq
	}
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		i = c
		j = al
		k = h
		l = g
		n = f
		o = 2
		goto a
	}
	G = bi
	goto B
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = b8
	am = cb
	a5 = b9
	an = ca
	goto aa
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aC
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = az
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bi = 0
	goto e
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	S = ci
	goto ac
ad:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R+9))))
	T = base.B2i32(ck&2 == 0)
	goto ae
af:
	a6 = cl
	goto ag
ah:
	ao = R
	s = am
	t = T
	u = an
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto au
	}
	U = ao
	E = s
	V = t
	ap = u
av:
	co = m.G1
	if co == 0 {
		goto aw
	}
	ar = ap
ax:
	cp = m.G1
	a9 = 0
	if base.B2i32(cp == a9)|base.B2i32(S == a9) != 0 {
		goto ay
	}
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	as = ar
aB:
	cs = m.G1
	if cs == 0 {
		goto aC
	}
	bb = U
	bc = V
aD:
	au = bb
	bd = E
	be = bc
	bf = as
	goto ai
au:
	d = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if d == 2 {
		bg = d
		av = s
		aw = t
		ax = u
		goto ak
	}
	if d == 0 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	if d&3 != 0 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn&31 != 12 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a8 = a7 & -2
	U = d
	E = a7
	V = a8
	ap = a8
	goto av
aw:
	W = ap
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17969552 {
		as = W
		goto aB
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aq != 0 {
		W = aq
		goto aE
	}
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4019(m, V, 17969552)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ay = U
		az = E
		aA = V
		aB = ar
		aC = 0
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ba = U + 20
	if E&1 == 0 {
		goto aF
	}
	X = ba
aG:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(X+9))))
	at = cu & 2
	if at != 0 {
		ao = X
		s = E
		t = at
		u = as
		goto at
	}
	bb = X
	bc = at
	goto aD
aF:
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = ct
	goto aG
aj:
	bi = au
	goto e
al:
	cx = *(*int32)(unsafe.Add(a, _consts[64]))
	Y = cx
	goto am
an:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16986430, 0)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cz = m.G1
	if cz == bh {
		ay = Y
		az = av
		aA = aw
		aB = ax
		aC = bh
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn4020(m, F, 16829911)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ay = F
		az = Z
		aA = aa
		aB = ab
		aC = 2
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ad = G + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == -1 {
		br = c
		bs = G
		bt = ad
		bu = ae
		bv = f
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	aD = ad
	aE = ae
	goto D
E:
	aF = 0
	cQ = m.G1
	if cQ == 2 {
		goto aH
	}
	aG = 380
	aH = c
	aI = 3035
	af = c
	bj = aF
	bk = aF
aI:
	c1 = m.G1
	if c1 == 2 {
		goto aJ
	}
	bl = aF
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	aK = bj
	aL = bk
aM:
	da = m.G1
	bn = 0
	if base.B2i32(da == bn)|base.B2i32(bl == bn) != 0 {
		goto aN
	}
	bo = af
aO:
	dd = m.G1
	if dd == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		i = c
		j = G
		k = aD
		l = aE
		n = f
		o = 3
		goto a
	}
	aM = bp
	goto F
aH:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aG = cV
	aH = cW
	aI = cX
	af = cY
	bj = c0
	bk = cZ
	goto aI
aQ:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aK
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	bp = 0
	goto f
aJ:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bl = c7
	goto aK
aL:
	c9 = m.G0
	aJ = c9 - 16
	m.G0 = aJ
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bm
	aK = bm
	aL = aJ
	goto aM
aN:
	m.StepsLeft = b - 1
	db = Fn4149(m, aK, aG, aH, aI, af)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aQ
	}
	bo = db
	goto aO
aP:
	m.G0 = aL + 16
	bp = bo
	goto f
G:
	m.G0 = C + 16
	m.StepsLeft = b
	return aM
H:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16829911)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = x
		j = H
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dt = *(*int32)(unsafe.Add(a, _consts[64]))
	ag = dt
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = ag
		j = aN
		k = aO
		l = aP
		n = aQ
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dy = *(*int32)(unsafe.Add(a, _consts[65]))
	aR = dy
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, aR, 16985338, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = aR
		j = bs
		k = bt
		l = bu
		n = bv
		o = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bA, bB, bC, bD, bE, u, bF, bG, bH, bI, bJ, d, v, aI, w int32
	var aJ, bK, bL, bM, bN, bO, bP, bQ, g, bR, bS, aK, i, x, bT, bU int32
	var aL, aM, af, y, z, bV, J, ag, ah, bW, aN, bX, bY, aO, bZ, aP int32
	var b0, j, b1, K, aQ, e, ai, L, b2, N, b3, b4, b5, b6, b7, O int32
	var b8, b9, ca, cb, P, aj, aR, ak, cc, cd, ce, cf, cg, ch, ci, Q int32
	var cj, ck, R, cl, aS, al, k, l, n, cm, f, cn, aT, aU, S, A int32
	var T, am, co, U, an, ao, cp, aV, cq, cr, ap, cs, aW, ct, V, cu int32
	var aq, aX, aY, ar, aZ, a0, a1, cv, a2, as, at, au, cw, cx, W, cy int32
	var a3, cz, cA, B, X, Y, Z, cB, cC, cD, av, aw, ax, ay, az, cE int32
	var cF, cG, cH, cI, cJ, aa, cK, cL, cM, a4, a5, cN, ab, cO, ac, cP int32
	var cQ, cR, cS, cT, a6, cU, cV, c, a7, cW, cX, cY, cZ, c0, c1, c2 int32
	var aA, c3, a8, a9, aB, C, ba, c4, bb, bc, c5, h, c6, bd, be, bf int32
	var c7, bg, c8, c9, bh, aC, ad, da, bi, db, dc, bj, D, E, dd, bk int32
	var bl, de, df, aD, dg, bm, dh, di, bn, bo, bp, dj, dk, dl, dm, dn int32
	var do, bq, dp, dq, dr, ds, dt, br, bs, bt, du, bu, bv, dv, dw, bw int32
	var F, G, H, dx, dy, dz, aE, aF, aG, dA, dB, ae, dC, dD, dE, bx int32
	var by, bz, aH, dF, dG, dH, dI, o, p, q, r, s, dJ, dK, dL, dM int32
	var dN, dO, I, dP, dQ, dR int32
	t = 0
	bA = m.G1
	if bA == 2 {
		goto k
	}
	d = l0
	v = t
	aI = t
	w = t
	aJ = t
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	g = t
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	i = aI
	x = aJ
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	af = v
	y = i
	z = w
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ah = af
t:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto u
	}
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	aO = ah
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	e = aO
	ai = y
	L = z
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ab = ai
B:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	dt = m.G1
	if dt == 0 {
		goto E
	}
	F = e
	G = ab
	H = L
c:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aE = F
	aF = G
	aG = H
I:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	ae = d
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	dE = m.G1
	if dE == 0 {
		goto N
	}
	bx = ae
	by = aE
	bz = aF
	aH = aG
O:
	dF = m.G1
	if dF == 0 {
		goto P
	}
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dI = m.G1
	if dI == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = bF
	v = bG
	aI = bJ
	w = bH
	aJ = bI
	goto l
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = x
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	m.StepsLeft = b
	return 0
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	g = bQ
	goto n
o:
	bS = m.G0
	aK = bS - 16
	m.G0 = aK
	i = base.B2i32(d == 0)
	x = aK
	goto p
q:
	if i != 0 {
		F = v
		G = i
		H = w
		goto c
	}
	if d&3 != 0 {
		F = v
		G = i
		H = w
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if bU&31 != 12 {
		F = v
		G = i
		H = w
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aM = aL & -2
	af = aM
	y = aM
	z = aL
	goto r
s:
	J = af
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17969552 {
		aO = J
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ag != 0 {
		J = ag
		goto U
	}
	ah = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, y, 17969552)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		o = d
		p = ah
		q = y
		r = z
		s = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aP = d + 20
	if z&1 == 0 {
		goto V
	}
	j = aP
W:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if b1&2 != 0 {
		aE = j
		aF = y
		aG = z
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aQ = base.B2i32(K != 1)
	if K != 1 {
		bx = d
		by = j
		bz = aQ
		aH = K
		goto O
	}
	e = j
	ai = aQ
	L = K
	goto z
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	j = b0
	goto W
A:
	N = 0
	b3 = m.G1
	if b3 == 2 {
		goto X
	}
	P = e
	aj = N
	aR = N
	ak = N
Y:
	cc = m.G1
	if cc == 2 {
		goto Z
	}
	Q = N
aa:
	cj = m.G1
	if cj == 0 {
		goto ab
	}
	R = aR
ac:
	cl = m.G1
	if R != 0 {
		goto ad
	}
	aS = 1
ae:
	if aS != 0 {
		goto af
	}
	ar = P
	aZ = aj
	a0 = R
	a1 = ak
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	a2 = ar
	as = aZ
	at = a0
	au = a1
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	W = a2
ak:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(Q == 1) != 0 {
		goto al
	}
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
	B = W
	X = as
	Y = at
	Z = au
d:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(Q == 2) != 0 {
		goto ao
	}
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		o = d
		p = e
		q = ai
		r = L
		s = a5
		goto a
	}
	ab = a4
	goto B
X:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = b8
	aj = cb
	aR = b9
	ak = ca
	goto Y
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = az
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = av
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	a4 = 0
	goto g
Z:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	Q = ci
	goto aa
ab:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	R = base.B2i32(ck&2 == 0)
	goto ac
ad:
	aS = cl
	goto ae
af:
	al = P
	k = aj
	l = R
	n = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto as
	}
	S = al
	A = k
	T = l
	am = n
at:
	co = m.G1
	if co == 0 {
		goto au
	}
	ao = am
av:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(Q == aV) != 0 {
		goto aw
	}
ax:
	cr = m.G1
	if cr == 0 {
		goto ay
	}
	ap = ao
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
	aX = S
	aY = T
aB:
	ar = aX
	aZ = A
	a0 = aY
	a1 = ap
	goto ag
as:
	f = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if f == 2 {
		a2 = f
		as = k
		at = l
		au = n
		goto ai
	}
	if f == 0 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	if f&3 != 0 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn&31 != 12 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aU = aT & -2
	S = f
	A = aT
	T = aU
	am = aU
	goto at
au:
	U = am
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17969552 {
		ap = U
		goto az
	}
	an = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if an != 0 {
		U = an
		goto aC
	}
	ao = an
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4019(m, T, 17969552)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = S
		aw = A
		ax = T
		ay = ao
		az = 0
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aW = S + 20
	if A&1 == 0 {
		goto aD
	}
	V = aW
aE:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(V+9))))
	aq = cu & 2
	if aq != 0 {
		al = V
		k = A
		l = aq
		n = ap
		goto ar
	}
	aX = V
	aY = aq
	goto aB
aD:
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	V = ct
	goto aE
ah:
	a4 = ar
	goto g
aj:
	cx = *(*int32)(unsafe.Add(a, _consts[64]))
	W = cx
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16986430, 0)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cz = m.G1
	if cz == a3 {
		av = W
		aw = as
		ax = at
		ay = au
		az = a3
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16829911)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		av = B
		aw = X
		ax = Y
		ay = Z
		az = 2
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = 0
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	c = ab
	a7 = ac
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	aA = ac
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	aB = ac
	C = a7
	ba = ac
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	bc = aB
aM:
	c5 = m.G1
	if c5 == 0 {
		goto aN
	}
	aC = c
	ad = C
aO:
	da = m.G1
	bi = 0
	if base.B2i32(da == bi)|base.B2i32(aA == bi) != 0 {
		goto aP
	}
	bj = aC
aQ:
	D = bj
	E = ad
b:
	dd = m.G1
	if dd == 0 {
		goto h
	}
	bk = D
	bl = E
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	aD = bk
aT:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aA == 1) != 0 {
		goto aU
	}
aV:
	di = m.G1
	if di == 0 {
		goto aW
	}
h:
	ds = m.G1
	if ds == 1 {
		o = d
		p = e
		q = ab
		r = L
		s = 2
		goto a
	}
	goto D
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	cV = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c = cU
	a7 = cV
	goto aG
i:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	goto h
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aA = c2
	goto aI
aJ:
	a8 = c + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aB = a9
	C = a8
	ba = base.B2i32(a9 == 0)
	goto aK
aL:
	if ba != 0 {
		bk = c
		bl = C
		goto aR
	}
	bb = aB - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	bc = bb
	goto aM
aN:
	if bc != 0 {
		D = c
		E = C
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		D = c
		E = h
		goto b
	}
	if h&3 != 0 {
		D = c
		E = h
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c6&2079 != 5 {
		D = c
		E = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd == 0 {
		goto j
	}
	be = c + 8
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf&2 != 0 {
		goto aX
	}
	bg = bf
aY:
	if bg&4 == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn9667(m, c8, c9)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	bh = c + 8
	*(*int64)(unsafe.Add(a, uint32(bh))) = 8589934592
	aC = bh
	ad = h
	goto aO
aX:
	m.StepsLeft = b - 1
	Fn9849(m, bd)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = c7
	goto aY
aP:
	m.StepsLeft = b - 1
	db = Fn7626(m, ad)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bn = aC
		bo = ad
		bp = 0
		goto i
	}
	bj = db
	goto aQ
aS:
	df = *(*int32)(unsafe.Add(a, _consts[65]))
	aD = df
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16986648, 0)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dh = m.G1
	if dh == bm {
		bn = aD
		bo = bl
		bp = bm
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br == 0 {
		goto f
	}
	bs = e + 8
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt&2 != 0 {
		goto aZ
	}
	bu = bt
a0:
	if bu&4 == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	dv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if dv != dw {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn9849(m, bv-24)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(e+bw))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	m.G0 = x + bw
	m.StepsLeft = b
	return d
aZ:
	m.StepsLeft = b - 1
	Fn9849(m, br)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = du
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	goto f
F:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16829911)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = d
		p = F
		q = G
		r = H
		s = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dB = *(*int32)(unsafe.Add(a, _consts[66]))
	ae = dB
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16985367, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		o = ae
		p = aE
		q = aF
		r = aG
		s = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4013(m, 16784033, x)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = bx
		p = by
		q = bz
		r = aH
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ax, ay, az, aA, aB, h, aC, aD, aE, aF, aG, aH, aI, i, j int32
	var B, X, Y, Z, k, aJ, aK, aL, aM, aN, aO, aP, e, aQ, aR, C int32
	var w, f, d, aS, aa, aT, aU, D, aV, ab, E, c, aW, aX, ac, ad int32
	var ae, af, N, O, P, Q, aY, ag, aZ, a0, R, F, a1, a2, a3, S int32
	var a4, ah, ai, aj, a5, a6, ak, g, T, U, a7, a8, al, G, x, l int32
	var y, a9, ba, bb, bc, z, bd, am, be, bf, bg, bh, bi, an, bj, bk int32
	var H, ao, bl, bm, bn, bo, bp, bq, br, ap, bs, bt, V, bu, aq, bv int32
	var bw, ar, bx, by, bz, bA, bB, bC, bD, as, bE, bF, bG, at, bH, A int32
	var bI, W, bJ, bK, I, J, au, bL, K, bM, bN, bO, L, bP, bQ, bR int32
	var av, bS, aw, bT, n, o, p, q, r, s, t, bU, bV, bW, bX, bY int32
	var bZ, u, b0, b1, b2 int32
	v = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	i = l0
	j = l1
	B = l2
	X = v
	Y = v
	Z = v
	k = v
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	e = v
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	w = X
	f = Y
	d = Z
k:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(e == aa) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU != 0 {
		goto n
	}
	D = base.B2i32(i <= 0)
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	E = D
	c = w
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	P = E
	Q = f
s:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	R = P
	F = Q
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	S = R
y:
	a4 = m.G1
	if a4 == 0 {
		g = S
		T = c
		U = F
		goto b
	}
	ah = S
	ai = c
	aj = F
z:
	a5 = m.G1
	if a5 == 0 {
		goto A
	}
	ak = ah
B:
	g = ak
	T = ai
	U = aj
b:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	G = i
	x = j
	l = T
	y = U
D:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bb = m.G1
	if bb == 0 {
		goto G
	}
	z = G
H:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	A = x
J:
	bI = m.G1
	if bI != 0 {
		goto K
	}
	W = base.B2i32(z == 0)
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	I = W
N:
	J = z
	au = k
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL != 0 {
		goto P
	}
	K = d + 4
Q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	L = K
S:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	av = L
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
c:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aC
	j = aI
	B = aD
	X = aE
	Y = aF
	Z = aG
	k = aH
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = t
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = b
	return 0
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = aP
	goto i
j:
	aR = m.G0
	C = aR - 16
	m.G0 = C
	w = C + 12
	f = C + 8
	d = C
	goto k
l:
	m.StepsLeft = b - 1
	Fn5325(m, B, w, f)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		n = i
		o = j
		p = B
		q = w
		r = f
		s = k
		t = 0
		goto a
	}
	goto m
n:
	D = B
	goto o
p:
	if D != 0 {
		ah = D
		ai = w
		aj = f
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	E = base.B2i32(ab&255 == 14)
	c = ab
	goto q
r:
	if E != 0 {
		R = E
		F = f
		goto w
	}
	aX = base.B2i32(c == 0)
	if c == 0 {
		N = aX
		O = f
		goto d
	}
	ac = c & 3
	if ac != 0 {
		N = ac
		O = f
		goto d
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = base.B2i32(ae&31 == 20)
	if ae&31 == 20 {
		g = ad
		T = c
		U = af
		goto b
	}
	N = ad
	O = af
d:
	P = N
	Q = O
	goto s
t:
	m.StepsLeft = b - 1
	Fn3996(m, c, 20)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aZ = m.G1
	if aZ == ag {
		n = i
		o = j
		p = P
		q = c
		r = Q
		s = k
		t = ag
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	a2 = Fn7932(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		n = i
		o = j
		p = R
		q = c
		r = F
		s = k
		t = 2
		goto a
	}
	S = a2
	goto y
A:
	a6 = *(*int32)(unsafe.Add(a, _consts[67]))
	ak = a6
	goto B
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = 4
	G = i - 1
	x = j + al
	l = a8
	y = d + al
	goto D
E:
	m.StepsLeft = b - 1
	Fn5400(m, g, l, G, x, y, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = G
		o = x
		p = g
		q = l
		r = y
		s = k
		t = 3
		goto a
	}
	goto F
G:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	z = bc
	goto H
I:
	am = 0
	be = m.G1
	if be == 2 {
		goto X
	}
	H = z
	ao = am
Y:
	bl = m.G1
	if bl == 2 {
		goto Z
	}
	ap = am
aa:
	bs = m.G1
	if bs == 0 {
		goto ab
	}
	V = ao
ac:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(ap == aq) != 0 {
		goto ad
	}
	ar = H
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		n = z
		o = x
		p = g
		q = l
		r = y
		s = k
		t = 4
		goto a
	}
	A = at
	goto J
X:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	H = bj
	ao = bk
	goto Y
ag:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = V
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	at = 0
	goto e
Z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ap = br
	goto aa
ab:
	bt = *(*int32)(unsafe.Add(a, _consts[57]))
	V = bt
	goto ac
ad:
	m.StepsLeft = b - 1
	bv = Fn3063(m, V, H)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ag
	}
	ar = bv
	goto ae
af:
	at = ar
	goto e
K:
	W = y
	goto L
M:
	if W != 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = bK
	goto N
P:
	K = au
	goto Q
R:
	m.StepsLeft = b - 1
	bN = Fn5398(m, I, l, g, K)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = J
		o = A
		p = g
		q = l
		r = I
		s = K
		t = 5
		goto a
	}
	L = bN
	goto S
T:
	m.StepsLeft = b - 1
	bQ = Fn3077(m, A, L)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = J
		o = A
		p = g
		q = l
		r = I
		s = L
		t = 6
		goto a
	}
	av = bQ
	goto U
V:
	aw = J - 1
	if aw != 0 {
		J = aw
		au = av
		goto O
	}
	goto c
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
}
func Fn5389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, n, aZ, a0, a1, a2, a3, c, ah, v, o int32
	var ai, a4, a5, a6, a7, a8, a9, ba, f, bb, aj, ak, O, d, bc, al int32
	var bd, be, e, bf, w, bg, bh, bi, bj, bk, x, bl, bm, bn, bo, P int32
	var am, an, ao, bp, bq, br, bs, bt, bu, bv, Q, bw, bx, R, S, by int32
	var ap, T, aq, ar, as, bz, at, p, U, q, y, V, z, bA, bB, au int32
	var bC, bD, bE, av, aw, W, A, X, bF, B, Y, Z, bG, ax, bH, bI int32
	var ay, bJ, az, aa, bK, ab, aA, bL, aB, C, bM, aC, aD, aE, aF, bN int32
	var bO, bP, bQ, bR, bS, D, bT, bU, bV, r, aG, bW, E, bX, F, s int32
	var bY, bZ, b0, G, b1, H, I, b2, b3, b4, b5, J, aH, aI, aJ, ac int32
	var t, b6, K, b7, aK, b8, b9, aL, ca, cb, aM, cc, cd, ad, aN, L int32
	var aO, ce, cf, aP, aQ, ae, af, cg, ch, N, ci, cj, ck, aR, aS, aT int32
	var cl, cm, ag, cn, co, cp, g, h, i, j, k, cq, cr, cs, ct, cu int32
	var cv, u, cw, cx, cy int32
	_ = b3
	l = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	c = l0
	ah = l
	v = l
	o = l
	ai = l
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	f = l
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	O = ah
	d = ai
k:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(f == al) != 0 {
		goto l
	}
	e = O
m:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	E = v
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	F = E
	s = o
q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	G = F
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	H = G
	I = s
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	ae = H
	af = I
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	N = c
A:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	aR = N
	aS = ae
	aT = af
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	ag = aR
G:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = aZ
	ah = a0
	v = a3
	o = a1
	ai = a2
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = k
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return 0
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto i
j:
	aj = m.G0
	ak = aj - 16
	m.G0 = ak
	O = aj
	d = ak
	goto k
l:
	m.StepsLeft = b - 1
	bd = Fn5333(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		g = c
		h = O
		i = v
		j = o
		k = 0
		goto a
	}
	e = bd
	goto m
n:
	w = 0
	bg = m.G1
	if bg == 2 {
		goto K
	}
	P = e
	am = w
	an = w
	ao = w
L:
	bp = m.G1
	if bp == 2 {
		goto M
	}
	Q = w
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	R = am
	S = ao
P:
	by = m.G1
	if S != 0 {
		goto Q
	}
	ap = 1
R:
	if ap == 0 {
		C = R
		goto c
	}
	T = P
	aq = R
	ar = an
	as = S
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto T
	}
	q = T
	y = aq
	V = ar
	z = as
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
W:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(Q == au) != 0 {
		goto X
	}
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	W = y
	A = V
	X = z
ac:
	bF = m.G1
	if bF == 0 {
		goto ad
	}
	Z = W
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(Q == 1) != 0 {
		goto af
	}
ag:
	bI = m.G1
	if bI == 0 {
		goto ah
	}
	ay = Z
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	aB = ay
ak:
	C = aB
c:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = 1
	bW = m.G1
	if bW == aG {
		g = c
		h = e
		i = v
		j = o
		k = aG
		goto a
	}
	E = r
	goto o
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = bl
	am = bm
	an = bo
	ao = bn
	goto L
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	r = 0
	goto b
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Q = bv
	goto N
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	R = 1
	S = bx & 128
	goto P
Q:
	ap = by
	goto R
T:
	at = 0
	p = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if p == 2 {
		C = at
		goto c
	}
	if p == 0 {
		goto am
	}
	if p&3 != 0 {
		goto an
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U&2048 != 0 {
		goto ao
	}
	q = p
	y = at
	V = U
	z = U&31 - 5
	goto U
am:
	r = 1
	goto b
an:
	r = 1
	goto b
ao:
	r = 1
	goto b
V:
	switch z {
	case 0:
		C = y
		goto c
	default:
	case 7:
		goto aa
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16829911)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aC = y
		aD = V
		aE = z
		aF = 0
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	av = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aw = av & -2
	W = aw
	A = av
	X = aw
	goto ac
ad:
	B = W
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17969552 {
		ay = B
		goto ai
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if Y != 0 {
		B = Y
		goto ap
	}
	Z = Y
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4019(m, X, 17969552)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bH = m.G1
	if bH == ax {
		aC = Z
		aD = A
		aE = X
		aF = ax
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	az = q + 20
	aa = 1
	if A&aa == 0 {
		goto aq
	}
	ab = az
ar:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	bL = base.B2i32(aA&128 == 0)
	if aA&128 == 0 {
		T = ab
		aq = aa
		ar = A
		as = bL
		goto S
	}
	aB = aa
	goto ak
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	ab = bK
	goto ar
al:
	r = C
	goto b
p:
	if E != 0 {
		ae = E
		af = o
		goto y
	}
	F = d + 12
	s = d + 8
	goto q
r:
	m.StepsLeft = b - 1
	bZ = Fn5324(m, e, F, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = c
		h = e
		i = F
		j = s
		k = 2
		goto a
	}
	G = bZ
	goto s
t:
	if G == 0 {
		aR = c
		aS = G
		aT = s
		goto E
	}
	H = d + 12
	I = d + 8
	goto u
v:
	m.StepsLeft = b - 1
	b3 = Fn5324(m, e, H, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = c
		h = e
		i = H
		j = I
		k = 3
		goto a
	}
	goto w
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = J & 3
	aJ = 0
	if 4 <= uint32(J) {
		goto as
	}
	aN = aJ
at:
	L = aN + aH
	aO = aI
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cf = ce ^ -1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cf)
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		L = L + aP
		aO = aQ
		goto au
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
as:
	ac = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = ac + aH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = -1
	b7 = b6 ^ K
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b7)
	aK = t + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b9 = b8 ^ K
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b9)
	aL = t + 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cb = ca ^ K
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cb)
	aM = t + 3
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cd = cc ^ K
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cd)
	ad = ac + 4
	if J&-4 != ad {
		ac = ad
		goto av
	}
	if aI == 0 {
		goto e
	}
	aN = ad
	goto at
z:
	ch = *(*int32)(unsafe.Add(a, _consts[66]))
	N = ch
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16986228, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = N
		h = e
		i = ae
		j = af
		k = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cm = *(*int32)(unsafe.Add(a, _consts[64]))
	ag = cm
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16986524, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = ag
		h = e
		i = aS
		j = aT
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar, as int32
	var o, p, i, f, q, N, O, P, Q, at, au, av, aw, ax, ay, az int32
	var j, aA, aB, E, aC, R, S, aD, r, s, t, F, aE, T, U, aF int32
	var aG, e, aH, u, V, W, X, Y, aI, aJ, aK, aL, k, l, n, v int32
	var aM, G, H, aN, aO, Z, aP, w, aQ, aa, aR, I, J, aS, aT, aU int32
	var K, aV, g, aW, L, aX, ab, ac, aY, aZ, x, a0, ad, ae, y, z int32
	var A, B, C, D, a1, a2, a3, a4, a5, a6, d, a7, a8, a9 int32
	h = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	o = l0
	p = l1
	i = l2
	f = l3
	q = l4
	N = h
	O = h
	P = h
	Q = h
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	j = h
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	r = N
	s = O
	t = P
	F = Q
h:
	aE = m.G1
	T = 0
	if base.B2i32(aE == T)|base.B2i32(j == T) != 0 {
		goto i
	}
	e = r
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	k = i
	l = f
	n = q
	v = s
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	H = e
n:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	w = H
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	aa = w
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	J = aa
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	K = J
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
x:
	g = K
b:
	aW = m.G1
	if aW != 0 {
		goto y
	}
	L = l >> 15
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	x = g
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 36
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ak
	p = as
	i = al
	f = am
	q = an
	N = ao
	O = ap
	P = aq
	Q = ar
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 36
	m.StepsLeft = b
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto f
g:
	aB = m.G0
	E = aB - 16
	m.G0 = E
	if f != 0 {
		goto E
	}
	R = -1
F:
	S = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 3
	r = R
	s = aD
	t = E
	F = S
	goto h
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aC >> 15
	goto F
i:
	U = 1
	m.StepsLeft = b - 1
	aF = Fn5417(m, o, r, s, 16, U, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == U {
		y = i
		z = f
		A = q
		B = r
		C = s
		D = 0
		goto a
	}
	e = aF
	goto j
k:
	u = p + 12
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(V+W))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = V
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	X = i + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto G
	}
H:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	k = aL
	l = aK
	n = base.B2i32(q == 0)
	v = u
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = e
	goto H
m:
	if n != 0 {
		aa = e
		goto r
	}
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	if G != 0 {
		g = G
		goto b
	}
	H = G
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn7939(m, 16779610, 19)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aP = m.G1
	if aP == Z {
		y = k
		z = l
		A = n
		B = H
		C = v
		D = Z
		goto a
	}
	w = aO
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[69])) = w
	g = w
	goto b
s:
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	if I != 0 {
		g = I
		goto b
	}
	J = I
	goto t
u:
	m.StepsLeft = b - 1
	aT = Fn7939(m, 16882778, 14)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		y = k
		z = l
		A = n
		B = J
		C = v
		D = 2
		goto a
	}
	K = aT
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[68])) = K
	goto x
y:
	L = l
	goto z
A:
	ab = 3
	ac = 0
	m.StepsLeft = b - 1
	aY = Fn5455(m, o, L, k, g, ab, ac, 33, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		y = k
		z = L
		A = n
		B = g
		C = v
		D = ab
		goto a
	}
	x = aY
	goto B
C:
	ad = p + 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = x
	m.G0 = t + 16
	goto D
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, k, W int32
	var y, z, X, A, B, aJ, aK, aL, aM, aN, aO, aP, p, aQ, aR, l int32
	var g, q, r, aS, Y, aT, aU, Z, aa, ab, ac, ad, c, h, s, e int32
	var n, t, aV, i, C, aW, ae, aX, af, ag, ah, D, E, ai, aj, ak int32
	var al, am, F, an, ao, aY, ap, aq, ar, G, H, as, at, au, aZ, a0 int32
	var I, a1, u, v, w, x, a2, a3, av, a4, o, a5, a6, aw, J, K int32
	var L, N, a7, a8, O, a9, ba, bb, P, Q, R, S, T, U, V, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	j = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	k = l0
	W = l1
	y = l2
	z = j
	X = j
	A = j
	B = j
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	p = j
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	g = W
	q = y
	r = X
j:
	aS = m.G1
	Y = 0
	if base.B2i32(aS == Y)|base.B2i32(p == Y) != 0 {
		goto k
	}
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	c = k
	h = q
	s = z
	e = r
	n = A
	t = B
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	u = c
	v = h
	w = s
	x = e
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	o = u
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	J = o
	K = v
	L = w
	N = x
b:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	O = J
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aC
	W = aI
	y = aD
	z = aE
	X = aF
	A = aG
	B = aH
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	p = aP
	goto h
i:
	aR = m.G0
	l = aR - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	g = l
	q = l + 4
	r = l + 12
	goto j
k:
	m.StepsLeft = b - 1
	Fn5585(m, q, k, r)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		P = k
		Q = q
		R = z
		S = r
		T = A
		U = B
		V = 0
		goto a
	}
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Z + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c = ad
	h = aa
	s = ad & 1
	e = Z
	n = ab
	t = ac
	goto n
o:
	if s == 0 {
		goto y
	}
	ae = e + 1
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aX) < uint32(ae) {
		J = c
		K = h
		L = s
		N = e
		goto b
	}
	G = int32(uint32(c) >> 1)
	H = ae
c:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = 0
	if as < at {
		I = at
		goto d
	}
	au = as & 16777215
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aZ <= au {
		I = 0
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[7])))
	I = a0
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = n + H
	v = G
	w = a1
	x = I
	goto p
z:
	af = i - 1
	ag = 3
	ah = af & ag
	if uint32(i-2) < uint32(ag) {
		goto A
	}
	D = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + 4
	if af&-4 != E {
		D = E
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E+t-3)))
	aj = 16711935
	ak = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	if ah == 0 {
		G = ak
		H = C
		goto c
	}
	al = ak
	am = D + 5
C:
	F = n + (am + e)
	an = al
	ao = ah
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = aY | an<<8
	aq = 1
	ar = ao - aq
	if ar != 0 {
		F = F + aq
		an = ap
		ao = ar
		goto D
	}
	G = ap
	H = C
	goto c
y:
	if c != 0 {
		goto E
	}
	i = 9
F:
	C = e + i
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(C) <= uint32(aW) {
		goto z
	}
	J = c
	K = h
	L = i
	N = e
	goto b
E:
	i = base.I32_ctz(c) + 1
	goto F
A:
	al = int32(uint32(c) >> (uint(i) % 32))
	am = 1
	goto C
q:
	m.StepsLeft = b - 1
	a3 = Fn7938(m, u, v, x, w)
	a = m.M
	b = m.StepsLeft
	av = 1
	a4 = m.G1
	if a4 == av {
		P = u
		Q = v
		R = w
		S = x
		T = n
		U = t
		V = av
		goto a
	}
	o = a3
	goto r
s:
	if o&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a6 = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	aw = a6
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return aw
G:
	aw = o<<8 | 14
	goto H
t:
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
	O = a8
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		P = O
		Q = K
		R = L
		S = N
		T = n
		U = t
		V = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, a1, a2, a3, a4, a5, J, a6, a7, a8, ad, c, k, a9, ba, bb int32
	var bc, bd, be, bf, i, bg, bh, bi, K, ae, af, r, bj, ag, bk, ah int32
	var z, bl, bm, bn, bo, bp, L, bq, br, bs, j, s, ai, bt, bu, bv int32
	var bw, bx, by, bz, N, bA, q, bB, bC, aj, ak, al, A, B, bD, O int32
	var am, bE, an, bF, bG, bH, ao, bI, ap, bJ, bK, C, D, bL, aq, bM int32
	var bN, ar, as, at, bO, bP, bQ, bR, bS, bT, P, bU, bV, bW, au, bX int32
	var t, bY, av, bZ, b0, b1, Q, aw, ax, u, b2, ay, b3, b4, az, b5 int32
	var e, b6, b7, aA, aB, aC, aD, b8, b9, ca, R, aE, aF, v, cb, aG int32
	var cc, cd, ce, w, cf, aH, cg, ch, aI, aJ, ci, aK, aL, aM, f, g int32
	var cj, aN, aO, S, ck, h, E, cl, cm, F, cn, T, co, cp, cq, cr int32
	var cs, x, ct, cu, cv, cw, cx, U, V, G, aP, aQ, cy, cz, cA, cB int32
	var cC, cD, cE, aR, cF, cG, W, aS, cH, cI, cJ, X, Y, cK, aT, cL int32
	var cM, aU, cN, cO, cP, cQ, cR, cS, cT, y, cU, cV, cW, aV, cX, d int32
	var cY, cZ, Z, c0, c1, aW, H, aX, aY, c2, c3, c4, I, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, aa, dh, di, dj, dk, dl, dm int32
	var dn, do, aZ, dp, dq, dr, ds, dt, du, dv, a0, dw, dx, dy, dz, dA int32
	var dB, dC, l, n, o, p, dD, dE, dF, dG, dH, dI, ab, dJ, dK, dL int32
	ac = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	ad = l0
	c = l1
	k = ac
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	i = ac
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	r = ad
r:
	bj = m.G1
	if r != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	av = r
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	u = av
x:
	b2 = m.G1
	if u != 0 {
		goto y
	}
	ay = 1
z:
	if ay != 0 {
		goto A
	}
	aD = u
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	v = aD
D:
	cb = m.G1
	if v != 0 {
		goto E
	}
	aG = 1
F:
	if aG != 0 {
		goto G
	}
	aH = v
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	aM = aH
J:
	f = aM
	g = c
a:
	cj = m.G1
	if cj != 0 {
		goto K
	}
	aN = 2
L:
	aO = f
	S = aN
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	h = aO
	E = S
d:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	F = E
P:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
	d = F
R:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto S
	}
	Z = d + 20
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if c0&1 != 0 {
		goto T
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aW = c1
U:
	*(*int32)(unsafe.Add(a, uint32(aW))) = h
	H = Z
	aX = h & 3
V:
	if aX != 0 {
		goto W
	}
	aY = 1
X:
	if aY != 0 {
		goto Y
	}
Z:
	c4 = m.G1
	if c4 != 0 {
		goto aa
	}
	I = base.B2i32(d == 0)
ab:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
ad:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 6) != 0 {
		goto af
	}
ag:
	dC = m.G1
	if dC == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = a6
	c = a8
	k = a7
	goto n
b:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = p
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = o
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	m.StepsLeft = b
	return 0
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	i = bf
	goto p
q:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = bi & -2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 18090968 {
		af = 1
		goto aj
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ae != 0 {
		K = ae
		goto ai
	}
e:
	af = 0
aj:
	r = base.B2i32(af == 0)
	goto r
s:
	ag = bj
	goto t
u:
	bk = m.G1
	ah = 0
	if base.B2i32(bk == ah)|base.B2i32(i == ah) != 0 {
		goto ak
	}
	t = r
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
	av = t
	goto v
ak:
	z = 0
	bl = m.G1
	if bl == 2 {
		goto an
	}
	j = c
	s = z
	ai = z
ao:
	bt = m.G1
	if bt == 2 {
		goto ap
	}
	N = z
aq:
	bA = m.G1
	if bA != 0 {
		goto ar
	}
	q = base.B2i32(j == 0)
as:
	bB = m.G1
	if bB == 0 {
		goto at
	}
	al = z
	A = s
	B = q
au:
	bD = m.G1
	if bD == 0 {
		goto av
	}
aw:
	bE = m.G1
	an = 0
	if base.B2i32(bE == an)|base.B2i32(N == an) != 0 {
		goto ax
	}
ay:
	bG = m.G1
	if bG == 0 {
		goto az
	}
aA:
	bH = m.G1
	if bH == 0 {
		goto aB
	}
	C = A
	D = B
f:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(N == 1) != 0 {
		goto aC
	}
aD:
	bN = m.G1
	if bN == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = m.G1
	if bX == 1 {
		l = r
		n = c
		o = k
		p = 0
		goto b
	}
	t = au
	goto al
an:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	br = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j = bq
	s = bs
	ai = br
	goto ao
j:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = at
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ar
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	au = 0
	goto i
ap:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	N = bz
	goto aq
ar:
	q = ai
	goto as
at:
	if q != 0 {
		C = s
		D = q
		goto f
	}
	if j&3 != 0 {
		C = s
		D = q
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&31 != 12 {
		C = s
		D = q
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ak = aj & -2
	al = ak
	A = aj
	B = ak
	goto au
av:
	O = al
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18090968 {
		goto aA
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if am != 0 {
		O = am
		goto aF
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4019(m, B, 18090968)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ar = A
		as = B
		at = 0
		goto j
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	ao = j + 20
	if A&1 != 0 {
		goto aG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bI
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	au = bK
	goto i
aG:
	ap = ao
	goto aH
aC:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16836960)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bM = m.G1
	if bM == aq {
		ar = C
		as = D
		at = aq
		goto j
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if t != 0 {
		h = t
		E = c
		goto d
	}
	f = t
	g = c
	goto a
w:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 != 12 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = b1 & -2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 18074496 {
		ax = 6
		goto aJ
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aw != 0 {
		Q = aw
		goto aI
	}
g:
	ax = 0
aJ:
	u = base.B2i32(ax == 0)
	goto x
y:
	ay = b2
	goto z
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 1) != 0 {
		goto aK
	}
	e = u
aL:
	b6 = m.G1
	if b6 == 0 {
		goto aM
	}
	aD = e
	goto B
aK:
	m.StepsLeft = b - 1
	b4 = Fn6429(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	b5 = m.G1
	if b5 == az {
		l = u
		n = c
		o = k
		p = az
		goto b
	}
	e = b4
	goto aL
aM:
	b7 = base.B2i32(e == 0)
	if e == 0 {
		f = e
		g = b7
		goto a
	}
	aA = e & 3
	if aA != 0 {
		f = e
		g = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = base.B2i32(aB&127007 != 28698)
	if aB&127007 != 28698 {
		f = e
		g = aC
		goto a
	}
	h = e
	E = aC
	goto d
C:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9&31 != 12 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = ca & -2
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 18074624 {
		aF = 6
		goto aO
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aE != 0 {
		R = aE
		goto aN
	}
h:
	aF = 0
aO:
	v = base.B2i32(aF == 0)
	goto D
E:
	aG = cb
	goto F
G:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto aP
	}
	w = v
aQ:
	cf = m.G1
	if cf == 0 {
		goto aR
	}
	aH = w
	goto H
aP:
	m.StepsLeft = b - 1
	cd = Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		l = v
		n = c
		o = k
		p = 2
		goto b
	}
	w = cd
	goto aQ
aR:
	if w != 0 {
		h = w
		E = c
		goto d
	}
	f = w
	g = c
	goto a
I:
	ch = base.B2i32(c == 0)
	if c == 0 {
		f = ch
		g = c
		goto a
	}
	aI = c & 3
	if aI != 0 {
		f = aI
		g = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = base.B2i32(aJ&31 != 12)
	if aJ&31 != 12 {
		f = ci
		g = c
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = base.B2i32(aK&-2 == 17975764)
	if aK&-2 == 17975764 {
		aO = aL
		S = c
		goto M
	}
	aM = aL
	goto J
K:
	aN = g
	goto L
N:
	m.StepsLeft = b
	return S
O:
	cm = *(*int32)(unsafe.Add(a, _consts[71]))
	F = cm
	goto P
Q:
	T = 0
	co = m.G1
	if co == 2 {
		goto aS
	}
	U = F
	V = 4
	G = 17975764
	aP = T
	aQ = T
aT:
	cy = m.G1
	if cy == 2 {
		goto aU
	}
	aR = T
aV:
	cF = m.G1
	if cF == 0 {
		goto aW
	}
	X = aP
	Y = aQ
aX:
	cK = m.G1
	aT = 0
	if base.B2i32(cK == aT)|base.B2i32(aR == aT) != 0 {
		goto aY
	}
	aU = G
aZ:
	cN = m.G1
	if cN == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cX = m.G1
	if cX == 1 {
		l = h
		n = F
		o = k
		p = 3
		goto b
	}
	d = aV
	goto R
aS:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	U = ct
	V = cu
	G = cv
	aP = cx
	aQ = cw
	goto aT
a1:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = X
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	aV = 0
	goto k
aU:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = cE
	goto aV
aW:
	cG = m.G0
	W = cG - 16
	m.G0 = W
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aS
	cH = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+328)))
	X = cJ
	Y = W
	goto aX
aY:
	m.StepsLeft = b - 1
	cL = Fn4474(m, X, U, V, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto a1
	}
	aU = cL
	goto aZ
a0:
	m.G0 = Y + 16
	aV = aU
	goto k
S:
	H = k
	aX = k
	goto V
T:
	aW = Z
	goto U
W:
	aY = cY
	goto X
Y:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 4) != 0 {
		goto a2
	}
a3:
	goto Z
a2:
	m.StepsLeft = b - 1
	Fn4467(m, d, h)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = h
		n = d
		o = H
		p = 4
		goto b
	}
	goto a3
aa:
	I = h
	goto ab
ac:
	if I != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c6&8 != 0 {
		goto c
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = I
		n = d
		o = H
		p = 5
		goto b
	}
	goto c
af:
	da = m.G1
	if da == 2 {
		goto a4
	}
	aa = d
a5:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto a6
	}
	aZ = 0
a7:
	if base.B2i32(dh == 0)|base.B2i32(aZ == 0) != 0 {
		goto a8
	}
a9:
	dq = m.G1
	if dq == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dB = m.G1
	if dB == 1 {
		l = I
		n = d
		o = H
		p = 6
		goto b
	}
	goto ag
a4:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aa = dg
	goto a5
ba:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + a0
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aa
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + a0
	goto l
a6:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aZ = do
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn6630(m, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto ba
	}
	goto a9
ah:
	m.StepsLeft = b
	return d
}
func Fn5798(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aL, aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, aV, aW, c, ae int32
	var P, af, Q, R, A, aX, aY, aZ, a0, a1, a2, a3, h, a4, a5, ag int32
	var e, x, a6, ah, B, a7, a8, a9, ba, bb, C, bc, bd, be, bf, D int32
	var ai, aj, ak, bg, bh, bi, bj, bk, bl, bm, S, bn, bo, T, E, F int32
	var U, bp, al, bq, br, G, bs, bt, am, an, bu, bv, ao, bw, ap, aq int32
	var bx, ar, as, by, bz, bA, bB, bC, bD, H, bE, bF, bG, at, bH, d int32
	var bI, bJ, au, V, av, aw, bK, bL, ax, i, j, W, bM, ay, bN, bO int32
	var bP, bQ, bR, az, bS, bT, I, aA, bU, X, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aB, b3, b4, Y, b5, aC, b6, b7, Z, b8, b9, ca, cb, cc int32
	var cd, aD, ce, cf, cg, aE, aF, ch, k, ci, cj, n, ck, cl, cm, cn int32
	var co, cp, y, cq, cr, aG, aa, cs, aH, ab, ct, z, cu, cv, J, K int32
	var cw, cx, cy, aI, o, L, cz, cA, N, cB, cC, cD, aJ, O, aK, cE int32
	var cF, ac, ad, cG, cH, cI, p, q, r, s, t, u, v, w, cJ, cK int32
	var cL, cM, cN, cO, l, cP, cQ, cR int32
	f = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	c = l0
	ae = f
	P = f
	af = f
	Q = f
	R = f
	A = f
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	h = f
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	e = ae
	x = af
m:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(h == ah) != 0 {
		goto n
	}
	d = P
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	i = x
	j = Q
	W = R
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	k = W
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	n = A
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	y = i
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	z = y
b:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	J = c
	K = e
B:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	aI = J
	o = K
	L = z
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	N = aI
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aJ = N
	O = o
	aK = L
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	ac = aJ
	ad = O
N:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	cI = m.G1
	if cI == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 28
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = aQ
	ae = aR
	P = aW
	af = aS
	Q = aT
	R = aU
	A = aV
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h = a3
	goto k
l:
	a5 = m.G0
	ag = a5 - 48
	m.G0 = ag
	e = ag
	x = 16879121
	goto m
n:
	B = 0
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	D = c
	ai = B
	aj = B
	ak = B
S:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	S = B
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	E = ai
	F = aj
	U = ak
W:
	bp = m.G1
	al = 0
	if base.B2i32(bp == al)|base.B2i32(S == al) != 0 {
		goto X
	}
	G = D
Y:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto Z
	}
	am = base.B2i32(G == 2)
aa:
	if am != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	aq = E
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		p = c
		q = e
		r = P
		s = x
		t = Q
		u = R
		v = A
		w = 0
		goto a
	}
	d = at
	goto o
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bc
	ai = bf
	aj = bd
	ak = be
	goto S
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = as
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	at = 0
	goto c
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	S = bm
	goto U
V:
	bo = m.G0
	T = bo - 16
	m.G0 = T
	E = 2
	F = T + 15
	U = T
	goto W
X:
	m.StepsLeft = b - 1
	bq = Fn8430(m, D, F, 4644)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ar = D
		as = 0
		goto d
	}
	G = bq
	goto Y
Z:
	am = F
	goto aa
ab:
	an = bs
	goto ac
ad:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
	ap = E
ah:
	aq = ap
	goto ae
ag:
	m.StepsLeft = b - 1
	bv = Fn7560(m, G)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		ar = G
		as = ao
		goto d
	}
	ap = bv
	goto ah
af:
	m.G0 = U + 16
	at = aq
	goto c
p:
	if c == 0 {
		V = x
		goto e
	}
	if c&3 != 0 {
		V = x
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ&31 == 2 {
		goto ai
	}
	au = 16879121
aj:
	V = au
e:
	av = d + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bK = base.B2i32(aw&32 == 0)
	if aw&32 == 0 {
		goto ak
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bL
al:
	i = V
	j = ax
	W = bK
	goto q
ai:
	au = 16803994
	goto aj
ak:
	ax = av
	goto al
r:
	ay = 0
	bN = m.G1
	if bN == 2 {
		goto am
	}
	I = d
	aA = ay
an:
	bU = m.G1
	if bU != 0 {
		goto ao
	}
	X = 0
ap:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	aB = ay
ar:
	if base.B2i32(bV == 0)|base.B2i32(aB == 0) != 0 {
		goto as
	}
	Y = I
at:
	b5 = m.G1
	if b5 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	ch = m.G1
	if ch == aF {
		p = c
		q = e
		r = d
		s = i
		t = j
		u = W
		v = A
		w = aF
		goto a
	}
	k = aE
	goto s
av:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aE = 0
	goto f
am:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	bT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	I = bS
	aA = bT
	goto an
ao:
	X = aA
	goto ap
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = b2
	goto ar
as:
	m.StepsLeft = b - 1
	b3 = Fn3568(m, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto av
	}
	Y = b3
	goto at
au:
	if Y < 0 {
		Z = X
		goto g
	}
	aC = Y & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b6 <= aC {
		Z = 0
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[7])))
	Z = b7
g:
	aE = Z
	goto f
t:
	cj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	n = base.B2i32(cj != 1)
	goto u
v:
	if n != 0 {
		z = i
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if cl&1 != 0 {
		z = i
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cm == 35 {
		aI = c
		o = e
		L = i
		goto F
	}
	goto w
x:
	m.StepsLeft = b - 1
	co = Fn8435(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = c
		q = e
		r = d
		s = i
		t = j
		u = k
		v = n
		w = 2
		goto a
	}
	y = co
	goto y
z:
	if c == 0 {
		goto aw
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if cr&8220 != 0 {
		goto ax
	}
	aH = c
ay:
	ab = aH
az:
	ct = base.B2i32(ab != y)
	if ab != y {
		aJ = ct
		O = e
		aK = y
		goto L
	}
	m.G0 = e + 48
	m.StepsLeft = b
	return d
aw:
	ab = 0
	goto az
ax:
	aG = c
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cs&8220 != 0 {
		aG = aa
		goto aA
	}
	aH = aa
	goto ay
A:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = d
	cv = *(*int32)(unsafe.Add(a, _consts[17]))
	J = cv
	K = e + 32
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16997863, K)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		p = J
		q = K
		r = d
		s = z
		t = j
		u = k
		v = n
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	cA = *(*int32)(unsafe.Add(a, _consts[17]))
	N = cA
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16997748, o)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = N
		q = o
		r = d
		s = L
		t = j
		u = k
		v = n
		w = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = d
	cF = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = cF
	ad = O + 16
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16835490, ad)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		p = ac
		q = ad
		r = d
		s = aK
		t = j
		u = k
		v = n
		w = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ay, az, aA, aB, aC, n, aD, aE, aF, aG, aH, aI, B, h, u int32
	var ag, v, w, aJ, aK, aL, aM, aN, aO, aP, j, aQ, aR, ah, e, aS int32
	var ai, aT, aU, c, aV, aW, C, aX, D, E, F, aY, aZ, aj, a0, ak int32
	var al, S, k, a1, a2, G, a3, f, x, a4, a5, H, I, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, J, be, bf, bg, bh, bi, bj, bk, bl, am, bm int32
	var bn, an, bo, bp, bq, br, bs, bt, ao, bu, bv, bw, bx, by, ap, bz int32
	var T, bA, d, K, bB, L, bC, U, V, W, bD, bE, g, l, i, bF int32
	var X, bG, N, y, z, bH, bI, bJ, bK, bL, bM, O, bN, bO, bP, bQ int32
	var P, Y, Z, aa, bR, bS, bT, bU, bV, bW, bX, bY, aq, ar, bZ, b0 int32
	var as, b1, b2, b3, b4, b5, b6, b7, Q, b8, b9, ca, at, cb, ab, cc int32
	var cd, R, ac, ad, ae, ce, au, av, aw, ax, cf, cg, af, ch, ci, cj int32
	var o, p, q, r, s, ck, cl, cm, cn, co, cp, t, cq, cr, cs int32
	A = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	B = l0
	h = l1
	u = l2
	ag = A
	v = A
	w = A
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	j = A
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	e = ag
l:
	aS = m.G1
	ai = 0
	if base.B2i32(aS == ai)|base.B2i32(j == ai) != 0 {
		goto m
	}
	c = B
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	C = u
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	D = C
	E = v
	F = w
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	ak = D
t:
	al = ak
	S = E
	k = F
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	G = al
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	f = G
	x = S
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	I = x
A:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	T = c
C:
	bA = m.G1
	if bA == 0 {
		g = T
		l = f
		i = I
		goto a
	}
	d = T
	K = I
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = f
	W = K
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	g = d
	l = V
	i = W
a:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	N = g
	y = l
	z = i
I:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	ab = N
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
M:
	R = ab
	ac = y
	ad = z
	ae = k
d:
	ce = m.G1
	if ce == 0 {
		goto N
	}
	au = R
	av = ac
	aw = ad
	ax = ae
O:
	cf = m.G1
	if cf == 0 {
		goto P
	}
	af = au
Q:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
S:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = aD
	h = aI
	u = aE
	ag = aF
	v = aG
	w = aH
	goto h
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = s
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	j = aP
	goto j
k:
	aR = m.G0
	ah = aR - 16
	m.G0 = ah
	e = ah
	goto l
m:
	m.StepsLeft = b - 1
	aT = Fn5822(m, B, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		o = B
		p = u
		q = v
		r = w
		s = 0
		goto b
	}
	c = aT
	goto n
o:
	if u != 0 {
		R = c
		ac = u
		ad = v
		ae = w
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+126))))
	C = base.B2i32(aW != 1)
	goto p
q:
	if C != 0 {
		al = C
		S = v
		k = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	D = h + 72
	E = e + 8
	F = e + 12
	goto r
s:
	m.StepsLeft = b - 1
	aZ = Fn7475(m, D, E, F)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a0 = m.G1
	if a0 == aj {
		o = c
		p = D
		q = E
		r = F
		s = aj
		goto b
	}
	ak = aZ
	goto t
v:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+128))))
	G = base.B2i32(a2 != 1)
	goto w
x:
	if G != 0 {
		g = c
		l = G
		i = S
		goto a
	}
	f = c & 3
	x = base.B2i32(c == 0)
	goto y
z:
	if x != 0 {
		d = c
		K = x
		goto c
	}
	if f != 0 {
		d = c
		K = x
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	H = a5&31 - 2
	switch H {
	case 0, 1:
		g = c
		l = f
		i = H
		goto a
	default:
		d = c
		K = H
		goto c
	case 3:
	}
	I = H
	goto A
B:
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	J = c
V:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto W
	}
	am = 0
X:
	if base.B2i32(be == 0)|base.B2i32(am == 0) != 0 {
		goto Y
	}
	an = J
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bz = m.G1
	if bz == 1 {
		o = c
		p = f
		q = I
		r = k
		s = 2
		goto b
	}
	T = ap
	goto C
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	J = bd
	goto V
ab:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ao
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ao
	ap = 0
	goto e
W:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	am = bl
	goto X
Y:
	m.StepsLeft = b - 1
	bm = Fn7526(m, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ab
	}
	an = bm
	goto Z
aa:
	ap = an
	goto e
D:
	L = base.B2i32(d == 0)
	if d == 0 {
		g = d
		l = f
		i = L
		goto a
	}
	if f != 0 {
		g = d
		l = f
		i = L
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	U = bC & 8
	if U != 0 {
		g = d
		l = U
		i = L
		goto a
	}
	V = U
	W = L
	goto E
F:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = d
		p = V
		q = W
		r = k
		s = 3
		goto b
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	X = *(*int32)(unsafe.Add(a, uint32(h+96)))
	if X == 0 {
		R = g
		ac = X
		ad = i
		ae = k
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, _consts[72]))
	N = bG
	y = X
	z = e + 12
	goto I
J:
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	P = y
	Y = N
	Z = 1
	aa = z
ad:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	aq = 0
af:
	if base.B2i32(bR == 0)|base.B2i32(aq == 0) != 0 {
		goto ag
	}
	as = P
ah:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G1
	if cb == 1 {
		o = N
		p = y
		q = z
		r = k
		s = 4
		goto b
	}
	ab = at
	goto K
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bN
	Y = bO
	Z = bP
	aa = bQ
	goto ad
aj:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	at = 0
	goto f
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aq = bY
	goto af
ag:
	ar = 1
	m.StepsLeft = b - 1
	bZ = Fn8649(m, P, Y, Z, aa, ar)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == ar {
		goto aj
	}
	as = bZ
	goto ah
ai:
	at = as
	goto f
L:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h+124))))
	if cd == 0 {
		au = ab
		av = y
		aw = z
		ax = k
		goto O
	}
	goto M
N:
	m.G0 = e + 16
	m.StepsLeft = b
	return R
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16849772
	cg = *(*int32)(unsafe.Add(a, _consts[70]))
	af = cg
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16812945, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		o = af
		p = av
		q = aw
		r = ax
		s = 5
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5877(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ba, bb, bc, bd, be, E, bf, bg, bh, bi, i, aA, aB, aC, bj int32
	var bk, bl, bm, bn, bo, bp, l, bq, br, aD, F, f, d, bs, bt, r int32
	var bu, aE, bv, aF, bw, bx, V, by, aG, bz, s, bA, W, bB, bC, G int32
	var bD, bE, aH, c, j, bF, bG, t, bH, X, bI, bJ, aI, H, bK, Y int32
	var aJ, bL, bM, Z, aK, bN, bO, aa, aL, bP, bQ, aM, I, bR, ab, ac int32
	var bS, bT, aN, bU, bV, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5 int32
	var b6, b7, aO, b8, aP, b9, ca, cb, aQ, cc, cd, aR, aS, ce, cf, cg int32
	var ch, ci, cj, aT, ck, cl, cm, cn, co, aU, cp, J, cq, h, cr, ad int32
	var cs, ct, cu, cv, cw, ae, cx, cy, cz, K, aV, af, cA, cB, cC, cD int32
	var cE, cF, cG, L, cH, cI, aW, u, cJ, aX, cK, cL, v, cM, N, cN int32
	var O, cO, cP, cQ, P, cR, aY, cS, cT, Q, cU, cV, cW, ag, cX, cY int32
	var cZ, ah, ai, aj, c0, c1, c2, c3, c4, c5, ak, c6, c7, c8, c9, da int32
	var aZ, db, dc, e, dd, a0, al, am, an, de, df, ao, dg, dh, a1, ap int32
	var a2, a3, aq, n, ar, o, as, di, dj, at, a4, a5, a6, R, S, dk int32
	var dl, dm, au, av, aw, ax, dn, do, ay, dp, dq, a7, T, a8, a9, p int32
	var q, k, dr, w, x, y, ds, dt, du, az, dv, dw, dx, z, A, B int32
	var C, dy, dz, dA, dB, dC, dD, U, dE, dF, dG int32
	D = 0
	ba = m.G1
	if ba == 2 {
		goto q
	}
	i = l0
	aA = D
	aB = D
	aC = D
r:
	bj = m.G1
	if bj == 2 {
		goto s
	}
	l = D
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	F = aA
	f = aB
	d = aC
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	r = F
x:
	bu = m.G1
	if r != 0 {
		goto y
	}
	aE = 1
z:
	if aE != 0 {
		goto A
	}
	aG = r
B:
	bz = m.G1
	if bz != 0 {
		goto C
	}
	s = f + 12
D:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	G = i
F:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	c = G
	j = s
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
J:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	J = c
L:
	cq = m.G1
	if base.B2i32(cq == 0)&base.B2i32(J == 2) != 0 {
		w = J
		x = j
		y = d
		goto c
	}
	h = J
g:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	a8 = h
	a9 = j
P:
	p = a8
	q = a9
	k = d
a:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	w = p
	x = q
	y = k
c:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	az = w
S:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = bf
	aA = bi
	aB = bg
	aC = bh
	goto r
b:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = C
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
s:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto t
u:
	br = m.G0
	aD = br - 16
	m.G0 = aD
	F = base.B2i32(i == 2)
	f = aD
	d = 0
	goto v
w:
	if F != 0 {
		p = i
		q = F
		k = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[73]))
	r = bt
	goto x
y:
	aE = bu
	goto z
A:
	bv = m.G1
	aF = 0
	if base.B2i32(bv == aF)|base.B2i32(l == aF) != 0 {
		goto W
	}
	V = r
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	aG = V
	goto B
W:
	m.StepsLeft = b - 1
	bw = Fn7939(m, 16863462, 4)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		z = i
		A = r
		B = d
		C = 0
		goto b
	}
	V = bw
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[73])) = V
	goto Z
C:
	s = aG
	goto D
E:
	W = 1
	m.StepsLeft = b - 1
	bB = Fn3477(m, i, 18724976, W, s)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == W {
		z = i
		A = s
		B = d
		C = W
		goto b
	}
	G = bB
	goto F
G:
	bE = base.B2i32(G == 0)
	if G == 0 {
		p = bE
		q = s
		k = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = aH
	j = base.B2i32(aH&255 == 14)
	goto H
I:
	if j == 0 {
		goto aa
	}
ab:
	t = 0
	bH = m.G0
	X = bH - 16
	if c == t {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&31 != 20 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = bJ
h:
	h = ac
	goto g
i:
	goto J
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&31 == 5 {
		h = c
		goto g
	}
	goto i
j:
	if c != 2 {
		goto i
	}
	p = c
	q = j
	k = d
	goto a
aa:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 20 {
		goto ac
	}
	goto ab
d:
	if 44799 < uint32(c) {
		goto ad
	}
	aI = 8
ae:
	H = int32(uint32(c) >> (uint(aI) % 32))
	if H == 0 {
		ab = t
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(bK) <= uint32(H) {
		ab = t
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	aJ = Y + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if bL&1 == 0 {
		goto af
	}
	Z = aJ
ag:
	aK = int32(uint32(H) >> 9)
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bN) <= uint32(aK) {
		I = t
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bO+aK<<2)))
	if aa == 0 {
		I = t
		goto l
	}
	aL = aa + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if bP&1 != 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bQ
ai:
	I = aM + H&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + 12
	if I == 0 {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ab = bR
k:
	ac = ab
	goto h
ad:
	aI = 12
	goto ae
af:
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = bM
	goto ag
ah:
	aM = aL
	goto ai
aj:
	ac = 0
	goto h
K:
	aN = 0
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	g = c
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	aO = aN
an:
	b8 = m.G1
	if b8 != 0 {
		goto ao
	}
	aP = base.B2i32(g == 0)
ap:
	b9 = m.G1
	if b9 == 0 {
		goto aq
	}
ar:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(aO == aQ) != 0 {
		goto as
	}
	aR = g
at:
	aS = aR
au:
	ce = m.G1
	if ce == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cp = m.G1
	if cp == 1 {
		z = c
		A = j
		B = d
		C = 2
		goto b
	}
	J = aU
	goto L
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	g = b0
	goto al
aw:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aT
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = g
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aT
	aU = 0
	goto m
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aO = b7
	goto an
ao:
	aP = aN
	goto ap
aq:
	if aP != 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca&31 == 5 {
		aS = g
		goto au
	}
n:
	goto ar
as:
	m.StepsLeft = b - 1
	cc = Fn6096(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aw
	}
	aR = cc
	goto at
av:
	aU = aS
	goto m
M:
	ad = 0
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	K = h
	aV = ad
	af = ad
ay:
	cA = m.G1
	if cA == 2 {
		goto az
	}
	L = ad
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	u = aV
aC:
	cJ = m.G1
	aX = 0
	if base.B2i32(cJ == aX)|base.B2i32(L == aX) != 0 {
		goto aD
	}
	v = K
aE:
	cM = m.G1
	if cM != 0 {
		goto aF
	}
	N = base.B2i32(v == -1)
aG:
	cN = m.G1
	if cN == 0 {
		goto aH
	}
	P = v
aI:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(L == 1) != 0 {
		goto aJ
	}
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
	Q = P
o:
	cU = m.G1
	if cU == 0 {
		goto aM
	}
	ag = Q
aN:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(L == 2) != 0 {
		goto aO
	}
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
p:
	c9 = m.G1
	if c9 == 1 {
		z = h
		A = j
		B = d
		C = 3
		goto b
	}
	goto N
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 12
	cw = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	K = cx
	aV = cz
	af = cy
	goto ay
e:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aj
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	goto p
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	L = cG
	goto aA
aB:
	cI = m.G0
	aW = cI - 16
	m.G0 = aW
	u = aW
	goto aC
aD:
	m.StepsLeft = b - 1
	cK = Fn3568(m, K)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ah = K
		ai = af
		aj = 0
		goto e
	}
	v = cK
	goto aE
aF:
	N = af
	goto aG
aH:
	if N != 0 {
		cQ = *(*int32)(unsafe.Add(a, _consts[17]))
		P = cQ
		goto aI
	}
	if 3 <= uint32(v) {
		goto aR
	}
aS:
	m.G0 = u + 16
	goto p
aR:
	m.StepsLeft = b - 1
	O = Fn3575(m, v)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if cO != 1 {
		Q = O
		goto o
	}
	m.StepsLeft = b - 1
	cP = Fn3565(m, O)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		Q = O
		goto o
	}
	goto aS
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cS = m.G1
	if cS == aY {
		ah = P
		ai = N
		aj = aY
		goto e
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[74]))
	ag = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16816984, u)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ah = ag
		ai = N
		aj = 2
		goto e
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aZ = h + 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if db&32 != 0 {
		goto aT
	}
	e = aZ
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a0 = dd - 2
	switch a0 {
	case 0:
		goto aV
	default:
		w = a0
		x = e
		y = d
		goto c
	case 2:
		goto aW
	}
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e = dc
	goto aU
aV:
	av = e
	aw = 16832894
	ax = 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto aY
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ay = 1
	dp = int32(*(*int8)(unsafe.Add(a, uint32(do)+uint32(_consts[75]))))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dn)+uint32(_consts[75]))))
	a7 = dp - dq
	if a7 == 0 {
		av = av + ay
		aw = aw + ay
		ax = ax - ay
		goto aX
	}
	T = a7
aZ:
	if T != 0 {
		w = T
		x = e
		y = d
		goto c
	}
	a8 = T
	a9 = e
	goto P
aW:
	al = e
	am = 16846052
	an = 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto a1
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ao = 1
	dg = int32(*(*int8)(unsafe.Add(a, uint32(df)+uint32(_consts[75]))))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(de)+uint32(_consts[75]))))
	a1 = dg - dh
	if a1 == 0 {
		al = al + ao
		am = am + ao
		an = an - ao
		goto a0
	}
	ap = a1
a2:
	if ap == 0 {
		goto a3
	}
	a2 = 16837199
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 != 0 {
		goto a4
	}
	a6 = a2
a5:
	R = a6
	S = 0
f:
	m.StepsLeft = b - 1
	dk = Fn9832(m, S)
	a = m.M
	b = m.StepsLeft
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	m.StepsLeft = b - 1
	dm = Fn9832(m, dl)
	a = m.M
	b = m.StepsLeft
	au = dk - dm
	if au != 0 {
		w = au
		x = e
		y = d
		goto c
	}
	p = au
	q = e
	k = 2
	goto a
a1:
	ap = 0
	goto a2
a3:
	p = ap
	q = e
	k = 1
	goto a
a4:
	aq = e + 1
	n = a2
	ar = 3
	o = a3
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if as == 0 {
		R = n
		S = o
		goto f
	}
	if ar == 0 {
		R = n
		S = o
		goto f
	}
	if o != as {
		goto a7
	}
a8:
	at = 1
	a4 = n + at
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a5 != 0 {
		aq = aq + at
		n = a4
		ar = ar - at
		o = a5
		goto a6
	}
	a6 = a4
	goto a5
a7:
	m.StepsLeft = b - 1
	di = Fn9832(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn9832(m, as)
	a = m.M
	b = m.StepsLeft
	if di != dj {
		R = n
		S = o
		goto f
	}
	goto a8
aY:
	T = 0
	goto aZ
Q:
	m.G0 = f + 16
	m.StepsLeft = b
	return k
R:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	az = du
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16997987, f)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		z = az
		A = x
		B = y
		C = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aT, aU, aV, aW, aX, h, aY, aZ, a0, o, c, af, a1, a2, a3 int32
	var a4, a5, a6, a7, i, a8, a9, ag, P, d, ba, ah, ai, bb, bc, aj int32
	var z, p, bd, ak, be, bf, bg, bh, A, bi, Q, bj, bk, R, bl, S int32
	var B, bm, bn, bo, bp, bq, br, al, bs, C, bt, bu, bv, bw, bx, by int32
	var bz, T, bA, am, bB, bC, bD, an, ao, bE, ap, bF, bG, bH, aq, bI int32
	var bJ, bK, bL, bM, bN, ar, bO, bP, bQ, bR, U, V, bS, as, bT, D int32
	var E, bU, W, bV, bW, bX, bY, bZ, j, b0, b1, b2, b3, b4, b5, X int32
	var F, G, H, at, au, b6, b7, b8, b9, ca, cb, cc, Y, cd, ce, Z int32
	var av, cf, cg, ch, I, J, aa, ci, aw, ax, cj, ck, f, cl, cm, ay int32
	var K, L, ab, cn, az, aA, aB, co, aC, aD, aE, aF, cp, aG, cq, cr int32
	var aH, aI, aJ, aK, cs, ct, cu, cv, cw, cx, k, cy, cz, cA, aL, cB int32
	var e, cC, cD, cE, cF, q, cG, r, s, t, cH, cI, cJ, cK, cL, cM int32
	var l, cN, cO, cP int32
	var ac, cQ, cR, cS, u, aM, v, cT, w, cU, cV, ad, cW, n, aN, aO float64
	var aP, aQ, aR, aS, g, ae, N, x, y float64
	O = 0
	ac = float64(0)
	aT = m.G1
	if aT == 2 {
		goto k
	}
	o = l0
	c = l1
	af = O
	u = ac
	aM = ac
	v = ac
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	i = O
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	P = O
	d = af
	w = aM
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	ai = P
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	z = o
	p = c
t:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(i == ak) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	A = z
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	R = p
z:
	bl = m.G1
	if bl == 0 {
		q = R
		goto b
	}
	S = A
	B = R
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aS = u
C:
	U = S
	V = B
	g = aS
d:
	bS = m.G1
	if bS == 0 {
		goto D
	}
	D = U
	E = V
	N = v
E:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	e = E
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	q = e
b:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 36
	aX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(h)+12))
	cR = *(*float64)(unsafe.Add(a, uint32(h)+20))
	cS = *(*float64)(unsafe.Add(a, uint32(h)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = aY
	c = a0
	af = aZ
	u = cQ
	aM = cR
	v = cS
	goto l
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l)+12)) = x
	*(*float64)(unsafe.Add(a, uint32(l)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(l)+28)) = y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 36
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto n
o:
	a9 = m.G0
	ag = a9 - 16
	m.G0 = ag
	cT = *(*float64)(unsafe.Add(a, uint32(o+12)))
	P = base.B2i32(c&1 == 0)
	d = ag
	w = cT
	goto p
q:
	if P != 0 {
		ai = base.B2i32(c == 0)
		goto r
	}
	ah = c >> 1
	U = ah
	V = c
	g = base.F64_convert_i32_s(ah)
	goto d
s:
	if ai != 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bc&31 - 4 {
	case 0:
		goto M
	default:
	case 6:
		S = o
		B = c
		goto A
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	z = d + 12
	p = d + 8
	goto t
M:
	aj = c + 12
	cU = *(*float64)(unsafe.Add(a, uint32(aj)))
	U = aj
	V = c
	g = cU
	goto d
u:
	m.StepsLeft = b - 1
	Fn5883(m, z, p)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = z
		s = p
		x = u
		y = v
		t = 0
		goto a
	}
	goto v
w:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = bh
	goto x
y:
	Q = 1
	m.StepsLeft = b - 1
	bj = Fn8625(m, A, 47, Q, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == Q {
		r = A
		s = p
		x = u
		y = v
		t = Q
		goto a
	}
	R = bj
	goto z
B:
	bn = m.G1
	if bn == 2 {
		goto N
	}
	C = B
	ad = float64(0)
O:
	bt = m.G1
	if bt == 2 {
		goto P
	}
	T = 0
Q:
	bA = m.G1
	am = 0
	if base.B2i32(bA == am)|base.B2i32(T == am) != 0 {
		goto R
	}
	n = ad
S:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto T
	}
	an = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
U:
	if an != 0 {
		goto V
	}
	ao = 1
W:
	if ao != 0 {
		goto X
	}
	aP = n
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bR = m.G1
	if bR == 1 {
		r = S
		s = B
		x = u
		y = v
		t = 2
		goto a
	}
	aS = aR
	goto C
N:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	cV = *(*float64)(unsafe.Add(a, uint32(al)+4))
	C = bs
	ad = cV
	goto O
g:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*float64)(unsafe.Add(a, uint32(ar)+4)) = aQ
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	aR = float64(0)
	goto f
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	T = bz
	goto Q
R:
	m.StepsLeft = b - 1
	cW = Fn3301(m, C)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aQ = ad
		aq = 0
		goto g
	}
	n = cW
	goto S
T:
	an = C
	goto U
V:
	ao = bC
	goto W
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(T == 1) != 0 {
		goto aa
	}
ab:
	bG = m.G1
	if bG != 0 {
		goto ac
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	aN = math.Float64frombits(uint64(0x7ff0000000000000))
ae:
	aO = aN
af:
	aP = aO
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bF = m.G1
	if bF == ap {
		aQ = n
		aq = ap
		goto g
	}
	goto ab
ac:
	aO = n
	goto af
ad:
	aN = math.Float64frombits(uint64(0xfff0000000000000))
	goto ae
Z:
	aR = aP
	goto f
D:
	if base.F64_ne(g, float64(0)) != 0 {
		ae = base.F64_div(w, g)
		goto h
	}
	if base.F64_eq(w, float64(0)) != 0 {
		ae = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	ae = base.F64_mul(base.F64_mul(w, base.F64_copysign(float64(1), g)), math.Float64frombits(uint64(0x7ff0000000000000)))
h:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	D = as
	E = bT
	N = ae
	goto E
F:
	W = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	X = D
	F = E
	G = 4
	H = 20
	at = W
	au = W
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	Y = W
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	I = X
	J = at
	aa = au
al:
	ci = m.G1
	aw = 0
	if base.B2i32(ci == aw)|base.B2i32(Y == aw) != 0 {
		goto am
	}
	f = I
an:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f&3 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K&31 != 26 {
		goto c
	}
	if K&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K & -131078
	aA = K
	aB = ay
ap:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	aC = aA
	aD = aB
	aE = base.B2i32(co&64 == 0)
aq:
	if aE != 0 {
		goto ar
	}
	aF = 1
as:
	if aF != 0 {
		goto at
	}
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cB = m.G1
	if cB == 1 {
		r = D
		s = E
		x = g
		y = N
		t = 3
		goto a
	}
	e = aL
	goto G
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = b0
	F = b5
	G = b1
	H = b2
	at = b3
	au = b4
	goto ah
j:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aK
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aL = 0
	goto i
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	Y = cc
	goto aj
ak:
	ce = m.G0
	Z = ce - 16
	m.G0 = Z
	av = 12
	cf = *(*int32)(unsafe.Add(a, uint32(X+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+av)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	I = ch
	J = Z
	aa = Z + av
	goto al
am:
	ax = 1
	m.StepsLeft = b - 1
	cj = Fn4460(m, I, F, G, ax, H, aa)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == ax {
		aH = I
		aI = G
		aJ = H
		aK = 0
		goto j
	}
	f = cj
	goto an
ao:
	aC = G
	aD = H
	aE = F
	goto aq
c:
	L = int32(uint32(ay-12) >> 2)
	ab = 127
	cn = base.B2i32(uint32(L) < uint32(ab))
	if uint32(L) < uint32(ab) {
		goto aw
	}
	az = ab
ax:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = az<<19 | 1610612736
	aA = cn
	aB = L
	goto ap
aw:
	az = L
	goto ax
ar:
	aF = cl
	goto as
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(Y == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = b - 1
	Fn4461(m, f)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cq = m.G1
	if cq == aG {
		aH = f
		aI = aC
		aJ = aD
		aK = aG
		goto j
	}
	goto az
av:
	m.G0 = J + 16
	aL = f
	goto i
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = N
	if e == 0 {
		q = e
		goto b
	}
	if e&3 != 0 {
		q = e
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cD&8 != 0 {
		q = e
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = D
		s = e
		x = g
		y = N
		t = 4
		goto a
	}
	goto K
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn5900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, h, c, ae, N, a2 int32
	var a3, a4, a5, a6, a7, a8, i, a9, O, ba, bb, af, ag, ah, P, bc int32
	var ai, aj, bd, be, bf, bg, bh, l, bi, bj, bk, n, Q, ak, bl, bm int32
	var bn, bo, bp, bq, br, A, bs, bt, al, R, o, bu, am, an, ao, ap int32
	var aq, ar, S, bv, as, bw, bx, B, by, bz, at, bA, C, bB, bC, bD int32
	var p, bE, au, av, j, bF, T, U, bG, bH, bI, bJ, bK, bL, q, bM int32
	var bN, bO, aw, bP, r, bQ, s, ax, bR, ay, bS, az, d, D, bT, E int32
	var bU, bV, t, bW, aA, bX, bY, aB, bZ, V, b0, F, b1, W, b2, b3 int32
	var b4, b5, b6, G, b7, b8, b9, ca, H, X, Y, Z, cb, cc, cd, ce int32
	var cf, cg, ch, ci, aC, aD, cj, ck, aE, cl, cm, cn, co, cp, cq, cr int32
	var I, cs, ct, cu, aF, cv, f, cw, cx, aG, aH, cy, cz, cA, J, cB int32
	var aI, aJ, aK, cC, aL, u, aa, cD, cE, cF, aM, aN, cG, v, w, x int32
	var cH, cI, cJ, cK, cL, cM, y, cN, cO, cP int32
	var cQ, aO, ab, e, aP, cR, cS, aQ, aR, ac, g, cT, aS, cU, ad, K float64
	var z float64
	L = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	h = l0
	c = l1
	ae = L
	N = L
	aO = float64(0)
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	i = L
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	O = ae
	e = aO
m:
	ba = m.G1
	if ba|O == 0 {
		goto n
	}
	P = O
o:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(i == ai) != 0 {
		goto p
	}
	r = c
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	s = r
	ax = P
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	d = s
	D = ax
c:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	E = base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000)))
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	t = E
x:
	bW = m.G1
	if t != 0 {
		goto y
	}
	aA = 1
z:
	if aA != 0 {
		goto A
	}
	F = t
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	f = F
D:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto E
	}
	if f == 10 {
		u = d
		aa = f
		goto e
	}
	aG = base.B2i32(f&-3 == 0)
F:
	if aG != 0 {
		goto G
	}
	aH = 1
H:
	if aH != 0 {
		goto I
	}
	aK = d
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	u = aK
	aa = f
e:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	aM = u
M:
	aN = aM
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = aY
	c = a1
	ae = aZ
	N = a0
	aO = cQ
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = x
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = N
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto k
l:
	ab = *(*float64)(unsafe.Add(a, uint32(h+12)))
	if base.F64_ne(ab, ab) == 0 {
		O = c & 1
		e = ab
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	bb = base.B2i32(c == 0)
	if c == 0 {
		d = c
		D = bb
		goto c
	}
	af = c & 2
	if af != 0 {
		d = c
		D = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = base.B2i32(ag&31 != 10)
	if ag&31 != 10 {
		s = c
		ax = ah
		goto s
	}
	P = ah
	goto o
p:
	aj = 0
	aP = float64(0)
	bd = m.G1
	if bd == 2 {
		goto P
	}
	n = c
	Q = h
	ak = aj
	aQ = aP
	aR = aP
Q:
	bl = m.G1
	if bl == 2 {
		goto R
	}
	A = aj
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	R = Q
	o = ak
	g = aQ
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	S = R
	ad = g
	K = aR
W:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(A == as) != 0 {
		goto X
	}
	B = S
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
	C = B
aa:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
	p = C
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	av = p
ae:
	j = av
b:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bP = m.G1
	if bP == 1 {
		v = c
		w = P
		x = 0
		goto a
	}
	r = aw
	goto q
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	cR = *(*float64)(unsafe.Add(a, uint32(l)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(l)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bi
	Q = bk
	ak = bj
	aQ = cR
	aR = cS
	goto Q
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = U
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	aw = 0
	goto f
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	A = br
	goto S
T:
	bt = m.G0
	al = bt - 16
	m.G0 = al
	ac = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	R = base.F64_eq(ac, ac)
	o = al
	g = ac
	goto U
V:
	if R == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cT = Fn9788(m, g, o+8)
	a = m.M
	b = m.StepsLeft
	an = 0
	ao = base.B2i32(n&1 == an)
	if ao == an {
		goto ai
	}
	cU = *(*float64)(unsafe.Add(a, uint32(o)+8))
	S = ao
	ad = cU
	K = cT
	goto W
ag:
	j = 2
	goto b
ah:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aj
	}
	am = 3
ak:
	j = am
	goto b
aj:
	am = -1
	goto ak
ai:
	ap = 1
	aS = base.F64_convert_i32_s(n >> (uint(ap) % 32))
	if base.F64_gt(aS, g) != 0 {
		goto al
	}
	aq = ap
am:
	if base.F64_gt(g, aS) != 0 {
		goto an
	}
	ar = aq
ao:
	j = ar
	goto b
al:
	aq = 3
	goto am
an:
	ar = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bw = Fn3299(m, ad)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		T = S
		U = 0
		goto d
	}
	B = bw
	goto Y
Z:
	m.StepsLeft = b - 1
	bz = Fn3267(m, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		T = B
		U = at
		goto d
	}
	C = bz
	goto aa
ab:
	m.StepsLeft = b - 1
	bC = Fn3303(m, n, C)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		T = C
		U = 2
		goto d
	}
	p = bC
	goto ac
ad:
	if base.F64_eq(K, float64(0)) != 0 {
		j = p
		goto b
	}
	if p != 1 {
		j = p
		goto b
	}
	if base.F64_lt(K, float64(0)) != 0 {
		goto ap
	}
	au = -1
aq:
	av = au
	goto ae
ap:
	au = 3
	goto aq
af:
	m.G0 = o + 16
	aw = j
	goto f
r:
	if r&1 == 0 {
		aN = r
		goto N
	}
	m.StepsLeft = b
	return 1 - r&-2
t:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = base.B2i32(ay&31 != 4)
	if ay&31 != 4 {
		d = s
		D = bS
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(s+12)))
	if base.F64_ne(z, z) != 0 {
		goto ar
	}
	if base.F64_eq(e, z) != 0 {
		goto as
	}
	if base.F64_gt(e, z) != 0 {
		goto at
	}
	if base.F64_lt(e, z) != 0 {
		goto au
	}
	az = 2
av:
	m.StepsLeft = b
	return az
ar:
	m.StepsLeft = b
	return 2
as:
	m.StepsLeft = b
	return 1
at:
	m.StepsLeft = b
	return 3
au:
	az = -1
	goto av
u:
	E = D
	goto v
w:
	if E != 0 {
		u = d
		aa = E
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, _consts[77]))
	t = bV
	goto x
y:
	aA = bW
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto aw
	}
	V = t
ax:
	b0 = m.G1
	if b0 == 0 {
		goto ay
	}
az:
	F = V
	goto B
aw:
	m.StepsLeft = b - 1
	bY = Fn7939(m, 16939681, 9)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bZ = m.G1
	if bZ == aB {
		v = d
		w = t
		x = aB
		goto a
	}
	V = bY
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[77])) = V
	goto az
C:
	W = 0
	b2 = m.G1
	if b2 == 2 {
		goto aA
	}
	H = d
	X = F
	Y = W
	Z = W
aB:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto aC
	}
	aC = W
aD:
	if base.B2i32(cb == 0)|base.B2i32(aC == 0) != 0 {
		goto aE
	}
	aE = H
aF:
	cl = m.G1
	if cl == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = m.G1
	if cv == 1 {
		v = d
		w = F
		x = 2
		goto a
	}
	f = aF
	goto D
aA:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b7
	X = b8
	Y = b9
	Z = ca
	goto aB
aH:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aF = 0
	goto g
aC:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aC = ci
	goto aD
aE:
	aD = 0
	m.StepsLeft = b - 1
	cj = Fn8637(m, H, X, Y, Z, 10, aD)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aH
	}
	aE = cj
	goto aF
aG:
	aF = aE
	goto g
E:
	aG = N
	goto F
G:
	aH = cw
	goto H
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto aI
	}
	J = d
aJ:
	cB = m.G1
	if cB == 0 {
		goto aK
	}
	aK = J
	goto J
aI:
	m.StepsLeft = b - 1
	cz = Fn3263(m, f, h, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		v = d
		w = f
		x = 3
		goto a
	}
	J = cz
	goto aJ
aK:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aL
	}
	aI = (J ^ -1) >> 31
aM:
	aJ = 1
	m.StepsLeft = b
	return aI<<(uint(aJ)%32) | aJ
aL:
	aI = base.B2i32(J <= 0)
	goto aM
K:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aN
	}
	aL = -1
aO:
	m.StepsLeft = b
	return aL
aN:
	aL = 3
	goto aO
L:
	m.StepsLeft = b - 1
	cE = Fn5885(m, h, u, 135)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		v = u
		w = aa
		x = 4
		goto a
	}
	aM = cE
	goto M
O:
	m.StepsLeft = b
	return aN
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aF, aG, aH, aI, aJ, t, aK, aL, aM, aN, c, d, W, k, aO int32
	var aP, aQ, aR, aS, aT, aU, l, aV, u, aW, X, Y, v, aX, Z, aY int32
	var f, aZ, a0, aa, a1, a2, K, a3, ab, w, a4, ac, a5, a6, a7, a8 int32
	var a9, n, ba, bb, bc, o, L, ad, bd, be, bf, bg, bh, bi, bj, x int32
	var bk, bl, ae, N, p, bm, af, ag, ah, ai, aj, ak, O, bn, al, bo int32
	var bp, y, bq, br, am, bs, z, bt, bu, bv, q, bw, an, ao, g, bx int32
	var P, Q, by, bz, bA, bB, bC, bD, r, bE, bF, bG, ap, aq, bH, A int32
	var bI, ar, as, at, h, s, bJ, bK, bL, R, bM, i, au, bN, j, S int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, av, bW, bX, B, T, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aw, b6, b7, ax, b8, b9, ca, cb, cc, cd, ce int32
	var ay, cf, cg, ch, az, ci, aA, C, cj, D, E, F, G, ck, cl, cm int32
	var cn, co, cp, H, cq, cr, cs int32
	var aB, ct, cu, aC, aD, U, e, cv, aE, cw, V, I float64
	J = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	c = l0
	d = l1
	W = J
	k = J
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	l = J
k:
	aV = m.G1
	if aV != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	v = u
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	f = v
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
s:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	K = c
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	w = K
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	A = w
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	h = A
	s = f
c:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	i = R
	au = s
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	j = au
	S = k
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	aA = j
J:
	C = aA
d:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aK
	d = aN
	W = aL
	k = aM
	goto i
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = G
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		au = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if c>>(uint(X)%32) <= d>>(uint(X)%32) {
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
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aY&31 - 4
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
	a1 = Fn3303(m, d, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		D = c
		E = f
		F = k
		G = 0
		goto b
	}
	K = a1
	goto u
v:
	if K != -1 {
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
	aB = float64(0)
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	o = w
	L = d
	ad = ac
	aC = aB
	aD = aB
Q:
	bd = m.G1
	if bd == 2 {
		goto R
	}
	x = ac
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	N = L
	p = ad
	e = aC
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	O = N
	V = e
	I = aD
W:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = O
Y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bH = m.G1
	if bH == aq {
		D = w
		E = f
		F = k
		G = aq
		goto b
	}
	A = ap
	goto y
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 28
	a9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cu = *(*float64)(unsafe.Add(a, uint32(n)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ba
	L = bc
	ad = bb
	aC = ct
	aD = cu
	goto Q
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
	ap = 0
	goto f
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto S
T:
	bl = m.G0
	ae = bl - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(L+12)))
	N = base.F64_eq(U, U)
	p = ae
	e = U
	goto U
V:
	if N == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cv = Fn9788(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cw = *(*float64)(unsafe.Add(a, uint32(p)+8))
	O = ah
	V = cw
	I = cv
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
	aE = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aE, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aE) != 0 {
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
	bo = Fn3299(m, V)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = O
		Q = 0
		goto e
	}
	y = bo
	goto Y
Z:
	m.StepsLeft = b - 1
	br = Fn3267(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		P = y
		Q = am
		goto e
	}
	z = br
	goto aa
ab:
	m.StepsLeft = b - 1
	bu = Fn3303(m, o, z)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		P = z
		Q = 2
		goto e
	}
	q = bu
	goto ac
ad:
	if base.F64_eq(I, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(I, float64(0)) != 0 {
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
	ar = 6
	if A == 1 {
		goto ar
	}
	as = 0
as:
	if A == -1 {
		goto at
	}
	at = as
au:
	m.StepsLeft = b
	return at
ar:
	as = ar
	goto as
at:
	at = ar
	goto au
A:
	m.StepsLeft = b - 1
	bK = Fn5886(m, h, d, 138)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = h
		E = s
		F = k
		G = 2
		goto b
	}
	R = bK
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
		C = j
		goto d
	}
	if i&2 != 0 {
		C = j
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP&31 != 10 {
		C = j
		goto d
	}
	goto H
I:
	bR = m.G1
	if bR == 2 {
		goto av
	}
	B = i
	T = d
aw:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ax
	}
	aw = 0
ay:
	if base.B2i32(bY == 0)|base.B2i32(aw == 0) != 0 {
		goto az
	}
	ax = B
aA:
	b8 = m.G1
	if b8 == 0 {
		az = ax
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		D = i
		E = j
		F = S
		G = 3
		goto b
	}
	aA = az
	goto J
av:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	bX = *(*int32)(unsafe.Add(a, uint32(av)+4))
	B = bW
	T = bX
	goto aw
aB:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = B
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = T
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	az = 0
	goto g
ax:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aw = b5
	goto ay
az:
	m.StepsLeft = b - 1
	b6 = Fn3306(m, B, T, 3)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aB
	}
	ax = b6
	goto aA
K:
	m.StepsLeft = b
	return C
}
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, W, X, Y, Z, aa, x, ab, ac, ad, h, j, g, ae, af, ag int32
	var ah, ai, aj, ak, c, al, I, am, an, J, ao, K, L, ap, aq, y int32
	var ar, N, as, O, o, k, at, p, au, av, P, aw, z, ax, q, ay int32
	var az, aA, r, aB, aC, aD, A, aE, i, n, aF, aG, Q, aH, aI, aJ int32
	var B, aK, R, aL, S, s, l, aM, t, aN, aO, aP, C, aQ, u, aR int32
	var aS, aT, v, aU, aV, aW, D, aX, w, E, aY, T, aZ, a0, F, U int32
	var a1, V, a2, a3, d, e, f, a4, a5, a6, a7, a8, a9, G, ba, bb int32
	var bc int32
	var bd int64
	H = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	h = l0
	j = l1
	g = l2
c:
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = H
e:
	al = m.G1
	if al == 0 {
		goto f
	}
	I = H
g:
	am = m.G1
	if am == 0 {
		goto h
	}
i:
	an = m.G1
	if h != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	N = h
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	o = N
	k = j
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	p = o
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	z = p
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	q = z
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	r = q
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
	A = r
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	i = A
	n = k
A:
	aF = m.G1
	if base.B2i32(aF == 0)&base.B2i32(2 <= uint32(i)) != 0 {
		F = i
		U = n
		goto B
	}
	aG = m.G1
	if i != 0 {
		goto C
	}
	Q = 1
D:
	if Q != 0 {
		goto E
	}
	R = i
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	s = R
	l = n
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	t = s
J:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(c == 5) != 0 {
		goto K
	}
	C = t
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	u = C
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(c == 6) != 0 {
		goto O
	}
	v = u
P:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 7) != 0 {
		goto Q
	}
	D = v
R:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	w = D
	E = l
T:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(c == 8) != 0 {
		goto U
	}
V:
	a0 = m.G1
	if a0 == 0 {
		goto W
	}
	F = w
	U = E
B:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(c == 9) != 0 {
		goto X
	}
Y:
	a3 = m.G1
	if a3 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	h = ab
	j = ac
	g = ad
	goto c
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = f
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	m.StepsLeft = b
	return 0
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = ak
	goto e
f:
	bd = *(*int64)(unsafe.Add(a, uint32(g+12)))
	I = base.B2i32(0 <= bd)
	goto g
h:
	if I != 0 {
		i = h
		n = j
		goto A
	}
	if 2 <= uint32(h) {
		w = h
		E = j
		goto T
	}
	goto i
j:
	J = an
	goto k
l:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(c == K) != 0 {
		goto aa
	}
	y = h
ab:
	ar = m.G1
	if ar == 0 {
		goto ac
	}
	N = y
	goto m
aa:
	L = 0
	m.StepsLeft = b - 1
	ap = Fn5914(m, g, L)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		d = h
		e = j
		f = L
		goto a
	}
	y = ap
	goto ab
ac:
	m.StepsLeft = b
	return y
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	o = O
	k = base.B2i32(O&1 == 0)
	goto o
p:
	if k != 0 {
		q = o
		goto u
	}
	p = o >> 1
	goto q
r:
	m.StepsLeft = b - 1
	av = Fn5914(m, g, p)
	a = m.M
	b = m.StepsLeft
	P = 1
	aw = m.G1
	if aw == P {
		d = p
		e = k
		f = P
		goto a
	}
	z = av
	goto s
t:
	m.StepsLeft = b
	return z
v:
	m.StepsLeft = b - 1
	az = Fn5901(m, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		d = q
		e = k
		f = 2
		goto a
	}
	r = az
	goto w
x:
	m.StepsLeft = b - 1
	aC = Fn5914(m, g, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		d = r
		e = k
		f = 3
		goto a
	}
	A = aC
	goto y
z:
	m.StepsLeft = b
	return A
C:
	Q = aG
	goto D
E:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	B = i
ae:
	aK = m.G1
	if aK == 0 {
		goto af
	}
	R = B
	goto F
ad:
	m.StepsLeft = b - 1
	aI = Fn5907(m, g, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		d = i
		e = n
		f = 4
		goto a
	}
	B = aI
	goto ae
af:
	m.StepsLeft = b
	return B
G:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	s = S
	l = base.B2i32(S&1 == 0)
	goto H
I:
	if l != 0 {
		u = s
		goto N
	}
	t = s >> 1
	goto J
K:
	m.StepsLeft = b - 1
	aO = Fn5907(m, g, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		d = t
		e = l
		f = 5
		goto a
	}
	C = aO
	goto L
M:
	m.StepsLeft = b
	return C
O:
	m.StepsLeft = b - 1
	aS = Fn5901(m, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		d = u
		e = l
		f = 6
		goto a
	}
	v = aS
	goto P
Q:
	m.StepsLeft = b - 1
	aV = Fn5907(m, g, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = v
		e = l
		f = 7
		goto a
	}
	D = aV
	goto R
S:
	m.StepsLeft = b
	return D
U:
	T = 1
	m.StepsLeft = b - 1
	Fn8601(m, w, 0, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == T {
		d = w
		e = E
		f = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 1
	m.StepsLeft = b - 1
	Fn8601(m, F, 0, V)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == V {
		d = F
		e = U
		f = 9
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, bj, bk, c, e int32
	var Z, s, aE, aF, aa, bl, bm, bn, bo, bp, bq, br, n, bs, bt, ab int32
	var f, D, bu, o, E, j, aG, aH, p, F, aI, aJ, aK, G, ac, bv int32
	var aL, H, I, g, aM, bw, ad, ae, af, aN, aO, aP, ag, aQ, ah, ai int32
	var bx, aj, ak, J, K, aR, aS, L, by, aT, bz, bA, N, bB, aU, aV int32
	var bC, bD, al, h, aW, bE, O, k, bF, bG, aX, bH, t, bI, bJ, q int32
	var bK, aY, am, aZ, a0, a1, bL, an, P, Q, R, bM, bN, S, bO, bP int32
	var bQ, a2, ao, ap, aq, bR, bS, T, bT, bU, bV, ar, as, U, at, bW int32
	var bX, au, bY, bZ, b0, b1, b2, u, b3, b4, b5, b6, b7, v, r, av int32
	var a3, a4, b8, b9, ca, cb, cc, cd, ce, V, cf, cg, a5, d, W, ch int32
	var ci, X, Y, cj, a6, ck, cl, a7, aw, ax, cm, cn, a8, co, ay, cp int32
	var cq, az, cr, cs, ct, aA, aB, aC, aD, cu, cv, cw, cx, cy, cz, w int32
	var cA, cB, cC, cD, cE, x, y, z, A, B, cF, cG, cH, cI, cJ, cK int32
	var l, cL, cM, cN int32
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	c = l0
	e = l1
	Z = l2
	s = l3
	aE = C
	aF = C
	aa = C
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	n = C
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	f = aE
	D = aF
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	N = c
n:
	bB = m.G1
	aU = 0
	if base.B2i32(bB == aU)|base.B2i32(n == aU) != 0 {
		goto o
	}
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	al = N
	h = D
	aW = aa
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	O = al
	k = aW
t:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	t = O
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	aY = e
x:
	am = t
	aZ = aY
	a0 = h
	a1 = k
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	an = am
	P = aZ
	Q = a0
	R = a1
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	S = an
B:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	a2 = S
	ao = P
	ap = Q
	aq = R
F:
	bR = m.G1
	if bR == 0 {
		goto G
	}
	T = a2
H:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	ar = T
	as = ao
	U = ap
	at = aq
e:
	bW = m.G1
	if bW == 0 {
		goto L
	}
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	cE = m.G1
	if cE == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = be
	e = bk
	Z = bf
	s = bg
	aE = bh
	aF = bi
	aa = bj
	goto h
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = B
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 28
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	n = br
	goto j
k:
	bt = m.G0
	ab = bt - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c
	f = ab
	D = base.B2i32(uint32(e) <= uint32(c))
	goto l
m:
	if D != 0 {
		bA = *(*int32)(unsafe.Add(a, _consts[4]))
		N = bA
		goto n
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	E = base.B2i32(uint32(o-58) < 4294967286)
	if uint32(o-58) < 4294967286 {
		al = c
		h = o
		aW = E
		goto r
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = j
	aG = f + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == j {
		H = c
		I = j
		g = c
		goto b
	}
	p = c + 1
	F = aH
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F&255 != 32 {
		goto R
	}
S:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aJ = p + 1
	if aI != 0 {
		p = aJ
		F = aI
		goto Q
	}
	H = c
	I = j
	g = aJ - 1
b:
	aM = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(bw)+uint32(_consts[78]))))
	if ad == -1 {
		goto T
	}
	if 10 <= ad {
		ak = aM
		J = g
		K = j
		goto f
	}
	ae = 0
	af = ad
	aN = g
	aO = j
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 1
	ag = af + ae*10
	if uint32(ag) < uint32(af) {
		goto V
	}
	aQ = aO
W:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ae)*10)>>32)) != 0 {
		goto X
	}
	ah = aQ
Y:
	ai = aN + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(bx)+uint32(_consts[78]))))
	if aj == -1 {
		goto Z
	}
	if aj < 10 {
		ae = ag
		af = aj
		aN = ai
		aO = ah
		goto U
	}
Z:
	ak = base.B2i32(ah == 0)
	J = ai
	K = ag
f:
	if aG != 0 {
		goto aa
	}
ab:
	if ak == 0 {
		goto ac
	}
	if I != 0 {
		goto ad
	}
	aS = K
ae:
	L = aS
af:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	by = base.B2i32(L == 0)
	if L == 0 {
		an = by
		P = e
		Q = o
		R = E
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	if aT != 0 {
		an = aT
		P = e
		Q = o
		R = E
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bz
	aZ = e
	a0 = o
	a1 = E
	goto y
ag:
	switch F&255 - 43 {
	case 0:
		aK = p
		goto ah
	default:
	case 2:
		goto ai
	}
	aK = p - 1
ah:
	G = aK
	ac = 0
aj:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bv != 48 {
		H = c
		I = ac
		g = G
		goto b
	}
	aL = G + 1
	H = aL
	I = ac
	g = aL
	goto b
R:
	if uint32(base.I32_extend8_s(F)-14) < 4294967291 {
		goto ag
	}
	goto S
ai:
	G = p
	ac = 1
	goto aj
T:
	ak = aM
	J = g
	K = j
	goto f
V:
	aQ = aP
	goto W
X:
	ah = aP
	goto Y
aa:
	if J == g {
		goto ak
	}
	aR = J
al:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aR
	goto ab
ak:
	aR = H
	goto al
ac:
	*(*int32)(unsafe.Add(a, _consts[49])) = 68
	L = -1
	goto af
ad:
	aS = 0 - K
	goto ae
o:
	aV = 0
	m.StepsLeft = b - 1
	Fn3993(m, N, 16791628, aV)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		x = N
		y = e
		z = D
		A = aa
		B = aV
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	O = al + 1
	k = f + 12
	goto t
u:
	m.StepsLeft = b - 1
	bG = Fn6179(m, O, e, h, k)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bH = m.G1
	if bH == aX {
		x = O
		y = e
		z = h
		A = k
		B = aX
		goto a
	}
	t = bG
	goto v
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bJ != 0 {
		a2 = t
		ao = e
		ap = h
		aq = k
		goto F
	}
	q = h - 67
	if 52 <= uint32(q&255) {
		ar = t
		as = q
		U = h
		at = k
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2650780801264351))>>(uint(base.I64_extend_i32_u(q))%64)))&1 == 0 {
		ar = t
		as = q
		U = h
		at = k
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	aY = q
	goto x
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return am
A:
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	S = bN
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16791646, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		x = S
		y = P
		z = Q
		A = R
		B = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	T = bS
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16791583, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		x = T
		y = ao
		z = ap
		A = aq
		B = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto M
N:
	au = 0
	bY = m.G1
	if bY == 2 {
		goto am
	}
	v = 16791654
	r = U
	av = Z
	a3 = au
	a4 = au
an:
	b8 = m.G1
	if b8 == 2 {
		goto ao
	}
	V = au
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
	d = a3
	W = a4
ar:
	ch = m.G1
	if ch == 0 {
		goto as
	}
	X = r
	Y = W
at:
	cj = m.G1
	a6 = 0
	if base.B2i32(cj == a6)|base.B2i32(V == a6) != 0 {
		goto au
	}
	a7 = X
av:
	aw = a7
	ax = Y
aw:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(V == 1) != 0 {
		goto ax
	}
	ay = aw
ay:
	cp = m.G1
	if cp == 0 {
		goto az
	}
	az = v
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(V == 2) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
aE:
	cD = m.G1
	if cD == 1 {
		x = ar
		y = as
		z = U
		A = at
		B = 4
		goto a
	}
	goto O
am:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = b3
	r = b7
	av = b4
	a3 = b5
	a4 = b6
	goto an
c:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aC
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto aE
ao:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	V = ce
	goto ap
aq:
	cg = m.G0
	a5 = cg - 32
	m.G0 = a5
	d = a5
	W = base.B2i32(uint32(r-127) < 4294967201)
	goto ar
as:
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = r & 255
		X = d + 27
		Y = d + 16
		goto at
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	aw = r
	ax = W
	goto aw
au:
	m.StepsLeft = b - 1
	ck = Fn7444(m, X, 5, 16783019, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aA = v
		aB = X
		aC = Y
		aD = 0
		goto c
	}
	a7 = ck
	goto av
ax:
	m.StepsLeft = b - 1
	cn = Fn7673(m, av)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	co = m.G1
	if co == a8 {
		aA = v
		aB = aw
		aC = ax
		aD = a8
		goto c
	}
	ay = cn
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 27
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	az = cq
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16980565, d)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aA = az
		aB = ay
		aC = ax
		aD = 2
		goto c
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
func Fn6197(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bP, bQ, bR, bS, bT, n, bU, bV, bW, bX, bY, bZ, b0, aW, c int32
	var aX, y, i, j, k, b1, b2, b3, b4, b5, b6, b7, l, b8, b9, aD int32
	var e, C, ca, aY, aZ, aE, cb, a0, U, cc, cd, ce, cf, cg, V, ch int32
	var ci, cj, ck, d, a1, a2, W, cl, cm, cn, co, cp, cq, cr, z, cs int32
	var ct, a3, cu, D, A, cv, a4, cw, a5, cx, cy, B, cz, a6, cA, aF int32
	var a7, aG, X, cB, cC, a8, cD, Y, cE, Z, aH, cF, cG, cH, E, F int32
	var cI, cJ, cK, aa, cL, cM, cN, cO, a9, ba, bb, cP, cQ, aI, cR, cS int32
	var cT, G, H, I, J, cU, cV, cW, cX, cY, cZ, ab, c0, c1, c2, bc int32
	var c3, bd, c4, be, ac, h, c5, K, c6, bf, c7, c8, c9, da, db, bg int32
	var dc, dd, ad, bh, de, aJ, df, dg, dh, di, dj, dk, dl, dm, bi, dn int32
	var do, aK, dp, bj, dq, dr, aL, ds, dt, du, dv, dw, dx, bk, dy, dz int32
	var dA, bl, bm, dB, f, dC, dD, dE, bn, o, ae, af, dF, bo, dG, dH int32
	var dI, dJ, dK, L, dL, dM, dN, dO, dP, ag, aM, aN, ah, bp, dQ, dR int32
	var dS, dT, dU, dV, dW, bq, dX, dY, aO, dZ, br, d0, d1, bs, d2, d3 int32
	var d4, d5, d6, d7, d8, N, d9, ea, eb, bt, ec, g, ed, O, ee, ai int32
	var P, ef, bu, eg, eh, ei, ej, ek, aP, el, em, en, aj, aQ, ak, eo int32
	var ep, eq, er, es, et, eu, aR, ev, bv, ew, ex, al, ey, bw, ez, eA int32
	var bx, by, eB, eC, eD, eE, eF, eG, aS, eH, eI, eJ, bz, eK, Q, eL int32
	var eM, R, eN, bA, eO, eP, eQ, eR, eS, am, eT, eU, eV, eW, an, aT int32
	var aU, bB, eX, eY, eZ, e0, e1, e2, e3, bC, e4, e5, aV, e6, bD, e7 int32
	var e8, bE, e9, fa, fb, fc, fd, fe, ff, ao, fg, fh, fi, bF, fj, ap int32
	var fk, fl, bG, fm, fn, fo, fp, fq, bH, fr, fs, aq, bI, ft, fu, fv int32
	var fw, fx, fy, fz, bJ, fA, fB, ar, as, fC, bK, fD, fE, bL, fF, fG int32
	var fH, fI, fJ, fK, fL, bM, fM, fN, fO, bN, fP, bO, at, au, S, av int32
	var aw, ax, fQ, T, ay, az, aA, aB, aC, fR, fS, fT, p, q, r, s int32
	var t, u, v, fU, fV, fW, fX, fY, fZ, w, f0, f1, f2 int32
	x = 0
	bP = m.G1
	if bP == 2 {
		goto n
	}
	aW = l0
	c = l1
	aX = x
	y = x
	i = x
	j = x
	k = x
o:
	b1 = m.G1
	if b1 == 2 {
		goto p
	}
	l = x
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	e = aW
	C = aX
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	aE = C
u:
	cb = m.G1
	a0 = 0
	if base.B2i32(cb == a0)|base.B2i32(l == a0) != 0 {
		goto v
	}
	bd = aE
w:
	c4 = m.G1
	if c4 == 0 {
		goto x
	}
	ac = bd
	h = y
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	K = ac
A:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	f = k
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	o = K
	ae = i
	af = j
E:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	g = ae
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	ai = o
	P = af
I:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	Q = c
K:
	eL = m.G1
	if eL == 0 {
		goto L
	}
	R = ai
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	ap = h
O:
	fk = m.G1
	if fk == 0 {
		goto P
	}
Q:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(l == 5) != 0 {
		goto R
	}
	bO = ap
S:
	at = Q
	au = R
	S = bO
	av = g
	aw = P
	ax = f
c:
	fQ = m.G1
	if fQ == 0 {
		goto T
	}
	T = at
	ay = au
	az = S
	aA = av
	aB = aw
	aC = ax
d:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(l == 6) != 0 {
		goto U
	}
V:
	fT = m.G1
	if fT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = bU
	c = b0
	aX = bV
	y = bX
	i = bW
	j = bY
	k = bZ
	goto o
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = v
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 28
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
	l = b7
	goto q
r:
	b9 = m.G0
	aD = b9 - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c
	e = aD
	C = base.B2i32(c == 0)
	goto s
t:
	if C != 0 {
		T = c
		ay = C
		az = y
		aA = i
		aB = j
		aC = k
		goto d
	}
	if c&3 != 0 {
		T = c
		ay = C
		az = y
		aA = i
		aB = j
		aC = k
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		T = c
		ay = aZ
		az = y
		aA = i
		aB = j
		aC = k
		goto d
	}
	aE = aZ
	goto u
v:
	U = 0
	cc = m.G1
	if cc == 2 {
		goto X
	}
	d = c
	a1 = U
	a2 = U
	W = U
Y:
	cl = m.G1
	if cl == 2 {
		goto Z
	}
	z = U
aa:
	cs = m.G1
	if cs == 0 {
		goto ab
	}
	D = a1
	A = a2
ac:
	cv = m.G1
	if D != 0 {
		goto ad
	}
	a4 = 1
ae:
	if a4 != 0 {
		goto af
	}
	aG = D
	X = W
ag:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(z == 1) != 0 {
		goto ah
	}
	Y = aG
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	Z = Y
	aH = X
e:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
	E = Z
	F = aH
al:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(z == 2) != 0 {
		goto am
	}
	aa = d
an:
	cL = m.G1
	if cL == 0 {
		goto ao
	}
ap:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(z == 3) != 0 {
		goto aq
	}
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	a9 = aa
	ba = E
	bb = F
at:
	cP = m.G1
	if cP == 0 {
		goto au
	}
	aI = a9
av:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(z == 4) != 0 {
		goto aw
	}
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		p = c
		q = aE
		r = y
		s = i
		t = j
		u = k
		v = 0
		goto a
	}
	bd = bc
	goto w
X:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = ch
	a1 = ck
	a2 = ci
	W = cj
	goto Y
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = J
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = G
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = I
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	bc = 0
	goto f
Z:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	z = cr
	goto aa
ab:
	ct = m.G0
	a3 = ct - 16
	m.G0 = a3
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	D = base.B2i32(uint32(cu&532676608) < 12582912)
	A = a3
	goto ac
ad:
	a4 = cv
	goto ae
af:
	cw = m.G1
	a5 = 0
	if base.B2i32(cw == a5)|base.B2i32(z == a5) != 0 {
		goto az
	}
	B = D
aA:
	cz = m.G1
	if cz == 0 {
		goto aB
	}
	a7 = W
aC:
	aG = B
	X = a7
	goto ag
az:
	m.StepsLeft = b - 1
	cx = Fn4285(m, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		G = d
		H = D
		I = W
		J = 0
		goto b
	}
	B = cx
	goto aA
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	cA = base.B2i32(a6 != 1)
	if a6 != 1 {
		Z = B
		aH = cA
		goto e
	}
	m.StepsLeft = b - 1
	aF = Fn3565(m, B)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		Z = B
		aH = aF
		goto e
	}
	a7 = aF
	goto aC
ah:
	m.StepsLeft = b - 1
	cC = Fn7615(m, d)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cD = m.G1
	if cD == a8 {
		G = d
		H = aG
		I = X
		J = a8
		goto b
	}
	Y = cC
	goto ai
aj:
	if Y == 0 {
		a9 = d
		ba = Y
		bb = X
		goto at
	}
	m.G0 = A + 16
	bc = d
	goto f
ak:
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	cH = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	E = cH
	F = cG
	goto al
am:
	m.StepsLeft = b - 1
	cJ = Fn7660(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		G = d
		H = E
		I = F
		J = 2
		goto b
	}
	aa = cJ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(A))) = E
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16997357, A)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		G = aa
		H = E
		I = F
		J = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = cQ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, aI, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		G = aI
		H = ba
		I = bb
		J = 4
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	ac = base.B2i32(be <= 0)
	h = 2
	goto y
z:
	if ac != 0 {
		at = c
		au = ac
		S = h
		av = i
		aw = j
		ax = k
		goto c
	}
	K = c + 16
	goto A
B:
	bf = 0
	c7 = m.G1
	if c7 == 2 {
		goto aD
	}
	ad = c
	bh = bf
aE:
	de = m.G1
	if de != 0 {
		goto aF
	}
	aJ = 0
aG:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aH
	}
	bi = bf
aI:
	if base.B2i32(df == 0)|base.B2i32(bi == 0) != 0 {
		goto aJ
	}
	aK = ad
aK:
	dp = m.G1
	if dp == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	dB = m.G1
	if dB == bm {
		p = c
		q = K
		r = h
		s = i
		t = j
		u = k
		v = bm
		goto a
	}
	f = bl
	goto C
aM:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aJ
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	bl = 0
	goto g
aD:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bg)))
	dd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ad = dc
	bh = dd
	goto aE
aF:
	aJ = bh
	goto aG
aH:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bi = dm
	goto aI
aJ:
	m.StepsLeft = b - 1
	dn = Fn3568(m, ad)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aM
	}
	aK = dn
	goto aK
aL:
	if aK < 0 {
		aL = aJ
		goto h
	}
	bj = aK & 16777215
	dq = *(*int32)(unsafe.Add(a, _consts[6]))
	if dq <= bj {
		aL = 0
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bj<<4)+uint32(_consts[7])))
	aL = dr
h:
	bl = aL
	goto g
D:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dD&32 != 0 {
		goto aN
	}
	bn = K
aO:
	o = bn
	ae = e + 8
	af = e + 4
	goto E
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = dE
	goto aO
F:
	bo = 0
	dG = m.G1
	if dG == 2 {
		goto aP
	}
	ag = o
	aM = ae
	aN = af
	ah = f
	bp = bo
aQ:
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bq = bo
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	aO = bp
aU:
	dZ = m.G1
	br = 0
	if base.B2i32(dZ == br)|base.B2i32(bq == br) != 0 {
		goto aV
	}
	bs = ag
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
		p = c
		q = o
		r = h
		s = ae
		t = af
		u = f
		v = 2
		goto a
	}
	g = bt
	goto G
aP:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(L)))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ag = dL
	aM = dM
	aN = dN
	ah = dO
	bp = dP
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
	N = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aO
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	bt = 0
	goto i
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bq = dW
	goto aS
aT:
	m.StepsLeft = b - 1
	dY = Fn3564(m, ah)
	a = m.M
	b = m.StepsLeft
	aO = base.B2i32(2 < uint32(dY))
	goto aU
aV:
	m.StepsLeft = b - 1
	d0 = Fn4312(m, ag, aM, aN, aO, ah)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aY
	}
	bs = d0
	goto aW
aX:
	bt = bs
	goto i
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O <= 0 {
		at = c
		au = o
		S = h
		av = g
		aw = O
		ax = f
		goto c
	}
	if O == 1 {
		goto aZ
	}
a0:
	ai = g - o
	P = O
	goto I
aZ:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ee == 47 {
		at = c
		au = o
		S = h
		av = g
		aw = O
		ax = f
		goto c
	}
	goto a0
J:
	bu = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	aj = c
	aQ = bu
	ak = ai
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	aR = bu
a4:
	ev = m.G1
	bv = 0
	if base.B2i32(ev == bv)|base.B2i32(aR == bv) != 0 {
		goto a5
	}
	al = ak
a6:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aR == 1) != 0 {
		goto a7
	}
a8:
	eA = m.G1
	if eA == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		p = c
		q = ai
		r = h
		s = g
		t = P
		u = f
		v = 3
		goto a
	}
	Q = bz
	goto K
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aj = el
	aQ = em
	ak = en
	goto a2
k:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = by
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aj
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bx
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bz = 0
	goto j
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aR = eu
	goto a4
a5:
	m.StepsLeft = b - 1
	ew = Fn7622(m, aj, aQ, ak)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bx = ak
		by = 0
		goto k
	}
	al = ew
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn7608(m, al, aj)
	a = m.M
	b = m.StepsLeft
	bw = 1
	ez = m.G1
	if ez == bw {
		bx = al
		by = bw
		goto k
	}
	goto a8
a9:
	bz = al
	goto j
L:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = eM
	goto M
N:
	bA = 0
	eO = m.G1
	if eO == 2 {
		goto ba
	}
	an = g
	aT = R
	aU = f
	bB = bA
bb:
	eX = m.G1
	if eX == 2 {
		goto bc
	}
	bC = bA
bd:
	e4 = m.G1
	if e4 == 0 {
		goto be
	}
	aV = bB
bf:
	e6 = m.G1
	bD = 0
	if base.B2i32(e6 == bD)|base.B2i32(bC == bD) != 0 {
		goto bg
	}
	bE = an
bh:
	e9 = m.G1
	if e9 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fj = m.G1
	if fj == 1 {
		p = Q
		q = R
		r = h
		s = g
		t = P
		u = f
		v = 4
		goto a
	}
	ap = bF
	goto O
ba:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eT
	aT = eU
	aU = eV
	bB = eW
	goto bb
bj:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aV
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	bF = 0
	goto l
bc:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bC = e3
	goto bd
be:
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = e5
	goto bf
bg:
	m.StepsLeft = b - 1
	e7 = Fn7527(m, aV, an, aT, aU)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bj
	}
	bE = e7
	goto bh
bi:
	bF = bE
	goto l
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	goto Q
R:
	bG = 0
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	aq = ap
	bI = bG
bl:
	ft = m.G1
	if ft == 2 {
		goto bm
	}
	bJ = bG
bn:
	fA = m.G1
	if fA == 0 {
		goto bo
	}
	as = bI
bp:
	fC = m.G1
	bK = 0
	if base.B2i32(fC == bK)|base.B2i32(bJ == bK) != 0 {
		goto bq
	}
	bL = aq
br:
	fF = m.G1
	if fF == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fP = m.G1
	if fP == 1 {
		p = Q
		q = R
		r = ap
		s = g
		t = P
		u = f
		v = 5
		goto a
	}
	bO = bN
	goto S
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	fs = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aq = fr
	bI = fs
	goto bl
bt:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aq
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = as
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 8
	bN = 0
	goto m
bm:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bJ = fz
	goto bn
bo:
	fB = m.G0
	ar = fB - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = Q
	as = ar
	goto bp
bq:
	m.StepsLeft = b - 1
	fD = Fn3065(m, 2, as)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bt
	}
	bL = fD
	goto br
bs:
	m.G0 = as + 16
	bN = bL
	goto m
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return S
U:
	m.StepsLeft = b - 1
	Fn3996(m, T, 5)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		p = T
		q = ay
		r = az
		s = aA
		t = aB
		u = aC
		v = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bd, be, bf, bg, bh, e, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var J, c, R, v, w, K, S, x, y, br, bs, bt, bu, bv, bw, bx int32
	var h, by, aw, bz, ax, z, bA, bB, bC, bD, bE, L, bF, bG, bH, bI int32
	var bJ, ay, az, aA, ak, T, bK, bL, bM, bN, bO, bP, bQ, U, bR, bS int32
	var aB, bT, bU, N, V, W, bV, aC, bW, aD, bX, bY, al, bZ, X, b0 int32
	var aE, Y, b1, b2, aF, b3, O, b4, aG, aH, am, an, b5, b6, b7, aI int32
	var b8, aJ, b9, ao, ap, aq, ar, ca, cb, cc, cd, ce, cf, P, cg, ch int32
	var ci, aK, cj, as, ck, aL, aM, d, aN, cl, A, cm, at, aO, aP, aQ int32
	var j, aR, B, aS, f, C, k, cn, co, cp, cq, aT, aU, cr, Z, aa int32
	var cs, ct, aV, cu, ab, cv, aW, cw, cx, cy, cz, cA, aX, cB, cC, ac int32
	var aY, cD, cE, cF, cG, cH, cI, cJ, aZ, cK, cL, ad, ae, cM, a0, cN int32
	var cO, a1, cP, cQ, cR, cS, cT, cU, cV, a2, cW, cX, cY, a3, cZ, Q int32
	var c0, a4, au, c1, c2, c3, av, c4, c5, D, E, F, G, H, I, c6 int32
	var c7, c8, af, c9, a5, da, db, dc, dd, de, a6, df, dg, ag, a7, dh int32
	var di, dj, dk, dl, dm, dn, a8, do, dp, ah, ai, dq, a9, dr, ds, ba int32
	var dt, du, dv, dw, dx, dy, dz, bb, dA, dB, dC, bc, dD, aj, dE, dF int32
	var dG, dH, dI, l, n, o, p, q, r, s, t, u, dJ, dK, dL, dM int32
	var dN, dO, g, dP, dQ, dR int32
	_ = dG
	i = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	J = l0
	c = l1
	R = l2
	v = i
	w = i
	K = i
	S = i
	x = i
	y = i
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	h = i
k:
	by = m.G1
	if J != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
	d = J
	aN = S
o:
	cl = m.G1
	if cl != 0 {
		goto p
	}
	A = base.B2i32(c == 0)
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	aP = w
	aQ = K
	j = A
	aR = x
	B = y
s:
	aS = v
	f = aP
	C = aQ
	k = aR
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto u
	}
	Z = aS
	aa = C
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	ab = Z
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	Q = aa
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	au = ab
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	av = au
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	D = av
	E = f
	F = Q
	G = j
	H = k
	I = B
b:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	af = c
G:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
	aj = E
I:
	dE = m.G1
	if dE == 0 {
		goto J
	}
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 6) != 0 {
		goto L
	}
c:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = bi
	c = bq
	R = bj
	v = bk
	w = bn
	K = bm
	S = bl
	x = bo
	y = bp
	goto i
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = u
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 36
	m.StepsLeft = b
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	h = bx
	goto k
l:
	aw = by
	goto m
n:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(h == ax) != 0 {
		goto N
	}
	as = J
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	aM = S
Q:
	d = as
	aN = aM
	goto o
N:
	z = 0
	bA = m.G1
	if bA == 2 {
		goto R
	}
	ay = z
	az = z
	aA = z
	ak = z
	T = z
S:
	bK = m.G1
	if bK == 2 {
		goto T
	}
	U = z
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	N = ay
	V = az
	W = aA
W:
	bV = m.G1
	if V != 0 {
		goto X
	}
	aC = 1
Y:
	if aC != 0 {
		goto Z
	}
	X = N
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	Y = V
ac:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(U == 1) != 0 {
		goto ad
	}
	O = X
ae:
	b4 = m.G1
	if b4 == 0 {
		goto af
	}
	am = Y
	an = T
ag:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(U == 2) != 0 {
		goto ah
	}
	aI = ak
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
ak:
	aJ = O
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		l = J
		n = c
		o = v
		p = w
		q = K
		r = S
		s = x
		t = y
		u = 0
		goto a
	}
	as = aK
	goto O
R:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ay = bF
	az = bG
	aA = bH
	ak = bJ
	T = bI
	goto S
d:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ar
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ak
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	aK = 0
	goto e
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	U = bQ
	goto U
V:
	bS = m.G0
	aB = bS - 16
	m.G0 = aB
	bT = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	bU = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	N = bT
	V = base.B2i32(bU == 0)
	W = aB
	goto W
X:
	aC = bV
	goto Y
Z:
	bW = m.G1
	aD = 0
	if base.B2i32(bW == aD)|base.B2i32(U == aD) != 0 {
		goto an
	}
	al = N
ao:
	bZ = m.G1
	if bZ == 0 {
		aJ = al
		goto al
	}
	X = al
	goto aa
an:
	m.StepsLeft = b - 1
	bX = Fn4463(m, N, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ao = N
		ap = V
		aq = T
		ar = 0
		goto d
	}
	al = bX
	goto ao
ab:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aE
	Y = aE
	goto ac
ad:
	m.StepsLeft = b - 1
	b2 = Fn4462(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		ao = X
		ap = Y
		aq = T
		ar = aF
		goto d
	}
	O = b2
	goto ae
af:
	aG = O + 20
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = O + 12
	*(*int64)(unsafe.Add(a, uint32(aH))) = 0
	am = aG
	an = aH
	goto ag
ah:
	m.StepsLeft = b - 1
	b6 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ao = O
		ap = am
		aq = an
		ar = 2
		goto d
	}
	aI = b6
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = aI
	goto ak
am:
	m.G0 = W + 16
	aK = aJ
	goto e
P:
	aL = as + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto Q
p:
	A = aN
	goto q
r:
	if A != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	if c&3 != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 7 {
		D = v
		E = w
		F = at
		G = A
		H = x
		I = y
		goto b
	}
	aO = 0
	aP = aO
	aQ = at
	j = c + 12
	aR = aO
	B = c + 20
	goto s
u:
	if C&8192 == 0 {
		goto ap
	}
	cq = base.B2i32(uint32(int32(uint32(C)>>15)&127) <= uint32(f))
	if uint32(int32(uint32(C)>>15)&127) <= uint32(f) {
		goto c
	}
	aT = j
	aU = cq
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(aT+k)))
	Z = cr
	aa = aU
	goto v
ap:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if co <= f {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = cp
	aU = C
	goto aq
w:
	m.StepsLeft = b - 1
	ct = Fn6542(m, Z)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cu = m.G1
	if cu == aV {
		l = d
		n = c
		o = Z
		p = f
		q = aa
		r = j
		s = k
		t = B
		u = aV
		goto a
	}
	ab = ct
	goto x
y:
	aW = 0
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	ac = R
	aY = aW
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	aZ = aW
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	ae = aY
aw:
	cM = m.G1
	a0 = 0
	if base.B2i32(cM == a0)|base.B2i32(aZ == a0) != 0 {
		goto ax
	}
	a1 = ac
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		l = d
		n = c
		o = ab
		p = f
		q = aa
		r = j
		s = k
		t = B
		u = 2
		goto a
	}
	Q = a3
	goto z
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ac = cB
	aY = cC
	goto as
aA:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ac
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a3 = 0
	goto f
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aZ = cJ
	goto au
av:
	cL = m.G0
	ad = cL - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ae = ad
	goto aw
ax:
	m.StepsLeft = b - 1
	cN = Fn3065(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aA
	}
	a1 = cN
	goto ay
az:
	m.G0 = ae + 16
	a3 = a1
	goto f
A:
	a4 = Q + 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	au = a4
	goto B
C:
	m.StepsLeft = b - 1
	c2 = Fn3077(m, d, Q)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = d
		n = c
		o = au
		p = f
		q = Q
		r = j
		s = k
		t = B
		u = 3
		goto a
	}
	av = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = av
	f = f + 1
	C = c5
	k = k + 4
	goto t
F:
	m.StepsLeft = b - 1
	c7 = Fn6542(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = d
		n = c
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 4
		goto a
	}
	af = c7
	goto G
H:
	a5 = 0
	da = m.G1
	if da == 2 {
		goto aB
	}
	ag = R
	a7 = a5
aC:
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	a8 = a5
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	ai = a7
aG:
	dq = m.G1
	a9 = 0
	if base.B2i32(dq == a9)|base.B2i32(a8 == a9) != 0 {
		goto aH
	}
	ba = ag
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		l = d
		n = af
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 5
		goto a
	}
	aj = bc
	goto I
aB:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ag = df
	a7 = dg
	goto aC
aK:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ag
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ai
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
	bc = 0
	goto g
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a8 = dn
	goto aE
aF:
	dp = m.G0
	ah = dp - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	ai = ah
	goto aG
aH:
	m.StepsLeft = b - 1
	dr = Fn3065(m, 2, ai)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aK
	}
	ba = dr
	goto aI
aJ:
	m.G0 = ai + 16
	bc = ba
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	dG = Fn3077(m, d, aj)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = d
		n = af
		o = D
		p = aj
		q = F
		r = G
		s = H
		t = I
		u = 6
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return d
}
func Fn6542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aD, aE, aF, aG, aH, E, aI, aJ, aK, c, U, V, aL, aM, aN int32
	var aO, aP, aQ, aR, f, aS, aT, F, r, s, aU, n, aV, aW, t, u int32
	var aX, W, aY, aZ, d, a0, a1, a2, X, a3, o, e, a4, Y, a5, a6 int32
	var a7, a8, a9, ba, bb, g, bc, bd, be, bf, bg, bh, bi, Z, bj, aa int32
	var bk, bl, bm, ab, bn, bo, ac, ad, bp, bq, br, bs, bt, bu, ae, bv int32
	var bw, bx, by, bz, af, ag, bA, p, bB, bC, ah, bD, bE, bF, bG, bH int32
	var bI, bJ, h, bK, bL, bM, bN, bO, bP, bQ, G, bR, H, bS, bT, ai int32
	var aj, ak, I, bU, al, bV, bW, bX, am, bY, bZ, an, b0, b1, b2, b3 int32
	var b4, ao, b5, b6, b7, b8, b9, ap, ca, J, cb, cc, i, cd, aq, ce int32
	var cf, cg, ch, ci, cj, ck, v, cl, cm, cn, co, cp, cq, cr, w, cs int32
	var ar, ct, as, cu, cv, x, cw, at, au, cx, cy, K, cz, av, cA, cB int32
	var cC, L, cD, cE, cF, N, O, cG, cH, cI, cJ, cK, aw, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, ax, P, y, cU, ay, q, z, cV, az, Q int32
	var A, cW, cX, B, cY, cZ, c0, aA, R, c1, c2, C, c3, c4, c5, aB int32
	var aC, c6, c7, S, c8, c9, da, j, k, l, db, dc, dd, de, df, dg int32
	var T, dh, di, dj int32
	D = 0
	aD = m.G1
	if aD == 2 {
		goto l
	}
	c = l0
	U = D
	V = D
m:
	aL = m.G1
	if aL == 2 {
		goto n
	}
	f = D
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	r = U
	s = V
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	n = r
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	t = c
	u = n
u:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(f == W) != 0 {
		goto v
	}
	d = u
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	o = t
	e = d
b:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	p = o
z:
	bB = m.G1
	if base.B2i32(bB == 0)&base.B2i32(p == 2) != 0 {
		Q = p
		A = e
		goto f
	}
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	J = p
B:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	i = J
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	cR = m.G1
	if cR != 0 {
		goto G
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if cS != 0 {
		aA = i
		R = e
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ax = cT
I:
	P = e
	y = ax
J:
	cU = m.G1
	ay = 0
	if base.B2i32(cU == ay)&base.B2i32(y < ay) != 0 {
		aB = y
		aC = P
		goto K
	}
	q = y
	z = P
c:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	Q = q
	A = z
f:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	B = Q
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	aA = B
	R = A
H:
	c1 = m.G1
	if c1 == 0 {
		goto R
	}
	C = aA
S:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	aB = C
	aC = R
K:
	c6 = m.G1
	if c6 == 0 {
		goto W
	}
	S = aB
X:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	da = m.G1
	if da == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = aI
	U = aK
	V = aJ
	goto m
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = l
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = s
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	m.StepsLeft = b
	return 0
n:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto o
p:
	aT = m.G0
	F = aT - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	r = base.B2i32(c&1 == 0)
	s = F
	goto q
r:
	if r == 0 {
		P = r
		y = c >> 1
		goto J
	}
	n = base.B2i32(c&254 == 14)
	goto s
t:
	if n == 0 {
		goto ab
	}
ac:
	t = 0
	u = s + 12
	goto u
ab:
	if c == 0 {
		o = c
		e = n
		goto b
	}
	if c&2 != 0 {
		o = c
		e = n
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 20 {
		o = c
		e = n
		goto b
	}
	goto ac
v:
	m.StepsLeft = b - 1
	aY = Fn7957(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = t
		k = u
		l = 0
		goto a
	}
	d = aY
	goto w
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a1 == d {
		q = t
		z = d
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a2 == d {
		goto ad
	}
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	a3 = base.B2i32(d != X)
	if d != X {
		Q = a3
		A = d
		goto f
	}
	q = 2
	z = d
	goto c
ad:
	q = 1
	z = d
	goto c
y:
	Y = 0
	a5 = m.G1
	if a5 == 2 {
		goto ae
	}
	g = o
af:
	bc = m.G1
	if bc == 2 {
		goto ag
	}
	Z = Y
ah:
	bj = m.G1
	if bj != 0 {
		goto ai
	}
	aa = base.B2i32(g == 0)
aj:
	bk = m.G1
	if bk == 0 {
		goto ak
	}
al:
	bm = m.G1
	ab = 0
	if base.B2i32(bm == ab)|base.B2i32(Z == ab) != 0 {
		goto am
	}
	ac = g
an:
	ad = ac
ao:
	bp = m.G1
	if bp == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = 1
	bA = m.G1
	if bA == ag {
		j = o
		k = e
		l = ag
		goto a
	}
	p = af
	goto z
ae:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	g = bb
	goto af
aq:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + ae
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = g
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + ae
	af = 0
	goto g
ag:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	Z = bi
	goto ah
ai:
	aa = Y
	goto aj
ak:
	if aa != 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl&31 == 11 {
		ad = g
		goto ao
	}
h:
	goto al
am:
	m.StepsLeft = b - 1
	bn = Fn6096(m, g, 11, 16923455, 3441)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto aq
	}
	ac = bn
	goto an
ap:
	af = ad
	goto g
A:
	ah = 0
	bD = m.G1
	if bD == 2 {
		goto ar
	}
	h = p
as:
	bK = m.G1
	if bK == 2 {
		goto at
	}
	G = ah
au:
	bR = m.G1
	if bR != 0 {
		goto av
	}
	H = base.B2i32(h == 0)
aw:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto ax
	}
	if H != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai&2048 != 0 {
		goto d
	}
	aj = base.B2i32(ai&16415 != 16389)
ay:
	if aj != 0 {
		goto az
	}
	ak = 1
aA:
	I = 0
	bU = m.G1
	if base.B2i32(bU == I)|base.B2i32(G == I) != 0 {
		goto aB
	}
	al = I
aC:
	if al != 0 {
		goto aD
	}
aE:
	bW = m.G1
	if bW == 0 {
		goto aF
	}
d:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 1) != 0 {
		goto aG
	}
aH:
	bZ = m.G1
	if bZ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ca = m.G1
	if ca == 1 {
		j = p
		k = e
		l = 2
		goto a
	}
	J = ap
	goto B
ar:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = bJ
	goto as
j:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = an
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + ao
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = h
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + ao
	ap = 0
	goto i
at:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	G = bQ
	goto au
av:
	H = ah
	goto aw
ax:
	aj = H
	goto ay
az:
	ak = bS
	goto aA
aB:
	al = ak
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn7564(m, h)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		an = 0
		goto j
	}
	goto aE
aF:
	ap = h
	goto i
aG:
	m.StepsLeft = b - 1
	Fn4103(m, h)
	a = m.M
	b = m.StepsLeft
	am = 1
	bY = m.G1
	if bY == am {
		an = am
		goto j
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cc = *(*int32)(unsafe.Add(a, uint32(J+12)))
	i = cc
	goto D
E:
	aq = 0
	ce = m.G1
	if ce == 2 {
		goto aJ
	}
	v = i
aK:
	cl = m.G1
	if cl == 2 {
		goto aL
	}
	w = aq
aM:
	cs = m.G1
	if cs != 0 {
		goto aN
	}
	ar = base.B2i32(v == 0)
aO:
	ct = m.G1
	if ct == 0 {
		goto aP
	}
	x = v
aQ:
	cw = m.G1
	at = 0
	if base.B2i32(cw == at)|base.B2i32(w == at) != 0 {
		goto aR
	}
aS:
	cy = m.G1
	if cy == 0 {
		goto aT
	}
	K = x
aU:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(w == 1) != 0 {
		goto aV
	}
aW:
	cB = m.G1
	if cB == 0 {
		goto aX
	}
	L = K
aY:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(w == 2) != 0 {
		goto aZ
	}
a0:
	cF = m.G1
	if cF == 0 {
		goto a1
	}
k:
	cQ = m.G1
	if cQ == 1 {
		j = i
		k = e
		l = 3
		goto a
	}
	goto F
aJ:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	v = ck
	goto aK
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = O
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aw
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = N
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aw
	goto k
aL:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = cr
	goto aM
aN:
	ar = aq
	goto aO
aP:
	if ar != 0 {
		cv = *(*int32)(unsafe.Add(a, _consts[60]))
		x = cv
		goto aQ
	}
	as = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cu = base.B2i32(as < 0)
	if as < 0 {
		K = cu
		goto aU
	}
	goto k
aR:
	au = 0
	m.StepsLeft = b - 1
	Fn3993(m, x, 16848498, au)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		N = x
		O = au
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	av = 1
	cA = m.G1
	if cA == av {
		N = K
		O = av
		goto e
	}
	goto aW
aX:
	cC = *(*int32)(unsafe.Add(a, _consts[60]))
	L = cC
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3993(m, L, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		N = L
		O = 2
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ax = i
	goto I
L:
	m.G0 = s + 16
	az = 1
	m.StepsLeft = b
	return q<<(uint(az)%32) | az
M:
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	B = cX
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16797260, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = B
		k = A
		l = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	C = c2
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16840469, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = C
		k = R
		l = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c7 = *(*int32)(unsafe.Add(a, _consts[4]))
	S = c7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16820592, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = S
		k = aC
		l = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bC, bD, bE, bF, bG, v, bH, bI, bJ, bK, bL, c, aC, q, r int32
	var aa, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, I, bV, aD, aE, aF int32
	var bW, bX, bY, bZ, b0, aG, b1, b2, w, f, b3, b4, b5, b6, b7, b8 int32
	var b9, ab, ca, cb, cc, aH, aI, cd, aJ, ce, cf, ac, cg, J, ch, aK int32
	var aL, aM, aN, ad, ci, cj, aO, ck, aP, cl, aQ, aR, aS, cm, cn, co int32
	var cp, cq, cr, aT, cs, ct, cu, ae, cv, d, cw, s, cx, cy, aU, aV int32
	var af, x, y, cz, K, ag, ah, cA, aW, cB, cC, aX, cD, aY, cE, ai int32
	var cF, g, L, cG, aZ, cH, z, A, N, cI, a0, a1, cJ, aj, cK, cL int32
	var cM, cN, cO, ak, cP, cQ, cR, B, a2, a3, cS, cT, cU, cV, cW, cX int32
	var cY, a4, cZ, a5, c0, O, P, c1, a6, al, c2, c3, h, c4, am, a7 int32
	var c5, a8, a9, c6, c7, c8, c9, da, db, an, dc, dd, de, ba, df, bb int32
	var ao, t, dg, dh, di, dj, dk, dl, ap, dm, dn, do, Q, aq, R, dp int32
	var dq, dr, ds, dt, du, dv, ar, dw, bc, dx, dy, dz, bd, dA, dB, be int32
	var dC, dD, dE, dF, dG, dH, as, dI, dJ, dK, bf, dL, bg, dM, bh, dN int32
	var C, D, E, dO, dP, at, dQ, dR, dS, dT, dU, au, dV, dW, dX, F int32
	var bi, bj, dY, dZ, d0, d1, d2, d3, d4, bk, d5, bl, d6, S, T, d7 int32
	var bm, av, d8, d9, i, ea, aw, bn, eb, bo, bp, ec, ed, ee, ef, eg int32
	var eh, ax, ei, ej, ek, bq, el, br, bs, U, em, en, eo, ep, eq, er int32
	var ay, es, et, eu, V, az, W, ev, ew, ex, ey, ez, eA, eB, aA, eC int32
	var bt, eD, eE, eF, bu, eG, eH, bv, eI, eJ, eK, eL, eM, eN, aB, eO int32
	var eP, eQ, bw, eR, bx, by, bz, bA, bB, eS, G, X, Y, Z, eT, eU int32
	var eV, j, k, l, n, o, p, eW, eX, eY, eZ, e0, e1, H, e2, e3 int32
	var e4 int32
	_, _ = dz, eF
	u = 0
	bC = m.G1
	if bC == 2 {
		goto k
	}
	c = l0
	aC = u
	q = u
	r = u
	aa = u
l:
	bM = m.G1
	if bM == 2 {
		goto m
	}
	e = u
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	I = aC
p:
	bV = m.G1
	aD = 0
	if base.B2i32(bV == aD)|base.B2i32(e == aD) != 0 {
		goto q
	}
	d = aa
r:
	cw = m.G1
	if cw != 0 {
		goto s
	}
	s = base.B2i32(c == 0)
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	af = s
	x = q
	y = r
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	ah = af
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	aX = ah
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	g = c
	L = aX
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	z = L
	A = x
	N = y
F:
	cI = m.G1
	if cI|N == 0 {
		goto G
	}
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	bb = A
I:
	ao = N
	t = bb
J:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	bg = z
L:
	dM = m.G1
	if dM == 0 {
		goto M
	}
	C = g
	D = bg
	E = ao
N:
	dO = m.G1
	if dO|E != 0 {
		goto O
	}
	bs = 1
	U = C<<(uint(bs)%32) | bs
P:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	bx = U
R:
	by = bx
	bz = D
	bA = t
	bB = E
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	G = by
	X = bz
	Y = bA
	Z = bB
b:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	eV = m.G1
	if eV == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bH
	aC = bL
	q = bI
	r = bJ
	aa = bK
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = p
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 20
	m.StepsLeft = b
	return 0
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto n
o:
	bU = *(*int32)(unsafe.Add(a, _consts[83]))
	I = bU
	goto p
q:
	aE = 2
	aF = 0
	bW = m.G1
	if bW == aE {
		goto X
	}
	w = I
	f = aE
Y:
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	ab = aF
aa:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto ab
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	aH = base.B2i32(uint32(f) <= uint32(cc))
ac:
	if aH != 0 {
		goto ad
	}
	aI = 1
ae:
	if aI != 0 {
		goto af
	}
	J = w
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	ad = f
ai:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto aj
	}
	aP = J
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		j = c
		k = I
		l = q
		n = r
		o = aa
		p = 0
		goto a
	}
	d = ae
	goto r
X:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	w = b1
	f = b2
	goto Y
d:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aS
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto aa
ab:
	aH = aF
	goto ac
ad:
	aI = ca
	goto ae
af:
	cd = m.G1
	aJ = 0
	if base.B2i32(cd == aJ)|base.B2i32(ab == aJ) != 0 {
		goto am
	}
	ac = w
an:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
	J = ac
	goto ag
am:
	m.StepsLeft = b - 1
	ce = Fn4465(m, w, f)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aQ = w
		aR = f
		aS = 0
		goto d
	}
	ac = ce
	goto an
ao:
	ae = ac
	goto c
ah:
	aK = 4
	aL = f << 2
	if uint32(aL) <= uint32(aK) {
		goto ap
	}
	aM = aL
aq:
	if 126 <= uint32(f) {
		goto ar
	}
	aN = aM + 12
as:
	ad = aN
	goto ai
ap:
	aM = aK
	goto aq
ar:
	aN = 16
	goto as
aj:
	m.StepsLeft = b - 1
	cj = Fn4466(m, J, 0, ad)
	a = m.M
	b = m.StepsLeft
	aO = 1
	ck = m.G1
	if ck == aO {
		aQ = J
		aR = ad
		aS = aO
		goto d
	}
	aP = cj
	goto ak
al:
	ae = aP
	goto c
s:
	s = I
	goto t
u:
	if s != 0 {
		G = c
		X = s
		Y = q
		Z = r
		goto b
	}
	if c&3 != 0 {
		G = c
		X = s
		Y = q
		Z = r
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&31 != 12 {
		G = c
		X = s
		Y = q
		Z = r
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = aU & -2
	af = aV
	x = aU
	y = aV
	goto v
w:
	K = af
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 18074828 {
		aX = K
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ag != 0 {
		K = ag
		goto at
	}
	ah = ag
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, y, 18074828)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cB = m.G1
	if cB == aW {
		j = c
		k = ah
		l = x
		n = y
		o = d
		p = aW
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aY = c + 20
	if x&1 == 0 {
		goto au
	}
	ai = aY
av:
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = ai
	L = base.B2i32(cF == 0)
	goto D
au:
	cE = *(*int32)(unsafe.Add(a, uint32(aY)))
	ai = cE
	goto av
E:
	if L != 0 {
		by = g
		bz = L
		bA = x
		bB = y
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cH = *(*int32)(unsafe.Add(a, _consts[85]))
	z = cH
	A = aZ
	N = base.B2i32(aZ+1073741824 < 0)
	goto F
G:
	a0 = 1
	a1 = A << (uint(a0) % 32)
	ao = a1
	t = a1 | a0
	goto J
H:
	aj = 0
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	B = A
	a2 = aj
	a3 = aj
ax:
	cS = m.G1
	if cS == 2 {
		goto ay
	}
	a4 = aj
az:
	cZ = m.G1
	if cZ == 0 {
		goto aA
	}
	O = a2
	P = a3
aB:
	c1 = m.G1
	a6 = 0
	if base.B2i32(c1 == a6)|base.B2i32(a4 == a6) != 0 {
		goto aC
	}
	h = O
aD:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = m.G1
	if df == 1 {
		j = g
		k = z
		l = A
		n = N
		o = d
		p = 2
		goto a
	}
	bb = ba
	goto I
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	B = cP
	a2 = cQ
	a3 = cR
	goto ax
aF:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = P
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	ba = 0
	goto e
ay:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a4 = cY
	goto az
aA:
	a5 = B >> 31
	c0 = *(*int32)(unsafe.Add(a, _consts[86]))
	O = c0
	P = a5 ^ B - a5
	goto aB
aC:
	al = 1
	m.StepsLeft = b - 1
	c2 = Fn3252(m, O, al, al)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == al {
		goto aF
	}
	h = c2
	goto aD
aE:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am&16384 != 0 {
		goto aG
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = P
	a8 = am
	a9 = 1
aH:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a9
	if B < 0 {
		goto aI
	}
aJ:
	ba = h
	goto e
aG:
	a7 = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	a8 = a7
	a9 = P
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 & -8193
	goto aJ
K:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	Q = d
	aq = z
	R = t
aL:
	dp = m.G1
	if dp == 2 {
		goto aM
	}
	ar = 0
aN:
	dw = m.G1
	bc = 0
	if base.B2i32(dw == bc)|base.B2i32(ar == bc) != 0 {
		goto aO
	}
aP:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(ar == 1) != 0 {
		goto aQ
	}
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		j = g
		k = z
		l = t
		n = ao
		o = d
		p = 3
		goto a
	}
	bg = bf
	goto L
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Q = dm
	aq = dn
	R = do
	goto aL
g:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = be
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = R
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bf = 0
	goto f
aM:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ar = dv
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn8498(m, Q)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		be = 0
		goto g
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	dz = Fn8501(m, Q, aq, R)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dA = m.G1
	if dA == bd {
		be = bd
		goto g
	}
	goto aR
aS:
	bf = R
	goto f
M:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	dN = *(*int32)(unsafe.Add(a, _consts[87]))
	C = bh
	D = dN
	E = base.B2i32(bh+1073741824 < 0)
	goto N
O:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 4) != 0 {
		goto aT
	}
	br = C
aU:
	U = br
	goto P
aT:
	at = 0
	dQ = m.G1
	if dQ == 2 {
		goto aV
	}
	F = C
	bi = at
	bj = at
aW:
	dY = m.G1
	if dY == 2 {
		goto aX
	}
	bk = at
aY:
	d5 = m.G1
	if d5 == 0 {
		goto aZ
	}
	S = bi
	T = bj
a0:
	d7 = m.G1
	bm = 0
	if base.B2i32(d7 == bm)|base.B2i32(bk == bm) != 0 {
		goto a1
	}
	i = S
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	el = m.G1
	if el == 1 {
		j = C
		k = D
		l = t
		n = E
		o = d
		p = 4
		goto a
	}
	br = bq
	goto aU
aV:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	dW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	F = dV
	bi = dW
	bj = dX
	goto aW
a4:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = T
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	bq = 0
	goto h
aX:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bk = d4
	goto aY
aZ:
	bl = F >> 31
	d6 = *(*int32)(unsafe.Add(a, _consts[86]))
	S = d6
	T = bl ^ F - bl
	goto a0
a1:
	av = 1
	m.StepsLeft = b - 1
	d8 = Fn3252(m, S, av, av)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == av {
		goto a4
	}
	i = d8
	goto a2
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw&16384 != 0 {
		goto a5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = T
	bo = aw
	bp = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bp
	if F < 0 {
		goto a7
	}
a8:
	bq = i
	goto h
a5:
	bn = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	bo = bn
	bp = T
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(i))) = bo & -8193
	goto a8
Q:
	en = m.G1
	if en == 2 {
		goto a9
	}
	V = d
	az = D
	W = U
ba:
	ev = m.G1
	if ev == 2 {
		goto bb
	}
	aA = 0
bc:
	eC = m.G1
	bt = 0
	if base.B2i32(eC == bt)|base.B2i32(aA == bt) != 0 {
		goto bd
	}
be:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aA == 1) != 0 {
		goto bf
	}
bg:
	eH = m.G1
	if eH == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		j = U
		k = D
		l = t
		n = E
		o = d
		p = 5
		goto a
	}
	bx = bw
	goto R
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	et = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	V = es
	az = et
	W = eu
	goto ba
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bv
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = W
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	bw = 0
	goto i
bb:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aA = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8498(m, V)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bv = 0
		goto j
	}
	goto be
bf:
	m.StepsLeft = b - 1
	eF = Fn8501(m, V, az, W)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eG = m.G1
	if eG == bu {
		bv = bu
		goto j
	}
	goto bg
bh:
	bw = W
	goto i
T:
	m.StepsLeft = b
	return d
U:
	m.StepsLeft = b - 1
	Fn4020(m, G, 16799999)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		j = G
		k = X
		l = Y
		n = Z
		o = d
		p = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, a6, g, z int32
	var c, C, al, am, an, a7, a8, a9, ba, bb, bc, bd, j, be, bf, ao int32
	var bg, o, S, A, bh, D, bi, ap, bj, bk, T, bl, aq, k, bm, ar int32
	var as, bn, at, bo, p, U, au, E, av, aw, F, V, W, bp, X, bq int32
	var br, bs, bt, bu, G, bv, bw, bx, by, l, H, ax, ay, bz, bA, bB int32
	var bC, bD, bE, bF, B, bG, bH, az, bI, I, h, bJ, aA, bK, aB, bL int32
	var bM, aC, bN, bO, aD, J, bP, bQ, aE, bR, K, bS, bT, bU, bV, q int32
	var bW, bX, bY, bZ, L, N, b0, b1, b2, b3, b4, b5, O, b6, b7, b8 int32
	var aF, aG, b9, aH, d, f, e, ca, cb, cc, r, cd, Y, Z, aa, P int32
	var ce, cf, cg, aI, ab, ac, ch, aJ, ad, ae, Q, af, ci, cj, ck, R int32
	var cl, cm, cn, aK, aL, aM, aN, aO, co, cp, ag, cq, aP, cr, cs, ct int32
	var cu, cv, aQ, cw, cx, ah, aR, cy, cz, cA, cB, cC, cD, cE, aS, cF int32
	var cG, ai, cH, aj, ak, cI, aT, cJ, cK, cL, cM, cN, cO, cP, cQ, aU int32
	var cR, cS, cT, cU, cV, s, t, u, v, w, x, cW, cX, cY, cZ, c0 int32
	var c1, n, c2, c3, c4 int32
	y = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	g = l0
	z = l1
	c = l2
	C = y
	al = y
	am = y
	an = y
h:
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	j = y
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	o = al
	S = am
	A = an
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	D = S
n:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(j == ap) != 0 {
		goto o
	}
	T = C
p:
	bl = m.G1
	if bl == 0 {
		d = T
		f = o
		e = D
		goto a
	}
	aq = T
	k = D
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	F = aq
	V = o
	W = k
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	aH = F
u:
	d = aH
	f = V
	e = W
a:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	r = c
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	aa = g
	P = e
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	aI = aa
A:
	ab = aI
	ac = P
e:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	aJ = ab
	ad = r
	ae = d
	Q = f
	af = ac
C:
	ci = m.G1
	if ci == 0 {
		goto D
	}
	R = aJ
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	aK = R
	aL = ad
	aM = ae
	aN = Q
	aO = af
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	ag = aK
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 5) != 0 {
		goto L
	}
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 28
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = a0
	z = a6
	c = a1
	C = a2
	al = a3
	am = a4
	an = a5
	goto h
b:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 28
	m.StepsLeft = b
	return 0
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	j = bd
	goto j
k:
	bf = m.G0
	ao = bf - 16
	m.G0 = ao
	bg = *(*int32)(unsafe.Add(a, _consts[88]))
	o = base.B2i32(bg != c)
	S = 0
	A = ao
	goto l
m:
	if o != 0 {
		aq = C
		k = S
		goto q
	}
	D = 18076100
	goto n
o:
	m.StepsLeft = b - 1
	bj = Fn6773(m)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = g
		t = c
		u = C
		v = o
		w = D
		x = 0
		goto b
	}
	T = bj
	goto p
r:
	if c == 0 {
		goto O
	}
	ar = 0
	as = base.B2i32(c&3 == ar)
	if as == ar {
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	at = base.B2i32(bn&31 == 12)
	if at == 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+16)))
	p = bo & -2
	U = p
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 18076036 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if au != 0 {
		U = au
		goto R
	}
	d = 0
	f = p
	e = k
	goto a
O:
	d = 0
	f = o
	e = k
	goto a
P:
	d = 0
	f = as
	e = k
	goto a
Q:
	d = 0
	f = at
	e = k
	goto a
S:
	E = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if E == 0 {
		aJ = g
		ad = c
		ae = E
		Q = p
		af = k
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(p+56)))
	aw = base.B2i32(p != 18076136)
	if p != 18076136 {
		d = E
		f = aw
		e = av
		goto a
	}
	F = E
	V = aw
	W = av
	goto s
t:
	X = 0
	bq = m.G1
	if bq == 2 {
		goto T
	}
	l = F
	H = c
	ax = X
	ay = X
U:
	bz = m.G1
	if bz == 2 {
		goto V
	}
	B = X
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	I = ax
	h = ay
Y:
	bJ = m.G1
	if I != 0 {
		goto Z
	}
	aA = 1
aa:
	if aA == 0 {
		goto c
	}
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(B == aB) != 0 {
		goto ab
	}
	aC = I
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	J = aC
ae:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(B == 1) != 0 {
		goto af
	}
	K = J
ag:
	bS = m.G1
	if bS == 0 {
		goto ah
	}
ai:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(B == 2) != 0 {
		goto aj
	}
	q = K
ak:
	bW = m.G1
	if bW == 0 {
		goto al
	}
am:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(B == 3) != 0 {
		goto an
	}
c:
	bZ = m.G1
	if bZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	b9 = m.G1
	if b9 == aG {
		s = g
		t = c
		u = F
		v = V
		w = W
		x = aG
		goto b
	}
	aH = aF
	goto u
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	by = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = bv
	H = by
	ax = bw
	ay = bx
	goto U
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = N
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = h
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aF = 0
	goto f
V:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	B = bF
	goto W
X:
	bH = m.G0
	az = bH - 32
	m.G0 = az
	bI = *(*int32)(unsafe.Add(a, uint32(l+2500)))
	I = bI
	h = az
	goto Y
Z:
	aA = bJ
	goto aa
ab:
	m.StepsLeft = b - 1
	bL = Fn6775(m, h, 16, l)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		L = I
		N = 0
		goto d
	}
	aC = bL
	goto ac
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(bO) <= 1 {
		goto ap
	}
	aD = 4
aq:
	J = aD
	goto ae
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	aD = 5
	goto aq
af:
	m.StepsLeft = b - 1
	bQ = Fn3274(m, h, J, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bR = m.G1
	if bR == aE {
		L = J
		N = aE
		goto d
	}
	K = bQ
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn9829(m, h, 16)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	bU = Fn6776(m, 18076100, l, K)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		L = K
		N = 2
		goto d
	}
	q = bU
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	if H == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn4467(m, H, q)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		L = q
		N = 3
		goto d
	}
	goto c
ao:
	m.G0 = h + 32
	aF = l
	goto f
v:
	m.StepsLeft = b - 1
	cb = Fn6806(m, g, z, c, e, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		s = g
		t = c
		u = d
		v = f
		w = e
		x = 2
		goto b
	}
	r = cb
	goto w
x:
	switch r {
	case 0:
	default:
		ab = g
		ac = e
		goto e
	case 2:
		aK = g
		aL = r
		aM = d
		aN = f
		aO = e
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = Y & 1
	if Z != 0 {
		ab = Z
		ac = Y
		goto e
	}
	aa = Z
	P = Y
	goto y
z:
	m.StepsLeft = b - 1
	cf = Fn5901(m, P)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		s = aa
		t = r
		u = d
		v = f
		w = P
		x = 3
		goto b
	}
	aI = cf
	goto A
B:
	m.G0 = A + 16
	m.StepsLeft = b
	return r
D:
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	R = ck
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16816607, A)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		s = R
		t = ad
		u = ae
		v = Q
		w = af
		x = 4
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = cp
	goto K
L:
	aP = 0
	cr = m.G1
	if cr == 2 {
		goto ar
	}
	ah = ag
	aR = aP
as:
	cy = m.G1
	if cy == 2 {
		goto at
	}
	aS = aP
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	aj = ah
	ak = aR
aw:
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(aS == aT) != 0 {
		goto ax
	}
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
aA:
	cU = m.G1
	if cU == 1 {
		s = ag
		t = aL
		u = aM
		v = aN
		w = aO
		x = 5
		goto b
	}
	goto M
ar:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ah = cw
	aR = cx
	goto as
aB:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ak
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto aA
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto au
av:
	cG = m.G0
	ai = cG - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = cH
	ak = ai
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16997534, ak)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, d, c, ad, f int32
	var e, aS, aT, aU, aV, aW, aX, aY, g, aZ, h, a0, a1, a2, a3, F int32
	var G, p, a4, ae, a5, af, a6, a7, a8, ag, H, a9, ba, I, bb, bc int32
	var bd, be, bf, bg, ah, bh, bi, J, S, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ai, br, bs, aj, bt, bu, bv, bw, bx, by, bz, ak, bA, bB, bC int32
	var al, am, bD, q, bE, bF, K, bG, bH, bI, bJ, bK, bL, an, bM, bN int32
	var L, T, bO, bP, bQ, bR, bS, bT, bU, bV, ao, bW, bX, ap, bY, bZ int32
	var b0, b1, b2, b3, b4, aq, b5, b6, b7, ar, b8, x, b9, ca, N, cb int32
	var cc, cd, ce, cf, cg, as, ch, ci, O, U, cj, ck, cl, cm, cn, co int32
	var cp, cq, at, cr, cs, au, ct, cu, cv, cw, cx, cy, cz, av, cA, cB int32
	var cC, aw, cD, y, cE, P, cF, ax, Q, cG, cH, ay, cI, r, s, t int32
	var u, cJ, cK, R, cL, cM, cN, v, z, A, B, C, cO, cP, cQ, V int32
	var az, aA, aB, aC, cR, aD, cS, cT, cU, cV, cW, W, cX, cY, cZ, X int32
	var Y, Z, c0, c1, c2, c3, c4, c5, c6, aa, c7, aE, c8, c9, ab, da int32
	var aF, db, dc, aG, aH, dd, de, df, dg, dh, di, ac, dj, dk, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, D, du, dv int32
	var dw int32
	E = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	d = l0
	c = l1
	ad = E
	f = E
	e = E
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	g = E
k:
	aZ = m.G1
	if aZ != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	G = h
	p = f
o:
	a4 = m.G1
	if p != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
	H = G
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	I = H
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	q = I
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	K = p
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	x = K
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	N = e
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	y = c
E:
	cE = m.G1
	if cE != 0 {
		goto F
	}
	P = base.B2i32(y == 2)
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	Q = y
I:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	ay = Q
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	r = ay
	s = q
	t = x
	u = P
b:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
	R = d
O:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	v = R
	z = r
	A = s
	B = t
	C = u
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	cQ = m.G1
	if cQ == 0 {
		goto U
	}
	V = v
	az = z
	aA = A
	aB = B
	aC = C
V:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aN
	c = aR
	ad = aO
	f = aP
	e = aQ
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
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
	g = aY
	goto k
l:
	h = ad
	goto m
n:
	if h != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if c&3 != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 1 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[83]))
	if a2 != a3 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if d == 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	if d&3 != 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&2048 != 0 {
		v = d
		z = c
		A = F
		B = f
		C = e
		goto c
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto o
p:
	ae = a4
	goto q
r:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(g == af) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 != 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a8
ac:
	H = ag
	goto s
Z:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = d
		j = c
		k = G
		l = p
		n = e
		o = 0
		goto a
	}
	goto aa
ab:
	ag = G
	goto ac
t:
	if H&1073741824 != 0 {
		V = d
		az = c
		aA = H
		aB = p
		aC = e
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, _consts[89]))
	I = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto ad
	}
	J = c
	S = I
ae:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto af
	}
	ai = 0
ag:
	if base.B2i32(bj == 0)|base.B2i32(ai == 0) != 0 {
		goto ah
	}
	aj = J
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bD = m.G1
	if bD == am {
		i = d
		j = c
		k = I
		l = p
		n = e
		o = am
		goto a
	}
	q = al
	goto w
ad:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = bh
	S = bi
	goto ae
ak:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	al = 0
	goto d
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	br = Fn8485(m, J, S, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ak
	}
	aj = br
	goto ai
aj:
	al = aj
	goto d
x:
	bF = *(*int32)(unsafe.Add(a, _consts[90]))
	K = bF
	goto y
z:
	bH = m.G1
	if bH == 2 {
		goto al
	}
	L = c
	T = K
am:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto an
	}
	ao = 0
ao:
	if base.B2i32(bO == 0)|base.B2i32(ao == 0) != 0 {
		goto ap
	}
	ap = L
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		i = d
		j = c
		k = q
		l = K
		n = e
		o = 2
		goto a
	}
	x = ar
	goto A
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	bN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	L = bM
	T = bN
	goto am
as:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ar = 0
	goto e
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ao = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bW = Fn8485(m, L, T, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto as
	}
	ap = bW
	goto aq
ar:
	ar = ap
	goto e
B:
	ca = *(*int32)(unsafe.Add(a, _consts[91]))
	N = ca
	goto C
D:
	cc = m.G1
	if cc == 2 {
		goto at
	}
	O = c
	U = N
au:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto av
	}
	at = 0
aw:
	if base.B2i32(cj == 0)|base.B2i32(at == 0) != 0 {
		goto ax
	}
	au = O
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		i = d
		j = c
		k = q
		l = x
		n = N
		o = 3
		goto a
	}
	y = aw
	goto E
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)+4))
	O = ch
	U = ci
	goto au
aA:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aw = 0
	goto f
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	at = cq
	goto aw
ax:
	m.StepsLeft = b - 1
	cr = Fn8485(m, O, U, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aA
	}
	au = cr
	goto ay
az:
	aw = au
	goto f
F:
	P = N
	goto G
H:
	if P != 0 {
		ay = y
		goto L
	}
	if y&-3 != 0 {
		goto aB
	}
	ax = 0
aC:
	Q = ax
	goto I
aB:
	ax = 6
	goto aC
J:
	m.StepsLeft = b - 1
	Fn6816(m, d, q, x, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = d
		j = Q
		k = q
		l = x
		n = P
		o = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = b
	return d
N:
	cK = *(*int32)(unsafe.Add(a, _consts[17]))
	R = cK
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16798117, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = R
		j = r
		k = s
		l = t
		n = u
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4103(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = v
		j = z
		k = A
		l = B
		n = C
		o = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aD = 0
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	X = V
	Y = aD
	Z = 839950
aE:
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	aa = aD
aG:
	c7 = m.G1
	aE = 0
	if base.B2i32(c7 == aE)|base.B2i32(aa == aE) != 0 {
		goto aH
	}
	ab = Y
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aa == 1) != 0 {
		goto aJ
	}
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 1 {
		i = V
		j = az
		k = aA
		l = aB
		n = aC
		o = 7
		goto a
	}
	goto X
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = cX
	Y = cZ
	Z = cY
	goto aE
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	goto aM
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aa = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c8 = Fn7538(m, 16890247)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aG = Y
		aH = 0
		goto g
	}
	ab = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4121(m, ab, X, Z)
	a = m.M
	b = m.StepsLeft
	aF = 1
	db = m.G1
	if db == aF {
		aG = ab
		aH = aF
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a7, a8, a9, ba, bb, k, bc, bd, be, bf, bg, i, l, j, ag int32
	var I, bh, bi, bj, bk, bl, bm, bn, d, bo, bp, n, ah, bq, ai, br int32
	var bs, bt, bu, bv, aj, bw, bx, t, J, by, bz, bA, bB, bC, bD, bE int32
	var bF, ak, al, bG, bH, am, bI, bJ, bK, bL, bM, bN, bO, an, bP, bQ int32
	var bR, ao, bS, K, bT, ap, bU, bV, aq, L, ar, bW, bX, o, bY, as int32
	var bZ, at, b0, b1, b2, b3, b4, au, b5, b6, u, N, b7, b8, b9, ca int32
	var cb, cc, cd, ce, av, aw, cf, cg, ax, ch, ci, cj, ck, cl, cm, cn int32
	var ay, co, cp, cq, az, aA, cr, O, cs, aB, ct, cu, cv, P, aC, Q int32
	var c, aD, cw, aE, aF, R, cx, v, cy, cz, cA, cB, cC, w, cD, cE int32
	var cF, aG, aH, aI, cG, cH, cI, cJ, cK, cL, cM, S, cN, cO, T, aJ int32
	var cP, x, y, U, cQ, aK, cR, cS, e, cT, V, cU, cV, cW, aL, cX int32
	var cY, aM, aN, aO, cZ, c0, c1, c2, c3, c4, z, c5, c6, c7, aP, c8 int32
	var W, c9, aQ, da, A, db, aR, dc, dd, p, de, aS, df, dg, dh, X int32
	var di, B, dj, Y, dk, dl, dm, dn, do, C, dp, dq, dr, ds, D, Z int32
	var aa, ab, dt, du, dv, dw, dx, dy, dz, dA, aT, aU, dB, dC, aV, dD int32
	var dE, dF, dG, dH, dI, dJ, E, dK, dL, dM, aW, dN, q, dO, ac, aX int32
	var r, dP, dQ, dR, F, dS, ad, dT, aY, dU, dV, dW, dX, dY, aZ, dZ int32
	var d0, G, ae, d1, d2, d3, d4, d5, d6, d7, d8, a0, a1, d9, ea, a2 int32
	var eb, ec, ed, ee, ef, eg, eh, a3, ei, ej, ek, a4, el, a5, a6, em int32
	var f, g, h, en, eo, ep, eq, er, es, s, et, eu, ev int32
	var ew, af float64
	H = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	i = l0
	l = l1
	j = l2
	ag = H
	I = H
l:
	bh = m.G1
	if bh == 2 {
		goto m
	}
	d = H
n:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto o
	}
	n = base.B2i32(i == 0)
p:
	if n != 0 {
		goto q
	}
	ah = 1
r:
	if ah != 0 {
		goto s
	}
	ap = i
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = ap
v:
	bY = m.G1
	if o != 0 {
		goto w
	}
	as = 1
x:
	if as != 0 {
		goto y
	}
	aB = o
z:
	ct = m.G1
	if ct != 0 {
		goto A
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cu&4064 != 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j+20)))
	P = cv
C:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	c = aC
	aD = base.B2i32(aC == 2)
D:
	cw = m.G1
	if aD|cw == 0 {
		goto E
	}
	R = Q
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	W = R
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	aQ = W
J:
	da = m.G1
	if da != 0 {
		goto K
	}
	A = c & 1
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	p = A
N:
	de = m.G1
	if p != 0 {
		goto O
	}
	aS = 1
P:
	if aS != 0 {
		goto Q
	}
	B = p
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	q = B
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	aX = q
V:
	r = aX
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	F = r
X:
	dS = m.G1
	if base.B2i32(dS == 0)&base.B2i32(F != 2) != 0 {
		a6 = F
		goto Y
	}
	ad = F
Z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	a5 = ad
ab:
	a6 = a5
Y:
	em = m.G1
	if em == 0 {
		goto ac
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
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = bc
	l = bg
	j = bd
	ag = be
	I = bf
	goto l
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = h
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = I
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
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
	d = bn
	goto n
o:
	n = ag
	goto p
q:
	ah = bo
	goto r
s:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(d == ai) != 0 {
		goto ad
	}
	K = i
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	ap = K
	goto t
ad:
	br = m.G1
	if br == 2 {
		goto ag
	}
	t = i
	J = l
ah:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto ai
	}
	ak = 0
aj:
	if base.B2i32(by == 0)|base.B2i32(ak == 0) != 0 {
		goto ak
	}
	am = t
al:
	bI = m.G1
	if bI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		f = i
		g = n
		h = 0
		goto a
	}
	K = ao
	goto ae
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	t = bw
	J = bx
	goto ah
an:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = al
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ao = 0
	goto d
ai:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ak = bF
	goto aj
ak:
	al = 0
	m.StepsLeft = b - 1
	bG = Fn8697(m, t, J, al)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto an
	}
	am = bG
	goto al
am:
	ao = am
	goto d
af:
	m.StepsLeft = b
	return K
u:
	bV = m.G0
	aq = 16
	L = bV - aq
	m.G0 = L
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ar
	bW = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bX = Fn8588(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aq
	o = base.B2i32(base.B2i32(bX != 0) == 0)
	goto v
w:
	as = bY
	goto x
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 1) != 0 {
		goto ao
	}
	O = o
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	aB = O
	goto z
ao:
	at = 0
	b0 = m.G1
	if b0 == 2 {
		goto ar
	}
	u = at
	N = l
as:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto at
	}
	av = at
au:
	if base.B2i32(b7 == 0)|base.B2i32(av == 0) != 0 {
		goto av
	}
	ax = u
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	cr = m.G1
	if cr == aA {
		f = o
		g = n
		h = aA
		goto a
	}
	O = az
	goto ap
ar:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	b6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	u = b5
	N = b6
	goto as
ay:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aw
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	az = 0
	goto e
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	av = ce
	goto au
av:
	aw = 0
	m.StepsLeft = b - 1
	cf = Fn8697(m, u, N, aw)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ay
	}
	ax = cf
	goto aw
ax:
	az = ax
	goto e
aq:
	m.StepsLeft = b
	return O
A:
	Q = aB
	c = n
	aD = I
	goto D
B:
	P = j + 16
	goto C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aF = base.B2i32(aE != 2)
	if aE != 2 {
		aQ = aF
		goto J
	}
	R = aF
	goto F
G:
	v = 0
	cy = m.G1
	if cy == 2 {
		goto az
	}
	af = math.Float64frombits(uint64(0x7ff0000000000000))
	aG = v
	aH = v
	aI = v
aA:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	S = v
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	x = aG
	y = aH
	U = aI
aE:
	cQ = m.G1
	aK = 0
	if base.B2i32(cQ == aK)|base.B2i32(S == aK) != 0 {
		goto aF
	}
	e = x
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	V = y
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
aK:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(S == 1) != 0 {
		goto aL
	}
b:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		f = R
		g = c
		h = 2
		goto a
	}
	W = aP
	goto H
az:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	ew = *(*float64)(unsafe.Add(a, uint32(w)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	af = ew
	aG = cF
	aH = cD
	aI = cE
	goto aA
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*float64)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	aP = 0
	goto f
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	S = cM
	goto aC
aD:
	cO = m.G0
	T = cO - 16
	m.G0 = T
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aJ
	cP = *(*int32)(unsafe.Add(a, _consts[36]))
	x = aJ
	y = cP
	U = T
	goto aE
aF:
	m.StepsLeft = b - 1
	cR = Fn4462(m, x, y, 4, 20)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aM = x
		aN = y
		aO = 0
		goto g
	}
	e = cR
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = af
	V = base.B2i32(e == 0)
	goto aI
aJ:
	if V != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cV&8 != 0 {
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cX = m.G1
	if cX == aL {
		aM = e
		aN = V
		aO = aL
		goto g
	}
	goto b
aM:
	m.G0 = U + 16
	aP = e
	goto f
I:
	m.StepsLeft = b
	return W
K:
	A = aQ
	goto L
M:
	if A != 0 {
		r = A
		goto c
	}
	if c == 0 {
		goto h
	}
	if c&2 != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = base.B2i32(aR&31 == 10)
	if aR&31 == 10 {
		r = dc
		goto c
	}
h:
	dd = *(*int32)(unsafe.Add(a, _consts[92]))
	p = dd
	goto N
O:
	aS = de
	goto P
Q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto aN
	}
	X = p
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
aQ:
	B = X
	goto R
aN:
	m.StepsLeft = b - 1
	dg = Fn7939(m, 16938907, 8)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = p
		g = c
		h = 3
		goto a
	}
	X = dg
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[92])) = X
	goto aQ
S:
	Y = 0
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	D = c
	Z = B
	aa = Y
	ab = Y
aS:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aT
	}
	aT = Y
aU:
	if base.B2i32(dt == 0)|base.B2i32(aT == 0) != 0 {
		goto aV
	}
	aV = D
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		f = B
		g = c
		h = 4
		goto a
	}
	q = aW
	goto T
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = dp
	Z = dq
	aa = dr
	ab = ds
	goto aS
aY:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aU
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	aW = 0
	goto i
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aT = dA
	goto aU
aV:
	aU = 0
	m.StepsLeft = b - 1
	dB = Fn8637(m, D, Z, aa, ab, 10, aU)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aY
	}
	aV = dB
	goto aW
aX:
	aW = aV
	goto i
U:
	if 10 < uint32(q) {
		r = q
		goto c
	}
	ac = int32(1) << (uint(q) % 32) & 1029
	if ac != 0 {
		ad = ac
		goto Z
	}
	aX = ac
	goto V
W:
	m.StepsLeft = b - 1
	dQ = Fn6839(m, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = r
		g = c
		h = 5
		goto a
	}
	F = dQ
	goto X
aa:
	aY = 0
	dU = m.G1
	if dU == 2 {
		goto aZ
	}
	G = aY
	ae = l
a0:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	a0 = aY
a2:
	if base.B2i32(d1 == 0)|base.B2i32(a0 == 0) != 0 {
		goto a3
	}
	a2 = G
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = m.G1
	if el == 1 {
		f = ad
		g = c
		h = 6
		goto a
	}
	a5 = a4
	goto ab
aZ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	G = dZ
	ae = d0
	goto a0
a6:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = a1
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = G
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ae
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	a4 = 0
	goto j
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a0 = d8
	goto a2
a3:
	a1 = 0
	m.StepsLeft = b - 1
	d9 = Fn8697(m, G, ae, a1)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a6
	}
	a2 = d9
	goto a4
a5:
	a4 = a2
	goto j
ac:
	m.StepsLeft = b
	return a6
}
func Fn6881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, b9, ca, cb, cc, cd, aL, ce, cf, cg, d, c, bi, ch, ci, cj int32
	var ck, cl, cm, cn, j, co, x, cp, r, cq, cr, bj, am, cs, bk, bl int32
	var aM, aN, ct, bm, an, cu, cv, cw, cx, cy, H, cz, cA, cB, cC, cD int32
	var y, ao, bn, bo, bp, cE, cF, cG, cH, cI, cJ, cK, aO, cL, cM, s int32
	var bq, I, ap, aq, cN, br, cO, cP, J, cQ, aP, cR, aQ, ar, cS, cT int32
	var bs, as, bt, cU, aR, cV, cW, aS, cX, bu, bv, bw, cY, bx, by, bz int32
	var cZ, c0, c1, c2, c3, c4, K, c5, c6, c7, bA, c8, L, c9, at, da int32
	var aT, db, aU, dc, dd, de, df, dg, N, dh, di, dj, k, bB, bC, dk int32
	var dl, dm, dn, do, dp, dq, z, dr, bD, aV, l, ds, dt, bE, bF, du int32
	var g, dv, A, O, dw, bG, dx, dy, dz, P, dA, bH, dB, dC, dD, dE int32
	var dF, aW, dG, Q, R, dH, dI, dJ, dK, dL, bI, dM, S, T, U, dN int32
	var dO, dP, dQ, dR, dS, V, dT, dU, dV, aX, bJ, dW, aY, dX, aZ, a0 int32
	var dY, dZ, h, e, d0, d1, d2, f, d3, au, d4, bK, d5, av, a1, d6 int32
	var a2, d7, d8, d9, ea, eb, W, ec, ed, ee, n, bL, bM, ef, eg, eh int32
	var ei, ej, ek, el, B, em, bN, a3, o, en, eo, bO, bP, ep, i, eq int32
	var C, X, er, bQ, es, et, eu, Y, ev, bR, ew, ex, ey, ez, eA, a4 int32
	var eB, Z, aa, eC, eD, eE, eF, eG, bS, eH, ab, ac, ad, eI, eJ, eK int32
	var eL, eM, eN, ae, eO, eP, eQ, a5, eR, a6, eS, af, eT, bT, eU, eV int32
	var bU, bV, a7, eW, p, D, E, eX, aw, eY, eZ, e0, e1, e2, ax, e3 int32
	var e4, e5, bW, bX, bY, e6, e7, e8, e9, fa, fb, fc, a8, fd, fe, a9 int32
	var bZ, ff, ay, az, ba, fg, b0, fh, fi, q, fj, bb, fk, fl, fm, b1 int32
	var fn, fo, b2, b3, b4, fp, fq, fr, fs, ft, fu, aA, fv, fw, fx, b5 int32
	var fy, bc, fz, fA, fB, b6, fC, t, u, v, w, fD, fE, fF, fG, fH int32
	var fI, bd, fJ, fK, fL int32
	var fM, b7, fN, fO, ag, F, fP, aB, fQ, aC, aD, aE, aF, fR, be, ah float64
	var ai, b8, fS, fT, aj, G, fU, aG, fV, aH, aI, aJ, aK, fW, bf, ak float64
	var al, fX, bg float64
	bh = 0
	b9 = m.G1
	if b9 == 2 {
		goto u
	}
	d = l0
	c = l1
	bi = bh
v:
	ch = m.G1
	if ch == 2 {
		goto w
	}
	j = bh
x:
	co = m.G1
	if co != 0 {
		goto y
	}
	x = c & 1
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	aN = x
B:
	ct = m.G1
	bm = 0
	if base.B2i32(ct == bm)|base.B2i32(j == bm) != 0 {
		goto C
	}
	L = aN
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	at = L
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	aT = at
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	aY = d
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	aZ = aY
	a0 = aT
L:
	dY = m.G1
	if dY == 0 {
		goto M
	}
N:
	h = aZ
	e = a0
b:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	f = c
P:
	d3 = m.G1
	if d3 != 0 {
		goto Q
	}
	au = base.B2i32(f == 0)
R:
	d4 = m.G1
	if d4 == 0 {
		goto S
	}
	a1 = au
T:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
	a6 = a1
V:
	eS = m.G1
	if eS == 0 {
		goto W
	}
	af = a6
j:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	bU = f
Y:
	bV = af
	a7 = bU
Z:
	eW = m.G1
	if eW == 0 {
		goto aa
	}
	p = bV
	D = a7
	E = e
g:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
	bc = D
ac:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(j == 6) != 0 {
		goto ad
	}
	b6 = p
ae:
	fC = m.G1
	if fC == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	d = ce
	c = cg
	bi = cf
	goto v
a:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = w
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = t
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = v
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	m.StepsLeft = b
	return 0
w:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	j = cn
	goto x
y:
	x = bi
	goto z
A:
	if x == 0 {
		goto ag
	}
	switch c - 1 {
	case 0:
		p = d
		D = c
		E = x
		goto g
	default:
		h = d
		e = x
		goto b
	case 2:
		aT = x
		goto H
	}
k:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cr&32 != 0 {
		aM = r
		goto n
	}
	bj = 0
	if base.B2i32(r == bj) == base.B2i32(c == bj) {
		h = d
		e = r
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	if am == cs {
		aM = am
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, _consts[94]))
	bl = base.B2i32(bk == am)
	if bk == am {
		h = d
		e = bl
		goto b
	}
	aM = bl
n:
	aN = aM
	goto B
ag:
	r = c & 2
	if c == 0 {
		goto k
	}
	if r != 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cq&31 - 4 {
	case 0:
		at = r
		goto F
	default:
		goto k
	case 6:
		h = d
		e = r
		goto b
	case 11:
		aZ = d
		a0 = r
		goto L
	}
C:
	an = 0
	cu = m.G1
	if cu == 2 {
		goto ah
	}
	y = c
	ao = 1
	bn = an
	bo = an
	bp = an
ai:
	cE = m.G1
	if cE == 2 {
		goto aj
	}
	aO = an
ak:
	cL = m.G1
	if cL == 0 {
		goto al
	}
	I = bn
	ap = bo
	aq = bp
am:
	cN = m.G1
	br = 0
	if base.B2i32(cN == br)|base.B2i32(aO == br) != 0 {
		goto an
	}
	J = ap
ao:
	cQ = m.G1
	if cQ != 0 {
		goto ap
	}
	aP = base.B2i32(J == 0)
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	bt = J
as:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(aO == 1) != 0 {
		goto at
	}
	aS = y
au:
	cX = m.G1
	if cX != 0 {
		goto av
	}
	if aS&-3 != 0 {
		goto aw
	}
	bu = 0
ax:
	bv = bu
ay:
	bw = bv
az:
	cY = m.G1
	if cY == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c8 = m.G1
	if c8 == 1 {
		t = d
		u = c
		v = aN
		w = 0
		goto a
	}
	L = bA
	goto D
ah:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	y = cz
	ao = cD
	bn = cA
	bo = cB
	bp = cC
	goto ai
p:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bz
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = by
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	bA = 0
	goto o
aj:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aO = cK
	goto ak
al:
	cM = m.G0
	s = cM - 32
	m.G0 = s
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 303130
	I = s
	ap = bq
	aq = s + 8
	goto am
an:
	m.StepsLeft = b - 1
	cO = Fn8624(m, ap, y, 140, aq)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		bx = ap
		by = aq
		bz = 0
		goto p
	}
	J = cO
	goto ao
ap:
	aP = aq
	goto aq
ar:
	if aP != 0 {
		as = J
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aQ == 0 {
		as = aQ
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cS&15 != 1 {
		as = ar
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if cT != 3406 {
		as = ar
		goto h
	}
	if y == ao {
		goto aB
	}
	bs = 0
aC:
	bw = bs
	goto az
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	bt = as
	goto as
aB:
	bs = 6
	goto aC
at:
	aR = 1
	m.StepsLeft = b - 1
	cV = Fn8625(m, y, 140, aR, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aR {
		bx = bt
		by = aP
		bz = aR
		goto p
	}
	aS = cV
	goto au
av:
	bv = aS
	goto ay
aw:
	bu = 6
	goto ax
aA:
	m.G0 = I + 32
	bA = bw
	goto o
E:
	if L != 0 {
		p = d
		D = c
		E = L
		goto g
	}
	h = d
	e = L
	goto b
G:
	fM = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_ne(fM, float64(0)) != 0 {
		h = d
		e = at
		goto b
	}
	p = d
	D = c
	E = at
	goto g
I:
	aU = 0
	b7 = float64(0)
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	k = d
	bB = aU
	bC = aU
	ag = b7
	F = b7
aE:
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	z = aU
aG:
	dr = m.G1
	if dr == 0 {
		goto aH
	}
	aV = bB
	l = bC
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	O = aV
aK:
	dw = m.G1
	bG = 0
	if base.B2i32(dw == bG)|base.B2i32(z == bG) != 0 {
		goto aL
	}
	aB = ag
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	P = k
aO:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(z == 1) != 0 {
		goto aP
	}
	aC = F
aQ:
	dC = m.G1
	if dC != 0 {
		goto aR
	}
	aD = base.F64_div(aB, aC)
aS:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(z == 2) != 0 {
		goto aT
	}
	aW = P
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	Q = aW
	R = O
	aE = aD
	aF = aC
q:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(z == 3) != 0 {
		goto aW
	}
	be = aE
aX:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(z == 4) != 0 {
		goto aY
	}
	bI = Q
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bJ = 1
	dW = m.G1
	if dW == bJ {
		t = d
		u = c
		v = aT
		w = bJ
		goto a
	}
	aY = aX
	goto J
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 28
	dg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	di = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fN = *(*float64)(unsafe.Add(a, uint32(N)+20))
	fO = *(*float64)(unsafe.Add(a, uint32(N)+8))
	k = dh
	bB = di
	bC = dj
	ag = fO
	F = fN
	goto aE
c:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = U
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*float64)(unsafe.Add(a, uint32(V)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(V)+20)) = ai
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 28
	aX = 0
	goto l
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	z = dq
	goto aG
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aV = bD & 1
	l = bD
	goto aI
aJ:
	if aV == 0 {
		goto a1
	}
a2:
	g = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if g&1 != 0 {
		Q = k
		R = g
		aE = ag
		aF = F
		goto q
	}
	if g == 0 {
		A = g
		goto d
	}
	if g&2 != 0 {
		A = g
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if dv&31 == 10 {
		Q = k
		R = g
		aE = ag
		aF = F
		goto q
	}
	A = g
d:
	O = A
	goto aK
a1:
	dt = base.B2i32(l == 0)
	if l == 0 {
		A = dt
		goto d
	}
	bE = l & 2
	if bE != 0 {
		A = bE
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	du = base.B2i32(bF&31 != 10)
	if bF&31 != 10 {
		A = du
		goto d
	}
	goto a2
aL:
	m.StepsLeft = b - 1
	fP = Fn6118(m, l)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		S = k
		T = O
		ah = ag
		ai = F
		U = 0
		goto c
	}
	aB = fP
	goto aM
aN:
	dz = *(*int32)(unsafe.Add(a, uint32(k+16)))
	P = dz
	goto aO
aP:
	m.StepsLeft = b - 1
	fQ = Fn6118(m, P)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dB = m.G1
	if dB == bH {
		S = P
		T = O
		ah = aB
		ai = F
		U = bH
		goto c
	}
	aC = fQ
	goto aQ
aR:
	aD = aB
	goto aS
aT:
	m.StepsLeft = b - 1
	dE = Fn5888(m, aD)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		S = P
		T = O
		ah = aD
		ai = aC
		U = 2
		goto c
	}
	aW = dE
	goto aU
aV:
	aX = aW
	goto l
aW:
	m.StepsLeft = b - 1
	fR = Fn5942(m, l, R)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		S = Q
		T = R
		ah = aE
		ai = aF
		U = 3
		goto c
	}
	be = fR
	goto aX
aY:
	m.StepsLeft = b - 1
	dK = Fn5888(m, be)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		S = Q
		T = R
		ah = be
		ai = aF
		U = 4
		goto c
	}
	bI = dK
	goto aZ
a0:
	aX = bI
	goto l
K:
	m.StepsLeft = b
	return aY
M:
	dZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dZ == 1 {
		p = aZ
		D = c
		E = a0
		goto g
	}
	goto N
O:
	m.StepsLeft = b - 1
	d1 = Fn6879(m, h, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		t = h
		u = c
		v = e
		w = 2
		goto a
	}
	f = d1
	goto P
Q:
	au = h
	goto R
S:
	if au != 0 {
		af = au
		goto j
	}
	bK = f & 3
	if bK != 0 {
		af = bK
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	av = d5&31 - 4
	switch av {
	case 0:
		bV = av
		a7 = f
		goto Z
	default:
		af = av
		goto j
	case 11:
	}
	a1 = av
	goto T
U:
	a2 = 0
	b8 = float64(0)
	d7 = m.G1
	if d7 == 2 {
		goto a3
	}
	n = f
	bL = a2
	bM = a2
	aj = b8
	G = b8
a4:
	ef = m.G1
	if ef == 2 {
		goto a5
	}
	B = a2
a6:
	em = m.G1
	if em == 0 {
		goto a7
	}
	a3 = bL
	o = bM
a8:
	en = m.G1
	if en == 0 {
		goto a9
	}
	X = a3
ba:
	er = m.G1
	bQ = 0
	if base.B2i32(er == bQ)|base.B2i32(B == bQ) != 0 {
		goto bb
	}
	aG = aj
bc:
	et = m.G1
	if et == 0 {
		goto bd
	}
	Y = n
be:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(B == 1) != 0 {
		goto bf
	}
	aH = G
bg:
	ex = m.G1
	if ex != 0 {
		goto bh
	}
	aI = base.F64_div(aG, aH)
bi:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(B == 2) != 0 {
		goto bj
	}
	a4 = Y
bk:
	eB = m.G1
	if eB == 0 {
		goto bl
	}
	Z = a4
	aa = X
	aJ = aI
	aK = aH
r:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(B == 3) != 0 {
		goto bm
	}
	bf = aJ
bn:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(B == 4) != 0 {
		goto bo
	}
	bS = Z
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eR = m.G1
	if eR == 1 {
		t = a1
		u = f
		v = e
		w = 3
		goto a
	}
	a6 = a5
	goto V
a3:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 28
	eb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	ed = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fS = *(*float64)(unsafe.Add(a, uint32(W)+20))
	fT = *(*float64)(unsafe.Add(a, uint32(W)+8))
	n = ec
	bL = ed
	bM = ee
	aj = fT
	G = fS
	goto a4
e:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ad
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*float64)(unsafe.Add(a, uint32(ae)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(ae)+20)) = al
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	a5 = 0
	goto m
a5:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	B = el
	goto a6
a7:
	bN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	a3 = bN & 1
	o = bN
	goto a8
a9:
	if a3 == 0 {
		goto br
	}
bs:
	i = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if i&1 != 0 {
		Z = n
		aa = i
		aJ = aj
		aK = G
		goto r
	}
	if i == 0 {
		C = i
		goto f
	}
	if i&2 != 0 {
		C = i
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if eq&31 == 10 {
		Z = n
		aa = i
		aJ = aj
		aK = G
		goto r
	}
	C = i
f:
	X = C
	goto ba
br:
	eo = base.B2i32(o == 0)
	if o == 0 {
		C = eo
		goto f
	}
	bO = o & 2
	if bO != 0 {
		C = bO
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	ep = base.B2i32(bP&31 != 10)
	if bP&31 != 10 {
		C = ep
		goto f
	}
	goto bs
bb:
	m.StepsLeft = b - 1
	fU = Fn6118(m, o)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ab = n
		ac = X
		ak = aj
		al = G
		ad = 0
		goto e
	}
	aG = fU
	goto bc
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(n+16)))
	Y = eu
	goto be
bf:
	m.StepsLeft = b - 1
	fV = Fn6118(m, Y)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ew = m.G1
	if ew == bR {
		ab = Y
		ac = X
		ak = aG
		al = G
		ad = bR
		goto e
	}
	aH = fV
	goto bg
bh:
	aI = aG
	goto bi
bj:
	m.StepsLeft = b - 1
	ez = Fn5888(m, aI)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		ab = Y
		ac = X
		ak = aI
		al = aH
		ad = 2
		goto e
	}
	a4 = ez
	goto bk
bl:
	a5 = a4
	goto m
bm:
	m.StepsLeft = b - 1
	fW = Fn5942(m, o, aa)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ab = Z
		ac = aa
		ak = aJ
		al = aK
		ad = 3
		goto e
	}
	bf = fW
	goto bn
bo:
	m.StepsLeft = b - 1
	eF = Fn5888(m, bf)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ab = Z
		ac = aa
		ak = bf
		al = aK
		ad = 4
		goto e
	}
	bS = eF
	goto bp
bq:
	a5 = bS
	goto m
W:
	m.StepsLeft = b
	return a6
X:
	bT = 0
	m.StepsLeft = b - 1
	eU = Fn8625(m, f, 3505, bT, bT)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		t = af
		u = f
		v = e
		w = 4
		goto a
	}
	bU = eU
	goto Y
aa:
	m.StepsLeft = b
	return a7
ab:
	aw = 0
	eY = m.G1
	if eY == 2 {
		goto bt
	}
	bg = float64(0)
	bW = aw
	bX = aw
	bY = aw
bu:
	e6 = m.G1
	if e6 == 2 {
		goto bv
	}
	a8 = aw
bw:
	fd = m.G1
	if fd == 0 {
		goto bx
	}
	ay = bW
	az = bX
	ba = bY
by:
	fg = m.G1
	b0 = 0
	if base.B2i32(fg == b0)|base.B2i32(a8 == b0) != 0 {
		goto bz
	}
	q = ay
bA:
	fj = m.G1
	if fj == 0 {
		goto bB
	}
	bb = az
bC:
	fk = m.G1
	if fk == 0 {
		goto bD
	}
bE:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(a8 == 1) != 0 {
		goto bF
	}
i:
	fo = m.G1
	if fo == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fy = m.G1
	if fy == 1 {
		t = p
		u = D
		v = E
		w = 5
		goto a
	}
	bc = b5
	goto ac
bt:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 20
	e2 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(e2)))
	fX = *(*float64)(unsafe.Add(a, uint32(ax)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bg = fX
	bW = e5
	bX = e3
	bY = e4
	goto bu
t:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b4
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*float64)(unsafe.Add(a, uint32(aA))) = bg
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = ba
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 20
	b5 = 0
	goto s
bv:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	a8 = fc
	goto bw
bx:
	fe = m.G0
	a9 = fe - 16
	m.G0 = a9
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bZ
	ff = *(*int32)(unsafe.Add(a, _consts[36]))
	ay = bZ
	az = ff
	ba = a9
	goto by
bz:
	m.StepsLeft = b - 1
	fh = Fn4462(m, ay, az, 4, 20)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		b2 = ay
		b3 = az
		b4 = 0
		goto t
	}
	q = fh
	goto bA
bB:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = bg
	bb = base.B2i32(q == 0)
	goto bC
bD:
	if bb != 0 {
		goto i
	}
	if q&3 != 0 {
		goto i
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if fl&8 != 0 {
		goto i
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn8431(m, q)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fn = m.G1
	if fn == b1 {
		b2 = q
		b3 = bb
		b4 = b1
		goto t
	}
	goto i
bG:
	m.G0 = ba + 16
	b5 = q
	goto s
ad:
	m.StepsLeft = b - 1
	fA = Fn6879(m, p, bc)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		t = p
		u = bc
		v = E
		w = 6
		goto a
	}
	b6 = fA
	goto ae
af:
	m.StepsLeft = b
	return b6
}
func Fn7003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, E, F, d, ag int32
	var ah, aS, aT, aU, aV, aW, aX, aY, f, aZ, a0, P, e, t, a1, ai int32
	var a2, a3, G, a4, H, a5, a6, a7, a8, I, u, v, a9, ba, aj, bb int32
	var Q, bc, R, J, S, bd, be, bf, ak, al, am, K, bg, an, w, x int32
	var bh, ao, bi, ap, bj, bk, bl, bm, bn, T, bo, bp, c, aq, bq, br int32
	var bs, bt, bu, bv, bw, i, bx, U, by, bz, ar, as, V, bA, at, bB int32
	var bC, au, bD, bE, j, bF, bG, av, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, aw, bQ, bR, ax, bS, y, z, bT, bU, bV, bW, bX, bY, W, bZ int32
	var b0, b1, b2, b3, ay, az, aA, b4, aB, b5, L, X, b6, b7, aC, b8 int32
	var Y, Z, b9, ca, A, cb, aD, aa, cc, cd, ab, ce, cf, cg, k, l int32
	var n, o, ch, ci, cj, ck, cl, cm, p, cn, co, cp int32
	var cq, B, N, cr, g, cs, ct, ac, ad, cu, ae, af, aE, cv, C, q float64
	var D, r, aF, s float64
	var aG, aH int64
	O = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	E = l0
	F = l1
	d = l2
	ag = O
	ah = O
	B = float64(0)
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	f = O
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	e = ag
	t = ah
j:
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(f == ai) != 0 {
		goto k
	}
	G = F
l:
	a4 = m.G1
	if a4 != 0 {
		goto m
	}
	H = base.B2i32(G != 2)
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	I = H
	u = G
	v = t
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	Q = I
r:
	bc = m.G1
	if bc == 0 {
		al = Q
		am = u
		K = v
		goto s
	}
	R = Q
	J = u
	S = v
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ak = R
v:
	al = ak
	am = J
	K = S
s:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	w = al
	x = am
	N = B
x:
	bh = m.G1
	if w != 0 {
		goto y
	}
	ao = 1
z:
	if ao != 0 {
		goto A
	}
	aA = w
	r = N
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	L = aA
	X = x
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	Z = L
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	A = Z
d:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	aD = A
	aa = X
	aF = r
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	ab = aD
L:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = *(*float64)(unsafe.Add(a, uint32(h)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = aN
	F = aR
	d = aO
	ag = aP
	ah = aQ
	B = cq
	goto f
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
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
	f = aY
	goto h
i:
	a0 = m.G0
	P = a0 - 32
	m.G0 = P
	e = P
	t = P + 16
	goto j
k:
	m.StepsLeft = b - 1
	a2 = Fn7042(m, E, F, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = F
		n = t
		s = B
		o = 0
		goto a
	}
	G = a2
	goto l
m:
	H = E
	goto n
o:
	if H != 0 {
		R = H
		J = G
		S = t
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = a8
	u = a6
	v = a7
	goto p
q:
	m.StepsLeft = b - 1
	ba = Fn7043(m, d, I, u, v)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bb = m.G1
	if bb == aj {
		k = I
		l = u
		n = v
		s = B
		o = aj
		goto a
	}
	Q = ba
	goto r
u:
	m.StepsLeft = b - 1
	be = Fn6985(m, d, J)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = R
		l = J
		n = S
		s = B
		o = 2
		goto a
	}
	ak = be
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = base.B2i32(an == 2)
	x = an
	N = float64(0)
	goto x
y:
	ao = bh
	goto z
A:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	D = N
Q:
	b3 = m.G1
	if b3 == 0 {
		goto R
	}
	az = w
S:
	aA = az
	r = D
	goto B
P:
	ap = 0
	bj = m.G1
	if bj == 2 {
		goto T
	}
	c = x
	aq = ap
	g = float64(0)
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	i = ap
W:
	bx = m.G1
	if bx != 0 {
		goto X
	}
	U = base.B2i32(c == 0)
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	V = U
aa:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(i == at) != 0 {
		goto ab
	}
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	au = V
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	j = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
	ac = g
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	ad = ac
am:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
	ae = ad
ao:
	bL = m.G1
	if bL == 0 {
		goto ap
	}
	af = ae
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	aE = af
au:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto av
	}
	ax = c
aw:
	bS = m.G1
	if bS == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		k = w
		l = x
		n = K
		s = N
		o = 3
		goto a
	}
	D = q
	goto Q
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cr = *(*float64)(unsafe.Add(a, uint32(T)+8))
	c = bo
	aq = bp
	g = cr
	goto U
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	q = float64(0)
	goto b
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto W
X:
	U = aq
	goto Y
Z:
	if U == 0 {
		goto ay
	}
az:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto aA
	}
	V = as
	goto aa
ay:
	bz = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bz
		goto ae
	}
	goto az
aA:
	q = base.F64_convert_i32_s(c >> 1)
	goto b
ab:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = V
		C = g
		z = 0
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bE&31 - 4
	goto ag
ah:
	switch j {
	case 0:
		goto aB
	case 1:
		af = g
		goto aq
	default:
		aE = g
		goto au
	case 6:
	case 11:
		ad = g
		goto am
	}
	goto ai
aB:
	cs = *(*float64)(unsafe.Add(a, uint32(c+12)))
	q = cs
	goto b
aj:
	m.StepsLeft = b - 1
	ct = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bH = m.G1
	if bH == av {
		y = j
		C = g
		z = av
		goto c
	}
	ac = ct
	goto ak
al:
	q = ac
	goto b
an:
	m.StepsLeft = b - 1
	cu = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = j
		C = ad
		z = 2
		goto c
	}
	ae = cu
	goto ao
ap:
	q = ae
	goto b
ar:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		y = j
		C = af
		z = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aw = 4
	m.StepsLeft = b - 1
	bQ = Fn6094(m, c, aw, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		y = j
		C = aE
		z = aw
		goto c
	}
	ax = bQ
	goto aw
ax:
	cv = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	q = cv
	goto b
R:
	ay = base.B2i32(base.F64_gt(D, float64(0)) == 0)
	if base.F64_gt(D, float64(0)) == 0 {
		aD = ay
		aa = x
		aF = D
		goto J
	}
	az = ay
	goto S
C:
	if base.F64_le(r, float64(0)) != 0 {
		goto aC
	}
	aG = base.I64_trunc_sat_f64_u(base.F64_mul(r, float64(1e+09)))
aD:
	if base.F64_ge(r, float64(9.223372036854776e+18)) != 0 {
		goto aE
	}
	aH = aG
aF:
	*(*int64)(unsafe.Add(a, uint32(d+404))) = aH
	aB = *(*int32)(unsafe.Add(a, _consts[95]))
	b5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	L = base.B2i32(aB != b5)
	X = aB
	goto D
aC:
	aG = 0
	goto aD
aE:
	aH = -1
	goto aF
E:
	if L != 0 {
		A = L
		goto d
	}
	b7 = base.B2i32(d == 0)
	if d == 0 {
		A = b7
		goto d
	}
	aC = d & 3
	if aC != 0 {
		A = aC
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = b8 & 8
	if Y != 0 {
		A = Y
		goto d
	}
	Z = Y
	goto F
G:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = Z
		l = X
		n = K
		s = r
		o = 4
		goto a
	}
	goto H
I:
	m.G0 = e + 32
	m.StepsLeft = b
	return d
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16996416, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = ab
		l = aa
		n = K
		s = aF
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bs, bt, bu, bv, bw, g, bx, by, bz, bA, bB, bC, bD, c, d int32
	var aK, w, aL, Y, aM, bE, bF, bG, bH, bI, bJ, bK, J, bL, bM, aN int32
	var Z, p, bN, x, bO, aO, y, bP, aa, bQ, bR, aP, K, bS, ab, aQ int32
	var bT, bU, ac, aR, bV, bW, ad, aS, bX, bY, aT, L, bZ, ae, af, b0 int32
	var aU, aV, aW, h, N, i, q, b1, b2, O, b3, aX, ag, b4, b5, b6 int32
	var b7, b8, P, b9, ca, cb, cc, z, Q, ah, R, cd, ce, cf, cg, ch int32
	var ci, cj, S, ck, aY, cl, cm, T, cn, co, aZ, cp, ai, cq, cr, cs int32
	var a0, ct, aj, ak, al, cu, cv, cw, cx, cy, cz, U, cA, cB, cC, a1 int32
	var cD, A, cE, am, a2, cF, cG, an, cH, j, V, k, r, cI, a3, cJ int32
	var cK, cL, cM, cN, B, cO, cP, cQ, cR, cS, ao, ap, aq, C, a4, cT int32
	var cU, cV, cW, cX, cY, cZ, a5, c0, c1, ar, c2, D, f, c3, as, at int32
	var c4, a6, c5, c6, a7, c7, W, a8, a9, c8, ba, E, c9, da, db, dc int32
	var dd, de, df, F, dg, dh, di, bb, bc, dj, e, dk, G, dl, bd, au int32
	var X, dm, be, bf, dn, bg, av, do, dp, dq, aw, ax, ay, az, H, bh int32
	var bi, bj, bk, bl, s, t, u, v, l, dr, bm, ds, dt, du, dv, dw int32
	var bn, dx, dy, aA, bo, dz, dA, dB, dC, dD, dE, dF, bp, dG, dH, aB int32
	var dI, aC, aD, dJ, bq, dK, dL, dM, dN, dO, dP, dQ, dR, br, dS, dT int32
	var dU, dV, dW, I, dX, aE, aF, aG, aH, aI, aJ, dY, dZ, d0, d1, d2 int32
	var d3, n, d4, d5, d6 int32
	o = 0
	bs = m.G1
	if bs == 2 {
		goto m
	}
	c = l0
	d = l1
	aK = o
	w = o
	aL = o
	Y = o
	aM = o
n:
	bE = m.G1
	if bE == 2 {
		goto o
	}
	J = o
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	Z = aK
	p = aM
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	h = d
	N = Z
	i = aL
	q = Y
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	O = N
v:
	b3 = m.G1
	aX = 0
	if base.B2i32(b3 == aX)|base.B2i32(J == aX) != 0 {
		goto w
	}
	A = O
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	j = A
	V = w
	k = i
	r = q
z:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(J == 1) != 0 {
		goto A
	}
	e = V
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	bh = c
	bi = j
	bj = e
	bk = k
	bl = r
D:
	s = bh
	t = bi
	u = bj
	v = bk
	l = bl
a:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(J == 2) != 0 {
		goto E
	}
F:
	dW = m.G1
	if dW == 0 {
		goto G
	}
	I = l
b:
	dX = m.G1
	if dX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bx
	d = bD
	aK = by
	w = bA
	aL = bz
	Y = bB
	aM = bC
	goto n
d:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = p
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 28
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
	J = bK
	goto p
q:
	bM = m.G0
	aN = bM - 16
	m.G0 = aN
	Z = base.B2i32(d&255 == 14)
	p = aN
	goto r
s:
	if Z == 0 {
		goto I
	}
	aO = Y
J:
	y = 0
	bP = m.G0
	aa = bP - 16
	if d == y {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ&31 != 20 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	af = bR
g:
	aU = af
	aV = aO
K:
	aW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = aU
	N = base.B2i32(aW == 2)
	i = aW
	q = aV
	goto t
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0&31 != 5 {
		I = x
		goto b
	}
	aU = d
	aV = x
	goto K
I:
	x = -1
	if d == 0 {
		I = x
		goto b
	}
	if d&3 != 0 {
		I = x
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&31 != 20 {
		goto L
	}
	aO = x
	goto J
e:
	if 44799 < uint32(d) {
		goto M
	}
	aP = 8
N:
	K = int32(uint32(d) >> (uint(aP) % 32))
	if K == 0 {
		ae = y
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(bS) <= uint32(K) {
		ae = y
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	aQ = ab + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bT&1 == 0 {
		goto O
	}
	ac = aQ
P:
	aR = int32(uint32(K) >> 9)
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bV) <= uint32(aR) {
		L = y
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bW+aR<<2)))
	if ad == 0 {
		L = y
		goto i
	}
	aS = ad + 20
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if bX&1 != 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bY
R:
	L = aT + K&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	if L == 0 {
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ae = bZ
h:
	af = ae
	goto g
M:
	aP = 12
	goto N
O:
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ac = bU
	goto P
Q:
	aT = aS
	goto R
S:
	af = 0
	goto g
u:
	if N != 0 {
		s = c
		t = N
		u = w
		v = i
		l = q
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = b2
	goto v
w:
	ag = 0
	b4 = m.G1
	if b4 == 2 {
		goto T
	}
	z = O
	Q = h
	ah = ag
	R = ag
U:
	cd = m.G1
	if cd == 2 {
		goto V
	}
	S = ag
W:
	ck = m.G1
	aY = 0
	if base.B2i32(ck == aY)|base.B2i32(S == aY) != 0 {
		goto X
	}
	T = ah
Y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(S == 1) != 0 {
		goto Z
	}
	ai = R
aa:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(S == 2) != 0 {
		goto ab
	}
	a0 = z
ac:
	ct = m.G1
	if ct == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = m.G1
	if cD == 1 {
		aE = c
		aF = O
		aG = w
		aH = i
		aI = q
		aJ = 0
		goto d
	}
	A = a1
	goto x
T:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	z = b9
	Q = cc
	ah = ca
	R = cb
	goto U
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = al
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ak
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	a1 = 0
	goto j
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	S = cj
	goto W
X:
	m.StepsLeft = b - 1
	cl = Fn3568(m, z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aj = ah
		ak = R
		al = 0
		goto f
	}
	T = cl
	goto Y
Z:
	m.StepsLeft = b - 1
	co = Fn3568(m, Q)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cp = m.G1
	if cp == aZ {
		aj = T
		ak = R
		al = aZ
		goto f
	}
	ai = co
	goto aa
ab:
	m.StepsLeft = b - 1
	cr = Fn3601(m, z, Q, T, ai)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aj = T
		ak = ai
		al = 2
		goto f
	}
	a0 = cr
	goto ac
ad:
	a1 = a0
	goto j
y:
	if A == 0 {
		s = c
		t = A
		u = w
		v = i
		l = q
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if am == 2 {
		s = c
		t = A
		u = am
		v = i
		l = q
		goto a
	}
	a2 = h + 16
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cF&32 != 0 {
		goto ae
	}
	an = a2
af:
	cH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	j = an + cH
	V = am + 20
	k = an
	r = p + 12
	goto z
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	an = cG
	goto af
A:
	a3 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ag
	}
	ao = V
	ap = k
	aq = j
	C = r
	a4 = a3
ah:
	cT = m.G1
	if cT == 2 {
		goto ai
	}
	a5 = a3
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	D = ao
	f = a4
al:
	c3 = m.G1
	if c3 == 0 {
		goto am
	}
	as = ap
	at = aq
an:
	c4 = m.G1
	a6 = 0
	if base.B2i32(c4 == a6)|base.B2i32(a5 == a6) != 0 {
		goto ao
	}
	a7 = D
ap:
	c7 = m.G1
	if c7 == 0 {
		goto aq
	}
	ba = a7
ar:
	E = ba
c:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = 1
	dj = m.G1
	if dj == bc {
		aE = c
		aF = j
		aG = V
		aH = k
		aI = r
		aJ = bc
		goto d
	}
	e = bb
	goto B
ag:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ao = cO
	ap = cP
	aq = cQ
	C = cR
	a4 = cS
	goto ah
at:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = f
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bb = 0
	goto k
ai:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a5 = cZ
	goto aj
ak:
	c1 = m.G0
	ar = c1 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	D = c2
	f = ar
	goto al
am:
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
		as = f + 8
		at = f + 4
		goto an
	}
	E = -217
	goto c
ao:
	m.StepsLeft = b - 1
	c5 = Fn7464(m, D, as, at)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto at
	}
	a7 = c5
	goto ap
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W == 0 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	switch a8 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W+20)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	ba = a8
	goto ar
au:
	E = -217
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 16
	E = 1
	goto c
av:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	E = a9
	goto c
as:
	m.G0 = f + 16
	bb = E
	goto k
C:
	if e < 0 {
		s = c
		t = j
		u = e
		v = k
		l = r
		goto a
	}
	switch e {
	case 0:
		s = c
		t = j
		u = e
		v = k
		l = r
		goto a
	case 1:
		goto ax
	default:
	}
	G = c + 36
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = e
	X = bd + e<<2 - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl&8192 != 0 {
		goto az
	}
	be = G
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	dn = *(*int32)(unsafe.Add(a, uint32(be+bf<<2)))
	if dn != -1 {
		aw = G
		ax = G
		ay = au
		az = X
		H = bf
		goto l
	}
	bg = X - 4
	av = au - 1
	if 0 < av {
		au = av
		X = bg
		goto ay
	}
	do = *(*int32)(unsafe.Add(a, uint32(bd+(e-1)<<2)))
	aw = G
	ax = G
	ay = av
	az = bg
	H = do
l:
	if 0 < H {
		I = H
		goto b
	}
	bh = aw
	bi = ax
	bj = ay
	bk = az
	bl = H
	goto D
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aw = c
	ax = j
	ay = e
	az = k
	H = dq
	goto l
az:
	dm = *(*int32)(unsafe.Add(a, uint32(c+44)))
	be = dm
	goto aA
E:
	bm = 0
	ds = m.G1
	if ds == 2 {
		goto aB
	}
	aA = h
	bo = bm
aC:
	dz = m.G1
	if dz == 2 {
		goto aD
	}
	bp = bm
aE:
	dG = m.G1
	if dG == 0 {
		goto aF
	}
	aC = aA
	aD = bo
aG:
	dJ = m.G1
	bq = 0
	if base.B2i32(dJ == bq)|base.B2i32(bp == bq) != 0 {
		goto aH
	}
aI:
	dL = m.G1
	if dL == 0 {
		goto aJ
	}
aK:
	dV = m.G1
	if dV == 1 {
		aE = s
		aF = t
		aG = u
		aH = v
		aI = l
		aJ = 2
		goto d
	}
	goto F
aB:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	dy = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aA = dx
	bo = dy
	goto aC
aL:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aC
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aD
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto aK
aD:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bp = dF
	goto aE
aF:
	dH = m.G0
	aB = dH - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	dI = *(*int32)(unsafe.Add(a, _consts[96]))
	aC = dI
	aD = aB
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16998016, aD)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = p + 16
	m.StepsLeft = b
	return I
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, an, ao, ap, aq, ar, c, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, s, i, j, k, n, g, S, t, T, U, V, W int32
	var X, aF, aG, aH, aI, aJ, aK, aL, u, aM, aN, Y, Z, F, v, aO int32
	var aa, G, H, w, ab, o, e, I, aP, aQ, x, aR, ac, aS, aT, l int32
	var aU, aV, aW, y, z, aX, aY, ad, aZ, h, a0, a1, ae, J, p, af int32
	var ag, a2, A, B, q, K, a3, a4, a5, ah, a6, r, L, a7, ai, aj int32
	var ak, C, D, E, a8, al, am, a9, N, O, P, Q, R, ba, bb, bc int32
	var bd, be, bf, d, bg, bh, bi int32
	f = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	s = l0
	i = l1
	j = l2
	k = l3
	n = l4
	g = l5
	S = f
	t = f
	T = f
	U = f
	V = f
	W = f
	X = f
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	u = f
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	Z = S
	F = T
	v = U
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	aa = F
	G = W
	H = X
l:
	w = Z
	ab = t
	o = aa
	e = v
	I = V
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto n
	}
	x = ab
o:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(u == ac) != 0 {
		goto p
	}
	l = x
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	y = w
	z = I
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	h = y
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	A = h
	B = l
	q = e
	K = z
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(u == 2) != 0 {
		goto x
	}
	ah = A
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	aj = B
	ak = o
A:
	C = aj
	D = ak
	E = q
a:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	al = C
C:
	am = al
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 52
	ar = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = as
	i = aE
	j = at
	k = au
	n = av
	g = aw
	S = ax
	t = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	goto f
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = R
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 52
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	u = aL
	goto h
i:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y
	F = base.B2i32(uint32(Y) < uint32(j))
	v = aN
	goto j
k:
	if F == 0 {
		goto F
	}
	if uint32(n) <= uint32(k) {
		goto G
	}
	aa = k
	G = g + 20
	H = g + 28
	goto l
F:
	C = t
	D = k
	E = v
	goto a
G:
	C = t
	D = k
	E = v
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	x = aQ
	goto o
p:
	m.StepsLeft = b - 1
	aS = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, w, j, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		N = w
		O = x
		P = e
		Q = I
		R = 0
		goto b
	}
	l = aS
	goto q
r:
	if l < 0 {
		am = l
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	y = aW
	z = aV
	goto s
t:
	m.StepsLeft = b - 1
	aY = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, y, j, g)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aZ = m.G1
	if aZ == ad {
		N = y
		O = l
		P = e
		Q = z
		R = ad
		goto b
	}
	h = aY
	goto u
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + l
	if uint32(h-123) < 4294967270 {
		goto c
	}
	if e&8192 == 0 {
		goto c
	}
	ae = h - 32
H:
	J = ae
	p = e | 262144
d:
	af = p & 32768
	if af != 0 {
		goto I
	}
	ag = p
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	A = J
	B = a2
	q = ag
	K = af
	goto w
c:
	if uint32(h-91) < 4294967270 {
		J = h
		p = e
		goto d
	}
	if e&540672 == 0 {
		J = h
		p = e
		goto d
	}
	ae = h | 32
	goto H
I:
	ag = p ^ 57344
	goto J
x:
	m.StepsLeft = b - 1
	a4 = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, o, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		N = A
		O = B
		P = q
		Q = K
		R = 2
		goto b
	}
	ah = a4
	goto y
z:
	r = ah + o
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = base.B2i32(uint32(j) <= uint32(L))
	if uint32(j) <= uint32(L) {
		C = a7
		D = r
		E = q
		goto a
	}
	ai = base.B2i32(uint32(r) < uint32(n))
	if uint32(r) < uint32(n) {
		w = L
		ab = ai
		o = r
		e = q
		I = K
		goto m
	}
	aj = ai
	ak = r
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	al = D - k
	goto C
E:
	m.StepsLeft = b
	return am
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var l, v, o, w, x, y, S, B, T, aJ, aK, aL, aM, aN, aO, aP int32
	var C, aQ, aR, D, z, g, aS, U, aT, aU, j, aV, E, aW, V, c int32
	var W, aX, F, aY, X, G, aZ, a0, a1, a2, a3, a4, H, p, Y, d int32
	var Z, a5, I, a6, aa, J, a7, a8, a9, ba, bb, ab, ac, ad, ae, af int32
	var s, n, bc, K, bd, be, ag, bf, q, bg, t, e, ah, bh, L, bi int32
	var ai, N, bj, bk, bl, bm, bn, bo, bp, A, O, r, aj, ak, f, al int32
	var bq, P, br, am, Q, bs, bt, bu, bv, bw, R, an, ao, ap, bx, aq int32
	var k, by, ar, as, at, au, bz, bA, bB, bC, bD, bE, i, bF, bG, bH int32
	u = 0
	av = m.G1
	if av == 2 {
		goto l
	}
	l = l0
	v = l1
	o = l2
	w = l3
	x = l4
	y = l5
	S = u
	B = u
	T = u
m:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	C = u
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	z = S
	g = T
q:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(C == U) != 0 {
		goto r
	}
	j = B
s:
	aV = m.G1
	if aV != 0 {
		goto t
	}
	E = base.B2i32(0 <= j)
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	ad = l
	ae = E
w:
	af = ad
	s = ae
	n = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto y
	}
	K = af
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto A
	}
	q = n
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
D:
	bx = m.G1
	if bx != 0 {
		goto E
	}
	aq = 0
F:
	k = aq
e:
	by = m.G1
	if by == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = aA
	v = aI
	o = aB
	w = aC
	x = aD
	y = aE
	S = aF
	B = aG
	T = aH
	goto m
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 36
	m.StepsLeft = b
	return 0
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	goto o
p:
	aR = m.G0
	D = aR - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	z = D + 12
	g = D
	goto q
r:
	m.StepsLeft = b - 1
	aT = Fn7180(m, z, v, o, w, x, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		ar = l
		as = z
		at = B
		au = 0
		goto f
	}
	j = aT
	goto s
t:
	E = z
	goto u
v:
	if E == 0 {
		goto H
	}
	if j == 0 {
		goto g
	}
	if o == j {
		goto g
	}
	if j != 13 {
		goto I
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	k = j
	goto e
H:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V == 0 {
		goto h
	}
	c = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(W-8) {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn7158(m, aY)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		c = X
		goto J
	}
h:
	k = j
	goto e
a:
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, a3)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn9849(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn7158(m, a1)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, a0)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if G == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn9849(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	switch W {
	case 0:
	case 1:
		goto P
	default:
		goto a
	case 4:
		goto M
	case 5:
		goto O
	case 6:
		goto N
	case 7:
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aX == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if F == 0 {
		goto a
	}
	if F == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9849(m, F)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	p = Fn9848(m, 44)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		ab = 8
		*(*int32)(unsafe.Add(a, uint32(p))) = ab
		*(*int32)(unsafe.Add(a, uint32(l))) = p
		*(*int32)(unsafe.Add(a, uint32(p+ab))) = 0
		ac = p + 4
		*(*int32)(unsafe.Add(a, uint32(ac))) = H
		ad = ac
		ae = p
		goto w
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if H == Y {
		goto i
	}
	d = H
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(Z-8) {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn7158(m, a6)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		d = aa
		goto Q
	}
i:
	k = -5
	goto e
b:
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
S:
	bb = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bb)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	ba = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn9849(m, ba)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn7158(m, a9)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7158(m, a8)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	J = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if J == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn9849(m, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, J)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	switch Z {
	case 0:
	case 1:
		goto W
	default:
		goto b
	case 4:
		goto T
	case 5:
		goto V
	case 6:
		goto U
	case 7:
		goto S
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a5 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if I == 0 {
		goto b
	}
	if I == d+20 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9849(m, I)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	if o == n {
		k = n
		goto e
	}
	if n == 13 {
		k = n
		goto e
	}
	K = g + 12
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn7180(m, K, v, o, w, x, y)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bf = m.G1
	if bf == ag {
		ar = K
		as = s
		at = n
		au = ag
		goto f
	}
	q = be
	goto B
C:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q < 0 {
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if bo == 8 {
		goto Y
	}
	m.StepsLeft = b - 1
	r = Fn9848(m, 44)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto Z
	}
	R = 8
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	*(*int32)(unsafe.Add(a, uint32(r+R))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	an = s + R
	*(*int32)(unsafe.Add(a, uint32(an))) = r
	ao = an
	ap = r
aa:
	if q != 0 {
		af = ao
		s = ap
		n = q
		goto x
	}
	goto D
X:
	if t == 0 {
		goto j
	}
	e = t
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ah-8) {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	Fn7158(m, bi)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		e = ai
		goto ab
	}
j:
	k = q
	goto e
c:
	m.StepsLeft = b - 1
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bn)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn9849(m, bm)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	bl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn7158(m, bl)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bk)
	a = m.M
	b = m.StepsLeft
	goto c
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if N == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn9849(m, bj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, N)
	a = m.M
	b = m.StepsLeft
	goto c
ac:
	switch ah {
	case 0:
	case 1:
		goto ah
	default:
		goto c
	case 4:
		goto ae
	case 5:
		goto ag
	case 6:
		goto af
	case 7:
		goto ad
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bh == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L == 0 {
		goto c
	}
	if L == e+20 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9849(m, L)
	a = m.M
	b = m.StepsLeft
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = t
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = bp
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if O != 0 {
		A = O
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	ao = O
	ap = A
	goto aa
Z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ak == aj {
		goto k
	}
	f = ak
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(al-8) {
		goto ak
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn7158(m, br)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		f = am
		goto aj
	}
k:
	k = -5
	goto e
d:
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
al:
	bw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bw)
	a = m.M
	b = m.StepsLeft
	goto d
am:
	bv = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn9849(m, bv)
	a = m.M
	b = m.StepsLeft
	goto d
an:
	bu = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn7158(m, bu)
	a = m.M
	b = m.StepsLeft
	goto d
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bt)
	a = m.M
	b = m.StepsLeft
	goto d
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if Q == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn9849(m, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, Q)
	a = m.M
	b = m.StepsLeft
	goto d
ak:
	switch al {
	case 0:
	case 1:
		goto ap
	default:
		goto d
	case 4:
		goto am
	case 5:
		goto ao
	case 6:
		goto an
	case 7:
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bq == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if P == 0 {
		goto d
	}
	if P == f+20 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9849(m, P)
	a = m.M
	b = m.StepsLeft
	goto d
E:
	aq = q
	goto F
G:
	m.G0 = g + 16
	m.StepsLeft = b
	return k
}
func Fn7305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, d, H, I, j int32
	var k, al, am, an, ao, ap, aq, ar, l, as, at, J, K, c, z, n int32
	var au, av, L, N, O, f, g, aw, A, P, ax, Q, ay, az, aA, R int32
	var aB, S, r, aC, aD, aE, aF, aG, aH, B, aI, aJ, aK, s, C, D int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, T, U, V, aT, aU, W, aV, aW int32
	var aX, aY, aZ, a0, a1, E, a2, a3, a4, X, Y, a5, t, a6, h, o int32
	var p, a7, a8, a9, F, Z, aa, ba, bb, G, bc, bd, be, u, v, w int32
	var x, y, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	e = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	d = l0
	H = e
	I = e
	j = e
	k = e
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	l = e
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	c = H
	z = e
	n = I
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	O = z
	f = j
	g = k
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
m:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(l == Q) != 0 {
		goto n
	}
o:
	az = m.G1
	if az == 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	r = c
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	t = r
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	h = t
	o = f
	p = g
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	F = h
	Z = o
	aa = p
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	G = d
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ag
	H = ak
	I = ah
	j = ai
	k = aj
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto g
h:
	at = m.G0
	J = at - 16
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	c = K
	z = base.B2i32(K == 0)
	n = J
	goto i
j:
	if z != 0 {
		h = c
		o = j
		p = k
		goto b
	}
	if c&3 != 0 {
		h = c
		o = j
		p = k
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		h = c
		o = j
		p = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	f = L
	g = N
	goto k
l:
	A = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18081180 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if P != 0 {
		A = P
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18081180)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = d
		v = c
		w = f
		x = g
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
	if f&1 != 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aB
H:
	r = S
	goto s
G:
	S = R
	goto H
t:
	aD = m.G1
	if aD == 2 {
		goto I
	}
	s = r
	C = d
	D = 4053
J:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(aL == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
	W = s
N:
	aV = m.G1
	if aV == 0 {
		X = W
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	a5 = m.G1
	if a5 == Y {
		u = d
		v = r
		w = f
		x = g
		y = Y
		goto a
	}
	t = X
	goto u
I:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	s = aI
	C = aK
	D = aJ
	goto J
O:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	X = 0
	goto c
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	T = aS
	goto L
M:
	U = 0
	V = 1
	m.StepsLeft = b - 1
	aT = Fn7504(m, s, D, U, C, V)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == V {
		goto O
	}
	W = aT
	goto N
v:
	if t != 0 {
		F = t
		Z = f
		aa = g
		goto z
	}
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16796388)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		u = d
		v = h
		w = o
		x = p
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	bb = *(*int32)(unsafe.Add(a, _consts[70]))
	G = bb
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16841798, n)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		u = G
		v = F
		w = Z
		x = aa
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aS, aT, aU, aV, aW, f, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var d, q, r, s, ai, aj, ak, al, am, a6, a7, a8, a9, ba, bb, bc int32
	var l, bd, be, E, an, bf, F, ao, bg, bh, ap, aq, ar, bi, c, n int32
	var g, P, Q, bj, as, G, bk, bl, bm, bn, bo, R, bp, bq, br, e int32
	var at, au, bs, bt, bu, bv, bw, bx, by, av, bz, aw, H, S, ax, bA int32
	var ay, az, T, I, bB, aA, U, bC, aB, bD, bE, V, bF, bG, bH, bI int32
	var aC, aD, o, W, bJ, aE, bK, X, aF, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, Y, bU, bV, bW, t, bX, p, bY, aG, J, bZ, b0, aH, b1 int32
	var aI, b2, aJ, aK, b3, Z, aa, b4, i, u, K, j, b5, v, w, b6 int32
	var aL, b7, b8, b9, ca, cb, aM, cc, cd, L, aN, ce, ab, cf, cg, ch int32
	var ci, cj, ck, cl, cm, aO, cn, co, ac, cp, aP, cq, cr, ad, cs, ct int32
	var cu, cv, cw, cx, aQ, cy, cz, cA, aR, cB, N, cC, O, cD, cE, cF int32
	var cG, cH, cI, ae, af, ag, ah, cJ, cK, cL, cM, x, y, z, A, B int32
	var C, D, cN, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	_, _ = cE, cK
	k = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	d = l0
	q = l1
	r = l2
	s = l3
	ai = k
	aj = k
	ak = k
	al = k
	am = k
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	l = k
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	c = ai
	n = aj
	g = ak
	P = al
	Q = am
l:
	bj = m.G1
	as = 0
	if base.B2i32(bj == as)|base.B2i32(l == as) != 0 {
		goto m
	}
	p = P
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	J = q
p:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	aI = J
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	i = aI
	u = r
	K = s
	j = n
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	v = u
	w = K
v:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	N = j
x:
	cC = m.G1
	if cC != 0 {
		goto y
	}
	O = c + 12
z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
D:
	ae = v
	af = w
	ag = N
	ah = O
d:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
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
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aX
	q = a5
	r = aY
	s = aZ
	ai = a0
	aj = a1
	ak = a2
	al = a3
	am = a4
	goto h
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = D
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 36
	m.StepsLeft = b
	return
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	l = bc
	goto j
k:
	be = m.G0
	E = be - 48
	m.G0 = E
	an = d + 4
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&3145728 != 0 {
		goto I
	}
	aq = 0
	ar = F
J:
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = 0
	bi = 520
	*(*uint16)(unsafe.Add(a, uint32(E)+24)) = uint16(bi)
	c = E
	n = an
	g = aq
	P = ar
	Q = bf
	goto l
I:
	ao = d + 16
	bg = base.B2i32(F&8192 == 0)
	if F&8192 == 0 {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bh
L:
	aq = q - ap
	ar = bg
	goto J
K:
	ap = ao
	goto L
m:
	G = 0
	bk = m.G1
	if bk == 2 {
		goto M
	}
	e = d
	at = G
	au = G
N:
	bs = m.G1
	if bs == 2 {
		goto O
	}
	av = G
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	H = at
	S = au
	ax = G
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	T = H
	I = S
T:
	bB = m.G1
	if I != 0 {
		goto U
	}
	aA = 1
V:
	U = 0
	bC = m.G1
	if base.B2i32(bC == U)|base.B2i32(av == U) != 0 {
		goto W
	}
	aB = U
X:
	if aB != 0 {
		goto Y
	}
	V = T
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
	aC = V
	aD = I
ab:
	o = aC
	W = aD
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		x = q
		y = r
		z = s
		A = n
		B = g
		C = P
		D = 0
		goto a
	}
	p = t
	goto n
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	br = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e = bp
	at = bq
	au = br
	goto N
ae:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = e
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = I
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	t = 0
	goto b
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	av = by
	goto P
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	H = aw
	S = -17
	ax = base.B2i32(uint32(aw&532676608) < 12582912)
	goto R
S:
	if ax != 0 {
		o = H
		W = S
		goto ac
	}
	ay = 127
	az = int32(uint32(H)>>22) & ay
	T = az
	I = base.B2i32(az != ay)
	goto T
U:
	aA = bB
	goto V
W:
	aB = aA
	goto X
Y:
	m.StepsLeft = b - 1
	bD = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ae
	}
	V = bD
	goto Z
aa:
	m.StepsLeft = b - 1
	bG = Fn3575(m, V)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = bI
	aD = -16 - bH
	goto ab
ad:
	if o&8192 == 0 {
		goto af
	}
	if o&1073745920 != 0 {
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+20)))
	t = bN
	goto b
af:
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	if o&31 != 26 {
		goto c
	}
	if o&118810 == 53274 {
		goto c
	}
	if o&131072 != 0 {
		goto ah
	}
	aE = 1610612736
ai:
	X = aE
aj:
	aF = 66584576
	if X&aF != aF {
		goto ak
	}
	m.StepsLeft = b - 1
	bL = Fn4458(m, e)
	a = m.M
	b = m.StepsLeft
	t = bL + W
	goto b
c:
	bK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	X = bK
	goto aj
ah:
	aE = 1879048193
	goto ai
ak:
	t = W + (int32(uint32(X)>>17)&508 + 12)
	goto b
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	t = bM
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4156
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 4157
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	J = c + 16
	goto p
q:
	m.StepsLeft = b - 1
	b0 = Fn7443(m, J, r, s)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b1 = m.G1
	if b1 == aH {
		x = J
		y = r
		z = s
		A = n
		B = g
		C = p
		D = aH
		goto a
	}
	aI = b0
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	aJ = d + 16
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK&8192 != 0 {
		goto al
	}
	Z = aJ
am:
	aa = aK & 3145728
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = b4 - Z
	u = base.B2i32(aa == 0)
	K = aa
	j = Z
	goto t
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = b3
	goto am
u:
	if u != 0 {
		ae = u
		af = K
		ag = j
		ah = g
		goto d
	}
	if i <= g {
		ae = u
		af = K
		ag = j
		ah = g
		goto d
	}
	v = j + g
	w = i + j
	goto v
w:
	aL = 0
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	L = d
	aN = aL
ao:
	ce = m.G1
	if ce != 0 {
		goto ap
	}
	ab = 0
aq:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	aO = aL
as:
	if base.B2i32(cf == 0)|base.B2i32(aO == 0) != 0 {
		goto at
	}
	ac = L
au:
	cp = m.G1
	if cp == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = m.G1
	if cB == 1 {
		x = i
		y = v
		z = w
		A = j
		B = g
		C = p
		D = 2
		goto a
	}
	N = aR
	goto x
aw:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = L
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ab
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aR = 0
	goto e
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)))
	cd = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = cc
	aN = cd
	goto ao
ap:
	ab = aN
	goto aq
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aO = cm
	goto as
at:
	m.StepsLeft = b - 1
	cn = Fn3568(m, L)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aw
	}
	ac = cn
	goto au
av:
	if ac < 0 {
		ad = ab
		goto f
	}
	aP = ac & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	if cq <= aP {
		ad = 0
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aP<<4)+uint32(_consts[7])))
	ad = cr
f:
	aR = ad
	goto e
y:
	O = g
	goto z
A:
	m.StepsLeft = b - 1
	cE = Fn7539(m, v, w, N, O)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		x = i
		y = v
		z = w
		A = N
		B = O
		C = p
		D = 3
		goto a
	}
	goto B
C:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cH | cI&-3145729
	goto D
E:
	m.StepsLeft = b - 1
	cK = Fn7528(m, d, i)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		x = i
		y = ae
		z = af
		A = ag
		B = ah
		C = p
		D = 4
		goto a
	}
	goto F
G:
	m.G0 = c + 48
	goto H
}
func Fn7507(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aS, aT, aU, aV, aW, g, aX, aY, aZ, a0, a1, a2, a3, c, J int32
	var K, L, N, o, p, a4, a5, a6, a7, a8, a9, ba, B, bb, bc, O int32
	var P, Q, bd, q, r, j, d, be, i, bf, R, S, s, C, bg, D int32
	var bh, bi, T, t, E, u, v, w, bj, U, bk, bl, x, bm, V, bn int32
	var W, X, Y, Z, aa, ab, bo, ac, bp, ad, ae, af, k, ag, l, F int32
	var y, bq, ah, ai, aj, br, bs, ak, al, am, bt, n, e, bu, bv, bw int32
	var bx, z, an, A, by, ao, ap, aq, G, ar, bz, bA, bB, as, bC, bD int32
	var H, bE, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, bF, aE, aF int32
	var aG, aH, aI, aJ, bG, bH, I, bI, aK, bJ, bK, aL, aM, aN, aO, aP int32
	var aQ, aR, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU int64
	f = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	c = l0
	J = f
	K = f
	L = f
	N = f
	o = f
	p = f
f:
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	B = f
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	q = J
	r = K
	j = L
	d = N
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	t = q
	E = r
	u = j
	v = o
	w = p
l:
	bj = m.G1
	U = 0
	if base.B2i32(bj == U)|base.B2i32(B == U) != 0 {
		goto m
	}
	x = E
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	au = c
	av = t
	aw = x
	ax = u
p:
	ay = au
	az = av
	aA = aw
	aB = ax
	aC = v
	aD = w
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	aE = ay
	aF = az
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	I = aE
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(B == 1) != 0 {
		goto v
	}
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	m.StepsLeft = b
	return
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aX
	J = aY
	K = a3
	L = aZ
	N = a0
	o = a1
	p = a2
	goto f
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aR
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aQ
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 28
	m.StepsLeft = b
	return
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	B = ba
	goto h
i:
	bc = m.G0
	O = bc - 32
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Q = P << 2
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = Q
	r = P
	j = base.B2i32(uint32(int32(1)<<(uint(bd)%32)) < uint32(Q))
	d = O
	goto j
k:
	if j != 0 {
		ay = c
		az = q
		aA = r
		aB = j
		aC = o
		aD = p
		goto q
	}
	i = r << 1
	if 134217728 <= uint32(i) {
		aE = c
		aF = q
		aG = i
		aH = j
		aI = o
		aJ = p
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	R = 32 - base.I32_clz(i)
	S = 2
	if uint32(S) < uint32(R) {
		goto y
	}
	s = S
z:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	C = s << 3
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(C)+uint32(_consts[97]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(bg)
	D = int32(8) << (uint(s) % 32)
	bh = base.B2i32(uint32(i) < 16)
	if uint32(i) < 16 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	T = int32(int64(bi<<2) + int64(D))
B:
	t = T
	E = i
	u = D
	v = C + 18082768
	w = bh
	goto l
y:
	s = R
	goto z
A:
	T = D
	goto B
m:
	m.StepsLeft = b - 1
	bk = Fn4592(m, t)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aL = c
		aM = t
		aN = E
		aO = u
		aP = v
		aQ = w
		aR = 0
		goto d
	}
	x = bk
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if w != 0 {
		goto b
	}
	V = x + u
	if V == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v+4)))
	W = bn << 2
	if W == 0 {
		goto b
	}
	base.MemoryFill(m, V, int32(0), W)
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(X)
	Y = d + 8
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(Z) < uint32(aa) {
		goto C
	}
D:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = c + 20
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if !(5 <= uint32(G)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bB)
	as = 1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+9)))
	*(*uint16)(unsafe.Add(a, uint32(c+as))) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bD
	H = c + 3
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	at = bE + as
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(at)
	au = H
	av = G
	aw = int32(8) << (uint(G) % 32)
	ax = at
	goto p
C:
	ab = 20
	bo = *(*int32)(unsafe.Add(a, uint32(c+ab)))
	ac = d + 10
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ae = d + 28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = int32(int64(af) + int64(int32(8)<<(uint(ad)%32)))
	ag = d + ab
	l = X
	F = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bo + F<<3
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if bq != -1 {
		goto F
	}
	ap = l
G:
	aq = F + 1
	if aq != aa {
		l = ap
		F = aq
		goto E
	}
	goto D
F:
	ah = af + l<<3
	if y != ah {
		goto H
	}
I:
	if base.B2i32(uint32(ad) < 5)|base.B2i32(k == 0) != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aj = -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	al = ak
	am = ak
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(ai) {
		goto K
	}
	n = 0
L:
	e = al & int32(int64(aj<<(uint(br)%32))^int64(aj))
	switch bs {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	z = bx
c:
	if 2 <= uint32(z) {
		goto P
	}
	A = l + 2
	switch bp {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = A
a:
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + ao
	ap = l + ao
	goto G
H:
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = bU
	goto I
K:
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = int32(int64(bt) + int64(int32(8)<<(uint(ai)%32)))
	goto L
O:
	bw = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	z = bw
	goto c
N:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(n+e<<1))))
	z = bv
	goto c
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	z = bu
	goto c
P:
	an = int32(uint32(am) >> 11)
	al = an + e*5 + 1
	am = an
	goto J
S:
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = A
	goto a
R:
	*(*uint16)(unsafe.Add(a, uint32(k+e<<1))) = uint16(A)
	goto a
Q:
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(A)
	goto a
r:
	m.G0 = d + 32
	m.StepsLeft = b
	return
t:
	bH = *(*int32)(unsafe.Add(a, _consts[70]))
	I = bH
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16862684, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bJ = m.G1
	if bJ == aK {
		aL = I
		aM = aF
		aN = aG
		aO = aH
		aP = aI
		aQ = aJ
		aR = aK
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, G, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, a1 int32
	var a2, a3, a4, a5, a6, a7, p, a8, a9, al, am, H, n, q, ba, r int32
	var I, s, an, ao, o, t, u, k, bb, J, v, i, bc, ap, aq, ar int32
	var K, L, bd, as, be, bf, N, bg, O, e, bh, bi, at, bj, w, bk int32
	var au, x, h, bl, y, bm, bn, bo, P, av, z, g, l, bp, bq, br int32
	var A, bs, bt, aw, ax, ay, bu, az, Q, R, aA, bv, bw, aB, S, aC int32
	var B, aD, aE, aF, aG, aH, aI, bx, C, D, E, F, by, aJ, T, bz int32
	var U, V, W, X, Y, Z, aa, bA, bB, bC, bD, bE, bF, d, bG, bH int32
	var bI int32
	f = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	G = l0
	ab = l1
	j = l2
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
	ak = f
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	p = f
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	H = ac
	n = af
	q = ah
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	r = ai
l:
	I = G
	s = ab
	an = H
	ao = ad
	o = ae
	t = ag
	u = aj
	k = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto n
	}
	v = an
	i = ao
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = v
q:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(p == as) != 0 {
		goto r
	}
	N = i
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
u:
	O = L
	e = N
v:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	w = u
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	x = O
	h = t
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	z = x
	g = o
	l = k
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	A = z
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	aD = A
	aE = e
F:
	aF = aD
	aG = aE
	aH = g
	aI = l
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	C = aF
	D = aG
	E = aH
	F = aI
a:
	by = m.G1
	if by == 0 {
		goto I
	}
J:
	T = q
c:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 48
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aP
	ab = a0
	j = aQ
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	ah = aW
	ai = aX
	aj = aY
	ak = aZ
	goto f
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aa
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 48
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	p = a7
	goto h
i:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	am = 0
	H = base.B2i32(G <= am)
	n = al
	q = am
	goto j
k:
	if H != 0 {
		T = q
		goto c
	}
	r = j + 16
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	v = base.B2i32(J == 0)
	i = J
	goto o
p:
	if v != 0 {
		K = v
		goto d
	}
	ap = i & 3
	if ap != 0 {
		K = ap
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = base.B2i32(aq&31 == 5)
	if aq&31 == 5 {
		O = ar
		e = i
		goto v
	}
	K = ar
d:
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	be = Fn6094(m, i, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		U = L
		V = i
		W = o
		X = t
		Y = u
		Z = k
		aa = 0
		goto b
	}
	N = be
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	goto u
w:
	m.StepsLeft = b - 1
	bi = Fn3602(m, j, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bj = m.G1
	if bj == at {
		U = O
		V = e
		W = o
		X = t
		Y = u
		Z = k
		aa = at
		goto b
	}
	w = bi
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	x = base.B2i32(au == 0)
	h = au
	goto z
A:
	if x != 0 {
		aF = x
		aG = e
		aH = o
		aI = k
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bm = base.B2i32(y < h)
	if y < h {
		C = bm
		D = e
		E = y
		F = k
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bn&32 != 0 {
		goto L
	}
	P = r
M:
	av = P + y
	z = P
	g = av - h
	l = av
	goto B
L:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	P = bo
	goto M
C:
	m.StepsLeft = b - 1
	bq = Fn7109(m, w, z, g, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		U = z
		V = e
		W = g
		X = h
		Y = w
		Z = l
		aa = 2
		goto b
	}
	A = bq
	goto D
E:
	bt = base.B2i32(A != g)
	if A != g {
		C = bt
		D = e
		E = g
		F = l
		goto a
	}
	aw = e + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ay = base.B2i32(ax&32 == 0)
	if ax&32 == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = bu
O:
	if h != 0 {
		goto P
	}
Q:
	B = 0
R:
	if B != 0 {
		C = B
		D = ay
		E = g
		F = l
		goto a
	}
	aD = B
	aE = ay
	goto F
N:
	az = aw
	goto O
P:
	Q = g
	R = az
	aA = h
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = bv - bw
	if aB != 0 {
		B = aB
		goto R
	}
	S = 1
	aC = aA - S
	if aC != 0 {
		Q = Q + S
		R = R + S
		aA = aC
		goto S
	}
	goto Q
H:
	T = 6
	goto c
I:
	aJ = I - 1
	if aJ != 0 {
		I = aJ
		s = s + 4
		an = C
		ao = D
		o = E
		t = h
		u = w
		k = F
		goto m
	}
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return T
}
func Fn8057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, I, d, g int32
	var h, J, K, ao, ap, aq, ar, as, at, au, i, av, aw, L, N, w int32
	var l, n, ax, ay, O, az, P, Q, C, e, x, aA, y, D, E, aB int32
	var R, aC, aD, S, aE, T, aF, c, aG, F, z, U, G, aH, o, A int32
	var aI, V, aJ, aK, B, aL, aM, W, X, Y, aN, p, q, r, aO, aP int32
	var aQ, Z, aa, ab, aR, aS, H, aT, aU, aV, s, t, u, v, aW, aX int32
	var aY, aZ, a0, a1, j, a2, a3, a4 int32
	var ac, a5 int64
	k = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	I = l0
	d = l1
	g = k
	h = k
	J = k
	K = k
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	i = k
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	w = I
	l = J
	n = K
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	C = w
	e = g
	x = h
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	E = C
l:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(i == R) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	S = E
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	o = S
	A = x
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK != 0 {
		goto u
	}
	B = o + 44
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	W = B
	X = e
	Y = A
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	p = W
	q = X
	r = Y
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	Z = p
	aa = q
	ab = r
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = Z
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = ai
	d = aj
	g = an
	h = ak
	J = al
	K = am
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	i = au
	goto f
g:
	aw = m.G0
	L = aw - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	w = N & 131072
	l = L
	n = N
	goto h
i:
	if w != 0 {
		W = w
		X = g
		Y = h
		goto y
	}
	ay = base.B2i32(d == 0)
	if d == 0 {
		p = ay
		q = g
		r = h
		goto b
	}
	O = d & 3
	if O != 0 {
		p = O
		q = g
		r = h
		goto b
	}
	az = base.B2i32(n&31 != 12)
	if n&31 != 12 {
		p = az
		q = g
		r = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	C = Q
	e = Q
	x = P
	goto j
k:
	y = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18085280 {
		S = y
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if D != 0 {
		y = D
		goto J
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, e, 18085280)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		s = E
		t = e
		u = x
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = d + 20
	if x&1 == 0 {
		goto K
	}
	c = T
L:
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = *(*int64)(unsafe.Add(a, uint32(aG+192)))
	F = c + 8
	a5 = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != a5 {
		goto M
	}
	G = F
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aH == 0 {
		Z = c
		aa = e
		ab = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n | 131072
	o = c
	A = G
	goto r
K:
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	c = aF
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(F))) = ac
	z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = z
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = U
	*(*int32)(unsafe.Add(a, uint32(c+40))) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	G = z
	goto N
s:
	m.StepsLeft = b - 1
	Fn8044(m, o, 2147483647)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		s = o
		t = e
		u = A
		v = V
		goto a
	}
	goto t
u:
	B = o
	goto v
w:
	m.StepsLeft = b - 1
	Fn8044(m, B, 2147483647)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = B
		t = e
		u = A
		v = 2
		goto a
	}
	goto x
z:
	m.G0 = l + 16
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16867768)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = p
		t = q
		u = r
		v = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16895963, l)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = H
		t = aa
		u = ab
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, s, af, ag, ah, e, D, E, ai, aj, ak int32
	var al, am, an, ao, h, ap, aq, ar, i, j, as, F, at, au, k, av int32
	var aw, ax, G, l, H, I, ay, az, aA, aB, aC, aD, t, aE, aF, aG int32
	var c, g, J, aH, aI, aJ, aK, aL, aM, aN, u, aO, f, aP, aQ, K int32
	var L, N, n, o, aR, v, O, aS, P, aT, aU, aV, Q, aW, w, aX int32
	var aY, R, p, q, aZ, S, a0, a1, T, U, V, a2, a3, a4, a5, a6 int32
	var a7, x, a8, a9, ba, W, X, bb, r, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, y, bl, bm, bn, bo, bp, bq, br, bs, Y, bt, bu, bv, bw int32
	var bx, by, bz, Z, bA, bB, bC, bD, bE, bF, bG, bH, z, A, B, bI int32
	var bJ, bK, bL, bM, bN, C, bO, bP, bQ int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	e = l0
	D = d
	E = d
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	h = d
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	i = D
	j = E
k:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(h == F) != 0 {
		goto l
	}
	k = i
m:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	G = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	l = G
	H = base.B2i32(G == 2)
o:
	if H != 0 {
		goto p
	}
	I = 1
q:
	if I == 0 {
		goto c
	}
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	r = l
s:
	bc = m.G1
	if base.B2i32(bc == 0)&base.B2i32(r == 2) != 0 {
		goto c
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
c:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = af
	D = ah
	E = ag
	goto g
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	m.StepsLeft = b
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	i = ar
	j = aq
	goto k
l:
	m.StepsLeft = b - 1
	at = m.T0[j].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		z = e
		A = i
		B = 0
		goto a
	}
	k = at
	goto m
n:
	l = e
	H = j
	goto o
p:
	I = av
	goto q
r:
	az = m.G1
	if az == 2 {
		goto x
	}
	c = l
	g = d
	J = d
y:
	aH = m.G1
	if aH == 2 {
		goto z
	}
	u = d
A:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	f = base.B2i32(c == 0)
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	N = d
	n = g
	o = f
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
G:
	aS = m.G1
	P = 0
	if base.B2i32(aS == P)|base.B2i32(u == P) != 0 {
		goto H
	}
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
	p = n
	q = o
b:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(u == 1) != 0 {
		goto M
	}
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	bb = m.G1
	if bb == X {
		z = l
		A = k
		B = X
		goto a
	}
	r = W
	goto s
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = aE
	g = aG
	J = aF
	goto y
e:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	W = 0
	goto d
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	u = aN
	goto A
B:
	f = J
	goto C
D:
	if f != 0 {
		p = g
		q = f
		goto b
	}
	if c&3 != 0 {
		p = g
		q = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		p = g
		q = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	N = L
	n = K
	o = L
	goto E
F:
	v = N
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18081052 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if O != 0 {
		v = O
		goto P
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18081052)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		T = n
		U = o
		V = 0
		goto e
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Q = c + 20
	if n&1 == 0 {
		goto Q
	}
	w = Q
R:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if aX == 1 {
		goto S
	}
	R = 2
T:
	W = R
	goto d
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = aW
	goto R
S:
	aY = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = aY
	goto T
M:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796625)
	a = m.M
	b = m.StepsLeft
	S = 1
	a0 = m.G1
	if a0 == S {
		T = p
		U = q
		V = S
		goto e
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	be = m.G1
	if be == 2 {
		goto U
	}
	y = r
V:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto W
	}
	Y = 0
X:
	if base.B2i32(bl == 0)|base.B2i32(Y == 0) != 0 {
		goto Y
	}
Z:
	bu = m.G1
	if bu == 0 {
		goto aa
	}
ab:
	bF = m.G1
	if bF == 1 {
		z = r
		A = k
		B = 2
		goto a
	}
	goto u
U:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	y = bk
	goto V
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + Z
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + Z
	goto ab
W:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Y = bs
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4134(m, y, 6, 10)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ac
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return k
}
func Fn8219(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, ah, b, H, p, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, k, f, ar, K, d, C int32
	var as, at, u, au, L, N, av, aw, v, ax, ay, O, az, l, aA, P int32
	var w, aB, aC, aD, x, aE, Q, R, S, q, aF, T, U, D, aG, aH int32
	var aI, E, aJ, y, r, aK, aL, V, aM, aN, z, aO, aP, aQ, W, X int32
	var F, aR, Y, n, o, aS, aT, A, aU, aV, aW, G, aX, g, h, i int32
	var j, aY, aZ, a0, a1, a2, a3, B, a4, a5, a6 int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	b = l0
	H = s
	p = s
	I = s
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = s
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = H
	f = I
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	d = k
	C = p
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	u = C
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(e == L) != 0 {
		goto o
	}
	v = u
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	l = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	w = l
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	x = d
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	R = x
x:
	S = R
	q = w
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	D = S
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	E = D
C:
	aJ = m.G1
	if aJ == 0 {
		X = q
		F = E >> 1
		goto D
	}
	y = E
	r = q
c:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	z = y
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	W = z
J:
	X = r
	F = W
D:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)&base.B2i32(F < Y) != 0 {
		G = b
		goto d
	}
	n = F
	o = X
b:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	A = b
L:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	G = A
d:
	aX = m.G1
	if aX == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = ae
	H = ah
	p = af
	I = ag
	goto f
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = c
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 32
	m.G0 = J
	k = base.B2i32(b&1 == 0)
	f = J
	goto j
k:
	if k != 0 {
		K = int32(uint32(b&2) >> 1)
		d = K | base.B2i32(b == 0)
		C = K
		goto l
	}
	if b < -172799 {
		n = k
		o = p
		goto b
	}
	if b == -172799 {
		n = k
		o = p
		goto b
	}
	if 172801 <= b {
		n = k
		o = p
		goto b
	}
	G = b
	goto d
m:
	if d == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -172799
	u = f + 16
	goto n
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&31 == 10 {
		w = C
		goto t
	}
	goto R
o:
	N = 1
	m.StepsLeft = c - 1
	av = Fn8625(m, b, 135, N, u)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == N {
		g = b
		h = d
		i = u
		j = 0
		goto a
	}
	v = av
	goto p
q:
	m.StepsLeft = c - 1
	ay = Fn3263(m, v, b, -172799)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		g = b
		h = d
		i = v
		j = O
		goto a
	}
	l = ay
	goto r
s:
	if l <= 0 {
		n = d
		o = l
		goto b
	}
	P = base.B2i32(d == 0)
	if d == 0 {
		S = P
		q = l
		goto y
	}
	y = P
	r = l
	goto c
u:
	m.StepsLeft = c - 1
	aC = Fn3303(m, b, -172799)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = b
		h = d
		i = w
		j = 2
		goto a
	}
	x = aC
	goto v
w:
	Q = base.B2i32(x < 2)
	if x < 2 {
		n = Q
		o = w
		goto b
	}
	R = Q
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		y = U
		r = q
		goto c
	}
	D = U
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn3303(m, b, 172801)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = b
		h = D
		i = q
		j = 3
		goto a
	}
	E = aH
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 172801
	goto F
G:
	V = 1
	m.StepsLeft = c - 1
	aM = Fn8625(m, b, 135, V, f)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == V {
		g = b
		h = y
		i = r
		j = 4
		goto a
	}
	z = aM
	goto H
I:
	m.StepsLeft = c - 1
	aP = Fn3263(m, z, b, 172801)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = b
		h = z
		i = r
		j = 5
		goto a
	}
	W = aP
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	A = aT
	goto L
M:
	m.StepsLeft = c - 1
	Fn3993(m, A, 16884081, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = f + 32
	m.StepsLeft = c
	return G
}
func Fn8244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bk, bl, bm, bn, bo, t, bp, bq, br, bs, bt, d, h, aH, u int32
	var v, bu, bv, bw, bx, by, bz, bA, e, bB, bC, Y, aI, bD, aJ, bE int32
	var bF, ai, bG, w, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP, bQ, f int32
	var y, z, aK, aL, bR, bS, bT, bU, bV, bW, bX, Z, bY, bZ, aM, q int32
	var A, b0, b1, aN, aO, aj, B, C, b2, aa, ak, al, b3, aP, b4, b5 int32
	var aQ, b6, aR, b7, ab, b8, D, E, F, b9, aS, ca, cb, aT, aU, aV int32
	var cc, cd, ce, am, cf, cg, ch, an, ao, ap, aq, ci, cj, ck, cl, cm int32
	var cn, G, co, cp, cq, aW, aX, cr, i, cs, H, ct, cu, cv, cw, cx int32
	var I, cy, cz, cA, cB, cC, g, J, K, aY, aZ, cD, cE, cF, cG, cH int32
	var cI, cJ, ac, cK, cL, a0, r, L, cM, cN, a1, a2, ar, N, O, cO int32
	var ad, as, at, cP, a3, cQ, cR, a4, cS, a5, cT, ae, cU, P, Q, R int32
	var cV, a6, cW, cX, a7, a8, a9, cY, cZ, c0, au, c1, c2, c3, av, aw int32
	var ax, ay, c4, c5, c6, c7, c8, c9, S, da, db, dc, ba, dd, c, de int32
	var bb, s, p, df, dg, dh, di, bc, bd, be, bf, T, af, dj, az, aA int32
	var dk, dl, aB, dm, bg, U, ag, dn, aC, aD, do, dp, aE, dq, bh, V int32
	var ah, dr, ds, dt, du, aF, aG, dv, dw, dx, j, k, l, n, o, dy int32
	var dz, dA, dB, dC, dD, W, dE, dF, dG int32
	var bi, bj, dH, dI int64
	X = 0
	bk = m.G1
	if bk == 2 {
		goto m
	}
	d = l0
	h = l1
	aH = X
	u = X
	v = X
n:
	bu = m.G1
	if bu == 2 {
		goto o
	}
	e = X
p:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto q
	}
	Y = base.B2i32(d == h)
r:
	if Y != 0 {
		goto s
	}
	aI = 1
t:
	if aI == 0 {
		goto b
	}
	bD = m.G1
	aJ = 0
	if base.B2i32(bD == aJ)|base.B2i32(e == aJ) != 0 {
		goto u
	}
	ai = Y
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	i = ai
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	c = h
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	s = u
	p = v
B:
	df = m.G1
	if df == 0 {
		goto C
	}
D:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
c:
	di = m.G1
	if di == 0 {
		goto F
	}
	T = i
	af = s
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	aA = af
I:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	aB = aA
i:
	dm = m.G1
	if dm == 0 {
		goto L
	}
	U = T
	ag = aB
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aD = ag
O:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	aE = aD
j:
	dq = m.G1
	if dq == 0 {
		goto R
	}
	V = U
	ah = aE
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
d:
	du = m.G1
	if du == 0 {
		goto W
	}
	aG = c
X:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
b:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bp
	h = bt
	aH = bq
	u = br
	v = bs
	goto n
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = o
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = n
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	m.StepsLeft = b
	return 0
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto p
q:
	Y = aH
	goto r
s:
	aI = bB
	goto t
u:
	m.StepsLeft = b - 1
	bE = Fn6070(m, d, h)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = h
		k = Y
		l = u
		n = v
		o = 0
		goto a
	}
	ai = bE
	goto v
w:
	w = 0
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	f = h
	y = w
	z = w
	aK = w
	aL = w
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	Z = w
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	q = aK
	A = aL
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	aj = y
	B = z
	C = q
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	al = aj
aj:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(Z == aP) != 0 {
		goto ak
	}
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	aQ = al
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	D = aQ
	E = B
	F = C
e:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Z == 1) != 0 {
		goto ap
	}
aq:
	cb = m.G1
	if cb == 0 {
		goto ar
	}
	aT = D
	aU = E
	aV = F
as:
	cc = m.G1
	if cc == 0 {
		goto at
	}
	am = aT
au:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Z == 2) != 0 {
		goto av
	}
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = 1
	cr = m.G1
	if cr == aX {
		j = h
		k = ai
		l = u
		n = v
		o = aX
		goto a
	}
	i = aW
	goto x
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = bM
	y = bN
	z = bQ
	aK = bO
	aL = bP
	goto ab
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aq
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ao
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aW = 0
	goto k
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = bX
	goto ad
ae:
	bZ = m.G0
	aM = bZ - 16
	m.G0 = aM
	q = base.B2i32(f == 0)
	A = aM
	goto af
ag:
	if q != 0 {
		D = y
		E = z
		F = q
		goto e
	}
	if f&3 != 0 {
		D = y
		E = z
		F = q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1&31 != 12 {
		D = y
		E = z
		F = q
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aO = aN & -2
	aj = aO
	B = aN
	C = aO
	goto ah
ai:
	aa = aj
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 18085776 {
		aQ = aa
		goto an
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if ak != 0 {
		aa = ak
		goto ay
	}
	al = ak
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4019(m, C, 18085776)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		an = al
		ao = B
		ap = C
		aq = 0
		goto f
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aR = f + 20
	if B&1 == 0 {
		goto az
	}
	ab = aR
aA:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+28))))
	if b8&14336 == 6144 {
		aT = ab
		aU = B
		aV = C
		goto as
	}
	m.G0 = A + 16
	aW = ab
	goto k
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ab = b7
	goto aA
ap:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16877298)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ca = m.G1
	if ca == aS {
		an = D
		ao = E
		ap = F
		aq = aS
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cd = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	ce = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A))) = ce
	am = cd
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16996176, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		an = am
		ao = aU
		ap = aV
		aq = 2
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	H = 0
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	g = d
	J = H
	K = H
	aY = H
	aZ = H
aC:
	cD = m.G1
	if cD == 2 {
		goto aD
	}
	ac = H
aE:
	cK = m.G1
	if cK == 0 {
		goto aF
	}
	r = aY
	L = aZ
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	ar = J
	N = K
	O = r
aI:
	cO = m.G1
	if cO == 0 {
		goto aJ
	}
	at = ar
aK:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(ac == a3) != 0 {
		goto aL
	}
aM:
	cR = m.G1
	if cR == 0 {
		goto aN
	}
	a4 = at
aO:
	cS = m.G1
	if cS == 0 {
		goto aP
	}
	P = a4
	Q = N
	R = O
g:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ac == 1) != 0 {
		goto aQ
	}
aR:
	cX = m.G1
	if cX == 0 {
		goto aS
	}
	a7 = P
	a8 = Q
	a9 = R
aT:
	cY = m.G1
	if cY == 0 {
		goto aU
	}
	au = a7
aV:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ac == 2) != 0 {
		goto aW
	}
aX:
	c3 = m.G1
	if c3 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dd = m.G1
	if dd == 1 {
		j = h
		k = i
		l = u
		n = v
		o = 2
		goto a
	}
	c = ba
	goto z
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	g = cy
	J = cz
	K = cC
	aY = cA
	aZ = cB
	goto aC
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ay
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aw
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	ba = 0
	goto l
aD:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ac = cJ
	goto aE
aF:
	cL = m.G0
	a0 = cL - 16
	m.G0 = a0
	r = base.B2i32(g == 0)
	L = a0
	goto aG
aH:
	if r != 0 {
		P = J
		Q = K
		R = r
		goto g
	}
	if g&3 != 0 {
		P = J
		Q = K
		R = r
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if cN&31 != 12 {
		P = J
		Q = K
		R = r
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a2 = a1 & -2
	ar = a2
	N = a1
	O = a2
	goto aI
aJ:
	ad = ar
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18085776 {
		a4 = ad
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if as != 0 {
		ad = as
		goto aZ
	}
	at = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4019(m, O, 18085776)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		av = at
		aw = N
		ax = O
		ay = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	a5 = g + 20
	if N&1 == 0 {
		goto a0
	}
	ae = a5
a1:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if cU&14336 != 6144 {
		a7 = ae
		a8 = N
		a9 = O
		goto aT
	}
	m.G0 = L + 16
	ba = ae
	goto l
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	ae = cT
	goto a1
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, g, 16877298)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cW = m.G1
	if cW == a6 {
		av = P
		aw = Q
		ax = R
		ay = a6
		goto h
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cZ = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	c0 = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c0
	au = cZ
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16996195, L)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		av = au
		aw = a8
		ax = a9
		ay = 2
		goto h
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bi = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	bb = base.I32_wrap_i64(bi)
	s = bb
	p = bb & 1
	goto B
C:
	if p != 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	if s&2 != 0 {
		goto c
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4467(m, d, s)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = c
		k = i
		l = s
		n = p
		o = 3
		goto a
	}
	goto c
F:
	bc = 8
	bj = *(*int64)(unsafe.Add(a, uint32(i+bc)))
	bd = 16
	dH = *(*int64)(unsafe.Add(a, uint32(i+bd)))
	be = 24
	dI = *(*int64)(unsafe.Add(a, uint32(i+be)))
	*(*int64)(unsafe.Add(a, uint32(c+be))) = dI
	*(*int64)(unsafe.Add(a, uint32(c+bd))) = dH
	*(*int64)(unsafe.Add(a, uint32(c+bc))) = bj
	bf = base.I32_wrap_i64(bj)
	T = bf
	af = base.B2i32(bf == 0)
	goto G
H:
	if af != 0 {
		aB = af
		goto i
	}
	az = T & 3
	if az != 0 {
		aB = az
		goto i
	}
	aA = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn4467(m, d, T)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = c
		k = T
		l = aA
		n = p
		o = 4
		goto a
	}
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = bg
	ag = base.B2i32(bg == 0)
	goto M
N:
	if ag != 0 {
		aE = ag
		goto j
	}
	aC = U & 3
	if aC != 0 {
		aE = aC
		goto j
	}
	aD = aC
	goto O
P:
	m.StepsLeft = b - 1
	Fn4467(m, d, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = c
		k = U
		l = aD
		n = p
		o = 5
		goto a
	}
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = bh
	ah = base.B2i32(bh == 0)
	goto S
T:
	if ah != 0 {
		goto d
	}
	if V&3 != 0 {
		goto d
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4467(m, d, V)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = c
		k = V
		l = ah
		n = p
		o = 6
		goto a
	}
	goto d
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aF == 0 {
		goto b
	}
	if aF&3 != 0 {
		goto b
	}
	aG = aF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4467(m, d, aG)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = aG
		k = V
		l = ah
		n = p
		o = 7
		goto a
	}
	goto b
Z:
	m.StepsLeft = b
	return d
}
func Fn8571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, f, z int32
	var ah, T, A, B, ai, aY, aZ, a0, a1, a2, a3, a4, i, a5, a6, aj int32
	var C, o, a7, p, a8, ak, al, a9, ba, U, bb, am, an, V, bc, bd int32
	var ao, be, D, bf, bg, ap, c, W, E, q, j, bh, bi, bj, X, bk int32
	var bl, F, bm, Y, Z, aq, ar, aa, k, bn, ab, bo, bp, bq, br, bs int32
	var as, bt, bu, at, au, bv, bw, bx, by, bz, bA, bB, av, bC, bD, aw int32
	var bE, G, H, bF, bG, ax, I, bH, ay, bI, bJ, az, ac, bK, bL, bM int32
	var bN, bO, bP, bQ, aA, bR, bS, bT, aB, bU, d, bV, bW, aC, bX, aD int32
	var l, J, bY, K, bZ, b0, L, r, s, b1, b2, b3, N, b4, aE, b5 int32
	var aF, aG, n, O, P, Q, aH, b6, aI, R, ad, ae, af, ag, b7, aJ int32
	var aK, b8, aL, S, b9, t, u, v, w, x, y, ca, cb, cc, cd, ce int32
	var cf, g, cg, ch, ci int32
	h = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = l0
	z = l1
	ah = h
	T = h
	A = h
	B = h
	ai = h
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	i = h
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	C = ah
	o = ai
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	p = C
o:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(i == ak) != 0 {
		goto p
	}
	U = T
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	V = U
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	D = f
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	ap = V
w:
	c = D
	W = p
	E = ap
	q = A
	j = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	X = W
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	F = X
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	aa = F
	k = E
D:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	d = q
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	l = aa
	J = j
H:
	bY = m.G1
	if bY == 0 {
		goto I
	}
	L = k
	r = d
	s = J
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	N = L
L:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	aF = l
	aG = N
N:
	n = aF
	O = aG
	P = r
	Q = s
b:
	if n != 0 {
		goto O
	}
	aH = c + 16
P:
	b6 = m.G1
	if b6 != 0 {
		goto Q
	}
	aI = aH
R:
	R = n
	ad = O
	ae = P
	af = Q
	ag = aI
d:
	b7 = m.G1
	if b7 == 0 {
		goto S
	}
T:
	aK = R
U:
	b8 = m.G1
	if b8 != 0 {
		goto V
	}
	aL = 0
W:
	S = aL
c:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aR
	z = aX
	ah = aS
	T = aT
	A = aU
	B = aV
	ai = aW
	goto i
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	i = a4
	goto k
l:
	a6 = m.G0
	aj = a6 - 16
	m.G0 = aj
	C = base.B2i32(f == 0)
	o = aj
	goto m
n:
	if C != 0 {
		aK = C
		goto U
	}
	p = 0
	goto o
p:
	al = 0
	m.StepsLeft = b - 1
	a9 = Fn8566(m, f, z, al)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		t = f
		u = p
		v = T
		w = A
		x = B
		y = al
		goto a
	}
	U = a9
	goto q
r:
	am = 0
	an = base.B2i32(U == am)
	if an != am {
		V = an
		goto s
	}
	S = 6
	goto c
t:
	m.StepsLeft = b - 1
	bd = Fn8567(m, f)
	a = m.M
	b = m.StepsLeft
	ao = 1
	be = m.G1
	if be == ao {
		t = f
		u = p
		v = V
		w = A
		x = B
		y = ao
		goto a
	}
	D = bd
	goto u
v:
	bg = base.B2i32(D == 0)
	if D == 0 {
		S = p
		goto c
	}
	ap = bg
	goto w
y:
	m.StepsLeft = b - 1
	bi = Fn8566(m, c, z, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		t = c
		u = W
		v = E
		w = q
		x = j
		y = 2
		goto a
	}
	X = bi
	goto z
A:
	if X == 0 {
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		F = base.B2i32(bl&1 == 0)
		goto B
	}
	S = 6
	goto c
C:
	if F == 0 {
		goto Y
	}
	aq = F
	ar = E
Z:
	R = aq
	ad = ar
	ae = q
	af = j
	ag = c + 16
	goto d
aa:
	aa = Z
	k = Y
	goto D
Y:
	Y = c + 96
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		goto aa
	}
	aq = Z
	ar = Y
	goto Z
E:
	ab = 0
	bo = m.G1
	if bo == 2 {
		goto ab
	}
	at = ab
	au = ab
ac:
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	av = ab
ae:
	bC = m.G1
	if bC == 0 {
		goto af
	}
	G = at
	H = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	I = G
ai:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(av == ay) != 0 {
		goto aj
	}
	az = I
ak:
	ac = az
e:
	bK = m.G1
	if bK == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		t = c
		u = aa
		v = k
		w = q
		x = j
		y = 3
		goto a
	}
	d = aB
	goto F
ab:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = bt
	au = bu
	goto ac
am:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = H
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	aB = 0
	goto f
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	av = bB
	goto ae
af:
	bD = m.G0
	aw = bD - 16
	m.G0 = aw
	bE = *(*int32)(unsafe.Add(a, _consts[47]))
	G = bE
	H = aw
	goto ag
ah:
	if G == 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, _consts[48]))
	if bG == 0 {
		ac = G
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	I = ax
	goto ai
an:
	ac = 18709248
	goto e
aj:
	m.StepsLeft = b - 1
	bI = Fn8865(m, I)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto am
	}
	az = bI
	goto ak
al:
	m.G0 = H + 16
	aB = ac
	goto f
G:
	if d == 0 {
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bW != 0 {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if aC == 0 {
		R = aC
		ad = k
		ae = d
		af = j
		ag = c + 16
		goto d
	}
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aD = 0
	l = aD
	J = base.B2i32(bX&1 == aD)
	goto H
I:
	if J != 0 {
		n = l
		O = k
		P = d
		Q = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	bZ = base.B2i32(K == 0)
	if K == 0 {
		n = l
		O = K
		P = d
		Q = bZ
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K
	r = b0
	s = o + 12
	goto J
K:
	m.StepsLeft = b - 1
	b2 = Fn7464(m, L, r, s)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = c
		u = l
		v = L
		w = r
		x = s
		y = 4
		goto a
	}
	N = b2
	goto L
M:
	aE = base.B2i32(N == 0)
	if N == 0 {
		n = l
		O = aE
		P = r
		Q = s
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = b5
	aG = aE
	goto N
O:
	aH = n
	goto P
Q:
	aI = c
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aJ != 0 {
		c = aJ
		W = R
		E = ad
		q = ae
		j = af
		goto x
	}
	goto T
V:
	aL = aK
	goto W
X:
	m.G0 = o + 16
	m.StepsLeft = b
	return S
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, au int32
	var av, h, k, p, f, u, v, l, R, S, T, aw, ax, ay, az, aA int32
	var aB, aC, q, aD, U, V, W, X, aE, aF, i, w, n, Y, aG, x int32
	var y, z, A, B, g, C, D, aH, Z, aI, aJ, aK, aL, aM, E, aN int32
	var aO, aP, F, G, H, aQ, aR, aS, aT, aU, aV, aW, aa, aX, r, aY int32
	var ab, aZ, a0, ac, a1, a2, a3, a4, a5, a6, a7, I, a8, a9, ba, ad int32
	var bb, c, bc, s, bd, be, ae, bf, bg, J, K, bh, bi, bj, bk, bl int32
	var bm, bn, bo, o, af, t, ag, bp, L, N, O, P, Q, bq, br, bs int32
	var bt, bu, bv, e, bw, bx, by int32
	j = 0
	ah = m.G1
	if ah == 2 {
		goto h
	}
	h = l0
	k = l1
	p = l2
	f = l3
	u = l4
	v = l5
	l = j
	R = j
	S = j
	T = j
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	q = j
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	B = l
	g = R
	C = S
	D = T
m:
	aH = m.G1
	Z = 0
	if base.B2i32(aH == Z)|base.B2i32(q == Z) != 0 {
		goto n
	}
	c = B
o:
	bc = m.G1
	if bc != 0 {
		goto p
	}
	s = base.B2i32(g == 0)
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
s:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
a:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	J = k
	K = g
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
z:
	bk = m.G1
	if bk == 0 {
		goto b
	}
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
b:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 40
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+32))
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = am
	k = av
	p = an
	f = ao
	u = ap
	v = aq
	l = as
	R = ar
	S = at
	T = au
	goto i
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 40
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = aC
	goto k
l:
	U = 1
	V = 2
	if uint32(f) < uint32(V) {
		y = l
		z = U
		A = V
		goto d
	}
	W = 2
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if X == W {
		y = l
		z = U
		A = W
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aE&16 != 0 {
		x = l
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	i = aF
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = i | 1048576
	if w == i {
		x = w
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == n {
		goto E
	}
	Y = n
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	aG = base.B2i32(i != n)
	if i != n {
		i = n
		goto D
	}
	x = aG
e:
	y = x
	z = 0
	A = X
d:
	B = y
	g = A
	C = p << 3
	D = z
	goto m
E:
	Y = w
	goto F
n:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	F = 1
	G = g
	H = 20
H:
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	aa = 0
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	r = F
L:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(aa == ab) != 0 {
		goto M
	}
	ac = r
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = m.G1
	if bb == 1 {
		L = k
		N = p
		O = B
		P = g
		Q = 0
		goto c
	}
	c = ad
	goto o
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	aO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = aN
	G = aO
	H = aP
	goto H
P:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	ad = 0
	goto f
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aa = aW
	goto J
K:
	r = F<<12 | 0 | 26
	goto L
M:
	m.StepsLeft = b - 1
	aZ = Fn4463(m, G, r, H)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto P
	}
	ac = aZ
	goto N
O:
	ad = ac
	goto f
p:
	s = p
	goto q
r:
	if s != 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bf = m.G1
	if bf == ae {
		L = k
		N = s
		O = c
		P = g
		Q = ae
		goto c
	}
	goto a
u:
	J = base.B2i32(h == 0)
	K = k | C
	goto v
w:
	if J != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	if h&3 != 0 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn4467(m, c, h)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		L = J
		N = s
		O = c
		P = K
		Q = 2
		goto c
	}
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	goto b
C:
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	if u != 0 {
		goto Q
	}
R:
	if D != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bo
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = o | 1048576
	if o == af {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == o {
		goto T
	}
	ag = t
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if o != t {
		o = t
		goto S
	}
g:
	if v != 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return c
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn | 524288
	goto R
T:
	ag = af
	goto U
V:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp | 2097152
	goto W
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aX, aY, aZ, a0, a1, G, a2, a3, a4, s, H, I, a5, a6, a7 int32
	var a8, a9, ba, bb, J, bc, ak, bd, be, bf, bg, bh, t, bi, bj, bk int32
	var bl, f, K, al, g, bm, bn, bo, bp, bq, br, bs, d, bt, bu, h int32
	var u, i, bv, am, v, bw, bx, by, bz, bA, j, bB, bC, bD, bE, bF int32
	var L, w, an, N, ao, bG, bH, bI, bJ, bK, bL, bM, O, bN, ap, P int32
	var Q, R, bO, aq, bP, bQ, e, bR, ar, bS, bT, as, S, bU, at, bV int32
	var bW, au, av, aw, bX, bY, bZ, b0, b1, b2, k, b3, b4, b5, ax, b6 int32
	var c, b7, x, b8, l, b9, ay, ca, T, cb, cc, U, cd, V, ce, cf int32
	var az, cg, ch, ci, cj, ck, y, cl, cm, cn, co, W, X, n, aA, cp int32
	var cq, cr, cs, ct, cu, cv, aB, cw, cx, Y, Z, cy, aC, cz, cA, aD int32
	var cB, cC, cD, cE, cF, cG, cH, z, cI, cJ, cK, aE, cL, aF, A, cM int32
	var aG, cN, cO, aH, cP, cQ, aa, cR, aI, cS, cT, cU, cV, cW, ab, cX int32
	var cY, cZ, ac, ad, aJ, c0, c1, c2, c3, c4, c5, c6, ae, c7, c8, o int32
	var c9, B, C, da, aK, db, dc, aL, dd, D, de, af, df, dg, aM, dh int32
	var aN, aO, di, dj, dk, dl, dm, dn, ag, do, dp, dq, aP, dr, aQ, ds int32
	var p, q, r, dt, du, dv, dw, dx, dy, E, dz, dA, dB, aR, dC, ah int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, ai, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, aS, dT, dU, dV, dW, dX, dY, dZ, aT, d0, d1, d2, d3, d4, aU int32
	var d5, d6, aV, aW, d7, d8, d9, ea, eb, ec, aj, ed, ee, ef int32
	F = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	s = l0
	H = l1
	I = l2
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	J = F
m:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(J == ak) != 0 {
		goto n
	}
	ah = s
o:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(J == 1) != 0 {
		goto p
	}
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
	m.StepsLeft = b
	return
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	s = a2
	H = a3
	I = a4
	goto k
b:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aW
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = I
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	m.StepsLeft = b
	return
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	J = bb
	goto m
n:
	bd = m.G1
	if bd == 2 {
		goto s
	}
	f = H
	K = s
	al = F
	g = I
t:
	bm = m.G1
	if bm == 2 {
		goto u
	}
	d = F
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	u = K
	i = al
x:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(d == am) != 0 {
		goto y
	}
	c = u
z:
	b7 = m.G1
	if b7 != 0 {
		goto A
	}
	x = base.B2i32(f == g)
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	l = x
D:
	b9 = m.G1
	if l != 0 {
		goto E
	}
	ay = 1
F:
	if ay != 0 {
		goto G
	}
	V = l
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	aF = V
L:
	A = aF
c:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	aH = A
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	aa = aH
P:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	aQ = c
R:
	ds = m.G1
	if ds == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dC = m.G1
	if dC == 1 {
		aV = s
		aW = 0
		goto b
	}
	ah = aR
	goto o
s:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = bl
	K = bi
	al = bk
	g = bj
	goto t
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	aR = 0
	goto d
u:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	d = bs
	goto v
w:
	bu = m.G0
	h = bu - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	u = h + 16
	i = h
	goto x
y:
	v = 0
	bw = m.G1
	if bw == 2 {
		goto T
	}
	L = 16906031
	w = u
	an = v
	N = v
	ao = v
U:
	bG = m.G1
	if bG == 2 {
		goto V
	}
	O = v
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	Q = an
	R = ao
Y:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(O == aq) != 0 {
		goto Z
	}
	e = Q
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	S = N
ac:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(O == 1) != 0 {
		goto ad
	}
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		p = f
		q = u
		r = 0
		goto a
	}
	c = ax
	goto z
T:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = bB
	w = bF
	an = bC
	N = bD
	ao = bE
	goto U
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	ax = 0
	goto e
V:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	O = bM
	goto W
X:
	ap = m.G0
	P = ap - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = w
	Q = ap
	R = P
	goto Y
Z:
	m.StepsLeft = b - 1
	bP = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		au = Q
		av = N
		aw = 0
		goto f
	}
	e = bP
	goto aa
ab:
	ar = e + 16
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bS&32 != 0 {
		goto ag
	}
	as = ar
ah:
	S = as
	goto ac
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bT
	goto ah
ad:
	m.StepsLeft = b - 1
	Fn7445(m, e, S, L, w)
	a = m.M
	b = m.StepsLeft
	at = 1
	bV = m.G1
	if bV == at {
		au = e
		av = S
		aw = at
		goto f
	}
	goto ae
af:
	m.G0 = R + 16
	ax = e
	goto e
A:
	x = f
	goto B
C:
	if x != 0 {
		A = x
		goto c
	}
	l = base.B2i32(g != -1)
	goto D
E:
	ay = b9
	goto F
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 1) != 0 {
		goto ai
	}
	U = l
aj:
	cd = m.G1
	if cd == 0 {
		A = U
		goto c
	}
	V = U
	goto H
ai:
	T = 1
	m.StepsLeft = b - 1
	cb = Fn7565(m, c, 16958746, T)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == T {
		p = l
		q = c
		r = T
		goto a
	}
	U = cb
	goto aj
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto J
K:
	az = 0
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	W = c
	X = 16904827
	n = i
	aA = az
al:
	cp = m.G1
	if cp == 2 {
		goto am
	}
	aB = az
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	Z = aA
ap:
	cy = m.G1
	aC = 0
	if base.B2i32(cy == aC)|base.B2i32(aB == aC) != 0 {
		goto aq
	}
	aD = n
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cL = m.G1
	if cL == 1 {
		p = V
		q = c
		r = 2
		goto a
	}
	aF = aE
	goto L
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	co = *(*int32)(unsafe.Add(a, uint32(y)+12))
	W = cl
	X = cm
	n = cn
	aA = co
	goto al
at:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aE = 0
	goto g
am:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aB = cv
	goto an
ao:
	cx = m.G0
	Y = cx - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	Z = Y
	goto ap
aq:
	m.StepsLeft = b - 1
	cz = Fn7440(m, W, X, n)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto at
	}
	aD = cz
	goto ar
as:
	m.G0 = Z + 16
	aE = aD
	goto g
M:
	aG = 1
	m.StepsLeft = b - 1
	cN = Fn7565(m, c, 16976825, aG)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aG {
		p = A
		q = c
		r = 3
		goto a
	}
	aH = cN
	goto N
O:
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = cQ
	goto P
Q:
	aI = 0
	cS = m.G1
	if cS == 2 {
		goto au
	}
	ac = aa
	ad = c
	aJ = aI
av:
	c0 = m.G1
	if c0 == 2 {
		goto aw
	}
	ae = aI
ax:
	c7 = m.G1
	if c7 == 0 {
		goto ay
	}
	B = ad
	C = aJ
az:
	da = m.G1
	aK = 0
	if base.B2i32(da == aK)|base.B2i32(ae == aK) != 0 {
		goto aA
	}
	aL = B
aB:
	dd = m.G1
	if dd != 0 {
		goto aC
	}
	D = C + 8
aD:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ae == 1) != 0 {
		goto aE
	}
	aM = D
aF:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		p = aa
		q = c
		r = 4
		goto a
	}
	aQ = aP
	goto R
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = cX
	ad = cZ
	aJ = cY
	goto av
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aO
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = C
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	aP = 0
	goto h
aw:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ae = c6
	goto ax
ay:
	c8 = m.G0
	o = c8 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c9
	B = o + 8
	C = o
	goto az
aA:
	m.StepsLeft = b - 1
	db = Fn7606(m, B)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aN = B
		aO = 0
		goto i
	}
	aL = db
	goto aB
aC:
	D = aL
	goto aD
aE:
	af = 1
	m.StepsLeft = b - 1
	df = Fn6087(m, af, D, ac)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == af {
		aN = D
		aO = af
		goto i
	}
	aM = df
	goto aF
aG:
	m.G0 = C + 16
	aP = aM
	goto h
S:
	m.G0 = i + 32
	aR = aQ
	goto d
p:
	dE = m.G1
	if dE == 2 {
		goto aH
	}
	ai = ah
aI:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aJ
	}
	aS = 0
aK:
	if base.B2i32(dL == 0)|base.B2i32(aS == 0) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
aO:
	aU = 1
	d5 = m.G1
	if d5 == aU {
		aV = ah
		aW = aU
		goto b
	}
	goto q
aH:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ai = dK
	goto aI
aP:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + aT
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ai
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + aT
	goto aO
aJ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aS = dS
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4134(m, ai, 6, 10)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8695(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, f, aR, aS, aT, aU, aV, aW, aX, c, v int32
	var ac, ad, ae, J, K, aY, aZ, a0, a1, a2, a3, a4, j, a5, af, a6 int32
	var a7, ag, a8, w, l, x, a9, ah, ba, bb, bc, bd, be, L, ai, aj int32
	var N, bf, ak, al, am, y, O, P, z, A, n, bg, bh, bi, bj, bk int32
	var bl, Q, bm, bn, bo, R, S, T, bp, bq, br, bs, bt, bu, bv, an int32
	var bw, B, bx, ao, by, bz, ap, bA, bB, bC, bD, bE, bF, bG, U, bH int32
	var bI, bJ, aq, ar, bK, d, bL, bM, V, bN, bO, bP, bQ, as, g, at int32
	var W, k, au, av, bR, aw, ax, ay, bS, X, C, D, E, F, bT, az int32
	var bU, bV, e, bW, bX, aA, bY, aB, Y, bZ, Z, b0, b1, b2, b3, b4 int32
	var aC, b5, b6, aD, aE, b7, b8, b9, ca, cb, cc, cd, aF, ce, cf, aG int32
	var cg, G, H, ch, ci, aH, I, cj, aI, ck, cl, aJ, aa, cm, cn, co int32
	var cp, cq, cr, cs, aK, ct, cu, cv, aL, cw, ab, cx, cy, cz, cA, cB int32
	var o, p, q, r, s, t, u, cC, cD, cE, cF, cG, cH, h, cI, cJ int32
	var cK int32
	_ = bX
	i = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	c = l0
	v = l1
	ac = i
	ad = i
	ae = i
	J = i
	K = i
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	j = i
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	w = ac
	l = ad
	x = ae
k:
	a9 = m.G1
	ah = 0
	if base.B2i32(a9 == ah)|base.B2i32(j == ah) != 0 {
		goto l
	}
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	y = v
	O = w
	P = l
	z = x
	A = J
	n = K
o:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	d = P
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	X = y
	C = O
	D = z
	E = A
	F = n
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	e = X
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	Y = C
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 3) != 0 {
		goto x
	}
	ab = Y
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 4) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
b:
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aR
	v = aX
	ac = aS
	ad = aT
	ae = aU
	J = aV
	K = aW
	goto g
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = u
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = b
	return
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto i
j:
	af = c + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a7&15 == 11 {
		goto b
	}
	ag = c + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = af
	l = ag
	x = a8
	goto k
l:
	m.StepsLeft = b - 1
	Fn8702(m, c, x, v)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		o = v
		p = w
		q = l
		r = x
		s = J
		t = K
		u = 0
		goto a
	}
	goto m
n:
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = 0
	aj = base.B2i32(L == ai)
	if aj == ai {
		goto E
	}
	al = aj
	am = l
F:
	y = L
	O = al
	P = am
	z = bc
	A = bd
	n = be
	goto o
E:
	N = L + 4
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = bf + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	al = N
	am = ak
	goto F
p:
	bh = m.G1
	if bh == 2 {
		goto G
	}
	R = 6
	S = z
	T = 20
H:
	bp = m.G1
	if bp == 2 {
		goto I
	}
	an = 0
J:
	bw = m.G1
	if bw == 0 {
		goto K
	}
	B = R
L:
	bx = m.G1
	ao = 0
	if base.B2i32(bx == ao)|base.B2i32(an == ao) != 0 {
		goto M
	}
	ap = B
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bK = m.G1
	if bK == ar {
		o = y
		p = O
		q = P
		r = z
		s = A
		t = n
		u = ar
		goto a
	}
	d = aq
	goto q
G:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = bm
	S = bn
	T = bo
	goto H
P:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	aq = 0
	goto c
I:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	an = bv
	goto J
K:
	B = R<<12 | 256 | 26
	goto L
M:
	m.StepsLeft = b - 1
	by = Fn4463(m, S, B, T)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto P
	}
	ap = by
	goto N
O:
	aq = ap
	goto c
r:
	bM = m.G0
	V = bM - 16
	m.G0 = V
	bN = *(*int32)(unsafe.Add(a, _consts[37]))
	if bN == 0 {
		goto Q
	}
R:
	m.G0 = V + 16
	*(*int32)(unsafe.Add(a, uint32(d+16))) = A
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n
	*(*int32)(unsafe.Add(a, uint32(d+8))) = y
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bQ & 3932160
	g = bP
	at = n
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = as | g&-3932161
	if g != W {
		goto T
	}
	aw = W
	ax = at
U:
	ay = c + 12
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	X = ay
	C = bS
	D = aw
	E = as
	F = ax
	goto s
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bO
	goto R
T:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	au = base.B2i32(k == g)
	if k == g {
		goto V
	}
	av = k
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	bR = base.B2i32(g != k)
	if g != k {
		g = k
		at = au
		goto S
	}
	aw = bR
	ax = au
	goto U
V:
	av = W
	goto W
t:
	az = 1
	m.StepsLeft = b - 1
	bU = Fn4475(m, az, 48)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == az {
		o = X
		p = C
		q = d
		r = D
		s = E
		t = F
		u = 2
		goto a
	}
	e = bU
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	bX = 18691708
	aA = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aA
	*(*int32)(unsafe.Add(a, _consts[99])) = aA + 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aB = bY&240 | 11
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aB)
	Y = aB
	goto w
x:
	Z = 0
	b0 = m.G1
	if b0 == 2 {
		goto X
	}
	aD = Z
	aE = Z
Y:
	b7 = m.G1
	if b7 == 2 {
		goto Z
	}
	aF = Z
aa:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	G = aD
	H = aE
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
	I = G
ae:
	cj = m.G1
	aI = 0
	if base.B2i32(cj == aI)|base.B2i32(aF == aI) != 0 {
		goto af
	}
	aJ = I
ag:
	aa = aJ
d:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cw = m.G1
	if cw == 1 {
		o = e
		p = Y
		q = d
		r = D
		s = E
		t = F
		u = 3
		goto a
	}
	ab = aL
	goto y
X:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = b5
	aE = b6
	goto Y
ai:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = H
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aL = 0
	goto e
Z:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aF = cd
	goto aa
ab:
	cf = m.G0
	aG = cf - 16
	m.G0 = aG
	cg = *(*int32)(unsafe.Add(a, _consts[47]))
	G = cg
	H = aG
	goto ac
ad:
	if G == 0 {
		goto aj
	}
	ci = *(*int32)(unsafe.Add(a, _consts[48]))
	if ci == 0 {
		aa = G
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aH
	I = aH
	goto ae
aj:
	aa = 18709248
	goto d
af:
	m.StepsLeft = b - 1
	ck = Fn8865(m, I)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ai
	}
	aJ = ck
	goto ag
ah:
	m.G0 = H + 16
	aL = aa
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ab
	goto A
B:
	m.StepsLeft = b - 1
	Fn8630(m, c, e, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		o = e
		p = ab
		q = d
		r = D
		s = E
		t = F
		u = 4
		goto a
	}
	goto C
D:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB&-786433 | 262144
	goto b
}
func Fn9386(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, aR, aS, aT, aU, aV, h, aW, aX, aY, aZ, a0, a1, a2, b, ad int32
	var K, ae, af, ag, l, a3, a4, a5, a6, a7, a8, a9, A, ba, ah, ai int32
	var aj, n, c, B, e, bb, ak, al, bc, C, D, bd, am, an, ao, o int32
	var i, f, u, be, bf, v, E, p, bg, bh, bi, bj, ap, F, G, H int32
	var bk, aq, bl, bm, ar, bn, as, at, L, q, I, J, bo, bp, r, w int32
	var j, x, y, z, bq, br, au, N, av, aw, ax, ay, az, bs, O, P int32
	var Q, R, S, T, bt, aA, bu, bv, bw, bx, by, bz, bA, aB, bB, bC int32
	var bD, bE, bF, bG, bH, aC, bI, bJ, s, U, bK, aD, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, aE, bT, bU, bV, bW, bX, aF, bY, bZ, aG, aH, aI int32
	var aJ, aK, aL, b0, aM, b1, b2, b3, b4, b5, b6, b7, aN, b8, b9, ca int32
	var cb, cc, cd, ce, aO, cf, cg, t, V, ch, aP, ci, cj, ck, cl, cm int32
	var cn, co, cp, aQ, cq, cr, cs, ct, cu, cv, cw, W, X, Y, Z, aa int32
	var ab, ac, cx, cy, cz, cA, cB, cC, k, cD, cE, cF int32
	_, _ = bL, ci
	g = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	b = l0
	ad = g
	K = g
	ae = g
	af = g
	ag = g
	l = g
e:
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	A = g
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	n = ad
	c = ae
	B = af
	e = ag
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	o = n
	i = K
	f = B
	u = l
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	F = o
	G = e
	H = u
m:
	bk = m.G1
	aq = 0
	if base.B2i32(bk == aq)|base.B2i32(A == aq) != 0 {
		goto n
	}
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	as = F
	at = c
q:
	L = as
	q = at
	I = G
	J = H
c:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	r = L
	w = i
	j = q
	x = f
	y = I
	z = J
a:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	au = r
t:
	N = au
	av = w
	aw = j
	ax = x
	ay = y
	az = z
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	O = N
	P = av
	Q = aw
	R = ax
	S = ay
	T = az
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(A == 1) != 0 {
		goto x
	}
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	aG = O
	aH = P
	aI = Q
	aJ = R
	aK = S
	aL = T
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto B
	}
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b = aW
	ad = aX
	K = a2
	ae = aY
	af = aZ
	ag = a0
	l = a1
	goto e
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ac
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = X
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 28
	m.StepsLeft = d
	return 0
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	A = a9
	goto g
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b+176)))
	ai = b + 204
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = ai
	c = aj
	B = base.B2i32(uint32(ah) <= uint32(aj))
	e = ah
	goto i
j:
	if B != 0 {
		r = n
		w = K
		j = c
		x = B
		y = e
		z = l
		goto a
	}
	ak = 1
	al = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bc - 10 {
	case 0:
		am = al
		an = ak
	default:
		r = n
		w = al
		j = c
		x = ak
		y = e
		z = l
		goto a
	case 3:
		goto E
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b+212)))
	o = ao
	i = am
	f = an
	u = base.B2i32(ao == 0)
	goto k
E:
	C = 1
	D = c + C
	if uint32(e) <= uint32(D) {
		r = n
		w = C
		j = c
		x = D
		y = e
		z = l
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bd != 10 {
		r = n
		w = C
		j = c
		x = D
		y = e
		z = l
		goto a
	}
	am = C
	an = 2
	goto F
l:
	if u == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+172)))
	v = f + (c - bf)
	E = b + 380
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p != 0 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(b+384)))
	if uint32(p) < uint32(bi) {
		goto J
	}
	F = b + 4
	G = v
	H = E
	goto m
G:
	if uint32(e) < uint32(o) {
		O = o
		P = i
		Q = c
		R = f
		S = e
		T = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+208))) = o
	L = o
	q = c
	I = e
	J = u
	goto c
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b+388)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+p<<2-4)))
	if uint32(v) <= uint32(bh) {
		aG = p
		aH = i
		aI = c
		aJ = f
		aK = v
		aL = E
		goto A
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b+380))) = p + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b+388)))
	ap = bj + p<<2
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	L = ap
	q = c
	I = v
	J = E
	goto c
n:
	m.StepsLeft = d - 1
	Fn9246(m, F, H, G)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		W = F
		X = i
		Y = c
		Z = f
		aa = G
		ab = H
		ac = 0
		goto b
	}
	goto o
p:
	ar = b + 204
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = ar
	at = bn
	goto q
r:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i+q))))
	*(*int32)(unsafe.Add(a, uint32(b+204))) = q + f
	N = bp
	av = i
	aw = q
	ax = f
	ay = I
	az = J
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = j + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	au = br
	goto t
v:
	m.StepsLeft = d
	return N & 255
x:
	aA = 0
	bu = m.G1
	if bu == 2 {
		goto K
	}
	aB = aA
L:
	bB = m.G1
	if bB == 2 {
		goto M
	}
	aC = aA
N:
	bI = m.G1
	if bI == 0 {
		goto O
	}
	U = aB
P:
	bK = m.G1
	aD = 0
	if base.B2i32(bK == aD)|base.B2i32(aC == aD) != 0 {
		goto Q
	}
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
T:
	aF = 1
	bY = m.G1
	if bY == aF {
		W = O
		X = P
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = aF
		goto b
	}
	goto y
K:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aB = bA
	goto L
U:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + aE
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aE
	goto T
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aC = bH
	goto N
O:
	bJ = m.G0
	s = bJ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16893091
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(s))) = 16893130
	U = s
	goto P
Q:
	m.StepsLeft = d - 1
	bL = Fn9809(m, 18694048, 17011899, U)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aM = 0
	b1 = m.G1
	if b1 == 2 {
		goto V
	}
	aN = aM
W:
	b8 = m.G1
	if b8 == 2 {
		goto X
	}
	aO = aM
Y:
	cf = m.G1
	if cf == 0 {
		goto Z
	}
	V = aN
aa:
	ch = m.G1
	aP = 0
	if base.B2i32(ch == aP)|base.B2i32(aO == aP) != 0 {
		goto ab
	}
ac:
	ck = m.G1
	if ck == 0 {
		goto ad
	}
ae:
	cv = m.G1
	if cv == 1 {
		W = aG
		X = aH
		Y = aI
		Z = aJ
		aa = aK
		ab = aL
		ac = 2
		goto b
	}
	goto C
V:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aN = b7
	goto W
af:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aQ
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = V
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aQ
	goto ae
X:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aO = ce
	goto Y
Z:
	cg = m.G0
	t = cg - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16892795
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16858225
	*(*int32)(unsafe.Add(a, uint32(t))) = 16913249
	V = t
	goto aa
ab:
	m.StepsLeft = d - 1
	ci = Fn9809(m, 18694048, 17011899, V)
	a = m.M
	d = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var e, i, d, av, aw, T, U, V, W, ba, bb, bc, bd, be, bf, bg int32
	var v, bh, bi, ax, bj, b, w, bk, ay, bl, az, bm, aA, bn, bo, x int32
	var r, s, k, l, bp, aB, X, bq, br, bs, bt, bu, n, bv, bw, bx int32
	var by, bz, bA, bB, y, Y, Z, aa, z, A, aC, bC, bD, bE, bF, bG int32
	var bH, bI, aD, bJ, aE, o, aF, bK, bL, ab, aG, aH, B, bM, aI, bN int32
	var bO, aJ, f, bP, bQ, bR, bS, bT, bU, bV, bW, p, bX, bY, bZ, aK int32
	var b0, q, b1, ac, b2, b3, b4, b5, C, D, E, F, G, b6, aL, b7 int32
	var b8, ad, ae, af, ag, ah, ai, aj, ak, b9, aM, ca, cb, cc, cd, ce int32
	var cf, cg, aN, ch, ci, cj, ck, cl, cm, cn, aO, co, cp, t, al, cq int32
	var aP, cr, cs, ct, cu, cv, cw, cx, cy, aQ, cz, cA, cB, cC, cD, cE int32
	var cF, am, an, ao, ap, aq, ar, as, at, cG, aR, cH, cI, cJ, cK, cL int32
	var cM, cN, aS, cO, cP, cQ, cR, cS, cT, cU, aT, cV, cW, u, au, cX int32
	var aU, cY, cZ, c0, c1, c2, c3, c4, c5, aV, c6, c7, c8, c9, da, db int32
	var dc, H, I, J, K, L, N, O, P, Q, dd, de, df, dg, dh, di int32
	var h, dj, dk, dl int32
	var R, S, dm, dn, do, dp, dq, dr int64
	_, _ = cr, cY
	j = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	e = l0
	i = l1
	d = l2
	av = j
	aw = j
	T = j
	U = j
	V = j
	W = j
f:
	ba = m.G1
	if ba == 2 {
		goto g
	}
	v = j
h:
	bh = m.G1
	if bh == 0 {
		goto i
	}
	b = av
	w = aw
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	x = w
	r = T
	s = U
	k = V
	l = W
l:
	bp = m.G1
	aB = 0
	if base.B2i32(bp == aB)|base.B2i32(v == aB) != 0 {
		goto m
	}
	q = x
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	C = e
	D = i
	E = d
	F = r
	G = s
p:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	ad = C
	ae = D
	af = E
	ag = q
	ah = F
	ai = G
	aj = k
	ak = l
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 2) != 0 {
		goto u
	}
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(v == 3) != 0 {
		goto x
	}
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = a1
	i = a9
	d = a2
	av = a3
	aw = a4
	T = a5
	U = a6
	V = a8
	W = a7
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = Q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = O
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 36
	m.StepsLeft = c
	return 0
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	v = bg
	goto h
i:
	bi = m.G0
	ax = bi - 80
	m.G0 = ax
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	b = ax
	w = base.B2i32(bj != 74)
	goto j
k:
	if w != 0 {
		ad = e
		ae = i
		af = d
		ag = w
		ah = T
		ai = U
		aj = V
		ak = W
		goto t
	}
	ay = e + 28
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bl + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	bm = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm - aA
	bn = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA - bn
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	dm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	x = az
	r = bo
	s = i | 2
	k = b + 16
	l = b + 32
	goto l
m:
	X = 0
	bq = m.G1
	if bq == 2 {
		goto A
	}
	y = r
	Y = x
	Z = s
	aa = l
	z = k
	A = b
	aC = X
B:
	bC = m.G1
	if bC == 2 {
		goto C
	}
	aD = X
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	o = aC
	aF = X
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
H:
	bM = m.G1
	aI = 0
	if base.B2i32(bM == aI)|base.B2i32(aD == aI) != 0 {
		goto I
	}
	aJ = o
J:
	f = aJ
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		H = e
		I = i
		J = d
		K = x
		L = r
		N = s
		O = k
		P = l
		Q = 0
		goto a
	}
	q = aK
	goto n
A:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = bv
	Y = bB
	Z = bw
	aa = bx
	z = by
	A = bz
	aC = bA
	goto B
M:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = o
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
	aK = 0
	goto c
C:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aD = bI
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto F
G:
	if aF != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = bL - ab
	aH = o + ab
	B = (-12 - aH) & 3
	if uint32(aG) < uint32(B) {
		goto d
	}
	if !(uint32(aG-B) < 48) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = B + ab + 48
		f = B + (aH + 12)
		goto K
	}
d:
	goto H
I:
	m.StepsLeft = c - 1
	bN = Fn9182(m, y, 48, 4)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto M
	}
	aJ = bN
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Z)
	bQ = 124
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bQ)
	dn = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dr
	aK = f
	goto c
o:
	if base.I32_popcnt(i) != 1 {
		am = e
		an = i
		ao = d
		ap = q
		aq = r
		ar = s
		as = k
		at = l
		goto b
	}
	ac = base.I32_ctz(i) - 2
	if 4 <= uint32(ac) {
		am = e
		an = ac
		ao = d
		ap = q
		aq = r
		ar = s
		as = k
		at = l
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[100])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	C = b5
	D = b2
	E = b4 - 1
	F = q + 16
	G = b3
	goto p
q:
	m.StepsLeft = c - 1
	Fn9349(m, C, F, D, G, E)
	a = m.M
	c = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		H = C
		I = D
		J = E
		K = q
		L = F
		N = G
		O = k
		P = l
		Q = aL
		goto a
	}
	goto r
s:
	m.G0 = b + 80
	m.StepsLeft = c
	return q
u:
	aM = 0
	ca = m.G1
	if ca == 2 {
		goto N
	}
	aN = aM
O:
	ch = m.G1
	if ch == 2 {
		goto P
	}
	aO = aM
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	al = aN
S:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(aO == aP) != 0 {
		goto T
	}
U:
	ct = m.G1
	if ct == 0 {
		goto V
	}
W:
	cE = m.G1
	if cE == 1 {
		H = ad
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = aj
		P = ak
		Q = 2
		goto a
	}
	goto v
N:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aN = cg
	goto O
X:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aQ
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aQ
	goto W
P:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aO = cn
	goto Q
R:
	cp = m.G0
	t = cp - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4829
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16869257
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(t))) = 16926769
	al = t
	goto S
T:
	m.StepsLeft = c - 1
	cr = Fn9809(m, 18694048, 17011899, al)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aR = 0
	cH = m.G1
	if cH == 2 {
		goto Y
	}
	aS = aR
Z:
	cO = m.G1
	if cO == 2 {
		goto aa
	}
	aT = aR
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	au = aS
ad:
	cX = m.G1
	aU = 0
	if base.B2i32(cX == aU)|base.B2i32(aT == aU) != 0 {
		goto ae
	}
af:
	c0 = m.G1
	if c0 == 0 {
		goto ag
	}
ah:
	db = m.G1
	if db == 1 {
		H = am
		I = an
		J = ao
		K = ap
		L = aq
		N = ar
		O = as
		P = at
		Q = 3
		goto a
	}
	goto y
Y:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aS = cN
	goto Z
ai:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aV
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aV
	goto ah
aa:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aT = cU
	goto ab
ac:
	cW = m.G0
	u = cW - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4846
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16869257
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(u))) = 16983047
	au = u
	goto ad
ae:
	m.StepsLeft = c - 1
	cY = Fn9809(m, 18694048, 17011899, au)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, W, X, Y, Z, aa, e, ab, ac, ad, ae, d, r, s, E, af int32
	var ag, ah, ai, aj, ak, al, t, am, an, F, G, b, ao, j, k, ap int32
	var H, aq, ar, as, at, au, f, av, aw, ax, ay, l, u, v, w, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, aI, J, aJ, aK, aL, aM, aN int32
	var aO, aP, g, aQ, aR, aS, K, aT, h, aU, x, aV, y, aW, z, n int32
	var aX, aY, L, aZ, o, a0, a1, N, O, P, Q, A, B, a2, R, a3 int32
	var a4, S, C, a5, T, U, V, a6, a7, a8, a9, ba, bb, i, bc, bd int32
	var be int32
	var bf, p, bg, D int64
	q = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	p = l3
	E = q
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = q
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	G = q
	b = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = r
	k = s
l:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(t == H) != 0 {
		goto m
	}
	h = k
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	x = base.B2i32(h == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = x
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	z = y
	n = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	o = d
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	P = o
	Q = n
x:
	A = P
	B = Q
a:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	R = A
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = a4
B:
	C = S
b:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ab
	r = ac
	s = ad
	p = bf
	E = ae
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto h
i:
	an = m.G0
	F = an - 48
	m.G0 = F
	G = base.B2i32(0 <= p)
	b = F
	goto j
k:
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		j = b + 40
		k = b + 36
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	C = -1
	goto b
m:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	l = d
	u = k
	v = j
	w = 1
	D = p
E:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	J = l
I:
	aJ = m.G1
	if aJ == 0 {
		K = J & 65535
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G1
	if aT == 1 {
		T = j
		U = k
		V = 0
		goto c
	}
	h = K
	goto n
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = av
	u = ay
	v = aw
	w = ax
	D = bg
	goto E
J:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	K = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto G
H:
	m.StepsLeft = c - 1
	aH = m.Wasi_snapshot_preview1.Fd_pread(m, l, v, w, D, u)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto J
	}
	J = aH
	goto I
o:
	x = j
	goto p
q:
	if x != 0 {
		R = d
		goto z
	}
	y = base.B2i32(h != 76)
	goto r
s:
	if y != 0 {
		A = d
		B = h
		goto a
	}
	z = b + 8
	n = 76
	goto t
u:
	m.StepsLeft = c - 1
	aY = Fn9711(m, d, z)
	a = m.M
	c = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		T = z
		U = n
		V = L
		goto c
	}
	o = aY
	goto v
w:
	if o != 0 {
		A = o
		B = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	N = a1 & 2
	if N != 0 {
		goto K
	}
	O = 8
L:
	P = N
	Q = O
	goto x
K:
	O = 70
	goto L
y:
	*(*int32)(unsafe.Add(a, _consts[49])) = B
	C = -1
	goto b
A:
	S = R
	goto B
C:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
}
func Fn9703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, W, X, Y, Z, aa, e, ab, ac, ad, ae, d, r, s, E, af int32
	var ag, ah, ai, aj, ak, al, t, am, an, F, G, b, ao, j, k, ap int32
	var H, aq, ar, as, at, au, f, av, aw, ax, ay, l, u, v, w, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, aI, J, aJ, aK, aL, aM, aN int32
	var aO, aP, g, aQ, aR, aS, K, aT, h, aU, x, aV, y, aW, z, n int32
	var aX, aY, L, aZ, o, a0, a1, N, O, P, Q, A, B, a2, R, a3 int32
	var a4, S, C, a5, T, U, V, a6, a7, a8, a9, ba, bb, i, bc, bd int32
	var be int32
	var bf, p, bg, D int64
	q = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	p = l3
	E = q
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = q
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	G = q
	b = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = r
	k = s
l:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(t == H) != 0 {
		goto m
	}
	h = k
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	x = base.B2i32(h == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = x
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	z = y
	n = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	o = d
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	P = o
	Q = n
x:
	A = P
	B = Q
a:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	R = A
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = a4
B:
	C = S
b:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ab
	r = ac
	s = ad
	p = bf
	E = ae
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto h
i:
	an = m.G0
	F = an - 48
	m.G0 = F
	G = base.B2i32(0 <= p)
	b = F
	goto j
k:
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		j = b + 40
		k = b + 36
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	C = -1
	goto b
m:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	l = d
	u = k
	v = j
	w = 1
	D = p
E:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	J = l
I:
	aJ = m.G1
	if aJ == 0 {
		K = J & 65535
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G1
	if aT == 1 {
		T = j
		U = k
		V = 0
		goto c
	}
	h = K
	goto n
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = av
	u = ay
	v = aw
	w = ax
	D = bg
	goto E
J:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	K = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto G
H:
	m.StepsLeft = c - 1
	aH = m.Wasi_snapshot_preview1.Fd_pwrite(m, l, v, w, D, u)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto J
	}
	J = aH
	goto I
o:
	x = j
	goto p
q:
	if x != 0 {
		R = d
		goto z
	}
	y = base.B2i32(h != 76)
	goto r
s:
	if y != 0 {
		A = d
		B = h
		goto a
	}
	z = b + 8
	n = 76
	goto t
u:
	m.StepsLeft = c - 1
	aY = Fn9711(m, d, z)
	a = m.M
	c = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		T = z
		U = n
		V = L
		goto c
	}
	o = aY
	goto v
w:
	if o != 0 {
		A = o
		B = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	N = a1 & 64
	if N != 0 {
		goto K
	}
	O = 8
L:
	P = N
	Q = O
	goto x
K:
	O = 70
	goto L
y:
	*(*int32)(unsafe.Add(a, _consts[49])) = B
	C = -1
	goto b
A:
	S = R
	goto B
C:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
}
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c9, da, db, dc, dd, l, de, df, dg, dh, di, dj, dk, j, am int32
	var B, L, an, bd, be, dl, dm, dn, do, dp, dq, dr, bf, ds, dt, bg int32
	var bh, bi, ao, r, du, bj, dv, bk, ap, c, bl, g, dw, N, dx, O int32
	var dy, bm, P, dz, aq, s, bn, bo, bp, bq, ar, br, bs, bt, as, bu int32
	var bv, dA, C, D, dB, Q, dC, R, dD, bw, S, dE, at, t, bx, by int32
	var bz, bA, au, bB, bC, bD, av, bE, bF, dF, E, bG, bH, bI, bJ, aw int32
	var dG, ax, dH, d, e, dI, bK, bL, bM, ay, bN, bO, bP, az, bQ, aA int32
	var bR, aB, bS, bT, n, u, T, bU, bV, bW, aC, bX, bY, aD, U, bZ int32
	var aE, V, W, aF, b0, b1, b2, b3, dJ, k, dK, b4, b5, b6, aG, b7 int32
	var b8, b9, aH, ca, aI, cb, aJ, cc, cd, o, v, X, ce, cf, cg, aK int32
	var ch, ci, aL, Y, cj, aM, Z, aa, aN, ck, cl, cm, cn, aO, ab, aP int32
	var dL, co, cp, dM, dN, dO, dP, dQ, aQ, dR, dS, dT, aR, aS, aT, dU int32
	var aU, dV, dW, dX, dY, dZ, d0, d1, d2, cq, d3, d4, cr, w, d5, cs int32
	var d6, aV, F, G, ct, ac, x, cu, d7, ad, d8, cv, cw, d9, cx, cy int32
	var ea, y, H, cz, cA, aW, cB, cC, eb, ec, ed, ee, ef, eg, aX, eh int32
	var ei, ej, aY, ek, ae, el, aZ, em, cD, en, eo, h, ep, af, eq, ag int32
	var er, cE, ah, es, a0, z, cF, cG, cH, cI, a1, cJ, cK, cL, a2, cM int32
	var cN, et, I, cO, a3, eu, ev, a4, ew, f, i, ex, cP, cQ, cR, a5 int32
	var cS, cT, cU, a6, cV, a7, cW, a8, cX, cY, p, A, ai, cZ, c0, c1 int32
	var a9, c2, c3, ba, aj, c4, bb, ak, al, bc, c5, c6, c7, c8, J, ey int32
	var ez, eA, eB, eC, eD, eE, q, eF, eG, eH int32
	K = 0
	c9 = m.G1
	if c9 == 2 {
		goto x
	}
	j = l0
	am = l1
	B = l2
	L = l3
	an = l4
	bd = K
	be = K
y:
	dl = m.G1
	if dl == 2 {
		goto z
	}
	bf = K
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	bi = K
	ao = bd
	r = be
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	ab = j
	aP = ao
E:
	dL = m.G1
	co = 0
	if base.B2i32(dL == co)|base.B2i32(bf == co) != 0 {
		goto F
	}
	ae = ab
G:
	el = m.G1
	if el == 0 {
		goto H
	}
	aZ = ae
q:
	em = m.G1
	if em == 0 {
		goto I
	}
	cD = aZ
J:
	en = m.G1
	if en == 0 {
		goto K
	}
L:
	J = cD
d:
	ey = m.G1
	if ey == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+24))
	j = de
	am = df
	B = dg
	L = dh
	an = di
	bd = dj
	be = dk
	goto y
N:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return 0
z:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bf = dr
	goto A
B:
	dt = m.G0
	bg = dt - 16
	m.G0 = bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bi = bh
	ao = bh - 46
	r = bg
	goto C
D:
	switch ao {
	case 0:
		goto O
	case 1:
		aO = j
		goto n
	default:
	}
	if bi != 0 {
		c = j
		goto r
	}
s:
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	if ap != 0 {
		aO = ap
		goto n
	}
	aZ = ap
	goto q
n:
	ab = aO
	aP = r + 12
	goto E
r:
	bl = *(*int32)(unsafe.Add(a, _consts[102]))
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	if g&3 == 0 {
		s = g
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dw == 0 {
		goto P
	}
	N = g + 1
	if N&3 == 0 {
		s = N
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dx == 0 {
		C = N
		goto f
	}
	O = g + 2
	if O&3 == 0 {
		s = O
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dy == 0 {
		C = O
		goto f
	}
	bm = 3
	P = g + bm
	if P&bm == 0 {
		s = P
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dz == 0 {
		C = P
		goto f
	}
	aq = g + 4
	if aq&3 != 0 {
		C = aq
		goto f
	}
	s = aq
e:
	bn = s - 5
	bo = s - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 4
	bq = bn + bp
	ar = bo + bp
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = -2139062144
	if (16843008-br|br)&bs == bs {
		bn = bq
		bo = ar
		goto Q
	}
	bt = bq
	as = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	bv = bt + bu
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dA != 0 {
		bt = bv
		as = as + bu
		goto R
	}
	C = bv
f:
	D = C - g
S:
	if c&3 == 0 {
		t = c
		goto g
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dB == 0 {
		goto T
	}
	Q = c + 1
	if Q&3 == 0 {
		t = Q
		goto g
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dC == 0 {
		E = Q
		goto h
	}
	R = c + 2
	if R&3 == 0 {
		t = R
		goto g
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dD == 0 {
		E = R
		goto h
	}
	bw = 3
	S = c + bw
	if S&bw == 0 {
		t = S
		goto g
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dE == 0 {
		E = S
		goto h
	}
	at = c + 4
	if at&3 != 0 {
		E = at
		goto h
	}
	t = at
g:
	bx = t - 5
	by = t - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 4
	bA = bx + bz
	au = by + bz
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = au
		goto U
	}
	bD = bA
	av = au
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	bF = bD + bE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dF != 0 {
		bD = bF
		av = av + bE
		goto V
	}
	E = bF
h:
	bG = E - c
W:
	bH = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D+g-bH))))
	bJ = base.B2i32(bI != 47)
	aw = D + bG + bJ + bH
	dG = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(dG) < uint32(aw) {
		goto X
	}
	d = bl
	e = g
Y:
	if (e^d)&3 != 0 {
		goto Z
	}
	if e&3 == 0 {
		n = e
		u = d
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bK)
	if bK == 0 {
		goto a
	}
	bL = 1
	bM = d + bL
	ay = e + bL
	if ay&3 == 0 {
		goto aa
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bN)
	if bN == 0 {
		goto a
	}
	bO = 2
	bP = d + bO
	az = e + bO
	if az&3 == 0 {
		goto ab
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(bQ)
	if bQ == 0 {
		goto a
	}
	aA = 3
	bR = d + aA
	aB = e + aA
	if aB&aA == 0 {
		goto ac
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bS)
	if bS == 0 {
		goto a
	}
	bT = 4
	n = e + bT
	u = d + bT
i:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bU = -2139062144
	if (16843008-T|T)&bU != bU {
		aE = n
		V = T
		W = u
		goto t
	}
	bV = n
	bW = T
	aC = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW
	bX = 4
	bY = aC + bX
	aD = bV + bX
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	bZ = -2139062144
	if (16843008-U|U)&bZ == bZ {
		bV = aD
		bW = U
		aC = bY
		goto ad
	}
	aE = aD
	V = U
	W = bY
t:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(V)
	if V&255 == 0 {
		goto a
	}
	aF = aE + 1
	b0 = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 1
	b2 = b0 + b1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	if b3 != 0 {
		aF = aF + b1
		b0 = b2
		goto ae
	}
a:
	if bI != 47 {
		goto af
	}
ag:
	k = bJ + (D + d)
	if (c^k)&3 != 0 {
		goto ah
	}
	if c&3 == 0 {
		o = c
		v = k
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b4)
	if b4 == 0 {
		goto b
	}
	b5 = 1
	b6 = k + b5
	aG = c + b5
	if aG&3 == 0 {
		goto ai
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(b7)
	if b7 == 0 {
		goto b
	}
	b8 = 2
	b9 = k + b8
	aH = c + b8
	if aH&3 == 0 {
		goto aj
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ca)
	if ca == 0 {
		goto b
	}
	aI = 3
	cb = k + aI
	aJ = c + aI
	if aJ&aI == 0 {
		goto ak
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(cc)
	if cc == 0 {
		goto b
	}
	cd = 4
	o = c + cd
	v = k + cd
j:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = -2139062144
	if (16843008-X|X)&ce != ce {
		aM = o
		Z = X
		aa = v
		goto u
	}
	cf = o
	cg = X
	aK = v
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg
	ch = 4
	ci = aK + ch
	aL = cf + ch
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	cj = -2139062144
	if (16843008-Y|Y)&cj == cj {
		cf = aL
		cg = Y
		aK = ci
		goto al
	}
	aM = aL
	Z = Y
	aa = ci
u:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	if Z&255 == 0 {
		goto b
	}
	aN = aM + 1
	ck = aa
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 1
	cm = ck + cl
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cn)
	if cn != 0 {
		aN = aN + cl
		ck = cm
		goto am
	}
b:
	aO = d
	goto n
O:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bj == 0 {
		goto s
	}
	if bj != 47 {
		goto an
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if dv == 0 {
		goto s
	}
	bk = 2
ao:
	c = bk + j
	goto r
an:
	bk = 0
	goto ao
P:
	D = 0
	goto S
T:
	bG = 0
	goto W
X:
	m.StepsLeft = b - 1
	ax = Fn9851(m, bl, aw)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		aZ = c
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = aw
	*(*int32)(unsafe.Add(a, _consts[102])) = ax
	dH = *(*int32)(unsafe.Add(a, _consts[101]))
	d = ax
	e = dH
	goto Y
Z:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = e
	V = dI
	W = d
	goto t
aa:
	n = ay
	u = bM
	goto i
ab:
	n = az
	u = bP
	goto i
ac:
	n = aB
	u = bR
	goto i
af:
	dJ = 47
	*(*uint16)(unsafe.Add(a, uint32(D+d))) = uint16(dJ)
	goto ag
ah:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = c
	Z = dK
	aa = k
	goto u
ai:
	o = aG
	v = b6
	goto j
aj:
	o = aH
	v = b9
	goto j
ak:
	o = aJ
	v = cb
	goto j
F:
	cp = 0
	dM = m.G1
	if dM == 2 {
		goto ap
	}
	aR = ab
	aS = am
	aT = aP
aq:
	dU = m.G1
	if dU != 0 {
		goto ar
	}
	aU = aR - 1
as:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto at
	}
	cq = cp
au:
	if base.B2i32(dV == 0)|base.B2i32(cq == 0) != 0 {
		goto av
	}
aw:
	d4 = m.G1
	if d4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ek = m.G1
	if ek == 1 {
		goto N
	}
	ae = aY
	goto G
ap:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = dR
	aS = dS
	aT = dT
	goto aq
ay:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aT
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	aY = 0
	goto o
ar:
	aU = aR
	goto as
at:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	cq = d2
	goto au
av:
	m.StepsLeft = b - 1
	Fn9747(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto ay
	}
	goto aw
ax:
	cr = aU
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = cr + 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if d5 == 47 {
		cr = w
		goto az
	}
	cs = *(*int32)(unsafe.Add(a, _consts[104]))
	if cs != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[49])) = 44
	aY = -1
	goto o
aC:
	cA = w + H - 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = cA + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cB == 47 {
		cA = aW
		goto aD
	}
	if cB != 0 {
		goto aE
	}
	cC = 16958561
aF:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC
	aY = y
	goto o
aA:
	d6 = *(*int32)(unsafe.Add(a, _consts[105]))
	aV = cs
	F = -1
	G = cp
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = d6 + aV<<3
	ac = *(*int32)(unsafe.Add(a, uint32(ct-8)))
	m.StepsLeft = b - 1
	x = Fn9840(m, ac)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(F != -1)&base.B2i32(uint32(x) <= uint32(G)) != 0 {
		y = F
		H = G
		goto p
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(x == 0)&base.B2i32(cu != 47) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	d7 = Fn9657(m, w, ac, x)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		y = F
		H = G
		goto p
	}
	if x != 0 {
		goto aH
	}
	cx = cu
aI:
	cy = cx & 255
	if cy == 47 {
		goto v
	}
	if cy != 0 {
		y = F
		H = G
		goto p
	}
v:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ac
	ea = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	y = ea
	H = x
p:
	cz = aV - 1
	if cz != 0 {
		aV = cz
		F = y
		G = H
		goto aG
	}
	if y != -1 {
		goto aC
	}
	goto aB
aH:
	ad = x
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(ac-1)))))
	if d8 != 47 {
		cw = ad
		goto aK
	}
	cv = ad - 1
	if cv != 0 {
		ad = cv
		goto aJ
	}
	cw = 0
aK:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(w+cw))))
	cx = d9
	goto aI
aE:
	cC = aW
	goto aF
H:
	if ae != -1 {
		cD = ae
		goto J
	}
	J = -1
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[49])) = 48
	J = -1
	goto d
K:
	eo = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h&3 == 0 {
		z = h
		goto k
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ep == 0 {
		goto aL
	}
	af = h + 1
	if af&3 == 0 {
		z = af
		goto k
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eq == 0 {
		I = af
		goto l
	}
	ag = h + 2
	if ag&3 == 0 {
		z = ag
		goto k
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if er == 0 {
		I = ag
		goto l
	}
	cE = 3
	ah = h + cE
	if ah&cE == 0 {
		z = ah
		goto k
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if es == 0 {
		I = ah
		goto l
	}
	a0 = h + 4
	if a0&3 != 0 {
		I = a0
		goto l
	}
	z = a0
k:
	cF = z - 5
	cG = z - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 4
	cI = cF + cH
	a1 = cG + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	cK = -2139062144
	if (16843008-cJ|cJ)&cK == cK {
		cF = cI
		cG = a1
		goto aM
	}
	cL = cI
	a2 = a1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = 1
	cN = cL + cM
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if et != 0 {
		cL = cN
		a2 = a2 + cM
		goto aN
	}
	I = cN
l:
	cO = I - h
aO:
	a3 = cO + 1
	if uint32(a3) <= uint32(eo) {
		goto aP
	}
	if an == 0 {
		goto aQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	a4 = Fn9851(m, ev, a3)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	ew = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = ew
	i = a4
aS:
	if (f^i)&3 != 0 {
		goto aT
	}
	if f&3 == 0 {
		p = f
		A = i
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cP)
	if cP == 0 {
		goto c
	}
	cQ = 1
	cR = i + cQ
	a5 = f + cQ
	if a5&3 == 0 {
		goto aU
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cS)
	if cS == 0 {
		goto c
	}
	cT = 2
	cU = i + cT
	a6 = f + cT
	if a6&3 == 0 {
		goto aV
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cV)
	if cV == 0 {
		goto c
	}
	a7 = 3
	cW = i + a7
	a8 = f + a7
	if a8&a7 == 0 {
		goto aW
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(cX)
	if cX == 0 {
		goto c
	}
	cY = 4
	p = f + cY
	A = i + cY
m:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	cZ = -2139062144
	if (16843008-ai|ai)&cZ != cZ {
		bb = p
		ak = ai
		al = A
		goto w
	}
	c0 = p
	c1 = ai
	a9 = A
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c1
	c2 = 4
	c3 = a9 + c2
	ba = c0 + c2
	aj = *(*int32)(unsafe.Add(a, uint32(ba)))
	c4 = -2139062144
	if (16843008-aj|aj)&c4 == c4 {
		c0 = ba
		c1 = aj
		a9 = c3
		goto aX
	}
	bb = ba
	ak = aj
	al = c3
w:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ak)
	if ak&255 == 0 {
		goto c
	}
	bc = bb + 1
	c5 = al
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 1
	c7 = c5 + c6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	if c8 != 0 {
		bc = bc + c6
		c5 = c7
		goto aY
	}
c:
	goto L
aL:
	cO = 0
	goto aO
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	f = h
	i = eu
	goto aS
aQ:
	*(*int32)(unsafe.Add(a, _consts[49])) = 68
	J = -1
	goto d
aR:
	*(*int32)(unsafe.Add(a, _consts[49])) = 48
	J = -1
	goto d
aT:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bb = f
	ak = ex
	al = i
	goto w
aU:
	p = a5
	A = cR
	goto m
aV:
	p = a6
	A = cU
	goto m
aW:
	p = a8
	A = cW
	goto m
M:
	m.G0 = r + 16
	m.StepsLeft = b
	return J
}
func Fn9762(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var y, e, b, a1, k, X, f, l, z, Y, n, Z, A, B, C, aa int32
	var ab, ac, D, ad, c, a2, ae, h, i, E, F, af, ag, ah, G, ai int32
	var aj, H, I, J, K, a3, ak, al, a4, o, p, am, q, a5, an, ao int32
	var a6, ap, d, aq, ar, r, as, a7, s, L, at, a8, t, N, au, a9 int32
	var u, av, g, aw, O, ax, ay, az, P, aA, v, aB, ba, Q, aC, aD int32
	var aE, aF, aG, w, bb, aH, aI, bc, aJ, R int32
	var aK, x, S, aL, aM, T, aN, bd, be, bf, aO, aP, aQ, bg, aR, aS int64
	var aT, aU, U, aV, V, aW, aX, W, aY, aZ, bh, bi, bj, bk, bl, bm int64
	var a0 int64
	y = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	a1 = m.G0
	k = a1 - 16
	m.G0 = k
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	X = 12
	f = k + X
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(X) <= uint32(l) {
		goto f
	}
	A = l
	x = aK
g:
	if uint64(x-2) <= 136 {
		goto h
	}
	S = x - 100
	aL = 400
	aM = base.I64_div_s(S, aL)
	T = S - aM*aL
	ad = base.I32_wrap_i64(T)
	if T < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	E = y
	F = 1
l:
	if f != 0 {
		G = F
		ai = E
		aj = y
		goto a
	}
	H = F
	I = E
	J = y
b:
	aN = S*31536000 + base.I64_extend_i32_s(J+(I*24+(base.I32_wrap_i64(T>>63)+base.I32_wrap_i64(aM))*97)-H)*86400 + 946771200
m:
	K = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[106])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 != 0 {
		goto n
	}
	ak = K
o:
	if 1 < A {
		goto p
	}
	al = K
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	be = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	am = e + -52
	q = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if am != 0 {
		goto v
	}
w:
	if q != 0 {
		goto x
	}
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ao != a6 {
		goto z
	}
	aO = 0
A:
	if 0 <= ao {
		goto B
	}
	aP = 0
C:
	aQ = bf + (aN + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a4-1)*86400 + bd*3600 + be*60) - (aP + base.I64_extend_i32_s(an))
	ap = e + -52
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if ap != 0 {
		goto H
	}
I:
	if q != 0 {
		goto J
	}
K:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aR = aQ + bg
	d = e + -48
	aq = -1
	if uint64(aR-67908586878892801) < 18310926899920143615 {
		R = aq
		goto c
	}
	aS = aR - 951868800
	aT = 86400
	aU = base.I64_div_s(aS, aT)
	U = aS - aU*aT
	aV = 63
	V = U>>(uint(aV)%64) + aU
	aW = 146097
	aX = base.I64_div_s(V, aW)
	W = V - aX*aW
	ar = base.I32_wrap_i64(W)
	if W < 0 {
		goto L
	}
	r = ar
M:
	as = 36524
	a7 = base.I32_div_u_s(r, as)
	if uint32(r-146096) < uint32(as) {
		goto N
	}
	s = a7
O:
	L = s*-36524 + r
	at = 1461
	a8 = base.I32_div_s(L, at)
	if uint32(L-36525) < uint32(at) {
		goto P
	}
	t = a8
Q:
	N = t*-1461 + L
	au = 365
	a9 = base.I32_div_s(N, au)
	if uint32(N-1460) < uint32(au) {
		goto R
	}
	u = a9
S:
	av = 31
	aY = base.I64_rem_s(V+3, int64(7))
	g = u*-365 + N
	aw = 0
	if av <= g {
		goto T
	}
	v = aw
	aB = g
U:
	ba = base.B2i32(9 < uint32(v))
	aZ = (W>>(uint(aV)%64)+aX)*400 + base.I64_extend_i32_s(t<<2+s*100+u) + base.I64_extend_i32_u(ba)
	if uint64(aZ-2147483548) < 18446744069414584320 {
		R = aq
		goto c
	}
	Q = 0
	aC = 306
	if g < aC {
		goto V
	}
	aD = g - aC
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	aE = base.I32_wrap_i64(aY)
	if aY < 0 {
		goto X
	}
	aF = aE
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB + 1
	aG = base.I32_wrap_i64(U)
	if U < 0 {
		goto Z
	}
	w = aG
aa:
	bb = base.I32_div_u_s(w, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aZ) + 100
	aH = 60
	aI = base.I32_div_u_s(w, aH)
	bc = base.I32_rem_u_s(aI, aH)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc
	if 9 < uint32(v) {
		goto ab
	}
	aJ = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ + v
	*(*int32)(unsafe.Add(a, uint32(d))) = w - aI*60
	R = 0
c:
	if 0 <= R {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 61
	a0 = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return a0
f:
	z = 12
	Y = base.I32_div_s(l, z)
	n = l - Y*z
	if n < 0 {
		goto af
	}
	Z = n
ag:
	A = Z
	x = base.I64_extend_i32_s(Y+n>>31) + aK
	goto g
af:
	Z = n + z
	goto ag
h:
	B = base.I32_wrap_i64(x)
	C = (B - 68) >> 2
	if B&3 == 0 {
		goto ah
	}
	if f == 0 {
		D = C
		goto d
	}
	ab = C
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	D = ab
d:
	aN = base.I64_extend_i32_s(B*31536000 + D*86400 + 2087447296)
	goto m
ah:
	aa = C - 1
	if f == 0 {
		D = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = G
	I = ai
	J = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		H = ah
		I = h
		J = af
		goto b
	}
	G = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a2 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a2
	i = ae
e:
	if i != 0 {
		goto aj
	}
	E = h
	F = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = K + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(q))) = 18666598
	goto y
z:
	aO = base.I64_extend_i32_s(a5 - an)
	goto A
B:
	aP = aO
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(q))) = 18666598
	goto K
L:
	r = ar + 146097
	goto M
N:
	s = 3
	goto O
P:
	t = 24
	goto Q
R:
	u = 3
	goto S
T:
	O = aw
	ax = g
	ay = av
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	az = O + 1
	P = ax - ay
	aA = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[107]))))
	if aA <= P {
		O = az
		ax = P
		ay = aA
		goto an
	}
	v = az
	aB = P
	goto U
V:
	aD = g + base.B2i32(u == Q)&(base.B2i32(s == Q)|base.B2i32(t != Q)) + 59
	goto W
X:
	aF = aE + 7
	goto Y
Z:
	w = aG + 86400
	goto aa
ab:
	aJ = -10
	goto ac
ad:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	a0 = aQ
	goto ae
}
func Fn9773(m *base.Module, l0 int32, l1 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, d, a, D, E, o, p, ae, af, ag, F, G, H, ah, ai, h float64
	var r, aj, ak, al, am, an, s, I, t, J, i, K, L, N, O, P float64
	var e, q, ao, ap, aq, Q, R, S, ar, as, j, u, at, au, av, aw float64
	var ax, v, T, w, U, k, V, W, X, Y, Z, f float64
	var x, y, ay, z, A, B, az, C int64
	var l, aa, ab, n, ac, ad int32
	g = base.F64_abs(l1)
	if uint32(l0) <= 1072955391 {
		goto e
	}
	a = base.F64_div(float64(1), base.F64_mul(l1, l1))
	if uint32(l0) <= 1074191212 {
		goto f
	}
	D = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-483.5191916086514)), float64(-1025.0951316110772))), float64(-637.5664433683896))), float64(-160.63638485582192))), float64(-17.757954917754752))), float64(-0.799283237680523))), float64(-0.0098649429247001))
	E = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-22.44095244658582)), float64(474.52854120695537))), float64(2553.0504064331644))), float64(3199.8582195085955))), float64(1536.729586084437))), float64(325.7925129965739))), float64(30.33806074348246))
g:
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & 9223372032559808512)
	p = base.F64_add(base.F64_mul(base.F64_sub(o, g), base.F64_add(g, o)), base.F64_div(D, base.F64_add(base.F64_mul(a, E), float64(1))))
	x = base.I64_reinterpret_f64(p)
	l = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(l-969) < 63 {
		goto h
	}
	if uint32(l) < 969 {
		goto i
	}
	if uint32(l) < 1033 {
		aa = 0
		goto c
	}
	if x == -4503599627370496 {
		goto j
	}
	if l == 2047 {
		goto k
	}
	if x < 0 {
		goto l
	}
	m.StepsLeft = c - 1
	af = Fn9776(m, 0)
	b = m.M
	c = m.StepsLeft
	e = af
a:
	q = base.F64_sub(float64(-0.5625), base.F64_mul(o, o))
	A = base.I64_reinterpret_f64(q)
	n = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if uint32(n-969) < 63 {
		goto m
	}
	if uint32(n) < 969 {
		goto n
	}
	if uint32(n) < 1033 {
		ac = 0
		goto d
	}
	if A == -4503599627370496 {
		goto o
	}
	if n == 2047 {
		goto p
	}
	if A < 0 {
		goto q
	}
	m.StepsLeft = c - 1
	ap = Fn9776(m, 0)
	b = m.M
	c = m.StepsLeft
	f = ap
b:
	m.StepsLeft = c
	return base.F64_div(base.F64_mul(e, f), g)
e:
	d = base.F64_add(g, float64(-1))
	m.StepsLeft = c
	return base.F64_sub(float64(0.15493708848953247), base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.002166375594868791)), float64(0.035478304325618236))), float64(-0.11089469428239668))), float64(0.31834661990116175))), float64(-0.3722078760357013))), float64(0.41485611868374833))), float64(-0.0023621185607526594)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.011984499846799107)), float64(0.01363708391202905))), float64(0.12617121980876164))), float64(0.07182865441419627))), float64(0.540397917702171))), float64(0.10642088040084423))), float64(1))))
f:
	D = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-9.814329344169145)), float64(-81.2874355063066))), float64(-184.60509290671104))), float64(-162.39666946257347))), float64(-62.375332450326006))), float64(-10.558626225323291))), float64(-0.6938585727071818))), float64(-0.009864944034847148))
	E = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-0.0604244152148581)), float64(6.570249770319282))), float64(108.63500554177944))), float64(429.00814002756783))), float64(645.3872717332679))), float64(434.56587747522923))), float64(137.65775414351904))), float64(19.651271667439257))
	goto g
c:
	ag = *(*float64)(unsafe.Add(b, _consts[108]))
	F = *(*float64)(unsafe.Add(b, _consts[109]))
	G = base.F64_add(base.F64_mul(p, ag), F)
	H = base.F64_sub(G, F)
	ah = *(*float64)(unsafe.Add(b, _consts[110]))
	ai = *(*float64)(unsafe.Add(b, _consts[111]))
	h = base.F64_add(base.F64_mul(H, ah), base.F64_add(base.F64_mul(H, ai), p))
	r = base.F64_mul(h, h)
	aj = *(*float64)(unsafe.Add(b, _consts[112]))
	ak = *(*float64)(unsafe.Add(b, _consts[113]))
	al = *(*float64)(unsafe.Add(b, _consts[114]))
	am = *(*float64)(unsafe.Add(b, _consts[115]))
	y = base.I64_reinterpret_f64(G)
	ab = base.I32_wrap_i64(y) << 4 & 2032
	an = *(*float64)(unsafe.Add(b, uint32(ab)+uint32(_consts[116])))
	s = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(h, aj), ak)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(h, al), am)), base.F64_add(an, h)))
	ay = *(*int64)(unsafe.Add(b, uint32(ab)+uint32(_consts[117])))
	z = ay + y<<45
	if aa == 0 {
		goto r
	}
	P = base.F64_reinterpret_i64(z)
	e = base.F64_add(base.F64_mul(P, s), P)
	goto a
h:
	aa = l
	goto c
i:
	e = float64(1)
	goto a
j:
	e = float64(0)
	goto a
k:
	e = base.F64_add(p, float64(1))
	goto a
l:
	m.StepsLeft = c - 1
	ae = Fn9775(m, 0)
	b = m.M
	c = m.StepsLeft
	e = ae
	goto a
r:
	if y&2147483648 == 0 {
		goto s
	}
	t = base.F64_reinterpret_i64(z + 4602678819172646912)
	J = base.F64_mul(t, s)
	i = base.F64_add(J, t)
	if base.F64_lt(i, float64(1)) != 0 {
		goto t
	}
	N = i
u:
	O = base.F64_mul(N, float64(2.2250738585072014e-308))
v:
	e = O
	goto a
s:
	I = base.F64_reinterpret_i64(z - 4544132024016830464)
	O = base.F64_mul(base.F64_add(base.F64_mul(I, s), I), float64(5.486124068793689e+303))
	goto v
t:
	K = float64(1)
	L = base.F64_add(i, K)
	N = base.F64_add(base.F64_add(L, base.F64_add(base.F64_add(J, base.F64_sub(t, i)), base.F64_add(i, base.F64_sub(K, L)))), float64(-1))
	goto u
d:
	aq = *(*float64)(unsafe.Add(b, _consts[108]))
	Q = *(*float64)(unsafe.Add(b, _consts[109]))
	R = base.F64_add(base.F64_mul(q, aq), Q)
	S = base.F64_sub(R, Q)
	ar = *(*float64)(unsafe.Add(b, _consts[110]))
	as = *(*float64)(unsafe.Add(b, _consts[111]))
	j = base.F64_add(base.F64_mul(S, ar), base.F64_add(base.F64_mul(S, as), q))
	u = base.F64_mul(j, j)
	at = *(*float64)(unsafe.Add(b, _consts[112]))
	au = *(*float64)(unsafe.Add(b, _consts[113]))
	av = *(*float64)(unsafe.Add(b, _consts[114]))
	aw = *(*float64)(unsafe.Add(b, _consts[115]))
	B = base.I64_reinterpret_f64(R)
	ad = base.I32_wrap_i64(B) << 4 & 2032
	ax = *(*float64)(unsafe.Add(b, uint32(ad)+uint32(_consts[116])))
	v = base.F64_add(base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(j, at), au)), base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(j, av), aw)), base.F64_add(ax, j)))
	az = *(*int64)(unsafe.Add(b, uint32(ad)+uint32(_consts[117])))
	C = az + B<<45
	if ac == 0 {
		goto w
	}
	Z = base.F64_reinterpret_i64(C)
	f = base.F64_add(base.F64_mul(Z, v), Z)
	goto b
m:
	ac = n
	goto d
n:
	f = float64(1)
	goto b
o:
	f = float64(0)
	goto b
p:
	f = base.F64_add(q, float64(1))
	goto b
q:
	m.StepsLeft = c - 1
	ao = Fn9775(m, 0)
	b = m.M
	c = m.StepsLeft
	f = ao
	goto b
w:
	if B&2147483648 == 0 {
		goto x
	}
	w = base.F64_reinterpret_i64(C + 4602678819172646912)
	U = base.F64_mul(w, v)
	k = base.F64_add(U, w)
	if base.F64_lt(k, float64(1)) != 0 {
		goto y
	}
	X = k
z:
	Y = base.F64_mul(X, float64(2.2250738585072014e-308))
A:
	f = Y
	goto b
x:
	T = base.F64_reinterpret_i64(C - 4544132024016830464)
	Y = base.F64_mul(base.F64_add(base.F64_mul(T, v), T), float64(5.486124068793689e+303))
	goto A
y:
	V = float64(1)
	W = base.F64_add(k, V)
	X = base.F64_add(base.F64_add(W, base.F64_add(base.F64_add(U, base.F64_sub(w, k)), base.F64_add(k, base.F64_sub(V, W)))), float64(-1))
	goto z
}
