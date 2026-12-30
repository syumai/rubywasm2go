package p126

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p116"
	"math"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, u, v, g, w, ai, x, y, z, h, A, aj, B, C, i, D int32
	var ak, al, am, E, F, an, G, H, j, I, ao, J, K, L, k, N int32
	var ap, O, P, l, Q, aq, ar, as, R, S, at, d, au, c, av, n int32
	var T, U, V, W, X, o, Y, Z, aa, p, ab, aw, q, r, ac, ax int32
	var s, e, ad, ae, t, f, af, ag int64
	_ = au
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if u < 0 {
		v = ah
	} else {
		v = u
	}
	if v != 0 {
		s = base.I64_extend_i32_u(l1)<<3 | 2
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		if g != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if ai+10 <= w {
				i = g
			} else {
				x = g
				y = w
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					z = y << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
					m.StepsLeft = b - 1
					h = Fn12695(m, x, z)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = h
					A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if A < aj+10 {
						x = h
						y = A
						continue
					}
					break
					break
				}
				i = h
			}
		} else {
			B = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
			m.StepsLeft = b - 1
			C = Fn12689(m, B)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = C
			i = C
		}
		if 128 <= uint64(s) {
			e = s
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + 1
				ak = *(*int32)(unsafe.Add(a, uint32(l0)))
				al = base.I32_wrap_i64(e) | 128
				*(*uint8)(unsafe.Add(a, uint32(D+ak))) = uint8(al)
				ad = int64(uint64(e) >> 7)
				if 16383 < uint64(e) {
					e = ad
					continue
				}
				break
				break
			}
			am = *(*int32)(unsafe.Add(a, uint32(l0)))
			ae = ad
			E = am
		} else {
			ae = s
			E = i
		}
		F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
		*(*uint8)(unsafe.Add(a, uint32(E+F))) = uint8(ae)
		an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		G = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
		if G < 0 {
			H = an
		} else {
			H = G
		}
		t = base.I64_extend_i32_u(H)
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if j != 0 {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if ao+10 <= I {
				l = j
			} else {
				J = j
				K = I
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					L = K << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
					m.StepsLeft = b - 1
					k = Fn12695(m, J, L)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = k
					N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if N < ap+10 {
						J = k
						K = N
						continue
					}
					break
					break
				}
				l = k
			}
		} else {
			O = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
			m.StepsLeft = b - 1
			P = Fn12689(m, O)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = P
			l = P
		}
		if 128 <= uint64(t) {
			f = t
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q + 1
				aq = *(*int32)(unsafe.Add(a, uint32(l0)))
				ar = base.I32_wrap_i64(f) | 128
				*(*uint8)(unsafe.Add(a, uint32(Q+aq))) = uint8(ar)
				af = int64(uint64(f) >> 7)
				if 16383 < uint64(f) {
					f = af
					continue
				}
				break
				break
			}
			as = *(*int32)(unsafe.Add(a, uint32(l0)))
			ag = af
			R = as
		} else {
			ag = t
			R = l
		}
		S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + 1
		*(*uint8)(unsafe.Add(a, uint32(R+S))) = uint8(ag)
		at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
		au = base.B2i32(d < 0)
		if d < 0 {
			c = at
		} else {
			c = d
		}
		av = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		if n != 0 {
			T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if U+c <= T {
				q = n
				r = U
			} else {
				V = T
				W = n
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					X = V << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
					m.StepsLeft = b - 1
					o = Fn12695(m, W, X)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = o
					Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if Y < Z+c {
						V = Y
						W = o
						continue
					}
					break
					break
				}
				q = o
				r = Z
			}
		} else {
			aa = 128
			if c <= aa {
				p = aa
			} else {
				p = c
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
			m.StepsLeft = b - 1
			ab = Fn12690(m, p)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = ab
			aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			q = ab
			r = aw
		}
		if c != 0 {
			if d < 0 {
				ac = av
			} else {
				ac = l2
			}
			base.MemoryCopy(m, q+r, ac, c)
		} else {
		}
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bw, bx, by, bz, bA, k, bB, bC, bD, bE, bF, bG, bH, aN, c int32
	var e, L, f, g, h, bI, bJ, bK, bL, bM, bN, bO, l, bP, N, bQ int32
	var aO, O, bR, P, p, bS, aP, bT, Q, aj, ak, bU, aQ, aR, bV, bW int32
	var bX, bY, bZ, al, b0, b1, b2, z, am, aS, b3, b4, b5, b6, b7, b8 int32
	var b9, an, ca, cb, R, aT, cc, aU, aV, cd, ce, cf, cg, ao, ch, aW int32
	var ci, cj, aX, aY, ck, cl, cm, cn, co, cp, ap, cq, cr, cs, ct, cu int32
	var aZ, cv, cw, S, aq, ar, as, cx, at, cy, cz, cA, cB, cC, au, cD int32
	var cE, cF, d, a0, A, cG, cH, cI, cJ, cK, cL, cM, B, cN, C, cO int32
	var T, U, V, cP, a1, cQ, a2, cR, cS, cT, a3, q, cU, cV, W, a4 int32
	var cW, a5, cX, cY, cZ, a6, c0, X, Y, c1, a7, c2, c3, c4, Z, aa int32
	var c5, c6, c7, ab, ac, ad, c8, c9, da, db, dc, dd, av, de, df, dg int32
	var ae, a8, dh, a9, di, ba, bb, j, bc, i, n, bd, dj, af, be, dk int32
	var dl, bf, bg, dm, dn, ag, D, do, dp, dq, aw, dr, ax, ay, az, aA int32
	var aB, ds, dt, du, bh, aC, ah, aD, aE, aF, aG, dv, E, F, G, H int32
	var I, J, dw, bi, dx, dy, dz, dA, dB, aH, dC, dD, dE, K, aI, bj int32
	var dF, dG, dH, dI, dJ, dK, dL, aJ, dM, dN, ai, bk, dO, bl, bm, dP int32
	var dQ, dR, dS, aK, dT, bn, dU, dV, bo, bp, dW, dX, dY, dZ, d0, d1 int32
	var aL, d2, d3, d4, d5, d6, bq, br, bs, bt, bu, bv, d7, d8, aM, d9 int32
	var ea, eb, r, s, t, u, v, w, x, ec, ed, ee, ef, eg, eh, o int32
	var ei, ej, ek int32
	y = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	aN = l0
	c = l1
	e = l2
	L = y
	f = y
	g = y
	h = y
k:
	bI = m.G1
	if bI == 2 {
		goto l
	}
	l = y
m:
	bP = m.G1
	if bP != 0 {
		goto n
	}
	N = base.B2i32(e == 0)
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	P = N
	p = L
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	ak = P
s:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(l == aQ) != 0 {
		goto t
	}
u:
	cu = m.G1
	if cu == 0 {
		goto v
	}
	aZ = ak
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	ar = aZ
	as = p
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
	a9 = ar
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	ba = as
	bb = f
	j = h
C:
	bc = a9
	i = ba
	n = bb
	bd = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto E
	}
	ag = bc
	D = bd
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	aw = ag
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	ax = aw
	ay = i
	az = n
	aA = D
	aB = j
J:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	bh = c
L:
	aC = ax
	ah = bh
	aD = ay
	aE = az
	aF = aA
	aG = aB
f:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	E = aC
	F = ah
	G = aD
	H = aE
	I = aF
	J = aG
d:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	bq = E
	br = F
	bs = G
	bt = H
	bu = I
	bv = J
Q:
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	aM = bq
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = bB
	c = bH
	e = bC
	L = bD
	f = bE
	g = bG
	h = bF
	goto k
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = x
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = v
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 28
	m.StepsLeft = b
	return 0
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto m
n:
	N = aN
	goto o
p:
	if N != 0 {
		E = N
		F = c
		G = L
		H = f
		I = g
		J = h
		goto d
	}
	aO = e & 3
	if aO != 0 {
		E = aO
		F = c
		G = L
		H = f
		I = g
		J = h
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = base.B2i32(O&31 != 7)
	if O&31 != 7 {
		E = bR
		F = c
		G = O
		H = f
		I = g
		J = h
		goto d
	}
	P = base.B2i32(c == 0)
	p = O
	goto q
r:
	if P != 0 {
		aj = P
		goto g
	}
	aP = c & 3
	if aP != 0 {
		aj = aP
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bT&31 - 7
	switch Q {
	case 0:
		ax = Q
		ay = p
		az = f
		aA = g
		aB = h
		goto J
	case 1:
		aZ = Q
		goto w
	default:
		aj = Q
	}
g:
	ak = aj
	goto s
t:
	aR = 0
	bV = m.G1
	if bV == 2 {
		goto W
	}
	z = c
	am = 8
	aS = aR
X:
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	an = aR
Z:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto aa
	}
	R = base.B2i32(z != 10)
ab:
	if R != 0 {
		goto ac
	}
	aT = 1
ad:
	if aT != 0 {
		goto ae
	}
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	ao = R
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(an == 1) != 0 {
		goto ai
	}
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
al:
	ct = m.G1
	if ct == 1 {
		r = ak
		s = c
		t = p
		u = f
		v = g
		w = h
		x = 0
		goto a
	}
	goto u
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	b1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	z = b0
	am = b1
	aS = b2
	goto X
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aY
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = z
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aX
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	goto al
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	an = b9
	goto Z
aa:
	R = aS
	goto ab
ac:
	aT = ca
	goto ad
ae:
	cc = m.G1
	aU = 0
	if base.B2i32(cc == aU)|base.B2i32(an == aU) != 0 {
		goto am
	}
an:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
	goto af
am:
	aV = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, aV)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aX = R
		aY = aV
		goto h
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	cg = Fn5080(m, z)
	a = m.M
	b = m.StepsLeft
	ao = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5079(m, z, ao, am)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ci = m.G1
	if ci == aW {
		aX = ao
		aY = aW
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if p&8192 != 0 {
		goto ap
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = cw
aq:
	aq = S & 1
	if aq != 0 {
		bq = aq
		br = c
		bs = S
		bt = f
		bu = g
		bv = h
		goto Q
	}
	ar = aq
	as = S
	goto y
ap:
	S = int32(uint32(p) >> 15)
	goto aq
z:
	at = 0
	cy = m.G1
	if cy == 2 {
		goto ar
	}
	d = c
	a0 = at
	A = at
as:
	cG = m.G1
	if cG == 2 {
		goto at
	}
	B = at
au:
	cN = m.G1
	if cN != 0 {
		goto av
	}
	C = base.B2i32(d == 0)
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	U = C
	V = A
ay:
	cP = m.G1
	if V != 0 {
		goto az
	}
	a1 = 1
aA:
	if a1 != 0 {
		goto aB
	}
	q = U
aC:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto aD
	}
	W = base.B2i32(uint32(q) < 33554432)
aE:
	if W != 0 {
		goto aF
	}
	a4 = 1
aG:
	if a4 != 0 {
		goto aH
	}
aI:
	cZ = m.G1
	if cZ == 0 {
		goto aJ
	}
	X = q
	Y = W
aK:
	c1 = m.G1
	if Y != 0 {
		goto aL
	}
	a7 = 1
aM:
	if a7 != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	Z = X
	aa = Y
e:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(B == 3) != 0 {
		goto aQ
	}
aR:
	c7 = m.G1
	if c7 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = 1
	dh = m.G1
	if dh == a8 {
		r = ar
		s = c
		t = as
		u = f
		v = g
		w = h
		x = a8
		goto a
	}
	a9 = ae
	goto A
ar:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	cE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	d = cD
	a0 = cE
	A = cF
	goto as
c:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ad
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ac
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	ae = 0
	goto b
at:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	B = cM
	goto au
av:
	C = a0
	goto aw
ax:
	if C != 0 {
		Z = C
		aa = A
		goto e
	}
	if d&3 != 0 {
		Z = C
		aa = A
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&2048 != 0 {
		Z = T
		aa = A
		goto e
	}
	U = T
	V = base.B2i32(T&16415 != 16389)
	goto ay
az:
	a1 = cP
	goto aA
aB:
	cQ = m.G1
	a2 = 0
	if base.B2i32(cQ == a2)|base.B2i32(B == a2) != 0 {
		goto aT
	}
aU:
	cS = m.G1
	if cS != 0 {
		goto aV
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = cT
aW:
	q = a3
	goto aC
aT:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ab = U
		ac = V
		ad = 0
		goto c
	}
	goto aU
aV:
	a3 = U
	goto aW
aD:
	W = V
	goto aE
aF:
	a4 = cU
	goto aG
aH:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(B == 1) != 0 {
		goto aX
	}
aY:
	cY = m.G1
	if cY == 0 {
		goto aZ
	}
	goto aI
aX:
	m.StepsLeft = b - 1
	Fn5944(m, d, 2895, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cX = m.G1
	if cX == a5 {
		ab = q
		ac = W
		ad = a5
		goto c
	}
	goto aY
aZ:
	ae = d
	goto b
aJ:
	if q&32768 != 0 {
		a6 = d + 16
		m.StepsLeft = b - 1
		Fn9378(m, a6)
		a = m.M
		b = m.StepsLeft
		c0 = *(*int32)(unsafe.Add(a, uint32(d)))
		X = a6
		Y = base.B2i32(c0&-33521664 != 32768)
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q & 16809983
	ae = d
	goto b
aL:
	a7 = c1
	goto aM
aN:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(B == 2) != 0 {
		goto a0
	}
a1:
	goto aO
a0:
	m.StepsLeft = b - 1
	Fn9421(m, X)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ab = X
		ac = Y
		ad = 2
		goto c
	}
	goto a1
aP:
	ae = d
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		ab = Z
		ac = aa
		ad = 3
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ba = 0
	bb = 4
	j = e + 12
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af&8192 == 0 {
		goto a2
	}
	if uint32(int32(uint32(af)>>15)&127) <= uint32(i) {
		aC = j
		ah = c
		aD = i
		aE = n
		aF = af
		aG = j
		goto f
	}
	bf = j
a3:
	bg = bf + n
	dm = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	dn = *(*int32)(unsafe.Add(a, uint32(bg)))
	ag = dn
	D = dm
	goto F
a2:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	dk = base.B2i32(be <= i)
	if be <= i {
		aC = dk
		ah = c
		aD = i
		aE = n
		aF = af
		aG = j
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bf = dl
	goto a3
G:
	m.StepsLeft = b - 1
	dp = Fn5990(m, c, D, ag)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = ag
		s = c
		t = i
		u = n
		v = D
		w = j
		x = 2
		goto a
	}
	aw = dp
	goto H
I:
	bc = aw
	i = i + 2
	n = n + 8
	bd = D
	goto D
K:
	m.StepsLeft = b - 1
	dt = Fn4033(m, c, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = ax
		s = c
		t = ay
		u = az
		v = aA
		w = aB
		x = 3
		goto a
	}
	bh = dt
	goto L
M:
	m.StepsLeft = b
	return ah
N:
	bi = 0
	dx = m.G1
	if dx == 2 {
		goto a4
	}
	K = e
	aI = 7
	bj = bi
a5:
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	aJ = bi
a7:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto a8
	}
	ai = base.B2i32(K != 10)
a9:
	if ai != 0 {
		goto ba
	}
	bk = 1
bb:
	if bk != 0 {
		goto bc
	}
bd:
	dR = m.G1
	if dR == 0 {
		goto be
	}
	aK = ai
bf:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aJ == 1) != 0 {
		goto bg
	}
bh:
	dV = m.G1
	if dV == 0 {
		goto bi
	}
bj:
	d5 = m.G1
	if d5 == 1 {
		r = E
		s = F
		t = G
		u = H
		v = I
		w = J
		x = 4
		goto a
	}
	goto O
a4:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	dD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	K = dC
	aI = dD
	bj = dE
	goto a5
i:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bp
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bo
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto bj
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aJ = dL
	goto a7
a8:
	ai = bj
	goto a9
ba:
	bk = dM
	goto bb
bc:
	dO = m.G1
	bl = 0
	if base.B2i32(dO == bl)|base.B2i32(aJ == bl) != 0 {
		goto bk
	}
bl:
	dQ = m.G1
	if dQ == 0 {
		goto bm
	}
	goto bd
bk:
	bm = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, bm)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bo = ai
		bp = bm
		goto i
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	dS = Fn5080(m, K)
	a = m.M
	b = m.StepsLeft
	aK = dS
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5079(m, K, aK, aI)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dU = m.G1
	if dU == bn {
		bo = aK
		bp = bn
		goto i
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = d8
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, aM, 25189265, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		r = aM
		s = br
		t = bs
		u = bt
		v = bu
		w = bv
		x = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn612(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bc, bd, be, bf, bg, r, bh, bi, bj, bk, bl, bm, c, s, at int32
	var J, au, t, bn, bo, bp, bq, br, bs, bt, f, bu, bv, av, h, e int32
	var bw, K, aw, ax, L, X, g, bx, x, ay, Y, Z, aa, by, az, bz int32
	var bA, aA, aB, bB, aC, bC, y, N, aD, aE, u, i, aF, bD, z, bE int32
	var ab, bF, bG, bH, bI, bJ, A, bK, bL, bM, bN, B, d, aG, aH, bO int32
	var bP, bQ, bR, bS, bT, bU, O, bV, bW, aI, bX, P, v, bY, aJ, aK int32
	var bZ, b0, Q, b1, b2, C, b3, b4, aL, b5, R, b6, aM, aN, aO, b7 int32
	var b8, aP, aQ, b9, ac, ca, cb, ad, ae, af, cc, cd, ce, cf, cg, ch int32
	var D, ci, cj, ck, aR, cl, cm, S, cn, co, cp, T, cq, aS, ag, cr int32
	var cs, U, ct, cu, cv, ah, aT, cw, E, F, G, H, I, cx, aU, cy int32
	var cz, cA, cB, cC, aV, cD, cE, ai, aW, cF, cG, cH, cI, cJ, cK, cL int32
	var aX, cM, cN, aj, cO, ak, al, cP, aY, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, aZ, cY, cZ, c0, c1, c2, V, am, an, ao, ap, c3, c4, c5, a0 int32
	var a1, a2, a3, a4, c6, a5, c7, c8, c9, da, db, dc, dd, a6, de, df int32
	var dg, dh, di, dj, dk, a7, dl, dm, aq, dn, a8, a9, do, dp, dq, dr int32
	var ds, dt, du, ba, dv, dw, dx, dy, dz, dA, dB, j, k, l, n, o int32
	var p, dC, dD, dE, dF, dG, dH, w, dI, dJ, dK int32
	var dL, ar, dM, dN, W, dO, as, bb, dP int64
	q = 0
	bc = m.G1
	if bc == 2 {
		goto e
	}
	c = l0
	s = q
	at = q
	J = q
	au = q
	t = q
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	f = q
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	h = at
	e = au
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	L = h
	X = J
	g = t
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	Z = s
	aa = X
n:
	by = m.G1
	az = 0
	if base.B2i32(by == az)|base.B2i32(f == az) != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aA = Z
	aB = aa
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	aE = aA
	u = L
	i = aB
t:
	aF = aE
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = m.G1
	if bD != 0 {
		goto v
	}
	z = e + 16
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	S = z
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	T = S
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	ag = T
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	U = c
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	ah = U
	aT = ag
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	E = ah
	F = aT
	G = u
	H = i
	I = g
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	V = E
	am = F
	an = G
	ao = H
	ap = I
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	a0 = V
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
T:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	dB = m.G1
	if dB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bh
	s = bl
	at = bm
	J = bi
	au = bj
	t = bk
	goto f
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = p
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return 0
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto h
i:
	bv = m.G0
	av = bv - 32
	m.G0 = av
	h = base.B2i32(c == 0)
	e = av
	goto j
k:
	if h != 0 {
		E = c
		F = s
		G = h
		H = J
		I = t
		goto c
	}
	if c&3 != 0 {
		E = c
		F = s
		G = h
		H = J
		I = t
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&2048 != 0 {
		E = c
		F = s
		G = h
		H = K
		I = t
		goto c
	}
	if K&31 != 12 {
		V = c
		am = s
		an = h
		ao = K
		ap = t
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = aw & -2
	L = ax
	X = ax
	g = aw
	goto l
m:
	x = X
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 25612324)
	if x == 25612324 {
		aA = ay
		aB = x
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if Y != 0 {
		x = Y
		goto X
	}
	Z = ay
	aa = Y
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, L, 25612324)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = c
		k = Z
		l = L
		n = aa
		o = g
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = c + 20
	if g&1 == 0 {
		goto Y
	}
	y = aC
Z:
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = base.B2i32(N == 0)
	if N == 0 {
		a0 = c
		a1 = aD
		a2 = y
		a3 = N
		a4 = g
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
	aE = aD
	u = y
	i = N
	goto t
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	y = bC
	goto Z
v:
	z = aF
	goto w
x:
	ab = 0
	bF = m.G1
	if bF == 2 {
		goto aa
	}
	B = z
	d = i
	aG = ab
	aH = ab
	ar = 0
ab:
	bO = m.G1
	if bO == 2 {
		goto ac
	}
	O = ab
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	P = aG
	v = aH
af:
	bY = m.G1
	aJ = 0
	if base.B2i32(bY == aJ)|base.B2i32(O == aJ) != 0 {
		goto ag
	}
	W = ar
ah:
	b0 = m.G1
	if b0 != 0 {
		goto ai
	}
	Q = base.B2i32(W < 0)
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	C = Q
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(O == 1) != 0 {
		goto am
	}
	R = v
an:
	b6 = m.G1
	aM = 0
	if base.B2i32(b6 == aM)&base.B2i32(aM <= R) != 0 {
		aP = C
		aQ = R
		goto ao
	}
	aN = C
	aO = R
ap:
	b7 = m.G1
	if b7 == 0 {
		goto aq
	}
	aP = aN
	aQ = aO
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
as:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(O == 2) != 0 {
		goto at
	}
b:
	aR = 1
	cl = m.G1
	if cl == aR {
		j = c
		k = z
		l = u
		n = i
		o = g
		p = aR
		goto a
	}
	goto y
aa:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bK
	d = bN
	aG = bL
	aH = bM
	ar = dL
	goto ab
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = af
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	goto b
ac:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto ad
ae:
	if d != 0 {
		aI = d + 44
		base.MemoryFill(m, aI, int32(0), int32(1024))
		bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
		P = bX
		v = aI
		goto af
	}
	m.StepsLeft = b - 1
	bW = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW))) = 28
	dM = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(B))) = dM
	goto b
ag:
	aK = 0
	m.StepsLeft = b - 1
	dN = Fn12438(m, P, 0, aK)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ad = P
		ae = v
		as = ar
		af = aK
		goto d
	}
	W = dN
	goto ah
ai:
	Q = P
	goto aj
ak:
	if Q != 0 {
		aN = Q
		aO = v
		goto ap
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = b2
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn12441(m, C, v, 1024)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b5 = m.G1
	if b5 == aL {
		ad = C
		ae = v
		as = W
		af = aL
		goto d
	}
	R = b4
	goto an
aq:
	dO = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(B))) = dO
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8 | 2
	goto b
ar:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	goto as
at:
	m.StepsLeft = b - 1
	Fn248(m, B, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		ad = aP
		ae = aQ
		as = W
		af = 2
		goto d
	}
	goto b
z:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bb
	if base.I32_wrap_i64(bb) == 0 {
		ah = c
		aT = z
		goto K
	}
	dP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dP
	S = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn245(m, i, S)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = c
		k = S
		l = u
		n = i
		o = g
		p = 2
		goto a
	}
	T = co
	goto C
D:
	aS = base.B2i32(T == 0)
	if T == 0 {
		aF = aS
		goto u
	}
	ag = aS
	goto E
F:
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	U = cs
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, U, 25291056, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = U
		k = ag
		l = u
		n = i
		o = g
		p = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	m.G0 = e + 32
	m.StepsLeft = b
	return ah
M:
	aU = 0
	cy = m.G1
	if cy == 2 {
		goto au
	}
	ai = 25315631
	aW = aU
av:
	cF = m.G1
	if cF == 2 {
		goto aw
	}
	aX = aU
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
	ak = ai
	al = aW
az:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(aX == aY) != 0 {
		goto aA
	}
aB:
	cR = m.G1
	if cR == 0 {
		goto aC
	}
aD:
	c1 = m.G1
	if c1 == 1 {
		j = E
		k = F
		l = G
		n = H
		o = I
		p = 4
		goto a
	}
	goto N
au:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ai = cD
	aW = cE
	goto av
aE:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	goto aD
aw:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aX = cL
	goto ax
ay:
	cN = m.G0
	aj = cN - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	cO = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = cO
	al = aj
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25202846, al)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5077(m, V, 25237804)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = V
		k = am
		l = an
		n = ao
		o = ap
		p = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a5 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	a6 = a5
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	a7 = a5
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	aq = a6
aK:
	dn = m.G1
	a8 = 0
	if base.B2i32(dn == a8)|base.B2i32(a7 == a8) != 0 {
		goto aL
	}
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
aO:
	dA = m.G1
	if dA == 1 {
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = 6
		goto a
	}
	goto V
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a6 = dd
	goto aG
aP:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = a9
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + ba
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aq
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + ba
	goto aO
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a7 = dk
	goto aI
aJ:
	dm = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = dm
	goto aK
aL:
	a9 = 0
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25269732, a9)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn786(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, v, aR, aS, aT, aU, aV, j, L, ad, ae int32
	var w, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, af, A, c, a5, ag int32
	var ah, d, a6, a7, B, a8, ai, N, a9, ba, bb, bc, bd, O, be, bf int32
	var bg, e, P, aj, bh, bi, bj, bk, bl, bm, bn, Q, bo, ak, R, k int32
	var bp, bq, br, al, am, bs, an, bt, bu, S, bv, T, bw, bx, ao, by int32
	var ap, C, bz, aq, ar, bA, bB, bC, bD, bE, bF, U, bG, bH, bI, as int32
	var bJ, D, bK, at, bL, au, bM, bN, l, av, aw, ax, V, W, bO, bP int32
	var E, bQ, ay, bR, bS, h, az, f, bT, bU, F, bV, bW, bX, bY, bZ int32
	var b0, aA, b1, b2, G, X, b3, b4, b5, b6, b7, b8, b9, ca, aB, cb int32
	var cc, aC, cd, ce, cf, cg, ch, ci, cj, aD, ck, cl, cm, aE, cn, i int32
	var co, n, cp, cq, cr, x, Y, aF, o, aG, H, I, Z, cs, ct, cu int32
	var aH, y, aa, cv, aI, cw, J, K, ab, cx, cy, cz, cA, aJ, aK, aL int32
	var cB, cC, ac, cD, cE, cF, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	j = l0
	L = u
	ad = u
	ae = u
	w = u
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	g = u
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	A = ad
	c = ae
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	ag = A
o:
	ah = L
	d = ag
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	B = ah
r:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(g == ai) != 0 {
		goto s
	}
	D = B
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	aw = D
	ax = d
v:
	V = aw
	W = ax
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	E = j
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	h = E
	az = V
	f = W
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	F = az
E:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	i = F
G:
	co = m.G1
	if co != 0 {
		goto H
	}
	n = base.B2i32(i == 0)
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	H = h
	I = i
	Z = n
K:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	aH = H
	y = I
	aa = Z
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	J = aH
	K = y
	ab = aa
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
S:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	aJ = J
	aK = K
	aL = ab
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	ac = aJ
Y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = aR
	L = aV
	ad = aS
	ae = aT
	w = aU
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = a2
	goto k
l:
	a4 = m.G0
	af = a4 - 32
	m.G0 = af
	A = base.B2i32(j == 2)
	c = af
	goto m
n:
	if A != 0 {
		V = L
		W = A
		goto w
	}
	ag = j
	goto o
q:
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	B = a7
	goto r
s:
	N = 0
	a9 = m.G1
	if a9 == 2 {
		goto ac
	}
	e = d
	P = B
	aj = N
ad:
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	Q = N
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	R = N
	k = aj
ah:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto ai
	}
	if R != 0 {
		C = k
		goto c
	}
	if e&3 != 0 {
		C = k
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(br&30 != 2)
aj:
	if al != 0 {
		goto ak
	}
	am = 1
al:
	if am != 0 {
		goto am
	}
	T = e
an:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(Q == 1) != 0 {
		goto ao
	}
	ap = k
ap:
	C = ap
c:
	bz = m.G1
	if bz == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		p = j
		q = B
		r = d
		s = w
		t = 0
		goto a
	}
	D = as
	goto t
ac:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = be
	P = bf
	aj = bg
	goto ad
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	as = 0
	goto d
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Q = bn
	goto af
ag:
	ak = 0
	R = base.B2i32(e == ak)
	k = ak
	goto ah
ai:
	al = R
	goto aj
ak:
	am = bp
	goto al
am:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(Q == an) != 0 {
		goto ar
	}
	S = e
as:
	bv = m.G1
	if bv|S == 0 {
		C = k
		goto c
	}
	T = S
	goto an
ar:
	m.StepsLeft = b - 1
	bt = Fn10629(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aq = e
		ar = 0
		goto e
	}
	S = bt
	goto as
ao:
	m.StepsLeft = b - 1
	bx = Fn10674(m, T, P)
	a = m.M
	b = m.StepsLeft
	ao = 1
	by = m.G1
	if by == ao {
		aq = T
		ar = ao
		goto e
	}
	ap = bx
	goto ap
aq:
	as = C
	goto d
u:
	if D != 0 {
		h = j
		az = D
		f = d
		goto C
	}
	at = 2
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == bL {
		l = at
		goto f
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	if au == 0 {
		l = at
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+52)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+au<<2-4)))
	l = bN
f:
	av = base.B2i32(l != 2)
	if l != 2 {
		ah = av
		d = l
		goto p
	}
	aw = av
	ax = l
	goto v
x:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bP
	goto y
z:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25169681, 0)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bR = m.G1
	if bR == ay {
		p = E
		q = V
		r = W
		s = w
		t = ay
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	F = bU
	goto E
F:
	bW = m.G1
	if bW == 2 {
		goto at
	}
	G = f
	X = F
au:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto av
	}
	aB = 0
aw:
	if base.B2i32(b3 == 0)|base.B2i32(aB == 0) != 0 {
		goto ax
	}
	aC = G
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cn = m.G1
	if cn == 1 {
		p = h
		q = F
		r = f
		s = w
		t = 2
		goto a
	}
	i = aE
	goto G
at:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	G = b1
	X = b2
	goto au
aA:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aE = 0
	goto g
av:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aB = ca
	goto aw
ax:
	m.StepsLeft = b - 1
	cb = Fn10642(m, G, X, 2)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto aA
	}
	aC = cb
	goto ay
az:
	aE = aC
	goto g
H:
	n = w
	goto I
J:
	if n != 0 {
		o = n
		goto b
	}
	if i&3 != 0 {
		o = n
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&31 != 12 {
		o = n
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = cr & -2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 25612808 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if Y != 0 {
		x = Y
		goto aB
	}
	o = Y
b:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	if h == f {
		J = h
		K = aG
		ab = o
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	H = c + 16
	I = aG
	Z = o
	goto K
aC:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aF != 0 {
		aH = h
		y = aF
		aa = x
		goto O
	}
	o = x
	goto b
L:
	m.StepsLeft = b - 1
	Fn5036(m, I, 25168535, H)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = H
		q = I
		r = f
		s = Z
		t = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = base.B2i32(aI != 3)
	if aI != 3 {
		aJ = cw
		aK = y
		aL = aa
		goto W
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return y
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25168584, c)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		p = J
		q = K
		r = f
		s = ab
		t = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cC = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = cC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25233529, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = ac
		q = aK
		r = f
		s = aL
		t = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var B, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, k, g, l, n, b, o, O, P, aK, aL, aM, aN, aO, aP, aQ int32
	var C, aR, aS, Q, aT, p, h, aU, D, R, S, T, q, aV, aW, aX int32
	var E, aY, aZ, a0, F, G, H, a1, r, s, I, i, a2, U, V, a3 int32
	var a4, a5, a6, a7, t, a8, a9, ba, bb, u, J, K, W, bc, bd, be int32
	var bf, bg, bh, bi, X, bj, bk, L, bl, Y, bm, bn, Z, bo, bp, bq int32
	var br, bs, bt, bu, v, bv, bw, bx, aa, by, w, bz, bA, bB, x, y int32
	var bC, N, bD, bE, ab, bF, bG, bH, ac, z, ad, ae, af, ag, bI, bJ int32
	var bK, ah, ai, aj, ak, al, j, A, am, an, bL, ao, bM, bN, bO, ap int32
	var aq, ar, bP, bQ, bR, as, at, au, av, bS, bT, bU, bV, bW, bX, e int32
	var bY, bZ, b0 int32
	var b1, b2 int64
	B = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	k = l1
	g = l2
	l = l3
	n = l4
	b = l5
	o = l6
	O = B
	P = B
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	C = B
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	p = O
	h = P
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	r = k
	s = l
	I = n
	i = o
l:
	a2 = m.G1
	U = 0
	if base.B2i32(a2 == U)|base.B2i32(C == U) != 0 {
		goto m
	}
	w = I
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	x = r
	y = g
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(C == 1) != 0 {
		goto q
	}
	ab = x
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ac = c
	z = ab
	ad = y
	ae = s
	af = w
	ag = i
t:
	bI = m.G1
	if bI != 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ah = bJ
	ai = bK
v:
	aj = ac
	ak = ad
	al = ae
	j = af
	A = ag
	am = ah
	an = ai
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
a:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	k = aJ
	g = aC
	l = aD
	n = aE
	b = aF
	o = aG
	O = aH
	P = aI
	goto f
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = av
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 36
	m.StepsLeft = f
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	C = aQ
	goto h
i:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	p = base.B2i32(aT&4 == 0)
	h = Q
	goto j
k:
	if p == 0 {
		goto z
	}
	D = l
A:
	R = 0
	if k != 0 {
		ac = R
		z = k
		ad = g
		ae = D
		af = n
		ag = o
		goto t
	}
	S = 0
	aj = R
	ak = g
	al = D
	j = n
	A = o
	am = S
	an = S
	goto w
B:
	T = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != aV {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != aW {
		F = 0
		G = q
		H = T
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E + a0
	F = aX
	G = E
	H = aZ
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = a1
	s = F
	I = G
	i = H
	goto l
z:
	if l != 0 {
		goto B
	}
	D = 42
	goto A
C:
	F = 0
	G = q
	H = T
	goto c
m:
	V = 0
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	u = 25178999
	J = 23
	K = r
	W = V
E:
	bc = m.G1
	if bc == 2 {
		goto F
	}
	X = V
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	L = W
I:
	bl = m.G1
	Y = 0
	if base.B2i32(bl == Y)|base.B2i32(X == Y) != 0 {
		goto J
	}
	Z = u
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		as = r
		at = g
		au = I
		av = 0
		goto b
	}
	w = aa
	goto n
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = a8
	J = a9
	K = ba
	W = bb
	goto E
M:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	aa = 0
	goto d
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	X = bi
	goto G
H:
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	L = bk
	goto I
J:
	m.StepsLeft = f - 1
	bm = Fn9473(m, L, u, J, K)
	a = m.M
	f = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto M
	}
	Z = bm
	goto K
L:
	aa = Z
	goto d
o:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bA
	y = bB
	goto p
q:
	N = 1
	m.StepsLeft = f - 1
	bD = Fn10834(m, x, y, N, h)
	a = m.M
	f = m.StepsLeft
	bE = m.G1
	if bE == N {
		as = x
		at = y
		au = w
		av = N
		goto b
	}
	ab = bD
	goto r
s:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	bH = bG | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(bH)
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	goto a
u:
	ah = p
	ai = z
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	if j == 0 {
		goto N
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ap = bN
	aq = bM
	ar = bO
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	b1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b2
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP&32767 | bQ<<15
	goto a
N:
	ao = 0
	ap = aj
	aq = ao
	ar = ao
	goto O
y:
	m.G0 = h + 16
	m.StepsLeft = f
	return b
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var R, ao, S, b, ap, aq, ar, as, p, bg, bh, bi, bj, bk, bl, bm int32
	var q, bn, T, at, au, av, bo, aw, v, e, l, w, n, bp, ax, ay int32
	var x, r, bq, az, br, aA, bs, bt, aB, bu, bv, aC, y, g, bw, aD int32
	var bx, aE, by, bz, aF, bA, s, z, h, t, bB, aG, bC, bD, bE, bF int32
	var bG, aH, bH, bI, A, aI, bJ, U, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aJ, bS, bT, V, bU, aK, bV, bW, W, bX, bY, bZ, b0, b1, b2, aL int32
	var b3, b4, b5, aM, aN, b6, B, b7, C, b8, b9, ca, D, cb, cc, cd int32
	var aO, aP, X, Y, o, Z, aa, ab, ce, u, cf, aQ, cg, aR, aS, ch int32
	var ci, cj, ac, ad, ae, E, af, aT, aU, F, ag, ah, aV, ai, ck, aW int32
	var cl, cm, cn, co, cp, i, cq, cr, cs, ct, cu, cv, cw, G, aj, ak int32
	var H, al, am, an, cx, cy, cz, cA, cB, cC, cD, cE, aX, cF, cG, aY int32
	var cH, cI, cJ, cK, cL, cM, cN, j, cO, cP, cQ, aZ, cR, a0, a1, cS int32
	var I, J, K, L, N, O, P, Q, cT, cU, cV, cW, cX, cY, f, cZ int32
	var c0, c1 int32
	k = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	R = l0
	ao = l1
	S = l2
	b = l3
	ap = k
	aq = k
	ar = k
	as = k
	p = k
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	q = k
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	v = ao
	e = ap
	l = aq
	w = ar
	n = as
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	x = v
	r = w
n:
	bq = m.G1
	if r != 0 {
		goto o
	}
	az = 1
p:
	if az != 0 {
		goto q
	}
	y = x
	g = l
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	s = y
	z = r
	h = n
	t = p
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	B = g
v:
	b7 = m.G1
	if b7 != 0 {
		goto w
	}
	C = z + t
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
	D = e
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	aO = D
	aP = B
B:
	X = s
	Y = aO
	o = aP
	Z = C
	aa = h
	ab = t
b:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	F = X
	ag = b
	ah = Y
	aV = o
	ai = aa
D:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	a0 = F
F:
	a1 = a0
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = a7
	ao = bf
	S = a8
	b = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	p = be
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = Q
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 36
	m.StepsLeft = c
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	q = bm
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = T + 16
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if av&8192 != 0 {
		goto I
	}
	aw = at
J:
	v = av
	e = aw
	l = T
	w = base.B2i32(au == 0)
	n = au
	goto l
I:
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = bo
	goto J
m:
	if w != 0 {
		X = v
		Y = e
		o = l
		Z = w
		aa = n
		ab = p
		goto b
	}
	ax = 127
	ay = int32(uint32(v)>>22) & ax
	x = ay
	r = base.B2i32(ay != ax)
	goto n
o:
	az = bq
	goto p
q:
	br = m.G1
	aA = 0
	if base.B2i32(br == aA)|base.B2i32(q == aA) != 0 {
		goto K
	}
	aB = x
L:
	bu = m.G1
	if bu != 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = bv
N:
	y = aB
	g = aC
	goto r
K:
	m.StepsLeft = c - 1
	bs = Fn4561(m, l)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		I = x
		J = b
		K = e
		L = l
		N = r
		O = n
		P = p
		Q = 0
		goto a
	}
	aB = bs
	goto L
M:
	aC = l
	goto N
s:
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	bx = base.B2i32(aD == y)
	if aD == y {
		X = bx
		Y = e
		o = g
		Z = r
		aa = n
		ab = p
		goto b
	}
	aE = g + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if by&32 != 0 {
		goto O
	}
	aF = aE
P:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = -1
	z = aF
	h = e + n
	t = bA
	goto t
O:
	bz = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bz
	goto P
u:
	aG = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	A = g
	aI = aG
R:
	bJ = m.G1
	if bJ != 0 {
		goto S
	}
	U = 0
T:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto U
	}
	aJ = aG
V:
	if base.B2i32(bK == 0)|base.B2i32(aJ == 0) != 0 {
		goto W
	}
	V = A
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 1
	b6 = m.G1
	if b6 == aN {
		I = s
		J = b
		K = e
		L = g
		N = z
		O = h
		P = t
		Q = aN
		goto a
	}
	B = aM
	goto v
Z:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = U
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aM = 0
	goto c
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	A = bH
	aI = bI
	goto R
S:
	U = aI
	goto T
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aJ = bR
	goto V
W:
	m.StepsLeft = c - 1
	bS = Fn4561(m, A)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto Z
	}
	V = bS
	goto X
Y:
	if V < 0 {
		W = U
		goto d
	}
	aK = V & 16777215
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	if bV <= aK {
		W = 0
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[12])))
	W = bW
d:
	aM = W
	goto c
w:
	C = z
	goto x
y:
	m.StepsLeft = c - 1
	b9 = Fn8916(m, B, e, h, C)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		I = s
		J = b
		K = e
		L = B
		N = C
		O = h
		P = t
		Q = 2
		goto a
	}
	D = b9
	goto z
A:
	cc = base.B2i32(D != h)
	if D != h {
		a1 = s
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = cc
	aP = cd
	goto B
C:
	u = o + 16
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = cf & 8192
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cg == 1 {
		goto aa
	}
	if aQ == 0 {
		goto ab
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = ci
	ad = cj
ac:
	ae = ad
	E = ac
	af = ad + ac
e:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = aT + E
	F = af
	ag = ae + E
	ah = aU
	aV = aT
	ai = aU
	goto D
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ == 0 {
		ae = aR
		E = u
		af = u
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = aR
	E = aS
	af = aS
	goto e
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = u
	ad = ch
	goto ac
E:
	aW = 0
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	G = R
	aj = F
	ak = ai
	H = ag
	al = ah
	am = S
	an = aW
ae:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto af
	}
	aX = aW
ag:
	if base.B2i32(cx == 0)|base.B2i32(aX == 0) != 0 {
		goto ah
	}
	aY = G
ai:
	cH = m.G1
	if cH == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		I = F
		J = ag
		K = ah
		L = aV
		N = Z
		O = ai
		P = ab
		Q = 3
		goto a
	}
	a0 = aZ
	goto F
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	G = cq
	aj = cr
	ak = cs
	H = ct
	al = cu
	am = cv
	an = cw
	goto ae
ak:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = an
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 28
	aZ = 0
	goto f
af:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aX = cE
	goto ag
ah:
	m.StepsLeft = c - 1
	cF = Fn8965(m, G, aj, ak, H, H, al, am, an)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ak
	}
	aY = cF
	goto ai
aj:
	aZ = aY
	goto f
H:
	m.StepsLeft = c
	return a1
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, g, r, n int32
	var F, G, H, bb, bc, bd, be, bf, bg, bh, I, bi, y, f, bj, bk int32
	var bl, o, bm, z, s, bn, bo, k, c, J, A, bp, K, L, bq, N int32
	var br, t, O, bs, B, u, bt, P, bu, bv, Q, bw, C, bx, by, bz int32
	var bA, R, D, bB, S, bC, p, T, bD, U, d, V, W, X, v, Y int32
	var Z, aa, ab, ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, bE, aw, ax, ay, az, w, aA, aB int32
	var aC, aD, aE, aF, i, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, bF, E, aX, aY, x, bG, bH, bI, bJ, aZ int32
	var e, bK, bL, bM, bN, bO, bP, bQ, l, bR, bS, bT int32
	q = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	g = l0
	r = l1
	n = l2
	F = q
	G = q
	H = q
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	I = q
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	y = F
	f = H
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	k = r
	c = y
	J = G
	A = f
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	B = J
	u = A
o:
	bt = m.G1
	P = 0
	if base.B2i32(bt == P)|base.B2i32(I == P) != 0 {
		goto p
	}
	Q = B
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	R = u
s:
	D = R
b:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	aZ = D
u:
	e = aZ
a:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	g = a5
	r = a6
	n = a7
	F = a8
	G = ba
	H = a9
	goto g
w:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	I = bh
	goto i
j:
	y = base.B2i32(g == 0)
	f = -2
	goto k
l:
	if y != 0 {
		e = f
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bk == 0 {
		e = f
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bl == 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if o == 0 {
		e = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm != g {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch z - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if z == 666 {
		goto c
	}
	if z != 42 {
		e = f
		goto a
	}
c:
	if 4 < uint32(n) {
		e = f
		goto a
	}
	if r == -1 {
		goto x
	}
	s = r
y:
	bn = base.B2i32(9 < uint32(s))
	if 9 < uint32(s) {
		e = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)+136))
	k = s
	c = o
	J = bn
	A = base.B2i32(bo != n)
	goto m
x:
	s = 6
	goto y
n:
	if A == 0 {
		goto z
	}
A:
	t = -2
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = base.B2i32(O == t)
	if O == t {
		D = t
		goto b
	}
	B = bs
	u = t
	goto o
z:
	K = 12
	L = *(*int32)(unsafe.Add(a, uint32(k*K)+uint32(_consts[13])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+132))
	N = *(*int32)(unsafe.Add(a, uint32(bq*K)+uint32(_consts[13])))
	br = base.B2i32(L == N)
	if L == N {
		D = br
		goto b
	}
	goto A
p:
	m.StepsLeft = b - 1
	bu = Fn1757(m, g, 5)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto w
	}
	Q = bu
	goto q
r:
	if Q == -2 {
		e = u
		goto a
	}
	C = -5
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bx != 0 {
		e = C
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if by-bz != 0-bA {
		e = C
		goto a
	}
	R = C
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if S != k {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = n
	aZ = 0
	goto u
B:
	if S != 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	switch bC {
	case 0:
		goto d
	case 1:
		goto D
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	E = bF<<1 - 2
	aX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(E+aX))) = uint16(aY)
	if E == aY {
		goto e
	}
	base.MemoryFill(m, aX, int32(0), E)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = k
	x = k * 12
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bG
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bH
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[18]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bJ
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	T = 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	U = bD + p<<(uint(T)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = p & 3
	if V != 0 {
		goto E
	}
	ac = U
	ad = p
F:
	if 3 <= uint32(p-T) {
		goto G
	}
H:
	av = 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aw = bE + d<<(uint(av)%32)
	ax = d & 3
	if ax == 0 {
		goto I
	}
	ay = ax
	az = aw
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = az - 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aB = aA - d
	if uint32(aB) <= uint32(aA) {
		goto K
	}
	aC = 0
L:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aC)
	aD = ay - 1
	if aD != 0 {
		ay = aD
		az = w
		goto J
	}
	aE = w
	aF = d & -4
M:
	if 3 <= uint32(d-av) {
		goto N
	}
O:
	goto e
E:
	W = V
	X = U
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = X - 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	Z = Y - d
	if uint32(Z) <= uint32(Y) {
		goto Q
	}
	aa = 0
R:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aa)
	ab = W - 1
	if ab != 0 {
		W = ab
		X = v
		goto P
	}
	ac = v
	ad = p & -4
	goto F
Q:
	aa = Z
	goto R
G:
	h = ac - 8
	ae = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ag = af - d
	if uint32(ag) <= uint32(af) {
		goto T
	}
	ah = 0
U:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ah)
	ai = h + 6
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	ak = aj - d
	if uint32(ak) <= uint32(aj) {
		goto V
	}
	al = 0
W:
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(al)
	am = h + 4
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	ao = an - d
	if uint32(ao) <= uint32(an) {
		goto X
	}
	ap = 0
Y:
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(ap)
	aq = h + 2
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	as = ar - d
	if uint32(as) <= uint32(ar) {
		goto Z
	}
	at = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(at)
	au = ae - 4
	if au != 0 {
		h = h - 8
		ae = au
		goto S
	}
	goto H
T:
	ah = ag
	goto U
V:
	al = ak
	goto W
X:
	ap = ao
	goto Y
Z:
	at = as
	goto aa
I:
	aE = aw
	aF = d
	goto M
K:
	aC = aB
	goto L
N:
	i = aE - 8
	aG = aF
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aI = aH - d
	if uint32(aI) <= uint32(aH) {
		goto ac
	}
	aJ = 0
ad:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aJ)
	aK = i + 6
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aM = aL - d
	if uint32(aM) <= uint32(aL) {
		goto ae
	}
	aN = 0
af:
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aN)
	aO = i + 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	aQ = aP - d
	if uint32(aQ) <= uint32(aP) {
		goto ag
	}
	aR = 0
ah:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aR)
	aS = i + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = aT - d
	if uint32(aU) <= uint32(aT) {
		goto ai
	}
	aV = 0
aj:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aV)
	aW = aG - 4
	if aW != 0 {
		i = i - 8
		aG = aW
		goto ab
	}
	goto O
ac:
	aJ = aI
	goto ad
ae:
	aN = aM
	goto af
ag:
	aR = aQ
	goto ah
ai:
	aV = aU
	goto aj
v:
	m.StepsLeft = b
	return e
}
func Fn1809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aj, ak, al, am, an, y, ao, ap, aq, ar, c, q, V, r, as int32
	var at, au, av, aw, ax, ay, f, az, n, aA, aB, W, X, I, o, e int32
	var aC, z, J, K, aD, Y, aE, aF, Z, aG, aa, aH, g, A, aI, aJ int32
	var d, B, s, aK, aL, ab, aM, C, aN, ac, t, D, aO, aP, aQ, aR int32
	var aS, ad, aT, E, aU, ae, p, u, v, w, aV, aW, aX, af, L, N int32
	var O, aY, aZ, F, a0, a1, a2, ag, P, Q, R, a3, a4, G, a5, a6 int32
	var a7, S, T, ah, ai, a8, a9, U, ba, bb, bc, h, i, j, k, l int32
	var bd, be, bf, bg, bh, bi, H, bj, bk, bl int32
	x = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	q = x
	V = x
	r = x
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	f = x
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	n = base.B2i32(c == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	I = q
	o = n
	e = r
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	K = I
m:
	aD = m.G1
	Y = 0
	if base.B2i32(aD == Y)|base.B2i32(f == Y) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	Z = K
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	d = c
	B = Z
	s = o
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	t = C
	D = s
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ad = d
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	E = ad
c:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	p = E
	u = t
	v = D
	w = e
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	af = p
	L = u
	N = v
	O = w
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	F = af
I:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ag = F
	P = L
	Q = N
	R = O
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	G = ag
O:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	S = G
	T = P
	ah = Q
	ai = R
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	U = S
U:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	bc = m.G1
	if bc == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ao
	q = ar
	V = ap
	r = aq
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = l
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	f = ay
	goto g
h:
	n = V
	goto i
j:
	if n != 0 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	if c&3 != 0 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	I = X
	o = X
	e = W
	goto k
l:
	z = I
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27705544 {
		Z = z
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto Y
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, o, 27705544)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = c
		i = K
		j = o
		k = e
		l = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aa = c + 20
	if e&1 == 0 {
		goto Z
	}
	g = aa
aa:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&1 == 0 {
		af = g
		L = A
		N = o
		O = e
		goto G
	}
	if A&64 != 0 {
		ag = g
		P = A
		Q = o
		R = e
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = g
	B = g + 20
	s = aJ
	goto s
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = aH
	goto aa
t:
	m.StepsLeft = b - 1
	aL = m.T0[s].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aM = m.G1
	if aM == ab {
		h = d
		i = B
		j = s
		k = e
		l = ab
		goto a
	}
	C = aL
	goto u
v:
	if C != 0 {
		S = d
		T = C
		ah = s
		ai = e
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934593
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = ac
	D = base.B2i32(ac == 2)
	goto w
x:
	if D != 0 {
		E = d
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aP != 0 {
		E = d
		goto c
	}
	goto y
z:
	m.StepsLeft = b - 1
	aR = Fn9476(m, t, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = d
		i = t
		j = D
		k = e
		l = 2
		goto a
	}
	ad = aR
	goto A
B:
	m.StepsLeft = b
	return 2
C:
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	m.StepsLeft = b
	return ae
D:
	m.StepsLeft = b - 1
	Fn5077(m, p, 25238032)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = p
		i = u
		j = v
		k = w
		l = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[19]))
	F = aZ
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = F
		i = L
		j = N
		k = O
		l = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	G = a4
	goto O
P:
	m.StepsLeft = b - 1
	Fn5036(m, G, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = G
		i = P
		j = Q
		k = R
		l = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+44))
	U = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn1883(m, T, U)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = U
		i = T
		j = ah
		k = ai
		l = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, br, bs, h, O, P int32
	var aB, q, aC, bt, bu, bv, bw, bx, by, bz, f, bA, aD, aE, ac, A int32
	var bB, aF, Q, bC, bD, bE, bF, bG, ad, bH, bI, bJ, d, B, aG, bK int32
	var bL, bM, bN, bO, bP, bQ, C, bR, r, bS, bT, aH, aI, aJ, s, t int32
	var bU, ae, aK, bV, aL, bW, bX, bY, aM, bZ, D, aN, E, F, b0, aO int32
	var b1, b2, aP, af, ag, b3, b4, R, b5, b6, b7, aQ, aR, aS, b8, b9 int32
	var ah, ca, cb, cc, S, T, U, V, cd, ce, cf, cg, ch, ci, ai, cj int32
	var ck, cl, aT, cm, c, cn, co, u, aU, cp, aV, cq, cr, aW, cs, aj int32
	var ct, G, cu, v, w, i, cv, ak, H, g, e, cw, aX, cx, cy, cz int32
	var al, cA, aY, cB, W, cC, cD, cE, cF, aZ, x, cG, a0, cH, cI, cJ int32
	var a1, X, am, an, cK, I, Y, Z, cL, a2, a3, cM, cN, cO, cP, cQ int32
	var ao, cR, cS, cT, aa, ap, aq, cU, cV, cW, cX, cY, cZ, c0, ar, c1 int32
	var a4, c2, c3, as, c4, a5, c5, c6, a6, a7, c7, c8, c9, da, db, dc int32
	var at, dd, de, df, dg, dh, y, J, K, di, a8, dj, dk, dl, dm, dn int32
	var au, do, dp, dq, L, av, a9, dr, ds, dt, du, dv, dw, dx, aw, dy int32
	var dz, ab, ba, dA, bb, bc, dB, dC, dD, dE, ax, dF, bd, dG, dH, be int32
	var bf, dI, dJ, dK, dL, dM, dN, ay, dO, dP, dQ, dR, dS, az, bg, bh int32
	var dT, dU, aA, dV, dW, dX, j, k, l, n, o, dY, dZ, d0, d1, d2 int32
	var d3, z, d4, d5, d6 int32
	N = 0
	bi = m.G1
	if bi == 2 {
		goto k
	}
	h = l0
	O = l1
	P = l2
	aB = N
	q = N
	aC = N
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	f = N
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	ac = aB
	A = aC
p:
	bB = m.G1
	aF = 0
	if base.B2i32(bB == aF)|base.B2i32(f == aF) != 0 {
		goto q
	}
	c = P
r:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto s
	}
	u = base.B2i32(h < 0)
t:
	if u != 0 {
		goto u
	}
	aU = 1
v:
	if aU == 0 {
		I = h
		Y = u
		Z = q
		goto e
	}
	cp = m.G1
	if h != 0 {
		goto w
	}
	aV = 1
x:
	if aV != 0 {
		goto y
	}
	G = h
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	H = G
	g = u
	e = q
B:
	cw = m.G1
	if H != 0 {
		goto C
	}
	aX = 1
D:
	if aX != 0 {
		goto E
	}
	aY = H
F:
	cB = m.G1
	if cB != 0 {
		goto G
	}
	W = base.B2i32(e&1 == 0)
H:
	cC = m.G1
	if W|cC != 0 {
		goto I
	}
	x = e >> 1
J:
	cG = m.G1
	a0 = 0
	if base.B2i32(cG == a0)&base.B2i32(x < a0) != 0 {
		az = x
		bg = g
		bh = e
		goto K
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a1 = x
M:
	X = a1
	am = g
	an = e
f:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	I = X
	Y = am
	Z = an
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	y = I
	J = Y
	K = Z
c:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	az = y
	bg = J
	bh = K
K:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	aA = az
V:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	br = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = bn
	O = bs
	P = bo
	aB = bp
	q = bq
	aC = br
	goto l
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = o
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = A
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto n
o:
	aD = m.G0
	aE = aD - 16
	m.G0 = aE
	ac = aD
	A = aE
	goto p
q:
	Q = 0
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	d = P
	B = Q
	aG = Q
aa:
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	C = Q
ac:
	bR = m.G1
	if bR != 0 {
		goto ad
	}
	r = base.B2i32(d == 0)
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	aJ = Q
	s = B
	t = r
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
ai:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(C == aL) != 0 {
		goto aj
	}
ak:
	bX = m.G1
	if bX == 0 {
		goto al
	}
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	E = s
	F = t
d:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(C == 1) != 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	aP = d
	af = E
	ag = F
ar:
	b3 = m.G1
	if b3 == 0 {
		goto as
	}
	R = aP
at:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(C == 2) != 0 {
		goto au
	}
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
	aQ = R
	aR = af
	aS = ag
ax:
	b8 = m.G1
	if b8 == 0 {
		goto ay
	}
	ah = aQ
az:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 3) != 0 {
		goto aA
	}
aB:
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cm = m.G1
	if cm == 1 {
		j = h
		k = P
		l = ac
		n = q
		o = 0
		goto a
	}
	c = aT
	goto r
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = bH
	B = bJ
	aG = bI
	goto aa
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = S
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	aT = 0
	goto g
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	C = bQ
	goto ac
ad:
	r = aG
	goto ae
af:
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
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT&31 != 12 {
		E = B
		F = r
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = aH & -2
	aJ = aI
	s = aH
	t = aI
	goto ag
ah:
	ae = aJ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 27705632 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if aK != 0 {
		ae = aK
		goto aD
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27705632)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		S = d
		T = s
		U = t
		V = 0
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aM = d + 20
	if s&1 == 0 {
		goto aE
	}
	D = aM
aF:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN&1 == 0 {
		aP = D
		af = s
		ag = t
		goto ar
	}
	if aN&64 != 0 {
		aQ = D
		aR = s
		aS = t
		goto ax
	}
	aT = D
	goto g
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = bZ
	goto aF
ao:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25269095)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b1 = m.G1
	if b1 == aO {
		S = d
		T = E
		U = F
		V = aO
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	b4 = *(*int32)(unsafe.Add(a, _consts[21]))
	R = b4
	goto at
au:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		S = R
		T = af
		U = ag
		V = 2
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	b9 = *(*int32)(unsafe.Add(a, _consts[20]))
	ah = b9
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		S = ah
		T = aR
		U = aS
		V = 3
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = ac
	goto t
u:
	aU = cn
	goto v
w:
	aV = cp
	goto x
y:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 1) != 0 {
		goto aG
	}
	aj = h
aH:
	ct = m.G1
	if ct == 0 {
		X = aj
		am = u
		an = q
		goto f
	}
	G = aj
	goto z
aG:
	m.StepsLeft = b - 1
	cr = Fn1908(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cs = m.G1
	if cs == aW {
		j = h
		k = c
		l = u
		n = q
		o = aW
		goto a
	}
	aj = cr
	goto aH
A:
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	w = 2
	if G == 1 {
		ak = w
		goto h
	}
	if G != 2 {
		I = G
		Y = w
		Z = v
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if i == 2 {
		ak = w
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
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv&31 != 5 {
		y = i
		J = w
		K = v
		goto c
	}
	ak = i
h:
	H = base.B2i32(v != 2)
	g = ak
	e = v
	goto B
C:
	aX = cw
	goto D
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 2) != 0 {
		goto aI
	}
	al = H
aJ:
	cA = m.G1
	if cA == 0 {
		X = al
		am = g
		an = e
		goto f
	}
	aY = al
	goto F
aI:
	m.StepsLeft = b - 1
	cy = Fn1908(m, c, g)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		j = H
		k = c
		l = g
		n = e
		o = 2
		goto a
	}
	al = cy
	goto aJ
G:
	W = aY
	goto H
I:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto aK
	}
	aZ = W
aL:
	x = aZ
	goto J
aK:
	m.StepsLeft = b - 1
	cE = Fn7407(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = W
		k = c
		l = g
		n = e
		o = 3
		goto a
	}
	aZ = cE
	goto aL
L:
	m.StepsLeft = b - 1
	cI = Fn1912(m, c, x, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = x
		k = c
		l = g
		n = e
		o = 4
		goto a
	}
	a1 = cI
	goto M
N:
	m.G0 = A + 16
	m.StepsLeft = b
	return X
O:
	a2 = 0
	a3 = 2
	cM = m.G1
	if cM == a3 {
		goto aM
	}
	aa = I
	ap = a2
	aq = a3
aN:
	cU = m.G1
	if cU == 2 {
		goto aO
	}
	ar = a2
aP:
	c1 = m.G1
	a4 = 0
	if base.B2i32(c1 == a4)|base.B2i32(ar == a4) != 0 {
		goto aQ
	}
	as = aa
aR:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
aT:
	c6 = m.G1
	if c6 == 0 {
		goto aU
	}
aV:
	dg = m.G1
	if dg == 1 {
		j = I
		k = c
		l = Y
		n = Z
		o = 5
		goto a
	}
	goto P
aM:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aa = cR
	ap = cS
	aq = cT
	goto aN
i:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a7
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a6
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto aV
aO:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ar = c0
	goto aP
aQ:
	m.StepsLeft = b - 1
	c2 = Fn10800(m, aa, ap, aq)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		a6 = aa
		a7 = 0
		goto i
	}
	as = c2
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5210(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c5 = m.G1
	if c5 == a5 {
		a6 = as
		a7 = a5
		goto i
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a8 = 0
	dj = m.G1
	if dj == 2 {
		goto aW
	}
	L = y
	av = 5
	a9 = a8
aX:
	dr = m.G1
	if dr == 2 {
		goto aY
	}
	aw = a8
aZ:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto a0
	}
	ab = base.B2i32(L != 10)
a1:
	if ab != 0 {
		goto a2
	}
	ba = 1
a3:
	if ba != 0 {
		goto a4
	}
a5:
	dD = m.G1
	if dD == 0 {
		goto a6
	}
	ax = ab
a7:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aw == 1) != 0 {
		goto a8
	}
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
bb:
	dR = m.G1
	if dR == 1 {
		j = y
		k = c
		l = J
		n = K
		o = 6
		goto a
	}
	goto S
aW:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	dp = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(au)+8))
	L = do
	av = dp
	a9 = dq
	goto aX
j:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bf
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = be
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	goto bb
aY:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aw = dx
	goto aZ
a0:
	ab = a9
	goto a1
a2:
	ba = dy
	goto a3
a4:
	dA = m.G1
	bb = 0
	if base.B2i32(dA == bb)|base.B2i32(aw == bb) != 0 {
		goto bc
	}
bd:
	dC = m.G1
	if dC == 0 {
		goto be
	}
	goto a5
bc:
	bc = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, bc)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		be = ab
		bf = bc
		goto j
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.StepsLeft = b - 1
	dE = Fn5080(m, L)
	a = m.M
	b = m.StepsLeft
	ax = dE
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5079(m, L, ax, av)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dG = m.G1
	if dG == bd {
		be = ax
		bf = bd
		goto j
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = dU
	goto V
W:
	m.StepsLeft = b - 1
	Fn5036(m, aA, 25235396, A)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		j = aA
		k = c
		l = bg
		n = bh
		o = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1882(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, a6, a7, a8, a9, ba, W, bb, bc, bd, c, aI, aJ, be, bf, bg int32
	var bh, bi, bj, bk, d, bl, aK, B, n, bm, aL, bn, aM, q, bo, bp int32
	var bq, br, bs, r, bt, bu, bv, bw, bx, s, o, aN, aO, X, by, bz int32
	var bA, bB, bC, bD, bE, C, bF, bG, aP, bH, bI, Y, e, bJ, D, bK int32
	var aQ, bL, bM, E, bN, bO, F, bP, bQ, aR, bR, Z, bS, bT, bU, aa int32
	var ab, ac, bV, aS, bW, bX, bY, ad, ae, af, ag, ah, bZ, b0, b1, b2 int32
	var b3, b4, t, b5, b6, b7, b8, b9, ca, cb, u, aT, cc, v, cd, ce int32
	var cf, cg, ch, w, ci, cj, ck, cl, cm, x, p, aU, aV, ai, cn, co int32
	var cp, cq, cr, cs, ct, G, cu, cv, aW, cw, cx, aj, f, cy, H, cz int32
	var aX, cA, cB, I, cC, cD, J, cE, cF, aY, cG, ak, cH, cI, cJ, al int32
	var am, an, cK, aZ, cL, cM, cN, ao, ap, aq, ar, as, cO, cP, cQ, cR int32
	var cS, cT, y, cU, cV, cW, a0, cX, cY, cZ, c0, K, z, c1, c2, c3 int32
	var L, c4, a1, k, N, c5, at, O, c6, c7, c8, au, c9, av, aw, da int32
	var ax, ay, db, a2, l, P, dc, az, Q, dd, de, df, aA, dg, aB, aC int32
	var dh, a3, a4, di, dj, dk, R, A, dl, dm, dn, S, do, T, aD, dp int32
	var dq, U, dr, ds, dt, aE, aF, a5, du, dv, aG, dw, dx, dy, g, h int32
	var i, j, dz, dA, dB, dC, dD, dE, aH, dF, dG, dH int32
	_, _ = bW, cL
	V = 0
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	c = l0
	aI = V
	aJ = V
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	d = V
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	B = aI
	n = aJ
p:
	bm = m.G1
	if n != 0 {
		goto q
	}
	aL = 1
r:
	if aL != 0 {
		goto s
	}
t:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto u
	}
	u = base.B2i32(B&2 == 0)
v:
	if u != 0 {
		goto w
	}
	aT = 1
x:
	if aT == 0 {
		ax = u
		ay = n
		goto d
	}
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = u
	z = n
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	L = K
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	k = L
	N = z
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	O = N
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	au = k
J:
	c9 = m.G1
	if c9 == 0 {
		ax = au
		ay = O
		goto d
	}
	av = au
	aw = O
e:
	da = m.G1
	if da == 0 {
		goto K
	}
L:
	ax = av
	ay = aw
d:
	db = m.G1
	if db == 0 {
		goto M
	}
	l = ax
	P = ay
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	Q = P
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	aA = l
R:
	dg = m.G1
	if dg == 0 {
		a3 = aA
		a4 = Q
		goto S
	}
	aB = aA
	aC = Q
f:
	dh = m.G1
	if dh == 0 {
		goto T
	}
U:
	a3 = aB
	a4 = aC
S:
	di = m.G1
	if di == 0 {
		goto V
	}
	R = a3
	A = a4
W:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
	S = R
Y:
	do = m.G1
	if do == 0 {
		goto Z
	}
	T = S
	aD = A
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	U = c
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
ae:
	dt = m.G1
	if dt == 0 {
		goto af
	}
	aE = U
	aF = T
	a5 = aD
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aG = aE
ai:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	dy = m.G1
	if dy == 0 {
		goto al
	}
	m.StepsLeft = b
	return
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	bc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = bb
	aI = bd
	aJ = bc
	goto l
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = i
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = bk
	goto n
o:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aK
	n = aK & 1
	goto p
q:
	aL = bm
	goto r
s:
	bn = m.G1
	aM = 0
	if base.B2i32(bn == aM)|base.B2i32(d == aM) != 0 {
		goto am
	}
an:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
	goto t
am:
	q = 0
	bo = m.G1
	if bo == 2 {
		goto ap
	}
	s = 25346823
	o = q
	aN = q
	aO = q
	X = q
aq:
	by = m.G1
	if by == 2 {
		goto ar
	}
	C = q
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	Y = aN
	e = aO
au:
	bJ = m.G1
	if bJ == 0 {
		goto av
	}
	D = Y
aw:
	bK = m.G1
	aQ = 0
	if base.B2i32(bK == aQ)|base.B2i32(C == aQ) != 0 {
		goto ax
	}
	E = D
ay:
	bN = m.G1
	if bN == 0 {
		goto az
	}
	F = X
aA:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(C == 1) != 0 {
		goto aB
	}
	Z = o
aC:
	bS = m.G1
	if bS == 0 {
		goto aD
	}
	aa = s
	ab = Z
	ac = E
aE:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 2) != 0 {
		goto aF
	}
g:
	bY = m.G1
	if bY == 0 {
		goto aG
	}
h:
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = B
		i = n
		j = 0
		goto a
	}
	goto an
ap:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bt
	o = bx
	aN = bu
	aO = bv
	X = bw
	goto aq
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ah
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	goto h
ar:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	C = bE
	goto as
at:
	bG = m.G0
	aP = bG - 16
	m.G0 = aP
	m.StepsLeft = b - 1
	bH = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = base.B2i32(bI&-3 == 0)
	e = aP
	goto au
av:
	if Y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	D = e + 8
	goto aw
ax:
	m.StepsLeft = b - 1
	bL = Fn11098(m, D)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ad = s
		ae = o
		af = D
		ag = X
		ah = 0
		goto b
	}
	E = bL
	goto ay
az:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bO
	goto aA
aB:
	m.StepsLeft = b - 1
	bQ = Fn5044(m, 0, E, F, s, o)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bR = m.G1
	if bR == aR {
		ad = s
		ae = o
		af = E
		ag = F
		ah = aR
		goto b
	}
	Z = bQ
	goto aC
aD:
	bT = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = bT
	ab = bU
	ac = e + 12
	goto aE
aF:
	aS = 1
	m.StepsLeft = b - 1
	bW = Fn10953(m, aa, ab, aS, ac)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aS {
		ad = aa
		ae = ab
		af = ac
		ag = F
		ah = 2
		goto b
	}
	goto g
aG:
	m.G0 = e + 16
	goto h
ao:
	m.StepsLeft = b
	return
u:
	u = B
	goto v
w:
	aT = ca
	goto x
y:
	v = 0
	cd = m.G1
	if cd == 2 {
		goto aH
	}
	x = 25347180
	p = v
	aU = v
	aV = v
	ai = v
aI:
	cn = m.G1
	if cn == 2 {
		goto aJ
	}
	G = v
aK:
	cu = m.G1
	if cu == 0 {
		goto aL
	}
	aj = aU
	f = aV
aM:
	cy = m.G1
	if cy == 0 {
		goto aN
	}
	H = aj
aO:
	cz = m.G1
	aX = 0
	if base.B2i32(cz == aX)|base.B2i32(G == aX) != 0 {
		goto aP
	}
	I = H
aQ:
	cC = m.G1
	if cC == 0 {
		goto aR
	}
	J = ai
aS:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(G == 1) != 0 {
		goto aT
	}
	ak = p
aU:
	cH = m.G1
	if cH == 0 {
		goto aV
	}
	al = x
	am = ak
	an = I
aW:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(G == 2) != 0 {
		goto aX
	}
i:
	cN = m.G1
	if cN == 0 {
		goto aY
	}
j:
	a0 = 1
	cX = m.G1
	if cX == a0 {
		g = c
		h = u
		i = n
		j = a0
		goto a
	}
	goto z
aH:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ci
	p = cm
	aU = cj
	aV = ck
	ai = cl
	goto aI
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = as
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ar
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto j
aJ:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto aK
aL:
	cv = m.G0
	aW = cv - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	cw = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aj = base.B2i32(cx&-3 == 0)
	f = aW
	goto aM
aN:
	if aj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	H = f + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	cA = Fn11098(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ao = x
		ap = p
		aq = H
		ar = ai
		as = 0
		goto c
	}
	I = cA
	goto aQ
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = cD
	goto aS
aT:
	m.StepsLeft = b - 1
	cF = Fn5044(m, 0, I, J, x, p)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cG = m.G1
	if cG == aY {
		ao = x
		ap = p
		aq = I
		ar = J
		as = aY
		goto c
	}
	ak = cF
	goto aU
aV:
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	cJ = *(*int32)(unsafe.Add(a, _consts[23]))
	al = cI
	am = cJ
	an = f + 12
	goto aW
aX:
	aZ = 1
	m.StepsLeft = b - 1
	cL = Fn10953(m, al, am, aZ, an)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aZ {
		ao = al
		ap = am
		aq = an
		ar = J
		as = 2
		goto c
	}
	goto i
aY:
	m.G0 = f + 16
	goto j
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	K = c + 20
	z = c0
	goto B
C:
	m.StepsLeft = b - 1
	c2 = m.T0[z].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = K
		i = z
		j = 2
		goto a
	}
	L = c2
	goto D
E:
	if L != 0 {
		T = L
		aD = z
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934593
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = a1
	N = base.B2i32(a1 == 2)
	goto F
G:
	if N != 0 {
		av = k
		aw = N
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at != 0 {
		av = k
		aw = at
		goto e
	}
	O = at
	goto H
I:
	m.StepsLeft = b - 1
	c7 = Fn9476(m, k, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = c
		h = k
		i = O
		j = 3
		goto a
	}
	au = c7
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = a2
	P = base.B2i32(a2 == 2)
	goto N
O:
	if P != 0 {
		aB = l
		aC = P
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if az != 0 {
		aB = l
		aC = az
		goto f
	}
	Q = az
	goto P
Q:
	m.StepsLeft = b - 1
	de = Fn9476(m, l, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = c
		h = l
		i = Q
		j = 4
		goto a
	}
	aA = de
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto U
V:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	R = c + 20
	A = dk
	goto W
X:
	m.StepsLeft = b - 1
	dm = m.T0[A].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		g = c
		h = R
		i = A
		j = 5
		goto a
	}
	S = dm
	goto Y
Z:
	if S != 0 {
		aE = c
		aF = S
		a5 = A
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return
ab:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = dq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1883(m, T, U)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = U
		h = T
		i = aD
		j = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	aG = dv
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1883(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = aG
		h = aF
		i = a5
		j = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS, c, A, h, ag int32
	var i, aT, aU, aV, aW, aX, aY, aZ, g, a0, a1, J, a2, ah, a3, a4 int32
	var O, a5, j, a6, a7, ai, aj, P, k, l, a8, K, Q, R, a9, ak int32
	var ba, bb, al, bc, am, S, an, e, bd, ao, be, bf, bg, bh, bi, T int32
	var bj, bk, d, ap, bl, bm, bn, bo, bp, bq, br, v, bs, U, bt, bu int32
	var aq, ar, V, bv, as, bw, bx, at, by, bz, w, bA, bB, au, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, av, bL, bM, aw, bN, B, C, bO, bP int32
	var bQ, bR, bS, bT, W, bU, bV, bW, bX, bY, bZ, b0, b1, ax, ay, b2 int32
	var az, b3, b4, aA, b5, b6, aB, aC, b7, X, Y, Z, b8, b9, L, ca int32
	var cb, cc, x, D, E, F, cd, ce, cf, aD, aE, aF, aG, cg, ch, aa int32
	var ci, cj, ck, n, o, p, q, r, cl, cm, cn, co, cp, cq, y, cr int32
	var cs, ct int32
	var cu, f, cv, s, cw, cx, ab, ac, cy, ad, ae, aH, cz, G, z, N float64
	var af, H, aI, t float64
	I = 0
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	c = l0
	A = l1
	h = I
	ag = I
	f = float64(0)
	i = I
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	g = I
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	J = ag
j:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(g == ah) != 0 {
		goto k
	}
	O = J
l:
	a5 = m.G1
	if a5 != 0 {
		goto m
	}
	j = base.B2i32(O == 0)
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	P = h
	k = j
	l = i
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	R = P
r:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	al = R
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	e = al
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	N = f
z:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = base.B2i32(4 < uint32(b0-b1))
B:
	if ax != 0 {
		goto C
	}
	ay = 1
D:
	if ay != 0 {
		goto E
	}
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	X = e
	Y = k
	af = N
	Z = l
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	L = c
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cc = m.G1
	if cc == 0 {
		goto M
	}
	x = L
	D = X
	E = Y
	H = af
	F = Z
d:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	cf = m.G1
	if cf == 0 {
		goto P
	}
	aD = x
	aE = D
	aF = E
	aI = H
	aG = F
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	aa = aD
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cu = *(*float64)(unsafe.Add(a, uint32(u)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aO
	A = aS
	h = aP
	ag = aQ
	f = cu
	i = aR
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = r
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(y)+20)) = t
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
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
	a1 = *(*int32)(unsafe.Add(a, _consts[24]))
	J = a1
	goto j
k:
	m.StepsLeft = b - 1
	a3 = Fn7598(m, A, J)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		n = c
		o = h
		p = J
		t = f
		q = i
		r = 0
		goto a
	}
	O = a3
	goto l
m:
	j = O
	goto n
o:
	if j != 0 {
		X = h
		Y = j
		af = f
		Z = i
		goto H
	}
	if c == 0 {
		x = c
		D = h
		E = j
		H = f
		F = i
		goto d
	}
	if c&3 != 0 {
		x = c
		D = h
		E = j
		H = f
		F = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		D = h
		E = j
		H = f
		F = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = ai & -2
	P = aj
	k = aj
	l = ai
	goto p
q:
	K = P
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27705892 {
		al = K
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if Q != 0 {
		K = Q
		goto W
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, k, 27705892)
	a = m.M
	b = m.StepsLeft
	ak = 1
	ba = m.G1
	if ba == ak {
		n = c
		o = R
		p = k
		t = f
		q = l
		r = ak
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	am = c + 20
	if l&1 == 0 {
		goto X
	}
	an = am
Y:
	e = an
	goto x
X:
	S = *(*int32)(unsafe.Add(a, uint32(am)))
	if S == 0 {
		aD = c
		aE = S
		aF = k
		aI = f
		aG = l
		goto Q
	}
	an = S
	goto Y
y:
	ao = 0
	be = m.G1
	if be == 2 {
		goto Z
	}
	d = A
	ap = ao
	s = float64(0)
aa:
	bl = m.G1
	if bl == 2 {
		goto ab
	}
	v = ao
ac:
	bs = m.G1
	if bs != 0 {
		goto ad
	}
	U = base.B2i32(d == 0)
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	V = U
ag:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(v == as) != 0 {
		goto ah
	}
ai:
	bx = m.G1
	if bx == 0 {
		goto aj
	}
	at = V
ak:
	by = m.G1
	if by == 0 {
		goto al
	}
	w = at
am:
	bA = m.G1
	if bA == 0 {
		goto an
	}
ao:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(v == 1) != 0 {
		goto ap
	}
	ab = s
aq:
	bD = m.G1
	if bD == 0 {
		goto ar
	}
	ac = ab
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(v == 2) != 0 {
		goto at
	}
	ad = ac
au:
	bG = m.G1
	if bG == 0 {
		goto av
	}
	ae = ad
aw:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 3) != 0 {
		goto ax
	}
ay:
	bJ = m.G1
	if bJ == 0 {
		goto az
	}
	aH = ae
aA:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(v == 4) != 0 {
		goto aB
	}
	aw = d
aC:
	bN = m.G1
	if bN == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		n = c
		o = e
		p = k
		t = f
		q = l
		r = 2
		goto a
	}
	N = z
	goto z
Z:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	cv = *(*float64)(unsafe.Add(a, uint32(T)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = bj
	ap = bk
	s = cv
	goto aa
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = C
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	z = float64(0)
	goto b
ab:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto ac
ad:
	U = ap
	goto ae
af:
	if U == 0 {
		goto aE
	}
aF:
	aq = 0
	ar = base.B2i32(d&1 == aq)
	if ar == aq {
		goto aG
	}
	V = ar
	goto ag
aE:
	bu = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		at = bu
		goto ak
	}
	goto aF
aG:
	z = base.F64_convert_i32_s(d >> 1)
	goto b
ah:
	m.StepsLeft = b - 1
	Fn5098(m, d, 25187701)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		B = V
		G = s
		C = 0
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bz&31 - 4
	goto am
an:
	switch w {
	case 0:
		goto aH
	case 1:
		ae = s
		goto aw
	default:
		aH = s
		goto aA
	case 6:
	case 11:
		ac = s
		goto as
	}
	goto ao
aH:
	cw = *(*float64)(unsafe.Add(a, uint32(d+12)))
	z = cw
	goto b
ap:
	m.StepsLeft = b - 1
	cx = Fn4233(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		B = w
		G = s
		C = au
		goto c
	}
	ab = cx
	goto aq
ar:
	z = ab
	goto b
at:
	m.StepsLeft = b - 1
	cy = Fn7645(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = w
		G = ac
		C = 2
		goto c
	}
	ad = cy
	goto au
av:
	z = ad
	goto b
ax:
	m.StepsLeft = b - 1
	Fn5098(m, d, 25187701)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		B = w
		G = ae
		C = 3
		goto c
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	av = 4
	m.StepsLeft = b - 1
	bL = Fn7622(m, d, av, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		B = w
		G = aH
		C = av
		goto c
	}
	aw = bL
	goto aC
aD:
	cz = *(*float64)(unsafe.Add(a, uint32(aw+12)))
	z = cz
	goto b
A:
	ax = A
	goto B
C:
	ay = bY
	goto D
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto aI
	}
aJ:
	goto F
aI:
	az = 1
	m.StepsLeft = b - 1
	Fn1962(m, e, 0, 5, az)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == az {
		n = c
		o = e
		p = k
		t = N
		q = l
		r = 3
		goto a
	}
	goto aJ
G:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA + 1
	b5 = 202
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = base.I32_reinterpret_f32(base.F32_demote_f64(N))
	aC = 16711935
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.I32_rotr(aB, int32(24))&aC | base.I32_rotr(aB&aC, int32(8))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b7 + 4
	m.StepsLeft = b
	return c
I:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = b9
	goto J
K:
	m.StepsLeft = b - 1
	Fn5036(m, L, 25298112, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = L
		o = X
		p = Y
		t = af
		q = Z
		r = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25217716)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = x
		o = D
		p = E
		t = H
		q = F
		r = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = ch
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, aa, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = aa
		o = aE
		p = aF
		t = aI
		q = aG
		r = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2118(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, as, at, au, av, aw, D, ax, ay, az, e, n, T, aA, aB, aC int32
	var aD, aE, aF, aG, d, aH, o, U, aI, b, p, aJ, V, aK, aL, aM int32
	var aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, aX, E, aY, W, aZ int32
	var a0, r, a1, a2, X, a3, Y, a4, Z, aa, a5, a6, a7, a8, a9, ab int32
	var ba, bb, bc, bd, be, ac, bf, s, bg, ad, bh, f, bi, bj, ae, bk int32
	var t, bl, F, bm, bn, bo, bp, bq, u, br, bs, bt, bu, G, g, af int32
	var ag, bv, bw, bx, by, bz, bA, bB, H, bC, bD, ah, bE, h, I, bF int32
	var ai, bG, bH, J, bI, v, bJ, K, bK, bL, aj, bM, ak, al, bN, bO int32
	var bP, bQ, bR, bS, w, bT, bU, bV, am, bW, i, an, bX, x, bY, bZ int32
	var b0, b1, b2, b3, L, b4, b5, b6, y, z, N, b7, b8, b9, ca, cb int32
	var cc, cd, A, ce, ao, cf, cg, B, ch, ap, ci, cj, ck, cl, cm, O int32
	var P, cn, co, cp, cq, cr, cs, Q, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, R, cF, cG, cH, cI, cJ, cK, cL, cM, aq, cN, cO int32
	var cP, cQ, cR, cS, cT, ar, cU, cV, cW, cX, cY, cZ, c0, j, k, l int32
	var c1, c2, c3, c4, c5, c6, S, c7, c8, c9 int32
	_ = ck
	C = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	e = l0
	n = l1
	T = C
j:
	aA = m.G1
	if aA == 2 {
		goto k
	}
	d = C
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	o = T
	U = C
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	p = o
p:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(d == V) != 0 {
		goto q
	}
	s = p
r:
	bg = m.G1
	if base.B2i32(bg == 0)&base.B2i32(s != 2) != 0 {
		f = s
		goto s
	}
	ad = s
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	f = ad
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	t = e
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	i = f
y:
	an = 1
	bX = m.G1
	if bX != 0 {
		goto z
	}
	x = n<<(uint(an)%32) | an
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	m.StepsLeft = c
	return
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)+4))
	az = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = ax
	n = ay
	T = az
	goto j
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = l
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = c
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	d = aG
	goto l
m:
	o = 25228903
	U = n & 255
	goto n
o:
	switch U {
	case 0:
		ad = o
		goto t
	case 1:
		b = o
		goto a
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	case 18:
		goto W
	case 19:
		goto X
	case 20:
		goto Y
	case 21:
		goto Z
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	default:
	}
	b = 25228925
a:
	p = b
	goto p
ae:
	b = 25228713
	goto a
ad:
	b = 25228744
	goto a
ac:
	b = 25228430
	goto a
ab:
	b = 25228455
	goto a
aa:
	b = 25228795
	goto a
Z:
	b = 25228688
	goto a
Y:
	b = 25228636
	goto a
X:
	b = 25228401
	goto a
W:
	b = 25228663
	goto a
V:
	b = 25228850
	goto a
U:
	b = 25228224
	goto a
T:
	b = 25228543
	goto a
S:
	b = 25228516
	goto a
R:
	b = 25228570
	goto a
Q:
	b = 25228768
	goto a
P:
	b = 25228347
	goto a
O:
	b = 25228882
	goto a
N:
	b = 25228373
	goto a
M:
	b = 25228296
	goto a
L:
	b = 25228271
	goto a
K:
	b = 25228825
	goto a
J:
	b = 25228248
	goto a
I:
	b = 25228323
	goto a
H:
	b = 25228487
	goto a
G:
	b = 25228593
	goto a
q:
	aK = m.G1
	if aK == 2 {
		goto af
	}
	q = p
ag:
	aR = m.G1
	if aR == 2 {
		goto ah
	}
	E = 0
ai:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(E == W) != 0 {
		goto aj
	}
	r = q
ak:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
	Y = r
am:
	a4 = m.G1
	if a4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G1
	if bf == 1 {
		j = e
		k = p
		l = 0
		goto b
	}
	s = ac
	goto r
af:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto ag
e:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + ab
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + ab
	ac = 0
	goto d
ah:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto ai
aj:
	m.StepsLeft = c - 1
	aZ = Fn9499(m, q)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		Z = q
		aa = 0
		goto e
	}
	r = aZ
	goto ak
al:
	m.StepsLeft = c - 1
	a2 = Fn10566(m, r)
	a = m.M
	c = m.StepsLeft
	X = 1
	a3 = m.G1
	if a3 == X {
		Z = r
		aa = X
		goto e
	}
	Y = a2
	goto am
an:
	ac = Y
	goto d
u:
	m.StepsLeft = c
	return
v:
	m.StepsLeft = c - 1
	bj = Fn2322(m, e)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bk = m.G1
	if bk == ae {
		j = e
		k = f
		l = ae
		goto b
	}
	t = bj
	goto w
x:
	F = 0
	bm = m.G1
	if bm == 2 {
		goto ao
	}
	G = f
	g = t
	af = F
	ag = F
ap:
	bv = m.G1
	if bv == 2 {
		goto aq
	}
	H = F
ar:
	bC = m.G1
	if bC == 0 {
		goto as
	}
	h = af
	I = ag
at:
	bF = m.G1
	ai = 0
	if base.B2i32(bF == ai)|base.B2i32(H == ai) != 0 {
		goto au
	}
	J = g
av:
	bI = m.G1
	if bI == 0 {
		goto aw
	}
	v = J
ax:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(H == 1) != 0 {
		goto ay
	}
	aj = v
az:
	bM = m.G1
	if bM == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		j = t
		k = f
		l = 2
		goto b
	}
	i = am
	goto y
ao:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = br
	g = bu
	af = bs
	ag = bt
	goto ap
g:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = al
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	am = 0
	goto f
aq:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	H = bB
	goto ar
as:
	bD = m.G0
	ah = bD - 16
	m.G0 = ah
	m.StepsLeft = c - 1
	bE = Fn12676(m, g)
	a = m.M
	c = m.StepsLeft
	h = ah
	I = bE
	goto at
au:
	m.StepsLeft = c - 1
	bG = Fn9495(m, g, I)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ak = g
		al = 0
		goto g
	}
	J = bG
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	v = h + 12
	goto ax
ay:
	K = 1
	m.StepsLeft = c - 1
	bK = Fn7613(m, K, v, G)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == K {
		ak = v
		al = K
		goto g
	}
	aj = bK
	goto az
aA:
	m.G0 = h + 16
	am = aj
	goto f
z:
	x = t
	goto A
B:
	bZ = m.G1
	if bZ == 2 {
		goto aB
	}
	y = i
	z = 25275734
	N = x
aC:
	b7 = m.G1
	if b7 == 2 {
		goto aD
	}
	A = 0
aE:
	ce = m.G1
	ao = 0
	if base.B2i32(ce == ao)|base.B2i32(A == ao) != 0 {
		goto aF
	}
	B = z
aG:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(A == 1) != 0 {
		goto aH
	}
aI:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(A == 2) != 0 {
		goto aJ
	}
aK:
	cm = m.G1
	if cm == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cw = m.G1
	if cw == 1 {
		j = x
		k = i
		l = 3
		goto b
	}
	goto C
aB:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	y = b4
	z = b5
	N = b6
	goto aC
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	goto h
aD:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	A = cd
	goto aE
aF:
	m.StepsLeft = c - 1
	cf = Fn9947(m, z)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		O = z
		P = 0
		goto c
	}
	B = cf
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn10658(m, y)
	a = m.M
	c = m.StepsLeft
	ap = 1
	ci = m.G1
	if ci == ap {
		O = B
		P = ap
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = c - 1
	ck = Fn10662(m, y, B, N)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		O = B
		P = 2
		goto c
	}
	goto aK
D:
	cy = m.G1
	if cy == 2 {
		goto aL
	}
	R = i
aM:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aN
	}
	aq = 0
aO:
	if base.B2i32(cF == 0)|base.B2i32(aq == 0) != 0 {
		goto aP
	}
aQ:
	cO = m.G1
	if cO == 0 {
		goto aR
	}
aS:
	cZ = m.G1
	if cZ == 1 {
		j = x
		k = i
		l = 4
		goto b
	}
	goto E
aL:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	R = cE
	goto aM
aT:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + ar
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = R
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + ar
	goto aS
aN:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aq = cM
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn5234(m, R, 6, 10)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var cw, cx, e, c, E, cy, aT, cz, cA, cB, cC, cD, ac, cE, cF, cG int32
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
	c = A
	E = B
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
	az = by
	aA = bz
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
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
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aD
	bM = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.G0 = V + U
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	z = bN
	A = 0
	B = bO
	h = aC
	goto t
u:
	aF = 0
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	C = z
	D = B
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
	b8 = Fn5081(m, C, 27870368)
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
	ce = Fn9988(m, aK, D, v+12)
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
		n = A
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
	if aa == 27706084 {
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
	m.StepsLeft = b - 1
	aS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = ab + aR
	cx = *(*int32)(unsafe.Add(a, _consts[26]))
	e = cw
	c = n
	E = cx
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
		r = c
		s = E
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
	cR = Fn5081(m, F, 27870368)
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
	cX = Fn9988(m, aY, G, w+12)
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
	dc = Fn5252(m, 1327, e, o)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		p = d
		q = e
		r = c
		s = o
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
		r = c
		s = o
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
	dy = *(*int32)(unsafe.Add(a, _consts[27]))
	J = dy
	goto aE
aF:
	m.StepsLeft = b - 1
	dA = Fn7598(m, j, J)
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
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	K = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25377127, 0)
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
	m.StepsLeft = b - 1
	bb = Fn11093(m)
	a = m.M
	b = m.StepsLeft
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
	dW = Fn5252(m, T, d, N)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = d
		q = N
		r = c
		s = L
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
		r = c
		s = L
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
	ei = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = ei
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn7598(m, k, Q)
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
	en = *(*int32)(unsafe.Add(a, _consts[7]))
	R = en
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25377127, 0)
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
	m.StepsLeft = b - 1
	bm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(bm+76))) = aw
	m.G0 = P + 16
	goto m
U:
	m.G0 = h + 16
	m.StepsLeft = b
	return S
}
func Fn2147(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cU, cV, cW, cX, cY, O, cZ, c0, d, bf, c1, c2, c3, c4, c5 int32
	var c6, c7, e, c8, c9, da, l, bg, db, ar, dc, bh, dd, bi, de, df int32
	var dg, dh, di, bj, dj, x, dk, dl, dm, dn, do, dp, dq, bk, dr, as int32
	var ds, bl, dt, du, dv, dw, dx, dy, dz, dA, bm, dB, dC, dD, dE, dF int32
	var P, dG, dH, dI, dJ, dK, Q, dL, dM, dN, bn, bo, bp, dO, dP, dQ int32
	var dR, dS, dT, dU, at, dV, dW, au, bq, dX, R, S, av, dY, br, dZ int32
	var d0, o, d1, aw, d2, d3, d4, bs, d5, d6, bt, bu, bv, d7, d8, d9 int32
	var ea, eb, ec, T, ed, ee, ef, bw, bx, eg, ax, eh, y, ei, ay, ej int32
	var ek, el, em, en, by, eo, ep, t, bz, eq, er, es, et, eu, ev, ew int32
	var bA, ex, bB, G, bC, ey, bD, bE, ez, eA, eB, bF, bG, eC, eD, bH int32
	var az, eE, eF, eG, eH, eI, eJ, eK, bI, eL, eM, eN, aA, eO, z, eP int32
	var aB, eQ, eR, eS, eT, eU, bJ, eV, eW, p, bK, eX, eY, eZ, e0, e1 int32
	var e2, e3, bL, e4, aC, e5, e6, aD, aE, e7, bM, e8, bN, aF, e9, bO int32
	var bP, fa, fb, bQ, aG, fc, fd, fe, ff, fg, fh, fi, bR, fj, fk, fl int32
	var U, fm, V, fn, aH, fo, fp, fq, fr, fs, W, ft, fu, fv, fw, X int32
	var aI, bS, bT, fx, fy, fz, fA, fB, fC, fD, bU, fE, fF, fG, aJ, aK int32
	var fH, bV, fI, fJ, bW, fK, fL, fM, fN, fO, fP, fQ, Y, fR, fS, fT int32
	var bX, fU, H, fV, fW, fX, bY, fY, A, aL, fZ, aM, f0, f1, f2, f3 int32
	var f4, bZ, f5, f6, q, b0, f7, f8, f9, ga, gb, gc, gd, b1, ge, aN int32
	var gf, gg, aO, aP, gh, b2, gi, b3, aQ, gj, b4, b5, gk, gl, b6, aR int32
	var gm, gn, gp, gq, gr, gs, gt, b7, gu, gv, gw, Z, gx, B, gy, I int32
	var gz, gA, gB, gC, gD, J, gE, gF, gG, gH, gI, c, b8, b9, aS, aa int32
	var gJ, gK, gL, gM, gN, gO, gP, aT, gQ, ca, r, ab, gR, gS, C, ac int32
	var gT, aU, gU, cb, cc, cd, ad, ae, gV, ce, cf, gW, gX, aV, gY, cg int32
	var gZ, g0, g1, g2, ch, g3, ci, cj, af, ag, aW, aX, g4, g5, g6, ah int32
	var ck, cl, aY, g7, cm, g8, g9, ha, aZ, hb, hc, cn, co, hd, cp, cq int32
	var cr, cs, ct, he, hf, hg, hh, hi, hj, K, hk, hl, hm, D, hn, ai int32
	var ho, a0, hp, hq, hr, hs, ht, aj, hu, hv, hw, hx, ak, a1, cu, cv int32
	var hy, hz, hA, hB, hC, hD, hE, cw, hF, hG, hH, a2, a3, hI, cx, hJ int32
	var hK, cy, hL, hM, hN, hO, hP, hQ, hR, al, hS, hT, hU, cz, hV, L int32
	var hW, hX, hY, cA, hZ, cB, a4, h0, h1, am, h2, h3, h4, cC, a5, h5 int32
	var cD, h6, h7, h8, h9, ia, a6, ib, cE, ic, id, ie, ig, ih, ii, ij int32
	var cF, ik, cG, il, an, im, cH, cI, in, io, n, ip, cJ, cK, cL, iq int32
	var cM, ir, is, it, iu, iv, iw, ix, a7, iy, iz, iA, a8, iB, cN, cO int32
	var iC, g, h, i, iD, iE, iF, iG, iH, iI, ao, iJ, iK, iL int32
	var iM, f, cP, iN, iO, a9, u, iP, ba, iQ, iR, v, cQ, cR, s, j int64
	var iS, w, bb, iT, bc, iU, iV, cS, N, ap, iW, bd, E, F, be, cT float64
	var k float64
	aq = 0
	cU = m.G1
	if cU == 2 {
		goto t
	}
	d = l0
	bf = aq
	f = 0
	w = float64(0)
u:
	c1 = m.G1
	if c1 == 2 {
		goto v
	}
	e = aq
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	l = bf
	bg = aq
y:
	db = m.G1
	if db == 0 {
		goto z
	}
A:
	dd = m.G1
	bi = 0
	if base.B2i32(dd == bi)|base.B2i32(e == bi) != 0 {
		goto B
	}
	ap = w
C:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ax = d
E:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	y = ax
	E = ap
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	z = l
I:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	V = y
K:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	H = V
M:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	bY = z
O:
	fY = m.G1
	if fY == 0 {
		goto P
	}
	A = H
	aL = bY
	F = E
Q:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	B = aL
S:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	ai = A
U:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	L = ai
W:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 9) != 0 {
		goto X
	}
	cA = B
Y:
	hZ = m.G1
	if hZ == 0 {
		goto Z
	}
	cB = L
	a4 = cA
	be = F
aa:
	h0 = m.G1
	if h0 == 0 {
		goto ab
	}
	am = cB
ac:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
ae:
	h4 = m.G1
	if h4 == 0 {
		goto af
	}
	cC = am
	a5 = a4
	ba = f
	cT = be
ag:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 11) != 0 {
		goto ah
	}
	cN = a5
ai:
	cO = cN
aj:
	iC = m.G1
	if iC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	iM = *(*int64)(unsafe.Add(a, uint32(O)+8))
	iS = *(*float64)(unsafe.Add(a, uint32(O)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = cZ
	bf = c0
	f = iM
	w = iS
	goto u
a:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = i
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(ao)+16)) = k
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 24
	m.StepsLeft = b
	return 0
v:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	e = c7
	goto w
x:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9&63)+uint32(_consts[28]))))
	l = 2
	bg = da - 1
	goto y
z:
	switch bg {
	case 0:
		goto al
	case 1:
	case 2:
		y = d
		E = w
		goto G
	case 3:
		A = d
		aL = l
		F = w
		goto Q
	case 4:
		cO = l
		goto aj
	default:
		cB = d
		a4 = l
		be = w
		goto aa
	}
	goto A
al:
	cP = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if ar&36 != 0 {
		goto am
	}
	if ar&8 != 0 {
		goto an
	}
	if ar&18 == 0 {
		a9 = cP
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == 0 {
		a9 = cP
		goto j
	}
	m.StepsLeft = b - 1
	iO = Fn2258(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = iO
j:
	u = a9
d:
	if 2147483647 < uint64(u+1073741824) {
		cC = d
		a5 = l
		ba = u
		cT = w
		goto ag
	}
	bh = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(u)<<(uint(bh)%32) | bh
am:
	iN = *(*int64)(unsafe.Add(a, uint32(d)))
	u = iN
	goto d
an:
	bb = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bb, float64(-9.223372036854775e+18)) != 0 {
		goto ao
	}
	if base.F64_gt(bb, float64(9.223372036854775e+18)) != 0 {
		goto ap
	}
	u = base.I64_trunc_sat_f64_s(bb)
	goto d
ao:
	u = int64(-9223372036854775807 - 1)
	goto d
ap:
	u = 9223372036854775807
	goto d
B:
	de = m.G1
	if de == 2 {
		goto aq
	}
	x = d
	bc = float64(0)
ar:
	dk = m.G1
	if dk == 2 {
		goto as
	}
	bk = 0
at:
	dr = m.G1
	if dr == 0 {
		goto au
	}
av:
	ds = m.G1
	bl = 0
	if base.B2i32(ds == bl)|base.B2i32(bk == bl) != 0 {
		goto aw
	}
	cS = bc
ax:
	du = m.G1
	if du == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dE = m.G1
	if dE == 1 {
		g = d
		h = l
		j = f
		k = w
		i = 0
		goto a
	}
	ap = N
	goto C
aq:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	iT = *(*float64)(unsafe.Add(a, uint32(bj)+4))
	x = dj
	bc = iT
	goto ar
az:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = x
	*(*float64)(unsafe.Add(a, uint32(bm)+4)) = bc
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	N = float64(0)
	goto c
as:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bk = dq
	goto at
au:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if as&8 != 0 {
		goto aA
	}
	if as&36 != 0 {
		goto aB
	}
	if as&18 == 0 {
		goto aC
	}
	goto av
aA:
	iU = *(*float64)(unsafe.Add(a, uint32(x)))
	N = iU
	goto c
aB:
	iP = *(*int64)(unsafe.Add(a, uint32(x)))
	N = base.F64_convert_i64_s(iP)
	goto c
aC:
	N = float64(0)
	goto c
aw:
	m.StepsLeft = b - 1
	iV = Fn2259(m, x)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto az
	}
	cS = iV
	goto ax
ay:
	N = cS
	goto c
D:
	P = 0
	dG = m.G1
	if dG == 2 {
		goto aD
	}
	bd = ap
	bn = P
	bo = P
	bp = P
aE:
	dO = m.G1
	if dO == 2 {
		goto aF
	}
	at = P
aG:
	dV = m.G1
	if dV == 0 {
		goto aH
	}
	R = bn
	S = bo
	av = bp
aI:
	dY = m.G1
	br = 0
	if base.B2i32(dY == br)|base.B2i32(at == br) != 0 {
		goto aJ
	}
	o = R
aK:
	d1 = m.G1
	if d1 == 0 {
		goto aL
	}
	aw = S
aM:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
aO:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bx = 1
	eg = m.G1
	if eg == bx {
		g = d
		h = l
		j = f
		k = ap
		i = bx
		goto a
	}
	ax = bw
	goto E
aD:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dK)))
	iW = *(*float64)(unsafe.Add(a, uint32(Q)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bd = iW
	bn = dN
	bo = dL
	bp = dM
	goto aE
l:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bv
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*float64)(unsafe.Add(a, uint32(T))) = bd
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = av
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	bw = 0
	goto k
aF:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto aG
aH:
	dW = m.G0
	au = dW - 16
	m.G0 = au
	m.StepsLeft = b - 1
	bq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bq
	dX = *(*int32)(unsafe.Add(a, _consts[30]))
	R = bq
	S = dX
	av = au
	goto aI
aJ:
	m.StepsLeft = b - 1
	dZ = Fn5601(m, R, S, 4, 20)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bt = R
		bu = S
		bv = 0
		goto l
	}
	o = dZ
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = bd
	aw = base.B2i32(o == 0)
	goto aM
aN:
	if aw != 0 {
		goto e
	}
	if o&3 != 0 {
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if d3&8 != 0 {
		goto e
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10560(m, o)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d5 = m.G1
	if d5 == bs {
		bt = o
		bu = aw
		bv = bs
		goto l
	}
	goto e
aQ:
	m.G0 = av + 16
	bw = o
	goto k
F:
	m.StepsLeft = b
	return ax
H:
	ay = 0
	ej = m.G1
	if ej == 2 {
		goto aR
	}
	t = y
	bz = ay
aS:
	eq = m.G1
	if eq == 2 {
		goto aT
	}
	bA = ay
aU:
	ex = m.G1
	if ex == 0 {
		goto aV
	}
	G = bz
	bC = ay
aW:
	ey = m.G1
	if ey == 0 {
		goto aX
	}
aY:
	eB = m.G1
	bF = 0
	if base.B2i32(eB == bF)|base.B2i32(bA == bF) != 0 {
		goto aZ
	}
	bH = G
a0:
	az = bH
m:
	eE = m.G1
	if eE == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eO = m.G1
	if eO == 1 {
		g = y
		h = l
		j = f
		k = E
		i = 2
		goto a
	}
	z = aA
	goto I
aR:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(by)))
	ep = *(*int32)(unsafe.Add(a, uint32(by)+4))
	t = eo
	bz = ep
	goto aS
a2:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = G
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	aA = 0
	goto h
aT:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bA = ew
	goto aU
aV:
	bB = 0
	G = bB
	bC = base.B2i32(t == bB)
	goto aW
aX:
	if bC != 0 {
		az = G
		goto m
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	bE = 514
	if bD&bE != bE {
		goto a3
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	if ez == 1 {
		eA = *(*int32)(unsafe.Add(a, uint32(t)+8))
		aA = eA
		goto h
	}
a3:
	if bD&1 != 0 {
		az = G
		goto m
	}
	goto aY
aZ:
	bG = 1
	m.StepsLeft = b - 1
	eC = Fn2260(m, t, bG)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bG {
		goto a2
	}
	bH = eC
	goto a0
a1:
	aA = az
	goto h
J:
	aB = 0
	eQ = m.G1
	if eQ == 2 {
		goto a4
	}
	p = y
	bK = aB
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	bL = aB
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	aD = bK
	aE = aB
a9:
	e7 = m.G1
	if e7 == 0 {
		goto ba
	}
	aF = aD
bb:
	e9 = m.G1
	bO = 0
	if base.B2i32(e9 == bO)|base.B2i32(bL == bO) != 0 {
		goto bc
	}
	bQ = aF
bd:
	aG = bQ
n:
	fc = m.G1
	if fc == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fm = m.G1
	if fm == 1 {
		g = y
		h = z
		j = f
		k = E
		i = 3
		goto a
	}
	V = U
	goto K
a4:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	p = eV
	bK = eW
	goto a5
bf:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = p
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aF
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	U = 0
	goto f
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bL = e3
	goto a7
a8:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if aC&2 == 0 {
		goto bg
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	if e5 == 1 {
		e6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		U = e6
		goto f
	}
bg:
	aD = base.B2i32(aC&16 == 0)
	aE = aC
	goto a9
ba:
	if aD == 0 {
		goto bh
	}
	bN = 0
	if aE&1 != 0 {
		aG = bN
		goto n
	}
	aF = bN
	goto bb
bh:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aE&1024 == 0 {
		aG = bM
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	U = bM + e8
	goto f
bc:
	bP = 1
	m.StepsLeft = b - 1
	fa = Fn2389(m, p, bP)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == bP {
		goto bf
	}
	bQ = fa
	goto bd
be:
	U = aG
	goto f
L:
	aH = 0
	fo = m.G1
	if fo == 2 {
		goto bi
	}
	X = z
	aI = V
	bS = aH
	bT = aH
bj:
	fx = m.G1
	if fx == 2 {
		goto bk
	}
	bU = aH
bl:
	fE = m.G1
	if fE == 0 {
		goto bm
	}
	aJ = bS
	aK = bT
bn:
	fH = m.G1
	bV = 0
	if base.B2i32(fH == bV)|base.B2i32(bU == bV) != 0 {
		goto bo
	}
	bW = X
bp:
	fK = m.G1
	if fK == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fU = m.G1
	if fU == 1 {
		g = V
		h = z
		j = f
		k = E
		i = 4
		goto a
	}
	H = bX
	goto M
bi:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 16
	fs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	fu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = ft
	aI = fu
	bS = fw
	bT = fv
	goto bj
br:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	bX = 0
	goto o
bk:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bU = fD
	goto bl
bm:
	fF = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fG = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	aJ = fF
	aK = fG
	goto bn
bo:
	m.StepsLeft = b - 1
	fI = Fn9473(m, aJ, X, aI, aK)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto br
	}
	bW = fI
	goto bp
bq:
	bX = bW
	goto o
N:
	m.StepsLeft = b - 1
	fW = Fn7602(m, H)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		g = H
		h = z
		j = f
		k = E
		i = 5
		goto a
	}
	bY = fW
	goto O
P:
	m.StepsLeft = b
	return H
R:
	aM = 0
	f0 = m.G1
	if f0 == 2 {
		goto bs
	}
	q = A
	b0 = aM
bt:
	f7 = m.G1
	if f7 == 2 {
		goto bu
	}
	b1 = aM
bv:
	ge = m.G1
	if ge == 0 {
		goto bw
	}
	aO = b0
	aP = aM
bx:
	gh = m.G1
	if gh == 0 {
		goto by
	}
	aQ = aO
bz:
	gj = m.G1
	b4 = 0
	if base.B2i32(gj == b4)|base.B2i32(b1 == b4) != 0 {
		goto bA
	}
	b6 = aQ
bB:
	aR = b6
p:
	gm = m.G1
	if gm == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gx = m.G1
	if gx == 1 {
		g = A
		h = aL
		j = f
		k = F
		i = 6
		goto a
	}
	B = Z
	goto S
bs:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	q = f5
	b0 = f6
	goto bt
bD:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aQ
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 8
	Z = 0
	goto g
bu:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	b1 = gd
	goto bv
bw:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aN&2 == 0 {
		goto bE
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if gf == 1 {
		gg = *(*int32)(unsafe.Add(a, uint32(q)+12))
		Z = gg
		goto g
	}
bE:
	aO = base.B2i32(aN&16 == 0)
	aP = aN
	goto bx
by:
	if aO == 0 {
		goto bF
	}
	b3 = 0
	if aP&1 != 0 {
		aR = b3
		goto p
	}
	aQ = b3
	goto bz
bF:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aP&1024 == 0 {
		aR = b2
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = b2 + gi
	goto g
bA:
	b5 = 1
	m.StepsLeft = b - 1
	gk = Fn2389(m, q, b5)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == b5 {
		goto bD
	}
	b6 = gk
	goto bB
bC:
	Z = aR
	goto g
T:
	I = 0
	gz = m.G1
	if gz == 2 {
		goto bG
	}
	c = A
	b8 = I
	b9 = I
	aS = I
	aa = I
bH:
	gJ = m.G1
	if gJ == 2 {
		goto bI
	}
	aT = I
bJ:
	gQ = m.G1
	if gQ == 0 {
		goto bK
	}
	r = b8
	ab = b9
bL:
	gR = m.G1
	if gR == 0 {
		goto bM
	}
	C = ab
	ac = aS
bN:
	gT = m.G1
	if gT == 0 {
		goto bO
	}
	ad = ac
	ae = aa
bP:
	gV = m.G1
	ce = 0
	if base.B2i32(gV == ce)|base.B2i32(aT == ce) != 0 {
		goto bQ
	}
	aV = r
bR:
	gY = m.G1
	if gY == 0 {
		goto bS
	}
	ci = aV
	cj = C
bT:
	af = ci
	ag = cj
	aW = ad
	aX = ae
q:
	g4 = m.G1
	if g4 == 0 {
		goto bU
	}
	ah = af
	ck = ag
	cl = aW
	aY = aX
bV:
	g7 = m.G1
	if g7 == 0 {
		goto bW
	}
bX:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aT == 1) != 0 {
		goto bY
	}
	cn = aY
bZ:
	co = cn
b0:
	hd = m.G1
	if hd == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hn = m.G1
	if hn == 1 {
		g = A
		h = B
		j = f
		k = F
		i = 7
		goto a
	}
	ai = D
	goto U
bG:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = gE
	b8 = gI
	b9 = gF
	aS = gG
	aa = gH
	goto bH
r:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ct
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cs
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	D = 0
	goto b
bI:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	aT = gP
	goto bJ
bK:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = ca
	ab = base.B2i32(ca&18 == 0)
	goto bL
bM:
	if ab != 0 {
		ah = r
		ck = ab
		cl = aS
		aY = aa
		goto bV
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = gS
	ac = base.B2i32(r&1024 == 0)
	goto bN
bO:
	if ac != 0 {
		af = r
		ag = C
		aW = ac
		aX = aa
		goto q
	}
	aU = 0
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = gU + C
	if cb <= aU {
		goto b2
	}
	cd = cb
b3:
	ad = cd
	ae = aU
	goto bP
b2:
	cc = 1
	if r&16 == 0 {
		af = r
		ag = C
		aW = cc
		aX = aU
		goto q
	}
	cd = cc
	goto b3
bQ:
	cf = 1
	m.StepsLeft = b - 1
	gW = Fn2312(m, c, ad, cf)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == cf {
		cp = r
		cq = C
		cr = ad
		cs = ae
		ct = 0
		goto r
	}
	aV = gW
	goto bR
bS:
	if aV != 0 {
		co = ae
		goto b0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg != 0 {
		goto b4
	}
b5:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = g1 + g2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ci = g3 & -1537
	cj = ch
	goto bT
b4:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, gZ+g0, int32(0), cg)
	goto b5
bU:
	g5 = af | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(g5)
	if ag != 0 {
		g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = g6
		goto b
	}
	D = 0
	goto b
bW:
	cm = 514
	if ah&cm != cm {
		goto b6
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if g8 == 1 {
		g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = g9
		goto b
	}
b6:
	if ah&1 == 0 {
		goto bX
	}
	D = 0
	goto b
bY:
	aZ = 1
	m.StepsLeft = b - 1
	hb = Fn2260(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == aZ {
		cp = ah
		cq = ck
		cr = cl
		cs = aY
		ct = aZ
		goto r
	}
	cn = hb
	goto bZ
b1:
	D = co
	goto b
V:
	a0 = 0
	hp = m.G1
	if hp == 2 {
		goto b7
	}
	ak = ai
	a1 = B
	cu = a0
	cv = a0
b8:
	hy = m.G1
	if hy == 2 {
		goto b9
	}
	cw = a0
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	a2 = cu
	a3 = cv
cc:
	hI = m.G1
	cx = 0
	if base.B2i32(hI == cx)|base.B2i32(cw == cx) != 0 {
		goto cd
	}
	cy = ak
ce:
	hL = m.G1
	if hL == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hV = m.G1
	if hV == 1 {
		g = ai
		h = B
		j = f
		k = F
		i = 8
		goto a
	}
	L = cz
	goto W
b7:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	hv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = hu
	a1 = hv
	cu = hx
	cv = hw
	goto b8
cg:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a2
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	cz = 0
	goto s
b9:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	cw = hE
	goto ca
cb:
	hG = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	hH = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	a2 = hG
	a3 = hH
	goto cc
cd:
	m.StepsLeft = b - 1
	hJ = Fn9473(m, a2, ak, a1, a3)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cg
	}
	cy = hJ
	goto ce
cf:
	cz = cy
	goto s
X:
	m.StepsLeft = b - 1
	hX = Fn7602(m, L)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		g = L
		h = B
		j = f
		k = F
		i = 9
		goto a
	}
	cA = hX
	goto Y
Z:
	m.StepsLeft = b
	return L
ab:
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	am = h1
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25265191, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		g = am
		h = a4
		j = f
		k = be
		i = 10
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cD = 0
	h6 = m.G1
	if h6 == 2 {
		goto ch
	}
	v = ba
	cE = cD
	cQ = 0
ci:
	ic = m.G1
	if ic == 2 {
		goto cj
	}
	cF = cD
ck:
	ik = m.G1
	if ik == 0 {
		goto cl
	}
	an = cE
	s = cQ
cm:
	im = m.G1
	cH = 0
	if base.B2i32(im == cH)|base.B2i32(cF == cH) != 0 {
		goto cn
	}
	n = an
co:
	ip = m.G1
	if ip == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iB = m.G1
	if iB == 1 {
		g = cC
		h = a5
		j = ba
		k = cT
		i = 11
		goto a
	}
	cN = a8
	goto ai
ch:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 20
	ia = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	iQ = *(*int64)(unsafe.Add(a, uint32(a6)))
	iR = *(*int64)(unsafe.Add(a, uint32(a6)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	v = iQ
	cE = ib
	cQ = iR
	goto ci
cq:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = v
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = s
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	a8 = 0
	goto i
cj:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cF = ij
	goto ck
cl:
	if !(uint64(v+1073741824) <= 2147483647) {
		cR = v >> 63
		il = *(*int32)(unsafe.Add(a, _consts[29]))
		an = il
		s = cR ^ v - cR
		goto cm
	}
	cG = 1
	a8 = base.I32_wrap_i64(v)<<(uint(cG)%32) | cG
	goto i
cn:
	cI = 1
	m.StepsLeft = b - 1
	in = Fn4174(m, an, 2, cI)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == cI {
		goto cq
	}
	n = in
	goto co
cp:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if cJ&16384 != 0 {
		goto cr
	}
	iq = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int64)(unsafe.Add(a, uint32(iq))) = s
	if 4294967296 <= uint64(s) {
		goto cs
	}
	cM = base.B2i32(base.I32_wrap_i64(s) != 0)
ct:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cM
cu:
	if v < 0 {
		goto cv
	}
cw:
	a8 = n
	goto i
cr:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto cx
	}
	cK = 0
cy:
	if 4294967296 <= uint64(s) {
		goto cz
	}
	cL = cK
cA:
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ&-16744449 | cL
	goto cu
cx:
	cK = 32768
	goto cy
cz:
	cL = 65536
	goto cA
cs:
	cM = 2
	goto ct
cv:
	ir = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ir & -8193
	goto cw
ak:
	m.StepsLeft = b
	return cO
}
func Fn2309(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, V, W, X, Y, Z, k, aa, ab, ac, ad, e, D, l, E, ae int32
	var af, ag, ah, ai, aj, ak, f, al, am, an, n, b, ao, F, t, ap int32
	var G, aq, ar, H, as, at, o, au, av, u, aw, I, J, v, ax, ay int32
	var K, az, w, aA, L, aB, N, O, x, aC, P, d, y, aD, p, aE int32
	var aF, aG, aH, aI, aJ, Q, R, z, aK, aL, aM, A, aN, aO, q, aP int32
	var aQ, r, aR, aS, aT, B, aU, aV, aW, aX, aY, S, T, U, aZ, a0 int32
	var C, a1, a2, a3, a4, a5, a6, g, h, i, a7, a8, a9, ba, bb, bc int32
	var s, bd, be, bf int32
	_, _ = aV, aX
	j = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	e = l0
	D = j
	l = j
	E = j
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	f = j
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	n = D
	b = E
k:
	ao = m.G1
	if n != 0 {
		goto l
	}
	F = 1
m:
	t = 0
	ap = m.G1
	if base.B2i32(ap == t)|base.B2i32(f == t) != 0 {
		goto n
	}
	G = t
o:
	if G != 0 {
		goto p
	}
	H = n
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	o = H
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	u = o
u:
	aw = m.G1
	if aw|u == 0 {
		goto v
	}
	v = u
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	w = v
y:
	aA = m.G1
	if aA == 0 {
		x = w
		goto c
	}
	L = w
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	O = L
B:
	x = O
c:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	d = x
	y = l
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	p = y
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	z = p
H:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	aM = m.G1
	if aM == 0 {
		goto b
	}
	A = z
d:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	q = A
L:
	aP = m.G1
	if aP == 0 {
		goto M
	}
	r = q
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	B = r
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	T = B
R:
	U = T
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	C = U
U:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto W
	}
e:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aa
	D = ad
	l = ab
	E = ac
	goto g
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = i
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = c
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+151)))
	n = base.B2i32(an != 2)
	b = am
	goto k
l:
	F = ao
	goto m
n:
	G = F
	goto o
p:
	m.StepsLeft = c - 1
	aq = Fn2382(m, e)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		g = n
		h = l
		i = 0
		goto a
	}
	H = aq
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(e)+32))
	o = base.B2i32(at < 0)
	goto s
t:
	if o != 0 {
		x = o
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+312))
	u = av
	goto u
v:
	I = *(*int32)(unsafe.Add(a, uint32(e)+124))
	J = base.B2i32(I == 0)
	if I == 0 {
		L = J
		goto z
	}
	v = J
	goto w
x:
	m.StepsLeft = c - 1
	ay = Fn2307(m, e)
	a = m.M
	c = m.StepsLeft
	K = 1
	az = m.G1
	if az == K {
		g = v
		h = l
		i = K
		goto a
	}
	w = ay
	goto y
A:
	N = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = N
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(e)+124))
	d = P
	y = base.B2i32(P == 0)
	goto D
E:
	if y != 0 {
		goto e
	}
	p = base.B2i32(b == 0)
	goto F
G:
	if p != 0 {
		A = p
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aF) <= uint32(d) {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aG) <= uint32(d) {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aI)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		goto b
	}
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+552))
	R = base.B2i32(Q == 0)
	if Q == 0 {
		A = R
		goto d
	}
	z = R
	goto H
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	goto b
I:
	m.StepsLeft = c - 1
	Fn2242(m, b, d)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = d
		h = z
		i = 2
		goto a
	}
	goto J
K:
	aO = *(*int32)(unsafe.Add(a, _consts[31]))
	q = base.B2i32(aO == 0)
	goto L
M:
	if q != 0 {
		U = q
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[33]))
	r = aQ
	goto N
O:
	m.StepsLeft = c - 1
	aS = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = d
		h = r
		i = 3
		goto a
	}
	B = aS
	goto P
Q:
	aV = 28480488
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = aW - B
	aX = 28480524
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	S = aY - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = S
	T = S
	goto R
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	C = a0
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = d
		h = C
		i = 4
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c
	return a5 & a6
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ae, af, ag, ah, ai, e, aj, ak, al, am, an, f, d, j, g int32
	var L, ao, ap, aq, ar, as, at, au, k, av, N, O, z, l, aw, n int32
	var ax, P, A, ay, Q, az, aA, aB, p, aC, B, aD, aE, R, aF, o int32
	var q, aG, r, aH, aI, aJ, S, T, C, D, c, aK, U, aL, E, V int32
	var aM, W, F, G, aN, aO, h, aP, aQ, H, aR, aS, aT, I, aU, X int32
	var aV, Y, aW, aX, aY, Z, aa, aZ, a0, ab, a1, a2, a3, a4, a5, a6 int32
	var s, t, u, v, w, a7, a8, a9, ba, bb, bc, i, bd, be, bf int32
	var bg, x, J, y, ac, ad int64
	K = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	f = l0
	d = l1
	x = l2
	j = l3
	g = l4
	L = K
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	k = K
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	y = x
	z = g
	l = L
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	n = z
k:
	ax = m.G1
	if n != 0 {
		goto l
	}
	P = 1
m:
	A = 0
	ay = m.G1
	if base.B2i32(ay == A)|base.B2i32(k == A) != 0 {
		goto n
	}
	Q = A
o:
	if Q != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	p = f
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	R = p
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	o = R
	q = n
w:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	r = base.I32_wrap_i64(y)
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	C = o
	D = d
	c = q
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	E = C
	V = D
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	F = E
	G = V
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	h = F
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	H = G
K:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	I = h
M:
	aU = m.G1
	if aU != 0 {
		goto N
	}
	ac = base.I64_extend_i32_s(I)
O:
	X = I
	ad = ac
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	Z = X
R:
	aa = Z
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
U:
	a0 = m.G1
	if a0 == 0 {
		goto V
	}
c:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
a:
	m.StepsLeft = b
	return
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	d = an
	x = bg
	j = ak
	g = al
	L = am
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 28
	m.StepsLeft = b
	return
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto g
h:
	switch g - 1 {
	case 0, 15:
		J = x
		O = g
		goto X
	default:
	}
	if g == 4 {
		goto Y
	}
	N = g
Z:
	J = x & -2
	O = N
X:
	y = J
	z = O
	l = base.B2i32(uint64(J) < 2147483648)
	goto i
Y:
	N = 2
	goto Z
j:
	if l != 0 {
		o = f
		q = z
		goto w
	}
	n = base.B2i32(4294967293 < uint32(j-1))
	goto k
l:
	P = ax
	goto m
n:
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = f
		t = d
		u = n
		v = l
		w = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 18
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aB
	goto s
t:
	B = 1
	m.StepsLeft = b - 1
	aD = Fn2315(m, p, 25252510, -1, B, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == B {
		s = p
		t = d
		u = n
		v = l
		w = B
		goto b
	}
	R = aD
	goto u
v:
	m.StepsLeft = b
	return
x:
	r = l
	goto y
z:
	m.StepsLeft = b - 1
	Fn2400(m, o, d, r, q, j)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = o
		t = d
		u = q
		v = r
		w = 2
		goto b
	}
	goto A
B:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S)+16)))
	C = T
	D = base.B2i32(T&25090 != 2)
	c = S
	goto C
D:
	if D != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aL = base.B2i32(U != 1)
	if U != 1 {
		goto a
	}
	E = base.B2i32(C&4096 == 0)
	V = aL
	goto E
F:
	if E != 0 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = W
	G = base.B2i32(W != 1418)
	goto G
H:
	if G != 0 {
		aa = F
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = aO
	goto I
J:
	if h == 0 {
		X = h
		ad = 0
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[33]))
	H = aQ
	goto K
L:
	m.StepsLeft = b - 1
	aS = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		s = h
		t = H
		u = c
		v = r
		w = 3
		goto b
	}
	I = aS
	goto M
N:
	ac = y
	goto O
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint64(base.I64_extend_i32_s(Y+1)) <= uint64(ad)) {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
		Z = aY
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+Y))) = uint8(aX)
	goto c
T:
	if aa == 1419 {
		goto c
	}
	goto a
V:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 <= ab {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+ab))) = uint8(a3)
	goto c
W:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a6 = a5 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a6)
	goto a
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, e, b, s, t, u, v, w, x int32
	var y, z, c, A, B, C, D, h, W, X, Y, Z, E, aa, i, ab int32
	var ac int32
	var F, G, H, I, J, K, L, N, ad, f, g, O, P, Q, R, S int64
	var T, U, V, ae, d, af int64
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	F = base.I64_extend_i32_u(j) & 255
	if 0 <= j {
		b = l1
		g = F
	} else {
		k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		G = base.I64_extend_i32_u(k&127) | F<<7&16256
		if 0 <= k {
			f = G
			e = l1 + 1
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			H = base.I64_extend_i32_u(l&127) | G<<7
			if 0 <= l {
				f = H
				e = l1 + 2
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				I = base.I64_extend_i32_u(n&127) | H<<7
				if 0 <= n {
					f = I
					e = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					J = base.I64_extend_i32_u(o&127) | I<<7
					if 0 <= o {
						f = J
						e = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						K = base.I64_extend_i32_u(p&127) | J<<7
						if 0 <= p {
							f = K
							e = l1 + 5
						} else {
							q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							L = base.I64_extend_i32_u(q&127) | K<<7
							if 0 <= q {
								f = L
								e = l1 + 6
							} else {
								r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								N = base.I64_extend_i32_u(r&127) | L<<7
								if 0 <= r {
									f = N
									e = l1 + 7
								} else {
									ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									f = ad&127 | N<<7
									e = l1 + 8
								}
							}
						}
					}
				}
			}
		}
		b = e
		g = f & 4294967295
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = base.I64_extend_i32_u(s) & 255
	if 0 <= s {
		d = O
		c = b + 1
	} else {
		t = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		P = base.I64_extend_i32_u(t)&255 ^ O<<7
		if t < 0 {
			u = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
			Q = base.I64_extend_i32_u(u)&255 ^ P<<7
			if u < 0 {
				v = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
				R = base.I64_extend_i32_u(v)&255 ^ Q<<7 ^ 270548992
				if 0 <= v {
					d = R
					c = b + 4
				} else {
					w = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
					S = base.I64_extend_i32_u(w)&255 ^ R<<7 ^ 16384
					if 0 <= w {
						d = S
						c = b + 5
					} else {
						x = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
						T = base.I64_extend_i32_u(x)&255 ^ S<<7 ^ 16384
						if 0 <= x {
							d = T
							c = b + 6
						} else {
							y = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
							U = base.I64_extend_i32_u(y)&255 ^ T<<7 ^ 16384
							if 0 <= y {
								d = U
								c = b + 7
							} else {
								z = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
								V = base.I64_extend_i32_u(z)&255 ^ U<<7 ^ 16384
								if 0 <= z {
									d = V
									c = b + 8
								} else {
									ae = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
									d = ae | V<<8 ^ 32768
									c = b + 9
								}
							}
						}
					}
				}
			} else {
				d = Q ^ 2113536
				c = b + 3
			}
		} else {
			d = P & 16383
			c = b + 2
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	A = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = c + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	af = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint64(g) <= uint64(af) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(g)
		C = B - l1 + A
		if C&65532 != 0 {
			D = C
		} else {
			D = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(D)
		return
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Z = base.I32_rem_u_s(W-h, Y-4)
	E = h + Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aa < E {
		i = h
	} else {
		i = E
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = ab + i - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(ac)
	return
}
func Fn2659(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, e int32
	var aa, ab, ac, C, ad, h, i, aP, aQ, aR, aS, aT, aU, aV, r, aW int32
	var aX, D, ae, af, ag, j, s, c, k, aY, aZ, t, l, a0, ah, a1 int32
	var a2, n, a3, E, a4, ai, aj, ak, o, F, al, am, an, ao, ap, aq int32
	var ar, as, at, a5, a6, u, v, G, w, x, a7, a8, au, a9, H, ba int32
	var I, J, K, L, N, bb, bc, bd, av, be, bf, y, O, P, Q, bg int32
	var bh, bi, z, aw, bj, ax, p, bk, bl, ay, az, A, bm, R, S, T int32
	var U, V, W, bn, bo, bp, bq, br, bs, f, bt, bu, bv int32
	var bw, q, B, X, aA, Y, aB, bx, by, Z int64
	g = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	e = l0
	aa = g
	ab = g
	ac = g
	C = g
	q = 0
	ad = g
	h = g
	i = g
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	r = g
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	j = aa
	s = ab
	c = ac
	k = ad
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	t = s
	l = C
k:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(r == ah) != 0 {
		goto l
	}
	n = j
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	u = n
	v = t
	G = l
	B = q
	w = h
	x = i
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	H = u
q:
	ba = m.G1
	if ba == 0 {
		p = H
		goto r
	}
	I = H
	J = v
	K = G
	X = B
	L = w
	N = x
c:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	y = I
	O = J
	P = K
	Y = X
	Q = L
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
	z = y
v:
	if z != 522 {
		goto w
	}
	aw = 0
x:
	bj = m.G1
	if bj != 0 {
		goto y
	}
	ax = aw
z:
	p = ax
r:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	az = p
B:
	A = az
a:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aH
	aa = aO
	ab = aI
	ac = aJ
	C = aK
	q = bw
	ad = aL
	h = aM
	i = aN
	goto e
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = W
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = b
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	r = aV
	goto g
h:
	aX = m.G0
	D = aX - 16
	m.G0 = D
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+232))
	j = ag
	s = base.B2i32(ag == af)
	c = ae
	k = D
	goto i
j:
	if s != 0 {
		I = j
		J = s
		K = C
		X = q
		L = h
		N = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = k + 12
	l = aZ
	goto k
l:
	m.StepsLeft = b - 1
	a1 = Fn2660(m, j, l, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		R = j
		S = t
		T = l
		Z = q
		U = h
		V = i
		W = 0
		goto b
	}
	n = a1
	goto m
n:
	if n != 0 {
		A = n
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = base.B2i32(E == 0)
	if E == 0 {
		I = n
		J = a4
		K = l
		X = q
		L = h
		N = i
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+66)))
	o = (ak | ak<<16) & 130560
	F = *(*int32)(unsafe.Add(a, uint32(c)+168))
	al = base.B2i32(F <= o)
	if al == 0 {
		goto D
	}
	ar = F
	as = al
E:
	at = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	u = a6
	v = ar
	G = as
	B = base.I64_extend_i32_u(E-1)*base.I64_extend_i32_u(o|24) + 56
	w = ai
	x = at
	goto o
D:
	am = F - o
	an = 0
	ao = base.B2i32(am == an)
	if ao == an {
		goto F
	}
	aq = ao
G:
	ar = o
	as = aq
	goto E
F:
	ap = o + ai
	base.MemoryFill(m, ap, int32(0), am)
	aq = ap
	goto G
p:
	m.StepsLeft = b - 1
	a8 = m.T0[u].(func(*base.Module, int32, int32, int32, int64) int32)(m, x, w, v, B)
	a = m.M
	b = m.StepsLeft
	au = 1
	a9 = m.G1
	if a9 == au {
		R = u
		S = v
		T = G
		Z = B
		U = w
		V = x
		W = au
		goto b
	}
	H = a8
	goto q
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(c)+168))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+64))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	y = av
	O = bf
	P = base.I32_wrap_i64(aA)
	Y = aA * base.I64_extend_i32_u(bd-1)
	Q = bc
	goto t
u:
	m.StepsLeft = b - 1
	bh = m.T0[O].(func(*base.Module, int32, int32, int32, int64) int32)(m, y, Q, P, Y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		R = y
		S = O
		T = P
		Z = Y
		U = Q
		V = N
		W = 2
		goto b
	}
	z = bh
	goto v
w:
	aw = z
	goto x
y:
	ax = z
	goto z
A:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bl != 1 {
		A = p
		goto a
	}
	if p == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bx = *(*int64)(unsafe.Add(a, uint32(ay)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+120)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(ay)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+112)) = by
		az = 0
		goto B
	}
	aB = -1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aB
	A = p
	goto a
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return A
}
func Fn2694(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, az, b int32
	var K, H, o, L, N, O, p, aA, aB, aC, aD, aE, aF, aG, k, aH int32
	var aI, P, aJ, aK, aL, l, d, q, r, aM, aN, Q, aO, aP, n, aQ int32
	var R, aR, S, s, t, aS, T, h, i, U, V, aT, aU, W, aV, aW int32
	var aX, aY, j, u, aZ, X, a0, a1, a2, v, a3, Y, Z, w, x, a4 int32
	var a5, aa, I, a6, y, ab, ac, ad, ae, af, ag, ah, a7, a8, z, a9 int32
	var ba, bb, ai, aj, J, A, bc, bd, ak, be, bf, al, am, bg, B, C int32
	var D, E, F, G, bh, bi, bj, bk, bl, bm, g, bn, bo, bp int32
	e = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	b = l0
	K = e
	H = e
	o = e
	L = e
	N = e
	O = e
	p = e
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	k = e
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	l = K
	d = L
	q = N
	r = O
g:
	aM = m.G1
	if aM|l == 0 {
		goto h
	}
	aN = m.G1
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(k == Q) != 0 {
		goto i
	}
	n = l
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
l:
	R = n
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	s = R
	t = H
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	T = s
	h = p
q:
	i = T
	U = t
	V = o
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = m.G1
	if aT == 0 {
		goto s
	}
	j = U
	u = V
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	v = u
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	w = j
	x = v
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aa = w
	I = x
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	ac = i
	ad = aa
E:
	ae = ac
	af = ad
	ag = I
	ah = h
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	z = ae
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	J = b
	A = z
J:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	ak = A
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	al = ak
O:
	am = al
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+28))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = as
	K = az
	H = at
	o = au
	L = av
	N = aw
	O = ax
	p = ay
	goto c
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = G
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = c
	return 0
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	k = aG
	goto e
f:
	aI = m.G0
	P = aI - 16
	m.G0 = P
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = base.B2i32(aL == 0)
	d = P
	q = aJ
	r = aK
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	R = l
	goto m
i:
	m.StepsLeft = c - 1
	aO = Fn2697(m, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		B = b
		C = l
		D = H
		E = o
		F = p
		G = 0
		goto a
	}
	n = aO
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n != 0 {
		am = n
		goto P
	}
	goto l
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	s = S
	t = base.B2i32(S == 0)
	goto o
p:
	if t != 0 {
		ae = s
		af = t
		ag = o
		ah = p
		goto F
	}
	T = 0
	h = s << 1
	goto q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = aU + i
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	j = aW + aX&(aV<<8|aY)
	u = d + 12
	goto t
u:
	m.StepsLeft = c - 1
	Fn2698(m, b, b, j, u)
	a = m.M
	c = m.StepsLeft
	X = 1
	a0 = m.G1
	if a0 == X {
		B = b
		C = i
		D = j
		E = u
		F = h
		G = X
		goto a
	}
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	v = a2
	goto x
y:
	if v != 0 {
		aa = j
		I = v
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = 16711935
	w = base.I32_rotr(Y&Z, int32(8)) | base.I32_rotr(Y, int32(24))&Z
	x = d + 12
	goto z
A:
	m.StepsLeft = c - 1
	Fn2695(m, r, w, 5, q, x)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = b
		C = i
		D = w
		E = x
		F = h
		G = 2
		goto a
	}
	goto B
D:
	y = i + 2
	ab = base.B2i32(h != y)
	if h != y {
		i = y
		U = ab
		V = I
		goto r
	}
	ac = y
	ad = ab
	goto E
G:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = a8
	goto H
I:
	if z != 0 {
		ak = z
		goto M
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+bb)+8))
	aj = 16711935
	J = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	A = d + 12
	goto J
K:
	m.StepsLeft = c - 1
	Fn2695(m, r, J, 5, q, A)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = J
		C = A
		D = af
		E = ag
		F = ah
		G = 3
		goto a
	}
	goto L
N:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = bf
	goto O
Q:
	m.G0 = d + 16
	m.StepsLeft = c
	return am
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ae, af, ag, ah, ai, f, aj, ak, al, am, an, b, n, x, N int32
	var y, ao, ap, aq, ar, as, at, au, o, av, O, p, z, aw, q, ax int32
	var ay, az, aA, A, aB, B, aC, r, i, C, aD, P, Q, aE, aF, R int32
	var S, j, aG, T, s, U, g, aH, V, W, D, k, aI, aJ, X, aK int32
	var d, aL, aM, Y, t, aN, aO, aP, aQ, Z, aR, aa, E, u, aS, aT int32
	var aU, ab, ac, l, aV, ad, e, aW, F, G, H, I, J, aX, aY, aZ int32
	var a0, a1, a2, h, a3, a4, a5 int32
	var a6, K, v, L int64
	w = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	b = l0
	n = l1
	x = l2
	N = w
	y = w
	K = 0
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	o = w
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	p = x
	z = N
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	r = n
	i = p
	C = z
j:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(o == P) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	s = r
	U = i
	g = C
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	D = U
	k = y
	v = K
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	d = D
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	E = s
	u = d
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
x:
	e = u
a:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aj
	n = an
	x = ak
	N = al
	y = am
	K = a6
	goto d
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = J
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = L
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = c
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto f
g:
	O = n + x
	p = base.B2i32(O < 65536)
	z = O
	goto h
i:
	if p != 0 {
		s = n
		U = p
		g = z
		goto n
	}
	q = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if ax != 0 {
		e = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ay != 0 {
		e = q
		goto a
	}
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aA {
		goto z
	}
A:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(A)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aB + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aC = base.B2i32(B == A)
	if B == A {
		e = q
		goto a
	}
	r = B
	i = q
	C = aC
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto A
k:
	Q = 0
	m.StepsLeft = c - 1
	Fn2311(m, r, 25167726, Q)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		F = r
		G = i
		H = C
		I = y
		L = K
		J = Q
		goto b
	}
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 7
	S = *(*int32)(unsafe.Add(a, uint32(R)+164))
	if S == 0 {
		e = i
		goto a
	}
	j = S
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	aG = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aG + 1
	T = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if T != 0 {
		j = T
		goto B
	}
	e = i
	goto a
o:
	V = g * 5
	W = V + 20
	D = W
	k = V
	v = base.I64_extend_i32_u(W)
	goto p
q:
	m.StepsLeft = c - 1
	aJ = Fn2267(m, b, v)
	a = m.M
	c = m.StepsLeft
	X = 1
	aK = m.G1
	if aK == X {
		F = s
		G = D
		H = g
		I = k
		L = v
		J = X
		goto b
	}
	d = aJ
	goto r
s:
	if d != 0 {
		goto C
	}
	t = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if aN != 0 {
		e = t
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aO != 0 {
		e = t
		goto a
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aQ {
		goto D
	}
E:
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(Z)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aa == Z {
		e = t
		goto a
	}
	E = aa
	u = t
	goto t
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aM)
	Y = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y + g<<2
	if k == 0 {
		e = d
		goto a
	}
	base.MemoryFill(m, Y, int32(0), k)
	m.StepsLeft = c
	return d
D:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto E
u:
	m.StepsLeft = c - 1
	Fn2311(m, E, 25167726, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = E
		G = u
		H = g
		I = k
		L = v
		J = 2
		goto b
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		e = u
		goto a
	}
	l = ac
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	aV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = aV + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ad != 0 {
		l = ad
		goto F
	}
	goto x
y:
	m.StepsLeft = c
	return e
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = y + 27706592
	h = 25302343
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d = h
	e = ad
a:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[36]))))
	if e == af {
		o = j
		goto d
	}
	goto t
u:
	d = 25302337
	e = c
	goto a
v:
	g = s + 27706592
	h = 25302337
	goto b
w:
	d = 25302338
	e = c
	goto a
x:
	g = t + 27706592
	h = 25302338
	goto b
y:
	d = 25302339
	e = c
	goto a
z:
	g = u + 27706592
	h = 25302339
	goto b
A:
	d = 25302340
	e = c
	goto a
B:
	g = v + 27706592
	h = 25302340
	goto b
C:
	d = 25302341
	e = c
	goto a
D:
	g = w + 27706592
	h = 25302341
	goto b
E:
	d = 25302342
	e = c
	goto a
F:
	g = x + 27706592
	h = 25302342
	goto b
G:
	d = 25302343
	e = c
	goto a
m:
	m.StepsLeft = i - 1
	Fn2311(m, q, 25289884, l)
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
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, o int32
	var h, p, q, u, C, D, E, an, ao, ap, aq, ar, as, at, v, au int32
	var F, f, i, av, j, G, aw, ax, H, ay, I, az, J, aA, K, r int32
	var w, aB, x, s, g, y, aC, L, aD, aE, k, aF, N, t, O, aG int32
	var c, z, aH, aI, aJ, aK, P, aL, Q, A, aM, R, aN, aO, S, T int32
	var l, aP, U, V, W, X, Y, aQ, aR, aS, aT, aU, aV, e, aW, aX int32
	var aY int32
	var aZ, Z, B int64
	n = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	o = l0
	h = l1
	p = l2
	q = l3
	u = l4
	C = n
	D = n
	E = n
	Z = 0
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	v = n
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	x = o
	s = C
	g = D
	y = E
	B = Z
j:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(v == L) != 0 {
		goto k
	}
	k = x
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	c = k
	z = h
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	A = s
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 40
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = af
	h = am
	p = ag
	q = ah
	u = ai
	C = aj
	D = ak
	E = al
	Z = aZ
	goto f
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = B
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	v = at
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if F != 0 {
		goto t
	}
	f = o
u:
	i = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < i {
		goto v
	}
	J = i<<4 + 16
	if i != 0 {
		goto w
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = K
	r = J
	w = K
c:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	x = r
	s = w
	g = f
	y = aB
	B = base.I64_extend_i32_s(r)
	goto j
t:
	f = F
	goto u
v:
	av = *(*int32)(unsafe.Add(a, uint32(f)+200))
	j = av
	G = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw != h {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ax != p {
		goto d
	}
	H = j + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(base.B2i32(q|ay != 0))
	m.StepsLeft = b
	return
y:
	az = *(*int32)(unsafe.Add(a, uint32(f)+200))
	r = i<<4 + 16
	w = az
	goto c
d:
	I = G - 1
	if I != 0 {
		j = j + 16
		G = I
		goto x
	}
	goto y
w:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+200))
	r = J
	w = aA
	goto c
k:
	m.StepsLeft = b - 1
	aD = Fn2721(m, y, s, B)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		V = x
		W = h
		X = s
		Y = 0
		goto b
	}
	k = aD
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = k
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+108)) = 0
		O = *(*int32)(unsafe.Add(a, uint32(g)))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+83)))
		c = O
		z = aG
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = N + 1
	t = N<<4 + k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	m.StepsLeft = b
	return
o:
	if z != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if aI != 0 {
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < aK {
		goto z
	}
A:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(P)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aL + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if Q == P {
		goto a
	}
	A = Q
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto A
q:
	m.StepsLeft = b - 1
	Fn2311(m, A, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	aN = m.G1
	if aN == R {
		V = c
		W = z
		X = A
		Y = R
		goto b
	}
	goto r
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if T == 0 {
		goto a
	}
	l = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	aP = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = aP + 1
	U = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if U != 0 {
		l = U
		goto B
	}
	goto a
	goto a
}
func Fn3560(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bu, bv, bw, bx, by, d, bz, bA, bB, f, ay, az, bC, bD, bE int32
	var bF, bG, bH, bI, o, bJ, aA, bK, x, y, bL, aB, bM, aC, ac, bN int32
	var bO, bP, bQ, bR, z, bS, bT, bU, bV, A, g, aD, aE, bW, bX, bY int32
	var bZ, b0, b1, b2, ad, b3, b4, B, c, b5, b6, C, b7, aF, b8, aG int32
	var b9, ca, cb, cc, cd, aH, ae, ce, cf, p, cg, aI, ch, ci, aJ, cj int32
	var aK, ck, cl, aL, cm, aM, aN, af, cn, co, cp, cq, aO, aP, aQ, cr int32
	var cs, ct, cu, cv, cw, D, cx, cy, cz, E, cA, ag, cB, ah, cC, cD int32
	var aR, h, cE, ai, cF, q, cG, aS, cH, F, i, cI, aT, cJ, aU, cK int32
	var cL, cM, cN, cO, aV, cP, j, cQ, cR, cS, cT, cU, cV, cW, aW, cX int32
	var cY, cZ, aX, aY, aj, c0, aZ, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var a0, da, db, dc, a1, dd, de, df, dg, G, ak, dh, H, di, a2, dj int32
	var I, k, dk, a3, dl, a4, dm, dn, do, dp, dq, a5, dr, l, ds, dt int32
	var du, dv, dw, dx, dy, a6, dz, dA, dB, a7, a8, al, dC, a9, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, ba, dM, dN, dO, dP, dQ, dR, dS, J int32
	var bb, dT, dU, bc, dV, r, bd, be, dW, bf, dX, dY, dZ, d0, d1, bg int32
	var d2, n, d3, d4, d5, d6, d7, d8, d9, bh, ea, eb, ec, bi, bj, am int32
	var ed, bk, ee, ef, eg, eh, ei, ej, ek, el, em, bl, en, eo, ep, eq int32
	var er, es, et, K, L, N, O, eu, ev, ew, ex, ey, ez, e, eA, eB int32
	var eC int32
	var s, eD, eE, eF, eG, eH, an, ao, ap, P, Q, aq, bm, bn, ar, t int64
	var R, eI, u, eJ, as, at, bo, bp, bq, br, bs, bt, au, S, T, v int64
	var U, eK, w, eL, av, aw, eM, V, eN, ax, W, X, Y, Z, aa int64
	ab = 0
	s = 0
	bu = m.G1
	if bu == 2 {
		goto i
	}
	f = l0
	ay = ab
	an = s
	az = ab
	ao = s
	ap = s
	P = s
	Q = s
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	o = ab
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	x = ay
	y = az
n:
	bL = m.G1
	if y != 0 {
		goto o
	}
	aB = 1
p:
	if aB != 0 {
		goto q
	}
	ah = x
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	aR = ah
t:
	h = aR
u:
	cE = m.G1
	if cE != 0 {
		goto v
	}
	ai = base.B2i32(h == 0)
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	ar = an
	q = ai
	t = ao
	R = ap
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	F = f
	i = h
	u = ar
A:
	cI = m.G1
	if F != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	G = F
	ak = i
	at = u
G:
	dh = m.G1
	if dh == 0 {
		goto H
	}
	H = ak
	au = at
	S = t
	T = R
	v = P
	U = Q
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	I = G
	k = H
	w = au
K:
	dk = m.G1
	if I != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	J = I
	bb = k
	aw = w
Q:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto R
	}
	eM = base.I64_div_s(v-T, U)
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+17)))
	r = bc
	V = eM + aw + 1
	bd = base.B2i32(dV&144 == 0)
S:
	if bd != 0 {
		goto T
	}
	be = 1
U:
	if be != 0 {
		goto V
	}
W:
	es = m.G1
	if es == 0 {
		goto X
	}
c:
	m.StepsLeft = b
	return
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 52
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = *(*int64)(unsafe.Add(a, uint32(d)+20))
	eF = *(*int64)(unsafe.Add(a, uint32(d)+28))
	eG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	eH = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bz
	ay = bB
	an = eD
	az = bA
	ao = eE
	ap = eF
	P = eG
	Q = eH
	goto j
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = O
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = aa
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 52
	m.StepsLeft = b
	return
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	o = bI
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(aA)+16)))
	x = aA
	y = base.B2i32(bK < 0)
	goto n
o:
	aB = bL
	goto p
q:
	bM = m.G1
	aC = 0
	if base.B2i32(bM == aC)|base.B2i32(o == aC) != 0 {
		goto Y
	}
	ag = x
Z:
	cB = m.G1
	if cB == 0 {
		h = ag
		goto u
	}
	ah = ag
	goto r
Y:
	ac = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	A = f
	g = 24
	aD = ac
	aE = ac
ab:
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ad = ac
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	B = aD
	c = aE
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	C = A
ah:
	b7 = m.G1
	if C != 0 {
		goto ai
	}
	aF = 1
aj:
	if aF != 0 {
		goto ak
	}
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
d:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	ae = C
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	p = B
aq:
	cg = m.G1
	if p != 0 {
		goto ar
	}
	aI = 1
as:
	if aI != 0 {
		goto at
	}
	aL = p
au:
	cm = m.G1
	if cm == 0 {
		goto av
	}
	aN = aL
aw:
	af = aN
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = m.G1
	if cA == 1 {
		K = f
		L = x
		W = an
		N = y
		X = ao
		Y = ap
		Z = P
		aa = Q
		O = 0
		goto a
	}
	ag = E
	goto Z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bS
	g = bT
	aD = bV
	aE = bU
	goto ab
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aQ
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aP
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	E = 0
	goto b
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ad = b2
	goto ad
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(0 < g)
	c = b4
	goto af
ag:
	if B != 0 {
		ae = A
		goto ao
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	C = base.B2i32(b6&144 == 0)
	goto ah
ai:
	aF = b7
	goto aj
ak:
	b8 = m.G1
	aG = 0
	if base.B2i32(b8 == aG)|base.B2i32(ad == aG) != 0 {
		goto az
	}
aA:
	ca = m.G1
	if ca == 0 {
		goto d
	}
	goto al
az:
	m.StepsLeft = b - 1
	Fn2316(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aO = C
		aP = B
		aQ = 0
		goto e
	}
	goto aA
am:
	cc = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cc)
	goto d
an:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	E = aH
	goto b
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = base.B2i32(g <= cf)
	goto aq
ar:
	aI = cg
	goto as
at:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ad == 1) != 0 {
		goto aB
	}
	aK = p
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	aL = aK
	goto au
aB:
	m.StepsLeft = b - 1
	ci = Fn2312(m, c, g, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cj = m.G1
	if cj == aJ {
		aO = ae
		aP = p
		aQ = aJ
		goto e
	}
	aK = ci
	goto aC
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = cl
	goto ax
av:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = aM
	goto aw
ay:
	co = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if af == 0 {
		goto aE
	}
	if g != 0 {
		goto aF
	}
aG:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = cq
	goto b
aE:
	E = 0
	goto b
aF:
	base.MemoryFill(m, af, int32(0), g)
	goto aG
s:
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aR = cD
	goto t
v:
	ai = y
	goto w
x:
	if ai != 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if aq <= 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(h)))
	bn = base.I64_div_s(bm, aq)
	ar = aq
	q = base.I32_wrap_i64(bn)
	t = bn
	R = bm
	goto y
z:
	if q != 0 {
		G = f
		ak = h
		at = ar
		goto G
	}
	eI = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	F = base.B2i32(cH&144 == 0)
	i = aS
	u = eI + 1
	goto A
B:
	aT = cI
	goto C
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	goto E
aH:
	aU = 0
	cK = m.G1
	if cK == 2 {
		goto aK
	}
	j = i
	as = u
aL:
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	aW = aU
aN:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aO
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	aX = base.B2i32(cZ&144 == 0)
aP:
	if aX != 0 {
		goto aQ
	}
	aY = 1
aR:
	aj = 0
	c0 = m.G1
	if base.B2i32(c0 == aj)|base.B2i32(aW == aj) != 0 {
		goto aS
	}
	aZ = aj
aT:
	if aZ != 0 {
		goto aU
	}
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
f:
	a1 = 1
	dd = m.G1
	if dd == a1 {
		K = F
		L = i
		W = u
		N = q
		X = t
		Y = R
		Z = P
		aa = Q
		O = a1
		goto a
	}
	goto aI
aK:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	eJ = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	j = cP
	as = eJ
	goto aL
aX:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = j
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = as
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto f
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aW = cW
	goto aN
aO:
	aX = aU
	goto aP
aQ:
	aY = cX
	goto aR
aS:
	aZ = aY
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2316(m, j)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aX
	}
	goto aV
aW:
	c3 = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(j))) = as
	goto f
aJ:
	m.StepsLeft = b
	return
F:
	dg = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	m.StepsLeft = b
	return
H:
	bo = base.I64_extend32_s(t)
	bp = R - bo*at
	bq = 32
	br = (t<<(uint(bq)%64) + 4294967296) >> (uint(bq) % 64)
	bs = bp * br
	bt = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	H = base.B2i32(bs <= bt)
	au = bp
	S = br
	T = bs
	v = bt
	U = bo
	goto I
J:
	if H != 0 {
		J = G
		bb = H
		aw = au
		goto Q
	}
	eK = base.I64_div_s(v, S)
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	I = base.B2i32(dj&144 == 0)
	k = a2
	w = eK + 1
	goto K
L:
	a3 = dk
	goto M
N:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(o == 2) != 0 {
		goto aY
	}
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	goto O
aY:
	a4 = 0
	dm = m.G1
	if dm == 2 {
		goto a1
	}
	l = k
	av = w
a2:
	ds = m.G1
	if ds == 2 {
		goto a3
	}
	a6 = a4
a4:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto a5
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	a7 = base.B2i32(dB&144 == 0)
a6:
	if a7 != 0 {
		goto a7
	}
	a8 = 1
a8:
	al = 0
	dC = m.G1
	if base.B2i32(dC == al)|base.B2i32(a6 == al) != 0 {
		goto a9
	}
	a9 = al
ba:
	if a9 != 0 {
		goto bb
	}
bc:
	dE = m.G1
	if dE == 0 {
		goto bd
	}
g:
	dP = m.G1
	if dP == 1 {
		K = I
		L = k
		W = w
		N = q
		X = S
		Y = T
		Z = v
		aa = U
		O = 2
		goto a
	}
	goto aZ
a1:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a5)))
	eL = *(*int64)(unsafe.Add(a, uint32(a5)+4))
	l = dr
	av = eL
	goto a2
be:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = l
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = av
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto g
a3:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a6 = dy
	goto a4
a5:
	a7 = a4
	goto a6
a7:
	a8 = dz
	goto a8
a9:
	a9 = a8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2316(m, l)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto be
	}
	goto bc
bd:
	dF = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	goto g
a0:
	m.StepsLeft = b
	return
P:
	dS = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dS)
	*(*int64)(unsafe.Add(a, uint32(k))) = w
	m.StepsLeft = b
	return
R:
	r = bb
	V = aw
	bd = J
	goto S
T:
	be = dT
	goto U
V:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(o == 3) != 0 {
		goto bf
	}
bg:
	er = m.G1
	if er == 0 {
		goto bh
	}
	goto W
bf:
	bf = 0
	dX = m.G1
	if dX == 2 {
		goto bi
	}
	n = r
	ax = V
bj:
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	bh = bf
bl:
	ea = m.G1
	eb = m.G1
	if eb != 0 {
		goto bm
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	bi = base.B2i32(ec&144 == 0)
bn:
	if bi != 0 {
		goto bo
	}
	bj = 1
bp:
	am = 0
	ed = m.G1
	if base.B2i32(ed == am)|base.B2i32(bh == am) != 0 {
		goto bq
	}
	bk = am
br:
	if bk != 0 {
		goto bs
	}
bt:
	ef = m.G1
	if ef == 0 {
		goto bu
	}
h:
	eq = m.G1
	if eq == 1 {
		K = J
		L = r
		W = V
		N = q
		X = S
		Y = T
		Z = v
		aa = U
		O = 3
		goto a
	}
	goto bg
bi:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	eN = *(*int64)(unsafe.Add(a, uint32(bg)+4))
	n = d2
	ax = eN
	goto bj
bv:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = n
	*(*int64)(unsafe.Add(a, uint32(bl)+4)) = ax
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto h
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bh = d9
	goto bl
bm:
	bi = bf
	goto bn
bo:
	bj = ea
	goto bp
bq:
	bk = bj
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2316(m, n)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bv
	}
	goto bt
bu:
	eg = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(eg)
	*(*int64)(unsafe.Add(a, uint32(n))) = ax
	goto h
bh:
	m.StepsLeft = b
	return
X:
	et = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(r))) = V
	goto c
}
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, e, V, u int32
	var aw, ax, ad, bj, bk, bl, bm, bn, bo, bp, l, bq, br, O, W, bs int32
	var ay, az, bt, bu, c, bv, ae, bw, P, n, bx, X, aA, aB, af, o int32
	var v, by, aC, bz, bA, ag, ah, bB, ai, bC, bD, aD, aj, f, bE, aE int32
	var bF, aF, Y, Q, Z, bG, aG, bH, bI, g, bJ, aH, ak, bK, bL, bM int32
	var aI, aJ, aK, p, R, d, i, bN, bO, bP, S, bQ, q, r, aL, aM int32
	var al, aN, bR, aa, am, aO, bS, bT, bU, ab, an, ao, aP, aQ, w, ac int32
	var aR, ap, aS, bV, aq, ar, bW, aT, bX, bY, as, aU, aV, aW, j, aX int32
	var bZ, T, s, b0, aY, b1, aZ, b2, b3, b4, b5, b6, a0, b7, x, b8 int32
	var b9, ca, cb, cc, cd, ce, a1, cf, cg, ch, a2, a3, at, ci, a4, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, a5, cs, ct, cu, cv, cw, cx, cy int32
	var y, z, A, B, C, cz, cA, D, E, F, G, H, I, J, cB, cC int32
	var cD, cE, cF, cG, t, cH, cI, cJ int32
	var cK, h, a6, a7, au, K, cL, av, L, N int64
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	e = l0
	V = l1
	u = l2
	aw = U
	ax = U
	ad = U
	h = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	l = U
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	O = aw
	W = ax
m:
	bs = m.G1
	ay = 0
	if base.B2i32(bs == ay)|base.B2i32(l == ay) != 0 {
		goto n
	}
	c = W
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	ae = base.B2i32(c == 0)
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	P = V
	n = ae
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	af = P
	o = u
	v = O
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	ah = af
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aD = o
y:
	aj = ah
	f = aD
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	Y = aj
	Q = v
	Z = n
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	g = Y
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	ak = Z
F:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	aJ = Q
	aK = ak
J:
	p = g
	R = f
	d = aJ
	i = aK
d:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	T = e
	s = R
	K = h
L:
	b0 = m.G1
	if T != 0 {
		goto M
	}
	aY = 1
N:
	if aY != 0 {
		goto O
	}
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
R:
	y = T
	z = p
	A = s
	B = d
	C = i
	L = K
c:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
e:
	m.StepsLeft = b
	return
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cK = *(*int64)(unsafe.Add(a, uint32(k)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = bd
	V = bi
	u = be
	aw = bf
	ax = bg
	ad = bh
	h = cK
	goto i
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = N
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 32
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto k
l:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	O = 0
	W = br
	goto m
n:
	az = 0
	m.StepsLeft = b - 1
	bt = Fn3590(m, e, W, az)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		D = e
		E = V
		F = u
		G = O
		H = W
		I = ad
		N = h
		J = az
		goto b
	}
	c = bt
	goto o
p:
	ae = ad
	goto q
r:
	if ae != 0 {
		goto e
	}
	P = base.B2i32(V != 2)
	n = 1
	goto s
t:
	if P != 0 {
		p = P
		R = u
		d = O
		i = n
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if X == 0 {
		y = e
		z = P
		A = X
		B = O
		C = n
		L = h
		goto c
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	aB = 514
	af = base.B2i32(aA&aB != aB)
	o = X
	v = aA
	goto u
v:
	if af != 0 {
		goto T
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	bz = base.B2i32(aC != 1)
	if aC == 1 {
		bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aj = bz
		f = bA
		goto z
	}
T:
	ag = v & 1
	if ag != 0 {
		y = e
		z = ag
		A = o
		B = v
		C = n
		L = h
		goto c
	}
	ah = ag
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bC = Fn2260(m, o, ai)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ai {
		D = e
		E = ah
		F = o
		G = v
		H = c
		I = n
		N = h
		J = ai
		goto b
	}
	aD = bC
	goto y
A:
	if f == 0 {
		y = e
		z = aj
		A = f
		B = v
		C = n
		L = h
		goto c
	}
	aE = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bF != 36 {
		goto U
	}
	aF = f + aE
V:
	Y = aF
	Q = 0
	Z = aE
	goto B
U:
	aF = 25328183
	goto V
C:
	aG = 0
	m.StepsLeft = b - 1
	bH = Fn2903(m, c, aG, Y, aG)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		D = e
		E = Y
		F = f
		G = Q
		H = c
		I = Z
		N = h
		J = 2
		goto b
	}
	g = bH
	goto D
E:
	if uint32(g) < 4294967291 {
		goto W
	}
	aH = 0
	if g == -2 {
		p = g
		R = f
		d = Q
		i = aH
		goto d
	}
	ak = aH
	goto F
W:
	p = g
	R = f
	d = g
	i = Z
	goto d
G:
	m.StepsLeft = b - 1
	Fn2915(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = e
		E = g
		F = f
		G = Q
		H = c
		I = ak
		N = h
		J = 3
		goto b
	}
	goto H
I:
	aI = 0
	aJ = aI
	aK = aI
	goto J
K:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+bO))))
	if bP&15 == 11 {
		goto X
	}
	au = 0
Y:
	if i == 0 {
		y = e
		z = p
		A = R
		B = d
		C = i
		L = au
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	T = base.B2i32(bZ&144 == 0)
	s = aX
	K = au
	goto L
X:
	S = 0
	bQ = m.G0
	q = bQ - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) <= uint32(d) {
		j = S
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+d))))
	al = int32(uint32(aM) >> 4)
	if 192 <= uint32(aM) {
		goto Z
	}
	aa = 1
	am = al
aa:
	aO = am & 255
	a6 = base.I64_extend_i32_u(aa) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(am)&255)
	if uint64(a6) <= uint64(base.I64_extend_i32_u(r)) {
		ab = aa
		an = aO
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(a6) <= uint64(base.I64_extend_i32_u(r-bS)) {
		ab = aa
		an = aO
		goto f
	}
	j = S
a:
	m.G0 = q + 16
	au = base.I64_extend_i32_u(j)
	goto Y
f:
	if ab == 0 {
		j = S
		goto a
	}
	ao = d + ab
	aP = ao + an
	if uint32(aP) <= uint32(ao) {
		j = S
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ao
	ac = 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w+aQ))))
	ap = int32(uint32(aR) >> 4)
	if uint32(aR) < 192 {
		goto ac
	}
	if ap != 12 {
		goto ad
	}
	aS = w + 1
	if uint32(r) <= uint32(aS) {
		j = ac
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aQ))))
	aq = bV
	ar = 2
ae:
	a7 = base.I64_extend_i32_u(ar) + (base.I64_extend_i32_u(w) + base.I64_extend_i32_u(aq)&255)
	if uint64(base.I64_extend_i32_u(r)) < uint64(a7) {
		goto af
	}
ag:
	aT = aq & 255
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aT
	as = ar
	aU = aT
ah:
	aV = ac + 1
	if as != 0 {
		goto ai
	}
aj:
	j = aV - 1
	goto a
ak:
	m.StepsLeft = b - 1
	bT = Fn2905(m, c, d, q+12, al)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ab = bT
	an = bU
	goto f
Z:
	if al != 12 {
		goto ak
	}
	aN = d + 1
	if uint32(r) <= uint32(aN) {
		j = S
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aL))))
	aa = 2
	am = bR
	goto aa
ad:
	m.StepsLeft = b - 1
	bX = Fn2905(m, c, w, q+12, ap)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = bX
	aU = bY
	goto ah
ac:
	aq = ap
	ar = 1
	goto ae
af:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(r-bW)) < uint64(a7) {
		j = ac
		goto a
	}
	goto ag
ai:
	aW = w + as + aU
	if uint32(aW) < uint32(aP) {
		w = aW
		ac = aV
		goto ab
	}
	goto aj
M:
	aY = b0
	goto N
O:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 4) != 0 {
		goto al
	}
am:
	cw = m.G1
	if cw == 0 {
		y = T
		z = p
		A = s
		B = d
		C = i
		L = K
		goto c
	}
	goto P
al:
	aZ = 0
	b2 = m.G1
	if b2 == 2 {
		goto an
	}
	x = s
	av = K
ao:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	a1 = aZ
aq:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto ar
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	a2 = base.B2i32(ch&144 == 0)
as:
	if a2 != 0 {
		goto at
	}
	a3 = 1
au:
	at = 0
	ci = m.G1
	if base.B2i32(ci == at)|base.B2i32(a1 == at) != 0 {
		goto av
	}
	a4 = at
aw:
	if a4 != 0 {
		goto ax
	}
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
g:
	cv = m.G1
	if cv == 1 {
		D = T
		E = p
		F = s
		G = d
		H = c
		I = i
		N = K
		J = 4
		goto b
	}
	goto am
an:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	cL = *(*int64)(unsafe.Add(a, uint32(a0)+4))
	x = b7
	av = cL
	goto ao
aA:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = x
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = av
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	goto g
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a1 = ce
	goto aq
ar:
	a2 = aZ
	goto as
at:
	a3 = cf
	goto au
av:
	a4 = a3
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2316(m, x)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aA
	}
	goto ay
az:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	goto g
Q:
	cy = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cy)
	*(*int64)(unsafe.Add(a, uint32(s))) = K
	goto R
S:
	m.StepsLeft = b - 1
	Fn2944(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		D = y
		E = z
		F = A
		G = B
		H = c
		I = C
		N = L
		J = 5
		goto b
	}
	goto e
	goto e
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var h, c, J, K, L, N, R, S, i, aF, aG, aH, aI, aJ, aK, aL int32
	var j, aM, aN, T, aO, g, o, aP, U, V, W, aQ, aR, p, aS, aT int32
	var aU, X, aV, q, aW, aX, Y, A, aY, aZ, B, a0, Z, aa, a1, a2 int32
	var C, a3, D, a4, ab, E, a5, O, k, ac, ad, ae, af, P, ag, ah int32
	var ai, Q, aj, ak, a6, r, al, a7, s, t, a8, am, a9, ba, bb, F int32
	var bc, bd, G, be, an, H, bf, bg, bh, d, bi, ao, ap, bj, aq, u int32
	var bk, v, w, x, y, bl, bm, bn, bo, bp, bq, f, br, bs, bt int32
	var bu, l, I, z int64
	n = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	h = l0
	c = l1
	J = l2
	K = l3
	L = l4
	N = n
	R = n
	S = n
	l = 0
	i = n
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	j = n
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	g = R
	o = S
k:
	aP = m.G1
	U = 0
	if base.B2i32(aP == U)|base.B2i32(j == U) != 0 {
		goto l
	}
	p = N
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	q = p
q:
	aW = m.G1
	if aW|q == 0 {
		goto r
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	B = q
t:
	a0 = m.G1
	if B != 0 {
		goto u
	}
	Z = 1
v:
	if Z == 0 {
		u = B
		goto b
	}
	aa = B
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	s = aa
	t = g
y:
	a8 = m.G1
	if s != 0 {
		goto z
	}
	am = 1
A:
	if am == 0 {
		G = s
		goto e
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	F = s
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	G = F
e:
	be = m.G1
	if be == 0 {
		goto E
	}
	I = l
	H = i
F:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	d = t
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	aq = G
J:
	u = aq
b:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 44
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int64)(unsafe.Add(a, uint32(e)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aw
	c = aE
	J = ax
	K = ay
	L = az
	N = aA
	R = aB
	S = aC
	l = bu
	i = aD
	goto g
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 44
	m.StepsLeft = b
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = aL
	goto i
j:
	aN = m.G0
	T = aN - 16
	m.G0 = T
	aO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	g = aO
	o = T
	goto k
l:
	V = 1
	W = 0
	m.StepsLeft = b - 1
	aQ = Fn2542(m, g, c, -1, V, W)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == V {
		v = N
		w = g
		z = l
		x = i
		y = W
		goto a
	}
	p = aQ
	goto m
n:
	if p != 0 {
		aa = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	goto o
p:
	m.StepsLeft = b - 1
	aU = Fn2272(m, 25208578, o)
	a = m.M
	b = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		v = p
		w = g
		z = l
		x = i
		y = X
		goto a
	}
	q = aU
	goto q
r:
	u = 7
	goto b
s:
	Y = 1
	A = 0
	m.StepsLeft = b - 1
	aY = Fn2541(m, g, c, -1, Y, q, 1440, A, A, A, A, 1418)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == Y {
		v = q
		w = g
		z = l
		x = i
		y = 2
		goto a
	}
	B = aY
	goto t
u:
	Z = a0
	goto v
x:
	if c&3 == 0 {
		k = c
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a2 == 0 {
		goto L
	}
	C = c + 1
	if C&3 == 0 {
		k = C
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a3 == 0 {
		r = C
		goto d
	}
	D = c + 2
	if D&3 == 0 {
		k = D
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a4 == 0 {
		r = D
		goto d
	}
	ab = 3
	E = c + ab
	if E&ab == 0 {
		k = E
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 == 0 {
		r = E
		goto d
	}
	O = c + 4
	if O&3 != 0 {
		r = O
		goto d
	}
	k = O
c:
	ac = k - 5
	ad = k - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	P = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = P
		goto M
	}
	ai = af
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a6 != 0 {
		ai = ak
		Q = Q + aj
		goto N
	}
	r = ak
d:
	al = r - c
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[37]))
	s = a7
	t = al
	goto y
L:
	al = 0
	goto O
z:
	am = a8
	goto A
B:
	m.StepsLeft = b - 1
	ba = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		v = s
		w = t
		z = l
		x = i
		y = 3
		goto a
	}
	F = ba
	goto C
D:
	bd = base.B2i32(F == 0)
	if F == 0 {
		G = bd
		goto e
	}
	u = 7
	goto b
E:
	an = t + 1
	I = base.I64_extend_i32_u(an) + 24
	H = an
	goto F
G:
	m.StepsLeft = b - 1
	bg = Fn2251(m, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = G
		w = t
		z = I
		x = H
		y = 4
		goto a
	}
	d = bg
	goto H
I:
	if d == 0 {
		goto P
	}
	ao = base.I32_wrap_i64(I)
	if ao != 0 {
		goto Q
	}
R:
	ap = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	if H != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bj = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj
	aq = 0
	goto J
P:
	u = 7
	goto b
Q:
	base.MemoryFill(m, d, int32(0), ao)
	goto R
S:
	base.MemoryCopy(m, ap, c, H)
	goto T
K:
	m.G0 = o + 16
	m.StepsLeft = b
	return u
}
func Fn3708(m *base.Module, l0 int32) int32 {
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
	Fn3687(m, B, n, x)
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
	Fn3687(m, p, q, y)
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
	Fn3743(m, k, 1, e, H)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	J = base.B2i32(a5 == 0)
	goto C
D:
	if J != 0 {
		al = J
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bc = 28480488
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bd - Q
	be = 28480524
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	aj = bf - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aj
	ak = aj
	goto I
K:
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn3754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, an, ao, ap, aq, g, ar, as, at, au, av, d, e, S, T int32
	var U, aw, ax, ay, az, aA, aB, aC, k, aD, aE, aF, V, aG, I, u int32
	var l, W, aH, aI, n, c, aJ, X, aK, Y, aL, aM, v, aN, Z, J int32
	var aO, aP, aQ, aa, aR, w, aS, ab, ac, aT, K, f, aU, aV, ad, ae int32
	var x, o, aW, aX, af, L, N, p, h, q, aY, aZ, ag, ah, y, O int32
	var a0, a1, z, a2, a3, A, a4, a5, a6, P, a7, a8, a9, ba, bb, ai int32
	var aj, ak, bc, bd, Q, be, bf, al, bg, B, C, D, E, bh, bi, bj int32
	var bk, bl, bm, i, bn, bo, bp int32
	var bq, r, s, F, G, t, R, H int64
	_, _ = a8, ba
	j = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	d = l0
	e = l1
	S = j
	T = j
	U = j
	r = 0
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	k = j
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	I = S
	u = T
	l = U
	W = j
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	n = I
	c = u
j:
	aJ = m.G1
	if n != 0 {
		goto k
	}
	X = 1
l:
	if X != 0 {
		goto m
	}
	J = n
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	s = base.I64_extend_i32_u(c)
p:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	w = J
r:
	aS = m.G1
	if w != 0 {
		goto s
	}
	ab = 1
t:
	if ab == 0 {
		f = w
		G = s
		goto u
	}
	ac = w
	F = s
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	f = ac
	G = F
u:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	p = d
	h = f
	q = c
	t = G
a:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	ag = p
z:
	ah = ag
	y = h
	O = q
	R = t
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	z = ah
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	A = z
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	P = A
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	aj = P
I:
	ak = aj
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	Q = ak
L:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
N:
	al = y
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	e = av
	S = at
	T = as
	U = au
	r = bq
	goto d
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 28
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aC
	goto f
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aG = base.I32_div_s(V+3, int32(2))
	I = 0
	u = aG
	l = V
	W = aE
	goto h
i:
	if W != 0 {
		p = d
		h = I
		q = u
		t = r
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	n = aI
	c = u << 3
	goto j
k:
	X = aJ
	goto l
m:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(k == Y) != 0 {
		goto Q
	}
	v = n
R:
	aN = m.G1
	if v != 0 {
		goto S
	}
	Z = 1
T:
	if Z == 0 {
		ac = v
		F = r
		goto v
	}
	J = v
	goto n
Q:
	m.StepsLeft = b - 1
	aL = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = d
		C = n
		D = c
		H = r
		E = 0
		goto b
	}
	v = aL
	goto R
S:
	Z = aN
	goto T
o:
	s = r
	goto p
q:
	m.StepsLeft = b - 1
	aQ = Fn2251(m, s)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		B = d
		C = J
		D = c
		H = s
		E = aa
		goto b
	}
	w = aQ
	goto r
s:
	ab = aS
	goto t
w:
	K = 0
	if c == K {
		p = d
		h = K
		q = c
		t = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	p = d
	h = K
	q = c
	t = F
	goto a
x:
	if c != 0 {
		goto U
	}
V:
	aV = base.B2i32(l <= 0)
	if l <= 0 {
		p = aV
		h = f
		q = c
		t = G
		goto a
	}
	ad = 4
	ae = 0
	x = ae
	o = ae
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < aW {
		goto X
	}
Y:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(f+ad+af<<2))) = x
	L = o
Z:
	N = x + 1
	if l != N {
		x = N
		o = L
		goto W
	}
	ah = N
	y = f
	O = L
	R = G
	goto A
U:
	base.MemoryFill(m, f, int32(0), c)
	goto V
aa:
	L = o + 1
	goto Z
X:
	aX = *(*int32)(unsafe.Add(a, uint32(e+ad+o<<2)))
	if aX == x {
		goto aa
	}
	goto Y
y:
	aZ = base.B2i32(e == 0)
	if e == 0 {
		al = h
		goto O
	}
	ag = aZ
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	z = base.B2i32(a1 == 0)
	goto C
D:
	if z != 0 {
		ak = z
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	A = a3
	goto E
F:
	m.StepsLeft = b - 1
	a5 = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		B = A
		C = y
		D = O
		H = R
		E = 2
		goto b
	}
	P = a5
	goto G
H:
	a8 = 28480488
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = a9 - P
	ba = 28480524
	bb = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = bb - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = ai
	aj = ai
	goto I
K:
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = bd
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		B = Q
		C = y
		D = O
		H = R
		E = 3
		goto b
	}
	goto N
P:
	m.StepsLeft = b
	return al
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, g, aa, h, ab int32
	var ac, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, O, aT, c, z, s int32
	var aU, ad, aV, ae, aW, aX, A, aY, af, t, aZ, P, B, a0, ag, a1 int32
	var a2, ah, k, j, a3, a4, ai, a5, a6, u, a7, Q, a8, a9, ba, bb int32
	var bc, C, bd, be, bf, d, aj, ak, bg, bh, bi, bj, bk, bl, bm, D int32
	var bn, al, v, E, bo, am, bp, an, bq, br, R, bs, S, bt, bu, ao int32
	var bv, ap, f, bw, bx, by, aq, bz, bA, bB, bC, bD, ar, as, bE, bF int32
	var bG, T, U, bH, bI, bJ, bK, bL, bM, F, bN, bO, bP, V, bQ, W int32
	var bR, G, H, bS, bT, at, w, e, x, bU, bV, I, bW, au, bX, bY int32
	var av, bZ, X, b0, b1, J, b2, b3, K, b4, b5, b6, Y, b7, b8, b9 int32
	var ca, cb, aw, ax, ay, cc, cd, Z, ce, cf, cg, l, n, o, p, q int32
	var ch, ci, cj, ck, cl, cm, y, cn, co, cp int32
	var cq, az, cr, L int64
	_, _ = b8, ca
	N = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = l0
	aa = l1
	h = l2
	ab = N
	ac = N
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	i = N
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	c = aa
	z = ab
	s = ac
l:
	aU = m.G1
	if s != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
	t = s
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	B = z
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	k = h
	j = B
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	u = k
x:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	W = j
z:
	bR = m.G1
	if bR == 0 {
		w = u
		e = W
		x = t
		goto e
	}
	G = u
	H = W
b:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	at = H
B:
	w = G
	e = at
	x = t
e:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	I = g
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	av = I
F:
	bZ = m.G1
	if bZ != 0 {
		goto G
	}
	X = base.B2i32(e == 0)
H:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	J = X
J:
	b2 = m.G1
	if b2 == 0 {
		goto K
	}
	K = J
L:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	Y = K
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	ax = Y
P:
	ay = ax
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	Z = ay
S:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
f:
	cg = m.G1
	if cg == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aF
	aa = aJ
	h = aG
	ab = aH
	ac = aI
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	m.StepsLeft = b
	return
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto j
k:
	aS = m.G0
	O = aS - 112
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	c = O
	z = 0
	s = aT
	goto l
m:
	ad = aU
	goto n
o:
	aV = m.G1
	ae = 0
	if base.B2i32(aV == ae)|base.B2i32(i == ae) != 0 {
		goto W
	}
	A = s
X:
	aY = m.G1
	if A != 0 {
		goto Y
	}
	af = 1
Z:
	if af == 0 {
		w = h
		e = z
		x = A
		goto e
	}
	t = A
	goto p
W:
	m.StepsLeft = b - 1
	aW = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		l = g
		n = h
		o = z
		p = s
		q = 0
		goto a
	}
	A = aW
	goto X
Y:
	af = aY
	goto Z
q:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	B = c + 8
	goto r
s:
	m.StepsLeft = b - 1
	Fn2256(m, B, 25283409, h)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a1 = m.G1
	if a1 == ag {
		l = g
		n = h
		o = B
		p = t
		q = ag
		goto a
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = base.B2i32(ah == 0)
	j = ah
	goto v
w:
	if k != 0 {
		G = k
		H = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j+a4))) = uint8(ai)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a5 == ai {
		G = k
		H = j
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if a6&4 != 0 {
		G = k
		H = j
		goto b
	}
	u = c + 8
	goto x
y:
	Q = 0
	a8 = m.G1
	if a8 == 2 {
		goto aa
	}
	d = u
	aj = Q
	ak = Q
	az = 0
ab:
	bg = m.G1
	if bg == 2 {
		goto ac
	}
	D = Q
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
	v = aj
	E = ak
	L = az
af:
	bo = m.G1
	if E != 0 {
		goto ag
	}
	am = 1
ah:
	if am != 0 {
		goto ai
	}
	S = v
aj:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(D == 1) != 0 {
		goto ak
	}
	ap = S
al:
	f = ap
am:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto an
	}
	if f != 0 {
		goto ao
	}
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = base.B2i32(bD == 0)
ap:
	if ar != 0 {
		goto aq
	}
	as = 1
ar:
	if as != 0 {
		goto as
	}
at:
	bG = m.G1
	if bG == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		l = g
		n = u
		o = j
		p = t
		q = 2
		goto a
	}
	W = V
	goto z
aa:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(C)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = bd
	aj = bf
	ak = be
	az = cq
	goto ab
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = L
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	V = 0
	goto c
ac:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = bm
	goto ad
ae:
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	v = al
	E = base.B2i32(al == 0)
	L = cr + 1
	goto af
ag:
	am = bo
	goto ah
ai:
	bp = m.G1
	an = 0
	if base.B2i32(bp == an)|base.B2i32(D == an) != 0 {
		goto av
	}
	R = v
aw:
	bs = m.G1
	if bs == 0 {
		f = R
		goto am
	}
	S = R
	goto aj
av:
	m.StepsLeft = b - 1
	bq = Fn2267(m, v, L)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		T = v
		U = 0
		goto d
	}
	R = bq
	goto aw
ak:
	m.StepsLeft = b - 1
	bu = Fn2251(m, L)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		T = S
		U = ao
		goto d
	}
	ap = bu
	goto al
an:
	ar = E
	goto ap
ao:
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = by + 1
	if aq != 0 {
		goto ax
	}
ay:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bB = bA | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	V = f
	goto c
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, f, bz, aq)
	goto ay
aq:
	as = bw
	goto ar
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(D == 2) != 0 {
		goto az
	}
aA:
	goto at
az:
	m.StepsLeft = b - 1
	Fn2263(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		T = f
		U = 2
		goto d
	}
	goto aA
au:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	V = f
	goto c
A:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = bT
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	I = bV
	goto D
E:
	au = 1
	m.StepsLeft = b - 1
	bX = Fn2315(m, I, e, -1, au, -1)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == au {
		l = I
		n = w
		o = e
		p = x
		q = 3
		goto a
	}
	av = bX
	goto F
G:
	X = av
	goto H
I:
	if X != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[31]))
	J = base.B2i32(b1 == 0)
	goto J
K:
	if J != 0 {
		ay = J
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[33]))
	K = b3
	goto L
M:
	m.StepsLeft = b - 1
	b5 = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = K
		n = w
		o = e
		p = x
		q = 4
		goto a
	}
	Y = b5
	goto N
O:
	b8 = 28480488
	b9 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = b9 - Y
	ca = 28480524
	cb = *(*int32)(unsafe.Add(a, _consts[35]))
	aw = cb - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aw
	ax = aw
	goto P
R:
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	Z = cd
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = Z
		n = w
		o = e
		p = x
		q = 5
		goto a
	}
	goto f
U:
	m.G0 = c + 112
	goto V
}
func Fn3886(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25285020
	t = g + 16
	goto o
p:
	m.StepsLeft = b - 1
	Fn2236(m, 21, 25215231, t)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(g))) = 25261302
	goto s
t:
	m.StepsLeft = b - 1
	Fn2236(m, 21, 25302969, g)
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
	aC = Fn2322(m, d)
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
	aH = Fn2315(m, D, C, -1, P, -1)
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
		r = 25317133
		goto c
	}
	R = 25213159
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
	aM = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[38])))
	q = p
	r = aM
c:
	S = q
	E = r
	goto F
L:
	q = e
	r = 25271319
	goto c
K:
	q = e
	r = 25271297
	goto c
G:
	T = 1
	m.StepsLeft = b - 1
	Fn2400(m, h, E, -1, T, 0)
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
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, F, G, H, j, I, J, k, h, l, n, d, K, L, o, b int32
	var N, c, p, O, q, e, P, f, g, Q, r, R, s, S, t, T int32
	var U, u, V, v, W, w, X, Y, x, Z, y, aa, z, ab, ac, A int32
	var ad, B, ae, C, af, ag, D, ah, ai, aj, ak, E int32
	if l3 < 16 {
		goto b
	}
	if l5 < 30 {
		goto b
	}
	if uint32(l1-32) < 4294967268 {
		goto d
	}
	i = 0
e:
	if i != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F != 36 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G != 50 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	j = H - 97
	if 24 < uint32(j) {
		goto a
	}
	if int32(1)<<(uint(j)%32)&16777219 == 0 {
		goto a
	}
	I = 12836
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = 36
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(J)
	if l1 != 0 {
		goto f
	}
	h = 5
g:
	l = 10
	n = base.I32_div_u_s(h&255, l)
	d = 48
	K = n | d
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(K)
	L = h - n*l | d
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(L)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	b = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(b)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(N)
	c = 4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o<<(uint(c)%32)&d|int32(uint32(p)>>(uint(c)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(O)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	e = 63
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q&e)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(P)
	f = 60
	g = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p<<(uint(b)%32)&f|int32(uint32(q)>>(uint(g)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(Q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(b)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(R)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r<<(uint(c)%32)&d|int32(uint32(s)>>(uint(c)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(S)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t&e)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s<<(uint(b)%32)&f|int32(uint32(t)>>(uint(g)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(U)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(b)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(V)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u<<(uint(c)%32)&d|int32(uint32(v)>>(uint(c)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+16)) = uint8(W)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w&e)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+18)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v<<(uint(b)%32)&f|int32(uint32(w)>>(uint(g)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+17)) = uint8(Y)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(b)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+19)) = uint8(Z)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x<<(uint(c)%32)&d|int32(uint32(y)>>(uint(c)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+20)) = uint8(aa)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z&e)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+22)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y<<(uint(b)%32)&f|int32(uint32(z)>>(uint(g)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+21)) = uint8(ac)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(b)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+23)) = uint8(ad)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A<<(uint(c)%32)&d|int32(uint32(B)>>(uint(c)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(ae)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C&e)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+26)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B<<(uint(b)%32)&f|int32(uint32(C)>>(uint(g)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+25)) = uint8(ag)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+29)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(b)%32)))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+27)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D<<(uint(c)%32)&d)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+28)) = uint8(aj)
	return l4
c:
	if l5 < 30 {
		goto h
	}
	E = 28
i:
	*(*int32)(unsafe.Add(a, _consts[39])) = E
	return 0
a:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ak)
	goto c
b:
	if l5 <= 0 {
		goto c
	}
	goto a
d:
	i = l1
	goto e
f:
	h = l1
	goto g
h:
	E = 68
	goto i
}
func Fn3970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bv, bw, bx, by, bz, k, bA, bB, bC, bD, bE, bF, f, c, d int32
	var aA, y, D, bG, bH, bI, bJ, bK, bL, bM, i, bN, z, bO, bP, E int32
	var j, bQ, aB, aC, aD, F, aE, A, G, bR, aF, ac, bS, bT, bU, bV int32
	var bW, l, bX, bY, bZ, b0, b1, b2, ad, H, I, J, aG, aH, b3, b4 int32
	var b5, b6, b7, b8, b9, ae, ca, cb, af, aI, cc, cd, ce, K, L, ag int32
	var cf, aJ, aK, cg, ch, g, ci, cj, aL, N, O, ah, ck, aM, aN, aO int32
	var cl, aP, aQ, aR, aS, cm, aT, cn, co, aU, aV, aW, aX, cp, cq, cr int32
	var cs, ct, cu, n, cv, cw, cx, aY, cy, ai, cz, B, P, Q, cA, aj int32
	var cB, cC, cD, cE, cF, o, cG, cH, cI, cJ, cK, cL, ak, R, S, T int32
	var aZ, a0, cM, cN, cO, cP, cQ, cR, cS, al, cT, cU, am, a1, cV, cW int32
	var cX, U, V, an, cY, a2, a3, cZ, c0, h, c1, c2, a4, W, X, ao int32
	var c3, a5, a6, a7, c4, a8, a9, ba, bb, c5, bc, c6, c7, bd, be, bf int32
	var bg, c8, c9, da, db, dc, dd, p, de, df, dg, bh, bi, dh, q, di int32
	var bj, bk, bl, bm, Y, ap, Z, dj, dk, dl, aq, dm, e, bn, ar, as int32
	var dn, aa, do, dp, dq, dr, at, bo, au, ds, bp, av, aw, ax, ay, dt int32
	var du, ab, dv, dw, dx, bq, br, bs, bt, bu, dy, dz, az, dA, dB, dC int32
	var r, s, t, u, v, w, dD, dE, dF, dG, dH, dI, x, dJ, dK, dL int32
	C = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	f = l0
	c = l1
	d = l2
	aA = C
	y = C
	D = C
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	i = C
m:
	bN = m.G1
	if bN != 0 {
		goto n
	}
	z = base.B2i32(c < 0)
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	E = z
	j = D
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	A = E
	G = y
s:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(i == aF) != 0 {
		goto t
	}
	ai = f
u:
	cz = m.G1
	if cz == 0 {
		e = ai
		bn = A
		ar = G
		as = j
		goto v
	}
	B = ai
	P = A
	Q = G
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	q = B
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	Y = P
	ap = Q
	Z = j
z:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	aq = ap
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
D:
	e = q
	bn = Y
	ar = aq
	as = Z
v:
	dn = m.G1
	if dn != 0 {
		goto E
	}
	aa = base.B2i32(c == 0)
F:
	do = m.G1
	if do == 0 {
		goto G
	}
H:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	bo = d
L:
	au = bo
e:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	bp = e
	av = au
	aw = aa
	ax = ar
	ay = as
N:
	dt = m.G1
	if dt == 0 {
		goto O
	}
	ab = bp
P:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	bq = ab
	br = av
	bs = aw
	bt = ax
	bu = ay
T:
	dy = m.G1
	if dy == 0 {
		goto U
	}
	az = bq
V:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bA
	c = bF
	d = bB
	aA = bC
	y = bD
	D = bE
	goto k
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = w
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	m.StepsLeft = b
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	i = bM
	goto m
n:
	z = aA
	goto o
p:
	if z != 0 {
		bp = f
		av = d
		aw = z
		ax = y
		ay = D
		goto N
	}
	if 536870912 <= uint32(c) {
		bq = f
		br = d
		bs = z
		bt = y
		bu = D
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, _consts[41]))
	E = base.B2i32(127 < uint32(c))
	j = bP
	goto q
r:
	if E != 0 {
		B = f
		P = E
		Q = y
		goto d
	}
	aB = c << 2
	aC = 12
	if uint32(aC) < uint32(aB) {
		goto Z
	}
	aD = aC
aa:
	F = aD + 12
	aE = base.B2i32(base.B2i32(uint32(F) < 513) == 0)
	if base.B2i32(uint32(F) < 513) == 0 {
		B = f
		P = F
		Q = aE
		goto d
	}
	A = F
	G = aE
	goto s
Z:
	aD = aB
	goto aa
t:
	ac = 0
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	ad = f
	H = j
	I = 8199
	J = A
	aG = ac
	aH = ac
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	ae = ac
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	K = ad
	L = aG
	ag = aH
ag:
	cf = m.G1
	aJ = 0
	if base.B2i32(cf == aJ)|base.B2i32(ae == aJ) != 0 {
		goto ah
	}
	g = K
ai:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if g&3 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N&31 != 26 {
		goto b
	}
	if N&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N & -131078
	aN = N
	aO = aL
ak:
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aP = aN
	aQ = aO
	aR = base.B2i32(cl&64 == 0)
al:
	if aR != 0 {
		goto am
	}
	aS = 1
an:
	if aS != 0 {
		goto ao
	}
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		r = f
		s = d
		t = A
		u = G
		v = j
		w = 0
		goto a
	}
	ai = aY
	goto u
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = bX
	H = b2
	I = bY
	J = bZ
	aG = b0
	aH = b1
	goto ac
g:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aX
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	aY = 0
	goto f
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ae = b9
	goto ae
af:
	cb = m.G0
	af = cb - 16
	m.G0 = af
	aI = 12
	cc = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+aI)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	K = ce
	L = af
	ag = af + aI
	goto ag
ah:
	aK = 1
	m.StepsLeft = b - 1
	cg = Fn5599(m, K, H, I, aK, J, ag)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aK {
		aU = K
		aV = I
		aW = J
		aX = 0
		goto g
	}
	g = cg
	goto ai
aj:
	aP = I
	aQ = J
	aR = H
	goto al
b:
	O = int32(uint32(aL-12) >> 2)
	ah = 127
	ck = base.B2i32(uint32(O) < uint32(ah))
	if uint32(O) < uint32(ah) {
		goto ar
	}
	aM = ah
as:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aM<<19 | 1610612736
	aN = ck
	aO = O
	goto ak
ar:
	aM = O
	goto as
am:
	aS = ci
	goto an
ao:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ae == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn5600(m, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cn = m.G1
	if cn == aT {
		aU = g
		aV = aP
		aW = aQ
		aX = aT
		goto g
	}
	goto au
aq:
	m.G0 = L + 16
	aY = g
	goto f
w:
	aj = 0
	cB = m.G1
	if cB == 2 {
		goto av
	}
	ak = B
	R = j
	S = 7
	T = 24
	aZ = aj
	a0 = aj
aw:
	cM = m.G1
	if cM == 2 {
		goto ax
	}
	al = aj
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	U = ak
	V = aZ
	an = a0
aA:
	cY = m.G1
	a2 = 0
	if base.B2i32(cY == a2)|base.B2i32(al == a2) != 0 {
		goto aB
	}
	h = U
aC:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aD
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&31 != 26 {
		goto c
	}
	if W&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W & -131078
	a6 = W
	a7 = a4
aE:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(c4&64 == 0)
aF:
	if ba != 0 {
		goto aG
	}
	bb = 1
aH:
	if bb != 0 {
		goto aI
	}
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 1
	dh = m.G1
	if dh == bi {
		r = B
		s = d
		t = P
		u = Q
		v = j
		w = bi
		goto a
	}
	q = bh
	goto x
av:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	cH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = cG
	R = cL
	S = cH
	T = cI
	aZ = cJ
	a0 = cK
	goto aw
i:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bg
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = an
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	bh = 0
	goto h
ax:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	al = cS
	goto ay
az:
	cU = m.G0
	am = cU - 16
	m.G0 = am
	a1 = 12
	cV = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+a1)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+328)))
	U = cX
	V = am
	an = am + a1
	goto aA
aB:
	a3 = 1
	m.StepsLeft = b - 1
	cZ = Fn5599(m, U, R, S, a3, T, an)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a3 {
		bd = U
		be = S
		bf = T
		bg = 0
		goto i
	}
	h = cZ
	goto aC
aD:
	a8 = S
	a9 = T
	ba = R
	goto aF
c:
	X = int32(uint32(a4-12) >> 2)
	ao = 127
	c3 = base.B2i32(uint32(X) < uint32(ao))
	if uint32(X) < uint32(ao) {
		goto aL
	}
	a5 = ao
aM:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a5<<19 | 1610612736
	a6 = c3
	a7 = X
	goto aE
aL:
	a5 = X
	goto aM
aG:
	bb = c1
	goto aH
aI:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(al == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn5600(m, h)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c6 = m.G1
	if c6 == bc {
		bd = h
		be = a8
		bf = a9
		bg = bc
		goto i
	}
	goto aO
aK:
	m.G0 = V + 16
	bh = h
	goto h
y:
	bj = q + 20
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = q + 12
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	bm = q + 16
	*(*int32)(unsafe.Add(a, uint32(bm))) = c
	Y = bl
	ap = bm
	Z = bj
	goto z
A:
	m.StepsLeft = b - 1
	dk = Fn5699(m, c, 4)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		r = q
		s = d
		t = Y
		u = ap
		v = Z
		w = 2
		goto a
	}
	aq = dk
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq
	goto D
E:
	aa = bn
	goto F
G:
	if aa != 0 {
		au = d
		goto e
	}
	if d == 0 {
		au = d
		goto e
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn3968(m, e, 0, c, d, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = e
		s = d
		t = aa
		u = ar
		v = as
		w = 3
		goto a
	}
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = c
		bo = at
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at&-4161537 | c<<15
	m.StepsLeft = b
	return e
M:
	m.StepsLeft = b
	return e
O:
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = du
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25356626, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		r = ab
		s = av
		t = aw
		u = ax
		v = ay
		w = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	az = dz
	goto V
W:
	m.StepsLeft = b - 1
	Fn5036(m, az, 25252397, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		r = az
		s = br
		t = bs
		u = bt
		v = bu
		w = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4030(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var H, ad, ae, af, ag, ah, p, ai, aj, ak, al, b, c, R, q, am int32
	var an, ao, ap, aq, ar, as, h, at, i, au, I, J, j, r, av, S int32
	var K, aw, T, ax, ay, U, az, aA, V, e, k, aB, W, s, aC, f int32
	var t, X, aD, u, Y, aE, aF, Z, aG, aH, L, N, v, g, aa, aI int32
	var w, ab, aJ, aK, ac, aL, aM, x, O, y, P, Q, aN, aO, l, n int32
	var o, aP, z, A, B, aQ, aR, aS, C, D, E, F, aT, aU, aV, aW int32
	var aX, aY, G, aZ, a0, a1 int32
	H = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	b = l0
	c = l1
	R = H
	q = H
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	h = H
i:
	at = m.G1
	if at != 0 {
		goto j
	}
	i = base.B2i32(b == 0)
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	j = i
	r = q
m:
	av = m.G1
	if j != 0 {
		goto n
	}
	S = 1
o:
	K = 0
	aw = m.G1
	if base.B2i32(aw == K)|base.B2i32(h == K) != 0 {
		goto p
	}
	T = K
q:
	if T != 0 {
		goto r
	}
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	e = j
	k = r
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	y = c
	P = e
	Q = k
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	l = y
	n = P
	o = Q
a:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	z = l
	A = n
	B = o
c:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	m.StepsLeft = d
	return
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = ai
	c = aj
	R = ak
	q = al
	goto g
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = d
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto i
j:
	i = R
	goto k
l:
	if i != 0 {
		z = c
		A = i
		B = q
		goto c
	}
	if b&3 != 0 {
		z = c
		A = i
		B = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = I & 2048
	if J != 0 {
		z = c
		A = I
		B = J
		goto c
	}
	j = base.B2i32(I&16415 != 16389)
	r = J
	goto m
n:
	S = av
	goto o
p:
	T = S
	goto q
r:
	m.StepsLeft = d - 1
	Fn9517(m, b)
	a = m.M
	d = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		C = c
		D = j
		E = r
		F = 0
		goto b
	}
	goto s
t:
	m.StepsLeft = d - 1
	Fn3957(m, b)
	a = m.M
	d = m.StepsLeft
	U = 1
	az = m.G1
	if az == U {
		C = c
		D = j
		E = r
		F = U
		goto b
	}
	goto u
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	e = V
	k = base.B2i32(V&8192 == 0)
	goto w
x:
	if k == 0 {
		goto F
	}
	s = b + 12
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if aC <= c {
		l = c
		n = e
		o = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	f = e
	t = s
G:
	if f&8192 != 0 {
		goto H
	}
	if f&16777216 != 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = f
	N = aH
d:
	v = c << 1
	if N <= v {
		l = v
		n = L
		o = t
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&8192 != 0 {
		goto J
	}
	if g&16777216 != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = g
	O = aM
e:
	if O < 17 {
		l = v
		n = x
		o = t
		goto a
	}
	y = v
	P = x
	Q = t
	goto y
F:
	if int32(uint32(e)>>15)&127 <= c {
		l = c
		n = e
		o = k
		goto a
	}
	W = e&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	f = W
	t = k
	goto G
H:
	if f&31 == 26 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	u = aD
M:
	Y = 66584576
	if u&Y != Y {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE+16))))
	Z = aF - 12
O:
	L = u
	N = int32(uint32(Z) >> 2)
	goto d
L:
	if f&131072 != 0 {
		goto P
	}
	X = 1610612736
Q:
	u = X
	goto M
P:
	X = 1879048193
	goto Q
N:
	Z = int32(uint32(u)>>17) & 508
	goto O
I:
	aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = f
	N = aG
	goto d
J:
	if g&31 == 26 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	w = aI
S:
	ab = 66584576
	if w&ab != ab {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+16))))
	ac = aK - 12
U:
	x = w
	O = int32(uint32(ac) >> 2)
	goto e
R:
	if g&131072 != 0 {
		goto V
	}
	aa = 1610612736
W:
	w = aa
	goto S
V:
	aa = 1879048193
	goto W
T:
	ac = int32(uint32(w)>>17) & 508
	goto U
K:
	aL = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = g
	O = aL
	goto e
z:
	m.StepsLeft = d - 1
	Fn3982(m, b, y)
	a = m.M
	d = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = y
		D = P
		E = Q
		F = 2
		goto b
	}
	goto A
B:
	m.StepsLeft = d
	return
C:
	m.StepsLeft = d - 1
	Fn5180(m, b)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = z
		D = A
		E = B
		F = 3
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bk = Fn10867(m, t, B, C, D, an)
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
func Fn4129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, aB, aC, aD, aE, aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, f, g, p, G, H, I, J, K, L, N, O, P int32
	var Q, aT, aU, aV, aW, aX, aY, aZ, R, a0, S, T, a1, w, a2, a3 int32
	var U, a4, x, V, W, X, Y, Z, aa, ab, q, r, y, s, h, i int32
	var t, ac, j, ad, ae, a5, af, ag, z, k, l, a6, n, a7, ah, a8 int32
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
	q = O
	r = P
	y = Q
h:
	s = X
	h = Y
	i = Z
	t = aa
	ac = J
	j = ab
	ad = L
	ae = N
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
	H = aK
	I = aJ
	J = aL
	K = aM
	L = aO
	N = aP
	O = aN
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
	Z = W
	aa = x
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
	a8 = Fn4031(m, z, k)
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
		i = i + D
		t = u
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
func Fn4148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, v, d, ar int32
	var as, V, w, bp, bq, br, bs, bt, bu, bv, l, bw, at, bx, W, x int32
	var c, y, by, X, z, au, av, bz, aw, ax, ay, az, n, A, Y, Z int32
	var bA, bB, aA, bC, bD, aB, B, bE, aC, bF, aD, aE, e, C, i, o int32
	var bG, aa, bH, D, bI, aF, aG, bJ, ab, bK, bL, bM, bN, bO, ac, bP int32
	var bQ, bR, p, aH, aI, bS, bT, bU, bV, bW, bX, bY, aJ, bZ, aK, b0 int32
	var E, F, b1, aL, ad, b2, b3, f, b4, ae, aM, b5, aN, aO, b6, b7 int32
	var b8, b9, ca, cb, af, cc, cd, ce, aP, aQ, cf, aR, aS, ag, cg, ah int32
	var aT, aU, aV, aW, aX, j, aY, q, r, G, aZ, ch, ai, s, ci, H int32
	var cj, aj, ck, cl, cm, cn, co, ak, cp, cq, cr, t, a0, a1, cs, ct int32
	var cu, cv, cw, cx, cy, a2, cz, a3, cA, I, J, cB, a4, al, cC, cD int32
	var g, cE, am, a5, cF, a6, a7, cG, cH, cI, cJ, cK, cL, an, cM, cN int32
	var cO, a8, cP, a9, ao, cQ, K, ap, cR, cS, cT, L, cU, aq, cV, cW int32
	var ba, bb, bc, cX, bd, N, cY, O, P, Q, R, S, T, U, cZ, c0 int32
	var c1, c2, c3, c4, k, c5, c6, c7 int32
	u = 0
	be = m.G1
	if be == 2 {
		goto f
	}
	v = l0
	d = l1
	ar = l2
	as = u
	V = u
	w = u
g:
	bp = m.G1
	if bp == 2 {
		goto h
	}
	l = u
i:
	bw = m.G1
	if bw == 0 {
		goto j
	}
	x = v
	c = ar
	y = as
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	n = x
	A = d
	Y = y
	Z = V
m:
	bA = m.G1
	if bA|A == 0 {
		B = n >> 1
		goto n
	}
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(l == aA) != 0 {
		goto o
	}
	aB = n
p:
	B = aB
n:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	aD = A
	aE = Y
r:
	e = B
	C = aD
	i = aE
	o = Z
b:
	bG = m.G1
	if bG != 0 {
		goto s
	}
	aa = base.B2i32(e <= 0)
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	D = aa
v:
	bI = m.G1
	if bI|D == 0 {
		goto w
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aR = i
y:
	aS = D
	ag = aR
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	aU = e
	aV = aS
	aW = c
	aX = o
B:
	j = aU
	aY = aV
	q = aW
	r = ag
	G = aX
	aZ = w
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto D
	}
	ai = aY
	s = aZ
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	H = ai
G:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a9 = H
I:
	ao = a9
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	K = j
	ap = q
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
	L = r
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
P:
	cW = m.G1
	if cW == 0 {
		N = L
		goto c
	}
	ba = K
	bb = L
Q:
	if ba != 0 {
		goto R
	}
	bc = 3
S:
	cX = m.G1
	if cX != 0 {
		goto T
	}
	bd = bc
U:
	N = bd
c:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bj
	d = bo
	ar = bk
	as = bl
	V = bm
	w = bn
	goto g
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = U
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	m.StepsLeft = b
	return 0
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	l = bv
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at&8192 != 0 {
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v+12)))
	W = bx
X:
	x = W
	c = W
	y = base.B2i32(d == 0)
	goto k
W:
	W = int32(uint32(at)>>15) & 127
	goto X
l:
	if y != 0 {
		e = x
		C = d
		i = y
		o = V
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	z = X & 8192
	if z == 0 {
		goto Y
	}
	aw = base.B2i32(X&4161536 == 0)
	if X&4161536 == 0 {
		e = c
		C = d
		i = aw
		o = z
		goto b
	}
	ax = aw
	ay = d + 12
Z:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	n = az
	A = base.B2i32(az&1 == 0)
	Y = ax
	Z = z
	goto m
Y:
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	av = base.B2i32(au <= 0)
	if au <= 0 {
		e = x
		C = d
		i = av
		o = z
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ax = av
	ay = bz
	goto Z
o:
	m.StepsLeft = b - 1
	bC = Fn7407(m, n)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = n
		P = A
		Q = c
		R = Y
		S = Z
		T = w
		U = 0
		goto a
	}
	aB = bC
	goto p
q:
	aC = 1
	bF = base.B2i32(c < B)
	if c < B {
		N = aC
		goto c
	}
	aD = bF
	aE = aC
	goto r
s:
	aa = C
	goto t
u:
	if aa != 0 {
		ba = e
		bb = i
		goto Q
	}
	D = base.B2i32(c+1073741824 < 0)
	goto v
w:
	aF = 1
	aG = c << (uint(aF) % 32)
	aS = aG
	ag = aG | aF
	goto z
x:
	ab = 0
	bK = m.G1
	if bK == 2 {
		goto aa
	}
	p = c
	aH = ab
	aI = ab
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aJ = ab
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	E = aH
	F = aI
af:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(aJ == aL) != 0 {
		goto ag
	}
	f = E
ah:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cf = m.G1
	if cf == aQ {
		O = e
		P = D
		Q = c
		R = i
		S = o
		T = w
		U = aQ
		goto a
	}
	aR = aP
	goto y
aa:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	p = bP
	aH = bQ
	aI = bR
	goto ab
aj:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aP = 0
	goto d
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aJ = bY
	goto ad
ae:
	aK = p >> 31
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	E = b0
	F = aK ^ p - aK
	goto af
ag:
	ad = 1
	m.StepsLeft = b - 1
	b2 = Fn4174(m, E, ad, ad)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == ad {
		goto aj
	}
	f = b2
	goto ah
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&16384 != 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	aN = ae
	aO = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aO
	if p < 0 {
		goto am
	}
an:
	aP = f
	goto d
ak:
	aM = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
	aO = F
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN & -8193
	goto an
A:
	if e == 1 {
		N = ag
		goto c
	}
	ah = 1
	aT = c << (uint(ah) % 32)
	aU = c + 1073741823
	aV = aT
	aW = aT - ah
	aX = e + ah
	goto B
D:
	ai = q
	s = base.B2i32(0 <= j)
	goto E
F:
	if s != 0 {
		ao = ai
		goto J
	}
	H = j - 1073741824
	goto G
H:
	aj = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	t = H
	a0 = aj
	a1 = aj
ap:
	cs = m.G1
	if cs == 2 {
		goto aq
	}
	a2 = aj
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
	I = a0
	J = a1
at:
	cB = m.G1
	a4 = 0
	if base.B2i32(cB == a4)|base.B2i32(a2 == a4) != 0 {
		goto au
	}
	g = I
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		O = j
		P = H
		Q = q
		R = r
		S = G
		T = s
		U = 2
		goto a
	}
	a9 = a8
	goto I
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	t = cp
	a0 = cq
	a1 = cr
	goto ap
ax:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = J
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	a8 = 0
	goto e
aq:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a2 = cy
	goto ar
as:
	a3 = t >> 31
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	I = cA
	J = a3 ^ t - a3
	goto at
au:
	al = 1
	m.StepsLeft = b - 1
	cC = Fn4174(m, I, al, al)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == al {
		goto ax
	}
	g = cC
	goto av
aw:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am&16384 != 0 {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = J
	a6 = am
	a7 = 1
az:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a7
	if t < 0 {
		goto aA
	}
aB:
	a8 = g
	goto e
ay:
	a5 = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	a6 = a5
	a7 = J
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 & -8193
	goto aB
K:
	K = j - 1
	ap = q - 2
	goto L
M:
	m.StepsLeft = b - 1
	cS = Fn7419(m, r, ao)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		O = K
		P = ao
		Q = ap
		R = r
		S = G
		T = s
		U = 3
		goto a
	}
	L = cS
	goto N
O:
	aq = G - 1
	cV = base.B2i32(2 < uint32(aq))
	if 2 < uint32(aq) {
		j = K
		aY = cV
		q = ap
		r = L
		G = aq
		aZ = s
		goto C
	}
	goto P
R:
	bc = 1
	goto S
T:
	bd = bb
	goto U
V:
	m.StepsLeft = b
	return N
}
func Fn4248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bi, bj, bk, bl, bm, E, bn, bo, bp, p, r, aE, bq, br, bs int32
	var bt, bu, bv, bw, e, bx, F, by, aF, aG, bz, s, x, bA, aH, bB int32
	var aI, bC, bD, ab, bE, G, bF, bG, aJ, bH, ac, bI, g, c, aK, bJ int32
	var y, bK, bL, f, bM, bN, aL, bO, bP, H, bQ, bR, bS, ad, bT, I int32
	var bU, bV, bW, bX, z, aM, bY, A, bZ, b0, b1, b2, b3, B, b4, b5 int32
	var b6, b7, b8, C, t, aN, aO, ae, b9, ca, cb, cc, cd, ce, cf, J int32
	var cg, ch, aP, ci, cj, af, h, ck, K, cl, aQ, cm, cn, L, co, cp int32
	var N, cq, cr, aR, cs, ag, ct, cu, cv, ah, ai, aj, cw, aS, cx, cy int32
	var cz, ak, al, am, an, ao, cA, cB, cC, cD, cE, cF, D, cG, cH, cI int32
	var cJ, cK, aT, aU, aV, cL, aW, ap, cM, O, cN, cO, cP, cQ, cR, P int32
	var cS, cT, cU, aX, aY, aZ, cV, cW, cX, cY, cZ, c0, c1, aq, c2, c3 int32
	var ar, a0, c4, Q, R, as, c5, a1, c6, c7, i, c8, at, c9, da, db int32
	var a2, dc, dd, a3, a4, a5, de, df, dg, dh, di, dj, S, dk, dl, dm int32
	var a6, dn, au, do, u, T, dp, a7, dq, dr, ds, dt, du, U, dv, dw int32
	var dx, dy, av, aw, ax, a8, dz, dA, dB, dC, dD, dE, dF, ay, dG, dH int32
	var v, V, W, q, dI, a9, ba, dJ, dK, dL, dM, az, dN, aA, dO, dP int32
	var bb, dQ, bc, bd, dR, dS, dT, dU, dV, dW, X, dX, dY, dZ, be, d0 int32
	var bf, d1, j, k, l, n, d2, d3, d4, d5, d6, d7, Y, d8, d9, ea int32
	var eb, d, ec, w, bg, bh, aB, ed, Z, ee, aC, aa, o float64
	_ = cx
	aD = 0
	bi = m.G1
	if bi == 2 {
		goto k
	}
	p = l0
	r = l1
	aE = aD
	d = float64(0)
l:
	bq = m.G1
	if bq == 2 {
		goto m
	}
	e = aD
n:
	bx = m.G1
	if bx != 0 {
		goto o
	}
	F = base.B2i32(r&1 == 0)
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	s = r
	x = F
r:
	bA = m.G1
	if x != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	G = p
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ac = G
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	g = ac
	c = s
	aK = x
z:
	bJ = m.G1
	if bJ != 0 {
		goto A
	}
	y = base.B2i32(c == 0)
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	f = y
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
F:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	H = g
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	ad = H
J:
	bT = m.G1
	if bT == 0 {
		goto K
	}
	I = ad
L:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	w = d
N:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto O
	}
	z = base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000)))
P:
	if z != 0 {
		goto Q
	}
	aM = 1
R:
	if aM != 0 {
		goto S
	}
	aV = z
	aB = w
T:
	cL = m.G1
	if cL == 0 {
		goto U
	}
	ap = aV
	Z = aB
V:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	au = ap
X:
	do = m.G1
	if do == 0 {
		goto Y
	}
	u = au
	T = f
	aa = Z
c:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
	bf = u
aa:
	d1 = m.G1
	if d1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eb = *(*float64)(unsafe.Add(a, uint32(E)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = bn
	r = bp
	aE = bo
	d = eb
	goto l
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = n
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(Y)+12)) = o
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	m.StepsLeft = b
	return 0
m:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	e = bw
	goto n
o:
	F = aE
	goto p
q:
	if F != 0 {
		g = p
		c = r
		aK = F
		goto z
	}
	aF = r >> 1
	aG = r >> 31
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	s = aF ^ aG - aG
	x = int32(uint32(bz&32)>>5) ^ base.B2i32(aF <= 0)
	goto r
s:
	aH = bA
	goto t
u:
	bB = m.G1
	aI = 0
	if base.B2i32(bB == aI)|base.B2i32(e == aI) != 0 {
		goto ac
	}
	ab = p
ad:
	bE = m.G1
	if bE == 0 {
		goto ae
	}
	G = ab
	goto v
ac:
	m.StepsLeft = b - 1
	bC = Fn4249(m, p, s)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = p
		k = s
		l = x
		o = d
		n = 0
		goto a
	}
	ab = bC
	goto ad
ae:
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	bG = Fn4250(m, G, s)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bH = m.G1
	if bH == aJ {
		j = G
		k = s
		l = x
		o = d
		n = aJ
		goto a
	}
	ac = bG
	goto x
y:
	m.StepsLeft = b
	return ac
A:
	y = aK
	goto B
C:
	if y != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	if c&2 != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bL&31 - 4
	goto D
E:
	switch f {
	case 0:
		I = g
		goto L
	default:
		u = g
		T = f
		aa = d
		goto c
	case 6:
	}
	goto F
G:
	aL = 1
	m.StepsLeft = b - 1
	bO = Fn4251(m, g, c, aL)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aL {
		j = g
		k = c
		l = f
		o = d
		n = 2
		goto a
	}
	H = bO
	goto H
I:
	m.StepsLeft = b - 1
	bR = Fn4193(m, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = H
		k = c
		l = f
		o = d
		n = 3
		goto a
	}
	ad = bR
	goto J
K:
	m.StepsLeft = b
	return ad
M:
	m.StepsLeft = b - 1
	ec = Fn4234(m, I)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = I
		k = c
		l = f
		o = d
		n = 4
		goto a
	}
	w = ec
	goto N
O:
	z = I
	goto P
Q:
	aM = bW
	goto R
S:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
ag:
	cK = m.G1
	if cK != 0 {
		goto ah
	}
	aT = base.F64_lt(w, float64(0))
	if aT != 0 {
		goto ai
	}
	bg = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	aU = aT
	bh = bg
ak:
	aV = aU
	aB = bh
	goto T
af:
	A = 0
	bZ = m.G1
	if bZ == 2 {
		goto al
	}
	C = 25273388
	t = A
	aN = A
	aO = A
	ae = A
am:
	b9 = m.G1
	if b9 == 2 {
		goto an
	}
	J = A
ao:
	cg = m.G1
	if cg == 0 {
		goto ap
	}
	af = aN
	h = aO
aq:
	ck = m.G1
	if ck == 0 {
		goto ar
	}
	K = af
as:
	cl = m.G1
	aQ = 0
	if base.B2i32(cl == aQ)|base.B2i32(J == aQ) != 0 {
		goto at
	}
	L = K
au:
	co = m.G1
	if co == 0 {
		goto av
	}
	N = ae
aw:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(J == 1) != 0 {
		goto ax
	}
	ag = t
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	ah = C
	ai = ag
	aj = L
aA:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(J == 2) != 0 {
		goto aB
	}
e:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
f:
	cJ = m.G1
	if cJ == 1 {
		j = z
		k = c
		l = f
		o = w
		n = 5
		goto a
	}
	goto ag
al:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b4
	t = b8
	aN = b5
	aO = b6
	ae = b7
	goto am
d:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ao
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	goto f
an:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	J = cf
	goto ao
ap:
	ch = m.G0
	aP = ch - 16
	m.G0 = aP
	m.StepsLeft = b - 1
	ci = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	af = base.B2i32(cj&-3 == 0)
	h = aP
	goto aq
ar:
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	K = h + 8
	goto as
at:
	m.StepsLeft = b - 1
	cm = Fn11098(m, K)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ak = C
		al = t
		am = K
		an = ae
		ao = 0
		goto d
	}
	L = cm
	goto au
av:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = cp
	goto aw
ax:
	m.StepsLeft = b - 1
	cr = Fn5044(m, 0, L, N, C, t)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cs = m.G1
	if cs == aR {
		ak = C
		al = t
		am = L
		an = N
		ao = aR
		goto d
	}
	ag = cr
	goto ay
az:
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cv = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = cu
	ai = cv
	aj = h + 12
	goto aA
aB:
	aS = 1
	m.StepsLeft = b - 1
	cx = Fn10953(m, ah, ai, aS, aj)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == aS {
		ak = ah
		al = ai
		am = aj
		an = N
		ao = 2
		goto d
	}
	goto e
aC:
	m.G0 = h + 16
	goto f
ah:
	aU = z
	bh = w
	goto ak
ai:
	bg = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
U:
	aW = c + 12
	ed = *(*float64)(unsafe.Add(a, uint32(aW)))
	ap = aW
	Z = base.F64_add(aB, ed)
	goto V
W:
	O = 0
	cN = m.G1
	if cN == 2 {
		goto aD
	}
	aC = Z
	aX = O
	aY = O
	aZ = O
aE:
	cV = m.G1
	if cV == 2 {
		goto aF
	}
	aq = O
aG:
	c2 = m.G1
	if c2 == 0 {
		goto aH
	}
	Q = aX
	R = aY
	as = aZ
aI:
	c5 = m.G1
	a1 = 0
	if base.B2i32(c5 == a1)|base.B2i32(aq == a1) != 0 {
		goto aJ
	}
	i = Q
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	at = R
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
aO:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aq == 1) != 0 {
		goto aP
	}
b:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		j = ap
		k = c
		l = f
		o = Z
		n = 6
		goto a
	}
	au = a6
	goto X
aD:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	ee = *(*float64)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aC = ee
	aX = cU
	aY = cS
	aZ = cT
	goto aE
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a5
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = as
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	a6 = 0
	goto g
aF:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aq = c1
	goto aG
aH:
	c3 = m.G0
	ar = c3 - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	a0 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	c4 = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = a0
	R = c4
	as = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	c6 = Fn5601(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		a3 = Q
		a4 = R
		a5 = 0
		goto h
	}
	i = c6
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aC
	at = base.B2i32(i == 0)
	goto aM
aN:
	if at != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if da&8 != 0 {
		goto b
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10560(m, i)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dc = m.G1
	if dc == a2 {
		a3 = i
		a4 = at
		a5 = a2
		goto h
	}
	goto b
aQ:
	m.G0 = as + 16
	a6 = i
	goto g
Y:
	m.StepsLeft = b
	return au
Z:
	a7 = 0
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	av = u
	aw = c
	ax = 43
	a8 = a7
aS:
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	ay = a7
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	V = av
	W = aw
	q = a8
aW:
	dI = m.G1
	a9 = 0
	if base.B2i32(dI == a9)|base.B2i32(ay == a9) != 0 {
		goto aX
	}
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
	az = V
a0:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
	bb = W
a2:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		j = u
		k = c
		l = T
		o = aa
		n = 7
		goto a
	}
	bf = be
	goto aa
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = dv
	aw = dw
	ax = dx
	a8 = dy
	goto aS
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bd
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	be = 0
	goto i
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ay = dF
	goto aU
aV:
	dH = m.G0
	v = dH - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	V = v + 12
	W = v + 8
	q = v
	goto aW
aX:
	ba = 1
	m.StepsLeft = b - 1
	Fn7386(m, V, W, ba)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == ba {
		bc = V
		bd = 0
		goto j
	}
	goto aY
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = dM
	goto a0
a1:
	aA = 1
	m.StepsLeft = b - 1
	dO = Fn10834(m, az, ax, aA, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == aA {
		bc = az
		bd = aA
		goto j
	}
	bb = dO
	goto a2
a3:
	m.G0 = q + 16
	be = bb
	goto i
ab:
	m.StepsLeft = b
	return bf
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bh, bi, bj, bk, bl, E, bm, bn, bo, p, r, aE, bp, bq, br int32
	var bs, bt, bu, bv, e, bw, F, bx, aF, aG, by, s, x, bz, aH, bA int32
	var aI, bB, bC, ab, bD, G, bE, bF, aJ, bG, ac, bH, g, c, aK, bI int32
	var y, bJ, bK, f, bL, bM, bN, bO, H, bP, bQ, bR, ad, bS, I, bT int32
	var bU, bV, bW, z, aL, bX, A, bY, bZ, b0, b1, b2, B, b3, b4, b5 int32
	var b6, b7, C, t, aM, aN, ae, b8, b9, ca, cb, cc, cd, ce, J, cf int32
	var cg, aO, ch, ci, af, h, cj, K, ck, aP, cl, cm, L, cn, co, N int32
	var cp, cq, aQ, cr, ag, cs, ct, cu, ah, ai, aj, cv, aR, cw, cx, cy int32
	var ak, al, am, an, ao, cz, cA, cB, cC, cD, cE, D, cF, cG, cH, cI int32
	var cJ, aS, aT, aU, cK, aV, ap, cL, O, cM, cN, cO, cP, cQ, P, cR int32
	var cS, cT, aW, aX, aY, cU, cV, cW, cX, cY, cZ, c0, aq, c1, c2, ar int32
	var aZ, c3, Q, R, as, c4, a0, c5, c6, i, c7, at, c8, c9, da, a1 int32
	var db, dc, a2, a3, a4, dd, de, df, dg, dh, di, S, dj, dk, dl, a5 int32
	var dm, au, dn, u, T, do, a6, dp, dq, dr, ds, dt, U, du, dv, dw int32
	var dx, av, aw, ax, a7, dy, dz, dA, dB, dC, dD, dE, ay, dF, dG, v int32
	var V, W, q, dH, a8, a9, dI, dJ, dK, dL, az, dM, aA, dN, dO, ba int32
	var dP, bb, bc, dQ, dR, dS, dT, dU, dV, X, dW, dX, dY, bd, dZ, be int32
	var d0, j, k, l, n, d1, d2, d3, d4, d5, d6, Y, d7, d8, d9 int32
	var ea, d, eb, w, bf, bg, aB, ec, Z, ed, aC, aa, o float64
	_ = cw
	aD = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	p = l0
	r = l1
	aE = aD
	d = float64(0)
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	e = aD
n:
	bw = m.G1
	if bw != 0 {
		goto o
	}
	F = base.B2i32(r&1 == 0)
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	s = r
	x = F
r:
	bz = m.G1
	if x != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	G = p
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ac = G
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	g = ac
	c = s
	aK = x
z:
	bI = m.G1
	if bI != 0 {
		goto A
	}
	y = base.B2i32(c == 0)
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	f = y
D:
	bL = m.G1
	if bL == 0 {
		goto E
	}
F:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	H = g
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	ad = H
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	I = ad
L:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	w = d
N:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto O
	}
	z = base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000)))
P:
	if z != 0 {
		goto Q
	}
	aL = 1
R:
	if aL != 0 {
		goto S
	}
	aU = z
	aB = w
T:
	cK = m.G1
	if cK == 0 {
		goto U
	}
	ap = aU
	Z = aB
V:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	au = ap
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	u = au
	T = f
	aa = Z
c:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
	be = u
aa:
	d0 = m.G1
	if d0 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ea = *(*float64)(unsafe.Add(a, uint32(E)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = bm
	r = bo
	aE = bn
	d = ea
	goto l
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = n
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(Y)+12)) = o
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	m.StepsLeft = b
	return 0
m:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	e = bv
	goto n
o:
	F = aE
	goto p
q:
	if F != 0 {
		g = p
		c = r
		aK = F
		goto z
	}
	aF = r >> 1
	aG = r >> 31
	by = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	s = aF ^ aG - aG
	x = int32(uint32(by&32)>>5) ^ base.B2i32(aF <= 0)
	goto r
s:
	aH = bz
	goto t
u:
	bA = m.G1
	aI = 0
	if base.B2i32(bA == aI)|base.B2i32(e == aI) != 0 {
		goto ac
	}
	ab = p
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
	G = ab
	goto v
ac:
	m.StepsLeft = b - 1
	bB = Fn4250(m, p, s)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = p
		k = s
		l = x
		o = d
		n = 0
		goto a
	}
	ab = bB
	goto ad
ae:
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	bF = Fn4249(m, G, s)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bG = m.G1
	if bG == aJ {
		j = G
		k = s
		l = x
		o = d
		n = aJ
		goto a
	}
	ac = bF
	goto x
y:
	m.StepsLeft = b
	return ac
A:
	y = aK
	goto B
C:
	if y != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	if c&2 != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bK&31 - 4
	goto D
E:
	switch f {
	case 0:
		I = g
		goto L
	default:
		u = g
		T = f
		aa = d
		goto c
	case 6:
	}
	goto F
G:
	m.StepsLeft = b - 1
	bN = Fn4251(m, g, c, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = g
		k = c
		l = f
		o = d
		n = 2
		goto a
	}
	H = bN
	goto H
I:
	m.StepsLeft = b - 1
	bQ = Fn4193(m, H)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = H
		k = c
		l = f
		o = d
		n = 3
		goto a
	}
	ad = bQ
	goto J
K:
	m.StepsLeft = b
	return ad
M:
	m.StepsLeft = b - 1
	eb = Fn4234(m, I)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = I
		k = c
		l = f
		o = d
		n = 4
		goto a
	}
	w = eb
	goto N
O:
	z = I
	goto P
Q:
	aL = bV
	goto R
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
ag:
	cJ = m.G1
	if cJ != 0 {
		goto ah
	}
	aS = base.F64_lt(w, float64(0))
	if aS != 0 {
		goto ai
	}
	bf = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	aT = aS
	bg = bf
ak:
	aU = aT
	aB = bg
	goto T
af:
	A = 0
	bY = m.G1
	if bY == 2 {
		goto al
	}
	C = 25273388
	t = A
	aM = A
	aN = A
	ae = A
am:
	b8 = m.G1
	if b8 == 2 {
		goto an
	}
	J = A
ao:
	cf = m.G1
	if cf == 0 {
		goto ap
	}
	af = aM
	h = aN
aq:
	cj = m.G1
	if cj == 0 {
		goto ar
	}
	K = af
as:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(J == aP) != 0 {
		goto at
	}
	L = K
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	N = ae
aw:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(J == 1) != 0 {
		goto ax
	}
	ag = t
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	ah = C
	ai = ag
	aj = L
aA:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(J == 2) != 0 {
		goto aB
	}
e:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
f:
	cI = m.G1
	if cI == 1 {
		j = z
		k = c
		l = f
		o = w
		n = 5
		goto a
	}
	goto ag
al:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b3
	t = b7
	aM = b4
	aN = b5
	ae = b6
	goto am
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ao
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	goto f
an:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	J = ce
	goto ao
ap:
	cg = m.G0
	aO = cg - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	ch = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	af = base.B2i32(ci&-3 == 0)
	h = aO
	goto aq
ar:
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	K = h + 8
	goto as
at:
	m.StepsLeft = b - 1
	cl = Fn11098(m, K)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ak = C
		al = t
		am = K
		an = ae
		ao = 0
		goto d
	}
	L = cl
	goto au
av:
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = co
	goto aw
ax:
	m.StepsLeft = b - 1
	cq = Fn5044(m, 0, L, N, C, t)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cr = m.G1
	if cr == aQ {
		ak = C
		al = t
		am = L
		an = N
		ao = aQ
		goto d
	}
	ag = cq
	goto ay
az:
	ct = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cu = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = ct
	ai = cu
	aj = h + 12
	goto aA
aB:
	aR = 1
	m.StepsLeft = b - 1
	cw = Fn10953(m, ah, ai, aR, aj)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aR {
		ak = ah
		al = ai
		am = aj
		an = N
		ao = 2
		goto d
	}
	goto e
aC:
	m.G0 = h + 16
	goto f
ah:
	aT = z
	bg = w
	goto ak
ai:
	bf = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
U:
	aV = c + 12
	ec = *(*float64)(unsafe.Add(a, uint32(aV)))
	ap = aV
	Z = base.F64_sub(aB, ec)
	goto V
W:
	O = 0
	cM = m.G1
	if cM == 2 {
		goto aD
	}
	aC = Z
	aW = O
	aX = O
	aY = O
aE:
	cU = m.G1
	if cU == 2 {
		goto aF
	}
	aq = O
aG:
	c1 = m.G1
	if c1 == 0 {
		goto aH
	}
	Q = aW
	R = aX
	as = aY
aI:
	c4 = m.G1
	a0 = 0
	if base.B2i32(c4 == a0)|base.B2i32(aq == a0) != 0 {
		goto aJ
	}
	i = Q
aK:
	c7 = m.G1
	if c7 == 0 {
		goto aL
	}
	at = R
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
aO:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aq == 1) != 0 {
		goto aP
	}
b:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		j = ap
		k = c
		l = f
		o = Z
		n = 6
		goto a
	}
	au = a5
	goto X
aD:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ed = *(*float64)(unsafe.Add(a, uint32(P)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aC = ed
	aW = cT
	aX = cR
	aY = cS
	goto aE
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a4
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = as
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	a5 = 0
	goto g
aF:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aq = c0
	goto aG
aH:
	c2 = m.G0
	ar = c2 - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	aZ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aZ
	c3 = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = aZ
	R = c3
	as = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	c5 = Fn5601(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a2 = Q
		a3 = R
		a4 = 0
		goto h
	}
	i = c5
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aC
	at = base.B2i32(i == 0)
	goto aM
aN:
	if at != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if c9&8 != 0 {
		goto b
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10560(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	db = m.G1
	if db == a1 {
		a2 = i
		a3 = at
		a4 = a1
		goto h
	}
	goto b
aQ:
	m.G0 = as + 16
	a5 = i
	goto g
Y:
	m.StepsLeft = b
	return au
Z:
	a6 = 0
	dp = m.G1
	if dp == 2 {
		goto aR
	}
	av = u
	aw = c
	ax = 45
	a7 = a6
aS:
	dy = m.G1
	if dy == 2 {
		goto aT
	}
	ay = a6
aU:
	dF = m.G1
	if dF == 0 {
		goto aV
	}
	V = av
	W = aw
	q = a7
aW:
	dH = m.G1
	a8 = 0
	if base.B2i32(dH == a8)|base.B2i32(ay == a8) != 0 {
		goto aX
	}
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	az = V
a0:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
	ba = W
a2:
	dP = m.G1
	if dP == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		j = u
		k = c
		l = T
		o = aa
		n = 7
		goto a
	}
	be = bd
	goto aa
aR:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = du
	aw = dv
	ax = dw
	a7 = dx
	goto aS
j:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bc
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	bd = 0
	goto i
aT:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ay = dE
	goto aU
aV:
	dG = m.G0
	v = dG - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	V = v + 12
	W = v + 8
	q = v
	goto aW
aX:
	a9 = 1
	m.StepsLeft = b - 1
	Fn7386(m, V, W, a9)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == a9 {
		bb = V
		bc = 0
		goto j
	}
	goto aY
aZ:
	dK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = dL
	goto a0
a1:
	aA = 1
	m.StepsLeft = b - 1
	dN = Fn10834(m, az, ax, aA, q)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == aA {
		bb = az
		bc = aA
		goto j
	}
	ba = dN
	goto a2
a3:
	m.G0 = q + 16
	bd = ba
	goto i
ab:
	m.StepsLeft = b
	return be
}
func Fn4371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aW, aX, aY, aZ, a0, z, a1, a2, a3, a4, c, e, ae, o, a5 int32
	var a6, a7, a8, a9, ba, bb, f, bc, q, bd, r, af, K, be, ag, ah int32
	var ai, L, A, s, bf, aj, ak, bg, bh, d, bi, t, bj, B, bk, bl int32
	var bm, bn, bo, N, bp, bq, br, g, O, P, bs, bt, bu, bv, bw, bx int32
	var by, Q, bz, al, bA, bB, h, bC, R, bD, S, am, an, ao, ap, aq int32
	var ar, as, at, C, au, bE, T, bF, bG, av, bH, bI, aw, ax, ay, az int32
	var bJ, bK, bL, bM, bN, bO, U, bP, bQ, bR, aA, aB, bS, u, bT, bU int32
	var aC, bV, bW, aD, bX, aE, bY, bZ, D, b0, b1, aF, b2, aG, p, E int32
	var b3, b4, F, b5, aH, b6, v, w, x, b7, aI, aJ, b8, b9, ca, cb int32
	var cc, V, cd, ce, cf, y, W, aK, cg, ch, ci, cj, ck, cl, cm, X int32
	var cn, co, G, aL, cp, aM, aN, cq, cr, cs, ct, Y, cu, aO, cv, cw int32
	var aP, aQ, cx, cy, cz, cA, cB, cC, Z, cD, cE, cF, cG, cH, aa, ab int32
	var ac, cI, cJ, H, cK, cL, cM, aR, aS, aT, aU, cN, cO, ad, cP, cQ int32
	var cR, i, j, k, l, n, cS, cT, cU, cV, cW, cX, I, cY, cZ, c0 int32
	var aV int64
	J = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	c = l0
	e = l1
	ae = J
	o = J
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	f = J
k:
	bc = m.G1
	if bc != 0 {
		goto l
	}
	q = base.B2i32(c == 0)
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	L = e
	A = q
	s = o
o:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(f == aj) != 0 {
		goto p
	}
	d = A
q:
	bi = m.G1
	if bi != 0 {
		goto r
	}
	t = d + 32
s:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	u = s
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aD = t
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	D = aD
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	E = D
C:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	F = E
b:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	v = F
	w = d
	x = u
c:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
	aa = v
	ab = w
	ac = x
J:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	H = c
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	aR = H
	aS = aa
	aT = ab
	aU = ac
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	ad = aR
R:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = a1
	e = a4
	ae = a2
	o = a3
	goto i
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = n
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto k
l:
	q = ae
	goto m
n:
	if q != 0 {
		v = e
		w = q
		x = o
		goto c
	}
	if c&3 != 0 {
		v = e
		w = q
		x = o
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 2 {
		v = e
		w = r
		x = o
		goto c
	}
	af = 8194
	if r&af == af {
		aa = e
		ab = r
		ac = o
		goto J
	}
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	if K == c {
		aR = c
		aS = e
		aT = r
		aU = K
		goto P
	}
	if e != 0 {
		goto V
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	ag = be & 32
	ah = ag
	ai = int32(uint32(ag) >> 5)
W:
	L = ah
	A = ai
	s = K
	goto o
V:
	ah = e
	ai = 1
	goto W
p:
	ak = 0
	m.StepsLeft = b - 1
	bg = Fn4368(m, 2, s, ak, A)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		i = c
		j = L
		k = A
		l = s
		n = ak
		goto a
	}
	d = bg
	goto q
r:
	t = L
	goto s
t:
	B = 0
	bk = m.G1
	if bk == 2 {
		goto X
	}
	g = B
	O = B
	P = B
Y:
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	Q = B
aa:
	bz = m.G1
	al = 0
	if base.B2i32(bz == al)|base.B2i32(Q == al) != 0 {
		goto ab
	}
	h = P
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	R = O
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	C = g
	au = R
ag:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(Q == 1) != 0 {
		goto ah
	}
	av = C
ai:
	bH = m.G1
	if bH == 0 {
		goto aj
	}
d:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	bS = m.G1
	if bS == aB {
		i = c
		j = t
		k = d
		l = s
		n = aB
		goto a
	}
	u = aA
	goto u
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = bp
	O = br
	P = bq
	goto Y
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = az
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ay
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	aA = 0
	goto e
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Q = by
	goto aa
ab:
	m.StepsLeft = b - 1
	bA = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aw = g
		ax = O
		ay = P
		az = 0
		goto f
	}
	h = bA
	goto ac
ad:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(h))) = aV
	R = base.B2i32(g <= 0)
	goto ae
af:
	if R != 0 {
		goto d
	}
	S = 2
	am = 3
	an = int32(uint32(g) >> (uint(am) % 32))
	ao = an | int32(uint32(int32(uint32(g)>>(uint(S)%32))|g|an)>>(uint(S)%32))
	ap = 4
	aq = ao | int32(uint32(ao)>>(uint(ap)%32))
	ar = aq | int32(uint32(aq)>>8)
	as = int32(uint32(ar) >> 16)
	at = (ar|as)<<(uint(S)%32) + ap
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	C = at << (uint(am) % 32)
	au = as
	goto ag
ah:
	T = 1
	m.StepsLeft = b - 1
	bF = Fn5614(m, T, C)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == T {
		aw = C
		ax = au
		ay = h
		az = T
		goto f
	}
	av = bF
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	goto d
ak:
	aA = h
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	goto w
x:
	aC = 1
	m.StepsLeft = b - 1
	bV = Fn4366(m, d, c, aC)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aC {
		i = c
		j = t
		k = d
		l = u
		n = 2
		goto a
	}
	aD = bV
	goto y
z:
	aE = 68
	bY = *(*int32)(unsafe.Add(a, uint32(c+aE)))
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	D = base.B2i32(bZ&32 == 0)
	goto A
B:
	if D != 0 {
		F = D
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&65536 != 0 {
		goto al
	}
	aF = 96
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&65536 != 0 {
		goto an
	}
	aG = 96
ao:
	p = *(*int32)(unsafe.Add(a, uint32(aG+c)))
	*(*int32)(unsafe.Add(a, uint32(d+aF))) = p
	if p == 0 {
		F = p
		goto b
	}
	if p&3 != 0 {
		F = p
		goto b
	}
	E = p
	goto C
al:
	aF = 104
	goto am
an:
	aG = 104
	goto ao
D:
	m.StepsLeft = b - 1
	Fn5606(m, d, E)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = E
		k = d
		l = u
		n = 3
		goto a
	}
	goto E
F:
	aH = 90
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aH))))
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(b6)
	m.StepsLeft = b
	return d
G:
	aI = 2
	aJ = 0
	b8 = m.G1
	if b8 == aI {
		goto ap
	}
	y = c
	W = aI
	aK = aJ
aq:
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	X = aJ
as:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto at
	}
	G = base.B2i32(y != 10)
au:
	if G != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	Y = G
aA:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(X == 1) != 0 {
		goto aB
	}
aC:
	cw = m.G1
	if cw == 0 {
		goto aD
	}
aE:
	cG = m.G1
	if cG == 1 {
		i = c
		j = v
		k = w
		l = x
		n = 4
		goto a
	}
	goto H
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	y = cd
	W = ce
	aK = cf
	goto aq
g:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aQ
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aP
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	goto aE
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	X = cm
	goto as
at:
	G = aK
	goto au
av:
	aL = cn
	goto aw
ax:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(X == aM) != 0 {
		goto aF
	}
aG:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
	goto ay
aF:
	aN = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, aN)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aP = G
		aQ = aN
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	ct = Fn5080(m, y)
	a = m.M
	b = m.StepsLeft
	Y = ct
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5079(m, y, Y, W)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cv = m.G1
	if cv == aO {
		aP = Y
		aQ = aO
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	H = cJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, H, 25192509, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		i = H
		j = aa
		k = ab
		l = ac
		n = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = cO
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25192852, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = ad
		j = aS
		k = aT
		l = aU
		n = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4388(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, l, aY, aZ, a0, a1, a2, a3, d, ad, I int32
	var ae, af, x, a4, a5, a6, a7, a8, a9, ba, f, bb, ag, bc, bd, y int32
	var g, z, be, ah, ai, bf, bg, c, bh, bi, aj, ak, J, e, bj, al int32
	var K, am, an, ao, L, N, A, bk, bl, bm, bn, bo, bp, bq, br, B int32
	var bs, bt, bu, bv, bw, bx, by, bz, ap, O, bA, bB, aq, bC, bD, bE int32
	var bF, bG, bH, ar, bI, bJ, bK, bL, bM, as, at, bN, C, bO, au, av int32
	var P, Q, bP, aw, ax, R, D, bQ, v, bR, E, bS, bT, bU, bV, bW int32
	var S, bX, bY, bZ, h, T, U, b0, b1, b2, b3, b4, b5, b6, V, b7 int32
	var ay, b8, b9, i, ca, W, cb, X, az, aA, aB, aC, aD, aE, aF, aG int32
	var F, aH, cc, Y, cd, ce, aI, cf, cg, aJ, aK, aL, aM, ch, ci, cj int32
	var ck, cl, cm, Z, cn, co, cp, aN, cq, w, cr, cs, aO, ct, cu, j int32
	var cv, cw, G, cx, cy, cz, cA, cB, aP, aa, cC, aQ, aR, ab, H, ac int32
	var cD, cE, cF, cG, n, o, p, q, r, s, t, cH, cI, cJ, cK, cL int32
	var cM, u, cN, cO, cP int32
	var cQ, aS int64
	k = 0
	aT = m.G1
	if aT == 2 {
		goto k
	}
	d = l0
	ad = k
	I = k
	ae = k
	af = k
	x = k
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	f = k
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	y = ad
	g = ae
	z = af
p:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(f == ah) != 0 {
		goto q
	}
	c = y
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	J = I
	e = z
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	N = J
	A = x
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	C = N
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	av = C
z:
	P = av
	Q = A
d:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ax = P
B:
	R = ax
	D = Q
e:
	bQ = m.G1
	if bQ != 0 {
		goto C
	}
	v = c + 32
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	w = D
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	j = g
J:
	cv = m.G1
	if cv == 0 {
		goto K
	}
	G = v
L:
	cx = m.G1
	if cx == 0 {
		goto M
	}
N:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
b:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	H = d
	ac = j
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
c:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aY
	ad = a3
	I = aZ
	ae = a0
	af = a1
	x = a2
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
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	bd = *(*int32)(unsafe.Add(a, _consts[43]))
	y = bd
	g = ag
	z = int32(uint32(bc&65536) >> 16)
	goto p
q:
	ai = 0
	m.StepsLeft = b - 1
	bf = Fn4368(m, 2, y, z, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		n = d
		o = y
		p = I
		q = g
		r = z
		s = x
		t = ai
		goto a
	}
	c = bf
	goto r
s:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi | 8192
f:
	aj = 0
	ak = base.B2i32(d&3 != aj)
	J = ak
	e = ak | base.B2i32(d == aj)
	goto t
u:
	if e != 0 {
		P = J
		Q = x
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	K = base.B2i32(al&31 != 3)
	if K == 0 {
		goto V
	}
	L = al & 256
	if L != 0 {
		P = L
		Q = K
		goto d
	}
	N = L
	A = K
	goto v
V:
	am = 80
	an = c + am
	ao = d + am
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(an))) = cQ
	R = an
	D = ao
	goto e
w:
	bl = m.G1
	if bl == 2 {
		goto W
	}
	B = d
X:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	ap = 0
Z:
	if base.B2i32(bs == 0)|base.B2i32(ap == 0) != 0 {
		goto aa
	}
	aq = B
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 1
	bN = m.G1
	if bN == at {
		n = d
		o = c
		p = N
		q = g
		r = e
		s = A
		t = at
		goto a
	}
	C = as
	goto x
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	B = br
	goto X
ad:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ar
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ar
	as = 0
	goto g
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = bz
	goto Z
aa:
	O = 0
	m.StepsLeft = b - 1
	bA = Fn8361(m, B, 3988, O, O)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ad
	}
	aq = bA
	goto ab
ac:
	as = base.B2i32(aq == 0)
	goto g
y:
	au = base.B2i32(C == 0)
	if C == 0 {
		R = au
		D = A
		goto e
	}
	av = au
	goto z
A:
	aw = c + 80
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	ax = aw
	goto B
C:
	v = R
	goto D
E:
	E = 0
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	h = E
	T = E
	U = E
af:
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	V = E
ah:
	b7 = m.G1
	ay = 0
	if base.B2i32(b7 == ay)|base.B2i32(V == ay) != 0 {
		goto ai
	}
	i = U
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	W = T
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	F = h
	aH = W
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
	aI = F
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
h:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cq = m.G1
	if cq == 1 {
		n = d
		o = c
		p = v
		q = g
		r = e
		s = D
		t = 2
		goto a
	}
	w = aN
	goto F
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = bX
	T = bZ
	U = bY
	goto af
j:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aM
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	aN = 0
	goto i
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = b6
	goto ah
ai:
	m.StepsLeft = b - 1
	b8 = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aJ = h
		aK = T
		aL = U
		aM = 0
		goto j
	}
	i = b8
	goto aj
ak:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(i))) = aS
	W = base.B2i32(h <= 0)
	goto al
am:
	if W != 0 {
		goto h
	}
	X = 2
	az = 3
	aA = int32(uint32(h) >> (uint(az) % 32))
	aB = aA | int32(uint32(int32(uint32(h)>>(uint(X)%32))|h|aA)>>(uint(X)%32))
	aC = 4
	aD = aB | int32(uint32(aB)>>(uint(aC)%32))
	aE = aD | int32(uint32(aD)>>8)
	aF = int32(uint32(aE) >> 16)
	aG = (aE|aF)<<(uint(X)%32) + aC
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	F = aG << (uint(az) % 32)
	aH = aF
	goto an
ao:
	Y = 1
	m.StepsLeft = b - 1
	cd = Fn5614(m, Y, F)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == Y {
		aJ = F
		aK = aH
		aL = i
		aM = Y
		goto j
	}
	aI = cd
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	goto h
ar:
	aN = i
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto H
I:
	aO = 1
	m.StepsLeft = b - 1
	ct = Fn4366(m, c, g, aO)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aO {
		n = d
		o = c
		p = v
		q = g
		r = e
		s = w
		t = 3
		goto a
	}
	j = ct
	goto J
K:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	G = base.B2i32(cw&8223 != 8194)
	goto L
M:
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	if e != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = d
		o = c
		p = G
		q = j
		r = e
		s = w
		t = 4
		goto a
	}
	goto b
P:
	if j == 0 {
		goto as
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if cB&8220 != 0 {
		goto at
	}
	aQ = j
au:
	aR = aQ
av:
	ab = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ab
	H = ab
	ac = base.B2i32(ab == 0)
	goto Q
as:
	aR = 0
	goto av
at:
	aP = j
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cC&8220 != 0 {
		aP = aa
		goto aw
	}
	aQ = aa
	goto au
R:
	if ac != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5606(m, c, H)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = H
		o = c
		p = G
		q = ac
		r = e
		s = w
		t = 5
		goto a
	}
	goto c
U:
	m.StepsLeft = b
	return c
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, g, d int32
	var b, r, F, G, H, ay, az, aA, aB, aC, aD, aE, I, aF, aG, J int32
	var l, e, w, aH, aI, s, aJ, t, aK, K, u, aL, x, j, L, N int32
	var O, P, y, Q, R, S, z, T, U, aM, n, V, W, X, o, A int32
	var B, C, aN, Y, aO, aP, p, aQ, D, Z, aR, E, aS, aT, aa, f int32
	var aU, aV, ab, aW, aX, ac, v, aY, ad, aZ, a0, ae, a1, k, a2, a3 int32
	var a4, a5, a6, a7, a8, i, a9, ba, bb int32
	var af, ag, ah, ai, aj, ak, al int64
	q = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	g = l0
	d = l1
	b = l2
	r = l3
	F = q
	G = q
	H = q
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	I = q
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	l = F
	e = G
	w = H
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	A = r
	B = l
	C = w
k:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(I == Y) != 0 {
		goto l
	}
	p = B
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	D = A
	Z = p
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	ac = Z
q:
	v = ac
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
t:
	k = v
a:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = ar
	d = ax
	b = as
	r = at
	F = au
	G = av
	H = aw
	goto e
v:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = c
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = aE
	goto g
h:
	aG = m.G0
	J = aG + -64
	m.G0 = J
	l = -1
	e = J
	w = base.B2i32(0 <= r)
	goto i
j:
	if w != 0 {
		D = r
		Z = l
		goto o
	}
	if d == 0 {
		k = l
		goto a
	}
	if d&3 == 0 {
		j = d
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI == 0 {
		goto w
	}
	s = d + 1
	if s&3 == 0 {
		j = s
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		n = s
		goto c
	}
	t = d + 2
	if t&3 == 0 {
		j = t
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		n = t
		goto c
	}
	K = 3
	u = d + K
	if u&K == 0 {
		j = u
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aL == 0 {
		n = u
		goto c
	}
	x = d + 4
	if x&3 != 0 {
		n = x
		goto c
	}
	j = x
b:
	L = j - 5
	N = j - 4
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto x
	}
	S = P
	z = y
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = 1
	U = S + T
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aM != 0 {
		S = U
		z = z + T
		goto y
	}
	n = U
c:
	V = n - d
z:
	if 63 < uint32(V) {
		k = l
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	X = W + 1
	if 256 < X {
		goto A
	}
	o = X
B:
	if o < 0 {
		k = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = o
	A = g + 4096
	B = o
	C = W
	goto k
w:
	V = 0
	goto z
A:
	o = -2
	goto B
l:
	m.StepsLeft = c - 1
	aO = Fn4570(m, g, C, d, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	p = aO
	goto m
n:
	if 0 <= p {
		v = p
		goto r
	}
	k = p
	goto a
p:
	E = D<<4 + g
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		goto C
	}
D:
	ac = D
	goto q
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	al = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aa = 8
	f = *(*int32)(unsafe.Add(a, uint32(E+aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f+56))) = al
	*(*int64)(unsafe.Add(a, uint32(f+48))) = ak
	*(*int64)(unsafe.Add(a, uint32(f+40))) = aj
	*(*int64)(unsafe.Add(a, uint32(f+32))) = ai
	*(*int64)(unsafe.Add(a, uint32(f+24))) = ah
	*(*int64)(unsafe.Add(a, uint32(f+16))) = ag
	ab = f + aa
	*(*int64)(unsafe.Add(a, uint32(ab))) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	goto D
s:
	ad = v<<4 + g
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+71))))
	if aZ&1 == 0 {
		k = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	ae = a0 + 68
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1 | 16777216
	goto t
u:
	m.G0 = e - -64
	m.StepsLeft = c
	return k
}
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aO, aP, aQ, aR, aS, j, aT, aU, aV, aW, aX, I, J, s, ak int32
	var al, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6, K, am, an, e, c int32
	var L, k, a7, ao, a8, ap, t, a9, aq, ba, l, bb, f, bc, bd, ar int32
	var be, bf, N, O, bg, as, bh, bi, P, bj, at, bk, bl, au, av, bm int32
	var bn, Q, R, bo, S, bp, bq, br, bs, bt, u, bu, bv, bw, bx, n int32
	var v, T, U, by, bz, bA, bB, bC, bD, bE, w, bF, aw, bG, bH, g int32
	var bI, x, bJ, ax, ay, V, bK, bL, az, bM, W, bN, X, bO, bP, bQ int32
	var Y, Z, aa, ab, bR, bS, bT, bU, bV, bW, y, bX, bY, bZ, ac, aA int32
	var b0, ad, b1, d, b2, z, b3, b4, b5, b6, b7, b8, A, b9, ca, cb int32
	var cc, B, ae, af, ag, cd, ce, cf, cg, ch, ci, cj, ck, aB, aC, cl int32
	var cm, aD, cn, co, cp, cq, cr, cs, ct, C, cu, cv, cw, aE, cx, D int32
	var cy, cz, E, cA, cB, cC, F, cD, cE, cF, cG, aF, cH, cI, cJ, cK int32
	var cL, aG, cM, cN, ah, aH, cO, cP, cQ, cR, cS, cT, cU, aI, cV, cW int32
	var G, aJ, aK, aL, cX, ai, aj, cY, aM, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aN, c7, c8, c9, da, db, i, dc, o, p, q, dd, de, df, dg int32
	var dh, di, r, dj, dk, dl int32
	H = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	I = l0
	J = l1
	s = l2
	ak = H
	al = H
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	h = H
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	e = I
	c = J
	L = ak
	k = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	t = L
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	l = t
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	O = l
s:
	bg = m.G1
	as = 0
	if base.B2i32(bg == as)|base.B2i32(h == as) != 0 {
		goto t
	}
	P = O
u:
	bj = m.G1
	if bj == 0 {
		i = P
		goto b
	}
	at = P
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	R = at
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ad = R
z:
	b1 = m.G1
	if b1 == 0 {
		i = ad
		goto b
	}
	d = ad
a:
	b2 = m.G1
	if b2 != 0 {
		goto A
	}
	z = k + 12
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	D = z
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	E = d
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	F = E
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
J:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	i = F
b:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = aT
	J = aX
	s = aU
	ak = aV
	al = aW
	goto i
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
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
	h = a4
	goto k
l:
	a6 = m.G0
	K = a6 - 16
	m.G0 = K
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = an
	e = am
	c = an
	L = base.B2i32(am&1 == 0)
	k = K
	goto m
n:
	if L != 0 {
		goto d
	}
	if c&1 == 0 {
		goto d
	}
	ao = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a8&ao != 0 {
		goto d
	}
	if c < e {
		i = ao
		goto b
	}
	if e < c {
		goto O
	}
	ap = 0
P:
	i = ap
	goto b
d:
	t = base.B2i32(e == 0)
	goto o
O:
	ap = -1
	goto P
p:
	if t != 0 {
		d = t
		goto a
	}
	aq = e & 3
	if aq != 0 {
		d = aq
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ba&31 - 4
	goto q
r:
	switch l {
	case 0:
		at = l
		goto v
	case 1:
	default:
		d = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	if f != bc {
		d = f
		goto a
	}
	if c == 0 {
		d = f
		goto a
	}
	if c&3 != 0 {
		d = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 5 {
		d = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = base.B2i32(ar != f)
	if ar != f {
		d = be
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	N = bf & 4
	if N != 0 {
		d = N
		goto a
	}
	O = N
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn9617(m, e, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = c
		p = O
		q = 0
		goto c
	}
	P = bh
	goto u
w:
	bl = base.B2i32(c == 0)
	if c == 0 {
		d = bl
		goto a
	}
	au = c & 3
	if au != 0 {
		d = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = base.B2i32(av&31 != 4)
	if av&31 != 4 {
		d = bm
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	Q = bn & 2
	if Q != 0 {
		d = Q
		goto a
	}
	R = Q
	goto x
y:
	S = 0
	bp = m.G1
	if bp == 2 {
		goto Q
	}
	n = e
	v = c
	T = S
	U = S
R:
	by = m.G1
	if by == 2 {
		goto S
	}
	w = S
T:
	bF = m.G1
	aw = 0
	if base.B2i32(bF == aw)|base.B2i32(w == aw) != 0 {
		goto U
	}
	g = T
V:
	bI = m.G1
	if bI != 0 {
		goto W
	}
	x = base.B2i32(g == 2)
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	V = n
Z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(w == 1) != 0 {
		goto aa
	}
	W = V
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	X = W
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(w == 2) != 0 {
		goto ae
	}
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	b0 = m.G1
	if b0 == aA {
		o = c
		p = R
		q = aA
		goto c
	}
	ad = ac
	goto z
Q:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = bu
	v = bx
	T = bv
	U = bw
	goto R
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	ac = 0
	goto e
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	w = bE
	goto T
U:
	m.StepsLeft = b - 1
	bG = Fn7406(m, n, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Y = n
		Z = T
		aa = U
		ab = 0
		goto f
	}
	g = bG
	goto V
W:
	x = U
	goto X
Y:
	if x != 0 {
		X = n
		goto ad
	}
	ax = 0
	ay = base.B2i32(g&1 == ax)
	if ay != ax {
		V = ay
		goto Z
	}
	ac = g >> 1
	goto e
aa:
	m.StepsLeft = b - 1
	bL = Fn7407(m, g)
	a = m.M
	b = m.StepsLeft
	az = 1
	bM = m.G1
	if bM == az {
		Y = V
		Z = g
		aa = x
		ab = az
		goto f
	}
	W = bL
	goto ab
ac:
	ac = W
	goto e
ae:
	m.StepsLeft = b - 1
	Fn4456(m, X, v, 25239892)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Y = X
		Z = g
		aa = x
		ab = 2
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = c
	goto B
C:
	b4 = m.G1
	if b4 == 2 {
		goto ah
	}
	B = e
	ae = 135
	af = 1
	ag = z
ai:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto aj
	}
	aB = 0
ak:
	if base.B2i32(cd == 0)|base.B2i32(aB == 0) != 0 {
		goto al
	}
	aD = B
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		o = z
		p = d
		q = 2
		goto c
	}
	D = aE
	goto D
ah:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = b9
	ae = ca
	af = cb
	ag = cc
	goto ai
ao:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aE = 0
	goto g
aj:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aB = ck
	goto ak
al:
	aC = 1
	m.StepsLeft = b - 1
	cl = Fn10867(m, B, ae, af, ag, aC)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aC {
		goto ao
	}
	aD = cl
	goto am
an:
	aE = aD
	goto g
E:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = cz
	goto F
G:
	m.StepsLeft = b - 1
	cB = Fn4189(m, D, e, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		o = D
		p = E
		q = 3
		goto c
	}
	F = cB
	goto H
I:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if cF == 0 {
		i = F
		goto b
	}
	goto J
K:
	aF = 0
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	ah = s
	aH = aF
aq:
	cO = m.G1
	if cO == 2 {
		goto ar
	}
	aI = aF
as:
	cV = m.G1
	if cV == 0 {
		goto at
	}
	ai = ah
	aj = aH
au:
	cY = m.G1
	aM = 0
	if base.B2i32(cY == aM)|base.B2i32(aI == aM) != 0 {
		goto av
	}
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
ay:
	da = m.G1
	if da == 1 {
		o = D
		p = F
		q = 4
		goto c
	}
	goto L
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aG)))
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ah = cM
	aH = cN
	goto aq
az:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ai
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto ay
ar:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aI = cU
	goto as
at:
	cW = m.G0
	G = cW - 16
	m.G0 = G
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+28))))
	if aJ&1 != 0 {
		goto aA
	}
	aK = 25234297
aB:
	*(*int32)(unsafe.Add(a, uint32(G))) = aK
	if aJ&2 != 0 {
		goto aC
	}
	aL = 25404065
aD:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = cX
	aj = G
	goto au
aA:
	aK = 25171663
	goto aB
aC:
	aL = 25169781
	goto aD
av:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25289690, aj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = k + 16
	m.StepsLeft = b
	return i
}
func Fn4778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cp = Fn3964(m, aS, d)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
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
	cI = Fn5582(m, ag)
	a = m.M
	b = m.StepsLeft
	a7 = cI
an:
	m.StepsLeft = b - 1
	Fn5707(m, a7, c)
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
	cM = *(*int32)(unsafe.Add(a, _consts[47]))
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
	m.StepsLeft = b - 1
	af = Fn11093(m)
	a = m.M
	b = m.StepsLeft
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
	cH = *(*int32)(unsafe.Add(a, _consts[48]))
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
	c3 = Fn10642(m, G, ah, 2)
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
	dh = *(*int32)(unsafe.Add(a, _consts[49]))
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
	dy = Fn10642(m, I, ai, 2)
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
	dM = *(*int32)(unsafe.Add(a, _consts[50]))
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
	d3 = Fn10642(m, J, ak, 2)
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
	B = 2323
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
	eE = Fn8050(m, B, ao, bu, -1)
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
	bv = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bv
	au = C + 8
	av = bv
	goto a3
a4:
	m.StepsLeft = b - 1
	eI = Fn11041(m, 5019, au, at, av)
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
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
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
	eZ = Fn5582(m, az)
	a = m.M
	b = m.StepsLeft
	bH = eZ
bc:
	m.StepsLeft = b - 1
	Fn5707(m, bH, c)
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
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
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
	eY = *(*int32)(unsafe.Add(a, _consts[48]))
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
	fo = Fn10867(m, aF, aG, aH, aI, bL)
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
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, f, g int32
	var S, ao, ap, aq, ar, bu, bv, bw, bx, by, bz, bA, l, bB, bC, d int32
	var h, bD, T, as, at, au, av, bE, bF, aw, bG, U, i, c, V, G int32
	var W, bH, ax, bI, bJ, j, bK, bL, ay, bM, bN, bO, bP, bQ, az, bR int32
	var bS, H, aA, bT, bU, X, bV, bW, bX, bY, bZ, b0, b1, b2, aB, b3 int32
	var b4, aC, b5, b6, b7, b8, b9, ca, cb, aD, cc, cd, ce, aE, aF, cf int32
	var r, cg, aG, Y, ch, ci, cj, Z, ck, cl, cm, aa, I, cn, co, s int32
	var cp, t, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, u, aH, aI, aJ int32
	var cz, cA, cB, cC, cD, cE, cF, aK, cG, cH, aL, aM, aN, aO, cI, aP int32
	var aQ, aR, cJ, cK, cL, ab, aS, ac, ad, ae, aT, aU, af, cM, aV, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, K, cV, cW, cX, aW, cY, ag, cZ, c0 int32
	var c1, ah, ai, c2, v, c3, c4, c5, c6, c7, n, c8, c9, da, db, dc int32
	var dd, o, w, aX, aY, aZ, a0, de, df, dg, dh, di, dj, dk, aj, dl int32
	var a1, a2, ak, a3, L, a4, x, dm, dn, do, N, dp, dq, dr, O, ds int32
	var dt, P, du, a5, a6, dv, dw, a7, dx, a8, a9, dy, ba, dz, dA, dB int32
	var bb, Q, dC, dD, bc, bd, dE, dF, dG, dH, dI, dJ, p, dK, dL, dM int32
	var dN, be, y, bf, dO, dP, al, dQ, bg, am, an, bh, dR, z, dS, dT int32
	var R, dU, dV, dW, dX, dY, A, B, C, D, E, F, dZ, d0, d1, d2 int32
	var d3, d4, k, d5, d6, d7 int32
	_ = dv
	q = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	f = l0
	g = l1
	S = l2
	ao = q
	ap = q
	aq = q
	ar = q
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	l = q
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	i = S
	c = ao
	V = ap
	G = aq
	W = ar
m:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(l == ax) != 0 {
		goto n
	}
	j = V
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
q:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	r = G
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	Y = j
u:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	Z = f
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	aa = Z
	I = Y
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	s = i
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
	ag = aa
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	ah = ag
	ai = g
E:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	be = s
	y = I
	bf = W
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bn
	g = bt
	S = bo
	ao = bp
	ap = bq
	aq = br
	ar = bs
	goto i
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = F
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = W
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 28
	m.StepsLeft = b
	return 0
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	l = bA
	goto k
l:
	bC = m.G0
	d = bC - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	as = 12
	at = *(*int32)(unsafe.Add(a, uint32(h+as)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h+28)))
	av = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(av+44)))
	bF = *(*int32)(unsafe.Add(a, uint32(au+as)))
	aw = base.B2i32(bE != bF)
	if aw == T {
		goto J
	}
	U = T
K:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	i = h
	c = d
	V = U
	G = aw
	W = at
	goto m
J:
	bG = *(*int32)(unsafe.Add(a, uint32(av+48)))
	U = bG
	goto K
n:
	m.StepsLeft = b - 1
	bI = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		A = f
		B = g
		C = i
		D = V
		E = G
		F = 0
		goto a
	}
	j = bI
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	goto q
r:
	ay = 0
	bM = m.G1
	if bM == 2 {
		goto L
	}
	H = j
	aA = ay
M:
	bT = m.G0
	bU = m.G1
	if bU != 0 {
		goto N
	}
	X = bT
O:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto P
	}
	aB = ay
Q:
	if base.B2i32(bV == 0)|base.B2i32(aB == 0) != 0 {
		goto R
	}
	aC = H
S:
	b5 = m.G1
	if b5 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	cf = m.G1
	if cf == aF {
		A = f
		B = g
		C = i
		D = j
		E = G
		F = aF
		goto a
	}
	r = aE
	goto s
U:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = H
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	aE = 0
	goto e
L:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	H = bR
	aA = bS
	goto M
N:
	X = aA
	goto O
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = b2
	goto Q
R:
	m.StepsLeft = b - 1
	b3 = Fn12360(m, H)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto U
	}
	aC = b3
	goto S
T:
	m.G0 = X
	aE = aC
	goto e
t:
	if r != 0 {
		aa = f
		I = j
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aG = i + 12
	*(*int32)(unsafe.Add(a, uint32(aG))) = c
	Y = aG
	goto u
v:
	m.StepsLeft = b - 1
	ci = m.T0[f].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		A = f
		B = g
		C = i
		D = Y
		E = r
		F = 2
		goto a
	}
	Z = ci
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = i
	y = cl
	bf = cm
	goto H
z:
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = co
	goto A
B:
	t = 0
	cq = m.G1
	if cq == 2 {
		goto V
	}
	u = s
	aH = t
	aI = t
	aJ = t
W:
	cz = m.G1
	if cz == 2 {
		goto X
	}
	aK = t
Y:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto Z
	}
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(u+aL)))
	aN = 16
	aO = aM + aN
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(u+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+aN)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ+aL)))
	if cJ == cK {
		goto aa
	}
	ab = aP
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(aM+20)))
	ac = cI
	ad = aS
	ae = ab
	aT = base.B2i32(ab == aS)
ac:
	if aT != 0 {
		goto ad
	}
	aU = 1
ae:
	af = 0
	cM = m.G1
	if base.B2i32(cM == af)|base.B2i32(aK == af) != 0 {
		goto af
	}
	aV = af
ag:
	if aV != 0 {
		goto ah
	}
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		A = aa
		B = g
		C = s
		D = I
		E = r
		F = 3
		goto a
	}
	ag = aW
	goto C
V:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = cv
	aH = cy
	aI = cw
	aJ = cx
	goto W
ak:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aW = 0
	goto f
X:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aK = cF
	goto Y
Z:
	ac = aH
	ad = aI
	ae = aJ
	aT = t
	goto ac
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(aR+48)))
	ab = cL
	goto ab
ad:
	aU = cG
	goto ae
af:
	aV = aU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn11444(m, u, ad, ae)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ak
	}
	goto ai
aj:
	aW = ac
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = c1
	ai = c0
	goto E
F:
	v = 0
	c3 = m.G1
	if c3 == 2 {
		goto al
	}
	o = ah
	w = ai
	aX = v
	aY = v
	aZ = v
	a0 = v
am:
	de = m.G1
	if de == 2 {
		goto an
	}
	aj = v
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	ak = aX
	a3 = aZ
	L = a0
aq:
	a4 = aY
	x = a3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm == 0 {
		goto as
	}
	N = a4
at:
	dp = m.G1
	if dp == 0 {
		goto au
	}
	O = N
av:
	ds = m.G1
	if ds == 0 {
		goto aw
	}
	P = O
ax:
	du = m.G1
	a5 = 0
	if base.B2i32(du == a5)|base.B2i32(aj == a5) != 0 {
		goto ay
	}
az:
	a7 = P
aA:
	dx = m.G1
	if dx == 0 {
		goto aB
	}
	a9 = a7
aC:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aj == 1) != 0 {
		goto aD
	}
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	bb = x
aG:
	Q = bb
aH:
	dC = m.G1
	if dC == 0 {
		goto aI
	}
c:
	dN = m.G1
	if dN == 1 {
		A = ah
		B = ai
		C = s
		D = I
		E = r
		F = 4
		goto a
	}
	goto G
al:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	da = *(*int32)(unsafe.Add(a, uint32(n)+8))
	db = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = c8
	w = c9
	aX = dd
	aY = da
	aZ = db
	a0 = dc
	goto am
g:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bd
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ak
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	goto c
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aj = dk
	goto ao
ap:
	a1 = o + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == w {
		goto c
	}
	ak = o + 20
	a3 = a2
	L = a1
	goto aq
as:
	dn = *(*int32)(unsafe.Add(a, uint32(x+16)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	N = base.B2i32(do&2147418113 == 1431633921)
	goto at
au:
	if N != 0 {
		a9 = N
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	O = base.B2i32(dq&(dr^-1) == 0)
	goto av
aw:
	if O != 0 {
		a7 = O
		goto aA
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o+28)))
	P = dt
	goto ax
ay:
	a6 = 0
	m.StepsLeft = b - 1
	dv = Fn10030(m, P, a6)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bc = P
		bd = a6
		goto g
	}
	goto az
aB:
	a8 = x + 28
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	Q = a8
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn11044(m)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dz = m.G1
	if dz == ba {
		bc = a9
		bd = ba
		goto g
	}
	goto aE
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = dB
	goto aG
aI:
	dD = base.B2i32(w != Q)
	if w != Q {
		a4 = dD
		x = Q
		goto ar
	}
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(be+12))) = bf
	dP = m.G0
	al = dP - 16
	m.G0 = al
	if y == 0 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if dQ != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn12692(m, y)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = al + 16
	dV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dV != 0 {
		goto aK
	}
aL:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return dY
aJ:
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	if bg == 0 {
		goto aM
	}
	z = bg
aN:
	if z == 0 {
		R = z
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, _consts[48]))
	if dS != 0 {
		R = z
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5700(m, dT, y)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dU = Fn5582(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, dU, y)
	a = m.M
	b = m.StepsLeft
	goto d
aM:
	m.StepsLeft = b - 1
	am = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	an = 0
	if am == an {
		R = an
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bh == 0 {
		R = an
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	z = dR
	goto aN
aK:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	goto aL
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, e, l int32
	var k, f, n, X, Y, aI, aJ, aK, aL, aM, aN, aO, o, aP, aQ, Z int32
	var aa, p, y, J, aR, q, aS, ab, aT, g, K, c, ac, aU, aV, L int32
	var ad, aW, N, r, ae, aX, af, z, s, A, aY, O, P, Q, R, aZ int32
	var ag, a0, a1, ah, d, B, a2, ai, t, aj, a3, a4, a5, ak, al, a6 int32
	var am, a7, an, a8, u, i, a9, ba, v, ao, bb, bc, ap, bd, S, be int32
	var T, bf, bg, bh, aq, w, C, bi, U, D, V, bj, bk, bl, bm, bn int32
	var bo, bp, ar, bq, br, W, E, bs, bt, bu, bv, bw, bx, by, as, bz int32
	var bA, at, bB, au, bC, bD, bE, bF, bG, bH, bI, bJ, av, bK, bL, bM int32
	var bN, bO, F, G, H, I, bP, bQ, bR, bS, bT, bU, j, bV, bW, bX int32
	var bY, bZ int64
	x = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	e = l0
	l = l1
	k = l2
	f = l3
	n = l4
	X = x
	Y = x
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	o = x
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	p = X
	y = Y
	J = x
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	g = n
	K = l5
	c = y
	ac = J
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	N = f
	r = K
	ae = ac
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	Q = N
	R = g
q:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(o == ag) != 0 {
		goto r
	}
	ah = Q
s:
	d = ah
	B = R
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	u = d
	i = B
b:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto v
	}
	v = base.B2i32(u == 0)
w:
	if v != 0 {
		goto x
	}
	ao = 1
y:
	if ao != 0 {
		goto z
	}
	T = v
A:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aq = T
C:
	w = aq
	C = i
c:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	U = w
	D = C
	V = c
d:
	bj = m.G1
	if bj == 0 {
		goto E
	}
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e = aB
	l = aC
	k = aD
	f = aE
	n = aF
	X = aH
	Y = aG
	goto g
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	o = aO
	goto i
j:
	aQ = m.G0
	Z = aQ - 16
	m.G0 = Z
	aa = n + 7
	p = Z
	y = aa
	J = base.B2i32(519 < uint32(aa))
	goto k
l:
	if J != 0 {
		U = f
		D = n
		V = y
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[54]))))
	aS = base.B2i32(5 <= uint32(q))
	if 5 <= uint32(q) {
		U = f
		D = n
		V = q
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	g = ab
	K = aT & 64
	c = q
	ac = aS
	goto m
n:
	if K != 0 {
		u = f
		i = g
		goto b
	}
	if f == 0 {
		u = f
		i = g
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aV != 0 {
		u = f
		i = g
		goto b
	}
	L = c*88 + e
	ad = *(*int32)(unsafe.Add(a, uint32(L+60)))
	aW = *(*int32)(unsafe.Add(a, uint32(L - -64)))
	N = ad
	r = L + 24
	ae = base.B2i32(uint32(ad) < uint32(aW))
	goto o
p:
	if ae == 0 {
		goto J
	}
	s = N
K:
	*(*int32)(unsafe.Add(a, uint32(r+36))) = s + g
	A = r + 16
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	if s != 0 {
		d = s
		B = A
		goto t
	}
	O = s
	P = A
e:
	Q = O
	R = P
	goto q
J:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+1400))))
	if af != 0 {
		O = af
		P = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if z == 0 {
		O = z
		P = g
		goto e
	}
	bY = *(*int64)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(r+40))) = bY
	s = z
	goto K
r:
	m.StepsLeft = b - 1
	a0 = Fn5857(m, e, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		F = Q
		G = R
		H = c
		I = 0
		goto a
	}
	ah = a0
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l
	if k&256 == ai {
		w = d
		C = B
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aj = t + 28
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a4 = a3 | 16
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a4)
	bZ = *(*int64)(unsafe.Add(a, uint32(t+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ak = base.I32_wrap_i64(int64(uint64(bZ*base.I64_extend_i32_u(d-a5)) >> 48))
	al = t + int32(uint32(ak)>>3)&8188 + 1340
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(a6) | int64(am<<(uint(ak)%32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t+36)))
	an = a7 + 512
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + am
	w = d
	C = B
	goto c
v:
	v = u
	goto w
x:
	ao = a9
	goto y
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(o == 1) != 0 {
		goto L
	}
	S = v
M:
	be = m.G1
	if be == 0 {
		w = S
		C = i
		goto c
	}
	T = S
	goto A
L:
	m.StepsLeft = b - 1
	bc = Fn5859(m, l, k, e, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bd = m.G1
	if bd == ap {
		F = v
		G = i
		H = c
		I = ap
		goto a
	}
	S = bc
	goto M
B:
	m.StepsLeft = b - 1
	bg = Fn5860(m, l, k, e, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		F = T
		G = i
		H = c
		I = 2
		goto a
	}
	aq = bg
	goto C
D:
	m.G0 = p + 16
	m.StepsLeft = b
	return w
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	goto F
G:
	bl = m.G1
	if bl == 2 {
		goto N
	}
	W = 25349737
	E = p
O:
	bs = m.G1
	if bs == 2 {
		goto P
	}
	as = 0
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
S:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(as == au) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
W:
	bN = m.G1
	if bN == 1 {
		F = U
		G = D
		H = V
		I = 3
		goto a
	}
	goto H
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	br = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	W = bq
	E = br
	goto O
X:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = E
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto W
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	as = by
	goto Q
R:
	bA = m.G0
	at = bA - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = E
	goto S
T:
	m.StepsLeft = b - 1
	Fn5064(m, W, E)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5729(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a7, a8, a9, ba, bb, l, bc, bd, be, bf, g, ab, ac, ad, bg int32
	var bh, bi, bj, bk, bl, bm, n, bn, bo, I, ae, af, bp, ag, ah, bq int32
	var ai, br, bs, o, d, i, bt, p, bu, aj, j, bv, bw, bx, by, bz int32
	var q, bA, bB, bC, bD, r, ak, al, am, bE, bF, bG, bH, bI, bJ, bK int32
	var an, bL, bM, J, ao, ap, aq, ar, as, bN, s, bO, at, t, au, u int32
	var bP, av, bQ, aw, ax, ay, az, aA, bR, K, L, bS, aB, N, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, v, b1, b2, b3, b4, aC, b5, b6, b7, b8 int32
	var w, b9, aD, e, h, c, O, x, aE, P, aF, y, aG, z, aH, A int32
	var aI, aJ, aK, B, C, Q, ca, R, D, cb, cc, aL, cd, S, E, ce int32
	var T, aM, U, aN, aO, aP, aQ, V, cf, cg, ch, f, ci, aR, cj, ck int32
	var W, cl, aS, cm, cn, aT, co, cp, cq, cr, cs, aU, ct, cu, X, F int32
	var cv, cw, cx, cy, cz, cA, cB, aV, cC, cD, aW, cE, aX, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, aY, cN, cO, cP, aZ, cQ, cR, a0, cS, a1, cT int32
	var cU, cV, cW, cX, a2, cY, cZ, Y, G, c0, c1, c2, c3, c4, c5, c6 int32
	var a3, c7, c8, a4, c9, a5, da, db, dc, dd, de, df, dg, dh, a6, di int32
	var dj, dk, dl, dm, Z, aa, dn, do, dp, dq, dr, ds, H, dt, du, dv int32
	_ = cf
	k = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	g = l0
	ab = k
	ac = k
	ad = k
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	n = k
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	o = ab
	d = ac
	i = ad
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	p = o
r:
	bu = m.G1
	aj = 0
	if base.B2i32(bu == aj)|base.B2i32(n == aj) != 0 {
		goto s
	}
t:
	aC = p
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	w = aC
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	a0 = w
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	m.StepsLeft = b
	return
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = bc
	ab = bf
	ac = bd
	ad = be
	goto l
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aa
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	m.StepsLeft = b
	return
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	n = bm
	goto n
o:
	bo = m.G0
	I = 16
	ae = bo - I
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, _consts[53]))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bp + I
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bq = ah & 65519
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bq)
	if ah&I != 0 {
		goto G
	}
H:
	bs = *(*int32)(unsafe.Add(a, _consts[46]))
	o = bs
	d = af
	i = ae
	goto p
G:
	ai = af + 608
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = br - 1
	goto H
q:
	if o != 0 {
		aC = o
		goto u
	}
	p = i + 12
	goto r
s:
	j = 0
	bv = m.G1
	if bv == 2 {
		goto I
	}
	r = p
	ak = j
	al = j
	am = j
J:
	bE = m.G1
	if bE == 2 {
		goto K
	}
	an = j
L:
	bL = m.G1
	if bL == 0 {
		goto M
	}
	at = j
	t = ak
	au = al
	u = am
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	L = au
P:
	bS = m.G1
	aB = 0
	if base.B2i32(bS == aB)|base.B2i32(an == aB) != 0 {
		goto Q
	}
c:
	bU = m.G1
	if bU == 0 {
		goto R
	}
d:
	b4 = m.G1
	if b4 == 1 {
		Z = p
		aa = 0
		goto b
	}
	goto t
I:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bA
	ak = bD
	al = bB
	am = bC
	goto J
S:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	goto d
K:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	an = bK
	goto L
M:
	bM = m.G0
	J = bM - 16
	m.G0 = J
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	if ap != 0 {
		s = ap
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if as == ar {
		s = ar
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	s = bN
e:
	bO = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	at = base.B2i32(s != bO)
	t = J
	au = s
	u = ao
	goto N
O:
	if at == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	if ax != 0 {
		K = ax
		goto f
	}
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		K = az
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	K = bR
f:
	L = K
	goto P
T:
	av = u + 48
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	goto c
Q:
	N = 0
	m.StepsLeft = b - 1
	Fn11437(m, L, u, N, N, r)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto S
	}
	goto c
R:
	m.G0 = t + 16
	goto d
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b6+1404))) = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+612)))
	w = base.B2i32(b8 != -1)
	goto w
x:
	if w == 0 {
		goto U
	}
V:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(d+584)))
	cb = *(*int32)(unsafe.Add(a, uint32(d+588)))
	if D != cb {
		goto W
	}
	aL = d + 580
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if D != 0 {
		goto X
	}
	S = 16
Y:
	m.StepsLeft = b - 1
	E = Fn12695(m, cd, S*12)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		a0 = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d+588))) = S
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	ce = *(*int32)(unsafe.Add(a, uint32(d+584)))
	T = ce
	aM = E
Z:
	U = aM + T*12
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(d+584))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = g - 328
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(R+524)))
	if aN != 0 {
		goto aa
	}
	V = 5
ab:
	*(*int32)(unsafe.Add(a, uint32(R+472))) = V
	cf = 28501712
	cg = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = V + cg
	ch = *(*int32)(unsafe.Add(a, _consts[46]))
	if ch == 0 {
		goto ac
	}
ad:
	m.G0 = i + 16
	m.StepsLeft = b
	return
U:
	aD = 0
	e = 2811
	h = 3
	c = -256
	O = aD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if x != 0 {
		goto af
	}
	aE = e
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = aE
	P = O << 3
	if e != x {
		goto ah
	}
	aF = 0
ai:
	if aF == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if y != 0 {
		goto ak
	}
	aG = e
al:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = aG
	if y == 0 {
		goto g
	}
	if e == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if z != 0 {
		goto am
	}
	aH = e
an:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = aH
	if z == 0 {
		goto h
	}
	if e == z {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if A != 0 {
		goto ao
	}
	aI = e
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = aI
	if A == 0 {
		goto i
	}
	if e == A {
		goto i
	}
	aJ = 4
	aK = c + 32
	if aK != 0 {
		h = h + aJ
		c = aK
		O = O + aJ
		goto ae
	}
	Q = -1
aq:
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ca+612))) = Q
	if Q == -1 {
		goto y
	}
	goto V
a:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = aD
	Q = B
	goto aq
g:
	B = h - 2
	C = P + 28514380
	goto a
h:
	B = h - 1
	C = P + 28514388
	goto a
i:
	B = h
	C = c + 28514652
	goto a
af:
	aE = x
	goto ag
ah:
	aF = x
	goto ai
aj:
	B = h - 3
	C = P + 28514372
	goto a
ak:
	aG = y
	goto al
am:
	aH = z
	goto an
ao:
	aI = A
	goto ap
W:
	cc = *(*int32)(unsafe.Add(a, uint32(d+580)))
	T = D
	aM = cc
	goto Z
X:
	S = D << 1
	goto Y
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = 5
	if uint32(aP) < uint32(aO) {
		goto ar
	}
	aQ = aP
as:
	V = aQ
	goto ab
ar:
	aQ = aO
	goto as
ac:
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	ci = *(*int32)(unsafe.Add(a, uint32(f+184)))
	aR = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if ci != aR {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+188)))
	ck = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cj != ck {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10052(m, f, aR)
	a = m.M
	b = m.StepsLeft
j:
	W = f + 48
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = cl - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aS
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if cm == 0 {
		goto at
	}
au:
	goto ad
at:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto au
z:
	aT = 0
	co = m.G1
	if co == 2 {
		goto av
	}
	X = 25327444
	F = aT
aw:
	cv = m.G1
	if cv == 2 {
		goto ax
	}
	aV = aT
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
aA:
	cE = m.G1
	aX = 0
	if base.B2i32(cE == aX)|base.B2i32(aV == aX) != 0 {
		goto aB
	}
aC:
	cG = m.G1
	if cG == 0 {
		goto aD
	}
aE:
	aZ = 1
	cQ = m.G1
	if cQ == aZ {
		Z = w
		aa = aZ
		goto b
	}
	goto A
av:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aU)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	X = ct
	F = cu
	goto aw
aF:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = X
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = F
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	goto aE
ax:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aV = cB
	goto ay
az:
	cD = m.G0
	aW = cD - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = F
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5064(m, X, F)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aF
	}
	goto aC
aD:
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
D:
	a1 = 0
	cT = m.G1
	if cT == 2 {
		goto aG
	}
	Y = 25167539
	G = a1
aH:
	c0 = m.G1
	if c0 == 2 {
		goto aI
	}
	a3 = a1
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
aL:
	c9 = m.G1
	a5 = 0
	if base.B2i32(c9 == a5)|base.B2i32(a3 == a5) != 0 {
		goto aM
	}
aN:
	db = m.G1
	if db == 0 {
		goto aO
	}
aP:
	dl = m.G1
	if dl == 1 {
		Z = a0
		aa = 2
		goto b
	}
	goto E
aG:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(a2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Y = cY
	G = cZ
	goto aH
aQ:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = G
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto aP
aI:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a3 = c6
	goto aJ
aK:
	c8 = m.G0
	a4 = c8 - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = G
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5064(m, Y, G)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cm, cn, co, cp, cq, c, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, a9, l, n, ba, x, y, o, V, p, q, cB, cC, cD, cE, cF int32
	var cG, cH, r, cI, cJ, W, X, s, cK, bb, ay, cL, cM, cN, cO, cP int32
	var bc, cQ, cR, Y, bd, cS, cT, cU, cV, cW, cX, cY, be, cZ, bf, i int32
	var bg, c0, c1, c2, bh, c3, c4, az, c5, bi, c6, c7, c8, c9, da, db int32
	var dc, bj, dd, de, df, bk, dg, aA, dh, aB, di, dj, dk, dl, dm, bl int32
	var dn, do, aC, bm, dp, aD, dq, dr, ds, dt, du, dv, dw, dx, bn, dy int32
	var dz, aE, dA, bo, dB, dC, aF, dD, dE, dF, dG, dH, dI, bp, dJ, dK int32
	var dL, bq, br, dM, z, dN, dO, Z, dP, aa, dQ, A, dR, dS, dT, dU int32
	var dV, ab, dW, dX, dY, dZ, ac, bs, bt, bu, d0, d1, d2, d3, d4, d5 int32
	var d6, bv, d7, d8, aG, bw, bx, by, bz, bA, d9, ad, ea, bB, ae, bC int32
	var af, eb, bD, ec, bE, bF, bG, bH, bI, ed, aH, aI, ee, bJ, aJ, ef int32
	var eg, eh, ei, ej, ek, el, em, ag, en, eo, ep, eq, bK, er, bL, bM int32
	var ah, ai, aK, aL, es, aM, bN, B, t, C, aN, bO, bP, j, u, et int32
	var bQ, bR, eu, aO, f, D, aj, ev, bS, g, ew, ak, ex, al, ey, am int32
	var ez, aP, v, bT, bU, bV, bW, aQ, bX, bY, bZ, aR, b0, b1, eA, E int32
	var F, eB, eC, eD, aS, b2, aT, w, aU, G, b3, aV, b4, b5, an, ao int32
	var b6, b7, eE, ap, b8, H, aq, ar, eF, aW, eG, eH, eI, eJ, eK, as int32
	var eL, eM, eN, eO, at, aX, b9, ca, eP, eQ, eR, eS, eT, eU, eV, cb int32
	var eW, eX, eY, aY, aZ, eZ, cc, e0, e1, cd, e2, e3, e4, e5, e6, e7 int32
	var e8, au, e9, fa, fb, ce, fc, a0, fd, av, k, I, J, fe, cf, a1 int32
	var cg, ch, a2, aw, a3, a4, ax, a5, a6, a7, ff, fg, h, fh, ci, fi int32
	var fj, a8, fk, cj, fl, fm, fn, fo, ck, fp, K, L, N, O, P, Q int32
	var R, S, T, U, fq, fr, fs, ft, fu, fv, d, fw, fx, fy, cl int32
	e = 0
	cm = m.G1
	if cm == 2 {
		goto q
	}
	a9 = l0
	l = l1
	n = e
	ba = e
	x = e
	y = e
	o = e
	V = e
	p = e
	q = e
r:
	cB = m.G1
	if cB == 2 {
		goto s
	}
	r = e
t:
	cI = m.G1
	if cI == 0 {
		goto u
	}
	X = a9
	s = ba
v:
	cK = m.G1
	bb = 0
	if base.B2i32(cK == bb)|base.B2i32(r == bb) != 0 {
		goto w
	}
	aA = X
x:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	z = V
z:
	dN = m.G1
	if dN == 0 {
		goto A
	}
	Z = aA
B:
	dP = m.G1
	if dP == 0 {
		goto C
	}
	aa = Z
D:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
F:
	bK = aa
G:
	er = m.G1
	if er == 0 {
		goto H
	}
	ah = bK
	ai = l
	aK = x
	aL = y
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	bN = ah
	B = o
	t = p
	C = q
K:
	aN = bN
	bO = ai
	bP = n
	j = aK
	u = aL
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto M
	}
	f = aN
	D = bO
	aj = bP
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	H = f
	aq = D
	ar = aj
P:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(r == 3) != 0 {
		goto Q
	}
	a0 = u
R:
	fd = m.G1
	if fd == 0 {
		a2 = H
		aw = aq
		a3 = ar
		a4 = j
		ax = a0
		a5 = B
		a6 = t
		a7 = C
		goto f
	}
	av = H
	k = aq
	I = ar
	J = a0
d:
	fe = m.G1
	if fe == 0 {
		goto S
	}
	cg = av
	ch = j
T:
	a2 = cg
	aw = k
	a3 = I
	a4 = ch
	ax = J
	a5 = B
	a6 = t
	a7 = C
f:
	ff = m.G1
	if ff == 0 {
		goto U
	}
V:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(r == 4) != 0 {
		goto W
	}
	ck = aw
X:
	fp = m.G1
	if fp == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 40
	cq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = cr
	l = cA
	n = cs
	ba = ct
	x = cu
	y = cv
	o = cw
	V = cx
	p = cy
	q = cz
	goto r
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = U
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 40
	m.StepsLeft = b
	return 0
s:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	r = cH
	goto t
u:
	cJ = m.G0
	W = cJ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	X = W + 12
	s = W
	goto v
w:
	ay = 0
	cL = m.G1
	if cL == 2 {
		goto Z
	}
	Y = X
	bd = ay
aa:
	cS = m.G1
	if cS == 2 {
		goto ab
	}
	be = ay
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	i = bd
	bg = ay
ae:
	c0 = m.G1
	if c0 == 0 {
		goto af
	}
ag:
	c2 = m.G1
	bh = 0
	if base.B2i32(c2 == bh)|base.B2i32(be == bh) != 0 {
		goto ah
	}
	az = i
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
ak:
	bi = az
al:
	c6 = m.G1
	if c6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		K = X
		L = l
		N = n
		O = x
		P = y
		Q = o
		R = V
		S = p
		T = q
		U = 0
		goto a
	}
	aA = bk
	goto x
Z:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Y = cQ
	bd = cR
	goto aa
an:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Y
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = i
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bk = 0
	goto g
ab:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	be = cY
	goto ac
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = bf
	bg = base.B2i32(bf == 0)
	goto ae
af:
	if bg != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c1&31 == 5 {
		bi = i
		goto al
	}
h:
	goto ag
ah:
	m.StepsLeft = b - 1
	c3 = Fn7622(m, i, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto an
	}
	az = c3
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(Y))) = az
	goto ak
am:
	bk = bi
	goto g
y:
	aB = 0
	di = m.G1
	if di == 2 {
		goto ao
	}
	aC = aB
	bm = aB
ap:
	dp = m.G1
	if dp != 0 {
		goto aq
	}
	aD = 0
ar:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto as
	}
	bn = aB
at:
	if base.B2i32(dq == 0)|base.B2i32(bn == 0) != 0 {
		goto au
	}
	aE = aC
av:
	dA = m.G1
	if dA == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	br = 1
	dM = m.G1
	if dM == br {
		K = aA
		L = l
		N = n
		O = x
		P = y
		Q = o
		R = V
		S = p
		T = q
		U = br
		goto a
	}
	z = bq
	goto z
ao:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bl)))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aC = do
	bm = dn
	goto ap
ax:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aC
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bq = 0
	goto i
aq:
	aD = bm
	goto ar
as:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bn = dx
	goto at
au:
	m.StepsLeft = b - 1
	dy = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto ax
	}
	aE = dy
	goto av
aw:
	if aE < 0 {
		aF = aD
		goto j
	}
	bo = aE & 16777215
	dB = *(*int32)(unsafe.Add(a, _consts[11]))
	if dB <= bo {
		aF = 0
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[12])))
	aF = dC
j:
	bq = aF
	goto i
A:
	dO = *(*int32)(unsafe.Add(a, _consts[46]))
	Z = dO
	goto B
C:
	if Z != 0 {
		bK = Z
		goto G
	}
	aa = s + 8
	goto D
E:
	A = 0
	dR = m.G1
	if dR == 2 {
		goto ay
	}
	ac = aa
	bs = A
	bt = A
	bu = A
az:
	d0 = m.G1
	if d0 == 2 {
		goto aA
	}
	bv = A
aB:
	d7 = m.G1
	if d7 == 0 {
		goto aC
	}
	bB = A
	ae = bs
	bC = bt
	af = bu
aD:
	eb = m.G1
	if eb == 0 {
		goto aE
	}
	aI = bC
aF:
	ee = m.G1
	bJ = 0
	if base.B2i32(ee == bJ)|base.B2i32(bv == bJ) != 0 {
		goto aG
	}
k:
	eg = m.G1
	if eg == 0 {
		goto aH
	}
l:
	eq = m.G1
	if eq == 1 {
		K = aa
		L = l
		N = n
		O = x
		P = y
		Q = o
		R = z
		S = p
		T = q
		U = 2
		goto a
	}
	goto F
ay:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ab)))
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = dW
	bs = dZ
	bt = dX
	bu = dY
	goto az
aI:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aJ
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	goto l
aA:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bv = d6
	goto aB
aC:
	d8 = m.G0
	aG = d8 - 16
	m.G0 = aG
	bw = *(*int32)(unsafe.Add(a, _consts[53]))
	bx = *(*int32)(unsafe.Add(a, _consts[46]))
	if bx != 0 {
		ad = bx
		goto m
	}
	m.StepsLeft = b - 1
	by = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = by
	bz = 0
	bA = *(*int32)(unsafe.Add(a, uint32(by+28)))
	if bA == bz {
		ad = bz
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ad = d9
m:
	ea = *(*int32)(unsafe.Add(a, uint32(bw+44)))
	bB = base.B2i32(ad != ea)
	ae = aG
	bC = ad
	af = bw
	goto aD
aE:
	if bB == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
	if bF != 0 {
		aH = bF
		goto n
	}
	m.StepsLeft = b - 1
	bG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bG
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if bI == bH {
		aH = bH
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aH = ed
n:
	aI = aH
	goto aF
aJ:
	bD = af + 48
	ec = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = ec + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	*(*int32)(unsafe.Add(a, uint32(ac))) = bE
	goto k
aG:
	aJ = 0
	m.StepsLeft = b - 1
	Fn11437(m, aI, af, aJ, aJ, ac)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aI
	}
	goto k
aH:
	m.G0 = ae + 16
	goto l
H:
	bL = *(*int32)(unsafe.Add(a, _consts[62]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ah = base.B2i32(bM == 0)
	ai = bL
	aK = bM
	aL = 2
	goto I
J:
	if ah != 0 {
		a2 = ah
		aw = ai
		a3 = n
		a4 = aK
		ax = aL
		a5 = o
		a6 = p
		a7 = q
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = ai + 4
	B = aM
	t = aM + 16
	C = aM + 12
	goto K
M:
	bQ = 61
	m.StepsLeft = b - 1
	bR = Fn12668(m, j, bQ)
	a = m.M
	b = m.StepsLeft
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if eu == bQ {
		goto aK
	}
	aO = 0
aL:
	f = aO
	D = aN
	aj = base.B2i32(aO == 0)
	goto N
aK:
	aO = bR
	goto aL
O:
	if aj != 0 {
		av = f
		k = D
		I = aj
		J = u
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	g = f + 1
	if g&3 == 0 {
		v = g
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ew == 0 {
		goto aM
	}
	ak = f + 2
	if ak&3 == 0 {
		v = ak
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ex == 0 {
		E = ak
		goto c
	}
	cl = 3
	al = f + cl
	if al&cl == 0 {
		v = al
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ey == 0 {
		E = al
		goto c
	}
	am = f + 4
	if am&3 == 0 {
		v = am
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ez == 0 {
		E = am
		goto c
	}
	aP = f + 5
	if aP&3 != 0 {
		E = aP
		goto c
	}
	v = aP
b:
	bT = v - 5
	bU = v - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 4
	bW = bT + bV
	aQ = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aQ
		goto aN
	}
	bZ = bW
	aR = aQ
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 1
	b1 = bZ + b0
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eA != 0 {
		bZ = b1
		aR = aR + b0
		goto aO
	}
	E = b1
c:
	F = E - g
aP:
	eB = base.B2i32(bS != F)
	if bS != F {
		av = g
		k = D
		I = eB
		J = u
		goto d
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if eC&32 != 0 {
		goto aQ
	}
	aS = t
aR:
	if F == 0 {
		goto aS
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b2 == 0 {
		goto aT
	}
	aT = f + 2
	w = aS
	aU = F - 1
	G = b2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if G != b3 {
		an = w
		ao = G
		goto e
	}
	if b3 == 0 {
		an = w
		ao = G
		goto e
	}
	if aU == 0 {
		an = w
		ao = G
		goto e
	}
	aV = 1
	b4 = w + aV
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b5 != 0 {
		aT = aT + aV
		w = b4
		aU = aU - aV
		G = b5
		goto aU
	}
	an = b4
	ao = 0
e:
	b6 = an
	b7 = ao
aV:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	ap = b7 - eE
aW:
	if ap != 0 {
		av = g
		k = D
		I = ap
		J = u
		goto d
	}
	b8 = j ^ -1
	H = b8 + g
	aq = b8
	ar = ap
	goto P
aM:
	F = 0
	goto aP
aQ:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = eD
	goto aR
aS:
	ap = 0
	goto aW
aT:
	b6 = aS
	b7 = 0
	goto aV
Q:
	aW = 0
	eG = m.G1
	if eG == 2 {
		goto aX
	}
	at = j
	aX = H
	b9 = aW
	ca = aW
aY:
	eP = m.G1
	if eP == 2 {
		goto aZ
	}
	cb = aW
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	aY = b9
	aZ = ca
a2:
	eZ = m.G1
	cc = 0
	if base.B2i32(eZ == cc)|base.B2i32(cb == cc) != 0 {
		goto a3
	}
	cd = at
a4:
	e2 = m.G1
	if e2 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fc = m.G1
	if fc == 1 {
		K = H
		L = aq
		N = ar
		O = j
		P = u
		Q = B
		R = z
		S = t
		T = C
		U = 3
		goto a
	}
	a0 = ce
	goto R
aX:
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
	aX = eM
	b9 = eO
	ca = eN
	goto aY
a6:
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
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aY
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ce = 0
	goto o
aZ:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cb = eV
	goto a0
a1:
	eX = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	eY = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aY = eX
	aZ = eY
	goto a2
a3:
	m.StepsLeft = b - 1
	e0 = Fn9473(m, aY, at, aX, aZ)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a6
	}
	cd = e0
	goto a4
a5:
	ce = cd
	goto o
S:
	cf = k + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 != 0 {
		aN = cf
		bO = k
		bP = I
		j = a1
		u = J
		goto L
	}
	cg = cf
	ch = a1
	goto T
U:
	fg = *(*int32)(unsafe.Add(a, _consts[46]))
	if fg == 0 {
		goto a7
	}
a8:
	goto V
a7:
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	fh = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ci = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if fh != ci {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h+188)))
	fj = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if fi != fj {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10052(m, h, ci)
	a = m.M
	b = m.StepsLeft
p:
	a8 = h + 48
	fk = *(*int32)(unsafe.Add(a, uint32(a8)))
	cj = fk - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cj
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cj
	fl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fl == 0 {
		goto a9
	}
ba:
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto ba
W:
	m.StepsLeft = b - 1
	fn = Fn6025(m, ax, z)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		K = a2
		L = aw
		N = a3
		O = a4
		P = ax
		Q = a5
		R = z
		S = a6
		T = a7
		U = 4
		goto a
	}
	ck = fn
	goto X
Y:
	m.G0 = s + 16
	m.StepsLeft = b
	return ck
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = bI
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn3964(m, ac, H)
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
		b2 = *(*int32)(unsafe.Add(a, _consts[63]))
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
	K = 27749820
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
	m.StepsLeft = b - 1
	aJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aJ
	cn = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+328)))
	ai = cp
	aj = ah
	goto ag
ah:
	m.StepsLeft = b - 1
	cr = Fn5613(m, ai, af, ag, K)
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
	if O == 27749820 {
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
	Fn5076(m, L, 27749820)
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
	cN = Fn3984(m, i, Q)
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
	Fn5077(m, s, 25275074)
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
func Fn6322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU, aV, aW, aX, J int32
	var K, j, ad, L, ae, r, s, aY, aZ, a0, a1, a2, a3, a4, k, a5 int32
	var af, ag, N, c, a6, ah, a7, a8, t, a9, ai, aj, ba, O, u, v int32
	var bb, bc, l, n, w, o, p, bd, ak, be, bf, bg, al, P, q, am int32
	var Q, bh, an, x, y, bi, bj, bk, R, bl, bm, bn, bo, bp, ao, bq int32
	var br, ap, aq, bs, bt, bu, bv, bw, bx, by, ar, bz, bA, z, bB, S int32
	var as, bC, bD, T, U, A, bE, at, bF, bG, V, bH, au, bI, bJ, av int32
	var B, bK, bL, bM, bN, bO, bP, bQ, aw, bR, bS, bT, W, bU, ax, e int32
	var bV, bW, X, ay, az, bX, bY, Y, Z, i, aA, aB, C, aa, aC, aD int32
	var aE, d, aF, aG, bZ, aH, aI, aJ, b0, ab, ac, b1, b2, b3, aK, b4 int32
	var D, E, F, G, H, I, b5, b6, b7, b8, b9, ca, g, cb, cc, cd int32
	h = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	J = l0
	K = l1
	j = l2
	ad = h
	L = h
	ae = h
	r = h
	s = h
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	k = h
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	N = ad
	c = ae
l:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(k == ah) != 0 {
		goto m
	}
	t = L
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	u = j
	v = N
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	l = u
	n = v
	w = t
	o = r
	p = s
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	al = l
	P = n
	q = w
	am = o
	Q = p
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	x = al
	y = am
x:
	bi = m.G1
	if bi|x == 0 {
		goto y
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ax = P
A:
	e = ax
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	aC = x
D:
	aD = aC
	aE = e
	d = q
	aF = y
	aG = Q
E:
	bZ = m.G1
	if bZ == 0 {
		goto F
	}
	ab = aD
	ac = aE
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	aK = d
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = aQ
	K = aX
	j = aR
	ad = aS
	L = aT
	ae = aU
	r = aV
	s = aW
	goto h
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = I
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 32
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = a4
	goto j
k:
	af = m.G0
	ag = af - 32
	m.G0 = ag
	N = af
	c = ag
	goto l
m:
	m.StepsLeft = b - 1
	a7 = Fn6314(m, j)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		D = j
		E = N
		F = L
		G = r
		H = s
		I = 0
		goto a
	}
	t = a7
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	ai = 58
	m.StepsLeft = b - 1
	aj = Fn12668(m, j, ai)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ba == ai {
		goto K
	}
	O = 0
L:
	u = O
	v = base.B2i32(O == 0)
	goto p
K:
	O = aj
	goto L
q:
	if v != 0 {
		al = u
		P = v
		q = t
		am = r
		Q = s
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, _consts[67]))
	l = u + 1
	n = bc
	w = c + 16
	o = c + 28
	p = c + 12
	goto r
s:
	m.StepsLeft = b - 1
	Fn6317(m, l, n, p, w, o)
	a = m.M
	b = m.StepsLeft
	ak = 1
	be = m.G1
	if be == ak {
		D = l
		E = n
		F = w
		G = o
		H = p
		I = ak
		goto a
	}
	goto t
u:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = l
	aE = n
	d = bg
	aF = o
	aG = p
	goto E
w:
	an = q & 4
	x = base.B2i32(an == 0)
	y = an
	goto x
y:
	bj = *(*int32)(unsafe.Add(a, _consts[64]))
	e = bj
	goto B
z:
	R = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	ap = R
	aq = R
N:
	bs = m.G1
	if bs == 2 {
		goto O
	}
	ar = R
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	z = aq
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	U = ap
	A = z
T:
	bE = m.G1
	at = 0
	if base.B2i32(bE == at)|base.B2i32(ar == at) != 0 {
		goto U
	}
	V = U
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	av = A
X:
	B = av
b:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		D = x
		E = P
		F = q
		G = y
		H = Q
		I = 2
		goto a
	}
	ax = W
	goto A
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	br = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = br
	aq = bq
	goto N
Z:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = A
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	W = 0
	goto c
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ar = by
	goto P
Q:
	bA = *(*int32)(unsafe.Add(a, _consts[68]))
	z = bA
	goto R
S:
	if z != 0 {
		B = z
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	if !(0 <= S) {
		U = S
		A = 0
		goto T
	}
	as = S & 16777215
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	if as < bC {
		goto aa
	}
	T = 0
ab:
	*(*int32)(unsafe.Add(a, _consts[68])) = T
	W = T
	goto c
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(as<<4)+uint32(_consts[12])))
	T = bD
	goto ab
U:
	m.StepsLeft = b - 1
	bF = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Z
	}
	V = bF
	goto V
W:
	if V < 0 {
		B = A
		goto b
	}
	au = V & 16777215
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	if bI <= au {
		B = 0
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[12])))
	av = bJ
	goto X
Y:
	W = B
	goto c
C:
	bW = *(*int32)(unsafe.Add(a, _consts[64]))
	if bW == e {
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	if X != 0 {
		Z = X
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[66]))
	if ay < 0 {
		Z = X
		goto d
	}
	az = ay & 16777215
	bX = *(*int32)(unsafe.Add(a, _consts[11]))
	if az < bX {
		goto ad
	}
	Y = 0
ae:
	*(*int32)(unsafe.Add(a, _consts[65])) = Y
	Z = Y
d:
	i = Z
af:
	switch i {
	case 0, 2:
		goto e
	default:
	}
	if q&1048576 != 0 {
		C = i
		aa = e
		goto f
	}
	if i == e {
		goto e
	}
	C = i
	aa = e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aC = C
	goto D
e:
	if i == e {
		goto ag
	}
	aA = 0
ah:
	if y != 0 {
		goto ai
	}
	aB = aA
aj:
	C = aB
	aa = 0
	goto f
ac:
	i = 0
	goto af
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(az<<4)+uint32(_consts[12])))
	Y = bY
	goto ae
ag:
	aA = e
	goto ah
ai:
	aB = e
	goto aj
F:
	if d&5 == 1 {
		goto ak
	}
	aH = 0
al:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	aI = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	aJ = d << 4
	b0 = *(*int32)(unsafe.Add(a, uint32(d&3<<(uint(aI)%32))+uint32(_consts[70])))
	ab = b0 | (aJ&16384 | (d<<5&4096 | (aJ&32768 | int32(uint32(d)>>6)&1)))
	ac = c + 12
	goto G
ak:
	aH = int32(uint32(d)>>4) & 256
	goto al
H:
	m.StepsLeft = b - 1
	b2 = Fn6323(m, J, K, ab, d, ac, 438)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		D = ab
		E = ac
		F = d
		G = aF
		H = aG
		I = 3
		goto a
	}
	aK = b2
	goto I
J:
	m.G0 = c + 32
	m.StepsLeft = b
	return aK
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, d, c, a3 int32
	var a4, ak, i, ch, ci, cj, ck, cl, cm, cn, f, co, cp, a5, j, B int32
	var cq, cr, C, cs, a6, ct, a7, cu, cv, al, cw, k, cx, cy, N, cz int32
	var am, cA, cB, cC, cD, cE, O, cF, cG, cH, cI, an, P, a8, a9, cJ int32
	var cK, cL, cM, cN, cO, cP, ba, cQ, cR, ao, bb, ap, aq, cS, bc, bd int32
	var cT, cU, be, cV, cW, cX, cY, cZ, c0, c1, Q, c2, c3, c4, bf, bg int32
	var c5, R, c6, bh, S, c7, ar, c8, c9, da, db, dc, as, dd, de, df int32
	var e, bi, bj, dg, dh, di, dj, dk, dl, dm, D, dn, do, bk, T, t int32
	var dp, dq, dr, E, ds, bl, dt, bm, du, dv, at, dw, F, dx, bn, dy int32
	var bo, dz, au, dA, U, dB, dC, dD, bp, dE, dF, bq, V, br, dG, dH int32
	var dI, bs, dJ, W, X, Y, dK, dL, dM, dN, dO, dP, av, dQ, dR, dS int32
	var bt, dT, aw, dU, bu, G, bv, bw, bx, by, bz, Z, dV, dW, dX, bA int32
	var ax, bB, dY, dZ, H, I, d0, d1, d2, u, d3, d4, bC, ay, bD, d5 int32
	var bE, d6, az, d7, aA, d8, d9, ea, eb, ec, v, ed, ee, ef, eg, eh int32
	var ei, aB, aC, aD, aa, bF, bG, ej, ek, el, em, en, eo, ep, bH, eq int32
	var er, aE, bI, aF, aG, es, bJ, et, eu, bK, ev, ew, ex, ey, ez, eA int32
	var eB, w, eC, eD, eE, bL, eF, aH, eG, ab, J, aI, K, aJ, eH, eI int32
	var eJ, bM, aK, bN, eK, eL, ac, ad, ae, af, eM, ag, eN, eO, eP, eQ int32
	var eR, g, eS, eT, eU, eV, eW, eX, eY, eZ, aL, aM, aN, aO, aP, bO int32
	var bP, bQ, e0, e1, e2, e3, e4, e5, e6, bR, e7, e8, aQ, aR, e9, fa int32
	var bS, ah, aS, aT, aU, fb, bT, fc, fd, bU, fe, ff, fg, fh, fi, fj int32
	var fk, h, fl, fm, fn, bV, fo, x, fp, fq, bW, aV, bX, fr, fs, ft int32
	var aW, fu, fv, fw, fx, fy, y, fz, fA, fB, fC, fD, fE, aX, aY, aZ int32
	var ai, bY, bZ, fF, fG, fH, fI, fJ, fK, fL, b0, fM, fN, a0, b1, a1 int32
	var a2, fO, b2, fP, fQ, b3, fR, fS, fT, fU, fV, fW, fX, z, fY, fZ int32
	var f0, b4, f1, b5, aj, f2, l, n, o, p, q, r, f3, f4, f5, f6 int32
	var f7, f8, A, f9, ga, gb int32
	L = 0
	b6 = m.G1
	if b6 == 2 {
		goto k
	}
	d = l0
	c = l1
	a3 = l2
	a4 = L
	ak = L
	i = L
l:
	ch = m.G1
	if ch == 2 {
		goto m
	}
	f = L
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	j = a3
	B = a4
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	C = ak
r:
	cs = m.G1
	if C != 0 {
		goto s
	}
	a6 = 1
t:
	if a6 != 0 {
		goto u
	}
	k = C
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	N = B
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	R = N
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	S = R
B:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	aw = S
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	bw = aw
	bx = i
F:
	by = bw
	bz = k
	Z = bx
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	H = by
	I = bz
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	u = c
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	az = d
M:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	aH = u
O:
	eG = m.G1
	if eG == 0 {
		aj = aH
		goto c
	}
	ab = az
	J = aH
	aI = H
	K = I
	aJ = Z
d:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	ac = ab
	ad = J
	ae = aI
	af = aJ
Q:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	x = ad
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
U:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	b5 = x
W:
	aj = b5
c:
	f2 = m.G1
	if f2 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cb
	c = cg
	a3 = cc
	a4 = cd
	ak = ce
	i = cf
	goto l
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = r
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 24
	m.StepsLeft = b
	return 0
m:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	f = cn
	goto n
o:
	cp = m.G0
	a5 = cp - 16
	m.G0 = a5
	j = a5
	B = base.B2i32(d <= 0)
	goto p
q:
	if B != 0 {
		by = B
		bz = ak
		Z = i
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, _consts[72]))
	C = cr
	goto r
s:
	a6 = cs
	goto t
u:
	ct = m.G1
	a7 = 0
	if base.B2i32(ct == a7)|base.B2i32(f == a7) != 0 {
		goto Y
	}
	al = C
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	k = al
	goto v
Y:
	m.StepsLeft = b - 1
	cu = Fn9946(m, 25236126, 7)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = d
		n = c
		o = B
		p = C
		q = i
		r = 0
		goto a
	}
	al = cu
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[72])) = al
	goto ab
w:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	N = cy
	goto x
y:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto ac
	}
	an = N
	P = k
	a8 = am
	a9 = am
ad:
	cJ = m.G1
	if cJ == 2 {
		goto ae
	}
	ba = am
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
	ap = a8
	aq = a9
ah:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(ba == bc) != 0 {
		goto ai
	}
	be = P
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = 1
	c5 = m.G1
	if c5 == bg {
		l = d
		n = c
		o = N
		p = k
		q = i
		r = bg
		goto a
	}
	R = bf
	goto z
ac:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	an = cF
	P = cG
	a8 = cI
	a9 = cH
	goto ad
al:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bd
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	bf = 0
	goto e
ae:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ba = cP
	goto af
ag:
	cR = m.G0
	ao = cR - 16
	m.G0 = ao
	bb = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	ap = bb
	aq = ao
	goto ah
ai:
	bd = 0
	m.StepsLeft = b - 1
	cT = Fn10847(m, ap, an, P, bd)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto al
	}
	be = cT
	goto aj
ak:
	m.G0 = aq + 16
	bf = be
	goto e
A:
	if R != 0 {
		ab = d
		J = c
		aI = R
		K = k
		aJ = i
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bh
	S = bh
	goto B
C:
	ar = 0
	c8 = m.G1
	if c8 == 2 {
		goto am
	}
	e = S
	bi = ar
	bj = ar
an:
	dg = m.G1
	if dg == 2 {
		goto ao
	}
	D = ar
ap:
	dn = m.G1
	if dn == 0 {
		goto aq
	}
	T = bi
	t = bj
ar:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	E = T
at:
	ds = m.G1
	if E != 0 {
		goto au
	}
	bl = 1
av:
	if bl != 0 {
		goto aw
	}
	F = E
ax:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(D == 1) != 0 {
		goto ay
	}
	au = e
az:
	dA = m.G1
	if dA == 0 {
		goto aA
	}
	U = au
aB:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(D == 2) != 0 {
		goto aC
	}
	bp = U
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	bq = bp
aF:
	V = bq
	br = F
aG:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(D == 3) != 0 {
		goto aH
	}
	bs = V
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		l = d
		n = c
		o = S
		p = k
		q = i
		r = 2
		goto a
	}
	aw = bt
	goto D
am:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	de = *(*int32)(unsafe.Add(a, uint32(as)+8))
	df = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e = dd
	bi = df
	bj = de
	goto an
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = Y
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = t
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	bt = 0
	goto f
ao:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	D = dm
	goto ap
aq:
	do = m.G0
	bk = do - 16
	m.G0 = bk
	T = base.B2i32(e == 0)
	t = bk
	goto ar
as:
	if T != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if dq&31 == 5 {
		V = e
		br = T
		goto aG
	}
g:
	dr = *(*int32)(unsafe.Add(a, _consts[73]))
	E = dr
	goto at
au:
	bl = ds
	goto av
aw:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(D == bm) != 0 {
		goto aK
	}
	at = E
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
aN:
	F = at
	goto ax
aK:
	m.StepsLeft = b - 1
	du = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		W = e
		X = E
		Y = 0
		goto b
	}
	at = du
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[73])) = at
	goto aN
ay:
	bn = 0
	m.StepsLeft = b - 1
	dy = Fn11015(m, e, F, bn, bn, e)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dz = m.G1
	if dz == bo {
		W = e
		X = F
		Y = bo
		goto b
	}
	au = dy
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
	U = t + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	dC = Fn9568(m, U)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		W = U
		X = F
		Y = 2
		goto b
	}
	bp = dC
	goto aD
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = dF
	goto aF
aH:
	m.StepsLeft = b - 1
	dH = Fn5397(m, V)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		W = V
		X = br
		Y = 3
		goto b
	}
	bs = dH
	goto aI
aJ:
	m.G0 = t + 16
	bt = bs
	goto f
E:
	bu = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = base.B2i32(G == 2)
	if G == 2 {
		ab = d
		J = c
		aI = G
		K = k
		aJ = bv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	bw = G
	bx = bv
	goto F
H:
	dW = *(*int32)(unsafe.Add(a, _consts[71]))
	dX = m.G0
	bA = 16
	ax = dX - bA
	m.G0 = ax
	m.StepsLeft = b - 1
	bB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bB
	dY = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	m.StepsLeft = b - 1
	dZ = Fn10780(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + bA
	H = dW
	I = base.B2i32(dZ != 0)
	goto I
J:
	m.StepsLeft = b - 1
	d1 = Fn7612(m, d, c, H, I)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		l = d
		n = c
		o = H
		p = I
		q = Z
		r = 3
		goto a
	}
	u = d1
	goto K
L:
	d4 = m.G0
	bC = 16
	ay = d4 - bC
	m.G0 = ay
	m.StepsLeft = b - 1
	bD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bD
	d5 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	m.StepsLeft = b - 1
	bE = Fn10781(m, d5)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + bC
	d6 = base.B2i32(base.B2i32(bE != 0) == 0)
	if base.B2i32(bE != 0) == 0 {
		aj = u
		goto c
	}
	az = d6
	goto M
N:
	aA = 0
	d8 = m.G1
	if d8 == 2 {
		goto aO
	}
	aB = 453
	aC = u
	aD = 3257
	aa = u
	bF = aA
	bG = aA
aP:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	bH = aA
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	aF = bF
	aG = bG
aT:
	es = m.G1
	bJ = 0
	if base.B2i32(es == bJ)|base.B2i32(bH == bJ) != 0 {
		goto aU
	}
	bK = aa
aV:
	ev = m.G1
	if ev == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eF = m.G1
	if eF == 1 {
		l = az
		n = u
		o = H
		p = I
		q = Z
		r = 4
		goto a
	}
	aH = bL
	goto O
aO:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	ee = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aB = ed
	aC = ee
	aD = ef
	aa = eg
	bF = ei
	bG = eh
	goto aP
aX:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aF
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	bL = 0
	goto h
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bH = ep
	goto aR
aS:
	er = m.G0
	aE = er - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	bI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bI
	aF = bI
	aG = aE
	goto aT
aU:
	m.StepsLeft = b - 1
	et = Fn5253(m, aF, aB, aC, aD, aa)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto aX
	}
	bK = et
	goto aV
aW:
	m.G0 = aG + 16
	bL = bK
	goto h
P:
	eI = *(*int32)(unsafe.Add(a, uint32(J)))
	eJ = m.G0
	bM = 16
	aK = eJ - bM
	m.G0 = aK
	m.StepsLeft = b - 1
	bN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bN
	eK = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	m.StepsLeft = b - 1
	eL = Fn10780(m, eK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bM
	ac = ab - 1
	ad = J + 4
	ae = eI
	af = base.B2i32(eL != 0)
	goto Q
R:
	ag = 0
	eN = m.G1
	if eN == 2 {
		goto aY
	}
	aL = ae
	aM = K
	aN = ac
	aO = ad
	aP = af
	bO = ag
	bP = ag
	bQ = ag
aZ:
	e0 = m.G1
	if e0 == 2 {
		goto a0
	}
	bR = ag
a1:
	e7 = m.G1
	if e7 == 0 {
		goto a2
	}
	ah = aP
	aS = bO
	aT = bP
	aU = bQ
a3:
	fb = m.G1
	bT = 0
	if base.B2i32(fb == bT)|base.B2i32(bR == bT) != 0 {
		goto a4
	}
	bU = ah
a5:
	fe = m.G1
	if fe == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fo = m.G1
	if fo == 1 {
		l = ac
		n = ad
		o = ae
		p = K
		q = af
		r = 5
		goto a
	}
	x = bV
	goto S
aY:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 32
	eR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = eS
	aM = eT
	aN = eU
	aO = eV
	aP = eW
	bO = eZ
	bP = eX
	bQ = eY
	goto aZ
a7:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aS
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 32
	bV = 0
	goto i
a0:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bR = e6
	goto a1
a2:
	e8 = m.G0
	aQ = e8 - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	e9 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+12)))
	if aP != 0 {
		goto a8
	}
	bS = 1
a9:
	ah = bS
	aS = fa
	aT = aQ
	aU = aR
	goto a3
a8:
	bS = 4
	goto a9
a4:
	m.StepsLeft = b - 1
	fc = Fn11021(m, aU, aL, aM, aN, aO, ah, aS)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto a7
	}
	bU = fc
	goto a5
a6:
	m.G0 = aT + 16
	bV = bU
	goto i
T:
	fq = m.G0
	bW = 16
	aV = fq - bW
	m.G0 = aV
	m.StepsLeft = b - 1
	bX = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bX
	fr = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	fs = Fn10781(m, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bW
	if base.B2i32(fs != 0) == 0 {
		aj = x
		goto c
	}
	goto U
V:
	aW = 0
	fu = m.G1
	if fu == 2 {
		goto ba
	}
	aX = 453
	aY = x
	aZ = 3257
	ai = x
	bY = aW
	bZ = aW
bb:
	fF = m.G1
	if fF == 2 {
		goto bc
	}
	b0 = aW
bd:
	fM = m.G1
	if fM == 0 {
		goto be
	}
	a1 = bY
	a2 = bZ
bf:
	fO = m.G1
	b2 = 0
	if base.B2i32(fO == b2)|base.B2i32(b0 == b2) != 0 {
		goto bg
	}
	b3 = ai
bh:
	fR = m.G1
	if fR == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f1 = m.G1
	if f1 == 1 {
		l = ac
		n = x
		o = ae
		p = K
		q = af
		r = 6
		goto a
	}
	b5 = b4
	goto W
ba:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 24
	fy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aX = fz
	aY = fA
	aZ = fB
	ai = fC
	bY = fE
	bZ = fD
	goto bb
bj:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = a1
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	b4 = 0
	goto j
bc:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b0 = fL
	goto bd
be:
	fN = m.G0
	a0 = fN - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	b1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b1
	a1 = b1
	a2 = a0
	goto bf
bg:
	m.StepsLeft = b - 1
	fP = Fn5253(m, a1, aX, aY, aZ, ai)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bj
	}
	b3 = fP
	goto bh
bi:
	m.G0 = a2 + 16
	b4 = b3
	goto j
X:
	m.G0 = j + 16
	m.StepsLeft = b
	return aj
}
func Fn6409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aM, aN, aO, aP, aQ, J, aR, aS, aT, p, aj, ak, aU, aV, aW int32
	var aX, aY, aZ, a0, d, a1, al, w, l, a2, am, i, a3, an, K, L int32
	var x, c, y, a4, ao, N, a5, ap, a6, a7, q, aq, ar, j, O, a8 int32
	var a9, as, ba, n, bb, at, bc, bd, be, P, bf, bg, r, au, bh, bi int32
	var bj, av, aw, bk, ax, Q, R, bl, bm, z, bn, bo, bp, s, o, t int32
	var bq, br, bs, ay, S, T, bt, bu, A, bv, bw, bx, U, B, C, by int32
	var V, bz, bA, bB, bC, bD, az, bE, bF, aA, aB, bG, bH, bI, bJ, bK int32
	var bL, bM, aC, bN, bO, W, aD, X, Y, bP, aE, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, aF, bY, bZ, b0, b1, b2, b3, D, b4, b5, b6, Z, aG int32
	var aH, b7, aa, b8, b9, ca, cb, cc, ab, cd, ce, cf, k, aI, aJ, cg int32
	var ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, F, u, cr, aK, cs int32
	var ct, v, cu, G, cv, cw, cx, H, cy, cz, aL, cA, ac, cB, cC, cD int32
	var ad, ae, af, ag, cE, cF, cG, cH, cI, cJ, ah, cK, cL, cM, cN, cO int32
	var e, f, g, h, cP, cQ, cR, cS, cT, cU, ai, cV, cW, cX int32
	_ = cz
	I = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	p = l0
	aj = I
	ak = I
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	d = I
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	w = aj
	l = ak
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	x = p
	c = w
	y = l
m:
	a4 = m.G1
	if x != 0 {
		goto n
	}
	ao = 1
o:
	N = 0
	a5 = m.G1
	if base.B2i32(a5 == N)|base.B2i32(d == N) != 0 {
		goto p
	}
	ap = N
q:
	if ap != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	j = x
	O = y
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	n = O
w:
	bb = m.G1
	at = 0
	if base.B2i32(bb == at)&base.B2i32(n < at) != 0 {
		Z = j
		aG = c
		aH = n
		goto x
	}
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	P = j
z:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto A
	}
	r = base.B2i32(P == 0)
B:
	if r != 0 {
		goto C
	}
	au = 1
D:
	if au != 0 {
		goto E
	}
	aw = r
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	ax = aw
	Q = c
	R = n
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	z = ax
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	s = z
	o = Q
	t = R
b:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	ay = s
	S = o
	T = t
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	A = ay
S:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	U = A
	B = S
	C = T
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	D = U
aa:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	Z = D
	aG = B
	aH = C
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 9) != 0 {
		goto ae
	}
af:
	cO = m.G1
	if cO == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = aR
	aj = aT
	ak = aS
	goto g
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = h
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = g
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	m.StepsLeft = b
	return 0
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d = a0
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(p+12)))
	w = al
	l = base.B2i32(al == 0)
	goto k
l:
	if l != 0 {
		ax = p
		Q = w
		R = l
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(w - -64)))
	if am != 0 {
		goto ah
	}
	i = p
ai:
	a3 = base.B2i32(i == 0)
	if i == 0 {
		s = a3
		o = i
		t = l
		goto b
	}
	an = i & 3
	if an != 0 {
		s = an
		o = i
		t = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = K & 2048
	if L != 0 {
		s = K
		o = i
		t = L
		goto b
	}
	x = base.B2i32(K&16415 != 16389)
	c = i
	y = L
	goto m
ah:
	i = am
	goto ai
n:
	ao = a4
	goto o
p:
	ap = ao
	goto q
r:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = x
		f = c
		g = y
		h = 0
		goto a
	}
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q == 0 {
		ay = q
		S = c
		T = y
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ar = base.B2i32(aq < 0)
	if aq < 0 {
		U = q
		B = c
		C = ar
		goto W
	}
	j = q
	O = ar
	goto u
v:
	m.StepsLeft = b - 1
	a9 = Fn6262(m, j)
	a = m.M
	b = m.StepsLeft
	as = 1
	ba = m.G1
	if ba == as {
		e = j
		f = c
		g = O
		h = as
		goto a
	}
	n = a9
	goto w
y:
	m.StepsLeft = b - 1
	bd = Fn10161(m, j, 3277, j, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = j
		f = c
		g = n
		h = 2
		goto a
	}
	P = bd
	goto z
A:
	r = P
	goto B
C:
	au = bf
	goto D
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 3) != 0 {
		goto aj
	}
	av = r
ak:
	aw = av
	goto F
aj:
	m.StepsLeft = b - 1
	bi = Fn6408(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		e = r
		f = c
		g = n
		h = 3
		goto a
	}
	av = bi
	goto ak
G:
	m.StepsLeft = b
	return 1
I:
	bm = *(*int32)(unsafe.Add(a, _consts[74]))
	z = bm
	goto J
K:
	m.StepsLeft = b - 1
	Fn5036(m, z, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = z
		f = Q
		g = R
		h = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5180(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		e = s
		f = o
		g = t
		h = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bu = *(*int32)(unsafe.Add(a, _consts[74]))
	A = bu
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, A, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		e = A
		f = S
		g = T
		h = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 0
	bz = m.G1
	if bz == 2 {
		goto al
	}
	aA = V
	aB = V
am:
	bG = m.G1
	if bG == 2 {
		goto an
	}
	aC = V
ao:
	bN = m.G1
	if bN == 0 {
		goto ap
	}
	X = aA
	Y = aB
aq:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(aC == aE) != 0 {
		goto ar
	}
as:
	bR = m.G1
	if bR == 0 {
		goto at
	}
d:
	b1 = m.G1
	if b1 == 1 {
		e = U
		f = B
		g = C
		h = 7
		goto a
	}
	goto Y
al:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bF
	aB = bE
	goto am
au:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Y
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = X
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto d
an:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = bM
	goto ao
ap:
	bO = m.G0
	W = bO - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	X = aD
	Y = W
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn10145(m, X)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto au
	}
	goto as
at:
	m.G0 = Y + 16
	goto d
Z:
	b3 = *(*int32)(unsafe.Add(a, _consts[74]))
	D = b3
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5036(m, D, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		e = D
		f = B
		g = C
		h = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aa = 0
	b8 = m.G1
	if b8 == 2 {
		goto av
	}
	k = Z
	aI = aa
	aJ = aa
aw:
	cg = m.G1
	if cg == 2 {
		goto ax
	}
	E = aa
ay:
	cn = m.G1
	if cn == 0 {
		goto az
	}
	F = aI
	u = aJ
aA:
	cr = m.G1
	aK = 0
	if base.B2i32(cr == aK)|base.B2i32(E == aK) != 0 {
		goto aB
	}
	v = F
aC:
	cu = m.G1
	if cu != 0 {
		goto aD
	}
	G = base.B2i32(u != 64)
aE:
	cv = m.G1
	if cv == 0 {
		goto aF
	}
	H = k
aG:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(E == 1) != 0 {
		goto aH
	}
aI:
	ac = H
e:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(E == 2) != 0 {
		goto aJ
	}
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
aM:
	cN = m.G1
	if cN == 1 {
		e = Z
		f = aG
		g = aH
		h = 9
		goto a
	}
	goto af
av:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	k = cd
	aI = cf
	aJ = ce
	goto aw
c:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ag
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto aM
ax:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto ay
az:
	m.StepsLeft = b - 1
	co = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(k+24)))
	F = cq
	u = cp
	goto aA
aB:
	m.StepsLeft = b - 1
	cs = Fn5172(m, 25258059, u, F)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ad = k
		ae = F
		af = u
		ag = 0
		goto c
	}
	v = cs
	goto aC
aD:
	G = u
	goto aE
aF:
	if G != 0 {
		ac = k
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if cw&131072 == 0 {
		ac = k
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, _consts[75]))
	H = cx
	goto aG
aH:
	m.StepsLeft = b - 1
	cz = Fn10661(m, v, H, 27)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cA = m.G1
	if cA == aL {
		ad = H
		ae = v
		af = G
		ag = aL
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5210(m, v)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ad = ac
		ae = v
		af = G
		ag = 2
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aw, ax, ay, az, aA, u, aB, aC, aD, aE, aF, o, p, l, F int32
	var x, aG, aH, aI, aJ, aK, aL, aM, d, aN, ae, aO, aP, G, aQ, y int32
	var aR, af, aS, aT, c, f, aU, aV, ag, aW, ah, aX, aY, ai, z, e int32
	var aZ, aj, H, ak, n, a0, al, a1, am, v, a2, q, a3, I, J, A int32
	var K, a4, a5, r, s, t, a6, an, L, N, O, a7, a8, B, a9, ba int32
	var bb, P, C, Q, R, bc, bd, be, ao, S, T, U, bf, bg, D, bh int32
	var bi, bj, V, W, X, Y, bk, Z, bl, bm, bn, bo, bp, ap, bq, br int32
	var aq, ar, bs, bt, bu, bv, bw, bx, by, as, bz, bA, aa, at, ab, ac int32
	var bB, au, bC, bD, bE, bF, bG, bH, bI, bJ, av, bK, bL, bM, bN, bO int32
	var bP, ad, bQ, bR, bS, g, h, i, j, k, bT, bU, bV, bW, bX, bY int32
	var w, bZ, b0, b1 int32
	var b2, b3 int64
	E = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	o = l0
	p = l1
	l = l2
	F = E
	x = E
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	d = E
g:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(d == ae) != 0 {
		goto h
	}
	G = F
i:
	aQ = m.G1
	if aQ != 0 {
		goto j
	}
	y = base.B2i32(G == 0)
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	c = y
	f = x
m:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	ah = o
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	z = ah
	e = p
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	J = z
	A = e
	K = c
s:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	r = J
	s = A
	t = K
b:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	an = r
	L = s
	N = t
	O = f
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	B = an
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	P = B
	C = L
	Q = N
	R = O
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	ao = P
	S = C
	T = Q
	U = R
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	D = ao
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	V = D
	W = S
	X = T
	Y = U
M:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	ad = V
Q:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = aB
	p = aF
	l = aC
	F = aD
	x = aE
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = k
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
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
	d = aM
	goto g
h:
	m.StepsLeft = b - 1
	aO = Fn6354(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = o
		h = p
		i = F
		j = x
		k = 0
		goto a
	}
	G = aO
	goto i
j:
	y = G
	goto k
l:
	if y != 0 {
		an = o
		L = p
		N = y
		O = x
		goto w
	}
	af = l + 20
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	c = af
	f = aT
	goto m
n:
	m.StepsLeft = b - 1
	aV = Fn6360(m, o, p, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aW = m.G1
	if aW == ag {
		g = o
		h = p
		i = c
		j = f
		k = ag
		goto a
	}
	ah = aV
	goto o
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	z = base.B2i32(ai == 0)
	e = ai
	goto q
r:
	if z != 0 {
		r = z
		s = e
		t = c
		goto b
	}
	aj = e & 3
	if aj != 0 {
		r = aj
		s = e
		t = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H&31 != 11 {
		r = H
		s = e
		t = c
		goto b
	}
	ak = H & 2048
	if ak != 0 {
		P = ak
		C = e
		Q = c
		R = f
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a0 = base.B2i32(n == 0)
	if n == 0 {
		ao = a0
		S = n
		T = c
		U = f
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a1 = base.B2i32(al < 0)
	if al < 0 {
		V = a1
		W = n
		X = c
		Y = f
		goto M
	}
	am = l + 20
	v = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = *(*int64)(unsafe.Add(a, uint32(n+76)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(n+68)))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = b3
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	q = *(*int32)(unsafe.Add(a, uint32(a2+36)))
	a3 = base.B2i32(q == 0)
	if q == 0 {
		r = a3
		s = q
		t = v
		goto b
	}
	I = q & 3
	if I != 0 {
		r = I
		s = q
		t = v
		goto b
	}
	J = I
	A = q
	K = v
	goto s
t:
	m.StepsLeft = b - 1
	Fn5606(m, l, A)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = J
		h = A
		i = K
		j = f
		k = 2
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return l
x:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = a8
	goto y
z:
	m.StepsLeft = b - 1
	Fn5036(m, B, 25251641, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = B
		h = L
		i = N
		j = O
		k = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn5180(m, C)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = P
		h = C
		i = Q
		j = R
		k = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bg = *(*int32)(unsafe.Add(a, _consts[74]))
	D = bg
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = D
		h = S
		i = T
		j = U
		k = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto U
	}
	aq = Z
	ar = Z
V:
	bs = m.G1
	if bs == 2 {
		goto W
	}
	as = Z
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	ab = aq
	ac = ar
Z:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(as == au) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
c:
	bN = m.G1
	if bN == 1 {
		g = V
		h = W
		i = X
		j = Y
		k = 6
		goto a
	}
	goto O
U:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	br = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = br
	ar = bq
	goto V
ad:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ac
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ab
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto c
W:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	as = by
	goto X
Y:
	bA = m.G0
	aa = bA - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	ab = at
	ac = aa
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10145(m, ab)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ad
	}
	goto ab
ac:
	m.G0 = ac + 16
	goto c
P:
	bP = *(*int32)(unsafe.Add(a, _consts[74]))
	ad = bP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = ad
		h = W
		i = X
		j = Y
		k = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, D, d int32
	var E, N, O, P, g, aL, aM, aN, aO, aP, aQ, aR, h, aS, ag, Q int32
	var aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, a2, R, S, F, ah, ai int32
	var a3, a4, a5, a6, a7, a8, a9, aj, ba, bb, T, ak, bc, bd, be, U int32
	var V, bf, al, bg, bh, am, bi, bj, bk, bl, bm, bn, bo, y, bp, bq int32
	var br, an, bs, c, bt, W, bu, bv, G, X, ao, bw, Y, bx, ap, Z int32
	var aa, aq, i, H, e, k, by, ar, bz, as, bA, bB, l, bC, bD, at int32
	var au, ab, n, o, bE, I, ac, ad, bF, bG, bH, ae, bI, bJ, J, bK int32
	var bL, K, L, bM, bN, bO, z, A, B, C, bP, bQ, bR, av, aw, ax int32
	var ay, bS, bT, af, bU, bV, bW, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, j, b3, b4, b5 int32
	w = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	D = l0
	d = l1
	E = l2
	N = w
	O = w
	P = w
	g = w
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	h = w
h:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(h == ag) != 0 {
		goto i
	}
	c = D
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	i = E
	H = N
	e = O
	k = P
l:
	by = m.G1
	if H != 0 {
		goto m
	}
	ar = 1
n:
	if ar != 0 {
		goto o
	}
p:
	bB = m.G1
	if bB != 0 {
		goto q
	}
	l = base.B2i32(c == 0)
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ab = l
	n = k
	o = g
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	ad = ab
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	ae = ad
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	K = ae
	L = e
B:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
	z = K
	A = L
	B = n
	C = o
b:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	av = z
	aw = A
	ax = B
	ay = C
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	af = c
K:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	bW = m.G1
	if bW == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = aE
	d = aK
	E = aF
	N = aG
	O = aH
	P = aI
	g = aJ
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto h
i:
	Q = 0
	aT = m.G1
	if aT == 2 {
		goto O
	}
	R = D
	S = 20
	F = 27750592
	ah = Q
	ai = Q
P:
	a3 = m.G1
	if a3 == 2 {
		goto Q
	}
	aj = Q
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	U = ah
	V = ai
T:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(aj == al) != 0 {
		goto U
	}
	am = F
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		p = D
		q = E
		r = N
		s = O
		t = P
		u = g
		v = 0
		goto a
	}
	c = an
	goto j
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = aY
	S = aZ
	F = a0
	ah = a2
	ai = a1
	goto P
X:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = U
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	an = 0
	goto c
Q:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aj = a9
	goto R
S:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	m.StepsLeft = b - 1
	ak = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+328)))
	U = be
	V = T
	goto T
U:
	m.StepsLeft = b - 1
	bg = Fn5613(m, U, R, S, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto X
	}
	am = bg
	goto V
W:
	m.G0 = V + 16
	an = am
	goto c
k:
	W = c + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bu&1 == 0 {
		goto Y
	}
	G = W
Z:
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	X = 0
	*(*int32)(unsafe.Add(a, uint32(G+16))) = X
	*(*int64)(unsafe.Add(a, uint32(G+8))) = 8589934592
	ao = 129
	bw = base.B2i32(d == X)
	if d == X {
		Z = ao
		aa = bw
		goto d
	}
	Y = d & 3
	if Y != 0 {
		Z = ao
		aa = Y
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&2048 != 0 {
		goto aa
	}
	ap = 1
ab:
	Z = ap
	aa = Y
d:
	aq = E | Z
	i = aq
	H = aq & 128
	e = W
	k = aa
	goto l
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	G = bv
	goto Z
aa:
	ap = 129
	goto ab
m:
	ar = by
	goto n
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto ac
	}
ad:
	goto p
ac:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	as = 1
	bA = m.G1
	if bA == as {
		p = c
		q = i
		r = H
		s = e
		t = k
		u = g
		v = as
		goto a
	}
	goto ad
q:
	l = H
	goto r
s:
	if l != 0 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	if c&3 != 0 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	ab = au
	n = au
	o = at
	goto t
u:
	I = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27750592 {
		ae = I
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ac != 0 {
		I = ac
		goto ae
	}
	ad = ac
	goto v
w:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27750592)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = c
		q = i
		r = ad
		s = e
		t = n
		u = o
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if o&1 == 0 {
		goto af
	}
	J = e
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	if bK&2 != 0 {
		av = ae
		aw = J
		ax = n
		ay = o
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	K = bL
	L = J
	goto B
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bJ
	goto ag
C:
	m.StepsLeft = b - 1
	Fn6589(m, c, L, 0, K, i, d)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = c
		q = i
		r = K
		s = L
		t = n
		u = o
		v = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25218793)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		p = c
		q = i
		r = z
		s = A
		t = B
		u = C
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bT = *(*int32)(unsafe.Add(a, _consts[76]))
	af = bT
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25375511, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = af
		q = i
		r = av
		s = aw
		t = ax
		u = ay
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bw, bx, by, bz, bA, q, bB, bC, bD, bE, bF, bG, c, z, aS int32
	var aT, A, B, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, aU, r, C int32
	var bQ, bR, aV, aW, ah, L, g, bS, D, aX, ai, aj, ak, bT, aY, bU int32
	var bV, aZ, a0, bW, a1, bX, a2, h, N, f, bY, bZ, a3, b0, O, b1 int32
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
	z = p
	aS = p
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
	ah = z
	L = r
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
	h = aZ
	N = L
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
	H = aD
	I = G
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
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = bB
	z = bG
	aS = bF
	aT = bC
	A = bD
	B = bE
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
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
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
		H = z
		I = r
		J = A
		K = B
		goto b
	}
	if c&3 != 0 {
		x = c
		H = z
		I = r
		J = A
		K = B
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&31 != 12 {
		x = c
		H = z
		I = r
		J = A
		K = B
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	ah = aW
	L = aW
	g = aV
	goto n
o:
	D = ah
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = base.B2i32(D == 27750592)
	if D == 27750592 {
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
	Fn5076(m, L, 27750592)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = c
		j = aj
		k = L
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
	if g&1 != 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bX
Y:
	h = a2
	N = C + 8
	f = C + 12
	goto v
X:
	a2 = a1
	goto Y
w:
	m.StepsLeft = b - 1
	bZ = Fn6597(m, h, f, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b0 = m.G1
	if b0 == a3 {
		i = c
		j = h
		k = N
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
		aN = h
		aO = a4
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
		j = h
		k = al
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
	if W == 27750592 {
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
	Fn5076(m, V, 27750592)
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
	cx = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = cx
	goto am
an:
	m.StepsLeft = b - 1
	Fn5036(m, Y, 25376574, 0)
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
	Fn5077(m, F, 25218793)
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
		bs = ad
		bt = G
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
	aG = 453
	aH = c
	aI = 3306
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
		j = aD
		k = G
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
	m.StepsLeft = b - 1
	bm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bm
	aK = bm
	aL = aJ
	goto aM
aN:
	m.StepsLeft = b - 1
	db = Fn5253(m, aK, aG, aH, aI, af)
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
	Fn5077(m, x, 25218793)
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
	dt = *(*int32)(unsafe.Add(a, _consts[77]))
	ag = dt
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, ag, 25376763, 0)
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
	dy = *(*int32)(unsafe.Add(a, _consts[78]))
	aR = dy
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, aR, 25375482, 0)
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
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aM, aN, aO, aP, aQ, h, aR, aS, aT, aU, aV, aW, aX, i, j int32
	var C, ae, af, ag, k, aY, aZ, a0, a1, a2, a3, a4, e, a5, a6, D int32
	var w, f, d, a7, ah, a8, a9, E, ba, ai, F, c, bb, bc, aj, ak int32
	var al, am, P, Q, R, S, bd, an, be, bf, bg, bh, bi, T, bj, bk int32
	var bl, x, U, ao, bm, bn, bo, bp, bq, br, bs, V, bt, bu, G, ap int32
	var bv, aq, ar, bw, bx, by, bz, W, bA, as, bB, bC, at, au, bD, bE int32
	var bF, bG, bH, bI, X, bJ, bK, bL, av, bM, bN, Y, H, bO, bP, bQ int32
	var Z, bR, aw, ax, ay, bS, bT, az, g, aa, ab, bU, bV, aA, I, y int32
	var l, z, bW, bX, bY, bZ, A, b0, aB, b1, b2, b3, b4, b5, aC, b6 int32
	var b7, J, aD, b8, b9, ca, cb, cc, cd, ce, aE, cf, cg, ac, ch, aF int32
	var ci, cj, aG, ck, cl, cm, cn, co, cp, cq, aH, cr, cs, ct, aI, cu int32
	var B, cv, ad, cw, cx, K, L, aJ, cy, N, cz, cA, cB, O, cC, cD int32
	var cE, aK, cF, aL, cG, n, o, p, q, r, s, t, cH, cI, cJ, cK int32
	var cL, cM, u, cN, cO, cP int32
	v = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	i = l0
	j = l1
	C = l2
	ae = v
	af = v
	ag = v
	k = v
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	e = v
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	w = ae
	f = af
	d = ag
l:
	a7 = m.G1
	ah = 0
	if base.B2i32(a7 == ah)|base.B2i32(e == ah) != 0 {
		goto m
	}
n:
	a9 = m.G1
	if a9 != 0 {
		goto o
	}
	E = base.B2i32(i <= 0)
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	F = E
	c = w
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	R = F
	S = f
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	Y = R
	H = S
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	Z = Y
z:
	bR = m.G1
	if bR == 0 {
		g = Z
		aa = c
		ab = H
		goto b
	}
	aw = Z
	ax = c
	ay = H
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	az = aw
C:
	g = az
	aa = ax
	ab = ay
b:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	I = i
	y = j
	l = aa
	z = ab
E:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	A = I
I:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	B = y
K:
	cv = m.G1
	if cv != 0 {
		goto L
	}
	ad = base.B2i32(A == 0)
M:
	cw = m.G1
	if cw == 0 {
		goto N
	}
	K = ad
O:
	L = A
	aJ = k
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy != 0 {
		goto Q
	}
	N = d + 4
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	O = N
T:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	aK = O
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
c:
	cG = m.G1
	if cG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aR
	j = aX
	C = aS
	ae = aT
	af = aU
	ag = aV
	k = aW
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	e = a4
	goto j
k:
	a6 = m.G0
	D = a6 - 16
	m.G0 = D
	w = D + 12
	f = D + 8
	d = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn6599(m, C, w, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		n = i
		o = j
		p = C
		q = w
		r = f
		s = k
		t = 0
		goto a
	}
	goto n
o:
	E = C
	goto p
q:
	if E != 0 {
		aw = E
		ax = w
		ay = f
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(ai&255 == 14)
	c = ai
	goto r
s:
	if F != 0 {
		Y = F
		H = f
		goto x
	}
	bc = base.B2i32(c == 0)
	if c == 0 {
		P = bc
		Q = f
		goto d
	}
	aj = c & 3
	if aj != 0 {
		P = aj
		Q = f
		goto d
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(al&31 == 20)
	if al&31 == 20 {
		g = ak
		aa = c
		ab = am
		goto b
	}
	P = ak
	Q = am
d:
	R = P
	S = Q
	goto t
u:
	an = 0
	be = m.G1
	if be == 2 {
		goto Y
	}
	x = c
	U = 20
	ao = an
Z:
	bm = m.G1
	if bm == 2 {
		goto aa
	}
	V = an
ab:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto ac
	}
	G = base.B2i32(x != 10)
ad:
	if G != 0 {
		goto ae
	}
	ap = 1
af:
	if ap != 0 {
		goto ag
	}
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	W = G
aj:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(V == 1) != 0 {
		goto ak
	}
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
an:
	av = 1
	bM = m.G1
	if bM == av {
		n = i
		o = j
		p = R
		q = c
		r = S
		s = k
		t = av
		goto a
	}
	goto v
Y:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	x = bj
	U = bk
	ao = bl
	goto Z
e:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = au
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = at
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	goto an
aa:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	V = bs
	goto ab
ac:
	G = ao
	goto ad
ae:
	ap = bt
	goto af
ag:
	bv = m.G1
	aq = 0
	if base.B2i32(bv == aq)|base.B2i32(V == aq) != 0 {
		goto ao
	}
ap:
	bx = m.G1
	if bx == 0 {
		goto aq
	}
	goto ah
ao:
	ar = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, ar)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		at = G
		au = ar
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	bz = Fn5080(m, x)
	a = m.M
	b = m.StepsLeft
	W = bz
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5079(m, x, W, U)
	a = m.M
	b = m.StepsLeft
	as = 1
	bB = m.G1
	if bB == as {
		at = W
		au = as
		goto e
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bP = Fn9936(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = i
		o = j
		p = Y
		q = c
		r = H
		s = k
		t = 2
		goto a
	}
	Z = bP
	goto z
B:
	bT = *(*int32)(unsafe.Add(a, _consts[79]))
	az = bT
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = 4
	I = i - 1
	y = j + aA
	l = bV
	z = d + aA
	goto E
F:
	m.StepsLeft = b - 1
	Fn6682(m, g, l, I, y, z, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		n = I
		o = y
		p = g
		q = l
		r = z
		s = k
		t = 3
		goto a
	}
	goto G
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	A = bZ
	goto I
J:
	aB = 0
	b1 = m.G1
	if b1 == 2 {
		goto ar
	}
	J = A
	aD = aB
as:
	b8 = m.G1
	if b8 == 2 {
		goto at
	}
	aE = aB
au:
	cf = m.G1
	if cf == 0 {
		goto av
	}
	ac = aD
aw:
	ch = m.G1
	aF = 0
	if base.B2i32(ch == aF)|base.B2i32(aE == aF) != 0 {
		goto ax
	}
	aG = J
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = m.G1
	if cu == 1 {
		n = A
		o = y
		p = g
		q = l
		r = z
		s = k
		t = 4
		goto a
	}
	B = aI
	goto K
ar:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	J = b6
	aD = b7
	goto as
aA:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ac
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aI = 0
	goto f
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aE = ce
	goto au
av:
	cg = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = cg
	goto aw
ax:
	m.StepsLeft = b - 1
	ci = Fn3964(m, ac, J)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aA
	}
	aG = ci
	goto ay
az:
	aI = aG
	goto f
L:
	ad = z
	goto M
N:
	if ad != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = cx
	goto O
Q:
	N = aJ
	goto R
S:
	m.StepsLeft = b - 1
	cA = Fn6680(m, K, l, g, N)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		n = L
		o = B
		p = g
		q = l
		r = K
		s = N
		t = 5
		goto a
	}
	O = cA
	goto T
U:
	m.StepsLeft = b - 1
	cD = Fn3984(m, B, O)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = L
		o = B
		p = g
		q = l
		r = K
		s = O
		t = 6
		goto a
	}
	aK = cD
	goto V
W:
	aL = L - 1
	if aL != 0 {
		L = aL
		aJ = aK
		goto P
	}
	goto c
X:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
}
func Fn6773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cq, cr, cs, ct, cu, d, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var i, ar, a3, a4, a5, a6, a7, j, k, cE, cF, cG, cH, cI, cJ, cK int32
	var l, cL, cM, as, a8, a9, B, c, C, h, D, cN, R, r, cO, ba int32
	var E, cP, cQ, cR, cS, cT, n, cU, cV, cW, cX, cY, cZ, c0, at, F int32
	var au, bb, bc, S, T, c1, c2, c3, c4, c5, c6, c7, U, c8, c9, bd int32
	var V, W, da, db, X, dc, be, bf, dd, de, G, df, bg, Y, dg, bh int32
	var dh, bi, di, o, dj, bj, dk, bk, av, aw, dl, dm, dn, ax, do, ay int32
	var az, aA, aB, aC, dp, dq, dr, ds, dt, du, p, dv, dw, dx, bl, dy int32
	var H, dz, dA, Z, dB, bm, dC, dD, dE, dF, dG, aa, dH, dI, dJ, dK int32
	var aD, aE, ab, bn, dL, dM, dN, dO, dP, dQ, dR, bo, dS, dT, I, aF int32
	var aG, dU, bp, aH, dV, dW, bq, dX, dY, dZ, d0, d1, d2, d3, ac, d4 int32
	var d5, d6, br, bs, d7, aI, d8, bt, aJ, ad, d9, bu, bv, aK, J, ea int32
	var bw, eb, ec, ed, ee, ef, ae, eg, eh, ei, ej, aL, aM, af, bx, ek int32
	var el, em, en, eo, ep, eq, by, er, es, K, aN, aO, et, bz, aP, eu int32
	var ev, bA, ew, ex, ey, ez, eA, eB, eC, ag, eD, eE, eF, bB, eG, bC int32
	var eH, bD, bE, bF, bG, bH, eI, bI, s, t, L, aQ, aR, aS, eJ, eK int32
	var eL, N, eM, bJ, eN, eO, bK, bL, O, bM, eP, aT, ah, eQ, aU, eR int32
	var eS, eT, eU, eV, ai, eW, eX, eY, eZ, P, q, bN, bO, e0, e1, e2 int32
	var e3, e4, e5, e6, aV, e7, e8, aj, ak, e9, bP, fa, bQ, fb, al, Q int32
	var fc, bR, fd, bS, fe, ff, e, fg, fh, bT, am, bU, bV, aW, an, fi int32
	var fj, bW, fk, bX, bY, bZ, fl, fm, fn, fo, fp, fq, ao, fr, fs, ft int32
	var fu, aX, fv, b0, ap, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, fw int32
	var aY, fx, aZ, cb, fy, cc, fz, cd, ce, cf, cg, ch, ci, fA, cj, fB int32
	var fC, fD, fE, fF, ck, fG, fH, a0, cl, fI, fJ, fK, fL, fM, fN, fO int32
	var cm, fP, fQ, aq, fR, a1, a2, fS, cn, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, co, f1, f2, f3, f4, f5, u, v, w, x, y, z, A, f6, f7 int32
	var f8, f9, ga, gb, f, gc, gd, ge int32
	var cp int64
	g = 0
	cq = m.G1
	if cq == 2 {
		goto j
	}
	i = l0
	ar = l1
	a3 = g
	a4 = g
	a5 = g
	a6 = g
	a7 = g
	j = g
	k = g
k:
	cE = m.G1
	if cE == 2 {
		goto l
	}
	l = g
m:
	cL = m.G1
	if cL == 0 {
		goto n
	}
	B = a3
	c = a4
	C = a5
	h = a6
	D = a7
o:
	cN = m.G1
	if cN == 0 {
		goto p
	}
	R = B
	r = C
q:
	cO = m.G1
	ba = 0
	if base.B2i32(cO == ba)|base.B2i32(l == ba) != 0 {
		goto r
	}
	H = R
s:
	dz = m.G1
	if dz == 0 {
		goto t
	}
	Z = i
u:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	aI = Z
w:
	d8 = m.G1
	if d8 == 0 {
		bF = aI
		bG = H
		bH = r
		goto x
	}
	bt = aI
	aJ = H
	ad = r
y:
	d9 = m.G1
	if d9 == 0 {
		goto z
	}
	aK = bt
	J = aJ
A:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	bC = aK
C:
	eH = m.G1
	if eH == 0 {
		goto D
	}
	bE = bC
E:
	bF = bE
	bG = J
	bH = ad
x:
	eI = m.G1
	if eI != 0 {
		goto F
	}
	bI = 0
G:
	s = bI
	t = bG
	L = bH
	aQ = h
	aR = j
	aS = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	N = aR
J:
	eM = m.G1
	if eM != 0 {
		goto K
	}
	bJ = 0
	eN = *(*int32)(unsafe.Add(a, uint32(t)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(eO+80)))
	bL = bJ
	O = bK
	bM = base.B2i32(bK == bJ)
L:
	eP = m.G1
	if bM|eP == 0 {
		goto M
	}
	ah = bL
N:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	aX = ah
Q:
	fv = m.G1
	if fv == 0 {
		goto R
	}
	b2 = s
	b3 = t
	b4 = L
S:
	b5 = b2
	b6 = b3
	b7 = b4
	b8 = aX
	b9 = N
	ca = O
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	cd = b5
	ce = b6
	cf = b7
	cg = b8
	ch = b9
	ci = ca
V:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	f5 = m.G1
	if f5 == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
j:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 36
	cu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = cv
	ar = cD
	a3 = cw
	a4 = cx
	a5 = cy
	a6 = cz
	a7 = cA
	j = cB
	k = cC
	goto k
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = A
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 36
	m.StepsLeft = b
	return
l:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	l = cK
	goto m
n:
	cM = m.G0
	as = cM - 16
	m.G0 = as
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	B = as
	c = a9
	C = base.B2i32(uint32(a9) < 256)
	h = a8
	D = as
	goto o
p:
	if C != 0 {
		bt = i
		aJ = B
		ad = C
		goto y
	}
	if 1073741824 <= uint32(c) {
		cd = i
		ce = B
		cf = C
		cg = h
		ch = j
		ci = k
		goto V
	}
	R = c << 2
	r = B + 12
	goto q
r:
	E = 0
	cP = m.G1
	if cP == 2 {
		goto Z
	}
	at = r
	F = R
	au = 1
	bb = E
	bc = E
	S = E
	T = E
aa:
	c1 = m.G1
	if c1 == 2 {
		goto ab
	}
	U = E
ac:
	c8 = m.G1
	if c8 == 0 {
		goto ad
	}
	V = bb
	W = bc
ae:
	da = m.G1
	if da == 0 {
		goto af
	}
	X = at
ag:
	dc = m.G1
	be = 0
	if base.B2i32(dc == be)|base.B2i32(U == be) != 0 {
		goto ah
	}
ai:
	de = m.G1
	if de == 0 {
		goto aj
	}
	G = X
ak:
	df = m.G1
	if df == 0 {
		goto al
	}
	Y = V
am:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(U == 1) != 0 {
		goto an
	}
	o = Y
ao:
	dj = m.G1
	if dj == 0 {
		goto ap
	}
	av = S
	aw = T
aq:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(U == 2) != 0 {
		goto ar
	}
	ax = G
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dy = m.G1
	if dy == 1 {
		u = i
		v = R
		w = r
		x = h
		y = j
		z = k
		A = 0
		goto a
	}
	H = bl
	goto s
Z:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 28
	cT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = cU
	F = c0
	au = cV
	bb = cW
	bc = cX
	S = cY
	T = cZ
	goto aa
c:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aC
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aB
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 28
	bl = 0
	goto d
ab:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	U = c7
	goto ac
ad:
	c9 = m.G0
	bd = c9 - 16
	m.G0 = bd
	V = base.B2i32(0 <= F)
	W = bd
	goto ae
af:
	if V != 0 {
		G = at
		goto ak
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	X = db
	goto ag
ah:
	bf = 0
	m.StepsLeft = b - 1
	Fn5036(m, X, 25356664, bf)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ay = X
		az = V
		aA = S
		aB = T
		aC = bf
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	bg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bg
	Y = bg
	goto am
an:
	bh = 0
	m.StepsLeft = b - 1
	dh = Fn5598(m, Y, bh, 32794, 1610612736, bh, 16)
	a = m.M
	b = m.StepsLeft
	bi = 1
	di = m.G1
	if di == bi {
		ay = G
		az = Y
		aA = S
		aB = T
		aC = bi
		goto c
	}
	o = dh
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5608(m, o)
	a = m.M
	b = m.StepsLeft
	bj = o + 12
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(dk)
	bk = o + 4
	*(*int64)(unsafe.Add(a, uint32(bk))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	av = bj
	aw = bk
	goto aq
ar:
	m.StepsLeft = b - 1
	dm = Fn5775(m, F)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		ay = G
		az = o
		aA = av
		aB = aw
		aC = 2
		goto c
	}
	ax = dm
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = F
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(au)
	m.G0 = W + 16
	bl = ax
	goto d
t:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = dA
	goto u
v:
	bm = 0
	dC = m.G1
	if dC == 2 {
		goto au
	}
	aD = Z
	aE = 3392
	ab = H
	bn = bm
av:
	dL = m.G1
	if dL == 2 {
		goto aw
	}
	bo = bm
ax:
	dS = m.G1
	if dS == 0 {
		goto ay
	}
	aF = aE
	aG = bn
az:
	dU = m.G1
	bp = 0
	if base.B2i32(dU == bp)|base.B2i32(bo == bp) != 0 {
		goto aA
	}
	bq = ab
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	d7 = m.G1
	if d7 == bs {
		u = Z
		v = H
		w = r
		x = h
		y = j
		z = k
		A = bs
		goto a
	}
	aI = br
	goto w
au:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aa)))
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aD = dH
	aE = dI
	ab = dJ
	bn = dK
	goto av
aD:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aH
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aG
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	br = 0
	goto e
aw:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bo = dR
	goto ax
ay:
	dT = m.G0
	I = dT - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aE
	aF = I + 8
	aG = I
	goto az
aA:
	aH = 0
	m.StepsLeft = b - 1
	dV = Fn9403(m, aD, 4430, aH, aF, aH)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aD
	}
	bq = dV
	goto aB
aC:
	m.G0 = aG + 16
	br = bq
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	bu = (c<<2 + 15) & -16
	bv = aJ - bu
	m.G0 = bv
	aK = bu
	J = bv
	goto A
B:
	bw = 0
	eb = m.G1
	if eb == 2 {
		goto aE
	}
	aL = h
	aM = 3392
	af = J
	bx = bw
aF:
	ek = m.G1
	if ek == 2 {
		goto aG
	}
	by = bw
aH:
	er = m.G1
	if er == 0 {
		goto aI
	}
	aN = aM
	aO = bx
aJ:
	et = m.G1
	bz = 0
	if base.B2i32(et == bz)|base.B2i32(by == bz) != 0 {
		goto aK
	}
	bA = af
aL:
	ew = m.G1
	if ew == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eG = m.G1
	if eG == 1 {
		u = aK
		v = J
		w = ad
		x = h
		y = j
		z = k
		A = 2
		goto a
	}
	bC = bB
	goto C
aE:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	eh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aL = eg
	aM = eh
	af = ei
	bx = ej
	goto aF
aN:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = aP
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aO
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bB = 0
	goto f
aG:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	by = eq
	goto aH
aI:
	es = m.G0
	K = es - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aM
	aN = K + 8
	aO = K
	goto aJ
aK:
	aP = 0
	m.StepsLeft = b - 1
	eu = Fn9403(m, aL, 4430, aP, aN, aP)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto aN
	}
	bA = eu
	goto aL
aM:
	m.G0 = aO + 16
	bB = bA
	goto f
D:
	bD = base.B2i32(c == 0)
	if c == 0 {
		b5 = bD
		b6 = J
		b7 = ad
		b8 = h
		b9 = j
		ca = k
		goto T
	}
	bE = bD
	goto E
F:
	bI = bF
	goto G
I:
	m.StepsLeft = b - 1
	eK = Fn6764(m, ar, s)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		u = s
		v = t
		w = L
		x = aQ
		y = aR
		z = aS
		A = 3
		goto a
	}
	N = eK
	goto J
K:
	bL = aQ
	O = aS
	bM = L
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aT == 2 {
		aX = aT
		goto Q
	}
	ah = aT
	goto N
O:
	aU = 0
	eR = m.G1
	if eR == 2 {
		goto aO
	}
	P = N
	q = ah
	bN = aU
	bO = aU
aP:
	e0 = m.G1
	if e0 == 2 {
		goto aQ
	}
	aV = aU
aR:
	e7 = m.G1
	if e7 == 0 {
		goto aS
	}
	aj = bN
	ak = bO
aT:
	e9 = m.G1
	if e9 == 0 {
		goto aU
	}
	al = aj
	Q = ak
aV:
	fc = m.G1
	if Q != 0 {
		goto aW
	}
	bR = 1
aX:
	if bR == 0 {
		aW = al
		an = Q
		goto g
	}
	fd = m.G1
	bS = 0
	if base.B2i32(fd == bS)|base.B2i32(aV == bS) != 0 {
		goto aY
	}
	e = al
aZ:
	fg = m.G1
	if fg == 0 {
		goto a0
	}
	bV = Q
a1:
	aW = e
	an = bV
g:
	fi = m.G1
	if fi == 0 {
		goto a2
	}
a3:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aV == 1) != 0 {
		goto a4
	}
b:
	fu = m.G1
	if fu == 1 {
		u = s
		v = t
		w = L
		x = ah
		y = N
		z = O
		A = 4
		goto a
	}
	goto P
aO:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	P = eW
	q = eX
	bN = eZ
	bO = eY
	goto aP
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bZ
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = P
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bX
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto b
aQ:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aV = e6
	goto aR
aS:
	e8 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aj = q & -3
	ak = e8
	goto aT
aU:
	if aj == 0 {
		goto a5
	}
	bQ = aj
a6:
	fb = *(*int32)(unsafe.Add(a, uint32(ak+80)))
	al = bQ
	Q = fb
	goto aV
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(ak+80)))
	fa = base.B2i32(bP == 0)
	if bP == 0 {
		goto b
	}
	bQ = fa
	goto a6
aW:
	bR = fc
	goto aX
aY:
	m.StepsLeft = b - 1
	fe = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bX = al
		bY = Q
		bZ = 0
		goto h
	}
	e = fe
	goto aZ
a0:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(e))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cp
	fh = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bT = fh + 80
	am = *(*int32)(unsafe.Add(a, uint32(bT)))
	if am != 0 {
		goto a7
	}
	bU = e
a8:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if am == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn5800(m, e, 24)
	a = m.M
	b = m.StepsLeft
	bV = am
	goto a1
a7:
	bU = am
	goto a8
a9:
	aW = e
	an = e
	goto g
a2:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = q
	if q == 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5606(m, P, q)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fk = m.G1
	if fk == bW {
		bX = aW
		bY = an
		bZ = bW
		goto h
	}
	goto b
R:
	b0 = t + 4
	ap = s + 1
	b1 = base.B2i32(c != ap)
	if c != ap {
		s = ap
		t = b0
		L = b1
		aQ = aX
		aR = N
		aS = O
		goto H
	}
	b2 = ap
	b3 = b0
	b4 = b1
	goto S
U:
	aY = D + 12
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fx == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = cb
	if aZ == cb {
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	cc = aZ + 4
	fz = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(cc))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, fz, fy)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = D + 16
	m.StepsLeft = b
	return
W:
	cj = 0
	fB = m.G1
	if fB == 2 {
		goto ba
	}
	a0 = c
	cl = cj
bb:
	fI = m.G1
	if fI == 2 {
		goto bc
	}
	cm = cj
bd:
	fP = m.G1
	if fP == 0 {
		goto be
	}
	a1 = a0
	a2 = cl
bf:
	fS = m.G1
	cn = 0
	if base.B2i32(fS == cn)|base.B2i32(cm == cn) != 0 {
		goto bg
	}
bh:
	fU = m.G1
	if fU == 0 {
		goto bi
	}
bj:
	f4 = m.G1
	if f4 == 1 {
		u = cd
		v = ce
		w = cf
		x = cg
		y = ch
		z = ci
		A = 5
		goto a
	}
	goto X
ba:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(ck)))
	fH = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	a0 = fG
	cl = fH
	goto bb
bk:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a1
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = a2
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	goto bj
bc:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cm = fO
	goto bd
be:
	fQ = m.G0
	aq = fQ - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 4
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = fR
	a2 = aq
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5036(m, a1, 25349837, a2)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bk
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var e, N, aH, aI, aJ, aK, aL, x, aM, bU, bV, bW, bX, bY, bZ, b0 int32
	var y, b1, b2, O, aN, z, P, Q, h, l, b3, aO, aP, R, aQ, p int32
	var b4, aR, S, aS, aT, T, A, U, aU, V, aV, aW, aX, q, c, B int32
	var n, r, b5, s, t, b6, aY, u, b7, b8, b9, ca, cb, i, cc, cd int32
	var ce, cf, cg, ch, ci, W, v, X, aZ, a0, C, D, cj, ck, cl, cm int32
	var cn, co, cp, E, cq, cr, a1, F, G, cs, ct, H, cu, a2, a3, cv int32
	var cw, w, cx, a4, I, cy, a5, cz, a6, cA, j, cB, a7, cC, a8, Y int32
	var Z, cD, cE, cF, aa, cG, ab, ac, ad, ae, af, cH, cI, cJ, cK, cL int32
	var cM, k, cN, cO, cP, a9, cQ, ag, cR, ah, ai, ba, cS, aj, bb, bc int32
	var bd, ak, cT, al, o, J, be, cU, cV, cW, cX, cY, cZ, am, bf, an int32
	var bg, bh, bi, bj, ao, ap, aq, ar, K, c0, c1, bk, c2, bl, c3, as int32
	var c4, at, bm, c5, bn, c6, bo, bp, bq, br, bs, au, bt, c7, bu, bv int32
	var av, bw, bx, by, bz, c8, bA, c9, da, db, dc, dd, bB, de, df, aw int32
	var bC, dg, dh, di, dj, dk, dl, dm, bD, dn, do, L, dp, ax, ay, dq int32
	var bE, dr, ds, dt, du, dv, dw, dx, dy, bF, dz, dA, dB, dC, dD, az int32
	var aA, aB, aC, aD, aE, aF, aG, dE, dF, dG, dH, dI, dJ, f, dK, dL int32
	var dM int32
	g = 0
	bG = m.G1
	if bG == 2 {
		goto e
	}
	e = l0
	N = l1
	aH = g
	aI = g
	aJ = g
	aK = g
	aL = g
	x = g
	aM = g
f:
	bU = m.G1
	if bU == 2 {
		goto g
	}
	y = g
h:
	b1 = m.G1
	if b1 == 0 {
		goto i
	}
	z = aH
	P = aI
	Q = aJ
	h = aK
	l = aM
j:
	b3 = m.G1
	if b3 == 0 {
		goto k
	}
	q = z
	c = P
	B = Q
	n = aL
	r = x
l:
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	s = q
	t = B
n:
	b6 = m.G1
	aY = 0
	if base.B2i32(b6 == aY)|base.B2i32(y == aY) != 0 {
		goto o
	}
	ag = r
p:
	cR = m.G1
	if cR == 0 {
		bc = s
		bd = t
		ak = ag
		goto q
	}
	ah = s
	ai = t
	ba = ag
r:
	cS = m.G1
	if cS == 0 {
		goto s
	}
	bb = ba
t:
	bc = ah
	bd = ai
	ak = bb
q:
	cT = m.G1
	if cT == 0 {
		goto u
	}
	bg = e
	bh = bc
	bi = bd
	bj = h
v:
	ao = bg
	ap = bh
	aq = bi
	ar = bj
	K = ak
w:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(y == 1) != 0 {
		goto x
	}
	bl = n
y:
	c3 = m.G1
	if c3 == 0 {
		goto z
	}
A:
	bo = ao
	bp = ap
	bq = c
	br = aq
	bs = ar
	au = bl
	bt = K
B:
	c7 = m.G1
	if c7 == 0 {
		goto C
	}
	bu = bo
	bv = bp
	av = bq
	bw = br
	bx = bs
	by = au
	bz = bt
D:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(y == 2) != 0 {
		goto E
	}
F:
	dD = m.G1
	if dD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 36
	bK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = bL
	N = bT
	aH = bM
	aI = bN
	aJ = bO
	aK = bP
	aL = bR
	x = bS
	aM = bQ
	goto f
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aG
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aF
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 36
	m.StepsLeft = b
	return 0
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	y = b0
	goto h
i:
	b2 = m.G0
	O = b2 - 16
	m.G0 = O
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	z = base.B2i32(aN != 37)
	P = 1
	Q = aN
	h = O
	l = O
	goto j
k:
	if z == 0 {
		goto H
	}
	aT = z
	T = P
	A = Q
	U = x
I:
	aU = 0
	if A != 42 {
		bo = e
		bp = aT
		bq = T
		br = A
		bs = h
		au = aU
		bt = U
		goto B
	}
	V = T
	aV = A
	aW = aU
	aX = U
J:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	q = base.B2i32(uint32(V) < 256)
	c = V
	B = aV
	n = aW
	r = aX
	goto l
H:
	aO = 1
	aP = e
	R = aO
	aQ = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	b4 = base.B2i32(p == 0)
	if p == 0 {
		V = R
		aV = b4
		aW = aO
		aX = aQ
		goto J
	}
	aR = R + 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aS = base.B2i32(S == 37)
	if S == 37 {
		aP = p
		R = aR
		aQ = aS
		goto K
	}
	aT = p
	T = aR
	A = S
	U = aS
	goto I
m:
	if q != 0 {
		ah = q
		ai = B
		ba = r
		goto r
	}
	if 1073741824 <= uint32(c) {
		bu = e
		bv = q
		av = c
		bw = B
		bx = h
		by = n
		bz = r
		goto D
	}
	s = l + 12
	t = c << 2
	goto n
o:
	u = 0
	b7 = m.G1
	if b7 == 2 {
		goto L
	}
	W = s
	v = t
	X = 1
	aZ = u
	a0 = u
	C = u
	D = u
M:
	cj = m.G1
	if cj == 2 {
		goto N
	}
	E = u
O:
	cq = m.G1
	if cq == 0 {
		goto P
	}
	F = aZ
	G = a0
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	H = W
S:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(E == a2) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	w = H
W:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	I = F
Y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(E == 1) != 0 {
		goto Z
	}
	j = I
aa:
	cB = m.G1
	if cB == 0 {
		goto ab
	}
	Y = C
	Z = D
ac:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(E == 2) != 0 {
		goto ad
	}
	aa = w
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = m.G1
	if cQ == 1 {
		az = e
		aA = s
		aB = c
		aC = t
		aD = h
		aE = n
		aF = r
		aG = 0
		goto a
	}
	ag = a9
	goto p
L:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = cc
	v = ci
	X = cd
	aZ = ce
	a0 = cf
	C = cg
	D = ch
	goto M
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = af
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ae
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	a9 = 0
	goto c
N:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	E = cp
	goto O
P:
	cr = m.G0
	a1 = cr - 16
	m.G0 = a1
	F = base.B2i32(0 <= v)
	G = a1
	goto Q
R:
	if F != 0 {
		w = W
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ct
	goto S
T:
	a3 = 0
	m.StepsLeft = b - 1
	Fn5036(m, H, 25356664, a3)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		ab = H
		ac = F
		ad = C
		ae = D
		af = a3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	a4 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a4
	I = a4
	goto Y
Z:
	a5 = 0
	m.StepsLeft = b - 1
	cz = Fn5598(m, I, a5, 32794, 1610612736, a5, 16)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cA = m.G1
	if cA == a6 {
		ab = w
		ac = I
		ad = C
		ae = D
		af = a6
		goto b
	}
	j = cz
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5608(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = j + 12
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cC)
	a8 = j + 4
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	Y = a7
	Z = a8
	goto ac
ad:
	m.StepsLeft = b - 1
	cE = Fn5775(m, v)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ab = w
		ac = j
		ad = Y
		ae = Z
		af = 2
		goto b
	}
	aa = cE
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = v
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(X)
	m.G0 = G + 16
	a9 = aa
	goto c
s:
	aj = h - (c<<2+15)&-16
	m.G0 = aj
	if c == 0 {
		ao = e
		ap = ah
		aq = ai
		ar = h
		K = aj
		goto w
	}
	bb = aj
	goto t
u:
	al = *(*int32)(unsafe.Add(a, uint32(N+84)))
	o = e
	J = ak + c<<2 - 4
	be = c
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if cU == 42 {
		goto ah
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cY = *(*int32)(unsafe.Add(a, uint32(al+cX<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o+16)))
	am = cZ
ai:
	bf = J - 4
	an = be - 1
	if an != 0 {
		o = am
		J = bf
		be = an
		goto ag
	}
	bg = am
	bh = bf
	bi = an
	bj = al
	goto v
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(o+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(al+cV<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	am = o
	goto ai
x:
	m.StepsLeft = b - 1
	c1 = Fn5192(m, n, K, c)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c2 = m.G1
	if c2 == bk {
		az = ao
		aA = ap
		aB = c
		aC = aq
		aD = ar
		aE = n
		aF = K
		aG = bk
		goto a
	}
	bl = c1
	goto y
z:
	as = l + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c4 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bm
	if at == bm {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at+8)))
	bn = at + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, c6, c5)
	a = m.M
	b = m.StepsLeft
d:
	goto A
C:
	m.G0 = l + 16
	m.StepsLeft = b
	return au
E:
	bA = 0
	c9 = m.G1
	if c9 == 2 {
		goto aj
	}
	aw = av
	bC = bA
ak:
	dg = m.G1
	if dg == 2 {
		goto al
	}
	bD = bA
am:
	dn = m.G1
	if dn == 0 {
		goto an
	}
	ax = aw
	ay = bC
ao:
	dq = m.G1
	bE = 0
	if base.B2i32(dq == bE)|base.B2i32(bD == bE) != 0 {
		goto ap
	}
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
as:
	dC = m.G1
	if dC == 1 {
		az = bu
		aA = bv
		aB = av
		aC = bw
		aD = bx
		aE = by
		aF = bz
		aG = 2
		goto a
	}
	goto F
aj:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	df = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aw = de
	bC = df
	goto ak
at:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ax
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ay
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	goto as
al:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bD = dm
	goto am
an:
	do = m.G0
	L = do - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 4
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = dp
	ay = L
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25349837, ay)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, c int32
	var h, d, Q, R, S, T, U, aw, ax, ay, az, aA, aB, aC, i, aD int32
	var aE, V, aF, W, H, I, X, aG, aH, Y, A, k, t, u, v, aI int32
	var Z, aJ, aK, B, aL, aM, aa, aN, C, aO, ab, aP, aQ, f, aR, aS int32
	var ac, ad, aT, D, E, w, aU, ae, aV, aW, x, aX, J, K, aY, aZ int32
	var y, F, G, L, a0, af, a1, a2, z, a3, N, O, ag, a4, a5, a6 int32
	var a7, ah, a8, P, a9, ba, ai, bb, bc, bd, l, n, o, p, q, r int32
	var s, be, bf, bg, bh, bi, bj, g, bk, bl, bm int32
	j = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	h = l1
	d = l2
	Q = j
	R = j
	S = j
	T = j
	U = j
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	i = j
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	A = Q
	k = R
	t = S
	u = T
	v = U
j:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(i == Z) != 0 {
		goto k
	}
	B = A
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	C = B
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	f = C
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	D = k
	E = t
	w = v
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	x = D
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	y = h
	F = d
	G = x
	L = E
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 4) != 0 {
		goto w
	}
	z = F
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = y
	ag = G
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 5) != 0 {
		goto C
	}
b:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ao
	h = av
	d = ap
	Q = aq
	R = ar
	S = as
	T = at
	U = au
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 32
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto h
i:
	aE = m.G0
	V = aE - 16
	m.G0 = V
	if d != 0 {
		goto F
	}
	W = -1
G:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I+86))))
	aG = base.B2i32(X&32 == H)
	if X&32 == H {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I+104)))
	Y = aH
I:
	A = Y
	k = W
	t = aG
	u = V
	v = I
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aF >> 15
	goto G
H:
	Y = H
	goto I
k:
	m.StepsLeft = b - 1
	aJ = Fn6814(m, A)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = h
		n = d
		o = A
		p = k
		q = t
		r = v
		s = 0
		goto a
	}
	B = aJ
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn9472(m, B)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aN = m.G1
	if aN == aa {
		l = h
		n = d
		o = B
		p = k
		q = t
		r = v
		s = aa
		goto a
	}
	C = aM
	goto n
o:
	ab = 2
	m.StepsLeft = b - 1
	aP = Fn6919(m, c, d, C, c, ab, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		l = h
		n = d
		o = C
		p = k
		q = t
		r = v
		s = ab
		goto a
	}
	f = aP
	goto p
q:
	if d != 0 {
		goto J
	}
	ac = -1
K:
	ad = d + 20
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	D = ac
	E = aT
	w = ad
	goto r
J:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aS >> 15
	goto K
s:
	ae = 1
	m.StepsLeft = b - 1
	aV = Fn6736(m, c, D, E, 16, ae, u)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == ae {
		l = h
		n = d
		o = f
		p = D
		q = E
		r = w
		s = 3
		goto a
	}
	x = aV
	goto t
u:
	J = h + 12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	*(*int32)(unsafe.Add(a, uint32(K+4))) = x
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	y = J
	F = aZ >> 15
	G = aY
	L = K
	goto v
w:
	af = 1
	m.StepsLeft = b - 1
	a1 = Fn6800(m, c, F, G, 167, af, f, 9, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == af {
		l = y
		n = F
		o = f
		p = G
		q = L
		r = w
		s = 4
		goto a
	}
	z = a1
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = N
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(N+4))) = z
	O = base.B2i32(f == 0)
	ag = N
	goto z
A:
	if O != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn5606(m, c, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = O
		n = z
		o = f
		p = ag
		q = L
		r = w
		s = 5
		goto a
	}
	goto b
D:
	ah = c + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P+84))))
	switch a9 & 31 {
	case 0, 3:
		goto L
	default:
	}
c:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd & -33554433
M:
	m.G0 = u + 16
	goto E
L:
	ba = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ba != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+80)))
	if ai != 0 {
		goto N
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bc | 33554432
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bb != 2 {
		goto c
	}
	goto d
	goto d
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, g, l, f, t, n, h, K, L, u, N, as, at, au, av, aw int32
	var ax, ay, o, az, aA, O, v, k, aB, aC, aD, w, x, p, aE, P int32
	var aF, aG, b, aH, aI, Q, R, S, aJ, T, aK, U, aL, q, y, r int32
	var aM, z, aN, aO, i, aP, V, A, W, B, X, aQ, Y, aR, C, D int32
	var Z, s, aS, aa, aT, aU, ab, aV, E, F, G, H, I, J, aW, aX int32
	var aY, aZ, a0, a1, e, a2, a3, a4 int32
	var ac int64
	j = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	l = l1
	f = l2
	t = l3
	n = l4
	h = l5
	K = j
	L = j
	u = j
	N = j
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	o = j
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	v = L
	k = N
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	x = K
	p = v
j:
	aE = m.G1
	P = 0
	if base.B2i32(aE == P)|base.B2i32(o == P) != 0 {
		goto k
	}
	b = x
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	q = h
	y = p
	r = u
n:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	i = q
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = f
	D = i
	Z = y
	s = r
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
b:
	aV = m.G1
	if aV == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 40
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ai
	l = ar
	f = aj
	t = ak
	n = al
	h = am
	K = an
	L = ao
	u = ap
	N = aq
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = J
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 40
	m.StepsLeft = c
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = ay
	goto f
g:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	v = base.B2i32(f == 0)
	k = O
	goto h
i:
	if v != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aC&16 != 0 {
		goto x
	}
	w = 0
y:
	x = w
	p = w + 44
	goto j
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	w = aD
	goto y
k:
	m.StepsLeft = c - 1
	aF = Fn6737(m, p, 36)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		E = f
		F = h
		G = x
		H = p
		I = u
		J = 0
		goto a
	}
	b = aF
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Q = aI + 68
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	ac = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ac
	*(*int64)(unsafe.Add(a, uint32(b+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+12))) = R
	S = b + 32
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = aJ & 192
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if h != 0 {
		goto z
	}
	U = -1
A:
	aL = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	q = aL
	y = T
	r = U
	goto n
z:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	U = aK >> 15
	goto A
o:
	z = 1
	m.StepsLeft = c - 1
	aN = Fn6736(m, g, r, q, 23, z, k)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == z {
		E = f
		F = q
		G = b
		H = y
		I = r
		J = z
		goto a
	}
	i = aN
	goto p
q:
	V = 8
	A = l + 12
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i+V))) = W
	B = 4
	*(*int32)(unsafe.Add(a, uint32(W+B))) = i
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(f+V))) = i
	X = b + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	*(*int32)(unsafe.Add(a, uint32(i+B))) = f
	aR = *(*int32)(unsafe.Add(a, uint32(n+20)))
	C = aR
	D = n + B
	Z = Y
	s = A
	goto r
s:
	aa = 1
	m.StepsLeft = c - 1
	Fn6934(m, g, l, D, C, aa, 25262482, t)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == aa {
		E = C
		F = D
		G = b
		H = Z
		I = s
		J = 2
		goto a
	}
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = b
	goto b
v:
	m.G0 = k + 16
	goto w
}
func Fn7641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, ac, e, aE, q, br int32
	var bs, bt, bu, bv, bw, bx, d, by, bz, C, D, c, bA, aF, bB, bC int32
	var r, bD, bE, bF, bG, t, E, u, bH, ad, bI, bJ, aG, ae, bK, F int32
	var bL, bM, bN, bO, bP, G, bQ, bR, bS, aH, aI, aJ, bT, bU, bV, bW int32
	var bX, bY, bZ, af, b0, b1, ag, aK, b2, H, I, ah, b3, aL, b4, b5 int32
	var f, b6, ai, b7, b8, b9, aM, ca, cb, aN, aO, aP, cc, cd, ce, cf int32
	var cg, ch, J, ci, cj, ck, aQ, cl, aj, cm, aR, K, L, cn, co, v int32
	var cp, ak, cq, cr, N, cs, ct, cu, cv, cw, O, cx, cy, cz, aS, aT int32
	var aU, cA, cB, cC, cD, cE, cF, cG, al, cH, cI, am, aV, cJ, P, Q int32
	var an, cK, aW, cL, cM, g, cN, ao, cO, cP, cQ, aX, cR, cS, aY, aZ int32
	var a0, cT, cU, cV, cW, cX, cY, R, cZ, c0, c1, a1, c2, ap, c3, aq int32
	var S, ar, c4, a2, as, a3, a4, T, w, x, c5, c6, U, y, c7, c8 int32
	var c9, z, da, db, dc, a5, at, dd, de, df, dg, dh, au, di, dj, dk int32
	var o, a6, a7, dl, dm, dn, do, dp, dq, dr, av, ds, dt, a8, aw, V int32
	var du, dv, W, dw, a9, dx, dy, ax, dz, dA, X, dB, ba, dC, dD, ay int32
	var dE, bb, bc, bd, be, dF, dG, dH, dI, dJ, dK, az, dL, dM, dN, dO int32
	var dP, bf, bg, dQ, dR, Y, dS, dT, dU, bh, h, dV, i, j, k, l int32
	var dW, dX, dY, dZ, d0, d1, A, d2, d3, d4 int32
	var d5, p, d6, Z, d7, aA, aB, d8, aa, d9, aC, aD, B, n float64
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto m
	}
	ac = l0
	e = l1
	aE = ab
	p = float64(0)
	q = ab
n:
	br = m.G1
	if br == 2 {
		goto o
	}
	d = ab
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	D = ac
	c = aE
r:
	bA = m.G1
	aF = 0
	if base.B2i32(bA == aF)|base.B2i32(d == aF) != 0 {
		goto s
	}
	r = D
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	t = r
	E = e
	u = q
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	Z = p
z:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	ae = E
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aj = t
D:
	cm = m.G1
	if cm == 0 {
		h = aj
		goto b
	}
	aR = aj
	K = ae
	aB = Z
	L = u
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	v = aR
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	aa = aB
I:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	ap = v
K:
	c3 = m.G1
	if c3 == 0 {
		h = ap
		goto b
	}
	aq = ap
	S = K
	aD = aa
	ar = L
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	a3 = aq
	a4 = ar
N:
	T = a3
	w = S
	B = aD
	x = a4
e:
	c5 = m.G1
	if c5 == 0 {
		goto O
	}
	U = T
	y = w
P:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	z = U
R:
	da = m.G1
	if da == 0 {
		goto S
	}
T:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	dP = m.G1
	if dP == 0 {
		h = z
		goto b
	}
	bf = z
	bg = y
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	Y = bf
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	bh = Y
aa:
	h = bh
b:
	dV = m.G1
	if dV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d5 = *(*float64)(unsafe.Add(a, uint32(s)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = bn
	e = bq
	aE = bo
	p = d5
	q = bp
	goto n
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = l
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = n
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	m.StepsLeft = b
	return 0
o:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = bx
	goto p
q:
	bz = m.G0
	C = bz - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ac
	D = C + 12
	c = C
	goto r
s:
	m.StepsLeft = b - 1
	bB = Fn7642(m, D, e)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = D
		j = e
		n = p
		k = q
		l = 0
		goto a
	}
	r = bB
	goto t
u:
	switch r {
	case 0:
		aq = r
		S = e
		aD = p
		ar = q
		goto L
	default:
		T = r
		w = e
		B = p
		x = q
		goto e
	case 4:
		goto ac
	case 5:
	}
	goto v
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = bE
	goto b
w:
	if e != 0 {
		aR = r
		K = e
		aB = p
		L = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 2
	E = bG
	u = c + 8
	goto x
y:
	ad = 1
	m.StepsLeft = b - 1
	d6 = Fn7639(m, E, ad, 0, u)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ad {
		i = t
		j = E
		n = p
		k = u
		l = ad
		goto a
	}
	Z = d6
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != 0 {
		h = t
		goto b
	}
	ae = aG
	goto B
C:
	F = 0
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	aA = Z
	aH = F
	aI = F
	aJ = F
ae:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	af = F
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	H = aH
	I = aI
	ah = aJ
ai:
	b3 = m.G1
	aL = 0
	if base.B2i32(b3 == aL)|base.B2i32(af == aL) != 0 {
		goto aj
	}
	f = H
ak:
	b6 = m.G1
	if b6 == 0 {
		goto al
	}
	ai = I
am:
	b7 = m.G1
	if b7 == 0 {
		goto an
	}
ao:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(af == 1) != 0 {
		goto ap
	}
c:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		i = t
		j = ae
		n = Z
		k = u
		l = 2
		goto a
	}
	aj = aQ
	goto D
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	d7 = *(*float64)(unsafe.Add(a, uint32(G)))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aA = d7
	aH = bS
	aI = bQ
	aJ = bR
	goto ae
g:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aP
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*float64)(unsafe.Add(a, uint32(J))) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ah
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	aQ = 0
	goto f
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	af = bZ
	goto ag
ah:
	b1 = m.G0
	ag = b1 - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	aK = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aK
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	H = aK
	I = b2
	ah = ag
	goto ai
aj:
	m.StepsLeft = b - 1
	b4 = Fn5601(m, H, I, 4, 20)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aN = H
		aO = I
		aP = 0
		goto g
	}
	f = b4
	goto ak
al:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = aA
	ai = base.B2i32(f == 0)
	goto am
an:
	if ai != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b8&8 != 0 {
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10560(m, f)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ca = m.G1
	if ca == aM {
		aN = f
		aO = ai
		aP = aM
		goto g
	}
	goto c
aq:
	m.G0 = ah + 16
	aQ = f
	goto f
F:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = co
	goto G
H:
	ak = 1
	m.StepsLeft = b - 1
	d8 = Fn7639(m, v, ak, ak, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == ak {
		i = v
		j = K
		n = aB
		k = L
		l = 3
		goto a
	}
	aa = d8
	goto I
J:
	N = 0
	cs = m.G1
	if cs == 2 {
		goto ar
	}
	aC = aa
	aS = N
	aT = N
	aU = N
as:
	cA = m.G1
	if cA == 2 {
		goto at
	}
	al = N
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	P = aS
	Q = aT
	an = aU
aw:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(al == aW) != 0 {
		goto ax
	}
	g = P
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	ao = Q
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(al == 1) != 0 {
		goto aD
	}
d:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		i = v
		j = K
		n = aa
		k = L
		l = 4
		goto a
	}
	ap = a1
	goto K
ar:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cw)))
	d9 = *(*float64)(unsafe.Add(a, uint32(O)))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = d9
	aS = cz
	aT = cx
	aU = cy
	goto as
i:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*float64)(unsafe.Add(a, uint32(R))) = aC
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = an
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	a1 = 0
	goto h
at:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	al = cG
	goto au
av:
	cI = m.G0
	am = cI - 16
	m.G0 = am
	m.StepsLeft = b - 1
	aV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aV
	cJ = *(*int32)(unsafe.Add(a, _consts[30]))
	P = aV
	Q = cJ
	an = am
	goto aw
ax:
	m.StepsLeft = b - 1
	cL = Fn5601(m, P, Q, 4, 20)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aY = P
		aZ = Q
		a0 = 0
		goto i
	}
	g = cL
	goto ay
az:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aC
	ao = base.B2i32(g == 0)
	goto aA
aB:
	if ao != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cP&8 != 0 {
		goto d
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn10560(m, g)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cR = m.G1
	if cR == aX {
		aY = g
		aZ = ao
		a0 = aX
		goto i
	}
	goto d
aE:
	m.G0 = an + 16
	a1 = g
	goto h
M:
	if S != 0 {
		T = aq
		w = S
		B = aD
		x = ar
		goto e
	}
	a2 = 2
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(as == 0)|as&3 != 0 {
		h = a2
		goto b
	}
	a3 = a2
	a4 = as
	goto N
O:
	if w != 0 {
		bf = T
		bg = w
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = c6
	y = c + 4
	goto P
Q:
	m.StepsLeft = b - 1
	c8 = Fn5252(m, 3675, U, y)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = U
		j = y
		n = B
		k = x
		l = 5
		goto a
	}
	z = c8
	goto R
S:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if db == 0 {
		h = z
		goto b
	}
	goto T
U:
	a5 = 2
	at = 0
	dd = m.G1
	if dd == a5 {
		goto aF
	}
	o = a5
	a6 = at
	a7 = at
aG:
	dl = m.G1
	if dl == 2 {
		goto aH
	}
	av = at
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	aw = a6
	V = a7
aK:
	du = m.G1
	if du == 0 {
		goto aL
	}
	W = aw
aM:
	dw = m.G1
	a9 = 0
	if base.B2i32(dw == a9)|base.B2i32(av == a9) != 0 {
		goto aN
	}
	ax = W
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	X = o
aQ:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(av == 1) != 0 {
		goto aR
	}
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	ay = X
j:
	dE = m.G1
	if dE == 0 {
		goto aU
	}
k:
	dO = m.G1
	if dO == 1 {
		i = z
		j = y
		n = B
		k = x
		l = 6
		goto a
	}
	goto V
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	o = di
	a6 = dk
	a7 = dj
	goto aG
l:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = be
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bc
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = V
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto k
aH:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	av = dr
	goto aI
aJ:
	dt = m.G0
	a8 = dt - 16
	m.G0 = a8
	aw = base.B2i32(o == 2)
	V = a8
	goto aK
aL:
	if aw != 0 {
		ay = o
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, _consts[27]))
	W = dv
	goto aM
aN:
	m.StepsLeft = b - 1
	dx = Fn7598(m, o, W)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bc = o
		bd = W
		be = 0
		goto l
	}
	ax = dx
	goto aO
aP:
	if ax != 0 {
		ay = o
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, _consts[7]))
	X = dA
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5036(m, X, 25377127, 0)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dC = m.G1
	if dC == ba {
		bc = X
		bd = ax
		be = ba
		goto l
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	bb = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb+76))) = ay
	m.G0 = V + 16
	goto k
X:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = dR
	goto Y
Z:
	m.StepsLeft = b - 1
	dT = Fn7622(m, Y, 4, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = Y
		j = bg
		n = B
		k = x
		l = 7
		goto a
	}
	bh = dT
	goto aa
ab:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
}
func Fn7757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, d, e int32
	var S, T, av, aw, U, bi, bj, bk, bl, bm, bn, bo, h, bp, ax, x int32
	var y, z, i, bq, ay, A, br, bs, bt, bu, bv, s, bw, bx, by, bz int32
	var bA, V, B, az, W, aA, bB, bC, bD, bE, bF, bG, bH, X, bI, aB int32
	var Y, Z, aa, bJ, aC, bK, bL, k, bM, aD, bN, bO, aE, ab, bP, aF int32
	var bQ, bR, aG, aH, aI, bS, bT, bU, bV, bW, bX, t, bY, bZ, b0, aJ int32
	var b1, c, b2, C, b3, f, aK, aL, aM, u, aN, aO, b4, D, b5, ac int32
	var b6, b7, E, b8, ad, ae, b9, af, ag, ca, aP, cb, cc, aQ, F, G int32
	var H, cd, ce, aR, cf, cg, ch, ci, cj, I, ck, cl, cm, cn, ah, ai int32
	var v, aS, co, cp, cq, cr, cs, ct, cu, aT, cv, cw, aj, ak, cx, aU int32
	var cy, cz, aV, cA, cB, cC, cD, cE, cF, cG, J, cH, cI, cJ, aW, cK int32
	var aX, cL, cM, al, K, L, N, cN, aY, cO, O, cP, aZ, cQ, cR, a0 int32
	var am, cS, an, cT, cU, cV, ao, cW, ap, cX, cY, cZ, c0, c1, P, c2 int32
	var c3, c4, c5, aq, ar, a1, a2, c6, c7, c8, c9, da, db, dc, a3, dd int32
	var de, Q, df, as, at, au, dg, a4, a5, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, R, dq, dr, ds, dt, du, l, n, o, p, q, r, dv, dw int32
	var dx, dy, dz, dA, j, dB, dC, dD int32
	_ = dh
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	d = l0
	e = l1
	S = l2
	T = l3
	av = w
	aw = w
	U = w
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	h = w
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	y = S
	z = av
	i = aw
n:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(h == ay) != 0 {
		goto o
	}
	c = U
p:
	b2 = m.G1
	if b2 != 0 {
		goto q
	}
	C = base.B2i32(e == 0)
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	aL = C
	aM = z
t:
	u = aL
	aN = aM
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&u != 0 {
		goto v
	}
	aO = 25342805
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	D = aO
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	E = D
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	ae = u
C:
	b9 = m.G1
	if b9 == 0 {
		F = e
		G = ae
		H = E
		goto c
	}
	af = ae
	ag = E
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aQ = e
F:
	F = aQ
	G = af
	H = ag
c:
	cd = m.G1
	if cd == 0 {
		goto G
	}
H:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aX = F
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	K = aX
	L = G
	N = H
L:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	O = K
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	a0 = O
P:
	am = a0
d:
	cS = m.G1
	if cS != 0 {
		goto Q
	}
	an = base.B2i32(c == 2)
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	ao = d
T:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
b:
	du = m.G1
	if du == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bb
	e = bh
	S = bc
	T = bd
	av = be
	aw = bf
	U = bg
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = r
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
	m.StepsLeft = b
	return
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto l
m:
	ax = m.G0
	x = ax - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = S
	y = x + 16
	z = ax
	i = x
	goto n
o:
	A = 0
	br = m.G1
	if br == 2 {
		goto X
	}
	V = 25378987
	B = y
	az = A
	W = A
	aA = A
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	X = A
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	Z = az
	aa = aA
ac:
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(X == aC) != 0 {
		goto ad
	}
	k = Z
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	ab = W
ag:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(X == 1) != 0 {
		goto ah
	}
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		l = d
		n = e
		o = y
		p = z
		q = U
		r = 0
		goto a
	}
	c = aJ
	goto p
X:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	V = bw
	B = bA
	az = bx
	W = by
	aA = bz
	goto Y
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aI
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aa
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	aJ = 0
	goto e
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	X = bH
	goto aa
ab:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = B
	Z = aB
	aa = Y
	goto ac
ad:
	m.StepsLeft = b - 1
	bK = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aG = Z
		aH = W
		aI = 0
		goto f
	}
	k = bK
	goto ae
af:
	aD = k + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bN&32 != 0 {
		goto ak
	}
	aE = aD
al:
	ab = aE
	goto ag
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bO
	goto al
ah:
	m.StepsLeft = b - 1
	Fn9362(m, k, ab, V, B)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		aG = k
		aH = ab
		aI = aF
		goto f
	}
	goto ai
aj:
	m.G0 = aa + 16
	aJ = k
	goto e
q:
	C = y
	goto r
s:
	if C != 0 {
		af = C
		ag = z
		goto D
	}
	f = -2147483648
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto an
	}
ao:
	aK = base.B2i32(f == 0)
	if f == 0 {
		F = e
		G = f
		H = aK
		goto c
	}
	aL = f
	aM = aK
	goto t
an:
	if e&f == 0 {
		f = int32(uint32(f) >> 1)
		goto am
	}
	goto ao
v:
	aO = 25340448
	goto w
x:
	D = aN
	goto y
z:
	ac = 1
	m.StepsLeft = b - 1
	b6 = Fn9518(m, c, D, ac)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ac {
		l = d
		n = e
		o = u
		p = D
		q = c
		r = ac
		goto a
	}
	E = b6
	goto A
B:
	ad = int32(uint32(u) >> 1)
	if ad != 0 {
		u = ad
		aN = E
		goto u
	}
	ae = ad
	goto C
E:
	aP = 1
	m.StepsLeft = b - 1
	cb = Fn9518(m, c, 25342805, aP)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aP {
		l = d
		n = e
		o = af
		p = ag
		q = c
		r = 2
		goto a
	}
	aQ = cb
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	goto H
I:
	aR = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	ah = c
	ai = 25396446
	v = i
	aS = aR
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aT = aR
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ak = aS
au:
	cx = m.G1
	aU = 0
	if base.B2i32(cx == aU)|base.B2i32(aT == aU) != 0 {
		goto av
	}
	aV = v
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cK = m.G1
	if cK == 1 {
		l = d
		n = F
		o = G
		p = H
		q = c
		r = 3
		goto a
	}
	aX = aW
	goto J
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = ck
	ai = cl
	v = cm
	aS = cn
	goto aq
ay:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ak
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aW = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aT = cu
	goto as
at:
	cw = m.G0
	aj = cw - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = v
	ak = aj
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn9357(m, ah, ai, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ay
	}
	aV = cy
	goto aw
ax:
	m.G0 = ak + 16
	aW = aV
	goto g
K:
	cM = *(*int32)(unsafe.Add(a, uint32(d+180)))
	al = *(*int32)(unsafe.Add(a, uint32(d+176)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = al
	K = base.B2i32(al == 2)
	L = al
	N = cM
	goto L
M:
	if K != 0 {
		am = K
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L+12)))
	cO = base.B2i32(aY == 0)
	if aY == 0 {
		am = cO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+176))) = 2
	O = i + 28
	goto N
O:
	aZ = 1
	m.StepsLeft = b - 1
	cQ = Fn6334(m, aZ, O, N)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aZ {
		l = d
		n = O
		o = L
		p = N
		q = c
		r = 4
		goto a
	}
	a0 = cQ
	goto P
Q:
	an = am
	goto R
S:
	if an != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cU == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d+180)))
	ao = cV
	goto T
U:
	ap = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	aq = ao
	ar = c
	a1 = ap
	a2 = ap
aA:
	c6 = m.G1
	if c6 == 2 {
		goto aB
	}
	a3 = ap
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	as = ar
	at = a1
	au = a2
aE:
	dg = m.G1
	a4 = 0
	if base.B2i32(dg == a4)|base.B2i32(a3 == a4) != 0 {
		goto aF
	}
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		l = ao
		n = an
		o = L
		p = N
		q = c
		r = 5
		goto a
	}
	goto b
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aq = c2
	ar = c3
	a1 = c5
	a2 = c4
	goto aA
aI:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto h
aB:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a3 = dc
	goto aC
aD:
	de = m.G0
	Q = de - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	df = *(*int32)(unsafe.Add(a, _consts[80]))
	as = df
	at = Q + 12
	au = Q
	goto aE
aF:
	a5 = 1
	m.StepsLeft = b - 1
	dh = Fn10953(m, aq, as, a5, at)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a5 {
		goto aI
	}
	goto aG
aH:
	m.G0 = au + 16
	goto h
V:
	m.G0 = i + 32
	goto W
}
func Fn8246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, b4, b5, b6, b7, b8, p, b9, ca, cb, cc, cd, ce, aU, ai, aV int32
	var aj, ak, al, cf, cg, ch, ci, cj, ck, cl, d, cm, aW, aX, am, q int32
	var cn, aY, r, co, cp, cq, cr, cs, v, ct, cu, cv, cw, cx, aZ, a0 int32
	var a1, an, I, cy, cz, cA, cB, cC, cD, cE, J, cF, cG, a2, cH, cI int32
	var w, K, L, cJ, a3, cK, a4, cL, cM, ao, cN, N, cO, a5, O, cP int32
	var cQ, a6, cR, x, cS, a7, a8, ap, aq, cT, cU, cV, a9, cW, ba, cX int32
	var ar, as, at, au, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, bb, c7 int32
	var c, c8, bc, c9, bd, be, bf, av, aw, z, da, A, db, dc, bg, dd int32
	var f, de, df, B, bh, dg, P, dh, di, dj, dk, dl, Q, dm, dn, do int32
	var dp, e, s, C, bi, dq, dr, ds, dt, du, dv, dw, ax, dx, t, dy int32
	var dz, bj, bk, bl, R, S, dA, ay, bm, dB, bn, dC, dD, dE, bo, dF int32
	var bp, T, U, dG, dH, az, dI, bq, dJ, dK, br, bs, bt, bu, dL, dM int32
	var dN, dO, dP, dQ, V, dR, dS, dT, bv, dU, D, dV, bw, aA, E, dW int32
	var dX, aB, dY, W, aC, dZ, bx, d0, d1, d2, d3, d4, by, d5, d6, X int32
	var aD, d7, d8, d9, ea, eb, ec, ed, aE, ee, bz, ef, eg, aF, eh, bA int32
	var ei, ej, bB, bC, ek, el, em, en, eo, ep, bD, eq, er, es, et, eu int32
	var F, aG, ev, bE, ew, aH, bF, bG, bH, aI, aJ, aK, aL, bI, ex, Y int32
	var aM, aN, aO, ey, aP, ez, eA, eB, eC, eD, aQ, eE, eF, eG, G, bJ int32
	var bK, eH, eI, eJ, eK, eL, eM, eN, bL, eO, bM, eP, Z, aa, eQ, bN int32
	var aR, eR, eS, g, eT, aS, bO, eU, bP, bQ, eV, eW, eX, eY, eZ, e0 int32
	var aT, e1, e2, e3, bR, e4, bS, bT, ab, ac, ad, e5, bU, e6, e7, H int32
	var e8, bV, e9, fa, fb, fc, fd, bW, fe, ff, ae, bX, fg, fh, fi, fj int32
	var fk, fl, fm, bY, fn, fo, af, ag, fp, bZ, fq, fr, b0, fs, ft, fu int32
	var fv, fw, fx, fy, b1, fz, fA, fB, b2, fC, ah, fD, fE, fF, b3, fG int32
	var fH, h, i, j, k, l, n, fI, fJ, fK, fL, fM, fN, u, fO, fP int32
	var fQ int32
	o = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	aU = l0
	ai = o
	aV = o
	aj = o
	ak = o
	al = o
k:
	cf = m.G1
	if cf == 2 {
		goto l
	}
	d = o
m:
	cm = m.G1
	if cm == 0 {
		goto n
	}
	am = aU
	q = aV
o:
	cn = m.G1
	aY = 0
	if base.B2i32(cn == aY)|base.B2i32(d == aY) != 0 {
		goto p
	}
	c = ak
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	be = am
s:
	bf = be
	av = ai
	aw = aj
	z = al
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da != 0 {
		goto u
	}
	A = 0
v:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	f = av
x:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto y
	}
	B = base.B2i32(f == 2)
z:
	if B != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	aI = A
	aJ = f
	aK = B
	aL = z
D:
	bI = 1
	ex = m.G1
	if ex == 0 {
		bT = aJ
		ab = aK
		ac = aL
		ad = aI<<(uint(bI)%32) | bI
		goto E
	}
	Y = aI
	aM = aJ
	aN = aK
	aO = aL
F:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
	bS = Y
H:
	bT = aM
	ab = aN
	ac = aO
	ad = bS
E:
	e5 = m.G1
	if e5 == 0 {
		goto I
	}
	H = bT
J:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	ah = ad
L:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
	b3 = ah
N:
	fG = m.G1
	if fG == 0 {
		bf = b3
		av = H
		aw = ab
		z = ac
		goto t
	}
O:
	fH = m.G1
	if fH == 0 {
		goto P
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
	p = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = b9
	ai = cd
	aV = ce
	aj = ca
	ak = cb
	al = cc
	goto k
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = n
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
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
	d = cl
	goto m
n:
	aW = m.G0
	aX = aW - 16
	m.G0 = aX
	am = aW
	q = aX
	goto o
p:
	r = 0
	co = m.G1
	if co == 2 {
		goto Q
	}
	aZ = r
	a0 = r
	a1 = r
	an = r
	I = r
R:
	cy = m.G1
	if cy == 2 {
		goto S
	}
	J = r
T:
	cF = m.G1
	if cF == 0 {
		goto U
	}
	w = aZ
	K = a0
	L = a1
V:
	cJ = m.G1
	if K != 0 {
		goto W
	}
	a3 = 1
X:
	if a3 != 0 {
		goto Y
	}
	N = w
Z:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	O = K
ab:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(J == 1) != 0 {
		goto ac
	}
	x = N
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	ap = O
	aq = I
af:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(J == 2) != 0 {
		goto ag
	}
	a9 = an
ah:
	cW = m.G1
	if cW == 0 {
		goto ai
	}
aj:
	ba = x
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		h = am
		i = ai
		j = aj
		k = ak
		l = al
		n = 0
		goto a
	}
	c = bb
	goto q
Q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aZ = ct
	a0 = cx
	a1 = cu
	an = cw
	I = cv
	goto R
b:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = au
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = an
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	bb = 0
	goto d
S:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	J = cE
	goto T
U:
	cG = m.G0
	a2 = cG - 16
	m.G0 = a2
	cH = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	cI = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	w = cH
	K = base.B2i32(cI == 0)
	L = a2
	goto V
W:
	a3 = cJ
	goto X
Y:
	cK = m.G1
	a4 = 0
	if base.B2i32(cK == a4)|base.B2i32(J == a4) != 0 {
		goto am
	}
	ao = w
an:
	cN = m.G1
	if cN == 0 {
		ba = ao
		goto ak
	}
	N = ao
	goto Z
am:
	m.StepsLeft = b - 1
	cL = Fn5602(m, w, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ar = w
		as = K
		at = I
		au = 0
		goto b
	}
	ao = cL
	goto an
aa:
	m.StepsLeft = b - 1
	a5 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a5
	O = a5
	goto ab
ac:
	m.StepsLeft = b - 1
	cQ = Fn5601(m, O, N, 7, 24)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		ar = N
		as = O
		at = I
		au = a6
		goto b
	}
	x = cQ
	goto ad
ae:
	a7 = x + 20
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = x + 12
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	ap = a7
	aq = a8
	goto af
ag:
	m.StepsLeft = b - 1
	cU = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ar = x
		as = ap
		at = aq
		au = 2
		goto b
	}
	a9 = cU
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = a9
	goto aj
al:
	m.G0 = L + 16
	bb = ba
	goto d
r:
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bc
	c9 = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	bd = c9 + 144
	*(*int32)(unsafe.Add(a, uint32(bd))) = 2
	be = bd
	goto s
u:
	A = bf
	goto v
w:
	m.StepsLeft = b - 1
	dc = Fn8189(m, -1, 0)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dd = m.G1
	if dd == bg {
		h = A
		i = av
		j = aw
		k = c
		l = z
		n = bg
		goto a
	}
	f = dc
	goto x
y:
	B = aw
	goto z
A:
	bh = de
	goto B
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 2) != 0 {
		goto ao
	}
	D = B
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	aA = A
	E = z
ar:
	dW = m.G1
	if dW == 0 {
		goto as
	}
	W = aA
	aC = f
at:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 3) != 0 {
		goto au
	}
av:
	eu = m.G1
	if eu == 0 {
		goto aw
	}
	F = W
	aG = aC
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	bG = aG
	bH = D
az:
	aI = F
	aJ = bG
	aK = bH
	aL = E
	goto D
ao:
	P = 0
	dh = m.G1
	if dh == 2 {
		goto aA
	}
	e = f
	s = 27855868
	C = P
	bi = P
aB:
	dq = m.G1
	if dq == 2 {
		goto aC
	}
	ax = P
aD:
	dx = m.G1
	if dx != 0 {
		goto aE
	}
	t = base.B2i32(e == 0)
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	bl = P
	R = C
	S = t
aH:
	dA = m.G1
	if dA == 0 {
		goto aI
	}
aJ:
	dB = m.G1
	bn = 0
	if base.B2i32(dB == bn)|base.B2i32(ax == bn) != 0 {
		goto aK
	}
aL:
	dD = m.G1
	if dD == 0 {
		goto aM
	}
aN:
	dE = m.G1
	if dE == 0 {
		goto aO
	}
	T = R
	U = S
c:
	dG = m.G1
	if dG == 0 {
		goto aP
	}
	az = s
aQ:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ax == 1) != 0 {
		goto aR
	}
aS:
	dK = m.G1
	if dK == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dU = m.G1
	if dU == 1 {
		h = A
		i = f
		j = B
		k = c
		l = z
		n = 2
		goto a
	}
	D = bv
	goto ap
aA:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e = dm
	s = dn
	C = dp
	bi = do
	goto aB
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bu
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bs
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bv = 0
	goto e
aC:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ax = dw
	goto aD
aE:
	t = bi
	goto aF
aG:
	if t != 0 {
		T = C
		U = t
		goto c
	}
	if e&3 != 0 {
		T = C
		U = t
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if dz&31 != 12 {
		T = C
		U = t
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bk = bj & -2
	bl = bk
	R = bj
	S = bk
	goto aH
aI:
	ay = bl
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ay {
		goto aN
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if bm != 0 {
		ay = bm
		goto aU
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5076(m, S, s)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		br = s
		bs = R
		bt = S
		bu = 0
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bo = e + 20
	if R&1 != 0 {
		goto aV
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dF
aW:
	bv = bp
	goto e
aV:
	bp = bo
	goto aW
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	az = dH
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5077(m, e, az)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dJ = m.G1
	if dJ == bq {
		br = az
		bs = T
		bt = U
		bu = bq
		goto f
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	aA = bw
	E = base.B2i32(bw != -1)
	goto ar
as:
	if E != 0 {
		F = aA
		aG = f
		goto ax
	}
	dX = *(*int32)(unsafe.Add(a, uint32(D+8)))
	*(*int32)(unsafe.Add(a, _consts[39])) = dX
	aB = *(*int32)(unsafe.Add(a, _consts[39]))
	dY = base.B2i32(aB == 12)
	if aB == 12 {
		goto O
	}
	W = aB
	aC = dY
	goto at
au:
	bx = 0
	d0 = m.G1
	if d0 == 2 {
		goto aX
	}
	X = W
	aD = bx
aY:
	d7 = m.G1
	if d7 == 2 {
		goto aZ
	}
	aE = bx
a0:
	ee = m.G1
	bz = 0
	if base.B2i32(ee == bz)|base.B2i32(aE == bz) != 0 {
		goto a1
	}
	aF = X
a2:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
a4:
	ej = m.G1
	if ej == 0 {
		goto a5
	}
a6:
	et = m.G1
	if et == 1 {
		h = W
		i = aC
		j = D
		k = c
		l = E
		n = 3
		goto a
	}
	goto av
aX:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	d6 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	X = d5
	aD = d6
	goto aY
g:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bC
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bB
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aD
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto a6
aZ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aE = ed
	goto a0
a1:
	m.StepsLeft = b - 1
	ef = Fn5162(m, X, aD)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bB = X
		bC = 0
		goto g
	}
	aF = ef
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5210(m, aF)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ei = m.G1
	if ei == bA {
		bB = aF
		bC = bA
		goto g
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bE
	ew = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	aH = ew + 144
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	bF = base.B2i32(F+1073741824 < 0)
	if F+1073741824 < 0 {
		Y = F
		aM = bF
		aN = aH
		aO = E
		goto F
	}
	bG = bF
	bH = aH
	goto az
G:
	aP = 0
	ez = m.G1
	if ez == 2 {
		goto a7
	}
	G = Y
	bJ = aP
	bK = aP
a8:
	eH = m.G1
	if eH == 2 {
		goto a9
	}
	bL = aP
ba:
	eO = m.G1
	if eO == 0 {
		goto bb
	}
	Z = bJ
	aa = bK
bc:
	eQ = m.G1
	bN = 0
	if base.B2i32(eQ == bN)|base.B2i32(bL == bN) != 0 {
		goto bd
	}
	g = Z
be:
	eT = m.G1
	if eT == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e4 = m.G1
	if e4 == 1 {
		h = Y
		i = aM
		j = aN
		k = c
		l = aO
		n = 4
		goto a
	}
	bS = bR
	goto H
a7:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 12
	eD = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	G = eE
	bJ = eF
	bK = eG
	goto a8
bg:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aa
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	bR = 0
	goto h
a9:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bL = eN
	goto ba
bb:
	bM = G >> 31
	eP = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = eP
	aa = bM ^ G - bM
	goto bc
bd:
	aR = 1
	m.StepsLeft = b - 1
	eR = Fn4174(m, Z, aR, aR)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == aR {
		goto bg
	}
	g = eR
	goto be
bf:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS&16384 != 0 {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aa
	bP = aS
	bQ = 1
bi:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bQ
	if G < 0 {
		goto bj
	}
bk:
	bR = g
	goto h
bh:
	bO = aS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	bP = bO
	bQ = aa
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bP & -8193
	goto bk
I:
	bU = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bU
	e6 = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+144)))
	H = e7
	goto J
K:
	bV = 0
	e9 = m.G1
	if e9 == 2 {
		goto bl
	}
	ae = H
	bX = bV
bm:
	fg = m.G1
	if fg == 2 {
		goto bn
	}
	bY = bV
bo:
	fn = m.G1
	if fn == 0 {
		goto bp
	}
	ag = bX
bq:
	fp = m.G1
	bZ = 0
	if base.B2i32(fp == bZ)|base.B2i32(bY == bZ) != 0 {
		goto br
	}
	b0 = ae
bs:
	fs = m.G1
	if fs == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fC = m.G1
	if fC == 1 {
		h = ad
		i = H
		j = ab
		k = c
		l = ac
		n = 5
		goto a
	}
	ah = b2
	goto L
bl:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bW)))
	ff = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ae = fe
	bX = ff
	goto bm
bu:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ae
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ag
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 8
	b2 = 0
	goto i
bn:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bY = fm
	goto bo
bp:
	fo = m.G0
	af = fo - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bq
br:
	m.StepsLeft = b - 1
	fq = Fn3966(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bu
	}
	b0 = fq
	goto bs
bt:
	m.G0 = ag + 16
	b2 = b0
	goto i
M:
	m.StepsLeft = b - 1
	fE = Fn3984(m, c, ah)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = ah
		i = H
		j = ab
		k = c
		l = ac
		n = 6
		goto a
	}
	b3 = fE
	goto N
P:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
}
func Fn8318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aj, ak, al, am, an, h, ao, ap, aq, ar, as, at, E, c, q int32
	var Q, r, R, au, av, aw, ax, ay, az, aA, f, aB, aC, S, u, v int32
	var aD, T, U, aE, F, s, V, G, w, x, y, aF, z, H, I, J int32
	var aG, W, X, aH, aI, d, Y, Z, K, aJ, aa, ab, aK, L, aL, aM int32
	var ac, ad, ae, af, aN, N, A, g, e, aO, aP, B, aQ, aR, ag, aS int32
	var C, aT, aU, t, aV, aW, aX, aY, aZ, a0, O, a1, a2, D, a3, a4 int32
	var a5, ah, ai, a6, a7, P, a8, a9, ba, i, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, o, bh, bi, bj int32
	_ = aW
	p = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	E = l0
	c = l1
	q = p
	Q = p
	r = p
	R = p
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	f = p
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	u = Q
	v = R
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	z = E
	H = q
	I = u
	J = r
k:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(f == W) != 0 {
		goto l
	}
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	d = z
	Y = H
	Z = I
	K = J
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	A = Y
	g = Z
	e = K
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	B = A
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	t = C
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	O = t
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	D = d
E:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	ah = D
	ai = O
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	P = ah
K:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = ao
	c = at
	q = ap
	Q = aq
	r = ar
	R = as
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 24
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
	f = aA
	goto g
h:
	aC = m.G0
	S = aC - 16
	m.G0 = S
	u = base.B2i32(c == 0)
	v = S
	goto i
j:
	if u != 0 {
		w = q
		x = u
		y = r
		goto b
	}
	T = c & 3
	if T != 0 {
		w = q
		x = T
		y = r
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = base.B2i32(U&31 != 12)
	if U&31 != 12 {
		w = q
		x = aE
		y = r
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = F & -2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = base.B2i32(s == 27856912)
	if s == 27856912 {
		d = E
		Y = V
		Z = s
		K = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if G != 0 {
		s = G
		goto O
	}
	w = V
	x = G
	y = F
b:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aF
	H = w
	I = x
	J = y
	goto k
l:
	X = 0
	m.StepsLeft = b - 1
	Fn5036(m, z, 25186469, X)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		i = z
		j = H
		k = I
		l = J
		n = X
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 20
	ab = c + aa
	if K&1 == 0 {
		goto P
	}
	L = ab
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = *(*int32)(unsafe.Add(a, _consts[46]))
	if ac != 0 {
		N = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		N = ae
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(af+12)))
	N = aN
c:
	A = base.B2i32(N != aM)
	g = L
	e = aL
	goto q
P:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	L = aK
	goto Q
r:
	if A != 0 {
		O = A
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aP
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn9383(m, B, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aS = m.G1
	if aS == ag {
		i = d
		j = B
		k = g
		l = e
		n = ag
		goto a
	}
	C = aR
	goto u
v:
	if C != 0 {
		ah = d
		ai = C
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aU
	goto w
x:
	m.StepsLeft = b - 1
	aW = Fn9386(m, t, c, g)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = d
		j = t
		k = g
		l = e
		n = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn5606(m, d, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = d
		j = t
		k = g
		l = e
		n = 3
		goto a
	}
	goto A
B:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
D:
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	D = a2
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25209682, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = D
		j = O
		k = g
		l = e
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = a7
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, P, 25292867, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		i = P
		j = ai
		k = g
		l = e
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bg = *(*int32)(unsafe.Add(a, _consts[82]))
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
	D = 27857140
	goto n
o:
	m.StepsLeft = b - 1
	bj = Fn8501(m)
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
	if U == 27857076 {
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
	aw = base.B2i32(p != 27857176)
	if p != 27857176 {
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
	bL = Fn8503(m, h, 16, l)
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
	bQ = Fn4200(m, h, J, 4, 0, 66)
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
	Fn12657(m, h, 16)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	bU = Fn8504(m, 27857140, l, K)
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
	Fn5606(m, H, q)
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
	cb = Fn8540(m, g, z, c, e, d)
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
	cf = Fn7407(m, P)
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
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ck
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25205475, A)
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
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = cH
	ak = ai
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25387678, ak)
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
func Fn8528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a2, a3, a4, a5, a6, l, a7, a8, a9, ba, bb, bc, d, c, aw int32
	var ax, ay, n, bd, be, bf, bg, bh, bi, bj, o, bk, az, w, T, bl int32
	var aA, ag, bm, aB, ah, aC, x, U, bn, aD, ai, bo, aE, aF, p, e int32
	var h, bp, bq, aG, aH, aj, i, j, br, V, ak, al, bs, aI, bt, bu int32
	var y, bv, aJ, bw, z, bx, aK, aL, f, am, k, W, by, X, an, ao int32
	var bz, aM, bA, bB, aN, bC, aO, bD, g, aP, q, r, ap, aq, aQ, bE int32
	var bF, aR, ar, aS, aT, aU, bG, bH, aV, bI, bJ, bK, bL, Y, as, at int32
	var Z, au, bM, bN, bO, bP, bQ, bR, aW, bS, bT, aa, av, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, aX, b2, b3, aY, b4, b5, b6, b7, b8, b9, ca int32
	var aZ, cb, cc, cd, a0, ce, a1, A, B, C, s, D, E, cf, t, F int32
	var G, H, I, J, cg, ch, ci, ab, K, ac, ad, ae, af, cj, ck, cl int32
	var L, N, O, P, Q, R, S, cm, cn, co, cp, cq, cr, u, cs, ct int32
	var cu int32
	v = 0
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	d = l0
	c = l1
	aw = v
	ax = v
	ay = v
	n = v
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	o = v
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	p = aw
	e = ax
	h = ay
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	aj = p
	i = h
	j = n
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	al = aj
s:
	bs = m.G1
	aI = 0
	if base.B2i32(bs == aI)|base.B2i32(o == aI) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	y = al
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	f = d
	am = y
	k = i
	W = j
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	ao = am
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aN = ao
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	Y = f
	as = c
	at = aN
	Z = k
	au = W
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	a1 = e
I:
	A = Y
	B = as
	C = at
	s = a1
	D = Z
	E = au
b:
	cf = m.G1
	if cf == 0 {
		goto J
	}
	t = A
	F = B
	G = C
	H = s
	I = D
	J = E
e:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	ab = t
	K = F
	ac = G
	ad = H
	ae = I
	af = J
f:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 4) != 0 {
		goto N
	}
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = a7
	c = a8
	aw = a9
	ax = bc
	ay = ba
	n = bb
	goto k
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = S
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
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
	o = bj
	goto m
n:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	w = d + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T == 0 {
		goto Q
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if bl&8220 != 0 {
		goto R
	}
	aB = T
S:
	ah = aB
T:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	x = c + 4
d:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		goto U
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bn&8220 != 0 {
		goto V
	}
	aE = U
W:
	aF = aE
X:
	p = ah
	e = 0
	h = base.B2i32(aF != ah)
	goto o
g:
	switch d {
	case 0:
		w = 28506244
		goto c
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	az = 28507740
ab:
	w = az
	goto c
Z:
	w = 28506240
	goto c
Y:
	w = 28506236
	goto c
aa:
	az = 28506172
	goto ab
Q:
	ah = 0
	goto T
R:
	aA = T
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if bm&8220 != 0 {
		aA = ag
		goto ac
	}
	aB = ag
	goto S
h:
	switch c {
	case 0:
		x = 28506244
		goto d
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if c&1 != 0 {
		goto af
	}
	aC = 28507740
ag:
	x = aC
	goto d
ae:
	x = 28506240
	goto d
ad:
	x = 28506236
	goto d
af:
	aC = 28506172
	goto ag
U:
	aF = 0
	goto X
V:
	aD = U
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bo&8220 != 0 {
		aD = ai
		goto ah
	}
	aE = ai
	goto W
p:
	if h != 0 {
		A = d
		B = c
		C = p
		s = e
		D = h
		E = n
		goto b
	}
	if d == 0 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	if d&3 != 0 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 12 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	aj = aH
	i = aH
	j = aG
	goto q
r:
	V = aj
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27857176 {
		y = V
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ak != 0 {
		V = ak
		goto ai
	}
	al = ak
	goto s
t:
	m.StepsLeft = b - 1
	Fn5076(m, i, 27857176)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		L = d
		N = c
		O = al
		P = e
		Q = i
		R = j
		S = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aJ = d + 20
	if j&1 == 0 {
		goto aj
	}
	z = aJ
ak:
	if c == 0 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	if c&3 != 0 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	f = z
	am = aL
	k = aL
	W = aK
	goto y
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	z = bw
	goto ak
z:
	X = am
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27857176 {
		aN = X
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if an != 0 {
		X = an
		goto al
	}
	ao = an
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, k, 27857176)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bA = m.G1
	if bA == aM {
		L = f
		N = c
		O = ao
		P = e
		Q = k
		R = W
		S = aM
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aO = c + 20
	if W&1 == 0 {
		goto am
	}
	g = aO
an:
	aP = 4
	q = f + aP
	r = g + aP
	ap = q
	aq = r
	aQ = 2496
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aR = bE - bF
	if aR != 0 {
		aT = aR
		goto ap
	}
	ar = 1
	aS = aQ - ar
	if aS != 0 {
		ap = ap + ar
		aq = aq + ar
		aQ = aS
		goto ao
	}
	aT = 0
ap:
	if aT != 0 {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	aU = 2500
	bG = *(*int32)(unsafe.Add(a, uint32(g+aU)))
	bH = *(*int32)(unsafe.Add(a, uint32(f+aU)))
	if bG-r != bH-q {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	aV = 2504
	bI = *(*int32)(unsafe.Add(a, uint32(g+aV)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f+aV)))
	if bI != bJ {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = bL
	as = g
	at = q
	Z = bK
	au = r
	goto G
am:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = bD
	goto an
H:
	bN = m.G1
	if bN == 2 {
		goto aq
	}
	aa = Z
	av = Y
ar:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto as
	}
	aX = 0
at:
	if base.B2i32(bU == 0)|base.B2i32(aX == 0) != 0 {
		goto au
	}
	aY = aa
av:
	b4 = m.G1
	if b4 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ce = m.G1
	if ce == 1 {
		L = Y
		N = as
		O = at
		P = e
		Q = Z
		R = au
		S = 2
		goto a
	}
	a1 = a0
	goto I
aq:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aW)))
	bT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aa = bS
	av = bT
	goto ar
ax:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = av
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	a0 = 0
	goto i
as:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aX = b1
	goto at
au:
	m.StepsLeft = b - 1
	b2 = Fn7573(m, aa, av)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ax
	}
	aY = b2
	goto av
aw:
	a0 = aY
	goto i
J:
	m.StepsLeft = b
	return s
K:
	m.StepsLeft = b - 1
	Fn5077(m, t, 25306899)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		L = t
		N = F
		O = G
		P = H
		Q = I
		R = J
		S = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5077(m, K, 25306899)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		L = ab
		N = K
		O = ac
		P = ad
		Q = ae
		R = af
		S = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8843(m *base.Module, l0 int32, l1 int32) int32 {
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
	bS = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(bS) <= uint32(K) {
		ae = y
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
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
	if bX&1 == 0 {
		goto Q
	}
	aT = aS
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
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bY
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
	cl = Fn4561(m, z)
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
	co = Fn4561(m, Q)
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
	cr = Fn4597(m, z, Q, T, ai)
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
	c5 = Fn9383(m, D, as, at)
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
	dI = *(*int32)(unsafe.Add(a, _consts[85]))
	aC = dI
	aD = aB
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5036(m, aC, 25388160, aD)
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
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aT = Fn9012(m, z, v, o, w, x, y)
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
	Fn8985(m, aY)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn12692(m, c)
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
	Fn12692(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8985(m, a3)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn12692(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn8985(m, a1)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8985(m, a0)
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
	Fn12692(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, G)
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
	Fn12692(m, F)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	p = Fn12690(m, 44)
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
	Fn8985(m, a6)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12692(m, d)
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
	Fn12692(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
S:
	bb = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bb)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	ba = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12692(m, ba)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8985(m, a9)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8985(m, a8)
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
	Fn12692(m, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, J)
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
	Fn12692(m, I)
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
	be = Fn9012(m, K, v, o, w, x, y)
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
	r = Fn12690(m, 44)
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
	Fn8985(m, bi)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn12692(m, e)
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
	Fn12692(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bn)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn12692(m, bm)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	bl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn8985(m, bl)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bk)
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
	Fn12692(m, bj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, N)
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
	Fn12692(m, L)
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
	Fn8985(m, br)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn12692(m, f)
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
	Fn12692(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
al:
	bw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bw)
	a = m.M
	b = m.StepsLeft
	goto d
am:
	bv = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn12692(m, bv)
	a = m.M
	b = m.StepsLeft
	goto d
an:
	bu = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn8985(m, bu)
	a = m.M
	b = m.StepsLeft
	goto d
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bt)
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
	Fn12692(m, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, Q)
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
	Fn12692(m, P)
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
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bD = Fn4561(m, e)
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
	bG = Fn4568(m, V)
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
	bL = Fn5597(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4428
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 4429
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	J = c + 16
	goto p
q:
	m.StepsLeft = b - 1
	b0 = Fn9360(m, J, r, s)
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
	cn = Fn4561(m, L)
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
	cq = *(*int32)(unsafe.Add(a, _consts[11]))
	if cq <= aP {
		ad = 0
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aP<<4)+uint32(_consts[12])))
	ad = cr
f:
	aR = ad
	goto e
y:
	O = g
	goto z
A:
	m.StepsLeft = b - 1
	cE = Fn9490(m, v, w, N, O)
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
	cK = Fn9476(m, d, i)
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
func Fn9443(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aU, aV, aW, aX, aY, g, aZ, a0, a1, a2, a3, a4, a5, c, K int32
	var L, N, O, o, p, a6, a7, a8, a9, ba, bb, bc, C, bd, be, P int32
	var Q, R, bf, q, j, r, d, bg, i, bh, S, T, s, D, bi, E int32
	var bj, bk, U, t, u, F, v, w, bl, V, bm, bn, x, bo, W, bp int32
	var X, Y, Z, aa, ab, ac, bq, ad, br, ae, af, ag, k, ah, l, G int32
	var y, bs, ai, aj, ak, bt, bu, al, am, an, bv, n, e, bw, bx, by int32
	var bz, z, ao, A, bA, ap, aq, ar, B, H, as, bB, bC, at, bD, bE int32
	var au, bF, bG, I, bH, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var bI, aG, aH, aI, aJ, aK, aL, bJ, bK, J, bL, aM, bM, bN, aN, aO int32
	var aP, aQ, aR, aS, aT, bO, bP, bQ, bR, bS, bT, h, bU, bV, bW int32
	var bX int64
	f = 0
	aU = m.G1
	if aU == 2 {
		goto e
	}
	c = l0
	K = f
	L = f
	N = f
	O = f
	o = f
	p = f
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	C = f
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	q = K
	j = L
	r = N
	d = O
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	t = q
	u = j
	F = r
	v = o
	w = p
l:
	bl = m.G1
	V = 0
	if base.B2i32(bl == V)|base.B2i32(C == V) != 0 {
		goto m
	}
	x = F
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	aw = c
	ax = t
	ay = u
	az = x
p:
	aA = aw
	aB = ax
	aC = ay
	aD = az
	aE = v
	aF = w
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	aK = aE
	aL = aF
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	J = aG
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aZ
	K = a5
	L = a0
	N = a4
	O = a1
	o = a2
	p = a3
	goto f
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aT
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aS
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 28
	m.StepsLeft = b
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	C = bc
	goto h
i:
	be = m.G0
	P = be - 32
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = Q << 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = R
	j = base.B2i32(uint32(int32(1)<<(uint(bf)%32)) < uint32(R))
	r = Q
	d = P
	goto j
k:
	if j != 0 {
		aA = c
		aB = q
		aC = j
		aD = r
		aE = o
		aF = p
		goto q
	}
	i = r << 1
	if 134217728 <= uint32(i) {
		aG = c
		aH = q
		aI = j
		aJ = i
		aK = o
		aL = p
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	S = 32 - base.I32_clz(i)
	T = 2
	if uint32(T) < uint32(S) {
		goto y
	}
	s = T
z:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	D = s << 3
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[86]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(bi)
	E = int32(8) << (uint(s) % 32)
	bj = base.B2i32(uint32(i) < 16)
	if uint32(i) < 16 {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	U = int32(int64(bk<<2) + int64(E))
B:
	t = U
	u = E
	F = i
	v = D + 27863808
	w = bj
	goto l
y:
	s = S
	goto z
A:
	U = E
	goto B
m:
	m.StepsLeft = b - 1
	bm = Fn5775(m, t)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aN = c
		aO = t
		aP = u
		aQ = F
		aR = v
		aS = w
		aT = 0
		goto d
	}
	x = bm
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if w != 0 {
		goto b
	}
	W = u + x
	if W == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v+4)))
	X = bp << 2
	if X == 0 {
		goto b
	}
	base.MemoryFill(m, W, int32(0), X)
b:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(Y)
	Z = d + 8
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(aa) < uint32(ab) {
		goto C
	}
D:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	H = int32(8) << (uint(B) % 32)
	as = c + 20
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 5 <= uint32(B) {
		goto E
	}
	at = H
F:
	m.StepsLeft = b - 1
	Fn5800(m, bB, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(as))) = bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bE)
	au = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+9)))
	*(*uint16)(unsafe.Add(a, uint32(c+au))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bG
	I = c + 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	av = bH + au
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(av)
	aw = I
	ax = B
	ay = av
	az = H
	goto p
C:
	ac = 20
	bq = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	ad = d + 10
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	af = d + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	k = int32(int64(ag) + int64(int32(8)<<(uint(ae)%32)))
	ah = d + ac
	l = Y
	G = aa
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bq + G<<3
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if bs != -1 {
		goto H
	}
	aq = l
I:
	ar = G + 1
	if ar != ab {
		l = aq
		G = ar
		goto G
	}
	goto D
H:
	ai = ag + l<<3
	if y != ai {
		goto J
	}
K:
	if base.B2i32(uint32(ae) < 5)|base.B2i32(k == 0) != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ak = -1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = al
	an = al
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(aj) {
		goto M
	}
	n = 0
N:
	e = am & int32(int64(ak<<(uint(bt)%32))^int64(ak))
	switch bu {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	z = bz
c:
	if 2 <= uint32(z) {
		goto R
	}
	A = l + 2
	switch br {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = A
a:
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bA + ap
	aq = l + ap
	goto I
J:
	bX = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bX
	goto K
M:
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	n = int32(int64(bv) + int64(int32(8)<<(uint(aj)%32)))
	goto N
Q:
	by = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	z = by
	goto c
P:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(n+e<<1))))
	z = bx
	goto c
O:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	z = bw
	goto c
R:
	ao = int32(uint32(an) >> 11)
	am = ao + e*5 + 1
	an = ao
	goto L
U:
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = A
	goto a
T:
	*(*uint16)(unsafe.Add(a, uint32(k+e<<1))) = uint16(A)
	goto a
S:
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(A)
	goto a
E:
	bC = *(*int32)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[87])))
	at = int32(int64(H) + int64(bC<<2))
	goto F
r:
	m.G0 = d + 32
	m.StepsLeft = b
	return
t:
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	J = bK
	goto u
v:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25252436, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bM = m.G1
	if bM == aM {
		aN = J
		aO = aH
		aP = aI
		aQ = aJ
		aR = aK
		aS = aL
		aT = aM
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, bj, bk, z, e int32
	var c, as, at, A, E, bl, bm, bn, bo, bp, bq, br, k, bs, bt, au int32
	var bu, B, h, bv, av, bw, aw, bx, by, Q, bz, d, bA, F, n, bB int32
	var R, ax, bC, ay, S, az, bD, bE, C, T, bF, U, bG, bH, bI, bJ int32
	var bK, aA, bL, bM, o, aB, bN, bO, bP, bQ, bR, bS, bT, V, bU, aC int32
	var G, aD, bV, H, bW, aE, bX, bY, W, bZ, D, aF, b0, b1, X, b2 int32
	var b3, aG, b4, aH, b5, aI, aJ, aK, b6, b7, b8, b9, ca, cb, aL, cc int32
	var cd, ce, Y, aM, cf, I, cg, aN, Z, aa, ch, aO, J, ab, ac, ci int32
	var cj, aP, aQ, K, ad, f, g, i, ck, aR, ae, af, cl, L, cm, aS int32
	var cn, co, aT, cp, aU, aV, cq, aW, aX, p, q, cr, cs, ct, N, cu int32
	var cv, cw, aY, ag, aZ, a0, a1, a2, a3, cx, O, ah, ai, aj, ak, al int32
	var cy, a4, cz, cA, cB, cC, cD, am, cE, cF, cG, P, an, ao, cH, cI int32
	var cJ, cK, cL, cM, cN, ap, cO, a5, cP, cQ, aq, cR, a6, cS, cT, a7 int32
	var a8, cU, cV, cW, cX, cY, cZ, ar, c0, c1, c2, c3, c4, r, s, t int32
	var u, v, w, x, c5, c6, c7, c8, c9, da, l, db, dc, dd int32
	y = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	z = l0
	e = l1
	c = l2
	as = y
	at = y
	A = y
	E = y
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	k = y
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	B = as
	h = at
m:
	bv = m.G1
	if B != 0 {
		goto n
	}
	av = 1
o:
	if av != 0 {
		goto p
	}
	d = z
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	F = B
	n = E
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	C = F
	T = A
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	I = T
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	Z = C
	aa = I
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	J = d
	ab = Z
	ac = aa
c:
	ci = m.G1
	if ci != 0 {
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = base.B2i32(J == 1)
	aQ = cj
B:
	K = J
	ad = e
	f = ac
	g = aP
	i = aQ
d:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ae = K
	af = ad
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	L = ae
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	aT = L
H:
	cp = m.G1
	if cp != 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aU == 10 {
		goto J
	}
	aV = aU
K:
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = aV
	aX = cq
L:
	p = aW
	q = aX
M:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	N = c
O:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	aY = q
Q:
	ag = aY
	aZ = p
	a0 = N
	a1 = i
	a2 = f
	a3 = g
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	O = ag
	ah = aZ
	ai = a0
	aj = a1
	ak = a2
	al = a3
e:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 5) != 0 {
		goto T
	}
U:
	c4 = m.G1
	if c4 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = be
	e = bk
	c = bf
	as = bg
	at = bh
	A = bi
	E = bj
	goto i
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = x
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 28
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	k = br
	goto k
l:
	bt = m.G0
	au = bt - 16
	m.G0 = au
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	B = base.B2i32(bu == c)
	h = au
	goto m
n:
	av = bv
	goto o
p:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(k == aw) != 0 {
		goto W
	}
	Q = z
X:
	bz = m.G1
	if bz == 0 {
		ag = Q
		aZ = e
		a0 = c
		a1 = B
		a2 = A
		a3 = E
		goto R
	}
	d = Q
	goto q
W:
	m.StepsLeft = b - 1
	bx = Fn7611(m, z, e, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		r = z
		s = e
		t = c
		u = B
		v = A
		w = E
		x = 0
		goto a
	}
	Q = bx
	goto X
r:
	F = base.B2i32(d <= 0)
	n = 1
	goto s
t:
	if F != 0 {
		Z = F
		aa = A
		goto y
	}
	R = 2
	ax = *(*int32)(unsafe.Add(a, uint32(d<<(uint(R)%32)+e-4)))
	bC = m.G0
	ay = 16
	S = bC - ay
	m.G0 = S
	m.StepsLeft = b - 1
	az = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	bD = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	bE = Fn10780(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + ay
	if bE == 0 {
		J = d
		ab = ax
		ac = R
		goto c
	}
	C = ax
	T = R
	goto u
v:
	U = 0
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	o = C
	aB = U
Z:
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	V = U
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	G = aB
	aD = U
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	H = G
af:
	bW = m.G1
	aE = 0
	if base.B2i32(bW == aE)|base.B2i32(V == aE) != 0 {
		goto ag
	}
	W = o
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	D = W
	aF = H
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
	X = aF
al:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(V == 1) != 0 {
		goto am
	}
	aH = D
an:
	b5 = m.G1
	if b5 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = 1
	cf = m.G1
	if cf == aM {
		r = d
		s = e
		t = c
		u = C
		v = T
		w = n
		x = aM
		goto a
	}
	I = Y
	goto w
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	o = bL
	aB = bM
	goto Z
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aK
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	Y = 0
	goto b
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	V = bT
	goto ab
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	G = aC
	aD = aC & 32768
	goto ad
ae:
	if aD != 0 {
		D = o
		aF = G
		goto aj
	}
	H = int32(uint32(G)>>16) & 15
	goto af
ag:
	m.StepsLeft = b - 1
	bX = Fn5956(m, o, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aI = o
		aJ = H
		aK = 0
		goto f
	}
	W = bX
	goto ah
ai:
	Y = W
	goto b
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	X = b1
	goto al
am:
	m.StepsLeft = b - 1
	b3 = Fn5956(m, D, X)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b4 = m.G1
	if b4 == aG {
		aI = D
		aJ = X
		aK = aG
		goto f
	}
	aH = b3
	goto an
ao:
	Y = aH
	goto b
x:
	aN = d - 1
	if aN != 0 {
		J = aN
		ab = C
		ac = I
		goto c
	}
	K = 0
	ad = e
	f = I
	g = n
	i = 10
	goto d
z:
	aO = base.B2i32(d < 0)
	if d < 0 {
		O = d
		ah = aO
		ai = c
		aj = Z
		ak = aa
		al = n
		goto e
	}
	K = 0
	ad = aO
	f = 2
	g = n
	i = 10
	goto d
A:
	aP = n
	aQ = ab
	goto B
C:
	aR = base.B2i32(g == 0)
	if g == 0 {
		O = K
		ah = aR
		ai = c
		aj = i
		ak = f
		al = g
		goto e
	}
	ae = base.B2i32(f != 2)
	af = aR
	goto D
E:
	if ae != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 13335873457953
		L = h + 8
		goto F
	}
	p = 1
	q = 10
	goto M
G:
	aS = 2
	m.StepsLeft = b - 1
	cn = Fn4452(m, f, L, 0, aS, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = L
		s = af
		t = c
		u = i
		v = f
		w = g
		x = aS
		goto a
	}
	aT = cn
	goto H
I:
	aW = af
	aX = aT
	goto L
J:
	aV = 1
	goto K
N:
	m.StepsLeft = b - 1
	cs = Fn9554(m, c, q, p)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = q
		s = p
		t = c
		u = i
		v = f
		w = g
		x = 3
		goto a
	}
	N = cs
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn9556(m, N, i, q, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = q
		s = p
		t = N
		u = i
		v = f
		w = g
		x = 4
		goto a
	}
	aY = cv
	goto Q
S:
	m.G0 = h + 16
	m.StepsLeft = b
	return ag
T:
	a4 = 0
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	P = O
	an = a4
	ao = 1
aq:
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	ap = a4
as:
	cO = m.G1
	a5 = 0
	if base.B2i32(cO == a5)|base.B2i32(ap == a5) != 0 {
		goto at
	}
	aq = P
au:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(ap == 1) != 0 {
		goto av
	}
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if c3 == 1 {
		r = O
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 5
		goto a
	}
	goto U
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(am)+8))
	P = cE
	an = cF
	ao = cG
	goto aq
g:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a8
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto ay
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ap = cN
	goto as
at:
	m.StepsLeft = b - 1
	cP = Fn10800(m, P, an, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a7 = P
		a8 = 0
		goto g
	}
	aq = cP
	goto au
av:
	m.StepsLeft = b - 1
	Fn5210(m, aq)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cS = m.G1
	if cS == a6 {
		a7 = aq
		a8 = a6
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, am, an, ao, ap, aq, o, ar, as, at, au, av, aw, v, w, c int32
	var K, T, q, ax, ay, az, aA, aB, aC, aD, e, aE, aF, U, f, aG int32
	var V, aH, aI, d, aJ, aK, W, X, x, y, aL, Y, aM, aN, Z, aO int32
	var aa, z, aP, ab, ac, aQ, aR, A, aS, B, C, aT, ad, D, h, aU int32
	var ae, aV, aW, E, af, aX, r, L, aY, aZ, a0, N, a1, g, ag, a2 int32
	var F, a3, a4, a5, G, H, a6, a7, a8, s, a9, t, ba, bb, bc, ah int32
	var O, bd, I, be, bf, bg, ai, P, J, Q, bh, R, aj, ak, al, bi int32
	var bj, bk, S, bl, bm, bn, i, j, k, l, n, bo, bp, bq, br, bs int32
	var bt, p, bu, bv, bw int32
	u = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	v = l0
	w = l1
	c = l2
	K = u
	T = u
	q = u
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	e = u
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	f = T
i:
	aG = m.G1
	V = 0
	if base.B2i32(aG == V)|base.B2i32(e == V) != 0 {
		goto j
	}
	d = K
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = v
	y = w
m:
	aL = m.G1
	if x != 0 {
		goto n
	}
	Y = 1
o:
	if Y != 0 {
		goto p
	}
	z = y
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	B = x
	C = z
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	D = C
	h = q
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	r = B
	L = D
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	N = L
y:
	a1 = m.G1
	if a1 == 0 {
		P = r
		J = N
		Q = d
		goto b
	}
	g = r
	ag = N
z:
	a2 = m.G1
	if a2 != 0 {
		goto A
	}
	F = base.B2i32(uint32(d) < 4194304)
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	G = F
	H = d
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	s = G
F:
	a9 = m.G1
	if a9 != 0 {
		goto G
	}
	t = f + 12
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bc = m.G1
	if bc == 0 {
		P = g
		J = s
		Q = t
		goto b
	}
	ah = s
	O = t
K:
	bd = m.G1
	if bd != 0 {
		goto L
	}
	I = f + 12
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	ai = I
O:
	P = g
	J = ai
	Q = O
b:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	R = P
	aj = J
	ak = Q
	al = h
Q:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	S = R
S:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = ar
	w = aw
	c = as
	K = at
	T = au
	q = av
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = n
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	e = aD
	goto g
h:
	aF = m.G0
	U = aF - 16
	m.G0 = U
	f = U
	goto i
j:
	m.StepsLeft = b - 1
	aH = Fn9817(m, v, w, 24576)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = v
		j = w
		k = K
		l = q
		n = 0
		goto a
	}
	d = aH
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	W = 127
	X = int32(uint32(aK)>>22) & W
	x = base.B2i32(X != W)
	y = X
	goto m
n:
	Y = aL
	goto o
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	aa = y
X:
	z = aa
	goto q
W:
	m.StepsLeft = b - 1
	aN = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aO = m.G1
	if aO == Z {
		i = x
		j = y
		k = d
		l = q
		n = Z
		goto a
	}
	aa = aN
	goto X
r:
	ab = 0
	if z < ab {
		A = ab
		goto c
	}
	ac = z & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aQ <= ac {
		A = 0
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[12])))
	A = aR
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+71))))
	B = A
	C = aS & 1
	goto s
t:
	if C != 0 {
		R = B
		aj = C
		ak = d
		al = q
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = base.B2i32(ad == 0)
	h = ad
	goto u
v:
	if D == 0 {
		goto Y
	}
	af = D
Z:
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	r = aX
	L = af
	goto w
Y:
	ae = c + 16
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aV&32 != 0 {
		goto aa
	}
	E = ae
ab:
	if E != 0 {
		g = B
		ag = E
		goto z
	}
	af = E
	goto Z
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = aW
	goto ab
x:
	m.StepsLeft = b - 1
	aZ = Fn9510(m, r, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		i = r
		j = L
		k = d
		l = h
		n = 2
		goto a
	}
	N = aZ
	goto y
A:
	F = ag
	goto B
C:
	if F != 0 {
		ah = F
		O = d
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = *(*int32)(unsafe.Add(a, _consts[64]))
	G = a4
	H = a5
	goto D
E:
	m.StepsLeft = b - 1
	a7 = Fn9473(m, G, 0, h, H)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = g
		j = G
		k = H
		l = h
		n = 3
		goto a
	}
	s = a7
	goto F
G:
	t = H
	goto H
I:
	m.StepsLeft = b - 1
	Fn9818(m, c, s, t, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		i = g
		j = s
		k = t
		l = h
		n = 4
		goto a
	}
	goto J
L:
	I = ah
	goto M
N:
	m.StepsLeft = b - 1
	bf = Fn9819(m, c, I, g)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = g
		j = I
		k = O
		l = h
		n = 5
		goto a
	}
	ai = bf
	goto O
P:
	m.G0 = f + 16
	m.StepsLeft = b
	return J
R:
	bj = *(*int32)(unsafe.Add(a, uint32(R+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[88]))
	S = bk
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25205214, f)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		i = S
		j = aj
		k = ak
		l = al
		n = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	be = Fn7622(m, i, 5, 25250441, 3377)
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
	bi = Fn4598(m, j, e)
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
	bq = Fn8916(m, w, z, g, l)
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
func Fn9824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bJ, bK, bL, bM, bN, B, bO, bP, bQ, bR, c, g, aM, C, bS int32
	var bT, bU, bV, bW, bX, bY, h, bZ, D, b0, aN, b1, E, af, ag, b2 int32
	var aO, ah, b3, b4, b5, b6, b7, p, b8, b9, ca, cb, cc, cd, F, G int32
	var ai, H, aj, aP, ce, t, cf, cg, ch, ci, cj, ck, cl, ak, cm, aQ int32
	var al, cn, co, e, cp, cq, aR, u, cr, am, an, aS, cs, ao, aT, ct int32
	var aU, cu, cv, aV, aW, aX, aY, cw, cx, cy, cz, cA, cB, q, cC, cD int32
	var cE, aZ, cF, v, cG, cH, a0, a1, a2, I, J, cI, ap, cJ, cK, cL int32
	var cM, cN, r, cO, cP, cQ, cR, cS, cT, K, L, aq, N, ar, a3, cU int32
	var w, cV, cW, cX, cY, cZ, c0, c1, as, c2, a4, at, c3, c4, f, c5 int32
	var c6, a5, x, c7, au, av, a6, c8, aw, a7, c9, a8, da, db, a9, ba int32
	var bb, bc, dc, dd, de, df, dg, dh, s, di, dj, dk, bd, be, dl, y int32
	var dm, bf, bg, d, i, dn, O, do, bh, P, Q, dp, bi, bj, R, S int32
	var dq, bk, dr, ds, dt, bl, T, du, bm, bn, bo, dv, dw, ax, dx, dy int32
	var dz, bp, U, V, W, dA, dB, dC, ay, dD, dE, X, az, aA, dF, bq int32
	var br, bs, bt, bu, dG, bv, aB, bw, bx, by, dH, aC, Y, z, Z, dI int32
	var dJ, dK, aa, dL, dM, dN, dO, dP, dQ, dR, dS, aD, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, bz, d1, d2, d3, d4, d5, d6, d7, bA, d8, d9, ea int32
	var eb, ec, ed, ee, ab, aE, aF, aG, ef, bB, eg, eh, ei, ej, ek, aH int32
	var el, em, en, A, aI, bC, eo, ep, eq, er, es, et, eu, aJ, ev, ew int32
	var ac, bD, ex, bE, bF, ey, ez, eA, eB, aK, eC, bG, eD, eE, bH, bI int32
	var eF, eG, eH, eI, eJ, eK, aL, eL, eM, eN, eO, eP, j, k, l, n int32
	var o, eQ, eR, eS, eT, eU, eV, ad, eW, eX, eY int32
	ae = 0
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	c = l0
	g = l1
	aM = ae
	C = ae
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	h = ae
r:
	bZ = m.G1
	if bZ != 0 {
		goto s
	}
	D = base.B2i32(c == 0)
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	af = D
	ag = C
v:
	b2 = m.G1
	aO = 0
	if base.B2i32(b2 == aO)|base.B2i32(h == aO) != 0 {
		goto w
	}
	v = af
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	I = v
	J = ag
c:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	y = I
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	bg = J
C:
	d = y
	i = bg
b:
	dn = m.G1
	if dn != 0 {
		goto D
	}
	O = base.B2i32(g == 0)
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	P = O
	Q = g
G:
	dp = m.G1
	if dp == 0 {
		goto H
	}
	R = P
	S = Q
I:
	dq = m.G1
	if R != 0 {
		goto J
	}
	bk = 1
K:
	if bk != 0 {
		goto L
	}
	T = S
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	U = R
	V = T
	W = i
O:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	ay = U
Q:
	dD = m.G1
	if dD == 0 {
		goto R
	}
S:
	X = ay
	az = V
	aA = W
T:
	dF = m.G1
	if dF == 0 {
		goto U
	}
	br = X
V:
	bs = br
	bt = az
	bu = aA
W:
	dG = m.G1
	if dG != 0 {
		goto X
	}
	bv = d
Y:
	aB = bv
	bw = bt
	bx = d
	by = bu
Z:
	dH = m.G1
	if dH == 0 {
		goto aa
	}
	aC = aB
	Y = bw
	z = bx
	Z = by
ab:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	aa = aC
ad:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
af:
	ee = m.G1
	if ee == 0 {
		goto ag
	}
	ab = aa
	aE = Y
	aF = z
	aG = Z
d:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
ai:
	eP = m.G1
	if eP == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = bO
	g = bR
	aM = bP
	C = bQ
	goto p
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = o
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	m.StepsLeft = b
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	h = bY
	goto r
s:
	D = aM
	goto t
u:
	if D != 0 {
		I = D
		J = C
		goto c
	}
	aN = c & 3
	if aN != 0 {
		I = aN
		J = C
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = b1&31 - 5
	switch E {
	case 0:
		d = c
		i = E
		goto b
	case 1:
		aB = c
		bw = g
		bx = c
		by = E
		goto Z
	default:
	}
	af = c
	ag = E
	goto v
w:
	ah = 0
	b3 = m.G1
	if b3 == 2 {
		goto ak
	}
	F = c
	G = 5
	ai = 25250441
	H = 3377
	aj = ah
	aP = ah
al:
	ce = m.G1
	if ce != 0 {
		goto am
	}
	t = 2
an:
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	ak = ah
ap:
	cm = m.G1
	aQ = 0
	if base.B2i32(cm == aQ)|base.B2i32(ak == aQ) != 0 {
		goto aq
	}
	e = aj
ar:
	cp = m.G1
	if cp == 0 {
		goto as
	}
	ao = G
	aT = t
at:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ak == 1) != 0 {
		goto au
	}
av:
	cv = m.G1
	if cv == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		j = c
		k = g
		l = af
		n = ag
		o = 0
		goto a
	}
	v = aZ
	goto x
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aY
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aW
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aZ = 0
	goto e
ak:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+20))
	F = b8
	G = b9
	ai = ca
	H = cb
	aj = cc
	aP = cd
	goto al
am:
	t = aP
	goto an
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ak = cl
	goto ap
aq:
	al = 0
	m.StepsLeft = b - 1
	cn = Fn11014(m, F, H, al, al)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aV = G
		aW = t
		aX = aj
		aY = al
		goto f
	}
	e = cn
	goto ar
as:
	switch e - 2 {
	case 0, 8:
		aS = t
		goto ax
	default:
	}
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	am = t
	an = cq & 31
h:
	if an != G {
		goto ay
	}
	aS = e
ax:
	aZ = aS
	goto e
ay:
	m.StepsLeft = b - 1
	cs = Fn9956(m, H)
	a = m.M
	b = m.StepsLeft
	ao = cs
	aT = am
	goto at
g:
	aR = 1
	u = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&aR) == 0 {
		am = u
		an = e&aR | 20
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[89])))
	am = u
	an = cr
	goto h
au:
	m.StepsLeft = b - 1
	Fn5102(m, F, ai, ao, e)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cu = m.G1
	if cu == aU {
		aV = ao
		aW = aT
		aX = e
		aY = aU
		goto f
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cH = base.B2i32(v != 2)
	if v != 2 {
		d = v
		i = cH
		goto b
	}
	a0 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(a1&31 == 6)
	if a1&31 == 6 {
		d = a0
		i = a2
		goto b
	}
	ab = c
	aE = g
	aF = a0
	aG = a2
	goto d
z:
	ap = 0
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	K = c
	L = 5
	aq = 25250441
	N = 3377
	ar = ap
	a3 = ap
aA:
	cU = m.G1
	if cU != 0 {
		goto aB
	}
	w = 2
aC:
	cV = m.G1
	if cV == 2 {
		goto aD
	}
	as = ap
aE:
	c2 = m.G1
	a4 = 0
	if base.B2i32(c2 == a4)|base.B2i32(as == a4) != 0 {
		goto aF
	}
	f = ar
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
	aw = L
	a7 = w
aI:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(as == 1) != 0 {
		goto aJ
	}
aK:
	db = m.G1
	if db == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = 1
	dl = m.G1
	if dl == be {
		j = c
		k = g
		l = I
		n = J
		o = be
		goto a
	}
	y = bd
	goto A
j:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bc
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ba
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	bd = 0
	goto i
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+20))
	K = cO
	L = cP
	aq = cQ
	N = cR
	ar = cS
	a3 = cT
	goto aA
aB:
	w = a3
	goto aC
aD:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	as = c1
	goto aE
aF:
	at = 0
	m.StepsLeft = b - 1
	c3 = Fn11014(m, K, N, at, at)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a9 = L
		ba = w
		bb = ar
		bc = at
		goto j
	}
	f = c3
	goto aG
aH:
	switch f - 2 {
	case 0, 8:
		a6 = w
		goto aM
	default:
	}
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	au = w
	av = c6 & 31
l:
	if av != L {
		goto aN
	}
	a6 = f
aM:
	bd = a6
	goto i
aN:
	m.StepsLeft = b - 1
	c8 = Fn9956(m, N)
	a = m.M
	b = m.StepsLeft
	aw = c8
	a7 = au
	goto aI
k:
	a5 = 1
	x = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(x) <= 5)&(int32(base.Ui32(int32(43))>>(uint(x)%32))&a5) == 0 {
		au = x
		av = f&a5 | 20
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[89])))
	au = x
	av = c7
	goto l
aJ:
	m.StepsLeft = b - 1
	Fn5102(m, K, aq, aw, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	da = m.G1
	if da == a8 {
		a9 = aw
		ba = a7
		bb = f
		bc = a8
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = base.B2i32(y == 2)
	if y == 2 {
		ab = c
		aE = g
		aF = y
		aG = bf
		goto d
	}
	bg = bf
	goto C
D:
	O = c
	goto E
F:
	if O != 0 {
		bs = O
		bt = g
		bu = i
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bh & 3145728
	Q = bh
	goto G
H:
	if P != 0 {
		X = P
		az = Q
		aA = i
		goto T
	}
	bi = 127
	bj = int32(uint32(Q)>>22) & bi
	R = base.B2i32(bj != bi)
	S = bj
	goto I
J:
	bk = dq
	goto K
L:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 2) != 0 {
		goto aO
	}
	bl = S
aP:
	T = bl
	goto M
aO:
	m.StepsLeft = b - 1
	ds = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = R
		k = S
		l = d
		n = i
		o = 2
		goto a
	}
	bl = ds
	goto aP
N:
	bm = d + 16
	bn = 0
	if T < bn {
		ax = bn
		goto m
	}
	bo = T & 16777215
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	if dv <= bo {
		ax = 0
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[12])))
	ax = dw
m:
	dx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dy&32 != 0 {
		goto aQ
	}
	bp = bm
aR:
	U = bp
	V = ax
	W = dx
	goto O
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = dz
	goto aR
P:
	m.StepsLeft = b - 1
	dB = Fn9492(m, U, W, V)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = U
		k = V
		l = d
		n = W
		o = 3
		goto a
	}
	ay = dB
	goto Q
R:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dE&-3145729 | ay
	goto S
U:
	bq = base.B2i32(X == 3145728)
	if X == 3145728 {
		aC = bq
		Y = az
		z = d
		Z = aA
		goto ab
	}
	br = bq
	goto V
X:
	bv = bs
	goto Y
aa:
	m.StepsLeft = b
	return aB
ac:
	m.StepsLeft = b - 1
	dJ = Fn8753(m, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = aC
		k = Y
		l = z
		n = Z
		o = 4
		goto a
	}
	aa = dJ
	goto ad
ae:
	dM = m.G1
	if dM == 2 {
		goto aS
	}
	aD = aa
aT:
	dT = m.G1
	dU = m.G1
	if dU == 2 {
		goto aU
	}
	bz = 0
aV:
	if base.B2i32(dT == 0)|base.B2i32(bz == 0) != 0 {
		goto aW
	}
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
aZ:
	ed = m.G1
	if ed == 1 {
		j = aa
		k = Y
		l = z
		n = Z
		o = 5
		goto a
	}
	goto af
aS:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aD = dS
	goto aT
a0:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bA
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aD
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bA
	goto aZ
aU:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bz = d0
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5234(m, aD, 6, 10)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto a0
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bB = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	A = ab
	aI = 6
	bC = bB
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	aJ = bB
a4:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto a5
	}
	ac = base.B2i32(A != 10)
a6:
	if ac != 0 {
		goto a7
	}
	bD = 1
a8:
	if bD != 0 {
		goto a9
	}
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	aK = ac
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aJ == 1) != 0 {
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
		j = ab
		k = aE
		l = aF
		n = aG
		o = 6
		goto a
	}
	goto ai
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	A = el
	aI = em
	bC = en
	goto a2
n:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bI
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bH
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	goto bg
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aJ = eu
	goto a4
a5:
	ac = bC
	goto a6
a7:
	bD = ev
	goto a8
a9:
	ex = m.G1
	bE = 0
	if base.B2i32(ex == bE)|base.B2i32(aJ == bE) != 0 {
		goto bh
	}
bi:
	ez = m.G1
	if ez == 0 {
		goto bj
	}
	goto ba
bh:
	bF = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, bF)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bH = ac
		bI = bF
		goto n
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	eB = Fn5080(m, A)
	a = m.M
	b = m.StepsLeft
	aK = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5079(m, A, aK, aI)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eD = m.G1
	if eD == bG {
		bH = aK
		bI = bG
		goto n
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ, a0, h, i int32
	var C, ag, Y, ah, D, a1, a2, a3, a4, a5, a6, a7, j, a8, ai, aj int32
	var Z, E, a9, ak, F, ba, bb, bc, bd, be, G, bf, bg, bh, bi, e int32
	var o, y, al, bj, bk, bl, bm, bn, bo, bp, aa, bq, p, br, bs, am int32
	var an, ao, H, I, bt, ab, ap, bu, aq, bv, bw, bx, ar, by, as, J int32
	var K, bz, bA, ac, bB, at, bC, bD, au, av, aw, ax, bE, bF, bG, bH int32
	var bI, bJ, L, bK, bL, bM, ay, bN, c, bO, az, bP, N, z, bQ, aA int32
	var bR, aB, k, l, bS, bT, d, bU, bV, aC, bW, f, bX, bY, O, bZ int32
	var b0, b1, aD, b2, b3, b4, b5, aE, b6, aF, P, A, b7, b8, Q, b9 int32
	var ca, aG, cb, cc, B, R, aH, cd, ce, S, ad, ae, cf, cg, ch, aI int32
	var T, U, V, W, X, ci, aJ, aK, aL, aM, aN, aO, cj, ck, af, cl int32
	var cm, cn, q, r, s, t, u, v, w, co, cp, cq, cr, cs, ct, n int32
	var cu, cv, cw int32
	x = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	h = l0
	i = l1
	C = l2
	ag = x
	Y = x
	ah = x
	D = x
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	j = x
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	Z = ag
	E = ah
k:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(j == ak) != 0 {
		goto l
	}
	c = C
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	N = Z
	z = Y
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	k = N
	l = D
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	d = z
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	f = i
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	O = h
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	aD = O
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	P = aD
	A = k
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	Q = P
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	aG = Q
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	S = aG
	ad = c
	ae = A
H:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	aI = S
J:
	T = aI
	U = f
	V = ad
	W = ae
	X = d
b:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	aJ = T
	aK = U
	aL = V
	aM = W
	aN = X
	aO = l
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	af = aJ
N:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cn = m.G1
	if cn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aU
	i = a0
	C = aV
	ag = aW
	Y = aX
	ah = aY
	D = aZ
	goto g
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = w
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
	m.StepsLeft = b
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	j = a7
	goto i
j:
	ai = m.G0
	aj = ai - 16
	m.G0 = aj
	Z = ai
	E = aj
	goto k
l:
	F = 0
	ba = m.G1
	if ba == 2 {
		goto R
	}
	e = C
	o = 27870368
	y = F
	al = F
S:
	bj = m.G1
	if bj == 2 {
		goto T
	}
	aa = F
U:
	bq = m.G1
	if bq != 0 {
		goto V
	}
	p = base.B2i32(e == 0)
W:
	br = m.G1
	if br == 0 {
		goto X
	}
	ao = F
	H = y
	I = p
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
aa:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(aa == aq) != 0 {
		goto ab
	}
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	J = H
	K = I
c:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	ac = o
ah:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(aa == 1) != 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		q = h
		r = i
		s = C
		t = Z
		u = Y
		v = D
		w = 0
		goto a
	}
	c = ay
	goto m
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e = bf
	o = bg
	y = bi
	al = bh
	goto S
e:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ax
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	ay = 0
	goto d
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aa = bp
	goto U
V:
	p = al
	goto W
X:
	if p != 0 {
		J = y
		K = p
		goto c
	}
	if e&3 != 0 {
		J = y
		K = p
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs&31 != 12 {
		J = y
		K = p
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+16)))
	an = am & -2
	ao = an
	H = am
	I = an
	goto Y
Z:
	ab = ao
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == ab {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if ap != 0 {
		ab = ap
		goto al
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5076(m, I, o)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		au = o
		av = H
		aw = I
		ax = 0
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ar = e + 20
	if H&1 != 0 {
		goto am
	}
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = by
an:
	ay = as
	goto d
am:
	as = ar
	goto an
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = bA
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5077(m, e, ac)
	a = m.M
	b = m.StepsLeft
	at = 1
	bC = m.G1
	if bC == at {
		au = ac
		av = J
		aw = K
		ax = at
		goto e
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	bP = *(*int32)(unsafe.Add(a, uint32(c+180)))
	N = base.B2i32(bP == 0)
	z = az
	goto o
p:
	if N != 0 {
		aJ = h
		aK = i
		aL = c
		aM = N
		aN = z
		aO = D
		goto L
	}
	aA = c + 160
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = 3
	k = aA
	l = base.B2i32(bR&aB == aB)
	goto q
r:
	if l != 0 {
		T = h
		U = i
		V = c
		W = k
		X = z
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z+28)))
	d = bT
	goto s
t:
	m.StepsLeft = b - 1
	bV = Fn5237(m, h, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bW = m.G1
	if bW == aC {
		q = h
		r = i
		s = c
		t = k
		u = d
		v = l
		w = aC
		goto a
	}
	f = bV
	goto u
v:
	bY = *(*int32)(unsafe.Add(a, uint32(c+180)))
	O = bY
	goto w
x:
	m.StepsLeft = b - 1
	b0 = Fn3984(m, O, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		q = O
		r = f
		s = c
		t = k
		u = d
		v = l
		w = 2
		goto a
	}
	aD = b0
	goto y
z:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	b4 = b3 & 127
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aE = b5 + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b6 | 2
	aF = *(*int32)(unsafe.Add(a, uint32(c+192)))
	P = base.B2i32(aF == 0)
	A = aF
	goto A
B:
	if P != 0 {
		aG = P
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	Q = b8
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = Q
		r = f
		s = c
		t = A
		u = d
		v = l
		w = 3
		goto a
	}
	goto E
G:
	cc = base.B2i32(c != d)
	if c != d {
		T = cc
		U = f
		V = c
		W = A
		X = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+24)))
	R = *(*int32)(unsafe.Add(a, uint32(B+20)))
	aH = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cd = base.B2i32(aH&(R^-1) == 0)
	if aH&(R^-1) == 0 {
		T = cd
		U = f
		V = B
		W = R
		X = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B+28)))
	S = ce
	ad = B
	ae = R
	goto H
I:
	m.StepsLeft = b - 1
	cg = Fn10030(m, S, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = S
		r = f
		s = ad
		t = ae
		u = d
		v = l
		w = 4
		goto a
	}
	aI = cg
	goto J
K:
	m.G0 = E + 16
	m.StepsLeft = b
	return 2
M:
	ck = *(*int32)(unsafe.Add(a, _consts[90]))
	af = ck
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25293658, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		q = af
		r = aK
		s = aL
		t = aM
		u = aN
		v = aO
		w = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10374(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, c, R, S, T int32
	var U, aS, aT, aU, aV, aW, aX, aY, e, aZ, ak, x, a0, a1, a2, a3 int32
	var a4, y, a5, a6, a7, a8, a9, f, z, A, al, am, ba, bb, bc, bd int32
	var be, bf, bg, K, bh, bi, an, o, B, bj, bk, ao, ap, V, C, D int32
	var bl, L, W, X, bm, aq, bn, bo, ar, bp, as, bq, N, br, E, F int32
	var G, bs, at, bt, bu, au, av, aw, bv, bw, bx, Y, by, bz, bA, Z int32
	var aa, ab, ac, bB, bC, bD, bE, bF, bG, H, bH, bI, bJ, ax, bK, d int32
	var bL, ay, az, O, p, q, bM, r, bN, bO, bP, aA, bQ, ad, bR, ae int32
	var bS, bT, bU, af, bV, ag, bW, bX, bY, aB, P, bZ, aC, aD, ah, s int32
	var b0, aE, g, t, b1, b2, b3, b4, b5, b6, ai, b7, b8, aF, u, b9 int32
	var ca, I, cb, cc, cd, ce, aG, cf, Q, cg, ch, ci, aH, cj, aj, ck int32
	var cl, cm, cn, co, h, i, j, k, l, n, cp, cq, cr, cs, ct, cu int32
	var J, cv, cw, cx int32
	_ = cl
	v = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	c = l0
	R = v
	S = v
	T = v
	U = v
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	e = v
k:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(e == ak) != 0 {
		goto l
	}
	d = T
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	O = R
	p = S
	q = U
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	r = O
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
s:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ad = r
u:
	bR = m.G1
	if bR == 0 {
		P = ad
		goto c
	}
	ae = ad
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	af = ae
x:
	bV = m.G1
	if bV == 0 {
		P = af
		goto c
	}
	ag = af
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aB = ag
A:
	P = aB
c:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	ah = P
	s = p
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	g = ah
	t = q
E:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	ai = s
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	aF = ai
K:
	u = aF
d:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	I = u
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aG = c
Q:
	cf = m.G1
	if cf == 0 {
		goto b
	}
	Q = aG
R:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aH = Q
T:
	cj = m.G1
	if cj == 0 {
		goto b
	}
	aj = aH
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
b:
	cn = m.G1
	if cn == 0 {
		goto W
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
	c = aN
	R = aR
	S = aO
	T = aP
	U = aQ
	goto i
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = n
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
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
	e = aY
	goto k
l:
	x = 0
	a0 = m.G1
	if a0 == 2 {
		goto X
	}
	f = c
	z = x
	A = x
	al = x
	am = x
Y:
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	K = x
aa:
	bh = m.G1
	if bh == 0 {
		goto ab
	}
	o = al
	B = am
ac:
	bj = m.G1
	if bj == 0 {
		goto ad
	}
	V = z
	C = A
	D = o
ae:
	bl = m.G1
	if bl == 0 {
		goto af
	}
	X = V
ag:
	bm = m.G1
	aq = 0
	if base.B2i32(bm == aq)|base.B2i32(K == aq) != 0 {
		goto ah
	}
ai:
	bo = m.G1
	if bo == 0 {
		goto aj
	}
	ar = X
ak:
	bp = m.G1
	if bp == 0 {
		goto al
	}
	E = ar
	F = C
	G = D
e:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(K == 1) != 0 {
		goto am
	}
an:
	bu = m.G1
	if bu == 0 {
		goto ao
	}
	au = E
	av = F
	aw = G
ap:
	bv = m.G1
	if bv == 0 {
		goto aq
	}
	Y = au
ar:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(K == 2) != 0 {
		goto as
	}
at:
	bA = m.G1
	if bA == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bK = m.G1
	if bK == 1 {
		h = c
		i = R
		j = S
		k = T
		l = U
		n = 0
		goto a
	}
	d = ax
	goto m
X:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f = a5
	z = a6
	A = a9
	al = a7
	am = a8
	goto Y
f:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aa
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ax = 0
	goto g
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = bg
	goto aa
ab:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	o = base.B2i32(f == 0)
	B = an
	goto ac
ad:
	if o != 0 {
		E = z
		F = A
		G = o
		goto e
	}
	if f&3 != 0 {
		E = z
		F = A
		G = o
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk&31 != 12 {
		E = z
		F = A
		G = o
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ap = ao & -2
	V = ap
	C = ao
	D = ap
	goto ae
af:
	L = V
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27866816 {
		ar = L
		goto ak
	}
	W = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if W != 0 {
		L = W
		goto av
	}
	X = W
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5076(m, D, 27866816)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		Z = X
		aa = C
		ab = D
		ac = 0
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	as = f + 20
	if C&1 == 0 {
		goto aw
	}
	N = as
ax:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(N+28))))
	if br&14336 == 6144 {
		au = N
		av = C
		aw = D
		goto ap
	}
	m.G0 = B + 16
	ax = N
	goto g
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	N = bq
	goto ax
am:
	m.StepsLeft = b - 1
	Fn5077(m, f, 25267078)
	a = m.M
	b = m.StepsLeft
	at = 1
	bt = m.G1
	if bt == at {
		Z = E
		aa = F
		ab = G
		ac = at
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bx = Fn7579(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	Y = bw
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5036(m, Y, 25386320, B)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		Z = Y
		aa = av
		ab = aw
		ac = 2
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ay = d + 28
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	O = az
	p = ay
	q = az & 16384
	goto o
p:
	if q != 0 {
		P = O
		goto c
	}
	r = int32(uint32(O)>>11)&7 - 1
	goto q
r:
	switch r {
	case 0:
	case 1:
		ae = r
		goto v
	default:
		ag = r
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn10322(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bQ = m.G1
	if bQ == aA {
		h = c
		i = r
		j = p
		k = d
		l = q
		n = aA
		goto a
	}
	ad = bP
	goto u
w:
	m.StepsLeft = b - 1
	bT = Fn10340(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = c
		i = ae
		j = p
		k = d
		l = q
		n = 2
		goto a
	}
	af = bT
	goto x
z:
	m.StepsLeft = b - 1
	bX = Fn10341(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = c
		i = ag
		j = p
		k = d
		l = q
		n = 3
		goto a
	}
	aB = bX
	goto A
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aD = 448
	ah = base.B2i32(aC&aD != aD)
	s = aC
	goto C
D:
	if ah != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	g = aE
	t = base.B2i32(aE == 2)
	goto E
F:
	if t != 0 {
		u = s
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[91]))
	if b2 == g {
		u = s
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[92]))
	if b3 == g {
		u = s
		goto d
	}
	goto G
H:
	m.StepsLeft = b - 1
	b5 = Fn10404(m, g, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = c
		i = g
		j = s
		k = d
		l = t
		n = 4
		goto a
	}
	ai = b5
	goto I
J:
	if ai != 0 {
		goto b
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	aF = b8
	goto K
L:
	ca = u & 49151
	*(*uint16)(unsafe.Add(a, uint32(d+28))) = uint16(ca)
	I = int32(uint32(u)>>11)&7 - 1
	goto M
N:
	switch I {
	case 0:
	case 1:
		Q = c
		goto R
	default:
		aj = c
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	cd = Fn10322(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = c
		i = g
		j = I
		k = d
		l = t
		n = 5
		goto a
	}
	aG = cd
	goto Q
S:
	m.StepsLeft = b - 1
	ch = Fn10340(m, Q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = Q
		i = g
		j = I
		k = d
		l = t
		n = 6
		goto a
	}
	aH = ch
	goto T
V:
	m.StepsLeft = b - 1
	cl = Fn10341(m, aj)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = aj
		i = g
		j = I
		k = d
		l = t
		n = 7
		goto a
	}
	goto b
W:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	m.StepsLeft = b
	return int32(uint32(co)>>5)&14 | 1
}
func Fn10375(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, aY, c, T, U, o int32
	var V, aZ, a0, a1, a2, a3, a4, a5, e, a6, an, v, a7, a8, a9, ba int32
	var bb, w, bc, bd, be, bf, bg, f, x, y, ao, ap, bh, bi, bj, bk int32
	var bl, bm, bn, I, bo, bp, aq, p, z, bq, br, ar, as, W, A, B int32
	var bs, J, X, Y, bt, at, bu, bv, au, bw, av, bx, K, by, C, D int32
	var E, bz, aw, bA, bB, ax, ay, az, bC, bD, bE, Z, bF, bG, bH, aa int32
	var ab, ac, ad, bI, bJ, bK, bL, bM, bN, F, bO, bP, bQ, aA, bR, d int32
	var bS, aB, L, q, bT, r, bU, bV, bW, aC, bX, ae, bY, af, bZ, b0 int32
	var b1, ag, b2, ah, b3, b4, b5, aD, N, b6, aE, b7, ai, s, b8, aF int32
	var O, g, b9, aG, ca, aH, aI, aj, cb, cc, cd, ak, ce, aJ, P, cf int32
	var aK, al, aL, G, Q, R, cg, ch, ci, cj, aM, ck, S, cl, cm, cn int32
	var aN, co, am, cp, cq, cr, cs, ct, aO, h, i, j, k, l, n, cu int32
	var cv, cw, cx, cy, cz, H, cA, cB, cC int32
	_ = cq
	t = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	c = l0
	T = t
	U = t
	o = t
	V = t
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	e = t
k:
	a6 = m.G1
	an = 0
	if base.B2i32(a6 == an)|base.B2i32(e == an) != 0 {
		goto l
	}
	d = U
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	L = T
	q = V
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	r = L
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ae = r
u:
	bY = m.G1
	if bY == 0 {
		N = ae
		goto c
	}
	af = ae
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	ag = af
x:
	b2 = m.G1
	if b2 == 0 {
		N = ag
		goto c
	}
	ah = ag
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aD = ah
A:
	N = aD
c:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	ai = N
	s = q
C:
	b8 = m.G1
	if b8 == 0 {
		goto D
	}
	O = ai
	g = o
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	aj = O
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	ak = aj
I:
	ce = m.G1
	if ak != 0 {
		goto J
	}
	aJ = 1
K:
	if aJ == 0 {
		goto b
	}
	P = ak
d:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	G = P
	Q = d
	R = g
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
O:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aM = c
Q:
	ck = m.G1
	if ck == 0 {
		goto b
	}
	S = aM
R:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aN = S
T:
	co = m.G1
	if co == 0 {
		goto b
	}
	am = aN
U:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
b:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aU
	T = aY
	U = aV
	o = aW
	V = aX
	goto i
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = n
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	e = a5
	goto k
l:
	v = 0
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	f = c
	x = v
	y = v
	ao = v
	ap = v
Y:
	bh = m.G1
	if bh == 2 {
		goto Z
	}
	I = v
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	p = ao
	z = ap
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	W = x
	A = y
	B = p
ae:
	bs = m.G1
	if bs == 0 {
		goto af
	}
	Y = W
ag:
	bt = m.G1
	at = 0
	if base.B2i32(bt == at)|base.B2i32(I == at) != 0 {
		goto ah
	}
ai:
	bv = m.G1
	if bv == 0 {
		goto aj
	}
	au = Y
ak:
	bw = m.G1
	if bw == 0 {
		goto al
	}
	C = au
	D = A
	E = B
e:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(I == 1) != 0 {
		goto am
	}
an:
	bB = m.G1
	if bB == 0 {
		goto ao
	}
	ax = C
	ay = D
	az = E
ap:
	bC = m.G1
	if bC == 0 {
		goto aq
	}
	Z = ax
ar:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(I == 2) != 0 {
		goto as
	}
at:
	bH = m.G1
	if bH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		h = c
		i = T
		j = U
		k = o
		l = V
		n = 0
		goto a
	}
	d = aA
	goto m
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f = bc
	x = bd
	y = bg
	ao = be
	ap = bf
	goto Y
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ab
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aA = 0
	goto g
Z:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	I = bn
	goto aa
ab:
	bp = m.G0
	aq = bp - 16
	m.G0 = aq
	p = base.B2i32(f == 0)
	z = aq
	goto ac
ad:
	if p != 0 {
		C = x
		D = y
		E = p
		goto e
	}
	if f&3 != 0 {
		C = x
		D = y
		E = p
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br&31 != 12 {
		C = x
		D = y
		E = p
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	as = ar & -2
	W = as
	A = ar
	B = as
	goto ae
af:
	J = W
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27866816 {
		au = J
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if X != 0 {
		J = X
		goto av
	}
	Y = X
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5076(m, B, 27866816)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aa = Y
		ab = A
		ac = B
		ad = 0
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	av = f + 20
	if A&1 == 0 {
		goto aw
	}
	K = av
ax:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(K+28))))
	if by&14336 == 6144 {
		ax = K
		ay = A
		az = B
		goto ap
	}
	m.G0 = z + 16
	aA = K
	goto g
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	K = bx
	goto ax
am:
	m.StepsLeft = b - 1
	Fn5077(m, f, 25267078)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bA = m.G1
	if bA == aw {
		aa = C
		ab = D
		ac = E
		ad = aw
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bE = Fn7579(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	Z = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25386320, z)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aa = Z
		ab = ay
		ac = az
		ad = 2
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	L = aB & 16384
	q = aB
	goto o
p:
	if L != 0 {
		N = L
		goto c
	}
	r = int32(uint32(q)>>11)&7 - 1
	goto q
r:
	switch r {
	case 0:
	case 1:
		af = r
		goto v
	default:
		ah = r
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bW = Fn10322(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		h = c
		i = r
		j = d
		k = o
		l = q
		n = aC
		goto a
	}
	ae = bW
	goto u
w:
	m.StepsLeft = b - 1
	b0 = Fn10340(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = af
		j = d
		k = o
		l = q
		n = 2
		goto a
	}
	ag = b0
	goto x
z:
	m.StepsLeft = b - 1
	b4 = Fn10341(m, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = ah
		j = d
		k = o
		l = q
		n = 3
		goto a
	}
	aD = b4
	goto A
B:
	aE = d + 24
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	ai = b7 & 511
	s = aE
	goto C
D:
	if ai != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	O = base.B2i32(aF == 2)
	g = aF
	goto E
F:
	if O != 0 {
		P = O
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	ca = base.B2i32(g == aG)
	if g == aG {
		P = ca
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[92]))
	aI = base.B2i32(g == aH)
	if g == aH {
		P = aI
		goto d
	}
	aj = aI
	goto G
H:
	m.StepsLeft = b - 1
	cc = Fn10404(m, g, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = c
		i = aj
		j = d
		k = g
		l = s
		n = 4
		goto a
	}
	ak = cc
	goto I
J:
	aJ = ce
	goto K
L:
	aK = d + 28
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = al & 49151
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aL)
	G = int32(uint32(al)>>11)&7 - 1
	Q = al
	R = aL
	goto M
N:
	switch G {
	case 0:
	case 1:
		S = c
		goto R
	default:
		am = c
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	ci = Fn10322(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = c
		i = G
		j = Q
		k = R
		l = s
		n = 5
		goto a
	}
	aM = ci
	goto Q
S:
	m.StepsLeft = b - 1
	cm = Fn10340(m, S)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = S
		i = G
		j = Q
		k = R
		l = s
		n = 6
		goto a
	}
	aN = cm
	goto T
V:
	m.StepsLeft = b - 1
	cq = Fn10341(m, am)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = am
		i = G
		j = Q
		k = R
		l = s
		n = 7
		goto a
	}
	goto b
W:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = 1
	m.StepsLeft = b
	return ct<<(uint(aO)%32)&1022 | aO
}
func Fn10401(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, a8, a9, ba, bb, bc, l, bd, be, bf, bg, S, s, ai, aj, bh int32
	var bi, bj, bk, bl, bm, bn, n, bo, ak, al, F, G, t, bp, am, an int32
	var T, bq, ao, ap, br, bs, bt, bu, bv, U, bw, aq, bx, by, bz, bA int32
	var bB, bC, bD, ar, bE, as, bF, H, bG, at, au, bH, bI, e, bJ, av int32
	var aw, ax, bK, ay, bL, bM, bN, bO, bP, bQ, bR, V, bS, bT, bU, W int32
	var bV, X, bW, az, bX, aA, b, bY, I, bZ, aB, aC, Y, b0, aD, b1 int32
	var b2, b3, b4, b5, Z, b6, aE, b7, b8, b9, ca, cb, cc, cd, aF, ce int32
	var aG, cf, J, cg, aH, aI, ch, ci, f, cj, aJ, aK, aL, ck, aM, cl int32
	var cm, cn, co, cp, cq, cr, aa, cs, ct, cu, ab, aN, cv, ac, cw, aO int32
	var cx, aP, d, cy, K, cz, aQ, aR, aS, ad, cA, cB, cC, ae, cD, i int32
	var u, cE, cF, aT, cG, cH, L, cI, cJ, cK, aU, v, cL, w, x, y int32
	var z, cM, cN, cO, cP, cQ, cR, o, cS, cT, cU int32
	var aV, cV, cW, aW, aX, aY, aZ, af, N, a0, p, O, a1, P, A, cX int64
	var cY, j, a2, a3, g, a4, ag, cZ, a5, q, r, Q, B, c0, c1, k int64
	var a6, a7, h, ah, C, D, E int64
	R = 0
	aV = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	S = l0
	s = l1
	ai = R
	aW = aV
	aX = aV
	aj = R
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	n = R
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	F = S
	G = ai
	af = aW
	N = aX
	t = aj
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	T = F
	P = af
	A = N
o:
	bq = m.G1
	ao = 0
	if base.B2i32(bq == ao)|base.B2i32(n == ao) != 0 {
		goto p
	}
	X = T
q:
	bW = m.G1
	if bW == 0 {
		b = X
		q = P
		r = A
		goto f
	}
	az = X
	a4 = P
	ag = A
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	aA = az
	a5 = a4
t:
	b = aA
	q = a5
	r = ag
f:
	bY = m.G1
	if bY != 0 {
		goto u
	}
	I = base.B2i32(q&1 == 0)
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	Y = I
	B = q
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	ac = Y
z:
	cw = m.G1
	if cw == 0 {
		d = ac
		C = B
		goto g
	}
	aO = ac
	ah = B
A:
	cx = m.G1
	if cx != 0 {
		goto B
	}
	aP = base.I32_wrap_i64(ah)
C:
	d = aP
	C = ah
g:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	K = G
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	ad = K
G:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	ae = b
I:
	cD = m.G1
	if cD == 0 {
		v = ae >> 1
		goto b
	}
	i = ae
	u = ad
c:
	cE = m.G1
	if cE == 0 {
		goto J
	}
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
	L = u
M:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	aU = L
O:
	v = aU
b:
	cL = m.G1
	if cL == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l)+12))
	cW = *(*int64)(unsafe.Add(a, uint32(l)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bd
	s = bg
	ai = be
	aW = cV
	aX = cW
	aj = bf
	goto i
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = z
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = t
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = c
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = bn
	goto k
l:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	aY = *(*int64)(unsafe.Add(a, uint32(S)))
	aZ = aY & 1
	F = base.B2i32(aZ == 0)
	G = ak
	af = aZ
	N = aY
	t = al
	goto m
n:
	if F != 0 {
		az = F
		a4 = af
		ag = N
		goto r
	}
	a0 = 1
	p = N >> (uint(a0) % 64)
	O = *(*int64)(unsafe.Add(a, uint32(s)))
	if base.I32_wrap_i64(O&a0) != 0 {
		goto Q
	}
	am = base.B2i32(2147483647 < uint64(p+1073741824))
	if am == 0 {
		goto R
	}
	T = am
	P = O
	A = p
	goto o
Q:
	a1 = O >> 1
	v = base.B2i32(a1 < p) - base.B2i32(p < a1)
	goto b
R:
	an = 1
	b = base.I32_wrap_i64(p)<<(uint(an)%32) | an
	q = O
	r = p
	goto f
p:
	ap = 0
	br = m.G1
	if br == 2 {
		goto S
	}
	j = A
	aq = ap
	a2 = 0
T:
	bx = m.G1
	if bx == 2 {
		goto U
	}
	ar = ap
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	H = aq
	g = a2
X:
	bG = m.G1
	at = 0
	if base.B2i32(bG == at)|base.B2i32(ar == at) != 0 {
		goto Y
	}
	e = H
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		w = T
		x = s
		y = G
		D = P
		E = A
		z = 0
		goto a
	}
	X = W
	goto q
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bv)))
	cX = *(*int64)(unsafe.Add(a, uint32(U)))
	cY = *(*int64)(unsafe.Add(a, uint32(U)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	j = cX
	aq = bw
	a2 = cY
	goto T
ab:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = g
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	W = 0
	goto d
U:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ar = bD
	goto V
W:
	if !(uint64(j+1073741824) <= 2147483647) {
		a3 = j >> 63
		bF = *(*int32)(unsafe.Add(a, _consts[29]))
		H = bF
		g = a3 ^ j - a3
		goto X
	}
	as = 1
	W = base.I32_wrap_i64(j)<<(uint(as)%32) | as
	goto d
Y:
	au = 1
	m.StepsLeft = c - 1
	bH = Fn4174(m, H, 2, au)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == au {
		goto ab
	}
	e = bH
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av&16384 != 0 {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = g
	if 4294967296 <= uint64(g) {
		goto ad
	}
	ay = base.B2i32(base.I32_wrap_i64(g) != 0)
ae:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ay
af:
	if j < 0 {
		goto ag
	}
ah:
	W = e
	goto d
ac:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = g
	if base.I32_wrap_i64(g) != 0 {
		goto ai
	}
	aw = 0
aj:
	if 4294967296 <= uint64(g) {
		goto ak
	}
	ax = aw
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = av&-16744449 | ax
	goto af
ai:
	aw = 32768
	goto aj
ak:
	ax = 65536
	goto al
ad:
	ay = 2
	goto ae
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bL & -8193
	goto ah
s:
	cZ = *(*int64)(unsafe.Add(a, uint32(s)))
	aA = base.I32_wrap_i64(ag)
	a5 = cZ
	goto t
u:
	I = s
	goto v
w:
	if I != 0 {
		aO = I
		ah = q
		goto A
	}
	Q = q >> 1
	aB = base.B2i32(2147483647 < uint64(Q+1073741824))
	if aB != 0 {
		Y = aB
		B = Q
		goto x
	}
	aC = 1
	d = base.I32_wrap_i64(Q)<<(uint(aC)%32) | aC
	C = Q
	goto g
y:
	aD = 0
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	k = B
	aE = aD
	a6 = 0
an:
	b7 = m.G1
	if b7 == 2 {
		goto ao
	}
	aF = aD
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	J = aE
	h = a6
ar:
	cg = m.G1
	aH = 0
	if base.B2i32(cg == aH)|base.B2i32(aF == aH) != 0 {
		goto as
	}
	f = J
at:
	cj = m.G1
	if cj == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cv = m.G1
	if cv == aN {
		w = b
		x = Y
		y = G
		D = B
		E = r
		z = aN
		goto a
	}
	ac = ab
	goto z
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	c0 = *(*int64)(unsafe.Add(a, uint32(Z)))
	c1 = *(*int64)(unsafe.Add(a, uint32(Z)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	k = c0
	aE = b6
	a6 = c1
	goto an
av:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = h
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	ab = 0
	goto e
ao:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aF = cd
	goto ap
aq:
	if !(uint64(k+1073741824) <= 2147483647) {
		a7 = k >> 63
		cf = *(*int32)(unsafe.Add(a, _consts[29]))
		J = cf
		h = a7 ^ k - a7
		goto ar
	}
	aG = 1
	ab = base.I32_wrap_i64(k)<<(uint(aG)%32) | aG
	goto e
as:
	aI = 1
	m.StepsLeft = c - 1
	ch = Fn4174(m, J, 2, aI)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == aI {
		goto av
	}
	f = ch
	goto at
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ&16384 != 0 {
		goto aw
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(ck))) = h
	if 4294967296 <= uint64(h) {
		goto ax
	}
	aM = base.B2i32(base.I32_wrap_i64(h) != 0)
ay:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aM
az:
	if k < 0 {
		goto aA
	}
aB:
	ab = f
	goto e
aw:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto aC
	}
	aK = 0
aD:
	if 4294967296 <= uint64(h) {
		goto aE
	}
	aL = aK
aF:
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ&-16744449 | aL
	goto az
aC:
	aK = 32768
	goto aD
aE:
	aL = 65536
	goto aF
ax:
	aM = 2
	goto ay
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cl & -8193
	goto aB
B:
	aP = aO
	goto C
D:
	if b&d&1 == 0 {
		K = base.B2i32(b == 0)
		goto E
	}
	if b < d {
		v = -1
		goto b
	}
	v = base.B2i32(d < b)
	goto b
F:
	if K != 0 {
		i = b
		u = K
		goto c
	}
	aQ = b & 3
	if aQ != 0 {
		i = b
		u = aQ
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = base.B2i32(aR&31 != 10)
	if aR&31 != 10 {
		i = b
		u = aS
		goto c
	}
	ad = aS
	goto G
H:
	m.StepsLeft = c - 1
	cB = Fn4236(m, b, d)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		w = b
		x = d
		y = ad
		D = C
		E = r
		z = 2
		goto a
	}
	ae = cB
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	goto K
L:
	aT = 1
	m.StepsLeft = c - 1
	cG = Fn10834(m, i, 135, aT, t)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == aT {
		w = i
		x = d
		y = u
		D = C
		E = r
		z = 3
		goto a
	}
	L = cG
	goto M
N:
	m.StepsLeft = c - 1
	cJ = Fn4189(m, L, i, d)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		w = i
		x = d
		y = L
		D = C
		E = r
		z = 4
		goto a
	}
	aU = cJ
	goto O
P:
	m.G0 = t + 16
	m.StepsLeft = c
	return v
}
func Fn10495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9517(m, b)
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
	aL = Fn10522(m, f, g, q)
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
	aR = Fn4593(m, b, d)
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
	y = b
	z = r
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
	y = a0
	z = a1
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
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z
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
	Fn9544(m, y, z)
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
	bo = Fn4593(m, b, d)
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
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	if bs <= ai {
		A = 0
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[12])))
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
	bB = Fn9490(m, D, C, 0, E)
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
	Fn5180(m, b)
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
func Fn10783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aZ = Fn5602(m, G, r, H)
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
	Fn5606(m, c, g)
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
	Fn5606(m, c, h)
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
func Fn10934(m *base.Module, l0 int32, l1 int32) {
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
	Fn10941(m, c, x, v)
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
	by = Fn5602(m, S, B, T)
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
	bN = *(*int32)(unsafe.Add(a, _consts[46]))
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
	m.StepsLeft = b - 1
	bO = Fn11093(m)
	a = m.M
	b = m.StepsLeft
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
	bU = Fn5614(m, az, 48)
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
	bX = 28472764
	aA = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aA
	*(*int32)(unsafe.Add(a, _consts[93])) = aA + 1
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
	cg = *(*int32)(unsafe.Add(a, _consts[94]))
	G = cg
	H = aG
	goto ac
ad:
	if G == 0 {
		goto aj
	}
	ci = *(*int32)(unsafe.Add(a, _consts[95]))
	if ci == 0 {
		aa = G
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aH
	I = aH
	goto ae
aj:
	aa = 28490368
	goto d
af:
	m.StepsLeft = b - 1
	ck = Fn11147(m, I)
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
	Fn10839(m, c, e, d)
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
func Fn11033(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aO, aP, aQ, aR, aS, x, aT, aU, aV, aW, y, al, am, Q, aX int32
	var aY, aZ, a0, a1, a2, a3, o, a4, an, R, z, S, i, a5, c, a6 int32
	var p, ao, q, ap, a7, T, aq, A, r, B, ar, C, D, s, a8, as int32
	var d, a9, ba, U, bb, at, au, av, bc, e, bd, t, aw, u, ax, be int32
	var V, ay, E, j, W, F, G, H, bf, X, v, bg, bh, az, Y, aA int32
	var aB, bi, f, g, h, bj, aC, aD, bk, bl, bm, bn, bo, Z, bp, bq int32
	var br, I, aa, ab, bs, bt, bu, bv, bw, bx, by, ac, bz, aE, bA, bB int32
	var ad, bC, aF, bD, bE, aG, aH, bF, bG, bH, bI, bJ, bK, ae, bL, bM int32
	var bN, bO, bP, k, l, n, bQ, aI, aJ, bR, bS, bT, bU, bV, af, bW int32
	var bX, bY, J, ag, ah, bZ, b0, b1, b2, b3, b4, b5, ai, b6, aK, b7 int32
	var b8, aj, b9, aL, ca, cb, aM, aN, cc, cd, ce, cf, cg, ch, ak, ci int32
	var cj, ck, cl, cm, K, L, N, O, cn, co, cp, cq, cr, cs, P, ct int32
	var cu, cv int32
	w = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	y = l0
	al = w
	am = w
	Q = w
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	o = w
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	z = y
	S = al
	i = am
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	C = z
	D = S
	s = Q
m:
	a8 = m.G1
	as = 0
	if base.B2i32(a8 == as)|base.B2i32(o == as) != 0 {
		goto n
	}
	U = C
o:
	bb = m.G1
	if bb == 0 {
		Y = U
		aA = D
		aB = s
		goto p
	}
	at = U
	au = D
	av = s
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	F = at
	G = au
	H = av
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	az = F
u:
	Y = az
	aA = G
	aB = H
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	f = Y
	g = aA
	h = aB
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	k = f
	l = g
	n = h
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aT
	al = aW
	am = aU
	Q = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = O
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	o = a3
	goto i
j:
	an = m.G0
	R = an - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = y
	z = base.B2i32(y != 10)
	S = an
	i = R
	goto k
l:
	if z != 0 {
		at = z
		au = S
		av = Q
		goto q
	}
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ao & 2147418113
	if q == 858980353 {
		f = p
		g = q
		h = c
		goto a
	}
	if q == 1145307137 {
		f = p
		g = q
		h = c
		goto a
	}
	if ao&2 == 0 {
		goto C
	}
	A = p
	r = q
D:
	if r == 858980353 {
		f = A
		g = r
		h = c
		goto a
	}
	if r == 1145307137 {
		f = A
		g = r
		h = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A-4)))
	ar = base.B2i32(B == 0)
	if B == 0 {
		f = B
		g = ar
		h = c
		goto a
	}
	C = B
	D = ar
	s = c
	goto m
C:
	ap = p
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	T = a7 & -4
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq&2 == 0 {
		ap = T
		goto E
	}
	A = T
	r = aq & 2147418113
	goto D
n:
	d = 0
	m.StepsLeft = b - 1
	a9 = Fn11032(m, s, C, d, d, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		K = C
		L = D
		N = s
		O = d
		goto c
	}
	U = a9
	goto o
r:
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aw & 2147418113
	if u == 858980353 {
		k = t
		l = u
		n = e
		goto b
	}
	if u == 1145307137 {
		k = t
		l = u
		n = e
		goto b
	}
	if aw&2 == 0 {
		goto F
	}
	E = t
	j = u
G:
	if j == 858980353 {
		k = E
		l = j
		n = e
		goto b
	}
	if j == 1145307137 {
		k = E
		l = j
		n = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(E-4)))
	if W == 0 {
		k = W
		l = j
		n = e
		goto b
	}
	F = W
	G = i + 4
	H = e
	goto s
F:
	ax = t
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	V = be & -4
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if ay&2 == 0 {
		ax = V
		goto H
	}
	E = V
	j = ay & 2147418113
	goto G
t:
	X = 1
	v = 0
	m.StepsLeft = b - 1
	bg = Fn11032(m, H, F, X, G, v, v, v, v, v)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == X {
		K = F
		L = G
		N = H
		O = X
		goto c
	}
	az = bg
	goto u
v:
	m.G0 = i + 16
	m.StepsLeft = b
	return Y
w:
	aC = 2
	aD = 0
	bk = m.G1
	if bk == aC {
		goto I
	}
	I = 25235144
	aa = aC
	ab = aD
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ac = aD
L:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(ac == aE) != 0 {
		goto M
	}
	ad = I
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ac == 1) != 0 {
		goto O
	}
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bO = m.G1
	if bO == 1 {
		K = f
		L = g
		N = h
		O = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	I = bp
	aa = bq
	ab = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto R
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ac = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn11132(m, I, aa, ab)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aG = I
		aH = 0
		goto d
	}
	ad = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn5210(m, ad)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bD = m.G1
	if bD == aF {
		aG = ad
		aH = aF
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aI = 2
	aJ = 0
	bR = m.G1
	if bR == aI {
		goto S
	}
	J = 25235144
	ag = aI
	ah = aJ
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ai = aJ
V:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(ai == aK) != 0 {
		goto W
	}
	aj = J
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ai == 1) != 0 {
		goto Y
	}
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if cl == 1 {
		K = k
		L = l
		N = n
		O = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = bW
	ag = bX
	ah = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aN
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto ab
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ai = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn11132(m, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aM = J
		aN = 0
		goto e
	}
	aj = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5210(m, aj)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ca = m.G1
	if ca == aL {
		aM = aj
		aN = aL
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11129(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, af, ag, ah, ai int32
	var aj, a6, a7, a8, a9, ba, bb, bc, s, bd, be, ak, F, al, am, an int32
	var ao, ap, aq, G, ar, as, at, H, au, I, t, c, J, K, L, d int32
	var bf, u, o, av, aw, N, bg, O, bh, ax, P, e, Q, v, p, w int32
	var ay, az, R, S, T, U, bi, aA, aB, k, aC, q, bj, bk, aD, x int32
	var l, bl, aE, aF, bm, bn, y, bo, bp, V, z, aG, aH, aI, aJ, aK int32
	var A, W, B, bq, br, aL, C, D, bs, X, bt, bu, aM, Y, aN, aO int32
	var aP, bv, f, g, h, i, bw, aQ, bx, by, bz, bA, bB, aR, bC, bD int32
	var Z, E, bE, bF, bG, bH, bI, bJ, bK, aS, bL, bM, aT, bN, aU, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, aV, bW, bX, bY, bZ, b0, aa, ab, ac int32
	var ad, ae, b1, b2, b3, b4, b5, b6, r, b7, b8, b9 int32
	j = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	s = j
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	t = af
	c = ag
	J = ah
	K = j
	L = ai
	d = aj
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	T = t
	U = J
l:
	bi = m.G1
	if K != 0 {
		goto m
	}
	aA = 1
n:
	if aA != 0 {
		goto o
	}
	aK = T
	A = c
	W = U
	B = d
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	C = aK
	D = A
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aM = C
t:
	Y = aM
	aN = D
	aO = W
	aP = B
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	f = Y
	g = aN
	h = aO
	i = aP
a:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	af = a1
	ag = a2
	ah = a3
	ai = a5
	aj = a4
	goto f
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ae
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	s = bc
	goto h
i:
	be = m.G0
	ak = 16
	F = be - ak
	m.G0 = F
	al = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+ak)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 0
	aq = base.B2i32(ao&128 == ap)
	if aq == ap {
		goto z
	}
	H = an
	au = aq
	I = ao
A:
	t = H
	c = H
	J = au
	K = I & 2
	L = F
	d = I
	goto j
z:
	G = am + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = as & 128
	if at != 0 {
		G = G + 28
		goto B
	}
	H = ar
	au = at
	I = as
	goto A
k:
	if K == 0 {
		goto C
	}
	ax = t
	P = J
D:
	e = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	if e == 0 {
		f = e
		g = c
		h = P
		i = d
		goto a
	}
	if e&3 != 0 {
		f = e
		g = c
		h = P
		i = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&31 != 26 {
		f = e
		g = c
		h = Q
		i = d
		goto a
	}
	v = int32(uint32(Q)>>12)&31 - 1
	switch v {
	case 0:
		R = e
		S = v
	case 1:
		goto E
	default:
		f = e
		g = c
		h = v
		i = d
		goto a
	}
c:
	T = R
	U = S
	goto l
C:
	u = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if o == 0 {
		N = o
		goto d
	}
	if o&3 != 0 {
		N = o
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = base.B2i32(av&127007 == 4122)
	if av&127007 == 4122 {
		R = u
		S = aw
		goto c
	}
	N = aw
d:
	bg = *(*int32)(unsafe.Add(a, uint32(u-4)))
	O = bg & -4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bh&2 == 0 {
		u = O
		goto F
	}
	ax = O
	P = N
	goto D
E:
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if p == 0 {
		f = p
		g = c
		h = v
		i = d
		goto a
	}
	w = p & 3
	if w != 0 {
		f = p
		g = c
		h = w
		i = d
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = base.B2i32(ay&127007 != 4122)
	if ay&127007 != 4122 {
		f = az
		g = c
		h = w
		i = d
		goto a
	}
	R = az
	S = w
	goto c
m:
	aA = bi
	goto n
o:
	aB = T
	k = c
	aC = U
	q = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto H
	}
	x = aB
	l = aC
I:
	bl = m.G1
	aE = 0
	if base.B2i32(bl == aE)|base.B2i32(s == aE) != 0 {
		goto J
	}
	y = x
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	aH = y
	aI = k
	aJ = q
M:
	aK = aH
	A = aI
	W = l
	B = aJ
	goto p
H:
	if q&4 != 0 {
		goto N
	}
	aD = 0
O:
	x = aD
	l = k - 8
	goto I
N:
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aD = bk
	goto O
J:
	aF = 0
	m.StepsLeft = b - 1
	bm = Fn11130(m, l, aF, x)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aa = x
		ab = k
		ac = l
		ad = q
		ae = aF
		goto b
	}
	y = bm
	goto K
L:
	if y != 0 {
		Y = y
		aN = k
		aO = l
		aP = q
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k-4)))
	V = bp & -4
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = base.B2i32(z&2 == 0)
	if z&2 == 0 {
		aB = aG
		k = V
		aC = l
		q = z
		goto G
	}
	aH = aG
	aI = V
	aJ = z
	goto M
q:
	if B&4 != 0 {
		goto P
	}
	aL = 0
Q:
	C = aL
	D = A - 8
	goto r
P:
	br = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aL = br
	goto Q
s:
	X = 1
	m.StepsLeft = b - 1
	bt = Fn11130(m, D, X, C)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == X {
		aa = C
		ab = D
		ac = W
		ad = B
		ae = X
		goto b
	}
	aM = bt
	goto t
v:
	m.G0 = L + 16
	m.StepsLeft = b
	return Y
w:
	aQ = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	Z = 25272247
	E = aQ
S:
	bE = m.G1
	if bE == 2 {
		goto T
	}
	aS = aQ
U:
	bL = m.G1
	if bL == 0 {
		goto V
	}
W:
	bN = m.G1
	aU = 0
	if base.B2i32(bN == aU)|base.B2i32(aS == aU) != 0 {
		goto X
	}
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 1 {
		aa = f
		ab = g
		ac = h
		ad = i
		ae = 2
		goto b
	}
	goto x
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aR)))
	bD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Z = bC
	E = bD
	goto S
ab:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = E
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto aa
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aS = bK
	goto U
V:
	bM = m.G0
	aT = bM - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = E
	goto W
X:
	m.StepsLeft = b - 1
	Fn5064(m, Z, E)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, au, av, aw, ax, ay, j, az, aA, aB, aC, aD, aE, c, k, l int32
	var V, r, s, aF, aG, aH, aI, aJ, aK, aL, t, aM, u, aN, W, X int32
	var Y, Z, aa, ab, ac, C, D, ad, d, e, v, f, aO, aP, E, ae int32
	var af, g, F, G, aQ, ag, aR, aS, ah, H, p, aT, I, ai, h, w int32
	var n, aU, aV, J, aj, ak, i, K, L, aW, aX, al, aY, am, an, N int32
	var aZ, x, y, z, A, B, a0, ao, a1, a2, a3, a4, a5, a6, a7, ap int32
	var a8, a9, ba, bb, bc, bd, be, aq, bf, bg, O, bh, ar, as, bi, bj int32
	var bk, bl, bm, bn, bo, bp, at, bq, br, bs, bt, bu, bv, bw, P, Q int32
	var R, S, T, U, bx, by, bz, bA, bB, bC, o, bD, bE, bF int32
	_ = bi
	q = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	V = q
	r = q
	s = q
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	t = q
h:
	aM = m.G1
	if aM != 0 {
		goto i
	}
	u = base.B2i32(1073741825 <= uint32(l))
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	d = l
	e = u
	v = r
	f = s
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	G = v
n:
	aQ = m.G1
	ag = 0
	if base.B2i32(aQ == ag)|base.B2i32(t == ag) != 0 {
		goto o
	}
	ah = f
p:
	H = G
	p = ah
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	h = e
	w = H
	n = p
s:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	L = w
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	am = c
w:
	an = L
	N = am
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	x = N
	y = d
	z = h
	A = an
	B = n
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = az
	k = aE
	l = aA
	V = aB
	r = aC
	s = aD
	goto f
b:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = U
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = T
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto h
i:
	u = V
	goto j
k:
	if u != 0 {
		x = c
		y = l
		z = u
		A = r
		B = s
		goto a
	}
	if l != 0 {
		goto C
	}
	D = 1
D:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	d = D
	e = D << 3
	v = base.B2i32(ad == 0)
	f = ad
	goto l
C:
	W = 1
	X = l - W
	Y = X | int32(uint32(X)>>(uint(W)%32))
	Z = Y | int32(uint32(Y)>>2)
	aa = Z | int32(uint32(Z)>>4)
	ab = aa | int32(uint32(aa)>>8)
	ac = int32(uint32(ab) >> 16)
	C = ab | ac
	if 536870911 <= uint32(C) {
		x = c
		y = C
		z = ac
		A = r
		B = s
		goto a
	}
	D = C + 1
	goto D
m:
	if v != 0 {
		F = v
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ae = aP - E
	af = E + f
	g = (-12 - af) & 3
	if uint32(ae) < uint32(g) {
		F = g
		goto c
	}
	if uint32(ae-g) < uint32(e) {
		F = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e + E + g
	H = g
	p = af + 12 + g
	goto q
c:
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	aR = Fn11565(m, c, e, 4)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		P = c
		Q = d
		R = e
		S = G
		T = f
		U = 0
		goto b
	}
	ah = aR
	goto p
r:
	if e != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	I = d - int32(uint32(d)>>2)
	if 536870912 <= uint32(I) {
		x = c
		y = d
		z = I
		A = H
		B = p
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	h = ai
	w = base.B2i32(ai == 0)
	n = I << 3
	goto s
E:
	base.MemoryFill(m, p, int32(0), e)
	goto F
t:
	if w != 0 {
		K = w
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aj = aV - J
	ak = h + J
	i = (-12 - ak) & 3
	if uint32(aj) < uint32(i) {
		K = i
		goto d
	}
	if uint32(aj-i) < uint32(n) {
		K = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = i + (J + n)
	an = i
	N = i + (ak + 12)
	goto x
d:
	L = K
	goto u
v:
	m.StepsLeft = b - 1
	aX = Fn11565(m, c, n, 4)
	a = m.M
	b = m.StepsLeft
	al = 1
	aY = m.G1
	if aY == al {
		P = c
		Q = d
		R = h
		S = L
		T = n
		U = al
		goto b
	}
	am = aX
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = d
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+4))) = N
	m.StepsLeft = b
	return
z:
	ao = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	ap = ao
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	aq = ao
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	O = ap
L:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(aq == ar) != 0 {
		goto M
	}
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
P:
	bv = m.G1
	if bv == 1 {
		P = x
		Q = y
		R = z
		S = A
		T = B
		U = 2
		goto b
	}
	goto A
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ap = a7
	goto H
Q:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + at
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = O
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + at
	goto P
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	aq = be
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, _consts[96]))
	O = bg
	goto L
M:
	as = 1
	m.StepsLeft = b - 1
	bi = Fn12637(m, 25393209, 33, as, O)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == as {
		goto Q
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, e, i int32
	var G, H, k, j, W, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1, X int32
	var c, Y, a2, Z, aa, x, y, I, ab, a3, J, a4, ac, ad, ae, af int32
	var z, A, K, ag, a5, L, a6, ah, ai, B, C, a7, aj, a8, a9, ak int32
	var g, D, ba, bb, n, al, am, E, N, O, bc, bd, an, be, ao, P int32
	var d, bf, bg, bh, bi, bj, bk, bl, bm, bn, ap, bo, aq, ar, bp, bq int32
	var br, as, bs, bt, bu, bv, bw, bx, by, bz, bA, Q, R, S, bB, at int32
	var bC, bD, bE, bF, bG, bH, bI, au, bJ, bK, bL, bM, bN, bO, bP, av int32
	var bQ, bR, o, T, bS, aw, bT, bU, bV, bW, bX, bY, bZ, b0, ax, b1 int32
	var b2, b3, b4, b5, b6, b7, ay, az, aA, b8, aB, b9, ca, cb, cc, cd int32
	var ce, cf, aC, cg, ch, ci, cj, ck, cl, cm, aD, cn, co, p, U, cp int32
	var aE, cq, cr, cs, ct, cu, cv, cw, cx, aF, cy, cz, cA, cB, cC, cD int32
	var cE, q, r, s, t, cF, cG, cH, cI, cJ, cK, h, cL, cM, cN int32
	var cO, u, cP, v, V, aG, w int64
	_, _ = bT, cq
	F = 0
	aH = m.G1
	if aH == 2 {
		goto d
	}
	e = l0
	i = l1
	G = l2
	H = l3
	k = l4
	j = l5
	W = F
	u = 0
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	l = F
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	c = W
	Y = F
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	B = k
	C = j
k:
	a7 = m.G1
	aj = 0
	if base.B2i32(a7 == aj)|base.B2i32(l == aj) != 0 {
		goto l
	}
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	g = B
	D = C
	v = u
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	O = D
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ao = e
s:
	P = O
	d = ao
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	Q = d
	R = g
	S = P
	V = v
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	ay = Q
	az = R
	aA = S
	aG = V
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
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
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cO = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aM
	i = aS
	G = aN
	H = aO
	k = aP
	j = aQ
	W = aR
	u = cO
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = t
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 36
	m.StepsLeft = b
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	l = aZ
	goto g
h:
	a1 = m.G0
	X = a1 + -64
	m.G0 = X
	c = X
	Y = base.B2i32(331 <= uint32(k))
	goto i
j:
	if Y != 0 {
		Q = e
		R = k
		S = j
		V = u
		goto z
	}
	if k != 314 {
		ay = e
		az = k
		aA = j
		aG = u
		goto D
	}
	Z = c + 53
	aa = j >> 31
	x = j ^ aa - aa
	y = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 10
	ab = base.I32_div_u_s(x, I)
	a3 = x - ab*I | 48
	*(*uint8)(unsafe.Add(a, uint32(Z-y&255+I))) = uint8(a3)
	J = y + 1
	if 9 < uint32(x) {
		x = ab
		y = J
		goto H
	}
	if j < 0 {
		goto I
	}
	ac = J
J:
	ad = ac & 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - ad - -64
	ae = c + 42
	af = l6 >> 31
	z = l6 ^ af - af
	A = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 10
	ag = base.I32_div_u_s(z, K)
	a5 = z - ag*K | 48
	*(*uint8)(unsafe.Add(a, uint32(ae-A&255+K))) = uint8(a5)
	L = A + 1
	if 9 < uint32(z) {
		z = ag
		A = L
		goto K
	}
	if l6 < 0 {
		goto L
	}
	ah = L
M:
	ai = ah & 255
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c - ai + 53
	B = c + 8
	C = c + 16
	goto k
I:
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(Z-J&255+10))) = uint8(a4)
	ac = y + 2
	goto J
L:
	a6 = 45
	*(*uint8)(unsafe.Add(a, uint32(ae-L&255+10))) = uint8(a6)
	ah = A + 2
	goto M
l:
	m.StepsLeft = b - 1
	Fn11633(m, B, e, 27877112, C, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		q = e
		r = B
		s = C
		w = u
		t = 0
		goto a
	}
	goto m
n:
	cP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ak
	D = base.B2i32(ak == 0)
	v = cP
	goto o
p:
	if D != 0 {
		N = D
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	n = *(*int32)(unsafe.Add(a, uint32(g+8)))
	al = bb - n
	am = g + n
	E = (-12 - am) & 3
	if uint32(al) < uint32(E) {
		N = n
		goto b
	}
	if uint32(al-E) < 24 {
		N = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = n + E + 24
	P = n
	d = E + (am + 12)
	goto t
b:
	O = N
	goto q
r:
	m.StepsLeft = b - 1
	bd = Fn11565(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	an = 1
	be = m.G1
	if be == an {
		q = e
		r = g
		s = O
		w = v
		t = an
		goto a
	}
	ao = bd
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 314
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto v
w:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	ap = 0
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
Q:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(ap == as) != 0 {
		goto R
	}
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
c:
	bz = m.G1
	if bz == 1 {
		q = d
		r = g
		s = P
		w = v
		t = 2
		goto a
	}
	goto x
U:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	goto c
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ap = bn
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq == -1 {
		goto Q
	}
	ar = i + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bp == 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	goto W
R:
	m.StepsLeft = b - 1
	Fn11665(m)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto U
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c - -64
	m.StepsLeft = b
	return
A:
	at = 0
	bC = m.G1
	if bC == 2 {
		goto X
	}
	au = at
Y:
	bJ = m.G1
	if bJ == 2 {
		goto Z
	}
	av = at
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	T = au
ac:
	bS = m.G1
	aw = 0
	if base.B2i32(bS == aw)|base.B2i32(av == aw) != 0 {
		goto ad
	}
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
ag:
	b6 = m.G1
	if b6 == 1 {
		q = Q
		r = R
		s = S
		w = V
		t = 3
		goto a
	}
	goto B
X:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto Y
ah:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ax
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = T
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + ax
	goto ag
Z:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = bP
	goto aa
ab:
	bR = m.G0
	o = bR - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(o))) = 25339891
	T = o
	goto ac
ad:
	m.StepsLeft = b - 1
	bT = Fn12631(m, 28475104, 25402088, T)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aB = 0
	b9 = m.G1
	if b9 == 2 {
		goto ai
	}
	aC = aB
aj:
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	aD = aB
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
	U = aC
an:
	cp = m.G1
	aE = 0
	if base.B2i32(cp == aE)|base.B2i32(aD == aE) != 0 {
		goto ao
	}
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
ar:
	cD = m.G1
	if cD == 1 {
		q = ay
		r = az
		s = aA
		w = aG
		t = 4
		goto a
	}
	goto F
ai:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aC = cf
	goto aj
as:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aF
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aF
	goto ar
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto al
am:
	co = m.G0
	p = co - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(p))) = 25263776
	U = p
	goto an
ao:
	m.StepsLeft = b - 1
	cq = Fn12631(m, 28475104, 25402088, U)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var f, i, G, H, p, q, r, Y, Z, aP, aQ, aR, aS, aT, aU, aV int32
	var k, aW, aX, aa, A, g, aY, I, aZ, B, C, s, a0, ab, a1, a2 int32
	var ac, D, h, a3, a4, l, ad, ae, j, J, K, L, N, a5, a6, af int32
	var a7, ag, O, P, c, a8, a9, ba, bb, bc, bd, be, bf, bg, ah, bh int32
	var ai, aj, bi, bj, bk, ak, bl, bm, bn, bo, bp, bq, br, bs, bt, Q int32
	var R, S, T, bu, al, bv, bw, bx, by, bz, bA, bB, am, bC, bD, bE int32
	var bF, bG, bH, bI, an, bJ, bK, n, U, bL, ao, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, ap, bU, bV, bW, bX, bY, bZ, b0, aq, ar, as, at, b1 int32
	var au, b2, b3, b4, b5, b6, b7, b8, av, b9, ca, cb, cc, cd, ce, cf int32
	var aw, cg, ch, o, V, ci, ax, cj, ck, cl, cm, cn, co, cp, cq, ay int32
	var cr, cs, ct, cu, cv, cw, cx, t, u, v, w, x, cy, cz, cA, cB int32
	var cC, cD, e, cE, cF, cG int32
	var cH, E, cI, az, W, cJ, y, X, aA, z int64
	_, _ = bM, cj
	F = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	f = l0
	i = l1
	G = l2
	H = l3
	p = l4
	q = l5
	r = l6
	Y = F
	Z = F
	E = 0
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	k = F
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	A = Y
	g = Z
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	B = q
	C = r
	s = A
	W = E
k:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(k == ab) != 0 {
		goto l
	}
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	D = B
	h = C
	y = W
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	L = D
	N = s
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ag = f
s:
	O = L
	P = N
	c = ag
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	Q = c
	R = O
	S = h
	T = P
	X = y
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	aq = Q
	ar = R
	as = S
	at = T
	aA = X
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cx = m.G1
	if cx == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 44
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aG
	i = aO
	G = aH
	H = aI
	p = aJ
	q = aK
	r = aL
	Y = aM
	Z = aN
	E = cH
	goto e
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = x
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 44
	m.StepsLeft = b
	return
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	k = aV
	goto g
h:
	aX = m.G0
	aa = aX - 32
	m.G0 = aa
	A = base.B2i32(331 <= uint32(p))
	g = aa
	goto i
j:
	if A != 0 {
		Q = f
		R = q
		S = r
		T = A
		X = E
		goto z
	}
	I = p * 12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[97]))))
	if aZ != 7 {
		aq = f
		ar = q
		as = r
		at = I
		aA = E
		goto D
	}
	cI = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cI
	az = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = az
	B = g + 8
	C = I + 27873344
	s = g + 16
	W = az
	goto k
l:
	m.StepsLeft = b - 1
	Fn11633(m, B, f, C, s, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = f
		u = B
		v = C
		w = s
		z = W
		x = 0
		goto a
	}
	goto m
n:
	cJ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	D = base.B2i32(ac == 0)
	h = ac
	y = cJ
	goto o
p:
	if D != 0 {
		J = D
		K = s
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	l = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ad = a4 - l
	ae = h + l
	j = (-12 - ae) & 3
	if uint32(ad) < uint32(j) {
		J = j
		K = l
		goto b
	}
	if uint32(ad-j) < 24 {
		J = j
		K = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j + l + 24
	O = j
	P = l
	c = j + (ae + 12)
	goto t
b:
	L = J
	N = K
	goto q
r:
	m.StepsLeft = b - 1
	a6 = Fn11565(m, f, 24, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		t = f
		u = L
		v = h
		w = N
		z = y
		x = af
		goto a
	}
	ag = a6
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	ba = m.G1
	if ba == 2 {
		goto H
	}
	ah = 0
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
K:
	bk = m.G1
	ak = 0
	if base.B2i32(bk == ak)|base.B2i32(ah == ak) != 0 {
		goto L
	}
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
c:
	bs = m.G1
	if bs == 1 {
		t = c
		u = O
		v = h
		w = P
		z = y
		x = 2
		goto a
	}
	goto x
O:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	goto c
H:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto I
J:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == -1 {
		goto K
	}
	aj = i + 4
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bi == 0 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn11665(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = g + 32
	m.StepsLeft = b
	return
A:
	al = 0
	bv = m.G1
	if bv == 2 {
		goto R
	}
	am = al
S:
	bC = m.G1
	if bC == 2 {
		goto T
	}
	an = al
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	U = am
W:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 1 {
		t = Q
		u = R
		v = S
		w = T
		z = X
		x = 3
		goto a
	}
	goto B
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = bB
	goto S
ab:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ap
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = U
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ap
	goto aa
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto U
V:
	bK = m.G0
	n = bK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(n))) = 25339891
	U = n
	goto W
X:
	m.StepsLeft = b - 1
	bM = Fn12631(m, 28475104, 25402088, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	au = 0
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	av = au
ad:
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	aw = au
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	V = av
ah:
	ci = m.G1
	ax = 0
	if base.B2i32(ci == ax)|base.B2i32(aw == ax) != 0 {
		goto ai
	}
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
al:
	cw = m.G1
	if cw == 1 {
		t = aq
		u = ar
		v = as
		w = at
		z = aA
		x = 4
		goto a
	}
	goto F
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	av = b8
	goto ad
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ay
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = V
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + ay
	goto al
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aw = cf
	goto af
ag:
	ch = m.G0
	o = ch - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(o))) = 25263776
	V = o
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn12631(m, 28475104, 25402088, V)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11952(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aR, aS, aT, aU, aV, h, aW, aX, aY, aZ, a0, a1, a2, b, ad int32
	var K, ae, af, ag, l, a3, a4, a5, a6, a7, a8, a9, A, ba, ah, ai int32
	var aj, n, d, B, e, bb, ak, al, bc, C, D, bd, am, an, ao, o int32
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
	d = ae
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
	at = d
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
	A = a9
	goto g
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b+176)))
	ai = b + 204
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = ai
	d = aj
	B = base.B2i32(uint32(ah) <= uint32(aj))
	e = ah
	goto i
j:
	if B != 0 {
		r = n
		w = K
		j = d
		x = B
		y = e
		z = l
		goto a
	}
	ak = 1
	al = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch bc - 10 {
	case 0:
		am = al
		an = ak
	default:
		r = n
		w = al
		j = d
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
	D = d + C
	if uint32(e) <= uint32(D) {
		r = n
		w = C
		j = d
		x = D
		y = e
		z = l
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bd != 10 {
		r = n
		w = C
		j = d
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
	v = f + (d - bf)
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
		Q = d
		R = f
		S = e
		T = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+208))) = o
	L = o
	q = d
	I = e
	J = u
	goto c
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b+388)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+p<<2-4)))
	if uint32(v) <= uint32(bh) {
		aG = p
		aH = i
		aI = d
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
	q = d
	I = v
	J = E
	goto c
n:
	m.StepsLeft = c - 1
	Fn11660(m, F, H, G)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		W = F
		X = i
		Y = d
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
	m.StepsLeft = c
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
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25282943
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(s))) = 25282982
	U = s
	goto P
Q:
	m.StepsLeft = c - 1
	bL = Fn12631(m, 28475104, 25402088, U)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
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
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25282647
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25247901
	*(*int32)(unsafe.Add(a, uint32(t))) = 25303198
	V = t
	goto aa
ab:
	m.StepsLeft = c - 1
	ci = Fn12631(m, 28475104, 25402088, V)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var s, L, N, O, P, Q, k, R, S, T, U, i, l, b, x, V int32
	var W, X, Y, Z, aa, ab, y, ac, ad, c, f, d, ae, af, ag, n int32
	var z, ah, A, B, C, D, t, o, g, E, ai, aj, F, j, ak, u int32
	var G, H, p, v, w, al, I, am, an, J, e, ao, K, ap, aq, ar int32
	var as, at, au, av, q, aw, ax, ay int32
	var r, az, aA, aB, aC int64
	s = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	i = l0
	l = l1
	b = l2
	x = s
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	y = s
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	t = l
	o = b
	g = x
	E = s
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	v = t
	w = o
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(y == I) != 0 {
		goto m
	}
	J = w
n:
	e = J
d:
	ao = m.G1
	if ao == 0 {
		goto o
	}
p:
	m.StepsLeft = h
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i = R
	l = S
	b = T
	x = U
	goto f
q:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = h
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto h
i:
	ad = m.G0
	c = ad - 48
	m.G0 = c
	if b <= 90 {
		goto r
	}
	if b == 91 {
		f = b
		goto b
	}
	if b == 123 {
		f = b
		goto b
	}
s:
	f = 0
b:
	if b <= 90 {
		goto t
	}
	if b != 123 {
		goto u
	}
	d = 125
a:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+25)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	if d != 0 {
		goto v
	}
	n = 7
w:
	z = c + 25
	if l != 0 {
		goto x
	}
	A = n
y:
	if f != 0 {
		goto z
	}
A:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i+456))) = B
	C = i + 152
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	t = base.B2i32(D == B)
	o = D
	g = c
	E = C
	goto j
r:
	if b == 40 {
		f = b
		goto b
	}
	if b != 60 {
		goto s
	}
	f = b
	goto b
B:
	if b != 60 {
		d = b
		goto a
	}
	d = 62
	goto a
t:
	if b != 40 {
		goto B
	}
	d = 41
	goto a
u:
	if b != 91 {
		d = b
		goto a
	}
	d = 93
	goto a
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(d)
	n = 8
	goto w
x:
	ah = 35
	*(*uint8)(unsafe.Add(a, uint32(n+z))) = uint8(ah)
	A = n + 1
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(f)
	goto A
k:
	if t == 0 {
		goto C
	}
	F = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if j == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	u = *(*int32)(unsafe.Add(a, uint32(j+8)))
	G = ak - u
	H = j + u
	p = (-12 - H) & 3
	if uint32(G) < uint32(p) {
		goto c
	}
	if uint32(G-p) < 36 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+8))) = p + u + 36
	e = p + (H + 12)
	goto d
C:
	aj = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	e = o
	goto d
c:
	v = F
	w = j
	goto l
m:
	m.StepsLeft = h - 1
	am = Fn11565(m, v, 36, 4)
	a = m.M
	h = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto q
	}
	J = am
	goto n
o:
	K = i + 112
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	m.G0 = g + 48
	goto p
}
func Fn12004(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, a5, a6, a7, a8, a9, d, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, h, p, at, au, aa, ab, ac, ad, ae, af, bk, bl, bm, bn, bo int32
	var bp, bq, v, br, bs, av, bt, b, z, bu, aw, bv, ax, ay, bw, bx int32
	var by, bz, bA, bB, bC, az, bD, bE, bF, bG, bH, bI, bJ, aA, bK, bL int32
	var q, ag, bM, aB, bN, bO, bP, bQ, bR, bS, bT, bU, aC, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, ah, b3, aD, aE, aF, aG, b4, aH, aI, aJ, A int32
	var w, B, C, D, x, r, y, b5, ai, b6, b7, b8, b9, ca, j, cb int32
	var cc, cd, ce, cf, cg, ch, E, aj, ak, al, F, G, aK, ci, cj, ck int32
	var cl, cm, cn, co, aL, cp, aM, k, aN, cq, cr, am, aO, aP, H, cs int32
	var aQ, ct, cu, aR, e, cv, cw, cx, cy, cz, cA, cB, cC, l, cD, cE int32
	var cF, aS, aT, cG, s, cH, cI, I, J, K, L, cJ, cK, cL, N, cM int32
	var aU, an, cN, cO, cP, cQ, cR, t, cS, cT, cU, cV, cW, cX, O, ao int32
	var ap, aq, ar, aV, cY, cZ, c0, c1, c2, c3, c4, aW, c5, aX, n, aY int32
	var c6, c7, as, aZ, a0, P, c8, a1, c9, da, a2, o, db, dc, dd, de int32
	var df, dg, dh, di, u, dj, dk, dl, a3, dm, a4, dn, Q, R, S, T int32
	var U, V, W, X, Y, Z, do, dp, dq, dr, ds, dt, f, du, dv, dw int32
	var i, dx, dy, dz, dA, dB, dC, dD, dE int64
	_ = bN
	g = 0
	a5 = m.G1
	if a5 == 2 {
		goto f
	}
	h = l0
	p = l1
	at = g
	au = g
	aa = g
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
g:
	bk = m.G1
	if bk == 2 {
		goto h
	}
	v = g
i:
	br = m.G1
	if br == 0 {
		goto j
	}
	b = at
	z = au
k:
	bu = m.G1
	if z != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	A = p
	w = z
	B = aa
	C = ab
	D = ac
	x = ad
	r = ae
	y = af
q:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	s = A
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	I = h
	J = B
	K = C
	L = D
u:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(v == 2) != 0 {
		goto v
	}
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	N = I
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(v == 3) != 0 {
		goto z
	}
	a4 = N
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 40
	a9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ba
	p = bj
	at = bb
	au = bc
	aa = bd
	ab = be
	ac = bf
	ad = bg
	ae = bh
	af = bi
	goto g
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = Z
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 40
	m.StepsLeft = c
	return 0
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto i
j:
	bs = m.G0
	av = bs - 96
	m.G0 = av
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	b = av
	z = base.B2i32(bt == 62)
	goto k
l:
	aw = bu
	goto m
n:
	bv = m.G1
	ax = 0
	if base.B2i32(bv == ax)|base.B2i32(v == ax) != 0 {
		goto C
	}
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	goto o
C:
	ay = 0
	bw = m.G1
	if bw == 2 {
		goto F
	}
	az = ay
G:
	bD = m.G1
	if bD == 2 {
		goto H
	}
	aA = ay
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	ag = az
K:
	bM = m.G1
	aB = 0
	if base.B2i32(bM == aB)|base.B2i32(aA == aB) != 0 {
		goto L
	}
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
O:
	b0 = m.G1
	if b0 == 1 {
		Q = h
		R = p
		S = z
		T = aa
		U = ab
		V = ac
		W = ad
		X = ae
		Y = af
		Z = 0
		goto a
	}
	goto D
F:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	az = bC
	goto G
P:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + aC
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aC
	goto O
H:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aA = bJ
	goto I
J:
	bL = m.G0
	q = bL - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4270
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25258708
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(q))) = 25303626
	ag = q
	goto K
L:
	m.StepsLeft = c - 1
	bN = Fn12631(m, 28475104, 25402088, ag)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto P
	}
	goto M
N:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	aD = ah - b3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = 8
	aF = *(*int32)(unsafe.Add(a, uint32(p+aE)))
	aG = aF - ah
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = h + 28
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = aI + 2
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG - 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	dx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	A = b + 40
	w = aI
	B = b + aE
	C = aF
	D = b + 24
	x = ah
	r = b4
	y = aJ
	goto q
r:
	ai = 0
	b6 = m.G1
	if b6 == 2 {
		goto Q
	}
	E = r
	aj = y
	ak = 10
	al = A
	F = D
	G = B
	aK = ai
R:
	ci = m.G1
	if ci == 2 {
		goto S
	}
	aL = ai
T:
	cp = m.G1
	if cp == 0 {
		goto U
	}
	k = aK
	aN = ai
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
X:
	cs = m.G1
	aQ = 0
	if base.B2i32(cs == aQ)|base.B2i32(aL == aQ) != 0 {
		goto Y
	}
	aR = k
Z:
	e = aR
aa:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = 1
	cG = m.G1
	if cG == aT {
		Q = h
		R = A
		S = w
		T = B
		U = C
		V = D
		W = x
		X = r
		Y = y
		Z = aT
		goto a
	}
	s = aS
	goto s
Q:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 28
	ca = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = cb
	aj = ch
	ak = cc
	al = cd
	F = ce
	G = cf
	aK = cg
	goto R
ac:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = k
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 28
	aS = 0
	goto b
S:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aL = co
	goto T
U:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	k = aM
	aN = base.B2i32(aM == 0)
	goto V
W:
	if aN != 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	am = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aO = cr - am
	aP = k + am
	H = (-12 - aP) & 3
	if uint32(aO) < uint32(H) {
		goto c
	}
	if !(uint32(aO-H) < 48) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = H + am + 48
		e = H + (aP + 12)
		goto aa
	}
c:
	goto X
Y:
	m.StepsLeft = c - 1
	ct = Fn11565(m, E, 48, 4)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ac
	}
	aR = ct
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ak)
	cw = 124
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cw)
	dy = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dC
	aS = e
	goto b
t:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	I = cI
	J = s + 32
	K = C - 2
	L = s + 16
	goto u
v:
	m.StepsLeft = c - 1
	Fn11910(m, I, L, J, x, K)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		Q = I
		R = s
		S = w
		T = J
		U = K
		V = L
		W = x
		X = r
		Y = y
		Z = 2
		goto a
	}
	goto w
x:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = dD
	N = w + 1
	goto y
z:
	aU = 2
	an = 0
	cN = m.G1
	if cN == aU {
		goto ad
	}
	O = r
	ao = N
	ap = aU
	aq = b
	ar = s
	aV = an
ae:
	cY = m.G1
	if cY == 2 {
		goto af
	}
	aW = an
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	n = aV
	aY = an
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
ak:
	c8 = m.G1
	a1 = 0
	if base.B2i32(c8 == a1)|base.B2i32(aW == a1) != 0 {
		goto al
	}
	a2 = n
am:
	o = a2
an:
	db = m.G1
	if db == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dm = m.G1
	if dm == 1 {
		Q = N
		R = s
		S = w
		T = J
		U = K
		V = L
		W = x
		X = r
		Y = y
		Z = 3
		goto a
	}
	a4 = a3
	goto A
ad:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = cS
	ao = cX
	ap = cT
	aq = cU
	ar = cV
	aV = cW
	goto ae
ap:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	a3 = 0
	goto d
af:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aW = c4
	goto ag
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	n = aX
	aY = base.B2i32(aX == 0)
	goto ai
aj:
	if aY != 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	as = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aZ = c7 - as
	a0 = n + as
	P = (-12 - a0) & 3
	if uint32(aZ) < uint32(P) {
		goto e
	}
	if !(uint32(aZ-P) < 20) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = P + as + 20
		o = P + (a0 + 12)
		goto an
	}
e:
	goto ak
al:
	m.StepsLeft = c - 1
	c9 = Fn11565(m, O, 20, 4)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ap
	}
	a2 = c9
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ap)
	dc = 69
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dc)
	dE = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dE
	a3 = o
	goto d
B:
	m.G0 = b + 96
	m.StepsLeft = c
	return a4
}
func Fn12178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bD, bE, bF, bG, bH, e, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var c, g, k, h, a2, a3, w, a4, a5, bR, bS, bT, bU, bV, bW, bX int32
	var s, bY, bZ, x, b0, a6, b1, d, O, P, t, b2, a7, b3, b4, Q int32
	var R, b5, a8, b6, b7, b8, b9, S, T, U, ca, cb, cc, am, an, a9 int32
	var V, y, ba, ao, bb, cd, bc, bd, ce, ap, be, bf, aq, cf, cg, l int32
	var ar, as, at, au, W, av, bg, aw, ax, ch, u, ay, bh, ci, cj, X int32
	var z, bi, bj, i, ck, A, az, Y, aA, bk, aB, aC, cl, j, aD, bl int32
	var Z, cm, aE, bm, cn, aF, aa, bn, bo, aG, aH, co, cp, cq, n, aI int32
	var aJ, aK, aL, ab, aM, bp, aN, aO, cr, v, aP, bq, cs, ct, ac, B int32
	var br, bs, o, cu, ad, aQ, ae, aR, bt, aS, aT, cv, p, aU, cw, cx int32
	var aV, af, bu, bv, bw, bx, by, bz, ag, aW, q, C, ah, D, ai, cy int32
	var bA, aj, ak, al, cz, cA, cB, aX, aY, aZ, cC, cD, cE, a0, a1, cF int32
	var cG, cH, cI, cJ, E, F, G, H, I, J, K, L, N, cK, cL, cM int32
	var cN, cO, cP, f, cQ, cR, cS int32
	var cT, bB, bC, cU int64
	_, _, _, _ = ch, cl, cr, cv
	r = 0
	bD = m.G1
	if bD == 2 {
		goto j
	}
	c = l0
	g = l1
	k = l2
	h = l3
	a2 = r
	a3 = r
	w = r
	a4 = r
	a5 = r
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	s = r
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	d = a2
	O = a3
	P = a4
	t = a5
o:
	b2 = m.G1
	a7 = 0
	if base.B2i32(b2 == a7)|base.B2i32(s == a7) != 0 {
		goto p
	}
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	Q = O
	R = P
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	S = h
	T = Q
	U = R
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	ag = g
	aW = k
	q = S
	C = T
	ah = w
	D = U
	ai = t
A:
	cy = m.G1
	if cy == 0 {
		goto B
	}
	aj = c
	ak = ag
	al = aW
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(s == 3) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		goto b
	}
	aX = aj
	aY = ak
	aZ = al
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	a0 = aX
	a1 = aY
H:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(s == 4) != 0 {
		goto I
	}
b:
	cH = m.G1
	if cH == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 36
	bH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = bI
	g = bJ
	k = bK
	h = bL
	a2 = bM
	a3 = bN
	w = bQ
	a4 = bO
	a5 = bP
	goto k
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = N
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	m.StepsLeft = b
	return
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	s = bX
	goto m
n:
	bZ = m.G0
	x = bZ - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = 8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+a6))))
	d = x
	O = x + a6
	P = b0
	t = b1
	goto o
p:
	m.StepsLeft = b - 1
	Fn11577(m, O, P, t)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		E = c
		F = g
		G = k
		H = h
		I = O
		J = w
		K = P
		L = t
		N = 0
		goto a
	}
	goto q
r:
	Q = d + 8
	R = k - g
	goto s
t:
	m.StepsLeft = b - 1
	Fn11584(m, Q, g, R)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	b6 = m.G1
	if b6 == a8 {
		E = c
		F = g
		G = k
		H = h
		I = Q
		J = w
		K = R
		L = t
		N = a8
		goto a
	}
	goto u
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	S = b9
	T = d + 8
	U = b8
	goto w
x:
	m.StepsLeft = b - 1
	Fn11577(m, T, U, S)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		E = c
		F = g
		G = k
		H = S
		I = T
		J = w
		K = U
		L = t
		N = 2
		goto a
	}
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto L
	}
	ap = 0
	be = am
M:
	if ap != 0 {
		goto N
	}
	bf = an
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aq == 0 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = g - cg
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ar == 0 {
		i = l
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if au == at {
		X = at
		z = l
		goto d
	}
	W = at
	av = au
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	aw = int32(uint32(av-W)>>(uint(bg)%32)) + W
	ax = *(*int32)(unsafe.Add(a, uint32(as+aw<<3)))
	ch = base.B2i32(uint32(l) < uint32(ax))
	if uint32(l) < uint32(ax) {
		goto R
	}
	u = aw + bg
S:
	if uint32(l) < uint32(ax) {
		goto T
	}
	ay = av
U:
	if uint32(u) < uint32(ay) {
		W = u
		av = ay
		goto Q
	}
	if u == 0 {
		goto V
	}
	bh = as + u<<3
	ci = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	cj = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	X = u
	z = l - ci + cj
d:
	if uint32(au) <= uint32(X) {
		i = z
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as+X<<3+4)))
	if uint32(z) < uint32(bi) {
		goto W
	}
	bj = bi
X:
	i = bj
c:
	ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
	A = *(*int32)(unsafe.Add(a, uint32(aq)))
	az = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if az == 0 {
		goto e
	}
	Y = 0
	aA = az
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	aB = int32(uint32(aA-Y)>>(uint(bk)%32)) + Y
	aC = *(*int32)(unsafe.Add(a, uint32(A+aB<<3)))
	cl = base.B2i32(uint32(i) < uint32(aC))
	if uint32(i) < uint32(aC) {
		goto Z
	}
	j = aB + bk
aa:
	if uint32(i) < uint32(aC) {
		goto ab
	}
	aD = aA
ac:
	if uint32(j) < uint32(aD) {
		Y = j
		aA = aD
		goto Y
	}
	if j == 0 {
		Z = j
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A+j<<3-8)))
	if bl != i {
		aE = j
		bm = bl
		goto ae
	}
	Z = j - 1
ad:
	if Z == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A+Z<<3-8)))
	aE = Z
	bm = cm
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(A+aE<<3-4)))
	aF = aE
	aa = cn + (i - bm)
af:
	if uint32(az) <= uint32(aF) {
		aG = aa
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A+aF<<3+4)))
	if uint32(aa) < uint32(bn) {
		goto ag
	}
	bo = bn
ah:
	aG = bo
f:
	aH = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aH == 0 {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = k - cq
	aI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aI == 0 {
		o = n
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if aL == aK {
		ac = aK
		B = n
		goto h
	}
	ab = aK
	aM = aL
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	aN = int32(uint32(aM-ab)>>(uint(bp)%32)) + ab
	aO = *(*int32)(unsafe.Add(a, uint32(aJ+aN<<3)))
	cr = base.B2i32(uint32(n) < uint32(aO))
	if uint32(n) < uint32(aO) {
		goto ak
	}
	v = aN + bp
al:
	if uint32(n) < uint32(aO) {
		goto am
	}
	aP = aM
an:
	if uint32(v) < uint32(aP) {
		ab = v
		aM = aP
		goto aj
	}
	if v == 0 {
		goto ao
	}
	bq = aJ + v<<3
	cs = *(*int32)(unsafe.Add(a, uint32(bq-8)))
	ct = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	ac = v
	B = n - cs + ct
h:
	if uint32(aL) <= uint32(ac) {
		o = B
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+ac<<3+4)))
	if uint32(B) < uint32(br) {
		goto ap
	}
	bs = br
aq:
	o = bs
g:
	cu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if aQ == 0 {
		goto i
	}
	ae = 0
	aR = aQ
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	aS = int32(uint32(aR-ae)>>(uint(bt)%32)) + ae
	aT = *(*int32)(unsafe.Add(a, uint32(ad+aS<<3)))
	cv = base.B2i32(uint32(o) < uint32(aT))
	if uint32(o) < uint32(aT) {
		goto as
	}
	p = aS + bt
at:
	if uint32(o) < uint32(aT) {
		goto au
	}
	aU = aR
av:
	if uint32(p) < uint32(aU) {
		ae = p
		aR = aU
		goto ar
	}
	if p == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad+p<<3-8)))
	cx = *(*int32)(unsafe.Add(a, uint32(ad+p<<3-4)))
	aV = p
	af = cx + (o - cw)
aw:
	if uint32(aQ) <= uint32(aV) {
		bw = af
		goto ax
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad+aV<<3+4)))
	if uint32(af) < uint32(bu) {
		goto ay
	}
	bv = bu
az:
	bw = bv
ax:
	bx = bw
aA:
	by = c + 62
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ag = bx
	aW = by
	q = aG
	C = bf
	ah = base.B2i32(bz != 8)
	D = be
	ai = bz
	goto A
L:
	a9 = 0
	V = am
	y = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < 8 {
		goto aC
	}
	ba = 8
	cT = *(*int64)(unsafe.Add(a, uint32(V)))
	bB = cT ^ base.I64_extend_i32_u(a9)*72340172838076673
	bC = -9187201950435737472
	if (72340172838076672-bB|bB)&bC == bC {
		V = V + ba
		y = y - ba
		goto aB
	}
aD:
	ao = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ao + V
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cd == a9 {
		bd = bb
		goto aF
	}
	bc = ao + 1
	if y != bc {
		ao = bc
		goto aE
	}
aG:
	bd = 0
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = bd
	be = ce
	goto M
aC:
	if y == 0 {
		goto aG
	}
	goto aD
N:
	bf = ap - am
	goto O
P:
	cf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aG = cf
	goto f
R:
	u = W
	goto S
T:
	ay = aw
	goto U
V:
	X = 0
	z = l
	goto d
W:
	bj = z
	goto X
e:
	aF = 0
	aa = i + ck
	goto af
Z:
	j = Y
	goto aa
ab:
	aD = aB
	goto ac
ag:
	bo = aa
	goto ah
ai:
	co = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bx = cp + co
	goto aA
ak:
	v = ab
	goto al
am:
	aP = aN
	goto an
ao:
	ac = 0
	B = n
	goto h
ap:
	bs = B
	goto aq
i:
	aV = 0
	af = o + cu
	goto aw
as:
	p = ae
	goto at
au:
	aU = aS
	goto av
ay:
	bv = af
	goto az
B:
	if ah != 0 {
		aX = c
		aY = ag
		aZ = aW
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cU
	aj = bA + 276
	ak = ag - q
	al = bA + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn11637(m, al, aj, q, ak, 253, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		E = aj
		F = ak
		G = al
		H = q
		I = C
		J = ah
		K = D
		L = ai
		N = 3
		goto a
	}
	goto E
G:
	cD = ai + 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	a0 = cE
	a1 = aY - q
	goto H
I:
	m.StepsLeft = b - 1
	Fn12177(m, a0, q, a1, D, C)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		E = a0
		F = a1
		G = aZ
		H = q
		I = C
		J = ah
		K = D
		L = ai
		N = 4
		goto a
	}
	goto b
J:
	cI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn5800(m, cI, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 32
	goto K
}
func Fn12615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, aP, aQ, d, e, R int32
	var S, T, U, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, V, a0, q int32
	var a1, a2, a3, W, X, r, Y, a4, Z, aa, ab, B, s, f, a5, t int32
	var C, ac, ad, a6, ae, D, af, ag, ah, a7, ai, c, aj, g, a8, u int32
	var a9, ak, ba, bb, al, bc, bd, am, l, be, bf, n, an, bg, bh, ao int32
	var bi, o, bj, v, bk, ap, E, bl, bm, bn, aq, ar, bo, as, at, F int32
	var au, G, bp, bq, av, aw, br, H, bs, bt, bu, bv, bw, I, bx, by int32
	var bz, w, ax, ay, bA, bB, bC, bD, bE, bF, bG, az, bH, bI, J, K int32
	var p, bJ, aA, bK, bL, L, bM, aB, bN, bO, N, aC, bP, bQ, bR, bS int32
	var bT, bU, O, bV, bW, bX, aD, bY, aE, bZ, b0, aF, P, Q, b1, x int32
	var y, z, A, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	h = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	d = l0
	e = l1
	R = h
	S = h
	T = h
	U = h
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	k = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	B = R
	s = S
	f = U
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	c = B
	aj = h
	g = T
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	u = s
o:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(k == ak) != 0 {
		goto p
	}
	al = u
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	am = al
s:
	l = am
t:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto u
	}
	n = base.B2i32(l&255 != 97)
v:
	if n != 0 {
		goto w
	}
	an = 1
x:
	if an != 0 {
		goto y
	}
	F = n
	au = l
	G = g
z:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	av = G & 8
B:
	if av != 0 {
		goto C
	}
	aw = 1
D:
	if aw == 0 {
		goto b
	}
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aE = d
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
b:
	b0 = m.G1
	if b0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 5333
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 5334
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5335
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5336
	m.StepsLeft = b - 1
	aF = Fn12638(m)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	if P != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	m.StepsLeft = b - 1
	Fn12639(m)
	a = m.M
	b = m.StepsLeft
H:
	Q = c
d:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d = aL
	e = aM
	R = aN
	S = aO
	T = aQ
	U = aP
	goto g
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = A
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto i
j:
	aZ = m.G0
	V = aZ - 32
	m.G0 = V
	a0 = 25299775
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if a1 == q&255 {
		goto L
	}
	a2 = 25299776
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if a3 != q&255 {
	}
	W = a2
	X = 3
M:
	r = W
	Y = X
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if q&255 == a4 {
		goto O
	}
	Z = 1
	aa = Y - Z
	if aa != 0 {
		r = r + Z
		Y = aa
		goto N
	}
	ab = 0
P:
	B = ab
	s = q
	f = V
	goto k
L:
	W = a0
	X = 4
	goto M
O:
	ab = r
	goto P
l:
	if B == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	t = Fn12690(m, 1144)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		Q = 0
		goto d
	}
	C = 0
	base.MemoryFill(m, t, C, int32(112))
	ac = 43
	m.StepsLeft = b - 1
	ad = Fn12668(m, e, ac)
	a = m.M
	b = m.StepsLeft
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a6 == ac {
		goto R
	}
	ae = C
S:
	if ae == 0 {
		goto T
	}
	af = C
U:
	ag = 101
	m.StepsLeft = b - 1
	ah = Fn12668(m, e, ag)
	a = m.M
	b = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a7 == ag {
		goto V
	}
	ai = 0
W:
	c = t
	aj = base.B2i32(ai == 0)
	g = af
	goto m
Q:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	Q = 0
	goto d
R:
	ae = ad
	goto S
T:
	if s == 114 {
		goto X
	}
	D = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	af = D
	goto U
X:
	D = 8
	goto Y
V:
	ai = ah
	goto W
n:
	if aj != 0 {
		l = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	u = f + 16
	goto o
p:
	m.StepsLeft = b - 1
	ba = Fn12418(m, d, 2, u)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		x = e
		y = u
		z = g
		A = 0
		goto a
	}
	al = ba
	goto q
r:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = bd
	goto s
u:
	n = e
	goto v
w:
	an = be
	goto x
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
	o = n
aa:
	bj = m.G1
	if bj != 0 {
		goto ab
	}
	v = o & 1
ac:
	bk = m.G1
	if bk == 0 {
		goto ad
	}
	E = o
ae:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 2) != 0 {
		goto af
	}
	aq = E
ag:
	ar = aq
ah:
	bo = m.G1
	if bo == 0 {
		goto ai
	}
	at = g
aj:
	F = ar
	au = v
	G = at
	goto z
Z:
	m.StepsLeft = b - 1
	bh = Fn12418(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bi = m.G1
	if bi == ao {
		x = n
		y = l
		z = g
		A = ao
		goto a
	}
	o = bh
	goto aa
ab:
	v = l
	goto ac
ad:
	if v != 0 {
		ar = o
		goto ah
	}
	ap = o | 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	E = ap
	goto ae
af:
	m.StepsLeft = b - 1
	bm = Fn12418(m, d, 4, f)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		x = E
		y = v
		z = g
		A = 2
		goto a
	}
	aq = bm
	goto ag
ai:
	as = g | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = as
	goto aj
A:
	av = F
	goto B
C:
	aw = bp
	goto D
E:
	H = 0
	bs = m.G1
	if bs == 2 {
		goto ak
	}
	w = d
	ax = H
	ay = H
al:
	bA = m.G1
	if bA == 2 {
		goto am
	}
	az = H
an:
	bH = m.G1
	if bH == 0 {
		goto ao
	}
	K = ax
	p = ay
ap:
	bJ = m.G1
	aA = 0
	if base.B2i32(bJ == aA)|base.B2i32(az == aA) != 0 {
		goto aq
	}
	L = w
ar:
	bM = m.G1
	if bM == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		x = F
		y = au
		z = G
		A = 3
		goto a
	}
	aE = aD
	goto F
ak:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	by = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	w = bx
	ax = bz
	ay = by
	goto al
at:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	aD = 0
	goto e
am:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	az = bG
	goto an
ao:
	bI = m.G0
	J = bI - 32
	m.G0 = J
	K = J + 8
	p = J
	goto ap
aq:
	m.StepsLeft = b - 1
	bK = Fn12455(m, w, K)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto at
	}
	L = bK
	goto ar
as:
	if L != 0 {
		N = L
		goto c
	}
	aB = 59
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bN != 2 {
		N = aB
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bO&36 != 0 {
		N = aB
		goto c
	}
	aC = 1
au:
	m.G0 = p + 32
	aD = aC
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[39])) = N
	aC = 0
	goto au
G:
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = c
	goto J
K:
	m.G0 = f + 32
	m.StepsLeft = b
	return Q
}
