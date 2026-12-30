package p130

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p120"
	"math"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, s, t, f, d, u, v int64
	var g, w, aa, x, y, z, h, A, ab, B, C, i, D, ac, ad, ae int32
	var E, F, j, G, af, H, I, J, k, K, ag, L, N, l, O, ah int32
	var ai, aj, P, Q, n, R, S, T, U, V, o, W, X, Y, p, Z int32
	var ak, q, r, al int32
	if l3 != 0 {
		e = base.I64_extend_i32_u(l1)<<3 | 2
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		if g != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if aa+10 <= w {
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
					h = Fn12700(m, x, z)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = h
					A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if A < ab+10 {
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
			C = Fn12694(m, B)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = C
			i = C
		}
		if 128 <= uint64(e) {
			c = e
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + 1
				ac = *(*int32)(unsafe.Add(a, uint32(l0)))
				ad = base.I32_wrap_i64(c) | 128
				*(*uint8)(unsafe.Add(a, uint32(D+ac))) = uint8(ad)
				s = int64(uint64(c) >> 7)
				if 16383 < uint64(c) {
					c = s
					continue
				}
				break
				break
			}
			ae = *(*int32)(unsafe.Add(a, uint32(l0)))
			t = s
			E = ae
		} else {
			t = e
			E = i
		}
		F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
		*(*uint8)(unsafe.Add(a, uint32(E+F))) = uint8(t)
		f = base.I64_extend_i32_u(l3)
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if j != 0 {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if af+10 <= G {
				l = j
			} else {
				H = j
				I = G
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					J = I << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
					m.StepsLeft = b - 1
					k = Fn12700(m, H, J)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = k
					K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if K < ag+10 {
						H = k
						I = K
						continue
					}
					break
					break
				}
				l = k
			}
		} else {
			L = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
			m.StepsLeft = b - 1
			N = Fn12694(m, L)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = N
			l = N
		}
		if 128 <= uint64(f) {
			d = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + 1
				ah = *(*int32)(unsafe.Add(a, uint32(l0)))
				ai = base.I32_wrap_i64(d) | 128
				*(*uint8)(unsafe.Add(a, uint32(O+ah))) = uint8(ai)
				u = int64(uint64(d) >> 7)
				if 16383 < uint64(d) {
					d = u
					continue
				}
				break
				break
			}
			aj = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = u
			P = aj
		} else {
			v = f
			P = l
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q + 1
		*(*uint8)(unsafe.Add(a, uint32(P+Q))) = uint8(v)
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		if n != 0 {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if S+l3 <= R {
				q = n
				r = S
			} else {
				T = n
				U = R
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					V = U << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
					m.StepsLeft = b - 1
					o = Fn12700(m, T, V)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = o
					W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if W < X+l3 {
						T = o
						U = W
						continue
					}
					break
					break
				}
				q = o
				r = X
			}
		} else {
			Y = 128
			if l3 <= Y {
				p = Y
			} else {
				p = l3
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
			m.StepsLeft = b - 1
			Z = Fn12695(m, p)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = Z
			ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			q = Z
			r = ak
		}
		if l3 != 0 {
			base.MemoryCopy(m, q+r, l2, l3)
		} else {
		}
		al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al + l3
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, T, au, av, aw, ax, ay, u, az, aA, aB, aC, k, c, d, U int32
	var aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, f, J, g, e, aM, aN int32
	var V, aO, W, v, aP, X, aQ, aR, r, aS, Y, i, w, j, aT, Z int32
	var aa, aU, ab, ac, ad, aV, aW, x, K, aX, ae, aY, aZ, l, y, a0 int32
	var af, a1, a2, a3, a4, a5, a6, a7, L, a8, a9, ba, bb, bc, bd, be int32
	var bf, ag, bg, bh, ah, bi, bj, bk, bl, bm, bn, ai, bo, bp, bq, br int32
	var bs, aj, bt, z, bu, bv, bw, N, bx, by, A, B, bz, bA, bB, C int32
	var D, E, bC, F, s, G, bD, ak, bE, bF, bG, bH, bI, O, bJ, bK int32
	var bL, t, P, al, bM, bN, bO, bP, bQ, bR, bS, Q, bT, bU, H, am int32
	var bV, an, ao, bW, bX, bY, bZ, R, b0, ap, b1, b2, aq, ar, b3, b4 int32
	var b5, b6, b7, b8, S, b9, ca, cb, cc, cd, n, o, p, q, ce, cf int32
	var cg, ch, ci, cj, I, ck, cl, cm int32
	var as int64
	at = l3
	T = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	k = l0
	c = l1
	d = l2
	U = T
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	h = T
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	g = k
	e = U
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	v = g
n:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(h == X) != 0 {
		goto o
	}
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	i = v
	w = c
	j = d
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	x = i
	K = w
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	l = x
	y = K
d:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	z = y
y:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	N = l
A:
	bx = m.G1
	if bx == 0 {
		goto B
	}
	A = N
	B = z
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	C = A
	D = B
	E = j
b:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	F = C
	s = D
	G = E
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	m.StepsLeft = b
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = az
	c = aA
	d = aB
	U = aC
	goto h
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = q
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = e
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	m.StepsLeft = b
	return
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h = aJ
	goto j
k:
	aL = m.G0
	f = aL - 48
	m.G0 = f
	as = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+45)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(J)
	g = base.B2i32(c == 2)
	e = f
	goto l
m:
	if g != 0 {
		C = g
		D = c
		E = d
		goto b
	}
	if c == 0 {
		F = g
		s = c
		G = d
		goto c
	}
	if c&3 != 0 {
		F = g
		s = c
		G = d
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 8 {
		F = g
		s = c
		G = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&32768 == 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = aO
L:
	if W == 0 {
		C = g
		D = c
		E = d
		goto b
	}
	v = e + 32
	goto n
K:
	W = int32(uint32(V)>>16) & 15
	goto L
o:
	m.StepsLeft = b - 1
	Fn5949(m, c, 122, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		n = v
		o = c
		p = d
		q = 0
		goto a
	}
	goto p
q:
	r = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aS = base.B2i32(r == 0)
	if r == 0 {
		C = r
		D = aS
		E = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r
	w = Y
	j = Y & 8192
	goto r
s:
	if j == 0 {
		goto M
	}
	ab = base.B2i32(w&4161536 != 32768)
	if w&4161536 != 32768 {
		l = i
		y = ab
		goto d
	}
	ac = ab
	ad = i + 12
N:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aW
	K = ac
	goto t
M:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aa = base.B2i32(Z != 1)
	if Z != 1 {
		l = i
		y = aa
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ac = aa
	ad = aU
	goto N
u:
	m.StepsLeft = b - 1
	Fn5041(m, x, 25387483, e)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		n = x
		o = K
		p = j
		q = ae
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	af = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	L = af
P:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto Q
	}
	ag = af
R:
	if base.B2i32(a8 == 0)|base.B2i32(ag == 0) != 0 {
		goto S
	}
	ah = L
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		n = l
		o = y
		p = j
		q = 2
		goto a
	}
	z = aj
	goto y
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	L = a7
	goto P
V:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ai
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ai
	aj = 0
	goto e
Q:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = bf
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn9512(m, 25384355, 2)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto V
	}
	ah = bg
	goto T
U:
	aj = ah
	goto e
z:
	m.StepsLeft = b - 1
	bv = Fn4019(m, l, z)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		n = l
		o = z
		p = j
		q = 3
		goto a
	}
	N = bv
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	A = by
	B = e + 16
	goto C
D:
	m.StepsLeft = b - 1
	Fn5041(m, A, 25386783, B)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		n = A
		o = B
		p = j
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = e + 48
	m.StepsLeft = b
	return
H:
	ak = 0
	bE = m.G1
	if bE == 2 {
		goto W
	}
	t = s
	P = 8
	al = ak
X:
	bM = m.G1
	if bM == 2 {
		goto Y
	}
	Q = ak
Z:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto aa
	}
	H = base.B2i32(t != 10)
ab:
	if H != 0 {
		goto ac
	}
	am = 1
ad:
	if am != 0 {
		goto ae
	}
af:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
	R = H
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
al:
	cc = m.G1
	if cc == 1 {
		n = F
		o = s
		p = G
		q = 5
		goto a
	}
	goto I
W:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	t = bJ
	P = bK
	al = bL
	goto X
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aq
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto al
Y:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	Q = bS
	goto Z
aa:
	H = al
	goto ab
ac:
	am = bT
	goto ad
ae:
	bV = m.G1
	an = 0
	if base.B2i32(bV == an)|base.B2i32(Q == an) != 0 {
		goto am
	}
an:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
	goto af
am:
	ao = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25280652, ao)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aq = H
		ar = ao
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	bZ = Fn5085(m, t)
	a = m.M
	b = m.StepsLeft
	R = bZ
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5084(m, t, R, P)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = R
		ar = ap
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aS, aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var af, f, i, ag, ah, ai, aj, ak, al, a6, a7, a8, a9, ba, bb, bc int32
	var k, bd, be, am, an, bf, r, x, ao, ap, aq, ar, bg, bh, bi, bj int32
	var bk, bl, d, J, y, l, K, L, N, O, bm, as, at, bn, bo, bp int32
	var bq, br, bs, bt, au, bu, bv, bw, bx, by, bz, bA, av, bB, bC, z int32
	var bD, aw, bE, bF, P, bG, bH, bI, bJ, bK, bL, ax, bM, bN, bO, bP int32
	var bQ, ay, bR, j, bS, az, Q, aA, R, bT, bU, aB, bV, n, bW, o int32
	var bX, bY, bZ, b0, b1, p, b2, b3, b4, b5, b6, b7, c, aC, aD, A int32
	var S, B, b8, b9, ca, cb, cc, cd, ce, T, cf, U, cg, aE, aF, C int32
	var V, ch, W, X, Y, aG, ci, s, D, E, F, G, cj, aH, ck, cl int32
	var Z, cm, aa, ab, ac, ad, ae, cn, co, aI, cp, aJ, H, cq, aK, aL int32
	var aM, aN, aO, aP, cr, cs, ct, cu, cv, cw, q, cx, cy, cz, aQ, cA int32
	var aR, cB, cC, I, cD, cE, cF, cG, cH, cI, cJ, t, u, v, w, cK int32
	var cL, cM, cN, cO, cP, g, cQ, cR, cS int32
	_ = cE
	h = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	af = l0
	f = l1
	i = l2
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	k = h
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	d = af
	J = f
	y = ag
	l = ah
	K = ai
	L = aj
	N = ak
	O = al
l:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(k == as) != 0 {
		goto m
	}
	j = J
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	R = y
p:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	n = R
r:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 2) != 0 {
		goto s
	}
	aR = l
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	I = aR
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 3) != 0 {
		goto w
	}
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
z:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 4) != 0 {
		goto A
	}
B:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = aX
	f = a5
	i = aY
	ag = aZ
	ah = a0
	ai = a1
	aj = a2
	ak = a3
	al = a4
	goto h
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = w
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	m.StepsLeft = b
	return 0
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	k = bc
	goto j
k:
	be = m.G0
	am = 32
	an = be - am
	m.G0 = an
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bf&am != 0 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = r
	ao = r + 16
	ap = r + 12
	aq = r + 8
	ar = r + 4
E:
	bg = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	bk = *(*int32)(unsafe.Add(a, uint32(ap)))
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = an
	J = x
	y = bl
	l = bk
	K = bj
	L = bi
	N = bg
	O = bh
	goto l
D:
	x = f + 12
	ao = f + 28
	ap = f + 24
	aq = f + 20
	ar = f + 16
	goto E
m:
	at = 0
	bn = m.G1
	if bn == 2 {
		goto F
	}
	au = at
G:
	bu = m.G1
	if bu == 2 {
		goto H
	}
	av = at
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	z = au
K:
	bD = m.G1
	aw = 0
	if base.B2i32(bD == aw)|base.B2i32(av == aw) != 0 {
		goto L
	}
	P = z
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		t = J
		u = y
		v = l
		w = 0
		goto a
	}
	j = ay
	goto n
F:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	au = bt
	goto G
O:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ax
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ax
	ay = 0
	goto c
H:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = bA
	goto I
J:
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	z = bC
	goto K
L:
	m.StepsLeft = b - 1
	bE = Fn5607(m, z, 8, 40)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto O
	}
	P = bE
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 2
	ay = P
	goto c
o:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = az + Q
	*(*int32)(unsafe.Add(a, uint32(d+20))) = y
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	aA = az<<(uint(Q)%32) | Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	R = aA
	goto p
q:
	m.StepsLeft = b - 1
	bU = Fn3971(m, 6, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		t = j
		u = R
		v = l
		w = aB
		goto a
	}
	n = bU
	goto r
s:
	o = 0
	bX = m.G1
	if bX == 2 {
		goto P
	}
	c = n
	aC = o
	aD = o
	A = o
	S = o
	B = o
Q:
	b8 = m.G1
	if b8 == 2 {
		goto R
	}
	T = o
S:
	cf = m.G1
	if cf != 0 {
		goto T
	}
	U = base.B2i32(c == 0)
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	C = U
	V = aD
W:
	ch = m.G1
	if ch == 0 {
		goto X
	}
	s = C
	D = V
	E = A
	F = S
	G = B
Y:
	cj = m.G1
	aH = 0
	if base.B2i32(cj == aH)|base.B2i32(T == aH) != 0 {
		goto Z
	}
	Z = D
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
ac:
	aa = s
	ab = Z
	ac = E
	ad = F
	ae = G
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(T == 1) != 0 {
		goto ad
	}
	aJ = c
ae:
	H = aJ
b:
	cq = m.G1
	if cq == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		t = j
		u = n
		v = l
		w = 2
		goto a
	}
	aR = aQ
	goto t
P:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b2
	aC = b7
	aD = b6
	A = b3
	S = b4
	B = b5
	goto Q
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aP
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aO
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	aQ = 0
	goto e
R:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	T = ce
	goto S
T:
	U = aC
	goto U
V:
	if U != 0 {
		H = c
		goto b
	}
	if c&3 != 0 {
		H = c
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = aE & 2048
	if aF != 0 {
		H = c
		goto b
	}
	C = aE & 16789504
	V = aF
	goto W
X:
	if C != 0 {
		aa = C
		ab = V
		ac = A
		ad = S
		ae = B
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	X = c + 16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y <= W {
		aa = W
		ab = Y
		ac = A
		ad = X
		ae = B
		goto d
	}
	aG = c + 20
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	s = W
	D = Y
	E = ci
	F = X
	G = aG
	goto Y
Z:
	m.StepsLeft = b - 1
	ck = Fn5803(m, E, s, 4, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aK = s
		aL = D
		aM = E
		aN = F
		aO = G
		aP = 0
		goto f
	}
	Z = ck
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	goto ac
ad:
	m.StepsLeft = b - 1
	co = Fn7607(m, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cp = m.G1
	if cp == aI {
		aK = aa
		aL = ab
		aM = ac
		aN = ad
		aO = ae
		aP = aI
		goto f
	}
	aJ = co
	goto ae
af:
	aQ = H
	goto e
u:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = cC
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn5995(m, I, n, j)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		t = j
		u = n
		v = I
		w = 3
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	goto z
A:
	m.StepsLeft = b - 1
	Fn5949(m, N, 243, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		t = j
		u = n
		v = I
		w = 4
		goto a
	}
	goto B
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return 0
}
func Fn740(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, an, ao, ap, aq, ar, d, as, at, au, av, aw, c, h, G, H int32
	var I, ax, ay, az, aA, aB, aC, aD, r, aE, aF, s, t, u, i, aG int32
	var e, J, j, aH, K, v, L, N, O, k, P, w, x, y, aI, Q int32
	var R, aJ, aK, z, aL, S, l, T, U, aM, aN, V, n, W, X, aO int32
	var Y, aP, A, Z, B, aQ, o, C, aR, aa, ab, p, D, aS, ac, E int32
	var F, q, aT, aU, ad, aV, ae, aW, aX, af, ag, aY, ah, ai, aZ, aj int32
	var ak, al, am, a0, a1, a2, a3, a4, a5, f, a6, a7, a8 int32
	g = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	h = l1
	G = g
	H = g
	I = g
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	r = g
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	t = h
	u = G
	i = I
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	w = t
	x = u
	y = H
k:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(r == Q) != 0 {
		goto l
	}
	z = w
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	l = z
	T = x
	U = y
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	V = T
q:
	n = l
	W = V
	X = U
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	A = n
	Z = W
	B = X
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	E = A
	F = Z
	q = B
v:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	ae = E
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ag = q
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
b:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
a:
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = as
	h = aw
	G = at
	H = au
	I = av
	goto e
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = am
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = aD
	goto g
h:
	if h == 0 {
		goto C
	}
	s = h
D:
	t = s<<2 + c + 12
	u = s + 1
	i = c + 16
	goto i
C:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aF
	goto D
j:
	e = t
	J = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = J - 1
	aH = base.B2i32(j == 0)
	if j == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	v = K + 1
	L = base.B2i32(uint32(v) < 1000000000)
	if uint32(v) < 1000000000 {
		goto G
	}
	N = K - 999999999
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = base.B2i32(L == 0)
	if L == 0 {
		e = e - 4
		J = j
		goto E
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	P = base.B2i32(uint32(k) <= 3)
	if uint32(k) <= 3 {
		l = k
		T = P
		U = O
		goto o
	}
	n = k
	W = P
	X = O
	goto r
F:
	w = e
	x = j
	y = aH
	goto k
G:
	N = v
	goto H
l:
	R = 1
	m.StepsLeft = b - 1
	aJ = Fn632(m, c, R)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == R {
		aj = w
		ak = x
		al = y
		am = 0
		goto c
	}
	z = aJ
	goto m
n:
	if z == 0 {
		goto a
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b
	return
p:
	aN = base.B2i32(l != 2)
	if l != 2 {
		goto b
	}
	V = aN
	goto q
s:
	Y = n - 65533
	switch Y {
	case 0, 2:
		goto b
	default:
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aP
	Z = Y
	B = base.I32_extend16_s(n)
	goto t
u:
	o = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		ag = B
		goto z
	}
	C = o - 1
	aR = *(*int32)(unsafe.Add(a, uint32(i+C<<2)))
	if aR == 0 {
		o = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	aa = 1
	ab = c + 12
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = aa - 1
	D = ab + 4
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 0 {
		aa = p
		ab = D
		goto J
	}
	if p == 0 {
		goto a
	}
	ac = C + p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	E = ac
	F = p
	q = D
	goto v
w:
	m.StepsLeft = b - 1
	aU = Fn632(m, c, F)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		aj = E
		ak = F
		al = q
		am = ad
		goto c
	}
	ae = aU
	goto x
y:
	if ae == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = aX << 2
	if af == 0 {
		goto a
	}
	base.MemoryCopy(m, i, q, af)
	m.StepsLeft = b
	return
A:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	if ag <= ah {
		goto K
	}
	ai = 1
L:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ai)
	m.StepsLeft = b
	return
K:
	ai = -1
	goto L
B:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
}
func Fn782(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, u, aB, aC, aD, aE, aF, c, Y, o, p int32
	var O, aG, aH, aI, aJ, aK, aL, aM, e, aN, Z, v, C, aO, aa, P int32
	var aP, ab, ac, D, aQ, ad, aR, aS, d, aT, q, aU, aV, ae, af, E int32
	var Q, w, aW, F, R, S, aX, ag, aY, aZ, T, a0, ah, a1, a2, ai int32
	var g, G, a3, H, a4, a5, a6, a7, a8, I, a9, ba, bb, bc, J, U int32
	var aj, ak, bd, be, bf, bg, bh, bi, bj, al, bk, bl, bm, V, W, bn int32
	var am, bo, bp, an, bq, br, bs, bt, bu, bv, bw, K, bx, by, bz, ao int32
	var bA, f, bB, ap, bC, bD, bE, aq, L, r, bF, bG, bH, ar, bI, bJ int32
	var x, bK, bL, bM, N, bN, bO, s, y, z, A, bP, bQ, bR, as, at int32
	var au, av, bS, bT, X, bU, bV, bW, h, i, j, k, l, n, bX, bY int32
	var bZ, b0, b1, b2, B, b3, b4, b5 int32
	t = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	c = l0
	Y = t
	o = t
	p = t
	O = t
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	e = t
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	D = Y
k:
	aQ = m.G1
	ad = 0
	if base.B2i32(aQ == ad)|base.B2i32(e == ad) != 0 {
		goto l
	}
	d = O
m:
	aT = m.G1
	if aT != 0 {
		goto n
	}
	q = base.B2i32(c == 0)
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	E = q
	Q = o
	w = p
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	S = Q
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	T = S
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	g = c
	G = E
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	f = w
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	L = G
	r = T
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	ar = L
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	x = ar
G:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	N = g
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	s = N
	y = x
	z = r
	A = f
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
	as = s
	at = y
	au = z
	av = A
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
	X = as
P:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bW = m.G1
	if bW == 0 {
		goto S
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
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aB
	Y = aF
	o = aC
	p = aD
	O = aE
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	e = aM
	goto i
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if C == 0 {
		goto T
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aO&8220 != 0 {
		goto U
	}
	ab = C
V:
	ac = ab
W:
	D = ac
	goto k
d:
	switch c {
	case 0:
		v = 28506244
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if c&1 != 0 {
		goto Z
	}
	Z = 28507740
aa:
	v = Z
	goto b
Y:
	v = 28506240
	goto b
X:
	v = 28506236
	goto b
Z:
	Z = 28506172
	goto aa
T:
	ac = 0
	goto W
U:
	aa = C
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aP&8220 != 0 {
		aa = P
		goto ab
	}
	ab = P
	goto V
l:
	m.StepsLeft = b - 1
	aR = Fn786(m, D)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = c
		i = D
		j = o
		k = p
		l = O
		n = 0
		goto a
	}
	d = aR
	goto m
n:
	q = D
	goto o
p:
	if q != 0 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	if c&3 != 0 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ae & -2
	E = af
	Q = af
	w = ae
	goto q
r:
	F = Q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 25612912 {
		T = F
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if R != 0 {
		F = R
		goto ac
	}
	S = R
	goto s
t:
	m.StepsLeft = b - 1
	Fn5081(m, E, 25612912)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aY = m.G1
	if aY == ag {
		h = c
		i = E
		j = S
		k = w
		l = d
		n = ag
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ah = c + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&1 != 0 {
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a2
ae:
	g = ai
	G = a1
	goto y
ad:
	ai = ah
	goto ae
z:
	H = 0
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	J = H
	U = G
	aj = H
	ak = H
ag:
	bd = m.G1
	if bd == 2 {
		goto ah
	}
	al = H
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	V = aj
	W = ak
ak:
	bn = m.G1
	am = 0
	if base.B2i32(bn == am)|base.B2i32(al == am) != 0 {
		goto al
	}
	an = J
am:
	bq = m.G1
	if bq == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		h = g
		i = G
		j = T
		k = w
		l = d
		n = 2
		goto a
	}
	f = ao
	goto A
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = a9
	U = ba
	aj = bc
	ak = bb
	goto ag
ao:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ao = 0
	goto e
ah:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	al = bj
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bm = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	V = bl
	W = bm
	goto ak
al:
	m.StepsLeft = b - 1
	bo = Fn9478(m, V, J, U, W)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto ao
	}
	an = bo
	goto am
an:
	ao = an
	goto e
B:
	ap = f + 16
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bD&32 != 0 {
		goto ap
	}
	aq = ap
aq:
	L = bC
	r = aq
	goto C
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bE
	goto aq
D:
	m.StepsLeft = b - 1
	bG = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, r)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = g
		i = L
		j = r
		k = f
		l = d
		n = 3
		goto a
	}
	ar = bG
	goto E
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bJ
	goto G
H:
	m.StepsLeft = b - 1
	bL = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = g
		i = x
		j = r
		k = f
		l = d
		n = 4
		goto a
	}
	N = bL
	goto I
J:
	bO = base.B2i32(N != 1)
	if N != 1 {
		as = bO
		at = x
		au = r
		av = f
		goto N
	}
	m.StepsLeft = b
	return f
K:
	m.StepsLeft = b - 1
	Fn5082(m, s, 25175997)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = s
		i = y
		j = z
		k = A
		l = d
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	X = bT
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5041(m, X, 25347013, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = X
		i = at
		j = au
		k = av
		l = d
		n = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, ar, as, at, au, av, g, aw, ax, ay, az, b, h, r, s, aA int32
	var aB, aC, aD, aE, aF, aG, i, aH, t, aI, aJ, aK, V, W, aL, j int32
	var u, v, X, aM, w, Y, x, Z, y, aN, aO, d, aP, aQ, aa, aR int32
	var aS, z, aT, A, e, ab, aU, ac, B, aV, ad, aW, ae, af, aX, aY int32
	var ag, aZ, C, k, a0, ah, a1, a2, l, a3, a4, n, a5, a6, D, a7 int32
	var E, a8, ai, a9, F, G, ba, o, H, I, aj, bb, J, ak, K, al int32
	var L, bc, bd, f, be, bf, am, bg, bh, N, bi, p, an, bj, O, ao int32
	var bk, bl, P, bm, Q, bn, ap, bo, aq, bp, R, S, T, bq, br, bs int32
	var bt, bu, bv, q, bw, bx, by int32
	U = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	b = l0
	h = l1
	r = l2
	s = U
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	i = U
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	t = base.B2i32(r == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	C = t
	k = s
l:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(i == ah) != 0 {
		goto m
	}
	l = C
n:
	a3 = m.G1
	if a3|l == 0 {
		goto o
	}
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	D = l
q:
	a7 = m.G1
	if a7 != 0 {
		goto r
	}
	E = base.B2i32(D == 0)
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	F = E
	G = k
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	an = F
w:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	P = b
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	Q = P
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
C:
	ap = Q
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	aq = ap
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aw
	h = az
	r = ax
	s = ay
	goto f
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = T
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	i = aG
	goto h
i:
	t = r
	goto j
k:
	if t != 0 {
		B = s
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ != 0 {
		goto H
	}
	V = 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == aL {
		goto J
	}
	A = W
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A + 4
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	ab = 0
	if ab <= e {
		goto L
	}
	ac = ab
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	B = e
b:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = base.B2i32(aV != 8)
	if ad == 0 {
		goto N
	}
	C = ad
	k = B
	goto l
H:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	V = base.B2i32(aK != 0)
	goto I
J:
	j = b + 116
	u = b + 124
	v = b + 120
	X = 0
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = aM - w
	if 1073741822 < Y {
		z = X
		goto c
	}
	x = 1
	Z = Y << (uint(x) % 32)
	if uint32(Z) <= uint32(x) {
		goto O
	}
	y = Z
P:
	if w != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	aO = Fn12694(m, y)
	a = m.M
	c = m.StepsLeft
	d = aO
R:
	if d == 0 {
		z = X
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d + (aP - aQ)
	aa = 1
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d + (aR-aS)<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	z = aa
c:
	if z == 0 {
		aq = b
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	A = aT
	goto K
O:
	y = x
	goto P
Q:
	m.StepsLeft = c - 1
	aN = Fn12700(m, w, y)
	a = m.M
	c = m.StepsLeft
	d = aN
	goto R
L:
	if V == 0 {
		B = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = e + aU
	goto M
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ae = 4
	af = aW - ae
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	aY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ag = aY - ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	m.StepsLeft = c
	return 1
m:
	m.StepsLeft = c - 1
	a1 = Fn799(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		R = C
		S = k
		T = 0
		goto a
	}
	l = a1
	goto n
o:
	m.StepsLeft = c
	return 0
p:
	n = 1
	m.StepsLeft = c - 1
	a5 = Fn800(m, b, 25348829, n, 0, n)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == n {
		R = l
		S = k
		T = n
		goto a
	}
	D = a5
	goto q
r:
	E = D
	goto s
t:
	if E != 0 {
		ap = b
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F = ai
	G = base.B2i32(ai != a9)
	goto u
v:
	if G == 0 {
		goto S
	}
	p = F
T:
	*(*int32)(unsafe.Add(a, uint32(p))) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p + 4
	an = p
	goto w
S:
	o = b + 84
	H = b + 92
	I = b + 88
	aj = 0
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = bb - J
	if 1073741822 < ak {
		N = aj
		goto d
	}
	K = 1
	al = ak << (uint(K) % 32)
	if uint32(al) <= uint32(K) {
		goto U
	}
	L = al
V:
	if J != 0 {
		goto W
	}
	m.StepsLeft = c - 1
	bd = Fn12694(m, L)
	a = m.M
	c = m.StepsLeft
	f = bd
X:
	if f == 0 {
		N = aj
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f + (be - bf)
	am = 1
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f + (bg-bh)<<(uint(am)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	N = am
d:
	if N == 0 {
		Q = b
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	p = bi
	goto T
U:
	L = K
	goto V
W:
	m.StepsLeft = c - 1
	bc = Fn12700(m, J, L)
	a = m.M
	c = m.StepsLeft
	f = bc
	goto X
x:
	O = 0
	ao = 1
	m.StepsLeft = c - 1
	bk = Fn798(m, b, h, O, ao, O, O)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == ao {
		R = an
		S = G
		T = 2
		goto a
	}
	P = bk
	goto y
z:
	m.StepsLeft = c
	return P
B:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto C
E:
	m.StepsLeft = c
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	m.StepsLeft = c
	return 0
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bT, bU, bV, bW, bX, s, bY, bZ, b0, b1, b2, n, c, d, aO int32
	var t, b3, b4, b5, b6, b7, b8, b9, f, ca, cb, u, cc, cd, ce, aP int32
	var G, cf, cg, ch, ci, cj, H, ck, cl, cm, cn, I, ai, aj, ak, co int32
	var cp, cq, cr, cs, ct, cu, al, cv, cw, J, cx, aQ, aR, cy, cz, v int32
	var cA, cB, cC, cD, am, an, ao, cE, cF, aS, cG, aT, cH, aU, aV, aW int32
	var aX, aY, cI, cJ, cK, cL, cM, cN, K, cO, cP, cQ, aZ, cR, g, cS int32
	var cT, ap, cU, cV, cW, cX, cY, a0, cZ, c0, a1, aq, c1, c2, c3, c4 int32
	var c5, c6, c7, ar, c8, c9, L, da, a2, db, dc, e, dd, de, as, df int32
	var dg, a3, dh, di, dj, a4, a5, a6, dk, dl, dm, dn, do, dp, a7, dq int32
	var dr, ds, a8, a9, dt, o, du, dv, N, dw, at, dx, dy, dz, dA, dB int32
	var O, dC, dD, dE, dF, au, P, ba, bb, dG, dH, dI, dJ, dK, dL, dM int32
	var bc, dN, dO, av, aw, Q, dP, bd, dQ, dR, be, dS, dT, bf, dU, dV int32
	var dW, dX, dY, dZ, R, d0, d1, d2, bg, d3, S, d4, d5, T, d6, d7 int32
	var d8, bh, bi, p, w, d9, x, ea, ax, bj, ay, bk, eb, U, ec, az int32
	var ed, ee, bl, bm, ef, eg, eh, V, q, ei, ej, y, ek, aA, bn, aB int32
	var bo, el, W, em, aC, en, eo, X, Y, ep, eq, er, es, et, Z, eu int32
	var ev, bp, ew, r, ex, bq, br, aD, ey, ez, eA, eB, eC, eD, eE, eF int32
	var aa, eG, eH, eI, eJ, eK, eL, eM, eN, bs, eO, eP, bt, eQ, eR, eS int32
	var eT, eU, eV, bu, eW, eX, eY, eZ, e0, bv, e1, aE, e2, ab, e3, e4 int32
	var ac, e5, ad, e6, e7, e8, e9, fa, z, fb, fc, fd, fe, ff, aF, aG int32
	var A, bw, bx, fg, fh, fi, fj, fk, fl, fm, aH, fn, fo, aI, by, fp int32
	var aJ, bz, ae, fq, fr, af, fs, bA, bB, ft, fu, aK, fv, fw, fx, fy int32
	var aL, fz, fA, bC, fB, bD, fC, bE, bF, bG, fD, fE, fF, fG, fH, fI int32
	var B, fJ, fK, fL, bH, fM, bI, aM, C, fN, fO, fP, D, E, fQ, bJ int32
	var bK, bL, bM, fR, bN, fS, fT, fU, fV, fW, bO, fX, fY, aN, ag, fZ int32
	var f0, f1, f2, f3, f4, f5, bP, f6, f7, bQ, f8, bR, f9, ga, gb, gc int32
	var gd, ge, gf, gg, bS, gh, gi, gj, gk, gl, h, i, j, k, l, gm int32
	var gn, gp, gq, gr, gs, F, gt, gu, gv int32
	var gw int64
	_, _ = dg, fO
	ah = 0
	bT = m.G1
	if bT == 2 {
		goto p
	}
	n = l0
	c = l1
	d = l2
	aO = ah
	t = ah
q:
	b3 = m.G1
	if b3 == 2 {
		goto r
	}
	f = ah
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	u = aO
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
w:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(f == aP) != 0 {
		goto x
	}
	g = n
y:
	cS = m.G1
	if cS == 0 {
		goto z
	}
A:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	o = u
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	N = t
E:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	S = N
G:
	d4 = m.G1
	if d4 == 0 {
		goto H
	}
	T = S
I:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	bh = g
K:
	bi = bh
	p = o
	w = T
L:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	q = bi
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	aD = q
P:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aE = aD
R:
	e2 = m.G1
	if e2 != 0 {
		goto S
	}
	ab = base.B2i32(aE == 0)
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
	ac = ab
V:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	bI = c
X:
	aM = ac
	C = bI
Y:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	D = aM
	E = C
c:
	fQ = m.G1
	if fQ == 0 {
		goto ab
	}
	bJ = D
	bK = E
	bL = p
	bM = w
ac:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	gl = m.G1
	if gl == 0 {
		goto af
	}
	m.StepsLeft = b
	return
p:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n = bY
	c = b2
	d = bZ
	aO = b0
	t = b1
	goto q
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = l
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 20
	m.StepsLeft = b
	return
r:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	f = b9
	goto s
t:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = base.B2i32(cb != n)
	goto u
v:
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = n
	p = cd
	w = t
	goto L
x:
	G = 0
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	I = n
	ai = G
	aj = G
	ak = G
ah:
	co = m.G1
	if co == 2 {
		goto ai
	}
	al = G
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	J = I
al:
	cx = m.G1
	aQ = 0
	if base.B2i32(cx == aQ)|base.B2i32(al == aQ) != 0 {
		goto am
	}
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
	v = J
ap:
	cA = m.G1
	if cA == 0 {
		goto aq
	}
	am = ai
	an = aj
	ao = ak
ar:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(al == 1) != 0 {
		goto as
	}
	aT = v
at:
	cH = m.G1
	if cH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		h = n
		i = c
		j = u
		k = t
		l = 0
		goto a
	}
	g = aZ
	goto y
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	cl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ck
	ai = cn
	aj = cl
	ak = cm
	goto ah
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aY
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aZ = 0
	goto e
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	al = cu
	goto aj
ak:
	if I != 0 {
		v = I
		goto ap
	}
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	J = cw
	goto al
am:
	aR = 0
	m.StepsLeft = b - 1
	Fn5041(m, J, 25235084, aR)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aU = J
		aV = ai
		aW = aj
		aX = ak
		aY = aR
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cC = Fn12681(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cD = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	am = cC
	an = cD
	ao = cB
	goto ar
as:
	m.StepsLeft = b - 1
	cF = Fn9478(m, ao, v, am, an)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cG = m.G1
	if cG == aS {
		aU = v
		aV = am
		aW = an
		aX = ao
		aY = aS
		goto f
	}
	aT = cF
	goto at
au:
	aZ = aT
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	goto A
B:
	ap = 0
	cU = m.G1
	if cU == 2 {
		goto av
	}
	a1 = ap
	aq = ap
aw:
	c1 = m.G1
	if c1 == 2 {
		goto ax
	}
	ar = ap
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	L = a1
aA:
	da = m.G1
	a2 = 0
	if base.B2i32(da == a2)|base.B2i32(ar == a2) != 0 {
		goto aB
	}
	e = L
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	as = aq
aE:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ar == 1) != 0 {
		goto aF
	}
aG:
	di = m.G1
	if di == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	dt = m.G1
	if dt == a9 {
		h = g
		i = c
		j = u
		k = t
		l = a9
		goto a
	}
	o = a8
	goto C
av:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = cZ
	aq = c0
	goto aw
h:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = a6
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	a8 = 0
	goto g
ax:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	ar = c7
	goto ay
az:
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = c9
	goto aA
aB:
	m.StepsLeft = b - 1
	db = Fn5607(m, L, 8, 40)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a4 = L
		a5 = aq
		a6 = 0
		goto h
	}
	e = db
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = de | 16777216
	as = e + 16
	goto aE
aF:
	m.StepsLeft = b - 1
	dg = Fn9372(m, as, 27749680, 0)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dh = m.G1
	if dh == a3 {
		a4 = e
		a5 = as
		a6 = a3
		goto h
	}
	goto aG
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dj | 32768
	m.StepsLeft = b - 1
	Fn5613(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = e
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	N = dv
	goto E
F:
	at = 0
	dx = m.G1
	if dx == 2 {
		goto aI
	}
	au = N
	P = g
	ba = at
	bb = at
aJ:
	dG = m.G1
	if dG == 2 {
		goto aK
	}
	bc = at
aL:
	dN = m.G1
	if dN == 0 {
		goto aM
	}
	aw = ba
	Q = bb
aN:
	dP = m.G1
	bd = 0
	if base.B2i32(dP == bd)|base.B2i32(bc == bd) != 0 {
		goto aO
	}
	be = P
aP:
	dS = m.G1
	if dS == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		h = g
		i = c
		j = o
		k = N
		l = 2
		goto a
	}
	S = bg
	goto G
aI:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	dD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	au = dC
	P = dD
	ba = dF
	bb = dE
	goto aJ
aR:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bg = 0
	goto i
aK:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bc = dM
	goto aL
aM:
	dO = m.G0
	av = dO - 16
	m.G0 = av
	aw = av + 12
	Q = av
	goto aN
aO:
	m.StepsLeft = b - 1
	dQ = Fn5978(m, au, P, aw)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aR
	}
	be = dQ
	goto aP
aQ:
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.G0 = Q + 16
	if be != 0 {
		goto aS
	}
	bf = 2
aT:
	bg = bf
	goto i
aS:
	bf = dT
	goto aT
H:
	if S != 2 {
		bJ = g
		bK = c
		bL = o
		bM = S
		goto ac
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	T = d5
	goto I
J:
	m.StepsLeft = b - 1
	d7 = Fn5995(m, T, g, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = g
		i = c
		j = o
		k = T
		l = 3
		goto a
	}
	bh = d7
	goto K
M:
	x = 0
	ea = m.G0
	ax = ea - 16
	m.G0 = ax
	if c == x {
		V = x
		goto d
	}
	if c&3 != 0 {
		V = x
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	if bj == 0 {
		goto aU
	}
	U = bj
aV:
	if U != 0 {
		goto aW
	}
aX:
	az = U
j:
	m.StepsLeft = b - 1
	ed = Fn5587(m, az)
	a = m.M
	b = m.StepsLeft
	bl = ed
aY:
	bm = 0
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ef == bm {
		V = bm
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+36)))
	V = base.B2i32(bl != eh)
d:
	m.G0 = ax + 16
	q = base.B2i32(V == 0)
	goto N
aZ:
	ee = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bl = ee
	goto aY
aU:
	m.StepsLeft = b - 1
	ay = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	if ay == 0 {
		az = x
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bk == 0 {
		az = x
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	U = eb
	goto aV
aW:
	ec = *(*int32)(unsafe.Add(a, _consts[6]))
	if ec == 0 {
		goto aZ
	}
	goto aX
O:
	if q == 0 {
		goto a0
	}
a1:
	y = 0
	ek = m.G0
	aA = ek - 16
	m.G0 = aA
	if c == y {
		r = y
		goto b
	}
	if c&3 != 0 {
		r = y
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	if bn == 0 {
		goto a2
	}
	W = bn
a3:
	if W != 0 {
		goto a4
	}
a5:
	aC = W
k:
	m.StepsLeft = b - 1
	en = Fn5587(m, aC)
	a = m.M
	b = m.StepsLeft
	X = en
a6:
	Y = 0
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ep == Y {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+36)))
	if er == X {
		goto l
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if es&128 == 0 {
		r = Y
		goto b
	}
l:
	et = *(*int32)(unsafe.Add(a, uint32(X+1340)))
	if et == 0 {
		r = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(Z+28))))
	if eu&1 == 0 {
		r = Y
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(Z+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bp = base.I32_wrap_i64(int64(uint64(gw*base.I64_extend_i32_u(c-ev)) >> 48))
	ew = *(*int32)(unsafe.Add(a, uint32(Z+int32(uint32(bp)>>3)&8188+316)))
	r = int32(uint32(ew^-1)>>(uint(bp)%32)) & 1
b:
	m.G0 = aA + 16
	if r != 0 {
		D = q
		E = c
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == ex {
		D = q
		E = c
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = base.B2i32(c == bq)
	if c == bq {
		D = br
		E = c
		goto c
	}
	aD = br
	goto P
a0:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ej&1 == 0 {
		D = q
		E = c
		goto c
	}
	goto a1
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(W+328)))
	X = eo
	goto a6
a2:
	m.StepsLeft = b - 1
	aB = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	if aB == 0 {
		aC = y
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bo == 0 {
		aC = y
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	W = el
	goto a3
a4:
	em = *(*int32)(unsafe.Add(a, _consts[6]))
	if em == 0 {
		goto a7
	}
	goto a5
Q:
	ez = m.G1
	if ez == 2 {
		goto a8
	}
	aa = c
a9:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto ba
	}
	bs = 0
bb:
	if base.B2i32(eG == 0)|base.B2i32(bs == 0) != 0 {
		goto bc
	}
	bt = aa
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e1 = m.G1
	if e1 == 1 {
		h = aD
		i = c
		j = p
		k = w
		l = 4
		goto a
	}
	aE = bv
	goto R
a8:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aa = eF
	goto a9
bf:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + bu
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aa
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + bu
	bv = 0
	goto m
ba:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bs = eN
	goto bb
bc:
	m.StepsLeft = b - 1
	eO = Fn5628(m, aa)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bf
	}
	bt = eO
	goto bd
be:
	bv = bt
	goto m
S:
	ab = aE
	goto T
U:
	if ab != 0 {
		aM = ab
		C = c
		goto Y
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = e4
	goto V
W:
	ad = 0
	e6 = m.G1
	if e6 == 2 {
		goto bg
	}
	aF = ac
	aG = c
	A = 25644316
	bw = ad
	bx = ad
bh:
	fg = m.G1
	if fg == 2 {
		goto bi
	}
	aH = ad
bj:
	fn = m.G1
	if fn == 0 {
		goto bk
	}
	aJ = bw
	bz = ad
	ae = bx
bl:
	fq = m.G1
	if fq == 0 {
		goto bm
	}
	af = aF
bn:
	fs = m.G1
	bA = 0
	if base.B2i32(fs == bA)|base.B2i32(aH == bA) != 0 {
		goto bo
	}
bp:
	fu = m.G1
	if fu == 0 {
		goto bq
	}
	aK = af
br:
	fv = m.G1
	if fv == 0 {
		goto bs
	}
	aL = ae
bt:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aH == 1) != 0 {
		goto bu
	}
	bD = A
bv:
	fC = m.G1
	if fC == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fM = m.G1
	if fM == 1 {
		h = ac
		i = c
		j = p
		k = w
		l = 5
		goto a
	}
	bI = bH
	goto X
bg:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 20
	fa = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	fc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aF = fb
	aG = fc
	A = fd
	bw = ff
	bx = fe
	goto bh
o:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bG
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aJ
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	bH = 0
	goto n
bi:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aH = fm
	goto bj
bk:
	fo = m.G0
	aI = fo - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	by = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = by
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(A+60))))
	aJ = aI
	bz = base.B2i32(fp&2 == 0)
	ae = by
	goto bl
bm:
	if bz != 0 {
		aK = aF
		goto br
	}
	fr = *(*int32)(unsafe.Add(a, _consts[8]))
	af = fr
	goto bn
bo:
	bB = 0
	m.StepsLeft = b - 1
	Fn5041(m, af, 25300026, bB)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bE = af
		bF = ae
		bG = bB
		goto o
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	fw = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+12)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+328)))
	aL = fy
	goto bt
bu:
	m.StepsLeft = b - 1
	fA = Fn5615(m, aL, aK, 0, aG, A, 24)
	a = m.M
	b = m.StepsLeft
	bC = 1
	fB = m.G1
	if fB == bC {
		bE = aK
		bF = aL
		bG = bC
		goto o
	}
	bD = fA
	goto bv
bw:
	m.G0 = aJ + 16
	bH = bD
	goto n
Z:
	m.StepsLeft = b - 1
	fO = Fn5995(m, p, C, C)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = aM
		i = C
		j = p
		k = w
		l = 6
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return
ad:
	bN = 0
	fS = m.G1
	if fS == 2 {
		goto bx
	}
	aN = 25278834
	ag = bN
by:
	fZ = m.G1
	if fZ == 2 {
		goto bz
	}
	bP = bN
bA:
	f6 = m.G1
	if f6 == 0 {
		goto bB
	}
bC:
	f8 = m.G1
	bR = 0
	if base.B2i32(f8 == bR)|base.B2i32(bP == bR) != 0 {
		goto bD
	}
bE:
	ga = m.G1
	if ga == 0 {
		goto bF
	}
bG:
	gk = m.G1
	if gk == 1 {
		h = bJ
		i = bK
		j = bL
		k = bM
		l = 7
		goto a
	}
	goto ae
bx:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 8
	fW = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	fY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aN = fX
	ag = fY
	goto by
bH:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aN
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ag
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	goto bG
bz:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bP = f5
	goto bA
bB:
	f7 = m.G0
	bQ = f7 - 16
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = ag
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5069(m, aN, ag)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bH
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1275(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, I, J, K, L, N, i, O, P, Q, R, S, f, e, z, n int32
	var A, T, U, V, W, X, Y, Z, j, aa, ab, B, ac, w, h, ad int32
	var C, D, ae, af, g, ag, o, ah, ai, p, aj, x, ak, q, al, am int32
	var an, b, ao, y, ap, aq, ar, r, E, as, at, au, c, av, F, aw int32
	var ax, s, t, u, v, ay, az, aA, aB, aC, aD, k, aE, aF, aG int32
	var G, aH, aI, H, aJ, aK, aL int64
	l = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	f = l0
	e = l1
	z = l
	n = l
	A = l
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	j = l
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	w = z
	h = A
g:
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(j == C) != 0 {
		goto h
	}
	g = w
i:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
	p = n
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	q = p
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 2) != 0 {
		goto n
	}
	b = q
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	r = g
	E = h
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 3) != 0 {
		goto r
	}
	c = r
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = O
	e = S
	z = P
	n = Q
	A = R
	goto c
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	m.StepsLeft = d
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = Z
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	B = base.B2i32(ab&32512 == 17152)
	if B != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(f)+156))
		w = B
		h = ac
		goto g
	}
	m.StepsLeft = d
	return e
h:
	D = 1
	m.StepsLeft = d - 1
	ae = Fn5619(m, D, 16)
	a = m.M
	d = m.StepsLeft
	af = m.G1
	if af == D {
		s = w
		t = n
		u = h
		v = 0
		goto a
	}
	g = ae
	goto i
j:
	o = 1
	m.StepsLeft = d - 1
	ah = Fn5619(m, o, o)
	a = m.M
	d = m.StepsLeft
	ai = m.G1
	if ai == o {
		s = g
		t = n
		u = h
		v = o
		goto a
	}
	p = ah
	goto k
l:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	ak = *(*int32)(unsafe.Add(a, uint32(f)+204))
	q = ak
	goto m
n:
	m.StepsLeft = d - 1
	am = Fn7371(m, q, 64, 36, 4)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == 1 {
		s = g
		t = q
		u = h
		v = 2
		goto a
	}
	b = am
	goto o
p:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = G
	*(*int64)(unsafe.Add(a, uint32(b+12))) = G
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16384
	aH = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = y + 1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ap<<15
	ar = *(*int32)(unsafe.Add(a, uint32(f)+204))
	r = ar
	E = y
	goto q
r:
	m.StepsLeft = d - 1
	at = Fn7371(m, r, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = r
		t = b
		u = E
		v = 3
		goto a
	}
	c = at
	goto s
t:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = H
	*(*int64)(unsafe.Add(a, uint32(c+12))) = H
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	F = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw&32767 | ax<<15
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	aL = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aL
	m.StepsLeft = d
	return b
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, a3, q, al, am, O, a4, a5, u, an, ao, ap, P, aq, ar, y int32
	var r, D, a6, a7, o, as, c, f, a8, E, a9, F, ba, at, G, bb int32
	var Q, v, au, av, aw, ax, R, ay, az, aA, S, aB, aC, bc, z, aD int32
	var aE, aF, T, U, aG, aH, bd, V, be, w, A, i, j, g, k, W int32
	var X, Y, H, bf, aI, Z, aJ, bg, aK, aL, bh, aM, bi, aa, bj, aN int32
	var ab, aO, I, bk, aP, aQ, bl, x, d, J, ac, aR, bm, aS, bn, K int32
	var aT, bo, p, B, e, l, h, n, s, L, ad, t, bp, aU, ae, aV int32
	var bq, aW, aX, br, aY, bs, bt, aZ, bu, af, bv, N, a0, a1, bw, ag int32
	var a2, ah, ai, aj, C int32
	ak = 0
	a3 = m.G0
	q = a3 - 32
	m.G0 = q
	al = 25213036
	am = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if am == -2 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = am
	O = 1
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)))
	a5 = int32(*(*int16)(unsafe.Add(b, uint32(a4))))
	u = int32(*(*int16)(unsafe.Add(b, uint32(a5<<(uint(O)%32))+uint32(_consts[9]))))
	if u == -1250 {
		goto i
	}
	an = (0 - u) & (u >> 31)
	ao = 162
	ap = 16979 - u
	if ao <= ap {
		goto t
	}
	P = ap
u:
	if P <= an {
		goto i
	}
	aq = 0
	if aq < u {
		goto v
	}
	ar = aq
w:
	y = an
	r = ak
	D = ar << 1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 1 {
		o = r
		goto j
	}
	a6 = int32(*(*int16)(unsafe.Add(b, uint32(D)+uint32(_consts[10]))))
	if y != a6 {
		o = r
		goto j
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(D)+uint32(_consts[11]))))
	if a7 == 64666 {
		o = r
		goto j
	}
	if r == 4 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(q|4+r<<2))) = y
	o = r + 1
j:
	as = y + 1
	if as < P {
		y = as
		r = o
		D = D + 2
		goto x
	}
	switch o + 2 {
	case 0:
		C = o
		goto d
	default:
	case 2:
		goto i
	}
	switch o + 3 {
	case 0:
		C = -2
		goto d
	default:
		c = al
		f = o + 1
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	}
a:
	if c&3 == 0 {
		v = c
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == 0 {
		goto D
	}
	E = c + 1
	if E&3 == 0 {
		v = E
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a9 == 0 {
		z = E
		goto f
	}
	F = c + 2
	if F&3 == 0 {
		v = F
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ba == 0 {
		z = F
		goto f
	}
	at = 3
	G = c + at
	if G&at == 0 {
		v = G
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		z = G
		goto f
	}
	Q = c + 4
	if Q&3 != 0 {
		z = Q
		goto f
	}
	v = Q
e:
	au = v - 5
	av = v - 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 4
	ax = au + aw
	R = av + aw
	ay = *(*int32)(unsafe.Add(b, uint32(R)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = R
		goto E
	}
	aA = ax
	S = R
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 1
	aC = aA + aB
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bc != 0 {
		aA = aC
		S = S + aB
		goto F
	}
	z = aC
f:
	aD = z - c
G:
	aE = 1
	aF = aD - f<<(uint(aE)%32) + aE
	if f <= 0 {
		goto H
	}
	T = aF
	U = q
	aG = f
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = 0
	bd = *(*int32)(unsafe.Add(b, uint32(U)))
	V = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[12])))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if be != 34 {
		goto b
	}
	A = aH
	j = aH
	k = V
	w = A
	i = j
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = g + 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	switch X - 34 {
	case 0:
		goto J
	case 1, 2, 3, 4, 6, 7, 8, 9:
		aa = W
		goto k
	case 5:
		goto K
	case 10:
		goto b
	default:
	}
	if X == 92 {
		goto L
	}
	if X != 0 {
		aa = W
		goto k
	}
b:
	m.StepsLeft = a - 1
	bj = Fn12681(m, V)
	b = m.M
	a = m.StepsLeft
	aN = bj
M:
	ab = aN + T
	if T <= ab {
		goto N
	}
	C = -2
d:
	m.G0 = q + 32
	m.StepsLeft = a
	return C
s:
	c = al
	f = ak
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = -2
	c = 25203736
	f = O
	goto a
t:
	P = ao
	goto u
v:
	ar = u
	goto w
y:
	c = 25203736
	f = O
	goto a
C:
	c = 25202172
	f = 5
	goto a
B:
	c = 25202232
	f = 4
	goto a
A:
	c = 25202286
	f = 3
	goto a
z:
	c = 25203029
	f = 2
	goto a
D:
	aD = 0
	goto G
n:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bk < I {
		goto O
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = 0
	d = bl
	J = c
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ac)
	if ac != 37 {
		goto Q
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(J)+1)))
	if bm != 115 {
		goto o
	}
	if f <= x {
		goto o
	}
	aS = 2
	bn = *(*int32)(unsafe.Add(b, uint32(q+x<<(uint(aS)%32))))
	K = *(*int32)(unsafe.Add(b, uint32(bn<<(uint(aS)%32))+uint32(_consts[12])))
	aT = 0
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bo != 34 {
		goto c
	}
	B = aT
	l = aT
	n = K
	p = B
	e = l
	h = n
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = h + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	switch L - 34 {
	case 0:
		goto R
	case 1, 2, 3, 4, 6, 7, 8, 9:
		af = s
		goto l
	case 5:
		goto S
	case 10:
		goto c
	default:
	}
	if L == 92 {
		goto T
	}
	if L != 0 {
		af = s
		goto l
	}
c:
	if d != 0 {
		goto U
	}
	m.StepsLeft = a - 1
	bw = Fn12681(m, K)
	b = m.M
	a = m.StepsLeft
	ag = bw
p:
	ah = x + 1
	ai = ag
	aj = 2
q:
	x = ah
	d = d + ai
	J = aj + J
	goto P
H:
	I = aF
	goto n
J:
	aN = i
	goto M
k:
	j = i + 1
	k = aa
	i = j
	g = k
	goto g
L:
	aM = g + 2
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if bi != 92 {
		goto b
	}
	aa = aM
	goto k
K:
	if w == 0 {
		goto V
	}
	aI = g + 2
	Z = 0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = Z + 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(Z+aI))))
	if bg == 39 {
		Z = aJ
		goto W
	}
	if w == aJ {
		goto X
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if aK == 0 {
		goto b
	}
	if aK == 39 {
		goto b
	}
	aL = g + 3
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if bh != 39 {
		goto b
	}
	j = i + 3
	k = aL
	i = j
	g = k
	goto g
V:
	Y = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = Y + 1
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(Y+g+2))))
	if bf == 39 {
		Y = H
		goto Y
	}
	A = H
	j = H + i
	k = H + g
	w = A
	i = j
	g = k
	goto g
X:
	A = 0
	j = w + i
	k = w + g
	w = A
	i = j
	g = k
	goto g
N:
	aO = aG - 1
	if aO != 0 {
		T = ab
		U = U + 4
		aG = aO
		goto I
	}
	I = ab
	goto n
O:
	aP = I << 1
	if aP < I {
		goto Z
	}
	aQ = aP
aa:
	*(*int32)(unsafe.Add(b, uint32(l0))) = aQ
	C = -1
	goto d
Z:
	aQ = 2147483647
	goto aa
Q:
	aR = 1
	if ac != 0 {
		ah = x
		ai = aR
		aj = aR
		goto q
	}
	C = 0
	goto d
o:
	a2 = 1
	ah = x
	ai = a2
	aj = a2
	goto q
R:
	if d != 0 {
		goto ab
	}
ac:
	ag = e
	goto p
l:
	if d != 0 {
		goto ad
	}
ae:
	l = e + 1
	n = af
	e = l
	h = n
	goto h
T:
	aZ = h + 2
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if bu != 92 {
		goto c
	}
	af = aZ
	goto l
S:
	if p == 0 {
		goto af
	}
	aU = h + 2
	ae = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = ae + 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ae+aU))))
	if bq == 39 {
		ae = aV
		goto ag
	}
	if p == aV {
		goto ah
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if aW == 0 {
		goto c
	}
	if aW == 39 {
		goto c
	}
	aX = h + 3
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if br != 39 {
		goto c
	}
	if d != 0 {
		goto ai
	}
aj:
	l = e + 3
	n = aX
	e = l
	h = n
	goto h
af:
	ad = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = ad + 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ad+h+2))))
	if bp == 39 {
		ad = t
		goto ak
	}
	if d == 0 {
		goto m
	}
	if t == 0 {
		goto m
	}
	if t == 0 {
		goto m
	}
	base.MemoryCopy(m, d+e, s, t)
m:
	B = t
	l = t + e
	n = t + h
	p = B
	e = l
	h = n
	goto h
ah:
	if d == 0 {
		goto r
	}
	if p == 0 {
		goto r
	}
	base.MemoryCopy(m, d+e, s, p)
r:
	B = 0
	l = p + e
	n = p + h
	p = B
	e = l
	h = n
	goto h
ai:
	aY = d + e
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(s)+2)))
	*(*uint8)(unsafe.Add(b, uint32(aY)+2)) = uint8(bs)
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(s))))
	*(*uint16)(unsafe.Add(b, uint32(aY))) = uint16(bt)
	goto aj
ad:
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(L)
	goto ae
ab:
	bv = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(bv)
	goto ac
U:
	N = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(K+N))))
	*(*uint8)(unsafe.Add(b, uint32(d+N))) = uint8(a0)
	a1 = N + 1
	if a0 != 0 {
		N = a1
		goto al
	}
	ag = a1 - 1
	goto p
}
func Fn1579(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, z, ah, A int32
	var ai, B, p, br, bs, bt, bu, bv, bw, bx, q, by, aE, C, bz, bA int32
	var bB, bC, bD, D, bE, bF, bG, bH, e, i, r, aF, bI, bJ, bK, bL int32
	var bM, bN, bO, aj, bP, j, bQ, bR, aG, aH, aI, E, F, bS, ak, aJ int32
	var bT, aK, bU, bV, bW, aL, bX, aM, G, H, bY, bZ, al, b0, aN, b1 int32
	var b2, aO, aP, aQ, aR, b3, b4, b5, b6, b7, b8, I, b9, ca, cb, aS int32
	var cc, c, cd, aT, d, J, ce, cf, aU, aV, cg, k, K, f, ch, aW int32
	var ci, L, aX, am, an, cj, ao, ck, cl, cm, cn, co, ap, cp, cq, cr int32
	var N, aY, aq, cs, ct, cu, cv, cw, cx, cy, O, cz, cA, aZ, s, cB int32
	var a0, cC, cD, t, cE, P, cF, Q, cG, cH, cI, R, cJ, a1, cK, cL int32
	var S, cM, cN, cO, ar, cP, cQ, cR, as, at, au, cS, cT, cU, cV, cW int32
	var cX, av, cY, cZ, c0, a2, c1, c2, a3, c3, a4, a5, l, u, T, U int32
	var c4, a6, c5, a7, c6, a8, a9, V, W, X, n, v, c7, w, c8, x int32
	var c9, y, da, aw, ax, ay, az, Y, aA, db, dc, dd, ba, aB, Z, aC int32
	var de, bb, bc, bd, be, bf, df, dg, aD, dh, di, dj, aa, ab, ac, ad int32
	var ae, af, ag, dk, dl, dm, dn, do, dp, o, dq, dr, ds int32
	g = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	z = l0
	ah = g
	A = g
	ai = g
	B = g
	p = g
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	q = g
n:
	by = m.G1
	aE = 0
	if base.B2i32(by == aE)|base.B2i32(q == aE) != 0 {
		goto o
	}
	c = ai
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	d = z
	J = ah
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	k = J
	K = A
	f = B
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	am = K
	an = f
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
x:
	c2 = m.G1
	if c2 == 0 {
		goto y
	}
	a4 = d
	a5 = k
z:
	l = a4
	u = a5
	T = am
	U = an
b:
	c4 = m.G1
	if c4 == 0 {
		goto A
	}
	V = l
	W = u
	X = T
	n = U
	v = p
B:
	c7 = m.G1
	if c7 == 0 {
		goto C
	}
	az = V
	Y = W
	aA = X
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
	ba = Y
F:
	aB = az
	Z = ba
	aC = aA
e:
	de = m.G1
	if de == 0 {
		goto G
	}
	bb = aB
	bc = Z
	bd = aC
	be = n
	bf = v
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	aD = bb
J:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = bl
	ah = bp
	A = bq
	ai = bm
	B = bn
	p = bo
	goto l
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ag
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	m.StepsLeft = b
	return 0
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	q = bx
	goto n
o:
	C = 0
	bz = m.G1
	if bz == 2 {
		goto N
	}
	e = z
	i = 25743612
	r = C
	aF = C
O:
	bI = m.G1
	if bI == 2 {
		goto P
	}
	aj = C
Q:
	bP = m.G1
	if bP != 0 {
		goto R
	}
	j = base.B2i32(e == 0)
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	aI = C
	E = r
	F = j
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
W:
	bT = m.G1
	aK = 0
	if base.B2i32(bT == aK)|base.B2i32(aj == aK) != 0 {
		goto X
	}
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	G = E
	H = F
c:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	al = i
ad:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(aj == 1) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cc = m.G1
	if cc == 1 {
		aa = z
		ab = ah
		ac = A
		ad = ai
		ae = B
		af = p
		ag = 0
		goto a
	}
	c = aS
	goto p
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e = bE
	i = bF
	r = bH
	aF = bG
	goto O
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aR
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aP
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aS = 0
	goto f
P:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aj = bO
	goto Q
R:
	j = aF
	goto S
T:
	if j != 0 {
		G = r
		H = j
		goto c
	}
	if e&3 != 0 {
		G = r
		H = j
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR&31 != 12 {
		G = r
		H = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aH = aG & -2
	aI = aH
	E = aG
	F = aH
	goto U
V:
	ak = aI
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ak {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aJ != 0 {
		ak = aJ
		goto ah
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5081(m, F, i)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aO = i
		aP = E
		aQ = F
		aR = 0
		goto g
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aL = e + 20
	if E&1 != 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bX
aj:
	aS = aM
	goto f
ai:
	aM = aL
	goto aj
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bZ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5082(m, e, al)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b1 = m.G1
	if b1 == aN {
		aO = al
		aP = G
		aQ = H
		aR = aN
		goto g
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aT
	J = base.B2i32(aT == 2)
	goto r
s:
	if J != 0 {
		bb = d
		bc = J
		bd = A
		be = B
		bf = p
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cf & -2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = int32(uint32(aU)>>22) & 127
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	k = aU
	K = base.B2i32(aV == cg)
	f = aV
	goto t
u:
	if K != 0 {
		l = d
		u = k
		T = K
		U = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[14]))
	ci = base.B2i32(f == aW)
	if f == aW {
		l = d
		u = k
		T = ci
		U = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	aX = base.B2i32(f == L)
	if f == L {
		l = d
		u = k
		T = L
		U = aX
		goto b
	}
	am = L
	an = aX
	goto v
w:
	ao = 0
	ck = m.G1
	if ck == 2 {
		goto ak
	}
	N = d
	aY = ao
	aq = ao
al:
	cs = m.G1
	if cs == 2 {
		goto am
	}
	O = ao
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
	s = aY
ap:
	cB = m.G1
	a0 = 0
	if base.B2i32(cB == a0)|base.B2i32(O == a0) != 0 {
		goto aq
	}
	t = N
ar:
	cE = m.G1
	if cE != 0 {
		goto as
	}
	P = base.B2i32(t == -1)
at:
	cF = m.G1
	if cF == 0 {
		goto au
	}
	R = t
av:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(O == 1) != 0 {
		goto aw
	}
ax:
	cL = m.G1
	if cL == 0 {
		goto ay
	}
	S = R
h:
	cM = m.G1
	if cM == 0 {
		goto az
	}
	ar = S
aA:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 2) != 0 {
		goto aB
	}
aC:
	cR = m.G1
	if cR == 0 {
		goto aD
	}
i:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		aa = d
		ab = k
		ac = am
		ad = c
		ae = an
		af = p
		ag = a2
		goto a
	}
	goto x
ak:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ap)))
	cq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	N = cp
	aY = cr
	aq = cq
	goto al
d:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = au
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto i
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	O = cy
	goto an
ao:
	cA = m.G0
	aZ = cA - 16
	m.G0 = aZ
	s = aZ
	goto ap
aq:
	m.StepsLeft = b - 1
	cC = Fn4566(m, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		as = N
		at = aq
		au = 0
		goto d
	}
	t = cC
	goto ar
as:
	P = aq
	goto at
au:
	if P != 0 {
		cI = *(*int32)(unsafe.Add(a, _consts[8]))
		R = cI
		goto av
	}
	if 3 <= uint32(t) {
		goto aE
	}
aF:
	m.G0 = s + 16
	goto i
aE:
	m.StepsLeft = b - 1
	Q = Fn4573(m, t)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if cG != 1 {
		S = Q
		goto h
	}
	m.StepsLeft = b - 1
	cH = Fn4563(m, Q)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		S = Q
		goto h
	}
	goto aF
aw:
	m.StepsLeft = b - 1
	Fn5041(m, R, 25186911, 0)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cK = m.G1
	if cK == a1 {
		as = R
		at = P
		au = a1
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cN = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	cO = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5041(m, ar, 25205852, s)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		as = ar
		at = P
		au = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = a3
	a5 = c3
	goto z
A:
	a6 = l + 16
	if u&8192 != 0 {
		goto aG
	}
	a7 = a6
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = c6 - a8
	V = base.B2i32(a9 <= 0)
	W = 2
	X = a7
	n = a9
	v = a8
	goto B
aG:
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c5
	goto aH
C:
	if V != 0 {
		aB = V
		Z = W
		aC = X
		goto e
	}
	w = X + v
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = base.B2i32((c8-43)&253 == 0)
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(x+w))))
	if uint32(c9-58) < 4294967286 {
		aB = x
		Z = W
		aC = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if uint32(n) <= uint32(x) {
		ax = x
		ay = 1
		goto j
	}
	y = x
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(y+w))))
	if uint32(da-58) < 4294967286 {
		ax = y
		ay = y
		goto j
	}
	aw = y + 1
	if aw < n {
		y = aw
		goto aI
	}
	ax = aw
	ay = n
j:
	az = ax
	Y = ay
	aA = w
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn1601(m, c, 10, Y)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aa = az
		ab = Y
		ac = aA
		ad = c
		ae = n
		af = v
		ag = 2
		goto a
	}
	ba = dc
	goto F
G:
	m.StepsLeft = b
	return Z
I:
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = dg
	goto J
K:
	m.StepsLeft = b - 1
	Fn5041(m, aD, 25186588, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aa = aD
		ab = bc
		ac = bd
		ad = c
		ae = be
		af = bf
		ag = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1924(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cp, cq, cr, cs, ct, I, cu, cv, cw, cx, cy, T, aR, ai, aS int32
	var aj, cz, cA, cB, cC, cD, cE, cF, t, cG, cH, aT, cI, cJ, f, u int32
	var j, cK, aU, cL, cM, aV, U, h, cN, aW, cO, cP, i, cQ, n, V int32
	var cR, cS, ak, aX, aY, aZ, cT, al, cU, am, a0, a1, cV, cW, an, a2 int32
	var a3, a4, cX, cY, a5, y, v, z, ao, a6, a7, w, a8, a9, ba, bb int32
	var bc, cZ, W, J, g, c0, K, c1, L, c2, N, O, c3, bd, c4, X int32
	var c5, c6, c7, c8, be, c9, Y, da, db, dc, dd, bf, de, Z, df, dg int32
	var dh, di, bg, dj, aa, dk, dl, dm, dn, bh, bi, bj, bk, x, bl, bm int32
	var bn, bo, do, dp, dq, dr, ds, bp, c, d, e, dt, bq, du, br, dv int32
	var bs, dw, bt, dx, bu, dy, bv, dz, bw, dA, bx, dB, by, dC, bz, dD int32
	var bA, dE, bB, dF, bC, dG, bD, dH, bE, dI, bF, dJ, bG, dK, bH, dL int32
	var bI, dM, ap, aq, ab, ar, k, bJ, dN, p, o, dO, l, bK, dP, dQ int32
	var bL, dR, dS, bM, dT, dU, bN, dV, dW, bO, dX, dY, bP, dZ, d0, bQ int32
	var bR, d1, d2, bS, bT, as, ac, q, r, d3, d4, at, d5, bU, d6, au int32
	var d7, d8, av, d9, ea, aw, eb, ec, ax, ed, ee, ay, ef, eg, s, bV int32
	var bW, bX, eh, bY, az, bZ, ei, ej, ek, b0, ad, aA, aB, ae, el, aC int32
	var em, en, eo, ep, eq, A, er, es, et, eu, ev, ew, aD, aE, aF, af int32
	var b1, b2, ex, ey, ez, eA, eB, eC, eD, b3, eE, eF, aG, b4, aH, aI int32
	var eG, b5, eH, eI, b6, eJ, eK, eL, eM, eN, eO, eP, B, eQ, eR, eS int32
	var b7, b8, eT, b9, eU, aJ, ca, cb, ag, eV, eW, P, eX, eY, eZ, e0 int32
	var e1, e2, aK, e3, cc, aL, aM, e4, e5, ah, e6, e7, e8, cd, aN, ce int32
	var e9, aO, fa, fb, fc, fd, fe, cf, ff, fg, Q, cg, fh, fi, fj, fk int32
	var fl, fm, fn, aP, fo, fp, ch, R, ci, fq, fr, cj, fs, ft, fu, fv int32
	var aQ, fw, ck, fx, fy, cl, cm, fz, fA, fB, fC, fD, fE, cn, fF, fG int32
	var fH, fI, fJ, C, D, E, F, G, fK, fL, fM, fN, fO, fP, S, fQ int32
	var fR, fS int32
	var co int64
	H = 0
	cp = m.G1
	if cp == 2 {
		goto i
	}
	T = l0
	aR = H
	ai = H
	aS = H
	aj = H
j:
	cz = m.G1
	if cz == 2 {
		goto k
	}
	t = H
l:
	cG = m.G1
	if cG == 0 {
		goto m
	}
	f = T
	u = aR
	j = aS
n:
	cK = m.G1
	aU = 0
	if base.B2i32(cK == aU)|base.B2i32(t == aU) != 0 {
		goto o
	}
p:
	cM = m.G1
	if cM == 0 {
		goto q
	}
	U = ai
	h = aj
r:
	cN = m.G1
	if cN == 0 {
		goto s
	}
	aB = u
	ae = U
t:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	b9 = aB
v:
	eU = m.G1
	if eU == 0 {
		goto w
	}
	ca = b9
x:
	cb = ca
	ag = ae
y:
	eV = m.G1
	if eV == 0 {
		goto z
	}
	P = cb
A:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(t == 2) != 0 {
		goto B
	}
C:
	eZ = m.G1
	if eZ == 0 {
		goto D
	}
E:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
	aK = f
G:
	e3 = m.G1
	if e3 == 0 {
		goto H
	}
	cc = aK
	aL = P
	aM = ag
I:
	e4 = m.G1
	if e4 == 0 {
		goto J
	}
	ah = cc
K:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(t == 4) != 0 {
		goto L
	}
M:
	e8 = m.G1
	if e8 == 0 {
		goto N
	}
	cd = ah
	aN = aL
	ce = aM
O:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(t == 5) != 0 {
		goto P
	}
Q:
	fJ = m.G1
	if fJ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	T = cu
	aR = cy
	ai = cv
	aS = cw
	aj = cx
	goto j
b:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = G
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = C
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = F
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
k:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	t = cF
	goto l
m:
	cH = m.G0
	aT = cH - 32
	m.G0 = aT
	cI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	f = cJ
	u = cI
	j = aT
	goto n
o:
	m.StepsLeft = b - 1
	Fn1942(m, f)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		C = f
		D = u
		E = ai
		F = aj
		G = 0
		goto b
	}
	goto p
q:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = base.B2i32(aV <= 0)
	h = aV
	goto r
s:
	if U != 0 {
		cb = u
		ag = U
		goto y
	}
	aW = u + 16
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cO&32 != 0 {
		goto S
	}
	i = aW
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	n = 0
	if i == n {
		goto U
	}
	V = cQ ^ -1
	if 23 <= uint32(h) {
		goto V
	}
	ap = V
	aq = i
	ab = h
W:
	if 8 <= uint32(ab) {
		goto X
	}
	ac = ap
	q = aq
	r = ab
Y:
	if r == 0 {
		s = ac
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	d4 = *(*int32)(unsafe.Add(a, uint32((d3^ac)&255<<2)+uint32(_consts[17])))
	at = d4 ^ int32(uint32(ac)>>8)
	if r == 1 {
		s = at
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bU = 2
	d6 = *(*int32)(unsafe.Add(a, uint32((d5^at)&255<<(uint(bU)%32))+uint32(_consts[17])))
	au = d6 ^ int32(uint32(at)>>8)
	if r == bU {
		s = au
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	d8 = *(*int32)(unsafe.Add(a, uint32((d7^au)&255<<2)+uint32(_consts[17])))
	av = d8 ^ int32(uint32(au)>>8)
	if r == 3 {
		s = av
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ea = *(*int32)(unsafe.Add(a, uint32((d9^av)&255<<2)+uint32(_consts[17])))
	aw = ea ^ int32(uint32(av)>>8)
	if r == 4 {
		s = aw
		goto a
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	ec = *(*int32)(unsafe.Add(a, uint32((eb^aw)&255<<2)+uint32(_consts[17])))
	ax = ec ^ int32(uint32(aw)>>8)
	if r == 5 {
		s = ax
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	ee = *(*int32)(unsafe.Add(a, uint32((ed^ax)&255<<2)+uint32(_consts[17])))
	ay = ee ^ int32(uint32(ax)>>8)
	if r == 6 {
		s = ay
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	eg = *(*int32)(unsafe.Add(a, uint32((ef^ay)&255<<2)+uint32(_consts[17])))
	s = eg ^ int32(uint32(ay)>>8)
a:
	bV = s ^ -1
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = bV
	co = 0
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = co
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if bX&16 == bW {
		goto aa
	}
	b0 = bW
	ad = bX
ab:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b0
	aA = ad & 64
	if aA != 0 {
		cc = f
		aL = aA
		aM = ad
		goto I
	}
	aB = aA
	ae = ad
	goto t
S:
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	i = cP
	goto T
U:
	bV = 0
	goto Z
V:
	if i&3 == 0 {
		y = V
		v = i
		z = h
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cS = *(*int32)(unsafe.Add(a, uint32((cR^V)&255<<2)+uint32(_consts[17])))
	ak = cS ^ int32(uint32(V)>>8)
	aX = 1
	aY = i + aX
	aZ = h - aX
	if aZ == 0 {
		goto d
	}
	if aY&3 == 0 {
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	al = 2
	cU = *(*int32)(unsafe.Add(a, uint32((cT^ak)&255<<(uint(al)%32))+uint32(_consts[17])))
	am = cU ^ int32(uint32(ak)>>8)
	a0 = i + al
	a1 = h - al
	if a1 == 0 {
		goto e
	}
	if a0&3 == 0 {
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cW = *(*int32)(unsafe.Add(a, uint32((cV^am)&255<<2)+uint32(_consts[17])))
	an = cW ^ int32(uint32(am)>>8)
	a2 = 3
	a3 = i + a2
	a4 = h - a2
	if a4 == 0 {
		goto f
	}
	if a3&3 == 0 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	cY = *(*int32)(unsafe.Add(a, uint32((cX^an)&255<<2)+uint32(_consts[17])))
	a5 = 4
	y = cY ^ int32(uint32(an)>>8)
	v = i + a5
	z = h - a5
c:
	ao = base.I32_div_u_s(z, int32(20))
	a6 = ao - 1
	if a6 == 0 {
		goto ac
	}
	a7 = y
	w = v
	a8 = n
	a9 = n
	ba = n
	bb = n
	bc = a6
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	W = cZ ^ a7
	J = 22
	g = 1020
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(J)%32))&g)+uint32(_consts[18])))
	K = 14
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(K)%32))&g)+uint32(_consts[19])))
	L = 6
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(L)%32))&g)+uint32(_consts[20])))
	N = 255
	O = 2
	c3 = *(*int32)(unsafe.Add(a, uint32(W&N<<(uint(O)%32))+uint32(_consts[21])))
	bd = c0 ^ (c1 ^ (c2 ^ c3))
	c4 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	X = c4 ^ bb
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(J)%32))&g)+uint32(_consts[18])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(K)%32))&g)+uint32(_consts[19])))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(L)%32))&g)+uint32(_consts[20])))
	c8 = *(*int32)(unsafe.Add(a, uint32(X&N<<(uint(O)%32))+uint32(_consts[21])))
	be = c5 ^ (c6 ^ (c7 ^ c8))
	c9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	Y = c9 ^ ba
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(J)%32))&g)+uint32(_consts[18])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(K)%32))&g)+uint32(_consts[19])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(L)%32))&g)+uint32(_consts[20])))
	dd = *(*int32)(unsafe.Add(a, uint32(Y&N<<(uint(O)%32))+uint32(_consts[21])))
	bf = da ^ (db ^ (dc ^ dd))
	de = *(*int32)(unsafe.Add(a, uint32(w+8)))
	Z = de ^ a8
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(J)%32))&g)+uint32(_consts[18])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(K)%32))&g)+uint32(_consts[19])))
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(L)%32))&g)+uint32(_consts[20])))
	di = *(*int32)(unsafe.Add(a, uint32(Z&N<<(uint(O)%32))+uint32(_consts[21])))
	bg = df ^ (dg ^ (dh ^ di))
	dj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aa = dj ^ a9
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(J)%32))&g)+uint32(_consts[18])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(K)%32))&g)+uint32(_consts[19])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(L)%32))&g)+uint32(_consts[20])))
	dn = *(*int32)(unsafe.Add(a, uint32(aa&N<<(uint(O)%32))+uint32(_consts[21])))
	bh = dk ^ (dl ^ (dm ^ dn))
	bi = bc - 1
	if bi != 0 {
		a7 = bd
		w = w + 20
		a8 = bg
		a9 = bh
		ba = bf
		bb = be
		bc = bi
		goto ad
	}
	bj = 20
	bk = bd
	x = v + ao*bj - bj
	bl = bg
	bm = bh
	bn = bf
	bo = be
ae:
	do = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = ds ^ bk
	c = 8
	d = 255
	e = 2
	dt = *(*int32)(unsafe.Add(a, uint32(bp&d<<(uint(e)%32))+uint32(_consts[17])))
	bq = int32(uint32(bp)>>(uint(c)%32)) ^ dt
	du = *(*int32)(unsafe.Add(a, uint32(bq&d<<(uint(e)%32))+uint32(_consts[17])))
	br = int32(uint32(bq)>>(uint(c)%32)) ^ du
	dv = *(*int32)(unsafe.Add(a, uint32(br&d<<(uint(e)%32))+uint32(_consts[17])))
	bs = int32(uint32(br)>>(uint(c)%32)) ^ dv
	dw = *(*int32)(unsafe.Add(a, uint32(bs&d<<(uint(e)%32))+uint32(_consts[17])))
	bt = dr ^ (dw ^ bm) ^ int32(uint32(bs)>>(uint(c)%32))
	dx = *(*int32)(unsafe.Add(a, uint32(bt&d<<(uint(e)%32))+uint32(_consts[17])))
	bu = int32(uint32(bt)>>(uint(c)%32)) ^ dx
	dy = *(*int32)(unsafe.Add(a, uint32(bu&d<<(uint(e)%32))+uint32(_consts[17])))
	bv = int32(uint32(bu)>>(uint(c)%32)) ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(bv&d<<(uint(e)%32))+uint32(_consts[17])))
	bw = int32(uint32(bv)>>(uint(c)%32)) ^ dz
	dA = *(*int32)(unsafe.Add(a, uint32(bw&d<<(uint(e)%32))+uint32(_consts[17])))
	bx = dq ^ (dA ^ bl) ^ int32(uint32(bw)>>(uint(c)%32))
	dB = *(*int32)(unsafe.Add(a, uint32(bx&d<<(uint(e)%32))+uint32(_consts[17])))
	by = int32(uint32(bx)>>(uint(c)%32)) ^ dB
	dC = *(*int32)(unsafe.Add(a, uint32(by&d<<(uint(e)%32))+uint32(_consts[17])))
	bz = int32(uint32(by)>>(uint(c)%32)) ^ dC
	dD = *(*int32)(unsafe.Add(a, uint32(bz&d<<(uint(e)%32))+uint32(_consts[17])))
	bA = int32(uint32(bz)>>(uint(c)%32)) ^ dD
	dE = *(*int32)(unsafe.Add(a, uint32(bA&d<<(uint(e)%32))+uint32(_consts[17])))
	bB = dp ^ (dE ^ bn) ^ int32(uint32(bA)>>(uint(c)%32))
	dF = *(*int32)(unsafe.Add(a, uint32(bB&d<<(uint(e)%32))+uint32(_consts[17])))
	bC = int32(uint32(bB)>>(uint(c)%32)) ^ dF
	dG = *(*int32)(unsafe.Add(a, uint32(bC&d<<(uint(e)%32))+uint32(_consts[17])))
	bD = int32(uint32(bC)>>(uint(c)%32)) ^ dG
	dH = *(*int32)(unsafe.Add(a, uint32(bD&d<<(uint(e)%32))+uint32(_consts[17])))
	bE = int32(uint32(bD)>>(uint(c)%32)) ^ dH
	dI = *(*int32)(unsafe.Add(a, uint32(bE&d<<(uint(e)%32))+uint32(_consts[17])))
	bF = do ^ (dI ^ bo) ^ int32(uint32(bE)>>(uint(c)%32))
	dJ = *(*int32)(unsafe.Add(a, uint32(bF&d<<(uint(e)%32))+uint32(_consts[17])))
	bG = int32(uint32(bF)>>(uint(c)%32)) ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bG&d<<(uint(e)%32))+uint32(_consts[17])))
	bH = int32(uint32(bG)>>(uint(c)%32)) ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(bH&d<<(uint(e)%32))+uint32(_consts[17])))
	bI = int32(uint32(bH)>>(uint(c)%32)) ^ dL
	dM = *(*int32)(unsafe.Add(a, uint32(bI&d<<(uint(e)%32))+uint32(_consts[17])))
	ap = int32(uint32(bI)>>(uint(c)%32)) ^ dM
	aq = x + 20
	ab = z + ao*-20
	goto W
d:
	y = ak
	v = aY
	z = aZ
	goto c
e:
	y = am
	v = a0
	z = a1
	goto c
f:
	y = an
	v = a3
	z = a4
	goto c
ac:
	bk = y
	x = v
	bl = n
	bm = n
	bn = n
	bo = n
	goto ae
X:
	ar = ap
	k = aq
	bJ = ab
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	p = 255
	o = 2
	dO = *(*int32)(unsafe.Add(a, uint32((dN^ar)&p<<(uint(o)%32))+uint32(_consts[17])))
	l = 8
	bK = dO ^ int32(uint32(ar)>>(uint(l)%32))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	dQ = *(*int32)(unsafe.Add(a, uint32((dP^bK)&p<<(uint(o)%32))+uint32(_consts[17])))
	bL = int32(uint32(bK)>>(uint(l)%32)) ^ dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(k+o))))
	dS = *(*int32)(unsafe.Add(a, uint32((dR^bL)&p<<(uint(o)%32))+uint32(_consts[17])))
	bM = int32(uint32(bL)>>(uint(l)%32)) ^ dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	dU = *(*int32)(unsafe.Add(a, uint32((dT^bM)&p<<(uint(o)%32))+uint32(_consts[17])))
	bN = int32(uint32(bM)>>(uint(l)%32)) ^ dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	dW = *(*int32)(unsafe.Add(a, uint32((dV^bN)&p<<(uint(o)%32))+uint32(_consts[17])))
	bO = int32(uint32(bN)>>(uint(l)%32)) ^ dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	dY = *(*int32)(unsafe.Add(a, uint32((dX^bO)&p<<(uint(o)%32))+uint32(_consts[17])))
	bP = int32(uint32(bO)>>(uint(l)%32)) ^ dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	d0 = *(*int32)(unsafe.Add(a, uint32((dZ^bP)&p<<(uint(o)%32))+uint32(_consts[17])))
	bQ = int32(uint32(bP)>>(uint(l)%32)) ^ d0
	bR = 7
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bR))))
	d2 = *(*int32)(unsafe.Add(a, uint32((d1^bQ)&p<<(uint(o)%32))+uint32(_consts[17])))
	bS = int32(uint32(bQ)>>(uint(l)%32)) ^ d2
	bT = k + l
	as = bJ - l
	if uint32(bR) < uint32(as) {
		ar = bS
		k = bT
		bJ = as
		goto af
	}
	ac = bS
	q = bT
	r = as
	goto Y
aa:
	eh = m.G0
	bY = 16
	az = eh - bY
	m.G0 = az
	m.StepsLeft = b - 1
	bZ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bZ
	ei = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	ej = Fn10786(m, ei)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + bY
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = base.B2i32(base.B2i32(ej != 0) != 0)
	ad = ek
	goto ab
u:
	aC = 0
	em = m.G1
	if em == 2 {
		goto ag
	}
	aD = 1192
	aE = j
	aF = 1193
	af = j
	b1 = aC
	b2 = aC
ah:
	ex = m.G1
	if ex == 2 {
		goto ai
	}
	b3 = aC
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	aH = b1
	aI = b2
al:
	eG = m.G1
	b5 = 0
	if base.B2i32(eG == b5)|base.B2i32(b3 == b5) != 0 {
		goto am
	}
	b6 = af
an:
	eJ = m.G1
	if eJ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = 1
	eT = m.G1
	if eT == b8 {
		C = f
		D = aB
		E = ae
		F = h
		G = b8
		goto b
	}
	b9 = b7
	goto v
ag:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+4))
	et = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aD = er
	aE = es
	aF = et
	af = eu
	b1 = ew
	b2 = ev
	goto ah
ap:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aH
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	b7 = 0
	goto g
ai:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	b3 = eD
	goto aj
ak:
	eF = m.G0
	aG = eF - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	b4 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = b4
	aH = b4
	aI = aG
	goto al
am:
	m.StepsLeft = b - 1
	eH = Fn5258(m, aH, aD, aE, aF, af)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto ap
	}
	b6 = eH
	goto an
ao:
	m.G0 = aI + 16
	b7 = b6
	goto g
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aJ != 0 {
		cd = f
		aN = aJ
		ce = ae
		goto O
	}
	ca = aJ
	goto x
z:
	eW = *(*int32)(unsafe.Add(a, uint32(f)+128))
	P = eW
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		C = f
		D = P
		E = ag
		F = h
		G = 2
		goto b
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 2
	goto E
F:
	m.StepsLeft = b - 1
	e1 = Fn1891(m, f)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		C = f
		D = P
		E = ag
		F = h
		G = 3
		goto b
	}
	aK = e1
	goto G
H:
	m.G0 = j + 32
	m.StepsLeft = b
	return aK
J:
	e5 = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = e5
	goto K
L:
	m.StepsLeft = b - 1
	Fn5041(m, ah, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		C = ah
		D = aL
		E = aM
		F = h
		G = 4
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aO = 0
	fa = m.G1
	if fa == 2 {
		goto aq
	}
	Q = aN
	cg = aO
ar:
	fh = m.G1
	if fh == 2 {
		goto as
	}
	aP = aO
at:
	fo = m.G1
	if fo == 0 {
		goto au
	}
	R = cg
	ci = aO
av:
	fq = m.G1
	if fq == 0 {
		goto aw
	}
ax:
	fr = m.G1
	cj = 0
	if base.B2i32(fr == cj)|base.B2i32(aP == cj) != 0 {
		goto ay
	}
az:
	ft = m.G1
	if ft == 0 {
		goto aA
	}
aB:
	fu = m.G1
	if fu == 0 {
		goto aC
	}
	aQ = R
aD:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aP == 1) != 0 {
		goto aE
	}
aF:
	fy = m.G1
	if fy == 0 {
		goto aG
	}
aH:
	fI = m.G1
	if fI == 1 {
		C = cd
		D = aN
		E = ce
		F = h
		G = 5
		goto b
	}
	goto Q
aq:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cf)))
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	Q = ff
	cg = fg
	goto ar
h:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = cm
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = Q
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	goto aH
as:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aP = fn
	goto at
au:
	fp = m.G0
	ch = fp - 16
	m.G0 = ch
	R = ch
	ci = base.B2i32(4294967287 < uint32(Q-9))
	goto av
aw:
	if ci != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5071(m, 25295301, R)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cl = R
		cm = 0
		goto h
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	fv = Fn5225(m)
	a = m.M
	b = m.StepsLeft
	aQ = fv
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5250(m, aQ, Q)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fx = m.G1
	if fx == ck {
		cl = aQ
		cm = ck
		goto h
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2137(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, V, W, X, Y, z, Z, aa, A, B, ab, ac, ad, ae, af int32
	var ag, ah, c, ai, aj, ak, i, h, al, C, am, D, an, ao, u, ap int32
	var r, aq, E, ar, F, as, j, at, au, av, aw, ax, ay, az, aA, aB int32
	var k, aC, aD, aE, aF, aG, aH, aI, G, aJ, aK, H, aL, aM, aN, aO int32
	var aP, aQ, I, aR, aS, aT, aU, aV, aW, aX, aY, aZ, l, g, a0, J int32
	var a1, K, a2, a3, v, a4, s, a5, L, a6, a7, n, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, o, bh, bi, bj, bk, bl, bm, bn, N, bo, bp int32
	var O, bq, br, bs, bt, bu, bv, P, bw, bx, by, bz, bA, bB, bC, bD int32
	var p, bE, Q, bF, bG, bH, w, bI, x, bJ, bK, q, bL, R, bM, bN int32
	var bO, y, bP, S, bQ, d, e, f, bR, bS, bT, bU, bV, bW, T, bX int32
	var bY, bZ int32
	t = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	A = t
	B = t
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	c = t
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	i = A
	h = B
i:
	al = m.G1
	if i != 0 {
		goto j
	}
	C = 1
k:
	if C != 0 {
		goto l
	}
	r = i
m:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(c == 1) != 0 {
		goto n
	}
	j = r
o:
	at = m.G1
	if at == 0 {
		goto p
	}
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(c == 2) != 0 {
		goto r
	}
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	l = j
	g = h
u:
	a0 = m.G1
	if l != 0 {
		goto v
	}
	J = 1
w:
	if J != 0 {
		goto x
	}
	s = l
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
	n = s
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
C:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	p = n
G:
	bE = m.G1
	if p != 0 {
		goto H
	}
	Q = 1
I:
	if Q != 0 {
		goto J
	}
	x = p
K:
	bJ = m.G1
	if bJ == 0 {
		goto L
	}
	q = x
M:
	bL = m.G1
	if q != 0 {
		goto N
	}
	R = 1
O:
	if R != 0 {
		goto P
	}
	S = q
Q:
	bQ = m.G1
	if bQ == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = Z
	B = aa
	goto e
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = f
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = e
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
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
	c = ah
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, _consts[24]))
	i = ak
	h = aj
	goto i
j:
	C = al
	goto k
l:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(c == D) != 0 {
		goto T
	}
	u = i
U:
	ap = m.G1
	if ap == 0 {
		goto V
	}
W:
	r = u
	goto m
T:
	m.StepsLeft = b - 1
	an = Fn9951(m, 25172468, 3)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		d = i
		e = h
		f = 0
		goto a
	}
	u = an
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[24])) = u
	goto W
n:
	E = 0
	m.StepsLeft = b - 1
	ar = Fn10839(m, h, r, E, E)
	a = m.M
	b = m.StepsLeft
	F = 1
	as = m.G1
	if as == F {
		d = r
		e = h
		f = F
		goto a
	}
	j = ar
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[25])) = j
	goto q
r:
	av = m.G1
	if av == 2 {
		goto X
	}
	k = j
Y:
	aC = m.G1
	if aC == 2 {
		goto Z
	}
	G = 0
aa:
	aJ = m.G1
	if aJ == 0 {
		goto ab
	}
ac:
	aK = m.G1
	H = 0
	if base.B2i32(aK == H)|base.B2i32(G == H) != 0 {
		goto ad
	}
b:
	aW = m.G1
	if aW == 1 {
		d = j
		e = h
		f = 2
		goto a
	}
	goto s
X:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = aB
	goto Y
ae:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + I
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + I
	goto b
Z:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	G = aI
	goto aa
ab:
	if k == 0 {
		goto b
	}
	if k&3 != 0 {
		goto b
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11076(m, k)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto ae
	}
	goto b
t:
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	aZ = *(*int32)(unsafe.Add(a, _consts[26]))
	l = aZ
	g = aY
	goto u
v:
	J = a0
	goto w
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(c == 3) != 0 {
		goto af
	}
	v = l
ag:
	a4 = m.G1
	if a4 == 0 {
		goto ah
	}
ai:
	s = v
	goto y
af:
	K = 3
	m.StepsLeft = b - 1
	a2 = Fn9951(m, 25172468, K)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		d = l
		e = g
		f = K
		goto a
	}
	v = a2
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[26])) = v
	goto ai
z:
	L = 0
	m.StepsLeft = b - 1
	a6 = Fn10839(m, g, s, L, L)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		d = s
		e = g
		f = 4
		goto a
	}
	n = a6
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[27])) = n
	goto C
D:
	ba = m.G1
	if ba == 2 {
		goto aj
	}
	o = n
ak:
	bh = m.G1
	if bh == 2 {
		goto al
	}
	N = 0
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bp = m.G1
	O = 0
	if base.B2i32(bp == O)|base.B2i32(N == O) != 0 {
		goto ap
	}
c:
	bB = m.G1
	if bB == 1 {
		d = n
		e = g
		f = 5
		goto a
	}
	goto E
aj:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	o = bg
	goto ak
aq:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + P
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = o
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + P
	goto c
al:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	N = bn
	goto am
an:
	if o == 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11076(m, o)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aq
	}
	goto c
F:
	bD = *(*int32)(unsafe.Add(a, _consts[28]))
	p = bD
	goto G
H:
	Q = bE
	goto I
J:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(c == 6) != 0 {
		goto ar
	}
	w = p
as:
	bI = m.G1
	if bI == 0 {
		goto at
	}
au:
	x = w
	goto K
ar:
	m.StepsLeft = b - 1
	bG = Fn9951(m, 25199274, 10)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		d = p
		e = g
		f = 6
		goto a
	}
	w = bG
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[28])) = w
	goto au
L:
	*(*int32)(unsafe.Add(a, _consts[29])) = x
	bK = *(*int32)(unsafe.Add(a, _consts[30]))
	q = bK
	goto M
N:
	R = bL
	goto O
P:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(c == 7) != 0 {
		goto av
	}
	y = q
aw:
	bP = m.G1
	if bP == 0 {
		goto ax
	}
ay:
	S = y
	goto Q
av:
	m.StepsLeft = b - 1
	bN = Fn9951(m, 25279723, 17)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		d = q
		e = g
		f = 7
		goto a
	}
	y = bN
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[30])) = y
	goto ay
R:
	*(*int32)(unsafe.Add(a, _consts[31])) = S
	goto S
}
func Fn2356(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, W, X, Y, Z, h, aa, ab, ac, ad, ae, b, B, C, D int32
	var E, af, ag, ah, ai, aj, ak, al, e, am, F, G, H, v, an, I int32
	var J, w, d, o, p, ao, ap, aq, q, ar, K, as, at, L, au, av int32
	var N, r, aw, ax, f, ay, O, az, aA, s, aB, aC, aD, aE, aF, aG int32
	var P, Q, x, aH, aI, aJ, y, aK, aL, t, aM, aN, u, aO, aP, aQ int32
	var z, aR, aS, aT, aU, aV, R, S, T, U, aW, aX, A, aY, aZ, i int32
	var j, k, l, a0, a1, a2, a3, a4, a5, n, a6, a7, a8 int32
	_, _ = aS, aU
	g = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	B = g
	C = g
	D = g
	E = g
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	e = g
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	H = B
	v = C
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	w = H
	d = v
	o = D
	p = E
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	q = w
m:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(e == K) != 0 {
		goto n
	}
	L = q
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	N = L
q:
	r = N
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	f = o
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA != 0 {
		goto w
	}
	s = base.B2i32(d == 0)
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	x = s
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	y = x
c:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	t = y
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	u = t
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	z = d
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	S = u
K:
	T = S
	U = z
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	A = T
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
b:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = aa
	B = ae
	C = ab
	D = ac
	E = ad
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = p
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = c
	return
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = F - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = F
	v = G
	goto i
j:
	if v != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	w = J
	d = J
	o = base.B2i32(I == 0)
	p = I
	goto k
l:
	if o != 0 {
		r = w
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	q = aq
	goto m
n:
	m.StepsLeft = c - 1
	as = m.T0[q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		i = q
		j = d
		k = o
		l = 0
		goto a
	}
	L = as
	goto o
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	N = av
	goto q
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = ax
	goto t
u:
	m.StepsLeft = c - 1
	Fn2383(m, r, f)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		i = r
		j = d
		k = f
		l = O
		goto a
	}
	goto v
w:
	s = r
	goto x
y:
	if s != 0 {
		y = s
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(aC) <= uint32(b) {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aD) <= uint32(b) {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(aF)) {
		aG = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = aG
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
P:
	P = *(*int32)(unsafe.Add(a, uint32(d)+552))
	Q = base.B2i32(P == 0)
	if P == 0 {
		y = Q
		goto c
	}
	x = Q
	goto z
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
A:
	m.StepsLeft = c - 1
	Fn2247(m, d, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = x
		j = d
		k = f
		l = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = c
	return
D:
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	t = base.B2i32(aL == 0)
	goto E
F:
	if t != 0 {
		T = t
		U = d
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	u = aN
	goto G
H:
	m.StepsLeft = c - 1
	aP = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = u
		j = d
		k = f
		l = 3
		goto a
	}
	z = aP
	goto I
J:
	aS = 28480488
	aT = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aT - z
	aU = 28480524
	aV = *(*int32)(unsafe.Add(a, _consts[36]))
	R = aV - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = R
	S = R
	goto K
M:
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	A = aX
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = A
		j = U
		k = f
		l = 4
		goto a
	}
	goto b
	goto b
}
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, e, f, b, d int32
	var R, aM, aN, aO, aP, aQ, aR, aS, F, aT, aU, S, l, aV, T, aW int32
	var U, V, aX, aY, W, G, aZ, n, X, Y, a0, Z, aa, a1, a2, ab int32
	var H, a3, o, a4, a5, a6, a7, u, a8, v, a9, ac, w, ba, I, i int32
	var ad, ae, af, ag, J, ah, ai, aj, K, ak, al, bb, p, am, L, an int32
	var bc, x, g, y, bd, ao, be, bf, q, bg, ap, aq, ar, bh, as, at int32
	var r, z, A, B, bi, bj, N, O, C, s, D, bk, bl, au, bm, av int32
	var aw, ax, ay, az, aA, bn, bo, bp, bq, br, bs, j, bt, bu, bv int32
	var bw, k, t, E, P, aB int64
	Q = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	e = l0
	f = l1
	b = l2
	d = l3
	R = Q
	k = 0
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	F = Q
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	l = R
m:
	aV = m.G1
	if aV|l == 0 {
		goto n
	}
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	x = e
	g = d
	y = l
	t = k
p:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(F == ao) != 0 {
		goto q
	}
	q = x
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	as = b
	at = y
t:
	r = q
	z = as
	A = g
	B = at
	E = t
d:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	N = r
	O = f
	C = z
	s = A
	D = B
	P = E
e:
	bk = m.G1
	if base.B2i32(bk == 0)&base.B2i32(s == -12) != 0 {
		goto a
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(F == 1) != 0 {
		goto v
	}
a:
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aH
	f = aL
	b = aI
	d = aJ
	R = aK
	k = bw
	goto i
f:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aA
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = aB
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = c
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	F = aS
	goto k
l:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aU != 0 {
		goto w
	}
x:
	l = base.B2i32(0 <= d)
	goto m
w:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(S)
	goto x
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+83)))
	if aW != 0 {
		N = e
		O = f
		C = b
		s = d
		D = T
		P = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+104))
	V = f - U
	aX = base.I32_div_u_s(V, int32(20))
	if V < 0 {
		goto y
	}
	W = aX
z:
	G = U + W*20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aZ != 0 {
		goto A
	}
	o = G
B:
	if d == -3 {
		goto C
	}
	if b == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	if d != -12 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 1
	m.StepsLeft = c
	return
y:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+108))
	W = aY - 1
	goto z
A:
	n = G
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if a0 != 0 {
		N = e
		O = n
		C = b
		s = d
		D = Y
		P = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aa = n - Z
	a1 = base.I32_div_u_s(aa, int32(20))
	if aa < 0 {
		goto E
	}
	ab = a1
F:
	H = Z + ab*20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a3 != 0 {
		n = H
		goto D
	}
	o = H
	goto B
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ab = a2 - 1
	goto F
C:
	a4 = 253
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	m.StepsLeft = c
	return
o:
	if d == 0 {
		goto G
	}
	if b != 0 {
		L = d
		goto g
	}
	r = 0
	z = b
	A = d
	B = l
	E = k
	goto d
g:
	an = L + 1
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bc
	g = L
	y = an
	t = base.I64_extend_i32_u(an)
	goto p
H:
	if b&3 == 0 {
		i = b
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a7 == 0 {
		goto I
	}
	u = b + 1
	if u&3 == 0 {
		i = u
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		p = u
		goto c
	}
	v = b + 2
	if v&3 == 0 {
		i = v
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a9 == 0 {
		p = v
		goto c
	}
	ac = 3
	w = b + ac
	if w&ac == 0 {
		i = w
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 0 {
		p = w
		goto c
	}
	I = b + 4
	if I&3 != 0 {
		p = I
		goto c
	}
	i = I
b:
	ad = i - 5
	ae = i - 4
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = 4
	ag = ad + af
	J = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = J
		goto J
	}
	aj = ag
	K = J
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 1
	al = aj + ak
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb != 0 {
		aj = al
		K = K + ak
		goto K
	}
	p = al
c:
	am = p - b
L:
	L = am & 1073741823
	goto g
G:
	if b != 0 {
		goto H
	}
	r = 0
	z = b
	A = d
	B = l
	E = k
	goto d
I:
	am = 0
	goto L
q:
	m.StepsLeft = c - 1
	be = Fn2272(m, x, t)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		av = x
		aw = f
		ax = b
		ay = g
		az = y
		aB = t
		aA = 0
		goto f
	}
	q = be
	goto r
s:
	if q == 0 {
		goto M
	}
	ap = 0
	aq = base.B2i32(g == ap)
	if aq == ap {
		goto N
	}
O:
	ar = q + g
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bh)
	as = ar
	at = aq
	goto t
M:
	r = 0
	z = b
	A = g
	B = y
	E = t
	goto d
N:
	base.MemoryCopy(m, q, b, g)
	goto O
u:
	bj = 249
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	goto a
v:
	m.StepsLeft = c - 1
	Fn2491(m, D, s, C)
	a = m.M
	c = m.StepsLeft
	au = 1
	bm = m.G1
	if bm == au {
		av = N
		aw = O
		ax = C
		ay = s
		az = D
		aB = P
		aA = au
		goto f
	}
	goto a
	goto a
}
func Fn2577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, al, am, an, ao, ap, h, aq, ar, as, at, au, av, d, i, Y int32
	var Z, F, G, aw, ax, ay, az, aA, aB, aC, s, aD, aE, aa, t, H int32
	var aF, ab, ac, n, I, ad, aG, aH, aI, c, e, u, aJ, f, g, aK int32
	var aL, aM, aN, aO, ae, aP, aQ, aR, aS, v, w, x, aT, af, ag, aU int32
	var o, p, q, aV, ah, y, z, J, K, aW, aX, aY, A, B, C, aZ int32
	var L, a0, a1, j, a2, a3, N, a4, ai, aj, r, D, E, a5, a6, a7 int32
	var O, P, Q, a8, a9, R, S, T, U, V, W, X, ba, bb, bc, bd int32
	var be, bf, k, bg, bh, bi int32
	var ak, bj int64
	l = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	d = l0
	i = l1
	Y = l
	Z = l
	F = l
	G = l
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	s = l
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	t = Y
	H = Z
l:
	aF = m.G1
	if t != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
	y = t
	z = H
	J = F
	K = G
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	A = i
	B = y
	C = z
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	j = B
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	ai = A
	aj = C
v:
	r = ai
	D = j
	E = aj
a:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	O = d
	P = r
	Q = E
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aq
	i = av
	Y = ar
	Z = as
	F = at
	G = au
	goto h
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	s = aC
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aE == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	t = base.B2i32(aa == 0)
	H = aa
	goto l
m:
	ab = aF
	goto n
o:
	ac = t
	n = H
	I = F
	ad = G
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto A
	}
	c = ac
	e = n
	u = ad
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	v = c
	w = I
	x = u
D:
	aT = m.G1
	af = 0
	if base.B2i32(aT == af)|base.B2i32(s == af) != 0 {
		goto E
	}
F:
	o = v
	p = w
	q = x
d:
	aV = m.G1
	if e != 0 {
		goto G
	}
	ah = 1
H:
	if ah == 0 {
		ac = o
		n = e
		I = p
		ad = q
		goto z
	}
	y = o
	z = e
	J = p
	K = q
	goto p
A:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c = n
	e = aH
	u = base.B2i32(uint32(aI) <= uint32(i))
	goto B
C:
	if u != 0 {
		o = c
		p = I
		q = u
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK == c {
		goto I
	}
J:
	if e == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
f:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aN = aM&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aN)
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aO = base.B2i32(ak != 0)
	if ak != 0 {
		o = c
		p = f
		q = aO
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	aP = base.B2i32(ae == 0)
	if ae == 0 {
		o = c
		p = f
		q = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	v = aS
	w = aQ
	x = aR
	goto D
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	goto J
e:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	goto f
L:
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+41)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	if f == 0 {
		goto L
	}
	goto e
E:
	ag = 0
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, w, x, ag)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		R = d
		S = i
		T = v
		U = e
		V = w
		W = x
		X = ag
		goto c
	}
	goto F
G:
	ah = aV
	goto H
q:
	if i != 0 {
		r = i
		D = y
		E = z
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if bj != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(d)+52))
		aY = *(*int32)(unsafe.Add(a, _consts[38]))
		A = 0
		B = aX
		C = aY
		goto r
	}
	r = 0
	D = y
	E = z
	goto a
s:
	L = 1
	m.StepsLeft = b - 1
	a0 = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, B, L, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == L {
		R = d
		S = A
		T = B
		U = C
		V = J
		W = K
		X = L
		goto c
	}
	j = a0
	goto t
u:
	a3 = base.B2i32(j == 0)
	if j == 0 {
		r = A
		D = j
		E = a3
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if N != 0 {
		goto M
	}
N:
	ai = 1
	aj = N
	goto v
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryFill(m, a4, int32(0), N)
	goto N
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a7 = *(*int32)(unsafe.Add(a, _consts[39]))
	O = a7
	P = r + 1
	Q = a6
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, Q, P)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		R = O
		S = P
		T = D
		U = Q
		V = J
		W = K
		X = 2
		goto c
	}
	goto b
	goto b
}
func Fn2591(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, as, at, k int32
	var F, G, H, I, J, K, L, au, av, aw, ax, ay, az, aA, h, aB int32
	var aC, N, O, P, c, Q, w, x, aD, y, R, g, S, T, aE, aF int32
	var aG, aH, l, i, j, aI, U, aJ, aK, z, aL, n, aM, V, o, W int32
	var X, Y, Z, aN, aO, aP, A, B, C, aQ, aa, aR, ab, p, aS, aT int32
	var q, aU, aV, r, aW, aX, aY, D, aZ, a0, ac, a1, a2, ad, ae, af int32
	var ag, E, a3, a4, s, a5, a6, a7, a8, t, u, v, a9, ba, bb, bc int32
	var bd, be, f, bf, bg, bh int32
	_, _ = a0, a1
	d = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	k = l0
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	h = d
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	c = G
	Q = H
	w = I
	x = L
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	y = K
j:
	R = F
	g = Q
	S = w
	T = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = m.G1
	if aE == 0 {
		goto l
	}
	l = R
	i = S
	j = T
m:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	z = l
o:
	aL = m.G1
	if aL != 0 {
		goto p
	}
	n = base.B2i32(z == 0)
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = n
	C = j
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	ab = B
	p = C
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	q = ab
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	r = q
z:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	D = r
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	ae = D
	af = p
D:
	ag = ae
	E = af
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	s = ag
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
b:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 32
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	as = *(*int32)(unsafe.Add(a, uint32(e)+28))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = am
	F = at
	G = an
	H = ao
	I = ap
	J = aq
	K = ar
	L = as
	goto d
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = v
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
	m.StepsLeft = b
	return
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto f
g:
	aC = m.G0
	N = aC - 32
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+32))
	c = N
	Q = P
	w = base.B2i32(P == 0)
	x = O
	goto h
i:
	if w != 0 {
		goto b
	}
	y = c + 16
	goto j
l:
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	l = aH
	i = aG
	j = aF
	goto m
n:
	m.StepsLeft = b - 1
	aJ = m.T0[j].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		t = l
		u = j
		v = 0
		goto a
	}
	z = aJ
	goto o
p:
	n = z
	goto q
r:
	if n != 0 {
		ab = n
		p = j
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+32))
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	if W == 0 {
		goto M
	}
	Y = W
N:
	if uint32(o) <= 76 {
		goto O
	}
	Z = 0
P:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[43]))))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aP = Fn12565(m, aN+28445968, aO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if V != 0 {
		goto Q
	}
	A = 25404089
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25262295
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 43395
	B = A
	C = o
	goto s
M:
	X = 28745412
	*(*int32)(unsafe.Add(a, _consts[42])) = X
	Y = X
	goto N
O:
	Z = o
	goto P
Q:
	A = V
	goto R
t:
	m.StepsLeft = b - 1
	Fn2241(m, 4106, 25208382, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		t = B
		u = C
		v = aa
		goto a
	}
	goto u
w:
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	q = base.B2i32(aT == 0)
	goto x
y:
	if q != 0 {
		ag = q
		E = p
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, _consts[34]))
	r = aV
	goto z
A:
	m.StepsLeft = b - 1
	aX = m.T0[r].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		t = r
		u = p
		v = 2
		goto a
	}
	D = aX
	goto B
C:
	a0 = 28480488
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = ac - D
	a1 = 28480524
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = a2 - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = ad
	ae = ad
	af = ac
	goto D
F:
	a4 = *(*int32)(unsafe.Add(a, _consts[33]))
	s = a4
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		t = s
		u = E
		v = 3
		goto a
	}
	goto I
J:
	if i != 0 {
		R = s
		g = i
		S = i
		T = E
		goto k
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 0
	m.G0 = c + 32
	goto L
}
func Fn2676(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, H, I, J, K, L, g, N, O, P, Q, R, b, h, u, v int32
	var w, S, T, U, V, W, X, Y, n, Z, aa, x, y, ab, e, k int32
	var c, ac, ad, o, z, ae, af, ag, ah, ai, p, l, aj, A, ak, al int32
	var q, B, am, r, an, ao, ap, aq, ar, as, s, t, at, C, au, f int32
	var av, D, E, F, G, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	b = l0
	h = l1
	u = j
	v = j
	w = j
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = j
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	e = u
	k = v
	c = w
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	p = h
	l = k
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(n == A) != 0 {
		goto k
	}
l:
	al = m.G1
	if al == 0 {
		f = l
		goto a
	}
	q = p
	B = l
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	s = b
	t = B
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	f = t
a:
	av = m.G1
	if av == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b = N
	h = O
	u = R
	v = P
	w = Q
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto f
g:
	aa = m.G0
	x = aa - 32
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ab)
	e = y
	k = base.B2i32(uint32(h) < 10)
	c = x
	goto h
i:
	if k != 0 {
		q = h
		B = k
		goto m
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ad)
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(o)
	z = h - 10
	switch z {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1445
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1446
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 76214
	*(*int32)(unsafe.Add(a, uint32(c))) = 25227845
	p = z
	l = 11
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1445
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1446
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ah
	f = o
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1428
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1429
	ae = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = af
	f = o
	goto a
k:
	m.StepsLeft = d - 1
	Fn2241(m, 11, 25302986, c)
	a = m.M
	d = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		D = b
		E = p
		F = l
		G = 0
		goto b
	}
	goto l
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	an = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(an)
	switch q - 2 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1445
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1447
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 76238
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25227845
	s = c + 16
	t = 11
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1448
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1449
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ar
	f = r
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1445
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1447
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ap
	f = r
	goto a
p:
	m.StepsLeft = d - 1
	Fn2241(m, 11, 25302986, s)
	a = m.M
	d = m.StepsLeft
	C = 1
	au = m.G1
	if au == C {
		D = s
		E = q
		F = t
		G = C
		goto b
	}
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = d
	return f
}
func Fn2686(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, P, Q, R, S, T, h, U, V, W, X, Y, b, k, t, u int32
	var v, Z, aa, ab, ac, ad, ae, af, w, ag, n, x, ah, y, l, z int32
	var A, B, C, D, ai, f, E, aj, ak, F, G, H, al, am, I, J int32
	var an, K, L, ao, c, d, o, e, ap, N, aq, ar, p, q, as, O int32
	var at, au, r, s, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	j = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	b = l0
	k = l1
	t = j
	u = j
	v = j
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	w = j
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	c = k
	d = t
	o = u
	e = v
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	p = b
	q = o
i:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(w == O) != 0 {
		goto j
	}
a:
	au = m.G1
	if au == 0 {
		goto k
	}
l:
	m.StepsLeft = g
	return
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = U
	k = V
	t = W
	u = X
	v = Y
	goto c
m:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = g
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	w = af
	goto e
f:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(n)
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = 16711935
	z = 8
	A = 24
	B = base.I32_rotr(y&l, z) | base.I32_rotr(y, A)&l + n
	C = base.I32_rotr(B&l, z) | base.I32_rotr(B, A)&l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	D = 3007000
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + n
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = ak + E + 6014000
	G = E + aj + F + D
	H = F + G
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = am + G + H
	J = H + al + I
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = J + (an + I)
	L = J + C + K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L + (k + K)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aJ
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	c = b + 52
	d = f
	o = base.B2i32(ao == 2)
	e = ah
	goto g
h:
	if o != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+60))
	p = N
	q = ar
	goto i
j:
	m.StepsLeft = g - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	g = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto m
	}
	goto a
k:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = r
	s = -1
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = s
	goto l
}
func Fn2702(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, S, T, U, V, W, h, X, Y, Z, aa, ab, e, D, E, F int32
	var G, ac, ad, ae, af, ag, ah, ai, i, aj, ak, H, al, am, an, I int32
	var ao, l, d, f, n, ap, J, aq, ar, z, as, o, at, p, q, au int32
	var K, av, aw, b, L, ax, N, A, ay, B, O, j, az, aA, P, Q int32
	var aB, C, r, aC, s, aD, aE, aF, t, aG, aH, aI, aJ, aK, aL, aM int32
	var R, u, aN, v, w, x, y, aO, aP, aQ, aR, aS, aT, k, aU, aV int32
	var aW int32
	g = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	e = l0
	D = g
	E = g
	F = g
	G = g
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	i = g
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	l = D
	d = E
	f = F
	n = G
h:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(i == J) != 0 {
		goto i
	}
	z = l
j:
	as = m.G1
	if as != 0 {
		goto k
	}
	o = base.B2i32(z == 0)
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	p = e
	q = o
n:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		u = q
		goto b
	}
	b = p
	L = q
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	C = L
	r = f
s:
	aC = m.G1
	if aC == 0 {
		goto t
	}
	s = C
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	aF = m.G1
	if aF == 0 {
		u = s
		goto b
	}
	t = s
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	R = t
B:
	u = R
b:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = X
	D = ab
	E = Y
	F = Z
	G = aa
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = y
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ai
	goto f
g:
	ak = m.G0
	H = ak - 32
	m.G0 = H
	al = *(*int32)(unsafe.Add(a, uint32(e)+52))
	am = *(*int32)(unsafe.Add(a, uint32(e)+56))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	I = am + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	l = ao
	d = H
	f = I
	n = al
	goto h
i:
	m.StepsLeft = c - 1
	aq = Fn2676(m, e, l)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		v = e
		w = l
		x = f
		y = 0
		goto a
	}
	z = aq
	goto j
k:
	o = z
	goto l
m:
	if o != 0 {
		b = e
		L = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 76398
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25227845
	p = d + 16
	q = 11
	goto n
o:
	m.StepsLeft = c - 1
	Fn2241(m, 11, 25302986, p)
	a = m.M
	c = m.StepsLeft
	K = 1
	av = m.G1
	if av == K {
		v = p
		w = q
		x = f
		y = K
		goto a
	}
	goto p
r:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(N)
	A = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ay = A - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(ay)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B + O
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + A
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B + f + j
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aA = az + B + j
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(aA)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+3)))
	Q = P<<(uint(j)%32) | int32(uint32(P)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(Q)
	aB = base.I32_div_u_s(A-j, int32(6))
	C = N
	r = base.B2i32(uint32(Q&65535) <= uint32(aB))
	goto s
t:
	if r != 0 {
		t = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 76412
	*(*int32)(unsafe.Add(a, uint32(d))) = 25227845
	s = 11
	goto u
v:
	m.StepsLeft = c - 1
	Fn2241(m, 11, 25302986, d)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = b
		w = s
		x = r
		y = 2
		goto a
	}
	goto w
y:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+34)))
	if aJ&32 == 0 {
		u = t
		goto b
	}
	goto z
A:
	m.StepsLeft = c - 1
	aL = Fn2704(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		v = b
		w = t
		x = r
		y = 3
		goto a
	}
	R = aL
	goto B
C:
	m.G0 = d + 32
	m.StepsLeft = c
	return u
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var b, j, h, i, w, x, y, z, A, ae, af, ag, ah, ai, aj, ak int32
	var q, al, am, B, an, r, f, ao, ap, C, aq, s, ar, as, D, t int32
	var k, l, u, at, au, E, av, aw, ax, ay, az, n, o, aA, aB, F int32
	var aC, v, aD, aE, G, H, p, I, aF, aG, J, aH, aI, aJ, aK, aL int32
	var aM, aN, K, L, aO, aP, aQ, aR, N, O, P, aS, aT, aU, aV, aW int32
	var aX, d, aY, aZ, a0 int32
	g = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	b = l0
	j = l1
	h = l2
	i = l3
	w = g
	x = g
	y = g
	z = g
	A = g
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = g
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	r = x
	f = z
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	t = w
	k = r
	l = y
	u = A
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(q == E) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	n = l
	o = u
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	v = h
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
a:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	m.StepsLeft = e
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b = V
	j = W
	h = X
	i = Y
	w = ad
	x = Z
	y = aa
	z = ab
	A = ac
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 36
	m.StepsLeft = e
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = ak
	goto f
g:
	am = m.G0
	B = am - 16
	m.G0 = B
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	r = an
	f = B
	goto h
i:
	if r != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = aq + j<<1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	D = ar<<8 | as
	t = D
	k = s
	l = base.B2i32(uint32(D+h) <= uint32(C))
	u = C
	goto j
k:
	if l != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 81462
	*(*int32)(unsafe.Add(a, uint32(f))) = 25227845
	goto l
m:
	m.StepsLeft = e - 1
	Fn2241(m, 11, 25302986, f)
	a = m.M
	e = m.StepsLeft
	av = m.G1
	if av == 1 {
		N = l
		O = u
		P = 0
		goto b
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = 11
	goto a
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	n = az
	o = ay
	goto r
s:
	m.StepsLeft = e - 1
	aB = Fn2845(m, b, t, h)
	a = m.M
	e = m.StepsLeft
	F = 1
	aC = m.G1
	if aC == F {
		N = n
		O = o
		P = F
		goto b
	}
	v = aB
	goto t
u:
	if v != 0 {
		goto x
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	G = aE - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(G)
	H = G & 65535
	if H == 0 {
		goto y
	}
	K = (H - j) << 1
	if K != 0 {
		goto z
	}
A:
	L = n + o
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(L)+3)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + 2
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	goto a
y:
	p = n + o
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(p)+1)) = I
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	J = 8
	aH = int32(uint32(aG) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL - (aM + aN) - J
	goto a
z:
	base.MemoryCopy(m, k, k+2, K)
	goto A
v:
	m.G0 = f + 16
	goto w
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, bv, k, ai, A, B, C, aj, ak, p, al, am, an, ao, D, ap int32
	var aq, ar, as, E, bw, q, F, bx, r, at, au, s, by, av, bz, f int32
	var l, bA, bB, aw, i, t, bC, bD, bE, e, ax, u, ay, bF, az, aA int32
	var G, bG, aB, aC, H, bH, aD, I, bI, aE, aF, J, bJ, aG, aH, K int32
	var bK, aI, L, bL, aJ, aK, aL, N, bM, aM, g, h, bN, bO, n, bP int32
	var O, v, aN, P, aO, d, Q, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var bQ, aY, aZ, w, a0, a1, a2, a3, a4, a5, R, a6, a7, S, bR, bS int32
	var bT, T, U, V, W, bU, a8, a9, X, ba, bb, bc int32
	var bd, j, Y, be, x, Z, bf, aa, bg, ab, o, y, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, c, br, ac, ad, bs, ae, bt, z, af, bu int64
	var ag int64
	ah = 0
	bv = m.G0
	k = bv - 16
	m.G0 = k
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ai == ah {
		s = l0
		goto e
	}
	A = l0
	B = ai
	C = ah
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((B-48)&255) {
		q = A
		F = 0
		goto f
	}
	aj = A
	ak = B
	bd = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = bd*10 + base.I64_extend_i32_u(ak)&255 - 48
	p = aj + 1
	al = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32((al-48)&255) < 10 {
		aj = p
		ak = al
		bd = j
		goto l
	}
	if 8 <= uint64(j) {
		goto m
	}
	if uint64(j) < 2 {
		q = p
		F = 0
		goto f
	}
	ar = 40
	aa = j
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = aa << 1
	as = ar - 10
	if uint64(aa) < 4 {
		ar = as
		aa = bg
		goto n
	}
	E = as
	ab = bg
g:
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(ab)&7<<1)+uint32(_consts[44]))))
	q = p
	F = E + bw - 10
f:
	*(*uint16)(unsafe.Add(b, uint32(l2+C<<1))) = uint16(F)
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = q + base.B2i32(bx == 32)
	at = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if at == 0 {
		s = r
		goto e
	}
	au = C + 1
	if uint32(au) < uint32(l1) {
		A = r
		B = at
		C = au
		goto k
	}
	s = r
e:
	by = int32(*(*uint16)(unsafe.Add(b, uint32(l3)+55)))
	av = by & -69
	*(*uint16)(unsafe.Add(b, uint32(l3)+55)) = uint16(av)
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if bz != 0 {
		goto o
	}
h:
	m.G0 = k + 16
	m.StepsLeft = a
	return
m:
	am = 40
	if 256 <= uint64(j) {
		goto p
	}
	D = am
	x = j
q:
	if uint64(x) < 16 {
		E = D
		ab = x
		goto g
	}
	ap = D
	Z = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int64(uint64(Z) >> 1)
	aq = ap + 10
	if 31 < uint64(Z) {
		ap = aq
		Z = bf
		goto r
	}
	E = aq
	ab = bf
	goto g
p:
	an = am
	Y = j
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int64(uint64(Y) >> 4)
	ao = an + 40
	if 4095 < uint64(Y) {
		an = ao
		Y = be
		goto s
	}
	D = ao
	x = be
	goto q
o:
	f = s
	l = av
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bA = Fn2504(m, 25348919, f, 27706992, 91)
	b = m.M
	a = m.StepsLeft
	if bA != 0 {
		goto u
	}
	T = l | 4
v:
	*(*uint16)(unsafe.Add(b, uint32(l3)+55)) = uint16(T)
	U = T
i:
	V = f
	W = f - 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	a8 = 32
	if bU|a8 == a8 {
		goto x
	}
	bb = 1
	V = V + bb
	W = W + bb
	goto w
u:
	m.StepsLeft = a - 1
	bB = Fn2504(m, 25348930, f, 27706992, 91)
	b = m.M
	a = m.StepsLeft
	if bB == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	bT = Fn2504(m, 25348901, f, 27706992, 91)
	b = m.M
	a = m.StepsLeft
	if bT != 0 {
		U = l
		goto i
	}
	T = l | 64
	goto v
y:
	aw = 0
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = aw
	i = f + 3
	o = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t == 45 {
		goto z
	}
	switch t - 43 {
	case 0:
		goto A
	default:
		O = i
		v = t
		bh = o
	case 5:
		goto B
	}
C:
	if uint32((v-58)&255) < 246 {
		goto c
	}
	if v&255 == 48 {
		goto D
	}
	d = O
	Q = v
E:
	if 10 <= uint32((Q-48)&255) {
		c = o
		goto a
	}
	bi = base.I64_extend_i32_u(Q) & 15
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 9 < uint32((aP-48)&255) {
		c = bi
		goto a
	}
	bj = bi*10 + base.I64_extend_i32_u(aP)&15
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if 9 < uint32((aQ-48)&255) {
		c = bj
		goto a
	}
	bk = bj*10 + base.I64_extend_i32_u(aQ)&15
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if 9 < uint32((aR-48)&255) {
		c = bk
		goto a
	}
	bl = bk*10 + base.I64_extend_i32_u(aR)&15
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if 9 < uint32((aS-48)&255) {
		c = bl
		goto a
	}
	bm = bl*10 + base.I64_extend_i32_u(aS)&15
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	if 9 < uint32((aT-48)&255) {
		c = bm
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(aT)&15
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	if 9 < uint32((aU-48)&255) {
		c = bn
		goto a
	}
	bo = bn*10 + base.I64_extend_i32_u(aU)&15
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	if 9 < uint32((aV-48)&255) {
		c = bo
		goto a
	}
	bp = bo*10 + base.I64_extend_i32_u(aV)&15
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if 9 < uint32((aW-48)&255) {
		c = bp
		goto a
	}
	bq = bp*10 + base.I64_extend_i32_u(aW)&15
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if 9 < uint32((aX-48)&255) {
		c = bq
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+10)))
	if uint32((bQ-48)&255) < 10 {
		goto c
	}
	c = bq*10 + base.I64_extend_i32_u(aX)&15
a:
	if 2147483647 < c+bh {
		goto c
	}
	if t == 45 {
		goto F
	}
	br = c
G:
	aY = base.I32_wrap_i64(br)
H:
	*(*int32)(unsafe.Add(b, uint32(k+12))) = aY
c:
	aZ = 2
	w = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if w <= aZ {
		goto I
	}
	a0 = w
J:
	ac = base.I64_extend_i32_u(a0)
	if w <= 7 {
		goto K
	}
	a3 = 40
	if 256 <= uint32(w) {
		goto L
	}
	R = a3
	z = ac
M:
	if uint64(z) < 16 {
		S = R
		ag = z
		goto j
	}
	a6 = R
	af = z
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int64(uint64(af) >> 1)
	a7 = a6 + 10
	if 31 < uint64(af) {
		a6 = a7
		af = bu
		goto N
	}
	S = a7
	ag = bu
j:
	bR = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(ag)&7<<1)+uint32(_consts[44]))))
	bS = S + bR - 10
	*(*uint16)(unsafe.Add(b, uint32(l3)+48)) = uint16(bS)
	U = l
	goto i
d:
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	O = n
	v = bP
	bh = y
	goto C
z:
	n = f + 4
	y = -1
	goto d
A:
	n = f + 4
	y = o
	goto d
B:
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bC|32 != 120 {
		n = i
		y = o
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+uint32(_consts[45]))))
	if bE&8 == 0 {
		n = i
		y = o
		goto d
	}
	e = i
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = e + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e+2))))
	if u == 48 {
		e = ax
		goto O
	}
	ay = 0
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[45]))))
	if bF&8 == ay {
		g = ay
		h = aw
		goto b
	}
	az = 1
	aA = (int32(uint32(base.I32_extend8_s(u<<(uint(az)%32)))>>7)&9 + u) & 15
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[45]))))
	if bG&8 == 0 {
		g = aA
		h = az
		goto b
	}
	aB = 4
	aC = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | aA<<(uint(aB)%32)
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e+aB))))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[45]))))
	if bH&8 == 0 {
		goto P
	}
	aD = (int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15 | aC<<4
	I = int32(*(*uint8)(unsafe.Add(b, uint32(e+5))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[45]))))
	if bI&8 == 0 {
		g = aD
		h = 3
		goto b
	}
	aE = 4
	aF = (int32(uint32(base.I32_extend8_s(I<<1))>>7)&9+I)&15 | aD<<(uint(aE)%32)
	J = int32(*(*uint8)(unsafe.Add(b, uint32(e+6))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(J)+uint32(_consts[45]))))
	if bJ&8 == 0 {
		g = aF
		h = aE
		goto b
	}
	aG = 7
	aH = (int32(uint32(base.I32_extend8_s(J<<1))>>(uint(aG)%32))&9+J)&15 | aF<<4
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e+aG))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[45]))))
	if bK&8 == 0 {
		goto Q
	}
	aI = (int32(uint32(base.I32_extend8_s(K<<1))>>7)&9+K)&15 | aH<<4
	bc = 8
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e+bc))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[45]))))
	if bL&bc == 0 {
		g = aI
		h = 6
		goto b
	}
	aJ = 7
	aK = 9
	aL = (int32(uint32(base.I32_extend8_s(L<<1))>>(uint(aJ)%32))&aK+L)&15 | aI<<4
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e+aK))))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[45]))))
	if bM&8 == 0 {
		g = aL
		h = aJ
		goto b
	}
	aM = aL << 4
	if aM < 0 {
		goto c
	}
	g = aM | (int32(uint32(base.I32_extend8_s(N<<1))>>7)&9+N)&15
	h = 8
b:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(ax+h+1))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(bN)+uint32(_consts[45]))))
	if bO&8 == 0 {
		aY = g
		goto H
	}
	goto c
P:
	g = aC
	h = 2
	goto b
Q:
	g = aH
	h = 5
	goto b
D:
	aN = O
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = aN + 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if aO == 48 {
		aN = P
		goto R
	}
	d = P
	Q = aO
	goto E
F:
	br = 0 - c
	goto G
I:
	a0 = aZ
	goto J
K:
	a1 = 40
	ad = ac
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = ad << 1
	a2 = a1 - 10
	if uint64(ad) < 4 {
		a1 = a2
		ad = bs
		goto S
	}
	S = a2
	ag = bs
	goto j
L:
	a4 = a3
	ae = ac
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int64(uint64(ae) >> 4)
	a5 = a4 + 40
	if 4095 < uint64(ae) {
		a4 = a5
		ae = bt
		goto T
	}
	R = a5
	z = bt
	goto M
x:
	a9 = W
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if ba == 32 {
		a9 = X
		goto U
	}
	if ba != 0 {
		f = X
		l = U
		goto t
	}
	goto h
	goto h
}
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var g, s, l, V, E, W, X, F, G, aF, aG, aH, aI, aJ, aK, aL int32
	var t, aM, aN, Y, aO, u, h, aP, Z, aa, ab, ac, ad, ae, p, i int32
	var n, af, aQ, H, aR, aS, aT, I, J, ag, d, aU, aV, v, aW, ah int32
	var j, aX, aY, o, aZ, K, ai, aj, ak, a0, al, L, am, w, an, ao int32
	var q, a1, ap, a2, aq, a3, x, y, k, z, a4, a5, a6, A, B, r int32
	var C, D, a7, a8, N, a9, ba, bb, O, P, Q, R, S, T, U, bc int32
	var bd, be, bf, bg, bh, e, bi, bj, bk int32
	f = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	g = l0
	s = l1
	l = l2
	V = f
	E = f
	W = f
	X = f
	F = f
	G = f
d:
	aF = m.G1
	if aF == 2 {
		goto e
	}
	t = f
f:
	aM = m.G1
	if aM == 0 {
		goto g
	}
	u = V
	h = X
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	aa = E
	ab = W
	ac = F
j:
	ad = u
	ae = f
	p = aa
	i = ab
	n = ac
	af = G
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	J = ad
	ag = ae
	d = af
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	v = J
o:
	aW = m.G1
	ah = 0
	if base.B2i32(aW == ah)|base.B2i32(t == ah) != 0 {
		goto p
	}
	o = v
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	q = o
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
w:
	x = q
	y = p
	k = i
	z = n
x:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
z:
	A = x
	B = y
	r = k
	C = z
	D = d
a:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	N = g
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 2) != 0 {
		goto C
	}
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = aw
	s = ax
	l = ay
	V = az
	E = aE
	W = aA
	X = aB
	F = aC
	G = aD
	goto d
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = U
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 36
	m.StepsLeft = b
	return 0
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto f
g:
	aN = m.G0
	Y = aN - 16
	m.G0 = Y
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(0 < aO)
	h = Y
	goto h
i:
	if u != 0 {
		Z = 0
		aa = Z
		ab = Z
		ac = l + 8
		goto j
	}
	A = u
	B = E
	r = 0
	C = F
	D = G
	goto a
l:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR == 177 {
		goto F
	}
	I = 1
G:
	J = I
	ag = base.B2i32(s != I)
	d = H
	goto m
F:
	aS = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = aT
	goto G
n:
	if ag != 0 {
		q = J
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = aV
	goto o
p:
	j = 0
	m.StepsLeft = b - 1
	aX = Fn2978(m, g, v, j, j, j, j, j, 512, j)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		O = g
		P = v
		Q = p
		R = i
		S = n
		T = d
		U = j
		goto b
	}
	o = aX
	goto q
r:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ai = base.B2i32(o == K)
	if ai == K {
		goto H
	}
	al = ai
	L = i
I:
	am = n + 16
	w = p + 1
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = base.B2i32(w < an)
	if w < an {
		ad = ao
		ae = al
		p = w
		i = L
		n = am
		af = d
		goto k
	}
	x = ao
	y = w
	k = L
	z = am
	goto x
H:
	aj = 0
	ak = base.B2i32(i == aj)
	if ak == aj {
		goto J
	}
K:
	al = ak
	L = o
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = i
	a0 = 136
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a0)
	goto K
t:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if 1 < q {
		goto L
	}
	ap = 25404089
M:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	goto u
L:
	ap = 25209206
	goto M
v:
	m.StepsLeft = b - 1
	Fn2316(m, g, 25295927, h)
	a = m.M
	b = m.StepsLeft
	aq = 1
	a3 = m.G1
	if a3 == aq {
		O = g
		P = q
		Q = p
		R = i
		S = n
		T = d
		U = aq
		goto b
	}
	goto w
y:
	if k == 0 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if a5 == 0 {
		A = x
		B = y
		r = k
		C = z
		D = d
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6 | 1024
	goto z
N:
	A = x
	B = y
	r = 0
	C = z
	D = d
	goto a
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	N = a8
	goto B
C:
	m.StepsLeft = b - 1
	Fn2493(m, N, l)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		O = N
		P = A
		Q = B
		R = r
		S = C
		T = D
		U = 2
		goto b
	}
	goto D
E:
	m.G0 = h + 16
	m.StepsLeft = b
	return r
}
func Fn3194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, d, c, n int32
	var o, p, C, aj, ak, al, am, an, ao, ap, q, aq, ar, r, as, D int32
	var at, au, i, av, s, aw, E, ax, t, u, v, ay, w, az, aA, aB int32
	var aC, aD, x, F, G, y, H, aE, I, z, aF, aG, J, K, aH, aI int32
	var k, aJ, aK, aL, aM, L, aN, N, A, l, aO, O, aP, aQ, P, Q int32
	var j, aR, R, g, aS, S, T, U, V, W, aT, aU, aV, aW, aX, aY int32
	var f, aZ, a0, a1 int32
	var a2, X, a3, B int64
	h = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	c = l1
	n = h
	o = h
	p = h
	X = 0
	C = h
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	q = h
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	B = X
	r = C
i:
	as = m.G1
	D = 0
	if base.B2i32(as == D)|base.B2i32(q == D) != 0 {
		goto j
	}
	i = o
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	s = p
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	A = c
	l = n
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
s:
	g = l
a:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 32
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ad
	c = ai
	n = ae
	o = af
	p = ag
	X = a2
	C = ah
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = W
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 32
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = ap
	goto g
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = int64(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	B = a3 + 1
	r = ar
	goto i
j:
	m.StepsLeft = b - 1
	at = Fn2256(m, B)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		S = c
		T = n
		U = o
		V = p
		W = 0
		goto b
	}
	i = at
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	s = base.B2i32(i == 0)
	goto m
n:
	if s == 0 {
		goto u
	}
	k = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if aJ != 0 {
		g = k
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aK != 0 {
		g = k
		goto a
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < aM {
		goto v
	}
w:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(L)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aN + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if N == L {
		g = k
		goto a
	}
	A = N
	l = k
	goto o
u:
	E = 0
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if ax != 0 {
		goto x
	}
	J = E
	K = i
y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = aI
	goto a
x:
	t = 8
	u = E
	v = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = int32(*(*int16)(unsafe.Add(a, uint32(v+ay))))
	if 0 <= w {
		goto A
	}
	if w == -1 {
		x = 68
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+t)))
	m.StepsLeft = b - 1
	aD = Fn3184(m, aC)
	a = m.M
	b = m.StepsLeft
	x = aD
c:
	F = base.I32_extend8_s(x)
	G = 65
	if G < F {
		goto B
	}
	y = G
C:
	H = 67
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < H {
		goto D
	}
	I = H
E:
	*(*uint8)(unsafe.Add(a, uint32(aE+u))) = uint8(I)
	z = u + 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if uint32(z) < uint32(aF) {
		t = t + 16
		u = z
		v = v + 2
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = z
	K = aG
	goto y
A:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+w*12)+5)))
	x = aA
	goto c
B:
	y = F
	goto C
D:
	I = y
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto w
p:
	m.StepsLeft = b - 1
	Fn2316(m, A, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aP = m.G1
	if aP == O {
		S = A
		T = l
		U = i
		V = s
		W = O
		goto b
	}
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 7
	Q = *(*int32)(unsafe.Add(a, uint32(P)+164))
	if Q == 0 {
		g = l
		goto a
	}
	j = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	aR = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aR + 1
	R = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if R != 0 {
		j = R
		goto F
	}
	goto s
t:
	m.StepsLeft = b
	return g
}
func Fn3233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, S, T, U, V, W, d, X, Y, Z, aa, ab, e, f, D, E int32
	var u, ac, ad, ae, af, ag, ah, ai, g, aj, v, F, n, G, w, x int32
	var ak, al, o, p, q, am, an, ao, ap, h, r, H, aq, y, z, c int32
	var I, ar, as, J, A, i, at, au, B, av, K, L, C, aw, N, O int32
	var ax, ay, j, az, aA, aB, P, Q, aC, R, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, s, t, aM, aN, aO, aP, aQ, aR, k, aS, aT, aU int32
	l = 0
	S = m.G1
	if S == 2 {
		goto g
	}
	e = l0
	f = l1
	D = l
	E = l
	u = l
h:
	ac = m.G1
	if ac == 2 {
		goto i
	}
	g = l
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	y = f
	z = D
	c = E
	I = u
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	A = y
	i = I
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	B = A
p:
	av = m.G1
	if av|B == 0 {
		goto q
	}
	C = B
r:
	aw = m.G1
	N = 0
	if base.B2i32(aw == N)|base.B2i32(g == N) != 0 {
		goto s
	}
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	j = C
v:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	P = base.B2i32(aB == 0)
x:
	if P != 0 {
		goto y
	}
	Q = 1
z:
	if Q != 0 {
		goto A
	}
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
c:
	aL = m.G1
	if aL == 0 {
		goto H
	}
d:
	m.StepsLeft = b
	return
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = X
	f = ab
	D = Y
	E = Z
	u = aa
	goto h
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = t
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	m.StepsLeft = b
	return
i:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto j
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = (v - 48) & 255
	if uint32(F) < 3 {
		h = F
		r = u
		goto b
	}
	n = 0
	G = v
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = G & 255
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))))
	if w == x {
		goto J
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[47]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[47]))))
	if ak == al {
		goto e
	}
	o = 0
	p = v
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))))
	if p == q {
		goto L
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[47]))))
	if am == an {
		goto f
	}
	h = 0
	r = q
b:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+82)))
	y = base.B2i32(h == aq)
	z = h
	c = H
	I = r
	goto l
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+(f+1)))))
	n = n + 1
	G = ap
	goto I
J:
	if w != 0 {
		goto e
	}
	h = 1
	r = x
	goto b
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+(f+1)))))
	o = o + 1
	p = ao
	goto K
L:
	if p != 0 {
		goto f
	}
	h = 2
	r = q
	goto b
m:
	if y != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(as)+20))
	A = base.B2i32(J == 0)
	i = J
	goto n
o:
	if A != 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	B = base.B2i32(au == 0)
	goto p
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	L = base.B2i32(K == 0)
	if K == 0 {
		j = L
		goto v
	}
	C = L
	goto r
s:
	O = 0
	m.StepsLeft = b - 1
	Fn2316(m, e, 25230381, O)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = C
		t = O
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return
w:
	P = j
	goto x
y:
	Q = az
	goto z
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
N:
	aE = m.G1
	if aE == 0 {
		goto O
	}
	goto B
M:
	m.StepsLeft = b - 1
	Fn2316(m, e, 25250730, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		s = j
		t = R
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn2381(m, i)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = j
		t = 2
		goto a
	}
	goto D
E:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		s = j
		t = 3
		goto a
	}
	goto c
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+82)) = uint8(z)
	goto d
}
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, as, at, au, av, aw, n, ax, ay, az, aA, aB, o, g, e, U int32
	var V, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, z, aL, c, A, aM int32
	var W, X, aN, aO, B, aP, i, aQ, Y, C, aR, D, Z, aa, f, j int32
	var k, aS, aT, aU, aV, O, aW, aX, ab, p, aY, E, q, r, aZ, d int32
	var ac, ad, a0, a1, F, a2, G, a3, ae, H, a4, P, l, af, ag, ah int32
	var ai, Q, aj, ak, al, R, am, an, a5, s, ao, ap, I, J, S, a6 int32
	var K, a7, a8, a9, aq, ba, L, bb, ar, bc, bd, be, T, bf, bg, bh int32
	var t, u, v, w, x, bi, bj, bk, bl, bm, bn, y, bo, bp, bq int32
	N = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	o = l0
	g = l1
	e = l2
	U = N
	V = N
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	h = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	c = U
	A = V
k:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(h == W) != 0 {
		goto l
	}
	B = A
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	i = B
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	C = o
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	f = C
	j = g
	k = e
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
u:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ab = f
w:
	p = ab
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
z:
	E = p
	q = j
	r = k
d:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	d = E
	ac = q
	ad = r
B:
	a0 = m.G1
	if a0 != 0 {
		goto C
	}
	if d&3 == 0 {
		l = d
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		goto D
	}
	F = d + 1
	if F&3 == 0 {
		l = F
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2 == 0 {
		s = F
		goto c
	}
	G = d + 2
	if G&3 == 0 {
		l = G
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 == 0 {
		s = G
		goto c
	}
	ae = 3
	H = d + ae
	if H&ae == 0 {
		l = H
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 == 0 {
		s = H
		goto c
	}
	P = d + 4
	if P&3 != 0 {
		s = P
		goto c
	}
	l = P
b:
	af = l - 5
	ag = l - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	Q = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = Q
		goto E
	}
	al = ai
	R = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a5 != 0 {
		al = an
		R = R + am
		goto F
	}
	s = an
c:
	ao = s - d
G:
	ap = ao
H:
	I = ac
	J = ad
	S = ap
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	K = S
K:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aq = K
M:
	ba = m.G1
	if ba != 0 {
		goto N
	}
	L = c + 32
O:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	T = L
S:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
e:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
f:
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
	o = ax
	g = aB
	e = ay
	U = az
	V = aA
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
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
	h = aI
	goto i
j:
	aK = m.G0
	z = aK - 160
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	c = z
	A = aL
	goto k
l:
	X = 0
	m.StepsLeft = b - 1
	aN = Fn3595(m, o, A, X)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = o
		u = g
		v = e
		w = A
		x = X
		goto a
	}
	B = aN
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	i = base.B2i32(B == 0)
	goto o
p:
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 58
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	C = base.B2i32(g == Y)
	goto q
r:
	if C != 0 {
		E = C
		q = g
		r = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		E = D
		q = g
		r = e
		goto d
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	aa = 514
	f = D
	j = base.B2i32(Z&aa != aa)
	k = Z
	goto s
t:
	if j != 0 {
		goto W
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aT == 1 {
		aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
		p = aU
		goto x
	}
W:
	if k&1 != 0 {
		E = f
		q = j
		r = k
		goto d
	}
	goto u
v:
	O = 1
	m.StepsLeft = b - 1
	aW = Fn2265(m, f, O)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == O {
		t = f
		u = j
		v = k
		w = i
		x = O
		goto a
	}
	ab = aW
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if p != 0 {
		d = p
		ac = j
		ad = k
		goto B
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25384385
	I = q
	J = r
	S = 4
	goto I
C:
	ap = d
	goto H
D:
	ao = 0
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	K = c + 12
	goto K
L:
	m.StepsLeft = b - 1
	a8 = Fn3608(m, K, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = K
		u = I
		v = J
		w = i
		x = 2
		goto a
	}
	aq = a8
	goto M
N:
	L = aq
	goto O
P:
	ar = 0
	m.StepsLeft = b - 1
	Fn2942(m, L, ar, ar)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		t = L
		u = I
		v = J
		w = i
		x = 3
		goto a
	}
	goto Q
R:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = be
	goto S
T:
	m.StepsLeft = b - 1
	Fn2949(m, T)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		t = T
		u = I
		v = J
		w = i
		x = 4
		goto a
	}
	goto e
U:
	m.G0 = c + 160
	goto V
}
func Fn3708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aY, aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, a8, a9, j, E int32
	var aa, ab, ac, ad, ae, ba, bb, bc, bd, be, bf, bg, t, bh, bi, F int32
	var G, bj, af, ag, bk, ah, H, ai, aj, I, J, k, n, u, bl, ak int32
	var bm, bn, d, bo, al, bp, f, g, K, am, an, ao, L, ap, r, aq int32
	var v, ar, N, as, at, O, w, au, av, aw, ax, ay, az, bq, aA, e int32
	var br, P, Q, c, bs, h, R, aB, aC, aD, S, aE, s, aF, x, aG int32
	var T, aH, aI, U, y, aJ, aK, aL, aM, aN, aO, bt, aP, i, aQ, bu int32
	var aR, q, bv, z, A, bw, bx, B, by, bz, aS, bA, V, bB, bC, bD int32
	var bE, bF, aT, aU, aV, aW, bG, bH, C, bI, bJ, bK, aX, D, bL, W int32
	var X, Y, Z, bM, bN, bO, bP, bQ, bR, o, bS, bT, bU int32
	_, _ = bC, bE
	p = 0
	aY = m.G1
	if aY == 2 {
		goto f
	}
	j = l0
	E = l1
	aa = p
	ab = p
	ac = p
	ad = p
	ae = p
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	t = p
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	F = aa
	G = ab
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	I = F
	J = G
	k = ac
	n = ad
	u = ae
m:
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(t == ak) != 0 {
		goto n
	}
	d = J
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	z = I
	A = k
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	B = z
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	V = A
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	aU = B
w:
	aV = aU
	aW = V
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	C = aV
z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	D = C
d:
	bL = m.G1
	if bL == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = a3
	E = a9
	aa = a4
	ab = a5
	ac = a6
	ad = a7
	ae = a8
	goto g
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = Z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = u
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 28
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
	t = bg
	goto i
j:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = 0
	G = bi
	goto k
l:
	if G != 0 {
		D = F
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	H = ah << 3
	ai = 0
	aj = base.B2i32(H == ai)
	if aj == ai {
		goto E
	}
F:
	I = H
	J = aj
	k = af
	n = ag
	u = ah
	goto m
E:
	base.MemoryFill(m, af, int32(0), H)
	goto F
n:
	m.StepsLeft = b - 1
	bm = Fn3791(m, n, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		W = I
		X = J
		Y = k
		Z = 0
		goto e
	}
	d = bm
	goto o
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if al == 0 {
		goto G
	}
	if d != 0 {
		q = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	D = al
	goto d
c:
	bv = *(*int32)(unsafe.Add(a, _consts[32]))
	z = base.B2i32(bv == 0)
	A = q
	goto q
G:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bp == 0 {
		q = k
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = j + 16
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= K {
		goto H
	}
	am = 255
	an = K & am
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	L = ao & am
	if 0 <= ao {
		goto I
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	r = (ap&127 | an<<14) & 2080895
	if 0 <= ap {
		goto J
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	v = (L<<14 | aq&127) & 2080895
	if 0 <= aq {
		goto K
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	N = ar | r<<14
	as = base.I32_extend8_s(ar)
	if 0 <= as {
		goto L
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	O = at&255 | v<<14
	w = v | r<<7
	if 0 <= at {
		goto M
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	av = au&255 | N<<14
	if 0 <= au {
		goto N
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ay = ax&255 | O<<14
	az = av & 2080895
	if 0 <= ax {
		goto O
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aA = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay<<8&532709120|(bq|az<<(uint(aA)%32))) | base.I64_extend_i32_u(int32(uint32(as)>>3)&aA|w<<4)<<32
	e = 9
a:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if br <= e {
		q = k
		goto c
	}
	if u <= 0 {
		q = k
		goto c
	}
	P = 1
	Q = e
	c = k
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	h = bs + Q
	R = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= R {
		goto Q
	}
	aB = 255
	aC = R & aB
	aD = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	S = aD & aB
	if 0 <= aD {
		goto R
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	s = (aE&127 | aC<<14) & 2080895
	if 0 <= aE {
		goto S
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	x = (S<<14 | aF&127) & 2080895
	if 0 <= aF {
		goto T
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	T = aG | s<<14
	aH = base.I32_extend8_s(aG)
	if 0 <= aH {
		goto U
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	U = aI&255 | x<<14
	y = x | s<<7
	if 0 <= aI {
		goto V
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	aK = aJ&255 | T<<14
	if 0 <= aJ {
		goto W
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	aN = aM&255 | U<<14
	aO = aK & 2080895
	if 0 <= aM {
		goto X
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	aP = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aN<<8&532709120|(bt|aO<<(uint(aP)%32))) | base.I64_extend_i32_u(int32(uint32(aH)>>3)&aP|y<<4)<<32
	i = 9
b:
	aQ = i + Q
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bu <= aQ {
		q = c
		goto c
	}
	aR = c + 8
	if P < u {
		P = P + 1
		Q = aQ
		c = aR
		goto P
	}
	q = aR
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(K) & 255
	e = 1
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(an<<7&16256 | L)
	e = 2
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(r | L<<7&16256)
	e = 3
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | r<<7)
	e = 4
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(N|v<<7) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	e = 5
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(O|N<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	e = 6
	goto a
N:
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av&-266354561|O<<(uint(aw)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	e = aw
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay&-266354561|az<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	e = 8
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(R) & 255
	i = 1
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aC<<7&16256 | S)
	i = 2
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(s | S<<7&16256)
	i = 3
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(x | s<<7)
	i = 4
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(T|x<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	i = 5
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(U|T<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	i = 6
	goto b
W:
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aK&-266354561|U<<(uint(aL)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	i = aL
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aN&-266354561|aO<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	i = 8
	goto b
r:
	if z != 0 {
		aV = z
		aW = A
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, _consts[34]))
	B = bx
	goto s
t:
	m.StepsLeft = b - 1
	bz = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bA = m.G1
	if bA == aS {
		W = B
		X = d
		Y = A
		Z = aS
		goto e
	}
	V = bz
	goto u
v:
	bC = 28480488
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bD - V
	bE = 28480524
	bF = *(*int32)(unsafe.Add(a, _consts[36]))
	aT = bF - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aT
	aU = aT
	goto w
y:
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	C = bH
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		W = C
		X = d
		Y = aW
		Z = 2
		goto e
	}
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	if aX != 0 {
		D = aX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b
	return D
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var l, c, P, Q, R, S, T, U, V, aT, aU, aV, aW, aX, aY, aZ int32
	var W, a0, a1, X, C, D, Y, E, Z, aa, ab, a2, ac, ad, ae, af int32
	var ag, ah, n, q, r, s, a3, a4, ai, h, F, a5, a6, a7, a8, t int32
	var a9, aj, ak, ba, bb, j, bc, bd, u, o, be, bf, al, bg, G, v int32
	var w, am, an, ao, x, y, ap, bh, bi, H, bj, aq, bk, I, ar, bl int32
	var as, bm, at, bn, J, bo, K, bp, bq, br, bs, L, au, bt, av, bu int32
	var z, bv, bw, bx, by, bz, bA, bB, e, bC, bD, bE int32
	var aw, bF, bG, ax, ay, bH, az, A, aA, aB, aC, f, bI, i, k, B int64
	var N, aD, aE, O, p, bJ int64
	g = 0
	aw = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	l = l0
	c = l1
	ax = aw
	P = g
	Q = g
	ay = aw
	R = g
	S = g
	T = g
	U = g
	V = g
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	W = g
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	az = ax
	X = P
	C = V
j:
	A = az
	D = X
	Y = Q
	aA = ay
	E = R
	Z = S
	aa = T
	ab = U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	aB = aA
	ad = Z
	ae = aa
	af = ab
m:
	aC = A
	ag = D
	ah = Y
	f = aB
	n = E
	q = ad
	r = ae
	s = af
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	i = aC
	h = ag
	F = ah
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	t = F
r:
	a9 = m.G1
	aj = 0
	if base.B2i32(a9 == aj)|base.B2i32(W == aj) != 0 {
		goto s
	}
	j = n
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	u = t
	o = j
a:
	be = m.G1
	if be == 0 {
		goto v
	}
	B = i
	an = h
	ao = u
	N = f
	x = o
	y = r
	ap = s
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	aD = B
	aE = N
	H = x
y:
	bj = m.G1
	if bj == 0 {
		goto z
	}
	O = aD
	at = H
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	p = O
	J = at
d:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	z = J
b:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 52
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = aK
	c = aS
	ax = bF
	P = aL
	Q = aM
	ay = bG
	R = aN
	S = aO
	T = aP
	U = aQ
	V = aR
	goto f
E:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = C
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 52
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
	W = aZ
	goto h
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	az = bH
	X = a1
	C = c + 40
	goto j
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	if D <= ac {
		O = A
		at = E
		goto A
	}
	aB = A
	ad = C
	ae = 1
	af = 0
	goto m
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	i = bI
	h = ai
	F = a4
	goto p
q:
	if F == 0 {
		goto F
	}
	a7 = base.B2i32(i <= f)
	if i <= f {
		u = a7
		o = n
		goto a
	}
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = a8
	goto r
F:
	a6 = base.B2i32(i < f)
	if i < f {
		goto G
	}
	u = a6
	o = n
	goto a
s:
	ak = 1
	m.StepsLeft = b - 1
	ba = m.T0[t].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, h, ak, f)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ak {
		goto E
	}
	j = ba
	goto t
u:
	bd = base.B2i32(j == 0)
	if j == 0 {
		u = bd
		o = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	z = j
	goto b
v:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bf != 0 {
		aD = i
		aE = f
		H = o
		goto y
	}
	k = *(*int64)(unsafe.Add(a, uint32(h)+24))
	al = base.B2i32(f == k)
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bg != 0 {
		goto H
	}
I:
	if f == k {
		goto J
	}
	G = 0
K:
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = s + 1
	am = base.B2i32(w < v)
	if w < v {
		aC = k
		ag = v
		ah = am
		f = k
		n = al
		q = q + 4
		r = G
		s = w
		goto n
	}
	B = k
	an = v
	ao = am
	N = k
	x = al
	y = G
	ap = w
	goto w
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto I
J:
	G = r
	goto K
x:
	bi = base.B2i32(y == 0)
	if y == 0 {
		A = B
		D = an
		Y = ao
		aA = N
		E = x
		Z = bi
		aa = y
		ab = ap
		goto k
	}
	p = B
	J = x
	goto d
z:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aq < bk {
		goto L
	}
M:
	p = aE
	J = H
	goto d
L:
	I = c + 40
	ar = aq
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn3796(m, bl)
	a = m.M
	b = m.StepsLeft
	as = ar + 1
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if as < bm {
		I = I + 4
		ar = as
		goto N
	}
	goto M
B:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	m.StepsLeft = b
	return 0
C:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	K = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == K {
		z = K
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c == bq {
		z = K
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if bJ != p {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	switch br - 4 {
	case 0, 5:
		goto O
	default:
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bs <= 0 {
		goto c
	}
	L = c + 40
	au = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn3797(m, bt, p)
	a = m.M
	b = m.StepsLeft
	av = au + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av < bu {
		L = L + 4
		au = av
		goto P
	}
c:
	m.StepsLeft = b
	return 0
O:
	m.StepsLeft = b - 1
	Fn3798(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
D:
	m.StepsLeft = b
	return z
}
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, bO, bP, bQ, bR, z, bS, bT, bU, bV, aE, A, d, q, bW, bX int32
	var bY, bZ, b0, b1, b2, e, b3, b4, aF, c, b5, aG, aH, b6, b7, b8 int32
	var b9, ca, aI, cb, cc, f, aJ, cd, ce, cf, cg, ch, ci, cj, aK, ck int32
	var cl, ac, cm, cn, ad, co, aL, aM, cp, cq, aN, aO, cr, cs, ct, cu int32
	var cv, cw, cx, aP, cy, cz, cA, aQ, cB, B, cC, cD, aR, cE, cF, cG int32
	var cH, cI, aS, cJ, cK, g, aT, cL, cM, cN, cO, cP, cQ, cR, aU, cS int32
	var cT, ae, cU, cV, af, cW, aV, aW, cX, cY, aX, aY, cZ, c0, c1, c2 int32
	var c3, c4, c5, aZ, c6, c7, c8, a0, a1, c9, p, da, C, db, D, dc int32
	var dd, de, df, dg, ag, dh, di, dj, r, a2, a3, dk, dl, dm, dn, do int32
	var dp, dq, s, dr, ds, a4, a5, h, a6, t, dt, du, dv, a7, dw, dx int32
	var ah, dy, E, dz, u, dA, dB, a8, dC, F, dD, a9, dE, G, dF, dG int32
	var dH, ai, dI, aj, dJ, dK, dL, H, I, J, dM, dN, dO, dP, dQ, dR int32
	var ak, dS, dT, dU, ba, dV, i, dW, bb, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, K, d6, d7, d8, d9, ea, eb, ec, ed, bc, bd, ee, ef, be int32
	var eg, eh, ei, ej, ek, el, bf, em, en, eo, ep, eq, bg, er, bh, L int32
	var es, N, et, bi, O, eu, al, ev, ew, ex, ey, ez, am, eA, eB, eC int32
	var P, bj, bk, eD, eE, eF, eG, eH, eI, eJ, bl, eK, bm, Q, j, eL int32
	var bn, an, ao, ap, eM, bo, eN, eO, R, eP, eQ, bp, bq, br, eR, bs int32
	var eS, bt, eT, eU, eV, eW, eX, eY, aq, eZ, e0, e1, bu, e2, ar, e3 int32
	var S, e4, bv, bw, as, v, e5, w, e6, at, e7, e8, e9, fa, fb, T int32
	var fc, fd, fe, ff, U, au, av, aw, fg, fh, fi, fj, fk, fl, fm, fn int32
	var bx, by, fo, fp, bz, fq, fr, fs, ft, fu, fv, fw, V, fx, fy, fz int32
	var bA, fA, x, fB, fC, W, fD, fE, fF, fG, fH, X, fI, fJ, fK, fL int32
	var Y, ax, ay, az, fM, fN, fO, fP, fQ, fR, fS, aA, fT, fU, Z, fV int32
	var bB, bC, fW, fX, y, fY, fZ, f0, f1, aB, aC, aD, f2, f3, bD, f4 int32
	var bE, f5, bF, bG, bH, bI, bJ, f6, f7, f8, f9, ga, gb, aa, gc, gd int32
	var ge, bK, gf, bL, gg, bM, gh, k, l, n, o, gi, gj, gk, gl, gm int32
	var gn, ab, gp, gq, gr int32
	bN = m.G1
	if bN == 2 {
		goto n
	}
	aE = l0
	A = l1
	d = l2
	q = l3
o:
	bW = m.G1
	if bW == 2 {
		goto p
	}
	e = 0
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	c = aE
s:
	b5 = m.G1
	aG = 0
	if base.B2i32(b5 == aG)|base.B2i32(e == aG) != 0 {
		goto t
	}
	B = A
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
w:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	p = B
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	C = q
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = C
C:
	dW = m.G1
	if dW != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	bb = base.B2i32(d&1 == 0)
E:
	dX = m.G1
	if bb|dX != 0 {
		goto F
	}
	L = d >> 1
G:
	es = m.G1
	if es == 0 {
		goto H
	}
	N = p
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	O = N
K:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	ar = O
M:
	e3 = m.G1
	if e3 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 2 {
		as = S
		v = 0
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bv = S
	bw = e4
O:
	as = bv
	v = bw
c:
	e5 = m.G1
	if e5 == 0 {
		goto P
	}
	w = as
Q:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	x = v
S:
	fB = m.G1
	if fB|x == 0 {
		goto T
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	bL = w
V:
	gg = m.G1
	if gg == 0 {
		goto W
	}
X:
	bM = bL
Y:
	gh = m.G1
	if gh == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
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
	aE = bS
	A = bT
	d = bU
	q = bV
	goto o
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = o
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 16
	m.StepsLeft = b
	return 0
p:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	e = b2
	goto q
r:
	b4 = m.G0
	aF = b4 - 32
	m.G0 = aF
	c = aF
	goto s
t:
	aH = 0
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	f = A
	aJ = aH
ab:
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	aK = aH
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	ac = aJ
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	ad = ac
ah:
	co = m.G1
	aL = 0
	if base.B2i32(co == aL)|base.B2i32(aK == aL) != 0 {
		goto ai
	}
	aN = f
aj:
	aO = aN
ak:
	cr = m.G1
	if cr == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		k = A
		l = d
		n = q
		o = 0
		goto a
	}
	B = aQ
	goto u
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aI)))
	cc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f = cb
	aJ = cc
	goto ab
am:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ad
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aQ = 0
	goto d
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aK = cj
	goto ad
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = base.B2i32(cl&18432 == 2048)
	goto af
ag:
	if ac != 0 {
		aO = f
		goto ak
	}
	m.StepsLeft = b - 1
	cn = Fn7584(m, f)
	a = m.M
	b = m.StepsLeft
	ad = cn
	goto ah
ai:
	aM = 1
	m.StepsLeft = b - 1
	cp = Fn9485(m, ad, f, aM)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aM {
		goto am
	}
	aN = cp
	goto aj
al:
	aQ = aO
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	goto w
x:
	aR = 0
	cE = m.G1
	if cE == 2 {
		goto an
	}
	g = q
	aT = aR
ao:
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	aU = aR
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	ae = aT
as:
	cU = m.G1
	if cU == 0 {
		goto at
	}
	af = ae
au:
	cW = m.G1
	aV = 0
	if base.B2i32(cW == aV)|base.B2i32(aU == aV) != 0 {
		goto av
	}
	aX = g
aw:
	aY = aX
ax:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	c9 = m.G1
	if c9 == a1 {
		k = B
		l = d
		n = q
		o = a1
		goto a
	}
	p = a0
	goto y
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	cK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	g = cJ
	aT = cK
	goto ao
az:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = af
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a0 = 0
	goto e
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aU = cR
	goto aq
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = base.B2i32(cT&18432 == 2048)
	goto as
at:
	if ae != 0 {
		aY = g
		goto ax
	}
	m.StepsLeft = b - 1
	cV = Fn7584(m, g)
	a = m.M
	b = m.StepsLeft
	af = cV
	goto au
av:
	aW = 1
	m.StepsLeft = b - 1
	cX = Fn9485(m, af, g, aW)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == aW {
		goto az
	}
	aX = cX
	goto aw
ay:
	a0 = aY
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	C = c + 28
	goto A
B:
	D = 0
	dc = m.G1
	if dc == 2 {
		goto aA
	}
	r = C
	a2 = D
	a3 = D
aB:
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	s = D
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	h = a2
	a6 = D
	t = a3
aF:
	dt = m.G1
	if dt == 0 {
		goto aG
	}
aH:
	dv = m.G1
	a7 = 0
	if base.B2i32(dv == a7)|base.B2i32(s == a7) != 0 {
		goto aI
	}
	ah = h
aJ:
	dy = m.G1
	if dy == 0 {
		goto aK
	}
aL:
	E = ah
aM:
	dz = m.G1
	if dz != 0 {
		goto aN
	}
	u = t + 12
aO:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 1) != 0 {
		goto aP
	}
	F = E
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	G = F
aS:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 2) != 0 {
		goto aT
	}
aU:
	dH = m.G1
	if dH == 0 {
		goto aV
	}
	ai = G
aW:
	dI = m.G1
	if dI == 0 {
		goto aX
	}
	aj = ai
aY:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(s == 3) != 0 {
		goto aZ
	}
a0:
	dL = m.G1
	if dL == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		k = p
		l = d
		n = C
		o = 2
		goto a
	}
	i = ba
	goto C
aA:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	r = dh
	a2 = di
	a3 = dj
	goto aB
b:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = J
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = t
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	ba = 0
	goto f
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	s = dq
	goto aD
aE:
	ds = m.G0
	a4 = ds - 16
	m.G0 = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	h = a5
	a6 = base.B2i32(a5 == 0)
	t = a4
	goto aF
aG:
	if a6 != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if du&31 == 5 {
		E = h
		goto aM
	}
g:
	goto aH
aI:
	m.StepsLeft = b - 1
	dw = Fn7627(m, h, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		H = r
		I = h
		J = 0
		goto b
	}
	ah = dw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	goto aL
aN:
	u = r
	goto aO
aP:
	m.StepsLeft = b - 1
	dB = Fn9583(m, E, u)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dC = m.G1
	if dC == a8 {
		H = u
		I = E
		J = a8
		goto b
	}
	F = dB
	goto aQ
aR:
	if F != 0 {
		ai = F
		goto aW
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dE != 0 {
		aj = a9
		goto aY
	}
	G = a9
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25257825, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		H = u
		I = G
		J = 2
		goto b
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = t + 16
	ba = ai
	goto f
aZ:
	m.StepsLeft = b - 1
	Fn5041(m, aj, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		H = u
		I = aj
		J = 3
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bb = i
	goto E
F:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 3) != 0 {
		goto a2
	}
	bh = d
a3:
	L = bh
	goto G
a2:
	dZ = m.G1
	if dZ == 2 {
		goto a4
	}
	K = d
a5:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a6
	}
	bc = 0
a7:
	if base.B2i32(d6 == 0)|base.B2i32(bc == 0) != 0 {
		goto a8
	}
	be = K
a9:
	eg = m.G1
	if eg == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	er = m.G1
	if er == 1 {
		k = p
		l = d
		n = i
		o = 3
		goto a
	}
	bh = bg
	goto a3
a4:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	K = d5
	goto a5
bb:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bd
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bf
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = K
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bf
	bg = 0
	goto h
a6:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bc = ed
	goto a7
a8:
	bd = 0
	m.StepsLeft = b - 1
	ee = Fn7438(m, K, bd)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bb
	}
	be = ee
	goto a9
ba:
	bg = be
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	N = base.B2i32(p != 2)
	goto I
J:
	if N != 0 {
		O = c + 24
		goto K
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	as = N
	v = bi
	goto c
L:
	al = 0
	ev = m.G1
	if ev == 2 {
		goto bc
	}
	P = O
	bj = al
	bk = al
bd:
	eD = m.G1
	if eD == 2 {
		goto be
	}
	bl = al
bf:
	eK = m.G1
	if eK == 0 {
		goto bg
	}
	Q = bj
	j = bk
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	ap = Q
bj:
	eM = m.G1
	bo = 0
	if base.B2i32(eM == bo)|base.B2i32(bl == bo) != 0 {
		goto bk
	}
	R = j
bl:
	eP = m.G1
	if eP == 0 {
		goto bm
	}
	bp = ap
bn:
	bq = bp
	br = R
bo:
	eR = m.G1
	if eR == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e2 = m.G1
	if e2 == 1 {
		k = O
		l = L
		n = i
		o = 4
		goto a
	}
	ar = bu
	goto M
bc:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	eB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	P = eA
	bj = eC
	bk = eB
	goto bd
bq:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = P
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	bu = 0
	goto i
be:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bl = eJ
	goto bf
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = base.B2i32(bm == 0)
	j = bm
	goto bh
bi:
	if Q != 0 {
		ao = Q
		goto j
	}
	bn = j & 3
	if bn != 0 {
		ao = bn
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an&31 == 5 {
		bq = an
		br = j
		goto bo
	}
	ao = an
j:
	ap = ao
	goto bj
bk:
	m.StepsLeft = b - 1
	eN = Fn7627(m, j, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bq
	}
	R = eN
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(P))) = R
	eQ = *(*int32)(unsafe.Add(a, uint32(R)))
	bp = eQ
	goto bn
bp:
	bs = br + 16
	if bq&8192 != 0 {
		goto br
	}
	bt = bs
bs:
	bu = bt
	goto i
br:
	eS = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = eS
	goto bs
N:
	bv = ar
	bw = L
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	w = c + 8
	goto Q
R:
	at = 0
	e7 = m.G1
	if e7 == 2 {
		goto bt
	}
	U = 1900
	au = w
	av = at
	aw = at
bu:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto bv
	}
	bx = at
bw:
	if base.B2i32(fg == 0)|base.B2i32(bx == 0) != 0 {
		goto bx
	}
	bz = U
by:
	fq = m.G1
	if fq == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fA = m.G1
	if fA == 1 {
		k = w
		l = v
		n = i
		o = 5
		goto a
	}
	x = bA
	goto S
bt:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	fd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = fc
	au = fd
	av = fe
	aw = ff
	goto bu
bA:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = by
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	bA = 0
	goto k
bv:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bx = fn
	goto bw
bx:
	by = 0
	m.StepsLeft = b - 1
	fo = Fn10156(m, U, au, av, aw, by)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bA
	}
	bz = fo
	goto by
bz:
	bA = bz
	goto k
T:
	bM = 2
	goto Y
U:
	W = 0
	fD = m.G1
	if fD == 2 {
		goto bB
	}
	Y = x
	ax = W
	ay = W
	az = W
bC:
	fM = m.G1
	if fM == 2 {
		goto bD
	}
	aA = W
bE:
	fT = m.G1
	if fT == 0 {
		goto bF
	}
	Z = Y
bG:
	fV = m.G1
	bB = 0
	if base.B2i32(fV == bB)|base.B2i32(aA == bB) != 0 {
		goto bH
	}
bI:
	fX = m.G1
	if fX == 0 {
		goto bJ
	}
	y = Z
bK:
	fY = m.G1
	if fY == 0 {
		goto bL
	}
	aB = ax
	aC = ay
	aD = az
bM:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aA == 1) != 0 {
		goto bN
	}
	bE = y
bO:
	f5 = m.G1
	if f5 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gf = m.G1
	if gf == 1 {
		k = w
		l = x
		n = i
		o = 6
		goto a
	}
	bL = bK
	goto V
bB:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(X)))
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = fI
	ax = fL
	ay = fJ
	az = fK
	goto bC
m:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = bJ
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bF
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bG
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 16
	bK = 0
	goto l
bD:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aA = fS
	goto bE
bF:
	if Y != 0 {
		y = Y
		goto bK
	}
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = fU
	goto bG
bH:
	bC = 0
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25235084, bC)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bF = Z
		bG = ax
		bH = ay
		bI = az
		bJ = bC
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fZ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	f0 = Fn12681(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f1 = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	aB = f0
	aC = f1
	aD = fZ
	goto bM
bN:
	m.StepsLeft = b - 1
	f3 = Fn9478(m, aD, y, aB, aC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	f4 = m.G1
	if f4 == bD {
		bF = y
		bG = aB
		bH = aC
		bI = aD
		bJ = bD
		goto m
	}
	bE = f3
	goto bO
bP:
	bK = bE
	goto l
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	m.StepsLeft = b - 1
	Fn12698(m, x)
	a = m.M
	b = m.StepsLeft
	goto X
Z:
	m.G0 = c + 32
	m.StepsLeft = b
	return bM
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, U, V, W, X, Y, n, Z, aa, ab, ac, b, d, F, G, ad int32
	var ae, af, ag, ah, ai, aj, f, ak, v, al, H, e, o, w, am, an int32
	var I, J, ao, K, ap, aq, ar, L, g, as, N, at, x, O, au, av int32
	var P, aw, ax, y, Q, p, q, ay, R, az, S, aA, aB, z, A, aC int32
	var aD, r, aE, aF, aG, T, B, C, aH, aI, s, aJ, aK, aL, t, D int32
	var E, aM, aN, aO, h, i, j, k, aP, aQ, aR, aS, aT, aU, u, aV int32
	var aW, aX int32
	l = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	d = l1
	F = l
	G = l
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	f = l
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	e = F
	o = G
	w = l
i:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto j
	}
	if w != 0 {
		z = d
		A = e
		goto k
	}
	if 536870911-o <= d {
		T = b
		B = d
		C = e
		goto l
	}
	if b == 0 {
		t = b
		D = d
		E = e
		goto b
	}
	if e&2048|b&3 != 0 {
		t = b
		D = d
		E = e
		goto b
	}
	I = base.B2i32(e&16415 != 16389)
m:
	if I != 0 {
		goto n
	}
	J = 1
o:
	if J != 0 {
		goto p
	}
	g = e
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	p = d
	q = g
s:
	ay = m.G1
	if q != 0 {
		goto t
	}
	R = 1
u:
	if R != 0 {
		goto v
	}
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	z = p
	A = q
k:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	r = b
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	T = r
	B = z
	C = A
l:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	s = T
E:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	t = s
	D = B
	E = C
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = Z
	d = aa
	F = ab
	G = ac
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	f = aj
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v&8192 != 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	H = al
M:
	e = v
	o = H
	w = base.B2i32(d < 0)
	goto i
L:
	H = int32(uint32(v)>>15) & 127
	goto M
j:
	I = w
	goto m
n:
	J = am
	goto o
p:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(f == K) != 0 {
		goto N
	}
O:
	aq = m.G1
	if aq != 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	L = ar
Q:
	g = L
	goto q
N:
	m.StepsLeft = c - 1
	Fn9522(m, b)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		h = b
		i = d
		j = e
		k = 0
		goto a
	}
	goto O
P:
	L = e
	goto Q
r:
	if g&8192 != 0 {
		goto R
	}
	if g&16777216 != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = ax
c:
	Q = d + o
	p = Q
	q = base.B2i32(Q <= y)
	goto s
R:
	if g&31 == 26 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = at
U:
	O = 66584576
	if x&O != O {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+16))))
	P = av - 12
W:
	y = int32(uint32(P) >> 2)
	goto c
T:
	if g&131072 != 0 {
		goto X
	}
	N = 1610612736
Y:
	x = N
	goto U
X:
	N = 1879048193
	goto Y
V:
	P = int32(uint32(x)>>17) & 508
	goto W
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	y = aw
	goto c
t:
	R = ay
	goto u
v:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
aa:
	goto w
Z:
	m.StepsLeft = c - 1
	Fn3987(m, b, p)
	a = m.M
	c = m.StepsLeft
	S = 1
	aA = m.G1
	if aA == S {
		h = b
		i = p
		j = q
		k = S
		goto a
	}
	goto aa
x:
	m.StepsLeft = c
	return b
y:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aD
	goto z
A:
	m.StepsLeft = c - 1
	Fn5041(m, r, 25254190, 0)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = r
		i = z
		j = A
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aI
	goto E
F:
	m.StepsLeft = c - 1
	Fn5041(m, s, 25252439, 0)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		h = s
		i = B
		j = C
		k = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = c - 1
	Fn5185(m, t)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = t
		i = D
		j = E
		k = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, d, p, g, k, R, S, T, q, r, s, aD, aE, aF, aG, aH int32
	var aI, aJ, l, aK, U, h, K, aL, aM, aN, L, aO, N, t, aP, V int32
	var aQ, aR, aS, aT, aU, W, aV, aW, O, u, aX, aY, aZ, a0, a1, a2 int32
	var a3, P, a4, X, a5, a6, Q, a7, a8, Y, a9, Z, aa, ba, bb, bc int32
	var bd, be, bf, ab, bg, bh, bi, bj, bk, ac, bl, bm, ad, v, bn, w int32
	var n, bo, bp, ae, bq, af, br, x, bs, ag, ah, ai, y, z, aj, i int32
	var o, bt, bu, bv, ak, A, bw, B, bx, al, by, bz, bA, bB, bC, bD int32
	var bE, C, bF, am, bG, an, f, bH, D, E, F, G, H, I, J, bI int32
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	_, _, _ = a8, bz, bC
	j = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	d = l0
	p = l1
	g = l2
	k = l3
	R = j
	S = j
	T = j
	q = j
	r = j
	s = j
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	l = j
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	h = S
	K = T
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	N = R
	t = K
l:
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(l == V) != 0 {
		goto m
	}
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	w = N
	n = t
p:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	af = w
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	ag = af
	ah = h
	ai = q
	y = r
	z = s
t:
	aj = ag
	i = ah
	o = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt == 0 {
		goto v
	}
	B = aj
w:
	bx = m.G1
	al = 0
	if z&base.B2i32(bx == al) == al {
		goto x
	}
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	am = i
C:
	bG = m.G1
	if bG != 0 {
		goto D
	}
	an = g
E:
	f = an
a:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = at
	p = aC
	g = au
	k = av
	R = aw
	S = ax
	T = ay
	q = az
	r = aA
	s = aB
	goto f
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto h
i:
	U = 0
	h = U
	K = base.B2i32(g <= U)
	goto j
k:
	if K != 0 {
		f = h
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aM&32 != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+20)))
	L = aN
H:
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	N = L
	t = aO
	goto l
G:
	L = d + 12
	goto H
m:
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	O = k
	u = t
J:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	P = 0
L:
	a4 = m.G1
	X = 0
	if base.B2i32(a4 == X)|base.B2i32(P == X) != 0 {
		goto M
	}
	Q = u
N:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(P == 1) != 0 {
		goto O
	}
c:
	bj = m.G1
	if bj == 1 {
		D = N
		E = h
		F = t
		G = q
		H = r
		I = s
		J = 0
		goto b
	}
	goto n
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	O = aV
	u = aW
	goto J
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = O
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto c
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	P = a3
	goto L
M:
	m.StepsLeft = b - 1
	a5 = Fn4566(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		Z = u
		aa = 0
		goto d
	}
	Q = a5
	goto N
O:
	m.StepsLeft = b - 1
	a8 = Fn4598(m, O, Q)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		Z = Q
		aa = Y
		goto d
	}
	goto c
o:
	ac = d + 12
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bl&32 != 0 {
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ad = bm
Q:
	v = *(*int32)(unsafe.Add(a, uint32(ad)))
	if v == 0 {
		f = h
		goto a
	}
	if v&3 != 0 {
		f = h
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn&31 != 5 {
		f = h
		goto a
	}
	w = v
	n = ac
	goto p
P:
	ad = ac
	goto Q
q:
	m.StepsLeft = b - 1
	bp = Fn9612(m, k, w)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		D = w
		E = h
		F = n
		G = q
		H = r
		I = s
		J = ae
		goto b
	}
	af = bp
	goto r
s:
	x = 1
	bs = base.B2i32(g == x)
	if g == x {
		f = x
		goto a
	}
	ag = bs
	ah = x
	ai = 4
	y = d + 20
	z = base.B2i32(p == 2)
	goto t
v:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bu&32 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = bv
S:
	A = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if A == 0 {
		f = i
		goto a
	}
	if A&3 != 0 {
		f = i
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if bw&31 != 5 {
		f = i
		goto a
	}
	B = A
	goto w
R:
	ak = n
	goto S
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	goto y
T:
	m.StepsLeft = b - 1
	bz = Fn9612(m, k, p)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		D = B
		E = i
		F = n
		G = o
		H = y
		I = z
		J = 2
		goto b
	}
	goto U
z:
	m.StepsLeft = b - 1
	bC = Fn9612(m, k, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		D = B
		E = i
		F = n
		G = o
		H = y
		I = z
		J = 3
		goto b
	}
	goto A
B:
	C = i + 1
	bF = base.B2i32(C != g)
	if C != g {
		aj = bF
		i = C
		o = o + 4
		goto u
	}
	am = C
	goto C
D:
	an = am
	goto E
F:
	m.StepsLeft = b
	return f
}
func Fn4090(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, aC, aD, aE, aF, j, aG, aH, aI, aJ, aK, aL, y, S, ac int32
	var d, e, f, aM, aN, aO, aP, aQ, aR, aS, h, aT, aU, ad, T, ae int32
	var aV, aW, C, aX, aY, U, af, aZ, ag, a0, a1, D, ah, ai, aj, a2 int32
	var ak, al, E, V, a3, am, F, a4, a5, a6, a7, a8, k, a9, ba, bb int32
	var bc, bd, be, G, W, X, Y, Z, an, bf, bg, bh, bi, bj, bk, bl int32
	var ao, bm, bn, aa, bo, ap, bp, bq, aq, br, bs, bt, bu, bv, bw, bx int32
	var l, by, bz, bA, ar, bB, ab, bC, c, H, as, bD, n, bE, I, J int32
	var z, bF, at, bG, au, bH, bI, bJ, bK, av, aw, o, ax, A, g, ay int32
	var p, bL, az, bM, bN, aA, bO, K, bP, bQ, bR, B, bS, bT, bU, L int32
	var N, O, P, Q, bV, bW, bX, R, bY, q, r, s, t, u, v, w int32
	var bZ, b0, b1, b2, b3, b4, x, b5, b6, b7 int32
	i = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	y = l0
	S = i
	ac = i
	d = i
	e = i
	f = i
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	h = i
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	C = ac
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	E = S
	V = C
l:
	a3 = m.G1
	am = 0
	if base.B2i32(a3 == am)|base.B2i32(h == am) != 0 {
		goto m
	}
	ab = y
n:
	bC = m.G1
	if bC == 0 {
		R = ab
		goto b
	}
	c = ab
	H = E
	as = V
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	n = base.B2i32(c == 0)
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	J = H
	z = n
s:
	bF = m.G1
	if z != 0 {
		goto t
	}
	at = 1
u:
	if at != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	aw = J
	o = z
	ax = e
	A = f
A:
	g = aw
	ay = d
	p = ax
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto C
	}
	K = ay
D:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	B = K
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	L = g
	N = o
	O = B
	P = p
	Q = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	R = c
b:
	bY = m.G1
	if bY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	y = aG
	S = aL
	ac = aH
	d = aK
	e = aI
	f = aJ
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = w
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	m.StepsLeft = b
	return 0
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto h
i:
	aU = m.G0
	ad = 16
	T = aU - ad
	m.G0 = T
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ae
	aV = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aW = Fn10786(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + ad
	C = base.B2i32(aW != 0)
	goto j
k:
	if C != 0 {
		c = y
		H = S
		as = C
		goto o
	}
	aY = m.G0
	U = aY - 16
	m.G0 = U
	m.StepsLeft = b - 1
	af = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = af
	aZ = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ag = Fn10810(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto N
	}
	D = 0
O:
	m.G0 = U + 16
	ah = 0
	ai = base.B2i32(D&1 == ah)
	if ai == ah {
		goto P
	}
	m.StepsLeft = b - 1
	a2 = Fn9959(m, D)
	a = m.M
	b = m.StepsLeft
	ak = ai
	al = a2
Q:
	E = al
	V = ak
	goto l
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	D = a1
	goto O
P:
	aj = D << 8
	ak = aj
	al = aj | 14
	goto Q
m:
	F = 0
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	G = y
	W = E
	X = F
	Y = F
	Z = 1912
	an = F
S:
	bf = m.G1
	if bf == 2 {
		goto T
	}
	ao = F
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	aa = an
W:
	bo = m.G1
	ap = 0
	if base.B2i32(bo == ap)|base.B2i32(ao == ap) != 0 {
		goto X
	}
	aq = G
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		q = y
		r = E
		s = V
		t = d
		u = e
		v = f
		w = 0
		goto a
	}
	ab = ar
	goto n
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	G = a9
	W = ba
	X = bb
	Y = bc
	Z = bd
	an = be
	goto S
aa:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aa
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	ar = 0
	goto d
T:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = bl
	goto U
V:
	m.StepsLeft = b - 1
	bn = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	aa = bn
	goto W
X:
	m.StepsLeft = b - 1
	bp = Fn4875(m, G, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aa
	}
	aq = bp
	goto Y
Z:
	ar = aq
	goto d
p:
	n = as
	goto q
r:
	if n != 0 {
		L = H
		N = n
		O = d
		P = e
		Q = f
		goto c
	}
	if c&3 != 0 {
		L = H
		N = n
		O = d
		P = e
		Q = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		L = I
		N = n
		O = d
		P = e
		Q = f
		goto c
	}
	J = I
	z = base.B2i32(I&16415 != 16389)
	goto s
t:
	at = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
ac:
	goto w
ab:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bH = m.G1
	if bH == au {
		q = c
		r = J
		s = z
		t = d
		u = e
		v = f
		w = au
		goto a
	}
	goto ac
x:
	m.StepsLeft = b - 1
	Fn3962(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		q = c
		r = J
		s = z
		t = d
		u = e
		v = f
		w = 2
		goto a
	}
	goto y
z:
	av = 0
	aw = av
	o = c + 12
	ax = av
	A = c + 20
	goto A
C:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&8192 == 0 {
		goto ad
	}
	if uint32(int32(uint32(az)>>15)&127) <= uint32(g) {
		R = c
		goto b
	}
	aA = o
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(aA+p)))
	K = bO
	goto D
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM <= g {
		R = c
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = bN
	goto ae
E:
	m.StepsLeft = b - 1
	bQ = Fn11038(m, K)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		q = c
		r = g
		s = o
		t = K
		u = p
		v = A
		w = 3
		goto a
	}
	B = bQ
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, c, g, B)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = c
		r = g
		s = o
		t = B
		u = p
		v = A
		w = 4
		goto a
	}
	goto H
I:
	g = g + 1
	ay = B
	p = p + 4
	goto B
J:
	m.StepsLeft = b - 1
	Fn5185(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = c
		r = L
		s = N
		t = O
		u = P
		v = Q
		w = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b
	return R
}
func Fn4123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, w, bx, by, bz, bA, bB, c, i, as, at int32
	var D, bC, bD, bE, bF, bG, bH, bI, h, bJ, bK, au, E, F, bL, bM int32
	var av, bN, bO, aw, j, bP, G, bQ, ax, ay, az, bR, aA, d, e, bS int32
	var bT, aB, bU, H, bV, I, bW, bX, x, y, bY, aC, bZ, J, b0, b1 int32
	var b2, b3, b4, k, b5, b6, b7, b8, b9, ca, l, K, L, aD, aE, aF int32
	var cb, cc, cd, ce, cf, cg, ch, ac, ci, cj, N, aG, aH, ck, cl, cm int32
	var O, z, ad, cn, aI, aJ, co, cp, f, cq, cr, aK, n, ae, P, af int32
	var cs, aL, aM, aN, aO, ct, aP, aQ, aR, aS, aT, cu, aU, cv, cw, aV int32
	var aW, aX, aY, aZ, cx, cy, cz, cA, cB, cC, o, cD, cE, cF, a0, cG int32
	var ag, cH, Q, cI, a1, R, cJ, ah, cK, cL, cM, cN, cO, p, cP, cQ int32
	var cR, cS, cT, cU, ai, S, T, U, a2, a3, cV, cW, cX, cY, cZ, c0 int32
	var c1, aj, c2, c3, ak, a4, c4, c5, c6, V, W, al, c7, a5, a6, c8 int32
	var c9, g, da, db, a7, X, Y, am, dc, a8, a9, ba, dd, bb, bc, bd int32
	var be, de, bf, df, dg, bg, bh, bi, bj, dh, di, dj, dk, dl, dm, q int32
	var dn, do, dp, bk, dq, A, dr, bl, bm, Z, aa, ds, bn, dt, du, an int32
	var dv, ab, ao, ap, aq, dw, bo, bp, bq, br, dx, dy, ar, dz, dA, dB int32
	var r, s, t, u, v, dC, dD, dE, dF, dG, dH, B, dI, dJ, dK int32
	C = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	c = l0
	i = l1
	as = C
	at = C
	D = C
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	h = C
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	E = as
	F = at
n:
	bL = m.G1
	if bL|E != 0 {
		goto o
	}
	j = i >> 1
p:
	bP = m.G1
	if bP != 0 {
		goto q
	}
	G = base.B2i32(j < 0)
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	d = G
	e = D
t:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	H = c
v:
	bV = m.G1
	if bV != 0 {
		goto w
	}
	I = base.B2i32(H != 2)
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	x = H
	y = I
z:
	bY = m.G1
	if y != 0 {
		goto A
	}
	aC = 1
B:
	if aC != 0 {
		goto C
	}
	Q = x
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	R = y
F:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	A = Q
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	Z = R
	aa = d
J:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	an = e
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
N:
	ab = A
	ao = Z
	ap = aa
	aq = an
d:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	bo = ab
	bp = ao
	bq = ap
	br = aq
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
	ar = bo
R:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	dB = m.G1
	if dB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bx
	i = bB
	as = by
	at = bz
	D = bA
	goto j
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = v
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = u
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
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
	bK = m.G0
	au = bK - 16
	m.G0 = au
	E = base.B2i32(i&1 == 0)
	F = au
	goto n
o:
	bM = m.G1
	av = 0
	if base.B2i32(bM == av)|base.B2i32(h == av) != 0 {
		goto V
	}
	aw = i
W:
	j = aw
	goto p
V:
	m.StepsLeft = b - 1
	bN = Fn7412(m, i)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		r = c
		s = i
		t = E
		u = D
		v = 0
		goto a
	}
	aw = bN
	goto W
q:
	G = E
	goto r
s:
	if G != 0 {
		bo = c
		bp = j
		bq = G
		br = D
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = 0
	az = base.B2i32(ax&8192 == ay)
	if az == ay {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = bR
Y:
	d = aA
	e = az
	goto t
X:
	aA = int32(uint32(ax)>>15) & 127
	goto Y
u:
	m.StepsLeft = b - 1
	bT = Fn4000(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		r = c
		s = j
		t = d
		u = e
		v = aB
		goto a
	}
	H = bT
	goto v
w:
	I = j
	goto x
y:
	if I != 0 {
		ab = H
		ao = I
		ap = d
		aq = e
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, _consts[49]))
	x = bX
	y = 0
	goto z
A:
	aC = bY
	goto B
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 2) != 0 {
		goto Z
	}
	ag = x
aa:
	cH = m.G1
	if cH == 0 {
		ab = ag
		ao = y
		ap = d
		aq = e
		goto d
	}
	Q = ag
	goto D
Z:
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	l = x
	K = 8199
	L = 24
	aD = J
	aE = J
	aF = J
ac:
	cb = m.G1
	if cb == 2 {
		goto ad
	}
	ac = J
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	O = aD
	z = aE
	ad = aF
ag:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(ac == aI) != 0 {
		goto ah
	}
	f = L
ai:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f&3 != 0 {
		ae = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n&31 != 26 {
		ae = n
		goto b
	}
	if n&127002 == 53274 {
		ae = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n & -131078
	aM = n
	aN = aK
	aO = z
ak:
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aP = aM
	aQ = aN
	aR = aO
	aS = base.B2i32(ct&64 == 0)
al:
	if aS != 0 {
		goto am
	}
	aT = 1
an:
	if aT != 0 {
		goto ao
	}
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cG = m.G1
	if cG == 1 {
		r = x
		s = y
		t = d
		u = e
		v = 2
		goto a
	}
	ag = a0
	goto aa
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = b5
	K = ca
	L = b6
	aD = b7
	aE = b8
	aF = b9
	goto ac
f:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aZ
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ad
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	a0 = 0
	goto e
ad:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ac = ch
	goto ae
af:
	cj = m.G0
	N = cj - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aG = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aG
	aH = 12
	ck = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+aH)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+328)))
	O = N
	z = cm
	ad = N + aH
	goto ag
ah:
	aJ = 1
	m.StepsLeft = b - 1
	co = Fn5604(m, z, l, K, aJ, L, ad)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aJ {
		aV = l
		aW = K
		aX = L
		aY = z
		aZ = 0
		goto f
	}
	f = co
	goto ai
aj:
	aP = l
	aQ = K
	aR = z
	aS = l
	goto al
b:
	P = int32(uint32(aK-12) >> 2)
	af = 127
	cs = base.B2i32(uint32(P) < uint32(af))
	if uint32(P) < uint32(af) {
		goto ar
	}
	aL = af
as:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aL<<19 | 1610612736
	aM = ae
	aN = P
	aO = cs
	goto ak
ar:
	aL = P
	goto as
am:
	aT = cq
	goto an
ao:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(ac == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn5605(m, f)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cv = m.G1
	if cv == aU {
		aV = aP
		aW = aQ
		aX = f
		aY = aR
		aZ = aU
		goto f
	}
	goto au
aq:
	m.G0 = O + 16
	a0 = f
	goto e
E:
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a1
	R = a1
	goto F
G:
	ah = 0
	cK = m.G1
	if cK == 2 {
		goto av
	}
	ai = R
	S = Q
	T = 7
	U = 24
	a2 = ah
	a3 = ah
aw:
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	aj = ah
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	V = ai
	W = a2
	al = a3
aA:
	c7 = m.G1
	a5 = 0
	if base.B2i32(c7 == a5)|base.B2i32(aj == a5) != 0 {
		goto aB
	}
	g = V
aC:
	da = m.G1
	db = m.G1
	if db != 0 {
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if g&3 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&31 != 26 {
		goto c
	}
	if X&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X & -131078
	a9 = X
	ba = a7
aE:
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bb = a9
	bc = ba
	bd = base.B2i32(dd&64 == 0)
aF:
	if bd != 0 {
		goto aG
	}
	be = 1
aH:
	if be != 0 {
		goto aI
	}
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		r = Q
		s = R
		t = d
		u = e
		v = 3
		goto a
	}
	A = bk
	goto H
av:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = cP
	S = cU
	T = cQ
	U = cR
	a2 = cS
	a3 = cT
	goto aw
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bj
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = al
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 24
	bk = 0
	goto g
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aj = c1
	goto ay
az:
	c3 = m.G0
	ak = c3 - 16
	m.G0 = ak
	a4 = 12
	c4 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+a4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+328)))
	V = c6
	W = ak
	al = ak + a4
	goto aA
aB:
	a6 = 1
	m.StepsLeft = b - 1
	c8 = Fn5604(m, V, S, T, a6, U, al)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a6 {
		bg = V
		bh = T
		bi = U
		bj = 0
		goto h
	}
	g = c8
	goto aC
aD:
	bb = T
	bc = U
	bd = S
	goto aF
c:
	Y = int32(uint32(a7-12) >> 2)
	am = 127
	dc = base.B2i32(uint32(Y) < uint32(am))
	if uint32(Y) < uint32(am) {
		goto aL
	}
	a8 = am
aM:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a8<<19 | 1610612736
	a9 = dc
	ba = Y
	goto aE
aL:
	a8 = Y
	goto aM
aG:
	be = da
	goto aH
aI:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(aj == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn5605(m, g)
	a = m.M
	b = m.StepsLeft
	bf = 1
	df = m.G1
	if df == bf {
		bg = g
		bh = bb
		bi = bc
		bj = bf
		goto h
	}
	goto aO
aK:
	m.G0 = W + 16
	bk = g
	goto g
I:
	bl = A + 20
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = A + 12
	*(*int64)(unsafe.Add(a, uint32(bm))) = 0
	Z = bl
	aa = bm
	goto J
K:
	bn = 4
	m.StepsLeft = b - 1
	dt = Fn5704(m, 0, bn)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = A
		s = Z
		t = aa
		u = e
		v = bn
		goto a
	}
	an = dt
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = an
	goto N
O:
	m.G0 = F + 16
	m.StepsLeft = b
	return ab
Q:
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = dy
	goto R
S:
	m.StepsLeft = b - 1
	Fn5041(m, ar, 25254351, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = ar
		s = bp
		t = bq
		u = br
		v = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4140(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, l, O, P int32
	var Q, R, S, az, aA, aB, aC, aD, aE, aF, n, aG, aH, T, E, F int32
	var aI, G, aJ, U, d, b, f, i, e, j, V, aK, o, aL, W, H int32
	var aM, X, aN, aO, Y, aP, aQ, p, aR, aS, q, Z, aa, ab, r, s int32
	var ac, I, ad, ae, af, t, u, v, aT, w, x, y, aU, aV, aW, ag int32
	var J, ah, aX, ai, aY, aZ, a0, a1, a2, aj, a3, a4, K, ak, a5, a6 int32
	var a7, a8, a9, ba, bb, al, bc, bd, z, be, L, N, bf, am, bg, bh int32
	var bi, bj, bk, bl, bm, bn, an, bo, bp, bq, br, bs, A, B, C, D int32
	var bt, bu, bv, bw, bx, by, k, bz, bA, bB int32
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	l = l0
	O = g
	P = g
	Q = g
	R = g
	S = g
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	n = g
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	d = l
	b = O
	f = P
	i = Q
	e = R
	j = S
	V = g
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	o = f
k:
	aL = m.G1
	if o != 0 {
		goto l
	}
	W = 1
m:
	H = 0
	aM = m.G1
	if base.B2i32(aM == H)|base.B2i32(n == H) != 0 {
		goto n
	}
	X = H
o:
	if X != 0 {
		goto p
	}
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	ad = d
	ae = o
	af = e
u:
	t = ad
	u = ae
	v = af
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	w = t
	x = u
	y = v
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ag = w
	J = x
	ah = y
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = at
	O = au
	P = av
	Q = ay
	R = aw
	S = ax
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = D
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = i
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = c
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	n = aF
	goto g
h:
	aH = m.G0
	T = aH - 16
	m.G0 = T
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F&8192 != 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E+12)))
	G = aI
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	U = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = U
	b = E
	f = F
	i = aJ
	e = G
	j = T
	V = base.B2i32(G <= U)
	goto i
D:
	G = int32(uint32(F)>>15) & 127
	goto E
j:
	if V != 0 {
		t = d
		u = f
		v = e
		goto b
	}
	if i <= d {
		t = d
		u = f
		v = e
		goto b
	}
	if b == 0 {
		w = d
		x = f
		y = e
		goto c
	}
	if f&2048|b&3 != 0 {
		w = d
		x = f
		y = e
		goto c
	}
	o = base.B2i32(f&16415 != 16389)
	goto k
l:
	W = aL
	goto m
n:
	X = W
	goto o
p:
	m.StepsLeft = c - 1
	Fn9522(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = d
		B = o
		C = e
		D = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = c - 1
	Fn3962(m, b)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		A = d
		B = o
		C = e
		D = Y
		goto a
	}
	goto s
t:
	if i < e {
		goto F
	}
	ab = 0
G:
	r = d + ab
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = 0
	I = base.B2i32(s&8192 == ac)
	if I == ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	ad = r
	ae = I
	af = s
	goto u
F:
	p = e - i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR&32 != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = aS
J:
	if 1073741824 <= uint32(p) {
		ag = d
		J = p
		ah = q
		goto z
	}
	Z = p << 2
	if Z != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	ab = p
	goto G
I:
	q = b + 12
	goto J
K:
	aa = 2
	base.MemoryCopy(m, d<<(uint(aa)%32)+q, i<<(uint(aa)%32)+q, Z)
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = s&-4161537 | r<<15
	t = r
	u = I
	v = s
	goto b
v:
	m.G0 = j + 16
	m.StepsLeft = c
	return b
w:
	m.StepsLeft = c - 1
	Fn5185(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		A = w
		B = x
		C = y
		D = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ai = 0
	aY = m.G1
	if aY == 2 {
		goto M
	}
	K = 4
	ak = ai
N:
	a5 = m.G1
	if a5 == 2 {
		goto O
	}
	al = ai
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	L = K
	N = ak
R:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(al == am) != 0 {
		goto S
	}
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	br = m.G1
	if br == 1 {
		A = ag
		B = J
		C = ah
		D = 3
		goto a
	}
	goto B
M:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	K = a3
	ak = a4
	goto N
W:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = N
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto V
O:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	al = bb
	goto P
Q:
	bd = m.G0
	z = bd - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	L = be
	N = z
	goto R
S:
	m.StepsLeft = c - 1
	Fn5041(m, L, 25349861, N)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, g, h, s, t, u, L, N, O, v, w, P, x, aw int32
	var ax, ay, az, aA, aB, aC, n, aD, aE, Q, aF, i, y, o, z, aG int32
	var R, aH, aI, e, aJ, l, S, p, T, j, U, q, aK, aL, aM, V int32
	var aN, A, aO, aP, W, k, r, aQ, aR, X, aS, aT, Y, Z, aa, B int32
	var ab, ac, ad, aU, C, ae, aV, aW, aX, aY, aZ, D, E, F, G, H int32
	var I, J, K, a0, a1, a2, a3, a4, a5, d, a6, a7, a8 int32
	_ = aW
	f = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	g = l0
	h = l1
	s = l2
	t = f
	u = f
	L = f
	N = f
	O = f
	v = f
	w = f
	P = f
	x = f
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	n = f
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	i = L
	y = N
	o = O
	z = P
h:
	aG = m.G1
	R = 0
	if base.B2i32(aG == R)|base.B2i32(n == R) != 0 {
		goto i
	}
	e = u
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	l = o
	S = w
	p = x
l:
	T = t
	j = y
	U = v
	q = S
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto n
	}
	k = T
	r = U
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
a:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	ab = j
	ac = r
	ad = q
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	ae = k
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 48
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
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ak
	h = av
	s = al
	t = am
	u = an
	L = ao
	N = aq
	O = ar
	v = ap
	w = as
	P = at
	x = au
	goto d
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = K
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 48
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
	n = aC
	goto f
g:
	aE = m.G0
	Q = aE - 16
	m.G0 = Q
	aF = *(*int32)(unsafe.Add(a, _consts[49]))
	i = Q
	y = 0
	o = aF
	z = g + 12
	goto h
i:
	m.StepsLeft = b - 1
	aH = Fn3969(m, o, h)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		D = t
		E = u
		F = y
		G = o
		H = v
		I = w
		J = x
		K = 0
		goto b
	}
	e = aH
	goto j
k:
	l = e + 12
	S = h
	p = g + 20
	goto l
n:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aL&32 != 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	V = aM
A:
	aN = *(*int32)(unsafe.Add(a, uint32(s+j)))
	A = *(*int32)(unsafe.Add(a, uint32(V+aN<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aO&32 != 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+20)))
	W = aP
C:
	*(*int32)(unsafe.Add(a, uint32(W+j))) = A
	k = A
	r = base.B2i32(A == 0)
	goto o
z:
	V = z
	goto A
B:
	W = l
	goto C
p:
	if r != 0 {
		goto a
	}
	if k&3 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5611(m, e, k)
	a = m.M
	b = m.StepsLeft
	X = 1
	aS = m.G1
	if aS == X {
		D = k
		E = e
		F = j
		G = l
		H = r
		I = q
		J = p
		K = X
		goto b
	}
	goto a
s:
	Y = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = j + 4
	B = q - 1
	if B != 0 {
		T = k
		j = aa
		U = Z
		q = B
		goto m
	}
	ab = aa
	ac = Z
	ad = B
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&8192 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
E:
	ae = C
	goto v
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = C&-4161537 | h<<15
	goto E
w:
	m.StepsLeft = b - 1
	aW = Fn11038(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		D = ae
		E = e
		F = ab
		G = l
		H = ac
		I = ad
		J = p
		K = 2
		goto b
	}
	goto x
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.G0 = i + 16
	m.StepsLeft = b
	return base.B2i32(aZ == 0)
}
func Fn4564(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, au, av, aw, ax, ay, y, az, aA, aB, aC, c, V, p, k, aD int32
	var aE, aF, aG, aH, aI, aJ, l, aK, z, aL, W, X, aM, A, aN, Y int32
	var aO, e, Z, aP, n, aQ, aR, I, aS, aT, aa, J, B, K, aU, ab int32
	var aV, aW, q, aX, aY, ac, o, h, f, aZ, d, a0, ad, a1, a2, a3 int32
	var a4, a5, a6, a7, g, a8, a9, ba, bb, bc, bd, be, ae, bf, af, bg int32
	var bh, bi, ag, bj, bk, ah, ai, bl, bm, bn, bo, bp, bq, aj, br, bs int32
	var bt, bu, bv, ak, al, bw, i, bx, C, by, bz, bA, r, bB, D, bC int32
	var bD, E, L, bE, bF, am, N, O, bG, P, bH, bI, bJ, bK, bL, Q int32
	var bM, bN, bO, F, an, ao, bP, bQ, bR, bS, bT, bU, bV, ap, bW, bX int32
	var R, S, T, bY, aq, bZ, b0, ar, b1, b2, b3, b4, b5, b6, b7, U int32
	var b8, b9, ca, as, cb, G, cc, cd, ce, cf, at, j, cg, s, t, u int32
	var v, w, ch, ci, cj, ck, cl, cm, H, cn, co, cp int32
	x = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	c = l0
	V = x
	p = x
	k = x
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	l = x
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	z = base.B2i32(c == 0)
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	J = z
	B = p
	K = k
o:
	aU = m.G1
	ab = 0
	if base.B2i32(aU == ab)|base.B2i32(l == ab) != 0 {
		goto p
	}
	q = J
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	ac = B
s:
	o = q
	h = ac
	f = K
b:
	aZ = m.G1
	if aZ != 0 {
		goto t
	}
	d = -1
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	i = h
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	C = c
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	r = f
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	N = C
	O = r
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	G = N
E:
	cc = m.G1
	if cc|G == 0 {
		j = d
		goto a
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
	at = d
G:
	j = at
a:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = az
	V = aC
	p = aA
	k = aB
	goto i
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = w
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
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
	l = aJ
	goto k
l:
	z = V
	goto m
n:
	if z != 0 {
		o = z
		h = p
		f = k
		goto b
	}
	W = c & 3
	if W != 0 {
		o = W
		h = p
		f = k
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = base.B2i32(X&31 != 12)
	if X&31 != 12 {
		o = aM
		h = p
		f = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = base.B2i32(A&-2 != 27746960)
	if A&-2 != 27746960 {
		o = A
		h = aN
		f = k
		goto b
	}
	Y = c + 20
	if A&1 == 0 {
		goto I
	}
	e = Y
J:
	Z = 0
	if e != 0 {
		goto K
	}
	n = Z
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if n < aQ {
		goto M
	}
	I = Z
N:
	aS = base.B2i32(I != e)
	if I != e {
		o = n
		h = e
		f = aS
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+68)))
	aa = *(*int32)(unsafe.Add(a, uint32(aT&16777215<<4)+uint32(_consts[53])))
	if aa != 0 {
		j = n
		goto a
	}
	J = n
	B = e
	K = aa
	goto o
I:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = aO
	goto J
K:
	aP = *(*int32)(unsafe.Add(a, uint32(e+68)))
	n = aP & 16777215
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(n<<4)+uint32(_consts[54])))
	I = aR
	goto N
p:
	m.StepsLeft = b - 1
	aV = Fn4565(m, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		s = c
		t = J
		u = B
		v = K
		w = 0
		goto c
	}
	q = aV
	goto q
r:
	aY = base.B2i32(0 <= q)
	if 0 <= q {
		j = q
		goto a
	}
	ac = aY
	goto s
t:
	d = o
	goto u
v:
	ad = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	g = c
P:
	a8 = m.G1
	if a8 == 2 {
		goto Q
	}
	ae = ad
R:
	bf = m.G1
	if bf != 0 {
		goto S
	}
	af = base.B2i32(g == 0)
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
V:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(ae == ag) != 0 {
		goto W
	}
	ah = g
X:
	ai = ah
Y:
	bl = m.G1
	if bl == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bw = m.G1
	if bw == al {
		s = c
		t = d
		u = h
		v = f
		w = al
		goto c
	}
	i = ak
	goto w
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto P
aa:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + aj
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = g
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + aj
	ak = 0
	goto d
Q:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto R
S:
	af = ad
	goto T
U:
	if af != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh&31 == 5 {
		ai = g
		goto Y
	}
e:
	goto V
W:
	m.StepsLeft = b - 1
	bj = Fn7630(m, g, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto aa
	}
	ah = bj
	goto X
Z:
	ak = ai
	goto d
x:
	if i == 2 {
		j = d
		goto a
	}
	C = 0
	goto y
z:
	m.StepsLeft = b - 1
	bz = Fn4566(m, i)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		s = C
		t = d
		u = i
		v = f
		w = 2
		goto c
	}
	r = bz
	goto A
B:
	if r < 0 {
		E = C
		L = r
		goto f
	}
	D = r & 16777215
	bC = *(*int32)(unsafe.Add(a, _consts[52]))
	if bC <= D {
		E = 0
		L = D
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[54])))
	E = bD
	L = D
f:
	bE = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if bE != 1 {
		j = d
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E+71))))
	am = bF & 1
	if am != 0 {
		j = d
		goto a
	}
	N = am
	O = L
	goto C
D:
	P = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	F = i
	an = P
	ao = P
ac:
	bP = m.G1
	if bP == 2 {
		goto ad
	}
	ap = P
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	S = an
	T = ao
ag:
	bY = m.G1
	aq = 0
	if base.B2i32(bY == aq)|base.B2i32(ap == aq) != 0 {
		goto ah
	}
	ar = F
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = m.G1
	if cb == 1 {
		s = N
		t = d
		u = i
		v = O
		w = 3
		goto c
	}
	G = as
	goto E
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	F = bM
	an = bO
	ao = bN
	goto ac
ak:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = F
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	as = 0
	goto g
ad:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ap = bV
	goto ae
af:
	bX = m.G0
	R = bX - 16
	m.G0 = R
	S = R + 12
	T = R
	goto ag
ah:
	m.StepsLeft = b - 1
	bZ = Fn9583(m, F, S)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ak
	}
	ar = bZ
	goto ai
aj:
	m.G0 = T + 16
	as = ar
	goto g
F:
	m.StepsLeft = b - 1
	ce = Fn4567(m, G)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		s = G
		t = d
		u = i
		v = O
		w = 4
		goto c
	}
	at = ce
	goto G
H:
	m.StepsLeft = b
	return j
}
func Fn4603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, d, c, G int32
	var w, H, r, ah, ai, aj, ak, al, am, an, e, ao, I, J, D, g int32
	var ap, K, aq, ar, s, as, at, L, au, t, av, aw, ax, x, ay, az int32
	var y, u, aA, aB, aC, z, aD, N, aE, aF, v, aG, aH, O, A, E int32
	var B, aI, aJ, aK, C, aL, P, aM, aN, h, Q, R, aO, aP, S, T int32
	var U, F, aQ, aR, aS, V, aT, i, j, k, l, n, o, aU, aV, aW int32
	var aX, aY, aZ, p, a0, a1, a2 int32
	q = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	c = l1
	G = q
	w = q
	H = q
	r = q
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = q
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	D = G
	g = H
i:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(e == K) != 0 {
		goto j
	}
	s = D
k:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	t = w
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto n
	}
	x = s
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	y = x
	u = r
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
	z = d
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	A = z
	E = y
	B = t
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
	C = c
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	T = A
	U = C
	F = E
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	V = F
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ab
	c = ag
	G = ac
	w = ad
	H = ae
	r = af
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 24
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto g
h:
	I = m.G0
	J = I - 16
	m.G0 = J
	D = I
	g = J
	goto i
j:
	m.StepsLeft = b - 1
	aq = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = d
		j = c
		k = D
		l = w
		n = r
		o = 0
		goto a
	}
	s = aq
	goto k
l:
	m.StepsLeft = b - 1
	at = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		i = d
		j = c
		k = s
		l = w
		n = r
		o = L
		goto a
	}
	t = at
	goto m
n:
	m.StepsLeft = b - 1
	aw = Fn4602(m, d, c, s, t)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = d
		j = c
		k = s
		l = t
		n = r
		o = 2
		goto a
	}
	x = aw
	goto o
p:
	if x != 0 {
		V = x
		goto C
	}
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	y = 0
	u = az
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = d
		j = c
		k = y
		l = t
		n = u
		o = 3
		goto a
	}
	z = aB
	goto s
t:
	if z < 0 {
		v = y
		goto b
	}
	N = z & 16777215
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	if aE <= N {
		v = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[54])))
	v = aF
b:
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	if aG != v {
		goto E
	}
	O = 25360722
F:
	A = 0
	E = v
	B = O
	goto u
E:
	aH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	O = aH
	goto F
v:
	m.StepsLeft = b - 1
	aJ = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = A
		j = c
		k = E
		l = B
		n = u
		o = 4
		goto a
	}
	C = aJ
	goto w
x:
	if C < 0 {
		h = A
		goto c
	}
	P = C & 16777215
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	if aM <= P {
		h = 0
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[54])))
	h = aN
c:
	Q = 25360722
	R = *(*int32)(unsafe.Add(a, _consts[55]))
	aO = base.B2i32(R == h)
	if R == h {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = aP
H:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	T = h
	U = Q
	F = aO
	goto y
G:
	S = Q
	goto H
z:
	m.StepsLeft = b - 1
	Fn5041(m, u, 25203596, g)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = T
		j = U
		k = F
		l = B
		n = u
		o = 5
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return V
}
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aX, aY, aZ, a0, a1, o, a2, a3, a4, a5, a6, a7, d, e, Q int32
	var R, B, S, a8, a9, ba, bb, bc, bd, be, f, bf, an, ao, bg, bh int32
	var bi, bj, bk, bl, bm, ap, bn, bo, bp, bq, br, bs, bt, aq, bu, bv int32
	var C, bw, ar, as, bx, by, at, bz, bA, bB, bC, bD, bE, au, bF, bG int32
	var bH, bI, bJ, av, bK, v, bL, bM, D, bN, T, bO, bP, bQ, bR, bS int32
	var w, bT, bU, bV, bW, bX, U, V, E, aw, ax, bY, bZ, b0, b1, b2 int32
	var b3, b4, ay, b5, b6, W, az, b7, b8, b9, X, Y, ca, aA, cb, cc int32
	var aB, cd, ce, cf, cg, ch, ci, cj, x, ck, cl, cm, aC, aD, cn, p int32
	var co, aE, cp, cq, aF, y, cr, cs, ct, q, cu, r, cv, F, cw, G int32
	var H, aG, c, Z, I, cx, aa, cy, cz, cA, cB, cC, J, cD, cE, cF int32
	var cG, ab, K, aH, aI, cH, cI, cJ, cK, cL, cM, cN, aJ, cO, cP, ac int32
	var aK, ad, ae, cQ, aL, aM, cR, cS, aN, cT, cU, cV, cW, cX, cY, cZ int32
	var L, c0, c1, c2, aO, c3, s, c4, c5, c6, c7, c8, aP, z, t, g int32
	var c9, da, N, db, O, dc, dd, af, de, ag, aQ, aR, df, aS, dg, dh int32
	var di, dj, dk, ah, dl, dm, dn, P, ai, aj, do, dp, dq, dr, ds, dt int32
	var du, ak, dv, aT, dw, dx, al, dy, aU, dz, dA, aV, aW, dB, dC, dD int32
	var dE, dF, dG, am, dH, dI, dJ, dK, dL, h, i, j, k, l, n, dM int32
	var dN, dO, dP, dQ, dR, u, dS, dT, dU int32
	var dV float64
	A = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	d = l0
	e = l1
	Q = l2
	R = A
	B = A
	S = A
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	f = A
k:
	bf = m.G1
	an = 0
	if base.B2i32(bf == an)|base.B2i32(f == an) != 0 {
		goto l
	}
	v = S
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	D = R
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	p = B
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	y = D
s:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	q = p
u:
	cu = m.G1
	if cu != 0 {
		goto v
	}
	r = base.B2i32(2 <= uint32(d))
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	F = d
y:
	cw = m.G1
	if cw == 0 {
		goto z
	}
	c = F
	Z = e
	I = y
A:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	s = Z
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aP = I
G:
	z = c
	t = s
	g = aP
b:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	N = z
I:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	af = N
K:
	de = m.G1
	if de == 0 {
		goto L
	}
	ag = af
	aQ = t
	aR = g
M:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = a2
	e = a7
	Q = a3
	R = a4
	B = a5
	S = a6
	goto i
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = n
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 24
	m.StepsLeft = b
	return 0
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = be
	goto k
l:
	ao = 0
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	ap = ao
R:
	bn = m.G1
	if bn == 2 {
		goto S
	}
	aq = ao
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	C = ap
V:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(aq == ar) != 0 {
		goto W
	}
	at = C
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		h = d
		i = e
		j = R
		k = B
		l = S
		n = 0
		goto a
	}
	v = av
	goto m
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ap = bm
	goto R
Z:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = as
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + au
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + au
	av = 0
	goto d
S:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aq = bt
	goto T
U:
	bv = *(*int32)(unsafe.Add(a, _consts[56]))
	C = bv
	goto V
W:
	as = 0
	m.StepsLeft = b - 1
	bx = Fn8058(m, C, as)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto Z
	}
	at = bx
	goto X
Y:
	av = at
	goto d
n:
	bM = *(*int32)(unsafe.Add(a, _consts[57]))
	D = bM
	goto o
p:
	T = 0
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	U = D
	V = 8
	E = 27747352
	aw = T
	ax = T
ab:
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	ay = T
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	X = aw
	Y = ax
af:
	ca = m.G1
	aA = 0
	if base.B2i32(ca == aA)|base.B2i32(ay == aA) != 0 {
		goto ag
	}
	aB = E
ah:
	cd = m.G1
	if cd == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	cn = m.G1
	if cn == aD {
		h = d
		i = e
		j = D
		k = B
		l = v
		n = aD
		goto a
	}
	p = aC
	goto q
aa:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	U = bT
	V = bU
	E = bV
	aw = bX
	ax = bW
	goto ab
aj:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = X
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	aC = 0
	goto e
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ay = b4
	goto ad
ae:
	b6 = m.G0
	W = b6 - 16
	m.G0 = W
	m.StepsLeft = b - 1
	az = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	b7 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+328)))
	X = b9
	Y = W
	goto af
ag:
	m.StepsLeft = b - 1
	cb = Fn5618(m, X, U, V, E)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto aj
	}
	aB = cb
	goto ah
ai:
	m.G0 = Y + 16
	aC = aB
	goto e
r:
	aE = p + 20
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if cp&1 != 0 {
		goto ak
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cq
al:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 10
	y = 2
	goto s
ak:
	aF = aE
	goto al
t:
	m.StepsLeft = b - 1
	cs = Fn4962(m, p, v)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = d
		i = e
		j = y
		k = p
		l = v
		n = 2
		goto a
	}
	q = cs
	goto u
v:
	r = v
	goto w
x:
	if r != 0 {
		ag = d
		aQ = e
		aR = y
		goto M
	}
	F = base.B2i32(d == 0)
	goto y
z:
	if F != 0 {
		z = F
		t = e
		g = y
		goto b
	}
	G = 2
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(H == G)
	if H == G {
		z = H
		t = aG
		g = G
		goto b
	}
	c = H
	Z = aG
	I = G
	goto A
B:
	aa = 0
	cy = m.G1
	if cy == 2 {
		goto am
	}
	ab = c
	K = 3569
	aH = aa
	aI = aa
an:
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	aJ = aa
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	ad = aH
	ae = aI
ar:
	cQ = m.G1
	aL = 0
	if base.B2i32(cQ == aL)|base.B2i32(aJ == aL) != 0 {
		goto as
	}
	aN = K
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		h = c
		i = Z
		j = I
		k = q
		l = r
		n = 3
		goto a
	}
	s = aO
	goto C
am:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	cE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ab = cD
	K = cE
	aH = cG
	aI = cF
	goto an
av:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aM
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ab
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ad
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	aO = 0
	goto f
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aJ = cN
	goto ap
aq:
	cP = m.G0
	ac = cP - 16
	m.G0 = ac
	aK = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK
	ad = aK
	ae = ac
	goto ar
as:
	aM = 0
	m.StepsLeft = b - 1
	cR = Fn10852(m, ad, ab, K, aM)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto av
	}
	aN = cR
	goto at
au:
	m.G0 = ae + 16
	aO = aN
	goto f
D:
	if s != 0 {
		goto aw
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5&31 != 4 {
		goto c
	}
	dV = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_ne(dV, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	z = c
	t = s
	g = c
	goto b
aw:
	z = c
	t = s
	g = c
	goto b
c:
	goto E
F:
	m.StepsLeft = b - 1
	c7 = Fn7632(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = c
		i = s
		j = I
		k = q
		l = r
		n = 4
		goto a
	}
	aP = c7
	goto G
H:
	da = *(*int32)(unsafe.Add(a, _consts[58]))
	N = da
	goto I
J:
	O = 0
	m.StepsLeft = b - 1
	dc = Fn4877(m, Q, q, N, O, O, O, g, O)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		h = N
		i = t
		j = g
		k = q
		l = r
		n = 5
		goto a
	}
	af = dc
	goto K
L:
	m.StepsLeft = b
	return af
N:
	aS = 0
	dg = m.G1
	if dg == 2 {
		goto ax
	}
	P = ag
	ai = aS
	aj = 1
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	ak = aS
aA:
	dv = m.G1
	aT = 0
	if base.B2i32(dv == aT)|base.B2i32(ak == aT) != 0 {
		goto aB
	}
	al = P
aC:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(ak == 1) != 0 {
		goto aD
	}
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
aG:
	dK = m.G1
	if dK == 1 {
		h = ag
		i = aQ
		j = aR
		k = q
		l = r
		n = 6
		goto a
	}
	goto O
ax:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	P = dl
	ai = dm
	aj = dn
	goto ay
g:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aW
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aV
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto aG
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
	m.StepsLeft = b - 1
	dw = Fn10805(m, P, ai, aj)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aV = P
		aW = 0
		goto g
	}
	al = dw
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5215(m, al)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dz = m.G1
	if dz == aU {
		aV = al
		aW = aU
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, d, e, p int32
	var aw, P, Q, bw, bx, by, bz, bA, bB, bC, g, bD, z, bE, bF, bG int32
	var ax, R, ay, bH, bI, A, B, q, bJ, S, bK, az, T, bL, bM, bN int32
	var bO, bP, aA, bQ, bR, h, aB, bS, bT, bU, bV, bW, bX, bY, U, bZ int32
	var aC, C, aD, b0, D, b1, aE, b2, b3, V, b4, r, aF, b5, b6, W int32
	var b7, b8, aG, b9, aH, ca, aI, aJ, aK, cb, cc, cd, ce, cf, cg, aL int32
	var ch, ci, cj, X, ck, aM, c, E, cl, cm, cn, aN, i, aO, aP, aQ int32
	var co, s, aR, Y, Z, aa, cp, aS, cq, cr, cs, ct, cu, ab, cv, cw int32
	var cx, F, ac, ad, cy, cz, cA, cB, cC, cD, cE, ae, cF, aT, cG, cH int32
	var af, cI, aU, cJ, cK, aV, aW, cL, cM, cN, cO, cP, cQ, ag, cR, cS int32
	var cT, aX, cU, cV, G, ah, aY, aZ, cW, a0, a1, a2, a3, a4, a5, H int32
	var a6, cX, cY, a7, a8, j, I, ai, aj, cZ, a9, ak, k, l, n, c0 int32
	var c1, ba, al, bb, c2, c3, J, c4, c5, c6, bc, c7, c8, K, c9, da int32
	var db, dc, dd, de, am, df, dg, dh, L, an, N, di, dj, dk, dl, dm int32
	var dn, do, ao, dp, bd, dq, dr, ds, be, dt, du, bf, dv, dw, dx, dy int32
	var dz, dA, ap, dB, dC, dD, bg, dE, bh, dF, dG, aq, dH, dI, dJ, dK int32
	var dL, dM, ar, dN, dO, dP, O, as, at, dQ, dR, dS, dT, dU, dV, dW int32
	var au, dX, bi, dY, dZ, d0, bj, d1, d2, bk, d3, d4, d5, d6, d7, d8 int32
	var av, d9, ea, eb, ec, ed, t, u, v, w, x, ee, ef, eg, eh, ei int32
	var ej, o, ek, el, em int32
	_, _ = ds, d0
	y = 0
	bl = m.G1
	if bl == 2 {
		goto j
	}
	d = l0
	e = l1
	p = l2
	aw = y
	P = y
	Q = y
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	g = y
m:
	bD = m.G1
	if bD != 0 {
		goto n
	}
	z = base.B2i32(d <= 0)
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	A = z
	B = P
	q = Q
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	S = d
s:
	bK = m.G1
	az = 0
	if base.B2i32(bK == az)|base.B2i32(g == az) != 0 {
		goto t
	}
	aM = A
u:
	c = S
	E = aM
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	i = c
	aO = E
	aP = B
	aQ = q
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	Y = aO
	Z = aP
	aa = aQ
z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	G = i
	ah = Y
	aY = Z
	aZ = aa
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	a2 = aY
	a3 = aZ
F:
	a4 = G
	a5 = ah
	H = a2
	a6 = a3
G:
	cX = m.G1
	if cX != 0 {
		goto H
	}
	cY = *(*int32)(unsafe.Add(a, uint32(H<<2+e)))
	a7 = H
	a8 = cY
I:
	j = a7
	I = a5
	ai = a6
	aj = a8
J:
	cZ = m.G1
	if cZ != 0 {
		goto K
	}
	if I == 2 {
		ak = j
		k = aj
		l = ai
		n = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j<<2+e))) = I
	a9 = j + 1
L:
	ak = j
	k = aj
	l = ai
	n = a9
c:
	c0 = m.G1
	if c0 == 0 {
		goto M
	}
	J = ak
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	bc = J
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	K = bc
R:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	bh = K
T:
	dF = m.G1
	if dF == 0 {
		goto U
	}
	aq = bh
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
X:
	ed = m.G1
	if ed == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bq
	e = bv
	p = br
	aw = bs
	P = bt
	Q = bu
	goto k
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = x
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	m.StepsLeft = b
	return 0
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	g = bC
	goto m
n:
	z = aw
	goto o
p:
	if z != 0 {
		i = d
		aO = z
		aP = P
		aQ = Q
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d<<2+e-4)))
	bG = m.G0
	ax = 16
	R = bG - ax
	m.G0 = R
	m.StepsLeft = b - 1
	ay = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ay
	bH = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bI = Fn10785(m, bH)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ax
	A = 2
	B = bF
	q = base.B2i32(bI == 0)
	goto q
r:
	if q != 0 {
		c = d
		E = A
		goto v
	}
	S = d - 1
	goto s
t:
	T = 0
	bL = m.G1
	if bL == 2 {
		goto Z
	}
	h = B
	aB = T
aa:
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	U = T
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	C = aB
	aD = T
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	D = C
ag:
	b1 = m.G1
	aE = 0
	if base.B2i32(b1 == aE)|base.B2i32(U == aE) != 0 {
		goto ah
	}
	V = h
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	r = V
	aF = D
ak:
	b5 = m.G1
	if b5 == 0 {
		goto al
	}
	W = aF
am:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(U == 1) != 0 {
		goto an
	}
	aH = r
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ck = m.G1
	if ck == 1 {
		t = S
		u = A
		v = B
		w = q
		x = 0
		goto a
	}
	aM = X
	goto u
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	h = bQ
	aB = bR
	goto aa
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aK
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	X = 0
	goto b
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	U = bY
	goto ac
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	C = aC
	aD = aC & 32768
	goto ae
af:
	if aD != 0 {
		r = h
		aF = C
		goto ak
	}
	D = int32(uint32(C)>>16) & 15
	goto ag
ah:
	m.StepsLeft = b - 1
	b2 = Fn5961(m, h, D)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aI = h
		aJ = D
		aK = 0
		goto d
	}
	V = b2
	goto ai
aj:
	X = V
	goto b
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	W = b6
	goto am
an:
	m.StepsLeft = b - 1
	b8 = Fn5961(m, r, W)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b9 = m.G1
	if b9 == aG {
		aI = r
		aJ = W
		aK = aG
		goto d
	}
	aH = b8
	goto ao
ap:
	X = aH
	goto b
w:
	cm = base.B2i32(uint32(c) < 4)
	if uint32(c) < 4 {
		G = c
		ah = E
		aY = cm
		aZ = q
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	if cn&-3 != 0 {
		goto aq
	}
	aN = 0
ar:
	a4 = c
	a5 = E
	H = c - 2
	a6 = aN
	goto G
aq:
	aN = 6
	goto ar
y:
	s = 0
	aR = 2
	if s <= i {
		ak = i
		k = aR
		l = s
		n = s
		goto c
	}
	Y = s
	Z = aR
	aa = s
	goto z
A:
	aS = 0
	cq = m.G1
	if cq == 2 {
		goto as
	}
	F = i
	ac = aS
	ad = -1
at:
	cy = m.G1
	if cy == 2 {
		goto au
	}
	ae = aS
av:
	cF = m.G1
	aT = 0
	if base.B2i32(cF == aT)|base.B2i32(ae == aT) != 0 {
		goto aw
	}
	af = F
ax:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ae == 1) != 0 {
		goto ay
	}
az:
	cK = m.G1
	if cK == 0 {
		goto aA
	}
aB:
	aX = 1
	cU = m.G1
	if cU == aX {
		t = i
		u = Y
		v = Z
		w = aa
		x = aX
		goto a
	}
	goto B
as:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	F = cv
	ac = cw
	ad = cx
	goto at
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aW
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	goto aB
au:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ae = cE
	goto av
aw:
	m.StepsLeft = b - 1
	cG = Fn10805(m, F, ac, ad)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aV = F
		aW = 0
		goto e
	}
	af = cG
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5215(m, af)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cJ = m.G1
	if cJ == aU {
		aV = af
		aW = aU
		goto e
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a0 = 0
	a1 = 2
	if G != 3 {
		j = G
		I = ah
		ai = a0
		aj = a1
		goto J
	}
	a2 = a1
	a3 = a0
	goto F
H:
	a7 = a4
	a8 = H
	goto I
K:
	a9 = I
	goto L
M:
	c1 = m.G0
	ba = 16
	al = c1 - ba
	m.G0 = al
	m.StepsLeft = b - 1
	bb = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bb
	c2 = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	c3 = Fn10785(m, c2)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + ba
	J = base.B2i32(c3 != 0)
	goto N
O:
	m.StepsLeft = b - 1
	c5 = Fn10941(m, n, e, J)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		t = J
		u = n
		v = k
		w = l
		x = 2
		goto a
	}
	bc = c5
	goto P
Q:
	c8 = *(*int32)(unsafe.Add(a, _consts[59]))
	K = c8
	goto R
S:
	da = m.G1
	if da == 2 {
		goto aC
	}
	L = p
	an = K
	N = k
aD:
	di = m.G1
	if di == 2 {
		goto aE
	}
	ao = 0
aF:
	dp = m.G1
	bd = 0
	if base.B2i32(dp == bd)|base.B2i32(ao == bd) != 0 {
		goto aG
	}
aH:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ao == 1) != 0 {
		goto aI
	}
aJ:
	du = m.G1
	if du == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dE = m.G1
	if dE == 1 {
		t = K
		u = n
		v = k
		w = l
		x = 3
		goto a
	}
	bh = bg
	goto T
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(am)+8))
	L = df
	an = dg
	N = dh
	goto aD
g:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bf
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = L
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = N
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bg = 0
	goto f
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ao = do
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn10663(m, L)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bf = 0
		goto g
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	ds = Fn10667(m, L, an, N)
	a = m.M
	b = m.StepsLeft
	be = 1
	dt = m.G1
	if dt == be {
		bf = be
		goto g
	}
	goto aJ
aK:
	bg = N
	goto f
U:
	dG = *(*int32)(unsafe.Add(a, _consts[60]))
	aq = dG
	goto V
W:
	dI = m.G1
	if dI == 2 {
		goto aL
	}
	O = p
	as = aq
	at = l
aM:
	dQ = m.G1
	if dQ == 2 {
		goto aN
	}
	au = 0
aO:
	dX = m.G1
	bi = 0
	if base.B2i32(dX == bi)|base.B2i32(au == bi) != 0 {
		goto aP
	}
aQ:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(au == 1) != 0 {
		goto aR
	}
aS:
	d2 = m.G1
	if d2 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ec = m.G1
	if ec == 1 {
		t = aq
		u = n
		v = k
		w = l
		x = 4
		goto a
	}
	goto X
aL:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	dO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	O = dN
	as = dO
	at = dP
	goto aM
i:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bk
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto h
aN:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	au = dW
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10663(m, O)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bk = 0
		goto i
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	d0 = Fn10667(m, O, as, at)
	a = m.M
	b = m.StepsLeft
	bj = 1
	d1 = m.G1
	if d1 == bj {
		bk = bj
		goto i
	}
	goto aS
Y:
	m.StepsLeft = b
	return p
}
func Fn5156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, cq, cr, cs, ct, cu, S, cv, cw, cx, cy, e, d, bp, bq, cz int32
	var cA, cB, cC, cD, cE, cF, h, cG, cH, az, x, T, cI, cJ, cK, br int32
	var aA, bs, cL, cM, y, bt, cN, bu, cO, bv, aB, cP, cQ, cR, cS, cT int32
	var bw, cU, cV, s, bx, cW, cX, cY, cZ, c0, c1, c2, aC, c3, by, U int32
	var bz, c4, V, c5, bA, c6, c7, aD, c8, z, bB, c9, da, aE, db, dc int32
	var bC, dd, bD, de, bE, bF, bG, df, dg, dh, di, dj, dk, bH, dl, dm int32
	var dn, aF, do, W, dp, bI, bJ, dq, bK, dr, X, i, ds, bL, dt, aG int32
	var Y, du, aH, dv, dw, bM, c, aI, j, dx, A, dy, bN, bO, aJ, dz int32
	var aK, dA, dB, dC, dD, dE, aL, dF, dG, dH, Z, bP, aM, dI, dJ, dK int32
	var dL, dM, dN, dO, aa, dP, dQ, bQ, B, dR, bR, dS, dT, C, dU, ab int32
	var dV, ac, dW, dX, dY, ad, dZ, bS, d0, d1, ae, d2, d3, d4, aN, d5 int32
	var d6, d7, aO, aP, aQ, d8, d9, ea, eb, ec, ed, aR, ee, ef, eg, eh int32
	var ei, ej, bT, D, bU, bV, ek, af, el, em, en, eo, ep, ag, eq, er int32
	var es, et, f, bW, bX, l, eu, ev, ew, ex, ey, ez, eA, E, eB, eC int32
	var aS, g, t, eD, bY, bZ, b0, ah, ai, eE, b1, eF, eG, u, eH, eI int32
	var F, G, eJ, eK, b2, eL, aj, eM, eN, eO, v, H, I, eP, eQ, eR int32
	var aT, aU, aV, eS, eT, eU, aW, eV, eW, eX, ak, al, am, an, eY, eZ int32
	var e0, e1, e2, e3, ao, e4, e5, e6, b3, e7, ap, e8, e9, aX, fa, J int32
	var fb, fc, fd, fe, ff, K, fg, fh, fi, fj, fk, k, aY, b4, aZ, a0 int32
	var fl, fm, fn, fo, fp, fq, fr, aq, fs, ft, a1, n, fu, b5, fv, fw int32
	var ar, fx, b6, a2, as, fy, fz, b7, fA, b8, fB, fC, fD, b9, fE, at int32
	var au, L, fF, a3, fG, fH, a4, fI, a5, a6, ca, fJ, fK, a7, a8, fL int32
	var cb, fM, fN, fO, a9, ba, bb, bc, bd, fP, fQ, fR, fS, fT, fU, N int32
	var fV, fW, fX, fY, cc, fZ, O, f0, cd, f1, f2, f3, f4, f5, be, f6 int32
	var f7, f8, P, bf, ce, f9, ga, gb, gc, gd, ge, gf, bg, gg, gh, av int32
	var cf, gi, cg, ch, gj, gk, gl, gm, bh, gn, ci, gp, gq, cj, ck, gr int32
	var gs, gt, gu, gv, gw, bi, gx, gy, gz, gA, gB, w, Q, R, gC, cl int32
	var gD, gE, gF, gG, gH, bj, gI, gJ, gK, aw, bk, bl, gL, gM, gN, gO int32
	var gP, gQ, gR, bm, gS, cm, gT, gU, bn, gV, cn, gW, gX, co, cp, gY int32
	var gZ, g0, g1, g2, g3, bo, g4, g5, g6, g7, g8, o, p, q, r, g9 int32
	var ha, hb, hc, hd, he, ax, hf, hg, hh int32
	_ = fM
	ay = 0
	cq = m.G1
	if cq == 2 {
		goto s
	}
	e = l0
	d = l1
	bp = l2
	bq = ay
t:
	cz = m.G1
	if cz == 2 {
		goto u
	}
	h = ay
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	x = bp
	T = bq
x:
	cI = m.G1
	if cI == 0 {
		goto y
	}
	y = T
	bt = ay
z:
	cN = m.G1
	bu = 0
	if bt&base.B2i32(cN == bu) == bu {
		goto A
	}
	bJ = y
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
	X = e
	i = bJ
D:
	ds = m.G1
	if ds == 0 {
		goto E
	}
	aG = X
	Y = d
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	bM = Y
H:
	c = aG
	aI = bM
	j = i
j:
	dx = m.G1
	if dx != 0 {
		goto I
	}
	A = base.B2i32(c == 0)
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
	aJ = A
L:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	ei = m.G1
	ej = m.G1
	if ej != 0 {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	D = bT
	bU = base.B2i32(bT == 2)
P:
	if bU != 0 {
		goto Q
	}
	bV = 1
R:
	if bV != 0 {
		goto S
	}
	aX = D
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	cc = aX
W:
	fZ = m.G1
	if fZ == 0 {
		goto X
	}
	O = cc
d:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	gB = m.G1
	if gB == 0 {
		goto aa
	}
	w = c
	Q = O
	R = j
b:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	g8 = m.G1
	if g8 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	cw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e = cv
	d = cw
	bp = cx
	bq = cy
	goto t
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = r
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = o
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = q
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 16
	m.StepsLeft = b
	return 0
u:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	h = cF
	goto v
w:
	cH = m.G0
	az = cH - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 2
	x = az
	T = base.B2i32(e <= 0)
	goto x
y:
	if T != 0 {
		w = e
		Q = d
		R = T
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e<<2+d-4)))
	cK = m.G0
	br = 16
	aA = cK - br
	m.G0 = aA
	m.StepsLeft = b - 1
	bs = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bs
	cL = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	cM = Fn10785(m, cL)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + br
	y = cJ
	bt = base.B2i32(cM == 0)
	goto z
A:
	cO = m.G1
	bv = 0
	if base.B2i32(cO == bv)|base.B2i32(h == bv) != 0 {
		goto ae
	}
	W = y
af:
	dp = m.G1
	if dp == 0 {
		goto ag
	}
	bJ = W
	goto B
ae:
	aB = 0
	cP = m.G1
	if cP == 2 {
		goto ah
	}
	s = y
	bx = aB
ai:
	cW = m.G1
	if cW == 2 {
		goto aj
	}
	aC = aB
ak:
	c3 = m.G1
	if c3 == 0 {
		goto al
	}
	U = bx
	bz = aB
am:
	c4 = m.G1
	if c4 == 0 {
		goto an
	}
	V = U
ao:
	c5 = m.G1
	bA = 0
	if base.B2i32(c5 == bA)|base.B2i32(aC == bA) != 0 {
		goto ap
	}
	aD = s
aq:
	c8 = m.G1
	if c8 == 0 {
		goto ar
	}
	z = aD
	bB = V
as:
	c9 = m.G1
	if c9 == 0 {
		goto at
	}
	aE = bB
au:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aC == 1) != 0 {
		goto av
	}
	bD = z
aw:
	de = m.G1
	if de == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		o = e
		p = d
		q = y
		r = 0
		goto a
	}
	W = aF
	goto af
ah:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	cV = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	s = cU
	bx = cV
	goto ai
k:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bG
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	aF = 0
	goto e
aj:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aC = c2
	goto ak
al:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	U = by
	bz = by & 32768
	goto am
an:
	if bz != 0 {
		z = s
		bB = U
		goto as
	}
	V = int32(uint32(U)>>16) & 15
	goto ao
ap:
	m.StepsLeft = b - 1
	c6 = Fn5961(m, s, V)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bE = s
		bF = V
		bG = 0
		goto k
	}
	aD = c6
	goto aq
ar:
	aF = aD
	goto e
at:
	da = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aE = da
	goto au
av:
	m.StepsLeft = b - 1
	dc = Fn5961(m, z, aE)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dd = m.G1
	if dd == bC {
		bE = z
		bF = aE
		bG = bC
		goto k
	}
	bD = dc
	goto aw
ax:
	aF = bD
	goto e
ag:
	bI = e - 1
	if bI != 0 {
		X = bI
		i = W
		goto D
	}
	w = 0
	Q = d
	R = W
	goto b
C:
	bK = base.B2i32(e != 1)
	if e != 1 {
		w = e
		Q = d
		R = bK
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	c = dr
	aI = d
	j = bK
	goto j
E:
	if X != 1 {
		w = X
		Q = d
		R = i
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	dt = base.B2i32(i == 2)
	if i == 2 {
		c = bL
		aI = dt
		j = i
		goto j
	}
	aG = bL
	Y = x + 12
	goto F
G:
	aH = 1
	m.StepsLeft = b - 1
	dv = Fn4457(m, i, 28501316, 0, aH, Y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == aH {
		o = aG
		p = Y
		q = i
		r = aH
		goto a
	}
	bM = dv
	goto H
I:
	A = aI
	goto J
K:
	if A != 0 {
		O = A
		goto d
	}
	if c&3 != 0 {
		O = A
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = base.B2i32(bN&31 != 5)
	if bN&31 != 5 {
		O = bO
		goto d
	}
	aJ = bO
	goto L
M:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto ay
	}
	Z = c
	bP = aK
	aM = aK
az:
	dI = m.G1
	if dI == 2 {
		goto aA
	}
	aa = aK
aB:
	dP = m.G1
	if dP == 0 {
		goto aC
	}
	B = bP
aD:
	dR = m.G1
	bR = 0
	if base.B2i32(dR == bR)|base.B2i32(aa == bR) != 0 {
		goto aE
	}
	C = Z
aF:
	dU = m.G1
	if dU != 0 {
		goto aG
	}
	ab = base.B2i32(C == -1)
aH:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
	ad = C
aJ:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aa == 1) != 0 {
		goto aK
	}
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	ae = ad
l:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
	aN = ae
aO:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aa == 2) != 0 {
		goto aP
	}
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
m:
	eh = m.G1
	if eh == 1 {
		o = c
		p = aJ
		q = j
		r = 2
		goto a
	}
	goto N
ay:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Z = dF
	bP = dH
	aM = dG
	goto az
f:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aQ
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto m
aA:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aa = dO
	goto aB
aC:
	dQ = m.G0
	bQ = dQ - 16
	m.G0 = bQ
	B = bQ
	goto aD
aE:
	m.StepsLeft = b - 1
	dS = Fn4566(m, Z)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		aO = Z
		aP = aM
		aQ = 0
		goto f
	}
	C = dS
	goto aF
aG:
	ab = aM
	goto aH
aI:
	if ab != 0 {
		dY = *(*int32)(unsafe.Add(a, _consts[8]))
		ad = dY
		goto aJ
	}
	if 3 <= uint32(C) {
		goto aS
	}
aT:
	m.G0 = B + 16
	goto m
aS:
	m.StepsLeft = b - 1
	ac = Fn4573(m, C)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if dW != 1 {
		ae = ac
		goto l
	}
	m.StepsLeft = b - 1
	dX = Fn4563(m, ac)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		ae = ac
		goto l
	}
	goto aT
aK:
	m.StepsLeft = b - 1
	Fn5041(m, ad, 25186911, 0)
	a = m.M
	b = m.StepsLeft
	bS = 1
	d0 = m.G1
	if d0 == bS {
		aO = ad
		aP = ab
		aQ = bS
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	d3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = d4
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5041(m, aN, 25205852, B)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aO = aN
		aP = ab
		aQ = 2
		goto f
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	D = aJ
	bU = j
	goto P
Q:
	bV = ei
	goto R
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 3) != 0 {
		goto aU
	}
	ap = D
aV:
	e8 = m.G1
	if e8 == 0 {
		goto aW
	}
aX:
	aX = ap
	goto T
aU:
	af = 0
	el = m.G1
	if el == 2 {
		goto aY
	}
	f = D
	bW = af
	bX = af
	l = af
aZ:
	eu = m.G1
	if eu == 2 {
		goto a0
	}
	E = af
a1:
	eB = m.G1
	if eB == 0 {
		goto a2
	}
	g = bW
	t = bX
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
	ah = f
	ai = t
a5:
	eE = m.G1
	b1 = 0
	if base.B2i32(eE == b1)|base.B2i32(E == b1) != 0 {
		goto a6
	}
	u = ah
a7:
	eH = m.G1
	if eH == 0 {
		goto a8
	}
	F = ai
	G = l
a9:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(E == 1) != 0 {
		goto ba
	}
	aj = u
bb:
	eM = m.G1
	if eM == 0 {
		goto bc
	}
	v = aj
	H = F
	I = G
g:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(E == 2) != 0 {
		goto bd
	}
be:
	eR = m.G1
	if eR == 0 {
		goto bf
	}
	aT = v
	aU = H
	aV = I
n:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	aW = aT
bh:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(E == 3) != 0 {
		goto bi
	}
bj:
	eX = m.G1
	if eX == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e7 = m.G1
	if e7 == 1 {
		o = c
		p = D
		q = j
		r = 3
		goto a
	}
	ap = b3
	goto aV
aY:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f = eq
	bW = et
	bX = er
	l = es
	goto aZ
c:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = an
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	b3 = 0
	goto o
a0:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	E = eA
	goto a1
a2:
	eC = m.G0
	aS = eC - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = f
	g = aS
	t = base.B2i32(f&255 == 14)
	goto a3
a4:
	if t == 0 {
		goto bl
	}
	b0 = t
bm:
	ah = g + 12
	ai = b0
	goto a5
bl:
	if f == 0 {
		v = f
		H = t
		I = l
		goto g
	}
	if f&3 != 0 {
		v = f
		H = t
		I = l
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = base.B2i32(bY&31 != 20)
	if bY&31 != 20 {
		v = f
		H = bZ
		I = l
		goto g
	}
	b0 = bZ
	goto bm
a6:
	m.StepsLeft = b - 1
	eF = Fn9974(m, ah)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ak = ah
		al = ai
		am = l
		an = 0
		goto c
	}
	u = eF
	goto a7
a8:
	if u == 0 {
		aT = u
		aU = ai
		aV = l
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, _consts[61]))
	F = eI
	G = g + 8
	goto a9
ba:
	m.StepsLeft = b - 1
	eK = Fn9388(m, F, u, G)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eL = m.G1
	if eL == b2 {
		ak = u
		al = F
		am = G
		an = b2
		goto c
	}
	aj = eK
	goto bb
bc:
	eN = base.B2i32(aj == 0)
	if aj == 0 {
		aT = eN
		aU = F
		aV = G
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	b3 = eO
	goto o
bd:
	m.StepsLeft = b - 1
	Fn5044(m, v, 20)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		ak = v
		al = H
		am = I
		an = 2
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	eT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = eT
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = eU
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5041(m, aW, 25386543, g)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		ak = aW
		al = aU
		am = aV
		an = 3
		goto c
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	e9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if int32(uint32(e9)>>(uint(ap)%32))&1 != 0 {
		cc = ap
		goto W
	}
	goto aX
U:
	J = 0
	fb = m.G1
	if fb == 2 {
		goto bn
	}
	k = c
	aY = J
	b4 = J
	aZ = J
	a0 = J
bo:
	fl = m.G1
	if fl == 2 {
		goto bp
	}
	aq = J
bq:
	fs = m.G1
	if fs == 0 {
		goto br
	}
	n = b4
bs:
	fu = m.G1
	b5 = 0
	if base.B2i32(fu == b5)|base.B2i32(aq == b5) != 0 {
		goto bt
	}
	ar = aY
bu:
	fx = m.G1
	if fx == 0 {
		goto bv
	}
	a2 = aZ
	as = a0
bw:
	fy = m.G1
	if fy == 0 {
		goto bx
	}
	at = k
	au = ar
	L = a2
by:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aq == 1) != 0 {
		goto bz
	}
	a4 = at
bA:
	fI = m.G1
	if fI == 0 {
		goto bB
	}
	a5 = a4
	a6 = au
	ca = L
bC:
	fJ = m.G1
	if fJ == 0 {
		goto bD
	}
	a7 = a5
	a8 = ca
bE:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aq == 2) != 0 {
		goto bF
	}
h:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
p:
	fY = m.G1
	if fY == 1 {
		o = c
		p = aX
		q = j
		r = 4
		goto a
	}
	goto V
bn:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(K)))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = fg
	aY = fj
	b4 = fk
	aZ = fh
	a0 = fi
	goto bo
i:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bd
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bc
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 20
	goto p
bp:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aq = fr
	goto bq
br:
	ft = m.G0
	a1 = ft - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = k
	n = a1
	goto bs
bt:
	m.StepsLeft = b - 1
	fv = Fn8351(m)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		a9 = k
		ba = aY
		bb = aZ
		bc = a0
		bd = 0
		goto i
	}
	ar = fv
	goto bu
bv:
	b6 = *(*int32)(unsafe.Add(a, _consts[63]))
	a2 = b6
	as = base.B2i32(ar == b6)
	goto bw
bx:
	if as == 0 {
		goto bH
	}
bI:
	b8 = k + 16
	fB = *(*int32)(unsafe.Add(a, uint32(k+12)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if fC&32 != 0 {
		goto bJ
	}
	b9 = b8
bK:
	fE = *(*int32)(unsafe.Add(a, _consts[64]))
	at = fE
	au = b9
	L = fB
	goto by
bH:
	fz = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(fz+8)))
	fA = base.B2i32(0 <= b7)
	if 0 <= b7 {
		a5 = k
		a6 = ar
		ca = fA
		goto bC
	}
	goto bI
bJ:
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fD
	goto bK
bz:
	a3 = 1
	m.StepsLeft = b - 1
	fG = Fn12642(m, au, a3, L, at)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a3 {
		a9 = at
		ba = au
		bb = L
		bc = as
		bd = a3
		goto i
	}
	a4 = fG
	goto bA
bB:
	if uint32(L) <= uint32(a4) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
	goto h
bD:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a5
	fK = *(*int32)(unsafe.Add(a, _consts[65]))
	a7 = fK
	a8 = n + 12
	goto bE
bF:
	cb = 1
	m.StepsLeft = b - 1
	fM = Fn10958(m, a6, a7, cb, a8)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == cb {
		a9 = a7
		ba = a6
		bb = a8
		bc = as
		bd = 2
		goto i
	}
	goto h
bG:
	m.G0 = n + 16
	goto p
X:
	m.G0 = x + 16
	m.StepsLeft = b
	return 2
Y:
	cd = 0
	f1 = m.G1
	if f1 == 2 {
		goto bL
	}
	P = c
	bf = 5
	ce = cd
bM:
	f9 = m.G1
	if f9 == 2 {
		goto bN
	}
	bg = cd
bO:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto bP
	}
	av = base.B2i32(P != 10)
bQ:
	if av != 0 {
		goto bR
	}
	cf = 1
bS:
	if cf != 0 {
		goto bT
	}
bU:
	gl = m.G1
	if gl == 0 {
		goto bV
	}
	bh = av
bW:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bg == 1) != 0 {
		goto bX
	}
bY:
	gq = m.G1
	if gq == 0 {
		goto bZ
	}
b0:
	gA = m.G1
	if gA == 1 {
		o = c
		p = O
		q = j
		r = 5
		goto a
	}
	goto Z
bL:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 12
	f5 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(be)))
	f7 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	P = f6
	bf = f7
	ce = f8
	goto bM
q:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ck
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = P
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cj
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto b0
bN:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bg = gf
	goto bO
bP:
	av = ce
	goto bQ
bR:
	cf = gg
	goto bS
bT:
	gi = m.G1
	cg = 0
	if base.B2i32(gi == cg)|base.B2i32(bg == cg) != 0 {
		goto b1
	}
b2:
	gk = m.G1
	if gk == 0 {
		goto b3
	}
	goto bU
b1:
	ch = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25280652, ch)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cj = av
		ck = ch
		goto q
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	gm = Fn5085(m, P)
	a = m.M
	b = m.StepsLeft
	bh = gm
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5084(m, P, bh, bf)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gp = m.G1
	if gp == ci {
		cj = bh
		ck = ci
		goto q
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cl = 1
	gD = m.G1
	if gD == 2 {
		goto b4
	}
	aw = w
	bk = cl
	bl = cl
b5:
	gL = m.G1
	if gL == 2 {
		goto b6
	}
	bm = 0
b7:
	gS = m.G1
	cm = 0
	if base.B2i32(gS == cm)|base.B2i32(bm == cm) != 0 {
		goto b8
	}
	bn = aw
b9:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bm == 1) != 0 {
		goto ca
	}
cb:
	gX = m.G1
	if gX == 0 {
		goto cc
	}
cd:
	g7 = m.G1
	if g7 == 1 {
		o = w
		p = Q
		q = R
		r = 6
		goto a
	}
	goto ac
b4:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bj)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aw = gI
	bk = gJ
	bl = gK
	goto b5
r:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cp
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = co
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bl
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto cd
b6:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bm = gR
	goto b7
b8:
	m.StepsLeft = b - 1
	gT = Fn10805(m, aw, bk, bl)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		co = aw
		cp = 0
		goto r
	}
	bn = gT
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn5215(m, bn)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gW = m.G1
	if gW == cn {
		co = bn
		cp = cn
		goto r
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, c, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, e, f, k, U, V, W, X, v, w, x, y int32
	var z, A, B, aY, aZ, a0, a1, a2, a3, a4, C, a5, a6, Y, a7, l int32
	var a8, n, a9, Z, o, ba, D, i, aa, ab, ac, ad, E, ae, af, ag int32
	var F, ah, ai, bb, j, aj, ak, bc, p, h, q, r, bd, al, be, bf int32
	var s, bg, bh, bi, bj, bk, am, bl, an, bm, bn, bo, bp, bq, br, G int32
	var H, t, I, J, K, L, N, O, P, Q, R, bs, bt, ao, bu, S int32
	var bv, ap, u, aq, ar, T, bw, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, bx, by, bz, bA, bB, bC, d, bD, bE, bF int32
	g = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	e = l0
	f = l1
	k = l2
	U = g
	V = g
	W = g
	X = g
	v = g
	w = g
	x = g
	y = g
	z = g
	A = g
	B = g
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	C = g
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	p = U
	h = V
	q = W
	r = X
j:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(C == al) != 0 {
		goto k
	}
	s = e
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	G = s
	H = f
	t = p
	I = q
	J = r
	K = v
	L = w
	N = x
	O = y
	P = z
	Q = A
	R = B
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(C == 1) != 0 {
		goto q
	}
	S = t
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
t:
	T = S
c:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 56
	aJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aK
	f = aX
	k = aL
	U = aM
	V = aN
	W = aO
	X = aP
	v = aQ
	w = aR
	x = aS
	y = aT
	z = aU
	A = aV
	B = aW
	goto f
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aE
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aD
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 56
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = a4
	goto h
i:
	a6 = m.G0
	Y = a6 - 16
	m.G0 = Y
	if e&3 == 0 {
		i = e
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a7 == 0 {
		goto v
	}
	l = e + 1
	if l&3 == 0 {
		i = l
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a8 == 0 {
		j = l
		goto b
	}
	n = e + 2
	if n&3 == 0 {
		i = n
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if a9 == 0 {
		j = n
		goto b
	}
	Z = 3
	o = e + Z
	if o&Z == 0 {
		i = o
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba == 0 {
		j = o
		goto b
	}
	D = e + 4
	if D&3 != 0 {
		j = D
		goto b
	}
	i = D
a:
	aa = i - 5
	ab = i - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	E = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = E
		goto w
	}
	ag = ad
	F = E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bb != 0 {
		ag = ai
		F = F + ah
		goto x
	}
	j = ai
b:
	aj = j - e
y:
	ak = f + 28
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	p = ak
	h = Y
	q = bc
	r = aj + e
	goto j
v:
	aj = 0
	goto y
k:
	m.StepsLeft = b - 1
	be = Fn5317(m, e, r, q, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		as = e
		at = f
		au = p
		av = q
		aw = r
		ax = v
		ay = w
		az = x
		aA = y
		aB = z
		aC = A
		aD = B
		aE = 0
		goto d
	}
	s = be
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	goto n
o:
	if s != 0 {
		bi = *(*int32)(unsafe.Add(a, uint32(f)))
		bj = *(*int32)(unsafe.Add(a, uint32(f+4)))
		bk = *(*int32)(unsafe.Add(a, uint32(f+8)))
		am = 12
		bl = *(*int32)(unsafe.Add(a, uint32(f+am)))
		an = 16
		bm = *(*int32)(unsafe.Add(a, uint32(f+an)))
		bn = *(*int32)(unsafe.Add(a, uint32(f+20)))
		bo = *(*int32)(unsafe.Add(a, uint32(f+24)))
		bp = *(*int32)(unsafe.Add(a, uint32(p)))
		bq = *(*int32)(unsafe.Add(a, uint32(f+32)))
		br = *(*int32)(unsafe.Add(a, uint32(f+36)))
		G = bi
		H = br
		t = bp
		I = bk
		J = bj
		K = bl
		L = bm
		N = bn
		O = h + am
		P = h + an
		Q = bo
		R = bq
		goto p
	}
	T = -1
	goto c
q:
	m.StepsLeft = b - 1
	bt = Fn5318(m, G, J, I, K, L, N, O, P, Q, t, R, H, k)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bu = m.G1
	if bu == ao {
		as = G
		at = H
		au = t
		av = I
		aw = J
		ax = K
		ay = L
		az = N
		aA = O
		aB = P
		aC = Q
		aD = R
		aE = ao
		goto d
	}
	S = bt
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ap == 0 {
		T = S
		goto c
	}
	u = ap
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn12698(m, u)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		u = aq
		goto z
	}
	goto t
A:
	m.StepsLeft = b - 1
	Fn12698(m, ar)
	a = m.M
	b = m.StepsLeft
	goto B
u:
	m.G0 = h + 16
	m.StepsLeft = b
	return T
}
func Fn5764(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, Y, l, Z int32
	var n, o, aa, aV, aW, aX, aY, aZ, a0, a1, p, a2, a3, D, ab, a4 int32
	var q, c, r, a5, s, a6, ac, i, a7, a8, a9, ba, bb, t, bc, bd int32
	var be, bf, u, ad, ae, af, bg, bh, bi, bj, bk, bl, bm, ag, bn, bo int32
	var E, ah, ai, aj, ak, al, bp, v, bq, am, w, an, x, br, ao, bs int32
	var ap, aq, ar, as, at, bt, F, G, bu, au, H, bv, bw, bx, by, bz int32
	var bA, bB, bC, y, bD, bE, bF, bG, bH, bI, av, aw, j, bJ, bK, z int32
	var bL, bM, d, bN, ax, bO, bP, I, bQ, ay, bR, bS, J, bT, az, bU int32
	var aA, bV, bW, K, aB, L, aC, bX, A, bY, B, bZ, b0, aD, b1, b2 int32
	var b3, b4, aE, b5, aF, b6, N, k, aG, b7, aH, b8, b9, ca, cb, O int32
	var C, P, Q, cc, cd, ce, cf, cg, ch, e, ci, aI, cj, ck, R, cl int32
	var aJ, cm, cn, S, T, U, V, W, X, co, cp, cq, cr, cs, ct, h int32
	var cu, cv, cw int32
	f = 0
	aK = m.G1
	if aK == 2 {
		goto k
	}
	Y = f
	l = f
	Z = f
	n = f
	o = f
	aa = f
l:
	aV = m.G1
	if aV == 2 {
		goto m
	}
	p = f
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	q = Y
	c = Z
	r = aa
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	s = q
r:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(p == ac) != 0 {
		goto s
	}
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	av = r
v:
	aw = s
	j = av
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	z = aw
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	O = z
	C = l
	P = n
	Q = o
E:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
a:
	cn = m.G1
	if cn == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = aP
	l = aQ
	Z = aR
	n = aU
	o = aS
	aa = aT
	goto l
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = X
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	m.StepsLeft = b
	return
m:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = a1
	goto n
o:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	q = a4
	c = D
	r = ab
	goto p
q:
	if q != 0 {
		aw = q
		j = r
		goto w
	}
	s = c + 12
	goto r
s:
	i = 0
	a7 = m.G1
	if a7 == 2 {
		goto K
	}
	u = s
	ad = i
	ae = i
	af = i
L:
	bg = m.G1
	if bg == 2 {
		goto M
	}
	ag = i
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	am = i
	w = ad
	an = ae
	x = af
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
	G = an
R:
	bu = m.G1
	au = 0
	if base.B2i32(bu == au)|base.B2i32(ag == au) != 0 {
		goto S
	}
c:
	bw = m.G1
	if bw == 0 {
		goto T
	}
d:
	bG = m.G1
	if bG == 1 {
		S = s
		T = l
		U = n
		V = o
		W = r
		X = 0
		goto b
	}
	goto t
K:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bc
	ad = bf
	ae = bd
	af = be
	goto L
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = H
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	goto d
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ag = bm
	goto N
O:
	bo = m.G0
	E = bo - 16
	m.G0 = E
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	if ai != 0 {
		v = ai
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		v = ak
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al+12)))
	v = bp
e:
	bq = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	am = base.B2i32(v != bq)
	w = E
	an = v
	x = ah
	goto P
Q:
	if am == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	if aq != 0 {
		F = aq
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		F = as
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(at+12)))
	F = bt
f:
	G = F
	goto R
V:
	ao = x + 48
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bs + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	goto c
S:
	H = 0
	m.StepsLeft = b - 1
	Fn11442(m, G, x, H, H, u)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto U
	}
	goto c
T:
	m.G0 = w + 16
	goto d
u:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = bI
	goto v
x:
	bK = *(*int32)(unsafe.Add(a, _consts[66]))
	z = bK
	goto y
z:
	if z == 0 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	if bS != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	bT = *(*int32)(unsafe.Add(a, uint32(J+184)))
	az = *(*int32)(unsafe.Add(a, uint32(J+44)))
	if bT == az {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10055(m, J, az)
	a = m.M
	b = m.StepsLeft
g:
	goto A
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	if bM != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	bN = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bN != ax {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+188)))
	bP = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bO != bP {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10057(m, d, ax)
	a = m.M
	b = m.StepsLeft
h:
	I = d + 48
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ay
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if bR == 0 {
		goto X
	}
Y:
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto Y
B:
	m.StepsLeft = b - 1
	Fn5861(m)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bV = m.G1
	if bV == aA {
		S = z
		T = l
		U = n
		V = o
		W = j
		X = aA
		goto b
	}
	goto C
D:
	K = 0
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	if aB == K {
		goto Z
	}
	A = aB
aa:
	if A != 0 {
		goto ab
	}
ac:
	B = A
i:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bZ == 1 {
		goto ad
	}
ae:
	if B == 0 {
		goto af
	}
	aE = B + 328
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b5
ah:
	N = aF
ai:
	k = N + 16
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	b7 = aG | 8
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b7)
	aH = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	b9 = b8 | 64
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(N+1348))) = aH
	ca = *(*int32)(unsafe.Add(a, _consts[69]))
	cb = *(*int32)(unsafe.Add(a, _consts[70]))
	O = cb
	C = k
	P = aG
	Q = ca
	goto E
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(A+328)))
	N = b6
	goto ai
Z:
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if L == 0 {
		B = K
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if aC == 0 {
		B = K
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	A = bX
	goto aa
ab:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	if bY == 0 {
		goto aj
	}
	goto ac
ad:
	b0 = *(*int32)(unsafe.Add(a, _consts[67]))
	aD = b0 + 616
	b1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b1 != 0 {
		aE = aD
		goto ag
	}
	goto ae
af:
	b2 = *(*int32)(unsafe.Add(a, _consts[67]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+32)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+328)))
	aF = b4
	goto ah
F:
	m.StepsLeft = b - 1
	Fn5637(m, Q, O)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		S = O
		T = C
		U = P
		V = Q
		W = j
		X = 2
		goto b
	}
	goto G
H:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	cg = P&64 | cf&65463
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	if ch != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	ci = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aI = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ci != aI {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e+188)))
	ck = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cj != ck {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10057(m, e, aI)
	a = m.M
	b = m.StepsLeft
j:
	R = e + 48
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = cl - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aJ
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if cm == 0 {
		goto ak
	}
al:
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto al
I:
	m.G0 = c + 16
	goto J
}
func Fn5906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, J, K, L, N, n, O, P, Q, b, t, o, R, S, T, U int32
	var V, W, X, u, Y, Z, v, p, e, aa, ab, ac, ad, ae, af, w int32
	var x, c, q, y, z, r, ag, A, ah, ai, f, aj, ak, al, am, an int32
	var ao, B, g, ap, aq, ar, as, at, au, C, h, av, aw, ax, ay, az int32
	var aA, D, i, aB, aC, aD, aE, aF, aG, E, j, aH, aI, aJ, aK, aL int32
	var aM, F, k, aN, aO, aP, aQ, aR, aS, G, l, aT, aU, aV, aW, aX int32
	var aY, H, aZ, a0, a1, a2, a3, a4, s, a5, a6, a7 int32
	I = m.G1
	if I == 2 {
		goto r
	}
	b = l0
	t = l1
	o = l3
s:
	R = m.G1
	if R == 2 {
		goto t
	}
	u = 0
u:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto v
	}
	v = 4
	p = *(*int32)(unsafe.Add(a, uint32(o+v)))
	e = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&31 != 30 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ab == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+36)))
	if ad == p {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if ae&128 == 0 {
		w = e
		goto w
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = af
w:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
a:
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c = p
	q = x
	y = base.B2i32(x == 0)
x:
	if y != 0 {
		goto y
	}
	z = 1
z:
	r = 0
	ag = m.G1
	if base.B2i32(ag == r)|base.B2i32(u == r) != 0 {
		goto A
	}
	A = r
B:
	if A != 0 {
		goto C
	}
D:
	ai = m.G1
	if ai == 0 {
		goto E
	}
j:
	m.StepsLeft = d
	return
r:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = O
	t = P
	o = Q
	goto s
F:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	m.StepsLeft = d
	return
t:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto u
v:
	c = t
	q = o
	y = l2
	goto x
y:
	z = Y
	goto z
A:
	A = z
	goto B
C:
	m.StepsLeft = d - 1
	Fn9999(m, q, 2863, 2864, c)
	a = m.M
	d = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto F
	}
	goto D
E:
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj&31 != 30 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ak == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	am = *(*int32)(unsafe.Add(a, uint32(al+36)))
	if am == c {
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if an&128 == 0 {
		B = f
		goto G
	}
k:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = ao
G:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = B
b:
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap&31 != 30 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aq == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+36)))
	if as == c {
		goto l
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if at&128 == 0 {
		C = g
		goto H
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(g+8)))
	C = au
H:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = C
c:
	h = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if h == 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av&31 != 30 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aw == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if ay == c {
		goto m
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if az&128 == 0 {
		D = h
		goto I
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	D = aA
I:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = D
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if i == 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB&31 != 30 {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aC == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+36)))
	if aE == c {
		goto n
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aF&128 == 0 {
		E = i
		goto J
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(i+8)))
	E = aG
J:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = E
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if j == 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH&31 != 30 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aI == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	if aK == c {
		goto o
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aL&128 == 0 {
		F = j
		goto K
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	F = aM
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN&31 != 30 {
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aO == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+36)))
	if aQ == c {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aR&128 == 0 {
		G = k
		goto L
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	G = aS
L:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if l == 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT&31 != 30 {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aU == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+36)))
	if aW == c {
		goto q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&128 == 0 {
		H = l
		goto M
	}
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l+8)))
	H = aY
M:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = H
h:
	goto j
	goto j
}
func Fn6055(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bO, bP, bQ, bR, bS, B, bT, bU, bV, bW, p, aH, af, ag, bX int32
	var bY, bZ, b0, b1, b2, b3, g, b4, b5, aI, ah, aJ, b6, b7, C, b8 int32
	var b9, ai, aK, ca, aL, cb, cc, D, aM, aN, cd, aO, E, aj, ce, aP int32
	var F, cf, cg, ch, ci, cj, h, ck, cl, cm, cn, co, cp, G, ak, al int32
	var am, an, aQ, cq, cr, cs, ct, cu, cv, cw, aR, cx, cy, ao, cz, aS int32
	var cA, cB, aT, cC, cD, cE, cF, cG, cH, cI, i, cJ, cK, cL, aU, cM int32
	var ap, cN, d, aV, aW, cO, cP, aX, cQ, j, cR, aY, aZ, a0, a1, H int32
	var I, aq, cS, J, cT, cU, cV, cW, cX, k, cY, cZ, c0, c1, c2, c3 int32
	var l, K, L, a2, a3, a4, c4, c5, c6, c7, c8, c9, da, ar, db, dc int32
	var N, a5, a6, dd, de, df, O, q, as, dg, a7, a8, dh, di, e, dj int32
	var dk, a9, n, at, P, au, dl, ba, bb, bc, bd, dm, be, bf, bg, bh int32
	var bi, dn, bj, do, dp, bk, bl, bm, bn, bo, dq, dr, ds, dt, du, dv int32
	var o, dw, dx, dy, bp, bq, dz, c, dA, br, dB, bs, bt, dC, bu, bv int32
	var av, Q, dD, dE, dF, r, dG, dH, aw, dI, bw, R, ax, dJ, bx, dK int32
	var ay, dL, dM, dN, dO, dP, az, dQ, dR, dS, f, by, bz, dT, dU, dV int32
	var dW, dX, dY, dZ, s, d0, bA, aA, t, d1, d2, S, d3, bB, d4, d5 int32
	var aB, d6, bC, T, bD, d7, U, aC, aD, d8, bE, d9, ea, V, u, bF int32
	var eb, bG, bH, bI, bJ, W, bK, aE, ec, bL, ed, X, Y, ee, ef, Z int32
	var bM, bN, eg, eh, ei, aa, ab, ac, ad, ej, ek, el, em, en, eo, aF int32
	var ep, eq, er, es, et, eu, aG, ev, ew, ex, v, w, x, y, z, ey int32
	var ez, eA, eB, eC, eD, ae, eE, eF, eG int32
	_ = eh
	A = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	p = l0
	aH = A
	af = A
	ag = A
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	g = A
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	C = aH
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	E = C
	aj = ag
q:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(g == aP) != 0 {
		goto r
	}
	ap = p
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	d = ap
	aV = E
	aW = aj
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	H = aV
	I = af
	aq = aW
w:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	c = H
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	av = I
	Q = aq
A:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	r = av
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	R = d
	ax = Q
E:
	dJ = m.G1
	if R != 0 {
		goto F
	}
	bx = 1
G:
	if bx == 0 {
		goto c
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	aG = R
K:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
c:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = bT
	aH = bW
	af = bV
	ag = bU
	goto k
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = z
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	m.StepsLeft = b
	return 0
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto m
n:
	b5 = m.G0
	aI = 16
	ah = b5 - aI
	m.G0 = ah
	m.StepsLeft = b - 1
	aJ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aJ
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	b7 = Fn10786(m, b6)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aI
	C = base.B2i32(b7 != 0)
	goto o
p:
	if C != 0 {
		d = p
		aV = C
		aW = ag
		goto u
	}
	b9 = m.G0
	ai = b9 - 16
	m.G0 = ai
	m.StepsLeft = b - 1
	aK = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aK
	ca = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn10810(m, ca)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto N
	}
	D = 0
O:
	m.G0 = ai + 16
	aM = 0
	aN = base.B2i32(D&1 == aM)
	if aN == aM {
		goto P
	}
	m.StepsLeft = b - 1
	cd = Fn9959(m, D)
	a = m.M
	b = m.StepsLeft
	aO = cd
Q:
	E = aO
	aj = aN
	goto q
N:
	cb = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+32)))
	D = cc
	goto O
P:
	aO = D<<8 | 14
	goto Q
r:
	F = 0
	cf = m.G1
	if cf == 2 {
		goto R
	}
	G = p
	ak = E
	al = F
	am = F
	an = 2897
	aQ = F
S:
	cq = m.G1
	if cq == 2 {
		goto T
	}
	aR = F
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	ao = aQ
W:
	cz = m.G1
	aS = 0
	if base.B2i32(cz == aS)|base.B2i32(aR == aS) != 0 {
		goto X
	}
	aT = G
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		v = p
		w = E
		x = af
		y = aj
		z = 0
		goto a
	}
	ap = aU
	goto s
R:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = ck
	ak = cl
	al = cm
	am = cn
	an = co
	aQ = cp
	goto S
aa:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	aU = 0
	goto e
T:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aR = cw
	goto U
V:
	m.StepsLeft = b - 1
	cy = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	ao = cy
	goto W
X:
	m.StepsLeft = b - 1
	cA = Fn4875(m, G, ak, al, am, an, ao)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aa
	}
	aT = cA
	goto Y
Z:
	aU = aT
	goto e
t:
	m.StepsLeft = b
	return ap
v:
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&32768 == 0 {
		goto ab
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = cQ
ac:
	cR = base.B2i32(4 < uint32(j))
	if 4 < uint32(j) {
		aZ = cR
		goto f
	}
	aY = base.B2i32(uint32(j) <= 2)
	if uint32(j) <= 2 {
		aZ = aY
		goto f
	}
	a0 = aY
	a1 = j<<3 + 20
ad:
	H = a1
	I = cP
	aq = a0
	goto w
f:
	a0 = aZ
	a1 = 40
	goto ad
ab:
	j = int32(uint32(aX)>>16) & 15
	goto ac
x:
	J = 0
	cT = m.G1
	if cT == 2 {
		goto ae
	}
	l = I
	K = 8
	L = H
	a2 = J
	a3 = J
	a4 = J
af:
	c4 = m.G1
	if c4 == 2 {
		goto ag
	}
	ar = J
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	O = a2
	q = a3
	as = a4
aj:
	dg = m.G1
	a7 = 0
	if base.B2i32(dg == a7)|base.B2i32(ar == a7) != 0 {
		goto ak
	}
	e = L
al:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto am
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if e&3 != 0 {
		at = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		at = n
		goto d
	}
	if n&127002 == 53274 {
		at = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	bb = n
	bc = a9
	bd = q
an:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	be = bb
	bf = bc
	bg = bd
	bh = base.B2i32(dm&64 == 0)
ao:
	if bh != 0 {
		goto ap
	}
	bi = 1
aq:
	if bi != 0 {
		goto ar
	}
as:
	dp = m.G1
	if dp == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bq = 1
	dz = m.G1
	if dz == bq {
		v = d
		w = H
		x = I
		y = aq
		z = bq
		goto a
	}
	c = bp
	goto y
ae:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = cY
	K = c3
	L = cZ
	a2 = c0
	a3 = c1
	a4 = c2
	goto af
h:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bo
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = as
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bp = 0
	goto g
ag:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ar = da
	goto ah
ai:
	dc = m.G0
	N = dc - 16
	m.G0 = N
	m.StepsLeft = b - 1
	a5 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a5
	a6 = 12
	dd = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+a6)))
	df = *(*int32)(unsafe.Add(a, uint32(de+328)))
	O = N
	q = df
	as = N + a6
	goto aj
ak:
	a8 = 1
	m.StepsLeft = b - 1
	dh = Fn5604(m, q, l, K, a8, L, as)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a8 {
		bk = l
		bl = K
		bm = L
		bn = q
		bo = 0
		goto h
	}
	e = dh
	goto al
am:
	be = l
	bf = K
	bg = q
	bh = l
	goto ao
d:
	P = int32(uint32(a9-12) >> 2)
	au = 127
	dl = base.B2i32(uint32(P) < uint32(au))
	if uint32(P) < uint32(au) {
		goto au
	}
	ba = au
av:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ba<<19 | 1610612736
	bb = at
	bc = P
	bd = dl
	goto an
au:
	ba = P
	goto av
ap:
	bi = dj
	goto aq
ar:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ar == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn5605(m, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	do = m.G1
	if do == bj {
		bk = be
		bl = bf
		bm = e
		bn = bg
		bo = bj
		goto h
	}
	goto ax
at:
	m.G0 = O + 16
	bp = e
	goto g
z:
	br = c + 12
	*(*int64)(unsafe.Add(a, uint32(br))) = 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bs = 0
	bt = base.B2i32(dB&128 == bs)
	if bt == bs {
		goto ay
	}
	bv = bt
az:
	av = bv
	Q = br
	goto A
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = dC | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	bv = bu
	goto az
B:
	m.StepsLeft = b - 1
	dE = Fn5962(m, c, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		v = d
		w = c
		x = av
		y = Q
		z = 2
		goto a
	}
	r = dE
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dH & -16385
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw&32768 == 0 {
		goto aA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bw = dI
aB:
	R = base.B2i32(bw == 0)
	ax = aw
	goto E
aA:
	bw = int32(uint32(aw)>>16) & 15
	goto aB
F:
	bx = dJ
	goto G
H:
	ay = 0
	dL = m.G1
	if dL == 2 {
		goto aC
	}
	f = r
	by = ay
	bz = ay
aD:
	dT = m.G1
	if dT == 2 {
		goto aE
	}
	s = ay
aF:
	d0 = m.G1
	if d0 == 0 {
		goto aG
	}
	aA = by
	t = bz
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	S = aA
aJ:
	d3 = m.G1
	bB = 0
	if base.B2i32(d3 == bB)|base.B2i32(s == bB) != 0 {
		goto aK
	}
	aB = S
aL:
	d6 = m.G1
	if d6 == 0 {
		goto aM
	}
	U = f
	aC = aB
	aD = t
aN:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(s == 1) != 0 {
		goto aO
	}
aP:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	V = U
	u = aC
	bF = aD
aR:
	eb = m.G1
	if eb == 0 {
		goto aS
	}
	bI = u
	bJ = bF
aT:
	W = V
	bK = bI
	aE = bJ
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	X = bK
	Y = aE
aW:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(s == 2) != 0 {
		goto aX
	}
aY:
	Z = W
	bM = X
	bN = Y
aZ:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
i:
	es = m.G1
	if es == 1 {
		v = R
		w = c
		x = r
		y = ax
		z = 3
		goto a
	}
	goto I
aC:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f = dQ
	by = dS
	bz = dR
	goto aD
b:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ad
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aa
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ac
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto i
aE:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	s = dZ
	goto aF
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = bA
	t = base.B2i32(uint32(bA) < 4261412864)
	goto aH
aI:
	if t != 0 {
		V = f
		u = aA
		bF = t
		goto aR
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[71]))
	S = d2
	goto aJ
aK:
	m.StepsLeft = b - 1
	d4 = Fn10650(m, f, S)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aa = f
		ab = S
		ac = t
		ad = 0
		goto b
	}
	aB = d4
	goto aL
aM:
	bC = 1
	T = aB>>(uint(bC)%32) + bC
	bD = base.B2i32(uint32(T) < 1073741824)
	if uint32(T) < 1073741824 {
		W = f
		bK = bD
		aE = T
		goto aU
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[3]))
	U = d7
	aC = bD
	aD = T
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25194939, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d9 = m.G1
	if d9 == bE {
		aa = U
		ab = aC
		ac = aD
		ad = bE
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(V))) = u + 33554432
	bG = 127
	bH = base.B2i32(uint32(u) < 4227858432)
	if uint32(u) < 4227858432 {
		Z = V
		bM = bH
		bN = bG
		goto aZ
	}
	bI = bH
	bJ = bG
	goto aT
aV:
	bL = 1
	ed = *(*int32)(unsafe.Add(a, _consts[71]))
	X = ed
	Y = aE<<(uint(bL)%32) | bL
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10671(m, W, X, Y)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aa = W
		ab = X
		ac = Y
		ad = 2
		goto b
	}
	goto aY
a0:
	m.StepsLeft = b - 1
	eh = Fn5259(m, 3052, Z, 2893, Z)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aa = Z
		ab = bM
		ac = bN
		ad = 3
		goto b
	}
	goto i
J:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if eu&-33521664 != 32768 {
		goto c
	}
	aG = c + 16
	goto K
L:
	m.StepsLeft = b - 1
	Fn9426(m, aG)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		v = aG
		w = c
		x = r
		y = ax
		z = 4
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return r
}
func Fn6220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, ay, c, s, t int32
	var az, bD, bE, bF, bG, bH, bI, bJ, e, bK, bL, aA, n, g, bM, bN int32
	var aB, aC, Z, C, u, bO, D, aa, ab, bP, aD, bQ, bR, aE, bS, aF int32
	var aG, bT, aH, aI, v, E, bU, aJ, ac, bV, aK, aL, o, w, x, bW int32
	var F, bX, bY, bZ, b0, b1, G, b2, b3, b4, b5, H, aM, aN, aO, b6 int32
	var b7, b8, b9, ca, cb, cc, ad, cd, ce, ae, I, J, af, cf, aP, cg int32
	var ch, K, ci, cj, aQ, aR, ck, cl, aS, cm, aT, aU, cn, aV, aW, co int32
	var cp, cq, cr, cs, ct, L, cu, cv, cw, aX, aY, cx, p, cy, aZ, a0 int32
	var cz, cA, cB, cC, cD, ag, cE, cF, cG, N, ah, a1, cH, cI, cJ, cK int32
	var cL, cM, cN, a2, cO, cP, ai, cQ, a3, a4, cR, cS, a5, cT, cU, cV int32
	var cW, cX, cY, cZ, aj, c0, c1, c2, a6, c3, f, c4, ak, c5, c6, c7 int32
	var c8, c9, al, da, db, dc, am, d, a7, dd, de, df, dg, dh, di, dj int32
	var an, dk, dl, ao, a8, O, dm, dn, do, a9, dp, dq, ap, dr, P, ds int32
	var dt, ba, du, bb, dv, bc, bd, dw, dx, dy, dz, dA, dB, aq, dC, dD int32
	var dE, be, dF, bf, dG, bg, dH, dI, Q, q, dJ, ar, dK, dL, dM, dN int32
	var dO, bh, dP, dQ, bi, bj, dR, dS, dT, dU, dV, dW, dX, bk, dY, dZ int32
	var bl, d0, R, y, d1, d2, bm, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var bn, ec, ed, ee, bo, ef, S, eg, as, at, eh, bp, ei, ej, ek, el int32
	var em, T, en, eo, ep, eq, au, av, U, bq, er, es, et, eu, ev, ew int32
	var ex, br, ey, ez, aw, ax, eA, bs, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, V, eK, eL, eM, eN, eO, W, z, X, Y, eP, eQ, eR, h, i int32
	var j, k, l, eS, eT, eU, eV, eW, eX, A, eY, eZ, e0 int32
	var e1, e2 int64
	_ = eB
	B = 0
	bt = m.G1
	if bt == 2 {
		goto m
	}
	ay = l0
	c = l1
	s = B
	t = B
	az = B
n:
	bD = m.G1
	if bD == 2 {
		goto o
	}
	e = B
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	n = ay
	g = az
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	Z = n
	C = s
	u = t
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	ab = Z
v:
	bP = m.G1
	aD = 0
	if base.B2i32(bP == aD)|base.B2i32(e == aD) != 0 {
		goto w
	}
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	aE = ab
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	o = aE
	w = c
	x = C
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	p = u
D:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	f = w
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	bf = x
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	Q = o
	q = bf
J:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	S = p
L:
	eg = m.G1
	if eg == 0 {
		goto M
	}
	at = Q
N:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	W = at
	z = f
	X = q
	Y = S
c:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	eR = m.G1
	if eR == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = by
	c = bC
	s = bz
	t = bB
	az = bA
	goto n
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = l
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	m.StepsLeft = b
	return 0
o:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	e = bJ
	goto p
q:
	bL = m.G0
	aA = bL - 32
	m.G0 = aA
	n = base.B2i32(c == 0)
	g = aA
	goto r
s:
	if n != 0 {
		W = n
		z = c
		X = s
		Y = t
		goto c
	}
	if c&3 != 0 {
		W = n
		z = c
		X = s
		Y = t
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&31 != 12 {
		W = n
		z = c
		X = s
		Y = t
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	Z = aC
	C = aC
	u = aB
	goto t
u:
	D = Z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27749868 {
		aE = D
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aa != 0 {
		D = aa
		goto U
	}
	ab = aa
	goto v
w:
	m.StepsLeft = b - 1
	Fn5081(m, C, 27749868)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = ab
		i = c
		j = C
		k = u
		l = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = c + 20
	aG = u & 1
	if aG == 0 {
		goto V
	}
	aH = aF
W:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E == 0 {
		goto X
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bU&8220 != 0 {
		goto Y
	}
	aK = E
Z:
	aL = aK
aa:
	o = aH
	w = aL
	x = aG
	goto B
V:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = bT
	goto W
d:
	switch c {
	case 0:
		v = 28506244
		goto b
	default:
	case 2:
		goto ab
	case 6:
		goto ac
	}
	if c&1 != 0 {
		goto ad
	}
	aI = 28507740
ae:
	v = aI
	goto b
ac:
	v = 28506240
	goto b
ab:
	v = 28506236
	goto b
ad:
	aI = 28506172
	goto ae
X:
	aL = 0
	goto aa
Y:
	aJ = E
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bV&8220 != 0 {
		aJ = ac
		goto af
	}
	aK = ac
	goto Z
C:
	F = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	H = w
	aM = F
	aN = F
	aO = F
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	ad = F
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	I = aM
	J = aN
	af = aO
al:
	cf = m.G1
	aP = 0
	if base.B2i32(cf == aP)|base.B2i32(ad == aP) != 0 {
		goto am
	}
	K = H
an:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto ao
	}
	aQ = base.B2i32(K == 2)
ap:
	if aQ != 0 {
		goto aq
	}
	aR = 1
ar:
	if aR != 0 {
		goto as
	}
	aU = I
at:
	cn = m.G1
	if cn == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	cx = m.G1
	if cx == aY {
		h = o
		i = w
		j = x
		k = u
		l = aY
		goto a
	}
	p = aX
	goto D
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = b2
	aM = b4
	aN = b5
	aO = b3
	goto ah
f:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aW
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = I
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aX = 0
	goto e
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ad = cc
	goto aj
ak:
	ce = m.G0
	ae = ce - 16
	m.G0 = ae
	I = 2
	J = ae + 15
	af = ae
	goto al
am:
	m.StepsLeft = b - 1
	cg = Fn10564(m, H, J, 4924)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aV = H
		aW = 0
		goto f
	}
	K = cg
	goto an
ao:
	aQ = J
	goto ap
aq:
	aR = ci
	goto ar
as:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(ad == 1) != 0 {
		goto av
	}
	aT = I
aw:
	aU = aT
	goto at
av:
	m.StepsLeft = b - 1
	cl = Fn9518(m, K)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cm = m.G1
	if cm == aS {
		aV = K
		aW = aS
		goto f
	}
	aT = cl
	goto aw
au:
	m.G0 = af + 16
	aX = aU
	goto e
E:
	aZ = 2
	a0 = 0
	cz = m.G1
	if cz == aZ {
		goto ax
	}
	N = 25332973
	ah = aZ
	a1 = a0
ay:
	cH = m.G1
	if cH == 2 {
		goto az
	}
	a2 = a0
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	ai = a1
aC:
	cQ = m.G1
	a3 = 0
	if base.B2i32(cQ == a3)|base.B2i32(a2 == a3) != 0 {
		goto aD
	}
	a5 = N
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c3 = m.G1
	if c3 == 1 {
		h = o
		i = w
		j = x
		k = p
		l = 2
		goto a
	}
	f = a6
	goto F
ax:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	N = cE
	ah = cF
	a1 = cG
	goto ay
aG:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a4
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	a6 = 0
	goto g
az:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a2 = cN
	goto aA
aB:
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = cP
	goto aC
aD:
	a4 = 0
	m.StepsLeft = b - 1
	cR = Fn9509(m, ai, N, ah, a4)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aG
	}
	a5 = cR
	goto aE
aF:
	a6 = a5
	goto g
G:
	ak = 0
	c5 = m.G1
	if c5 == 2 {
		goto aH
	}
	am = f
	d = p
	a7 = ak
aI:
	dd = m.G1
	if dd == 2 {
		goto aJ
	}
	an = ak
aK:
	dk = m.G1
	if dk == 0 {
		goto aL
	}
	a8 = ak
	O = a7
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
aO:
	do = m.G1
	a9 = 0
	if base.B2i32(do == a9)|base.B2i32(an == a9) != 0 {
		goto aP
	}
	ap = d
aQ:
	dr = m.G1
	if dr == 0 {
		goto aR
	}
aS:
	P = ap
aT:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(an == 1) != 0 {
		goto aU
	}
	bb = P
aV:
	dv = m.G1
	if dv == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		h = o
		i = f
		j = x
		k = p
		l = 3
		goto a
	}
	bf = be
	goto H
aH:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	db = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = da
	d = db
	a7 = dc
	goto aI
i:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bd
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = O
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 12
	be = 0
	goto h
aJ:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	an = dj
	goto aK
aL:
	dl = m.G0
	ao = dl - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = d
	a8 = base.B2i32(d == 0)
	O = ao
	goto aM
aN:
	if a8 != 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if dn&31 == 5 {
		P = d
		goto aT
	}
j:
	goto aO
aP:
	m.StepsLeft = b - 1
	dp = Fn7627(m, d, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bc = d
		bd = 0
		goto i
	}
	ap = dp
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ap
	goto aS
aU:
	m.StepsLeft = b - 1
	dt = Fn9612(m, am, P)
	a = m.M
	b = m.StepsLeft
	ba = 1
	du = m.G1
	if du == ba {
		bc = P
		bd = ba
		goto i
	}
	bb = dt
	goto aV
aW:
	m.G0 = O + 16
	be = bb
	goto h
I:
	bg = o + 4
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Q = bg
	q = int32(uint32(dI)>>8) & 127
	goto J
K:
	ar = 0
	dK = m.G1
	if dK == 2 {
		goto aX
	}
	bi = ar
	bj = ar
aY:
	dR = m.G1
	if dR == 2 {
		goto aZ
	}
	bk = ar
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
	R = bi
	y = bj
a2:
	d1 = m.G1
	if d1 == 0 {
		goto a3
	}
a4:
	d2 = m.G1
	bm = 0
	if base.B2i32(d2 == bm)|base.B2i32(bk == bm) != 0 {
		goto a5
	}
a6:
	d4 = m.G1
	if d4 == 0 {
		goto a7
	}
a8:
	d5 = m.G1
	if d5 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ef = m.G1
	if ef == 1 {
		h = Q
		i = f
		j = q
		k = p
		l = 4
		goto a
	}
	S = bo
	goto L
aX:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bh)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dQ
	bj = dP
	goto aY
ba:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = y
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = R
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	bo = 0
	goto k
aZ:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bk = dX
	goto a0
a1:
	dZ = m.G0
	bl = dZ - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	d0 = Fn7369(m, q)
	a = m.M
	b = m.StepsLeft
	R = d0
	y = bl
	goto a2
a3:
	if R != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5071(m, 25297003, y)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto ba
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.G0 = y + 16
	bo = R
	goto k
M:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	e1 = *(*int64)(unsafe.Add(a, uint32(as+4)))
	e2 = *(*int64)(unsafe.Add(a, uint32(as+12)))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = e2
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 5
	at = as
	goto N
O:
	bp = 0
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	au = f
	av = 25331459
	U = g
	bq = bp
bc:
	er = m.G1
	if er == 2 {
		goto bd
	}
	br = bp
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	ax = bq
bg:
	eA = m.G1
	bs = 0
	if base.B2i32(eA == bs)|base.B2i32(br == bs) != 0 {
		goto bh
	}
bi:
	eD = m.G1
	if eD == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eN = m.G1
	if eN == 1 {
		h = at
		i = f
		j = q
		k = S
		l = 5
		goto a
	}
	goto P
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(T)))
	eo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(T)+12))
	au = en
	av = eo
	U = ep
	bq = eq
	goto bc
bk:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ax
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto l
bd:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	br = ex
	goto be
bf:
	ez = m.G0
	aw = ez - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = U
	ax = aw
	goto bg
bh:
	m.StepsLeft = b - 1
	eB = Fn9362(m, au, av, U)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bk
	}
	goto bi
bj:
	m.G0 = ax + 16
	goto l
Q:
	m.G0 = g + 32
	m.StepsLeft = b
	return f
R:
	m.StepsLeft = b - 1
	Fn5082(m, z, 25275091)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		h = W
		i = z
		j = X
		k = Y
		l = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6540(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bx, by, bz, bA, bB, u, bC, bD, bE, bF, c, g, aI, h, bG int32
	var bH, bI, bJ, bK, bL, bM, e, bN, bO, T, bP, aJ, bQ, bR, U, bS int32
	var bT, v, aK, bU, V, bV, bW, bX, w, bY, W, bZ, b0, b1, b2, b3 int32
	var x, b4, b5, b6, b7, X, Y, aL, aM, b8, b9, ca, cb, cc, cd, ce int32
	var aN, cf, cg, Z, G, aa, H, ch, aO, ci, cj, I, ck, aP, cl, cm int32
	var cn, co, cp, cq, y, cr, cs, ct, cu, cv, aQ, aR, aS, z, A, B int32
	var cw, aT, cx, r, cy, cz, cA, cB, cC, s, cD, cE, cF, cG, cH, cI int32
	var d, aU, ab, aV, aW, aX, cJ, cK, cL, cM, cN, cO, cP, aY, cQ, cR int32
	var cS, aZ, a0, a1, cT, ac, a2, ad, cU, a3, a4, J, C, ae, a5, cV int32
	var cW, cX, af, cY, a6, cZ, c0, c1, a7, a8, c2, ag, a9, c3, c4, c5 int32
	var ba, c6, c7, c8, c9, da, db, dc, dd, t, de, df, dg, dh, di, bb int32
	var ah, dj, bc, bd, be, bf, ai, dk, K, dl, bg, bh, aj, dm, dn, do int32
	var bi, ak, al, dp, L, am, an, ao, dq, ap, dr, ds, dt, du, dv, aq int32
	var dw, dx, dy, i, bj, bk, dz, dA, dB, dC, dD, dE, dF, N, dG, dH int32
	var dI, dJ, O, D, dK, bl, dL, dM, E, dN, P, dO, dP, dQ, Q, dR int32
	var dS, bm, dT, ar, dU, dV, dW, as, at, au, av, dX, dY, dZ, d0, d1 int32
	var d2, aw, d3, d4, d5, d6, d7, ax, bn, bo, bp, d8, d9, ea, ay, az int32
	var eb, ec, ed, ee, ef, eg, aA, eh, ei, ej, R, aB, aC, ek, el, em int32
	var en, eo, ep, eq, aD, er, bq, es, et, aE, eu, br, ev, ew, bs, bt int32
	var ex, ey, ez, eA, eB, eC, aF, eD, eE, eF, eG, eH, j, k, l, n int32
	var o, eI, eJ, eK, eL, eM, eN, F, eO, eP, eQ int32
	var eR, p, eS, aG, eT, bu, bv, f, aH, bw, q int64
	_ = dS
	S = 0
	bx = m.G1
	if bx == 2 {
		goto i
	}
	c = l0
	p = l1
	g = l2
	aI = S
	h = S
j:
	bG = m.G1
	if bG == 2 {
		goto k
	}
	e = S
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	T = aI
n:
	bP = m.G1
	aJ = 0
	if base.B2i32(bP == aJ)|base.B2i32(e == aJ) != 0 {
		goto o
	}
	U = T
p:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto q
	}
	v = base.B2i32(U < 0)
r:
	if v != 0 {
		goto s
	}
	aK = 1
t:
	if aK != 0 {
		goto u
	}
	L = c
	aH = p
	am = g
	an = v
	ao = h
v:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 5) != 0 {
		goto w
	}
x:
	d7 = m.G1
	if d7 == 0 {
		goto y
	}
	ax = L
	bw = aH
	bn = am
	bo = an
	bp = ao
z:
	d8 = m.G1
	if d8 == 0 {
		goto A
	}
	ay = ax
	az = bn
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
D:
	eH = m.G1
	if eH == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eR = *(*int64)(unsafe.Add(a, uint32(u)+4))
	c = bC
	p = eR
	g = bD
	aI = bE
	h = bF
	goto j
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = o
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = n
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	m.StepsLeft = b
	return 0
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	e = bM
	goto l
m:
	bO = 28745332
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	T = bO
	goto n
o:
	m.StepsLeft = b - 1
	bQ = Fn6267(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = c
		q = p
		k = g
		l = T
		n = h
		o = 0
		goto a
	}
	U = bQ
	goto p
q:
	v = U
	goto r
s:
	aK = bS
	goto t
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	w = v
I:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	f = p
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	z = g
	A = w
	B = h
M:
	cw = m.G1
	aT = 0
	if B&base.B2i32(cw == aT) == aT {
		goto N
	}
	bf = z
	ai = A
O:
	dk = m.G1
	if dk != 0 {
		goto P
	}
	K = base.B2i32(f != 0)
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	aj = K
S:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	bi = c
U:
	ak = bi
	al = aj
c:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	L = ak
	aH = f
	am = al
	an = ai
	ao = B
	goto v
F:
	V = 1
	m.StepsLeft = b - 1
	Fn6272(m, c, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == V {
		j = c
		q = p
		k = g
		l = v
		n = h
		o = V
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = bX
	goto I
J:
	W = 0
	bZ = m.G1
	if bZ == 2 {
		goto W
	}
	X = w
	aG = p
	Y = g
	aL = W
	aM = W
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	aN = W
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	G = Y
	aa = aL
	H = aM
ab:
	ch = m.G1
	aO = 0
	if base.B2i32(ch == aO)|base.B2i32(aN == aO) != 0 {
		goto ac
	}
	I = G
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		j = c
		q = p
		k = g
		l = w
		n = h
		o = 2
		goto a
	}
	f = bv
	goto K
W:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	eS = *(*int64)(unsafe.Add(a, uint32(x)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	X = b4
	aG = eS
	Y = b5
	aL = b7
	aM = b6
	goto X
af:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aa
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	bv = 0
	goto d
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aN = ce
	goto Z
aa:
	cg = m.G0
	Z = cg - 16
	m.G0 = Z
	G = Y & 255
	aa = Z + 8
	H = Z
	goto ab
ac:
	m.StepsLeft = b - 1
	ci = Fn12471(m, X, aG, G, aa)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto af
	}
	I = ci
	goto ad
ae:
	if I != 0 {
		goto ag
	}
	eT = *(*int64)(unsafe.Add(a, uint32(H)+8))
	bu = eT
ah:
	m.G0 = H + 16
	bv = bu
	goto d
ag:
	if I == 76 {
		goto ai
	}
	aP = I
aj:
	*(*int32)(unsafe.Add(a, _consts[41])) = aP
	bu = -1
	goto ah
ai:
	aP = 70
	goto aj
L:
	if f < 0 {
		goto ak
	}
al:
	aR = c + 84
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aR
	A = aS
	B = base.B2i32(aS == 0)
	goto M
ak:
	aQ = *(*int32)(unsafe.Add(a, _consts[41]))
	if aQ != 0 {
		ax = c
		bw = f
		bn = aQ
		bo = w
		bp = h
		goto z
	}
	goto al
N:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	di = m.G1
	if di == 0 {
		goto ao
	}
	bd = z
	be = A
ap:
	bf = bd
	ai = be
	goto O
am:
	r = 0
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	d = A
	aU = r
	ab = r
	aV = r
	aW = r
	aX = r
ar:
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	aY = r
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	ac = aU
	a2 = ab
	ad = aX
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
	a3 = ac
	a4 = a2
	J = aW
ax:
	C = a3
	ae = a4
	a5 = aV
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto az
	}
	af = a5
aA:
	cY = m.G1
	a6 = 0
	if base.B2i32(cY == a6)|base.B2i32(aY == a6) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
e:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
f:
	dh = m.G1
	if dh == 1 {
		j = c
		q = f
		k = z
		l = A
		n = B
		o = 3
		goto a
	}
	goto an
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cD
	aU = cI
	ab = cE
	aV = cF
	aW = cG
	aX = cH
	goto ar
aF:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ad
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	goto f
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aY = cP
	goto at
au:
	cR = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if cR != 0 {
		goto aG
	}
	a0 = ab
aH:
	a1 = d + 60
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = base.B2i32(cT <= 0)
	a2 = a0
	ad = a1
	goto av
aG:
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5805(m, cS, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = aZ
	goto aH
aw:
	if ac != 0 {
		goto e
	}
	a3 = 16
	a4 = 0
	J = d + 48
	goto ax
az:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+C-16)))
	af = cX
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn10463(m, af)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aF
	}
	goto aC
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = c1 + C
	a8 = *(*int32)(unsafe.Add(a, uint32(a7-12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b - 1
	Fn5805(m, a8, c2-a8)
	a = m.M
	b = m.StepsLeft
	ag = ae + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c3 = base.B2i32(ag < a9)
	if ag < a9 {
		C = C + 24
		ae = ag
		a5 = c3
		goto ay
	}
	goto e
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5805(m, ba, c5-ba)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5805(m, c6, c7*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	bb = c + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ah != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	bc = c + 92
	*(*int64)(unsafe.Add(a, uint32(bc))) = 0
	bd = bc
	be = ah
	goto ap
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5805(m, ah, dj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	goto aJ
P:
	K = bf
	goto Q
R:
	if K != 0 {
		ak = c
		al = K
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	bh = base.B2i32(bg&16 == 0)
	if bg&16 == 0 {
		ak = c
		al = bh
		goto c
	}
	aj = bh
	goto S
T:
	m.StepsLeft = b - 1
	dn = Fn6546(m, c)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = c
		q = f
		k = aj
		l = ai
		n = B
		o = 4
		goto a
	}
	bi = dn
	goto U
V:
	m.StepsLeft = b
	return f
w:
	ap = 0
	dr = m.G1
	if dr == 2 {
		goto aK
	}
	i = L
	bj = ap
	bk = ap
aL:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	N = ap
aN:
	dG = m.G1
	if dG == 0 {
		goto aO
	}
	O = bj
	D = bk
aP:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(N == bl) != 0 {
		goto aQ
	}
	E = O
aR:
	dN = m.G1
	if dN != 0 {
		goto aS
	}
	P = base.B2i32(D != 64)
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	Q = i
aV:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(N == 1) != 0 {
		goto aW
	}
aX:
	ar = Q
g:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(N == 2) != 0 {
		goto aY
	}
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
a1:
	d6 = m.G1
	if d6 == 1 {
		j = L
		q = aH
		k = am
		l = an
		n = ao
		o = 5
		goto a
	}
	goto x
aK:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	dx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	i = dw
	bj = dy
	bk = dx
	goto aL
b:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = av
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto a1
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	N = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	O = dJ
	D = dI
	goto aP
aQ:
	m.StepsLeft = b - 1
	dL = Fn5177(m, 25258076, D, O)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		as = i
		at = O
		au = D
		av = 0
		goto b
	}
	E = dL
	goto aR
aS:
	P = D
	goto aT
aU:
	if P != 0 {
		ar = i
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if dP&131072 == 0 {
		ar = i
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Q = dQ
	goto aV
aW:
	m.StepsLeft = b - 1
	dS = Fn10666(m, E, Q, 27)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dT = m.G1
	if dT == bm {
		as = Q
		at = E
		au = P
		av = bm
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5215(m, E)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		as = ar
		at = E
		au = P
		av = 2
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d9 = *(*int32)(unsafe.Add(a, _consts[41]))
	ea = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	ay = ea
	az = d9
	goto B
C:
	ec = m.G1
	if ec == 2 {
		goto a2
	}
	R = 25194456
	aB = az
	aC = ay
a3:
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	aD = 0
a5:
	er = m.G1
	bq = 0
	if base.B2i32(er == bq)|base.B2i32(aD == bq) != 0 {
		goto a6
	}
	aE = R
a7:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aD == 1) != 0 {
		goto a8
	}
a9:
	ew = m.G1
	if ew == 0 {
		goto ba
	}
bb:
	eG = m.G1
	if eG == 1 {
		j = ay
		q = bw
		k = az
		l = bo
		n = bp
		o = 6
		goto a
	}
	goto D
a2:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	ei = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	R = eh
	aB = ei
	aC = ej
	goto a3
h:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bt
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	goto bb
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aD = eq
	goto a5
a6:
	m.StepsLeft = b - 1
	es = Fn5177(m, R, aB, aC)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bs = R
		bt = 0
		goto h
	}
	aE = es
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5215(m, aE)
	a = m.M
	b = m.StepsLeft
	br = 1
	ev = m.G1
	if ev == br {
		bs = aE
		bt = br
		goto h
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ba, bb, bc, bd, be, c, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, K, e, L, N, O, P, ay, Q, R, az, aA, bq, br, bs int32
	var bt, bu, bv, bw, r, bx, by, aB, aC, s, f, t, bz, aD, aE, aF int32
	var u, g, aG, bA, bB, bC, v, w, l, bD, aH, n, bE, bF, bG, bH int32
	var bI, h, bJ, bK, bL, bM, bN, bO, bP, S, o, T, aI, aJ, x, y int32
	var bQ, bR, bS, bT, bU, bV, bW, z, bX, bY, aK, A, B, bZ, b0, C int32
	var b1, aL, aM, b2, b3, p, b4, aN, D, b5, aO, b6, aP, b7, i, b8 int32
	var aQ, b9, aR, U, V, ca, cb, cc, W, cd, X, Y, Z, aa, ab, ce int32
	var cf, cg, ch, ci, cj, j, ck, cl, cm, aS, cn, ac, co, cp, ad, aT int32
	var ae, cq, af, E, ag, cr, aU, cs, ct, cu, cv, cw, aV, cx, cy, ah int32
	var aW, cz, cA, cB, cC, cD, cE, cF, aX, cG, cH, F, cI, ai, aj, cJ int32
	var aY, cK, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, cU, a0, cV, cW int32
	var ak, G, al, cX, a1, a2, q, H, am, an, cY, I, J, a3, cZ, a4 int32
	var ao, c0, ap, a5, a6, a7, c1, c2, c3, aq, c4, ar, a8, c5, a9, c6 int32
	var as, at, au, av, aw, ax, c7, c8, c9, da, db, dc, d, dd, de, df int32
	k = 0
	ba = m.G1
	if ba == 2 {
		goto f
	}
	K = l0
	e = l1
	L = l2
	N = l3
	O = l4
	P = l5
	ay = k
	Q = k
	R = k
	az = k
	aA = k
g:
	bq = m.G1
	if bq == 2 {
		goto h
	}
	r = k
i:
	bx = m.G1
	if bx == 0 {
		goto j
	}
	s = ay
	f = az
	t = aA
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	v = s
	w = Q
	l = R
m:
	bD = m.G1
	aH = 0
	if base.B2i32(bD == aH)|base.B2i32(r == aH) != 0 {
		goto n
	}
	ac = v
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	ad = ac
	aT = w
	ae = l
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	af = ad
	E = aT
	ag = ae
s:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	ak = af
	G = E
	al = ag
c:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	a2 = ak
x:
	q = a2
	H = G
	am = al
	an = t
y:
	cY = m.G1
	if cY == 0 {
		goto z
	}
	a6 = e
	a7 = am
A:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 44
	be = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = bf
	e = bp
	L = bg
	N = bh
	O = bi
	P = bj
	ay = bk
	Q = bl
	R = bm
	az = bn
	aA = bo
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ax
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aw
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 44
	m.StepsLeft = b
	return
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	r = bw
	goto i
j:
	by = m.G0
	aB = by - 16
	m.G0 = aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = base.B2i32(aC != 4)
	f = aB
	t = aC
	goto k
l:
	if s != 0 {
		ad = s
		aT = Q
		ae = R
		goto q
	}
	aD = e
	aE = 1
	aF = 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aF + 8
	g = aE + 2
	aG = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if bA == 4 {
		aD = aG
		aE = g
		aF = u
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bB = base.B2i32(uint32(g) <= 255)
	if uint32(g) <= 255 {
		ak = bB
		G = g
		al = u
		goto c
	}
	bC = base.B2i32(1073741824 <= uint32(g))
	if 1073741824 <= uint32(g) {
		af = bC
		E = g
		ag = u
		goto s
	}
	v = f + 12
	w = g
	l = u
	goto m
n:
	n = 0
	bE = m.G1
	if bE == 2 {
		goto G
	}
	S = v
	o = l
	T = 1
	aI = n
	aJ = n
	x = n
	y = n
H:
	bQ = m.G1
	if bQ == 2 {
		goto I
	}
	z = n
J:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	A = aI
	B = aJ
L:
	bZ = m.G1
	if bZ == 0 {
		goto M
	}
	C = S
N:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(z == aL) != 0 {
		goto O
	}
P:
	b3 = m.G1
	if b3 == 0 {
		goto Q
	}
	p = C
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	D = A
T:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	i = D
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	U = x
	V = y
X:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
	W = p
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		as = e
		at = v
		au = w
		av = l
		aw = t
		ax = 0
		goto a
	}
	ac = aS
	goto o
G:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 28
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = bJ
	o = bP
	T = bK
	aI = bL
	aJ = bM
	x = bN
	y = bO
	goto H
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ab
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aa
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 28
	aS = 0
	goto d
I:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	z = bW
	goto J
K:
	bY = m.G0
	aK = bY - 16
	m.G0 = aK
	A = base.B2i32(0 <= o)
	B = aK
	goto L
M:
	if A != 0 {
		p = S
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = b0
	goto N
O:
	aM = 0
	m.StepsLeft = b - 1
	Fn5041(m, C, 25356688, aM)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = C
		Y = A
		Z = x
		aa = y
		ab = aM
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	aN = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aN
	D = aN
	goto T
U:
	aO = 0
	m.StepsLeft = b - 1
	b6 = Fn5603(m, D, aO, 32794, 1610612736, aO, 16)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b7 = m.G1
	if b7 == aP {
		X = p
		Y = D
		Z = x
		aa = y
		ab = aP
		goto b
	}
	i = b6
	goto V
W:
	m.StepsLeft = b - 1
	Fn5613(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = i + 12
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(b9)
	aR = i + 4
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	U = aQ
	V = aR
	goto X
Y:
	m.StepsLeft = b - 1
	cb = Fn5780(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		X = p
		Y = i
		Z = U
		aa = V
		ab = 2
		goto b
	}
	W = cb
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	m.G0 = B + 16
	aS = W
	goto d
p:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	q = ac
	H = w
	am = l
	an = cp
	goto y
r:
	ak = ad
	G = 1
	al = ae
	goto c
t:
	aU = 0
	cs = m.G1
	if cs == 2 {
		goto ab
	}
	ah = E
	aW = aU
ac:
	cz = m.G1
	if cz == 2 {
		goto ad
	}
	aX = aU
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	ai = ah
	aj = aW
ag:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(aX == aY) != 0 {
		goto ah
	}
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
ak:
	a0 = 1
	cV = m.G1
	if cV == a0 {
		as = e
		at = af
		au = E
		av = ag
		aw = t
		ax = a0
		goto a
	}
	goto u
ab:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ah = cx
	aW = cy
	goto ac
al:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto ak
ad:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aX = cF
	goto ae
af:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 4
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = cI
	aj = F
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5041(m, ai, 25349861, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a1 = f - (G<<2+15)&-16
	m.G0 = a1
	a2 = a1
	goto x
z:
	if an == 4 {
		goto am
	}
	ap = e
	a5 = am
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	a6 = ap
	a7 = a5
	goto A
am:
	I = e
	J = H<<2 + q - 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(I+20)))
	*(*int32)(unsafe.Add(a, uint32(J+a3))) = cZ
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	a4 = J - 8
	ao = *(*int32)(unsafe.Add(a, uint32(I+16)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if c0 == a3 {
		I = ao
		J = a4
		goto ao
	}
	ap = ao
	a5 = a4
	goto an
B:
	m.StepsLeft = b - 1
	Fn7021(m, K, H, q, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		as = a6
		at = q
		au = H
		av = a7
		aw = an
		ax = 2
		goto a
	}
	goto C
D:
	aq = f + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c4 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = a8
	if ar == a8 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	a9 = ar + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	m.StepsLeft = b - 1
	Fn5805(m, c6, c5)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = f + 16
	goto E
}
func Fn6825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, br, bs, bt, bu, bv, B, bw, bx, by, ae, aE, aF, bz, bA, bB int32
	var bC, bD, bE, bF, d, bG, bH, aG, aH, aI, aJ, o, i, r, aK, bI int32
	var aL, af, bJ, aM, C, bK, bL, bM, bN, bO, D, bP, bQ, bR, aN, aO int32
	var aP, bS, bT, bU, bV, bW, bX, bY, ag, bZ, b0, ah, aQ, b1, E, F int32
	var ai, b2, aR, b3, b4, j, b5, aj, b6, b7, b8, aS, b9, ca, aT, aU int32
	var aV, cb, cc, cd, ce, cf, cg, G, ch, ci, cj, aW, ck, s, cl, cm int32
	var cn, co, cp, cq, cr, cs, H, ct, cu, cv, cw, cx, cy, cz, cA, aX int32
	var cB, cC, cD, cE, cF, cG, cH, aY, cI, cJ, cK, cL, cM, aZ, a0, cN int32
	var ak, cO, t, a1, cP, I, cQ, cR, cS, l, cT, J, cU, cV, cW, K int32
	var cX, a2, cY, cZ, c0, c1, c2, al, c3, c4, c5, L, am, a3, c6, c7 int32
	var c8, c9, da, db, dc, a4, dd, de, an, df, a5, dg, dh, a6, di, dj int32
	var dk, dl, dm, dn, do, ao, dp, dq, dr, a7, ds, N, dt, du, dv, ap int32
	var dw, a8, O, dx, a9, dy, aq, ar, dz, dA, dB, dC, dD, dE, ba, dF int32
	var dG, as, P, dH, dI, dJ, dK, dL, dM, dN, bb, dO, dP, bc, dQ, bd int32
	var dR, dS, dT, dU, dV, dW, dX, dY, be, dZ, d0, d1, d2, d3, at, au int32
	var d4, Q, d5, d6, d7, bf, u, R, d8, S, d9, ea, eb, ec, ed, v int32
	var ee, ef, eg, eh, ei, k, p, bg, bh, bi, ej, ek, el, em, en, eo int32
	var ep, w, eq, er, av, es, bj, T, U, aw, et, bk, eu, ev, c, ew int32
	var x, ex, ey, bl, ez, eA, V, eB, ax, ay, eC, eD, az, eE, aA, eF int32
	var eG, eH, eI, eJ, W, X, Y, Z, eK, eL, eM, eN, eO, eP, y, eQ int32
	var eR, eS, bm, eT, aa, eU, eV, eW, eX, eY, eZ, e0, e1, ab, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, bn, fa, fb, fc, fd, fe, ff, fg, bo, fh int32
	var fi, fj, fk, fl, bp, fm, bq, fn, e, f, g, fo, fp, fq, fr, fs int32
	var ft, ac, fu, fv, fw int32
	var fx, z, fy, q, fz, aB, n, aC, aD, ad, h float64
	A = 0
	br = m.G1
	if br == 2 {
		goto n
	}
	ae = l0
	aE = A
	aF = A
	z = float64(0)
o:
	bz = m.G1
	if bz == 2 {
		goto p
	}
	d = A
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	o = ae
	i = aE
	r = aF
	aK = A
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	af = o
	q = z
u:
	bJ = m.G1
	aM = 0
	if base.B2i32(bJ == aM)|base.B2i32(d == aM) != 0 {
		goto v
	}
	s = af
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	ak = i
y:
	cO = m.G1
	if cO == 0 {
		u = s
		R = ak
		ad = q
		goto f
	}
	t = s
	a1 = ak
	n = q
z:
	cP = m.G1
	if cP != 0 {
		goto A
	}
	I = t + 16
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	l = I
D:
	cT = m.G1
	if cT != 0 {
		goto E
	}
	J = t + 32
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	K = J
H:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	N = K
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	ap = N
L:
	dw = m.G1
	if dw == 0 {
		u = ap
		R = l
		ad = n
		goto f
	}
	a8 = ap
	O = l
	aC = n
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	ar = a8
O:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	at = ar
	au = O
	aD = aC
S:
	d4 = m.G1
	if d4 != 0 {
		goto T
	}
	Q = at + 16
U:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	bf = Q
W:
	u = bf
	R = au
	ad = aD
f:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	aa = u
Y:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(d == 9) != 0 {
		goto Z
	}
	bq = aa
aa:
	fn = m.G1
	if fn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fx = *(*float64)(unsafe.Add(a, uint32(B)+12))
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ae = bw
	aE = by
	aF = bx
	z = fx
	goto o
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = g
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(ac)+12)) = h
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	m.StepsLeft = b
	return 0
p:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	d = bF
	goto q
r:
	bH = m.G0
	aG = 16
	aH = bH - aG
	m.G0 = aH
	aI = *(*int32)(unsafe.Add(a, uint32(ae+aG)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	o = aI
	i = aJ
	r = aH
	aK = base.B2i32(aJ == 124)
	goto s
t:
	if aK != 0 {
		t = o
		a1 = i
		n = z
		goto z
	}
	if i == 83 {
		at = o
		au = i
		aD = z
		goto S
	}
	if i != 55 {
		a8 = o
		O = i
		aC = z
		goto M
	}
	aL = o + 16
	fy = *(*float64)(unsafe.Add(a, uint32(aL)))
	af = aL
	q = fy
	goto u
v:
	C = 0
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	aB = q
	aN = C
	aO = C
	aP = C
ad:
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	ag = C
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	E = aN
	F = aO
	ai = aP
ah:
	b2 = m.G1
	aR = 0
	if base.B2i32(b2 == aR)|base.B2i32(ag == aR) != 0 {
		goto ai
	}
	j = E
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	aj = F
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
an:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(ag == 1) != 0 {
		goto ao
	}
b:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ck = m.G1
	if ck == 1 {
		e = af
		f = i
		h = q
		g = 0
		goto a
	}
	s = aW
	goto w
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bO)))
	fz = *(*float64)(unsafe.Add(a, uint32(D)))
	bP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aB = fz
	aN = bR
	aO = bP
	aP = bQ
	goto ad
h:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aV
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*float64)(unsafe.Add(a, uint32(G))) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ai
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aW = 0
	goto g
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ag = bY
	goto af
ag:
	b0 = m.G0
	ah = b0 - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aQ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aQ
	b1 = *(*int32)(unsafe.Add(a, _consts[73]))
	E = aQ
	F = b1
	ai = ah
	goto ah
ai:
	m.StepsLeft = b - 1
	b3 = Fn5606(m, E, F, 4, 20)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aT = E
		aU = F
		aV = 0
		goto h
	}
	j = b3
	goto aj
ak:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aB
	aj = base.B2i32(j == 0)
	goto al
am:
	if aj != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b7&8 != 0 {
		goto b
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn10565(m, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b9 = m.G1
	if b9 == aS {
		aT = j
		aU = aj
		aV = aS
		goto h
	}
	goto b
ap:
	m.G0 = ai + 16
	aW = j
	goto g
x:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	H = s
ar:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto as
	}
	aX = 0
at:
	if base.B2i32(ct == 0)|base.B2i32(aX == 0) != 0 {
		goto au
	}
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a0 = 1
	cN = m.G1
	if cN == a0 {
		e = s
		f = i
		h = q
		g = a0
		goto a
	}
	ak = aZ
	goto y
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	H = cs
	goto ar
ax:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + aY
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aY
	aZ = 0
	goto i
as:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aX = cA
	goto at
au:
	m.StepsLeft = b - 1
	Fn8321(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ax
	}
	goto av
aw:
	aZ = H
	goto i
A:
	I = a1
	goto B
C:
	m.StepsLeft = b - 1
	cR = Fn6828(m, I)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		e = t
		f = I
		h = n
		g = 2
		goto a
	}
	l = cR
	goto D
E:
	J = t
	goto F
G:
	m.StepsLeft = b - 1
	cV = Fn6828(m, J)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		e = J
		f = l
		h = n
		g = 3
		goto a
	}
	K = cV
	goto H
I:
	a2 = 0
	cY = m.G1
	if cY == 2 {
		goto ay
	}
	L = l
	am = K
	a3 = a2
az:
	c6 = m.G1
	if c6 == 2 {
		goto aA
	}
	a4 = a2
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	an = a3
aD:
	df = m.G1
	a5 = 0
	if base.B2i32(df == a5)|base.B2i32(a4 == a5) != 0 {
		goto aE
	}
	a6 = L
aF:
	di = m.G1
	if di == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		e = K
		f = l
		h = n
		g = 4
		goto a
	}
	N = a7
	goto J
ay:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(al)))
	c4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	L = c3
	am = c4
	a3 = c5
	goto az
aH:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = L
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	a7 = 0
	goto j
aA:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a4 = dc
	goto aB
aC:
	de = *(*int32)(unsafe.Add(a, _consts[74]))
	an = de
	goto aD
aE:
	m.StepsLeft = b - 1
	dg = Fn8622(m, an, L, am)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aH
	}
	a6 = dg
	goto aF
aG:
	a7 = a6
	goto j
K:
	m.StepsLeft = b - 1
	du = Fn8364(m, N)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = N
		f = l
		h = n
		g = 5
		goto a
	}
	ap = du
	goto L
N:
	a9 = (O - 1) & 65535
	if uint32(a9) <= 151 {
		goto aI
	}
	aq = 25404089
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = aq
	goto O
aI:
	dy = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[75])))
	aq = dy
	goto aJ
P:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	as = 25390330
	P = r
aL:
	dH = m.G1
	if dH == 2 {
		goto aM
	}
	bb = 0
aN:
	dO = m.G1
	if dO == 0 {
		goto aO
	}
aP:
	dQ = m.G1
	bd = 0
	if base.B2i32(dQ == bd)|base.B2i32(bb == bd) != 0 {
		goto aQ
	}
aR:
	dS = m.G1
	if dS == 0 {
		goto aS
	}
aT:
	d2 = m.G1
	if d2 == 1 {
		e = ar
		f = O
		h = aC
		g = 6
		goto a
	}
	goto Q
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(ba)))
	dG = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	as = dF
	P = dG
	goto aL
aU:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(be))) = as
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = P
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	goto aT
aM:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bb = dN
	goto aN
aO:
	dP = m.G0
	bc = dP - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = P
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5069(m, as, P)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aU
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Q = at
	goto U
V:
	m.StepsLeft = b - 1
	d6 = Fn6828(m, Q)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		e = Q
		f = au
		h = aD
		g = 7
		goto a
	}
	bf = d6
	goto W
X:
	S = 0
	d9 = m.G1
	if d9 == 2 {
		goto aV
	}
	k = 1
	p = u
	bg = S
	bh = S
	bi = S
aW:
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	w = S
aY:
	eq = m.G1
	if eq == 0 {
		goto aZ
	}
	T = bg
	U = bh
	aw = bi
a0:
	et = m.G1
	bk = 0
	if base.B2i32(et == bk)|base.B2i32(w == bk) != 0 {
		goto a1
	}
	c = T
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	x = U
a4:
	ex = m.G1
	if ex == 0 {
		goto a5
	}
a6:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(w == 1) != 0 {
		goto a7
	}
e:
	eA = m.G1
	if eA == 0 {
		goto a8
	}
	V = k
a9:
	eB = m.G1
	if eB == 0 {
		goto ba
	}
	ay = V
bb:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(w == 2) != 0 {
		goto bc
	}
bd:
	az = ay
k:
	eE = m.G1
	if eE != 0 {
		goto be
	}
	aA = base.B2i32(c == 0)
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
bh:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(w == 3) != 0 {
		goto bi
	}
c:
	eJ = m.G1
	if eJ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eT = m.G1
	if eT == 1 {
		e = u
		f = R
		h = ad
		g = 8
		goto a
	}
	aa = bm
	goto Y
aV:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = ee
	p = ei
	bg = ef
	bh = eg
	bi = eh
	goto aW
d:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = Z
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aw
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	bm = 0
	goto l
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	w = ep
	goto aY
aZ:
	er = m.G0
	av = er - 16
	m.G0 = av
	es = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bj = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	T = es
	U = bj
	aw = av
	goto a0
a1:
	m.StepsLeft = b - 1
	eu = Fn5606(m, U, T, 14, 20)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		W = k
		X = T
		Y = U
		Z = 0
		goto d
	}
	c = eu
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	x = base.B2i32(k == 0)
	goto a4
a5:
	if x != 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5611(m, c, k)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ez = m.G1
	if ez == bl {
		W = k
		X = c
		Y = x
		Z = bl
		goto d
	}
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	V = base.B2i32(p == 0)
	goto a9
ba:
	if V != 0 {
		az = V
		goto k
	}
	ax = p & 3
	if ax != 0 {
		az = ax
		goto k
	}
	ay = ax
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5611(m, c, p)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		W = ay
		X = c
		Y = x
		Z = 2
		goto d
	}
	goto bd
be:
	aA = az
	goto bf
bg:
	if aA != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eG&8 != 0 {
		goto c
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn10565(m, c)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		W = aA
		X = c
		Y = x
		Z = 3
		goto d
	}
	goto c
bj:
	m.G0 = aw + 16
	bm = c
	goto l
Z:
	eV = m.G1
	if eV == 2 {
		goto bk
	}
	ab = aa
bl:
	e2 = m.G1
	e3 = m.G1
	if e3 == 2 {
		goto bm
	}
	bn = 0
bn:
	if base.B2i32(e2 == 0)|base.B2i32(bn == 0) != 0 {
		goto bo
	}
bp:
	fb = m.G1
	if fb == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fm = m.G1
	if fm == 1 {
		e = aa
		f = R
		h = ad
		g = 9
		goto a
	}
	bq = bp
	goto aa
bk:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ab = e1
	goto bl
br:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + bo
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ab
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + bo
	bp = 0
	goto m
bm:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bn = e9
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn8321(m, ab)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto br
	}
	goto bp
bq:
	bp = ab
	goto m
ab:
	m.G0 = r + 16
	m.StepsLeft = b
	return bq
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, f, g int32
	var aa, ab, ac, y, z, ba, bb, bc, bd, be, bf, bg, k, bh, bi, n int32
	var ad, ae, d, J, i, bj, af, ag, bk, bl, bm, bn, bo, bp, bq, K int32
	var br, bs, bt, bu, bv, bw, bx, by, ah, ai, bz, bA, aj, bB, bC, bD int32
	var bE, bF, bG, ak, bH, bI, bJ, bK, bL, al, bM, A, bN, bO, am, bP int32
	var bQ, bR, bS, bT, bU, bV, L, bW, bX, bY, bZ, b0, b1, b2, b3, an int32
	var ao, b4, b5, B, b6, b7, b8, b9, ca, cb, ap, cc, cd, ce, cf, cg int32
	var aq, ar, ch, l, ci, cj, as, o, p, ck, cl, cm, cn, co, cp, cq int32
	var at, cr, cs, N, C, ct, cu, cv, cw, cx, cy, cz, au, cA, cB, av int32
	var cC, aw, cD, cE, cF, cG, cH, cI, cJ, cK, ax, cL, cM, cN, cO, cP int32
	var cQ, ay, O, cR, az, aA, cS, D, E, cT, cU, cV, aB, cW, q, P int32
	var F, aC, aD, aE, aF, aG, Q, aH, R, cX, S, cY, cZ, c0, c1, c2 int32
	var T, c3, c4, c5, c, aI, aJ, c6, c7, c8, c9, da, db, dc, U, dd int32
	var de, df, dg, dh, di, dj, aK, dk, aL, dl, aM, G, H, dm, dn, I int32
	var do, aN, dp, aO, dq, aP, V, W, dr, ds, X, dt, aQ, du, aR, aS int32
	var aT, aU, dv, dw, dx, dy, dz, dA, Y, dB, dC, dD, dE, dF, r, s int32
	var t, u, v, w, x, dG, dH, dI, dJ, dK, dL, h, dM, dN, dO int32
	var dP, Z, aV, aW, aX int64
	j = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	f = l0
	g = l1
	Z = l2
	aa = j
	ab = j
	ac = j
	y = j
	z = j
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	k = j
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	d = aa
	J = ab
	i = ac
l:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(k == af) != 0 {
		goto m
	}
	A = J
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	l = A
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	o = y
	p = z
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
z:
	cQ = m.G1
	if cQ != 0 {
		goto A
	}
	ay = 1
B:
	O = ay
C:
	cR = m.G1
	if cR == 0 {
		goto D
	}
E:
	aA = O
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	D = l
	E = aA
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	aB = f
J:
	cW = m.G1
	if cW == 0 {
		goto K
	}
	Q = aB
	aH = g
	R = D
L:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	dP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = a3
	g = a9
	Z = dP
	aa = a4
	ab = a5
	ac = a6
	y = a7
	z = a8
	goto h
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = x
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 36
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	k = bg
	goto j
k:
	bi = m.G0
	n = bi - 176
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+172)) = f
	ad = n + 8
	ae = 0
	base.MemoryFill(m, ad, ae, int32(160))
	d = n
	J = ad
	i = ae
	goto l
m:
	ag = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	K = ag
Q:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto R
	}
	ah = ag
S:
	if base.B2i32(br == 0)|base.B2i32(ah == 0) != 0 {
		goto T
	}
	aj = K
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
		r = f
		s = g
		t = J
		u = i
		v = y
		w = z
		x = 0
		goto a
	}
	A = al
	goto n
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	K = bq
	goto Q
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ak
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = K
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ak
	al = 0
	goto c
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ah = by
	goto S
T:
	ai = 1
	m.StepsLeft = b - 1
	bz = Fn5619(m, ai, 12)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ai {
		goto W
	}
	aj = bz
	goto U
V:
	al = aj
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	goto p
q:
	am = 0
	bP = m.G1
	if bP == 2 {
		goto X
	}
	L = am
Y:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	an = am
aa:
	if base.B2i32(bW == 0)|base.B2i32(an == 0) != 0 {
		goto ab
	}
	B = L
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	ch = m.G1
	if ch == ar {
		r = f
		s = g
		t = A
		u = i
		v = y
		w = z
		x = ar
		goto a
	}
	l = aq
	goto r
X:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	L = bV
	goto Y
ae:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + ap
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = L
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + ap
	aq = 0
	goto d
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	an = b3
	goto aa
ab:
	ao = 1
	m.StepsLeft = b - 1
	b4 = Fn5619(m, ao, 52)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ao {
		goto ae
	}
	B = b4
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	aq = B
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	as = base.I32_extend16_s(cj<<8) >> 14
	o = as + 1
	p = as
	goto t
u:
	switch o {
	case 0:
		aA = i
		goto F
	case 1:
		O = i
		goto C
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto v
w:
	cm = m.G1
	if cm == 2 {
		goto af
	}
	N = 25294354
	C = d
ag:
	ct = m.G1
	if ct == 2 {
		goto ah
	}
	au = 0
ai:
	cA = m.G1
	if cA == 0 {
		goto aj
	}
ak:
	cC = m.G1
	aw = 0
	if base.B2i32(cC == aw)|base.B2i32(au == aw) != 0 {
		goto al
	}
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	cO = m.G1
	if cO == 1 {
		r = f
		s = g
		t = l
		u = i
		v = o
		w = p
		x = 2
		goto a
	}
	goto x
af:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	N = cr
	C = cs
	goto ag
ap:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = N
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = C
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	goto ao
ah:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	au = cz
	goto ai
aj:
	cB = m.G0
	av = cB - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = C
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5069(m, N, C)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ay = i
	goto B
D:
	if O != 0 {
		goto aq
	}
	az = -1
ar:
	*(*uint8)(unsafe.Add(a, uint32(l+45))) = uint8(az)
	goto E
aq:
	az = 1
	goto ar
G:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 1
	D = 0
	E = d + 8
	goto H
I:
	m.StepsLeft = b - 1
	cU = Fn6860(m, E, f, g, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		r = f
		s = g
		t = D
		u = E
		v = o
		w = p
		x = 3
		goto a
	}
	aB = cU
	goto J
K:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto as
	}
	aG = D
at:
	Q = d + 8
	aH = q
	R = aG
	goto L
as:
	P = *(*int32)(unsafe.Add(a, uint32(q+180)))
	F = *(*int32)(unsafe.Add(a, uint32(q+176)))
	if P != F {
		goto au
	}
	aE = F
av:
	aF = *(*int32)(unsafe.Add(a, uint32(q+172)))
	m.StepsLeft = b - 1
	aV = Fn12251(m, aF, aE-aF)
	a = m.M
	b = m.StepsLeft
	aW = 1
	if uint64(aW) < uint64(aV) {
		goto aw
	}
	aX = aW
ax:
	aG = base.B2i32(aX == Z)
	goto at
au:
	m.StepsLeft = b - 1
	aC = Fn11859(m, P, 10, F-P)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto ay
	}
	aD = F
az:
	aE = aD
	goto av
ay:
	aD = aC + 1
	goto az
aw:
	aX = aV
	goto ax
M:
	S = 0
	cY = m.G1
	if cY == 2 {
		goto aA
	}
	c = Q
	aI = S
	aJ = S
aB:
	c6 = m.G1
	if c6 == 2 {
		goto aC
	}
	U = S
aD:
	dd = m.G1
	if dd == 0 {
		goto aE
	}
	G = aI
	H = aJ
aF:
	dm = m.G1
	if dm == 0 {
		goto aG
	}
	I = H
aH:
	do = m.G1
	aN = 0
	if base.B2i32(do == aN)|base.B2i32(U == aN) != 0 {
		goto aI
	}
aJ:
	aO = I
aK:
	dq = m.G1
	if dq == 0 {
		goto aL
	}
	V = G
	W = aO
aM:
	dr = m.G1
	if dr == 0 {
		goto aN
	}
	X = c
aO:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(U == 1) != 0 {
		goto aP
	}
b:
	dE = m.G1
	if dE == 1 {
		r = Q
		s = aH
		t = R
		u = E
		v = o
		w = p
		x = 4
		goto a
	}
	goto N
aA:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c = c3
	aI = c5
	aJ = c4
	goto aB
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aU
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aS
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto b
aC:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	U = dc
	goto aD
aE:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if de != 1 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+116)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+72)))
	m.StepsLeft = b - 1
	dh = Fn11897(m, dg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, df, dh<<2)
	a = m.M
	b = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if di != 1 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+120)))
	m.StepsLeft = b - 1
	Fn5708(m, dj)
	a = m.M
	b = m.StepsLeft
f:
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aK != 0 {
		goto aQ
	}
aR:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11573(m, dk)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL != 0 {
		goto aS
	}
aT:
	dl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn11829(m, dl)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c+28)))
	G = aM
	H = base.B2i32(aM == 0)
	goto aF
aQ:
	m.StepsLeft = b - 1
	Fn11939(m, aK)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn12231(m, aL)
	a = m.M
	b = m.StepsLeft
	goto aT
aG:
	if H != 0 {
		aO = H
		goto aK
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+24)))
	I = dn
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn9538(m, I, G)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		aR = c
		aS = G
		aT = I
		aU = 0
		goto e
	}
	goto aJ
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(c+20)))
	V = aP
	W = base.B2i32(aP == 0)
	goto aM
aN:
	if W != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = ds
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn9538(m, X, V)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	du = m.G1
	if du == aQ {
		aR = X
		aS = V
		aT = W
		aU = aQ
		goto e
	}
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 172
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 168
	m.G0 = d + 176
	m.StepsLeft = b
	return R
}
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var h, g, d, E, k, K, L, N, O, am, an, ao, ap, aq, ar, as int32
	var l, at, au, p, av, P, aw, ax, q, r, s, n, t, ay, Q, R int32
	var az, aA, o, aB, F, S, aC, aD, f, u, v, aE, G, aF, aG, i int32
	var aH, H, I, aI, T, aJ, aK, U, aL, aM, aN, J, w, aO, V, W int32
	var aP, aQ, x, aR, X, y, z, A, B, C, D, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	j = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	h = l0
	g = l1
	d = l2
	E = l3
	k = l4
	K = j
	L = j
	N = j
	O = j
c:
	am = m.G1
	if am == 2 {
		goto d
	}
	l = j
e:
	at = m.G1
	if at == 0 {
		goto f
	}
	q = k
	r = K
	s = L
	n = N
	t = O
g:
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(l == Q) != 0 {
		goto h
	}
	o = r
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	f = q
	u = o
	v = s
k:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	i = u
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	I = v
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	U = g
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	J = U
	w = d
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = w
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 36
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ad
	g = al
	d = ae
	E = af
	k = ag
	K = ah
	L = ai
	N = aj
	O = ak
	goto c
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 36
	m.StepsLeft = b
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	l = as
	goto e
f:
	au = m.G0
	p = au - 32
	m.G0 = p
	if k != 0 {
		goto x
	}
y:
	P = d + 20
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 3
	q = aw
	r = ax >> 15
	s = p + 16
	n = p
	t = P
	goto g
x:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av | 2048
	goto y
h:
	R = 1
	m.StepsLeft = b - 1
	az = Fn6741(m, h, r, q, 16, R, s)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == R {
		y = g
		z = d
		A = q
		B = r
		C = s
		D = 0
		goto a
	}
	o = az
	goto i
j:
	F = g + 12
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = S
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(S+4))) = o
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	f = F
	u = aC
	v = aD >> 15
	goto k
l:
	G = 1
	m.StepsLeft = b - 1
	aF = Fn6741(m, h, v, u, 26, G, n)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == G {
		y = g
		z = d
		A = f
		B = u
		C = v
		D = G
		goto a
	}
	i = aF
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(H+4))) = i
	I = H
	goto o
p:
	T = 1
	m.StepsLeft = b - 1
	aJ = Fn6913(m, h, g, E, T, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == T {
		y = g
		z = d
		A = f
		B = i
		C = I
		D = 2
		goto a
	}
	U = aJ
	goto q
r:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	J = aM >> 15
	w = aN
	goto s
t:
	V = 0
	W = 1
	m.StepsLeft = b - 1
	aP = Fn6805(m, h, J, w, 170, 5, V, W, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == W {
		y = J
		z = w
		A = f
		B = i
		C = I
		D = 3
		goto a
	}
	x = aP
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = X
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(X+4))) = x
	m.G0 = n + 32
	goto w
}
func Fn7206(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bB, bC, bD, bE, bF, s, bG, bH, bI, bJ, bK, c, f, aA, aB int32
	var aC, bL, bM, bN, bO, bP, bQ, bR, g, bS, bT, aD, aE, t, d, u int32
	var bU, bV, V, W, bW, aF, bX, bY, h, bZ, X, Y, b0, b1, aG, b2 int32
	var b3, aH, b4, b5, aI, i, b6, b7, aJ, b8, Z, b9, ca, v, cb, cc int32
	var cd, ce, cf, z, cg, ch, ci, cj, A, aK, aL, aM, ck, cl, cm, cn int32
	var co, cp, cq, aN, cr, cs, aa, aO, aP, aQ, aR, aS, ct, B, cu, aT int32
	var C, aU, D, cv, aV, cw, aW, aX, aY, aZ, a0, cx, ab, ac, cy, a1 int32
	var ad, cz, cA, cB, cC, cD, cE, cF, cG, E, cH, cI, cJ, a2, cK, cL int32
	var F, cM, cN, e, cO, a3, cP, cQ, ae, cR, a4, cS, a5, G, cT, af int32
	var cU, cV, cW, cX, cY, j, cZ, c0, c1, c2, c3, c4, ag, ah, ai, aj int32
	var a6, a7, c5, c6, c7, c8, c9, da, db, a8, dc, dd, ak, a9, al, am int32
	var de, ba, df, dg, dh, di, dj, dk, dl, dm, dn, k, do, dp, dq, dr int32
	var H, ds, dt, I, du, J, dv, w, dw, dx, dy, dz, dA, K, dB, dC int32
	var dD, dE, L, bb, bc, bd, dF, dG, dH, dI, dJ, dK, dL, be, dM, dN int32
	var an, bf, bg, bh, bi, bj, dO, N, dP, bk, O, bl, P, dQ, bm, dR int32
	var bn, bo, bp, bq, br, dS, ao, ap, dT, bs, aq, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, Q, d2, d3, d4, d5, ar, d6, as, d7, d8, d9, ea, eb int32
	var l, ec, ed, ee, ef, eg, eh, at, au, av, R, bt, bu, ei, ej, ek int32
	var el, em, en, eo, bv, ep, eq, aw, bw, ax, ay, er, bx, es, et, by int32
	var eu, ev, ew, ex, ey, ez, eA, n, eB, eC, eD, bz, eE, bA, eF, S int32
	var T, U, eG, eH, az, eI, eJ, eK, o, p, q, r, eL, eM, eN, eO int32
	var eP, eQ, x, eR, eS, eT int32
	_ = df
	y = 0
	bB = m.G1
	if bB == 2 {
		goto p
	}
	c = l0
	f = l1
	aA = y
	aB = y
	aC = y
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	g = y
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	t = aA
	d = aB
	u = aC
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	W = t
w:
	bW = m.G1
	aF = 0
	if base.B2i32(bW == aF)|base.B2i32(g == aF) != 0 {
		goto x
	}
	h = f
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	i = W
A:
	b6 = m.G1
	if b6 != 0 {
		goto B
	}
	if i != 0 {
		H = i
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = base.B2i32(b7 == 0)
D:
	b8 = m.G1
	if aJ|b8 == 0 {
		goto E
	}
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	a5 = i
I:
	G = a5
d:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
K:
	H = G
C:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	I = c
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	J = I
O:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	ar = J
R:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	bA = ar
T:
	eF = m.G1
	if eF == 0 {
		goto U
	}
	S = bA
	T = h
	U = H
b:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	az = S
W:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	eK = m.G1
	if eK == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
p:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bG
	f = bK
	aA = bH
	aB = bI
	aC = bJ
	goto q
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	m.StepsLeft = b
	return
r:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
	goto s
t:
	bT = m.G0
	aD = bT - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c+32)))
	t = base.B2i32(aE == 0)
	d = aD
	u = aE
	goto u
v:
	if t != 0 {
		S = c
		T = f
		U = t
		goto b
	}
	if u&3 != 0 {
		S = c
		T = f
		U = t
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	V = bV & 8
	if V != 0 {
		S = c
		T = f
		U = V
		goto b
	}
	W = V
	goto w
x:
	m.StepsLeft = b - 1
	bX = Fn9477(m, f)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = c
		p = f
		q = W
		r = 0
		goto a
	}
	h = bX
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+32)))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b0&12288 != 4096 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b1&12288 != 4096 {
		goto c
	}
	aG = 16
	b2 = *(*int32)(unsafe.Add(a, uint32(X+aG)))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y+aG)))
	if b2 != b3 {
		goto c
	}
	aH = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(X+aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(Y+aH)))
	if b4 == b5 {
		aI = 6
		goto aa
	}
c:
	aI = 0
aa:
	i = aI
	goto A
B:
	aJ = i
	goto D
E:
	Z = c + 56
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9 + 1
	G = Z
	goto d
F:
	v = 0
	cb = m.G1
	if cb == 2 {
		goto ab
	}
	A = d
	aK = v
	aL = v
	aM = v
ac:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	aN = v
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	aT = v
	C = aK
	aU = aL
	D = aM
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	ac = aU
ai:
	cy = m.G1
	a1 = 0
	if base.B2i32(cy == a1)|base.B2i32(aN == a1) != 0 {
		goto aj
	}
e:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
f:
	a2 = 1
	cK = m.G1
	if cK == a2 {
		o = c
		p = h
		q = i
		r = a2
		goto a
	}
	goto G
ab:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cg
	aK = cj
	aL = ch
	aM = ci
	goto ac
al:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ad
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	goto f
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aN = cq
	goto ae
af:
	cs = m.G0
	aa = cs - 16
	m.G0 = aa
	aO = *(*int32)(unsafe.Add(a, _consts[67]))
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	if aP != 0 {
		B = aP
		goto g
	}
	m.StepsLeft = b - 1
	aQ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if aS == aR {
		B = aR
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	B = ct
g:
	cu = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aT = base.B2i32(B != cu)
	C = aa
	aU = B
	D = aO
	goto ag
ah:
	if aT == 0 {
		goto am
	}
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	if aX != 0 {
		ab = aX
		goto h
	}
	m.StepsLeft = b - 1
	aY = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		ab = aZ
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	ab = cx
h:
	ac = ab
	goto ai
am:
	aV = D + 48
	cw = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cw + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	goto e
aj:
	ad = 0
	m.StepsLeft = b - 1
	Fn11442(m, ac, D, ad, ad, A)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto al
	}
	goto e
ak:
	m.G0 = C + 16
	goto f
H:
	F = c + 56
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cM + 1
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	if cN != 0 {
		G = F
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	cO = *(*int32)(unsafe.Add(a, uint32(e+184)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if cO != a3 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cP != cQ {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10057(m, e, a3)
	a = m.M
	b = m.StepsLeft
i:
	ae = e + 48
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	a4 = cR - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cS == 0 {
		goto an
	}
ao:
	a5 = F
	goto I
an:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ao
J:
	af = 0
	cU = m.G1
	if cU == 2 {
		goto ap
	}
	ag = 3484
	ah = c
	ai = 3483
	aj = c
	a6 = af
	a7 = af
aq:
	c5 = m.G1
	if c5 == 2 {
		goto ar
	}
	a8 = af
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	al = a6
	am = a7
au:
	de = m.G1
	ba = 0
	if base.B2i32(de == ba)|base.B2i32(a8 == ba) != 0 {
		goto av
	}
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dr = m.G1
	if dr == 1 {
		o = c
		p = h
		q = G
		r = 2
		goto a
	}
	goto K
ap:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ag = cZ
	ah = c0
	ai = c1
	aj = c2
	a6 = c4
	a7 = c3
	goto aq
ay:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	goto j
ar:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a8 = db
	goto as
at:
	dd = m.G0
	ak = dd - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	a9 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a9
	al = a9
	am = ak
	goto au
av:
	m.StepsLeft = b - 1
	df = Fn5258(m, al, ag, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ay
	}
	goto aw
ax:
	m.G0 = am + 16
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	I = dt
	goto M
N:
	if I != 0 {
		ar = I
		goto R
	}
	J = d + 12
	goto O
P:
	w = 0
	dw = m.G1
	if dw == 2 {
		goto az
	}
	L = J
	bb = w
	bc = w
	bd = w
aA:
	dF = m.G1
	if dF == 2 {
		goto aB
	}
	be = w
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
	bk = w
	O = bb
	bl = bc
	P = bd
aE:
	dQ = m.G1
	if dQ == 0 {
		goto aF
	}
	ap = bl
aG:
	dT = m.G1
	bs = 0
	if base.B2i32(dT == bs)|base.B2i32(be == bs) != 0 {
		goto aH
	}
k:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
l:
	d5 = m.G1
	if d5 == 1 {
		o = J
		p = h
		q = H
		r = 3
		goto a
	}
	goto Q
az:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	dC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dB
	bb = dE
	bc = dC
	bd = dD
	goto aA
aJ:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aq
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	goto l
aB:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = dL
	goto aC
aD:
	dN = m.G0
	an = dN - 16
	m.G0 = an
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	if bg != 0 {
		N = bg
		goto m
	}
	m.StepsLeft = b - 1
	bh = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bh
	bi = 0
	bj = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	if bj == bi {
		N = bi
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	N = dO
m:
	dP = *(*int32)(unsafe.Add(a, uint32(bf+44)))
	bk = base.B2i32(N != dP)
	O = an
	bl = N
	P = bf
	goto aE
aF:
	if bk == 0 {
		goto aK
	}
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	if bo != 0 {
		ao = bo
		goto n
	}
	m.StepsLeft = b - 1
	bp = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bp
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	if br == bq {
		ao = bq
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(br+12)))
	ao = dS
n:
	ap = ao
	goto aG
aK:
	bm = P + 48
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dR + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	goto k
aH:
	aq = 0
	m.StepsLeft = b - 1
	Fn11442(m, ap, P, aq, aq, L)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aJ
	}
	goto k
aI:
	m.G0 = O + 16
	goto l
S:
	as = 0
	d7 = m.G1
	if d7 == 2 {
		goto aL
	}
	at = 3486
	au = d
	av = 3487
	R = d
	bt = as
	bu = as
aM:
	ei = m.G1
	if ei == 2 {
		goto aN
	}
	bv = as
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	ax = bt
	ay = bu
aQ:
	er = m.G1
	bx = 0
	if base.B2i32(er == bx)|base.B2i32(bv == bx) != 0 {
		goto aR
	}
	by = R
aS:
	eu = m.G1
	if eu == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eE = m.G1
	if eE == 1 {
		o = ar
		p = h
		q = H
		r = 4
		goto a
	}
	bA = bz
	goto T
aL:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 24
	eb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	at = ec
	au = ed
	av = ee
	R = ef
	bt = eh
	bu = eg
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
	n = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ax
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 24
	bz = 0
	goto o
aN:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bv = eo
	goto aO
aP:
	eq = m.G0
	aw = eq - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bw = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bw
	ax = bw
	ay = aw
	goto aQ
aR:
	m.StepsLeft = b - 1
	es = Fn5258(m, ax, at, au, av, R)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aU
	}
	by = es
	goto aS
aT:
	m.G0 = ay + 16
	bz = by
	goto o
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return
V:
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	az = eH
	goto W
X:
	m.StepsLeft = b - 1
	Fn5041(m, az, 25263828, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		o = az
		p = T
		q = U
		r = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7311(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, e, O, B, l int32
	var n, aO, aP, aQ, aR, aS, aT, aU, d, aV, ah, aW, aX, r, aY, ai int32
	var aZ, a0, aj, a1, P, a2, c, a3, ak, s, t, a4, al, am, an, u int32
	var C, D, Q, a5, a6, a7, R, a8, S, ao, ap, T, U, V, W, X int32
	var a9, aq, v, Y, E, ba, w, bb, F, bc, bd, be, Z, bf, x, G int32
	var bg, ar, as, at, o, H, I, aa, bh, bi, bj, ab, bk, ac, au, av int32
	var ad, aw, ax, ay, az, y, J, K, z, L, bl, bm, bn, ae, bo, N int32
	var aA, af, aB, aC, bp, ag, bq, br, bs, aD, bt, f, g, h, i, j int32
	var k, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	p = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	e = l0
	O = p
	B = p
	l = p
	n = p
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	d = p
f:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(d == ah) != 0 {
		goto g
	}
	r = O
h:
	aY = m.G1
	if r != 0 {
		goto i
	}
	ai = 1
j:
	if ai != 0 {
		goto k
	}
	c = e
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	s = r
	t = B
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	am = s
	an = l
p:
	u = am
	C = t
	D = an
	Q = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	R = Q
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	U = u
	V = C
	W = D
	X = R
u:
	a9 = m.G1
	if a9 == 0 {
		y = c
		J = U
		K = V
		z = W
		L = X
		goto b
	}
	aq = U
	v = V
	Y = W
	E = X
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	w = base.B2i32(-5 < v)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = v
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	Z = c
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	x = Z
	G = F
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	as = w
	at = Y
F:
	o = as
	H = G
	I = at
	aa = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	ab = aa
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	aw = o
	ax = H
	ay = I
	az = ab
K:
	y = x
	J = aw
	K = ax
	z = ay
	L = az
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	ae = y
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	N = ae
	aA = J
	af = K
	aB = z
	aC = L
O:
	bp = m.G1
	if bp != 0 {
		goto P
	}
	ag = af - 5
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	aD = N
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aJ
	O = aN
	B = aK
	l = aL
	n = aM
	goto d
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = k
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	d = aU
	goto f
g:
	m.StepsLeft = b - 1
	aW = Fn7258(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = e
		g = O
		h = B
		i = l
		j = n
		k = 0
		goto a
	}
	r = aW
	goto h
i:
	ai = aY
	goto j
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	P = e
V:
	a2 = m.G1
	if a2 == 0 {
		goto W
	}
	c = P
	goto l
U:
	m.StepsLeft = b - 1
	a0 = Fn7310(m, 0, e)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		f = e
		g = r
		h = B
		i = l
		j = n
		k = aj
		goto a
	}
	P = a0
	goto V
W:
	m.StepsLeft = b
	return P
m:
	ak = base.I32_extend8_s(r)
	s = base.B2i32(ak <= 0)
	t = ak
	goto n
o:
	if s != 0 {
		aq = s
		v = t
		Y = l
		E = n
		goto v
	}
	if 4 < uint32(t) {
		N = c
		aA = s
		af = t
		aB = l
		aC = n
		goto O
	}
	al = 0
	am = al
	an = al
	goto p
r:
	m.StepsLeft = b - 1
	a6 = Fn7258(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = c
		g = u
		h = C
		i = D
		j = Q
		k = 2
		goto a
	}
	R = a6
	goto s
t:
	S = R << (uint(u) % 32)
	ao = int32(int64(S) | int64(D))
	ap = u + 8
	T = C - 1
	if T != 0 {
		u = ap
		C = T
		D = ao
		Q = S
		goto q
	}
	U = ap
	V = T
	W = ao
	X = S
	goto u
w:
	w = aq
	goto x
y:
	if w != 0 {
		x = c
		G = v
		goto D
	}
	F = v + 5
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn7310(m, F, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		f = c
		g = w
		h = F
		i = Y
		j = E
		k = 3
		goto a
	}
	Z = bd
	goto B
C:
	m.StepsLeft = b
	return Z
E:
	ar = -1
	if 0 <= G {
		y = x
		J = w
		K = G
		z = ar
		L = E
		goto b
	}
	as = 0
	at = ar
	goto F
H:
	m.StepsLeft = b - 1
	bi = Fn7258(m, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = x
		g = o
		h = H
		i = I
		j = aa
		k = 4
		goto a
	}
	ab = bi
	goto I
J:
	ac = ab << (uint(o) % 32)
	au = int32(int64(ac) | int64(int32(int64(int32(255)<<(uint(o)%32))^int64(int32(-1)))&I))
	av = o + 8
	ad = H + 1
	if ad != 0 {
		o = av
		H = ad
		I = au
		aa = ac
		goto G
	}
	aw = av
	ax = ad
	ay = au
	az = ac
	goto K
L:
	m.StepsLeft = b - 1
	bm = Fn7310(m, z, y)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = y
		g = J
		h = K
		i = z
		j = L
		k = 5
		goto a
	}
	ae = bm
	goto M
N:
	m.StepsLeft = b
	return ae
P:
	ag = af
	goto Q
R:
	m.StepsLeft = b - 1
	br = Fn7310(m, ag, N)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = N
		g = aA
		h = ag
		i = aB
		j = aC
		k = 6
		goto a
	}
	aD = br
	goto S
T:
	m.StepsLeft = b
	return aD
}
func Fn7319(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, aL, aM, c, ae, q int32
	var A, j, af, aN, aO, aP, aQ, aR, aS, aT, k, aU, ag, ah, J, r int32
	var aV, ai, aW, aX, s, aY, aj, B, l, aZ, a0, ak, al, am, t, C int32
	var D, K, a1, a2, an, a3, L, a4, N, ao, ap, O, P, Q, R, S int32
	var a5, aq, ar, d, E, a6, as, at, a7, au, av, n, F, G, T, a8 int32
	var a9, ba, U, bb, V, aw, ax, W, X, Y, Z, aa, bc, ay, az, ab int32
	var aA, bd, aB, o, e, f, g, be, H, I, bf, bg, bh, ac, bi, bj int32
	var bk, ad, bl, bm, bn, u, v, w, x, y, z, bo, bp, bq, br, bs int32
	var bt, p, bu, bv, bw int32
	h = 0
	aC = m.G1
	if aC == 2 {
		goto c
	}
	c = l0
	ae = h
	q = h
	A = h
	j = h
	af = h
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	k = h
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	J = ae
	r = af
h:
	aV = m.G1
	ai = 0
	if base.B2i32(aV == ai)|base.B2i32(k == ai) != 0 {
		goto i
	}
	s = J
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	B = s
	l = A
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	al = B
	am = q
n:
	t = al
	C = am
	D = l
	K = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	L = K
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	P = t
	Q = C
	R = D
	S = L
s:
	a5 = m.G1
	if a5 == 0 {
		o = P
		e = Q
		f = R
		g = S
		goto a
	}
	aq = P
	ar = Q
	d = R
	E = S
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	au = aq
	av = ar
v:
	n = au
	F = av
	G = d
	T = E
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	U = T
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	X = n
	Y = F
	Z = G
	aa = U
A:
	bc = m.G1
	if bc == 0 {
		o = X
		e = Y
		f = Z
		g = aa
		goto a
	}
	ay = X
	az = Y
	ab = Z
	aA = aa
B:
	bd = m.G1
	if bd != 0 {
		goto C
	}
	aB = ab - 5
D:
	o = ay
	e = aB
	f = ab
	g = aA
a:
	be = m.G1
	if be == 0 {
		goto E
	}
	H = c
	I = o
F:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	ac = H
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	ad = ac
J:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aH
	ae = aM
	q = aI
	A = aJ
	j = aL
	af = aK
	goto d
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = b
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	k = aT
	goto f
g:
	ag = m.G0
	ah = ag - 16
	m.G0 = ah
	J = ag
	r = ah
	goto h
i:
	m.StepsLeft = b - 1
	aW = Fn7258(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = c
		v = J
		w = q
		x = A
		y = j
		z = 0
		goto b
	}
	s = aW
	goto j
k:
	if s != 0 {
		aj = base.I32_extend8_s(s)
		B = base.B2i32(aj <= 0)
		l = aj
		goto l
	}
	o = s
	e = 0
	f = A
	g = j
	goto a
m:
	if B != 0 {
		aq = B
		ar = q
		d = l
		E = j
		goto t
	}
	a0 = base.B2i32(4 < uint32(l))
	if 4 < uint32(l) {
		ay = a0
		az = q
		ab = l
		aA = j
		goto B
	}
	ak = 0
	al = ak
	am = ak
	goto n
p:
	m.StepsLeft = b - 1
	a2 = Fn7258(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	a3 = m.G1
	if a3 == an {
		u = c
		v = t
		w = C
		x = D
		y = K
		z = an
		goto b
	}
	L = a2
	goto q
r:
	N = L << (uint(t) % 32)
	ao = int32(int64(N) | int64(C))
	ap = t + 8
	O = D - 1
	if O != 0 {
		t = ap
		C = ao
		D = O
		K = N
		goto o
	}
	P = ap
	Q = ao
	R = O
	S = N
	goto s
u:
	as = base.B2i32(-5 < d)
	if as == 0 {
		goto N
	}
	at = -1
	a7 = base.B2i32(0 <= d)
	if 0 <= d {
		o = a7
		e = at
		f = d
		g = E
		goto a
	}
	au = 0
	av = at
	goto v
N:
	o = as
	e = d + 5
	f = d
	g = E
	goto a
x:
	m.StepsLeft = b - 1
	a9 = Fn7258(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		u = c
		v = n
		w = F
		x = G
		y = T
		z = 2
		goto b
	}
	U = a9
	goto y
z:
	V = U << (uint(n) % 32)
	aw = int32(int64(V) | int64(int32(int64(int32(255)<<(uint(n)%32))^int64(int32(-1)))&F))
	ax = n + 8
	W = G + 1
	if W != 0 {
		n = ax
		F = aw
		G = W
		T = V
		goto w
	}
	X = ax
	Y = aw
	Z = W
	aa = V
	goto A
C:
	aB = az
	goto D
E:
	H = c + 24
	I = r + 12
	goto F
G:
	m.StepsLeft = b - 1
	bg = Fn9388(m, H, e, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		u = H
		v = I
		w = e
		x = f
		y = g
		z = 3
		goto b
	}
	ac = bg
	goto H
I:
	if ac == 0 {
		bk = *(*int32)(unsafe.Add(a, _consts[0]))
		ad = bk
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.G0 = r + 16
	m.StepsLeft = b
	return bj
K:
	m.StepsLeft = b - 1
	Fn5041(m, ad, 25238782, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		u = ad
		v = I
		w = e
		x = f
		y = g
		z = 4
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bt, bu, bv, bw, bx, o, by, bz, bA, am, c, h, bB, bC, bD int32
	var bE, bF, bG, bH, i, bI, aG, aH, bJ, an, ao, bK, aI, aJ, aK, bL int32
	var bM, D, bN, aL, j, O, aM, bO, bP, aN, bQ, bR, bS, bT, bU, aO int32
	var bV, bW, P, aP, bX, bY, bZ, b0, b1, b2, b3, aQ, b4, b5, Q, b6 int32
	var aR, ap, b7, b8, p, b9, aS, ca, aT, cb, cc, cd, ce, cf, cg, aU int32
	var ch, ci, cj, aV, aW, ck, aX, R, cl, cm, aq, cn, co, cp, cq, cr int32
	var S, cs, ct, cu, cv, ar, T, aY, E, cw, cx, cy, cz, cA, cB, cC int32
	var q, cD, aZ, cE, U, a0, k, d, a1, cF, V, cG, a2, a3, a4, W int32
	var cH, a5, a6, cI, cJ, X, cK, cL, a7, cM, as, cN, r, F, cO, cP int32
	var cQ, G, cR, a8, a9, Y, H, ba, cS, at, bb, bc, Z, aa, ab, cT int32
	var cU, cV, ac, cW, cX, cY, bd, cZ, I, J, K, L, N, c0, c1, c2 int32
	var c3, c4, c5, ad, c6, c7, c8, au, c9, be, s, e, l, da, db, dc int32
	var ae, dd, bf, av, de, af, df, dg, dh, di, dj, ag, dk, dl, dm, bg int32
	var bh, bi, dn, do, dp, dq, dr, ds, dt, aw, du, dv, ax, bj, dw, ah int32
	var ai, ay, dx, bk, dy, dz, f, dA, az, dB, dC, dD, bl, dE, dF, bm int32
	var bn, bo, dG, dH, dI, dJ, dK, dL, aj, dM, dN, dO, bp, dP, aA, dQ int32
	var bq, dR, dS, aB, dT, dU, dV, t, u, v, w, dW, dX, dY, dZ, d0 int32
	var d1, x, d2, d3, d4 int32
	var aC, d5, d6, d7, ak, n, y, aD, g, d8, z, d9, br, al, ea, aE float64
	var bs, A, B, C float64
	aF = 0
	aC = float64(0)
	bt = m.G1
	if bt == 2 {
		goto j
	}
	am = l0
	c = l1
	ak = aC
	h = aF
	n = aC
	y = aC
k:
	bB = m.G1
	if bB == 2 {
		goto l
	}
	i = aF
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	ao = am
o:
	bK = m.G1
	aI = 0
	if base.B2i32(bK == aI)|base.B2i32(i == aI) != 0 {
		goto p
	}
	D = ao
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	j = D
	O = h
s:
	aM = 1
	bO = m.G1
	if bO|O == 0 {
		R = j<<(uint(aM)%32) | aM
		goto t
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	aX = O
v:
	R = aX
t:
	cl = m.G1
	if cl != 0 {
		goto w
	}
	aD = base.F64_convert_i32_u(j)
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	be = c
z:
	s = j
	e = be
	g = aD
	l = R
c:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	z = y
B:
	dc = m.G1
	if dc != 0 {
		goto C
	}
	ae = base.F64_lt(z, float64(0))
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	av = ae
	al = n
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	aA = av
H:
	dQ = m.G1
	if dQ == 0 {
		goto I
	}
	bq = aA
	bs = al
J:
	dR = m.G1
	if dR == 0 {
		goto K
	}
	aB = bq
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 36
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	d5 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d6 = *(*float64)(unsafe.Add(a, uint32(o)+20))
	d7 = *(*float64)(unsafe.Add(a, uint32(o)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = by
	c = bA
	ak = d5
	h = bz
	n = d6
	y = d7
	goto k
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = w
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(x)+20)) = B
	*(*float64)(unsafe.Add(a, uint32(x)+28)) = C
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 36
	m.StepsLeft = b
	return 0
l:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto m
n:
	if c == 0 {
		goto P
	}
	aG = 0
	aH = base.B2i32(c&3 == aG)
	if aH == aG {
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(bJ&8223 == 8202)
	if an == 0 {
		goto R
	}
	ao = an
	goto o
P:
	s = am
	e = c
	g = float64(0)
	l = h
	goto c
Q:
	s = aH
	e = c
	g = float64(0)
	l = h
	goto c
R:
	s = an
	e = c
	g = float64(0)
	l = h
	goto c
p:
	aJ = 1
	aK = 0
	m.StepsLeft = b - 1
	bL = Fn4209(m, c, aJ, aK)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aJ {
		t = ao
		u = c
		A = ak
		v = h
		B = n
		C = y
		w = aK
		goto a
	}
	D = bL
	goto q
r:
	if !(uint32(D) < 1024) {
		aL = D - 53
		j = aL
		O = base.B2i32(1073741823 < uint32(aL))
		goto s
	}
	s = D
	e = c
	g = float64(0)
	l = h
	goto c
u:
	aN = 0
	bQ = m.G1
	if bQ == 2 {
		goto S
	}
	P = j
	aP = aN
T:
	bX = m.G1
	if bX == 2 {
		goto U
	}
	aQ = aN
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	Q = aP
X:
	b6 = m.G1
	aR = 0
	if base.B2i32(b6 == aR)|base.B2i32(aQ == aR) != 0 {
		goto Y
	}
	p = Q
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	ck = m.G1
	if ck == aW {
		t = j
		u = c
		A = ak
		v = O
		B = n
		C = y
		w = aW
		goto a
	}
	aX = aV
	goto v
S:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aO)))
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	P = bV
	aP = bW
	goto T
ab:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aV = 0
	goto g
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aQ = b3
	goto V
W:
	b5 = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = b5
	goto X
Y:
	ap = 1
	m.StepsLeft = b - 1
	b7 = Fn4179(m, Q, ap, ap)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ap {
		goto ab
	}
	p = b7
	goto Z
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if aS&16384 != 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = P
	aT = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aT
	aV = p
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(p))) = aS&-16744449 | 32768
	aT = P
	goto ad
w:
	aD = ak
	goto x
y:
	aq = 0
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	ar = c
	T = R
	aY = aq
	E = aq
af:
	cw = m.G1
	if cw == 2 {
		goto ag
	}
	q = aq
ah:
	cD = m.G1
	aZ = 1
	cE = m.G1
	if cE != 0 {
		goto ai
	}
	U = T & aZ
aj:
	if U != 0 {
		goto ak
	}
	a0 = aZ
al:
	if a0 != 0 {
		goto am
	}
	Y = ar
	H = T
	ba = U
an:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
	Z = H
	aa = ba
	ab = E
ap:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto aq
	}
	ac = Y
ar:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(q == 4) != 0 {
		goto as
	}
	bd = ac
at:
	cZ = m.G1
	if cZ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c9 = m.G1
	if c9 == 1 {
		t = j
		u = c
		A = aD
		v = R
		B = n
		C = y
		w = 2
		goto a
	}
	be = au
	goto z
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	ct = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ar = cs
	T = cv
	aY = ct
	E = cu
	goto af
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = N
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = I
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = L
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	au = 0
	goto e
ag:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	q = cC
	goto ah
ai:
	U = aY
	goto aj
ak:
	a0 = cD
	goto al
am:
	k = ar
	d = T
	a1 = U
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF != 0 {
		goto aw
	}
	V = base.B2i32(d == 0)
ax:
	cG = m.G1
	if cG == 0 {
		goto ay
	}
	W = V
az:
	cH = m.G1
	a5 = 0
	if base.B2i32(cH == a5)|base.B2i32(q == a5) != 0 {
		goto aA
	}
	X = k
aB:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto aC
	}
	as = X
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	r = as
	F = W
f:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 2) != 0 {
		goto aF
	}
	G = d
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	a9 = F
aI:
	Y = r
	H = G
	ba = a9
	goto an
aw:
	V = a1
	goto ax
ay:
	if V != 0 {
		r = k
		F = V
		goto f
	}
	a2 = d & 2
	if a2 != 0 {
		r = k
		F = a2
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = base.B2i32(a3&31 != 10)
	if a3&31 != 10 {
		r = k
		F = a4
		goto f
	}
	W = a4
	goto az
aA:
	a6 = 0
	m.StepsLeft = b - 1
	cI = Fn4280(m, k, a6, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		I = k
		J = d
		K = W
		L = E
		N = a6
		goto b
	}
	X = cI
	goto aB
aC:
	m.StepsLeft = b - 1
	cL = Fn4198(m, X)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cM = m.G1
	if cM == a7 {
		I = X
		J = d
		K = W
		L = E
		N = a7
		goto b
	}
	as = cL
	goto aD
aE:
	au = as
	goto e
aF:
	m.StepsLeft = b - 1
	cP = Fn7632(m, d)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		I = r
		J = d
		K = F
		L = E
		N = 2
		goto b
	}
	G = cP
	goto aG
aH:
	a8 = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		k = r
		d = G
		a1 = a8
		goto av
	}
	a9 = a8
	goto aI
ao:
	at = 31
	bb = H >> (uint(at) % 32)
	bc = H>>1 ^ bb - bb
	Z = bc & at
	aa = int32(uint32(H) >> (uint(at) % 32))
	ab = int32(uint32(bc) >> 5)
	goto ap
aq:
	m.StepsLeft = b - 1
	cU = Fn4273(m, Y, aa, ab, Z)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		I = Y
		J = Z
		K = aa
		L = ab
		N = 3
		goto b
	}
	ac = cU
	goto ar
as:
	m.StepsLeft = b - 1
	cX = Fn4198(m, ac)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		I = ac
		J = Z
		K = aa
		L = ab
		N = 4
		goto b
	}
	bd = cX
	goto at
au:
	au = bd
	goto e
A:
	m.StepsLeft = b - 1
	d8 = Fn7652(m, e)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		t = s
		u = e
		A = g
		v = l
		B = n
		C = y
		w = 3
		goto a
	}
	z = d8
	goto B
C:
	ae = s
	goto D
E:
	if ae != 0 {
		bq = ae
		bs = n
		goto J
	}
	bf = base.F64_eq(z, float64(0))
	if bf != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	d9 = Fn12604(m, z)
	a = m.M
	b = m.StepsLeft
	br = base.F64_add(g, d9)
aK:
	av = bf
	al = br
	goto F
aJ:
	br = math.Float64frombits(uint64(0xfff0000000000000))
	goto aK
G:
	af = 0
	df = m.G1
	if df == 2 {
		goto aL
	}
	aE = al
	bg = af
	bh = af
	bi = af
aM:
	dn = m.G1
	if dn == 2 {
		goto aN
	}
	aw = af
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
	ah = bg
	ai = bh
	ay = bi
aQ:
	dx = m.G1
	bk = 0
	if base.B2i32(dx == bk)|base.B2i32(aw == bk) != 0 {
		goto aR
	}
	f = ah
aS:
	dA = m.G1
	if dA == 0 {
		goto aT
	}
	az = ai
aU:
	dB = m.G1
	if dB == 0 {
		goto aV
	}
aW:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aw == 1) != 0 {
		goto aX
	}
d:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		t = av
		u = e
		A = g
		v = l
		B = al
		C = z
		w = 4
		goto a
	}
	aA = bp
	goto H
aL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	ea = *(*float64)(unsafe.Add(a, uint32(ag)))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aE = ea
	bg = dm
	bh = dk
	bi = dl
	goto aM
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bo
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*float64)(unsafe.Add(a, uint32(aj))) = aE
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ay
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	bp = 0
	goto h
aN:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aw = dt
	goto aO
aP:
	dv = m.G0
	ax = dv - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	bj = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bj
	dw = *(*int32)(unsafe.Add(a, _consts[73]))
	ah = bj
	ai = dw
	ay = ax
	goto aQ
aR:
	m.StepsLeft = b - 1
	dy = Fn5606(m, ah, ai, 4, 20)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bm = ah
		bn = ai
		bo = 0
		goto i
	}
	f = dy
	goto aS
aT:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = aE
	az = base.B2i32(f == 0)
	goto aU
aV:
	if az != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dC&8 != 0 {
		goto d
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10565(m, f)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dE = m.G1
	if dE == bl {
		bm = f
		bn = az
		bo = bl
		goto i
	}
	goto d
aY:
	m.G0 = ay + 16
	bp = f
	goto h
I:
	m.StepsLeft = b
	return aA
K:
	dS = *(*int32)(unsafe.Add(a, _consts[79]))
	aB = dS
	goto L
M:
	m.StepsLeft = b - 1
	Fn5041(m, aB, 25338807, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		t = aB
		u = e
		A = g
		v = l
		B = bs
		C = z
		w = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, d, p, N int32
	var ah, ai, aj, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, B, bb, C int32
	var D, i, bc, ak, bd, be, bf, bg, bh, E, bi, bj, bk, bl, F, O int32
	var P, Q, bm, bn, bo, bp, bq, br, bs, bt, al, am, bu, bv, an, bw int32
	var bx, by, bz, bA, bB, bC, G, bD, bE, bF, ao, bG, c, bH, j, bI int32
	var k, bJ, bK, ap, R, bL, bM, S, bN, bO, bP, bQ, bR, q, bS, bT int32
	var bU, bV, bW, H, I, T, aq, U, bX, bY, bZ, b0, b1, b2, b3, V int32
	var b4, b5, ar, l, b6, as, b7, b8, W, b9, ca, at, au, X, cb, av int32
	var cc, cd, aw, ax, ay, az, ce, cf, cg, ch, ci, cj, r, ck, cl, cm int32
	var aA, cn, co, aB, cp, cq, aC, s, Y, cr, aD, Z, cs, aE, ct, cu int32
	var t, cv, e, f, cw, cx, J, cy, cz, cA, aa, aF, aG, cB, ab, cC int32
	var cD, cE, cF, cG, u, cH, cI, cJ, cK, cL, K, L, ac, aH, ad, cM int32
	var cN, cO, cP, cQ, cR, cS, ae, cT, cU, aI, n, cV, aJ, cW, cX, af int32
	var cY, cZ, aK, aL, ag, c0, aM, c1, c2, aN, aO, aP, aQ, c3, c4, c5 int32
	var c6, c7, c8, v, c9, da, db, dc, dd, w, x, y, z, de, df, dg int32
	var dh, di, dj, o, dk, dl, dm int32
	A = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	d = l0
	p = l1
	N = l2
	ah = A
	ai = A
	aj = A
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	h = A
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	C = ah
	D = ai
	i = aj
k:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(h == ak) != 0 {
		goto l
	}
	c = C
m:
	bH = m.G1
	if bH != 0 {
		goto n
	}
	j = c - 2
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	aB = j
u:
	cp = m.G1
	if cp != 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = cq
w:
	s = aB
	Y = aC
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	Z = Y
z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	t = Z
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	e = t
	f = s
a:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	J = d
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	aa = J
	aF = e
	aG = f
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	dd = m.G1
	if dd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aW
	p = a1
	N = aX
	ah = aY
	ai = aZ
	aj = a0
	goto g
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = z
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = a8
	goto i
j:
	ba = m.G0
	B = ba - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	bb = *(*int32)(unsafe.Add(a, _consts[80]))
	C = bb
	D = B + 12
	i = B
	goto k
l:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	F = p
	O = C
	P = 1
	Q = D
N:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto O
	}
	al = 0
P:
	if base.B2i32(bm == 0)|base.B2i32(al == 0) != 0 {
		goto Q
	}
	an = F
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		w = d
		x = C
		y = D
		z = 0
		goto b
	}
	c = ao
	goto m
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bi
	O = bj
	P = bk
	Q = bl
	goto N
T:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = am
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Q
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	ao = 0
	goto c
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto P
Q:
	am = 0
	m.StepsLeft = b - 1
	bu = Fn10854(m, F, O, P, Q, 10, am)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto T
	}
	an = bu
	goto R
S:
	ao = an
	goto c
n:
	j = D
	goto o
p:
	switch j {
	case 0, 8:
		goto q
	default:
	}
	if c == 0 {
		e = c
		f = j
		goto a
	}
	if c&3 != 0 {
		e = c
		f = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&31 != 7 {
		e = c
		f = k
		goto a
	}
	if k&8192 == 0 {
		goto U
	}
	if k&4161536 != 65536 {
		e = c
		f = k
		goto a
	}
	ap = c + 12
V:
	R = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bL&32 == 0 {
		aB = R
		goto u
	}
	s = R
	Y = c + 12
	goto x
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bJ != 2 {
		e = c
		f = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ap = bK
	goto V
r:
	S = 0
	bN = m.G1
	if bN == 2 {
		goto W
	}
	H = d
	I = p
	T = 25269990
	aq = S
	U = S
X:
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	V = S
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
	l = aq
ab:
	b6 = m.G1
	as = 0
	if base.B2i32(b6 == as)|base.B2i32(V == as) != 0 {
		goto ac
	}
	W = I
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	au = H
	X = U
af:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(V == 1) != 0 {
		goto ag
	}
ah:
	cd = m.G1
	if cd == 0 {
		goto ai
	}
aj:
	aA = 1
	cn = m.G1
	if cn == aA {
		w = d
		x = c
		y = j
		z = aA
		goto b
	}
	goto s
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H = bS
	I = bW
	T = bT
	aq = bU
	U = bV
	goto X
d:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = az
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ay
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	goto aj
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	V = b3
	goto Z
aa:
	b5 = m.G0
	ar = b5 - 16
	m.G0 = ar
	l = ar
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn4460(m, I)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aw = H
		ax = I
		ay = U
		az = 0
		goto d
	}
	W = b7
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	at = Fn7584(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	au = at
	X = ca
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5041(m, X, 25207686, l)
	a = m.M
	b = m.StepsLeft
	av = 1
	cc = m.G1
	if cc == av {
		aw = au
		ax = W
		ay = X
		az = av
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aC = c
	goto w
y:
	aD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	Z = aD
	goto z
A:
	aE = 1
	m.StepsLeft = b - 1
	ct = Fn10839(m, s, N, aE, i)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aE {
		w = d
		x = Z
		y = s
		z = 2
		goto b
	}
	t = ct
	goto B
C:
	if t == 2 {
		aa = d
		aF = t
		aG = s
		goto I
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return t
D:
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	J = cx
	goto E
F:
	m.StepsLeft = b - 1
	Fn5041(m, J, 25302953, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		w = J
		x = e
		y = f
		z = 3
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ab = 0
	cC = m.G1
	if cC == 2 {
		goto ak
	}
	K = aa
	L = p
	ac = 25239909
	aH = ab
	ad = ab
al:
	cM = m.G1
	if cM == 2 {
		goto am
	}
	ae = ab
an:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	n = aH
ap:
	cV = m.G1
	aJ = 0
	if base.B2i32(cV == aJ)|base.B2i32(ae == aJ) != 0 {
		goto aq
	}
	af = L
ar:
	cY = m.G1
	if cY == 0 {
		goto as
	}
	aL = K
	ag = ad
at:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
av:
	c2 = m.G1
	if c2 == 0 {
		goto aw
	}
ax:
	dc = m.G1
	if dc == 1 {
		w = aa
		x = aF
		y = aG
		z = 4
		goto b
	}
	goto K
ak:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	K = cH
	L = cL
	ac = cI
	aH = cJ
	ad = cK
	goto al
e:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	goto ax
am:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ae = cS
	goto an
ao:
	cU = m.G0
	aI = cU - 16
	m.G0 = aI
	n = aI
	goto ap
aq:
	m.StepsLeft = b - 1
	cW = Fn4460(m, L)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aN = K
		aO = L
		aP = ad
		aQ = 0
		goto e
	}
	af = cW
	goto ar
as:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aK = Fn7584(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	aL = aK
	ag = cZ
	goto at
au:
	m.StepsLeft = b - 1
	Fn5041(m, ag, 25207686, n)
	a = m.M
	b = m.StepsLeft
	aM = 1
	c1 = m.G1
	if c1 == aM {
		aN = aL
		aO = af
		aP = ag
		aQ = aM
		goto e
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, A, I, T, U, aL int32
	var aM, aN, aO, aP, aQ, aR, e, aS, aT, V, B, f, aU, W, c, d int32
	var X, aV, J, C, aW, Y, aX, k, aY, Z, aZ, l, n, a0, aa, ab int32
	var a1, a2, a3, a4, a5, ac, a6, a7, o, ad, a8, a9, ba, bb, bc, bd int32
	var be, ae, bf, bg, K, D, bh, af, bi, bj, bk, ag, bl, bm, bn, bo int32
	var bp, bq, br, ah, bs, bt, bu, ai, bv, E, bw, bx, aj, by, bz, p int32
	var q, L, bA, ak, bB, bC, bD, bE, bF, al, bG, bH, r, N, bI, bJ int32
	var bK, bL, bM, bN, bO, O, bP, am, bQ, bR, s, bS, bT, an, bU, P int32
	var bV, ao, bW, bX, ap, aq, ar, bY, bZ, b0, b1, b2, b3, as, b4, b5 int32
	var b6, at, b7, F, b8, b9, g, h, t, ca, cb, cc, u, cd, au, av int32
	var aw, ax, Q, ce, ay, cf, cg, ch, ci, cj, az, ck, cl, R, S, cm int32
	var cn, co, cp, cq, cr, cs, ct, aA, cu, cv, cw, cx, cy, cz, cA, cB int32
	var aB, cC, cD, cE, cF, cG, i, cH, v, w, x, y, cI, cJ, cK, cL int32
	var cM, cN, G, cO, cP, cQ int32
	var j, cR float64
	_ = bi
	H = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	A = l0
	I = l1
	T = H
	U = H
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	e = H
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	B = T
	f = U
m:
	aU = m.G1
	if B != 0 {
		goto n
	}
	W = 1
o:
	if W != 0 {
		goto p
	}
	aw = A
	ax = I
	Q = B
q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 4) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	i = Q
a:
	cH = m.G1
	if cH == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	aI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = aH
	I = aK
	T = aI
	U = aJ
	goto i
b:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = v
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = f
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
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
	aT = m.G0
	V = aT - 48
	m.G0 = V
	B = base.B2i32(A == 2)
	f = V
	goto m
n:
	W = aU
	goto o
p:
	c = A
	d = I
	X = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto w
	}
	C = X
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	k = C
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	l = d
	n = k
B:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(e == aa) != 0 {
		goto C
	}
	E = c
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	p = E
	q = l
	L = n
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	F = L
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
	g = p
	h = q
	t = F
c:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	u = g
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	av = t
Q:
	aw = u
	ax = h
	Q = av
	goto q
w:
	if c&1 == 0 {
		C = base.B2i32(c == 0)
		goto x
	}
	J = c >> 1
	if d == 0 {
		i = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(J) >> 31)
	i = J
	goto a
y:
	if C != 0 {
		g = c
		h = d
		t = C
		goto c
	}
	Y = c & 2
	if Y != 0 {
		g = c
		h = d
		t = Y
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aX&31 - 4
	goto z
A:
	switch k {
	case 0:
	default:
		g = c
		h = d
		t = k
		goto c
	case 6:
		p = c
		q = d
		L = k
		goto J
	}
	j = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if d != 0 {
		goto R
	}
S:
	if base.F64_ge(j, float64(0)) != 0 {
		goto T
	}
	Z = base.I32_trunc_sat_f64_s(j)
U:
	i = Z
	goto a
d:
	aZ = *(*int32)(unsafe.Add(a, _consts[81]))
	l = aZ
	n = f + 16
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_le(j, float64(-1))
	goto S
T:
	Z = base.I32_trunc_sat_f64_u(j)
	goto U
C:
	ab = 0
	a1 = m.G1
	if a1 == 2 {
		goto V
	}
	o = n
	ad = ab
W:
	a8 = m.G1
	if a8 == 2 {
		goto X
	}
	ae = ab
Y:
	bf = m.G1
	if bf == 0 {
		goto Z
	}
	D = ad
aa:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(ae == af) != 0 {
		goto ab
	}
ac:
	bk = m.G1
	if bk == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = m.G1
	if bv == 1 {
		v = c
		w = l
		x = n
		y = 0
		goto b
	}
	E = ai
	goto D
V:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	o = a6
	ad = a7
	goto W
ae:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	ai = 0
	goto e
X:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto Y
Z:
	bg = m.G0
	K = bg - 16
	m.G0 = K
	cR = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(K))) = cR
	D = K
	goto aa
ab:
	m.StepsLeft = b - 1
	bi = Fn9366(m, o, 24, 25252830, D)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ae
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	ag = Fn12672(m, o, 32)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto af
	}
ag:
	m.G0 = D + 16
	ai = o
	goto e
af:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bl)
	goto ag
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	goto F
G:
	m.StepsLeft = b - 1
	Fn5041(m, l, 25218271, f)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		v = E
		w = l
		x = n
		y = aj
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ak = 0
	bB = m.G1
	if bB == 2 {
		goto ah
	}
	r = p
	N = ak
ai:
	bI = m.G1
	if bI == 2 {
		goto aj
	}
	O = ak
ak:
	bP = m.G1
	am = 0
	if base.B2i32(bP == am)|base.B2i32(O == am) != 0 {
		goto al
	}
	s = N
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	P = r
ao:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto ap
	}
aq:
	bX = m.G1
	if bX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = m.G1
	if b7 == 1 {
		v = p
		w = q
		x = L
		y = 2
		goto b
	}
	F = at
	goto L
ah:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	bH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = bG
	N = bH
	goto ai
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ar
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	at = 0
	goto f
aj:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	O = bO
	goto ak
al:
	m.StepsLeft = b - 1
	bQ = Fn4231(m, r, 25248711)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ap = r
		aq = N
		ar = 0
		goto g
	}
	s = bQ
	goto am
an:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bT&32 != 0 {
		goto as
	}
	if 2147483648 < uint32(s) {
		goto at
	}
	an = 0 - s
au:
	at = an
	goto f
at:
	bU = *(*int32)(unsafe.Add(a, _consts[81]))
	P = bU
	goto ao
as:
	an = s
	goto au
ap:
	m.StepsLeft = b - 1
	Fn5041(m, P, 25248688, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bW = m.G1
	if bW == ao {
		ap = P
		aq = s
		ar = ao
		goto g
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if q == 0 {
		i = F
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(uint32(b9^-1)>>13) & 1
	i = F
	goto a
N:
	m.StepsLeft = b - 1
	cb = Fn7632(m, g)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = g
		w = h
		x = t
		y = 3
		goto b
	}
	u = cb
	goto O
P:
	au = base.B2i32(u != 2)
	if u != 2 {
		c = u
		d = h
		X = au
		goto v
	}
	av = au
	goto Q
r:
	ay = 2
	cf = m.G1
	if cf == ay {
		goto av
	}
	R = ay
	S = 25218643
aw:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto ax
	}
	aA = 0
ay:
	if base.B2i32(cm == 0)|base.B2i32(aA == 0) != 0 {
		goto az
	}
aA:
	cv = m.G1
	if cv == 0 {
		goto aB
	}
aC:
	cF = m.G1
	if cF == 1 {
		v = aw
		w = ax
		x = Q
		y = 4
		goto b
	}
	goto s
av:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	R = ck
	S = cl
	goto aw
aD:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = S
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	goto aC
ax:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aA = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5104(m, R, S, 25253042)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = f + 48
	m.StepsLeft = b
	return i
}
func Fn7450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, d, e, w, W, aN int32
	var aO, aP, aQ, aR, aS, aT, i, aU, aV, X, Y, f, aW, c, aX, Z int32
	var aY, aa, ab, aZ, a0, a1, a2, a3, x, a4, a5, a6, j, y, ac, a7 int32
	var a8, a9, ba, bb, bc, bd, ad, be, bf, z, bg, ae, bh, bi, af, bj int32
	var bk, bl, bm, bn, bo, bp, A, bq, br, bs, ag, bt, B, bu, k, bv int32
	var l, ah, ai, aj, C, bw, ak, D, bx, E, al, am, by, bz, an, ao int32
	var ap, F, aq, bA, G, n, o, bB, H, bC, bD, bE, bF, bG, p, bH int32
	var bI, bJ, bK, q, I, ar, as, bL, bM, bN, bO, bP, bQ, bR, at, bS int32
	var bT, bU, J, K, bV, au, bW, bX, av, bY, bZ, b0, b1, b2, b3, b4 int32
	var r, b5, b6, b7, aw, ax, b8, ay, az, L, b9, aA, N, aB, ca, cb int32
	var O, cc, cd, ce, P, Q, R, S, cf, cg, ch, ci, cj, ck, s, cl int32
	var cm, cn int32
	var T, U, t, aC, u, aD, V, v int64
	g = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	d = l0
	e = l1
	w = g
	W = g
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	i = g
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	Y = g
	f = W
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	c = w
k:
	aX = m.G1
	if c != 0 {
		goto l
	}
	Z = 1
m:
	if Z != 0 {
		goto n
	}
	k = e
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	n = d
	o = k
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	ay = o
s:
	az = n
	L = ay
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	aA = az
	N = L
	aB = c
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	O = aA
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = aJ
	e = aK
	w = aM
	W = aL
	goto e
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = S
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto g
h:
	aV = m.G0
	X = aV + -64
	m.G0 = X
	Y = base.B2i32(uint32(e-37) <= 4294967260)
	f = X
	goto i
j:
	if Y != 0 {
		aA = d
		N = e
		aB = w
		goto v
	}
	c = d >> 1
	goto k
l:
	Z = aX
	goto m
n:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(i == aa) != 0 {
		goto B
	}
	B = e
C:
	bu = m.G1
	if bu == 0 {
		az = d
		L = B
		goto t
	}
	k = B
	goto o
B:
	ab = 0
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	j = 25342829
	y = 1
	ac = ab
E:
	a7 = m.G1
	if a7 == 2 {
		goto F
	}
	ad = ab
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	z = ac
I:
	bg = m.G1
	ae = 0
	if base.B2i32(bg == ae)|base.B2i32(ad == ae) != 0 {
		goto J
	}
	af = j
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		P = d
		Q = e
		R = c
		S = 0
		goto a
	}
	B = ag
	goto C
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = a4
	y = a5
	ac = a6
	goto E
M:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ag = 0
	goto b
F:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = bd
	goto G
H:
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	z = bf
	goto I
J:
	m.StepsLeft = b - 1
	bh = Fn9509(m, z, j, y, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto M
	}
	af = bh
	goto K
L:
	ag = af
	goto b
p:
	l = f + 49
	ah = c >> 31
	ai = c ^ ah - ah
	T = base.I64_extend_i32_u(ai)
	if k != 10 {
		goto N
	}
	if uint32(ai) < 100 {
		goto O
	}
	ak = l
	u = T
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ak - 2
	aD = 100
	V = base.I64_div_u_s(u, aD)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(u-V*aD)<<1)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bx)
	if 9999 < uint64(u) {
		ak = D
		u = V
		goto P
	}
	E = D
	v = V
Q:
	if 10 <= uint64(v) {
		goto R
	}
	an = -1
	ao = base.I32_wrap_i64(v) | 48
S:
	ap = E + an
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ao)
	F = ap
T:
	if c < 0 {
		goto U
	}
	G = F
V:
	n = l - G
	o = G
	goto q
N:
	U = base.I64_extend_i32_u(k)
	aj = l
	t = T
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aj - 1
	aC = base.I64_div_u_s(t, U)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t-aC*U))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bw)
	if uint64(U) <= uint64(t) {
		aj = C
		t = aC
		goto W
	}
	F = C
	goto T
O:
	E = l
	v = T
	goto Q
R:
	al = 1
	am = base.I32_wrap_i64(v) << (uint(al) % 32)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(E-al))) = uint8(by)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[82]))))
	an = -2
	ao = bz
	goto S
U:
	aq = F - 1
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bA)
	G = aq
	goto V
r:
	H = 0
	bC = m.G1
	if bC == 2 {
		goto X
	}
	q = o
	I = n
	ar = H
	as = H
Y:
	bL = m.G1
	if bL == 2 {
		goto Z
	}
	at = H
aa:
	bS = m.G1
	if bS == 0 {
		goto ab
	}
	J = ar
	K = as
ac:
	bV = m.G1
	au = 0
	if base.B2i32(bV == au)|base.B2i32(at == au) != 0 {
		goto ad
	}
	av = q
ae:
	bY = m.G1
	if bY == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 1
	b8 = m.G1
	if b8 == ax {
		P = n
		Q = o
		R = c
		S = ax
		goto a
	}
	ay = aw
	goto s
X:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bH
	I = bI
	ar = bK
	as = bJ
	goto Y
ag:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aw = 0
	goto c
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	at = bR
	goto aa
ab:
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bU = Fn4618(m)
	a = m.M
	b = m.StepsLeft
	J = bT
	K = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn9478(m, J, q, I, K)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ag
	}
	av = bW
	goto ae
af:
	aw = av
	goto c
u:
	m.G0 = f - -64
	m.StepsLeft = b
	return L
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	O = cb
	goto x
y:
	m.StepsLeft = b - 1
	Fn5041(m, O, 25295071, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		P = O
		Q = N
		R = aB
		S = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a2, a3, a4, a5, a6, C, a7, a8, a9, ba, d, c, am, an, bb int32
	var bc, bd, be, bf, bg, bh, g, bi, bj, ao, ap, D, aq, r, bk, ar int32
	var as, E, bl, at, bm, s, bn, t, bo, au, bp, bq, F, br, G, U int32
	var bs, av, bt, bu, bv, bw, bx, u, by, bz, bA, v, V, aw, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, bJ, ax, W, w, bK, ay, az, aA, aB int32
	var aC, aD, X, bL, aE, bM, bN, I, bO, bP, aF, bQ, J, bR, bS, bT int32
	var x, bU, aG, aH, j, bV, Y, Z, bW, bX, bY, bZ, b0, b1, y, b2 int32
	var b3, b4, aI, aJ, b5, aa, b6, k, z, b7, b8, b9, ab, ca, e, aK int32
	var cb, K, cc, aL, aM, aN, ac, cd, ce, cf, ad, cg, l, ch, ci, L int32
	var cj, N, ck, cl, cm, cn, co, O, cp, cq, cr, cs, h, aO, aP, aQ int32
	var ct, cu, cv, cw, cx, cy, cz, aR, cA, cB, ae, aS, A, cC, cD, af int32
	var P, ag, ah, cE, aT, cF, cG, Q, cH, aU, cI, cJ, ai, cK, cL, cM int32
	var cN, cO, cP, R, cQ, cR, cS, aV, cT, aj, cU, cV, cW, cX, aW, cY int32
	var aX, f, cZ, n, o, p, q, c0, c1, c2, c3, c4, c5, S, c6, c7 int32
	var c8 int32
	var aY, c9, da, aZ, a0, ak, i, db, a1, dc, al, T float64
	B = 0
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	d = l0
	c = l1
	am = B
	an = B
m:
	bb = m.G1
	if bb == 2 {
		goto n
	}
	g = B
o:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	D = am
	aq = B
	r = an
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	E = D
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	s = E
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	t = s
w:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(g == au) != 0 {
		goto x
	}
	F = d
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	G = F
	U = t
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aa = U
C:
	b6 = m.G1
	if b6 == 0 {
		f = aa
		goto a
	}
	k = G
	z = aa
e:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	ab = z
E:
	ca = m.G1
	if ca == 0 {
		f = ab
		goto a
	}
	e = k
	aK = ab
F:
	cb = m.G1
	if cb != 0 {
		goto G
	}
	K = base.B2i32(e == 0)
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	ac = K
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ad = ac
L:
	cg = m.G1
	if cg == 0 {
		f = ad
		goto a
	}
	l = ad
f:
	ch = m.G1
	if ch == 0 {
		goto M
	}
	L = c
N:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aj = e
P:
	cU = m.G1
	if cU == 0 {
		goto Q
	}
R:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	aW = l
V:
	cY = m.G1
	if cY != 0 {
		goto W
	}
	aX = 3
X:
	f = aX
a:
	cZ = m.G1
	if cZ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = a7
	c = a8
	am = a9
	an = ba
	goto m
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = q
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = r
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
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
	bj = m.G0
	ao = bj - 16
	m.G0 = ao
	ap = 1
	D = ap
	aq = base.B2i32(d&ap == 0)
	r = ao
	goto q
r:
	if aq != 0 {
		e = d
		aK = D
		goto F
	}
	if d == c {
		f = D
		goto a
	}
	if c&1 == 0 {
		E = base.B2i32(c == 0)
		goto s
	}
	ar = 1
	if c>>(uint(ar)%32) < d>>(uint(ar)%32) {
		goto Z
	}
	as = -1
aa:
	f = as
	goto a
Z:
	as = 3
	goto aa
t:
	if E != 0 {
		k = d
		z = E
		goto e
	}
	at = c & 2
	if at != 0 {
		k = d
		z = at
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	s = bm&31 - 4
	goto u
v:
	switch s {
	case 0:
		G = d
		U = s
		goto A
	default:
		k = d
		z = s
		goto e
	case 6:
	}
	t = -1
	goto w
x:
	m.StepsLeft = b - 1
	bp = Fn4241(m, c, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		n = d
		o = c
		p = t
		q = 0
		goto b
	}
	F = bp
	goto y
z:
	switch F + 1 {
	case 0:
		aW = t
		goto V
	default:
	case 4:
		f = t
		goto a
	}
	f = F
	goto a
B:
	av = 0
	aY = float64(0)
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	v = G
	V = c
	aZ = aY
	a0 = aY
	aw = av
ac:
	bB = m.G1
	if bB == 2 {
		goto ad
	}
	H = av
ae:
	bI = m.G1
	if bI == 0 {
		goto af
	}
	W = V
	i = aZ
	w = aw
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	X = W
	al = i
	T = a0
ai:
	bL = m.G1
	aE = 0
	if base.B2i32(bL == aE)|base.B2i32(H == aE) != 0 {
		goto aj
	}
	I = X
ak:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(H == 1) != 0 {
		goto al
	}
	J = I
am:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(H == 2) != 0 {
		goto an
	}
	x = J
ao:
	bU = m.G1
	if bU == 0 {
		goto ap
	}
	aH = x
aq:
	j = aH
c:
	bV = m.G1
	if bV == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = 1
	b5 = m.G1
	if b5 == aJ {
		n = G
		o = c
		p = U
		q = aJ
		goto b
	}
	aa = aI
	goto C
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 28
	bx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	c9 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	da = *(*float64)(unsafe.Add(a, uint32(u)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = by
	V = bA
	aZ = c9
	a0 = da
	aw = bz
	goto ac
g:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = Z
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = al
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
	aI = 0
	goto h
ad:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	H = bH
	goto ae
af:
	bJ = m.G0
	ax = bJ - 16
	m.G0 = ax
	ak = *(*float64)(unsafe.Add(a, uint32(V+12)))
	W = base.F64_eq(ak, ak)
	i = ak
	w = ax
	goto ag
ah:
	if W == 0 {
		goto as
	}
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	db = Fn12605(m, i, w+8)
	a = m.M
	b = m.StepsLeft
	az = 0
	aA = base.B2i32(v&1 == az)
	if aA == az {
		goto au
	}
	dc = *(*float64)(unsafe.Add(a, uint32(w)+8))
	X = aA
	al = dc
	T = db
	goto ai
as:
	j = 2
	goto c
at:
	if base.F64_gt(i, float64(0)) != 0 {
		goto av
	}
	ay = 3
aw:
	j = ay
	goto c
av:
	ay = -1
	goto aw
au:
	aB = 1
	a1 = base.F64_convert_i32_s(v >> (uint(aB) % 32))
	if base.F64_gt(a1, i) != 0 {
		goto ax
	}
	aC = aB
ay:
	if base.F64_gt(i, a1) != 0 {
		goto az
	}
	aD = aC
aA:
	j = aD
	goto c
ax:
	aC = 3
	goto ay
az:
	aD = -1
	goto aA
aj:
	m.StepsLeft = b - 1
	bM = Fn4237(m, al)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Y = X
		Z = 0
		goto g
	}
	I = bM
	goto ak
al:
	m.StepsLeft = b - 1
	bP = Fn4198(m, I)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		Y = I
		Z = aF
		goto g
	}
	J = bP
	goto am
an:
	m.StepsLeft = b - 1
	bS = Fn4241(m, v, J)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		Y = J
		Z = 2
		goto g
	}
	x = bS
	goto ao
ap:
	if base.F64_eq(T, float64(0)) != 0 {
		j = x
		goto c
	}
	if x != 1 {
		j = x
		goto c
	}
	if base.F64_lt(T, float64(0)) != 0 {
		goto aB
	}
	aG = -1
aC:
	aH = aG
	goto aq
aB:
	aG = 3
	goto aC
ar:
	m.G0 = w + 16
	aI = j
	goto h
D:
	m.StepsLeft = b - 1
	b8 = Fn7393(m, k, c, 135)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		n = k
		o = c
		p = z
		q = 2
		goto b
	}
	ab = b8
	goto E
G:
	K = aK
	goto H
I:
	if K != 0 {
		l = K
		goto f
	}
	aL = e & 2
	if aL != 0 {
		l = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = base.B2i32(aM&31 != 10)
	if aM&31 != 10 {
		l = aN
		goto f
	}
	ac = aN
	goto J
K:
	m.StepsLeft = b - 1
	ce = Fn4241(m, e, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = e
		o = c
		p = ac
		q = 3
		goto b
	}
	ad = ce
	goto L
M:
	ci = *(*int32)(unsafe.Add(a, _consts[85]))
	L = ci
	goto N
O:
	N = 0
	ck = m.G1
	if ck == 2 {
		goto aD
	}
	h = e
	aO = N
	aP = N
	aQ = N
aE:
	ct = m.G1
	if ct == 2 {
		goto aF
	}
	aR = N
aG:
	cA = m.G1
	if cA == 0 {
		goto aH
	}
	af = h
	P = aO
	ag = aP
	ah = aQ
aI:
	cE = m.G1
	aT = 0
	if base.B2i32(cE == aT)|base.B2i32(aR == aT) != 0 {
		goto aJ
	}
	Q = P
aK:
	cH = m.G1
	if cH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cT = m.G1
	if cT == 1 {
		n = e
		o = L
		p = l
		q = 4
		goto b
	}
	aj = aV
	goto P
aD:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h = cp
	aO = cq
	aP = cs
	aQ = cr
	goto aE
aM:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(R))) = af
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ag
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aV = 0
	goto i
aF:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aR = cz
	goto aG
aH:
	cB = m.G0
	ae = cB - 16
	m.G0 = ae
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	A = h + 4
d:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	cD = Fn7583(m, cC)
	a = m.M
	b = m.StepsLeft
	af = 0
	P = cD
	ag = ae + 15
	ah = ae
	goto aI
j:
	switch h {
	case 0:
		A = 28506244
		goto d
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if h&1 != 0 {
		goto aP
	}
	aS = 28507740
aQ:
	A = aS
	goto d
aO:
	A = 28506240
	goto d
aN:
	A = 28506236
	goto d
aP:
	aS = 28506172
	goto aQ
aJ:
	m.StepsLeft = b - 1
	cF = Fn10564(m, P, ag, 4924)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aM
	}
	Q = cF
	goto aK
aL:
	if Q == 2 {
		ai = af
		goto k
	}
	aU = Q + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cI&32 == 0 {
		ai = aU
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	ai = cJ
k:
	m.G0 = ah + 16
	aV = ai
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	goto R
S:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25202819, r)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		n = aj
		o = L
		p = l
		q = 5
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aX = aW
	goto X
Y:
	m.G0 = r + 16
	m.StepsLeft = b
	return f
}
func Fn7598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, r, ac, ad, ae, d, c, G, af, ag, ah int32
	var ai, aj, ak, al, k, am, e, an, ao, l, n, H, I, ap, J, aq int32
	var ar, as, K, s, at, L, t, N, au, O, u, av, v, o, aw, P int32
	var w, ax, f, Q, g, p, ay, R, x, az, h, S, T, U, V, aA int32
	var i, j, aB, W, aC, aD, y, z, aE, aF, A, aG, aH, aI, B, C int32
	var D, E, aJ, aK, aL, aM, aN, aO, F, aP, aQ, aR int32
	q = 0
	X = m.G1
	if X == 2 {
		goto h
	}
	d = l0
	c = l1
	G = q
i:
	af = m.G1
	if af == 2 {
		goto j
	}
	k = q
k:
	am = m.G1
	if am != 0 {
		goto l
	}
	e = base.B2i32(d == c)
m:
	an = m.G1
	ao = m.G1
	if ao != 0 {
		goto n
	}
	if e != 0 {
		U = c
		V = e
		goto o
	}
	if d == 0 {
		i = c
		j = e
		goto b
	}
	if d&3 != 0 {
		i = c
		j = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l&2048 != 0 {
		i = c
		j = l
		goto b
	}
	n = l
	H = base.B2i32(l&16415 != 16389)
p:
	if H != 0 {
		goto q
	}
	I = 1
r:
	if I != 0 {
		goto s
	}
	s = n
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	S = c
	T = s
v:
	U = S
	V = T
o:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	i = U
	j = V
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	y = i
	z = j
d:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	A = d
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = ac
	c = ad
	G = ae
	goto i
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = E
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	m.StepsLeft = b
	return 0
j:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
	goto k
l:
	e = G
	goto m
n:
	n = e
	H = q
	goto p
q:
	I = an
	goto r
s:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(k == J) != 0 {
		goto F
	}
G:
	ar = m.G1
	if ar != 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	K = as
I:
	s = K
	goto t
F:
	m.StepsLeft = b - 1
	Fn9522(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = c
		D = n
		E = 0
		goto c
	}
	goto G
H:
	K = n
	goto I
u:
	L = s & 31
	t = 0
	N = base.B2i32(c == t) | base.B2i32(c&3 != t)
	if N == t {
		goto J
	}
	O = 1
	u = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&O) == 0 {
		v = c&O | 20
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[86])))
	v = av
e:
	if v != L {
		y = c
		z = L
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aw&8220 == 0 {
		f = o
		goto f
	}
	P = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ax&8220 != 0 {
		P = w
		goto L
	}
	f = w
f:
	if N == 0 {
		goto M
	}
	switch c {
	case 0:
		g = 28506244
		goto a
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if c&1 != 0 {
		goto P
	}
	Q = 28507740
Q:
	g = Q
a:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto R
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ay&8220 == 0 {
		h = p
		goto g
	}
	R = p
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(R+20)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if az&8220 != 0 {
		R = x
		goto S
	}
	h = x
g:
	if h != f {
		y = h
		z = f
		goto d
	}
	S = h
	T = f
	goto v
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	v = au & 31
	goto e
K:
	f = 0
	goto f
M:
	g = c + 4
	goto a
O:
	g = 28506240
	goto a
N:
	g = 28506236
	goto a
P:
	Q = 28506172
	goto Q
R:
	h = 0
	goto g
w:
	m.StepsLeft = b
	return d
x:
	m.StepsLeft = b - 1
	Fn5185(m, d)
	a = m.M
	b = m.StepsLeft
	W = 1
	aC = m.G1
	if aC == W {
		B = d
		C = i
		D = j
		E = W
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	A = aF
	goto B
C:
	m.StepsLeft = b - 1
	Fn5041(m, A, 25186542, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		B = A
		C = y
		D = z
		E = 2
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bc, bd, be, bf, bg, n, bh, bi, bj, bk, bl, e, f, Y, Z int32
	var aa, bm, bn, bo, bp, bq, br, bs, B, bt, ab, o, t, bu, ac, C int32
	var bv, ad, ae, af, ag, p, u, bw, ah, D, bx, ai, E, F, aj, c int32
	var by, ak, al, am, bz, bA, G, bB, bC, H, I, an, ao, ap, g, h int32
	var aq, J, bD, bE, ar, bF, bG, as, at, bH, au, K, bI, bJ, bK, bL int32
	var bM, L, bN, bO, bP, q, av, aw, bQ, bR, bS, bT, bU, bV, bW, ax int32
	var bX, ay, bY, bZ, az, b0, N, v, b1, b2, O, b3, aA, b4, b5, aB int32
	var aC, b6, b7, b8, b9, ca, cb, cc, P, cd, ce, cf, aD, cg, i, ch int32
	var Q, ci, cj, ck, cl, cm, R, cn, co, cp, r, aE, aF, cq, cr, cs int32
	var ct, cu, cv, cw, aG, cx, aH, cy, cz, aI, cA, S, w, cB, cC, T int32
	var cD, aJ, cE, cF, aK, aL, cG, cH, cI, cJ, cK, cL, cM, U, cN, cO int32
	var cP, aM, aN, cQ, j, cR, aO, x, cS, y, aP, z, cT, aQ, V, cU int32
	var aR, cV, cW, aS, cX, cY, aT, cZ, c0, aU, c1, W, X, A, c2, aV int32
	var aW, c3, aX, aY, aZ, k, c4, a0, c5, c6, c7, a1, c8, c9, a2, a3 int32
	var a4, a5, a6, da, a7, db, dc, dd, a8, de, df, dg, a9, d, dh, ba int32
	var bb, di, dj, dk, dl, dm, dn, s, do, dp, dq int32
	var dr, ds, dt, du int64
	l = 0
	bc = m.G1
	if bc == 2 {
		goto n
	}
	e = l0
	f = l1
	Y = l
	Z = l
	aa = l
o:
	bm = m.G1
	if bm == 2 {
		goto p
	}
	B = l
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	F = Y
	aj = Z
	c = aa
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	g = F
	h = aj
	aq = l
	J = l
u:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto v
	}
	switch aq {
	case 0:
		goto w
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
b:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	a9 = 6
y:
	d = a9
a:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = bh
	f = bi
	Y = bj
	Z = bk
	aa = bl
	goto o
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	m.StepsLeft = b
	return 0
p:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	B = bs
	goto q
r:
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	o = e + 4
d:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto A
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bu&8220 != 0 {
		goto B
	}
	ad = t
C:
	ae = ad
D:
	af = 0
	if f == af {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	p = f + 4
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto E
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bw&8220 != 0 {
		goto F
	}
	ai = u
G:
	E = ai
H:
	F = base.B2i32(ae != E)
	aj = E
	c = af
	goto s
j:
	switch e {
	case 0:
		o = 28506244
		goto d
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if e&1 != 0 {
		goto K
	}
	ab = 28507740
L:
	o = ab
	goto d
J:
	o = 28506240
	goto d
I:
	o = 28506236
	goto d
K:
	ab = 28506172
	goto L
A:
	ae = 0
	goto D
B:
	ac = t
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bv&8220 != 0 {
		ac = C
		goto M
	}
	ad = C
	goto C
k:
	switch f {
	case 0:
		p = 28506244
		goto e
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if f&1 != 0 {
		goto P
	}
	ag = 28507740
Q:
	p = ag
	goto e
O:
	p = 28506240
	goto e
N:
	p = 28506236
	goto e
P:
	ag = 28506172
	goto Q
E:
	E = 0
	goto H
F:
	ah = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bx&8220 != 0 {
		ah = D
		goto R
	}
	ai = D
	goto G
t:
	if F != 0 {
		d = c
		goto a
	}
	ak = 20
	al = e + ak
	am = f + ak
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bz&1 == 0 {
		goto S
	}
	G = al
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bB&1 == 0 {
		goto U
	}
	H = am
V:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if (I^an)&2816 != 0 {
		d = c
		goto a
	}
	ao = 255
	ap = I & ao
	if an&ao != ap {
		d = c
		goto a
	}
	g = G
	h = H
	aq = ap
	J = I
	goto u
S:
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	G = bA
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = bC
	goto V
g:
	dd = m.G1
	if dd == 0 {
		goto W
	}
X:
	goto b
h:
	da = m.G1
	if da == 0 {
		goto Y
	}
	goto g
f:
	c7 = m.G1
	if c7 == 0 {
		goto Z
	}
	goto h
v:
	as = J
aa:
	if as != 0 {
		goto ab
	}
	at = 1
ac:
	if at != 0 {
		goto ad
	}
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	goto f
w:
	ar = 8
	bF = *(*int32)(unsafe.Add(a, uint32(g+ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	if bF != bG {
		d = c
		goto a
	}
	as = base.B2i32(J&2048 == 0)
	goto aa
ab:
	at = bD
	goto ac
ad:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(B == au) != 0 {
		goto ag
	}
	i = e
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(B == 1) != 0 {
		goto ai
	}
	j = f
aj:
	cR = m.G1
	if cR == 0 {
		goto ak
	}
	goto ae
ag:
	K = 0
	bI = m.G1
	if bI == 2 {
		goto al
	}
	q = e
	av = K
	aw = K
am:
	bQ = m.G1
	if bQ == 2 {
		goto an
	}
	ax = K
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	N = av
	v = aw
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	O = N
as:
	b3 = m.G1
	aA = 0
	if base.B2i32(b3 == aA)|base.B2i32(ax == aA) != 0 {
		goto at
	}
	aB = v
au:
	aC = aB
av:
	b6 = m.G1
	if b6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = m.G1
	if cg == 1 {
		ba = e
		bb = 0
		goto i
	}
	i = aD
	goto ah
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	q = bN
	av = bO
	aw = bP
	goto am
ax:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aD = 0
	goto l
an:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ax = bW
	goto ao
ap:
	ay = q + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bY&1 != 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bZ
az:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	N = base.B2i32(b0&8 == 0)
	v = 2
	goto aq
ay:
	az = ay
	goto az
ar:
	if N != 0 {
		aC = v
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[87]))
	O = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn10650(m, q, O)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ax
	}
	aB = b4
	goto au
aw:
	aD = aC
	goto l
ai:
	Q = 0
	ci = m.G1
	if ci == 2 {
		goto aA
	}
	r = f
	aE = Q
	aF = Q
aB:
	cq = m.G1
	if cq == 2 {
		goto aC
	}
	aG = Q
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	S = aE
	w = aF
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	T = S
aH:
	cD = m.G1
	aJ = 0
	if base.B2i32(cD == aJ)|base.B2i32(aG == aJ) != 0 {
		goto aI
	}
	aK = w
aJ:
	aL = aK
aK:
	cG = m.G1
	if cG == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aN = 1
	cQ = m.G1
	if cQ == aN {
		ba = i
		bb = aN
		goto i
	}
	j = aM
	goto aj
aA:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	r = cn
	aE = co
	aF = cp
	goto aB
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aM = 0
	goto m
aC:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto aD
aE:
	aH = r + 20
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if cy&1 != 0 {
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cz
aO:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	S = base.B2i32(cA&8 == 0)
	w = 2
	goto aF
aN:
	aI = aH
	goto aO
aG:
	if S != 0 {
		aL = w
		goto aK
	}
	cC = *(*int32)(unsafe.Add(a, _consts[87]))
	T = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	cE = Fn10650(m, r, T)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aM
	}
	aK = cE
	goto aJ
aL:
	aM = aL
	goto m
ak:
	if i == j {
		k = 1
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aO & 8192
	if x != 0 {
		goto aP
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	y = cS
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	z = aP & 8192
	if z != 0 {
		goto aR
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aQ = cT
aS:
	V = 0
	if aQ != y {
		k = V
		goto c
	}
	if x != 0 {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aR = cU
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if z != 0 {
		goto aV
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aS = cW
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cV != cX {
		k = V
		goto c
	}
	if x != 0 {
		goto aX
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aT = cY
aY:
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if z != 0 {
		goto aZ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aU = c0
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if cZ != c1 {
		k = V
		goto c
	}
	if y < 4 {
		k = 1
		goto c
	}
	W = 12
	X = y - 4
	A = W
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto a2
	}
	aV = i + W
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+A)))
	if z == 0 {
		goto a4
	}
	aX = j + W
a5:
	aY = *(*int32)(unsafe.Add(a, uint32(aX+A)))
	aZ = base.B2i32(aW == aY)
	if aW != aY {
		k = aZ
		goto c
	}
	if X != 0 {
		X = X - 1
		A = A + 4
		goto a1
	}
	k = aZ
c:
	if k != 0 {
		goto b
	}
	d = c
	goto a
aP:
	y = int32(uint32(aO)>>15) & 127
	goto aQ
aR:
	aQ = int32(uint32(aP)>>15) & 127
	goto aS
aT:
	aR = i + 12
	goto aU
aV:
	aS = j + 12
	goto aW
aX:
	aT = i + 12
	goto aY
aZ:
	aU = j + 12
	goto a0
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aV = c2
	goto a3
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aX = c3
	goto a5
af:
	a0 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+a0)))
	if c5 == c6 {
		goto b
	}
	d = c
	goto a
Z:
	a1 = 12
	c8 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h+a1)))
	if c8 != c9 {
		d = c
		goto a
	}
	a2 = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(h+a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+a2)))
	if a3 == a4 {
		goto b
	}
	if g+24 != a4 {
		d = c
		goto a
	}
	if h+24 != a3 {
		d = c
		goto a
	}
	a5 = 16
	dr = *(*int64)(unsafe.Add(a, uint32(g+a5)))
	ds = *(*int64)(unsafe.Add(a, uint32(h+a5)))
	a6 = 24
	dt = *(*int64)(unsafe.Add(a, uint32(g+a6)))
	du = *(*int64)(unsafe.Add(a, uint32(h+a6)))
	if dr^ds|(dt^du) == 0 {
		goto b
	}
	d = c
	goto a
Y:
	a7 = 4
	db = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+a7)))
	if db == dc {
		goto b
	}
	d = c
	goto a
W:
	a8 = 4
	de = *(*int32)(unsafe.Add(a, uint32(g+a8)))
	df = *(*int32)(unsafe.Add(a, uint32(h+a8)))
	if de != df {
		d = c
		goto a
	}
	goto X
x:
	a9 = c
	goto y
z:
	m.StepsLeft = b
	return d
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, ck, cl, cm, cn, co, t, cp, cq, cr, cs, ct, x, c, aY, aj int32
	var ak, cu, cv, cw, cx, cy, cz, cA, d, cB, cC, aZ, e, cD, a0, G int32
	var cE, cF, cG, cH, cI, al, cJ, cK, cL, H, a1, a2, cM, cN, cO, cP int32
	var cQ, cR, cS, a3, cT, cU, I, am, J, cV, a4, a5, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, an, c5, c6, c7, c8, c9, da, ao, a6, a7, db int32
	var dc, ap, f, g, dd, a8, de, a9, df, dg, dh, di, dj, K, dk, dl int32
	var dm, dn, L, aq, ar, ba, do, dp, dq, dr, ds, dt, du, bb, dv, dw int32
	var as, dx, bc, dy, dz, bd, dA, dB, dC, dD, dE, dF, dG, N, dH, dI int32
	var dJ, be, bf, dK, at, dL, z, dM, O, bg, bh, bi, P, Q, dN, au int32
	var dO, dP, dQ, dR, dS, bj, dT, dU, bk, bl, dV, dW, dX, dY, dZ, d0 int32
	var d1, bm, d2, d3, av, bn, d4, aw, ax, d5, bo, d6, d7, d8, d9, ea int32
	var eb, ec, ed, bp, ee, ef, eg, eh, ei, R, ay, ej, bq, ek, el, em int32
	var en, eo, az, ep, eq, er, S, aA, aB, es, et, eu, ev, ew, ex, ey int32
	var aC, ez, br, eA, eB, aD, eC, bs, eD, eE, bt, bu, eF, eG, eH, eI int32
	var eJ, eK, aE, eL, eM, eN, eO, eP, A, bv, eQ, B, eR, bw, eS, eT int32
	var eU, eV, eW, aF, eX, eY, eZ, T, aG, bx, e0, e1, e2, e3, e4, e5 int32
	var e6, by, e7, e8, bz, y, e9, bA, bB, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, aH, fk, fl, fm, fn, fo, fp, bC, fq, fr, fs, ft, fu int32
	var C, fv, fw, U, bD, fx, fy, fz, fA, fB, fC, fD, aI, fE, fF, u int32
	var bE, fG, aJ, D, fH, bF, fI, fJ, fK, fL, bG, fM, fN, bH, fO, fP int32
	var fQ, fR, fS, fT, E, fU, fV, fW, fX, V, W, fY, X, fZ, f0, f1 int32
	var f2, f3, aK, f4, f5, f6, Y, bI, bJ, f7, f8, f9, ga, gb, gc, gd int32
	var bK, ge, gf, Z, aL, aa, gg, bL, bM, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, aM, gr, gs, gt, gu, gv, ab, bN, gw, gx, bO, gy, gz, gA int32
	var gB, gC, aN, gD, bP, gE, gF, gG, gH, gI, gJ, gK, bQ, gL, bR, gM int32
	var ac, gN, bS, bT, gO, gP, h, gQ, bU, bV, bW, gR, bX, gS, gT, gU int32
	var gV, gW, gX, gY, aO, gZ, g0, g1, aP, g2, bY, bZ, g3, k, l, n int32
	var o, p, g4, g5, g6, g7, g8, g9, v, ha, hb, hc int32
	var b0, hd, he, aQ, i, hf, b1, b2, j, hg, hh, b3, aR, aS, hi, hj int64
	var hk, b4, b5, aT, hl, ad, hm, hn, ho, F, ae, hp, af, aU, b6, b7 int64
	var aV, b8, hq, b9, hr, ca, aW, cb, cc, cd, ce, ag, hs, cf, cg, aX int64
	var ch, ah, ht, hu, w, ci, cj, q, r, s int64
	_, _, _ = cW, fL, gh
	ai = 0
	b0 = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	x = l0
	c = l1
	aY = l2
	aQ = b0
	i = b0
	aj = ai
	ak = ai
m:
	cu = m.G1
	if cu == 2 {
		goto n
	}
	d = ai
o:
	cB = m.G1
	if cB == 0 {
		goto p
	}
	e = aY
q:
	cD = m.G1
	a0 = 0
	if base.B2i32(cD == a0)|base.B2i32(d == a0) != 0 {
		goto r
	}
	j = aQ
s:
	c9 = m.G1
	if c9 == 0 {
		goto t
	}
	f = aj
	g = ak
u:
	dd = m.G1
	a8 = 0
	if f&base.B2i32(dd == a8) == a8 {
		goto v
	}
	z = x
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	P = z
	Q = c
y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	ei = m.G1
	if ei == 0 {
		V = P
		W = Q
		ag = i
		goto c
	}
	R = P
	ay = Q
B:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	eP = m.G1
	if eP == 0 {
		goto E
	}
	A = R
	bv = ay
F:
	eQ = m.G1
	if eQ != 0 {
		goto G
	}
	B = e + 16
H:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	fo = m.G1
	if fo == 0 {
		goto K
	}
	aR = i
L:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	V = A
	W = B
	ag = aR
c:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	aX = ag
P:
	gv = m.G1
	if gv == 0 {
		goto Q
	}
	ab = V
	ah = j
R:
	bN = 1
	gw = m.G1
	if gw|ab == 0 {
		bZ = base.I32_wrap_i64(ah)<<(uint(bN)%32) | bN
		goto S
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
	bY = ab
U:
	bZ = bY
S:
	g3 = m.G1
	if g3 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 36
	co = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(t)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	he = *(*int64)(unsafe.Add(a, uint32(t)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = cp
	c = ct
	aY = cq
	aQ = hd
	i = he
	aj = cr
	ak = cs
	goto m
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = p
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = o
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 36
	m.StepsLeft = b
	return 0
n:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	d = cA
	goto o
p:
	cC = m.G0
	aZ = cC - 32
	m.G0 = aZ
	e = aZ
	goto q
r:
	G = 0
	cE = m.G1
	if cE == 2 {
		goto W
	}
	H = G
	a1 = G
	a2 = G
X:
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a3 = G
Z:
	cT = m.G1
	if cT == 0 {
		goto aa
	}
	am = a1
	J = a2
ab:
	cV = m.G1
	a4 = 0
	if base.B2i32(cV == a4)|base.B2i32(a3 == a4) != 0 {
		goto ac
	}
ad:
	cY = m.G1
	if cY == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c8 = m.G1
	if c8 == 1 {
		k = x
		l = c
		r = aQ
		s = i
		n = aj
		o = ak
		p = 0
		goto a
	}
	j = b2
	goto s
W:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	cK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	H = cJ
	a1 = cL
	a2 = cK
	goto X
af:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a5
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = H
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	b2 = 0
	goto d
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a3 = cS
	goto Z
aa:
	cU = m.G0
	I = cU - 16
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	am = I + 8
	J = I
	goto ab
ac:
	a5 = 0
	m.StepsLeft = b - 1
	cW = Fn12456(m, a5, 1000000000, am)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto af
	}
	goto ad
ae:
	hf = *(*int64)(unsafe.Add(a, uint32(J)+8))
	b1 = base.I64_div_u_s(hf, int64(1000000000))
	if H != 0 {
		goto ag
	}
ah:
	m.G0 = J + 16
	b2 = b1
	goto d
ag:
	*(*int64)(unsafe.Add(a, uint32(H))) = b1
	goto ah
t:
	da = m.G0
	ao = da - 16
	m.G0 = ao
	m.StepsLeft = b - 1
	a6 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	db = *(*int32)(unsafe.Add(a, uint32(a7+248)))
	if db == 0 {
		goto ai
	}
	ap = 2
aj:
	m.G0 = ao + 16
	f = base.B2i32(ap == 2)
	g = ap
	goto u
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(a7+244)))
	ap = dc
	goto aj
v:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 1) != 0 {
		goto ak
	}
	at = x
al:
	dL = m.G1
	if dL == 0 {
		V = at
		W = c
		ag = i
		goto c
	}
	z = at
	goto w
ak:
	a9 = 0
	df = m.G1
	if df == 2 {
		goto am
	}
	L = g
	aq = x
	ar = c
	ba = a9
an:
	do = m.G1
	if do == 2 {
		goto ao
	}
	bb = a9
ap:
	dv = m.G1
	if dv == 0 {
		goto aq
	}
	as = ba
ar:
	dx = m.G1
	bc = 0
	if base.B2i32(dx == bc)|base.B2i32(bb == bc) != 0 {
		goto as
	}
	bd = L
at:
	dA = m.G1
	if dA == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = 1
	dK = m.G1
	if dK == bf {
		k = x
		l = c
		r = j
		s = i
		n = f
		o = g
		p = bf
		goto a
	}
	at = be
	goto al
am:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	dl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dk
	aq = dl
	ar = dm
	ba = dn
	goto an
av:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	be = 0
	goto e
ao:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bb = du
	goto ap
aq:
	dw = *(*int32)(unsafe.Add(a, _consts[88]))
	as = dw
	goto ar
as:
	m.StepsLeft = b - 1
	dy = Fn10958(m, L, as, aq, ar)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto av
	}
	bd = dy
	goto at
au:
	be = bd
	goto e
x:
	switch z {
	case 0:
		bh = z
		bi = c
	case 1:
		goto aw
	default:
		R = z
		ay = c
		goto B
	}
ax:
	P = bh
	Q = bi
	goto y
aw:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = base.B2i32(O != 2)
	if O != 2 {
		A = O
		bv = bg
		goto F
	}
	bh = O
	bi = bg
	goto ax
z:
	au = 0
	dO = m.G1
	if dO == 2 {
		goto ay
	}
	bk = au
	bl = au
az:
	dV = m.G1
	if dV == 2 {
		goto aA
	}
	bm = au
aB:
	d2 = m.G1
	if d2 == 0 {
		goto aC
	}
	aw = bk
	ax = bl
aD:
	d5 = m.G1
	bo = 0
	if base.B2i32(d5 == bo)|base.B2i32(bm == bo) != 0 {
		goto aE
	}
aF:
	d7 = m.G1
	if d7 == 0 {
		goto aG
	}
f:
	eh = m.G1
	if eh == 1 {
		k = P
		l = Q
		r = j
		s = i
		n = f
		o = g
		p = 2
		goto a
	}
	goto A
ay:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bj)))
	dU = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = dU
	bl = dT
	goto az
aH:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ax
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto f
aA:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bm = d1
	goto aB
aC:
	d3 = m.G0
	av = d3 - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bn = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bn
	d4 = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	aw = d4
	ax = av
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn10147(m, aw, 2)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aH
	}
	goto aF
aG:
	m.G0 = ax + 16
	goto f
C:
	bq = 0
	ek = m.G1
	if ek == 2 {
		goto aI
	}
	S = R
	aA = bq
	aB = 1
aJ:
	es = m.G1
	if es == 2 {
		goto aK
	}
	aC = bq
aL:
	ez = m.G1
	br = 0
	if base.B2i32(ez == br)|base.B2i32(aC == br) != 0 {
		goto aM
	}
	aD = S
aN:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aC == 1) != 0 {
		goto aO
	}
aP:
	eE = m.G1
	if eE == 0 {
		goto aQ
	}
aR:
	eO = m.G1
	if eO == 1 {
		k = R
		l = ay
		r = j
		s = i
		n = f
		o = g
		p = 3
		goto a
	}
	goto D
aI:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	eq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	er = *(*int32)(unsafe.Add(a, uint32(az)+8))
	S = ep
	aA = eq
	aB = er
	goto aJ
g:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bu
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	goto aR
aK:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aC = ey
	goto aL
aM:
	m.StepsLeft = b - 1
	eA = Fn10805(m, S, aA, aB)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bt = S
		bu = 0
		goto g
	}
	aD = eA
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aD)
	a = m.M
	b = m.StepsLeft
	bs = 1
	eD = m.G1
	if eD == bs {
		bt = aD
		bu = bs
		goto g
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	B = bv
	goto H
I:
	bw = 0
	eS = m.G1
	if eS == 2 {
		goto aS
	}
	T = B
	aG = A
	bx = bw
aT:
	e0 = m.G1
	if e0 == 2 {
		goto aU
	}
	by = bw
aV:
	e7 = m.G1
	if e7 == 0 {
		goto aW
	}
	y = bx
aX:
	e9 = m.G1
	bA = 0
	if base.B2i32(e9 == bA)|base.B2i32(by == bA) != 0 {
		goto aY
	}
aZ:
	fb = m.G1
	if fb == 0 {
		goto a0
	}
h:
	fn = m.G1
	if fn == 1 {
		k = A
		l = B
		r = j
		s = i
		n = f
		o = g
		p = 4
		goto a
	}
	goto J
aS:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aF)))
	eY = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	T = eX
	aG = eY
	bx = eZ
	goto aT
a1:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = T
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = y
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto h
aU:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	by = e6
	goto aV
aW:
	e8 = m.G0
	bz = e8 - 16
	m.G0 = bz
	y = bz
	goto aX
aY:
	bB = 1
	m.StepsLeft = b - 1
	Fn10340(m, y, aG, bB)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == bB {
		goto a1
	}
	goto aZ
a0:
	fc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hg = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(T))) = hg
	fd = base.I32_div_s(fc, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_s(fd)
	m.G0 = y + 16
	goto h
K:
	hh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hh
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b3
	aR = b3
	goto L
M:
	bC = 0
	aS = 0
	fq = m.G1
	if fq == 2 {
		goto a2
	}
	U = e
	bD = bC
	b4 = aS
	b5 = aS
	aT = aS
a3:
	fx = m.G1
	if fx == 2 {
		goto a4
	}
	aI = bC
a5:
	fE = m.G1
	if fE == 0 {
		goto a6
	}
	aJ = U
	D = bD
	F = b4
	ae = b5
a7:
	fH = m.G1
	bF = 0
	if base.B2i32(fH == bF)|base.B2i32(aI == bF) != 0 {
		goto a8
	}
	af = aT
a9:
	fJ = m.G1
	if fJ == 0 {
		goto ba
	}
	aW = F
	cb = ae
bb:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aI == 1) != 0 {
		goto bc
	}
bd:
	fN = m.G1
	if fN == 0 {
		goto be
	}
i:
	fX = m.G1
	if fX == 1 {
		k = A
		l = B
		r = j
		s = aR
		n = f
		o = g
		p = 5
		goto a
	}
	goto N
a2:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 32
	fu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	hi = *(*int64)(unsafe.Add(a, uint32(C)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(C)+16))
	hk = *(*int64)(unsafe.Add(a, uint32(C)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = fv
	bD = fw
	b4 = hi
	b5 = hj
	aT = hk
	goto a3
j:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bH
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ce
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 32
	goto i
a4:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aI = fD
	goto a5
a6:
	fF = m.G0
	u = fF - 48
	m.G0 = u
	m.StepsLeft = b - 1
	bE = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = bE
	hl = *(*int64)(unsafe.Add(a, uint32(U)))
	ad = 0
	m.StepsLeft = b - 1
	Fn12719(m, u+16, hl, ad, 1000000000, ad)
	a = m.M
	b = m.StepsLeft
	hm = *(*int64)(unsafe.Add(a, uint32(U)+8))
	m.StepsLeft = b - 1
	Fn12719(m, u, hm, ad, 1000, ad)
	a = m.M
	b = m.StepsLeft
	hn = *(*int64)(unsafe.Add(a, uint32(u)))
	ho = *(*int64)(unsafe.Add(a, uint32(u)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	aJ = fG
	D = u
	F = ho
	ae = hn
	goto a7
a8:
	m.StepsLeft = b - 1
	hp = Fn10105(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		cc = F
		cd = ae
		ce = aT
		bH = 0
		goto j
	}
	af = hp
	goto a9
ba:
	aU = F + ae
	if uint64(aU) < uint64(F) {
		goto bf
	}
	b6 = aU
bg:
	b7 = af + b6
	aV = -1
	if uint64(b7) < uint64(af) {
		goto bh
	}
	b8 = b7
bi:
	hq = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if hq != 0 {
		goto bj
	}
	b9 = b8
bk:
	hr = *(*int64)(unsafe.Add(a, uint32(D)+24))
	if hr != 0 {
		goto bl
	}
	ca = b9
bm:
	aW = ca
	cb = aU
	goto bb
bf:
	b6 = -1
	goto bg
bh:
	b8 = aV
	goto bi
bj:
	b9 = aV
	goto bk
bl:
	ca = aV
	goto bm
bc:
	m.StepsLeft = b - 1
	fL = Fn10149(m, aJ, aW, 2)
	a = m.M
	b = m.StepsLeft
	bG = 1
	fM = m.G1
	if fM == bG {
		cc = aW
		cd = cb
		ce = af
		bH = bG
		goto j
	}
	goto bd
be:
	m.G0 = D + 48
	goto i
O:
	X = 0
	fZ = m.G1
	if fZ == 2 {
		goto bn
	}
	Y = X
	bI = X
	bJ = X
bo:
	f7 = m.G1
	if f7 == 2 {
		goto bp
	}
	bK = X
bq:
	ge = m.G1
	if ge == 0 {
		goto br
	}
	aL = bI
	aa = bJ
bs:
	gg = m.G1
	bL = 0
	if base.B2i32(gg == bL)|base.B2i32(bK == bL) != 0 {
		goto bt
	}
bu:
	gj = m.G1
	if gj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gu = m.G1
	if gu == 1 {
		k = V
		l = W
		r = j
		s = ag
		n = f
		o = g
		p = 6
		goto a
	}
	aX = cg
	goto P
bn:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 12
	f3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	Y = f4
	bI = f6
	bJ = f5
	goto bo
bw:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bM
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	cg = 0
	goto k
bp:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bK = gd
	goto bq
br:
	gf = m.G0
	Z = gf - 16
	m.G0 = Z
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	aL = Z + 8
	aa = Z
	goto bs
bt:
	bM = 0
	m.StepsLeft = b - 1
	gh = Fn12456(m, bM, 1000000000, aL)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bw
	}
	goto bu
bv:
	hs = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	cf = base.I64_div_u_s(hs, int64(1000000000))
	if Y != 0 {
		goto bx
	}
by:
	m.G0 = aa + 16
	cg = cf
	goto k
bx:
	*(*int64)(unsafe.Add(a, uint32(Y))) = cf
	goto by
Q:
	ch = aX - j
	ab = base.B2i32(2147483647 < uint64(ch+1073741824))
	ah = ch
	goto R
T:
	bO = 0
	gy = m.G1
	if gy == 2 {
		goto bz
	}
	w = ah
	bP = bO
	ci = 0
bA:
	gE = m.G1
	if gE == 2 {
		goto bB
	}
	bQ = bO
bC:
	gL = m.G1
	if gL == 0 {
		goto bD
	}
	ac = bP
	q = ci
bE:
	gN = m.G1
	bS = 0
	if base.B2i32(gN == bS)|base.B2i32(bQ == bS) != 0 {
		goto bF
	}
	h = ac
bG:
	gQ = m.G1
	if gQ == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g2 = m.G1
	if g2 == 1 {
		k = ab
		l = W
		r = ah
		s = aX
		n = f
		o = g
		p = 7
		goto a
	}
	bY = aP
	goto U
bz:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 20
	gC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gC)))
	ht = *(*int64)(unsafe.Add(a, uint32(aN)))
	hu = *(*int64)(unsafe.Add(a, uint32(aN)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	w = ht
	bP = gD
	ci = hu
	goto bA
bI:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = w
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = q
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 20
	aP = 0
	goto b
bB:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	bQ = gK
	goto bC
bD:
	if !(uint64(w+1073741824) <= 2147483647) {
		cj = w >> 63
		gM = *(*int32)(unsafe.Add(a, _consts[78]))
		ac = gM
		q = cj ^ w - cj
		goto bE
	}
	bR = 1
	aP = base.I32_wrap_i64(w)<<(uint(bR)%32) | bR
	goto b
bF:
	bT = 1
	m.StepsLeft = b - 1
	gO = Fn4179(m, ac, 2, bT)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == bT {
		goto bI
	}
	h = gO
	goto bG
bH:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if bU&16384 != 0 {
		goto bJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(gR))) = q
	if 4294967296 <= uint64(q) {
		goto bK
	}
	bX = base.B2i32(base.I32_wrap_i64(q) != 0)
bL:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bX
bM:
	if w < 0 {
		goto bN
	}
bO:
	aP = h
	goto b
bJ:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = q
	if base.I32_wrap_i64(q) != 0 {
		goto bP
	}
	bV = 0
bQ:
	if 4294967296 <= uint64(q) {
		goto bR
	}
	bW = bV
bS:
	*(*int32)(unsafe.Add(a, uint32(h))) = bU&-16744449 | bW
	goto bM
bP:
	bV = 32768
	goto bQ
bR:
	bW = 65536
	goto bS
bK:
	bX = 2
	goto bL
bN:
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gS & -8193
	goto bO
V:
	m.G0 = e + 32
	m.StepsLeft = b
	return bZ
}
func Fn8293(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, d, i int32
	var aA, aB, R, S, aC, bl, bm, bn, bo, bp, bq, br, j, bs, bt, aD int32
	var aE, w, b, T, bu, U, bv, V, x, k, l, bw, y, bx, aF, aG int32
	var by, bz, bA, bB, bC, z, bD, bE, bF, bG, W, X, p, aH, bH, bI int32
	var bJ, bK, bL, bM, bN, aI, bO, bP, Y, Z, bQ, aJ, bR, bS, aK, bT int32
	var bU, bV, bW, bX, bY, bZ, A, b0, b1, b2, aL, b3, aa, b4, ab, b5 int32
	var B, b6, aM, b7, b8, b9, ca, cb, C, cc, cd, ce, cf, ac, ad, q int32
	var aN, cg, ch, ci, cj, ck, cl, cm, aO, cn, co, ae, af, cp, aP, cq int32
	var cr, aQ, cs, ct, cu, cv, cw, cx, cy, D, cz, cA, cB, aR, aS, cC int32
	var aT, ag, ah, E, cD, aU, f, F, cE, cF, ai, n, o, cG, G, cH int32
	var aV, cI, cJ, cK, cL, cM, H, cN, cO, cP, cQ, aj, ak, r, aW, cR int32
	var cS, cT, cU, cV, cW, cX, aX, cY, cZ, al, am, c0, aY, c1, c2, aZ int32
	var c3, c4, c5, c6, c7, c8, c9, I, da, db, dc, a0, dd, an, de, ao int32
	var df, J, dg, a1, dh, di, dj, dk, dl, K, dm, dn, do, dp, ap, aq int32
	var L, a2, dq, dr, ds, dt, du, dv, dw, a3, dx, dy, ar, as, dz, a4 int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, N, dJ, dK, dL, dM, at, au int32
	var av, dN, dO, a5, dP, dQ, dR, dS, dT, O, dU, dV, dW, dX, aw, ax int32
	var P, a6, dY, dZ, d0, d1, d2, d3, d4, a7, d5, d6, ay, az, d7, a8 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, Q, eh, ei, ej, ek, el, s int32
	var t, u, v, em, en, eo, ep, eq, er, g, es, et, eu int32
	_, _ = dA, d8
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	d = l0
	i = l1
	aA = h
	aB = h
	R = h
	S = h
	aC = h
k:
	bl = m.G1
	if bl == 2 {
		goto l
	}
	j = h
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	w = aA
	b = aB
	T = aC
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	x = w
	k = R
	l = S
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	y = x
s:
	bx = m.G1
	aF = 0
	if base.B2i32(bx == aF)|base.B2i32(j == aF) != 0 {
		goto t
	}
	aa = y
u:
	b4 = m.G1
	if b4 == 0 {
		ag = aa
		ah = k
		E = l
		goto b
	}
	ab = aa
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	B = ab
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aT = B
z:
	ag = aT
	ah = k
	E = l
b:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	f = ag
	F = ah
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	n = F
	o = E
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	G = f
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	an = G
H:
	de = m.G1
	if de == 0 {
		at = an
		au = n
		av = o
		goto c
	}
	ao = an
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	J = ao
K:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
M:
	at = J
	au = n
	av = o
c:
	dN = m.G1
	if dN == 0 {
		goto N
	}
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
d:
	el = m.G1
	if el == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = be
	i = bk
	aA = bf
	aB = bg
	R = bh
	S = bi
	aC = bj
	goto k
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = v
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 28
	m.StepsLeft = c
	return 0
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto m
n:
	bt = m.G0
	aD = bt - 80
	m.G0 = aD
	aE = i & 255
	w = base.B2i32(aE != 127)
	b = aD
	T = aE
	goto o
p:
	if w != 0 {
		ag = w
		ah = R
		E = S
		goto b
	}
	U = int32(uint32(i)>>8) & 255
	if uint32(U) <= 31 {
		goto R
	}
	V = 0
S:
	x = U
	k = V
	l = base.B2i32(V == 0)
	goto q
R:
	bv = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[89])))
	V = bv
	goto S
r:
	if l != 0 {
		ab = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = b - -64
	goto s
t:
	aG = 0
	by = m.G1
	if by == 2 {
		goto T
	}
	W = d
	X = 25360142
	p = y
	aH = aG
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	aI = aG
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	Z = aH
Y:
	bQ = m.G1
	aJ = 0
	if base.B2i32(bQ == aJ)|base.B2i32(aI == aJ) != 0 {
		goto Z
	}
	aK = p
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G1
	if b3 == 1 {
		s = y
		t = k
		u = l
		v = 0
		goto a
	}
	aa = aL
	goto u
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	W = bD
	X = bE
	p = bF
	aH = bG
	goto U
ac:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aL = 0
	goto e
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aI = bN
	goto W
X:
	bP = m.G0
	Y = bP - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = p
	Z = Y
	goto Y
Z:
	m.StepsLeft = c - 1
	bR = Fn9362(m, W, X, p)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ac
	}
	aK = bR
	goto aa
ab:
	m.G0 = Z + 16
	aL = aK
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	B = b + 48
	goto x
y:
	aM = 0
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	ac = d
	ad = 25295528
	q = B
	aN = aM
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aO = aM
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	af = aN
ai:
	cp = m.G1
	aP = 0
	if base.B2i32(cp == aP)|base.B2i32(aO == aP) != 0 {
		goto aj
	}
	aQ = q
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cC = m.G1
	if cC == aS {
		s = B
		t = k
		u = l
		v = aS
		goto a
	}
	aT = aR
	goto z
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ac = cc
	ad = cd
	q = ce
	aN = cf
	goto ae
am:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	aR = 0
	goto f
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aO = cm
	goto ag
ah:
	co = m.G0
	ae = co - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = q
	af = ae
	goto ai
aj:
	m.StepsLeft = c - 1
	cq = Fn9362(m, ac, ad, q)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto am
	}
	aQ = cq
	goto ak
al:
	m.G0 = af + 16
	aR = aQ
	goto f
A:
	aU = i & 127
	f = aU
	F = base.B2i32(125 < uint32(aU-1))
	goto B
C:
	if F != 0 {
		at = f
		au = F
		av = E
		goto c
	}
	if uint32(f) <= 31 {
		goto an
	}
	ai = 0
ao:
	n = ai
	o = base.B2i32(ai == 0)
	goto D
an:
	cF = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[89])))
	ai = cF
	goto ao
E:
	if o != 0 {
		ao = f
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	G = b + 32
	goto F
G:
	aV = 0
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	aj = d
	ak = 25360150
	r = G
	aW = aV
aq:
	cR = m.G1
	if cR == 2 {
		goto ar
	}
	aX = aV
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	am = aW
au:
	c0 = m.G1
	aY = 0
	if base.B2i32(c0 == aY)|base.B2i32(aX == aY) != 0 {
		goto av
	}
	aZ = r
aw:
	c3 = m.G1
	if c3 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		s = G
		t = n
		u = o
		v = 2
		goto a
	}
	an = a0
	goto H
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = cN
	ak = cO
	r = cP
	aW = cQ
	goto aq
ay:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = am
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a0 = 0
	goto g
ar:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aX = cX
	goto as
at:
	cZ = m.G0
	al = cZ - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = r
	am = al
	goto au
av:
	m.StepsLeft = c - 1
	c1 = Fn9362(m, aj, ak, r)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto ay
	}
	aZ = c1
	goto aw
ax:
	m.G0 = am + 16
	a0 = aZ
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	J = b + 16
	goto K
L:
	a1 = 0
	dh = m.G1
	if dh == 2 {
		goto az
	}
	ap = d
	aq = 25295536
	L = J
	a2 = a1
aA:
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	a3 = a1
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	as = a2
aE:
	dz = m.G1
	a4 = 0
	if base.B2i32(dz == a4)|base.B2i32(a3 == a4) != 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		s = J
		t = n
		u = o
		v = 3
		goto a
	}
	goto M
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	do = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ap = dm
	aq = dn
	L = do
	a2 = dp
	goto aA
aI:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	goto h
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a3 = dw
	goto aC
aD:
	dy = m.G0
	ar = dy - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = L
	as = ar
	goto aE
aF:
	m.StepsLeft = c - 1
	dA = Fn9362(m, ap, aq, L)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aI
	}
	goto aG
aH:
	m.G0 = as + 16
	goto h
N:
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(i)>>8) & 255
	goto O
P:
	a5 = 0
	dP = m.G1
	if dP == 2 {
		goto aJ
	}
	aw = d
	ax = 25295244
	P = b
	a6 = a5
aK:
	dY = m.G1
	if dY == 2 {
		goto aL
	}
	a7 = a5
aM:
	d5 = m.G1
	if d5 == 0 {
		goto aN
	}
	az = a6
aO:
	d7 = m.G1
	a8 = 0
	if base.B2i32(d7 == a8)|base.B2i32(a7 == a8) != 0 {
		goto aP
	}
aQ:
	ea = m.G1
	if ea == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		s = at
		t = au
		u = av
		v = 4
		goto a
	}
	goto d
aJ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aw = dU
	ax = dV
	P = dW
	a6 = dX
	goto aK
aS:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = az
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	goto i
aL:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	a7 = d4
	goto aM
aN:
	d6 = m.G0
	ay = d6 - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	az = ay
	goto aO
aP:
	m.StepsLeft = c - 1
	d8 = Fn9362(m, aw, ax, P)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = az + 16
	goto i
Q:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn8347(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, c, ab, ac int32
	var ad, ae, af, aU, aV, aW, aX, aY, aZ, a0, i, a1, a2, ag, ah, ai int32
	var a3, a4, z, A, B, f, C, a5, aj, a6, a7, j, a8, a9, o, ba int32
	var bb, D, k, bc, E, bd, be, bf, bg, bh, p, bi, bj, bk, bl, bm int32
	var P, q, F, ak, al, bn, bo, bp, bq, br, bs, bt, am, bu, an, ao int32
	var bv, e, r, ap, bw, Q, aq, bx, R, ar, S, by, G, bz, as, bA int32
	var bB, T, bC, at, bD, U, bE, bF, au, H, bG, bH, bI, bJ, bK, bL int32
	var bM, s, bN, bO, bP, av, aw, bQ, V, bR, ax, d, I, bS, ay, bT int32
	var az, t, bU, bV, bW, J, bX, bY, aA, l, K, bZ, b0, b1, b2, L int32
	var N, O, b3, b4, b5, b6, aB, W, aC, aD, b7, aE, b8, X, b9, aF int32
	var aG, aH, aI, ca, Y, cb, Z, cc, cd, ce, aa, cf, cg, u, v, w int32
	var x, y, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	_ = cd
	g = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	c = l0
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	i = g
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	z = ab
	A = ac
	B = ad
	f = ae
	C = af
n:
	a5 = m.G1
	aj = 0
	if base.B2i32(a5 == aj)|base.B2i32(i == aj) != 0 {
		goto o
	}
	j = B
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	o = A
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	D = z
	k = C
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	V = D
v:
	bR = m.G1
	if bR == 0 {
		goto w
	}
	d = V
	I = o
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	t = I
z:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	J = d
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	aA = J
D:
	l = aA
	K = t
b:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
	L = K
	N = j
	O = k
F:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	aB = l
	W = L
	aC = N
	aD = O
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	Z = aB
L:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	aa = Z
f:
	cf = m.G1
	if cf == 0 {
		goto O
	}
c:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aO
	ab = aT
	ac = aP
	ad = aS
	ae = aQ
	af = aR
	goto j
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = y
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto l
m:
	a2 = m.G0
	ag = a2 - 16
	m.G0 = ag
	ah = c + 12
	*(*int64)(unsafe.Add(a, uint32(ah))) = 10
	ai = c + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ai
	A = a4
	B = a3
	f = ag
	C = ah
	goto n
o:
	m.StepsLeft = b - 1
	a6 = Fn10622(m, A, B)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		u = z
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	j = a6
	goto p
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = a9
	goto r
s:
	if o != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(z)))
		D = bb
		k = f + 12
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	goto c
u:
	E = 0
	bd = m.G1
	if bd == 2 {
		goto Q
	}
	P = D
	q = o
	F = k
	ak = E
	al = E
R:
	bn = m.G1
	if bn == 2 {
		goto S
	}
	am = E
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	e = P
	r = ak
	ap = al
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	ar = E
	S = ap
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	G = e
Z:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(am == as) != 0 {
		goto aa
	}
	T = G
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	at = T
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
	au = q
af:
	H = au
d:
	bG = m.G1
	if bG == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = 1
	bQ = m.G1
	if bQ == aw {
		u = D
		v = o
		w = j
		x = k
		y = aw
		goto a
	}
	V = av
	goto v
Q:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	P = bi
	q = bj
	F = bk
	ak = bm
	al = bl
	goto R
ah:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	av = 0
	goto g
S:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	am = bt
	goto T
U:
	an = m.G0
	ao = an - 16
	m.G0 = ao
	bv = *(*int32)(unsafe.Add(a, uint32(P+8)))
	e = bv
	r = ao
	ap = an
	goto V
W:
	if e == 0 {
		goto ai
	}
	if e&3 != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&31 != 26 {
		goto e
	}
	if Q&127002 == 53274 {
		goto e
	}
	if Q&131072 != 0 {
		goto aj
	}
	aq = 1610612736
ak:
	R = aq
al:
	ar = base.B2i32(R&67108864 == 0)
	S = R
	goto X
ai:
	H = 0
	goto d
e:
	bx = *(*int32)(unsafe.Add(a, uint32(e+8)))
	R = bx
	goto al
aj:
	aq = 1879048193
	goto ak
Y:
	if ar != 0 {
		at = e
		goto ad
	}
	G = e + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	bA = Fn9388(m, G, q, F)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ah
	}
	T = bA
	goto ab
ac:
	H = base.B2i32(T != 0)
	goto d
ae:
	m.StepsLeft = b - 1
	U = Fn9310(m, S, q, r+15)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		H = U
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<2+at+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	au = U
	goto af
ag:
	m.G0 = r + 16
	av = H
	goto g
w:
	if V == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = ax
	I = base.B2i32(ax == 0)
	goto x
y:
	if I != 0 {
		l = d
		K = I
		goto b
	}
	ay = d & 3
	if ay != 0 {
		l = d
		K = ay
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	az = bT & 1
	if az != 0 {
		l = d
		K = az
		goto b
	}
	t = c + 20
	goto z
A:
	m.StepsLeft = b - 1
	bV = Fn8366(m, d, 3992, t, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		u = d
		v = t
		w = j
		x = k
		y = 2
		goto a
	}
	J = bV
	goto B
C:
	if J != 0 {
		aB = J
		W = t
		aC = j
		aD = k
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = bY
	goto D
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	L = b2
	N = b1
	O = b0
	goto F
G:
	m.StepsLeft = b - 1
	Fn10629(m, L, O, N, l)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		u = l
		v = L
		w = N
		x = O
		y = 3
		goto a
	}
	goto H
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b6
	aa = 1
	goto f
K:
	aE = 2
	b8 = m.G0
	X = b8 - 16
	m.G0 = X
	b9 = *(*int32)(unsafe.Add(a, _consts[67]))
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	if aF != 0 {
		Y = aF
		goto h
	}
	m.StepsLeft = b - 1
	aG = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		Y = aH
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	Y = ca
h:
	cb = *(*int32)(unsafe.Add(a, uint32(b9+44)))
	m.G0 = X + 16
	if cb == Y {
		aa = aE
		goto f
	}
	Z = aE
	goto L
M:
	m.StepsLeft = b - 1
	cd = Fn8367(m, W)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = Z
		v = W
		w = aC
		x = aD
		y = 4
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aa
	goto c
P:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn8582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, bf, c, au, x int32
	var av, aw, ax, bg, bh, bi, bj, bk, bl, bm, g, bn, bo, ay, bp, bq int32
	var W, br, az, d, e, n, y, bs, bt, bu, C, o, bv, aA, bw, bx int32
	var X, by, p, bz, aB, Y, Z, aa, D, bA, bB, aC, bC, ab, bD, aD int32
	var E, bE, aE, ac, bF, F, bG, bH, bI, bJ, bK, G, bL, bM, bN, aF int32
	var aG, aH, bO, bP, bQ, bR, bS, bT, bU, ad, bV, bW, ae, aI, bX, H int32
	var I, af, bY, aJ, bZ, b0, f, b1, ag, b2, b3, b4, aK, b5, b6, aL int32
	var aM, aN, b7, b8, b9, ca, cb, cc, J, cd, ce, cf, aO, cg, ah, ch int32
	var z, h, i, ci, K, cj, ai, ck, cl, cm, cn, co, L, cp, cq, cr int32
	var cs, aj, N, aP, aQ, ct, cu, cv, cw, cx, cy, cz, aR, cA, cB, ak int32
	var aS, al, am, cC, aT, aU, cD, cE, aV, cF, cG, cH, cI, cJ, cK, cL int32
	var O, cM, cN, cO, aW, cP, P, cQ, cR, A, cS, Q, cT, cU, cV, cW int32
	var cX, R, cY, cZ, c0, c1, j, aX, aY, aZ, c2, c3, c4, c5, c6, c7 int32
	var c8, a0, c9, da, an, a1, B, db, dc, ao, S, ap, aq, dd, a2, de int32
	var df, T, dg, a3, dh, di, ar, dj, dk, dl, dm, dn, do, U, dp, dq int32
	var dr, a4, ds, as, dt, du, dv, dw, V, dx, q, r, s, t, u, v int32
	var dy, dz, dA, dB, dC, dD, w, dE, dF, dG int32
	var dH, at float64
	k = 0
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	c = l0
	au = k
	x = k
	av = k
	aw = k
	ax = k
n:
	bg = m.G1
	if bg == 2 {
		goto o
	}
	g = k
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	d = au
	e = av
	n = aw
	y = ax
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	C = x
	o = n
t:
	bv = m.G1
	aA = 0
	if base.B2i32(bv == aA)|base.B2i32(g == aA) != 0 {
		goto u
	}
	X = C
v:
	by = m.G1
	if by != 0 {
		goto w
	}
	p = base.B2i32(X == 0)
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	aa = c
	D = o
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ab = aa
B:
	bD = m.G1
	if bD == 0 {
		V = ab
		goto e
	}
	aD = ab
	E = D
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	ac = aD
E:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	ah = ac
G:
	ch = m.G1
	if ch == 0 {
		V = ah
		goto e
	}
	z = ah
	h = p
	i = E
b:
	ci = m.G1
	if ci != 0 {
		goto H
	}
	K = 2
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	P = e
K:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	A = K
M:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	as = d
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
Q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	V = A
e:
	dx = m.G1
	if dx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = ba
	au = bf
	x = bc
	av = bd
	aw = bb
	ax = be
	goto n
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = v
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = y
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	m.StepsLeft = b
	return 0
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto p
q:
	bo = m.G0
	ay = bo - 16
	m.G0 = ay
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bp&4064 != 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	W = bq
W:
	br = *(*int32)(unsafe.Add(a, uint32(W+4)))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	d = az
	e = br
	n = az & 1
	y = ay
	goto r
V:
	W = c + 16
	goto W
s:
	if n == 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[90]))
	C = bu
	o = 0
	goto t
X:
	if d == 0 {
		z = c
		h = x
		i = n
		goto b
	}
	if d&2 != 0 {
		z = c
		h = x
		i = n
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&31 != 10 {
		z = c
		h = x
		i = n
		goto b
	}
	goto Y
u:
	m.StepsLeft = b - 1
	bw = Fn7603(m, e, C)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = c
		r = d
		s = C
		t = e
		u = o
		v = 0
		goto a
	}
	X = bw
	goto v
w:
	p = X
	goto x
y:
	if p != 0 {
		aD = c
		E = o
		goto C
	}
	if c == 0 {
		Y = c
		Z = o
		goto f
	}
	if c&3 != 0 {
		Y = c
		Z = o
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aB
	Z = int32(uint32(aB) >> 31)
f:
	aa = Y
	D = Z
	goto z
A:
	m.StepsLeft = b - 1
	bB = Fn7435(m, d, e, 3, D)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bC = m.G1
	if bC == aC {
		q = aa
		r = d
		s = p
		t = e
		u = D
		v = aC
		goto a
	}
	ab = bB
	goto B
D:
	aE = base.B2i32(e != 2)
	if e != 2 {
		z = aE
		h = p
		i = E
		goto b
	}
	ac = aE
	goto E
F:
	F = 0
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	at = math.Float64frombits(uint64(0x7ff0000000000000))
	aF = F
	aG = F
	aH = F
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	ad = F
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	H = aF
	I = aG
	af = aH
ae:
	bY = m.G1
	aJ = 0
	if base.B2i32(bY == aJ)|base.B2i32(ad == aJ) != 0 {
		goto af
	}
	f = H
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	ag = I
ai:
	b2 = m.G1
	if b2 == 0 {
		goto aj
	}
ak:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(ad == 1) != 0 {
		goto al
	}
c:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		q = ac
		r = d
		s = p
		t = e
		u = E
		v = 2
		goto a
	}
	ah = aO
	goto G
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	dH = *(*float64)(unsafe.Add(a, uint32(G)))
	bL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	at = dH
	aF = bN
	aG = bL
	aH = bM
	goto aa
h:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aN
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*float64)(unsafe.Add(a, uint32(J))) = at
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = af
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aO = 0
	goto g
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ad = bU
	goto ac
ad:
	bW = m.G0
	ae = bW - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aI = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aI
	bX = *(*int32)(unsafe.Add(a, _consts[73]))
	H = aI
	I = bX
	af = ae
	goto ae
af:
	m.StepsLeft = b - 1
	bZ = Fn5606(m, H, I, 4, 20)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aL = H
		aM = I
		aN = 0
		goto h
	}
	f = bZ
	goto ag
ah:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = at
	ag = base.B2i32(f == 0)
	goto ai
aj:
	if ag != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b3&8 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn10565(m, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b5 = m.G1
	if b5 == aK {
		aL = f
		aM = ag
		aN = aK
		goto h
	}
	goto c
am:
	m.G0 = af + 16
	aO = f
	goto g
H:
	K = z
	goto I
J:
	ai = 0
	ck = m.G1
	if ck == 2 {
		goto an
	}
	aj = d
	N = 3153
	aP = ai
	aQ = ai
ao:
	ct = m.G1
	if ct == 2 {
		goto ap
	}
	aR = ai
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	al = aP
	am = aQ
as:
	cC = m.G1
	aT = 0
	if base.B2i32(cC == aT)|base.B2i32(aR == aT) != 0 {
		goto at
	}
	aV = N
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cP = m.G1
	if cP == 1 {
		q = K
		r = d
		s = h
		t = e
		u = i
		v = 3
		goto a
	}
	P = aW
	goto K
an:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aj = cp
	N = cq
	aP = cs
	aQ = cr
	goto ao
aw:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	aW = 0
	goto i
ap:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aR = cz
	goto aq
ar:
	cB = m.G0
	ak = cB - 16
	m.G0 = ak
	aS = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aS
	al = aS
	am = ak
	goto as
at:
	aU = 0
	m.StepsLeft = b - 1
	cD = Fn10852(m, al, aj, N, aU)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aw
	}
	aV = cD
	goto au
av:
	m.G0 = am + 16
	aW = aV
	goto i
L:
	if P != 0 {
		V = K
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	A = cR
	goto M
N:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	j = d
	aX = Q
	aY = Q
	aZ = Q
ay:
	c2 = m.G1
	if c2 == 2 {
		goto az
	}
	a0 = Q
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	ao = j
	S = aX
	ap = aY
	aq = aZ
aC:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(a0 == a2) != 0 {
		goto aD
	}
	T = S
aE:
	dg = m.G1
	if dg == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		q = A
		r = d
		s = h
		t = P
		u = i
		v = 4
		goto a
	}
	as = a4
	goto O
ax:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = cY
	aX = cZ
	aY = c1
	aZ = c0
	goto ay
aG:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ao
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a4 = 0
	goto j
az:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aA
aB:
	da = m.G0
	an = da - 16
	m.G0 = an
	if j == 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	B = j + 4
d:
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	dc = Fn7583(m, db)
	a = m.M
	b = m.StepsLeft
	ao = 0
	S = dc
	ap = an + 15
	aq = an
	goto aC
k:
	switch j {
	case 0:
		B = 28506244
		goto d
	default:
	case 2:
		goto aH
	case 6:
		goto aI
	}
	if j&1 != 0 {
		goto aJ
	}
	a1 = 28507740
aK:
	B = a1
	goto d
aI:
	B = 28506240
	goto d
aH:
	B = 28506236
	goto d
aJ:
	a1 = 28506172
	goto aK
aD:
	m.StepsLeft = b - 1
	de = Fn10564(m, S, ap, 4924)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aG
	}
	T = de
	goto aE
aF:
	if T == 2 {
		ar = ao
		goto l
	}
	a3 = T + 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if dh&32 == 0 {
		ar = a3
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	ar = di
l:
	m.G0 = aq + 16
	a4 = ar
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5041(m, A, 25202947, y)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		q = A
		r = as
		s = h
		t = P
		u = i
		v = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = y + 16
	m.StepsLeft = b
	return V
}
func Fn8776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, b7, b8, b9, ca, cb, t, cc, cd, ce, cf, cg, ch, G, u, d int32
	var ah, aW, aX, ci, cj, ck, cl, cm, cn, co, g, cp, aY, c, H, cq int32
	var aZ, cr, a0, a1, I, cs, ct, cu, cv, cw, J, cx, cy, cz, cA, ai int32
	var a2, a3, a4, cB, cC, cD, cE, cF, cG, cH, a5, cI, cJ, aj, A, cK int32
	var i, cL, cM, cN, cO, cP, cQ, a6, cR, cS, ak, cT, a7, cU, al, cV int32
	var K, am, an, ao, cW, a8, a9, cX, cY, cZ, c0, c1, c2, c3, c4, L int32
	var c5, c6, c7, c8, c9, da, N, db, dc, ba, dd, O, bb, B, de, ap int32
	var df, dg, bc, P, dh, aq, bd, di, dj, ar, be, dk, dl, as, bf, dm int32
	var dn, bg, Q, do, at, au, av, aw, dp, dq, dr, ds, dt, du, dv, dw int32
	var R, dx, dy, dz, dA, dB, dC, dD, dE, bh, dF, dG, bi, dH, dI, dJ int32
	var dK, dL, dM, bj, dN, dO, dP, dQ, dR, bk, bl, dS, bm, e, ax, dT int32
	var bn, ay, h, dU, C, dV, bo, dW, dX, dY, dZ, d0, d1, d2, d3, S int32
	var d4, d5, d6, d7, d8, d9, ea, az, eb, bp, bq, ec, ed, v, ee, br int32
	var bs, ef, eg, bt, eh, bu, ei, bv, bw, ej, ek, el, em, en, bx, eo int32
	var ep, eq, er, es, aA, et, w, eu, ev, by, ew, ex, ey, bz, aB, ez int32
	var T, bA, aC, U, eA, bB, V, eB, eC, eD, eE, eF, W, eG, eH, eI int32
	var eJ, aD, bC, bD, bE, eK, eL, eM, eN, eO, eP, eQ, bF, eR, eS, aE int32
	var D, eT, j, eU, eV, eW, eX, eY, eZ, bG, e0, e1, aF, e2, bH, e3 int32
	var aG, e4, X, aH, aI, aJ, e5, bI, bJ, e6, e7, e8, e9, fa, fb, fc int32
	var fd, Y, fe, ff, fg, fh, fi, Z, E, fj, x, fk, fl, fm, fn, fo int32
	var k, fp, fq, fr, fs, ft, fu, fv, f, aa, bK, bL, bM, bN, bO, fw int32
	var fx, fy, fz, fA, fB, fC, ab, fD, fE, bP, bQ, bR, bS, fF, bT, fG int32
	var bU, bV, ac, y, aK, F, aL, fH, bW, aM, fI, bX, fJ, fK, aN, fL int32
	var fM, l, ad, fN, fO, bY, fP, aO, fQ, aP, fR, ae, fS, fT, fU, bZ int32
	var af, fV, b0, aQ, b1, aR, aS, aT, aU, fW, fX, fY, fZ, f0, f1, n int32
	var f2, f3, f4, b2, f5, b3, aV, b4, f6, b5, f7, f8, b6, f9, o, p int32
	var q, r, s, ga, gb, gc, gd, ge, gf, z, gg, gh, gi int32
	ag = 0
	b7 = m.G1
	if b7 == 2 {
		goto s
	}
	G = l0
	u = l1
	d = l2
	ah = l3
	aW = ag
	aX = ag
t:
	ci = m.G1
	if ci == 2 {
		goto u
	}
	g = ag
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
	c = aW
	H = aX
x:
	cq = m.G1
	if H != 0 {
		goto y
	}
	aZ = 1
z:
	if aZ != 0 {
		goto A
	}
B:
	da = m.G1
	if da != 0 {
		goto C
	}
	N = base.B2i32(c&255 == 14)
D:
	db = m.G1
	if db == 0 {
		goto E
	}
	aw = N
F:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	bm = c
H:
	e = bm
	ax = aw
g:
	dT = m.G1
	if dT == 0 {
		goto I
	}
	ay = u
	h = ax
J:
	dU = m.G1
	if dU == 0 {
		goto K
	}
	C = ay
L:
	dV = m.G1
	if C != 0 {
		goto M
	}
	bo = 1
N:
	if bo == 0 {
		Z = C
		E = d
		goto h
	}
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	w = C
P:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto Q
	}
	by = base.B2i32(w&1 == 0)
R:
	if eu|by != 0 {
		goto S
	}
	aB = w >> 1
T:
	ez = m.G1
	if ez == 0 {
		goto U
	}
	aC = aB
	U = d
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
X:
	fi = m.G1
	if fi == 0 {
		goto Y
	}
	Z = aC
	E = U
h:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	b3 = Z
aa:
	aV = b3
	b4 = E
ab:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	b6 = G
ad:
	f9 = m.G1
	if f9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = cc
	u = ch
	d = cd
	ah = ce
	aW = cf
	aX = cg
	goto t
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = s
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(z))) = G
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	m.StepsLeft = b
	return 0
u:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	g = co
	goto v
w:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	c = aY
	H = base.B2i32(aY != 2)
	goto x
y:
	aZ = cq
	goto z
A:
	cr = m.G1
	a0 = 0
	if base.B2i32(cr == a0)|base.B2i32(g == a0) != 0 {
		goto af
	}
ag:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	goto B
af:
	a1 = 2
	I = 0
	cs = m.G1
	if cs == a1 {
		goto ai
	}
	ai = a1
	a2 = I
	a3 = I
	a4 = I
aj:
	cB = m.G1
	if cB == 2 {
		goto ak
	}
	a5 = I
al:
	cI = m.G1
	if cI == 0 {
		goto am
	}
	am = a2
	an = a3
	ao = a4
an:
	cW = m.G1
	a8 = 0
	if base.B2i32(cW == a8)|base.B2i32(a5 == a8) != 0 {
		goto ao
	}
ap:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
i:
	c8 = m.G1
	if c8 == 1 {
		o = u
		p = d
		q = c
		r = H
		s = 0
		goto a
	}
	goto ag
ai:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ai = cx
	a2 = cy
	a3 = cA
	a4 = cz
	goto aj
ar:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	goto i
ak:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a5 = cH
	goto al
am:
	cJ = m.G0
	aj = cJ - 16
	m.G0 = aj
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	cK = *(*int32)(unsafe.Add(a, uint32(A+8)))
	i = cK
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL != 0 {
		goto at
	}
au:
	cN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO&2147418113 == 1717960705 {
		goto av
	}
	a6 = i + 28
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	cS = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if uint32(a6) < uint32(cR+cS<<2) {
		i = a6
		goto as
	}
	K = 0
b:
	am = K
	an = A
	ao = aj
	goto an
aw:
	ak = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cT&2 != 0 {
		K = ak
		goto b
	}
	a7 = ak
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a7-4)))
	al = cU & -4
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cV&2 == 0 {
		a7 = al
		goto ax
	}
	K = al
	goto b
at:
	cM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cM != 0 {
		goto aw
	}
	goto au
av:
	cP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	K = cQ
	goto b
ao:
	a9 = 1
	m.StepsLeft = b - 1
	Fn10880(m, an, am, a9, ai)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a9 {
		goto ar
	}
	goto ap
aq:
	m.G0 = ao + 16
	goto i
ah:
	m.StepsLeft = b
	return -1
C:
	N = H
	goto D
E:
	if N != 0 {
		bb = N
		goto j
	}
	dc = base.B2i32(c == 0)
	if c == 0 {
		av = dc
		goto k
	}
	ba = c & 3
	if ba != 0 {
		av = ba
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	O = dd&31 - 5
	switch O {
	case 0:
		e = c
		ax = O
		goto g
	default:
		av = O
	case 15:
		bb = O
		goto j
	}
k:
	aw = av
	goto F
j:
	B = 0
	de = m.G0
	ap = de - 16
	if c == B {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if df&31 != 20 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = dg
l:
	e = au
	ax = bb
	goto g
c:
	if 44799 < uint32(c) {
		goto ay
	}
	bc = 8
az:
	P = int32(uint32(c) >> (uint(bc) % 32))
	if P == 0 {
		at = B
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(dh) <= uint32(P) {
		at = B
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	bd = aq + 20
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if di&1 == 0 {
		goto aA
	}
	ar = bd
aB:
	be = int32(uint32(P) >> 9)
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(dk) <= uint32(be) {
		Q = B
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(dl+be<<2)))
	if as == 0 {
		Q = B
		goto n
	}
	bf = as + 20
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if dm&1 == 0 {
		goto aC
	}
	bg = bf
aD:
	Q = bg + P&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ap + 12
	if Q == 0 {
		goto aE
	}
	do = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	at = do
m:
	au = at
	goto l
ay:
	bc = 12
	goto az
aA:
	dj = *(*int32)(unsafe.Add(a, uint32(bd)))
	ar = dj
	goto aB
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dn
	goto aD
aE:
	au = 0
	goto l
G:
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	R = c
aG:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto aH
	}
	bh = 0
aI:
	if base.B2i32(dx == 0)|base.B2i32(bh == 0) != 0 {
		goto aJ
	}
	bi = R
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = 1
	dS = m.G1
	if dS == bl {
		o = u
		p = d
		q = c
		r = aw
		s = bl
		goto a
	}
	bm = bk
	goto H
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	R = dw
	goto aG
aM:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bj
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = R
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bj
	bk = 0
	goto o
aH:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bh = dE
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn7627(m, R, 5, 25250458, 3377)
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
	goto o
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	bn = 0
	ay = bn
	h = base.B2i32(d == bn)
	goto J
K:
	if h != 0 {
		aV = ay
		b4 = d
		goto ab
	}
	C = base.B2i32(0 <= d)
	goto L
M:
	bo = dV
	goto N
O:
	dX = m.G1
	if dX == 2 {
		goto aN
	}
	S = e
aO:
	d4 = m.G1
	if d4 == 2 {
		goto aP
	}
	az = 0
aQ:
	eb = m.G1
	bp = 0
	if base.B2i32(eb == bp)|base.B2i32(az == bp) != 0 {
		goto aR
	}
	v = S
aS:
	ee = m.G1
	br = 0
	if base.B2i32(ee == br)&base.B2i32(br <= v+1073741824) != 0 {
		goto aT
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(az == 1) != 0 {
		goto aU
	}
	bu = v
aV:
	ei = m.G1
	if ei == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = m.G1
	if et == 1 {
		o = C
		p = d
		q = e
		r = h
		s = 2
		goto a
	}
	w = aA
	goto P
aN:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	S = d3
	goto aO
p:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bx
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bv
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bx
	aA = 0
	goto d
aP:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	az = ea
	goto aQ
aR:
	bq = 0
	m.StepsLeft = b - 1
	ec = Fn9568(m, S, bq)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bv = S
		bw = bq
		goto p
	}
	v = ec
	goto aS
aT:
	bs = 1
	aA = v<<(uint(bs)%32) | bs
	goto d
aU:
	m.StepsLeft = b - 1
	eg = Fn4200(m, v)
	a = m.M
	b = m.StepsLeft
	bt = 1
	eh = m.G1
	if eh == bt {
		bv = v
		bw = bt
		goto p
	}
	bu = eg
	goto aV
aW:
	aA = bu
	goto d
Q:
	by = h
	goto R
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto aX
	}
	bz = w
aY:
	aB = bz
	goto T
aX:
	m.StepsLeft = b - 1
	ex = Fn7412(m, w)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = w
		p = d
		q = e
		r = h
		s = 3
		goto a
	}
	bz = ex
	goto aY
U:
	T = aB + d
	bA = base.B2i32(0 <= T)
	if 0 <= T {
		Z = bA
		E = T
		goto h
	}
	aC = bA
	U = T
	goto V
W:
	bB = 2
	V = 0
	eB = m.G1
	if eB == bB {
		goto aZ
	}
	aD = bB
	bC = V
	bD = V
	bE = V
a0:
	eK = m.G1
	if eK == 2 {
		goto a1
	}
	bF = V
a2:
	eR = m.G1
	if eR == 0 {
		goto a3
	}
	aH = bC
	aI = bD
	aJ = bE
a4:
	e5 = m.G1
	bI = 0
	if base.B2i32(e5 == bI)|base.B2i32(bF == bI) != 0 {
		goto a5
	}
a6:
	e7 = m.G1
	if e7 == 0 {
		goto a7
	}
q:
	fh = m.G1
	if fh == 1 {
		o = aC
		p = U
		q = e
		r = h
		s = 4
		goto a
	}
	goto X
aZ:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(W)))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aD = eG
	bC = eH
	bD = eJ
	bE = eI
	goto a0
a8:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	goto q
a1:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bF = eQ
	goto a2
a3:
	eS = m.G0
	aE = eS - 16
	m.G0 = aE
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = D
	eT = *(*int32)(unsafe.Add(a, uint32(D+8)))
	j = eT
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if eU != 0 {
		goto ba
	}
bb:
	eW = *(*int32)(unsafe.Add(a, uint32(j+16)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	if eX&2147418113 == 1717960705 {
		goto bc
	}
	bG = j + 28
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(bG) < uint32(e0+e1<<2) {
		j = bG
		goto a9
	}
	X = 0
e:
	aH = X
	aI = D
	aJ = aE
	goto a4
bd:
	aF = *(*int32)(unsafe.Add(a, uint32(j+16)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e2&2 != 0 {
		X = aF
		goto e
	}
	bH = aF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	aG = e3 & -4
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e4&2 == 0 {
		bH = aG
		goto be
	}
	X = aG
	goto e
ba:
	eV = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if eV != 0 {
		goto bd
	}
	goto bb
bc:
	eY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+4)))
	X = eZ
	goto e
a5:
	bJ = 1
	m.StepsLeft = b - 1
	Fn10880(m, aI, aH, bJ, aD)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == bJ {
		goto a8
	}
	goto a6
a7:
	m.G0 = aJ + 16
	goto q
Y:
	m.StepsLeft = b
	return U
Z:
	x = 0
	fk = m.G1
	if fk == 2 {
		goto bf
	}
	f = e
	aa = E
	bK = x
	bL = x
	bM = x
	bN = x
	bO = x
bg:
	fw = m.G1
	if fw == 2 {
		goto bh
	}
	ab = x
bi:
	fD = m.G1
	if fD == 0 {
		goto bj
	}
	ac = bK
	y = bL
	aK = bM
	F = bN
	aL = bO
bk:
	fH = m.G1
	if ac != 0 {
		goto bl
	}
	bW = 1
bm:
	aM = 0
	fI = m.G1
	if base.B2i32(fI == aM)|base.B2i32(ab == aM) != 0 {
		goto bn
	}
	bX = aM
bo:
	if bX != 0 {
		goto bp
	}
	aN = aK
bq:
	fL = m.G1
	if fL == 0 {
		goto br
	}
	l = ac
	ad = aN
bs:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(ab == 1) != 0 {
		goto bt
	}
	aO = f
bu:
	fQ = m.G1
	if fQ == 0 {
		goto bv
	}
	aP = aO
bw:
	fR = m.G1
	if fR == 0 {
		goto bx
	}
	ae = aP
by:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(ab == 2) != 0 {
		goto bz
	}
	bZ = ae
bA:
	af = bZ
bB:
	fV = m.G1
	if fV == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f5 = m.G1
	if f5 == 1 {
		o = Z
		p = E
		q = e
		r = h
		s = 5
		goto a
	}
	b3 = b2
	goto aa
bf:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 28
	fo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(k)))
	fq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = fp
	aa = fv
	bK = fq
	bL = fr
	bM = fs
	bN = ft
	bO = fu
	goto bg
f:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aU
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aL
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 28
	b2 = 0
	goto r
bh:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	ab = fC
	goto bi
bj:
	fE = m.G0
	bP = 16
	bQ = fE - bP
	m.G0 = bQ
	bR = f + bP
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS&8192 != 0 {
		goto bD
	}
	bT = bR
bE:
	fG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bU = 127
	bV = int32(uint32(bS)>>22) & bU
	ac = base.B2i32(bV != bU)
	y = bT
	aK = bV
	F = bQ
	aL = fG
	goto bk
bD:
	fF = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = fF
	goto bE
bl:
	bW = fH
	goto bm
bn:
	bX = bW
	goto bo
bp:
	m.StepsLeft = b - 1
	fJ = Fn4566(m, f)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		aR = f
		aS = ac
		aT = aK
		aU = 0
		goto f
	}
	aN = fJ
	goto bq
br:
	m.StepsLeft = b - 1
	fM = Fn4573(m, aN)
	a = m.M
	b = m.StepsLeft
	l = y + aL
	ad = fM
	goto bs
bt:
	m.StepsLeft = b - 1
	fO = Fn9569(m, f)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fP = m.G1
	if fP == bY {
		aR = f
		aS = l
		aT = ad
		aU = bY
		goto f
	}
	aO = fO
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	aP = base.B2i32(aO == 0)
	goto bw
bx:
	if aP == 0 {
		af = aa + y
		goto bB
	}
	ae = F + 12
	goto by
bz:
	m.StepsLeft = b - 1
	fT = Fn9592(m, y, l, ae, ad)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aR = ae
		aS = l
		aT = ad
		aU = 2
		goto f
	}
	bZ = fT
	goto bA
bC:
	m.G0 = F + 16
	if uint32(l) < uint32(af) {
		goto bF
	}
	b0 = af
bG:
	if af != 0 {
		goto bH
	}
	aQ = 0
bI:
	if aQ != 0 {
		goto bJ
	}
	b1 = l
bK:
	b2 = b1 - y
	goto r
bF:
	b0 = l
	goto bG
bH:
	aQ = b0
	goto bI
bJ:
	b1 = aQ
	goto bK
ac:
	b5 = 1
	m.StepsLeft = b - 1
	f7 = Fn8746(m, G, e, aV, 0, b5, ah)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == b5 {
		o = aV
		p = b4
		q = e
		r = h
		s = 6
		goto a
	}
	b6 = f7
	goto ad
ae:
	m.StepsLeft = b
	return b6
}
func Fn8837(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ba, bb, bc, bd, be, u, bf, bg, bh, bi, c, aa, j, v, bj int32
	var bk, bl, bm, bn, bo, bp, k, bq, br, w, bs, bt, x, bu, ab, i int32
	var bv, bw, bx, by, bz, l, bA, bB, bC, bD, bE, d, K, ac, ad, L int32
	var bF, bG, bH, bI, bJ, bK, bL, N, bM, ae, y, g, bN, af, bO, ag int32
	var bP, ah, z, A, O, bQ, ai, aj, P, B, bR, ak, Q, bS, al, bT int32
	var bU, R, bV, bW, am, bX, an, ao, ap, aq, S, bY, bZ, C, ar, as int32
	var at, au, b0, b1, av, b2, aw, b3, ax, ay, az, aA, aB, aC, b4, b5 int32
	var b6, b7, b8, b9, n, ca, cb, cc, T, cd, o, ce, cf, e, cg, ch int32
	var aD, ci, f, cj, ck, h, U, cl, aE, aF, aG, cm, aH, cn, co, aI int32
	var aJ, cp, cq, cr, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, V, W, X, Y, cs int32
	var ct, D, cu, cv, cw, p, q, r, s, cx, cy, Z, cz, cA, cB, E int32
	var F, G, H, I, cC, cD, cE, cF, cG, cH, J, cI, cJ, cK int32
	var a7, a8, a9 int64
	t = 0
	ba = m.G1
	if ba == 2 {
		goto e
	}
	c = l0
	aa = t
	j = t
	v = t
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	k = t
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	w = aa
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	x = w
l:
	bu = m.G1
	ab = 0
	if base.B2i32(bu == ab)|base.B2i32(k == ab) != 0 {
		goto m
	}
	o = x
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	e = v
p:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	f = j
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	W = o
	X = f
	Y = e
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	D = c
v:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	p = D
	q = W
	r = X
	s = Y
a:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	Z = p
A:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bf
	aa = bi
	j = bg
	v = bh
	goto f
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = I
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = E
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	m.StepsLeft = b
	return 0
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	k = bp
	goto h
i:
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = base.B2i32(br == 0)
	goto j
k:
	if w != 0 {
		W = w
		X = j
		Y = v
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x = bt
	goto l
m:
	i = 0
	bv = m.G1
	if bv == 2 {
		goto E
	}
	d = x
	K = i
	ac = i
	ad = i
	L = i
F:
	bF = m.G1
	if bF == 2 {
		goto G
	}
	N = i
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	y = ac
	g = ad
J:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	ah = i
	z = K
	A = y
	O = L
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	P = g
	B = O
N:
	bR = m.G1
	if B != 0 {
		goto O
	}
	ak = 1
P:
	Q = 0
	bS = m.G1
	if base.B2i32(bS == Q)|base.B2i32(N == Q) != 0 {
		goto Q
	}
	al = Q
R:
	if al != 0 {
		goto S
	}
	R = P
T:
	bV = m.G1
	if bV == 0 {
		goto U
	}
	an = d
	ao = B
V:
	ap = an
	aq = R
	S = ao
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	C = ap
	ar = z
	as = A
	at = aq
	au = S
Y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(N == 1) != 0 {
		goto Z
	}
	aw = C
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		E = c
		F = x
		G = j
		H = v
		I = 0
		goto b
	}
	o = T
	goto n
E:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = bA
	K = bE
	ac = bB
	ad = bC
	L = bD
	goto F
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ay
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	T = 0
	goto c
G:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	N = bL
	goto H
I:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	y = base.B2i32(ae&65536 == 0)
	g = ae
	goto J
K:
	if y != 0 {
		C = d
		ar = K
		as = y
		at = g
		au = L
		goto Y
	}
	af = d + 16
	if g&8192 != 0 {
		goto ac
	}
	ag = af
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ah = base.B2i32(uint32(g&532676608) < 12582912)
	z = bP
	A = ag
	O = 1
	goto L
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bO
	goto ad
M:
	if ah != 0 {
		ap = d
		aq = g
		S = O
		goto W
	}
	ai = 127
	aj = int32(uint32(g)>>22) & ai
	P = aj
	B = base.B2i32(aj != ai)
	goto N
O:
	ak = bR
	goto P
Q:
	al = ak
	goto R
S:
	m.StepsLeft = b - 1
	bT = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		ax = d
		ay = z
		az = A
		aA = P
		aB = B
		aC = 0
		goto d
	}
	R = bT
	goto T
U:
	m.StepsLeft = b - 1
	bW = Fn4573(m, R)
	a = m.M
	b = m.StepsLeft
	am = bW + 12
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bX
	goto V
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(S+(z+A))))
	T = bZ
	goto c
Z:
	m.StepsLeft = b - 1
	b1 = Fn9482(m, C)
	a = m.M
	b = m.StepsLeft
	av = 1
	b2 = m.G1
	if b2 == av {
		ax = C
		ay = ar
		az = as
		aA = at
		aB = au
		aC = av
		goto d
	}
	aw = b1
	goto aa
ab:
	T = aw
	goto c
o:
	cf = *(*int32)(unsafe.Add(a, _consts[93]))
	e = cf + o
	goto p
q:
	m.StepsLeft = b - 1
	ch = Fn8817(m, c)
	a = m.M
	b = m.StepsLeft
	aD = 1
	ci = m.G1
	if ci == aD {
		E = c
		F = o
		G = j
		H = e
		I = aD
		goto b
	}
	f = ch
	goto r
s:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ck&2 == 0 {
		p = c
		q = o
		r = f
		s = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if h == 0 {
		p = c
		q = h
		r = f
		s = e
		goto a
	}
	U = h + 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cl&32 == 0 {
		goto ae
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if aE == 0 {
		p = c
		q = h
		r = f
		s = e
		goto a
	}
	aF = aE
af:
	aG = *(*int32)(unsafe.Add(a, uint32(f+72)))
	cm = *(*int32)(unsafe.Add(a, uint32(h+12)))
	m.StepsLeft = b - 1
	a7 = Fn8515(m, 28506904, aF, cm)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn&32 != 0 {
		goto ag
	}
	aI = c + 36
ah:
	aJ = aH << 2
	m.StepsLeft = b - 1
	a8 = Fn8515(m, 28506904, aI, aJ)
	a = m.M
	b = m.StepsLeft
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cp&32 != 0 {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aK = cr<<2 + c + 36
aj:
	aL = aG + base.I32_wrap_i64(int64(uint64(a7)>>32)^a7)
	aM = int32(uint32(aL*-862048943)>>15) | aL*1520566272 ^ aG
	aN = int32(uint32(aM*461845907)>>21) | aM*967612416
	aO = 16
	aP = (int32(uint32(aN)>>(uint(aO)%32)) ^ aN) * -2048144789
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477387
	aR = e + (int32(uint32(aQ)>>(uint(aO)%32)) ^ aQ)
	aS = int32(uint32(aR*-862048943)>>15) | aR*1520566272 ^ e
	aT = int32(uint32(aS*461845907)>>21) | aS*967612416
	aU = aT + aH
	aV = int32(uint32(aU*-862048943)>>15) | aU*1520566272 ^ aT
	aW = int32(uint32(aV*461845907)>>21) | aV*967612416
	aX = aW + base.I32_wrap_i64(int64(uint64(a8)>>32)^a8)
	aY = int32(uint32(aX*-862048943)>>15) | aX*1520566272 ^ aW
	aZ = int32(uint32(aY*461845907)>>21) | aY*967612416
	m.StepsLeft = b - 1
	a9 = Fn8515(m, 28506904, aK, aJ)
	a = m.M
	b = m.StepsLeft
	a0 = aZ + base.I32_wrap_i64(int64(uint64(a9)>>32)^a9)
	a1 = int32(uint32(a0*-862048943)>>15) | a0*1520566272 ^ aZ
	a2 = int32(uint32(a1*461845907)>>21) | a1*967612416
	a3 = 16
	a4 = (int32(uint32(a2)>>(uint(a3)%32)) ^ a2) * -2048144789
	a5 = (int32(uint32(a4)>>13) ^ a4) * -1028477387
	a6 = int32(uint32(a5)>>(uint(a3)%32)) ^ a5
	V = 1
	m.StepsLeft = b
	return (int32(uint32(a6)>>(uint(V)%32))&1073741824|a6&1073741823)<<(uint(V)%32) | V
ae:
	if U != 0 {
		aF = U
		goto af
	}
	p = c
	q = h
	r = f
	s = e
	goto a
ag:
	co = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aI = co
	goto ah
ai:
	cq = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aK = cq
	goto aj
u:
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	D = ct
	goto v
w:
	m.StepsLeft = b - 1
	Fn5041(m, D, 25300002, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		E = D
		F = W
		G = X
		H = Y
		I = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cy = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = cy
	goto A
B:
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25221460, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		E = Z
		F = q
		G = r
		H = s
		I = 3
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, aA, e, p int32
	var q, d, P, Q, r, aB, aC, aD, aE, aF, aG, aH, l, aI, aJ, R int32
	var G, f, aK, S, n, aL, s, aM, T, H, aN, aO, aP, aQ, aR, j int32
	var aS, aT, aU, aV, aW, aX, h, t, I, u, U, V, aY, aZ, a0, a1 int32
	var a2, a3, a4, W, a5, a6, X, v, b, a7, Y, Z, a8, aa, J, K int32
	var L, a9, ab, ba, bb, N, bc, bd, be, O, bf, bg, bh, bi, bj, bk int32
	var bl, k, bm, bn, bo, ac, bp, ad, bq, w, br, bs, ae, bt, af, ag int32
	var bu, x, bv, ah, y, z, bw, bx, by, A, bz, bA, bB, ai, bC, aj int32
	var ak, al, am, an, bD, ao, B, bE, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, i, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU int64
	o = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = l0
	p = l1
	q = l2
	d = l3
	P = o
	Q = o
	r = o
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	l = o
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	G = P
	f = Q
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	n = G
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	s = e
n:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(l == T) != 0 {
		goto o
	}
	ad = s
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	w = f + 11
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	af = w
t:
	ag = 0
	bu = m.G1
	if bu == ag {
		B = ag
		goto b
	}
	x = af
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	y = n
	z = r
w:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	A = x
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
	ai = A
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	am = ai
C:
	an = am
D:
	bD = m.G1
	if bD != 0 {
		goto E
	}
	ao = -1
F:
	B = ao
b:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	az = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = au
	p = aA
	q = av
	d = aw
	P = ax
	Q = ay
	r = az
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = c
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	l = aH
	goto h
i:
	aJ = m.G0
	R = aJ - 16
	m.G0 = R
	G = base.B2i32(1114111 < uint32(e))
	f = R
	goto j
k:
	S = 0
	if base.B2i32(G == S)&base.B2i32(e&-2048 != 55296) != S {
		n = base.B2i32(127 < uint32(e))
		goto l
	}
	bO = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(d)+14)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	an = e
	goto D
m:
	if n != 0 {
		x = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	s = f + 11
	goto n
o:
	H = 0
	aN = m.G1
	if aN == 2 {
		goto H
	}
	h = s
	t = 5
	I = 25305615
	u = f
	U = H
	V = H
I:
	aY = m.G1
	if aY == 2 {
		goto J
	}
	W = H
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	v = U
	b = V
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	K = t
	L = v
O:
	a9 = m.G1
	ab = 0
	if base.B2i32(a9 == ab)|base.B2i32(W == ab) != 0 {
		goto P
	}
	N = L
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
S:
	O = N
c:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		C = s
		D = n
		E = r
		F = 0
		goto a
	}
	ad = ac
	goto p
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = aS
	t = aT
	I = aU
	u = aV
	U = aX
	V = aW
	goto I
U:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	ac = 0
	goto d
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto K
L:
	a6 = m.G0
	X = a6 - 32
	m.G0 = X
	v = base.B2i32(h == 0)
	b = X
	goto M
N:
	if v == 0 {
		goto V
	}
	Z = v
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	a8 = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4431
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	if h != 0 {
		goto X
	}
	J = aa
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = b + 4
	L = Z
	goto O
V:
	Y = -1
	if t <= 0 {
		O = Y
		goto c
	}
	Z = Y
	goto W
X:
	J = t - 1
	goto Y
P:
	m.StepsLeft = c - 1
	ba = Fn9365(m, K, I, u)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto U
	}
	N = ba
	goto Q
R:
	if h == 0 {
		O = N
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(be)
	goto S
T:
	m.G0 = b + 32
	ac = O
	goto d
q:
	w = ad
	goto r
s:
	m.StepsLeft = c - 1
	bs = Fn9523(m, p, w, 4)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bt = m.G1
	if bt == ae {
		C = w
		D = n
		E = r
		F = ae
		goto a
	}
	af = bs
	goto t
v:
	ah = f + 5
	y = ah
	z = ah
	goto w
x:
	m.StepsLeft = c - 1
	bx = Fn7730(m, z, x)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		C = x
		D = y
		E = z
		F = 2
		goto a
	}
	A = bx
	goto y
z:
	m.StepsLeft = c - 1
	bA = Fn9523(m, p, y, A)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		C = A
		D = y
		E = z
		F = 3
		goto a
	}
	ai = bA
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, _consts[97]))
	if aj == 0 {
		goto Z
	}
	if aj == ak {
		B = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al
	bR = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bU
	am = al
	goto C
Z:
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	B = 0
	goto b
E:
	ao = an
	goto F
G:
	m.G0 = f + 16
	m.StepsLeft = c
	return B
}
func Fn9110(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a3, a4, a5, a6, a7, G, a8, a9, ba, bb, c, e, av, Y, bc int32
	var bd, be, bf, bg, bh, bi, f, bj, bk, s, bl, aw, bm, ax, bn, bo int32
	var Z, bp, g, bq, br, H, bs, I, bt, bu, bv, bw, bx, t, by, bz int32
	var bA, bB, bC, h, u, ay, az, aA, bD, bE, bF, bG, bH, bI, bJ, J int32
	var bK, bL, aB, aC, v, K, w, bM, aD, bN, aE, bO, bP, L, bQ, bR int32
	var bS, N, aa, bT, o, bU, bV, aF, bW, ab, bX, aG, bY, bZ, b0, aH int32
	var b1, ac, b2, aI, O, b3, ad, ae, af, b4, b5, b6, b7, b8, b9, x int32
	var ca, cb, cc, aJ, aK, cd, ag, ce, P, cf, cg, p, ch, ci, cj, ck int32
	var cl, cm, aL, cn, co, Q, ah, cp, cq, cr, cs, ct, cu, cv, cw, aM int32
	var aN, ai, cx, cy, aO, cz, cA, cB, cC, cD, cE, cF, aP, cG, cH, cI int32
	var aQ, cJ, d, cK, aR, aS, q, cL, cM, cN, y, cO, cP, aT, aU, z int32
	var aj, A, cQ, R, ak, al, cR, cS, cT, aV, cU, am, cV, aW, cW, S int32
	var an, cX, ao, cY, cZ, c0, c1, c2, ap, c3, c4, c5, aq, ar, as, c6 int32
	var c7, c8, c9, da, db, dc, at, dd, aX, aY, de, df, r, dg, dh, di int32
	var aZ, dj, a0, dk, a1, a2, dl, dm, dn, do, dp, dq, au, dr, ds, dt int32
	var du, B, C, D, E, dv, F, T, U, V, dw, dx, dy, i, j, k int32
	var l, n, dz, dA, dB, dC, dD, dE, W, dF, dG, dH int32
	X = 0
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	c = l0
	e = l1
	av = X
	Y = X
l:
	bc = m.G1
	if bc == 2 {
		goto m
	}
	f = X
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	s = av
p:
	bl = m.G1
	if s != 0 {
		goto q
	}
	aw = 1
r:
	if aw != 0 {
		goto s
	}
	g = s
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	H = Y
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	ag = H
x:
	ce = m.G1
	if ce != 0 {
		goto y
	}
	P = base.B2i32(ag == 0)
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	p = P
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	d = g
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	q = p
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	y = e
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	z = y
	aj = d
	A = q
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	al = aj
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	aV = al
P:
	cU = m.G1
	if cU == 0 {
		goto Q
	}
	S = c
	an = aV
R:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	B = S
	C = z
	D = an
	E = A
b:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	F = B
	T = C
	U = D
	V = E
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	dy = m.G1
	if dy == 0 {
		goto X
	}
	m.StepsLeft = b
	return
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = a8
	e = bb
	av = a9
	Y = ba
	goto l
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = n
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	m.StepsLeft = b
	return
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	f = bi
	goto n
o:
	bk = *(*int32)(unsafe.Add(a, _consts[103]))
	s = bk
	goto p
q:
	aw = bl
	goto r
s:
	bm = m.G1
	ax = 0
	if base.B2i32(bm == ax)|base.B2i32(f == ax) != 0 {
		goto Y
	}
	Z = s
Z:
	bp = m.G1
	if bp == 0 {
		goto aa
	}
ab:
	g = Z
	goto t
Y:
	m.StepsLeft = b - 1
	bn = Fn9951(m, 25302630, 14)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = c
		j = e
		k = s
		l = Y
		n = 0
		goto a
	}
	Z = bn
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[103])) = Z
	goto ab
u:
	br = *(*int32)(unsafe.Add(a, _consts[104]))
	H = br
	goto v
w:
	I = 0
	bt = m.G1
	if bt == 2 {
		goto ac
	}
	h = H
	u = g
	ay = I
	az = I
	aA = I
ad:
	bD = m.G1
	if bD == 2 {
		goto ae
	}
	J = I
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	v = ay
	K = az
	w = aA
ah:
	bM = m.G1
	if K != 0 {
		goto ai
	}
	aD = 1
aj:
	if aD == 0 {
		O = v
		goto d
	}
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(J == aE) != 0 {
		goto ak
	}
	L = K
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	N = v
	aa = L
an:
	bT = m.G1
	if bT == 0 {
		goto ao
	}
	o = N
ap:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(J == 1) != 0 {
		goto aq
	}
	ab = aa
ar:
	bX = m.G1
	if ab != 0 {
		goto as
	}
	aG = 1
at:
	if aG == 0 {
		ac = o
		goto f
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(J == 2) != 0 {
		goto au
	}
	aH = h
av:
	b1 = m.G1
	if aH|b1 == 0 {
		O = o
		goto d
	}
	ac = o
f:
	b2 = m.G1
	if b2 != 0 {
		goto aw
	}
	aI = 6
ax:
	O = aI
d:
	b3 = m.G1
	if b3 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = 1
	cd = m.G1
	if cd == aK {
		i = c
		j = e
		k = g
		l = H
		n = aK
		goto a
	}
	ag = aJ
	goto x
ac:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = by
	u = bC
	ay = bz
	az = bA
	aA = bB
	goto ad
e:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = af
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = w
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	aJ = 0
	goto g
ae:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	J = bJ
	goto af
ag:
	bL = m.G0
	aB = bL - 16
	m.G0 = aB
	aC = 0
	v = aC
	K = base.B2i32(h == aC)
	w = aB
	goto ah
ai:
	aD = bM
	goto aj
ak:
	m.StepsLeft = b - 1
	bO = Fn10727(m, h, u, w)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ad = v
		ae = K
		af = 0
		goto e
	}
	L = bO
	goto al
am:
	bR = base.B2i32(L == 0)
	if L == 0 {
		O = v
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	N = base.B2i32(bS != 10)
	aa = bR
	goto an
ao:
	if N != 0 {
		ac = N
		goto f
	}
	o = 0
	goto ap
aq:
	m.StepsLeft = b - 1
	bV = Fn10707(m, h, u, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bW = m.G1
	if bW == aF {
		ad = o
		ae = aa
		af = aF
		goto e
	}
	ab = bV
	goto ar
as:
	aG = bX
	goto at
au:
	m.StepsLeft = b - 1
	bZ = Fn10705(m, h, u)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		ad = o
		ae = ab
		af = 2
		goto e
	}
	aH = bZ
	goto av
aw:
	aI = ac
	goto ax
ay:
	m.G0 = w + 16
	aJ = O
	goto g
y:
	P = ag
	goto z
A:
	if P != 0 {
		B = c
		C = e
		D = g
		E = P
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, _consts[104]))
	p = cg
	goto B
C:
	ci = m.G1
	if ci == 2 {
		goto az
	}
	Q = p
	ah = g
aA:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	aM = 0
aC:
	if base.B2i32(cp == 0)|base.B2i32(aM == 0) != 0 {
		goto aD
	}
	aO = Q
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cJ = m.G1
	if cJ == 1 {
		i = c
		j = e
		k = g
		l = p
		n = 2
		goto a
	}
	d = aQ
	goto D
az:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	co = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Q = cn
	ah = co
	goto aA
aG:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ai
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ah
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	aQ = 0
	goto h
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aM = cw
	goto aC
aD:
	aN = 1
	ai = 0
	m.StepsLeft = b - 1
	cx = Fn10716(m, Q, ah, aN, ai, ai)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == aN {
		goto aG
	}
	aO = cx
	goto aE
aF:
	aQ = aO
	goto h
E:
	if d == 0 {
		B = c
		C = e
		D = d
		E = p
		goto b
	}
	if d&3 != 0 {
		B = c
		C = e
		D = d
		E = p
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.B2i32(aR&31 != 8)
	if aR&31 != 8 {
		B = c
		C = e
		D = d
		E = aS
		goto b
	}
	q = aS
	goto F
G:
	m.StepsLeft = b - 1
	cM = Fn5995(m, d, e, 6)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		i = c
		j = e
		k = d
		l = q
		n = 3
		goto a
	}
	y = cM
	goto H
I:
	if c == 0 {
		F = c
		T = y
		U = d
		V = q
		goto c
	}
	if c&3 != 0 {
		F = c
		T = y
		U = d
		V = q
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP&31 != 12 {
		F = c
		T = y
		U = d
		V = q
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	z = aT
	aj = aU
	A = aU
	goto J
K:
	R = aj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27862012 {
		aV = R
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if ak != 0 {
		R = ak
		goto aH
	}
	al = ak
	goto L
M:
	m.StepsLeft = b - 1
	Fn5081(m, A, 27862012)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = c
		j = z
		k = al
		l = A
		n = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	am = c + 20
	if z&1 != 0 {
		goto aI
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	aW = cV
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(aW)))
	S = cW
	an = am
	goto R
aI:
	aW = am
	goto aJ
S:
	ao = 0
	cY = m.G1
	if cY == 2 {
		goto aK
	}
	aq = S
	ar = ao
	as = ao
aL:
	c6 = m.G1
	if c6 == 2 {
		goto aM
	}
	at = ao
aN:
	dd = m.G1
	aX = 0
	if base.B2i32(dd == aX)|base.B2i32(at == aX) != 0 {
		goto aO
	}
	r = ar
aP:
	dg = m.G1
	if dg == 0 {
		goto aQ
	}
aR:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(at == 1) != 0 {
		goto aS
	}
	a0 = as
aT:
	dk = m.G1
	if dk == 0 {
		goto aU
	}
i:
	du = m.G1
	if du == 1 {
		i = S
		j = z
		k = an
		l = A
		n = 5
		goto a
	}
	goto T
aK:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = c3
	ar = c5
	as = c4
	goto aL
j:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	goto i
aM:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	at = dc
	goto aN
aO:
	aY = 1
	m.StepsLeft = b - 1
	de = Fn5619(m, aY, 16)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == aY {
		a1 = ar
		a2 = 0
		goto j
	}
	r = de
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 42949672960
	goto aR
aS:
	m.StepsLeft = b - 1
	di = Fn5619(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dj = m.G1
	if dj == aZ {
		a1 = r
		a2 = aZ
		goto j
	}
	a0 = di
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aq+264))) = r
	goto i
U:
	m.StepsLeft = b
	return
V:
	m.StepsLeft = b - 1
	Fn5082(m, F, 25217163)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = F
		j = T
		k = U
		l = V
		n = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aw, ax, ay, az, aA, t, aB, aC, aD, aE, aF, c, d, E, V int32
	var e, aG, aH, aI, aJ, aK, aL, aM, f, aN, p, aO, F, G, H, aP int32
	var W, aQ, X, aR, aS, aT, Y, q, aU, u, aV, Z, aa, K, g, h int32
	var aW, I, L, N, aX, ab, aY, aZ, ac, a0, ad, a1, ae, v, r, a2 int32
	var a3, a4, w, a5, af, a6, ag, a7, a8, a9, ba, bb, bc, bd, ah, be int32
	var bf, bg, bh, bi, bj, bk, ai, bl, bm, O, bn, aj, ak, bo, bp, bq int32
	var br, bs, bt, bu, al, bv, bw, bx, by, bz, bA, bB, x, J, P, Q int32
	var R, bC, bD, bE, S, am, bF, an, T, ao, ap, aq, ar, bG, s, y int32
	var z, A, B, bH, bI, bJ, U, as, at, au, av, bK, bL, bM, i, j int32
	var k, l, n, o, bN, bO, bP, bQ, bR, bS, C, bT, bU, bV int32
	D = 0
	aw = m.G1
	if aw == 2 {
		goto c
	}
	c = l0
	d = l1
	E = D
	V = D
	e = D
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	f = D
f:
	aN = m.G1
	if aN != 0 {
		goto g
	}
	p = base.B2i32(c == 0)
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	G = E
	H = p
j:
	aP = m.G1
	if H != 0 {
		goto k
	}
	W = 1
l:
	if W != 0 {
		goto m
	}
	q = G
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	u = base.B2i32(uint32(q) < 33554432)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	K = q
	g = u
	h = e
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	N = K
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	ac = N
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	v = c
	r = ac
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	w = d
B:
	a5 = m.G1
	if w != 0 {
		goto C
	}
	af = 1
D:
	if af == 0 {
		T = v
		ao = w
		ap = r
		aq = g
		ar = h
		goto E
	}
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	x = v
	J = w
	P = r
	Q = g
	R = h
I:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	S = J
K:
	if S != 0 {
		goto L
	}
	am = x
M:
	bF = m.G1
	if bF != 0 {
		goto N
	}
	an = am
O:
	T = an
	ao = S
	ap = P
	aq = Q
	ar = R
E:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	s = T
	y = ao
	z = ap
	A = aq
	B = ar
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	U = s
	as = y
	at = z
	au = A
	av = B
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aB
	d = aF
	E = aC
	V = aD
	e = aE
	goto d
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	f = aM
	goto f
g:
	p = V
	goto h
i:
	if p != 0 {
		s = c
		y = d
		z = E
		A = p
		B = e
		goto b
	}
	if c&3 != 0 {
		s = c
		y = d
		z = E
		A = p
		B = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		s = c
		y = d
		z = F
		A = p
		B = e
		goto b
	}
	G = F
	H = base.B2i32(F&16415 != 16389)
	goto j
k:
	W = aP
	goto l
m:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(f == X) != 0 {
		goto X
	}
Y:
	aS = m.G1
	if aS != 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aT
aa:
	q = Y
	goto n
X:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = c
		j = d
		k = G
		l = H
		n = e
		o = 0
		goto a
	}
	goto Y
Z:
	Y = G
	goto aa
o:
	u = H
	goto p
q:
	if u != 0 {
		x = c
		J = d
		P = q
		Q = u
		R = e
		goto I
	}
	if q&31 != 12 {
		U = c
		as = d
		at = q
		au = u
		av = e
		goto T
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	g = aa
	h = Z
	goto r
s:
	I = K
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27862268 {
		ac = I
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if L != 0 {
		I = L
		goto ab
	}
	N = L
	goto t
u:
	m.StepsLeft = b - 1
	Fn5081(m, g, 27862268)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aY = m.G1
	if aY == ab {
		i = c
		j = d
		k = N
		l = g
		n = h
		o = ab
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ad = c + 20
	if h&1 == 0 {
		goto ac
	}
	ae = ad
ad:
	v = 2
	r = ae
	goto z
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a1
	goto ad
A:
	m.StepsLeft = b - 1
	a3 = Fn9435(m, r, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = v
		j = d
		k = r
		l = g
		n = h
		o = 2
		goto a
	}
	w = a3
	goto B
C:
	af = a5
	goto D
F:
	ag = 0
	a7 = m.G1
	if a7 == 2 {
		goto ae
	}
	ah = ag
af:
	be = m.G1
	if be == 2 {
		goto ag
	}
	ai = ag
ah:
	bl = m.G1
	if bl == 0 {
		goto ai
	}
	O = ah
aj:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ai == aj) != 0 {
		goto ak
	}
al:
	bp = m.G1
	if bp == 0 {
		goto am
	}
an:
	bA = m.G1
	if bA == 1 {
		i = v
		j = w
		k = r
		l = g
		n = h
		o = 3
		goto a
	}
	goto G
ae:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto af
ao:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + al
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = O
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + al
	goto an
ag:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ai = bk
	goto ah
ai:
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	O = bm
	goto aj
ak:
	ak = 0
	m.StepsLeft = b - 1
	Fn5041(m, O, 25231205, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	bD = Fn9203(m, x, J)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = x
		j = J
		k = P
		l = Q
		n = R
		o = 4
		goto a
	}
	S = bD
	goto K
L:
	am = 2
	goto M
N:
	an = x
	goto O
P:
	m.StepsLeft = b
	return T
Q:
	m.StepsLeft = b - 1
	Fn5185(m, s)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		i = s
		j = y
		k = z
		l = A
		n = B
		o = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5082(m, U, 25185210)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = U
		j = as
		k = at
		l = au
		n = av
		o = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var t, c, x, y, aA, aB, aC, aD, aE, bU, bV, bW, bX, bY, bZ, b0 int32
	var z, b1, b2, aF, aG, aH, b3, b4, A, aI, aJ, aK, X, b5, B, k int32
	var l, u, n, Y, b6, aL, C, b7, aM, Z, b8, b9, ca, cb, cc, o int32
	var cd, ce, cf, cg, ch, ci, aa, D, E, F, aN, aO, cj, ck, cl, cm int32
	var cn, co, cp, ab, cq, cr, ac, aP, cs, ct, cu, G, H, ad, cv, aQ int32
	var aR, cw, cx, f, cy, cz, aS, I, J, ae, cA, aT, aU, aV, cB, aW int32
	var aX, aY, aZ, cC, a0, cD, cE, a1, a2, a3, a4, cF, cG, cH, cI, cJ int32
	var cK, p, cL, cM, cN, a5, cO, g, cP, q, af, cQ, cR, K, ag, cS int32
	var cT, a6, ah, cU, a7, cV, a8, L, cW, ai, cX, cY, cZ, c0, c1, r int32
	var c2, c3, c4, c5, c6, c7, aj, N, O, P, a9, ba, c8, c9, da, db int32
	var dc, dd, de, ak, df, dg, al, bb, dh, di, dj, Q, R, am, dk, bc int32
	var bd, dl, dm, h, dn, do, be, S, T, an, dp, bf, bg, bh, dq, bi int32
	var bj, bk, bl, dr, bm, ds, dt, bn, bo, bp, bq, du, dv, dw, dx, dy int32
	var dz, s, dA, dB, dC, br, bs, dD, v, dE, bt, U, bu, bv, dF, bw int32
	var dG, dH, dI, dJ, dK, ao, dL, dM, dN, i, V, bx, dO, dP, dQ, dR int32
	var dS, dT, dU, ap, dV, dW, aq, by, dX, dY, dZ, W, w, d0, bz, d1 int32
	var bA, d2, d3, ar, d4, as, bB, d5, at, d6, d7, bC, d8, bD, bE, bF int32
	var d9, ea, eb, ec, ed, ee, au, ef, eg, eh, ei, ej, av, aw, ax, ay int32
	var az, ek, el, em, en, eo, ep, e, eq, er, es int32
	_ = d7
	j = 0
	bG = m.G1
	if bG == 2 {
		goto m
	}
	t = l0
	c = l1
	x = l2
	y = l3
	aA = j
	aB = j
	aC = j
	aD = j
	aE = j
n:
	bU = m.G1
	if bU == 2 {
		goto o
	}
	z = j
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	B = y
	k = aA
	l = aB
	u = aC
	n = aD
	Y = aE
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	C = B
t:
	b7 = m.G1
	aM = 0
	if base.B2i32(b7 == aM)|base.B2i32(z == aM) != 0 {
		goto u
	}
	g = C
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	a7 = g
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	L = a7
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(z == 1) != 0 {
		goto A
	}
	v = L
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
D:
	bt = c
	U = v
	bu = k
	bv = l
E:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(z == 2) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
	t = bL
	c = bT
	x = bM
	y = bN
	aA = bO
	aB = bP
	aC = bQ
	aD = bR
	aE = bS
	goto n
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = az
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 36
	m.StepsLeft = b
	return 0
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	z = b0
	goto p
q:
	b2 = m.G0
	aF = b2 - 16
	m.G0 = aF
	aG = 0
	if y < aG {
		A = aG
		goto e
	}
	aH = y & 16777215
	b3 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b3 <= aH {
		A = 0
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aH<<4)+uint32(_consts[54])))
	A = b4
e:
	aI = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aJ = aI + c + 16
	aK = 24
	if uint32(aK) < uint32(aJ) {
		goto I
	}
	X = aK
J:
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.B2i32(base.B2i32(uint32(X) < 513) == 0)
	k = X
	l = b5
	u = aF
	n = aI
	Y = A
	goto r
I:
	X = aJ
	goto J
s:
	if B != 0 {
		a7 = B
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL
	C = aL
	goto t
u:
	Z = 0
	b8 = m.G1
	if b8 == 2 {
		goto K
	}
	aa = C
	D = l
	E = 5
	F = k
	aN = Z
	aO = Z
L:
	cj = m.G1
	if cj == 2 {
		goto M
	}
	ab = Z
N:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	G = aa
	H = aN
	ad = aO
P:
	cv = m.G1
	aQ = 0
	if base.B2i32(cv == aQ)|base.B2i32(ab == aQ) != 0 {
		goto Q
	}
	f = G
R:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if f&3 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I&31 != 26 {
		goto b
	}
	if I&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I & -131078
	aU = I
	aV = aS
T:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aW = aU
	aX = aV
	aY = base.B2i32(cB&64 == 0)
U:
	if aY != 0 {
		goto V
	}
	aZ = 1
W:
	if aZ != 0 {
		goto X
	}
Y:
	cE = m.G1
	if cE == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		av = c
		aw = C
		ax = k
		ay = l
		az = 0
		goto a
	}
	g = a5
	goto v
K:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aa = cd
	D = ci
	E = ce
	F = cf
	aN = cg
	aO = ch
	goto L
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a4
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	a5 = 0
	goto f
M:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ab = cp
	goto N
O:
	cr = m.G0
	ac = cr - 16
	m.G0 = ac
	aP = 12
	cs = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aP)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+328)))
	G = cu
	H = ac
	ad = ac + aP
	goto P
Q:
	aR = 1
	m.StepsLeft = b - 1
	cw = Fn5604(m, G, D, E, aR, F, ad)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aR {
		a1 = G
		a2 = E
		a3 = F
		a4 = 0
		goto g
	}
	f = cw
	goto R
S:
	aW = E
	aX = F
	aY = D
	goto U
b:
	J = int32(uint32(aS-12) >> 2)
	ae = 127
	cA = base.B2i32(uint32(J) < uint32(ae))
	if uint32(J) < uint32(ae) {
		goto aa
	}
	aT = ae
ab:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aT<<19 | 1610612736
	aU = cA
	aV = J
	goto T
aa:
	aT = J
	goto ab
V:
	aZ = cy
	goto W
X:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ab == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn5605(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cD = m.G1
	if cD == a0 {
		a1 = f
		a2 = aW
		a3 = aX
		a4 = a0
		goto g
	}
	goto ad
Z:
	m.G0 = H + 16
	a5 = f
	goto f
w:
	q = g + 16
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = af
	if c <= af {
		ag = k
		goto h
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cQ&32 != 0 {
		goto ae
	}
	K = q
af:
	if c == 0 {
		ag = K
		goto h
	}
	base.MemoryCopy(m, K, t, c)
	ag = K
h:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = c
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cS&32 != 0 {
		goto ag
	}
	a6 = q
ah:
	ah = a6 + c
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cU)
	if n < 2 {
		goto i
	}
	if n == 0 {
		goto i
	}
	base.MemoryFill(m, ah, int32(0), n)
i:
	m.StepsLeft = b - 1
	Fn5805(m, t, x+n)
	a = m.M
	b = m.StepsLeft
	bt = ah
	U = g
	bu = ag
	bv = q
	goto E
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	K = cR
	goto af
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = cT
	goto ah
y:
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a8
	L = a8
	goto z
A:
	ai = 0
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	aj = L
	N = l
	O = 8197
	P = 24
	a9 = ai
	ba = ai
aj:
	c8 = m.G1
	if c8 == 2 {
		goto ak
	}
	ak = ai
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	Q = aj
	R = a9
	am = ba
an:
	dk = m.G1
	bc = 0
	if base.B2i32(dk == bc)|base.B2i32(ak == bc) != 0 {
		goto ao
	}
	h = Q
ap:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if h&3 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S&31 != 26 {
		goto c
	}
	if S&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S & -131078
	bg = S
	bh = be
ar:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bi = bg
	bj = bh
	bk = base.B2i32(dq&64 == 0)
as:
	if bk != 0 {
		goto at
	}
	bl = 1
au:
	if bl != 0 {
		goto av
	}
aw:
	dt = m.G1
	if dt == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bs = 1
	dD = m.G1
	if dD == bs {
		av = c
		aw = L
		ax = k
		ay = l
		az = bs
		goto a
	}
	v = br
	goto B
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = c2
	N = c7
	O = c3
	P = c4
	a9 = c5
	ba = c6
	goto aj
k:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bq
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = am
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	br = 0
	goto j
ak:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ak = de
	goto al
am:
	dg = m.G0
	al = dg - 16
	m.G0 = al
	bb = 12
	dh = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+bb)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	Q = dj
	R = al
	am = al + bb
	goto an
ao:
	bd = 1
	m.StepsLeft = b - 1
	dl = Fn5604(m, Q, N, O, bd, P, am)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bd {
		bn = Q
		bo = O
		bp = P
		bq = 0
		goto k
	}
	h = dl
	goto ap
aq:
	bi = O
	bj = P
	bk = N
	goto as
c:
	T = int32(uint32(be-12) >> 2)
	an = 127
	dp = base.B2i32(uint32(T) < uint32(an))
	if uint32(T) < uint32(an) {
		goto ay
	}
	bf = an
az:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bf<<19 | 1610612736
	bg = dp
	bh = T
	goto ar
ay:
	bf = T
	goto az
at:
	bl = dn
	goto au
av:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ak == 1) != 0 {
		goto aA
	}
aB:
	goto aw
aA:
	m.StepsLeft = b - 1
	Fn5605(m, h)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ds = m.G1
	if ds == bm {
		bn = h
		bo = bi
		bp = bj
		bq = bm
		goto k
	}
	goto aB
ax:
	m.G0 = R + 16
	br = h
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = x
	*(*int32)(unsafe.Add(a, uint32(v+16))) = t
	*(*int32)(unsafe.Add(a, uint32(v+12))) = c
	goto D
F:
	bw = 0
	dG = m.G1
	if dG == 2 {
		goto aC
	}
	i = U
	V = Y
	bx = bw
aD:
	dO = m.G1
	if dO == 2 {
		goto aE
	}
	ap = bw
aF:
	dV = m.G1
	if dV == 0 {
		goto aG
	}
	W = V
	w = bx
aH:
	d0 = m.G1
	if w != 0 {
		goto aI
	}
	bz = 1
aJ:
	if bz != 0 {
		goto aK
	}
	as = w
aL:
	bB = 1
	d5 = m.G1
	if d5 != 0 {
		goto aM
	}
	at = W<<(uint(bB)%32) | bB
aN:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ap == 1) != 0 {
		goto aO
	}
d:
	ei = m.G1
	if ei == 1 {
		av = bt
		aw = U
		ax = bu
		ay = bv
		az = 2
		goto a
	}
	goto G
aC:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	i = dL
	V = dN
	bx = dM
	goto aD
l:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bF
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(au))) = i
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bE
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	goto d
aE:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ap = dU
	goto aF
aG:
	if V == 0 {
		goto aP
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V+68)))
	aq = dW & 16777215
	if 126 < uint32(aq) {
		goto aQ
	}
	by = aq
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dX&-532676609 | by<<22
	goto d
aQ:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dY | 532676608
	dZ = *(*int32)(unsafe.Add(a, _consts[105]))
	W = aq
	w = dZ
	goto aH
aP:
	by = 0
	goto aR
aI:
	bz = d0
	goto aJ
aK:
	d1 = m.G1
	bA = 0
	if base.B2i32(d1 == bA)|base.B2i32(ap == bA) != 0 {
		goto aS
	}
	ar = w
aT:
	d4 = m.G1
	if d4 == 0 {
		goto aU
	}
aV:
	as = ar
	goto aL
aS:
	m.StepsLeft = b - 1
	d2 = Fn9951(m, 25251929, 8)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bD = W
		bE = w
		bF = 0
		goto l
	}
	ar = d2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[105])) = ar
	goto aV
aM:
	at = W
	goto aN
aO:
	m.StepsLeft = b - 1
	d7 = Fn10666(m, i, as, at)
	a = m.M
	b = m.StepsLeft
	bC = 1
	d8 = m.G1
	if d8 == bC {
		bD = at
		bE = as
		bF = bC
		goto l
	}
	goto d
H:
	m.G0 = u + 16
	m.StepsLeft = b
	return U
}
func Fn9568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, c, k int32
	var P, u, v, Q, G, aB, aC, aD, aE, aF, aG, aH, h, aI, R, S int32
	var H, i, aJ, T, aK, aL, I, aM, w, aN, aO, aP, aQ, U, V, x int32
	var y, aR, W, aS, aT, X, aU, Y, z, aV, Z, aa, aW, aX, J, ab int32
	var e, ac, aY, ad, ae, aZ, K, af, a0, A, l, n, a1, B, a2, a3 int32
	var a4, j, a5, a6, ag, a7, ah, ai, C, D, aj, ak, a8, a9, ba, al int32
	var E, bb, am, an, bc, bd, L, be, N, F, O, bf, bg, bh, ao, o int32
	var bi, p, q, r, s, t, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	g = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	c = l0
	k = l1
	P = g
	u = g
	v = g
	Q = g
	G = g
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	h = g
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	H = P
	i = Q
j:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(h == T) != 0 {
		goto k
	}
	I = H
l:
	aM = m.G1
	if aM != 0 {
		goto m
	}
	w = base.B2i32(I == 0)
n:
	aN = m.G1
	if w|aN == 0 {
		goto o
	}
	aP = m.G1
	if aP == 0 {
		goto p
	}
	x = k
	y = w
q:
	aR = m.G1
	if y != 0 {
		goto r
	}
	W = 1
s:
	if W != 0 {
		goto t
	}
	z = x
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	ab = z
w:
	e = ab
	ac = y
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	A = ac
	l = u
	n = v
z:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
	B = A
B:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	j = l
D:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 0 {
		o = j
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = 127
	ai = int32(uint32(a7)>>22) & ah
	C = ai
	D = ag
	aj = base.B2i32(ai != ah)
F:
	if aj != 0 {
		goto G
	}
	ak = 1
H:
	if ak != 0 {
		goto I
	}
	E = C
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	N = E
	F = j
	O = D
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	ao = F
N:
	o = ao
b:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = au
	k = aA
	P = av
	u = aw
	v = ax
	Q = ay
	G = az
	goto f
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = aH
	goto h
i:
	R = m.G0
	S = R - 16
	m.G0 = S
	H = R
	i = S
	goto j
k:
	m.StepsLeft = b - 1
	aK = Fn9569(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		p = k
		q = H
		r = u
		s = v
		t = 0
		goto a
	}
	I = aK
	goto l
m:
	w = I
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = aO
	goto b
p:
	if k != 0 {
		e = k
		ac = w
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = 127
	V = int32(uint32(aQ)>>22) & U
	x = V
	y = base.B2i32(V != U)
	goto q
r:
	W = aR
	goto s
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	Y = x
Q:
	z = Y
	goto u
P:
	m.StepsLeft = b - 1
	aT = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aU = m.G1
	if aU == X {
		p = x
		q = y
		r = u
		s = v
		t = X
		goto a
	}
	Y = aT
	goto Q
v:
	Z = 0
	if z < Z {
		J = Z
		goto c
	}
	aa = z & 16777215
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	if aW <= aa {
		J = 0
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[54])))
	J = aX
c:
	ab = J
	goto w
y:
	ad = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&8192 != 0 {
		goto R
	}
	K = ad
S:
	af = ae & 3145728
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = af
	l = K
	n = K + a0
	goto z
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	K = aZ
	goto S
A:
	if A != 0 {
		N = A
		F = l
		O = n
		goto L
	}
	B = i + 12
	goto B
C:
	m.StepsLeft = b - 1
	a3 = Fn9567(m, l, n, e, B)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		p = e
		q = B
		r = l
		s = n
		t = 2
		goto a
	}
	j = a3
	goto D
E:
	C = B
	D = n
	aj = G
	goto F
G:
	ak = a5
	goto H
I:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	al = C
U:
	E = al
	goto J
T:
	m.StepsLeft = b - 1
	a9 = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		p = e
		q = C
		r = j
		s = D
		t = 3
		goto a
	}
	al = a9
	goto U
K:
	am = 0
	if E < am {
		L = am
		goto d
	}
	an = E & 16777215
	bc = *(*int32)(unsafe.Add(a, _consts[52]))
	if bc <= an {
		L = 0
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[54])))
	L = bd
d:
	if L != e {
		o = j
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D | be&-3145729
	o = j
	goto b
M:
	m.StepsLeft = b - 1
	bg = Fn9566(m, F, O, e, N)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		p = e
		q = N
		r = F
		s = O
		t = 4
		goto a
	}
	ao = bg
	goto N
O:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn9640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aA, aB, aC, aD, aE, o, aF, aG, aH, aI, d, g, i, N, aJ int32
	var aK, aL, aM, aN, aO, aP, j, aQ, f, O, aR, F, P, G, Q, H int32
	var R, S, p, q, aS, T, aT, aU, c, aV, aW, U, V, r, h, aX int32
	var W, aY, aZ, X, a0, k, a1, Y, a2, a3, a4, a5, a6, Z, a7, a8 int32
	var e, s, a9, ba, bb, bc, bd, be, bf, l, bg, I, bh, bi, aa, ab int32
	var ac, J, bj, ad, bk, bl, bm, ae, bn, bo, bp, bq, br, bs, bt, t int32
	var bu, bv, bw, bx, by, bz, af, bA, bB, bC, bD, bE, K, bF, bG, ag int32
	var ah, ai, aj, ak, al, bH, bI, bJ, u, v, bK, bL, am, an, w, ao int32
	var ap, bM, bN, bO, aq, x, bP, ar, as, bQ, bR, y, bS, bT, at, au int32
	var bU, L, bV, bW, av, aw, ax, ay, az, bX, n, bY, z, A, B, C int32
	var bZ, b0, b1, b2, b3, b4, D, b5, b6, b7 int32
	_ = bm
	E = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	d = l0
	g = l1
	i = l2
	N = E
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	j = E
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	f = N
	O = E
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	p = g
	q = i
n:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(j == T) != 0 {
		goto o
	}
	c = f
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	r = p
	h = q
r:
	aX = m.G1
	if h != 0 {
		goto s
	}
	W = 1
t:
	if W != 0 {
		goto u
	}
	K = r
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	ai = K
	aj = h
x:
	ak = ai
	al = aj
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	u = ak
	v = al
A:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto B
	}
	if v != 0 {
		L = u
		goto C
	}
	am = 127
	an = int32(uint32(u)>>22) & am
	w = an
	ao = base.B2i32(an != am)
D:
	if ao != 0 {
		goto E
	}
	ap = 1
F:
	if ap != 0 {
		goto G
	}
	x = w
H:
	bP = m.G1
	if bP == 0 {
		goto I
	}
	L = x
C:
	bV = m.G1
	if bV != 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bW & -3145729
	aw = 1048576
	if L&3145728 == aw {
		goto K
	}
	ax = av
L:
	ay = ax
M:
	az = ay
N:
	bX = m.G1
	if bX == 0 {
		goto O
	}
P:
	n = c
a:
	bY = m.G1
	if bY == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aF
	g = aG
	i = aH
	N = aI
	goto h
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = C
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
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
	f = 2
	O = base.B2i32(i < 0)
	goto l
m:
	if O != 0 {
		n = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if F < g {
		n = f
		goto a
	}
	if g < 0 {
		goto R
	}
	G = g
S:
	Q = F - G
	if i < Q {
		goto T
	}
	H = Q
U:
	if H <= 0 {
		goto V
	}
	S = H
W:
	p = G
	q = S
	goto n
R:
	P = g + F
	if P < 0 {
		n = f
		goto a
	}
	G = P
	goto S
T:
	H = i
	goto U
V:
	R = 0
	if l3 == R {
		n = f
		goto a
	}
	S = R
	goto W
o:
	m.StepsLeft = b - 1
	aT = Fn9596(m, d, p, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = p
		A = q
		B = f
		C = 0
		goto b
	}
	c = aT
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	U = 127
	V = int32(uint32(aW)>>22) & U
	r = V
	h = base.B2i32(V != U)
	goto r
s:
	W = aX
	goto t
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 1) != 0 {
		goto X
	}
	k = r
Y:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 2) != 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		ak = k
		al = h
		goto y
	}
	K = k
	goto v
X:
	m.StepsLeft = b - 1
	aZ = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a0 = m.G1
	if a0 == X {
		z = r
		A = h
		B = c
		C = X
		goto b
	}
	k = aZ
	goto Y
Z:
	Y = 0
	a2 = m.G1
	if a2 == 2 {
		goto ab
	}
	e = c
	s = k
ac:
	a9 = m.G1
	if a9 == 2 {
		goto ad
	}
	l = Y
ae:
	bg = m.G1
	if bg != 0 {
		goto af
	}
	I = base.B2i32(e == 0)
ag:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto ah
	}
	if I != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&2048 != 0 {
		goto d
	}
	ab = base.B2i32(aa&16415 != 16389)
ai:
	if ab != 0 {
		goto aj
	}
	ac = 1
ak:
	J = 0
	bj = m.G1
	if base.B2i32(bj == J)|base.B2i32(l == J) != 0 {
		goto al
	}
	ad = J
am:
	if ad != 0 {
		goto an
	}
ao:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto ap
	}
aq:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 2) != 0 {
		goto ar
	}
as:
	bq = m.G1
	if bq == 0 {
		goto e
	}
d:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 3) != 0 {
		goto at
	}
au:
	bt = m.G1
	if bt == 0 {
		goto av
	}
e:
	bD = m.G1
	if bD == 1 {
		z = k
		A = h
		B = c
		C = 2
		goto b
	}
	goto aa
ab:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = a7
	s = a8
	goto ac
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = t
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = s
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	goto e
ad:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	l = bf
	goto ae
af:
	I = Y
	goto ag
ah:
	ab = I
	goto ai
aj:
	ac = bh
	goto ak
al:
	ad = ac
	goto am
an:
	m.StepsLeft = b - 1
	Fn9522(m, e)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		t = 0
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	bm = Fn4590(m, s)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bn = m.G1
	if bn == ae {
		t = ae
		goto c
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4597(m, e, s)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = 2
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5185(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		t = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bG & -532676609
	ah = ag | K<<22
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = ah
	aj = ag
	goto x
z:
	bI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bJ
	v = bI
	goto A
B:
	w = u
	ao = v
	goto D
E:
	ap = bK
	goto F
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 3) != 0 {
		goto aw
	}
	aq = w
ax:
	x = aq
	goto H
aw:
	m.StepsLeft = b - 1
	bN = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		z = w
		A = v
		B = c
		C = 3
		goto b
	}
	aq = bN
	goto ax
I:
	ar = 0
	if x < ar {
		y = ar
		goto f
	}
	as = x & 16777215
	bQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if bQ <= as {
		y = 0
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(as<<4)+uint32(_consts[54])))
	y = bR
f:
	bS = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if bS == 1 {
		goto ay
	}
	au = 2097152
az:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	az = au | bU&-3145729
	goto N
ay:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y+71))))
	if bT&1 != 0 {
		goto aA
	}
	at = 1048576
aB:
	au = at
	goto az
aA:
	at = 2097152
	goto aB
J:
	ay = L
	goto M
K:
	ax = av | aw
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto P
Q:
	m.StepsLeft = b
	return n
}
func Fn9766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a8, a9, ba, bb, bc, x, bd, be, bf, bg, c, g, an, ao, bh int32
	var bi, bj, bk, bl, bm, bn, h, bo, ap, e, y, bp, z, bq, aq, ar int32
	var as, P, Q, br, at, bs, k, l, bt, bu, bv, bw, bx, by, bz, bA int32
	var r, bB, bC, bD, bE, bF, bG, bH, au, bI, bJ, bK, R, bL, av, aw int32
	var bM, bN, bO, bP, bQ, bR, bS, ax, bT, bU, bV, bW, bX, ay, bY, bZ int32
	var az, b0, b1, b2, b3, b4, b5, b6, i, b7, b8, b9, ca, cb, cc, cd int32
	var S, ce, T, cf, cg, aA, aB, aC, U, ch, aD, ci, cj, ck, aE, cl int32
	var cm, aF, cn, co, cp, cq, cr, aG, cs, ct, cu, cv, cw, cx, V, W int32
	var cy, cz, cA, s, cB, aH, cC, A, B, cD, t, cE, cF, cG, cH, cI int32
	var u, cJ, cK, cL, cM, cN, d, aI, aJ, X, Y, cO, cP, cQ, cR, cS int32
	var cT, cU, C, cV, aK, D, E, cW, aL, cX, aM, cY, cZ, f, c0, F int32
	var Z, G, H, c1, aN, aO, I, J, c2, aP, c3, c4, aQ, c5, aR, aa int32
	var c6, c7, aS, c8, aT, aU, ab, ac, c9, da, db, dc, aV, j, dd, aW int32
	var ad, ae, af, ag, ah, de, df, dg, dh, di, dj, v, dk, dl, dm, dn int32
	var do, aX, aY, ai, dp, aZ, w, aj, K, dq, dr, ds, a0, a1, L, a2 int32
	var a3, dt, du, dv, a4, ak, dw, a5, a6, dx, dy, al, am, dz, dA, a7 int32
	var n, o, p, q, dB, dC, dD, dE, dF, dG, N, dH, dI, dJ int32
	O = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	c = l0
	g = l1
	an = O
	ao = O
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	h = O
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	e = an
	y = ao
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	z = y
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	P = e
	Q = z
u:
	br = m.G1
	at = 0
	if base.B2i32(br == at)|base.B2i32(h == at) != 0 {
		goto v
	}
w:
	k = P
	l = Q
e:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	V = k
	W = l
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	s = g
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	A = V
	B = W
F:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	w = s
	aj = A
	K = B
J:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto K
	}
	if K == 0 {
		goto L
	}
	a0 = 127
	a1 = int32(uint32(aj)>>22) & a0
	L = a1
	a2 = base.B2i32(a1 != a0)
M:
	if a2 != 0 {
		goto N
	}
	a3 = 1
O:
	if a3 != 0 {
		goto P
	}
	ak = L
Q:
	dw = m.G1
	if dw == 0 {
		goto R
	}
c:
	dA = m.G1
	if dA == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bd
	g = bg
	an = bf
	ao = be
	goto m
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = q
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = o
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	m.StepsLeft = b
	return 0
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = bn
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	e = ap
	y = base.B2i32(ap&542720 == 0)
	goto q
r:
	if y != 0 {
		V = e
		W = y
		goto B
	}
	z = base.B2i32(c == 0)
	goto s
t:
	if z != 0 {
		k = e
		l = z
		goto e
	}
	aq = c & 3
	if aq != 0 {
		k = e
		l = aq
		goto e
	}
	ar = base.B2i32(e&16415 != 16389)
	if e&16415 != 16389 {
		k = e
		l = ar
		goto e
	}
	as = e & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	P = as
	Q = ar
	goto u
v:
	m.StepsLeft = b - 1
	Fn5187(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = g
		o = P
		p = Q
		q = 0
		goto a
	}
	goto w
x:
	bu = m.G1
	if bu == 2 {
		goto T
	}
	r = c
U:
	bB = m.G1
	if bB == 2 {
		goto V
	}
	au = 0
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	R = r
Y:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(au == av) != 0 {
		goto Z
	}
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
d:
	ay = 1
	bY = m.G1
	if bY == ay {
		n = g
		o = k
		p = l
		q = ay
		goto a
	}
	goto y
T:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	r = bA
	goto U
ac:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ax
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = R
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ax
	goto d
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	au = bH
	goto W
X:
	if r == 0 {
		goto d
	}
	if r&3 != 0 {
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if bJ&8 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bK
	goto Y
Z:
	aw = 0
	m.StepsLeft = b - 1
	Fn5041(m, R, 25291315, aw)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ac
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = 0
	b0 = m.G1
	if b0 == 2 {
		goto ad
	}
	i = c
ae:
	b7 = m.G1
	if b7 == 2 {
		goto af
	}
	S = az
ag:
	ce = m.G1
	if ce != 0 {
		goto ah
	}
	T = base.B2i32(i == 0)
ai:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto aj
	}
	if T != 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA&2048 != 0 {
		goto f
	}
	aB = base.B2i32(aA&16415 != 16389)
ak:
	if aB != 0 {
		goto al
	}
	aC = 1
am:
	U = 0
	ch = m.G1
	if base.B2i32(ch == U)|base.B2i32(S == U) != 0 {
		goto an
	}
	aD = U
ao:
	if aD != 0 {
		goto ap
	}
aq:
	cj = m.G1
	if cj == 0 {
		goto h
	}
f:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(S == 1) != 0 {
		goto ar
	}
as:
	cm = m.G1
	if cm == 0 {
		goto at
	}
h:
	cx = m.G1
	if cx == 1 {
		n = g
		o = k
		p = l
		q = 2
		goto a
	}
	goto A
ad:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto ae
i:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aF
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aG
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = i
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aG
	goto h
af:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	S = cd
	goto ag
ah:
	T = az
	goto ai
aj:
	aB = T
	goto ak
al:
	aC = cf
	goto am
an:
	aD = aC
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9522(m, i)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aF = 0
		goto i
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5185(m, i)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cl = m.G1
	if cl == aE {
		aF = aE
		goto i
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	cz = Fn9842(m, c, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		n = g
		o = V
		p = W
		q = 3
		goto a
	}
	s = cz
	goto D
E:
	if s != 0 {
		aH = c + 12
		cC = *(*int32)(unsafe.Add(a, uint32(aH)))
		A = aH
		B = cC
		goto F
	}
	m.StepsLeft = b
	return 2
G:
	t = 0
	cE = m.G1
	if cE == 2 {
		goto au
	}
	d = c
	aI = t
	aJ = t
	X = t
	Y = t
av:
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	C = t
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	D = aI
	E = aJ
az:
	cW = m.G1
	if E != 0 {
		goto aA
	}
	aL = 1
aB:
	if aL == 0 {
		j = D
		goto b
	}
	cX = m.G1
	aM = 0
	if base.B2i32(cX == aM)|base.B2i32(C == aM) != 0 {
		goto aC
	}
aD:
	cZ = m.G1
	if cZ == 0 {
		goto aE
	}
	F = D
	Z = E
	G = X
	H = Y
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	I = F
	J = Z
aH:
	c2 = m.G1
	if J != 0 {
		goto aI
	}
	aP = 1
aJ:
	if aP != 0 {
		goto aK
	}
	aa = I
aL:
	c6 = m.G1
	if c6 == 0 {
		goto aM
	}
	aT = aa
	aU = J
aN:
	ab = aT
	ac = aU
aO:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(C == 2) != 0 {
		goto aP
	}
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
	aV = ab
aS:
	j = aV
b:
	dd = m.G1
	aW = 3145728
	if base.B2i32(dd == 0)&base.B2i32(j&aW == aW) != 0 {
		goto aT
	}
j:
	dn = m.G1
	if dn == 1 {
		n = s
		o = A
		p = B
		q = 4
		goto a
	}
	goto H
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cJ
	aI = cN
	aJ = cK
	X = cL
	Y = cM
	goto av
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ah
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ag
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	goto j
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	C = cU
	goto ax
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aK
	E = base.B2i32(aK&1074288640 == 0)
	goto az
aA:
	aL = cW
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9484(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ad = D
		ae = E
		af = X
		ag = Y
		ah = 0
		goto g
	}
	goto aD
aE:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		j = f
		goto b
	}
	if d == 0 {
		j = f
		goto b
	}
	if d&3 != 0 {
		j = f
		goto b
	}
	if f&1073745920 == 0 {
		j = f
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	F = f
	Z = 1
	G = c0
	H = base.B2i32(uint32(f&532676608) < 12582912)
	goto aF
aG:
	if H != 0 {
		ab = F
		ac = Z
		goto aO
	}
	aN = 127
	aO = int32(uint32(F)>>22) & aN
	I = aO
	J = base.B2i32(aO != aN)
	goto aH
aI:
	aP = c2
	goto aJ
aK:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(C == 1) != 0 {
		goto aU
	}
	aR = I
aV:
	aa = aR
	goto aL
aU:
	m.StepsLeft = b - 1
	c4 = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c5 = m.G1
	if c5 == aQ {
		ad = I
		ae = J
		af = G
		ag = H
		ah = aQ
		goto g
	}
	aR = c4
	goto aV
aM:
	m.StepsLeft = b - 1
	c7 = Fn4573(m, aa)
	a = m.M
	b = m.StepsLeft
	aS = c7 + 12
	c8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = aS
	aU = c8
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn9468(m, d, G, 0, ac)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ad = ab
		ae = ac
		af = G
		ag = H
		ah = 2
		goto g
	}
	goto aQ
aR:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = dc
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = j & -3145729
	goto j
I:
	aX = B - s
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	aY = c + 16
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&8192 != 0 {
		goto aW
	}
	aZ = aY
aX:
	w = aZ + aX
	aj = ai
	K = base.B2i32(12582911 < uint32(ai&532676608))
	goto J
aW:
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = dp
	goto aX
K:
	L = aj
	a2 = K
	goto M
L:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ds)
	goto c
N:
	a3 = dq
	goto O
P:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 5) != 0 {
		goto aY
	}
	a4 = L
aZ:
	ak = a4
	goto Q
aY:
	m.StepsLeft = b - 1
	du = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		n = w
		o = L
		p = K
		q = 5
		goto a
	}
	a4 = du
	goto aZ
R:
	a5 = 0
	if ak < a5 {
		al = a5
		goto k
	}
	a6 = ak & 16777215
	dx = *(*int32)(unsafe.Add(a, _consts[52]))
	if dx <= a6 {
		al = 0
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[54])))
	al = dy
k:
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(dz)
	if am < 2 {
		goto c
	}
	if am == 0 {
		goto c
	}
	base.MemoryFill(m, w, int32(0), am)
	goto c
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&3145728 != 1048576 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return c
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 & -3145729
	goto a1
}
func Fn9852(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, b, U, V, B int32
	var C, aP, aQ, aR, aS, aT, aU, aV, l, aW, W, d, n, aX, g, o int32
	var p, aY, aZ, X, a0, h, Y, D, i, a1, Z, aa, E, q, a2, ab int32
	var F, a3, ac, a4, a5, r, a6, ad, ae, a7, a8, G, af, a9, ag, ah int32
	var ai, s, ba, aj, t, H, I, bb, bc, ak, bd, be, al, am, u, v int32
	var w, bf, an, bg, bh, ao, bi, ap, j, bj, aq, x, J, y, K, bk int32
	var bl, L, bm, ar, as, z, A, at, au, bn, bo, bp, av, N, bq, aw int32
	var ax, ay, O, br, az, aA, aB, aC, aD, bs, P, Q, R, S, T, bt int32
	var bu, bv, bw, bx, by, k, bz, bA, bB int32
	var aE int64
	e = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	b = l0
	U = e
	V = e
	B = e
	C = e
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	l = e
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	d = U
	n = V
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	g = n
	o = B
	p = C
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	h = g
	Y = e
	D = o
	i = p
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	E = d
	q = D
o:
	a2 = m.G1
	if q != 0 {
		goto p
	}
	ab = 1
q:
	F = 0
	a3 = m.G1
	if base.B2i32(a3 == F)|base.B2i32(l == F) != 0 {
		goto r
	}
	ac = F
s:
	if ac != 0 {
		goto t
	}
	r = E
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	ag = r
	ah = q
w:
	ai = ag
	s = ah
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	aj = ai
	t = h
	H = s
	I = i
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	u = aj
	v = t
	w = H
B:
	bf = m.G1
	if w != 0 {
		goto C
	}
	an = 1
D:
	if an != 0 {
		goto E
	}
	j = u
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	x = j
	J = v
	y = w
	K = I
b:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L < 0 {
		aD = L
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 127
	as = int32(uint32(bm)>>22) & ar
	z = L
	A = as
	at = base.B2i32(as != ar)
J:
	if at != 0 {
		goto K
	}
	au = 1
L:
	if au != 0 {
		goto M
	}
	N = A
N:
	bq = m.G1
	if bq != 0 {
		goto O
	}
	aw = N*1520566272 | int32(uint32(N*-862048943)>>15) ^ z
	ax = int32(uint32(aw*461845907)>>21) | aw*967612416
P:
	ay = z
	O = ax
Q:
	br = m.G1
	if br == 0 {
		goto R
	}
	aC = ay
S:
	aD = aC
I:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = aK
	U = aL
	V = aM
	B = aN
	C = aO
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = T
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = c
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	d = W
	n = base.B2i32(0 <= W)
	goto i
j:
	if n != 0 {
		g = b + 16
		o = d & 8192
		p = base.B2i32(d&65536 == 0)
		goto k
	}
	x = b + 20
	J = n
	y = B
	K = C
	goto b
l:
	if p != 0 {
		aj = d
		t = g
		H = o
		I = p
		goto z
	}
	if o != 0 {
		goto U
	}
	X = g
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	h = X
	Y = base.B2i32(uint32(d&532676608) < 12582912)
	D = 1
	i = a0
	goto m
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	X = aZ
	goto V
n:
	if Y != 0 {
		ai = d
		s = D
		goto x
	}
	Z = 127
	aa = int32(uint32(d)>>22) & Z
	E = aa
	q = base.B2i32(aa != Z)
	goto o
p:
	ab = a2
	goto q
r:
	ac = ab
	goto s
t:
	m.StepsLeft = c - 1
	a4 = Fn4566(m, b)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		P = E
		Q = h
		R = q
		S = i
		T = 0
		goto a
	}
	r = a4
	goto u
v:
	ad = 0
	if r < ad {
		G = ad
		goto c
	}
	ae = r & 16777215
	a7 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a7 <= ae {
		G = 0
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae<<4)+uint32(_consts[54])))
	G = a8
c:
	af = G + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	ah = a9
	goto w
y:
	x = s + (h + i)
	J = h
	y = s
	K = i
	goto b
A:
	if H != 0 {
		goto W
	}
	ak = t
X:
	bd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c - 1
	aE = Fn8515(m, 28506904, ak, bd)
	a = m.M
	c = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	al = 127
	am = int32(uint32(be)>>22) & al
	u = am
	v = base.I32_wrap_i64(int64(uint64(aE)>>32)^aE) & 2147483647
	w = base.B2i32(am != al)
	goto B
W:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = bc
	goto X
C:
	an = bf
	goto D
E:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 1) != 0 {
		goto Y
	}
	ap = u
Z:
	j = ap
	goto F
Y:
	m.StepsLeft = c - 1
	bh = Fn4566(m, b)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bi = m.G1
	if bi == ao {
		P = u
		Q = v
		R = w
		S = I
		T = ao
		goto a
	}
	ap = bh
	goto Z
G:
	aq = j*1520566272 | int32(uint32(j*-862048943)>>15) ^ v
	ay = j
	O = int32(uint32(aq*461845907)>>21) | aq*967612416
	goto Q
H:
	z = x
	A = J
	at = y
	goto J
K:
	au = bk
	goto L
M:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 2) != 0 {
		goto aa
	}
	av = A
ab:
	N = av
	goto N
aa:
	m.StepsLeft = c - 1
	bo = Fn4566(m, b)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = z
		Q = A
		R = y
		S = K
		T = 2
		goto a
	}
	av = bo
	goto ab
O:
	ax = b
	goto P
R:
	az = 16
	aA = (int32(uint32(O)>>(uint(az)%32)) ^ O) * -2048144789
	aB = (int32(uint32(aA)>>13) ^ aA) * -1028477387
	aC = int32(uint32(aB)>>(uint(az)%32)) ^ aB | -2147483648
	goto S
T:
	m.StepsLeft = c
	return aD
}
func Fn9892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var c, e, Z, p, q, r, h, i, j, aO, aP, aQ, aR, aS, aT, aU int32
	var s, aV, aW, n, aa, aX, ab, aY, aZ, ac, a0, t, u, a1, v, C int32
	var a2, ad, ae, a3, o, af, ag, ah, ai, aj, ak, w, x, y, al, am int32
	var k, z, a4, a5, a6, an, D, a7, a8, ao, l, A, a9, E, F, ba int32
	var ap, bb, B, bc, aq, G, ar, as, H, I, J, K, L, N, O, bd int32
	var at, au, av, aw, ax, ay, az, be, bf, P, bg, bh, bi, Q, R, S int32
	var T, U, V, W, X, Y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	g = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	e = l1
	Z = g
	p = g
	q = g
	r = g
	h = g
	i = g
	j = g
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	s = g
g:
	aV = m.G1
	aW = m.G1
	if aW != 0 {
		goto h
	}
	n = base.B2i32(c == e)
i:
	if n != 0 {
		goto j
	}
	aa = 1
k:
	if aa == 0 {
		H = n
		I = p
		J = q
		K = r
		L = h
		N = i
		O = j
		goto b
	}
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(s == ab) != 0 {
		goto l
	}
	ac = n
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	ah = ac
	ai = p
	aj = q
	ak = r
	w = h
	x = i
	y = j
o:
	al = ah
	am = ai
	k = aj
	z = ak
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	l = al
	A = am
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	F = A
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	B = F
c:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	ar = k
	as = z
x:
	H = l
	I = B
	J = ar
	K = as
	L = w
	N = x
	O = y
b:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	at = H
	au = I
	av = J
	aw = K
	ax = L
	ay = N
	az = O
z:
	be = m.G1
	if be == 0 {
		goto A
	}
	P = c
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aF
	e = aN
	Z = aG
	p = aH
	q = aI
	r = aJ
	h = aK
	i = aL
	j = aM
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 36
	m.StepsLeft = b
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	s = aU
	goto g
h:
	n = Z
	goto i
j:
	aa = aV
	goto k
l:
	m.StepsLeft = b - 1
	aY = Fn7598(m, c, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = c
		R = n
		S = p
		T = q
		U = r
		V = h
		W = i
		X = j
		Y = 0
		goto a
	}
	ac = aY
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t & 1040384
	if u != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = a1
G:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&1040384 != 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = a2
I:
	if ad != v {
		at = t
		au = C
		av = v
		aw = u
		ax = h
		ay = i
		az = j
		goto z
	}
	ae = base.B2i32(u == 0)
	if u == 0 {
		goto J
	}
	o = int32(uint32(t)>>13) & 127
K:
	af = base.B2i32(o <= 0)
	if o <= 0 {
		H = af
		I = ae
		J = v
		K = o
		L = h
		N = i
		O = j
		goto b
	}
	ag = 16
	ah = af
	ai = ae
	aj = 0
	ak = o
	w = c + ag
	x = e + ag
	y = e + 20
	goto o
F:
	v = int32(uint32(t)>>13) & 127
	goto G
H:
	ad = int32(uint32(C)>>13) & 127
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = a3
	goto K
q:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if a5&4064 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a6
M:
	D = *(*int32)(unsafe.Add(a, uint32(an+k)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if a7&4064 != 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = a8
O:
	*(*int32)(unsafe.Add(a, uint32(ao+k))) = D
	l = D
	A = base.B2i32(D == 0)
	goto r
L:
	an = x
	goto M
N:
	ao = w
	goto O
s:
	if A != 0 {
		B = A
		goto c
	}
	E = l & 3
	if E != 0 {
		B = E
		goto c
	}
	F = E
	goto t
u:
	m.StepsLeft = b - 1
	Fn5611(m, c, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bb = m.G1
	if bb == ap {
		Q = c
		R = l
		S = F
		T = k
		U = z
		V = w
		W = x
		X = y
		Y = ap
		goto a
	}
	goto v
w:
	aq = k + 4
	G = z - 1
	if G != 0 {
		al = l
		am = B
		k = aq
		z = G
		goto p
	}
	ar = aq
	as = G
	goto x
y:
	m.StepsLeft = b
	return c
A:
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	P = bf
	goto B
C:
	m.StepsLeft = b - 1
	Fn5041(m, P, 25247561, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = P
		R = at
		S = au
		T = av
		U = aw
		V = ax
		W = ay
		X = az
		Y = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bj, bk, bl, bm, bn, d, bo, bp, bq, br, bs, bt, bu, E, F int32
	var e, q, r, G, s, bv, bw, bx, by, bz, bA, bB, j, bC, bD, aD int32
	var Y, aE, bE, bF, H, bG, bH, Z, aF, bI, aG, bJ, bK, I, aH, aI int32
	var bL, aJ, J, aa, bM, aK, K, bN, bO, bP, bQ, bR, k, bS, bT, bU int32
	var bV, bW, bX, L, ab, ac, ad, ae, aL, bY, bZ, b0, b1, b2, b3, b4 int32
	var aM, b5, b6, af, b7, aN, b8, b9, aO, ca, cb, cc, cd, ce, cf, cg int32
	var l, ch, ci, cj, aP, ck, ag, cl, aQ, ah, ai, cm, aj, c, cn, n int32
	var co, cp, cq, cr, cs, t, ct, cu, cv, cw, cx, aR, aS, aT, ak, N int32
	var cy, cz, cA, cB, cC, cD, cE, O, cF, cG, aU, cH, cI, u, P, Q int32
	var cJ, aV, cK, aW, cL, cM, al, cN, R, cO, aX, S, cP, cQ, aY, cR int32
	var v, cS, aZ, a0, am, an, cT, cU, cV, a1, cW, a2, cX, ao, ap, aq int32
	var ar, cY, cZ, c0, c1, c2, c3, w, c4, c5, c6, a3, a4, c7, f, c8 int32
	var a5, o, g, a6, h, c9, a7, da, db, a8, dc, T, dd, de, df, as int32
	var dg, U, dh, di, dj, a9, dk, V, dl, dm, dn, ba, at, do, au, bb int32
	var bc, av, bd, be, dp, aw, dq, dr, ds, dt, du, ax, dv, dw, dx, W int32
	var ay, az, dy, dz, dA, dB, dC, dD, dE, aA, dF, bf, dG, dH, aB, dI int32
	var bg, dJ, dK, bh, bi, dL, dM, dN, dO, dP, dQ, aC, dR, dS, dT, dU int32
	var dV, X, dW, x, y, z, A, B, C, D, dX, dY, dZ, d0, d1, d2 int32
	var i, d3, d4, d5 int32
	p = 0
	bj = m.G1
	if bj == 2 {
		goto g
	}
	E = l0
	F = l1
	e = l2
	q = p
	r = p
	G = p
	s = p
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	j = p
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	H = E
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	J = H
	aa = F
n:
	bM = m.G1
	aK = 0
	if base.B2i32(bM == aK)|base.B2i32(j == aK) != 0 {
		goto o
	}
	ag = r
p:
	cl = m.G1
	if cl == 0 {
		X = ag
		goto b
	}
	aQ = J
	ah = aa
	ai = ag
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	aj = aQ
	c = G
s:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	f = ai
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	a5 = q
	o = s
w:
	g = aj
	a6 = ah
	h = a5
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	T = a6
z:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	as = T
B:
	dg = m.G1
	if dg != 0 {
		goto C
	}
	U = base.B2i32(as&-3 == 0)
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	V = U
F:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
	ba = V
H:
	at = ba
I:
	do = m.G1
	if do == 0 {
		goto J
	}
	au = g
	bb = at
	bc = h
	av = f
	bd = c
	be = o
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	X = av
b:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = bo
	F = bu
	e = bp
	q = bq
	r = br
	G = bs
	s = bt
	goto h
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = D
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
	m.StepsLeft = b
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto j
k:
	if E != 0 {
		au = E
		bb = F
		bc = q
		av = r
		bd = G
		be = s
		goto K
	}
	bD = m.G0
	aD = 16
	Y = bD - aD
	m.G0 = Y
	m.StepsLeft = b - 1
	aE = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	bE = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bF = Fn10786(m, bE)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aD
	H = base.B2i32(bF != 0)
	goto l
m:
	if H != 0 {
		aQ = H
		ah = F
		ai = r
		goto q
	}
	bH = m.G0
	Z = bH - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	aF = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aF
	bI = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn10810(m, bI)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto P
	}
	I = 0
Q:
	m.G0 = Z + 16
	aH = 0
	aI = base.B2i32(I&1 == aH)
	if aI == aH {
		goto R
	}
	m.StepsLeft = b - 1
	bL = Fn9959(m, I)
	a = m.M
	b = m.StepsLeft
	aJ = bL
S:
	J = aJ
	aa = aI
	goto n
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+32)))
	I = bK
	goto Q
R:
	aJ = I<<8 | 14
	goto S
o:
	K = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	L = e
	ab = J
	ac = K
	ad = K
	ae = 4652
	aL = K
U:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	aM = K
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	af = aL
Y:
	b7 = m.G1
	aN = 0
	if base.B2i32(b7 == aN)|base.B2i32(aM == aN) != 0 {
		goto Z
	}
	aO = L
aa:
	ca = m.G1
	if ca == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ck = m.G1
	if ck == 1 {
		x = J
		y = aa
		z = q
		A = r
		B = G
		C = s
		D = 0
		goto a
	}
	ag = aP
	goto p
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = bS
	ab = bT
	ac = bU
	ad = bV
	ae = bW
	aL = bX
	goto U
ac:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = af
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aP = 0
	goto d
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aM = b4
	goto W
X:
	m.StepsLeft = b - 1
	b6 = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	af = b6
	goto Y
Z:
	m.StepsLeft = b - 1
	b8 = Fn4875(m, L, ab, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ac
	}
	aO = b8
	goto aa
ab:
	aP = aO
	goto d
r:
	aj = 0
	c = e + 16
	goto s
t:
	n = 0
	co = m.G1
	if co == 2 {
		goto ad
	}
	aR = n
	aS = n
	aT = n
	ak = n
	N = n
ae:
	cy = m.G1
	if cy == 2 {
		goto af
	}
	O = n
ag:
	cF = m.G1
	if cF == 0 {
		goto ah
	}
	u = aR
	P = aS
	Q = aT
ai:
	cJ = m.G1
	if P != 0 {
		goto aj
	}
	aV = 1
ak:
	if aV != 0 {
		goto al
	}
	R = u
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
	S = P
ao:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 1) != 0 {
		goto ap
	}
	v = R
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	am = S
	an = N
as:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(O == 2) != 0 {
		goto at
	}
	a1 = ak
au:
	cW = m.G1
	if cW == 0 {
		goto av
	}
aw:
	a2 = v
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	c7 = m.G1
	if c7 == a4 {
		x = aj
		y = ah
		z = q
		A = ai
		B = c
		C = s
		D = a4
		goto a
	}
	f = a3
	goto u
ad:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = ct
	aS = cx
	aT = cu
	ak = cw
	N = cv
	goto ae
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ak
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	a3 = 0
	goto e
af:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	O = cE
	goto ag
ah:
	cG = m.G0
	aU = cG - 16
	m.G0 = aU
	cH = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	cI = Fn5760(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cH
	P = base.B2i32(cI == 0)
	Q = aU
	goto ai
aj:
	aV = cJ
	goto ak
al:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(O == aW) != 0 {
		goto az
	}
	al = u
aA:
	cN = m.G1
	if cN == 0 {
		a2 = al
		goto ax
	}
	R = al
	goto am
az:
	m.StepsLeft = b - 1
	cL = Fn5607(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ao = u
		ap = P
		aq = N
		ar = 0
		goto c
	}
	al = cL
	goto aA
an:
	m.StepsLeft = b - 1
	aX = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aX
	S = aX
	goto ao
ap:
	m.StepsLeft = b - 1
	cQ = Fn5606(m, S, R, 7, 24)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cR = m.G1
	if cR == aY {
		ao = R
		ap = S
		aq = N
		ar = aY
		goto c
	}
	v = cQ
	goto aq
ar:
	aZ = v + 20
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = v + 12
	*(*int64)(unsafe.Add(a, uint32(a0))) = 0
	am = aZ
	an = a0
	goto as
at:
	m.StepsLeft = b - 1
	cU = Fn5704(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ao = v
		ap = am
		aq = an
		ar = 2
		goto c
	}
	a1 = cU
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = a1
	goto aw
ay:
	m.G0 = Q + 16
	a3 = a2
	goto e
v:
	a5 = 0
	o = e + 20
	goto w
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7&1040384 == 0 {
		goto aB
	}
	if uint32(int32(uint32(a7)>>13)&127) <= uint32(h) {
		X = f
		goto b
	}
	a8 = c
aC:
	dc = *(*int32)(unsafe.Add(a, uint32(g+a8)))
	T = dc
	goto z
aB:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if da <= h {
		X = f
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = db
	goto aC
A:
	m.StepsLeft = b - 1
	de = Fn11038(m, T)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		x = g
		y = T
		z = h
		A = f
		B = c
		C = o
		D = 2
		goto a
	}
	as = de
	goto B
C:
	U = as
	goto D
E:
	if U != 0 {
		at = U
		goto I
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if di&4064 != 0 {
		goto aD
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = dj
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(a9+g)))
	V = dk
	goto F
aD:
	a9 = c
	goto aE
G:
	m.StepsLeft = b - 1
	dm = Fn3989(m, f, V)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		x = g
		y = V
		z = h
		A = f
		B = c
		C = o
		D = 3
		goto a
	}
	ba = dm
	goto H
J:
	g = g + 4
	a6 = at
	h = h + 1
	goto x
L:
	aw = 0
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	W = au
	ay = aw
	az = aw
aG:
	dy = m.G1
	if dy == 2 {
		goto aH
	}
	aA = aw
aI:
	dF = m.G1
	bf = 0
	if base.B2i32(dF == bf)|base.B2i32(aA == bf) != 0 {
		goto aJ
	}
	aB = W
aK:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aA == 1) != 0 {
		goto aL
	}
aM:
	dK = m.G1
	if dK == 0 {
		goto aN
	}
aO:
	dU = m.G1
	if dU == 1 {
		x = au
		y = bb
		z = bc
		A = av
		B = bd
		C = be
		D = 4
		goto a
	}
	goto M
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	W = dv
	ay = dw
	az = dx
	goto aG
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bi
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bh
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	goto aO
aH:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aA = dE
	goto aI
aJ:
	m.StepsLeft = b - 1
	dG = Fn10805(m, W, ay, az)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bh = W
		bi = 0
		goto f
	}
	aB = dG
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5215(m, aB)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dJ = m.G1
	if dJ == bg {
		bh = aB
		bi = bg
		goto f
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b
	return X
}
func Fn9931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, aZ, ac, G int32
	var l, H, ao, ap, ad, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, I int32
	var a9, J, e, K, ba, aq, bb, bc, f, bd, w, be, ar, bf, x, n int32
	var bg, as, bh, o, bi, bj, bk, bl, bm, y, bn, bo, bp, bq, br, at int32
	var au, av, ae, L, bs, bt, bu, bv, bw, bx, by, N, bz, bA, aw, bB int32
	var bC, z, O, P, bD, ax, bE, ay, bF, bG, af, bH, Q, bI, az, R int32
	var bJ, bK, aA, bL, A, bM, aB, aC, ag, ah, bN, bO, bP, aD, bQ, aE int32
	var bR, ai, aj, ak, al, bS, bT, bU, bV, bW, bX, B, bY, bZ, b0, aF int32
	var aG, b1, am, b2, C, b3, b4, S, b5, b6, b7, an, b8, aH, c, d int32
	var b9, ca, j, T, D, U, aI, aJ, cb, cc, cd, aK, ce, aL, aM, g int32
	var p, cf, cg, aN, ch, ci, V, W, X, Y, cj, E, Z, aa, ab, ck int32
	var cl, cm, q, r, s, t, u, v, cn, co, cp, cq, cr, cs, k, ct int32
	var cu, cv int32
	F = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	ac = l0
	G = l1
	l = l2
	H = l3
	ao = F
	ap = F
	ad = F
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	i = F
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	J = ac
	e = ao
	K = ap
k:
	ba = m.G1
	aq = 0
	if base.B2i32(ba == aq)|base.B2i32(i == aq) != 0 {
		goto l
	}
	f = H
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	w = base.B2i32(0 <= f)
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	x = G
	n = l
q:
	bg = m.G1
	if x != 0 {
		goto r
	}
	as = 1
s:
	if as != 0 {
		goto t
	}
	C = x
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	S = w
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	an = S
y:
	b8 = m.G1
	if b8 == 0 {
		V = an
		W = C
		X = n
		Y = e
		goto b
	}
	aH = an
	c = C
	d = n
z:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		E = j
		Z = c
		aa = d
		ab = e
		goto c
	}
	if j&3 != 0 {
		E = j
		Z = c
		aa = d
		ab = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T&2048 != 0 {
		E = j
		Z = c
		aa = d
		ab = T
		goto c
	}
	D = j
	U = T
	aI = base.B2i32(T&16415 != 16389)
B:
	if aI != 0 {
		goto C
	}
	aJ = 1
D:
	if aJ != 0 {
		goto E
	}
	g = D
	p = U
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	V = g
	W = c
	X = d
	Y = p
b:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	E = V
	Z = W
	aa = X
	ab = Y
c:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = aT
	G = aZ
	l = aU
	H = aV
	ao = aW
	ap = aX
	ad = aY
	goto g
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = v
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ad
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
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
	i = a6
	goto i
j:
	a8 = m.G0
	I = a8 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	J = a9
	e = I + 12
	K = I
	goto k
l:
	m.StepsLeft = b - 1
	bb = Fn9894(m, J, e, H)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = J
		r = G
		s = l
		t = H
		u = e
		v = 0
		goto a
	}
	f = bb
	goto m
n:
	w = J
	goto o
p:
	if w != 0 {
		aH = w
		c = G
		d = l
		goto z
	}
	ar = l + 4
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	x = bf
	n = ar
	goto q
r:
	as = bg
	goto s
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	am = x
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
R:
	C = am
	goto u
O:
	o = 0
	bi = m.G1
	if bi == 2 {
		goto S
	}
	at = o
	au = o
	av = o
	ae = o
	L = o
T:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	N = o
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	z = at
	O = au
	P = av
X:
	bD = m.G1
	if O != 0 {
		goto Y
	}
	ax = 1
Z:
	if ax != 0 {
		goto aa
	}
	Q = z
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	R = O
ad:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(N == 1) != 0 {
		goto ae
	}
	A = Q
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	ag = R
	ah = L
ah:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 2) != 0 {
		goto ai
	}
	aD = ae
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
al:
	aE = A
am:
	bR = m.G1
	if bR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	b1 = m.G1
	if b1 == aG {
		q = w
		r = x
		s = n
		t = f
		u = e
		v = aG
		goto a
	}
	am = aF
	goto P
S:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	at = bn
	au = br
	av = bo
	ae = bq
	L = bp
	goto T
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = al
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ae
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	aF = 0
	goto e
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto V
W:
	bA = m.G0
	aw = bA - 16
	m.G0 = aw
	bB = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	bC = Fn5760(m, 24)
	a = m.M
	b = m.StepsLeft
	z = bB
	O = base.B2i32(bC == 0)
	P = aw
	goto X
Y:
	ax = bD
	goto Z
aa:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(N == ay) != 0 {
		goto ao
	}
	af = z
ap:
	bH = m.G1
	if bH == 0 {
		aE = af
		goto am
	}
	Q = af
	goto ab
ao:
	m.StepsLeft = b - 1
	bF = Fn5607(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ai = z
		aj = O
		ak = L
		al = 0
		goto d
	}
	af = bF
	goto ap
ac:
	m.StepsLeft = b - 1
	az = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = az
	R = az
	goto ad
ae:
	m.StepsLeft = b - 1
	bK = Fn5606(m, R, Q, 7, 24)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bL = m.G1
	if bL == aA {
		ai = Q
		aj = R
		ak = L
		al = aA
		goto d
	}
	A = bK
	goto af
ag:
	aB = A + 20
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = A + 12
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	ag = aB
	ah = aC
	goto ah
ai:
	m.StepsLeft = b - 1
	bO = Fn5704(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ai = A
		aj = ag
		ak = ah
		al = 2
		goto d
	}
	aD = bO
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD
	goto al
an:
	m.G0 = P + 16
	aF = aE
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	goto R
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = b4
	goto w
x:
	m.StepsLeft = b - 1
	b6 = Fn3989(m, C, S)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = S
		r = C
		s = n
		t = f
		u = e
		v = 2
		goto a
	}
	an = b6
	goto y
A:
	D = aH
	U = e
	aI = ad
	goto B
C:
	aJ = b9
	goto D
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto aq
	}
ar:
	cd = m.G1
	if cd != 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = ce
at:
	g = aL
	p = aM
	goto F
aq:
	m.StepsLeft = b - 1
	Fn9522(m, D)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = D
		r = c
		s = d
		t = f
		u = U
		v = 3
		goto a
	}
	goto ar
as:
	aL = D
	aM = U
	goto at
G:
	if p&1040384 != 0 {
		goto au
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aN = cg
av:
	*(*int32)(unsafe.Add(a, uint32(aN+f<<2))) = c
	if c == 0 {
		V = g
		W = c
		X = d
		Y = p
		goto b
	}
	if c&3 != 0 {
		V = g
		W = c
		X = d
		Y = p
		goto b
	}
	goto H
au:
	aN = g + 16
	goto av
I:
	m.StepsLeft = b - 1
	Fn5611(m, g, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = g
		r = c
		s = d
		t = f
		u = p
		v = 4
		goto a
	}
	goto J
K:
	m.G0 = K + 16
	m.StepsLeft = b
	return f
L:
	m.StepsLeft = b - 1
	Fn5185(m, E)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = E
		r = Z
		s = aa
		t = f
		u = ab
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10078(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, c, N, h, i int32
	var O, aq, ar, as, at, au, av, aw, j, ax, ay, P, q, e, az, Q int32
	var R, aA, S, T, C, r, k, aB, s, D, E, aC, U, aD, aE, V int32
	var aF, W, aG, d, F, X, t, u, Y, Z, aa, ab, G, aH, ac, H int32
	var v, I, aI, ad, aJ, aK, l, n, o, aL, aM, aN, w, J, K, aO int32
	var aP, L, aQ, aR, aS, x, y, z, A, B, aT, aU, aV, aW, aX, aY int32
	var p, aZ, a0, a1 int32
	var ae, af int64
	f = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	c = l0
	N = f
	h = f
	i = f
	O = f
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	j = f
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	q = N
	e = O
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	C = q
	r = h
	k = i
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	E = C
n:
	aC = m.G1
	U = 0
	if base.B2i32(aC == U)|base.B2i32(j == U) != 0 {
		goto o
	}
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	V = E
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	H = V
	v = r
	I = k
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	l = H
	n = v
	o = I
b:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	w = l
	J = n
	K = o
c:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	L = c
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = al
	N = ap
	h = am
	i = ao
	O = an
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = e
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto h
i:
	ay = m.G0
	P = ay - 16
	m.G0 = P
	q = base.B2i32(c == 0)
	e = P
	goto j
k:
	if q != 0 {
		l = q
		n = h
		o = i
		goto b
	}
	Q = c & 3
	if Q != 0 {
		l = Q
		n = h
		o = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = base.B2i32(R&31 != 12)
	if R&31 != 12 {
		l = aA
		n = h
		o = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	C = T
	r = T
	k = S
	goto l
m:
	s = C
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27865600 {
		V = s
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if D != 0 {
		s = D
		goto F
	}
	E = D
	goto n
o:
	m.StepsLeft = b - 1
	Fn5081(m, r, 27865600)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		x = c
		y = E
		z = r
		A = k
		B = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = c + 20
	if k&1 == 0 {
		goto G
	}
	d = W
H:
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(F+28)))
	af = *(*int64)(unsafe.Add(a, uint32(F+32)))
	if af == 0 {
		goto d
	}
	if ae == af {
		goto d
	}
	w = 25219783
	J = d
	K = X
	goto c
G:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	d = aG
	goto H
I:
	w = 25291355
	J = d
	K = k
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	t = X + 208
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto K
	}
	Z = t
L:
	aa = 0
	ab = base.B2i32(u == aa)
	if ab == aa {
		goto M
	}
	ac = ab
N:
	H = ac
	v = d
	I = Z
	goto t
K:
	Y = u + 12
	if u != d {
		t = Y
		goto J
	}
	Z = Y
	goto L
M:
	G = d + 12
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	ac = G
	goto N
u:
	m.StepsLeft = b - 1
	Fn10079(m, v)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aJ = m.G1
	if aJ == ad {
		x = c
		y = H
		z = v
		A = I
		B = ad
		goto a
	}
	goto v
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5082(m, c, 25171224)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		x = c
		y = l
		z = n
		A = o
		B = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	aP = *(*int32)(unsafe.Add(a, _consts[106]))
	L = aP
	goto B
C:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25208578, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		x = L
		y = w
		z = J
		A = K
		B = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, h, aC, aD, aE, aF, aG, V, d, i, W int32
	var j, aH, aI, aJ, aK, aL, aM, aN, k, aO, aP, X, u, l, aQ, Y int32
	var Z, aR, aa, ab, G, v, f, aS, w, H, I, aT, ac, aU, aV, ad int32
	var aW, ae, aX, c, aY, J, x, af, K, aZ, a0, a1, ag, n, y, L int32
	var ah, a2, a3, N, a4, a5, a6, a7, a8, O, a9, ba, bb, o, ai, aj int32
	var bc, bd, be, bf, bg, bh, bi, ak, bj, al, bk, z, A, bl, am, P int32
	var bm, bn, e, bo, Q, an, bp, ao, ap, bq, br, bs, bt, bu, bv, R int32
	var bw, bx, by, aq, ar, bz, as, S, bA, p, g, q, r, bB, bC, bD int32
	var at, T, au, av, bE, bF, U, bG, bH, bI, B, C, D, E, F, bJ int32
	var bK, bL, bM, bN, bO, s, bP, bQ, bR int32
	var aw, bS int64
	t = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	V = l0
	d = l1
	i = t
	W = t
	j = t
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	k = t
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	u = V
	l = W
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	I = G
m:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(k == ac) != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	ad = I
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	n = ad
	y = d
	L = v
s:
	ah = 1
	a2 = m.G1
	if a2|y == 0 {
		S = n<<(uint(ah)%32) | ah
		goto t
	}
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	as = n
v:
	S = as
t:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	p = S
	g = y
	q = L
	r = f
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	at = p
	T = g
	au = q
	av = r
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	U = at
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = aC
	d = aG
	i = aD
	W = aE
	j = aF
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = F
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	m.StepsLeft = b
	return 0
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto g
h:
	aP = m.G0
	X = aP - 16
	m.G0 = X
	u = base.B2i32(d == 0)
	l = X
	goto i
j:
	if u != 0 {
		p = u
		g = d
		q = i
		r = j
		goto b
	}
	Y = d & 3
	if Y != 0 {
		p = Y
		g = d
		q = i
		r = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = base.B2i32(Z&31 != 12)
	if Z&31 != 12 {
		p = aR
		g = d
		q = i
		r = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ab = aa & -2
	G = ab
	v = aa
	f = ab
	goto k
l:
	w = G
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27866368 {
		ad = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto G
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27866368)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		B = I
		C = d
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = d + 20
	if v&1 == 0 {
		goto H
	}
	c = ae
I:
	aY = *(*int32)(unsafe.Add(a, _consts[67]))
	aw = *(*int64)(unsafe.Add(a, uint32(aY+192)))
	J = c + 8
	bS = *(*int64)(unsafe.Add(a, uint32(J)))
	if aw != bS {
		goto J
	}
	K = J
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aZ == 0 {
		at = c
		T = d
		au = K
		av = f
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ag = a0 + a1
	n = ag
	y = base.B2i32(ag+1073741824 < 0)
	L = K
	goto s
H:
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	c = aX
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(J))) = aw
	x = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = x
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = af
	*(*int32)(unsafe.Add(a, uint32(c+40))) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = x
	K = x
	goto K
u:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto L
	}
	o = n
	ai = N
	aj = N
M:
	bc = m.G1
	if bc == 2 {
		goto N
	}
	ak = N
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	z = ai
	A = aj
Q:
	bl = m.G1
	am = 0
	if base.B2i32(bl == am)|base.B2i32(ak == am) != 0 {
		goto R
	}
	e = z
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bz = m.G1
	if bz == ar {
		B = n
		C = y
		D = L
		E = f
		F = ar
		goto a
	}
	as = aq
	goto v
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	o = a9
	ai = ba
	aj = bb
	goto M
U:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	aq = 0
	goto c
N:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ak = bi
	goto O
P:
	al = o >> 31
	bk = *(*int32)(unsafe.Add(a, _consts[78]))
	z = bk
	A = al ^ o - al
	goto Q
R:
	P = 1
	m.StepsLeft = b - 1
	bm = Fn4179(m, z, P, P)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == P {
		goto U
	}
	e = bm
	goto S
T:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	ao = Q
	ap = 1
W:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ap
	if o < 0 {
		goto X
	}
Y:
	aq = e
	goto c
V:
	an = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = an
	ap = A
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = ao & -8193
	goto Y
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return S
x:
	m.StepsLeft = b - 1
	Fn5082(m, g, 25257542)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	U = bF
	goto C
D:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25285832, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		B = U
		C = T
		D = au
		E = av
		F = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, V, d, i, W int32
	var j, aJ, aK, aL, aM, aN, aO, aP, k, aQ, aR, X, u, l, aS, Y int32
	var Z, aT, aa, ab, G, v, f, aU, w, H, I, aV, ac, aW, aX, ad int32
	var aY, ae, aZ, c, a0, J, x, af, K, a1, ag, y, n, L, a2, ah int32
	var ai, a3, N, a4, a5, a6, a7, a8, O, a9, ba, bb, o, aj, ak, bc int32
	var bd, be, bf, bg, bh, bi, al, bj, am, bk, z, A, bl, an, P, bm int32
	var bn, e, bo, Q, ao, bp, ap, aq, bq, br, bs, bt, bu, bv, R, bw int32
	var bx, by, ar, as, bz, at, au, S, bA, p, g, q, r, bB, bC, bD int32
	var av, T, aw, ax, bE, bF, U, bG, bH, bI, B, C, D, E, F, bJ int32
	var bK, bL, bM, bN, bO, s, bP, bQ, bR int32
	var ay, bS int64
	t = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	V = l0
	d = l1
	i = t
	W = t
	j = t
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	k = t
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	u = V
	l = W
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	I = G
m:
	aV = m.G1
	ac = 0
	if base.B2i32(aV == ac)|base.B2i32(k == ac) != 0 {
		goto n
	}
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	ad = I
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	y = ad
	n = d
	L = v
s:
	a2 = m.G1
	if a2|y == 0 {
		goto t
	}
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	at = n
v:
	au = y
	S = at
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	p = au
	g = S
	q = L
	r = f
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	av = p
	T = g
	aw = q
	ax = r
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	U = av
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = aE
	d = aI
	i = aF
	W = aG
	j = aH
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = F
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto g
h:
	aR = m.G0
	X = aR - 16
	m.G0 = X
	u = base.B2i32(d == 0)
	l = X
	goto i
j:
	if u != 0 {
		p = u
		g = d
		q = i
		r = j
		goto b
	}
	Y = d & 3
	if Y != 0 {
		p = Y
		g = d
		q = i
		r = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = base.B2i32(Z&31 != 12)
	if Z&31 != 12 {
		p = aT
		g = d
		q = i
		r = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ab = aa & -2
	G = ab
	v = aa
	f = ab
	goto k
l:
	w = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27866368 {
		ad = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto H
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27866368)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		B = I
		C = d
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = d + 20
	if v&1 == 0 {
		goto I
	}
	c = ae
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[67]))
	ay = *(*int64)(unsafe.Add(a, uint32(a0+192)))
	J = c + 8
	bS = *(*int64)(unsafe.Add(a, uint32(J)))
	if ay != bS {
		goto K
	}
	K = J
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if a1 == 0 {
		av = c
		T = d
		aw = K
		ax = f
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+52)))
	y = base.B2i32(ag+1073741824 < 0)
	n = ag
	L = K
	goto s
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	c = aZ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(J))) = ay
	x = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = x
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = af
	*(*int32)(unsafe.Add(a, uint32(c+40))) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = x
	K = x
	goto L
t:
	ah = 1
	ai = n << (uint(ah) % 32)
	au = ai
	S = ai | ah
	goto w
u:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	o = n
	aj = N
	ak = N
N:
	bc = m.G1
	if bc == 2 {
		goto O
	}
	al = N
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	z = aj
	A = ak
R:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(al == an) != 0 {
		goto S
	}
	e = z
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 1
	bz = m.G1
	if bz == as {
		B = y
		C = n
		D = L
		E = f
		F = as
		goto a
	}
	at = ar
	goto v
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	o = a9
	aj = ba
	ak = bb
	goto N
V:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ar = 0
	goto c
O:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	al = bi
	goto P
Q:
	am = o >> 31
	bk = *(*int32)(unsafe.Add(a, _consts[78]))
	z = bk
	A = am ^ o - am
	goto R
S:
	P = 1
	m.StepsLeft = b - 1
	bm = Fn4179(m, z, P, P)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == P {
		goto V
	}
	e = bm
	goto T
U:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto W
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	ap = Q
	aq = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aq
	if o < 0 {
		goto Y
	}
Z:
	ar = e
	goto c
W:
	ao = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = ao
	aq = A
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap & -8193
	goto Z
x:
	m.G0 = l + 16
	m.StepsLeft = b
	return S
y:
	m.StepsLeft = b - 1
	Fn5082(m, g, 25257542)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	U = bF
	goto D
E:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25285832, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		B = U
		C = T
		D = aw
		E = ax
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, ao, j, d int32
	var f, i, R, n, o, ap, aq, ar, as, at, au, av, s, aw, ax, S int32
	var A, c, ay, az, aA, T, U, V, p, t, aB, B, W, aC, X, aD int32
	var aE, aF, Y, aG, g, Z, aH, C, aI, aa, D, E, ab, u, F, G int32
	var H, aJ, aK, ac, aL, I, aM, q, v, w, x, y, aN, aO, aP, J int32
	var K, L, N, O, P, aQ, aR, aS, aT, aU, aV, h, aW, aX, aY int32
	var aZ, r, a0, k, a1, z, Q int64
	l = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	j = l0
	d = l1
	f = l2
	i = l3
	R = l
	n = l
	o = l
	r = 0
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	s = l
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	A = l
	c = R
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	V = A
	p = n
	t = o
	k = r
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
l:
	aC = m.G1
	X = 0
	if base.B2i32(aC == X)|base.B2i32(s == X) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	u = d
	F = f
	G = i
	H = t
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	I = u
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	q = I
	v = F
	w = G
	x = p
	y = H
	z = k
a:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	j = ai
	d = aj
	f = ak
	i = al
	R = am
	n = ao
	o = an
	r = aZ
	goto d
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 36
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto f
g:
	ax = m.G0
	S = ax - 32
	m.G0 = S
	A = base.B2i32(d == 0)
	c = S
	goto h
i:
	if A != 0 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	if d&3 != 0 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&31 != 12 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	a0 = *(*int64)(unsafe.Add(a, uint32(aA+192)))
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = T & -2
	V = U
	p = U
	t = T
	k = a0
	goto j
k:
	B = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27866432 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if W != 0 {
		B = W
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5081(m, p, 27866432)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		J = d
		K = f
		L = i
		N = p
		O = t
		Q = k
		P = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Y = d + 20
	if t&1 == 0 {
		goto z
	}
	g = Y
A:
	Z = g + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	if k != a1 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aH = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aa = g + 4
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	E = c + 12
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	if int32(uint32(aI)>>3)&1 != 0 {
		goto D
	}
	ab = C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	u = c + 20
	F = C
	G = D
	H = E
	goto r
z:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = aG
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g
	*(*int64)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto C
D:
	ab = 0
	goto E
s:
	m.StepsLeft = b - 1
	aK = Fn5258(m, j, 4688, u, 4689, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aL = m.G1
	if aL == ac {
		J = u
		K = F
		L = G
		N = p
		O = H
		Q = k
		P = ac
		goto b
	}
	I = aK
	goto t
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
v:
	m.StepsLeft = b - 1
	Fn5082(m, q, 25220246)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		J = q
		K = v
		L = w
		N = x
		O = y
		Q = z
		P = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a9, ba, bb, bc, bd, t, be, bf, bg, bh, bi, i, j, W, aq int32
	var X, bj, bk, bl, bm, bn, bo, bp, e, bq, br, ar, c, bs, as, A int32
	var bt, bu, bv, bw, bx, B, by, bz, bA, bB, f, q, u, at, bC, bD int32
	var bE, bF, bG, bH, bI, Y, bJ, r, bK, bL, au, av, aw, C, D, bM int32
	var Z, ax, bN, ay, bO, bP, bQ, az, bR, aA, E, F, bS, bT, aa, bU int32
	var aB, bV, bW, aC, aD, aE, aF, bX, bY, bZ, b0, b1, b2, G, b3, b4 int32
	var b5, aG, b6, d, b7, b8, aH, ab, aI, b9, ca, H, cb, cc, g, cd int32
	var ce, I, cf, ac, cg, ch, ci, cj, ck, ad, cl, cm, cn, J, aJ, ae int32
	var co, cp, cq, cr, cs, ct, cu, K, cv, cw, aK, s, cx, aL, aM, cy int32
	var cz, v, cA, cB, cC, aN, w, L, aO, cD, cE, cF, aP, cG, aQ, af int32
	var cH, N, cI, aR, cJ, cK, aS, aT, cL, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, aj, cS, cT, cU, aU, aV, cV, h, cW, cX, cY, aW, cZ, c0 int32
	var ak, al, am, O, c1, c2, c3, an, P, Q, c4, c5, R, c6, c7, c8 int32
	var x, S, ao, c9, da, aX, db, dc, dd, de, df, dg, dh, aY, di, dj int32
	var dk, dl, dm, dn, do, aZ, dp, dq, T, dr, a0, a1, ds, dt, a2, du int32
	var dv, dw, dx, dy, dz, a3, dA, dB, dC, dD, dE, a4, dF, U, dG, V int32
	var dH, dI, dJ, a5, a6, a7, a8, dK, dL, ap, dM, dN, dO, k, l, n int32
	var o, p, dP, dQ, dR, dS, dT, dU, y, dV, dW, dX int32
	var dY int64
	z = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	i = l0
	j = l1
	W = z
	aq = z
	X = z
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	e = z
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	c = aq
n:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(e == as) != 0 {
		goto o
	}
	d = W
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	H = X
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	g = H
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	I = i
v:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	h = I
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	al = h
	am = j
	O = d
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	an = al
	P = am
	Q = O
d:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	R = an
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	x = R
	S = P
	ao = Q
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	U = ao
M:
	dG = m.G1
	if dG == 0 {
		goto N
	}
	V = S
O:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	a5 = x
	a6 = V
	a7 = U
	a8 = g
S:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	ap = a5
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = be
	j = bi
	W = bg
	aq = bf
	X = bh
	goto j
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto l
m:
	br = m.G0
	ar = br - 32
	m.G0 = ar
	c = ar
	goto n
o:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	f = i
	q = 27870416
	u = A
	at = A
Z:
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	Y = A
ab:
	bJ = m.G1
	if bJ != 0 {
		goto ac
	}
	r = base.B2i32(f == 0)
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	aw = A
	C = u
	D = r
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
ah:
	bN = m.G1
	ay = 0
	if base.B2i32(bN == ay)|base.B2i32(Y == ay) != 0 {
		goto ai
	}
aj:
	bP = m.G1
	if bP == 0 {
		goto ak
	}
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	E = C
	F = D
b:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	aa = q
ao:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Y == 1) != 0 {
		goto ap
	}
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		k = i
		l = j
		n = W
		o = X
		p = 0
		goto a
	}
	d = aG
	goto p
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = by
	q = bz
	u = bB
	at = bA
	goto Z
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aF
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aD
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aG = 0
	goto e
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = bI
	goto ab
ac:
	r = at
	goto ad
ae:
	if r != 0 {
		E = u
		F = r
		goto b
	}
	if f&3 != 0 {
		E = u
		F = r
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&31 != 12 {
		E = u
		F = r
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = au & -2
	aw = av
	C = au
	D = av
	goto af
ag:
	Z = aw
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == Z {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if ax != 0 {
		Z = ax
		goto as
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5081(m, D, q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aC = q
		aD = C
		aE = D
		aF = 0
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	az = f + 20
	if C&1 != 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bR
au:
	aG = aA
	goto e
at:
	aA = az
	goto au
an:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = bT
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5082(m, f, aa)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		aC = aa
		aD = E
		aE = F
		aF = aB
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b8 = m.G0
	aH = 16
	ab = b8 - aH
	m.G0 = ab
	m.StepsLeft = b - 1
	aI = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	ca = Fn10786(m, b9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aH
	H = base.B2i32(base.B2i32(ca != 0) == 0)
	goto r
s:
	if H != 0 {
		a5 = i
		a6 = j
		a7 = d
		a8 = H
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+236)))
	g = cc
	goto t
u:
	switch g {
	case 0:
		x = i
		S = j
		ao = d
		goto I
	case 1:
	default:
		an = i
		P = j
		Q = d
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+224)))
	I = ce
	goto v
w:
	ac = 0
	cg = m.G1
	if cg == 2 {
		goto av
	}
	J = I
	aJ = ac
	ae = ac
aw:
	co = m.G1
	if co == 2 {
		goto ax
	}
	K = ac
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	s = aJ
aA:
	cx = m.G1
	aL = 0
	if base.B2i32(cx == aL)|base.B2i32(K == aL) != 0 {
		goto aB
	}
	v = J
aC:
	cA = m.G1
	if cA == 0 {
		goto aD
	}
	w = v
	L = ae
aE:
	aO = 1
	cD = m.G1
	if cD|L == 0 {
		af = w<<(uint(aO)%32) | aO
		goto aF
	}
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(K == 1) != 0 {
		goto aG
	}
	aQ = w
aH:
	af = aQ
aF:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
	N = af
aJ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(K == 2) != 0 {
		goto aK
	}
	aS = N
aL:
	aT = aS
aM:
	cL = m.G1
	if cL == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = 1
	cV = m.G1
	if cV == aV {
		k = I
		l = j
		n = d
		o = g
		p = aV
		goto a
	}
	h = aU
	goto x
av:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	J = cl
	aJ = cn
	ae = cm
	goto aw
c:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aU = 0
	goto g
ax:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	K = cu
	goto ay
az:
	cw = m.G0
	aK = cw - 16
	m.G0 = aK
	s = aK
	goto aA
aB:
	aM = 0
	m.StepsLeft = b - 1
	cy = Fn8072(m, J, aM)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ag = J
		ah = ae
		ai = aM
		goto c
	}
	v = cy
	goto aC
aD:
	if v == 0 {
		aT = 2
		goto aM
	}
	m.StepsLeft = b - 1
	cB = Fn7114(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(cC+36)))
	w = aN
	L = base.B2i32(aN+1073741824 < 0)
	goto aE
aG:
	m.StepsLeft = b - 1
	cF = Fn4200(m, w)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cG = m.G1
	if cG == aP {
		ag = w
		ah = L
		ai = aP
		goto c
	}
	aQ = cF
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
	N = s + 8
	goto aJ
aK:
	aR = 2
	m.StepsLeft = b - 1
	cJ = Fn3974(m, aR, N)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ag = N
		ah = L
		ai = aR
		goto c
	}
	aS = cJ
	goto aL
aN:
	m.G0 = s + 16
	aU = aT
	goto g
y:
	cX = base.B2i32(h == 2)
	if h == 2 {
		an = h
		P = cX
		Q = d
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, _consts[106]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cZ = base.B2i32(aW&32 == 0)
	if aW&32 == 0 {
		goto aO
	}
	ak = h + 12
aP:
	dY = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dY
	al = ak
	am = cZ
	O = cY
	goto z
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ak = c0
	goto aP
A:
	m.StepsLeft = b - 1
	Fn5041(m, O, 25385008, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = al
		l = am
		n = O
		o = g
		p = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c5 = *(*int32)(unsafe.Add(a, _consts[106]))
	R = c5
	goto E
F:
	m.StepsLeft = b - 1
	Fn5041(m, R, 25293696, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = R
		l = P
		n = Q
		o = g
		p = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto K
L:
	aX = 0
	db = m.G1
	if db == 2 {
		goto aQ
	}
	aY = aX
aR:
	di = m.G1
	if di == 2 {
		goto aS
	}
	aZ = aX
aT:
	dp = m.G1
	if dp == 0 {
		goto aU
	}
	T = aY
aV:
	dr = m.G1
	a0 = 0
	if base.B2i32(dr == a0)|base.B2i32(aZ == a0) != 0 {
		goto aW
	}
	a2 = T
aX:
	du = m.G1
	if du == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		k = x
		l = S
		n = ao
		o = g
		p = 4
		goto a
	}
	U = a4
	goto M
aQ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aY = dh
	goto aR
aZ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a1
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + a3
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = T
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a3
	a4 = 0
	goto h
aS:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aZ = do
	goto aT
aU:
	dq = *(*int32)(unsafe.Add(a, _consts[56]))
	T = dq
	goto aV
aW:
	a1 = 0
	m.StepsLeft = b - 1
	ds = Fn8058(m, T, a1)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aZ
	}
	a2 = ds
	goto aX
aY:
	a4 = a2
	goto h
N:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	V = c + 12
	goto O
P:
	m.StepsLeft = b - 1
	Fn10142(m, x, V)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = x
		l = V
		n = U
		o = g
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dL = *(*int32)(unsafe.Add(a, _consts[106]))
	ap = dL
	goto U
V:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25244365, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = ap
		l = a6
		n = a7
		o = a8
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aC, aD, aE, aF, aG, q, aH, aI, aJ, aK, aL, x, e, d, V int32
	var W, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, X, y, h, aV, Y int32
	var aW, Z, aa, aX, aY, aZ, a0, a1, ab, a2, a3, r, ac, a4, a5, a6 int32
	var a7, a8, a9, ba, ad, bb, bc, I, bd, ae, be, bf, af, bg, bh, bi int32
	var bj, bk, bl, bm, ag, bn, bo, bp, ah, bq, J, br, i, bs, bt, s int32
	var ai, bu, aj, bv, bw, bx, by, bz, ak, bA, bB, t, al, bC, bD, bE int32
	var bF, bG, bH, bI, am, bJ, bK, K, bL, an, bM, bN, ao, bO, bP, bQ int32
	var bR, bS, bT, bU, ap, bV, bW, bX, aq, ar, bY, u, bZ, b0, b1, as int32
	var b2, c, g, b3, at, v, z, b4, au, L, b5, av, A, j, B, b6 int32
	var N, O, b7, b8, C, b9, ca, cb, cc, aw, cd, ce, ax, ay, cf, cg int32
	var D, ch, E, P, Q, ci, cj, az, ck, cl, R, cm, F, S, T, cn int32
	var co, cp, aA, cq, cr, aB, U, cs, ct, G, cu, k, l, n, o, p int32
	var cv, cw, cx, cy, cz, cA, w, cB, cC, cD int32
	H = 0
	aC = m.G1
	if aC == 2 {
		goto j
	}
	x = l0
	e = l1
	d = l2
	V = H
	W = H
k:
	aM = m.G1
	if aM == 2 {
		goto l
	}
	f = H
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	y = V
	h = W
o:
	aV = m.G1
	if y != 0 {
		goto p
	}
	Y = 1
q:
	if Y != 0 {
		goto r
	}
	i = x
s:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto t
	}
	s = base.B2i32(i != e)
u:
	if s != 0 {
		goto v
	}
	ai = 1
w:
	if ai != 0 {
		goto x
	}
	c = i
	g = e
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	j = g
	B = s
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	O = B
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	C = O
d:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	aw = j
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	E = aw
	P = d
	Q = C
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	F = E
	S = P
	T = Q
M:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aA = F
O:
	cq = m.G1
	if cq == 0 {
		goto P
	}
	aB = aA
Q:
	U = aB
e:
	cs = m.G1
	if cs == 0 {
		goto R
	}
S:
	G = c
c:
	cu = m.G1
	if cu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = aH
	e = aL
	d = aI
	V = aJ
	W = aK
	goto k
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = p
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	m.StepsLeft = b
	return 0
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto m
n:
	aU = m.G0
	X = aU - 16
	m.G0 = X
	y = base.B2i32(0 <= d)
	h = X
	goto o
p:
	Y = aV
	goto q
r:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(f == Z) != 0 {
		goto U
	}
	J = x
V:
	br = m.G1
	if br == 0 {
		G = J
		goto c
	}
	i = J
	goto s
U:
	aa = 0
	aX = m.G1
	if aX == 2 {
		goto W
	}
	r = e
	ac = aa
X:
	a4 = m.G1
	if a4 == 2 {
		goto Y
	}
	ad = aa
Z:
	bb = m.G1
	if bb == 0 {
		goto aa
	}
	I = ac
ab:
	bd = m.G1
	ae = 0
	if base.B2i32(bd == ae)|base.B2i32(ad == ae) != 0 {
		goto ac
	}
	af = r
ad:
	bg = m.G1
	if bg == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bq = m.G1
	if bq == 1 {
		k = x
		l = e
		n = d
		o = y
		p = 0
		goto a
	}
	J = ah
	goto V
W:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = a2
	ac = a3
	goto X
af:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = I
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ah = 0
	goto f
Y:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto Z
aa:
	m.StepsLeft = b - 1
	bc = Fn7584(m, r)
	a = m.M
	b = m.StepsLeft
	I = bc
	goto ab
ac:
	m.StepsLeft = b - 1
	be = Fn9515(m, I, r)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto af
	}
	af = be
	goto ad
ae:
	ah = af
	goto f
t:
	s = y
	goto u
v:
	ai = bs
	goto w
x:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	u = i
ah:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto ai
	}
	as = e
aj:
	b2 = m.G1
	if b2 == 0 {
		G = u
		goto c
	}
	c = u
	g = as
	goto y
ag:
	aj = 0
	bv = m.G1
	if bv == 2 {
		goto ak
	}
	t = i
	al = aj
al:
	bC = m.G1
	if bC == 2 {
		goto am
	}
	am = aj
an:
	bJ = m.G1
	if bJ == 0 {
		goto ao
	}
	K = al
ap:
	bL = m.G1
	an = 0
	if base.B2i32(bL == an)|base.B2i32(am == an) != 0 {
		goto aq
	}
	ao = t
ar:
	bO = m.G1
	if bO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bY = m.G1
	if bY == ar {
		k = i
		l = e
		n = d
		o = s
		p = ar
		goto a
	}
	u = aq
	goto ah
ak:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = bA
	al = bB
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
	ap = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = K
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aq = 0
	goto g
am:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	am = bI
	goto an
ao:
	m.StepsLeft = b - 1
	bK = Fn7584(m, t)
	a = m.M
	b = m.StepsLeft
	K = bK
	goto ap
aq:
	m.StepsLeft = b - 1
	bM = Fn9515(m, K, t)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto at
	}
	ao = bM
	goto ar
as:
	aq = ao
	goto g
ai:
	m.StepsLeft = b - 1
	b0 = Fn4598(m, u, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = u
		l = e
		n = d
		o = s
		p = 2
		goto a
	}
	as = b0
	goto aj
z:
	if g == 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	v = g + 4
b:
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if z == 0 {
		goto au
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if b4&8220 != 0 {
		goto av
	}
	av = z
aw:
	A = av
ax:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	j = A
	B = base.B2i32(A == 0)
	goto A
h:
	switch g {
	case 0:
		v = 28506244
		goto b
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if g&1 != 0 {
		goto aA
	}
	at = 28507740
aB:
	v = at
	goto b
az:
	v = 28506240
	goto b
ay:
	v = 28506236
	goto b
aA:
	at = 28506172
	goto aB
au:
	A = 0
	goto ax
av:
	au = z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(au+20)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if b5&8220 != 0 {
		au = L
		goto aC
	}
	av = L
	goto aw
B:
	if B != 0 {
		C = B
		goto d
	}
	N = j & 3
	if N != 0 {
		C = N
		goto d
	}
	O = N
	goto C
D:
	m.StepsLeft = b - 1
	Fn5611(m, c, j)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = c
		l = j
		n = d
		o = O
		p = 3
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto G
H:
	m.StepsLeft = b - 1
	cb = Fn4598(m, c, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		k = c
		l = j
		n = d
		o = C
		p = 4
		goto a
	}
	aw = cb
	goto I
J:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ce&48 != 0 {
		G = c
		goto c
	}
	ax = 0
	if d < ax {
		D = ax
		goto i
	}
	ay = d & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[52]))
	if cf <= ay {
		D = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[54])))
	D = cg
i:
	ch = *(*int32)(unsafe.Add(a, uint32(D+12)))
	E = 2097152
	P = D
	Q = base.B2i32(ch != 1)
	goto K
L:
	if Q != 0 {
		U = E
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	if cj&1 != 0 {
		U = E
		goto e
	}
	az = c + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck&32 != 0 {
		goto aD
	}
	R = az
aE:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	F = R + cm
	S = R
	T = h + 12
	goto M
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(az)))
	R = cl
	goto aE
N:
	m.StepsLeft = b - 1
	co = Fn9495(m, S, F, 0, T)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = c
		l = F
		n = S
		o = T
		p = 5
		goto a
	}
	aA = co
	goto O
P:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = cr
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ct&-3145729 | U
	goto S
T:
	m.G0 = h + 16
	m.StepsLeft = b
	return G
}
func Fn10649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, bb, bc, bd, be, c int32
	var B, i, C, at, au, q, j, bf, bg, bh, bi, bj, bk, bl, r, bm int32
	var bn, ae, bo, af, e, bp, av, ag, bq, aw, ah, br, bs, bt, bu, bv int32
	var ax, bw, bx, ay, az, by, bz, bA, bB, bC, bD, bE, aA, bF, bG, aB int32
	var bH, D, E, bI, bJ, aC, F, bK, aD, bL, bM, aE, ai, bN, bO, bP int32
	var bQ, bR, bS, bT, aF, bU, bV, bW, aG, bX, f, bY, bZ, b0, b1, aH int32
	var o, G, b2, aj, b3, H, s, t, b4, b5, aI, b6, I, b7, aJ, b8 int32
	var aK, aL, J, p, K, L, b9, aM, aN, aO, aP, ak, al, N, u, ca int32
	var O, P, cb, cc, cd, am, ce, cf, Q, cg, an, ch, ci, cj, ck, cl int32
	var v, cm, cn, co, cp, cq, k, l, w, aQ, aR, cr, cs, ct, cu, cv int32
	var cw, cx, x, cy, cz, aS, cA, d, R, cB, aT, cC, S, cD, aU, cE int32
	var cF, aV, cG, cH, cI, y, z, cJ, cK, aW, cL, ao, cM, T, cN, cO int32
	var cP, ap, aq, ar, cQ, aX, as, aY, cR, cS, cT, U, V, W, X, cU int32
	var cV, cW, cX, cY, cZ, A, c0, c1, c2, c3, c4, aZ, c5, c6, a0, a1 int32
	var c7, Y, Z, aa, ab, ac, ad, c8, c9, da, db, dc, dd, h, de, df int32
	var dg int32
	n = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	B = l1
	i = l2
	C = n
	at = n
	au = n
	q = n
	j = n
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	r = n
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	af = at
	e = au
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ag = af
o:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(r == aw) != 0 {
		goto p
	}
	f = C
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	o = ag
	G = q
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	H = f
	s = G
	t = j
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	I = H
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	aK = I
	aL = o
y:
	J = aK
	p = aL
	K = s
	L = t
c:
	b9 = m.G1
	if b9 != 0 {
		goto z
	}
	aM = c + 16
	if p != 0 {
		goto A
	}
	aN = aM
B:
	aO = aM
	aP = aN
C:
	ak = aO
	al = K
	N = L
	u = aP
d:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	O = ak
	P = al
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
	am = u
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	Q = i
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	c4 = m.G1
	if c4 == 0 {
		goto L
	}
	aZ = Q
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	a0 = aZ
O:
	a1 = a0
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 32
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a7
	B = be
	i = a8
	C = ba
	at = a9
	au = bb
	q = bc
	j = bd
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ad
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ac
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 32
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	r = bl
	goto k
l:
	bn = m.G0
	ae = bn - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 2
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	af = base.B2i32(bo&1 == 0)
	e = ae
	goto m
n:
	if af == 0 {
		goto R
	}
S:
	ak = C
	al = q
	N = j
	u = c + 16
	goto d
T:
	ag = av
	goto o
R:
	av = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if av != 0 {
		goto T
	}
	goto S
p:
	ah = 0
	br = m.G1
	if br == 2 {
		goto U
	}
	ay = ah
	az = ah
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	aA = ah
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	D = ay
	E = az
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	F = D
ab:
	bK = m.G1
	aD = 0
	if base.B2i32(bK == aD)|base.B2i32(aA == aD) != 0 {
		goto ac
	}
	aE = F
ad:
	ai = aE
e:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G1
	if bX == 1 {
		Y = i
		Z = C
		aa = ag
		ab = q
		ac = j
		ad = 0
		goto a
	}
	f = aG
	goto q
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bw
	az = bx
	goto V
af:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = F
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = E
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aG = 0
	goto f
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aA = bE
	goto X
Y:
	bG = m.G0
	aB = bG - 16
	m.G0 = aB
	bH = *(*int32)(unsafe.Add(a, _consts[108]))
	D = bH
	E = aB
	goto Z
aa:
	if D == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[109]))
	if bJ == 0 {
		ai = D
		goto e
	}
	m.StepsLeft = b - 1
	aC = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aC
	F = aC
	goto ab
ag:
	ai = 28490368
	goto e
ac:
	m.StepsLeft = b - 1
	bL = Fn11152(m, F)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	aE = bL
	goto ad
ae:
	m.G0 = E + 16
	aG = ai
	goto f
r:
	if f == 0 {
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bZ != 0 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if b0 == 0 {
		ak = f
		al = q
		N = j
		u = c + 16
		goto d
	}
g:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aH = 0
	o = aH
	G = base.B2i32(b1&1 == aH)
	goto s
t:
	if G != 0 {
		J = f
		p = o
		K = G
		L = j
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj == 0 {
		J = f
		p = o
		K = aj
		L = j
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = b3
	s = aj
	t = e + 12
	goto u
v:
	m.StepsLeft = b - 1
	b5 = Fn9388(m, s, H, t)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b6 = m.G1
	if b6 == aI {
		Y = i
		Z = H
		aa = o
		ab = s
		ac = t
		ad = aI
		goto a
	}
	I = b5
	goto w
x:
	aJ = base.B2i32(I == 0)
	if I == 0 {
		J = aJ
		p = o
		K = s
		L = t
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = aJ
	aL = b8
	goto y
z:
	aO = J
	aP = p
	goto C
A:
	aN = p
	goto B
D:
	O = e + 8
	P = e + 4
	goto E
F:
	m.StepsLeft = b - 1
	cc = Fn8431(m, c, u, B, O, P)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		Y = i
		Z = O
		aa = u
		ab = P
		ac = N
		ad = 2
		goto a
	}
	am = cc
	goto G
H:
	switch am {
	case 0:
		a1 = i
		goto P
	case 1:
		aZ = i
		goto M
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = cf
	goto I
J:
	an = 0
	ch = m.G1
	if ch == 2 {
		goto ah
	}
	k = c
	l = B
	w = Q
	aQ = an
	aR = an
ai:
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	x = an
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	d = aQ
	R = aR
am:
	cB = m.G1
	if cB == 0 {
		goto an
	}
	S = R
ao:
	cD = m.G1
	aU = 0
	if base.B2i32(cD == aU)|base.B2i32(x == aU) != 0 {
		goto ap
	}
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	aV = S
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	y = l
	z = aV
au:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(x == 1) != 0 {
		goto av
	}
	ao = k
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	T = ao
ay:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(x == 2) != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	ap = T
	aq = y
	ar = z
aC:
	cQ = m.G1
	if cQ == 0 {
		goto aD
	}
	as = ap
	aY = aq
aE:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(x == 3) != 0 {
		goto aF
	}
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
aI:
	c3 = m.G1
	if c3 == 1 {
		Y = Q
		Z = O
		aa = am
		ab = P
		ac = N
		ad = 3
		goto a
	}
	goto K
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	co = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = cm
	l = cq
	w = cn
	aQ = co
	aR = cp
	goto ai
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = X
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = W
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	goto aI
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	x = cx
	goto ak
al:
	cz = m.G0
	aS = cz - 48
	m.G0 = aS
	m.StepsLeft = b - 1
	cA = Fn9969(m, l)
	a = m.M
	b = m.StepsLeft
	d = aS
	R = cA
	goto am
an:
	if R != 0 {
		aV = R
		goto as
	}
	aT = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	cC = Fn9968(m, l)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		ap = k
		aq = l
		ar = aT
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	S = aT
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8387(m, S, w, 25210126, d)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		U = k
		V = l
		W = S
		X = 0
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cH = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	cI = Fn9938(m, l)
	a = m.M
	b = m.StepsLeft
	y = cI
	z = cH
	goto au
av:
	m.StepsLeft = b - 1
	cK = Fn10562(m, k)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cL = m.G1
	if cL == aW {
		U = k
		V = y
		W = z
		X = aW
		goto b
	}
	ao = cK
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	T = d + 32
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8387(m, z, w, 25366614, T)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		U = T
		V = y
		W = z
		X = 2
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	aX = Fn9938(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	as = d + 16
	aY = aX
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8387(m, ar, w, 25209980, as)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		U = as
		V = aY
		W = ar
		X = 3
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = c6
	goto O
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return a1
}
func Fn10673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, az, c, d int32
	var n, P, Q, R, S, aA, aB, aC, aD, aE, aF, aG, o, aH, T, w int32
	var aI, x, U, aJ, V, aK, W, X, Y, Z, p, q, y, z, A, B int32
	var aL, aa, C, aM, aN, aO, aP, aQ, i, aR, aS, aT, aU, aV, aW, D int32
	var r, s, t, ab, ac, aX, aY, aZ, a0, a1, a2, a3, E, a4, a5, F int32
	var g, G, a6, ad, a7, a8, ae, a9, af, ag, H, u, I, ba, J, bb int32
	var bc, l, bd, ah, ai, aj, ak, be, bf, bg, bh, bi, bj, j, bk, bl int32
	var bm, al, bn, e, bo, am, bp, bq, K, br, bs, bt, bu, v, an, bv int32
	var L, N, O, bw, bx, by, bz, bA, bB, h, bC, bD, bE int32
	var bF, bG, bH int64
	k = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	c = l0
	d = l1
	n = l2
	P = k
	Q = k
	R = k
	S = k
i:
	aA = m.G1
	if aA == 2 {
		goto j
	}
	o = k
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	q = n
	y = P
	z = Q
	A = R
	B = S
m:
	aL = m.G1
	aa = 0
	if base.B2i32(aL == aa)|base.B2i32(o == aa) != 0 {
		goto n
	}
	e = q
o:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	K = d
s:
	br = m.G1
	if br == 0 {
		goto t
	}
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
b:
	bu = m.G1
	if bu == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
h:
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
	c = at
	d = az
	n = au
	P = av
	Q = aw
	R = ax
	S = ay
	goto i
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto k
l:
	T = n & 268435456
	if T != 0 {
		goto y
	}
	w = 67108864
z:
	if d != 0 {
		goto A
	}
	W = 1
B:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&256 == X {
		p = X
		goto d
	}
	Z = 1
	if c == 0 {
		p = Z
		goto d
	}
	if c&3 != 0 {
		p = Z
		goto d
	}
	p = base.B2i32(Y&30 != 2)
d:
	q = p
	y = W
	z = w
	A = T
	B = n&1677197312 | w
	goto m
y:
	w = 335544321
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, _consts[111]))
	if d&3 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&31 != 26 {
		goto e
	}
	if x&127002 == 53274 {
		goto e
	}
	if x&131072 != 0 {
		goto C
	}
	U = 1610612736
D:
	V = U
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aI+V&524287*20+16))))
	W = aK + 1
	goto B
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = aJ
	goto E
C:
	U = 1879048193
	goto D
n:
	C = 0
	aM = m.G1
	if aM == 2 {
		goto F
	}
	D = c
	r = B
	s = y
	t = q
	ab = C
	ac = C
G:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	E = C
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	g = ab
	G = ac
K:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(E == ad) != 0 {
		goto L
	}
	ae = s
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	H = r
	u = ae
	I = t
O:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(E == 1) != 0 {
		goto P
	}
	l = u
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		L = d
		N = q
		O = 0
		goto c
	}
	e = al
	goto o
F:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = aR
	r = aW
	s = aS
	t = aT
	ab = aU
	ac = aV
	goto G
g:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ak
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = G
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	al = 0
	goto f
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	E = a3
	goto I
J:
	a5 = m.G0
	F = a5 - 32
	m.G0 = F
	g = F
	G = F + 4
	goto K
L:
	m.StepsLeft = b - 1
	a7 = Fn9373(m, G, s)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		ah = r
		ai = s
		aj = t
		ak = 0
		goto g
	}
	ae = a7
	goto M
N:
	m.StepsLeft = b - 1
	af = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = af
	if t != 0 {
		goto S
	}
	ag = 53274
T:
	H = r & -1610612737
	u = af
	I = ag
	goto O
S:
	ag = 53530
	goto T
P:
	J = 1
	m.StepsLeft = b - 1
	bb = Fn5603(m, u, D, I, H, J, 36)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == J {
		ah = H
		ai = u
		aj = I
		ak = J
		goto g
	}
	l = bb
	goto Q
R:
	bF = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(l+28))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(l+20))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(l+12))) = bH
	m.G0 = g + 32
	al = l
	goto f
p:
	m.StepsLeft = b - 1
	Fn10658(m, d, 4948, e, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bp = m.G1
	if bp == am {
		L = d
		N = e
		O = am
		goto c
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	K = base.B2i32(e == 0)
	goto s
t:
	if K != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5611(m, c, e)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		L = K
		N = e
		O = 2
		goto c
	}
	goto b
w:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&31 != 26 {
		goto a
	}
	if v&127002 == 53274 {
		goto a
	}
	if A != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v & -131078
	m.StepsLeft = b
	return
a:
	an = c + 8
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = z | bv&66584576 | 1073741824
	goto x
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = v | 131072
	m.StepsLeft = b
	return
}
func Fn10691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a9, ba, bb, bc, bd, r, be, bf, bg, bh, bi, e, Z, aa, aI int32
	var ab, bj, bk, bl, bm, bn, bo, bp, f, bq, br, y, z, s, bs, aJ int32
	var bt, bu, c, bv, bw, l, n, bx, by, A, bz, bA, bB, bC, bD, B int32
	var bE, bF, bG, bH, ac, aK, ad, ae, bI, bJ, bK, bL, bM, bN, bO, C int32
	var bP, bQ, D, E, o, bR, aL, bS, bT, F, bU, aM, bV, G, H, bW int32
	var bX, aN, bY, I, bZ, b0, b1, aO, b2, af, ag, ah, ai, b3, b4, b5 int32
	var b6, b7, b8, J, b9, ca, cb, aP, aQ, cc, K, cd, p, ce, L, cf int32
	var aR, aj, N, cg, aS, ch, ci, cj, aT, ak, ck, cl, cm, q, cn, co int32
	var t, u, cp, cq, cr, al, O, cs, ct, P, cu, cv, cw, cx, cy, cz int32
	var am, cA, cB, cC, Q, an, ao, cD, cE, cF, cG, cH, cI, cJ, ap, cK int32
	var aU, cL, cM, aq, cN, aV, cO, cP, aW, aX, cQ, cR, cS, cT, cU, cV int32
	var ar, cW, cX, cY, cZ, c0, R, v, S, c1, aY, c2, c3, c4, c5, c6 int32
	var as, c7, c8, c9, T, k, aZ, da, db, dc, dd, de, df, dg, U, dh int32
	var di, at, d, dj, a0, au, dk, a1, dl, dm, V, dn, do, dp, W, dq int32
	var dr, a2, ds, av, dt, X, aw, du, dv, dw, a3, dx, ax, ay, az, dy int32
	var dz, dA, dB, dC, dD, aA, dE, dF, dG, a4, dH, aB, dI, dJ, dK, dL int32
	var dM, dN, aC, dO, dP, dQ, Y, aD, aE, dR, dS, dT, dU, dV, dW, dX int32
	var aF, dY, a5, dZ, d0, aG, d1, a6, d2, d3, a7, a8, d4, d5, d6, d7 int32
	var d8, d9, aH, ea, eb, ec, ed, ee, g, h, i, j, ef, eg, eh, ei int32
	var ej, ek, w, el, em, en int32
	x = 0
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	e = l0
	Z = l1
	aa = x
	aI = x
	ab = x
m:
	bj = m.G1
	if bj == 2 {
		goto n
	}
	f = x
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	z = Z
	s = aI
q:
	bs = m.G1
	aJ = 0
	if base.B2i32(bs == aJ)|base.B2i32(f == aJ) != 0 {
		goto r
	}
	c = z
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	l = aa
	n = ab
u:
	bx = m.G1
	if bx|n == 0 {
		goto v
	}
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	K = n
x:
	cd = m.G1
	if cd|K == 0 {
		R = c
		v = l
		S = K
		goto e
	}
	p = K
y:
	ce = m.G1
	if ce != 0 {
		goto z
	}
	L = base.B2i32(e == 0)
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	N = L
C:
	cg = m.G1
	if N != 0 {
		goto D
	}
	aS = 1
E:
	if aS != 0 {
		goto F
	}
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	ak = N
I:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	q = c
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	t = q
	u = ak
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	al = t
	O = u
f:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	P = al
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	R = P
	v = O
	S = p
e:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	aB = R
V:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	ee = m.G1
	if ee == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = be
	Z = bi
	aa = bf
	aI = bg
	ab = bh
	goto m
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = j
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	m.StepsLeft = b
	return 0
n:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto o
p:
	br = m.G0
	y = br - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	z = y + 12
	s = y
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn9974(m, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = z
		h = aa
		i = ab
		j = 0
		goto a
	}
	c = bt
	goto s
t:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l = bw
	n = base.B2i32(c == 0)
	goto u
v:
	if base.B2i32(c&14 == 2)&base.B2i32(174 < uint32(c)) != 0 {
		p = n
		goto y
	}
	R = c
	v = l
	S = n
	goto e
w:
	A = 0
	bz = m.G1
	if bz == 2 {
		goto Z
	}
	ac = l
	aK = A
	ad = A
	ae = A
aa:
	bI = m.G1
	if bI == 2 {
		goto ab
	}
	C = A
ac:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
	E = ac
	o = aK
ae:
	bR = m.G1
	aL = 0
	if base.B2i32(bR == aL)|base.B2i32(C == aL) != 0 {
		goto af
	}
	F = ae
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	G = E
	H = ad
ai:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(C == 1) != 0 {
		goto aj
	}
	I = G
ak:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(C == 2) != 0 {
		goto al
	}
	aO = I
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = 1
	cc = m.G1
	if cc == aQ {
		g = c
		h = l
		i = n
		j = aQ
		goto a
	}
	K = aP
	goto x
Z:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ac = bE
	aK = bH
	ad = bF
	ae = bG
	goto aa
c:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ai
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aP = 0
	goto g
ab:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	C = bO
	goto ac
ad:
	bQ = m.G0
	D = bQ - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	E = D + 12
	o = D
	goto ae
af:
	m.StepsLeft = b - 1
	bS = Fn9579(m, E)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		af = E
		ag = ad
		ah = ae
		ai = 0
		goto c
	}
	F = bS
	goto ag
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	G = aM
	H = bV
	goto ai
aj:
	m.StepsLeft = b - 1
	bX = Fn4568(m, G)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bY = m.G1
	if bY == aN {
		af = G
		ag = H
		ah = F
		ai = aN
		goto c
	}
	I = bX
	goto ak
al:
	m.StepsLeft = b - 1
	b0 = Fn9944(m, F, H, I, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		af = I
		ag = H
		ah = F
		ai = 2
		goto c
	}
	aO = b0
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.G0 = o + 16
	aP = base.B2i32(aO == 2)
	goto g
z:
	L = l
	goto A
B:
	if L != 0 {
		t = c
		u = L
		goto b
	}
	aR = e & 3
	if aR != 0 {
		t = c
		u = aR
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj&2048 != 0 {
		t = c
		u = aj
		goto b
	}
	N = base.B2i32(aj&16415 != 16389)
	goto C
D:
	aS = cg
	goto E
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
ap:
	goto G
ao:
	m.StepsLeft = b - 1
	Fn9522(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = N
		i = p
		j = 2
		goto a
	}
	goto ap
H:
	aT = base.B2i32(c == 0)
	if c == 0 {
		al = c
		O = aT
		goto f
	}
	ak = aT
	goto I
J:
	m.StepsLeft = b - 1
	cl = Fn10653(m, e, c, 10)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = c
		h = ak
		i = p
		j = 3
		goto a
	}
	q = cl
	goto K
L:
	co = base.B2i32(q == 10)
	if q == 10 {
		al = q
		O = co
		goto f
	}
	m.G0 = s + 16
	m.StepsLeft = b
	return q
M:
	m.StepsLeft = b - 1
	Fn5185(m, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		g = t
		h = u
		i = p
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	P = ct
	goto Q
R:
	cv = m.G1
	if cv == 2 {
		goto aq
	}
	Q = 25290526
	an = e
	ao = P
ar:
	cD = m.G1
	if cD == 2 {
		goto as
	}
	ap = 0
at:
	cK = m.G1
	aU = 0
	if base.B2i32(cK == aU)|base.B2i32(ap == aU) != 0 {
		goto au
	}
	aq = Q
av:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ap == 1) != 0 {
		goto aw
	}
ax:
	cP = m.G1
	if cP == 0 {
		goto ay
	}
az:
	cZ = m.G1
	if cZ == 1 {
		g = P
		h = O
		i = p
		j = 5
		goto a
	}
	goto S
aq:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	Q = cA
	an = cB
	ao = cC
	goto ar
h:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aX
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto az
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ap = cJ
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn9494(m, Q)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aW = Q
		aX = 0
		goto h
	}
	aq = cL
	goto av
aw:
	m.StepsLeft = b - 1
	Fn10693(m, aq, an, ao)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cO = m.G1
	if cO == aV {
		aW = aq
		aX = aV
		goto h
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aY = 0
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	T = 25268333
	k = 50
	aZ = aY
aB:
	da = m.G1
	if da == 2 {
		goto aC
	}
	U = aY
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	d = aZ
aF:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
	au = T
aH:
	dk = m.G1
	a1 = 0
	if base.B2i32(dk == a1)|base.B2i32(U == a1) != 0 {
		goto aI
	}
aJ:
	dm = m.G1
	if dm == 0 {
		goto aK
	}
	V = au
i:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	W = V
aM:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(U == 1) != 0 {
		goto aN
	}
	av = W
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	X = av
	aw = k
aQ:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(U == 2) != 0 {
		goto aR
	}
	a3 = X
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dH = m.G1
	if dH == 1 {
		g = R
		h = v
		i = S
		j = 6
		goto a
	}
	aB = a4
	goto V
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	T = c7
	k = c9
	aZ = c8
	goto aB
d:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = az
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = d
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	a4 = 0
	goto j
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	U = dg
	goto aD
aE:
	di = m.G0
	at = di - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 1610612736
	d = at
	goto aF
aG:
	if T != 0 {
		V = T
		goto i
	}
	a0 = 25404089
	if k == 0 {
		V = a0
		goto i
	}
	au = a0
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5077(m, 25298835, 755, 25209256, 25342279)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		ax = au
		ay = k
		az = 0
		goto d
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = do
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dp)
	W = d + 4
	goto aM
aN:
	m.StepsLeft = b - 1
	dr = Fn9482(m, W)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	ds = m.G1
	if ds == a2 {
		ax = W
		ay = k
		az = a2
		goto d
	}
	av = dr
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	X = d + 4
	aw = d + 30
	goto aQ
aR:
	m.StepsLeft = b - 1
	dv = Fn9456(m, 28507696, X, aw)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		ax = X
		ay = aw
		az = 2
		goto d
	}
	a3 = dv
	goto aS
aT:
	m.G0 = d + 32
	a4 = a3
	goto j
W:
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	Y = aB
	aD = e
	aE = v
aV:
	dR = m.G1
	if dR == 2 {
		goto aW
	}
	aF = 0
aX:
	dY = m.G1
	a5 = 0
	if base.B2i32(dY == a5)|base.B2i32(aF == a5) != 0 {
		goto aY
	}
	aG = Y
aZ:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aF == 1) != 0 {
		goto a0
	}
a1:
	d3 = m.G1
	if d3 == 0 {
		goto a2
	}
a3:
	ed = m.G1
	if ed == 1 {
		g = aB
		h = v
		i = S
		j = 7
		goto a
	}
	goto X
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aC)))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Y = dO
	aD = dP
	aE = dQ
	goto aV
k:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = a8
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = a7
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto a3
aW:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aF = dX
	goto aX
aY:
	m.StepsLeft = b - 1
	dZ = Fn5099(m, Y, aD, aE)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a7 = Y
		a8 = 0
		goto k
	}
	aG = dZ
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5215(m, aG)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	d2 = m.G1
	if d2 == a6 {
		a7 = aG
		a8 = a6
		goto k
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10701(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bU, bV, bW, bX, bY, l, bZ, b0, b1, b2, b3, b4, e, aW, aX int32
	var ah, aY, ai, b5, b6, b7, b8, b9, ca, cb, i, cc, cd, aZ, a0, N int32
	var c, O, ce, a1, cf, a2, a3, cg, ch, ci, cj, ck, a4, cl, cm, aj int32
	var ak, cn, co, cp, cq, cr, cs, ct, al, cu, cv, n, cw, a5, cx, cy int32
	var am, cz, a6, cA, cB, a7, cC, a8, a9, cD, ba, bb, cE, cF, cG, cH int32
	var cI, cJ, bc, cK, cL, cM, bd, cN, d, cO, be, bf, z, P, A, cP int32
	var Q, R, an, cQ, S, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0 int32
	var ao, T, bg, ap, bh, c1, c2, c3, c4, c5, c6, c7, aq, c8, bi, ar int32
	var as, at, c9, bj, da, db, o, dc, bk, dd, de, bl, au, df, bm, dg int32
	var dh, bn, bo, bp, di, dj, dk, dl, dm, dn, C, do, dp, dq, bq, br int32
	var dr, bs, av, U, f, ds, bt, dt, j, V, du, dv, W, dw, dx, dy int32
	var dz, dA, D, dB, dC, dD, dE, dF, E, p, bu, bv, aw, dG, dH, dI int32
	var dJ, dK, dL, dM, X, dN, dO, bw, dP, dQ, ax, g, dR, Y, dS, bx int32
	var dT, dU, Z, dV, dW, aa, dX, dY, by, dZ, ay, d0, d1, d2, az, aA int32
	var aB, d3, bz, d4, d5, d6, aC, aD, aE, aF, aG, d7, d8, d9, ea, eb int32
	var ec, F, ed, ee, ef, eg, eh, ei, ej, bA, aH, ek, bB, bC, ab, G int32
	var q, el, em, en, H, eo, ep, bD, bE, eq, bF, er, es, et, eu, ev int32
	var bG, ew, ex, I, bH, ey, ez, eA, eB, eC, eD, eE, bI, eF, eG, aI int32
	var eH, bJ, eI, eJ, bK, eK, eL, eM, eN, eO, eP, eQ, bL, eR, eS, eT int32
	var bM, eU, bN, aJ, eV, aK, eW, ac, eX, eY, eZ, e0, e1, J, e2, e3 int32
	var e4, e5, e6, K, r, bO, bP, aL, e7, e8, e9, fa, fb, fc, fd, ad int32
	var fe, ff, bQ, fg, fh, aM, h, fi, ae, fj, bR, fk, fl, af, fm, fn int32
	var ag, fo, fp, bS, fq, aN, fr, fs, ft, aO, aP, aQ, fu, bT, fv, fw int32
	var fx, aR, aS, aT, aU, aV, fy, fz, fA, fB, fC, fD, L, fE, fF, fG int32
	var fH, fI, s, t, u, v, w, x, fJ, fK, fL, fM, fN, fO, y, fP int32
	var fQ, fR int32
	_, _ = d4, fv
	k = 0
	bU = m.G1
	if bU == 2 {
		goto o
	}
	e = l0
	aW = k
	aX = k
	ah = k
	aY = k
	ai = k
p:
	b5 = m.G1
	if b5 == 2 {
		goto q
	}
	i = k
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
	N = aW
	c = aX
	O = aY
t:
	ce = m.G1
	if N != 0 {
		goto u
	}
	a1 = 1
v:
	if a1 == 0 {
		goto b
	}
	cf = m.G1
	a2 = 0
	if base.B2i32(cf == a2)|base.B2i32(i == a2) != 0 {
		goto w
	}
	d = O
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	z = N
	P = ah
	A = ai
z:
	cP = m.G1
	if cP == 0 {
		goto A
	}
	R = z
	an = P
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	bs = A
D:
	av = R
	U = an
	f = bs
e:
	ds = m.G1
	if ds == 0 {
		goto E
	}
	j = e
	V = av
F:
	du = m.G1
	if du == 0 {
		goto G
	}
H:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	eh = m.G1
	if eh == 0 {
		goto b
	}
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	ab = j
	G = V
	q = U
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	H = ab
O:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto P
	}
	bD = base.B2i32(H == 2)
Q:
	if bD != 0 {
		goto R
	}
	bE = 1
S:
	if bE != 0 {
		goto T
	}
	aJ = G
U:
	eV = m.G1
	if eV == 0 {
		goto V
	}
	aK = H
W:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
b:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bZ
	aW = b3
	aX = b4
	ah = b0
	aY = b1
	ai = b2
	goto p
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = x
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(y))) = s
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = w
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 24
	m.StepsLeft = b
	return
q:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	i = cb
	goto r
s:
	cd = m.G0
	aZ = cd - 48
	m.G0 = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	N = base.B2i32(a0 == 0)
	c = aZ
	O = a0
	goto t
u:
	a1 = ce
	goto v
w:
	a3 = 0
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	aj = O
	ak = a3
ab:
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	al = a3
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
	n = aj
af:
	cw = m.G1
	a5 = 0
	if base.B2i32(cw == a5)|base.B2i32(al == a5) != 0 {
		goto ag
	}
	am = ak
ah:
	cz = m.G1
	if am != 0 {
		goto ai
	}
	a6 = 1
aj:
	if a6 != 0 {
		goto ak
	}
	a9 = n
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		s = e
		t = N
		u = ah
		v = O
		w = ai
		x = 0
		goto a
	}
	d = bd
	goto x
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cm = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aj = cl
	ak = cm
	goto ab
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bb
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	bd = 0
	goto f
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	al = ct
	goto ad
ae:
	m.StepsLeft = b - 1
	cv = Fn9938(m, aj)
	a = m.M
	b = m.StepsLeft
	n = cv
	goto af
ag:
	m.StepsLeft = b - 1
	cx = Fn9660(m, n)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ba = ak
		bb = 0
		goto g
	}
	am = cx
	goto ah
ai:
	a6 = cz
	goto aj
ak:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(al == 1) != 0 {
		goto an
	}
	a8 = n
ao:
	a9 = a8
	goto al
an:
	m.StepsLeft = b - 1
	cB = Fn9645(m, n)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cC = m.G1
	if cC == a7 {
		ba = am
		bb = a7
		goto g
	}
	a8 = cB
	goto ao
am:
	bd = a9
	goto f
y:
	be = 2
	bf = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = bf
	P = base.B2i32(bf == be)
	A = be
	goto z
A:
	if P != 0 {
		av = z
		U = P
		f = A
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q == 0 {
		av = z
		U = Q
		f = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	R = c + 32
	an = Q
	goto B
C:
	S = 0
	cR = m.G1
	if cR == 2 {
		goto ap
	}
	ao = 25264308
	T = R
	bg = S
	ap = S
	bh = S
aq:
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	aq = S
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	as = bg
	at = bh
au:
	c9 = m.G1
	bj = 0
	if base.B2i32(c9 == bj)|base.B2i32(aq == bj) != 0 {
		goto av
	}
	o = as
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	au = ap
ay:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aq == 1) != 0 {
		goto az
	}
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = 1
	dr = m.G1
	if dr == br {
		s = e
		t = R
		u = an
		v = d
		w = A
		x = br
		goto a
	}
	bs = bq
	goto D
ap:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ao = cW
	T = c0
	bg = cX
	ap = cY
	bh = cZ
	goto aq
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bp
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = at
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	bq = 0
	goto h
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aq = c7
	goto as
at:
	bi = m.G0
	ar = bi - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = T
	as = bi
	at = ar
	goto au
av:
	m.StepsLeft = b - 1
	da = Fn9516(m, 120)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		bn = as
		bo = ap
		bp = 0
		goto i
	}
	o = da
	goto aw
ax:
	bk = o + 16
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dd&32 != 0 {
		goto aC
	}
	bl = bk
aD:
	au = bl
	goto ay
aC:
	de = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = de
	goto aD
az:
	m.StepsLeft = b - 1
	Fn9367(m, o, au, ao, T)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dg = m.G1
	if dg == bm {
		bn = o
		bo = au
		bp = bm
		goto i
	}
	goto aA
aB:
	m.G0 = at + 16
	bq = o
	goto h
E:
	bt = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dt = *(*int32)(unsafe.Add(a, _consts[104]))
	j = bt
	V = base.B2i32(bt != dt)
	goto F
G:
	if V != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto H
I:
	W = 0
	dw = m.G1
	if dw == 2 {
		goto aE
	}
	E = 25387865
	p = c
	bu = W
	bv = W
	aw = W
aF:
	dG = m.G1
	if dG == 2 {
		goto aG
	}
	X = W
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	ax = bu
	g = bv
aJ:
	dR = m.G1
	if dR == 0 {
		goto aK
	}
	Y = ax
aL:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(X == bx) != 0 {
		goto aM
	}
	Z = Y
aN:
	dV = m.G1
	if dV == 0 {
		goto aO
	}
	aa = aw
aP:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
	ay = p
aR:
	d0 = m.G1
	if d0 == 0 {
		goto aS
	}
	az = E
	aA = ay
	aB = Z
aT:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(X == 2) != 0 {
		goto aU
	}
j:
	d6 = m.G1
	if d6 == 0 {
		goto aV
	}
k:
	eg = m.G1
	if eg == 1 {
		s = j
		t = V
		u = U
		v = d
		w = f
		x = 2
		goto a
	}
	goto J
aE:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dB
	p = dF
	bu = dC
	bv = dD
	aw = dE
	goto aF
c:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aG
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aF
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	goto k
aG:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	X = dM
	goto aH
aI:
	dO = m.G0
	bw = dO - 16
	m.G0 = bw
	m.StepsLeft = b - 1
	dP = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	ax = base.B2i32(dQ == 2)
	g = bw
	goto aJ
aK:
	if ax != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	Y = g + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	dT = Fn11103(m, Y)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aC = E
		aD = p
		aE = Y
		aF = aw
		aG = 0
		goto c
	}
	Z = dT
	goto aN
aO:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = dW
	goto aP
aQ:
	m.StepsLeft = b - 1
	dY = Fn5049(m, 0, Z, aa, E, p)
	a = m.M
	b = m.StepsLeft
	by = 1
	dZ = m.G1
	if dZ == by {
		aC = E
		aD = p
		aE = Z
		aF = aa
		aG = by
		goto c
	}
	ay = dY
	goto aR
aS:
	d1 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	d2 = *(*int32)(unsafe.Add(a, _consts[113]))
	az = d1
	aA = d2
	aB = g + 12
	goto aT
aU:
	bz = 1
	m.StepsLeft = b - 1
	d4 = Fn10958(m, az, aA, bz, aB)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bz {
		aC = az
		aD = aA
		aE = aB
		aF = aa
		aG = 2
		goto c
	}
	goto j
aV:
	m.G0 = g + 16
	goto k
L:
	if j == 0 {
		goto aW
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ej&8220 != 0 {
		goto aX
	}
	bB = j
aY:
	bC = bB
aZ:
	ab = bC
	G = 2
	q = c + 47
	goto M
aW:
	bC = 0
	goto aZ
aX:
	bA = j
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ek&8220 != 0 {
		bA = aH
		goto a0
	}
	bB = aH
	goto aY
N:
	m.StepsLeft = b - 1
	em = Fn10564(m, ab, q, 4924)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		s = ab
		t = G
		u = q
		v = d
		w = f
		x = 3
		goto a
	}
	H = em
	goto O
P:
	bD = q
	goto Q
R:
	bE = eo
	goto S
T:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(i == 4) != 0 {
		goto a1
	}
	bN = G
a2:
	aJ = bN
	goto U
a1:
	bF = 0
	er = m.G1
	if er == 2 {
		goto a3
	}
	I = H
	bH = bF
a4:
	ey = m.G1
	if ey == 2 {
		goto a5
	}
	bI = bF
a6:
	eF = m.G1
	if eF == 0 {
		goto a7
	}
	aI = bH
a8:
	eH = m.G1
	bJ = 0
	if base.B2i32(eH == bJ)|base.B2i32(bI == bJ) != 0 {
		goto a9
	}
	bK = I
ba:
	eK = m.G1
	if eK == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eU = m.G1
	if eU == 1 {
		s = H
		t = G
		u = q
		v = d
		w = f
		x = 4
		goto a
	}
	bN = bM
	goto a2
a3:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bG)))
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	I = ew
	bH = ex
	goto a4
bc:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = I
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aI
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bM = 0
	goto l
a5:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bI = eE
	goto a6
a7:
	m.StepsLeft = b - 1
	eG = Fn7584(m, I)
	a = m.M
	b = m.StepsLeft
	aI = eG
	goto a8
a9:
	m.StepsLeft = b - 1
	eI = Fn9515(m, aI, I)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bc
	}
	bK = eI
	goto ba
bb:
	bM = bK
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	aK = c + 16
	goto W
X:
	ac = 0
	eX = m.G1
	if eX == 2 {
		goto bd
	}
	K = 25387821
	r = aK
	bO = ac
	bP = ac
	aL = ac
be:
	e7 = m.G1
	if e7 == 2 {
		goto bf
	}
	ad = ac
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
	aM = bO
	h = bP
bi:
	fi = m.G1
	if fi == 0 {
		goto bj
	}
	ae = aM
bk:
	fj = m.G1
	bR = 0
	if base.B2i32(fj == bR)|base.B2i32(ad == bR) != 0 {
		goto bl
	}
	af = ae
bm:
	fm = m.G1
	if fm == 0 {
		goto bn
	}
	ag = aL
bo:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(ad == 1) != 0 {
		goto bp
	}
	aN = r
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	aO = K
	aP = aN
	aQ = af
bs:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(ad == 2) != 0 {
		goto bt
	}
m:
	fx = m.G1
	if fx == 0 {
		goto bu
	}
n:
	fH = m.G1
	if fH == 1 {
		s = aK
		t = aJ
		u = q
		v = d
		w = f
		x = 5
		goto a
	}
	goto b
bd:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	e3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = e2
	r = e6
	bO = e3
	bP = e4
	aL = e5
	goto be
d:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aV
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aU
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	goto n
bf:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ad = fd
	goto bg
bh:
	ff = m.G0
	bQ = ff - 16
	m.G0 = bQ
	m.StepsLeft = b - 1
	fg = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	aM = base.B2i32(fh == 2)
	h = bQ
	goto bi
bj:
	if aM != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	ae = h + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	fk = Fn11103(m, ae)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		aR = K
		aS = r
		aT = ae
		aU = aL
		aV = 0
		goto d
	}
	af = fk
	goto bm
bn:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = fn
	goto bo
bp:
	m.StepsLeft = b - 1
	fp = Fn5049(m, 0, af, ag, K, r)
	a = m.M
	b = m.StepsLeft
	bS = 1
	fq = m.G1
	if fq == bS {
		aR = K
		aS = r
		aT = af
		aU = ag
		aV = bS
		goto d
	}
	aN = fp
	goto bq
br:
	fs = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aN
	ft = *(*int32)(unsafe.Add(a, _consts[113]))
	aO = fs
	aP = ft
	aQ = h + 12
	goto bs
bt:
	bT = 1
	m.StepsLeft = b - 1
	fv = Fn10958(m, aO, aP, bT, aQ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bT {
		aR = aO
		aS = aP
		aT = aQ
		aU = ag
		aV = 2
		goto d
	}
	goto m
bu:
	m.G0 = h + 16
	goto n
Y:
	m.G0 = c + 48
	goto Z
}
func Fn10819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, P, Q, R, S, T, e, U, V, W, X, Y, Z, c, p, f int32
	var q, E, F, aa, ab, ac, ad, ae, af, ag, g, ah, ai, G, i, b int32
	var aj, H, I, J, r, ak, K, al, am, B, an, s, ao, ap, j, aq int32
	var ar, t, as, at, L, au, k, av, N, aw, ax, u, ay, az, aA, v int32
	var aB, w, aC, aD, aE, O, x, y, aF, z, C, aG, aH, aI, l, n int32
	var o, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR int32
	var D, aS, aT, aU int64
	A = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	c = l0
	p = l1
	f = l2
	q = l3
	E = A
	F = A
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = A
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	i = E
	b = F
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	r = i
l:
	ak = m.G1
	K = 0
	if base.B2i32(ak == K)|base.B2i32(g == K) != 0 {
		goto m
	}
	B = r
n:
	an = m.G1
	if an != 0 {
		goto o
	}
	s = base.B2i32(B != 10)
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	j = s
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
	t = j
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	k = t
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	N = k
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	u = N
z:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	v = u
B:
	aB = m.G1
	if base.B2i32(aB == 0)&base.B2i32(v != 10) != 0 {
		x = c
		y = v
		goto b
	}
	w = v
c:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	O = c
D:
	x = O
	y = w
b:
	aF = m.G1
	if aF == 0 {
		goto E
	}
	z = x
	C = y
d:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	m.StepsLeft = d
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = U
	p = Z
	f = V
	q = W
	E = X
	F = Y
	goto f
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = d
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	ai = m.G0
	G = ai + -64
	m.G0 = G
	i = base.B2i32(c == 0)
	b = G
	goto j
k:
	if i != 0 {
		z = c
		C = i
		goto d
	}
	if c&3 != 0 {
		z = c
		C = i
		goto d
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+53)) = uint16(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(H)
	D = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(D)
	I = 524287
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = int32(uint32(base.I32_wrap_i64(D))>>8) & I
	J = base.I32_wrap_i64(int64(uint64(D)>>27)) & I
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	aS = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	r = b + 40
	goto l
m:
	m.StepsLeft = d - 1
	al = Fn10820(m, c, f, r)
	a = m.M
	d = m.StepsLeft
	am = m.G1
	if am == 1 {
		l = c
		n = r
		o = 0
		goto a
	}
	B = al
	goto n
o:
	s = B
	goto p
q:
	if s != 0 {
		x = c
		y = s
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ap&31 - 1
	goto r
s:
	switch j {
	case 0:
		w = j
		goto c
	case 1, 2:
	default:
		N = j
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	aT = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	t = b + 24
	goto t
u:
	m.StepsLeft = d - 1
	at = Fn10821(m, c, f, t)
	a = m.M
	d = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		l = c
		n = t
		o = L
		goto a
	}
	k = at
	goto v
w:
	if k == 10 {
		w = k
		goto c
	}
	x = c
	y = k
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	aU = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	u = b + 8
	goto z
A:
	m.StepsLeft = d - 1
	az = Fn10822(m, c, p, f, u)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		l = c
		n = u
		o = 2
		goto a
	}
	v = az
	goto B
C:
	m.StepsLeft = d - 1
	aD = Fn10823(m, c, p, f, q)
	a = m.M
	d = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		l = c
		n = w
		o = 3
		goto a
	}
	O = aD
	goto D
E:
	m.G0 = b - -64
	m.StepsLeft = d
	return
F:
	m.StepsLeft = d - 1
	Fn5185(m, z)
	a = m.M
	d = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		l = z
		n = C
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, n, c int32
	var d, f, H, I, t, af, ag, ah, ai, aj, ak, al, o, am, u, J int32
	var K, i, an, p, q, ao, L, ap, aq, r, ar, s, as, N, h, at int32
	var v, j, au, w, av, aw, k, ax, ay, O, az, aA, P, aB, aC, Q int32
	var x, y, z, aD, aE, aF, A, aG, R, S, aH, B, C, D, E, F int32
	var G, aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ int32
	l = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	n = l0
	c = l1
	d = l2
	f = l3
	H = l
	I = l
	t = l
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	o = l
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	p = H
	q = I
j:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(o == L) != 0 {
		goto k
	}
	r = p
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	s = base.B2i32(r != -1)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	v = r
	j = q
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	k = v
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	x = d
	y = f
	z = k
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	A = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	R = z
x:
	S = R
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = Y
	c = ae
	d = Z
	f = aa
	H = ab
	I = ac
	t = ad
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
	m.StepsLeft = b
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto h
i:
	u = 0
	J = base.B2i32(c == u) | base.B2i32(c&3 != u)
	if J == u {
		goto A
	}
	switch c {
	case 0:
		i = 28506244
		goto a
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	if c&1 != 0 {
		goto D
	}
	K = 28507740
E:
	i = K
a:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	p = an
	q = J
	goto j
A:
	i = c + 4
	goto a
C:
	i = 28506240
	goto a
B:
	i = 28506236
	goto a
D:
	K = 28506172
	goto E
k:
	m.StepsLeft = b - 1
	ap = Fn10985(m, n, p, c, d, f)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = f
		D = p
		E = q
		F = t
		G = 0
		goto c
	}
	r = ap
	goto l
m:
	s = t
	goto n
o:
	if s != 0 {
		S = r
		goto y
	}
	if q == 0 {
		goto F
	}
	switch c {
	case 0:
		h = 28506244
		goto b
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if c&1 != 0 {
		goto I
	}
	N = 28507740
J:
	h = N
b:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	v = h
	j = at
	goto p
F:
	h = c + 4
	goto b
H:
	h = 28506240
	goto b
G:
	h = 28506236
	goto b
I:
	N = 28506172
	goto J
q:
	w = 1
	m.StepsLeft = b - 1
	av = Fn10853(m, j, d, 0, w)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == w {
		B = d
		C = f
		D = v
		E = j
		F = s
		G = w
		goto c
	}
	k = av
	goto r
s:
	if k == 0 {
		goto d
	}
	if f == 0 {
		goto K
	}
L:
	O = 8
	az = *(*int32)(unsafe.Add(a, uint32(k+O)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	m.StepsLeft = b
	return base.B2i32(aA&15 != O)
d:
	if f != 0 {
		goto M
	}
	P = 0
N:
	aB = base.B2i32(d&1 == 0)
	if d&1 == 0 {
		goto O
	}
	Q = d<<8 | 14
P:
	x = Q
	y = P
	z = aB
	goto t
K:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ay&8 != 0 {
		goto d
	}
	goto L
M:
	P = 6
	goto N
O:
	m.StepsLeft = b - 1
	aC = Fn9959(m, d)
	a = m.M
	b = m.StepsLeft
	Q = aC
	goto P
u:
	m.StepsLeft = b - 1
	aE = Fn10986(m, n, j, c, x, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		B = x
		C = y
		D = z
		E = j
		F = s
		G = 2
		goto c
	}
	A = aE
	goto v
w:
	R = base.B2i32(A != 10) & base.B2i32(A&-3 != 0)
	goto x
z:
	m.StepsLeft = b
	return S
}
func Fn10895(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aW, aX, aY, aZ, a0, l, a1, a2, a3, a4, a5, c, f, ab, u int32
	var ac, a6, a7, a8, a9, ba, bb, bc, e, bd, be, ad, n, o, bf, v int32
	var ae, p, g, bg, af, bh, ag, ah, bi, bj, bk, bl, bm, ai, bn, bo int32
	var w, aj, bp, bq, br, bs, bt, bu, bv, L, bw, bx, q, by, ak, bz int32
	var al, bA, bB, N, bC, O, bD, bE, am, bF, an, bG, ao, ap, bH, bI int32
	var bJ, bK, bL, bM, aq, bN, bO, bP, ar, bQ, h, bR, as, bS, bT, bU int32
	var bV, bW, bX, x, y, bY, z, bZ, r, b0, b1, b2, b3, b4, A, b5 int32
	var b6, b7, b8, B, at, au, av, b9, ca, cb, cc, cd, ce, cf, aw, cg int32
	var ch, P, ax, ay, az, aA, aB, ci, C, cj, aC, D, aD, E, ck, aE int32
	var cl, aF, aG, aH, aI, aJ, cm, Q, R, cn, aK, S, co, cp, cq, cr int32
	var cs, ct, cu, cv, F, cw, cx, cy, cz, aL, cA, T, aM, cB, cC, G int32
	var U, aN, cD, V, aO, aP, cE, aQ, cF, cG, W, aR, X, Y, Z, cH int32
	var d, cI, aS, cJ, cK, aa, cL, aT, cM, aU, aV, H, I, cN, cO, cP int32
	var J, K, cQ, cR, cS, i, j, k, cT, cU, cV, cW, cX, cY, s, cZ int32
	var c0, c1 int32
	t = 0
	aW = m.G1
	if aW == 2 {
		goto l
	}
	c = l0
	f = l1
	ab = t
	u = t
	ac = t
m:
	a6 = m.G1
	if a6 == 2 {
		goto n
	}
	e = t
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	n = ab
	o = ac
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	p = n
	g = u
s:
	bg = m.G1
	if p != 0 {
		goto t
	}
	af = 1
u:
	if af == 0 {
		H = p
		I = g
		goto c
	}
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(e == ag) != 0 {
		goto v
	}
	h = p
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	x = h
	y = g
C:
	bY = m.G1
	if bY == 0 {
		goto D
	}
	z = y
E:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	aL = z
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	aU = x
	aV = aL
J:
	H = aU
	I = aV
c:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	cP = m.G1
	if cP == 0 {
		goto d
	}
	J = H
	K = I
b:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
d:
	cS = m.G1
	if cS == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = a1
	f = a5
	ab = a2
	u = a3
	ac = a4
	goto m
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = k
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	m.StepsLeft = b
	return
n:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = bc
	goto o
p:
	be = m.G0
	ad = be - 16
	m.G0 = ad
	n = base.B2i32(c == 0)
	o = ad
	goto q
r:
	if n != 0 {
		J = n
		K = u
		goto b
	}
	if c&3 != 0 {
		J = n
		K = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = base.B2i32(v&31 != 3)
	if v&31 != 3 {
		J = v
		K = ae
		goto b
	}
	p = base.B2i32(v&8192 == 0)
	g = ae
	goto s
t:
	af = bg
	goto u
v:
	ah = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	w = c
	aj = ah
Q:
	bp = m.G1
	if bp == 2 {
		goto R
	}
	L = ah
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	q = aj
U:
	by = m.G1
	if q != 0 {
		goto V
	}
	ak = 1
W:
	if ak != 0 {
		goto X
	}
	O = q
Y:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(L == 1) != 0 {
		goto Z
	}
	an = w
aa:
	bG = m.G1
	if bG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		i = p
		j = g
		k = 0
		goto a
	}
	h = ar
	goto w
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	bo = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	w = bn
	aj = bo
	goto Q
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ap
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	ar = 0
	goto e
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	L = bv
	goto S
T:
	bx = *(*int32)(unsafe.Add(a, _consts[114]))
	q = bx
	goto U
V:
	ak = by
	goto W
X:
	bz = m.G1
	al = 0
	if base.B2i32(bz == al)|base.B2i32(L == al) != 0 {
		goto ac
	}
	N = q
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
af:
	O = N
	goto Y
ac:
	m.StepsLeft = b - 1
	bA = Fn9951(m, 25302475, 17)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = q
		ap = 0
		goto f
	}
	N = bA
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[114])) = N
	goto af
Z:
	m.StepsLeft = b - 1
	bE = Fn10651(m, w, O)
	a = m.M
	b = m.StepsLeft
	am = 1
	bF = m.G1
	if bF == am {
		ao = O
		ap = am
		goto f
	}
	an = bE
	goto aa
ab:
	ar = an
	goto e
x:
	m.StepsLeft = b - 1
	Fn10895(m, h, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bS = m.G1
	if bS == as {
		i = h
		j = g
		k = as
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4365(m, h, 4993, f)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = h
		j = g
		k = 2
		goto a
	}
	goto A
B:
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	bX = *(*int32)(unsafe.Add(a, _consts[67]))
	x = bX
	y = bW
	goto C
D:
	if y != 0 {
		aL = y
		goto H
	}
	z = o + 12
	goto E
F:
	r = 0
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	B = z
	at = r
	au = r
	av = r
ah:
	b9 = m.G1
	if b9 == 2 {
		goto ai
	}
	aw = r
aj:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	aC = r
	D = at
	aD = au
	E = av
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	R = aD
an:
	cn = m.G1
	aK = 0
	if base.B2i32(cn == aK)|base.B2i32(aw == aK) != 0 {
		goto ao
	}
g:
	cp = m.G1
	if cp == 0 {
		goto ap
	}
h:
	cz = m.G1
	if cz == 1 {
		i = x
		j = z
		k = 3
		goto a
	}
	goto G
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = b5
	at = b8
	au = b6
	av = b7
	goto ah
aq:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = S
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto h
ai:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aw = cf
	goto aj
ak:
	ch = m.G0
	P = ch - 16
	m.G0 = P
	ax = *(*int32)(unsafe.Add(a, _consts[67]))
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	if ay != 0 {
		C = ay
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if aB == aA {
		C = aA
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	C = ci
i:
	cj = *(*int32)(unsafe.Add(a, uint32(ax+44)))
	aC = base.B2i32(C != cj)
	D = P
	aD = C
	E = ax
	goto al
am:
	if aC == 0 {
		goto ar
	}
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG != 0 {
		Q = aG
		goto j
	}
	m.StepsLeft = b - 1
	aH = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if aJ == aI {
		Q = aI
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	Q = cm
j:
	R = Q
	goto an
ar:
	aE = E + 48
	cl = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cl + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	goto g
ao:
	S = 0
	m.StepsLeft = b - 1
	Fn11442(m, R, E, S, S, B)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aq
	}
	goto g
ap:
	m.G0 = D + 16
	goto h
I:
	T = *(*int32)(unsafe.Add(a, uint32(x+716)))
	aM = T + 20
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if cB&1 == 0 {
		goto as
	}
	G = aM
at:
	U = G + 4
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if aN != 0 {
		goto au
	}
	Y = G
	Z = T
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	if cH != 0 {
		H = Y
		I = Z
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = *(*int32)(unsafe.Add(a, uint32(d+184)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if cI != aS {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d+188)))
	cK = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if cJ != cK {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10057(m, d, aS)
	a = m.M
	b = m.StepsLeft
k:
	aa = d + 48
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = cL - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT
	*(*int32)(unsafe.Add(a, uint32(o+12))) = aT
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cM == 0 {
		goto aw
	}
ax:
	aU = Y
	aV = Z
	goto J
as:
	cC = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = cC
	goto at
au:
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	V = cD
	aO = 0
	aP = aN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	aQ = cE + 4
	cF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cF != 10 {
		goto az
	}
	W = aP
aA:
	aR = V + 4
	X = aO + 1
	if uint32(X) < uint32(W) {
		V = aR
		aO = X
		aP = W
		goto ay
	}
	Y = aR
	Z = X
	goto av
az:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 10
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	W = cG
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto ax
K:
	m.StepsLeft = b - 1
	Fn4365(m, c, 4994, f)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = H
		j = I
		k = 4
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn10898(m, c, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		i = J
		j = K
		k = 5
		goto a
	}
	goto d
N:
	m.G0 = o + 16
	goto O
}
func Fn10936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ac, ad, ae, af, ag, k, ah, ai, aj, ak, c, d, L, N, al int32
	var am, an, ao, ap, aq, ar, e, as, O, f, l, at, P, Q, g, au int32
	var av, R, aw, ax, ay, az, aA, n, aB, aC, aD, aE, x, y, z, A int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, S, B, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, o, aV, aW, aX, aY, aZ, a0, C, a1, a2, h, T, U, a3 int32
	var a4, V, D, E, a5, W, a6, a7, X, a8, Y, F, i, p, a9, G int32
	var H, ba, bb, I, bc, Z, J, q, K, bd, be, bf, bg, bh, bi, j int32
	var aa, r, ab, s, t, u, bj, bk, bl, bm, bn, bo, v, bp, bq, br int32
	w = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	c = l0
	d = l1
	L = w
	N = w
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	e = w
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	f = L
	l = N
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	g = l
m:
	au = m.G1
	if au == 0 {
		goto n
	}
o:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(e == R) != 0 {
		goto p
	}
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
u:
	C = g
c:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	D = f
	E = C
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	i = D
	p = E
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	H = p
C:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	I = H
d:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	q = i
	K = I
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
I:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
b:
	bg = m.G1
	if bg == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = ah
	d = ai
	L = ak
	N = aj
	goto g
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	m.StepsLeft = b
	return
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = O
	l = base.B2i32(O == 0)
	goto k
l:
	if l != 0 {
		C = l
		goto c
	}
	P = f + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q - 1
	g = Q
	goto m
n:
	switch g {
	case 0:
	case 1:
		goto s
	default:
		C = g
		goto c
	}
	goto o
p:
	aw = m.G1
	if aw == 2 {
		goto M
	}
	x = 25298876
	y = 1026
	z = 25262776
	A = 25342697
N:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto O
	}
	S = 0
P:
	if base.B2i32(aF == 0)|base.B2i32(S == 0) != 0 {
		goto Q
	}
R:
	aO = m.G1
	if aO == 0 {
		goto S
	}
T:
	aY = m.G1
	if aY == 1 {
		s = f
		t = g
		u = 0
		goto a
	}
	goto q
M:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = aB
	y = aC
	z = aD
	A = aE
	goto N
U:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	goto T
O:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = aM
	goto P
Q:
	B = 0
	m.StepsLeft = b - 1
	Fn5078(m, x, y, z, A, B, B)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn5805(m, f, 48)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = h + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if a2&2097152 != 0 {
		goto e
	}
	if U == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a4 = a3 | 64
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a4)
e:
	V = c + 8
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	D = h
	E = V
	goto w
x:
	m.StepsLeft = b - 1
	Fn10934(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	a6 = m.G1
	if a6 == W {
		s = D
		t = E
		u = W
		goto a
	}
	goto y
z:
	X = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(d+X)))
	*(*int32)(unsafe.Add(a, uint32(c+X))) = a8
	Y = 16
	F = *(*int32)(unsafe.Add(a, uint32(d+Y)))
	*(*int32)(unsafe.Add(a, uint32(c+Y))) = F
	i = F
	p = base.B2i32(F == 0)
	goto A
B:
	if p != 0 {
		I = p
		goto d
	}
	G = i & 3
	if G != 0 {
		I = G
		goto d
	}
	H = G
	goto C
D:
	m.StepsLeft = b - 1
	Fn5611(m, c, i)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = i
		t = H
		u = 2
		goto a
	}
	goto E
F:
	Z = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	*(*int32)(unsafe.Add(a, uint32(c+Z))) = J
	q = J
	K = base.B2i32(J == 0)
	goto G
H:
	if K != 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5611(m, c, q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = q
		t = K
		u = 3
		goto a
	}
	goto b
K:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bi
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bh&3932160 | j&-3932161
	if j != aa {
		goto W
	}
X:
	goto L
W:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == j {
		goto Y
	}
	ab = r
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if j != r {
		j = r
		goto V
	}
	goto X
Y:
	ab = aa
	goto Z
}
func Fn11466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a7, a8, a9, ba, bb, c, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, H, T, g, au, av, aw, ax, ay, az, aA, aB, bn, bo, bp int32
	var bq, br, bs, bt, I, bu, U, bv, aC, aD, V, W, d, aE, aF, X int32
	var h, i, j, bw, aG, l, J, bx, Y, aH, by, Z, aa, bz, aI, n int32
	var o, bA, bB, K, bC, aJ, L, bD, bE, bF, bG, bH, ab, bI, bJ, bK int32
	var x, aK, aL, bL, bM, bN, bO, bP, bQ, bR, ac, bS, bT, bU, N, ad int32
	var bV, O, bW, bX, bY, p, q, y, aM, bZ, b0, b1, aN, z, aO, b2 int32
	var P, b3, aP, b4, b5, ae, b6, aQ, af, b7, b8, aR, b9, aS, A, ca int32
	var cb, aT, ag, cc, cd, aU, Q, ce, aV, aW, aX, cf, cg, ch, ci, cj int32
	var ck, ah, cl, cm, cn, aY, co, B, cp, aZ, cq, a0, a1, ai, a2, cr int32
	var cs, R, k, ct, a3, cu, cv, cw, cx, cy, C, D, E, F, G, cz int32
	var a4, cA, cB, a5, aj, ak, al, am, cC, cD, S, cE, cF, r, s, t int32
	var u, v, w, cG, a6, an, ao, ap, aq, ar, as, at, cH, cI, cJ, cK int32
	var cL, cM, e, cN, cO, cP int32
	f = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	H = l0
	T = l1
	g = l2
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
i:
	bn = m.G1
	if bn == 2 {
		goto j
	}
	I = f
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	aC = T
	aD = av
	V = ax
	W = ay
m:
	d = aC
	aE = au
	aF = aD
	X = aw
	h = az
	i = aA
	j = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto o
	}
	l = aE
	J = aF
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	n = J
	o = X
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	K = l
t:
	bC = m.G1
	aJ = 0
	if base.B2i32(bC == aJ)|base.B2i32(I == aJ) != 0 {
		goto u
	}
	B = K
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
	a0 = B
	a1 = n
x:
	ai = a0
	a2 = a1
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	R = ai
	k = a2
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	C = R
	D = o
	E = h
	F = i
	G = j
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		r = C
		s = k
		t = D
		u = E
		v = F
		w = G
		goto a
	}
	a5 = C
	aj = D
	ak = E
	al = F
	am = G
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	S = a5
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(I == 2) != 0 {
		goto I
	}
J:
	r = S
	s = k
	t = aj
	u = ak
	v = al
	w = am
a:
	cG = m.G1
	if cG == 0 {
		goto K
	}
b:
	m.StepsLeft = b
	return
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 44
	bb = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = bc
	T = bm
	g = bd
	au = be
	av = bf
	aw = bg
	ax = bh
	ay = bi
	az = bj
	aA = bk
	aB = bl
	goto i
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = at
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = as
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 44
	m.StepsLeft = b
	return
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bv = base.B2i32(U == 0)
	if U == 0 {
		goto b
	}
	aC = U
	aD = bv
	V = g + 16
	W = H + 28
	goto m
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	l = aG
	J = aG & 2
	goto p
q:
	if J != 0 {
		r = l
		s = J
		t = X
		u = h
		v = i
		w = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	by = base.B2i32(Y&aH == 0)
	if Y&aH == 0 {
		r = l
		s = by
		t = Y
		u = h
		v = i
		w = j
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if Z != 0 {
		goto L
	}
M:
	aI = *(*int32)(unsafe.Add(a, uint32(d+24)))
	n = aI
	o = base.B2i32(aI == 0)
	goto r
L:
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	bz = base.B2i32(aa != Z)
	if aa != Z {
		r = l
		s = bz
		t = aa
		u = h
		v = i
		w = j
		goto a
	}
	goto M
s:
	if o != 0 {
		ai = l
		a2 = n
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H+8)))
	K = bB
	goto t
u:
	L = 0
	bD = m.G1
	if bD == 2 {
		goto N
	}
	x = K
	aK = L
	aL = L
O:
	bL = m.G1
	if bL == 2 {
		goto P
	}
	ac = L
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	N = aK
	ad = aL
S:
	bV = m.G1
	if bV == 0 {
		goto T
	}
	p = x
	q = N
	y = ad
	aM = L
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	z = q
	aO = aM
W:
	b2 = m.G1
	if b2 == 0 {
		goto X
	}
	P = p
Y:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(ac == aP) != 0 {
		goto Z
	}
	ae = z
aa:
	b6 = m.G1
	if b6 == 0 {
		A = ae
		goto e
	}
	aQ = P
	af = ae
ab:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(ac == 1) != 0 {
		goto ac
	}
	aS = af
ad:
	A = aS
e:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	aT = A
af:
	ag = aT
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	aU = ag
ai:
	Q = aU
d:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	co = m.G1
	if co == 1 {
		an = K
		ao = n
		ap = o
		aq = h
		ar = i
		as = j
		at = 0
		goto c
	}
	B = aY
	goto v
N:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	x = bI
	aK = bJ
	aL = bK
	goto O
g:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aX
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aY = 0
	goto f
P:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ac = bR
	goto Q
R:
	bT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	N = 0
	ad = bU & 128
	goto S
T:
	if ad != 0 {
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bW = base.B2i32(O == 0)
	if O == 0 {
		Q = N
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	p = bY
	q = bX
	y = O
	aM = bW
	goto U
V:
	if p != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(q)))
		z = aN
		aO = base.B2i32(aN == p)
		goto W
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+84))))
	if b0&31 == 0 {
		ag = q
		goto ag
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q+36)))
	A = b1
	goto e
X:
	if aO != 0 {
		aQ = p
		af = z
		goto ab
	}
	P = (p - z) >> 2
	goto Y
Z:
	m.StepsLeft = b - 1
	b4 = Fn7129(m, y, P)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aV = P
		aW = z
		aX = 0
		goto g
	}
	ae = b4
	goto aa
ac:
	m.StepsLeft = b - 1
	b8 = Fn7127(m, y, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b9 = m.G1
	if b9 == aR {
		aV = aQ
		aW = af
		aX = aR
		goto g
	}
	aS = b8
	goto ad
ae:
	if A != 0 {
		Q = A
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aT = cb
	goto af
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	aU = cd
	goto ai
aj:
	aY = Q
	goto f
w:
	aZ = base.B2i32(B != n)
	if B != n {
		r = B
		s = aZ
		t = o
		u = h
		v = i
		w = j
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cq
	a1 = aZ
	goto x
z:
	cs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	R = ai & 4
	k = cs
	goto A
B:
	if R != 0 {
		a5 = R
		aj = o
		ak = h
		al = i
		am = j
		goto F
	}
	a3 = 12
	cu = *(*int32)(unsafe.Add(a, uint32(d+a3)))
	cv = *(*int32)(unsafe.Add(a, uint32(g+a3)))
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	cx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	C = cy
	D = cu
	E = cv
	F = cw
	G = cx
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32))(m, C, D, E, F, G)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cA = m.G1
	if cA == a4 {
		an = C
		ao = k
		ap = D
		aq = E
		ar = F
		as = G
		at = a4
		goto c
	}
	goto E
G:
	cD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	S = cD
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, S, g)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		an = S
		ao = k
		ap = aj
		aq = ak
		ar = al
		as = am
		at = 2
		goto c
	}
	goto J
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a6 != 0 {
		d = a6
		aE = r
		aF = s
		X = t
		h = u
		i = v
		j = w
		goto n
	}
	goto b
	goto b
}
func Fn12015(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a5, a6, a7, a8, a9, d, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, b, j, aq, ar, K, L, N, O, P, t, u, bl, bm, bn int32
	var bo, bp, bq, br, v, bs, bt, as, bu, w, g, bv, at, bw, au, av int32
	var x, aw, bx, by, ax, bz, k, l, y, z, q, r, s, bA, bB, ay int32
	var bC, A, B, C, bD, az, bE, bF, bG, bH, bI, D, bJ, bK, bL, bM int32
	var E, Q, R, S, bN, bO, bP, bQ, bR, bS, bT, bU, aA, aB, bV, bW int32
	var aC, bX, bY, bZ, b0, b1, b2, b3, F, b4, b5, b6, aD, b7, T, b8 int32
	var aE, aF, U, G, V, W, X, b9, ca, H, cb, cc, cd, ce, cf, n int32
	var cg, ch, ci, cj, ck, cl, I, Y, Z, aa, ab, aG, cm, cn, co, cp int32
	var cq, cr, cs, aH, ct, aI, h, aJ, cu, cv, ac, aK, aL, J, cw, aM int32
	var cx, cy, aN, i, cz, cA, cB, cC, cD, cE, cF, cG, o, cH, cI, cJ int32
	var aO, aP, cK, ad, cL, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, cM int32
	var a0, cN, cO, cP, cQ, cR, cS, cT, a1, cU, cV, cW, cX, cY, cZ, c0 int32
	var a2, c1, c2, p, ae, c3, a3, c4, c5, c6, c7, c8, c9, da, db, a4 int32
	var dc, dd, de, df, dg, dh, di, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, dj, dk, dl, dm, dn, do, e, dp, dq, dr int32
	var ds, dt int64
	_ = c4
	f = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	b = l0
	j = l1
	aq = f
	ar = f
	K = f
	L = f
	N = f
	O = f
	P = f
	t = f
	u = f
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	v = f
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	w = aq
	g = ar
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	k = j
	l = w
	y = K
	z = L
	q = N
	r = O
	s = P
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bD = m.G1
	az = 0
	if base.B2i32(bD == az)|base.B2i32(v == az) != 0 {
		goto o
	}
	T = y
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	aF = b
r:
	U = aF
	G = T
	V = A
	W = B
	X = C
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ad = U
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aQ = ad
	aR = k
	aS = l
	aT = G
	aU = V
	aV = q
	aW = r
	aX = s
	aY = W
	aZ = X
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 44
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
	bj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ba
	j = bk
	aq = bb
	ar = bc
	K = bd
	L = be
	N = bf
	O = bg
	P = bh
	t = bi
	u = bj
	goto f
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ap
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ao
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 44
	m.StepsLeft = c
	return 0
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto h
i:
	bt = m.G0
	as = bt - 16
	m.G0 = as
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bu != 41)
	g = as
	goto j
k:
	if w != 0 {
		aQ = b
		aR = j
		aS = w
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = t
		aZ = u
		goto y
	}
	at = b + 28
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bw + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aw = av - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	bx = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bx
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = b + 32
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	k = x
	l = av
	y = aw
	z = base.B2i32(bz != x)
	q = au
	r = by
	s = ax
	goto l
m:
	if z != 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bB == l {
		ay = b + 40
		bC = *(*int32)(unsafe.Add(a, uint32(ay)))
		U = ay
		G = bC
		V = z
		W = t
		X = u
		goto s
	}
C:
	A = b + 40
	B = b + 4
	C = b + 364
	goto n
o:
	bE = m.G1
	if bE == 2 {
		goto D
	}
	E = B
	Q = C
	R = k
	S = y
E:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto F
	}
	aA = 0
G:
	if base.B2i32(bN == 0)|base.B2i32(aA == 0) != 0 {
		goto H
	}
	aC = E
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b7 = m.G1
	if b7 == 1 {
		af = b
		ag = k
		ah = l
		ai = y
		aj = A
		ak = q
		al = r
		am = s
		an = B
		ao = C
		ap = 0
		goto a
	}
	T = aD
	goto p
D:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bJ
	Q = bK
	R = bL
	S = bM
	goto E
K:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aB
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aD = 0
	goto b
F:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aA = bU
	goto G
H:
	aB = 0
	m.StepsLeft = c - 1
	bV = Fn11624(m, E, Q, R, S, aB)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto K
	}
	aC = bV
	goto I
J:
	aD = aC
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	aE = b + 36
	*(*int32)(unsafe.Add(a, uint32(aE))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aF = aE
	goto r
t:
	ds = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ds
	goto u
v:
	H = 0
	cb = m.G1
	if cb == 2 {
		goto L
	}
	I = r
	Y = q
	Z = H
	aa = g
	ab = G
	aG = H
M:
	cm = m.G1
	if cm == 2 {
		goto N
	}
	aH = H
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	h = aG
	aJ = H
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	cw = m.G1
	aM = 0
	if base.B2i32(cw == aM)|base.B2i32(aH == aM) != 0 {
		goto T
	}
	aN = h
U:
	i = aN
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cK = m.G1
	if cK == aP {
		af = U
		ag = k
		ah = l
		ai = G
		aj = V
		ak = q
		al = r
		am = s
		an = W
		ao = X
		ap = aP
		goto a
	}
	ad = aO
	goto w
L:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = cg
	Y = cl
	Z = ch
	aa = ci
	ab = cj
	aG = ck
	goto M
X:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aO = 0
	goto c
N:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aH = cs
	goto O
P:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	h = aI
	aJ = base.B2i32(aI == 0)
	goto Q
R:
	if aJ != 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aK = cv - ac
	aL = h + ac
	J = (-12 - aL) & 3
	if uint32(aK) < uint32(J) {
		goto d
	}
	if !(uint32(aK-J) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = J + ac + 20
		i = J + (aL + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = c - 1
	cx = Fn11570(m, I, 20, 4)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto X
	}
	aN = cx
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Z)
	cA = 30
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cA)
	dt = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dt
	aO = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return ad
z:
	a0 = 0
	cN = m.G1
	if cN == 2 {
		goto Y
	}
	a1 = a0
Z:
	cU = m.G1
	if cU == 2 {
		goto aa
	}
	a2 = a0
ab:
	c1 = m.G1
	if c1 == 0 {
		goto ac
	}
	ae = a1
ad:
	c3 = m.G1
	a3 = 0
	if base.B2i32(c3 == a3)|base.B2i32(a2 == a3) != 0 {
		goto ae
	}
af:
	c6 = m.G1
	if c6 == 0 {
		goto ag
	}
ah:
	dh = m.G1
	if dh == 1 {
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = aZ
		ap = 2
		goto a
	}
	goto A
Y:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a1 = cT
	goto Z
ai:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + a4
	goto ah
aa:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = c0
	goto ab
ac:
	c2 = m.G0
	p = c2 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 3717
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25260617
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298763
	*(*int32)(unsafe.Add(a, uint32(p))) = 25320750
	ae = p
	goto ad
ae:
	m.StepsLeft = c - 1
	c4 = Fn12636(m, 28475152, 25402112, ae)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12019(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a5, a6, a7, a8, a9, d, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, b, j, aq, ar, K, L, N, O, P, t, u, bl, bm, bn int32
	var bo, bp, bq, br, v, bs, bt, as, bu, w, g, bv, at, bw, au, av int32
	var x, aw, bx, by, ax, bz, k, l, y, z, q, r, s, bA, bB, ay int32
	var bC, A, B, C, bD, az, bE, bF, bG, bH, bI, D, bJ, bK, bL, bM int32
	var E, Q, R, S, bN, bO, bP, bQ, bR, bS, bT, bU, aA, aB, bV, bW int32
	var aC, bX, bY, bZ, b0, b1, b2, b3, F, b4, b5, b6, aD, b7, T, b8 int32
	var aE, aF, U, G, V, W, X, b9, ca, H, cb, cc, cd, ce, cf, n int32
	var cg, ch, ci, cj, ck, cl, I, Y, Z, aa, ab, aG, cm, cn, co, cp int32
	var cq, cr, cs, aH, ct, aI, h, aJ, cu, cv, ac, aK, aL, J, cw, aM int32
	var cx, cy, aN, i, cz, cA, cB, cC, cD, cE, cF, cG, o, cH, cI, cJ int32
	var aO, aP, cK, ad, cL, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, cM int32
	var a0, cN, cO, cP, cQ, cR, cS, cT, a1, cU, cV, cW, cX, cY, cZ, c0 int32
	var a2, c1, c2, p, ae, c3, a3, c4, c5, c6, c7, c8, c9, da, db, a4 int32
	var dc, dd, de, df, dg, dh, di, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, dj, dk, dl, dm, dn, do, e, dp, dq, dr int32
	var ds, dt int64
	_ = c4
	f = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	b = l0
	j = l1
	aq = f
	ar = f
	K = f
	L = f
	N = f
	O = f
	P = f
	t = f
	u = f
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	v = f
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	w = aq
	g = ar
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	k = j
	l = w
	y = K
	z = L
	q = N
	r = O
	s = P
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bD = m.G1
	az = 0
	if base.B2i32(bD == az)|base.B2i32(v == az) != 0 {
		goto o
	}
	T = y
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	aF = b
r:
	U = aF
	G = T
	V = A
	W = B
	X = C
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ad = U
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aQ = ad
	aR = k
	aS = l
	aT = G
	aU = V
	aV = q
	aW = r
	aX = s
	aY = W
	aZ = X
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 44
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
	bj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ba
	j = bk
	aq = bb
	ar = bc
	K = bd
	L = be
	N = bf
	O = bg
	P = bh
	t = bi
	u = bj
	goto f
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ap
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ao
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 44
	m.StepsLeft = c
	return 0
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto h
i:
	bt = m.G0
	as = bt - 16
	m.G0 = as
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bu != 26)
	g = as
	goto j
k:
	if w != 0 {
		aQ = b
		aR = j
		aS = w
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = t
		aZ = u
		goto y
	}
	at = b + 28
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bw + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aw = av - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	bx = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bx
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = b + 32
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	k = x
	l = av
	y = aw
	z = base.B2i32(bz != x)
	q = au
	r = by
	s = ax
	goto l
m:
	if z != 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bB == l {
		ay = b + 40
		bC = *(*int32)(unsafe.Add(a, uint32(ay)))
		U = ay
		G = bC
		V = z
		W = t
		X = u
		goto s
	}
C:
	A = b + 40
	B = b + 4
	C = b + 364
	goto n
o:
	bE = m.G1
	if bE == 2 {
		goto D
	}
	E = B
	Q = C
	R = k
	S = y
E:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto F
	}
	aA = 0
G:
	if base.B2i32(bN == 0)|base.B2i32(aA == 0) != 0 {
		goto H
	}
	aC = E
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b7 = m.G1
	if b7 == 1 {
		af = b
		ag = k
		ah = l
		ai = y
		aj = A
		ak = q
		al = r
		am = s
		an = B
		ao = C
		ap = 0
		goto a
	}
	T = aD
	goto p
D:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bJ
	Q = bK
	R = bL
	S = bM
	goto E
K:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aB
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aD = 0
	goto b
F:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aA = bU
	goto G
H:
	aB = 0
	m.StepsLeft = c - 1
	bV = Fn11624(m, E, Q, R, S, aB)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto K
	}
	aC = bV
	goto I
J:
	aD = aC
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	aE = b + 36
	*(*int32)(unsafe.Add(a, uint32(aE))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aF = aE
	goto r
t:
	ds = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ds
	goto u
v:
	H = 0
	cb = m.G1
	if cb == 2 {
		goto L
	}
	I = r
	Y = q
	Z = H
	aa = g
	ab = G
	aG = H
M:
	cm = m.G1
	if cm == 2 {
		goto N
	}
	aH = H
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	h = aG
	aJ = H
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	cw = m.G1
	aM = 0
	if base.B2i32(cw == aM)|base.B2i32(aH == aM) != 0 {
		goto T
	}
	aN = h
U:
	i = aN
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cK = m.G1
	if cK == aP {
		af = U
		ag = k
		ah = l
		ai = G
		aj = V
		ak = q
		al = r
		am = s
		an = W
		ao = X
		ap = aP
		goto a
	}
	ad = aO
	goto w
L:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = cg
	Y = cl
	Z = ch
	aa = ci
	ab = cj
	aG = ck
	goto M
X:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aO = 0
	goto c
N:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aH = cs
	goto O
P:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	h = aI
	aJ = base.B2i32(aI == 0)
	goto Q
R:
	if aJ != 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aK = cv - ac
	aL = h + ac
	J = (-12 - aL) & 3
	if uint32(aK) < uint32(J) {
		goto d
	}
	if !(uint32(aK-J) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = J + ac + 20
		i = J + (aL + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = c - 1
	cx = Fn11570(m, I, 20, 4)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto X
	}
	aN = cx
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Z)
	cA = 10
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cA)
	dt = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dt
	aO = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return ad
z:
	a0 = 0
	cN = m.G1
	if cN == 2 {
		goto Y
	}
	a1 = a0
Z:
	cU = m.G1
	if cU == 2 {
		goto aa
	}
	a2 = a0
ab:
	c1 = m.G1
	if c1 == 0 {
		goto ac
	}
	ae = a1
ad:
	c3 = m.G1
	a3 = 0
	if base.B2i32(c3 == a3)|base.B2i32(a2 == a3) != 0 {
		goto ae
	}
af:
	c6 = m.G1
	if c6 == 0 {
		goto ag
	}
ah:
	dh = m.G1
	if dh == 1 {
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = aZ
		ap = 2
		goto a
	}
	goto A
Y:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a1 = cT
	goto Z
ai:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + a4
	goto ah
aa:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = c0
	goto ab
ac:
	c2 = m.G0
	p = c2 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2769
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25260690
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298763
	*(*int32)(unsafe.Add(a, uint32(p))) = 25325204
	ae = p
	goto ad
ae:
	m.StepsLeft = c - 1
	c4 = Fn12636(m, 28475152, 25402112, ae)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12020(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a5, a6, a7, a8, a9, d, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, b, j, aq, ar, K, L, N, O, P, t, u, bl, bm, bn int32
	var bo, bp, bq, br, v, bs, bt, as, bu, w, g, bv, at, bw, au, av int32
	var x, aw, bx, by, ax, bz, k, l, y, z, q, r, s, bA, bB, ay int32
	var bC, A, B, C, bD, az, bE, bF, bG, bH, bI, D, bJ, bK, bL, bM int32
	var E, Q, R, S, bN, bO, bP, bQ, bR, bS, bT, bU, aA, aB, bV, bW int32
	var aC, bX, bY, bZ, b0, b1, b2, b3, F, b4, b5, b6, aD, b7, T, b8 int32
	var aE, aF, U, G, V, W, X, b9, ca, H, cb, cc, cd, ce, cf, n int32
	var cg, ch, ci, cj, ck, cl, I, Y, Z, aa, ab, aG, cm, cn, co, cp int32
	var cq, cr, cs, aH, ct, aI, h, aJ, cu, cv, ac, aK, aL, J, cw, aM int32
	var cx, cy, aN, i, cz, cA, cB, cC, cD, cE, cF, cG, o, cH, cI, cJ int32
	var aO, aP, cK, ad, cL, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, cM int32
	var a0, cN, cO, cP, cQ, cR, cS, cT, a1, cU, cV, cW, cX, cY, cZ, c0 int32
	var a2, c1, c2, p, ae, c3, a3, c4, c5, c6, c7, c8, c9, da, db, a4 int32
	var dc, dd, de, df, dg, dh, di, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, dj, dk, dl, dm, dn, do, e, dp, dq, dr int32
	var ds, dt int64
	_ = c4
	f = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	b = l0
	j = l1
	aq = f
	ar = f
	K = f
	L = f
	N = f
	O = f
	P = f
	t = f
	u = f
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	v = f
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	w = aq
	g = ar
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	k = j
	l = w
	y = K
	z = L
	q = N
	r = O
	s = P
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bD = m.G1
	az = 0
	if base.B2i32(bD == az)|base.B2i32(v == az) != 0 {
		goto o
	}
	T = y
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	aF = b
r:
	U = aF
	G = T
	V = A
	W = B
	X = C
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ad = U
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aQ = ad
	aR = k
	aS = l
	aT = G
	aU = V
	aV = q
	aW = r
	aX = s
	aY = W
	aZ = X
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 44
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
	bj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ba
	j = bk
	aq = bb
	ar = bc
	K = bd
	L = be
	N = bf
	O = bg
	P = bh
	t = bi
	u = bj
	goto f
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ap
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ao
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 44
	m.StepsLeft = c
	return 0
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto h
i:
	bt = m.G0
	as = bt - 16
	m.G0 = as
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bu != 71)
	g = as
	goto j
k:
	if w != 0 {
		aQ = b
		aR = j
		aS = w
		aT = K
		aU = L
		aV = N
		aW = O
		aX = P
		aY = t
		aZ = u
		goto y
	}
	at = b + 28
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bw + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aw = av - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	bx = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bx
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = b + 32
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	k = x
	l = av
	y = aw
	z = base.B2i32(bz != x)
	q = au
	r = by
	s = ax
	goto l
m:
	if z != 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bB == l {
		ay = b + 40
		bC = *(*int32)(unsafe.Add(a, uint32(ay)))
		U = ay
		G = bC
		V = z
		W = t
		X = u
		goto s
	}
C:
	A = b + 40
	B = b + 4
	C = b + 364
	goto n
o:
	bE = m.G1
	if bE == 2 {
		goto D
	}
	E = B
	Q = C
	R = k
	S = y
E:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto F
	}
	aA = 0
G:
	if base.B2i32(bN == 0)|base.B2i32(aA == 0) != 0 {
		goto H
	}
	aC = E
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b7 = m.G1
	if b7 == 1 {
		af = b
		ag = k
		ah = l
		ai = y
		aj = A
		ak = q
		al = r
		am = s
		an = B
		ao = C
		ap = 0
		goto a
	}
	T = aD
	goto p
D:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bJ
	Q = bK
	R = bL
	S = bM
	goto E
K:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aB
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aD = 0
	goto b
F:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aA = bU
	goto G
H:
	aB = 0
	m.StepsLeft = c - 1
	bV = Fn11624(m, E, Q, R, S, aB)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto K
	}
	aC = bV
	goto I
J:
	aD = aC
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	aE = b + 36
	*(*int32)(unsafe.Add(a, uint32(aE))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aF = aE
	goto r
t:
	ds = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ds
	goto u
v:
	H = 0
	cb = m.G1
	if cb == 2 {
		goto L
	}
	I = r
	Y = q
	Z = H
	aa = g
	ab = G
	aG = H
M:
	cm = m.G1
	if cm == 2 {
		goto N
	}
	aH = H
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	h = aG
	aJ = H
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	cw = m.G1
	aM = 0
	if base.B2i32(cw == aM)|base.B2i32(aH == aM) != 0 {
		goto T
	}
	aN = h
U:
	i = aN
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cK = m.G1
	if cK == aP {
		af = U
		ag = k
		ah = l
		ai = G
		aj = V
		ak = q
		al = r
		am = s
		an = W
		ao = X
		ap = aP
		goto a
	}
	ad = aO
	goto w
L:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = cg
	Y = cl
	Z = ch
	aa = ci
	ab = cj
	aG = ck
	goto M
X:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aO = 0
	goto c
N:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aH = cs
	goto O
P:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	h = aI
	aJ = base.B2i32(aI == 0)
	goto Q
R:
	if aJ != 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aK = cv - ac
	aL = h + ac
	J = (-12 - aL) & 3
	if uint32(aK) < uint32(J) {
		goto d
	}
	if !(uint32(aK-J) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = J + ac + 20
		i = J + (aL + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = c - 1
	cx = Fn11570(m, I, 20, 4)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto X
	}
	aN = cx
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Z)
	cA = 80
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cA)
	dt = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dt
	aO = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return ad
z:
	a0 = 0
	cN = m.G1
	if cN == 2 {
		goto Y
	}
	a1 = a0
Z:
	cU = m.G1
	if cU == 2 {
		goto aa
	}
	a2 = a0
ab:
	c1 = m.G1
	if c1 == 0 {
		goto ac
	}
	ae = a1
ad:
	c3 = m.G1
	a3 = 0
	if base.B2i32(c3 == a3)|base.B2i32(a2 == a3) != 0 {
		goto ae
	}
af:
	c6 = m.G1
	if c6 == 0 {
		goto ag
	}
ah:
	dh = m.G1
	if dh == 1 {
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = aZ
		ap = 2
		goto a
	}
	goto A
Y:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a1 = cT
	goto Z
ai:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + a4
	goto ah
aa:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = c0
	goto ab
ac:
	c2 = m.G0
	p = c2 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4964
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25260652
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298763
	*(*int32)(unsafe.Add(a, uint32(p))) = 25320805
	ae = p
	goto ad
ae:
	m.StepsLeft = c - 1
	c4 = Fn12636(m, 28475152, 25402112, ae)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12113(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a7, a8, a9, ba, bb, d, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, b, j, aq, ar, as, L, N, O, P, t, u, bn, bo, bp int32
	var bq, br, bs, bt, v, bu, bv, at, au, w, g, x, bw, av, bx, aw int32
	var ax, y, ay, by, bz, az, bA, k, z, l, A, q, r, s, bB, bC int32
	var aA, bD, B, C, D, bE, aB, bF, bG, bH, bI, bJ, E, bK, bL, bM int32
	var bN, F, Q, R, S, bO, bP, bQ, bR, bS, bT, bU, bV, aC, aD, bW int32
	var bX, aE, bY, bZ, b0, b1, b2, b3, b4, G, b5, b6, b7, aF, b8, T int32
	var b9, aG, aH, U, H, V, W, X, ca, cb, I, cc, cd, ce, cf, cg int32
	var n, ch, ci, cj, ck, cl, cm, J, Y, Z, aa, ab, aI, cn, co, cp int32
	var cq, cr, cs, ct, aJ, cu, aK, h, aL, cv, cw, ac, aM, aN, K, cx int32
	var aO, cy, cz, aP, i, cA, cB, cC, cD, cE, cF, cG, cH, o, cI, cJ int32
	var cK, aQ, aR, cL, ad, cM, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var cN, a2, cO, cP, cQ, cR, cS, cT, cU, a3, cV, cW, cX, cY, cZ, c0 int32
	var c1, a4, c2, c3, p, ae, c4, a5, c5, c6, c7, c8, c9, da, db, dc int32
	var a6, dd, de, df, dg, dh, di, dj, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, dk, dl, dm, dn, do, dp, e, dq, dr, ds int32
	var dt, du int64
	_ = c5
	f = 0
	a7 = m.G1
	if a7 == 2 {
		goto e
	}
	b = l0
	j = l1
	aq = f
	ar = f
	as = f
	L = f
	N = f
	O = f
	P = f
	t = f
	u = f
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	v = f
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	w = aq
	g = ar
	x = as
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	k = j
	z = w
	l = x
	A = L
	q = N
	r = O
	s = P
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	B = A
	C = t
	D = u
n:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(v == aB) != 0 {
		goto o
	}
	T = z
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	aH = b
r:
	U = aH
	H = T
	V = B
	W = C
	X = D
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
u:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ad = U
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	aS = ad
	aT = k
	aU = H
	aV = l
	aW = V
	aX = q
	aY = r
	aZ = s
	a0 = W
	a1 = X
y:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dj = m.G1
	if dj == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 44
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
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = bc
	j = bm
	aq = bd
	ar = be
	as = bf
	L = bg
	N = bh
	O = bi
	P = bj
	t = bk
	u = bl
	goto f
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ap
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ao
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 44
	m.StepsLeft = c
	return 0
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = bt
	goto h
i:
	bv = m.G0
	at = bv - 16
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(au == 0)
	g = at
	x = au
	goto j
k:
	if base.B2i32(w == 0)&base.B2i32(x != 45) != 0 {
		aS = b
		aT = j
		aU = w
		aV = x
		aW = L
		aX = N
		aY = O
		aZ = P
		a0 = t
		a1 = u
		goto y
	}
	av = b + 28
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bx + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j+8)))
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ay = ax - y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	by = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y - by
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	az = b + 32
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = y
	z = ay
	l = ax
	A = base.B2i32(bA != y)
	q = aw
	r = bz
	s = az
	goto l
m:
	if A != 0 {
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if bC == l {
		aA = b + 40
		bD = *(*int32)(unsafe.Add(a, uint32(aA)))
		U = aA
		H = bD
		V = A
		W = t
		X = u
		goto s
	}
C:
	B = b + 40
	C = b + 4
	D = b + 364
	goto n
o:
	bF = m.G1
	if bF == 2 {
		goto D
	}
	F = C
	Q = D
	R = k
	S = z
E:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto F
	}
	aC = 0
G:
	if base.B2i32(bO == 0)|base.B2i32(aC == 0) != 0 {
		goto H
	}
	aE = F
I:
	bY = m.G1
	if bY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b8 = m.G1
	if b8 == 1 {
		af = b
		ag = k
		ah = z
		ai = l
		aj = B
		ak = q
		al = r
		am = s
		an = C
		ao = D
		ap = 0
		goto a
	}
	T = aF
	goto p
D:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bK
	Q = bL
	R = bM
	S = bN
	goto E
K:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = S
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aF = 0
	goto b
F:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = bV
	goto G
H:
	aD = 0
	m.StepsLeft = c - 1
	bW = Fn11624(m, F, Q, R, S, aD)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto K
	}
	aE = bW
	goto I
J:
	aF = aE
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	aG = b + 36
	*(*int32)(unsafe.Add(a, uint32(aG))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aH = aG
	goto r
t:
	dt = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dt
	goto u
v:
	I = 0
	cc = m.G1
	if cc == 2 {
		goto L
	}
	J = r
	Y = q
	Z = I
	aa = g
	ab = H
	aI = I
M:
	cn = m.G1
	if cn == 2 {
		goto N
	}
	aJ = I
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	h = aI
	aL = I
Q:
	cv = m.G1
	if cv == 0 {
		goto R
	}
S:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(aJ == aO) != 0 {
		goto T
	}
	aP = h
U:
	i = aP
V:
	cA = m.G1
	if cA == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = 1
	cL = m.G1
	if cL == aR {
		af = U
		ag = k
		ah = H
		ai = l
		aj = V
		ak = q
		al = r
		am = s
		an = W
		ao = X
		ap = aR
		goto a
	}
	ad = aQ
	goto w
L:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = ch
	Y = cm
	Z = ci
	aa = cj
	ab = ck
	aI = cl
	goto M
X:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aQ = 0
	goto c
N:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aJ = ct
	goto O
P:
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	h = aK
	aL = base.B2i32(aK == 0)
	goto Q
R:
	if aL != 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aM = cw - ac
	aN = h + ac
	K = (-12 - aN) & 3
	if uint32(aM) < uint32(K) {
		goto d
	}
	if !(uint32(aM-K) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = K + ac + 20
		i = K + (aN + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = c - 1
	cy = Fn11570(m, J, 20, 4)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto X
	}
	aP = cy
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Z)
	cB = 42
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cB)
	du = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = du
	aQ = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return ad
z:
	a2 = 0
	cO = m.G1
	if cO == 2 {
		goto Y
	}
	a3 = a2
Z:
	cV = m.G1
	if cV == 2 {
		goto aa
	}
	a4 = a2
ab:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
	ae = a3
ad:
	c4 = m.G1
	a5 = 0
	if base.B2i32(c4 == a5)|base.B2i32(a4 == a5) != 0 {
		goto ae
	}
af:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
ah:
	di = m.G1
	if di == 1 {
		af = aS
		ag = aT
		ah = aU
		ai = aV
		aj = aW
		ak = aX
		al = aY
		am = aZ
		an = a0
		ao = a1
		ap = 2
		goto a
	}
	goto A
Y:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a3 = cU
	goto Z
ai:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a6
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ae
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a6
	goto ah
aa:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a4 = c1
	goto ab
ac:
	c3 = m.G0
	p = c3 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 3913
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25260588
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298763
	*(*int32)(unsafe.Add(a, uint32(p))) = 25342515
	ae = p
	goto ad
ae:
	m.StepsLeft = c - 1
	c5 = Fn12636(m, 28475152, 25402112, ae)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12176(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aM, aN, aO, aP, aQ, j, aR, aS, aT, aU, aV, aW, i, L, N int32
	var O, P, Q, aX, aY, aZ, a0, a1, a2, a3, z, a4, a5, R, a6, A int32
	var k, a7, S, a8, B, C, T, U, V, W, X, Y, Z, aa, a9, D int32
	var l, t, ab, g, d, ba, bb, ac, ad, e, f, bc, bd, p, be, ae int32
	var bf, af, bg, bh, bi, bj, bk, bl, bm, ag, bn, ah, ai, bo, bp, aj int32
	var bq, br, ak, bs, bt, al, am, bu, bv, bw, E, bx, an, by, bz, bA int32
	var bB, bC, bD, bE, q, bF, u, bG, bH, v, bI, ao, ap, F, aq, ar int32
	var bJ, G, w, as, bK, bL, at, n, r, au, bM, bN, s, bO, av, bP int32
	var bQ, aw, bR, x, bS, bT, y, bU, ax, ay, H, az, aA, bV, I, aB int32
	var aC, bW, J, K, aD, aE, aF, aG, c, bX, aH, aI, aJ, aK, aL, bY int32
	var bZ, b0, b1, b2, b3, o, b4, b5, b6 int32
	var b7 int64
	h = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	i = l0
	L = h
	N = h
	O = h
	P = h
	Q = h
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	z = h
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	A = N
	k = O
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	D = i
	l = L
	t = A
	ab = h
	g = P
	d = Q
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	ac = D
q:
	ad = ac
	e = l
	f = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto s
	}
	p = ad
t:
	be = m.G1
	if p != 0 {
		goto u
	}
	ae = 1
v:
	if ae == 0 {
		v = p
		goto d
	}
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(z == af) != 0 {
		goto w
	}
	u = p
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	v = u
d:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	aq = e
	ar = f
A:
	bJ = m.G1
	if bJ == 0 {
		c = d
		goto a
	}
	G = v
	w = aq
	as = ar
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	at = g
D:
	n = w
	r = as
	au = at
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = m.G1
	if bM == 0 {
		goto F
	}
	s = au
G:
	bO = m.G1
	if s != 0 {
		goto H
	}
	av = 1
I:
	if av == 0 {
		y = s
		goto e
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 1) != 0 {
		goto J
	}
	x = s
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	y = x
e:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	az = n
	aA = r
N:
	bV = m.G1
	if bV == 0 {
		c = d
		goto a
	}
	I = az
	aB = aA
	aC = y
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	aG = d
Q:
	c = aG
a:
	bX = m.G1
	if bX == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	i = aR
	L = aS
	N = aT
	O = aW
	P = aU
	Q = aV
	goto i
f:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aL
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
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
	z = a3
	goto k
l:
	a5 = m.G0
	R = a5 - 16
	m.G0 = R
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+28))))
	A = base.B2i32(a6 != 1)
	k = R
	goto m
n:
	if A != 0 {
		X = 8
		Y = *(*int32)(unsafe.Add(a, uint32(i+X)))
		Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
		aa = *(*int32)(unsafe.Add(a, uint32(i+12)))
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+X))))
		D = aa
		l = Z
		t = Y
		ab = a9
		g = Y + Z
		d = 0
		goto o
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b7
	S = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if S == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	B = a8
	C = S - 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	U = 0
	if T < U {
		goto U
	}
	V = 1
	if C != 0 {
		B = B + V
		C = C - V
		goto T
	}
U:
	W = base.B2i32(U <= T)
V:
	c = W ^ 1
	goto a
S:
	W = 1
	goto V
p:
	switch ab {
	case 0:
		I = l
		aB = t
		aC = g
		goto O
	case 1:
		c = d
		goto a
	case 2:
	default:
		G = D
		w = l
		as = t
		goto B
	}
	bb = base.B2i32(uint32(g) <= uint32(l))
	if uint32(g) <= uint32(l) {
		c = d
		goto a
	}
	ac = bb
	goto q
s:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	p = base.B2i32(0 <= bd)
	goto t
u:
	ae = be
	goto v
w:
	bg = m.G1
	if bg == 2 {
		goto W
	}
	ag = 0
X:
	bn = m.G1
	ah = 0
	if base.B2i32(bn == ah)&base.B2i32(ah <= f) != 0 {
		goto Y
	}
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(ag == an) != 0 {
		goto Z
	}
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bF = m.G1
	if bF == 1 {
		aH = p
		aI = e
		aJ = f
		aK = g
		aL = 0
		goto f
	}
	u = q
	goto x
ac:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	q = 0
	goto b
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ag = bm
	goto X
Y:
	ai = 0
	if f == ai {
		E = ai
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[115]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[116]))))
	if aj == 0 {
		goto ad
	}
	if f == 1 {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[115]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br+aj<<4)+uint32(_consts[116]))))
	if ak == 0 {
		goto ae
	}
	if f == 2 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[115]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bt+ak<<4)+uint32(_consts[116]))))
	if al == 0 {
		goto af
	}
	if f == 3 {
		goto c
	}
	am = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[115]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+al<<(uint(am)%32))+uint32(_consts[116]))))
	if bw == 0 {
		E = am
		goto g
	}
c:
	E = 0
g:
	q = E
	goto b
ad:
	q = 1
	goto b
ae:
	q = 2
	goto b
af:
	q = 3
	goto b
Z:
	m.StepsLeft = b - 1
	Fn12546(m, 25342109, 25298844, 365, 25246090)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ac
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bH = base.B2i32(u == 0)
	if u == 0 {
		v = bH
		goto d
	}
	c = 1
	goto a
z:
	ao = 1
	ap = e + ao
	F = f - ao
	if F != 0 {
		ad = v
		e = ap
		f = F
		goto r
	}
	aq = ap
	ar = F
	goto A
C:
	bL = base.B2i32(uint32(g) <= uint32(w))
	if uint32(g) <= uint32(w) {
		c = d
		goto a
	}
	at = bL
	goto D
F:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(0 <= bN)
	goto G
H:
	av = bO
	goto I
J:
	m.StepsLeft = b - 1
	bQ = Fn11652(m, G, n, r)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bR = m.G1
	if bR == aw {
		aH = G
		aI = n
		aJ = r
		aK = s
		aL = aw
		goto f
	}
	x = bQ
	goto K
L:
	bT = base.B2i32(x == 0)
	if x == 0 {
		y = bT
		goto e
	}
	c = 1
	goto a
M:
	ax = 1
	ay = n + ax
	H = r - ax
	if H != 0 {
		n = ay
		r = H
		au = y
		goto E
	}
	az = ay
	aA = H
	goto N
P:
	if uint32(aC) <= uint32(I) {
		c = d
		goto a
	}
	J = I
	K = aB - 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aE = base.B2i32(aD < 0)
	if aD < 0 {
		c = aE
		goto a
	}
	aF = 1
	if K != 0 {
		J = J + aF
		K = K - aF
		goto ag
	}
	aG = aE
	goto Q
R:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, al, am, an, ao, ap, d, aq, ar, as, at, au, av, aw, ax, b int32
	var u, v, w, G, H, o, j, ay, az, aA, aB, aC, aD, aE, x, aF int32
	var I, aG, f, k, aH, aI, l, aJ, J, K, g, i, L, p, q, aK int32
	var aL, y, N, O, r, P, aM, Q, aN, aO, R, S, s, aP, T, U int32
	var aQ, aR, V, W, t, z, X, Y, aS, n, A, B, C, D, aT, Z int32
	var aU, aV, aW, aX, aY, aZ, a0, aa, a1, a2, a3, a4, a5, a6, a7, ab int32
	var a8, a9, E, ba, ac, ad, bb, bc, bd, be, bf, bg, bh, bi, ae, bj int32
	var bk, bl, bm, bn, af, bo, bp, ag, ah, ai, aj, ak, bq, br, bs, bt int32
	var bu, bv, e, bw, bx, by int32
	var bz, F int64
	_ = bb
	h = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	b = l0
	u = l1
	v = l2
	w = l3
	F = l4
	G = h
	H = h
	o = h
	j = h
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	x = h
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	f = G
	k = H
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	g = f
	i = k
	L = h
	p = o
	q = j
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
m:
	aM = m.G1
	Q = 0
	if base.B2i32(aM == Q)|base.B2i32(x == Q) != 0 {
		goto n
	}
	R = i
o:
	S = g
	s = R
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	W = S
r:
	t = W
	z = s
	X = p
	Y = q
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	A = t
	B = z
	C = X
	D = Y
a:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	m.StepsLeft = c
	return
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 40
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(d)+28))
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aq
	u = ax
	v = ar
	w = as
	F = bz
	G = at
	H = au
	o = av
	j = aw
	goto e
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aj
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 40
	m.StepsLeft = c
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+100)))
	f = I
	k = base.B2i32(I == aG)
	goto i
j:
	if k == 0 {
		goto x
	}
	if f < 0 {
		A = f
		B = k
		C = o
		D = j
		goto a
	}
	if f != 0 {
		goto y
	}
	l = 4
z:
	if 178956971 <= uint32(l) {
		A = f
		B = k
		C = l
		D = j
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aJ + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	i = l * 24
	L = base.B2i32(K == 0)
	p = l
	q = J
	goto k
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b+92)))
	t = f
	z = aI
	X = o
	Y = j
	goto s
y:
	l = f << 1
	goto z
l:
	if L != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	N = aL - y
	O = y + g
	r = (-12 - O) & 7
	if uint32(N) < uint32(r) {
		goto c
	}
	if !(uint32(N-r) < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = r + (y + i)
		P = O + 12
		S = P
		s = r + P
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = c - 1
	aN = Fn11570(m, q, i, 8)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		ag = g
		ah = i
		ai = p
		aj = q
		ak = 0
		goto b
	}
	R = aN
	goto o
q:
	T = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if T != 0 {
		goto A
	}
	V = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = p
	*(*int32)(unsafe.Add(a, uint32(b+92))) = s
	W = V
	goto r
A:
	U = T * 24
	if U != 0 {
		goto C
	}
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b+96)))
	V = aR
	goto B
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+92)))
	base.MemoryCopy(m, s, aQ, U)
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = t + 1
	n = z + t*24
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	m.StepsLeft = c
	return
u:
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto E
	}
	aa = Z
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	ab = Z
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	E = aa
J:
	ba = m.G1
	ac = 0
	if base.B2i32(ba == ac)|base.B2i32(ab == ac) != 0 {
		goto K
	}
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
N:
	af = 1
	bo = m.G1
	if bo == af {
		ag = A
		ah = B
		ai = C
		aj = D
		ak = af
		goto b
	}
	goto v
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aa = a0
	goto F
O:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + ae
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ae
	goto N
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ab = a7
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[64]))
	E = a9
	goto J
K:
	ad = 1
	m.StepsLeft = c - 1
	bb = Fn12642(m, 25393233, 33, ad, E)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == ad {
		goto O
	}
	goto L
M:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bk, bl, bm, bn, bo, r, bp, bq, br, bs, bt, bu, bv, e, x int32
	var y, z, s, t, W, bw, bx, by, bz, bA, bB, bC, g, bD, ax, ay int32
	var bE, bF, bG, bH, bI, bJ, bK, X, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var az, aA, bT, bU, aB, bV, bW, bX, bY, bZ, b0, aC, b1, b2, b3, b4 int32
	var b5, aD, b6, c, b7, aE, b8, b9, ca, cb, cc, A, cd, ce, cf, cg int32
	var ch, Y, Z, aa, ab, ac, ci, cj, ck, cl, cm, cn, co, ad, cp, aF int32
	var cq, cr, H, cs, aG, ct, cu, aH, aI, cv, cw, cx, cy, cz, cA, B int32
	var cB, cC, cD, aJ, aK, cE, d, cF, cG, cH, u, cI, cJ, cK, cL, I int32
	var cM, aL, cN, ae, cO, cP, cQ, cR, cS, aM, cT, cU, af, ag, cV, cW int32
	var cX, cY, cZ, c0, c1, ah, c2, aN, c3, c4, C, c5, c6, c7, aO, c8 int32
	var aP, c9, aQ, aR, da, db, dc, dd, de, df, aS, dg, dh, di, aT, dj int32
	var f, dk, dl, D, aU, dm, dn, do, dp, dq, dr, ai, ds, dt, du, aj int32
	var ak, h, dv, dw, dx, dy, dz, dA, dB, q, dC, aV, dD, dE, aW, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, v, dQ, dR, dS, dT, dU int32
	var dV, al, dW, dX, dY, dZ, d0, d1, d2, J, E, d3, am, d4, d5, d6 int32
	var d7, d8, K, d9, ea, eb, ec, L, an, aX, aY, ed, ee, ef, eg, eh int32
	var ei, ej, aZ, ek, el, em, ao, ap, en, a0, eo, ep, a1, eq, er, es int32
	var et, eu, ev, ew, N, ex, ey, ez, a2, eA, F, eB, eC, eD, a3, eE int32
	var aq, eF, eG, eH, a4, eI, ar, a5, a6, eJ, eK, O, eL, a7, eM, eN int32
	var eO, eP, eQ, P, eR, eS, eT, eU, as, Q, R, a8, eV, eW, eX, eY int32
	var eZ, e0, e1, at, e2, e3, a9, G, e4, ba, e5, e6, au, e7, av, e8 int32
	var aw, e9, fa, bb, fb, bc, bd, fc, fd, fe, ff, fg, fh, S, fi, fj int32
	var fk, be, fl, bf, fm, fn, bg, T, bh, fo, bi, U, bj, fp, i, j int32
	var k, l, n, o, p, fq, fr, fs, ft, fu, fv, w, fw, fx, fy int32
	V = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = l0
	x = l1
	y = l2
	z = l3
	s = l4
	t = V
	W = V
o:
	bw = m.G1
	if bw == 2 {
		goto p
	}
	g = V
q:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(g == ax) != 0 {
		goto r
	}
	c = W
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	d = y
u:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	u = x
w:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	I = s
A:
	cM = m.G1
	if I != 0 {
		goto B
	}
	aL = 1
C:
	if aL == 0 {
		goto c
	}
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
	f = I
E:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto F
	}
	D = base.B2i32(f == 0)
G:
	if D != 0 {
		goto H
	}
	aU = 1
I:
	if aU != 0 {
		goto J
	}
	ar = e
	a5 = u
	a6 = D
K:
	eJ = m.G1
	if eJ == 0 {
		goto L
	}
	O = a5
M:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 8) != 0 {
		goto N
	}
	bf = O
O:
	fm = m.G1
	if fm == 0 {
		goto P
	}
c:
	fn = m.G1
	if fn == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bp
	x = bv
	y = bq
	z = br
	s = bs
	t = bt
	W = bu
	goto o
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = p
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 28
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
	g = bC
	goto q
r:
	ay = 0
	bE = m.G1
	if bE == 2 {
		goto S
	}
	X = ay
T:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto U
	}
	az = ay
V:
	if base.B2i32(bL == 0)|base.B2i32(az == 0) != 0 {
		goto W
	}
	aB = X
X:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		i = e
		j = x
		k = y
		l = s
		n = t
		o = W
		p = 0
		goto a
	}
	c = aD
	goto s
S:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	X = bK
	goto T
Z:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aC
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = X
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aC
	aD = 0
	goto d
U:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	az = bS
	goto V
W:
	aA = 1
	m.StepsLeft = b - 1
	bT = Fn5619(m, aA, 12)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aA {
		goto Z
	}
	aB = bT
	goto X
Y:
	aD = aB
	goto d
t:
	aE = 0
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	Y = c
	Z = x
	aa = y
	ab = z
	ac = aE
ab:
	ci = m.G1
	if ci == 2 {
		goto ac
	}
	ad = aE
ad:
	cp = m.G1
	aF = 0
	if base.B2i32(cp == aF)|base.B2i32(ad == aF) != 0 {
		goto ae
	}
	H = ac
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto ag
	}
ah:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	cE = m.G1
	if cE == aK {
		i = e
		j = x
		k = y
		l = s
		n = t
		o = c
		p = aK
		goto a
	}
	d = aJ
	goto u
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Y = cd
	Z = ce
	aa = cf
	ab = cg
	ac = ch
	goto ab
f:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aH
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aJ = 0
	goto e
ac:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ad = co
	goto ad
ae:
	m.StepsLeft = b - 1
	cq = Fn5780(m, 576)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aH = ac
		aI = 0
		goto f
	}
	H = cq
	goto af
ag:
	m.StepsLeft = b - 1
	Fn11932(m, Y, H, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = H
		aI = aG
		goto f
	}
	goto ah
ai:
	aJ = H
	goto e
v:
	m.StepsLeft = b - 1
	cG = Fn11940(m, d)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = e
		j = x
		k = d
		l = s
		n = t
		o = c
		p = 2
		goto a
	}
	u = cG
	goto w
x:
	m.StepsLeft = b - 1
	Fn12287(m, e, d, z, s)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		i = e
		j = u
		k = d
		l = s
		n = t
		o = c
		p = 3
		goto a
	}
	goto y
z:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	I = cL
	goto A
B:
	aL = cM
	goto C
D:
	ae = 0
	cO = m.G1
	if cO == 2 {
		goto aj
	}
	af = ae
	ag = ae
ak:
	cV = m.G1
	if cV == 2 {
		goto al
	}
	ah = ae
am:
	c2 = m.G1
	aN = 0
	if base.B2i32(c2 == aN)|base.B2i32(ah == aN) != 0 {
		goto an
	}
	C = af
ao:
	c5 = m.G1
	if c5 == 0 {
		goto ap
	}
aq:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(ah == 1) != 0 {
		goto ar
	}
	aP = ag
as:
	c9 = m.G1
	if c9 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		i = e
		j = u
		k = d
		l = I
		n = t
		o = c
		p = 4
		goto a
	}
	f = aT
	goto E
aj:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aM)))
	cU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	af = cT
	ag = cU
	goto ak
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aR
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	aT = 0
	goto g
al:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ah = c1
	goto am
an:
	m.StepsLeft = b - 1
	c3 = Fn5780(m, 12)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aQ = af
		aR = 0
		goto h
	}
	C = c3
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(C))) = 4398046511104
	goto aq
ar:
	m.StepsLeft = b - 1
	c7 = Fn5780(m, 1024)
	a = m.M
	b = m.StepsLeft
	aO = 1
	c8 = m.G1
	if c8 == aO {
		aQ = C
		aR = aO
		goto h
	}
	aP = c7
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aP
	aT = C
	goto g
F:
	D = t
	goto G
H:
	aU = dk
	goto I
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 5) != 0 {
		goto au
	}
av:
	d0 = m.G1
	if d0 == 0 {
		goto aw
	}
	J = u
	E = D
ax:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 6) != 0 {
		goto ay
	}
	F = J
az:
	eB = m.G1
	if eB == 0 {
		goto aA
	}
	aq = e
aB:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
	a4 = aq
aD:
	eI = m.G1
	if eI == 0 {
		goto c
	}
	ar = a4
	a5 = F
	a6 = E
	goto K
au:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	aj = d
	ak = u
	h = f
aF:
	dv = m.G1
	if dv == 2 {
		goto aG
	}
	q = 0
aH:
	dC = m.G1
	aV = 0
	if base.B2i32(dC == aV)|base.B2i32(q == aV) != 0 {
		goto aI
	}
aJ:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(q == 1) != 0 {
		goto aK
	}
aL:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(q == 2) != 0 {
		goto aM
	}
aN:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(q == 3) != 0 {
		goto aO
	}
aP:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(q == 4) != 0 {
		goto aQ
	}
aR:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(q == 5) != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(q == 6) != 0 {
		goto aU
	}
i:
	dZ = m.G1
	if dZ == 1 {
		i = e
		j = u
		k = d
		l = f
		n = D
		o = c
		p = 5
		goto a
	}
	goto av
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	dt = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = ds
	ak = dt
	h = du
	goto aF
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = v
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	goto i
aG:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	q = dB
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn11582(m, h, 25315493, 5)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		v = 0
		goto b
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn11590(m, h, 2)
	a = m.M
	b = m.StepsLeft
	aW = 1
	dF = m.G1
	if dF == aW {
		v = aW
		goto b
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn11590(m, h, 3)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		v = 2
		goto b
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn11590(m, h, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		v = 3
		goto b
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn11590(m, h, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		v = 4
		goto b
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn12218(m, aj, ak, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		v = 5
		goto b
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn11590(m, h, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		v = 6
		goto b
	}
	goto i
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = d1
	E = d2
	goto ax
ay:
	am = 0
	d4 = m.G1
	if d4 == 2 {
		goto aV
	}
	L = J
	an = E
	aX = am
	aY = am
aW:
	ed = m.G1
	if ed == 2 {
		goto aX
	}
	aZ = am
aY:
	ek = m.G1
	if ek == 0 {
		goto aZ
	}
	ao = aX
	ap = aY
a0:
	en = m.G1
	a0 = 0
	if base.B2i32(en == a0)|base.B2i32(aZ == a0) != 0 {
		goto a1
	}
	a1 = L
a2:
	eq = m.G1
	if eq == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eA = m.G1
	if eA == 1 {
		i = e
		j = J
		k = d
		l = f
		n = E
		o = c
		p = 6
		goto a
	}
	F = a2
	goto az
aV:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ea = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = d9
	an = ea
	aX = ec
	aY = eb
	goto aW
a4:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	a2 = 0
	goto j
aX:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aZ = ej
	goto aY
aZ:
	el = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	em = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	ao = el
	ap = em
	goto a0
a1:
	m.StepsLeft = b - 1
	eo = Fn9478(m, ao, L, an, ap)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a4
	}
	a1 = eo
	goto a2
a3:
	a2 = a1
	goto j
aA:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(F) << 32
	eC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn5805(m, eC, eD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, f, 12)
	a = m.M
	b = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+50))))
	eE = base.B2i32(a3 == 0)
	if a3 == 0 {
		goto c
	}
	aq = eE
	goto aB
aC:
	m.StepsLeft = b - 1
	eG = Fn7607(m, F)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = aq
		j = F
		k = d
		l = f
		n = E
		o = c
		p = 7
		goto a
	}
	a4 = eG
	goto aD
L:
	eK = *(*int32)(unsafe.Add(a, _consts[117]))
	O = eK
	goto M
N:
	a7 = 0
	eM = m.G1
	if eM == 2 {
		goto a5
	}
	as = O
	Q = 25167778
	R = 25
	a8 = a7
a6:
	eV = m.G1
	if eV == 2 {
		goto a7
	}
	at = a7
a8:
	e2 = m.G1
	if e2 == 0 {
		goto a9
	}
	G = a8
ba:
	e4 = m.G1
	ba = 0
	if base.B2i32(e4 == ba)|base.B2i32(at == ba) != 0 {
		goto bb
	}
	au = Q
bc:
	e7 = m.G1
	if e7 == 0 {
		goto bd
	}
	av = au
be:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(at == 1) != 0 {
		goto bf
	}
	bb = R
bg:
	fb = m.G1
	if fb == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fl = m.G1
	if fl == 1 {
		i = ar
		j = O
		k = d
		l = f
		n = a6
		o = c
		p = 8
		goto a
	}
	bf = be
	goto O
a5:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(P)))
	eS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	as = eR
	Q = eU
	R = eS
	a8 = eT
	goto a6
l:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = bd
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(S))) = as
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = G
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	be = 0
	goto k
a7:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	at = e1
	goto a8
a9:
	e3 = m.G0
	a9 = e3 - 16
	m.G0 = a9
	G = a9
	goto ba
bb:
	m.StepsLeft = b - 1
	e5 = Fn9500(m, Q, R)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bc = Q
		bd = 0
		goto l
	}
	au = e5
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = au
	av = G + 12
	goto be
bf:
	aw = 1
	m.StepsLeft = b - 1
	e9 = Fn7618(m, aw, av, as)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == aw {
		bc = av
		bd = aw
		goto l
	}
	bb = e9
	goto bg
bh:
	m.G0 = G + 16
	be = bb
	goto k
P:
	*(*int64)(unsafe.Add(a, uint32(ar))) = base.I64_extend_i32_u(bf)<<32 | 1
	goto c
Q:
	m.StepsLeft = b - 1
	Fn11599(m, d+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11572(m, d+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11572(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, d, 576)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 0 {
		goto bi
	}
bj:
	bi = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bi != 0 {
		goto bk
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn5805(m, c, 12)
	a = m.M
	b = m.StepsLeft
	goto R
bi:
	T = bg
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	fo = *(*int32)(unsafe.Add(a, uint32(T+4)))
	m.StepsLeft = b - 1
	Fn5805(m, T, fo+12)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		T = bh
		goto bl
	}
	goto bj
bk:
	U = bi
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	fp = *(*int32)(unsafe.Add(a, uint32(U+4)))
	m.StepsLeft = b - 1
	Fn5805(m, U, fp+12)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		U = bj
		goto bm
	}
	goto m
	goto m
}
