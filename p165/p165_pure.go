package p165

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p155"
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
					h = Fn12773(m, x, z)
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
			C = Fn12767(m, B)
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
					k = Fn12773(m, J, L)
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
			P = Fn12767(m, O)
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
					o = Fn12773(m, W, X)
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
			ab = Fn12768(m, p)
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
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, j, af, ag, ah, ai, r, s, t, u, aj, ak int32
	var al, am, an, ao, ap, v, aq, F, w, ar, G, g, as, at, au, av int32
	var aw, d, ax, ay, az, aA, aB, aC, e, x, H, y, z, A, aD, k int32
	var aE, aF, aG, aH, aI, aJ, aK, B, aL, I, aM, aN, h, aO, J, l int32
	var K, C, L, aP, aQ, aR, i, n, aS, aT, N, aU, aV, O, aW, D int32
	var P, Q, aX, c, aY, aZ, a0, o, R, S, T, U, V, W, a1, a2 int32
	var a3, a4, a5, a6, f, a7, a8, a9, p, ba, E, bb, X, bc, bd, Y int32
	var Z, be, bf, bg, bh, bi, bj, q, bk, bl, bm int32
	_ = aT
	aa = m.G1
	if aa == 2 {
		goto e
	}
	r = l0
	s = l1
	t = l2
	u = l3
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	v = 0
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	w = s
j:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(v == G) != 0 {
		goto k
	}
	E = w
l:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(v == 1) != 0 {
		goto m
	}
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = af
	s = ag
	t = ah
	u = ai
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto h
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if F != 0 {
		goto p
	}
	w = F
	goto j
k:
	g = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	e = t
	x = u
	H = g
	y = g
	z = g
	A = g
r:
	aD = m.G1
	if aD != 0 {
		goto s
	}
	k = int32(uint32(e) >> 1)
t:
	aE = m.G1
	if aE == 2 {
		goto u
	}
	B = g
v:
	aL = m.G1
	I = 0
	if base.B2i32(aL == I)|base.B2i32(B == I) != 0 {
		goto w
	}
	h = y
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	J = z
z:
	l = x
	K = k
	C = J
	L = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto B
	}
	i = K
	n = L
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	Q = i
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	c = Q
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ba = m.G1
	if ba == 1 {
		Y = w
		Z = 0
		goto c
	}
	E = p
	goto l
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = ax
	x = aC
	H = ay
	y = az
	z = aA
	A = aB
	goto r
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = W
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 24
	p = 0
	goto a
s:
	k = H
	goto t
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	B = aK
	goto v
w:
	m.StepsLeft = b - 1
	aM = Fn6029(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		R = x
		S = k
		T = y
		U = z
		V = A
		W = 0
		goto d
	}
	h = aM
	goto x
y:
	if e != 0 {
		J = 0
		goto z
	}
	p = 0
	goto a
B:
	m.StepsLeft = b - 1
	aQ = Fn6075(m, h)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	i = aR
	n = aQ
	goto C
D:
	m.StepsLeft = b - 1
	aT = Fn6067(m, h, i, 6)
	a = m.M
	b = m.StepsLeft
	N = 1
	aU = m.G1
	if aU == N {
		R = l
		S = i
		T = h
		U = C
		V = n
		W = N
		goto d
	}
	goto E
F:
	m.StepsLeft = b - 1
	O = Fn6075(m, h)
	a = m.M
	b = m.StepsLeft
	aW = base.B2i32(O == n)
	if O == n {
		c = i
		goto I
	}
	D = C + 2
	P = base.B2i32(uint32(D) < uint32(e))
	if uint32(D) < uint32(e) {
		l = l + 8
		K = P
		C = D
		L = aW
		goto A
	}
	Q = P
	goto G
H:
	p = 0
	goto a
J:
	if c&255 != 14 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	a0 = Fn10036(m, c)
	a = m.M
	b = m.StepsLeft
	o = a0
b:
	p = o
	goto a
K:
	if c == 0 {
		o = c
		goto b
	}
	if c&3 != 0 {
		o = c
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 20 {
		o = c
		goto b
	}
	goto L
m:
	m.StepsLeft = b - 1
	Fn161(m, r, E)
	a = m.M
	b = m.StepsLeft
	X = 1
	bc = m.G1
	if bc == X {
		Y = E
		Z = X
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn229(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, q, r, s, t, u, d, v, w, x, y, z, A, B int32
	var e, C, g, c, h, D, i, E, j, F, G, H, k, I, J, l int32
	var K, L, N, O, P, n, Q, R, S, T, U int32
	f = 0
	o = m.G1
	if o == 2 {
		goto d
	}
	d = l0
e:
	v = m.G1
	if v == 2 {
		goto f
	}
	e = f
g:
	C = m.G1
	if C == 0 {
		goto h
	}
	c = d
	h = f
i:
	D = m.G1
	if D == 0 {
		goto j
	}
k:
	E = m.G1
	j = 0
	if base.B2i32(E == j)|base.B2i32(e == j) != 0 {
		goto l
	}
a:
	G = m.G1
	if G == 0 {
		goto m
	}
b:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	J = m.G1
	if J == 0 {
		goto p
	}
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
c:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = P + n
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + n
	m.StepsLeft = b
	return
f:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = g
	h = base.B2i32(g&-3 == 0)
	goto i
j:
	if h != 0 {
		goto a
	}
	if c&3 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&2048 != 0 {
		goto b
	}
	if i&16415 != 16389 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = 0
		goto c
	}
	goto a
m:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = k
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, G, g, H, I, h, d, J, n, o, K int32
	var L, p, N, O, P, Q, R, S, T, i, U, V, W int32
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = e
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	d = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = v
	j = x
	k = w
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	h = I
	d = g
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	K = Fn10915(m, c, h, o, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == o {
		goto j
	}
	p = K
	goto h
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
}
func Fn265(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, G, H, I, J, p, K, L, c, q, N, O, P, Q, R int32
	var S, T, g, U, V, d, W, r, X, Y, Z, aa, ab, ac, ad, e int32
	var ae, af, ag, ah, ai, aj, ak, h, al, s, am, an, ao, t, ap, i int32
	var aq, u, ar, as, at, au, av, v, aw, ax, ay, az, aA, j, aB, w int32
	var aC, aD, k, aE, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP int32
	var aQ, aR, aS, l, aT, x, aU, aV, aW, y, aX, n, aY, z, aZ, a0 int32
	var a1, a2, a3, A, a4, a5, a6, a7, a8, B, a9, ba, C, D, bb, bc int32
	var bd, be, bf, bg, E, bh, bi, bj int32
	o = 0
	F = m.G1
	if F == 2 {
		goto g
	}
	c = l0
	q = o
h:
	N = m.G1
	if N == 2 {
		goto i
	}
	g = o
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	d = q
l:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(g == r) != 0 {
		goto m
	}
	w = d
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	k = w
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
c:
	m.StepsLeft = b
	return
g:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = K
	q = L
	goto h
d:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = D
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	m.StepsLeft = b
	return
i:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = T
	goto j
k:
	if c != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(c)))
		d = V
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	m.StepsLeft = b
	return
m:
	X = m.G1
	if X == 2 {
		goto t
	}
	e = d
u:
	ae = m.G1
	if ae == 2 {
		goto v
	}
	h = 0
w:
	al = m.G1
	s = 0
	if base.B2i32(al == s)|base.B2i32(h == s) != 0 {
		goto x
	}
y:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	i = e
A:
	aq = m.G1
	if aq == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		C = d
		D = 0
		goto d
	}
	w = j
	goto n
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
	goto u
e:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + v
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = e
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + v
	j = 0
	goto a
v:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn12604(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		u = 0
		goto e
	}
	goto y
z:
	m.StepsLeft = b - 1
	ao = Fn12528(m, e)
	a = m.M
	b = m.StepsLeft
	t = 1
	ap = m.G1
	if ap == t {
		u = t
		goto e
	}
	i = ao
	goto A
B:
	if i != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = i
		j = -1
		goto a
	}
	j = 0
	goto a
o:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aD
	goto p
q:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	f = k
D:
	aM = m.G1
	if aM == 2 {
		goto E
	}
	l = 0
F:
	aT = m.G1
	x = 0
	if base.B2i32(aT == x)|base.B2i32(l == x) != 0 {
		goto G
	}
H:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
	n = f
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	a9 = m.G1
	if a9 == B {
		C = k
		D = B
		goto d
	}
	goto r
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto D
f:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + A
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = f
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + A
	goto b
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = aS
	goto F
G:
	m.StepsLeft = b - 1
	Fn12604(m)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = 0
		goto f
	}
	goto H
I:
	m.StepsLeft = b - 1
	aW = Fn12528(m, f)
	a = m.M
	b = m.StepsLeft
	y = 1
	aX = m.G1
	if aX == y {
		z = y
		goto f
	}
	n = aW
	goto J
K:
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	goto b
s:
	m.StepsLeft = b - 1
	Fn12771(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
	goto c
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, J, K, f, L, N, l, O, P, n, o int32
	var Q, R, S, T, U, V, W, p, X, Y, Z, aa, ab, ac, ad, q int32
	var ae, af, c, g, ag, r, ah, ai, aj, ak, al, am, an, ao, s, ap int32
	var aq, ar, as, at, au, av, aw, t, ax, ay, az, aA, aB, aC, aD, u int32
	var aE, aF, aG, aH, aI, aJ, aK, v, aL, aM, d, h, aN, w, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, aZ, a0, y, a1, a2, a3 int32
	var z, a4, a5, a6, a7, a8, a9, ba, A, bb, bc, bd, be, bf, bg, bh int32
	var B, bi, bj, e, i, bk, C, bl, bm, bn, bo, bp, bq, br, bs, D int32
	var bt, bu, bv, bw, bx, by, bz, j, bA, bB, bC, bD, bE int32
	_, _, _ = ah, aO, bl
	k = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	f = k
c:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto d
	}
	l = base.B2i32(l0 == 0)
e:
	if L|l == 0 {
		goto f
	}
	P = m.G1
	n = 0
	if base.B2i32(P == n)|base.B2i32(f == n) != 0 {
		goto g
	}
h:
	av = m.G1
	if av == 0 {
		goto i
	}
j:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 2) != 0 {
		goto o
	}
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	m.StepsLeft = b
	return
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = j
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	m.StepsLeft = b
	return
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = K
	goto c
d:
	l = k
	goto e
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O != 0 {
		goto j
	}
	if l1 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	m.StepsLeft = b
	return
g:
	o = 0
	Q = m.G1
	if Q == 2 {
		goto r
	}
	p = o
s:
	X = m.G1
	if X == 2 {
		goto t
	}
	q = o
u:
	ae = m.G1
	if ae == 0 {
		goto v
	}
	g = p
w:
	ag = m.G1
	r = 0
	if base.B2i32(ag == r)|base.B2i32(q == r) != 0 {
		goto x
	}
y:
	aj = m.G1
	if aj == 0 {
		goto z
	}
A:
	au = m.G1
	if au == 1 {
		j = 0
		goto a
	}
	goto h
r:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	p = W
	goto s
B:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + s
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + s
	goto A
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	q = ad
	goto u
v:
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 329
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25174542
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(c))) = 25217600
	g = c
	goto w
x:
	m.StepsLeft = b - 1
	ah = Fn12706(m, 28487072, 25402882, g)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto B
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = 0
	ax = m.G1
	if ax == 2 {
		goto C
	}
	u = t
D:
	aE = m.G1
	if aE == 2 {
		goto E
	}
	v = t
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	h = u
H:
	aN = m.G1
	w = 0
	if base.B2i32(aN == w)|base.B2i32(v == w) != 0 {
		goto I
	}
J:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
L:
	y = 1
	a1 = m.G1
	if a1 == y {
		j = y
		goto a
	}
	goto l
C:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aD
	goto D
M:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + x
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = h
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + x
	goto L
E:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto F
G:
	aM = m.G0
	d = aM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 330
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25174542
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(d))) = 25218027
	h = d
	goto H
I:
	m.StepsLeft = b - 1
	aO = Fn12706(m, 28487072, 25402882, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto M
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = 0
	a4 = m.G1
	if a4 == 2 {
		goto N
	}
	A = z
O:
	bb = m.G1
	if bb == 2 {
		goto P
	}
	B = z
Q:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	i = A
S:
	bk = m.G1
	C = 0
	if base.B2i32(bk == C)|base.B2i32(B == C) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
W:
	by = m.G1
	if by == 1 {
		j = 2
		goto a
	}
	goto p
N:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	A = ba
	goto O
X:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + D
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = i
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + D
	goto W
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	B = bh
	goto Q
R:
	bj = m.G0
	e = bj - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 331
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25174542
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(e))) = 25218053
	i = e
	goto S
T:
	m.StepsLeft = b - 1
	bl = Fn12706(m, 28487072, 25402882, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, J, K, f, L, N, l, O, P, n, o int32
	var Q, R, S, T, U, V, W, p, X, Y, Z, aa, ab, ac, ad, q int32
	var ae, af, c, g, ag, r, ah, ai, aj, ak, al, am, an, ao, s, ap int32
	var aq, ar, as, at, au, av, aw, t, ax, ay, az, aA, aB, aC, aD, u int32
	var aE, aF, aG, aH, aI, aJ, aK, v, aL, aM, d, h, aN, w, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, aZ, a0, y, a1, a2, a3 int32
	var z, a4, a5, a6, a7, a8, a9, ba, A, bb, bc, bd, be, bf, bg, bh int32
	var B, bi, bj, e, i, bk, C, bl, bm, bn, bo, bp, bq, br, bs, D int32
	var bt, bu, bv, bw, bx, by, bz, j, bA, bB, bC, bD, bE int32
	_, _, _ = ah, aO, bl
	k = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	f = k
c:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto d
	}
	l = base.B2i32(l0 == 0)
e:
	if L|l == 0 {
		goto f
	}
	P = m.G1
	n = 0
	if base.B2i32(P == n)|base.B2i32(f == n) != 0 {
		goto g
	}
h:
	av = m.G1
	if av == 0 {
		goto i
	}
j:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 2) != 0 {
		goto o
	}
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	m.StepsLeft = b
	return
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = j
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	m.StepsLeft = b
	return
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = K
	goto c
d:
	l = k
	goto e
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		goto j
	}
	if l1 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	m.StepsLeft = b
	return
g:
	o = 0
	Q = m.G1
	if Q == 2 {
		goto r
	}
	p = o
s:
	X = m.G1
	if X == 2 {
		goto t
	}
	q = o
u:
	ae = m.G1
	if ae == 0 {
		goto v
	}
	g = p
w:
	ag = m.G1
	r = 0
	if base.B2i32(ag == r)|base.B2i32(q == r) != 0 {
		goto x
	}
y:
	aj = m.G1
	if aj == 0 {
		goto z
	}
A:
	au = m.G1
	if au == 1 {
		j = 0
		goto a
	}
	goto h
r:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	p = W
	goto s
B:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + s
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + s
	goto A
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	q = ad
	goto u
v:
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 498
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25174492
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(c))) = 25215441
	g = c
	goto w
x:
	m.StepsLeft = b - 1
	ah = Fn12706(m, 28487072, 25402882, g)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto B
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = 0
	ax = m.G1
	if ax == 2 {
		goto C
	}
	u = t
D:
	aE = m.G1
	if aE == 2 {
		goto E
	}
	v = t
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	h = u
H:
	aN = m.G1
	w = 0
	if base.B2i32(aN == w)|base.B2i32(v == w) != 0 {
		goto I
	}
J:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
L:
	y = 1
	a1 = m.G1
	if a1 == y {
		j = y
		goto a
	}
	goto l
C:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aD
	goto D
M:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + x
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = h
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + x
	goto L
E:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto F
G:
	aM = m.G0
	d = aM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25174492
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(d))) = 25218003
	h = d
	goto H
I:
	m.StepsLeft = b - 1
	aO = Fn12706(m, 28487072, 25402882, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto M
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = 0
	a4 = m.G1
	if a4 == 2 {
		goto N
	}
	A = z
O:
	bb = m.G1
	if bb == 2 {
		goto P
	}
	B = z
Q:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	i = A
S:
	bk = m.G1
	C = 0
	if base.B2i32(bk == C)|base.B2i32(B == C) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
W:
	by = m.G1
	if by == 1 {
		j = 2
		goto a
	}
	goto p
N:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	A = ba
	goto O
X:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + D
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = i
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + D
	goto W
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	B = bh
	goto Q
R:
	bj = m.G0
	e = bj - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 500
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25174492
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(e))) = 25218053
	i = e
	goto S
T:
	m.StepsLeft = b - 1
	bl = Fn12706(m, 28487072, 25402882, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn296(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, u, v, w, x, h, y, z, b, f, A, B, C, D, E, F int32
	var G, i, H, j, I, k, l, J, K, L, N, O, P, Q, n, R int32
	var S, T, U, V, W, X, o, Y, Z, d, g, aa, p, ab, ac, ad int32
	var ae, af, ag, ah, ai, q, aj, ak, al, am, an, ao, ap, aq, r, ar int32
	var as, at, au, av, aw, s, ax, ay, az int32
	var e int64
	_ = ab
	t = m.G1
	if t == 2 {
		goto a
	}
	b = l0
	f = l1
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	i = 0
d:
	H = m.G1
	if b != 0 {
		goto e
	}
	j = 1
f:
	if j != 0 {
		goto g
	}
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = y
	f = z
	goto b
j:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto d
e:
	j = H
	goto f
g:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(i == k) != 0 {
		goto k
	}
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	goto h
k:
	l = 0
	J = m.G1
	if J == 2 {
		goto n
	}
	n = l
o:
	R = m.G1
	if R == 2 {
		goto p
	}
	o = l
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	g = n
s:
	aa = m.G1
	p = 0
	if base.B2i32(aa == p)|base.B2i32(o == p) != 0 {
		goto t
	}
u:
	ad = m.G1
	if ad == 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 1 {
		goto j
	}
	goto l
n:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	n = Q
	goto o
x:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + q
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + q
	goto w
p:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	o = X
	goto q
r:
	Z = m.G0
	d = Z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 674
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25255178
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(d))) = 25178690
	g = d
	goto s
t:
	m.StepsLeft = c - 1
	ab = Fn12706(m, 28487072, 25402882, g)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto x
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	m.StepsLeft = c
	return r
}
func Fn300(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, t, u, v, w, h, x, y, b, f, z, A, B, C, D, E int32
	var F, i, G, j, H, k, l, I, J, K, L, N, O, P, n, Q int32
	var R, S, T, U, V, W, o, X, Y, d, g, Z, p, aa, ab, ac int32
	var ad, ae, af, ag, ah, q, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, r, aw, ax, ay int32
	var e int64
	_ = aa
	s = m.G1
	if s == 2 {
		goto a
	}
	b = l0
	f = l1
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	i = 0
d:
	G = m.G1
	if b != 0 {
		goto e
	}
	j = 1
f:
	if j != 0 {
		goto g
	}
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = x
	f = y
	goto b
j:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	m.StepsLeft = c
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	i = F
	goto d
e:
	j = G
	goto f
g:
	H = m.G1
	k = 0
	if base.B2i32(H == k)|base.B2i32(i == k) != 0 {
		goto k
	}
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	goto h
k:
	l = 0
	I = m.G1
	if I == 2 {
		goto n
	}
	n = l
o:
	Q = m.G1
	if Q == 2 {
		goto p
	}
	o = l
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	g = n
s:
	Z = m.G1
	p = 0
	if base.B2i32(Z == p)|base.B2i32(o == p) != 0 {
		goto t
	}
u:
	ac = m.G1
	if ac == 0 {
		goto v
	}
w:
	an = m.G1
	if an == 1 {
		goto j
	}
	goto l
n:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = P
	goto o
x:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + q
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = g
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + q
	goto w
p:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W
	goto q
r:
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 785
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25255343
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25299534
	*(*int32)(unsafe.Add(a, uint32(d))) = 25178690
	g = d
	goto s
t:
	m.StepsLeft = c - 1
	aa = Fn12706(m, 28487072, 25402882, g)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto x
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	m.StepsLeft = c
	return 1
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, h, d, k, p, e, c, q, i, l, j, n, o, r, b int32
	_ = p
	if uint32(l1) <= uint32(l0) {
		goto b
	}
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g - 1
	d = l1 + g
	k = int32(*(*int8)(unsafe.Add(f, uint32(d))))
	p = base.B2i32(uint32(d) <= uint32(l0))
	if uint32(d) <= uint32(l0) {
		goto e
	}
	if k < -64 {
		g = h
		goto d
	}
e:
	e = l1 + h
	c = e + 1
	if uint32(d) <= uint32(l0) {
		b = c
		goto a
	}
	if l1^-1+l2-h < 3 {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(f, uint32(e+2))))
	if k&255<<12&61440|q&48<<6 != 56320 {
		b = c
		goto a
	}
	i = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = i + e
	j = i - 1
	n = int32(*(*int8)(unsafe.Add(f, uint32(l))))
	if -65 < n {
		goto g
	}
	if uint32(l0) < uint32(l) {
		i = j
		goto f
	}
g:
	if j != -3 {
		b = c
		goto a
	}
	o = j + e
	r = int32(*(*uint8)(unsafe.Add(f, uint32(o+2))))
	if n&255<<12&61440|r&48<<6 != 55296 {
		b = c
		goto a
	}
	b = o + 1
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return l1
c:
	m.StepsLeft = a
	return l1
}
func Fn343(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, O, P, o, Q, R, S, T, U, V, W, h int32
	var X, Y, c, Z, aa, d, ab, p, q, ac, ad, r, ae, i, af, ag int32
	var ah, ai, aj, s, ak, al, j, k, am, an, ao, ap, aq, ar, as, e int32
	var at, t, au, av, u, aw, ax, ay, v, f, w, x, az, aA, y, aB int32
	var z, aC, aD, aE, A, g, aF, aG, B, C, aH, aI, aJ, l, n, aK int32
	var aL, aM, aN, aO, aP, D, aQ, aR, aS, E, aT, aU, F, G, aV, aW int32
	var aX, aY, aZ, H, a0, a1, a2, a3, a4 int32
	_ = aI
	I = m.G1
	if I == 2 {
		goto d
	}
	o = l0
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	h = 0
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	c = o
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	d = c
k:
	ab = m.G1
	p = 0
	if base.B2i32(ab == p)|base.B2i32(h == p) != 0 {
		goto l
	}
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	r = d
o:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	o = P
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + H
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = F
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + H
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	c = base.B2i32(Y == 2)
	goto i
j:
	if c != 0 {
		r = c
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	d = aa
	goto k
l:
	q = 0
	m.StepsLeft = b - 1
	Fn5099(m, d, 25251257, q)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		F = d
		G = q
		goto b
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = 0
	af = m.G1
	if af == 2 {
		goto s
	}
	j = i
	k = i
t:
	am = m.G1
	if am == 2 {
		goto u
	}
	e = i
v:
	at = m.G1
	t = 0
	if base.B2i32(at == t)|base.B2i32(e == t) != 0 {
		goto w
	}
	u = j
x:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(ay+572)))
	f = v
	w = base.B2i32(v&2 == 0)
z:
	if w != 0 {
		goto A
	}
	x = 1
B:
	if x != 0 {
		goto C
	}
	g = f
D:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto E
	}
	B = base.B2i32(g&4 == 0)
F:
	if B != 0 {
		goto G
	}
	C = 1
H:
	if C != 0 {
		goto I
	}
c:
	E = 1
	aT = m.G1
	if aT == E {
		F = r
		G = E
		goto b
	}
	goto q
s:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = ak
	k = al
	goto t
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	goto c
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	e = as
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn11536(m, 4815)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		l = j
		n = 0
		goto a
	}
	u = au
	goto x
y:
	f = u
	w = k
	goto z
A:
	x = aw
	goto B
C:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	z = f
K:
	aC = m.G1
	if aC != 0 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+572)))
	A = aE
M:
	g = A
	goto D
J:
	m.StepsLeft = b - 1
	aA = Fn11536(m, 4816)
	a = m.M
	b = m.StepsLeft
	y = 1
	aB = m.G1
	if aB == y {
		l = f
		n = y
		goto a
	}
	z = aA
	goto K
L:
	A = z
	goto M
E:
	B = g
	goto F
G:
	C = aF
	goto H
I:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	goto c
N:
	m.StepsLeft = b - 1
	aI = Fn11536(m, 4817)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = g
		n = 2
		goto a
	}
	goto O
r:
	*(*int32)(unsafe.Add(a, _consts[3])) = 1
	m.StepsLeft = b
	return 2
}
func Fn463(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, r, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, s, j, T, U, V, W, X, d, Y, Z, aa, ab, ac int32
	var k, l, f, t, u, ad, ae, af, ag, ah, ai, aj, v, ak, al, n int32
	var w, am, an, ao, o, p, ap, x, aq, ar, y, as, at, au, av, aw int32
	var ax, ay, e, az, aA, aB, z, aC, g, aD, A, aE, aF, c, aG, aH int32
	var aI, aJ, aK, aL, B, aM, aN, aO int32
	var C int64
	q = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	i = q
c:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(K == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	g = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = I
	i = J
	goto c
i:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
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
	s = S
	goto e
f:
	j = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	k = h
	l = 36
	f = 25603556
	t = j
	u = j
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	v = j
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = t
	p = u
o:
	ap = m.G1
	x = 0
	if base.B2i32(ap == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = f
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto i
	}
	g = z
	goto g
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Y
	l = Z
	f = aa
	t = ac
	u = ab
	goto k
s:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	z = 0
	goto a
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto m
n:
	al = m.G0
	n = al - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	am = *(*int32)(unsafe.Add(a, uint32(w+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn5676(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	y = aq
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = g + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aE&1 == 0 {
		goto t
	}
	c = A
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 5335732447000657921
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 131
	m.StepsLeft = b
	return g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	c = aF
	goto u
}
func Fn539(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, u, v, w, x, f, y, z, A, c, l, n, B, C, D int32
	var E, F, G, H, g, I, J, K, h, d, L, o, N, O, i, P int32
	var Q, j, R, p, S, q, r, s, T, U, V, W, X, Y, k, Z int32
	var aa, ab int32
	e = 0
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	l = e
	n = e
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	g = e
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	h = l
	d = n
h:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(g == o) != 0 {
		goto i
	}
j:
	O = m.G1
	if O != 0 {
		goto k
	}
	i = base.B2i32(d&128 == 0)
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	j = c
n:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = y
	l = A
	n = z
	goto d
b:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	g = H
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = K
	d = J
	goto h
i:
	m.StepsLeft = b - 1
	Fn5732(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		q = c
		r = d
		s = 0
		goto b
	}
	goto j
k:
	i = d
	goto l
m:
	if i != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = Q
	goto n
o:
	m.StepsLeft = b - 1
	Fn5732(m, j)
	a = m.M
	b = m.StepsLeft
	p = 1
	S = m.G1
	if S == p {
		q = j
		r = i
		s = p
		goto b
	}
	goto a
	goto a
}
func Fn731(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, x, y, e, z, A, B, f, j, k, C, D, E int32
	var F, G, H, I, l, J, K, g, h, c, L, n, o, p, N, O int32
	var P, q, r, s, t, Q, R, S, T, U, V, i, W, X, Y int32
	d = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	f = l0
	j = d
	k = d
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	l = d
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	h = j
	c = k
f:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = z
	j = B
	k = A
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto d
e:
	K = m.G0
	g = K - 16
	m.G0 = g
	h = g + 8
	c = g
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, h, f, o, p)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == p {
		goto j
	}
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+12)))
	m.G0 = c + 16
	r = 6
	if q == 65535 {
		goto k
	}
	s = 0
l:
	if q == 1 {
		goto m
	}
	t = s
n:
	m.StepsLeft = b
	return t
k:
	s = r
	goto l
m:
	t = r
	goto n
}
func Fn732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, w, x, y, f, z, A, B, c, j, k, C, D, E int32
	var F, G, H, I, l, J, K, g, d, h, L, n, o, p, N, O int32
	var P, q, r, s, t, Q, R, S, T, U, V, i, W, X, Y int32
	e = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	l = e
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	d = j
	h = k
f:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = z
	j = B
	k = A
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto d
e:
	K = m.G0
	g = K - 16
	m.G0 = g
	d = g
	h = g + 8
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, h, c, o, p)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == p {
		goto j
	}
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+12)))
	m.G0 = d + 16
	r = 2
	if q == 65535 {
		goto k
	}
	s = c
l:
	if q == 1 {
		goto m
	}
	t = s
n:
	m.StepsLeft = b
	return t
k:
	s = r
	goto l
m:
	t = r
	goto n
}
func Fn738(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, u, v, w, x, e, y, z, A, f, j, k, B, C, D int32
	var E, F, G, H, l, I, J, g, h, c, K, n, o, p, L, N int32
	var O, q, r, s, P, Q, R, S, T, U, i, V, W, X int32
	d = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	j = d
	k = d
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = d
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = j
	c = k
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = y
	j = A
	k = z
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	J = m.G0
	g = J - 16
	m.G0 = g
	h = g + 8
	c = g
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, h, f, o, p)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == p {
		goto j
	}
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O)+12)))
	m.G0 = c + 16
	if q == 65533 {
		goto k
	}
	r = 2
l:
	if q == 3 {
		goto m
	}
	s = r
n:
	m.StepsLeft = b
	return s
k:
	r = -1
	goto l
m:
	s = 3
	goto n
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var k, o, l, b, n, p, c, q, t, r, e, d, g, h, s, i int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(o) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	l = o
	b = k
	n = l3
f:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + p
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(p)%32))+uint32(_consts[6]))))
	if q&1024 == 0 {
		goto c
	}
	if b&540672 == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	e = t
	d = b | 262144
a:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	if d&32768 != 0 {
		goto g
	}
	g = d
h:
	h = n + 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(s) {
		i = g
		j = h
		goto b
	}
	if uint32(h) < uint32(l4) {
		l = s
		b = g
		n = h
		goto f
	}
	i = g
	j = h
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = f
	return j - l3
d:
	i = k
	j = l3
	goto b
e:
	i = k
	j = l3
	goto b
c:
	if q&64 == 0 {
		e = c
		d = b
		goto a
	}
	if b&8192 == 0 {
		e = c
		d = b
		goto a
	}
	r = b | 262144
	if !(241 <= uint32(c)) {
		e = c - 32
		d = r
		goto a
	}
	e = c - 80
	d = r
	goto a
g:
	g = d ^ 57344
	goto h
}
func Fn1020(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, W, X, Y, Z, aa, z, ab, ac, l, n, ad, ae, af, ag, ah int32
	var ai, aj, o, ak, A, p, al, am, an, ao, ap, B, aq, ar, q, C int32
	var as, at, au, av, aw, ax, ay, d, az, aA, e, aB, D, aC, E, F int32
	var aD, aE, c, aF, G, aG, aH, r, s, aI, H, aJ, aK, j, I, aL int32
	var t, aM, aN, aO, k, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, aY int32
	var aZ, J, K, a0, f, g, h, a1, a2, a3, a4, a5, a6, L, a7, a8 int32
	var a9, N, ba, i, bb, v, O, P, w, bc, Q, x, bd, be, R, bf int32
	var bg, S, T, U, bh, bi, bj, bk, bl, bm, V, bn, bo, bp int32
	_ = be
	y = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	l = l0
	n = y
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	o = y
h:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(o == A) != 0 {
		goto i
	}
	i = n
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	w = l
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	x = w
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
b:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = ab
	n = ac
	goto f
c:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = U
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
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
	o = aj
	goto h
i:
	p = 0
	al = m.G1
	if al == 2 {
		goto q
	}
	q = p
	C = p
r:
	as = m.G1
	if as == 2 {
		goto s
	}
	d = p
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	e = C
v:
	aB = m.G1
	if e != 0 {
		goto w
	}
	D = 1
x:
	if D != 0 {
		goto y
	}
	K = e
z:
	a0 = m.G1
	if a0 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		S = l
		T = n
		U = 0
		goto c
	}
	i = N
	goto j
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q = ar
	C = aq
	goto r
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = h
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	N = 0
	goto d
s:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d = ay
	goto t
u:
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	e = aA
	goto v
w:
	D = aB
	goto x
y:
	aC = m.G1
	E = 0
	if base.B2i32(aC == E)|base.B2i32(d == E) != 0 {
		goto B
	}
	c = e
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	s = q
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
	t = s
I:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	k = t
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
M:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	u = k
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
Q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
S:
	aY = m.G1
	if aY != 0 {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	J = aZ
U:
	K = J
	goto z
B:
	F = 0
	m.StepsLeft = b - 1
	aD = Fn5675(m, F, 24, 25647164)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		f = q
		g = e
		h = F
		goto a
	}
	c = aD
	goto C
D:
	G = c + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aG&1 == 0 {
		goto V
	}
	r = G
W:
	*(*int32)(unsafe.Add(a, _consts[8])) = r
	s = r
	goto E
V:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	r = aH
	goto W
F:
	m.StepsLeft = b - 1
	Fn5781(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aJ = m.G1
	if aJ == H {
		f = s
		g = c
		h = H
		goto a
	}
	goto G
H:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aL
	t = j
	goto I
J:
	m.StepsLeft = b - 1
	aN = Fn9453(m)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		f = t
		g = c
		h = 2
		goto a
	}
	k = aN
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = k
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn9455(m)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		f = k
		g = c
		h = 3
		goto a
	}
	u = aS
	goto O
P:
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = u
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5680(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = u
		g = c
		h = 4
		goto a
	}
	goto S
T:
	J = c
	goto U
A:
	N = K
	goto d
k:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < v {
		goto X
	}
	P = v
Y:
	w = P
	goto l
X:
	O = v - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = O
	goto Y
m:
	if w != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q == 0 {
		goto b
	}
	x = Q
	goto n
o:
	m.StepsLeft = b - 1
	be = Fn11556(m, x)
	a = m.M
	b = m.StepsLeft
	R = 1
	bf = m.G1
	if bf == R {
		S = x
		T = i
		U = R
		goto c
	}
	goto b
p:
	m.StepsLeft = b
	return 2
}
func Fn1036(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ag, ah, ai, aj, ak, L, al, am, c, N, an, ao, ap, aq, ar int32
	var as, at, o, au, av, g, aw, O, p, ax, ay, az, aA, aB, h, aC int32
	var aD, aE, aF, q, r, i, P, aG, aH, aI, aJ, aK, aL, aM, Q, aN int32
	var aO, d, s, t, aP, R, u, aQ, aR, S, aS, aT, aU, aV, aW, aX int32
	var aY, j, aZ, a0, a1, T, a2, U, a3, v, a4, w, a5, V, a6, x int32
	var a7, y, a8, a9, ba, bb, bc, k, bd, be, bf, bg, z, A, B, W int32
	var bh, bi, bj, bk, bl, bm, bn, X, bo, bp, e, C, D, bq, Y, E int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, l, bA, bB, bC, Z, bD, bE int32
	var F, bF, G, bG, aa, bH, H, bI, ab, I, J, ac, bJ, f, bK, bL int32
	var n, bM, ad, ae, bN, bO, bP, bQ, bR, bS, af, bT, bU, bV int32
	_ = br
	K = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	c = l0
	N = K
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	o = K
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	g = N
k:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(o == O) != 0 {
		goto l
	}
	U = g
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	x = U
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = al
	N = am
	goto g
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ae
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(af))) = c
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	m.StepsLeft = b
	return
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	o = at
	goto i
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = av
	goto k
l:
	p = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	q = g
	r = 734
	i = p
	P = p
u:
	aG = m.G1
	if aG == 2 {
		goto v
	}
	Q = p
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	s = r
	t = P
y:
	aP = m.G1
	R = 0
	if base.B2i32(aP == R)|base.B2i32(Q == R) != 0 {
		goto z
	}
	S = i
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		ad = g
		ae = 0
		goto c
	}
	U = T
	goto m
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = aC
	r = aD
	i = aE
	P = aF
	goto u
C:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	T = 0
	goto d
v:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = aM
	goto w
x:
	aO = m.G0
	d = aO - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	s = d + 8
	t = d
	goto y
z:
	u = 0
	m.StepsLeft = b - 1
	aQ = Fn9484(m, q, 4482, u, s, u)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto C
	}
	S = aQ
	goto A
B:
	m.G0 = t + 16
	T = S
	goto d
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 5 <= uint32(w) {
		goto D
	}
	V = 0
E:
	m.StepsLeft = b - 1
	Fn5863(m, a4, int32(int64(V)+int64(int32(12)<<(uint(w)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, v, 24)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = a6
	goto o
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(w<<3)+uint32(_consts[10])))
	V = a5 << 2
	goto E
p:
	y = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	z = x
	A = 735
	B = y
	W = y
G:
	bh = m.G1
	if bh == 2 {
		goto H
	}
	X = y
I:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	C = A
	D = W
K:
	bq = m.G1
	Y = 0
	if base.B2i32(bq == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = 1
	bD = m.G1
	if bD == Z {
		ad = x
		ae = Z
		goto c
	}
	goto q
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = bd
	A = be
	B = bf
	W = bg
	goto G
O:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = E
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	goto e
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	X = bn
	goto I
J:
	bp = m.G0
	e = bp - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	C = e + 8
	D = e
	goto K
L:
	E = 0
	m.StepsLeft = b - 1
	br = Fn9484(m, z, 4482, E, C, E)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto O
	}
	goto M
N:
	m.G0 = D + 16
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(F+20)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 5 <= uint32(G) {
		goto P
	}
	aa = 0
Q:
	m.StepsLeft = b - 1
	Fn5863(m, bF, int32(int64(aa)+int64(int32(12)<<(uint(G)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, F, 24)
	a = m.M
	b = m.StepsLeft
	bH = m.G0
	H = bH - 16
	m.G0 = H
	if c == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	if bI != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = H + 16
	goto s
P:
	bG = *(*int32)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[10])))
	aa = bG << 2
	goto Q
R:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab == 0 {
		goto S
	}
	f = ab
T:
	if f == 0 {
		n = f
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[12]))
	if bK != 0 {
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+328)))
	m.StepsLeft = b - 1
	Fn5763(m, bL, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	bM = Fn5645(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, bM, c)
	a = m.M
	b = m.StepsLeft
	goto b
S:
	m.StepsLeft = b - 1
	I = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	J = 0
	if I == J {
		n = J
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if ac == 0 {
		n = J
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	f = bJ
	goto T
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, o, A, p, g, B, q, r, s, h, C, i, j, D int32
	var L, N, c, E, O, d, k, F, P, l, t, G, Q, u, H, v int32
	var I, w, R, S, e, T, U, J, V, W, x, X, n, K int32
	var Y int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if y == z {
		goto c
	}
	o = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		i = p
		j = g
		goto a
	}
	if p != g {
		i = p
		j = g
		goto a
	}
	B = 1
	q = f + B
	r = A + B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if h == 0 {
		i = s
		j = h
		goto a
	}
	C = 1
	if s == h {
		q = q + C
		r = r + C
		goto f
	}
	i = s
	j = h
a:
	if j-i != 0 {
		goto g
	}
	if l2 != 0 {
		K = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25256030
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
i:
	K = 0
h:
	m.StepsLeft = b
	return K
c:
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn12751(m, f)
	a = m.M
	b = m.StepsLeft
	c = N
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	O = Fn12751(m, E)
	a = m.M
	b = m.StepsLeft
	d = O
m:
	if c == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	k = l0 + 228
	F = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if F == P {
		goto n
	}
	n = F
o:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 8
	m.StepsLeft = b
	return 1
g:
	D = o + 8
	if z != D {
		o = D
		goto e
	}
	goto c
j:
	c = 0
	goto k
l:
	d = 0
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c != 0 {
		goto p
	}
q:
	if d != 0 {
		goto r
	}
s:
	goto i
n:
	l = l0 + 220
	t = l0 + 224
	G = 0
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	H = Q - u
	if 1073741822 < H {
		x = G
		goto d
	}
	v = 1
	I = H << (uint(v) % 32)
	if uint32(I) <= uint32(v) {
		goto t
	}
	w = I
u:
	if u != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	S = Fn12767(m, w)
	a = m.M
	b = m.StepsLeft
	e = S
w:
	if e == 0 {
		x = G
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e + (T - U)
	J = 1
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e + (V-W)<<(uint(J)%32)
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	x = J
d:
	if x == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	n = X
	goto o
t:
	w = v
	goto u
v:
	m.StepsLeft = b - 1
	R = Fn12773(m, u, w)
	a = m.M
	b = m.StepsLeft
	e = R
	goto w
p:
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn1133(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, J, K, L, N, s, O, P, f, h, Q, R, S, T, U int32
	var V, W, i, X, t, j, Y, Z, aa, ab, ac, c, ad, ae, af, ag int32
	var ah, k, l, g, u, v, ai, aj, ak, al, am, an, ao, w, ap, aq int32
	var n, x, ar, as, at, o, p, au, y, av, aw, z, ax, ay, az, aA int32
	var aB, aC, aD, d, aE, aF, aG, A, aH, e, aI, B, aJ, aK, C, q int32
	var aL, aM, D, aN, aO, E, F, G, aP, aQ, aR, aS, aT, aU, H, aV int32
	var aW, aX int32
	_ = aM
	r = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	h = r
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	i = r
f:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(i == t) != 0 {
		goto g
	}
	e = f
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	q = h
j:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = O
	h = P
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	m.StepsLeft = b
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
	j = 0
	Y = m.G1
	if Y == 2 {
		goto n
	}
	k = f
	l = 252
	g = 25647512
	u = j
	v = j
o:
	ai = m.G1
	if ai == 2 {
		goto p
	}
	w = j
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	o = u
	p = v
s:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(w == y) != 0 {
		goto t
	}
	z = g
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		E = f
		F = h
		G = 0
		goto a
	}
	e = A
	goto h
n:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ad
	l = ae
	g = af
	u = ah
	v = ag
	goto o
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	A = 0
	goto b
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	w = ao
	goto q
r:
	aq = m.G0
	n = aq - 16
	m.G0 = n
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x+28)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	o = at
	p = n
	goto s
t:
	m.StepsLeft = b - 1
	av = Fn5676(m, o, k, l, g)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto w
	}
	z = av
	goto u
v:
	m.G0 = p + 16
	A = z
	goto b
i:
	B = e + 20
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aJ&1 != 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aK
y:
	q = C
	goto j
x:
	C = B
	goto y
k:
	m.StepsLeft = b - 1
	aM = Fn281(m, q)
	a = m.M
	b = m.StepsLeft
	D = 1
	aN = m.G1
	if aN == D {
		E = e
		F = q
		G = D
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return e
}
func Fn1142(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, h, I, J, K, d, i, e, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = f
	l = f
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = f
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = c
	i = k
	e = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	k = y
	l = x
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	d = K
	i = I
	e = h
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	N = Fn10915(m, i, d, p, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == p {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn1144(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, h, I, J, K, d, i, e, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = f
	l = f
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = f
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = c
	i = k
	e = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	k = y
	l = x
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	d = K
	i = I
	e = h
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	N = Fn10915(m, i, d, p, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == p {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn1145(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, h, I, J, K, d, i, e, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = f
	l = f
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = f
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = c
	i = k
	e = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	k = y
	l = x
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	d = K
	i = I
	e = h
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	N = Fn10915(m, i, d, p, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == p {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn1167(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, q, r, s, t, u, g, v, w, x, d, j, k, y, z, A int32
	var B, C, D, E, l, F, G, H, e, h, I, n, J, K, b, L int32
	var o, N, O, P, Q, R, S, i, T, U, V int32
	var p int64
	f = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	e = j
	h = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = v
	j = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = c
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)+168))
	H = *(*int32)(unsafe.Add(a, uint32(d)+204))
	e = H
	h = G
	goto f
g:
	m.StepsLeft = c - 1
	J = Fn7443(m, e, 114, 56, 4)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	b = J
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = p
	*(*int64)(unsafe.Add(a, uint32(b+12))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 29184
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	m.StepsLeft = c
	return h
}
func Fn1280(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, l, n, o, p, q, h, r, s, e, f, t, u, v, w, x int32
	var y, z, i, A, B, b, C, j, D, E, d, F, G, H, I, J int32
	var K, L, N, O, P, Q, k, R, S, T int32
	g = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = g
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	i = g
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	b = e
f:
	C = m.G1
	j = 0
	if base.B2i32(C == j)|base.B2i32(i == j) != 0 {
		goto g
	}
	d = f
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 8
	q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = r
	f = s
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = c
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	i = z
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)+128))
	b = B
	goto f
g:
	m.StepsLeft = c - 1
	D = Fn5838(m, 8)
	a = m.M
	c = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto j
	}
	d = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c
	return d
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	goto l
}
func Fn1533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, U, V, W, X, Y, x, Z, aa, f, q, ab, ac, ad, ae, af int32
	var ag, ah, r, ai, y, h, aj, ak, al, am, an, i, ao, ap, aq, ar int32
	var c, d, g, z, as, at, au, av, aw, ax, ay, s, az, e, aA, aB int32
	var A, B, C, j, k, aC, t, D, aD, E, aE, aF, aG, F, aH, G int32
	var l, n, aI, aJ, u, aK, H, aL, aM, I, J, K, L, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, aV, N, aW, v, aX, aY, p, aZ, O, a0 int32
	var a1, P, a2, Q, R, S, a3, a4, a5, a6, a7, a8, T, a9, ba, bb int32
	w = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	f = l0
	q = w
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	r = w
h:
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(r == y) != 0 {
		goto i
	}
	v = q
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	p = f
l:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(r == 1) != 0 {
		goto m
	}
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	P = p
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = Z
	q = aa
	goto f
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	r = ah
	goto h
i:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto r
	}
	c = f
	d = 25746460
	g = h
	z = h
s:
	as = m.G1
	if as == 2 {
		goto t
	}
	s = h
u:
	az = m.G1
	if az != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	C = h
	j = g
	k = e
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
A:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(s == E) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
	l = j
	n = k
a:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	u = d
H:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(s == 1) != 0 {
		goto I
	}
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		Q = f
		R = q
		S = 0
		goto b
	}
	v = N
	goto j
r:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ao
	d = ap
	g = ar
	z = aq
	goto s
d:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = L
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	N = 0
	goto c
t:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	s = ay
	goto u
v:
	e = z
	goto w
x:
	if e != 0 {
		l = g
		n = e
		goto a
	}
	if c&3 != 0 {
		l = g
		n = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		l = g
		n = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	j = A
	k = B
	goto y
z:
	t = C
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if D != 0 {
		t = D
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5139(m, k, d)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = d
		J = j
		K = k
		L = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = c + 20
	if j&1 != 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH
N:
	N = G
	goto c
M:
	G = F
	goto N
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn5140(m, c, u)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		I = u
		J = l
		K = n
		L = H
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if v != 0 {
		P = f
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
	p = aY
	goto l
m:
	m.StepsLeft = b - 1
	Fn5099(m, p, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a0 = m.G1
	if a0 == O {
		Q = p
		R = v
		S = O
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return P
}
func Fn1540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, w, W, X, g, p, Y, Z, aa, ab, ac, ad int32
	var ae, q, af, x, h, ag, ah, ai, aj, ak, i, al, am, an, ao, c int32
	var d, f, y, ap, aq, ar, as, at, au, av, r, aw, e, ax, ay, z int32
	var A, B, j, k, az, s, C, aA, D, aB, aC, aD, E, aE, F, l int32
	var n, aF, aG, t, aH, G, aI, aJ, H, I, J, K, aK, aL, aM, aN int32
	var aO, aP, o, aQ, aR, aS, L, aT, u, aU, aV, v, aW, N, aX, aY int32
	var aZ, O, P, a0, a1, a2, a3, a4, a5, Q, a6, a7, a8 int32
	R = m.G1
	if R == 2 {
		goto e
	}
	g = l0
	p = l1
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	q = 0
h:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(q == x) != 0 {
		goto i
	}
	u = g
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	v = u
l:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = W
	p = X
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = b
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	q = ae
	goto h
i:
	h = 0
	ag = m.G1
	if ag == 2 {
		goto r
	}
	c = g
	d = 25746460
	f = h
	y = h
s:
	ap = m.G1
	if ap == 2 {
		goto t
	}
	r = h
u:
	aw = m.G1
	if aw != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	B = h
	j = f
	k = e
y:
	az = m.G1
	if az == 0 {
		goto z
	}
A:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(r == D) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
E:
	aD = m.G1
	if aD == 0 {
		goto F
	}
	l = j
	n = k
a:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	t = d
H:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G1
	if aT == 1 {
		O = g
		P = 0
		goto b
	}
	u = L
	goto j
r:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = al
	d = am
	f = ao
	y = an
	goto s
d:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	L = 0
	goto c
t:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto u
v:
	e = y
	goto w
x:
	if e != 0 {
		l = f
		n = e
		goto a
	}
	if c&3 != 0 {
		l = f
		n = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		l = f
		n = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	B = A
	j = z
	k = A
	goto y
z:
	s = B
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == s {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if C != 0 {
		s = C
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5139(m, k, d)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		H = d
		I = j
		J = k
		K = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	E = c + 20
	if j&1 != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aE
N:
	L = F
	goto c
M:
	F = E
	goto N
G:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aG
	goto H
I:
	m.StepsLeft = b - 1
	Fn5140(m, c, t)
	a = m.M
	b = m.StepsLeft
	G = 1
	aI = m.G1
	if aI == G {
		H = t
		I = l
		J = n
		K = G
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u != 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	v = aV
	goto l
m:
	m.StepsLeft = b - 1
	Fn5099(m, v, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	aX = m.G1
	if aX == N {
		O = v
		P = N
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return p
}
func Fn1586(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, E, F, G, H, I, r, J, K, h, i, L, N, O, P, Q int32
	var R, S, T, s, j, U, V, W, X, Y, d, Z, aa, ab, ac, ad int32
	var k, l, f, t, u, ae, af, ag, ah, ai, aj, ak, v, al, am, n int32
	var w, an, ao, ap, o, p, aq, x, ar, as, y, at, au, av, aw, ax int32
	var ay, az, e, aA, aB, aC, z, aD, g, aE, A, aF, aG, c, aH, B int32
	var aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ int32
	var D int64
	q = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	h = l0
	i = q
c:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(L == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	g = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 8
	I = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = J
	i = K
	goto c
i:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	m.StepsLeft = b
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
	j = 0
	U = m.G1
	if U == 2 {
		goto j
	}
	k = h
	l = 40
	f = 25746524
	t = j
	u = j
k:
	ae = m.G1
	if ae == 2 {
		goto l
	}
	v = j
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	o = t
	p = u
o:
	aq = m.G1
	x = 0
	if base.B2i32(aq == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = f
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = m.G1
	if aD == 1 {
		goto i
	}
	g = z
	goto g
j:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Z
	l = aa
	f = ab
	t = ad
	u = ac
	goto k
s:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
	z = 0
	goto a
l:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto m
n:
	am = m.G0
	n = am - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	an = *(*int32)(unsafe.Add(a, uint32(w+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+328)))
	o = ap
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn5676(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto s
	}
	y = ar
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = g + 20
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aF&1 == 0 {
		goto t
	}
	c = A
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH & -2
	B = c + 16
	D = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	m.StepsLeft = b
	return g
t:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	c = aG
	goto u
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, h, i, j, k, l, e, f, n, o, p, g, q, r, s int32
	var c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch b - 14 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	case 13:
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 3 {
		goto g
	}
b:
	n = 142
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = o | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(p)
h:
	c = 2
c:
	return c
a:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	return e
e:
	l = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	return 0
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if h == 40 {
		goto i
	}
	switch d + -64 {
	case 0:
		goto j
	default:
		c = 0
		goto c
	case 2:
		goto k
	}
i:
	switch d - 66 {
	case 0, 8:
		goto a
	default:
		c = 0
		goto c
	case 7:
	}
	i = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return 0
k:
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	return 0
j:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return 0
d:
	g = 128
	q = b | g
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	s = r | g
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(s)
	goto h
g:
	if 62 < uint32((b+95)&255) {
		goto d
	}
	if f != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, v, w, x, e, y, z, A, c, f, l, B, C, D int32
	var E, F, G, H, n, I, o, g, h, p, d, J, K, i, L, q int32
	var N, O, r, s, P, Q, R, S, T, U, V, j, W, X, Y int32
	k = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	c = l0
	f = l1
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = c
	p = l2
	d = l
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	i = h
h:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(n == q) != 0 {
		goto i
	}
	r = d
j:
	s = r
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = y
	f = z
	l = A
	goto b
m:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
	h = base.B2i32(o == g)
	p = o
	d = g
	goto f
g:
	if h != 0 {
		s = d
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[17]))))
	i = K
	goto h
i:
	m.StepsLeft = b - 1
	N = Fn7802(m, f, i)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto m
	}
	r = N
	goto j
l:
	m.StepsLeft = b
	return s
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.StepsLeft
	A := m.M
	var f, g, h, o, b, i, c, p, q, r, s, t, j, k, d, l int32
	var e, u, v, w, x, y int32
	var n, z int64
	f = -2147483648
	if l2 != 0 {
		goto b
	}
	k = f
c:
	d = l0
	l = 0
	e = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&e != 0 {
		goto e
	}
	v = l
f:
	w = 1
	x = int32(uint32(d) >> (uint(w) % 32))
	if d&w != 0 {
		goto g
	}
	y = x
h:
	d = y
	l = v
	e = int32(uint32(e) >> 1)
	goto d
b:
	n = l2
	g = f
	h = 3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n&1 == 0 {
		j = g
		goto a
	}
	o = *(*int32)(unsafe.Add(A, uint32(h&31<<2)+uint32(_consts[18])))
	b = g
	i = 0
	c = -2147483648
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&o != 0 {
		goto k
	}
	q = i
l:
	r = 1
	s = int32(uint32(b) >> (uint(r) % 32))
	if b&r != 0 {
		goto m
	}
	t = s
n:
	b = t
	i = q
	c = int32(uint32(c) >> 1)
	goto j
o:
	k = j
	goto c
a:
	z = n >> 1
	if z != 0 {
		n = z
		g = j
		h = h + 1
		goto i
	}
	goto o
k:
	p = b ^ i
	if (c-1)&o == 0 {
		j = p
		goto a
	}
	q = p
	goto l
m:
	t = s ^ -306674912
	goto n
p:
	m.StepsLeft = a
	return l1 ^ u
e:
	u = d ^ l
	if (e-1)&k == 0 {
		goto p
	}
	v = u
	goto f
g:
	y = x ^ -306674912
	goto h
}
func Fn1916(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, j, x, y, c, f, z, A, B, C, D int32
	var E, F, g, G, k, H, I, d, J, h, K, L, e, N, l, O int32
	var P, n, Q, o, p, q, R, S, T, U, V, W, r, X, Y, Z int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
	f = i
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	g = i
e:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(g == k) != 0 {
		goto f
	}
	d = c
g:
	J = m.G1
	if J != 0 {
		goto h
	}
	h = base.B2i32(d != 2)
i:
	K = m.G1
	if K == 0 {
		goto j
	}
	e = d
k:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
m:
	P = m.G1
	if P == 0 {
		goto n
	}
	n = e
o:
	Q = m.G1
	if Q == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 8
	m.StepsLeft = b
	return 0
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = x
	f = y
	goto c
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = F
	goto e
f:
	m.StepsLeft = b - 1
	H = Fn1914(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		o = c
		p = f
		q = 0
		goto a
	}
	d = H
	goto g
h:
	h = f
	goto i
j:
	if h != 0 {
		n = d
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	e = L
	goto k
l:
	m.StepsLeft = b - 1
	Fn5099(m, e, 25293222, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	O = m.G1
	if O == l {
		o = e
		p = h
		q = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b
	return n
}
func Fn1970(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, l, w, x, c, n, y, z, A, B, C int32
	var D, E, d, F, G, e, H, o, I, J, K, f, L, p, N, O int32
	var P, g, Q, R, h, i, j, S, T, U, V, W, X, q, Y, Z int32
	var aa int32
	k = 0
	r = m.G1
	if r == 2 {
		goto c
	}
	c = l0
	n = k
d:
	y = m.G1
	if y == 2 {
		goto e
	}
	d = k
f:
	F = m.G1
	if F == 0 {
		goto g
	}
	e = n
h:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(d == o) != 0 {
		goto i
	}
j:
	J = m.G1
	if J == 0 {
		goto k
	}
	f = e
l:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	O = m.G1
	if O == 0 {
		goto o
	}
	g = c
p:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 8
	v = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = w
	n = x
	goto d
a:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
	m.StepsLeft = b
	return
e:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	d = E
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = G
	goto h
i:
	m.StepsLeft = b - 1
	Fn5732(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		h = c
		i = e
		j = 0
		goto a
	}
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = K
	goto l
m:
	m.StepsLeft = b - 1
	Fn5732(m, f)
	a = m.M
	b = m.StepsLeft
	p = 1
	N = m.G1
	if N == p {
		h = c
		i = f
		j = p
		goto a
	}
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn5732(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		h = g
		i = f
		j = 2
		goto a
	}
	goto b
	goto b
}
func Fn1976(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, u, v, w, f, x, y, z, c, j, k, A, B, C int32
	var D, E, F, G, l, H, n, o, I, J, p, K, L, d, g, h int32
	var N, q, O, P, r, Q, R, S, T, U, V, W, i, X, Y, Z int32
	e = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = e
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	d = c
	g = j
	h = k
f:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(l == q) != 0 {
		goto g
	}
	r = d
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = x
	j = z
	k = y
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I <= n {
		goto k
	}
	p = n
l:
	K = *(*int32)(unsafe.Add(a, uint32(o)+76))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = o + 20
	g = p
	h = L
	goto f
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = J
	goto l
g:
	m.StepsLeft = b - 1
	O = m.T0[h].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	r = O
	goto h
i:
	m.StepsLeft = b
	return r
}
func Fn1978(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, x, y, e, z, A, B, C, c, l, n, o, D int32
	var E, F, G, H, I, J, p, K, L, N, O, P, q, h, r, Q int32
	var R, f, i, j, k, S, s, T, U, t, V, W, X, Y, Z, aa int32
	var ab, g, ac, ad, ae int32
	d = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	l = d
	n = d
	o = d
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	p = d
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	f = c
	i = l
	j = n
	k = o
f:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(p == s) != 0 {
		goto g
	}
	t = f
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = z
	l = C
	n = A
	o = B
	goto b
j:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
	m.StepsLeft = b
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = m.G0
	q = 16
	h = P - q
	m.G0 = h
	m.StepsLeft = b - 1
	r = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(r+8)))
	m.StepsLeft = b - 1
	R = Fn10861(m, Q)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + q
	f = O
	i = N
	j = base.B2i32(R != 0)
	k = L
	goto f
g:
	m.StepsLeft = b - 1
	T = Fn7689(m, k, i, f, j)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	t = T
	goto h
i:
	m.StepsLeft = b
	return t
}
func Fn2115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, g, c, k, y, z, A int32
	var B, C, D, E, l, F, G, d, n, H, h, e, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, i, T, U, V int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	g = l0
	c = l1
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = g
	e = k
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	p = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = v
	c = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g<<(uint(n)%32) | n
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	h = H
	e = d
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9967(m, h, e)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	p = J
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
}
func Fn2438(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, u, v, w, g, x, y, c, h, z, A, B, C, D int32
	var E, F, i, G, j, d, k, H, l, n, I, J, K, o, p, L int32
	var N, q, f, O, P, Q, R, S, T, U, r, V, W, X int32
	e = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
	h = e
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	i = e
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	d = h
	k = e
g:
	H = m.G1
	if H == 0 {
		goto h
	}
i:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(i == o) != 0 {
		goto j
	}
	q = d
k:
	f = q
a:
	O = m.G1
	if O == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = x
	h = y
	goto c
m:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	i = F
	goto e
f:
	j = 0
	d = j
	k = base.B2i32(c == j)
	goto g
h:
	if k != 0 {
		f = d
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	n = 514
	if l&n != n {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if I == 1 {
		J = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.StepsLeft = b
		return J
	}
n:
	if l&1 != 0 {
		f = d
		goto a
	}
	goto i
j:
	p = 1
	m.StepsLeft = b - 1
	L = Fn2311(m, c, p)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == p {
		goto m
	}
	q = L
	goto k
l:
	m.StepsLeft = b
	return f
}
func Fn2441(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, c, r, s, t, u, v, w, x, g int32
	var y, d, z, h, A, B, C, D, E, F, G, H, i, I, J, K int32
	var L, e, N, O, j float64
	var P int64
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	e = float64(0)
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	g = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
f:
	z = m.G1
	h = 0
	if base.B2i32(z == h)|base.B2i32(g == h) != 0 {
		goto g
	}
	j = e
h:
	B = m.G1
	if B == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 12
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*float64)(unsafe.Add(a, uint32(f)+4))
	c = q
	e = L
	goto b
j:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*float64)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return float64(0)
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = x
	goto d
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if d&8 != 0 {
		goto k
	}
	if d&36 != 0 {
		goto l
	}
	if d&18 == 0 {
		goto m
	}
	goto f
k:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return N
l:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.F64_convert_i64_s(P)
m:
	m.StepsLeft = b
	return float64(0)
g:
	m.StepsLeft = b - 1
	O = Fn2310(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto j
	}
	j = O
	goto h
i:
	m.StepsLeft = b
	return j
}
func Fn2494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, c, u, v, w, x, y, e, f, g, h, i int32
	var z, A, B, C, D, E, F, G, H, k, l, I, J, n, K, L int32
	var N, O, P, Q, R, d, S, T, U int32
	var V, o, j int64
	p = m.G1
	if p == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	o = 0
b:
	z = m.G1
	if z != 0 {
		goto c
	}
	j = base.I64_extend_i32_s(h)
d:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto e
	}
	k = 0
f:
	if base.B2i32(A == 0)|base.B2i32(k == 0) != 0 {
		goto g
	}
	n = e
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 28
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int64)(unsafe.Add(a, uint32(c)+20))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = u
	f = y
	g = v
	h = w
	i = x
	o = V
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = j
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 28
	m.StepsLeft = b
	return 0
c:
	j = o
	goto d
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto f
g:
	l = 1
	m.StepsLeft = b - 1
	I = Fn2490(m, e, f, g, j, i, l)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == l {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, e, f, g, h, i int32
	var y, z, A, B, C, D, E, F, G, k, H, I, l, J, K, L int32
	var N, O, P, Q, d, R, S, T int32
	var U, n, j int64
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	n = 0
b:
	y = m.G1
	if y != 0 {
		goto c
	}
	j = base.I64_extend_i32_s(h & -2)
d:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto e
	}
	k = 0
f:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto g
	}
	l = e
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 28
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int64)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = t
	f = x
	g = u
	h = v
	i = w
	n = U
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 28
	m.StepsLeft = b
	return 0
c:
	j = n
	goto d
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn2490(m, e, f, g, j, i, 2)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	l = H
	goto h
i:
	m.StepsLeft = b
	return l
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, j, k, e, l, n, o, f, p, z, A, q, r, s, t, u int32
	var v, c, B, C, g, h, i, w, D, E, F, x, y, G int32
	d = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j == d {
		goto b
	}
	k = j
	e = l1 + 1
	l = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = (l + k&223) * -1640531535
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if o != 0 {
		k = o
		e = e + 1
		l = n
		goto c
	}
	f = n
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p != 0 {
		goto e
	}
	r = l0 + 4
	s = l0 + 8
f:
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	if t != 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a
	return G
b:
	f = d
	goto d
e:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = base.I32_rem_u_s(f, z)
	q = p + A<<3
	r = q
	s = q + 4
	goto f
g:
	u = s
	v = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(u)))
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if f != B {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = C
	h = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if i == w {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[22]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[22]))))
	if E != F {
		goto a
	}
l:
	x = 1
	g = g + x
	h = h + x
	goto j
a:
	y = v - 1
	if y != 0 {
		u = c
		v = y
		goto i
	}
	goto h
k:
	if i != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a
	return D
}
func Fn2629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var X, Y, Z, aa, n, ab, r, ac, s, ad, t, ae, af, ag, ah int64
	var aG, aH, u, ai, k, v, aI, w, x, y, z, aj, aJ, ak, al, aK int32
	var aL, aM, g, A, aN, B, C, am, aO, an, ao, ap, D, E, aP, F int32
	var aq, G, H, ar, aQ, I, as, aR, J, at, d, e, h, au, aS, K int32
	var L, i, f, o, aT, N, c, p, aU, O, P, Q, av, aw, ax, ay int32
	var l, R, az, aV, aW, aA, j, aB, q, S, T, U, aX, aY, V, aC int32
	var aD, W, aE, aF int32
	_ = aL
	X = 0
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aG != 48 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if aH|32 != 120 {
		goto b
	}
	u = 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	k = u + ai
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u+ai))))
	if v == 48 {
		u = k
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[23]))))
	if aI&8 == 0 {
		goto m
	}
	w = v
	x = k
	Y = X
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	Z = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(w<<(uint(y)%32)))>>7)&9+w)&15) | Y<<4
	z = x + y
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0+x+y))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aj)+uint32(_consts[23]))))
	if aJ&8 != 0 {
		w = aj
		x = z
		Y = Z
		goto n
	}
	ak = z
	aa = Z
	al = l0 + z
o:
	*(*int64)(unsafe.Add(b, uint32(l1))) = aa
	if 16 < ak-k {
		aF = 2
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a
	return base.B2i32(aK != 0)
c:
	m.StepsLeft = a
	return aF
b:
	aL = 25337135
	aM = m.G0
	g = aM - 32
	n = 0
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	A = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	if A == 0 {
		goto p
	}
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
	if aN != 0 {
		goto q
	}
	H = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = H + 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	if aQ == A {
		H = ar
		goto r
	}
	I = ar - 1
d:
	as = I & 1073741823
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0+as))))
	J = 0
	at = 1
	ab = 0
	d = 1
	e = l0 + (as + base.B2i32(aR != J))
	if uint32(e) <= uint32(l0) {
		i = l0
		f = at
		goto e
	}
	h = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[23]))))
	if aS&1 != 0 {
		goto t
	}
	switch au - 43 {
	case 0:
		goto u
	default:
		L = h
	case 2:
		goto v
	}
f:
	i = L
	f = at
e:
	if uint32(e) <= uint32(i) {
		c = i
		goto g
	}
	o = i
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aT != 48 {
		c = o
		goto g
	}
	N = o + d
	if uint32(N) < uint32(e) {
		o = N
		goto w
	}
	c = N
g:
	if uint32(e) <= uint32(c) {
		goto x
	}
	p = 0
	r = ab
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(p+c))))
	O = aU - 48
	if uint32(O) <= 9 {
		goto z
	}
	Q = p
	s = r
A:
	av = base.B2i32(uint32(O) < 10)
	if 0 <= s {
		aw = av
		ax = Q
		t = s
		goto h
	}
	if f != 0 {
		goto B
	}
	ad = int64(-9223372036854775807 - 1)
C:
	ay = av
	l = Q
	af = ad
D:
	*(*int64)(unsafe.Add(b, uint32(l1))) = af
	if l != 0 {
		goto i
	}
	if i != c {
		goto i
	}
	j = -1
a:
	aB = 19
	if uint32(l) < uint32(aB) {
		W = j
		goto j
	}
	if uint32(aB) < uint32(l) {
		goto E
	}
	q = 0
	S = c
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[26]))))
	aX = base.B2i32(T != U)
	if aX == 0 {
		goto G
	}
H:
	if T != U {
		goto I
	}
	aY = int32(*(*int8)(unsafe.Add(b, uint32(c+18))))
	V = aY - 56
J:
	if V < 0 {
		W = j
		goto j
	}
	if f != 0 {
		goto K
	}
	ag = int64(-9223372036854775807 - 1)
L:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ag
	if f != 0 {
		goto M
	}
	aC = j
N:
	if V != 0 {
		goto O
	}
	aD = aC
P:
	W = aD
j:
	aE = W
Q:
	aF = aE
	goto c
m:
	ak = k
	aa = X
	al = l0 + k
	goto o
p:
	I = 0
	goto d
q:
	B = 25337136
	C = A
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = g + int32(uint32(C)>>3)&28
	aO = *(*int32)(unsafe.Add(b, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(b, uint32(am))) = int32(int64(aO) | int64(an<<(uint(C)%32)))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ao != 0 {
		B = B + an
		C = ao
		goto R
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ap == 0 {
		G = l0
		goto k
	}
	D = l0
	E = ap
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(g+int32(uint32(E)>>3)&28)))
	if int32(uint32(aP)>>(uint(E)%32))&1 == 0 {
		G = D
		goto k
	}
	F = D + 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aq != 0 {
		D = F
		E = aq
		goto S
	}
	G = F
k:
	I = G - l0
	goto d
t:
	K = h + d
	if uint32(K) < uint32(e) {
		h = K
		goto s
	}
	L = K
	goto f
u:
	L = h + d
	goto f
v:
	i = h + d
	f = 0
	goto e
h:
	if f != 0 {
		goto T
	}
	ae = 0 - t
U:
	ay = aw
	l = ax
	af = ae
	goto D
x:
	aw = 1
	ax = 0
	t = ab
	goto h
z:
	ac = base.I64_extend_i32_u(O) + r*10
	P = p + d
	if uint32(c+P) < uint32(e) {
		p = P
		r = ac
		goto y
	}
	Q = P
	s = ac
	goto A
B:
	ad = 9223372036854775807
	goto C
T:
	ae = t
	goto U
i:
	if ay|J != 0 {
		j = J
		goto a
	}
	R = l + c
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 1
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV)+uint32(_consts[23]))))
	if aW&az == 0 {
		j = az
		goto a
	}
	aA = R + d
	if uint32(aA) < uint32(e) {
		R = aA
		goto V
	}
	j = 0
	goto a
E:
	if f != 0 {
		goto W
	}
	ah = int64(-9223372036854775807 - 1)
X:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ah
	aE = 2
	goto Q
G:
	if uint32(q) < 17 {
		q = q + 1
		S = S + d
		goto F
	}
	goto H
I:
	V = (base.I32_extend8_s(T) - base.I32_extend8_s(U)) * 10
	goto J
K:
	ag = 9223372036854775807
	goto L
M:
	aC = 3
	goto N
O:
	aD = 2
	goto P
W:
	ah = 9223372036854775807
	goto X
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, r, c, d, f, s, t, u, v int32
	var w, x, y, h, z, i, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, g, P, Q, R int32
	var S, T int64
	j = m.G1
	if j == 2 {
		goto b
	}
	c = l0
	d = l1
	f = l2
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	h = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = m.G1
	i = 0
	if base.B2i32(z == i)|base.B2i32(h == i) != 0 {
		goto e
	}
f:
	B = m.G1
	if B == 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 12
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = p
	d = q
	f = r
	goto c
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 12
	m.StepsLeft = b
	return
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = y
	goto a
e:
	m.StepsLeft = b - 1
	Fn2367(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto k
	}
	goto f
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if C&144 != 0 {
		goto a
	}
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	S = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if F&32 == 0 {
		goto l
	}
m:
	goto j
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	H = f | G&36863
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(H)
	goto m
}
func Fn2798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ap, aq, ar, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC int32
	var D, aD, o, E, p, aE, c, i, q, F, G, H, I, r, J, g int32
	var K, j, s, e, t, u, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, k, v, w, Y, h, Z, l, x, f, y, z, aa, ab, ac int32
	var ad, aF, n, ae, aG, af, aH, A, ag, ah, aI, ai, B, aJ, aj, aK int32
	var aL, aM, aN, aO, aP, aQ, ak, aR, aS, aT, aU, aV int32
	var al, am, an, ao, aW int64
	C = 0
	ap = m.G1
	if ap == 2 {
		goto b
	}
	d = l0
c:
	aw = m.G1
	if aw == 2 {
		goto d
	}
	D = C
e:
	aD = m.G1
	if aD == 0 {
		goto f
	}
	ah = C
g:
	aI = m.G1
	if ah != 0 {
		goto h
	}
	ai = 1
i:
	B = 0
	aJ = m.G1
	if base.B2i32(aJ == B)|base.B2i32(D == B) != 0 {
		goto j
	}
	aj = B
k:
	if aj != 0 {
		goto l
	}
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	d = av
	goto c
o:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + ak
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + ak
	m.StepsLeft = b
	return 0
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	D = aC
	goto e
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if o&2 == 0 {
		goto p
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto r
	}
	aW = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aW
	ag = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = ag
	goto g
p:
	if o&1 != 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = 0
	aE = m.G0
	c = aE - 176
	m.G0 = c
	base.MemoryFill(m, c, p, int32(160))
	if E != 0 {
		goto t
	}
	X = p
u:
	k = X
	v = 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+v<<2)))
	if w == 0 {
		n = k
		goto a
	}
	if k == 0 {
		goto w
	}
	Y = w
	h = k
	Z = c + 160
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	x = Z
	y = Y
	l = x
	f = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int64)(unsafe.Add(a, uint32(f)))
	if an <= ao {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != 0 {
		x = f
		y = ab
		l = x
		f = y
		goto y
	}
	ac = h
	ad = f
A:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	aF = *(*int32)(unsafe.Add(a, uint32(c)+168))
	n = aF
a:
	ae = v + 1
	if ae != 40 {
		k = n
		v = ae
		goto v
	}
	m.G0 = c + 176
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	af = aG
B:
	aH = af | 3
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(aH)
	goto q
s:
	af = o
	goto B
t:
	i = E
	q = p
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	if q == G {
		goto D
	}
	H = i
	I = q
	r = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = H
	g = I
	K = c + 160
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	s = K
	t = J
	j = s
	e = t
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	if al <= am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 0 {
		s = e
		t = N
		j = s
		e = t
		goto G
	}
	O = g
	P = e
I:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c+r<<2))) = 0
	R = r + 1
	S = c + R<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		H = Q
		I = T
		r = R
		goto E
	}
	U = Q
	V = S
J:
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		i = F
		q = W
		goto C
	}
	X = W
	goto u
D:
	U = i
	V = c
	goto J
H:
	if al < am {
		goto K
	}
	u = j
L:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L != 0 {
		J = e
		g = L
		K = u
		goto F
	}
	O = e
	P = u
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	u = g
	goto L
w:
	n = w
	goto a
z:
	if an < ao {
		goto M
	}
	z = l
N:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa != 0 {
		Y = f
		h = aa
		Z = z
		goto x
	}
	ac = f
	ad = z
	goto A
M:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	z = h
	goto N
r:
	m.StepsLeft = b
	return 0
h:
	ai = aI
	goto i
j:
	aj = ai
	goto k
l:
	m.StepsLeft = b - 1
	Fn2381(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto o
	}
	goto m
n:
	m.StepsLeft = b
	return 1
}
func Fn2835(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, z, d, e, k, A, B, C int32
	var D, E, F, G, l, H, n, I, o, J, c, f, p, K, L, N int32
	var q, O, P, r, i, Q, R, S, T, U, V, W, j, X, Y, Z int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
	e = l1
	k = g
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = g
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = d
	f = k
	p = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
i:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(l == q) != 0 {
		goto j
	}
	r = c
k:
	i = r
a:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = x
	e = y
	k = z
	goto c
m:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+104))
	c = 0
	f = o
	p = base.B2i32(e <= J)
	goto g
h:
	if p != 0 {
		i = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if L == 0 {
		i = c
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn2387(m, f, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto m
	}
	r = O
	goto k
l:
	m.StepsLeft = b
	return i
}
func Fn2880(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, w, x, y, h, z, A, c, i, B, C, D, E, F int32
	var G, H, e, I, j, J, f, K, k, l, L, N, d, O, n, P int32
	var Q, o, R, p, q, S, r, s, T, U, V, W, X, Y, t, Z int32
	var aa, ab int32
	g = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	i = g
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	e = g
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	f = i
g:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = f
i:
	O = m.G1
	if d != 0 {
		goto j
	}
	n = 1
k:
	if n != 0 {
		goto l
	}
	q = d
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = z
	i = A
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	e = H
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	f = j
	goto g
h:
	l = 0
	m.StepsLeft = b - 1
	L = Fn2399(m, c, l)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		r = f
		s = l
		goto a
	}
	d = L
	goto i
j:
	n = O
	goto k
l:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	p = d
p:
	q = p
	goto m
o:
	m.StepsLeft = b - 1
	Q = Fn2398(m, c, 0)
	a = m.M
	b = m.StepsLeft
	o = 1
	R = m.G1
	if R == o {
		r = d
		s = o
		goto a
	}
	p = Q
	goto p
n:
	m.StepsLeft = b
	return q
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, l, n, o, p, q, e, r, s, t, u, b, g, d, h, v int32
	var w, x, y, z, A, B, C, j, D, E, k, F, G, H, I, J int32
	var K, L, N, O, f, P, Q, R int32
	var S int64
	i = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	b = l0
	g = l1
	d = l2
	h = i
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	j = i
d:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = h
f:
	F = m.G1
	if F|k == 0 {
		goto g
	}
h:
	m.StepsLeft = c
	return
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 16
	q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = r
	g = s
	d = t
	h = u
	goto b
i:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 16
	m.StepsLeft = c
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	m.StepsLeft = c - 1
	D = Fn2982(m, b, d)
	a = m.M
	c = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	k = D
	goto f
g:
	if d != 0 {
		goto j
	}
k:
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S + base.I64_extend_i32_u(d)
	goto h
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, G+H, g, d)
	goto k
}
func Fn2985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, A, B, C, D, g, E, F, c, e, G, H, I, J, K int32
	var L, N, o, O, P, p, q, Q, r, s, R, S, T, U, V, h int32
	var W, X, Y, d, i, j, Z, aa, ab, ac, ad, ae, af, ag, t, u int32
	var ah, ai, v, aj, ak, al, am, an, ao, ap, aq, k, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, l, aE, aF, aG int32
	var aH, w, x, aI, f, y int64
	n = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	e = l1
	w = 0
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	o = n
e:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = x
	p = base.B2i32(uint64(x) < uint64(aI))
g:
	if p != 0 {
		goto h
	}
	q = 1
i:
	if q != 0 {
		goto j
	}
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = E
	e = F
	w = aH
	goto c
n:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = f
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	o = N
	goto e
f:
	f = w
	p = n
	goto g
h:
	q = O
	goto i
j:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(o == r) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	goto k
o:
	s = 0
	R = m.G1
	if R == 2 {
		goto r
	}
	d = c
	i = e
	j = s
s:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto t
	}
	t = s
u:
	if base.B2i32(Z == 0)|base.B2i32(t == 0) != 0 {
		goto v
	}
	v = j
w:
	aj = m.G1
	if aj|v == 0 {
		goto x
	}
a:
	au = m.G1
	if au == 1 {
		goto n
	}
	goto p
r:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = W
	i = X
	j = Y
	goto s
y:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	goto a
t:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = ag
	goto u
v:
	u = 1
	m.StepsLeft = b - 1
	ah = Fn2982(m, d, u)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == u {
		goto y
	}
	v = ah
	goto w
x:
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_wrap_i64(y)))) = uint8(i)
	goto a
q:
	m.StepsLeft = b
	return
l:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(ax+base.I32_wrap_i64(f)))) = uint8(e)
	goto m
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, j, t, d, e, f, c, u, k, v, l, w, x, n, g, h int32
	var i, o, y, p, z, A, B, C, D, q, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if t&1 != 0 {
		goto b
	}
	d = l2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 <= d {
		goto b
	}
	e = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + 1
	c = l0 + 8 + e*48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if u&68 != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(v)+60))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if l != x {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		goto a
	}
	g = k
	h = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == o {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))))
	if C != D {
		goto a
	}
i:
	q = 1
	g = g + q
	h = h + q
	goto g
c:
	m.StepsLeft = b
	return r
b:
	r = 0
	goto c
a:
	if f != l3 {
		e = f
		goto f
	}
	goto b
h:
	if i != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	if l == 0 {
		goto j
	}
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
	if B&1 != 0 {
		d = f
		goto e
	}
	r = c
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != A {
		goto a
	}
	goto d
	goto d
}
func Fn3186(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, f, v, w, x, c, g, h, y, z, A int32
	var B, C, D, E, l, F, G, i, H, I, d, e, n, o, J, p int32
	var K, L, N, O, P, Q, R, S, T, U, V, j, W, X, Y int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	g = l1
	h = k
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = k
d:
	F = m.G1
	G = m.G1
	if G != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(i)+64))
	I = *(*int32)(unsafe.Add(a, uint32(i)+68))
	d = i
	e = g ^ -1
	n = base.B2i32(0 <= H+I)
f:
	if n != 0 {
		goto g
	}
	o = 1
h:
	if o != 0 {
		goto i
	}
j:
	N = m.G1
	if N == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = v
	g = w
	h = x
	goto b
m:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	d = g
	e = h
	n = h
	goto f
g:
	o = F
	goto h
i:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(l == p) != 0 {
		goto n
	}
o:
	L = m.G1
	if L == 0 {
		goto p
	}
	goto j
n:
	m.StepsLeft = b - 1
	Fn3286(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto m
	}
	goto o
p:
	m.StepsLeft = b
	return
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)+72))
	P = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(O+e<<2))) = P
	goto l
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, v, f, d, g, h, i int32
	var w, x, y, z, A, B, C, j, D, E, F, G, H, I, k, J int32
	var K, L, N, O, P, Q, e, R, S, T int32
	l = m.G1
	if l == 2 {
		goto b
	}
	f = l0
	d = l1
	g = l2
	h = l3
	i = l4
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	j = 0
e:
	D = m.G1
	if D == 0 {
		goto f
	}
g:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(j == k) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 20
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = r
	d = s
	g = t
	h = u
	i = v
	goto c
i:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 20
	m.StepsLeft = b
	return
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto e
f:
	if d == 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<4)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if H == 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn3312(m, f, d, g, h, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, l, I, J, e, n, K, L, N, O, P int32
	var Q, R, o, S, T, c, g, p, U, d, h, q, r, s, t, u int32
	var v, V, W, X, w, x, Y, y, i, Z, z, A, aa, f, ab, B int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, C, al, am, an int32
	var j int64
	_ = ac
	k = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	e = l1
	n = k
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	o = k
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	f = n
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(o == B) != 0 {
		goto h
	}
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = I
	n = J
	goto c
l:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 8
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = R
	goto e
f:
	T = m.G0
	c = T - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	p = 0
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if p < U {
		goto m
	}
n:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1495
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1529
	f = c
	goto g
m:
	d = g + 8
	h = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == h {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if r&128 != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t + 1
	u = 2
	v = 4
	*(*int32)(unsafe.Add(a, uint32(l3+q<<(uint(u)%32)+v))) = t
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l3+V<<(uint(u)%32)+v)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	w = X
	x = W
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if w&4 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	if y == 0 {
		goto a
	}
	i = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	Fn3435(m, l0, l3, Z, -1)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if z != 0 {
		i = z
		goto s
	}
a:
	A = h + 1
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if A < aa {
		d = d + 48
		h = A
		goto o
	}
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l3+q<<2+4)))
	if s != 0 {
		w = r
		x = s
		goto r
	}
	goto q
h:
	m.StepsLeft = b - 1
	ac = Fn2928(m, f, e)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto l
	}
	goto i
j:
	m.G0 = f + 32
	goto k
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, f, s, t, u, c, d, e, v, w, x, y int32
	var z, A, B, g, C, D, E, i, F, G, H, I, j, J, K, k int32
	var L, l, N, O, P, Q, R, S, h, T, U, V int32
	_, _ = F, K
	n = m.G1
	if n == 2 {
		goto c
	}
	c = l0
	d = l1
	e = l2
d:
	v = m.G1
	if v == 2 {
		goto e
	}
	g = 0
f:
	C = m.G1
	if C == 0 {
		goto g
	}
h:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(g == i) != 0 {
		goto i
	}
j:
	H = m.G1
	if H == 0 {
		goto k
	}
l:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 12
	r = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = s
	d = t
	e = u
	goto d
b:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto f
g:
	if d == 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if D != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	F = Fn2517(m, c, d)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		l = 0
		goto b
	}
	goto j
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if I == 0 {
		goto a
	}
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(j)
	if e == j {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	K = Fn2517(m, c, e)
	a = m.M
	b = m.StepsLeft
	k = 1
	L = m.G1
	if L == k {
		l = k
		goto b
	}
	goto a
	goto a
}
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, e, f, u, g, v, w, h, i, j, k, c, l, n, x, o int32
	var p, q, y, z, r, s, d int32
	t = m.G0
	e = t - 16
	m.G0 = e
	f = 1
	m.StepsLeft = a - 1
	u = Fn2627(m, l0, e+8)
	b = m.M
	a = m.StepsLeft
	if 0 < u {
		d = f
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	j = base.B2i32(i == 45)
	if uint32(j^-1+l1) <= 2 {
		goto d
	}
e:
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	g = l0 + l1
	v = 48
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(v)
	m.StepsLeft = a - 1
	w = Fn2627(m, l0, e+8)
	b = m.M
	a = m.StepsLeft
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(h)
	if h < w {
		d = f
		goto a
	}
	goto c
d:
	if i == 45 {
		goto f
	}
	k = 0
g:
	c = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+(l0+j)))))
	if l != 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[27]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[22]))))
	r = 0
	s = z
j:
	if r == s&255 {
		d = 1
		goto a
	}
	goto e
f:
	k = -1
	goto g
i:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[22]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[27]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[22]))))
	if n != o {
		r = n
		s = o
		goto j
	}
	p = 1
	q = c + p
	if l1+k != q {
		c = q
		goto h
	}
	d = p
	goto a
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, i, F, f, G, H, I, J, K, L, N, j int32
	var O, P, k, Q, l, R, d, n, o, S, p, q, T, U, V, W int32
	var X, r, Y, c, Z, aa, ab, ac, ad, ae, af, s, ag, ah, ai, t int32
	var u, g, aj, v, ak, al, am, an, ao, ap, aq, ar, as, w, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, x, aG, aH, aI int32
	var aJ, y, aK, z, e, aL, h int64
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l2
	y = 0
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	j = 0
e:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if Q&8 != 0 {
		goto g
	}
	z = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	d = l
	e = z
	n = base.B2i32(R&144 == 0)
i:
	if n != 0 {
		goto j
	}
	o = 1
k:
	if o != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+4))
	f = F
	y = aJ
	goto c
p:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = e
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	m.StepsLeft = b
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto e
f:
	d = f
	e = y
	n = l0
	goto i
g:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	z = aK
	goto h
j:
	o = O
	goto k
l:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(j == p) != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	goto m
q:
	q = 0
	T = m.G1
	if T == 2 {
		goto t
	}
	c = d
	h = e
u:
	Z = m.G1
	if Z == 2 {
		goto v
	}
	s = q
w:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	t = base.B2i32(ai&144 == 0)
y:
	if t != 0 {
		goto z
	}
	u = 1
A:
	g = 0
	aj = m.G1
	if base.B2i32(aj == g)|base.B2i32(s == g) != 0 {
		goto B
	}
	v = g
C:
	if v != 0 {
		goto D
	}
E:
	al = m.G1
	if al == 0 {
		goto F
	}
a:
	aw = m.G1
	if aw == 1 {
		goto p
	}
	goto r
t:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int64)(unsafe.Add(a, uint32(r)+4))
	c = Y
	h = aL
	goto u
G:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = h
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	goto a
v:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto w
x:
	t = q
	goto y
z:
	u = ag
	goto A
B:
	v = u
	goto C
D:
	m.StepsLeft = b - 1
	Fn2367(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto G
	}
	goto E
F:
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	goto a
s:
	m.StepsLeft = b
	return
n:
	az = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto o
}
func Fn3680(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, p, q, r, s, t, u, b, v, w, x, y, z, A, B, f int32
	var C, D, g, d, h, i, e, j, k, E, F, G, l, H, I, J int32
	var K, L, N, n, O, P, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto b
	}
	b = l0
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	f = 0
e:
	C = m.G1
	if C == 0 {
		goto f
	}
g:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(f == l) != 0 {
		goto h
	}
a:
	m.StepsLeft = c
	return
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b = u
	goto c
i:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(K))) = N + n
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + n
	m.StepsLeft = c
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = B
	goto e
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = g - h + 2147418112
	if uint32(l1) < uint32(i) {
		goto j
	}
	e = i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = h + (e - g)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	k = 10
	E = base.I32_div_u_s(e*9, k)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j - F + k
	goto g
j:
	e = l1
	goto k
h:
	m.StepsLeft = c - 1
	Fn3681(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, y, e, f, g, h int32
	var i, j, z, A, B, C, D, E, F, G, k, l, H, I, n, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	n = e
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 24
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = 1
	m.StepsLeft = b - 1
	H = Fn3707(m, l, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == l {
		goto h
	}
	n = H
	goto f
g:
	m.StepsLeft = b
	return n
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, y, e, f, g, h int32
	var i, j, z, A, B, C, D, E, F, G, k, l, H, I, n, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	n = e
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 24
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = 0
	m.StepsLeft = b - 1
	H = Fn3707(m, l, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto h
	}
	n = H
	goto f
g:
	m.StepsLeft = b
	return n
}
func Fn3776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, h, k, z, A, B int32
	var C, D, E, F, l, G, H, I, J, d, n, o, K, p, L, N int32
	var e, O, q, i, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	c = l0
	h = l1
	k = f
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = f
e:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+164))
	d = 0
	n = J
g:
	if n != 0 {
		goto h
	}
	o = 1
i:
	if o == 0 {
		i = d
		goto a
	}
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(l == p) != 0 {
		goto j
	}
	e = d
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	q = e
m:
	i = q
a:
	P = m.G1
	if P == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	h = x
	k = y
	goto c
o:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto e
f:
	d = k
	n = f
	goto g
h:
	o = G
	goto i
j:
	m.StepsLeft = b - 1
	L = Fn3745(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto o
	}
	e = L
	goto k
l:
	if e != 0 {
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h + 1
	q = 0
	goto m
n:
	m.StepsLeft = b
	return i
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, x, c, d, k, y, z, A int32
	var B, C, D, E, l, F, G, e, n, H, I, o, J, K, f, L int32
	var p, i, N, O, P, Q, R, S, T, j, U, V, W int32
	g = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	d = l1
	k = g
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	l = g
e:
	F = m.G1
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = 0
	n = base.B2i32(G <= d+1)
g:
	H = m.G1
	if n&base.B2i32(H == 0) != 0 {
		i = e
		goto a
	}
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	f = e
i:
	L = m.G1
	if L == 0 {
		goto j
	}
	p = f
k:
	i = p
a:
	N = m.G1
	if N == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = v
	d = w
	k = x
	goto c
m:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto e
f:
	e = k
	n = g
	goto g
h:
	m.StepsLeft = b - 1
	J = Fn3745(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto m
	}
	f = J
	goto i
j:
	if f != 0 {
		i = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	p = 0
	goto k
l:
	m.StepsLeft = b
	return i
}
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, d, y, z, A, e, f, k, B, C, D int32
	var E, F, G, H, l, I, n, J, g, c, K, o, p, L, N, h int32
	var O, q, r, P, Q, R, S, T, U, i, V, W, X int32
	var s int64
	j = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	f = l1
	k = j
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = j
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	g = e
	c = k
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	h = g
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = y
	f = z
	k = A
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	g = n
	c = J
	goto f
g:
	p = 0
	m.StepsLeft = b - 1
	L = Fn3754(m, c, p)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	h = L
	goto h
i:
	if h != 0 {
		goto k
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	if s <= 0 {
		goto l
	}
	q = 0
m:
	r = q
n:
	m.StepsLeft = b
	return r
k:
	r = h
	goto n
l:
	q = 267
	goto m
}
func Fn3902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, f, x, y, z, c, g, j, A, B, C int32
	var D, E, F, G, k, H, I, d, J, l, K, n, L, N, e, O int32
	var o, p, P, Q, q, r, R, S, T, U, V, W, X, h, Y, Z int32
	var aa int32
	i = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	g = l1
	j = i
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	k = i
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	d = j
f:
	J = m.G1
	if d != 0 {
		goto g
	}
	l = 1
h:
	if l != 0 {
		goto i
	}
	p = d
j:
	P = m.G1
	if P == 0 {
		goto k
	}
	q = p
l:
	r = q
m:
	R = m.G1
	if R == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = x
	g = y
	j = z
	goto b
o:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 12
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	d = base.B2i32(I&8 == 0)
	goto f
g:
	l = J
	goto h
i:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto p
	}
	e = d
q:
	O = m.G1
	if e != 0 {
		goto r
	}
	o = 1
s:
	if o == 0 {
		r = e
		goto m
	}
	p = e
	goto j
p:
	m.StepsLeft = b - 1
	L = Fn3903(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto o
	}
	e = L
	goto q
r:
	o = O
	goto s
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	q = 0
	goto l
n:
	m.StepsLeft = b
	return r
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, d, u, v, w, x, c, e, f, j, y int32
	var z, A, B, C, D, E, k, F, l, G, H, I, h, J, n, K int32
	var L, o, N, O, P, Q, R, S, T, g, U, V, W int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
	j = i
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = i
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	o = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = u
	e = v
	f = w
	j = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 1 {
		H = *(*int32)(unsafe.Add(a, uint32(l)+76))
		I = *(*int32)(unsafe.Add(a, uint32(H)+40))
		h = I
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	K = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	o = K
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn3986(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, h, Q, R, S, T, c, u, v, w, U int32
	var V, W, X, Y, Z, aa, x, ab, ac, ad, ae, af, i, n, o, p int32
	var ag, y, z, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, q, r int32
	var s, j, A, ar, as, at, au, av, aw, ax, t, ay, az, B, k, aA int32
	var C, aB, aC, e, aD, aE, aF, D, aG, E, F, aH, G, H, aI, aJ int32
	var aK, aL, aM, aN, f, aO, aP, aQ, I, aR, J, aS, aT, aU, aV, aW int32
	var aX, aY, l, aZ, a0, a1 int32
	g = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	u = g
	v = g
	w = g
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	x = g
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	i = c
	n = u
	o = v
	p = w
h:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(x == y) != 0 {
		goto i
	}
	J = i
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = Q
	u = T
	v = R
	w = S
	goto d
l:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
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
	x = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = af
	n = ae
	o = ac
	p = ad
	goto h
i:
	z = 0
	ah = m.G1
	if ah == 2 {
		goto m
	}
	q = o
	r = p
	s = n
	j = i
	A = z
n:
	ar = m.G1
	if ar == 2 {
		goto o
	}
	t = z
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	k = A
r:
	aA = m.G1
	C = 0
	if base.B2i32(aA == C)|base.B2i32(t == C) != 0 {
		goto s
	}
	e = j
t:
	aD = m.G1
	if aD|e != 0 {
		goto u
	}
	F = 0
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aR = m.G1
	if aR == 1 {
		goto l
	}
	J = I
	goto j
m:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = am
	r = aq
	s = an
	j = ao
	A = ap
	goto n
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	I = 0
	goto a
o:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = ax
	goto p
q:
	az = m.G0
	B = az - 32
	m.G0 = B
	k = B
	goto r
s:
	m.StepsLeft = b - 1
	aB = Fn4000(m, q, r, s, j, k, 30)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		G = j
		H = 0
		goto b
	}
	e = aB
	goto t
u:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	E = e
y:
	F = E
	goto v
x:
	m.StepsLeft = b - 1
	aF = Fn10615(m, e)
	a = m.M
	b = m.StepsLeft
	D = 1
	aG = m.G1
	if aG == D {
		G = e
		H = D
		goto b
	}
	E = aF
	goto y
w:
	m.G0 = k + 32
	I = F
	goto a
k:
	m.StepsLeft = b
	return J
}
func Fn4075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, c, i, j, z, A, B int32
	var C, D, E, F, k, G, H, l, I, n, f, g, J, o, p, K int32
	var L, q, N, O, P, Q, R, S, T, h, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	i = d
	j = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	k = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	f = i
	g = j
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	q = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = w
	i = y
	j = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[28]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&8192 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = I
l:
	f = H
	g = n
	goto f
k:
	n = int32(uint32(l)>>15) & 127
	goto l
g:
	p = 0
	m.StepsLeft = b - 1
	K = Fn4058(m, c, f, p, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn4391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, j, I, J, k, l, K, L, N, O, P int32
	var Q, R, n, S, T, o, U, d, g, p, V, q, e, W, r, s int32
	var X, Y, Z, aa, ab, t, ac, ad, c, u, ae, af, ag, ah, ai, aj int32
	var ak, v, al, am, h, an, w, ao, ap, x, aq, ar, as, at, au, av int32
	var aw, y, ax, ay, az, z, aA, i, aB, aC, A, B, aD, aE, aF, aG int32
	var aH, aI, aJ, C, aK, aL, aM int32
	f = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	k = l0
	l = f
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	n = f
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	d = k
	g = l
	p = f
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	e = g
i:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(n == r) != 0 {
		goto j
	}
	i = e
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	A = i
m:
	B = A
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = I
	l = J
	goto c
p:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = e
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = R
	goto e
f:
	T = m.G0
	o = T - 16
	m.G0 = o
	U = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	d = o
	g = 2
	p = base.B2i32(U != 1)
	goto g
h:
	if p != 0 {
		B = g
		goto n
	}
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	e = q
	goto i
j:
	s = 0
	X = m.G1
	if X == 2 {
		goto q
	}
	c = e
	u = s
r:
	ae = m.G1
	if ae == 2 {
		goto s
	}
	v = s
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	h = u
v:
	an = m.G1
	w = 0
	if base.B2i32(an == w)|base.B2i32(v == w) != 0 {
		goto w
	}
	x = c
x:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	if aA == 1 {
		goto p
	}
	i = z
	goto k
q:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = ac
	u = ad
	goto r
z:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	z = 0
	goto a
s:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = am
	goto v
w:
	m.StepsLeft = b - 1
	ao = Fn11229(m, c, h)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto z
	}
	x = ao
	goto x
y:
	z = x
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	A = aC
	goto m
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
}
func Fn4412(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, G, H, I, J, n, K, L, d, o, N, O, P, Q, R int32
	var S, T, h, U, V, p, i, W, q, j, X, Y, Z, aa, ab, r int32
	var ac, ad, s, t, ae, af, ag, ah, ai, aj, ak, u, al, am, v, an int32
	var e, f, ao, ap, w, g, aq, x, ar, as, y, k, at, au, av, aw int32
	var ax, ay, az, z, aA, aB, aC, A, aD, c, aE, aF, aG, aH, aI, B int32
	var aJ, C, D, aK, aL, aM, aN, aO, aP, E, aQ, aR, aS int32
	_ = aI
	l = 0
	F = m.G1
	if F == 2 {
		goto f
	}
	d = l0
	o = l
g:
	N = m.G1
	if N == 2 {
		goto h
	}
	h = l
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	i = o
k:
	W = m.G1
	q = 0
	if base.B2i32(W == q)|base.B2i32(h == q) != 0 {
		goto l
	}
	c = i
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
o:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = K
	o = L
	goto g
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = D
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	m.StepsLeft = b
	return
h:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto i
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	p = V & 64
	if p != 0 {
		goto a
	}
	i = p
	goto k
l:
	j = 0
	X = m.G1
	if X == 2 {
		goto q
	}
	s = j
	t = j
r:
	ae = m.G1
	if ae == 2 {
		goto s
	}
	u = j
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	e = s
	f = t
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
	g = e
x:
	aq = m.G1
	x = 0
	if base.B2i32(aq == x)|base.B2i32(u == x) != 0 {
		goto y
	}
	y = g
z:
	k = y
c:
	at = m.G1
	if at == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G1
	if aD == 1 {
		C = i
		D = 0
		goto b
	}
	c = A
	goto m
q:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ac
	t = ad
	goto r
B:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	A = 0
	goto d
s:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	u = ak
	goto t
u:
	am = m.G0
	v = am - 16
	m.G0 = v
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	e = an
	f = v
	goto v
w:
	if e == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, _consts[32]))
	if ap == 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	g = w
	goto x
C:
	k = 28502544
	goto c
y:
	m.StepsLeft = b - 1
	ar = Fn11228(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto B
	}
	y = ar
	goto z
A:
	m.G0 = f + 16
	A = k
	goto d
n:
	if c == 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	if aF != 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+73))))
	if aG != 1 {
		goto a
	}
e:
	goto o
p:
	m.StepsLeft = b - 1
	aI = Fn4413(m, d, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aJ = m.G1
	if aJ == B {
		C = c
		D = B
		goto b
	}
	goto a
	goto a
}
func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, ab, ac, i, ad, ae, af, j, f, c, ag, ah, ai, aj int32
	var ak, al, am, g, an, F, k, ao, ap, aq, ar, as, l, at, au, av int32
	var d, G, H, aw, ax, ay, az, aA, aB, aC, I, aD, aE, aF, n, o int32
	var aG, J, K, aH, aI, L, aJ, aK, aL, aM, aN, aO, aP, p, aQ, aR int32
	var aS, N, aT, h, aU, q, aV, aW, aX, aY, aZ, r, a0, a1, a2, e int32
	var O, P, a3, a4, a5, a6, a7, a8, a9, Q, ba, bb, bc, s, t, bd int32
	var R, S, be, bf, T, bg, bh, bi, bj, bk, bl, bm, u, bn, bo, bp int32
	var U, V, bq, v, br, bs, bt, bu, bv, bw, w, bx, by, bz, x, y int32
	var z, bA, bB, bC, bD, bE, bF, bG, bH, W, X, bI, bJ, bK, bL, bM int32
	var bN, bO, A, bP, bQ, bR, bS, B, C, D, bT, bU, bV, bW, bX, bY int32
	var E, bZ, b0, b1 int32
	Y = m.G1
	if Y == 2 {
		goto e
	}
	j = l0
	f = l1
	c = l2
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	g = 0
h:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(g == F) != 0 {
		goto i
	}
	h = f
j:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
	v = c
l:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = ad
	f = ae
	c = af
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = D
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	m.StepsLeft = b
	return
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto h
i:
	k = 0
	ao = m.G1
	if ao == 2 {
		goto o
	}
	d = f
	G = k
	H = k
p:
	aw = m.G1
	if aw == 2 {
		goto q
	}
	I = k
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	n = G
	o = H
t:
	aG = m.G1
	J = 0
	if base.B2i32(aG == J)|base.B2i32(I == J) != 0 {
		goto u
	}
	L = d
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G1
	if aT == 1 {
		B = f
		C = c
		D = 0
		goto a
	}
	h = N
	goto j
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = at
	G = av
	H = au
	goto p
x:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	N = 0
	goto c
q:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = aC
	goto r
s:
	m.StepsLeft = b - 1
	aE = Fn12754(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aF = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	n = aE
	o = aF
	goto t
u:
	K = 0
	m.StepsLeft = b - 1
	aH = Fn10026(m, d, n, o, K)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto x
	}
	L = aH
	goto v
w:
	N = L
	goto c
k:
	q = 0
	aV = m.G1
	if aV == 2 {
		goto y
	}
	e = c
	O = q
	P = q
z:
	a3 = m.G1
	if a3 == 2 {
		goto A
	}
	Q = q
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	s = O
	t = P
D:
	bd = m.G1
	R = 0
	if base.B2i32(bd == R)|base.B2i32(Q == R) != 0 {
		goto E
	}
	T = e
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	bq = m.G1
	if bq == V {
		B = h
		C = c
		D = V
		goto a
	}
	v = U
	goto l
y:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = a0
	O = a2
	P = a1
	goto z
H:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = S
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	U = 0
	goto d
A:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Q = a9
	goto B
C:
	m.StepsLeft = b - 1
	bb = Fn12754(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bc = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	s = bb
	t = bc
	goto D
E:
	S = 0
	m.StepsLeft = b - 1
	be = Fn10026(m, e, s, t, S)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto H
	}
	T = be
	goto F
G:
	U = T
	goto d
m:
	bs = m.G1
	if bs == 2 {
		goto I
	}
	x = j
	y = h
	z = v
J:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto K
	}
	W = 0
L:
	if base.B2i32(bA == 0)|base.B2i32(W == 0) != 0 {
		goto M
	}
b:
	bS = m.G1
	if bS == 1 {
		B = h
		C = v
		D = 2
		goto a
	}
	goto n
I:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = bx
	y = by
	z = bz
	goto J
N:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = X
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	goto b
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	W = bH
	goto L
M:
	X = 0
	m.StepsLeft = b - 1
	Fn11056(m, x, y, z, X)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto N
	}
	goto b
	goto b
}
func Fn4587(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, c, h, J, K, L, N, O int32
	var P, Q, d, R, s, t, S, T, U, V, W, i, X, Y, Z, e int32
	var j, u, aa, ab, ac, ad, ae, af, ag, v, ah, ai, k, aj, w, ak int32
	var al, x, am, an, ao, ap, aq, ar, as, l, at, au, av, y, aw, f int32
	var ax, ay, z, az, g, aA, A, aB, aC, aD, n, o, p, aE, aF, aG int32
	var aH, aI, aJ, B, aK, aL, aM int32
	_ = aB
	q = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	h = q
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	d = q
f:
	R = m.G1
	s = 0
	if base.B2i32(R == s)|base.B2i32(d == s) != 0 {
		goto g
	}
	f = h
h:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 1) != 0 {
		goto i
	}
	g = c
j:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 2) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = H
	h = I
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = p
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto f
g:
	t = 0
	S = m.G1
	if S == 2 {
		goto n
	}
	e = 25367849
	j = 1
	u = t
o:
	aa = m.G1
	if aa == 2 {
		goto p
	}
	v = t
q:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	k = u
s:
	aj = m.G1
	w = 0
	if base.B2i32(aj == w)|base.B2i32(v == w) != 0 {
		goto t
	}
	x = e
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = m.G1
	if aw == 1 {
		n = c
		o = h
		p = 0
		goto a
	}
	f = y
	goto h
n:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = X
	j = Y
	u = Z
	goto o
w:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	y = 0
	goto b
p:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	v = ag
	goto q
r:
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	k = ai
	goto s
t:
	m.StepsLeft = b - 1
	ak = Fn9585(m, k, e, j, 2)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto w
	}
	x = ak
	goto u
v:
	y = x
	goto b
i:
	m.StepsLeft = b - 1
	ay = Fn4605(m, c, f, 2207)
	a = m.M
	b = m.StepsLeft
	z = 1
	az = m.G1
	if az == z {
		n = c
		o = f
		p = z
		goto a
	}
	g = ay
	goto j
k:
	A = 1
	m.StepsLeft = b - 1
	aB = Fn9599(m, g, 25367763, A)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == A {
		n = g
		o = f
		p = 2
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return g
}
func Fn4590(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, E, F, G, j, H, I, J, c, o, p, K, L, N int32
	var O, P, Q, R, k, S, T, U, d, l, V, q, r, W, X, Y int32
	var Z, aa, s, ab, ac, e, t, ad, ae, af, ag, ah, ai, aj, u, ak int32
	var al, f, g, am, v, an, ao, w, ap, aq, ar, as, at, au, av, x int32
	var aw, ax, ay, y, az, h, aA, z, aB, aC, A, B, aD, aE, aF, aG int32
	var aH, aI, n, aJ, aK, aL int32
	i = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	o = i
	p = i
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = i
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	d = o
	l = p
h:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(k == q) != 0 {
		goto i
	}
	h = d
j:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = H
	o = J
	p = I
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = U
	l = T
	goto h
i:
	r = 0
	W = m.G1
	if W == 2 {
		goto n
	}
	e = l
	t = r
o:
	ad = m.G1
	if ad == 2 {
		goto p
	}
	u = r
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	g = t
s:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(u == v) != 0 {
		goto t
	}
	w = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		A = d
		B = 0
		goto a
	}
	h = y
	goto j
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = ab
	t = ac
	goto o
w:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	y = 0
	goto b
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto q
r:
	al = m.G0
	f = al - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	g = f
	goto s
t:
	m.StepsLeft = b - 1
	an = Fn4028(m, 2, g)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto w
	}
	w = an
	goto u
v:
	m.G0 = g + 16
	y = w
	goto b
k:
	m.StepsLeft = b - 1
	Fn10756(m, h, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	aB = m.G1
	if aB == z {
		A = h
		B = z
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return h
}
func Fn4657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, i, y, z, c, d, A, B, C, D, E, F int32
	var G, f, H, j, I, k, l, J, K, g, L, e, N, O, h, P int32
	var Q, n, R, o, S, p, q, r, T, U, V, W, X, Y, s, Z int32
	var aa, ab int32
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	f = 0
e:
	H = m.G1
	if d != 0 {
		goto f
	}
	j = 1
g:
	if j != 0 {
		goto h
	}
	e = c
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	h = d
k:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	o = e
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = y
	d = z
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	f = G
	goto e
f:
	j = H
	goto g
h:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(f == k) != 0 {
		goto o
	}
	g = c
p:
	L = m.G1
	if L == 0 {
		goto q
	}
	e = g
	goto i
o:
	l = 0
	m.StepsLeft = b - 1
	J = Fn4656(m, c, l)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		p = c
		q = d
		r = l
		goto a
	}
	g = J
	goto p
q:
	m.StepsLeft = b
	return g
j:
	O = *(*int32)(unsafe.Add(a, uint32(d+68)))
	h = O & 16777215
	goto k
l:
	m.StepsLeft = b - 1
	Q = Fn4656(m, e, h)
	a = m.M
	b = m.StepsLeft
	n = 1
	R = m.G1
	if R == n {
		p = e
		q = h
		r = n
		goto a
	}
	o = Q
	goto m
n:
	m.StepsLeft = b
	return o
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, q, P, Q, c, g, R, S, T, U, V, W int32
	var X, h, Y, Z, r, s, aa, t, u, ab, ac, ad, ae, af, i, ag int32
	var ah, ai, d, j, k, aj, ak, al, am, an, ao, ap, l, aq, v, ar int32
	var as, n, at, w, au, av, x, y, aw, ax, ay, az, aA, aB, o, aC int32
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, z, aP, aQ int32
	var f, p, aR, aS, aT, aU, aV, aW, aX, aY, A, aZ, a0, B, a1, a2 int32
	var a3, a4, a5, a6, a7, C, a8, a9, ba, D, E, bb, F, bc, G, H int32
	var bd, be, bf, bg, bh, bi, I, bj, bk, bl int32
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	g = l2
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	h = 0
g:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto h
	}
	r = base.B2i32(uint32(c) < 2)
i:
	if r != 0 {
		goto j
	}
	s = 1
k:
	if s != 0 {
		goto l
	}
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	e = c
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	F = e
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = P
	g = Q
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto g
h:
	r = l1
	goto i
j:
	s = Y
	goto k
l:
	aa = m.G1
	t = 0
	if base.B2i32(aa == t)|base.B2i32(h == t) != 0 {
		goto s
	}
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	goto m
s:
	u = 0
	ab = m.G1
	if ab == 2 {
		goto v
	}
	d = c
	j = u
	k = 1
w:
	aj = m.G1
	if aj == 2 {
		goto x
	}
	l = u
y:
	aq = m.G1
	v = 0
	if base.B2i32(aq == v)|base.B2i32(l == v) != 0 {
		goto z
	}
	n = d
A:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	av = m.G1
	if av == 0 {
		goto D
	}
E:
	aF = m.G1
	if aF == 1 {
		G = c
		H = 0
		goto a
	}
	goto t
v:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = ag
	j = ah
	k = ai
	goto w
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	goto E
x:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	l = ap
	goto y
z:
	m.StepsLeft = b - 1
	ar = Fn10881(m, d, j, k)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		x = d
		y = 0
		goto b
	}
	n = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn5273(m, n)
	a = m.M
	b = m.StepsLeft
	w = 1
	au = m.G1
	if au == w {
		x = n
		y = w
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	e = aI
	goto o
p:
	aK = m.G1
	if aK == 2 {
		goto F
	}
	f = g
	p = e
G:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto H
	}
	A = 0
I:
	if base.B2i32(aR == 0)|base.B2i32(A == 0) != 0 {
		goto J
	}
	B = f
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = 1
	bb = m.G1
	if bb == E {
		G = e
		H = E
		goto a
	}
	F = D
	goto q
F:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = aP
	p = aQ
	goto G
M:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	D = 0
	goto c
H:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	A = aY
	goto I
J:
	m.StepsLeft = b - 1
	aZ = Fn10723(m, f, p, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto M
	}
	B = aZ
	goto K
L:
	D = B
	goto c
r:
	m.StepsLeft = b
	return F
}
func Fn4721(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, d, i, x, y, z, A, B int32
	var C, D, j, E, F, c, k, l, n, G, e, f, H, o, I, J int32
	var K, L, N, O, P, Q, p, R, S, T int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = g
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	j = g
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	e = d
	f = i
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(j == o) != 0 {
		goto g
	}
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = v
	i = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	j = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	if k&1 != 0 {
		goto k
	}
	l = 25234845
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if k&2 != 0 {
		goto m
	}
	n = 25404859
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	e = G
	f = c
	goto f
k:
	l = 25171755
	goto l
m:
	n = 25169873
	goto n
g:
	m.StepsLeft = b - 1
	Fn5099(m, e, 25290408, f)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, A, B, C, D, aN, aO int32
	var aP, aQ, aR, aS, aT, E, aU, Y, d, aV, aW, aX, aY, aZ, h, a0 int32
	var a1, a2, a3, a4, F, G, Z, aa, ab, a5, a6, a7, a8, a9, ba, bb int32
	var H, bc, bd, ac, I, J, be, ad, ae, af, ag, e, K, L, N, ah int32
	var bf, ai, bg, O, aj, r, P, Q, i, R, bh, ak, al, bi, bj, s int32
	var bk, j, bl, am, bm, an, bn, ao, ap, bo, bp, bq, br, bs, bt, k int32
	var bu, bv, bw, aq, bx, t, by, bz, ar, as, bA, u, bB, bC, bD, bE int32
	var bF, S, bG, bH, bI, c, at, au, bJ, bK, bL, bM, bN, bO, bP, l int32
	var bQ, av, bR, bS, n, f, aw, bT, ax, bU, ay, bV, bW, g, bX, T int32
	var bY, U, V, o, bZ, b0, az, b1, v, b2, b3, b4, p, b5, W, aA int32
	var b6, b7, b8, b9, w, x, y, ca, cb, cc, cd, ce, cf, X, cg, ch int32
	var ci, aB, cj, ck, aC, aD, cl, cm, cn, co, cp, cq, z, cr, cs, ct int32
	aE = m.G1
	if aE == 2 {
		goto h
	}
	A = l0
	B = l1
	C = l2
	D = l3
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	E = 0
k:
	aU = m.G1
	Y = 0
	if base.B2i32(aU == Y)|base.B2i32(E == Y) != 0 {
		goto l
	}
	t = A
m:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto n
	}
	ar = base.B2i32(t&-3 == 0)
o:
	if ar != 0 {
		goto p
	}
	as = 1
q:
	if as != 0 {
		goto r
	}
s:
	ck = m.G1
	if ck == 0 {
		goto t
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
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = aJ
	B = aK
	C = aL
	D = aM
	goto i
e:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aD
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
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
	E = aT
	goto k
l:
	d = 0
	aV = m.G1
	if aV == 2 {
		goto u
	}
	F = C
	G = D
	Z = d
	aa = d
	ab = d
v:
	a5 = m.G1
	if a5 == 2 {
		goto w
	}
	H = d
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	ag = d
	e = Z
	K = aa
	L = d
	N = ab
	ah = d
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	R = e
B:
	bh = m.G1
	ak = 0
	if base.B2i32(bh == ak)|base.B2i32(H == ak) != 0 {
		goto C
	}
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	s = R
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(H == 1) != 0 {
		goto G
	}
	an = s
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G1
	if bx == 1 {
		aC = A
		aD = 0
		goto e
	}
	t = aq
	goto m
u:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = a0
	G = a1
	Z = a2
	aa = a4
	ab = a3
	goto v
g:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ap
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	aq = 0
	goto f
w:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	H = bb
	goto x
y:
	bd = m.G0
	ac = 16
	I = bd - ac
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	be = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(be+ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = ae & 2147418113
	ag = base.B2i32(af == 858980353)
	e = ad
	K = J
	L = af
	N = I
	ah = ae
	goto z
A:
	if ag != 0 {
		i = e
		goto b
	}
	if L == 1145307137 {
		i = e
		goto b
	}
	if ah&2 == 0 {
		goto J
	}
	r = e
	P = L
K:
	if P == 858980353 {
		i = r
		goto b
	}
	if P == 1145307137 {
		i = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if Q != 0 {
		s = Q
		goto F
	}
	i = Q
b:
	R = i
	goto B
J:
	ai = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	O = bg & -4
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if aj&2 == 0 {
		ai = O
		goto L
	}
	r = O
	P = aj & 2147418113
	goto K
C:
	al = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, al)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		ao = R
		ap = al
		goto g
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j = 0
	m.StepsLeft = b - 1
	bl = Fn11113(m, K, s, F, G, j, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	am = 1
	bm = m.G1
	if bm == am {
		ao = s
		ap = am
		goto g
	}
	an = bl
	goto H
I:
	m.G0 = N + 16
	aq = an
	goto f
n:
	ar = t
	goto o
p:
	as = by
	goto q
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(E == 1) != 0 {
		goto M
	}
N:
	goto s
M:
	u = 0
	bB = m.G1
	if bB == 2 {
		goto O
	}
	c = B
	at = u
	au = u
P:
	bJ = m.G1
	if bJ == 2 {
		goto Q
	}
	l = u
R:
	bQ = m.G1
	if bQ != 0 {
		goto S
	}
	av = c + 12
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = bR
	f = av
	aw = base.B2i32(bS&4 == 0)
T:
	bT = m.G1
	ax = 0
	if aw&base.B2i32(bT == ax) == ax {
		goto U
	}
	T = n
V:
	bY = m.G1
	if bY == 0 {
		goto W
	}
	V = T
	o = f
X:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 1) != 0 {
		goto Y
	}
	v = V
Z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 2) != 0 {
		goto aa
	}
	p = v
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
ad:
	W = p
	aA = o
ae:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto af
	}
a:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
d:
	aB = 1
	cj = m.G1
	if cj == aB {
		aC = t
		aD = aB
		goto e
	}
	goto N
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c = bG
	at = bH
	au = bI
	goto P
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto d
Q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	l = bP
	goto R
S:
	n = at
	f = au
	aw = u
	goto T
U:
	bU = m.G1
	ay = 0
	if base.B2i32(bU == ay)|base.B2i32(l == ay) != 0 {
		goto ah
	}
	g = n
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	T = g
	goto V
ah:
	m.StepsLeft = b - 1
	bV = Fn7519(m, n)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = n
		x = f
		y = 0
		goto c
	}
	g = bV
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto a
	}
	if g&3 == 0 {
		W = g
		aA = f
		goto ae
	}
	goto a
W:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto d
	}
	V = U
	o = c + 12
	goto X
Y:
	m.StepsLeft = b - 1
	b0 = Fn4256(m, -1)
	a = m.M
	b = m.StepsLeft
	az = 1
	b1 = m.G1
	if b1 == az {
		w = V
		x = o
		y = az
		goto c
	}
	v = b0
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn7519(m, v)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		w = v
		x = o
		y = 2
		goto c
	}
	p = b3
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p == 0 {
		goto a
	}
	if p&3 != 0 {
		goto a
	}
	goto ad
af:
	m.StepsLeft = b - 1
	Fn5669(m, c, W)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		w = W
		x = aA
		y = 3
		goto c
	}
	goto a
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 | 262144
	goto d
t:
	m.StepsLeft = b
	return 2
}
func Fn4790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, i, aj, ak, al, am, p, q, r, j, an, ao int32
	var ap, aq, ar, as, at, s, au, F, c, av, aw, ax, ay, az, e, aA int32
	var aB, aC, aD, aE, t, u, G, H, I, aF, aG, aH, aI, aJ, aK, aL int32
	var v, aM, aN, J, w, x, aO, K, L, N, O, d, y, z, A, P int32
	var aP, Q, aQ, B, R, k, C, D, f, E, aR, S, T, aS, aT, l int32
	var aU, g, aV, U, aW, V, aX, W, X, aY, aZ, a0, a1, a2, a3, h int32
	var a4, a5, a6, Y, a7, n, a8, a9, Z, aa, ba, bb, ab, bc, bd, ac int32
	var ad, be, bf, bg, bh, bi, bj, o, bk, bl, bm int32
	_ = bb
	ae = m.G1
	if ae == 2 {
		goto e
	}
	p = l0
	q = l1
	r = l2
	j = l3
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	s = 0
h:
	au = m.G1
	F = 0
	if base.B2i32(au == F)|base.B2i32(s == F) != 0 {
		goto i
	}
	n = j
j:
	a8 = m.G1
	a9 = m.G1
	if a9 != 0 {
		goto k
	}
	Z = base.B2i32(n&-3 == 0)
l:
	if Z != 0 {
		goto m
	}
	aa = 1
n:
	if aa != 0 {
		goto o
	}
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = aj
	q = ak
	r = al
	j = am
	goto f
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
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
	s = at
	goto h
i:
	c = 0
	av = m.G1
	if av == 2 {
		goto r
	}
	t = r
	u = j
	G = c
	H = c
	I = c
s:
	aF = m.G1
	if aF == 2 {
		goto t
	}
	v = c
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	O = c
	d = G
	y = H
	z = c
	A = I
	P = c
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	E = d
y:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(v == S) != 0 {
		goto z
	}
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	l = E
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(v == 1) != 0 {
		goto D
	}
	V = l
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		ac = j
		ad = 0
		goto b
	}
	n = Y
	goto j
r:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aA
	u = aB
	G = aC
	H = aE
	I = aD
	goto s
d:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = X
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	Y = 0
	goto c
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	v = aL
	goto u
v:
	aN = m.G0
	J = 16
	w = aN - J
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	aO = *(*int32)(unsafe.Add(a, uint32(x+8)))
	K = *(*int32)(unsafe.Add(a, uint32(aO+J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L & 2147418113
	O = base.B2i32(N == 858980353)
	d = K
	y = x
	z = N
	A = w
	P = L
	goto w
x:
	if O != 0 {
		f = d
		goto a
	}
	if z == 1145307137 {
		f = d
		goto a
	}
	if P&2 == 0 {
		goto G
	}
	k = d
	C = z
H:
	if C == 858980353 {
		f = k
		goto a
	}
	if C == 1145307137 {
		f = k
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k-4)))
	if D != 0 {
		l = D
		goto C
	}
	f = D
a:
	E = f
	goto y
G:
	Q = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	B = aQ & -4
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R&2 == 0 {
		Q = B
		goto I
	}
	k = B
	C = R & 2147418113
	goto H
z:
	T = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, T)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		W = E
		X = T
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	g = 0
	m.StepsLeft = b - 1
	aV = Fn11113(m, y, l, t, u, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	U = 1
	aW = m.G1
	if aW == U {
		W = l
		X = U
		goto d
	}
	V = aV
	goto E
F:
	m.G0 = A + 16
	Y = V
	goto c
k:
	Z = p
	goto l
m:
	aa = a8
	goto n
o:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 1) != 0 {
		goto J
	}
K:
	goto p
J:
	m.StepsLeft = b - 1
	bb = Fn4046(m, q, n)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		ac = n
		ad = ab
		goto b
	}
	goto K
q:
	m.StepsLeft = b
	return 2
}
func Fn4799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, d, X, Y, Z, aa, l, n, o, p, ab, ac int32
	var ad, ae, af, ag, ah, e, ai, w, x, aj, ak, al, am, an, q, ao int32
	var ap, aq, f, g, y, ar, as, at, au, av, aw, ax, z, ay, h, az int32
	var aA, aB, A, aC, aD, B, C, aE, aF, aG, aH, aI, aJ, aK, r, aL int32
	var aM, aN, s, aO, i, aP, D, aQ, aR, aS, aT, aU, E, aV, aW, j int32
	var c, aX, aY, aZ, a0, a1, a2, a3, F, a4, G, a5, a6, H, a7, a8 int32
	var a9, ba, bb, bc, bd, I, be, bf, bg, J, bh, bi, K, bj, bk, bl int32
	var bm, bn, bo, bp, L, bq, br, bs, bt, bu, bv, bw, N, bx, by, O int32
	var P, t, bz, Q, bA, bB, bC, bD, bE, bF, bG, R, bH, bI, bJ, bK int32
	var bL, bM, bN, u, v, bO, bP, bQ, bR, bS, bT, k, bU, bV, bW int32
	S = m.G1
	if S == 2 {
		goto d
	}
	l = l0
	n = l1
	o = l2
	p = l3
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	e = 0
g:
	ai = m.G1
	w = 0
	if base.B2i32(ai == w)|base.B2i32(e == w) != 0 {
		goto h
	}
	i = l
i:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
k:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto l
	}
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = X
	n = Y
	o = Z
	p = aa
	goto e
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = v
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	m.StepsLeft = b
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto g
h:
	x = 0
	aj = m.G1
	if aj == 2 {
		goto o
	}
	f = o
	g = p
	y = x
p:
	ar = m.G1
	if ar == 2 {
		goto q
	}
	z = x
r:
	ay = m.G1
	if ay != 0 {
		goto s
	}
	h = 2
t:
	az = m.G1
	if az == 0 {
		goto u
	}
v:
	aB = m.G1
	A = 0
	if base.B2i32(aB == A)|base.B2i32(z == A) != 0 {
		goto w
	}
	B = h
x:
	C = B
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = m.G1
	if aO == 1 {
		u = l
		v = 0
		goto b
	}
	i = s
	goto i
o:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f = ao
	g = ap
	y = aq
	goto p
A:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	s = 0
	goto c
q:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	z = ax
	goto r
s:
	h = y
	goto t
u:
	switch f {
	case 0:
		C = h
		goto y
	case 1:
		goto B
	default:
	}
	goto v
B:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	s = aA
	goto c
w:
	m.StepsLeft = b - 1
	aC = Fn4031(m, f, g)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto A
	}
	B = aC
	goto x
z:
	s = C
	goto c
j:
	D = 0
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	j = n
	c = i
D:
	aX = m.G1
	if aX == 2 {
		goto E
	}
	F = D
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	G = D
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
J:
	a6 = m.G1
	H = 0
	if base.B2i32(a6 == H)|base.B2i32(F == H) != 0 {
		goto K
	}
a:
	J = 1
	bh = m.G1
	if bh == J {
		u = i
		v = J
		goto b
	}
	goto k
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = aV
	c = aW
	goto D
L:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	goto a
E:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	F = a3
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = c
	G = base.B2i32(c == 0)
	goto H
I:
	if G != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5669(m, j, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto L
	}
	goto a
l:
	K = 0
	bj = m.G1
	if bj == 2 {
		goto M
	}
	L = K
N:
	bq = m.G1
	if bq == 2 {
		goto O
	}
	N = K
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	t = L
R:
	bz = m.G1
	Q = 0
	if base.B2i32(bz == Q)|base.B2i32(N == Q) != 0 {
		goto S
	}
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
V:
	bM = m.G1
	if bM == 1 {
		u = i
		v = 2
		goto b
	}
	goto m
M:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	L = bp
	goto N
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + R
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + R
	goto V
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	N = bw
	goto P
Q:
	by = m.G0
	O = by - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	t = P
	goto R
S:
	m.StepsLeft = b - 1
	Fn11216(m, t, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4868(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L, N, O, q, P, Q, R, d, r, h, S, T, U, s, i int32
	var V, t, W, u, v, w, x, c, X, j, Y, Z, aa, k, g, y int32
	var l, z, n, A, B, ab, C, ac, o, ad, D, E, ae, F, G, af int32
	var H, ag, ah, ai, aj, ak, al, am, an, e, f, ao, I, J, ap, K int32
	var aq, ar, as int64
	_, _ = ab, ak
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if r != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn11249(m, l0+48)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
g:
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	Fn5863(m, am, an<<2)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if e != 0 {
		goto h
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap != 0 {
		goto j
	}
	K = 196824
k:
	m.StepsLeft = b - 1
	Fn5863(m, l0, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	q = 2
	m.StepsLeft = b - 1
	Fn5863(m, N, O<<(uint(q)%32))
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	m.StepsLeft = b - 1
	Fn5863(m, P, Q<<(uint(q)%32))
	a = m.M
	b = m.StepsLeft
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	if S == 0 {
		goto l
	}
	s = r
	i = h
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if t == 0 {
		goto n
	}
	u = t
o:
	v = *(*int32)(unsafe.Add(a, _consts[41]))
	w = 0
	if u <= w {
		goto p
	}
	x = w
q:
	c = s + x
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, _consts[40]))
	if j == 0 {
		goto r
	}
	k = j
	g = v
	y = j
s:
	l = c + 12
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	n = c + 4
	A = 0
	if y <= A {
		goto t
	}
	B = A
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = X + B
	if k != 0 {
		o = k
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn5723(m, d+12)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	if C != 0 {
		o = C
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5723(m, d+12)
	a = m.M
	b = m.StepsLeft
	o = ac
a:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	D = 0
	if D < o {
		goto v
	}
	E = D - g
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + E
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae - g
	F = 24
	G = i + 4
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c+F))) = af
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = i + 28
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+F)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ak = Fn5723(m, d+12)
	a = m.M
	b = m.StepsLeft
b:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	if al == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = 0
	goto f
l:
	m.StepsLeft = b - 1
	Fn10114(m, h+36)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	s = U
	i = T
	goto m
n:
	m.StepsLeft = b - 1
	W = Fn5723(m, d+12)
	a = m.M
	b = m.StepsLeft
	u = W
	goto o
p:
	x = V - v
	goto q
r:
	m.StepsLeft = b - 1
	Y = Fn5723(m, d+12)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	aa = *(*int32)(unsafe.Add(a, _consts[40]))
	k = aa
	g = Z
	y = Y
	goto s
t:
	B = z
	goto u
v:
	E = g
	goto w
x:
	m.StepsLeft = b - 1
	Fn10115(m, h+36)
	a = m.M
	b = m.StepsLeft
	goto y
h:
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ao = *(*int32)(unsafe.Add(a, _consts[43]))
	if ao == e {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = f
	if f == 0 {
		goto c
	}
	J = I
A:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = J
c:
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
z:
	*(*int32)(unsafe.Add(a, _consts[43])) = f
	if f != 0 {
		J = p
		goto A
	}
	goto c
j:
	K = 262448
	goto k
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, u, v, w, x, c, y, z, A, B, C, D, e, f, g int32
	var h, i, n, E, F, G, H, I, J, K, o, L, N, p, j, q int32
	var O, P, k, Q, r, R, S, s, T, U, V, W, X, Y, Z, d int32
	var aa, ab, ac int32
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	n = l
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	o = l
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	k = n
f:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(o == r) != 0 {
		goto g
	}
	s = e
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 24
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = y
	f = z
	g = A
	h = B
	i = C
	n = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 24
	m.StepsLeft = b
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto d
e:
	N = m.G0
	p = 16
	j = N - p
	m.G0 = j
	m.StepsLeft = b - 1
	q = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	m.StepsLeft = b - 1
	P = Fn10861(m, O)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + p
	k = P
	goto f
g:
	m.StepsLeft = b - 1
	R = Fn4933(m, e, f, g, h, i, k)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	s = R
	goto h
i:
	m.StepsLeft = b
	return s
}
func Fn4952(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, O, P, Q, R, S, u, T, U, g, j, V, W, X, Y, Z int32
	var aa, ab, k, ac, v, ad, ae, c, af, l, ag, ah, ai, n, aj, ak int32
	var al, am, an, o, ao, ap, aq, e, w, x, ar, as, at, au, av, aw int32
	var ax, p, ay, y, az, z, aA, h, f, aB, A, aC, aD, d, aE, aF int32
	var aG, B, q, aH, C, aI, aJ, D, E, F, G, aK, aL, aM, aN, aO int32
	var aP, r, aQ, aR, aS, s, H, aT, I, i, aU, J, K, L, aV, aW int32
	var aX, aY, aZ, a0, N, a1, a2, a3 int32
	t = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	g = l0
	j = t
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	k = t
h:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(k == v) != 0 {
		goto i
	}
	c = g
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	l = base.B2i32(c == 0)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	I = c
p:
	i = I
a:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = L
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = T
	j = U
	goto f
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn5026(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		J = g
		K = j
		L = 0
		goto c
	}
	c = ad
	goto j
k:
	l = j
	goto l
m:
	if l != 0 {
		i = c
		goto a
	}
	if c&3 != 0 {
		i = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 7 {
		i = c
		goto a
	}
	goto n
o:
	n = 0
	aj = m.G1
	if aj == 2 {
		goto r
	}
	e = c
	w = n
	x = n
s:
	ar = m.G1
	if ar == 2 {
		goto t
	}
	p = n
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	h = w
	f = x
w:
	aB = m.G1
	A = 0
	if base.B2i32(aB == A)|base.B2i32(p == A) != 0 {
		goto x
	}
	d = h
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	q = e
A:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = 1
	aT = m.G1
	if aT == H {
		J = c
		K = l
		L = H
		goto c
	}
	I = s
	goto p
r:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = ao
	w = aq
	x = ap
	goto s
d:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	s = 0
	goto b
t:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&8192 != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+12)))
	z = az
F:
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	h = aA
	f = z
	goto w
E:
	z = int32(uint32(y)>>15) & 127
	goto F
x:
	m.StepsLeft = b - 1
	aC = Fn4026(m, h, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		E = e
		F = h
		G = 0
		goto d
	}
	d = aC
	goto y
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aF&32 != 0 {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = aG
H:
	q = B
	goto A
G:
	B = e + 12
	goto H
B:
	m.StepsLeft = b - 1
	Fn4030(m, d, 0, f, q, d)
	a = m.M
	b = m.StepsLeft
	C = 1
	aI = m.G1
	if aI == C {
		E = q
		F = d
		G = C
		goto d
	}
	goto C
D:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		s = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D&-4161537 | f<<15
	s = d
	goto b
q:
	m.StepsLeft = b
	return i
}
func Fn4965(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244636, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759400)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4966(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244546, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759412)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4967(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244462, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759424)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4968(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244590, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759436)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4969(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244504, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759448)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4974(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244765, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759556)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4976(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, z, A, e, B, C, D, E, F, G, H int32
	var f, I, J, j, g, k, K, L, l, N, O, c, P, n, o, Q int32
	var R, d, S, h, T, p, U, q, V, r, s, W, X, Y, Z, aa int32
	var t, ab, ac, ad, ae, af int32
	i = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	e = l0
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	f = i
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	l = i
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	c = e
i:
	P = m.G1
	n = 0
	if base.B2i32(P == n)|base.B2i32(f == n) != 0 {
		goto j
	}
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	d = c
m:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	q = d
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + t
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + t
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	f = H
	goto e
f:
	J = m.G0
	j = 16
	g = J - j
	m.G0 = g
	m.StepsLeft = b - 1
	k = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	K = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	L = Fn10862(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + j
	l = base.B2i32(L != 0)
	goto g
h:
	if l != 0 {
		d = e
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	c = O
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244719, o)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		r = c
		s = o
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = 0
	m.StepsLeft = b - 1
	T = Fn5032(m, d, h, h, h, 2, 27759580)
	a = m.M
	b = m.StepsLeft
	p = 1
	U = m.G1
	if U == p {
		r = d
		s = p
		goto a
	}
	q = T
	goto o
p:
	m.StepsLeft = b
	return q
}
func Fn4983(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10862(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5099(m, c, 25244675, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn5032(m, d, o, o, p, p, 27759640)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn5102(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aa, ab, ac, ad, ae, x, af, ag, ah, c, y, I, ai, aj, ak int32
	var al, am, an, ao, z, ap, aq, l, J, ar, K, L, as, at, au, av int32
	var aw, N, ax, ay, A, n, az, aA, aB, aC, aD, aE, aF, O, aG, aH int32
	var P, aI, Q, aJ, aK, aL, aM, aN, aO, aP, aQ, R, aR, aS, aT, aU int32
	var aV, aW, aX, B, aY, C, D, aZ, E, a0, a1, a2, a3, a4, f, a5 int32
	var a6, a7, a8, a9, o, g, d, S, T, ba, bb, bc, bd, be, bf, bg int32
	var h, bh, bi, U, p, i, bj, q, r, bk, V, bl, bm, e, bn, bo int32
	var j, bp, bq, W, br, s, bs, bt, bu, F, bv, bw, bx, t, u, v int32
	var w, by, bz, bA, bB, bC, bD, k, bE, bF, bG, X, bH, bI, Y, Z int32
	var bJ, bK, bL, bM, bN, bO, G, bP, bQ, bR int32
	H = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	c = l0
	y = l1
	I = H
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	z = H
i:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto j
	}
	l = base.B2i32(c != 10)
k:
	if l != 0 {
		goto l
	}
	J = 1
m:
	if J != 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	D = l
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(z == 1) != 0 {
		goto r
	}
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	m.StepsLeft = b
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = af
	y = ag
	I = ah
	goto g
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Y
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	z = ao
	goto i
j:
	l = I
	goto k
l:
	J = ap
	goto m
n:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(z == K) != 0 {
		goto u
	}
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	goto o
u:
	L = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	A = 25281270
	n = L
y:
	az = m.G1
	if az == 2 {
		goto z
	}
	O = L
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
C:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(O == Q) != 0 {
		goto D
	}
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
G:
	aU = m.G1
	if aU == 1 {
		Y = l
		Z = 0
		goto c
	}
	goto v
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	A = ax
	n = ay
	goto y
H:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto G
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	O = aF
	goto A
B:
	aH = m.G0
	P = aH - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	goto C
D:
	m.StepsLeft = b - 1
	Fn5127(m, A, n)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto H
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aX & 31
e:
	D = C
	goto q
d:
	B = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(B) <= 5)&(int32(base.Ui32(int32(43))>>(uint(B)%32))&1) != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[45])))
		C = aY
		goto e
	}
	C = c&1 | 20
	goto e
r:
	E = 0
	a0 = m.G1
	if a0 == 2 {
		goto I
	}
	o = c
	g = D
	d = y
	S = E
	T = E
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	h = E
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	p = S
	i = T
N:
	bj = m.G1
	if bj == 0 {
		goto O
	}
	r = p
P:
	bk = m.G1
	V = 0
	if base.B2i32(bk == V)|base.B2i32(h == V) != 0 {
		goto Q
	}
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	e = r
b:
	bn = m.G1
	if bn == 0 {
		goto T
	}
	j = o
U:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 1) != 0 {
		goto V
	}
	s = g
W:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
	F = j
Y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
ac:
	X = 1
	bH = m.G1
	if bH == X {
		Y = D
		Z = X
		goto c
	}
	goto s
I:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = a5
	g = a9
	d = a6
	S = a7
	T = a8
	goto J
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	goto ac
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = bg
	goto L
M:
	bi = m.G0
	U = bi - 16
	m.G0 = U
	p = base.B2i32(28 < uint32(d))
	i = U
	goto N
O:
	if p != 0 {
		e = p
		goto b
	}
	q = d*10 + 27759920
	if q == 0 {
		e = q
		goto b
	}
	if int32(1)<<(uint(d)%32)&58785793 != 0 {
		e = q
		goto b
	}
	r = q
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5140(m, o, r)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		t = o
		u = g
		v = r
		w = 0
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	bo = *(*int32)(unsafe.Add(a, _consts[46]))
	j = bo
	goto U
V:
	m.StepsLeft = b - 1
	bq = Fn9447(m, 25355917, i)
	a = m.M
	b = m.StepsLeft
	W = 1
	br = m.G1
	if br == W {
		t = j
		u = g
		v = e
		w = W
		goto a
	}
	s = bq
	goto W
X:
	m.StepsLeft = b - 1
	bt = Fn5103(m, j, s)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		t = j
		u = s
		v = e
		w = 2
		goto a
	}
	F = bt
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5273(m, F)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		t = F
		u = s
		v = e
		w = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5182(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, at, au, av, aw, ax, I, ay, az, aA, o, J, S, aB, p, aC int32
	var aD, aE, aF, aG, aH, aI, K, aJ, T, aK, aL, aM, aN, aO, U, aP int32
	var aQ, q, L, aR, aS, aT, aU, aV, aW, aX, aY, V, aZ, a0, W, a1 int32
	var a2, a3, a4, a5, a6, a7, X, a8, a9, ba, Y, bb, r, bc, bd, Z int32
	var aa, be, s, bf, bg, bh, bi, bj, t, bk, bl, bm, bn, c, f, ab int32
	var g, bo, bp, bq, br, bs, bt, bu, h, bv, e, bw, bx, ac, ad, N int32
	var u, v, by, w, O, P, bz, ae, bA, bB, af, bC, ag, bD, Q, ah int32
	var bE, i, j, k, bF, ai, bG, bH, aj, bI, d, bJ, bK, bL, bM, ak int32
	var bN, al, am, x, l, bO, n, y, z, A, bP, bQ, bR, B, C, D int32
	var E, F, bS, bT, bU, bV, bW, bX, G, bY, bZ, b0, an, ao, b1, ap int32
	var aq, b2, ar, as, b3, b4, b5, b6, b7, b8, R, b9, ca, cb int32
	H = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	o = l0
	J = H
	S = H
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	p = 2
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	K = H
l:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(K == T) != 0 {
		goto m
	}
	r = o
n:
	bc = m.G1
	bd = m.G1
	if bd != 0 {
		goto o
	}
	Z = base.B2i32(r == 2)
p:
	if Z != 0 {
		goto q
	}
	aa = 1
r:
	if aa != 0 {
		goto s
	}
	aq = p
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = as
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	m.StepsLeft = b
	return 0
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	o = ay
	J = az
	S = aA
	goto h
i:
	p = S
	goto j
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aI
	goto l
m:
	aK = m.G1
	if aK == 2 {
		goto v
	}
	q = o
	L = 3553
w:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto x
	}
	V = 0
y:
	if base.B2i32(aR == 0)|base.B2i32(V == 0) != 0 {
		goto z
	}
	W = q
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G1
	if bb == 1 {
		ar = o
		as = 0
		goto d
	}
	r = Y
	goto n
v:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = aP
	L = aQ
	goto w
C:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = L
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	Y = 0
	goto e
x:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	V = aY
	goto y
z:
	m.StepsLeft = b - 1
	aZ = Fn10723(m, q, L, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto C
	}
	W = aZ
	goto A
B:
	Y = W
	goto e
o:
	Z = J
	goto p
q:
	aa = bc
	goto r
s:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(K == 1) != 0 {
		goto D
	}
	ap = p
E:
	aq = ap
	goto t
D:
	s = 0
	bf = m.G1
	if bf == 2 {
		goto F
	}
	c = r
	f = s
	ab = s
	g = s
G:
	bo = m.G1
	if bo == 2 {
		goto H
	}
	h = s
I:
	bv = m.G1
	if bv != 0 {
		goto J
	}
	e = base.B2i32(c == 0)
K:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	N = f
	u = e
	v = g
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	P = N
O:
	bz = m.G1
	ae = 0
	if base.B2i32(bz == ae)|base.B2i32(h == ae) != 0 {
		goto P
	}
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	af = P
S:
	bC = m.G1
	if bC == 0 {
		goto T
	}
	i = af
	j = u
	k = v
U:
	bF = m.G1
	if i != 0 {
		goto V
	}
	ai = 1
W:
	if ai == 0 {
		x = c
		l = i
		goto b
	}
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	d = i
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
aa:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
ac:
	bM = m.G1
	if bM == 0 {
		goto ad
	}
	al = c
	am = d
ae:
	x = al
	l = am
b:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	n = x
	y = l
	z = j
	A = k
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 3) != 0 {
		goto ag
	}
ah:
	bR = m.G1
	if bR == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = 1
	b1 = m.G1
	if b1 == ao {
		ar = r
		as = ao
		goto d
	}
	ap = an
	goto E
F:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bk
	f = bn
	ab = bl
	g = bm
	goto G
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	an = 0
	goto f
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	h = bu
	goto I
J:
	e = ab
	goto K
L:
	if e != 0 {
		n = c
		y = f
		z = e
		A = g
		goto c
	}
	if c&3 != 0 {
		n = c
		y = f
		z = e
		A = g
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		n = c
		y = f
		z = e
		A = g
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	N = ad
	u = ad
	v = ac
	goto M
N:
	w = N
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27884040 {
		af = w
		goto S
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if O != 0 {
		w = O
		goto aj
	}
	P = O
	goto O
P:
	m.StepsLeft = b - 1
	Fn5139(m, u, 27884040)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		B = c
		C = P
		D = u
		E = v
		F = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ag = c + 20
	if v&1 == 0 {
		goto ak
	}
	Q = ag
al:
	ah = Q + 8
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = bE
	j = Q
	k = ah
	goto U
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	Q = bD
	goto al
V:
	ai = bF
	goto W
X:
	m.StepsLeft = b - 1
	bH = Fn11473(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		B = c
		C = i
		D = j
		E = k
		F = aj
		goto a
	}
	d = bH
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		x = c
		l = d
		goto b
	}
	if d&3 != 0 {
		x = c
		l = d
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		B = c
		C = d
		D = j
		E = k
		F = 2
		goto a
	}
	goto ac
ad:
	ak = j + 8
	bN = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ak
	am = bN
	goto ae
af:
	an = l
	goto f
ag:
	m.StepsLeft = b - 1
	Fn5140(m, n, 25281075)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		B = n
		C = y
		D = z
		E = A
		F = 3
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return aq
}
func Fn5188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn10723(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[44]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn5099(m, g, 25271973, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5189(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn10723(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[44]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn5099(m, g, 25271953, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5206(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn10723(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[44]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn5099(m, g, 25271998, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5207(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn10723(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[44]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn5099(m, g, 25271953, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, o, aj, ak, al, d, f, p, am, an, ao, ap int32
	var aq, ar, as, g, at, J, q, au, av, aw, ax, ay, h, az, aA, aB int32
	var aC, r, s, t, u, aD, aE, aF, aG, aH, aI, aJ, v, aK, K, aL int32
	var aM, c, aN, L, aO, aP, N, w, aQ, O, aR, aS, P, Q, R, aT int32
	var aU, aV, aW, aX, aY, i, aZ, a0, a1, S, a2, j, a3, T, a4, a5 int32
	var a6, a7, a8, x, a9, ba, bb, y, z, U, bc, bd, be, bf, bg, bh int32
	var bi, A, bj, bk, e, bl, k, l, bm, V, bn, bo, W, bp, n, bq int32
	var B, br, bs, X, bt, Y, Z, bu, bv, bw, bx, by, bz, C, bA, bB int32
	var bC, aa, ab, bD, D, bE, bF, bG, bH, bI, bJ, bK, bL, E, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, bX, bY, bZ, b0, ad, b1 int32
	var b2, b3, b4, b5, b6, b7, F, G, H, b8, b9, ca, cb, cc, cd, I int32
	var ce, cf, cg int32
	ae = m.G1
	if ae == 2 {
		goto f
	}
	d = l0
	f = l1
	p = l2
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	g = 0
i:
	at = m.G1
	J = 0
	if base.B2i32(at == J)|base.B2i32(g == J) != 0 {
		goto j
	}
	j = f
k:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	D = d
m:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 2) != 0 {
		goto n
	}
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	m.StepsLeft = b
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = aj
	f = ak
	p = al
	goto g
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = H
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	m.StepsLeft = b
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto i
j:
	q = 0
	au = m.G1
	if au == 2 {
		goto q
	}
	r = f
	s = p
	t = q
	u = q
r:
	aD = m.G1
	if aD == 2 {
		goto s
	}
	v = q
t:
	aK = m.G1
	K = 0
	if base.B2i32(aK == K)|base.B2i32(v == K) != 0 {
		goto u
	}
	c = u
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	w = t
x:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = m.G1
	if a2 == 1 {
		F = d
		G = f
		H = 0
		goto a
	}
	j = S
	goto k
q:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = az
	s = aC
	t = aA
	u = aB
	goto r
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	S = 0
	goto b
s:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	v = aJ
	goto t
u:
	m.StepsLeft = b - 1
	aL = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		P = t
		Q = u
		R = 0
		goto c
	}
	c = aL
	goto v
w:
	L = c + 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aO&32 != 0 {
		goto B
	}
	N = L
C:
	w = N
	goto x
B:
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aP
	goto C
y:
	m.StepsLeft = b - 1
	Fn9443(m, c, w, r, s)
	a = m.M
	b = m.StepsLeft
	O = 1
	aR = m.G1
	if aR == O {
		P = w
		Q = c
		R = O
		goto c
	}
	goto z
A:
	S = c
	goto b
l:
	T = 0
	a4 = m.G1
	if a4 == 2 {
		goto D
	}
	y = d
	z = j
	U = T
E:
	bc = m.G1
	if bc == 2 {
		goto F
	}
	A = T
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	k = z
	l = U
I:
	bm = m.G1
	V = 0
	if base.B2i32(bm == V)|base.B2i32(A == V) != 0 {
		goto J
	}
	W = k
K:
	bp = m.G1
	if bp != 0 {
		goto L
	}
	n = l + 8
M:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(A == 1) != 0 {
		goto N
	}
	X = n
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	bD = m.G1
	if bD == ab {
		F = d
		G = j
		H = ab
		goto a
	}
	D = aa
	goto m
D:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = a9
	z = bb
	U = ba
	goto E
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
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
	A = bi
	goto G
H:
	bk = m.G0
	e = bk - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	m.StepsLeft = b - 1
	bl = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	k = e + 8
	l = e
	goto I
J:
	m.StepsLeft = b - 1
	bn = Fn9649(m, k)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		Y = k
		Z = 0
		goto e
	}
	W = bn
	goto K
L:
	n = W
	goto M
N:
	B = 1
	m.StepsLeft = b - 1
	br = Fn7690(m, B, n, y)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == B {
		Y = n
		Z = B
		goto e
	}
	X = br
	goto O
P:
	m.G0 = l + 16
	aa = X
	goto d
n:
	bF = m.G1
	if bF == 2 {
		goto Q
	}
	E = D
R:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto S
	}
	ac = 0
T:
	if base.B2i32(bM == 0)|base.B2i32(ac == 0) != 0 {
		goto U
	}
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
X:
	b6 = m.G1
	if b6 == 1 {
		F = D
		G = j
		H = 2
		goto a
	}
	goto o
Q:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	E = bL
	goto R
Y:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ad
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = E
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + ad
	goto X
S:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ac = bT
	goto T
U:
	m.StepsLeft = b - 1
	Fn5297(m, E, 6, 10)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5259(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, O, P, Q, R, S, h, T, U, V, d, u, v, W, X, Y int32
	var Z, aa, ab, ac, w, ad, ae, af, ag, i, e, ah, x, y, z, f int32
	var ai, aj, ak, al, am, j, an, ao, ap, k, A, l, aq, ar, as, at int32
	var au, av, aw, n, ax, ay, B, c, C, az, D, o, p, aA, q, aB int32
	var E, aC, aD, r, aE, F, aF, G, aG, aH, H, I, aI, aJ, aK, aL int32
	var aM, aN, s, aO, aP, aQ, J, aR, K, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, t, a0, a1, a2 int32
	var L, N int64
	g = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	d = l0
	u = g
	v = g
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	w = g
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	i = u
	e = v
i:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(w == x) != 0 {
		goto j
	}
	K = e
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = T
	u = V
	v = U
	goto e
m:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = ac
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	if ae == d {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	i = ag
	e = af
	goto i
j:
	y = 12
	z = 8
	f = 0
	ai = m.G1
	if ai == 2 {
		goto n
	}
	k = i
	A = f
	l = f
o:
	aq = m.G1
	if aq == 2 {
		goto p
	}
	n = f
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	c = A
	C = f
	N = 0
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	q = l
u:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(n == E) != 0 {
		goto v
	}
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	r = q
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	F = r
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = m.G1
	if aR == 1 {
		goto m
	}
	K = J
	goto k
n:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = an
	A = ao
	l = ap
	goto o
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	J = 0
	goto b
p:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto q
r:
	ay = m.G0
	B = ay - 16
	m.G0 = B
	L = base.I64_extend_i32_u(y) * base.I64_extend_i32_u(e)
	c = B
	C = base.I32_wrap_i64(int64(uint64(L) >> 32))
	N = L
	goto s
t:
	if C == 0 {
		goto E
	}
	p = l
F:
	m.StepsLeft = b - 1
	aA = Fn5648(m)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		F = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	q = p
	goto u
E:
	D = base.I32_wrap_i64(N)
	o = D + z
	if uint32(D) <= uint32(o) {
		r = o
		goto y
	}
	p = o
	goto F
v:
	m.StepsLeft = b - 1
	Fn5649(m, k, 25172922, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		H = q
		I = 0
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = c + 16
	J = r
	goto b
B:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	G = 1
	aG = m.G1
	if aG == G {
		H = F
		I = G
		goto c
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if K != aT {
		goto G
	}
	m.StepsLeft = b - 1
	Fn12770(m, d-24)
	a = m.M
	b = m.StepsLeft
H:
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	goto H
}
func Fn5343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, K, L, N, O, q, P, Q, e, c, R, S, T, U, V int32
	var W, X, g, Y, r, Z, aa, ab, s, t, u, ac, ad, ae, af, ag int32
	var h, ah, ai, aj, d, i, v, ak, al, am, an, ao, ap, aq, j, ar int32
	var as, f, w, at, x, y, au, av, aw, ax, k, ay, z, az, aA, A int32
	var B, aB, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, C, aS, aT, n, o, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var D, E, a2, a3, a4, a5, a6, a7, a8, F, a9, ba, bb, G, bc, bd int32
	var H, be, bf, bg, bh, bi, bj, I, bk, bl, bm int32
	p = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	e = l0
	c = l1
f:
	R = m.G1
	if R == 2 {
		goto g
	}
	g = p
h:
	Y = m.G1
	if Y != 0 {
		goto i
	}
	r = base.B2i32(c == 0)
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	ab = m.G1
	s = 0
	if base.B2i32(ab == s)|base.B2i32(g == s) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = P
	c = Q
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = b
	return 0
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	g = X
	goto h
i:
	r = p
	goto j
k:
	if r != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&30 == 2 {
		goto p
	}
b:
	goto l
m:
	t = 2
	u = 0
	ac = m.G1
	if ac == t {
		goto t
	}
	d = c
	i = t
	v = u
u:
	ak = m.G1
	if ak == 2 {
		goto v
	}
	j = u
w:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto x
	}
	f = base.B2i32(d != 10)
y:
	if f != 0 {
		goto z
	}
	w = 1
A:
	if w != 0 {
		goto B
	}
C:
	aw = m.G1
	if aw == 0 {
		goto D
	}
	k = f
E:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
G:
	aA = m.G1
	if aA == 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 1 {
		H = 0
		goto a
	}
	goto n
t:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ah
	i = ai
	v = aj
	goto u
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	goto I
v:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto w
x:
	f = v
	goto y
z:
	w = ar
	goto A
B:
	at = m.G1
	x = 0
	if base.B2i32(at == x)|base.B2i32(j == x) != 0 {
		goto J
	}
K:
	av = m.G1
	if av == 0 {
		goto L
	}
	goto C
J:
	y = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, y)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		A = f
		B = y
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	ax = Fn5143(m, d)
	a = m.M
	b = m.StepsLeft
	k = ax
	goto E
F:
	m.StepsLeft = b - 1
	Fn5142(m, d, k, i)
	a = m.M
	b = m.StepsLeft
	z = 1
	az = m.G1
	if az == z {
		A = k
		B = z
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aN = m.G1
	if aN == 2 {
		goto M
	}
	n = c
	o = e
N:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto O
	}
	D = 0
P:
	if base.B2i32(aU == 0)|base.B2i32(D == 0) != 0 {
		goto Q
	}
d:
	G = 1
	bc = m.G1
	if bc == G {
		H = G
		goto a
	}
	goto r
M:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = aS
	o = aT
	goto N
R:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = E
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto d
O:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	D = a1
	goto P
Q:
	E = 0
	m.StepsLeft = b - 1
	Fn4461(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto R
	}
	goto d
s:
	m.StepsLeft = b
	return e
}
func Fn5345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, E, F, G, H, o, I, J, e, c, K, L, N, O, P int32
	var Q, R, g, S, p, T, U, V, q, r, s, W, X, Y, Z, aa int32
	var h, ab, ac, ad, d, i, t, ae, af, ag, ah, ai, aj, ak, j, al int32
	var am, f, u, an, v, w, ao, ap, aq, ar, k, as, x, at, au, y int32
	var z, av, aw, ax, ay, az, aA, l, aB, aC, aD, aE, aF, aG, A, aH int32
	var aI, B, aJ, aK, aL, aM, aN, aO, C, aP, aQ, aR int32
	n = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	e = l0
	c = l1
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	g = n
g:
	S = m.G1
	if S != 0 {
		goto h
	}
	p = base.B2i32(c == 0)
i:
	T = m.G1
	if T == 0 {
		goto j
	}
k:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(g == q) != 0 {
		goto l
	}
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = I
	c = J
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = B
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = R
	goto g
h:
	p = n
	goto i
j:
	if p != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&30 == 2 {
		goto o
	}
b:
	goto k
l:
	r = 2
	s = 0
	W = m.G1
	if W == r {
		goto s
	}
	d = c
	i = r
	t = s
t:
	ae = m.G1
	if ae == 2 {
		goto u
	}
	j = s
v:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto w
	}
	f = base.B2i32(d != 10)
x:
	if f != 0 {
		goto y
	}
	u = 1
z:
	if u != 0 {
		goto A
	}
B:
	aq = m.G1
	if aq == 0 {
		goto C
	}
	k = f
D:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
F:
	au = m.G1
	if au == 0 {
		goto G
	}
H:
	aE = m.G1
	if aE == 1 {
		B = 0
		goto a
	}
	goto m
s:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ab
	i = ac
	t = ad
	goto t
c:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	goto H
u:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = ak
	goto v
w:
	f = t
	goto x
y:
	u = al
	goto z
A:
	an = m.G1
	v = 0
	if base.B2i32(an == v)|base.B2i32(j == v) != 0 {
		goto I
	}
J:
	ap = m.G1
	if ap == 0 {
		goto K
	}
	goto B
I:
	w = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, w)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = f
		z = w
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	ar = Fn5143(m, d)
	a = m.M
	b = m.StepsLeft
	k = ar
	goto D
E:
	m.StepsLeft = b - 1
	Fn5142(m, d, k, i)
	a = m.M
	b = m.StepsLeft
	x = 1
	at = m.G1
	if at == x {
		y = k
		z = x
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4465(m, c, e)
	a = m.M
	b = m.StepsLeft
	A = 1
	aH = m.G1
	if aH == A {
		B = A
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return e
}
func Fn5443(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, B, C, D, E, F, f, G, H, I, J, d, t, u, v, K int32
	var L, N, O, P, Q, R, w, S, T, U, V, W, g, l, n, o int32
	var X, x, Y, Z, aa, ab, ac, h, ad, ae, af, ag, p, q, b, i int32
	var ah, ai, aj, ak, al, am, an, ao, y, ap, aq, r, ar, s, as, at int32
	var au, av, aw, ax, j, ay, az, aA, z, aB, A, aC, aD, aE, aF, aG int32
	var aH, aI, k, aJ, aK, aL int32
	var aM, aN, aO int64
	e = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	d = l0
	t = e
	u = e
	v = e
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	w = e
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	g = d
	l = t
	n = u
	o = v
h:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(w == x) != 0 {
		goto i
	}
	A = g
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = G
	t = J
	u = H
	v = I
	goto d
l:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = c
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = R
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	g = W
	l = V
	n = T
	o = U
	goto h
i:
	Y = m.G1
	if Y == 2 {
		goto m
	}
	p = n
	q = o
	b = l
	i = g
n:
	ah = m.G1
	ai = m.G1
	if ai == 2 {
		goto o
	}
	y = 0
p:
	if base.B2i32(ah == 0)|base.B2i32(y == 0) != 0 {
		goto q
	}
	r = i
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	A = z
	goto j
m:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = ad
	q = ae
	b = af
	i = ag
	goto n
t:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	z = 0
	goto b
o:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	y = ao
	goto p
q:
	m.StepsLeft = c - 1
	ap = Fn12574(m, p, q, b, i)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto t
	}
	r = ap
	goto r
s:
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	if s == 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	if aM != 1 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aO = *(*int64)(unsafe.Add(a, _consts[52]))
	if uint64(aN) <= uint64(aO) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
a:
	z = r
	goto b
k:
	m.StepsLeft = c
	return A
}
func Fn5447(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, y, c, k, l, n, z int32
	var A, B, C, D, E, F, o, G, H, I, J, K, g, h, i, j int32
	var L, p, N, O, P, Q, R, S, T, U, f, V, W, X int32
	d = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
	n = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = c
	h = k
	i = l
	j = n
f:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(o == p) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = v
	k = y
	l = w
	n = x
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	g = K
	h = J
	i = H
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, i, j, h)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 2
}
func Fn5449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, e, u, v, w, j, k, l, x, y, z int32
	var A, B, C, D, n, E, F, f, G, H, I, g, d, h, J, o int32
	var K, L, N, O, P, Q, R, S, i, T, U, V int32
	c = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	j = c
	k = c
	l = c
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	n = c
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	g = j
	d = k
	h = l
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(n == o) != 0 {
		goto g
	}
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = w
	k = u
	l = v
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	n = D
	goto d
e:
	F = m.G0
	f = F - 16
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	g = H
	d = f
	h = G
	goto f
g:
	m.StepsLeft = b - 1
	Fn5239(m, g, h, 25209015, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	goto h
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn5458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, L, N, O, P, f, Q, R, S, T, c, k, l, u, U int32
	var V, W, X, Y, Z, aa, n, ab, ac, g, ad, h, ae, v, i, af int32
	var o, d, w, x, y, z, p, A, B, C, q, D, E, ag, e, F int32
	var r, ah, G, ai, aj, s, ak, al, H, am, I, J, an, ao, ap, aq int32
	var ar, as, j, at, au, av int32
	_ = al
	t = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	u = t
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	n = t
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	r = u
j:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
		goto k
	}
	s = c
l:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Q
	k = T
	l = R
	u = S
	goto f
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = b
	return
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = aa
	goto h
i:
	if c&3 == 0 {
		d = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 0 {
		goto n
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ad == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 0 {
		e = h
		goto b
	}
	v = 3
	i = c + v
	if i&v == 0 {
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		e = i
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		e = o
		goto b
	}
	d = o
a:
	w = d - 5
	x = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto o
	}
	C = z
	q = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ag != 0 {
		C = E
		q = q + D
		goto p
	}
	e = E
b:
	F = e - c
q:
	r = F
	goto j
n:
	F = 0
	goto q
k:
	m.StepsLeft = b - 1
	ai = Fn9601(m, c, r, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		I = c
		J = 0
		goto d
	}
	s = ai
	goto l
m:
	m.StepsLeft = b - 1
	al = Fn4046(m, k, s)
	a = m.M
	b = m.StepsLeft
	H = 1
	am = m.G1
	if am == H {
		I = s
		J = H
		goto d
	}
	goto c
	goto c
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, z, f, g, h, d int32
	var k, A, B, C, D, E, F, G, l, H, I, n, i, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, e, U, V, W int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	d = l3
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = k
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	p = f
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = v
	g = w
	h = x
	d = y
	k = z
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 20
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	if d == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+68)))
	n = I & 16777215
l:
	i = base.B2i32(2 < uint32(n))
	goto f
k:
	n = 0
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn5493(m, f, g, h, i, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn5510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, f, x, y, z, j, d, k, A, B, C int32
	var D, E, F, G, l, H, I, n, c, e, J, o, K, L, p, N int32
	var q, r, g, O, P, Q, R, S, T, h, U, V, W int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	j = l0
	d = l1
	k = i
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = i
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = j
	e = k
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	p = d
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = x
	d = y
	k = z
	goto c
k:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto e
f:
	I = m.G0
	n = I - 144
	m.G0 = n
	c = n
	e = 2
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn5467(m, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto k
	}
	p = K
	goto i
j:
	if p < 0 {
		g = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&4 == 0 {
		g = e
		goto a
	}
	r = 1
	g = q<<(uint(r)%32)&1022 | r
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return g
}
func Fn5513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, f, x, y, z, j, d, k, A, B, C int32
	var D, E, F, G, l, H, I, n, c, e, J, o, K, L, p, N int32
	var q, r, g, O, P, Q, R, S, T, h, U, V, W int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	j = l0
	d = l1
	k = i
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = i
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = j
	e = k
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	p = d
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = x
	d = y
	k = z
	goto c
k:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto e
f:
	I = m.G0
	n = I - 144
	m.G0 = n
	c = n
	e = 2
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn5467(m, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto k
	}
	p = K
	goto i
j:
	if p < 0 {
		g = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&2 == 0 {
		g = e
		goto a
	}
	r = 1
	g = q<<(uint(r)%32)&1022 | r
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return g
}
func Fn5520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, t, u, v, e, w, x, y, i, d, j, z, A, B int32
	var C, D, E, F, k, G, H, l, c, f, I, n, J, K, o, L int32
	var N, O, p, q, P, Q, R, S, T, U, g, V, W, X int32
	h = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	i = l0
	d = l1
	j = h
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	k = h
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	c = i
	f = j
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = w
	d = x
	j = y
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	H = m.G0
	l = H - 144
	m.G0 = l
	c = l
	f = 0
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn5467(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	if 0 <= o {
		goto k
	}
	q = f
l:
	m.G0 = c + 144
	m.StepsLeft = b
	return q
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	if N == O {
		goto m
	}
	p = 0
n:
	q = p
	goto l
m:
	p = 6
	goto n
}
func Fn5564(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, p, R, g, S, T, U, V, W, X, Y, i int32
	var Z, q, aa, ab, r, s, j, ac, t, ad, ae, af, ag, ah, k, ai int32
	var u, aj, ak, al, am, an, ao, ap, v, aq, w, ar, h, as, x, y int32
	var at, au, c, av, z, A, B, aw, C, ax, ay, az, aA, aB, aC, aD int32
	var l, aE, aF, aG, n, D, aH, E, aI, F, G, aJ, aK, aL, aM, aN int32
	var aO, H, aP, aQ, aR int32
	var aS, o, aT, f, aU, aV, e, I, J, d, K int64
	L = m.G1
	if L == 2 {
		goto c
	}
	g = l0
	o = 0
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	i = 0
f:
	Z = m.G1
	q = 0
	if base.B2i32(Z == q)|base.B2i32(i == q) != 0 {
		goto g
	}
	f = o
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	j = g
j:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	E = j
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int64)(unsafe.Add(a, uint32(p)+4))
	g = R
	o = aS
	goto d
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = K
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	i = Y
	goto f
g:
	m.StepsLeft = b - 1
	aT = Fn5470(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		F = g
		K = o
		G = 0
		goto b
	}
	f = aT
	goto h
i:
	r = base.B2i32(2147483647 < uint64(f+1073741824))
	if r != 0 {
		j = r
		goto j
	}
	s = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(f)<<(uint(s)%32) | s
k:
	t = 0
	ad = m.G1
	if ad == 2 {
		goto n
	}
	e = f
	u = t
	I = 0
o:
	aj = m.G1
	if aj == 2 {
		goto p
	}
	v = t
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	h = u
	d = I
s:
	as = m.G1
	x = 0
	if base.B2i32(as == x)|base.B2i32(v == x) != 0 {
		goto t
	}
	c = h
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = 1
	aH = m.G1
	if aH == D {
		F = j
		K = f
		G = D
		goto b
	}
	E = n
	goto l
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	aU = *(*int64)(unsafe.Add(a, uint32(k)))
	aV = *(*int64)(unsafe.Add(a, uint32(k)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = aU
	u = ai
	I = aV
	goto o
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = d
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	n = 0
	goto a
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto q
r:
	if !(uint64(e+1073741824) <= 2147483647) {
		J = e >> 63
		ar = *(*int32)(unsafe.Add(a, _consts[53]))
		h = ar
		d = J ^ e - J
		goto s
	}
	w = 1
	n = base.I32_wrap_i64(e)<<(uint(w)%32) | w
	goto a
t:
	y = 1
	m.StepsLeft = b - 1
	at = Fn4236(m, h, 2, y)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == y {
		goto w
	}
	c = at
	goto u
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&16384 != 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = d
	if 4294967296 <= uint64(d) {
		goto y
	}
	C = base.B2i32(base.I32_wrap_i64(d) != 0)
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = C
A:
	if e < 0 {
		goto B
	}
C:
	n = c
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = d
	if base.I32_wrap_i64(d) != 0 {
		goto D
	}
	A = 0
E:
	if 4294967296 <= uint64(d) {
		goto F
	}
	B = A
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = z&-16744449 | B
	goto A
D:
	A = 32768
	goto E
F:
	B = 65536
	goto G
y:
	C = 2
	goto z
B:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax & -8193
	goto C
m:
	m.StepsLeft = b
	return E
}
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, v, w, x, e, y, z, A, B, i, c, d, l, C int32
	var D, E, F, G, H, I, n, J, K, o, p, f, j, q, L, N int32
	var g, O, r, P, Q, s, R, S, T, U, V, W, h, X, Y, Z int32
	k = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	i = l0
	c = l1
	d = l2
	l = k
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	n = k
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	o = d
	p = l
g:
	f = c
	j = o
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = m.G1
	if L == 0 {
		goto i
	}
	g = q
j:
	O = m.G1
	r = 0
	if base.B2i32(O == r)|base.B2i32(n == r) != 0 {
		goto k
	}
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 16
	x = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = y
	c = z
	d = A
	l = B
	goto c
n:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto e
f:
	K = base.B2i32(uint32(d) <= uint32(c))
	if uint32(d) <= uint32(c) {
		goto a
	}
	o = (d - c) >> 2
	p = K
	goto g
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	g = N
	goto j
k:
	m.StepsLeft = b - 1
	Fn5736(m, i, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto n
	}
	goto l
m:
	s = j - 1
	if s != 0 {
		f = f + 4
		j = s
		q = g
		goto h
	}
	goto a
	goto a
}
func Fn5805(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, g int32
	var L, N, O, n, o, P, Q, R, S, T, d, U, V, W, X, e int32
	var h, i, j, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag, ah, r int32
	var ai, aj, ak, al, am, an, ao, f, ap, aq, ar, s, as, k, at, au int32
	var l, av, t, aw, ax, u, v, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	g = 0
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	k = c
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
	m.StepsLeft = b
	return
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	goto g
h:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if N == 0 {
		goto a
	}
	goto i
j:
	o = 0
	P = m.G1
	if P == 2 {
		goto q
	}
	e = c
	h = 2853
	i = 2854
	j = o
r:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto s
	}
	p = o
t:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto u
	}
	r = e
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G1
	if as == 1 {
		u = c
		v = 0
		goto b
	}
	k = s
	goto k
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	h = V
	i = W
	j = X
	goto r
x:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	s = 0
	goto c
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto t
u:
	q = 1
	m.StepsLeft = b - 1
	ag = Fn9484(m, e, h, i, j, q)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		goto x
	}
	r = ag
	goto v
w:
	s = r
	goto c
l:
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	l = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn5099(m, l, 25232041, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		u = l
		v = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5810(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, g int32
	var L, N, O, n, o, P, Q, R, S, T, d, U, V, W, X, e int32
	var h, i, j, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag, ah, r int32
	var ai, aj, ak, al, am, an, ao, f, ap, aq, ar, s, as, k, at, au int32
	var l, av, t, aw, ax, u, v, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	g = 0
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	k = c
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
	m.StepsLeft = b
	return
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	goto g
h:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if N == 0 {
		goto a
	}
	goto i
j:
	o = 0
	P = m.G1
	if P == 2 {
		goto q
	}
	e = c
	h = 2855
	i = 2856
	j = o
r:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto s
	}
	p = o
t:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto u
	}
	r = e
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G1
	if as == 1 {
		u = c
		v = 0
		goto b
	}
	k = s
	goto k
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	h = V
	i = W
	j = X
	goto r
x:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	s = 0
	goto c
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto t
u:
	q = 1
	m.StepsLeft = b - 1
	ag = Fn9484(m, e, h, i, j, q)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		goto x
	}
	r = ag
	goto v
w:
	s = r
	goto c
l:
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	l = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn5099(m, l, 25232041, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		u = l
		v = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5850(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, h, z, A, c, i, B, C, D, E, F int32
	var G, H, j, I, J, k, d, l, K, L, n, N, O, P, Q, R int32
	var o, S, T, g, e, U, V, W, X, Y, Z, aa, p, ab, ac, q int32
	var ad, r, ae, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, t, az, aA, aB int32
	f = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	i = f
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	j = f
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	d = i
	l = f
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(j == n) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = z
	i = A
	goto b
n:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	j = H
	goto d
e:
	J = m.G0
	k = J - 16
	m.G0 = k
	d = k
	l = base.B2i32(uint32(c) < 12)
	goto f
g:
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto h
i:
	N = m.G1
	if N == 2 {
		goto o
	}
	g = 25361144
	e = d
p:
	U = m.G1
	if U == 2 {
		goto q
	}
	p = 0
r:
	ab = m.G1
	if ab == 0 {
		goto s
	}
t:
	ad = m.G1
	r = 0
	if base.B2i32(ad == r)|base.B2i32(p == r) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto j
o:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = S
	e = T
	goto p
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	goto x
q:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	p = aa
	goto r
s:
	ac = m.G0
	q = ac - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	goto t
u:
	m.StepsLeft = b - 1
	Fn5127(m, g, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[54])))
	m.G0 = d + 16
	m.StepsLeft = b
	return as
}
func Fn6027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, y, aj, ak, s, i, al, am, an, ao, ap, aq int32
	var ar, z, as, j, A, B, C, k, at, D, l, au, av, aw, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, e, n, o, E, F, G, aF, aG, aH int32
	var aI, aJ, aK, aL, t, aM, aN, p, H, I, aO, aP, aQ, q, h, u int32
	var aR, J, K, aS, aT, c, aU, aV, L, f, v, r, w, aW, N, O int32
	var P, Q, aX, R, S, T, U, V, aY, W, aZ, a0, X, Y, Z, aa int32
	var ab, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, ac, ba, x, bb, bc int32
	var bd, be, bf, bg, bh, ad, bi, bj, bk int32
	ae = m.G1
	if ae == 2 {
		goto e
	}
	s = l0
	i = l1
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	z = 0
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	k = i
j:
	at = m.G1
	D = 0
	if base.B2i32(at == D)|base.B2i32(z == D) != 0 {
		goto k
	}
	x = k
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = aj
	i = ak
	goto f
n:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto h
i:
	if i&1 == 0 {
		goto a
	}
	j = i >> 1
	if 4 < j {
		goto a
	}
	if j <= 2 {
		goto a
	}
	A = 0
	if A < j {
		goto o
	}
	B = A
p:
	C = B<<3 + 20
q:
	k = C
	goto j
a:
	C = 40
	goto q
o:
	B = j
	goto p
k:
	l = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	e = s
	n = 8
	o = k
	E = l
	F = l
	G = l
s:
	aF = m.G1
	if aF == 2 {
		goto t
	}
	t = l
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	q = E
	h = F
	u = G
w:
	aR = m.G1
	J = 0
	if base.B2i32(aR == J)|base.B2i32(t == J) != 0 {
		goto x
	}
	c = o
y:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if c&3 != 0 {
		v = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		v = f
		goto b
	}
	if f&127002 == 53274 {
		v = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	O = f
	P = L
	Q = h
A:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	R = O
	S = P
	T = Q
	U = base.B2i32(aX&64 == 0)
B:
	if U != 0 {
		goto C
	}
	V = 1
D:
	if V != 0 {
		goto E
	}
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		goto n
	}
	x = ac
	goto l
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = az
	n = aE
	o = aA
	E = aB
	F = aC
	G = aD
	goto s
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 24
	ac = 0
	goto c
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto u
v:
	aN = m.G0
	p = aN - 16
	m.G0 = p
	m.StepsLeft = b - 1
	H = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	I = 12
	aO = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+I)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	q = p
	h = aQ
	u = p + I
	goto w
x:
	K = 1
	m.StepsLeft = b - 1
	aS = Fn5662(m, h, e, n, K, o, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == K {
		X = e
		Y = n
		Z = o
		aa = h
		ab = 0
		goto d
	}
	c = aS
	goto y
z:
	R = e
	S = n
	T = h
	U = e
	goto B
b:
	r = int32(uint32(L-12) >> 2)
	w = 127
	aW = base.B2i32(uint32(r) < uint32(w))
	if uint32(r) < uint32(w) {
		goto H
	}
	N = w
I:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = N<<19 | 1610612736
	O = v
	P = r
	Q = aW
	goto A
H:
	N = r
	goto I
C:
	V = aU
	goto D
E:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(t == 1) != 0 {
		goto J
	}
K:
	goto F
J:
	m.StepsLeft = b - 1
	Fn5663(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aZ = m.G1
	if aZ == W {
		X = R
		Y = S
		Z = c
		aa = T
		ab = W
		goto d
	}
	goto K
G:
	m.G0 = q + 16
	ac = c
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(x+12))) = 2
	m.StepsLeft = b
	return x
}
func Fn6046(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, d, u, v, w, x, c, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, n, h, i, H, o, I, J int32
	var K, L, N, O, P, Q, R, S, e, T, U, V int32
	_ = I
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(l == o) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = u
	g = v
	j = x
	k = w
	goto b
k:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&16777216 != 0 {
		goto l
	}
	n = 27761712
m:
	h = c + 16
	i = n
	goto f
l:
	n = 27761600
	goto m
g:
	m.StepsLeft = b - 1
	I = Fn9448(m, h, i, g)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L | 32768
	goto j
}
func Fn6053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, v, c, w, x, y, z, h, d, k, l, A int32
	var B, C, D, E, F, G, n, H, I, i, j, e, J, o, K, L int32
	var p, N, O, q, P, Q, R, S, T, U, f, V, W, X int32
	g = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	h = l0
	d = l1
	k = g
	l = g
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = g
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	j = k
	e = l
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = w
	d = x
	k = z
	l = y
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
e:
	I = m.G0
	i = I - 16
	m.G0 = i
	j = i + 12
	e = i
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn6050(m, h, d, j)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	if p != 0 {
		goto k
	}
	q = 2
l:
	m.StepsLeft = b
	return q
k:
	q = O
	goto l
}
func Fn6113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, C, D, E, F, j, G, H, c, k, I, J, K, L, N int32
	var O, P, g, Q, l, R, n, d, S, o, p, T, U, V, W, X int32
	var q, Y, Z, e, r, aa, ab, ac, ad, ae, af, ag, s, ah, ai, h int32
	var aj, t, ak, al, u, am, an, ao, ap, aq, ar, as, v, at, au, av int32
	var w, aw, f, ax, x, ay, az, y, z, aA, aB, aC, aD, aE, aF, A int32
	var aG, aH, aI int32
	i = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	k = i
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	g = i
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	d = k
h:
	S = m.G1
	o = 0
	if base.B2i32(S == o)|base.B2i32(g == o) != 0 {
		goto i
	}
	f = d
j:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 8
	F = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = G
	k = H
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = z
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	m.StepsLeft = b
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	g = P
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&32768 == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+28)))
	n = R
o:
	d = n
	goto h
n:
	n = int32(uint32(l)>>16) & 15
	goto o
i:
	p = 0
	T = m.G1
	if T == 2 {
		goto p
	}
	e = d
	r = p
q:
	aa = m.G1
	if aa == 2 {
		goto r
	}
	s = p
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	h = r
u:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(s == t) != 0 {
		goto v
	}
	u = e
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = m.G1
	if aw == 1 {
		y = d
		z = 0
		goto a
	}
	f = w
	goto j
p:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = Y
	r = Z
	goto q
y:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	w = 0
	goto b
r:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, _consts[28]))
	h = ai
	goto u
v:
	m.StepsLeft = b - 1
	ak = Fn4026(m, h, e)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto y
	}
	u = ak
	goto w
x:
	w = u
	goto b
k:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3065, f)
	a = m.M
	b = m.StepsLeft
	x = 1
	ay = m.G1
	if ay == x {
		y = f
		z = x
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return f
}
func Fn6225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, f, u, v, w, c, g, j, x, y, z int32
	var A, B, C, D, k, E, F, d, e, G, l, H, I, n, J, o int32
	var K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	g = l2
	j = i
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = i
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	e = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = c
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = u
	g = v
	j = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	e = d
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn11116(m, 2, e)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto h
i:
	if n&-3 != 0 {
		goto k
	}
	o = 0
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 6
	o = 1
	goto l
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, h, F, G, H, c, i, j, I, J, K, L int32
	var N, O, P, k, Q, n, o, R, S, T, U, V, p, W, X, d int32
	var q, Y, Z, aa, ab, ac, ad, ae, r, af, ag, e, f, ah, s, ai int32
	var aj, t, ak, al, am, an, ao, ap, aq, u, ar, as, at, v, au, g int32
	var av, aw, w, ax, x, ay, y, z, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	i = l1
	j = l2
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	k = 0
f:
	Q = m.G1
	n = 0
	if base.B2i32(Q == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	g = c
h:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto i
	}
	x = g
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = F
	i = G
	j = H
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	k = P
	goto f
g:
	o = 0
	R = m.G1
	if R == 2 {
		goto l
	}
	d = i
	q = o
m:
	Y = m.G1
	if Y == 2 {
		goto n
	}
	r = o
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	f = q
q:
	ah = m.G1
	s = 0
	if base.B2i32(ah == s)|base.B2i32(r == s) != 0 {
		goto r
	}
	t = d
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	au = m.G1
	if au == 1 {
		y = c
		z = 0
		goto a
	}
	g = v
	goto h
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = W
	q = X
	goto m
u:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	v = 0
	goto b
n:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto o
p:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	f = e
	goto q
r:
	m.StepsLeft = b - 1
	ai = Fn4028(m, 2, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	t = ai
	goto s
t:
	m.G0 = f + 16
	v = t
	goto b
i:
	m.StepsLeft = b - 1
	aw = Fn11114(m, g)
	a = m.M
	b = m.StepsLeft
	w = 1
	ax = m.G1
	if ax == w {
		y = g
		z = w
		goto a
	}
	x = aw
	goto j
k:
	if x&-3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 6
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, f, w, x, y, c, g, l, z, A, B int32
	var C, D, E, F, h, G, H, d, e, I, n, J, K, i, L, N int32
	var o, O, P, p, q, Q, R, S, T, U, V, j, W, X, Y int32
	_ = N
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	c = l0
	g = l2
	l = k
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	h = k
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	e = l
g:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(h == n) != 0 {
		goto h
	}
	i = c
i:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(h == 1) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = w
	g = x
	l = y
	goto c
a:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	h = F
	goto e
f:
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	e = d
	goto g
h:
	m.StepsLeft = b - 1
	J = Fn11116(m, 2, e)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		p = c
		q = 0
		goto a
	}
	i = J
	goto i
j:
	m.StepsLeft = b - 1
	N = Fn6077(m, g, i)
	a = m.M
	b = m.StepsLeft
	o = 1
	O = m.G1
	if O == o {
		p = i
		q = o
		goto a
	}
	goto k
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return 0
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, c, A, B, C, D, f, g, h, d, E, F int32
	var G, H, I, J, K, i, L, k, N, l, n, O, P, Q, R, S int32
	var T, U, o, V, W, X, Y, Z, aa, ab, p, ac, ad, j, ae, q int32
	var r, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap, aq, ar, as int32
	var at, t, au, av, u, aw, ax, ay, az, aA, aB, e, aC, aD, aE int32
	v = m.G1
	if v == 2 {
		goto b
	}
	f = l0
	g = l1
	h = l2
	d = l3
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	i = 0
e:
	L = m.G1
	if d != 0 {
		goto f
	}
	k = 1
g:
	if k != 0 {
		goto h
	}
i:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = A
	g = B
	h = C
	d = D
	goto c
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = u
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
	goto e
f:
	k = L
	goto g
h:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(i == l) != 0 {
		goto m
	}
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	goto i
m:
	n = 0
	O = m.G1
	if O == 2 {
		goto p
	}
	o = n
q:
	V = m.G1
	if V == 2 {
		goto r
	}
	p = n
s:
	ac = m.G1
	if ac == 0 {
		goto t
	}
	j = o
u:
	ae = m.G1
	q = 0
	if base.B2i32(ae == q)|base.B2i32(p == q) != 0 {
		goto v
	}
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 1 {
		u = 0
		goto a
	}
	goto n
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = U
	goto q
z:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + s
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + s
	goto y
r:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	j = ad
	goto u
v:
	r = 0
	m.StepsLeft = b - 1
	Fn5099(m, j, 25231878, r)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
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
j:
	m.StepsLeft = b - 1
	Fn6251(m, f, g, h, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	au = m.G1
	if au == t {
		u = t
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return 0
}
func Fn6259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ab, ac, ad, ae, af, k, ag, ah, ai, aj, s, t, u, v, ak int32
	var al, am, an, ao, ap, aq, ar, B, i, as, at, au, av, aw, e, ax int32
	var ay, az, aA, aB, aC, f, l, n, C, D, E, aD, aE, aF, aG, aH int32
	var aI, aJ, w, aK, aL, o, F, G, aM, aN, aO, p, j, x, aP, H int32
	var I, aQ, aR, c, aS, aT, J, g, y, q, z, aU, K, L, N, O int32
	var aV, P, Q, R, S, T, aW, U, aX, aY, V, W, X, Y, Z, aZ int32
	var a0, a1, a2, a3, a4, h, a5, a6, a7, aa, a8, d, a9, ba, bb, bc int32
	var bd, be, bf, bg, r, bh, bi, bj int32
	A = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	s = l0
	t = l1
	u = l2
	v = A
e:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto f
	}
	B = A
g:
	if base.B2i32(ak == 0)|base.B2i32(B == 0) != 0 {
		goto h
	}
	d = v
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = ag
	t = ah
	u = ai
	v = aj
	goto e
k:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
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
	B = ar
	goto g
h:
	i = 0
	as = m.G1
	if as == 2 {
		goto l
	}
	f = i
	l = 20506
	n = 16
	C = i
	D = i
	E = i
m:
	aD = m.G1
	if aD == 2 {
		goto n
	}
	w = i
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	p = C
	j = D
	x = E
q:
	aP = m.G1
	H = 0
	if base.B2i32(aP == H)|base.B2i32(w == H) != 0 {
		goto r
	}
	c = n
s:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c&3 != 0 {
		y = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&31 != 26 {
		y = g
		goto a
	}
	if g&127002 == 53274 {
		y = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g & -131078
	L = g
	N = J
	O = j
u:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	P = L
	Q = N
	R = O
	S = base.B2i32(aV&64 == 0)
v:
	if S != 0 {
		goto w
	}
	T = 1
x:
	if T != 0 {
		goto y
	}
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		goto k
	}
	d = aa
	goto i
l:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ax
	l = aC
	n = ay
	C = az
	D = aA
	E = aB
	goto m
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	aa = 0
	goto b
n:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto o
p:
	aL = m.G0
	o = aL - 16
	m.G0 = o
	m.StepsLeft = b - 1
	F = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	G = 12
	aM = *(*int32)(unsafe.Add(a, uint32(F+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+G)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	p = o
	j = aO
	x = o + G
	goto q
r:
	I = 1
	m.StepsLeft = b - 1
	aQ = Fn5662(m, j, f, l, I, n, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == I {
		V = f
		W = l
		X = n
		Y = j
		Z = 0
		goto c
	}
	c = aQ
	goto s
t:
	P = f
	Q = l
	R = j
	S = f
	goto v
a:
	q = int32(uint32(J-12) >> 2)
	z = 127
	aU = base.B2i32(uint32(q) < uint32(z))
	if uint32(q) < uint32(z) {
		goto B
	}
	K = z
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = K<<19 | 1610612736
	L = y
	N = q
	O = aU
	goto u
B:
	K = q
	goto C
w:
	T = aS
	goto x
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(w == 1) != 0 {
		goto D
	}
E:
	goto z
D:
	m.StepsLeft = b - 1
	Fn5663(m, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aX = m.G1
	if aX == U {
		V = P
		W = Q
		X = c
		Y = R
		Z = U
		goto c
	}
	goto E
A:
	m.G0 = p + 16
	aa = c
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = u
	*(*int32)(unsafe.Add(a, uint32(d+8))) = t
	*(*int32)(unsafe.Add(a, uint32(d+4))) = s
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ba | 262144
	m.StepsLeft = b
	return d
}
func Fn6331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var d, D, e, E, F, h, i, j, f, G, k, H, I, J, l, K int32
	var L, n, N, O, P, Q, R, o, S, T, U, V, W int32
	g = 0
	p = m.G1
	if p == 2 {
		goto c
	}
	c = l0
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	d = g
f:
	D = m.G1
	if D != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	E = m.G1
	F = m.G1
	if F != 0 {
		goto i
	}
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&2048 != 0 {
		goto a
	}
	i = base.B2i32(h&16415 != 16389)
j:
	if i != 0 {
		goto k
	}
	j = 1
l:
	f = 0
	G = m.G1
	if base.B2i32(G == f)|base.B2i32(d == f) != 0 {
		goto m
	}
	k = f
n:
	if k != 0 {
		goto o
	}
p:
	I = m.G1
	if I == 0 {
		goto q
	}
a:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	L = m.G1
	if L == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto d
b:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = R + o
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + o
	m.StepsLeft = b
	return 0
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = C
	goto f
g:
	e = g
	goto h
i:
	i = e
	goto j
k:
	j = E
	goto l
m:
	k = j
	goto n
o:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		n = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	l = 1
	K = m.G1
	if K == l {
		n = l
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, c, G, H, I, J, k, l, s, t, K int32
	var L, N, O, P, Q, R, u, S, T, d, U, e, n, o, V, v int32
	var W, X, Y, Z, aa, f, ab, ac, ad, ae, g, p, q, r, af, ag int32
	var ah, ai, aj, ak, al, am, w, x, an, ao, y, ap, aq, ar, as, at int32
	var au, av, h, aw, ax, ay, z, az, A, aA, aB, aC, aD, aE, aF, aG int32
	var i, aH, aI, aJ int32
	j = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	k = l0
	l = l1
	s = j
	t = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	u = j
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	e = l
	n = s
	o = t
g:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(u == v) != 0 {
		goto h
	}
	A = e
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = G
	l = H
	s = J
	t = I
	goto c
k:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = R
	goto e
f:
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	U = *(*int32)(unsafe.Add(a, _consts[56]))
	e = U
	n = d + 12
	o = d
	goto g
h:
	W = m.G1
	if W == 2 {
		goto l
	}
	g = k
	p = e
	q = 1
	r = n
m:
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto n
	}
	w = 0
o:
	if base.B2i32(af == 0)|base.B2i32(w == 0) != 0 {
		goto p
	}
	y = g
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto k
	}
	A = z
	goto i
l:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ab
	p = ac
	q = ad
	r = ae
	goto m
s:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	z = 0
	goto a
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = am
	goto o
p:
	x = 1
	m.StepsLeft = b - 1
	an = Fn10948(m, g, p, q, r, x)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == x {
		goto s
	}
	y = an
	goto q
r:
	z = y
	goto a
j:
	m.G0 = o + 16
	m.StepsLeft = b
	return A
}
func Fn6353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, c, D, E, F, G, d, j, s, t, H int32
	var I, J, K, L, N, O, u, P, Q, e, R, k, l, n, S, v int32
	var T, U, V, W, X, f, Y, Z, aa, ab, o, p, q, r, ac, ad int32
	var ae, af, ag, ah, ai, aj, w, x, ak, al, am, an, ao, ap, aq, ar int32
	var as, g, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF int32
	var aG int32
	_ = ak
	i = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	d = l0
	j = l1
	s = i
	t = i
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	u = i
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	k = j
	l = s
	n = t
g:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(u == v) != 0 {
		goto h
	}
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = D
	j = E
	s = G
	t = F
	goto c
k:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = O
	goto e
f:
	Q = m.G0
	e = Q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	R = *(*int32)(unsafe.Add(a, _consts[56]))
	k = R
	l = e + 12
	n = e
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = d
	p = k
	q = 1
	r = l
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	w = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(w == 0) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = Y
	p = Z
	q = aa
	r = ab
	goto m
r:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = aj
	goto o
p:
	x = 1
	m.StepsLeft = b - 1
	ak = Fn10948(m, o, p, q, r, x)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == x {
		goto r
	}
	goto q
j:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
}
func Fn6387(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, g int32
	var C, d, e, h, i, D, E, j, F, f, G, k, l, H, I, J int32
	var K, L, N, O, n, P, Q, R, S, T int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	g = 0
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	f = c
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(g == k) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = u
	goto c
k:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + n
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + n
	m.StepsLeft = b
	return 0
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if d == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[16]))
		f = F
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if e == 0 {
		goto a
	}
	if c == e {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if h == 0 {
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if i <= D {
		j = i
		goto l
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = E >> 31 & 6
l:
	m.StepsLeft = b
	return j
h:
	l = 0
	m.StepsLeft = b - 1
	Fn5099(m, f, 25238697, l)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, f, o, g, h, I, p, q, J, K int32
	var i, L, N, O, P, Q, R, S, j, T, U, V int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = k
	h = l
f:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	i = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = w
	k = y
	l = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	f = H - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	g = o
	h = f
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	J = Fn5661(m, g, c, 11, 1610612736, q, 16)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	i = J
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return i
}
func Fn6567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, e, u, v, w, f, c, j, x, y, z int32
	var A, B, C, D, k, E, d, F, G, l, H, I, n, g, J, o int32
	var K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	c = l1
	j = i
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = i
d:
	E = m.G1
	if E != 0 {
		goto e
	}
	d = base.B2i32(c&1 == 0)
f:
	F = m.G1
	if d|F != 0 {
		goto g
	}
	g = c >> 1
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = u
	c = v
	j = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	d = j
	goto f
g:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto k
	}
	n = d
l:
	g = n
	goto h
k:
	m.StepsLeft = b - 1
	H = Fn7484(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto l
i:
	o = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = g
	*(*int32)(unsafe.Add(a, uint32(o+8))) = g
	m.StepsLeft = b
	return c
}
func Fn6594(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, y, c, k, l, n, z int32
	var A, B, C, D, E, F, o, G, H, I, J, K, g, h, i, j int32
	var L, p, N, O, P, Q, R, S, T, U, f, V, W, X int32
	d = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
	n = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = c
	h = k
	i = l
	j = n
f:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(o == p) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = v
	k = y
	l = w
	n = x
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = K
	h = J
	i = H
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	Fn6438(m, i, j, h, g)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 2
}
func Fn6656(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, g, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	h = l0
	i = q
c:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(J == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	f = i
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = H
	i = I
	goto c
i:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = R
	goto e
f:
	j = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	k = h
	l = 20
	e = 27762560
	t = j
	u = j
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = j
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	o = t
	p = u
o:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = e
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto i
	}
	f = z
	goto g
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = X
	l = Y
	e = Z
	t = ab
	u = aa
	goto k
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	z = 0
	goto a
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = ai
	goto m
n:
	ak = m.G0
	n = ak - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn5676(m, o, k, l, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aD&1 == 0 {
		goto t
	}
	g = A
u:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 8589934592
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aE
	goto u
}
func Fn6707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, v, w, x, c, y, z, A, B, d, g, e, l, C int32
	var D, E, F, G, H, I, n, J, K, L, o, N, p, h, q, O int32
	var P, i, j, Q, r, R, S, s, T, U, V, W, X, Y, Z, f int32
	var aa, ab, ac int32
	k = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
	l = k
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = k
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	i = e
	j = l
f:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(n == r) != 0 {
		goto g
	}
	s = d
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 16
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = y
	g = z
	e = A
	l = B
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = b
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, _consts[57]))
	L = *(*int32)(unsafe.Add(a, _consts[58]))
	if L == e {
		goto k
	}
	o = e
l:
	N = m.G0
	p = 16
	h = N - p
	m.G0 = h
	m.StepsLeft = b - 1
	q = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	m.StepsLeft = b - 1
	P = Fn10861(m, O)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + p
	i = o
	j = base.B2i32(P != 0)
	goto f
k:
	o = K
	goto l
g:
	m.StepsLeft = b - 1
	R = Fn7689(m, d, g, i, j)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	s = R
	goto h
i:
	m.StepsLeft = b
	return s
}
func Fn7054(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, as, at, au, av, aw, N, ax, ay, e, O, az, aA, aB, aC, aD int32
	var aE, aF, h, aG, aH, i, aI, P, aJ, aK, aL, j, aM, n, aN, aO int32
	var aP, aQ, aR, o, aS, aT, aU, k, Q, R, aV, aW, aX, aY, aZ, a0 int32
	var a1, S, a2, a3, T, p, c, a4, q, U, r, V, W, a5, f, X int32
	var a6, s, t, a7, a8, u, Y, Z, a9, aa, ab, ba, v, bb, ac, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, w, bl, bm, bn, ad, bo, bp, bq int32
	var x, br, y, bs, bt, bu, bv, bw, z, bx, by, bz, l, ae, af, bA int32
	var bB, bC, bD, bE, bF, bG, ag, bH, bI, ah, A, d, bJ, B, ai, C int32
	var aj, ak, bK, g, al, bL, D, E, bM, bN, F, am, an, bO, ao, ap int32
	var bP, G, bQ, aq, bR, bS, bT, bU, bV, bW, bX, bY, bZ, H, b0, b1 int32
	var b2, b3, I, J, K, b4, b5, b6, b7, b8, b9, ar, ca, cb, cc int32
	_, _ = bc, bR
	L = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	e = l0
	O = L
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	h = L
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	i = O
m:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto n
	}
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	j = i
q:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	x = e
u:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = ax
	O = ay
	goto i
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = K
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = J
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	m.StepsLeft = b
	return
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto k
l:
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	i = aH
	goto m
n:
	m.StepsLeft = b - 1
	Fn5732(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = e
		J = i
		K = 0
		goto a
	}
	goto o
p:
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	j = aL
	goto q
r:
	n = 0
	aN = m.G1
	if aN == 2 {
		goto x
	}
	k = j
	Q = n
	R = n
y:
	aV = m.G1
	if aV == 2 {
		goto z
	}
	S = n
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	p = Q
	c = R
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	v = p
E:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(S == ac) != 0 {
		goto F
	}
b:
	be = m.G1
	if be == 0 {
		goto G
	}
c:
	ad = 1
	bo = m.G1
	if bo == ad {
		I = e
		J = j
		K = ad
		goto a
	}
	goto s
x:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aS
	Q = aU
	R = aT
	goto y
H:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	goto c
z:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	S = a1
	goto A
B:
	a3 = m.G0
	T = a3 - 16
	m.G0 = T
	p = base.B2i32(k == 0)
	c = T
	goto C
D:
	if p != 0 {
		goto b
	}
	q = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	if U == q {
		goto I
	}
	f = U
J:
	X = f + 156
	if f != 0 {
		goto K
	}
L:
	s = f
	t = X
d:
	m.StepsLeft = b - 1
	a7 = Fn5645(m, s)
	a = m.M
	b = m.StepsLeft
	u = t
	Y = a7
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if Z != 0 {
		goto N
	}
	aa = 0
O:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ab)
	ba = aa & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ba)
	v = c + 4
	goto E
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+328)))
	u = X
	Y = a8
	goto M
I:
	m.StepsLeft = b - 1
	r = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	V = 156
	if r == 0 {
		s = q
		t = V
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if W == 0 {
		s = q
		t = V
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	f = a5
	goto J
K:
	a6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a6 == 0 {
		goto P
	}
	goto L
N:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+8))))
	aa = a9
	goto O
F:
	m.StepsLeft = b - 1
	bc = Fn9485(m, k, 2845, v)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto H
	}
	goto b
G:
	m.G0 = c + 16
	goto c
t:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bq
	goto u
v:
	y = 0
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	l = x
	ae = y
	af = y
R:
	bA = m.G1
	if bA == 2 {
		goto S
	}
	ag = y
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	A = ae
	d = af
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	G = A
X:
	bQ = m.G1
	aq = 0
	if base.B2i32(bQ == aq)|base.B2i32(ag == aq) != 0 {
		goto Y
	}
e:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
f:
	b3 = m.G1
	if b3 == 1 {
		I = x
		J = j
		K = 2
		goto a
	}
	goto w
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	by = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	l = bx
	ae = bz
	af = by
	goto R
aa:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	goto f
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = bG
	goto T
U:
	bI = m.G0
	ah = bI - 16
	m.G0 = ah
	A = base.B2i32(l == 0)
	d = ah
	goto V
W:
	if A != 0 {
		goto e
	}
	B = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if ai == B {
		goto ab
	}
	g = ai
ac:
	al = g + 156
	if g != 0 {
		goto ad
	}
ae:
	D = g
	E = al
g:
	m.StepsLeft = b - 1
	bM = Fn5645(m, D)
	a = m.M
	b = m.StepsLeft
	F = E
	am = bM
af:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if an != 0 {
		goto ag
	}
	ao = 0
ah:
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ap)
	bP = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bP)
	G = d + 4
	goto X
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(g+328)))
	F = al
	am = bN
	goto af
ab:
	m.StepsLeft = b - 1
	C = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	aj = 156
	if C == 0 {
		D = B
		E = aj
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if ak == 0 {
		D = B
		E = aj
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	g = bK
	goto ac
ad:
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	if bL == 0 {
		goto ai
	}
	goto ae
ag:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	ao = bO
	goto ah
Y:
	m.StepsLeft = b - 1
	bR = Fn9485(m, l, 2845, G)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto aa
	}
	goto e
Z:
	m.G0 = d + 16
	goto f
}
func Fn7156(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, d, i, j, x, e, y, z int32
	var A, B, C, D, E, F, k, l, G, H, c, I, f, J, n, K int32
	var o, L, N, O, P, Q, R, S, p, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = g
b:
	if d != 0 {
		goto c
	}
	j = 104
d:
	x = m.G1
	if x != 0 {
		goto e
	}
	e = j
f:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto g
	}
	k = g
h:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto i
	}
	c = e
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = v
	i = w
	goto b
c:
	j = 112
	goto d
e:
	e = i
	goto f
g:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto h
i:
	l = 1
	m.StepsLeft = b - 1
	G = Fn5677(m, l, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == l {
		goto l
	}
	c = G
	goto j
k:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+17))) = f
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	n = c + 86
	K = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if d != 0 {
		goto m
	}
	o = f
n:
	L = K&65503 | o
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(L)
	m.StepsLeft = b
	return c
m:
	o = 32
	goto n
}
func Fn7163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, b, h, s, i, j, k, c, l, n, d, o, p, t, q int32
	var e, u, f int32
	var v, w, x int64
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(r+60)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h {
	case 0:
		f = g
		goto a
	case 1:
		goto b
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = b + (s+h<<3+15)&-8
	if l1 <= 53 {
		goto c
	}
	c = l1 - 54
	l = i + int32(uint32(c)>>9)*80
	n = l + 48
	d = int32(uint32(c)>>6) & 7
	if d != 0 {
		goto d
	}
	p = 0
e:
	x = *(*int64)(unsafe.Add(a, uint32(n+d<<3+16)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	q = base.I32_wrap_i64(base.I64_popcnt(x<<(uint(base.I64_extend_i32_u(c^-1))%64))) + (t + p)
f:
	e = b + q<<3
g:
	if e == 0 {
		f = g
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	f = u
a:
	return f
b:
	e = b + 8
	goto g
c:
	j = 9
	k = base.I32_div_s(l1, j)
	v = *(*int64)(unsafe.Add(a, uint32(i+k<<3)))
	q = base.I32_wrap_i64(int64(uint64(v)>>(uint(base.I64_extend_i32_u((l1-k*j)*7))%64))) & 127
	goto f
d:
	w = *(*int64)(unsafe.Add(a, uint32(l+56)))
	o = 9
	p = base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(d*o-o))%64))) & 511
	goto e
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, t, u, c int64
	var v, b, h, w, i, j, k, d, l, n, e, o, p, x, q, f int32
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = *(*int32)(unsafe.Add(a, uint32(v+60)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h {
	case 0:
		c = g
		goto a
	case 1:
		goto b
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = b + (w+h<<3+15)&-8
	if l2 <= 53 {
		goto c
	}
	d = l2 - 54
	l = i + int32(uint32(d)>>9)*80
	n = l + 48
	e = int32(uint32(d)>>6) & 7
	if e != 0 {
		goto d
	}
	p = 0
e:
	t = *(*int64)(unsafe.Add(a, uint32(n+e<<3+16)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	q = base.I32_wrap_i64(base.I64_popcnt(t<<(uint(base.I64_extend_i32_u(d^-1))%64))) + (x + p)
f:
	f = b + q<<3
g:
	if f == 0 {
		c = g
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	c = u
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	f = b + 8
	goto g
c:
	j = 9
	k = base.I32_div_s(l2, j)
	r = *(*int64)(unsafe.Add(a, uint32(i+k<<3)))
	q = base.I32_wrap_i64(int64(uint64(r)>>(uint(base.I64_extend_i32_u((l2-k*j)*7))%64))) & 127
	goto f
d:
	s = *(*int64)(unsafe.Add(a, uint32(l+56)))
	o = 9
	p = base.I32_wrap_i64(int64(uint64(s)>>(uint(base.I64_extend_i32_u(e*o-o))%64))) & 511
	goto e
}
func Fn7213(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, Q, R, S, T, h, U, V, W, e, f, i, X, Y, Z int32
	var aa, ab, ac, ad, j, ae, u, k, af, ag, ah, ai, aj, l, ak, al int32
	var am, c, d, v, an, ao, ap, aq, ar, as, at, w, au, n, av, o int32
	var x, y, z, A, B, C, D, g, p, aw, E, F, ax, ay, G, az int32
	var aA, aB, aC, aD, aE, aF, aG, q, aH, aI, aJ, H, aK, r, aL, aM int32
	var aN, aO, I, J, aP, K, aQ, L, N, aR, aS, aT, aU, aV, aW, s int32
	var aX, aY, aZ int32
	var O int64
	t = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	e = l0
	f = l1
	i = t
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	j = t
h:
	ae = m.G1
	u = 0
	if base.B2i32(ae == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	r = i
j:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+86))))
	I = base.B2i32(aO&1 == 0)
l:
	if I != 0 {
		goto m
	}
	J = 1
n:
	if J != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = U
	f = W
	i = V
	goto f
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	m.StepsLeft = b
	return
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto h
i:
	k = 0
	af = m.G1
	if af == 2 {
		goto q
	}
	c = e
	d = k
	v = k
r:
	an = m.G1
	if an == 2 {
		goto s
	}
	w = k
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	n = v
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	g = d
	p = n
x:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(w == E) != 0 {
		goto y
	}
	G = g
z:
	az = m.G1
	if az == 0 {
		goto A
	}
b:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G1
	if aK == 1 {
		L = i
		N = 0
		goto a
	}
	r = H
	goto j
q:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = ak
	d = al
	v = am
	goto r
C:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	H = 0
	goto c
s:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	w = at
	goto t
u:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	n = base.B2i32(d <= 0)
	goto v
w:
	if n != 0 {
		goto b
	}
	o = 2
	x = 3
	y = int32(uint32(d) >> (uint(x) % 32))
	z = y | int32(uint32(int32(uint32(d)>>(uint(o)%32))|d|y)>>(uint(o)%32))
	A = 4
	B = z | int32(uint32(z)>>(uint(A)%32))
	C = B | int32(uint32(B)>>8)
	D = (C|int32(uint32(C)>>16))<<(uint(o)%32) + A
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	g = D << (uint(x) % 32)
	p = c + 12
	goto x
y:
	F = 1
	m.StepsLeft = b - 1
	ax = Fn5677(m, F, g)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == F {
		goto C
	}
	G = ax
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	goto b
B:
	H = c
	goto c
k:
	I = r
	goto l
m:
	J = aL
	goto n
o:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
d:
	goto p
D:
	m.StepsLeft = b - 1
	Fn7214(m, f, 0, e)
	a = m.M
	b = m.StepsLeft
	K = 1
	aQ = m.G1
	if aQ == K {
		L = r
		N = K
		goto a
	}
	goto d
	goto d
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = c + 4
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn7223(m, f, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn7268(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, ad, ae, af, ag, n, ah, ai, aj, e, o, p, ak, al, am int32
	var an, ao, ap, aq, q, ar, C, r, as, at, au, av, aw, D, ax, ay int32
	var E, F, az, aA, aB, aC, aD, aE, aF, G, aG, aH, H, aI, f, g int32
	var aJ, aK, I, h, aL, J, aM, aN, K, s, aO, aP, aQ, aR, aS, aT int32
	var aU, L, aV, aW, aX, N, aY, i, aZ, t, a0, a1, a2, a3, a4, u int32
	var a5, a6, a7, c, O, P, a8, a9, ba, bb, bc, bd, be, v, bf, bg int32
	var Q, R, bh, bi, bj, w, d, bk, bl, bm, x, bn, y, bo, j, bp int32
	var S, bq, br, k, bs, bt, T, z, bu, bv, U, bw, bx, by, V, W int32
	var bz, bA, bB, bC, bD, bE, A, bF, bG, bH, X, Y, bI, Z, bJ, bK int32
	var aa, ab, bL, bM, bN, bO, bP, bQ, B, bR, bS, bT int32
	_ = bv
	l = 0
	ac = m.G1
	if ac == 2 {
		goto h
	}
	e = l0
	o = l
	p = l
i:
	ak = m.G1
	if ak == 2 {
		goto j
	}
	q = l
k:
	ar = m.G1
	C = 0
	if base.B2i32(ar == C)|base.B2i32(q == C) != 0 {
		goto l
	}
	i = o
m:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	Z = p
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = ah
	o = aj
	p = ai
	goto i
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ab
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	m.StepsLeft = b
	return 0
j:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = aq
	goto k
l:
	r = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	E = r
	F = r
r:
	az = m.G1
	if az == 2 {
		goto s
	}
	G = r
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	f = E
	g = F
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	h = f
x:
	aL = m.G1
	J = 0
	if base.B2i32(aL == J)|base.B2i32(G == J) != 0 {
		goto y
	}
	K = h
z:
	s = K
b:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		aa = o
		ab = 0
		goto a
	}
	i = N
	goto m
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = ax
	F = ay
	goto r
B:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	N = 0
	goto c
s:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = aF
	goto t
u:
	aH = m.G0
	H = aH - 16
	m.G0 = H
	aI = *(*int32)(unsafe.Add(a, _consts[31]))
	f = aI
	g = H
	goto v
w:
	if f == 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	if aK == 0 {
		s = f
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	h = I
	goto x
C:
	s = 28502544
	goto b
y:
	m.StepsLeft = b - 1
	aM = Fn11230(m, h)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto B
	}
	K = aM
	goto z
A:
	m.G0 = g + 16
	N = s
	goto c
n:
	t = 0
	a0 = m.G1
	if a0 == 2 {
		goto D
	}
	c = i
	O = t
	P = t
E:
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	v = t
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	w = O
	d = P
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	x = w
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	j = x
M:
	bp = m.G1
	S = 0
	if base.B2i32(bp == S)|base.B2i32(v == S) != 0 {
		goto N
	}
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	T = j
Q:
	z = T
d:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(v == 1) != 0 {
		goto R
	}
e:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = i
		ab = Y
		goto a
	}
	Z = X
	goto o
D:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = a5
	O = a6
	P = a7
	goto E
g:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = W
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	X = 0
	goto f
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	v = be
	goto G
H:
	bg = m.G0
	Q = 16
	R = bg - Q
	m.G0 = R
	bh = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	bj = Fn4024(m, bh, bi)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(bj&-3 == 0)
	d = R
	goto I
J:
	if w == 0 {
		goto T
	}
U:
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	x = base.B2i32(bm == 0)
	goto K
T:
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bl == 0 {
		goto e
	}
	goto U
L:
	if x != 0 {
		j = d + 12
		goto M
	}
	y = c + 56
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bo + 1
	z = y
	goto d
N:
	m.StepsLeft = b - 1
	Fn11517(m, j)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		V = j
		W = 0
		goto g
	}
	goto O
P:
	k = c + 56
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bs + 1
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	if bt != 0 {
		z = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn11521(m, d+12)
	a = m.M
	b = m.StepsLeft
	T = k
	goto Q
R:
	m.StepsLeft = b - 1
	bv = Fn5317(m, 3529, c, 3530, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	bw = m.G1
	if bw == U {
		V = z
		W = U
		goto g
	}
	goto e
S:
	by = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.G0 = d + 16
	X = by
	goto f
p:
	if e != 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return Z
V:
	bK = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	goto W
}
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, W, X, Y, Z, aa, e, ab, ac, ad, ae, f, k, g, l, af int32
	var ag, ah, ai, aj, ak, al, n, am, D, o, an, ao, ap, aq, ar, p int32
	var as, at, au, c, q, E, av, aw, ax, ay, az, aA, aB, r, aC, F int32
	var s, d, aD, aE, aF, G, H, aG, I, aH, aI, t, aJ, u, aK, aL int32
	var J, aM, K, h, aN, L, N, aO, aP, aQ, aR, aS, aT, v, aU, aV int32
	var aW, O, aX, w, aY, P, aZ, a0, a1, a2, a3, a4, x, a5, a6, a7 int32
	var i, y, z, a8, a9, ba, bb, bc, bd, be, A, bf, Q, bg, bh, bi int32
	var R, bj, bk, S, bl, bm, bn, bo, bp, bq, B, br, bs, bt, T, bu int32
	var bv, U, V, bw, bx, by, bz, bA, bB, j, bC, bD, bE int32
	_ = bi
	C = 0
	W = m.G1
	if W == 2 {
		goto g
	}
	f = l0
	k = l1
	g = l2
	l = C
h:
	af = m.G1
	if af == 2 {
		goto i
	}
	n = C
j:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(n == D) != 0 {
		goto k
	}
	w = l
l:
	aY = m.G1
	if w != 0 {
		goto m
	}
	P = 1
n:
	if P != 0 {
		goto o
	}
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ab
	k = ac
	g = ad
	l = ae
	goto h
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = V
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = b
	return 0
i:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = al
	goto j
k:
	o = 0
	an = m.G1
	if an == 2 {
		goto r
	}
	c = g
	q = f
	E = o
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	r = o
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	s = o
	d = E
w:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto x
	}
	if s != 0 {
		h = d
		goto a
	}
	if c&3 != 0 {
		h = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	G = base.B2i32(aF&30 != 2)
y:
	if G != 0 {
		goto z
	}
	H = 1
A:
	if H != 0 {
		goto B
	}
	u = c
C:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
	K = d
E:
	h = K
a:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		U = l
		V = 0
		goto b
	}
	w = O
	goto l
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = as
	q = at
	E = au
	goto s
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	O = 0
	goto c
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	r = aB
	goto u
v:
	F = 0
	s = base.B2i32(c == F)
	d = F
	goto w
x:
	G = s
	goto y
z:
	H = aD
	goto A
B:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(r == I) != 0 {
		goto G
	}
	t = c
H:
	aJ = m.G1
	if aJ|t == 0 {
		h = d
		goto a
	}
	u = t
	goto C
G:
	m.StepsLeft = b - 1
	aH = Fn10710(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		L = c
		N = 0
		goto d
	}
	t = aH
	goto H
D:
	m.StepsLeft = b - 1
	aL = Fn10755(m, u, q)
	a = m.M
	b = m.StepsLeft
	J = 1
	aM = m.G1
	if aM == J {
		L = u
		N = J
		goto d
	}
	K = aL
	goto E
F:
	O = h
	goto c
m:
	P = aY
	goto n
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
J:
	goto p
I:
	a0 = m.G1
	if a0 == 2 {
		goto K
	}
	i = g
	y = f
	z = k
L:
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	A = 0
N:
	bf = m.G1
	Q = 0
	if base.B2i32(bf == Q)|base.B2i32(A == Q) != 0 {
		goto O
	}
P:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(A == 1) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = 1
	bu = m.G1
	if bu == T {
		U = w
		V = T
		goto b
	}
	goto J
K:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	i = a5
	y = a6
	z = a7
	goto L
f:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	goto e
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	A = be
	goto N
O:
	m.StepsLeft = b - 1
	Fn10739(m, i)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		S = 0
		goto f
	}
	goto P
Q:
	m.StepsLeft = b - 1
	bi = Fn10743(m, i, y, z)
	a = m.M
	b = m.StepsLeft
	R = 1
	bj = m.G1
	if bj == R {
		S = R
		goto f
	}
	goto R
q:
	m.StepsLeft = b
	return 0
}
func Fn7516(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, S, T, y, z, k, l, A, n, o, U, V, f, g, B, C int64
	var W, X, Y, Z, aa, p, ab, h, ac, ad, ae, af, ag, ah, ai, D int32
	var aj, q, E, r, ak, F, s, al, am, an, ao, ap, i, aq, ar, t int32
	var G, as, at, au, av, aw, ax, ay, H, az, aA, u, aB, I, J, aC int32
	var aD, b, aE, K, L, aF, d, N, O, P, Q, e, aG, aH, aI, aJ int32
	var aK, aL, j, aM, aN, aO, v, aP, R, aQ, aR, aS, aT, aU, aV, aW int32
	var w, aX, aY, aZ int32
	x = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	h = l0
	y = x
	z = x
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	D = 0
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	r = h
	n = y
	o = z
h:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(D == F) != 0 {
		goto i
	}
	R = r
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int64)(unsafe.Add(a, uint32(p)+4))
	T = *(*int64)(unsafe.Add(a, uint32(p)+12))
	h = ab
	y = T
	z = S
	goto d
l:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = n
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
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
	D = ai
	goto f
g:
	k = *(*int64)(unsafe.Add(a, uint32(h)))
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	A = 0
	if l == A {
		goto m
	}
	q = base.B2i32(l != A)
n:
	if q == 0 {
		goto o
	}
	r = q
	n = l
	o = k
	goto h
m:
	q = base.B2i32(1073741823 < uint64(k))
	goto n
o:
	E = 1
	m.StepsLeft = c
	return base.I32_wrap_i64(k)<<(uint(E)%32) | E
i:
	s = 0
	al = m.G1
	if al == 2 {
		goto p
	}
	f = o
	g = n
	t = s
	G = s
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	H = s
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	u = G
u:
	aB = m.G1
	I = 0
	if base.B2i32(aB == I)|base.B2i32(H == I) != 0 {
		goto v
	}
	b = t
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = m.G1
	if aP == 1 {
		goto l
	}
	R = v
	goto j
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	V = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+20))
	f = U
	g = V
	t = ar
	G = aq
	goto q
y:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(j))) = f
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 24
	v = 0
	goto a
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = ay
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, _consts[53]))
	u = aA
	goto u
v:
	J = 1
	m.StepsLeft = c - 1
	aC = Fn4236(m, u, 4, J)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == J {
		goto y
	}
	b = aC
	goto w
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = K & 16384
	if L != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = aF
A:
	N = base.I32_wrap_i64(f)
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	B = 32
	C = int64(uint64(g) >> (uint(B) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d+12))) = uint32(C)
	O = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(d+8))) = O
	P = 4
	Q = base.I32_wrap_i64(int64(uint64(f) >> (uint(B) % 64)))
	*(*int32)(unsafe.Add(a, uint32(d+P))) = Q
	if C != 0 {
		e = P
		goto b
	}
	if O != 0 {
		e = 3
		goto b
	}
	if Q != 0 {
		e = 2
		goto b
	}
	e = base.B2i32(N != 0)
b:
	if L != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	v = b
	goto a
z:
	d = b + 12
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-16744449 | e<<15
	v = b
	goto a
k:
	m.StepsLeft = c
	return R
}
func Fn7551(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, t, u, v, w, x, c, y, z, A, B, C, D, E int32
	var d, F, G, i, e, j, H, k, I, J, f, K, l, L, N, g int32
	var O, n, P, Q, o, p, R, S, T, U, V, q, W, X, Y, Z int32
	var aa int32
	h = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	c = l0
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	d = h
e:
	F = m.G1
	G = m.G1
	if G != 0 {
		goto f
	}
	i = base.B2i32(c&1 == 0)
g:
	if F|i == 0 {
		goto h
	}
	H = m.G1
	k = 0
	if base.B2i32(H == k)|base.B2i32(d == k) != 0 {
		goto i
	}
	f = c
j:
	K = m.G1
	if K == 0 {
		goto k
	}
	l = f
l:
	L = m.G1
	if L == 0 {
		goto m
	}
	g = l
n:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	Q = m.G1
	if Q == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	c = x
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(T))) = V + q
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + q
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	d = E
	goto e
f:
	i = h
	goto g
h:
	e = c >> 1
	if e < 0 {
		l = e
		goto l
	}
	j = 1
	m.StepsLeft = b
	return base.I32_popcnt(e)<<(uint(j)%32) | j
i:
	m.StepsLeft = b - 1
	I = Fn4348(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		o = c
		p = 0
		goto a
	}
	f = I
	goto j
k:
	m.StepsLeft = b
	return f
m:
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	g = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn5099(m, g, 25194379, 0)
	a = m.M
	b = m.StepsLeft
	n = 1
	P = m.G1
	if P == n {
		o = g
		p = n
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, k, v, w, c, e, x, y, z, A, B, C int32
	var D, f, E, l, F, G, d, H, I, n, J, g, K, L, N, o int32
	var O, h, i, j, P, Q, R, S, T, U, p, V, W, X int32
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	e = l1
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	f = 0
e:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(f == l) != 0 {
		goto f
	}
	d = e
g:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(f == 1) != 0 {
		goto h
	}
	g = c
i:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(f == 2) != 0 {
		goto j
	}
	o = g
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = v
	e = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = D
	goto e
f:
	m.StepsLeft = b - 1
	F = Fn7704(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		h = c
		i = e
		j = 0
		goto a
	}
	d = F
	goto g
h:
	m.StepsLeft = b - 1
	I = Fn7545(m, c, d)
	a = m.M
	b = m.StepsLeft
	n = 1
	J = m.G1
	if J == n {
		h = c
		i = d
		j = n
		goto a
	}
	g = I
	goto i
j:
	m.StepsLeft = b - 1
	L = Fn7538(m, g, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		h = g
		i = d
		j = 2
		goto a
	}
	o = L
	goto k
l:
	m.StepsLeft = b
	return o
}
func Fn7596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, J, K, L, N, g, O, P, Q, R, c, l, v, w, S int32
	var T, U, V, W, X, Y, x, Z, aa, d, n, o, ab, y, z, ac int32
	var ad, ae, af, ag, e, ah, ai, aj, ak, al, h, p, i, q, r, am int32
	var an, ao, ap, aq, ar, as, s, at, A, au, av, t, aw, ax, u, ay int32
	var az, B, aA, C, aB, D, E, F, aC, aD, aE, aF, aG, aH, f, aI int32
	var aJ, aK, G, aL, H, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU, aV int32
	k = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	l = l1
	v = k
	w = k
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	x = k
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	n = v
	o = w
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(x == y) != 0 {
		goto i
	}
	H = c
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = O
	l = P
	v = R
	w = Q
	goto d
l:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = Y
	goto f
g:
	aa = m.G0
	d = aa - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 47
	n = d + 8
	o = d
	goto h
i:
	z = 0
	ac = m.G1
	if ac == 2 {
		goto m
	}
	h = 3607
	p = l
	i = c
	q = n
	r = z
n:
	am = m.G1
	if am == 2 {
		goto o
	}
	s = z
p:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(s == A) != 0 {
		goto q
	}
	t = i
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	u = r
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	C = h
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aL = m.G1
	if aL == 1 {
		goto l
	}
	H = G
	goto j
m:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ah
	p = al
	i = ai
	q = aj
	r = ak
	goto n
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = F
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	G = 0
	goto a
o:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = as
	goto p
q:
	m.StepsLeft = b - 1
	au = Fn5714(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		D = i
		E = r
		F = 0
		goto b
	}
	t = au
	goto r
s:
	m.StepsLeft = b - 1
	ax = Fn5320(m)
	a = m.M
	b = m.StepsLeft
	u = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn10287(m, h, p, t, q, 0, u)
	a = m.M
	b = m.StepsLeft
	B = 1
	aA = m.G1
	if aA == B {
		D = t
		E = u
		F = B
		goto b
	}
	C = az
	goto v
w:
	G = C
	goto a
k:
	m.G0 = o + 16
	m.StepsLeft = b
	return H
}
func Fn7625(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, h, b, w, x, y, z, A int32
	var B, C, i, D, j, d, k, E, F, G, l, H, I, n, e, J int32
	var K, L, N, O, P, Q, o, R, S, T int32
	f = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	h = l0
	b = l1
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = f
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	d = h
	k = f
g:
	E = m.G1
	if E == 0 {
		goto h
	}
i:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(i == l) != 0 {
		goto j
	}
	n = d
k:
	e = n
a:
	J = m.G1
	if J == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = u
	b = v
	goto c
m:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = c
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto e
f:
	if b&1 == 0 {
		d = 2
		k = base.B2i32(b == 0)
		goto g
	}
	j = 1
	m.StepsLeft = c
	return 65 - base.I32_clz(b>>(uint(j)%32)^b>>31)<<(uint(j)%32)
h:
	if k != 0 {
		e = d
		goto a
	}
	if b&2 != 0 {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F&31 != 10 {
		e = d
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	H = Fn4346(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto m
	}
	n = H
	goto k
l:
	m.StepsLeft = c
	return e
}
func Fn7666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, e, c, k, x, y, z int32
	var A, B, C, D, g, E, F, l, d, G, n, H, I, J, h, K int32
	var L, N, o, O, P, Q, R, S, T, i, U, V, W int32
	_ = K
	j = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = l0
	c = l1
	k = j
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	g = j
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	d = k
g:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(g == n) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
k:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
m:
	N = m.G1
	if N == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = u
	c = v
	k = w
	goto c
a:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto e
f:
	F = m.G0
	l = F - 16
	m.G0 = l
	d = l
	goto g
h:
	m.StepsLeft = b - 1
	Fn7662(m, c, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		o = 0
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto k
l:
	h = 1
	m.StepsLeft = b - 1
	K = Fn10915(m, c, 3329, h, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == h {
		o = h
		goto a
	}
	goto m
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn7726(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, g, H, I, J, e, h, i, K, L, N int32
	var O, P, Q, R, j, S, l, n, T, U, V, W, X, Y, Z, c int32
	var aa, ab, ac, ad, ae, af, ag, o, ah, p, ai, aj, ak, q, al, am int32
	var r, s, an, ao, ap, aq, ar, as, t, at, au, av, aw, ax, u, ay int32
	var d, az, aA, v, w, aB, aC, x, aD, y, z, aE, A, B, aF, aG int32
	var aH, aI, aJ, aK, k, aL, aM, aN int32
	f = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	e = l0
	h = f
	i = f
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	j = f
g:
	S = m.G1
	l = 0
	if base.B2i32(S == l)|base.B2i32(j == l) != 0 {
		goto h
	}
	d = h
i:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto j
	}
	v = base.B2i32(d != 2)
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	if w != 0 {
		goto n
	}
	z = d
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = H
	h = J
	i = I
	goto e
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = R
	goto g
h:
	n = 0
	T = m.G1
	if T == 2 {
		goto q
	}
	c = e
r:
	aa = m.G1
	if aa == 2 {
		goto s
	}
	o = n
t:
	ah = m.G1
	if ah != 0 {
		goto u
	}
	p = base.B2i32(c == 0)
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
x:
	ak = m.G1
	q = 0
	if base.B2i32(ak == q)|base.B2i32(o == q) != 0 {
		goto y
	}
	r = c
z:
	s = r
A:
	an = m.G1
	if an == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		A = h
		B = 0
		goto a
	}
	d = u
	goto i
q:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	c = Z
	goto r
C:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + t
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = c
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + t
	u = 0
	goto b
s:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	o = ag
	goto t
u:
	p = n
	goto v
w:
	if p != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 == 5 {
		s = c
		goto A
	}
c:
	goto x
y:
	m.StepsLeft = b - 1
	al = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto C
	}
	r = al
	goto z
B:
	u = s
	goto b
j:
	v = i
	goto k
l:
	w = az
	goto m
n:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	y = d
E:
	z = y
	goto o
D:
	m.StepsLeft = b - 1
	aC = Fn7699(m, e, 5, 25251021, 3473)
	a = m.M
	b = m.StepsLeft
	x = 1
	aD = m.G1
	if aD == x {
		A = d
		B = x
		goto a
	}
	y = aC
	goto E
p:
	m.StepsLeft = b
	return z
}
func Fn7744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, D, E, F, G, f, H, I, J, g, e, h, K, L, N int32
	var O, P, Q, R, i, S, l, n, T, U, V, W, X, Y, Z, c int32
	var aa, ab, ac, ad, ae, af, ag, o, ah, p, ai, aj, ak, q, al, am int32
	var r, s, an, ao, ap, aq, ar, as, t, at, au, av, aw, ax, u, ay int32
	var d, az, aA, v, w, aB, aC, x, aD, y, z, aE, A, B, aF, aG int32
	var aH, aI, aJ, aK, j, aL, aM, aN int32
	k = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	g = l0
	e = l1
	h = k
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	i = k
g:
	S = m.G1
	l = 0
	if base.B2i32(S == l)|base.B2i32(i == l) != 0 {
		goto h
	}
	d = g
i:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto j
	}
	v = base.B2i32(d != 2)
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	if w != 0 {
		goto n
	}
	z = d
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = H
	e = J
	h = I
	goto e
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = R
	goto g
h:
	n = 0
	T = m.G1
	if T == 2 {
		goto q
	}
	c = e
r:
	aa = m.G1
	if aa == 2 {
		goto s
	}
	o = n
t:
	ah = m.G1
	if ah != 0 {
		goto u
	}
	p = base.B2i32(c == 0)
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
x:
	ak = m.G1
	q = 0
	if base.B2i32(ak == q)|base.B2i32(o == q) != 0 {
		goto y
	}
	r = c
z:
	s = r
A:
	an = m.G1
	if an == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		A = g
		B = 0
		goto a
	}
	d = u
	goto i
q:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	c = Z
	goto r
C:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + t
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = c
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + t
	u = 0
	goto b
s:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	o = ag
	goto t
u:
	p = n
	goto v
w:
	if p != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 == 5 {
		s = c
		goto A
	}
c:
	goto x
y:
	m.StepsLeft = b - 1
	al = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto C
	}
	r = al
	goto z
B:
	u = s
	goto b
j:
	v = h
	goto k
l:
	w = az
	goto m
n:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	y = d
E:
	z = y
	goto o
D:
	m.StepsLeft = b - 1
	aC = Fn7699(m, e, 5, 25251021, 3473)
	a = m.M
	b = m.StepsLeft
	x = 1
	aD = m.G1
	if aD == x {
		A = d
		B = x
		goto a
	}
	y = aC
	goto E
p:
	m.StepsLeft = b
	return z
}
func Fn7762(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, z, A, B, C, D, f, E, F, G, c, t, u, H, I, J int32
	var K, L, N, O, v, P, Q, g, h, R, i, w, S, T, d, j int32
	var U, k, V, x, W, X, Y, Z, aa, l, ab, ac, ad, n, o, p int32
	var ae, af, ag, ah, ai, aj, ak, al, y, q, am, an, ao, ap, aq, ar int32
	var as, at, au, r, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, s int32
	var aG, aH, aI int32
	_ = am
	e = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	t = e
	u = e
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	v = e
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	d = t
	j = u
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	k = j
j:
	V = m.G1
	x = 0
	if base.B2i32(V == x)|base.B2i32(v == x) != 0 {
		goto k
	}
a:
	az = m.G1
	if az == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = E
	t = G
	u = F
	goto d
m:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	m.StepsLeft = b
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	v = O
	goto f
g:
	Q = m.G0
	g = 16
	h = Q - g
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	R = m.G0
	i = R - g
	m.G0 = i
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	S = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b - 1
	T = Fn10862(m, S)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + g
	d = h
	j = base.B2i32(base.B2i32(T != 0) == 0)
	goto h
i:
	if j != 0 {
		goto a
	}
	k = d + 12
	goto j
k:
	W = m.G1
	if W == 2 {
		goto n
	}
	n = 1
	o = k
	p = c
o:
	ae = m.G1
	af = m.G1
	if af == 2 {
		goto p
	}
	y = 0
q:
	if base.B2i32(ae == 0)|base.B2i32(y == 0) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		goto m
	}
	goto a
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = ab
	o = ac
	p = ad
	goto o
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = q
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	goto b
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	y = al
	goto q
r:
	q = 0
	m.StepsLeft = b - 1
	am = Fn11139(m, p, q, n, o, q)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto t
	}
	goto s
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn7794(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, o, p, q, r, s, t, e, u, v, w, x, y, z, A int32
	var c, B, j, C, D, d, E, F, G, k, H, f, I, J, K, g int32
	var h, L, N, O, P, Q, l, R, S, T, U, V int32
	i = 0
	n = m.G1
	if n == 2 {
		goto c
	}
	e = i
d:
	u = m.G1
	if u == 2 {
		goto e
	}
	c = i
f:
	B = m.G1
	j = 0
	if base.B2i32(B == j)|base.B2i32(c == j) != 0 {
		goto g
	}
	d = e
h:
	E = m.G1
	if E == 0 {
		goto i
	}
j:
	F = m.G1
	if base.B2i32(F == 0)|base.B2i32(c == 1) != 0 {
		goto k
	}
	f = d
l:
	I = m.G1
	if I == 0 {
		goto m
	}
n:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(c == 2) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = t
	goto d
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + l
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + l
	m.StepsLeft = b
	return
e:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto f
g:
	m.StepsLeft = b - 1
	C = Fn10027(m, 25252791, 3)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		g = e
		h = 0
		goto a
	}
	d = C
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	goto j
k:
	m.StepsLeft = b - 1
	G = Fn10027(m, 25186340, 29)
	a = m.M
	b = m.StepsLeft
	k = 1
	H = m.G1
	if H == k {
		g = d
		h = k
		goto a
	}
	f = G
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	goto n
o:
	m.StepsLeft = b - 1
	Fn7730(m)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		g = f
		h = 2
		goto a
	}
	goto b
	goto b
}
func Fn7814(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, W, X, g, Y, Z, aa, ab, ac, ad, ae int32
	var e, af, ag, ah, x, h, y, ai, aj, z, i, ak, al, am, an, ao int32
	var j, ap, aq, ar, c, A, B, as, at, au, av, aw, ax, ay, C, az int32
	var aA, aB, k, l, aC, D, E, aD, aE, F, aF, aG, aH, aI, aJ, aK int32
	var aL, n, aM, aN, aO, G, aP, f, aQ, aR, o, aS, aT, aU, aV, aW int32
	var p, aX, aY, aZ, d, H, I, a0, a1, a2, a3, a4, a5, a6, J, a7 int32
	var a8, a9, q, r, ba, K, L, bb, bc, N, bd, be, bf, bg, bh, bi int32
	var bj, s, bk, bl, bm, O, P, bn, t, bo, bp, bq, u, v, br, bs int32
	var bt, bu, bv, Q, bw, bx, by, bz, bA int32
	w = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	g = w
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	e = w
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	aj = m.G1
	z = 0
	if base.B2i32(aj == z)|base.B2i32(e == z) != 0 {
		goto k
	}
	f = g
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
n:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	t = f
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
b:
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	g = X
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + Q
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + Q
	m.StepsLeft = b
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = ae
	goto h
i:
	ag = 1
	ah = m.G0
	x = 16
	h = ah - x
	m.G0 = h
	m.StepsLeft = b - 1
	y = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	ai = *(*int32)(unsafe.Add(a, uint32(y+28)))
	*(*uint8)(unsafe.Add(a, uint32(ai+260))) = uint8(ag)
	m.G0 = h + x
	goto j
k:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto t
	}
	c = 25246974
	A = i
	B = i
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	C = i
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	k = A
	l = B
y:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(C == D) != 0 {
		goto z
	}
	F = c
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = m.G1
	if aP == 1 {
		u = g
		v = 0
		goto a
	}
	f = G
	goto l
t:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = ap
	A = ar
	B = aq
	goto u
C:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	G = 0
	goto c
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = ay
	goto w
x:
	m.StepsLeft = b - 1
	aA = Fn12754(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aB = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	k = aA
	l = aB
	goto y
z:
	E = 0
	m.StepsLeft = b - 1
	aD = Fn10026(m, c, k, l, E)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto C
	}
	F = aD
	goto A
B:
	G = F
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[61])) = f
	goto n
o:
	o = 0
	aS = m.G1
	if aS == 2 {
		goto D
	}
	d = 25300084
	H = o
	I = o
E:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	J = o
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	q = H
	r = I
I:
	ba = m.G1
	K = 0
	if base.B2i32(ba == K)|base.B2i32(J == K) != 0 {
		goto J
	}
	N = d
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 1
	bn = m.G1
	if bn == P {
		u = f
		v = P
		goto a
	}
	t = O
	goto p
D:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = aX
	H = aZ
	I = aY
	goto E
M:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	O = 0
	goto d
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	J = a6
	goto G
H:
	m.StepsLeft = b - 1
	a8 = Fn12754(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a9 = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	q = a8
	r = a9
	goto I
J:
	L = 0
	m.StepsLeft = b - 1
	bb = Fn10026(m, d, q, r, L)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto M
	}
	N = bb
	goto K
L:
	O = N
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[62])) = t
	goto r
s:
	m.StepsLeft = b - 1
	Fn7815(m)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		u = t
		v = 2
		goto a
	}
	goto b
	goto b
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, c, v, w, x, y, d, g, h, l, z int32
	var A, B, C, D, E, F, n, G, H, I, e, i, j, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, f, U, V, W int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	g = l1
	h = l2
	l = k
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = k
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	e = d
	i = h
	j = l
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = e
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v
	g = w
	h = x
	l = y
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(d+148)))
	I = *(*int32)(unsafe.Add(a, uint32(d+144)))
	e = I
	i = h & 255
	j = H
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn8847(m, g, i, j, e)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn8060(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, e, v, w, x, y, d, c, k, l, z int32
	var A, B, C, D, E, F, n, G, o, H, I, J, h, i, j, K int32
	var p, L, N, O, P, Q, R, S, f, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	d = l0
	c = l1
	k = g
	l = g
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	n = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = d
	i = k
	j = l
g:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(n == p) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = v
	c = w
	k = y
	l = x
	goto c
i:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto e
f:
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+144)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+260)))
	J = *(*int32)(unsafe.Add(a, uint32(d+28)))
	h = J
	i = I
	j = o
	goto g
h:
	m.StepsLeft = b - 1
	Fn8008(m, c, i, c, j, h)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn8124(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, v, e, w, x, y, k, l, n, z, A, B int32
	var C, D, E, F, o, G, H, f, g, I, d, h, i, J, p, K int32
	var L, q, N, O, P, Q, R, S, T, j, U, V, W int32
	c = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	k = c
	l = c
	n = c
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = c
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = k
	h = l
	i = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = y
	l = w
	n = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = m.G0
	f = H - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	d = g
	h = f
	i = I
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn11193(m, d, i)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn8167(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, t, u, v, f, w, x, y, g, l, n, z, A, B int32
	var C, D, E, F, o, G, H, h, I, c, i, d, J, p, K, L int32
	var j, N, O, q, P, Q, R, S, T, U, k, V, W, X int32
	e = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	g = l0
	l = e
	n = e
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = e
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	c = g
	i = l
	d = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	j = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = w
	l = y
	n = x
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = I
	i = h + 12
	d = h
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn8140(m, c, i)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	j = K
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	if j != O {
		goto k
	}
	q = 0
l:
	m.StepsLeft = b
	return q ^ j
k:
	q = -1
	goto l
}
func Fn8189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, N, O, P, Q, R, e, S, T, U, V, i, j, f, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, x, y, ae, af, g, ag, ah, z int32
	var n, A, ai, aj, o, ak, B, al, am, an, ao, ap, c, aq, ar, as int32
	var at, au, p, q, r, s, C, av, aw, ax, ay, az, aA, aB, D, aC int32
	var aD, E, t, u, F, aE, aF, aG, G, aH, v, aI, H, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, d, aS, aT, aU, I, aV, aW, J, K, L int32
	var aX, aY, aZ, a0, a1, a2, h, a3, a4, a5 int32
	_ = aJ
	w = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	i = l0
	j = l1
	f = l2
	k = w
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = w
f:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(l == x) != 0 {
		goto g
	}
	g = f
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	o = k
j:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(l == 1) != 0 {
		goto k
	}
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = S
	j = V
	f = T
	k = U
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = L
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	l = ac
	goto f
g:
	y = 0
	m.StepsLeft = b - 1
	ae = Fn8130(m, f, y)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		J = f
		K = k
		L = y
		goto a
	}
	g = ae
	goto h
i:
	ah = m.G0
	z = 16
	n = ah - z
	m.G0 = n
	m.StepsLeft = b - 1
	A = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ai = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	aj = Fn10861(m, ai)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + z
	o = base.B2i32(aj != 0)
	goto j
k:
	B = 0
	al = m.G1
	if al == 2 {
		goto n
	}
	p = g
	q = i
	r = j
	s = o
	C = B
o:
	av = m.G1
	if av == 2 {
		goto p
	}
	D = B
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	v = C
s:
	aI = m.G1
	H = 0
	if base.B2i32(aI == H)|base.B2i32(D == H) != 0 {
		goto t
	}
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
b:
	I = 1
	aV = m.G1
	if aV == I {
		J = g
		K = o
		L = I
		goto a
	}
	goto l
n:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = aq
	q = ar
	r = as
	s = at
	C = au
	goto o
w:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	goto b
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = aB
	goto q
r:
	aD = m.G0
	E = 16
	t = aD - E
	m.G0 = t
	m.StepsLeft = b - 1
	u = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	F = u + 8
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	aF = Fn10862(m, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u+80))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(aG+E)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aH | 2048
	v = t
	goto s
t:
	m.StepsLeft = b - 1
	aJ = Fn11103(m, p, 3281, q, r, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto w
	}
	goto u
v:
	m.G0 = v + 16
	goto b
m:
	m.StepsLeft = b
	return g
}
func Fn8196(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, n, G, H, f, I, g, h, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, i, U, V, W int32
	d = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	j = d
	k = d
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = d
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	g = j
	h = k
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	p = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = v
	j = x
	k = w
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	n = c + 20
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if G&1 == 0 {
		goto k
	}
	f = n
l:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	g = I << 22 >> 31 & 25361417
	h = f
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	f = H
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn8153(m, c, h, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn8217(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, T, U, V, W, X, A, Y, Z, n, B, aa, ab, ac, ad, ae int32
	var af, ag, C, ah, ai, h, aj, D, i, ak, al, am, an, ao, d, ap int32
	var aq, ar, as, at, au, o, j, p, f, q, E, av, aw, ax, ay, az int32
	var aA, aB, r, aC, aD, c, s, k, t, g, aE, F, u, aF, G, H int32
	var aG, aH, v, aI, I, w, x, aJ, aK, J, aL, K, aM, L, N, O int32
	var P, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV, Q, aW, l, aX, R int32
	var aY, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, S, a8, a9, ba int32
	z = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	n = l0
	B = z
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	C = z
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	h = B
h:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(C == D) != 0 {
		goto i
	}
	l = h
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = Y
	B = Z
	goto d
l:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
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
	C = ag
	goto f
g:
	ai = *(*int32)(unsafe.Add(a, _consts[63]))
	h = ai
	goto h
i:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto m
	}
	o = h
	j = 3201
	p = i
	f = 3868
	q = n
	E = i
n:
	av = m.G1
	if av == 2 {
		goto o
	}
	r = i
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	k = o
	t = p
	g = E
r:
	aE = m.G1
	if k != 0 {
		goto s
	}
	F = 1
t:
	u = 0
	aF = m.G1
	if base.B2i32(aF == u)|base.B2i32(r == u) != 0 {
		goto u
	}
	G = u
v:
	if G != 0 {
		goto w
	}
	v = t
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	w = k
	x = j
z:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	K = f
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aW = m.G1
	if aW == 1 {
		goto l
	}
	l = Q
	goto j
m:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = ap
	j = aq
	p = ar
	f = as
	q = at
	E = au
	goto n
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = P
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	Q = 0
	goto a
o:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	r = aB
	goto p
q:
	aD = m.G0
	c = aD - 32
	m.G0 = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	k = base.B2i32(f == s)
	t = s
	g = c
	goto r
s:
	F = aE
	goto t
u:
	G = F
	goto v
w:
	H = 0
	m.StepsLeft = b - 1
	aG = Fn8127(m, f, q, H, -1)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		L = k
		N = j
		O = t
		P = H
		goto b
	}
	v = aG
	goto x
y:
	I = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = I
	w = g + 8
	x = I
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn11122(m, 5071, w, v, x)
	a = m.M
	b = m.StepsLeft
	J = 1
	aL = m.G1
	if aL == J {
		L = w
		N = x
		O = v
		P = J
		goto b
	}
	K = aK
	goto B
C:
	m.G0 = g + 32
	Q = K
	goto a
k:
	R = l + 20
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if aY&1 == 0 {
		goto D
	}
	y = R
E:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a1 = a0 | 256
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(a1)
	m.StepsLeft = b
	return l
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	y = aZ
	goto E
}
func Fn8246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, ai, aj, k, ak, al, am, an, ao, ap, aq, J int32
	var ar, K, as, at, l, au, L, av, z, aw, N, ax, ay, n, az, O int32
	var e, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, A, B, P, C int32
	var D, aK, aL, aM, aN, aO, aP, aQ, g, aR, aS, Q, h, aT, R, aU int32
	var aV, c, aW, S, T, i, U, E, aX, F, aY, aZ, a0, o, p, d int32
	var a1, a2, V, a3, W, a4, G, a5, q, X, a6, H, Y, Z, r, s int32
	var t, a7, a8, a9, I, ba, bb, bc, bd, u, v, w, x, y, be, bf int32
	var bg, bh, bi, bj, j, bk, bl, bm, aa, bn, ab, bo, bp, bq, br, bs int32
	var bt, ac, bu, bv, bw, bx, by int32
	_ = bb
	ad = m.G1
	if ad == 2 {
		goto d
	}
	k = l0
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	J = 0
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	n = k
i:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(J == O) != 0 {
		goto j
	}
	ab = n
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto e
m:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ac
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = n
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ac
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
	J = aq
	goto g
h:
	K = k + 20
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if as&1 == 0 {
		goto n
	}
	l = K
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 3 {
		goto p
	}
	N = l
q:
	ax = *(*int32)(unsafe.Add(a, uint32(N+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	n = ay
	goto i
n:
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	l = at
	goto o
p:
	L = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L+4)))
	z = *(*int32)(unsafe.Add(a, uint32(av+20)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aw == 3 {
		L = z
		goto r
	}
	N = z
	goto q
j:
	e = 0
	aA = m.G1
	if aA == 2 {
		goto s
	}
	A = n
	B = e
	P = e
	C = e
	D = e
t:
	aK = m.G1
	if aK == 2 {
		goto u
	}
	g = e
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	h = P
x:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(g == R) != 0 {
		goto y
	}
	c = B
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	T = C
B:
	i = A
	U = T
	E = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto D
	}
	o = i
	p = U
	d = E
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	W = o
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	Y = W
	Z = p
I:
	r = Y
	s = Z
	t = d
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	I = r
K:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bd = m.G1
	if bd == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		goto m
	}
	ab = aa
	goto k
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = aF
	B = aJ
	P = aG
	C = aH
	D = aI
	goto t
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = y
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	aa = 0
	goto c
u:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto v
w:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	h = Q
	goto x
y:
	m.StepsLeft = b - 1
	aU = Fn6089(m)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = A
		v = B
		w = C
		x = D
		y = 0
		goto a
	}
	c = aU
	goto z
A:
	S = c + 4
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	T = S
	goto B
D:
	F = i + 8
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if aZ&16 != 0 {
		r = i
		s = F
		t = E
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	o = a0
	p = F
	d = h + 12
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn11169(m, o, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	a3 = m.G1
	if a3 == V {
		u = o
		v = c
		w = p
		x = d
		y = V
		goto a
	}
	W = a2
	goto G
H:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	q = a5 & 2
	if q != 0 {
		r = G
		s = q
		t = d
		goto b
	}
	X = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(G-X)))
	H = *(*int32)(unsafe.Add(a, uint32(a6&-4+X)))
	if H != 0 {
		i = H
		U = q
		E = d
		goto C
	}
	Y = H
	Z = q
	goto I
J:
	m.StepsLeft = b - 1
	a8 = Fn6078(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		u = r
		v = c
		w = s
		x = t
		y = 2
		goto a
	}
	I = a8
	goto K
L:
	m.StepsLeft = b - 1
	bb = Fn6064(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		u = I
		v = c
		w = s
		x = t
		y = 3
		goto a
	}
	goto M
N:
	m.G0 = h + 16
	aa = I
	goto c
l:
	m.StepsLeft = b
	return ab
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, i, Q, R, S, u, j, f, T, U, V, W int32
	var X, Y, Z, k, aa, ab, l, ac, v, n, ad, ae, af, ag, ah, o int32
	var ai, aj, ak, d, w, x, al, am, an, ao, ap, aq, ar, p, as, y int32
	var at, z, au, g, e, av, A, aw, ax, c, ay, az, aA, B, q, aB int32
	var C, aC, aD, D, E, F, G, aE, aF, aG, aH, aI, aJ, r, aK, aL int32
	var aM, s, aN, h, aO, aP, aQ, H, aR, aS, I, J, aT, aU, aV, aW int32
	var aX, aY, t, aZ, a0, a1 int32
	_ = aQ
	K = m.G1
	if K == 2 {
		goto d
	}
	u = l0
	j = l1
	f = l3
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	k = 0
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	l = u
i:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(k == v) != 0 {
		goto j
	}
	h = f
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
m:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = Q
	j = S
	f = R
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = J
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = b
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	l = ab
	goto i
j:
	n = 0
	ad = m.G1
	if ad == 2 {
		goto q
	}
	d = l
	w = n
	x = n
r:
	al = m.G1
	if al == 2 {
		goto s
	}
	p = n
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	g = w
	e = x
v:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(p == A) != 0 {
		goto w
	}
	c = g
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	q = d
z:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aN = m.G1
	if aN == 1 {
		I = f
		J = 0
		goto b
	}
	h = s
	goto k
q:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ai
	w = ak
	x = aj
	goto r
c:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	s = 0
	goto a
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto t
u:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&8192 != 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	z = at
E:
	au = *(*int32)(unsafe.Add(a, _consts[28]))
	g = au
	e = z
	goto v
D:
	z = int32(uint32(y)>>15) & 127
	goto E
w:
	m.StepsLeft = b - 1
	aw = Fn4026(m, g, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		E = d
		F = g
		G = 0
		goto c
	}
	c = aw
	goto x
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if az&32 != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	B = aA
G:
	q = B
	goto z
F:
	B = d + 12
	goto G
A:
	m.StepsLeft = b - 1
	Fn4030(m, c, 0, e, q, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	aC = m.G1
	if aC == C {
		E = q
		F = c
		G = C
		goto c
	}
	goto B
C:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		s = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D&-4161537 | e<<15
	s = c
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	goto m
n:
	m.StepsLeft = b - 1
	aQ = Fn4046(m, j, h)
	a = m.M
	b = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		I = h
		J = H
		goto b
	}
	goto o
p:
	m.StepsLeft = b
	return 2
}
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, h, L, N, O, f, i, v, P, Q, R int32
	var S, T, U, V, w, W, X, c, j, k, Y, x, l, Z, aa, ab int32
	var ac, ad, d, ae, af, ag, ah, ai, aj, n, o, p, g, y, z, ak int32
	var al, am, an, ao, ap, aq, A, ar, as, q, B, r, s, at, C, au int32
	var av, D, aw, ax, ay, az, aA, aB, aC, e, aD, aE, aF, E, aG, F int32
	var aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, aQ int32
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	f = l0
	i = l1
	v = u
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	w = u
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	j = i
	k = v
g:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(w == x) != 0 {
		goto h
	}
	F = f
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = L
	i = N
	v = O
	goto c
k:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = V
	goto e
f:
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	j = c + 4
	k = c
	goto g
h:
	l = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	n = 3965
	o = j
	p = 3966
	g = f
	y = l
	z = l
m:
	ak = m.G1
	if ak == 2 {
		goto n
	}
	A = l
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	r = y
	s = z
q:
	at = m.G1
	C = 0
	if base.B2i32(at == C)|base.B2i32(A == C) != 0 {
		goto r
	}
	D = g
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = m.G1
	if aG == 1 {
		goto k
	}
	F = E
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = ae
	o = af
	p = ag
	g = ah
	y = aj
	z = ai
	goto m
u:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 24
	E = 0
	goto a
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	A = aq
	goto o
p:
	as = m.G0
	q = as - 16
	m.G0 = q
	m.StepsLeft = b - 1
	B = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	r = B
	s = q
	goto q
r:
	m.StepsLeft = b - 1
	au = Fn5316(m, r, n, o, p, g)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto u
	}
	D = au
	goto s
t:
	m.G0 = s + 16
	E = D
	goto a
j:
	m.G0 = k + 16
	m.StepsLeft = b
	return F
}
func Fn8452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, P, Q, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac int32
	var f, ad, ae, af, y, z, ag, A, ah, ai, aj, i, ak, al, am, an int32
	var ao, j, ap, aq, ar, c, k, B, as, at, au, av, aw, ax, ay, l int32
	var az, aA, aB, aC, g, aD, n, C, aE, h, o, p, e, aF, D, aG int32
	var aH, q, aI, aJ, E, aK, r, s, F, G, H, t, u, aL, aM, I int32
	var aN, J, K, L, aO, aP, aQ, aR, aS, aT, v, aU, aV, aW, N, aX int32
	var aY, aZ, a0, w, a1, a2, a3, a4, a5, O, a6, a7, a8, a9, ba int32
	_ = aM
	x = 0
	P = m.G1
	if P == 2 {
		goto g
	}
	d = l0
h:
	W = m.G1
	if W == 2 {
		goto i
	}
	f = x
j:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	y = base.B2i32(af&31 != 7)
l:
	if y != 0 {
		goto m
	}
	z = 1
n:
	if z != 0 {
		goto o
	}
p:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
d:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto h
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + O
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + O
	m.StepsLeft = b
	return 0
i:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	f = ac
	goto j
k:
	y = x
	goto l
m:
	z = ad
	goto n
o:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(f == A) != 0 {
		goto u
	}
v:
	ai = m.G1
	if ai == 0 {
		goto d
	}
	goto p
u:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		w = 0
		goto c
	}
	goto v
q:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto w
	}
	c = d
	k = i
	B = i
x:
	as = m.G1
	if as == 2 {
		goto y
	}
	l = i
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	g = B
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	p = k
	e = g
D:
	aF = m.G1
	D = 0
	if base.B2i32(aF == D)|base.B2i32(l == D) != 0 {
		goto E
	}
	q = p
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	G = q
	H = e
H:
	t = G
	u = H
e:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
a:
	N = 1
	aX = m.G1
	if aX == N {
		w = N
		goto c
	}
	goto d
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = ap
	k = ar
	B = aq
	goto x
f:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = L
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	goto a
y:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	l = ay
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 1 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn5704(m, c)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(aC == 0)
	goto B
C:
	if g != 0 {
		t = k
		u = g
		goto e
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&31 != 26 {
		goto b
	}
	if n&127002 == 53274 {
		goto b
	}
	if n&131072 != 0 {
		goto J
	}
	C = 1610612736
K:
	h = C
L:
	o = h & 335544320
	if o != 0 {
		t = o
		u = h
		goto e
	}
	p = o
	e = h
	goto D
b:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = aE
	goto L
J:
	C = 1879048193
	goto K
E:
	m.StepsLeft = b - 1
	aG = Fn9378(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		J = p
		K = e
		L = 0
		goto f
	}
	q = aG
	goto F
G:
	if q&67108864 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	E = aJ + e&524287*20
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	r = int32(uint32(e)>>19) & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(E+17))))
	if uint32(s) < uint32(r) {
		goto M
	}
	F = s
N:
	if uint32(F) <= uint32(aK) {
		goto a
	}
	G = s
	H = r
	goto H
M:
	F = r
	goto N
I:
	m.StepsLeft = b - 1
	aM = Fn5689(m, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	aN = m.G1
	if aN == I {
		J = t
		K = u
		L = I
		goto f
	}
	goto a
r:
	m.StepsLeft = b - 1
	Fn8395(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		w = 2
		goto c
	}
	goto s
t:
	m.StepsLeft = b
	return 0
}
func Fn8623(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, T, U, g, V, W, X, Y, Z, aa, ab int32
	var e, ac, w, h, ad, ae, af, ag, ah, i, ai, aj, ak, c, x, y int32
	var al, am, an, ao, ap, aq, ar, z, as, at, au, j, k, av, A, B int32
	var aw, ax, C, ay, az, aA, aB, aC, aD, aE, l, aF, aG, aH, D, aI int32
	var f, aJ, aK, n, aL, aM, aN, aO, aP, o, aQ, aR, aS, d, E, F int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, a1, a2, p, q, a3, H, I int32
	var a4, a5, J, a6, a7, a8, a9, ba, bb, bc, r, bd, be, bf, K, L int32
	var bg, s, bh, bi, bj, t, u, bk, bl, bm, bn, bo, N, bp, bq, br int32
	var bs, bt int32
	v = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	g = v
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	e = v
h:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(e == w) != 0 {
		goto i
	}
	f = g
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
l:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	s = f
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
p:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	g = U
	goto f
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = u
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + N
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + N
	m.StepsLeft = b
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto h
i:
	h = 0
	ad = m.G1
	if ad == 2 {
		goto r
	}
	c = 25283845
	x = h
	y = h
s:
	al = m.G1
	if al == 2 {
		goto t
	}
	z = h
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	j = x
	k = y
w:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(z == A) != 0 {
		goto x
	}
	C = c
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G1
	if aI == 1 {
		t = g
		u = 0
		goto a
	}
	f = D
	goto j
r:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = ai
	x = ak
	y = aj
	goto s
A:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	D = 0
	goto c
t:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto u
v:
	m.StepsLeft = b - 1
	at = Fn12754(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	j = at
	k = au
	goto w
x:
	B = 0
	m.StepsLeft = b - 1
	aw = Fn10026(m, c, j, k, B)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto A
	}
	C = aw
	goto y
z:
	D = C
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[65])) = f
	goto l
m:
	n = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	d = 25197908
	E = n
	F = n
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	G = n
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	p = E
	q = F
G:
	a3 = m.G1
	H = 0
	if base.B2i32(a3 == H)|base.B2i32(G == H) != 0 {
		goto H
	}
	J = d
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 1
	bg = m.G1
	if bg == L {
		t = f
		u = L
		goto a
	}
	s = K
	goto n
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = aQ
	E = aS
	F = aR
	goto C
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	K = 0
	goto d
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	G = aZ
	goto E
F:
	m.StepsLeft = b - 1
	a1 = Fn12754(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a2 = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	p = a1
	q = a2
	goto G
H:
	I = 0
	m.StepsLeft = b - 1
	a4 = Fn10026(m, d, p, q, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto K
	}
	J = a4
	goto I
J:
	K = J
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[66])) = s
	goto p
q:
	m.StepsLeft = b - 1
	Fn8596(m)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		t = s
		u = 2
		goto a
	}
	goto b
	goto b
}
func Fn8630(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, F, G, H, p, I, J, q, r, K, L, N, O, P int32
	var Q, R, f, S, T, g, U, c, h, V, s, W, X, Y, Z, aa int32
	var i, ab, ac, ad, d, j, k, ae, af, ag, ah, ai, aj, ak, al, t int32
	var u, am, an, v, ao, ap, aq, ar, as, at, au, l, av, aw, ax, w int32
	var ay, n, az, aA, aB, aC, aD, aE, aF, aG, o, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, x, aP, aQ, aR, aS, aT, aU, aV, y, aW, aX, aY, aZ int32
	var a0, z, a1, a2, A, B, a3, a4, a5, a6, a7, a8, C, a9, ba, bb int32
	e = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	q = e
	r = e
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	f = e
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = q
	h = r
h:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(f == s) != 0 {
		goto i
	}
	n = c
j:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = I
	r = J
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = B
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
	goto f
g:
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 37
	U = *(*int32)(unsafe.Add(a, _consts[67]))
	c = g + 12
	h = U
	goto h
i:
	W = m.G1
	if W == 2 {
		goto n
	}
	d = 1
	j = c
	k = h
o:
	ae = m.G1
	af = m.G1
	if af == 2 {
		goto p
	}
	t = 0
q:
	if base.B2i32(ae == 0)|base.B2i32(t == 0) != 0 {
		goto r
	}
	v = d
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		A = c
		B = 0
		goto a
	}
	n = w
	goto j
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = ab
	j = ac
	k = ad
	goto o
u:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	w = 0
	goto b
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto q
r:
	u = 0
	m.StepsLeft = b - 1
	am = Fn7689(m, d, j, k, u)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto u
	}
	v = am
	goto s
t:
	w = v
	goto b
k:
	aA = m.G1
	if aA == 2 {
		goto v
	}
	o = n
w:
	aH = m.G1
	aI = m.G1
	if aI == 2 {
		goto x
	}
	x = 0
y:
	if base.B2i32(aH == 0)|base.B2i32(x == 0) != 0 {
		goto z
	}
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
C:
	z = 1
	a1 = m.G1
	if a1 == z {
		A = n
		B = z
		goto a
	}
	goto l
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto w
D:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + y
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = o
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + y
	goto C
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto y
z:
	m.StepsLeft = b - 1
	Fn5297(m, o, 6, 10)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8750(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, c, g, x, y, z, A, B int32
	var C, D, h, E, d, i, F, j, G, k, H, I, l, J, K, n int32
	var o, L, N, O, P, Q, R, S, p, T, U, V int32
	var W int64
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	g = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	h = e
d:
	E = m.G1
	if E != 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(c+12)))
	d = 3
	i = base.B2i32(9218868437227405311 < uint64(W&9223372036854775807))
f:
	F = m.G1
	j = 0
	if i&base.B2i32(F == j) == j {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = v
	g = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = D
	goto d
e:
	d = g
	i = e
	goto f
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(h == k) != 0 {
		goto k
	}
	l = c
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+16)))
	n = K
n:
	o = n
	goto h
k:
	m.StepsLeft = b - 1
	H = Fn8719(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	l = H
	goto l
m:
	n = d
	goto n
i:
	m.StepsLeft = b
	return o
}
func Fn8775(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, E, F, G, j, H, I, J, c, o, p, K, L, N int32
	var O, P, Q, R, k, S, T, U, d, l, V, q, r, W, X, Y int32
	var Z, aa, s, ab, ac, e, t, ad, ae, af, ag, ah, ai, aj, u, ak int32
	var al, f, g, am, v, an, ao, w, ap, aq, ar, as, at, au, av, x int32
	var aw, ax, ay, y, az, h, aA, z, aB, aC, A, B, aD, aE, aF, aG int32
	var aH, aI, n, aJ, aK, aL int32
	i = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	o = i
	p = i
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = i
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	d = o
	l = p
h:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(k == q) != 0 {
		goto i
	}
	h = d
j:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = H
	o = J
	p = I
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = U
	l = T
	goto h
i:
	r = 0
	W = m.G1
	if W == 2 {
		goto n
	}
	e = l
	t = r
o:
	ad = m.G1
	if ad == 2 {
		goto p
	}
	u = r
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	g = t
s:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(u == v) != 0 {
		goto t
	}
	w = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		A = d
		B = 0
		goto a
	}
	h = y
	goto j
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = ab
	t = ac
	goto o
w:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	y = 0
	goto b
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto q
r:
	al = m.G0
	f = al - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	g = f
	goto s
t:
	m.StepsLeft = b - 1
	an = Fn4028(m, 2, g)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto w
	}
	w = an
	goto u
v:
	m.G0 = g + 16
	y = w
	goto b
k:
	m.StepsLeft = b - 1
	Fn10756(m, h, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	aB = m.G1
	if aB == z {
		A = h
		B = z
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return h
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, o, H, I, c, f, J, K, L, N, O, P int32
	var Q, g, R, S, p, q, T, r, s, U, V, W, X, Y, h, Z int32
	var aa, ab, d, i, j, ac, ad, ae, af, ag, ah, ai, k, aj, t, ak int32
	var al, l, am, u, an, ao, v, w, ap, aq, ar, as, at, au, n, av int32
	var aw, ax, ay, az, aA, aB, e, aC, aD, x, aE, y, aF, z, A, aG int32
	var aH, aI, aJ, aK, aL, B, aM, aN, aO int32
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	f = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	g = 0
f:
	R = m.G1
	S = m.G1
	if S != 0 {
		goto g
	}
	p = base.B2i32(uint32(c) < 2)
h:
	if p != 0 {
		goto i
	}
	q = 1
j:
	if q != 0 {
		goto k
	}
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	e = c
n:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	y = e
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = H
	f = I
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
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = f
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto f
g:
	p = l1
	goto h
i:
	q = R
	goto j
k:
	T = m.G1
	r = 0
	if base.B2i32(T == r)|base.B2i32(g == r) != 0 {
		goto r
	}
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	goto l
r:
	s = 0
	U = m.G1
	if U == 2 {
		goto u
	}
	d = c
	i = s
	j = 1
v:
	ac = m.G1
	if ac == 2 {
		goto w
	}
	k = s
x:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(k == t) != 0 {
		goto y
	}
	l = d
z:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
B:
	ao = m.G1
	if ao == 0 {
		goto C
	}
D:
	ay = m.G1
	if ay == 1 {
		z = c
		A = 0
		goto a
	}
	goto s
u:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = Z
	i = aa
	j = ab
	goto v
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = w
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	goto D
w:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	k = ai
	goto x
y:
	m.StepsLeft = b - 1
	ak = Fn10881(m, d, i, j)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		v = d
		w = 0
		goto b
	}
	l = ak
	goto z
A:
	m.StepsLeft = b - 1
	Fn5273(m, l)
	a = m.M
	b = m.StepsLeft
	u = 1
	an = m.G1
	if an == u {
		v = l
		w = u
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aB = *(*int32)(unsafe.Add(a, _consts[68]))
	e = aB
	goto n
o:
	m.StepsLeft = b - 1
	aD = Fn8698(m, e, f, 3)
	a = m.M
	b = m.StepsLeft
	x = 1
	aE = m.G1
	if aE == x {
		z = e
		A = x
		goto a
	}
	y = aD
	goto p
q:
	m.StepsLeft = b
	return y
}
func Fn8795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ay, az, aA, aB, aC, t, aD, aE, aF, c, d, C, aG, aH, aI int32
	var aJ, aK, aL, aM, D, aN, E, aO, aP, g, F, G, H, I, J, K int32
	var L, e, N, O, P, aQ, Q, R, aR, k, aS, aT, u, S, l, aU int32
	var aV, aW, n, T, aX, U, aY, V, v, aZ, a0, a1, a2, a3, W, a4 int32
	var a5, X, Y, a6, a7, a8, a9, ba, bb, bc, Z, bd, be, aa, bf, w int32
	var o, bg, ab, x, y, ac, bh, h, bi, bj, p, bk, ad, z, bl, ae int32
	var i, af, bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by int32
	var ah, bz, bA, j, ai, aj, ak, al, am, an, ao, f, ap, aq, ar, bB int32
	var as, at, bC, q, bD, bE, A, au, r, bF, bG, bH, av, aw, ax, bI int32
	var bJ, bK, bL, bM, bN, bO, B, bP, bQ, bR int32
	s = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	c = l0
	d = l1
	C = s
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	D = s
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	n = C
	T = s
m:
	aX = m.G1
	if T != 0 {
		goto n
	}
	U = 1
o:
	if U != 0 {
		goto p
	}
	ax = n
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = aD
	d = aE
	C = aF
	goto i
s:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return 0
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = aM
	goto k
l:
	if c == d {
		goto b
	}
	E = d + 4
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	aP = Fn9032(m, c, aO)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g <= 0 {
		goto c
	}
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(c+F)))
	H = *(*int32)(unsafe.Add(a, uint32(d+F)))
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(c+I)))
	K = *(*int32)(unsafe.Add(a, uint32(d+I)))
	L = 0
	if g != 1 {
		goto t
	}
	S = L
u:
	l = S << 2
	aU = *(*int32)(unsafe.Add(a, uint32(l+K)))
	*(*int32)(unsafe.Add(a, uint32(J+l))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l+H)))
	*(*int32)(unsafe.Add(a, uint32(l+G))) = aV
c:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
b:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 0
	T = aW
	goto m
t:
	e = 0
	N = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = e + J
	P = e + K
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	Q = e + G
	R = e + H
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR
	k = 4
	aS = *(*int32)(unsafe.Add(a, uint32(P+k)))
	*(*int32)(unsafe.Add(a, uint32(O+k))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R+k)))
	*(*int32)(unsafe.Add(a, uint32(Q+k))) = aT
	u = N + 2
	if g&2147483646 != u {
		e = e + 8
		N = u
		goto v
	}
	if g&1 == 0 {
		goto c
	}
	S = u
	goto u
n:
	U = aX
	goto o
p:
	aY = m.G1
	V = 0
	if base.B2i32(aY == V)|base.B2i32(D == V) != 0 {
		goto w
	}
x:
	by = m.G1
	if by != 0 {
		goto y
	}
	if c == d {
		goto d
	}
	ah = d + 4
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	bA = Fn9032(m, c, bz)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	if j <= 0 {
		goto e
	}
	ai = 12
	aj = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+ai)))
	al = 8
	am = *(*int32)(unsafe.Add(a, uint32(c+al)))
	an = *(*int32)(unsafe.Add(a, uint32(d+al)))
	ao = 0
	if j != 1 {
		goto z
	}
	au = ao
A:
	r = au << 2
	bF = *(*int32)(unsafe.Add(a, uint32(r+an)))
	*(*int32)(unsafe.Add(a, uint32(am+r))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r+ak)))
	*(*int32)(unsafe.Add(a, uint32(r+aj))) = bG
e:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
d:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH != 0 {
		goto B
	}
	av = -5
C:
	aw = av
D:
	ax = aw
	goto q
w:
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	X = v
	Y = v
F:
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	Z = v
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	w = X
	o = Y
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	z = w
L:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)|base.B2i32(Z == ae) != 0 {
		goto M
	}
f:
	bn = m.G1
	if bn == 0 {
		goto N
	}
g:
	bx = m.G1
	if bx == 1 {
		goto s
	}
	goto x
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = a4
	Y = a5
	goto F
O:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = o
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	goto g
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Z = bc
	goto H
I:
	be = m.G0
	aa = be - 16
	m.G0 = aa
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.B2i32(bf == 0)
	o = aa
	goto J
K:
	if w != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab == 0 {
		goto P
	}
	h = ab
Q:
	if h == 0 {
		p = h
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[12]))
	if bi != 0 {
		p = h
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+328)))
	ad = bj
R:
	z = ad
	goto L
a:
	m.StepsLeft = b - 1
	bk = Fn5645(m, p)
	a = m.M
	b = m.StepsLeft
	ad = bk
	goto R
P:
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	y = 0
	if x == y {
		p = y
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if ac == 0 {
		p = y
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	h = bh
	goto Q
M:
	i = 1
	af = 0
	m.StepsLeft = b - 1
	Fn5816(m, z, i, i, i, af, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == i {
		goto O
	}
	goto f
N:
	m.G0 = o + 16
	goto g
y:
	aw = n
	goto D
z:
	f = 0
	ap = ao
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = f + am
	ar = f + an
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB
	as = f + aj
	at = f + ak
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	q = 4
	bD = *(*int32)(unsafe.Add(a, uint32(ar+q)))
	*(*int32)(unsafe.Add(a, uint32(aq+q))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(at+q)))
	*(*int32)(unsafe.Add(a, uint32(as+q))) = bE
	A = ap + 2
	if j&2147483646 != A {
		f = f + 8
		ap = A
		goto S
	}
	if j&1 == 0 {
		goto e
	}
	au = A
	goto A
B:
	av = 0
	goto C
r:
	m.StepsLeft = b
	return ax
}
func Fn8826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, d, w, x, y, z, e, c, h, k, A, B int32
	var C, D, E, F, G, l, H, n, I, J, i, K, j, f, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y int32
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	c = l1
	h = l2
	k = l3
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	j = c
	f = k
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	q = e
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = w
	c = x
	h = y
	k = z
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	n = c + 16
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if I&32 != 0 {
		goto k
	}
	i = n
l:
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = i + K
	f = i
	goto f
k:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	i = J
	goto l
g:
	p = 0
	m.StepsLeft = b - 1
	N = Fn9036(m, e, f, j, f, h, p)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	q = N
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn8838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aa, ab, ac, ad, ae, p, af, ag, ah, f, B, C, ai, aj, ak int32
	var al, am, an, ao, D, ap, aq, q, E, r, s, ar, F, t, as, at int32
	var au, av, aw, d, ax, ay, az, aA, aB, aC, u, g, h, i, G, H int32
	var aD, aE, aF, aG, aH, aI, aJ, v, aK, aL, w, I, aM, aN, aO, j int32
	var k, x, aP, J, K, aQ, aR, c, aS, aT, L, l, n, y, aU, N int32
	var O, P, aV, Q, R, S, T, aW, U, aX, aY, V, W, X, Y, aZ int32
	var a0, a1, a2, a3, a4, e, a5, a6, a7, Z, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, A, bg, bh, bi int32
	o = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	f = l0
	B = o
	C = o
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	D = o
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	r = B
	s = C
i:
	ar = m.G1
	F = 0
	if base.B2i32(ar == F)|base.B2i32(D == F) != 0 {
		goto j
	}
	z = f
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = af
	B = ah
	C = ag
	goto e
m:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	D = ao
	goto g
h:
	aq = m.G0
	q = aq - 16
	m.G0 = q
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	r = E
	s = q
	goto i
j:
	t = 0
	as = m.G1
	if as == 2 {
		goto n
	}
	u = r
	g = f
	h = 6
	i = 424
	G = t
	H = t
o:
	aD = m.G1
	if aD == 2 {
		goto p
	}
	v = t
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	j = u
	k = G
	x = H
s:
	aP = m.G1
	J = 0
	if base.B2i32(aP == J)|base.B2i32(v == J) != 0 {
		goto t
	}
	c = j
u:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if c&3 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&31 != 26 {
		goto a
	}
	if l&127002 == 53274 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l & -131078
	O = l
	P = L
w:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	Q = O
	R = P
	S = base.B2i32(aV&64 == 0)
x:
	if S != 0 {
		goto y
	}
	T = 1
z:
	if T != 0 {
		goto A
	}
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		goto m
	}
	z = Z
	goto k
n:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = ax
	g = aC
	h = ay
	i = az
	G = aA
	H = aB
	goto o
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Y
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	Z = 0
	goto b
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	v = aJ
	goto q
r:
	aL = m.G0
	w = aL - 16
	m.G0 = w
	I = 12
	aM = *(*int32)(unsafe.Add(a, uint32(u+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+I)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	j = aO
	k = w
	x = w + I
	goto s
t:
	K = 1
	m.StepsLeft = b - 1
	aQ = Fn5662(m, j, g, h, K, i, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == K {
		V = j
		W = h
		X = i
		Y = 0
		goto c
	}
	c = aQ
	goto u
v:
	Q = h
	R = i
	S = g
	goto x
a:
	n = int32(uint32(L-12) >> 2)
	y = 127
	aU = base.B2i32(uint32(n) < uint32(y))
	if uint32(n) < uint32(y) {
		goto D
	}
	N = y
E:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = N<<19 | 1610612736
	O = aU
	P = n
	goto w
D:
	N = n
	goto E
y:
	T = aS
	goto z
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(v == 1) != 0 {
		goto F
	}
G:
	goto B
F:
	m.StepsLeft = b - 1
	Fn5663(m, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aX = m.G1
	if aX == U {
		V = c
		W = Q
		X = R
		Y = U
		goto c
	}
	goto G
C:
	m.G0 = k + 16
	Z = c
	goto b
l:
	base.MemoryFill(m, z+12, int32(0), int32(408))
	m.G0 = s + 16
	m.StepsLeft = b
	return z
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, c, y, z, A, B, C, e, f, g, h, i int32
	var D, E, F, G, H, I, J, j, K, n, L, N, k, O, P, Q int32
	var R, S, T, U, V, l, W, X, Y, Z, aa, ab, ac, ad, o, ae int32
	var af, ag, ah, ai, aj, ak, p, al, am, an, ao, ap, q, aq, ar, r int32
	var s, as, at, au, av, aw, ax, d, ay, az, aA int32
	t = m.G1
	if t == 2 {
		goto b
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = 0
e:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(j == n) != 0 {
		goto f
	}
	k = e
g:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(j == 1) != 0 {
		goto h
	}
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	m.StepsLeft = b
	return
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 20
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = y
	f = z
	g = A
	h = B
	i = C
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = J
	goto e
f:
	m.StepsLeft = b - 1
	L = Fn8835(m, e, f, g, h, i)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		r = e
		s = 0
		goto a
	}
	k = L
	goto g
h:
	P = m.G1
	if P == 2 {
		goto k
	}
	l = k
l:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto m
	}
	o = 0
n:
	if base.B2i32(W == 0)|base.B2i32(o == 0) != 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
r:
	q = 1
	aq = m.G1
	if aq == q {
		r = k
		s = q
		goto a
	}
	goto i
k:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
	goto l
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + p
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + p
	goto r
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = ad
	goto n
o:
	m.StepsLeft = b - 1
	Fn5297(m, l, 6, 10)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, s, t, u, v, w, x, o, p, j, y, z, A, h, d int32
	var B, C, D, E, F, G, q, r, k, H, I, J, K, L, e, l int32
	var N, i, O, f, n, P int32
	g = 0
	c = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	switch s {
	case 0:
		goto i
	case 1, 2:
		goto j
	default:
		f = g
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		n = 4
		goto d
	}
a:
	m.StepsLeft = b
	return f
d:
	P = *(*int32)(unsafe.Add(a, uint32(c+n)))
	c = P
	goto h
f:
	n = 8
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 1024 {
		goto f
	}
	f = g
	goto a
n:
	j = l2 + 52
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c+24)))
	h = 0
	d = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	switch B {
	case 0:
		goto p
	case 1, 2:
		goto q
	default:
		e = h
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		l = 4
		goto e
	}
b:
	i = e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	m.StepsLeft = b
	return i
j:
	if l1 != 0 {
		goto u
	}
	p = c
v:
	f = p
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if base.I32_popcnt(o) != 1 {
		f = g
		goto a
	}
	switch base.I32_ctz(o) {
	case 0, 2, 3:
		n = 24
		goto d
	case 1:
		goto n
	default:
		f = g
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x <= 0 {
		f = g
		goto a
	}
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(t) <= uint32(u) {
		f = g
		goto a
	}
	if l1 == 0 {
		goto w
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if v&1 != 0 {
		goto x
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2+52))))
	if w&1 != 0 {
		f = g
		goto a
	}
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b
	return c
u:
	p = 0
	goto v
e:
	N = *(*int32)(unsafe.Add(a, uint32(d+l)))
	d = N
	goto o
g:
	l = 8
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if L == 1024 {
		goto g
	}
	e = h
	goto b
y:
	k = l2 + 52
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	J = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	K = Fn8959(m, J, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	i = K
	goto c
q:
	if l1 != 0 {
		goto z
	}
	r = d
A:
	e = r
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if base.I32_popcnt(q) != 1 {
		e = h
		goto b
	}
	switch base.I32_ctz(q) {
	case 0, 2, 3:
		l = 24
		goto e
	case 1:
		goto y
	default:
		e = h
		goto b
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if G <= 0 {
		e = h
		goto b
	}
	goto g
p:
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(C) <= uint32(D) {
		e = h
		goto b
	}
	if l1 == 0 {
		goto B
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if E&1 != 0 {
		goto C
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2+52))))
	if F&1 != 0 {
		e = h
		goto b
	}
	i = d
	goto c
B:
	i = d
	goto c
C:
	i = d
	goto c
z:
	r = 0
	goto A
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, e, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, i, H, n, I, J, d, K int32
	var o, L, N, O, P, Q, R, h, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	i = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	d = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = u
	g = v
	c = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	I = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	d = I
	goto h
i:
	if 0 < d {
		goto k
	}
	if -2 < d {
		goto l
	}
	o = g - f + (d ^ -1)
m:
	m.StepsLeft = b
	return o
k:
	m.StepsLeft = b
	return d
l:
	o = 1
	goto m
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, y, d, f, g, h int32
	var k, z, A, B, C, D, E, F, l, G, H, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 20
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = u
	f = v
	g = w
	h = x
	k = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(d+56)))
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, g, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9031(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var h, d, n, o, p, e, q, f, c, g, i, r, s, j, t, u int32
	var k, l, v, w, x, y int32
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d <= h {
		goto a
	}
	n = d & 3
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 4 <= uint32(d) {
		goto b
	}
	t = h
c:
	u = t << 2
	k = p + u
	l = u + o
	v = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	x = 4
	y = v - 1
	if y != 0 {
		k = k + x
		l = l + x
		v = y
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	e = 0
	q = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + p
	c = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	g = e + o
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	i = 4
	*(*int32)(unsafe.Add(a, uint32(f+i))) = c
	*(*int32)(unsafe.Add(a, uint32(g+i))) = c
	r = 8
	*(*int32)(unsafe.Add(a, uint32(f+r))) = c
	*(*int32)(unsafe.Add(a, uint32(g+r))) = c
	s = 12
	*(*int32)(unsafe.Add(a, uint32(f+s))) = c
	*(*int32)(unsafe.Add(a, uint32(g+s))) = c
	j = q + i
	if d&2147483644 != j {
		e = e + 16
		q = j
		goto e
	}
	if n == 0 {
		goto a
	}
	t = j
	goto c
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, q, r, s, b, t, u, v, w, x, y, z, e, g, h int32
	var f, i, j, k, A, B, C, D, E, F, G, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, c, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	g = l1
	h = l2
	f = l3
	i = l4
	j = l5
	k = l6
b:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto c
	}
	l = 0
d:
	if base.B2i32(A == 0)|base.B2i32(l == 0) != 0 {
		goto e
	}
	n = e
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 28
	s = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = t
	g = u
	h = v
	f = w
	i = x
	j = y
	k = z
	goto b
h:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 28
	m.StepsLeft = d
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	m.StepsLeft = d - 1
	I = Fn9046(m, e, g, h, f, f, i, j, k)
	a = m.M
	d = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto h
	}
	n = I
	goto f
g:
	m.StepsLeft = d
	return n
}
func Fn9090(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, N, O, P, Q, R, v, S, T, j, w, U, V, W, X, Y int32
	var Z, aa, x, ab, ac, y, ad, f, z, ae, af, ag, ah, A, g, ai int32
	var aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, b, k, h, B int32
	var C, D, E, au, av, aw, ax, ay, az, aA, n, aB, aC, o, aD, aE int32
	var aF, p, i, q, r, aG, F, aH, aI, aJ, aK, aL, s, t, u, aM int32
	var G, aN, aO, H, I, J, K, aP, aQ, aR, aS, aT, aU, e, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, a6, a7, a8 int32
	l = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	j = l0
	w = l
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	x = l
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	f = w
	z = l
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
k:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(x == A) != 0 {
		goto l
	}
a:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = S
	w = T
	goto e
o:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = c
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto g
h:
	ac = m.G0
	y = ac - 16
	m.G0 = y
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	f = y
	z = base.B2i32(ad == 4323)
	goto i
j:
	if z != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+11))))
	if ag&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25304023
	goto k
l:
	g = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	b = j
	k = 25266063
	h = f
	B = g
	C = g
	D = g
	E = g
q:
	au = m.G1
	if au == 2 {
		goto r
	}
	n = g
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	p = B
	i = C
	q = D
	r = E
u:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(n == F) != 0 {
		goto v
	}
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	s = b
	t = k
	u = h
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
b:
	aY = m.G1
	if aY == 1 {
		goto o
	}
	goto a
p:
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
	b = an
	k = ao
	h = ap
	B = at
	C = aq
	D = ar
	E = as
	goto q
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 28
	goto b
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	n = aA
	goto s
t:
	aC = m.G0
	o = aC - 272
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+268)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	p = aF
	i = o
	q = aE
	r = aD
	goto u
v:
	m.StepsLeft = c - 1
	Fn9028(m, i, 256, q, r, p, k, h)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = b
		I = k
		J = h
		K = 0
		goto c
	}
	goto w
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+120)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+124)))
	s = aL
	t = aJ
	u = aK
	goto y
z:
	m.StepsLeft = c - 1
	Fn8793(m, t, u, s, i)
	a = m.M
	c = m.StepsLeft
	G = 1
	aN = m.G1
	if aN == G {
		H = s
		I = t
		J = u
		K = G
		goto c
	}
	goto A
B:
	m.G0 = i + 272
	goto b
m:
	m.G0 = f + 16
	goto n
}
func Fn9098(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var e, v, o, g, w, b, x, y, p, h, i, j, k, l, n, q int32
	var r, s, t, f, u, c int32
	e = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if v&1 != 0 {
		c = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if o == 0 {
		h = -1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 1 {
		c = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b != x {
		c = e
		goto a
	}
	if 255 < uint32(b) {
		h = b
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(b)>>3)+8))))
	if int32(uint32(y)>>(uint(b&7)%32))&1 != 0 {
		goto c
	}
	p = b
d:
	h = p
b:
	i = l0 + 8
	j = h
	k = 0
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l != 0 {
		goto f
	}
	f = j
g:
	u = k + 8
	if u != 256 {
		i = i + 1
		j = f
		k = u
		goto e
	}
	if f == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	c = 1
a:
	m.StepsLeft = d
	return c
c:
	p = -1
	goto d
f:
	n = l - 1
	if l&n != 0 {
		c = e
		goto a
	}
	if j != -1 {
		c = e
		goto a
	}
	q = 85
	r = int32(uint32(n)>>1)&q + n&q
	s = 51
	t = int32(uint32(r)>>2)&s + r&s
	f = k + (int32(uint32(t)>>4) + t&7)
	goto g
h:
	m.StepsLeft = d
	return 0
}
func Fn9115(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, O, P, Q, R, S, v, T, U, j, w, V, W, X, Y, Z int32
	var aa, ab, x, ac, ad, y, ae, f, z, af, ag, ah, A, ai, B, g int32
	var aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au, b, k, h int32
	var C, D, E, F, av, aw, ax, ay, az, aA, aB, n, aC, aD, o, aE int32
	var aF, aG, p, i, q, r, aH, G, aI, aJ, aK, aL, aM, s, t, u int32
	var aN, H, aO, aP, I, J, K, L, aQ, aR, aS, aT, aU, aV, e, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, N, a7, a8, a9 int32
	l = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	j = l0
	w = l
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	x = l
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	f = w
	z = l
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(x == B) != 0 {
		goto l
	}
a:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = T
	w = U
	goto e
o:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	m.StepsLeft = c
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	x = ab
	goto g
h:
	ad = m.G0
	y = ad - 16
	m.G0 = y
	ae = *(*int32)(unsafe.Add(a, _consts[69]))
	f = y
	z = base.B2i32(ae == 4323)
	goto i
j:
	if z != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	A = 18874368
	if ah&A != A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	goto k
l:
	g = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	b = j
	k = 25266023
	h = f
	C = g
	D = g
	E = g
	F = g
q:
	av = m.G1
	if av == 2 {
		goto r
	}
	n = g
s:
	aC = m.G1
	if aC == 0 {
		goto t
	}
	p = C
	i = D
	q = E
	r = F
u:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(n == G) != 0 {
		goto v
	}
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	s = b
	t = k
	u = h
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
b:
	aZ = m.G1
	if aZ == 1 {
		goto o
	}
	goto a
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 28
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = ao
	k = ap
	h = aq
	C = au
	D = ar
	E = as
	F = at
	goto q
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = L
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 28
	goto b
r:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = aB
	goto s
t:
	aD = m.G0
	o = aD - 272
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+268)) = h
	aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+36)))
	p = aG
	i = o
	q = aF
	r = aE
	goto u
v:
	m.StepsLeft = c - 1
	Fn9028(m, i, 256, q, r, p, k, h)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		I = b
		J = k
		K = h
		L = 0
		goto c
	}
	goto w
x:
	aK = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+120)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+124)))
	s = aM
	t = aK
	u = aL
	goto y
z:
	m.StepsLeft = c - 1
	Fn8793(m, t, u, s, i)
	a = m.M
	c = m.StepsLeft
	H = 1
	aO = m.G1
	if aO == H {
		I = s
		J = t
		K = u
		L = H
		goto c
	}
	goto A
B:
	m.G0 = i + 272
	goto b
m:
	m.G0 = f + 16
	goto n
}
func Fn9128(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, aE, g int32
	var aF, aG, J, q, aH, aI, aJ, aK, aL, r, aM, aN, aO, e, K, s int32
	var aP, aQ, aR, aS, aT, aU, aV, t, aW, aX, u, aY, L, aZ, a0, v int32
	var a1, a2, N, a3, O, a4, P, Q, a5, a6, a7, a8, a9, ba, w, bb int32
	var bc, bd, R, be, h, bf, x, bg, bh, bi, bj, bk, S, bl, bm, c int32
	var T, bn, bo, bp, bq, br, bs, bt, y, bu, U, V, W, z, bv, bw int32
	var bx, A, by, X, bz, bA, i, bB, bC, Y, bD, Z, j, bE, aa, ab int32
	var bF, bG, bH, bI, bJ, bK, ac, bL, bM, bN, ad, ae, bO, f, bP, af int32
	var bQ, k, bR, bS, bT, bU, bV, l, bW, bX, bY, bZ, n, B, ag, ah int32
	var b0, b1, b2, b3, b4, b5, b6, C, b7, b8, b9, ai, ca, cb, o, D int32
	var cc, aj, cd, ce, E, cf, ak, cg, F, G, ch, al, ci, am, an, ao int32
	var ap, cj, ck, cl, cm, cn, co, p, cp, cq, cr, cs, H, I, ct, cu int32
	var cv, cw, cx, aq, cy, cz, cA, cB, cC int32
	ar = m.G1
	if ar == 2 {
		goto j
	}
	d = l0
k:
	ay = m.G1
	if ay == 2 {
		goto l
	}
	g = 0
m:
	aF = m.G1
	if aF|d != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
j:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = ax
	goto k
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = I
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aq
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = H
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aq
	m.StepsLeft = b
	return
l:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	g = aE
	goto m
n:
	aG = m.G1
	J = 0
	if base.B2i32(aG == J)|base.B2i32(g == J) != 0 {
		goto p
	}
	h = d
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	f = h
s:
	bP = m.G1
	if bP == 0 {
		goto t
	}
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	goto o
p:
	q = 0
	aH = m.G1
	if aH == 2 {
		goto x
	}
	e = d
	K = q
	s = q
y:
	aP = m.G1
	if aP == 2 {
		goto z
	}
	t = q
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	u = K
C:
	aY = m.G1
	L = 0
	if base.B2i32(aY == L)|base.B2i32(t == L) != 0 {
		goto D
	}
	v = s
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
	O = e
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G1
	if be == 1 {
		H = d
		I = 0
		goto a
	}
	h = R
	goto q
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = aM
	K = aO
	s = aN
	goto y
f:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	R = 0
	goto e
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = aV
	goto A
B:
	m.StepsLeft = b - 1
	aX = Fn12754(m, e)
	a = m.M
	b = m.StepsLeft
	u = aX
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn4682(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		P = s
		Q = 0
		goto f
	}
	v = aZ
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn9601(m, e, u, v)
	a = m.M
	b = m.StepsLeft
	N = 1
	a3 = m.G1
	if a3 == N {
		P = v
		Q = N
		goto f
	}
	O = a2
	goto G
H:
	R = O
	goto e
r:
	x = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	c = h
	T = x
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	y = x
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	W = x
	z = T
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	A = z
P:
	by = m.G1
	X = 0
	if base.B2i32(by == X)|base.B2i32(y == X) != 0 {
		goto Q
	}
	i = c
R:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto S
	}
	Z = i
T:
	j = Z
b:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = 1
	bO = m.G1
	if bO == ae {
		H = h
		I = ae
		goto a
	}
	f = ad
	goto s
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	bm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = bl
	T = bm
	goto J
h:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ab
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = A
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	ad = 0
	goto g
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	y = bt
	goto L
M:
	U = c & 3
	if c == 0 {
		goto c
	}
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&16415 != 16389 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V & -16411
c:
	W = base.B2i32(c == 0)
	z = U
	goto N
O:
	if W != 0 {
		j = c
		goto b
	}
	if z != 0 {
		j = c
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw&8 != 0 {
		j = c
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = Fn9557(m, c, A)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aa = c
		ab = 0
		goto h
	}
	i = bz
	goto R
S:
	m.StepsLeft = b - 1
	bC = Fn7679(m, i)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bD = m.G1
	if bD == Y {
		aa = i
		ab = Y
		goto h
	}
	Z = bC
	goto T
U:
	ad = j
	goto g
t:
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(af+556))) = f
	*(*int32)(unsafe.Add(a, uint32(af+552))) = f
	goto u
v:
	k = 0
	bR = m.G1
	if bR == 2 {
		goto V
	}
	n = f
	B = k
	ag = k
	ah = k
W:
	b0 = m.G1
	if b0 == 2 {
		goto X
	}
	C = k
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	o = ag
	D = ah
aa:
	cc = m.G1
	aj = 0
	if base.B2i32(cc == aj)|base.B2i32(C == aj) != 0 {
		goto ab
	}
	E = B
ac:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
	F = n
	G = o
ae:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
d:
	cs = m.G1
	if cs == 1 {
		H = f
		I = 2
		goto a
	}
	goto w
V:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = bW
	B = bZ
	ag = bX
	ah = bY
	goto W
i:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ap
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = an
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto d
X:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	C = b6
	goto Y
Z:
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+36)))
	ai = *(*int32)(unsafe.Add(a, uint32(b9+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = cb
	D = ca
	goto aa
ab:
	m.StepsLeft = b - 1
	cd = Fn9608(m, n)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		am = n
		an = B
		ao = o
		ap = 0
		goto i
	}
	E = cd
	goto ac
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(o+D<<2-20)))
	m.StepsLeft = b - 1
	cg = Fn7187(m, ak)
	a = m.M
	b = m.StepsLeft
	F = ak
	G = cg
	goto ae
af:
	m.StepsLeft = b - 1
	Fn7158(m, F, E, G)
	a = m.M
	b = m.StepsLeft
	al = 1
	ci = m.G1
	if ci == al {
		am = F
		an = E
		ao = G
		ap = al
		goto i
	}
	goto d
	goto d
}
func Fn9138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, y, T, U, z, s, V, W, X, Y, Z, aa int32
	var ab, A, ac, ad, i, c, j, ae, B, k, af, ag, ah, ai, aj, t int32
	var ak, al, am, e, C, D, an, ao, ap, aq, ar, as, at, f, au, av int32
	var E, F, d, G, g, aw, ax, ay, H, az, aA, u, aB, l, aC, h int32
	var aD, aE, I, aF, n, aG, J, aH, o, aI, aJ, aK, v, aL, w, aM int32
	var aN, aO, p, q, r, aP, aQ, aR, aS, aT, aU, x, aV, aW, aX, K int32
	var aY, L, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, N, a9, ba, bb int32
	O = m.G1
	if O == 2 {
		goto d
	}
	z = l0
	s = l1
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	A = 0
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	c = z
	j = s
i:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(A == B) != 0 {
		goto j
	}
	L = j
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = T
	s = U
	goto e
m:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = j
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = ab
	goto g
h:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	c = i
	j = i + 12
	goto i
j:
	k = 0
	af = m.G1
	if af == 2 {
		goto n
	}
	e = j
	C = k
	D = k
o:
	an = m.G1
	if an == 2 {
		goto p
	}
	f = k
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	d = C
	G = k
	g = D
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
u:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(f == H) != 0 {
		goto v
	}
	u = d
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
y:
	l = u
z:
	aC = m.G1
	if aC != 0 {
		goto A
	}
	h = g + 12
B:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	n = l
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
	o = n
F:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	aK = m.G1
	if aK == 0 {
		goto I
	}
	v = o
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
	w = v
L:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		goto m
	}
	L = K
	goto k
n:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e = ak
	C = al
	D = am
	goto o
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = r
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	K = 0
	goto b
p:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto q
r:
	av = m.G0
	E = av - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	d = F
	G = base.B2i32(F == 0)
	g = E
	goto s
t:
	if G != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax&31 == 5 {
		l = d
		goto z
	}
c:
	goto u
v:
	m.StepsLeft = b - 1
	az = Fn7699(m, d, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		p = e
		q = d
		r = 0
		goto a
	}
	u = az
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	goto y
A:
	h = e
	goto B
C:
	m.StepsLeft = b - 1
	aE = Fn9659(m, l, h)
	a = m.M
	b = m.StepsLeft
	I = 1
	aF = m.G1
	if aF == I {
		p = h
		q = l
		r = I
		goto a
	}
	n = aE
	goto D
E:
	if n != 0 {
		v = n
		goto J
	}
	J = *(*int32)(unsafe.Add(a, _consts[44]))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aH != 0 {
		w = J
		goto L
	}
	o = J
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, o, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		p = h
		q = o
		r = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = g + 16
	K = v
	goto b
M:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		p = h
		q = w
		r = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return a2
}
func Fn9158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var G, h, c, i, r, d, s, t, u, j, v, k, w, l, H, n int32
	var e, x, y, z, A, o, f, g, p, B, C, D, E, F, q int32
	if l2 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = l0
	c = l1
	i = l2
	r = G
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if uint32(d-91) < 4294967270 {
		goto f
	}
	s = d | 32
g:
	if base.I32_extend8_s(r) == s {
		goto h
	}
	y = h
	z = c
	A = i
	o = d
i:
	if o == 95 {
		goto b
	}
	if o&255 == 45 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return q
a:
	goto j
f:
	s = d
	goto g
h:
	t = h
	u = c
	j = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	if j == v {
		q = v
		goto a
	}
	k = 1
	w = j - k
	l = t + k
	H = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	n = u + k
	e = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if uint32(e-91) < 4294967270 {
		goto l
	}
	x = e | 32
m:
	if H == x {
		t = l
		u = n
		j = w
		goto k
	}
	y = l
	z = n
	A = w
	o = e
	goto i
l:
	x = e
	goto m
b:
	f = y
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f + 1
	p = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 4294967269 < uint32(p&-33-91) {
		f = g
		goto c
	}
	if 4294967285 < uint32(p-58) {
		f = g
		goto c
	}
	B = p & 255
	if B == 95 {
		goto n
	}
	if B != 45 {
		m.StepsLeft = a
		return 0
	}
n:
	C = 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		q = C
		goto a
	}
	E = 1
	F = A - E
	if F != 0 {
		h = g
		c = z + E
		i = F
		r = D
		goto e
	}
	q = C
	goto a
}
func Fn9168(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, ae, af, ag, ah, ai, I, aj, ak, q, r, al, am, an, ao, ap int32
	var aq, ar, s, as, J, h, at, au, av, aw, ax, t, ay, az, aA, u int32
	var i, v, aB, aC, aD, aE, aF, aG, aH, j, aI, K, L, aJ, aK, b int32
	var aL, aM, k, aN, aO, N, aP, d, aQ, e, aR, O, w, aS, aT, aU int32
	var P, aV, aW, x, y, z, A, aX, aY, aZ, a0, a1, a2, B, a3, a4 int32
	var a5, Q, a6, C, a7, l, a8, a9, ba, bb, bc, f, bd, be, bf, bg int32
	var bh, D, E, n, R, S, bi, bj, bk, bl, bm, bn, bo, T, bp, bq int32
	var F, U, br, bs, bt, G, H, bu, V, bv, bw, W, bx, by, bz, bA int32
	var bB, bC, bD, g, bE, bF, bG, X, Y, bH, o, bI, Z, bJ, bK, aa int32
	var ab, ac, bL, bM, bN, bO, bP, bQ, ad, bR, bS, bT int32
	p = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = p
	r = p
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	s = p
h:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(s == J) != 0 {
		goto i
	}
	C = r
j:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto k
	}
	o = q
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	q = aj
	r = ak
	goto f
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ac
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	m.StepsLeft = c
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto h
i:
	h = 0
	at = m.G1
	if at == 2 {
		goto n
	}
	u = h
	i = h
	v = h
o:
	aB = m.G1
	if aB == 2 {
		goto p
	}
	j = h
q:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(j == K) != 0 {
		goto r
	}
	b = u
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	k = v
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	d = i
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	w = d
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	P = w
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		ab = r
		ac = 0
		goto b
	}
	C = Q
	goto j
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ay
	i = aA
	v = az
	goto o
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = A
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	Q = 0
	goto c
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto q
r:
	L = 1
	m.StepsLeft = c - 1
	aJ = Fn5677(m, L, 280)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == L {
		x = u
		y = i
		z = v
		A = 0
		goto a
	}
	b = aJ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	k = aM
	goto u
v:
	m.StepsLeft = c - 1
	aO = Fn5838(m, 76)
	a = m.M
	c = m.StepsLeft
	N = 1
	aP = m.G1
	if aP == N {
		x = b
		y = i
		z = k
		A = N
		goto a
	}
	d = aO
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	aR = k | 63
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	O = b + 248
	m.StepsLeft = c - 1
	Fn9204(m, O)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	w = O
	goto y
z:
	m.StepsLeft = c - 1
	aT = Fn8426(m)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		x = b
		y = w
		z = k
		A = 2
		goto a
	}
	P = aT
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	m.StepsLeft = c - 1
	aW = Fn4674(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	Q = b
	goto c
k:
	l = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	D = l
	E = 16
	n = 27873932
	R = l
	S = l
D:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	T = l
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	G = R
	H = S
H:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(T == V) != 0 {
		goto I
	}
	W = n
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bH = m.G1
	if bH == Y {
		ab = C
		ac = Y
		goto b
	}
	o = X
	goto l
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = bd
	E = be
	n = bf
	R = bh
	S = bg
	goto D
L:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	X = 0
	goto d
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	T = bo
	goto F
G:
	bq = m.G0
	F = bq - 16
	m.G0 = F
	m.StepsLeft = c - 1
	U = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = U
	br = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+328)))
	G = bt
	H = F
	goto H
I:
	m.StepsLeft = c - 1
	bv = Fn5676(m, G, D, E, n)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto L
	}
	W = bv
	goto J
K:
	m.G0 = H + 16
	X = W
	goto d
m:
	Z = o + 20
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bJ&1 != 0 {
		goto M
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bK
N:
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	m.StepsLeft = c
	return o
M:
	aa = Z
	goto N
}
func Fn9209(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, H, I, J, K, s, L, N, d, t, O, P, Q, R, S int32
	var T, U, n, V, W, f, X, u, v, Y, Z, aa, ab, ac, w, ad int32
	var ae, c, x, af, ag, ah, ai, aj, ak, al, e, am, an, g, ao, y int32
	var ap, aq, ar, h, as, z, at, au, av, i, aw, ax, ay, az, o, aA int32
	var aB, j, k, l, aC, aD, aE, aF, aG, aH, A, aI, aJ, aK, aL, aM int32
	var aN, p, aO, aP, q, aQ, B, aR, C, D, E, aS, aT, aU, aV, aW int32
	var aX, F, aY, aZ, a0 int32
	r = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	d = l0
	t = r
f:
	O = m.G1
	if O == 2 {
		goto g
	}
	n = r
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	f = t
j:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(n == u) != 0 {
		goto k
	}
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	p = f
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	q = d
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = L
	t = N
	goto f
c:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	m.StepsLeft = b
	return
g:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	n = U
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	f = W
	goto j
k:
	v = 0
	Y = m.G1
	if Y == 2 {
		goto r
	}
	c = f
	x = v
s:
	af = m.G1
	if af == 2 {
		goto t
	}
	e = v
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	g = x
w:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(e == y) != 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	h = g
A:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	i = h
E:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	ay = m.G1
	if ay == 0 {
		goto H
	}
	o = c
I:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
d:
	aL = m.G1
	if aL == 1 {
		C = d
		D = f
		E = 0
		goto c
	}
	goto l
r:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 8
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ad
	x = ae
	goto s
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	goto d
t:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c+152)))
	g = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn5732(m, g)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		j = c
		k = g
		l = 0
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c+260)))
	h = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn5732(m, h)
	a = m.M
	b = m.StepsLeft
	z = 1
	at = m.G1
	if at == z {
		j = c
		k = h
		l = z
		goto a
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, uint32(c+176)))
	i = av
	goto E
F:
	m.StepsLeft = b - 1
	Fn5732(m, i)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		j = c
		k = i
		l = 2
		goto a
	}
	goto G
H:
	az = *(*int32)(unsafe.Add(a, uint32(c+180)))
	o = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn5732(m, o)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		j = o
		k = i
		l = 3
		goto a
	}
	goto d
m:
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = base.B2i32(2 < uint32(aN))
	goto n
o:
	if p != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	q = aP
	goto p
q:
	m.StepsLeft = b - 1
	Fn5732(m, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	aR = m.G1
	if aR == B {
		C = q
		D = p
		E = B
		goto c
	}
	goto b
	goto b
}
func Fn9217(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, D, E, F, G, H, s, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, t, j, T, U, V, W, X, c, Y, Z, aa, ab, ac int32
	var k, l, f, u, v, ad, ae, af, ag, ah, ai, aj, w, ak, al, n int32
	var x, am, an, ao, o, p, ap, y, aq, ar, z, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, A, aC, g, aD, B, aE, aF, e, aG, aH int32
	var aI, aJ, aK, aL, C, aM, aN, aO int32
	var q int64
	r = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	i = r
c:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto d
	}
	t = r
e:
	if base.B2i32(K == 0)|base.B2i32(t == 0) != 0 {
		goto f
	}
	g = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = I
	i = J
	goto c
i:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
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
	j = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	k = h
	l = 28
	f = 27874124
	u = j
	v = j
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	w = j
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = u
	p = v
o:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(w == y) != 0 {
		goto p
	}
	z = f
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto i
	}
	g = A
	goto g
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = Y
	l = Z
	f = aa
	u = ac
	v = ab
	goto k
s:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	A = 0
	goto a
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = aj
	goto m
n:
	al = m.G0
	n = al - 16
	m.G0 = n
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	am = *(*int32)(unsafe.Add(a, uint32(x+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn5676(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	z = aq
	goto q
r:
	m.G0 = p + 16
	A = z
	goto a
h:
	B = g + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if aE&1 == 0 {
		goto t
	}
	e = B
u:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	m.StepsLeft = b
	return g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	e = aF
	goto u
}
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, g, h, k, x, y, z int32
	var A, B, C, D, l, E, F, c, G, d, e, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	g = l0
	h = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = h
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = u
	h = v
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	d = G
	e = c
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn10915(m, g, d, 2, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
}
func Fn9257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, c, G, H, I, J, k, l, s, t, K int32
	var L, N, O, P, Q, R, u, S, T, d, U, e, n, o, V, v int32
	var W, X, Y, Z, aa, f, ab, ac, ad, ae, g, p, q, r, af, ag int32
	var ah, ai, aj, ak, al, am, w, x, an, ao, y, ap, aq, ar, as, at int32
	var au, av, h, aw, ax, ay, z, az, A, aA, aB, aC, aD, aE, aF, aG int32
	var i, aH, aI, aJ int32
	j = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	k = l0
	l = l1
	s = j
	t = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	u = j
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	e = l
	n = s
	o = t
g:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(u == v) != 0 {
		goto h
	}
	A = e
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = G
	l = H
	s = J
	t = I
	goto c
k:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = R
	goto e
f:
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	e = U
	n = d + 12
	o = d
	goto g
h:
	W = m.G1
	if W == 2 {
		goto l
	}
	g = k
	p = e
	q = 1
	r = n
m:
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto n
	}
	w = 0
o:
	if base.B2i32(af == 0)|base.B2i32(w == 0) != 0 {
		goto p
	}
	y = g
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto k
	}
	A = z
	goto i
l:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ab
	p = ac
	q = ad
	r = ae
	goto m
s:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	z = 0
	goto a
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = am
	goto o
p:
	x = 0
	m.StepsLeft = b - 1
	an = Fn10930(m, g, p, q, r, 10, x)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto s
	}
	y = an
	goto q
r:
	z = y
	goto a
j:
	m.G0 = o + 16
	m.StepsLeft = b
	return A
}
func Fn9260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, y, e, f, g, h int32
	var k, z, A, B, C, D, E, F, l, G, H, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, d, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 20
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = u
	f = v
	g = w
	h = x
	k = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[72]))
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn11108(m, e, i, f, g, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9287(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, J, K, L, N, s, O, P, f, h, Q, R, S, T, U int32
	var V, W, i, X, t, j, Y, Z, aa, ab, ac, c, ad, ae, af, ag int32
	var ah, k, l, g, u, v, ai, aj, ak, al, am, an, ao, w, ap, aq int32
	var n, x, ar, as, at, o, p, au, y, av, aw, z, ax, ay, az, aA int32
	var aB, aC, aD, d, aE, aF, aG, A, aH, e, aI, B, aJ, aK, C, q int32
	var aL, aM, D, aN, aO, E, F, G, aP, aQ, aR, aS, aT, aU, H, aV int32
	var aW, aX int32
	_ = aM
	r = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	h = r
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	i = r
f:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(i == t) != 0 {
		goto g
	}
	e = f
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	q = h
j:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = O
	h = P
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	m.StepsLeft = b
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
	j = 0
	Y = m.G1
	if Y == 2 {
		goto n
	}
	k = f
	l = 24
	g = 27874188
	u = j
	v = j
o:
	ai = m.G1
	if ai == 2 {
		goto p
	}
	w = j
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	o = u
	p = v
s:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(w == y) != 0 {
		goto t
	}
	z = g
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		E = f
		F = h
		G = 0
		goto a
	}
	e = A
	goto h
n:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ad
	l = ae
	g = af
	u = ah
	v = ag
	goto o
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	A = 0
	goto b
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	w = ao
	goto q
r:
	aq = m.G0
	n = aq - 16
	m.G0 = n
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x+28)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	o = at
	p = n
	goto s
t:
	m.StepsLeft = b - 1
	av = Fn5676(m, o, k, l, g)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto w
	}
	z = av
	goto u
v:
	m.G0 = p + 16
	A = z
	goto b
i:
	B = e + 20
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aJ&1 != 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aK
y:
	q = C
	goto j
x:
	C = B
	goto y
k:
	m.StepsLeft = b - 1
	aM = Fn9503(m, q, 27874260, 0)
	a = m.M
	b = m.StepsLeft
	D = 1
	aN = m.G1
	if aN == D {
		E = e
		F = q
		G = D
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return e
}
func Fn9338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, c, v, w, x, y, d, e, j, k, z int32
	var A, B, C, D, E, F, l, G, H, h, i, I, n, J, K, o int32
	var L, p, N, O, P, Q, R, S, f, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	e = l1
	j = g
	k = g
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = g
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v
	e = w
	j = y
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	h = H
	i = 0
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9511(m, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	if o != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	p = 1
l:
	m.StepsLeft = b
	return p
k:
	p = i
	goto l
}
func Fn9348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, c, w, x, y, z, d, g, j, k, A int32
	var B, C, D, E, F, G, l, H, I, h, i, J, n, K, L, o int32
	var N, p, q, O, P, Q, R, S, T, e, U, V, W int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = f
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	h = j
	i = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = w
	g = x
	j = z
	k = y
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	h = I
	i = 0
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn7675(m, d, h)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	o = K
	goto h
i:
	if o != 0 {
		goto k
	}
	q = i
l:
	m.StepsLeft = b
	return q
k:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(p)
	q = p
	goto l
}
func Fn9349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aM, aN, aO, aP, aQ, u, aR, aS, aT, j, k, K, aU, aV, aW int32
	var aX, aY, aZ, a0, L, a1, a2, N, c, a3, O, a4, a5, a6, a7, a8 int32
	var a9, ba, l, bb, bc, bd, be, bf, bg, bh, bi, P, bj, bk, Q, bl int32
	var R, bm, bn, bo, bp, bq, S, br, bs, bt, bu, bv, T, bw, U, bx int32
	var by, n, v, f, d, V, W, bz, X, bA, Y, bB, Z, h, w, aa int32
	var x, o, p, q, ab, ac, ad, ae, af, y, z, A, B, r, ag, ah int32
	var ai, C, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var D, g, s, e, E, ax, bC, i, bD, ay, bE, az, bF, aA, F, aB int32
	var t, G, aC, aD, bG, aE, bH, aF, bI, aG, H, aH, aI, aJ, aK, aL int32
	var bJ, bK, bL, bM, bN, bO, I, bP, bQ, bR int32
	_ = bC
	J = 0
	aM = m.G1
	if aM == 2 {
		goto j
	}
	j = l0
	k = l1
	K = J
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	L = J
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	c = K
o:
	a3 = m.G1
	O = 0
	if base.B2i32(a3 == O)|base.B2i32(L == O) != 0 {
		goto p
	}
	U = j
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	j = aR
	k = aS
	K = aT
	goto k
s:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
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
	L = a0
	goto m
n:
	a2 = m.G0
	N = a2 - 16
	m.G0 = N
	c = N
	goto o
p:
	a4 = m.G1
	if a4 == 2 {
		goto t
	}
	l = j
u:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto v
	}
	P = 0
w:
	if base.B2i32(bb == 0)|base.B2i32(P == 0) != 0 {
		goto x
	}
	Q = l
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bw = m.G1
	if bw == 1 {
		goto s
	}
	U = T
	goto q
t:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	l = ba
	goto u
A:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + S
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = l
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + S
	T = 0
	goto a
v:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	P = bi
	goto w
x:
	m.StepsLeft = b - 1
	bj = Fn6011(m, l, 2934)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto A
	}
	Q = bj
	goto y
z:
	R = 1
	T = Q<<(uint(R)%32) | R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	n = c + 12
	v = 4
	f = 0
	d = n & 3
	switch d - 1 {
	case 0:
		goto B
	case 1:
		X = f
		goto b
	case 2:
		Y = f
		goto c
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(uint32(V*-862048943)>>15) | V*1520566272 ^ f
	t = c + 16
	G = int32(uint32(W*461845907)>>21) | W*967612416
	aC = 0
C:
	aD = 0
	switch aC - 1 {
	case 0:
		aF = aD
		goto d
	case 1:
		aE = aD
		goto e
	case 2:
		goto D
	default:
		aH = G
	}
E:
	aI = v ^ aH
	aJ = 16
	aK = (int32(uint32(aI)>>(uint(aJ)%32)) ^ aI) * -2048144789
	aL = (int32(uint32(aK)>>13) ^ aK) * -1028477387
	*(*int32)(unsafe.Add(a, uint32(k))) = by ^ (int32(uint32(aL)>>(uint(aJ)%32)) ^ aL)
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
f:
	aH = (aG ^ H - base.I32_rotl(H, int32(7))) * 461845907
	goto E
c:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Z = 3
	h = d << (uint(Z) % 32)
	w = (Y | bB) << (uint(h) % 32)
	aa = 4
	x = aa - d
	o = x << (uint(Z) % 32)
	p = n + x
	q = v - x
	if uint32(q) < uint32(aa) {
		g = p
		s = f
		e = q
		E = w
		goto g
	}
	ab = v + d
	if ab&4 == 0 {
		goto F
	}
	y = p
	z = f
	A = q
	B = w
G:
	if ab&-4 == 8 {
		g = y
		s = z
		e = A
		E = B
		goto g
	}
	r = y
	ag = z
	ah = A
	ai = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = int32(int64(C<<(uint(o)%32)) | int64(int32(uint32(aj)>>(uint(h)%32))))
	al = -862048943
	am = 15
	an = 1520566272
	ao = int32(int64(int32(uint32(ai)>>(uint(h)%32))) | int64(aj<<(uint(o)%32)))
	ap = int32(uint32(ao*al)>>(uint(am)%32)) | ao*an ^ ag
	aq = 461845907
	ar = 21
	as = 967612416
	at = int32(uint32(ak*al)>>(uint(am)%32)) | ak*an ^ (int32(uint32(ap*aq)>>(uint(ar)%32)) | ap*as)
	au = int32(uint32(at*aq)>>(uint(ar)%32)) | at*as
	av = 8
	aw = r + av
	D = ah - av
	if 3 < uint32(D) {
		r = aw
		ag = au
		ah = D
		ai = C
		goto H
	}
	g = aw
	s = au
	e = D
	E = C
g:
	ax = 0
	bC = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto I
	}
	i = d
J:
	switch i - 1 {
	case 0:
		az = ax
		goto h
	case 1:
		ay = ax
		goto i
	case 2:
		goto K
	default:
		aA = i
	}
L:
	F = int32(int64(aA<<(uint(o)%32)) | int64(int32(uint32(E)>>(uint(h)%32))))
	if uint32(e) < uint32(d) {
		aG = s
		H = F
		goto f
	}
	aB = F*1520566272 | int32(uint32(F*-862048943)>>15) ^ s
	t = g + i
	G = int32(uint32(aB*461845907)>>21) | aB*967612416
	aC = e - i
	goto C
b:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	Y = bA<<8 | X
	goto c
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	X = bz << 16
	goto b
F:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = int32(int64(int32(uint32(w)>>(uint(h)%32))) | int64(ac<<(uint(o)%32)))
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ f
	af = 4
	y = p + af
	z = int32(uint32(ae*461845907)>>21) | ae*967612416
	A = q - af
	B = ac
	goto G
I:
	i = e
	goto J
h:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = az | bF
	goto L
i:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	az = bE<<8 | ay
	goto h
K:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	ay = bD << 16
	goto i
d:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aG = G
	H = aF | bI
	goto f
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aF = bH<<8 | aE
	goto d
D:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	aE = bG << 16
	goto e
}
func Fn9452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, f, g, h, y, z, A int32
	var B, C, D, E, i, F, l, G, H, j, I, J, n, K, c, L int32
	var o, p, N, O, P, Q, R, S, k, T, U, V int32
	d = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	f = l0
	g = d
	h = d
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	i = d
e:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(i == l) != 0 {
		goto f
	}
	j = h
g:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(i == 1) != 0 {
		goto h
	}
	c = g
i:
	L = m.G1
	if L == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = v
	g = x
	h = w
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	i = E
	goto e
f:
	m.StepsLeft = b - 1
	G = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		o = h
		p = 0
		goto a
	}
	j = G
	goto g
h:
	m.StepsLeft = b - 1
	J = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	n = 1
	K = m.G1
	if K == n {
		o = j
		p = n
		goto a
	}
	c = J
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9453(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, i, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, j, E, F, h, G, H, k, I, c, J, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = f
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	c = e
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = u
	f = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = f
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	c = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 27875744
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9455(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, i, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, j, E, F, h, G, H, k, I, c, J, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = f
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	c = e
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = u
	f = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = f
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	c = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 27875752
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9457(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, i, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, j, E, F, h, G, H, k, I, c, J, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = f
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	c = e
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = u
	f = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = f
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	c = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 27875760
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, c, f, g, h, A int32
	var B, C, D, E, F, G, l, H, I, J, K, i, n, o, j, L int32
	var p, N, O, q, P, Q, R, S, T, U, V, e, W, X, Y int32
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	f = l1
	g = l2
	h = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = k
d:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = -1
	n = base.B2i32(J == int32(1)<<(uint(K)%32))
f:
	if n != 0 {
		goto g
	}
	o = 1
h:
	j = 0
	L = m.G1
	if base.B2i32(L == j)|base.B2i32(l == j) != 0 {
		goto i
	}
	p = j
j:
	if p != 0 {
		goto k
	}
	q = i
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = w
	f = x
	g = y
	h = z
	goto b
n:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	i = h
	n = h
	goto f
g:
	o = H
	goto h
i:
	p = o
	goto j
k:
	m.StepsLeft = b - 1
	N = Fn9467(m, c, f, g)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto n
	}
	q = N
	goto l
m:
	m.StepsLeft = b
	return q
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, s, t, u, v, d, w, x, y, z, g, h, e, n, A int32
	var B, C, D, E, F, G, o, H, I, c, i, j, J, p, k, K int32
	var L, q, N, O, P, Q, R, S, T, f, U, V, W int32
	l = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	g = l0
	h = l1
	e = l2
	n = l
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	o = l
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = h
	j = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = e
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = w
	h = x
	e = y
	n = z
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	o = G
	goto d
e:
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = c + 8
	j = c
	goto f
g:
	k = 0
	m.StepsLeft = b - 1
	K = Fn9519(m, g, 4483, k, i, k)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return q
}
func Fn9602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, n, ai, aj, ak, c, C, o, al, am, an int32
	var ao, ap, aq, ar, p, as, at, f, au, g, av, D, h, aw, q, d int32
	var E, F, G, H, r, I, J, K, s, L, N, ax, e, O, t, ay int32
	var P, u, az, aA, aB, aC, aD, Q, aE, aF, R, S, aG, aH, aI, aJ int32
	var aK, aL, aM, T, aN, aO, i, aP, v, U, aQ, aR, w, x, j, aS int32
	var V, aT, aU, y, aV, W, aW, aX, X, k, aY, aZ, a0, a1, a2, a3 int32
	var a4, Y, a5, a6, a7, z, a8, A, a9, ba, Z, bb, aa, bc, ab, ac int32
	var bd, be, bf, bg, bh, bi, B, bj, bk, bl int32
	l = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	c = l0
	C = l
	o = l
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	p = l
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	t = C
k:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(p == P) != 0 {
		goto l
	}
	A = o
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	aa = c
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ai
	C = ak
	o = aj
	goto g
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ab
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	m.StepsLeft = b
	return 0
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 0 {
		goto q
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av == 0 {
		e = g
		goto b
	}
	D = 3
	h = c + D
	if h&D == 0 {
		d = h
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aw == 0 {
		e = h
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		e = q
		goto b
	}
	d = q
a:
	E = d - 5
	F = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	r = F + G
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = r
		goto r
	}
	K = H
	s = r
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ax != 0 {
		K = N
		s = s + L
		goto s
	}
	e = N
b:
	O = e - c
t:
	t = O
	goto k
q:
	O = 0
	goto t
l:
	u = 0
	az = m.G1
	if az == 2 {
		goto u
	}
	R = u
	S = u
v:
	aG = m.G1
	if aG == 2 {
		goto w
	}
	T = u
x:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	i = S
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	x = R
	j = i
B:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(T == V) != 0 {
		goto C
	}
	y = x
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	X = j
F:
	k = X
c:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		ab = o
		ac = 0
		goto e
	}
	A = z
	goto m
u:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aF
	S = aE
	goto v
H:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	z = 0
	goto d
w:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = aM
	goto x
y:
	aO = *(*int32)(unsafe.Add(a, _consts[74]))
	i = aO
	goto z
A:
	if i != 0 {
		k = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	if !(0 <= v) {
		x = v
		j = 0
		goto B
	}
	U = v & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[76]))
	if U < aQ {
		goto I
	}
	w = 0
J:
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	z = w
	goto d
I:
	aR = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[77])))
	w = aR
	goto J
C:
	m.StepsLeft = b - 1
	aT = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto H
	}
	y = aT
	goto D
E:
	if y < 0 {
		k = j
		goto c
	}
	W = y & 16777215
	aW = *(*int32)(unsafe.Add(a, _consts[76]))
	if aW <= W {
		k = 0
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[77])))
	X = aX
	goto F
G:
	z = k
	goto d
n:
	m.StepsLeft = b - 1
	ba = Fn9601(m, c, t, A)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		ab = A
		ac = Z
		goto e
	}
	aa = ba
	goto o
p:
	m.StepsLeft = b
	return aa
}
func Fn9649(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, q, r, s, t, g, u, v, d, h, w, x, y, z, A int32
	var B, C, i, D, j, b, k, E, F, G, l, H, I, f, J, n int32
	var K, L, N, O, P, Q, R, o, S, T, U int32
	e = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	d = l0
	h = e
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = e
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	b = h
	k = e
g:
	E = m.G1
	if E == 0 {
		goto h
	}
i:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(i == l) != 0 {
		goto j
	}
	f = b
k:
	J = m.G1
	if J == 0 {
		goto l
	}
m:
	n = f
n:
	K = m.G1
	if K == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = u
	h = v
	goto c
p:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
	m.StepsLeft = c
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	b = j
	k = base.B2i32(j == 0)
	goto g
h:
	if k != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F&31 == 5 {
		n = b
		goto n
	}
a:
	goto i
j:
	m.StepsLeft = c - 1
	H = Fn7699(m, b, 5, 25251021, 3377)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto p
	}
	f = H
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto m
o:
	m.StepsLeft = c
	return n
}
func Fn9792(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, b, k, D, E, F, G, H int32
	var I, J, l, K, f, L, n, o, d, e, N, p, g, O, q, r int32
	var h, P, s, Q, R, t, u, S, T, U, V, W, X, Y, v, Z int32
	var aa, ab int32
	i = 0
	w = m.G1
	if w == 2 {
		goto d
	}
	b = l0
	k = i
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	l = i
g:
	K = m.G1
	if K != 0 {
		goto h
	}
	f = base.B2i32(b == 0)
i:
	L = m.G1
	if L == 0 {
		goto j
	}
	h = f
k:
	P = m.G1
	s = 0
	if base.B2i32(P == s)|base.B2i32(l == s) != 0 {
		goto l
	}
	t = b
m:
	u = t
n:
	S = m.G1
	if S == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = B
	k = C
	goto e
p:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = c
	return 0
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	l = J
	goto g
h:
	f = k
	goto i
j:
	if f != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&2048 != 0 {
		goto b
	}
	if n&16415 != 16389 {
		u = b
		goto n
	}
b:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	d = b + 4
a:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto q
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if N&8220 != 0 {
		goto r
	}
	q = e
s:
	r = q
t:
	h = r
	goto k
c:
	switch b {
	case 0:
		d = 28518452
		goto a
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	if b&1 != 0 {
		goto w
	}
	o = 28520028
x:
	d = o
	goto a
v:
	d = 28518448
	goto a
u:
	d = 28518444
	goto a
w:
	o = 28518380
	goto x
q:
	r = 0
	goto t
r:
	p = e
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(p+20)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if O&8220 != 0 {
		p = g
		goto y
	}
	q = g
	goto s
l:
	m.StepsLeft = c - 1
	Q = Fn9591(m, h, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto p
	}
	t = Q
	goto m
o:
	m.StepsLeft = c
	return u
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, g, h, d, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	g = l0
	h = l1
	d = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = w
	h = z
	d = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn9591(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn9834(m, g, h, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn9827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, k, u, v, c, g, w, x, y, z, A int32
	var B, C, d, D, l, E, F, e, G, H, n, I, f, J, K, L int32
	var h, i, N, O, P, Q, R, S, o, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	g = j
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	d = j
e:
	D = m.G1
	l = 0
	if base.B2i32(D == l)|base.B2i32(d == l) != 0 {
		goto f
	}
	e = g
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
	f = e
i:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 2) != 0 {
		goto j
	}
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = u
	g = v
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn9910(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = g
		i = 0
		goto a
	}
	e = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn9672(m, c, 0, e)
	a = m.M
	b = m.StepsLeft
	n = 1
	I = m.G1
	if I == n {
		h = e
		i = n
		goto a
	}
	f = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn9652(m, f, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		h = f
		i = 2
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return f
}
func Fn9841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, I, ai, aj, f, g, ak, al, am, an, ao, ap int32
	var aq, k, ar, J, h, as, at, au, av, aw, i, ax, ay, az, aA, aB int32
	var c, K, L, v, w, aC, aD, aE, aF, aG, aH, aI, l, aJ, N, n int32
	var o, aK, O, aL, P, aM, aN, d, aO, p, x, q, r, aP, Q, R int32
	var s, t, aQ, S, aR, aS, T, aT, U, y, aU, aV, V, aW, W, X int32
	var z, A, aX, aY, aZ, a0, Y, e, a1, Z, B, C, D, E, F, a2 int32
	var a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, aa, be, u, bf int32
	var bg, bh, bi, ab, bj, G, H, bk, bl, bm, bn, bo, bp, ac, bq, br int32
	var bs int32
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = l0
	g = l1
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	k = 0
h:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(k == J) != 0 {
		goto i
	}
j:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
	u = g
l:
	bf = m.G1
	if bf|u == 0 {
		goto m
	}
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
	ab = f
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = ai
	g = aj
	goto f
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = H
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto h
i:
	h = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	c = f
	K = h
	L = h
	v = h
	w = h
r:
	aC = m.G1
	if aC == 2 {
		goto s
	}
	l = h
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	n = K
	o = L
v:
	aK = m.G1
	if o != 0 {
		goto w
	}
	O = 1
x:
	if O == 0 {
		e = n
		goto a
	}
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(l == P) != 0 {
		goto y
	}
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = n
	x = o
	q = v
	r = w
B:
	aP = m.G1
	if aP == 0 {
		goto C
	}
	s = p
	t = x
D:
	aQ = m.G1
	if t != 0 {
		goto E
	}
	S = 1
F:
	if S != 0 {
		goto G
	}
	y = s
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	W = y
	X = t
J:
	z = W
	A = X
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	Y = z
O:
	e = Y
a:
	a1 = m.G1
	Z = 3145728
	if base.B2i32(a1 == 0)&base.B2i32(e&Z == Z) != 0 {
		goto P
	}
d:
	bb = m.G1
	if bb == 1 {
		G = g
		H = 0
		goto b
	}
	goto j
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ax
	K = aB
	L = ay
	v = az
	w = aA
	goto r
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = F
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	goto d
s:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto t
u:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	n = N
	o = base.B2i32(N&1074288640 == 0)
	goto v
w:
	O = aK
	goto x
y:
	m.StepsLeft = b - 1
	Fn9560(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = n
		C = o
		D = v
		E = w
		F = 0
		goto c
	}
	goto z
A:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		e = d
		goto a
	}
	if c == 0 {
		e = d
		goto a
	}
	if c&3 != 0 {
		e = d
		goto a
	}
	if d&1073745920 == 0 {
		e = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = d
	x = 1
	q = aO
	r = base.B2i32(uint32(d&532676608) < 12582912)
	goto B
C:
	if r != 0 {
		z = p
		A = x
		goto K
	}
	Q = 127
	R = int32(uint32(p)>>22) & Q
	s = R
	t = base.B2i32(R != Q)
	goto D
E:
	S = aQ
	goto F
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 1) != 0 {
		goto Q
	}
	U = s
R:
	y = U
	goto H
Q:
	m.StepsLeft = b - 1
	aS = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aT = m.G1
	if aT == T {
		B = s
		C = t
		D = q
		E = r
		F = T
		goto c
	}
	U = aS
	goto R
I:
	m.StepsLeft = b - 1
	aV = Fn4630(m, y)
	a = m.M
	b = m.StepsLeft
	V = aV + 12
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	W = V
	X = aW
	goto J
L:
	m.StepsLeft = b - 1
	Fn9544(m, c, q, 0, A)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		B = z
		C = A
		D = q
		E = r
		F = 2
		goto c
	}
	goto M
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = a0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = e & -3145729
	goto d
k:
	m.StepsLeft = b - 1
	bd = Fn9917(m, f, g)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		G = g
		H = aa
		goto b
	}
	u = bd
	goto l
m:
	m.StepsLeft = b
	return 2
n:
	m.StepsLeft = b - 1
	bh = Fn9711(m, f, u)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		G = u
		H = 2
		goto b
	}
	ab = bh
	goto o
p:
	m.StepsLeft = b
	return ab
}
func Fn9844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, s, t, u, v, c, w, x, y, z, d, g, h, n, A int32
	var B, C, D, E, F, G, i, H, I, j, J, o, K, L, e, N int32
	var k, O, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	l = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	n = l
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = l
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = n
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(i == o) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = w
	g = z
	h = x
	n = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn9591(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	k = 1
	m.StepsLeft = b - 1
	O = Fn9920(m, e, g, h, k)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == k {
		p = e
		q = k
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn9845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, g, h, d, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	g = l0
	h = l1
	d = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = w
	h = z
	d = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn9591(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn9850(m, g, h, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn9846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, g, h, d, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	g = l0
	h = l1
	d = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = w
	h = z
	d = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn9591(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn9851(m, g, h, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, j, g, d, h, A, B int32
	var C, D, E, F, G, k, H, l, n, o, e, i, I, p, J, K int32
	var q, L, N, O, P, Q, R, S, f, T, U, V int32
	r = m.G1
	if r == 2 {
		goto a
	}
	j = l0
	g = l1
	d = l2
	h = l4
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	e = j
	i = d
f:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(k == p) != 0 {
		goto g
	}
	q = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = w
	g = x
	d = y
	h = z
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	if d == l {
		goto k
	}
	n = d
l:
	if l == l3 {
		goto m
	}
	o = l3
n:
	e = o
	i = n
	goto f
k:
	n = 10
	goto l
m:
	o = 10
	goto n
g:
	m.StepsLeft = b - 1
	J = Fn9637(m, g, i, e, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	q = J
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn9989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, d, v, w, x, y, e, g, c, j, z int32
	var A, B, C, D, E, F, k, G, l, H, n, h, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, f, T, U, V int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	e = l0
	g = l1
	c = l2
	j = i
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	k = i
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	p = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = v
	g = w
	c = x
	j = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&1040384 != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = H
l:
	h = n
	goto f
k:
	n = int32(uint32(l)>>13) & 127
	goto l
g:
	m.StepsLeft = b - 1
	J = Fn4090(m, c, h, e, g, 4701)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	p = J
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn9995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, h, u, v, d, e, w, x, y, z, A, B int32
	var C, f, D, i, E, F, c, G, g, H, I, J, j, K, L, k int32
	var l, n, N, O, P, Q, R, S, o, T, U, V int32
	p = m.G1
	if p == 2 {
		goto c
	}
	d = l0
	e = l1
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	f = 0
f:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(f == i) != 0 {
		goto g
	}
	c = e
h:
	G = m.G1
	if G != 0 {
		goto i
	}
	g = base.B2i32(c == 0)
j:
	H = m.G1
	if H == 0 {
		goto k
	}
l:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
a:
	L = m.G1
	if L == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = u
	e = v
	goto d
b:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto f
g:
	m.StepsLeft = b - 1
	E = Fn9968(m, d, e)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = d
		l = e
		n = 0
		goto b
	}
	c = E
	goto h
i:
	g = d
	goto j
k:
	if g != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if I&8 != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn10641(m, c)
	a = m.M
	b = m.StepsLeft
	j = 1
	K = m.G1
	if K == j {
		k = g
		l = c
		n = j
		goto b
	}
	goto a
n:
	m.StepsLeft = b
	return c
}
func Fn10005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, v, f, d, c, w, x, y, z int32
	var A, B, C, D, i, j, E, F, g, G, H, k, I, l, n, J int32
	var K, L, N, O, P, Q, h, R, S, T int32
	o = m.G1
	if o == 2 {
		goto b
	}
	f = l0
	d = l1
	c = l2
c:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto d
	}
	i = 0
e:
	if base.B2i32(w == 0)|base.B2i32(i == 0) != 0 {
		goto f
	}
	g = d
g:
	G = m.G1
	if G == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	d = u
	c = v
	goto c
i:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	i = D
	goto e
f:
	j = 1
	m.StepsLeft = b - 1
	E = Fn10007(m, f, d, c, j)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == j {
		goto i
	}
	g = E
	goto g
h:
	if g < 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = g + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	n = c + 12
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J - l
a:
	m.StepsLeft = b
	return 0
}
func Fn10031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, f, j, k, z, A, B int32
	var C, D, E, F, l, G, H, n, o, g, c, p, I, h, J, q int32
	var K, L, N, O, P, Q, R, S, i, T, U, V int32
	d = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	f = l0
	j = d
	k = d
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = d
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	g = j
	c = k
	p = d
g:
	I = m.G1
	if I == 0 {
		goto h
	}
	h = f
i:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(l == q) != 0 {
		goto j
	}
a:
	L = m.G1
	if L == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = w
	j = y
	k = x
	goto c
m:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto e
f:
	H = m.G0
	n = H - 16
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	g = o
	c = n
	p = base.B2i32(o == 0)
	goto g
h:
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	h = c + 8
	goto i
j:
	m.StepsLeft = b - 1
	Fn9535(m, g, 4704, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto m
	}
	goto a
k:
	m.G0 = c + 16
	goto l
}
func Fn10037(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, f, c, s, g, l, t, u, h, n, v, w, i, o, x int32
	var y, p, e, j, k, q, z, A, b int32
	d = 0
	r = m.G0
	f = r - 16
	if 174 < uint32(l0) {
		c = int32(uint32(l0) >> 4)
	} else {
		c = l0
	}
	if c == 0 {
		b = d
	} else {
		s = *(*int32)(unsafe.Add(a, _consts[80]))
		if uint32(s) <= uint32(c) {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[81]))
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
			l = g + 20
			t = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
			if t&1 == 0 {
				u = *(*int32)(unsafe.Add(a, uint32(l)))
				h = u
			} else {
				h = l
			}
			n = int32(uint32(c) >> 9)
			v = *(*int32)(unsafe.Add(a, uint32(h)))
			if uint32(v) <= uint32(n) {
				e = d
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(h+4)))
				i = *(*int32)(unsafe.Add(a, uint32(w+n<<2)))
				if i == 0 {
					e = d
				} else {
					o = i + 20
					x = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
					if x&1 == 0 {
						y = *(*int32)(unsafe.Add(a, uint32(o)))
						p = y
					} else {
						p = o
					}
					e = p + c&511<<3 + 8
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
			j = 0
			if e == j {
				b = j
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e+4)))
				if k == 0 {
					b = j
				} else {
					q = k + 16
					z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
					if z&32 == 0 {
						b = q
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(q)))
						b = A
					}
				}
			}
		}
	}
	return b
}
func Fn10041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, H, I, J, K, L, k, N, O, P, l, n, v, Q, R, S int32
	var T, U, V, W, w, X, x, c, f, Y, Z, y, e, aa, o, z int32
	var p, A, ab, g, ac, q, ad, ae, h, i, af, ag, ah, ai, aj, j int32
	var ak, al, B, am, d, C, D, r, s, an, E, ao, ap, aq, F, G int32
	var ar, as, at, au, av, aw, ax, t, ay, az, aA int32
	var aB int64
	_ = ao
	u = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	l = l0
	n = l1
	v = u
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	w = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	c = l
	f = v
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	r = c
	s = f
k:
	an = m.G1
	E = 0
	if base.B2i32(an == E)|base.B2i32(w == E) != 0 {
		goto l
	}
m:
	aq = m.G1
	if aq != 0 {
		goto n
	}
	F = 0
o:
	G = F
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = N
	n = O
	v = P
	goto e
r:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	w = W
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	c = x
	f = base.B2i32(x&1 == 0)
	goto i
j:
	if f == 0 {
		goto s
	}
	y = 2
	e = 0
	aa = m.G0
	o = aa - 16
	m.G0 = o
	if c == e {
		d = e
		goto a
	}
	if c&3 != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == 0 {
		goto t
	}
	g = z
u:
	if g != 0 {
		goto v
	}
w:
	q = g
b:
	m.StepsLeft = b - 1
	ad = Fn5645(m, q)
	a = m.M
	b = m.StepsLeft
	h = ad
x:
	i = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if af == i {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	if ah == h {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if ai&128 == 0 {
		d = i
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(h+1340)))
	if aj == 0 {
		d = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j+28))))
	if ak&1 == 0 {
		d = i
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(j+8)))
	al = *(*int32)(unsafe.Add(a, uint32(j+4)))
	B = base.I32_wrap_i64(int64(uint64(aB*base.I64_extend_i32_u(c-al)) >> 48))
	am = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(B)>>3)&8188+316)))
	d = int32(uint32(am^-1)>>(uint(B)%32)) & 1
a:
	m.G0 = o + 16
	if d != 0 {
		G = y
		goto p
	}
	C = c
	D = y
y:
	r = C
	s = D
	goto k
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c&-2)))
	C = Z
	D = f
	goto y
z:
	ae = *(*int32)(unsafe.Add(a, uint32(g+328)))
	h = ae
	goto x
t:
	m.StepsLeft = b - 1
	p = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	if p == 0 {
		q = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if A == 0 {
		q = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A+12)))
	g = ab
	goto u
v:
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == 0 {
		goto z
	}
	goto w
l:
	m.StepsLeft = b - 1
	ao = Fn4046(m, n, r)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto r
	}
	goto m
n:
	F = s
	goto o
q:
	m.StepsLeft = b
	return G
}
func Fn10140(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, G, H, I, J, s, K, L, t, h, N, O, P, Q, R int32
	var S, T, u, U, V, i, W, v, j, X, Y, Z, aa, ab, c, ac int32
	var ad, ae, af, ag, k, l, e, w, x, ah, ai, aj, ak, al, am, an int32
	var y, ao, ap, n, z, aq, ar, as, o, p, at, A, au, av, B, aw int32
	var ax, ay, az, aA, aB, aC, d, aD, aE, aF, C, aG, f, aH, D, aI int32
	var aJ, q, r, aK, aL, aM, aN, aO, aP, E, aQ, aR, aS int32
	g = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	t = g
	h = g
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	u = g
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	i = t
g:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(u == v) != 0 {
		goto h
	}
	f = h
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = K
	h = L
	goto c
k:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	m.StepsLeft = b
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = T
	goto e
f:
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	i = V
	goto g
h:
	j = 0
	X = m.G1
	if X == 2 {
		goto l
	}
	k = i
	l = 24
	e = 27877520
	w = j
	x = j
m:
	ah = m.G1
	if ah == 2 {
		goto n
	}
	y = j
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	o = w
	p = x
q:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(y == A) != 0 {
		goto r
	}
	B = e
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = m.G1
	if aG == 1 {
		goto k
	}
	f = C
	goto i
l:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ac
	l = ad
	e = ae
	w = ag
	x = af
	goto m
u:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
	C = 0
	goto a
n:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	y = an
	goto o
p:
	ap = m.G0
	n = ap - 16
	m.G0 = n
	m.StepsLeft = b - 1
	z = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+328)))
	o = as
	p = n
	goto q
r:
	m.StepsLeft = b - 1
	au = Fn5676(m, o, k, l, e)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto u
	}
	B = au
	goto s
t:
	m.G0 = p + 16
	C = B
	goto a
j:
	D = f + 20
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aI&1 == 0 {
		goto v
	}
	q = D
w:
	r = q + 16
	*(*int32)(unsafe.Add(a, uint32(q+20))) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = r
	m.StepsLeft = b
	return f
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	q = aJ
	goto w
}
func Fn10148(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var f, D, g, h, i, j, E, k, F, G, l, d, H, n, I, J int32
	var K, L, N, O, P, o, Q, R, S, T, U int32
	var V int64
	e = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	f = e
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	k = e
g:
	F = m.G1
	if F == 0 {
		goto h
	}
	d = c
i:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(f == n) != 0 {
		goto j
	}
a:
	J = m.G1
	if J == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto c
l:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = P + o
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + o
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto e
f:
	g = 4
	h = *(*int32)(unsafe.Add(a, uint32(c+g)))
	i = *(*int32)(unsafe.Add(a, uint32(h+16)))
	j = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(j+g))) = i
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	k = E
	goto g
h:
	if k != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(G+4)))
	V = *(*int64)(unsafe.Add(a, uint32(l)))
	if V != 0 {
		goto a
	}
	d = l
	goto i
j:
	m.StepsLeft = b - 1
	Fn10155(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 2
}
func Fn10252(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, e, f, l, z, A, B int32
	var C, D, E, F, n, G, H, o, c, I, p, J, K, g, h, i int32
	var L, q, N, O, P, Q, R, S, T, U, j, V, W, X int32
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	f = l1
	l = k
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = k
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = e
	h = f
	i = l
f:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(n == q) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = w
	f = x
	l = y
	goto b
k:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	o = 16
	c = H - o
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f<<(uint(p)%32) | p
	J = *(*int32)(unsafe.Add(a, uint32(e+o)))
	K = *(*int32)(unsafe.Add(a, uint32(J+36)))
	g = K
	h = c + 8
	i = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn10253(m, g, h)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto k
	}
	goto h
i:
	m.G0 = i + 16
	goto j
}
func Fn10311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, r, s, t, u, v, c, w, x, y, z, f, d, k, l, A int32
	var B, C, D, E, F, G, n, H, I, g, o, J, K, h, i, L int32
	var p, N, O, q, P, Q, R, S, T, U, V, e, W, X, Y int32
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	d = l1
	k = l2
	l = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	h = k
	i = l
f:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = w
	d = x
	k = y
	l = z
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
e:
	I = m.G0
	g = I - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	J = *(*int32)(unsafe.Add(a, uint32(o+28)))
	K = *(*int32)(unsafe.Add(a, uint32(J+8)))
	h = g
	i = K
	goto f
g:
	m.StepsLeft = b - 1
	N = Fn10312(m, f, d, i)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn10346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, D, E, F, G, H, s, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, t, j, T, U, V, W, X, d, Y, Z, aa, ab, ac int32
	var k, l, f, u, v, ad, ae, af, ag, ah, ai, aj, w, ak, al, n int32
	var x, am, an, ao, o, p, ap, y, aq, ar, z, as, at, au, av, aw int32
	var ax, ay, e, az, aA, aB, A, aC, g, aD, B, aE, aF, c, q, aG int32
	var aH, aI, aJ, aK, aL, C, aM, aN, aO int32
	r = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	i = r
c:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto d
	}
	t = r
e:
	if base.B2i32(K == 0)|base.B2i32(t == 0) != 0 {
		goto f
	}
	g = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = I
	i = J
	goto c
i:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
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
	j = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	k = h
	l = 56
	f = 27878288
	u = j
	v = j
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	w = j
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = u
	p = v
o:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(w == y) != 0 {
		goto p
	}
	z = f
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto i
	}
	g = A
	goto g
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Y
	l = Z
	f = aa
	u = ac
	v = ab
	goto k
s:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	A = 0
	goto a
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = aj
	goto m
n:
	al = m.G0
	n = al - 16
	m.G0 = n
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	am = *(*int32)(unsafe.Add(a, uint32(x+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn5676(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	z = aq
	goto q
r:
	m.G0 = p + 16
	A = z
	goto a
h:
	B = g + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if aE&1 == 0 {
		goto t
	}
	c = B
u:
	q = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = q
	m.StepsLeft = b
	return g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	c = aF
	goto u
}
func Fn10367(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, w, x, y, z, A, c, B, C, D, E, F, G, H int32
	var d, I, J, K, h, e, i, j, f, L, k, l, N, O, n, P int32
	var Q, R, S, T, U, V, W, o, p, X, Y, Z, aa, ab, ac, q int32
	var ad, ae, r, s, af, ag, ah, ai, aj, t, ak, al, am, an, ao int32
	g = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = g
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	d = g
f:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(K+560)))
	e = h
	i = base.B2i32(h&-3 == 0)
h:
	if i != 0 {
		goto i
	}
	j = 1
j:
	f = 0
	L = m.G1
	if base.B2i32(L == f)|base.B2i32(d == f) != 0 {
		goto k
	}
	k = f
l:
	if k != 0 {
		goto m
	}
n:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto d
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + t
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + t
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	d = H
	goto f
g:
	e = c
	i = c
	goto h
i:
	j = I
	goto j
k:
	k = j
	goto l
m:
	l = 0
	m.StepsLeft = b - 1
	Fn6021(m, e, 4749, l)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		s = l
		goto a
	}
	goto n
o:
	n = 0
	P = m.G1
	Q = m.G1
	if Q == 2 {
		goto s
	}
	o = n
t:
	if base.B2i32(P == n)|base.B2i32(o == 0) != 0 {
		goto u
	}
b:
	q = 1
	ad = m.G1
	if ad == q {
		s = q
		goto a
	}
	goto p
v:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	goto b
s:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W
	goto t
u:
	p = 0
	m.StepsLeft = b - 1
	Fn5789(m, 3488, p)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto v
	}
	goto b
q:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(r+568))) = 2
	*(*int64)(unsafe.Add(a, uint32(r+560))) = 8589934592
	goto r
}
func Fn10426(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, r, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, s, j, T, U, V, W, X, c, Y, Z, aa, ab, ac int32
	var k, l, e, t, u, ad, ae, af, ag, ah, ai, aj, v, ak, al, n int32
	var w, am, an, ao, o, p, ap, x, aq, ar, y, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, z, aC, f, aD, A, aE, aF, g, B, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ int32
	q = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	i = q
c:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(K == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	f = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = I
	i = J
	goto c
i:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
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
	s = S
	goto e
f:
	j = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	k = h
	l = 32
	e = 27878784
	t = j
	u = j
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	v = j
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = t
	p = u
o:
	ap = m.G1
	x = 0
	if base.B2i32(ap == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = e
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto i
	}
	f = z
	goto g
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = Y
	l = Z
	e = aa
	t = ac
	u = ab
	goto k
s:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	z = 0
	goto a
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto m
n:
	al = m.G0
	n = al - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	am = *(*int32)(unsafe.Add(a, uint32(w+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn5676(m, o, k, l, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	y = aq
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = f + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aE&1 == 0 {
		goto t
	}
	g = A
u:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 2
	B = g + 28
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aH = aG&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aH)
	m.StepsLeft = b
	return f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aF
	goto u
}
func Fn10474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ak, al, am, an, ao, x, ap, aq, ar, c, y, O, as, at, au int32
	var av, aw, ax, ay, z, az, P, f, s, aA, Q, A, aB, R, S, B int32
	var aC, T, g, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, d, i int32
	var j, U, V, aN, aO, aP, aQ, aR, aS, aT, t, aU, aV, W, e, k int32
	var aW, aX, X, Y, C, l, n, aY, u, D, E, aZ, Z, a0, a1, aa int32
	var a2, ab, a3, v, a4, o, p, q, a5, ac, a6, a7, ad, ae, af, a8 int32
	var a9, ba, F, bb, bc, bd, G, H, I, J, be, bf, bg, bh, bi, bj int32
	var r, bk, bl, bm, ag, bn, w, bo, K, bp, bq, ah, br, ai, aj, bs int32
	var bt, bu, bv, bw, bx, L, by, bz, bA int32
	N = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	y = l1
	O = N
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	z = N
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	B = O
l:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(z == T) != 0 {
		goto m
	}
	w = c
n:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(z == 1) != 0 {
		goto o
	}
	ah = w
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = ap
	y = ar
	O = aq
	goto h
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return 0
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = ay
	goto j
k:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	f = c + 4
a:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aA&8220 != 0 {
		goto s
	}
	R = s
t:
	S = R
u:
	B = S
	goto l
e:
	switch c {
	case 0:
		f = 28518452
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	P = 28520028
y:
	f = P
	goto a
w:
	f = 28518448
	goto a
v:
	f = 28518444
	goto a
x:
	P = 28518380
	goto y
r:
	S = 0
	goto u
s:
	Q = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aB&8220 != 0 {
		Q = A
		goto z
	}
	R = A
	goto t
m:
	g = 0
	aD = m.G1
	if aD == 2 {
		goto A
	}
	d = c
	i = g
	j = g
	U = g
	V = g
B:
	aN = m.G1
	if aN == 2 {
		goto C
	}
	t = g
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	e = U
	k = V
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	C = i
	l = j
	n = e
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	E = C
J:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(t == Z) != 0 {
		goto K
	}
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	aa = E
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
	o = aa
	p = l
	q = n
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	ad = o
	ae = p
	af = q
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	F = ad
U:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
W:
	bd = m.G1
	if bd == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		ai = c
		aj = 0
		goto d
	}
	w = ag
	goto n
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aI
	i = aJ
	j = aM
	U = aK
	V = aL
	goto B
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ag = 0
	goto f
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = aT
	goto D
E:
	aV = m.G0
	W = aV - 16
	m.G0 = W
	e = base.B2i32(d == 0)
	k = W
	goto F
G:
	if e != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	if d&3 != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 12 {
		o = i
		p = j
		q = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Y = X & -2
	C = Y
	l = X
	n = Y
	goto H
I:
	u = C
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27878784 {
		aa = u
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto Y
	}
	E = D
	goto J
K:
	m.StepsLeft = b - 1
	Fn5139(m, n, 27878784)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = E
		H = l
		I = n
		J = 0
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ab = d + 20
	if l&1 == 0 {
		goto Z
	}
	v = ab
aa:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a4&14336 == 6144 {
		ad = v
		ae = l
		af = n
		goto S
	}
	m.G0 = k + 16
	ag = v
	goto f
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = a3
	goto aa
P:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25267674)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a6 = m.G1
	if a6 == ac {
		G = o
		H = p
		I = q
		J = ac
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	ba = Fn7656(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	F = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25387114, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		G = F
		H = ae
		I = af
		J = 2
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	K = 1
	m.StepsLeft = b - 1
	bp = Fn10488(m, B, w, y, K)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == K {
		ai = w
		aj = K
		goto d
	}
	ah = bp
	goto p
q:
	m.StepsLeft = b
	return ah
}
func Fn10475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ak, al, am, an, ao, x, ap, aq, ar, c, y, N, as, at, au int32
	var av, aw, ax, ay, z, az, O, f, s, aA, P, A, aB, Q, R, B int32
	var aC, S, g, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, d, i int32
	var j, T, U, aN, aO, aP, aQ, aR, aS, aT, t, aU, aV, V, e, k int32
	var aW, aX, W, X, C, l, n, aY, u, D, E, aZ, Y, a0, a1, Z int32
	var a2, aa, a3, v, a4, o, p, q, a5, ab, a6, a7, ac, ad, ae, a8 int32
	var a9, ba, F, bb, bc, bd, G, H, I, J, be, bf, bg, bh, bi, bj int32
	var r, bk, bl, bm, af, bn, w, bo, bp, ag, bq, ah, br, ai, aj, bs int32
	var bt, bu, bv, bw, bx, K, by, bz, bA int32
	L = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	y = l1
	N = L
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	z = L
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	B = N
l:
	aC = m.G1
	S = 0
	if base.B2i32(aC == S)|base.B2i32(z == S) != 0 {
		goto m
	}
	w = c
n:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(z == 1) != 0 {
		goto o
	}
	ah = w
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = ap
	y = ar
	N = aq
	goto h
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return 0
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = ay
	goto j
k:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	f = c + 4
a:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aA&8220 != 0 {
		goto s
	}
	Q = s
t:
	R = Q
u:
	B = R
	goto l
e:
	switch c {
	case 0:
		f = 28518452
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	O = 28520028
y:
	f = O
	goto a
w:
	f = 28518448
	goto a
v:
	f = 28518444
	goto a
x:
	O = 28518380
	goto y
r:
	R = 0
	goto u
s:
	P = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(P+20)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aB&8220 != 0 {
		P = A
		goto z
	}
	Q = A
	goto t
m:
	g = 0
	aD = m.G1
	if aD == 2 {
		goto A
	}
	d = c
	i = g
	j = g
	T = g
	U = g
B:
	aN = m.G1
	if aN == 2 {
		goto C
	}
	t = g
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	e = T
	k = U
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	C = i
	l = j
	n = e
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	E = C
J:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(t == Y) != 0 {
		goto K
	}
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	Z = E
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
	o = Z
	p = l
	q = n
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	ac = o
	ad = p
	ae = q
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	F = ac
U:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
W:
	bd = m.G1
	if bd == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		ai = c
		aj = 0
		goto d
	}
	w = af
	goto n
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aI
	i = aJ
	j = aM
	T = aK
	U = aL
	goto B
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	af = 0
	goto f
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = aT
	goto D
E:
	aV = m.G0
	V = aV - 16
	m.G0 = V
	e = base.B2i32(d == 0)
	k = V
	goto F
G:
	if e != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	if d&3 != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 12 {
		o = i
		p = j
		q = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+16)))
	X = W & -2
	C = X
	l = W
	n = X
	goto H
I:
	u = C
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27878784 {
		Z = u
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto Y
	}
	E = D
	goto J
K:
	m.StepsLeft = b - 1
	Fn5139(m, n, 27878784)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = E
		H = l
		I = n
		J = 0
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aa = d + 20
	if l&1 == 0 {
		goto Z
	}
	v = aa
aa:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a4&14336 == 6144 {
		ac = v
		ad = l
		ae = n
		goto S
	}
	m.G0 = k + 16
	af = v
	goto f
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = a3
	goto aa
P:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25267674)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a6 = m.G1
	if a6 == ab {
		G = o
		H = p
		I = q
		J = ab
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	ba = Fn7656(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	F = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25387114, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		G = F
		H = ad
		I = ae
		J = 2
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	bp = Fn10488(m, B, w, y, -1)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		ai = w
		aj = ag
		goto d
	}
	ah = bp
	goto p
q:
	m.StepsLeft = b
	return ah
}
func Fn10662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aj, ak, al, H, am, an, j, I, ao, ap, aq, ar, as, at int32
	var au, q, av, aw, J, f, ax, K, L, ay, az, aA, aB, aC, N, aD int32
	var aE, r, s, aF, aG, aH, aI, aJ, aK, aL, t, aM, aN, d, aO, O int32
	var aP, aQ, u, aR, P, aS, aT, Q, aU, R, S, aV, T, U, aW, aX int32
	var aY, aZ, a0, a1, V, a2, a3, a4, W, a5, v, a6, a7, k, a8, a9 int32
	var ba, bb, bc, g, bd, be, bf, bg, bh, h, e, X, Y, w, bi, bj int32
	var bk, bl, bm, bn, bo, l, bp, bq, Z, br, bs, x, c, bt, n, bu int32
	var aa, bv, bw, o, bx, by, p, bz, bA, ab, bB, y, bC, bD, bE, z int32
	var A, B, bF, ac, bG, bH, bI, C, D, E, F, G, bJ, bK, bL, bM int32
	var bN, bO, i, bP, bQ, bR, ad, bS, bT, ae, af, bU, bV, bW, bX, bY int32
	var bZ, ag, b0, b1, b2 int32
	_ = bG
	ah = m.G1
	if ah == 2 {
		goto g
	}
	j = l0
	I = l1
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	q = 0
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	f = I
l:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(q == K) != 0 {
		goto m
	}
	v = j
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	an = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = am
	I = an
	goto h
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = af
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	m.StepsLeft = b
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = au
	goto j
k:
	aw = m.G0
	J = aw - 16
	m.G0 = J
	f = J
	goto l
m:
	L = 0
	ay = m.G1
	if ay == 2 {
		goto t
	}
	r = j
	s = L
u:
	aF = m.G1
	if aF == 2 {
		goto v
	}
	t = L
w:
	aM = m.G1
	if aM == 0 {
		goto x
	}
	d = r
y:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(t == O) != 0 {
		goto z
	}
	u = s
A:
	aR = m.G1
	if u != 0 {
		goto B
	}
	P = 1
C:
	if P != 0 {
		goto D
	}
	S = d
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		ae = j
		af = 0
		goto b
	}
	v = W
	goto n
t:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = aD
	s = aE
	goto u
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	W = 0
	goto c
v:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto w
x:
	m.StepsLeft = b - 1
	aN = Fn10014(m, r)
	a = m.M
	b = m.StepsLeft
	d = aN
	goto y
z:
	m.StepsLeft = b - 1
	aP = Fn9736(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		T = s
		U = 0
		goto d
	}
	u = aP
	goto A
B:
	P = aR
	goto C
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
	R = d
H:
	S = R
	goto E
G:
	m.StepsLeft = b - 1
	aT = Fn9721(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aU = m.G1
	if aU == Q {
		T = u
		U = Q
		goto d
	}
	R = aT
	goto H
F:
	W = S
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	goto p
q:
	k = 0
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	h = 25286494
	e = f
	X = k
	Y = k
	w = k
J:
	bi = m.G1
	if bi == 2 {
		goto K
	}
	l = k
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	x = X
	c = Y
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	n = x
P:
	bu = m.G1
	aa = 0
	if base.B2i32(bu == aa)|base.B2i32(l == aa) != 0 {
		goto Q
	}
	o = n
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	p = w
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 1) != 0 {
		goto U
	}
	y = e
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	z = h
	A = y
	B = o
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 2) != 0 {
		goto Y
	}
e:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
f:
	ad = 1
	bS = m.G1
	if bS == ad {
		ae = v
		af = ad
		goto b
	}
	goto r
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bd
	e = bh
	X = be
	Y = bf
	w = bg
	goto J
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = G
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	goto f
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = bo
	goto L
M:
	bq = m.G0
	Z = bq - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	br = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	x = base.B2i32(bs&-3 == 0)
	c = Z
	goto N
O:
	if x != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	n = c + 8
	goto P
Q:
	m.StepsLeft = b - 1
	bv = Fn11179(m, n)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		C = h
		D = e
		E = n
		F = w
		G = 0
		goto a
	}
	o = bv
	goto R
S:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = by
	goto T
U:
	m.StepsLeft = b - 1
	bA = Fn5107(m, 0, o, p, h, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bB = m.G1
	if bB == ab {
		C = h
		D = e
		E = o
		F = p
		G = ab
		goto a
	}
	y = bA
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	bE = *(*int32)(unsafe.Add(a, _consts[87]))
	z = bD
	A = bE
	B = c + 12
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn11034(m, z, A, ac, B)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		C = z
		D = A
		E = B
		F = p
		G = 2
		goto a
	}
	goto e
Z:
	m.G0 = c + 16
	goto f
s:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn10674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, p, U, V, W, A, d, q, X, Y, Z, aa int32
	var ab, ac, ad, r, ae, af, B, e, ag, C, ah, ai, aj, ak, al, am int32
	var an, f, ao, ap, aq, ar, as, at, au, av, D, aw, ax, E, ay, az int32
	var aA, aB, aC, aD, F, aE, aF, aG, aH, aI, G, aJ, s, aK, aL, H int32
	var aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, h, i, j, I, aV, aW int32
	var aX, aY, aZ, a0, a1, k, a2, a3, t, c, a4, J, a5, a6, u, a7 int32
	var a8, a9, l, n, ba, bb, K, bc, v, bd, be, bf, w, x, y, bg int32
	var bh, bi, bj, bk, bl, o, bm, bn, bo, L, bp, bq, N, O, br, bs int32
	var bt, bu, bv, bw, z, bx, by, bz int32
	P = m.G1
	if P == 2 {
		goto d
	}
	A = l0
	d = l1
	q = l2
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	r = 0
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	e = A
i:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(r == C) != 0 {
		goto j
	}
	s = q
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	m.StepsLeft = b
	return
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	A = U
	d = V
	q = W
	goto e
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = O
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	m.StepsLeft = b
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto g
h:
	af = m.G0
	B = af - 16
	m.G0 = B
	e = B
	goto i
j:
	ah = m.G1
	if ah == 2 {
		goto q
	}
	f = d
r:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto s
	}
	D = 0
t:
	if base.B2i32(ao == 0)|base.B2i32(D == 0) != 0 {
		goto u
	}
	E = f
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G1
	if aJ == 1 {
		N = q
		O = 0
		goto b
	}
	s = G
	goto k
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	f = an
	goto r
x:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + F
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = f
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + F
	G = 0
	goto c
s:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	D = av
	goto t
u:
	m.StepsLeft = b - 1
	aw = Fn9738(m, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto x
	}
	E = aw
	goto v
w:
	G = E
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto m
n:
	H = 0
	aM = m.G1
	if aM == 2 {
		goto y
	}
	h = d
	i = 25272223
	j = e
	I = H
z:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	k = H
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	c = I
D:
	a4 = m.G1
	J = 0
	if base.B2i32(a4 == J)|base.B2i32(k == J) != 0 {
		goto E
	}
	u = i
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	l = h
	n = u
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	v = l
J:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	L = 1
	bp = m.G1
	if bp == L {
		N = s
		O = L
		goto b
	}
	goto o
y:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aR
	i = aU
	j = aS
	I = aT
	goto z
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	goto N
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = a1
	goto B
C:
	a3 = m.G0
	t = a3 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	c = t
	goto D
E:
	m.StepsLeft = b - 1
	a5 = Fn9446(m, i, j)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		w = h
		x = i
		y = 0
		goto a
	}
	u = a5
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	m.StepsLeft = b - 1
	a8 = Fn5122(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[88]))
	l = c + 8
	n = a9
	goto H
I:
	m.StepsLeft = b - 1
	bb = Fn7690(m, 2, l, n)
	a = m.M
	b = m.StepsLeft
	K = 1
	bc = m.G1
	if bc == K {
		w = l
		x = n
		y = K
		goto a
	}
	v = bb
	goto J
K:
	m.StepsLeft = b - 1
	Fn5273(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = v
		x = n
		y = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10703(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, T, U, V, W, X, j, Y, Z, aa, k, l, B, ab, ac, ad int32
	var ae, af, ag, ah, C, ai, aj, ak, g, h, al, D, n, am, an, ao int32
	var ap, aq, o, ar, as, at, b, E, F, au, av, aw, ax, ay, az, aA int32
	var G, aB, aC, H, p, d, aD, aE, q, aF, r, I, aG, aH, s, J int32
	var K, aI, aJ, t, L, aK, aL, N, i, O, u, aM, P, aN, aO, v int32
	var aP, e, aQ, Q, w, aR, aS, aT, aU, aV, aW, aX, x, aY, aZ, a0 int32
	var R, a1, f, a2, S, y, a3, a4, a5, a6, a7, a8, z, a9, ba, bb int32
	A = 0
	T = m.G1
	if T == 2 {
		goto f
	}
	k = l0
	l = l1
	B = A
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	C = A
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	g = k
	h = B
k:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(C == D) != 0 {
		goto l
	}
	f = g
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = Y
	l = Z
	B = aa
	goto g
o:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	m.StepsLeft = c
	return 0
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = ah
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, _consts[64]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+k&524287*20+4)))
	g = ak
	h = 0
	goto k
l:
	n = 0
	am = m.G1
	if am == 2 {
		goto p
	}
	b = g
	E = n
	F = n
q:
	au = m.G1
	if au == 2 {
		goto r
	}
	G = n
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	p = E
	d = F
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	q = p
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	u = q
y:
	aM = m.G1
	P = 0
	if base.B2i32(aM == P)|base.B2i32(G == P) != 0 {
		goto z
	}
	v = b
A:
	aP = m.G1
	if aP == 0 {
		w = v
		goto b
	}
	e = v
a:
	aQ = m.G1
	if aQ != 0 {
		goto B
	}
	Q = e<<4 | 15
C:
	w = Q
b:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		goto o
	}
	f = R
	goto m
p:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = ar
	E = at
	F = as
	goto q
E:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	R = 0
	goto c
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	G = aA
	goto s
t:
	aC = m.G0
	H = aC - 16
	m.G0 = H
	p = base.B2i32(uint32(b) < 175)
	d = H
	goto u
v:
	if p != 0 {
		w = b
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	q = base.B2i32(uint32(aE) <= uint32(b))
	goto w
x:
	if q != 0 {
		e = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	I = r + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if aG&1 == 0 {
		goto F
	}
	s = I
G:
	J = 0
	K = int32(uint32(b) >> 9)
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aI) <= uint32(K) {
		i = J
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = *(*int32)(unsafe.Add(a, uint32(aJ+K<<2)))
	if t == 0 {
		i = J
		goto d
	}
	L = t + 20
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aK&1 != 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aL
I:
	i = N + b&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	if i == 0 {
		e = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		e = b
		goto a
	}
	u = O
	goto y
F:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	s = aH
	goto G
H:
	N = L
	goto I
z:
	m.StepsLeft = c - 1
	aN = Fn10017(m, u)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto E
	}
	v = aN
	goto A
B:
	Q = e
	goto C
D:
	m.G0 = d + 16
	R = w
	goto c
n:
	if base.B2i32(f&14 == 2)&base.B2i32(174 < uint32(f)) != 0 {
		y = h
		goto e
	}
	if base.B2i32(f&14 == 12)&base.B2i32(174 < uint32(f)) != 0 {
		y = h
		goto e
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	y = S
e:
	m.StepsLeft = c
	return y
}
func Fn10715(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, e, u, v, w, c, d, f, x, y, z int32
	var A, B, C, D, g, E, k, F, G, H, h, I, J, l, K, n int32
	var o, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto c
	}
	c = l0
	d = l1
	f = j
d:
	x = m.G1
	if x == 2 {
		goto e
	}
	g = j
f:
	E = m.G1
	k = 0
	if base.B2i32(E == k)|base.B2i32(g == k) != 0 {
		goto g
	}
h:
	G = m.G1
	if G == 0 {
		goto i
	}
	h = f
j:
	I = m.G1
	if I == 0 {
		goto k
	}
l:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = u
	d = v
	f = w
	goto d
b:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto f
g:
	m.StepsLeft = b - 1
	Fn10716(m, c, d)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		n = f
		o = 0
		goto b
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H | 131072
	h = base.B2i32(d == 0)
	goto j
k:
	if h != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	l = 1
	K = m.G1
	if K == l {
		n = h
		o = l
		goto b
	}
	goto a
	goto a
}
func Fn10740(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var d, D, e, E, F, h, i, j, f, G, k, H, I, J, l, K int32
	var L, n, N, O, P, Q, R, o, S, T, U, V, W int32
	g = 0
	p = m.G1
	if p == 2 {
		goto c
	}
	c = l0
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	d = g
f:
	D = m.G1
	if D != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	E = m.G1
	F = m.G1
	if F != 0 {
		goto i
	}
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&2048 != 0 {
		goto a
	}
	i = base.B2i32(h&16415 != 16389)
j:
	if i != 0 {
		goto k
	}
	j = 1
l:
	f = 0
	G = m.G1
	if base.B2i32(G == f)|base.B2i32(d == f) != 0 {
		goto m
	}
	k = f
n:
	if k != 0 {
		goto o
	}
p:
	I = m.G1
	if I == 0 {
		goto q
	}
a:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	L = m.G1
	if L == 0 {
		goto t
	}
	m.StepsLeft = b
	return
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto d
b:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = R + o
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + o
	m.StepsLeft = b
	return
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = C
	goto f
g:
	e = g
	goto h
i:
	i = e
	goto j
k:
	j = E
	goto l
m:
	k = j
	goto n
o:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		n = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	l = 1
	K = m.G1
	if K == l {
		n = l
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, A, B, C, D, E, n, F, G, c, h, H, I, J, K, L int32
	var N, O, d, P, o, Q, R, e, S, p, T, U, V, W, X, q int32
	var Y, Z, f, r, aa, ab, ac, ad, ae, af, ag, s, ah, ai, i, aj int32
	var t, ak, al, u, am, an, ao, ap, aq, ar, as, v, at, au, av, w int32
	var x, aw, g, ax, y, ay, az, j, k, aA, aB, aC, aD, aE, aF, z int32
	var aG, aH, aI int32
	l = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	h = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	d = l
f:
	P = m.G1
	o = 0
	if base.B2i32(P == o)|base.B2i32(d == o) != 0 {
		goto g
	}
	e = h
h:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto i
	}
	g = e
j:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = F
	h = G
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	m.StepsLeft = b
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	d = O
	goto f
g:
	m.StepsLeft = b - 1
	Q = Fn10757(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		j = h
		k = 0
		goto a
	}
	e = Q
	goto h
i:
	p = 0
	T = m.G1
	if T == 2 {
		goto n
	}
	f = e
	r = p
o:
	aa = m.G1
	if aa == 2 {
		goto p
	}
	s = p
q:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	i = r
s:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(s == t) != 0 {
		goto t
	}
	u = f
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = 1
	aw = m.G1
	if aw == x {
		j = e
		k = x
		goto a
	}
	g = w
	goto j
n:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = Y
	r = Z
	goto o
w:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	w = 0
	goto b
p:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto q
r:
	ai = *(*int32)(unsafe.Add(a, _consts[28]))
	i = ai
	goto s
t:
	m.StepsLeft = b - 1
	ak = Fn4026(m, i, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto w
	}
	u = ak
	goto u
v:
	w = u
	goto b
k:
	y = 1
	m.StepsLeft = b - 1
	Fn10734(m, c, 5002, g, y)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == y {
		j = g
		k = 2
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return g
}
func Fn10772(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, w, T, U, c, d, V, W, X, Y, Z int32
	var aa, ab, g, ac, x, ad, ae, y, h, af, z, A, ag, ah, B, ai int32
	var aj, ak, al, am, i, an, ao, ap, e, j, k, aq, ar, as, at, au int32
	var av, aw, l, ax, C, ay, az, n, aA, D, aB, aC, E, F, aD, aE int32
	var aF, aG, aH, aI, o, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var p, aU, aV, aW, f, q, r, aX, aY, aZ, a0, a1, a2, a3, s, a4 int32
	var G, a5, a6, t, a7, H, a8, a9, I, J, ba, bb, bc, bd, be, bf int32
	var u, bg, bh, bi, K, bj, bk, L, bl, bm, bn, bo, bp, bq, N, br int32
	var bs, bt int32
	v = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	c = l0
	d = l1
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	g = v
h:
	ac = m.G1
	if ac != 0 {
		goto i
	}
	x = base.B2i32(c == 0)
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(g == B) != 0 {
		goto m
	}
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
a:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = T
	d = U
	goto f
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = L
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	m.StepsLeft = b
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto h
i:
	x = v
	goto j
k:
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae&8220 != 0 {
		goto t
	}
	z = c
u:
	A = z
v:
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	if A == ag {
		goto a
	}
	goto l
s:
	A = 0
	goto v
t:
	y = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(y+20)))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if af&8220 != 0 {
		y = h
		goto w
	}
	z = h
	goto u
m:
	ai = m.G1
	if ai == 2 {
		goto x
	}
	e = 25209527
	j = c
	k = d
y:
	aq = m.G1
	if aq == 2 {
		goto z
	}
	l = 0
A:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(l == C) != 0 {
		goto B
	}
	n = e
C:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 1 {
		L = 0
		goto b
	}
	goto n
x:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = an
	j = ao
	k = ap
	goto y
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	goto G
z:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = aw
	goto A
B:
	m.StepsLeft = b - 1
	ay = Fn9570(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = e
		F = 0
		goto c
	}
	n = ay
	goto C
D:
	m.StepsLeft = b - 1
	Fn10769(m, n, j, k)
	a = m.M
	b = m.StepsLeft
	D = 1
	aB = m.G1
	if aB == D {
		E = n
		F = D
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aP = m.G1
	if aP == 2 {
		goto H
	}
	f = 25209586
	q = c
	r = d
I:
	aX = m.G1
	if aX == 2 {
		goto J
	}
	s = 0
K:
	a4 = m.G1
	G = 0
	if base.B2i32(a4 == G)|base.B2i32(s == G) != 0 {
		goto L
	}
	t = f
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
Q:
	K = 1
	bj = m.G1
	if bj == K {
		L = K
		goto b
	}
	goto q
H:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = aU
	q = aV
	r = aW
	goto I
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = J
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	goto Q
J:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = a3
	goto K
L:
	m.StepsLeft = b - 1
	a5 = Fn9570(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		I = f
		J = 0
		goto d
	}
	t = a5
	goto M
N:
	m.StepsLeft = b - 1
	Fn10769(m, t, q, r)
	a = m.M
	b = m.StepsLeft
	H = 1
	a8 = m.G1
	if a8 == H {
		I = t
		J = H
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, j, X, Y, Z, aa, B, k, l, n, ab, ac int32
	var ad, ae, af, ag, ah, ai, I, J, aj, ak, al, am, an, C, ao, ap int32
	var aq, o, p, K, ar, c, as, at, au, av, aw, ax, ay, g, az, L int32
	var aA, aB, h, aC, D, aD, aE, E, aF, F, q, aG, aH, N, aI, d int32
	var aJ, aK, r, aL, aM, aN, e, aO, aP, s, aQ, t, aR, G, i, aS int32
	var aT, aU, O, aV, aW, P, u, aX, Q, f, aY, v, w, x, y, aZ int32
	var a0, a1, a2, a3, a4, H, a5, a6, a7, R, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, A, bi, bj, bk int32
	var bl, bm int64
	S = m.G1
	if S == 2 {
		goto e
	}
	B = l0
	k = l1
	l = l2
	n = l3
f:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto g
	}
	I = 0
h:
	if base.B2i32(ab == 0)|base.B2i32(I == 0) != 0 {
		goto i
	}
	z = k
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = X
	k = Y
	l = Z
	n = aa
	goto f
l:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	I = ai
	goto h
i:
	J = 0
	aj = m.G1
	if aj == 2 {
		goto m
	}
	o = B
	p = k
	K = J
n:
	ar = m.G1
	if ar != 0 {
		goto o
	}
	c = 0
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	g = J
r:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(g == L) != 0 {
		goto s
	}
	h = p
t:
	aC = m.G1
	if aC != 0 {
		goto u
	}
	D = base.B2i32(h == 0)
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	F = D
	q = h
x:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	d = F
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	r = q
B:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	e = r
D:
	aO = m.G1
	if aO == 0 {
		goto E
	}
	s = c
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	G = e
	i = s
H:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	O = G
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	P = i
L:
	u = P
c:
	aX = m.G1
	if aX != 0 {
		goto M
	}
	Q = 0
N:
	f = Q
a:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		goto l
	}
	z = R
	goto j
m:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = ao
	p = aq
	K = ap
	goto n
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = y
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	R = 0
	goto d
o:
	c = K
	goto p
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = ay
	goto r
s:
	m.StepsLeft = b - 1
	aA = Fn10774(m, o, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = o
		w = p
		x = c
		y = 0
		goto b
	}
	h = aA
	goto t
u:
	D = o
	goto v
w:
	if D != 0 {
		f = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE != 10 {
		f = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aF = base.B2i32(E == 0)
	if E == 0 {
		f = c
		goto a
	}
	F = aF
	q = E
	goto x
y:
	m.StepsLeft = b - 1
	aH = Fn5144(m, q, 27881656)
	a = m.M
	b = m.StepsLeft
	N = 1
	aI = m.G1
	if aI == N {
		v = F
		w = q
		x = c
		y = N
		goto b
	}
	d = aH
	goto z
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	r = aK
	goto B
C:
	m.StepsLeft = b - 1
	aM = Fn5144(m, r, 27881720)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		v = d
		w = r
		x = c
		y = 2
		goto b
	}
	e = aM
	goto D
E:
	if e == 0 {
		f = c
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(e+8)))
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = *(*int64)(unsafe.Add(a, uint32(aP+192)))
	s = base.B2i32(bl == bm)
	goto F
G:
	if s == 0 {
		goto P
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aR = base.B2i32(t == 2)
	if t == 2 {
		u = t
		goto c
	}
	G = aR
	i = t
	goto H
P:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 2
	u = s
	goto c
I:
	m.StepsLeft = b - 1
	aT = Fn10152(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		v = d
		w = G
		x = i
		y = 3
		goto b
	}
	O = aT
	goto J
K:
	if O == 0 {
		u = i
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aW != 10 {
		f = d
		goto a
	}
	P = d
	goto L
M:
	Q = u
	goto N
O:
	R = f
	goto d
k:
	if z == 0 {
		goto Q
	}
	if l != 0 {
		goto R
	}
S:
	if n != 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return 1
Q:
	m.StepsLeft = b
	return 0
R:
	ba = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	goto S
T:
	bb = *(*int32)(unsafe.Add(a, uint32(z+32)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	goto U
}
func Fn10831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, c, v, w, x, y, h, d, k, l, z int32
	var A, B, C, D, E, F, n, G, H, e, i, j, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, f, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	h = l0
	d = l1
	k = g
	l = g
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = g
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
	j = l
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = v
	d = w
	k = y
	l = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	i = e + 12
	j = e
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn10830(m, h, d, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	p = J
	goto h
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return p
}
func Fn10838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, r, ae, af, ag, h, i, j, ah, ai, aj, ak int32
	var al, am, an, k, ao, G, s, ap, aq, ar, as, at, t, au, av, aw int32
	var d, H, I, ax, ay, az, aA, aB, aC, aD, J, aE, aF, aG, u, v int32
	var aH, K, L, aI, aJ, N, aK, aL, aM, aN, aO, aP, aQ, w, aR, aS int32
	var aT, O, aU, l, aV, n, aW, aX, aY, aZ, a0, x, a1, a2, a3, c int32
	var P, Q, a4, a5, a6, a7, a8, a9, ba, o, bb, bc, R, p, e, bd int32
	var S, f, be, q, T, bf, U, y, bg, V, bh, W, bi, g, bj, X int32
	var bk, bl, bm, bn, z, bo, bp, bq, A, B, br, bs, bt, bu, bv, bw int32
	var C, bx, by, bz, Y, bA, bB, bC, bD, bE, D, E, bF, bG, bH, bI int32
	var bJ, bK, F, bL, bM, bN int32
	_ = bC
	Z = m.G1
	if Z == 2 {
		goto f
	}
	h = l0
	i = l1
	j = l2
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	k = 0
i:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto j
	}
	l = i
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
m:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = ae
	i = af
	j = ag
	goto g
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto i
j:
	s = 0
	ap = m.G1
	if ap == 2 {
		goto q
	}
	d = i
	H = s
	I = s
r:
	ax = m.G1
	if ax == 2 {
		goto s
	}
	J = s
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	u = H
	v = I
v:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(J == K) != 0 {
		goto w
	}
	N = d
x:
	aK = m.G1
	if aK == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = m.G1
	if aU == 1 {
		D = i
		E = 0
		goto a
	}
	l = O
	goto k
q:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = au
	H = aw
	I = av
	goto r
z:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	O = 0
	goto d
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	J = aD
	goto t
u:
	m.StepsLeft = b - 1
	aF = Fn12754(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	u = aF
	v = aG
	goto v
w:
	L = 0
	m.StepsLeft = b - 1
	aI = Fn10026(m, d, u, v, L)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto z
	}
	N = aI
	goto x
y:
	O = N
	goto d
l:
	n = 0
	aW = m.G1
	if aW == 2 {
		goto A
	}
	c = h
	P = n
	Q = n
B:
	a4 = m.G1
	if a4 == 2 {
		goto C
	}
	o = n
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	p = P
	e = Q
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	q = p
	T = n
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	y = q
J:
	bg = m.G1
	V = 0
	if base.B2i32(bg == V)|base.B2i32(o == V) != 0 {
		goto K
	}
L:
	W = y
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	g = W
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto O
	}
P:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	z = g
R:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 2) != 0 {
		goto S
	}
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
e:
	Y = 1
	bA = m.G1
	if bA == Y {
		D = l
		E = Y
		goto a
	}
	goto m
A:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = a1
	P = a2
	Q = a3
	goto B
c:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = B
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	goto e
C:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	o = ba
	goto D
E:
	bc = m.G0
	R = bc - 16
	m.G0 = R
	p = base.B2i32(c == 0)
	e = R
	goto F
G:
	if p != 0 {
		g = p
		goto b
	}
	S = c & 3
	if S != 0 {
		g = S
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(f&31 == 26)&base.B2i32(f&127002 != 53274) == 0 {
		goto V
	}
W:
	q = f
	T = base.B2i32(f&16415 != 16389)
	goto H
V:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if be&8 != 0 {
		g = f
		goto b
	}
	goto W
I:
	if T != 0 {
		W = q
		goto M
	}
	U = q & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	y = U
	goto J
K:
	m.StepsLeft = b - 1
	Fn5245(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		A = y
		B = 0
		goto c
	}
	goto L
N:
	m.G0 = e + 16
	goto e
O:
	m.StepsLeft = b - 1
	Fn10740(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	bk = m.G1
	if bk == X {
		A = g
		B = X
		goto c
	}
	goto P
Q:
	bm = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	bn = Fn7656(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	z = bm
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, z, 25387024, e)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		A = z
		B = 2
		goto c
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	bC = Fn10743(m, h, l, j)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		D = l
		E = 2
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return j
}
func Fn11000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, r, s, t, u, c, v, w, x, y, z, f, g, h, i int32
	var n, A, B, C, D, E, F, G, o, H, I, d, j, k, J, p int32
	var K, L, N, O, P, Q, R, S, e, T, U, V int32
	l = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	i = l4
	n = l
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	o = l
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	j = h
	k = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
h:
	L = m.G1
	if L == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = v
	g = w
	h = x
	i = y
	n = z
	goto b
k:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	o = G
	goto d
e:
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	j = d + 8
	k = d
	goto f
g:
	m.StepsLeft = b - 1
	Fn10996(m, f, g, 9, j, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto k
	}
	goto h
i:
	m.G0 = k + 16
	goto j
}
func Fn11035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, q, r, s, b, t, u, v, w, x, y, z, e, f, g int32
	var h, i, j, k, A, B, C, D, E, F, G, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, c, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
	k = l6
b:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto c
	}
	l = 0
d:
	if base.B2i32(A == 0)|base.B2i32(l == 0) != 0 {
		goto e
	}
	n = e
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 28
	s = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	k = z
	goto b
h:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 28
	m.StepsLeft = d
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	m.StepsLeft = d - 1
	I = Fn10939(m, e, f, g, h, i, j, k)
	a = m.M
	d = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto h
	}
	n = I
	goto f
g:
	m.StepsLeft = d
	return n
}
func Fn11063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, t, u, v, w, c, x, y, z, A, g, d, k, l, B int32
	var C, D, E, F, G, H, n, I, J, h, o, i, j, K, p, q int32
	var L, N, r, O, P, Q, R, S, T, U, e, V, W, X int32
	f = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	d = l1
	k = f
	l = f
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = f
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	i = k
	j = l
f:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	r = d
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = x
	d = y
	k = A
	l = z
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = m.G0
	h = J - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	i = o
	j = h
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	L = Fn10928(m, i, g, d, q)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	r = L
	goto h
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return r
}
func Fn11237(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, q, Q, R, e, r, S, T, U, V, W int32
	var X, Y, s, Z, aa, t, u, h, v, w, ab, x, ac, y, j, ad int32
	var ae, af, ag, ah, k, ai, aj, ak, c, z, A, al, am, an, ao, ap int32
	var aq, ar, l, as, at, B, au, f, d, av, C, aw, D, ax, ay, i int32
	var az, E, aA, aB, n, o, aC, aD, F, aE, aF, G, H, I, aG, aH int32
	var aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ int32
	g = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	e = l0
	r = g
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	s = g
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	h = r
	v = g
	w = g
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(s == y) != 0 {
		goto m
	}
a:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = Q
	r = R
	goto f
p:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
	m.StepsLeft = b
	return
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = Y
	goto h
i:
	aa = m.G0
	t = aa - 16
	m.G0 = t
	u = *(*int32)(unsafe.Add(a, uint32(e+24)))
	h = t
	v = base.B2i32(u == 0)
	w = u
	goto j
k:
	if v != 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	if x == w {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
		goto a
	}
q:
	goto l
m:
	j = 0
	ad = m.G1
	if ad == 2 {
		goto r
	}
	c = e
	z = j
	A = j
s:
	al = m.G1
	if al == 2 {
		goto t
	}
	l = j
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	f = z
	d = A
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	i = c
y:
	az = m.G1
	E = 0
	if base.B2i32(az == E)|base.B2i32(l == E) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	n = i
	o = f
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 0 {
		goto H
	}
b:
	aP = m.G1
	if aP == 1 {
		goto p
	}
	goto a
r:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = ai
	z = ak
	A = aj
	goto s
c:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = I
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	goto b
t:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto u
v:
	at = m.G0
	B = at - 32
	m.G0 = B
	m.StepsLeft = b - 1
	Fn10130(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10117(m, c+188)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c+204)))
	f = au
	d = B
	goto w
x:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		i = d + 16
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+208)))
	if C != 0 {
		n = c
		o = C
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+256)))
	m.StepsLeft = b - 1
	Fn5766(m, aw)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if D != 0 {
		goto I
	}
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	if ay&4 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5766(m, c)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 32
	goto b
I:
	ax = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if ax == c {
		goto d
	}
	goto J
z:
	m.StepsLeft = b - 1
	Fn5129(m, 25355121, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		G = i
		H = f
		I = 0
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	goto E
F:
	m.StepsLeft = b - 1
	Fn5129(m, 25355169, d)
	a = m.M
	b = m.StepsLeft
	F = 1
	aE = m.G1
	if aE == F {
		G = n
		H = o
		I = F
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 16
	goto o
}
func Fn11314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, c, v, w, x, y, z, f, h, d, k int32
	var l, A, B, C, D, E, F, G, n, H, I, J, K, i, j, L int32
	var o, N, O, p, P, Q, R, S, T, U, V, e, W, X, Y int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	h = l1
	d = l2
	k = g
	l = g
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = g
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = k
	j = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = f
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = v
	h = w
	d = x
	k = z
	l = y
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 20
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = K
	j = J
	goto f
g:
	m.StepsLeft = b - 1
	N = Fn11315(m, f, h, d, j, i)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	p = N
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, c, H, I, J, K, L, i, j, k, e, l int32
	var N, O, P, Q, R, S, T, n, U, u, V, W, o, X, Y, Z int32
	var aa, ab, ac, f, ad, ae, af, ag, g, p, q, r, ah, ai, aj, ak int32
	var al, am, an, s, ao, v, ap, aq, t, ar, w, as, at, x, y, au int32
	var av, aw, ax, ay, az, h, aA, aB, aC, z, aD, aE, A, B, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, aN int32
	C = m.G1
	if C == 2 {
		goto c
	}
	i = l0
	j = l1
	k = l2
	e = l3
	l = l4
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = 0
f:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(n == u) != 0 {
		goto g
	}
	o = e
h:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(n == 1) != 0 {
		goto i
	}
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	m.StepsLeft = b
	return
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = H
	j = I
	k = J
	e = K
	l = L
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	m.StepsLeft = b
	return
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	n = T
	goto f
g:
	m.StepsLeft = b - 1
	V = Fn4513(m, e, l)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		A = e
		B = 0
		goto a
	}
	o = V
	goto h
i:
	Y = m.G1
	if Y == 2 {
		goto l
	}
	g = i
	p = j
	q = k
	r = o
m:
	ah = m.G1
	if ah == 2 {
		goto n
	}
	s = 0
o:
	ao = m.G1
	v = 0
	if base.B2i32(ao == v)|base.B2i32(s == v) != 0 {
		goto p
	}
	t = g
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
	}
u:
	z = 1
	aD = m.G1
	if aD == z {
		A = o
		B = z
		goto a
	}
	goto j
l:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ad
	p = ae
	q = af
	r = ag
	goto m
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = y
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	goto u
n:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	s = an
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn11344(m, g, p, q, r)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		x = g
		y = 0
		goto b
	}
	t = ap
	goto q
r:
	m.StepsLeft = b - 1
	Fn5273(m, t)
	a = m.M
	b = m.StepsLeft
	w = 1
	as = m.G1
	if as == w {
		x = t
		y = w
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ak, al, am, an, ao, J, ap, aq, j, f, ar, as, at, au, av int32
	var aw, ax, t, ay, az, K, L, aA, N, O, aB, aC, aD, aE, aF, P int32
	var aG, aH, u, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ, k, aR int32
	var v, w, aS, S, aT, aU, aV, aW, aX, aY, aZ, a0, T, a1, a2, a3 int32
	var a4, a5, a6, x, a7, g, a8, a9, ba, bb, bc, c, bd, be, bf, bg int32
	var bh, bi, bj, y, h, z, U, V, l, n, bk, bl, bm, bn, bo, bp int32
	var bq, o, br, bs, W, p, q, bt, bu, r, bv, X, Y, bw, bx, i int32
	var by, Z, s, bz, aa, bA, ab, bB, d, bC, ac, bD, ad, A, B, bE int32
	var bF, bG, C, bH, D, E, F, G, H, bI, bJ, bK, bL, bM, bN, e int32
	var bO, bP, bQ, ae, af, bR, ag, bS, ah, ai, bT, bU, bV, bW, bX, bY int32
	var aj, bZ, b0, b1 int32
	I = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	j = l0
	f = l1
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	t = I
g:
	ay = m.G1
	az = m.G1
	if az != 0 {
		goto h
	}
	K = base.B2i32(uint32(f) < 1073741824)
i:
	if K != 0 {
		goto j
	}
	L = 1
k:
	if L != 0 {
		goto l
	}
m:
	a6 = m.G1
	if a6 != 0 {
		goto n
	}
	x = f << 2
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	ag = j
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = ap
	f = aq
	goto e
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ai
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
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
	t = ax
	goto g
h:
	K = I
	goto i
j:
	L = ay
	goto k
l:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(t == N) != 0 {
		goto s
	}
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	goto m
s:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto v
	}
	u = f
	Q = O
w:
	aI = m.G1
	if aI == 2 {
		goto x
	}
	R = O
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	v = u
	w = Q
A:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(R == S) != 0 {
		goto B
	}
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 1 {
		ah = f
		ai = 0
		goto b
	}
	goto t
v:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = aG
	Q = aH
	goto w
F:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto E
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto y
z:
	aQ = m.G0
	k = aQ - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4
	aR = *(*int32)(unsafe.Add(a, _consts[44]))
	v = aR
	w = k
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, v, 25350631, w)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = f
	goto o
p:
	g = 0
	a8 = m.G1
	if a8 == 2 {
		goto G
	}
	y = j
	h = x
	z = 1
	U = g
	V = g
	l = g
	n = g
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	o = g
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	p = U
	q = V
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	r = y
N:
	bv = m.G1
	X = 0
	if base.B2i32(bv == X)|base.B2i32(o == X) != 0 {
		goto O
	}
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	i = r
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	s = p
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto U
	}
	d = s
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	A = l
	B = n
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 2) != 0 {
		goto Y
	}
	C = i
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bR = m.G1
	if bR == af {
		ah = x
		ai = af
		goto b
	}
	ag = ae
	goto q
G:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = bd
	h = bj
	z = be
	U = bf
	V = bg
	l = bh
	n = bi
	goto H
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = H
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
	ae = 0
	goto c
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = bq
	goto J
K:
	bs = m.G0
	W = bs - 16
	m.G0 = W
	p = base.B2i32(0 <= h)
	q = W
	goto L
M:
	if p != 0 {
		i = y
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, _consts[44]))
	r = bu
	goto N
O:
	Y = 0
	m.StepsLeft = b - 1
	Fn5099(m, r, 25357458, Y)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		D = r
		E = p
		F = l
		G = n
		H = Y
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Z = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	s = Z
	goto T
U:
	aa = 0
	m.StepsLeft = b - 1
	bA = Fn5661(m, s, aa, 32794, 1610612736, aa, 16)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bB = m.G1
	if bB == ab {
		D = i
		E = s
		F = l
		G = n
		H = ab
		goto a
	}
	d = bA
	goto V
W:
	m.StepsLeft = b - 1
	Fn5671(m, d)
	a = m.M
	b = m.StepsLeft
	ac = d + 12
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bD)
	ad = d + 4
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	A = ac
	B = ad
	goto X
Y:
	m.StepsLeft = b - 1
	bF = Fn5838(m, h)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		D = i
		E = d
		F = A
		G = B
		H = 2
		goto a
	}
	C = bF
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	m.G0 = q + 16
	ae = C
	goto c
r:
	m.StepsLeft = b
	return ag
}
func Fn11388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, c, v, w, x, y, z, e, g, f, h int32
	var l, A, B, C, D, E, F, G, n, H, I, J, i, j, K, o int32
	var L, N, p, O, P, Q, R, S, T, U, d, V, W, X int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	e = l0
	g = l1
	f = l2
	h = l3
	l = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = k
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = f
	j = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = e
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = v
	g = w
	f = x
	h = y
	l = z
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 20
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = J
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	L = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, g, j, i)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	p = L
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn11431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, e, O, P, Q, R, f, g, n, o, S, T int32
	var U, V, W, X, Y, p, Z, w, q, aa, ab, ac, ad, ae, h, af int32
	var ag, ah, ai, d, i, x, r, aj, ak, al, am, an, ao, ap, s, aq int32
	var ar, j, as, y, at, au, c, av, t, aw, ax, z, ay, az, A, aA int32
	var B, C, D, aB, aC, aD, aE, aF, aG, k, aH, aI, aJ, u, aK, v int32
	var aL, aM, E, aN, F, aO, G, H, aP, aQ, aR, aS, aT, aU, l, aV int32
	var aW, aX int32
	I = m.G1
	if I == 2 {
		goto e
	}
	f = l0
	g = l1
	n = l2
	o = l3
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	p = 0
h:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(p == w) != 0 {
		goto i
	}
	v = g
j:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
	F = f
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = O
	g = P
	n = Q
	o = R
	goto f
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = b
	return 0
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	p = Y
	goto h
i:
	q = 0
	aa = m.G1
	if aa == 2 {
		goto n
	}
	d = g
	i = n
	x = q
	r = q
o:
	aj = m.G1
	if aj == 2 {
		goto p
	}
	s = q
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	j = x
s:
	as = m.G1
	y = 0
	if base.B2i32(as == y)|base.B2i32(s == y) != 0 {
		goto t
	}
	c = j
u:
	av = m.G1
	if av != 0 {
		goto v
	}
	t = base.B2i32(d <= 0)
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
y:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
A:
	az = m.G1
	if az == 0 {
		goto B
	}
a:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		G = g
		H = 0
		goto c
	}
	v = u
	goto j
n:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = af
	i = ai
	x = ag
	r = ah
	goto o
d:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = D
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	u = 0
	goto b
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = ap
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, _consts[28]))
	j = ar
	goto s
t:
	m.StepsLeft = b - 1
	at = Fn4026(m, j, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = j
		C = r
		D = 0
		goto d
	}
	c = at
	goto u
v:
	t = r
	goto w
x:
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4030(m, c, 0, d, i, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ay = m.G1
	if ay == z {
		B = c
		C = t
		D = z
		goto d
	}
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A&-4161537 | d<<15
	u = c
	goto b
C:
	u = c
	goto b
k:
	m.StepsLeft = b - 1
	aM = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f, v)
	a = m.M
	b = m.StepsLeft
	E = 1
	aN = m.G1
	if aN == E {
		G = v
		H = E
		goto c
	}
	F = aM
	goto l
m:
	m.StepsLeft = b
	return F
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, an, o, ao, ap, aq, ar, p, H, I, J, as, at int32
	var au, av, aw, ax, ay, K, az, R, L, aA, aB, q, aC, r, aD, aE int32
	var aF, aG, aH, s, aI, aJ, aK, aL, c, f, S, g, aM, aN, aO, aP int32
	var aQ, aR, aS, h, aT, e, aU, aV, T, U, N, t, u, aW, v, O int32
	var P, aX, V, aY, aZ, W, a0, X, a1, Q, Y, a2, i, j, k, a3 int32
	var Z, a4, a5, aa, a6, d, a7, a8, a9, ba, ab, bb, ac, ad, w, l int32
	var bc, n, x, y, z, bd, be, bf, A, B, C, D, E, bg, bh, bi int32
	var bj, bk, bl, F, bm, bn, bo, ae, af, bp, ag, bq, ah, ai, br, bs int32
	var bt, bu, bv, bw, G, bx, by, bz int32
	aj = m.G1
	if aj == 2 {
		goto f
	}
	p = l0
	H = l1
	I = l2
	J = l3
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	K = 0
i:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(K == R) != 0 {
		goto j
	}
	q = p
k:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(K == 1) != 0 {
		goto l
	}
	ag = q
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ao
	H = ap
	I = aq
	J = ar
	goto g
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = J
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	m.StepsLeft = b
	return 0
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	K = ay
	goto i
j:
	L = 0
	m.StepsLeft = b - 1
	aA = Fn11468(m, p, H, I, L, J, L)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ah = p
		ai = L
		goto d
	}
	q = aA
	goto k
l:
	r = 0
	aD = m.G1
	if aD == 2 {
		goto o
	}
	c = q
	f = r
	S = r
	g = r
p:
	aM = m.G1
	if aM == 2 {
		goto q
	}
	h = r
r:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	e = base.B2i32(c == 0)
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	N = f
	t = e
	u = g
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	P = N
x:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(h == V) != 0 {
		goto y
	}
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	W = P
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	i = W
	j = t
	k = u
D:
	a3 = m.G1
	if i != 0 {
		goto E
	}
	Z = 1
F:
	if Z == 0 {
		w = c
		l = i
		goto b
	}
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	d = i
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
J:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	ac = c
	ad = d
N:
	w = ac
	l = ad
b:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	n = w
	x = l
	y = j
	z = k
c:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bp = m.G1
	if bp == af {
		ah = q
		ai = af
		goto d
	}
	ag = ae
	goto m
o:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aI
	f = aL
	S = aJ
	g = aK
	goto p
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ae = 0
	goto e
q:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto r
s:
	e = S
	goto t
u:
	if e != 0 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	if c&3 != 0 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	N = U
	t = U
	u = T
	goto v
w:
	v = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27884040 {
		W = v
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if O != 0 {
		v = O
		goto S
	}
	P = O
	goto x
y:
	m.StepsLeft = b - 1
	Fn5139(m, t, 27884040)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		A = c
		B = P
		C = t
		D = u
		E = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	X = c + 20
	if u&1 == 0 {
		goto T
	}
	Q = X
U:
	Y = Q + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = a2
	j = Q
	k = Y
	goto D
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	Q = a1
	goto U
E:
	Z = a3
	goto F
G:
	m.StepsLeft = b - 1
	a5 = Fn11473(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a6 = m.G1
	if a6 == aa {
		A = c
		B = i
		C = j
		D = k
		E = aa
		goto a
	}
	d = a5
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		w = c
		l = d
		goto b
	}
	if d&3 != 0 {
		w = c
		l = d
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		A = c
		B = d
		C = j
		D = k
		E = 2
		goto a
	}
	goto L
M:
	ab = j + 8
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ab
	ad = bb
	goto N
O:
	ae = l
	goto e
P:
	m.StepsLeft = b - 1
	Fn5140(m, n, 25281075)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		A = n
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return ag
}
func Fn11545(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, v, h, w, x, i, j, y, z, A, B, C int32
	var D, E, k, F, G, e, l, H, f, c, I, J, d, K, n, o int32
	var L, N, p, O, P, Q, R, S, T, U, q, V, W, X int32
	g = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	i = l0
	j = g
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = g
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	f = i
	c = j
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	d = f
h:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto i
	}
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	p = d
l:
	O = m.G1
	if O == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 8
	v = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = w
	j = x
	goto b
n:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto d
e:
	G = m.G0
	e = G - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l+72)))
	f = e
	c = H
	goto f
g:
	if c != 0 {
		p = f
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	d = J
	goto h
i:
	o = 0
	m.StepsLeft = b - 1
	Fn5099(m, d, 25279131, o)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
}
func Fn11552(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, D, E, c, F, G, H, I, J, K, L int32
	var f, N, O, j, P, g, Q, d, R, k, l, S, T, n, U, o int32
	var V, W, X, Y, Z, p, aa, ab, h, e, ac, ad, ae, af, ag, ah int32
	var ai, q, aj, ak, r, al, s, am, an, ao, ap, aq, ar, as, at, t int32
	var au, av, aw, u, ax, ay, v, w, az, aA, aB, aC, aD, x, aE, aF int32
	var aG, aH, aI int32
	i = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	f = i
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	j = i
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	d = c
i:
	R = m.G1
	k = 0
	if base.B2i32(R == k)|base.B2i32(f == k) != 0 {
		goto j
	}
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	n = d
m:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	c = E
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + x
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = v
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + x
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = L
	goto e
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = base.B2i32(O&192 == 0)
	goto g
h:
	if j != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[5]))
		d = Q
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if g == 10 {
		n = g
		goto m
	}
	m.StepsLeft = b
	return g
j:
	l = 0
	m.StepsLeft = b - 1
	Fn5099(m, d, 25178444, l)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		v = d
		w = l
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	V = m.G1
	if V == 2 {
		goto q
	}
	h = 25272790
	e = o
r:
	ac = m.G1
	if ac == 2 {
		goto s
	}
	q = o
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
v:
	al = m.G1
	s = 0
	if base.B2i32(al == s)|base.B2i32(q == s) != 0 {
		goto w
	}
x:
	an = m.G1
	if an == 0 {
		goto y
	}
z:
	u = 1
	ax = m.G1
	if ax == u {
		v = n
		w = u
		goto a
	}
	goto o
q:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aa
	e = ab
	goto r
A:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	goto z
s:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = ai
	goto t
u:
	ak = m.G0
	r = ak - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	goto v
w:
	m.StepsLeft = b - 1
	Fn5127(m, h, e)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto A
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, J, K, L, N, O, f, P, Q, R, S, c, k, y, z, T int32
	var U, V, W, X, Y, Z, A, aa, l, ab, n, B, o, C, ac, g int32
	var ad, p, ae, af, q, ag, ah, ai, aj, ak, al, d, r, am, s, D int32
	var t, E, an, h, ao, u, ap, aq, v, ar, as, at, au, av, aw, e int32
	var F, w, i, ax, G, ay, H, az, aA, aB, aC, I, aD, aE, aF, aG int32
	var aH, aI, j, aJ, aK, aL int32
	_ = az
	x = 0
	J = m.G1
	if J == 2 {
		goto g
	}
	c = l1
	k = l2
	y = l3
	z = x
h:
	T = m.G1
	if T == 2 {
		goto i
	}
	A = x
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	F = l0
	w = y
	i = z
l:
	ax = m.G1
	if F != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = P
	k = Q
	y = R
	z = S
	goto h
r:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = b
	return 0
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = Z
	goto j
k:
	l = 0
	ab = m.G0
	n = ab - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	if B == l {
		goto s
	}
	g = B
t:
	if g != 0 {
		goto u
	}
v:
	p = g
c:
	m.StepsLeft = b - 1
	ae = Fn5645(m, p)
	a = m.M
	b = m.StepsLeft
	q = ae
w:
	if l0 == 0 {
		d = l0
		goto a
	}
	if l0&3 != 0 {
		d = l0
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+36)))
	if ai == q {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if aj&128 == 0 {
		d = l0
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak&31 != 30 {
		d = l0
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = al
a:
	m.G0 = n + 16
	r = 0
	am = m.G0
	s = am - 16
	m.G0 = s
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == r {
		goto x
	}
	h = D
y:
	if h != 0 {
		goto z
	}
A:
	u = h
e:
	m.StepsLeft = b - 1
	ap = Fn5645(m, u)
	a = m.M
	b = m.StepsLeft
	v = ap
B:
	if c == 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ar == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	at = *(*int32)(unsafe.Add(a, uint32(as+36)))
	if at == v {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if au&128 == 0 {
		e = c
		goto b
	}
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 30 {
		e = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = aw
b:
	m.G0 = s + 16
	F = base.B2i32(l0 == d)
	w = d
	i = e
	goto l
C:
	af = *(*int32)(unsafe.Add(a, uint32(g+328)))
	q = af
	goto w
s:
	m.StepsLeft = b - 1
	o = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = l
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if C == 0 {
		p = l
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+12)))
	g = ac
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	if ad == 0 {
		goto C
	}
	goto v
D:
	aq = *(*int32)(unsafe.Add(a, uint32(h+328)))
	v = aq
	goto B
x:
	m.StepsLeft = b - 1
	t = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	if t == 0 {
		u = r
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if E == 0 {
		u = r
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(E+12)))
	h = an
	goto y
z:
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	if ao == 0 {
		goto D
	}
	goto A
m:
	G = ax
	goto n
o:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(A == H) != 0 {
		goto E
	}
F:
	aB = m.G1
	if aB == 0 {
		goto G
	}
	goto p
E:
	m.StepsLeft = b - 1
	az = Fn9467(m, k, w, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto r
	}
	goto F
G:
	m.StepsLeft = b
	return 2
q:
	if c != i {
		goto H
	}
	I = 0
I:
	m.StepsLeft = b
	return I
H:
	I = 4
	goto I
}
func Fn12014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, s, t, u, v, c, w, x, y, z, A, f, g, h, i int32
	var j, B, C, D, E, F, G, H, k, I, n, J, K, e, L, o int32
	var N, O, p, q, P, Q, R, S, T, U, d, V, W, X int32
	l = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	f = l0
	g = l1
	h = l2
	i = l3
	j = l
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	k = l
e:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(k == n) != 0 {
		goto f
	}
	e = j
g:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(k == 1) != 0 {
		goto h
	}
i:
	O = m.G1
	if O == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = w
	g = x
	h = y
	i = z
	j = A
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 20
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn5838(m, 576)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		p = j
		q = 0
		goto a
	}
	e = J
	goto g
h:
	m.StepsLeft = b - 1
	Fn12008(m, f, e, g, h, i)
	a = m.M
	b = m.StepsLeft
	o = 1
	N = m.G1
	if N == o {
		p = e
		q = o
		goto a
	}
	goto i
j:
	m.StepsLeft = b
	return e
}
func Fn12316(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn5863(m, d, c<<4)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn12332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, x, e, f, g, h int32
	var i, j, y, z, A, B, C, D, E, F, k, G, H, l, I, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	l = e
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 24
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = s
	f = t
	g = u
	h = v
	i = w
	j = x
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	m.StepsLeft = b - 1
	G = Fn12333(m, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto h
	}
	l = G
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[91])))
	m.StepsLeft = b
	return J
}
func Fn12334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, x, e, f, g, h int32
	var i, j, y, z, A, B, C, D, E, F, k, G, H, l, I, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	l = e
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 24
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = s
	f = t
	g = u
	h = v
	i = w
	j = x
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	m.StepsLeft = b - 1
	G = Fn12333(m, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto h
	}
	l = G
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[92])))
	m.StepsLeft = b
	return J
}
func Fn12392(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, h, l, i, n, o, p, q, r, j, k, s, g int32
	var t, u, v, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 867 < uint32(d-102) {
		b = c
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if 867 < uint32(e-102) {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if 867 < uint32(f-102) {
				b = c
			} else {
				h = 7
				l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(h)%32)))+uint32(_consts[93]))))
				i = 127
				n = int32(*(*uint8)(unsafe.Add(a, uint32(d&i)+uint32(_consts[93]))))
				o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(h)%32)))+uint32(_consts[93]))))
				p = int32(*(*uint8)(unsafe.Add(a, uint32(e&i)+uint32(_consts[93]))))
				q = int32(*(*uint8)(unsafe.Add(a, uint32(f&i)+uint32(_consts[93]))))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(h)%32)))+uint32(_consts[93]))))
				j = l + (n + (o + (p + (q + r))))
				if 25 < uint32(j) {
					b = c
				} else {
					k = j + 21
					if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&106102737862656 == 0 {
						b = c
					} else {
						s = int32(*(*int16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[94]))))
						g = s * 28
						t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
						if d != t {
							b = c
						} else {
							u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
							if e != u {
								b = c
							} else {
								v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
								if f != v {
									b = c
								} else {
									b = g + 27936172
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn12398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, i, j, d, e, k, l, c, n, o, p, f int32
	a = l0
	if uint32(a) <= 127 {
		goto d
	}
	if uint32(a) <= 2047 {
		goto e
	}
	if uint32(a) <= 65535 {
		goto f
	}
	if 1114111 < uint32(a) {
		goto g
	}
	j = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(j)
	d = 63
	e = 128
	k = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+2))) = uint8(k)
	l = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(l)
	c = l1 + 3
b:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
	return c - l1 + 1
c:
	return f
a:
	f = 1
	goto c
d:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	goto a
g:
	switch a + 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		f = -401
		goto c
	}
e:
	g = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(g)
	c = l1 + 1
	goto b
f:
	h = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
	i = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(i)
	c = l1 + 2
	goto b
i:
	p = 255
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(p)
	goto a
h:
	o = 254
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	goto a
}
func Fn12517(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, v, w, x, c, h, k, y, z, A int32
	var B, C, D, E, l, F, G, d, e, H, n, i, I, J, o, K int32
	var p, L, N, O, P, Q, R, j, S, T, U int32
	f = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	h = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = h
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = v
	h = x
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(c)
	e = d
	goto f
g:
	i = 0
	m.StepsLeft = b - 1
	I = Fn12507(m, 28457812, i, e, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = e + 16
	if o != 0 {
		goto k
	}
	p = 0
l:
	m.StepsLeft = b
	return p
k:
	p = c
	goto l
}
func Fn12546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, e, O, P, Q, R, S, h, l, c, n int32
	var t, T, U, V, W, X, Y, Z, u, aa, ab, i, ac, j, ad, v int32
	var k, ae, o, d, w, x, y, z, p, A, B, C, q, D, E, af int32
	var f, F, r, ag, G, ah, ai, H, aj, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	h = l0
	l = l1
	c = l2
	n = l3
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	u = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	r = t
h:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto i
	}
	H = h
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = O
	l = P
	c = Q
	n = R
	t = S
	goto d
l:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = Z
	goto f
g:
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto m
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == 0 {
		f = j
		goto b
	}
	v = 3
	k = c + v
	if k&v == 0 {
		d = k
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		f = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		f = o
		goto b
	}
	d = o
a:
	w = d - 5
	x = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto n
	}
	C = z
	q = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af != 0 {
		C = E
		q = q + D
		goto o
	}
	f = E
b:
	F = f - c
p:
	r = F
	goto h
m:
	F = 0
	goto p
i:
	m.StepsLeft = b - 1
	ah = m.Wasi_snapshot_preview1.Path_filestat_get(m, h, l, c, r, n)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto l
	}
	H = ah
	goto j
k:
	m.StepsLeft = b
	return H & 65535
}
func Fn12553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, g, ai, aj, ak, al, am, c, s, d, B int32
	var C, an, ao, ap, aq, ar, as, at, D, au, av, k, aw, l, ax, E int32
	var n, ay, t, e, F, G, H, I, u, J, K, L, v, N, O, az int32
	var h, P, aA, o, aB, p, aC, Q, q, aD, w, f, R, S, T, U int32
	var x, V, W, X, y, Y, Z, aE, i, aa, z, A, aF, ab, aG, aH int32
	var ac, aI, aJ, aK, aL, aM, aN, aO, j, aP, aQ, aR int32
	r = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	s = l1
	d = l2
	B = r
	C = r
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	D = r
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	z = B
	A = C
j:
	aF = m.G1
	ab = 0
	if base.B2i32(aF == ab)|base.B2i32(D == ab) != 0 {
		goto k
	}
	ac = c
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = ai
	s = aj
	d = ak
	B = am
	C = al
	goto f
n:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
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
	D = at
	goto h
i:
	if c&3 == 0 {
		e = c
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if av == 0 {
		goto o
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aw == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ax == 0 {
		h = l
		goto b
	}
	E = 3
	n = c + E
	if n&E == 0 {
		e = n
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ay == 0 {
		h = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto b
	}
	e = t
a:
	F = e - 5
	G = e - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto p
	}
	L = I
	v = u
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if az != 0 {
		L = O
		v = v + N
		goto q
	}
	h = O
b:
	P = h - c
r:
	if d&3 == 0 {
		f = d
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aA == 0 {
		goto s
	}
	o = d + 1
	if o&3 == 0 {
		f = o
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aB == 0 {
		i = o
		goto d
	}
	p = d + 2
	if p&3 == 0 {
		f = p
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aC == 0 {
		i = p
		goto d
	}
	Q = 3
	q = d + Q
	if q&Q == 0 {
		f = q
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aD == 0 {
		i = q
		goto d
	}
	w = d + 4
	if w&3 != 0 {
		i = w
		goto d
	}
	f = w
c:
	R = f - 5
	S = f - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	x = S + T
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = x
		goto t
	}
	X = U
	y = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aE != 0 {
		X = Z
		y = y + Y
		goto u
	}
	i = Z
d:
	aa = i - d
v:
	z = P
	A = aa
	goto j
o:
	P = 0
	goto r
s:
	aa = 0
	goto v
k:
	m.StepsLeft = b - 1
	aG = m.Wasi_snapshot_preview1.Path_symlink(m, c, z, s, d, A)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto n
	}
	ac = aG
	goto l
m:
	m.StepsLeft = b
	return ac & 65535
}
func Fn12568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, f, g, h, i, j int32
	var l, y, e, z, A, B, C, D, E, F, G, n, H, I, k, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	i = l3
	j = l4
b:
	l = 1
	y = m.G1
	if y != 0 {
		goto c
	}
	e = int32(uint32(j)>>(uint(l)%32)) & l
d:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto e
	}
	n = 0
f:
	if base.B2i32(z == 0)|base.B2i32(n == 0) != 0 {
		goto g
	}
	k = e
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 20
	m.StepsLeft = b
	return 0
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 20
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = t
	g = u
	h = v
	i = w
	j = x
	goto b
c:
	e = j
	goto d
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn12548(m, f, e, g, h, i)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	k = H
	goto h
i:
	if k != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = k
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn12576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ai, aj, ak, al, am, I, an, ao, c, d, ap, aq, ar, as, at int32
	var au, av, v, aw, ax, J, ay, az, K, h, aA, aB, aC, aD, aE, i int32
	var aF, aG, aH, aI, e, L, N, j, aJ, aK, aL, aM, aN, aO, aP, k int32
	var aQ, aR, O, l, f, aS, g, aT, P, Q, aU, aV, w, aW, n, R int32
	var aX, aY, o, p, aZ, a0, S, a1, T, q, U, V, a2, W, x, y int32
	var a3, a4, r, a5, a6, a7, X, Y, a8, z, A, B, C, a9, ba, bb int32
	var bc, bd, be, s, bf, bg, bh, Z, bi, D, bj, t, bk, bl, bm, bn int32
	var bo, bp, aa, bq, br, E, u, bs, bt, bu, bv, bw, bx, by, bz, ab int32
	var bA, bB, F, bC, bD, bE, bF, bG, bH, bI, ac, bJ, bK, bL, G, ad int32
	var bM, ae, bN, af, ag, bO, bP, bQ, bR, bS, bT, ah, bU, bV, bW int32
	H = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	c = l0
	d = l1
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	v = H
h:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto i
	}
	J = base.B2i32(c == -2)
j:
	if aw|J == 0 {
		goto k
	}
l:
	az = m.G1
	K = 0
	if base.B2i32(az == K)|base.B2i32(v == K) != 0 {
		goto m
	}
	D = c
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	t = D
p:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
	ae = t
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = an
	d = ao
	goto f
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ag
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = d
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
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
	v = av
	goto h
i:
	J = H
	goto j
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay != 47 {
		t = c
		goto p
	}
	goto l
m:
	h = 0
	aA = m.G1
	if aA == 2 {
		goto t
	}
	e = d
	L = h
	N = h
	j = h
u:
	aJ = m.G1
	if aJ == 2 {
		goto v
	}
	k = h
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	l = L
	f = N
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	g = l
A:
	aT = m.G1
	P = 0
	if base.B2i32(aT == P)|base.B2i32(k == P) != 0 {
		goto B
	}
	w = e
C:
	aW = m.G1
	if aW == 0 {
		q = w
		U = g
		V = j
		goto D
	}
	n = w
	R = g
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	o = R
	p = j
G:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	T = n
I:
	q = T
	U = o
	V = p
D:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	x = U
	y = V
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	r = x
M:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	X = r
O:
	Y = X
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		af = c
		ag = 0
		goto c
	}
	D = Z
	goto n
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aF
	L = aI
	N = aG
	j = aH
	goto u
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	Z = 0
	goto d
v:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto w
x:
	aR = m.G0
	O = aR - 16
	m.G0 = O
	l = 0
	f = O
	goto y
z:
	if l != 0 {
		n = e
		R = l
		goto E
	}
	g = f + 12
	goto A
B:
	Q = 1
	m.StepsLeft = b - 1
	aU = Fn12579(m, e, g, 28757652, 28757656, Q)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == Q {
		z = e
		A = g
		B = j
		C = 0
		goto a
	}
	w = aU
	goto C
F:
	aY = *(*int32)(unsafe.Add(a, _consts[98]))
	o = f + 12
	p = aY
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn12606(m, n, o, 28757652, p)
	a = m.M
	b = m.StepsLeft
	S = 1
	a1 = m.G1
	if a1 == S {
		z = n
		A = o
		B = p
		C = S
		goto a
	}
	T = a0
	goto I
J:
	W = -1
	x = W
	y = base.B2i32(q != W)
	goto K
L:
	if y != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[99]))
		r = a4
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 44
	Y = x
	goto P
N:
	m.StepsLeft = b - 1
	a6 = Fn12570(m, q, r)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		z = q
		A = r
		B = y
		C = 2
		goto a
	}
	X = a6
	goto O
Q:
	m.G0 = f + 16
	Z = Y
	goto d
o:
	m.StepsLeft = b
	return D
q:
	bl = m.G1
	if bl == 2 {
		goto R
	}
	E = t
	u = d
S:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto T
	}
	ab = 0
U:
	if base.B2i32(bs == 0)|base.B2i32(ab == 0) != 0 {
		goto V
	}
	F = u
W:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bM = m.G1
	if bM == ad {
		af = t
		ag = ad
		goto c
	}
	ae = G
	goto r
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	br = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	E = bq
	u = br
	goto S
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = u
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	G = 0
	goto b
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ab = bz
	goto U
V:
	m.StepsLeft = b - 1
	bA = Fn12554(m, E, u)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto Y
	}
	F = bA
	goto W
X:
	if F != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = F
		G = -1
		goto b
	}
	G = 0
	goto b
s:
	m.StepsLeft = b
	return ae
}
func Fn12577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ai, aj, ak, al, am, I, an, ao, c, d, ap, aq, ar, as, at int32
	var au, av, v, aw, ax, J, ay, az, K, h, aA, aB, aC, aD, aE, i int32
	var aF, aG, aH, aI, e, L, N, j, aJ, aK, aL, aM, aN, aO, aP, k int32
	var aQ, aR, O, l, f, aS, g, aT, P, Q, aU, aV, w, aW, n, R int32
	var aX, aY, o, p, aZ, a0, S, a1, T, q, U, V, a2, W, x, y int32
	var a3, a4, r, a5, a6, a7, X, Y, a8, z, A, B, C, a9, ba, bb int32
	var bc, bd, be, s, bf, bg, bh, Z, bi, D, bj, t, bk, bl, bm, bn int32
	var bo, bp, aa, bq, br, E, u, bs, bt, bu, bv, bw, bx, by, bz, ab int32
	var bA, bB, F, bC, bD, bE, bF, bG, bH, bI, ac, bJ, bK, bL, G, ad int32
	var bM, ae, bN, af, ag, bO, bP, bQ, bR, bS, bT, ah, bU, bV, bW int32
	H = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	c = l0
	d = l1
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	v = H
h:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto i
	}
	J = base.B2i32(c == -2)
j:
	if aw|J == 0 {
		goto k
	}
l:
	az = m.G1
	K = 0
	if base.B2i32(az == K)|base.B2i32(v == K) != 0 {
		goto m
	}
	D = c
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	t = D
p:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
	ae = t
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = an
	d = ao
	goto f
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ag
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = d
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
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
	v = av
	goto h
i:
	J = H
	goto j
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay != 47 {
		t = c
		goto p
	}
	goto l
m:
	h = 0
	aA = m.G1
	if aA == 2 {
		goto t
	}
	e = d
	L = h
	N = h
	j = h
u:
	aJ = m.G1
	if aJ == 2 {
		goto v
	}
	k = h
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	l = L
	f = N
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	g = l
A:
	aT = m.G1
	P = 0
	if base.B2i32(aT == P)|base.B2i32(k == P) != 0 {
		goto B
	}
	w = e
C:
	aW = m.G1
	if aW == 0 {
		q = w
		U = g
		V = j
		goto D
	}
	n = w
	R = g
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	o = R
	p = j
G:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	T = n
I:
	q = T
	U = o
	V = p
D:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	x = U
	y = V
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	r = x
M:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	X = r
O:
	Y = X
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		af = c
		ag = 0
		goto c
	}
	D = Z
	goto n
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aF
	L = aI
	N = aG
	j = aH
	goto u
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	Z = 0
	goto d
v:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto w
x:
	aR = m.G0
	O = aR - 16
	m.G0 = O
	l = 0
	f = O
	goto y
z:
	if l != 0 {
		n = e
		R = l
		goto E
	}
	g = f + 12
	goto A
B:
	Q = 1
	m.StepsLeft = b - 1
	aU = Fn12579(m, e, g, 28757652, 28757656, Q)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == Q {
		z = e
		A = g
		B = j
		C = 0
		goto a
	}
	w = aU
	goto C
F:
	aY = *(*int32)(unsafe.Add(a, _consts[98]))
	o = f + 12
	p = aY
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn12606(m, n, o, 28757652, p)
	a = m.M
	b = m.StepsLeft
	S = 1
	a1 = m.G1
	if a1 == S {
		z = n
		A = o
		B = p
		C = S
		goto a
	}
	T = a0
	goto I
J:
	W = -1
	x = W
	y = base.B2i32(q != W)
	goto K
L:
	if y != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[99]))
		r = a4
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 44
	Y = x
	goto P
N:
	m.StepsLeft = b - 1
	a6 = Fn12571(m, q, r)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		z = q
		A = r
		B = y
		C = 2
		goto a
	}
	X = a6
	goto O
Q:
	m.G0 = f + 16
	Z = Y
	goto d
o:
	m.StepsLeft = b
	return D
q:
	bl = m.G1
	if bl == 2 {
		goto R
	}
	E = t
	u = d
S:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto T
	}
	ab = 0
U:
	if base.B2i32(bs == 0)|base.B2i32(ab == 0) != 0 {
		goto V
	}
	F = u
W:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bM = m.G1
	if bM == ad {
		af = t
		ag = ad
		goto c
	}
	ae = G
	goto r
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	br = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	E = bq
	u = br
	goto S
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = u
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	G = 0
	goto b
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ab = bz
	goto U
V:
	m.StepsLeft = b - 1
	bA = Fn12551(m, E, u)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto Y
	}
	F = bA
	goto W
X:
	if F != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = F
		G = -1
		goto b
	}
	G = 0
	goto b
s:
	m.StepsLeft = b
	return ae
}
func Fn12584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, w, h, c, k, x, y, z int32
	var A, B, C, D, l, E, d, n, F, G, o, H, I, e, J, i int32
	var K, L, N, O, P, Q, R, j, S, T, U int32
	f = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	h = l0
	c = l1
	k = f
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	l = f
e:
	E = m.G1
	if E != 0 {
		goto f
	}
	d = 29
	n = base.B2i32(256 < uint32(c))
g:
	F = m.G1
	if n&base.B2i32(F == 0) != 0 {
		i = d
		goto a
	}
	G = m.G1
	o = 0
	if base.B2i32(G == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	e = d
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	i = e
a:
	K = m.G1
	if K == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = u
	c = v
	k = w
	goto c
l:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto e
f:
	d = k
	n = f
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn12557(m, h, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	e = H
	goto i
j:
	if e != 0 {
		i = e
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = i
	m.StepsLeft = b
	return -1
}
func Fn12646(m *base.Module, l0 float64) float64 {
	var d, e, f, g, l int32
	var h, i, c, b, a, j, k float64
	d = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 2146435072 <= uint32(d) {
		goto a
	}
	if 1048575 < uint32(d) {
		goto b
	}
	h = base.F64_mul(l0, float64(1.8014398509481984e+16))
	e = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if e == 0 {
		k = l0
		goto c
	}
	i = h
	f = e
	g = 696219795
d:
	l = base.I32_div_u_s(f, int32(3))
	c = base.F64_copysign(base.F64_reinterpret_i64(base.I64_extend_i32_u(g+l)<<32), i)
	b = base.F64_mul(base.F64_mul(c, c), base.F64_div(c, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(c, base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177)))))&-1073741824 + 2147483648)
	j = base.F64_div(l0, base.F64_mul(a, a))
	k = base.F64_add(base.F64_mul(a, base.F64_div(base.F64_sub(j, a), base.F64_add(base.F64_add(a, a), j))), a)
c:
	return k
a:
	return base.F64_add(l0, l0)
b:
	i = l0
	f = d
	g = 715094163
	goto d
}
func Fn12708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, e, u, v, w, d, c, k, x, y, z int32
	var A, B, C, D, l, E, f, F, g, G, h, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	c = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = u
	c = w
	k = v
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	f = d & 255
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f == F {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != G {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 1
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
		m.StepsLeft = b
		return f
	}
k:
	h = f
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn12707(m, c, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn12720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, H, I, J, K, L, d, N, O, P, Q, R, k, l, n, e int32
	var w, S, T, U, V, W, X, Y, x, Z, aa, o, p, ab, y, z int32
	var ac, ad, ae, af, ag, h, ah, ai, aj, ak, f, q, r, A, al, am int32
	var an, ao, ap, aq, ar, B, as, at, b, s, t, C, u, i, au, D int32
	var av, aw, E, ax, ay, az, aA, aB, aC, aD, j, aE, aF, aG, F, aH int32
	var G, aI, aJ, aK, aL, aM, aN, aO, g, aP, aQ, aR int32
	v = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	k = l0
	l = l1
	n = l2
	e = l3
	w = v
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	x = v
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	p = w
g:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(x == y) != 0 {
		goto h
	}
	G = e
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = N
	l = O
	n = P
	e = Q
	w = R
	goto c
k:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	m.StepsLeft = c
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = Y
	goto e
f:
	aa = m.G0
	o = aa - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	p = o
	goto g
h:
	z = 0
	ac = m.G1
	if ac == 2 {
		goto l
	}
	f = l
	q = n
	r = e
	A = z
m:
	al = m.G1
	if al == 2 {
		goto n
	}
	B = z
o:
	as = m.G1
	if as == 0 {
		goto p
	}
	u = f
	i = A
q:
	au = m.G1
	D = 0
	if base.B2i32(au == D)|base.B2i32(B == D) != 0 {
		goto r
	}
	E = u
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aH = m.G1
	if aH == 1 {
		goto k
	}
	G = F
	goto i
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = ah
	q = ai
	r = aj
	A = ak
	goto m
u:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	F = 0
	goto a
n:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = ar
	goto o
p:
	at = m.G0
	b = at - 128
	m.G0 = b
	if f != 0 {
		goto v
	}
	s = b + 126
w:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	t = 0
	C = f - base.B2i32(f != t)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	base.MemoryFill(m, b, t, int32(112))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5390
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	u = C
	i = b
	goto q
v:
	s = k
	goto w
r:
	m.StepsLeft = c - 1
	av = Fn12472(m, i, q, r)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto u
	}
	E = av
	goto s
t:
	m.G0 = i + 128
	F = E
	goto a
j:
	m.G0 = p + 16
	m.StepsLeft = c
	return G
}
